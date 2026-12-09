package webui

import (
	"math"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
	"github.com/Cd1s/EngineX-OS/pkg/beatgrid"
)

func synthBarredTestTrack(sr int, bpm, first, dur float64) *analyzer.Audio {
	r := rand.New(rand.NewSource(99))
	n := int(dur * float64(sr))
	x := make([]float32, n)
	P := 60.0 / bpm
	idx := 0
	for b := first; b < dur-0.5; b += P {
		s0 := int(math.Ceil(b * float64(sr)))
		ph := 0.0
		isDown := idx%4 == 0
		amp := 0.72
		if isDown {
			amp = 0.90
		}
		for k := 0; k < int(0.18*float64(sr)) && s0+k < n; k++ {
			t := float64(k) / float64(sr)
			f := 48 + 110*math.Exp(-t/0.025)
			ph += 2 * math.Pi * f / float64(sr)
			x[s0+k] += float32(amp * math.Exp(-t/0.085) * math.Sin(ph))
		}
		if idx%4 == 1 || idx%4 == 3 {
			for k := 0; k < int(0.08*float64(sr)) && s0+k < n; k++ {
				t := float64(k) / float64(sr)
				x[s0+k] += float32(0.28 * math.Exp(-t/0.03) * (r.Float64()*2 - 1))
			}
		}
		if isDown {
			for k := 0; k < int(0.22*float64(sr)) && s0+k < n; k++ {
				t := float64(k) / float64(sr)
				x[s0+k] += float32(0.25 * math.Exp(-t/0.10) * (math.Sin(2*math.Pi*330*t) + math.Sin(2*math.Pi*495*t)))
			}
		}
		idx++
	}
	return &analyzer.Audio{Samples: x, SampleRate: sr}
}

// AI beatgrid (BeatGridX): defaults on, persists ai_beatgrid=0 when disabled, only takes 0 or 1,
// and reaches import jobs through Jobs.aiBeatgrid.
func TestAIBeatgridToggle(t *testing.T) {
	dir := t.TempDir()
	jobs := NewJobs(Pipeline{})
	defer jobs.Close()
	ui := New(Config{AccessToken: "c", UIDir: dir, StateDir: t.TempDir()}, jobs)
	srv := httptest.NewServer(ui)
	defer srv.Close()
	if v := ui.loadUI(); !v.AIBeatgrid || jobs.aiBeatgrid == nil || !jobs.aiBeatgrid() {
		t.Fatalf("defaults: %+v", v)
	}
	if code, v := uiPost(t, srv.URL, "aiBeatgrid=0"); code != 200 || v.AIBeatgrid || v.AutoGain {
		t.Fatalf("%d %+v", code, v)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "settings.conf")); !strings.Contains(string(b), "\nai_beatgrid=0\n") {
		t.Fatalf("settings.conf: %q", b)
	}
	if v := ui.loadUI(); v.AIBeatgrid || jobs.aiBeatgrid() {
		t.Fatalf("reload: %+v", v)
	}
	if code, v := uiPost(t, srv.URL, "aiBeatgrid=1"); code != 200 || !v.AIBeatgrid || !jobs.aiBeatgrid() {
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

// Enabled AI Beatgrid uses joint AI+DSP Refine with the embedded default model and falls back
// cleanly to the standard DSP analyzer result if model loading fails.
func TestAIBeatgridRefinesAndFallsBackOnModelLoadError(t *testing.T) {
	jobs := NewJobs(Pipeline{})
	defer jobs.Close()
	jobs.aiBeatgrid = func() bool { return true }

	const sr, bpm, first = 44100, 128.0, 0.45
	P := 60.0 / bpm
	audio := synthBarredTestTrack(sr, bpm, first, 30)

	// Seed DSP result with beat 0 shifted onto beat 2 (wrong bar phase).
	shiftedMarkers := []analyzer.BeatMarker{
		{SampleOffset: (first - P) * sr, BeatNumber: -2, NumBeats: 62},
		{SampleOffset: (first + 61*P) * sr, BeatNumber: 60},
	}
	res := &analyzer.Result{BPM: bpm, FirstBeat: first + P, Beatgrid: append([]analyzer.BeatMarker(nil), shiftedMarkers...)}
	restoreMissing := beatgrid.SetOverrideModelPath(filepath.Join(t.TempDir(), "none.ebgw"))
	defer restoreMissing()
	if err := jobs.refineBeatgrid(audio, res, nil); err != nil {
		t.Fatalf("refineBeatgrid with embedded model: %v", err)
	}
	if math.Abs(res.BPM-bpm) > 0.05 {
		t.Fatalf("refined BPM = %.2f, want %.2f", res.BPM, bpm)
	}
	if math.Abs(res.FirstBeat-first) > 0.04 {
		t.Fatalf("refined FirstBeat = %.3f, want true downbeat %.3f", res.FirstBeat, first)
	}

	// Corrupt drop-in override must log and leave the DSP analyzer result untouched.
	badOverride := filepath.Join(t.TempDir(), "beatgrid-model.ebgw")
	if err := os.WriteFile(badOverride, []byte("bad-ebgw"), 0o644); err != nil {
		t.Fatal(err)
	}
	restoreBad := beatgrid.SetOverrideModelPath(badOverride)
	defer restoreBad()
	dspOnly := &analyzer.Result{BPM: bpm, FirstBeat: first + P, Beatgrid: append([]analyzer.BeatMarker(nil), shiftedMarkers...)}
	if err := jobs.refineBeatgrid(audio, dspOnly, nil); err != nil {
		t.Fatalf("refineBeatgrid should swallow model error and fall back: %v", err)
	}
	if dspOnly.BPM != bpm || dspOnly.FirstBeat != first+P || len(dspOnly.Beatgrid) != len(shiftedMarkers) || dspOnly.Beatgrid[0] != shiftedMarkers[0] {
		t.Fatalf("corrupt override modified DSP fallback: %+v", dspOnly)
	}
}

// Streaming single-pass analyzeImportFile computes RGB waveforms, 1024-bin Overview, Key,
// and BeatGridX BPM/downbeats in one O(1)-RAM pass without running legacy DSP detectTempo.
func TestAIBeatgridStreamingImportSinglePass(t *testing.T) {
	restore := beatgrid.SetOverrideModelPath(filepath.Join(t.TempDir(), "none.ebgw"))
	defer restore()

	dir := t.TempDir()
	a := synthBarredTestTrack(44100, 128.0, 0.45, 24)
	wavPath := filepath.Join(dir, "barred.wav")
	// Write 16-bit stereo WAV
	f, err := os.Create(wavPath)
	if err != nil {
		t.Fatal(err)
	}
	dataLen := uint32(len(a.Samples) * 4)
	var hdr [44]byte
	copy(hdr[0:4], "RIFF")
	hdr[4], hdr[5], hdr[6], hdr[7] = byte(36+dataLen), byte((36+dataLen)>>8), byte((36+dataLen)>>16), byte((36+dataLen)>>24)
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	hdr[16] = 16
	hdr[20] = 1
	hdr[22] = 2
	sr := uint32(44100)
	hdr[24], hdr[25], hdr[26], hdr[27] = byte(sr), byte(sr>>8), byte(sr>>16), byte(sr>>24)
	br := sr * 4
	hdr[28], hdr[29], hdr[30], hdr[31] = byte(br), byte(br>>8), byte(br>>16), byte(br>>24)
	hdr[32] = 4
	hdr[34] = 16
	copy(hdr[36:40], "data")
	hdr[40], hdr[41], hdr[42], hdr[43] = byte(dataLen), byte(dataLen>>8), byte(dataLen>>16), byte(dataLen>>24)
	_, _ = f.Write(hdr[:])
	pcm := make([]byte, len(a.Samples)*4)
	for i, v := range a.Samples {
		iv := int(math.Round(float64(v) * 32767.0))
		if iv > 32767 {
			iv = 32767
		} else if iv < -32768 {
			iv = -32768
		}
		u := uint16(int16(iv))
		pcm[i*4], pcm[i*4+1] = byte(u), byte(u>>8)
		pcm[i*4+2], pcm[i*4+3] = byte(u), byte(u>>8)
	}
	_, _ = f.Write(pcm)
	_ = f.Close()

	jobs := NewJobs(Pipeline{})
	defer jobs.Close()
	jobs.aiBeatgrid = func() bool { return true }

	meta, res, err := jobs.analyzeImportFile(wavPath, nil)
	if err != nil {
		t.Fatalf("analyzeImportFile: %v", err)
	}
	if meta.Format != "wav" || meta.SampleRate != 44100 {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if math.Abs(res.BPM-128.0) > 0.2 {
		t.Fatalf("BPM = %.2f, want ~128.0", res.BPM)
	}
	if math.Abs(res.FirstBeat-0.45) > 0.04 {
		t.Fatalf("FirstBeat = %.3f, want ~0.45", res.FirstBeat)
	}
	if len(res.Beatgrid) != 2 || len(res.Overview) != analyzer.OverviewEntries || len(res.Waveform) < 20*100 {
		t.Fatalf("incomplete analysis: markers=%d overview=%d wave=%d", len(res.Beatgrid), len(res.Overview), len(res.Waveform))
	}
}
