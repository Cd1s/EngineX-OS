package mods

import (
	"bytes"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
)

func TestIssue401BackupCopyInterrupted(t *testing.T) {
	for _, fault := range []bool{false, true} {
		name := "control"
		if fault {
			name = "short_write"
		}
		t.Run(name, func(t *testing.T) {
			media, ui, active := t.TempDir(), t.TempDir(), t.TempDir()
			base := bytes.Repeat([]byte("// base\n"), 512)
			mod := "Item {}\n"
			createTestMod(t, filepath.Join(media, "DRIVE", "mods"), "mod-one", "Skins/One.qml", mod)
			target := filepath.Join(active, "Skins", "One.qml")
			backup := filepath.Join(active, modsBackupDir, "Skins", "One.qml")
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, base, 0644); err != nil {
				t.Fatal(err)
			}
			m := NewManager(media, ui)
			if err := m.SetModEnabled("mod-one", true); err != nil {
				t.Fatal(err)
			}
			if fault {
				var old syscall.Rlimit
				if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &old); err != nil {
					t.Fatal(err)
				}
				limit := old
				limit.Cur = 1024
				signal.Ignore(syscall.SIGXFSZ)
				defer signal.Reset(syscall.SIGXFSZ)
				if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
					t.Fatal(err)
				}
				first := m.ApplyActiveOverlay(active)
				if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &old); err != nil {
					t.Fatal(err)
				}
				if !errors.Is(first, syscall.EFBIG) {
					t.Fatalf("first apply: %v", first)
				}
				if _, err := os.Stat(backup); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("interrupted copy published a backup: %v", err)
				}
				activeData, err := os.ReadFile(target)
				if err != nil || !bytes.Equal(activeData, base) {
					t.Fatal("original changed during backup", err)
				}

			}
			if err := m.ApplyActiveOverlay(active); err != nil {
				t.Fatal(err)
			}
			a, e := os.ReadFile(target)
			if e != nil || string(a) != mod {
				t.Fatalf("overlay not active: size=%d", len(a))
			}
			if err := m.SetModEnabled("mod-one", false); err != nil {
				t.Fatal(err)
			}
			if err := m.ApplyActiveOverlay(active); err != nil {
				t.Fatal(err)
			}
			a, e = os.ReadFile(target)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("apply=ok disable=ok restored=%d original_match=%t", len(a), bytes.Equal(a, base))
			if !bytes.Equal(a, base) {
				t.Fatal("unexpected restored contents")
			}
		})
	}
}
