package webui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/unix"
)

// Exercise public save semantics, not just name allocation. Every return value
// must point to that publisher's payload and the pre-existing song must survive.
func TestWiFiDropConcurrentPublication399(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "track.wav"), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	const writers = 8
	type result struct {
		name, payload string
		err           error
	}
	results := make(chan result, writers)
	start := make(chan struct{})
	var ready sync.WaitGroup
	ready.Add(writers)
	for i := range writers {
		go func() {
			payload := fmt.Sprintf("audio-%d", i)
			ready.Done()
			<-start
			name, err := saveDrop(dir, dir, "track.wav", strings.NewReader(payload))
			results <- result{name, payload, err}
		}()
	}
	ready.Wait()
	close(start)
	names := map[string]bool{"track.wav": true}
	for range writers {
		r := <-results
		if r.err != nil || names[r.name] {
			t.Errorf("duplicate/failed publication: name=%q err=%v", r.name, r.err)
			continue
		}
		names[r.name] = true
		b, err := os.ReadFile(filepath.Join(dir, r.name))
		if err != nil || string(b) != r.payload {
			t.Errorf("%s = %q, %v; want %q", r.name, b, err, r.payload)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "track.wav")); err != nil || string(b) != "original" {
		t.Fatalf("existing song changed: %q %v", b, err)
	}
}

func TestWiFiDropPublishFallback399(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, ".staged")
	if err := os.WriteFile(tmp, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "track.wav")
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	unsupported := func(string, string) error { return unix.EOPNOTSUPP }
	name, err := publishDrop(tmp, dir, "track.wav", unsupported, os.Link)
	if name != "track (2).wav" || err != nil {
		t.Fatalf("atomic hard-link fallback: %q %v", name, err)
	}
	if b, e := os.ReadFile(target); string(b) != "old" || e != nil {
		t.Fatalf("changed %q: %v", b, e)
	}
	for i, code := range []error{unix.EPERM, unix.EXDEV} {
		if err := os.WriteFile(tmp, []byte("next"), 0600); err != nil {
			t.Fatal(err)
		}
		other := fmt.Sprintf("unsupported-%d.wav", i)
		name, err = publishDrop(tmp, dir, other, unsupported, func(string, string) error { return code })
		if name != "" || !errors.Is(err, code) {
			t.Fatalf("unsupported drive: %q %v", name, err)
		}
		if _, e := os.Lstat(filepath.Join(dir, other)); !errors.Is(e, os.ErrNotExist) {
			t.Fatalf("unexpected visible target: %v", e)
		}
	}
}
