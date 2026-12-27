package analyzer

import (
	"errors"
	"fmt"
	"math"

	"github.com/Cd1s/EngineX-OS/pkg/offsetengine"
)

// TransformBeatgrid maps every beat anchor through an exact canonical map.
// It preserves a fractional part, refuses gaps and uncertain maps, and leaves
// the input slice untouched. This is an opt-in integration point; the current
// analyzer path still uses its legacy scalar alignment.
func TransformBeatgrid(grid []BeatMarker, timeline offsetengine.CanonicalTimeline, rate int) ([]BeatMarker, error) {
	if timeline.Status != offsetengine.StatusExact {
		return nil, offsetengine.ErrNotExact
	}
	if rate <= 0 || timeline.Rate != rate {
		return nil, fmt.Errorf("analyzer: beatgrid rate %d does not match timeline rate %d", rate, timeline.Rate)
	}
	if err := timeline.Validate(); err != nil {
		return nil, err
	}
	out := make([]BeatMarker, len(grid))
	for i, marker := range grid {
		if math.IsNaN(marker.SampleOffset) || math.IsInf(marker.SampleOffset, 0) {
			return nil, errors.New("analyzer: non-finite beatgrid anchor")
		}
		base := int64(math.Floor(marker.SampleOffset))
		mapped, ok := timeline.MapAt(base)
		if !ok {
			return nil, fmt.Errorf("analyzer: beatgrid anchor %d is outside canonical map", i)
		}
		fraction := marker.SampleOffset - float64(base)
		marker.SampleOffset = float64(mapped) + fraction
		out[i] = marker
	}
	return out, nil
}
