//go:build arm

package bgxfrontend

import (
	"encoding/binary"
	"os"
)

var hasNEON = detectARMv7NEON()

// detectARMv7NEON reads Linux /proc/self/auxv AT_HWCAP (type 16) and checks HWCAP_NEON (bit 12).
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
		if tag == 16 { // AT_HWCAP
			return (val & (1 << 12)) != 0 // HWCAP_NEON
		}
	}
	return false
}

//go:noescape
func dotF32NEON(a, b *float32, n int) float32

//go:noescape
func resampleDecim2SymNEON(src, fHalf *float32, fCenter float32, dst *float32, nOut, half int)

//go:noescape
func magScaleF32NEON(re, im, dst *float32, scale float32, n int)

//go:noescape
func onsetFluxNEON(re, im, prevLog, coeffs *float32, n, initOnly int) float32

//go:noescape
func fft32Radix4StageNEON(re, im, stageW *float32, nGroups, q int)

// [c8, c7, c6, c5, c4, c3, c2, ln2] matching fastLog1pf32
var log1pNEONCoeffs = [8]float32{
	-0.10094170272350311,
	0.1645689159631729,
	-0.17350903153419495,
	0.19870620965957642,
	-0.24957844614982605,
	0.3333594501018524,
	-0.5000066757202148,
	0.6931471805599453,
}

func dotF32Fast(a, b []float32) float32 {
	n := len(a)
	if n == 0 {
		return 0
	}
	if hasNEON && n >= 4 {
		return dotF32NEON(&a[0], &b[0], n)
	}
	return dotF32Scalar(a, b)
}

func resampleDecim2SymFast(src, fHalf []float32, fCenter float32, dst []float32, nOut, half int) {
	if hasNEON && nOut >= 4 && half > 0 {
		n4 := nOut &^ 3
		resampleDecim2SymNEON(&src[0], &fHalf[0], fCenter, &dst[0], n4, half)
		if n4 < nOut {
			resampleDecim2SymScalar(src[n4*2:], fHalf, fCenter, dst[n4:], nOut-n4, half)
		}
		return
	}
	resampleDecim2SymScalar(src, fHalf, fCenter, dst, nOut, half)
}

func magScaleF32Fast(re, im, dst []float32, scale float32, n int) {
	if hasNEON && n >= 4 {
		n4 := n &^ 3
		magScaleF32NEON(&re[0], &im[0], &dst[0], scale, n4)
		if n4 < n {
			magScaleF32Scalar(re[n4:], im[n4:], dst[n4:], scale, n-n4)
		}
		return
	}
	magScaleF32Scalar(re, im, dst, scale, n)
}

func onsetFluxFast(re, im, prevLog []float32, n int, initOnly bool) float32 {
	if hasNEON && n >= 4 {
		n4 := n &^ 3
		flag := 0
		if initOnly {
			flag = 1
		}
		acc := onsetFluxNEON(&re[0], &im[0], &prevLog[0], &log1pNEONCoeffs[0], n4, flag)
		if n4 < n {
			acc += onsetFluxScalar(re[n4:], im[n4:], prevLog[n4:], n-n4, initOnly)
		}
		return acc
	}
	return onsetFluxScalar(re, im, prevLog, n, initOnly)
}

func fft32Radix4StageFast(re, im, stageW []float32, n, q int) bool {
	if !hasNEON || q < 4 || q%4 != 0 || len(stageW) == 0 {
		return false
	}
	nGroups := n / (q << 2)
	if nGroups <= 0 {
		return false
	}
	fft32Radix4StageNEON(&re[0], &im[0], &stageW[0], nGroups, q)
	return true
}
