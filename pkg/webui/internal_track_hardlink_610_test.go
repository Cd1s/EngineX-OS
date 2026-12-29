package webui

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// Two separately imported tracks can share audio bytes, even an inode, while
// their Stems and cue state belong to distinct rows. The descending basename
// scan must not stop at an inode alias before finding the exact import path.
func TestInternalTrackIDPrefersExactHardlink_610(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, "old", "Song.flac")
	newer := filepath.Join(root, "new", "Song.flac")
	for _, p := range []string{old, newer} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(old, []byte("synthetic audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(old, newer); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(filepath.Dir(old), alias); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE Track (id INTEGER PRIMARY KEY, filename TEXT, path TEXT);
		INSERT INTO Track VALUES(11, 'Song.flac', 'old/Song.flac'), (22, 'Song.flac', 'new/Song.flac')`); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]int64{old: 11, newer: 22, filepath.Join(alias, "Song.flac"): 11} {
		got, err := internalTrackID(context.Background(), db, root, p)
		if err != nil || got != want {
			t.Errorf("path %s got %d (%v), want %d", p, got, err, want)
		}
	}
}
