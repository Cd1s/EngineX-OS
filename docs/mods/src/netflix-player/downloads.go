package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func downloadIncoming(dir string) string  { return filepath.Join(dir, "downloads", "incoming") }
func profileDownloads(dir string) string  { return filepath.Join(runtimeProfile(dir), "Downloads") }
func downloadStateFile(dir string) string { return filepath.Join(dir, "downloads", "last.txt") }

// parseMountInfo returns mount points under /media or /mnt, excluding the
// internal EngineX library view and pseudo filesystems. Only these roots may
// be used for browser downloads.
func parseMountInfo(data string) []DownloadRoot {
	var out []DownloadRoot
	seen := map[string]bool{}
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		mount := unescapeMount(fields[4])
		if !strings.HasPrefix(mount, "/media/") && !strings.HasPrefix(mount, "/mnt/") {
			continue
		}
		if mount == "/media/az01-internal" || filepath.Base(mount) == "az01-internal" {
			continue
		}
		fsType := fields[len(fields)-3]
		switch fsType {
		case "proc", "sysfs", "tmpfs", "devtmpfs", "overlay", "rootfs", "cgroup2", "devpts", "mqueue", "tracefs", "debugfs", "configfs", "fusectl", "binfmt_misc":
			continue
		}
		if seen[mount] {
			continue
		}
		seen[mount] = true
		name := filepath.Base(mount)
		if name == "" || name == "." || name == "/" {
			name = mount
		}
		out = append(out, DownloadRoot{Name: name, Path: mount})
	}
	return out
}

func unescapeMount(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if v, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var downloadRootsFunc = allowedDownloadRoots

func allowedDownloadRoots() []DownloadRoot {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return parseMountInfo(string(data))
}

func withinRoot(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// validateDownloadDir accepts only an existing directory inside one of the
// mounted user volumes; symlinks that escape the volume are rejected.
func validateDownloadDir(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || !filepath.IsAbs(raw) {
		return "", errors.New("choose a folder on a mounted USB/SD drive")
	}
	clean := filepath.Clean(raw)
	var root string
	for _, r := range downloadRootsFunc() {
		if withinRoot(clean, r.Path) {
			root = r.Path
			break
		}
	}
	if root == "" {
		return "", errors.New("download folder must be on a mounted USB/SD drive (/media or /mnt)")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", errors.New("selected drive is not available")
	}
	realPath, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", errors.New("selected folder is not available")
	}
	if !withinRoot(realPath, realRoot) {
		return "", errors.New("selected folder escapes the drive")
	}
	st, err := os.Stat(realPath)
	if err != nil || !st.IsDir() {
		return "", errors.New("selected path is not a directory")
	}
	return realPath, nil
}

func listDirsAt(path string) (PathList, error) {
	if path == "" {
		return PathList{AtRoot: true, Roots: downloadRootsFunc(), Dirs: []PathEntry{}}, nil
	}
	clean := filepath.Clean(path)
	var root string
	for _, r := range downloadRootsFunc() {
		if withinRoot(clean, r.Path) {
			root = r.Path
			break
		}
	}
	if root == "" {
		return PathList{}, errors.New("path is outside mounted USB/SD drives")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return PathList{}, errors.New("drive is not available")
	}
	realPath, err := filepath.EvalSymlinks(clean)
	if err != nil || !withinRoot(realPath, realRoot) {
		return PathList{}, errors.New("path is not available")
	}
	entries, err := os.ReadDir(realPath)
	if err != nil {
		return PathList{}, errors.New("cannot read folder")
	}
	out := PathList{Path: realPath, AtRoot: clean == root, Dirs: []PathEntry{}}
	if realPath != realRoot {
		out.Parent = filepath.Dir(realPath)
	}
	out.DirName = filepath.Base(realPath)
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(realPath, e.Name())
		if st, err := os.Lstat(p); err != nil || st.Mode()&os.ModeSymlink != 0 {
			continue
		}
		out.Dirs = append(out.Dirs, PathEntry{Name: e.Name(), Path: p})
	}
	return out, nil
}

func (a *app) handlePaths(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	list, err := listDirsAt(strings.TrimSpace(r.URL.Query().Get("path")))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func pendingDownloads(dir string) []DownloadItem {
	var out []DownloadItem
	seen := map[string]bool{}
	for _, d := range []string{downloadIncoming(dir), profileDownloads(dir)} {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".crdownload") || strings.HasSuffix(name, ".part") || seen[d+"/"+name] {
				continue
			}
			if info, err := e.Info(); err == nil {
				seen[d+"/"+name] = true
				out = append(out, DownloadItem{Name: name, Size: info.Size()})
			}
		}
	}
	if out == nil {
		out = []DownloadItem{}
	}
	return out
}

func uniqueDest(dir, name string) string {
	base := filepath.Base(name)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	cand := filepath.Join(dir, base)
	for i := 1; ; i++ {
		if _, err := os.Lstat(cand); os.IsNotExist(err) {
			return cand
		}
		cand = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
	}
}

func moveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, in)
	closeErr := out.Close()
	if cpErr != nil {
		_ = os.Remove(dst)
		return cpErr
	}
	if closeErr != nil {
		_ = os.Remove(dst)
		return closeErr
	}
	return os.Remove(src)
}

func movePendingDownloads(a *app) {
	a.mu.Lock()
	dest := a.settings.DownloadDir
	a.mu.Unlock()
	if dest == "" {
		return
	}
	dir, err := validateDownloadDir(dest)
	if err != nil {
		return
	}
	for _, srcDir := range []string{downloadIncoming(a.dir), profileDownloads(a.dir)} {
		entries, err := os.ReadDir(srcDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".crdownload") || strings.HasSuffix(name, ".part") {
				continue
			}
			src := filepath.Join(srcDir, name)
			info, err := e.Info()
			if err != nil || time.Since(info.ModTime()) < 1500*time.Millisecond {
				continue
			}
			dst := uniqueDest(dir, name)
			if err := moveFile(src, dst); err != nil {
				continue
			}
			_ = os.WriteFile(downloadStateFile(a.dir), []byte(dst+"\n"), 0o600)
		}
	}
}

func lastDownload(dir string) string {
	b, err := os.ReadFile(downloadStateFile(dir))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (a *app) downloadLoop() {
	for {
		movePendingDownloads(a)
		time.Sleep(2 * time.Second)
	}
}
