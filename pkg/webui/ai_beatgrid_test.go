package webui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
)

// AI beatgrid: defaults off, persists as ai_beatgrid=1, only takes 0 or 1, and reaches the
// import jobs through Jobs.aiBeatgrid.
func TestAIBeatgridToggle(t *testing.T) {
	dir := t.TempDir()
	jobs := NewJobs(Pipeline{})
	defer jobs.Close()
	ui := New(Config{AccessToken: "c", UIDir: dir, StateDir: t.TempDir()}, jobs)
	srv := httptest.NewServer(ui)
	defer srv.Close()
	if v := ui.loadUI(); v.AIBeatgrid || jobs.aiBeatgrid == nil || jobs.aiBeatgrid() {
		t.Fatalf("defaults: %+v", v)
	}
	if code, v := uiPost(t, srv.URL, "aiBeatgrid=1"); code != 200 || !v.AIBeatgrid || v.AutoGain {
		t.Fatalf("%d %+v", code, v)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "settings.conf")); !strings.Contains(string(b), "\nai_beatgrid=1\n") {
		t.Fatalf("settings.conf: %q", b)
	}
	if v := ui.loadUI(); !v.AIBeatgrid || !jobs.aiBeatgrid() {
		t.Fatalf("reload: %+v", v)
	}
	if code, v := uiPost(t, srv.URL, "aiBeatgrid=0"); code != 200 || v.AIBeatgrid || jobs.aiBeatgrid() {
		t.Fatalf("%d %+v", code, v)
	}
	if code, _ := uiPost(t, srv.URL, "aiBeatgrid=yes"); code != 400 {
		t.Fatalf("bad value: %d", code)
	}
}

// With the setting off, or when the engine finds no grid, the analyzer's result is kept unchanged.
func TestAIBeatgridFallbackKeepsAnalyzerGrid(t *testing.T) {
	jobs := NewJobs(Pipeline{})
	defer jobs.Close()
	audio := &analyzer.Audio{SampleRate: 44100, Samples: make([]float32, 44100*20)} // silence: no beats
	want := []analyzer.BeatMarker{{SampleOffset: -100, BeatNumber: -4, NumBeats: 50}, {SampleOffset: 900000, BeatNumber: 46}}
	for _, on := range []bool{false, true} {
		res := &analyzer.Result{BPM: 128, FirstBeat: 0.1, Beatgrid: append([]analyzer.BeatMarker(nil), want...)}
		jobs.aiBeatgrid = func() bool { return on }
		if err := jobs.refineBeatgrid(audio, res, nil); err != nil {
			t.Fatal(on, err)
		}
		if res.BPM != 128 || res.FirstBeat != 0.1 || len(res.Beatgrid) != 2 || res.Beatgrid[0] != want[0] || res.Beatgrid[1] != want[1] {
			t.Fatalf("on=%v changed the fallback result: %+v", on, res)
		}
	}
}
