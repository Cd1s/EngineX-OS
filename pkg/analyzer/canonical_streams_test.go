package analyzer

import (
	"errors"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/offsetengine"
)

// The rule tables count in the raw decode of all frames, the analyzer in what FFmpeg hands out. Both used to carry the bare identity of the file, so Transfer
// took one for the other: 6152 instead of 3895 for this ordinary LAME file, and no error.
func TestTwoDecodesOfOneFileAreNotOneStream(t *testing.T) {
	const file = "sha256:one-file"
	f := offsetengine.Facts{Format: "mp3", SampleRate: 44100, Tag: "Info", F: 1152, Encoder: "LAME3.100", Family: "LAME", D: 576, DelayField: true,
		RBMapKnown: true, RBMapStart: 1}
	rekordbox, err := offsetengine.Rekordbox7.Canonical(f, file, 100000)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := offsetengine.Engine53.Canonical(f, file, 100000)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := TimelineInfo{Format: "mp3", Codec: "mp3", SampleRate: 44100, Exact: true, Rule: "mp3_engine_matches_ffmpeg443"}.CanonicalTimeline(file, 100000)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]offsetengine.CanonicalTimeline{"rules to analyzer": {rekordbox, decoded}, "analyzer to rules": {decoded, engine}} {
		if got, err := offsetengine.Transfer(pair[0], pair[1], 5000); !errors.Is(err, offsetengine.ErrDifferentStream) {
			t.Errorf("%s: (%d, %v), want ErrDifferentStream", name, got, err)
		}
	}
	want := int64(5000 - offsetengine.Resolve(offsetengine.Rekordbox7, offsetengine.Engine53, f).Delta)
	if got, err := offsetengine.Transfer(rekordbox, engine, 5000); err != nil || got != want {
		t.Errorf("rules to rules: (%d, %v), want %d", got, err, want)
	}
	if _, err := offsetengine.Engine53.Canonical(f, "", 100000); err == nil {
		t.Error("a rule map without a file's identity was built")
	}
}
