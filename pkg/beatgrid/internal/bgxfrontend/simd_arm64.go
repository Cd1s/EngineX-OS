//go:build arm64

package bgxfrontend

//go:noescape
func dotF32NEON64(a, b *float32, n int) float32

//go:noescape
func resampleDecim2SymNEON64(src, fHalf *float32, fCenter float32, dst *float32, nOut, half int)

func dotF32Fast(a, b []float32) float32 {
	n := len(a)
	if n == 0 {
		return 0
	}
	if n >= 4 {
		return dotF32NEON64(&a[0], &b[0], n)
	}
	return dotF32Scalar(a, b)
}

func resampleDecim2SymFast(src, fHalf []float32, fCenter float32, dst []float32, nOut, half int) {
	if nOut >= 4 && half > 0 {
		n4 := nOut &^ 3
		resampleDecim2SymNEON64(&src[0], &fHalf[0], fCenter, &dst[0], n4, half)
		if n4 < nOut {
			resampleDecim2SymScalar(src[n4*2:], fHalf, fCenter, dst[n4:], nOut-n4, half)
		}
		return
	}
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
