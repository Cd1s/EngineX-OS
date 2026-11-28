package webui

// Regression tests for the findings left after the second deck-share review
// (re-check of bedace2d). Every test here drives the deck through its HTTP routes
// and its files only, so the file also builds on bedace2d, where each fails.

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

const pePullBody = `{"action":"pull","peer":"127.0.0.1","code":"TEST-CODE"}`

type pePullResult struct {
	Summary deckShareSummary `json:"summary"`
	Undo    bool             `json:"undo"`
}

func pePull(t *testing.T, b *Server) (int, pePullResult, string) {
	t.Helper()
	w := copyTestRequest(b, http.MethodPost, "/v1/enginex/deck-share", pePullBody, "127.0.0.1:1234", "")
	var out pePullResult
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out, w.Body.String()
}

func peUndo(t *testing.T, b *Server) (int, []string, string) {
	t.Helper()
	w := copyTestRequest(b, http.MethodPost, "/v1/enginex/deck-share", `{"action":"undo"}`, "127.0.0.1:1234", "")
	var out struct {
		Kept []string `json:"kept"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out.Kept, w.Body.String()
}

func peUI(t *testing.T, s *Server) uiSettings {
	t.Helper()
	var st uiSettings
	w := copyTestRequest(s, http.MethodGet, "/v1/enginex/ui", "", "127.0.0.1:1234", "")
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// peSetting is the value of one settings.conf key, "" when the key is not there.
func peSetting(t *testing.T, s *Server, key string) string {
	t.Helper()
	raw, _ := os.ReadFile(filepath.Join(s.uiDir(), "settings.conf"))
	for _, line := range strings.Split(string(raw), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == key {
			return v
		}
	}
	return ""
}

func peHasUndo(t *testing.T, s *Server) bool {
	t.Helper()
	w := copyTestRequest(s, http.MethodGet, "/v1/enginex/deck-share", "", "127.0.0.1:1234", "")
	var st struct {
		Undo bool `json:"undo"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	return st.Undo
}

func peWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func peServers(t *testing.T, s *Server, list ...savedServer) {
	t.Helper()
	raw, _ := json.Marshal(nasFile{WebDAV: list})
	peWrite(t, s.nasConfigPath(), raw)
}

// peSource is a source deck with a Deezer login and one WebDAV server.
func peSource(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	a, _ := copyTestServer(t)
	if err := providers.SaveJSON(a.deezerOwnerPath(), deezerOwner{UserID: "101", ARL: "arl-a"}); err != nil {
		t.Fatal(err)
	}
	peServers(t, a, savedServer{ID: "a1", Name: "A DAV", URL: "http://192.168.100.20:8080/a/", Username: "dj", Password: "dav-pass-a", Enabled: true})
	peWrite(t, filepath.Join(a.uiDir(), "settings.conf"), []byte("webdav=1\n"))
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	return a, srv
}

// peReceiver is a receiving deck with nothing of its own but TIDAL switched on.
func peReceiver(t *testing.T, source *Server, sourceURL string) *Server {
	t.Helper()
	b, _ := copyTestServer(t)
	peWrite(t, filepath.Join(b.uiDir(), "settings.conf"), []byte("lang=en\nsources=tidal\nscope=tidal\n"))
	linkPeerForTest(t, b, source, sourceURL)
	return b
}

// ---- Item 2: no offline guessing from what the receiving deck sends ----

// bedace2dClientProof is the proof bedace2d's receiving deck sent for a code. This is
// the arithmetic of a unit that pretends to be the source deck, written out here so
// that it does not depend on the code under test: such a unit made the X25519 key
// pair itself, so the code was the only thing it did not know.
func bedace2dClientProof(code string, shared []byte, challengeID string, clientPub, serverPub, clientNonce, serverNonce []byte, token string) []byte {
	sh := sha256.New()
	sh.Write([]byte("enginex-deck-share-salt-v2\x00"))
	sh.Write(clientNonce)
	sh.Write(serverNonce)
	codeKey, _ := pbkdf2.Key(sha256.New, normalizeAccessCode(code), sh.Sum(nil), 100000, 32)
	th := sha256.New()
	th.Write([]byte("enginex-deck-share-v2\x00"))
	th.Write([]byte(challengeID))
	th.Write([]byte{0})
	th.Write(clientPub)
	th.Write(serverPub)
	th.Write(clientNonce)
	th.Write(serverNonce)
	transcript := th.Sum(nil)
	authKey, _ := hkdf.Key(sha256.New, append(append([]byte{}, shared...), codeKey...), transcript, "enginex-deck-share-v2-client-auth", 32)
	mac := hmac.New(sha256.New, authKey)
	mac.Write(transcript)
	mac.Write([]byte("|client|" + token))
	return mac.Sum(nil)
}

// A unit that pretends to be the source deck, and does not know the code, answers the
// receiving deck as bedace2d's source deck did. On bedace2d the receiving deck then
// sent a proof from which that unit confirms the code among its guesses offline, with
// no limit on the number of guesses. Now the receiving deck sends no proof into that
// exchange at all; what it sends into the new exchange is covered by
// TestDeckSharePAKEImpersonatorTestsOneGuess.
func TestDeckSharePEImpersonatorCannotGuessOffline(t *testing.T) {
	impostor, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	challengeID := strings.Repeat("5a", 16)
	serverNonce := bytes.Repeat([]byte{0x33}, 32)
	var mu sync.Mutex
	var hello, proof map[string]string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		strs := map[string]string{}
		for k, v := range body {
			if sv, ok := v.(string); ok {
				strs[k] = sv
			}
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/peer/decks":
			w.Header().Set("X-EngineX-Peer", "1")
			_, _ = w.Write([]byte(`{"decks":[]}`))
		case "/peer/deck-share/challenge":
			mu.Lock()
			hello = strs
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{
				"challengeId": challengeID,
				"serverPub":   base64.StdEncoding.EncodeToString(impostor.PublicKey().Bytes()),
				"serverNonce": hex.EncodeToString(serverNonce),
				"board":       "JP07",
			})
		case "/peer/deck-share/request":
			mu.Lock()
			proof = strs
			mu.Unlock()
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid access code"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer fake.Close()

	b := peReceiver(t, nil, fake.URL)
	if code, _, body := pePull(t, b); code == http.StatusOK {
		t.Fatalf("a pull from a unit that does not know the code succeeded: %s", body)
	}
	if _, err := os.Stat(b.deckShareUndoPath()); !os.IsNotExist(err) {
		t.Fatalf("a refused pull left a journal behind (%v)", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if proof == nil {
		return // nothing made from the code went into that exchange
	}
	clientPub, _ := base64.StdEncoding.DecodeString(hello["clientPub"])
	clientNonce, _ := hex.DecodeString(hello["clientNonce"])
	peerKey, err := ecdh.X25519().NewPublicKey(clientPub)
	if err != nil {
		t.Fatalf("the receiving deck answered the old exchange with a proof, and its key does not parse: %v", err)
	}
	shared, err := impostor.ECDH(peerKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, guess := range []string{"AAAA-AAAA", "ZZZZ-9999", "TEST-CODE", "QQQQ-QQQQ"} {
		want := bedace2dClientProof(guess, shared, challengeID, clientPub, impostor.PublicKey().Bytes(), clientNonce, serverNonce, proof["token"])
		if hex.EncodeToString(want) == proof["clientProof"] {
			t.Fatalf("a unit that only pretended to be the source deck confirmed the code %q offline, from the proof the receiving deck sent it", guess)
		}
	}
	t.Fatal("the receiving deck sent a proof into the old exchange")
}

// ---- Item 3: an app-settings-only SoundCloud copy ----

func TestDeckSharePESoundCloudAppSettingsKeepReceiverLogin(t *testing.T) {
	// The source deck is logged in to SoundCloud through OAuth: its login cannot
	// move (single-use refresh token), only its app credentials are in the bundle.
	a, _ := copyTestServer(t)
	if err := providers.SaveJSON(a.soundCloudOwnerPath(), soundCloudOwner{UserID: 11, Username: "a-oauth", ClientID: "app-id-a", Secret: "app-sec-a"}); err != nil {
		t.Fatal(err)
	}
	if err := providers.SaveJSON(filepath.Join(a.cfg.StateDir, "soundcloud-token.json"), map[string]string{
		"client_id": "app-id-a", "user_access_token": "a-oauth-access", "user_refresh_token": "a-oauth-refresh",
	}); err != nil {
		t.Fatal(err)
	}
	srvA := httptest.NewServer(a)
	defer srvA.Close()

	// SoundCloud renews a login only for the app it was given to.
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("client_id") != "app-id-b" ||
			r.Form.Get("client_secret") != "app-sec-b" || r.Form.Get("refresh_token") != "b-oauth-refresh" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"b-renewed-access","refresh_token":"b-renewed-refresh","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	t.Run("receiver with its own login", func(t *testing.T) {
		b := peReceiver(t, a, srvA.URL)
		b.soundCloudAuth.TokenURL = tokenSrv.URL
		if err := providers.SaveJSON(b.soundCloudOwnerPath(), soundCloudOwner{UserID: 22, Username: "b-oauth", ClientID: "app-id-b", Secret: "app-sec-b"}); err != nil {
			t.Fatal(err)
		}
		tokPath := filepath.Join(b.cfg.StateDir, "soundcloud-token.json")
		if err := providers.SaveJSON(tokPath, map[string]string{
			"client_id": "app-id-b", "user_access_token": "b-oauth-access", "user_refresh_token": "b-oauth-refresh",
		}); err != nil {
			t.Fatal(err)
		}
		b.soundCloudAuth.Reload()
		ownerBefore, _ := os.ReadFile(b.soundCloudOwnerPath())
		tokenBefore, _ := os.ReadFile(tokPath)

		code, res, body := pePull(t, b)
		if code != http.StatusOK {
			t.Fatalf("pull: %d %s", code, body)
		}
		var owner soundCloudOwner
		raw, _ := os.ReadFile(b.soundCloudOwnerPath())
		if err := json.Unmarshal(raw, &owner); err != nil {
			t.Fatal(err)
		}
		if owner.ClientID != "app-id-b" || owner.Secret != "app-sec-b" {
			t.Fatalf("the copy replaced the app credentials this deck renews its SoundCloud login with: client id %q", owner.ClientID)
		}
		if !bytes.Equal(raw, ownerBefore) {
			t.Fatalf("the copy rewrote this deck's SoundCloud owner file")
		}
		if now, _ := os.ReadFile(tokPath); !bytes.Equal(now, tokenBefore) {
			t.Fatalf("the copy touched this deck's SoundCloud login")
		}
		if slices.Contains(res.Summary.Copied, "soundcloud") || slices.Contains(res.Summary.Copied, "soundcloud (app settings)") {
			t.Fatalf("SoundCloud reported as copied although nothing of it was taken: %v", res.Summary.Copied)
		}
		if !strings.Contains(strings.Join(res.Summary.Skipped, "\n"), "this deck keeps its own SoundCloud login") {
			t.Fatalf("the summary does not say SoundCloud was left alone: %v", res.Summary.Skipped)
		}

		// The login still renews: the next token request goes out with this deck's
		// own app credentials and is accepted.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		tok, err := b.soundCloudAuth.UserToken(ctx, owner.ClientID, owner.Secret)
		if err != nil || tok != "b-renewed-access" || !b.soundCloudAuth.HasUser() {
			t.Fatalf("this deck's SoundCloud login did not renew after the copy: token %q, logged in %v, err %v", tok, b.soundCloudAuth.HasUser(), err)
		}
	})

	t.Run("receiver without a login takes the app settings", func(t *testing.T) {
		b := peReceiver(t, a, srvA.URL)
		code, res, body := pePull(t, b)
		if code != http.StatusOK || !slices.Contains(res.Summary.Copied, "soundcloud (app settings)") {
			t.Fatalf("pull: %d %s", code, body)
		}
		var owner soundCloudOwner
		raw, _ := os.ReadFile(b.soundCloudOwnerPath())
		_ = json.Unmarshal(raw, &owner)
		if owner.ClientID != "app-id-a" || owner.Secret != "app-sec-a" {
			t.Fatalf("app settings not copied to a deck without a SoundCloud login: %+v", owner.ClientID)
		}
	})
}

// ---- Item 4: undo ----

// Undo is per provider: Spotify renewing its token after the copy does not keep the
// Deezer login and the copied server from being taken back.
func TestDeckSharePEUndoIsPerProvider(t *testing.T) {
	a, srvA := peSource(t)
	if err := providers.SaveJSON(a.spotifyTokenFilePath(), providers.Token{
		AccessToken: "sp-access-a", RefreshToken: "sp-refresh-a", ClientID: providers.SpotifyBuiltinClientID,
	}); err != nil {
		t.Fatal(err)
	}
	b := peReceiver(t, a, srvA.URL)

	code, res, body := pePull(t, b)
	if code != http.StatusOK || !slices.Contains(res.Summary.Copied, "deezer") || !slices.Contains(res.Summary.Copied, "spotify") || !slices.Contains(res.Summary.WebDAV, "A DAV") {
		t.Fatalf("pull: %d %s", code, body)
	}
	// What Spotify.authorization does about once an hour: it saves the renewed
	// token over the file.
	if err := providers.SaveJSON(b.spotifyTokenFilePath(), providers.Token{
		AccessToken: "sp-access-renewed", RefreshToken: "sp-refresh-a", ClientID: providers.SpotifyBuiltinClientID, Expiry: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	code, kept, body := peUndo(t, b)
	if code != http.StatusOK {
		t.Fatalf("a renewed Spotify token blocked the whole undo: %d %s", code, body)
	}
	if !slices.Equal(kept, []string{"spotify"}) {
		t.Fatalf("kept = %v, want [spotify]: %s", kept, body)
	}
	if _, err := os.Stat(b.deezerOwnerPath()); !os.IsNotExist(err) {
		t.Fatalf("the copied Deezer login is still there after undo (%v)", err)
	}
	if raw, _ := os.ReadFile(b.nasConfigPath()); strings.Contains(string(raw), "A DAV") {
		t.Fatalf("the copied server is still there after undo: %s", raw)
	}
	if raw, _ := os.ReadFile(b.spotifyTokenFilePath()); !strings.Contains(string(raw), "sp-access-renewed") {
		t.Fatalf("undo touched the Spotify login that changed after the copy: %s", raw)
	}
	st := peUI(t, b)
	if slices.Contains(st.Sources, "deezer") || !slices.Contains(st.Sources, "spotify") || !slices.Contains(st.Sources, "tidal") {
		t.Fatalf("sources after undo = %v, want tidal and the kept spotify, no deezer", st.Sources)
	}
	if peSetting(t, b, "webdav") == "1" {
		t.Fatalf("the WebDAV switch the copy turned on is still on")
	}
	if peHasUndo(t, b) {
		t.Fatal("the journal is still there after undo")
	}
}

// Nothing is taken back only when every copied provider changed afterwards; the
// journal and the newer login both stay.
func TestDeckSharePEUndoRefusedWhenEverythingChanged(t *testing.T) {
	a, _ := copyTestServer(t)
	if err := providers.SaveJSON(a.deezerOwnerPath(), deezerOwner{UserID: "101", ARL: "arl-a"}); err != nil {
		t.Fatal(err)
	}
	srvA := httptest.NewServer(a)
	defer srvA.Close()
	b, _ := copyTestServer(t)
	// Deezer is already switched on here, so the copy sets nothing in settings.conf.
	peWrite(t, filepath.Join(b.uiDir(), "settings.conf"), []byte("lang=en\nsources=tidal,deezer\nscope=tidal\n"))
	linkPeerForTest(t, b, a, srvA.URL)
	if code, _, body := pePull(t, b); code != http.StatusOK {
		t.Fatalf("pull: %d %s", code, body)
	}
	if err := providers.SaveJSON(b.deezerOwnerPath(), deezerOwner{UserID: "999", ARL: "the-dj-logged-in-again"}); err != nil {
		t.Fatal(err)
	}
	code, _, body := peUndo(t, b)
	if code != http.StatusConflict {
		t.Fatalf("undo with every copied login changed: %d %s, want 409", code, body)
	}
	if raw, _ := os.ReadFile(b.deezerOwnerPath()); !strings.Contains(string(raw), "the-dj-logged-in-again") {
		t.Fatalf("a refused undo overwrote the newer login: %s", raw)
	}
	if !peHasUndo(t, b) {
		t.Fatal("a refused undo dropped the journal")
	}
}

// A pull that changes nothing leaves the journal of the copy before it alone: that
// copy can still be undone.
func TestDeckSharePEPullThatChangesNothingKeepsJournal(t *testing.T) {
	a, srvA := peSource(t)
	b := peReceiver(t, a, srvA.URL)
	if code, res, body := pePull(t, b); code != http.StatusOK || !res.Undo {
		t.Fatalf("first pull: %d %s", code, body)
	}
	first, err := os.ReadFile(b.deckShareUndoPath())
	if err != nil {
		t.Fatal(err)
	}

	// The same logins and the same server again.
	code, res, body := pePull(t, b)
	if code != http.StatusOK {
		t.Fatalf("second pull: %d %s", code, body)
	}
	if now, _ := os.ReadFile(b.deckShareUndoPath()); !bytes.Equal(now, first) {
		t.Fatalf("a pull that changed nothing replaced the journal of the first copy")
	}
	if !res.Undo {
		t.Fatalf("the reply says there is nothing to undo: %s", body)
	}

	// The source deck has nothing to share any more.
	if err := os.Remove(a.deezerOwnerPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(a.nasConfigPath()); err != nil {
		t.Fatal(err)
	}
	code, res, body = pePull(t, b)
	if code != http.StatusOK {
		t.Fatalf("third pull: %d %s", code, body)
	}
	if now, err := os.ReadFile(b.deckShareUndoPath()); err != nil || !bytes.Equal(now, first) {
		t.Fatalf("a pull that copied nothing deleted or replaced the journal of the first copy (%v)", err)
	}
	if !res.Undo || !peHasUndo(t, b) {
		t.Fatalf("the first copy can no longer be undone: %s", body)
	}

	// The first copy is still undone in full.
	if code, kept, body := peUndo(t, b); code != http.StatusOK || len(kept) != 0 {
		t.Fatalf("undo: %d %s", code, body)
	}
	if _, err := os.Stat(b.deezerOwnerPath()); !os.IsNotExist(err) {
		t.Fatalf("the Deezer login of the first copy is still there (%v)", err)
	}
	if raw, _ := os.ReadFile(b.nasConfigPath()); strings.Contains(string(raw), "A DAV") {
		t.Fatalf("the server of the first copy is still there: %s", raw)
	}
	if st := peUI(t, b); slices.Contains(st.Sources, "deezer") || peSetting(t, b, "webdav") == "1" {
		t.Fatalf("settings after undo: sources %v, webdav switch %q", st.Sources, peSetting(t, b, "webdav"))
	}
}

// A pull cut off by a power loss leaves a pending journal. It carries the journal it
// replaced: undoing the interrupted pull gives the earlier copy its undo back, and no
// new pull starts over the unresolved one.
func TestDeckSharePEInterruptedPullKeepsEarlierJournal(t *testing.T) {
	a, srvA := peSource(t)
	b := peReceiver(t, a, srvA.URL)
	if code, _, body := pePull(t, b); code != http.StatusOK {
		t.Fatalf("first pull: %d %s", code, body)
	}
	first, err := os.ReadFile(b.deckShareUndoPath())
	if err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(b.uiDir(), "settings.conf")
	settingsNow, _ := os.ReadFile(settingsPath)
	deezerNow, _ := os.ReadFile(b.deezerOwnerPath())
	nasNow, _ := os.ReadFile(b.nasConfigPath())

	// The second pull got as far as its first write.
	pending, _ := json.Marshal(map[string]any{
		"pending":  true,
		"previous": first,
		"files": map[string]copyFileSnapshot{
			b.deezerOwnerPath(): {Present: true, Mode: 0o600, Bytes: deezerNow},
			b.nasConfigPath():   {Present: true, Mode: 0o600, Bytes: nasNow},
		},
		"ui": map[string]any{"settingsBefore": copyFileSnapshot{Present: true, Mode: 0o600, Bytes: settingsNow}},
	})
	peWrite(t, b.deckShareUndoPath(), pending)
	if err := providers.SaveJSON(b.deezerOwnerPath(), deezerOwner{UserID: "202", ARL: "half-written"}); err != nil {
		t.Fatal(err)
	}

	if code, _, body := pePull(t, b); code != http.StatusConflict {
		t.Fatalf("a new pull over an unfinished one: %d %s, want 409", code, body)
	}
	if code, _, body := peUndo(t, b); code != http.StatusOK {
		t.Fatalf("undo of the interrupted pull: %d %s", code, body)
	}
	if now, _ := os.ReadFile(b.deezerOwnerPath()); !bytes.Equal(now, deezerNow) {
		t.Fatalf("the interrupted pull was not rolled back: %s", now)
	}
	if now, err := os.ReadFile(b.deckShareUndoPath()); err != nil || !bytes.Equal(now, first) {
		t.Fatalf("the journal of the first copy did not come back (%v)", err)
	}
	if !peHasUndo(t, b) {
		t.Fatal("the first copy can no longer be undone")
	}
	if code, _, body := peUndo(t, b); code != http.StatusOK {
		t.Fatalf("undo of the first copy: %d %s", code, body)
	}
	if _, err := os.Stat(b.deezerOwnerPath()); !os.IsNotExist(err) {
		t.Fatalf("the Deezer login of the first copy is still there (%v)", err)
	}
}

// ---- Item 5: a server the receiving deck already has ----

func TestDeckSharePEServerAlreadyOnReceiver(t *testing.T) {
	a, _ := copyTestServer(t)
	shared := savedServer{ID: "a1", Name: "Club NAS", URL: "http://192.168.100.20:8080/music/", Username: "dj", Password: "same-pass", Enabled: true}
	peServers(t, a, shared)
	peWrite(t, filepath.Join(a.uiDir(), "settings.conf"), []byte("webdav=1\n"))
	srvA := httptest.NewServer(a)
	defer srvA.Close()

	b := peReceiver(t, a, srvA.URL)
	peWrite(t, filepath.Join(b.uiDir(), "settings.conf"), []byte("lang=en\nsources=tidal\nscope=tidal\nwebdav=1\n"))
	mine := shared
	mine.ID = "b7"
	peServers(t, b, mine)
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(b.nasConfigPath(), old, old); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(b.nasConfigPath())

	code, res, body := pePull(t, b)
	if code != http.StatusOK {
		t.Fatalf("pull: %d %s", code, body)
	}
	if len(res.Summary.WebDAV) != 0 || len(res.Summary.NAS) != 0 {
		t.Fatalf("a server this deck already had is reported as copied: %s", body)
	}
	if !strings.Contains(strings.Join(res.Summary.Skipped, "\n"), "Club NAS (already on this deck)") {
		t.Fatalf("the summary does not say the server was already here: %v", res.Summary.Skipped)
	}
	st, err := os.Stat(b.nasConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(b.nasConfigPath()); !bytes.Equal(now, before) || !st.ModTime().Equal(old) {
		t.Fatalf("nas.json was rewritten for a server that did not change (mtime %s)", st.ModTime())
	}
	if res.Undo || peHasUndo(t, b) {
		t.Fatalf("a pull that changed nothing offers an undo: %s", body)
	}

	// The same server with a new password is a change, and is copied.
	changed := shared
	changed.Password = "new-pass"
	peServers(t, a, changed)
	code, res, body = pePull(t, b)
	if code != http.StatusOK || !slices.Contains(res.Summary.WebDAV, "Club NAS") || !res.Undo {
		t.Fatalf("pull after the password changed: %d %s", code, body)
	}
	if now, _ := os.ReadFile(b.nasConfigPath()); !strings.Contains(string(now), "new-pass") || !strings.Contains(string(now), `"b7"`) {
		t.Fatalf("the server's new password did not arrive, or its identity here changed: %s", now)
	}
}
