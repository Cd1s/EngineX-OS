package bridge

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

// mountArtworkBudget bounds the covers of a window, inside its optional time. At deck speed (the
// replica: armhf at 18 % of a core, 12 ms a request to the stick) 25 ms installed none of a
// 24-track HFS+ stick's 22 covers, so none showed at the insert on either deck (2026-11-29).
const mountArtworkBudget = 1500 * time.Millisecond

// materializeBrowseArtwork supplies the real files stock Engine and Link need.
// The browse index already deduplicates covers and binds them to the installed
// snapshot. No Engine database is opened, even when the job runs during playback.
func materializeBrowseArtwork(ctx context.Context, r *compat.Resolver, mount, dir string, pace *pacer) (pending bool, err error) {
	if pace != nil {
		if err := pace.waitNotLoading(); err != nil {
			return true, err
		}
	}
	if err := ctx.Err(); err != nil {
		return true, err
	}
	head, err := rbstate.ReadHeader(dir)
	if err != nil || head.Mode != rbstate.ModeOnDemand {
		return false, nil
	}
	file := filepath.Join(dir, rbstate.BrowseIndexName)
	if !rbstate.BrowseIndexMatchesFile(file, head) {
		return true, nil
	}
	mark, done := artworkMark(mount, head)
	if b, err := os.ReadFile(mark); err == nil && done != "" && string(b) == done {
		return false, nil // every cover of this library is there, and nothing changed in Artwork since
	}
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	if !st.Mode().IsRegular() || st.Size() > onDemandMaxSnapshotBytes {
		return false, fmt.Errorf("invalid artwork index")
	}
	start := time.Now()
	installed, checked, failed := 0, 0, 0
	var first error
	defer func() {
		if installed > 0 || failed > 0 || pending {
			log.Printf("rb-bridge: artwork %d installed, %d checked, %d unavailable, pending %v (%s); first error: %v", installed, checked, failed, pending, time.Since(start).Round(time.Millisecond), first)
		}
	}()
	var reader io.Reader = io.LimitReader(f, onDemandMaxSnapshotBytes+1)
	if pace != nil {
		reader = &pacedReader{ctx: ctx, r: reader, pace: pace}
	}
	scan := bufio.NewScanner(reader)
	for scan.Scan() {
		if err := ctx.Err(); err != nil {
			return true, err
		}
		if !strings.HasPrefix(scan.Text(), "A\t") {
			continue
		}
		fields := strings.SplitN(scan.Text(), "\t", 3)
		if len(fields) != 3 || fields[1] != rbstate.DirectArtworkStem(fields[2]) {
			return false, fmt.Errorf("invalid artwork mapping")
		}
		// A large library with covers is left to the job: at deck speed the window's 1.5 s did not
		// even look at the 2,200 covers of a 2,400-track HFS+ stick, and copying them would hold back
		// its lists. One without covers is done when the scan ends.
		if pace == nil && head.Tracks > 128 {
			log.Printf("rb-bridge: artwork of %d tracks left to the job; playlists are ready", head.Tracks)
			return true, nil
		}
		sum, err := base64.RawURLEncoding.DecodeString(fields[1])
		if err != nil {
			return false, err
		}
		read := enginedb.ReadOptions{Chunk: playingReadChunk}
		if pace != nil {
			if err := pace.waitNotLoading(); err != nil {
				return true, err
			}
			read, _ = pace.readOptions()
		}
		began := time.Now()
		written, err := enginedb.MaterializeArtwork(ctx, r, mount, fields[2], sum, read)
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return true, err
		}
		if err != nil {
			failed++
			if first == nil {
				first = err
			}
		} else {
			checked++
			if written {
				installed++
			}
		}
		if pace != nil {
			if err := pace.afterStat(pace.active(), time.Since(began)); err != nil {
				return true, err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return true, err
	}
	if err := scan.Err(); err != nil {
		return false, err
	}
	// A cover that could not be installed is tried again at the next insert or job.
	if _, done = artworkMark(mount, head); done != "" && failed == 0 {
		_ = writePrivate(mark, []byte(done))
	}
	return false, nil
}

// artworkMark is where a deck notes a cover pass that went through a library's browse index
// (/run/enginex, by volume), and what it notes: the library, its generation and the mtime of
// Engine Library/Artwork, which adding or removing a file there changes. With it an unchanged
// insert looks at no cover. done is "" when the volume cannot be named.
func artworkMark(mount string, head rbstate.Header) (path, done string) {
	vk, err := volumeIdentity(mount)
	if err != nil {
		return "", ""
	}
	at := int64(-1)
	if st, err := os.Stat(filepath.Join(mount, "Engine Library", "Artwork")); err == nil {
		at = st.ModTime().UnixNano()
	}
	return volumeFile("rb-artwork", vk, ""), fmt.Sprintf("%s %s %d\n", head.LibraryUUID, rbstate.BrowseTag(head), at)
}
