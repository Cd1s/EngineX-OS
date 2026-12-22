# Web Browser 1.0.0

Official EngineX OS Mod adding a **Browser** tile to **Control Center**.

## What it does

- Opens a full-screen browser overlay without stopping Engine or its audio threads.
- Supports **1 to 4 tabs** (tab limit configurable from the UI through the helper API; default 4).
- Address bar, Back, Forward, Reload, bookmarks, persistent session across reboots and power loss
  (`/data/enginex/mods-state/web-browser/session.json` and `bookmarks.json`).
- Hideable on-screen QWERTY keyboard with Polish letters, digits and URL symbols; types into the
  address bar or forwards text and special keys to the active web page.
- Minimize hides the overlay and pauses frame streaming; Close/Kill stops the browser process and
  frees its memory; Start launches it again from the saved session.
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

Midori was removed from Debian and current WebKitGTK on ARMv7 drops JIT/WASM tiers, so it is not a
normal-page engine for 2026. Full Chromium is heavier than `chromium-headless-shell`; the headless
shell is the lightest current Chromium build suitable for an off-screen QML overlay.

## Requirements and limits

- EngineX OS 5.4.0+, `Standard` Performance Mode (Mods are paused in Club/Minimal/Ultra).
- The Mod QML overlays the stock `DayModeEnable` entry, so it conflicts with `dual-os-switch` if both
  are enabled: the browser Mod takes precedence while enabled; disable it to get Dual OS back.
- One tab is recommended on a 2 GB DDR3 PRIME 4 while Engine is playing; up to 4 tabs are allowed.
- The helper listens only on `127.0.0.1:17849` and rejects non-loopback Host/Origin requests.
- The Chromium runtime is extracted into Mod state and runs without root privileged sandbox flags;
  only open pages you trust. Audio from the page is muted by default until the core audio hook is
  available, so it cannot disturb the DJ mix.

## Install

Web Console → **Mod Hub** → upload `web-browser-1.0.0.tar.gz` → enable → open **Control Center →
Browser** → tap **Install Chromium engine** once for full December 2026 compatibility.

## Uninstall

Disable/remove in **Mod Hub**. State and the downloaded runtime can be removed by deleting
`/data/enginex/mods-state/web-browser`.
