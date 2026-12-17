package enginedb

import (
	"math"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

func makeTestBeats(bpms []float64, startMS float64) []rekordbox.Beat {
	beats := make([]rekordbox.Beat, len(bpms)+1)
	t := startMS
	for i := 0; i <= len(bpms); i++ {
		bpm := bpms[0]
		if i < len(bpms) {
			bpm = bpms[i]
		} else {
			bpm = bpms[len(bpms)-1]
		}
		us := uint64(math.Round(t * 1000))
		beats[i] = rekordbox.Beat{
			Number: uint16(i%4 + 1),
			BPM:    math.Round(bpm*100) / 100,
			TimeMS: uint32(us / 1000),
			SubUS:  uint16(us % 1000),
		}
		if i < len(bpms) {
			t += 60000.0 / bpms[i]
		}
	}
	return beats
}

func TestSmoothDynamicBeatsUntouchedCases(t *testing.T) {
	t.Run("constant_bpm", func(t *testing.T) {
		bpms := make([]float64, 64)
		for i := range bpms {
			bpms[i] = 128.0
		}
		beats := makeTestBeats(bpms, 100)
		if _, ok := SmoothDynamicBeats(beats); ok {
			t.Fatal("expected constant BPM grid to remain untouched")
		}
	})

	t.Run("single_manual_edit", func(t *testing.T) {
		bpms := make([]float64, 64)
		for i := range bpms {
			if i < 32 {
				bpms[i] = 120.0
			} else {
				bpms[i] = 126.0
			}
		}
		beats := makeTestBeats(bpms, 100)
		if _, ok := SmoothDynamicBeats(beats); ok {
			t.Fatal("expected single manual tempo change to remain untouched")
		}
	})

	t.Run("monotonic_ramp", func(t *testing.T) {
		bpms := make([]float64, 64)
		for i := range bpms {
			bpms[i] = 120.0 + float64(i)*0.25
		}
		beats := makeTestBeats(bpms, 100)
		if _, ok := SmoothDynamicBeats(beats); ok {
			t.Fatal("expected monotonic tempo ramp to remain untouched")
		}
	})
}

func TestSmoothDynamicBeatsJitteredGridAndEncode(t *testing.T) {
	// 128 beats: first 64 around 120 BPM with +/-0.8 BPM per-beat jitter,
	// next 64 around 126 BPM with +/-0.8 BPM per-beat jitter.
	bpms := make([]float64, 128)
	for i := range bpms {
		base := 120.0
		if i >= 64 {
			base = 126.0
		}
		jitter := 0.8
		if i%2 == 1 {
			jitter = -0.8
		}
		if i%3 == 0 {
			jitter *= 0.5
		}
		bpms[i] = base + jitter
	}
	orig := makeTestBeats(bpms, 150)

	smoothed, ok := SmoothDynamicBeats(orig)
	if !ok {
		t.Fatal("expected jittered dynamic grid to be smoothed")
	}
	if len(smoothed) != len(orig) {
		t.Fatalf("beat count changed: got %d want %d", len(smoothed), len(orig))
	}

	// Verify bounded deviation (<= 30 ms) and strict monotonicity.
	for i := range smoothed {
		if i > 0 && sourceBeatMS(smoothed[i]) <= sourceBeatMS(smoothed[i-1]) {
			t.Fatalf("non-increasing beat at %d: %v <= %v", i, sourceBeatMS(smoothed[i]), sourceBeatMS(smoothed[i-1]))
		}
		diff := math.Abs(sourceBeatMS(smoothed[i]) - sourceBeatMS(orig[i]))
		if diff > dynGridCapMS+1e-6 {
			t.Fatalf("beat %d drifted %.3f ms > %.1f ms", i, diff, dynGridCapMS)
		}
	}

	// EncodePerformance should emit far fewer markers than 129 beats.
	track := rekordbox.Track{ID: 1, SampleRate: 44100, Duration: 90}
	perf, err := EncodePerformance(track, &rekordbox.Analysis{Beats: orig})
	if err != nil {
		t.Fatalf("EncodePerformance failed: %v", err)
	}
	grids := testMarkers(t, perf.Beats)
	if len(grids[0]) >= len(orig)/4 {
		t.Fatalf("expected smoothed beatData to have far fewer markers than %d/4, got %d", len(orig), len(grids[0]))
	}
	if len(grids[0]) < 2 {
		t.Fatalf("expected at least 2 markers, got %d", len(grids[0]))
	}
	for i := 1; i < len(grids[0]); i++ {
		if grids[0][i].position <= grids[0][i-1].position {
			t.Fatalf("non-increasing marker position at %d: %v <= %v", i, grids[0][i].position, grids[0][i-1].position)
		}
	}
}
