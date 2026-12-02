## EngineX OS 5.3.0.5 r2

Custom system built on the official Engine OS 5.3.0+ base for all 16 Denon DJ, Numark, and Rane standalone units. Build commit: `c7331801`. Release tag: `v5.3.0.5-r2`. Rollback point: tag `v5.3.0.5-r1`.

> **Release checks:** built from `c7331801` and signed. The three release gates (the SC5000, SC6000 and PRIME 4 images: each updates a `v5.3.0.5-r1` unit online, boots the new image and checks its services, screens, Stems and signed updates) passed 197 checks each with 0 failures. Real-deck test: two linked SC5000 ran the r2 code from 2026-11-30 to 2026-12-02. Instant Double, Drive Removal Protection, faster layer switches, LAN Stems, the `MASTER` handoff, HFS+ sticks after a pull, the Stems row, `2 Waveforms`, streaming shadow scrolling waveforms, `Spotify Audio Source`, and `Stems Processing` all passed. Full change record: [`docs/ISSUE-FIXES-5.3.0.5.md`](https://github.com/Cd1s/EngineX-OS/blob/main/docs/ISSUE-FIXES-5.3.0.5.md) (section "5.3.0.5 r2").

- **Version & filename convention**: `EngineX OS 5.3.0.5 r2` keeps version `5.3.0.5` in `Settings → About / Update` and in all 28 download filenames, while publishing under release tag `v5.3.0.5-r2`. Because decks compare the release tag segment-by-segment, units already running `v5.3.0.5-r1`, `v5.3.0.5-beta1`, `5.3.0.4`, or earlier will receive this update automatically.
- **28-artifact compatibility preserved**: this release continues to ship all 28 artifacts—16 `*-Update.img` images (8 Gen-1 + 8 Gen-2), 8 legacy `*-Data-Bundle.tar.gz` archives for 2nd-gen decks still on `5.3.0.2` / `5.3.0.3`, and 4 `EngineX-Installer-5.3.0.5-*` archives. Retirement of `*-Data-Bundle.tar.gz` is planned for `5.3.0.6+` (#215).
- **Online User Guide (English / Simplified Chinese / Traditional Chinese)**: [https://enginexdj.com](https://enginexdj.com)

---

### What Changed Since 5.3.0.5 r1

#### 1. Official Engine OS 5.3.0 Bugs Fixed in r2

Each item below is a verified defect in unmodified stock Engine OS 5.3.0 addressed by EngineX in r2:

- **Zoomed waveforms going blank (#336)**: Scrolling zoomed waveforms no longer turn blank mid-set (verified on real SC5000 decks).
- **Loud pop and master output going silent (#336)**: Protects the master output against sudden digital pops that previously muted audio until a reboot.
- **FLAC tracks dropping silent mid-song (#336)**: FLAC tracks with embedded metadata markers no longer cut out while the playhead keeps moving.
- **Auto-loops drifting out of phase in Sync (#336)**: Auto-loops that wrap across loop boundaries stay beat-locked in Sync (verified on real SC5000 decks).
- **Mac-synced tracks showing red and unplayable (#322, #336)**: Tracks synced from macOS with accented or non-Latin characters, trailing spaces, or short filenames now load normally.
- **Wi-Fi lag and 5-second online disconnects (#309, #336)**: Keeps Wi-Fi power saving off across reconnects on all 16 models so streaming and wireless connections stay responsive.
- **UI slowdown after 2–3 hours of browsing (#336)**: Cleans up folder navigation memory and scales oversized cover art so browsing stays smooth during long sets.
- **TIDAL logging out on brief network drops (#336)**: Short Wi-Fi hiccups during token refresh no longer sign you out of TIDAL or unload tracks.
- **USB recording stopping after ~10 minutes (#336)**: Expands the USB recording buffer from 4 seconds to 24 seconds so slow USB sticks do not abort set recordings.
- **4-Deck and 2-Deck Split layer-switch lag**: Switching layers no longer rebuilds hundreds of on-screen controls on every press.
- **Instant Double failing with `"Streaming quality mismatch"` (#336)**: Instant Double between linked units no longer aborts when a track's length is not yet reported.
- **Instant Double losing link after a peer deck restarts**: Linked players automatically reconnect their remote deck state when a partner unit reboots.
- **Overlapping drive ejects hiding `"Failed to eject"`**: Ejecting two drives back-to-back now always shows the failure alert if the second drive is still busy.
- **Mac HFS+ drives failing to mount read-write (#336)**: Clean Mac `HFS+` (`Mac OS Extended`) drives mount read-write across all 16 models instead of failing or dropping read-only drives.
- **Corrupt or empty playlist libraries on USB/SD drives (#336)**: Repairs broken playlist order chains and duplicate entries on insert, and restores your playlists from automatic snapshots if a database is damaged or wiped.
- **Engine DJ Desktop 5.0.0 playlists disappearing (#336)**: Restores playlists that Engine DJ Desktop 5.0.0 Sync Manager hid on exported drives.
- **Cloned backup drives losing overview waveforms (#336)**: Twin cloned USB or SD drives keep their color overview waveforms after a reboot.
- **Missing covers and stalls after Engine 5.0 upgrade (#336)**: Repairs missing album art links and downscales oversized images on insert so playback does not stutter.
- **Bloated play-history databases slowing drive mount (#336)**: Cleans up old deleted history entries on insert while keeping all visible play-history sessions intact.
- **`Hide Title/Artist` disabling physical Stems controls (#336)**: Turning on `Hide Title/Artist` no longer disables the hardware Stems buttons or stem level controls.
- **Downloaded Dropbox tracks refusing to play offline (#336)**: Dropbox tracks already downloaded to your drive now load and play without an internet connection.
- **Search filter checkboxes resetting on reboot (#336)**: Your selected search filter fields (such as Title, Artist, BPM, or Key) now persist across restarts.

#### 2. EngineX Fixes in r2

- **4-Deck and 2-Deck Instant Double**: Holding `SYNC` (or double-pressing `LOAD` or the browse knob) on an empty deck skips silent shadow copies, switches to the partner player's drive even if `Source` was never opened, and restores your previous browse source in 1.3–1.7 s.
- **Motorized platter `Stop Time` in Linked View (#329)**: On `SC5000M` and `SC6000M`, the physical `Stop Time` braking knob now works when `Show Linked Player` is `On` (`4 Decks` and `Paired Player`) as well as in `Stock`.
- **Stock `Apple Music`, `Amazon Music`, and `Dropbox` sign-in restored (#257, #323)**: Keeps the stock `Apple Music`, `Amazon Music`, and `Dropbox` sources intact alongside `Apple Music (EngineX)`.
- **64-bit internal storage expansion and boot protection (#244, #291, #311, #353, #355)**: Expands internal storage on `PRIME 4 G2` and `SYSTEM ONE` from 64 MiB to the full ~20.8 GiB automatically, stops intentional settings restarts from triggering recovery mode, and keeps saving settings even when storage is full.
- **Faster Eject and Mac HFS+ recovery after surprise pulls (#301)**: Drives eject without unnecessary background restarts, and 256 GB+ Mac `HFS+` sticks that were unplugged without ejecting mount read-write again after one health check while carrying back any cues saved while read-only.
- **Rekordbox MP3/M4A timing, USB artwork, background import, and cancelled loads (#253, #301, #318, #328)**: Keys rekordbox MP3 grid, cue, and loop offsets on the encoder (`LAME` vs `Lavc`/`Lavf`) across both CBR `Info` and VBR `Xing` tracks (with an `edts/elst` edit-list priming fallback for FFmpeg-encoded AAC `.m4a` files without `iTunSMPB`), re-stages `r1`-imported sticks automatically on insert, reads rekordbox album art directly from the USB stick without copying files, finishes large imports in the background while you play without interrupting audio, and clears cancelled track lookups immediately.
- **Cached local tracks protected during long sets**: Background cache cleanup no longer deletes the cached copy of a track that is still loaded or was played within the last 15 minutes.
- **Shadow deck waveforms, live beat-grid edits, loops, and beat-phase meter (#346)**: Streamed tracks build full color overview waveforms, and shadow decks mirror live beat-grid edits (#346), active and exited loops, and a smooth beat-phase meter without jitter.
- **Computer LAN Stems fallback (#197)**: If a computer running LAN Stems disconnects or stalls mid-song, the deck seamlessly finishes the remaining Stems separation itself.
- **Single-tap settings, `Dual-Column Browser`, and streaming cover cache (#316, #336)**: Settings toggles apply on a single tap, `Dual-Column Browser` shows `Genre` (or the active `Year`, `Date Added`, or `Comment` sort), and missing streaming covers are not re-requested on every scroll.
- **4-pad `STEMS`, TIDAL browse, and hardware polish (#316, #325, #326, #332, #337, #344)**: Keeps `SC LIVE 2` 4-pad `STEMS` on Bank 1, removes stuck `"Download failed"` badges on real TIDAL accounts, limits browser preview taps to the waveform area (#337), translates `:8080` login errors (#344), applies `Pad LED Brightness` in ~0.5 s (#325), remembers Wi-Fi/Bluetooth off state across reboots (#326), preserves manual `Pitch Range` when turning `Smart Sync` off (#316), and keeps `minimal-club-mode` 1.2.2 paused across reboots.

#### 3. New in r2 (With Exact Menu Paths)

- **`Profile → Safety → Drive Removal Protection`** (`On` by default, synced with `:8080` Web Console `Deck → Library, network & system → Drive Removal Protection`): Keeps cached local tracks up to 150 MiB playing after `Eject → Eject anyway` or an accidental USB/SD pull while reserving at least 256 MiB of free internal storage.
- **`Layout → ENGINEX VIEW PRESET → Show Linked Player` & `Deck Role`** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`): With `Show Linked Player` `On`, stock `Layout → PERFORMANCE LAYOUT → Decks` and `Waveforms` work independently (`2 Decks + 2 Waveforms` is Paired Player, `4 Decks + 2 Waveforms` shows four track headers with two large waveforms, and `4 Decks + 4 Waveforms` shows all four waveforms; Deck 1 stays on top on both units in every 2-lane layout); `Deck Role` offers `Auto`, `1`, and `2` in `2 Decks` and all seven choices in `4 Decks`, while the note under `Show Linked Player` names this unit's deck and warns when both units take the same deck.
- **`Layout → ENGINEX VIEW PRESET → Linked View → Line In`, `Share Decks`, and `Show Console` (#329)**: 4-channel consoles (`PRIME 4`, `PRIME 4+`, `SC LIVE 4`, `PRIME 4 G2`) set `Linked View` to `Line In` to display linked players on `Line` / `AUX` channels, while standalone players add `Share Decks` and `Show Console`.
- **`Settings → Services → Cloud → WebDAV` (`WebDAV Servers`) and `NAS` (`NAS Servers`) (#335)**: Configure multiple named WebDAV and NAS servers via phone QR or `Enter manually` (synced with `:8080` `Music → Network source`), each listed separately in `Sources`.
- **`Settings → Services → Spotify Audio Source`** (synced with `:8080` Web Console `Music → Spotify audio source`): Choose the Spotify audio matching source (`Auto`, `Deezer`, `NetEase`, `Beatport`, `Apple Music`, or `SoundCloud`) directly on the touchscreen.
- **`Settings → Services → Stems Processing`** (synced with `:8080` Web Console `Deck → Deck display & audio → Stems processing`): Choose `Auto`, `LAN Computer`, `Server`, or `On Deck` for Stems separation (explicit remote modes fall back on-deck if unavailable); on macOS, `enginex-stemsd` disables its preflight free-memory gate by default (`0` / off, overridable via `-min-free-mb`) so 8 GB Apple Silicon Macs are not skipped under cached memory pressure.
- **`Settings → Device → Copy logins from another deck` and `Undo copied logins` (#335)**: Copies streaming accounts and WebDAV/NAS servers between linked decks using an 8-character `Device code`, with one-tap `Undo copied logins`.
- **`Profile → Library → rekordbox Library View` (#327)** (synced with `:8080` `Deck → Library, network & system → rekordbox Library View`): Chooses how dual-library rekordbox 7 drives appear in the browser (`Three Folders`, `Merged`, `Device Library`, or `OneLibrary`).
- **Engine `Stems` row inside each rekordbox folder**: On 32-bit models in `Three Folders` view, `Merged Library`, `Device Library`, and `OneLibrary` each place Engine's `Stems` list at the top of the folder.
- **Automatic rekordbox Hot Cue, Memory Cue, and Loop write-back (#321)**: Cues and loops edited on the deck save back to rekordbox 6 and 7 USB drives automatically after 5 s idle and on Eject (with a backup on the stick and a manual button under `:8080` `Extras → Write cues back to rekordbox USB`).
- **On-deck `Track Info` editing for `Label`, `Comment`, and `Genre` (#314)**: Long-press any track to open `Track Info`, tap `Label`, `Comment`, or `Genre` to edit with the on-screen keyboard, and save back to Engine and rekordbox drives.
- **Double-tap FX `Frequency` reset (#317) and `SC LIVE 2` / `SC LIVE 4` FX target badge (#276)**: Double-tapping an effect's `Frequency` bar on consoles resets it to `All Bands`, and `SC LIVE 2` / `SC LIVE 4` show a read-only `FX` target badge (`1`–`4`, `Main`, or `–`) next to the effect name matching the hardware FX assignment switch.
- **`Layout → ENGINEX VIEW PRESET → Beat Jump Pad Bank` (#261, #286)**: Adds a `Shift + LOOP` Beat Jump pad mode on `SC5000`, `SC5000M`, `SC6000`, and `SC6000M` (`Off` by default; Pad 1 jumps back, Pad 2 jumps forward).
- **`:8080` Live Stream `Shoutcast (AAC)` broadcast mode (#138, #345)**: `Remote & live → Live Stream` now streams to `Shoutcast (AAC)` servers (`128`, `192` default, or `320 kbps` on `port + 1` with Shoutcast 2 stream ID support and live track titles) alongside `Icecast (WAV)` and direct `/live.wav` listening.
- **Streaming playlist Sort button and service icons (#305, #316)**: Adds a top-bar Sort button (`BPM`, `Key`, `Rating`, `Song`, `Artist`) to streaming playlists on all 16 models and shows each track's service icon in lists.
- **`:8080` Web Console `Deck → Library, network & system → Audio underruns (xruns)` (#235)**: Displays a live audio-dropout counter in the web console and in downloaded diagnostic logs.
- **64-bit `PRIME 4 G2` and `SYSTEM ONE` additions (#244, #291, #353, #355)**: Enables `Profile → Playback → Stems EQ Mode`, swipe-left streaming Stems Pro, `Drive Removal Protection`, all 21 DSP guards, and ~20.8 GiB internal storage expansion on both models, plus `Settings → Mixer → Crossfader Reverse` and `Linked View → Line In` on `PRIME 4 G2`.
- **`Profile → Playback → Color FX Style` on 64-bit `PRIME 4 G2` (#359)**: Maps `Spiral`, `Pitch Echo`, `Slip Roll`, `Dub Echo`, and `Space` (with post-fader echo and reverb tails) to the four channel `FILTER` knobs on `PRIME 4 G2`, available in `Profile → Playback → Color FX Style` and the `:8080` Web Console (thanks to community contributor dinjay732-source).
- **Backend / Stems deployment modes (`--stems auto` default, `--stems none`) & deck fallback order**: `deploy/one-click-backend.sh` now defaults to `--stems auto` on `Debian 12`, `Debian 13`, and `Ubuntu 24.04` (picking `htdemucs` on hosts with an NVIDIA GPU or `>= 8 GB` RAM and falling back to `hpss` on smaller servers, which r2 decks skip in favor of a LAN worker or on-deck Stems, #238; `--stems demucs` forces `htdemucs`), while `--stems none` runs Mode B (relay and optional Apple Music helper on a lightweight server plus `stems/run-home-worker` on a LAN computer; the relay console's Stems card shows offline by design, and rerunning without `--stems none` restores Stems without re-downloading models or tokens). For each track, decks try the configured `htdemucs` backend → auto-discovered LAN `htdemucs` worker → on-deck basic separator (also finishing mid-track if remote Stems stops, #197).

#### 4. What Got Faster in r2

- **LAN computer Stems (#197)**: A 6:33 track separates in **74.8 s (~5.3× real time)** on a **real SC5000 + Mac mini**, and a 5-minute track drops from **101.5–103.0 s to 35.0–37.9 s (`2.7×–2.9×` faster, transfer helper `3×` faster)** on a **deck-speed test replica**.
- **Rekordbox USB mount, in-place artwork, and cue write-back (#253, #301, #321)**: On a **real SC5000**, a dual-library HFS+ drive mounts in **545 ms**, reading artwork in place skips a **~20-minute (2,267-cover)** copy pass, a 6,000-track drive loads a track over Link in **1.5 s**, and unchanged cue checks drop from **1.9 s to 125 ms**; on a **deck-speed test replica**, unplugged 256 GB HFS+ drives mark clean in **6 ms** (mounting read-write in **10.0 s** instead of timing out past 17 s), unchanged re-inserts drop to **205–917 ms** (**1,027–1,110 ms vs. 7,810 ms** with covers), cold first track load on 6,000 tracks drops to **336–500 ms**, and incremental cue write-back updates only changed database pages (**1,981–4,768 ms vs. 2,517–5,449 ms**).
- **Drive Eject speed**: On a **real SC5000**, Mac HFS+ drives unmount immediately on Eject instead of retrying for 40 s (`target is busy`); on a **mount test replica**, eject checks drop from **585 ms to 2–5 ms** (and **583+ ms to 201–220 ms** when writing back cues).
- **Layer switching, beat-phase meter, play history, and pad brightness (#325, #336)**: In the **Engine test environment**, 4-waveform layer switching drops from **785.5 ms to 135 ms (`5.8×` faster)**, linked shadow beat-phase meter lag drops from **831.1 ms to 55.0 ms (`15.1×` lower)**, mounting a drive with 25,000 old deleted history entries drops from **73.20 ms to 3.77 ms (`19.4×` faster)**, missing streaming cover requests drop from **160/min to 0/min**, and hardware `Pad LED Brightness` responds in **~0.5 s instead of up to 10 s**.

---

### For 64-bit Owners (PRIME 4 G2, SYSTEM ONE)

- **Internal storage expansion & boot protection (#244, #291, #353, #355)**: Internal storage expands online automatically from 64 MiB to ~20.8 GiB, with safe settings backups even when storage is full.
- **`Stems EQ Mode` & streaming Stems on both models**: `Profile → Playback → Stems EQ Mode` and swipe-left streaming Stems (using stock Stems Pro) work on both **PRIME 4 G2** and **SYSTEM ONE**, alongside `Profile → Safety → Drive Removal Protection` and all **21 DSP audio guards**.
- **`Color FX Style`, `Crossfader Reverse` & `Linked View → Line In` on PRIME 4 G2 (#329, #359)**: `Profile → Playback → Color FX Style` (`Spiral`, `Pitch Echo`, `Slip Roll`, `Dub Echo`, `Space` on the four channel `FILTER` knobs, contributed by dinjay732-source), `Settings → Mixer → Crossfader Reverse`, and `Layout → ENGINEX VIEW PRESET → Linked View → Line In` are active on **PRIME 4 G2** (**SYSTEM ONE** keeps its hardware Crossfader Reverse switch).
- Extended 64-bit `Reverb` tail and Rekordbox on-demand wave/grid loading continue in upcoming releases.

---

### Known Limits

- Remaining items deferred past r2: extended 64-bit `Reverb` tail and Rekordbox on-demand wave/grid loading noted above (`#329` motorized platter `Stop Time` in Linked View and `#359` `PRIME 4 G2` 4-channel `Color FX Style` are included in this release; physical `PRIME 4 G2` knob and acoustic validation is pending).
- Bluetooth audio output adds ~150–250 ms latency (suitable for monitoring, not beatmatching); on-deck Stems on 32-bit units remain basic spectral separation compared to LAN `htdemucs`; do not unplug HFS+ drives during writes without Eject (2 TB+ pulled HFS+ drives that exceed the 17 s pre-mount check budget fall back read-only safely); and Spotify matches audio on another signed-in service due to upstream key restrictions.

---

### How to Upgrade or Install

- **Already running EngineX OS `5.3.0.5-r1` or earlier (all 16 models)**: connect to Wi-Fi or Ethernet and tap `Settings → About / Update → Update`. Music, libraries, and settings are kept. Units on `5.3.0.5-r1` verify `RELEASE-TAG.txt` (`v5.3.0.5-r2`) and `SHA256SUMS.txt.sig` and upgrade cleanly over the same `5.3.0.5` version number. Legacy 2nd-gen units on `5.3.0.2` / `5.3.0.3` bridge through `*-Data-Bundle.tar.gz` one final cycle before bundles retire in `5.3.0.6+`.
- **First-time install on a 1st-gen unit** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`, `PRIME 4`, `PRIME 2`, `PRIME GO`, `Mixstream Pro`): copy your model's `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive and select it in `Settings → About / Update → Firmware Update Mode → Options`.
- **First-time install on a stock 2nd-gen unit** (`SC LIVE 4`, `SC LIVE 2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+`, `Mixstream Pro Go`, `PRIME 4 G2`, `SYSTEM ONE`): update to official Engine OS `5.3.0` or newer first using Engine DJ's official updater (`EngineX-Installer` checks the installed stock version and refuses older firmware), back up internal music/settings while running (USB unlock flash erases internal storage), and run `EngineX-Installer-5.3.0.5-*`.
- **Going back to stock**: boot `5.3.0.5` once, shut down normally, and run `Restore-Official-Firmware.*` (`enginex-installer --restore-stock`).

---

### SHA-256 Checksums (28 Release Artifacts)

> `SHA256SUMS.txt` (SHA-256 `0c23bfcedcf67a6ea1ace9a18c9434b60b0794692288750e07055831402dd4c8`), its signature `SHA256SUMS.txt.sig` and `RELEASE-TAG.txt` (`v5.3.0.5-r2`) are uploaded alongside the 28 artifacts below, 31 files in total.

| File | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `3ace998a8e915dd5f56c023b893fa18da1bc94c7e7f1dfd7b403d615916cba8c` |
| `MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `b3c5c2e5e8e1068a1712328e4178401caf1d5fc76d555f87a86236f7a2546b08` |
| `MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `67cba1409b099ba4e5bee6f1ce9d3f553c4e61a1fa5adf13f2385e8d2b9d9f31` |
| `PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `3ace998a8e915dd5f56c023b893fa18da1bc94c7e7f1dfd7b403d615916cba8c` |
| `PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `3ace998a8e915dd5f56c023b893fa18da1bc94c7e7f1dfd7b403d615916cba8c` |
| `PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `8301e5dd1569926ccecce9bc997683c0de2d09cf5559b7e337c29538960274e0` |
| `PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `31f74e3289c74cf7537d532a868272fd876956d8138999dbddb3e83aab3027b1` |
| `PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `fd0069004db8cebefb1d0270f0ca33a727410eded7d484f1503a8adf49c338e3` |
| `PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `8064158e5d406c35c5ed4a95a0c891d9ca2fef36f16df85a3c8fea449fcf5685` |
| `SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `fd0069004db8cebefb1d0270f0ca33a727410eded7d484f1503a8adf49c338e3` |
| `SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `fd0069004db8cebefb1d0270f0ca33a727410eded7d484f1503a8adf49c338e3` |
| `SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `435e5e0a87e2fa0b6073b9fbcc90fba21f979d176b660868bb2217a89dfd0d37` |
| `SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `435e5e0a87e2fa0b6073b9fbcc90fba21f979d176b660868bb2217a89dfd0d37` |
| `SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `4e48475c452483d5c3f4c5723c60c366e1f7acbbfd4dc226bacafab4bb86934e` |
| `SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `5809856bf4f263fce27725be118099fe888da26a5f6b8750fd8dae9e6d9e1b69` |
| `SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `1a5abcd3e8de682814b963733093ae6682caf8fc93c17cf6569e0418b62f6343` |
| `MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `2e72a57fc7783b0a8b7300f4d1378c20af00bad4ae12a15104012c1c77b512f0` |
| `MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `5ebecbb7366d16615ca81c875cdd524f3e7c0e880efc2b13deb4071eee4afa37` |
| `PRIME4G2-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `9bbb37dad02a9e132bf5b2a0bbc3d389e325875020d8d1607267bb1224b57a08` |
| `PRIME4PLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `012cb86f963d8ab833618114ac9b60f54db6a50dc41bbae60bbf922a076bc2b8` |
| `PRIMEGOPLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `5445e7d59e22a056efcfb0c155df6b28fde5b3e3c3d963ca5684d37e713e0751` |
| `SCLIVE2-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `47bbfbbca9565651c8d1ef481fc9815ed21cc73baf343733553f054ee5693f0e` |
| `SCLIVE4-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `f61458e60f02edc0e52437455b039db9c5441dcdbf9e83dcc55417e3b9833522` |
| `SYSTEMONE-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `1f1c81536154a48562597e19ae4ac8bd122e50c0b2044e434e824e1c3c30551b` |
| `EngineX-Installer-5.3.0.5-linux-amd64.tar.gz` | `b16808b4b3c2bef39d5b1b83934397f2afdfdb2186470fa178434db66e24f00a` |
| `EngineX-Installer-5.3.0.5-macos-amd64.zip` | `c0c1bceb125fc5d2f54d4a4a0d9d127a8e2f89ef979ccef62e52a4bc899531eb` |
| `EngineX-Installer-5.3.0.5-macos-arm64.zip` | `0e05951a13cddddf3d1dff48813a523bc653ee6402eb3a459f6d78b85e78b3eb` |
| `EngineX-Installer-5.3.0.5-windows-amd64.zip` | `01a841abec979e720da103a1517e86e46804ea337ca5bae1807488a544ce54c9` |
