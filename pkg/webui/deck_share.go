package webui

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

const (
	deckShareGrantTTL            = 30 * time.Second
	deckShareChallengeTTL        = 30 * time.Second
	deckShareMaxGrants           = 8
	deckShareMaxChallenges       = 16
	deckShareMaxChallengesPerIP  = 4
	deckShareMaxBundle           = 2 << 20 // 2 MiB
	deckShareMaxEncryptedPayload = 4 << 20 // 4 MiB
	deckShareUndoFile            = "deck-share-undo.json"
	deckSharePBKDF2Iters         = 100000
	deckShareSoundCloudAppCopied = "soundcloud (app settings)"
)

type deckShareDeezer struct {
	UserID string `json:"userId,omitempty"`
	ARL    string `json:"arl,omitempty"`
}

type deckShareNetease struct {
	UserID int64  `json:"userId"`
	Cookie string `json:"cookie"`
}

type deckShareSpotify struct {
	Token    *providers.Token `json:"token,omitempty"`
	ClientID string           `json:"clientId,omitempty"`
	Links    json.RawMessage  `json:"links,omitempty"`
}

type deckShareAMHelper struct {
	providers.AppleMusicHelperConfig
	TokenCleared bool `json:"tokenCleared,omitempty"`
}

type deckShareAppleMusic struct {
	Owner  *providers.AppleMusicOwner `json:"owner,omitempty"`
	Helper *deckShareAMHelper         `json:"helper,omitempty"`
}

type deckShareSoundCloud struct {
	UserID   int64  `json:"userId,omitempty"`
	Username string `json:"username,omitempty"`
	ClientID string `json:"clientId,omitempty"`
	Secret   string `json:"secret,omitempty"`
	Token    string `json:"token,omitempty"`
	AppOnly  bool   `json:"appOnly,omitempty"`
}

type deckShareServers struct {
	Slot   *providers.NASConfig `json:"slot,omitempty"`
	Name   string               `json:"name,omitempty"`
	WebDAV []savedServer        `json:"webdav,omitempty"`
	SMB    []savedServer        `json:"smb,omitempty"`
}

type deckShareBundle struct {
	Version    int                  `json:"version"`
	Board      string               `json:"board,omitempty"`
	Deezer     *deckShareDeezer     `json:"deezer,omitempty"`
	Netease    *deckShareNetease    `json:"netease,omitempty"`
	Spotify    *deckShareSpotify    `json:"spotify,omitempty"`
	AppleMusic *deckShareAppleMusic `json:"applemusic,omitempty"`
	SoundCloud *deckShareSoundCloud `json:"soundcloud,omitempty"`
	WebDAVOn   *bool                `json:"webdavOn,omitempty"`
	NASOn      *bool                `json:"nasOn,omitempty"`
	Servers    *deckShareServers    `json:"servers,omitempty"`
	Skipped    []string             `json:"skipped,omitempty"`
}

// deckShareSummary carries non-secret display names only (never tokens, URLs, or passwords).
type deckShareSummary struct {
	Peer    string   `json:"peer"`
	Board   string   `json:"board,omitempty"`
	Copied  []string `json:"copied"`
	WebDAV  []string `json:"webdav,omitempty"`
	NAS     []string `json:"nas,omitempty"`
	Skipped []string `json:"skipped,omitempty"`
}

type deckShareChallenge struct {
	ID           string
	Peer         string
	SharedSecret []byte
	ClientPub    []byte
	ServerPub    []byte
	ClientNonce  []byte
	ServerNonce  []byte
	CreatedAt    time.Time
	Expires      time.Time
}

type deckShareGrant struct {
	Bearer     string
	Peer       string
	Expires    time.Time
	Nonce      []byte
	Ciphertext []byte
}

type copyFileDigest struct {
	Present bool   `json:"present"`
	SHA256  string `json:"sha256,omitempty"`
}

type deckShareUIUndo struct {
	Changed          bool             `json:"changed,omitempty"`
	SettingsBefore   copyFileSnapshot `json:"settingsBefore"`
	SettingsAfterSHA string           `json:"settingsAfterSha,omitempty"`
	AfterPrefsHash   string           `json:"afterPrefsHash,omitempty"`
	AfterSources     []string         `json:"afterSources,omitempty"`
	AfterCopyMarker  string           `json:"afterCopyMarker,omitempty"`
	AddedSources     []string         `json:"addedSources,omitempty"`
	WebDAVChanged    bool             `json:"webdavChanged,omitempty"`
	PrevWebDAVSwitch string           `json:"prevWebdavSwitch,omitempty"`
	NASChanged       bool             `json:"nasChanged,omitempty"`
	PrevNASSwitch    string           `json:"prevNasSwitch,omitempty"`
}

func deckSharePrefsHash(settings uiSettings) string {
	b, _ := json.Marshal(settings)
	var values map[string]json.RawMessage
	_ = json.Unmarshal(b, &values)
	for _, k := range []string{"scope", "sources", "webdav", "nas", "loggedIn", "webdavOn", "nasOn", "linkedServers"} {
		delete(values, k)
	}
	norm, _ := json.Marshal(struct {
		Prefs        map[string]json.RawMessage `json:"prefs"`
		WebDAVSwitch string                     `json:"webdavSwitch"`
		NASSwitch    string                     `json:"nasSwitch"`
	}{
		Prefs:        values,
		WebDAVSwitch: settings.WebDAVSwitch,
		NASSwitch:    settings.NASSwitch,
	})
	return sha256HexBytes(norm)
}

func (s *Server) currentCopyMarkerLocked() string {
	dir := s.copyDir()
	h := sha256.New()
	for _, name := range []string{"undo.json", "operation.json"} {
		h.Write([]byte(name))
		h.Write([]byte{0})
		if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			h.Write([]byte{1})
			h.Write(b)
		} else {
			h.Write([]byte{0})
		}
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

type deckShareUndo struct {
	Pending      bool                        `json:"pending,omitempty"`
	Files        map[string]copyFileSnapshot `json:"files"`
	AppliedFiles map[string]copyFileDigest   `json:"appliedFiles,omitempty"`
	UI           deckShareUIUndo             `json:"ui"`
	LastCopy     deckShareSummary            `json:"lastCopy"`
}

type deckShareSessionKeys struct {
	transcript    []byte
	clientAuthKey []byte
	serverAuthKey []byte
	bundleEncKey  []byte
	grantAuthKey  []byte
}

func deriveDeckShareKeys(normCode string, sharedSecret []byte, challengeID string, clientPub, serverPub, clientNonce, serverNonce []byte) (deckShareSessionKeys, error) {
	if normCode == "" || len(sharedSecret) == 0 || challengeID == "" || len(clientPub) != 32 || len(serverPub) != 32 || len(clientNonce) != 32 || len(serverNonce) != 32 {
		return deckShareSessionKeys{}, errors.New("invalid key derivation parameters")
	}
	saltHash := sha256.New()
	saltHash.Write([]byte("enginex-deck-share-salt-v2\x00"))
	saltHash.Write(clientNonce)
	saltHash.Write(serverNonce)
	salt := saltHash.Sum(nil)

	codeKey, err := pbkdf2.Key(sha256.New, normCode, salt, deckSharePBKDF2Iters, 32)
	if err != nil {
		return deckShareSessionKeys{}, err
	}

	th := sha256.New()
	th.Write([]byte("enginex-deck-share-v2\x00"))
	th.Write([]byte(challengeID))
	th.Write([]byte{0})
	th.Write(clientPub)
	th.Write(serverPub)
	th.Write(clientNonce)
	th.Write(serverNonce)
	transcript := th.Sum(nil)

	ikm := make([]byte, 0, len(sharedSecret)+len(codeKey))
	ikm = append(ikm, sharedSecret...)
	ikm = append(ikm, codeKey...)

	clientAuthKey, err := hkdf.Key(sha256.New, ikm, transcript, "enginex-deck-share-v2-client-auth", 32)
	if err != nil {
		return deckShareSessionKeys{}, err
	}
	serverAuthKey, err := hkdf.Key(sha256.New, ikm, transcript, "enginex-deck-share-v2-server-auth", 32)
	if err != nil {
		return deckShareSessionKeys{}, err
	}
	bundleEncKey, err := hkdf.Key(sha256.New, ikm, transcript, "enginex-deck-share-v2-bundle-aead", 32)
	if err != nil {
		return deckShareSessionKeys{}, err
	}
	grantAuthKey, err := hkdf.Key(sha256.New, ikm, transcript, "enginex-deck-share-v2-grant-token", 32)
	if err != nil {
		return deckShareSessionKeys{}, err
	}
	return deckShareSessionKeys{
		transcript:    transcript,
		clientAuthKey: clientAuthKey,
		serverAuthKey: serverAuthKey,
		bundleEncKey:  bundleEncKey,
		grantAuthKey:  grantAuthKey,
	}, nil
}

func (k deckShareSessionKeys) hmacWith(key []byte, label, token string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(k.transcript)
	mac.Write([]byte("|"))
	mac.Write([]byte(label))
	mac.Write([]byte("|"))
	mac.Write([]byte(token))
	return mac.Sum(nil)
}

func (k deckShareSessionKeys) clientProof(token string) []byte {
	return k.hmacWith(k.clientAuthKey, "client", token)
}

func (k deckShareSessionKeys) serverProof(token string) []byte {
	return k.hmacWith(k.serverAuthKey, "server", token)
}

func (k deckShareSessionKeys) transferBearer(token string) string {
	return hex.EncodeToString(k.hmacWith(k.grantAuthKey, "transfer", token))
}

func (k deckShareSessionKeys) bundleAAD(token string) []byte {
	aad := make([]byte, 0, len(k.transcript)+len("|bundle|")+len(token))
	aad = append(aad, k.transcript...)
	aad = append(aad, []byte("|bundle|")...)
	aad = append(aad, token...)
	return aad
}

func (s *Server) spotifyTokenFilePath() string {
	if s.cfg.SpotifyTokenPath != "" {
		return s.cfg.SpotifyTokenPath
	}
	if s.cfg.StateDir == "" {
		return ""
	}
	return filepath.Join(s.cfg.StateDir, "spotify-token.json")
}

func isLoopbackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return false
	}
	h := strings.ToLower(strings.Trim(u.Hostname(), "[]"))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func isSoundCloudAppOnly(sc *deckShareSoundCloud) bool {
	if sc == nil {
		return false
	}
	return sc.AppOnly || (sc.Token == "" && sc.UserID == 0 && sc.Username == "")
}

func (s *Server) hasSoundCloudOAuthUser() bool {
	if s.soundCloudAuth != nil && s.soundCloudAuth.HasUser() {
		return true
	}
	if s.cfg.StateDir == "" {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(s.cfg.StateDir, "soundcloud-token.json"))
	if err != nil {
		return false
	}
	var tok struct {
		UserAccess  string `json:"user_access_token"`
		UserRefresh string `json:"user_refresh_token"`
		Refresh     string `json:"refresh_token"`
	}
	if json.Unmarshal(raw, &tok) != nil {
		return false
	}
	return tok.UserAccess != "" || tok.UserRefresh != "" || tok.Refresh != ""
}

// exportDeckShareBundle snapshots Deck A's shareable logins and servers.
// Single-use rotating refresh tokens (Beatport, real TIDAL, SoundCloud OAuth user
// refresh) and device-bound Spotify librespot credentials are never exported.
func (s *Server) exportDeckShareBundle() (deckShareBundle, deckShareSummary, error) {
	b := deckShareBundle{Version: 1, Board: s.board}
	var sum deckShareSummary
	sum.Board = s.board
	sum.Copied = []string{}

	if s.cfg.StateDir != "" {
		// 1. Deezer
		if dz := s.savedDeezerOwner(); dz.UserID != "" || dz.ARL != "" {
			b.Deezer = &deckShareDeezer{UserID: dz.UserID, ARL: dz.ARL}
			sum.Copied = append(sum.Copied, "deezer")
		}

		// 2. NetEase
		if raw, err := os.ReadFile(filepath.Join(s.cfg.StateDir, "netease-owner.json")); err == nil {
			var ne struct {
				Cookie string `json:"Cookie"`
				UserID int64  `json:"UserID"`
			}
			if json.Unmarshal(raw, &ne) == nil && ne.Cookie != "" && ne.UserID > 0 {
				b.Netease = &deckShareNetease{UserID: ne.UserID, Cookie: ne.Cookie}
				sum.Copied = append(sum.Copied, "netease")
			}
		}

		// 3. Spotify (OAuth token + optional custom client ID + public links; never librespot/device-id)
		var sp deckShareSpotify
		if spPath := s.spotifyTokenFilePath(); spPath != "" {
			if raw, err := os.ReadFile(spPath); err == nil {
				var tok providers.Token
				if json.Unmarshal(raw, &tok) == nil && (tok.AccessToken != "" || tok.RefreshToken != "") {
					sp.Token = &tok
				}
			}
		}
		if raw, err := os.ReadFile(s.spotifyClientPath()); err == nil {
			if cid := strings.TrimSpace(string(raw)); spotifyClientIDRe.MatchString(cid) {
				sp.ClientID = cid
			}
		}
		if raw, err := os.ReadFile(filepath.Join(s.cfg.StateDir, "spotify-links.json")); err == nil {
			var links []json.RawMessage
			if json.Unmarshal(raw, &links) == nil && len(links) > 0 {
				sp.Links = json.RawMessage(bytes.TrimSpace(raw))
			}
		}
		if sp.Token != nil || len(sp.Links) > 0 {
			b.Spotify = &sp
			sum.Copied = append(sum.Copied, "spotify")
		} else if _, err := os.Stat(filepath.Join(s.cfg.StateDir, "spotify-librespot.json")); err == nil {
			b.Skipped = append(b.Skipped, "spotify (device-bound librespot login cannot move without OAuth)")
		}

		// 4. Apple Music (EngineX owner + reachable non-loopback helper)
		var am deckShareAppleMusic
		if s.appleMusic != nil {
			owner := s.appleMusic.Owner()
			if owner.UserToken != "" || len(owner.Links) > 0 {
				am.Owner = &owner
			}
			cfg := s.appleMusic.HelperConfig()
			if cfg.URL != "" && !isLoopbackURL(cfg.URL) {
				am.Helper = &deckShareAMHelper{AppleMusicHelperConfig: cfg, TokenCleared: s.appleMusicHelperTokenCleared}
			}
		}
		if am.Owner != nil || am.Helper != nil {
			b.AppleMusic = &am
			sum.Copied = append(sum.Copied, "applemusic")
		}

		// 5. SoundCloud (safe subset: static token or public profile; OAuth-only exports only app settings, never user identity or rotating refresh)
		var scOwner soundCloudOwner
		if raw, err := os.ReadFile(s.soundCloudOwnerPath()); err == nil {
			_ = json.Unmarshal(raw, &scOwner)
		}
		if s.cfg.BPM != nil {
			keys := s.cfg.BPM.Config()
			if scOwner.ClientID == "" {
				scOwner.ClientID = keys.SoundCloudClientID
			}
			if scOwner.Secret == "" {
				scOwner.Secret = keys.SoundCloudSecret
			}
			if scOwner.Token == "" {
				scOwner.Token = keys.SoundCloudToken
			}
		}
		hasOAuthUser := s.hasSoundCloudOAuthUser()
		if hasOAuthUser && scOwner.Token == "" {
			b.Skipped = append(b.Skipped, "soundcloud oauth token (single-use rotating refresh token)")
			if scOwner.ClientID != "" || scOwner.Secret != "" {
				b.SoundCloud = &deckShareSoundCloud{
					ClientID: scOwner.ClientID,
					Secret:   scOwner.Secret,
					AppOnly:  true,
				}
				sum.Copied = append(sum.Copied, deckShareSoundCloudAppCopied)
			}
		} else if scOwner.Token != "" || scOwner.UserID != 0 || scOwner.Username != "" {
			b.SoundCloud = &deckShareSoundCloud{
				UserID:   scOwner.UserID,
				Username: scOwner.Username,
				ClientID: scOwner.ClientID,
				Secret:   scOwner.Secret,
				Token:    scOwner.Token,
			}
			sum.Copied = append(sum.Copied, "soundcloud")
			if hasOAuthUser {
				b.Skipped = append(b.Skipped, "soundcloud oauth token (single-use rotating refresh token)")
			}
		} else if scOwner.ClientID != "" || scOwner.Secret != "" {
			b.SoundCloud = &deckShareSoundCloud{
				ClientID: scOwner.ClientID,
				Secret:   scOwner.Secret,
				AppOnly:  true,
			}
			sum.Copied = append(sum.Copied, deckShareSoundCloudAppCopied)
		}
	}

	// 6. Services that cannot be shared safely
	if s.beatport != nil && s.beatport.Ready() {
		b.Skipped = append(b.Skipped, "beatport (single-use rotating refresh token)")
	}
	if s.tidal != nil && s.tidal.hasRealAuth() {
		b.Skipped = append(b.Skipped, "tidal (single-use rotating refresh token)")
	}

	// 7. WebDAV and NAS servers (nas.json)
	s.uiMu.Lock()
	ui := s.loadUI()
	nf, nasErr := s.readNASFileLocked()
	s.uiMu.Unlock()
	if nasErr == nil {
		wdOn := serversOn(kindWebDAV, ui, nf)
		nasOn := serversOn(kindNAS, ui, nf)
		var srv deckShareServers
		hasSrv := false
		if slotNamed(nf.NASConfig) && nasConfigReady(nf.NASConfig) {
			includeSlot := true
			if k, ok := kindOfProvider(nf.Protocol); ok {
				includeSlot = (k == kindWebDAV && wdOn) || (k == kindNAS && nasOn)
			}
			if includeSlot {
				cfgCopy := nf.NASConfig
				srv.Slot = &cfgCopy
				srv.Name = nf.Name
				hasSrv = true
				name := strings.TrimSpace(nf.Name)
				if name == "" {
					name = serverHost(nf.URL)
				}
				if nf.Protocol == webdavScope {
					sum.WebDAV = append(sum.WebDAV, name)
				} else {
					sum.NAS = append(sum.NAS, name)
				}
			}
		}
		if wdOn {
			for _, v := range nf.WebDAV {
				cfg := providers.NASConfig{Protocol: "webdav", URL: v.URL, Username: v.Username, Password: v.Password, Enabled: v.Enabled}
				if nasConfigReady(cfg) {
					srv.WebDAV = append(srv.WebDAV, v)
					hasSrv = true
					name := strings.TrimSpace(v.Name)
					if name == "" {
						name = serverHost(v.URL)
					}
					sum.WebDAV = append(sum.WebDAV, name)
				}
			}
		}
		if nasOn {
			for _, v := range nf.SMB {
				cfg := providers.NASConfig{Protocol: "smb", URL: v.URL, Username: v.Username, Password: v.Password, Enabled: v.Enabled}
				if nasConfigReady(cfg) {
					srv.SMB = append(srv.SMB, v)
					hasSrv = true
					name := strings.TrimSpace(v.Name)
					if name == "" {
						name = serverHost(v.URL)
					}
					sum.NAS = append(sum.NAS, name)
				}
			}
		}
		if hasSrv {
			b.Servers = &srv
			b.WebDAVOn = &wdOn
			b.NASOn = &nasOn
		}
	}

	sum.Skipped = slices.Clone(b.Skipped)
	return b, sum, nil
}

// ---- Source endpoints on Deck A ----

func (s *Server) handlePeerDeckShareChallenge(w http.ResponseWriter, r *http.Request) {
	if !s.isVerifiedLinkPeer(r) {
		fail(w, http.StatusForbidden, errors.New("verified EngineX Link peers only"))
		return
	}
	if s.isAuthLocked(r) {
		fail(w, http.StatusTooManyRequests, errAuthLocked)
		return
	}
	peer := copyRemoteIP(r)
	if peer == "" {
		fail(w, http.StatusBadRequest, errors.New("unknown peer address"))
		return
	}

	var in struct {
		ClientPub   string `json:"clientPub"`
		ClientNonce string `json:"clientNonce"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, errors.New("invalid deck share challenge"))
		return
	}
	if !isHexString(in.ClientNonce, 64) {
		fail(w, http.StatusBadRequest, errors.New("invalid challenge nonce"))
		return
	}
	clientNonce, err := hex.DecodeString(in.ClientNonce)
	if err != nil || len(clientNonce) != 32 {
		fail(w, http.StatusBadRequest, errors.New("invalid challenge nonce"))
		return
	}
	clientPubBytes, err := base64.StdEncoding.DecodeString(in.ClientPub)
	if err != nil || len(clientPubBytes) != 32 {
		fail(w, http.StatusBadRequest, errors.New("invalid peer key"))
		return
	}
	clientPub, err := ecdh.X25519().NewPublicKey(clientPubBytes)
	if err != nil {
		fail(w, http.StatusBadRequest, errors.New("invalid peer key"))
		return
	}

	serverPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("key exchange unavailable"))
		return
	}
	shared, err := serverPriv.ECDH(clientPub)
	if err != nil {
		fail(w, http.StatusBadRequest, errors.New("invalid peer key"))
		return
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("challenge unavailable"))
		return
	}
	var serverNonce [32]byte
	if _, err := rand.Read(serverNonce[:]); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("challenge unavailable"))
		return
	}
	challengeID := hex.EncodeToString(idBytes[:])
	now := time.Now()
	ch := deckShareChallenge{
		ID:           challengeID,
		Peer:         peer,
		SharedSecret: shared,
		ClientPub:    clientPubBytes,
		ServerPub:    serverPriv.PublicKey().Bytes(),
		ClientNonce:  clientNonce,
		ServerNonce:  serverNonce[:],
		CreatedAt:    now,
		Expires:      now.Add(deckShareChallengeTTL),
	}

	s.shareMu.Lock()
	if s.shareChallenges == nil {
		s.shareChallenges = map[string]deckShareChallenge{}
	}
	peerCount := 0
	oldestPeerID := ""
	var oldestPeerTime time.Time
	for id, existing := range s.shareChallenges {
		if now.After(existing.Expires) {
			delete(s.shareChallenges, id)
			continue
		}
		if existing.Peer == peer {
			peerCount++
			if oldestPeerID == "" || existing.CreatedAt.Before(oldestPeerTime) {
				oldestPeerID = id
				oldestPeerTime = existing.CreatedAt
			}
		}
	}
	if peerCount >= deckShareMaxChallengesPerIP && oldestPeerID != "" {
		delete(s.shareChallenges, oldestPeerID)
	}
	if len(s.shareChallenges) >= deckShareMaxChallenges {
		s.shareMu.Unlock()
		fail(w, http.StatusConflict, errors.New("another deck share request is pending"))
		return
	}
	s.shareChallenges[challengeID] = ch
	s.shareMu.Unlock()

	respond(w, map[string]any{
		"challengeId": challengeID,
		"serverPub":   base64.StdEncoding.EncodeToString(ch.ServerPub),
		"serverNonce": hex.EncodeToString(ch.ServerNonce),
		"board":       s.board,
	})
}

func (s *Server) handlePeerDeckShareRequest(w http.ResponseWriter, r *http.Request) {
	if !s.isVerifiedLinkPeer(r) {
		fail(w, http.StatusForbidden, errors.New("verified EngineX Link peers only"))
		return
	}
	var in struct {
		ChallengeID string `json:"challengeId"`
		Token       string `json:"token"`
		ClientProof string `json:"clientProof"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, errors.New("invalid deck share request"))
		return
	}
	if !isHexString(in.ChallengeID, 32) {
		fail(w, http.StatusBadRequest, errors.New("invalid deck share challenge"))
		return
	}
	if !isHexString(in.Token, 32) {
		fail(w, http.StatusBadRequest, errors.New("invalid transfer token"))
		return
	}
	if !isHexString(in.ClientProof, 64) {
		fail(w, http.StatusBadRequest, errors.New("invalid peer authentication"))
		return
	}
	gotClientProof, err := hex.DecodeString(in.ClientProof)
	if err != nil || len(gotClientProof) != 32 {
		fail(w, http.StatusBadRequest, errors.New("invalid peer authentication"))
		return
	}

	peer := copyRemoteIP(r)
	if peer == "" {
		fail(w, http.StatusBadRequest, errors.New("unknown peer address"))
		return
	}

	now := time.Now()
	s.shareMu.Lock()
	ch, ok := s.shareChallenges[in.ChallengeID]
	if ok && ch.Peer == peer && !now.After(ch.Expires) {
		delete(s.shareChallenges, in.ChallengeID)
	} else {
		ok = false
	}
	s.shareMu.Unlock()
	if !ok {
		fail(w, http.StatusUnauthorized, errors.New("invalid or expired deck share challenge"))
		return
	}
	defer clear(ch.SharedSecret)

	if s.isAuthLocked(r) {
		fail(w, http.StatusTooManyRequests, errAuthLocked)
		return
	}

	keys, err := deriveDeckShareKeys(normalizeAccessCode(s.cfg.AccessToken), ch.SharedSecret, ch.ID, ch.ClientPub, ch.ServerPub, ch.ClientNonce, ch.ServerNonce)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("deck share authentication failed"))
		return
	}
	wantClientProof := keys.clientProof(in.Token)
	authOK, locked := s.tryAuthCheck(r, func() bool {
		return subtle.ConstantTimeCompare(gotClientProof, wantClientProof) == 1
	})
	if locked {
		fail(w, http.StatusTooManyRequests, errAuthLocked)
		return
	}
	if !authOK {
		fail(w, http.StatusUnauthorized, errors.New("invalid access code"))
		return
	}

	bundle, _, err := s.exportDeckShareBundle()
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not prepare login bundle"))
		return
	}
	plain, err := json.Marshal(bundle)
	if err != nil || len(plain) > deckShareMaxBundle {
		fail(w, http.StatusInternalServerError, errors.New("could not encode login bundle"))
		return
	}
	block, err := aes.NewCipher(keys.bundleEncKey)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not encrypt login bundle"))
		return
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not encrypt login bundle"))
		return
	}
	aeadNonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(aeadNonce); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not encrypt login bundle"))
		return
	}
	ciphertext := gcm.Seal(nil, aeadNonce, plain, keys.bundleAAD(in.Token))
	bearer := keys.transferBearer(in.Token)
	serverProof := hex.EncodeToString(keys.serverProof(in.Token))

	now = time.Now()
	s.shareMu.Lock()
	if s.shareGrants == nil {
		s.shareGrants = map[string]deckShareGrant{}
	}
	for tok, g := range s.shareGrants {
		if now.After(g.Expires) {
			delete(s.shareGrants, tok)
		}
	}
	if len(s.shareGrants) >= deckShareMaxGrants {
		s.shareMu.Unlock()
		fail(w, http.StatusConflict, errors.New("another deck share transfer is pending"))
		return
	}
	s.shareGrants[bearer] = deckShareGrant{
		Bearer:     bearer,
		Peer:       peer,
		Expires:    now.Add(deckShareGrantTTL),
		Nonce:      aeadNonce,
		Ciphertext: ciphertext,
	}
	s.shareMu.Unlock()
	respond(w, map[string]any{"ok": true, "serverProof": serverProof})
}

func (s *Server) handlePeerDeckShareTransfer(w http.ResponseWriter, r *http.Request) {
	if !s.isVerifiedLinkPeer(r) {
		fail(w, http.StatusForbidden, errors.New("verified EngineX Link peers only"))
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "DeckShare ")
	peer := copyRemoteIP(r)
	now := time.Now()

	s.shareMu.Lock()
	var matched *deckShareGrant
	for tok, g := range s.shareGrants {
		if now.After(g.Expires) {
			delete(s.shareGrants, tok)
			continue
		}
		if g.Peer == peer && subtle.ConstantTimeCompare([]byte(token), []byte(g.Bearer)) == 1 {
			cp := g
			matched = &cp
			delete(s.shareGrants, tok) // single-use
			break
		}
	}
	s.shareMu.Unlock()

	if matched == nil {
		fail(w, http.StatusUnauthorized, errors.New("deck share transfer grant required"))
		return
	}
	respond(w, map[string]any{
		"version":    2,
		"nonce":      base64.StdEncoding.EncodeToString(matched.Nonce),
		"ciphertext": base64.StdEncoding.EncodeToString(matched.Ciphertext),
	})
}

// ---- Receiver endpoints & apply/undo on Deck B ----

func (s *Server) deckShareUndoPath() string {
	return filepath.Join(s.copyDir(), deckShareUndoFile)
}

func (s *Server) deckShareBundleFilePaths(b deckShareBundle) []string {
	var paths []string
	if s.cfg.StateDir != "" {
		if b.Deezer != nil {
			paths = append(paths, s.deezerOwnerPath())
		}
		if b.Netease != nil {
			paths = append(paths, filepath.Join(s.cfg.StateDir, "netease-owner.json"))
		}
		if b.Spotify != nil {
			paths = append(paths, s.spotifyClientPath(), filepath.Join(s.cfg.StateDir, "spotify-links.json"))
			if spPath := s.spotifyTokenFilePath(); spPath != "" && !slices.Contains(paths, spPath) {
				paths = append(paths, spPath)
			}
		}
		if b.AppleMusic != nil {
			paths = append(paths,
				filepath.Join(s.cfg.StateDir, "applemusic-owner.json"),
				filepath.Join(s.cfg.StateDir, "applemusic-owner.json.forgot"),
				s.appleMusicHelperPath(),
			)
		}
		if b.SoundCloud != nil {
			paths = append(paths, s.soundCloudOwnerPath())
			if !isSoundCloudAppOnly(b.SoundCloud) {
				paths = append(paths, filepath.Join(s.cfg.StateDir, "soundcloud-token.json"))
			}
			if s.cfg.BPM != nil && s.cfg.BPM.ConfigPath != "" {
				paths = append(paths, s.cfg.BPM.ConfigPath)
			}
		}
	}
	if b.Servers != nil {
		paths = append(paths, s.nasConfigPath())
	}
	return paths
}

func (s *Server) validateDeckShareBundle(b deckShareBundle) error {
	if b.Version != 1 {
		return errors.New("unsupported deck share bundle version")
	}
	if b.Deezer != nil && b.Deezer.UserID == "" && b.Deezer.ARL == "" {
		return errors.New("invalid deezer login in bundle")
	}
	if b.Netease != nil && (b.Netease.Cookie == "" || b.Netease.UserID <= 0) {
		return errors.New("invalid netease login in bundle")
	}
	if b.Spotify != nil {
		if b.Spotify.ClientID != "" && !spotifyClientIDRe.MatchString(b.Spotify.ClientID) {
			return errors.New("invalid spotify client ID in bundle")
		}
		if b.Spotify.Token != nil && b.Spotify.Token.AccessToken == "" && b.Spotify.Token.RefreshToken == "" {
			return errors.New("invalid spotify token in bundle")
		}
		if len(b.Spotify.Links) > 0 && !json.Valid(b.Spotify.Links) {
			return errors.New("invalid spotify links in bundle")
		}
	}
	if b.AppleMusic != nil {
		if b.AppleMusic.Owner != nil {
			sf := strings.ToLower(strings.TrimSpace(b.AppleMusic.Owner.Storefront))
			if sf != "" && (len(sf) != 2 || sf[0] < 'a' || sf[0] > 'z' || sf[1] < 'a' || sf[1] > 'z') {
				return errors.New("invalid apple music storefront in bundle")
			}
			if b.AppleMusic.Owner.UserToken == "" && len(b.AppleMusic.Owner.Links) == 0 {
				return errors.New("invalid apple music owner in bundle")
			}
		}
		if b.AppleMusic.Helper != nil {
			if !validAppleMusicHelperURL(b.AppleMusic.Helper.URL) || !validAppleMusicHelperURL(b.AppleMusic.Helper.LoginURL) {
				return errors.New("invalid apple music helper URL in bundle")
			}
		}
	}
	if b.SoundCloud != nil {
		if b.SoundCloud.AppOnly {
			if b.SoundCloud.UserID != 0 || b.SoundCloud.Username != "" || b.SoundCloud.Token != "" || (b.SoundCloud.ClientID == "" && b.SoundCloud.Secret == "") {
				return errors.New("invalid soundcloud app settings in bundle")
			}
		} else if b.SoundCloud.UserID == 0 && b.SoundCloud.Username == "" && b.SoundCloud.Token == "" && b.SoundCloud.ClientID == "" && b.SoundCloud.Secret == "" {
			return errors.New("invalid soundcloud login in bundle")
		}
	}
	if b.Servers != nil {
		if b.Servers.Slot != nil && b.Servers.Slot.URL != "" {
			p := strings.ToLower(strings.TrimSpace(b.Servers.Slot.Protocol))
			if !isNASProvider(p) || validateNASURL(b.Servers.Slot.URL) != nil {
				return errors.New("invalid slot server URL in bundle")
			}
		}
		for _, v := range b.Servers.WebDAV {
			if validServerURL(kindWebDAV, v.URL) != nil {
				return errors.New("invalid WebDAV server URL in bundle")
			}
		}
		for _, v := range b.Servers.SMB {
			if validServerURL(kindNAS, v.URL) != nil {
				return errors.New("invalid NAS server URL in bundle")
			}
		}
	}
	return nil
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func digestCopyFile(path string) (copyFileDigest, error) {
	snap, err := snapshotCopyFile(path)
	if err != nil {
		return copyFileDigest{}, err
	}
	if !snap.Present {
		return copyFileDigest{Present: false}, nil
	}
	return copyFileDigest{Present: true, SHA256: sha256HexBytes(snap.Bytes)}, nil
}

func snapshotDeckSharePaths(paths []string) (map[string]copyFileSnapshot, error) {
	snaps := map[string]copyFileSnapshot{}
	for _, p := range paths {
		snap, err := snapshotCopyFile(p)
		if err != nil {
			return nil, err
		}
		snaps[p] = snap
	}
	return snaps, nil
}

func restoreDeckSharePaths(snaps map[string]copyFileSnapshot) error {
	var errs []error
	for p, snap := range snaps {
		if err := restoreCopyFile(p, snap); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Server) readDeckShareUndo() (deckShareUndo, bool) {
	var u deckShareUndo
	b, err := os.ReadFile(s.deckShareUndoPath())
	if err != nil || json.Unmarshal(b, &u) != nil {
		return deckShareUndo{}, false
	}
	if !u.Pending && len(u.Files) == 0 && !u.UI.Changed {
		return deckShareUndo{}, false
	}
	return u, true
}

// copyOperationInFlightLocked reports whether a #205 settings copy or undo is active.
// Caller holds s.copyMu.
func (s *Server) copyOperationInFlightLocked() bool {
	var op copyRecord
	if err := s.readCopyJSON("operation.json", &op); err != nil {
		return false
	}
	_ = s.expireCopy(&op)
	switch op.Phase {
	case "restart", "undo-restart", "restore", "load", "usb-load":
		return true
	default:
		return false
	}
}

func (s *Server) deckShareStatus(w http.ResponseWriter, r *http.Request) {
	s.probeDeckSharePeers()
	var lastCopy *deckShareSummary
	hasUndo := false
	if u, ok := s.readDeckShareUndo(); ok {
		hasUndo = true
		cp := u.LastCopy
		lastCopy = &cp
	}
	respond(w, map[string]any{
		"peers":    s.sharePeers(),
		"undo":     hasUndo,
		"lastCopy": lastCopy,
	})
}

func (s *Server) deckShareControl(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" && origin != "null" {
		u, err := url.Parse(origin)
		if err != nil || u.Host != r.Host {
			fail(w, http.StatusForbidden, errors.New("same-origin request required"))
			return
		}
	}
	var in struct {
		Action string `json:"action"`
		Peer   string `json:"peer"`
		Code   string `json:"code"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, errors.New("invalid deck share request"))
		return
	}
	switch in.Action {
	case "pull":
		summary, status, hasUndo, err := s.pullDeckShare(in.Peer, in.Code)
		if err != nil {
			fail(w, status, err)
			return
		}
		respond(w, map[string]any{"ok": true, "summary": summary, "undo": hasUndo})
	case "undo":
		if err := s.undoDeckShare(); err != nil {
			fail(w, http.StatusConflict, err)
			return
		}
		respond(w, map[string]any{"ok": true, "restored": true, "undo": false})
	default:
		fail(w, http.StatusBadRequest, errors.New("unknown deck share action"))
	}
}

func deckShareRequestError(status int) error {
	switch status {
	case http.StatusUnauthorized:
		return errors.New("invalid access code")
	case http.StatusTooManyRequests:
		return errAuthLocked
	case http.StatusForbidden:
		return errors.New("source deck refused peer request")
	case http.StatusConflict:
		return errors.New("another deck share transfer is pending")
	case http.StatusBadRequest:
		return errors.New("invalid deck share request")
	default:
		return fmt.Errorf("source deck refused code (%d)", status)
	}
}

func (s *Server) pullDeckShare(peer, code string) (deckShareSummary, int, bool, error) {
	peer = strings.TrimSpace(peer)
	peers := s.sharePeers()
	if peer == "" && len(peers) == 1 {
		peer = peers[0]
	}
	if peer == "" || !slices.Contains(peers, peer) || !s.isLocalSubnetIP(peer) {
		return deckShareSummary{}, http.StatusBadRequest, false, errors.New("select a discovered EngineX peer deck")
	}
	normCode := normalizeAccessCode(code)
	if normCode == "" {
		return deckShareSummary{}, http.StatusBadRequest, false, errors.New("enter the other deck's access code")
	}

	clientPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("key exchange unavailable")
	}
	var clientNonce [32]byte
	if _, err := rand.Read(clientNonce[:]); err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("key exchange unavailable")
	}

	peerClient := s.peerHTTPClient(8 * time.Second)
	chReqBody, _ := json.Marshal(map[string]string{
		"clientPub":   base64.StdEncoding.EncodeToString(clientPriv.PublicKey().Bytes()),
		"clientNonce": hex.EncodeToString(clientNonce[:]),
	})
	chResp, err := peerClient.Post(s.sharePeerURL(peer, "/peer/deck-share/challenge"), "application/json", bytes.NewReader(chReqBody))
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("could not reach source deck")
	}
	defer chResp.Body.Close()
	if chResp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(chResp.Body, 4096))
		return deckShareSummary{}, chResp.StatusCode, false, deckShareRequestError(chResp.StatusCode)
	}
	var chWire struct {
		ChallengeID string `json:"challengeId"`
		ServerPub   string `json:"serverPub"`
		ServerNonce string `json:"serverNonce"`
		Board       string `json:"board"`
	}
	if err := json.NewDecoder(io.LimitReader(chResp.Body, 16<<10)).Decode(&chWire); err != nil ||
		!isHexString(chWire.ChallengeID, 32) || !isHexString(chWire.ServerNonce, 64) {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share challenge from peer")
	}
	serverPubBytes, err := base64.StdEncoding.DecodeString(chWire.ServerPub)
	if err != nil || len(serverPubBytes) != 32 {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share challenge from peer")
	}
	serverNonce, err := hex.DecodeString(chWire.ServerNonce)
	if err != nil || len(serverNonce) != 32 {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share challenge from peer")
	}
	serverPub, err := ecdh.X25519().NewPublicKey(serverPubBytes)
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share challenge from peer")
	}
	shared, err := clientPriv.ECDH(serverPub)
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share challenge from peer")
	}
	defer clear(shared)

	keys, err := deriveDeckShareKeys(normCode, shared, chWire.ChallengeID, clientPriv.PublicKey().Bytes(), serverPubBytes, clientNonce[:], serverNonce)
	if err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("key derivation failed")
	}

	var tokenNonce [16]byte
	if _, err := rand.Read(tokenNonce[:]); err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("token generation failed")
	}
	token := hex.EncodeToString(tokenNonce[:])

	reqBody, _ := json.Marshal(map[string]string{
		"challengeId": chWire.ChallengeID,
		"token":       token,
		"clientProof": hex.EncodeToString(keys.clientProof(token)),
	})
	reqResp, err := peerClient.Post(s.sharePeerURL(peer, "/peer/deck-share/request"), "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("could not reach source deck")
	}
	defer reqResp.Body.Close()
	if reqResp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(reqResp.Body, 4096))
		return deckShareSummary{}, reqResp.StatusCode, false, deckShareRequestError(reqResp.StatusCode)
	}
	var reqWire struct {
		OK          bool   `json:"ok"`
		ServerProof string `json:"serverProof"`
	}
	if err := json.NewDecoder(io.LimitReader(reqResp.Body, 16<<10)).Decode(&reqWire); err != nil || !reqWire.OK || !isHexString(reqWire.ServerProof, 64) {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("source deck authentication failed")
	}
	gotServerProof, err := hex.DecodeString(reqWire.ServerProof)
	if err != nil || subtle.ConstantTimeCompare(gotServerProof, keys.serverProof(token)) != 1 {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("source deck authentication failed")
	}

	tReq, err := http.NewRequest(http.MethodGet, s.sharePeerURL(peer, "/peer/deck-share/transfer"), nil)
	if err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("transfer request invalid")
	}
	tReq.Header.Set("Authorization", "DeckShare "+keys.transferBearer(token))
	tResp, err := peerClient.Do(tReq)
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("could not fetch shared logins from source deck")
	}
	defer tResp.Body.Close()
	if tResp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(tResp.Body, 4096))
		return deckShareSummary{}, tResp.StatusCode, false, fmt.Errorf("deck share transfer refused (%d)", tResp.StatusCode)
	}

	var env struct {
		Version    int    `json:"version"`
		Nonce      string `json:"nonce"`
		Ciphertext string `json:"ciphertext"`
	}
	envDec := json.NewDecoder(io.LimitReader(tResp.Body, deckShareMaxEncryptedPayload+1))
	envDec.DisallowUnknownFields()
	if err := envDec.Decode(&env); err != nil || envDec.Decode(new(any)) != io.EOF || env.Version != 2 {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share bundle from peer")
	}
	aeadNonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share bundle from peer")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share bundle from peer")
	}
	block, err := aes.NewCipher(keys.bundleEncKey)
	if err != nil {
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not decrypt login bundle")
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil || len(aeadNonce) != gcm.NonceSize() {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share bundle from peer")
	}
	plain, err := gcm.Open(nil, aeadNonce, ciphertext, keys.bundleAAD(token))
	if err != nil || len(plain) > deckShareMaxBundle {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("source deck authentication failed")
	}

	var bundle deckShareBundle
	dec := json.NewDecoder(bytes.NewReader(plain))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&bundle); err != nil || dec.Decode(new(any)) != io.EOF {
		return deckShareSummary{}, http.StatusBadGateway, false, errors.New("invalid deck share bundle from peer")
	}
	if err := s.validateDeckShareBundle(bundle); err != nil {
		return deckShareSummary{}, http.StatusBadGateway, false, err
	}

	s.shareApplyMu.Lock()
	defer s.shareApplyMu.Unlock()

	s.copyMu.Lock()
	if s.copyOperationInFlightLocked() {
		s.copyMu.Unlock()
		return deckShareSummary{}, http.StatusConflict, false, errors.New("a settings copy is currently in progress")
	}

	targetPaths := s.deckShareBundleFilePaths(bundle)
	settingsPath := filepath.Join(s.uiDir(), "settings.conf")

	s.uiMu.Lock()
	snaps, err := snapshotDeckSharePaths(targetPaths)
	var settingsSnap copyFileSnapshot
	if err == nil {
		settingsSnap, err = snapshotCopyFile(settingsPath)
	}
	var oldNAS nasFile
	if err == nil {
		oldNAS, err = s.readNASFileLocked()
	}
	s.uiMu.Unlock()
	if err != nil {
		s.copyMu.Unlock()
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not snapshot local state")
	}

	// Persist the undo journal BEFORE the first mutation so any interruption leaves a valid undo.
	if err := os.MkdirAll(s.copyDir(), 0o700); err != nil {
		s.copyMu.Unlock()
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not save undo journal")
	}
	initialUndo := deckShareUndo{
		Pending: true,
		Files:   snaps,
		UI:      deckShareUIUndo{SettingsBefore: settingsSnap},
	}
	initialPayload, err := json.Marshal(initialUndo)
	if err != nil {
		s.copyMu.Unlock()
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not encode undo journal")
	}
	if err := restoreCopyFile(s.deckShareUndoPath(), copyFileSnapshot{Present: true, Mode: 0o600, Bytes: initialPayload}); err != nil {
		s.copyMu.Unlock()
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not save undo journal")
	}

	rollbackOnErr := func() {
		s.uiMu.Lock()
		rbErr1 := restoreDeckSharePaths(snaps)
		rbErr2 := restoreCopyFile(settingsPath, settingsSnap)
		s.uiMu.Unlock()
		if rbErr1 == nil && rbErr2 == nil {
			_ = os.Remove(s.deckShareUndoPath())
		}
	}

	summary, uiUndo, touchedPaths, err := s.applyDeckShareBundle(peer, bundle, settingsSnap)
	if err != nil {
		rollbackOnErr()
		s.copyMu.Unlock()
		s.reloadAfterDeckShare(oldNAS, nil)
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not apply copied logins")
	}

	hasUndo := len(touchedPaths) > 0 || uiUndo.Changed
	if !hasUndo {
		_ = os.Remove(s.deckShareUndoPath())
		s.copyMu.Unlock()
		return summary, http.StatusOK, false, nil
	}

	finalSnaps := make(map[string]copyFileSnapshot, len(touchedPaths))
	appliedFiles := make(map[string]copyFileDigest, len(touchedPaths))
	s.uiMu.Lock()
	for _, p := range touchedPaths {
		if snap, ok := snaps[p]; ok {
			finalSnaps[p] = snap
		}
		dig, derr := digestCopyFile(p)
		if derr != nil {
			s.uiMu.Unlock()
			rollbackOnErr()
			s.copyMu.Unlock()
			s.reloadAfterDeckShare(oldNAS, nil)
			return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not record undo digests")
		}
		appliedFiles[p] = dig
	}
	if uiUndo.Changed {
		curSettings, serr := snapshotCopyFile(settingsPath)
		if serr != nil {
			s.uiMu.Unlock()
			rollbackOnErr()
			s.copyMu.Unlock()
			s.reloadAfterDeckShare(oldNAS, nil)
			return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not record undo settings digest")
		}
		if curSettings.Present {
			uiUndo.SettingsAfterSHA = sha256HexBytes(curSettings.Bytes)
		}
		afterUI := s.loadUI()
		uiUndo.AfterPrefsHash = deckSharePrefsHash(afterUI)
		uiUndo.AfterSources = slices.Clone(afterUI.Sources)
		uiUndo.AfterCopyMarker = s.currentCopyMarkerLocked()
	}
	s.uiMu.Unlock()

	finalUndo := deckShareUndo{
		Pending:      false,
		Files:        finalSnaps,
		AppliedFiles: appliedFiles,
		UI:           uiUndo,
		LastCopy:     summary,
	}
	undoPayload, err := json.Marshal(finalUndo)
	if err != nil {
		rollbackOnErr()
		s.copyMu.Unlock()
		s.reloadAfterDeckShare(oldNAS, nil)
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not encode undo journal")
	}
	if err := restoreCopyFile(s.deckShareUndoPath(), copyFileSnapshot{Present: true, Mode: 0o600, Bytes: undoPayload}); err != nil {
		rollbackOnErr()
		s.copyMu.Unlock()
		s.reloadAfterDeckShare(oldNAS, nil)
		return deckShareSummary{}, http.StatusInternalServerError, false, errors.New("could not finalize undo journal")
	}
	s.copyMu.Unlock()

	var copiedProviders []string
	for _, svc := range summary.Copied {
		if slices.Contains(uiServices, svc) {
			copiedProviders = append(copiedProviders, svc)
		}
	}
	s.reloadAfterDeckShare(oldNAS, copiedProviders)
	return summary, http.StatusOK, true, nil
}

func (s *Server) applyDeckShareBundle(peer string, b deckShareBundle, settingsSnap copyFileSnapshot) (deckShareSummary, deckShareUIUndo, []string, error) {
	sum := deckShareSummary{
		Peer:    peer,
		Board:   b.Board,
		Copied:  []string{},
		Skipped: slices.Clone(b.Skipped),
	}
	uiUndo := deckShareUIUndo{SettingsBefore: settingsSnap}
	var touched []string
	markTouched := func(p string) {
		if p != "" && !slices.Contains(touched, p) {
			touched = append(touched, p)
		}
	}

	if s.cfg.StateDir != "" {
		if err := os.MkdirAll(s.cfg.StateDir, 0o700); err != nil {
			return sum, uiUndo, touched, err
		}
		if b.Deezer != nil {
			p := s.deezerOwnerPath()
			if err := providers.SaveJSON(p, deezerOwner{UserID: b.Deezer.UserID, ARL: b.Deezer.ARL}); err != nil {
				return sum, uiUndo, touched, err
			}
			markTouched(p)
			sum.Copied = append(sum.Copied, "deezer")
		}
		if b.Netease != nil {
			p := filepath.Join(s.cfg.StateDir, "netease-owner.json")
			if err := providers.SaveJSON(p, struct {
				Cookie string
				UserID int64
			}{b.Netease.Cookie, b.Netease.UserID}); err != nil {
				return sum, uiUndo, touched, err
			}
			markTouched(p)
			sum.Copied = append(sum.Copied, "netease")
		}
		if b.Spotify != nil {
			if b.Spotify.ClientID != "" {
				p := s.spotifyClientPath()
				if err := restoreCopyFile(p, copyFileSnapshot{Present: true, Mode: 0o600, Bytes: []byte(b.Spotify.ClientID + "\n")}); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(p)
			} else if b.Spotify.Token != nil && b.Spotify.Token.ClientID == providers.SpotifyBuiltinClientID {
				p := s.spotifyClientPath()
				if _, err := os.Stat(p); err == nil {
					_ = os.Remove(p)
					markTouched(p)
				}
			}
			if b.Spotify.Token != nil {
				if p := s.spotifyTokenFilePath(); p != "" {
					if err := providers.SaveJSON(p, b.Spotify.Token); err != nil {
						return sum, uiUndo, touched, err
					}
					markTouched(p)
				}
			}
			if len(b.Spotify.Links) > 0 {
				p := filepath.Join(s.cfg.StateDir, "spotify-links.json")
				if err := restoreCopyFile(p, copyFileSnapshot{Present: true, Mode: 0o600, Bytes: b.Spotify.Links}); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(p)
			}
			sum.Copied = append(sum.Copied, "spotify")
		}
		if b.AppleMusic != nil {
			forgotPath := filepath.Join(s.cfg.StateDir, "applemusic-owner.json.forgot")
			if _, err := os.Stat(forgotPath); err == nil {
				_ = os.Remove(forgotPath)
				markTouched(forgotPath)
			}
			if b.AppleMusic.Owner != nil {
				p := filepath.Join(s.cfg.StateDir, "applemusic-owner.json")
				if err := providers.SaveJSON(p, b.AppleMusic.Owner); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(p)
			}
			if b.AppleMusic.Helper != nil {
				cfg := appleMusicHelperSettings{
					AppleMusicHelperConfig: b.AppleMusic.Helper.AppleMusicHelperConfig,
					TokenCleared:           b.AppleMusic.Helper.TokenCleared,
				}
				p := s.appleMusicHelperPath()
				if err := providers.SaveJSON(p, cfg); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(p)
			}
			sum.Copied = append(sum.Copied, "applemusic")
		}
		if b.SoundCloud != nil {
			ownerPath := s.soundCloudOwnerPath()
			if isSoundCloudAppOnly(b.SoundCloud) {
				var curOwner soundCloudOwner
				if raw, err := os.ReadFile(ownerPath); err == nil {
					_ = json.Unmarshal(raw, &curOwner)
				}
				if b.SoundCloud.ClientID != "" {
					curOwner.ClientID = b.SoundCloud.ClientID
				}
				if b.SoundCloud.Secret != "" {
					curOwner.Secret = b.SoundCloud.Secret
				}
				if err := providers.SaveJSON(ownerPath, curOwner); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(ownerPath)
				if s.cfg.BPM != nil {
					if err := s.cfg.BPM.UpdateConfig(func(keys *providers.BPMConfig) {
						if b.SoundCloud.ClientID != "" {
							keys.SoundCloudClientID = b.SoundCloud.ClientID
						}
						if b.SoundCloud.Secret != "" {
							keys.SoundCloudSecret = b.SoundCloud.Secret
						}
					}); err != nil {
						return sum, uiUndo, touched, err
					}
					if s.cfg.BPM.ConfigPath != "" {
						markTouched(s.cfg.BPM.ConfigPath)
					}
				}
				sum.Copied = append(sum.Copied, deckShareSoundCloudAppCopied)
			} else {
				if err := providers.SaveJSON(ownerPath, soundCloudOwner{
					UserID:   b.SoundCloud.UserID,
					Username: b.SoundCloud.Username,
					ClientID: b.SoundCloud.ClientID,
					Secret:   b.SoundCloud.Secret,
					Token:    b.SoundCloud.Token,
				}); err != nil {
					return sum, uiUndo, touched, err
				}
				markTouched(ownerPath)
				tokPath := filepath.Join(s.cfg.StateDir, "soundcloud-token.json")
				if _, err := os.Stat(tokPath); err == nil {
					_ = os.Remove(tokPath)
					markTouched(tokPath)
				}
				if s.soundCloudAuth != nil {
					s.soundCloudAuth.Reload()
				}
				if s.cfg.BPM != nil {
					if err := s.cfg.BPM.UpdateConfig(func(keys *providers.BPMConfig) {
						keys.SoundCloudClientID = b.SoundCloud.ClientID
						keys.SoundCloudSecret = b.SoundCloud.Secret
						keys.SoundCloudToken = b.SoundCloud.Token
					}); err != nil {
						return sum, uiUndo, touched, err
					}
					if s.cfg.BPM.ConfigPath != "" {
						markTouched(s.cfg.BPM.ConfigPath)
					}
				}
				sum.Copied = append(sum.Copied, "soundcloud")
			}
		}
	}

	s.uiMu.Lock()
	defer s.uiMu.Unlock()
	if b.Servers != nil {
		oldNAS, err := s.readNASFileLocked()
		if err != nil {
			return sum, uiUndo, touched, err
		}
		f := oldNAS
		nasChanged := false
		mergeList := func(k serverKind, incoming []savedServer, outNames *[]string) {
			dst := f.list(k)
			for _, srv := range incoming {
				name := strings.TrimSpace(srv.Name)
				if name == "" {
					name = serverHost(srv.URL)
				}
				root := serverRoot(k, srv.URL)
				saved := false
				if f.Protocol == k.protocol && serverRoot(k, f.URL) == root {
					f.Username, f.Password, f.Enabled = srv.Username, srv.Password, true
					if srv.Name != "" {
						f.Name = srv.Name
					}
					saved = true
				} else if idx := slices.IndexFunc(*dst, func(cur savedServer) bool { return serverRoot(k, cur.URL) == root }); idx >= 0 {
					(*dst)[idx].Name, (*dst)[idx].URL, (*dst)[idx].Username, (*dst)[idx].Password, (*dst)[idx].Enabled = srv.Name, srv.URL, srv.Username, srv.Password, true
					saved = true
				} else if len(serverEntries(k, f)) < maxServers {
					srv.ID = newServerID()
					srv.Enabled = true
					*dst = append(*dst, srv)
					saved = true
				} else {
					sum.Skipped = append(sum.Skipped, fmt.Sprintf("%s (%s server limit reached)", name, k.scope))
				}
				if saved {
					nasChanged = true
					*outNames = append(*outNames, name)
				}
			}
		}
		if b.Servers.Slot != nil {
			slotCfg := *b.Servers.Slot
			slotCfg.Enabled = true
			name := strings.TrimSpace(b.Servers.Name)
			if name == "" {
				name = serverHost(slotCfg.URL)
			}
			if !slotNamed(f.NASConfig) || nasTarget(f.NASConfig) == nasTarget(slotCfg) {
				f.NASConfig = slotCfg
				f.Name = b.Servers.Name
				nasChanged = true
				if slotCfg.Protocol == webdavScope {
					sum.WebDAV = append(sum.WebDAV, name)
				} else {
					sum.NAS = append(sum.NAS, name)
				}
			} else if k, ok := kindOfProvider(slotCfg.Protocol); ok {
				out := &sum.NAS
				if k == kindWebDAV {
					out = &sum.WebDAV
				}
				mergeList(k, []savedServer{{Name: b.Servers.Name, URL: slotCfg.URL, Username: slotCfg.Username, Password: slotCfg.Password, Enabled: true}}, out)
			} else {
				// Leave B's occupied slot intact; a legacy Plex/Subsonic slot cannot share the list.
				sum.Skipped = append(sum.Skipped, fmt.Sprintf("%s (%s slot already occupied)", name, slotCfg.Protocol))
			}
		}
		mergeList(kindWebDAV, b.Servers.WebDAV, &sum.WebDAV)
		mergeList(kindNAS, b.Servers.SMB, &sum.NAS)

		if nasChanged {
			if err := s.saveNASFileLocked(&f); err != nil {
				return sum, uiUndo, touched, err
			}
			markTouched(s.nasConfigPath())
			s.resetNASIfMoved(oldNAS.NASConfig)
		}
	}

	ui := s.loadUI()
	uiChanged := false
	for _, svc := range sum.Copied {
		if slices.Contains(uiServices, svc) && !slices.Contains(ui.Sources, svc) {
			ui.Sources = append(ui.Sources, svc)
			uiUndo.AddedSources = append(uiUndo.AddedSources, svc)
			uiChanged = true
		}
	}
	if len(ui.Sources) > 1 {
		ordered := make([]string, 0, len(ui.Sources))
		for _, svc := range uiServices {
			if slices.Contains(ui.Sources, svc) {
				ordered = append(ordered, svc)
			}
		}
		if !slices.Equal(ordered, ui.Sources) {
			ui.Sources = ordered
			uiChanged = true
		}
	}
	if len(sum.WebDAV) > 0 && ui.WebDAVSwitch != "1" {
		uiUndo.WebDAVChanged = true
		uiUndo.PrevWebDAVSwitch = ui.WebDAVSwitch
		ui.WebDAVSwitch = "1"
		uiChanged = true
	}
	if len(sum.NAS) > 0 && ui.NASSwitch != "1" {
		uiUndo.NASChanged = true
		uiUndo.PrevNASSwitch = ui.NASSwitch
		ui.NASSwitch = "1"
		uiChanged = true
	}
	if uiChanged {
		if err := s.saveUI(ui); err != nil {
			return sum, uiUndo, touched, err
		}
		uiUndo.Changed = true
	}
	return sum, uiUndo, touched, nil
}

func (s *Server) undoDeckShare() error {
	s.shareApplyMu.Lock()
	defer s.shareApplyMu.Unlock()

	s.copyMu.Lock()
	defer s.copyMu.Unlock()
	if s.copyOperationInFlightLocked() {
		return errors.New("a settings copy is currently in progress")
	}

	undo, ok := s.readDeckShareUndo()
	if !ok {
		return errors.New("no copied logins to undo")
	}

	settingsPath := filepath.Join(s.uiDir(), "settings.conf")

	s.uiMu.Lock()
	if !undo.Pending {
		for p, want := range undo.AppliedFiles {
			got, err := digestCopyFile(p)
			if err != nil || got != want {
				s.uiMu.Unlock()
				return errors.New("local logins or servers changed after the copy; undo is unavailable")
			}
		}
	}
	oldNAS := s.loadNASFileLocked()

	if undo.UI.Changed {
		curSettings, serr := snapshotCopyFile(settingsPath)
		curUI := s.loadUI()
		exactMatch := !undo.Pending && serr == nil && curSettings.Present &&
			((undo.UI.SettingsAfterSHA != "" && sha256HexBytes(curSettings.Bytes) == undo.UI.SettingsAfterSHA) ||
				(undo.UI.AfterPrefsHash != "" && deckSharePrefsHash(curUI) == undo.UI.AfterPrefsHash &&
					slices.Equal(curUI.Sources, undo.UI.AfterSources) &&
					s.currentCopyMarkerLocked() == undo.UI.AfterCopyMarker))
		if exactMatch {
			if err := restoreCopyFile(settingsPath, undo.UI.SettingsBefore); err != nil {
				s.uiMu.Unlock()
				return err
			}
		} else {
			if len(undo.UI.AddedSources) > 0 {
				filtered := make([]string, 0, len(curUI.Sources))
				for _, svc := range curUI.Sources {
					if !slices.Contains(undo.UI.AddedSources, svc) {
						filtered = append(filtered, svc)
					}
				}
				curUI.Sources = filtered
				if slices.Contains(undo.UI.AddedSources, curUI.Scope) {
					curUI.Scope = ""
				}
			}
			if undo.UI.WebDAVChanged && curUI.WebDAVSwitch == "1" {
				curUI.WebDAVSwitch = undo.UI.PrevWebDAVSwitch
				if strings.HasPrefix(curUI.Scope, "webdav:") {
					curUI.Scope = ""
				}
			}
			if undo.UI.NASChanged && curUI.NASSwitch == "1" {
				curUI.NASSwitch = undo.UI.PrevNASSwitch
				if curUI.Scope == nasScope || strings.HasPrefix(curUI.Scope, "nas:") {
					curUI.Scope = ""
				}
			}
			if err := s.saveUI(curUI); err != nil {
				s.uiMu.Unlock()
				return err
			}
		}
	} else if undo.Pending {
		if err := restoreCopyFile(settingsPath, undo.UI.SettingsBefore); err != nil {
			s.uiMu.Unlock()
			return err
		}
	}

	if err := restoreDeckSharePaths(undo.Files); err != nil {
		s.uiMu.Unlock()
		return err
	}
	if err := os.Remove(s.deckShareUndoPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		s.uiMu.Unlock()
		return err
	}
	s.uiMu.Unlock()

	s.reloadAfterDeckShare(oldNAS, nil)
	return nil
}

func (s *Server) reloadAfterDeckShare(oldNAS nasFile, copiedProviders []string) {
	if s.appleMusic != nil {
		_ = s.appleMusic.Reload()
		s.loadAppleMusicHelper()
	}
	if s.soundCloudAuth != nil {
		s.soundCloudAuth.Reload()
	}

	// Reload live owner sessions cleanly.
	sharedSet := map[string]bool{"deezer": true, "netease": true, "spotify": true, "soundcloud": true, "applemusic": true}
	var toClose []interface{ Close() }
	s.mu.Lock()
	for id, sess := range s.sessions {
		if !sess.Guest && sharedSet[sess.Provider] {
			if p, ok := sess.p.(interface{ Close() }); ok {
				toClose = append(toClose, p)
			}
			delete(s.sessions, id)
		}
	}
	for _, prov := range copiedProviders {
		delete(s.ownerDeleted, prov)
	}
	s.mu.Unlock()
	for _, p := range toClose {
		p.Close()
	}

	if s.tidal != nil {
		_ = s.tidal.sources()
		s.tidal.browse.clear()
		s.tidal.searches.clear()
	}

	s.uiMu.Lock()
	nowNAS := s.loadNASFileLocked()
	s.forgetServersLocked(oldNAS, nowNAS)
	s.resetNASIfMoved(oldNAS.NASConfig)
	v := s.loadUI()
	s.applyShadowFlags(v)
	s.setPeerLocalTargets(s.localEnabledTargetHashesLocked(v, nowNAS))
	s.uiMu.Unlock()
	s.peerServers.dirty.Store(true)
	s.notifySharePeers()
}
