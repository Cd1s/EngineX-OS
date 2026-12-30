package offsetengine

import "fmt"

// Canonical builds the one-segment canonical map represented by a legacy
// decoder rule. Measured rules become EXACT; inferred and open rules remain
// non-automatic statuses. A rule that is missing is OUT_OF_MODEL with a zero
// placeholder only so its refusal can be carried and logged explicitly. The
// rules count in the raw decode of the file that streamID names (RawDecode).
func (t Timeline) Canonical(f Facts, streamID string, programSamples int64) (CanonicalTimeline, error) {
	class := f.Class()
	rule, ok := t.ruleFor(class, f)
	status := StatusOutOfModel
	trimSamples := int64(0)
	provenance := fmt.Sprintf("%s:%s", t.Name, class)
	assumptions := []string{"no mid-file discontinuity measured"}
	if ok {
		provenance = rule.Evidence
		assumptions = append(assumptions, rule.Evidence)
		switch rule.Status {
		case Measured:
			status = StatusExact
		case Inferred:
			status = StatusAmbiguous
		case Open:
			status = StatusOutOfModel
		}
		trimSamples = int64(trim(rule.Trim, f))
	}
	return NewStaticCanonicalTimeline(StreamOf(streamID, RawDecode), f.SampleRate, programSamples, trimSamples, status, 0, assumptions, provenance)
}
