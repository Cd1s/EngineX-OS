package webui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/testaudio"
	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// A legacy helper offers no stream until it returns a finished-file URL.
// While transferring that file, the first request owns a Jobs-scoped download;
// a canceled deck waiter must not publish its prefix or abort another owner.
func TestAppleMusicStreamLegacyHelperPublication(t *testing.T) {
	var buf bytes.Buffer
	if err := testaudio.FLAC(&buf, testaudio.Song(2)); err != nil {
		t.Fatal(err)
	}
	for _, broken := range []bool{false, true} {
		t.Run(map[bool]string{false: "complete", true: "short-transfer"}[broken], func(t *testing.T) {
			ctx, timeout := context.WithTimeout(context.Background(), 10*time.Second)
			defer timeout()
			preparing, prepared := make(chan struct{}), make(chan struct{})
			header := make(chan struct{})
			unblock := make(chan struct{})
			defer func() {
				select {
				case <-unblock:
				default:
					close(unblock)
				}
			}()
			var prepares, gets atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/v1/download":
					if prepares.Add(1) == 1 {
						close(preparing)
					}
					select {
					case <-r.Context().Done():
						return
					case <-ctx.Done():
						return
					case <-prepared:
					}
					fmt.Fprint(w, `{"file":"/file","quality":{"lossless":true}}`)
				case "/file":
					first := gets.Add(1) == 1
					w.Header().Set("Content-Length", fmt.Sprint(buf.Len()))
					n := buf.Len() / 2
					w.Write(buf.Bytes()[:n])
					w.(http.Flusher).Flush()
					if first {
						close(header)
					}
					select {
					case <-r.Context().Done():
						return
					case <-ctx.Done():
						return
					case <-unblock:
					}
					if !broken {
						w.Write(buf.Bytes()[n:])
					}
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			dir := t.TempDir()
			j := NewJobs(Pipeline{Catalog: noCatalog{}, Deemix: &deemixclient.Client{DownloadDir: dir}})
			defer j.Close()
			am := &providers.AppleMusic{HelperURL: srv.URL}
			j.applemusic = func() *providers.AppleMusic { return am }
			track := providers.Track{ID: "9001", Provider: "applemusic"}
			type result struct {
				p   string
				err error
			}
			done := make(chan result, 1)
			go func() { p, e := j.FetchNoImport(ctx, track); done <- result{p, e} }()
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-preparing:
			}
			if gets.Load() != 0 || j.File(track) != "" {
				t.Fatal("legacy helper exposed bytes without a file URL")
			}
			close(prepared)
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-header:
			}
			if p := j.File(track); p != "" {
				t.Fatalf("partial file advertised as complete: %q", p)
			}
			select {
			case <-done:
				t.Fatal("published before full transfer")
			default:
			}
			other, skip := context.WithCancel(ctx)
			skip()
			if p, e := j.FetchNoImport(other, track); p != "" || !errors.Is(e, context.Canceled) {
				t.Fatalf("canceled waiter: %q, %v", p, e)
			}
			close(unblock)
			var res result
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case res = <-done:
			}
			if broken {
				if res.err == nil || res.p != "" || j.File(track) != "" {
					t.Fatal("premature EOF published as complete")
				}
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, e := range entries {
					if strings.HasPrefix(e.Name(), ".part-") || strings.HasSuffix(e.Name(), ".flac") {
						t.Fatalf("interrupted transfer left %s", e.Name())
					}
				}
			} else {
				if res.err != nil || res.p == "" {
					t.Fatalf("complete transfer: %q %v", res.p, res.err)
				}
				if p, e := j.FetchNoImport(ctx, track); e != nil || p != res.p {
					t.Fatalf("cache hit got %q, %v", p, e)
				}
			}
			if prepares.Load() != 1 || gets.Load() != 1 {
				t.Fatalf("helper called %d/%d times", prepares.Load(), gets.Load())
			}
		})
	}
}
