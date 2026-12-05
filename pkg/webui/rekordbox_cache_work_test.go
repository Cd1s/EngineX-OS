package webui

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestRekordboxCacheWritesBelowBudgetDoNotRescan(t *testing.T) {
	oldDir, oldScan := rbxAnalysisDir, rbxScanCache
	defer func() { rbxAnalysisDir, rbxScanCache = oldDir, oldScan }()
	for _, n := range []int{8, 16} {
		rbxAnalysisDir = t.TempDir()
		scans := 0
		rbxScanCache = func(dir string) ([]*rbxCacheGroup, int64) {
			scans++
			return oldScan(dir)
		}
		for i := 1; i <= n; i++ {
			if !rbxWriteCache(filepath.Join(rbxAnalysisDir, fmt.Sprintf("%d.cover", i)), []byte("cover")) {
				t.Fatal("cache write failed")
			}
		}
		if scans != 1 {
			t.Errorf("%d writes called the scanner %d times, want one", n, scans)
		}
	}
}

func TestRekordboxPlaybackTouchDoesNotWaitForPublisher(t *testing.T) {
	done := make(chan struct{})
	rbxCacheMu.Lock()
	go func() { rbxTouchAnalysis(1); close(done) }()
	defer func() {
		rbxCacheMu.Unlock()
		<-done
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Error("playback touch is blocked by cache publisher")
	}
}
