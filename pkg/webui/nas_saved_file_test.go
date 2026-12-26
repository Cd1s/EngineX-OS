package webui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testaudio"
	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// A server's WAV or AIFF on disk was not found again after a restart, so it was
// downloaded again (and was unavailable with the server off).
func TestSavedNASFileOfAnyFormatIsFoundAfterARestart(t *testing.T) {
	var flac bytes.Buffer
	if err := testaudio.FLAC(&flac, testaudio.Song(1)); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".wav", ".aiff", ".aac", ".flac"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "nas-0123"+ext)
			data := []byte("RIFF....WAVE some audio")
			if ext == ".flac" {
				data = flac.Bytes()
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			track := providers.Track{ID: "/music/set" + ext, Provider: "webdav"}
			start := func() *Jobs {
				j := NewJobs(Pipeline{Deemix: &deemixclient.Client{DownloadDir: dir}})
				t.Cleanup(j.Close)
				j.nasRoot = "root-1"
				return j
			}
			start().putFile(trackKey(track), fetched{track, &deemixclient.Download{Path: path}})
			got := start().File(track)
			if got == "" {
				t.Fatalf("saved %s file not found after a restart", ext)
			}
			if st, err := os.Stat(got); err != nil || st.Size() != int64(len(data)) {
				t.Fatalf("found %q: %v", got, err)
			}
		})
	}
}

// An error page that an earlier version has kept under a song's name is no song: it goes away, and the server is asked again. What is a song stays,
// also when Inspect does not know its kind.
func TestSavedNASFileThatIsNoSongGoes(t *testing.T) {
	mp3 := func(layer byte) []byte { // two frames and a bit
		return bytes.Repeat(append([]byte{0xff, 0xe0 | 0x18 | layer<<1 | 1, 0x90, 0}, make([]byte, 413)...), 3)
	}
	for _, c := range []struct {
		name, ext string
		data      []byte
		song      bool
	}{
		{"a page", ".mp3", []byte("<html><body>Sign in</body></html>"), false},
		{"a page", ".wav", []byte("<html><body>Sign in</body></html>"), false},
		{"a message", ".aac", []byte(`{"error":"token expired"}`), false},
		{"plain words", ".mp3", []byte("Access denied"), false},
		{"zeros", ".mp3", make([]byte, 100_000), false},
		{"half of something else", ".flac", bytes.Repeat([]byte{0x9c, 3, 0x41, 0}, 9000), false},
		{"something in front of the first frame", ".mp3", append(bytes.Repeat([]byte{1, 2}, 2000), mp3(1)...), true},
		{"MPEG layer II", ".mp3", mp3(2), true},
		{"a PDF", ".wav", append([]byte("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n"), make([]byte, 9000)...), false},
		{"a ZIP", ".aiff", append([]byte("PK\x03\x04"), make([]byte, 9000)...), false},
		{"a picture", ".m4a", append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 9000)...), false},
		{"AAC without a box around it", ".aac", bytes.Repeat(append([]byte{0xff, 0xf1, 0x50, 0x80}, make([]byte, 300)...), 9), true},
		{"a long WAV", ".wav", append([]byte("RF64\xff\xff\xff\xffWAVEds64"), make([]byte, 9000)...), true},
		{"an M4A", ".m4a", append([]byte("\x00\x00\x00\x20ftypM4A "), make([]byte, 9000)...), true},
		{"a WAV", ".mp3", testaudio.WAV(testaudio.Song(1)), true},
		{"a kind that nobody here knows", ".wma", bytes.Repeat([]byte{0x30, 0x26, 0xb2, 0x75, 0}, 900), true},
	} {
		t.Run(c.name+c.ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "nas-0123"+c.ext)
			if err := os.WriteFile(path, c.data, 0o644); err != nil {
				t.Fatal(err)
			}
			j := NewJobs(Pipeline{Deemix: &deemixclient.Client{DownloadDir: filepath.Dir(path)}})
			t.Cleanup(j.Close)
			dl, err := j.finishDownloadedTrack(path)
			if (err == nil) != c.song || (dl != nil) != c.song {
				t.Fatal(dl, err)
			}
			if left, _ := os.ReadDir(filepath.Dir(path)); (len(left) == 1) != c.song {
				t.Fatal("left:", left)
			}
		})
	}
}
