package webui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemotePlaybackHistoryRecordsOncePerPlay(t *testing.T) {
	state := t.TempDir()
	s := New(Config{AccessToken: "history-code", StateDir: state, UIDir: t.TempDir()}, nil)
	defer s.Close()
	post := func(playing bool, title string) {
		t.Helper()
		body, _ := json.Marshal([]deckState{{Deck: 1, Net: "net://desktop/remote/track", Title: title, Artist: "Remote Artist", Playing: playing}})
		r := httptest.NewRequest(http.MethodPost, "/v1/enginex/decks", bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:8080"
		w := httptest.NewRecorder()
		s.decksPost(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("decks post: %d %s", w.Code, w.Body.String())
		}
	}
	post(true, "Remote Song")
	time.Sleep(1100 * time.Millisecond)
	post(false, "Remote Song")
	post(false, "Remote Song")

	r := httptest.NewRequest(http.MethodGet, "/api/history", nil)
	r.Header.Set("Authorization", "Bearer history-code")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("history GET: %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Plays []struct{ Title string } `json:"plays"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Plays) != 1 || out.Plays[0].Title != "Remote Song" {
		t.Fatalf("history plays: %+v", out.Plays)
	}
	for _, format := range []string{"csv", "txt", "m3u"} {
		r := httptest.NewRequest(http.MethodGet, "/api/history?format="+format, nil)
		r.Header.Set("Authorization", "Bearer history-code")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Fatalf("history %s: %d %s", format, w.Code, w.Body.String())
		}
	}
	clearReq := httptest.NewRequest(http.MethodDelete, "/api/history", nil)
	clearReq.Header.Set("Authorization", "Bearer history-code")
	clearResp := httptest.NewRecorder()
	s.ServeHTTP(clearResp, clearReq)
	if clearResp.Code != http.StatusOK {
		t.Fatalf("history clear: %d %s", clearResp.Code, clearResp.Body.String())
	}
}

func TestPrepareListCRUDPersistsAndProtectsRoutes(t *testing.T) {
	state := t.TempDir()
	s := New(Config{AccessToken: "prepare-code", StateDir: state, UIDir: t.TempDir()}, nil)
	defer s.Close()
	request := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("Authorization", "Bearer prepare-code")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, path, w.Code, w.Body.String(), want)
		}
		return w
	}
	request(http.MethodGet, "/api/prepare", "", http.StatusOK)
	first := request(http.MethodPost, "/api/prepare", `{"path":"streaming://tidal/track-1","title":"One","artist":"Artist"}`, http.StatusOK)
	var item prepareItem
	if err := json.Unmarshal(first.Body.Bytes(), &item); err != nil || item.ID == "" {
		t.Fatalf("prepare item: %+v %v", item, err)
	}
	second := request(http.MethodPost, "/api/prepare", `{"path":"Music/two.mp3","drive":"USB"}`, http.StatusOK)
	var item2 prepareItem
	if err := json.Unmarshal(second.Body.Bytes(), &item2); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPatch, "/api/prepare/"+item2.ID, `{"index":0}`, http.StatusOK)
	request(http.MethodDelete, "/api/prepare/"+item.ID, "", http.StatusOK)
	request(http.MethodDelete, "/api/prepare", "", http.StatusOK)

	if _, err := os.Stat(filepath.Join(state, "prepare-list.json")); err != nil {
		t.Fatalf("prepare state missing: %v", err)
	}
	s.Close()
	restarted := New(Config{AccessToken: "prepare-code", StateDir: state, UIDir: t.TempDir()}, nil)
	defer restarted.Close()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/prepare", nil)
	r.Header.Set("Authorization", "Bearer prepare-code")
	restarted.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"items":[]`)) {
		t.Fatalf("prepare restart: %d %s", w.Code, w.Body.String())
	}
	unauth := httptest.NewRecorder()
	restarted.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/prepare", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated prepare route: %d", unauth.Code)
	}
}
