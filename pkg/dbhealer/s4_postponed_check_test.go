package dbhealer

import (
	"context"
	"testing"
	"time"
)

// takeShortMountPath makes every budgeted data-only mount take the short-budget order
// (track pass first, changed-library check after it), whatever the host's speed, and
// counts how often the postponed check was reached.
func takeShortMountPath(t *testing.T, atCheck func()) *int {
	t.Helper()
	oldBudget, oldHook := mountShortBudget, shortBudgetCheckStart
	t.Cleanup(func() { mountShortBudget, shortBudgetCheckStart = oldBudget, oldHook })
	reached := new(int)
	mountShortBudget = time.Hour
	shortBudgetCheckStart = func() {
		*reached++
		if atCheck != nil {
			atCheck()
		}
	}
	return reached
}

// The check a short budget puts behind the track pass still runs, and it restores a
// library whose playlists were wiped, as the check before the pass does.
func TestS4PostponedCheckRestoresACollapsedLibrary(t *testing.T) {
	mount, path := seedVerifiedS4Library(t, 30, 4)
	editS4DB(t, path, "DELETE FROM PlaylistEntity", "DELETE FROM Playlist", "DELETE FROM Track WHERE id>5")
	reached := takeShortMountPath(t, nil)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	r, err := HealMountDataOnlyContext(ctx, mount, 0)
	tracks, lists, entries := queryCounts(t, path)
	if tracks != 30 || lists != 4 || entries != 30 {
		t.Fatalf("after the short path the library has %d tracks, %d playlists, %d entries, want 30/4/30 (healthy=%v deferred=%v restored=%v err=%v)",
			tracks, lists, entries, r.Healthy, r.BaseHealDeferred, r.RestoredFromBackup, err)
	}
	if err != nil || !r.Healthy || !r.RestoredFromBackup || r.BaseHealDeferred {
		t.Fatalf("restore not reported: healthy=%v deferred=%v restored=%v err=%v", r.Healthy, r.BaseHealDeferred, r.RestoredFromBackup, err)
	}
	if *reached == 0 {
		t.Fatal("the mount did not take the short-budget order, so this test proved nothing")
	}
}

// A library that did not collapse is not restored by the postponed check, and an
// unchanged one is not checked at all.
func TestS4PostponedCheckLeavesAHealthyLibraryAlone(t *testing.T) {
	mount, path := seedVerifiedS4Library(t, 30, 4)
	editS4DB(t, path, "UPDATE Track SET title='edited' WHERE id=1")
	reached := takeShortMountPath(t, nil)

	for pass := 1; pass <= 2; pass++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		r, err := HealMountDataOnlyContext(ctx, mount, 0)
		cancel()
		if err != nil || !r.Healthy || r.RestoredFromBackup || r.BaseHealDeferred {
			t.Fatalf("pass %d: healthy=%v deferred=%v restored=%v err=%v", pass, r.Healthy, r.BaseHealDeferred, r.RestoredFromBackup, err)
		}
		if tracks, lists, entries := queryCounts(t, path); tracks != 30 || lists != 4 || entries != 30 {
			t.Fatalf("pass %d: counts %d/%d/%d, want 30/4/30", pass, tracks, lists, entries)
		}
	}
	if *reached != 2 {
		t.Fatalf("the postponed check was reached %d times in 2 mounts", *reached)
	}
	db, err := Open(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var title string
	if err := db.QueryRow("SELECT title FROM Track WHERE id=1").Scan(&title); err != nil || title != "edited" {
		t.Fatalf("the edit was lost: title=%q err=%v", title, err)
	}
}

// With no budget left when the track pass is over, the mount is reported deferred, not
// ready: nothing is restored and nothing is lost, and the next mount recovers it.
func TestS4PostponedCheckWithoutBudgetIsDeferredThenRecovered(t *testing.T) {
	mount, path := seedVerifiedS4Library(t, 30, 4)
	editS4DB(t, path, "DELETE FROM PlaylistEntity", "DELETE FROM Playlist", "DELETE FROM Track WHERE id>5")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// The real deadline passes exactly here: after the track pass, before the check.
	reached := takeShortMountPath(t, func() {
		<-ctx.Done()
		time.Sleep(20 * time.Millisecond) // derived contexts have seen it too
	})
	r, err := HealMountDataOnlyContext(ctx, mount, 0)
	if *reached != 1 {
		t.Fatalf("the postponed check was reached %d times, want 1 (the deadline passed too early or the short order was not taken): %+v %v", *reached, r, err)
	}
	if err != nil || !r.Healthy || !r.BaseHealDeferred || r.RestoredFromBackup {
		t.Fatalf("want a deferred mount: healthy=%v deferred=%v restored=%v err=%v", r.Healthy, r.BaseHealDeferred, r.RestoredFromBackup, err)
	}
	if tracks, lists, entries := queryCounts(t, path); tracks != 5 || lists != 0 || entries != 0 {
		t.Fatalf("the deferred mount changed the library to %d/%d/%d", tracks, lists, entries)
	}
	if _, meta, verr := verifySnapshot(mount); verr != nil || meta.Tracks != 30 || meta.Playlists != 4 {
		t.Fatalf("the deferred mount replaced the populated snapshot: %d tracks, %d playlists, err=%v", meta.Tracks, meta.Playlists, verr)
	}

	shortBudgetCheckStart = nil
	r, err = HealMountDataOnly(mount, 0)
	if err != nil || !r.Healthy || !r.RestoredFromBackup {
		t.Fatalf("the next mount did not recover: healthy=%v restored=%v err=%v", r.Healthy, r.RestoredFromBackup, err)
	}
	if tracks, lists, entries := queryCounts(t, path); tracks != 30 || lists != 4 || entries != 30 {
		t.Fatalf("the next mount left %d/%d/%d, want 30/4/30", tracks, lists, entries)
	}
}
