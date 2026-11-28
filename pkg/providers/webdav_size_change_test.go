package providers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

// A size change makes the cached length unknown until a GET of the new file measures
// it, and the cache keeps the size that GET saw.
func TestSelfHostedWebDAVSizeChangeForgetsTheCachedLength(t *testing.T) {
	short := makeProviderTestCBRMP3(80)   // ~2.09 s
	longer := makeProviderTestCBRMP3(240) // ~6.27 s
	var mu sync.Mutex
	file, listSize := short, 0 // listSize > 0: the listing reports that size instead
	var gets atomic.Int32
	var failGET atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		data, size := file, listSize
		mu.Unlock()
		if size == 0 {
			size = len(data)
		}
		switch r.Method {
		case "PROPFIND":
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprintf(w, `<?xml version="1.0"?><D:multistatus xmlns:D="DAV:">
  <D:response><D:href>/dav/</D:href><D:propstat><D:prop><D:resourcetype><D:collection/></D:resourcetype></D:prop></D:propstat></D:response>
  <D:response><D:href>/dav/swap.mp3</D:href><D:propstat><D:prop><D:getcontentlength>%d</D:getcontentlength></D:prop></D:propstat></D:response>
</D:multistatus>`, size)
		case http.MethodGet:
			gets.Add(1)
			if failGET.Load() {
				http.Error(w, "down", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", len(data)-1, len(data)))
			w.WriteHeader(http.StatusPartialContent)
			w.Write(data)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: srv.URL + "/dav/", Enabled: true}, nil)
	if d := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); d < 2000 || d > 2200 {
		t.Fatalf("first probe = %d ms, want ~2090", d)
	}

	// The file is replaced and its GET fails: the old 2.09 s is not an answer.
	mu.Lock()
	file = longer
	mu.Unlock()
	failGET.Store(true)
	tracks, err := p.PlaylistTracks(ctx, "root")
	if err != nil || len(tracks) != 1 || tracks[0].DurationMS != 0 {
		t.Fatalf("listing after the size change = (%+v, %v), want one row without a length", tracks, err)
	}
	before := gets.Load()
	if d := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); d != 0 {
		t.Fatalf("probe after the size change with a failing GET = %d ms, want 0 (unknown)", d)
	}
	if gets.Load() == before {
		t.Fatal("probe after the size change answered from the cache without a GET")
	}
	failGET.Store(false)
	if d := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); d < 6000 || d > 6500 {
		t.Fatalf("probe once the GET works = %d ms, want ~6270", d)
	}

	// The listing reports a size the GET does not see: the cache keeps the GET's size.
	mu.Lock()
	file, listSize = short, len(short)+417
	mu.Unlock()
	if _, err := p.PlaylistTracks(ctx, "root"); err != nil {
		t.Fatal(err)
	}
	p.mu.RLock()
	got := p.webdavDurCache["/dav/swap.mp3"]
	p.mu.RUnlock()
	if got.size != int64(len(short)) || got.durMS < 2000 || got.durMS > 2200 {
		t.Fatalf("cache after a stale listing size = %+v, want ~2090 ms at the GET's size %d", got, len(short))
	}
}
