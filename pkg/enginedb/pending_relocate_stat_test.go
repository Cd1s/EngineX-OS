package enginedb

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestApplyPendingRelocateStatErrors(t *testing.T) {
	t.Run("permanent_errors_are_dropped", func(t *testing.T) {
		f := newPortions505(t, 4)
		if err := os.WriteFile(filepath.Join(f.root, "NotDir"), []byte("file"), 0o644); err != nil {
			t.Fatal(err)
		}
		long := "../" + strings.Repeat("x", 300) + "/3.mp3"
		if err := writePending(pendingPath(f.root), Pending{Relocate: []Move{
			{ID: 1, OldPath: f.old(1), NewPath: "../Missing/1.mp3"},
			{ID: 2, OldPath: f.old(2), NewPath: "../NotDir/2.mp3"},
			{ID: 3, OldPath: f.old(3), NewPath: long},
			{ID: 4, OldPath: f.old(4), NewPath: f.new(4)},
		}}); err != nil {
			t.Fatal(err)
		}
		res, err := ApplyPendingEdits(context.Background(), f.root)
		if err != nil || res.Applied != 1 || res.Left.Total() != 0 || HasPending(f.root) {
			t.Fatalf("result=%+v err=%v pending=%v", res, err, HasPending(f.root))
		}
		var got string
		db, err := sql.Open("sqlite", filepath.Join(f.root, "Engine Library", "Database2", "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if err := db.QueryRow(`SELECT path FROM Track WHERE id=4`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != f.new(4) {
			t.Fatalf("track 4 path=%q, want %q", got, f.new(4))
		}
	})

	for _, transient := range []error{syscall.EIO, syscall.EACCES} {
		t.Run(transient.Error(), func(t *testing.T) {
			oldStat := statRelocate
			t.Cleanup(func() { statRelocate = oldStat })
			f := newPortions505(t, 1)
			if err := writePending(pendingPath(f.root), Pending{Relocate: []Move{{ID: 1, OldPath: f.old(1), NewPath: f.new(1)}}}); err != nil {
				t.Fatal(err)
			}
			wantPath := filepath.Join(f.root, "Engine Library", filepath.FromSlash(f.new(1)))
			statRelocate = func(path string) (os.FileInfo, error) {
				if path == wantPath {
					return nil, &os.PathError{Op: "stat", Path: path, Err: transient}
				}
				return os.Stat(path)
			}
			res, err := ApplyPendingEdits(context.Background(), f.root)
			if err == nil || res.Applied != 0 || res.Left.Relocate != 1 || !HasPending(f.root) {
				t.Fatalf("transient result=%+v err=%v pending=%v", res, err, HasPending(f.root))
			}
			statRelocate = os.Stat
			res, err = ApplyPendingEdits(context.Background(), f.root)
			if err != nil || res.Applied != 1 || res.Left.Total() != 0 || HasPending(f.root) {
				t.Fatalf("retry result=%+v err=%v pending=%v", res, err, HasPending(f.root))
			}
		})
	}
}
