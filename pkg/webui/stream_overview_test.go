package webui

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
	"github.com/Cd1s/EngineX-OS/pkg/resourceguard"
)

func writeTestWAV(t *testing.T, path string, secs int) {
	t.Helper()
	sr := 44100
	n := sr * secs
	dataBytes := n * 4
	buf := make([]byte, 44+dataBytes)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataBytes))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], 2)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sr))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sr*4))
	binary.LittleEndian.PutUint16(buf[32:34], 4)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataBytes))
	for i := 0; i < n; i++ {
		s := int16(18000 * math.Sin(2*math.Pi*200*float64(i)/float64(sr)))
		binary.LittleEndian.PutUint16(buf[44+i*4:], uint16(s))
		binary.LittleEndian.PutUint16(buf[44+i*4+2:], uint16(s))
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStreamOverviewGatewayScope(t *testing.T) {
	tmp := t.TempDir()
	oldDir := streamOverviewDir
	streamOverviewDir = filepath.Join(tmp, "ov")
	defer func() { streamOverviewDir = oldDir }()

	wav := filepath.Join(tmp, "deezer.wav")
	writeTestWAV(t, wav, 5)
	mp4 := filepath.Join(tmp, "am.mp4")
	if err := os.WriteFile(mp4, []byte("\x00\x00\x00\x18ftypM4A \x00\x00\x00\x00M4A isom"), 0o644); err != nil {
		t.Fatal(err)
	}

	jobs := NewJobs(Pipeline{
		Guard:   resourceguard.New(resourceguard.Config{Disabled: true}),
		Catalog: &providers.Deezer{},
		Deemix:  &deemixclient.Client{DownloadDir: tmp},
	})
	defer jobs.Close()
	s := New(Config{StateDir: filepath.Join(tmp, "state")}, jobs)
	defer s.Close()

	// 1. Streamed non-rekordbox track produces a valid EXOV1 sidecar.
	deezerTrack := providers.Track{ID: "dz-1", Provider: "deezer", Title: "Song"}
	jobs.mu.Lock()
	jobs.files[trackKey(deezerTrack)] = fetched{matched: deezerTrack, dl: &deemixclient.Download{Path: wav}}
	jobs.mu.Unlock()
	id := s.tidal.addTrack(trackRef{track: deezerTrack})

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/v1/stream/%d.wav", id), nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	s.tidal.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stream GET status %d: %s", rec.Code, rec.Body.String())
	}

	fp, err := analyzer.OverviewFileFingerprint(wav)
	if err != nil {
		t.Fatal(err)
	}
	sidecar := filepath.Join(streamOverviewDir, fp+".ov")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sidecar); err == nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	b, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatalf("expected sidecar at %s for id=%d: %v", sidecar, id, err)
	}
	if _, _, err := analyzer.ParseOverviewSidecar(b); err != nil {
		t.Fatalf("invalid sidecar written by gateway: %v", err)
	}

	// 2. Drive track (ref.file != "") and rekordbox track MUST NOT write any sidecar.
	driveWav := filepath.Join(tmp, "drive.wav")
	writeTestWAV(t, driveWav, 4)
	s.enqueueStreamOverview(2, localProvider, driveWav)
	s.enqueueStreamOverview(3, rekordboxScope, driveWav)
	s.enqueueStreamOverview(4, "applemusic", mp4)
	s.stopStreamOverview()

	driveFP, _ := analyzer.OverviewFileFingerprint(driveWav)
	if _, err := os.Stat(filepath.Join(streamOverviewDir, driveFP+".ov")); !os.IsNotExist(err) {
		t.Fatalf("unexpected sidecar for local/rekordbox track")
	}
	mp4FP, _ := analyzer.OverviewFileFingerprint(mp4)
	if _, err := os.Stat(filepath.Join(streamOverviewDir, mp4FP+".ov")); !os.IsNotExist(err) {
		t.Fatalf("unexpected sidecar for mp4 track")
	}

	_ = context.Background()
}

// fakeEngineAnalysers makes one Engine analyser whose CPU time grows while busy is set.
func fakeEngineAnalysers(t *testing.T, grace, quiet, watch time.Duration, busy *atomic.Bool) {
	oldGrace, oldQuiet, oldWatch, oldPIDs, oldCPU := streamOverviewGrace, streamOverviewQuiet, streamOverviewWatch, engineAnalysers, analyserCPU
	t.Cleanup(func() {
		streamOverviewGrace, streamOverviewQuiet, streamOverviewWatch, engineAnalysers, analyserCPU = oldGrace, oldQuiet, oldWatch, oldPIDs, oldCPU
	})
	streamOverviewGrace, streamOverviewQuiet, streamOverviewWatch = grace, quiet, watch
	var ticks atomic.Int64
	engineAnalysers = func() []int { return []int{1} }
	analyserCPU = func([]int) int64 {
		if busy.Load() {
			return ticks.Add(100)
		}
		return ticks.Load()
	}
}

// Real decks, 2026-11-28: the peaks decode ran in stream-sync while Engine analysed the same WebDAV track, and Engine
// (which downloads the track from stream-sync) took 75-90 s instead of 30 s. The decode now waits for Engine.
func TestStreamOverviewWaitsForEngineAnalysers(t *testing.T) {
	tmp := t.TempDir()
	var busy atomic.Bool
	busy.Store(true)
	fakeEngineAnalysers(t, 0, time.Second, time.Second, &busy)
	wav := filepath.Join(tmp, "a.wav")
	writeTestWAV(t, wav, 5)
	fp, err := analyzer.OverviewFileFingerprint(wav)
	if err != nil {
		t.Fatal(err)
	}
	q := newStreamOverviewQueue(resourceguard.New(resourceguard.Config{Disabled: true}), filepath.Join(tmp, "ov"), &sync.WaitGroup{})
	done := make(chan bool, 1)
	go func() {
		done <- q.runOne(context.Background(), streamOverviewJob{id: 1, provider: "webdav", path: wav})
	}()
	select {
	case <-done:
		t.Fatal("the peaks decode ran while Engine was analysing")
	case <-time.After(1500 * time.Millisecond):
	}
	busy.Store(false)
	select {
	case again := <-done:
		if again {
			t.Fatal("decode with Engine idle asked for a retry")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the peaks decode never started after Engine went idle")
	}
	if _, err := os.Stat(filepath.Join(tmp, "ov", fp+".ov")); err != nil {
		t.Fatalf("no sidecar after Engine went idle: %v", err)
	}
}

// Engine starts analysing (another load) while the decode runs: the decode stops, writes nothing and asks for a retry.
func TestStreamOverviewPausesWhenEngineStartsAnalysing(t *testing.T) {
	tmp := t.TempDir()
	var busy atomic.Bool
	fakeEngineAnalysers(t, 0, 0, time.Millisecond, &busy)
	wav := filepath.Join(tmp, "long.wav")
	writeTestWAV(t, wav, 120)
	fp, err := analyzer.OverviewFileFingerprint(wav)
	if err != nil {
		t.Fatal(err)
	}
	sidecar := filepath.Join(tmp, "ov", fp+".ov")
	q := newStreamOverviewQueue(resourceguard.New(resourceguard.Config{Disabled: true}), filepath.Join(tmp, "ov"), &sync.WaitGroup{})
	job := streamOverviewJob{id: 1, provider: "webdav", path: wav}
	busy.Store(true)
	if again := q.runOne(context.Background(), job); !again {
		t.Fatal("a decode that overlapped Engine's analysis ran on; want it paused for a retry")
	}
	if _, err := os.Stat(sidecar); !os.IsNotExist(err) {
		t.Fatalf("a paused decode left a sidecar: %v", err)
	}
	busy.Store(false)
	if again := q.runOne(context.Background(), job); again {
		t.Fatal("decode with Engine idle asked for a retry")
	}
	if _, err := os.Stat(sidecar); err != nil {
		t.Fatalf("no sidecar after the retry: %v", err)
	}
}

// Review P1: a corrupt or valid-CRC mismatched sidecar already on disk must not be
// treated as a cache hit; runOne must discard and regenerate a valid sidecar.
func TestStreamOverviewRegeneratesCorruptCachedSidecar(t *testing.T) {
	tmp := t.TempDir()
	wav := filepath.Join(tmp, "track.wav")
	writeTestWAV(t, wav, 4)
	fp, err := analyzer.OverviewFileFingerprint(wav)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := filepath.Join(tmp, "ov")
	if err := os.MkdirAll(ovDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sidecar := filepath.Join(ovDir, fp+".ov")

	// Seed a valid-CRC sidecar with a mismatched compressed payload (inflates to 0 bytes).
	ov, err := analyzer.ComputeOverviewPeaks(context.Background(), wav, nil)
	if err != nil {
		t.Fatal(err)
	}
	emptyZ, err := enginedb.QCompress(nil)
	if err != nil {
		t.Fatal(err)
	}
	badBlob, err := analyzer.EncodeOverviewSidecar(ov.Raw[:], emptyZ)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sidecar, badBlob, 0o644); err != nil {
		t.Fatal(err)
	}

	q := newStreamOverviewQueue(resourceguard.New(resourceguard.Config{Disabled: true}), ovDir, &sync.WaitGroup{})
	if again := q.runOne(context.Background(), streamOverviewJob{id: 1, provider: "deezer", path: wav}); again {
		t.Fatal("unexpected retry request")
	}

	got, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatalf("sidecar missing after regeneration: %v", err)
	}
	if _, _, err := analyzer.ParseOverviewSidecar(got); err != nil {
		t.Fatalf("corrupt cached sidecar was not regenerated: %v", err)
	}
	if len(got) == len(badBlob) {
		t.Fatalf("sidecar still has corrupt length %d", len(got))
	}
}

// Review 2026-11-29: an analyser that Engine starts after the decode began is seen within a look, and the decode
// pauses.
func TestStreamOverviewSeesALateAnalyser(t *testing.T) {
	tmp := t.TempDir()
	var busy atomic.Bool
	fakeEngineAnalysers(t, 0, 0, time.Millisecond, &busy)
	var looks atomic.Int32
	engineAnalysers = func() []int {
		if looks.Add(1) <= 2 { // the wait's look and the watcher's first: no analyser yet
			return nil
		}
		return []int{1}
	}
	busy.Store(true)
	wav := filepath.Join(tmp, "long.wav")
	writeTestWAV(t, wav, 120)
	q := newStreamOverviewQueue(resourceguard.New(resourceguard.Config{Disabled: true}), filepath.Join(tmp, "ov"), &sync.WaitGroup{})
	if again := q.runOne(context.Background(), streamOverviewJob{id: 1, provider: "webdav", path: wav}); !again {
		t.Fatal("an analyser that started during the decode was not seen; want the decode paused")
	}
}

// Review 2026-11-29: through the queue, a paused job runs again by itself once Engine is idle and writes its sidecar.
func TestStreamOverviewQueueRetriesAPausedJob(t *testing.T) {
	tmp := t.TempDir()
	var busy atomic.Bool
	busy.Store(true)
	fakeEngineAnalysers(t, 0, 0, time.Millisecond, &busy)
	wav := filepath.Join(tmp, "long.wav")
	writeTestWAV(t, wav, 60)
	fp, err := analyzer.OverviewFileFingerprint(wav)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	q := newStreamOverviewQueue(resourceguard.New(resourceguard.Config{Disabled: true}), filepath.Join(tmp, "ov"), &wg)
	q.enqueue(streamOverviewJob{id: 1, provider: "webdav", path: wav})
	time.Sleep(100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(tmp, "ov", fp+".ov")); !os.IsNotExist(err) {
		t.Fatalf("a sidecar while Engine was analysing: %v", err)
	}
	busy.Store(false)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(tmp, "ov", fp+".ov")); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	q.close()
	wg.Wait()
	if _, err := os.Stat(filepath.Join(tmp, "ov", fp+".ov")); err != nil {
		t.Fatalf("the paused job never ran again after Engine went idle: %v", err)
	}
}
