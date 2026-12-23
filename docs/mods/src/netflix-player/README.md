# Netflix Player 1.0.0

**Author:** DJPD66 - Piotr D.

Official EngineX OS Mod adding a **separate Netflix Player tile** to **Control Center**.

It overlays the stock **Sampler Volume** tile entry (`SamplerVolumeLevel.qml`), keeping the original
Sampler Volume stepper intact and adding the Browser tile beside it. It does **not** touch
`DayModeEnable.qml`, so it is fully independent of `dual-os-switch` and both Mods can run together.

## What it does

- Opens a full-screen browser overlay without stopping Engine or its audio threads.
- Tap the **Browser** tile when stopped to choose the engine: **Reader** (instant, no download) or
  **NetGlide** (the Chromium-based engine; downloads on first use, then opens full modern web pages).
  Inside the browser's tab bar a **Use NetGlide / Use Reader** button switches engines at any time;
  switching is a safe hibernation (tabs are kept in the session).
- Supports **1 to 2 tabs** (hard limit 2; a third tab is refused by the helper and the `+` button hides).
- Address bar, Back, Forward, Reload, bookmarks, persistent session across reboots and power loss
  (`/data/enginex/mods-state/web-browser/session.json` and `bookmarks.json`).
- Hideable on-screen QWERTY keyboard with Polish letters, digits and URL symbols; types into the
  address bar or forwards text and special keys to the active web page.
- Minimize or close **hibernates**: Chromium is fully stopped (RAM freed), the tabs are saved in the
  session; reopening restores them. Kill does the same. Reader mode also clears its tabs and frees Go
  memory; the small helper stays for the tile/status.
- Channel selector **1–4** (default 1) and volume/mute state stored in `settings.json`. Routing the
  browser audio into the Engine mixer requires the EngineX `browser-in` core hook feature; this Mod
  stores the selection and exposes it to that hook/API (a pure Mod cannot replace the preloaded
  `libengine-ui-hook.so`).

## Browser engine (December 2026)

Two modes are built in:

1. **Reader mode** — zero-download fallback; fetches pages, rewrites them to a safe readable
   HTML subset and renders them with clickable links. Works immediately for articles, text sites,
   documentation and simple forms; JavaScript-heavy sites are not supported in this mode.
2. **Chromium headless mode** — the lightweight `chromium-headless-shell` 150 (Debian trixie armhf,
   December 2026) rendered off-screen and streamed into EngineX QML via DevTools Protocol. Tap
   **Install Chromium engine** once (about 92 MiB / 97 MB download from `deb.debian.org`, SHA-256 verified,
   extracted under `/data/enginex/mods-state/web-browser/runtime`). Afterwards modern sites and
   JavaScript applications work normally, one tab recommended on 2 GB PRIME 4 units.
   The install first checks for connectivity; with no internet it stops before downloading anything
   and the tile shows **No internet — install unavailable** instead of a progress bar.

Midori was removed from Debian and current WebKitGTK on ARMv7 drops JIT/WASM tiers, so it is not a
normal-page engine for 2026. Full Chromium is heavier than `chromium-headless-shell`; the headless
shell is the lightest current Chromium build suitable for an off-screen QML overlay.

## Runtime reuse

If NetGlide (`web-browser`) is installed with its Chromium runtime, this Mod uses that runtime automatically and does not ask to download/install another copy. Only when no NetGlide runtime is present does it download the Chromium headless packages into its own state directory.

## Requirements and limits

- EngineX OS 5.4.0+, `Standard` Performance Mode (Mods are paused in Club/Minimal/Ultra).
- The Mod QML overlays the stock `SamplerVolumeLevel` entry (not `DayModeEnable`), so it is independent
  of `dual-os-switch`; both Mods can be enabled at the same time.
- One tab is recommended on a 2 GB DDR3 PRIME 4 while Engine is playing; **at most 2 tabs** are allowed.
- CPU isolation: `start.sh` pins the helper and its Chromium child to **CPU3** (background
  core, `enginex-background.slice`); CPU0 is ALSA real-time audio and CPU1-2 are Engine UI/waveform,
  so the browser is kept off the audio core. QML frame decoding still runs in the Engine UI process.
- The helper listens only on `127.0.0.1:17849` and rejects non-loopback Host/Origin requests.
- The Chromium runtime is extracted into Mod state and runs without root privileged sandbox flags;
  only open pages you trust. Audio from the page is muted by default until the core audio hook is
  available, so it cannot disturb the DJ mix.
- Disk use stays low: each `.deb` is unpacked in-process and deleted right after extraction, so peak
  usage is the extracted runtime plus one archive, not all ~92 MiB of packages at once. An install cut
  short (power loss, a killed process, a corrupted run) leaves no completion marker; the Mod removes the
  partial runtime automatically at the next install attempt and at helper startup, so no space is
  stranded. Tradeoff: an interrupted install does not resume, the next attempt re-downloads everything.
- CPU and RAM limits: the helper and Chromium are pinned to **CPU3** (one background core, not CPU0
  audio or CPU1-2 UI), run at `nice 10` / best-effort I/O, and the helper has Go `GOMEMLIMIT=96MiB`
  (reader mode). Chromium gets `--renderer-process-limit=1` and a 320 MiB V8 heap limit; a watchdog
  checks its process-tree RSS every 3 s. Above **420 MiB** it sends CDP memory-pressure (GC) to
  renderers; above **548 MiB** it retries pressure and, if still over, stops Chromium (Engine keeps
  playing). A crashed Chromium is reported as stopped and can be restarted from the tile.
- On-screen keyboard: it auto-opens when the address bar gets focus and when a tap focuses an
  `<input>`, `<textarea>`, `<select>` or contenteditable field in Chromium; the ⌨ button still toggles
  it manually and Hide closes it. Reader mode has no web form fields, so only the address field
  triggers auto-open there.
- Touch input: the page area forwards the deck's touchscreen to Chromium as real CDP touch events
  (`Input.dispatchTouchEvent`: touchStart/touchMove/touchEnd, touch emulation enabled), so a tap is a
  click, dragging/swiping scrolls the page natively like Chrome on Android, and a focused form field
  opens the on-screen keyboard. A mouse wheel also scrolls.

## Audio

This is a pure Mod: it cannot replace the preloaded `libengine-ui-hook.so`, so it cannot inject page
audio into an Engine mixer channel on its own.

- Page audio is **muted by default** (`--mute-audio`) so it can never disturb the DJ mix.
- The **channel 1–4 selection is stored** and published, ready for a core `browser-in` capability.
  No mixer routing happens without that core feature.
- **If the `browser-in` core hook is present**, the Mod detects it at startup and routes the browser
  into the selected channel automatically, with no change to your saved settings.

Why a Mod alone cannot route audio: it would need a kernel loopback (`snd-aloop`, root-only to load)
plus an ALSA routing change under `/etc` (not writable by the unprivileged helper, uid 65534). On
PRIME 4 Gen1 there is also no aux-input stage to repurpose — the existing aux hook (`HF_AUX_INPUT` in
`engine_ui_hook.c`) is SC LIVE 4 only.

## Video / YouTube

- **Reader mode cannot play video** (it renders a readable HTML subset only).
- Chromium mode disables autoplay (`--autoplay-policy=document-user-activation-required`) so a
  video never starts by itself, and injects a guard before page load that:
  - asks YouTube to stay at **240p (`small`)** by default (best effort; re-applied every few seconds and on navigation);
  - prefers **H.264** like h264ify/enhanced-h264ify: when H.264 MSE is available it rejects
    VP8/VP9/AV1 in `MediaSource.isTypeSupported` / `canPlayType`, so YouTube falls back to AVC
    instead of software VP9/AV1.
- Other portals have no portable quality API; the guard cannot force their resolution.
- Chromium renders at 854×480 (matching a 480p viewport and capture), JPEG quality 45; QML scales
  the image with `smooth: false` to cut scaling cost. The frame timer is **adaptive**: it starts at
  40 ms (~25 fps), speeds up to 33 ms (~30 fps) while fetch+decode stays fast, and slows down to as
  much as 120 ms when the image load is slow or errors — this keeps the UI cores (CPU1–2) from being
  overloaded during a video while still giving smooth playback when the deck can afford it. On a
  static page the helper simply returns the same last frame (no Chromium re-encode).
- Still, this is software decoding on a 32-bit Cortex-A17 with audio muted (the core audio hook is
  not present). **240p is the default and the realistic smooth mode**, with 144p as an even lighter
  fallback; 480p/360p are not forced and depend on the site/codec. CPU3 pinning and the RSS watchdog
  (420/548 MiB) keep a video page from starving the DJ mix or pushing the deck into OOM.

## Chrome-like controls, site mode and zoom

- **Home** button (`⌂`) opens the start page **https://www.google.com/**; the address bar also uses
  Google search. HTTPS is supported by Chromium; the helper passes `SSL_CERT_FILE` /
  `SSL_CERT_DIR` pointing at the deck's `/etc/ssl/certs` so HTTPS sites verify normally.
- **⋮ Settings** includes an **About** section (English): Web Browser 1.0.0, author DJPD66 - Piotr D.,
  license GPL-3.0-or-later, and a note that NetGlide is based on Chromium (Chromium headless shell,
  BSD-style licenses). It also includes:
  - **Zoom 50–200%** (`−` / `+` in steps of 10); applies `document.documentElement.style.zoom` to
    open Chromium tabs and scales the Reader text. The value is stored in `settings.json`.
  - **Site mode**: **Portable** (default — Android mobile User-Agent and mobile viewport, like Chrome
    on Android) or **PC** (desktop User-Agent/layout). Switching applies immediately to open tabs via
    CDP `Emulation.setDeviceMetricsOverride` + `setUserAgentOverride`.
  - History, clear browsing data, current download folder (see below).
- **Video quality limits (best effort; every site has its own API):**
  - YouTube: forced toward **240p (`small`)** and H.264 over VP9/AV1.
  - Vimeo: embedded players get `quality=240p` (URL parameter) and `player.setQuality('240p')` if present.
  - Dailymotion: embedded players get `quality=240` and `player.setQuality('240')` if present.
  - Twitch / JW Player: tries the low-quality API (`__twitchPlayer.setQuality('360p30')`,
    `jwplayer().setCurrentQuality(0)`) when the site exposes it.
  - Known video hosts (YouTube, Vimeo, Dailymotion, Twitch, Facebook, Instagram, TikTok, Reddit,
    X/Twitter, Wistia) get an h264ify-style preference: VP8/VP9/AV1 are hidden when H.264 MSE is
    available.
  - Other sites have no portable quality API; autoplay is off, capture is 854×480 JPEG q45 and the
    adaptive 25–30 fps timer plus CPU3/RAM watchdog keep a heavy page from hurting Engine.

## More Chrome for Android features

- **Search engine**: Google (default), DuckDuckGo or Bing in ⋮ Settings; used for address-bar search
  (the Home button still opens https://www.google.com/).
- **Bookmark manager**: ⋮ Settings lists saved bookmarks — tap to open, × to remove, or clear all.
- **Pull to refresh**: swipe down on a page that is at the top to reload it (Chrome gesture). The
  reload button in the header now uses a drawn Canvas icon so it never depends on a font glyph.
- **Clear on exit**: optional toggle in ⋮ Settings — explicit Kill clears history, cookies, cache and
  the saved tab session (passwords and bookmarks are kept). Minimize/hibernate never clears anything.
- **HTTPS indicator**: the address bar shows a lock for https://, a warning for http:// and a
  magnifier for search/plain input.
- **Text selection and clipboard**: long-press (~0.5 s) on page text selects the word under the finger
  and opens a small menu: **Copy**, **Copy link** (when the touch is on a link), **Select all**,
  **Paste** (into the focused form field) and **Cancel**. A **Paste** key on the on-screen keyboard
  inserts the internal clipboard into the address bar (when it has focus) or into the focused form
  field. Selection is done in the top page via injected JS (`caretRangeFromPoint`), no extra
  background CPU; clipboard lives in helper RAM while the helper is running.

## Password manager, find in page and permissions

- **Password manager** (device-bound key, no Google account):
  - When you submit a login form on a secure page (HTTPS, or http only for localhost), a banner asks
    whether to save the password for that origin. Approving stores it encrypted with AES-256-GCM in
    `passwords.json` (file mode 0600); the 32-bit key is generated once per device (`passwords.key`).
    Each ciphertext is bound to `origin\0username` via AAD, so a saved password cannot be replayed on a
    different site.
  - On later visits to the same origin, the saved username/password are offered for autofill (only in
    the top frame, never in cross-origin iframes). You can view, delete individual entries, or clear
    all saved passwords from **⋮ Settings → Saved passwords**.
  - No master PIN is required by default; the key is tied to the device file. If you share the deck,
    clear passwords before handing it over.
  - Passwords are **not** cleared by "Cookies & site data" alone — use **Clear all passwords** or
    "Clear everything" to remove them.

- **Find in page**: tap the magnifying-glass button in the header (between address bar and ⋮) to open
  a find bar; type to highlight matches on the current Chromium page.

- **Permissions blocked by default**: geolocation and notifications are denied to every site
  (CDP `Browser.setPermission` set to `block`). Camera and microphone are already unusable because page
  audio is muted and no media-input hook exists. This keeps CPU off and avoids surprise prompts during a
  DJ set.

## Browser settings: history and clearing data

Tap **⋮** in the Browser header to open the Chrome-style settings panel:

- **History**: every normal navigation is stored in `history.json` (last 250 entries, newest first).
  Tap an entry to reopen it, tap **×** to remove it, or use **Clear history only**. Chromium page
  navigations (links clicked inside pages) are recorded too; `about:blank`/`data:` are ignored.
- **Clear browsing data**: choose any combination of:
  - **History** — clears the helper history (and removes `history.json`);
  - **Cookies & site data** — stops Chromium if running and deletes its profile (cookies, logins,
    localStorage, IndexedDB, service-worker/site data, cache); history/bookmarks/downloads stay;
  - **Cache** — removes only Chromium cache directories (Cache, Code Cache, GPUCache, shader cache);
  - **Tabs / session** — closes open tabs and removes `session.json`;
  - **"Clear everything"** (All) — all of the above **plus all saved passwords**.
  Chromium is always hibernated first, so a clear cannot race the running browser or corrupt its
  profile; if tabs/session were not cleared and the browser was open, it is started again and the
  saved tabs are restored.
- Bookmarks remain managed by the ★ button; the current download folder is shown in the panel.

## Downloads and path picker

- Chromium downloads are first written to a private staging folder under Mod state
  (`/data/enginex/mods-state/web-browser/downloads/incoming`), owned by uid 65534. The helper then moves
  each finished file into the folder you select.
- Tap **DL** in the browser header to choose a folder. The picker lists only mounted user volumes from
  `/proc/self/mountinfo` under `/media/` or `/mnt/` and lets you navigate their subfolders; it excludes
  `/media/az01-internal` and all system paths, and rejects symlinks escaping the volume. A download that
  arrives before a folder is selected stays in staging and the header shows a notice until you choose.
- Selected folder is stored in `settings.json` (`downloadDir`); if the drive is unplugged the file stays
  pending until a valid folder is chosen. Existing files are never overwritten — a ` (1)` suffix is added.
- Navigation to `file:`, `chrome:` and `javascript:` URLs is refused by the address helper (treated as a
  search), so the deck's local files cannot be opened from the address bar.

## Install

Web Console → **Mod Hub** → upload `web-browser-1.0.0.tar.gz` → enable → open **Control Center →
Browser** → tap **Install Chromium engine** once for full December 2026 compatibility.

## Uninstall

Disable/remove in **Mod Hub**. State and the downloaded runtime can be removed by deleting
`/data/enginex/mods-state/web-browser`.

## Shared audio routing settings (headphones / slip / mixer) and what the EngineX core author must add

All three media Mods (`web-browser`/NetGlide, `youtube-player`, `netflix-player`) store the same audio
routing fields in their own `settings.json` and expose them in `/status`:

- `settings.audioMode`: `muted` (default), `headphones`, `slip`, `mixer`
- `settings.channel`: `1..4` (mixer input channel when `audioMode = mixer`)

Today the Mods keep page audio muted so a browser/player can never disturb the DJ mix. To make the
audio actually audible, the **EngineX core author** should add one shared `media-in` feature (do not
patch per-Mod binaries and do not touch the real-time audio thread):

1. Create a per-app PCM sink owned by the core, e.g. a FIFO/socket
   `/run/enginex/media-in/<mod-id>.pcm` for `web-browser`, `youtube-player`, `netflix-player`
   (48 kHz, stereo, s16le interleaved). The core creates the FIFO/socket before the Mod starts and
   reads/discards when nobody is routed.
2. Mods detect the sink; when present and `audioMode != muted` they write decoded page/video audio
   to it (or the core captures the Chromium/app audio through a PulseAudio/PipeWire null sink and
   maps it to the same virtual source). Keep capture off the ALSA real-time core (CPU0).
3. Add routing modes in the core mixer:
   - `headphones`: both headphone channels get the app audio (normal listening);
   - `slip`: one headphone channel gets the app audio (e.g. Netflix/YouTube) and the other keeps
     the club/cue mix — the left/right assignment must be configurable, default app on left,
     club/cue on right, without changing the master/booth mix;
   - `mixer`: inject the app audio into Engine mixer channel 1–4 selected by `settings.channel`,
     following the existing mixer gain/EQ/fader path.
4. Expose one core API/HTTP endpoint (`GET /api/media-in`, `POST /api/media-in`) that reports the
   detected sinks and active mods and accepts `{modId, mode, channel}` so the core UI can also change
   routing; verify the Mod's `/status` still wins when changed in the Mod settings.
5. Safety contract: the core must never block the audio thread waiting for a Mod sink; if a Mod
   stalls, drop/silence its source and keep Engine playing. Limit each source to one reader, mix at
   most the three media sources, and meter/clip them independently.

The Mods do not modify `libengine-ui-hook.so`; this is left for the core author as requested above.

## DRM limitation

Netflix requires proprietary Widevine DRM. This open-source Mod does not ship Widevine and cannot decrypt Netflix content without a Widevine-capable runtime provided by the core/platform; the window remains a safe shell with audio routing settings.

