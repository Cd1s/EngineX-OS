package dbhealer

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func openWALTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA wal_autocheckpoint=0",
		"CREATE TABLE t (x INTEGER)",
	} {
		if _, err := db.Exec(pragma); err != nil {
			t.Fatalf("%s: %v", pragma, err)
		}
	}
	for i := 0; i < 200; i++ {
		if _, err := db.Exec("INSERT INTO t (x) VALUES (?)", i); err != nil {
			t.Fatal(err)
		}
	}
	return db, path
}

func walSize(t *testing.T, path string) int64 {
	t.Helper()
	st, err := os.Stat(path + "-wal")
	if err != nil {
		t.Fatal(err)
	}
	return st.Size()
}

// A completed heal should truncate the WAL so the next mount starts clean.
func TestCheckpointWALTruncatesCompletedWAL(t *testing.T) {
	db, path := openWALTestDB(t)
	if walSize(t, path) == 0 {
		t.Fatal("test setup did not produce a WAL")
	}
	checkpointWAL(context.Background(), db, path)
	if got := walSize(t, path); got != 0 {
		t.Fatalf("WAL is %d bytes after checkpoint, want 0", got)
	}
}

// A cancelled heal must not touch the WAL: the checkpoint is skipped rather
// than racing a half-finished operation.
func TestCheckpointWALSkipsCancelledContext(t *testing.T) {
	db, path := openWALTestDB(t)
	before := walSize(t, path)
	if before == 0 {
		t.Fatal("test setup did not produce a WAL")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	checkpointWAL(ctx, db, path)
	if got := walSize(t, path); got != before {
		t.Fatalf("cancelled checkpoint changed WAL from %d to %d bytes", before, got)
	}
}
