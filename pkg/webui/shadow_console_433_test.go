package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"
)

// Both player senders post BOTH role slots, even when neither has a song.
// Exercise their on-wire replies to real console asks independently of HTTP timing.
func TestConsole433ThreeUnits(t *testing.T) {
	c, _ := csConsole(t, true)
	csPost(t, c, 1)
	left := clNewUnit(t, "jp07", "192.0.2.13")
	right := clNewUnit(t, "jp07", "192.0.2.24")
	settings := func(u *clUnit, row bool, mode string) {
		t.Helper()
		flag := 0
		if row {
			flag = 1
		}
		conf := fmt.Sprintf("four_deck_waveform=1\nconsole_decks=%d\nshadow_mode=%s\n", flag, mode)
		if err := os.WriteFile(u.s.uiDir()+"/settings.conf", []byte(conf), 0600); err != nil {
			t.Fatal(err)
		}
		u.s.applyShadowFlags(u.s.loadUI())
	}
	settings(left, true, "auto")
	settings(right, true, "auto")
	publish := func(u *clUnit, slots []int) {
		var ds []deckState
		for i, slot := range slots {
			ds = append(ds, deckState{Deck: slot, Active: i == 0, Link: u.ip})
		}
		w := httptest.NewRecorder()
		u.s.decksPost(w, httptest.NewRequest("POST", "/v1/enginex/decks", bytes.NewReader(mustJSON(t, ds))))
		if w.Code != 200 {
			t.Fatalf("post %d", w.Code)
		}
	}
	pull := func(to *clUnit, from *Server, ip string) {
		suffix := ""
		if to.s.shadow.askConsole.Load() {
			suffix = "?console=1"
		}
		r := httptest.NewRequest("GET", "/peer/decks"+suffix, nil)
		r.RemoteAddr = to.ip + ":8080"
		w := httptest.NewRecorder()
		from.peerDecksGet(w, r)
		var body struct{ Decks []deckState }
		if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		console, players := splitConsole(body.Decks)
		sh := to.s.shadow
		sh.mu.Lock()
		defer sh.mu.Unlock()
		if len(console) > 0 {
			sh.takeConsole(ip, console, time.Now())
		}
		sh.takePeer(ip, players, time.Now())
		// Seed an exact, already-fetched asset so currentShadowDisplay is tested through
		// to selection of the actual asset, without any remote I/O or a fake waveform.
		cache := &sh.display
		cache.mu.Lock()
		defer cache.mu.Unlock()
		for _, p := range sh.consoleDecks {
			e := cache.claim(displayPeerID(p), time.Now())
			e.asset = &shadowDisplayAsset{Title: "PRIME 4", Key: displayTrackKey(p)}
		}
	}
	publish(left, []int{1, 3})
	publish(right, []int{2, 4})
	const consoleIP = "192.0.2.12"
	pull(left, c, consoleIP)
	pull(right, c, consoleIP)
	pull(left, right.s, right.ip)
	pull(right, left.s, left.ip)
	var prior = map[*clUnit]string{}
	check := func(u *clUnit, role string, want int, placeholders bool) {
		t.Helper()
		if err := os.WriteFile(fourDeckRolePath, []byte(role), 0600); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"auto", "engine", "cdj"} {
			settings(u, u.s.shadow.askConsole.Load(), mode)
			out := u.s.shadowComposeMode(mode, role, time.Now())
			if want == 0 && prior[u] != "" {
				w := httptest.NewRecorder()
				u.s.shadowDisplayGet(w, httptest.NewRequest("GET", prior[u], nil))
				if w.Code != 404 {
					t.Fatalf("%s: disabled/reassigned console asset status %d", mode, w.Code)
				}
			}
			seen := [5]bool{}
			actual := 0
			for _, d := range out {
				if seen[d.Deck] {
					t.Fatalf("role=%s mode=%s duplicate lane %d", role, mode, d.Deck)
				}
				seen[d.Deck] = true
				if d.Console != 0 {
					actual = d.Deck
					if d.Console != 1 || d.Model != "PRIME4" || !d.Playing || !d.DisplayOnly || d.Path != "" || d.Net != "" || d.Active || d.Master == nil || *d.Master {
						t.Fatalf("bad console owner/state: %+v", d)
					}
					for _, key := range []string{d.Key, "retired-key"} {
						r := httptest.NewRequest("GET", "/v1/enginex/shadow/display?deck="+strconv.Itoa(d.Deck)+"&key="+url.QueryEscape(key), nil)
						e, served := u.s.currentShadowDisplay(r)
						if key == d.Key {
							prior[u] = r.URL.String()
							if e == nil || e.asset == nil || e.asset.Title != "PRIME 4" || e.asset.Key != key || served.Console != 1 {
								t.Fatalf("role=%s mode=%s console asset missing/wrong on %d: %v", role, mode, d.Deck, e)
							}
						} else if e != nil || served.Console != 0 {
							t.Fatal("retired key resolved")
						}
					}
				}
			}
			if actual != want || placeholders && len(out) != 2 {
				t.Fatalf("role=%s mode=%s console lane=%d want=%d, output=%+v", role, mode, actual, want, out)
			}
		}
	}
	check(left, "13", 2, true)
	check(right, "24", 1, true)
	settings(right, false, "auto")
	pull(left, right.s, right.ip) // remote flag does not suppress ordinary player publishing
	check(right, "24", 0, true)
	check(left, "13", 2, true)
	settings(right, true, "auto")
	pull(right, c, consoleIP)
	check(right, "24", 1, true)
	left.s.shadow.mu.Lock()
	left.s.shadow.takePeer(right.ip, nil, time.Now())
	left.s.shadow.mu.Unlock()
	check(left, "13", 2, false) // disconnect: same console, same lane
	// Occupied lanes take back ownership; the old valid URL must no longer resolve.
	right.post(t, clDeck{deck: 2, title: "B2"}, clDeck{deck: 4, title: "B4"})
	pull(left, right.s, right.ip)
	check(left, "13", 0, true)
}

func TestConsole433OccupiedSibling(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		d    deckState
	}{
		{"paused title", deckState{Title: "paused"}},
		{"playing", deckState{Playing: true}},
		{"network only", deckState{Net: "net://peer/volume/unresolved.flac"}},
		{"loading", deckState{Loading: true}},
		{"song loading", deckState{SongLoading: true}},
		{"duration only", deckState{DurationMS: 90000}},
		{"metadata only", deckState{MetadataOnly: true}},
		{"stream URI only", deckState{StreamURI: "streaming://example/track"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := clNewUnit(t, "jp07", "192.0.2.13")
			sh := u.s.shadow
			sh.askConsole.Store(true)
			sh.takeConsole("127.0.0.1", []deckState{{Deck: 1, Model: "PRIME4", Net: "net://console/test.flac", Playing: true}}, now)
			// Duplicate source roles 13+13: remapped source 1 owns lane 2, source 3 maps to lane 4.
			busy := tc.d
			busy.Deck = 1
			sh.takePeer("127.0.0.2", []deckState{busy, {Deck: 3, Active: true}}, now)
			for _, mode := range []string{"auto", "engine", "cdj"} {
				ds := u.s.shadowComposeMode(mode, "13", now)
				if len(ds) != 2 || ds[0].Src != 1 || ds[0].Deck != 2 || ds[0].Console != 0 || ds[1].Deck != 4 || ds[1].Console != 1 {
					t.Fatalf("%s: wrong loaded/empty priority: %+v", mode, ds)
				}
			}
			busy.Deck = 3
			sh.takePeer("127.0.0.2", []deckState{{Deck: 1, Title: "already loaded"}, busy}, now)
			for _, mode := range []string{"auto", "engine", "cdj"} {
				ds := u.s.shadowComposeMode(mode, "13", now)
				if len(ds) != 2 || ds[0].Console != 0 || ds[1].Console != 0 {
					t.Fatalf("%s: occupied sibling evicted: %+v", mode, ds)
				}
			}
		})
	}
}

// A cached paused console is not an idle Engine lane. A local toggle may leave
// the peer version unchanged: the old idle client's next request needs the body.
func TestConsole433PausedConsoleIsNotIdle(t *testing.T) {
	u := clNewUnit(t, "jp07", "192.0.2.13")
	if err := os.WriteFile(fourDeckRolePath, []byte("13"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.s.uiDir()+"/settings.conf", []byte("four_deck_waveform=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sh := u.s.shadow
	now := time.Now()
	sh.takeConsole("127.0.0.1", []deckState{{Deck: 1, Key: "paused", Model: "PRIME4", Link: "console"}}, now)
	p := sh.consoleDecks[1]
	sh.display.claim(displayPeerID(p), now).asset = &shadowDisplayAsset{Key: displayTrackKey(p)}
	req := func(suffix string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/v1/enginex/shadow"+suffix, nil)
		ctx, cancel := context.WithCancel(r.Context())
		cancel() // finish only the poll wait immediately
		w := httptest.NewRecorder()
		u.s.shadowGet(w, r.WithContext(ctx))
		return w
	}
	if w := req(""); w.Header().Get("X-Shadow-Idle") != "1" {
		t.Fatal("empty receiver must stay eligible for idle replies")
	}
	if err := os.WriteFile(u.s.uiDir()+"/settings.conf", []byte("four_deck_waveform=1\nconsole_decks=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	u.s.applyShadowFlags(u.s.loadUI())
	sh.mu.Lock()
	ver := sh.ver
	sh.mu.Unlock()
	w := req(fmt.Sprintf("?ver=%d&idle=1", ver))
	var body struct{ Decks []deckState }
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Decks) != 1 || body.Decks[0].Console != 1 || w.Header().Get("X-Shadow-Unchanged") != "" || w.Header().Get("X-Shadow-Idle") != "" {
		t.Fatalf("paused console not published: %+v headers=%v", body, w.Header())
	}
}
