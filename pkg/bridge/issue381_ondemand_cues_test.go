package bridge

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testfixture"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
	"github.com/Cd1s/EngineX-OS/pkg/rbstate"
)

func TestOnDemandReexportSyncsUntouchedCuesAndKeepsDeckEdits(t *testing.T) {
	base := t.TempDir()
	t.Setenv(rbstate.StageEnv, filepath.Join(base, "stage"))
	mount := filepath.Join(base, "stick")
	testfixture.LargeExport(t, mount, 2)
	fix3WritePlainOneLibrary(t, mount)

	onePath := filepath.Join(mount, "PIONEER", "rekordbox", "exportLibrary.db")
	odb, err := sql.Open("sqlite", onePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := odb.Exec(`
		INSERT INTO cue(cue_id, content_id, kind, inUsec, outUsec, cueComment) VALUES
		(1, 1, 1, 5000000, -1, 'Intro'),
		(2, 2, 1, 5000000, -1, 'Intro');
	`); err != nil {
		_ = odb.Close()
		t.Fatal(err)
	}
	_ = odb.Close()

	mountNow(t, mount, MountOptions{OnDemand: true})
	s := snapshot(t, mount)
	stage, err := rbstate.OpenStage(s.LibraryUUID)
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()

	db, err := sql.Open("sqlite", "file:"+filepath.Join(dbDir(mount), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	oneKey := rbstate.FoldPath(testfixture.LargeTrackPath(1))
	twoKey := rbstate.FoldPath(testfixture.LargeTrackPath(2))
	oneID := s.Tracks[oneKey].EngineID
	twoID := s.Tracks[twoKey].EngineID

	// Simulate on-demand deck load for track one (untouched since load, recorded in filled.jsonl)
	// and track two (loaded, then DJ edited hot cue 1 on the deck).
	var oneOrigCues, twoDeckCues []byte
	for _, tc := range []struct {
		key      string
		id       int64
		deckEdit bool
	}{
		{oneKey, oneID, false},
		{twoKey, twoID, true},
	} {
		var curCues, curLoops []byte
		if err := db.QueryRow(`SELECT quickCues, loops FROM PerformanceData WHERE trackId=?`, tc.id).Scan(&curCues, &curLoops); err != nil {
			t.Fatal(err)
		}
		beats := []byte("fake-beats-blob")
		cues := curCues
		if tc.deckEdit {
			cues = recodeCues(t, curCues, func(raw []byte) {
				// Shift cue 0 position so it no longer matches filled.jsonl / t.Synced.
				binary.BigEndian.PutUint64(raw[8+1+int(raw[8]):], math.Float64bits(99999))
			})
			twoDeckCues = cues
		} else {
			oneOrigCues = curCues
		}
		if _, err := db.Exec(`UPDATE PerformanceData SET trackData=?,overviewWaveFormData=?,beatData=?,quickCues=?,thirdPartySourceId=NULL WHERE trackId=?`,
			[]byte("td"), []byte("ov"), beats, cues, tc.id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE Track SET isAnalyzed=1 WHERE id=?`, tc.id); err != nil {
			t.Fatal(err)
		}
		wr := enginedb.WrittenDigest(beats, curCues, curLoops)
		f, err := os.OpenFile(filepath.Join(stage.Dir(), "filled.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		_, err = fmt.Fprintf(f, `{"id":%d,"k":%q,"wr":%q,"v":%d,"w":%q,"at":1795570000}`+"\n",
			tc.id, tc.key, base64.StdEncoding.EncodeToString(wr), rbstate.Rules, s.Tracks[tc.key].Row)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Re-export from rekordbox with a new Hot Cue 2 on both tracks.
	odb, err = sql.Open("sqlite", onePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := odb.Exec(`
		INSERT INTO cue(cue_id, content_id, kind, inUsec, outUsec, cueComment) VALUES
		(3, 1, 2, 12345000, -1, 'Drop'),
		(4, 2, 2, 12345000, -1, 'Drop');
	`); err != nil {
		_ = odb.Close()
		t.Fatal(err)
	}
	_ = odb.Close()

	mountNow(t, mount, MountOptions{OnDemand: true})
	afterSnap := snapshot(t, mount)

	// Track one (not edited on deck) must be reset to an untouched stub with the new cues and isAnalyzed=0
	// so the next deck load fetches the updated cues and ANLZ data.
	var td, bd, ov, qc []byte
	var mark sql.NullInt64
	var analyzed int
	if err := db.QueryRow(`SELECT p.trackData,p.beatData,p.overviewWaveFormData,p.quickCues,p.thirdPartySourceId,t.isAnalyzed
		FROM PerformanceData p JOIN Track t ON t.id=p.trackId WHERE t.id=?`, oneID).Scan(&td, &bd, &ov, &qc, &mark, &analyzed); err != nil {
		t.Fatal(err)
	}
	if len(td) != 0 || len(bd) != 0 || len(ov) != 0 || analyzed != 0 || !mark.Valid || mark.Int64 != 1 {
		t.Fatalf("track one not reset to untouched stub: td=%d bd=%d ov=%d analyzed=%d mark=%+v", len(td), len(bd), len(ov), analyzed, mark)
	}
	if bytes.Equal(qc, oneOrigCues) {
		t.Fatal("track one quickCues still holds old cues after rekordbox re-export")
	}
	if tr := afterSnap.Tracks[oneKey]; tr.Perf != rbstate.PerfNone || tr.Written != nil {
		t.Fatalf("track one snapshot state = (%v, %x), want (PerfNone, nil)", tr.Perf, tr.Written)
	}

	// Track two (edited on deck) must preserve the DJ's deck cues and stay analyzed.
	var twoQC []byte
	var twoAnalyzed int
	if err := db.QueryRow(`SELECT p.quickCues,t.isAnalyzed FROM PerformanceData p JOIN Track t ON t.id=p.trackId WHERE t.id=?`, twoID).Scan(&twoQC, &twoAnalyzed); err != nil {
		t.Fatal(err)
	}
	if twoAnalyzed != 1 || !bytes.Equal(twoQC, twoDeckCues) {
		t.Fatalf("track two deck edits were not preserved: analyzed=%d qcMatch=%v", twoAnalyzed, bytes.Equal(twoQC, twoDeckCues))
	}
	if tr := afterSnap.Tracks[twoKey]; tr.Perf != rbstate.PerfDeck {
		t.Fatalf("track two snapshot Perf = %v, want PerfDeck", tr.Perf)
	}
}
