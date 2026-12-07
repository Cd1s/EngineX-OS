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
	if a&AtomP != 0 {
		n += 529 // the decoder delay; gapless decoders drop it with D, some (lame --decode, mpg123) on any MP3
	}
	if a&AtomSMPB != 0 {
		n += f.MP4.SMPBPriming
	}
	if a&AtomElst != 0 {
		n += f.MP4.ElstPriming
	}
	if a&AtomLastMP4 != 0 {
		// libavformat mov.c parses iTunSMPB into the current stream's start_pad: before the trak there is no
		// stream yet and the tag is ignored; after it, it overrides the edit list's value.
		if f.MP4.SMPBPriming > 0 && !f.MP4.UdtaBeforeTrak {
			n += f.MP4.SMPBPriming
		} else {
			n += f.MP4.ElstPriming
		}
	}
	return n
}

// Engine53 is the stock Engine 5.3.0 decoder timeline: libavformat 58.76.100 / libavcodec 58.134.100 (FFmpeg 4.4.3;
// 5.4.0 and the Gen-2 aarch64 build ship the same release). The rules were measured with helper H2's engine-decode,
// which replays the stock read path (open, probe, seek ts=-10000 ANY, avcodec_decode_audio4, swr) against the stock
// libraries and is bit-identical to PCM tapped inside the stock OfflineAnalyzer on 36 of 38 files (the 2 AAC files
// differ by < 1e-3). On the 98 kit-K1 files of three songs its start equals FFmpeg 7.1's in every class (lag 0).
var Engine53 = Timeline{Name: "engine-5.3", Version: 2, Rules: []Rule{
	{"mp3:Xing:LAME*", AtomF | AtomD | AtomP, Measured, ev53},
	{"mp3:Info:LAME*", AtomF | AtomD | AtomP, Measured, ev53 + "; #178 stock OfflineAnalyzer trackData = WAV count"},
	{"mp3:Xing:Lavc*", AtomF | AtomD | AtomP, Measured, ev53},
	{"mp3:Info:Lavc*", AtomF | AtomD | AtomP, Measured, ev53},
	{"mp3:Xing:Lavf*", AtomF | AtomD | AtomP, Measured, ev53 + " (K1 enc-Lavf)"},
	{"mp3:Info:Lavf*", AtomF | AtomD | AtomP, Measured, ev53 + " (K1 enc-Lavf)"},
	{"mp3:Xing:*", AtomF, Measured, ev53 + ": tag frame dropped, no delay without a LAME/Lavc/Lavf prefix (xingonly)"},
	{"mp3:Info:*", AtomF, Measured, ev53 + " (enc-Lame-mixed, enc-iTunes)"},
	{"mp3:VBRI:*", AtomF, Measured, ev53 + ": the VBRI frame is dropped (H2 pink-vbri-155, K1 vbri)"},
	// Junk before the first frame (E-R8-1, stock lavf58): FFmpeg reads no tag; a tag frame its resync accepts is decoded
	// as silent audio, one whose header differs from the audio frames is skipped with the junk. No gapless delay.
	{"mp3:junk:Xing:played", 0, Measured, "E-R8-1 (lavf58 engine-decode vs go-mp3 of the clean file)"},
	{"mp3:junk:Info:played", 0, Measured, "E-R8-1"},
	{"mp3:junk:Xing:skipped", AtomF, Measured, "E-R8-1; FFmpeg 7.1 junk 1-8 bytes before a Lavc file"},
	{"mp3:junk:Info:skipped", AtomF, Measured, "E-R8-1; FFmpeg 7.1 junk 1-8 bytes before a Lavc file"},
	{"mp3:junk:*", 0, Open, "VBRI after junk: not measured"},
	{"mp3:none:*", 0, Measured, ev53},
	// iTunSMPB after the trak and an edit list that disagree: linear decoding trims the iTunSMPB priming, but after a
	// seek libavformat's timestamps follow the edit list (lead's engine-seek on K1 aac-smpbmismatch: every seek lands
	// 1088 = 2112 - 1024 samples off the linear timeline, exact match otherwise). No single offset is right for both.
	{"aac:smpb:elst:disagree", AtomLastMP4, Open, ev53 + "; seek timeline differs from linear by SMPB - elst"},
	{"aac:smpb:elst:emptyedit:disagree", AtomLastMP4, Open, ev53 + "; seek timeline differs from linear by SMPB - elst"},
	{"aac*", AtomLastMP4, Measured, ev53 + "; H2 M4A matrix: an iTunSMPB in a udta before the trak is ignored, after it it wins; seeks consistent"},
	{"alac", 0, Measured, ev53},
	{"flac", 0, Measured, ev53},
	{"wav", 0, Measured, ev53},
	{"aiff", 0, Measured, ev53},
}}

const ev53 = "lavf58.76 engine-decode = stock OfflineAnalyzer tap (H2, 2026-12-06), start = FFmpeg 7.1 on K1"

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
