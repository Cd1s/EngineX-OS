package dbhealer

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestReviewS15InsertCost(t *testing.T) {
	for _, size := range [][2]int{{0, 0}, {10, 100}, {100, 100}, {200, 500}} {
		lists, perList := size[0], size[1]
		t.Run(fmt.Sprintf("%dlists_%dentities", lists, lists*perList), func(t *testing.T) {
			db, _ := newLibrary(t)
			if lists > 0 {
				const seq = "WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<?) "
				mustExec(t, db, seq+"INSERT INTO Track(id,path,isAnalyzed) SELECT i,printf('music/%d.mp3',i),0 FROM n", perList)
				mustExec(t, db, seq+"INSERT INTO Playlist(id,title,parentListId,isPersisted,isExplicitlyExported,nextListId) SELECT i,printf('Set %d',i),0,1,1,CASE i WHEN ? THEN 0 ELSE i+1 END FROM n", lists, lists)
				mustExec(t, db, seq+`INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId)
				  SELECT i,1+(i-1)/?,1+(i-1)%?,'test-library',CASE i%? WHEN 0 THEN 0 ELSE i+1 END FROM n`, lists*perList, perList, perList, perList)
			}
			changes := func() int64 {
				var n int64
				if err := db.QueryRow("SELECT total_changes()").Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			before := changes()
			var times []time.Duration
			for i := 0; i < 8; i++ {
				start := time.Now()
				n, err := HealPlaylistPersistence(db)
				elapsed := time.Since(start)
				if err != nil || n != 0 {
					t.Fatalf("fixed=%d err=%v", n, err)
				}
				if i > 0 {
					times = append(times, elapsed)
				}
			}
			sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
			t.Logf("min=%s median=%s max=%s rows_changed=%d", times[0], times[3], times[6], changes()-before)
			if changes() != before {
				t.Fatal("healthy input was written")
			}
		})
	}
}

func TestS15ReportCounterAndDirectHelpers(t *testing.T) {
	_, mount := seedStrippedDesktop500Library(t)

	r, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatalf("HealMountDataOnly failed: %v", err)
	}
	if r.PlaylistsPersisted != 4 {
		t.Fatalf("PlaylistsPersisted=%d, want 4 (report=%+v)", r.PlaylistsPersisted, r)
	}
	foundWarn := false
	for _, w := range r.Warnings {
		if w == "restored persistence flags on 4 playlists" {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected persistence warning, got %v", r.Warnings)
	}

	r2, err := HealMountDataOnly(mount, 0)
	if err != nil {
		t.Fatal(err)
	}
	if r2.PlaylistsPersisted != 0 {
		t.Fatalf("second pass PlaylistsPersisted=%d, want 0", r2.PlaylistsPersisted)
	}
	for _, w := range r2.Warnings {
		if strings.Contains(w, "restored persistence flags") {
			t.Fatalf("unexpected second-pass persistence warning: %q", w)
		}
	}

	// Direct HealPlaylistPersistence on an hm.db schema must also make zero edits.
	hmPath := filepath.Join(t.TempDir(), "hm.db")
	hdb, err := sql.Open("sqlite", hmPath)
	if err != nil {
		t.Fatal(err)
	}
	defer hdb.Close()
	ddl, err := os.ReadFile("../../docs/re-report/ENGINE-5.0.4-hm.db-schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, hdb, strings.ReplaceAll(string(ddl), "CREATE TABLE sqlite_sequence(name,seq);", ""))
	mustExec(t, hdb, "INSERT INTO Information(uuid,schemaVersionMajor,schemaVersionMinor,schemaVersionPatch) VALUES('hm',3,0,2)")
	mustExec(t, hdb, reviewTrack)
	mustExec(t, hdb, `INSERT INTO Playlist(id,title,parentListId,isPersisted,isExplicitlyExported,nextListId) VALUES(1,'History only',0,0,0,0);
		INSERT INTO PlaylistEntity(id,listId,trackId,databaseUuid,nextEntityId) VALUES(1,1,1,'hm',0);`)
	n, err := HealPlaylistPersistence(hdb)
	if err != nil || n != 0 {
		t.Fatalf("direct HealPlaylistPersistence(hm.db) got fixed=%d err=%v, want 0 nil", n, err)
	}
	if got := reviewFlags(t, hdb, 1); got != "0/0" {
		t.Fatalf("direct HealPlaylistPersistence(hm.db) changed flags to %s", got)
	}
}
