package bgxfrontend

import "math"

func dotF32Scalar(a, b []float32) float32 {
	n := len(a)
	var s0, s1, s2, s3 float32
	i := 0
	for ; i+3 < n; i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	s := (s0 + s1) + (s2 + s3)
	for ; i < n; i++ {
		s += a[i] * b[i]
	}
	return s
}

func resampleDecim2SymScalar(src, fHalf []float32, fCenter float32, dst []float32, nOut, half int) {
	taps := 2*half + 1
	last := taps - 1
	if half > 0 {
		_ = fHalf[half-1]
	}
	j := 0
	for ; j+1 < nOut; j += 2 {
		s0 := src[j*2 : j*2+taps]
		s1 := src[j*2+2 : j*2+2+taps]
		_ = s0[last]
		_ = s1[last]
		a0, a1, a2, a3 := fCenter*s0[half], float32(0), float32(0), float32(0)
		b0, b1, b2, b3 := fCenter*s1[half], float32(0), float32(0), float32(0)
		k := 0
		r := last
		for ; k+3 < half; k, r = k+4, r-4 {
			f0, f1, f2, f3 := fHalf[k], fHalf[k+1], fHalf[k+2], fHalf[k+3]
			a0 += f0 * (s0[k] + s0[r])
			a1 += f1 * (s0[k+1] + s0[r-1])
			a2 += f2 * (s0[k+2] + s0[r-2])
			a3 += f3 * (s0[k+3] + s0[r-3])
			b0 += f0 * (s1[k] + s1[r])
			b1 += f1 * (s1[k+1] + s1[r-1])
			b2 += f2 * (s1[k+2] + s1[r-2])
			b3 += f3 * (s1[k+3] + s1[r-3])
		}
		for ; k < half; k, r = k+1, r-1 {
			fk := fHalf[k]
			a0 += fk * (s0[k] + s0[r])
			b0 += fk * (s1[k] + s1[r])
		}
		dst[j] = (a0 + a1) + (a2 + a3)
		dst[j+1] = (b0 + b1) + (b2 + b3)
	}
	for ; j < nOut; j++ {
		s0 := src[j*2 : j*2+taps]
		_ = s0[last]
		acc := fCenter * s0[half]
		for k := 0; k < half; k++ {
			acc += fHalf[k] * (s0[k] + s0[last-k])
		}
		dst[j] = acc
	}
}

func magScaleF32Scalar(re, im, dst []float32, scale float32, n int) {
	if n <= 0 {
		return
	}
	_ = re[n-1]
	_ = im[n-1]
	_ = dst[n-1]
	for k := 0; k < n; k++ {
		rk, ik := re[k], im[k]
		dst[k] = float32(math.Sqrt(float64(rk*rk+ik*ik))) * scale
	}
}

func onsetFluxScalar(re, im, prevLog []float32, n int, initOnly bool) float32 {
	if n <= 0 {
		return 0
	}
	_ = re[n-1]
	_ = im[n-1]
	_ = prevLog[n-1]
	if initOnly {
		for k := 0; k < n; k++ {
			rk, ik := re[k], im[k]
			mag := float32(math.Sqrt(float64(rk*rk + ik*ik)))
			prevLog[k] = fastLog1pf32(100.0 * mag)
		}
		return 0
	}
	var flux float32
	for k := 0; k < n; k++ {
		rk, ik := re[k], im[k]
		mag := float32(math.Sqrt(float64(rk*rk + ik*ik)))
		lv := fastLog1pf32(100.0 * mag)
		diff := lv - prevLog[k]
		if diff > 0 {
			flux += diff
		}
		prevLog[k] = lv
	}
	return flux
}
