package bridge

import (
	"math"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

func TestDynamicGridRoundTripNotFlaggedAsWritebackChange(t *testing.T) {
	const sr, offset = 44100.0, 2112.0
	var orig []rekordbox.Beat
	tm := 150.0
	for i := 0; i < 65; i++ {
		bpm := 120.0
		if i%2 == 0 {
			bpm = 120.8
		} else {
			bpm = 119.2
		}
		us := uint64(math.Round(tm * 1000))
		orig = append(orig, rekordbox.Beat{
			Number: uint16(i%4 + 1),
			BPM:    bpm,
			TimeMS: uint32(us / 1000),
			SubUS:  uint16(us % 1000),
		})
		tm += 60000.0 / bpm
	}

	track := rekordbox.Track{ID: 491, BPM: 120, SampleRate: 44100, StartOffsetSamples: int(offset), Duration: 40}
	fill, err := enginedb.EncodePerformance(track, &rekordbox.Analysis{Beats: orig})
	if err != nil {
		t.Fatal(err)
	}
	deck, adjDiff, err := decodeEngineBeatGrid(fill.Beats, offset)
	if err != nil {
		t.Fatal(err)
	}
	if adjDiff {
		t.Fatalf("expected adjDiff=false for freshly encoded dynamic grid")
	}
	if beatsEquivalent(orig, deck, 2.5, 0.05) {
		t.Fatalf("expected smoothed deck grid to differ from raw jittered export")
	}
	smoothed, ok := enginedb.SmoothDynamicBeats(orig)
	if !ok {
		t.Fatalf("expected SmoothDynamicBeats to smooth jittered export")
	}
	if !beatsEquivalent(smoothed, deck, 2.5, 0.05) {
		t.Fatalf("smoothed dynamic grid should match decoded deck grid so writeback is not triggered")
	}
}
