package dbhealer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A directory fsync can fail after the manifest rename becomes visible.
// Deleting the generation now would leave the published manifest and deletion
// fence pointing at a missing file: even the retained older copy is fenced.
func TestS4ManifestPostRenameSyncErrorKeepsBothGenerations(t *testing.T) {
	mount, live := seedVerifiedS4Library(t, 30, 4)
	before, ok, err := loadSnapshotManifest(mount)
	if err != nil || !ok || before.Current == nil {
		t.Fatalf("initial manifest: ok=%t err=%v", ok, err)
	}
	editS4DB(t, live, "DELETE FROM PlaylistEntity", "DELETE FROM Playlist", "DELETE FROM Track WHERE id>5")
	for i := 6; i <= 30; i++ {
		if err := os.Remove(filepath.Join(mount, "Music", fmt.Sprintf("track-%02d.mp3", i))); err != nil {
			t.Fatal(err)
		}
	}

	realSync := syncDirFn
	t.Cleanup(func() { syncDirFn = realSync })
	injected := false
	syncDirFn = func(dir string) error {
		if dir == snapshotDir(mount) && !injected {
			visible, present, err := loadSnapshotManifest(mount)
			if err == nil && present && visible.Current != nil && visible.Current.Generation > before.Current.Generation {
				injected = true
				return errors.New("injected fsync error after manifest rename")
			}
		}
		return realSync(dir)
	}
	_, _ = HealMountDataOnly(mount, 0)
	syncDirFn = realSync
	if !injected {
		t.Fatal("failed to inject a directory sync error after manifest rename")
	}
	after, ok, err := loadSnapshotManifest(mount)
	if err != nil || !ok || after.Current == nil || after.Current.Generation <= before.Current.Generation {
		t.Fatalf("new manifest not visible: ok=%t err=%v", ok, err)
	}
	if after.MinAutoRestoreGen != after.Current.Generation {
		t.Fatalf("expected new deletion fence at generation %d, got %d", after.Current.Generation, after.MinAutoRestoreGen)
	}
	for _, g := range []*dbSnapshotMeta{before.Current, after.Current} {
		if _, err := os.Stat(snapshotGenFilePath(mount, *g)); err != nil {
			t.Fatalf("generation %d referenced by a possible durable manifest was lost: %v", g.Generation, err)
		}
	}
	if err := os.Truncate(live, 0); err != nil {
		t.Fatal(err)
	}
	if r, err := HealMountDataOnly(mount, 0); err != nil || !r.RestoredFromBackup {
		t.Fatalf("next mount cannot restore retained generation: r=%+v err=%v", r, err)
	}
	if n, p, e := queryCounts(t, live); n != 5 || p != 0 || e != 0 {
		t.Fatalf("restored %d tracks, %d playlists and %d entries; want 5/0/0 without resurrecting deleted tracks", n, p, e)
	}
}
