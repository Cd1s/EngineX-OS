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
