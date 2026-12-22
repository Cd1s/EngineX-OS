package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	passwordKeyName    = "passwords.key"
	passwordStoreName  = "passwords.json"
	maxPasswordEntries = 200
	maxUsernameLen     = 256
	maxPasswordLen     = 1024
)

type passwordEntry struct {
	ID       string `json:"id"`
	Origin   string `json:"origin"`
	Username string `json:"username"`
	Secret   string `json:"secret"` // base64(nonce || ciphertext), AES-256-GCM
	Updated  string `json:"updated"`
}

type passwordFile struct {
	Version int             `json:"version"`
	Entries []passwordEntry `json:"entries"`
}

// PasswordMeta is the non-secret view sent to the UI; it never carries a password.
type PasswordMeta struct {
	ID       string `json:"id"`
	Origin   string `json:"origin"`
	Username string `json:"username"`
	Updated  string `json:"updated"`
}

type pendingSave struct {
	Origin   string `json:"origin"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
}

type filledCredential struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordStore struct {
	mu   sync.Mutex
	dir  string
	gcm  cipher.AEAD
	data passwordFile
}

func loadOrCreateKey(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		if len(data) == 32 {
			return data, nil
		}
		return nil, fmt.Errorf("password key %s has wrong size %d", path, len(data))
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, key, 0o600); err != nil {
		return nil, err
	}
	return key, os.Rename(tmp, path)
}

func newPasswordStore(dir string) (*passwordStore, error) {
	key, err := loadOrCreateKey(filepath.Join(dir, passwordKeyName))
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	s := &passwordStore{dir: dir, gcm: gcm, data: passwordFile{Version: 1}}
	s.load()
	return s, nil
}

func (s *passwordStore) path() string { return filepath.Join(s.dir, passwordStoreName) }

func (s *passwordStore) load() {
	var f passwordFile
	if err := readJSON(s.path(), &f); err == nil {
		if f.Version == 0 {
			f.Version = 1
		}
		s.data = f
	}
}

func (s *passwordStore) saveLocked() error { return writeJSONFile(s.path(), s.data) }

func pwAAD(origin, username string) []byte { return []byte(origin + "\x00" + username) }

func (s *passwordStore) seal(origin, username, password string) (string, error) {
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ct := s.gcm.Seal(nil, nonce, []byte(password), pwAAD(origin, username))
	return base64.StdEncoding.EncodeToString(append(nonce, ct...)), nil
}

func (s *passwordStore) open(e passwordEntry) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(e.Secret)
	if err != nil {
		return "", err
	}
	ns := s.gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	pt, err := s.gcm.Open(nil, raw[:ns], raw[ns:], pwAAD(e.Origin, e.Username))
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// normalizeOrigin returns scheme://host[:port] and requires a secure context:
// https anywhere, or http only for loopback. Everything else is rejected so a
// password is never stored or offered over plain http to a remote host.
func normalizeOrigin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty origin")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	host := u.Hostname()
	if host == "" {
		return "", errors.New("origin has no host")
	}
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	switch u.Scheme {
	case "https":
	case "http":
		if !loopback {
			return "", errors.New("refusing insecure http origin")
		}
	default:
		return "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	origin := u.Scheme + "://" + strings.ToLower(host)
	if p := u.Port(); p != "" {
		origin += ":" + p
	}
	return origin, nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = io.ReadFull(rand.Reader, b)
	return fmt.Sprintf("%x", b)
}

func (s *passwordStore) Save(rawOrigin, username, password string) error {
	origin, err := normalizeOrigin(rawOrigin)
	if err != nil {
		return err
	}
	username = strings.TrimSpace(username)
	if password == "" {
		return errors.New("empty password")
	}
	if len(username) > maxUsernameLen || len(password) > maxPasswordLen {
		return errors.New("credential too long")
	}
	secret, err := s.seal(origin, username, password)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Entries {
		if s.data.Entries[i].Origin == origin && s.data.Entries[i].Username == username {
			s.data.Entries[i].Secret = secret
			s.data.Entries[i].Updated = now
			return s.saveLocked()
		}
	}
	if len(s.data.Entries) >= maxPasswordEntries {
		return fmt.Errorf("password store full (max %d)", maxPasswordEntries)
	}
	s.data.Entries = append(s.data.Entries, passwordEntry{
		ID:       newID(),
		Origin:   origin,
		Username: username,
		Secret:   secret,
		Updated:  now,
	})
	return s.saveLocked()
}

func (s *passwordStore) Fill(rawOrigin string) ([]filledCredential, error) {
	origin, err := normalizeOrigin(rawOrigin)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []filledCredential
	for _, e := range s.data.Entries {
		if e.Origin != origin {
			continue
		}
		pw, err := s.open(e)
		if err != nil {
			continue
		}
		out = append(out, filledCredential{Username: e.Username, Password: pw})
	}
	return out, nil
}

func (s *passwordStore) List() []PasswordMeta {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]PasswordMeta, 0, len(s.data.Entries))
	for _, e := range s.data.Entries {
		out = append(out, PasswordMeta{ID: e.ID, Origin: e.Origin, Username: e.Username, Updated: e.Updated})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Origin == out[j].Origin {
			return out[i].Username < out[j].Username
		}
		return out[i].Origin < out[j].Origin
	})
	return out
}

func (s *passwordStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.data.Entries[:0]
	for _, e := range s.data.Entries {
		if e.ID != id {
			out = append(out, e)
		}
	}
	s.data.Entries = out
	return s.saveLocked()
}

func (s *passwordStore) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Entries = nil
	return s.saveLocked()
}
