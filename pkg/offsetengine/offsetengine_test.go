package offsetengine

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testfixture"
	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

const fixtures = "../../internal/audioheader/testdata"

// Every real fixture keeps exactly the offset EngineX applied before this engine (no regression), and the engine
// itself reproduces it from its timeline rules wherever both rules are known.
func TestRekordboxToEngineKeepsLegacyOnRealFixtures(t *testing.T) {
	want := map[string]struct {
		class string
		delta int
	}{
		"01-lame-cbr-info-44100.mp3":       {"mp3:Info:LAME", 2257},
		"01-lame-cbr-info-48000.mp3":       {"mp3:Info:LAME", 2257},
		"03-lavc-vbr-xing-44100.mp3":       {"mp3:Xing:Lavc", 1105},
		"04-xing-only-44100.mp3":           {"mp3:Xing:none", 1152},
		"04-xing-only-48000.mp3":           {"mp3:Xing:none", 1152},
		"05-headerless-lame-44100.mp3":     {"mp3:none:none", 0},
		"05-headerless-lame-48000.mp3":     {"mp3:none:none", 0},
		"06-headerless-shine-44100.mp3":    {"mp3:none:none", 0},
		"07-lavc-cbr-info-48000-id3.mp3":   {"mp3:Info:Lavc", 1105},
		"08-lavc-cbr-info-48000-noid3.mp3": {"mp3:Info:Lavc", 1105},
		"09-lavc-vbr-xing-48000-id3.mp3":   {"mp3:Xing:Lavc", 1105},
		"10-lavc-vbr-xing-48000-noid3.mp3": {"mp3:Xing:Lavc", 1105},
	}
	files, _ := filepath.Glob(filepath.Join(fixtures, "*.mp3"))
	if len(files) != len(want) {
		t.Fatalf("%d fixtures, table has %d", len(files), len(want))
	}
	for _, p := range files {
		name := filepath.Base(p)
		info, err := compat.AudioHeader(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := Probe(p)
		if err != nil {
			t.Fatal(err)
		}
		w := want[name]
		r := Resolve(Rekordbox7, Engine53, f)
		if f.Class() != w.class || !r.OK || r.Delta != w.delta {
			t.Errorf("%s: class %q resolve %+v, want class %q delta %d", name, f.Class(), r, w.class, w.delta)
		}
		d := RekordboxToEngine(f, info.RekordboxOffset())
		if d.Delta != info.RekordboxOffset() || d.Applied != "engine" {
			t.Errorf("%s: decision %+v, legacy %d", name, d, info.RekordboxOffset())
		}
	}
}

func rewriteEncoder(t *testing.T, src, name string) string {
	t.Helper()
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte("LAME3.100"))
	if i < 0 {
		t.Fatal("no LAME extension in fixture")
	}
	copy(b[i:], name)
	p := filepath.Join(t.TempDir(), "x.mp3")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// A class whose rekordbox rule is Open (mixed-case "Lame", where #318 and dj-usb-tkit disagree) keeps the legacy
// value, and so does an Inferred rule that would change it.
func TestOpenOrInferredRulesNeverMoveALegacyOffset(t *testing.T) {
	for _, c := range []struct {
		enc, class string
		open       bool
	}{
		{"Lame3.100", "mp3:Info:Lame", true},
		{"iTunes12.", "mp3:Info:iTunes", false},
	} {
		p := rewriteEncoder(t, filepath.Join(fixtures, "01-lame-cbr-info-44100.mp3"), c.enc)
		info, err := compat.AudioHeader(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := Probe(p)
		if err != nil {
			t.Fatal(err)
		}
		if f.Class() != c.class || f.DelayField {
			t.Fatalf("%s: class %q delay field %v", c.enc, f.Class(), f.DelayField)
		}
		r := Resolve(Rekordbox7, Engine53, f)
		if r.OK == c.open {
			t.Fatalf("%s: resolve %+v", c.enc, r)
		}
		if d := RekordboxToEngine(f, info.RekordboxOffset()); d.Delta != info.RekordboxOffset() {
			t.Fatalf("%s: moved legacy %d to %+v", c.enc, info.RekordboxOffset(), d)
		}
		// A differing legacy value that some source behaviour could produce (0: the source drops the tag frame too)
		// is not replaced by a rule that is not measured.
		if d := RekordboxToEngine(f, 0); d.Delta != 0 && r.Status != Measured {
			t.Fatalf("%s: a non-measured rule replaced a possible legacy value: %+v", c.enc, d)
		}
	}
}

// vbriFile prepends one silent frame carrying a Fraunhofer VBRI header to an untagged MP3.
func vbriFile(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, "05-headerless-lame-44100.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	id3 := 0
	if string(b[:3]) == "ID3" {
		id3 = 10 + (int(b[6])<<21 | int(b[7])<<14 | int(b[8])<<7 | int(b[9]))
	}
	h := binary.BigEndian.Uint32(b[id3:]) &^ (1 << 9)
	kbps := [15]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[(h>>12)&15]
	if (h>>19)&3 != 3 || (h>>17)&3 != 1 || (h>>10)&3 != 0 {
		t.Fatalf("fixture is not MPEG-1 Layer III 44.1 kHz: %08x", h)
	}
	size := 144000 * kbps / 44100
	fr := make([]byte, size)
	binary.BigEndian.PutUint32(fr, h)
	copy(fr[36:], "VBRI")
	binary.BigEndian.PutUint16(fr[40:], 1)
	binary.BigEndian.PutUint16(fr[42:], 1105)
	binary.BigEndian.PutUint16(fr[44:], 75)
	audio := b[id3:]
	binary.BigEndian.PutUint32(fr[46:], uint32(len(audio)+size))
	binary.BigEndian.PutUint32(fr[50:], uint32(len(audio)/size+1))
	out := append(append(append([]byte{}, b[:id3]...), fr...), audio...)
	p := filepath.Join(t.TempDir(), "vbri.mp3")
	if err := os.WriteFile(p, out, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestVBRIIsATagFrameForEngineAndOpenForRekordbox(t *testing.T) {
	f, err := Probe(vbriFile(t))
	if err != nil {
		t.Fatal(err)
	}
	if f.Class() != "mp3:VBRI:none" || f.F != 1152 {
		t.Fatalf("facts %+v class %q", f, f.Class())
	}
	if r, ok := Engine53.rule(f.Class()); !ok || trim(r.Trim, f) != 1152 {
		t.Fatalf("engine trim of a VBRI frame: %+v", r)
	}
	if r := Resolve(Rekordbox7, Engine53, f); r.OK {
		t.Fatalf("VBRI resolved although rekordbox's VBRI behaviour is open: %+v", r)
	}
}

func TestTagCRCAndStructuralFacts(t *testing.T) {
	f, err := Probe(filepath.Join(fixtures, "08-lavc-cbr-info-48000-noid3.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	if f.TagCRC != "valid" || f.F != 1152 || f.D != 576 || f.Family != "Lavc" || f.CRCProtected {
		t.Fatalf("facts %+v", f)
	}
}

func TestAACPrimingPrecedenceFollowsBoxOrder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.m4a")
	if err := os.WriteFile(p, testfixture.AACWithPriming(), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Probe(p)
	if err != nil {
		t.Fatal(err)
	}
	info, err := compat.AudioHeader(p)
	if err != nil {
		t.Fatal(err)
	}
	if f.Format != "aac" || f.MP4.SMPBPriming != 2048 || f.Class() != "aac:smpb" {
		t.Fatalf("facts %+v class %q", f, f.Class())
	}
	if d := RekordboxToEngine(f, info.RekordboxOffset()); d.Delta != 2048 || info.RekordboxOffset() != 2048 {
		t.Fatalf("decision %+v legacy %d", d, info.RekordboxOffset())
	}
	// libavformat 58 (H2's M4A matrix): an iTunSMPB in a udta after the trak overrides the edit list; one in a udta
	// before the trak is ignored, with or without an edit list.
	g := f
	g.MP4.ElstPriming = 1024
	if trim(AtomLastMP4, g) != 2048 {
		t.Fatal("udta after trak: iTunSMPB must win")
	}
	g.MP4.UdtaBeforeTrak = true
	if trim(AtomLastMP4, g) != 1024 || g.Class() != "aac:smpb:elst:udtafirst:disagree" {
		t.Fatalf("udta before trak: the edit list must win (class %q)", g.Class())
	}
	h := f
	h.MP4.UdtaBeforeTrak = true
	if trim(AtomLastMP4, h) != 0 {
		t.Fatal("udta before trak and no edit list: Engine trims nothing (stock lavf58: 353824 samples, no trim)")
	}
	if d := RekordboxToEngine(g, 0); d.Delta != 0 {
		t.Fatalf("an Inferred rule moved a possible legacy AAC offset: %+v", d)
	}
}

func TestPVBRWitness(t *testing.T) {
	body := make([]byte, 4+401*4) // 4 header bytes beyond the common 12 (len_header 16)
	binary.BigEndian.PutUint32(body[4+400*4:], 117*1152)
	dat := testfixture.PMAI(testfixture.Section("PVBR", 16, body))
	p, err := ParsePVBR(dat)
	if err != nil {
		t.Fatal(err)
	}
	f := Facts{Format: "mp3", Tag: "Info", F: 1152}
	if c, ok := p.TagFrameCounted(f, 116); !ok || !c {
		t.Fatalf("117 counted of 116 audio frames: counted=%v ok=%v", c, ok)
	}
	if c, ok := p.TagFrameCounted(f, 117); !ok || c {
		t.Fatalf("117 counted of 117 audio frames: counted=%v ok=%v", c, ok)
	}
	if _, ok := p.TagFrameCounted(f, 100); ok {
		t.Fatal("a total that fits neither reading must not decide")
	}
}

// appliedTable is RekordboxToEngine's applied offset for one file of every class the rules know, with an impossible
// legacy value (999999): every entry shows what the engine applies on its own, 999999 where it defers to legacy.
func appliedTable() string {
	var b strings.Builder
	mp3 := func(tag, enc string, delay bool) Facts {
		return Facts{Format: "mp3", SampleRate: 44100, Tag: tag, F: map[bool]int{true: 1152, false: 0}[tag != ""],
			Encoder: enc, Family: family(enc), D: map[bool]int{true: 576, false: 0}[delay], DelayField: delay}
	}
	cases := []Facts{
		mp3("Info", "LAME3.100", true), mp3("Xing", "LAME3.100", true), mp3("Info", "Lavc61.19", true),
		mp3("Xing", "Lavc61.19", true), mp3("Info", "Lavf58.76", true), mp3("Xing", "", false),
		mp3("Info", "iTunes12.", false), mp3("Info", "Lame3.100", false), mp3("VBRI", "", false), mp3("", "", false),
		{Format: "aac", MP4: compat.MP4Timing{OK: true, SMPBPriming: 2112}},
		{Format: "aac", MP4: compat.MP4Timing{OK: true, ElstPriming: 1024}},
		{Format: "aac", MP4: compat.MP4Timing{OK: true, SMPBPriming: 1024, UdtaBeforeTrak: true}},
		{Format: "wav"}, {Format: "flac"}, {Format: "aiff"},
	}
	for _, f := range cases {
		if f.Tag == "VBRI" {
			f.Family = ""
		}
		d := RekordboxToEngine(f, 999999)
		b.WriteString(f.Class() + "=" + strconv.Itoa(d.Delta) + ";")
	}
	return b.String()
}

// The applied offsets are part of every staged track (rbstate.Rules). Changing what the engine applies must raise
// Rules (and SC_RBS_RULES) in the same commit, so already-imported sticks are converted again exactly once; then
// update both pins here.
func TestAppliedOffsetsArePinnedToRules(t *testing.T) {
	const pinnedRules = 7
	const pinned = "mp3:Info:LAME=2257;mp3:Xing:LAME=2257;mp3:Info:Lavc=1105;mp3:Xing:Lavc=1105;" +
		"mp3:Info:Lavf=1105;mp3:Xing:none=1152;mp3:Info:iTunes=1152;mp3:Info:Lame=999999;mp3:VBRI:none=999999;" +
		"mp3:none:none=0;aac:smpb=2112;aac:elst=1024;aac:smpb:udtafirst=0;wav=0;flac=0;aiff=0;"
	if got := appliedTable(); got != pinned || rbstate.Rules != pinnedRules {
		t.Fatalf("applied offsets or Rules changed without updating the pins:\n got %s (Rules %d)\nwant %s (Rules %d)",
			got, rbstate.Rules, pinned, pinnedRules)
	}
}

// A hand-built AudioInfo (no header facts) must keep its legacy offset: TestRbxApplyHeaderUsesInfoLinkTimeline in
// pkg/webui builds one with RekordboxOffsetSamples 1105 and no Timeline facts.
func TestFactlessAudioInfoKeepsLegacy(t *testing.T) {
	info := compat.AudioInfo{Format: "mp3", SampleRate: 44100, StartOffsetSamples: 2257, RekordboxOffsetSamples: 1105}
	if got := RekordboxOffset(info); got != 1105 {
		t.Fatalf("RekordboxOffset = %d, want the legacy 1105", got)
	}
	aac := compat.AudioInfo{Format: "aac", SampleRate: 44100, StartOffsetSamples: 2112}
	if got := RekordboxOffset(aac); got != 2112 {
		t.Fatalf("AAC RekordboxOffset = %d, want the legacy 2112", got)
	}
	for _, format := range []string{"flac", "wav", "aiff", "alac"} {
		info := compat.AudioInfo{Format: format, SampleRate: 44100, StartOffsetSamples: 777}
		if got := RekordboxOffset(info); got != 777 {
			t.Fatalf("%s RekordboxOffset = %d, want the legacy 777", format, got)
		}
	}
}

// An M4A whose iTunSMPB sits in a udta before the trak and has no edit list: stock lavf58 trims nothing (H2), but the
// legacy rule applied the iTunSMPB priming. No rekordbox behaviour (keep, trim iTunSMPB, trim the edit list) can make
// that legacy value right, so the engine replaces it although the rekordbox AAC rule is only inferred.
func TestImpossibleLegacyAACOffsetIsReplaced(t *testing.T) {
	f := Facts{Format: "aac", SampleRate: 44100, MP4: compat.MP4Timing{OK: true, Codec: "mp4a", SMPBPriming: 1024, UdtaBeforeTrak: true}}
	if c := f.Class(); c != "aac:smpb:udtafirst" {
		t.Fatalf("class %q", c)
	}
	d := RekordboxToEngine(f, 1024)
	if d.Delta != 0 || d.Applied != "engine-legacy-impossible" {
		t.Fatalf("decision %+v, want 0 replacing the impossible legacy 1024", d)
	}
	// A legacy value some source behaviour can produce stays while the rekordbox rule is inferred.
	g := Facts{Format: "aac", SampleRate: 44100, MP4: compat.MP4Timing{OK: true, Codec: "mp4a", SMPBPriming: 2112, ElstPriming: 1024}}
	if d := RekordboxToEngine(g, 1088); d.Delta != 1088 || d.Applied != "legacy" {
		t.Fatalf("possible legacy (a source that trims the edit list) replaced: %+v", d)
	}
}

// Engine's timeline for an M4A whose iTunSMPB (after the trak) disagrees with its edit list differs between linear
// playback and positions after a seek, so no offset is right for both: the class is open and legacy stays.
func TestSeekInconsistentAACClassIsOpen(t *testing.T) {
	f := Facts{Format: "aac", SampleRate: 44100, MP4: compat.MP4Timing{OK: true, Codec: "mp4a", SMPBPriming: 2112, ElstPriming: 1024}}
	if c := f.Class(); c != "aac:smpb:elst:disagree" {
		t.Fatalf("class %q", c)
	}
	if r := Resolve(Rekordbox7, Engine53, f); r.OK || r.Status != Open {
		t.Fatalf("resolve %+v, want open", r)
	}
	if d := RekordboxToEngine(f, 2112); d.Delta != 2112 || d.Applied != "legacy" {
		t.Fatalf("decision %+v", d)
	}
}

// Junk before the first frame: FFmpeg's resync skips a tag frame whose header differs from the audio frames
// (stock lavf58 drops it and applies no gapless delay: E-R8-1). The class must say so, not "no tag".
func TestJunkBeforeTheTagFrameIsItsOwnClass(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(fixtures, "08-lavc-cbr-info-48000-noid3.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "junk.mp3")
	if err := os.WriteFile(p, append([]byte{1, 2, 3}, b...), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Probe(p)
	if err != nil {
		t.Fatal(err)
	}
	if f.Class() != "mp3:junk:Info:skipped" || TrimOf(Engine53, f) != "1152" {
		t.Fatalf("class %q engine trim %q, want mp3:junk:Info:skipped / 1152", f.Class(), TrimOf(Engine53, f))
	}
	info, err := compat.AudioHeader(p)
	if err != nil {
		t.Fatal(err)
	}
	if d := RekordboxToEngine(f, info.RekordboxOffset()); d.Delta != info.RekordboxOffset() {
		t.Fatalf("an open rekordbox class moved the legacy offset: %+v", d)
	}
}
