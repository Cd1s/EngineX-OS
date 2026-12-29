package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOfflineBundleRevisionTie(t *testing.T) {
	oldVersion := installerVersion
	t.Cleanup(func() { installerVersion = oldVersion })
	installerVersion = "dev" // exercise the offline cache fallback, not the matching installer sibling
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	o := &options{Repo: "Cd1s/EngineX-OS", Out: io.Discard}
	useRelease(o, srv)
	dir := t.TempDir()
	when := time.Unix(1700000000, 0)
	const prefix = "PRIME4PLUS"
	name := func(rev string) string {
		return prefix + "-5.4.0.6-EngineX-OS-Denon-PRIME-4-PLUS-JC11S" + rev + "-Update.img"
	}
	for _, rev := range []string{"-r10", "", "-r02", "-r09"} {
		p := filepath.Join(dir, name(rev))
		if err := os.WriteFile(p, []byte("synthetic image "+rev), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, when, when); err != nil {
			t.Fatal(err)
		}
	}
	// Equal timestamps (e.g. unpacked download) used to leave the alphabetically
	// earliest image first. The error must name the latest revision, never flash it.
	if got, err := fetchBundle(t.Context(), o, prefix, dir); got != "" || err == nil || !strings.Contains(err.Error(), name("-r10")) || !strings.Contains(err.Error(), "nothing flashed") {
		t.Errorf("equal timestamps, no signed list: got path %q, error %v; want r10 refused", got, err)
	}
	// A genuinely newer mtime still goes first (only ties change).
	p02 := filepath.Join(dir, name("-r02"))
	newer := when.Add(time.Second)
	if err := os.Chtimes(p02, newer, newer); err != nil {
		t.Fatal(err)
	}
	if got, err := fetchBundle(t.Context(), o, prefix, dir); got != "" || err == nil || !strings.Contains(err.Error(), name("-r02")) || !strings.Contains(err.Error(), "nothing flashed") {
		t.Errorf("distinct timestamps, no signed list: got path %q, error %v; want r02 refused", got, err)
	}
	if err := os.Chtimes(p02, when, when); err != nil {
		t.Fatal(err)
	}
	// A valid signed manifest is authoritative regardless of candidate ordering.
	writeSidecars(t, dir, map[string]string{name("-r09"): hexSHA([]byte("synthetic image -r09"))}, testReleasePriv, "v5.4.0.6-r9")
	if got, err := fetchBundle(t.Context(), o, prefix, dir); err != nil || got != filepath.Join(dir, name("-r09")) || o.release != "v5.4.0.6-r9" {
		t.Errorf("equal timestamps, signed r09: got path %q, release %q, error %v", got, o.release, err)
	}
}
