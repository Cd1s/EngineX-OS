package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func newShortID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type QueueManager struct {
	mu          sync.Mutex
	statePath   string
	lib         *LibraryClient
	onChange    func()
	enqueueCmd  func(BridgeCommand) string
	getSnapshot func() (BridgeSnapshot, bool)

	autoMix   AutoMixConfig
	queue     []QueueItem
	history   []QueueItem
	playlists []SavedPlaylist

	// Active staging / loading / mix tracking
	stagingID   string
	loadCmdID   string
	loadItemID  string
	loadDeck    int
	mixCmdID    string
	mixItemID   string
	mixNowReq   bool
	mixOutDeck  int
	mixIntoDeck int
	armedInMs   float64
	planCache   map[string]AutoMixSongPlan
	planAskedAt map[string]time.Time
}

func newQueueManager(stateDir string, lib *LibraryClient, onChange func(), enqueueCmd func(BridgeCommand) string, getSnap func() (BridgeSnapshot, bool)) *QueueManager {
	q := &QueueManager{
		statePath:   filepath.Join(stateDir, "queue.json"),
		lib:         lib,
		onChange:    onChange,
		enqueueCmd:  enqueueCmd,
		getSnapshot: getSnap,
		autoMix: AutoMixConfig{
			Enabled:     false,
			Bars:        4,
			SyncBPM:     true,
			GlideReturn: true,
			LeadSec:     40,
			LoopQueue:   false,
			Phase:       "idle",
			StatusText:  "AutoMix en pausa",
		},
		queue:       []QueueItem{},
		history:     []QueueItem{},
		playlists:   []SavedPlaylist{},
		planCache:   map[string]AutoMixSongPlan{},
		planAskedAt: map[string]time.Time{},
	}
	q.load()
	return q
}

func (q *QueueManager) load() {
	if q.statePath == "" {
		return
	}
	b, err := os.ReadFile(q.statePath)
	if err != nil {
		return
	}
	var st PersistedState
	if json.Unmarshal(b, &st) != nil {
		return
	}
	if st.AutoMix.Bars > 0 {
		q.autoMix = st.AutoMix
		q.autoMix.Phase = "idle"
		q.autoMix.ActiveDeck = 0
		q.autoMix.NextDeck = 0
		q.autoMix.NextItemID = ""
		q.autoMix.CountdownSec = 0
		if q.autoMix.LeadSec < 15 || q.autoMix.LeadSec > 90 {
			q.autoMix.LeadSec = 40
		}
	}
	if st.Queue != nil {
		for i := range st.Queue {
			if st.Queue[i].Status == "buffering" || st.Queue[i].Status == "loading" || st.Queue[i].Status == "mixing" {
				st.Queue[i].Status = "queued"
				st.Queue[i].LoadedDeck = 0
			}
		}
		q.queue = st.Queue
	}
	if st.History != nil {
		q.history = st.History
	}
	if st.Playlists != nil {
		q.playlists = st.Playlists
	}
}

func (q *QueueManager) saveLocked() {
	if q.statePath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(q.statePath), 0o755)
	st := PersistedState{
		Version:   1,
		AutoMix:   q.autoMix,
		Queue:     q.queue,
		History:   q.history,
		Playlists: q.playlists,
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	tmp := q.statePath + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, q.statePath)
	}
}

func (q *QueueManager) notify() {
	if q.onChange != nil {
		q.onChange()
	}
}

func (q *QueueManager) Snapshot() (AutoMixConfig, []QueueItem, []QueueItem) {
	q.mu.Lock()
	defer q.mu.Unlock()
	qc := append([]QueueItem(nil), q.queue...)
	hc := append([]QueueItem(nil), q.history...)
	return q.autoMix, qc, hc
}

func (q *QueueManager) Add(item QueueItem, playNext bool) (QueueItem, error) {
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" && item.LocalPath != "" {
		item.Title = strings.TrimSuffix(filepath.Base(item.LocalPath), filepath.Ext(item.LocalPath))
	}
	if item.Title == "" {
		return QueueItem{}, errors.New("track title required")
	}
	if item.LocalPath == "" && item.GatewayID <= 0 {
		return QueueItem{}, errors.New("localPath or gatewayId required")
	}
	item.ID = newShortID()
	if item.Source == "" {
		if item.LocalPath != "" {
			item.Source = "usb"
		} else {
			item.Source = "streaming"
		}
	}
	item.Status = "queued"
	if item.LocalPath != "" {
		item.Status = "ready"
	}
	item.AddedAt = nowMs()

	q.mu.Lock()
	if len(q.queue) >= 200 {
		q.mu.Unlock()
		return QueueItem{}, errors.New("queue is full (200 max)")
	}
	if playNext && len(q.queue) > 0 {
		// Insert right after any currently loaded/mixing item
		insertIdx := 0
		for insertIdx < len(q.queue) && (q.queue[insertIdx].Status == "loaded" || q.queue[insertIdx].Status == "loading" || q.queue[insertIdx].Status == "mixing") {
			insertIdx++
		}
		q.queue = append(q.queue, QueueItem{})
		copy(q.queue[insertIdx+1:], q.queue[insertIdx:])
		q.queue[insertIdx] = item
	} else {
		q.queue = append(q.queue, item)
	}
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
	return item, nil
}

func (q *QueueManager) Remove(id string) bool {
	q.mu.Lock()
	found := false
	for i := range q.queue {
		if q.queue[i].ID == id {
			q.queue = append(q.queue[:i], q.queue[i+1:]...)
			found = true
			if q.autoMix.NextItemID == id {
				q.autoMix.NextItemID = ""
				q.autoMix.Phase = "idle"
			}
			break
		}
	}
	if found {
		q.saveLocked()
	}
	q.mu.Unlock()
	if found {
		q.notify()
	}
	return found
}

func (q *QueueManager) Move(from, to int) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if from < 0 || from >= len(q.queue) || to < 0 || to >= len(q.queue) {
		return errors.New("invalid queue index")
	}
	item := q.queue[from]
	q.queue = append(q.queue[:from], q.queue[from+1:]...)
	q.queue = append(q.queue, QueueItem{})
	copy(q.queue[to+1:], q.queue[to:])
	q.queue[to] = item
	q.saveLocked()
	go q.notify()
	return nil
}

func (q *QueueManager) Shuffle() {
	q.mu.Lock()
	// Keep already-loaded item at index 0 if present
	start := 0
	for start < len(q.queue) && (q.queue[start].Status == "loaded" || q.queue[start].Status == "loading" || q.queue[start].Status == "mixing") {
		start++
	}
	sub := q.queue[start:]
	for i := len(sub) - 1; i > 0; i-- {
		j := mrand.IntN(i + 1)
		sub[i], sub[j] = sub[j], sub[i]
	}
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
}

func (q *QueueManager) Clear() {
	q.mu.Lock()
	q.queue = []QueueItem{}
	q.autoMix.Phase = "idle"
	q.autoMix.NextItemID = ""
	q.autoMix.CountdownSec = 0
	q.autoMix.StatusText = "Cola vacía"
	q.mixNowReq = false
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
}

func (q *QueueManager) UpdateAutoMix(enabled *bool, bars *int, syncBPM *bool, glide *bool, leadSec *int, loopQ *bool) AutoMixConfig {
	q.mu.Lock()
	if enabled != nil {
		q.autoMix.Enabled = *enabled
		if !*enabled {
			q.autoMix.Phase = "idle"
			q.autoMix.CountdownSec = 0
			q.autoMix.StatusText = "AutoMix en pausa"
			q.mixNowReq = false
		} else {
			q.autoMix.StatusText = "AutoMix activo — vigilando decks"
		}
	}
	if bars != nil && (*bars == 2 || *bars == 4 || *bars == 8 || *bars == 16) {
		q.autoMix.Bars = *bars
	}
	if syncBPM != nil {
		q.autoMix.SyncBPM = *syncBPM
	}
	if glide != nil {
		q.autoMix.GlideReturn = *glide
	}
	if leadSec != nil && *leadSec >= 15 && *leadSec <= 90 {
		q.autoMix.LeadSec = *leadSec
	}
	if loopQ != nil {
		q.autoMix.LoopQueue = *loopQ
	}
	out := q.autoMix
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
	return out
}

// TriggerMixNow asks the coordinator to immediately prepare/stage and crossfade into the next queued track.
func (q *QueueManager) TriggerMixNow() error {
	q.mu.Lock()
	if len(q.queue) == 0 {
		q.mu.Unlock()
		return errors.New("la cola está vacía")
	}
	q.mixNowReq = true
	q.autoMix.StatusText = "Mezcla inmediata solicitada..."
	q.mu.Unlock()
	q.notify()
	return nil
}

// LoadItemToDeck stages a local or streaming track and immediately loads it onto deck 1..4.
func (q *QueueManager) LoadItemToDeck(ctx context.Context, item QueueItem, deck int, autoPlay bool) error {
	if deck < 1 || deck > 4 {
		return errors.New("deck must be 1-4")
	}
	path := item.LocalPath
	if path == "" {
		var err error
		path, err = q.lib.StageStreamingTrack(ctx, item)
		if err != nil {
			return err
		}
	}
	q.enqueueCmd(BridgeCommand{
		Action: "loadFile",
		Deck:   deck,
		File:   path,
		Force:  false,
	})
	if autoPlay {
		go func() {
			time.Sleep(1800 * time.Millisecond)
			q.enqueueCmd(BridgeCommand{Action: "play", Deck: deck})
		}()
	}
	return nil
}

// --- Saved Mixed Playlists (Local + Streaming) ---

func (q *QueueManager) ListPlaylists() []SavedPlaylist {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]SavedPlaylist(nil), q.playlists...)
}

func (q *QueueManager) SaveCurrentAsPlaylist(name string) (SavedPlaylist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return SavedPlaylist{}, errors.New("playlist name required")
	}
	q.mu.Lock()
	if len(q.queue) == 0 {
		q.mu.Unlock()
		return SavedPlaylist{}, errors.New("queue is empty")
	}
	items := make([]QueueItem, len(q.queue))
	for i, it := range q.queue {
		it.Status = "queued"
		it.LoadedDeck = 0
		it.Error = ""
		items[i] = it
	}
	pl := SavedPlaylist{
		ID:        newShortID(),
		Name:      name,
		CreatedAt: nowMs(),
		Items:     items,
	}
	q.playlists = append([]SavedPlaylist{pl}, q.playlists...)
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
	return pl, nil
}

func (q *QueueManager) DeletePlaylist(id string) bool {
	q.mu.Lock()
	found := false
	for i := range q.playlists {
		if q.playlists[i].ID == id {
			q.playlists = append(q.playlists[:i], q.playlists[i+1:]...)
			found = true
			break
		}
	}
	if found {
		q.saveLocked()
	}
	q.mu.Unlock()
	return found
}

func (q *QueueManager) EnqueuePlaylist(id string, replace bool) (int, error) {
	q.mu.Lock()
	var pl *SavedPlaylist
	for i := range q.playlists {
		if q.playlists[i].ID == id {
			pl = &q.playlists[i]
			break
		}
	}
	if pl == nil {
		q.mu.Unlock()
		return 0, errors.New("playlist not found")
	}
	if replace {
		q.queue = []QueueItem{}
	}
	added := 0
	for _, it := range pl.Items {
		if len(q.queue) >= 200 {
			break
		}
		it.ID = newShortID()
		it.Status = "queued"
		if it.LocalPath != "" {
			it.Status = "ready"
		}
		it.LoadedDeck = 0
		it.Error = ""
		it.AddedAt = nowMs()
		q.queue = append(q.queue, it)
		added++
	}
	q.saveLocked()
	q.mu.Unlock()
	q.notify()
	return added, nil
}

// HandleBridgeResults processes async confirmations for loadFile and automixCrossfade.
func (q *QueueManager) HandleBridgeResults(results []BridgeResult) {
	if len(results) == 0 {
		return
	}
	changed := false
	q.mu.Lock()
	for _, res := range results {
		if res.ID != "" && res.ID == q.loadCmdID {
			q.loadCmdID = ""
			idx := q.indexByIDLocked(q.loadItemID)
			if res.OK {
				if idx >= 0 {
					q.queue[idx].Status = "loaded"
					q.queue[idx].LoadedDeck = q.loadDeck
				}
				q.autoMix.Phase = "armed"
				q.autoMix.NextDeck = q.loadDeck
				q.autoMix.StatusText = fmt.Sprintf("Lista en Deck %d", q.loadDeck)
			} else {
				if idx >= 0 {
					q.queue[idx].Status = "error"
					q.queue[idx].Error = res.Error
				}
				q.autoMix.Phase = "idle"
				q.autoMix.StatusText = "Error cargando: " + res.Error
				q.mixNowReq = false
			}
			changed = true
		}
		if res.ID != "" && res.ID == q.mixCmdID {
			q.mixCmdID = ""
			q.mixNowReq = false
			idx := q.indexByIDLocked(q.mixItemID)
			if idx >= 0 {
				played := q.queue[idx]
				played.Status = "played"
				q.history = append([]QueueItem{played}, q.history...)
				if len(q.history) > 100 {
					q.history = q.history[:100]
				}
				q.queue = append(q.queue[:idx], q.queue[idx+1:]...)
				if q.autoMix.LoopQueue {
					played.ID = newShortID()
					played.Status = "queued"
					if played.LocalPath != "" {
						played.Status = "ready"
					}
					played.LoadedDeck = 0
					q.queue = append(q.queue, played)
				}
			}
			q.mixItemID = ""
			q.autoMix.Phase = "idle"
			q.autoMix.NextItemID = ""
			q.autoMix.CountdownSec = 0
			if res.Status == "yielded" {
				q.autoMix.StatusText = "Control devuelto al DJ"
			} else {
				q.autoMix.StatusText = "Transición completada"
			}
			q.saveLocked()
			changed = true
		}
	}
	q.mu.Unlock()
	if changed {
		q.notify()
	}
}

func (q *QueueManager) indexByIDLocked(id string) int {
	for i := range q.queue {
		if q.queue[i].ID == id {
			return i
		}
	}
	return -1
}

func (q *QueueManager) nextActionableIndexLocked() int {
	for i := range q.queue {
		st := q.queue[i].Status
		if st == "queued" || st == "buffering" || st == "ready" || st == "loading" || st == "loaded" {
			return i
		}
	}
	return -1
}

func pickFreeDeck(decks []DeckState, activeDeck int) int {
	order := map[int][]int{
		0: {1, 2, 3, 4},
		1: {2, 4, 3},
		2: {1, 3, 4},
		3: {4, 2, 1},
		4: {3, 1, 2},
	}[activeDeck]
	byNum := map[int]DeckState{}
	for _, d := range decks {
		byNum[d.Deck] = d
	}
	for _, cand := range order {
		d, ok := byNum[cand]
		if !ok || d.Playing || d.Loading || d.Mixer.LineIn {
			continue
		}
		return cand
	}
	return 0
}

// StartLoop runs the 500ms AutoMix queue state machine in the background.
func (q *QueueManager) StartLoop(ctx context.Context) {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			q.step(ctx)
		}
	}
}

func (q *QueueManager) step(ctx context.Context) {
	snap, online := q.getSnapshot()
	if !online {
		return
	}

	q.mu.Lock()
	enabled := q.autoMix.Enabled
	mixNow := q.mixNowReq
	if !enabled && !mixNow {
		q.mu.Unlock()
		return
	}
	if q.mixCmdID != "" {
		// Transition currently fading in QML
		q.mu.Unlock()
		return
	}

	nextIdx := q.nextActionableIndexLocked()
	if nextIdx < 0 {
		q.autoMix.Phase = "idle"
		q.autoMix.CountdownSec = 0
		q.autoMix.StatusText = "Añade canciones a la cola"
		q.mixNowReq = false
		q.mu.Unlock()
		return
	}

	// Find active playing decks
	var playing []DeckState
	for _, d := range snap.Decks {
		if d.Playing && d.Loaded {
			playing = append(playing, d)
		}
	}

	// Case A: No deck playing and user hit Mix Now -> stage, load to Deck 1, and start!
	if len(playing) == 0 {
		if !mixNow {
			q.autoMix.Phase = "idle"
			q.autoMix.ActiveDeck = 0
			q.autoMix.CountdownSec = 0
			q.autoMix.StatusText = "Esperando reproducción (o pulsa Mezclar ahora)"
			q.mu.Unlock()
			return
		}
		item := q.queue[nextIdx]
		if item.LocalPath == "" {
			q.startStagingLocked(ctx, nextIdx)
			q.mu.Unlock()
			return
		}
		if item.Status != "loaded" {
			if q.loadCmdID == "" {
				q.dispatchLoadLocked(nextIdx, 1, false)
			}
			q.mu.Unlock()
			return
		}
		// Loaded on Deck 1 -> start playing and pop to history!
		deck := item.LoadedDeck
		if deck == 0 {
			deck = 1
		}
		q.enqueueCmd(BridgeCommand{Action: "play", Deck: deck})
		item.Status = "played"
		q.history = append([]QueueItem{item}, q.history...)
		q.queue = append(q.queue[:nextIdx], q.queue[nextIdx+1:]...)
		q.mixNowReq = false
		q.autoMix.Phase = "idle"
		q.autoMix.StatusText = fmt.Sprintf("Reproduciendo en Deck %d", deck)
		q.saveLocked()
		q.mu.Unlock()
		q.notify()
		return
	}

	// Multiple decks already playing manually -> let the DJ mix!
	if len(playing) > 1 && !mixNow {
		q.autoMix.StatusText = "2 decks activos — control manual"
		q.mu.Unlock()
		return
	}

	outDeck := playing[0]
	q.autoMix.ActiveDeck = outDeck.Deck
	remMs := outDeck.LenMs - outDeck.PosMs
	if remMs < 0 {
		remMs = 0
	}

	// Determine transition start point & fade length from BPM / bars (or EngineX automix/song plan)
	bpm := outDeck.BPM
	if bpm < 40 || bpm > 240 {
		bpm = 122.0
	}
	fadeMs := int(float64(q.autoMix.Bars*4) * (60000.0 / bpm))
	if fadeMs < 3000 {
		fadeMs = 3000
	}
	if fadeMs > 22000 {
		fadeMs = 22000
	}

	// Query EngineX's library-aware outro plan asynchronously once per song
	songKey := outDeck.URI + "|" + outDeck.NetworkPath
	plan, hasPlan := q.planCache[songKey]
	if !hasPlan && time.Since(q.planAskedAt[songKey]) > 10*time.Second {
		q.planAskedAt[songKey] = time.Now()
		bars := q.autoMix.Bars
		uri, net := outDeck.URI, outDeck.NetworkPath
		go func() {
			p := q.lib.QueryAutoMixPlan(context.Background(), bars, uri, net)
			q.mu.Lock()
			q.planCache[songKey] = p
			q.mu.Unlock()
		}()
	}

	triggerFromMs := float64(outDeck.LenMs) - float64(fadeMs) - 1200.0
	if hasPlan && plan.Known && plan.FromMS > 0 && plan.ToMS > plan.FromMS {
		triggerFromMs = plan.FromMS
		fadeMs = int(plan.ToMS - plan.FromMS)
		if fadeMs < 2500 {
			fadeMs = 2500
		}
	}
	if triggerFromMs < 0 {
		triggerFromMs = 0
	}

	untilMixMs := int64(triggerFromMs) - outDeck.PosMs
	if untilMixMs < 0 {
		untilMixMs = 0
	}
	q.autoMix.CountdownSec = int(untilMixMs / 1000)

	leadMs := int64(q.autoMix.LeadSec) * 1000
	item := q.queue[nextIdx]
	q.autoMix.NextItemID = item.ID

	// Not yet in lead window and not Mix Now
	if !mixNow && untilMixMs > leadMs && item.Status != "loaded" {
		q.autoMix.Phase = "idle"
		q.autoMix.StatusText = fmt.Sprintf("Siguiente: %s (mezcla en %ds)", item.Title, q.autoMix.CountdownSec)
		q.mu.Unlock()
		return
	}

	// Step 1: If streaming and not staged yet -> stage to disk in background!
	if item.LocalPath == "" {
		q.startStagingLocked(ctx, nextIdx)
		q.mu.Unlock()
		return
	}

	// Step 2: Load onto a free deck silently
	if item.Status != "loaded" {
		if q.loadCmdID == "" {
			into := pickFreeDeck(snap.Decks, outDeck.Deck)
			if into == 0 {
				q.autoMix.StatusText = "Sin deck libre para precargar"
				q.mu.Unlock()
				return
			}
			q.dispatchLoadLocked(nextIdx, into, true)
		}
		q.mu.Unlock()
		return
	}

	// Step 3: Armed and waiting for downbeat / transition window (or immediate Mix Now!)
	if !mixNow && untilMixMs > 300 {
		q.autoMix.Phase = "armed"
		q.autoMix.StatusText = fmt.Sprintf("Lista en Deck %d · mezcla en %ds", item.LoadedDeck, q.autoMix.CountdownSec)
		q.mu.Unlock()
		return
	}

	// Step 4: Fire smooth crossfade via EngineX's real-time audio hook!
	intoDeck := item.LoadedDeck
	if intoDeck == 0 || intoDeck == outDeck.Deck {
		intoDeck = pickFreeDeck(snap.Decks, outDeck.Deck)
	}
	if intoDeck == 0 {
		q.autoMix.StatusText = "Sin deck libre para mezclar"
		q.mixNowReq = false
		q.mu.Unlock()
		return
	}

	q.queue[nextIdx].Status = "mixing"
	q.autoMix.Phase = "mixing"
	q.autoMix.NextDeck = intoDeck
	q.autoMix.StatusText = fmt.Sprintf("Mezclando Deck %d → Deck %d (%d compases)", outDeck.Deck, intoDeck, q.autoMix.Bars)
	q.mixItemID = item.ID
	q.mixOutDeck = outDeck.Deck
	q.mixIntoDeck = intoDeck
	q.mixCmdID = q.enqueueCmd(BridgeCommand{
		Action:   "automixCrossfade",
		OutDeck:  outDeck.Deck,
		IntoDeck: intoDeck,
		FadeMs:   fadeMs,
		SyncBPM:  q.autoMix.SyncBPM,
		InMs:     q.armedInMs,
	})
	q.mu.Unlock()
	q.notify()
}

func (q *QueueManager) startStagingLocked(ctx context.Context, idx int) {
	item := q.queue[idx]
	if q.stagingID == item.ID {
		return
	}
	q.stagingID = item.ID
	q.queue[idx].Status = "buffering"
	q.autoMix.Phase = "staging"
	q.autoMix.StatusText = fmt.Sprintf("Descargando stream: %s...", item.Title)
	go func(it QueueItem) {
		path, err := q.lib.StageStreamingTrack(ctx, it)
		q.mu.Lock()
		q.stagingID = ""
		pos := q.indexByIDLocked(it.ID)
		if pos >= 0 {
			if err != nil {
				q.queue[pos].Status = "error"
				q.queue[pos].Error = err.Error()
				q.autoMix.StatusText = "Error stream: " + err.Error()
				q.mixNowReq = false
			} else {
				q.queue[pos].LocalPath = path
				q.queue[pos].Status = "ready"
				q.autoMix.StatusText = fmt.Sprintf("Stream listo: %s", it.Title)
			}
			q.saveLocked()
		}
		q.mu.Unlock()
		q.notify()
	}(item)
}

func (q *QueueManager) dispatchLoadLocked(idx int, deck int, silent bool) {
	item := q.queue[idx]
	q.queue[idx].Status = "loading"
	q.loadItemID = item.ID
	q.loadDeck = deck
	q.autoMix.Phase = "loading"
	q.autoMix.NextDeck = deck
	q.autoMix.StatusText = fmt.Sprintf("Cargando en Deck %d: %s", deck, item.Title)
	q.loadCmdID = q.enqueueCmd(BridgeCommand{
		Action: "loadFile",
		Deck:   deck,
		File:   item.LocalPath,
		Silent: silent,
	})
}
