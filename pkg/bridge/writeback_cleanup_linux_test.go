package bridge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

func TestDiscoveryCleanupRespectsActiveWriteBack(t *testing.T) {
	mount := t.TempDir()
	db := filepath.Join(mount, "Engine Library", "Database2")
	stage := filepath.Join(mount, "PIONEER", "USBANLZ", "P001")
	for _, dir := range []string{db, stage} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	partial := filepath.Join(stage, ".enginex-wb-active.tmp")
	marker := filepath.Join(db, writeBackMarkName)
	if err := os.WriteFile(partial, []byte("staged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marker, []byte("PIONEER/USBANLZ/P001\n"), 0600); err != nil {
		t.Fatal(err)
	}
	unlock, err := rbstate.LockVolume(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	removedWhileLocked := CleanWriteBackLeftoversWithKeys(mount, nil)
	for _, file := range []string{partial, marker} {
		if _, err := os.Stat(file); err != nil {
			t.Errorf("active write lost %s: %v", filepath.Base(file), err)
		}
	}
	unlock()
	if removedWhileLocked != 0 {
		t.Errorf("removed %d active temporary files", removedWhileLocked)
	}
	if n := CleanWriteBackLeftoversWithKeys(mount, nil); n != 1 {
		t.Errorf("idle recovery removed %d files, want 1", n)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Errorf("idle recovery left the marker: %v", err)
	}
}
