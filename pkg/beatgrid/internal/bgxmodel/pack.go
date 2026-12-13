package bgxmodel

// pad4 rounds n up to the next multiple of 4.
func pad4(n int) int { return (n + 3) &^ 3 }

// pad8 rounds n up to the next multiple of 8.
func pad8(n int) int { return (n + 7) &^ 7 }

// packedMatrix stores an eagerly dequantized FP32 weight matrix [outC, inC] repacked into
// 8-output-column panels of shape [nPad/8, kPad, 8] for contiguous unit-stride SIMD loads.
type packedMatrix struct {
	outC int
	inC  int
	nPad int
	kPad int
	data []float32 // [nPad/8 * kPad * 8]
	bias []float32 // [nPad]
}

// packRowMajorF32 packs a row-major [outC, inC] float32 matrix and optional bias [outC].
func packRowMajorF32(w []float32, bias []float32, outC, inC int) packedMatrix {
	nPad := pad8(outC)
	kPad := pad4(inC)
	data := make([]float32, nPad*kPad)
	nPanels := nPad / 8
	for p := 0; p < nPanels; p++ {
		dstPanel := data[p*kPad*8:]
		for k := 0; k < inC; k++ {
			row := dstPanel[k*8 : k*8+8]
			for r := 0; r < 8; r++ {
				oc := p*8 + r
				if oc < outC {
					row[r] = w[oc*inC+k]
				}
			}
		}
	}
	bPad := make([]float32, nPad)
	if len(bias) > 0 {
		copy(bPad, bias[:outC])
	}
	return packedMatrix{
		outC: outC,
		inC:  inC,
		nPad: nPad,
		kPad: kPad,
		data: data,
		bias: bPad,
	}
}

// packLinearWeight eagerly dequantizes and packs a linearWeight [outC, inC].
func packLinearWeight(lw linearWeight) packedMatrix {
	if !lw.isInt8 {
		return packRowMajorF32(lw.f32, lw.bias, lw.outC, lw.inC)
	}
	f32 := make([]float32, lw.outC*lw.inC)
	for oc := 0; oc < lw.outC; oc++ {
		sc := lw.scales[oc]
		src := lw.i8[oc*lw.inC : (oc+1)*lw.inC]
		dst := f32[oc*lw.inC : (oc+1)*lw.inC]
		for k := 0; k < lw.inC; k++ {
			dst[k] = float32(src[k]) * sc
		}
	}
	return packRowMajorF32(f32, lw.bias, lw.outC, lw.inC)
}

// sgemmPacked computes C[0:m, 0:w.nPad] = A[0:m, 0:w.kPad] * W^T using 4x8 register-blocked
// SIMD microkernels. Row stride of A is lda (>= w.kPad) and row stride of C is ldc (>= w.nPad).
func sgemmPacked(a []float32, m, lda int, w *packedMatrix, c []float32, ldc int) {
	if m <= 0 || w.nPad == 0 || w.kPad == 0 {
		return
	}
	sgemmPackedFast(a, m, lda, w.data, w.nPad, w.kPad, c, ldc)
}
