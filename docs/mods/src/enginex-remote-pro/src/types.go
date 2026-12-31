package main

import "time"

type StemStates struct {
	Vocal  bool `json:"vocal"`
	Drums  bool `json:"drums"`
	Bass   bool `json:"bass"`
	Melody bool `json:"melody"`
}

type ChannelMixer struct {
	Volume    float64 `json:"volume"`
	Trim      float64 `json:"trim"`
	EqLow     float64 `json:"eqLow"`
	EqMid     float64 `json:"eqMid"`
	EqHigh    float64 `json:"eqHigh"`
	SweepFx   float64 `json:"sweepFx"`
	PostLevel float64 `json:"postLevel"`
	LineIn    bool    `json:"lineIn"`
}

type DeckState struct {
	Deck        int          `json:"deck"`
	Loaded      bool         `json:"loaded"`
	Loading     bool         `json:"loading"`
	Playing     bool         `json:"playing"`
	Title       string       `json:"title"`
	Artist      string       `json:"artist"`
	Key         string       `json:"key"`
	URI         string       `json:"uri"`
	NetworkPath string       `json:"networkPath"`
	PosMs       int64        `json:"posMs"`
	LenMs       int64        `json:"lenMs"`
	BPM         float64      `json:"bpm"`
	OriginalBPM float64      `json:"originalBpm"`
	Pitch       float64      `json:"pitch"`
	SyncMode    string       `json:"syncMode"`
	KeyLock     bool         `json:"keyLock"`
	Slip        bool         `json:"slip"`
	LoopActive  bool         `json:"loopActive"`
	BeatNumber  int          `json:"beatNumber"`
	Stems       StemStates   `json:"stems"`
	Mixer       ChannelMixer `json:"mixer"`
}

type BridgeSnapshot struct {
	TS         int64       `json:"ts"`
	Decks      []DeckState `json:"decks"`
	Crossfader float64     `json:"crossfader"`
	ContinueOn bool        `json:"continueOn"`
	MixActive  bool        `json:"mixActive"`
	MixPhase   string      `json:"mixPhase"`
}

type BridgeResult struct {
	ID       string `json:"id"`
	OK       bool   `json:"ok"`
	Status   string `json:"status,omitempty"`
	Deck     int    `json:"deck,omitempty"`
	OutDeck  int    `json:"outDeck,omitempty"`
	IntoDeck int    `json:"intoDeck,omitempty"`
	Title    string `json:"title,omitempty"`
	Artist   string `json:"artist,omitempty"`
	Reason   string `json:"reason,omitempty"`
	Error    string `json:"error,omitempty"`
}

type BridgePollRequest struct {
	Snapshot BridgeSnapshot `json:"snapshot"`
	Results  []BridgeResult `json:"results"`
}

type BridgeCommand struct {
	ID       string  `json:"id"`
	Action   string  `json:"action"`
	Deck     int     `json:"deck,omitempty"`
	Param    string  `json:"param,omitempty"`
	Value    any     `json:"value,omitempty"`
	File     string  `json:"file,omitempty"`
	Force    bool    `json:"force,omitempty"`
	Silent   bool    `json:"silent,omitempty"`
	OutDeck  int     `json:"outDeck,omitempty"`
	IntoDeck int     `json:"intoDeck,omitempty"`
	FadeMs   int     `json:"fadeMs,omitempty"`
	SyncBPM  bool    `json:"syncBpm,omitempty"`
	InMs     float64 `json:"inMs,omitempty"`
}

type ScreenLockState struct {
	Locked   bool   `json:"locked"`
	Message  string `json:"message"`
	Pin      string `json:"pin"`
	DimMode  bool   `json:"dimMode"`
	LockedAt int64  `json:"lockedAt,omitempty"`
}

type BridgePollResponse struct {
	Commands   []BridgeCommand `json:"commands"`
	HasClients bool            `json:"hasClients"`
	ScreenLock ScreenLockState `json:"screenLock"`
	AutoMixOn  bool            `json:"autoMixOn"`
	NextTrack  string          `json:"nextTrack,omitempty"`
	IP         string          `json:"ip"`
}

// QueueItem represents one song in the AutoMix DJ Queue (local file OR streaming track).
type QueueItem struct {
	ID            string  `json:"id"`
	Source        string  `json:"source"`                  // "usb", "tidal", "spotify", "deezer", "soundcloud", "beatport", "applemusic", "netease", "offline", "nas"
	Title         string  `json:"title"`
	Artist        string  `json:"artist"`
	Album         string  `json:"album,omitempty"`
	BPM           float64 `json:"bpm,omitempty"`
	Key           string  `json:"key,omitempty"`
	DurationSec   int     `json:"durationSec,omitempty"`
	LocalPath     string  `json:"localPath,omitempty"`     // absolute path on deck once local or staged
	Drive         string  `json:"drive,omitempty"`         // drive name for local tracks
	GatewayID     int64   `json:"gatewayId,omitempty"`     // numeric Tidal Gateway ID for streaming tracks
	SessionID     string  `json:"sessionId,omitempty"`     // optional /api/sessions ID
	TrackID       string  `json:"trackId,omitempty"`       // provider track ID
	ArtURL        string  `json:"artUrl,omitempty"`
	Status        string  `json:"status"`                  // queued | buffering | ready | loading | loaded | mixing | played | error
	LoadedDeck    int     `json:"loadedDeck,omitempty"`
	Error         string  `json:"error,omitempty"`
	AddedAt       int64   `json:"addedAt"`
}

type AutoMixConfig struct {
	Enabled       bool   `json:"enabled"`
	Bars          int    `json:"bars"`          // 2, 4, 8, 16
	SyncBPM       bool   `json:"syncBpm"`
	GlideReturn   bool   `json:"glideReturn"`
	LeadSec       int    `json:"leadSec"`       // seconds before end to stage & pre-load next track
	LoopQueue     bool   `json:"loopQueue"`
	Phase         string `json:"phase"`         // idle | staging | loading | armed | mixing
	StatusText    string `json:"statusText"`
	ActiveDeck    int    `json:"activeDeck"`
	NextDeck      int    `json:"nextDeck"`
	NextItemID    string `json:"nextItemId,omitempty"`
	CountdownSec  int    `json:"countdownSec"`
}

type SavedPlaylist struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	CreatedAt int64       `json:"createdAt"`
	Items     []QueueItem `json:"items"`
}

type PersistedState struct {
	Version   int             `json:"version"`
	AutoMix   AutoMixConfig   `json:"autoMix"`
	Queue     []QueueItem     `json:"queue"`
	History   []QueueItem     `json:"history"`
	Playlists []SavedPlaylist `json:"playlists"`
}

type TrackItem struct {
	ID          string  `json:"id"`
	Source      string  `json:"source"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	Album       string  `json:"album,omitempty"`
	BPM         float64 `json:"bpm,omitempty"`
	Key         string  `json:"key,omitempty"`
	DurationSec int     `json:"durationSec,omitempty"`
	LocalPath   string  `json:"localPath,omitempty"`
	Drive       string  `json:"drive,omitempty"`
	GatewayID   int64   `json:"gatewayId,omitempty"`
	SessionID   string  `json:"sessionId,omitempty"`
	TrackID     string  `json:"trackId,omitempty"`
	ArtURL      string  `json:"artUrl,omitempty"`
	Cached      bool    `json:"cached,omitempty"`
}

type DriveInfo struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	HasEngineDB bool  `json:"hasEngineDb"`
}

type PlaylistInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	TrackCount int    `json:"trackCount,omitempty"`
	SessionID  string `json:"sessionId,omitempty"`
}

type StreamingSourceInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	LoggedIn  bool   `json:"loggedIn"`
	Active    bool   `json:"active"`
	SessionID string `json:"sessionId,omitempty"`
}

type FullStatePayload struct {
	Connected      bool           `json:"connected"`
	BridgeOnline   bool           `json:"bridgeOnline"`
	BridgeAgeMs    int64          `json:"bridgeAgeMs"`
	DeckModel      string         `json:"deckModel"`
	EngineXVersion string         `json:"enginexVersion"`
	ModVersion     string         `json:"modVersion"`
	IP             string         `json:"ip"`
	WebUIPort      int            `json:"webuiPort"`
	RemotePort     int            `json:"remotePort"`
	Snapshot       BridgeSnapshot  `json:"snapshot"`
	AutoMix        AutoMixConfig   `json:"autoMix"`
	ScreenLock     ScreenLockState `json:"screenLock"`
	Queue          []QueueItem     `json:"queue"`
	History        []QueueItem     `json:"history"`
	ServerTime     int64           `json:"serverTime"`
}

func nowMs() int64 { return time.Now().UnixMilli() }
