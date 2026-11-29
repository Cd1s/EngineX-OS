package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func callSettingsHTTP(s *Server, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.RemoteAddr = "127.0.0.1:41001"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	return w
}

func TestSettingsAndLanguageSwitchCleanRebuildablesAndSurviveFullDisk(t *testing.T) {
	s, dir, _ := bootTestServer(t)
	custom := filepath.Dir(dir)
	runDir := filepath.Join(t.TempDir(), "guard-run")
	t.Setenv("ENGINEX_GUARD_RUN_DIR", runDir)

	// 1. Rebuildable bloat is cleaned first when save hits ENOSPC, then primary atomic save succeeds.
	bloat := []string{
		filepath.Join(custom, "ui", "qml-cache", "main.qmlc"),
		filepath.Join(custom, "cache", "browse-v1", "index.bin"),
		filepath.Join(custom, "Stream", "123456.flac"),
		filepath.Join(custom, "ui", ".settings-stale"),
		filepath.Join(custom, ".ota-partial", "tmp.bin"),
	}
	for _, p := range bloat {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("rebuildable"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	userTrack := filepath.Join(custom, "Stream", "owner-custom-keep.flac")
	if err := os.WriteFile(userTrack, []byte("user"), 0o644); err != nil {
		t.Fatal(err)
	}
	userState := filepath.Join(custom, "state", "keep.json")
	if err := os.MkdirAll(filepath.Dir(userState), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userState, []byte(`{"keep":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	prev := writeSettingsErrForTest
	t.Cleanup(func() { writeSettingsErrForTest = prev })
	// Inject ENOSPC only while ui/qml-cache is still present; reaping it frees room.
	writeSettingsErrForTest = func(targetDir string) error {
		if targetDir == dir {
			if _, err := os.Stat(filepath.Join(custom, "ui", "qml-cache")); err == nil {
				return unix.ENOSPC
			}
		}
		return nil
	}

	w := callSettingsHTTP(s, http.MethodPost, "/v1/enginex/ui?lang=zh-Hans&omniSource=1")
	if w.Code != http.StatusOK {
		t.Fatalf("POST /v1/enginex/ui after reap = %d: %s", w.Code, w.Body.String())
	}
	for _, p := range bloat {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected rebuildable %s to be cleaned on ENOSPC", p)
		}
	}
	if _, err := os.Stat(userTrack); err != nil {
		t.Fatalf("non-evictable stream file removed: %v", err)
	}
	if _, err := os.Stat(userState); err != nil {
		t.Fatalf("user state file removed: %v", err)
	}
	gotConf, err := os.ReadFile(filepath.Join(dir, "settings.conf"))
	if err != nil || !strings.Contains(string(gotConf), "lang=zh-Hans\n") || !strings.Contains(string(gotConf), "omni_source=1\n") {
		t.Fatalf("settings.conf = %q (%v)", gotConf, err)
	}

	// 2. When zero free blocks remain and no rebuildables are left, existing settings.conf is
	// updated inside its already-allocated 4 KiB block without temp-file allocation.
	writeSettingsErrForTest = func(targetDir string) error {
		if targetDir == dir {
			return unix.ENOSPC
		}
		return nil
	}
	w2 := callSettingsHTTP(s, http.MethodPost, "/v1/enginex/ui?lang=es&omniSource=0")
	if w2.Code != http.StatusOK {
		t.Fatalf("POST /v1/enginex/ui in-place block overwrite = %d: %s", w2.Code, w2.Body.String())
	}
	gotConf2, err := os.ReadFile(filepath.Join(dir, "settings.conf"))
	if err != nil || !strings.Contains(string(gotConf2), "lang=es\n") || strings.Contains(string(gotConf2), "omni_source=1") {
		t.Fatalf("in-place settings.conf = %q (%v)", gotConf2, err)
	}

	// 3. If settings.conf did not yet exist at all on a 0-free-block disk, runtime fallback in
	// guard run dir still preserves language and settings across requests until /data clears.
	if err := os.Remove(filepath.Join(dir, "settings.conf")); err != nil {
		t.Fatal(err)
	}
	w3 := callSettingsHTTP(s, http.MethodPost, "/v1/enginex/ui?lang=zh-Hant&omniSource=1")
	if w3.Code != http.StatusOK {
		t.Fatalf("POST /v1/enginex/ui guard-run fallback = %d: %s", w3.Code, w3.Body.String())
	}
	wGet := callSettingsHTTP(s, http.MethodGet, "/v1/enginex/ui")
	if wGet.Code != http.StatusOK {
		t.Fatalf("GET /v1/enginex/ui = %d: %s", wGet.Code, wGet.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(wGet.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["language"] != "zh-Hant" || payload["omniSource"] != true {
		t.Fatalf("unexpected GET /v1/enginex/ui after ENOSPC fallback: %#v", payload)
	}
	if _, err := os.Stat(filepath.Join(runDir, "settings.conf")); err != nil {
		t.Fatalf("expected fallback settings in %s: %v", runDir, err)
	}
}
