//go:build arm

package bgxmodel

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
		if tag == 16 { // AT_HWCAP
			return (val & (1 << 12)) != 0 // HWCAP_NEON
		}
	}
	return false
}

//go:noescape
func sgemmMicro4x8NEON(a, w, c *float32, kPad, ldaBytes, ldcBytes int)

//go:noescape
func sgemmMicro1x8NEON(a, w, c *float32, kPad int)

//go:noescape
func diagSSMPassNEON(x, buf, params, state *float32, T, hVec4, deltaRowBytes, addToBuf int)

//go:noescape
func geluInplaceNEON(x, coeffs *float32, n4 int)

//go:noescape
func addBiasGeluRowsNEON(data, bias, coeffs *float32, rows, cols4, deltaRowBytes int)

//go:noescape
func gluResidualNEON(x, oA, oG, bA, bG, coeffs *float32, n4 int)

// 16 float32 constants packed for q4..q7 (d8..d15):
// q4: [c0, c1, c2, c3]
// q5: [c4, log2e, 1.0, -86.0]
// q6: [86.0, 127.5, 127.0, 1.5957691216]
// q7: [0.0713548163, 0, 0, 0]
var actNEONCoeffs = [16]float32{
	1.0000020265579224,
	0.6931144595146179,
	0.240193173289299,
	0.055955175310373306,
	0.009760084562003613,
	1.4426950408889634,
	1.0,
	-86.0,
	86.0,
	127.5,
	127.0,
	1.5957691216,
	0.0713548163,
	0, 0, 0,
}

func sgemmPackedFast(a []float32, m, lda int, wPacked []float32, nPad, kPad int, c []float32, ldc int) {
	if !hasNEON || m <= 0 || nPad == 0 || kPad == 0 {
		sgemmPackedScalar(a, m, lda, wPacked, nPad, kPad, c, ldc)
		return
	}
	nPanels := nPad / 8
	ldaBytes := lda * 4
	ldcBytes := ldc * 4
	for p := 0; p < nPanels; p++ {
		nOff := p * 8
		wPtr := &wPacked[p*kPad*8]
		row := 0
		for ; row+3 < m; row += 4 {
			sgemmMicro4x8NEON(&a[row*lda], wPtr, &c[row*ldc+nOff], kPad, ldaBytes, ldcBytes)
		}
		for ; row < m; row++ {
			sgemmMicro1x8NEON(&a[row*lda], wPtr, &c[row*ldc+nOff], kPad)
		}
	}
}

func diagSSMPassFast(x, buf, params, state []float32, T, hPad int, backward bool) {
	if T <= 0 || hPad <= 0 {
		return
	}
	if !hasNEON || hPad%4 != 0 {
		diagSSMPassScalar(x, buf, params, state, T, hPad, backward)
		return
	}
	hVec4 := hPad / 4
	if !backward {
		diagSSMPassNEON(&x[0], &buf[0], &params[0], &state[0], T, hVec4, 0, 0)
	} else {
		off := (T - 1) * hPad
		diagSSMPassNEON(&x[off], &buf[off], &params[0], &state[0], T, hVec4, -2*hPad*4, 1)
	}
}

func geluInplaceFast(x []float32, n int) {
	if hasNEON && n >= 4 {
		n4 := n &^ 3
		geluInplaceNEON(&x[0], &actNEONCoeffs[0], n4>>2)
		if n4 < n {
			geluInplaceScalar(x[n4:], n-n4)
		}
		return
	}
	geluInplaceScalar(x, n)
}

func addBiasGeluRowsFast(data, bias []float32, rows, cols, stride int) {
	if rows <= 0 || cols <= 0 {
		return
	}
	if hasNEON && cols >= 4 && cols%4 == 0 {
		cols4 := cols >> 2
		deltaBytes := (stride - cols) * 4
		addBiasGeluRowsNEON(&data[0], &bias[0], &actNEONCoeffs[0], rows, cols4, deltaBytes)
		return
	}
	addBiasGeluRowsScalar(data, bias, rows, cols, stride)
}

func gluResidualRowFast(x, oA, oG, bA, bG []float32, h int) {
	if hasNEON && h >= 4 {
		h4 := h &^ 3
		gluResidualNEON(&x[0], &oA[0], &oG[0], &bA[0], &bG[0], &actNEONCoeffs[0], h4>>2)
		if h4 < h {
			gluResidualRowScalar(x[h4:], oA[h4:], oG[h4:], bA[h4:], bG[h4:], h-h4)
		}
		return
	}
	gluResidualRowScalar(x, oA, oG, bA, bG, h)
}
