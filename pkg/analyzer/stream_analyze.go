package analyzer

import (
	"errors"
	"io"
	"math"
)

// StreamAnalyzeOptions configures single-pass O(1)-RAM streaming analysis.
type StreamAnalyzeOptions struct {
	Ticker Ticker
	// OnChunk, if non-nil, receives every decoded mono float32 chunk at the stream's
	// native sample rate in the same pass as waveform and key extraction.
	OnChunk func(chunk []float32) error
	// SkipKey disables streaming key detection (leaves Result.Key zero).
	SkipKey bool
}

const (
	// Cap streaming waveform raw bins to keep multi-hour DJ sets under ~12 MB RAM
	// (~80 minutes at full 105 pts/s; longer sets seamlessly downsample entries while
	// keeping exact 1024-bin Overview and exact TotalSamples).
	maxStreamWaveformEntries = 128 * 1024
	// Cap harmonic chroma accumulation at 10 minutes so multi-hour DJ sets do not waste
	// CPU running thousands of redundant key FFTs.
	maxStreamKeySeconds = 600
)

type waveRawAcc struct {
	peak [3]float32
	sq   [3]float32
}

// biquadFast is a value-typed RBJ biquad (Direct Form II Transposed, float64 state)
// with zero heap indirection for fast streaming 3-band crossover filtering.
type biquadFast struct {
	b0, b1, b2, a1, a2 float64
	z1, z2             float64
}

func makeLowpassFast(sr, fc, q float64) biquadFast {
	w := 2 * math.Pi * fc / sr
	alpha := math.Sin(w) / (2 * q)
	cos := math.Cos(w)
	a0 := 1 + alpha
	return biquadFast{
		b0: (1 - cos) / 2 / a0, b1: (1 - cos) / a0, b2: (1 - cos) / 2 / a0,
		a1: -2 * cos / a0, a2: (1 - alpha) / a0,
	}
}

func makeHighpassFast(sr, fc, q float64) biquadFast {
	w := 2 * math.Pi * fc / sr
	alpha := math.Sin(w) / (2 * q)
	cos := math.Cos(w)
	a0 := 1 + alpha
	return biquadFast{
		b0: (1 + cos) / 2 / a0, b1: -(1 + cos) / a0, b2: (1 + cos) / 2 / a0,
		a1: -2 * cos / a0, a2: (1 - alpha) / a0,
	}
}

type streamKeyState struct {
	factor   int
	lowSR    int
	f1, f2   biquadFast
	inIdx    int64
	maxIn    int64
	st       *stft
	binPC    []int
	ring     []float32
	chroma   [12]float64
	hasFrame bool
}

func newStreamKeyState(sr int) *streamKeyState {
	factor := int(math.Round(float64(sr) / float64(analysisRate)))
	if factor < 1 {
		factor = 1
	}
	lowSR := sr / factor
	if lowSR < 1 {
		lowSR = sr
	}
	cut := 0.45 * float64(lowSR)
	st := newSTFT(keyFFT, keyHop)
	binPC := make([]int, len(st.mag))
	for b := range binPC {
		f := float64(b) * float64(lowSR) / keyFFT
		if f < keyMinFreq || f > keyMaxFreq {
			binPC[b] = -1
			continue
		}
		midi := int(math.Round(69 + 12*math.Log2(f/440)))
		binPC[b] = ((midi % 12) + 12) % 12
	}
	return &streamKeyState{
		factor: factor,
		lowSR:  lowSR,
		f1:     makeLowpassFast(float64(sr), cut, butterworthQ),
		f2:     makeLowpassFast(float64(sr), cut, butterworthQ),
		maxIn:  int64(sr) * maxStreamKeySeconds,
		st:     st,
		binPC:  binPC,
		ring:   make([]float32, 0, keyFFT+keyHop),
	}
}

func (k *streamKeyState) process(chunk []float32) {
	if k.inIdx >= k.maxIn {
		return
	}
	rem := k.maxIn - k.inIdx
	if int64(len(chunk)) > rem {
		chunk = chunk[:rem]
	}
	if k.factor == 1 {
		k.ring = append(k.ring, chunk...)
		k.inIdx += int64(len(chunk))
	} else {
		f1, f2 := k.f1, k.f2
		fac := int64(k.factor)
		idx := k.inIdx
		for _, v := range chunk {
			x := float64(v)
			y1 := f1.b0*x + f1.z1
			f1.z1 = f1.b1*x - f1.a1*y1 + f1.z2
			f1.z2 = f1.b2*x - f1.a2*y1
			y2 := f2.b0*y1 + f2.z1
			f2.z1 = f2.b1*y1 - f2.a1*y2 + f2.z2
			f2.z2 = f2.b2*y1 - f2.a2*y2
			if idx%fac == 0 {
				k.ring = append(k.ring, float32(y2))
			}
			idx++
		}
		k.f1, k.f2 = f1, f2
		k.inIdx = idx
	}
	for len(k.ring) >= keyFFT {
		k.accumFrame(k.ring[:keyFFT])
		n := copy(k.ring, k.ring[keyHop:])
		k.ring = k.ring[:n]
	}
}

func (k *streamKeyState) accumFrame(buf []float32) {
	mag := k.st.frame(buf, 0)
	var frame [12]float64
	total := 0.0
	for b, pc := range k.binPC {
		if pc >= 0 {
			e := mag[b] * mag[b]
			frame[pc] += e
			total += e
		}
	}
	if total > 0 {
		for pc := range frame {
			k.chroma[pc] += math.Sqrt(frame[pc] / total)
		}
		k.hasFrame = true
	}
}

func (k *streamKeyState) finish() (Key, float64) {
	if len(k.ring) > 0 {
		k.accumFrame(k.ring)
		k.ring = nil
	}
	if !k.hasFrame {
		return Key{}, 0
	}
	best, second := -2.0, -2.0
	var bestKey Key
	for root := 0; root < 12; root++ {
		for _, minor := range []bool{false, true} {
			prof := majorProfile
			if minor {
				prof = minorProfile
			}
			var rotated [12]float64
			for i := 0; i < 12; i++ {
				rotated[(i+root)%12] = prof[i]
			}
			c := pearson(k.chroma[:], rotated[:])
			if c > best {
				second = best
				best, bestKey = c, keyFromRoot(root, minor)
			} else if c > second {
				second = c
			}
		}
	}
	return bestKey, best - second
}

// AnalyzeStream computes RGB Waveform, 1024-bin Overview, Loudness, BandPeaks, and Key
// in a single O(1)-PCM-memory streaming pass while forwarding every decoded chunk to
// opts.OnChunk (so BeatGridX neural inference runs in the exact same pass without
// materializing full-track PCM or duplicating decode work).
func AnalyzeStream(s MonoStream, opts StreamAnalyzeOptions) (*Result, StreamMeta, error) {
	meta := s.Meta()
	if meta.SampleRate < 8000 || meta.SampleRate > 384000 {
		return nil, meta, errors.New("analyzer: invalid sample rate (8000..384000)")
	}
	sr := float64(meta.SampleRate)
	spe := sr / WaveformEntriesPerSecond
	initCap := 4096
	if meta.TotalFramesHint > 0 {
		est := int(math.Ceil(float64(meta.TotalFramesHint) / spe))
		if est > maxStreamWaveformEntries {
			est = maxStreamWaveformEntries
		}
		if est > initCap {
			initCap = est + 16
		}
	}
	raw := make([]waveRawAcc, 0, initCap)

	lp1 := makeLowpassFast(sr, 200, butterworthQ)
	lp2 := makeLowpassFast(sr, 200, butterworthQ)
	mh1 := makeHighpassFast(sr, 200, butterworthQ)
	mh2 := makeHighpassFast(sr, 200, butterworthQ)
	ml1 := makeLowpassFast(sr, 2500, butterworthQ)
	ml2 := makeLowpassFast(sr, 2500, butterworthQ)
	hp1 := makeHighpassFast(sr, 2500, butterworthQ)
	hp2 := makeHighpassFast(sr, 2500, butterworthQ)

	var keySt *streamKeyState
	if !opts.SkipKey {
		keySt = newStreamKeyState(meta.SampleRate)
	}

	const chunkSize = 16384
	buf := make([]float32, chunkSize)
	var (
		totalSamples int64
		totalSq      float64
		curEntry     int
		nextBoundary = spe
		curPeak0     float32
		curPeak1     float32
		curPeak2     float32
		curSq0       float32
		curSq1       float32
		curSq2       float32
		hadInBin     bool
	)

	flushBin := func() {
		if !hadInBin {
			return
		}
		if curEntry < maxStreamWaveformEntries {
			raw = append(raw, waveRawAcc{
				peak: [3]float32{curPeak0, curPeak1, curPeak2},
				sq:   [3]float32{curSq0, curSq1, curSq2},
			})
		} else {
			// Coarsen 2:1 if track exceeds ~80 minutes so RAM remains bounded.
			half := len(raw) / 2
			for i := 0; i < half; i++ {
				a, b := raw[2*i], raw[2*i+1]
				for c := 0; c < 3; c++ {
					if b.peak[c] > a.peak[c] {
						a.peak[c] = b.peak[c]
					}
					a.sq[c] += b.sq[c]
				}
				raw[i] = a
			}
			raw = raw[:half]
			spe *= 2
			curEntry = half
			nextBoundary = float64(curEntry+1) * spe
			raw = append(raw, waveRawAcc{
				peak: [3]float32{curPeak0, curPeak1, curPeak2},
				sq:   [3]float32{curSq0, curSq1, curSq2},
			})
		}
		curEntry++
		curPeak0, curPeak1, curPeak2 = 0, 0, 0
		curSq0, curSq1, curSq2 = 0, 0, 0
		hadInBin = false
	}

	for {
		if opts.Ticker != nil {
			if err := opts.Ticker.Tick(); err != nil {
				return nil, meta, err
			}
		}
		n, rerr := s.ReadMono(buf)
		if n > 0 {
			chunk := buf[:n]
			for i := 0; i < n; i++ {
				x := float64(chunk[i])
				totalSq += x * x

				// Low < 200 Hz (4th order Butterworth)
				l1 := lp1.b0*x + lp1.z1
				lp1.z1 = lp1.b1*x - lp1.a1*l1 + lp1.z2
				lp1.z2 = lp1.b2*x - lp1.a2*l1
				l2 := lp2.b0*l1 + lp2.z1
				lp2.z1 = lp2.b1*l1 - lp2.a1*l2 + lp2.z2
				lp2.z2 = lp2.b2*l1 - lp2.a2*l2

				// Mid 200 Hz .. 2.5 kHz
				m1 := mh1.b0*x + mh1.z1
				mh1.z1 = mh1.b1*x - mh1.a1*m1 + mh1.z2
				mh1.z2 = mh1.b2*x - mh1.a2*m1
				m2 := mh2.b0*m1 + mh2.z1
				mh2.z1 = mh2.b1*m1 - mh2.a1*m2 + mh2.z2
				mh2.z2 = mh2.b2*m1 - mh2.a2*m2
				m3 := ml1.b0*m2 + ml1.z1
				ml1.z1 = ml1.b1*m2 - ml1.a1*m3 + ml1.z2
				ml1.z2 = ml1.b2*m2 - ml1.a2*m3
				m4 := ml2.b0*m3 + ml2.z1
				ml2.z1 = ml2.b1*m3 - ml2.a1*m4 + ml2.z2
				ml2.z2 = ml2.b2*m3 - ml2.a2*m4

				// High > 2.5 kHz
				h1 := hp1.b0*x + hp1.z1
				hp1.z1 = hp1.b1*x - hp1.a1*h1 + hp1.z2
				hp1.z2 = hp1.b2*x - hp1.a2*h1
				h2 := hp2.b0*h1 + hp2.z1
				hp2.z1 = hp2.b1*h1 - hp2.a1*h2 + hp2.z2
				hp2.z2 = hp2.b2*h1 - hp2.a2*h2

				fl, fm, fh := float32(l2), float32(m4), float32(h2)
				al, am, ah := fl, fm, fh
				if al < 0 {
					al = -al
				}
				if am < 0 {
					am = -am
				}
				if ah < 0 {
					ah = -ah
				}
				if al > curPeak0 {
					curPeak0 = al
				}
				if am > curPeak1 {
					curPeak1 = am
				}
				if ah > curPeak2 {
					curPeak2 = ah
				}
				curSq0 += fl * fl
				curSq1 += fm * fm
				curSq2 += fh * fh
				hadInBin = true

				totalSamples++
				if float64(totalSamples) >= nextBoundary {
					flushBin()
					nextBoundary = float64(curEntry+1) * spe
				}
			}
			if keySt != nil {
				keySt.process(chunk)
			}
			if opts.OnChunk != nil {
				if err := opts.OnChunk(chunk); err != nil {
					return nil, meta, err
				}
			}
		}
		if errors.Is(rerr, io.EOF) {
			break
		}
		if rerr != nil {
			return nil, meta, rerr
		}
	}
	flushBin()

	dur := float64(totalSamples) / sr
	if totalSamples == 0 || dur < 4 {
		return nil, meta, ErrTooShort
	}

	res := &Result{
		SampleRate:              meta.SampleRate,
		TotalSamples:            totalSamples,
		Duration:                dur,
		Loudness:                math.Min(1, math.Sqrt(totalSq/float64(totalSamples))*math.Sqrt2),
		WaveformSamplesPerEntry: spe,
		OverviewSamplesPerEntry: float64(totalSamples) / OverviewEntries,
	}

	entries := len(raw)
	var maxPeak, maxRMS [3]float64
	invSpe := 1.0 / spe
	for i := range raw {
		for b := 0; b < 3; b++ {
			rv := math.Sqrt(float64(raw[i].sq[b]) * invSpe)
			raw[i].sq[b] = float32(rv)
			if pk := float64(raw[i].peak[b]); pk > maxPeak[b] {
				maxPeak[b] = pk
			}
			if rv > maxRMS[b] {
				maxRMS[b] = rv
			}
		}
	}
	for b := 0; b < 3; b++ {
		if math.IsNaN(maxPeak[b]) || math.IsInf(maxPeak[b], 0) || maxPeak[b] <= 0 {
			res.BandPeaks[b] = 0
		} else {
			res.BandPeaks[b] = math.Min(1, maxPeak[b])
		}
	}
	commonPeak := max(maxPeak[0], maxPeak[1], maxPeak[2])
	commonRMS := max(maxRMS[0], maxRMS[1], maxRMS[2])
	scale := func(v float32, m float64) uint8 {
		if m <= 0 {
			return 0
		}
		return uint8(math.Round(math.Min(1, float64(v)/m) * 255))
	}
	res.Waveform = make([]WavePoint, entries)
	for i := range raw {
		p := &res.Waveform[i]
		p.LowValue, p.LowOpacity = scale(raw[i].peak[0], commonPeak), scale(raw[i].sq[0], commonRMS)
		p.MidValue, p.MidOpacity = scale(raw[i].peak[1], commonPeak), scale(raw[i].sq[1], commonRMS)
		p.HighValue, p.HighOpacity = scale(raw[i].peak[2], commonPeak), scale(raw[i].sq[2], commonRMS)
	}
	raw = nil
	res.Overview = make([]WavePoint, OverviewEntries)
	for i := range res.Overview {
		o := &res.Overview[i]
		start := max(0, min(len(res.Waveform)-1, int(float64(i)*res.OverviewSamplesPerEntry/spe)))
		end := min(len(res.Waveform), max(start+1, int(math.Ceil(float64(i+1)*res.OverviewSamplesPerEntry/spe))))
		for _, p := range res.Waveform[start:end] {
			o.LowValue, o.LowOpacity = max(o.LowValue, p.LowValue), max(o.LowOpacity, p.LowOpacity)
			o.MidValue, o.MidOpacity = max(o.MidValue, p.MidValue), max(o.MidOpacity, p.MidOpacity)
			o.HighValue, o.HighOpacity = max(o.HighValue, p.HighValue), max(o.HighOpacity, p.HighOpacity)
		}
	}

	if keySt != nil {
		res.Key, res.KeyConfidence = keySt.finish()
	}
	return res, meta, nil
}
