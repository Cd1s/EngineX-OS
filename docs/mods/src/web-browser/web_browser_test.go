package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ulikunitz/xz"
)

func TestNormalizeInput(t *testing.T) {
	cases := []struct{ in, engine, want string }{
		{"", "chromium", homeURL},
		{"example.com", "chromium", "https://example.com"},
		{"http://127.0.0.1:9/x", "reader", "http://127.0.0.1:9/x"},
		{"http://localhost:8080", "reader", "http://localhost:8080"},
		{"cat videos", "chromium", searchURL + "cat+videos"},
		{"cat videos", "reader", "https://html.duckduckgo.com/html/?q=cat+videos"},
	}
	for _, c := range cases {
		if got := normalizeInput(c.in, c.engine); got != c.want {
			t.Errorf("normalizeInput(%q,%q)=%q want %q", c.in, c.engine, got, c.want)
		}
	}
}

func TestReaderFetchAndRewrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html><html><head><title> Test &amp; Page </title><style>.x{}</style><script>alert(1)</script></head><body><h1>Hello</h1><p>Read <a href="/next?a=1&amp;b=2">next</a>.</p><ul><li>One</li><li>Two</li></ul><img alt="pic"><iframe src="x"></iframe></body></html>`)
	}))
	defer srv.Close()
	page := fetchReaderPage(srv.URL + "/start")
	if page.Error != "" {
		t.Fatalf("error: %s", page.Error)
	}
	if page.Title != "Test & Page" {
		t.Fatalf("title %q", page.Title)
	}
	if !strings.Contains(page.HTML, `href="`+srv.URL+`/next?a=1&amp;b=2"`) {
		t.Fatalf("relative link not rewritten: %s", page.HTML)
	}
	if strings.Contains(page.HTML, "alert(1)") || strings.Contains(page.HTML, "iframe") {
		t.Fatalf("unsafe tags kept: %s", page.HTML)
	}
	if !strings.Contains(page.HTML, "One") || !strings.Contains(page.HTML, "[image: pic]") {
		t.Fatalf("content missing: %s", page.HTML)
	}
}

func TestLoopbackGuard(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:17849/status", nil)
	req.RemoteAddr = "192.168.1.50:12345"
	if allowedRequest(req) {
		t.Fatal("LAN request allowed")
	}
	req.RemoteAddr = "127.0.0.1:12345"
	req.Host = "evil.example"
	if allowedRequest(req) {
		t.Fatal("evil Host allowed")
	}
	req.Host = "127.0.0.1:17849"
	if !allowedRequest(req) {
		t.Fatal("loopback request rejected")
	}
	req.Header.Set("Origin", "https://evil.example")
	if allowedRequest(req) {
		t.Fatal("cross-origin request allowed")
	}
}

func TestReaderAPISessionBookmarksAndTabs(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<html><head><title>Path %s</title></head><body><p>%s</p></body></html>", r.URL.Path, r.URL.Path)
	}))
	defer page.Close()
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()

	post := func(action string, fields map[string]any) Status {
		body := map[string]any{"action": action}
		for k, v := range fields {
			body[k] = v
		}
		data, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+"/action", "application/json", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("%s: HTTP %d: %s", action, resp.StatusCode, b)
		}
		var st Status
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	getStatus := func() Status {
		resp, err := http.Get(srv.URL + "/status")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := post("start", nil)
	if !st.Running || st.Engine != "reader" || len(st.Tabs) != 1 {
		t.Fatalf("start status: %+v", st)
	}
	if st.Settings.MaxTabs != 2 {
		t.Fatalf("default maxTabs=%d, want 2", st.Settings.MaxTabs)
	}
	url1 := page.URL + "/one"
	st = post("navigate", map[string]any{"url": url1})
	if st.Tabs[0].URL != url1 {
		t.Fatalf("navigate url: %+v", st.Tabs)
	}
	time.Sleep(50 * time.Millisecond)
	resp, err := http.Get(srv.URL + "/reader?tab=" + st.ActiveTab)
	if err != nil {
		t.Fatal(err)
	}
	var rp ReaderPage
	if err := json.NewDecoder(resp.Body).Decode(&rp); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rp.Title != "Path /one" || !strings.Contains(rp.HTML, "/one") {
		t.Fatalf("reader page: %+v", rp)
	}
	st = post("new_tab", map[string]any{"url": page.URL + "/two"})
	if len(st.Tabs) != 2 {
		t.Fatalf("tabs=%d", len(st.Tabs))
	}
	respThird, _ := http.Post(srv.URL+"/action", "application/json", strings.NewReader(`{"action":"new_tab","url":"https://example.com"}`))
	if respThird.StatusCode != http.StatusBadRequest {
		t.Fatalf("third tab should be refused, got %d", respThird.StatusCode)
	}
	respThird.Body.Close()
	st = post("add_bookmark", map[string]any{"url": url1, "title": "One"})
	if len(st.Bookmarks) != 1 || st.Bookmarks[0].URL != url1 {
		t.Fatalf("bookmarks=%+v", st.Bookmarks)
	}
	st = post("set_channel", map[string]any{"channel": 3})
	if st.Settings.Channel != 3 {
		t.Fatalf("channel=%d", st.Settings.Channel)
	}
	st = post("set_max_tabs", map[string]any{"maxTabs": 1})
	if st.Settings.MaxTabs != 1 {
		t.Fatalf("maxTabs=%d", st.Settings.MaxTabs)
	}
	resp2, _ := http.Post(srv.URL+"/action", "application/json", strings.NewReader(`{"action":"new_tab","url":"https://example.com"}`))
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected tab limit refusal, got %d", resp2.StatusCode)
	}
	resp2.Body.Close()
	respLimit, _ := http.Post(srv.URL+"/action", "application/json", strings.NewReader(`{"action":"set_max_tabs","maxTabs":4}`))
	if respLimit.StatusCode != http.StatusBadRequest {
		t.Fatalf("maxTabs 4 should be refused, got %d", respLimit.StatusCode)
	}
	respLimit.Body.Close()
	st = post("set_max_tabs", map[string]any{"maxTabs": 2})
	if st.Settings.MaxTabs != 2 {
		t.Fatalf("maxTabs=%d", st.Settings.MaxTabs)
	}
	id := st.Tabs[0].ID
	st = post("close_tab", map[string]any{"tab": id})
	if len(st.Tabs) != 1 {
		t.Fatalf("tabs after close=%d", len(st.Tabs))
	}
	st = post("kill", nil)
	if st.Running || len(st.Tabs) != 0 {
		t.Fatalf("kill status: %+v", st)
	}
	if got := getStatus(); got.Running {
		t.Fatal("still running after kill")
	}
	a2, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(a2.bookmarks) != 1 || a2.bookmarks[0].URL != url1 {
		t.Fatalf("bookmark not persisted: %+v", a2.bookmarks)
	}
	if a2.settings.Channel != 3 {
		t.Fatalf("settings not persisted: %+v", a2.settings)
	}
	if len(a2.session.Tabs) != 1 || a2.session.Tabs[0].URL != page.URL+"/two" {
		t.Fatalf("session not persisted: %+v", a2.session)
	}
	srv2 := httptest.NewServer(newServer(a2).Handler)
	defer srv2.Close()
	resp3, err := http.Post(srv2.URL+"/action", "application/json", strings.NewReader(`{"action":"start"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	var st3 Status
	json.NewDecoder(resp3.Body).Decode(&st3)
	if !st3.Running || len(st3.Tabs) != 1 || st3.Tabs[0].URL != page.URL+"/two" {
		t.Fatalf("restored session: %+v", st3)
	}
}

func TestRuntimeManifest(t *testing.T) {
	if len(runtimePackages) < 50 {
		t.Fatalf("manifest too small: %d", len(runtimePackages))
	}
	seen := map[string]bool{}
	var total int64
	for _, p := range runtimePackages {
		if p.Name == "" || p.Filename == "" || p.SHA256 == "" || p.Size <= 0 {
			t.Fatalf("invalid manifest entry: %+v", p)
		}
		if !strings.HasPrefix(p.URL, "https://deb.debian.org/debian/") {
			t.Fatalf("unexpected URL: %s", p.URL)
		}
		if len(p.SHA256) != 64 {
			t.Fatalf("bad sha: %s", p.SHA256)
		}
		if seen[p.Filename] {
			t.Fatalf("duplicate package %s", p.Filename)
		}
		seen[p.Filename] = true
		total += p.Size
	}
	if total < 80<<20 || total > 120<<20 {
		t.Fatalf("unexpected runtime download size: %d", total)
	}
	if !strings.Contains(runtimeManifestJSON, "chromium-headless-shell") {
		t.Fatal("chromium-headless-shell missing")
	}
}

func makeDeb(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	for name, body := range files {
		h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	var xzBuf bytes.Buffer
	xw, err := xz.NewWriter(&xzBuf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := xw.Write(tarBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	out.WriteString("!<arch>\n")
	add := func(name string, data []byte) {
		hdr := fmt.Sprintf("%-16s%-12d%-6d%-6d%-8o%-10d`\n", name, 0, 0, 0, 0o100644, len(data))
		out.WriteString(hdr)
		out.Write(data)
		if len(data)%2 == 1 {
			out.WriteByte('\n')
		}
	}
	add("debian-binary", []byte("2.0\n"))
	add("control.tar.xz", []byte("x"))
	add("data.tar.xz", xzBuf.Bytes())
	return out.Bytes()
}

func TestExtractDeb(t *testing.T) {
	deb := makeDeb(t, map[string]string{
		"./usr/lib/chromium/chromium-headless-shell": "binary",
		"./usr/share/doc/readme.txt":                 "hello",
	})
	path := filepath.Join(t.TempDir(), "test.deb")
	if err := os.WriteFile(path, deb, 0o644); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := extractDeb(path, root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "usr/lib/chromium/chromium-headless-shell"))
	if err != nil || string(data) != "binary" {
		t.Fatalf("extracted binary: %q err=%v", data, err)
	}
	data, err = os.ReadFile(filepath.Join(root, "usr/share/doc/readme.txt"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("extracted doc: %q err=%v", data, err)
	}
}

func TestRuntimeInstalledMarker(t *testing.T) {
	dir := t.TempDir()
	if ok, _ := runtimeInstalled(dir); ok {
		t.Fatal("empty dir reported installed")
	}
	bin := filepath.Join(runtimeRoot(dir), "usr/lib/chromium/chromium-headless-shell")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(runtimeMarker(dir), runtimeMarkerFile{Version: "test", Packages: len(runtimePackages), ChromiumBinary: bin}); err != nil {
		t.Fatal(err)
	}
	if ok, v := runtimeInstalled(dir); !ok || v != "test" {
		t.Fatalf("marker: ok=%v v=%q", ok, v)
	}
}

func TestCheckInternetOnlineAndOffline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	if err := checkInternet(srv.URL); err != nil {
		t.Fatalf("online probe failed: %v", err)
	}
	srv.Close() // nothing is listening now: the connect error must read as offline
	err := checkInternet(srv.URL)
	if err == nil {
		t.Fatal("offline probe reported success")
	}
	if !errors.Is(err, errOffline) {
		t.Fatalf("offline probe not tagged errOffline: %v", err)
	}
}

func TestInstallRuntimeOfflineLeavesStateUntouched(t *testing.T) {
	dir := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closed := srv.URL
	srv.Close()
	saved := runtimePackages
	runtimePackages = []runtimePackage{{Name: "probe", Filename: "probe.deb", URL: closed, SHA256: strings.Repeat("0", 64), Size: 1}}
	defer func() { runtimePackages = saved }()

	if err := installRuntime(dir); err == nil || !errors.Is(err, errOffline) {
		t.Fatalf("offline install should fail as offline, got %v", err)
	}
	if _, statErr := os.Stat(runtimeCache(dir)); statErr == nil {
		t.Fatal("offline install created the runtime cache dir")
	}
}

func TestCleanupIncompleteRuntimeRemovesPartialTree(t *testing.T) {
	dir := t.TempDir()
	// A half-finished install: a runtime tree with no marker.
	stray := filepath.Join(runtimeRoot(dir), "usr/lib/chromium")
	if err := os.MkdirAll(stray, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(runtimeCache(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runtimeCache(dir), "x.deb.part"), []byte("partial"), 0o644); err != nil {
		t.Fatal(err)
	}
	cleanupIncompleteRuntime(dir)
	if _, err := os.Stat(runtimeDir(dir)); !os.IsNotExist(err) {
		t.Fatalf("partial runtime not removed: %v", err)
	}
	// A complete install (with marker) must survive.
	bin := filepath.Join(runtimeRoot(dir), "usr/lib/chromium/chromium-headless-shell")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(runtimeMarker(dir), runtimeMarkerFile{Version: "t", Packages: len(runtimePackages), ChromiumBinary: bin}); err != nil {
		t.Fatal(err)
	}
	cleanupIncompleteRuntime(dir)
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("complete runtime wrongly removed: %v", err)
	}
}

func TestProcTreeRSSIncludesCurrentProcess(t *testing.T) {
	if rss := procTreeRSS(os.Getpid()); rss <= 0 {
		t.Fatalf("procTreeRSS(self) = %d, want > 0", rss)
	}
	if rss := procTreeRSS(99999999); rss != 0 {
		t.Fatalf("procTreeRSS(missing) = %d, want 0", rss)
	}
}

func TestInputReaderReportsNoKeyboard(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(`{"action":"start"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = http.Post(srv.URL+"/input", "application/json", strings.NewReader(`{"kind":"tap","x":0.5,"y":0.5}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		OK       bool `json:"ok"`
		Keyboard bool `json:"keyboard"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Keyboard {
		t.Fatalf("reader input response: %+v", out)
	}
}

func TestMinimizeHibernatesAndRestoresTabs(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(action string, fields map[string]any) Status {
		body := map[string]any{"action": action}
		for k, v := range fields {
			body[k] = v
		}
		data, _ := json.Marshal(body)
		resp, err := http.Post(srv.URL+"/action", "application/json", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("%s: HTTP %d: %s", action, resp.StatusCode, b)
		}
		var st Status
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := post("start", nil)
	st = post("navigate", map[string]any{"url": "https://example.com/a"})
	st = post("new_tab", map[string]any{"url": "https://example.com/b"})
	if len(st.Tabs) != 2 {
		t.Fatalf("tabs=%d", len(st.Tabs))
	}
	activeURL := ""
	for _, tab := range st.Tabs {
		if tab.ID == st.ActiveTab {
			activeURL = tab.URL
		}
	}
	st = post("minimize", nil)
	if st.Running || !st.Minimized || len(st.Tabs) != 0 {
		t.Fatalf("minimize should hibernate: %+v", st)
	}
	st = post("show", nil)
	if !st.Running || st.Minimized || len(st.Tabs) != 2 {
		t.Fatalf("show should restore tabs: %+v", st)
	}
	restoredActive := ""
	for _, tab := range st.Tabs {
		if tab.ID == st.ActiveTab {
			restoredActive = tab.URL
		}
	}
	if restoredActive != activeURL {
		t.Fatalf("active tab %q, want %q", restoredActive, activeURL)
	}
}

func TestChromiumMemoryLimits(t *testing.T) {
	if chromiumSoftRSS != int64(420)<<20 || chromiumHardRSS != int64(548)<<20 {
		t.Fatalf("limits soft=%d hard=%d", chromiumSoftRSS, chromiumHardRSS)
	}
}

func TestPageGuardLimitsYouTubeVimeoTwitchAndH264(t *testing.T) {
	for _, want := range []string{"youtube.com", `"small"`, "vimeo.com", "240p", "dailymotion.com", "twitch.tv", "MediaSource", "avc1", "vp9", "av01"} {
		if !strings.Contains(pageGuardScript, want) {
			t.Fatalf("page guard missing %q", want)
		}
	}
	if homeURL != "https://www.google.com/" {
		t.Fatalf("homeURL=%q", homeURL)
	}
}

func TestParseMountInfoFiltersSystemAndInternal(t *testing.T) {
	sample := "10 1 0:1 / / rw - rootfs rootfs rw\n" +
		"20 10 8:1 / /media/USB rw - vfat /dev/sda1 rw\n" +
		"21 10 8:2 / /media/az01-internal rw - ext4 /dev/mmcblk0p7 rw\n" +
		"22 10 8:3 / /media/tmp rw - tmpfs tmpfs rw\n" +
		"23 10 8:4 / /mnt/SD rw - exfat /dev/mmcblk1p1 rw\n" +
		"24 10 8:5 / /data rw - ext4 /dev/mmcblk0p8 rw\n"
	roots := parseMountInfo(sample)
	if len(roots) != 2 {
		t.Fatalf("roots=%+v, want USB and SD", roots)
	}
	if roots[0].Path != "/media/USB" || roots[1].Path != "/mnt/SD" {
		t.Fatalf("roots=%+v", roots)
	}
}

func TestDownloadPathValidationAndListing(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "Music")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	old := downloadRootsFunc
	downloadRootsFunc = func() []DownloadRoot { return []DownloadRoot{{Name: "USB", Path: root}} }
	defer func() { downloadRootsFunc = old }()

	if got, err := validateDownloadDir(sub); err != nil || got != sub {
		t.Fatalf("valid folder rejected: %q %v", got, err)
	}
	if _, err := validateDownloadDir(filepath.Join(root, "escape")); err == nil {
		t.Fatal("symlink escape accepted")
	}
	if _, err := validateDownloadDir("/data"); err == nil {
		t.Fatal("system path accepted")
	}
	list, err := listDirsAt(root)
	if err != nil || len(list.Dirs) != 1 || list.Dirs[0].Name != "Music" {
		t.Fatalf("list root: %+v %v", list, err)
	}
	if _, err := listDirsAt("/usr"); err == nil {
		t.Fatal("system path listed")
	}
}

func TestMovePendingDownloadIntoChosenFolder(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "Downloads")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	old := downloadRootsFunc
	downloadRootsFunc = func() []DownloadRoot { return []DownloadRoot{{Name: "USB", Path: root}} }
	defer func() { downloadRootsFunc = old }()

	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	incoming := downloadIncoming(dir)
	if err := os.MkdirAll(incoming, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(incoming, "song.mp3")
	if err := os.WriteFile(src, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-5 * time.Second)
	_ = os.Chtimes(src, oldTime, oldTime)
	a.settings.DownloadDir = dest
	movePendingDownloads(a)
	if _, err := os.Stat(filepath.Join(dest, "song.mp3")); err != nil {
		t.Fatalf("file not moved: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source still present: %v", err)
	}
}

func TestHistoryRecordRemoveAndClear(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.recordHistory("https://example.com/a", "A")
	a.recordHistory("https://example.com/a", "A updated")
	if len(a.history) != 1 || a.history[0].Title != "A updated" {
		t.Fatalf("dedupe history: %+v", a.history)
	}
	a.recordHistory("https://example.com/b", "B")
	if len(a.history) != 2 || a.history[0].URL != "https://example.com/b" {
		t.Fatalf("history order: %+v", a.history)
	}
	a.removeHistory("https://example.com/a")
	if len(a.history) != 1 || a.history[0].URL != "https://example.com/b" {
		t.Fatalf("remove history: %+v", a.history)
	}
	a.clearHistory()
	if len(a.history) != 0 {
		t.Fatalf("clear history: %+v", a.history)
	}
	a2, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(a2.history) != 0 {
		t.Fatalf("history persisted after clear: %+v", a2.history)
	}
}

func TestClearBrowsingDataOptions(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.recordHistory("https://example.com/a", "A")
	a.session = Session{Tabs: []StoredTab{{URL: "https://example.com/a"}}}
	cacheFile := filepath.Join(runtimeProfile(dir), "Default", "Cache", "data_0")
	cookieFile := filepath.Join(runtimeProfile(dir), "Default", "Cookies")
	for _, f := range []string{cacheFile, cookieFile} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Cache only: cache goes, cookies and history stay.
	if err := a.clearBrowsingData(&ActionRequest{Cache: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cacheFile); !os.IsNotExist(err) {
		t.Fatalf("cache file still present: %v", err)
	}
	if _, err := os.Stat(cookieFile); err != nil {
		t.Fatalf("cookies removed by cache clear: %v", err)
	}
	if len(a.history) != 1 {
		t.Fatalf("history cleared by cache clear: %+v", a.history)
	}
	// Cookies+session: profile and session go, history stays.
	if err := a.clearBrowsingData(&ActionRequest{Cookies: true, Session: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cookieFile); !os.IsNotExist(err) {
		t.Fatalf("cookies still present: %v", err)
	}
	if len(a.session.Tabs) != 0 {
		t.Fatalf("session not cleared: %+v", a.session)
	}
	if len(a.history) != 1 {
		t.Fatalf("history cleared by cookie clear: %+v", a.history)
	}
	// History only.
	if err := a.clearBrowsingData(&ActionRequest{History: true}); err != nil {
		t.Fatal(err)
	}
	if len(a.history) != 0 {
		t.Fatalf("history not cleared: %+v", a.history)
	}
	if err := a.clearBrowsingData(&ActionRequest{}); err == nil {
		t.Fatal("empty clear accepted")
	}
}

func TestSiteModeAndZoomSettings(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) (int, Status) {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		_ = json.NewDecoder(resp.Body).Decode(&st)
		return resp.StatusCode, st
	}
	if code, st := post(`{"action":"set_site_mode","siteMode":"desktop"}`); code != 200 || st.Settings.SiteMode != "desktop" {
		t.Fatalf("set desktop: %d %+v", code, st.Settings)
	}
	if code, st := post(`{"action":"set_site_mode","siteMode":"mobile"}`); code != 200 || st.Settings.SiteMode != "mobile" {
		t.Fatalf("set mobile: %d %+v", code, st.Settings)
	}
	if code, _ := post(`{"action":"set_site_mode","siteMode":"tablet"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid site mode accepted: %d", code)
	}
	if code, st := post(`{"action":"set_zoom","zoom":120}`); code != 200 || st.Settings.Zoom != 120 {
		t.Fatalf("set zoom: %d %+v", code, st.Settings)
	}
	if code, _ := post(`{"action":"set_zoom","zoom":40}`); code != http.StatusBadRequest {
		t.Fatalf("zoom 40 accepted: %d", code)
	}
	if code, _ := post(`{"action":"set_zoom","zoom":210}`); code != http.StatusBadRequest {
		t.Fatalf("zoom 210 accepted: %d", code)
	}
	a2, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a2.settings.SiteMode != "mobile" || a2.settings.Zoom != 120 {
		t.Fatalf("settings not persisted: %+v", a2.settings)
	}
}

func TestPasswordStoreSaveAndFill(t *testing.T) {
	dir := t.TempDir()
	s, err := newPasswordStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save("https://example.com", "alice", "secret1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("https://example.com", "bob", "secret2"); err != nil {
		t.Fatal(err)
	}
	creds, err := s.Fill("https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(creds) != 2 {
		t.Fatalf("expected 2 credentials, got %d", len(creds))
	}
	byUser := map[string]string{}
	for _, c := range creds {
		byUser[c.Username] = c.Password
	}
	if byUser["alice"] != "secret1" || byUser["bob"] != "secret2" {
		t.Fatalf("wrong credentials: %+v", creds)
	}
	// Different origin must not return credentials.
	if creds, err := s.Fill("https://other.com"); err != nil || len(creds) != 0 {
		t.Fatalf("cross-origin fill should be empty: %d %v", len(creds), err)
	}
	// Persistence: new store must read the same data.
	s2, err := newPasswordStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	creds, err = s2.Fill("https://example.com")
	if err != nil || len(creds) != 2 {
		t.Fatalf("persistence failed: %d %v", len(creds), err)
	}
}

func TestPasswordStoreAADMismatch(t *testing.T) {
	dir := t.TempDir()
	s, err := newPasswordStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save("https://example.com", "alice", "secret1"); err != nil {
		t.Fatal(err)
	}
	// Tamper with the username: decryption must fail because AAD covers origin+username.
	s.mu.Lock()
	s.data.Entries[0].Username = "notalice"
	s.mu.Unlock()
	creds, err := s.Fill("https://example.com")
	if err != nil || len(creds) != 0 {
		t.Fatalf("tampered username should fail to decrypt: %d %v", len(creds), err)
	}
}

func TestNormalizeOriginRejectsInsecure(t *testing.T) {
	cases := []string{
		"http://example.com",
		"http://192.168.1.1/x",
		"ftp://example.com",
		"file:///etc/passwd",
		"",
	}
	for _, c := range cases {
		if _, err := normalizeOrigin(c); err == nil {
			t.Fatalf("normalizeOrigin(%q) should reject insecure origin", c)
		}
	}
	// Loopback http is allowed.
	if _, err := normalizeOrigin("http://127.0.0.1:8080/"); err != nil {
		t.Fatalf("loopback http should be allowed: %v", err)
	}
	if _, err := normalizeOrigin("http://localhost/"); err != nil {
		t.Fatalf("localhost http should be allowed: %v", err)
	}
	if _, err := normalizeOrigin("https://example.com/path?x=1"); err != nil {
		t.Fatalf("https should be allowed: %v", err)
	}
}

func TestPasswordStoreLimit(t *testing.T) {
	dir := t.TempDir()
	s, err := newPasswordStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxPasswordEntries; i++ {
		if err := s.Save("https://example.com", fmt.Sprintf("user%d", i), "pw"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Save("https://example.com", "extra", "pw"); err == nil {
		t.Fatal("store should be full")
	}
}

func TestPasswordActionsHTTP(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) (int, Status) {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		_ = json.NewDecoder(resp.Body).Decode(&st)
		return resp.StatusCode, st
	}
	// Save via pending save flow: first set pending, then save with empty password (falls back to pending).
	a.setPendingSave("https://example.com", "alice", "pendingpw")
	if code, st := post(`{"action":"save_password","origin":"https://example.com","username":"alice","password":""}`); code != 200 || st.Settings.SavePasswords != true {
		t.Fatalf("save_password: %d %+v", code, st.Settings)
	}
	// Password should be stored and retrievable via status list.
	if len(a.passwords.List()) != 1 {
		t.Fatalf("expected 1 stored password, got %d", len(a.passwords.List()))
	}
	// Delete.
	id := a.passwords.List()[0].ID
	if code, _ := post(`{"action":"delete_password","id":"` + id + `"}`); code != 200 {
		t.Fatalf("delete_password: %d", code)
	}
	if len(a.passwords.List()) != 0 {
		t.Fatalf("expected 0 after delete, got %d", len(a.passwords.List()))
	}
	// Clear all.
	if err := a.passwords.Save("https://example.com", "alice", "pw"); err != nil {
		t.Fatal(err)
	}
	if code, _ := post(`{"action":"clear_passwords"}`); code != 200 {
		t.Fatalf("clear_passwords: %d", code)
	}
	if len(a.passwords.List()) != 0 {
		t.Fatalf("expected 0 after clear, got %d", len(a.passwords.List()))
	}
	// Insecure origin rejected.
	if code, _ := post(`{"action":"save_password","origin":"http://evil.com","username":"x","password":"p"}`); code != http.StatusBadRequest {
		t.Fatalf("insecure origin should be rejected: %d", code)
	}
}

func TestSearchEngineNormalizeAndAction(t *testing.T) {
	if got := normalizeInputWith("cat videos", "chromium", "bing"); got != "https://www.bing.com/search?q=cat+videos" {
		t.Fatalf("bing search=%q", got)
	}
	if got := normalizeInputWith("cat videos", "chromium", "duckduckgo"); got != "https://duckduckgo.com/?q=cat+videos" {
		t.Fatalf("ddg search=%q", got)
	}
	if got := normalizeInputWith("cat videos", "reader", "bing"); got != "https://html.duckduckgo.com/html/?q=cat+videos" {
		t.Fatalf("reader search=%q", got)
	}
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) (int, Status) {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		_ = json.NewDecoder(resp.Body).Decode(&st)
		return resp.StatusCode, st
	}
	if code, st := post(`{"action":"set_search_engine","searchEngine":"bing"}`); code != 200 || st.Settings.SearchEngine != "bing" {
		t.Fatalf("set engine: %d %+v", code, st.Settings)
	}
	if got := a.normalizeInput("cat videos", "chromium"); got != "https://www.bing.com/search?q=cat+videos" {
		t.Fatalf("app normalize=%q", got)
	}
	if code, _ := post(`{"action":"set_search_engine","searchEngine":"ask"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid engine accepted: %d", code)
	}
	a2, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a2.settings.SearchEngine != "bing" {
		t.Fatalf("engine not persisted: %q", a2.settings.SearchEngine)
	}
}

func TestClearBookmarksAndPullRefreshActions(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) (int, Status) {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		_ = json.NewDecoder(resp.Body).Decode(&st)
		return resp.StatusCode, st
	}
	if code, _ := post(`{"action":"add_bookmark","url":"https://example.com","title":"Example"}`); code != 200 {
		t.Fatalf("add bookmark: %d", code)
	}
	if code, st := post(`{"action":"clear_bookmarks"}`); code != 200 || len(st.Bookmarks) != 0 {
		t.Fatalf("clear bookmarks: %d %+v", code, st.Bookmarks)
	}
	if code, _ := post(`{"action":"pull_refresh"}`); code != http.StatusBadRequest {
		t.Fatalf("pull_refresh without tab should fail: %d", code)
	}
}

func TestClearOnExitAction(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.recordHistory("https://example.com/a", "A")
	if err := a.passwords.Save("https://example.com", "alice", "pw"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) (int, Status) {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st Status
		_ = json.NewDecoder(resp.Body).Decode(&st)
		return resp.StatusCode, st
	}
	if code, _ := post(`{"action":"add_bookmark","url":"https://example.com","title":"Example"}`); code != 200 {
		t.Fatalf("add bookmark: %d", code)
	}
	counts := func() (int, int, int) {
		a.mu.Lock()
		defer a.mu.Unlock()
		return len(a.history), len(a.session.Tabs), len(a.bookmarks)
	}
	// ClearOnExit off: kill keeps history and saved session.
	if code, _ := post(`{"action":"kill"}`); code != 200 {
		t.Fatalf("kill: %d", code)
	}
	if h, _, _ := counts(); h != 1 {
		t.Fatalf("history cleared with clearOnExit off: %d", h)
	}
	// ClearOnExit on: kill clears history and session but keeps bookmarks/passwords.
	if code, _ := post(`{"action":"set_clear_on_exit","clearOnExit":true}`); code != 200 {
		t.Fatalf("set clearOnExit: %d", code)
	}
	if code, _ := post(`{"action":"kill"}`); code != 200 {
		t.Fatalf("kill 2: %d", code)
	}
	if h, s, b := counts(); h != 0 || s != 0 || b != 1 {
		t.Fatalf("clear on exit wrong: history=%d session=%d bookmarks=%d", h, s, b)
	}
	if _, err := os.Stat(a.sessionPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session.json still present: %v", err)
	}
	if len(a.passwords.List()) != 1 {
		t.Fatalf("passwords should be kept on clear on exit")
	}
}

func TestSelectionActionsSmoke(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newServer(a).Handler)
	defer srv.Close()
	post := func(body string) int {
		resp, err := http.Post(srv.URL+"/action", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := post(`{"action":"selection_dismiss"}`); code != 200 {
		t.Fatalf("selection_dismiss: %d", code)
	}
	if code := post(`{"action":"select_at","x":0.5,"y":0.5}`); code != http.StatusBadRequest {
		t.Fatalf("select_at without chromium should fail: %d", code)
	}
	if code := post(`{"action":"selection_paste"}`); code != http.StatusBadRequest {
		t.Fatalf("paste without chromium should fail: %d", code)
	}
}

func TestStartEngineChoices(t *testing.T) {
	dir := t.TempDir()
	a, err := newApp(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.browser.StartEngine(false, "bogus"); err == nil {
		t.Fatal("unknown engine accepted")
	}
	if err := a.browser.StartEngine(false, "chromium"); err == nil {
		t.Fatal("chromium started without runtime")
	}
	if err := a.browser.StartEngine(false, "reader"); err != nil {
		t.Fatalf("reader start failed: %v", err)
	}
	if got := a.browser.EngineName(); got != "reader" {
		t.Fatalf("engine=%q", got)
	}
	a.browser.Kill()
}

func TestFixRuntimePermissionsAndBinaryPath(t *testing.T) {
	dir := t.TempDir()
	root := runtimeRoot(dir)
	bin := filepath.Join(root, "usr/lib/chromium/chromium-headless-shell")
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/true\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	wrapperDir := filepath.Join(root, "usr/bin")
	if err := os.MkdirAll(wrapperDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wrapperDir, "chromium-headless-shell"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	fixRuntimePermissions(dir)
	if st, err := os.Stat(filepath.Dir(bin)); err != nil || st.Mode().Perm() != 0o755 {
		t.Fatalf("runtime dir mode=%v err=%v", st.Mode().Perm(), err)
	}
	if st, err := os.Stat(bin); err != nil || st.Mode().Perm() != 0o755 {
		t.Fatalf("binary mode=%v err=%v", st.Mode().Perm(), err)
	}
	got, err := findChromiumBinary(root)
	if err != nil || got != bin {
		t.Fatalf("findChromiumBinary=%q err=%v", got, err)
	}
	// Without the real binary the /usr/bin wrapper script must not be used.
	_ = os.Remove(bin)
	if _, err := findChromiumBinary(root); err == nil {
		t.Fatal("wrapper script accepted as Chromium binary")
	}
}

func TestEnsureTraversableParents(t *testing.T) {
	base := t.TempDir()
	parent := filepath.Join(base, "mods-state")
	dir := filepath.Join(parent, "web-browser")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	fixRuntimePermissions(dir)
	if st, err := os.Stat(parent); err != nil || st.Mode().Perm()&0o011 != 0o011 {
		t.Fatalf("parent not traversable: %v %v", st.Mode().Perm(), err)
	}
	if st, err := os.Stat(dir); err != nil || st.Mode().Perm() != 0o711 {
		t.Fatalf("dir mode=%v err=%v", st.Mode().Perm(), err)
	}
}
