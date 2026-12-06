// Package offsetengine converts time positions between the audio timelines of different decoders of the same file.
//
// A decoder's timeline differs from another's only by how many leading samples each one drops or inserts, so every
// timeline here is one number per file: the trim, in samples, that a decoder takes off the raw decode of all frames
// (tag frames included, no gapless handling). The trim is a sum of structural atoms that the file header states:
//
//	F  the leading Xing/Info/VBRI tag frame (1152 or 576 samples)
//	D  the encoder delay from a LAME/Lavf/Lavc extension
//	P  529, the MPEG Layer III decoder delay that gapless decoders take off together with D
//	S  the iTunSMPB priming of an MP4, E its first non-empty edit (in samples)
//
// For a position t in a source timeline, the same sound in a target timeline is at t - Delta with
// Delta = trim(target) - trim(source). Which atoms a decoder trims is a rule per structural class, held as data with
// the evidence behind it (Timeline). A class whose rule is not measured on both sides gives no Delta: the caller keeps
// its earlier behaviour, and the class is listed as open. The engine reads headers only. It never decodes, rewrites or
// re-encodes audio, and it runs nowhere near Engine's audio thread.
package offsetengine

import (
	"io"
	"os"
	"strings"

	"github.com/Cd1s/EngineX-OS/internal/audioheader"
	"github.com/Cd1s/EngineX-OS/pkg/compat"
)

// ModelVersion changes whenever a Timeline rule changes a Delta. It goes with every applied Delta so that a row knows
// which model placed it.
const ModelVersion = 1

// Facts is everything the header says about where decoders start a file.
type Facts struct {
	Format     string // "mp3", "aac", "alac", "flac", "wav", "aiff", "" (unknown)
	SampleRate int

	// MP3
	Tag          string // "Xing", "Info", "VBRI", ""
	F            int    // samples of the tag frame, 0 without one
	Encoder      string // the extension's 9-byte encoder string, trimmed
	Family       string // "LAME", "Lavc", "Lavf", "Lame" (mixed case), "iTunes", "other", "" (no extension)
	D            int    // encoder delay of a LAME/Lavc/Lavf extension (FFmpeg reads no other)
	DelayField   bool   // the extension is one FFmpeg takes a delay from
	TagCRC       string // see audioheader.MP3Info.TagCRC
	CRCProtected bool

	// MP4
	MP4 compat.MP4Timing
}

// Class is the structural class key used by Timeline rules and reports.
func (f Facts) Class() string {
	switch f.Format {
	case "mp3":
		c := "mp3:" + orNone(f.Tag) + ":" + orNone(f.Family)
		if f.CRCProtected {
			c += ":crcprot"
		}
		return c
	case "aac":
		c := "aac"
		if f.MP4.SMPBPriming > 0 {
			c += ":smpb"
		}
		if f.MP4.ElstPriming > 0 {
			c += ":elst"
		}
		if f.MP4.EmptyEdits > 0 {
			c += ":emptyedit"
		}
		if f.MP4.SMPBPriming > 0 && f.MP4.ElstPriming > 0 && f.MP4.SMPBPriming != f.MP4.ElstPriming {
			c += ":disagree"
			if f.MP4.UdtaBeforeTrak {
				c += ":udtafirst"
			}
		}
		return c
	}
	return orNone(f.Format)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// family names the extension's encoder string the way rekordbox and FFmpeg tell them apart (byte-exact prefixes).
func family(enc string) string {
	switch {
	case enc == "":
		return ""
	case strings.HasPrefix(enc, "LAME"):
		return "LAME"
	case strings.HasPrefix(enc, "Lavc"):
		return "Lavc"
	case strings.HasPrefix(enc, "Lavf"):
		return "Lavf"
	case strings.HasPrefix(enc, "Lame"):
		return "Lame"
	case strings.HasPrefix(enc, "iTunes"):
		return "iTunes"
	}
	return "other"
}

// Probe reads Facts from the file at path.
func Probe(path string) (Facts, error) {
	f, err := os.Open(path)
	if err != nil {
		return Facts{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return Facts{}, err
	}
	return ProbeReader(f, st.Size(), path)
}

// ProbeReader reads Facts from r (of the given size); nameHint gives the extension.
func ProbeReader(r io.ReaderAt, size int64, nameHint string) (Facts, error) {
	info, err := compat.AudioHeaderReader(r, size, nameHint)
	if err != nil {
		return Facts{}, err
	}
	fa := Facts{Format: info.Format, SampleRate: info.SampleRate}
	switch info.Format {
	case "mp3":
		m, err := audioheader.ReadMP3(io.NewSectionReader(r, 0, size), size)
		if err != nil {
			return Facts{}, err
		}
		fa.Tag, fa.F, fa.Encoder = m.Tag, m.TagFrameSamples, m.Encoder
		if m.Tag == "Xing" || m.Tag == "Info" {
			fa.Family = family(m.Encoder)
		}
		fa.D, fa.DelayField = m.EncoderDelay, m.LAMEApplied
		fa.TagCRC, fa.CRCProtected = m.TagCRC, m.CRCProtected
	case "aac", "":
		if compat.IsMP4AudioPath(nameHint) {
			fa.MP4 = compat.ReadMP4Timing(r, size)
			if fa.MP4.OK && fa.MP4.Codec == "alac" {
				fa.Format = "alac"
			} else if fa.MP4.OK && fa.MP4.Codec == "mp4a" {
				fa.Format = "aac"
				if fa.SampleRate == 0 {
					fa.SampleRate = fa.MP4.SampleRate
				}
			}
		}
	}
	return fa, nil
}
