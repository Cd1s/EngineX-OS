<div align="center">

<img src="./docs/assets/hero-banner.svg" alt="EngineX OS 5.3.0.5" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-00e676?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="繁體中文"></a>

<br>

**[Features](#features)** · **[Download & Install](#install)** · **[Screenshots](#gallery)** · **[Benchmarks](#benchmarks)** · **[Sponsor](#sponsor)**

**Online User Guide**: <https://enginexdj.com> · **Roadmap**: <https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.3.0.5** is a custom system built on the official Engine OS 5.3.0+ base for all 16 Denon DJ, Numark, and Rane standalone units:

| Generation | Architecture | Models (board) |
| :--- | :--- | :--- |
| First generation, 8 models | 32-bit (ARM) | `SC5000 Prime` (JP07) · `SC5000M Prime` (JP08) · `PRIME GO` (JP11) · `SC6000 Prime` (JP13) · `SC6000M Prime` (JP14) · `PRIME 4` (JC11) · `PRIME 2` (JC16) · `Mixstream Pro` (NH08) |
| Second generation, 6 models | 32-bit (ARM) | `PRIME 4+` (JC11S) · `PRIME GO+` (JP11S) · `SC LIVE 2` (JP20) · `SC LIVE 4` (JP21) · `Mixstream Pro Go` (NH10) · `Mixstream Pro+` (NH08S) |
| Second generation, 2 models | 64-bit (ARM64) | `PRIME 4 G2` (JP24) · `Rane SYSTEM ONE` (RMZ2) |

All 16 models use unified `*-Update.img` packages. First-generation units install directly from a USB drive; second-generation units run `EngineX-Installer` over USB once to unlock the `.img` update chain and update from a USB drive or on-screen OTA from then on (see [How to Install & Update](#install)).

---

<a id="features"></a>

## Core Features

- **4-Part Stems**: swipe left on a local, rekordbox-folder, or streaming track to split Vocals, Melody, Bass, and Drums into `Stems` (streaming taps use an empty deck first so cued tracks stay untouched). Control stems from Performance Pads or channel EQ knobs (`Profile → Playback → Stems EQ Mode` or `Shift + Cue`). Runs on the deck alone (basic quality) or over LAN on a computer running `htdemucs` (`PRIME 4 G2` and `SYSTEM ONE` use stock Stems Pro for both local and streaming tracks, with `Stems EQ Mode` enabled).
- **7 Streaming Services & WebDAV/NAS**: TIDAL, NetEase Cloud Music, Spotify, Deezer, SoundCloud, Beatport, and `Apple Music (EngineX)` (alongside stock `Apple Music`) appear in `Sources` with phone QR sign-in, FLAC / 320 kbps selection (`Settings → Services → Streaming Quality`), per-service caching, cross-source search in `Profile → Library → OmniSource (Drives in Streaming)`, and a playlist Sort button across all 16 models. `Settings → Services → Cloud` manages named `WebDAV` and `NAS` servers (each listed separately in `Sources` and shared over Engine Link), and `Settings → Device → Copy logins from another deck` transfers logins and servers via `Device code`.
- **Rekordbox USB & Pro DJ Link**: reads rekordbox 5/6/7 USB drives (`FAT32`, `exFAT`, `NTFS`, and Mac `HFS+` read-write; `APFS` unsupported) immediately at mount—showing `Device Library` lists right away and completing `OneLibrary` import in the background while playing—with artwork read in place, automatic Hot Cue / Memory Cue / Loop write-back, `Genre` / `Label` / `Comment` editing in `Track Info`, Engine's `Stems` row at the top of each `Three Folders` folder, and `Profile → Library → rekordbox Library View` (`Three Folders`, `Merged`, `Device Library`, `OneLibrary`). `Settings → Services → Pro DJ Link` connects CDJs and rekordbox 7 (`Export` mode with `LINK`), loads grids and cues on demand, shares USB/SD drives, hands over `MASTER`, and displays CDJ or linked EngineX waveforms on shadow lanes or console `Line In` channels.
- **Views, Waveforms & 4 Languages**: `Layout → ENGINEX VIEW PRESET → Show Linked Player` (`Off / On`) switches standalone players between stock layout and linked waveforms (`Layout → PERFORMANCE LAYOUT → Waveforms` switches live between `2 Waveforms` Paired Player and `4 Waveforms` 4 Decks, with `Show Console` or `Share Decks`), while 4-channel consoles use `Linked View` (`Stock / Line In`). Includes `View 1`–`View 5`, `UI Scale`, `Cue Countdown`, `Dual-Column Browser` (`Genre`, or the active `Year` / `Date Added` / `Comment` sort), `Beat Jump Pad Bank` (`Shift + LOOP` on players, Off by default), `Denon` / `RGB` / `3-Band` waveforms (`Profile → Display → Waveform Style`), and live English, 简体中文, 繁體中文, and Español switching (`Settings → Device → Language`).
- **Audio, Protection & Web Console**: includes `Profile → Safety → Drive Removal Protection` (keeps playing cached local tracks up to 150 MiB on `Eject anyway` or pull), `Master Soft Clipper`, `Auto-Gain`, Gen-1 `Profile → Playback → Hi-Fi Output`, `Fader Echo`, `Crossfader Reverse` on `PRIME 4 G2` (`Settings → Mixer`), `PRIME 4` `(PX)` effects, channel `FILTER` knob `Color FX Style`, double-tap FX `Frequency` reset to `All Bands`, `SC LIVE 2/4` on-screen FX routing target badge, `PX Delay Time Mode`, `Smart Sync`, 21 real-time DSP guards, 1 Gbps Ethernet, and `:8080` Web Console (Wi-Fi Music Drop, track relocate, Icecast WAV / Shoutcast AAC `Live Stream`, `Audio underruns (xruns)`, and Mod Hub with `minimal-club-mode`).

---

## What's New in 5.3.0.5 r2 (Built on 5.3.0.5 Base)

EngineX OS `5.3.0.5 r2` (tag `v5.3.0.5-r2`, version `5.3.0.5`) builds on `v5.3.0.5-r1` (`EngineX-Installer` native USB/LAN flashing with `SHA256SUMS.txt.sig` verification, `Restore-Official-Firmware`, writable `HFS+`, CDJ-3000 & rekordbox 7 Pro DJ Link, 1 Gbps Ethernet, `Bluetooth` output routing, Spanish UI, `Copy settings from another deck`, `Mixstream` & `(PX)` FX controls, `Remote access`, and Mod Hub). Everything added or changed since r1 falls into four lists:

### 1. Official Engine OS 5.3.0 Bugs Fixed

- **Unplayable Mac-synced paths (#322, #336)**: normalizes NFD/NFC accented/non-Latin characters and resolves trailing-space and FAT 8.3 paths at mount so stock Engine does not show valid tracks red.
- **Database chain, snapshot & `hm.db` fixes (#336)**: repairs broken playlist chains, orphan/duplicate `PlaylistEntity` rows, lagging `sqlite_sequence` counters, empty 0-playlist library wipes (via crash-safe snapshots), corrupt `hm.db` mounts, and bloated `hm.db` tombstones; restores Engine DJ Desktop 5.0.0 stripped playlists (`isPersisted=0`), migrates `OverviewData/<old-uuid>/*.rgb` after twin-drive UUID resets, and localizes offline-downloaded Dropbox tracks.
- **Waveform, session & audio bugs (#309, #336)**: fixes intermittently blank zoomed waveforms (`m_waveformBuilderStarted` / `RMSNodeCache`), long-session UI slowdown (`BreadcrumbStackView` leaks & unscaled artwork), FLAC false-sync mid-track silences, Auto-Loop Sync beat-grid wrap drift, TIDAL refresh-dropout logouts, Engine 5.0 artwork migration stalls, 4 s USB recorder buffer stalls (raised to 24 s), master `NaN`/`Inf` silence and ALSA `-EBADFD` hangs, Wi-Fi `pwr_save=1` dropouts, false Instant Double `"Streaming quality mismatch"` on `TrackLength=0`, `Hide Title/Artist` disabling physical Stems controls, and embedded `SearchRestraintRoles` resets after reboot.
- **Eject prompt, peer reconnect, layer-switch stutter, temp safety & crash dumps**: fixes overlapping `EjectDialog` failures hiding `"Failed to eject"`, retries lost `JsonRetriever` Link state registration after peer restarts, stops 4-Deck / 2-Deck Split layer switches from rebuilding 299–497 QML objects per press, lets `Drive Removal Protection` keep playing cached tracks after `Eject → Eject anyway` while removing per-2-MiB `fdatasync` stalls on temp copies, and keeps core dumps active when `/data/coredumps.enabled` exists.

### 2. EngineX Fixes

- **Stock service boxes & Mode C `/data` storage (#323, #244, #291, #353, #355)**: preserves stock `Apple Music`, `Amazon Music`, and `Dropbox` alongside `Apple Music (EngineX)`, fixes false first-boot crash fallbacks with `/run/enginex/guard`, grows `PRIME 4 G2` and `SYSTEM ONE` `64 MiB` `/data` partitions online to ~20.8 GiB, and adds full-disk settings backstops and safe macOS USB write retries.
- **Rekordbox, HFS+ eject & temp cleanup (#253, #301, #328)**: serves rekordbox `PIONEER/Artwork` covers in place with zero files copied at insert, runs idle background imports without stalling playback or synthetic-unmounting read-write HFS+, clears 5 s killed-job locks, drops cancelled on-demand lookups across all three single-flight maps, skips unnecessary `edisksd-hook` database reopens/helper spawns on Eject, marks pulled HFS+ drives clean after one passing `fsck.hfsplus -n -f`, cleans empty stale `/media/<label>` folders, carries back `/data` cues from read-only periods on next writable insert, and stops `stream-sync` 5-min cleanup from deleting active/recent (<15 min) temp track copies.
- **Shadow decks, Instant Double, motorized `Stop Time` & Stems (#346, #329, #197)**: skips silent shadow copies in 4-Deck and 2-Deck Instant Double (`SYNC`-hold or `LOAD`/browse double-press switches to the partner drive and restores browse source without requiring `Source` first, skipping absent 3–4 slots on 2-deck peers in `1.3–1.7 s`), fixes `SC5000M` / `SC6000M` motorized platter `Stop Time` braking in `Show Linked Player` (`4 Decks` and `Paired Player`) (#329), generates progressive streamed RGB overviews with title/fingerprint-cached shadow fills, mirrors live source beat-grid edits and active/exited loops on shadow decks, glides `PhaseMeter` lead bars smoothly, removes CPU3 `SCHED_IDLE` gating from LAN Stems, and finishes Stems on-deck if the LAN renderer drops mid-track.
- **UI, TIDAL & hardware polish (#316, #325, #326, #332, #337, #344)**: atomic single-tap settings, `Dual-Column Browser` showing `Genre` (or `Year` / `Date Added` / `Comment` sort), 404 streamed cover-miss caching, `SC LIVE 2` 4-pad `STEMS` on Bank 1, removal of unsupported Stems swipes and stuck `"Download failed"` badges on real TIDAL accounts (HTTP 502 on upstream errors), waveform-only browser preview taps, localized `:8080` login errors, ~0.5 s hardware `Pad LED Brightness`, persisted Wi-Fi/Bluetooth off state, `Smart Sync` preserving manual pitch range, `minimal-club-mode` 1.2.2 reboot persistence, pre-NTP redacted logs, and ghost Link peer pruning.

### 3. New in r2

- **`Profile → Safety → Drive Removal Protection`** (`On` by default, also in `:8080` Web Console `Deck → Library, network & system`): keeps loaded local tracks up to 150 MiB playing from `/data/inMusicTempFiles` (`min(256 MiB, /data ÷ 4)` free headroom) when confirming `Eject → Eject anyway` or pulling the drive.
- **`Layout → ENGINEX VIEW PRESET → Show Linked Player`** (standalone players): single `Off / On` toggle whose `2 Waveforms` vs. `4 Waveforms` setting under `Layout → PERFORMANCE LAYOUT → Waveforms` switches live between Paired Player and 4 Decks, paired with `Show Console`, `Share Decks`, and console `Linked View → Line In` (#329).
- **`Settings → Services → Cloud → WebDAV` (`WebDAV Servers`) & `NAS` (`NAS Servers`) (#335)**: multi-server lists (QR or `Enter manually`, synced with `:8080` `Music → Network source`) with individual `Sources` entries and `Settings → Device → Copy logins from another deck` + `Undo copied logins`.
- **Rekordbox views, folder `Stems` row, cue write-back & `Track Info` edits (#314, #321, #327)**: `Profile → Library → rekordbox Library View`, Engine's `Stems` row at the top of each `Three Folders` folder, automatic/on-eject/manual cue & loop write-back, and on-deck `Label` / `Comment` / `Genre` editing.
- **FX reset, routing badge, Shoutcast AAC, pad bank, sort/icons, xruns & 64-bit Batch 1 (#138, #235, #261, #276, #286, #305, #317, #345)**: double-tap FX `Frequency` reset to `All Bands`, `SC LIVE 2` / `SC LIVE 4` on-screen FX routing target badge (`1`–`4` / `Main` / `–`), `:8080` Live Stream `Shoutcast (AAC)` mode (`128` / `192` default / `320 kbps` on `port + 1`, Shoutcast 2 stream ID in username, live title updates), `Layout → ENGINEX VIEW PRESET → Beat Jump Pad Bank` (`Shift + LOOP` on players), streaming playlist Sort button & per-track service icons, `:8080` `Audio underruns (xruns)` counter, and `PRIME 4 G2` / `SYSTEM ONE` `Profile → Playback → Stems EQ Mode`, streaming Stems Pro, 21 DSP guards, plus `PRIME 4 G2` `Crossfader Reverse` (`Settings → Mixer`) and `Line In` linking.

### 4. Faster in r2

- **LAN computer Stems (#197)**: **6:33 (393 s) track in 74.8 s (~5.3× real time, 16,916 AAC packets encoded by the computer)** on a **real SC5000 + Mac mini**; **35.0–37.9 s vs. 101.5–103.0 s (`2.7×–2.9×` faster)** for a 5-min track and **24.4× vs. 8.1× Go helper speed (`3×` faster)** on a **build-host deck-speed replica (18% ARM core)**.
- **Rekordbox USB & HFS+ mounts (#253, #301, #321)**: on a **real SC5000**, a dual-library HFS+ stick mounts 24 tracks / 6 lists in **545 ms**, in-place covers eliminate a **~20-minute (2,267 files @ 1.8/s)** background cover copy, 6k-track cold on-demand Link load runs in **1.5 s** (**1.3 ms** overview), and unchanged cue check drops from **1.9 s → 125 ms**. On a **build-host deck-speed replica**: pulled 256 GB HFS+ marks clean in **6 ms** (mounts RW in **10.0 s** vs. >17 s failure), unchanged re-inserts drop to **205–917 ms** (2.4k/6k HFS+/exFAT/FAT32; **1,027–1,110 ms vs. 7,810 ms** with covers, 0 background cover jobs), 6k cold first track load drops **424.2 → 336.2 ms (HFS+)** / **586.7 → 500.4 ms (FAT32)**, and SQLCipher cue write-back re-encrypts **0.4%–1.0%** of pages (**1,981–4,768 ms** vs. **2,517–5,449 ms**).
- **Drive Eject latency**: immediate unmount vs. 30 failed retries over 40 s (`target is busy`) on a **real SC5000**; **2–5 ms (0 spawns)** vs. **585 ms** in-sync hook and **201–220 ms** vs. **583+ ms** pending-cue loopback write-back on a **build-host mount replica**.
- **Layer switches, `PhaseMeter` & database/cover cache**: QML rebuilds drop **315–497 → 0–3 objects** (`4-Deck 4 Waveforms` switch **785.5 → 135 ms, `5.8×` faster** at 18% CPU in the **Engine sandbox**); median shadow lead-bar lag drops **831.1 → 55.0 ms (`15.1×` lower)** in a **2-unit Engine twin**; 25k-tombstone `hm.db` attach drops **73.20 → 3.77 ms (`19.4×` faster)**; missing streamed cover requests drop **160/min → 0/min**; and `Pad LED Brightness` responds in **~0.5 s vs. up to 10 s**.

---

<a id="gallery"></a>

## On-Deck Screenshots

<table>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/12-4deck-shadow.png" width="100%" alt="Linked 4-Deck View & Shadow Waveforms"><br>
<b>Linked 4-Deck View & Shadow Waveforms</b><br>
<sub>Local dual-layer decks paired with live shadow waveforms from a linked player</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/22-paired-player.png" width="100%" alt="Paired Player 2-Deck View"><br>
<b>Paired Player 2-Deck View (SC5000 / SC6000)</b><br>
<sub>Your active layer on top and the partner player's active layer below</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/01-deck-stems-official-pads.png" width="100%" alt="4-Part Stems Playback"><br>
<b>4-Part Stems & 3-Band Waveforms</b><br>
<sub>Vocal, Melody, Bass, and Drums pad controls on the main view</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/02-library-native-stems-list.png" width="100%" alt="Stems Playlist in Library"><br>
<b>Stems List in the Library</b><br>
<sub>Split tracks organized in the sidebar</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/03-sources-5-streaming-platforms.png" width="100%" alt="7 Streaming Services"><br>
<b>7 Streaming Services in the Source Menu</b><br>
<sub>TIDAL · NetEase · Spotify · Deezer · SoundCloud · Beatport · Apple Music (EngineX)</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/04-streaming-qr-login.png" width="100%" alt="Phone QR Login"><br>
<b>Phone QR Code Login</b><br>
<sub>Scan with your phone to sign in and sync playlists</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/08-control-center.png" width="100%" alt="Control Center"><br>
<b>Control Center</b><br>
<sub>Quantize, Smart Scratch, Waveform Style, and Smart Sync</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/11-layout-manager.png" width="100%" alt="Layout Views 1–5"><br>
<b>Layout Tab (Views 1–5 & EngineX View Preset)</b><br>
<sub>Views 1–5, Cue Countdown, UI Scale, Dual-Column Browser, Beat Jump Pad Bank, Show Linked Player, and Share Decks</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/05-streaming-playlists-bpm-swipe.png" width="100%" alt="Streaming Playlists with BPM & Key"><br>
<b>BPM & Key Preview + Swipe Left for Stems</b><br>
<sub>Track BPM and key before loading; swipe left to split Stems</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/06b-preferences-device.png" width="100%" alt="Device Settings"><br>
<b>Device Settings Menu</b><br>
<sub>Language, Pad LED Brightness, Power, Copy settings, Copy logins, and High-speed SD card</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/06-preferences-enginex-github-update.png" width="100%" alt="One-Click On-Deck Update"><br>
<b>Settings → About / Update: Online Upgrade</b><br>
<sub>Tap Update on screen to download and install new releases</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/en/07-bluetooth-audio.png" width="100%" alt="Native Bluetooth Audio"><br>
<b>Bluetooth Audio Input & Output</b><br>
<sub>Stream from a phone or route deck audio to a Bluetooth speaker</sub>
</td>
</tr>
</table>

---

<a id="benchmarks"></a>

## Performance & Footprint (Measured on SC5000)

| Metric | Stock / Earlier Build | `EngineX OS 5.3.0.5` (measured on SC5000) | Practical Result |
| :--- | :--- | :--- | :--- |
| **Firmware Image Size (`*-Update.img`)** | Stock 5.3.0: `147.79 MB` | **`151.44 MB`** (SC6000 `151.58 MB`, PRIME 4 `151.52 MB`) | `3.64 MB` larger than stock |
| **Internal `/data` Used After Flash** | `~243 MB` on older builds | **`17.2 MB` core + UI** (`45.6 MB` with filesystem drivers) | About `200 MB` more free flash space |
| **Free RAM (out of `2 GB`)** | `~680 – 780 MB` free | **`1,042 MB` free** (background services use `29.2 MB`) | `~260 MB` more free memory |
| **Rekordbox USB Read Time** | ~8 min first import, 15–24 s re-plug | **`< 2 s` first insert**, **`0.03 s`** re-insert | Play from a rekordbox USB drive right away |
| **Gen-1 `Hi-Fi Output` (`48 kHz` @ `20 kHz`)** | `-3.23 dB` roll-off (Stock `Off`) | **`-0.01 dB`** (`Profile → Playback → Hi-Fi Output`) | Compensates the `48 → 96 kHz` output stage roll-off |
| **Ethernet Speed** | Limited to `100 Mbps` | **`1 Gbps`** full duplex (Wi-Fi `~9–10 MB/s`) | Faster track transfers over Ethernet |

---

<a id="install"></a>

## How to Install & Update

### 1. Command-Line `EngineX-Installer` (All 16 Models — Required Once on Stock 2nd-Gen)

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon M1–M4](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

Extract the archive and run `Install-EngineX.bat` (Windows), `Install-EngineX.command` (macOS), or `./install-enginex.sh` (Linux) in a terminal. The installer finds decks over LAN or in USB Firmware Update Mode, verifies `SHA256SUMS.txt.sig`, and flashes `*-Update.img` natively without Python, fastboot, libusb, or WSL (Windows binds Microsoft's signed WinUSB driver when prompted; Linux USB may need `sudo`).
**Warning**: update stock 2nd-gen decks to official Engine OS 5.3.0 or newer first with Engine DJ's official updater (check the version in `Settings → About / Update`: a deck still on older stock firmware such as 5.0.x does not boot after the install, and the installer stops below 5.3.0, #311), unplug USB/SD drives, and back up your deck while it is running—first-time USB unlock on 2nd-gen erases internal `/data` storage (LAN install via root SSH preserves `/data`). On `PRIME 4 G2` and `SYSTEM ONE`, power the unit off and back on after USB writing finishes. Never interrupt power or USB during a flash.

### 2. First-Generation Models — Direct USB Stick (`*-Update.img`)

Copy the matching `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive, plug it into the deck, and choose **Settings → About / Update → Firmware Update Mode → Options → USB/SD**:

- **Denon DJ SC5000 Prime**: [`SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**: [`SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**: [`SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**: [`SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**: [`PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**: [`PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**: [`PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**: [`MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. Second-Generation Models — Unified `*-Update.img` & On-Deck OTA

After a 2nd-gen deck has been unlocked once with `EngineX-Installer` (or booted on an existing EngineX install), update it from a FAT32/exFAT USB drive with `*-Update.img` below, or tap **Settings → About / Update → Update** over Wi-Fi/Ethernet (this Release also keeps `*-Data-Bundle.tar.gz` for legacy `5.3.0.2` / `5.3.0.3` 2nd-gen on-screen OTA upgrades to unlock `.img` updates; `5.3.0.6+` retires `*-Data-Bundle.tar.gz`; update decks on 5.3.0.4 or earlier to 5.3.0.5 first so future updates verify signatures):

- **Denon DJ SC LIVE 4**: [`SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**: [`SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**: [`PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**: [`PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**: [`MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**: [`MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**: [`PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**: [`SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. Restore Official Firmware & Optional Companion Services

- **Restore official Engine OS 5.3.0**: boot 5.3.0.5 on the deck once, connect it to the same LAN as your computer, and run `Restore-Official-Firmware.bat` / `.command` / `.sh` (`enginex-installer --restore-stock`). On 1st-gen units, confirm the cache cleanup, remove drives with update files, enter Computer Update mode (on SC5000/SC6000 hold `MEDIA EJECT + SOURCE + LAYER` while powering on; on other 1st-gen models follow the [official update guide](https://support.enginedj.com/support/solutions/articles/69000797882)), and keep power and USB connected while it flashes official 5.3.0; if a 1st-gen deck already hangs at the stock logo, flash EngineX and boot it once first. On 2nd-gen units, click `Revert to Stock` in the `:8080` console or run `enginex-installer --uninstall` over LAN (keeps your library and settings).
- **Computer Stems, Streaming & Relay**: for LAN `htdemucs` Stems, run `./stems/run-home-worker.sh` (macOS/Linux) or `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1` (Windows) from the unzipped installer folder. For 4G/5G QR logins, enable `Cloudflare Quick Tunnel` in `http://<deck-ip>:8080` (`Settings → Device → Remote access`), or deploy a self-hosted relay, Stems, and `enginex-amd` Apple Music backend on Debian 12+ / Ubuntu 24.04+ with `sudo bash deploy/one-click-backend.sh` and link the deck via `enginex-installer --setup-backend`. See [`deploy/relay-host/README.md`](./deploy/relay-host/README.md), the [Online User Guide](https://enginexdj.com), and [`CONTRIBUTING.md`](./CONTRIBUTING.md).

---

<a id="sponsor"></a>

## Sponsor & Support

<table>
<tr>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-wechat.jpg" height="260" alt="WeChat Appreciation QR Code"><br>
<b>WeChat Pay</b><br>
<sub>Scan with WeChat</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-binance-pay.jpg" height="260" alt="Binance Pay QR Code"><br>
<b>Binance Pay</b><br>
<sub>Binance ID: <code>565380652</code> (0 fee)</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-evm-usdt.jpg" height="260" alt="USDT EVM QR Code"><br>
<b>USDT / USDC (EVM Chains)</b><br>
<sub><code>0x35e0c53dd887b37cd5db0064291f7c5a7442bc91</code></sub>
</td>
</tr>
</table>

<div align="center">
<sub>MIT License · EngineX OS is an independent open-source project not affiliated with inMusic Brands, Denon DJ, Numark, or Rane. No stock firmware binaries are distributed in this repository.</sub>
</div>
