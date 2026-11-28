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

// swapDAV lists one file, /dav/swap.mp3, and answers its GETs.
type swapDAV struct {
	srv      *httptest.Server
	mu       sync.Mutex
	file     []byte
	listSize int // > 0: the listing reports this size instead of the file's
	gets     atomic.Int32
	failGET  atomic.Bool
}

func newSwapDAV(t *testing.T, file []byte) *swapDAV {
	d := &swapDAV{file: file}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		data, size := d.file, d.listSize
		d.mu.Unlock()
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
			d.gets.Add(1)
			if d.failGET.Load() {
				http.Error(w, "down", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", len(data)-1, len(data)))
			w.WriteHeader(http.StatusPartialContent)
			w.Write(data)
		}
	}))
	t.Cleanup(d.srv.Close)
	return d
}

func (d *swapDAV) set(file []byte, listSize int) {
	d.mu.Lock()
	d.file, d.listSize = file, listSize
	d.mu.Unlock()
}

// A size change makes the cached length unknown until a GET of the new file measures it.
func TestSelfHostedWebDAVSizeChangeForgetsTheCachedLength(t *testing.T) {
	short := makeProviderTestCBRMP3(80)   // ~2.09 s
	longer := makeProviderTestCBRMP3(240) // ~6.27 s
	d := newSwapDAV(t, short)
	ctx := context.Background()
	p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: d.srv.URL + "/dav/", Enabled: true}, nil)
	if got := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); got < 2000 || got > 2200 {
		t.Fatalf("first probe = %d ms, want ~2090", got)
	}

	// The file is replaced and its GET fails: the old 2.09 s is not an answer.
	d.set(longer, 0)
	d.failGET.Store(true)
	tracks, err := p.PlaylistTracks(ctx, "root")
	if err != nil || len(tracks) != 1 || tracks[0].DurationMS != 0 {
		t.Fatalf("listing after the size change = (%+v, %v), want one row without a length", tracks, err)
	}
	before := d.gets.Load()
	if got := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); got != 0 {
		t.Fatalf("probe after the size change with a failing GET = %d ms, want 0 (unknown)", got)
	}
	if d.gets.Load() == before {
		t.Fatal("probe after the size change answered from the cache without a GET")
	}
	d.failGET.Store(false)
	if got := p.ProbeWebDAVDurationMS(ctx, "/dav/swap.mp3"); got < 6000 || got > 6500 {
		t.Fatalf("probe once the GET works = %d ms, want ~6270", got)
	}
}

// A listing probe stores the size its GET saw, not the size the listing reported.
func TestSelfHostedWebDAVCacheKeepsTheSizeTheGETSaw(t *testing.T) {
	short := makeProviderTestCBRMP3(80) // ~2.09 s
	d := newSwapDAV(t, short)
	d.set(short, len(short)+417) // the listing is behind the file
	p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: d.srv.URL + "/dav/", Enabled: true}, nil)
	if _, err := p.PlaylistTracks(context.Background(), "root"); err != nil {
		t.Fatal(err)
	}
	p.mu.RLock()
	got := p.webdavDurCache["/dav/swap.mp3"]
	p.mu.RUnlock()
	if got.size != int64(len(short)) || got.durMS < 2000 || got.durMS > 2200 {
		t.Fatalf("cache after the listing = %+v, want ~2090 ms at the GET's size %d", got, len(short))
	}
}

// A range probe that ends after the whole file was measured never replaces that
// measurement for a file of the same size; a probe of a new size does.
func TestSelfHostedWebDAVLateProbeKeepsTheWholeFileLength(t *testing.T) {
	p := NewSelfHostedProvider(NASConfig{Protocol: "webdav", URL: "http://127.0.0.1:1/dav/", Enabled: true}, nil)
	p.CacheWebDAVDuration("/dav/a.mp3", 44408, 395900)
	p.putWebDAVDurationMS("/dav/a.mp3", 24744, 395900)
	if got, _ := p.cachedWebDAVDurationMS("/dav/a.mp3", 395900); got != 44408 {
		t.Fatalf("after a late probe of the same file = %d ms, want 44408", got)
	}
	p.putWebDAVDurationMS("/dav/a.mp3", 6270, 100000)
	if got, _ := p.cachedWebDAVDurationMS("/dav/a.mp3", 100000); got != 6270 {
		t.Fatalf("after a probe of a new size = %d ms, want 6270", got)
	}
}
