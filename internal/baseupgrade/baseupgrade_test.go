package baseupgrade

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeFakeELFWithBuildID emits a minimal valid little-endian ELF32 or ELF64 with a single PT_NOTE
// carrying NT_GNU_BUILD_ID = buildIDHex, so ReadELFBuildID parses it with stdlib debug/elf.
func makeFakeELFWithBuildID(t *testing.T, elf64 bool, buildIDHex string) []byte {
	t.Helper()
	desc, err := hex.DecodeString(buildIDHex)
	if err != nil {
		t.Fatal(err)
	}
	var note bytes.Buffer
	_ = binary.Write(&note, binary.LittleEndian, uint32(4)) // "GNU\0"
	_ = binary.Write(&note, binary.LittleEndian, uint32(len(desc)))
	_ = binary.Write(&note, binary.LittleEndian, uint32(3)) // NT_GNU_BUILD_ID
	note.Write([]byte("GNU\x00"))
	note.Write(desc)
	for note.Len()%4 != 0 {
		note.WriteByte(0)
	}
	noteBytes := note.Bytes()

	var buf bytes.Buffer
	if elf64 {
		ehdrSize := uint64(64)
		phdrSize := uint64(56)
		noteOff := ehdrSize + phdrSize
		var ident [16]byte
		copy(ident[:], []byte{0x7f, 'E', 'L', 'F', 2, 1, 1}) // ELF64, LE, v1
		buf.Write(ident[:])
		_ = binary.Write(&buf, binary.LittleEndian, uint16(3))        // ET_DYN
		_ = binary.Write(&buf, binary.LittleEndian, uint16(183))      // EM_AARCH64
		_ = binary.Write(&buf, binary.LittleEndian, uint32(1))        // EV_CURRENT
		_ = binary.Write(&buf, binary.LittleEndian, uint64(0))        // e_entry
		_ = binary.Write(&buf, binary.LittleEndian, ehdrSize)         // e_phoff
		_ = binary.Write(&buf, binary.LittleEndian, uint64(0))        // e_shoff
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))        // e_flags
		_ = binary.Write(&buf, binary.LittleEndian, uint16(ehdrSize)) // e_ehsize
		_ = binary.Write(&buf, binary.LittleEndian, uint16(phdrSize)) // e_phentsize
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))        // e_phnum
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))        // e_shentsize
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))        // e_shnum
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))        // e_shstrndx
		// PT_NOTE (p_type=4)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(4))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(4)) // PF_R
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, uint64(len(noteBytes)))
		_ = binary.Write(&buf, binary.LittleEndian, uint64(len(noteBytes)))
		_ = binary.Write(&buf, binary.LittleEndian, uint64(4))
	} else {
		ehdrSize := uint32(52)
		phdrSize := uint32(32)
		noteOff := ehdrSize + phdrSize
		var ident [16]byte
		copy(ident[:], []byte{0x7f, 'E', 'L', 'F', 1, 1, 1}) // ELF32, LE, v1
		buf.Write(ident[:])
		_ = binary.Write(&buf, binary.LittleEndian, uint16(3))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(40)) // EM_ARM
		_ = binary.Write(&buf, binary.LittleEndian, uint32(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
		_ = binary.Write(&buf, binary.LittleEndian, ehdrSize)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(ehdrSize))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(phdrSize))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
		// PT_NOTE (p_type=4)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(4))
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, noteOff)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(noteBytes)))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(noteBytes)))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(4))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(4))
	}
	buf.Write(noteBytes)
	return buf.Bytes()
}

func TestCheckClassifiesGen2BuildIDs(t *testing.T) {
	dir := t.TempDir()
	compat := filepath.Join(dir, "compatible")
	engine := filepath.Join(dir, "Engine")

	// 1. Gen-2 armhf on 5.3.0 -> StatusNeedsUpgrade
	_ = os.WriteFile(compat, []byte("inmusic,jc11s\x00"), 0o644)
	_ = os.WriteFile(engine, makeFakeELFWithBuildID(t, false, "b946c3b8d99d32998c8197d5dc905a6bddaa5d2f"), 0o644)
	st, prefix, bid, err := Check(Env{EngineBin: engine, Compatible: compat})
	if err != nil || st != StatusNeedsUpgrade || prefix != "PRIME4PLUS" || bid != "b946c3b8d99d32998c8197d5dc905a6bddaa5d2f" {
		t.Fatalf("5.3.0 armhf: st=%v prefix=%q bid=%q err=%v", st, prefix, bid, err)
	}

	// 2. Gen-2 aarch64 on 5.3.0 -> StatusNeedsUpgrade
	_ = os.WriteFile(compat, []byte("inmusic,jp24\x00"), 0o644)
	_ = os.WriteFile(engine, makeFakeELFWithBuildID(t, true, "040335918db1144f0c3452d6f23088d3c3a94613"), 0o644)
	st, prefix, _, err = Check(Env{EngineBin: engine, Compatible: compat})
	if err != nil || st != StatusNeedsUpgrade || prefix != "PRIME4G2" {
		t.Fatalf("5.3.0 az04: st=%v prefix=%q err=%v", st, prefix, err)
	}

	// 3. Gen-2 on 5.4.0 -> StatusAlreadyTarget
	_ = os.WriteFile(engine, makeFakeELFWithBuildID(t, true, "aa7f6cc4b06396d69a498e5e0228649ad58f9729"), 0o644)
	st, _, _, err = Check(Env{EngineBin: engine, Compatible: compat})
	if err != nil || st != StatusAlreadyTarget {
		t.Fatalf("5.4.0 az04: st=%v err=%v", st, err)
	}

	// 4. Future official 5.5.0 (unknown BuildID) -> StatusUnknownOrNewer (NEVER downgrade!)
	_ = os.WriteFile(engine, makeFakeELFWithBuildID(t, true, "55005500550055005500550055005500550055ab"), 0o644)
	st, _, _, err = Check(Env{EngineBin: engine, Compatible: compat})
	if err != nil || st != StatusUnknownOrNewer {
		t.Fatalf("future 5.5.0: st=%v err=%v", st, err)
	}

	// 5. Gen-1 board -> StatusUnknownOrNewer
	_ = os.WriteFile(compat, []byte("inmusic,jp07\x00"), 0o644)
	st, prefix, _, err = Check(Env{EngineBin: engine, Compatible: compat})
	if err != nil || st != StatusUnknownOrNewer || prefix != "" {
		t.Fatalf("gen1: st=%v prefix=%q err=%v", st, prefix, err)
	}
}

func TestStageDownloadsVerifiesReusesAndRejectsCorruptionOrLowSpace(t *testing.T) {
	dir := t.TempDir()
	compat := filepath.Join(dir, "compatible")
	engine := filepath.Join(dir, "Engine")
	_ = os.WriteFile(compat, []byte("inmusic,jp24\x00"), 0o644)
	_ = os.WriteFile(engine, makeFakeELFWithBuildID(t, true, "040335918db1144f0c3452d6f23088d3c3a94613"), 0o644)

	payload := bytes.Repeat([]byte("AZ04-OFFICIAL-540-"), 2048)
	sum := sha256.Sum256(payload)
	wantHex := hex.EncodeToString(sum[:])

	hits := 0
	serveBad := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/PRIME4G2-5.4.0-Update.img" {
			http.NotFound(w, r)
			return
		}
		if serveBad {
			_, _ = w.Write([]byte("corrupted-bytes"))
			return
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dst := filepath.Join(dir, "data", "az01-update.img")
	env := Env{
		EngineBin:    engine,
		Compatible:   compat,
		BaseURL:      srv.URL + "/",
		HTTP:         srv.Client(),
		AvailBytes:   func(string) (uint64, error) { return 2 << 30, nil },
		StockDigests: map[string]string{"PRIME4G2": wantHex},
	}

	// Low space rejected before writing.
	lowEnv := env
	lowEnv.AvailBytes = func(string) (uint64, error) { return 32 << 20, nil }
	if _, err := Stage(context.Background(), lowEnv, dst); err == nil || !strings.Contains(err.Error(), "free") {
		t.Fatalf("expected low-space error, got %v", err)
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("low-space failure left dst behind")
	}

	// Corrupt download rejected and .part removed.
	serveBad = true
	if _, err := Stage(context.Background(), env, dst); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	if _, err := os.Stat(dst + ".part"); err == nil {
		t.Fatal("corrupt download left .part behind")
	}

	// Clean download succeeds and writes exact bytes.
	serveBad = false
	hitsBefore := hits
	res, err := Stage(context.Background(), env, dst)
	if err != nil || res.Reused || res.FromMedia || res.Bytes != int64(len(payload)) {
		t.Fatalf("stage download failed: res=%+v err=%v", res, err)
	}
	if hits != hitsBefore+1 {
		t.Fatalf("expected 1 download hit, got %d", hits-hitsBefore)
	}

	// Second call reuses verified file without hitting CDN again.
	res2, err := Stage(context.Background(), env, dst)
	if err != nil || !res2.Reused || hits != hitsBefore+1 {
		t.Fatalf("expected cache reuse without network hit: res=%+v hits=%d err=%v", res2, hits, err)
	}

	// Offline USB media fallback succeeds even if CDN is unreachable.
	_ = os.Remove(dst)
	usbDir := filepath.Join(dir, "media", "USB1")
	_ = os.MkdirAll(usbDir, 0o755)
	_ = os.WriteFile(filepath.Join(usbDir, "PRIME4G2-5.4.0-Update.img"), payload, 0o644)
	offlineEnv := env
	offlineEnv.MediaRoot = filepath.Join(dir, "media")
	offlineEnv.BaseURL = "http://127.0.0.1:1/"
	res3, err := Stage(context.Background(), offlineEnv, dst)
	if err != nil || !res3.FromMedia || res3.Bytes != int64(len(payload)) {
		t.Fatalf("expected USB media fallback to succeed: res=%+v err=%v", res3, err)
	}
}
