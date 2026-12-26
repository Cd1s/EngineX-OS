package dbhealer

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type historySong struct {
	analysed, edited int64
	bpm              sql.NullFloat64
	key              sql.NullInt64
	track, overview  []byte
	beats, cues      []byte
}

func songOf(t *testing.T, path string, id int) (s historySong) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRow(`SELECT IFNULL(t.isAnalyzed,0),t.lastEditTime,t.bpmAnalyzed,t.key,p.trackData,p.overviewWaveFormData,p.beatData,p.quickCues
		FROM Track t JOIN PerformanceData p ON p.trackId=t.id WHERE t.id=?`, id).Scan(&s.analysed, &s.edited, &s.bpm, &s.key, &s.track, &s.overview, &s.beats, &s.cues); err != nil {
		t.Fatal(path, id, err)
	}
	return s
}

// After thirty seconds of a song Engine copies its row into the history, once. When the analysis comes later, the next mount brings it: BPM, key, beat
// grid and waveform of the library's row, and nothing else of it. A row that is no copy of an analysed song of this library stays as it is, and the
// mount after it writes nothing.
func TestASongThatWasAnalysedAfterItWasPlayedIsAnalysedInTheHistory(t *testing.T) {
	mount, hm := stockHistoryMount(t)
	library := filepath.Join(filepath.Dir(hm), "m.db")
	full, bare := rawTrack(441000), rawTrack(0)
	grid, none := []byte("a grid that the library has"), []byte("a grid of nothing")
	for _, path := range []string{library, hm} {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		inHistory := path == hm
		if inHistory {
			mustExec(t, db, "INSERT OR IGNORE INTO Historylist(id,title,startTime,timezone,isDeleted) VALUES(1,'An evening',1700000000,'UTC',0)")
		}
		for i, c := range []struct {
			analysed bool   // in the library
			uuid     string // what the history says it is a copy of
			uri      string // the history's
		}{
			{true, "test-library", "streaming://TIDAL/Track/100"},
			{false, "test-library", "streaming://TIDAL/Track/101"},   // the library has none either
			{true, "another-library", "streaming://TIDAL/Track/102"}, // a song of another drive under the same number
			{true, "test-library", "streaming://TIDAL/Track/9"},      // another song has that number now
		} {
			id, uuid, uri := 100+i, "test-library", fmt.Sprintf("streaming://TIDAL/Track/%d", 100+i)
			analysed, bpm, key, blob, beats, cues := 1, any(127.5), 23, full, grid, []byte("cues of today")
			if inHistory {
				id, uuid, uri = 200+i, c.uuid, c.uri
			}
			if inHistory || !c.analysed {
				analysed, bpm, key, blob, beats = 0, nil, -1, bare, none
			}
			if inHistory {
				cues = []byte("cues of that evening")
			}
			mustExec(t, db, "INSERT INTO Track(id,uri,length,isAnalyzed,bpmAnalyzed,key,originTrackId,originDatabaseUuid) VALUES(?,?,60,?,?,?,?,?)", id, uri, analysed, bpm, key, 100+i, uuid)
			mustExec(t, db, "UPDATE PerformanceData SET trackData=?,overviewWaveFormData=?,beatData=?,quickCues=? WHERE trackId=?", blob, append([]byte("overview "), blob...), beats, cues, id)
			if inHistory {
				mustExec(t, db, "INSERT INTO HistorylistEntity(listId,trackId,startTime) VALUES(1,?,?)", id, 1700000000+id)
			}
		}
		mustExec(t, db, "UPDATE Track SET lastEditTime=id")
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// What the rest of the heal makes of such a row is not this test's: only what this step does.
	heal := func() int {
		t.Helper()
		db, err := Open(hm, false)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		n, err := healHistoryAnalysis(t.Context(), db, library)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := []historySong{songOf(t, hm, 200), songOf(t, hm, 201), songOf(t, hm, 202), songOf(t, hm, 203)}
	if n := heal(); n != 1 {
		t.Fatalf("%d songs, want one", n)
	}
	got, has := songOf(t, hm, 200), songOf(t, library, 100)
	if got.analysed != 1 || got.bpm != has.bpm || got.key != has.key || !bytes.Equal(got.track, has.track) || !bytes.Equal(got.overview, has.overview) || !bytes.Equal(got.beats, has.beats) {
		t.Errorf("not the library's analysis: %+v", got)
	}
	if !bytes.Equal(got.cues, before[0].cues) || got.edited != before[0].edited {
		t.Errorf("more than the analysis has changed: %q, last edit %d", got.cues, got.edited)
	}
	for i := 1; i < 4; i++ {
		if now := songOf(t, hm, 200+i); fmt.Sprint(now) != fmt.Sprint(before[i]) {
			t.Errorf("song %d has changed: %+v, it was %+v", i, now, before[i])
		}
	}
	bytesOf := func() []byte { b, _ := os.ReadFile(hm); return b }
	if was := bytesOf(); heal() != 0 || !bytes.Equal(was, bytesOf()) {
		t.Error("the second time wrote the history")
	}
	// As a part of the mount's heal it is reported.
	db, err := sql.Open("sqlite", hm)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE Track SET isAnalyzed=0,bpmAnalyzed=NULL,key=-1 WHERE id=200")
	db.Close()
	if r, err := HealMountDataOnly(mount, 1); err != nil || r.HistoryAnalysed != 1 || songOf(t, hm, 200).analysed != 1 {
		t.Fatalf("the mount: %+v, %v", r, err)
	}
}

// A library that cannot be read is no reason to touch the history: it stays where it is, and the songs wait.
func TestAHistoryIsNotPutAsideForItsLibrary(t *testing.T) {
	_, hm := stockHistoryMount(t)
	db, err := Open(hm, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mustExec(t, db, "INSERT INTO Track(id,uri,length,isAnalyzed,originTrackId,originDatabaseUuid) VALUES(200,'streaming://TIDAL/Track/100',60,0,100,'test-library')")
	broken := filepath.Join(t.TempDir(), "m.db")
	if err := os.WriteFile(broken, append([]byte("SQLite format 3\x00"), bytes.Repeat([]byte{0xee}, 8000)...), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, library := range []string{broken, filepath.Join(t.TempDir(), "none.db")} {
		var r Report
		historyAnalysis(t.Context(), db, library, &r)
		if r.HistoryAnalysed != 0 || len(r.Warnings) != 1 || len(r.QuarantinedDBs) != 0 {
			t.Errorf("%s: %+v", library, r)
		}
		var n int
		if err := db.QueryRow("SELECT count(*) FROM Track WHERE id=200 AND isAnalyzed=0").Scan(&n); err != nil || n != 1 {
			t.Errorf("the history: %d, %v", n, err)
		}
	}
}
