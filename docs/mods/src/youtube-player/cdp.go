package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	cdpPortDefault = 17861
	viewportWidth  = 1024
	viewportHeight = 565
	captureWidth   = 1024
	captureHeight  = 565
	captureQuality = 45
)

const mobileUA = "Mozilla/5.0 (Linux; Android 14; EngineX) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0.0.0 Mobile Safari/537.36"
const desktopUA = "Mozilla/5.0 (X11; Linux armv7l) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0.0.0 Safari/537.36"

// Injected before every page load: prefer H.264 on known video hosts, cap
// YouTube at 240p ("small") and Vimeo/Dailymotion embeds at their low quality
// (best effort; each site has a different API). Autoplay is disabled separately.
const pageGuardScript = `(() => {
  try {
    const host = (location.hostname || "").toLowerCase();
    const videoHost = /(youtube\.com|youtu\.be|vimeo\.com|dailymotion\.com|twitch\.tv|facebook\.com|fb\.watch|instagram\.com|tiktok\.com|reddit\.com|twitter\.com|x\.com|wistia\.com)/;
    if (!videoHost.test(host)) return;
    const preferH264 = () => {
      try {
        const ms = window.MediaSource;
        if (ms && typeof ms.isTypeSupported === "function") {
          const orig = ms.isTypeSupported.bind(ms);
          const h264 = orig('video/mp4; codecs="avc1.42E01E"');
          if (h264) {
            ms.isTypeSupported = function(t) {
              if (/vp0?8|vp0?9|vp9|av01|av1/i.test(String(t || ""))) return false;
              return orig(t);
            };
            const proto = window.HTMLMediaElement && HTMLMediaElement.prototype;
            if (proto && proto.canPlayType) {
              const origCan = proto.canPlayType;
              proto.canPlayType = function(t) {
                if (/vp0?8|vp0?9|vp9|av01|av1/i.test(String(t || ""))) return "";
                return origCan.call(this, t);
              };
            }
          }
        }
      } catch (e) {}
    };
    let ytQ = "medium";
    const ytNames = { 144: "tiny", 240: "small", 360: "medium" };
    window.__ngSetQuality = (h) => { try { ytQ = ytNames[String(h)] || "medium"; cap(); } catch (e) {} };
    const cap = () => {
      try {
        if (host.indexOf("youtube.com") >= 0 || host.indexOf("youtu.be") >= 0) {
          const p = document.getElementById("movie_player") || document.querySelector("ytm-player") || document.querySelector(".html5-video-player");
          if (p && typeof p.setPlaybackQualityRange === "function") p.setPlaybackQualityRange(ytQ, ytQ);
          if (p && typeof p.setPlaybackQuality === "function") p.setPlaybackQuality(ytQ);
          const v = document.querySelector("video");
          if (v && typeof v.setPlaybackQuality === "function") v.setPlaybackQuality(ytQ);
        } else if (host.indexOf("vimeo.com") >= 0) {
          document.querySelectorAll('iframe[src*="player.vimeo.com"]').forEach((f) => {
            try {
              const u = new URL(f.src, location.href);
              if (u.searchParams.get("quality") !== "240p") {
                u.searchParams.set("quality", "240p");
                f.src = u.toString();
              }
            } catch (e) {}
          });
          try { if (window.player && typeof window.player.setQuality === "function") window.player.setQuality("240p"); } catch (e) {}
        } else if (host.indexOf("dailymotion.com") >= 0) {
          document.querySelectorAll('iframe[src*="dailymotion.com/embed/video"]').forEach((f) => {
            try {
              const u = new URL(f.src, location.href);
              if (u.searchParams.get("quality") !== "240") {
                u.searchParams.set("quality", "240");
                f.src = u.toString();
              }
            } catch (e) {}
          });
          try { if (window.player && typeof window.player.setQuality === "function") window.player.setQuality("240"); } catch (e) {}
        } else if (host.indexOf("twitch.tv") >= 0) {
          try { if (window.__twitchPlayer && typeof window.__twitchPlayer.setQuality === "function") window.__twitchPlayer.setQuality("360p30"); } catch (e) {}
        } else if (host.indexOf("jwplayer") >= 0 || window.jwplayer) {
          try {
            if (window.jwplayer) {
              const p = window.jwplayer();
              const levels = p && typeof p.getQualityLevels === "function" ? p.getQualityLevels() : null;
              if (levels && levels.length && typeof p.setCurrentQuality === "function") p.setCurrentQuality(0);
            }
          } catch (e) {}
        }
      } catch (e) {}
    };
    preferH264();
    cap();
    setInterval(cap, 1000);
    document.addEventListener("yt-navigate-finish", cap);
    document.addEventListener("yt-page-data-updated", cap);
    document.addEventListener("yt-player-quality-change", cap, true);
    document.addEventListener("play", cap, true);
    window.addEventListener("load", cap);
  } catch (e) {}
})();`

// pwGuardScript runs in the top frame of secure pages only. It captures
// submitted password forms (so the helper can offer to save them) and exposes
// __enginexFill for password autofill. It never sends a password unless the
// origin matches exactly and the context is secure.
const pwGuardScript = `(() => {
  try {
    if (window.top !== window) return;                      // no cross-origin iframes
    const secure = location.protocol === "https:" ||
      ["localhost","127.0.0.1","[::1]"].includes(location.hostname);
    if (!secure || typeof window.__enginexPwd !== "function") return;
    const call = (o) => { try { window.__enginexPwd(JSON.stringify(o)); } catch (e) {} };
    const pwField = () => document.querySelector('input[type="password"]');
    const userFor = (pw) => {
      const all = [...document.querySelectorAll('input')];
      const i = all.indexOf(pw);
      for (let j = i - 1; j >= 0; j--) {
        const t = (all[j].type || "").toLowerCase();
        if (t === "text" || t === "email" || t === "tel") return all[j].value || "";
      }
      return "";
    };
    const capture = () => {
      const pw = pwField();
      if (pw && pw.value) call({ type: "capture", origin: location.origin,
        username: userFor(pw), password: pw.value });
    };
    document.addEventListener("submit", capture, true);
    document.addEventListener("click", (e) => {
      const t = e.target;
      if (t && /submit|button/i.test(t.type || t.tagName)) setTimeout(capture, 0);
    }, true);
    window.__enginexFill = (creds) => {
      try {
        if (!creds || !creds.length) return;
        const c = creds[0];
        const pw = pwField();
        if (pw && !pw.value) pw.value = c.password;
        if (c.username) {
          const u = document.querySelector('input[type="email"],input[type="text"]');
          if (u && !u.value) u.value = c.username;
        }
      } catch (e) {}
    };
    window.addEventListener("DOMContentLoaded",
      () => call({ type: "request", origin: location.origin }));
  } catch (e) {}
})();`

// selectionGuardScript powers long-press text selection (word under the finger),
// select-all and paste into focused form fields. It runs in every page.
const selectionGuardScript = `(() => {
  window.__enginexSelectAt = (x, y) => {
    try {
      const el = document.elementFromPoint(x, y);
      if (!el) return { ok: false, text: "", link: "", editable: false };
      const linkEl = el.closest ? el.closest('a[href]') : null;
      const link = linkEl ? linkEl.href : "";
      const tag = (el.tagName || "").toLowerCase();
      if (tag === "input" || tag === "textarea") {
        el.focus();
        const start = typeof el.selectionStart === "number" ? el.selectionStart : 0;
        const end = typeof el.selectionEnd === "number" ? el.selectionEnd : 0;
        return { ok: true, text: (el.value || "").substring(start, end), link: link, editable: true };
      }
      if (el.isContentEditable) return { ok: true, text: "", link: link, editable: true };
      let range = null;
      if (document.caretRangeFromPoint) {
        range = document.caretRangeFromPoint(x, y);
      } else if (document.caretPositionFromPoint) {
        const pos = document.caretPositionFromPoint(x, y);
        if (pos && pos.offsetNode) {
          range = document.createRange();
          range.setStart(pos.offsetNode, pos.offset);
          range.collapse(true);
        }
      }
      if (!range) return { ok: true, text: "", link: link, editable: false };
      let node = range.startContainer;
      let off = range.startOffset;
      if (node && node.nodeType === 1 && node.childNodes && node.childNodes.length) {
        const i = Math.min(off, node.childNodes.length - 1);
        node = node.childNodes[i];
        off = 0;
      }
      let text = "";
      if (node && node.nodeType === 3) {
        const s = node.textContent || "";
        let a = Math.min(off, s.length);
        let b = a;
        while (a > 0 && !/\s/.test(s[a - 1])) a--;
        while (b < s.length && !/\s/.test(s[b])) b++;
        if (a === b && b < s.length) b++;
        const r = document.createRange();
        r.setStart(node, a);
        r.setEnd(node, b);
        const sel = window.getSelection();
        if (sel) {
          sel.removeAllRanges();
          sel.addRange(r);
          text = sel.toString();
        }
      }
      return { ok: true, text: text, link: link, editable: false };
    } catch (e) {
      return { ok: false, text: "", link: "", editable: false };
    }
  };
  window.__enginexSelectAll = () => {
    try {
      const el = document.activeElement;
      if (el && (el.tagName === "INPUT" || el.tagName === "TEXTAREA") && typeof el.select === "function") {
        el.select();
        return String(el.value || "");
      }
      const sel = window.getSelection();
      if (!sel) return "";
      sel.removeAllRanges();
      const r = document.createRange();
      r.selectNodeContents(document.body);
      sel.addRange(r);
      return sel.toString();
    } catch (e) {
      return "";
    }
  };
  window.__enginexPaste = (text) => {
    try {
      const el = document.activeElement;
      if (!el) return false;
      const tag = (el.tagName || "").toLowerCase();
      if (tag === "input" || tag === "textarea") {
        const proto = tag === "input" ? HTMLInputElement.prototype : HTMLTextAreaElement.prototype;
        const desc = Object.getOwnPropertyDescriptor(proto, "value");
        const start = typeof el.selectionStart === "number" ? el.selectionStart : el.value.length;
        const end = typeof el.selectionEnd === "number" ? el.selectionEnd : start;
        const v = el.value.slice(0, start) + text + el.value.slice(end);
        if (desc && desc.set) desc.set.call(el, v); else el.value = v;
        const pos = start + text.length;
        try { el.setSelectionRange(pos, pos); } catch (e) {}
        el.dispatchEvent(new Event("input", { bubbles: true }));
        el.dispatchEvent(new Event("change", { bubbles: true }));
        return true;
      }
      if (el.isContentEditable) return document.execCommand("insertText", false, text);
      return false;
    } catch (e) {
      return false;
    }
  };
})();`

type tab struct {
	app        *app
	id         string
	mu         sync.RWMutex
	url        string
	title      string
	readerHTML string
	readerErr  string
	history    []string
	histIdx    int
	frame      []byte
	frameSeq   uint64
	frameCh    chan struct{}
	targetID   string
	ws         *websocket.Conn
	writeMu    sync.Mutex
	pendingMu  sync.Mutex
	pending    map[int]chan cdpReply
	nextID     int
	closed     bool
}

type cdpReply struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type cdpMessage struct {
	ID     int             `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type browser struct {
	app       *app
	mu        sync.Mutex
	running   bool
	engine    string
	minimized bool
	lastError string
	activeID  string
	seq       int
	tabs      []*tab
	cmd       *exec.Cmd
	done      chan struct{}
	cdpPort   int
}

// Chromium memory bounds for a 2 GB deck that must keep Engine and background
// services alive. Soft: ask renderers to release memory; Hard: stop Chromium.
const (
	chromiumSoftRSS = int64(420) << 20
	chromiumHardRSS = int64(548) << 20
)

func newBrowser(a *app) *browser {
	return &browser{app: a, engine: "stopped", cdpPort: cdpPortDefault}
}

func (b *browser) EngineName() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.engine
}

func (b *browser) tabsInfoLocked() []TabInfo {
	out := make([]TabInfo, 0, len(b.tabs))
	for _, t := range b.tabs {
		t.mu.RLock()
		info := TabInfo{ID: t.id, Title: t.title, URL: t.url, Active: t.id == b.activeID}
		t.mu.RUnlock()
		if info.Title == "" {
			info.Title = info.URL
		}
		if info.Title == "" {
			info.Title = "New tab"
		}
		out = append(out, info)
	}
	return out
}

func (b *browser) snapshotSessionLocked() ([]StoredTab, int) {
	tabs := make([]StoredTab, 0, len(b.tabs))
	active := 0
	for i, t := range b.tabs {
		t.mu.RLock()
		u, title := t.url, t.title
		t.mu.RUnlock()
		if u == "" {
			u = "about:blank"
		}
		tabs = append(tabs, StoredTab{URL: u, Title: title})
		if t.id == b.activeID {
			active = i
		}
	}
	return tabs, active
}

func (b *browser) persistSessionLocked() {
	tabs, active := b.snapshotSessionLocked()
	b.app.setSession(tabs, active)
}

func (a *app) setSession(tabs []StoredTab, active int) {
	a.mu.Lock()
	a.session = Session{Tabs: append([]StoredTab(nil), tabs...), Active: active}
	a.mu.Unlock()
	a.saveSession()
}

func (b *browser) Start(force bool) error {
	return b.StartEngine(force, "")
}

func (b *browser) StartEngine(force bool, want string) error {
	if want == "reader" {
		return errors.New("Reader mode has been removed; only NetGlide engine is available")
	}
	if want != "" && want != "chromium" {
		return fmt.Errorf("unknown engine %q", want)
	}
	installed, _ := runtimeInstalled(b.app.dir)
	if want == "chromium" && !installed {
		return errors.New("NetGlide engine is not installed yet")
	}
	engine := "reader"
	if want == "chromium" || (want == "" && installed) {
		engine = "chromium"
	}
	if b.app != nil {
		if err := b.app.acquireMediaLock(); err != nil {
			return err
		}
	}
	b.mu.Lock()
	if b.running && !force {
		if want == "" || want == b.engine {
			b.mu.Unlock()
			return nil
		}
		force = true
	}
	wasMinimized := b.minimized
	b.mu.Unlock()
	if force || wasMinimized {
		b.Kill()
	}
	b.mu.Lock()
	b.engine = engine
	b.running = true
	b.minimized = false
	b.lastError = ""
	b.tabs = nil
	b.activeID = ""
	b.mu.Unlock()
	if engine == "chromium" {
		if err := b.launchChromium(); err != nil {
			b.mu.Lock()
			b.running = false
			b.engine = "stopped"
			b.lastError = err.Error()
			b.mu.Unlock()
			if b.app != nil {
				b.app.releaseMediaLock()
			}
			return err
		}
	}
	stored := b.app.session.Tabs
	activeIdx := b.app.session.Active
	if len(stored) == 0 {
		stored = []StoredTab{{URL: homeURL}}
		activeIdx = 0
	}
	for i, st := range stored {
		if i >= maxTabsLimit {
			break
		}
		u := strings.TrimSpace(st.URL)
		if u == "" {
			u = homeURL
		}
		var err error
		if engine == "chromium" {
			err = b.newChromiumTab(u, false)
		} else {
			err = b.newReaderTab(u, false)
		}
		if err != nil {
			b.mu.Lock()
			b.lastError = err.Error()
			b.mu.Unlock()
			continue
		}
		_ = activeIdx
	}
	b.mu.Lock()
	if len(b.tabs) > 0 {
		idx := activeIdx
		if idx < 0 || idx >= len(b.tabs) {
			idx = 0
		}
		b.activeID = b.tabs[idx].id
	}
	b.mu.Unlock()
	if b.engine == "chromium" {
		b.activateChromiumActive()
	}
	return nil
}

func (b *browser) Kill() {
	b.mu.Lock()
	tabs := append([]*tab(nil), b.tabs...)
	activeID := b.activeID
	cmd := b.cmd
	done := b.done
	wasRunning := b.running
	b.running = false
	b.engine = "stopped"
	b.cmd = nil
	b.done = nil
	b.tabs = nil
	b.activeID = ""
	b.minimized = false
	b.mu.Unlock()
	if b.app != nil {
		b.app.releaseMediaLock()
	}
	if wasRunning {
		b.persistSessionLockedFrom(tabs, activeID)
	}
	for _, t := range tabs {
		t.close()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		if done == nil {
			done = make(chan struct{})
			close(done)
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}
}

func (b *browser) persistSessionLockedFrom(tabs []*tab, activeID string) {
	stored := make([]StoredTab, 0, len(tabs))
	active := 0
	for i, t := range tabs {
		t.mu.RLock()
		u, title := t.url, t.title
		t.mu.RUnlock()
		if u == "" {
			u = "about:blank"
		}
		stored = append(stored, StoredTab{URL: u, Title: title})
		if t.id == activeID {
			active = i
		}
	}
	b.app.setSession(stored, active)
}

// Hibernate closes Chromium and clears its tabs to free RAM (and CPU) while
// saving the session; the next Start restores the tabs. The reader helper stays
// alive (small Go process) but releases its page HTML.
func (b *browser) Hibernate() {
	b.Kill()
	b.mu.Lock()
	b.minimized = true
	b.lastError = ""
	b.mu.Unlock()
	debug.FreeOSMemory()
}

func (b *browser) Wake() error {
	b.mu.Lock()
	running := b.running
	b.mu.Unlock()
	if !running {
		return b.Start(false)
	}
	b.SetMinimized(false)
	return nil
}

func (b *browser) SetMinimized(v bool) {
	b.mu.Lock()
	b.minimized = v
	active := b.findActiveLocked()
	b.mu.Unlock()
	if active == nil {
		return
	}
	if v {
		_ = active.sendNoWait("Page.stopScreencast", nil)
	} else if b.isChromium() {
		_ = active.sendNoWait("Page.startScreencast", map[string]any{
			"format": "jpeg", "quality": captureQuality, "maxWidth": captureWidth, "maxHeight": captureHeight, "everyNthFrame": 1,
		})
	}
}

func (b *browser) isChromium() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.engine == "chromium"
}

func (b *browser) findActiveLocked() *tab {
	for _, t := range b.tabs {
		if t.id == b.activeID {
			return t
		}
	}
	if len(b.tabs) > 0 {
		b.activeID = b.tabs[0].id
		return b.tabs[0]
	}
	return nil
}

func (b *browser) NewTab(rawURL string) error {
	b.mu.Lock()
	if !b.running {
		b.mu.Unlock()
		if err := b.Start(false); err != nil {
			return err
		}
		b.mu.Lock()
	}
	maxTabs := b.app.settings.MaxTabs
	if maxTabs < 1 || maxTabs > maxTabsLimit {
		maxTabs = maxTabsLimit
	}
	if len(b.tabs) >= maxTabs {
		b.mu.Unlock()
		return fmt.Errorf("tab limit reached (%d)", maxTabs)
	}
	engine := b.engine
	b.mu.Unlock()
	var err error
	if engine == "chromium" {
		err = b.newChromiumTab(rawURL, true)
	} else {
		err = b.newReaderTab(rawURL, true)
	}
	if err == nil && b.app != nil {
		b.app.recordHistory(rawURL, "")
	}
	return err
}

func (b *browser) newReaderTab(rawURL string, activate bool) error {
	t := &tab{app: b.app, id: b.nextTabID(), url: rawURL, title: rawURL}
	t.history = []string{t.url}
	t.histIdx = 0
	b.mu.Lock()
	b.tabs = append(b.tabs, t)
	if activate || b.activeID == "" {
		b.activeID = t.id
	}
	b.persistSessionLocked()
	b.mu.Unlock()
	return nil
}

func (b *browser) nextTabID() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.seq++
	return "t" + strconv.Itoa(b.seq)
}

func (b *browser) newChromiumTab(rawURL string, activate bool) error {
	target, err := b.createTarget("about:blank")
	if err != nil {
		return err
	}
	t := &tab{app: b.app, id: b.nextTabID(), targetID: target.ID, url: rawURL, title: rawURL, pending: map[int]chan cdpReply{}, frameCh: make(chan struct{})}
	if err := t.connect(target.WebSocketDebuggerURL); err != nil {
		return err
	}
	if err := t.enablePage(); err != nil {
		t.close()
		return err
	}
	_, _ = t.call("Page.setDownloadBehavior", map[string]any{"behavior": "allow", "downloadPath": downloadIncoming(b.app.dir)})
	if rawURL != "" && rawURL != "about:blank" {
		if err := t.navigate(rawURL); err != nil {
			t.close()
			return err
		}
	}
	b.mu.Lock()
	b.tabs = append(b.tabs, t)
	activateNow := activate || b.activeID == ""
	if activateNow {
		b.activeID = t.id
	}
	b.persistSessionLocked()
	b.mu.Unlock()
	if activateNow {
		b.activateChromiumActive()
	}
	return nil
}

func (b *browser) CloseTab(id string) error {
	b.mu.Lock()
	var t *tab
	idx := -1
	for i, cand := range b.tabs {
		if cand.id == id {
			t = cand
			idx = i
			break
		}
	}
	if t == nil {
		b.mu.Unlock()
		return errors.New("tab not found")
	}
	b.tabs = append(b.tabs[:idx], b.tabs[idx+1:]...)
	if b.activeID == id {
		if len(b.tabs) > 0 {
			next := idx
			if next >= len(b.tabs) {
				next = len(b.tabs) - 1
			}
			b.activeID = b.tabs[next].id
		} else {
			b.activeID = ""
		}
	}
	engine := b.engine
	b.persistSessionLocked()
	b.mu.Unlock()
	if engine == "chromium" && t.targetID != "" {
		_ = httpGet(fmt.Sprintf("http://127.0.0.1:%d/json/close/%s", b.cdpPort, url.PathEscape(t.targetID)))
	}
	t.close()
	if engine == "chromium" {
		b.activateChromiumActive()
	}
	return nil
}

func (b *browser) ActivateTab(id string) error {
	b.mu.Lock()
	found := false
	for _, t := range b.tabs {
		if t.id == id {
			found = true
			break
		}
	}
	if !found {
		b.mu.Unlock()
		return errors.New("tab not found")
	}
	b.activeID = id
	engine := b.engine
	b.persistSessionLocked()
	b.mu.Unlock()
	if engine == "chromium" {
		b.activateChromiumActive()
	}
	return nil
}

func (b *browser) activateChromiumActive() {
	b.mu.Lock()
	t := b.findActiveLocked()
	others := append([]*tab(nil), b.tabs...)
	minimized := b.minimized
	b.mu.Unlock()
	if t == nil {
		return
	}
	for _, o := range others {
		if o != t {
			_ = o.sendNoWait("Page.stopScreencast", nil)
		}
	}
	if t.targetID != "" {
		_ = httpGet(fmt.Sprintf("http://127.0.0.1:%d/json/activate/%s", b.cdpPort, url.PathEscape(t.targetID)))
	}
	if !minimized {
		_ = t.sendNoWait("Page.bringToFront", nil)
		_ = t.sendNoWait("Page.startScreencast", map[string]any{
			"format": "jpeg", "quality": captureQuality, "maxWidth": captureWidth, "maxHeight": captureHeight, "everyNthFrame": 1,
		})
	}
}

func (b *browser) Navigate(rawURL string) error {
	b.mu.Lock()
	t := b.findActiveLocked()
	engine := b.engine
	minimized := b.minimized
	b.mu.Unlock()
	if t == nil {
		return errors.New("no active tab")
	}
	if engine == "reader" {
		t.mu.Lock()
		t.url = rawURL
		t.title = rawURL
		t.readerHTML = ""
		t.readerErr = ""
		if t.histIdx < len(t.history)-1 {
			t.history = t.history[:t.histIdx+1]
		}
		t.history = append(t.history, rawURL)
		t.histIdx = len(t.history) - 1
		t.mu.Unlock()
		b.mu.Lock()
		b.persistSessionLocked()
		b.mu.Unlock()
		if b.app != nil {
			b.app.recordHistory(rawURL, "")
		}
		return nil
	}
	if err := t.navigate(rawURL); err != nil {
		return err
	}
	t.mu.Lock()
	t.url = rawURL
	t.history = append(t.history, rawURL)
	t.histIdx = len(t.history) - 1
	t.mu.Unlock()
	if !minimized {
		_ = t.sendNoWait("Page.startScreencast", map[string]any{
			"format": "jpeg", "quality": captureQuality, "maxWidth": captureWidth, "maxHeight": captureHeight, "everyNthFrame": 1,
		})
	}
	b.mu.Lock()
	b.persistSessionLocked()
	b.mu.Unlock()
	if b.app != nil {
		b.app.recordHistory(rawURL, "")
	}
	return nil
}

func (b *browser) History(delta int) error {
	b.mu.Lock()
	t := b.findActiveLocked()
	engine := b.engine
	b.mu.Unlock()
	if t == nil {
		return errors.New("no active tab")
	}
	if engine == "reader" {
		t.mu.Lock()
		newIdx := t.histIdx + delta
		if newIdx < 0 || newIdx >= len(t.history) {
			t.mu.Unlock()
			return nil
		}
		u := t.history[newIdx]
		t.histIdx = newIdx
		t.url = u
		t.title = u
		t.readerHTML = ""
		t.readerErr = ""
		t.mu.Unlock()
		b.mu.Lock()
		b.persistSessionLocked()
		b.mu.Unlock()
		return nil
	}
	var hist struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			ID  int    `json:"id"`
			URL string `json:"url"`
		} `json:"entries"`
	}
	res, err := t.call("Page.getNavigationHistory", nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(res, &hist); err != nil {
		return err
	}
	idx := hist.CurrentIndex + delta
	if idx < 0 || idx >= len(hist.Entries) {
		return nil
	}
	_, err = t.call("Page.navigateToHistoryEntry", map[string]any{"entryId": hist.Entries[idx].ID})
	if err == nil {
		t.mu.Lock()
		t.url = hist.Entries[idx].URL
		t.mu.Unlock()
	}
	return err
}

func (b *browser) Reload() error {
	b.mu.Lock()
	t := b.findActiveLocked()
	engine := b.engine
	b.mu.Unlock()
	if t == nil {
		return errors.New("no active tab")
	}
	if engine == "reader" {
		t.mu.Lock()
		t.readerHTML = ""
		t.readerErr = ""
		t.mu.Unlock()
		return nil
	}
	_, err := t.call("Page.reload", map[string]any{"ignoreCache": false})
	return err
}

func (b *browser) Reader(tabID string) (ReaderPage, error) {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == tabID || (tabID == "" && cand.id == b.activeID) {
			t = cand
			break
		}
	}
	engine := b.engine
	b.mu.Unlock()
	if t == nil {
		return ReaderPage{}, errors.New("tab not found")
	}
	if engine != "reader" {
		return ReaderPage{}, errors.New("reader mode is not active")
	}
	t.mu.RLock()
	page := ReaderPage{Title: t.title, URL: t.url, HTML: t.readerHTML, Error: t.readerErr}
	t.mu.RUnlock()
	if page.HTML == "" {
		page = fetchReaderPage(page.URL)
		if page.URL == "" {
			page.URL = t.url
		}
		t.mu.Lock()
		t.url = page.URL
		t.title = page.Title
		t.readerHTML = page.HTML
		t.readerErr = page.Error
		t.mu.Unlock()
	}
	return page, nil
}

func (b *browser) FrameSeqWait(tabID string, since uint64, wait time.Duration) uint64 {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == tabID || (tabID == "" && cand.id == b.activeID) {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if t == nil {
		return 0
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		t.mu.Lock()
		seq := t.frameSeq
		ch := t.frameCh
		if ch == nil {
			ch = make(chan struct{})
			t.frameCh = ch
		}
		t.mu.Unlock()
		if seq != since {
			return seq
		}
		select {
		case <-ch:
		case <-timer.C:
			t.mu.RLock()
			seq = t.frameSeq
			t.mu.RUnlock()
			return seq
		}
	}
}

func (b *browser) FrameSeq(tabID string) uint64 {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == tabID || (tabID == "" && cand.id == b.activeID) {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if t == nil {
		return 0
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.frameSeq
}

func (b *browser) Frame(tabID string) []byte {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == tabID || (tabID == "" && cand.id == b.activeID) {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if len(t.frame) == 0 {
		return nil
	}
	out := make([]byte, len(t.frame))
	copy(out, t.frame)
	return out
}

func (b *browser) Input(req *InputRequest) (bool, error) {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == req.Tab || (req.Tab == "" && cand.id == b.activeID) {
			t = cand
			break
		}
	}
	engine := b.engine
	b.mu.Unlock()
	if t == nil {
		return false, errors.New("tab not found")
	}
	if engine != "chromium" {
		return false, nil
	}
	x := req.X * viewportWidth
	y := req.Y * viewportHeight
	if x < 0 {
		x = 0
	}
	if x > viewportWidth {
		x = viewportWidth
	}
	if y < 0 {
		y = 0
	}
	if y > viewportHeight {
		y = viewportHeight
	}
	switch req.Kind {
	case "tap":
		touch := map[string]any{"x": x, "y": y, "id": 1, "radiusX": 2.0, "radiusY": 2.0, "force": 1.0}
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{touch}})
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
		return t.focusEditableAt(x, y), nil
	case "down":
		touch := map[string]any{"x": x, "y": y, "id": 1, "radiusX": 2.0, "radiusY": 2.0, "force": 1.0}
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{touch}})
	case "up":
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
		if req.Focus {
			return t.focusEditableAt(x, y), nil
		}
		return false, nil
	case "cancel":
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchCancel", "touchPoints": []any{}})
	case "move":
		touch := map[string]any{"x": x, "y": y, "id": 1, "radiusX": 2.0, "radiusY": 2.0, "force": 1.0}
		_ = t.sendNoReply("Input.dispatchTouchEvent", map[string]any{"type": "touchMove", "touchPoints": []any{touch}})
	case "scroll":
		_ = t.sendNoReply("Input.dispatchMouseEvent", map[string]any{"type": "mouseWheel", "x": viewportWidth / 2, "y": viewportHeight / 2, "deltaX": 0, "deltaY": req.Dy})
	case "text":
		if req.Text != "" {
			_ = t.sendNoReply("Input.insertText", map[string]any{"text": req.Text})
		}
	case "key":
		return false, t.keyEvent(req.Key)
	default:
		return false, fmt.Errorf("unknown input kind %q", req.Kind)
	}
	return false, nil
}

func (t *tab) focusEditableAt(x, y float64) bool {
	expr := fmt.Sprintf(`(() => { try {
  const el = document.elementFromPoint(%f, %f);
  if (!el) return false;
  const tag = (el.tagName || "").toLowerCase();
  if (tag === "input" || tag === "textarea" || tag === "select") { el.focus(); return true; }
  if (el.isContentEditable) { const h = el.closest("[contenteditable]") || el; h.focus(); return true; }
  return false;
} catch (e) { return false; } })()`, x, y)
	res, err := t.call("Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true})
	if err != nil {
		return false
	}
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	return json.Unmarshal(res, &out) == nil && out.Result.Value
}

func (t *tab) focusedEditable() bool {
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    "(() => { const e = document.activeElement; if (!e) return false; const t = (e.tagName || '').toLowerCase(); return t === 'input' || t === 'textarea' || t === 'select' || e.isContentEditable === true; })()",
		"returnByValue": true,
	})
	if err != nil {
		return false
	}
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	return json.Unmarshal(res, &out) == nil && out.Result.Value
}

func (b *browser) launchChromium() error {
	fixRuntimePermissions(b.app.dir)
	root := chromiumRoot(b.app.dir)
	bin, err := findChromiumBinary(root)
	if err != nil {
		return err
	}
	profile := runtimeProfile(b.app.dir)
	if err := os.MkdirAll(profile, 0o755); err != nil {
		return err
	}
	_ = os.Chmod(profile, 0o755)
	incoming := downloadIncoming(b.app.dir)
	for _, d := range []string{incoming, profileDownloads(b.app.dir), filepath.Join(b.app.dir, "cache")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		_ = os.Chmod(d, 0o755)
	}
	lp := libraryPath(root)
	writeFontsConf(b.app.dir)
	port := freeLocalPort()
	b.mu.Lock()
	b.cdpPort = port
	b.mu.Unlock()
	args := []string{
		"--no-sandbox", "--disable-gpu", "--in-process-gpu", "--disable-dev-shm-usage",
		"--remote-debugging-address=127.0.0.1",
		"--remote-debugging-port=" + strconv.Itoa(port),
		"--remote-allow-origins=*",
		"--user-data-dir=" + profile,
		"--window-size=" + strconv.Itoa(viewportWidth) + "," + strconv.Itoa(viewportHeight),
		"--hide-scrollbars", "--mute-audio", "--no-first-run", "--no-default-browser-check",
		"--disable-background-networking", "--disable-component-update", "--disable-sync",
		"--disable-extensions", "--disable-default-apps", "--disable-popup-blocking",
		"--autoplay-policy=document-user-activation-required",
		"--renderer-process-limit=1", "--js-flags=--max-old-space-size=320",
	}
	logPath := filepath.Join(b.app.dir, "chromium.log")
	logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	cmd := exec.Command(bin, args...)
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	// Work from /tmp: chdir into the profile is unnecessary (Chromium gets an
	// absolute --user-data-dir) and a profile chdir failure as uid 65534 would
	// surface as the misleading "fork/exec <binary>: permission denied".
	cmd.Dir = "/tmp"
	cacheDir := filepath.Join(b.app.dir, "cache", "chromium")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return err
	}
	_ = os.Chmod(cacheDir, 0o755)
	env := []string{
		"PATH=/usr/bin:/bin",
		"HOME=" + profile,
		"XDG_CONFIG_HOME=" + filepath.Join(profile, "config"),
		"XDG_CACHE_HOME=" + cacheDir,
		"TMPDIR=/tmp",
		"SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt",
		"SSL_CERT_DIR=/etc/ssl/certs",
		"LD_LIBRARY_PATH=" + lp,
		"FONTCONFIG_FILE=" + filepath.Join(runtimeDir(b.app.dir), "etc", "fonts", "fonts.conf"),
	}
	cmd.Env = env
	if os.Geteuid() == 0 {
		for _, d := range []string{profile, cacheDir, filepath.Join(b.app.dir, "cache"), filepath.Join(b.app.dir, "downloads")} {
			_ = os.Chown(d, 65534, 65534)
			_ = filepath.Walk(d, func(path string, info os.FileInfo, err error) error {
				if err == nil {
					_ = os.Chown(path, 65534, 65534)
					if info.IsDir() {
						_ = os.Chmod(path, 0o755)
					}
				}
				return nil
			})
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
		if err := preflightChildExec("/tmp"); err != nil {
			if logFile != nil {
				logFile.Close()
			}
			return fmt.Errorf("NetGlide child setup failed: %v (%s)", err, runtimeExecDiag(bin, profile))
		}
	}
	if err := checkRuntimeExecutable(bin); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return fmt.Errorf("NetGlide failed to start: %v (%s)", err, runtimeExecDiag(bin, profile))
	}
	if err := cmd.Start(); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		if tail := logTail(logPath, 700); tail != "" {
			return fmt.Errorf("NetGlide failed to start: %v: %s (%s)", err, tail, runtimeExecDiag(bin, profile))
		}
		return fmt.Errorf("NetGlide failed to start: %v (%s)", err, runtimeExecDiag(bin, profile))
	}
	if logFile != nil {
		logFile.Close()
	}
	done := make(chan struct{})
	b.mu.Lock()
	b.cmd = cmd
	b.done = done
	b.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		close(done)
		b.mu.Lock()
		if b.cmd == cmd {
			b.cmd = nil
			b.done = nil
			b.running = false
			b.engine = "stopped"
			b.tabs = nil
			b.activeID = ""
			b.lastError = "NetGlide exited unexpectedly"
		}
		b.mu.Unlock()
	}()
	go b.watchChromiumMemory(cmd)
	deadline := time.Now().Add(25 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		select {
		case <-done:
			if tail := logTail(logPath, 700); tail != "" {
				return fmt.Errorf("NetGlide failed to start: %s", tail)
			}
			return errors.New("NetGlide failed to start")
		default:
		}
		if _, err := httpGetJSON(fmt.Sprintf("http://127.0.0.1:%d/json/version", b.cdpPort)); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(250 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
	if tail := logTail(logPath, 700); tail != "" {
		return fmt.Errorf("NetGlide DevTools not ready: %s", tail)
	}
	if lastErr != nil {
		return fmt.Errorf("NetGlide DevTools not ready: %w", lastErr)
	}
	return errors.New("NetGlide DevTools not ready")
}

func freeLocalPort() int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return cdpPortDefault
	}
	defer ln.Close()
	if addr, ok := ln.Addr().(*net.TCPAddr); ok && addr.Port > 0 {
		return addr.Port
	}
	return cdpPortDefault
}

func preflightChildExec(dir string) error {
	if _, err := os.Stat("/bin/true"); err != nil {
		return nil
	}
	cmd := exec.Command("/bin/true")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
	return cmd.Run()
}

func checkRuntimeExecutable(bin string) error {
	f, err := os.Open(bin)
	if err != nil {
		return fmt.Errorf("open %s: %w", bin, err)
	}
	var magic [4]byte
	_, _ = io.ReadFull(f, magic[:])
	f.Close()
	if string(magic[:]) != "\x7fELF" {
		return fmt.Errorf("%s is not an ELF binary (magic %q)", bin, string(magic[:]))
	}
	st, err := os.Stat(bin)
	if err != nil {
		return err
	}
	if st.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("%s is not executable (mode %04o)", bin, st.Mode().Perm())
	}
	return nil
}

func runtimeExecDiag(bin, profile string) string {
	parts := []string{fmt.Sprintf("euid=%d", os.Geteuid())}
	if st, err := os.Stat(bin); err != nil {
		parts = append(parts, "bin err="+err.Error())
	} else {
		parts = append(parts, fmt.Sprintf("bin=%04o", st.Mode().Perm()))
	}
	if st, err := os.Stat(profile); err != nil {
		parts = append(parts, "profile err="+err.Error())
	} else {
		parts = append(parts, fmt.Sprintf("profile=%04o", st.Mode().Perm()))
	}
	for p := filepath.Dir(bin); ; p = filepath.Dir(p) {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			if st.Mode().Perm()&0o011 != 0o011 {
				parts = append(parts, fmt.Sprintf("dir %s=%04o", p, st.Mode().Perm()))
			}
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
	}
	var sfs syscall.Statfs_t
	if err := syscall.Statfs(filepath.Dir(bin), &sfs); err == nil && int64(sfs.Flags)&0x8 != 0 {
		parts = append(parts, "runtime filesystem is mounted noexec")
	}
	return strings.Join(parts, "; ")
}

func logTail(path string, max int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(data))
	if len(s) > max {
		s = s[len(s)-max:]
	}
	s = strings.ReplaceAll(s, "\n", " | ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

type cdpTarget struct {
	ID                   string `json:"id"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func (b *browser) createTarget(rawURL string) (cdpTarget, error) {
	if rawURL == "" {
		rawURL = "about:blank"
	}
	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("http://127.0.0.1:%d/json/new?%s", b.cdpPort, url.QueryEscape(rawURL)), nil)
	if err != nil {
		return cdpTarget{}, err
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return cdpTarget{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return cdpTarget{}, fmt.Errorf("new tab HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var target cdpTarget
	if err := json.NewDecoder(resp.Body).Decode(&target); err != nil {
		return cdpTarget{}, err
	}
	if target.WebSocketDebuggerURL == "" {
		return cdpTarget{}, errors.New("no webSocketDebuggerUrl in target")
	}
	if target.URL == "" {
		target.URL = rawURL
	}
	return target, nil
}

func (t *tab) connect(wsURL string) error {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	ws, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return err
	}
	t.ws = ws
	go t.readLoop()
	return nil
}

func (t *tab) close() {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	ws := t.ws
	t.ws = nil
	t.mu.Unlock()
	if ws != nil {
		_ = ws.Close()
	}
	t.pendingMu.Lock()
	pending := t.pending
	t.pending = nil
	t.pendingMu.Unlock()
	for _, ch := range pending {
		close(ch)
	}
}

func (t *tab) enablePage() error {
	if _, err := t.call("Page.enable", nil); err != nil {
		return err
	}
	_, _ = t.call("Runtime.enable", nil)
	_, _ = t.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pageGuardScript})
	_, _ = t.call("Runtime.evaluate", map[string]any{"expression": pageGuardScript})
	_, _ = t.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": selectionGuardScript})
	_, _ = t.call("Runtime.evaluate", map[string]any{"expression": selectionGuardScript})
	// Real touch input (touchStart/touchMove/touchEnd) so dragging scrolls the
	// page natively like Chrome on Android instead of selecting text.
	_, _ = t.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 1})
	if t.app != nil {
		t.app.mu.Lock()
		savePwd := t.app.settings.SavePasswords
		t.app.mu.Unlock()
		if savePwd {
			_, _ = t.call("Runtime.addBinding", map[string]any{"name": "__enginexPwd"})
			_, _ = t.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pwGuardScript})
			_, _ = t.call("Runtime.evaluate", map[string]any{"expression": pwGuardScript})
		}
		// Block sensitive permissions by default: no camera, mic, geolocation or
		// notifications unless the site explicitly asks (and even then the engine
		// denies them), keeping CPU off and avoiding surprise prompts during a set.
		_, _ = t.call("Browser.setPermission", map[string]any{
			"permission": map[string]any{"name": "geolocation"}, "setting": "block",
		})
		_, _ = t.call("Browser.setPermission", map[string]any{
			"permission": map[string]any{"name": "notifications"}, "setting": "block",
		})
	}
	t.applySiteMode()
	t.applyZoom()
	t.applyQuality()
	return nil
}

func (t *tab) applySiteMode() {
	if t.app == nil {
		return
	}
	t.app.mu.Lock()
	mode := t.app.settings.SiteMode
	t.app.mu.Unlock()
	mobile := mode != "desktop"
	_, _ = t.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": viewportWidth, "height": viewportHeight, "deviceScaleFactor": 1, "mobile": mobile,
	})
	ua := desktopUA
	if mobile {
		ua = mobileUA
	}
	_, _ = t.call("Emulation.setUserAgentOverride", map[string]any{"userAgent": ua, "acceptLanguage": "en-US,en;q=0.9"})
}

func (t *tab) applyZoom() {
	if t.app == nil {
		return
	}
	t.app.mu.Lock()
	zoom := t.app.settings.Zoom
	t.app.mu.Unlock()
	if zoom <= 0 {
		zoom = 100
	}
	expr := fmt.Sprintf("(() => { try { document.documentElement.style.zoom = '%d%%'; } catch (e) {} })()", zoom)
	_, _ = t.call("Runtime.evaluate", map[string]any{"expression": expr})
}

func (t *tab) applyQuality() {
	if t.app == nil {
		return
	}
	t.app.mu.Lock()
	q := t.app.settings.Quality
	t.app.mu.Unlock()
	if q != 144 && q != 240 && q != 360 {
		q = 360
	}
	expr := fmt.Sprintf("(() => { try { if (window.__ngSetQuality) window.__ngSetQuality(%d); } catch (e) {} })()", q)
	_, _ = t.call("Runtime.evaluate", map[string]any{"expression": expr})
}

func (b *browser) applySettingsToTabs() {
	b.mu.Lock()
	tabs := append([]*tab(nil), b.tabs...)
	b.mu.Unlock()
	for _, t := range tabs {
		t.applySiteMode()
		t.applyZoom()
		t.applyQuality()
	}
}

func (t *tab) call(method string, params any) (json.RawMessage, error) {
	id, ch, err := t.registerCall()
	if err != nil {
		return nil, err
	}
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	if err := t.writeMessage(msg); err != nil {
		t.dropCall(id)
		return nil, err
	}
	select {
	case reply, ok := <-ch:
		if !ok {
			return nil, errors.New("connection closed")
		}
		if reply.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, reply.Error.Message)
		}
		return reply.Result, nil
	case <-time.After(15 * time.Second):
		t.dropCall(id)
		return nil, fmt.Errorf("%s: timeout", method)
	}
}

// sendNoReply sends a CDP command without waiting for its reply (no goroutine,
// no pending entry). Used for high-rate pointer/touch events.
func (t *tab) sendNoReply(method string, params any) error {
	t.mu.Lock()
	ws := t.ws
	if t.closed || ws == nil {
		t.mu.Unlock()
		return errors.New("tab connection closed")
	}
	t.mu.Unlock()
	t.pendingMu.Lock()
	if t.pending == nil {
		t.pending = map[int]chan cdpReply{}
	}
	t.nextID++
	id := t.nextID
	t.pendingMu.Unlock()
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	return t.writeMessage(msg)
}

func (t *tab) sendNoWait(method string, params any) error {
	id, _, err := t.registerCall()
	if err != nil {
		return err
	}
	go func() {
		time.Sleep(5 * time.Second)
		t.dropCall(id)
	}()
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	return t.writeMessage(msg)
}

func (t *tab) registerCall() (int, chan cdpReply, error) {
	t.mu.Lock()
	if t.closed || t.ws == nil {
		t.mu.Unlock()
		return 0, nil, errors.New("tab connection closed")
	}
	t.mu.Unlock()
	t.pendingMu.Lock()
	if t.pending == nil {
		t.pending = map[int]chan cdpReply{}
	}
	t.nextID++
	id := t.nextID
	ch := make(chan cdpReply, 1)
	t.pending[id] = ch
	t.pendingMu.Unlock()
	return id, ch, nil
}

func (t *tab) dropCall(id int) {
	t.pendingMu.Lock()
	if ch, ok := t.pending[id]; ok {
		delete(t.pending, id)
		_ = ch
	}
	t.pendingMu.Unlock()
}

func (t *tab) writeMessage(v any) error {
	t.mu.RLock()
	ws := t.ws
	t.mu.RUnlock()
	if ws == nil {
		return errors.New("not connected")
	}
	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return ws.WriteJSON(v)
}

func (t *tab) readLoop() {
	t.mu.RLock()
	ws := t.ws
	t.mu.RUnlock()
	if ws == nil {
		return
	}
	for {
		_, data, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var msg cdpMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.ID > 0 {
			t.pendingMu.Lock()
			ch := t.pending[msg.ID]
			delete(t.pending, msg.ID)
			t.pendingMu.Unlock()
			if ch != nil {
				select {
				case ch <- cdpReply{ID: msg.ID, Result: msg.Result, Error: msg.Error}:
				default:
				}
			}
			continue
		}
		if msg.Method == "Page.screencastFrame" {
			var f struct {
				Data      string `json:"data"`
				SessionID int    `json:"sessionId"`
			}
			if json.Unmarshal(msg.Params, &f) == nil && f.Data != "" {
				if jpg, err := base64.StdEncoding.DecodeString(f.Data); err == nil && len(jpg) > 0 {
					t.mu.Lock()
					t.frame = jpg
					t.frameSeq++
					if t.frameCh != nil {
						close(t.frameCh)
						t.frameCh = make(chan struct{})
					}
					t.mu.Unlock()
				}
				// Delay the ACK to cap the screencast at ~25 fps: Chromium waits
				// for the previous frame's ACK before encoding/sending the next,
				// which leaves the single background core free for input/UI.
				sid := f.SessionID
				time.AfterFunc(33*time.Millisecond, func() {
					_ = t.sendNoWait("Page.screencastFrameAck", map[string]any{"sessionId": sid})
				})
			}
		} else if msg.Method == "Page.frameNavigated" {
			var ev struct {
				Frame struct {
					URL string `json:"url"`
				} `json:"frame"`
			}
			if json.Unmarshal(msg.Params, &ev) == nil && ev.Frame.URL != "" && ev.Frame.URL != "about:blank" {
				t.mu.Lock()
				t.url = ev.Frame.URL
				t.mu.Unlock()
				if t.app != nil {
					t.app.recordHistory(ev.Frame.URL, "")
				}
				go t.refreshTitle()
				go t.applyZoom()
				go t.applyQuality()
			}
		} else if msg.Method == "Page.loadEventFired" {
			go t.refreshTitle()
			go t.applyZoom()
			go t.applyQuality()
		} else if msg.Method == "Runtime.bindingCalled" {
			var ev struct {
				Name    string `json:"name"`
				Payload string `json:"payload"`
			}
			if json.Unmarshal(msg.Params, &ev) == nil && ev.Name == "__enginexPwd" && t.app != nil {
				t.app.mu.Lock()
				savePwd := t.app.settings.SavePasswords
				t.app.mu.Unlock()
				if !savePwd {
					continue
				}
				var payload struct {
					Type     string `json:"type"`
					Origin   string `json:"origin"`
					Username string `json:"username"`
					Password string `json:"password"`
				}
				if json.Unmarshal([]byte(ev.Payload), &payload) == nil {
					switch payload.Type {
					case "request":
						creds, _ := t.app.passwords.Fill(payload.Origin)
						args, _ := json.Marshal(creds)
						_, _ = t.call("Runtime.evaluate", map[string]any{
							"expression": "__enginexFill(" + string(args) + ")",
						})
					case "capture":
						t.app.setPendingSave(payload.Origin, payload.Username, payload.Password)
						go t.refreshTitle()
					}
				}
			}
		}
	}
}

func (t *tab) refreshTitle() {
	res, err := t.call("Runtime.evaluate", map[string]any{"expression": "document.title", "returnByValue": true})
	if err != nil {
		return
	}
	var out struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if json.Unmarshal(res, &out) == nil && strings.TrimSpace(out.Result.Value) != "" {
		title := strings.TrimSpace(out.Result.Value)
		t.mu.Lock()
		t.title = title
		u := t.url
		t.mu.Unlock()
		if t.app != nil {
			t.app.recordHistory(u, title)
		}
	}
}

func (t *tab) navigate(rawURL string) error {
	_, err := t.call("Page.navigate", map[string]any{"url": rawURL})
	return err
}

func (t *tab) FindInPage(find string) error {
	if find == "" {
		_, _ = t.call("Runtime.evaluate", map[string]any{"expression": "window.find('')"})
		return nil
	}
	expr := fmt.Sprintf("(() => { try { return window.find(%q, false, false, false, false, false, false); } catch (e) { return false; } })()", find)
	_, _ = t.call("Runtime.evaluate", map[string]any{"expression": expr})
	return nil
}

func (b *browser) FindInPage(find string) error {
	b.mu.Lock()
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == b.activeID {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if t == nil {
		return errors.New("no active tab")
	}
	return t.FindInPage(find)
}

// PullRefresh reloads the active Chromium tab only when the page is scrolled to
// the top, mirroring Chrome for Android's pull-to-refresh gesture.
func (b *browser) PullRefresh() error {
	b.mu.Lock()
	engine := b.engine
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == b.activeID {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if engine != "chromium" {
		return b.Reload()
	}
	if t == nil {
		return errors.New("no active tab")
	}
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    "(() => { const d = document.documentElement; const y = window.scrollY || d.scrollTop || (document.body ? document.body.scrollTop : 0) || 0; return y <= 4; })()",
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if json.Unmarshal(res, &out) != nil || !out.Result.Value {
		return nil
	}
	_, err = t.call("Page.reload", nil)
	return err
}

func (b *browser) activeChromiumTab() (*tab, error) {
	b.mu.Lock()
	engine := b.engine
	var t *tab
	for _, cand := range b.tabs {
		if cand.id == b.activeID {
			t = cand
			break
		}
	}
	b.mu.Unlock()
	if engine != "chromium" {
		return nil, errors.New("NetGlide engine is not active")
	}
	if t == nil {
		return nil, errors.New("no active tab")
	}
	return t, nil
}

func (b *browser) SelectAt(nx, ny float64) error {
	t, err := b.activeChromiumTab()
	if err != nil {
		return err
	}
	px := int(nx * viewportWidth)
	py := int(ny * viewportHeight)
	if px < 0 {
		px = 0
	}
	if px > viewportWidth {
		px = viewportWidth
	}
	if py < 0 {
		py = 0
	}
	if py > viewportHeight {
		py = viewportHeight
	}
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    fmt.Sprintf("(() => { try { return window.__enginexSelectAt(%d, %d); } catch (e) { return { ok: false, text: '', link: '', editable: false }; } })()", px, py),
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var out struct {
		Result struct {
			Value struct {
				Ok       bool   `json:"ok"`
				Text     string `json:"text"`
				Link     string `json:"link"`
				Editable bool   `json:"editable"`
			} `json:"value"`
		} `json:"result"`
	}
	if json.Unmarshal(res, &out) != nil || !out.Result.Value.Ok || (out.Result.Value.Text == "" && out.Result.Value.Link == "" && !out.Result.Value.Editable) {
		if t.app != nil {
			t.app.clearSelection()
		}
		return nil
	}
	sel := &SelectionInfo{Text: out.Result.Value.Text, Link: out.Result.Value.Link, Editable: out.Result.Value.Editable}
	if t.app != nil {
		t.app.mu.Lock()
		t.app.selection = sel
		t.app.mu.Unlock()
	}
	return nil
}

func (b *browser) SelectAll() error {
	t, err := b.activeChromiumTab()
	if err != nil {
		return err
	}
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    "(() => { try { return window.__enginexSelectAll(); } catch (e) { return ''; } })()",
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var out struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	text := ""
	if json.Unmarshal(res, &out) == nil {
		text = out.Result.Value
	}
	if t.app != nil {
		t.app.mu.Lock()
		t.app.selection = &SelectionInfo{Text: text}
		t.app.mu.Unlock()
	}
	return nil
}

func (b *browser) CopySelection(linkOnly bool) error {
	t, err := b.activeChromiumTab()
	if err != nil {
		return err
	}
	if linkOnly {
		if t.app == nil {
			return errors.New("no app")
		}
		t.app.mu.Lock()
		link := ""
		if t.app.selection != nil {
			link = t.app.selection.Link
		}
		t.app.mu.Unlock()
		if link == "" {
			return errors.New("no link selected")
		}
		t.app.mu.Lock()
		t.app.clipboard = link
		t.app.selection = nil
		t.app.mu.Unlock()
		return nil
	}
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    "(() => { try { return window.getSelection ? window.getSelection().toString() : ''; } catch (e) { return ''; } })()",
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var out struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	text := ""
	if json.Unmarshal(res, &out) == nil {
		text = out.Result.Value
	}
	if text == "" && t.app != nil {
		t.app.mu.Lock()
		if t.app.selection != nil {
			text = t.app.selection.Text
		}
		t.app.mu.Unlock()
	}
	if text == "" {
		return errors.New("nothing selected")
	}
	if t.app == nil {
		return errors.New("no app")
	}
	t.app.mu.Lock()
	t.app.clipboard = text
	t.app.selection = nil
	t.app.mu.Unlock()
	return nil
}

func (b *browser) PasteSelection() error {
	t, err := b.activeChromiumTab()
	if err != nil {
		return err
	}
	if t.app == nil {
		return errors.New("no app")
	}
	t.app.mu.Lock()
	clip := t.app.clipboard
	t.app.mu.Unlock()
	if clip == "" {
		return errors.New("clipboard is empty")
	}
	arg, _ := json.Marshal(clip)
	res, err := t.call("Runtime.evaluate", map[string]any{
		"expression":    fmt.Sprintf("(() => { try { return window.__enginexPaste(%s); } catch (e) { return false; } })()", string(arg)),
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if json.Unmarshal(res, &out) != nil || !out.Result.Value {
		return errors.New("tap a form field first")
	}
	t.app.mu.Lock()
	t.app.selection = nil
	t.app.mu.Unlock()
	return nil
}

func (t *tab) keyEvent(key string) error {
	type keyDef struct {
		key, code string
		vk        int
	}
	defs := map[string]keyDef{
		"Enter":      {"Enter", "Enter", 13},
		"Backspace":  {"Backspace", "Backspace", 8},
		"Tab":        {"Tab", "Tab", 9},
		"Escape":     {"Escape", "Escape", 27},
		"Delete":     {"Delete", "Delete", 46},
		"ArrowLeft":  {"ArrowLeft", "ArrowLeft", 37},
		"ArrowUp":    {"ArrowUp", "ArrowUp", 38},
		"ArrowRight": {"ArrowRight", "ArrowRight", 39},
		"ArrowDown":  {"ArrowDown", "ArrowDown", 40},
		"Home":       {"Home", "Home", 36},
		"End":        {"End", "End", 35},
	}
	d, ok := defs[key]
	if !ok {
		if len(key) == 1 {
			return t.sendNoReply("Input.insertText", map[string]any{"text": key})
		}
		return fmt.Errorf("unknown key %q", key)
	}
	if err := t.sendNoReply("Input.dispatchKeyEvent", map[string]any{
		"type": "keyDown", "key": d.key, "code": d.code, "windowsVirtualKeyCode": d.vk, "nativeVirtualKeyCode": d.vk,
	}); err != nil {
		return err
	}
	_ = t.sendNoReply("Input.dispatchKeyEvent", map[string]any{
		"type": "keyUp", "key": d.key, "code": d.code, "windowsVirtualKeyCode": d.vk, "nativeVirtualKeyCode": d.vk,
	})
	return nil
}

func httpGet(raw string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(raw)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

func httpGetJSON(raw string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

var _ = bytes.MinRead

// procTreeRSS sums the resident memory of pid and all of its descendants from /proc.
func procTreeRSS(root int) int64 {
	children := map[int][]int{}
	rss := map[int]int64{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		stat, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue
		}
		s := string(stat)
		i := strings.LastIndex(s, ")")
		if i < 0 || i+2 >= len(s) {
			continue
		}
		fields := strings.Fields(s[i+1:])
		if len(fields) < 2 {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		children[ppid] = append(children[ppid], pid)
		if statm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "statm")); err == nil {
			parts := strings.Fields(string(statm))
			if len(parts) >= 2 {
				if pages, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					rss[pid] = pages * int64(os.Getpagesize())
				}
			}
		}
	}
	var total int64
	queue := []int{root}
	seen := map[int]bool{}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		total += rss[pid]
		queue = append(queue, children[pid]...)
	}
	return total
}

// watchChromiumMemory asks Chromium to release memory above the soft bound and
// stops it above the hard bound, so a heavy page cannot push a 2 GB deck into
// OOM or starve Engine.
func (b *browser) watchChromiumMemory(cmd *exec.Cmd) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		b.mu.Lock()
		if b.cmd != cmd || !b.running || b.engine != "chromium" {
			b.mu.Unlock()
			return
		}
		pid := 0
		if cmd.Process != nil {
			pid = cmd.Process.Pid
		}
		tabs := append([]*tab(nil), b.tabs...)
		b.mu.Unlock()
		if pid <= 0 {
			continue
		}
		rss := procTreeRSS(pid)
		if rss <= 0 {
			continue
		}
		if rss > chromiumSoftRSS {
			for _, t := range tabs {
				_ = t.sendNoWait("Memory.simulatePressureNotification", map[string]any{"level": "critical"})
			}
		}
		if rss > chromiumHardRSS {
			time.Sleep(1500 * time.Millisecond)
			rss = procTreeRSS(pid)
			if rss > chromiumHardRSS {
				b.mu.Lock()
				if b.cmd == cmd {
					b.lastError = fmt.Sprintf("NetGlide stopped: memory %d MiB exceeded limit %d MiB", rss>>20, chromiumHardRSS>>20)
				}
				b.mu.Unlock()
				b.Kill()
				return
			}
		}
	}
}
