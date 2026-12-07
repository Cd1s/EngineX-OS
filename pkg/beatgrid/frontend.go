package beatgrid

import (
	"errors"
	"math"
	"math/cmplx"
)

// Frontend constants: identical to Beat This! LogMelSpect (22.05 kHz, n_fft 1024, hop 441 = 50 fps,
// periodic Hann, centred reflect padding, magnitude / sqrt(n_fft), 128 Slaney mel bands 30–11000 Hz
// without filter normalisation, log1p(1000·x)).
const (
	FrontendRate = 22050
	FPS          = 50.0
	nFFT         = 1024
	hop          = 441
	fMin         = 30.0
	fMax         = 11000.0
)

// resample converts mono audio to FrontendRate with a windowed-sinc polyphase filter
// (Kaiser, beta 8, 24 zero crossings at the lower Nyquist). Exact 2:1 is a common fast path.
func resample(x []float32, sr int, tick func() error) ([]float32, error) {
	if sr == FrontendRate {
		out := make([]float32, len(x))
		copy(out, x)
		return out, nil
	}
	if sr < 8000 || sr > 384000 {
		return nil, errors.New("beatgrid: unsupported sample rate")
	}
	g := gcd(sr, FrontendRate)
	up, down := FrontendRate/g, sr/g // out = in * up / down
	ratio := float64(FrontendRate) / float64(sr)
	cutoff := 0.945 * math.Min(1, ratio) // closest Kaiser match to soxr HQ's top band (TestLogMelParity) // relative to input Nyquist
	const zc = 24
	half := int(math.Ceil(zc / cutoff))
	taps := 2*half + 1
	// precompute one filter per output phase (phase = (j*down) % up)
	beta := 8.0
	i0b := besselI0(beta)
	filt := make([][]float32, up)
	for p := 0; p < up; p++ {
		frac := float64(p) / float64(up) // output time = input index n0 + frac
		f := make([]float32, taps)
		var sum float64
		for k := 0; k < taps; k++ {
			tt := float64(k-half) - frac
			arg := tt * cutoff
			var s float64
			if math.Abs(arg) < 1e-12 {
				s = 1
			} else {
				s = math.Sin(math.Pi*arg) / (math.Pi * arg)
			}
			r := tt / float64(half+1)
			w := 0.0
			if r*r < 1 {
				w = besselI0(beta*math.Sqrt(1-r*r)) / i0b
			}
			v := s * w * cutoff
			f[k] = float32(v)
			sum += v
		}
		for k := range f {
			f[k] = float32(float64(f[k]) / sum)
		}
		filt[p] = f
	}
	nOut := int(int64(len(x)) * int64(up) / int64(down))
	out := make([]float32, nOut)
	for j := 0; j < nOut; j++ {
		pos := int64(j) * int64(down)
		n0 := int(pos / int64(up))
		p := int(pos % int64(up))
		f := filt[p]
		var s float32
		lo := n0 - half
		if lo >= 0 && lo+taps <= len(x) {
			seg := x[lo : lo+taps]
			for k, v := range seg {
				s += f[k] * v
			}
		} else {
			for k := 0; k < taps; k++ {
				if i := lo + k; i >= 0 && i < len(x) {
					s += f[k] * x[i]
				}
			}
		}
		out[j] = s
		if j&0xffff == 0 {
			if err := tick(); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func besselI0(x float64) float64 {
	s, t := 1.0, 1.0
	for k := 1; k < 50; k++ {
		t *= (x / (2 * float64(k))) * (x / (2 * float64(k)))
		s += t
		if t < 1e-12*s {
			break
		}
	}
	return s
}

func hzToMelSlaney(f float64) float64 {
	const fsp = 200.0 / 3
	const minLogHz = 1000.0
	minLogMel := minLogHz / fsp
	logstep := math.Log(6.4) / 27
	if f >= minLogHz {
		return minLogMel + math.Log(f/minLogHz)/logstep
	}
	return f / fsp
}

func melToHzSlaney(m float64) float64 {
	const fsp = 200.0 / 3
	const minLogHz = 1000.0
	minLogMel := minLogHz / fsp
	logstep := math.Log(6.4) / 27
	if m >= minLogMel {
		return minLogHz * math.Exp(logstep*(m-minLogMel))
	}
	return fsp * m
}

// melBank returns sparse triangular filters (start bin + weights) over nFFT/2+1 bins.
type melFilter struct {
	start int
	w     []float32
}

func melBank() []melFilter {
	nf := nFFT/2 + 1
	mlo, mhi := hzToMelSlaney(fMin), hzToMelSlaney(fMax)
	fpts := make([]float64, melBins+2)
	for i := range fpts {
		fpts[i] = melToHzSlaney(mlo + (mhi-mlo)*float64(i)/float64(melBins+1))
	}
	bank := make([]melFilter, melBins)
	for m := 0; m < melBins; m++ {
		var ws []float32
		start := -1
		for b := 0; b < nf; b++ {
			f := float64(b) * (FrontendRate / 2) / float64(nf-1)
			down := (f - fpts[m]) / (fpts[m+1] - fpts[m])
			up := (fpts[m+2] - f) / (fpts[m+2] - fpts[m+1])
			v := math.Max(0, math.Min(down, up))
			if v > 0 {
				if start < 0 {
					start = b
				}
				for len(ws) < b-start {
					ws = append(ws, 0)
				}
				ws = append(ws, float32(v))
			}
		}
		if start < 0 {
			start = 0
		}
		bank[m] = melFilter{start: start, w: ws}
	}
	return bank
}

// LogMel computes the T x 128 log-mel spectrogram of mono audio at sample rate sr.
func LogMel(x []float32, sr int, tick func() error) ([]float32, int, error) {
	if tick == nil {
		tick = func() error { return nil }
	}
	y, err := resample(x, sr, tick)
	if err != nil {
		return nil, 0, err
	}
	n := len(y)
	if n < nFFT {
		return nil, 0, errors.New("beatgrid: audio too short")
	}
	T := 1 + n/hop // torch.stft with center=True
	win := make([]float64, nFFT)
	for i := range win {
		win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/nFFT) // periodic Hann
	}
	bank := melBank()
	tw := newTwiddles(nFFT / 2)
	buf := make([]complex128, nFFT/2)
	mag := make([]float64, nFFT/2+1)
	out := make([]float32, T*melBins)
	pad := nFFT / 2
	at := func(i int) float64 { // reflect padding
		j := i - pad
		if j < 0 {
			j = -j
		}
		if j >= n {
			j = 2*(n-1) - j
		}
		if j < 0 || j >= n {
			return 0
		}
		return float64(y[j])
	}
	norm := 1 / math.Sqrt(nFFT)
	for t := 0; t < T; t++ {
		base := t * hop
		// real FFT of nFFT points via an nFFT/2 complex FFT
		for k := 0; k < nFFT/2; k++ {
			i0, i1 := base+2*k, base+2*k+1
			var a, b float64
			if i0 >= pad && i1 < n+pad && i0-pad < n {
				a, b = float64(y[i0-pad]), float64(y[i1-pad])
			} else {
				a, b = at(i0), at(i1)
			}
			buf[k] = complex(a*win[2*k], b*win[2*k+1])
		}
		tw.fft(buf)
		realSpectrum(buf, mag, tw)
		row := out[t*melBins : (t+1)*melBins]
		for m, f := range bank {
			var s float64
			for i, w := range f.w {
				s += float64(w) * mag[f.start+i]
			}
			row[m] = float32(math.Log1p(1000 * s * norm))
		}
		if t%256 == 0 {
			if err := tick(); err != nil {
				return nil, 0, err
			}
		}
	}
	return out, T, nil
}

// twiddles is an iterative radix-2 complex FFT of size n.
type twiddles struct {
	n   int
	w   []complex128
	rev []int
	big []complex128 // e^{-2πik/(2n)} for the real-FFT split
}

func newTwiddles(n int) *twiddles {
	t := &twiddles{n: n, w: make([]complex128, n/2), rev: make([]int, n), big: make([]complex128, n)}
	for i := range t.w {
		t.w[i] = cmplx.Exp(complex(0, -2*math.Pi*float64(i)/float64(n)))
	}
	bits := 0
	for 1<<bits < n {
		bits++
	}
	for i := range t.rev {
		r := 0
		for b := 0; b < bits; b++ {
			if i&(1<<b) != 0 {
				r |= 1 << (bits - 1 - b)
			}
		}
		t.rev[i] = r
	}
	for k := range t.big {
		t.big[k] = cmplx.Exp(complex(0, -math.Pi*float64(k)/float64(n)))
	}
	return t
}

func (t *twiddles) fft(x []complex128) {
	n := t.n
	for i, r := range t.rev {
		if i < r {
			x[i], x[r] = x[r], x[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size / 2
		step := n / size
		for s := 0; s < n; s += size {
			for k := 0; k < half; k++ {
				w := t.w[k*step]
				a, b := x[s+k], w*x[s+k+half]
				x[s+k], x[s+k+half] = a+b, a-b
			}
		}
	}
}

// realSpectrum turns the packed half-size FFT Z of a real signal into |X[k]|, k = 0..n.
func realSpectrum(z []complex128, mag []float64, t *twiddles) {
	n := t.n
	for k := 0; k <= n; k++ {
		zk := z[k%n]
		znk := cmplx.Conj(z[(n-k)%n])
		e := (zk + znk) / 2
		o := (zk - znk) / complex(0, 2)
		x := e + t.bigAt(k)*o
		mag[k] = cmplx.Abs(x)
	}
}

func (t *twiddles) bigAt(k int) complex128 {
	if k < t.n {
		return t.big[k]
	}
	return -1 // e^{-iπ}
}
