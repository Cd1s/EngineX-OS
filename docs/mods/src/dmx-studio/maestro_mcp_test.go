package dmxstudio

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
)

// fakeMaestroMCP answers the read-only tools the helper uses. sse switches the
// replies to a server-sent event stream, which Maestro may also use.
func fakeMaestroMCP(t *testing.T, sse bool) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	calls := []string{}
	cue := func(name string, duration float64, laser string) map[string]any {
		return map[string]any{"name": name, "duration": duration, "params": []map[string]any{
			{"zone": 1, "patternId": "Beam", "brightness": 0.4},
			{"zone": 3, "patternId": laser, "brightness": 0.6},
		}}
	}
	tools := map[string]any{
		"get_show_list": map[string]any{"selected": "b", "show": []map[string]any{
			{"id": "a", "name": "02 - WARM JOURNEY"}, {"id": "b", "name": "01 - CORE LIVE"}}},
		"get_fixture_groups": map[string]any{"fixtureGroup": []map[string]any{
			{"name": "Motion", "zone": 1, "enabled": true}, {"name": "Laser", "zone": 3, "enabled": true}}},
		"get_playback_state": map[string]any{"mode": "PATTERN_MODE_SHOW", "status": "PATTERN_STATUS_PLAYING",
			"showId": "b", "playIndex": 1, "currentCue": map[string]any{"name": "P01 - Peak White"}},
	}
	shows := map[string]any{
		"a": map[string]any{"id": "a", "name": "02 - WARM JOURNEY", "defaultDuration": 60,
			"cues": []any{cue("I01", 45, "All Black"), cue("I02", 0, "All Black")}},
		"b": map[string]any{"id": "b", "name": "01 - CORE LIVE", "defaultDuration": -1,
			"cues": []any{cue("U00", -1, "All Black"), cue("P01", -1, "Party"), cue("A01", -1, "All Black")}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			return
		}
		var req struct {
			ID     *int   `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("bad request %q", body)
			return
		}
		if req.Method != "initialize" && r.Header.Get("Mcp-Session-Id") != "session-1" {
			http.Error(w, "no session", http.StatusBadRequest)
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "session-1")
			result = map[string]any{"protocolVersion": "2025-03-26"}
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
			return
		case "tools/call":
			mu.Lock()
			calls = append(calls, req.Params.Name)
			mu.Unlock()
			value, ok := tools[req.Params.Name]
			if req.Params.Name == "get_show" {
				value, ok = shows[req.Params.Arguments["show_id"].(string)]
			}
			if !ok {
				result = map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": "unknown"}}}
				break
			}
			text, _ := json.Marshal(value)
			result = map[string]any{"content": []map[string]any{{"type": "text", "text": string(text)}}}
		}
		reply, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		if sse {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "event: message\ndata: "+string(reply)+"\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(reply)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func hostPort(t *testing.T, url string) (string, int) {
	t.Helper()
	host, port, err := net.SplitHostPort(url[len("http://"):])
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(port)
	return host, n
}

func TestPlaybackStatusKeepsActiveCueDuringTransitions(t *testing.T) {
	for _, status := range []string{"PATTERN_STATUS_CROSSFADING", "PATTERN_STATUS_TRANSITION_IN"} {
		if got := playbackStatus(status); got != "playing" {
			t.Errorf("%s: got %q, want playing", status, got)
		}
	}
}

func TestMaestroCatalogFromMCP(t *testing.T) {
	for _, sse := range []bool{false, true} {
		server, calls := fakeMaestroMCP(t, sse)
		host, port := hostPort(t, server.URL)
		cache := map[string]catalogShow{}
		catalog, err := readCatalog(context.Background(), host, port, cache, true)
		if err != nil {
			t.Fatalf("sse=%v: %v", sse, err)
		}
		if !catalog.Reachable || len(catalog.Shows) != 2 {
			t.Fatalf("sse=%v: catalog = %#v", sse, catalog)
		}
		warm, core := catalog.Shows[0], catalog.Shows[1]
		if !warm.Auto || warm.Seconds != 105 || warm.Laser || warm.Cues != 2 {
			t.Fatalf("journey summary = %#v (want auto 45 s + default 60 s, no laser)", warm)
		}
		if core.Auto || !core.Laser || core.Cues != 3 {
			t.Fatalf("core summary = %#v (want manual with laser)", core)
		}
		// Zone 1 at 40 % and the laser zone at 60 %: 40 for black-laser cues, 50 with the laser lit.
		if len(core.Energy) != 3 || core.Energy[0] != 40 || core.Energy[1] != 50 || core.Energy[2] != 40 {
			t.Fatalf("core energy = %v", core.Energy)
		}
		p := catalog.Playing
		if p == nil || p.Show != "01 - CORE LIVE" || p.Index != 2 || p.Count != 3 || p.Cue != "P01 - Peak White" || p.Status != "playing" || p.Energy == nil || *p.Energy != 50 {
			t.Fatalf("playing = %#v", p)
		}
		// A second round reuses cached show details and only asks for the list and playback.
		before := len(*calls)
		if _, err = readCatalog(context.Background(), host, port, cache, false); err != nil {
			t.Fatal(err)
		}
		if got := (*calls)[before:]; len(got) != 2 || got[0] != "get_show_list" || got[1] != "get_playback_state" {
			t.Fatalf("cached round called %v", got)
		}
	}
}

func TestMaestroCatalogIgnoresDisabledLaserGroup(t *testing.T) {
	zones := laserZonesOf([]mcpGroup{{Name: "Laser", Zone: 3, Enabled: false}, {Name: "Wash", Zone: 2, Enabled: true}})
	show := summarize(mcpShow{Cues: []mcpCue{{Duration: -1}}}, zones)
	if len(zones) != 0 || show.Laser {
		t.Fatalf("disabled laser group counted: zones=%v show=%#v", zones, show)
	}
}

func TestMaestroSettingsMCPPort(t *testing.T) {
	m, err := newMaestro(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if m.cfg.MCPPort != 8888 {
		t.Fatalf("default MCP port = %d", m.cfg.MCPPort)
	}
	cfg := m.cfg
	for _, port := range []int{0, 8888, 65535} {
		cfg.MCPPort = port
		if err := cfg.validate(); err != nil {
			t.Fatalf("port %d rejected: %v", port, err)
		}
	}
	for _, port := range []int{-1, 65536} {
		cfg.MCPPort = port
		if cfg.validate() == nil {
			t.Fatalf("port %d accepted", port)
		}
	}
}

func TestMaestroCueEnergy(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	// A peak cue: moving beams, a bright wash, a laser group left black, an energetic back row.
	peak := mcpCue{Params: []mcpParam{
		{Zone: 1, PatternID: "Beam", Brightness: .78, Motion: f(.65), MotionSpeed: f(.55)},
		{Zone: 2, PatternID: "Dance", Brightness: .85},
		{Zone: 3, PatternID: "All Black"},
		{Zone: 4, PatternID: "Energetic", Brightness: .62},
	}}
	calm := mcpCue{Params: []mcpParam{
		{Zone: 1, PatternID: "Beam", Brightness: .15, Motion: f(0), MotionSpeed: f(0)},
		{Zone: 2, PatternID: "Still", Brightness: .25},
		{Zone: 4, PatternID: "Still", Brightness: .15, Blackout: true},
	}}
	dark := mcpCue{Params: []mcpParam{{Zone: 1, PatternID: "All Black", Brightness: 1}, {Zone: 2, PatternID: "Still"}}}
	for _, c := range []struct {
		name string
		cue  mcpCue
		want int
	}{{"peak", peak, 71}, {"calm", calm, 15}, {"dark", dark, 0}} {
		if got := cueEnergy(c.cue); got != c.want {
			t.Errorf("%s energy = %d, want %d", c.name, got, c.want)
		}
	}
	// A blacked-out laser zone does not mark the show as a laser show.
	show := summarize(mcpShow{Cues: []mcpCue{{Params: []mcpParam{{Zone: 3, PatternID: "Party", Brightness: .6, Blackout: true}}}}}, map[int]bool{3: true})
	if show.Laser || len(show.Energy) != 1 || show.Energy[0] != 0 {
		t.Fatalf("blackout laser cue = %#v", show)
	}
}
