package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Each SoundCloud instance owns its Go+ cache. Two decks logged into accounts
// with different subscriptions must not overwrite each other's answer.
func TestSoundCloudHasGoPlusIsPerInstance(t *testing.T) {
	newServer := func(product string) (*httptest.Server, *int32) {
		var hits int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&hits, 1)
			io.WriteString(w, `{"id":1,"consumer_subscription":{"product":{"id":"`+product+`"}}}`)
		}))
		return srv, &hits
	}
	highSrv, highHits := newServer("high_tier")
	defer highSrv.Close()
	freeSrv, freeHits := newServer("free")
	defer freeSrv.Close()

	for _, u := range []string{highSrv.URL, freeSrv.URL} {
		scWebMu.Lock()
		scWebIDs[u] = scWebIDEntry{id: "0123456789abcdef0123456789abcdef", fetchedAt: time.Now()}
		scWebMu.Unlock()
	}
	t.Cleanup(func() {
		scWebMu.Lock()
		delete(scWebIDs, highSrv.URL)
		delete(scWebIDs, freeSrv.URL)
		scWebMu.Unlock()
	})

	high := &SoundCloud{BaseURL: highSrv.URL, WebURL: highSrv.URL, SiteURL: highSrv.URL, Token: "high-token"}
	free := &SoundCloud{BaseURL: freeSrv.URL, WebURL: freeSrv.URL, SiteURL: freeSrv.URL, Token: "free-token"}

	// Warm each cache, then hammer both instances. A shared cache would let one
	// instance answer for the other.
	if !high.HasGoPlus(context.Background()) {
		t.Fatal("Go+ account reported as free")
	}
	if free.HasGoPlus(context.Background()) {
		t.Fatal("free account reported as Go+")
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				if !high.HasGoPlus(context.Background()) {
					t.Error("Go+ account reported as free")
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				if free.HasGoPlus(context.Background()) {
					t.Error("free account reported as Go+")
					return
				}
			}
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt32(highHits); got != 1 {
		t.Fatalf("Go+ /me requested %d times, want 1 (cached)", got)
	}
	if got := atomic.LoadInt32(freeHits); got != 1 {
		t.Fatalf("free /me requested %d times, want 1 (cached)", got)
	}
}

// The public client ID is cached by site, but a stale entry (TTL expired or an
// explicit renew after a 401) must be fetched again instead of looping on 401s.
func TestSoundCloudWebClientIDExpiresAndRenews(t *testing.T) {
	var hits int32
	var mu sync.Mutex
	current := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			io.WriteString(w, `<html><script src="`+base+`/bundle.js"></script></html>`)
		case "/bundle.js":
			atomic.AddInt32(&hits, 1)
			mu.Lock()
			id := current
			mu.Unlock()
			io.WriteString(w, `client_id:"`+id+`"`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	// site() prefers SiteURL; point it at the test server's own address.
	realSite := srv.URL
	base = realSite
	sc := &SoundCloud{SiteURL: realSite}
	ctx := context.Background()

	if _, err := sc.webClientID(ctx, false); err != nil {
		t.Fatalf("first lookup: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("first lookup hit the bundle %d times, want 1", got)
	}
	if id, err := sc.webClientID(ctx, false); err != nil || id != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("cached lookup = %q, %v", id, err)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("cached lookup hit the bundle %d times, want 1", got)
	}

	mu.Lock()
	current = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	mu.Unlock()
	scWebMu.Lock()
	entry := scWebIDs[realSite]
	entry.fetchedAt = time.Now().Add(-scWebIDTTL - time.Minute)
	scWebIDs[realSite] = entry
	scWebMu.Unlock()
	if id, err := sc.webClientID(ctx, false); err != nil || id != "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
		t.Fatalf("expired lookup = %q, %v; want the fresh id", id, err)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("expired lookup hit the bundle %d times, want 2", got)
	}

	mu.Lock()
	current = "cccccccccccccccccccccccccccccccc"
	mu.Unlock()
	if id, err := sc.webClientID(ctx, true); err != nil || id != "cccccccccccccccccccccccccccccccc" {
		t.Fatalf("renewed lookup = %q, %v; want the fresh id", id, err)
	}
	if got := atomic.LoadInt32(&hits); got != 3 {
		t.Fatalf("renewed lookup hit the bundle %d times, want 3", got)
	}

	scWebMu.Lock()
	delete(scWebIDs, realSite)
	scWebMu.Unlock()
}
