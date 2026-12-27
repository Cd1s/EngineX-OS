package offsetengine

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func exactTimeline() CanonicalTimeline {
	return CanonicalTimeline{
		Schema: CanonicalSchema, StreamID: "sha256:file-a", Rate: 44100,
		Segments:    []Segment{{ProgramStart: 0, StreamStart: 1024, Length: 100}, {ProgramStart: 120, StreamStart: 1244, Length: 80}},
		ProgramFrom: 0, ProgramTo: 200, StreamFrom: 1024, StreamTo: 1324,
		Starts: true, Ends: true, StreamStarts: true, StreamEnds: true, Status: StatusExact,
	}
}

func TestCanonicalTimelineMapsPiecewiseSegments(t *testing.T) {
	tl := exactTimeline()
	if err := tl.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		p    int64
		want int64
		ok   bool
	}{{0, 1024, true}, {99, 1123, true}, {100, 0, false}, {119, 0, false}, {120, 1244, true}, {199, 1323, true}} {
		got, ok := tl.MapAt(tc.p)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("MapAt(%d) = (%d, %t), want (%d, %t)", tc.p, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNewStaticCanonicalTimelineUsesTrimAndCopiesAssumptions(t *testing.T) {
	assumptions := []string{"header measured"}
	tl, err := NewStaticCanonicalTimeline("sha256:file-a", 44100, 1000, 1105, StatusExact, 0, assumptions, "LAME")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := tl.MapAt(0); !ok || got != 1105 {
		t.Fatalf("MapAt(0) = (%d, %t), want (1105, true)", got, ok)
	}
	assumptions[0] = "changed"
	if tl.Assumptions[0] != "header measured" {
		t.Fatal("constructor aliases assumptions")
	}
	if _, err := NewStaticCanonicalTimeline("sha256:file-a", 44100, 1000, math.MaxInt64, StatusExact, 0, nil, ""); err == nil {
		t.Fatal("overflowing static window accepted")
	}
	bounded, err := NewStaticCanonicalTimeline("sha256:file-a", 44100, 1000, 1105, StatusBounded, 2, nil, "bounded")
	if err != nil || bounded.MaxError != 2 || len(bounded.Segments) != 1 {
		t.Fatalf("bounded static map = %+v, %v", bounded, err)
	}
}

func TestCanonicalTimelineRejectsOverlapUnknownStatusAndOverflow(t *testing.T) {
	bad := exactTimeline()
	bad.Status = TimelineStatus("MAYBE")
	if err := bad.Validate(); err == nil {
		t.Fatal("unknown status accepted")
	}
	bad = exactTimeline()
	bad.Segments = []Segment{{ProgramStart: 0, StreamStart: 0, Length: 12}, {ProgramStart: 8, StreamStart: 12, Length: 4}}
	if err := bad.Validate(); err == nil {
		t.Fatal("overlapping segments accepted")
	}
	bad = exactTimeline()
	bad.Segments = []Segment{{ProgramStart: math.MaxInt64 - 2, StreamStart: 0, Length: 4}}
	bad.ProgramFrom, bad.ProgramTo = math.MaxInt64-2, math.MaxInt64
	if err := bad.Validate(); err == nil {
		t.Fatal("overflowing segment accepted")
	}
}

func TestCanonicalTimelineStatusAndBoundSafety(t *testing.T) {
	for _, status := range []TimelineStatus{StatusBounded, StatusAmbiguous, StatusInconsistent, StatusOutOfModel} {
		tl := exactTimeline()
		tl.Status = status
		if status == StatusBounded {
			tl.MaxError = 1152
		}
		if err := tl.Validate(); err != nil {
			t.Fatalf("%s rejected as a structural map: %v", status, err)
		}
		if got, ok := tl.MapAt(1); got != 0 || ok {
			t.Fatalf("MapAt accepted %s: (%d, %t)", status, got, ok)
		}
		if _, err := tl.Inverse(); !errors.Is(err, ErrNotExact) {
			t.Fatalf("Inverse(%s) = %v, want ErrNotExact", status, err)
		}
	}
	bounded := exactTimeline()
	bounded.Status, bounded.MaxError = StatusBounded, 0
	if err := bounded.Validate(); err == nil {
		t.Fatal("BOUNDED map without an error bound accepted")
	}
	for _, status := range []TimelineStatus{StatusAmbiguous, StatusInconsistent, StatusOutOfModel} {
		empty := exactTimeline()
		empty.Status, empty.Segments = status, nil
		if err := empty.Validate(); err != nil {
			t.Fatalf("empty %s refusal rejected: %v", status, err)
		}
	}
}

func TestCanonicalTimelineTransferRequiresRateAndIdentity(t *testing.T) {
	old := exactTimeline()
	new := exactTimeline()
	new.Segments[0].StreamStart = 1024
	new.Segments[1].StreamStart = 1244
	if got, err := Transfer(old, new, 7); err != nil || got != 7 {
		t.Fatalf("Transfer = (%d, %v), want 7", got, err)
	}
	new.Rate = 48000
	if _, err := Transfer(old, new, 7); !errors.Is(err, ErrDifferentRate) {
		t.Fatalf("rate mismatch error = %v, want ErrDifferentRate", err)
	}
	new.Rate = old.Rate
	new.StreamID = "sha256:file-b"
	if _, err := Transfer(old, new, 7); !errors.Is(err, ErrDifferentStream) {
		t.Fatalf("stream mismatch error = %v, want ErrDifferentStream", err)
	}
}

func TestCanonicalTimelineInversePreservesWindowsFlagsAndCopiesAssumptions(t *testing.T) {
	tl := exactTimeline()
	tl.ProgramFrom, tl.ProgramTo = 10, 210
	tl.StreamFrom, tl.StreamTo = 100, 300
	tl.Starts, tl.Ends, tl.StreamStarts, tl.StreamEnds = true, false, false, true
	tl.Assumptions = []string{"measured on decoder A"}
	// Keep segments inside the revised windows.
	tl.Segments = []Segment{{ProgramStart: 10, StreamStart: 100, Length: 100}, {ProgramStart: 120, StreamStart: 220, Length: 80}}
	inv, err := tl.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	if inv.ProgramFrom != 100 || inv.ProgramTo != 300 || inv.StreamFrom != 10 || inv.StreamTo != 210 {
		t.Fatalf("inverse windows = %d..%d -> %d..%d", inv.ProgramFrom, inv.ProgramTo, inv.StreamFrom, inv.StreamTo)
	}
	if inv.Starts != false || inv.Ends != true || inv.StreamStarts != true || inv.StreamEnds != false {
		t.Fatalf("inverse flags were not swapped: %+v", inv)
	}
	inv.Assumptions[0] = "changed"
	if tl.Assumptions[0] != "measured on decoder A" {
		t.Fatal("inverse aliases assumptions")
	}
	if got, ok := inv.MapAt(107); !ok || got != 17 {
		t.Fatalf("inverse MapAt(107) = (%d, %t), want (17, true)", got, ok)
	}
}

func TestCanonicalTimelineStrictJSON(t *testing.T) {
	tl := exactTimeline()
	b, err := json.Marshal(tl)
	if err != nil {
		t.Fatal(err)
	}
	var decoded CanonicalTimeline
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := []string{
		`{"schema":"audiotimeline.canonical/1","stream_id":"x","sample_rate":44100,"segments":[{"program_start":0,"streamStart":0,"length":1}],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"EXACT"}`,
		`{"schema":"audiotimeline.canonical/1","stream_id":"x","sample_rate":44100,"segments":[{"program_start":0,"stream_start":0,"length":1}],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"EXACT","status":"AMBIGUOUS"}`,
		`{"schema":"audiotimeline.canonical/1","stream_id":"x","sample_rate":44100,"segments":[{"program_start":0,"stream_start":0,"length":1}],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"EXACT","slope":1.5}`,
		`{"schema":"audiotimeline.canonical/1","stream_id":"x","sample_rate":44100,"segments":[{"program_start":0,"stream_start":0,"length":1}],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"EXACT"`,
	}
	for i, input := range cases {
		var got CanonicalTimeline
		if err := json.Unmarshal([]byte(input), &got); err == nil {
			t.Fatalf("case %d accepted malformed JSON", i)
		}
	}
	var missing CanonicalTimeline
	if err := json.Unmarshal([]byte(`{"schema":"audiotimeline.canonical/1","sample_rate":44100,"segments":[],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"EXACT"}`), &missing); err == nil {
		t.Fatal("missing stream identity accepted")
	}
}
