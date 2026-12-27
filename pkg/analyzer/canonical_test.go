package analyzer

import (
	"errors"
	"math"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/offsetengine"
)

func TestTransformBeatgridMapsFractionalAnchorsWithoutMutatingInput(t *testing.T) {
	timeline, err := offsetengine.NewStaticCanonicalTimeline("sha256:x", 44100, 1000, 1152, offsetengine.StatusExact, 0, nil, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	grid := []BeatMarker{{SampleOffset: 12.25, BeatNumber: 1, NumBeats: 8}}
	out, err := TransformBeatgrid(grid, timeline, 44100)
	if err != nil {
		t.Fatal(err)
	}
	if out[0].SampleOffset != 1164.25 || grid[0].SampleOffset != 12.25 {
		t.Fatalf("mapped=%+v input=%+v", out, grid)
	}
}

func TestTransformBeatgridRefusesUncertainRateGapAndNonFinite(t *testing.T) {
	exact, err := offsetengine.NewStaticCanonicalTimeline("sha256:x", 44100, 100, 0, offsetengine.StatusExact, 0, nil, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	uncertain, err := offsetengine.NewStaticCanonicalTimeline("sha256:x", 44100, 100, 0, offsetengine.StatusBounded, 2, nil, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TransformBeatgrid(nil, uncertain, 44100); !errors.Is(err, offsetengine.ErrNotExact) {
		t.Fatalf("uncertain error = %v", err)
	}
	if _, err := TransformBeatgrid(nil, exact, 48000); err == nil {
		t.Fatal("rate mismatch accepted")
	}
	gap := offsetengine.CanonicalTimeline{
		Schema: offsetengine.CanonicalSchema, StreamID: "sha256:x", Rate: 44100,
		Segments:    []offsetengine.Segment{{ProgramStart: 0, StreamStart: 0, Length: 10}, {ProgramStart: 20, StreamStart: 20, Length: 10}},
		ProgramFrom: 0, ProgramTo: 30, StreamFrom: 0, StreamTo: 30,
		Starts: true, Ends: true, StreamStarts: true, StreamEnds: true, Status: offsetengine.StatusExact,
	}
	if _, err := TransformBeatgrid([]BeatMarker{{SampleOffset: 15}}, gap, 44100); err == nil {
		t.Fatal("gap anchor accepted")
	}
	if _, err := TransformBeatgrid([]BeatMarker{{SampleOffset: math.NaN()}}, exact, 44100); err == nil {
		t.Fatal("NaN anchor accepted")
	}
}
