package webui

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/history"
)

func (s *Server) openPlaybackHistory() {
	if s.cfg.StateDir == "" {
		return
	}
	s.historyDir = filepath.Join(s.cfg.StateDir, "history")
}

func (s *Server) ensurePlaybackHistoryLocked() error {
	if s.historyStore != nil {
		return nil
	}
	if s.historyDir == "" {
		return errors.New("playback history is unavailable")
	}
	if err := os.MkdirAll(s.historyDir, 0o700); err != nil {
		log.Printf("webui: playback history disabled: %v", err)
		return err
	}
	_ = os.Chmod(s.historyDir, 0o700)
	session := fmt.Sprintf("boot-%d", time.Now().UnixNano())
	st, err := history.Open(s.historyDir, session, history.Config{ByteBudget: 1 << 20, MinPlay: time.Second, MaxGap: 5 * time.Second})
	if err != nil {
		log.Printf("webui: playback history disabled: %v", err)
		return err
	}
	s.historyStore, s.historySession = st, session
	return nil
}

func (s *Server) recordHistory(decks []deckState, at time.Time) {
	if s == nil {
		return
	}
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	if err := s.ensurePlaybackHistoryLocked(); err != nil {
		return
	}
	present := [5]bool{}
	for _, d := range decks {
		if d.Deck < 1 || d.Deck > 4 {
			continue
		}
		present[d.Deck] = true
		identity := d.Net
		if identity == "" {
			identity = d.Key
		}
		if identity == "" {
			identity = d.Path
		}
		if identity == "" {
			identity = d.Artist + "\x00" + d.Title
		}
		if identity == "" || strings.TrimSpace(d.Title) == "" {
			s.historyPlaying[d.Deck] = d.Playing
			s.historySongLoading[d.Deck] = d.SongLoading
			continue
		}
		if identity != s.historyIdentity[d.Deck] || s.historyGeneration[d.Deck] == 0 || d.SongLoading && !s.historySongLoading[d.Deck] {
			s.historyGeneration[d.Deck]++
			s.historyIdentity[d.Deck] = identity
		}
		media := d.Name
		if !validHistoryMedia(media) {
			media = ""
		}
		_, err := s.historyStore.Observe(history.Event{Deck: d.Deck, Generation: s.historyGeneration[d.Deck], At: at, Playing: d.Playing, Artist: d.Artist, Title: d.Title, Media: media})
		if err != nil && !errors.Is(err, history.ErrClosed) {
			log.Printf("webui: playback history observation failed: %v", err)
		}
		s.historyPlaying[d.Deck] = d.Playing
		s.historySongLoading[d.Deck] = d.SongLoading
	}
	for deck := 1; deck <= 4; deck++ {
		if !present[deck] {
			s.historyIdentity[deck] = ""
			s.historyPlaying[deck] = false
			s.historySongLoading[deck] = false
		}
	}
}

func validHistoryMedia(name string) bool {
	if name == "" {
		return false
	}
	return historyMediaName(name)
}

func historyMediaName(name string) bool {
	name = filepath.Base(name)
	if name != strings.TrimSpace(name) || strings.ContainsAny(name, `/\\`) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mp3", ".flac", ".wav", ".aiff", ".aif", ".m4a", ".aac", ".ogg", ".alac":
		return true
	}
	return false
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	if r.Method == http.MethodDelete || strings.HasSuffix(r.URL.Path, "/clear") {
		if s.historyStore == nil {
			respond(w, map[string]any{"cleared": true})
			return
		}
		if err := s.historyStore.Clear(); err != nil {
			fail(w, http.StatusInternalServerError, errors.New("could not clear playback history"))
			return
		}
		respond(w, map[string]any{"cleared": true})
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, DELETE")
		fail(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	if s.historyStore == nil && s.historyDir != "" {
		_ = s.ensurePlaybackHistoryLocked()
	}
	if s.historyStore == nil {
		respond(w, map[string]any{"session": "", "plays": []history.Play{}})
		return
	}
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		plays, err := s.historyStore.SnapshotAll()
		if err != nil {
			fail(w, http.StatusInternalServerError, errors.New("could not read playback history"))
			return
		}
		respond(w, map[string]any{"session": s.historySession, "plays": plays})
		return
	}
	var f history.Format
	contentType := "text/plain; charset=utf-8"
	ext := format
	switch format {
	case "csv":
		f, contentType, ext = history.CSV, "text/csv; charset=utf-8", "csv"
	case "txt":
		f = history.TXT
	case "m3u", "m3u8":
		f, ext = history.M3U8, "m3u8"
	default:
		fail(w, http.StatusBadRequest, errors.New("format must be csv, txt, or m3u"))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="enginex-history.%s"`, ext))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if err := s.historyStore.ExportAll(w, f, nil); err != nil {
		return
	}
}
