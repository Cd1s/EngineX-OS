package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	modID        = "netflix-player"
	defaultPort  = 17869
	maxTabsLimit = 2
	homeURL      = "https://www.netflix.com/"
	readerHome   = "https://html.duckduckgo.com/html/?q="
	searchURL    = "https://www.google.com/search?q="
)

func stateDir() string {
	if root := strings.TrimSpace(os.Getenv("ENGINEX_MOD_STATE")); root != "" {
		return filepath.Join(root, modID)
	}
	return filepath.Join("/data/enginex/mods-state", modID)
}

func listenAddr() string {
	if p := strings.TrimSpace(os.Getenv("ENGINEX_BROWSER_PORT")); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
			return "127.0.0.1:" + p
		}
	}
	return fmt.Sprintf("127.0.0.1:%d", defaultPort)
}

type app struct {
	mu          sync.Mutex
	dir         string
	settings    Settings
	bookmarks   []Bookmark
	history     []HistoryEntry
	session     Session
	passwords   *passwordStore
	pendingSave *pendingSave
	clipboard   string
	selection   *SelectionInfo
	lockFile    *os.File
	browser     *browser
}

func newApp(dir string) (*app, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	a := &app{dir: dir}
	// Reclaim space from an install cut short by power loss, a kill or a
	// corrupted run: a runtime tree with no completion marker is a leftover,
	// so it is removed here at startup even without a fresh install attempt.
	cleanupIncompleteRuntime(dir)
	a.settings = defaultSettings()
	a.load()
	ps, err := newPasswordStore(dir)
	if err != nil {
		return nil, err
	}
	a.passwords = ps
	a.browser = newBrowser(a)
	return a, nil
}

func defaultSettings() Settings {
	return Settings{Channel: 1, Volume: 70, Muted: false, MaxTabs: maxTabsLimit, SiteMode: "mobile", Zoom: 100, SavePasswords: true, SearchEngine: "google", AudioMode: "muted", Quality: 144}
}

func (a *app) settingsPath() string  { return filepath.Join(a.dir, "settings.json") }
func (a *app) bookmarksPath() string { return filepath.Join(a.dir, "bookmarks.json") }
func (a *app) historyPath() string   { return filepath.Join(a.dir, "history.json") }
func (a *app) sessionPath() string   { return filepath.Join(a.dir, "session.json") }

func (a *app) load() {
	_ = readJSON(a.settingsPath(), &a.settings)
	if a.settings.Channel < 1 || a.settings.Channel > 4 {
		a.settings.Channel = 1
	}
	if a.settings.Volume < 0 || a.settings.Volume > 100 {
		a.settings.Volume = 70
	}
	if a.settings.MaxTabs < 1 || a.settings.MaxTabs > maxTabsLimit {
		a.settings.MaxTabs = maxTabsLimit
	}
	if a.settings.SiteMode != "desktop" && a.settings.SiteMode != "mobile" {
		a.settings.SiteMode = "mobile"
	}
	if a.settings.Zoom < 50 || a.settings.Zoom > 200 {
		a.settings.Zoom = 100
	}
	if !validSearchEngine(a.settings.SearchEngine) {
		a.settings.SearchEngine = "google"
	}
	if a.settings.AudioMode != "headphones" && a.settings.AudioMode != "slip" && a.settings.AudioMode != "mixer" {
		a.settings.AudioMode = "muted"
	}
	if a.settings.Quality != 144 && a.settings.Quality != 240 && a.settings.Quality != 360 {
		a.settings.Quality = 144
	}
	if err := readJSON(a.bookmarksPath(), &a.bookmarks); err != nil {
		a.bookmarks = nil
	}
	if err := readJSON(a.historyPath(), &a.history); err != nil {
		a.history = nil
	}
	if len(a.history) > 250 {
		a.history = a.history[:250]
	}
	if err := readJSON(a.sessionPath(), &a.session); err != nil {
		a.session = Session{}
	}
	if len(a.session.Tabs) > maxTabsLimit {
		a.session.Tabs = a.session.Tabs[:maxTabsLimit]
	}
}

func (a *app) saveSettings()  { _ = writeJSONFile(a.settingsPath(), a.settings) }
func (a *app) saveBookmarks() { _ = writeJSONFile(a.bookmarksPath(), a.bookmarks) }
func (a *app) saveSession() {
	a.mu.Lock()
	defer a.mu.Unlock()
	_ = writeJSONFile(a.sessionPath(), a.session)
}
func (a *app) setPendingSave(origin, username, password string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if origin == "" && username == "" {
		a.pendingSave = nil
		return
	}
	a.pendingSave = &pendingSave{Origin: origin, Username: username, Password: password}
}
func (a *app) dismissPendingSave() { a.setPendingSave("", "", "") }

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSONFile(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (a *app) status() Status {
	a.mu.Lock()
	st := Status{
		Settings:    a.settings,
		Bookmarks:   append([]Bookmark(nil), a.bookmarks...),
		StateDir:    a.dir,
		DownloadDir: a.settings.DownloadDir,
		Passwords:   a.passwords.List(),
		Clipboard:   a.clipboard,
	}
	if a.pendingSave != nil {
		st.PendingSave = a.pendingSave
	}
	if a.selection != nil {
		sel := *a.selection
		st.Selection = &sel
	}
	a.mu.Unlock()
	st.DownloadRoots = allowedDownloadRoots()
	st.PendingDownloads = pendingDownloads(a.dir)
	st.LastDownload = lastDownload(a.dir)
	st.RuntimeInstalled, st.RuntimeVersion = runtimeInstalled(a.dir)
	st.Install = currentInstallState(a.dir)
	b := a.browser
	b.mu.Lock()
	st.Running = b.running
	st.Engine = b.engine
	st.Minimized = b.minimized
	st.Error = b.lastError
	st.Tabs = append([]TabInfo(nil), b.tabsInfoLocked()...)
	st.ActiveTab = b.activeID
	b.mu.Unlock()
	if st.Engine == "" {
		if st.Running {
			st.Engine = "reader"
		} else {
			st.Engine = "stopped"
		}
	}
	return st
}

func (a *app) handleAction(w http.ResponseWriter, r *http.Request) {
	var req ActionRequest
	if err := decodeJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.action(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, a.status())
}

func (a *app) action(req *ActionRequest) error {
	switch req.Action {
	case "start":
		return a.browser.StartEngine(false, req.Engine)
	case "kill", "stop":
		a.browser.Kill()
		if a.clearOnExitEnabled() {
			a.clearHistory()
			_ = clearChromiumProfile(a.dir, false)
			a.clearSession()
		} else {
			a.saveSession()
		}
		return nil
	case "restart":
		a.browser.Kill()
		return a.browser.Start(true)
	case "minimize":
		a.browser.Hibernate()
		a.saveSession()
		return nil
	case "show":
		return a.browser.Wake()
	case "new_tab":
		a.clearSelection()
		return a.browser.NewTab(a.normalizeInput(req.URL, a.browser.engine))
	case "close_tab":
		a.clearSelection()
		return a.browser.CloseTab(req.TabID)
	case "activate_tab":
		a.clearSelection()
		return a.browser.ActivateTab(req.TabID)
	case "navigate":
		a.clearSelection()
		return a.browser.Navigate(a.normalizeInput(req.URL, a.browser.engine))
	case "pull_refresh":
		return a.browser.PullRefresh()
	case "select_at":
		return a.browser.SelectAt(req.X, req.Y)
	case "selection_select_all":
		return a.browser.SelectAll()
	case "selection_copy":
		return a.browser.CopySelection(false)
	case "selection_copy_link":
		return a.browser.CopySelection(true)
	case "selection_paste":
		return a.browser.PasteSelection()
	case "selection_dismiss":
		a.clearSelection()
		return nil
	case "back":
		return a.browser.History(-1)
	case "forward":
		return a.browser.History(1)
	case "reload":
		return a.browser.Reload()
	case "add_bookmark":
		u := strings.TrimSpace(req.URL)
		if u == "" {
			return errors.New("url is required")
		}
		a.mu.Lock()
		for i := range a.bookmarks {
			if a.bookmarks[i].URL == u {
				a.bookmarks[i].Title = firstNonEmpty(req.Title, a.bookmarks[i].Title)
				a.mu.Unlock()
				a.saveBookmarks()
				return nil
			}
		}
		a.bookmarks = append(a.bookmarks, Bookmark{Title: firstNonEmpty(req.Title, u), URL: u})
		if len(a.bookmarks) > 64 {
			a.bookmarks = a.bookmarks[len(a.bookmarks)-64:]
		}
		a.mu.Unlock()
		a.saveBookmarks()
		return nil
	case "remove_bookmark":
		u := strings.TrimSpace(req.URL)
		a.mu.Lock()
		out := a.bookmarks[:0]
		for _, b := range a.bookmarks {
			if b.URL != u {
				out = append(out, b)
			}
		}
		a.bookmarks = out
		a.mu.Unlock()
		a.saveBookmarks()
		return nil
	case "clear_bookmarks":
		a.mu.Lock()
		a.bookmarks = nil
		a.mu.Unlock()
		a.saveBookmarks()
		return nil
	case "set_channel":
		if req.Channel < 1 || req.Channel > 4 {
			return errors.New("channel must be 1..4")
		}
		a.mu.Lock()
		a.settings.Channel = req.Channel
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_volume":
		if req.Volume < 0 || req.Volume > 100 {
			return errors.New("volume must be 0..100")
		}
		a.mu.Lock()
		a.settings.Volume = req.Volume
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_muted":
		a.mu.Lock()
		a.settings.Muted = req.Muted
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_max_tabs":
		if req.MaxTabs < 1 || req.MaxTabs > maxTabsLimit {
			return errors.New("maxTabs must be 1..2")
		}
		a.mu.Lock()
		a.settings.MaxTabs = req.MaxTabs
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_site_mode":
		if req.SiteMode != "mobile" && req.SiteMode != "desktop" {
			return errors.New("siteMode must be mobile or desktop")
		}
		a.mu.Lock()
		a.settings.SiteMode = req.SiteMode
		a.mu.Unlock()
		a.saveSettings()
		a.browser.applySettingsToTabs()
		return nil
	case "set_zoom":
		if req.Zoom < 50 || req.Zoom > 200 {
			return errors.New("zoom must be 50..200")
		}
		a.mu.Lock()
		a.settings.Zoom = req.Zoom
		a.mu.Unlock()
		a.saveSettings()
		a.browser.applySettingsToTabs()
		return nil
	case "set_save_passwords":
		a.mu.Lock()
		a.settings.SavePasswords = req.SavePasswords
		a.mu.Unlock()
		a.saveSettings()
		a.browser.applySettingsToTabs()
		return nil
	case "set_clear_on_exit":
		a.mu.Lock()
		a.settings.ClearOnExit = req.ClearOnExit
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_audio_mode":
		if req.AudioMode != "muted" && req.AudioMode != "headphones" && req.AudioMode != "slip" && req.AudioMode != "mixer" {
			return errors.New("audioMode must be muted, headphones, slip or mixer")
		}
		a.mu.Lock()
		a.settings.AudioMode = req.AudioMode
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "set_quality":
		if req.Quality != 144 && req.Quality != 240 && req.Quality != 360 {
			return errors.New("quality must be 144, 240 or 360")
		}
		a.mu.Lock()
		a.settings.Quality = req.Quality
		a.mu.Unlock()
		a.saveSettings()
		a.browser.applySettingsToTabs()
		return nil
	case "set_search_engine":
		if !validSearchEngine(req.SearchEngine) {
			return errors.New("searchEngine must be google, duckduckgo or bing")
		}
		a.mu.Lock()
		a.settings.SearchEngine = req.SearchEngine
		a.mu.Unlock()
		a.saveSettings()
		return nil
	case "save_password":
		if req.Password == "" && a.pendingSave != nil {
			req.Password = a.pendingSave.Password
			req.Origin = a.pendingSave.Origin
			req.Username = a.pendingSave.Username
		}
		if err := a.passwords.Save(req.Origin, req.Username, req.Password); err != nil {
			return err
		}
		a.dismissPendingSave()
		return nil
	case "delete_password":
		if req.ID == "" {
			return errors.New("id is required")
		}
		if err := a.passwords.Delete(req.ID); err != nil {
			return err
		}
		return nil
	case "clear_passwords":
		if err := a.passwords.Clear(); err != nil {
			return err
		}
		return nil
	case "dismiss_save":
		a.dismissPendingSave()
		return nil
	case "find_in_page":
		return a.browser.FindInPage(req.Find)
	case "clear_history":
		a.clearHistory()
		return nil
	case "remove_history":
		a.removeHistory(req.URL)
		return nil
	case "clear_browsing_data":
		return a.clearBrowsingData(req)
	case "set_download_dir":
		dir, err := validateDownloadDir(req.Path)
		if err != nil {
			return err
		}
		a.mu.Lock()
		a.settings.DownloadDir = dir
		a.mu.Unlock()
		a.saveSettings()
		movePendingDownloads(a)
		return nil
	case "install_runtime":
		startInstallRuntime(a)
		return nil
	default:
		return fmt.Errorf("unknown action %q", req.Action)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func validSearchEngine(name string) bool {
	return name == "google" || name == "duckduckgo" || name == "bing"
}

func searchURLFor(name string) string {
	switch name {
	case "duckduckgo":
		return "https://duckduckgo.com/?q="
	case "bing":
		return "https://www.bing.com/search?q="
	default:
		return searchURL
	}
}

func normalizeInputWith(raw string, engine string, searchEngine string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return homeURL
	}
	if raw == "about:blank" {
		return raw
	}
	if strings.HasPrefix(raw, "about:") || strings.HasPrefix(raw, "file:") || strings.HasPrefix(raw, "chrome:") || strings.HasPrefix(raw, "javascript:") {
		q := urlQueryEscape(raw)
		if engine == "reader" {
			return readerHome + q
		}
		return searchURLFor(searchEngine) + q
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if strings.Contains(raw, " ") || !strings.Contains(raw, ".") {
		q := urlQueryEscape(raw)
		if engine == "reader" {
			return readerHome + q
		}
		return searchURLFor(searchEngine) + q
	}
	if strings.HasPrefix(raw, "localhost") || strings.HasPrefix(raw, "127.") {
		return "http://" + raw
	}
	return "https://" + raw
}

func normalizeInput(raw string, engine string) string {
	return normalizeInputWith(raw, engine, "google")
}

func (a *app) normalizeInput(raw string, engine string) string {
	a.mu.Lock()
	se := a.settings.SearchEngine
	a.mu.Unlock()
	return normalizeInputWith(raw, engine, se)
}

var mediaAppNames = map[string]string{
	"web-browser":    "NetGlide",
	"youtube-player": "YouTube Player",
	"netflix-player": "Netflix Player",
}

func (a *app) mediaLockPath() string {
	return filepath.Join(filepath.Dir(a.dir), ".media-app.lock")
}

func (a *app) acquireMediaLock() error {
	a.mu.Lock()
	if a.lockFile != nil {
		a.mu.Unlock()
		return nil
	}
	path := a.mediaLockPath()
	a.mu.Unlock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		data, _ := io.ReadAll(f)
		owner := strings.TrimSpace(strings.Split(string(data), "\n")[0])
		id := strings.Split(owner, "|")[0]
		name := mediaAppNames[id]
		if name == "" {
			name = "another media app"
		}
		f.Close()
		return fmt.Errorf("%s is already running (%s). Close it first (X) before starting %s.", name, id, "Netflix Player")
	}
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = f.WriteString("netflix-player|Netflix Player")
	a.mu.Lock()
	a.lockFile = f
	a.mu.Unlock()
	return nil
}

func (a *app) releaseMediaLock() {
	a.mu.Lock()
	f := a.lockFile
	a.lockFile = nil
	a.mu.Unlock()
	if f != nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}
}

func (a *app) clearOnExitEnabled() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.ClearOnExit
}

func (a *app) clearSelection() {
	a.mu.Lock()
	a.selection = nil
	a.mu.Unlock()
}

func (a *app) handleReader(w http.ResponseWriter, r *http.Request) {
	tabID := r.URL.Query().Get("tab")
	page, err := a.browser.Reader(tabID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (a *app) handleFrameSeq(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	since, _ := strconv.ParseUint(q.Get("since"), 10, 64)
	waitMS, _ := strconv.Atoi(q.Get("wait"))
	if waitMS <= 0 || waitMS > 1000 {
		waitMS = 350
	}
	seq := a.browser.FrameSeqWait(q.Get("tab"), since, time.Duration(waitMS)*time.Millisecond)
	writeJSON(w, http.StatusOK, map[string]any{"seq": seq})
}

func (a *app) handleFrame(w http.ResponseWriter, r *http.Request) {
	tabID := r.URL.Query().Get("tab")
	frame := a.browser.Frame(tabID)
	if len(frame) == 0 {
		http.Error(w, "no frame", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("Content-Length", strconv.Itoa(len(frame)))
	_, _ = w.Write(frame)
}

func (a *app) handleInput(w http.ResponseWriter, r *http.Request) {
	var req InputRequest
	if err := decodeJSON(r.Body, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	keyboard, err := a.browser.Input(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "keyboard": keyboard})
}

func decodeJSON(r io.Reader, v any) error {
	data, err := io.ReadAll(io.LimitReader(r, 4<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func allowedRequest(r *http.Request) bool {
	if !isLoopback(r.RemoteAddr) {
		return false
	}
	if h := r.Host; h != "" {
		host := h
		if strings.HasPrefix(host, "[") {
			if i := strings.Index(host, "]"); i > 0 {
				host = host[1:i]
			}
		} else if i := strings.LastIndex(host, ":"); i > 0 {
			host = host[:i]
		}
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return false
		}
	}
	if o := r.Header.Get("Origin"); o != "" {
		if !strings.HasPrefix(o, "http://127.0.0.1") && !strings.HasPrefix(o, "http://localhost") {
			return false
		}
	}
	return true
}

func newServer(a *app) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, a.status())
	})
	mux.HandleFunc("/action", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		a.handleAction(w, r)
	})
	mux.HandleFunc("/reader", a.handleReader)
	mux.HandleFunc("/frame", a.handleFrame)
	mux.HandleFunc("/input", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		a.handleInput(w, r)
	})
	mux.HandleFunc("/paths", a.handlePaths)
	mux.HandleFunc("/history", a.handleHistory)
	mux.HandleFunc("/frameseq", a.handleFrameSeq)
	return &http.Server{
		Addr: listenAddr(),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !allowedRequest(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			mux.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func healthCheck() bool {
	addr := listenAddr()
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func pidPath(dir string) string { return filepath.Join(dir, "helper.pid") }

func stopHelper(dir string) error {
	data, err := os.ReadFile(pidPath(dir))
	if err != nil {
		return nil
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 1 {
		_ = os.Remove(pidPath(dir))
		return nil
	}
	_ = syscall.Kill(pid, syscall.SIGTERM)
	for i := 0; i < 20; i++ {
		if syscall.Kill(pid, 0) != nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	_ = os.Remove(pidPath(dir))
	return nil
}

func runServe() error {
	dir := stateDir()
	a, err := newApp(dir)
	if err != nil {
		return err
	}
	srv := newServer(a)
	go a.downloadLoop()
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	_ = os.WriteFile(pidPath(dir), []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)
	defer os.Remove(pidPath(dir))
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-ch
		a.browser.Kill()
		a.saveSession()
		_ = srv.Close()
	}()
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func main() {
	// Keep files/dirs created by the helper readable by the unprivileged
	// Chromium user even when the Mod loader starts us with a tight umask.
	syscall.Umask(0o022)
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "serve":
		if err := runServe(); err != nil {
			fmt.Fprintln(os.Stderr, "web-browser-helper:", err)
			os.Exit(1)
		}
	case "health":
		if !healthCheck() {
			os.Exit(1)
		}
	case "health-once":
		if !healthCheck() {
			os.Exit(1)
		}
	case "stop":
		_ = stopHelper(stateDir())
	case "version":
		fmt.Println("web-browser-helper 1.0.0")
	default:
		fmt.Fprintln(os.Stderr, "usage: web-browser-helper [serve|health|health-once|stop|version]")
		os.Exit(2)
	}
}
