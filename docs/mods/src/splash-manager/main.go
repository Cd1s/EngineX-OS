// Command splash-server is the standalone zero-dependency Go server for the
// Splash Manager community Mod (#170, originally by DJ MR. BROWN).
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const modVersion = "1.0.3"

var splashVariants = []string{
	"SplashScreen.png",
	"SplashScreen_16x9.png",
	"SplashScreen_portrait.png",
}

type config struct {
	stateDir   string
	backupDir  string
	customPath string
	stateFile  string
	pidFile    string
	packsDir   string
	listenAddr string
	healthAddr string
}

func loadConfig() config {
	base := os.Getenv("ENGINEX_MOD_STATE")
	if base == "" {
		base = "/data/enginex/mods-state"
	}
	packsDir := os.Getenv("ENGINEX_UI_PACKS")
	if packsDir == "" {
		packsDir = "/data/enginex/ui/packs"
	}
	listenAddr := os.Getenv("SPLASH_LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = ":8081"
	}
	stateDir := filepath.Join(base, "splash-manager")
	return config{
		stateDir:   stateDir,
		backupDir:  filepath.Join(stateDir, "backup"),
		customPath: filepath.Join(stateDir, "custom.png"),
		stateFile:  filepath.Join(stateDir, "state.json"),
		pidFile:    filepath.Join(stateDir, "server.pid"),
		packsDir:   packsDir,
		listenAddr: listenAddr,
		healthAddr: deriveHealthAddr(listenAddr),
	}
}

func deriveHealthAddr(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "127.0.0.1:8081"
	}
	switch host {
	case "", "0.0.0.0":
		return net.JoinHostPort("127.0.0.1", port)
	case "::":
		return net.JoinHostPort("::1", port)
	default:
		return net.JoinHostPort(host, port)
	}
}

type targetEntry struct {
	ExistedOriginally bool   `json:"existedOriginally"`
	OriginalSha256    string `json:"originalSha256,omitempty"`
	LastWrittenSha256 string `json:"lastWrittenSha256,omitempty"`
}

type splashState struct {
	Version int                    `json:"version"`
	Entries map[string]targetEntry `json:"entries"`
}

type manager struct {
	cfg config
	mu  sync.Mutex
}

func newManager(cfg config) *manager {
	return &manager{cfg: cfg}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	cfg := loadConfig()
	mgr := newManager(cfg)

	switch cmd {
	case "serve":
		if err := serve(mgr, cfg, stderr); err != nil {
			fmt.Fprintf(stderr, "splash-server: %v\n", err)
			return 1
		}
		return 0
	case "reapply":
		if err := mgr.reapply(); err != nil {
			fmt.Fprintf(stderr, "splash-server reapply: %v\n", err)
			return 1
		}
		return 0
	case "health":
		if !probeHealth(cfg.healthAddr, 15) {
			fmt.Fprintln(stderr, "splash-server did not become healthy")
			return 1
		}
		return 0
	case "health-once":
		if !probeHealth(cfg.healthAddr, 1) {
			fmt.Fprintln(stderr, "splash-server health check failed")
			return 1
		}
		return 0
	case "stop":
		if err := stopServer(cfg.pidFile, stderr); err != nil {
			fmt.Fprintf(stderr, "splash-server stop: %v\n", err)
			return 1
		}
		return 0
	case "restore":
		if _, _, err := mgr.restore(false); err != nil {
			fmt.Fprintf(stderr, "splash-server restore: %v\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(stderr, "usage: splash-server [serve|reapply|health|health-once|stop|restore]")
		return 2
	}
}

func probeHealth(addr string, attempts int) bool {
	client := &http.Client{Timeout: 200 * time.Millisecond}
	urlStr := "http://" + addr + "/status"
	for i := 0; i < attempts; i++ {
		if i > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		resp, err := client.Get(urlStr)
		if err != nil {
			continue
		}
		var body struct {
			OK bool `json:"ok"`
		}
		decErr := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK && decErr == nil && body.OK {
			return true
		}
	}
	return false
}

func stopServer(pidFile string, stderr io.Writer) error {
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	pidStr := strings.TrimSpace(string(raw))
	pid, err := strconv.Atoi(pidStr)
	if err != nil || pid <= 1 {
		_ = os.Remove(pidFile)
		return nil
	}

	procDir := filepath.Join("/proc", strconv.Itoa(pid))
	if _, err := os.Stat(procDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			_ = os.Remove(pidFile)
			return nil
		}
		return err
	}

	if !isSplashServerServeProc(pid) {
		fmt.Fprintf(stderr, "splash-server stop: stale pid %d is not splash-server serve; removing pidfile\n", pid)
		_ = os.Remove(pidFile)
		return nil
	}

	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}

	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !procAlive(pid) {
			_ = os.Remove(pidFile)
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}

	if procAlive(pid) && isSplashServerServeProc(pid) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		killDeadline := time.Now().Add(1 * time.Second)
		for time.Now().Before(killDeadline) {
			if !procAlive(pid) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	_ = os.Remove(pidFile)
	return nil
}

func isSplashServerServeProc(pid int) bool {
	cmdline, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil || len(cmdline) == 0 {
		return false
	}
	parts := strings.Split(string(cmdline), "\x00")
	hasBinary := false
	hasServe := false
	for _, p := range parts {
		if p == "" {
			continue
		}
		if strings.HasPrefix(filepath.Base(p), "splash-server") {
			hasBinary = true
		}
		if p == "serve" {
			hasServe = true
		}
	}
	return hasBinary && hasServe
}

func procAlive(pid int) bool {
	statBytes, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return false
	}
	s := string(statBytes)
	rparen := strings.LastIndexByte(s, ')')
	if rparen == -1 || rparen+2 >= len(s) {
		return false
	}
	fields := strings.Fields(s[rparen+1:])
	if len(fields) == 0 {
		return false
	}
	return fields[0] != "Z" && fields[0] != "X"
}

func serve(mgr *manager, cfg config, stderr io.Writer) error {
	if err := mgr.reapply(); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.listenAddr)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Handler:           mgr.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sigCh)

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-sigCh:
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
		}
		return <-errCh
	}
}

func (m *manager) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")

		if !validHost(r.Host) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			if originVals, ok := r.Header["Origin"]; ok {
				if len(originVals) != 1 || !validOrigin(originVals[0], r.Host) {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
			}
		}

		switch r.URL.Path {
		case "/":
			if r.Method != http.MethodGet {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, indexHTML)
		case "/status":
			if r.Method != http.MethodGet {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			m.handleStatus(w)
		case "/current.png":
			if r.Method != http.MethodGet {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			m.handleCurrentPNG(w)
		case "/upload":
			if r.Method != http.MethodPost {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			m.handleUpload(w, r)
		case "/restore":
			if r.Method != http.MethodPost {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			m.handleRestore(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

func (m *manager) handleStatus(w http.ResponseWriter) {
	packs, _ := discoverPacks(m.cfg.packsDir)
	customActive := false
	if st, err := os.Lstat(m.cfg.customPath); err == nil && st.Mode().IsRegular() {
		customActive = true
	}
	resp := struct {
		OK           bool     `json:"ok"`
		Version      string   `json:"version"`
		CustomActive bool     `json:"customActive"`
		Packs        []string `json:"packs"`
		Variants     []string `json:"variants"`
	}{
		OK:           true,
		Version:      modVersion,
		CustomActive: customActive,
		Packs:        packs,
		Variants:     splashVariants,
	}
	if resp.Packs == nil {
		resp.Packs = []string{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (m *manager) handleCurrentPNG(w http.ResponseWriter) {
	packs, err := discoverPacks(m.cfg.packsDir)
	if err != nil {
		http.NotFound(w, nil)
		return
	}
	ordered := make([]string, 0, len(packs))
	hasEn := false
	for _, p := range packs {
		if p == "en" {
			hasEn = true
		} else {
			ordered = append(ordered, p)
		}
	}
	if hasEn {
		ordered = append([]string{"en"}, ordered...)
	}
	for _, lang := range ordered {
		rel := filepath.Join(lang, "Skins", "Embedded", "img", "SplashScreen.png")
		if err := checkNoSymlinks(m.cfg.packsDir, rel); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(m.cfg.packsDir, rel))
		if err != nil {
			continue
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
		return
	}
	http.NotFound(w, nil)
}

func (m *manager) handleUpload(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "image/png" {
		http.Error(w, "Content-Type must be image/png", http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPNGBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "PNG exceeds 4 MiB limit", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, "Empty request body", http.StatusBadRequest)
		return
	}
	if err := validatePNG(data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := m.applyCustom(data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to apply splash: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "OK")
}

func (m *manager) handleRestore(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/x-restore" {
		http.Error(w, "Content-Type must be application/x-restore", http.StatusBadRequest)
		return
	}
	restoredCount, hadCustom, err := m.restore(true)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to restore: %v", err), http.StatusInternalServerError)
		return
	}
	if restoredCount == 0 && !hadCustom {
		http.Error(w, "No backup or custom splash active", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "OK")
}

// validHost validates the HTTP Host header against IPv4/IPv6 literals,
// localhost, and *.local hostnames.
func validHost(hostHeader string) bool {
	host, _, ok := parseHostHeader(hostHeader)
	if !ok {
		return false
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	return isValidDotLocal(host)
}

func parseHostHeader(raw string) (host string, port string, ok bool) {
	if raw == "" || strings.ContainsAny(raw, " \t\r\n/@\\?#") {
		return "", "", false
	}
	if strings.HasPrefix(raw, "[") {
		end := strings.IndexByte(raw, ']')
		if end <= 1 {
			return "", "", false
		}
		h := raw[1:end]
		if _, err := netip.ParseAddr(h); err != nil {
			return "", "", false
		}
		rest := raw[end+1:]
		if rest == "" {
			return h, "", true
		}
		if !strings.HasPrefix(rest, ":") {
			return "", "", false
		}
		p := rest[1:]
		if !validPort(p) {
			return "", "", false
		}
		return h, p, true
	}
	if strings.Contains(raw, "]") {
		return "", "", false
	}
	colon := strings.IndexByte(raw, ':')
	if colon == -1 {
		return raw, "", true
	}
	if strings.IndexByte(raw[colon+1:], ':') != -1 {
		return "", "", false
	}
	h := raw[:colon]
	p := raw[colon+1:]
	if h == "" || !validPort(p) {
		return "", "", false
	}
	return h, p, true
}

func validPort(p string) bool {
	if p == "" {
		return false
	}
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535
}

func isValidDotLocal(host string) bool {
	if len(host) > 253 {
		return false
	}
	lower := strings.ToLower(host)
	if !strings.HasSuffix(lower, ".local") {
		return false
	}
	labels := strings.Split(lower, ".")
	if len(labels) < 2 {
		return false
	}
	for _, lbl := range labels {
		if len(lbl) == 0 || len(lbl) > 63 {
			return false
		}
		if lbl[0] == '-' || lbl[len(lbl)-1] == '-' {
			return false
		}
		for i := 0; i < len(lbl); i++ {
			c := lbl[i]
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

// validOrigin validates that an Origin header (when present) matches the
// request's Host header in scheme, host, and normalized port.
func validOrigin(originHeader, hostHeader string) bool {
	if originHeader == "" || strings.EqualFold(originHeader, "null") {
		return false
	}
	u, err := url.Parse(originHeader)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	if u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	reqHost, reqPort, ok := parseHostHeader(hostHeader)
	if !ok || !validHost(hostHeader) {
		return false
	}
	origHost := u.Hostname()
	origPort := u.Port()
	if origHost == "" {
		return false
	}
	if !hostsEqual(origHost, reqHost) {
		return false
	}
	defaultPort := "80"
	if scheme == "https" {
		defaultPort = "443"
	}
	if origPort == "" {
		origPort = defaultPort
	}
	if reqPort == "" {
		reqPort = defaultPort
	}
	return origPort == reqPort
}

func hostsEqual(a, b string) bool {
	ipA, errA := netip.ParseAddr(a)
	ipB, errB := netip.ParseAddr(b)
	if errA == nil && errB == nil {
		return ipA == ipB
	}
	return strings.EqualFold(a, b)
}

func discoverPacks(packsDir string) ([]string, error) {
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, err
	}
	var packs []string
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\") || name == ".." {
			continue
		}
		info, err := os.Lstat(filepath.Join(packsDir, name))
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			continue
		}
		packs = append(packs, name)
	}
	sort.Strings(packs)
	return packs, nil
}

func checkNoSymlinks(root, rel string) error {
	clean := filepath.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
		return fmt.Errorf("unsafe relative path %q", rel)
	}
	cur := root
	parts := strings.Split(clean, string(filepath.Separator))
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("unsafe path component in %q", rel)
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink rejected at %s", cur)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return fmt.Errorf("non-directory component at %s", cur)
		}
	}
	return nil
}

func mkdirAllSafe(root, relDir string, perm os.FileMode) error {
	if err := checkNoSymlinks(root, relDir); err != nil {
		return err
	}
	cur := root
	for _, part := range strings.Split(filepath.Clean(relDir), string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if err := os.Mkdir(cur, perm); err != nil && !errors.Is(err, os.ErrExist) {
					return err
				}
				continue
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("unsafe directory component %s", cur)
		}
	}
	return nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func entryKey(lang, variant string) string {
	return lang + "/" + variant
}

func backupName(lang, variant string) string {
	return lang + "__" + variant
}

func (m *manager) loadOrMigrateStateLocked() (*splashState, error) {
	if err := os.MkdirAll(m.cfg.stateDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(m.cfg.backupDir, 0755); err != nil {
		return nil, err
	}
	if err := checkNoSymlinks(m.cfg.stateDir, "state.json"); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(m.cfg.stateFile)
	if err == nil {
		var st splashState
		if err := json.Unmarshal(raw, &st); err != nil {
			return nil, err
		}
		if st.Entries == nil {
			st.Entries = map[string]targetEntry{}
		}
		return &st, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	st := &splashState{
		Version: 1,
		Entries: map[string]targetEntry{},
	}

	// Legacy v1.0.2 migration when backup/.done exists.
	if _, doneErr := os.Lstat(filepath.Join(m.cfg.backupDir, ".done")); doneErr == nil {
		bEntries, _ := os.ReadDir(m.cfg.backupDir)
		for _, be := range bEntries {
			name := be.Name()
			if name == ".done" || !strings.Contains(name, "__") {
				continue
			}
			parts := strings.SplitN(name, "__", 2)
			if len(parts) != 2 {
				continue
			}
			lang, variant := parts[0], parts[1]
			if err := checkNoSymlinks(m.cfg.backupDir, name); err != nil {
				continue
			}
			bData, err := os.ReadFile(filepath.Join(m.cfg.backupDir, name))
			if err != nil {
				continue
			}
			st.Entries[entryKey(lang, variant)] = targetEntry{
				ExistedOriginally: true,
				OriginalSha256:    sha256Hex(bData),
			}
		}

		// Detect active v1.0.2 custom splash by comparing en/SplashScreen.png with its backup.
		enRel := filepath.Join("en", "Skins", "Embedded", "img", "SplashScreen.png")
		if err := checkNoSymlinks(m.cfg.packsDir, enRel); err == nil {
			if enData, err := os.ReadFile(filepath.Join(m.cfg.packsDir, enRel)); err == nil && validatePNG(enData) == nil {
				enHash := sha256Hex(enData)
				enBackup, hasEnBackup := st.Entries[entryKey("en", "SplashScreen.png")]
				if hasEnBackup && enHash != enBackup.OriginalSha256 {
					if _, cErr := os.Lstat(m.cfg.customPath); errors.Is(cErr, os.ErrNotExist) {
						_ = writeFileAtomic(m.cfg.customPath, enData, 0644)
					}
					if packs, pErr := discoverPacks(m.cfg.packsDir); pErr == nil {
						for _, lang := range packs {
							for _, variant := range splashVariants {
								rel := filepath.Join(lang, "Skins", "Embedded", "img", variant)
								if err := checkNoSymlinks(m.cfg.packsDir, rel); err != nil {
									continue
								}
								curData, err := os.ReadFile(filepath.Join(m.cfg.packsDir, rel))
								if err != nil || sha256Hex(curData) != enHash {
									continue
								}
								k := entryKey(lang, variant)
								ent := st.Entries[k]
								ent.LastWrittenSha256 = enHash
								st.Entries[k] = ent
							}
						}
					}
				}
			}
		}
		if err := m.saveStateLocked(st); err != nil {
			return nil, err
		}
	}

	return st, nil
}

func (m *manager) saveStateLocked(st *splashState) error {
	if err := checkNoSymlinks(m.cfg.stateDir, "state.json"); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(m.cfg.stateFile, data, 0644)
}

func (m *manager) applyCustom(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	st, err := m.loadOrMigrateStateLocked()
	if err != nil {
		return err
	}
	if err := checkNoSymlinks(m.cfg.stateDir, "custom.png"); err != nil {
		return err
	}
	if err := writeFileAtomic(m.cfg.customPath, data, 0644); err != nil {
		return err
	}
	return m.applyToPacksLocked(st, data)
}

func (m *manager) reapply() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	st, err := m.loadOrMigrateStateLocked()
	if err != nil {
		return err
	}
	if err := checkNoSymlinks(m.cfg.stateDir, "custom.png"); err != nil {
		return err
	}
	data, err := os.ReadFile(m.cfg.customPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := validatePNG(data); err != nil {
		return fmt.Errorf("stored custom.png invalid: %w", err)
	}
	return m.applyToPacksLocked(st, data)
}

func (m *manager) applyToPacksLocked(st *splashState, customData []byte) error {
	packs, err := discoverPacks(m.cfg.packsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return m.saveStateLocked(st)
		}
		return err
	}
	customHash := sha256Hex(customData)

	for _, lang := range packs {
		relDir := filepath.Join(lang, "Skins", "Embedded", "img")
		for _, variant := range splashVariants {
			relPath := filepath.Join(relDir, variant)
			if err := checkNoSymlinks(m.cfg.packsDir, relPath); err != nil {
				return err
			}
			targetPath := filepath.Join(m.cfg.packsDir, relPath)
			key := entryKey(lang, variant)
			ent, hasRecord := st.Entries[key]

			curData, readErr := os.ReadFile(targetPath)
			if readErr == nil {
				curHash := sha256Hex(curData)
				if hasRecord && ent.LastWrittenSha256 == customHash && curHash == ent.LastWrittenSha256 {
					continue
				}
				needsBackup := !hasRecord ||
					(ent.LastWrittenSha256 != "" && curHash != ent.LastWrittenSha256) ||
					(ent.LastWrittenSha256 == "" && curHash != ent.OriginalSha256)
				if needsBackup {
					bName := backupName(lang, variant)
					if err := checkNoSymlinks(m.cfg.backupDir, bName); err != nil {
						return err
					}
					if err := writeFileAtomic(filepath.Join(m.cfg.backupDir, bName), curData, 0644); err != nil {
						return err
					}
					ent.ExistedOriginally = true
					ent.OriginalSha256 = curHash
				}
			} else if errors.Is(readErr, os.ErrNotExist) {
				if !hasRecord || ent.LastWrittenSha256 != "" {
					bName := backupName(lang, variant)
					if err := checkNoSymlinks(m.cfg.backupDir, bName); err == nil {
						_ = os.Remove(filepath.Join(m.cfg.backupDir, bName))
					}
					ent.ExistedOriginally = false
					ent.OriginalSha256 = ""
				}
			} else {
				return readErr
			}

			if err := mkdirAllSafe(m.cfg.packsDir, relDir, 0755); err != nil {
				return err
			}
			if err := writeFileAtomic(targetPath, customData, 0644); err != nil {
				return err
			}
			ent.LastWrittenSha256 = customHash
			st.Entries[key] = ent
		}
	}

	return m.saveStateLocked(st)
}

func (m *manager) restore(clearCustom bool) (restoredCount int, hadCustom bool, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	st, err := m.loadOrMigrateStateLocked()
	if err != nil {
		return 0, false, err
	}

	keys := make([]string, 0, len(st.Entries))
	for k := range st.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		ent := st.Entries[key]
		if ent.LastWrittenSha256 == "" {
			continue
		}
		parts := strings.SplitN(key, "/", 2)
		if len(parts) != 2 {
			continue
		}
		lang, variant := parts[0], parts[1]
		relPath := filepath.Join(lang, "Skins", "Embedded", "img", variant)
		if err := checkNoSymlinks(m.cfg.packsDir, relPath); err != nil {
			return restoredCount, hadCustom, err
		}
		targetPath := filepath.Join(m.cfg.packsDir, relPath)

		curData, readErr := os.ReadFile(targetPath)
		if readErr == nil && sha256Hex(curData) != ent.LastWrittenSha256 {
			// Externally modified (e.g. firmware update): do not clobber.
			ent.LastWrittenSha256 = ""
			st.Entries[key] = ent
			continue
		} else if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return restoredCount, hadCustom, readErr
		}

		if ent.ExistedOriginally {
			bName := backupName(lang, variant)
			if err := checkNoSymlinks(m.cfg.backupDir, bName); err != nil {
				return restoredCount, hadCustom, err
			}
			bData, bErr := os.ReadFile(filepath.Join(m.cfg.backupDir, bName))
			if bErr == nil {
				if err := mkdirAllSafe(m.cfg.packsDir, filepath.Join(lang, "Skins", "Embedded", "img"), 0755); err != nil {
					return restoredCount, hadCustom, err
				}
				if err := writeFileAtomic(targetPath, bData, 0644); err != nil {
					return restoredCount, hadCustom, err
				}
				restoredCount++
			}
			ent.LastWrittenSha256 = ""
			st.Entries[key] = ent
		} else {
			if rmErr := os.Remove(targetPath); rmErr == nil {
				restoredCount++
			} else if !errors.Is(rmErr, os.ErrNotExist) {
				return restoredCount, hadCustom, rmErr
			}
			ent.LastWrittenSha256 = ""
			st.Entries[key] = ent
		}
	}

	if clearCustom {
		if err := checkNoSymlinks(m.cfg.stateDir, "custom.png"); err != nil {
			return restoredCount, hadCustom, err
		}
		if _, statErr := os.Lstat(m.cfg.customPath); statErr == nil {
			hadCustom = true
			if rmErr := os.Remove(m.cfg.customPath); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				return restoredCount, hadCustom, rmErr
			}
		}
	}

	if err := m.saveStateLocked(st); err != nil {
		return restoredCount, hadCustom, err
	}
	return restoredCount, hadCustom, nil
}
