// Package enginedb writes the measured Engine OS 5.0.4 Database2 layout.
package enginedb

import (
	"bytes"
	"cmp"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

var big = binary.BigEndian
var little = binary.LittleEndian

func QCompress(raw []byte) ([]byte, error) {
	var out bytes.Buffer
	_ = binary.Write(&out, big, uint32(len(raw)))
	// Keep compressors across GC cycles: under -race, sync.Pool drops ~1 MiB
	// deflate tables on every GC and triggers repeated large allocations (#301).
	var w *zlib.Writer
	select {
	case w = <-zlibWriters:
		w.Reset(&out)
	default:
		w = zlib.NewWriter(&out)
	}
	defer func() {
		w.Reset(io.Discard)
		select {
		case zlibWriters <- w:
		default:
		}
	}()
	if _, e := w.Write(raw); e != nil {
		return nil, e
	}
	if e := w.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}

var zlibWriters = make(chan *zlib.Writer, 16)

// QUncompress is bounded and rejects both trailing compressed data and incorrect lengths.
func QUncompress(blob []byte, limit int) ([]byte, error) {
	if limit < 0 {
		return nil, fmt.Errorf("qCompress: negative size limit")
	}
	if len(blob) < 4 {
		return nil, fmt.Errorf("qCompress: missing length")
	}
	n := uint64(big.Uint32(blob))
	if n > uint64(limit) {
		return nil, fmt.Errorf("qCompress: size limit")
	}
	r := bytes.NewReader(blob[4:])
	z, e := zlib.NewReader(r)
	if e != nil {
		return nil, e
	}
	raw, e := io.ReadAll(io.LimitReader(z, int64(n)+1))
	ce := z.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if uint64(len(raw)) != n || r.Len() != 0 {
		return nil, fmt.Errorf("qCompress: length/trailing data mismatch")
	}
	return raw, nil
}

type Performance struct {
	TrackData, Overview, Beats, QuickCues, Loops []byte
	ActiveLoops                                  uint32
	Complete                                     bool
	// Digest is WrittenDigest of Beats, QuickCues and Loops when the builder has it already.
	Digest []byte
}

func put(b *bytes.Buffer, order binary.ByteOrder, v any) { _ = binary.Write(b, order, v) }
func label(b *bytes.Buffer, s string) { // Engine uses an 8-bit UTF-8 byte length
	if len(s) > 255 {
		s = s[:255]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	b.WriteByte(byte(len(s)))
	b.WriteString(s)
}

func sourceBeatMS(b rekordbox.Beat) float64 {
	return float64(b.TimeMS) + float64(b.SubUS)/1000
}

// PQTZ alone rounds/truncates times to whole milliseconds. Keep the legacy
// de-jittering for a genuinely straight grid but do not average out a hand
// edit (even if every BPM label is identical).
func beatPositionsWithOffset(beats []rekordbox.Beat, sampleRate, offsetSamples float64) []float64 {
	if len(beats) < 2 || !(beats[0].BPM > 0) || !finiteFloat(beats[0].BPM) {
		return exactBeatPositions(beats, sampleRate, offsetSamples)
	}
	first := float64(beats[0].TimeMS)
	step := 60000 / beats[0].BPM
	span := float64(len(beats) - 1)
	last := float64(beats[len(beats)-1].TimeMS)
	if math.Abs(first+step*span-last) > 1 {
		step = (last - first) / span
	}
	for i, b := range beats {
		if b.SubUS != 0 || b.BPM != beats[0].BPM ||
			math.Abs(first+float64(i)*step-float64(b.TimeMS)) > 1 {
			return exactBeatPositions(beats, sampleRate, offsetSamples)
		}
	}
	positions := make([]float64, len(beats))
	for i := range positions {
		positions[i] = (first+float64(i)*step)*sampleRate/1000 - offsetSamples
	}
	return positions
}

func exactBeatPositions(beats []rekordbox.Beat, sampleRate, offsetSamples float64) []float64 {
	positions := make([]float64, len(beats))
	for i, b := range beats {
		positions[i] = sourceBeatMS(b)*sampleRate/1000 - offsetSamples
	}
	return positions
}

type beatRun struct {
	a, z int
	b, c float64
}

// chebLine returns the minimax line c+(i-a)*b over y[a:z], together with its
// maximum absolute residual. The ternary search is bounded because this runs
// only during import, outside Engine's real-time path.
func chebLine(y []float64, a, z int) (b, c, dev float64) {
	if z == a {
		return 0, y[a], 0
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := a; i < z; i++ {
		d := y[i+1] - y[i]
		lo, hi = math.Min(lo, d), math.Max(hi, d)
	}
	span := func(slope float64) (mn, mx float64) {
		mn, mx = math.Inf(1), math.Inf(-1)
		for i := a; i <= z; i++ {
			v := y[i] - float64(i-a)*slope
			mn, mx = math.Min(mn, v), math.Max(mx, v)
		}
		return
	}
	for k := 0; k < 100 && hi-lo > 1e-12; k++ {
		m1, m2 := lo+(hi-lo)/3, hi-(hi-lo)/3
		n1, x1 := span(m1)
		n2, x2 := span(m2)
		if x1-n1 <= x2-n2 {
			hi = m2
		} else {
			lo = m1
		}
	}
	b = (lo + hi) / 2
	mn, mx := span(b)
	return b, (mn + mx) / 2, (mx - mn) / 2
}

// pqt2StraightRuns greedily partitions a fine-resolution grid into the
// longest Chebyshev straight runs accepted by tol samples.
func pqt2StraightRuns(y []float64, tol float64) []beatRun {
	if len(y) < 2 {
		return nil
	}
	runs := make([]beatRun, 0, len(y)/2)
	for a := 0; a < len(y)-1; {
		lo, hi := a+1, len(y)-1
		for lo <= hi {
			mid := lo + (hi-lo)/2
			_, _, dev := chebLine(y, a, mid)
			if dev <= tol {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		z := hi
		if z < a+1 {
			z = a + 1
		}
		b, c, _ := chebLine(y, a, z)
		runs = append(runs, beatRun{a: a, z: z, b: b, c: c})
		a = z
	}
	return runs
}

func pqt2FourFour(beats []rekordbox.Beat) bool {
	haveNumbers := false
	for _, b := range beats {
		if b.Number != 0 {
			haveNumbers = true
			break
		}
	}
	if !haveNumbers {
		return true
	}
	for i, b := range beats {
		if b.Number < 1 || b.Number > 4 || i > 0 && b.Number != beats[i-1].Number%4+1 {
			return false
		}
	}
	return true
}

// Engine 5.3.0 trackData (68 bytes): sample rate, sample count, key, then the
// low/mid/high waveform peaks (0..1) and the same three for stems. Engine reads
// the peaks as floats and ignores an all-zero triple; its analyser sets them and
// emits ITrackData::waveformPeakChanged. 5.0.4 rows end after the first triple.
// Engine-analysed tracks on a real drive had median peaks 0.68/0.40/0.18, and a
// peak of 0.0066/0.0035/0.0016 per unit of their own overview's band maximum.
var (
	defaultPeaks        = [3]float64{0.68, 0.40, 0.18}
	peakPerOverviewByte = [3]float64{0.0066, 0.0035, 0.0016}
)

// TrackDataPeaks returns raw trackData in Engine 5.3.0's 68-byte form. A 5.0.4
// row (44 bytes), or one whose peaks are zero (Engine ignores those), gets
// peaks from the band maxima of its raw overview (>q q d, 3-byte entries, 3-byte max).
func TrackDataPeaks(track, overview []byte) []byte {
	if len(track) < 20 {
		return track
	}
	out := make([]byte, 68)
	copy(out, track)
	if len(track) >= 44 && binary.BigEndian.Uint64(out[20:])|binary.BigEndian.Uint64(out[28:])|binary.BigEndian.Uint64(out[36:]) != 0 {
		return out
	}
	peaks := defaultPeaks
	if len(overview) >= 27 {
		var top [3]byte
		for i := 24; i+3 <= len(overview)-3; i += 3 {
			for c := range top {
				top[c] = max(top[c], overview[i+c])
			}
		}
		for c := range peaks {
			if top[c] > 0 {
				peaks[c] = min(1, float64(top[c])*peakPerOverviewByte[c])
			}
		}
	}
	for c, v := range peaks {
		binary.BigEndian.PutUint64(out[20+8*c:], math.Float64bits(v))
	}
	return out
}

// OverviewMaxima returns raw overviewWaveFormData with its 3-byte band-maxima
// trailer populated if the trailer was zero and the waveform has non-zero bins.
func OverviewMaxima(raw []byte) []byte {
	if len(raw) < 27 || len(raw)%3 != 0 {
		return raw
	}
	top := raw[len(raw)-3:]
	if top[0]|top[1]|top[2] != 0 {
		return raw
	}
	var maxima [3]byte
	for i, v := range raw[24 : len(raw)-3] {
		maxima[i%3] = max(maxima[i%3], v)
	}
	if maxima[0]|maxima[1]|maxima[2] == 0 {
		return raw
	}
	out := make([]byte, len(raw))
	copy(out, raw)
	copy(out[len(out)-3:], maxima[:])
	return out
}

func EncodePerformance(t rekordbox.Track, a *rekordbox.Analysis) (Performance, error) {
	return encodePerformance(t, a, false)
}

func encodeCuesOnly(t rekordbox.Track, cues []rekordbox.Cue) (Performance, error) {
	return encodePerformance(t, &rekordbox.Analysis{Cues: cues}, true)
}

func encodePerformance(t rekordbox.Track, a *rekordbox.Analysis, cuesOnly bool) (Performance, error) {
	if a == nil {
		a = &rekordbox.Analysis{}
	}
	if t.StartOffsetSamples < 0 {
		return Performance{}, fmt.Errorf("invalid negative start offset %d", t.StartOffsetSamples)
	}
	sr := t.SampleRate
	if sr == 0 {
		if t.StartOffsetSamples != 0 {
			return Performance{}, fmt.Errorf("missing sample rate for track %d with %d-sample start offset", t.ID, t.StartOffsetSamples)
		}
		log.Printf("rb-bridge: track %d (%s): missing sample rate, falling back to 44100 Hz", t.ID, t.Path)
		sr = 44100
	}
	if sr < 1 || t.Duration < 0 || math.IsNaN(t.Duration) || math.IsInf(t.Duration, 0) {
		return Performance{}, fmt.Errorf("invalid track duration/sample rate")
	}
	offset := float64(t.StartOffsetSamples)
	sampleCount := t.SampleCount
	if sampleCount == 0 {
		sampleCount = uint64(math.Round(t.Duration * float64(sr)))
	}
	if sampleCount == 0 {
		// Short exports may omit duration/sample count but still contain analysis.
		sampleCount = 1024
		if len(a.Beats) > 0 {
			if last := sourceBeatMS(a.Beats[len(a.Beats)-1])*float64(sr)/1000 - offset; last >= 0 {
				sampleCount = max(sampleCount, uint64(last)+1)
			}
		}
		for _, w := range a.Waveforms {
			if w.EntryBytes > 0 {
				sampleCount = max(sampleCount, uint64(len(w.Data))/uint64(w.EntryBytes))
			}
		}
	}
	samples := float64(sampleCount)
	p := Performance{}
	var e error
	if len(a.Beats) == 1 {
		p.Beats, e = encodeSingleBeatGrid(a.Beats[0], t.BPM, sr, samples, offset)
		if e != nil {
			return p, e
		}
	} else if len(a.Beats) > 1 {
		// Engine beatData natively supports negative pre-zero sample_position anchors
		// (see stock samples and ParseDisplayPerformance), keeping bar-1 BPM exact.
		var positions []float64
		if len(a.BeatSubUS) == len(a.Beats) {
			// ParseAnalysis/Merge attached the matching PQT2 residuals to Beats.
			// A residual of zero is just as authoritative as a nonzero one.
			positions = exactBeatPositions(a.Beats, float64(sr), offset)
		} else {
			positions = beatPositionsWithOffset(a.Beats, float64(sr), offset)
		}
		for i, b := range a.Beats {
			if b.SubUS > 999 || i > 0 && (sourceBeatMS(b) <= sourceBeatMS(a.Beats[i-1]) || positions[i] <= positions[i-1]) {
				return p, fmt.Errorf("invalid or non-increasing beatgrid")
			}
		}
		type marker struct {
			position float64
			beat     int64
			next     uint32
		}
		markers := make([]marker, 0, len(positions))
		if len(a.BeatSubUS) == len(a.Beats) && pqt2FourFour(a.Beats) {
			tolSamples := 100e-6 * float64(sr)
			runs := pqt2StraightRuns(positions, tolSamples)
			firstBeat := int64(a.Beats[0].Number) - 1
			for _, r := range runs {
				markers = append(markers, marker{
					position: r.c,
					beat:     int64(r.a) + firstBeat,
					next:     uint32(r.z - r.a),
				})
			}
			last := runs[len(runs)-1]
			markers = append(markers, marker{
				position: last.c + float64(last.z-last.a)*last.b,
				beat:     int64(last.z) + firstBeat,
				next:     0,
			})
		} else {
			markers = make([]marker, len(positions))
			for i, position := range positions {
				next := uint32(1)
				if i == len(positions)-1 {
					next = 0
				}
				markers[i] = marker{position: position, beat: int64(i) + int64(a.Beats[0].Number) - 1, next: next}
			}
		}
		var b bytes.Buffer
		put(&b, big, float64(sr))
		put(&b, big, samples)
		b.WriteByte(1)
		for grid := 0; grid < 2; grid++ {
			put(&b, big, uint64(len(markers)))
			for _, m := range markers {
				put(&b, little, m.position)
				put(&b, little, m.beat)
				put(&b, little, m.next)
				put(&b, little, uint32(0))
			}
		}
		b.WriteByte(0)
		p.Beats, e = QCompress(b.Bytes())
		if e != nil {
			return p, e
		}
	}
	var wave *rekordbox.Waveform
	var top [3]byte // the whole track's peak per band
	priority := map[string]int{"PWAV": 1, "PWV2": 1, "PWV3": 2, "PWV4": 3, "PWV5": 4, "PWV7": 5}
	for i := range a.Waveforms {
		w := &a.Waveforms[i]
		if len(w.Data) > 0 && (wave == nil || priority[w.Tag] > priority[wave.Tag]) {
			wave = w
		}
	}
	if wave != nil {
		if wave.EntryBytes == 0 || uint64(wave.EntryBytes) > uint64(len(wave.Data)) || uint64(len(wave.Data))%uint64(wave.EntryBytes) != 0 {
			return p, fmt.Errorf("invalid waveform entries")
		}
		var b bytes.Buffer
		const bins = 1024
		put(&b, big, uint64(bins))
		put(&b, big, uint64(bins))
		put(&b, big, samples/bins)
		n := uint64(len(wave.Data)) / uint64(wave.EntryBytes)
		// Preserve peaks when downsampling. PWV5 uses 5-bit height and 3-bit RGB.
		for i := 0; i < bins; i++ {
			lo, hi := uint64(i)*n/bins, uint64(i+1)*n/bins
			if hi <= lo {
				hi = lo + 1
			}
			var peak [3]byte
			for j := lo; j < hi && j < n; j++ {
				v := WaveRGB(*wave, int(j))
				for c := 0; c < 3; c++ {
					peak[c] = max(peak[c], v[c])
					top[c] = max(top[c], v[c])
				}
			}
			b.Write(peak[:])
		}
		// Engine scales each band by this band-maximum trailer; with zeros it draws
		// the bytes unscaled, a third of the height of a track it analysed itself.
		b.Write(top[:])
		p.Overview, e = QCompress(b.Bytes())
		if e != nil {
			return p, e
		}
	}
	if !cuesOnly {
		peaks := defaultPeaks
		if wave != nil && wave.Tag == "PWV7" { // PWV7 bytes share Engine's overview scale
			for c := range peaks {
				if top[c] > 0 {
					peaks[c] = min(1, float64(top[c])*peakPerOverviewByte[c])
				}
			}
		}
		var track bytes.Buffer
		put(&track, big, float64(sr))
		put(&track, big, sampleCount)
		key := uint32(0)
		if k, ok := EngineKey(t.Key).(int); ok {
			key = uint32(k)
		}
		put(&track, big, key)
		put(&track, big, peaks)
		put(&track, big, [3]float64{}) // stem peaks: Engine keeps its own while these are zero
		p.TrackData, e = QCompress(track.Bytes())
		if e != nil {
			return p, e
		}
	}
	var hot [8]*rekordbox.Cue
	var memory []rekordbox.Cue
	var memoryLoops []rekordbox.Cue
	for i := range a.Cues {
		c := &a.Cues[i]
		if c.HotCue > 8 {
			return p, fmt.Errorf("unsupported hot cue slot %d", c.HotCue)
		}
		if c.HotCue > 0 {
			hot[c.HotCue-1] = c
		} else {
			memory = append(memory, *c)
			if c.Loop {
				memoryLoops = append(memoryLoops, *c)
			}
		}
	}
	// Rekordbox stores memory cues in creation order; the earliest is the main cue.
	byTime := func(a, b rekordbox.Cue) int { return cmp.Compare(a.TimeMS, b.TimeMS) }
	slices.SortStableFunc(memory, byTime)
	slices.SortStableFunc(memoryLoops, byTime)
	var q bytes.Buffer
	put(&q, big, uint64(8))
	writeCue := func(c *rekordbox.Cue) {
		if c == nil {
			label(&q, "")
			put(&q, big, float64(-1))
			q.Write([]byte{0, 0, 0, 0})
			return
		}
		label(&q, c.Name)
		put(&q, big, max(0, float64(c.TimeMS)*float64(sr)/1000-offset))
		color := cueColor(*c)
		q.Write(color[:])
	}
	for _, c := range hot {
		writeCue(c)
	}
	main := float64(-1)
	var mainAdjusted byte
	if len(memory) > 0 {
		main = max(0, float64(memory[0].TimeMS)*float64(sr)/1000-offset)
		mainAdjusted = 1
	}
	put(&q, big, main)
	q.WriteByte(mainAdjusted)
	put(&q, big, main)
	p.QuickCues, e = QCompress(q.Bytes())
	if e != nil {
		return p, e
	}
	var loops bytes.Buffer
	loops.WriteByte(8)
	loops.Write(make([]byte, 7))
	writeLoop := func(c *rekordbox.Cue) {
		if c == nil || !c.Loop {
			label(&loops, "")
			put(&loops, little, float64(-1))
			put(&loops, little, float64(-1))
			loops.Write(make([]byte, 6))
			return
		}
		label(&loops, c.Name)
		start := max(0, float64(c.TimeMS)*float64(sr)/1000-offset)
		end := max(0, float64(c.EndMS)*float64(sr)/1000-offset)
		if c.EndMS > c.TimeMS && end <= start {
			end = min(samples, start+max(1, float64(c.EndMS-c.TimeMS)*float64(sr)/1000))
		}
		put(&loops, little, start)
		put(&loops, little, end)
		loops.Write([]byte{1, 1})
		color := cueColor(*c)
		loops.Write(color[:])
	}
	// Memory loops fill unused loop slots, never the independent Hot Cue slots.
	loopSlots := hot
	for _, c := range memoryLoops {
		for i, existing := range loopSlots {
			if existing == nil || !existing.Loop {
				copy := c
				loopSlots[i] = &copy
				break
			}
		}
	}
	for i, c := range loopSlots {
		writeLoop(c)
		if c != nil && c.Loop && c.Active {
			p.ActiveLoops |= 1 << uint(i)
		}
	}
	p.Loops = loops.Bytes()
	p.Complete = len(p.Beats) > 0 && wave != nil
	return p, nil
}

// encodeSingleBeatGrid expands a single beatgrid anchor into a constant-BPM 2-marker
// Engine beatData blob anchored at b0 while preserving downbeat phase. When neither
// b0.BPM nor trackBPM yields a valid tempo, it returns nil so the track remains
// unanalyzed rather than emitting a 1-marker grid that breaks Quantize.
func encodeSingleBeatGrid(b0 rekordbox.Beat, trackBPM float64, sr int, samples, offset float64) ([]byte, error) {
	if b0.SubUS > 999 {
		return nil, fmt.Errorf("invalid or non-increasing beatgrid")
	}
	bpm := b0.BPM
	if !finiteFloat(bpm) || bpm < 1.0 || bpm >= 499.5 {
		bpm = trackBPM
	}
	if !finiteFloat(bpm) || bpm < 1.0 || bpm >= 499.5 {
		return nil, nil
	}
	spb := 60.0 / bpm * float64(sr)
	anchor := sourceBeatMS(b0)*float64(sr)/1000 - offset
	beatIdx := int64(0)
	if b0.Number > 0 {
		beatIdx = int64(b0.Number) - 1
	}
	var nBack int64
	if anchor > 0 {
		nBack = int64(math.Ceil(anchor / spb))
	}
	startPos := anchor - float64(nBack)*spb
	startBeat := beatIdx - nBack
	spanBeats := int64(math.Ceil(max(0, samples-startPos) / spb))
	if spanBeats < 1 {
		spanBeats = 1
	}
	endBeat := startBeat + spanBeats
	endPos := startPos + float64(spanBeats)*spb
	if spanBeats >= 65536 || spanBeats > math.MaxUint32 ||
		startBeat < -1000000 || endBeat > 1000000 ||
		math.Abs(startPos) > 1e12 || math.Abs(endPos) > 1e12 || !(endPos > startPos) {
		return nil, nil
	}
	var b bytes.Buffer
	put(&b, big, float64(sr))
	put(&b, big, samples)
	b.WriteByte(1)
	for grid := 0; grid < 2; grid++ {
		put(&b, big, uint64(2))
		put(&b, little, startPos)
		put(&b, little, startBeat)
		put(&b, little, uint32(spanBeats))
		put(&b, little, uint32(0))
		put(&b, little, endPos)
		put(&b, little, endBeat)
		put(&b, little, uint32(0))
		put(&b, little, uint32(0))
	}
	b.WriteByte(0)
	return QCompress(b.Bytes())
}

// Older PCOB entries have implicit Pioneer pad colors, not transparent pads.
// Explicit PCP2 RGB (including opaque black) takes precedence over the palette.
func cueColor(c rekordbox.Cue) [4]byte {
	if c.Color != [4]byte{} {
		return [4]byte{255, c.Color[1], c.Color[2], c.Color[3]}
	}
	palette := [9][4]byte{{}, {255, 255, 0, 127}, {255, 255, 0, 0}, {255, 255, 127, 0}, {255, 255, 255, 0}, {255, 0, 255, 0}, {255, 0, 255, 255}, {255, 0, 0, 255}, {255, 127, 0, 255}}
	if c.ColorID > 0 && int(c.ColorID) < len(palette) {
		return palette[c.ColorID]
	}
	if c.Loop {
		return [4]byte{255, 255, 127, 0}
	}
	return [4]byte{255, 0, 255, 0}
}

// WaveRGB is entry i of a rekordbox waveform as Engine's low, mid, high. PWV7 holds its
// bytes in that order (TestPWV7BandsAreLowMidHighOnRekordboxDemoTracks), not the mid,
// high, low of Deep Symmetry's ANLZ documentation.
func WaveRGB(w rekordbox.Waveform, i int) [3]byte {
	offset := uint64(i) * uint64(w.EntryBytes)
	if i < 0 || w.EntryBytes == 0 || offset >= uint64(len(w.Data)) || uint64(w.EntryBytes) > uint64(len(w.Data))-offset {
		return [3]byte{}
	}
	p := w.Data[int(offset):]
	switch w.Tag {
	case "PWV7", "PWV6":
		if w.EntryBytes >= 3 {
			return [3]byte{p[0], p[1], p[2]}
		}
	case "PWV5":
		if w.EntryBytes >= 2 {
			v := big.Uint16(p)
			height := float64((v>>2)&31) / 31
			return [3]byte{byte(float64((v>>13)&7) * 255 / 7 * height), byte(float64((v>>10)&7) * 255 / 7 * height), byte(float64((v>>7)&7) * 255 / 7 * height)}
		}
	case "PWV4":
		if w.EntryBytes >= 6 {
			return [3]byte{p[3], p[4], p[5]}
		}
	}
	v := byte(int(p[0]&31) * 255 / 31)
	return [3]byte{v, v, v}
}
