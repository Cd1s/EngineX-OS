//go:build !arm && !arm64

package bgxfrontend

import "math"

func dotF32Fast(a, b []float32) float32 {
	return dotF32Scalar(a, b)
}

func resampleDecim2SymFast(src, fHalf []float32, fCenter float32, dst []float32, nOut, half int) {
	resampleDecim2SymScalar(src, fHalf, fCenter, dst, nOut, half)
}

func magScaleF32Fast(re, im, dst []float32, scale float32, n int) {
	magScaleF32Scalar(re, im, dst, scale, n)
}

func onsetFluxFast(re, im, prevLog []float32, n int, initOnly bool) float32 {
	return onsetFluxScalar(re, im, prevLog, n, initOnly)
}

func fft32Radix4StageFast(re, im, stageW []float32, n, q int) bool {
	return false
}

// Keep unused math import satisfied if needed in other files.
var _ = math.Sqrt
