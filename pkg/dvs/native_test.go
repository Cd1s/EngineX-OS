//go:build cgo

package dvs

import (
	"math"
	"testing"
)

// Independent scalar golden bits, not generated via the decoder LUT.
func bits() []uint8 {
	b := make([]uint8, 300000)
	for i := 0; i < 20; i++ {
		b[i] = uint8((uint32(0x4d5a7) >> i) & 1)
	}
	for i := 20; i < len(b); i++ {
		b[i] = b[i-20] ^ b[i-3]
	}
	return b
}

type signal struct {
	cycle, speed                float64
	rate, total                 int
	b                           []uint8
	swap, inv, wow, noise, clip bool
	rng                         uint32
}

func (g *signal) window(n *Native, s *Scope) {
	left := g.rate / 20
	var pcm [512]int16
	for left > 0 {
		k := min(left, 256)
		for j := 0; j < k; j++ {
			a := 0.36 * (1 + float64(g.b[int(math.Floor(g.cycle+.5))]))
			angle := 2 * math.Pi * (g.cycle - math.Floor(g.cycle))
			l, r := a*math.Sin(angle), a*math.Cos(angle)
			if g.noise {
				rand := func() float64 { g.rng = 1664525*g.rng + 1013904223; return (float64(g.rng>>8)/8388608 - 1) * .7 }
				l, r = rand(), rand()
			}
			if g.inv {
				l = -l
			}
			if g.swap {
				l, r = r, l
			}
			if g.clip {
				l = max(-1, min(.99999, 4*l))
				r = max(-1, min(.99999, 4*r))
			}
			pcm[j*2], pcm[j*2+1] = int16(l*32767), int16(r*32767)
			v := g.speed
			if g.wow {
				elapsed := float64(g.total) / float64(g.rate)
				v += .025*math.Sin(2*math.Pi*3*elapsed) + .004*math.Sin(2*math.Pi*39*elapsed)
			}
			g.cycle += v * 1000 / float64(g.rate)
			g.total++
		}
		if !n.PushPCM(pcm[:k*2]) || !n.DrainOne(s) {
			panic("fixture ring overflow")
		}
		left -= k
	}
}
func copySnapshot(s *Scope) SnapshotV1 {
	i, v := s.borrow()
	if v == nil {
		panic("no frame")
	}
	defer s.release(i)
	return *v
}
func TestSyntheticTransport(t *testing.T) {
	b := bits()
	// Fixed synthetic recurrence, not a vendor reference. These reference bytes are
	// literal independent handoff fixtures (earliest bit = 1<<0).
	want := []byte{0xa7, 0xd5, 0xd4, 0xbc, 0x8, 0xe5, 0xec, 0x2f}
	for i, v := range want {
		var got byte
		for j := 0; j < 8; j++ {
			got |= b[i*8+j] << j
		}
		if got != v {
			t.Fatalf("golden byte %d = %02x want %02x", i, got, v)
		}
	}
	for _, tc := range []struct {
		rate           int
		speed          float64
		swap, inv, wow bool
	}{
		{44100, 1, false, false, false}, {48000, -1, false, false, false},
		{48000, 2, false, false, false}, {48000, -2, false, false, false}, {48000, 0.5, false, false, false}, {44100, -0.5, false, false, false},
		{48000, 1, true, false, false}, {48000, 1, false, true, false}, {48000, 1, true, true, false}, {48000, 1, false, false, true},
	} {
		n, e := NewSynthetic(tc.rate, tc.swap, tc.inv)
		if e != nil {
			t.Fatal(e)
		}
		s, _ := NewScope(tc.rate)
		g := signal{cycle: 10000.25, speed: tc.speed, rate: tc.rate, b: b, swap: tc.swap, inv: tc.inv, wow: tc.wow}
		for i := 0; i < 12; i++ {
			g.window(n, s)
		}
		v := copySnapshot(s)
		dir := 1
		if g.speed < 0 {
			dir = -dir
		}
		if g.swap != g.inv {
			dir = -dir
		}
		if v.Mode != "absolute" || math.Abs(v.PositionMS-g.cycle) > 2 || math.Abs(v.Pitch-g.speed) > .032 || v.Rotation != dir || math.Abs(v.Correlation) > .03 || math.Abs(v.Balance) > 0.7 || v.PhaseSNR < 10 {
			t.Fatalf("%+v: mode=%v pitch=%.4f posErr=%.3f phaseSNR=%.2f rotation=%d", tc, v.Mode, v.Pitch, v.PositionMS-g.cycle, v.PhaseSNR, v.Rotation)
		}
		t.Logf("%d Hz %+0.1fx swap=%t invert=%t wow=%t: pitch=%.5f pos.error=%.4fms raw.rotation=%d phaseSNR=%.2f", tc.rate, g.speed, g.swap, g.inv, g.wow, v.Pitch, v.PositionMS-g.cycle, v.Rotation, v.PhaseSNR)
		n.Close()
	}
}
func TestDustClipDropAndRecovery(t *testing.T) {
	n, e := NewSynthetic(48000, false, false)
	if e != nil {
		t.Fatal(e)
	}
	defer n.Close()
	s, _ := NewScope(48000)
	g := signal{cycle: 10000.25, speed: 1, rate: 48000, b: bits(), rng: 123}
	for i := 0; i < 5; i++ {
		g.window(n, s)
	}
	g.noise = true
	g.window(n, s)
	v := copySnapshot(s)
	if v.Mode != "lead-in" || v.PhaseSNR > 6 {
		t.Fatal(v.Mode, v.PhaseSNR)
	}
	g.window(n, s)
	if copySnapshot(s).Mode != "no-signal" {
		t.Fatal("noise accepted")
	}
	g.noise = false
	g.cycle = 225000.25
	g.window(n, s)
	g.window(n, s)
	v = copySnapshot(s)
	if v.Mode != "absolute" || math.Abs(v.PositionMS-g.cycle) > 2 {
		t.Fatal("no absolute relock at new position", v.Mode, v.PositionMS)
	}
	g.clip = true
	g.window(n, s)
	v = copySnapshot(s)
	if v.Mode == "absolute" || v.ClipFraction < 0.1 {
		t.Fatal("clipped signal authorized")
	}
	var p [512]int16
	for i := 0; i < 16; i++ {
		if !n.PushPCM(p[:]) {
			t.Fatal(i)
		}
	}
	if n.PushPCM(p[:]) {
		t.Fatal("full ring overwrote old packet")
	}
	for n.DrainOne(s) {
	}
	if !n.PushPCM(p[:]) || !n.DrainOne(s) {
		t.Fatal("did not recover")
	}
	if i, v := s.borrow(); v != nil {
		s.release(i)
		t.Fatal("trusted stale snapshot after gap")
	}
	g.clip = false
	g.speed = 0
	for i := 0; i < 8; i++ {
		g.window(n, s)
	}
	v = copySnapshot(s)
	if v.Mode == "absolute" || v.Pitch != 0 || v.Dropped != 1 {
		t.Fatal("stopped/overflow state", v.Mode, v.Pitch, v.Dropped)
	}
}

func TestHostCaptureSteadyAllocations(t *testing.T) {
	n, e := NewSynthetic(44100, false, false)
	if e != nil {
		t.Fatal(e)
	}
	defer n.Close()
	s, _ := NewScope(44100)
	var pcm [512]int16
	if n.CaptureRing() == nil {
		t.Fatal("missing native ring")
	}
	allocs := testing.AllocsPerRun(200, func() {
		if !n.PushPCM(pcm[:]) || !n.DrainOne(s) {
			panic("not progressing")
		}
	})
	if allocs != 0 {
		t.Fatalf("steady Go allocations per capture/drain: %.2f", allocs)
	}
}
