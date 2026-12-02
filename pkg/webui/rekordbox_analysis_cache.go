package webui

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

var (
	// rbxAnalysisMaxBytes bounds the total size of cached rekordbox analysis,
	// replay, source-fingerprint, previous-analysis, and cover files under rbxAnalysisDir.
	rbxAnalysisMaxBytes int64 = 32 << 20

	// rbxAnalysisMinFreeBytes reserves free space on /run for other services.
	rbxAnalysisMinFreeBytes int64 = 64 << 20

	// rbxAnalysisFreeBytes reports available bytes on the filesystem backing dir.
	rbxAnalysisFreeBytes = defaultRbxAnalysisFreeBytes
)

func defaultRbxAnalysisFreeBytes(dir string) (uint64, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		if err := syscall.Statfs(filepath.Dir(dir), &st); err != nil {
			return 0, false
		}
	}
	if st.Bsize <= 0 {
		return 0, false
	}
	return uint64(st.Bavail) * uint64(st.Bsize), true
}

type rbxCacheEntry struct {
	id       int64
	bytes    int64
	lastUsed int64
}

var rbxCache struct {
	mu       sync.Mutex
	dir      string
	seq      int64
	total    int64
	reserved int64
	entries  map[int64]*rbxCacheEntry
	pins     map[int64]int
}

func rbxPin(id int64) func() {
	if id <= 0 {
		return func() {}
	}
	rbxCache.mu.Lock()
	if rbxCache.pins == nil {
		rbxCache.pins = make(map[int64]int)
	}
	rbxCache.pins[id]++
	rbxCache.mu.Unlock()
	return func() {
		rbxCache.mu.Lock()
		if n := rbxCache.pins[id]; n <= 1 {
			delete(rbxCache.pins, id)
		} else {
			rbxCache.pins[id] = n - 1
		}
		rbxCache.mu.Unlock()
	}
}

func rbxResetCacheStateLocked(dir string) {
	rbxCache.dir = filepath.Clean(dir)
	rbxCache.total = 0
	rbxCache.reserved = 0
	rbxCache.entries = make(map[int64]*rbxCacheEntry)
}

func rbxEnsureReconciledLocked() {
	clean := filepath.Clean(rbxAnalysisDir)
	if rbxCache.entries != nil && rbxCache.dir == clean {
		return
	}
	rbxReconcileLocked()
}

func rbxTrackFileID(name string) (int64, bool) {
	for _, suffix := range []string{".bin.previous", ".bin.source", ".bin.perf", ".bin", ".cover"} {
		if base, ok := strings.CutSuffix(name, suffix); ok {
			id, err := strconv.ParseInt(base, 10, 64)
			return id, err == nil && id > 0
		}
	}
	return 0, false
}

func rbxIsHexPerf(name string) bool {
	hex, ok := strings.CutSuffix(name, ".perf")
	if !ok || len(hex) != 40 {
		return false
	}
	for i := 0; i < len(hex); i++ {
		c := hex[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

type rbxInode struct {
	dev uint64
	ino uint64
}

func rbxFileInode(info os.FileInfo) (rbxInode, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return rbxInode{}, false
	}
	return rbxInode{dev: uint64(st.Dev), ino: uint64(st.Ino)}, true
}

func rbxTrackBytesOnDisk(dir string, id int64) (total int64, newest int64) {
	prefix := strconv.FormatInt(id, 10)
	for _, suffix := range []string{".bin", ".bin.perf", ".bin.source", ".bin.previous", ".cover"} {
		info, err := os.Stat(filepath.Join(dir, prefix+suffix))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		total += info.Size()
		if mt := info.ModTime().UnixNano(); mt > newest {
			newest = mt
		}
	}
	return total, newest
}

// rbxReconcileLocked scans rbxAnalysisDir to rebuild per-track sizes and LRU order
// after a same-build restart or directory switch.
func rbxReconcileLocked() {
	dir := filepath.Clean(rbxAnalysisDir)
	rbxResetCacheStateLocked(dir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	seenInodes := make(map[rbxInode]bool)
	var maxMod int64

	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".tmp") {
			_ = os.Remove(filepath.Join(dir, name))
			continue
		}
		id, ok := rbxTrackFileID(name)
		if !ok {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if ino, hasIno := rbxFileInode(info); hasIno {
			if seenInodes[ino] {
				continue
			}
			seenInodes[ino] = true
		}
		entry := rbxCache.entries[id]
		if entry == nil {
			entry = &rbxCacheEntry{id: id}
			rbxCache.entries[id] = entry
		}
		entry.bytes += info.Size()
		rbxCache.total += info.Size()
		if mt := info.ModTime().UnixNano(); mt > entry.lastUsed {
			entry.lastUsed = mt
		}
		if entry.lastUsed > maxMod {
			maxMod = entry.lastUsed
		}
	}

	if maxMod > rbxCache.seq {
		rbxCache.seq = maxMod
	}
}

func rbxTouch(id int64) {
	if id <= 0 {
		return
	}
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()
	rbxTouchLocked(id)
}

func rbxTouchLocked(id int64) {
	if entry := rbxCache.entries[id]; entry != nil {
		rbxCache.seq++
		entry.lastUsed = rbxCache.seq
	}
}

func rbxSyncEntry(id int64) {
	if id <= 0 {
		return
	}
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()
	rbxSyncEntryLocked(id)
}

func rbxSyncEntryLocked(id int64) {
	total, newest := rbxTrackBytesOnDisk(rbxCache.dir, id)
	old := rbxCache.entries[id]
	if old != nil {
		rbxCache.total -= old.bytes
	}
	if total <= 0 {
		delete(rbxCache.entries, id)
		return
	}
	rbxCache.seq++
	if newest > rbxCache.seq {
		rbxCache.seq = newest
	}
	if old == nil {
		old = &rbxCacheEntry{id: id}
		rbxCache.entries[id] = old
	}
	old.bytes = total
	old.lastUsed = rbxCache.seq
	rbxCache.total += total
}

func rbxRemoveNamesForTrack(dir string, id int64) {
	rbxReplayIndexMu.Lock()
	defer rbxReplayIndexMu.Unlock()
	namesDir := filepath.Join(dir, "names")
	sizes, err := os.ReadDir(namesDir)
	if err != nil {
		return
	}
	want := []byte(strconv.FormatInt(id, 10))
	for _, s := range sizes {
		if !s.IsDir() {
			continue
		}
		sub := filepath.Join(namesDir, s.Name())
		files, err := os.ReadDir(sub)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			p := filepath.Join(sub, f.Name())
			b, err := os.ReadFile(p)
			if err == nil && bytes.Equal(bytes.TrimSpace(b), want) {
				_ = os.Remove(p)
			}
		}
		_ = os.Remove(sub) // removes sub only when empty
	}
}

func rbxHexPerfLinks(dir, perfPath string) []string {
	perfInfo, err := os.Stat(perfPath)
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var links []string
	for _, e := range entries {
		if !rbxIsHexPerf(e.Name()) {
			continue
		}
		if fi, err := e.Info(); err == nil && os.SameFile(perfInfo, fi) {
			links = append(links, filepath.Join(dir, e.Name()))
		}
	}
	return links
}

func rbxEvictTrackLocked(id int64) int64 {
	dir := rbxCache.dir
	prefix := strconv.FormatInt(id, 10)

	// Unlink any <40hex>.perf hardlink sharing the inode of <id>.bin.perf so
	// tmpfs actually frees the underlying data pages.
	for _, p := range rbxHexPerfLinks(dir, filepath.Join(dir, prefix+".bin.perf")) {
		_ = os.Remove(p)
	}

	for _, suffix := range []string{".bin", ".bin.perf", ".bin.source", ".bin.previous", ".cover", ".bin.tmp", ".bin.perf.tmp", ".bin.source.tmp", ".bin.previous.tmp", ".cover.tmp"} {
		_ = os.Remove(filepath.Join(dir, prefix+suffix))
	}
	rbxRemoveNamesForTrack(dir, id)

	entry := rbxCache.entries[id]
	if entry == nil {
		return 0
	}
	freed := entry.bytes
	rbxCache.total -= freed
	delete(rbxCache.entries, id)
	return freed
}

func rbxEvictableVictimsLocked(excludeID int64, protect map[int64]bool) []*rbxCacheEntry {
	var victims []*rbxCacheEntry
	for id, e := range rbxCache.entries {
		if id == excludeID || rbxCache.pins[id] > 0 || protect[id] {
			continue
		}
		victims = append(victims, e)
	}
	sort.Slice(victims, func(i, j int) bool {
		if victims[i].lastUsed != victims[j].lastUsed {
			return victims[i].lastUsed < victims[j].lastUsed
		}
		return victims[i].id < victims[j].id
	})
	return victims
}

// rbxReserveSpace ensures there is enough cache budget and free /run space for
// writing incomingBytes (final size of id's files) plus tempBytes (peak .tmp overhead),
// evicting least-recently-used inactive tracks if needed. On success it records
// the reserved bytes in rbxCache.reserved; callers must pair it with rbxFinishReserve.
func rbxReserveSpace(id, incomingBytes, tempBytes int64, protect map[int64]bool) (int64, bool) {
	if rbxAnalysisMaxBytes <= 0 {
		return 0, false
	}
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()

	var existing int64
	if e := rbxCache.entries[id]; e != nil {
		existing = e.bytes
	}
	delta := incomingBytes - existing
	if delta < 0 {
		delta = 0
	}
	peakNeed := delta + tempBytes

	fitsCache := func() bool {
		return rbxCache.total+rbxCache.reserved+peakNeed <= rbxAnalysisMaxBytes
	}

	freeBytes, hasFree := rbxAnalysisFreeBytes(rbxCache.dir)
	var freedTotal int64
	fitsFree := func() bool {
		if !hasFree || rbxAnalysisMinFreeBytes <= 0 {
			return true
		}
		return freeBytes+uint64(freedTotal) >= uint64(rbxAnalysisMinFreeBytes)+uint64(rbxCache.reserved)+uint64(peakNeed)
	}

	if fitsCache() && fitsFree() {
		rbxCache.reserved += peakNeed
		rbxTouchLocked(id)
		return peakNeed, true
	}

	victims := rbxEvictableVictimsLocked(id, protect)
	for _, v := range victims {
		if fitsCache() && fitsFree() {
			break
		}
		freedTotal += rbxEvictTrackLocked(v.id)
	}

	if !fitsCache() || !fitsFree() {
		return 0, false
	}
	rbxCache.reserved += peakNeed
	rbxTouchLocked(id)
	return peakNeed, true
}

func rbxFinishReserve(id, reserved int64) {
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()
	rbxCache.reserved -= reserved
	if rbxCache.reserved < 0 {
		rbxCache.reserved = 0
	}
	if id > 0 {
		rbxSyncEntryLocked(id)
	}
}

// rbxEnforceBudget reconciles and trims inactive cached tracks to fit within
// rbxAnalysisMaxBytes and rbxAnalysisMinFreeBytes (used on same-build restart).
func rbxEnforceBudget(protect map[int64]bool) {
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxReconcileLocked()

	freeBytes, hasFree := rbxAnalysisFreeBytes(rbxCache.dir)
	var freedTotal int64
	overBudget := func() bool {
		if rbxAnalysisMaxBytes > 0 && rbxCache.total > rbxAnalysisMaxBytes {
			return true
		}
		if hasFree && rbxAnalysisMinFreeBytes > 0 {
			return freeBytes+uint64(freedTotal) < uint64(rbxAnalysisMinFreeBytes)
		}
		return false
	}
	if !overBudget() {
		return
	}
	for _, v := range rbxEvictableVictimsLocked(0, protect) {
		if !overBudget() {
			break
		}
		freedTotal += rbxEvictTrackLocked(v.id)
	}
}

// rbxCanPrefetch reports whether speculative prefetching has budget and free-space
// headroom (either directly or by evicting inactive tracks).
func (g *tidalGateway) rbxCanPrefetch() bool {
	if rbxAnalysisMaxBytes <= 0 {
		return false
	}
	protect := g.rbxLoadedIDs()
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()

	var protectedOrPinned, evictable int64
	for id, e := range rbxCache.entries {
		if rbxCache.pins[id] > 0 || protect[id] {
			protectedOrPinned += e.bytes
		} else {
			evictable += e.bytes
		}
	}
	if protectedOrPinned+rbxCache.reserved >= rbxAnalysisMaxBytes {
		return false
	}
	if freeBytes, ok := rbxAnalysisFreeBytes(rbxCache.dir); ok && rbxAnalysisMinFreeBytes > 0 {
		if freeBytes+uint64(evictable) <= uint64(rbxAnalysisMinFreeBytes)+uint64(rbxCache.reserved) {
			return false
		}
	}
	return true
}

func rbxPublishCover(out string, staged []byte, protect map[int64]bool) bool {
	id, ok := rbxTrackFileID(filepath.Base(out))
	if !ok {
		return false
	}
	var existingCover int64
	if info, err := os.Stat(out); err == nil && info.Mode().IsRegular() {
		existingCover = info.Size()
	}
	rbxCache.mu.Lock()
	rbxEnsureReconciledLocked()
	var currentTrack int64
	if e := rbxCache.entries[id]; e != nil {
		currentTrack = e.bytes
	}
	rbxCache.mu.Unlock()

	newTotal := currentTrack - existingCover + int64(len(staged))
	if newTotal < int64(len(staged)) {
		newTotal = int64(len(staged))
	}
	reserved, ok := rbxReserveSpace(id, newTotal, int64(len(staged)), protect)
	if !ok {
		return false
	}
	defer rbxFinishReserve(id, reserved)
	if os.MkdirAll(rbxAnalysisDir, 0o755) != nil {
		return false
	}
	return rbxWriteCache(out, staged)
}

func rbxTrackIDFromPath(out string) (int64, bool) {
	if filepath.Clean(filepath.Dir(out)) != filepath.Clean(rbxAnalysisDir) {
		return 0, false
	}
	return rbxTrackFileID(filepath.Base(out))
}

func rbxIsInCacheDir(p string) bool {
	return filepath.Clean(filepath.Dir(p)) == filepath.Clean(rbxAnalysisDir)
}

func rbxCacheStats() (totalBytes int64, count int) {
	rbxCache.mu.Lock()
	defer rbxCache.mu.Unlock()
	rbxEnsureReconciledLocked()
	return rbxCache.total, len(rbxCache.entries)
}

// rbxPublishBundle reserves cache budget and /run free space for the track's
// files, writes them atomically, and updates the in-memory cache accounting.
func rbxPublishBundle(id int64, out string, bin, perf, source, previous []byte, protect map[int64]bool) bool {
	if id > 0 {
		defer rbxPin(id)()
	}
	if id > 0 && rbxIsInCacheDir(out) {
		dir := filepath.Dir(out)
		prefix := strconv.FormatInt(id, 10)
		var newTotal, tempBytes int64
		updates := map[string][]byte{
			".bin":          bin,
			".bin.perf":     perf,
			".bin.source":   source,
			".bin.previous": previous,
		}
		for _, suffix := range []string{".bin", ".bin.perf", ".bin.source", ".bin.previous", ".cover"} {
			if data := updates[suffix]; len(data) > 0 {
				n := int64(len(data))
				newTotal += n
				if n > tempBytes {
					tempBytes = n
				}
			} else if info, err := os.Stat(filepath.Join(dir, prefix+suffix)); err == nil && info.Mode().IsRegular() {
				newTotal += info.Size()
			}
		}
		reserved, ok := rbxReserveSpace(id, newTotal, tempBytes, protect)
		if !ok {
			return false
		}
		defer rbxFinishReserve(id, reserved)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return false
	}
	if len(previous) > 0 && !rbxWriteCache(out+".previous", previous) {
		return false
	}
	if len(perf) > 0 {
		perfPath := out + ".perf"
		oldHexLinks := rbxHexPerfLinks(filepath.Dir(out), perfPath)
		if err := savePerf(out, perf); err != nil {
			return false
		}
		for _, hexPath := range oldHexLinks {
			_ = os.Remove(hexPath)
			_ = os.Link(perfPath, hexPath)
		}
	}
	if len(bin) > 0 && !rbxWriteCache(out, bin) {
		return false
	}
	if len(source) > 0 && !rbxWriteCache(out+".source", source) {
		return false
	}
	return true
}
