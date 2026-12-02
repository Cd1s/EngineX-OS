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
- **Rekordbox USB & Pro DJ Link**: reads rekordbox 5/6/7 USB drives (`FAT32`, `exFAT`, `NTFS`, and Mac `HFS+` read-write; `APFS` read-only on 1st-gen decks) immediately at mount—showing `Device Library` lists right away and completing `OneLibrary` import in the background while playing—with artwork read in place, automatic Hot Cue / Memory Cue / Loop write-back, `Genre` / `Label` / `Comment` editing in `Track Info`, Engine's `Stems` row at the top of each `Three Folders` folder, and `Profile → Library → rekordbox Library View` (`Three Folders`, `Merged`, `Device Library`, `OneLibrary`). `Settings → Services → Pro DJ Link` connects CDJs and rekordbox 7 (`Export` mode with `LINK`), loads grids and cues on demand, shares USB/SD drives, hands over `MASTER`, and displays CDJ or linked EngineX waveforms on shadow lanes or console `Line In` channels.
- **Views, Waveforms & 4 Languages**: `Layout → ENGINEX VIEW PRESET → Show Linked Player` (`Off / On`) switches standalone players between stock layout and linked waveforms where stock `Layout → PERFORMANCE LAYOUT → Decks` (`2 Decks` vs. `4 Decks`) and `Waveforms` (`2 Waveforms` vs. `4 Waveforms`) work independently (`2 Decks + 2 Waveforms` is Paired Player; `4 Decks + 2 Waveforms` gives four track headers with two large waveforms; `4 Decks + 4 Waveforms` shows all four waveforms; Deck 1 stays on top on both units in every 2-lane layout), while `Deck Role` offers `Auto`, `1`, and `2` in `2 Decks` and all seven choices in `4 Decks`, with the note under `Show Linked Player` naming this unit's deck and warning on conflicts (plus `Show Console` or `Share Decks`; 4-channel consoles use `Linked View` `Stock / Line In`). Includes `View 1`–`View 5`, `UI Scale`, `Cue Countdown`, `Dual-Column Browser` (`Genre`, or the active `Year` / `Date Added` / `Comment` sort), `Beat Jump Pad Bank` (`Shift + LOOP` on players, Off by default), `Denon` / `RGB` / `3-Band` waveforms (`Profile → Display → Waveform Style`), and live English, 简体中文, 繁體中文, and Español switching (`Settings → Device → Language`).
- **Audio, Protection & Web Console**: includes `Profile → Safety → Drive Removal Protection` (keeps cached local tracks up to 150 MiB playing on `Eject anyway` or surprise drive pulls), `Master Soft Clipper`, `Auto-Gain`, Gen-1 `Profile → Playback → Hi-Fi Output`, `Fader Echo`, `Crossfader Reverse` on `PRIME 4 G2` (`Settings → Mixer`), `PRIME 4` `(PX)` effects, channel `FILTER` knob `Color FX Style`, double-tap FX `Frequency` reset to `All Bands`, `SC LIVE 2/4` on-screen FX routing target badge, `PX Delay Time Mode`, `Smart Sync`, 21 real-time DSP guards, 1 Gbps Ethernet, and `:8080` Web Console (Wi-Fi Music Drop, track relocate, Icecast WAV / Shoutcast AAC `Live Stream`, `Audio underruns (xruns)`, and Mod Hub with `minimal-club-mode`).

---

## What's New in 5.3.0.5 r2 (Built on 5.3.0.5 Base)

EngineX OS `5.3.0.5 r2` (tag `v5.3.0.5-r2`, version `5.3.0.5`) builds on `v5.3.0.5-r1`. Everything added or changed since r1 is summarized below (see [notes-v5.3.0.5-r2.md](./notes-v5.3.0.5-r2.md) for the full list):

### 1. Official Engine OS 5.3.0 Bugs Fixed

- **Blank zoomed waveforms & audio dropouts (#336)**: Scrolling zoomed waveforms no longer turn blank mid-set, FLAC tracks no longer drop silent mid-song, and master output is protected against sudden pops and silence.
- **Sync auto-loops & Instant Double (#336)**: Wrapped auto-loops stay beat-locked in Sync, Instant Double no longer fails with a false `"Streaming quality mismatch"`, and linked players reconnect automatically after a partner deck restarts.
- **Mac-synced tracks & HFS+ drives (#322, #336)**: Tracks synced from macOS with accented or non-Latin names load normally instead of turning red, and clean Mac `HFS+` drives mount read-write on all 16 models.
- **Wi-Fi drops, TIDAL logouts & 2–3 hour UI lag (#336)**: Persists per-interface ARP isolation across Wi-Fi reconnects, stops brief network drops from logging out TIDAL, and prevents browser slowdown during long sets.
- **USB recording, layer switching & eject alerts (#336)**: Expands the USB recording buffer from 4 s to 24 s so slow sticks do not stop recording after ~10 minutes, removes layer-switch lag in 4-Deck and 2-Deck Split views, and always shows `"Failed to eject"` when two drives eject back-to-back.
- **Playlists, artwork, history, Stems & search filters (#336)**: Repairs damaged playlist libraries from automatic snapshots, restores playlists hidden by Engine DJ Desktop 5.0.0, keeps overview waveforms on cloned backup drives, enables offline Dropbox playback, keeps hardware Stems active under `Hide Title/Artist`, and remembers search filter checkboxes across restarts.

### 2. EngineX Fixes

- **4-Deck & 2-Deck Instant Double**: Holding `SYNC` (or double-pressing `LOAD` or the browse knob) on an empty deck skips silent shadow copies, switches to the partner player's drive without opening `Source` first, and restores your browse list in 1.3–1.7 s.
- **Motorized platter `Stop Time` in Linked View (#329)**: On `SC5000M` and `SC6000M`, the physical `Stop Time` braking knob now works when `Show Linked Player` is `On` (`4 Decks` and `Paired Player`) as well as in `Stock`.
- **Rekordbox artwork, background import & HFS+ recovery (#253, #301, #328)**: Reads rekordbox artwork directly from the USB stick without copying files, finishes large imports in the background while playing, and mounts unplugged 256 GB+ Mac `HFS+` drives read-write after one health check.
- **Shadow deck beat grids, loops, phase meter & LAN Stems fallback (#197, #346)**: Streamed tracks build full color overview waveforms, shadow decks mirror live beat-grid edits (#346), active/exited loops, and a smooth beat-phase meter, and the deck finishes Stems itself if a LAN computer disconnects mid-track (#197).
- **Stock streaming apps & 64-bit internal storage (#244, #257, #291, #311, #323, #353, #355)**: Restores stock `Apple Music`, `Amazon Music`, and `Dropbox` alongside `Apple Music (EngineX)` and automatically expands internal storage on `PRIME 4 G2` and `SYSTEM ONE` from 64 MiB to ~20.8 GiB.
- **Pads, TIDAL, browser & hardware polish (#316, #325, #326, #332, #337, #344)**: Keeps `SC LIVE 2` 4-pad `STEMS` on Bank 1, removes stuck TIDAL error badges, limits preview taps to the waveform (#337), applies `Pad LED Brightness` in ~0.5 s (#325), remembers Wi-Fi/Bluetooth off state (#326), preserves manual `Pitch Range` when turning `Smart Sync` off (#316), and protects loaded cached tracks during long sets.

### 3. New in r2

- **`Profile → Safety → Drive Removal Protection`** (`On` by default, synced with `:8080` `Deck → Library, network & system`): Keeps cached local tracks up to 150 MiB playing after `Eject → Eject anyway` or an accidental drive pull while keeping at least 256 MiB of free internal storage.
- **`Layout → ENGINEX VIEW PRESET → Show Linked Player`, `Deck Role`, `Share Decks`, `Show Console` & `Line In` (#329)**: On standalone players with `Show Linked Player` `On`, stock `Layout → PERFORMANCE LAYOUT → Decks` and `Waveforms` work independently (`2 Decks + 2 Waveforms` is Paired Player, `4 Decks + 2 Waveforms` shows four track headers with two large waveforms, `4 Decks + 4 Waveforms` shows all four waveforms, and Deck 1 stays on top on both units in every 2-lane layout); `Deck Role` offers `Auto`, `1`, and `2` in `2 Decks` and all seven choices in `4 Decks`, while the note below `Show Linked Player` names this unit's deck and warns when both units take the same deck (plus `Share Decks`, `Show Console`, and console `Linked View → Line In`).
- **`Settings → Services → Cloud → WebDAV` & `NAS` and `Copy logins from another deck` (#335)**: Adds multi-server WebDAV and NAS lists (each shown by name in `Sources`) and transfers streaming logins and servers between decks via `Settings → Device → Copy logins from another deck` (`Undo copied logins`).
- **Rekordbox views, folder `Stems` row, cue write-back & `Track Info` editing (#314, #321, #327)**: Adds `Profile → Library → rekordbox Library View`, places Engine's `Stems` row at the top of each `Three Folders` folder on 32-bit units, writes edited cues and loops back to rekordbox USB drives automatically (#321), and edits `Label`, `Comment`, and `Genre` in `Track Info` (#314).
- **FX reset, `SC LIVE 2/4` FX badge, `Beat Jump Pad Bank` & `Shoutcast (AAC)` (#138, #261, #276, #286, #317, #345)**: Double-tapping an effect's `Frequency` bar resets it to `All Bands` (#317), `SC LIVE 2` / `SC LIVE 4` show a read-only `FX` target badge (`1`–`4`, `Main`, `–`) on the FX bar (#276), players add `Layout → ENGINEX VIEW PRESET → Beat Jump Pad Bank` (`Shift + LOOP`, #261/#286), and `:8080` `Live Stream` adds `Shoutcast (AAC)` (`128`/`192`/`320 kbps` on `port + 1`, #138/#345).
- **Streaming playlist Sort, service icons, xrun counter & 64-bit features (#235, #244, #291, #305, #316)**: Adds a Sort button and per-track service icons to streaming playlists (#305, #316), a live `:8080` `Audio underruns (xruns)` counter (#235), and `Profile → Playback → Stems EQ Mode`, swipe-left streaming Stems Pro, all 21 DSP guards, and `PRIME 4 G2` `Settings → Mixer → Crossfader Reverse` + `Line In` linking.
- **`Profile → Playback → Color FX Style` on 64-bit `PRIME 4 G2` (#359)**: Maps `Spiral`, `Pitch Echo`, `Slip Roll`, `Dub Echo`, and `Space` (with post-fader tails on `Dub Echo` and `Space`) to the four channel `FILTER` knobs on `PRIME 4 G2`, available in `Profile → Playback → Color FX Style` and the `:8080` Web Console.

### 4. Faster in r2

- **LAN computer Stems (#197)**: Separates a 6:33 track in **74.8 s (~5.3× real time)** on a **real SC5000 + Mac mini**, and cuts 5-minute separation from **101.5–103.0 s to 35.0–37.9 s (`2.7×–2.9×` faster)** on a **deck-speed test replica**.
- **Rekordbox USB & Mac HFS+ mounts (#253, #301, #321)**: On a **real SC5000**, mounts a dual-library HFS+ drive in **545 ms**, skips a **~20-minute (2,267-cover)** copy job, loads a track from a 6,000-track drive over Link in **1.5 s**, and checks unchanged cues in **125 ms vs. 1.9 s**; on a **deck-speed test replica**, unplugged 256 GB HFS+ drives mark clean in **6 ms** (mounting read-write in **10.0 s**) and unchanged re-inserts finish in **205–917 ms**.
- **Drive Eject speed**: Unmounts Mac HFS+ drives immediately on a **real SC5000** (instead of 30 failed retries over 40 s) and cuts pre-unmount checks from **585 ms to 2–5 ms** on a **mount test replica**.
- **Layer switching, beat-phase meter, history mount & pad brightness (#325, #336)**: Cuts 4-waveform layer switching from **785.5 ms to 135 ms (`5.8×` faster)**, linked shadow beat-phase meter lag from **831.1 ms to 55.0 ms (`15.1×` lower)**, 25,000-entry history mount time from **73.20 ms to 3.77 ms (`19.4×` faster)**, missing cover requests from **160/min to 0/min**, and hardware `Pad LED Brightness` response from **up to 10 s to ~0.5 s**.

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
| **Internal Storage Used After Flash** | `~243 MB` on older builds | **`17.2 MB` core + UI** (`45.6 MB` with filesystem drivers) | About `200 MB` more free flash space |
| **Free RAM (out of `2 GB`)** | `~680 – 780 MB` free | **`1,042 MB` free** (background services use `29.2 MB`) | `~260 MB` more free memory |
| **Rekordbox USB Read Time** | ~8 min first import, 15–24 s re-plug | **`< 2 s` first insert**, **`0.03 s`** re-insert | Play from a rekordbox USB drive right away |
| **Gen-1 `Hi-Fi Output` (`48 kHz` @ `20 kHz`)** | `-3.23 dB` roll-off (Stock `Off`) | **`-0.01 dB`** (`Profile → Playback → Hi-Fi Output`) | Compensates the `48 → 96 kHz` output stage roll-off |
| **Ethernet Speed** | Limited to `100 Mbps` | **`1 Gbps`** full duplex (Wi-Fi `~9–10 MB/s`) | Faster track transfers over Ethernet |

---

<a id="install"></a>

## How to Install & Update

### 1. Command-Line `EngineX-Installer` (All 16 Models — Required Once on Stock 2nd-Gen)

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

Extract the archive and run `Install-EngineX.bat` (Windows), `Install-EngineX.command` (macOS), or `./install-enginex.sh` (Linux) in a terminal. The installer finds decks over LAN or in USB Firmware Update Mode, verifies `SHA256SUMS.txt.sig`, and flashes `*-Update.img` natively without Python, fastboot, libusb, or WSL (Windows binds Microsoft's signed WinUSB driver when prompted; Linux USB may need `sudo`).
**Warning**: update stock 2nd-gen decks to official Engine OS 5.3.0 or newer first with Engine DJ's official updater (check the version in `Settings → About / Update`: a deck still on older stock firmware such as 5.0.x does not boot after the install, and the installer stops below 5.3.0, #311), unplug USB/SD drives, and back up your deck while it is running—first-time USB unlock on 2nd-gen erases internal storage (LAN install via root SSH preserves it). On `PRIME 4 G2` and `SYSTEM ONE`, power the unit off and back on after USB writing finishes. Never interrupt power or USB during a flash.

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
- **Computer Stems & Self-Hosted Backend (Two Modes)**:
  - **Mode A — All-in-one server**: run the login relay, optional Apple Music helper, and Stems renderer on one `Debian 12`, `Debian 13`, or `Ubuntu 24.04` server (`amd64`/`arm64`, `systemd`): `sudo bash deploy/one-click-backend.sh` (defaults to `--stems auto`, which picks `htdemucs` on hosts with an NVIDIA GPU or `>= 8 GB` RAM and falls back to `hpss` on smaller servers — r2 decks skip `hpss`-only servers in favor of a LAN worker or on-deck Stems, #238; pass `--stems demucs` to force `htdemucs`). Works anywhere decks can reach the relay URL; bind once with `enginex-installer --setup-backend` or `:8080` (fresh installs start a Quick Tunnel, or pass `--public https://relay.example.com`).
  - **Mode B — Split (lightweight relay + home computer Stems)**: run only the relay and optional Apple Music helper on a small VPS with `sudo bash deploy/one-click-backend.sh --stems none` (the relay console's Stems card shows offline by design; rerunning without `--stems none` restores Stems without re-downloading models or tokens), while a Mac/Windows/Linux computer on the decks' LAN (with Python 3) runs `stems/run-home-worker.command` (macOS Finder), `./stems/run-home-worker.sh` (macOS/Linux), or `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1` (Windows) from the unzipped installer folder (keep the window open while DJing; auto-discovered on the same LAN with no IP or password).
  - **Deck Stems order & fallback**: per track, the deck tries (1) its configured backend offering `htdemucs` (skipping `hpss`-only, busy, `--stems none`, or 5 s timeouts) → (2) an auto-discovered LAN `htdemucs` worker → (3) the on-deck basic separator (which also finishes tracks mid-render if remote Stems stops, #197; status shows in `Profile → Library` and `Settings → About / Update`).
  - **4G/5G QR logins & docs**: enable `Cloudflare Quick Tunnel` in `http://<deck-ip>:8080` (`Settings → Device → Remote access`) or use a backend above; see [`deploy/relay-host/README.md`](./deploy/relay-host/README.md), the [Online User Guide](https://enginexdj.com), and [`CONTRIBUTING.md`](./CONTRIBUTING.md).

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
