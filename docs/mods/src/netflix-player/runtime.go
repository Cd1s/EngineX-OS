package main

import (
	"archive/tar"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ulikunitz/xz"
)

type runtimePackage struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	URL      string `json:"url"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
}

var runtimePackages = func() []runtimePackage {
	var out []runtimePackage
	if err := json.Unmarshal([]byte(runtimeManifestJSON), &out); err != nil {
		return nil
	}
	return out
}()

var installMu sync.Mutex
var installState InstallState

// errOffline marks a failed connectivity preflight so the UI can tell "no
// internet" apart from a real download/extract error.
var errOffline = errors.New("no internet connection")

func runtimeDir(dir string) string     { return filepath.Join(dir, "runtime") }
func runtimeRoot(dir string) string    { return filepath.Join(dir, "runtime", "root") }
func runtimeCache(dir string) string   { return filepath.Join(dir, "runtime", "cache") }
func runtimeMarker(dir string) string  { return filepath.Join(dir, "runtime", "installed.json") }
func runtimeProfile(dir string) string { return filepath.Join(dir, "profile") }

type runtimeMarkerFile struct {
	Version        string `json:"version"`
	Packages       int    `json:"packages"`
	InstalledAt    string `json:"installedAt"`
	ChromiumBinary string `json:"chromiumBinary"`
}

func sharedRuntimeRoot(dir string) string {
	sbase := filepath.Join(filepath.Dir(dir), "web-browser", "runtime")
	var m runtimeMarkerFile
	if err := readJSON(filepath.Join(sbase, "installed.json"), &m); err != nil || m.Packages < len(runtimePackages) {
		return ""
	}
	root := filepath.Join(sbase, "root")
	if _, err := findChromiumBinary(root); err != nil {
		return ""
	}
	return root
}

func chromiumRoot(dir string) string {
	if _, err := findChromiumBinary(runtimeRoot(dir)); err == nil {
		return runtimeRoot(dir)
	}
	if r := sharedRuntimeRoot(dir); r != "" {
		return r
	}
	return runtimeRoot(dir)
}

func runtimeInstalled(dir string) (bool, string) {
	var m runtimeMarkerFile
	if err := readJSON(runtimeMarker(dir), &m); err == nil {
		if m.Packages >= len(runtimePackages) {
			if _, err := findChromiumBinary(runtimeRoot(dir)); err == nil {
				return true, m.Version
			}
		}
	}
	if sharedRuntimeRoot(dir) != "" {
		return true, "NetGlide shared runtime"
	}
	return false, ""
}

// cleanupIncompleteRuntime reclaims space after an install that was cut short.
// The marker (installed.json) is written only at the very end, so if it is
// absent the runtime tree is a leftover from a power loss, a killed process or
// a corrupted run; remove the whole runtime dir (tree, cache and any .part files).
func cleanupIncompleteRuntime(dir string) {
	if ok, _ := runtimeInstalled(dir); ok {
		return
	}
	_ = os.RemoveAll(runtimeDir(dir))
}

func currentInstallState(dir string) InstallState {
	installMu.Lock()
	defer installMu.Unlock()
	st := installState
	st.Total = len(runtimePackages)
	if st.TotalBytes == 0 {
		for _, p := range runtimePackages {
			st.TotalBytes += p.Size
		}
	}
	return st
}

func startInstallRuntime(a *app) {
	dir := a.dir
	installMu.Lock()
	if installState.Installing {
		installMu.Unlock()
		return
	}
	installState = InstallState{Installing: true, Total: len(runtimePackages), Phase: "downloading"}
	installMu.Unlock()
	go func() {
		err := installRuntime(dir)
		installMu.Lock()
		installState.Installing = false
		if err != nil {
			installState.Error = err.Error()
			if errors.Is(err, errOffline) {
				installState.Phase = "offline"
			} else {
				installState.Phase = "error"
			}
		} else {
			installState.Phase = "done"
			installState.Error = ""
		}
		installMu.Unlock()
		if err == nil {
			a.browser.mu.Lock()
			restart := a.browser.running && a.browser.engine == "reader"
			a.browser.mu.Unlock()
			if restart {
				a.browser.Kill()
				_ = a.browser.Start(false)
			}
		}
	}()
}

func installRuntime(dir string) error {
	if len(runtimePackages) == 0 {
		return errors.New("empty runtime manifest")
	}
	// Preflight: never start downloading when the device is offline.
	if err := checkInternet(runtimePackages[0].URL); err != nil {
		return err
	}
	// Remove leftovers from a previous install that was cut short (power loss,
	// kill, corruption) before starting a fresh one.
	cleanupIncompleteRuntime(dir)
	if err := os.MkdirAll(runtimeCache(dir), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(runtimeRoot(dir), 0o755); err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	totalBytes := int64(0)
	for _, p := range runtimePackages {
		totalBytes += p.Size
	}
	var doneBytes int64
	for i, p := range runtimePackages {
		installMu.Lock()
		installState.Done = i
		installState.Current = p.Filename
		installState.Phase = "downloading"
		installState.Downloaded = doneBytes
		installMu.Unlock()
		deb := filepath.Join(runtimeCache(dir), p.Filename)
		if err := ensurePackage(client, deb, p, func(n int64) {
			installMu.Lock()
			installState.Downloaded = doneBytes + n
			installMu.Unlock()
		}); err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		doneBytes += p.Size
		installMu.Lock()
		installState.Phase = "extracting"
		installState.Downloaded = doneBytes
		installMu.Unlock()
		if err := extractDeb(deb, runtimeRoot(dir)); err != nil {
			return fmt.Errorf("extract %s: %w", p.Name, err)
		}
		// Oszczędność miejsca: .deb jest potrzebny tylko do rozpakowania, więc
		// kasujemy go od razu. Szczyt zużycia to rozpakowane drzewo + jedno
		// archiwum, a nie + wszystkie ~92 MiB .deb naraz.
		_ = os.Remove(deb)
		installMu.Lock()
		installState.Done = i + 1
		installState.LastPackage = p.Name
		installMu.Unlock()
	}
	fixRuntimePermissions(dir)
	bin, err := findChromiumBinary(runtimeRoot(dir))
	if err != nil {
		return err
	}
	writeFontsConf(dir)
	m := runtimeMarkerFile{
		Version:        "chromium-headless-shell-150.0.7871.181",
		Packages:       len(runtimePackages),
		InstalledAt:    time.Now().UTC().Format(time.RFC3339),
		ChromiumBinary: bin,
	}
	if err := writeJSONFile(runtimeMarker(dir), m); err != nil {
		return err
	}
	// The .deb files were deleted as they were extracted; drop the now-empty
	// cache directory too.
	_ = os.RemoveAll(runtimeCache(dir))
	return nil
}

// checkInternet does a short HEAD request so an install attempt fails fast and
// cleanly when the unit has no connectivity, instead of stalling on the first
// package download. Any transport error (DNS, no route, timeout) reads as errOffline.
func checkInternet(probeURL string) error {
	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest(http.MethodHead, probeURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "EngineX-WebBrowser/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", errOffline, err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("%w: mirror returned HTTP %d", errOffline, resp.StatusCode)
	}
	return nil
}

func ensurePackage(client *http.Client, path string, p runtimePackage, progress func(int64)) error {
	if st, err := os.Stat(path); err == nil && st.Size() == p.Size && verifySHA256(path, p.SHA256) == nil {
		progress(p.Size)
		return nil
	}
	req, err := http.NewRequest(http.MethodGet, p.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "EngineX-WebBrowser/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	h := sha256.New()
	var n int64
	buf := make([]byte, 64*1024)
	for {
		r, rerr := resp.Body.Read(buf)
		if r > 0 {
			if _, werr := f.Write(buf[:r]); werr != nil {
				f.Close()
				os.Remove(tmp)
				return werr
			}
			_, _ = h.Write(buf[:r])
			n += int64(r)
			if n > p.Size+1 {
				f.Close()
				os.Remove(tmp)
				return errors.New("download larger than expected")
			}
			progress(n)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if n != p.Size {
		os.Remove(tmp)
		return fmt.Errorf("size %d, expected %d", n, p.Size)
	}
	if hex.EncodeToString(h.Sum(nil)) != p.SHA256 {
		os.Remove(tmp)
		return errors.New("sha256 mismatch")
	}
	return os.Rename(tmp, path)
}

func verifySHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return errors.New("sha256 mismatch")
	}
	return nil
}

func findChromiumBinary(root string) (string, error) {
	// Use only the real ELF binary: the Debian /usr/bin wrapper is a shell
	// script pointing at the host's /usr/lib/chromium, not our runtime tree.
	p := filepath.Join(root, "usr/lib/chromium/chromium-headless-shell")
	if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
		return p, nil
	}
	return "", errors.New("chromium-headless-shell not found in runtime")
}

func findLoader(root string) string {
	for _, rel := range []string{
		"usr/lib/ld-linux-armhf.so.3",
		"lib/ld-linux-armhf.so.3",
		"usr/lib/arm-linux-gnueabihf/ld-linux-armhf.so.3",
	} {
		p := filepath.Join(root, rel)
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p
		}
	}
	return ""
}

func libraryPath(root string) string {
	parts := []string{
		filepath.Join(root, "usr/lib/chromium"),
		filepath.Join(root, "usr/lib/arm-linux-gnueabihf"),
		filepath.Join(root, "usr/lib/arm-linux-gnueabihf/pulseaudio"),
		filepath.Join(root, "usr/lib/pulseaudio"),
		filepath.Join(root, "usr/lib"),
		filepath.Join(root, "lib/arm-linux-gnueabihf"),
		filepath.Join(root, "lib"),
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, p)
		}
	}
	return strings.Join(out, ":")
}

func writeFontsConf(dir string) {
	fontDir := filepath.Join(chromiumRoot(dir), "usr/share/fonts")
	if _, err := os.Stat(fontDir); err != nil {
		return
	}
	confDir := filepath.Join(runtimeDir(dir), "etc", "fonts")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		return
	}
	for _, d := range []string{filepath.Join(runtimeDir(dir), "etc"), confDir} {
		_ = os.Chmod(d, 0o755)
	}
	cacheDir := filepath.Join(dir, "cache", "fontconfig")
	_ = os.MkdirAll(cacheDir, 0o755)
	_ = os.Chmod(filepath.Join(dir, "cache"), 0o755)
	_ = os.Chmod(cacheDir, 0o755)
	conf := fmt.Sprintf(`<?xml version="1.0"?>
<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
<fontconfig>
  <dir>%s</dir>
  <cachedir>%s</cachedir>
</fontconfig>
`, fontDir, cacheDir)
	confPath := filepath.Join(confDir, "fonts.conf")
	if err := os.WriteFile(confPath, []byte(conf), 0o644); err == nil {
		_ = os.Chmod(confPath, 0o644)
	}
}

func extractDeb(debPath, root string) error {
	f, err := os.Open(debPath)
	if err != nil {
		return err
	}
	defer f.Close()
	br := bufio.NewReaderSize(f, 64*1024)
	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return err
	}
	if string(magic) != "!<arch>\n" {
		return errors.New("not an ar archive")
	}
	for {
		hdr := make([]byte, 60)
		if _, err := io.ReadFull(br, hdr); err != nil {
			if errors.Is(err, io.EOF) {
				return errors.New("data.tar not found in deb")
			}
			return err
		}
		name := strings.TrimSpace(string(hdr[0:16]))
		size, err := strconv.ParseInt(strings.TrimSpace(string(hdr[48:58])), 10, 64)
		if err != nil || size < 0 {
			return errors.New("invalid ar entry")
		}
		if strings.HasPrefix(name, "data.tar") {
			if strings.HasSuffix(name, ".xz") {
				xr, err := xz.NewReader(io.LimitReader(br, size))
				if err != nil {
					return err
				}
				return extractTar(xr, root)
			}
			return errors.New("unsupported deb compression: " + name)
		}
		if _, err := io.CopyN(io.Discard, br, size); err != nil {
			return err
		}
		if size%2 == 1 {
			_, _ = br.ReadByte()
		}
	}
}

func extractTar(r io.Reader, root string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(h.Name, "./")
		name = strings.TrimPrefix(name, "/")
		if name == "" || name == "." {
			continue
		}
		clean := filepath.Clean(name)
		if clean == ".." || strings.HasPrefix(clean, "../") || filepath.IsAbs(clean) {
			continue
		}
		dest := filepath.Join(root, clean)
		mode := os.FileMode(h.Mode) & 0o777
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			_ = os.Chmod(dest, 0o755)
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			_ = os.Chmod(filepath.Dir(dest), 0o755)
			_ = os.Remove(dest)
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode|0o600)
			if err != nil {
				return err
			}
			_, cpErr := io.Copy(out, tr)
			closeErr := out.Close()
			if cpErr != nil {
				return cpErr
			}
			if closeErr != nil {
				return closeErr
			}
			_ = os.Chmod(dest, mode)
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			_ = os.Remove(dest)
			if err := os.Symlink(h.Linkname, dest); err != nil {
				return err
			}
		case tar.TypeLink:
			target := filepath.Join(root, filepath.Clean(strings.TrimPrefix(h.Linkname, "./")))
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			_ = os.Remove(dest)
			if err := os.Link(target, dest); err != nil {
				if err := copyFileForLink(target, dest); err != nil {
					return err
				}
			}
		}
	}
}

func copyFileForLink(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	closeErr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Chmod(dst, 0o644)
}

// fixRuntimePermissions makes the extracted runtime traversable and readable by
// the unprivileged Chromium user even when the helper ran with a restrictive
// umask (e.g. 077 left directories at 0700 owned by root).
func ensureTraversable(path string) {
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			mode := st.Mode().Perm()
			if mode&0o011 != 0o011 {
				_ = os.Chmod(p, mode|0o011)
			}
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
	}
}

func fixRuntimePermissions(dir string) {
	ensureTraversable(dir)
	_ = os.Chmod(dir, 0o711)
	for _, d := range []string{runtimeDir(dir), runtimeRoot(dir)} {
		_ = os.Chmod(d, 0o755)
	}
	root := runtimeRoot(dir)
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if info.IsDir() {
			_ = os.Chmod(path, 0o755)
			return nil
		}
		if info.Mode().IsRegular() {
			m := os.FileMode(0o644)
			if info.Mode()&0o111 != 0 {
				m = 0o755
			}
			_ = os.Chmod(path, m)
		}
		return nil
	})
}
