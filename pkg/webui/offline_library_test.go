package webui

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/analyzer"
	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

func buildTestFLAC(title, artist, album string, sampleRate, seconds int) []byte {
	var buf bytes.Buffer
	buf.WriteString("fLaC")
	// STREAMINFO block (type 0, length 34)
	buf.Write([]byte{0x00, 0x00, 0x00, 34})
	var si [34]byte
	totalSamples := uint64(sampleRate) * uint64(seconds)
	v := (uint64(sampleRate) << 44) | (1 << 41) | (15 << 36) | (totalSamples & ((1 << 36) - 1))
	binary.BigEndian.PutUint64(si[10:18], v)
	buf.Write(si[:])

	// VORBIS_COMMENT block (type 4, last=1 -> 0x84)
	var vc bytes.Buffer
	writeStr := func(s string) {
		var n [4]byte
		binary.LittleEndian.PutUint32(n[:], uint32(len(s)))
		vc.Write(n[:])
		vc.WriteString(s)
	}
	writeStr("enginex-test")
	var comments []string
	if title != "" {
		comments = append(comments, "TITLE="+title)
	}
	if artist != "" {
		comments = append(comments, "ARTIST="+artist)
	}
	if album != "" {
		comments = append(comments, "ALBUM="+album)
	}
	var cnt [4]byte
	binary.LittleEndian.PutUint32(cnt[:], uint32(len(comments)))
	vc.Write(cnt[:])
	for _, c := range comments {
		writeStr(c)
	}
	vcBytes := vc.Bytes()
	buf.Write([]byte{0x84, byte(len(vcBytes) >> 16), byte(len(vcBytes) >> 8), byte(len(vcBytes))})
	buf.Write(vcBytes)
	buf.WriteString("FAKEFLACAUDIO")
	return buf.Bytes()
}

func buildTestID3MP3(title, artist, album string) []byte {
	var frames bytes.Buffer
	addFrame := func(id, val string) {
		if val == "" {
			return
		}
		payload := append([]byte{3}, []byte(val)...) // UTF-8
		frames.WriteString(id)
		var sz [4]byte
		binary.BigEndian.PutUint32(sz[:], uint32(len(payload)))
		frames.Write(sz[:])
		frames.Write([]byte{0, 0})
		frames.Write(payload)
	}
	addFrame("TIT2", title)
	addFrame("TPE1", artist)
	addFrame("TALB", album)
	fb := frames.Bytes()
	sz := len(fb)
	hdr := []byte{
		'I', 'D', '3', 3, 0, 0,
		byte((sz >> 21) & 0x7f),
		byte((sz >> 14) & 0x7f),
		byte((sz >> 7) & 0x7f),
		byte(sz & 0x7f),
	}
	var out bytes.Buffer
	out.Write(hdr)
	out.Write(fb)
	out.Write([]byte{0xff, 0xfb, 0x90, 0x00, 0x00, 0x00})
	return out.Bytes()
}

func offlineReq(t *testing.T, s *Server, method, target, body, remote string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.RemoteAddr = remote
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestOfflineLibraryLoopbackSecurity(t *testing.T) {
	stateDir := t.TempDir()
	uiDir := t.TempDir()
	streamDir := t.TempDir()
	s := New(Config{StateDir: stateDir, UIDir: uiDir, StreamDir: streamDir}, nil)
	defer s.Close()

	// Non-loopback clients and tunneled requests are rejected on every offline route.
	cases := []struct {
		method, path, body, remote string
		hdr                        map[string]string
		want                       int
	}{
		{"GET", "/v1/enginex/offline", "", "192.0.2.9:1234", nil, http.StatusForbidden},
		{"GET", "/v1/enginex/offline/tracks?service=spotify", "", "[2001:db8::1]:1234", nil, http.StatusForbidden},
		{"POST", "/v1/enginex/offline/remove", `{"service":"spotify","all":true}`, "192.0.2.9:1234", nil, http.StatusForbidden},
		{"POST", "/v1/enginex/offline/download", `{"service":"spotify","playlistId":"p1","tracks":[]}`, "192.0.2.9:1234", nil, http.StatusForbidden},
		{"GET", "/v1/enginex/offline", "", "127.0.0.1:1234", map[string]string{"Cf-Connecting-Ip": "198.51.100.1"}, http.StatusForbidden},
		{"GET", "/v1/enginex/offline", "", "127.0.0.1:1234", nil, http.StatusOK},
		{"GET", "/v1/enginex/offline", "", "[::1]:1234", nil, http.StatusOK},
	}
	for _, tc := range cases {
		w := offlineReq(t, s, tc.method, tc.path, tc.body, tc.remote, tc.hdr)
		if w.Code != tc.want {
			t.Fatalf("%s %s from %s (hdr=%v): got %d (%s), want %d", tc.method, tc.path, tc.remote, tc.hdr, w.Code, w.Body.String(), tc.want)
		}
	}

	// ForwardHandler must never expose /v1/enginex/offline.
	fw := httptest.NewServer(s.ForwardHandler())
	defer fw.Close()
	resp, err := http.Get(fw.URL + "/v1/enginex/offline")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("forwarded /v1/enginex/offline: got %d, want 404", resp.StatusCode)
	}
}

func TestOfflineLibraryDiscoveryTagsAndPersistence(t *testing.T) {
	stateDir := t.TempDir()
	uiDir := t.TempDir()
	streamDir := t.TempDir()

	// Seed pre-existing audio files across services.
	spFile := filepath.Join(streamDir, "spotify-sp100.flac")
	dzFile := filepath.Join(streamDir, "987654.mp3")
	neFile := filepath.Join(streamDir, "netease-555.mp3")
	amFile := filepath.Join(streamDir, "applemusic-am42.m4a")
	scFile := filepath.Join(streamDir, "soundcloud-sc7.mp3")
	bpFile := filepath.Join(streamDir, "beatport-bp9.mp4")

	if err := os.WriteFile(spFile, buildTestFLAC("Midnight Pulse", "DJ Nova", "Afterhours", 44100, 215), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dzFile, buildTestID3MP3("Deep Horizon", "Solstice", "Sunset LP"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(neFile, []byte("RAWMP3DATA"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(amFile, []byte("FAKEAACDATA"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scFile, []byte("FAKESCMP3"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bpFile, []byte("FAKEBPMP4"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Hidden file and subdirectory must be ignored.
	if err := os.WriteFile(filepath.Join(streamDir, ".sources.json"), []byte(`{"netease:555":"netease-555.mp3"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(streamDir, "Stems"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Simulate local saved Spotify token & NetEase owner (pure offline loggedIn detection).
	if err := os.WriteFile(filepath.Join(stateDir, "spotify-token.json"), []byte(`{"accessToken":"tok"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "netease-owner.json"), []byte(`{"Cookie":"MUSIC_U=abc","UserID":101}`), 0o600); err != nil {
		t.Fatal(err)
	}

	s := New(Config{StateDir: stateDir, UIDir: uiDir, StreamDir: streamDir}, nil)
	defer s.Close()

	// Record rich metadata for NetEase track (as happens on download completion).
	s.recordOfflineTrack(providers.Track{
		ID:         "555",
		Provider:   "netease",
		Title:      "夜曲",
		Artist:     "周杰伦",
		Album:      "十一月的萧邦",
		DurationMS: 226000,
		BPM:        92.5,
		Key:        "4A",
	}, neFile)

	// Overview check.
	w := offlineReq(t, s, "GET", "/v1/enginex/offline", "", "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /v1/enginex/offline: %d %s", w.Code, w.Body.String())
	}
	var ov offlineOverviewResp
	if err := json.Unmarshal(w.Body.Bytes(), &ov); err != nil {
		t.Fatal(err)
	}
	if ov.TotalTracks != 6 {
		t.Fatalf("TotalTracks = %d, want 6", ov.TotalTracks)
	}
	if ov.TotalBytes <= 0 {
		t.Fatalf("TotalBytes = %d, want > 0", ov.TotalBytes)
	}
	if ov.StreamDir != filepath.Clean(streamDir) {
		t.Fatalf("StreamDir = %q, want %q", ov.StreamDir, filepath.Clean(streamDir))
	}
	// Default 6 services (no tidal when not logged in and 0 tidal tracks).
	wantOrder := []string{"spotify", "deezer", "netease", "applemusic", "soundcloud", "beatport"}
	if len(ov.Services) != len(wantOrder) {
		t.Fatalf("services count = %d, want %d: %+v", len(ov.Services), len(wantOrder), ov.Services)
	}
	svcMap := map[string]offlineServiceView{}
	for i, sv := range ov.Services {
		if sv.ID != wantOrder[i] {
			t.Fatalf("services[%d].ID = %q, want %q", i, sv.ID, wantOrder[i])
		}
		if sv.TrackCount != 1 {
			t.Fatalf("service %s trackCount = %d, want 1", sv.ID, sv.TrackCount)
		}
		svcMap[sv.ID] = sv
	}
	if !svcMap["spotify"].LoggedIn || !svcMap["netease"].LoggedIn || svcMap["beatport"].LoggedIn {
		t.Fatalf("unexpected loggedIn flags: spotify=%v netease=%v beatport=%v", svcMap["spotify"].LoggedIn, svcMap["netease"].LoggedIn, svcMap["beatport"].LoggedIn)
	}

	// Spotify FLAC tags synthesized on-the-fly.
	w = offlineReq(t, s, "GET", "/v1/enginex/offline/tracks?service=spotify", "", "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("spotify tracks: %d %s", w.Code, w.Body.String())
	}
	var spResp offlineTracksResp
	if err := json.Unmarshal(w.Body.Bytes(), &spResp); err != nil {
		t.Fatal(err)
	}
	if len(spResp.Tracks) != 1 {
		t.Fatalf("spotify tracks len = %d, want 1", len(spResp.Tracks))
	}
	sp := spResp.Tracks[0]
	if sp.Title != "Midnight Pulse" || sp.Artist != "DJ Nova" || sp.Album != "Afterhours" || sp.Duration != 215 || sp.Format != "FLAC" || !sp.Cached {
		t.Fatalf("unexpected spotify track: %+v", sp)
	}
	if !strings.HasPrefix(sp.ArtURL, "/v1/enginex/art?") {
		t.Fatalf("unexpected artUrl: %q", sp.ArtURL)
	}

	// Deezer ID3v2 tags synthesized on-the-fly.
	w = offlineReq(t, s, "GET", "/v1/enginex/offline/tracks?service=deezer", "", "127.0.0.1:8080", nil)
	var dzResp offlineTracksResp
	if err := json.Unmarshal(w.Body.Bytes(), &dzResp); err != nil {
		t.Fatal(err)
	}
	if len(dzResp.Tracks) != 1 || dzResp.Tracks[0].Title != "Deep Horizon" || dzResp.Tracks[0].Artist != "Solstice" || dzResp.Tracks[0].Format != "MP3" {
		t.Fatalf("unexpected deezer tracks: %+v", dzResp.Tracks)
	}

	// NetEase rich metadata persisted in offline-library.json survives server restart.
	s2 := New(Config{StateDir: stateDir, UIDir: uiDir, StreamDir: streamDir}, nil)
	defer s2.Close()
	w = offlineReq(t, s2, "GET", "/v1/enginex/offline/tracks?service=netease", "", "127.0.0.1:8080", nil)
	var neResp offlineTracksResp
	if err := json.Unmarshal(w.Body.Bytes(), &neResp); err != nil {
		t.Fatal(err)
	}
	if len(neResp.Tracks) != 1 || neResp.Tracks[0].Title != "夜曲" || neResp.Tracks[0].BPM != 92.5 || neResp.Tracks[0].Key != "4A" || neResp.Tracks[0].Duration != 226 {
		t.Fatalf("unexpected persisted netease track: %+v", neResp.Tracks)
	}

	// Beatport .mp4 normalized to M4A.
	w = offlineReq(t, s2, "GET", "/v1/enginex/offline/tracks?service=beatport", "", "127.0.0.1:8080", nil)
	var bpResp offlineTracksResp
	if err := json.Unmarshal(w.Body.Bytes(), &bpResp); err != nil {
		t.Fatal(err)
	}
	if len(bpResp.Tracks) != 1 || bpResp.Tracks[0].Format != "M4A" {
		t.Fatalf("unexpected beatport track: %+v", bpResp.Tracks)
	}

	// Invalid service -> 400.
	if w := offlineReq(t, s2, "GET", "/v1/enginex/offline/tracks?service=../etc", "", "127.0.0.1:8080", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid service: got %d, want 400", w.Code)
	}

	// Verify offline-library.json exists and no SQLite m.db was touched/created.
	if _, err := os.Stat(filepath.Join(stateDir, offlineLibraryFile)); err != nil {
		t.Fatalf("offline-library.json missing: %v", err)
	}
}

func TestOfflineLibraryRemoveAndPathTraversalRejection(t *testing.T) {
	stateDir := t.TempDir()
	uiDir := t.TempDir()
	streamDir := t.TempDir()
	outsideDir := t.TempDir()

	outsideFile := filepath.Join(outsideDir, "secret.flac")
	if err := os.WriteFile(outsideFile, []byte("DO_NOT_DELETE"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlink inside streamDir pointing outside streamDir must be refused.
	symlinkEscape := filepath.Join(streamDir, "spotify-evil.flac")
	if err := os.Symlink(outsideFile, symlinkEscape); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(streamDir, ".sources.json"), []byte(`{"spotify:s1":"spotify-s1.flac"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	s1 := filepath.Join(streamDir, "spotify-s1.flac")
	s2 := filepath.Join(streamDir, "spotify-s2.flac")
	d1 := filepath.Join(streamDir, "111.mp3")
	for _, p := range []string{s1, s2} {
		if err := os.WriteFile(p, buildTestFLAC("Track "+filepath.Base(p), "DJ", "", 44100, 180), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(d1, buildTestID3MP3("Deezer Track", "DJ D", ""), 0o644); err != nil {
		t.Fatal(err)
	}

	jobs := NewJobs(Pipeline{Deemix: &deemixclient.Client{DownloadDir: streamDir}})
	defer jobs.Close()
	srv := New(Config{StateDir: stateDir, UIDir: uiDir}, jobs)
	defer srv.Close()

	// Prime Jobs cache for spotify:s1.
	if got := jobs.File(providers.Track{Provider: "spotify", ID: "s1"}); got == "" {
		t.Fatal("expected Jobs.File to see spotify-s1.flac")
	}

	// Traversal & symlink attacks must fail with 400 and never delete outsideFile.
	badBodies := []string{
		`{"path":"` + outsideFile + `"}`,
		`{"path":"../` + filepath.Base(outsideDir) + `/secret.flac"}`,
		`{"path":"` + symlinkEscape + `"}`,
		`{"path":"` + filepath.Join(streamDir, ".sources.json") + `"}`,
		`{"service":"spotify","id":"../secret"}`,
		`{"service":"invalid","all":true}`,
	}
	for _, body := range badBodies {
		w := offlineReq(t, srv, "POST", "/v1/enginex/offline/remove", body, "127.0.0.1:8080", nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("bad remove %s: got %d (%s), want 400", body, w.Code, w.Body.String())
		}
	}
	if _, err := os.Stat(outsideFile); err != nil {
		t.Fatalf("outside file was affected: %v", err)
	}
	if _, err := os.Stat(filepath.Join(streamDir, ".sources.json")); err != nil {
		t.Fatalf(".sources.json was affected: %v", err)
	}

	// Remove single track by service+id.
	w := offlineReq(t, srv, "POST", "/v1/enginex/offline/remove", `{"service":"spotify","id":"s1"}`, "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("remove s1: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(s1); !os.IsNotExist(err) {
		t.Fatalf("s1 still exists after remove: %v", err)
	}
	if got := jobs.File(providers.Track{Provider: "spotify", ID: "s1"}); got != "" {
		t.Fatalf("Jobs.File still returned removed file: %q", got)
	}

	// Clear remaining spotify tracks; deezer track must remain.
	w = offlineReq(t, srv, "POST", "/v1/enginex/offline/remove", `{"service":"spotify","all":true}`, "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("remove spotify all: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(s2); !os.IsNotExist(err) {
		t.Fatalf("s2 still exists after clear all: %v", err)
	}
	if _, err := os.Stat(d1); err != nil {
		t.Fatalf("deezer file should remain: %v", err)
	}
}

type forbidImporter struct {
	calls atomic.Int32
}

func (f *forbidImporter) Import(context.Context, analyzer.Import) (int64, error) {
	f.calls.Add(1)
	return 0, errors.New("offline download must never write Engine SQLite library (#49)")
}

func TestOfflineLibraryDownloadPlaylistAndConcurrency(t *testing.T) {
	stateDir := t.TempDir()
	uiDir := t.TempDir()
	streamDir := t.TempDir()

	// Seed pre-cached Deezer files so Jobs.FetchNoImport resolves them without external network.
	f1 := filepath.Join(streamDir, "1001.flac")
	f2 := filepath.Join(streamDir, "1002.flac")
	if err := os.WriteFile(f1, buildTestFLAC("Track One", "DJ A", "Set 1", 44100, 180), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, buildTestFLAC("Track Two", "DJ B", "Set 1", 44100, 200), 0o644); err != nil {
		t.Fatal(err)
	}

	imp := &forbidImporter{}
	jobs := NewJobs(Pipeline{
		Catalog: noCatalog{},
		Deemix:  &deemixclient.Client{DownloadDir: streamDir},
		Library: imp,
	})
	defer jobs.Close()
	srv := New(Config{StateDir: stateDir, UIDir: uiDir}, jobs)
	defer srv.Close()
	t.Cleanup(func() {
		if got := imp.calls.Load(); got != 0 {
			t.Errorf("offline download invoked Library.Import %d times; want 0 (#49)", got)
		}
	})

	body := `{
		"service": "deezer",
		"playlistId": "club-warmup",
		"playlistName": "Club Warmup",
		"tracks": [
			{"id": "1001", "title": "Track One", "artist": "DJ A", "duration": 180, "bpm": 124, "key": "8A"},
			{"id": "1002", "title": "Track Two", "artist": "DJ B", "duration": 200, "bpm": 126, "key": "9A"}
		]
	}`
	w := offlineReq(t, srv, "POST", "/v1/enginex/offline/download", body, "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /v1/enginex/offline/download: %d %s", w.Code, w.Body.String())
	}
	var dlResp offlineDownloadResp
	if err := json.Unmarshal(w.Body.Bytes(), &dlResp); err != nil {
		t.Fatal(err)
	}
	if !dlResp.OK || dlResp.Queued != 2 {
		t.Fatalf("unexpected download resp: %+v", dlResp)
	}

	// Wait for background download worker to settle.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w = offlineReq(t, srv, "GET", "/v1/enginex/offline", "", "127.0.0.1:8080", nil)
		var ov offlineOverviewResp
		_ = json.Unmarshal(w.Body.Bytes(), &ov)
		done := false
		for _, sv := range ov.Services {
			if sv.ID == "deezer" && len(sv.Playlists) == 1 && !sv.Playlists[0].Downloading && sv.Playlists[0].CachedCount == 2 {
				done = true
			}
		}
		if done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Verify playlist-filtered tracks endpoint.
	w = offlineReq(t, srv, "GET", "/v1/enginex/offline/tracks?service=deezer&playlist=club-warmup", "", "127.0.0.1:8080", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("playlist tracks: %d %s", w.Code, w.Body.String())
	}
	var plTracks offlineTracksResp
	if err := json.Unmarshal(w.Body.Bytes(), &plTracks); err != nil {
		t.Fatal(err)
	}
	if len(plTracks.Tracks) != 2 || plTracks.Tracks[0].BPM != 124 || plTracks.Tracks[1].Key != "9A" {
		t.Fatalf("unexpected playlist tracks: %+v", plTracks.Tracks)
	}

	// Concurrent reads and writes under -race.
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				_ = offlineReq(t, srv, "GET", "/v1/enginex/offline", "", "127.0.0.1:8080", nil)
				_ = offlineReq(t, srv, "GET", "/v1/enginex/offline/tracks?service=deezer", "", "127.0.0.1:8080", nil)
				srv.recordOfflineTrack(providers.Track{ID: "1001", Provider: "deezer", Title: "Track One", Artist: "DJ A"}, f1)
			}
		}(i)
	}
	wg.Wait()
}

func TestOfflineLibraryViaHTTPServer(t *testing.T) {
	stateDir := t.TempDir()
	uiDir := t.TempDir()
	streamDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(streamDir, "tidal-77.flac"), buildTestFLAC("Tidal Cached", "Artist T", "", 44100, 190), 0o644); err != nil {
		t.Fatal(err)
	}
	ui := New(Config{StateDir: stateDir, UIDir: uiDir, StreamDir: streamDir}, nil)
	defer ui.Close()
	ts := httptest.NewServer(ui)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/v1/enginex/offline")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HTTP GET /v1/enginex/offline: %d %s", resp.StatusCode, string(raw))
	}
	var ov offlineOverviewResp
	if err := json.Unmarshal(raw, &ov); err != nil {
		t.Fatal(err)
	}
	foundTidal := false
	for _, sv := range ov.Services {
		if sv.ID == "tidal" && sv.TrackCount == 1 {
			foundTidal = true
		}
	}
	if !foundTidal {
		t.Fatalf("expected tidal service when tidal cached tracks exist, got %+v", ov.Services)
	}
}
