//go:build arm64

package bgxmodel

//go:noescape
func sgemmMicro4x8NEON64(a, w, c *float32, kPad, ldaBytes, ldcBytes int)

//go:noescape
func sgemmMicro1x8NEON64(a, w, c *float32, kPad int)

//go:noescape
func diagSSMPassNEON64(x, buf, params, state *float32, T, hVec4, deltaRowBytes, addToBuf int)

func sgemmPackedFast(a []float32, m, lda int, wPacked []float32, nPad, kPad int, c []float32, ldc int) {
	if m <= 0 || nPad == 0 || kPad == 0 {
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
			sgemmMicro4x8NEON64(&a[row*lda], wPtr, &c[row*ldc+nOff], kPad, ldaBytes, ldcBytes)
		}
		for ; row < m; row++ {
			sgemmMicro1x8NEON64(&a[row*lda], wPtr, &c[row*ldc+nOff], kPad)
		}
	}
}

func diagSSMPassFast(x, buf, params, state []float32, T, hPad int, backward bool) {
	if T <= 0 || hPad <= 0 {
		return
	}
	if hPad%4 != 0 {
		diagSSMPassScalar(x, buf, params, state, T, hPad, backward)
		return
	}
	hVec4 := hPad / 4
	if !backward {
		diagSSMPassNEON64(&x[0], &buf[0], &params[0], &state[0], T, hVec4, 0, 0)
	} else {
		off := (T - 1) * hPad
		diagSSMPassNEON64(&x[off], &buf[off], &params[0], &state[0], T, hVec4, -2*hPad*4, 1)
	}
}

func geluInplaceFast(x []float32, n int) {
	geluInplaceScalar(x, n)
}

func addBiasGeluRowsFast(data, bias []float32, rows, cols, stride int) {
	addBiasGeluRowsScalar(data, bias, rows, cols, stride)
}

func gluResidualRowFast(x, oA, oG, bA, bG []float32, h int) {
	gluResidualRowScalar(x, oA, oG, bA, bG, h)
}
