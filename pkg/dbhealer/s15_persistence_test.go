package dbhealer

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/testlibrary"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

func seedStrippedDesktop500Library(t *testing.T) (dbPath, mount string) {
	t.Helper()
	dbPath, mount, db := testlibrary.Create(t)
	var localUUID string
	if err := db.QueryRow(`SELECT COALESCE(uuid,'') FROM Information LIMIT 1`).Scan(&localUUID); err != nil {
		t.Fatal(err)
	}
	if localUUID == "" {
		localUUID = "s15-local-drive-uuid"
		if _, err := db.Exec(`UPDATE Information SET uuid=?`, localUUID); err != nil {
			t.Fatal(err)
		}
	}

	// Create 3 local tracks on disk.
	for i := 1; i <= 3; i++ {
		rel := filepath.ToSlash(filepath.Join("..", "Music", fmt.Sprintf("track-%d.mp3", i)))
		full := filepath.Join(mount, "Engine Library", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("audio"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(
			`INSERT INTO Track(id,path,filename,fileBytes,isAnalyzed) VALUES(?,?,?,?,0)`,
			i, rel, filepath.Base(rel), 5,
		); err != nil {
			t.Fatal(err)
		}
	}

	// Simulate an Engine DJ Desktop 5.0.0 Sync Manager export (t/70166, schema
	// 3.0.2) where every exported Playlist row had both isPersisted and
	// isExplicitlyExported stripped to 0 while the folder tree and local
	// PlaylistEntity track memberships remained intact.
	stmts := []string{
		// 1-4: 5.0.0-stripped nested hierarchy (MASTER > DEEP APERO > DEEP 1 > DEEP 1/2025).
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(1,'MASTER',0,0,5,1700000000,0)`,
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(2,'DEEP APERO',1,0,0,1700000000,0)`,
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(3,'DEEP 1',2,0,0,1700000000,0)`,
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(4,'DEEP 1/2025',3,0,0,1700000000,0)`,
		// 5-6: Legitimately deleted empty folder + empty child (0/0, zero tracks) -> must stay 0/0.
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(5,'Deleted Folder',0,0,7,1700000000,0)`,
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(6,'Deleted Empty List',5,0,0,1700000000,0)`,
		// 7: Foreign-drive stub playlist (0/0, entities reference another drive UUID) -> must stay 0/0.
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(7,'Foreign Drive Stub',0,0,8,1700000000,0)`,
		// 8: Orphan-entity tombstone (0/0, entity points to nonexistent Track 999) -> must stay 0/0.
		`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(8,'Orphan Entity Tombstone',0,0,0,1700000000,0)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}

	// Populate PlaylistEntity rows, including NULL and dangling listId rows to
	// ensure the active repair query skips them cleanly without aborting.
	if _, err := db.Exec(`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(1,4,1,?,2,0),(2,4,2,?,0,0)`, localUUID, localUUID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(3,7,1,'other-drive-uuid',0,0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(4,8,999,?,0,0)`, localUUID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(5,NULL,3,?,0,0)`, localUUID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF; INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(6,9999,3,?,0,0); PRAGMA foreign_keys=ON;`, localUUID); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return dbPath, mount
}

func assertPlaylistFlags(t *testing.T, dbPath string, want map[int64][2]int, wantPersistedCount int) {
	t.Helper()
	checkDB, err := Open(dbPath, true)
	if err != nil {
		t.Fatal(err)
	}
	defer checkDB.Close()

	for id, exp := range want {
		var p, e int
		if err := checkDB.QueryRow(`SELECT COALESCE(isPersisted,0), COALESCE(isExplicitlyExported,0) FROM Playlist WHERE id=?`, id).Scan(&p, &e); err != nil {
			t.Fatalf("id %d: %v", id, err)
		}
		if p != exp[0] || e != exp[1] {
			t.Errorf("Playlist id=%d got (isPersisted=%d, isExplicitlyExported=%d), want (%d, %d)", id, p, e, exp[0], exp[1])
		}
	}

	var persistedCount int
	if err := checkDB.QueryRow(`SELECT COUNT(*) FROM Playlist WHERE isPersisted = TRUE`).Scan(&persistedCount); err != nil {
		t.Fatal(err)
	}
	if persistedCount != wantPersistedCount {
		t.Fatalf("SELECT COUNT(*) FROM Playlist WHERE isPersisted = TRUE => %d, want %d", persistedCount, wantPersistedCount)
	}
}

func TestS15RestoresStrippedPlaylistPersistenceAndFolderHierarchy(t *testing.T) {
	dbPath, mount := seedStrippedDesktop500Library(t)

	r, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatalf("HealMountDataOnly failed: %v", err)
	}
	if !r.Healthy {
		t.Fatalf("expected Healthy=true, got %+v", r)
	}

	want := map[int64][2]int{
		1: {1, 1}, // MASTER
		2: {1, 1}, // DEEP APERO
		3: {1, 1}, // DEEP 1
		4: {1, 1}, // DEEP 1/2025
		5: {0, 0}, // Deleted folder stays 0
		6: {0, 0}, // Deleted empty list stays 0
		7: {0, 0}, // Foreign-drive stub stays 0
		8: {0, 0}, // Orphan-entity tombstone stays 0
	}
	assertPlaylistFlags(t, dbPath, want, 4)

	afterFirst, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// Idempotent second mount pass must make zero further writes.
	r2, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r2.Healthy {
		t.Fatalf("second pass expected Healthy=true, got %+v", r2)
	}
	assertPlaylistFlags(t, dbPath, want, 4)
	afterSecond, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(afterFirst, afterSecond) {
		t.Fatalf("second mount pass modified m.db bytes")
	}
}

func TestS15ZeroWritesOnHealthyLibrary(t *testing.T) {
	dbPath, mount, db := testlibrary.Create(t)
	var localUUID string
	if err := db.QueryRow(`SELECT COALESCE(uuid,'') FROM Information LIMIT 1`).Scan(&localUUID); err != nil {
		t.Fatal(err)
	}
	rel := "../Music/a.mp3"
	full := filepath.Join(mount, "Engine Library", filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO Track(id,path,filename,fileBytes,isAnalyzed) VALUES(1,?,?,5,0)`, rel, "a.mp3"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO Playlist(id,title,parentListId,isPersisted,nextListId,lastEditTime,isExplicitlyExported) VALUES(1,'Folder',0,1,0,1700000000,0),(2,'Set',1,1,0,1700000000,1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId,membershipReference) VALUES(1,2,1,?,0,0)`, localUUID); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	r, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Healthy {
		t.Fatalf("healthy library got Healthy=false: %+v", r)
	}
	assertPlaylistFlags(t, dbPath, map[int64][2]int{
		1: {1, 0}, // Healthy auto-included folder untouched
		2: {1, 1}, // Healthy child untouched
	}, 2)
	after, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("healthy library m.db was modified on mount")
	}
}

func TestS15PreservesStockDemotionWithoutLiveSibling(t *testing.T) {
	dbPath, mount, db := testlibrary.Create(t)
	mustExec(t, db, `INSERT INTO Track(id,path,filename,isAnalyzed) VALUES(1,'../Music/song.mp3','song.mp3',0)`)
	mustExec(t, db, `INSERT INTO Playlist(id,title,parentListId,isPersisted,isExplicitlyExported,nextListId) VALUES
		(1,'Folder',0,1,1,0),(2,'Included',1,1,0,3),(3,'Explicit',1,1,1,0);
		INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId)
		SELECT id,id,1,(SELECT uuid FROM Information),0 FROM Playlist WHERE id IN (2,3);
		UPDATE Playlist SET isPersisted=0,isExplicitlyExported=0 WHERE id=1;`)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	want := map[int64][2]int{1: {0, 0}, 2: {0, 0}, 3: {0, 1}}
	assertPlaylistFlags(t, dbPath, want, 0)
	r, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Healthy {
		t.Fatalf("expected Healthy=true, got %+v", r)
	}
	assertPlaylistFlags(t, dbPath, want, 0)
}

func TestS15PreservesUncheckedLeafWithLiveSibling(t *testing.T) {
	dbPath, mount, db := testlibrary.Create(t)
	mustExec(t, db, `INSERT INTO Track(id,path,filename,isAnalyzed) VALUES(1,'../Music/song.mp3','song.mp3',0)`)
	mustExec(t, db, `INSERT INTO Playlist(id,title,parentListId,isPersisted,isExplicitlyExported,nextListId) VALUES
		(1,'Unchecked',0,1,1,2),(2,'Live',0,1,1,0);
		INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId)
		SELECT 1,1,1,uuid,0 FROM Information;
		UPDATE Playlist SET isPersisted=0,isExplicitlyExported=0 WHERE id=1;`)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	want := map[int64][2]int{1: {0, 0}, 2: {1, 1}}
	assertPlaylistFlags(t, dbPath, want, 1)
	r, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Healthy {
		t.Fatalf("expected Healthy=true, got %+v", r)
	}
	assertPlaylistFlags(t, dbPath, want, 1)
}

// TestS15HealMountRespectsVolumeLock verifies R13 library-writer compliance:
// an S15 mount heal refuses cleanly with rbstate.ErrLocked and writes zero
// bytes while another holder holds the volume lock, then restores the stripped
// playlists once the lock is released.
func TestS15HealMountRespectsVolumeLock(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the volume lock is Linux only")
	}
	dbPath, mount := seedStrippedDesktop500Library(t)
	before, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	prev := HealLockWait
	HealLockWait = 120 * time.Millisecond
	defer func() { HealLockWait = prev }()

	unlock, err := rbstate.LockVolume(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, dataOnlyErr := HealMountDataOnly(mount, 0)
	_, fullErr := HealMount(mount, 0)
	unlock()

	if !errors.Is(dataOnlyErr, rbstate.ErrLocked) {
		t.Fatalf("HealMountDataOnly under held volume lock: %v, want rbstate.ErrLocked", dataOnlyErr)
	}
	if !errors.Is(fullErr, rbstate.ErrLocked) {
		t.Fatalf("HealMount under held volume lock: %v, want rbstate.ErrLocked", fullErr)
	}
	if afterLocked, rerr := os.ReadFile(dbPath); rerr != nil || !bytes.Equal(before, afterLocked) {
		t.Fatalf("refused S15 heal modified m.db (read err=%v)", rerr)
	}
	assertPlaylistFlags(t, dbPath, map[int64][2]int{
		1: {0, 0}, 2: {0, 0}, 3: {0, 0}, 4: {0, 0},
	}, 0)

	// Once unlocked, S15 mount heal restores the stripped hierarchy cleanly.
	r, err := HealMountDataOnly(mount, 0)
	if err != nil || !r.Healthy {
		t.Fatalf("unlocked S15 heal failed: healthy=%v err=%v", r.Healthy, err)
	}
	assertPlaylistFlags(t, dbPath, map[int64][2]int{
		1: {1, 1}, 2: {1, 1}, 3: {1, 1}, 4: {1, 1},
		5: {0, 0}, 6: {0, 0}, 7: {0, 0}, 8: {0, 0},
	}, 4)

	// Volume lock must be released after heal completes.
	if u, lerr := rbstate.LockVolume(mount, 0); lerr != nil {
		t.Fatalf("volume lock leaked after S15 heal: %v", lerr)
	} else {
		u()
	}
}
