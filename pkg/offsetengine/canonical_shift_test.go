package offsetengine

import (
	"errors"
	"math"
	"testing"
)

func TestShiftBetween(t *testing.T) {
	// 0..100 at +1024, a gap, 120..160 and 160..200 at +1124, 200..300 at +2000
	tl := CanonicalTimeline{
		Schema: CanonicalSchema, StreamID: "x", Rate: 44100, Status: StatusExact,
		Segments:  []Segment{{0, 1024, 100}, {120, 1244, 40}, {160, 1284, 40}, {200, 2200, 100}},
		ProgramTo: 300, StreamTo: 2300,
	}
	for _, tc := range []struct {
		first, last, want int64
		err               error
	}{
		{0, 99, 1024, nil}, {99, 0, 1024, nil}, {5, 5, 1024, nil}, {120, 199, 1124, nil}, {159, 160, 1124, nil}, {200, 299, 2000, nil},
		{0, 100, 0, ErrOutsideTimeline}, {110, 130, 0, ErrOutsideTimeline}, {-1, 5, 0, ErrOutsideTimeline}, {250, 300, 0, ErrOutsideTimeline},
		{99, 120, 0, ErrGap}, {0, 299, 0, ErrGap}, {199, 200, 0, ErrGap},
	} {
		if got, err := tl.ShiftBetween(tc.first, tc.last); got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("ShiftBetween(%d, %d) = (%d, %v), want (%d, %v)", tc.first, tc.last, got, err, tc.want, tc.err)
		}
	}
	for _, status := range []TimelineStatus{StatusBounded, StatusAmbiguous, StatusInconsistent, StatusOutOfModel} {
		tl.Status, tl.MaxError = status, 0
		if status == StatusBounded {
			tl.MaxError = 1
		}
		if _, err := tl.ShiftBetween(0, 99); !errors.Is(err, ErrNotExact) {
			t.Errorf("%s: %v, want ErrNotExact", status, err)
		}
	}
	far := CanonicalTimeline{
		Schema: CanonicalSchema, StreamID: "x", Rate: 44100, Status: StatusExact,
		Segments:    []Segment{{math.MinInt64, math.MaxInt64 - 10, 10}},
		ProgramFrom: math.MinInt64, StreamTo: math.MaxInt64,
	}
	if got, err := far.ShiftBetween(math.MinInt64, math.MinInt64+5); err == nil {
		t.Errorf("a shift that does not fit into its number: %d", got)
	}
}
