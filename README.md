<div align="center">

<img src="./docs/assets/hero-banner.svg" alt="EngineX OS 5.4.0.3" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-00e676?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="繁體中文"></a>

<br>

**[Features](#features)** · **[Download & Install](#install)** · **[Screenshots](#gallery)** · **[Benchmarks](#benchmarks)** · **[Sponsor](#sponsor)**

**Online User Guide**: <https://enginexdj.com> · **Roadmap**: <https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.4.0.3** is a custom system built on the official Engine OS 5.4.0 base for all 16 Denon DJ, Numark, and Rane standalone units:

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
- **Rekordbox USB & Pro DJ Link**: reads rekordbox 5/6/7 USB drives (`FAT32`, `exFAT`, `NTFS`, and Mac `HFS+` read-write; `APFS` read-only on 1st-gen `5.4.0.1+` and 32-bit 2nd-gen decks) immediately at mount—showing `Device Library` lists right away and completing `OneLibrary` import in the background while playing—with artwork read in place, automatic Hot Cue / Memory Cue / Loop write-back, `Genre` / `Label` / `Comment` editing in `Track Info`, Engine's `Stems` row at the top of each `Three Folders` folder, and `Profile → Library → rekordbox Library View` (`Three Folders`, `Merged`, `Device Library`, `OneLibrary`). `Settings → Services → Pro DJ Link` connects CDJs, XDJ-AZ, and rekordbox 7 (`Export` mode with `LINK`), loads grids and cues on demand, shares USB/SD drives, hands over `MASTER`, and displays CDJ or linked EngineX waveforms on shadow lanes or console `Line In` channels.
- **Views, Waveforms & 4 Languages**: `Layout → ENGINEX VIEW PRESET → Show Linked Player` (`Off / On`) switches standalone players between stock layout and linked waveforms where stock `Layout → PERFORMANCE LAYOUT → Decks` (`2 Decks` vs. `4 Decks`) and `Waveforms` (`2 Waveforms` vs. `4 Waveforms`) work independently (`2 Decks + 2 Waveforms` is Paired Player; `4 Decks + 2 Waveforms` gives four track headers with two large waveforms; `4 Decks + 4 Waveforms` shows all four waveforms; Deck 1 stays on top on both units in every 2-lane layout), while `Deck Role` offers `Auto`, `1`, `2`, `3`, and `4` in `2 Decks` and all nine choices in `4 Decks`, with the note under `Show Linked Player` naming this unit's deck and warning on conflicts (plus `Show Console` or `Share Decks`; 4-channel consoles use `Linked View` `Stock / Line In`). Includes `View 1`–`View 5`, `UI Scale`, `Cue Countdown`, `Dual-Column Browser` (`Genre`, or the active `Year` / `Date Added` / `Comment` sort), `Beat Jump Pad Bank` (`Shift + LOOP` on players, Off by default), `Denon` / `RGB` / `3-Band` waveforms (`Profile → Display → Waveform Style`), and live English, 简体中文, 繁體中文, and Español switching (`Settings → Device → Language`).
- **Audio, Protection & Web Console**: includes `Profile → Safety → Drive Removal Protection` (keeps cached local tracks up to 150 MiB playing on `Eject anyway` or surprise drive pulls), `Master Soft Clipper`, `Auto-Gain`, `Fader Echo`, `Crossfader Reverse` on `PRIME 4 G2` (`Settings → Mixer`), `PRIME 4` `(PX)` effects, channel `FILTER` knob `Global Color FX Style`, double-tap FX `Frequency` reset to `All Bands`, `SC LIVE 2/4` on-screen FX routing target badge, `PX Delay Time Mode`, `Smart Sync`, 21 real-time DSP guards, 1 Gbps Ethernet, and `:8080` Web Console (Wi-Fi Music Drop, track relocate, Icecast WAV / Shoutcast AAC `Live Stream`, `Audio underruns (xruns)`, and Mod Hub with `minimal-club-mode`).

The optional MaestroDMX integration in DMX Studio follows tagged tracks over OSC. See [MaestroDMX setup](docs/mods/src/dmx-studio/README.md#maestrodmx-setup) for audio, Ethernet, DMX and optional Xone:96 MIDI wiring.

---

**Community Mods:** Check the target version and player model in [Mod Hub](https://enginexdj.com/#mods) or under **Extras → EngineX Mod Hub → Community downloads** on consoles with that option. Downloading saves an archive in your browser. Upload it separately to install it.

## What's New in 5.4.0.3 (Built on Official Engine OS 5.4.0)

### 5.4.0.3 Highlights

- **r2:** Analyze a folder or playlist while using the same drive. Playing tracks are left alone. Pending results save automatically when the library is available; BeatGridX can use them on load. Linked players show the source tempo while loading. Mixstream Reverb and exported playlists are fixed (#460–462).

- **Mixed USB drives (#458)**: keep an existing Engine library separate by default. [How to opt in, back up or disable the rekordbox bridge on one drive](docs/REKORDBOX-MIXED-DRIVES.md).

- **Faster, steadier boot & slow-USB recording fix**: persistent Qt/Mesa shader cache on `/data` (48 MiB cap, purged on crash, safe mode, upgrade and UI-pack change), a single memory-mapped UI-pack index with fallback to loose files, fewer forks in the warm-boot guard and prepare services, lazily built hidden modals, and deterministic 4-deck QML timestamps so compiled QML survives reboots. Recording to a slow FAT32 USB drive no longer hangs Stop, Force Eject or Power Off (dirty-memory limits, `STOPPING...` / `SLOW DRIVE...` feedback, 15 s Power Off watchdog). Engine Link TCP sockets get bounded keepalive and timeouts (#360).
- **Choose the analyzer: Engine (default) or BeatGridX (PR #445, #290)**: `Profile → Library → Analysis Engine` (`Engine` / `BeatGridX`; the same choice is in the `:8080` Web Console `Deck display & audio` card) picks who analyzes tracks that have no analysis yet. `Engine` is the default and gives exactly the stock result. With `BeatGridX`, the first time you load a never-analyzed track on the deck BeatGridX takes over: the small waveform can appear late on some decks (#460), and BPM, beatgrid and key go straight into the Engine library; if BeatGridX cannot finish in time, Engine's own analysis takes over, so the track can take longer than with Engine alone. Switching re-analyzes nothing, and tracks already analyzed by Engine or rekordbox, locked or hand-edited grids, cues and loops are never touched. BeatGridX (a 156 KB model that replaces the 5.4.0.2 `Beat This!`) reads every format Engine plays, and MP3 now takes about as long as WAV. Batch analysis uses the chosen analyzer too: the `Analyze` button in `Files` folders, the new `Analyze Playlist` button when a playlist on an external drive is selected, and the Web Console `Extras → Analyze library tracks` (file, folder or playlist); streaming rows are skipped. Constant-BPM rekordbox grids are stored as straight runs, so the BPM display no longer jitters (PR #441). *(real-deck check pending)*
- **Read-only APFS on 32-bit 2nd-gen decks (PR #370)**: `SC LIVE 4`, `SC LIVE 2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+` and `Mixstream Pro Go` mount Mac `APFS` drives read-only through the same static `apfs-fuse` as 1st-gen decks. `PRIME 4 G2` and `SYSTEM ONE` are not supported (no FUSE in their kernel).
- **Official Stems worker**: An `official` Stems backend and Switch Mode (PR #440) use the `stems-processor` from your own Engine DJ Desktop install; EngineX never bundles or downloads it. NetEase swipe-left Stems no longer drops to local separation when `aac2` fails to verify, and swipe-left Download works in FLAC and MP3 320k modes.
- **Stems Manager and `Analyze Again?`**: under `Library → Stems Manager` the `:8080` Web Console lists every `.stems` file on your drives and on the deck (`Scan / Refresh`), labelled by who made it: EngineX, the deck itself or Engine DJ Desktop; filter by drive or source, or search by title, artist, path or file name. Tick tracks and press `Recalculate` (delete the Stems, then render them again) or `Delete` (delete only). The deck does the work through Engine's own remove-and-render path, never for a track that is loaded on a deck, and the console shows each request as waiting, running, done, failed or skipped. Stems made by Engine DJ Desktop stay visible and can be replaced after a warning. On the deck, swiping a local track that already has Stems in any playlist and tapping `Re-analyze` asks `Analyze Again?` (`Cancel` / `Analyze Again`) and, once confirmed, deletes that track's Stems and analyzes it again, instead of doing nothing.
- **Stems list actions and a Stems source label on the deck**: the `Stems` shortcuts in Merged Library, Device Library and OneLibrary open the same list as the drive’s root. In that list, swipe a stemmed track left for `Re-analyze` or right for `Delete Stems`. Both ask first, refuse a track that is loaded on any deck and tell you when they are done; `Delete Stems` never analyzes again. `Profile → Library` gains `Stems Processing` in front of `Show Stems List` (the same choice as in `Settings → Services`). Each stemmed track's Stems icon carries a small label saying what made its Stems: `HTDemucs` or `HPSS` (EngineX separation), `Engine` (the official processor run through EngineX), `Deck` (the deck's own stock Stems) or `Desktop` (Engine DJ Desktop). *(real-deck check pending)*
- **Sources & streaming**: OneDrive and Google Drive with your own OAuth app, no SSH (#348, #349); Deezer Family sub-profiles (#442); streaming playlist sort plus tempo/key in streamed rows (#438); rekordbox Pro DJ Link folders opened one level at a time with cues and waveforms (#434); `Analyze` for external-drive folders (#290); Beatport Offline Library/login stall fix (#451) and Beatport switch crash fix on `PRIME 4 G2` (#435).
- **Deck UI & hardware**: Fine Tempo Mode now needs `Shift` + `-` & `+` (PR #452, #449); `Hide Roll Triplets` applies after an Engine restart prompt (#448); `Sync Guard Tolerance` is enforced (#447); `LC6000` works behind a USB hub (#436, hook feature `lc6000-usb-hub`); PRIME 4 + dual SC5000 single-deck roles `3` and `4` (#433); Pioneer-style `PX` effects on 32-bit DJFx decks (#342); cold boot on battery uses the Battery brightness profile (#350).
- **Color FX: a recreated `New` engine and a smoother `Classic`**: `Profile → Playback → Color FX Engine` (also in the `:8080` Web Console) offers `Classic` (the default, the Color FX of earlier versions) and `New`. `New` plays twelve recreated effect processors on the channel `FILTER` knob and adds `Jet`, `Crush`, `Echo`, `Noise`, `Pitch`, `Reverb`, `Sweep`, `Gate Comp` and `Auto Tune` to the `Global Color FX Style` and per-button `Color FX: <button>` lists after `Spiral`, `Pitch Echo`, `Slip Roll`, `Dub Echo`, `Space` and `Filter`; you can switch back to `Classic` at any time. `Classic` improves too: it follows the deck's measured render rate (one knob position sounds the same at 44.1, 48 and 96 kHz), its `Filter` is a continuous resonant filter that engages from the stock centre band, and fast knob moves, the first turn and a change from `Filter` to `Space` no longer click or burst. All-in-one consoles with a mixer only (standalone players have no channel `FILTER` knob). *(real-deck listening check pending)*
- **MIXSTREAM PRO family: the `Reverb` Sweep FX makes sound again**: on `Mixstream Pro`, `Mixstream Pro+` and `Mixstream Pro Go`, stock Engine never created the `Reverb` Sweep FX of the channel `FILTER` knob, so choosing it was silent. EngineX now creates it the way Engine does on other units, only on these three models and their own Engine builds; any unexpected byte leaves the stock code untouched. Other Sweep FX, Beat FX and other models are unchanged. *(listening check on a real MIXSTREAM PRO pending)*
- **SYSTEM ONE settings fit the portrait screen (#453)**: when the `View 1`–`View 5` row of the `Layout` page does not fit the 800×1280 portrait `SYSTEM ONE` screen it now takes two lines, so `Save View`, each row's switch and the `UI Scale` box stay on screen. Tabs, buttons and text on every EngineX settings page were checked page by page at the smallest and largest `UI Scale` in all four languages; the Spanish PX row and the `Profile` tabs no longer overlap or clip. On landscape screens at 100 % and below the row looks exactly like stock. *(check on a real SYSTEM ONE pending)*
- **Mod Hub & packaging**: community Mod `splash-manager` v1.0.3 (#170), the Mod Hub browser validator now matches the deck installer, shadow-copy workers are joined on shutdown, the SoundCloud web-ID cache and `dbhealer` busy warning (rest of PR #392); when two SoundCloud token refreshes overlap, the latest-started successful one wins whichever finishes first (#392), and stalled streaming requests are bounded (the TIDAL gateway proxy, manifest fetch, cover embedding and media downloads give up after a time limit instead of hanging, #336), and `legacy_names.py` ships in the installer and bundle helper (PR #439).
- **Community credits**: PR #452 by Lewinator56, PR #439 by syntrociety, PR #370 by Mikefluff, PR #392 by Djpd66. Thanks also to everyone who reported the issues above.

### 5.4.0.2 Highlights

- **Audio Offset Engine (`pkg/offsetengine`) & embedded `Beat This!` AI Beatgrid (`v2s2.ebgw`)**: Routes all Rekordbox-to-Engine offsets through measured timeline rules (Fraunhofer VBRI MP3, `udta`-before-`trak` M4A priming, junk-prefix MP3 resync parity, rules-pinned `rbstate` re-staging) and embeds the pure-Go `Beat This!` (`v2s2.ebgw`) neural beat/downbeat engine with beatgrid audit & repair.
- **Remote Playback History & Prepare List (#268), Progressive Apple Music (#362) & Rekordbox Cue/Loop Write-Back (#381)**: Adds Web Console tracklist history (per-source `local`/`prolink` isolation) and Prepare list loading; streams Apple Music downloads progressively without waiting for full-track decode; and fixes Rekordbox Hot Cue vs. Memory Loop deletion & write-back.
- **4-Deck & UI/Hardware Fixes (#339, #358, #383, #384, #424, #432, #433) + Optional `usb-4ch-mixer` Mod (DJM-450)**: Fixes PRIME 4 + dual SC5000 4-deck lane mapping (#433), AZ04 (`PRIME 4 G2` / `SYSTEM ONE`) Stems UI gating when choosing EngineX Stems backends (#432), Beatgrid editing overdraw (#358), Mixstream Beat FX `Amount` 50% default & persistence (#424), Bluetooth jog recovery on NH10 Deck 2 (#339), opt-in Hot Cue Parameter Arrows for Acapella/Instrumental Stems (#383), Beatport user-playlist priority & `[Chart] ` prefix (#384), and ships the optional `usb-4ch-mixer` Official Mod with lock-free 4-channel SHM audio tap (`tap4.h`) for Pioneer DJM-450.
- **Layer-switch stutter fix on Engine 5.4.0**: Keeps `Deck.qml` `layer.enabled: false` while preserving dimming opacity, eliminating offscreen scenegraph/FBO (`QQuickShaderEffectSource` / `Stems30x30`) rebuild stutters when toggling layers on 2-deck and 4-deck layouts.
- **Official Engine Stems default, live backend switching & Apple Silicon HTDemucs fix (#427, #430)**: Sets `Stems Processing` to `Official (Engine)` by default after installation (native official processor on 64-bit, `Auto` fallback on 32-bit), allows live switching between `Official (Engine)`, `Auto`, `LAN Computer`, `Server`, and `On Deck` across all 16 models without restarting Engine, and fixes Apple Silicon PyTorch/MLX HTDemucs shift windowing.
- **Color FX `Per Sweep FX` (#420, PR #429)**: Assign independent Pioneer-style Color FX styles per hardware Sweep FX button per channel with click-free mid-turn crossfading.
- **Short-fader Fine Tempo Mode (#426, PR #428) & Mixstream UI fixes (#422, #425)**: Adds `Fine Tempo Mode` and `Fine Tempo Range` for short-fader Mixstream decks (with 4-locale UI strings and Mixstream-only WebUI/Settings Copy), fixes the Mixstream Beat Jump popover (`Overlay.overlay`), and lets the NH10 Cue Countdown capsule shrink so pitch % fits cleanly at 100% zoom.
- **SC LIVE 4 StageLinQ over WLAN / Timeout, Remote Load transition hints & 5.4.0 Offline Streaming drive fix (PRs #367, #368, #388, #389)**: Adds `stagelinq-wlan` and configurable `stagelinq-timeout` on SC LIVE 4, shows Remote Load transition hints on the deck waveform, and stops Engine 5.4.0's Offline Streaming source from being counted as a second removable drive.
- **All-in-one mic in Live Stream (#390) & low-rate Bluetooth SBC anti-aliasing (#403, PR #411)**: Captures mic audio in `/live.wav` via lock-free internal Master bus capture on all-in-ones (excluding packed `JP21` `AUX|MIC2`), and applies an RT-safe low-pass filter on 16/32 kHz Bluetooth SBC output.
- **SC6000 touchscreen retry (PR #385), Gen-2 base-upgrade recovery (#396, #398) & nested SMB NAS (PR #386)**: Retries a failed SC6000 I2C touchscreen probe once (bounded 8 s timeout) before Engine starts; makes Gen-2 1-click base-firmware upgrades recoverable across check/flash/boot interruptions; and walks nested SMB NAS shares (up to depth 4) while filtering symlinks and housekeeping folders.
- **RMZ2 portrait layout, QR auth i18n & reliability polish (#254, #371, #384, #399–#402, #419, #421)**: Fixes Rane SYSTEM ONE (`RMZ2`) portrait Control Center/login clipping, localizes `enginex-relay` QR auth pages (English default + zh-CN/zh-TW), purges stale QML cache/markers/old mod overlays on upgrades (#421), repairs single-anchor beatgrids & OneLibrary FastCues (#419), hardens Wi-Fi Drop collisions & volume free-space reserves (#399, #400), publishes Mod QML backups atomically (#401), keeps the newest PRIME 4 FX intent (#402), hardens TIDAL pairing (#371), parses Rekordbox `exportExt.pdb` MyTag/colors, exports Pro DJ Link overview waveforms (`PWAV`/`PWV4`/`PWV6`), and ships USB MIDI Controller Mapper v1.2.0 (#254).

### Previous 5.4.0.1 Base Highlights

- **Official Engine OS 5.4.0 base**: Upgrades all 16 models to official Engine OS `5.4.0` (`5.4.0`, `5.4.0-sclive4`, `5.4.0-az04`), requires stock `5.4.0+` in `EngineX-Installer`, and removes unmaintained `5.0.4` and `5.3.0` compatibility paths.
- **Official high-frequency fix adopted & `#172` removed**: Official Engine OS `5.4.0` natively switches to a 32-tap Kaiser Sinc `FFmpegResampler`, eliminating the old `48 → 96 kHz` Catmull-Rom high-frequency roll-off; EngineX removes the `#172` Hi-Fi Output toggle and DSP (legacy `hifi_output=1` entries in `settings.conf` are silently ignored on upgrade with zero errors).
- **Memory & real-time audio path slimming**: Removes 5.0.4-only master-bus Echo Out, master-bus Pioneer FX dead code, and the `#172` compensation chain, cutting the 32-bit (armhf) hook's `mlockall` resident BSS from **`56.8 MiB` to `41.5 MiB`** (~`15.3 MiB` physical RAM saved) while keeping per-channel Color FX (Sweep FX / `FILTER` knob), PRIME 4 Beat FX selection, and native Transition FX.
- **Rekordbox on-demand beat grid / cue offset refill & M4A edit-list fix (#318)**: Rekordbox USB sticks used in on-demand mode under `5.3.0.5` r1 or r2 kept the old beat grid, cue, and loop offsets (about 23–26 ms early on LAME CBR MP3, Lavc VBR MP3, and FFmpeg M4A) even after updating, because rows already loaded once were never refilled. On the first insert of such a stick in `5.4.0.1`, every track EngineX filled under the older rules is reset and refilled with the corrected offsets the next time it is loaded, while tracks analysed on the deck itself and tracks whose grid, cues, or loops the DJ changed on the deck are kept as they are. M4A files whose edit list starts with an empty edit now also get the correct encoder-delay offset (previously about 23 ms off); iTunes files still use `iTunSMPB` first.
- **XDJ-AZ + dual SC6000 Pro DJ Link / Shadow fix**: Fixes shadow waveform display recovery and compatibility recognition when linked to an XDJ-AZ sharing USB drives.
- **Streaming Stems without taking over a deck**: Tapping Stems on a streamed track no longer needs an empty deck, never asks you to eject a loaded deck, never pretends to load the track onto a deck and never resets the browse list. You can load and play the track right away; it switches to the Stems version only once the render finishes.
- **Multi-service Offline Library browser & instant waveforms**: Open **Offline Library** completely offline to browse and load cached tracks across Spotify, Deezer, NetEase, Apple Music (EngineX), SoundCloud, and Beatport (with a one-tap switch to stock `TIDAL (Engine)` and the stock TIDAL icon fixed). Cached tracks embed real `TITLE`/`ARTIST`/`ALBUM` tags in place (no numeric or Spotify-code filenames) and reuse existing `stm.db`/`m.db` overview waveforms and beat grids immediately on load without re-analysis.
- **Engine 5.4.0 database schema `3.0.3`, first-load turntable cover art & Gen-1 PHONO DAC fix**: Widens `m.db`/`hm.db` schema support cleanly to accept Engine 5.4.0's `3.0.3` alongside `3.0.2`; stages streaming cover art synchronously before playback so jog-wheel displays show artwork on the very first load; and binds Gen-1 PHONO output dynamically to the board's internal AK4458 DAC (`hw:2` `JP07` on SC5000) regardless of USB ALSA card ordering.
- **USB and Pro DJ Link stability (#372–#378, #381)**: USB sticks are recognised faster, and one stalled stick no longer holds up other USB or SD mounts (#372, #373). Deck 2 playback stays stable when a deck registers late (#374). Freshly cached streaming tracks are kept even when Engine's start time cannot be read (#375). Large rekordbox collections over Pro DJ Link (more than 40,000 tracks) no longer lose their first page, skipped tracks no longer shift or crash the analysis, and the analysis cache stays within a size limit and leaves free space (#376–#378). The `Show Stems List` setting now survives a reboot, and re-exporting an existing rekordbox stick (on-demand mode included) brings over the updated Cue Points while keeping tracks analysed on the deck and edits made on the deck (#381).
- **Performance Pads, Beat Jump, Cue Display & Mixstream Pro upgrades (#381)**:
  - **Hot Cue Loops in Hot Cue mode**: Hot Cue Loops now trigger directly from Hot Cue pad mode (with tempo-synced pad LED pulse and Shift+pad delete) while leaving plain Hot Cues and unrelated Memory Loops untouched.
  - **Cleaner Cue & Mixstream Pad layout**: Tightens Mixstream Pro's pad bar vertical spacing to enlarge scrolling waveforms, adds `Cue N` / `Loop N` fallback labels and an inline Loop icon on Hot Cue Loop pads, and displays compact `1`–`8` numbered cue badges directly beneath Overview Waveform markers.
  - **Beat Jump popover & Mixstream Deck Bar quick action**: Tap the Beat Jump value to open a 5-second `×1/2` / `×2` popover; Mixstream Pro adds a configurable Deck Bar quick slot (`SLIP` by default, or inline `Beat Jump ×1/2 ×2` / `Off`).
  - **Mixstream Pro 26 Beat FX & on-screen FX popup**: Unlocks all 26 Engine Beat FX on Mixstream Pro / Pro+ / Pro Go and adds a bottom-left `EFFECT` popup with a 4-slot bar to assign any effect straight to the 4 physical FX buttons.
  - **Hide Roll Triplets & Custom Pad Mode Buttons 1–4**: Adds a `Hide Roll Triplets (1/4T, 1/2T)` switch for straight `1/32`–`4` beat rolls after restart, plus customizable Pad Mode Buttons 1–4 (`Default`, `Hot Cue`, `Saved Loop`, `Auto Loop`, `Roll`, `Slicer`, `Slicer Loop`, `Sampler`, `Stems`, `Beat Jump`) configurable on-deck and in the Web Console.
- **Wi-Fi & network tuning**: Tunes system network and Wi-Fi parameters to improve online streaming and remote sync throughput.
- **Open-source Stems acceleration (Plan A)**: Upgrades the open-source separation pipeline and `aac2` encoding support (100% open-source; never bundles, extracts, distributes, or hardcodes downloads of proprietary inMusic / zplane `stems-processor` binaries or model weights).
- **Streamlined 20-artifact releases, Gen-2 1-click official `5.4.0` base OTA & `/data` space guard (#215)**: Retires legacy `*-Data-Bundle.tar.gz` so Releases ship 20 unified artifacts (`16 *-Update.img` + `4 EngineX-Installer`). Existing Gen-2 EngineX `5.3.0.x` units (all 8 models) can upgrade straight to `5.4.0.1` via a single on-screen OTA tap — the installer automatically stages and SHA-256-verifies official Engine OS `5.4.0` (from USB or Denon's public CDN), upgrades the system partition, and boots straight into EngineX `5.4.0.1` while keeping all music, library, and settings. Boot activation also verifies the `5.4.0` BuildID and triggers automatic `/data` partition expansion (`#244`) even if activation is skipped on an older base.
- **Color FX Option A (`All` default + `Reverb`), Control Center quick switcher & settings layout polish**: `Color FX Button` now defaults to `All` (so `Filter`, `Echo`, `Wash`, `Noise`, and `Reverb` on `PRIME 4 G2` all trigger Pioneer-style Color FX immediately while `None` stays bypassed), adds a `Color FX` tile (`<` / modal style & trigger picker / `>`) to the Control Center pull-down drawer, fixes `ListEntry` option/label overlap on wide and narrow screens, fixes Windows installer UTF-8 console output, and prevents Web Console text-input crowding.
- **Color FX Button = Per Sweep FX (#420)**: `Color FX Button` (`Profile → Playback`, the Control Center `Color FX` popup and the `:8080` Web Console) now reads `All` · `Per Sweep FX`, then only the Sweep FX buttons the model has: `Filter` · `Noise` · `Echo` · `Wash` on `PRIME 4` / `PRIME 4+` / `SC LIVE 4` / `SC LIVE 2`, `Filter` · `Noise` · `Wash` · `Reverb` on `PRIME 4 G2` (no `Echo`), `Filter` · `Noise` · `Echo` (Dub Echo) · `Wash` · `Reverb` on `SYSTEM ONE`, `Filter` · `Wash` on `PRIME GO` / `GO+`, `Filter` on `PRIME 2`; the `Color FX: <button>` rows follow the same list. With `Per Sweep FX` each Sweep FX button plays its own style: rows `Color FX: Filter` / `Noise` / `Echo` / `Wash` / `Reverb` are `Off` (default, that button stays stock) or one of the six styles (e.g. `Filter` → `Filter`, `Echo` → `Dub Echo`, `Wash` → `Space`); `Global Color FX Style` is greyed out showing `Off` and keeps its saved style for when another button is chosen. In the popup, tap a Sweep FX button, then pick its style; lit buttons use dark text for contrast. Each channel plays the style of its own active button, so channel 1 on `Filter` and channel 2 on `Dub Echo` sound different at once; changing button mid-turn crossfades without clicks. Saved as `color_fx_slot=per_sweep` and `pioneer_fx_filter=` … `pioneer_fx_reverb=`; with any other `Color FX Button` everything behaves exactly as before.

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

| Metric | Stock / Earlier Build | `EngineX OS 5.4.0.3` (measured on SC5000) | Practical Result |
| :--- | :--- | :--- | :--- |
| **Internal Storage Used After Flash** | `~243 MB` on older builds | **`17.2 MB` core + UI** (`45.6 MB` with filesystem drivers) | About `200 MB` more free flash space |
| **Free RAM (out of `2 GB`)** | `~680 – 780 MB` free | **`1,042 MB` free** (background services use `29.2 MB`) | `~260 MB` more free memory |
| **Rekordbox USB Read Time** | ~8 min first import, 15–24 s re-plug | **`< 2 s` first insert**, **`0.03 s`** re-insert | Play from a rekordbox USB drive right away |
| **Hook Resident Memory (`mlockall` BSS)** | `56.8 MiB` (prior EngineX armhf) | **`41.5 MiB`** (armhf) | `~15.3 MiB` physical RAM saved; native 5.4.0 32-tap Kaiser Sinc resampler |
| **Ethernet Speed** | Limited to `100 Mbps` | **`1 Gbps`** full duplex (Wi-Fi `~9–10 MB/s`) | Faster track transfers over Ethernet |

---

<a id="install"></a>

## How to Install & Update

### 1. Command-Line `EngineX-Installer` (All 16 Models — Required Once on Stock 2nd-Gen)

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-linux-amd64.tar.gz)

Extract the archive and run `Install-EngineX.bat` (Windows), `Install-EngineX.command` (macOS), or `./install-enginex.sh` (Linux) in a terminal. The installer finds decks over LAN or in USB Firmware Update Mode, verifies `SHA256SUMS.txt.sig`, and flashes `*-Update.img` natively without Python, fastboot, libusb, or WSL (Windows binds Microsoft's signed WinUSB driver when prompted; Linux USB may need `sudo`).
**Warning**: update stock 2nd-gen decks to official Engine OS 5.4.0 or newer first with Engine DJ's official updater (check the version in `Settings → About / Update`: the installer requires stock `5.4.0+` and stops on older stock firmware, and 2nd-gen boot activation verifies the 5.4.0 BuildID), unplug USB/SD drives, and back up your deck while it is running—first-time USB unlock on 2nd-gen erases internal storage (LAN install via root SSH preserves it). On `PRIME 4 G2` and `SYSTEM ONE`, power the unit off and back on after USB writing finishes. Never interrupt power or USB during a flash.

### 2. First-Generation Models — Direct USB Stick (`*-Update.img`)

Copy the matching `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive, plug it into the deck, and choose **Settings → About / Update → Firmware Update Mode → Options → USB/SD**:

- **Denon DJ SC5000 Prime**: [`SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**: [`SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**: [`SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**: [`SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**: [`PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**: [`PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**: [`PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**: [`MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. Second-Generation Models — Unified `*-Update.img` & On-Deck OTA

After a stock 2nd-gen deck has been updated to official Engine OS `5.4.0+` and unlocked once with `EngineX-Installer`, update it from a FAT32/exFAT USB drive with `*-Update.img` below, or tap **Settings → About / Update → Update** over Wi-Fi/Ethernet. Already running EngineX `5.3.0.x` on a 2nd-gen deck? Just tap **Settings → About / Update → Update** — `5.4.0.3` automatically downloads, SHA-256-verifies, and flashes the official Engine OS `5.4.0` system base in one step (no PC or data wipe; an official `<PREFIX>-5.4.0-Update.img` on USB also works offline). Legacy `*-Data-Bundle.tar.gz` archives are retired since `5.4.0.1` (#215; Releases ship 20 unified artifacts: `16 *-Update.img` + `4 EngineX-Installer`):

- **Denon DJ SC LIVE 4**: [`SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**: [`SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**: [`PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**: [`PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**: [`MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**: [`MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**: [`PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**: [`SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. Restore Official Firmware & Optional Companion Services

- **Restore official Engine OS 5.4.0**: boot `5.4.0.3` on the deck once, connect it to the same LAN as your computer, and run `Restore-Official-Firmware.bat` / `.command` / `.sh` (`enginex-installer --restore-stock`). On 1st-gen units, confirm the cache cleanup, remove drives with update files, enter Computer Update mode (on SC5000/SC6000 hold `MEDIA EJECT + SOURCE + LAYER` while powering on; on other 1st-gen models follow the [official update guide](https://support.enginedj.com/support/solutions/articles/69000797882)), and keep power and USB connected while it flashes official `5.4.0`; if a 1st-gen deck already hangs at the stock logo, flash EngineX and boot it once first. On 2nd-gen units, click `Revert to Stock` in the `:8080` console or run `enginex-installer --uninstall` over LAN (keeps your library and settings).
- **Computer Stems & Self-Hosted Backend (Two Modes)**:
  - **Mode A — All-in-one server**: run the login relay, optional Apple Music helper, and Stems renderer on one `Debian 12`, `Debian 13`, or `Ubuntu 24.04` server (`amd64`/`arm64`, `systemd`): `sudo bash deploy/one-click-backend.sh` (defaults to `--stems auto`, which picks `htdemucs` on hosts with an NVIDIA GPU or `>= 8 GB` RAM and falls back to `hpss` on smaller servers — r2 decks skip `hpss`-only servers in favor of a LAN worker or on-deck Stems, #238; pass `--stems demucs` to force `htdemucs`). Works anywhere decks can reach the relay URL; bind once with `enginex-installer --setup-backend` or `:8080` (fresh installs start a Quick Tunnel, or pass `--public https://relay.example.com`).
  - **Mode B — Split (lightweight relay + home computer Stems)**: run only the relay and optional Apple Music helper on a small VPS with `sudo bash deploy/one-click-backend.sh --stems none` (the relay console's Stems card shows offline by design; rerunning without `--stems none` restores Stems without re-downloading models or tokens), while a Mac/Windows/Linux computer on the decks' LAN (with Python 3) runs `stems/run-home-worker.command` (macOS Finder), `./stems/run-home-worker.sh` (macOS/Linux), or `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1` (Windows) from the unzipped installer folder (keep the window open while DJing; auto-discovered on the same LAN with no IP or password). On Apple Silicon macOS, the worker accepts `--engine auto|torch|mlx`, while Windows accepts `-Engine auto|torch`.
  - **Deck Stems processing**: `Official (Engine)` is the default after installation. On supported 64-bit models it uses Engine’s signed official processor. On 32-bit models it follows `Auto` (`Server` → `LAN Computer` → `On Deck`) because no official on-player processor is available. Every model can switch to `Auto`, `LAN Computer`, `Server`, or `On Deck` in `Settings → Services → Stems Processing` or the `:8080` WebUI. The desktop worker accepts Apple Silicon `--engine auto|torch|mlx` and Windows `-Engine auto|torch`.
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
<sub>GPL-3.0-or-later · EngineX OS is an independent open-source project not affiliated with inMusic Brands, Denon DJ, Numark, or Rane. No stock firmware binaries are distributed in this repository.</sub>
</div>

Official Engine DJ Stems can be brought from a user-installed Engine DJ Desktop and selected live with Switch Mode. See [tools/stems/README.md](tools/stems/README.md) and [deploy/stems/README.md](deploy/stems/README.md). EngineX never bundles or downloads proprietary Stems files.
