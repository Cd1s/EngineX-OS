package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestEnv(t *testing.T) (*Server, *httptest.Server, string) {
	t.Helper()
	tmp := t.TempDir()
	tokenFile := filepath.Join(tmp, "access-token")
	if err := os.WriteFile(tokenFile, []byte("Z2M5-PNQQ\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mediaDir := filepath.Join(tmp, "media")
	usbDir := filepath.Join(mediaDir, "USB_DJ")
	_ = os.MkdirAll(usbDir, 0o755)
	fakeTrack := filepath.Join(usbDir, "Fisher - Losing It.mp3")
	_ = os.WriteFile(fakeTrack, []byte("FAKE_MP3"), 0o644)

	stagedStream := filepath.Join(tmp, "staged_tidal.flac")
	_ = os.WriteFile(stagedStream, []byte("FAKE_FLAC"), 0o644)

	// Mock EngineX localhost :8080 WebUI + Tidal Gateway
	webui := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/enginex/ui":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"scope":         "tidal",
				"loggedIn":      []string{"tidal", "deezer", "soundcloud"},
				"tidalLoggedIn": true,
				"outputEq":      true,
				"autoMix":       true,
			})
		case "/v1/users/1/playlists":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"uuid": "pl-1", "title": "Tech House 2026", "numberOfTracks": 12},
				},
			})
		case "/v1/playlists/pl-1/tracks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": 9901, "title": "Rumble", "duration": 180, "bpm": 128, "artist": map[string]any{"name": "Fred again.."}},
				},
			})
		case "/v1/search":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tracks": map[string]any{
					"items": []map[string]any{
						{"id": 9902, "title": "Losing It", "duration": 240, "bpm": 125, "artist": map[string]any{"name": "FISHER"}},
					},
				},
			})
		case "/v1/enginex/stems/source":
			_ = json.NewEncoder(w).Encode(map[string]any{"path": stagedStream})
		case "/v1/enginex/automix/song":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"known": true, "lengthMs": 180000, "fromMs": 168000, "toMs": 176000, "beat": true, "bpm": 125,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(webui.Close)

	srv := newServer(filepath.Join(tmp, "state"), tokenFile, webui.URL, mediaDir, 17910, 8080)
	return srv, webui, fakeTrack
}

func TestAuthAndAccessCodeNormalization(t *testing.T) {
	srv, _, _ := setupTestEnv(t)
	h := srv.routes()

	// Rejected without token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/state", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Accepted via POST /api/v1/auth with lowercase without hyphen
	body := bytes.NewBufferString(`{"token":"z2m5pnqq"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth", body)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 auth, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		SessionToken string `json:"sessionToken"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.SessionToken == "" {
		t.Fatal("missing sessionToken")
	}

	// Session token unlocks /api/v1/state
	req = httptest.NewRequest(http.MethodGet, "/api/v1/state", nil)
	req.Header.Set("Authorization", "Bearer "+out.SessionToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 state, got %d", rec.Code)
	}
}

func TestLocalAndStreamingLibraryDiscovery(t *testing.T) {
	srv, _, _ := setupTestEnv(t)
	h := srv.routes()

	// Local USB drive scan fallback
	req := httptest.NewRequest(http.MethodGet, "/api/v1/library/tracks?q=fisher", nil)
	req.Header.Set("X-EngineX-Token", "Z2M5-PNQQ")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("local tracks failed: %d", rec.Code)
	}
	var loc struct {
		Tracks []TrackItem `json:"tracks"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &loc)
	if len(loc.Tracks) != 1 || loc.Tracks[0].Title != "Losing It" {
		t.Fatalf("unexpected local tracks: %+v", loc.Tracks)
	}

	// Streaming sources & playlists & search
	req = httptest.NewRequest(http.MethodGet, "/api/v1/streaming/sources", nil)
	req.Header.Set("X-EngineX-Token", "Z2M5-PNQQ")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("streaming sources failed: %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/streaming/search?source=tidal&q=losing", nil)
	req.Header.Set("X-EngineX-Token", "Z2M5-PNQQ")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("streaming search failed: %d", rec.Code)
	}
	var str struct {
		Tracks []TrackItem `json:"tracks"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &str)
	if len(str.Tracks) != 1 || str.Tracks[0].GatewayID != 9902 {
		t.Fatalf("unexpected streaming search: %+v", str.Tracks)
	}
}

func TestAutoMixStreamingQueueLifecycle(t *testing.T) {
	srv, _, _ := setupTestEnv(t)
	ctx := context.Background()

	// Seed QML bridge snapshot: Deck 1 playing at 165s / 180s (15s remaining), Deck 2 free
	srv.mu.Lock()
	srv.lastSnapAt = time.Now()
	srv.lastSnap = BridgeSnapshot{
		TS: nowMs(),
		Decks: []DeckState{
			{Deck: 1, Loaded: true, Playing: true, Title: "Track A", PosMs: 165000, LenMs: 180000, BPM: 125},
			{Deck: 2, Loaded: false, Playing: false},
			{Deck: 3, Loaded: false, Playing: false},
			{Deck: 4, Loaded: false, Playing: false},
		},
	}
	srv.mu.Unlock()

	// Queue a STREAMING track (TIDAL gateway ID 9901, no localPath yet!)
	item, err := srv.qm.Add(QueueItem{
		Source:    "tidal",
		Title:     "Rumble",
		Artist:    "Fred again..",
		GatewayID: 9901,
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	// Enable AutoMix
	on := true
	srv.qm.UpdateAutoMix(&on, nil, nil, nil, nil, nil)

	// Step 1: Should start staging streaming track via localhost gateway
	srv.qm.step(ctx)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, q, _ := srv.qm.Snapshot()
		if len(q) == 1 && q[0].Status == "ready" && q[0].LocalPath != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	_, q, _ := srv.qm.Snapshot()
	if q[0].Status != "ready" || q[0].LocalPath == "" {
		t.Fatalf("streaming track did not stage: %+v", q[0])
	}

	// Step 2: Should dispatch silent loadFile to Deck 2
	srv.qm.step(ctx)
	srv.mu.Lock()
	cmds := append([]BridgeCommand(nil), srv.cmdQueue...)
	srv.cmdQueue = nil
	srv.mu.Unlock()
	if len(cmds) != 1 || cmds[0].Action != "loadFile" || cmds[0].Deck != 2 {
		t.Fatalf("expected loadFile on Deck 2, got %+v", cmds)
	}

	// Confirm load completion from QML bridge
	srv.qm.HandleBridgeResults([]BridgeResult{{ID: cmds[0].ID, OK: true, Status: "loaded", Deck: 2}})

	// Step 3: Advance Deck 1 playhead into transition window (172s) -> should dispatch automixCrossfade!
	srv.mu.Lock()
	srv.lastSnap.Decks[0].PosMs = 172000
	srv.lastSnap.Decks[1].Loaded = true
	srv.mu.Unlock()
	srv.qm.step(ctx)

	srv.mu.Lock()
	cmds = append([]BridgeCommand(nil), srv.cmdQueue...)
	srv.cmdQueue = nil
	srv.mu.Unlock()
	if len(cmds) != 1 || cmds[0].Action != "automixCrossfade" || cmds[0].OutDeck != 1 || cmds[0].IntoDeck != 2 {
		t.Fatalf("expected automixCrossfade 1->2, got %+v", cmds)
	}

	// Confirm mix completion -> item moves to history!
	srv.qm.HandleBridgeResults([]BridgeResult{{ID: cmds[0].ID, OK: true, Status: "mixed", OutDeck: 1, IntoDeck: 2}})
	_, q, hist := srv.qm.Snapshot()
	if len(q) != 0 || len(hist) != 1 || hist[0].ID != item.ID {
		t.Fatalf("expected item moved to history, q=%d hist=%d", len(q), len(hist))
	}

	// Saved playlists roundtrip
	_, _ = srv.qm.Add(QueueItem{Source: "tidal", Title: "Saved Song", GatewayID: 9901}, false)
	pl, err := srv.qm.SaveCurrentAsPlaylist("Mi Sesión Club")
	if err != nil || pl.Name != "Mi Sesión Club" {
		t.Fatalf("save playlist failed: %v", err)
	}
	srv.qm.Clear()
	n, err := srv.qm.EnqueuePlaylist(pl.ID, true)
	if err != nil || n != 1 {
		t.Fatalf("enqueue playlist failed: n=%d err=%v", n, err)
	}
}
