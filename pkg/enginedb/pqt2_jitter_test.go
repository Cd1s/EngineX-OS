package enginedb

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

type pqt2Marker struct {
	position float64
	beat     int64
	next     uint32
}

func testMarkers(t *testing.T, blob []byte) [][]pqt2Marker {
	t.Helper()
	raw, err := QUncompress(blob, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 17 {
		t.Fatalf("short beatData: %d", len(raw))
	}
	off := 17
	grids := make([][]pqt2Marker, 2)
	for g := range grids {
		if len(raw)-off < 8 {
			t.Fatal("short grid header")
		}
		n := int(binary.BigEndian.Uint64(raw[off:]))
		off += 8
		grids[g] = make([]pqt2Marker, n)
		for i := range grids[g] {
			if len(raw)-off < 24 {
				t.Fatal("short marker")
			}
			grids[g][i] = pqt2Marker{
				position: math.Float64frombits(binary.LittleEndian.Uint64(raw[off:])),
				beat:     int64(binary.LittleEndian.Uint64(raw[off+8:])),
				next:     uint32(binary.LittleEndian.Uint64(raw[off+16:])),
			}
			off += 24
		}
	}
	return grids
}

func latticeBeats(sampleRate float64, bpm float64, count int, q float64) ([]rekordbox.Beat, []float64) {
	beats := make([]rekordbox.Beat, count)
	positions := make([]float64, count)
	for i := range beats {
		positions[i] = math.Round((float64(i)*sampleRate*60/bpm)/q) * q
		us := uint64(math.Round(positions[i] * 1e6 / sampleRate))
		beats[i] = rekordbox.Beat{
			Number: uint16(i%4 + 1),
			BPM:    bpm,
			TimeMS: uint32(us / 1000),
			SubUS:  uint16(us % 1000),
		}
	}
	return beats, positions
}

func sourcePositions(beats []rekordbox.Beat, sampleRate float64) []float64 {
	out := make([]float64, len(beats))
	for i, b := range beats {
		out[i] = sourceBeatMS(b) * sampleRate / 1000
	}
	return out
}

func interpolatedMarkers(markers []pqt2Marker, count int) []float64 {
	out := make([]float64, count)
	for i := 0; i+1 < len(markers); i++ {
		from, to := markers[i], markers[i+1]
		for beat := from.beat; beat < to.beat; beat++ {
			out[int(beat-markers[0].beat)] = from.position + float64(beat-from.beat)*(to.position-from.position)/float64(to.beat-from.beat)
		}
	}
	last := markers[len(markers)-1]
	out[int(last.beat-markers[0].beat)] = last.position
	return out
}

func TestPQT2ConstantBPMCollapsesToTwoAnchors(t *testing.T) {
	for _, tc := range []struct {
		name string
		sr   int
		bpm  float64
		q    float64
	}{
		{"44100-137", 44100, 137, 4},
		{"96000-135", 96000, 135, 8},
		{"96000-132", 96000, 132, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			beats, want := latticeBeats(float64(tc.sr), tc.bpm, 512, tc.q)
			a := &rekordbox.Analysis{Beats: beats, BeatSubUS: make([]uint16, len(beats))}
			for i := range beats {
				a.BeatSubUS[i] = beats[i].SubUS
			}
			p, err := EncodePerformance(rekordbox.Track{SampleRate: tc.sr, Duration: 300}, a)
			if err != nil {
				t.Fatal(err)
			}
			grids := testMarkers(t, p.Beats)
			if len(grids[0]) != 2 || len(grids[1]) != 2 {
				t.Fatalf("constant grid markers = %d/%d, want 2/2", len(grids[0]), len(grids[1]))
			}
			got := interpolatedMarkers(grids[1], len(want))
			var maxErr float64
			for i := range want {
				maxErr = math.Max(maxErr, math.Abs(got[i]-want[i]))
			}
			if maxErr > tc.q/2+1 {
				t.Fatalf("max beat deviation %.3f samples, want <= %.3f", maxErr, tc.q/2)
			}
			for i := 0; i+1 < len(got); i++ {
				bpm := 60 * float64(tc.sr) / (got[i+1] - got[i])
				if math.Abs(bpm-tc.bpm) >= 0.005 {
					t.Fatalf("beat %d BPM %.6f, want %.6f", i, bpm, tc.bpm)
				}
			}
		})
	}
}

func TestPQT2DynamicAndHandEditStayWithinTolerance(t *testing.T) {
	const sr = 96000.0
	const q = 8.0
	beats := make([]rekordbox.Beat, 320)
	positions := make([]float64, len(beats))
	pos := 0.0
	for i := range beats {
		if i > 0 {
			bpm := 128.0
			if i >= 160 {
				bpm = 128.5
			}
			pos += 60 * sr / bpm
		}
		positions[i] = math.Round(pos/q) * q
		if i == 237 {
			positions[i] += sr / 1000
		}
		us := uint64(math.Round(positions[i] * 1e6 / sr))
		beats[i] = rekordbox.Beat{Number: uint16(i%4 + 1), BPM: 128, TimeMS: uint32(us / 1000), SubUS: uint16(us % 1000)}
	}
	a := &rekordbox.Analysis{Beats: beats, BeatSubUS: make([]uint16, len(beats))}
	for i := range beats {
		a.BeatSubUS[i] = beats[i].SubUS
	}
	p, err := EncodePerformance(rekordbox.Track{SampleRate: int(sr), Duration: 300}, a)
	if err != nil {
		t.Fatal(err)
	}
	markers := testMarkers(t, p.Beats)[1]
	if len(markers) <= 2 {
		t.Fatalf("dynamic grid markers = %d, want more than 2", len(markers))
	}
	got := interpolatedMarkers(markers, len(beats))
	want := sourcePositions(beats, sr)
	var maxErr float64
	for i := range want {
		maxErr = math.Max(maxErr, math.Abs(got[i]-want[i]))
	}
	if maxErr > 100e-6*sr+1 {
		t.Fatalf("max dynamic deviation %.3f samples, want <= %.3f", maxErr, 100e-6*sr)
	}
}

func TestPQT2RoundTripMicrosecondsAndPQTZPath(t *testing.T) {
	beats, _ := latticeBeats(44100, 137, 32, 4)
	for i := range beats {
		beats[i].SubUS = uint16((int(beats[i].SubUS) + i*17) % 1000)
	}
	pqtz := rekordbox.BuildPQTZ(beats)
	pqt2 := rekordbox.BuildPQT2(beats)
	raw := make([]byte, 12, 12+len(pqtz)+len(pqt2))
	copy(raw, "PMAI")
	binary.BigEndian.PutUint32(raw[4:], 12)
	raw = append(raw, pqtz...)
	raw = append(raw, pqt2...)
	binary.BigEndian.PutUint32(raw[8:], uint32(len(raw)))
	a, err := rekordbox.ParseAnalysis(raw)
	if err != nil {
		t.Fatal(err)
	}
	first := append([]rekordbox.Beat(nil), a.Beats...)
	updated, changed, err := rekordbox.RewriteANLZGrid(raw, a.Beats, true)
	if err != nil || !changed {
		t.Fatalf("rewrite changed=%t err=%v", changed, err)
	}
	a2, err := rekordbox.ParseAnalysis(updated)
	if err != nil {
		t.Fatal(err)
	}
	if len(a2.Beats) != len(first) {
		t.Fatalf("round-trip beat count %d, want %d", len(a2.Beats), len(first))
	}
	for i := range first {
		if a2.Beats[i].TimeMS != first[i].TimeMS || a2.Beats[i].SubUS != first[i].SubUS {
			t.Fatalf("beat %d changed from %d.%03d to %d.%03d", i, first[i].TimeMS, first[i].SubUS, a2.Beats[i].TimeMS, a2.Beats[i].SubUS)
		}
	}
	legacy, err := EncodePerformance(rekordbox.Track{SampleRate: 44100, Duration: 30}, &rekordbox.Analysis{Beats: beats})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(testMarkers(t, legacy.Beats)[1]); got != len(beats) {
		t.Fatalf("PQTZ-only markers = %d, want %d", got, len(beats))
	}
}
