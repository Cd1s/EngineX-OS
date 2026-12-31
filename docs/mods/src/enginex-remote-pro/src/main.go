package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	modVersion    = "1.1.0"
	defaultBind   = ":17910"
	discoveryPort = 17911
)

type Server struct {
	stateDir   string
	tokenPath  string
	webuiURL   string
	mediaRoot  string
	remotePort int
	webuiPort  int

	lib *LibraryClient
	hub *wsHub
	qm  *QueueManager

	mu            sync.Mutex
	lastSnap      BridgeSnapshot
	lastSnapAt    time.Time
	cmdQueue      []BridgeCommand
	sessions      map[string]time.Time // valid bearer session tokens
	screenLock    ScreenLockState
	deckModel     string
	enginexVer    string
}

func newServer(stateDir, tokenPath, webuiURL, mediaRoot string, remotePort, webuiPort int) *Server {
	s := &Server{
		stateDir:   stateDir,
		tokenPath:  tokenPath,
		webuiURL:   strings.TrimRight(webuiURL, "/"),
		mediaRoot:  mediaRoot,
		remotePort: remotePort,
		webuiPort:  webuiPort,
		lib:        newLibraryClient(mediaRoot, webuiURL),
		hub:        newWSHub(),
		sessions:   map[string]time.Time{},
		screenLock: ScreenLockState{
			Locked:  false,
			Message: "Cabina bloqueada · Control desde EngineX Remote",
			Pin:     "2468",
			DimMode: false,
		},
		deckModel:  detectDeckModel(),
		enginexVer: detectEngineXVersion(),
	}
	s.loadScreenLockPrefs()
	s.qm = newQueueManager(
		stateDir,
		s.lib,
		s.broadcastState,
		s.enqueueCommand,
		s.bridgeSnapshot,
	)
	return s
}

func (s *Server) screenLockPrefsPath() string {
	if s.stateDir == "" {
		return ""
	}
	return s.stateDir + "/screen-lock.json"
}

func (s *Server) loadScreenLockPrefs() {
	p := s.screenLockPrefsPath()
	if p == "" {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var saved ScreenLockState
	if json.Unmarshal(b, &saved) == nil {
		if strings.TrimSpace(saved.Message) != "" {
			s.screenLock.Message = strings.TrimSpace(saved.Message)
		}
		if len(strings.TrimSpace(saved.Pin)) == 4 {
			s.screenLock.Pin = strings.TrimSpace(saved.Pin)
		}
		s.screenLock.DimMode = saved.DimMode
		// Safety: always start unlocked on daemon restart/reboot.
		s.screenLock.Locked = false
	}
}

func (s *Server) saveScreenLockPrefsLocked() {
	p := s.screenLockPrefsPath()
	if p == "" {
		return
	}
	b, err := json.MarshalIndent(s.screenLock, "", "  ")
	if err == nil {
		_ = os.WriteFile(p, b, 0o600)
	}
}

func (s *Server) getScreenLock() ScreenLockState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.screenLock
}

func (s *Server) updateScreenLock(locked *bool, message *string, pin *string, dimMode *bool) ScreenLockState {
	s.mu.Lock()
	if message != nil {
		m := strings.TrimSpace(*message)
		if len(m) > 120 {
			m = m[:120]
		}
		if m != "" {
			s.screenLock.Message = m
		}
	}
	if pin != nil {
		clean := strings.TrimSpace(*pin)
		valid := len(clean) == 4
		for i := 0; i < len(clean) && valid; i++ {
			if clean[i] < '0' || clean[i] > '9' {
				valid = false
			}
		}
		if valid {
			s.screenLock.Pin = clean
		}
	}
	if dimMode != nil {
		s.screenLock.DimMode = *dimMode
	}
	if locked != nil {
		s.screenLock.Locked = *locked
		if *locked {
			s.screenLock.LockedAt = nowMs()
		} else {
			s.screenLock.LockedAt = 0
		}
	}
	cur := s.screenLock
	s.saveScreenLockPrefsLocked()
	s.mu.Unlock()

	s.enqueueCommand(BridgeCommand{
		Action: "screenLock",
		Value:  cur,
	})
	s.broadcastState()
	return cur
}

func detectDeckModel() string {
	for _, p := range []string{"/etc/enginex/board", "/etc/hostname"} {
		if b, err := os.ReadFile(p); err == nil {
			if v := strings.TrimSpace(string(b)); v != "" {
				return v
			}
		}
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "PRIME4"
}

func detectEngineXVersion() string {
	for _, p := range []string{"/etc/enginex/version.txt", "/data/enginex/version.txt"} {
		if b, err := os.ReadFile(p); err == nil {
			if v := strings.TrimSpace(string(b)); v != "" {
				return v
			}
		}
	}
	return "5.4.0.5"
}

func localLANIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				return ipn.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

func (s *Server) readAccessToken() string {
	candidates := []string{s.tokenPath, "/data/enginex/state/access-token", "/data/enginex/access-token"}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if b, err := os.ReadFile(p); err == nil {
			if t := strings.TrimSpace(string(b)); t != "" {
				return t
			}
		}
	}
	return ""
}

func (s *Server) validateCredential(code string) bool {
	code = strings.TrimSpace(code)
	if code == "" {
		return false
	}
	// 1. Check active session token issued by POST /api/v1/auth
	s.mu.Lock()
	if exp, ok := s.sessions[code]; ok && time.Now().Before(exp) {
		s.mu.Unlock()
		return true
	}
	s.mu.Unlock()

	// 2. Check EngineX's own access-token directly (case-insensitive hyphen-tolerant!)
	saved := s.readAccessToken()
	if saved != "" {
		norm := func(x string) string { return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(x), "-", "")) }
		if subtle.ConstantTimeCompare([]byte(norm(code)), []byte(norm(saved))) == 1 {
			return true
		}
	}

	// 3. Fallback: validate PIN/code against EngineX's localhost :8080/login!
	form := url.Values{"token": {code}}
	client := &http.Client{
		Timeout: 3 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.PostForm(s.webuiURL+"/login", form)
	if err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusSeeOther || resp.StatusCode == http.StatusOK {
			return true
		}
	}
	// If no token file exists at all (dev/local test mode), allow empty only if explicitly disabled
	return false
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		addCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		tok := strings.TrimSpace(r.Header.Get("X-EngineX-Token"))
		if tok == "" {
			if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
				tok = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			}
		}
		if tok == "" {
			tok = strings.TrimSpace(r.URL.Query().Get("token"))
		}
		if !s.validateCredential(tok) {
			writeJSONError(w, http.StatusUnauthorized, "código de acceso o PIN no válido")
			return
		}
		next(w, r)
	}
}

func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) requireLoopback(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r) {
			writeJSONError(w, http.StatusForbidden, "loopback only")
			return
		}
		next(w, r)
	}
}

func (s *Server) enqueueCommand(cmd BridgeCommand) string {
	if cmd.ID == "" {
		cmd.ID = newShortID()
	}
	s.mu.Lock()
	if len(s.cmdQueue) > 64 {
		s.cmdQueue = s.cmdQueue[len(s.cmdQueue)-32:]
	}
	s.cmdQueue = append(s.cmdQueue, cmd)
	s.mu.Unlock()
	return cmd.ID
}

func (s *Server) bridgeSnapshot() (BridgeSnapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	online := !s.lastSnapAt.IsZero() && time.Since(s.lastSnapAt) < 4*time.Second
	return s.lastSnap, online
}

func (s *Server) buildFullState() FullStatePayload {
	snap, online := s.bridgeSnapshot()
	s.mu.Lock()
	ageMs := int64(-1)
	if !s.lastSnapAt.IsZero() {
		ageMs = time.Since(s.lastSnapAt).Milliseconds()
	}
	s.mu.Unlock()

	am, queue, hist := s.qm.Snapshot()
	if snap.Decks == nil {
		snap.Decks = []DeckState{}
	}
	if queue == nil {
		queue = []QueueItem{}
	}
	if hist == nil {
		hist = []QueueItem{}
	}
	return FullStatePayload{
		Connected:      true,
		BridgeOnline:   online,
		BridgeAgeMs:    ageMs,
		DeckModel:      s.deckModel,
		EngineXVersion: s.enginexVer,
		ModVersion:     modVersion,
		IP:             localLANIP(),
		WebUIPort:      s.webuiPort,
		RemotePort:     s.remotePort,
		Snapshot:       snap,
		AutoMix:        am,
		ScreenLock:     s.getScreenLock(),
		Queue:          queue,
		History:        hist,
		ServerTime:     nowMs(),
	}
}

func (s *Server) broadcastState() {
	if s.hub.count() == 0 {
		return
	}
	b, err := json.Marshal(s.buildFullState())
	if err == nil {
		s.hub.broadcast(b)
	}
}

func addCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-EngineX-Token")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	addCORS(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func decodeBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	lim := io.LimitReader(r.Body, 1<<20)
	dec := json.NewDecoder(lim)
	if err := dec.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// --- HTTP Handlers ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	am, queue, _ := s.qm.Snapshot()
	_, online := s.bridgeSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"mod":            "enginex-remote-pro",
		"version":        modVersion,
		"deckModel":      s.deckModel,
		"enginexVersion": s.enginexVer,
		"ip":             localLANIP(),
		"webuiPort":      s.webuiPort,
		"remotePort":     s.remotePort,
		"bridgeOnline":   online,
		"autoMixEnabled": am.Enabled,
		"screenLocked":   s.getScreenLock().Locked,
		"queueCount":     len(queue),
		"clients":        s.hub.count(),
	})
}

func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	addCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !s.validateCredential(in.Token) {
		writeJSONError(w, http.StatusUnauthorized, "código de acceso o PIN incorrecto")
		return
	}
	sess := "exr_" + newShortID() + newShortID()
	s.mu.Lock()
	s.sessions[sess] = time.Now().Add(7 * 24 * time.Hour)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"sessionToken":   sess,
		"deckModel":      s.deckModel,
		"enginexVersion": s.enginexVer,
		"modVersion":     modVersion,
		"webuiPort":      s.webuiPort,
		"remotePort":     s.remotePort,
	})
}

func (s *Server) handleBridgePoll(w http.ResponseWriter, r *http.Request) {
	var in BridgePollRequest
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid bridge payload")
		return
	}
	s.mu.Lock()
	s.lastSnap = in.Snapshot
	s.lastSnapAt = time.Now()
	cmds := s.cmdQueue
	s.cmdQueue = nil
	s.mu.Unlock()

	if len(in.Results) > 0 {
		s.qm.HandleBridgeResults(in.Results)
	}
	am, queue, _ := s.qm.Snapshot()
	nextLabel := ""
	if len(queue) > 0 {
		q0 := queue[0]
		if q0.Artist != "" {
			nextLabel = q0.Artist + " — " + q0.Title
		} else {
			nextLabel = q0.Title
		}
	}
	writeJSON(w, http.StatusOK, BridgePollResponse{
		Commands:   cmds,
		HasClients: s.hub.count() > 0,
		ScreenLock: s.getScreenLock(),
		AutoMixOn:  am.Enabled,
		NextTrack:  nextLabel,
		IP:         localLANIP(),
	})
}

func (s *Server) handleInternalPanel(w http.ResponseWriter, r *http.Request) {
	am, queue, _ := s.qm.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ip":         localLANIP(),
		"clients":    s.hub.count(),
		"autoMix":    am,
		"screenLock": s.getScreenLock(),
		"queue":      queue,
	})
}

func (s *Server) handleInternalPanelScreenLock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Locked  *bool   `json:"locked"`
		Message *string `json:"message"`
		Pin     *string `json:"pin"`
		DimMode *bool   `json:"dimMode"`
	}
	_ = decodeBody(r, &in)
	cur := s.updateScreenLock(in.Locked, in.Message, in.Pin, in.DimMode)
	writeJSON(w, http.StatusOK, cur)
}

func (s *Server) handleScreenLock(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.getScreenLock())
		return
	}
	var in struct {
		Locked  *bool   `json:"locked"`
		Message *string `json:"message"`
		Pin     *string `json:"pin"`
		DimMode *bool   `json:"dimMode"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	cur := s.updateScreenLock(in.Locked, in.Message, in.Pin, in.DimMode)
	writeJSON(w, http.StatusOK, cur)
}

func (s *Server) handleInternalPanelAutoMix(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	_ = decodeBody(r, &in)
	am := s.qm.UpdateAutoMix(in.Enabled, nil, nil, nil, nil, nil)
	writeJSON(w, http.StatusOK, am)
}

func (s *Server) handleInternalPanelMixNow(w http.ResponseWriter, r *http.Request) {
	if err := s.qm.TriggerMixNow(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.buildFullState())
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	client, rw, err := upgradeWebSocket(w, r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	initBytes, _ := json.Marshal(s.buildFullState())
	s.hub.serveClient(client, rw, initBytes)
}

func (s *Server) handleDeckCmd(w http.ResponseWriter, r *http.Request) {
	deck, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || deck < 1 || deck > 4 {
		writeJSONError(w, http.StatusBadRequest, "deck must be 1-4")
		return
	}
	var in struct {
		Action    string  `json:"action"`
		Param     string  `json:"param"`
		Value     any     `json:"value"`
		LocalPath string  `json:"localPath"`
		GatewayID int64   `json:"gatewayId"`
		Title     string  `json:"title"`
		Artist    string  `json:"artist"`
		Source    string  `json:"source"`
		AutoPlay  bool    `json:"autoPlay"`
		Force     bool    `json:"force"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if in.Action == "loadTrack" {
		item := QueueItem{
			LocalPath: in.LocalPath,
			GatewayID: in.GatewayID,
			Title:     in.Title,
			Artist:    in.Artist,
			Source:    in.Source,
		}
		if err := s.qm.LoadItemToDeck(r.Context(), item, deck, in.AutoPlay); err != nil {
			writeJSONError(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "deck": deck})
		return
	}
	id := s.enqueueCommand(BridgeCommand{
		Action: in.Action,
		Deck:   deck,
		Param:  in.Param,
		Value:  in.Value,
		Force:  in.Force,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (s *Server) handleMixerCmd(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Channel int     `json:"channel"`
		Action  string  `json:"action"` // mixerSet | eqReset
		Param   string  `json:"param"`  // volume | trim | eqLow | eqMid | eqHigh | sweepFx | crossfader
		Value   float64 `json:"value"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	act := in.Action
	if act == "" {
		act = "mixerSet"
	}
	id := s.enqueueCommand(BridgeCommand{
		Action: act,
		Deck:   in.Channel,
		Param:  in.Param,
		Value:  in.Value,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

// --- Library & Streaming Handlers ---

func (s *Server) handleLibraryDrives(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"drives": s.lib.ListDrives()})
}

func (s *Server) handleLibraryPlaylists(w http.ResponseWriter, r *http.Request) {
	drive := r.URL.Query().Get("drive")
	writeJSON(w, http.StatusOK, map[string]any{"playlists": s.lib.ListLocalPlaylists(r.Context(), drive)})
}

func (s *Server) handleLibraryTracks(w http.ResponseWriter, r *http.Request) {
	drive := r.URL.Query().Get("drive")
	pl := r.URL.Query().Get("playlist")
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	tracks := s.lib.SearchLocalTracks(r.Context(), drive, pl, q, limit)
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (s *Server) handleStreamingSources(w http.ResponseWriter, r *http.Request) {
	sources, active, err := s.lib.ListStreamingSources(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": sources, "activeScope": active})
}

func (s *Server) handleStreamingPlaylists(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("source")
	pls, err := s.lib.ListStreamingPlaylists(r.Context(), src)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"playlists": pls})
}

func (s *Server) handleStreamingTracks(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("source")
	pl := r.URL.Query().Get("playlist")
	tracks, err := s.lib.ListStreamingTracks(r.Context(), src, pl)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (s *Server) handleStreamingSearch(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("source")
	q := r.URL.Query().Get("q")
	tracks, err := s.lib.SearchStreaming(r.Context(), src, q)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

// --- Queue & AutoMix Handlers ---

func (s *Server) handleQueueGet(w http.ResponseWriter, r *http.Request) {
	am, queue, hist := s.qm.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"autoMix": am,
		"queue":   queue,
		"history": hist,
	})
}

func (s *Server) handleQueueAdd(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Track    QueueItem `json:"track"`
		PlayNext bool      `json:"playNext"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	added, err := s.qm.Add(in.Track, in.PlayNext)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "item": added})
}

func (s *Server) handleQueueDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.qm.Remove(id) {
		writeJSONError(w, http.StatusNotFound, "item not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleQueueMove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		From int `json:"from"`
		To   int `json:"to"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.qm.Move(in.From, in.To); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleQueueShuffle(w http.ResponseWriter, r *http.Request) {
	s.qm.Shuffle()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleQueueClear(w http.ResponseWriter, r *http.Request) {
	s.qm.Clear()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleQueueAutoMix(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled     *bool `json:"enabled"`
		Bars        *int  `json:"bars"`
		SyncBPM     *bool `json:"syncBpm"`
		GlideReturn *bool `json:"glideReturn"`
		LeadSec     *int  `json:"leadSec"`
		LoopQueue   *bool `json:"loopQueue"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	am := s.qm.UpdateAutoMix(in.Enabled, in.Bars, in.SyncBPM, in.GlideReturn, in.LeadSec, in.LoopQueue)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "autoMix": am})
}

func (s *Server) handleQueueMixNow(w http.ResponseWriter, r *http.Request) {
	if err := s.qm.TriggerMixNow(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleQueueCancelMix(w http.ResponseWriter, r *http.Request) {
	s.enqueueCommand(BridgeCommand{Action: "automixCancel"})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePlaylistsList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"playlists": s.qm.ListPlaylists()})
}

func (s *Server) handlePlaylistsCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	pl, err := s.qm.SaveCurrentAsPlaylist(in.Name)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "playlist": pl})
}

func (s *Server) handlePlaylistsDelete(w http.ResponseWriter, r *http.Request) {
	if !s.qm.DeletePlaylist(r.PathValue("id")) {
		writeJSONError(w, http.StatusNotFound, "playlist not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePlaylistsEnqueue(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Replace bool `json:"replace"`
	}
	_ = decodeBody(r, &in)
	n, err := s.qm.EnqueuePlaylist(r.PathValue("id"), in.Replace)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": n})
}

// --- Settings Pass-Through (Direct Loopback to EngineX :8080/v1/enginex/ui) ---

func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	ui, err := s.lib.GetUIStatus(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ui)
}

func (s *Server) handleSettingsPost(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := decodeBody(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	var out map[string]any
	if err := s.lib.postJSON(r.Context(), "/v1/enginex/ui", body, &out); err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	// Public health & auth
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /api/v1/auth", s.handleAuth)
	mux.HandleFunc("OPTIONS /api/v1/auth", s.handleAuth)

	// Loopback-only QML bridge & on-deck panel
	mux.HandleFunc("POST /internal/bridge", s.requireLoopback(s.handleBridgePoll))
	mux.HandleFunc("GET /internal/panel", s.requireLoopback(s.handleInternalPanel))
	mux.HandleFunc("POST /internal/panel/automix", s.requireLoopback(s.handleInternalPanelAutoMix))
	mux.HandleFunc("POST /internal/panel/mix-now", s.requireLoopback(s.handleInternalPanelMixNow))
	mux.HandleFunc("POST /internal/panel/screen-lock", s.requireLoopback(s.handleInternalPanelScreenLock))

	// Authenticated mobile app API
	mux.HandleFunc("GET /api/v1/state", s.requireAuth(s.handleState))
	mux.HandleFunc("GET /api/v1/ws", s.requireAuth(s.handleWS))
	mux.HandleFunc("GET /api/v1/screen-lock", s.requireAuth(s.handleScreenLock))
	mux.HandleFunc("POST /api/v1/screen-lock", s.requireAuth(s.handleScreenLock))
	mux.HandleFunc("POST /api/v1/deck/{n}/cmd", s.requireAuth(s.handleDeckCmd))
	mux.HandleFunc("POST /api/v1/mixer/cmd", s.requireAuth(s.handleMixerCmd))

	mux.HandleFunc("GET /api/v1/library/drives", s.requireAuth(s.handleLibraryDrives))
	mux.HandleFunc("GET /api/v1/library/playlists", s.requireAuth(s.handleLibraryPlaylists))
	mux.HandleFunc("GET /api/v1/library/tracks", s.requireAuth(s.handleLibraryTracks))

	mux.HandleFunc("GET /api/v1/streaming/sources", s.requireAuth(s.handleStreamingSources))
	mux.HandleFunc("GET /api/v1/streaming/playlists", s.requireAuth(s.handleStreamingPlaylists))
	mux.HandleFunc("GET /api/v1/streaming/tracks", s.requireAuth(s.handleStreamingTracks))
	mux.HandleFunc("GET /api/v1/streaming/search", s.requireAuth(s.handleStreamingSearch))

	mux.HandleFunc("GET /api/v1/queue", s.requireAuth(s.handleQueueGet))
	mux.HandleFunc("POST /api/v1/queue/add", s.requireAuth(s.handleQueueAdd))
	mux.HandleFunc("DELETE /api/v1/queue/{id}", s.requireAuth(s.handleQueueDelete))
	mux.HandleFunc("POST /api/v1/queue/move", s.requireAuth(s.handleQueueMove))
	mux.HandleFunc("POST /api/v1/queue/shuffle", s.requireAuth(s.handleQueueShuffle))
	mux.HandleFunc("POST /api/v1/queue/clear", s.requireAuth(s.handleQueueClear))
	mux.HandleFunc("POST /api/v1/queue/automix", s.requireAuth(s.handleQueueAutoMix))
	mux.HandleFunc("POST /api/v1/queue/mix-now", s.requireAuth(s.handleQueueMixNow))
	mux.HandleFunc("POST /api/v1/queue/cancel-mix", s.requireAuth(s.handleQueueCancelMix))

	mux.HandleFunc("GET /api/v1/playlists", s.requireAuth(s.handlePlaylistsList))
	mux.HandleFunc("POST /api/v1/playlists", s.requireAuth(s.handlePlaylistsCreate))
	mux.HandleFunc("DELETE /api/v1/playlists/{id}", s.requireAuth(s.handlePlaylistsDelete))
	mux.HandleFunc("POST /api/v1/playlists/{id}/enqueue", s.requireAuth(s.handlePlaylistsEnqueue))

	mux.HandleFunc("GET /api/v1/settings", s.requireAuth(s.handleSettingsGet))
	mux.HandleFunc("POST /api/v1/settings", s.requireAuth(s.handleSettingsPost))
	return mux
}

// startUDPDiscovery answers Android LAN discovery probes on UDP :17911.
func (s *Server) startUDPDiscovery(ctx context.Context) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: discoveryPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		log.Printf("udp discovery listen failed: %v", err)
		return
	}
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()
	go func() {
		buf := make([]byte, 256)
		for {
			n, remote, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			msg := strings.TrimSpace(string(buf[:n]))
			if !strings.HasPrefix(msg, "ENGINEX_DISCOVER") {
				continue
			}
			reply, _ := json.Marshal(map[string]any{
				"type":           "ENGINEX_DECK",
				"deckModel":      s.deckModel,
				"enginexVersion": s.enginexVer,
				"modVersion":     modVersion,
				"ip":             localLANIP(),
				"webuiPort":      s.webuiPort,
				"remotePort":     s.remotePort,
			})
			_, _ = conn.WriteToUDP(reply, remote)
		}
	}()
}

func main() {
	healthCheck := flag.Bool("health", false, "check running daemon health and exit")
	bindAddr := flag.String("bind", defaultBind, "HTTP bind address")
	stateDir := flag.String("state", "/data/enginex/mods-state/enginex-remote-pro", "persistent state directory")
	tokenPath := flag.String("token-file", "/data/enginex/state/access-token", "EngineX access-token file")
	webuiURL := flag.String("webui", "http://127.0.0.1:8080", "EngineX localhost WebUI URL")
	mediaRoot := flag.String("media", "/media", "mounted media drives root")
	flag.Parse()

	if *healthCheck {
		client := &http.Client{Timeout: 1500 * time.Millisecond}
		resp, err := client.Get("http://127.0.0.1:17910/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}

	_ = os.MkdirAll(*stateDir, 0o755)
	srv := newServer(*stateDir, *tokenPath, *webuiURL, *mediaRoot, 17910, 8080)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go srv.qm.StartLoop(ctx)
	go srv.startUDPDiscovery(ctx)

	// Push live state to WebSocket clients at 4 Hz
	go func() {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				srv.broadcastState()
			}
		}
	}()

	httpSrv := &http.Server{
		Addr:              *bindAddr,
		Handler:           srv.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shCtx)
	}()

	log.Printf("enginex-remoted v%s listening on %s (webui=%s, state=%s)", modVersion, *bindAddr, *webuiURL, *stateDir)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "enginex-remoted fatal: %v\n", err)
		os.Exit(1)
	}
}
