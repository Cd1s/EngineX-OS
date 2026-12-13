//go:build !arm

package analyzer

func decodeStereo16Fast(raw []byte, dst []float32, frames int) {
	decodeStereo16Scalar(raw, dst, frames)
}
