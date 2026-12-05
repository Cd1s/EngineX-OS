package dvs

import (
	"errors"
	"math"
	"sync"
	"time"
)

type motion struct {
	position, pitch, phaseError float64
	signal, locked              bool
}
type xy [2]int16

// SnapshotV1 is published at 20 Hz. XY are raw ADC readings (before
// calibration), ordered oldest first. Fields with dB units are finite.
type SnapshotV1 struct {
	Version      int     `json:"version"`
	Rate         int     `json:"rate_hz"`
	Sequence     uint64  `json:"sequence"`
	Mode         string  `json:"mode"`
	PositionMS   float64 `json:"position_ms"` // absolute coordinates ONLY in absolute mode
	Pitch        float64 `json:"pitch_ratio"`
	LeftDB       float64 `json:"left_dbfs"`
	RightDB      float64 `json:"right_dbfs"`
	Balance      float64 `json:"balance_db_l_minus_r"`
	Peak         float64 `json:"peak_fs"`
	ClipFraction float64 `json:"clipped_frame_fraction"`
	Correlation  float64 `json:"lr_correlation"`
	PhaseError   float64 `json:"decoder_phase_error_rad_per_sample"`
	PhaseSNR     float64 `json:"phase_snr_proxy_db"`
	Rotation     int     `json:"raw_rotation"`
	Dropped      uint32  `json:"dropped_packets_mod32"`
	XY           [256]xy `json:"xy"`
	published    time.Time
}

type sums struct {
	xy                                     [256]xy
	count, points, acc, clipped, angles    int
	left, right, cross, lmean, rmean, peak float64
	prevL, prevR, angle, angle2            float64
	prevOK                                 bool
}

// Scope has exactly one non-RT DSP writer. HTTP readers may run concurrently.
// Three preallocated generations. Slow readers keep their slot; if both older
// slots are leased the publisher skips an update instead of blocking capture.
type Scope struct {
	rate        int
	s           sums
	invalid     int
	seq         uint64
	mu          sync.Mutex
	slots       [3]SnapshotV1
	refs        [3]int
	current     int
	httpReaders chan struct{}
}

func NewScope(rate int) (*Scope, error) {
	if !validRate(rate) {
		return nil, errors.New("scope requires stereo 44100 or 48000 Hz")
	}
	return &Scope{rate: rate, current: -1, httpReaders: make(chan struct{}, 4)}, nil
}
func (s *Scope) remaining() int { return s.rate/20 - s.s.count }
func (s *Scope) gap()           { s.s = sums{}; s.invalid = 2; s.mu.Lock(); s.current = -1; s.mu.Unlock() }
func dbPower(x float64) float64 { return 10 * math.Log10(max(x, 1e-12)) }
func (s *Scope) ingest(p []int16, m motion, drops uint32) {
	a := &s.s
	window := s.rate / 20
	for i := 0; i < len(p); i += 2 {
		l, r := float64(p[i])/32768, float64(p[i+1])/32768
		power := l*l + r*r
		peak := max(math.Abs(l), math.Abs(r))
		a.peak = max(a.peak, peak)
		if peak >= 32760.0/32768 {
			a.clipped++
		}
		a.left += l * l
		a.right += r * r
		a.cross += l * r
		a.lmean += l
		a.rmean += r
		ok := power > 0.001
		if ok && a.prevOK {
			angle := math.Atan2(l*a.prevR-r*a.prevL, l*a.prevL+r*a.prevR)
			a.angle += angle
			a.angle2 += angle * angle
			a.angles++
		}
		a.prevOK = ok
		a.prevL = l
		a.prevR = r
		a.acc += 256
		if a.acc >= window {
			a.acc -= window
			a.xy[a.points] = xy{p[i], p[i+1]}
			a.points++
		}
		a.count++
	}
	if a.count < window {
		return
	}
	n := float64(window)
	v := SnapshotV1{Version: 1, Rate: s.rate, PositionMS: m.position, Pitch: m.pitch, PhaseError: m.phaseError, Dropped: drops, XY: a.xy, Peak: a.peak, ClipFraction: float64(a.clipped) / n}
	v.LeftDB = dbPower(a.left / n)
	v.RightDB = dbPower(a.right / n)
	v.Balance = v.LeftDB - v.RightDB
	cov := a.cross - a.lmean*a.rmean/n
	denom := math.Sqrt(max(0, a.left-a.lmean*a.lmean/n) * max(0, a.right-a.rmean*a.rmean/n))
	if denom > 1e-8 {
		v.Correlation = max(-1, min(1, cov/denom))
	}
	v.PhaseSNR = -120
	if a.angles > window/2 {
		mean := a.angle / float64(a.angles)
		variance := max(a.angle2/float64(a.angles)-mean*mean, 1e-12)
		v.PhaseSNR = min(80, dbPower(mean*mean/variance))
		if math.Abs(mean) > 0.001 && v.PhaseSNR > 6 {
			if mean < 0 {
				v.Rotation = -1
			} else {
				v.Rotation = 1
			}
		}
	}
	usable := m.signal && v.PhaseSNR > 6 && v.ClipFraction < 0.01 && math.Abs(v.Balance) < 12
	// Fail closed on the first bad window. Two bad windows disarm motion;
	// the core itself requires independent adjacent LFSR windows to relock.
	switch {
	case !usable:
		s.invalid = min(2, s.invalid+1)
		v.Mode = "lead-in"
		v.Pitch = 0
		v.PositionMS = 0
		if s.invalid >= 2 {
			v.Mode = "no-signal"
		}
	case m.locked:
		v.Mode = "absolute"
		s.invalid = 0
	default:
		v.Mode = "relative"
		s.invalid = 0
	}
	s.seq++
	v.Sequence = s.seq
	v.published = time.Now()
	*a = sums{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.slots {
		if i != s.current && s.refs[i] == 0 {
			s.slots[i] = v
			s.current = i
			return
		}
	}
}
func (s *Scope) borrow() (int, *SnapshotV1) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current < 0 {
		return -1, nil
	}
	i := s.current
	s.refs[i]++
	return i, &s.slots[i]
}
func (s *Scope) release(i int) { s.mu.Lock(); s.refs[i]--; s.mu.Unlock() }
