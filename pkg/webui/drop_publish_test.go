package webui

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

func TestWiFiDropConcurrentPublication(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		t.Run(fmt.Sprintf("fallback=%t", fallback), func(t *testing.T) {
			dir := t.TempDir()
			type result struct {
				name string
				err  error
			}
			const writers = 8
			var ready sync.WaitGroup
			ready.Add(writers)
			start := make(chan struct{})
			done := make(chan result, writers)
			for i := range writers {
				from := filepath.Join(dir, fmt.Sprintf("pending-%d", i))
				if err := os.WriteFile(from, []byte{byte(i)}, 0600); err != nil {
					t.Fatal(err)
				}
				go func() {
					ready.Done()
					<-start
					var r result
					if fallback {
						r.name, r.err = publishDropUsing(from, dir, "track.wav", func(string, string) error { return syscall.EOPNOTSUPP })
					} else {
						r.name, r.err = publishDrop(from, dir, "track.wav")
					}
					done <- r
				}()
			}
			ready.Wait()
			close(start)
			names := map[string]bool{}
			payloads := map[byte]bool{}
			for range writers {
				r := <-done
				if r.err != nil || names[r.name] {
					t.Fatalf("publication: %+v", r)
				}
				names[r.name] = true
				b, err := os.ReadFile(filepath.Join(dir, r.name))
				if err != nil || len(b) != 1 || payloads[b[0]] {
					t.Fatalf("read %q: %v, %v", r.name, b, err)
				}
				payloads[b[0]] = true
			}
		})
	}
}
