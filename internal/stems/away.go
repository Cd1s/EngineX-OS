package stems

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The service and the deck's Stems helper tell each other two things in files (#576).
var (
	// ListMark is there while the deck makes songs of a list from the Stems Manager: their Stems wait for the renderer the DJ chose. In it
	// stands the number of the service's process.
	ListMark = "/run/enginex/stems-list"
	// AwayNote is there while a song waits for its renderer.
	AwayNote = "/run/enginex/stems-away.json"
	// FallbackNote records a remote/high-quality request that fell back to on-deck HPSS.
	FallbackNote = "/run/enginex/stems-fallback.json"
)

// Away says what a song waits for.
type Away struct {
	Since int64  `json:"since"`
	Who   string `json:"who,omitempty"` // the computer's name; empty: it has not been seen yet
	PID   int    `json:"pid"`           // of the helper that waits
}

// Fallback records that a song requested a remote/high-quality renderer that could not be reached and fell back to on-deck HPSS.
type FallbackRecord struct {
	At     int64  `json:"at"`
	Target string `json:"target,omitempty"`
}

// NoteFallback atomically publishes a fresh fallback notice for the UI.
func NoteFallback(path, target string) error {
	b, err := json.Marshal(FallbackRecord{At: time.Now().UnixMilli(), Target: target})
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".stems-fallback-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// FallbackSince returns a fresh fallback timestamp, or zero for no fresh notice.
func FallbackSince(sinceMs int64) int64 {
	b, err := os.ReadFile(FallbackNote)
	if err != nil {
		return 0
	}
	var f FallbackRecord
	if json.Unmarshal(b, &f) != nil || f.At <= 0 || f.At < sinceMs {
		return 0
	}
	return f.At
}

// WaitsFor returns what a song waits for now, or nil. A note whose helper is gone (Engine gave the song up) says nothing.
func WaitsFor() *Away {
	b, err := os.ReadFile(AwayNote)
	if err != nil {
		return nil
	}
	var a Away
	if json.Unmarshal(b, &a) != nil || !runs(a.PID) {
		return nil
	}
	return &a
}

// ListMade reports whether mark (ListMark) says that a list is being made. A service that ended has no list any more, whatever it left there.
func ListMade(mark string) bool {
	b, err := os.ReadFile(mark)
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return err == nil && runs(pid)
}

func runs(pid int) bool {
	if pid <= 0 {
		return false
	}
	_, err := os.Stat("/proc/" + strconv.Itoa(pid))
	return err == nil
}
