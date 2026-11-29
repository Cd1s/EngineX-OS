package webui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
	"github.com/Cd1s/EngineX-OS/pkg/resourceguard"
)

var streamOverviewDir = "/run/enginex-stream-overview"

const (
	streamOverviewMaxEntries = 64
	streamOverviewBudget     = 90 * time.Second
)

// DropStaleStreamOverviews clears sidecars left by an earlier build of
// stream-sync (/run survives daemon restarts across binary swaps).
func DropStaleStreamOverviews(build string) {
	stamp := filepath.Join(streamOverviewDir, "build")
	if old, err := os.ReadFile(stamp); err == nil && build != "" && string(old) == build {
		return
	}
	entries, _ := os.ReadDir(streamOverviewDir)
	for _, e := range entries {
		_ = os.RemoveAll(filepath.Join(streamOverviewDir, e.Name()))
	}
	if build != "" && os.MkdirAll(streamOverviewDir, 0o755) == nil {
		_ = os.WriteFile(stamp, []byte(build), 0o644)
	}
}

type streamOverviewJob struct {
	id       int64
	provider string
	path     string
}

type streamOverviewQueue struct {
	guard   *resourceguard.Guard
	dir     string
	mu      sync.Mutex
	closed  bool
	running bool
	active  string
	cancel  context.CancelFunc
	pending *streamOverviewJob
	wg      *sync.WaitGroup
}

func newStreamOverviewQueue(guard *resourceguard.Guard, dir string, wg *sync.WaitGroup) *streamOverviewQueue {
	return &streamOverviewQueue{guard: guard, dir: dir, wg: wg}
}

func (q *streamOverviewQueue) enqueue(job streamOverviewJob) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed || job.path == "" {
		return
	}
	// Deduplicate playbackInfo + stream back-to-back calls for the same audio file.
	if q.active == job.path || (q.pending != nil && q.pending.path == job.path) {
		return
	}
	if q.cancel != nil {
		q.cancel()
		q.cancel = nil
	}
	q.pending = &job
	if q.running {
		return
	}
	q.running = true
	q.wg.Add(1)
	go q.drain()
}

func (q *streamOverviewQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.pending = nil
	if q.cancel != nil {
		q.cancel()
		q.cancel = nil
	}
	q.mu.Unlock()
}

func (q *streamOverviewQueue) drain() {
	defer q.wg.Done()
	for {
		q.mu.Lock()
		if q.closed || q.pending == nil {
			q.active = ""
			q.cancel = nil
			q.running = false
			q.mu.Unlock()
			return
		}
		job := *q.pending
		q.pending = nil
		ctx, cancel := context.WithCancel(context.Background())
		q.active = job.path
		q.cancel = cancel
		q.mu.Unlock()

		again := q.runOne(ctx, job)
		cancel()

		q.mu.Lock()
		if again && q.pending == nil && !q.closed {
			q.pending = &job // Engine started analysing during the decode: decode it once Engine is idle again
		}
		if q.pending == nil {
			q.active = ""
			q.cancel = nil
		}
		q.mu.Unlock()
	}
}

// runOne builds one sidecar; true asks drain to run the job again (Engine began analysing during the decode).
func (q *streamOverviewQueue) runOne(ctx context.Context, job streamOverviewJob) bool {
	fp, err := analyzer.OverviewFileFingerprint(job.path)
	if err != nil {
		log.Printf("stream-sync: stream-overview track=%d provider=%s result=failed error=%v", job.id, job.provider, err)
		return false
	}
	dest := filepath.Join(q.dir, fp+".ov")
	if b, err := os.ReadFile(dest); err == nil {
		if _, _, perr := analyzer.ParseOverviewSidecar(b); perr == nil {
			log.Printf("stream-sync: stream-overview track=%d provider=%s result=skip reason=cached", job.id, job.provider)
			return false
		}
		_ = os.Remove(dest)
	}
	if waitEngineIdle(ctx) != nil {
		return false // a newer track or shutdown
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(ctx, streamOverviewBudget)
	defer cancel()
	ctx, pause := context.WithCancelCause(ctx)
	defer pause(nil)
	cpu, watch, list := analyserCPU, streamOverviewWatch, engineAnalysers
	go func() {
		// The processes are listed again at every look: Engine may start or restart its analysers meanwhile.
		pids := list()
		for last := cpu(pids); sleepCtx(ctx, watch) == nil; {
			next := list()
			now := cpu(next)
			if slices.Equal(next, pids) && now-last > analyserBusyTicks {
				pause(errEngineAnalysing)
				return
			}
			pids, last = next, now
		}
	}()
	var ov *analyzer.OverviewPeaks
	if q.guard != nil {
		err = q.guard.Run(ctx, func(t *resourceguard.Throttle) error {
			var cerr error
			ov, cerr = analyzer.ComputeOverviewPeaks(ctx, job.path, t)
			return cerr
		})
	} else {
		ov, err = analyzer.ComputeOverviewPeaks(ctx, job.path, nil)
	}
	elapsed := time.Since(started).Round(time.Millisecond)
	if errors.Is(err, analyzer.ErrUnsupportedOverviewFormat) {
		log.Printf("stream-sync: stream-overview track=%d provider=%s result=unsupported elapsed=%s", job.id, job.provider, elapsed)
		return false
	}
	if err != nil && errors.Is(context.Cause(ctx), errEngineAnalysing) {
		log.Printf("stream-sync: stream-overview track=%d provider=%s result=paused elapsed=%s reason=engine-analysing", job.id, job.provider, elapsed)
		return true
	}
	if err != nil {
		log.Printf("stream-sync: stream-overview track=%d provider=%s result=failed elapsed=%s error=%v", job.id, job.provider, elapsed, err)
		return false
	}
	if _, err := analyzer.WriteOverviewSidecar(q.dir, fp, ov, streamOverviewMaxEntries); err != nil {
		log.Printf("stream-sync: stream-overview track=%d provider=%s result=failed elapsed=%s error=%v", job.id, job.provider, elapsed, err)
		return false
	}
	log.Printf("stream-sync: stream-overview track=%d provider=%s format=%s elapsed=%s trailer=%v result=ready",
		job.id, job.provider, ov.Format, elapsed, ov.Trailer)
	return false
}

// Engine's analysers come first. stream-sync, the process Engine downloads a streamed track from, runs at SCHED_IDLE
// on one Go thread: while the peaks decode held it, Engine's own analysis of the same WebDAV track waited for its
// download and took 75-90 s instead of 30 s, finishing within 2 s after the decode stopped (JP07 decks, 2026-11-28).
// So the decode starts once Engine's OfflineAnalyzer processes have been idle for streamOverviewQuiet after a load
// (streamOverviewGrace covers the start of Engine's download), and stops for a retry when they get busy again.
var (
	streamOverviewGrace = 15 * time.Second
	streamOverviewQuiet = 3 * time.Second
	streamOverviewWatch = time.Second
	engineAnalysers     = offlineAnalyserPIDs
	analyserCPU         = analyserTicks
	errEngineAnalysing  = errors.New("Engine is analysing")
)

// analyserBusyTicks: CPU ticks per second above which an analyser counts as working (5% of a core at 100 Hz).
const analyserBusyTicks = 5

func offlineAnalyserPIDs() []int {
	ents, _ := os.ReadDir("/proc")
	var pids []int
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if b, err := os.ReadFile("/proc/" + e.Name() + "/comm"); err == nil && strings.TrimSpace(string(b)) == "OfflineAnalyzer" {
			pids = append(pids, pid)
		}
	}
	return pids
}

// analyserTicks is the CPU time (utime + stime, in clock ticks) the processes used so far.
func analyserTicks(pids []int) (n int64) {
	for _, pid := range pids {
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			continue
		}
		if f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:])); len(f) > 12 {
			u, _ := strconv.ParseInt(f[11], 10, 64)
			k, _ := strconv.ParseInt(f[12], 10, 64)
			n += u + k
		}
	}
	return n
}

// waitEngineIdle returns once Engine's analysers (none off the deck) have been idle for streamOverviewQuiet. They are
// listed again every second, so a late or restarted analyser counts too.
func waitEngineIdle(ctx context.Context) error {
	if len(engineAnalysers()) == 0 {
		return ctx.Err()
	}
	if err := sleepCtx(ctx, streamOverviewGrace); err != nil {
		return err
	}
	for quiet := time.Duration(0); quiet < streamOverviewQuiet; {
		pids := engineAnalysers()
		before := analyserCPU(pids)
		if err := sleepCtx(ctx, time.Second); err != nil {
			return err
		}
		if now := engineAnalysers(); !slices.Equal(now, pids) || analyserCPU(now)-before > analyserBusyTicks {
			quiet = 0
		} else {
			quiet += time.Second
		}
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (s *Server) enqueueStreamOverview(id int64, provider, audioPath string) {
	if s == nil || audioPath == "" || provider == rekordboxScope || provider == localProvider {
		return
	}
	s.streamOvMu.Lock()
	select {
	case <-s.closed:
		s.streamOvMu.Unlock()
		return
	default:
	}
	if s.streamOv == nil {
		var guard *resourceguard.Guard
		if s.jobs != nil {
			guard = s.jobs.p.Guard
		}
		s.streamOv = newStreamOverviewQueue(guard, streamOverviewDir, &s.streamOvWG)
	}
	q := s.streamOv
	s.streamOvMu.Unlock()
	q.enqueue(streamOverviewJob{id: id, provider: provider, path: audioPath})
}

func (s *Server) stopStreamOverview() {
	s.streamOvMu.Lock()
	q := s.streamOv
	s.streamOvMu.Unlock()
	if q != nil {
		q.close()
	}
	s.streamOvWG.Wait()
}
