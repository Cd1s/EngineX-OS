package analyzer

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testaudio"
)

func TestAnalyzeStreamMatchesBatchWAVAndFLAC(t *testing.T) {
	song := testaudio.Song(16)
	dir := t.TempDir()
	wavPath := filepath.Join(dir, "song.wav")
	if err := os.WriteFile(wavPath, testaudio.WAV(song), 0o644); err != nil {
		t.Fatal(err)
	}
	var flacBuf bytes.Buffer
	if err := testaudio.FLAC(&flacBuf, song); err != nil {
		t.Fatal(err)
	}
	flacPath := filepath.Join(dir, "song.flac")
	if err := os.WriteFile(flacPath, flacBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	refAudio, refRes, err := AnalyzeFile(wavPath, Options{})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, path, wantFmt string
	}{
		{"wav", wavPath, "wav"},
		{"flac", flacPath, "flac"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := OpenStream(tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			var seen int64
			res, meta, err := AnalyzeStream(s, StreamAnalyzeOptions{
				OnChunk: func(c []float32) error {
					seen += int64(len(c))
					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if meta.Format != tc.wantFmt {
				t.Fatalf("format = %q, want %q", meta.Format, tc.wantFmt)
			}
			if res.TotalSamples != int64(len(refAudio.Samples)) || seen != res.TotalSamples {
				t.Fatalf("samples=%d seen=%d want %d", res.TotalSamples, seen, len(refAudio.Samples))
			}
			if res.Key.Name != refRes.Key.Name || res.Key.Camelot != refRes.Key.Camelot {
				t.Fatalf("key = %+v, want %+v", res.Key, refRes.Key)
			}
			if math.Abs(res.Loudness-refRes.Loudness) > 1e-4 {
				t.Fatalf("loudness = %.6f, want %.6f", res.Loudness, refRes.Loudness)
			}
			if len(res.Overview) != OverviewEntries || len(res.Waveform) != len(refRes.Waveform) {
				t.Fatalf("waveform len=%d want %d, overview=%d", len(res.Waveform), len(refRes.Waveform), len(res.Overview))
			}
			var maxWaveDiff int
			for i := range res.Waveform {
				a, b := res.Waveform[i], refRes.Waveform[i]
				for _, d := range []int{
					int(a.LowValue) - int(b.LowValue),
					int(a.MidValue) - int(b.MidValue),
					int(a.HighValue) - int(b.HighValue),
				} {
					if d < 0 {
						d = -d
					}
					if d > maxWaveDiff {
						maxWaveDiff = d
					}
				}
			}
			if maxWaveDiff > 2 {
				t.Fatalf("streaming vs batch waveform max diff = %d (>2)", maxWaveDiff)
			}
		})
	}
}
