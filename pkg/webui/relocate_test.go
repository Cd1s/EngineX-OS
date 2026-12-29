package webui

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Cd1s/EngineX-OS/internal/testlibrary"
	"github.com/Cd1s/EngineX-OS/pkg/enginedb"
)

func relocatePost(t *testing.T, srv *httptest.Server, url, body, token string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("POST", srv.URL+url, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var v map[string]any
	json.NewDecoder(resp.Body).Decode(&v)
	return resp.StatusCode, v
}

func TestRelocateEndpoints(t *testing.T) {
	_, root, db := testlibrary.Create(t)
	if err := os.MkdirAll(filepath.Join(root, "Moved"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Moved", "song.mp3"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO Track(id,path,filename,fileBytes) VALUES(1,'../Old/song.mp3','song.mp3',3)`); err != nil {
		t.Fatal(err)
	}
	ui := New(Config{AccessToken: "c", MediaRoot: filepath.Dir(root), StateDir: t.TempDir()}, nil)
	srv := httptest.NewServer(ui)
	defer srv.Close()
	stored := func() string {
		var p string
		db.QueryRow(`SELECT path FROM Track WHERE id=1`).Scan(&p)
		return p
	}

	if code, _ := relocatePost(t, srv, "/api/relocate", `{}`, ""); code != 401 {
		t.Fatalf("no login: %d", code)
	}
	// An empty request only previews.
	code, v := relocatePost(t, srv, "/api/relocate", `{}`, "c")
	if code != 200 || v["dryRun"] != true || stored() != "../Old/song.mp3" {
		t.Fatalf("%d %v %s", code, v, stored())
	}
	if code, _ = relocatePost(t, srv, "/api/relocate", `{"drive":"nope"}`, "c"); code != 404 {
		t.Fatalf("unknown drive: %d", code)
	}
	// The deck's own route applies, and only when asked to.
	code, v = relocatePost(t, srv, "/v1/enginex/relocate", `{"dryRun":false}`, "")
	d, _ := v["drives"].([]any)
	if code != 200 || len(d) != 1 || stored() != "../Moved/song.mp3" {
		t.Fatalf("%d %v %s", code, v, stored())
	}
}

// A preview is all-or-nothing, but unplugging the second drive after the first committed must not erase that result.
func TestRelocateReportsWhatWasDoneBeforeAnotherDriveWasPulled(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "A"), filepath.Join(root, "B")
	for _, drive := range []string{first, second} {
		testlibrary.ExportDrive(t, drive)
		if err := os.Mkdir(filepath.Join(drive, "Moved"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(drive, "Moved", "song.mp3"), []byte("abc"), 0o644); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", filepath.Join(drive, "Engine Library", "Database2", "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`UPDATE Track SET path='../Old/song.mp3', filename='song.mp3', fileBytes=3 WHERE id=1`)
		if closeErr := db.Close(); err != nil || closeErr != nil {
			t.Fatalf("fixture track: %v, close: %v", err, closeErr)
		}
	}
	before := driveBytes(t, first)
	const dbRel = "Engine Library/Database2/m.db"
	untouched, err := os.ReadFile(filepath.Join(second, dbRel))
	if err != nil {
		t.Fatal(err)
	}
	s := New(Config{MediaRoot: root, StateDir: t.TempDir()}, nil)
	t.Cleanup(s.Close)
	away := filepath.Join(t.TempDir(), "removed")
	w := httptest.NewRecorder()
	body := fmt.Sprintf(`{"dryRun":false,"drives":[{"name":"A","mount":%q},{"name":"B","mount":%q}]}`, s.mountOf(first), s.mountOf(second))
	r := httptest.NewRequest(http.MethodPost, "/api/relocate", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	s.relocateWith(w, r, func(ctx context.Context, opt enginedb.RelocateOptions) (enginedb.RelocateResult, error) {
		res, err := enginedb.Relocate(ctx, opt)
		if opt.Root == first {
			if err != nil || !res.Applied || len(res.Moves) != 1 {
				t.Fatalf("fixture first drive not applied: %+v %v", res, err)
			}
			if err := os.Rename(second, away); err != nil {
				t.Fatal(err)
			}
		}
		return res, err
	})
	after, err := os.ReadFile(filepath.Join(away, dbRel))
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(driveBytes(t, first), before) {
		t.Fatal("applied first drive has unchanged bytes")
	}
	if !bytes.Equal(after, untouched) {
		t.Fatal("second drive's database changed despite removal")
	}
	var got struct {
		Drives []relocateDrive `json:"drives"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got.Drives) != 2 || got.Drives[0].Name != "A" || len(got.Drives[0].Moves) == 0 || got.Drives[1].Name != "B" || got.Drives[1].Error == "" || strings.Contains(got.Drives[1].Error, "Nothing was done") {
		t.Fatalf("first drive changed, second removed: HTTP %d %s", w.Code, w.Body.String())
	}
}
