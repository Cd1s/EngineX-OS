package offsetengine

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
)

func TestCanonicalRuleMatchesMeasuredResolve(t *testing.T) {
	f := Facts{
		Format: "mp3", SampleRate: 44100, Tag: "Info", F: 1152,
		Family: "LAME", D: 576, DelayField: true, RBMapKnown: true, RBMapStart: 1,
	}
	legacy := Resolve(Rekordbox7, Engine53, f)
	if !legacy.OK || legacy.Status != Measured {
		t.Fatalf("Resolve = %+v, want measured result", legacy)
	}
	rb, err := Rekordbox7.Canonical(f, "sha256:fixture", 10000)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := Engine53.Canonical(f, "sha256:fixture", 10000)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Transfer(rb, engine, 5000)
	want := int64(5000 - legacy.Delta)
	if err != nil || got != want {
		t.Fatalf("canonical transfer = (%d, %v), want (%d, nil); rb=%+v engine=%+v", got, err, want, rb, engine)
	}
}

// TestCanonicalRulesDifferentialMatrix independently compares the new
// piecewise transfer with the established scalar resolver across every
// measured class in the pinned rule table. The two paths must agree at
// several positions, while open or inferred classes are intentionally absent.
func TestCanonicalRulesDifferentialMatrix(t *testing.T) {
	mp3 := func(tag, enc string, delay bool) Facts {
		f := Facts{Format: "mp3", SampleRate: 44100, Tag: tag, F: 0, Encoder: enc,
			Family: family(enc), D: 0, DelayField: delay, RBMapKnown: tag != "", RBMapStart: 1}
		if tag != "" {
			f.F = 1152
		}
		if delay {
			f.D = 576
		}
		return f
	}
	cases := []Facts{
		mp3("Info", "LAME3.100", true), mp3("Xing", "LAME3.100", true),
		mp3("Info", "Lavc61.19", true), mp3("Xing", "Lavc61.19", true),
		mp3("Info", "Lavf58.76", true), mp3("Xing", "", false),
		mp3("Info", "iTunes12.", false), mp3("Info", "Lame3.100", false),
		mp3("VBRI", "", false), mp3("", "", false),
		{Format: "aac", SampleRate: 44100, MP4: compat.MP4Timing{OK: true, SMPBPriming: 2112}},
		{Format: "aac", SampleRate: 44100, MP4: compat.MP4Timing{OK: true, ElstPriming: 1024}},
		{Format: "wav", SampleRate: 44100}, {Format: "flac", SampleRate: 44100},
		{Format: "aiff", SampleRate: 44100},
	}
	// Use positions after the largest positive transfer so both target maps
	// contain the corresponding raw sample. Early cues may legitimately map
	// before a target timeline begins and are tested separately as refusals.
	positions := []int64{3000, 5000, 9000, 9999}
	for _, f := range cases {
		legacy := Resolve(Rekordbox7, Engine53, f)
		if !legacy.OK || legacy.Status != Measured {
			continue
		}
		source, err := Rekordbox7.Canonical(f, "sha256:matrix", 10000)
		if err != nil {
			t.Fatalf("%s source: %v", f.Class(), err)
		}
		target, err := Engine53.Canonical(f, "sha256:matrix", 10000)
		if err != nil {
			t.Fatalf("%s target: %v", f.Class(), err)
		}
		if source.Status != StatusExact || target.Status != StatusExact {
			t.Fatalf("%s canonical statuses = %s/%s, want EXACT/EXACT", f.Class(), source.Status, target.Status)
		}
		for _, p := range positions {
			got, err := Transfer(source, target, p)
			want := p - int64(legacy.Delta)
			if err != nil || got != want {
				t.Fatalf("%s at %d: canonical=(%d,%v), scalar=%d, want %d", f.Class(), p, got, err, legacy.Delta, want)
			}
		}
	}
}

func TestCanonicalTransferRefusesCueBeforeTargetWindow(t *testing.T) {
	f := Facts{Format: "mp3", SampleRate: 44100, Tag: "Info", F: 1152, Encoder: "LAME3.100",
		Family: "LAME", D: 576, DelayField: true, RBMapKnown: true, RBMapStart: 1}
	source, err := Rekordbox7.Canonical(f, "sha256:early", 10000)
	if err != nil {
		t.Fatal(err)
	}
	target, err := Engine53.Canonical(f, "sha256:early", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Transfer(source, target, 0); !errors.Is(err, ErrOutsideTimeline) {
		t.Fatalf("early transfer error = %v, want ErrOutsideTimeline", err)
	}
}

func TestCanonicalRuleRefusesInferredAndMissingRules(t *testing.T) {
	f := Facts{Format: "mp3", SampleRate: 44100, Tag: "Info", F: 1152, Family: "other"}
	traktor, err := Traktor.Canonical(f, "sha256:fixture", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if traktor.Status != StatusAmbiguous {
		t.Fatalf("Traktor status = %s, want AMBIGUOUS", traktor.Status)
	}
	if len(traktor.Segments) != 0 {
		t.Fatalf("inferred canonical map carried synthetic segments: %+v", traktor.Segments)
	}
	if _, ok := traktor.MapAt(0); ok {
		t.Fatal("inferred canonical map was usable")
	}
	unknown := Facts{Format: "mp3", SampleRate: 44100, Tag: "unknown", F: 1152}
	mapUnknown, err := Engine53.Canonical(unknown, "sha256:fixture", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if mapUnknown.Status != StatusOutOfModel {
		t.Fatalf("missing rule status = %s, want OUT_OF_MODEL", mapUnknown.Status)
	}
	if len(mapUnknown.Segments) != 0 {
		t.Fatalf("missing rule carried synthetic segments: %+v", mapUnknown.Segments)
	}
	b, err := json.Marshal(mapUnknown)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip CanonicalTimeline
	if err := json.Unmarshal(b, &roundTrip); err != nil {
		t.Fatalf("refusal round trip failed: %v; JSON=%s", err, b)
	}
	if len(roundTrip.Segments) != 0 || roundTrip.Status != StatusOutOfModel {
		t.Fatalf("refusal round trip changed status/segments: %+v", roundTrip)
	}
	if _, err := Transfer(traktor, mapUnknown, 0); !errors.Is(err, ErrNotExact) {
		t.Fatalf("uncertain transfer error = %v, want ErrNotExact", err)
	}
}
