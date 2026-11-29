package bridge

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/testfixture"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

// artworkStick exports n tracks, six playlists and several real covers. Paths in the
// export use PIONEER and NFC; the media uses .PIONEER, mixed case and NFD.
func artworkStick(t *testing.T, mount string, n int) {
	artworkStickCovers(t, mount, n, min(n, 22))
}

func artworkStickCovers(t *testing.T, mount string, n, covers int) {
	t.Helper()
	testfixture.LargeExport(t, mount, n)
	testfixture.Write(t, mount, "PIONEER/rekordbox/export.pdb", testfixture.LargePDBLists(n, 6))
	fix3WritePlainOneLibrary(t, mount)
	db, err := sql.Open("sqlite", filepath.Join(mount, "PIONEER/rekordbox/exportLibrary.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`ALTER TABLE content ADD COLUMN image_path varchar; DELETE FROM content`); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 1; i <= n; i++ {
		cover := (i - 1) % covers
		if _, err = tx.Exec(`INSERT INTO content(content_id,title,bpmx100,length,path,samplingRate,image_path) VALUES(?,?,12000,4,?,44100,?)`, i, fmt.Sprintf("Track %05d", i), "/"+testfixture.LargeTrackPath(i), fmt.Sprintf("/PIONEER/Artwork/Caf\u00e9/c%02d.jpg", cover)); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < covers; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 16, 16))
		img.Set(0, 0, color.RGBA{R: uint8(i * 11), G: 120, A: 255})
		var b bytes.Buffer
		if err = jpeg.Encode(&b, img, nil); err != nil {
			t.Fatal(err)
		}
		testfixture.Write(t, mount, fmt.Sprintf("PIONEER/aRTWORK/Cafe\u0301/C%02d.JPG", i), b.Bytes())
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(filepath.Join(mount, "PIONEER"), filepath.Join(mount, ".PIONEER")); err != nil {
		t.Fatal(err)
	}
}

func checkArtworkFiles(t *testing.T, mount string, want int) {
	t.Helper()
	db, err := openRO(filepath.Join(dbDir(mount), "m.db"), 1000)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT DISTINCT a.hash FROM AlbumArt a JOIN Track t ON t.albumArtId=a.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var hash []byte
		if err = rows.Scan(&hash); err != nil {
			t.Fatal(err)
		}
		if len(hash) != 20 {
			t.Fatalf("artwork hash has %d bytes", len(hash))
		}
		file := filepath.Join(mount, "Engine Library/Artwork", base64.RawURLEncoding.EncodeToString(hash)+".jpg")
		body, e := os.ReadFile(file)
		if e != nil {
			t.Errorf("named cover missing: %s: %v", filepath.Base(file), e)
			continue
		}
		if _, e = jpeg.Decode(bytes.NewReader(body)); e != nil {
			t.Errorf("invalid cover: %v", e)
		}
		n++
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Errorf("installed %d covers, want %d", n, want)
	}
}

func TestMountArtworkFilesMatchAlbumArtHashes(t *testing.T) {
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	began := time.Now()
	res := mountNow(t, mount, MountOptions{OnDemand: true, Deadline: time.Now().Add(hookLeft)})
	t.Logf("mount tracks=24 took=%s background=%v", time.Since(began), res.Background)
	if libraryRows(t, mount) != 24 {
		t.Fatal("tracks are not visible at mount")
	}
	checkArtworkFiles(t, mount, 22)
}

func TestMountArtworkSecondInsertRepairsMissingFiles(t *testing.T) {
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	mountNow(t, mount, MountOptions{OnDemand: true})
	if err := os.RemoveAll(filepath.Join(mount, "Engine Library/Artwork")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	mountNow(t, mount, MountOptions{OnDemand: true})
	checkArtworkFiles(t, mount, 22)
	after, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("artwork repair changed m.db")
	}
}

func TestMountArtworkBackgroundRepairsWhilePlaying(t *testing.T) {
	defer SetPriorityDirForTest(t.TempDir())()
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	mountNow(t, mount, MountOptions{OnDemand: true})
	if err := os.RemoveAll(filepath.Join(mount, "Engine Library/Artwork")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	keepDeck(t, true, false)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true})
	if err != nil || res.Publish {
		t.Fatalf("background: %+v %v", res, err)
	}
	checkArtworkFiles(t, mount, 22)
	after, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("background artwork repair changed m.db")
	}
}

// Consume the optional window only after rows/lists are installed. The job must
// still start with no pending rows, lists or performance data to wake it up.
func TestMountArtworkBudgetHandoff(t *testing.T) {
	defer SetPriorityDirForTest(t.TempDir())()
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	deadline := time.Now().Add(hookLeft)
	started := 0
	res := mountNow(t, mount, MountOptions{
		OnDemand: true, Deadline: deadline,
		StartBackground: func() error { started++; return nil },
		Progress: func(done, total int) {
			if done == total {
				time.Sleep(max(0, time.Until(deadline.Add(-commitReserve))+10*time.Millisecond))
			}
		},
	})
	if !res.Pending.None() || !res.Background || started != 1 || libraryRows(t, mount) != 24 {
		t.Fatalf("artwork handoff with current playlists: %+v, starts=%d", res, started)
	}
	keepDeck(t, true, false)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true}); err != nil {
		t.Fatal(err)
	}
	checkArtworkFiles(t, mount, 22)
}

// Right deck, 2026-11-29: the insert swapped in a next library with one row the deck had written
// (a cue), counted pending because a window cannot count it without the exports. The job built
// another next library for it, changing nothing, and asked a remount: "Waiting for other decks to
// finish…", then the read-write HFS+ volume was gone, and the job never reached the covers. The
// job counts the row with the exports, installs every cover and asks no remount; m.db is untouched.
func TestMountArtworkJobSettlesCarriedRowWithoutRemount(t *testing.T) {
	defer SetPriorityDirForTest(t.TempDir())()
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	mountNow(t, mount, MountOptions{OnDemand: true})
	if err := os.RemoveAll(filepath.Join(mount, "Engine Library/Artwork")); err != nil {
		t.Fatal(err)
	}
	snap, err := rbstate.Load(dbDir(mount))
	if err != nil {
		t.Fatal(err)
	}
	snap.Pending.Rows = 1 // what the swap's carry counts for the deck's cue row
	if err = snap.Save(dbDir(mount)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	keepDeck(t, true, false)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true})
	if err != nil || res.Publish {
		t.Fatalf("the job of an unchanged stick asked a remount: %+v %v", res, err)
	}
	if _, err := os.Stat(filepath.Join(dbDir(mount), nextDB)); !os.IsNotExist(err) {
		t.Fatalf("the job of an unchanged stick built a next library: %v", err)
	}
	if head, err := rbstate.ReadHeader(dbDir(mount)); err != nil || !head.Pending.None() {
		t.Fatalf("pending after the job: %+v %v", head.Pending, err)
	}
	checkArtworkFiles(t, mount, 22)
	after, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("the job changed the live m.db")
	}
	if res := mountNow(t, mount, MountOptions{OnDemand: true, StartBackground: func() error { return nil }}); !res.Bypassed || res.Background {
		t.Fatalf("the next insert of the unchanged stick: %+v", res)
	}
}

// A job that must build a next library (the export changed and the window had no time for it)
// installs the covers of the library the decks browse now as well: they are not left to a remount.
func TestMountArtworkJobInstallsCoversBesideANextLibrary(t *testing.T) {
	defer SetPriorityDirForTest(t.TempDir())()
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStick(t, mount, 24)
	mountNow(t, mount, MountOptions{OnDemand: true})
	if err := os.RemoveAll(filepath.Join(mount, "Engine Library/Artwork")); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(mount, ".PIONEER/rekordbox/exportLibrary.db")
	db, err := sql.Open("sqlite", lib)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE content SET title=title||' (edit)' WHERE content_id=3`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(10 * time.Second)
	if err = os.Chtimes(lib, later, later); err != nil {
		t.Fatal(err)
	}
	keepDeck(t, true, false)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true})
	if err != nil || !res.Publish {
		t.Fatalf("the changed export gave no next library: %+v %v", res, err)
	}
	checkArtworkFiles(t, mount, 22)
}

// At deck speed the window's whole 1.5 s went on looking at the 2,200 covers of an unchanged
// 2,400-track HFS+ stick, and a job followed every insert (replica, 2026-11-29). A completed pass
// is noted for the volume: the next unchanged insert looks at no cover and starts no job, and a
// file removed from Engine Library/Artwork brings the check back.
func TestMountArtworkUnchangedInsertLooksAtNoCover(t *testing.T) {
	defer SetPriorityDirForTest(t.TempDir())()
	t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
	mount := filepath.Join(t.TempDir(), "stick")
	artworkStickCovers(t, mount, 200, 20)
	started := 0
	start := func() error { started++; return nil }
	if res := mountNow(t, mount, MountOptions{OnDemand: true, StartBackground: start}); !res.Background {
		t.Fatalf("the covers of a large library were not left to the job: %+v", res)
	}
	keepDeck(t, true, false)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true}); err != nil {
		t.Fatal(err)
	}
	checkArtworkFiles(t, mount, 20)
	if res := mountNow(t, mount, MountOptions{OnDemand: true, StartBackground: start}); !res.Bypassed || res.Background || started != 1 {
		t.Fatalf("an unchanged insert after a complete pass: %+v, starts=%d", res, started)
	}
	files, err := os.ReadDir(filepath.Join(mount, "Engine Library/Artwork"))
	if err != nil || len(files) == 0 {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Join(mount, "Engine Library/Artwork", files[0].Name())); err != nil {
		t.Fatal(err)
	}
	if res := mountNow(t, mount, MountOptions{OnDemand: true, StartBackground: start}); !res.Background || started != 2 {
		t.Fatalf("a removed cover was not looked for again: %+v, starts=%d", res, started)
	}
}
