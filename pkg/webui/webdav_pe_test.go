package webui

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// vbrNoXingMP3 is a VBR MP3 without a Xing header: hi frames at 128 kbit/s, then lo
// frames at 32 kbit/s. Its bitrate first changes past the 256 KiB a range probe reads.
func vbrNoXingMP3(hi, lo int) []byte {
	var b bytes.Buffer
	for range hi {
		b.Write([]byte{0xff, 0xfb, 0x90, 0}) // MPEG1 Layer III, 128 kbit/s, 44.1 kHz: 417 bytes
		b.Write(make([]byte, 417-4))
	}
	for range lo {
		b.Write([]byte{0xff, 0xfb, 0x10, 0}) // 32 kbit/s: 104 bytes
		b.Write(make([]byte, 104-4))
	}
	return b.Bytes()
}

// Once the gateway has the whole file, its measurement wins over the range-probe
// estimate the listing gave the row.
func TestWebDAVWholeFileLengthWinsOverTheEstimate(t *testing.T) {
	audio := vbrNoXingMP3(700, 1000) // 1700 frames: 44.408 s; a CBR estimate says 24.7 s
	const wholeMS = 1700 * 1152 * 1000 / 44100
	d := newFakeDAV(t, audio, nil)
	r := newWebDAVRig(t, "", "sources=\nscope=\nomni_source=0\nwebdav=1\n")
	views := r.change(t, serverChange{Action: "add", Name: "Studio", URL: d.srv.URL + "/music/"}, 200)
	row := r.tracks(t, r.open(t, scopeOf(views, "Studio"))["Root"])["intro"]
	if row == nil {
		t.Fatal("no intro row")
	}
	if dur, _ := row["duration"].(float64); dur != 24 {
		t.Fatalf("listing duration = %v, want the 24 s range-probe estimate", row["duration"])
	}
	id := rowID(row)
	if code, got := r.stream(t, id); code != http.StatusOK || len(got) != len(audio) {
		t.Fatalf("stream: HTTP %d, %d bytes", code, len(got))
	}
	if got := refOf(r.s.tidal, id).track.DurationMS; got < wholeMS-1 || got > wholeMS+1 {
		t.Fatalf("row length after the download = %d ms, want the whole file's %d ms", got, wholeMS)
	}
	var info gwItem
	tidalGet(t, r.gw.URL, fmt.Sprintf("/v1/tracks/%d", id), 200, &info)
	if dur, _ := info["duration"].(float64); dur != 44 {
		t.Fatalf("track info duration = %v, want 44", info["duration"])
	}
}

// A row is replaced only with the zero-length bug's mark: no stored length and a
// trackData analysis clearly shorter than the measured length.
func TestWebDAVRowReplacedOnlyWithTheBugsMark(t *testing.T) {
	libDir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(libDir, "stm.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE Track (id INTEGER PRIMARY KEY, uri TEXT, length INTEGER, isAnalyzed INTEGER);
		CREATE TABLE PerformanceData (trackId INTEGER PRIMARY KEY, trackData BLOB, beatData BLOB);
	`); err != nil {
		t.Fatal(err)
	}
	short := buildGatewayTestTrackData(44100, 44100*58)
	full := buildGatewayTestTrackData(44100, 44100*120)
	beat50 := buildGatewayTestBeatData(44100, 44100*120, 44100*50, 100) // grid ends at 50 s
	rows := []struct {
		id         int64
		length     any
		td, bd     []byte
		replace    bool
		reviewNote string
	}{
		{701, 120, nil, beat50, false, "stored length, no trackData, beatData 120 s with the last beat at 50 s"},
		{702, nil, nil, beat50, false, "no stored length but no trackData"},
		{703, 58, short, beat50, false, "stored length (short)"},
		{704, nil, short, beat50, true, "NULL length, 58 s analysis of 120 s"},
		{705, 0, short, nil, true, "zero length, 58 s analysis of 120 s"},
		{706, nil, full, beat50, false, "NULL length, full analysis"},
	}
	candidates := map[int64]int64{}
	for i, row := range rows {
		if _, err := db.Exec(`INSERT INTO Track (id, uri, length, isAnalyzed) VALUES (?, ?, ?, 1)`, i+1, fmt.Sprintf("streaming://TIDAL/Track/%d", row.id), row.length); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO PerformanceData (trackId, trackData, beatData) VALUES (?, ?, ?)`, i+1, row.td, row.bd); err != nil {
			t.Fatal(err)
		}
		candidates[row.id] = 120000
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	got := libraryShortAnalyzedWebDAV(libDir, candidates)
	for _, row := range rows {
		if got[row.id] != row.replace {
			t.Errorf("row %d (%s): replaced=%v, want %v", row.id, row.reviewNote, got[row.id], row.replace)
		}
	}
}

// The download failure log names the file without the track address's query string.
func TestWebDAVDownloadFailureLogHasNoQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PROPFIND" && strings.TrimSuffix(r.URL.Path, "/") == "/music" {
			io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)
			io.WriteString(w, davXML("/music/", "/music/q.mp3?token=href-secret"))
			return
		}
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	r := newWebDAVRig(t, "", "sources=\nscope=\nomni_source=0\nwebdav=1\n")
	views := r.change(t, serverChange{Action: "add", Name: "Studio", URL: srv.URL + "/music/"}, 200)
	row := r.tracks(t, r.open(t, scopeOf(views, "Studio"))["Root"])["q"]
	if row == nil {
		t.Fatal("no q row")
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	code, _ := r.stream(t, rowID(row))
	log.SetOutput(os.Stderr)
	if code == http.StatusOK {
		t.Fatal("the download did not fail")
	}
	line := buf.String()
	if !strings.Contains(line, "stream-sync: webdav download failed: track=q.mp3 reason=") || strings.Contains(line, "href-secret") {
		t.Fatalf("download failure log:\n%s", line)
	}
}

// A range probe that ends after the download was measured never replaces that
// measurement in the row (the provider's cache: TestSelfHostedWebDAVLateProbeKeepsTheWholeFileLength).
func TestWebDAVLateProbeNeverReplacesTheWholeFileLength(t *testing.T) {
	d := newFakeDAV(t, testMP3(200), nil)
	r := newWebDAVRig(t, "", "sources=\nscope=\nomni_source=0\nwebdav=1\n")
	views := r.change(t, serverChange{Action: "add", Name: "Studio", URL: d.srv.URL + "/music/"}, 200)
	id := rowID(r.tracks(t, r.open(t, scopeOf(views, "Studio"))["Root"])["intro"])
	g := r.s.tidal
	ref := refOf(g, id)
	g.setWebDAVDuration(id, ref, 44408, true)  // the download, measured
	g.setWebDAVDuration(id, ref, 24744, false) // the probe started before it, ending now
	if got := refOf(g, id); got.track.DurationMS != 44408 || !got.durFile {
		t.Fatalf("row after a late probe = %d ms (durFile %v), want 44408 from the whole file", got.track.DurationMS, got.durFile)
	}
}

// Startup compares an analysis only with a length measured on the whole file: a
// saved range estimate is not one.
func TestWebDAVStartupIgnoresASavedEstimate(t *testing.T) {
	d := newFakeDAV(t, testMP3(4600), nil)
	libDir := t.TempDir()
	oldLib := idFloorLibrary
	idFloorLibrary = libDir
	t.Cleanup(func() { idFloorLibrary = oldLib })
	db, err := sql.Open("sqlite", filepath.Join(libDir, "stm.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE Track (id INTEGER PRIMARY KEY, uri TEXT, length INTEGER, isAnalyzed INTEGER);
		CREATE TABLE PerformanceData (trackId INTEGER PRIMARY KEY, trackData BLOB, beatData BLOB);
	`); err != nil {
		t.Fatal(err)
	}
	td44 := buildGatewayTestTrackData(44100, 44100*44) // a complete 44 s analysis
	if _, err := db.Exec(`INSERT INTO Track (id, uri, length, isAnalyzed) VALUES (1, 'streaming://TIDAL/Track/801', NULL, 1), (2, 'streaming://TIDAL/Track/802', NULL, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO PerformanceData (trackId, trackData) VALUES (1, ?), (2, ?)`, td44, td44); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	uiDir, stateDir, dlDir := t.TempDir(), t.TempDir(), t.TempDir()
	srvID := "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(uiDir, "nas.json"), []byte(fmt.Sprintf(`{"webdav":[{"id":%q,"name":"Studio","url":%q,"enabled":true}]}`, srvID, d.srv.URL+"/music/")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(uiDir, "settings.conf"), []byte("sources=\nscope=\nomni_source=0\nwebdav=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// 801: a 120 s whole-file length, so 44 s is short; 802: a saved 120 s estimate.
	saved := fmt.Sprintf(`{"next":900,"webdavGridFix":1,"tracks":[{"id":801,"track":{"id":"%[1]s:/music/House/a.mp3","title":"a","provider":"webdav","durationMs":120000},"session":"webdav:%[1]s","durFile":true},{"id":802,"track":{"id":"%[1]s:/music/House/b.mp3","title":"b","provider":"webdav","durationMs":120000},"session":"webdav:%[1]s"}],"lists":[]}`, srvID)
	if err := os.WriteFile(filepath.Join(stateDir, "gateway-tracks.json"), []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	r := newWebDAVRigAt(t, uiDir, stateDir, dlDir)
	if got := refOf(r.s.tidal, 801); got.track.ID != "" {
		t.Fatalf("row 801 (whole-file length, short analysis) kept: %+v", got)
	}
	if got := refOf(r.s.tidal, 802); got.track.ID != srvID+":/music/House/b.mp3" {
		t.Fatalf("row 802 (saved estimate, complete analysis) lost its ID: %+v", got)
	}
}

// swapDAV is a WebDAV server with one file, /music/swap.mp3, whose listing reports
// its size; the file can be replaced at the same path.
type swapDAV struct {
	srv  *httptest.Server
	mu   sync.Mutex
	file []byte
}

func newSwapDAV(t *testing.T, file []byte) *swapDAV {
	d := &swapDAV{file: file}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		data := d.file
		d.mu.Unlock()
		switch r.Method {
		case "PROPFIND":
			io.Copy(io.Discard, r.Body)
			if strings.TrimSuffix(r.URL.Path, "/") != "/music" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprintf(w, `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:"><d:response><d:href>/music/</d:href><d:propstat><d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response><d:response><d:href>/music/swap.mp3</d:href><d:propstat><d:prop><d:resourcetype/><d:getcontentlength>%d</d:getcontentlength></d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response></d:multistatus>`, len(data))
		case http.MethodGet:
			w.Header().Set("Content-Type", "audio/mpeg")
			if strings.HasPrefix(r.Header.Get("Range"), "bytes=") {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", len(data)-1, len(data)))
				w.WriteHeader(http.StatusPartialContent)
			}
			w.Write(data)
		}
	}))
	t.Cleanup(d.srv.Close)
	return d
}

// A file replaced at the same path: an earlier download of the old file no longer
// sets the row's length once the server reports another size.
func TestWebDAVReplacedFileKeepsTheNewLength(t *testing.T) {
	d := newSwapDAV(t, testMP3(80)) // ~2.09 s
	r := newWebDAVRig(t, "", "sources=\nscope=\nomni_source=0\nwebdav=1\n")
	views := r.change(t, serverChange{Action: "add", Name: "Studio", URL: d.srv.URL + "/music/"}, 200)
	scope := scopeOf(views, "Studio")
	row := r.tracks(t, r.open(t, scope)["Root"])["swap"]
	if row == nil {
		t.Fatal("no swap row")
	}
	id := rowID(row)
	if code, _ := r.stream(t, id); code != http.StatusOK {
		t.Fatalf("stream: HTTP %d", code)
	}
	if got := refOf(r.s.tidal, id).track.DurationMS; got < 2000 || got > 2200 {
		t.Fatalf("length after the first download = %d ms, want ~2090", got)
	}
	d.mu.Lock()
	d.file = testMP3(240) // ~6.27 s, same path
	d.mu.Unlock()
	if dur, _ := r.tracks(t, r.lists(t)["Root"])["swap"]["duration"].(float64); dur != 6 {
		t.Fatalf("listing after the replacement = %v s, want 6", dur)
	}
	var info gwItem
	tidalGet(t, r.gw.URL, fmt.Sprintf("/v1/tracks/%d", id), 200, &info)
	if dur, _ := info["duration"].(float64); dur != 6 {
		t.Fatalf("track info after the replacement = %v s, want 6 (not the old download's 2)", info["duration"])
	}
}
