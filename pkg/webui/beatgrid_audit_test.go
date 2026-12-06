package webui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBeatgridAuditInputValidation(t *testing.T) {
	media := t.TempDir()
	if err := os.Mkdir(filepath.Join(media, "USB1"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := New(Config{StateDir: t.TempDir(), UIDir: t.TempDir(), MediaRoot: media}, nil)
	for _, c := range []struct {
		h    http.HandlerFunc
		url  string
		code int
	}{
		{s.handleBeatgridAudit, "/v1/enginex/beatgrid/audit?drive=../etc&track=1", 400},
		{s.handleBeatgridAudit, "/v1/enginex/beatgrid/audit?drive=USB1&track=x", 400},
		{s.handleBeatgridAudit, "/v1/enginex/beatgrid/audit?drive=MISSING&track=1", 400},
		{s.handleBeatgridAudit, "/v1/enginex/beatgrid/audit?drive=USB1&track=1", 404},   // no library
		{s.handleBeatgridRepair, "/v1/enginex/beatgrid/repair?drive=USB1&track=1", 409}, // not audited
	} {
		w := httptest.NewRecorder()
		c.h(w, httptest.NewRequest(http.MethodGet, c.url, nil))
		if w.Code != c.code {
			t.Errorf("%s: %d, want %d (%s)", c.url, w.Code, c.code, w.Body.String())
		}
	}
}
