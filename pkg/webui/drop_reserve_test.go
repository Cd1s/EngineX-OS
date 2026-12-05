package webui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWiFiDropReserveBetweenBuffersAndUploads(t *testing.T) {
	dir := t.TempDir()
	f, e := os.Create(filepath.Join(dir, "one.part"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := os.Create(filepath.Join(dir, "two.part"))
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	// Both destinations use the same synthetic space counter.
	space := func() (int64, error) {
		a, e := f.Stat()
		if e != nil {
			return 0, e
		}
		b, e := g.Stat()
		if e != nil {
			return 0, e
		}
		return dropReserve + 2 - a.Size() - b.Size(), nil
	}
	one, two := dropWriter{f: f, space: space}, dropWriter{f: g, space: space}
	if n, err := one.Write([]byte{1}); n != 1 || err != nil {
		t.Fatalf("first buffer: %d %v", n, err)
	}
	if n, err := two.Write([]byte{2}); n != 1 || err != nil {
		t.Fatalf("second upload: %d %v", n, err)
	}
	if n, err := one.Write([]byte{3}); n != 0 || !errors.Is(err, errDropFull) {
		t.Fatalf("reserve crossed: %d %v", n, err)
	}
	if free, err := space(); err != nil || free != dropReserve {
		t.Fatalf("free=%d err=%v", free, err)
	}
}

func TestWiFiDropConcurrentWritersShareReserve(t *testing.T) {
	dir := t.TempDir()
	first, err := os.Create(filepath.Join(dir, "first.part"))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := os.Create(filepath.Join(dir, "second.part"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	sample := func() (int64, error) {
		a, err := first.Stat()
		if err != nil {
			return 0, err
		}
		b, err := second.Stat()
		if err != nil {
			return 0, err
		}
		return dropReserve + 1 - a.Size() - b.Size(), nil
	}
	start, results := make(chan struct{}), make(chan error, 2)
	for _, f := range []*os.File{first, second} {
		go func() {
			<-start
			w := dropWriter{f: f, space: sample}
			_, err := w.Write([]byte{1})
			results <- err
		}()
	}
	close(start)
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	if !errors.Is(a, errDropFull) || b != nil {
		t.Fatalf("want one admission and one reserve rejection, got %v and %v", a, b)
	}
}
