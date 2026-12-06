package webui

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type dropGatedReader struct {
	io.Reader
	started chan<- struct{}
	ready   <-chan struct{}
	once    sync.Once
}

func (r *dropGatedReader) Read(b []byte) (int, error) {
	r.once.Do(func() {
		r.started <- struct{}{}
		<-r.ready
	})
	return r.Reader.Read(b)
}

func assertDropPartialsGone(t *testing.T, root string) {
	t.Helper()
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(entry.Name()) == ".part" {
			t.Errorf("temporary upload left at %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// Count actual staged or saved data across directories as one volume; only
// capacity is modeled, not the writes in the production handler.
func modelDropFreeBytes(t *testing.T, volume string, headroom int64) {
	t.Helper()
	old := dropFreeBytes
	t.Cleanup(func() { dropFreeBytes = old })
	dropFreeBytes = func(*os.File) (int64, int64, error) {
		for range 10 {
			var used int64
			err := filepath.WalkDir(volume, func(_ string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				st, err := entry.Info()
				if err == nil {
					used += st.Size()
				}
				return err
			})
			if errors.Is(err, os.ErrNotExist) {
				// The part may have been renamed since we listed the folder.
				continue
			}
			if used > headroom {
				t.Errorf("wrote %d bytes with only %d of headroom", used, headroom)
			}
			return dropReserve + headroom - used, 1, err
		}
		return 0, 0, errors.New("model could not sample the volume")
	}
}

func TestWiFiDropReserveUnknownLength400(t *testing.T) {
	for _, fix := range []struct {
		name string
		size int
		code int
	}{
		{"over", 16 << 20, http.StatusInsufficientStorage},
		{"exact-fit", 4 << 20, http.StatusOK},
	} {
		t.Run(fix.name, func(t *testing.T) {
			media := t.TempDir()
			drive := filepath.Join(media, "USB")
			if err := os.Mkdir(drive, 0755); err != nil {
				t.Fatal(err)
			}
			modelDropFreeBytes(t, drive, 4<<20)
			ui := New(Config{AccessToken: "c", MediaRoot: media, StateDir: t.TempDir()}, nil)
			var body bytes.Buffer
			mw := multipart.NewWriter(&body)
			f, err := mw.CreateFormFile("file", "audio.wav")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write(make([]byte, fix.size)); err != nil {
				t.Fatal(err)
			}
			if err := mw.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/api/drop?drive=USB&playlist=Set", io.MultiReader(&body))
			req.ContentLength = -1
			req.Header.Set("Authorization", "Bearer c")
			req.Header.Set("Content-Type", mw.FormDataContentType())
			res := httptest.NewRecorder()
			ui.ServeHTTP(res, req)
			var result dropResult
			if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(filepath.Join(drive, dropDir, "Set"))
			if err != nil {
				t.Fatal(err)
			}
			wantSaved := 0
			if fix.code == http.StatusOK {
				wantSaved = 1
			}
			if res.Code != fix.code || len(result.Saved) != wantSaved || len(entries) != wantSaved {
				t.Fatalf("response=%d %+v; directory=%v", res.Code, result, entries)
			}
			assertDropPartialsGone(t, drive)
		})
	}
}

func TestWiFiDropReserveAcrossFolders400(t *testing.T) {
	drive := t.TempDir()
	modelDropFreeBytes(t, drive, 1)
	dirs := []string{filepath.Join(drive, "Play A"), filepath.Join(drive, "Play B")}
	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	started, ready := make(chan struct{}, 2), make(chan struct{})
	results := make(chan error, 2)
	for _, dir := range dirs {
		go func() {
			_, err := saveDrop(drive, dir, "audio.wav", &dropGatedReader{
				Reader: bytes.NewBufferString("A"), started: started, ready: ready,
			})
			results <- err
		}()
	}
	<-started
	<-started
	close(ready)
	kept, refused := 0, 0
	for range 2 {
		select {
		case err := <-results:
			switch {
			case err == nil:
				kept++
			case errors.Is(err, errDropFull):
				refused++
			default:
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("upload did not finish")
		}
	}
	if kept != 1 || refused != 1 {
		t.Fatalf("kept=%d refused=%d", kept, refused)
	}
	assertDropPartialsGone(t, drive)
}

// A sequence of ordinary chunks goes through saveDrop's real temp-file,
// short-write/error cleanup, and publication paths. Model free bytes from
// the staged length; the minimum storage unit is independently injectable.
type dropChunks400 [][]byte

func (chunks *dropChunks400) Read(b []byte) (int, error) {
	if len(*chunks) == 0 {
		return 0, io.EOF
	}
	c := (*chunks)[0]
	*chunks = (*chunks)[1:]
	return copy(b, c), nil
}

func TestWiFiDropExactReserve400(t *testing.T) {
	for _, tc := range []struct {
		name       string
		room, unit int64
		chunks     []string
		want       bool
	}{
		{"zero", 0, 1, []string{"a"}, false},
		{"one-fits", 1, 1, []string{"a"}, true},
		{"one-too-long", 1, 1, []string{"ab"}, false},
		{"two-fit-in-chunks", 2, 1, []string{"a", "b"}, true},
		{"two-over-multiple-chunks", 2, 1, []string{"a", "bc"}, false},
		{"cluster-does-not-fit", 2, 4096, []string{"a"}, false},
		{"one-cluster", 4096, 4096, []string{"ab"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			old := dropFreeBytes
			t.Cleanup(func() { dropFreeBytes = old })
			dropFreeBytes = func(f *os.File) (int64, int64, error) {
				st, err := f.Stat()
				if err != nil {
					return 0, 0, err
				}
				return dropReserve + tc.room - st.Size(), tc.unit, nil
			}
			var chunks dropChunks400
			for _, c := range tc.chunks {
				chunks = append(chunks, []byte(c))
			}
			name, err := saveDrop(dir, dir, "track.wav", &chunks)
			if tc.want {
				if name != "track.wav" || err != nil {
					t.Fatalf("name=%q error=%v", name, err)
				}
				got, e := os.ReadFile(filepath.Join(dir, name))
				if e != nil || string(got) != strings.Join(tc.chunks, "") {
					t.Fatalf("payload=%q error=%v", got, e)
				}
			} else {
				if name != "" || !errors.Is(err, errDropFull) {
					t.Errorf("accepted bytes beyond reserve or wrong error: name=%q err=%v", name, err)
				}
				if entries, e := os.ReadDir(dir); len(entries) != 0 || e != nil {
					t.Errorf("partial left: %v %v", entries, e)
				}
			}
		})
	}
}

// No final boundary: closing a multipart.Part by itself would drain the
// stream and wait indefinitely for the peer. Closing the rejected request
// first must release its reader and let the handler send the storage error.
func TestWiFiDropRejectsIncompletePartWithoutDraining(t *testing.T) {
	media := t.TempDir()
	if err := os.Mkdir(filepath.Join(media, "USB"), 0755); err != nil {
		t.Fatal(err)
	}
	s := New(Config{AccessToken: "c", MediaRoot: media, StateDir: t.TempDir()}, nil)
	defer s.Close()
	free := dropFreeBytes
	dropFreeBytes = func(*os.File) (int64, int64, error) { return dropReserve, 4096, nil }
	defer func() { dropFreeBytes = free }()
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	mw := multipart.NewWriter(pw)
	req := httptest.NewRequest("POST", "/api/drop?drive=USB", pr)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer c")
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); s.ServeHTTP(w, req) }()
	defer func() { pr.Close(); <-done }()
	writerStopped := make(chan error, 1)
	go func() {
		part, err := mw.CreateFormFile("file", "incomplete.flac")
		if err == nil {
			// Substantially more than mime/multipart's read buffer. Never send
			// a boundary; only a close on the rejected body releases the writer.
			_, err = part.Write(bytes.Repeat([]byte("x"), 1<<16))
		}
		writerStopped <- err
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler waited for the rest of a rejected file")
	}
	if w.Code != http.StatusInsufficientStorage {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	select {
	case err := <-writerStopped:
		if err != io.ErrClosedPipe {
			t.Fatalf("writer error = %v, want closed pipe", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler returned without closing the rejected request body")
	}
}
