package offsetengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"sort"
	"strings"
)

// CanonicalSchema identifies the strict JSON representation of a canonical map.
const CanonicalSchema = "audiotimeline.canonical/1"

// TimelineStatus is the confidence contract shared by timeline producers and
// consumers. Only an EXACT map is safe to apply automatically.
type TimelineStatus string

const (
	StatusExact        TimelineStatus = "EXACT"
	StatusBounded      TimelineStatus = "BOUNDED"
	StatusAmbiguous    TimelineStatus = "AMBIGUOUS"
	StatusInconsistent TimelineStatus = "INCONSISTENT"
	StatusOutOfModel   TimelineStatus = "OUT_OF_MODEL"
)

var (
	ErrInvalidTimeline = errors.New("offsetengine: invalid timeline")
	ErrOutsideTimeline = errors.New("offsetengine: position is outside the claimed timeline")
	ErrNotExact        = errors.New("offsetengine: automatic transfer requires exact timelines")
	ErrDifferentRate   = errors.New("offsetengine: timelines have different sample rates")
	ErrDifferentStream = errors.New("offsetengine: timelines refer to different streams")
	ErrGap             = errors.New("offsetengine: the timeline has a gap or a jump in this stretch")
)

// What the samples of a stream are. One file has several streams: the rule tables of this package count in the raw decode, the analyzer in
// what FFmpeg hands out. Named after the file alone the two were one stream for Transfer, and a rekordbox position of an ordinary LAME MP3
// came out 2257 samples off, as an exact answer.
const (
	RawDecode    = "raw-decode"    // every frame, the tag frame included, nothing trimmed
	FFmpegDecode = "ffmpeg-decode" // after FFmpeg's own trims (4.4.3 or later)
)

// StreamOf names the samples that one decode of a file gives. file identifies the file itself, best by a hash of its content; without it
// there is no identity, and no map is built.
func StreamOf(file, decode string) string {
	if file == "" {
		return ""
	}
	return file + "#" + decode
}

// Segment maps ProgramStart+t to StreamStart+t for 0 <= t < Length.
// Coordinates are sample frames, not interleaved channel-sample indices.
type Segment struct {
	ProgramStart int64 `json:"program_start"`
	StreamStart  int64 `json:"stream_start"`
	Length       int64 `json:"length"`
}

// CanonicalTimeline is a strict, bounded, piecewise sample map for one stream.
// ProgramFrom/To describe the map's input coordinate window and StreamFrom/To
// describe its output window. A gap between segments is intentionally refused
// by MapAt, rather than guessed through.
type CanonicalTimeline struct {
	Schema   string `json:"schema"`
	StreamID string `json:"stream_id"`
	Rate     int    `json:"sample_rate"`

	Segments []Segment `json:"segments"`

	ProgramFrom int64 `json:"program_from"`
	ProgramTo   int64 `json:"program_to"`
	StreamFrom  int64 `json:"stream_from"`
	StreamTo    int64 `json:"stream_to"`

	// Starts and Ends describe whether the program window includes its stream's
	// first and final coordinate. The Stream* flags carry the same information
	// for the inverse map; Inverse swaps the two sides explicitly.
	Starts       bool `json:"starts"`
	Ends         bool `json:"ends"`
	StreamStarts bool `json:"stream_starts"`
	StreamEnds   bool `json:"stream_ends"`

	Status   TimelineStatus `json:"status"`
	MaxError int64          `json:"max_error,omitempty"`

	Assumptions []string `json:"assumptions,omitempty"`
	Provenance  string   `json:"provenance,omitempty"`
}

// NewStaticCanonicalTimeline creates the one-segment form used when an
// independently measured decoder has a constant leading trim. Program sample
// p corresponds to raw stream sample p+trim. Callers with a mid-file change
// must construct segments directly instead of hiding it in this helper.
func NewStaticCanonicalTimeline(streamID string, rate int, programSamples, trim int64, status TimelineStatus, maxError int64, assumptions []string, provenance string) (CanonicalTimeline, error) {
	if streamID == "" {
		return CanonicalTimeline{}, fmt.Errorf("%w: empty stream identity", ErrInvalidTimeline)
	}
	if programSamples <= 0 {
		return CanonicalTimeline{}, fmt.Errorf("%w: invalid program sample count %d", ErrInvalidTimeline, programSamples)
	}
	streamTo, ok := addInt64(trim, programSamples)
	if !ok {
		return CanonicalTimeline{}, fmt.Errorf("%w: stream window overflows", ErrInvalidTimeline)
	}
	segments := make([]Segment, 0)
	if status == StatusExact || status == StatusBounded {
		segments = []Segment{{ProgramStart: 0, StreamStart: trim, Length: programSamples}}
	}
	t := CanonicalTimeline{
		Schema:       CanonicalSchema,
		StreamID:     streamID,
		Rate:         rate,
		Segments:     segments,
		ProgramFrom:  0,
		ProgramTo:    programSamples,
		StreamFrom:   trim,
		StreamTo:     streamTo,
		Starts:       true,
		Ends:         true,
		StreamStarts: true,
		StreamEnds:   true,
		Status:       status,
		MaxError:     maxError,
		Assumptions:  append([]string(nil), assumptions...),
		Provenance:   provenance,
	}
	if err := t.Validate(); err != nil {
		return CanonicalTimeline{}, err
	}
	return t, nil
}

// Validate checks all structural and confidence invariants. It deliberately
// rejects an unversioned or unidentified map so a future schema cannot be
// silently treated as today's coordinate contract.
func (t CanonicalTimeline) Validate() error {
	if t.Schema != CanonicalSchema {
		return fmt.Errorf("%w: schema %q", ErrInvalidTimeline, t.Schema)
	}
	if t.StreamID == "" {
		return fmt.Errorf("%w: empty stream identity", ErrInvalidTimeline)
	}
	if t.Rate <= 0 {
		return fmt.Errorf("%w: sample rate %d", ErrInvalidTimeline, t.Rate)
	}
	if !validStatus(t.Status) {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidTimeline, t.Status)
	}
	if t.MaxError < 0 {
		return fmt.Errorf("%w: negative error bound %d", ErrInvalidTimeline, t.MaxError)
	}
	switch t.Status {
	case StatusExact:
		if t.MaxError != 0 {
			return fmt.Errorf("%w: EXACT map has non-zero error bound", ErrInvalidTimeline)
		}
	case StatusBounded:
		if t.MaxError == 0 {
			return fmt.Errorf("%w: BOUNDED map needs a positive error bound", ErrInvalidTimeline)
		}
	}
	if t.ProgramTo <= t.ProgramFrom {
		return fmt.Errorf("%w: program window %d..%d", ErrInvalidTimeline, t.ProgramFrom, t.ProgramTo)
	}
	if t.StreamTo <= t.StreamFrom {
		return fmt.Errorf("%w: stream window %d..%d", ErrInvalidTimeline, t.StreamFrom, t.StreamTo)
	}
	if len(t.Segments) == 0 {
		if t.Status == StatusExact || t.Status == StatusBounded {
			return fmt.Errorf("%w: empty segment list", ErrInvalidTimeline)
		}
		return nil
	}
	var previous Segment
	for i, s := range t.Segments {
		if s.Length <= 0 {
			return fmt.Errorf("%w: segment %d has length %d", ErrInvalidTimeline, i, s.Length)
		}
		programEnd, ok := addInt64(s.ProgramStart, s.Length)
		if !ok {
			return fmt.Errorf("%w: segment %d overflows program coordinates", ErrInvalidTimeline, i)
		}
		streamEnd, ok := addInt64(s.StreamStart, s.Length)
		if !ok {
			return fmt.Errorf("%w: segment %d overflows stream coordinates", ErrInvalidTimeline, i)
		}
		if i > 0 {
			previousProgramEnd, _ := addInt64(previous.ProgramStart, previous.Length)
			previousStreamEnd, _ := addInt64(previous.StreamStart, previous.Length)
			if s.ProgramStart < previousProgramEnd || s.StreamStart < previousStreamEnd {
				return fmt.Errorf("%w: segment %d overlaps or precedes segment %d", ErrInvalidTimeline, i, i-1)
			}
		}
		if s.ProgramStart < t.ProgramFrom || programEnd > t.ProgramTo {
			return fmt.Errorf("%w: segment %d outside program window", ErrInvalidTimeline, i)
		}
		if s.StreamStart < t.StreamFrom || streamEnd > t.StreamTo {
			return fmt.Errorf("%w: segment %d outside stream window", ErrInvalidTimeline, i)
		}
		previous = s
	}
	return nil
}

func validStatus(s TimelineStatus) bool {
	switch s {
	case StatusExact, StatusBounded, StatusAmbiguous, StatusInconsistent, StatusOutOfModel:
		return true
	default:
		return false
	}
}

func addInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

// MapAt returns the stream sample heard at program position p. It returns
// false for gaps, invalid maps, and every non-EXACT confidence status.
func (t CanonicalTimeline) MapAt(p int64) (int64, bool) {
	if t.Status != StatusExact || t.Validate() != nil || p < t.ProgramFrom || p >= t.ProgramTo {
		return 0, false
	}
	i := sort.Search(len(t.Segments), func(i int) bool {
		return t.Segments[i].ProgramStart > p
	}) - 1
	if i < 0 {
		return 0, false
	}
	s := t.Segments[i]
	end, _ := addInt64(s.ProgramStart, s.Length)
	if p >= end {
		return 0, false
	}
	stream, ok := addInt64(s.StreamStart, p-s.ProgramStart)
	if !ok {
		return 0, false
	}
	return stream, true
}

// ShiftBetween returns the one shift (stream minus program) that holds for every position from first to last, both included. The beats
// between two anchors of a grid are counted evenly, so a gap or another shift between them is refused although both ends have a place.
func (t CanonicalTimeline) ShiftBetween(first, last int64) (int64, error) {
	if t.Status != StatusExact {
		return 0, ErrNotExact
	}
	if err := t.Validate(); err != nil {
		return 0, err
	}
	if first > last {
		first, last = last, first
	}
	stream, ok := t.MapAt(first)
	if _, end := t.MapAt(last); !ok || !end {
		return 0, ErrOutsideTimeline
	}
	shift, ok := subInt64(stream, first)
	if !ok {
		return 0, ErrOutsideTimeline
	}
	next := first
	for _, s := range t.Segments {
		end, _ := addInt64(s.ProgramStart, s.Length)
		if end <= next {
			continue
		}
		if d, ok := subInt64(s.StreamStart, s.ProgramStart); s.ProgramStart > next || !ok || d != shift {
			return 0, ErrGap
		}
		if last < end {
			return shift, nil
		}
		next = end
	}
	return 0, ErrGap
}

func subInt64(a, b int64) (int64, bool) {
	d := a - b
	return d, (d <= a) == (b >= 0)
}

// Inverse returns the stream-to-program map. It preserves both coordinate
// windows and swaps the per-side boundary flags; assumptions are copied.
func (t CanonicalTimeline) Inverse() (CanonicalTimeline, error) {
	if t.Status != StatusExact {
		return CanonicalTimeline{}, ErrNotExact
	}
	if err := t.Validate(); err != nil {
		return CanonicalTimeline{}, err
	}
	segments := make([]Segment, len(t.Segments))
	for i, s := range t.Segments {
		segments[i] = Segment{ProgramStart: s.StreamStart, StreamStart: s.ProgramStart, Length: s.Length}
	}
	if len(segments) > 1 {
		for i := 1; i < len(segments); i++ {
			if segments[i].ProgramStart < segments[i-1].ProgramStart || segments[i].StreamStart < segments[i-1].StreamStart {
				return CanonicalTimeline{}, fmt.Errorf("%w: inverse is not ordered", ErrInvalidTimeline)
			}
		}
	}
	return CanonicalTimeline{
		Schema:       t.Schema,
		StreamID:     t.StreamID,
		Rate:         t.Rate,
		Segments:     segments,
		ProgramFrom:  t.StreamFrom,
		ProgramTo:    t.StreamTo,
		StreamFrom:   t.ProgramFrom,
		StreamTo:     t.ProgramTo,
		Starts:       t.StreamStarts,
		Ends:         t.StreamEnds,
		StreamStarts: t.Starts,
		StreamEnds:   t.Ends,
		Status:       t.Status,
		MaxError:     t.MaxError,
		Assumptions:  append([]string(nil), t.Assumptions...),
		Provenance:   t.Provenance,
	}, nil
}

// Transfer maps a source-program position through two exact canonical maps.
// It refuses automatically when rates, stream identities, confidence, or
// validity differ. This is the only automatic cross-program conversion path.
func Transfer(source, target CanonicalTimeline, program int64) (int64, error) {
	if source.Status != StatusExact || target.Status != StatusExact {
		return 0, ErrNotExact
	}
	if err := source.Validate(); err != nil {
		return 0, err
	}
	if err := target.Validate(); err != nil {
		return 0, err
	}
	if source.Rate != target.Rate {
		return 0, ErrDifferentRate
	}
	if source.StreamID != target.StreamID {
		return 0, ErrDifferentStream
	}
	stream, ok := source.MapAt(program)
	if !ok {
		return 0, ErrOutsideTimeline
	}
	inverse, err := target.Inverse()
	if err != nil {
		return 0, err
	}
	position, ok := inverse.MapAt(stream)
	if !ok {
		return 0, ErrOutsideTimeline
	}
	return position, nil
}

// UnmarshalJSON is strict: it requires the schema, stream identity, all
// coordinate windows, status and segment fields, rejects unknown fields, and
// rejects duplicate keys before validating the resulting map.
func (t *CanonicalTimeline) UnmarshalJSON(data []byte) error {
	if err := rejectDuplicateJSON(data); err != nil {
		return err
	}
	if err := rejectForeignNames(data); err != nil {
		return fmt.Errorf("%w: JSON: %v", ErrInvalidTimeline, err)
	}
	type segmentWire struct {
		ProgramStart *int64 `json:"program_start"`
		StreamStart  *int64 `json:"stream_start"`
		Length       *int64 `json:"length"`
	}
	type wire struct {
		Schema       *string         `json:"schema"`
		StreamID     *string         `json:"stream_id"`
		Rate         *int            `json:"sample_rate"`
		Segments     *[]segmentWire  `json:"segments"`
		ProgramFrom  *int64          `json:"program_from"`
		ProgramTo    *int64          `json:"program_to"`
		StreamFrom   *int64          `json:"stream_from"`
		StreamTo     *int64          `json:"stream_to"`
		Starts       *bool           `json:"starts"`
		Ends         *bool           `json:"ends"`
		StreamStarts *bool           `json:"stream_starts"`
		StreamEnds   *bool           `json:"stream_ends"`
		Status       *TimelineStatus `json:"status"`
		MaxError     *int64          `json:"max_error"`
		Assumptions  []string        `json:"assumptions"`
		Provenance   string          `json:"provenance"`
	}
	var w wire
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return fmt.Errorf("%w: JSON: %v", ErrInvalidTimeline, err)
	}
	if err := ensureEOF(dec); err != nil {
		return fmt.Errorf("%w: JSON: %v", ErrInvalidTimeline, err)
	}
	if w.Schema == nil || w.StreamID == nil || w.Rate == nil || w.Segments == nil ||
		w.ProgramFrom == nil || w.ProgramTo == nil || w.StreamFrom == nil || w.StreamTo == nil ||
		w.Starts == nil || w.Ends == nil || w.StreamStarts == nil || w.StreamEnds == nil || w.Status == nil {
		return fmt.Errorf("%w: JSON missing required field", ErrInvalidTimeline)
	}
	segments := make([]Segment, len(*w.Segments))
	for i, s := range *w.Segments {
		if s.ProgramStart == nil || s.StreamStart == nil || s.Length == nil {
			return fmt.Errorf("%w: JSON segment %d missing required field", ErrInvalidTimeline, i)
		}
		segments[i] = Segment{ProgramStart: *s.ProgramStart, StreamStart: *s.StreamStart, Length: *s.Length}
	}
	maxError := int64(0)
	if w.MaxError != nil {
		maxError = *w.MaxError
	}
	value := CanonicalTimeline{
		Schema:       *w.Schema,
		StreamID:     *w.StreamID,
		Rate:         *w.Rate,
		Segments:     segments,
		ProgramFrom:  *w.ProgramFrom,
		ProgramTo:    *w.ProgramTo,
		StreamFrom:   *w.StreamFrom,
		StreamTo:     *w.StreamTo,
		Starts:       *w.Starts,
		Ends:         *w.Ends,
		StreamStarts: *w.StreamStarts,
		StreamEnds:   *w.StreamEnds,
		Status:       *w.Status,
		MaxError:     maxError,
		Assumptions:  append([]string(nil), w.Assumptions...),
		Provenance:   w.Provenance,
	}
	if err := value.Validate(); err != nil {
		return err
	}
	*t = value
	return nil
}

// rejectForeignNames compares every field name letter by letter. encoding/json, with DisallowUnknownFields too, takes a name that is
// written in another case for the same field, and the last one wins: beside "status":"AMBIGUOUS" a second "STATUS":"EXACT" turned an
// uncertain map into one that is applied by itself.
func rejectForeignNames(data []byte) error {
	fields, err := namedFields(data, reflect.TypeOf(CanonicalTimeline{}))
	if err != nil {
		return err
	}
	var segments []json.RawMessage
	if raw, ok := fields["segments"]; ok {
		if err := json.Unmarshal(raw, &segments); err != nil {
			return err
		}
	}
	for i, s := range segments {
		if _, err := namedFields(s, reflect.TypeOf(Segment{})); err != nil {
			return fmt.Errorf("segment %d: %w", i, err)
		}
	}
	return nil
}

func namedFields(data []byte, of reflect.Type) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for i := 0; i < of.NumField(); i++ {
		name, _, _ := strings.Cut(of.Field(i).Tag.Get("json"), ",")
		known[name] = true
	}
	for name := range fields {
		if !known[name] {
			return nil, fmt.Errorf("unknown field %q", name)
		}
	}
	return fields, nil
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func rejectDuplicateJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := walkJSONValue(dec); err != nil {
		return fmt.Errorf("%w: JSON: %v", ErrInvalidTimeline, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%w: JSON has multiple values", ErrInvalidTimeline)
		}
		return fmt.Errorf("%w: JSON: %v", ErrInvalidTimeline, err)
	}
	return nil
}

func walkJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok {
				return errors.New("object key is not a string")
			}
			if _, exists := seen[name]; exists {
				return fmt.Errorf("duplicate field %q", name)
			}
			seen[name] = struct{}{}
			if err := walkJSONValue(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	case '[':
		for dec.More() {
			if err := walkJSONValue(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	default:
		return fmt.Errorf("unexpected delimiter %q", delim)
	}
}
