package enginedb

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/compat"
)

func TestMaterializeArtworkJPEGAndPNG(t *testing.T) {
	for _, format := range []string{"jpeg", "png"} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()
			mount := t.TempDir()
			var src bytes.Buffer
			img := image.NewRGBA(image.Rect(0, 0, 8, 8))
			var err error
			if format == "jpeg" {
				err = jpeg.Encode(&src, img, nil)
			} else {
				err = png.Encode(&src, img)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(mount, "cover"), src.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			r, err := compat.NewResolver(mount)
			if err != nil {
				t.Fatal(err)
			}
			sum := sha1.Sum([]byte("rb:/cover"))
			written, err := MaterializeArtwork(context.Background(), r, mount, "/cover", sum[:], ReadOptions{Chunk: 16})
			if err != nil || !written {
				t.Fatalf("materialize: written=%v err=%v", written, err)
			}
			out, err := os.ReadFile(filepath.Join(mount, artworkDir, base64.RawURLEncoding.EncodeToString(sum[:])+".jpg"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err = jpeg.Decode(bytes.NewReader(out)); err != nil {
				t.Fatal(err)
			}
			if err = os.Remove(filepath.Join(mount, "cover")); err != nil {
				t.Fatal(err)
			}
			if written, err = MaterializeArtwork(context.Background(), r, mount, "/cover", sum[:], ReadOptions{}); err != nil || written {
				t.Fatalf("existing cover read source again: %v %v", written, err)
			}
		})
	}
}

func TestMaterializeArtworkStopsPartialWrites(t *testing.T) {
	t.Parallel()
	mount := t.TempDir()
	// Enough JPEG bytes to span several bounded writes; cancellation happens
	// after a temporary file holds bytes and before it can become visible.
	data := append([]byte{0xff, 0xd8, 0xff}, bytes.Repeat([]byte{42}, 150<<10)...)
	if err := os.WriteFile(filepath.Join(mount, "cover"), data, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := compat.NewResolver(mount)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum(data)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err = MaterializeArtwork(ctx, r, mount, "cover", sum[:], ReadOptions{Chunk: 64 << 10, Pause: func(_ int, _ time.Duration) error {
		files, _ := os.ReadDir(filepath.Join(mount, artworkDir))
		for _, file := range files {
			if st, e := file.Info(); e == nil && st.Size() > 0 {
				cancel()
			}
		}
		return ctx.Err()
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("partial write was not stopped: %v", err)
	}
	files, err := os.ReadDir(filepath.Join(mount, artworkDir))
	if err != nil || len(files) != 0 {
		t.Fatalf("partial artwork left visible or staged: %v %v", files, err)
	}
}
