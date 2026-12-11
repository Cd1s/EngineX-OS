package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

type cloudWebTransport func(*http.Request) (*http.Response, error)

func (f cloudWebTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func cloudTestReply(code int, b string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(b)), ContentLength: int64(len(b))}
}
func cloudWebReq(h http.Handler, method, url, body string, auth bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	if auth {
		r.Header.Set("Authorization", "Bearer testing")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func cloudTestConfig(t *testing.T) {
	t.Helper()
	t.Setenv("ENGINEX_ONEDRIVE_CLIENT_ID", "fixture")
	t.Setenv("ENGINEX_GOOGLEDRIVE_CLIENT_ID", "fixture")
	t.Setenv("ENGINEX_GOOGLEDRIVE_CLIENT_SECRET", "fixture-secret")
	t.Setenv("ENGINEX_GOOGLEDRIVE_REDIRECT_URI", "https://deck/oauth/google/callback")
}
func TestCloudSourcesRoutesAndIsolation(t *testing.T) {
	cloudTestConfig(t)
	dirs := t.TempDir()
	cfg := Config{StateDir: dirs, UIDir: t.TempDir(), AccessToken: "testing", HTTP: &http.Client{Transport: cloudWebTransport(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/devicecode") {
			return cloudTestReply(200, `{"device_code":"fixture","user_code":"1234","verification_uri":"https://www.microsoft.com/devicelogin","expires_in":900,"interval":1}`), nil
		}
		return cloudTestReply(200, `{"access_token":"fixture","refresh_token":"renew","token_type":"Bearer","expires_in":3600}`), nil
	})}}
	s := New(cfg, nil)
	defer s.Close()
	for _, kind := range []string{providers.GoogleDrive, providers.OneDrive} {
		t.Run(kind, func(t *testing.T) {
			create := func(guest bool) Session {
				w := cloudWebReq(s, "POST", "https://deck/api/sessions", fmt.Sprintf(`{"provider":%q,"guest":%t}`, kind, guest), true)
				var v Session
				if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.ID == "" {
					t.Fatal(w.Code, w.Body.String())
				}
				return v
			}
			owner := create(false)
			guest := create(true)
			if owner.Ready || guest.Ready {
				t.Fatal("pre-authorized")
			}
			base := "https://deck/api/sessions/" + owner.ID
			if r := cloudWebReq(s, "POST", base+"/login", "", false); r.Code != 401 {
				t.Fatal(r.Code)
			}
			w := cloudWebReq(s, "POST", base+"/login", "", true)
			var d providers.CloudLogin
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.URL == "" {
				t.Fatal(w.Code, w.Body.String())
			}
			if r := cloudWebReq(s, "POST", base+"/poll", "", true); r.Code != 200 || !strings.Contains(r.Body.String(), "801") {
				t.Fatal(r.Code, r.Body.String())
			}
			if kind == providers.GoogleDrive {
				u, _ := url.Parse(d.URL)
				if r := cloudWebReq(s, "GET", "https://deck/oauth/google/callback?code=fixture&state=wrong", "", false); r.Code != 400 {
					t.Fatal(r.Code)
				}
				cb := "https://deck/oauth/google/callback?code=fixture&state=" + url.QueryEscape(u.Query().Get("state"))
				if r := cloudWebReq(s, "GET", cb, "", false); r.Code != 200 {
					t.Fatal(r.Code, r.Body.String())
				}
				if r := cloudWebReq(s, "GET", cb, "", false); r.Code != 400 {
					t.Fatal("replay", r.Code)
				}
			} else {
				if d.UserCode != "1234" {
					t.Fatal("code not shown")
				}
				time.Sleep(1050 * time.Millisecond)
			}
			if r := cloudWebReq(s, "POST", base+"/poll", "", true); r.Code != 200 || !strings.Contains(r.Body.String(), "803") {
				t.Fatal(r.Code, r.Body.String())
			}
			if r := cloudWebReq(s, "POST", "https://deck/api/sessions/"+guest.ID+"/poll", "", true); r.Code != 200 || !strings.Contains(r.Body.String(), "800") {
				t.Fatal(r.Code, r.Body.String())
			}
			if p := s.cloudFor(owner.ID, kind, false); p == nil || !p.Ready() || s.cloudFor(guest.ID, kind, true).Ready() || s.cloudFor(owner.ID, kind, true) != nil {
				t.Fatal("cross-account")
			}
			if st, e := os.Stat(filepath.Join(dirs, kind+"-owner.json")); e != nil || st.Mode().Perm() != 0600 {
				t.Fatal(e, st)
			}
			s.uiMu.Lock()
			off := s.loadUI()
			s.uiMu.Unlock()
			if slices.Contains(off.Sources, kind) {
				t.Fatal("enabled by default")
			}
			for _, value := range []string{"1", "0"} {
				r := cloudWebReq(s, "POST", "https://deck/api/ui?source_"+kind+"="+value, "", true)
				if r.Code != 200 {
					t.Fatal(r.Code, r.Body.String())
				}
				clone := Server{cfg: cfg}
				if slices.Contains(clone.loadUI().Sources, kind) != (value == "1") {
					t.Fatalf("persist %s=%s", kind, value)
				}
			}
			if providerOrder[kind] <= 0 || !strings.Contains(serviceIcons[kind], "<svg") || serviceIcons[kind] == serviceIcons["webdav"] {
				t.Fatal("missing provider identity")
			}
			s.mu.Lock()
			s.cloudOwnerClosing = map[string]bool{kind: true}
			s.mu.Unlock()
			if _, e := s.ownerSession(kind); e == nil {
				t.Fatal("owner reopened during logout")
			}
			if r := cloudWebReq(s, "POST", "https://deck/api/sessions", fmt.Sprintf(`{"provider":%q}`, kind), true); r.Code != 503 {
				t.Fatal(r.Code)
			}
			s.mu.Lock()
			delete(s.cloudOwnerClosing, kind)
			s.mu.Unlock()
			if r := cloudWebReq(s, "DELETE", base, "", true); r.Code != 200 {
				t.Fatal(r.Code)
			}
			if _, e := os.Stat(filepath.Join(dirs, kind+"-owner.json")); !os.IsNotExist(e) {
				t.Fatal(e)
			}
		})
	}
}
func TestCloudSearchRetainsOtherSourceWhileSettingsLocked(t *testing.T) {
	cloudTestConfig(t)
	cfg := Config{AccessToken: "testing", UIDir: t.TempDir(), StateDir: t.TempDir(), HTTP: &http.Client{Transport: cloudWebTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "graph.microsoft.com" {
			if strings.Contains(r.URL.Path, "/search(") {
				return cloudTestReply(200, `{"value":[{"id":"item","name":"track.wav","file":{"mimeType":"audio/wav"}}]}`), nil
			}
			return cloudTestReply(200, `{"id":"fixture","driveType":"personal"}`), nil
		}
		if strings.HasSuffix(r.URL.Path, "/about") {
			return cloudTestReply(200, `{"user":{"me":true}}`), nil
		}
		return cloudTestReply(403, ""), nil
	})}}
	for _, k := range []string{providers.GoogleDrive, providers.OneDrive} {
		if e := os.WriteFile(filepath.Join(cfg.StateDir, k+"-owner.json"), []byte(`{"ClientID":"fixture","Namespace":"abcdefghijklmnopqrst","OAuth":{"access_token":"fixture","token_type":"Bearer","expiry":"2037-01-01T00:00:00Z"}}`), 0600); e != nil {
			t.Fatal(e)
		}
	}
	s := New(cfg, nil)
	defer s.Close()
	for _, name := range []string{providers.GoogleDrive, providers.OneDrive} {
		v, e := s.ownerSession(name)
		if e != nil {
			t.Fatal(e)
		}
		_ = v
		s.mu.Lock()
		v.Ready = true
		s.mu.Unlock()
	}
	if w := cloudWebReq(s, "POST", "https://deck/api/ui?sources=googledrive,onedrive", "", true); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var mu sync.Mutex
	var got []trackRef
	done := make(chan struct{})
	start := make(chan struct{})
	s.uiMu.Lock()
	go func() {
		close(start)
		s.tidal.cloudSearch(context.Background(), "track", func(_, _ int, refs []trackRef, live func() bool) {
			if live() {
				mu.Lock()
				got = append(got, refs...)
				mu.Unlock()
			}
		})
		close(done)
	}()
	<-start
	select {
	case <-done:
		s.uiMu.Unlock()
	case <-time.After(3 * time.Second):
		s.uiMu.Unlock()
		<-done
		t.Fatal("cloud search waited for settings lock")
	}
	if len(got) != 1 || got[0].track.Provider != providers.OneDrive {
		t.Fatal(got)
	}
}

func TestCloudGoogleCallbackNotRelayed(t *testing.T) {
	s := New(Config{AccessToken: "testing", UIDir: t.TempDir(), StateDir: t.TempDir()}, nil)
	defer s.Close()
	u := "https://deck/oauth/google/callback?state=" + strings.Repeat("x", 43) + "&code=fixture"
	if w := cloudWebReq(s.ForwardHandler(), "GET", u, "", false); w.Code != 404 {
		t.Fatal(w.Code)
	}
	r := httptest.NewRequest("GET", u, nil)
	r.Header.Set("Cf-Connecting-Ip", "192.0.2.1")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 403 || w.Header().Get("Referrer-Policy") != "no-referrer" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Header())
	}
	if w := cloudWebReq(s, "GET", u+"&state=duplicate", "", false); w.Code != 400 {
		t.Fatal(w.Code)
	}
}
