package compat

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"strings"

	"github.com/Cd1s/EngineX-OS/internal/audioheader"
)

// ErrRangeUnavailable reports that a partial reader does not hold a requested
// byte offset yet (for example, an unfetched HTTP byte range).
var ErrRangeUnavailable = errors.New("compat: byte range not fetched")

const (
	durationProbeMaxID3   = 16 << 20
	durationProbeChunk    = 96 << 10
	durationProbeMaxTail  = 256 << 10
	oggTailScanBytes      = 64 << 10
	minValidDurationSec   = 0.01
	maxValidDurationSec   = 86400
	id3v1TrailerBytes     = 128
	maxChainedID3SkipHint = 8
)

func clampDurationMS(sec float64) int64 {
	if math.IsNaN(sec) || math.IsInf(sec, 0) || sec < minValidDurationSec || sec > maxValidDurationSec {
		return 0
	}
	return int64(math.Round(sec * 1000))
}

// AudioDurationFile returns the duration in milliseconds of the audio file at path,
// or 0 if its headers do not carry a valid duration.
func AudioDurationFile(path string) int64 {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0
	}
	return AudioDurationFromReader(f, st.Size(), path)
}

// AudioDurationFromReader inspects audio container headers in r (of total byte size)
// and returns the duration in milliseconds, or 0 if unavailable.
//
// In addition to AudioHeaderReader's Xing/VBRI/FLAC/WAV/AIFF/M4A checks, it falls back
// to file-size/bitrate for CBR MP3 files without a Xing/Info frame and inspects
// page 0 + tail granule_position for Ogg Vorbis/Opus files.
func AudioDurationFromReader(r io.ReaderAt, size int64, nameHint string) int64 {
	if r == nil || size <= 0 {
		return 0
	}
	lower := strings.ToLower(nameHint)
	if strings.HasSuffix(lower, ".ogg") {
		return clampDurationMS(oggDurationSeconds(r, size))
	}

	info, err := AudioHeaderReader(r, size, nameHint)
	if (err == nil || (info.Format == "flac" && errors.Is(err, ErrRangeUnavailable))) && info.Duration > 0 {
		return clampDurationMS(info.Duration)
	}
	if err == nil && info.Format == "mp3" && info.Duration == 0 && info.Bitrate > 0 {
		sr := io.NewSectionReader(r, 0, size)
		baseOff, id3Err := audioheader.SkipID3Seeker(sr, size)
		if id3Err == nil && size > baseOff {
			audioBytes := size - baseOff
			if audioBytes > id3v1TrailerBytes {
				var tag [3]byte
				if _, tagErr := r.ReadAt(tag[:], size-id3v1TrailerBytes); tagErr == nil && string(tag[:]) == "TAG" {
					audioBytes -= id3v1TrailerBytes
				}
			}
			if audioBytes > 0 {
				return clampDurationMS(float64(audioBytes) * 8.0 / float64(info.Bitrate*1000))
			}
		}
	}
	return 0
}

func oggPage0Info(r io.ReaderAt, size int64) (sampleRate uint32, preSkip uint64, serial uint32, ok bool) {
	if size < 35 {
		return 0, 0, 0, false
	}
	headLen := int(min(size, 4096))
	head := make([]byte, headLen)
	if n, err := r.ReadAt(head, 0); err != nil && n < 35 {
		return 0, 0, 0, false
	}
	if string(head[:4]) != "OggS" || head[4] != 0 || head[5]&0x02 == 0 {
		return 0, 0, 0, false
	}
	nsegs := int(head[26])
	hdrEnd := 27 + nsegs
	if len(head) <= hdrEnd {
		return 0, 0, 0, false
	}
	serial = binary.LittleEndian.Uint32(head[14:18])
	payload := head[hdrEnd:]
	if len(payload) >= 16 && string(payload[:7]) == "\x01vorbis" {
		sr := binary.LittleEndian.Uint32(payload[12:16])
		if sr >= 8000 && sr <= 384000 {
			return sr, 0, serial, true
		}
		return 0, 0, 0, false
	}
	if len(payload) >= 19 && string(payload[:8]) == "OpusHead" {
		pre := uint64(binary.LittleEndian.Uint16(payload[10:12]))
		return 48000, pre, serial, true
	}
	return 0, 0, 0, false
}

func oggDurationSeconds(r io.ReaderAt, size int64) float64 {
	sr, preSkip, serial, ok := oggPage0Info(r, size)
	if !ok {
		return 0
	}
	tailStart := max(int64(0), size-oggTailScanBytes)
	tailLen := int(size - tailStart)
	tail := make([]byte, tailLen)
	if n, err := r.ReadAt(tail, tailStart); err != nil && n < tailLen {
		return 0
	}
	for i := len(tail) - 27; i >= 0; i-- {
		if tail[i] != 'O' || tail[i+1] != 'g' || tail[i+2] != 'g' || tail[i+3] != 'S' {
			continue
		}
		if tail[i+4] != 0 || tail[i+5] > 0x07 {
			continue
		}
		if binary.LittleEndian.Uint32(tail[i+14:i+18]) != serial {
			continue
		}
		if 27+int(tail[i+26]) > len(tail)-i {
			continue
		}
		granule := int64(binary.LittleEndian.Uint64(tail[i+6 : i+14]))
		if granule <= 0 {
			continue
		}
		samples := uint64(granule)
		if samples > preSkip {
			samples -= preSkip
		}
		return float64(samples) / float64(sr)
	}
	return 0
}

func canReadAt(r io.ReaderAt, off int64) bool {
	if off < 0 {
		return false
	}
	var b [1]byte
	n, err := r.ReadAt(b[:], off)
	return err == nil && n == 1
}

// NextRangeHint suggests at most one bounded follow-up byte range [start, start+length-1]
// when a prefix read did not reach the metadata needed for AudioDurationFromReader
// (for example, an ID3v2 tag larger than the prefix, a trailing MP4 moov box, or an
// Ogg file tail).
func NextRangeHint(r io.ReaderAt, size int64, nameHint string) (start, length int64, ok bool) {
	if r == nil || size <= 0 {
		return 0, 0, false
	}
	var off int64
	for count := 0; count < maxChainedID3SkipHint && off+10 <= size; count++ {
		if !canReadAt(r, off) {
			break
		}
		var h [10]byte
		if _, err := r.ReadAt(h[:], off); err != nil {
			break
		}
		if string(h[:3]) != "ID3" || h[3] < 2 || h[3] > 4 {
			break
		}
		if (h[6]|h[7]|h[8]|h[9])&0x80 != 0 {
			break
		}
		n := int64(h[6])<<21 | int64(h[7])<<14 | int64(h[8])<<7 | int64(h[9])
		if n > durationProbeMaxID3 {
			break
		}
		next := off + 10 + n
		if h[5]&0x10 != 0 && h[3] == 4 {
			next += 10
		}
		if next >= size {
			break
		}
		off = next
	}
	if off > 0 && off < size && off <= durationProbeMaxID3 && !canReadAt(r, off) {
		return off, min(size-off, durationProbeChunk), true
	}

	lower := strings.ToLower(nameHint)
	if IsMP4AudioPath(lower) || strings.HasSuffix(lower, ".aac") {
		var hdr [12]byte
		if off+12 <= size && canReadAt(r, off+11) && func() bool { _, e := r.ReadAt(hdr[:], off); return e == nil }() && string(hdr[4:8]) == "ftyp" {
			pos := off
			for n := 0; pos <= size-8 && n < 4096; n++ {
				if !canReadAt(r, pos+7) {
					break
				}
				var b [16]byte
				if _, err := r.ReadAt(b[:8], pos); err != nil {
					break
				}
				boxSize, head := uint64(binary.BigEndian.Uint32(b[:4])), int64(8)
				switch boxSize {
				case 0:
					boxSize = uint64(size - pos)
				case 1:
					if pos > size-16 || !canReadAt(r, pos+15) {
						boxSize = 0
						break
					}
					if _, err := r.ReadAt(b[8:], pos+8); err != nil {
						boxSize = 0
						break
					}
					boxSize, head = binary.BigEndian.Uint64(b[8:]), 16
				}
				if boxSize < uint64(head) || boxSize > uint64(size-pos) {
					break
				}
				end := pos + int64(boxSize)
				kind := string(b[4:8])
				if kind == "moov" {
					dataStart := pos + head
					if (!canReadAt(r, dataStart) || !canReadAt(r, end-1)) && end > dataStart {
						return dataStart, min(end-dataStart, durationProbeMaxTail), true
					}
					return 0, 0, false
				}
				if kind == "mdat" && end < size && !canReadAt(r, end) {
					return end, min(size-end, durationProbeMaxTail), true
				}
				pos = end
			}
			if size > durationProbeChunk {
				tStart := max(int64(0), size-(128<<10))
				if !canReadAt(r, tStart) {
					return tStart, min(size-tStart, durationProbeMaxTail), true
				}
			}
		}
	}

	if strings.HasSuffix(lower, ".ogg") && size > durationProbeChunk {
		if _, _, _, ok := oggPage0Info(r, size); ok {
			tStart := max(int64(0), size-oggTailScanBytes)
			if !canReadAt(r, tStart) || !canReadAt(r, size-1) {
				return tStart, size - tStart, true
			}
		}
	}
	return 0, 0, false
}
