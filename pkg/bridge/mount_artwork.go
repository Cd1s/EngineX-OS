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

const mountArtworkBudget = 25 * time.Millisecond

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
		// A large library only checks for missing files at mount. Copying its
		// covers would hold back ready playlists; the job supplies them instead.
		if pace == nil && head.Tracks > 128 {
			dst := filepath.Join(mount, "Engine Library/Artwork", fields[1]+".jpg")
			if st, err := os.Lstat(dst); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
				continue
			}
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
	return false, scan.Err()
}
