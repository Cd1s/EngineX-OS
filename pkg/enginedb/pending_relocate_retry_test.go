package enginedb

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testlibrary"
)

// A temporary failure to stat a destination must not discard its queued relocation.
func TestApplyPendingRelocationDestinationErrorKeepsQueue(t *testing.T) {
	ctx := context.Background()
	_, root, db := testlibrary.Create(t)
	defer db.Close()
	const oldPath = "../Old/a.mp3"
	const newPath = "../New/a.mp3"
	if _, err := db.Exec("INSERT INTO Track(id, path, filename) VALUES(1, ?, 'a.mp3')", oldPath); err != nil {
		t.Fatal(err)
	}
	newDir := filepath.Join(root, "New")
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(newDir, "a.mp3")
	if err := os.WriteFile(target, []byte("synthetic fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := QueuePending(ctx, root, func(p *Pending) {
		p.Relocate = []Move{{ID: 1, OldPath: oldPath, NewPath: newPath}}
	}); err != nil {
		t.Fatal(err)
	}
	// Deterministically simulate a temporary access error with the original file
	// still present; do not use a missing file to exercise this branch.
	if err := os.Chmod(newDir, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(newDir, 0o755)
	if _, err := os.Stat(target); !errors.Is(err, os.ErrPermission) {
		t.Skipf("cannot induce permission error (privileged test runner?): %v", err)
	}
	res, err := ApplyPendingEdits(ctx, root)
	if !errors.Is(err, os.ErrPermission) || res.Applied != 0 || res.Left.Relocate != 1 {
		t.Fatalf("temporary failure discarded relocation: applied=%d left=%d err=%v", res.Applied, res.Left.Relocate, err)
	}
	q, err := readPending(pendingPath(root))
	if err != nil || len(q.Relocate) != 1 || q.Relocate[0].NewPath != newPath {
		t.Fatalf("queue lost after access failure: %+v err=%v", q, err)
	}
	var got string
	if err := db.QueryRow("SELECT path FROM Track WHERE id=1").Scan(&got); err != nil || got != oldPath {
		t.Fatalf("path after failure: %q err=%v", got, err)
	}
	if err := os.Chmod(newDir, 0o755); err != nil {
		t.Fatal(err)
	}
	res, err = ApplyPendingEdits(ctx, root)
	if err != nil || res.Applied != 1 || res.Left.Total() != 0 {
		t.Fatalf("retry: applied=%d left=%d err=%v", res.Applied, res.Left.Total(), err)
	}
	if err := db.QueryRow("SELECT path FROM Track WHERE id=1").Scan(&got); err != nil || got != newPath {
		t.Fatalf("path after retry: %q err=%v", got, err)
	}
	if _, err := os.Stat(pendingPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("completed queue still present: %v", err)
	}
}

// A genuinely missing destination is still discarded; it must not block other edits.
func TestApplyPendingRelocationMissingDestinationStillDrops(t *testing.T) {
	ctx := context.Background()
	_, root, db := testlibrary.Create(t)
	defer db.Close()
	if _, err := db.Exec("INSERT INTO Track(id, path, filename) VALUES(1, '../Old/a.mp3', 'a.mp3'), (2, '../Old/b.mp3', 'b.mp3')"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "New"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "New", "b.mp3"), []byte("synthetic fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := QueuePending(ctx, root, func(p *Pending) {
		p.Relocate = []Move{
			{ID: 1, OldPath: "../Old/a.mp3", NewPath: "../New/a.mp3"},
			{ID: 2, OldPath: "../Old/b.mp3", NewPath: "../New/b.mp3"},
		}
	}); err != nil {
		t.Fatal(err)
	}
	res, err := ApplyPendingEdits(ctx, root)
	if err != nil || res.Applied != 1 || res.Left.Total() != 0 || HasPending(root) {
		t.Fatalf("missing destination held queue: applied=%d left=%d err=%v", res.Applied, res.Left.Total(), err)
	}
	var a, b string
	if err := db.QueryRow("SELECT (SELECT path FROM Track WHERE id=1), (SELECT path FROM Track WHERE id=2)").Scan(&a, &b); err != nil || a != "../Old/a.mp3" || b != "../New/b.mp3" {
		t.Fatalf("paths after missing target: a=%q b=%q err=%v", a, b, err)
	}
}
