package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *app) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	items := append([]HistoryEntry(nil), a.history...)
	a.mu.Unlock()
	if items == nil {
		items = []HistoryEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *app) recordHistory(rawURL, title string) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" || rawURL == "about:blank" || strings.HasPrefix(rawURL, "data:") {
		return
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = rawURL
	}
	now := time.Now().UTC().Format(time.RFC3339)
	a.mu.Lock()
	for i := range a.history {
		if a.history[i].URL == rawURL {
			a.history[i].Title = title
			a.history[i].Visited = now
			entry := a.history[i]
			a.history = append([]HistoryEntry{entry}, append(a.history[:i], a.history[i+1:]...)...)
			a.mu.Unlock()
			a.saveHistory()
			return
		}
	}
	a.history = append([]HistoryEntry{{Title: title, URL: rawURL, Visited: now}}, a.history...)
	if len(a.history) > 250 {
		a.history = a.history[:250]
	}
	a.mu.Unlock()
	a.saveHistory()
}

func (a *app) saveHistory() {
	a.mu.Lock()
	items := append([]HistoryEntry(nil), a.history...)
	a.mu.Unlock()
	_ = writeJSONFile(a.historyPath(), items)
}

func (a *app) clearHistory() {
	a.mu.Lock()
	a.history = nil
	a.mu.Unlock()
	_ = os.Remove(a.historyPath())
}

func (a *app) removeHistory(rawURL string) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return
	}
	a.mu.Lock()
	out := a.history[:0]
	for _, h := range a.history {
		if h.URL != rawURL {
			out = append(out, h)
		}
	}
	a.history = out
	a.mu.Unlock()
	a.saveHistory()
}

func (a *app) clearSession() {
	a.mu.Lock()
	a.session = Session{}
	a.mu.Unlock()
	_ = os.Remove(a.sessionPath())
}

func clearChromiumProfile(dir string, cacheOnly bool) error {
	profile := runtimeProfile(dir)
	if profile == "" || profile == "/" || profile == dir {
		return errors.New("invalid profile path")
	}
	if !cacheOnly {
		if err := os.RemoveAll(profile); err != nil {
			return err
		}
		return os.MkdirAll(profile, 0o755)
	}
	base := filepath.Join(profile, "Default")
	for _, sub := range []string{"Cache", "Code Cache", "GPUCache", "DawnCache", "ShaderCache", "Service Worker/CacheStorage"} {
		_ = os.RemoveAll(filepath.Join(base, sub))
	}
	return nil
}

func (a *app) clearBrowsingData(req *ActionRequest) error {
	if !req.History && !req.Cookies && !req.Cache && !req.Session && !req.All {
		return errors.New("nothing selected to clear")
	}
	a.browser.mu.Lock()
	wasRunning := a.browser.running
	a.browser.mu.Unlock()
	if wasRunning {
		a.browser.Hibernate()
	}
	if req.All || req.History {
		a.clearHistory()
	}
	if req.All || req.Cookies {
		if err := clearChromiumProfile(a.dir, false); err != nil {
			return err
		}
	} else if req.Cache {
		if err := clearChromiumProfile(a.dir, true); err != nil {
			return err
		}
	}
	if req.All {
		if err := a.passwords.Clear(); err != nil {
			return err
		}
	}
	if req.All || req.Session {
		a.clearSession()
	}
	if wasRunning && !(req.All || req.Session) {
		_ = a.browser.Start(false)
	}
	return nil
}
