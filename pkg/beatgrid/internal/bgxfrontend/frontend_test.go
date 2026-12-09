package bgxfrontend

import (
	"math"
	"testing"
)

func TestFFTRoundTrip(t *testing.T) {
	n := 1024
	plan := NewFFTPlan(n)
	re := make([]float64, n)
	im := make([]float64, n)
	orig := make([]float64, n)
	for i := 0; i < n; i++ {
		v := math.Sin(2.0*math.Pi*7.0*float64(i)/float64(n)) + 0.3*math.Cos(2.0*math.Pi*31.0*float64(i)/float64(n))
		re[i] = v
		orig[i] = v
	}
	plan.Forward(re, im)
	plan.Inverse(re, im)
	for i := 0; i < n; i++ {
		if d := math.Abs(re[i] - orig[i]); d > 1e-12 {
			t.Fatalf("re[%d] err %g > 1e-12", i, d)
		}
		if d := math.Abs(im[i]); d > 1e-12 {
			t.Fatalf("im[%d] err %g > 1e-12", i, d)
		}
	}

	// Verify RealFFTPlan matches full complex FFT to < 1e-12 across all 513 bins
	rplan := NewRealFFTPlan(n)
	rRe := make([]float64, n/2+1)
	rIm := make([]float64, n/2+1)
	rplan.Forward(orig, rRe, rIm)

	cRe := append([]float64(nil), orig...)
	cIm := make([]float64, n)
	plan.Forward(cRe, cIm)
	for k := 0; k <= n/2; k++ {
		if d := math.Abs(rRe[k] - cRe[k]); d > 1e-12 {
			t.Fatalf("RealFFT re[%d] err %g > 1e-12", k, d)
		}
		if d := math.Abs(rIm[k] - cIm[k]); d > 1e-12 {
			t.Fatalf("RealFFT im[%d] err %g > 1e-12", k, d)
		}
	}
}

func TestLogMelStreamEqualsBatch(t *testing.T) {
	sr := DefaultSampleRate
	n := sr*3 + 123 // ~3.005s
	x := make([]float32, n)
	for i := 0; i < n; i++ {
		tt := float64(i) / float64(sr)
		x[i] = float32(0.5*math.Sin(2*math.Pi*220*tt) + 0.3*math.Sin(2*math.Pi*1760*tt))
	}

	ext := NewLogMelExtractor()
	batch, nBatch := ext.Extract(x)

	stream := NewLogMelStream()
	for pos := 0; pos < len(x); pos += 1009 {
		end := pos + 1009
		if end > len(x) {
			end = len(x)
		}
		stream.Process(x[pos:end])
	}
	stOut, nStream := stream.Finish()

	if nBatch != nStream {
		t.Fatalf("frame count mismatch: batch=%d stream=%d", nBatch, nStream)
	}
	var maxDiff float64
	for i := range batch {
		d := math.Abs(float64(batch[i] - stOut[i]))
		if d > maxDiff {
			maxDiff = d
		}
	}
	if maxDiff > 0 {
		t.Fatalf("stream vs batch max diff = %g, want exact 0", maxDiff)
	}
}

func TestOnsetStreamEqualsBatch(t *testing.T) {
	sr := OnsetSampleRate
	n := sr*2 + 77
	x := make([]float32, n)
	for i := 0; i < n; i++ {
		if i%4410 < 100 {
			x[i] = float32(math.Sin(2 * math.Pi * 880 * float64(i) / float64(sr)))
		}
	}
	ext := NewOnsetExtractor()
	batch, fps1 := ext.Extract(x)

	st := NewOnsetStream()
	for pos := 0; pos < len(x); pos += 733 {
		end := pos + 733
		if end > len(x) {
			end = len(x)
		}
		st.Process(x[pos:end])
	}
	stOut, fps2 := st.Finish()
	if fps1 != fps2 || len(batch) != len(stOut) {
		t.Fatalf("mismatch fps (%v vs %v) or len (%d vs %d)", fps1, fps2, len(batch), len(stOut))
	}
	for i := range batch {
		if batch[i] != stOut[i] {
			t.Fatalf("onset[%d] mismatch: %v vs %v", i, batch[i], stOut[i])
		}
	}
}

func TestResampleSineAccuracy(t *testing.T) {
	for _, srcSR := range []int{22050, 44100, 48000} {
		dur := 2.0
		n := int(dur * float64(srcSR))
		x := make([]float32, n)
		freq := 440.0
		for i := 0; i < n; i++ {
			x[i] = float32(math.Sin(2.0 * math.Pi * freq * float64(i) / float64(srcSR)))
		}
		y := ResampleMono(x, srcSR, DefaultSampleRate)
		wantLen := int(math.Ceil(float64(n) * float64(DefaultSampleRate) / float64(srcSR)))
		if len(y) != wantLen {
			t.Fatalf("srcSR=%d: len=%d, want %d", srcSR, len(y), wantLen)
		}
		// Check interior samples away from edge transients
		var maxErr float64
		for i := 200; i < len(y)-200; i++ {
			want := math.Sin(2.0 * math.Pi * freq * float64(i) / float64(DefaultSampleRate))
			if d := math.Abs(float64(y[i]) - want); d > maxErr {
				maxErr = d
			}
		}
		if maxErr > 1e-3 {
			t.Fatalf("srcSR=%d: interior sine max err = %g > 1e-3", srcSR, maxErr)
		}
	}
}

func TestRealFFT32AndSIMDKernelParity(t *testing.T) {
	// 1. RealFFT32Plan vs float64 RealFFTPlan
	n := 1024
	p64 := NewRealFFTPlan(n)
	p32 := NewRealFFT32Plan(n)
	x64 := make([]float64, n)
	x32 := make([]float32, n)
	for i := 0; i < n; i++ {
		v := math.Sin(2*math.Pi*13*float64(i)/float64(n)) + 0.4*math.Cos(2*math.Pi*97*float64(i)/float64(n)) - 0.2*math.Sin(2*math.Pi*211*float64(i)/float64(n))
		x64[i] = v
		x32[i] = float32(v)
	}
	re64, im64 := make([]float64, n/2+1), make([]float64, n/2+1)
	re32, im32 := make([]float32, n/2+1), make([]float32, n/2+1)
	p64.Forward(x64, re64, im64)
	p32.Forward(x32, re32, im32)
	var maxFFT float64
	for k := 0; k <= n/2; k++ {
		if d := math.Abs(float64(re32[k]) - re64[k]); d > maxFFT {
			maxFFT = d
		}
		if d := math.Abs(float64(im32[k]) - im64[k]); d > maxFFT {
			maxFFT = d
		}
	}
	if maxFFT > 5e-4 {
		t.Fatalf("RealFFT32 vs float64 max diff = %g > 5e-4", maxFFT)
	}

	// 2. dotF32Fast vs scalar across odd & aligned lengths
	for _, m := range []int{1, 3, 4, 7, 15, 16, 17, 33, 69, 128} {
		a := make([]float32, m)
		b := make([]float32, m)
		for i := 0; i < m; i++ {
			a[i] = float32(math.Sin(float64(i+1) * 0.31))
			b[i] = float32(math.Cos(float64(i+1) * 0.17))
		}
		got := dotF32Fast(a, b)
		want := dotF32Scalar(a, b)
		if d := math.Abs(float64(got - want)); d > 1e-4 {
			t.Fatalf("dotF32Fast len=%d: got=%v want=%v diff=%g", m, got, want, d)
		}
	}

	// 3. resampleDecim2SymFast vs scalar
	half := 34
	taps := 2*half + 1
	nOut := 131
	src := make([]float32, 2*nOut+taps)
	for i := range src {
		src[i] = float32(math.Sin(float64(i) * 0.13))
	}
	fHalf := make([]float32, half)
	for i := range fHalf {
		fHalf[i] = float32(0.01 * math.Cos(float64(i)*0.2))
	}
	fCenter := float32(0.5)
	dstFast := make([]float32, nOut)
	dstRef := make([]float32, nOut)
	resampleDecim2SymFast(src, fHalf, fCenter, dstFast, nOut, half)
	resampleDecim2SymScalar(src, fHalf, fCenter, dstRef, nOut, half)
	for i := range dstFast {
		if d := math.Abs(float64(dstFast[i] - dstRef[i])); d > 1e-5 {
			t.Fatalf("resampleDecim2SymFast[%d]: got=%v want=%v diff=%g", i, dstFast[i], dstRef[i], d)
		}
	}

	// 4. magScaleF32Fast vs scalar
	magFast := make([]float32, n/2+1)
	magRef := make([]float32, n/2+1)
	magScaleF32Fast(re32, im32, magFast, 0.25, n/2+1)
	magScaleF32Scalar(re32, im32, magRef, 0.25, n/2+1)
	for i := range magFast {
		if d := math.Abs(float64(magFast[i] - magRef[i])); d > 1e-5 {
			t.Fatalf("magScaleF32Fast[%d]: got=%v want=%v diff=%g", i, magFast[i], magRef[i], d)
		}
	}

	// 5. onsetFluxFast vs exact float64 math.Log1p(100*sqrt(r^2+i^2))
	nBins := 509
	prevFast := make([]float32, nBins)
	prev64 := make([]float64, nBins)
	onsetFluxFast(re32[2:2+nBins], im32[2:2+nBins], prevFast, nBins, true)
	for k := 0; k < nBins; k++ {
		rk, ik := float64(re32[2+k]), float64(im32[2+k])
		prev64[k] = math.Log1p(100.0 * math.Sqrt(rk*rk+ik*ik))
	}
	re2 := make([]float32, nBins)
	im2 := make([]float32, nBins)
	for k := 0; k < nBins; k++ {
		re2[k] = re32[2+k] * 1.35 + 0.05
		im2[k] = im32[2+k] * 0.8 - 0.03
	}
	fluxFast := onsetFluxFast(re2, im2, prevFast, nBins, false)
	var flux64 float64
	for k := 0; k < nBins; k++ {
		rk, ik := float64(re2[k]), float64(im2[k])
		lv := math.Log1p(100.0 * math.Sqrt(rk*rk+ik*ik))
		if d := lv - prev64[k]; d > 0 {
			flux64 += d
		}
	}
	if d := math.Abs(float64(fluxFast) - flux64); d > 5e-3 {
		t.Fatalf("onsetFluxFast=%v vs float64=%v (diff=%g)", fluxFast, flux64, d)
	}
}
