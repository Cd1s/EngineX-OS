//go:build arm

package analyzer

import (
	"encoding/binary"
	"os"
)

var hasNEON = detectARMv7NEON()

func detectARMv7NEON() bool {
	data, err := os.ReadFile("/proc/self/auxv")
	if err != nil {
		return false
	}
	for i := 0; i+8 <= len(data); i += 8 {
		tag := binary.LittleEndian.Uint32(data[i : i+4])
		val := binary.LittleEndian.Uint32(data[i+4 : i+8])
		if tag == 0 {
			break
		}
		if tag == 16 {
			return (val & (1 << 12)) != 0
		}
	}
	return false
}

//go:noescape
func decodeWAVStereo16NEON(src *byte, dst *float32, frames int)

func decodeStereo16Fast(raw []byte, dst []float32, frames int) {
	if hasNEON && frames >= 4 {
		n4 := frames &^ 3
		decodeWAVStereo16NEON(&raw[0], &dst[0], n4)
		if n4 < frames {
			decodeStereo16Scalar(raw[n4*4:], dst[n4:], frames-n4)
		}
		return
	}
	decodeStereo16Scalar(raw, dst, frames)
}
