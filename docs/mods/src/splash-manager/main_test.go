package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func makeTestPNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func makeRawIHDRPNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.Write(pngSignature[:])

	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 2 // RGB
	writeChunk := func(typ string, payload []byte) {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload)))
		buf.Write(lenBuf[:])
		buf.WriteString(typ)
		buf.Write(payload)
		var crcBuf [4]byte
		sum := crc32.ChecksumIEEE(append([]byte(typ), payload...))
		binary.BigEndian.PutUint32(crcBuf[:], sum)
		buf.Write(crcBuf[:])
	}
	writeChunk("IHDR", ihdr[:])
	writeChunk("IEND", nil)
	return buf.Bytes()
}

func setupTestEnv(t *testing.T, langs []string) (config, *manager, map[string][]byte) {
	t.Helper()
	root := t.TempDir()
	packsDir := filepath.Join(root, "packs")
	stateBase := filepath.Join(root, "state")
	if err := os.MkdirAll(packsDir, 0755); err != nil {
		t.Fatal(err)
	}
	stocks := make(map[string][]byte)
	for i, lang := range langs {
		imgDir := filepath.Join(packsDir, lang, "Skins", "Embedded", "img")
		if err := os.MkdirAll(imgDir, 0755); err != nil {
			t.Fatal(err)
		}
		stock := makeTestPNG(t, 4, 4, color.RGBA{R: uint8(10 + i*30), G: 20, B: 30, A: 255})
		stocks[lang] = stock
		if err := os.WriteFile(filepath.Join(imgDir, "SplashScreen.png"), stock, 0644); err != nil {
			t.Fatal(err)
		}
	}
	stateDir := filepath.Join(stateBase, "splash-manager")
	cfg := config{
		stateDir:   stateDir,
		backupDir:  filepath.Join(stateDir, "backup"),
		customPath: filepath.Join(stateDir, "custom.png"),
		stateFile:  filepath.Join(stateDir, "state.json"),
		pidFile:    filepath.Join(stateDir, "server.pid"),
		packsDir:   packsDir,
		listenAddr: "127.0.0.1:0",
		healthAddr: "127.0.0.1:8081",
	}
	return cfg, newManager(cfg), stocks
}

func TestValidatePNG(t *testing.T) {
	valid := makeTestPNG(t, 8, 6, color.RGBA{R: 255, A: 255})
	if err := validatePNG(valid); err != nil {
		t.Fatalf("expected valid PNG, got %v", err)
	}

	if err := validatePNG([]byte("not a png")); err == nil {
		t.Fatal("expected error for short non-PNG")
	}

	badSig := append([]byte(nil), valid...)
	badSig[0] = 0x00
	if err := validatePNG(badSig); err == nil {
		t.Fatal("expected error for bad PNG signature")
	}

	badCRC := append([]byte(nil), valid...)
	badCRC[len(badCRC)-1] ^= 0xff
	if err := validatePNG(badCRC); err == nil {
		t.Fatal("expected error for bad chunk CRC")
	}

	trailing := append(append([]byte(nil), valid...), 0x01)
	if err := validatePNG(trailing); err == nil {
		t.Fatal("expected error for trailing bytes after IEND")
	}

	tooBigDim := makeRawIHDRPNG(t, 4097, 100)
	if err := validatePNG(tooBigDim); err == nil {
		t.Fatal("expected error for dimension > 4096")
	}

	zeroDim := makeRawIHDRPNG(t, 0, 100)
	if err := validatePNG(zeroDim); err == nil {
		t.Fatal("expected error for zero dimension")
	}

	oversize := make([]byte, maxPNGBytes+1)
	copy(oversize, valid)
	if err := validatePNG(oversize); err == nil {
		t.Fatal("expected error for > 4 MiB payload")
	}
}

func TestValidHost(t *testing.T) {
	allow := []string{
		"127.0.0.1:8081",
		"192.168.1.42:8081",
		"10.0.0.5",
		"[::1]:8081",
		"[fe80::1]",
		"localhost",
		"LocalHost:8081",
		"prime4.local:8081",
		"SC-LIVE-4.local",
		"a1.b2.local:8081",
	}
	for _, h := range allow {
		if !validHost(h) {
			t.Errorf("validHost(%q) = false, want true", h)
		}
	}

	deny := []string{
		"",
		"1.evil.com:8081",
		"evil.com",
		"foo.local.evil.com",
		"foo.local.evil.com:8081",
		"[bad",
		"[::1",
		"bad]:8081",
		"[::1]:99999",
		"localhost:abc",
		"-bad.local",
		"bad-.local",
		"bad_host.local",
		"local",
		".local",
		"127.0.0.1/path",
		"localhost:8081:80",
	}
	for _, h := range deny {
		if validHost(h) {
			t.Errorf("validHost(%q) = true, want false", h)
		}
	}
}

func TestValidOrigin(t *testing.T) {
	cases := []struct {
		origin string
		host   string
		want   bool
	}{
		{"http://127.0.0.1:8081", "127.0.0.1:8081", true},
		{"http://localhost", "LOCALHOST:80", true},
		{"https://prime4.local", "prime4.local:443", true},
		{"http://[::1]:8081", "[0:0:0:0:0:0:0:1]:8081", true},
		{"http://127.0.0.1:8081", "127.0.0.1:8082", false},
		{"http://evil.com:8081", "127.0.0.1:8081", false},
		{"null", "127.0.0.1:8081", false},
		{"", "127.0.0.1:8081", false},
		{"ftp://127.0.0.1:8081", "127.0.0.1:8081", false},
		{"http://127.0.0.1:8081/path", "127.0.0.1:8081", false},
		{"http://user@127.0.0.1:8081", "127.0.0.1:8081", false},
	}
	for _, tc := range cases {
		if got := validOrigin(tc.origin, tc.host); got != tc.want {
			t.Errorf("validOrigin(%q, %q) = %v, want %v", tc.origin, tc.host, got, tc.want)
		}
	}
}

func TestApplyFirmwareUpdateAndRestoreLifecycle(t *testing.T) {
	cfg, mgr, stocks := setupTestEnv(t, []string{"en", "es", "zh-Hans", "zh-Hant"})
	custom := makeTestPNG(t, 6, 6, color.RGBA{G: 220, A: 255})

	if err := mgr.applyCustom(custom); err != nil {
		t.Fatalf("applyCustom: %v", err)
	}

	// All 4 packs * 3 variants must have custom.png.
	for _, lang := range []string{"en", "es", "zh-Hans", "zh-Hant"} {
		for _, variant := range splashVariants {
			p := filepath.Join(cfg.packsDir, lang, "Skins", "Embedded", "img", variant)
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("missing %s: %v", p, err)
			}
			if !bytes.Equal(got, custom) {
				t.Fatalf("%s content mismatch", p)
			}
		}
	}

	// Simulate firmware update: overwrite en/SplashScreen.png with v2, remove en/SplashScreen_16x9.png, add fr pack.
	enV2 := makeTestPNG(t, 5, 5, color.RGBA{B: 250, A: 255})
	frStock := makeTestPNG(t, 5, 5, color.RGBA{R: 120, G: 120, A: 255})
	if err := os.WriteFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen.png"), enV2, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen_16x9.png")); err != nil {
		t.Fatal(err)
	}
	frDir := filepath.Join(cfg.packsDir, "fr", "Skins", "Embedded", "img")
	if err := os.MkdirAll(frDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frDir, "SplashScreen.png"), frStock, 0644); err != nil {
		t.Fatal(err)
	}

	// Reapply should save enV2 and frStock as backups and re-apply custom.png across all 5 packs * 3 variants.
	if err := mgr.reapply(); err != nil {
		t.Fatalf("reapply: %v", err)
	}
	for _, lang := range []string{"en", "es", "fr", "zh-Hans", "zh-Hant"} {
		for _, variant := range splashVariants {
			p := filepath.Join(cfg.packsDir, lang, "Skins", "Embedded", "img", variant)
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("after reapply missing %s: %v", p, err)
			}
			if !bytes.Equal(got, custom) {
				t.Fatalf("after reapply %s mismatch", p)
			}
		}
	}
	gotBackupEn, err := os.ReadFile(filepath.Join(cfg.backupDir, "en__SplashScreen.png"))
	if err != nil || !bytes.Equal(gotBackupEn, enV2) {
		t.Fatalf("expected backup en__SplashScreen.png to equal enV2")
	}

	// Restore (preserve custom=false as in start.sh stop): restores enV2, frStock, es/zh stocks, and removes *_16x9 / *_portrait!
	restored, _, err := mgr.restore(false)
	if err != nil {
		t.Fatalf("restore(false): %v", err)
	}
	if restored != 15 {
		t.Fatalf("expected 15 restored entries, got %d", restored)
	}
	if _, err := os.Stat(cfg.customPath); err != nil {
		t.Fatalf("custom.png must be preserved on restore(false): %v", err)
	}
	expectedStocks := map[string][]byte{
		"en":      enV2,
		"es":      stocks["es"],
		"fr":      frStock,
		"zh-Hans": stocks["zh-Hans"],
		"zh-Hant": stocks["zh-Hant"],
	}
	for lang, want := range expectedStocks {
		p := filepath.Join(cfg.packsDir, lang, "Skins", "Embedded", "img", "SplashScreen.png")
		got, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("restored %s mismatch", p)
		}
		for _, variant := range []string{"SplashScreen_16x9.png", "SplashScreen_portrait.png"} {
			vp := filepath.Join(cfg.packsDir, lang, "Skins", "Embedded", "img", variant)
			if _, err := os.Lstat(vp); !os.IsNotExist(err) {
				t.Fatalf("expected %s to be removed on restore, got err=%v", vp, err)
			}
		}
	}

	// Re-enabling calls reapply() and brings custom.png back.
	if err := mgr.reapply(); err != nil {
		t.Fatalf("re-enable reapply: %v", err)
	}
	gotEn, _ := os.ReadFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen.png"))
	if !bytes.Equal(gotEn, custom) {
		t.Fatal("expected custom splash after re-enable")
	}

	// restore(true) clears custom.png as well.
	_, hadCustom, err := mgr.restore(true)
	if err != nil || !hadCustom {
		t.Fatalf("restore(true): hadCustom=%v err=%v", hadCustom, err)
	}
	if _, err := os.Lstat(cfg.customPath); !os.IsNotExist(err) {
		t.Fatalf("expected custom.png removed on restore(true)")
	}
}

func TestLegacyV102Migration(t *testing.T) {
	cfg, mgr, stocks := setupTestEnv(t, []string{"en", "zh-Hans"})
	custom := makeTestPNG(t, 7, 7, color.RGBA{R: 200, G: 100, A: 255})

	// Seed v1.0.2 state: backup/.done, backup/en__SplashScreen.png, custom applied to en/SplashScreen.png and en/SplashScreen_16x9.png (no backup for 16x9).
	if err := os.MkdirAll(cfg.backupDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.backupDir, ".done"), []byte("1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.backupDir, "en__SplashScreen.png"), stocks["en"], 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen.png"), custom, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen_16x9.png"), custom, 0644); err != nil {
		t.Fatal(err)
	}

	if err := mgr.reapply(); err != nil {
		t.Fatalf("reapply after v1.0.2 migration: %v", err)
	}
	if _, err := os.Stat(cfg.customPath); err != nil {
		t.Fatalf("expected migrated custom.png: %v", err)
	}

	if _, _, err := mgr.restore(true); err != nil {
		t.Fatalf("restore after migration: %v", err)
	}
	gotEn, _ := os.ReadFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen.png"))
	if !bytes.Equal(gotEn, stocks["en"]) {
		t.Fatal("expected en/SplashScreen.png restored to stock after v1.0.2 migration")
	}
	if _, err := os.Lstat(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen_16x9.png")); !os.IsNotExist(err) {
		t.Fatal("expected v1.0.2 created SplashScreen_16x9.png to be removed on restore")
	}
}

func TestSymlinkRejection(t *testing.T) {
	cfg, mgr, _ := setupTestEnv(t, []string{"en"})
	outside := filepath.Join(t.TempDir(), "outside.png")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen_16x9.png")
	if err := os.Symlink(outside, target); err != nil {
		t.Fatal(err)
	}
	custom := makeTestPNG(t, 4, 4, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	if err := mgr.applyCustom(custom); err == nil {
		t.Fatal("expected symlink rejection on applyCustom")
	}
}

func TestHTTPHandlersAndSecurity(t *testing.T) {
	_, mgr, stocks := setupTestEnv(t, []string{"en", "es"})
	h := mgr.handler()

	// Bad Host -> 403
	req := httptest.NewRequest(http.MethodGet, "http://1.evil.com:8081/status", nil)
	req.Host = "1.evil.com:8081"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad host got %d, want 403", rec.Code)
	}

	// GET / -> 200 HTML with security headers and no CORS
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8081/", nil)
	req.Host = "127.0.0.1:8081"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing security headers: %v", rec.Header())
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unexpected CORS header")
	}

	// OPTIONS -> 405
	req = httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:8081/upload", nil)
	req.Host = "127.0.0.1:8081"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("OPTIONS /upload got %d, want 405", rec.Code)
	}

	// GET /current.png?t=12345 -> 200 with stock en PNG
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8081/current.png?t=12345", nil)
	req.Host = "127.0.0.1:8081"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), stocks["en"]) {
		t.Fatalf("GET /current.png?t=12345 got %d, len=%d", rec.Code, rec.Body.Len())
	}

	// POST /upload with evil Origin -> 403
	custom := makeTestPNG(t, 4, 4, color.RGBA{R: 99, G: 88, B: 77, A: 255})
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8081/upload", bytes.NewReader(custom))
	req.Host = "127.0.0.1:8081"
	req.Header.Set("Content-Type", "image/png")
	req.Header.Set("Origin", "http://evil.com:8081")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("evil origin got %d, want 403", rec.Code)
	}

	// POST /upload valid -> 200
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8081/upload", bytes.NewReader(custom))
	req.Host = "127.0.0.1:8081"
	req.Header.Set("Content-Type", "image/png")
	req.Header.Set("Origin", "http://127.0.0.1:8081")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /upload got %d: %s", rec.Code, rec.Body.String())
	}

	// GET /status -> customActive true
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8081/status", nil)
	req.Host = "127.0.0.1:8081"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var st struct {
		OK           bool     `json:"ok"`
		CustomActive bool     `json:"customActive"`
		Packs        []string `json:"packs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || !st.OK || !st.CustomActive || len(st.Packs) != 2 {
		t.Fatalf("unexpected /status: %s (%v)", rec.Body.String(), err)
	}

	// POST /restore -> 200
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8081/restore", strings.NewReader("restore"))
	req.Host = "127.0.0.1:8081"
	req.Header.Set("Content-Type", "application/x-restore")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /restore got %d: %s", rec.Code, rec.Body.String())
	}

	// Second POST /restore -> 400
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8081/restore", strings.NewReader("restore"))
	req.Host = "127.0.0.1:8081"
	req.Header.Set("Content-Type", "application/x-restore")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("second POST /restore got %d, want 400", rec.Code)
	}
}

func TestShutdownOnSIGTERMPreservesCustomSplash(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "splash-server")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	cfg, mgr, _ := setupTestEnv(t, []string{"en"})
	custom := makeTestPNG(t, 4, 4, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	if err := mgr.applyCustom(custom); err != nil {
		t.Fatal(err)
	}

	// Pick an ephemeral port by briefly listening and closing.
	lnCmd := exec.Command(bin, "serve")
	stateBase := filepath.Dir(cfg.stateDir)
	lnCmd.Env = append(os.Environ(),
		"ENGINEX_MOD_STATE="+stateBase,
		"ENGINEX_UI_PACKS="+cfg.packsDir,
		"SPLASH_LISTEN_ADDR=127.0.0.1:18081",
	)
	if err := lnCmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if lnCmd.Process != nil {
			_ = lnCmd.Process.Kill()
			_ = lnCmd.Wait()
		}
	}()

	if !probeHealth("127.0.0.1:18081", 20) {
		t.Fatal("server did not become healthy")
	}

	if err := lnCmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- lnCmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected clean exit on SIGTERM, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not exit promptly on SIGTERM")
	}

	// Custom splash must still be active on disk after SIGTERM!
	got, err := os.ReadFile(filepath.Join(cfg.packsDir, "en", "Skins", "Embedded", "img", "SplashScreen.png"))
	if err != nil || !bytes.Equal(got, custom) {
		t.Fatal("SIGTERM wiped custom splash")
	}

	// Avoid unused import warning if any.
	sum := sha256.Sum256(got)
	_ = hex.EncodeToString(sum[:])
	_ = io.Discard
}
