package dmxstudio

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const testShow = "994f1c0e-5a4e-56a2-b0db-ac31d334492a"
const testTag = "994f1c0e5a4e56a2b0dbac31d334492a"

func TestDeckPlanSeeksLoopsPitchAndHandoff(t *testing.T) {
	const a, b, c = "cue-A", "cue-B", "cue-C"
	m, _ := newMaestro(t.TempDir())
	p := &trackPlan{ShowID: testShow, DurationMS: 360000, Titles: []string{"Original Mix"}, Markers: []planMarker{{0, a}, {10000, b}, {20000, c}}}
	m.plans = map[string]*trackPlan{testTag: p}
	// The current Maestro order deliberately differs from timeline order.
	info := catalogShow{ID: testShow, holdCues: map[string]int{a: 2, b: 0, c: 1}, allHold: true}
	m.catalog = maestroCatalog{Reachable: true, Selected: testShow, Shows: []catalogShow{info}}
	rx, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer rx.Close()
	m.cfg.Host = "127.0.0.1"
	m.cfg.Port = rx.LocalAddr().(*net.UDPAddr).Port
	if err = m.action("maestroStart", nil, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer m.stop()
	now := time.Now()
	d := deckSnapshot{Deck: 1, Source: "local", SourceID: "local:1", TrackKey: "track", LightTag: testTag, Title: "Original Mix", Playing: true, Master: true, BPM: 124, CurrentBPM: 135}
	step := func(pos float64, expected []byte) {
		t.Helper()
		now = now.Add(100 * time.Millisecond)
		d.At = now.UnixMilli()
		d.PositionMS = pos
		m.observe([]deckSnapshot{d}, now)
		m.tick(now)
		rx.SetReadDeadline(time.Now().Add(12 * time.Millisecond))
		var msg [256]byte
		n, _, err := rx.ReadFromUDP(msg[:])
		if expected == nil {
			if err == nil {
				t.Fatalf("%.0f unexpected packet %q", pos, msg[:n])
			}
			return
		}
		if err != nil || !bytes.Equal(msg[:n], expected) {
			t.Fatalf("%.0f packet %q want %q, %v", pos, msg[:n], expected, err)
		}
	}
	step(155, oscCue(2))
	step(275, nil)
	step(20110, oscCue(1)) // forward hot cue skips the entire build
	step(10100, oscCue(0)) // backward hot cue
	step(19980, nil)
	step(20060, oscCue(1))
	step(19905, oscCue(0))
	step(20050, oscCue(1))
	step(20001, nil)
	step(20115, nil)
	step(20002, nil) // tight loop inside a look
	m.catalogAt = now.Add(time.Millisecond)
	m.catalog.Playing = &catalogPlaying{ShowID: testShow, CueID: c, Status: "playing"}
	if m.followStatus()["confirmed"] != true {
		t.Fatal("no positive readback")
	}
	step(10020, oscCue(0))
	if m.followStatus()["confirmed"] != false {
		t.Fatal("stale readback confirmed the new cue")
	}
	d.Cue = true
	step(100, nil)
	d.Cue = false
	d.Source = "peer"
	d.SourceID = "peer:2"
	step(75, oscCue(2))
	d.Playing = false
	step(20000, nil)
	d.Playing = true
	d.Title = "Another mix"
	step(22000, nil)
	d.Title = "Original Mix"
	d.LightTag = ""
	step(22000, nil)
	d.LightTag = testTag
	d.Stale = true
	step(21000, nil)
	d.Stale = false
	m.catalog.Selected = "other"
	step(21000, oscMessage("/show", testShow))
	step(21000, nil)
	m.catalog.Selected = testShow
	step(21000, oscCue(1))
	m.catalog.Shows[0].allHold = false
	step(10020, nil)
	m.catalog.Shows[0].allHold = true
	m.catalog.Reachable = false
	step(999, nil)
	m.stop()
	step(21000, nil)
}
func TestReadDeckPlan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "track-plans")
	os.Mkdir(path, 0700)
	model := `{"version":1,"showId":"994f1c0e-5a4e-56a2-b0db-ac31d334492a","durationMs":300000,"titles":["Example"],"markers":[{"atMs":0,"cueId":"d460df59-ac1b-524a-99c0-c80dc2ca2ec6"}]}`
	name := filepath.Join(path, "show.json")
	os.WriteFile(name, []byte(model), 0600)
	m, _ := newMaestro(t.TempDir())
	if err := m.loadPlans(dir); err != nil || m.plans[testTag] == nil {
		t.Fatal("load", err)
	}
	os.WriteFile(name, []byte("{}"), 0600)
	if err := m.loadPlans(dir); err == nil {
		t.Fatal("invalid plan accepted")
	}
}
