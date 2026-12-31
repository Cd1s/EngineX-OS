package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var audioExtensions = map[string]bool{
	".mp3": true, ".flac": true, ".wav": true, ".m4a": true,
	".aac": true, ".ogg": true, ".aif": true, ".aiff": true,
}

var streamingProviderNames = map[string]string{
	"tidal":      "TIDAL",
	"spotify":    "Spotify",
	"deezer":     "Deezer",
	"soundcloud": "SoundCloud",
	"beatport":   "Beatport",
	"applemusic": "Apple Music",
	"netease":    "NetEase",
	"nas":        "NAS / Red",
	"googledrive": "Google Drive",
	"onedrive":   "OneDrive",
}

type LibraryClient struct {
	MediaRoot string
	WebUIURL  string
	HTTP      *http.Client
}

func newLibraryClient(mediaRoot, webuiURL string) *LibraryClient {
	return &LibraryClient{
		MediaRoot: mediaRoot,
		WebUIURL:  strings.TrimRight(webuiURL, "/"),
		HTTP:      &http.Client{Timeout: 25 * time.Second},
	}
}

// ListDrives enumerates mounted external USB/SD/SSD drives under MediaRoot.
func (c *LibraryClient) ListDrives() []DriveInfo {
	entries, err := os.ReadDir(c.MediaRoot)
	if err != nil {
		return []DriveInfo{}
	}
	var out []DriveInfo
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(c.MediaRoot, e.Name())
		dbPath := filepath.Join(p, "Engine Library", "Database2", "m.db")
		_, dbErr := os.Stat(dbPath)
		out = append(out, DriveInfo{
			Name:        e.Name(),
			Path:        p,
			HasEngineDB: dbErr == nil,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].HasEngineDB != out[j].HasEngineDB {
			return out[i].HasEngineDB
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// openSQLiteReadOnly opens Engine's m.db in strict read-only mode using pure-Go SQLite.
// Never writes to m.db while Engine is running.
func openSQLiteReadOnly(dbPath string) (*sql.DB, error) {
	dsn := (&url.URL{Scheme: "file", Path: dbPath}).String() + "?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(500)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// ListLocalPlaylists reads Engine playlists from m.db (read-only) for a drive.
func (c *LibraryClient) ListLocalPlaylists(ctx context.Context, driveName string) []PlaylistInfo {
	drives := c.ListDrives()
	var out []PlaylistInfo
	for _, d := range drives {
		if driveName != "" && d.Name != driveName {
			continue
		}
		out = append(out, PlaylistInfo{
			ID:     "drive:" + d.Name,
			Name:   "Todas las pistas (" + d.Name + ")",
			Source: "usb",
		})
		if !d.HasEngineDB {
			continue
		}
		dbPath := filepath.Join(d.Path, "Engine Library", "Database2", "m.db")
		db, err := openSQLiteReadOnly(dbPath)
		if err != nil {
			continue
		}
		rows, err := db.QueryContext(ctx, `
			SELECT p.id, COALESCE(p.title,''), (SELECT COUNT(*) FROM PlaylistEntity pe WHERE pe.listId = p.id)
			FROM Playlist p
			WHERE COALESCE(p.isPersisted, 1) = 1
			ORDER BY p.title COLLATE NOCASE
			LIMIT 200`)
		if err == nil {
			for rows.Next() {
				var id int64
				var title string
				var cnt int
				if err := rows.Scan(&id, &title, &cnt); err != nil || cnt == 0 {
					continue
				}
				title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
				if title == "" {
					continue
				}
				out = append(out, PlaylistInfo{
					ID:         fmt.Sprintf("pl:%s:%d", d.Name, id),
					Name:       title,
					Source:     "usb",
					TrackCount: cnt,
				})
			}
			_ = rows.Close()
		}
		_ = db.Close()
	}
	return out
}

// resolveEngineTrackPath turns m.db relative path ("../Music/foo.mp3") into an absolute path on the drive.
func resolveEngineTrackPath(drivePath, rel string) string {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return ""
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	// Engine m.db stores paths relative to "<drive>/Engine Library/Database2" (or "<drive>/Engine Library")
	c1 := filepath.Clean(filepath.Join(drivePath, "Engine Library", "Database2", rel))
	if _, err := os.Stat(c1); err == nil {
		return c1
	}
	c2 := filepath.Clean(filepath.Join(drivePath, "Engine Library", rel))
	if _, err := os.Stat(c2); err == nil {
		return c2
	}
	c3 := filepath.Clean(filepath.Join(drivePath, rel))
	return c3
}

// SearchLocalTracks lists or searches tracks on USB/SSD drives (m.db read-only, with filesystem fallback).
func (c *LibraryClient) SearchLocalTracks(ctx context.Context, driveName, playlistID, query string, limit int) []TrackItem {
	if limit <= 0 || limit > 300 {
		limit = 120
	}
	query = strings.TrimSpace(query)
	var out []TrackItem

	// If playlistID is "pl:<drive>:<id>" or "drive:<drive>", narrow drive
	var targetPlID int64
	if strings.HasPrefix(playlistID, "pl:") {
		parts := strings.SplitN(strings.TrimPrefix(playlistID, "pl:"), ":", 2)
		if len(parts) == 2 {
			driveName = parts[0]
			targetPlID, _ = strconv.ParseInt(parts[1], 10, 64)
		}
	} else if strings.HasPrefix(playlistID, "drive:") {
		driveName = strings.TrimPrefix(playlistID, "drive:")
	}

	for _, d := range c.ListDrives() {
		if driveName != "" && d.Name != driveName {
			continue
		}
		if d.HasEngineDB {
			dbPath := filepath.Join(d.Path, "Engine Library", "Database2", "m.db")
			if db, err := openSQLiteReadOnly(dbPath); err == nil {
				rem := limit - len(out)
				var rows *sql.Rows
				var qErr error
				if targetPlID > 0 {
					if query != "" {
						pat := "%" + query + "%"
						rows, qErr = db.QueryContext(ctx, `
							SELECT t.id, COALESCE(t.title, t.filename, ''), COALESCE(t.artist, ''),
							       COALESCE(t.album, ''), COALESCE(t.bpmAnalyzed, t.bpm, 0),
							       COALESCE(t.length, 0), COALESCE(t.path, '')
							FROM PlaylistEntity pe
							JOIN Track t ON t.id = pe.trackId
							WHERE pe.listId = ? AND COALESCE(t.path, '') != ''
							  AND (t.title LIKE ? OR t.artist LIKE ? OR t.album LIKE ? OR t.filename LIKE ?)
							LIMIT ?`, targetPlID, pat, pat, pat, pat, rem)
					} else {
						rows, qErr = db.QueryContext(ctx, `
							SELECT t.id, COALESCE(t.title, t.filename, ''), COALESCE(t.artist, ''),
							       COALESCE(t.album, ''), COALESCE(t.bpmAnalyzed, t.bpm, 0),
							       COALESCE(t.length, 0), COALESCE(t.path, '')
							FROM PlaylistEntity pe
							JOIN Track t ON t.id = pe.trackId
							WHERE pe.listId = ? AND COALESCE(t.path, '') != ''
							LIMIT ?`, targetPlID, rem)
					}
				} else {
					if query != "" {
						pat := "%" + query + "%"
						rows, qErr = db.QueryContext(ctx, `
							SELECT t.id, COALESCE(t.title, t.filename, ''), COALESCE(t.artist, ''),
							       COALESCE(t.album, ''), COALESCE(t.bpmAnalyzed, t.bpm, 0),
							       COALESCE(t.length, 0), COALESCE(t.path, '')
							FROM Track t
							WHERE COALESCE(t.path, '') != ''
							  AND (t.title LIKE ? OR t.artist LIKE ? OR t.album LIKE ? OR t.filename LIKE ?)
							ORDER BY t.title COLLATE NOCASE
							LIMIT ?`, pat, pat, pat, pat, rem)
					} else {
						rows, qErr = db.QueryContext(ctx, `
							SELECT t.id, COALESCE(t.title, t.filename, ''), COALESCE(t.artist, ''),
							       COALESCE(t.album, ''), COALESCE(t.bpmAnalyzed, t.bpm, 0),
							       COALESCE(t.length, 0), COALESCE(t.path, '')
							FROM Track t
							WHERE COALESCE(t.path, '') != ''
							ORDER BY t.title COLLATE NOCASE
							LIMIT ?`, rem)
					}
				}
				foundInDB := false
				if qErr == nil && rows != nil {
					for rows.Next() {
						var id int64
						var title, artist, album, relPath string
						var bpm float64
						var durSec int
						if err := rows.Scan(&id, &title, &artist, &album, &bpm, &durSec, &relPath); err != nil {
							continue
						}
						absPath := resolveEngineTrackPath(d.Path, relPath)
						if absPath == "" {
							continue
						}
						title = strings.TrimSpace(title)
						if title == "" {
							title = strings.TrimSuffix(filepath.Base(absPath), filepath.Ext(absPath))
						}
						out = append(out, TrackItem{
							ID:          fmt.Sprintf("usb:%s:%d", d.Name, id),
							Source:      "usb",
							Title:       title,
							Artist:      strings.TrimSpace(artist),
							Album:       strings.TrimSpace(album),
							BPM:         bpm,
							DurationSec: durSec,
							LocalPath:   absPath,
							Drive:       d.Name,
							Cached:      true,
						})
						foundInDB = true
						if len(out) >= limit {
							_ = rows.Close()
							_ = db.Close()
							return out
						}
					}
					_ = rows.Close()
				}
				_ = db.Close()
				if foundInDB || targetPlID > 0 {
					continue
				}
			}
		}

		// Filesystem fallback when m.db is absent
		if targetPlID > 0 {
			continue
		}
		qLow := strings.ToLower(query)
		_ = filepath.WalkDir(d.Path, func(p string, de fs.DirEntry, err error) error {
			if err != nil || len(out) >= limit {
				return nil
			}
			if de.IsDir() {
				name := de.Name()
				low := strings.ToLower(name)
				if strings.HasPrefix(name, ".") || name == "Engine Library" || name == "PIONEER" ||
					low == "enginex" || low == "enginex-stems" || low == "lost+found" ||
					low == "system volume information" || low == "$recycle.bin" {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(de.Name()))
			if !audioExtensions[ext] {
				return nil
			}
			base := strings.TrimSuffix(de.Name(), filepath.Ext(de.Name()))
			if qLow != "" && !strings.Contains(strings.ToLower(base), qLow) && !strings.Contains(strings.ToLower(p), qLow) {
				return nil
			}
			artist, title := "", base
			if parts := strings.SplitN(base, " - ", 2); len(parts) == 2 {
				artist = strings.TrimSpace(parts[0])
				title = strings.TrimSpace(parts[1])
			}
			out = append(out, TrackItem{
				ID:        "file:" + p,
				Source:    "usb",
				Title:     title,
				Artist:    artist,
				LocalPath: p,
				Drive:     d.Name,
				Cached:    true,
			})
			return nil
		})
	}
	return out
}

// --- EngineX Localhost Gateway (127.0.0.1:8080) Streaming Integration ---

func (c *LibraryClient) getJSON(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.WebUIURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("webui %s returned %d: %s", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func (c *LibraryClient) postJSON(ctx context.Context, path string, payload any, dst any) error {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.WebUIURL+path, body)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("webui POST %s returned %d: %s", path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if dst != nil {
		return json.NewDecoder(resp.Body).Decode(dst)
	}
	return nil
}

// GetUIStatus fetches /v1/enginex/ui from localhost stream-sync (no external auth needed on loopback).
func (c *LibraryClient) GetUIStatus(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.getJSON(ctx, "/v1/enginex/ui", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListStreamingSources returns all logged-in streaming providers on the Prime 4.
func (c *LibraryClient) ListStreamingSources(ctx context.Context) ([]StreamingSourceInfo, string, error) {
	ui, err := c.GetUIStatus(ctx)
	if err != nil {
		return nil, "", err
	}
	activeScope, _ := ui["scope"].(string)
	loggedSet := map[string]bool{}
	if raw, ok := ui["loggedIn"].([]any); ok {
		for _, v := range raw {
			if s, ok := v.(string); ok && s != "" {
				loggedSet[s] = true
			}
		}
	}
	if t, ok := ui["tidalLoggedIn"].(bool); ok && t {
		loggedSet["tidal"] = true
	}

	var out []StreamingSourceInfo
	order := []string{"tidal", "spotify", "deezer", "soundcloud", "beatport", "applemusic", "netease", "nas", "googledrive", "onedrive"}
	for _, id := range order {
		if !loggedSet[id] {
			continue
		}
		name := streamingProviderNames[id]
		if name == "" {
			name = strings.ToUpper(id)
		}
		out = append(out, StreamingSourceInfo{
			ID:       id,
			Name:     name,
			LoggedIn: true,
			Active:   id == activeScope,
		})
	}
	return out, activeScope, nil
}

func (c *LibraryClient) resolveStreamingScope(ctx context.Context, source string) (string, error) {
	if source == "offline" || source == "usb" {
		return source, nil
	}
	ui, err := c.GetUIStatus(ctx)
	if err != nil {
		return source, err
	}
	cur, _ := ui["scope"].(string)
	if source == "" {
		if cur != "" {
			return cur, nil
		}
		return "tidal", nil
	}
	if cur == source {
		return source, nil
	}
	if err := c.postJSON(ctx, "/v1/enginex/ui?scope="+url.QueryEscape(source), nil, nil); err != nil {
		return source, err
	}
	return source, nil
}

// ListStreamingPlaylists lists playlists for a streaming source via EngineX's localhost Tidal Gateway.
func (c *LibraryClient) ListStreamingPlaylists(ctx context.Context, source string) ([]PlaylistInfo, error) {
	if source == "offline" {
		var ov struct {
			Services []struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Playlists []struct {
					ID         string `json:"id"`
					Name       string `json:"name"`
					TrackCount int    `json:"trackCount"`
				} `json:"playlists"`
			} `json:"services"`
		}
		if err := c.getJSON(ctx, "/v1/enginex/offline", &ov); err != nil {
			return nil, err
		}
		var out []PlaylistInfo
		for _, svc := range ov.Services {
			out = append(out, PlaylistInfo{
				ID:     "offline:" + svc.ID + ":",
				Name:   "Offline · " + svc.Name,
				Source: "offline",
			})
			for _, pl := range svc.Playlists {
				out = append(out, PlaylistInfo{
					ID:         "offline:" + svc.ID + ":" + pl.ID,
					Name:       svc.Name + " · " + pl.Name,
					Source:     "offline",
					TrackCount: pl.TrackCount,
				})
			}
		}
		return out, nil
	}

	resolvedSource, err := c.resolveStreamingScope(ctx, source)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []struct {
			UUID           string `json:"uuid"`
			Title          string `json:"title"`
			NumberOfTracks int    `json:"numberOfTracks"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/v1/users/1/playlists?limit=200&offset=0", &resp); err != nil {
		return nil, err
	}
	out := make([]PlaylistInfo, 0, len(resp.Items))
	for _, it := range resp.Items {
		if it.UUID == "" {
			continue
		}
		out = append(out, PlaylistInfo{
			ID:         it.UUID,
			Name:       it.Title,
			Source:     resolvedSource,
			TrackCount: it.NumberOfTracks,
		})
	}
	return out, nil
}

type gatewayTrackRaw struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Duration int     `json:"duration"`
	BPM      float64 `json:"bpm"`
	Artist   struct {
		Name string `json:"name"`
	} `json:"artist"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Title string `json:"title"`
		Cover string `json:"cover"`
	} `json:"album"`
}

func convertGatewayTrack(raw gatewayTrackRaw, source string) TrackItem {
	artist := raw.Artist.Name
	if artist == "" && len(raw.Artists) > 0 {
		artist = raw.Artists[0].Name
	}
	return TrackItem{
		ID:          fmt.Sprintf("gw:%s:%d", source, raw.ID),
		Source:      source,
		Title:       raw.Title,
		Artist:      artist,
		Album:       raw.Album.Title,
		BPM:         raw.BPM,
		DurationSec: raw.Duration,
		GatewayID:   raw.ID,
		TrackID:     strconv.FormatInt(raw.ID, 10),
	}
}

// ListStreamingTracks fetches tracks from a streaming playlist (or offline library).
func (c *LibraryClient) ListStreamingTracks(ctx context.Context, source, playlistUUID string) ([]TrackItem, error) {
	if source == "offline" || strings.HasPrefix(playlistUUID, "offline:") {
		parts := strings.SplitN(strings.TrimPrefix(playlistUUID, "offline:"), ":", 2)
		svc, pl := "", ""
		if len(parts) >= 1 {
			svc = parts[0]
		}
		if len(parts) == 2 {
			pl = parts[1]
		}
		q := "/v1/enginex/offline/tracks?service=" + url.QueryEscape(svc)
		if pl != "" {
			q += "&playlist=" + url.QueryEscape(pl)
		}
		var resp struct {
			Tracks []struct {
				ID       string  `json:"id"`
				Service  string  `json:"service"`
				Title    string  `json:"title"`
				Artist   string  `json:"artist"`
				Album    string  `json:"album"`
				Duration int     `json:"duration"`
				BPM      float64 `json:"bpm"`
				Key      string  `json:"key"`
				Path     string  `json:"path"`
				Cached   bool    `json:"cached"`
			} `json:"tracks"`
		}
		if err := c.getJSON(ctx, q, &resp); err != nil {
			return nil, err
		}
		out := make([]TrackItem, 0, len(resp.Tracks))
		for _, t := range resp.Tracks {
			out = append(out, TrackItem{
				ID:          "offline:" + t.Service + ":" + t.ID,
				Source:      t.Service,
				Title:       t.Title,
				Artist:      t.Artist,
				Album:       t.Album,
				BPM:         t.BPM,
				Key:         t.Key,
				DurationSec: t.Duration,
				LocalPath:   t.Path,
				TrackID:     t.ID,
				Cached:      t.Cached,
			})
		}
		return out, nil
	}

	resolvedSource, err := c.resolveStreamingScope(ctx, source)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []gatewayTrackRaw `json:"items"`
	}
	if err := c.getJSON(ctx, "/v1/playlists/"+url.PathEscape(playlistUUID)+"/tracks?limit=200&offset=0", &resp); err != nil {
		return nil, err
	}
	out := make([]TrackItem, 0, len(resp.Items))
	for _, raw := range resp.Items {
		if raw.ID == 0 {
			continue
		}
		out = append(out, convertGatewayTrack(raw, resolvedSource))
	}
	return out, nil
}

// SearchStreaming searches tracks on a streaming provider via EngineX's localhost /v1/search.
func (c *LibraryClient) SearchStreaming(ctx context.Context, source, query string) ([]TrackItem, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []TrackItem{}, nil
	}
	resolvedSource, err := c.resolveStreamingScope(ctx, source)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Tracks struct {
			Items []gatewayTrackRaw `json:"items"`
		} `json:"tracks"`
	}
	if err := c.getJSON(ctx, "/v1/search?query="+url.QueryEscape(query)+"&limit=50&offset=0", &resp); err != nil {
		return nil, err
	}
	out := make([]TrackItem, 0, len(resp.Tracks.Items))
	for _, raw := range resp.Tracks.Items {
		if raw.ID == 0 {
			continue
		}
		out = append(out, convertGatewayTrack(raw, resolvedSource))
	}
	return out, nil
}

// StageStreamingTrack downloads/resolves a gateway streaming track into a local audio file
// using EngineX's native /v1/enginex/stems/source?id=... endpoint (which reuses the deck's
// logged-in provider session and local stream cache!).
func (c *LibraryClient) StageStreamingTrack(ctx context.Context, item QueueItem) (string, error) {
	if item.LocalPath != "" {
		if st, err := os.Stat(item.LocalPath); err == nil && st.Mode().IsRegular() {
			return item.LocalPath, nil
		}
	}
	if item.GatewayID <= 0 {
		return "", errors.New("streaming track missing gatewayId and localPath")
	}
	// Longer timeout for downloading a FLAC/MP3 stream on demand
	stageCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	stageHTTP := &http.Client{Timeout: 95 * time.Second}
	req, err := http.NewRequestWithContext(stageCtx, http.MethodGet,
		fmt.Sprintf("%s/v1/enginex/stems/source?id=%d", c.WebUIURL, item.GatewayID), nil)
	if err != nil {
		return "", err
	}
	resp, err := stageHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("stage stream failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var out struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Path == "" {
		return "", errors.New("empty staged path from gateway")
	}
	return out.Path, nil
}

type AutoMixSongPlan struct {
	Known    bool    `json:"known"`
	LengthMS float64 `json:"lengthMs"`
	FromMS   float64 `json:"fromMs"`
	ToMS     float64 `json:"toMs"`
	Beat     bool    `json:"beat"`
	BPM      float64 `json:"bpm"`
	InMS     float64 `json:"inMs"`
	InBeat   bool    `json:"inBeat"`
	InBPM    float64 `json:"inBpm"`
	Cue      bool    `json:"cue"`
}

func (c *LibraryClient) QueryAutoMixPlan(ctx context.Context, bars int, uri, netPath string) AutoMixSongPlan {
	if bars != 2 && bars != 4 && bars != 8 {
		bars = 4
	}
	q := fmt.Sprintf("/v1/enginex/automix/song?bars=%d&uri=%s&net=%s",
		bars, url.QueryEscape(uri), url.QueryEscape(netPath))
	var plan AutoMixSongPlan
	_ = c.getJSON(ctx, q, &plan)
	return plan
}
