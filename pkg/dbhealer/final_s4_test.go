package dbhealer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

func finalS4Read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func finalS4Write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestFinalS4ManifestReadFailure(t *testing.T) {
	m, db := seedVerifiedS4Library(t, 30, 4)
	meta := snapshotMetaPath(m)
	original := finalS4Read(t, meta)
	editS4DB(t, db, "UPDATE Track SET title='new title' WHERE id=1")
	if err := os.Remove(meta); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(meta, 0700); err != nil { // read yields EISDIR
		t.Fatal(err)
	}
	_, _ = HealMountDataOnly(m, 0)
	if err := os.Remove(meta); err != nil {
		t.Fatal(err)
	}
	finalS4Write(t, meta, original)
	if _, _, err := verifySnapshot(m); err != nil {
		t.Fatalf("last committed generation unavailable after manifest read failure: %v", err)
	}
}

func TestFinalS4ResumePreservesMigratedLive(t *testing.T) {
	m, db := seedVerifiedS4Library(t, 30, 4)
	generation, _, err := verifySnapshot(m)
	if err != nil {
		t.Fatal(err)
	}
	finalS4Write(t, filepath.Join(filepath.Dir(db), ".m.db.restore.tmp"), finalS4Read(t, generation))
	// A desktop on another computer completes a migration before the next mount.
	editS4DB(t, db, "UPDATE Information SET schemaVersionMajor=4")
	r, healErr := HealMountDataOnly(m, 0)
	conn, err := Open(db, true)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var major int
	if err := conn.QueryRow("SELECT schemaVersionMajor FROM Information").Scan(&major); err != nil {
		t.Fatal(err)
	}
	if major != 4 {
		t.Fatalf("intact same-UUID schema 4 replaced: major=%d, restored=%v, err=%v", major, r.RestoredFromBackup, healErr)
	}
}

func TestFinalS4DeletionRecovery(t *testing.T) {
	for _, mode := range []string{"insufficient_space", "current_generation_unavailable"} {
		t.Run(mode, func(t *testing.T) {
			m, db := seedVerifiedS4Library(t, 30, 4)
			editS4DB(t, db, "DELETE FROM PlaylistEntity", "DELETE FROM Playlist", "DELETE FROM Track WHERE id>5")
			for id := 6; id <= 30; id++ {
				if err := os.Remove(filepath.Join(m, "Music", fmt.Sprintf("track-%02d.mp3", id))); err != nil {
					t.Fatal(err)
				}
			}
			old := statfsFreeBytesFn
			defer func() { statfsFreeBytesFn = old }()
			if mode == "insufficient_space" {
				statfsFreeBytesFn = func(string) (uint64, error) { return 0, nil }
			}
			if r, err := HealMountDataOnly(m, 0); err != nil || !r.Healthy {
				t.Fatalf("removal: healthy=%v err=%v", r.Healthy, err)
			}
			statfsFreeBytesFn = old
			if n, p, _ := queryCounts(t, db); n != 5 || p != 0 {
				t.Fatalf("removal was not accepted: %d/%d", n, p)
			}
			if mode == "current_generation_unavailable" {
				newest, meta, err := verifySnapshot(m)
				if err != nil || meta.Tracks != 5 {
					t.Fatalf("current generation: tracks=%d err=%v", meta.Tracks, err)
				}
				if err := os.Remove(newest); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Truncate(db, 0); err != nil {
				t.Fatal(err)
			}
			r, err := HealMountDataOnly(m, 0)
			if err == nil && r.RestoredFromBackup {
				if n, p, _ := queryCounts(t, db); n != 5 || p != 0 {
					t.Fatalf("accepted 5/0, automatically restored %d/%d with deleted audio", n, p)
				}
			}
			if err == nil || !errors.Is(err, errAutoRestoreBlockedByDeletion) {
				t.Fatalf("expected explicit manual-recovery choice error after confirmed deletion, got r=%+v err=%v", r, err)
			}
		})
	}
}

func TestFinalS4FirstQuarantineSyncsMountRoot(t *testing.T) {
	m, db := seedPopulatedS4Mount(t, 30, 4)
	history := filepath.Join(filepath.Dir(db), "hm.db")
	finalS4Write(t, history, []byte("broken history"))
	finalS4Write(t, history+"-journal", []byte("history journal"))
	old := syncDirFn
	defer func() { syncDirFn = old }()
	rootBarrier := false
	syncDirFn = func(path string) error {
		if filepath.Clean(path) == filepath.Clean(m) {
			rootBarrier = true
			return syscall.EIO
		}
		return old(path)
	}
	_, _ = HealMountDataOnly(m, 0)
	_, he := os.Stat(history)
	_, je := os.Stat(history + "-journal")
	if !rootBarrier || he != nil || je != nil {
		t.Fatalf("first quarantine: root sync attempted=%v, live history present=%v, journal present=%v", rootBarrier, he == nil, je == nil)
	}
}

func TestFinalS4SidecarDBDirSyncBeforeRemoval(t *testing.T) {
	m, db := seedVerifiedS4Library(t, 30, 4)
	dir := filepath.Dir(db)
	history := filepath.Join(dir, "hm.db")
	finalS4Write(t, history, []byte("broken history"))
	finalS4Write(t, history+"-journal", []byte("history journal"))
	old := syncDirFn
	defer func() { syncDirFn = old }()
	syncDirFn = func(p string) error {
		if p == dir {
			return syscall.EIO
		}
		return old(p)
	}
	_, err := HealMountDataOnly(m, 0)
	_, he := os.Stat(history)
	_, je := os.Stat(history + "-journal")
	if err == nil || he != nil || je != nil {
		t.Fatalf("DB directory sync fault: error=%v, live history present=%v, journal present=%v", err != nil, he == nil, je == nil)
	}
}

func TestFinalS4PendingRestoreSurvivesManifestReadError(t *testing.T) {
	m, live := seedVerifiedS4Library(t, 30, 4)
	generation, _, err := verifySnapshot(m)
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(filepath.Dir(live), ".m.db.restore.tmp")
	finalS4Write(t, tmp, finalS4Read(t, generation))
	meta := snapshotMetaPath(m)
	if err := os.Rename(meta, meta+".hold"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(meta, 0700); err != nil {
		t.Fatal(err)
	}
	_, _, err = finishInterruptedRestore(context.Background(), m, live)
	if _, stErr := os.Stat(tmp); err == nil || stErr != nil {
		t.Fatalf("unreadable manifest during restart: error=%v, verified stage still present=%v", err != nil, stErr == nil)
	}
}

func TestFinalS4RestorePendingReconcilesMarkersOnRestart(t *testing.T) {
	m, live := seedVerifiedS4Library(t, 24, 4)
	_, meta, err := verifySnapshot(m)
	if err != nil {
		t.Fatal(err)
	}
	dbDir := filepath.Dir(live)
	stampPath := filepath.Join(dbDir, mp3GridStampFile)
	cursorPath := filepath.Join(dbDir, mp3GridCursorFile)
	finalS4Write(t, stampPath, []byte("v1 candidates=1 corrected=0 unchanged=1 skipped=0\n"))
	finalS4Write(t, cursorPath, []byte("v1 last_id=5 candidates=1 corrected=0 unchanged=1 skipped=0\n"))
	if err := saveRestorePending(m, dbRestorePending{
		Version: 1,
		Target:  meta,
	}); err != nil {
		t.Fatal(err)
	}
	_, completed, err := finishInterruptedRestore(context.Background(), m, live)
	if err != nil || !completed {
		t.Fatalf("expected pending restore marker reconciliation to complete: completed=%v err=%v", completed, err)
	}
	if _, err := os.Stat(stampPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale mp3 grid stamp remained: %v", err)
	}
	if _, err := os.Stat(cursorPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale mp3 grid cursor remained: %v", err)
	}
	if _, err := os.Stat(restorePendingPath(m)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("restore.pending remained after completion: %v", err)
	}
}

func TestFinalS4SnapshotRestoreRespectsR13VolumeLock(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("volume lock is Linux only")
	}
	m, live := seedVerifiedS4Library(t, 24, 4)
	if err := os.Remove(live); err != nil {
		t.Fatal(err)
	}
	prev := HealLockWait
	HealLockWait = 120 * time.Millisecond
	defer func() { HealLockWait = prev }()
	unlock, err := rbstate.LockVolume(m, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = HealMountDataOnly(m, 0)
	unlock()
	if !errors.Is(err, rbstate.ErrLocked) {
		t.Fatalf("missing-m.db restore under held volume lock: err=%v, want rbstate.ErrLocked", err)
	}
	if _, stErr := os.Stat(live); !errors.Is(stErr, os.ErrNotExist) {
		t.Fatalf("refused missing-m.db restore created live m.db: %v", stErr)
	}

	// Once lock is released, missing m.db recovers cleanly and opens with integrity ok.
	r, err := HealMountDataOnly(m, 0)
	if err != nil || !r.Healthy || !r.RestoredFromBackup {
		t.Fatalf("missing-m.db restore with free lock: r=%+v err=%v", r, err)
	}
	db, err := sql.Open("sqlite", live)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var chk string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&chk); err != nil || !strings.EqualFold(chk, "ok") {
		t.Fatalf("restored m.db integrity=%q err=%v", chk, err)
	}
}
