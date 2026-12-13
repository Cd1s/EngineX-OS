package analyzer

import (
	"math"
	"testing"
)

// When a long track reaches the waveform entry cap, the entries are halved 2:1. The bin in progress at that moment
// used to be stored as a whole entry of the new, twice as wide size, half full, and the next entry then took one and a
// half entries' worth of audio: on a steady signal two entries per halving stood out from the rest.
func TestStreamWaveformCoarseningKeepsEntriesEvenlyFilled(t *testing.T) {
	old := maxStreamWaveformEntries
	maxStreamWaveformEntries = 64
	t.Cleanup(func() { maxStreamWaveformEntries = old })

	const sr = 44100
	samples := make([]float32, sr*9/2) // 4.5 s: halved three times at 64 entries
	for i := range samples {
		samples[i] = 0.5 // steady: every full entry has the same low-band level once the filters settle
	}
	res, _, err := AnalyzeStream(newMemStream(&Audio{Samples: samples, SampleRate: sr, Channels: 1, BitsPerSample: 16, Format: "wav"}), StreamAnalyzeOptions{SkipKey: true})
	if err != nil {
		t.Fatal(err)
	}
	full := int(float64(len(samples)) / res.WaveformSamplesPerEntry) // the last entry may be the track's partial end
	if full < 16 || res.WaveformSamplesPerEntry != sr/float64(WaveformEntriesPerSecond)*8 {
		t.Fatalf("%d entries of %.1f samples: the test expects three halvings", len(res.Waveform), res.WaveformSamplesPerEntry)
	}
	for i := 2; i < full; i++ { // the first entries hold the filters' settling
		p := res.Waveform[i]
		if math.Abs(float64(p.LowOpacity)-float64(res.Waveform[2].LowOpacity)) > 2 || math.Abs(float64(p.LowValue)-float64(res.Waveform[2].LowValue)) > 2 {
			t.Fatalf("entry %d of %d: low level %d/%d, entry 2 has %d/%d", i, full, p.LowValue, p.LowOpacity, res.Waveform[2].LowValue, res.Waveform[2].LowOpacity)
		}
	}
}

// #11 (2): a stream that ends just after the entry cap is reached (512 entries of 420 samples at 44.1 kHz, then 100
// more) coarsens at the flush at EOF. That flush kept the last 100 samples as the start of the next wide entry and
// nothing stored them: the waveform was one entry short and a peak only in the tail vanished from BandPeaks.
func TestStreamWaveformKeepsTheTailAfterCoarseningAtEOF(t *testing.T) {
	old := maxStreamWaveformEntries
	maxStreamWaveformEntries = 512
	t.Cleanup(func() { maxStreamWaveformEntries = old })

	const sr = 44100
	spe := sr / WaveformEntriesPerSecond // 420
	samples := make([]float32, 512*spe+100)
	for i := len(samples) - 100; i < len(samples); i++ {
		samples[i] = 0.9 // a pulse only in the tail
		if i%2 == 1 {
			samples[i] = -0.9
		}
	}
	res, _, err := AnalyzeStream(newMemStream(&Audio{Samples: samples, SampleRate: sr, Channels: 1, BitsPerSample: 16, Format: "wav"}), StreamAnalyzeOptions{SkipKey: true})
	if err != nil {
		t.Fatal(err)
	}
	want := int(math.Ceil(float64(len(samples)) / res.WaveformSamplesPerEntry))
	if res.WaveformSamplesPerEntry != float64(2*spe) || len(res.Waveform) != want || want != 257 {
		t.Fatalf("%d entries of %.0f samples, want %d of %d: the tail after the coarsening is lost", len(res.Waveform), res.WaveformSamplesPerEntry, 257, 2*spe)
	}
	// The waveform's band peaks are the raw bins' peaks: with the tail stored, its pulse is the loudest entry. (The
	// Result's BandPeaks come from the overview model's windowed RMS, overview_model.go, which does not read these
	// bins and by design skips a window shorter than half its length.)
	last := res.Waveform[len(res.Waveform)-1]
	if last.HighValue != 255 {
		t.Fatalf("last entry %+v: the tail's pulse is not the waveform's peak", last)
	}
}
