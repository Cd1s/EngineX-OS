package analyzer

import (
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/offsetengine"
)

// Between two anchors of a grid the beats are counted evenly. With a gap or a jump there both anchors have a place and the beats between them do not.
func TestTransformBeatgridRefusesAGapBetweenTwoAnchors(t *testing.T) {
	pieces := func(second offsetengine.Segment) offsetengine.CanonicalTimeline {
		return offsetengine.CanonicalTimeline{
			Schema: offsetengine.CanonicalSchema, StreamID: "sha256:x", Rate: 44100,
			Segments:    []offsetengine.Segment{{ProgramStart: 0, StreamStart: 0, Length: 1000}, second},
			ProgramFrom: 0, ProgramTo: 4000, StreamFrom: 0, StreamTo: 8000,
			Starts: true, Ends: true, StreamStarts: true, StreamEnds: true, Status: offsetengine.StatusExact,
		}
	}
	grid := []BeatMarker{{SampleOffset: 100, BeatNumber: 0, NumBeats: 4}, {SampleOffset: 2500, BeatNumber: 4}}
	for name, second := range map[string]offsetengine.Segment{
		"gap":                 {ProgramStart: 2000, StreamStart: 2000, Length: 2000},
		"jump without a gap":  {ProgramStart: 1000, StreamStart: 2152, Length: 3000},
		"gap and a new shift": {ProgramStart: 2000, StreamStart: 3152, Length: 2000},
	} {
		if out, err := TransformBeatgrid(grid, pieces(second), 44100); err == nil {
			t.Errorf("%s between the anchors was passed over: %+v", name, out)
		}
	}
	// One piece cut in two is still one, and anchors on one side of a gap are fine.
	if _, err := TransformBeatgrid(grid, pieces(offsetengine.Segment{ProgramStart: 1000, StreamStart: 1000, Length: 3000}), 44100); err != nil {
		t.Errorf("two pieces that belong together: %v", err)
	}
	near := []BeatMarker{{SampleOffset: 100, BeatNumber: 0, NumBeats: 4}, {SampleOffset: 900, BeatNumber: 4}}
	if _, err := TransformBeatgrid(near, pieces(offsetengine.Segment{ProgramStart: 2000, StreamStart: 3152, Length: 2000}), 44100); err != nil {
		t.Errorf("anchors in front of the gap: %v", err)
	}
}
