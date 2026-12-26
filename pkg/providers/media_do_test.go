package providers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// A NAS client's Timeout covered the whole download: a large file on a slow link could
// never be loaded. It bounds silence now, not the length of a transfer that moves.
func TestNASDownloadOutlastsClientTimeoutWhileMoving(t *testing.T) {
	chunk := strings.Repeat("a", 1024)
	const chunks = 12
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/flac")
		for range chunks {
			_, _ = io.WriteString(w, chunk)
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	})
	srv := httptest.NewServer(handler)
	defer srv.Close()
	for protocol, id := range map[string]string{"webdav": "/set.flac", "subsonic": "42", "plex": "/library/parts/1/file.flac"} {
		t.Run(protocol, func(t *testing.T) {
			p := NewSelfHostedProvider(NASConfig{Protocol: protocol, URL: srv.URL}, &http.Client{Timeout: 500 * time.Millisecond})
			path, err := p.DownloadTrack(context.Background(), id, t.TempDir())
			if err != nil {
				t.Fatalf("a moving download was cut off: %v", err)
			}
			if st, err := os.Stat(path); err != nil || st.Size() != int64(chunks*len(chunk)) {
				t.Fatalf("downloaded file: %v, %v", st, err)
			}
		})
	}
}

func TestNASDownloadStillEndsWhenTheServerGoesSilent(t *testing.T) {
	for _, when := range []string{"before the answer", "mid-body"} {
		t.Run(when, func(t *testing.T) {
			release := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if when == "mid-body" {
					w.Header().Set("Content-Length", "4096")
					_, _ = io.WriteString(w, "fLaC")
					w.(http.Flusher).Flush()
				}
				select {
				case <-release:
				case <-r.Context().Done():
				}
			}))
			defer srv.Close()
			defer close(release)
			p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: srv.URL}, &http.Client{Timeout: 300 * time.Millisecond})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			dir := t.TempDir()
			path, err := p.DownloadTrack(ctx, "/set.flac", dir)
			if err == nil || path != "" || ctx.Err() != nil {
				t.Fatalf("silent server: path=%q err=%v ctx=%v", path, err, ctx.Err())
			}
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Fatalf("partial files left: %v", left)
			}
		})
	}
}

// The connection of a song that a deck plays already brings nothing any more, without being cut: the unit has changed its access point. The
// song goes on over a new one, from the byte it was at. A load that nobody plays yet ends as before.
func TestASongThatIsPlayedLeavesASilentConnection(t *testing.T) {
	quiet := lineQuiet
	lineQuiet = 100 * time.Millisecond
	defer func() { lineQuiet = quiet }()
	song := bytes.Repeat([]byte("abcdefgh"), 100_000)
	for _, played := range []bool{true, false} {
		var asked []string
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			asked = append(asked, r.Header.Get("Range"))
			w.Header().Set("ETag", `"one"`)
			from := 0
			if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &from); err == nil {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(song)-1, len(song)))
				w.Header().Set("Content-Length", fmt.Sprint(len(song)-from))
				w.WriteHeader(http.StatusPartialContent)
			} else {
				w.Header().Set("Content-Length", fmt.Sprint(len(song)))
			}
			to := min(len(song), from+300_000)
			_, _ = w.Write(song[from:to])
			w.(http.Flusher).Flush()
			if to < len(song) {
				select {
				case <-release:
				case <-r.Context().Done():
				}
			}
		}))
		p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: srv.URL}, &http.Client{Timeout: 400 * time.Millisecond})
		start := time.Now()
		path, err := p.DownloadTrack(WithLinePatienceWhile(t.Context(), func() bool { return played }), "/one.flac", t.TempDir())
		took := time.Since(start)
		close(release)
		srv.Close()
		if !played {
			if err == nil || len(asked) != 1 {
				t.Fatalf("nobody plays it: %v, asked %v", err, asked)
			}
			continue
		}
		if err != nil || len(asked) != 3 || asked[1] != "bytes=300000-" || asked[2] != "bytes=600000-" || took > 5*time.Second {
			t.Fatalf("after %v: %v, asked %v", took, err, asked)
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, song) {
			t.Fatalf("%d of %d bytes, %v", len(got), len(song), err)
		}
	}
}
