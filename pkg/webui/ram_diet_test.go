package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestBroadcastIdleZeroAlloc(t *testing.T) {
	s := New(Config{AccessToken: "tok", UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	defer s.Close()
	s.RegisterBroadcastRoutes()

	if s.BroadcastEnabled() {
		t.Fatal("broadcast unexpectedly enabled by default")
	}
	if s.loadedBroadcaster() != nil {
		t.Fatal("BroadcastEnabled instantiated Broadcaster while disabled")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/broadcast", nil)
	req.Header.Set("Authorization", "Bearer tok")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/broadcast: %d %s", w.Code, w.Body.String())
	}
	if s.loadedBroadcaster() != nil {
		t.Fatal("GET /api/broadcast instantiated Broadcaster while disabled")
	}

	req = httptest.NewRequest(http.MethodGet, "/live.wav", nil)
	w = httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /live.wav while disabled = %d, want 503", w.Code)
	}
	if s.loadedBroadcaster() != nil {
		t.Fatal("GET /live.wav instantiated Broadcaster while disabled")
	}
}

func TestArtCacheTotalByteBudgetAndClear(t *testing.T) {
	e := newRbxEnv(t, nil)
	bigCover := append(bytes.Clone(testJPEG), make([]byte, 350<<10)...)
	art := map[uint32][]byte{}
	for i := uint32(1); i <= 20; i++ {
		art[i] = bigCover
	}
	useArtLink(nil, art)
	g := e.s.tidal
	for i := 1; i <= 20; i++ {
		if g.artBytes(context.Background(), "rekordbox-art://127.0.0.1/"+strconv.Itoa(i)) == nil {
			t.Fatalf("cover %d fetch failed", i)
		}
	}
	g.artMu.Lock()
	totalBytes := g.artCacheBytes
	entries := len(g.artCache)
	ages := len(g.artAge)
	g.artMu.Unlock()
	if totalBytes > maxArtCacheBytes || entries != ages {
		t.Fatalf("artCache exceeded budget: bytes=%d max=%d entries=%d ages=%d", totalBytes, maxArtCacheBytes, entries, ages)
	}
	g.clearArtCache()
	g.artMu.Lock()
	if len(g.artCache) != 0 || len(g.artAge) != 0 || g.artCacheBytes != 0 {
		g.artMu.Unlock()
		t.Fatal("clearArtCache did not empty cache")
	}
	g.artMu.Unlock()
}

func TestBrowseAndSearchCacheBoundsAndClear(t *testing.T) {
	if browseMemoryBytes > 4<<20 {
		t.Fatalf("browseMemoryBytes = %d, want <= 4MiB", browseMemoryBytes)
	}
	sc := newSearchCache()
	blob := make([]byte, 256<<10)
	for i := 0; i < searchCacheMaxEntries+8; i++ {
		sc.mu.Lock()
		sc.insert(browseKey("spotify", "s", "tracks", strconv.Itoa(i)), &browseEntry{data: blob, used: time.Now()})
		sc.mu.Unlock()
	}
	sc.mu.Lock()
	if sc.bytes > searchCacheMaxBytes || len(sc.entries) > searchCacheMaxEntries {
		sc.mu.Unlock()
		t.Fatalf("searchCache exceeded budget: bytes=%d entries=%d", sc.bytes, len(sc.entries))
	}
	sc.mu.Unlock()

	sc.clearMemory()
	sc.mu.Lock()
	if len(sc.entries) != 0 || sc.bytes != 0 {
		sc.mu.Unlock()
		t.Fatal("searchCache.clearMemory did not release entries")
	}
	sc.mu.Unlock()
}

func TestShadowLazyDebugAndRelease(t *testing.T) {
	uiDir := t.TempDir()
	os.WriteFile(filepath.Join(uiDir, "settings.conf"), []byte("four_deck_waveform=1\n"), 0o600)
	s := New(Config{AccessToken: "tok", UIDir: uiDir, StateDir: t.TempDir()}, nil)
	defer s.Close()

	// Debug ring starts nil while debugTelemetry is off.
	s.shadow.dbg.mu.Lock()
	if s.shadow.dbg.ring != nil {
		s.shadow.dbg.mu.Unlock()
		t.Fatal("shadowDebug ring eagerly allocated at startup")
	}
	s.shadow.dbg.mu.Unlock()

	s.shadow.dbg.set(true)
	s.shadow.dbg.event("test", map[string]any{"ok": true})
	s.shadow.dbg.mu.Lock()
	if len(s.shadow.dbg.ring) != 400 {
		s.shadow.dbg.mu.Unlock()
		t.Fatalf("debug ring len = %d, want 400", len(s.shadow.dbg.ring))
	}
	s.shadow.dbg.mu.Unlock()

	s.shadow.dbg.set(false)
	s.shadow.dbg.mu.Lock()
	if s.shadow.dbg.ring != nil {
		s.shadow.dbg.mu.Unlock()
		t.Fatal("shadowDebug ring not cleared on disable")
	}
	s.shadow.dbg.mu.Unlock()

	// Turning FourDeckWaveform off releases display caches.
	s.shadow.display.mu.Lock()
	s.shadow.display.entries = map[string]*shadowDisplayEntry{"k": {at: time.Now()}}
	s.shadow.display.mu.Unlock()
	s.uiMu.Lock()
	v := s.loadUI()
	v.FourDeckWaveform = false
	err := s.saveUI(v)
	s.uiMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	s.shadow.display.mu.Lock()
	if s.shadow.display.entries != nil {
		s.shadow.display.mu.Unlock()
		t.Fatal("display cache not released when FourDeckWaveform disabled")
	}
	s.shadow.display.mu.Unlock()
}

func TestProlinkDiagOffDoesNotFailUDP50000(t *testing.T) {
	d := prolinkDiag{
		Interfaces: []diagIface{
			{Name: "eth0", Up: true, IPv4: "192.0.2.10"},
		},
		Ports: []diagPort{
			{Proto: "udp", Port: 50000, Role: "discovery", Listening: false},
			{Proto: "udp", Port: 50001, Role: "beat", Listening: false},
			{Proto: "udp", Port: 50002, Role: "status", Listening: false},
		},
	}
	d.Settings.ProlinkShare = false
	for _, c := range d.checks() {
		if c.Level == "FAIL" && (c.Item == "udp 50000" || c.Item == "udp 50001" || c.Item == "udp 50002") {
			t.Fatalf("closed port %s reported FAIL while prolink_share=0: %+v", c.Item, c)
		}
	}
	raw, err := json.Marshal(d.checks())
	if err != nil || bytes.Contains(raw, []byte("50000")) && net.ParseIP("192.0.2.10") == nil {
		t.Fatal(err)
	}
}
