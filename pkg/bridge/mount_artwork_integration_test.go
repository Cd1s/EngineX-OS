//go:build integration && linux

package bridge

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

// TestWriteArtworkStick writes the artwork stick's export (hidden .PIONEER, six lists, 22 covers
// per 24 tracks) into ENGINEX_ARTWORK_STICK_OUT, for the deck-speed replica that copies it onto
// a filesystem image and runs the real binary: ENGINEX_ARTWORK_STICK_TRACKS sets the tracks.
func TestWriteArtworkStick(t *testing.T) {
	out := os.Getenv("ENGINEX_ARTWORK_STICK_OUT")
	if out == "" {
		t.Skip("ENGINEX_ARTWORK_STICK_OUT not set")
	}
	n, _ := strconv.Atoi(os.Getenv("ENGINEX_ARTWORK_STICK_TRACKS"))
	if n <= 0 {
		n = 24
	}
	artworkStickCovers(t, out, n, n*22/24)
}

// Run in a private mount namespace under /var/lock/enginex-heavy.lock on an
// approved ARM build host: ENGINEX_ARTWORK_IMAGES=1 go test -tags integration
// -run '^TestMountArtworkFilesystemImages$' -count=1 -v ./pkg/bridge.
func TestMountArtworkFilesystemImages(t *testing.T) {
	if os.Getenv("ENGINEX_ARTWORK_IMAGES") != "1" {
		t.Skip("explicit filesystem-image opt-in required")
	}
	if os.Geteuid() != 0 {
		t.Fatal("filesystem images require root")
	}
	baseline := os.Getenv("ENGINEX_ARTWORK_BASELINE") == "1"
	for _, tc := range []struct {
		name, fs, tool string
		tracks         int
	}{
		{"hfsplus-24", "hfsplus", "mkfs.hfsplus", 24},
		{"hfsplus-2400", "hfsplus", "mkfs.hfsplus", 2400},
		{"exfat-24", "exfat", "mkfs.exfat", 24},
		{"fat32-24", "vfat", "mkfs.vfat", 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer SetPriorityDirForTest(t.TempDir())()
			t.Setenv(rbstate.StageEnv, filepath.Join(t.TempDir(), "stage"))
			root := t.TempDir()
			img, mount := filepath.Join(root, "stick.img"), filepath.Join(root, "stick")
			f, err := os.Create(img)
			if err != nil {
				t.Fatal(err)
			}
			if err = f.Truncate(128 << 20); err != nil {
				t.Fatal(err)
			}
			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
			args := []string{img}
			if tc.fs == "vfat" {
				args = []string{"-F", "32", img}
			}
			if out, err := exec.Command(tc.tool, args...).CombinedOutput(); err != nil {
				t.Fatalf("format: %v %s", err, out)
			}
			if err = os.Mkdir(mount, 0700); err != nil {
				t.Fatal(err)
			}
			opts := "loop,rw"
			if tc.fs == "hfsplus" {
				opts += ",force"
			}
			if out, err := exec.Command("mount", "-t", tc.fs, "-o", opts, img, mount).CombinedOutput(); err != nil {
				t.Fatalf("mount: %v %s", err, out)
			}
			t.Cleanup(func() {
				if out, err := exec.Command("umount", mount).CombinedOutput(); err != nil {
					t.Errorf("unmount: %v %s", err, out)
				}
			})
			covers := tc.tracks * 22 / 24
			artworkStickCovers(t, mount, tc.tracks, covers)
			if out, err := exec.Command("sync", "-f", mount).CombinedOutput(); err != nil {
				t.Fatalf("sync: %v %s", err, out)
			}
			began := time.Now()
			started := 0
			res := mountNow(t, mount, MountOptions{OnDemand: true, Deadline: time.Now().Add(hookLeft), StartBackground: func() error { started++; return nil }})
			elapsed := time.Since(began)
			if n := libraryRows(t, mount); n != tc.tracks {
				t.Fatalf("mount exposes %d tracks, want %d", n, tc.tracks)
			}
			files, _ := os.ReadDir(filepath.Join(mount, "Engine Library/Artwork"))
			t.Logf("ARTWORK_IMAGE fs=%s tracks=%d covers=%d mount=%s files_at_mount=%d background=%v baseline=%v", tc.fs, tc.tracks, covers, elapsed, len(files), res.Background, baseline)
			if baseline {
				return
			}
			if tc.tracks > 128 && (!res.Background || len(files) != 0) {
				t.Fatal("large-library artwork delayed the mount instead of starting the job")
			}
			if tc.tracks == 24 {
				checkArtworkFiles(t, mount, covers)
			}
			keepDeck(t, true, false)
			before, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
			if err != nil {
				t.Fatal(err)
			}
			// An Engine-like reader holds the live DB in another process. Only
			// artwork files may change while the deck plays.
			release := fix3HoldOpen(t, filepath.Join(dbDir(mount), "m.db"))
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			bgStart := time.Now()
			if _, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true}); err != nil {
				t.Fatal(err)
			}
			t.Logf("ARTWORK_IMAGE fs=%s tracks=%d background_complete=%s starts=%d", tc.fs, tc.tracks, time.Since(bgStart), started)
			checkArtworkFiles(t, mount, covers)
			after, err := os.ReadFile(filepath.Join(dbDir(mount), "m.db"))
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("playing-deck repair changed live m.db")
			}
			release()
			if err = os.RemoveAll(filepath.Join(mount, "Engine Library/Artwork")); err != nil {
				t.Fatal(err)
			}
			res = mountNow(t, mount, MountOptions{OnDemand: true, Deadline: time.Now().Add(hookLeft), StartBackground: func() error { return nil }})
			if res.Background {
				if _, err := FillInBackground(ctx, mount, FillOptions{OnDemand: true}); err != nil {
					t.Fatal(err)
				}
			}
			checkArtworkFiles(t, mount, covers)
			t.Log(fmt.Sprintf("ARTWORK_IMAGE fs=%s tracks=%d reinsertion_repaired=%d", tc.fs, tc.tracks, covers))
		})
	}
}
