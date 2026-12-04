package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

type saveJSONPayload struct {
	Sequence int    `json:"sequence"`
	Blob     string `json:"blob"`
}

// SaveJSON is called from token-refresh paths that can run concurrently. The
// per-path lock must serialize those writes so a reader never sees a truncated
// or interleaved credential file.
func TestSaveJSONConcurrentWritesStayValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	const writers = 8
	const perWriter = 25

	var stop atomic.Bool
	readerErr := make(chan error, 1)
	go func() {
		for !stop.Load() {
			b, err := os.ReadFile(path)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				readerErr <- err
				return
			}
			var got saveJSONPayload
			if err := json.Unmarshal(b, &got); err != nil {
				readerErr <- err
				return
			}
		}
		readerErr <- nil
	}()

	var wg sync.WaitGroup
	errs := make(chan error, writers*perWriter)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				p := saveJSONPayload{
					Sequence: w*perWriter + i,
					Blob:     "0123456789abcdef0123456789abcdef0123456789abcdef",
				}
				if err := SaveJSON(path, p); err != nil {
					errs <- err
					return
				}
			}
		}(w)
	}
	wg.Wait()
	stop.Store(true)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("SaveJSON failed: %v", err)
		}
	}
	if err := <-readerErr; err != nil {
		t.Fatalf("concurrent reader saw an invalid credential file: %v", err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got saveJSONPayload
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("final file is not valid JSON: %v", err)
	}
	if got.Blob != "0123456789abcdef0123456789abcdef0123456789abcdef" {
		t.Fatalf("final file holds a torn value: %+v", got)
	}
}
