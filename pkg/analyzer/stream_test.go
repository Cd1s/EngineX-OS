package analyzer

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func writeFakeEXADPayload(t *testing.T, dir, name string, sr, samples int) string {
	t.Helper()
	var buf bytes.Buffer
	var hdr [32]byte
	copy(hdr[0:4], "EXAD")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(sr))
	binary.LittleEndian.PutUint32(hdr[8:12], 2)
	binary.LittleEndian.PutUint32(hdr[12:16], 16)
	copy(hdr[16:32], "aac")
	buf.Write(hdr[:])
	pcm := make([]byte, samples*4)
	for i := 0; i < samples; i++ {
		v := float32(0.25 * math.Sin(2*math.Pi*440*float64(i)/float64(sr)))
		binary.LittleEndian.PutUint32(pcm[i*4:i*4+4], math.Float32bits(v))
	}
	buf.Write(pcm)
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAVDecMidStreamFailureAbortsAnalysis(t *testing.T) {
	dir := t.TempDir()
	// Both a non-multiple (5s = 220500) and an exact 16384-buffer multiple (12*16384 = 196608, ~4.45s)
	for _, tc := range []struct {
		name    string
		samples int
	}{
		{"partial_last_read", 44100 * 5},
		{"exact_chunk_boundary", 16384 * 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := writeFakeEXADPayload(t, dir, tc.name+".bin", 44100, tc.samples)
			script := filepath.Join(dir, tc.name+".sh")
			body := "#!/bin/sh\ncat \"" + payload + "\"\necho \"avdec simulated mid-stream failure\" >&2\nexit 1\n"
			if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("ENGINEX_AVDEC", script)
			dummyAudio := filepath.Join(dir, "dummy.m4a")
			if err := os.WriteFile(dummyAudio, []byte("dummy"), 0o644); err != nil {
				t.Fatal(err)
			}

			s, err := OpenAVDecFramed(dummyAudio, 0, nil)
			if err != nil {
				t.Fatalf("OpenAVDecFramed: %v", err)
			}
			res, _, aerr := AnalyzeStream(s, StreamAnalyzeOptions{})
			cerr := s.Close()
			if aerr == nil {
				t.Fatalf("AnalyzeStream silently succeeded on non-zero helper exit (dur=%.2fs, closeErr=%v)", res.Duration, cerr)
			}
			if !strings.Contains(aerr.Error(), "avdec simulated mid-stream failure") {
				t.Fatalf("error %q missing stderr snippet", aerr.Error())
			}
			// Idempotent Close must stay safe and not hang or panic.
			_ = s.Close()
		})
	}
}

func TestAVDecSuccessAndEarlyClose(t *testing.T) {
	dir := t.TempDir()
	payload := writeFakeEXADPayload(t, dir, "ok.bin", 44100, 44100*5)
	dummyAudio := filepath.Join(dir, "dummy.m4a")
	if err := os.WriteFile(dummyAudio, []byte("dummy"), 0o644); err != nil {
		t.Fatal(err)
	}

	okScript := filepath.Join(dir, "ok.sh")
	if err := os.WriteFile(okScript, []byte("#!/bin/sh\ncat \""+payload+"\"\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENGINEX_AVDEC", okScript)
	s, err := OpenAVDecFramed(dummyAudio, 0, nil)
	if err != nil {
		t.Fatalf("OpenAVDecFramed ok: %v", err)
	}
	res, _, aerr := AnalyzeStream(s, StreamAnalyzeOptions{})
	if aerr != nil {
		t.Fatalf("AnalyzeStream ok: %v", aerr)
	}
	if res.TotalSamples != 44100*5 {
		t.Fatalf("TotalSamples = %d, want %d", res.TotalSamples, 44100*5)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close ok: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close ok: %v", err)
	}

	// Early Close before EOF must kill and reap promptly without error.
	hangScript := filepath.Join(dir, "hang.sh")
	if err := os.WriteFile(hangScript, []byte("#!/bin/sh\ncat \""+payload+"\"\nsleep 30\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENGINEX_AVDEC", hangScript)
	s2, err := OpenAVDecFramed(dummyAudio, 0, nil)
	if err != nil {
		t.Fatalf("OpenAVDecFramed hang: %v", err)
	}
	buf := make([]float32, 1024)
	if n, err := s2.ReadMono(buf); err != nil || n == 0 {
		t.Fatalf("initial ReadMono = (%d, %v)", n, err)
	}
	t0 := time.Now()
	if err := s2.Close(); err != nil {
		t.Fatalf("early Close: %v", err)
	}
	if time.Since(t0) > 5*time.Second {
		t.Fatalf("early Close took too long: %v", time.Since(t0))
	}
	if err := s2.Close(); err != nil {
		t.Fatalf("second early Close: %v", err)
	}
}
