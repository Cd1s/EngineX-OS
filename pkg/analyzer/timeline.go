package analyzer

import (
	"encoding/binary"
	"io"
	"math/bits"
	"os"
	"strconv"
	"strings"
)

// TimelineInfo reports detected audio container/codec provenance and the exact sample-origin
// offset between an FFmpeg 4.4.3+ decode and stock Engine OS 5.3.0 / 5.4.0 player playback,
// derived from the AudioTimeline research measurements (E5, E7, E11b, E15, E22, E24E/F).
//
// Sign convention:
//
//	EngineSample = FFmpegSample + FFmpegToEngineSamples
//	EngineTimeS  = FFmpegTimeS  + FFmpegToEngineSec
type TimelineInfo struct {
	Format                string  `json:"format"`
	Codec                 string  `json:"codec,omitempty"`
	SampleRate            int     `json:"sample_rate,omitempty"`
	FFmpegToEngineSamples int64   `json:"ffmpeg_to_engine_samples"`
	FFmpegToEngineSec     float64 `json:"ffmpeg_to_engine_s"`
	Exact                 bool    `json:"exact"`
	Rule                  string  `json:"rule"`
}

// SniffFormat returns a short lowercase format name ("wav", "flac", "aiff", "ogg", "mp4", "mp3", "adts", "unknown")
// from the initial bytes of path (skipping leading ID3v2 tags where appropriate).
func SniffFormat(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := ProbeTimelineReader(f)
	if err != nil {
		return "", err
	}
	return info.Format, nil
}

// ProbeTimeline inspects file headers (reading at most a few hundred KiB of metadata)
// and computes the exact AudioTimeline FFmpeg->Engine 5.3/5.4 sample offset.
func ProbeTimeline(path string) (TimelineInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return TimelineInfo{}, err
	}
	defer f.Close()
	return ProbeTimelineReader(f)
}

// ProbeTimelineReader computes TimelineInfo from a seekable reader.
func ProbeTimelineReader(rs io.ReadSeeker) (TimelineInfo, error) {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return TimelineInfo{}, err
	}
	var head [16]byte
	n, err := io.ReadFull(rs, head[:])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return TimelineInfo{}, err
	}
	b := head[:n]
	if len(b) >= 12 && string(b[0:4]) == "RIFF" && string(b[8:12]) == "WAVE" {
		return TimelineInfo{Format: "wav", Codec: "pcm", Exact: true, Rule: "lossless_zero_offset"}, nil
	}
	if len(b) >= 12 && string(b[0:4]) == "FORM" && (string(b[8:12]) == "AIFF" || string(b[8:12]) == "AIFC") {
		return TimelineInfo{Format: "aiff", Codec: "pcm", Exact: true, Rule: "lossless_zero_offset"}, nil
	}
	if len(b) >= 4 && string(b[0:4]) == "fLaC" {
		return TimelineInfo{Format: "flac", Codec: "flac", Exact: true, Rule: "lossless_zero_offset"}, nil
	}
	if len(b) >= 4 && string(b[0:4]) == "OggS" {
		return TimelineInfo{Format: "ogg", Codec: "vorbis_or_opus", Exact: true, Rule: "ogg_ffmpeg_identical"}, nil
	}
	if len(b) >= 8 && string(b[4:8]) == "ftyp" {
		return probeMP4Timeline(rs, 0)
	}
	return probeMP3OrWrappedTimeline(rs)
}

var (
	mpegSampleRates = [4][3]int{
		{11025, 12000, 8000},  // MPEG 2.5 (ver=0)
		{0, 0, 0},             // reserved (ver=1)
		{22050, 24000, 16000}, // MPEG 2   (ver=2)
		{44100, 48000, 32000}, // MPEG 1   (ver=3)
	}
	mpeg1L3Bitrates = [16]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}
	mpeg2L3Bitrates = [16]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0}
)

type mp3FrameHdr struct {
	version    int
	layer      int
	hasCRC     bool
	sampleRate int
	bitrate    int
	padding    int
	chanMode   int
	frameBytes int
	samples    int
}

func parseMP3Header(b []byte) (mp3FrameHdr, bool) {
	if len(b) < 4 {
		return mp3FrameHdr{}, false
	}
	if b[0] != 0xFF || (b[1]&0xE0) != 0xE0 {
		return mp3FrameHdr{}, false
	}
	ver := int((b[1] >> 3) & 0x3)
	layer := int((b[1] >> 1) & 0x3)
	hasCRC := (b[1] & 0x1) == 0
	brIdx := int((b[2] >> 4) & 0xF)
	srIdx := int((b[2] >> 2) & 0x3)
	pad := int((b[2] >> 1) & 0x1)
	chanMode := int((b[3] >> 6) & 0x3)
	if ver == 1 || layer == 0 || brIdx == 0 || brIdx == 15 || srIdx == 3 {
		return mp3FrameHdr{}, false
	}
	sr := mpegSampleRates[ver][srIdx]
	if sr == 0 || layer != 1 {
		return mp3FrameHdr{}, false
	}
	var br, samples, frameBytes int
	if ver == 3 {
		br = mpeg1L3Bitrates[brIdx] * 1000
		samples = 1152
		frameBytes = (144*br)/sr + pad
	} else {
		br = mpeg2L3Bitrates[brIdx] * 1000
		samples = 576
		frameBytes = (72*br)/sr + pad
	}
	if frameBytes < 24 {
		return mp3FrameHdr{}, false
	}
	return mp3FrameHdr{
		version:    ver,
		layer:      layer,
		hasCRC:     hasCRC,
		sampleRate: sr,
		bitrate:    br,
		padding:    pad,
		chanMode:   chanMode,
		frameBytes: frameBytes,
		samples:    samples,
	}, true
}

func hasMP3TagFrame(frame []byte, h mp3FrameHdr) bool {
	var sideInfo int
	if h.version == 3 {
		if h.chanMode == 3 {
			sideInfo = 17
		} else {
			sideInfo = 32
		}
	} else {
		if h.chanMode == 3 {
			sideInfo = 9
		} else {
			sideInfo = 17
		}
	}
	// AudioTimeline TRANSFER-SPEC §1.2.5: check Xing/Info at 4+side, then 4+2+side (CRC), else VBRI at 36.
	for _, off := range [2]int{4 + sideInfo, 4 + 2 + sideInfo} {
		if off+4 <= len(frame) {
			tag := string(frame[off : off+4])
			if tag == "Xing" || tag == "Info" {
				return true
			}
		}
	}
	if len(frame) >= 40 && string(frame[36:40]) == "VBRI" {
		return true
	}
	return false
}

func probeMP3OrWrappedTimeline(rs io.ReadSeeker) (TimelineInfo, error) {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return TimelineInfo{}, err
	}
	var pos int64
	for tags := 0; tags < 16; tags++ {
		var hdr [10]byte
		if _, err := io.ReadFull(rs, hdr[:]); err != nil {
			break
		}
		if string(hdr[0:3]) != "ID3" || (hdr[6]&0x80) != 0 || (hdr[7]&0x80) != 0 || (hdr[8]&0x80) != 0 || (hdr[9]&0x80) != 0 {
			break
		}
		sz := int64(hdr[6])<<21 | int64(hdr[7])<<14 | int64(hdr[8])<<7 | int64(hdr[9])
		footer := int64(0)
		if hdr[5]&0x10 != 0 {
			footer = 10
		}
		pos += 10 + sz + footer
		if _, err := rs.Seek(pos, io.SeekStart); err != nil {
			break
		}
	}
	if _, err := rs.Seek(pos, io.SeekStart); err != nil {
		return TimelineInfo{}, err
	}

	buf := make([]byte, 131072)
	n, _ := io.ReadFull(rs, buf)
	buf = buf[:n]
	if len(buf) >= 4 && string(buf[0:4]) == "fLaC" {
		return TimelineInfo{Format: "flac", Codec: "flac", Exact: true, Rule: "lossless_id3_wrapped"}, nil
	}
	if len(buf) >= 8 && string(buf[4:8]) == "ftyp" {
		return probeMP4Timeline(rs, pos)
	}
	if len(buf) >= 2 && buf[0] == 0xFF && (buf[1]&0xF6) == 0xF0 {
		return TimelineInfo{Format: "adts", Codec: "aac", Exact: true, Rule: "adts_ffmpeg_identical"}, nil
	}

	scanLimit := len(buf) - 4
	if scanLimit > 65536 {
		scanLimit = 65536
	}
	for off := 0; off <= scanLimit; off++ {
		h, ok := parseMP3Header(buf[off:])
		if !ok {
			continue
		}
		if off+h.frameBytes+4 <= len(buf) {
			h2, ok2 := parseMP3Header(buf[off+h.frameBytes:])
			if !ok2 || h2.sampleRate != h.sampleRate {
				continue
			}
		}
		end := off + h.frameBytes
		if end > len(buf) {
			end = len(buf)
		}
		frame := buf[off:end]
		if off > 0 && hasMP3TagFrame(frame, h) {
			// AudioTimeline E24E/E24F verified Engine 5.3/5.4 rule:
			// A Xing/Info/VBRI tag behind non-ID3 bytes causes Engine to drop the first frame FFmpeg decodes.
			shift := -int64(h.samples)
			return TimelineInfo{
				Format:                "mp3",
				Codec:                 "mp3",
				SampleRate:            h.sampleRate,
				FFmpegToEngineSamples: shift,
				FFmpegToEngineSec:     float64(shift) / float64(h.sampleRate),
				Exact:                 true,
				Rule:                  "mp3_tag_behind_bytes_engine_drop_frame",
			}, nil
		}
		return TimelineInfo{
			Format:                "mp3",
			Codec:                 "mp3",
			SampleRate:            h.sampleRate,
			FFmpegToEngineSamples: 0,
			FFmpegToEngineSec:     0,
			Exact:                 true,
			Rule:                  "mp3_engine_matches_ffmpeg443",
		}, nil
	}

	return TimelineInfo{Format: "unknown", Exact: false, Rule: "unrecognized_header"}, nil
}

// maxMP4PrimingSamples bounds MP4 edit-list priming to match pkg/compat/audio_mp4.go (Row 499):
// larger media_time values represent trimmed clip/chapter edits rather than encoder priming.
const maxMP4PrimingSamples = 16384

func isKnownMP4AudioCodec(c string) bool {
	switch c {
	case "mp4a", "alac", "fLaC", "Opus", "ipcm", "lpcm", "sowt", "twos":
		return true
	default:
		return false
	}
}

type mp4TrackState struct {
	handlerType    string
	codec          string
	sampleRate     int
	mediaTimescale uint32
	elstMediaTime  int64
	hasElst        bool
	elstInvalid    bool
	elstErrRule    string
	emptyEdits     int
	smpbPriming    int64
	hasSMPB        bool
}

type mp4ProbeState struct {
	movieTimescale uint32
	soundTrack     mp4TrackState
	foundSound     bool
	moovSMPB       int64
	hasMoovSMPB    bool
	moovChildIdx   int
	udtaChildIdx   int
	soundChildIdx  int
}

func probeMP4Timeline(rs io.ReadSeeker, startOffset int64) (TimelineInfo, error) {
	fileSize, err := rs.Seek(0, io.SeekEnd)
	if err != nil {
		return TimelineInfo{Format: "mp4", Exact: false, Rule: "mp4_seek_error"}, nil
	}
	if startOffset < 0 || startOffset > fileSize {
		return TimelineInfo{Format: "mp4", Exact: false, Rule: "mp4_invalid_offset"}, nil
	}
	if _, err := rs.Seek(startOffset, io.SeekStart); err != nil {
		return TimelineInfo{Format: "mp4", Exact: false, Rule: "mp4_seek_error"}, nil
	}
	st := mp4ProbeState{udtaChildIdx: -1, soundChildIdx: -1}
	scanMP4Top(rs, startOffset, fileSize, &st)

	if !st.foundSound {
		return TimelineInfo{
			Format: "mp4",
			Exact:  false,
			Rule:   "mp4_no_sound_track",
		}, nil
	}

	tr := st.soundTrack
	switch tr.codec {
	case "alac":
		if tr.elstInvalid || tr.emptyEdits > 0 || (tr.hasElst && tr.elstMediaTime > 0) {
			return TimelineInfo{
				Format:     "mp4",
				Codec:      "alac",
				SampleRate: tr.sampleRate,
				Exact:      false,
				Rule:       "mp4_alac_with_elst",
			}, nil
		}
		return TimelineInfo{
			Format:                "mp4",
			Codec:                 "alac",
			SampleRate:            tr.sampleRate,
			FFmpegToEngineSamples: 0,
			FFmpegToEngineSec:     0,
			Exact:                 true,
			Rule:                  "mp4_alac_lossless_zero_offset",
		}, nil

	case "mp4a":
		sr := tr.sampleRate
		if sr <= 0 && tr.mediaTimescale >= 8000 && tr.mediaTimescale <= 384000 {
			sr = int(tr.mediaTimescale)
		}
		if tr.elstInvalid {
			rule := tr.elstErrRule
			if rule == "" {
				rule = "mp4_aac_elst_invalid"
			}
			return TimelineInfo{
				Format:     "mp4",
				Codec:      "aac",
				SampleRate: sr,
				Exact:      false,
				Rule:       rule,
			}, nil
		}
		// AudioTimeline Bug 2 / E5 / E7 / E11b / E15 / E22 proven Engine 5.3/5.4 player rule:
		// FFmpeg trims max(1024*floor(e/1024), g); Engine's player playback & cue coordinate
		// applies an additional -e shift whenever an edit list priming media_time e > 0 is present.
		if tr.hasElst && tr.elstMediaTime > 0 {
			if sr <= 0 {
				return TimelineInfo{
					Format: "mp4",
					Codec:  "aac",
					Exact:  false,
					Rule:   "mp4_aac_missing_sample_rate",
				}, nil
			}
			var scaled uint64
			if tr.mediaTimescale > 0 && uint64(tr.mediaTimescale) != uint64(sr) {
				hi, lo := bits.Mul64(uint64(tr.elstMediaTime), uint64(sr))
				scale := uint64(tr.mediaTimescale)
				if hi >= scale {
					return TimelineInfo{
						Format:     "mp4",
						Codec:      "aac",
						SampleRate: sr,
						Exact:      false,
						Rule:       "mp4_aac_elst_overflow",
					}, nil
				}
				scaled, _ = bits.Div64(hi, lo, scale)
			} else {
				scaled = uint64(tr.elstMediaTime)
			}
			if scaled >= maxMP4PrimingSamples {
				return TimelineInfo{
					Format:     "mp4",
					Codec:      "aac",
					SampleRate: sr,
					Exact:      false,
					Rule:       "mp4_aac_elst_exceeds_priming_cap",
				}, nil
			}
			e := int64(scaled)
			smpbDisagree := false
			if tr.hasSMPB && tr.smpbPriming > 0 && tr.smpbPriming != e {
				smpbDisagree = true
			} else if st.hasMoovSMPB && st.udtaChildIdx > st.soundChildIdx && st.moovSMPB > 0 && st.moovSMPB != e {
				smpbDisagree = true
			}
			shift := -e
			rule := "mp4_aac_elst_engine_double_trim"
			exact := tr.emptyEdits == 0 && !smpbDisagree
			if smpbDisagree {
				rule = "mp4_aac_smpb_elst_disagree"
			} else if tr.emptyEdits > 0 {
				rule = "mp4_aac_elst_empty_edit"
			}
			return TimelineInfo{
				Format:                "mp4",
				Codec:                 "aac",
				SampleRate:            sr,
				FFmpegToEngineSamples: shift,
				FFmpegToEngineSec:     float64(shift) / float64(sr),
				Exact:                 exact,
				Rule:                  rule,
			}, nil
		}
		if tr.emptyEdits > 0 {
			return TimelineInfo{
				Format:     "mp4",
				Codec:      "aac",
				SampleRate: sr,
				Exact:      false,
				Rule:       "mp4_aac_elst_empty_edit",
			}, nil
		}
		return TimelineInfo{
			Format:                "mp4",
			Codec:                 "aac",
			SampleRate:            sr,
			FFmpegToEngineSamples: 0,
			FFmpegToEngineSec:     0,
			Exact:                 true,
			Rule:                  "mp4_aac_no_elst_matches_ffmpeg",
		}, nil

	case "fLaC", "Opus", "ipcm", "lpcm", "sowt", "twos":
		if tr.elstInvalid || tr.emptyEdits > 0 || (tr.hasElst && tr.elstMediaTime > 0) {
			return TimelineInfo{
				Format:     "mp4",
				Codec:      tr.codec,
				SampleRate: tr.sampleRate,
				Exact:      false,
				Rule:       "mp4_other_with_elst",
			}, nil
		}
		return TimelineInfo{
			Format:     "mp4",
			Codec:      tr.codec,
			SampleRate: tr.sampleRate,
			Exact:      true,
			Rule:       "mp4_other_matches_ffmpeg",
		}, nil

	default:
		return TimelineInfo{
			Format:     "mp4",
			Codec:      tr.codec,
			SampleRate: tr.sampleRate,
			Exact:      false,
			Rule:       "mp4_unrecognized_codec",
		}, nil
	}
}

func readMP4BoxHeader(rs io.ReadSeeker, pos, end int64) (boxType string, bodyStart, bodyEnd int64, ok bool) {
	if pos < 0 || end < pos || end-pos < 8 {
		return "", 0, 0, false
	}
	if _, err := rs.Seek(pos, io.SeekStart); err != nil {
		return "", 0, 0, false
	}
	var hdr [16]byte
	if _, err := io.ReadFull(rs, hdr[:8]); err != nil {
		return "", 0, 0, false
	}
	size := int64(binary.BigEndian.Uint32(hdr[0:4]))
	boxType = string(hdr[4:8])
	hdrLen := int64(8)
	if size == 1 {
		if end-pos < 16 {
			return "", 0, 0, false
		}
		if _, err := io.ReadFull(rs, hdr[8:16]); err != nil {
			return "", 0, 0, false
		}
		u64 := binary.BigEndian.Uint64(hdr[8:16])
		if u64 < 16 || u64 > uint64(end-pos) {
			return "", 0, 0, false
		}
		size = int64(u64)
		hdrLen = 16
	} else if size == 0 {
		size = end - pos
	}
	if size < hdrLen || size > end-pos {
		return "", 0, 0, false
	}
	return boxType, pos + hdrLen, pos + size, true
}

func scanMP4Top(rs io.ReadSeeker, start, end int64, st *mp4ProbeState) {
	const maxBoxesPerLevel = 256
	pos := start
	for count := 0; end-pos >= 8 && count < maxBoxesPerLevel; count++ {
		boxType, bodyStart, bodyEnd, ok := readMP4BoxHeader(rs, pos, end)
		if !ok {
			return
		}
		if boxType == "moov" {
			scanMP4Moov(rs, bodyStart, bodyEnd, st)
			return
		}
		pos = bodyEnd
	}
}

func scanMP4Moov(rs io.ReadSeeker, start, end int64, st *mp4ProbeState) {
	const maxBoxesPerLevel = 256
	pos := start
	for count := 0; end-pos >= 8 && count < maxBoxesPerLevel; count++ {
		boxType, bodyStart, bodyEnd, ok := readMP4BoxHeader(rs, pos, end)
		if !ok {
			return
		}
		switch boxType {
		case "mvhd":
			parseMVHD(rs, bodyStart, bodyEnd, st)
		case "udta":
			if st.udtaChildIdx < 0 {
				st.udtaChildIdx = count
			}
			var tmp mp4TrackState
			scanMP4Meta(rs, bodyStart, bodyEnd, 0, &tmp)
			if tmp.hasSMPB {
				st.moovSMPB = tmp.smpbPriming
				st.hasMoovSMPB = true
			}
		case "trak":
			// AudioTimeline TRANSFER-SPEC §1.3.3: select the first trak whose mdia/hdlr is "soun"
			if !st.foundSound {
				var tr mp4TrackState
				scanMP4Trak(rs, bodyStart, bodyEnd, 0, &tr)
				if tr.handlerType == "soun" || (tr.handlerType == "" && isKnownMP4AudioCodec(tr.codec)) {
					st.soundTrack = tr
					st.foundSound = true
					st.soundChildIdx = count
				}
			}
		}
		st.moovChildIdx = count + 1
		pos = bodyEnd
	}
}

func scanMP4Trak(rs io.ReadSeeker, start, end int64, depth int, tr *mp4TrackState) {
	if depth > 6 || start >= end {
		return
	}
	const maxBoxesPerLevel = 256
	pos := start
	for count := 0; end-pos >= 8 && count < maxBoxesPerLevel; count++ {
		boxType, bodyStart, bodyEnd, ok := readMP4BoxHeader(rs, pos, end)
		if !ok {
			return
		}
		switch boxType {
		case "edts", "mdia", "minf", "stbl":
			scanMP4Trak(rs, bodyStart, bodyEnd, depth+1, tr)
		case "udta":
			scanMP4Meta(rs, bodyStart, bodyEnd, 0, tr)
		case "hdlr":
			parseHDLR(rs, bodyStart, bodyEnd, tr)
		case "mdhd":
			parseMDHD(rs, bodyStart, bodyEnd, tr)
		case "elst":
			parseELST(rs, bodyStart, bodyEnd, tr)
		case "stsd":
			parseSTSD(rs, bodyStart, bodyEnd, tr)
		}
		pos = bodyEnd
	}
}

func scanMP4Meta(rs io.ReadSeeker, start, end int64, depth int, tr *mp4TrackState) {
	if depth > 6 || start >= end {
		return
	}
	const maxBoxesPerLevel = 256
	pos := start
	for count := 0; end-pos >= 8 && count < maxBoxesPerLevel; count++ {
		boxType, bodyStart, bodyEnd, ok := readMP4BoxHeader(rs, pos, end)
		if !ok {
			return
		}
		switch boxType {
		case "meta":
			if bodyStart+4 < bodyEnd {
				scanMP4Meta(rs, bodyStart+4, bodyEnd, depth+1, tr)
			}
			if !tr.hasSMPB {
				scanMP4Meta(rs, bodyStart, bodyEnd, depth+1, tr)
			}
		case "ilst":
			scanMP4Meta(rs, bodyStart, bodyEnd, depth+1, tr)
		case "----":
			parseFreeformAtom(rs, bodyStart, bodyEnd, tr)
		}
		pos = bodyEnd
	}
}

func parseHDLR(rs io.ReadSeeker, start, end int64, tr *mp4TrackState) {
	if end-start < 12 {
		return
	}
	var buf [12]byte
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		return
	}
	if _, err := io.ReadFull(rs, buf[:]); err != nil {
		return
	}
	tr.handlerType = string(buf[8:12])
}

func parseMVHD(rs io.ReadSeeker, start, end int64, st *mp4ProbeState) {
	if end-start < 20 {
		return
	}
	buf := make([]byte, 32)
	n := end - start
	if n > int64(len(buf)) {
		n = int64(len(buf))
	}
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		return
	}
	if _, err := io.ReadFull(rs, buf[:n]); err != nil {
		return
	}
	ver := buf[0]
	if ver == 0 && n >= 16 {
		st.movieTimescale = binary.BigEndian.Uint32(buf[12:16])
	} else if ver == 1 && n >= 24 {
		st.movieTimescale = binary.BigEndian.Uint32(buf[20:24])
	}
}

func parseMDHD(rs io.ReadSeeker, start, end int64, tr *mp4TrackState) {
	if end-start < 20 {
		return
	}
	buf := make([]byte, 32)
	n := end - start
	if n > int64(len(buf)) {
		n = int64(len(buf))
	}
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		return
	}
	if _, err := io.ReadFull(rs, buf[:n]); err != nil {
		return
	}
	ver := buf[0]
	if ver == 0 && n >= 16 {
		ts := binary.BigEndian.Uint32(buf[12:16])
		if ts > 0 {
			tr.mediaTimescale = ts
		}
	} else if ver == 1 && n >= 24 {
		ts := binary.BigEndian.Uint32(buf[20:24])
		if ts > 0 {
			tr.mediaTimescale = ts
		}
	}
}

func parseELST(rs io.ReadSeeker, start, end int64, tr *mp4TrackState) {
	if tr.hasElst || tr.elstInvalid {
		return
	}
	if end-start < 8 {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_truncated"
		return
	}
	n := end - start
	if n > 4096 {
		n = 4096
	}
	buf := make([]byte, n)
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_read_error"
		return
	}
	if _, err := io.ReadFull(rs, buf); err != nil {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_read_error"
		return
	}
	ver := buf[0]
	if ver > 1 {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_unsupported_version"
		return
	}
	entrySize := 12
	if ver == 1 {
		entrySize = 20
	}
	rawCount := binary.BigEndian.Uint32(buf[4:8])
	if rawCount == 0 {
		return
	}
	payload := end - start - 8
	if payload < 0 || uint64(rawCount) > uint64(payload)/uint64(entrySize) {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_truncated"
		return
	}
	limit := rawCount
	if limit > 16 {
		limit = 16
	}
	off := 8
	for i := uint32(0); i < limit; i++ {
		if off+entrySize > len(buf) {
			tr.elstInvalid = true
			tr.elstErrRule = "mp4_aac_elst_truncated"
			return
		}
		var mediaTime int64
		var mediaRate uint32
		if ver == 1 {
			mediaTime = int64(binary.BigEndian.Uint64(buf[off+8 : off+16]))
			mediaRate = binary.BigEndian.Uint32(buf[off+16 : off+20])
		} else {
			mediaTime = int64(int32(binary.BigEndian.Uint32(buf[off+4 : off+8])))
			mediaRate = binary.BigEndian.Uint32(buf[off+8 : off+12])
		}
		off += entrySize
		if mediaTime == -1 {
			tr.emptyEdits++
			continue
		}
		if mediaTime < 0 {
			tr.elstInvalid = true
			tr.elstErrRule = "mp4_aac_elst_invalid_media_time"
			return
		}
		if mediaRate != 0x00010000 {
			tr.elstInvalid = true
			tr.elstErrRule = "mp4_aac_elst_non_unit_rate"
			return
		}
		tr.elstMediaTime = mediaTime
		tr.hasElst = true
		return
	}
	if rawCount > limit {
		tr.elstInvalid = true
		tr.elstErrRule = "mp4_aac_elst_too_many_empty_edits"
	}
}

func parseSTSD(rs io.ReadSeeker, start, end int64, tr *mp4TrackState) {
	if end-start < 16 {
		return
	}
	n := end - start
	if n > 256 {
		n = 256
	}
	buf := make([]byte, n)
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		return
	}
	if _, err := io.ReadFull(rs, buf); err != nil {
		return
	}
	if len(buf) < 16 || binary.BigEndian.Uint32(buf[4:8]) == 0 {
		return
	}
	entryType := string(buf[12:16])
	tr.codec = entryType
	if isKnownMP4AudioCodec(entryType) && len(buf) >= 44 {
		sr := int(binary.BigEndian.Uint16(buf[40:42]))
		if sr >= 8000 && sr <= 384000 {
			tr.sampleRate = sr
		}
	}
}

func parseFreeformAtom(rs io.ReadSeeker, start, end int64, tr *mp4TrackState) {
	n := end - start
	if n <= 0 || n > 4096 {
		return
	}
	buf := make([]byte, n)
	if _, err := rs.Seek(start, io.SeekStart); err != nil {
		return
	}
	if _, err := io.ReadFull(rs, buf); err != nil {
		return
	}
	var name, dataVal string
	pos := 0
	for pos+8 <= len(buf) {
		sz32 := binary.BigEndian.Uint32(buf[pos : pos+4])
		typ := string(buf[pos+4 : pos+8])
		if sz32 < 8 || uint64(sz32) > uint64(len(buf)-pos) {
			break
		}
		sz := int(sz32)
		if typ == "name" && sz > 12 {
			name = string(buf[pos+12 : pos+sz])
		} else if typ == "data" && sz > 16 {
			dataVal = string(buf[pos+16 : pos+sz])
		}
		pos += sz
	}
	if name == "iTunSMPB" {
		fields := strings.Fields(dataVal)
		if len(fields) >= 2 {
			if priming, err := strconv.ParseInt(fields[1], 16, 64); err == nil && priming >= 0 {
				tr.smpbPriming = priming
				tr.hasSMPB = true
			}
		}
	}
}
