package offsetengine

// Atom is one structural quantity a decoder may trim from the start of the raw decode.
type Atom uint8

const (
	AtomF       Atom = 1 << iota // the tag frame
	AtomD                        // the extension's encoder delay
	AtomP                        // the 529-sample Layer III decoder delay, taken off with D by gapless decoders
	AtomSMPB                     // the iTunSMPB priming
	AtomElst                     // the edit list's first non-empty media_time
	AtomLastMP4                  // FFmpeg's MP4 rule: the priming parsed last wins (udta after trak: iTunSMPB, else elst)
)

// Status says how a rule is known.
type Status string

const (
	Measured Status = "measured" // reproduced by a decoder run with exact sample alignment (benchmark or real program)
	Inferred Status = "inferred" // consistent with indirect evidence (seek indexes, code reading) but not timeline-measured
	Open     Status = "open"     // contradictory or missing evidence: no Delta is produced
)

// Rule is the trim of one structural class in one decoder's timeline.
type Rule struct {
	Class    string // exact Facts.Class() value, or a prefix ending in '*'
	Trim     Atom
	Status   Status
	Evidence string
}

// Timeline is one decoder's (program's) start behaviour: an ordered rule list, first match wins.
type Timeline struct {
	Name    string
	Version int
	Rules   []Rule
}

// rule returns the first rule matching class.
func (t Timeline) rule(class string) (Rule, bool) {
	for _, r := range t.Rules {
		if r.Class == class || (len(r.Class) > 0 && r.Class[len(r.Class)-1] == '*' && len(class) >= len(r.Class)-1 &&
			class[:len(r.Class)-1] == r.Class[:len(r.Class)-1]) {
			return r, true
		}
	}
	return Rule{}, false
}

// trim evaluates a rule's atoms on f.
func trim(a Atom, f Facts) int {
	n := 0
	if a&AtomF != 0 {
		n += f.F
	}
	if a&AtomD != 0 && f.DelayField {
		n += f.D
	}
	if a&AtomP != 0 && f.DelayField {
		n += 529
	}
	if a&AtomSMPB != 0 {
		n += f.MP4.SMPBPriming
	}
	if a&AtomElst != 0 {
		n += f.MP4.ElstPriming
	}
	if a&AtomLastMP4 != 0 {
		switch {
		case f.MP4.SMPBPriming > 0 && f.MP4.ElstPriming > 0 && f.MP4.UdtaBeforeTrak:
			n += f.MP4.ElstPriming
		case f.MP4.SMPBPriming > 0:
			n += f.MP4.SMPBPriming
		default:
			n += f.MP4.ElstPriming
		}
	}
	return n
}

// Engine53 is the stock Engine 5.3.0 player's decoder timeline (libavformat/libavcodec 58, FFmpeg 4.x). Version 1
// encodes FFmpeg's mp3dec/mov start rules as EngineX has applied them since #178/#318; the lavf58 sample-exact
// validation in the ARM sandbox (helper H2) decides which of them become Measured.
var Engine53 = Timeline{Name: "engine-5.3", Version: 1, Rules: []Rule{
	{"mp3:Xing:LAME*", AtomF | AtomD | AtomP, Measured, "FFmpeg 7.1 mp3dec, E-R34-1; #178 OfflineAnalyzer trackData = WAV count"},
	{"mp3:Info:LAME*", AtomF | AtomD | AtomP, Measured, "FFmpeg 7.1 mp3dec, E-R34-1; #178 OfflineAnalyzer trackData = WAV count"},
	{"mp3:Xing:Lavc*", AtomF | AtomD | AtomP, Measured, "FFmpeg 7.1 mp3dec, E-R34-1"},
	{"mp3:Info:Lavc*", AtomF | AtomD | AtomP, Measured, "FFmpeg 7.1 mp3dec, E-R34-1"},
	{"mp3:Xing:Lavf*", AtomF | AtomD | AtomP, Inferred, "FFmpeg mp3dec prefix rule (same code path as Lavc)"},
	{"mp3:Info:Lavf*", AtomF | AtomD | AtomP, Inferred, "FFmpeg mp3dec prefix rule (same code path as Lavc)"},
	{"mp3:Xing:*", AtomF, Measured, "FFmpeg 7.1: tag frame dropped, no delay without a LAME/Lavc/Lavf prefix (E-R34-1 xingonly)"},
	{"mp3:Info:*", AtomF, Inferred, "FFmpeg mp3dec: Info frames handled like Xing"},
	{"mp3:VBRI:*", AtomF, Measured, "FFmpeg 7.1 drops the VBRI frame (decode bit-identical to the untagged file, 2026-12-06)"},
	{"mp3:none:*", 0, Measured, "no tag: nothing trimmed (E-R34-1 lame -t)"},
	{"aac*", AtomLastMP4, Inferred, "FFmpeg mov.c: iTunSMPB parsed after the trak overrides the edit list (7.1 measured 2026-12-06); empty edits: start_time only"},
	{"alac", 0, Inferred, "lossless"},
	{"flac", 0, Measured, "lossless"},
	{"wav", 0, Measured, "lossless"},
	{"aiff", 0, Measured, "lossless"},
}}

// Rekordbox7 is rekordbox 7's timeline as far as it is known. Its MP3 decoder trims nothing; whether it plays the
// tag frame depends on the extension's encoder string (#318; dj-usb-tkit PVBR frame counting).
var Rekordbox7 = Timeline{Name: "rekordbox-7", Version: 1, Rules: []Rule{
	{"mp3:Info:LAME*", 0, Measured, "rekordbox 7.2.17 macOS PQTZ on #178 click fixtures (+50 ms at 44.1 kHz = 2257 - pre-echo); #318"},
	{"mp3:Xing:LAME*", 0, Measured, "rekordbox 7.2.17 macOS PQTZ on #178 click fixtures; #318"},
	{"mp3:Info:Lavc*", AtomF, Inferred, "#318 (maintainer's rekordbox runs), dj-usb-tkit PVBR: Lavc header frame not counted"},
	{"mp3:Xing:Lavc*", AtomF, Inferred, "#318, dj-usb-tkit PVBR"},
	{"mp3:Info:Lavf*", AtomF, Inferred, "#318, dj-usb-tkit PVBR"},
	{"mp3:Xing:Lavf*", AtomF, Inferred, "#318, dj-usb-tkit PVBR"},
	{"mp3:Xing:none", 0, Measured, "rekordbox 7.2.17 PQTZ on #178 fixture 04 (Xing frame without extension played)"},
	{"mp3:Info:iTunes*", 0, Inferred, "dj-usb-tkit PVBR: iTunes header frame counted"},
	{"mp3:Xing:iTunes*", 0, Inferred, "dj-usb-tkit PVBR: iTunes header frame counted"},
	{"mp3:Info:Lame*", AtomF, Open, "dj-usb-tkit PVBR says not counted; EngineX #318 assumed played: kit K1 enc-Lame-mixed decides"},
	{"mp3:Xing:Lame*", AtomF, Open, "as above"},
	{"mp3:VBRI:*", 0, Open, "dj-usb-tkit: rekordbox counted the VBRI frame in some files and not in others"},
	{"mp3:none:*", 0, Measured, "rekordbox 7.2.17 PQTZ on #178 headerless LAME/FFmpeg/shine fixtures"},
	{"mp3:*", 0, Open, "unknown extension or layout"},
	{"aac*", 0, Inferred, "priming kept (EngineX #318 maintainer runs; dj-usb-tkit)"},
	{"alac", 0, Inferred, "lossless"},
	{"flac", 0, Inferred, "lossless"},
	{"wav", 0, Measured, "#178 reference WAV"},
	{"aiff", 0, Inferred, "lossless"},
}}
