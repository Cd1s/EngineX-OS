package webui

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/stems"
)

func TestUIStatusReportsFreshStemsFallbackOnly(t *testing.T) {
	old := stems.FallbackNote
	stems.FallbackNote = filepath.Join(t.TempDir(), "fallback.json")
	t.Cleanup(func() { stems.FallbackNote = old })
	s := New(Config{AccessToken: "test", UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	defer s.Close()
	request := func() (map[string]any, string) {
		r := httptest.NewRequest("GET", "/v1/enginex/ui", nil)
		w := httptest.NewRecorder()
		s.uiStatus(w, r)
		if w.Code != 200 {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body, w.Header().Get("ETag")
	}
	got, _ := request()
	if got["stemsFallbackAt"] != nil {
		t.Fatalf("stale fallback reported: %v", got["stemsFallbackAt"])
	}
	if err := stems.NoteFallback(stems.FallbackNote, "server"); err != nil {
		t.Fatal(err)
	}
	fresh, tag := request()
	if fresh["stemsFallbackAt"] == nil {
		t.Fatal("fresh fallback missing")
	}
	oldAt := time.Now().Add(-time.Hour).UnixMilli()
	if err := os.WriteFile(stems.FallbackNote, []byte(fmt.Sprintf(`{"at":%d}`, oldAt)), 0o644); err != nil {
		t.Fatal(err)
	}
	stale, staleTag := request()
	if stale["stemsFallbackAt"] != nil {
		t.Fatalf("old fallback reported: %v", stale["stemsFallbackAt"])
	}
	if tag == staleTag {
		t.Fatal("fallback status did not change UI digest")
	}
}
