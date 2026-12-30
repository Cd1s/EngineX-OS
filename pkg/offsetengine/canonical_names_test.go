package offsetengine

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const uncertainJSON = `{"schema":"audiotimeline.canonical/1","stream_id":"x","sample_rate":44100,` +
	`"segments":[{"program_start":0,"stream_start":0,"length":1}],"program_from":0,"program_to":1,"stream_from":0,"stream_to":1,` +
	`"starts":true,"ends":true,"stream_starts":true,"stream_ends":true,"status":"AMBIGUOUS"}`

// encoding/json takes "STATUS" for "status", and the last one wins: an uncertain map became an exact one.
func TestCanonicalJSONNamesCountLetterByLetter(t *testing.T) {
	var plain CanonicalTimeline
	if err := json.Unmarshal([]byte(uncertainJSON), &plain); err != nil || plain.Status != StatusAmbiguous {
		t.Fatalf("the map as it is: %+v, %v", plain, err)
	}
	for _, extra := range []string{
		`"STATUS":"EXACT"`, `"Status":"EXACT"`,
		"\"\u017ftatus\":\"EXACT\"", // a long s folds to s as well
		`"Stream_ID":"another file"`, `"Sample_Rate":48000`, `"Max_Error":0`,
	} {
		var got CanonicalTimeline
		err := json.Unmarshal([]byte(strings.TrimSuffix(uncertainJSON, "}")+","+extra+"}"), &got)
		if !errors.Is(err, ErrInvalidTimeline) || !reflect.DeepEqual(got, CanonicalTimeline{}) {
			t.Errorf("%s beside the real field: error %v, map %+v", extra, err, got)
		}
	}
	for _, in := range []string{
		strings.Replace(uncertainJSON, `"length":1`, `"length":1,"Length":1`, 1),
		strings.Replace(uncertainJSON, `"status"`, `"Status"`, 1),
	} {
		var got CanonicalTimeline
		if err := json.Unmarshal([]byte(in), &got); !errors.Is(err, ErrInvalidTimeline) {
			t.Errorf("accepted %s: %+v, %v", in, got, err)
		}
	}
}

func TestCanonicalJSONKeepsEveryFieldOfTheContract(t *testing.T) {
	want := exactTimeline()
	want.Status, want.MaxError = StatusBounded, 3
	want.Assumptions, want.Provenance = []string{"one", "two"}, "fixture"
	b, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got CanonicalTimeline
	if err := json.Unmarshal(b, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %+v, %v\nwant %+v", got, err, want)
	}
}
