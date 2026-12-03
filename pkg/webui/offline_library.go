package webui

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

const (
	offlineLibraryFile       = "offline-library.json"
	offlineLibraryVersion    = 1
	offlineMaxTagReadBytes   = 256 << 10
	offlineMaxDownloadTracks = 500
	offlineDownloadWorkers   = 2
)

type offlineServiceDef struct {
	ID   string
	Name string
}

var offlineServiceDefs = []offlineServiceDef{
	{ID: "spotify", Name: "Spotify"},
	{ID: "deezer", Name: "Deezer"},
	{ID: "netease", Name: "NetEase Cloud Music"},
	{ID: "applemusic", Name: "Apple Music (EngineX)"},
	{ID: "soundcloud", Name: "SoundCloud"},
	{ID: "beatport", Name: "Beatport"},
	{ID: "tidal", Name: "TIDAL"},
}

var offlineAudioExts = map[string]string{
	".flac": "FLAC",
	".mp3":  "MP3",
	".m4a":  "M4A",
	".mp4":  "M4A",
	".aac":  "M4A",
	".ogg":  "OGG",
	".wav":  "WAV",
	".aif":  "AIFF",
	".aiff": "AIFF",
}

type offlineTrackRec struct {
	ID        string  `json:"id"`
	Service   string  `json:"service"`
	Title     string  `json:"title"`
	Artist    string  `json:"artist"`
	Album     string  `json:"album,omitempty"`
	Duration  int     `json:"duration"`
	BPM       float64 `json:"bpm,omitempty"`
	Key       string  `json:"key,omitempty"`
	Format    string  `json:"format"`
	SizeBytes int64   `json:"sizeBytes"`
	Path      string  `json:"path"`
	CachedAt  int64   `json:"cachedAt,omitempty"`
	ArtURL    string  `json:"artUrl,omitempty"`
}

type offlinePlaylistRec struct {
	ID        string   `json:"id"`
	Service   string   `json:"service"`
	Name      string   `json:"name"`
	TrackIDs  []string `json:"trackIds"`
	UpdatedAt int64    `json:"updatedAt,omitempty"`
}

type offlineStore struct {
	Version   int                           `json:"version"`
	Tracks    map[string]offlineTrackRec    `json:"tracks"`
	Playlists map[string]offlinePlaylistRec `json:"playlists"`
}

type offlinePlaylistView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TrackCount  int    `json:"trackCount"`
	CachedCount int    `json:"cachedCount"`
	Downloading bool   `json:"downloading"`
}

type offlineServiceView struct {
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	Enabled       bool                  `json:"enabled"`
	LoggedIn      bool                  `json:"loggedIn"`
	TrackCount    int                   `json:"trackCount"`
	PlaylistCount int                   `json:"playlistCount"`
	TotalBytes    int64                 `json:"totalBytes"`
	Playlists     []offlinePlaylistView `json:"playlists"`
}

type offlineOverviewResp struct {
	Services    []offlineServiceView `json:"services"`
	TotalTracks int                  `json:"totalTracks"`
	TotalBytes  int64                `json:"totalBytes"`
	StreamDir   string               `json:"streamDir"`
}

type offlineTrackView struct {
	ID        string  `json:"id"`
	Service   string  `json:"service"`
	Title     string  `json:"title"`
	Artist    string  `json:"artist"`
	Album     string  `json:"album"`
	Duration  int     `json:"duration"`
	BPM       float64 `json:"bpm"`
	Key       string  `json:"key"`
	Format    string  `json:"format"`
	SizeBytes int64   `json:"sizeBytes"`
	Path      string  `json:"path"`
	Cached    bool    `json:"cached"`
	ArtURL    string  `json:"artUrl"`
}

type offlineTracksResp struct {
	Service   string             `json:"service"`
	Playlist  string             `json:"playlist,omitempty"`
	StreamDir string             `json:"streamDir"`
	Tracks    []offlineTrackView `json:"tracks"`
}

type offlineRemoveReq struct {
	Service string `json:"service"`
	ID      string `json:"id"`
	Path    string `json:"path"`
	All     bool   `json:"all"`
}

type offlineRemoveResp struct {
	OK         bool  `json:"ok"`
	Removed    int   `json:"removed"`
	FreedBytes int64 `json:"freedBytes"`
}

type offlineDownloadTrackReq struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Artist     string  `json:"artist"`
	Album      string  `json:"album,omitempty"`
	DurationMS int64   `json:"durationMs,omitempty"`
	Duration   int     `json:"duration,omitempty"`
	BPM        float64 `json:"bpm,omitempty"`
	Key        string  `json:"key,omitempty"`
	ISRC       string  `json:"isrc,omitempty"`
	CoverURL   string  `json:"coverUrl,omitempty"`
}

type offlineDownloadReq struct {
	Service      string                    `json:"service"`
	PlaylistID   string                    `json:"playlistId"`
	PlaylistName string                    `json:"playlistName"`
	Tracks       []offlineDownloadTrackReq `json:"tracks,omitempty"`
}

type offlineDownloadResp struct {
	OK         bool   `json:"ok"`
	PlaylistID string `json:"playlistId"`
	Queued     int    `json:"queued"`
	Active     bool   `json:"active"`
}

type offlineLibrary struct {
	mu     sync.Mutex
	active map[string]bool // "<service>:<playlistId>" currently downloading
	sem    chan struct{}
	wg     sync.WaitGroup
}

func newOfflineLibrary() *offlineLibrary {
	return &offlineLibrary{
		active: map[string]bool{},
		sem:    make(chan struct{}, offlineDownloadWorkers),
	}
}

func (o *offlineLibrary) wait() {
	if o != nil {
		o.wg.Wait()
	}
}

func isOfflineService(id string) bool {
	for _, d := range offlineServiceDefs {
		if d.ID == id {
			return true
		}
	}
	return false
}

func offlineTrackKey(service, id string) string {
	return service + ":" + id
}

func offlinePlaylistKey(service, id string) string {
	return service + ":" + id
}

func isSafeOfflineID(id string) bool {
	if id == "" || len(id) > 256 {
		return false
	}
	if id == "." || id == ".." {
		return false
	}
	return !strings.ContainsAny(id, "/\\\x00")
}

func isLoopbackRequest(r *http.Request) bool {
	if r == nil || relayedFromOutside(r) {
		return false
	}
	host := r.RemoteAddr
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) offlineStateDir() string {
	if s.cfg.StateDir != "" {
		return s.cfg.StateDir
	}
	return DefaultStateDir("")
}

func (s *Server) offlineIndexPath() string {
	return filepath.Join(s.offlineStateDir(), offlineLibraryFile)
}

func (s *Server) offlineStreamDir() string {
	if s.cfg.StreamDir != "" {
		return filepath.Clean(s.cfg.StreamDir)
	}
	if s.jobs != nil && s.jobs.p.Deemix != nil && s.jobs.p.Deemix.DownloadDir != "" {
		return filepath.Clean(s.jobs.p.Deemix.DownloadDir)
	}
	if s.cfg.StateDir != "" && !isDeckStateDir(s.cfg.StateDir) && !strings.HasPrefix(filepath.Clean(s.cfg.StateDir), "/data/") {
		return filepath.Join(s.cfg.StateDir, "Stream")
	}
	return "/data/enginex/Stream"
}

// resolveOfflineFilePath verifies that candidate resolves to a regular file
// strictly inside streamDir (rejecting path traversal, symlink escapes,
// hidden metadata files, and directories).
func resolveOfflineFilePath(streamDir, candidate string) (string, os.FileInfo, error) {
	if strings.TrimSpace(streamDir) == "" || strings.TrimSpace(candidate) == "" {
		return "", nil, errors.New("offline: invalid path")
	}
	if strings.ContainsRune(candidate, '\x00') {
		return "", nil, errors.New("offline: invalid path")
	}
	rootReal, err := filepath.EvalSymlinks(streamDir)
	if err != nil {
		return "", nil, err
	}
	rootReal, err = filepath.Abs(rootReal)
	if err != nil {
		return "", nil, err
	}
	p := candidate
	if !filepath.IsAbs(p) {
		p = filepath.Join(rootReal, p)
	}
	clean := filepath.Clean(p)
	relClean, err := filepath.Rel(rootReal, clean)
	if err != nil || relClean == "." || relClean == ".." || strings.HasPrefix(relClean, ".."+string(filepath.Separator)) {
		return "", nil, errors.New("offline: path outside stream directory")
	}
	base := filepath.Base(clean)
	if strings.HasPrefix(base, ".") {
		return "", nil, errors.New("offline: hidden files cannot be accessed")
	}
	realPath, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", nil, err
	}
	realPath, err = filepath.Abs(realPath)
	if err != nil {
		return "", nil, err
	}
	relReal, err := filepath.Rel(rootReal, realPath)
	if err != nil || relReal == "." || relReal == ".." || strings.HasPrefix(relReal, ".."+string(filepath.Separator)) {
		return "", nil, errors.New("offline: resolved path escapes stream directory")
	}
	if strings.HasPrefix(filepath.Base(realPath), ".") {
		return "", nil, errors.New("offline: hidden files cannot be accessed")
	}
	st, err := os.Stat(realPath)
	if err != nil {
		return "", nil, err
	}
	if !st.Mode().IsRegular() {
		return "", nil, errors.New("offline: path is not a regular file")
	}
	return realPath, st, nil
}

func (s *Server) loadOfflineStoreLocked() offlineStore {
	st := offlineStore{
		Version:   offlineLibraryVersion,
		Tracks:    map[string]offlineTrackRec{},
		Playlists: map[string]offlinePlaylistRec{},
	}
	b, err := os.ReadFile(s.offlineIndexPath())
	if err != nil {
		return st
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return offlineStore{
			Version:   offlineLibraryVersion,
			Tracks:    map[string]offlineTrackRec{},
			Playlists: map[string]offlinePlaylistRec{},
		}
	}
	if st.Version == 0 {
		st.Version = offlineLibraryVersion
	}
	if st.Tracks == nil {
		st.Tracks = map[string]offlineTrackRec{}
	}
	if st.Playlists == nil {
		st.Playlists = map[string]offlinePlaylistRec{}
	}
	return st
}

func (s *Server) saveOfflineStoreLocked(st offlineStore) error {
	if st.Version == 0 {
		st.Version = offlineLibraryVersion
	}
	if st.Tracks == nil {
		st.Tracks = map[string]offlineTrackRec{}
	}
	if st.Playlists == nil {
		st.Playlists = map[string]offlinePlaylistRec{}
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return writeAtomic(s.offlineStateDir(), offlineLibraryFile, b)
}

func formatLabelForPath(path string) string {
	if f, ok := offlineAudioExts[strings.ToLower(filepath.Ext(path))]; ok {
		return f
	}
	return strings.ToUpper(strings.TrimPrefix(filepath.Ext(path), "."))
}

func buildOfflineArtURL(title, artist string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return ""
	}
	q := url.Values{}
	q.Set("song", title)
	if artist = strings.TrimSpace(artist); artist != "" {
		q.Set("artist", artist)
	}
	return "/v1/enginex/art?" + q.Encode()
}

// recordOfflineTrack best-effort records a freshly downloaded/cached streaming track
// into offline-library.json so Offline Library immediately shows rich metadata.
func (s *Server) recordOfflineTrack(t providers.Track, audioPath string) {
	if s == nil || s.offline == nil || !isOfflineService(t.Provider) || !isSafeOfflineID(t.ID) {
		return
	}
	streamDir := s.offlineStreamDir()
	realPath, st, err := resolveOfflineFilePath(streamDir, audioPath)
	if err != nil {
		return
	}
	key := offlineTrackKey(t.Provider, t.ID)
	dur := int(t.DurationMS / 1000)
	if dur <= 0 {
		tags := readBasicAudioTags(realPath)
		if tags.Duration > 0 {
			dur = tags.Duration
		}
	}
	s.offline.mu.Lock()
	defer s.offline.mu.Unlock()
	store := s.loadOfflineStoreLocked()
	rec := store.Tracks[key]
	if rec.Path == realPath && rec.SizeBytes == st.Size() && rec.Title != "" && (strings.TrimSpace(t.Title) == "" || rec.Title == strings.TrimSpace(t.Title)) {
		return
	}
	rec.ID = t.ID
	rec.Service = t.Provider
	if strings.TrimSpace(t.Title) != "" {
		rec.Title = strings.TrimSpace(t.Title)
	}
	if strings.TrimSpace(t.Artist) != "" {
		rec.Artist = strings.TrimSpace(t.Artist)
	} else if len(t.Artists) > 0 && rec.Artist == "" {
		rec.Artist = strings.Join(t.Artists, ", ")
	}
	if strings.TrimSpace(t.Album) != "" {
		rec.Album = strings.TrimSpace(t.Album)
	}
	if dur > 0 {
		rec.Duration = dur
	}
	if t.BPM > 0 {
		rec.BPM = t.BPM
	}
	if strings.TrimSpace(t.Key) != "" {
		rec.Key = strings.TrimSpace(t.Key)
	}
	rec.Format = formatLabelForPath(realPath)
	rec.SizeBytes = st.Size()
	rec.Path = realPath
	rec.CachedAt = time.Now().Unix()
	if rec.Title != "" {
		rec.ArtURL = buildOfflineArtURL(rec.Title, rec.Artist)
	}
	store.Tracks[key] = rec
	_ = s.saveOfflineStoreLocked(store)
}

func inferServiceFromFilename(base string) (service, id string, ok bool) {
	ext := strings.ToLower(filepath.Ext(base))
	if _, valid := offlineAudioExts[ext]; !valid {
		return "", "", false
	}
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" || strings.HasPrefix(stem, ".") {
		return "", "", false
	}
	for _, svc := range []string{"spotify", "netease", "soundcloud", "beatport", "applemusic", "tidal", "deezer"} {
		prefix := svc + "-"
		if strings.HasPrefix(stem, prefix) {
			rest := strings.TrimPrefix(stem, prefix)
			if isSafeOfflineID(rest) {
				return svc, rest, true
			}
			return "", "", false
		}
	}
	if _, err := strconv.ParseUint(stem, 10, 64); err == nil {
		return "deezer", stem, true
	}
	return "", "", false
}

type basicAudioTags struct {
	Title    string
	Artist   string
	Album    string
	Duration int
}

// readBasicAudioTags performs a bounded, allocation-light tag read on FLAC and
// ID3v2-tagged files for pre-existing Stream/ files not yet in offline-library.json.
func readBasicAudioTags(path string) basicAudioTags {
	f, err := os.Open(path)
	if err != nil {
		return basicAudioTags{}
	}
	defer f.Close()
	r := bufio.NewReader(io.LimitReader(f, offlineMaxTagReadBytes))
	head, err := r.Peek(4)
	if err != nil {
		return basicAudioTags{}
	}
	if string(head) == "fLaC" {
		return readFLACTags(r)
	}
	if len(head) >= 3 && string(head[:3]) == "ID3" {
		return readID3v2Tags(r)
	}
	return basicAudioTags{}
}

func readFLACTags(r io.Reader) basicAudioTags {
	var magic [4]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil || string(magic[:]) != "fLaC" {
		return basicAudioTags{}
	}
	var out basicAudioTags
	for i := 0; i < 64; i++ {
		var h [4]byte
		if _, err := io.ReadFull(r, h[:]); err != nil {
			break
		}
		last := h[0]&0x80 != 0
		kind := h[0] & 0x7f
		n := int(h[1])<<16 | int(h[2])<<8 | int(h[3])
		if n < 0 || n > offlineMaxTagReadBytes {
			break
		}
		switch kind {
		case 0: // STREAMINFO
			if n >= 34 {
				buf := make([]byte, n)
				if _, err := io.ReadFull(r, buf); err != nil {
					return out
				}
				v := binary.BigEndian.Uint64(buf[10:18])
				sr := int(v >> 44)
				totalSamples := v & ((1 << 36) - 1)
				if sr > 0 && totalSamples > 0 {
					out.Duration = int(totalSamples / uint64(sr))
				}
			} else if _, err := io.CopyN(io.Discard, r, int64(n)); err != nil {
				return out
			}
		case 4: // VORBIS_COMMENT
			buf := make([]byte, n)
			if _, err := io.ReadFull(r, buf); err != nil {
				return out
			}
			parseVorbisComments(buf, &out)
		default:
			if _, err := io.CopyN(io.Discard, r, int64(n)); err != nil {
				return out
			}
		}
		if last {
			break
		}
	}
	return out
}

func parseVorbisComments(b []byte, out *basicAudioTags) {
	next := func() ([]byte, bool) {
		if len(b) < 4 {
			return nil, false
		}
		n := int(binary.LittleEndian.Uint32(b))
		if n < 0 || n > len(b)-4 {
			return nil, false
		}
		v := b[4 : 4+n]
		b = b[4+n:]
		return v, true
	}
	if _, ok := next(); !ok || len(b) < 4 {
		return
	}
	count := binary.LittleEndian.Uint32(b)
	b = b[4:]
	for i := uint32(0); i < count && i < 256; i++ {
		v, ok := next()
		if !ok {
			return
		}
		k, val, found := bytes.Cut(v, []byte("="))
		if !found {
			continue
		}
		valStr := strings.TrimSpace(string(val))
		if valStr == "" {
			continue
		}
		switch strings.ToUpper(string(k)) {
		case "TITLE":
			if out.Title == "" {
				out.Title = valStr
			}
		case "ARTIST":
			if out.Artist == "" {
				out.Artist = valStr
			}
		case "ALBUM":
			if out.Album == "" {
				out.Album = valStr
			}
		}
	}
}

func readID3v2Tags(r io.Reader) basicAudioTags {
	var hdr [10]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil || string(hdr[:3]) != "ID3" {
		return basicAudioTags{}
	}
	ver := hdr[3]
	if ver < 2 || ver > 4 {
		return basicAudioTags{}
	}
	tagSize := int(hdr[6]&0x7f)<<21 | int(hdr[7]&0x7f)<<14 | int(hdr[8]&0x7f)<<7 | int(hdr[9]&0x7f)
	if tagSize <= 0 {
		return basicAudioTags{}
	}
	if tagSize > offlineMaxTagReadBytes-10 {
		tagSize = offlineMaxTagReadBytes - 10
	}
	buf := make([]byte, tagSize)
	nRead, _ := io.ReadFull(r, buf)
	buf = buf[:nRead]

	var out basicAudioTags
	pos := 0
	for pos < len(buf) {
		var id string
		var fsize int
		if ver == 2 {
			if pos+6 > len(buf) {
				break
			}
			id = string(buf[pos : pos+3])
			fsize = int(buf[pos+3])<<16 | int(buf[pos+4])<<8 | int(buf[pos+5])
			pos += 6
		} else {
			if pos+10 > len(buf) {
				break
			}
			id = string(buf[pos : pos+4])
			if ver == 4 {
				fsize = int(buf[pos+4]&0x7f)<<21 | int(buf[pos+5]&0x7f)<<14 | int(buf[pos+6]&0x7f)<<7 | int(buf[pos+7]&0x7f)
			} else {
				fsize = int(binary.BigEndian.Uint32(buf[pos+4 : pos+8]))
			}
			pos += 10
		}
		if id[0] == 0 || fsize <= 0 || pos+fsize > len(buf) {
			break
		}
		payload := buf[pos : pos+fsize]
		pos += fsize
		switch id {
		case "TIT2", "TT2":
			if out.Title == "" {
				out.Title = decodeID3Text(payload)
			}
		case "TPE1", "TP1":
			if out.Artist == "" {
				out.Artist = decodeID3Text(payload)
			}
		case "TALB", "TAL":
			if out.Album == "" {
				out.Album = decodeID3Text(payload)
			}
		}
	}
	return out
}

func decodeID3Text(payload []byte) string {
	if len(payload) < 2 {
		return ""
	}
	enc := payload[0]
	raw := payload[1:]
	switch enc {
	case 0: // ISO-8859-1
		raw = bytes.TrimRight(raw, "\x00")
		runes := make([]rune, len(raw))
		for i, b := range raw {
			runes[i] = rune(b)
		}
		return strings.TrimSpace(string(runes))
	case 3: // UTF-8
		return strings.TrimSpace(string(bytes.TrimRight(raw, "\x00")))
	case 1, 2: // UTF-16 with BOM or UTF-16BE
		bigEndian := enc == 2
		if enc == 1 && len(raw) >= 2 {
			if raw[0] == 0xfe && raw[1] == 0xff {
				bigEndian = true
				raw = raw[2:]
			} else if raw[0] == 0xff && raw[1] == 0xfe {
				bigEndian = false
				raw = raw[2:]
			}
		}
		if len(raw) < 2 {
			return ""
		}
		u16 := make([]uint16, 0, len(raw)/2)
		for i := 0; i+1 < len(raw); i += 2 {
			var v uint16
			if bigEndian {
				v = uint16(raw[i])<<8 | uint16(raw[i+1])
			} else {
				v = uint16(raw[i+1])<<8 | uint16(raw[i])
			}
			if v == 0 {
				break
			}
			u16 = append(u16, v)
		}
		return strings.TrimSpace(string(utf16.Decode(u16)))
	default:
		return strings.TrimSpace(string(bytes.TrimRight(raw, "\x00")))
	}
}

// offlineServiceLoggedIn reports local login status with ZERO network I/O so
// Offline Library works instantaneously when Wi-Fi is disconnected.
func (s *Server) offlineServiceLoggedIn(svc string) bool {
	if svc == "tidal" {
		return s.tidal != nil && s.tidal.hasRealAuth()
	}
	s.mu.Lock()
	deleted := s.ownerDeleted[svc]
	for _, sess := range s.sessions {
		if !sess.Guest && sess.Provider == svc && sess.Ready {
			s.mu.Unlock()
			return true
		}
	}
	s.mu.Unlock()
	if deleted {
		return false
	}
	switch svc {
	case "deezer":
		if s.deezerARLReady() {
			return true
		}
		owner := s.savedDeezerOwner()
		return owner.ARL != "" || owner.UserID != ""
	case "spotify":
		for _, p := range []string{
			s.cfg.SpotifyTokenPath,
			filepath.Join(s.cfg.StateDir, "spotify-token.json"),
			filepath.Join(s.cfg.StateDir, "spotify-librespot.json"),
		} {
			if p != "" {
				if st, err := os.Stat(p); err == nil && st.Size() > 2 {
					return true
				}
			}
		}
		return false
	case "netease":
		if s.cfg.StateDir == "" {
			return false
		}
		b, err := os.ReadFile(filepath.Join(s.cfg.StateDir, "netease-owner.json"))
		if err != nil {
			return false
		}
		var v struct {
			Cookie string
			UserID int64
		}
		return json.Unmarshal(b, &v) == nil && (v.Cookie != "" || v.UserID != 0)
	case "soundcloud":
		if s.hasSoundCloudOAuthUser() {
			return true
		}
		if s.cfg.StateDir == "" {
			return false
		}
		b, err := os.ReadFile(s.soundCloudOwnerPath())
		if err != nil {
			return false
		}
		var v soundCloudOwner
		return json.Unmarshal(b, &v) == nil && (v.UserID != 0 || v.Username != "" || v.Token != "")
	case "beatport":
		return s.beatport != nil && s.beatport.Ready()
	case "applemusic":
		return s.appleMusic != nil && s.appleMusic.Ready()
	}
	return false
}

type offlineSnapshot struct {
	StreamDir   string
	ByService   map[string][]offlineTrackView
	Playlists   map[string][]offlinePlaylistView
	TotalTracks int
	TotalBytes  int64
}

func (s *Server) gatewayTrackMetadataSnapshot() map[string]providers.Track {
	out := map[string]providers.Track{}
	if s.tidal == nil {
		return out
	}
	s.tidal.mu.Lock()
	defer s.tidal.mu.Unlock()
	for _, ref := range s.tidal.tracks {
		if isOfflineService(ref.track.Provider) && ref.track.ID != "" {
			out[offlineTrackKey(ref.track.Provider, ref.track.ID)] = ref.track
		}
	}
	return out
}

func (s *Server) scanOfflineLibrary() offlineSnapshot {
	streamDir := s.offlineStreamDir()
	snap := offlineSnapshot{
		StreamDir: streamDir,
		ByService: map[string][]offlineTrackView{},
		Playlists: map[string][]offlinePlaylistView{},
	}

	s.offline.mu.Lock()
	store := s.loadOfflineStoreLocked()
	activeCopy := make(map[string]bool, len(s.offline.active))
	for k, v := range s.offline.active {
		activeCopy[k] = v
	}
	s.offline.mu.Unlock()

	gwMeta := s.gatewayTrackMetadataSnapshot()

	// Resolve real streamDir if it exists on disk.
	type diskFile struct {
		path string
		base string
		info os.FileInfo
	}
	filesByBase := map[string]diskFile{}
	filesByPath := map[string]diskFile{}
	if entries, err := os.ReadDir(streamDir); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
				continue
			}
			ext := strings.ToLower(filepath.Ext(ent.Name()))
			if _, ok := offlineAudioExts[ext]; !ok {
				continue
			}
			realPath, info, err := resolveOfflineFilePath(streamDir, filepath.Join(streamDir, ent.Name()))
			if err != nil || info.Size() == 0 {
				continue
			}
			df := diskFile{path: realPath, base: filepath.Base(realPath), info: info}
			filesByBase[df.base] = df
			filesByPath[df.path] = df
		}
	}

	// Read .sources.json (maps "provider:id" -> filename) if present.
	sourcesMap := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(streamDir, sourcesFile)); err == nil {
		_ = json.Unmarshal(b, &sourcesMap)
		delete(sourcesMap, sourcesRootKey)
	}

	// Track entries keyed by "<service>:<id>".
	tracksByKey := map[string]offlineTrackView{}
	usedFiles := map[string]bool{}
	uniqueCountedPaths := map[string]int64{}

	addTrack := func(svc, id string, df diskFile, rec *offlineTrackRec) {
		if !isOfflineService(svc) || !isSafeOfflineID(id) {
			return
		}
		key := offlineTrackKey(svc, id)
		tv := offlineTrackView{
			ID:        id,
			Service:   svc,
			Format:    formatLabelForPath(df.path),
			SizeBytes: df.info.Size(),
			Path:      df.path,
			Cached:    true,
		}
		if rec != nil {
			tv.Title = rec.Title
			tv.Artist = rec.Artist
			tv.Album = rec.Album
			tv.Duration = rec.Duration
			tv.BPM = rec.BPM
			tv.Key = rec.Key
			tv.ArtURL = rec.ArtURL
		}
		if gm, ok := gwMeta[key]; ok {
			if tv.Title == "" {
				tv.Title = strings.TrimSpace(gm.Title)
			}
			if tv.Artist == "" {
				tv.Artist = strings.TrimSpace(gm.Artist)
			}
			if tv.Album == "" {
				tv.Album = strings.TrimSpace(gm.Album)
			}
			if tv.Duration == 0 && gm.DurationMS > 0 {
				tv.Duration = int(gm.DurationMS / 1000)
			}
			if tv.BPM == 0 && gm.BPM > 0 {
				tv.BPM = gm.BPM
			}
			if tv.Key == "" && gm.Key != "" {
				tv.Key = gm.Key
			}
		}
		if tv.Title == "" || tv.Duration == 0 {
			tags := readBasicAudioTags(df.path)
			if tv.Title == "" && tags.Title != "" {
				tv.Title = tags.Title
			}
			if tv.Artist == "" && tags.Artist != "" {
				tv.Artist = tags.Artist
			}
			if tv.Album == "" && tags.Album != "" {
				tv.Album = tags.Album
			}
			if tv.Duration == 0 && tags.Duration > 0 {
				tv.Duration = tags.Duration
			}
		}
		if tv.Title == "" {
			tv.Title = strings.TrimSuffix(df.base, filepath.Ext(df.base))
		}
		if tv.ArtURL == "" {
			tv.ArtURL = buildOfflineArtURL(tv.Title, tv.Artist)
		}
		tracksByKey[key] = tv
		usedFiles[df.path] = true
		uniqueCountedPaths[df.path] = df.info.Size()
	}

	// 1. Reconcile recorded offline-library.json tracks against files still on disk.
	for _, rec := range store.Tracks {
		if !isOfflineService(rec.Service) || !isSafeOfflineID(rec.ID) {
			continue
		}
		var df diskFile
		var found bool
		if rec.Path != "" {
			if d, ok := filesByPath[rec.Path]; ok {
				df, found = d, true
			} else if d, ok := filesByBase[filepath.Base(rec.Path)]; ok {
				df, found = d, true
			}
		}
		if !found {
			if name := sourcesMap[offlineTrackKey(rec.Service, rec.ID)]; name != "" {
				if d, ok := filesByBase[filepath.Base(name)]; ok {
					df, found = d, true
				}
			}
		}
		if found {
			r := rec
			addTrack(rec.Service, rec.ID, df, &r)
		}
	}

	// 2. Discover files referenced by .sources.json not yet in offline-library.json.
	for k, name := range sourcesMap {
		svc, id, ok := strings.Cut(k, ":")
		if !ok || !isOfflineService(svc) || !isSafeOfflineID(id) {
			continue
		}
		if _, exists := tracksByKey[offlineTrackKey(svc, id)]; exists {
			continue
		}
		if df, exists := filesByBase[filepath.Base(name)]; exists {
			addTrack(svc, id, df, nil)
		}
	}

	// 3. Synthesize entries for any remaining cached files in Stream/.
	for _, df := range filesByPath {
		if usedFiles[df.path] {
			continue
		}
		svc, id, ok := inferServiceFromFilename(df.base)
		if !ok {
			continue
		}
		if _, exists := tracksByKey[offlineTrackKey(svc, id)]; exists {
			continue
		}
		addTrack(svc, id, df, nil)
	}

	// Group by service and sort deterministically.
	for _, tv := range tracksByKey {
		snap.ByService[tv.Service] = append(snap.ByService[tv.Service], tv)
	}
	for svc := range snap.ByService {
		list := snap.ByService[svc]
		sort.Slice(list, func(i, j int) bool {
			li := strings.ToLower(list[i].Title)
			lj := strings.ToLower(list[j].Title)
			if li != lj {
				return li < lj
			}
			return list[i].ID < list[j].ID
		})
		snap.ByService[svc] = list
	}

	// Build playlist summaries per service.
	for _, pl := range store.Playlists {
		if !isOfflineService(pl.Service) || !isSafeOfflineID(pl.ID) {
			continue
		}
		cachedCount := 0
		for _, tid := range pl.TrackIDs {
			if _, ok := tracksByKey[offlineTrackKey(pl.Service, tid)]; ok {
				cachedCount++
			}
		}
		downloading := activeCopy[offlinePlaylistKey(pl.Service, pl.ID)]
		snap.Playlists[pl.Service] = append(snap.Playlists[pl.Service], offlinePlaylistView{
			ID:          pl.ID,
			Name:        pl.Name,
			TrackCount:  len(pl.TrackIDs),
			CachedCount: cachedCount,
			Downloading: downloading,
		})
	}
	for svc := range snap.Playlists {
		pls := snap.Playlists[svc]
		sort.Slice(pls, func(i, j int) bool {
			li := strings.ToLower(pls[i].Name)
			lj := strings.ToLower(pls[j].Name)
			if li != lj {
				return li < lj
			}
			return pls[i].ID < pls[j].ID
		})
		snap.Playlists[svc] = pls
	}

	snap.TotalTracks = len(uniqueCountedPaths)
	for _, sz := range uniqueCountedPaths {
		snap.TotalBytes += sz
	}
	return snap
}

func (s *Server) handleOfflineOverview(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRequest(r) {
		fail(w, http.StatusForbidden, errors.New("offline library is local to the deck"))
		return
	}
	snap := s.scanOfflineLibrary()

	s.uiMu.Lock()
	ui := s.loadUI()
	s.uiMu.Unlock()

	services := make([]offlineServiceView, 0, len(offlineServiceDefs))
	for _, def := range offlineServiceDefs {
		tracks := snap.ByService[def.ID]
		playlists := snap.Playlists[def.ID]
		loggedIn := s.offlineServiceLoggedIn(def.ID)
		if def.ID == "tidal" && !loggedIn && len(tracks) == 0 && len(playlists) == 0 {
			continue
		}
		var svcBytes int64
		for _, t := range tracks {
			svcBytes += t.SizeBytes
		}
		if playlists == nil {
			playlists = []offlinePlaylistView{}
		}
		services = append(services, offlineServiceView{
			ID:            def.ID,
			Name:          def.Name,
			Enabled:       slices.Contains(ui.Sources, def.ID),
			LoggedIn:      loggedIn,
			TrackCount:    len(tracks),
			PlaylistCount: len(playlists),
			TotalBytes:    svcBytes,
			Playlists:     playlists,
		})
	}
	respond(w, offlineOverviewResp{
		Services:    services,
		TotalTracks: snap.TotalTracks,
		TotalBytes:  snap.TotalBytes,
		StreamDir:   snap.StreamDir,
	})
}

func (s *Server) handleOfflineTracks(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRequest(r) {
		fail(w, http.StatusForbidden, errors.New("offline library is local to the deck"))
		return
	}
	q := r.URL.Query()
	svc := strings.TrimSpace(q.Get("service"))
	if !isOfflineService(svc) {
		fail(w, http.StatusBadRequest, errors.New("unknown or missing service"))
		return
	}
	playlistID := strings.TrimSpace(q.Get("playlist"))
	if playlistID != "" && !isSafeOfflineID(playlistID) {
		fail(w, http.StatusBadRequest, errors.New("invalid playlist id"))
		return
	}

	snap := s.scanOfflineLibrary()
	tracks := snap.ByService[svc]
	if tracks == nil {
		tracks = []offlineTrackView{}
	}

	if playlistID != "" {
		s.offline.mu.Lock()
		store := s.loadOfflineStoreLocked()
		pl, ok := store.Playlists[offlinePlaylistKey(svc, playlistID)]
		s.offline.mu.Unlock()
		if !ok {
			fail(w, http.StatusNotFound, errors.New("offline playlist not found"))
			return
		}
		byID := make(map[string]offlineTrackView, len(tracks))
		for _, t := range tracks {
			byID[t.ID] = t
		}
		filtered := make([]offlineTrackView, 0, len(pl.TrackIDs))
		for _, tid := range pl.TrackIDs {
			if tv, exists := byID[tid]; exists {
				filtered = append(filtered, tv)
			}
		}
		tracks = filtered
	}

	respond(w, offlineTracksResp{
		Service:   svc,
		Playlist:  playlistID,
		StreamDir: snap.StreamDir,
		Tracks:    tracks,
	})
}

func (s *Server) handleOfflineRemove(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRequest(r) {
		fail(w, http.StatusForbidden, errors.New("offline library is local to the deck"))
		return
	}
	var req offlineRemoveReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, errors.New("invalid JSON request"))
		return
	}
	req.Service = strings.TrimSpace(req.Service)
	req.ID = strings.TrimSpace(req.ID)
	req.Path = strings.TrimSpace(req.Path)

	streamDir := s.offlineStreamDir()
	var targets []string
	var removeKeys []string

	switch {
	case req.All:
		if !isOfflineService(req.Service) {
			fail(w, http.StatusBadRequest, errors.New("valid service is required when all=true"))
			return
		}
		snap := s.scanOfflineLibrary()
		for _, t := range snap.ByService[req.Service] {
			targets = append(targets, t.Path)
			removeKeys = append(removeKeys, offlineTrackKey(req.Service, t.ID))
		}
	case req.Path != "":
		realPath, _, err := resolveOfflineFilePath(streamDir, req.Path)
		if err != nil {
			fail(w, http.StatusBadRequest, err)
			return
		}
		targets = append(targets, realPath)
		if isOfflineService(req.Service) && isSafeOfflineID(req.ID) {
			removeKeys = append(removeKeys, offlineTrackKey(req.Service, req.ID))
		}
	case req.Service != "" && req.ID != "":
		if !isOfflineService(req.Service) || !isSafeOfflineID(req.ID) {
			fail(w, http.StatusBadRequest, errors.New("invalid service or track id"))
			return
		}
		snap := s.scanOfflineLibrary()
		for _, t := range snap.ByService[req.Service] {
			if t.ID == req.ID {
				targets = append(targets, t.Path)
				break
			}
		}
		removeKeys = append(removeKeys, offlineTrackKey(req.Service, req.ID))
		if len(targets) == 0 {
			fail(w, http.StatusNotFound, errors.New("cached track not found"))
			return
		}
	default:
		fail(w, http.StatusBadRequest, errors.New("specify service+id, path, or service with all=true"))
		return
	}

	removedPaths := map[string]bool{}
	var removed int
	var freed int64
	if len(targets) > 0 {
		rootReal, err := filepath.EvalSymlinks(streamDir)
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		rootReal, err = filepath.Abs(rootReal)
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		root, err := os.OpenRoot(rootReal)
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		defer root.Close()
		for _, cand := range targets {
			realPath, st, err := resolveOfflineFilePath(rootReal, cand)
			if err != nil {
				continue
			}
			if removedPaths[realPath] {
				continue
			}
			rel, err := filepath.Rel(rootReal, realPath)
			if err != nil || !filepath.IsLocal(rel) {
				continue
			}
			sz := st.Size()
			if err := root.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
				fail(w, http.StatusInternalServerError, err)
				return
			}
			removedPaths[realPath] = true
			removed++
			freed += sz
			if s.jobs != nil {
				s.jobs.forgetCachedPath(realPath)
			}
		}
	}

	s.offline.mu.Lock()
	store := s.loadOfflineStoreLocked()
	for _, k := range removeKeys {
		delete(store.Tracks, k)
	}
	for k, rec := range store.Tracks {
		if removedPaths[rec.Path] {
			delete(store.Tracks, k)
		}
	}
	if req.All && isOfflineService(req.Service) {
		for k, rec := range store.Tracks {
			if rec.Service == req.Service {
				delete(store.Tracks, k)
			}
		}
		for pk, pl := range store.Playlists {
			if pl.Service == req.Service {
				delete(store.Playlists, pk)
			}
		}
	}
	err := s.saveOfflineStoreLocked(store)
	s.offline.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}

	respond(w, offlineRemoveResp{
		OK:         true,
		Removed:    removed,
		FreedBytes: freed,
	})
}

func (s *Server) handleOfflineDownload(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRequest(r) {
		fail(w, http.StatusForbidden, errors.New("offline library is local to the deck"))
		return
	}
	var req offlineDownloadReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 512<<10)).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, errors.New("invalid JSON request"))
		return
	}
	req.Service = strings.TrimSpace(req.Service)
	req.PlaylistID = strings.TrimSpace(req.PlaylistID)
	req.PlaylistName = strings.TrimSpace(req.PlaylistName)
	if !isOfflineService(req.Service) || req.Service == "tidal" {
		fail(w, http.StatusBadRequest, errors.New("unsupported service for offline download"))
		return
	}
	if !isSafeOfflineID(req.PlaylistID) {
		fail(w, http.StatusBadRequest, errors.New("invalid playlistId"))
		return
	}
	if req.PlaylistName == "" {
		req.PlaylistName = req.PlaylistID
	}
	if len(req.Tracks) == 0 {
		fail(w, http.StatusBadRequest, errors.New("tracks list is required"))
		return
	}
	if len(req.Tracks) > offlineMaxDownloadTracks {
		req.Tracks = req.Tracks[:offlineMaxDownloadTracks]
	}

	tracks := make([]providers.Track, 0, len(req.Tracks))
	trackIDs := make([]string, 0, len(req.Tracks))
	seen := map[string]bool{}
	for _, rt := range req.Tracks {
		tid := strings.TrimSpace(rt.ID)
		if !isSafeOfflineID(tid) || seen[tid] {
			continue
		}
		seen[tid] = true
		durMS := rt.DurationMS
		if durMS == 0 && rt.Duration > 0 {
			durMS = int64(rt.Duration) * 1000
		}
		tracks = append(tracks, providers.Track{
			ID:         tid,
			Title:      strings.TrimSpace(rt.Title),
			Artist:     strings.TrimSpace(rt.Artist),
			Album:      strings.TrimSpace(rt.Album),
			DurationMS: durMS,
			Provider:   req.Service,
			BPM:        rt.BPM,
			Key:        strings.TrimSpace(rt.Key),
			ISRC:       strings.TrimSpace(rt.ISRC),
			CoverURL:   strings.TrimSpace(rt.CoverURL),
		})
		trackIDs = append(trackIDs, tid)
	}
	if len(tracks) == 0 {
		fail(w, http.StatusBadRequest, errors.New("no valid tracks to download"))
		return
	}

	plKey := offlinePlaylistKey(req.Service, req.PlaylistID)

	s.offline.mu.Lock()
	store := s.loadOfflineStoreLocked()
	store.Playlists[plKey] = offlinePlaylistRec{
		ID:        req.PlaylistID,
		Service:   req.Service,
		Name:      req.PlaylistName,
		TrackIDs:  trackIDs,
		UpdatedAt: time.Now().Unix(),
	}
	saveErr := s.saveOfflineStoreLocked(store)
	alreadyActive := s.offline.active[plKey]
	if saveErr == nil && !alreadyActive && s.jobs != nil {
		s.offline.active[plKey] = true
		s.offline.wg.Add(1)
	}
	s.offline.mu.Unlock()
	if saveErr != nil {
		fail(w, http.StatusInternalServerError, saveErr)
		return
	}
	if s.jobs == nil {
		fail(w, http.StatusServiceUnavailable, errors.New("download pipeline unavailable"))
		return
	}
	if alreadyActive {
		respond(w, offlineDownloadResp{OK: true, PlaylistID: req.PlaylistID, Queued: len(tracks), Active: true})
		return
	}

	go s.runOfflinePlaylistDownload(plKey, tracks)
	respond(w, offlineDownloadResp{OK: true, PlaylistID: req.PlaylistID, Queued: len(tracks), Active: true})
}

func (s *Server) runOfflinePlaylistDownload(plKey string, tracks []providers.Track) {
	defer func() {
		s.offline.mu.Lock()
		delete(s.offline.active, plKey)
		s.offline.mu.Unlock()
		s.offline.wg.Done()
	}()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-s.closed:
			cancel()
		case <-ctx.Done():
		}
	}()

	var wg sync.WaitGroup
loop:
	for _, tr := range tracks {
		select {
		case <-ctx.Done():
			break loop
		case s.offline.sem <- struct{}{}:
		}
		if ctx.Err() != nil {
			<-s.offline.sem
			break loop
		}
		wg.Add(1)
		t := tr
		go func() {
			defer func() {
				<-s.offline.sem
				wg.Done()
			}()
			tctx, tcancel := context.WithTimeout(ctx, 2*time.Minute)
			defer tcancel()
			if p, err := s.jobs.FetchNoImport(tctx, t); err == nil && p != "" {
				s.recordOfflineTrack(t, p)
			}
		}()
	}
	wg.Wait()
}
