package beatgrid

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testaudio"
	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
)

func synthRampKicks(sr int, bpm0, bpm1, dur float64) []float32 {
	r := rand.New(rand.NewSource(77))
	n := int(dur * float64(sr))
	x := make([]float32, n)
	t := 0.35
	idx := 0
	for t < dur-0.5 {
		frac := t / dur
		bpm := bpm0 + (bpm1-bpm0)*frac
		s0 := int(math.Ceil(t * float64(sr)))
		ph := 0.0
		amp := 0.72
		if idx%4 == 0 {
			amp = 0.90
		}
		for k := 0; k < int(0.18*float64(sr)) && s0+k < n; k++ {
			tk := float64(k) / float64(sr)
			f := 48 + 110*math.Exp(-tk/0.025)
			ph += 2 * math.Pi * f / float64(sr)
			v := amp * math.Exp(-tk/0.085) * math.Sin(ph)
			if k < sr/1000 {
				v += 0.25 * (r.Float64()*2 - 1)
			}
			x[s0+k] += float32(v)
		}
		t += 60.0 / bpm
		idx++
	}
	return x
}

func writeWAV16Stereo(path string, sr int, mono []float32) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dataBytes := uint32(len(mono) * 4)
	var hdr [44]byte
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], 36+dataBytes)
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1)
	binary.LittleEndian.PutUint16(hdr[22:24], 2)
	binary.LittleEndian.PutUint32(hdr[24:28], uint32(sr))
	binary.LittleEndian.PutUint32(hdr[28:32], uint32(sr*4))
	binary.LittleEndian.PutUint16(hdr[32:34], 4)
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], dataBytes)
	if _, err := f.Write(hdr[:]); err != nil {
		return err
	}
	buf := make([]byte, len(mono)*4)
	for i, v := range mono {
		iv := int(math.Round(float64(v) * 32767.0))
		if iv > 32767 {
			iv = 32767
		} else if iv < -32768 {
			iv = -32768
		}
		u := uint16(int16(iv))
		binary.LittleEndian.PutUint16(buf[i*4:], u)
		binary.LittleEndian.PutUint16(buf[i*4+2:], u)
	}
	_, err = f.Write(buf)
	return err
}

func TestStreamChunkedMatchesSingleWindowAndHandlesFluidAndSilence(t *testing.T) {
	restore := SetOverrideModelPath(filepath.Join(t.TempDir(), "none.ebgw"))
	defer restore()

	// 1. Multi-chunk streaming (small core=512, halo=128) matches single-window on 128 BPM track.
	x, _ := synthKicks(44100, 128, 0.3, 30, 11)
	full, err := Analyze(x, 44100, Options{ChunkFrames: 8192, HaloFrames: 512})
	if err != nil {
		t.Fatalf("full Analyze: %v", err)
	}
	chunked, err := Analyze(x, 44100, Options{ChunkFrames: 512, HaloFrames: 128})
	if err != nil {
		t.Fatalf("chunked Analyze: %v", err)
	}
	if math.Abs(full.Grid.BPM-128) > 0.2 || math.Abs(chunked.Grid.BPM-full.Grid.BPM) > 0.2 {
		t.Fatalf("BPM mismatch: full=%.3f chunked=%.3f", full.Grid.BPM, chunked.Grid.BPM)
	}
	if f := matchFrac(full.Grid.Beats, chunked.Grid.Beats, 0.015); f < 0.98 {
		t.Fatalf("chunked beat parity F15=%.3f (<0.98)", f)
	}
	if full.Grid.Mode != "constant" || len(full.Grid.Markers) != 2 {
		t.Fatalf("constant track markers=%d mode=%s", len(full.Grid.Markers), full.Grid.Mode)
	}

	// 2. Fluid tempo ramp (120 -> 128 BPM over 36 s) emits fluid mode with strictly increasing anchors.
	ramp := synthRampKicks(44100, 120, 128, 36)
	rRes, err := Analyze(ramp, 44100, Options{})
	if err != nil {
		t.Fatalf("fluid Analyze: %v", err)
	}
	if rRes.Grid.Mode != "fluid" || len(rRes.Grid.Markers) < 3 {
		t.Fatalf("expected fluid grid with >=3 anchors, got mode=%s anchors=%d bpm=%.2f",
			rRes.Grid.Mode, len(rRes.Grid.Markers), rRes.Grid.BPM)
	}
	for i := 1; i < len(rRes.Grid.Markers); i++ {
		if !(rRes.Grid.Markers[i].Time > rRes.Grid.Markers[i-1].Time) || rRes.Grid.Markers[i].Beat <= rRes.Grid.Markers[i-1].Beat {
			t.Fatalf("non-monotone fluid anchors at %d: %+v", i, rRes.Grid.Markers[i-1:i+1])
		}
	}

	// 3. Silence returns ErrNoGrid cleanly.
	if _, err := Analyze(make([]float32, 44100*12), 44100, Options{}); !errors.Is(err, ErrNoGrid) {
		t.Fatalf("silence err = %v, want ErrNoGrid", err)
	}

	// 4. Mid-stream tick cancellation stops immediately.
	wantErr := errors.New("stop-now")
	calls := 0
	_, err = Analyze(x, 44100, Options{
		Tick: func() error {
			calls++
			if calls >= 3 {
				return wantErr
			}
			return nil
		},
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("cancel err = %v, want %v", err, wantErr)
	}
}

func TestAnalyzeFileAllFormatsAndAudioTimelineAlignment(t *testing.T) {
	restore := SetOverrideModelPath(filepath.Join(t.TempDir(), "none.ebgw"))
	defer restore()

	dir := t.TempDir()
	x, _ := synthKicks(44100, 128, 0.35, 16, 21)
	wavPath := filepath.Join(dir, "track.wav")
	if err := writeWAV16Stereo(wavPath, 44100, x); err != nil {
		t.Fatal(err)
	}
	var flacBuf bytes.Buffer
	if err := testaudio.FLAC(&flacBuf, testaudio.Song(16)); err != nil {
		t.Fatal(err)
	}
	flacPath := filepath.Join(dir, "song.flac")
	if err := os.WriteFile(flacPath, flacBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	wRes, err := AnalyzeFile(wavPath, Options{AlignEngine: true})
	if err != nil {
		t.Fatalf("AnalyzeFile wav: %v", err)
	}
	if math.Abs(wRes.Grid.BPM-128) > 0.3 || !wRes.Timeline.Exact || wRes.Timeline.FFmpegToEngineSamples != 0 {
		t.Fatalf("wav result: bpm=%.2f timeline=%+v", wRes.Grid.BPM, wRes.Timeline)
	}
	fRes, err := AnalyzeFile(flacPath, Options{AlignEngine: true})
	if err != nil {
		t.Fatalf("AnalyzeFile flac: %v", err)
	}
	if math.Abs(fRes.Grid.BPM-120) > 0.5 || !fRes.Timeline.Exact {
		t.Fatalf("flac result: bpm=%.2f timeline=%+v", fRes.Grid.BPM, fRes.Timeline)
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not on PATH; skipping M4A/MP3/ALAC/OGG/AIFF transcode matrix")
	}

	// Transcode the same 128 BPM track into MP3, M4A (AAC with elst=1024), ALAC, OGG, AIFF.
	targets := []struct {
		name      string
		args      []string
		wantExact bool
		wantShift int64
	}{
		{"mp3", []string{"-c:a", "libmp3lame", "-b:a", "192k", filepath.Join(dir, "track.mp3")}, true, 0},
		{"m4a_aac", []string{"-c:a", "aac", "-b:a", "192k", filepath.Join(dir, "track.m4a")}, true, -1024},
		{"m4a_alac", []string{"-c:a", "alac", filepath.Join(dir, "track_alac.m4a")}, true, 0},
		{"ogg", []string{"-c:a", "libvorbis", filepath.Join(dir, "track.ogg")}, true, 0},
		{"aiff", []string{filepath.Join(dir, "track.aiff")}, true, 0},
	}
	for _, tc := range targets {
		t.Run(tc.name, func(t *testing.T) {
			outPath := tc.args[len(tc.args)-1]
			cmd := exec.Command("ffmpeg", append([]string{"-v", "error", "-y", "-i", wavPath}, tc.args...)...)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("ffmpeg %s: %v (%s)", tc.name, err, string(out))
			}
			res, err := AnalyzeFile(outPath, Options{AlignEngine: true})
			if err != nil {
				t.Fatalf("AnalyzeFile(%s): %v", tc.name, err)
			}
			if math.Abs(res.Grid.BPM-128) > 0.4 {
				t.Fatalf("%s BPM = %.2f, want ~128", tc.name, res.Grid.BPM)
			}
			if res.Timeline.Exact != tc.wantExact {
				t.Fatalf("%s Timeline.Exact = %v, want %v (%+v)", tc.name, res.Timeline.Exact, tc.wantExact, res.Timeline)
			}
			if tc.wantShift != 0 && res.Timeline.FFmpegToEngineSamples != tc.wantShift {
				t.Fatalf("%s FFmpegToEngineSamples = %d, want %d (%+v)", tc.name, res.Timeline.FFmpegToEngineSamples, tc.wantShift, res.Timeline)
			}
			if tc.wantShift != 0 && !res.TimelineApplied {
				t.Fatalf("%s expected TimelineApplied=true", tc.name)
			}
		})
	}
	_ = analyzer.FindAVDecBinary()
}
