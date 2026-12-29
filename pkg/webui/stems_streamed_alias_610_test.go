package webui

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// #610 No. 76: hard-linked downloads with distinct import names can have
// distinct Engine rows and Stems files. A successful Delete for one must
// remove only that row's list entries, not the other row's usable Stems.
// The same import path in two service lists is still removed from both.
func TestDeleteStreamedStemsPreservesIndependentHardlink_610(t *testing.T) {
	g := newSMRig(t)
	music := filepath.Join(g.media, "SD_DJ", "Music")
	first := filepath.Join(music, "Other.flac")
	second := filepath.Join(music, "Second.flac")
	if err := os.Link(first, second); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(g.media, "SD_DJ", "Engine Library")
	db, err := sql.Open("sqlite", filepath.Join(lib, "Database2", "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO Track(id, path, filename, title, artist, album, originTrackId, originDatabaseUuid) VALUES(2, '../Music/Second.flac', 'Second.flac', 'Second', 'Someone', '', 2, ?)`, smSDUUID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	stem2 := filepath.Join(lib, "Stems", "2 "+smSDUUID+".stems")
	if err := os.WriteFile(stem2, []byte("second-stems"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, e := range []struct {
		scope, id, path string
	}{
		{"deezer", "remove", first},
		{"tidal", "remove-alias", first},
		{"soundcloud", "keep", second},
	} {
		if err := g.s.addStemmed(e.scope, stemmedTrack{Track: providers.Track{Provider: e.scope, ID: e.id}, Path: e.path}); err != nil {
			t.Fatal(err)
		}
	}
	g.post(t, fmt.Sprintf(`{"action":"delete","items":[{"libraryUuid":%q,"trackId":1}]}`, smSDUUID))
	w := g.do(smReq("GET", "/v1/enginex/stems/requests/next", "", ""))
	var next struct {
		Request *smQueued `json:"request"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &next) != nil || next.Request == nil || next.Request.TrackID != 1 {
		t.Fatalf("next = %d %s", w.Code, w.Body.String())
	}
	if err := os.Remove(filepath.Join(lib, "Stems", "1 "+smSDUUID+".stems")); err != nil {
		t.Fatal(err)
	}
	w = g.do(smReq("POST", "/v1/enginex/stems/requests/result", fmt.Sprintf(`{"id":%q,"status":"done"}`, next.Request.ID), ""))
	if w.Code != 200 {
		t.Fatalf("result = %d %s", w.Code, w.Body.String())
	}
	if len(g.s.stemmed("deezer")) != 0 || len(g.s.stemmed("tidal")) != 0 {
		t.Fatal("deleted import remains in a Stems list")
	}
	if got := g.s.stemmed("soundcloud"); len(got) != 1 || got[0].Path != second {
		t.Fatalf("independent import vanished from Stems list: %+v", got)
	}
	if got, err := os.ReadFile(stem2); err != nil || string(got) != "second-stems" {
		t.Fatalf("independent import's Stems changed: %q, %v", got, err)
	}
}

func TestSameCopyDistinguishesHardlinksButResolvesSymlinks_610(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "Café.flac")
	second := filepath.Join(dir, "Other.flac")
	if err := os.WriteFile(first, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(first, second); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias.flac")
	if err := os.Symlink(first, alias); err != nil {
		t.Fatal(err)
	}
	if sameCopy(first, second) {
		t.Fatal("two independent import names were treated as one row")
	}
	if !sameCopy(first, alias) {
		t.Fatal("symlink alias was not recognized")
	}
	decomposed := filepath.Join(dir, "Cafe\u0301.flac")
	if !sameCopy(first, decomposed) {
		t.Fatal("Engine's missing alternate Unicode spelling was not recognized")
	}
	if err := os.WriteFile(decomposed, []byte("different audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if sameCopy(first, decomposed) {
		t.Fatal("two existing Unicode-distinct file names were treated as one row")
	}
}
