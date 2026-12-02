package webui

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/prolink"
	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

func setupRbxCacheTestEnv(t *testing.T, maxBytes, minFreeBytes int64) string {
	t.Helper()
	dir := t.TempDir()

	oldDir := rbxAnalysisDir
	oldMax := rbxAnalysisMaxBytes
	oldMinFree := rbxAnalysisMinFreeBytes
	oldFreeFn := rbxAnalysisFreeBytes

	rbxAnalysisDir = dir
	rbxAnalysisMaxBytes = maxBytes
	rbxAnalysisMinFreeBytes = minFreeBytes
	rbxAnalysisFreeBytes = func(string) (uint64, bool) { return 1 << 30, true }

	rbxCache.mu.Lock()
	rbxResetCacheStateLocked(dir)
	rbxCache.seq = 0
	rbxCache.pins = nil
	rbxCache.mu.Unlock()

	t.Cleanup(func() {
		rbxAnalysisDir = oldDir
		rbxAnalysisMaxBytes = oldMax
		rbxAnalysisMinFreeBytes = oldMinFree
		rbxAnalysisFreeBytes = oldFreeFn
		rbxCache.mu.Lock()
		rbxResetCacheStateLocked(oldDir)
		rbxCache.seq = 0
		rbxCache.pins = nil
		rbxCache.mu.Unlock()
	})
	return dir
}

func makeSyntheticPerfAndBin(t *testing.T, cueMs uint32) (enginedb.Performance, []byte, []byte) {
	t.Helper()
	tr := rekordbox.Track{
		ID:          1,
		Title:       "Track",
		Artist:      "Artist",
		SampleRate:  48000,
		SampleCount: 48000 * 3,
		BPM:         120,
	}
	a := &rekordbox.Analysis{
		Beats: []rekordbox.Beat{
			{Number: 1, BPM: 120, TimeMS: 500},
			{Number: 2, BPM: 120, TimeMS: 1000},
		},
		Cues: []rekordbox.Cue{
			{HotCue: 1, TimeMS: cueMs, Color: [4]byte{0xff, 0xff, 0, 0}},
		},
		Waveforms: []rekordbox.Waveform{
			{Tag: "PWAV", EntryBytes: 1, Data: make([]byte, 400)},
		},
	}
	p, err := enginedb.EncodePerformance(tr, a)
	if err != nil {
		t.Fatalf("EncodePerformance: %v", err)
	}
	bin := rbxEncodeAnalysis(p)
	perf := rbxEncodePerf(p, 120, true)
	if len(perf) == 0 {
		t.Fatal("rbxEncodePerf returned empty")
	}
	return p, bin, perf
}

func testTrackFilesTotalBytes(dir string) int64 {
	var total int64
	entries, _ := os.ReadDir(dir)
	seen := make(map[rbxInode]bool)
	for _, e := range entries {
		if _, ok := rbxTrackFileID(e.Name()); !ok {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if ino, ok := rbxFileInode(info); ok {
			if seen[ino] {
				continue
			}
			seen[ino] = true
		}
		total += info.Size()
	}
	return total
}

type editableRbxLink struct {
	analysedRbxLink
	mu    sync.Mutex
	cueMs uint32
}

func (l *editableRbxLink) CuesExtended(uint32) ([]byte, error) {
	l.mu.Lock()
	cueMs := l.cueMs
	l.mu.Unlock()
	b := make([]byte, 0x24)
	binary.LittleEndian.PutUint32(b, uint32(len(b)))
	b[4], b[6] = 1, 1
	binary.LittleEndian.PutUint32(b[12:], cueMs)
	return b, nil
}

func (l *editableRbxLink) Analysis(id uint32, tag, file string) ([]byte, error) {
	if tag+"."+file != "PCOB.DAT" {
		return nil, nil
	}
	l.mu.Lock()
	cueMs := l.cueMs
	l.mu.Unlock()

	b := make([]byte, 24+56)
	copy(b, "PCOB")
	binary.BigEndian.PutUint32(b[4:], 24)
	binary.BigEndian.PutUint32(b[8:], uint32(len(b)))
	binary.BigEndian.PutUint32(b[12:], 1)
	binary.BigEndian.PutUint16(b[18:], 1)
	p := b[24:]
	copy(p, "PCPT")
	binary.BigEndian.PutUint32(p[4:], 28)
	binary.BigEndian.PutUint32(p[8:], 56)
	binary.BigEndian.PutUint32(p[12:], 1)
	p[28] = 1
	binary.BigEndian.PutUint32(p[32:], cueMs)
	binary.BigEndian.PutUint32(p[36:], 0xffffffff)
	out := binary.LittleEndian.AppendUint32(nil, uint32(len(b)+4))
	return append(append(out, b...), 0, 0, 0, 0), nil
}

func TestRekordboxAnalysisCacheDisjointListsProtectsLoadedAndRefreshes(t *testing.T) {
	// Start with a generous budget while seeding list 1, then tighten it to ~3 tracks
	// based on actual prefetched track size so list 2 forces LRU eviction.
	dir := setupRbxCacheTestEnv(t, 1<<20, 1<<20)

	paths := make(map[uint32]string)
	for id := uint32(1); id <= 10; id++ {
		paths[id] = fmt.Sprintf("/Users/dj/Music/track%d.flac", id)
	}
	e := newRbxEnv(t, paths)
	for id := uint32(1); id <= 10; id++ {
		if err := os.WriteFile(filepath.Join(e.share, fmt.Sprintf("track%d.flac", id)), flac48k(4096), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := &editableRbxLink{analysedRbxLink: analysedRbxLink{fakeRbxLink: fakeRbxLink{paths: paths}}, cueMs: 2000}
	dialRekordbox = func(context.Context, net.IP, byte) (rbxLink, error) { return link, nil }

	// Seed list 1 (tracks 1..5).
	list1Items := make([]any, 5)
	list1Rows := make([]prolink.RekordboxTrack, 5)
	for i := 0; i < 5; i++ {
		id := int64(i + 1)
		list1Items[i] = map[string]any{"id": id}
		list1Rows[i] = prolink.RekordboxTrack{ID: uint32(id), Title: strconv.FormatInt(id, 10)}
	}
	if !e.s.tidal.rbxPrefetch(context.Background(), "127.0.0.1", list1Rows, list1Items, 0) {
		t.Fatal("list1 prefetch reported not ready")
	}

	// Mark track 1 as loaded on deck 1, and add an associated .bin.perf + <40hex>.perf hardlink
	// + names entry for an inactive track (track 2) to verify associated-file cleanup on eviction.
	e.s.shadow = &shadowState{
		own: []deckState{
			{Net: "streaming://TIDAL/Track/1"},
		},
	}
	e.s.tidal.noteRbxLoad(1)

	hexPerf := filepath.Join(dir, fmt.Sprintf("%x.perf", sha1.Sum([]byte("track2"))))
	if rbxAnalysisReady(2) {
		perfPath := rbxAnalysisPath(2) + ".perf"
		if _, err := os.Stat(perfPath); err != nil {
			if err := os.WriteFile(perfPath, []byte("perf-data"), 0o644); err != nil {
				t.Fatal(err)
			}
			rbxSyncEntry(2)
		}
		if err := os.Link(perfPath, hexPerf); err != nil {
			t.Fatalf("link hex perf: %v", err)
		}
		rbxIndexReplay(2, paths[2], filepath.Join(e.share, "track2.flac"))
	}

	// Tighten budget to ~3 tracks + peak .tmp overhead so browsing list 2 must evict inactive list 1 tracks.
	track1Bytes, _ := rbxTrackBytesOnDisk(dir, 1)
	if track1Bytes <= 0 {
		t.Fatal("track 1 has 0 bytes on disk")
	}
	budget := track1Bytes*4 + 128
	rbxCache.mu.Lock()
	rbxAnalysisMaxBytes = budget
	rbxCache.mu.Unlock()

	// Browse disjoint list 2 (tracks 6..10).
	list2Items := make([]any, 5)
	list2Rows := make([]prolink.RekordboxTrack, 5)
	for i := 0; i < 5; i++ {
		id := int64(i + 6)
		list2Items[i] = map[string]any{"id": id}
		list2Rows[i] = prolink.RekordboxTrack{ID: uint32(id), Title: strconv.FormatInt(id, 10)}
	}
	e.s.tidal.rbxPrefetch(context.Background(), "127.0.0.1", list2Rows, list2Items, 0)

	// Loaded track 1 must still be present with its cues and analysis.
	if !rbxAnalysisReady(1) {
		t.Fatal("loaded track 1 was evicted")
	}
	b1, err := os.ReadFile(rbxAnalysisPath(1))
	if err != nil {
		t.Fatalf("read loaded track 1: %v", err)
	}
	p1 := rbxCachedPerformance(b1)
	if len(p1.Beats) == 0 || len(p1.QuickCues) == 0 {
		t.Fatalf("loaded track 1 lost analysis: beats=%d cues=%d", len(p1.Beats), len(p1.QuickCues))
	}

	// Total disk usage must stay within budget.
	if got := testTrackFilesTotalBytes(dir); got > budget {
		t.Fatalf("cache disk usage %d exceeds budget %d", got, budget)
	}
	totalMem, _ := rbxCacheStats()
	if totalMem > budget {
		t.Fatalf("cache tracked usage %d exceeds budget %d", totalMem, budget)
	}

	// Inactive track 2 from list 1 should be evicted along with its hardlink & names entry.
	if rbxAnalysisReady(2) {
		t.Fatal("inactive track 2 was not evicted")
	}
	if _, err := os.Stat(hexPerf); !os.IsNotExist(err) {
		t.Fatalf("associated hex perf %s was not removed on eviction", hexPerf)
	}

	// Evicted track 2 must regenerate analysis on demand.
	rbxAnalysisJobs.Add(1)
	e.s.tidal.rbxWriteAnalysis(2, "127.0.0.1", 2, paths[2], filepath.Join(e.share, "track2.flac"))
	if !rbxAnalysisReady(2) {
		t.Fatal("evicted track 2 failed to regenerate analysis on demand")
	}
	if !rbxAnalysisReady(1) {
		t.Fatal("loaded track 1 was evicted during on-demand regeneration")
	}

	// Subsequent refresh on track 2 with changed cue in rekordbox updates .bin and keeps .previous.
	link.mu.Lock()
	link.cueMs = 4500
	link.mu.Unlock()

	beforeRefresh, err := os.ReadFile(rbxAnalysisPath(2))
	if err != nil {
		t.Fatal(err)
	}
	e.s.tidal.rbxRefresh(context.Background(), link, "127.0.0.1", 2, 2, paths[2])

	afterRefresh, err := os.ReadFile(rbxAnalysisPath(2))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(beforeRefresh, afterRefresh) {
		t.Fatal("rbxRefresh did not update cached analysis after cue edit")
	}
	prevBytes, err := os.ReadFile(rbxAnalysisPath(2) + ".previous")
	if err != nil {
		t.Fatalf("expected .previous file after refresh: %v", err)
	}
	if !bytes.Equal(prevBytes, beforeRefresh) {
		t.Fatal(".previous does not match immediate predecessor for hook comparison")
	}
}

func TestRekordboxAnalysisCacheFreeSpaceReserveSkipsPrefetch(t *testing.T) {
	_, bin, perf := makeSyntheticPerfAndBin(t, 2000)
	dir := setupRbxCacheTestEnv(t, 1<<20, 64<<20)

	// Simulate /run having 64 MiB + 100 bytes free: enough for one small track? No, bin+perf > 100 bytes,
	// unless evicting an inactive track frees enough.
	var freeBytes uint64 = (64 << 20) - 1024
	rbxAnalysisFreeBytes = func(string) (uint64, bool) { return freeBytes, true }

	e := newRbxEnv(t, map[uint32]string{1: "/Users/dj/Music/1.flac"})
	dialRekordbox = func(context.Context, net.IP, byte) (rbxLink, error) {
		t.Fatal("rbxPrefetch dialed despite insufficient free-space reserve")
		return nil, nil
	}

	if e.s.tidal.rbxCanPrefetch() {
		t.Fatal("rbxCanPrefetch should be false when free space is below reserve")
	}
	ready := e.s.tidal.rbxPrefetch(context.Background(), "127.0.0.1",
		[]prolink.RekordboxTrack{{ID: 1, Title: "1"}},
		[]any{map[string]any{"id": int64(1)}}, 0)
	if ready {
		t.Fatal("rbxPrefetch should not report ready when skipped")
	}

	// Now suppose track 10 was already cached and free space is just below reserve,
	// so evicting track 10 frees enough space for track 11.
	freeBytes = 1 << 30
	if !rbxPublishBundle(10, rbxAnalysisPath(10), bin, perf, nil, nil, nil) {
		t.Fatal("failed to publish track 10")
	}
	track10Size := int64(len(bin) + len(perf))
	freeBytes = uint64((64 << 20) - 512)
	if !e.s.tidal.rbxCanPrefetch() {
		t.Fatalf("rbxCanPrefetch should be true when evicting inactive track (%d bytes) restores reserve", track10Size)
	}

	// Reserve space for a smaller track 11 should evict track 10 and succeed.
	small := make([]byte, 256)
	if !rbxPublishBundle(11, rbxAnalysisPath(11), small, nil, nil, nil, nil) {
		t.Fatal("expected rbxPublishBundle to evict inactive track 10 and succeed")
	}
	if _, err := os.Stat(rbxAnalysisPath(10)); !os.IsNotExist(err) {
		t.Fatal("expected track 10 to be evicted to satisfy free-space reserve")
	}
	_ = dir
}

func TestRekordboxAnalysisCacheRestartReconcile(t *testing.T) {
	_, bin, perf := makeSyntheticPerfAndBin(t, 2000)
	perTrack := int64(len(bin) + len(perf))
	budget := perTrack * 2

	dir := setupRbxCacheTestEnv(t, budget, 1<<20)

	// Write 3 tracks + a hardlinked <40hex>.perf + a stale .tmp + rowmap + build stamp.
	for i := int64(1); i <= 3; i++ {
		out := rbxAnalysisPath(i)
		if !rbxWriteCache(out, bin) || savePerf(out, perf) != nil {
			t.Fatalf("seed track %d failed", i)
		}
		mt := time.Unix(1700000000+i*10, 0)
		_ = os.Chtimes(out, mt, mt)
		_ = os.Chtimes(out+".perf", mt, mt)
	}
	if err := os.Link(rbxAnalysisPath(1)+".perf", filepath.Join(dir, fmt.Sprintf("%040x.perf", 1))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "99.bin.tmp"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rowmap"), []byte("1\t1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "build"), []byte("v5.3.0.5-test"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Simulate same-build restart by clearing in-memory cache state.
	rbxCache.mu.Lock()
	rbxResetCacheStateLocked("")
	rbxCache.mu.Unlock()

	DropStaleRekordboxAnalysis("v5.3.0.5-test")

	if _, err := os.Stat(filepath.Join(dir, "99.bin.tmp")); !os.IsNotExist(err) {
		t.Fatal("expected stale .tmp to be removed on reconcile")
	}
	if _, err := os.Stat(filepath.Join(dir, "rowmap")); err != nil {
		t.Fatalf("rowmap must be preserved: %v", err)
	}
	if got := testTrackFilesTotalBytes(dir); got > budget {
		t.Fatalf("after restart reconcile, disk usage %d exceeds budget %d", got, budget)
	}
	if rbxAnalysisReady(1) {
		t.Fatal("oldest track 1 should have been evicted on restart reconcile")
	}
	if !rbxAnalysisReady(2) || !rbxAnalysisReady(3) {
		t.Fatal("newer tracks 2 and 3 should be retained on restart reconcile")
	}
}

func TestRekordboxAnalysisCacheInFlightPinProtected(t *testing.T) {
	_, bin, perf := makeSyntheticPerfAndBin(t, 2000)
	perTrack := int64(len(bin) + len(perf))
	tempPeak := int64(len(bin))
	if int64(len(perf)) > tempPeak {
		tempPeak = int64(len(perf))
	}
	budget := perTrack*2 + tempPeak + 256
	setupRbxCacheTestEnv(t, budget, 1<<20)

	unpin1 := rbxPin(1)
	if !rbxPublishBundle(1, rbxAnalysisPath(1), bin, perf, nil, nil, nil) {
		t.Fatal("publish track 1 failed")
	}
	if !rbxPublishBundle(2, rbxAnalysisPath(2), bin, perf, nil, nil, nil) {
		t.Fatal("publish track 2 failed")
	}
	// Publishing track 3 must evict track 2 (unpinned), not track 1 (pinned).
	if !rbxPublishBundle(3, rbxAnalysisPath(3), bin, perf, nil, nil, nil) {
		t.Fatal("publish track 3 failed")
	}
	if !rbxAnalysisReady(1) {
		t.Fatal("pinned track 1 was evicted")
	}
	if rbxAnalysisReady(2) {
		t.Fatal("unpinned track 2 should have been evicted")
	}
	unpin1()
}

func TestRekordboxAnalysisCacheConcurrentReserveAccounting(t *testing.T) {
	setupRbxCacheTestEnv(t, 2000, 1<<20)

	reserved1, ok := rbxReserveSpace(1, 1000, 200, nil)
	if !ok {
		t.Fatal("first reservation should succeed")
	}
	if _, ok := rbxReserveSpace(2, 1000, 200, nil); ok {
		t.Fatal("second concurrent reservation should fail when in-flight reserved + peakNeed exceeds budget")
	}
	e := newRbxEnv(t, map[uint32]string{1: "/Users/dj/Music/1.flac"})
	if !e.s.tidal.rbxCanPrefetch() {
		t.Fatal("rbxCanPrefetch should still be true while reserved < budget")
	}
	reserved3, ok := rbxReserveSpace(3, 800, 0, nil)
	if !ok {
		t.Fatal("third reservation fitting remaining budget should succeed")
	}
	if e.s.tidal.rbxCanPrefetch() {
		t.Fatal("rbxCanPrefetch should be false when in-flight reserved reaches budget")
	}

	rbxFinishReserve(3, reserved3)
	rbxFinishReserve(1, reserved1)

	reserved2, ok := rbxReserveSpace(2, 1000, 200, nil)
	if !ok {
		t.Fatal("reservation should succeed after prior reservations finish")
	}
	rbxFinishReserve(2, reserved2)
}

func TestRekordboxAnalysisCacheRefreshRelinksHexPerf(t *testing.T) {
	_, bin, perf := makeSyntheticPerfAndBin(t, 2000)
	perTrack := int64(len(bin) + len(perf))
	tempPeak := int64(len(bin))
	if int64(len(perf)) > tempPeak {
		tempPeak = int64(len(perf))
	}
	budget := perTrack + tempPeak + 256
	dir := setupRbxCacheTestEnv(t, budget, 1<<20)

	if !rbxPublishBundle(1, rbxAnalysisPath(1), bin, perf, nil, nil, nil) {
		t.Fatal("publish track 1 failed")
	}
	hexPath := filepath.Join(dir, fmt.Sprintf("%040x.perf", 1))
	if err := os.Link(rbxAnalysisPath(1)+".perf", hexPath); err != nil {
		t.Fatal(err)
	}

	// Simulate grid refresh overwriting <id>.bin.perf with a new inode.
	if !rbxPublishBundle(1, rbxAnalysisPath(1), nil, perf, nil, nil, nil) {
		t.Fatal("refresh track 1 perf failed")
	}
	perfInfo, err := os.Stat(rbxAnalysisPath(1) + ".perf")
	if err != nil {
		t.Fatal(err)
	}
	hexInfo, err := os.Stat(hexPath)
	if err != nil {
		t.Fatalf("expected %s to still exist after refresh: %v", hexPath, err)
	}
	if !os.SameFile(perfInfo, hexInfo) {
		t.Fatal("expected <40hex>.perf to be relinked to refreshed <id>.bin.perf inode")
	}

	// Evicting track 1 must now unlink <40hex>.perf as well.
	if !rbxPublishBundle(2, rbxAnalysisPath(2), bin, perf, nil, nil, nil) {
		t.Fatal("publish track 2 failed")
	}
	if _, err := os.Stat(hexPath); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be unlinked when track 1 was evicted, got err=%v", hexPath, err)
	}
}
