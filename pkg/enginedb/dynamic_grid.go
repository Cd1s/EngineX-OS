package enginedb

import (
	"math"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

const (
	dynGridCapMS   = 30.0
	dynGridSigmaMS = 10.0
	dynGridMaxLen  = 64
	dynGridMinLen  = 16
)

var dynGridOffsets = [...]float64{-20, -16, -12, -8, -4, 0, 4, 8, 12, 16, 20}

// isJitteredDynamicGrid reports whether beats is a variable-BPM rekordbox dynamic
// grid whose beat positions jitter back and forth enough to cause per-beat BPM
// display wobble, while leaving constant-BPM grids, single hand edits, and
// smooth monotonic ramps untouched.
func isJitteredDynamicGrid(beats []rekordbox.Beat) bool {
	n := len(beats)
	if n < dynGridMinLen {
		return false
	}
	minBPM, maxBPM := beats[0].BPM, beats[0].BPM
	for _, b := range beats[1:] {
		if b.BPM < minBPM {
			minBPM = b.BPM
		}
		if b.BPM > maxBPM {
			maxBPM = b.BPM
		}
	}
	if !(maxBPM-minBPM > 0.01) {
		return false
	}

	intervals := n - 1
	if intervals < 2 {
		return false
	}
	var prevBPM float64
	var prevDelta float64
	var havePrevDelta bool
	changes := 0
	reversals := 0
	for i := 0; i < intervals; i++ {
		dt := sourceBeatMS(beats[i+1]) - sourceBeatMS(beats[i])
		if !(dt > 0) || !finiteFloat(dt) {
			return false
		}
		bpm := 60000.0 / dt
		if i > 0 {
			d := bpm - prevBPM
			if math.Abs(d) > 0.05 {
				changes++
			}
			if math.Abs(d) > 0.1 {
				if havePrevDelta && d*prevDelta < 0 {
					reversals++
				}
				prevDelta = d
				havePrevDelta = true
			}
		}
		prevBPM = bpm
	}
	steps := float64(intervals - 1)
	return float64(changes)/steps >= 0.25 && float64(reversals)/steps >= 0.10
}

func huberCost(e float64) float64 {
	if e < dynGridSigmaMS {
		return (e * e) / (dynGridSigmaMS * dynGridSigmaMS)
	}
	return (2*dynGridSigmaMS*e - dynGridSigmaMS*dynGridSigmaMS) / (dynGridSigmaMS * dynGridSigmaMS)
}

// SmoothDynamicBeats fits a piecewise-linear tempo curve to a jittery variable-BPM
// rekordbox beatgrid (such as Dynamic analysis on live-drummer tracks). Each beat
// stays within 30 ms of its rekordbox timestamp and tempo changes prefer bar-1
// boundaries and stretches of at least 16 beats.
//
// Returns (nil, false) if beats does not need dynamic smoothing or no valid
// bounded fit exists.
func SmoothDynamicBeats(beats []rekordbox.Beat) ([]rekordbox.Beat, bool) {
	if !isJitteredDynamicGrid(beats) {
		return nil, false
	}
	n := len(beats)
	const m = len(dynGridOffsets)
	y := make([]float64, n)
	for i, b := range beats {
		y[i] = sourceBeatMS(b)
	}

	best := make([]float64, n*m)
	backLen := make([]uint8, n*m)
	backOff := make([]uint8, n*m)
	inf := math.Inf(1)
	for i := range best {
		best[i] = inf
	}
	for o := 0; o < m; o++ {
		d := dynGridOffsets[o] / dynGridSigmaMS
		best[o] = d * d
	}

	maxL := dynGridMaxLen
	if maxL > n-1 {
		maxL = n - 1
	}
	e0 := make([]float64, maxL+1)
	f := make([]float64, maxL+1)
	endHuber := [m]float64{}
	for o := 0; o < m; o++ {
		endHuber[o] = huberCost(math.Abs(dynGridOffsets[o]))
	}

	for a := 0; a < n-1; a++ {
		// Check if any offset at a is reachable.
		anyReachable := false
		for o1 := 0; o1 < m; o1++ {
			if !math.IsInf(best[a*m+o1], 1) {
				anyReachable = true
				break
			}
		}
		if !anyReachable {
			continue
		}

		lim := maxL
		if n-1-a < lim {
			lim = n - 1 - a
		}
		for L := 1; L <= lim; L++ {
			b := a + L
			slope := (y[b] - y[a]) / float64(L)
			mn, mx := 0.0, 0.0
			invL := 1.0 / float64(L)
			for k := 1; k < L; k++ {
				fk := float64(k) * invL
				f[k] = fk
				v := y[a] + float64(k)*slope - y[a+k]
				e0[k] = v
				if k == 1 || v < mn {
					mn = v
				}
				if k == 1 || v > mx {
					mx = v
				}
			}
			// No (o1, o2) in [-20, 20] can keep |e0[k] + (1-f)*o1 + f*o2| <= 30 if |e0| > 50.
			if L > 1 && (mn > dynGridCapMS+20 || mx < -(dynGridCapMS+20)) {
				continue
			}

			segPenalty := 6.0
			if L < 16 {
				segPenalty += 4.0 * (16.0/float64(L) - 1.0)
			}
			barPenalty := 0.0
			if b != n-1 && beats[b].Number != 1 {
				barPenalty = 4.0
			}

			for o1 := 0; o1 < m; o1++ {
				baseCost := best[a*m+o1]
				if math.IsInf(baseCost, 1) {
					continue
				}
				off1 := dynGridOffsets[o1]
				for o2 := 0; o2 < m; o2++ {
					off2 := dynGridOffsets[o2]
					loOff, hiOff := off1, off2
					if loOff > hiOff {
						loOff, hiOff = hiOff, loOff
					}
					if L > 1 && (mx+loOff > dynGridCapMS || mn+hiOff < -dynGridCapMS) {
						continue
					}

					cost := endHuber[o2]
					ok := true
					for k := 1; k < L; k++ {
						fk := f[k]
						e := math.Abs(e0[k] + (1.0-fk)*off1 + fk*off2)
						if e > dynGridCapMS {
							ok = false
							break
						}
						cost += huberCost(e)
					}
					if !ok {
						continue
					}
					total := baseCost + cost + segPenalty + barPenalty
					idx := b*m + o2
					if total < best[idx] {
						best[idx] = total
						backLen[idx] = uint8(L)
						backOff[idx] = uint8(o1)
					}
				}
			}
		}
	}

	bestEnd := inf
	bestO := -1
	for o := 0; o < m; o++ {
		if c := best[(n-1)*m+o]; c < bestEnd {
			bestEnd = c
			bestO = o
		}
	}
	if bestO < 0 || math.IsInf(bestEnd, 1) {
		return nil, false
	}

	type anchor struct {
		idx int
		pos float64
	}
	anchors := make([]anchor, 0, n/16+2)
	curB := n - 1
	curO := bestO
	for {
		pos := y[curB] + dynGridOffsets[curO]
		if pos < 0 {
			pos = 0
		}
		anchors = append(anchors, anchor{idx: curB, pos: pos})
		if curB == 0 {
			break
		}
		idx := curB*m + curO
		L := int(backLen[idx])
		if L == 0 {
			return nil, false
		}
		curO = int(backOff[idx])
		curB -= L
	}

	// Reverse anchors in place.
	for i, j := 0, len(anchors)-1; i < j; i, j = i+1, j-1 {
		anchors[i], anchors[j] = anchors[j], anchors[i]
	}

	out := make([]rekordbox.Beat, n)
	copy(out, beats)
	for s := 0; s+1 < len(anchors); s++ {
		a0, a1 := anchors[s], anchors[s+1]
		span := float64(a1.idx - a0.idx)
		dp := a1.pos - a0.pos
		if !(dp > 0) {
			return nil, false
		}
		bpm := math.Round((60000.0*span/dp)*100) / 100
		for i := a0.idx; i <= a1.idx; i++ {
			tMS := a0.pos + float64(i-a0.idx)*dp/span
			if tMS < 0 {
				tMS = 0
			}
			us := uint64(math.Round(tMS * 1000))
			if i > 0 {
				prevUS := uint64(out[i-1].TimeMS)*1000 + uint64(out[i-1].SubUS)
				if us <= prevUS {
					return nil, false
				}
			}
			out[i].TimeMS = uint32(us / 1000)
			out[i].SubUS = uint16(us % 1000)
			if i < a1.idx || s+1 == len(anchors)-1 {
				out[i].BPM = bpm
			}
		}
	}
	return out, true
}
