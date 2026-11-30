## EngineX OS 5.3.0.5 r2

Custom system built on the official Engine OS 5.3.0+ base for all 16 Denon DJ, Numark, and Rane standalone units. Build commit: `<!-- TBD: final r2 build commit -->`. Release tag: `v5.3.0.5-r2`. Rollback point: tag `v5.3.0.5-r1`.

> **Placeholder — Release Verification Pending:** `<!-- TBD: record final release-gate results, real-deck verification status, and full change record reference after the release build completes. -->`

- **Version & filename convention**: `EngineX OS 5.3.0.5 r2` keeps version `5.3.0.5` in `Settings → About / Update` and in all 28 download filenames, while publishing under release tag `v5.3.0.5-r2`. Because decks compare the release tag segment-by-segment, units already running `v5.3.0.5-r1`, `v5.3.0.5-beta1`, `5.3.0.4`, or earlier will receive this update automatically.
- **28-artifact compatibility preserved**: this release continues to ship all 28 artifacts—16 `*-Update.img` images (8 Gen-1 + 8 Gen-2), 8 legacy `*-Data-Bundle.tar.gz` archives for 2nd-gen decks still on `5.3.0.2` / `5.3.0.3`, and 4 `EngineX-Installer-5.3.0.5-*` archives. Retirement of `*-Data-Bundle.tar.gz` is planned for `5.3.0.6+` (#215).
- **Online User Guide (English / Simplified Chinese / Traditional Chinese)**: [https://enginexdj.com](https://enginexdj.com)

---

### What Changed Since 5.3.0.5 r1

#### 1. Official Engine OS 5.3.0 Bugs Fixed in r2

Each item below is a verified defect in unmodified stock Engine OS 5.3.0 addressed by EngineX in r2:

- **Mac-synced tracks with accented, non-Latin, trailing-space, or FAT 8.3 paths (#322, #336)**: stock 5.3.0 checks file paths with byte-exact string matching and no Unicode normalization, leaving Mac-synced tracks red and unplayable; EngineX normalizes NFD/NFC forms and resolves trimmed and FAT 8.3 paths at mount.
- **Broken playlist chains, orphan/duplicate `PlaylistEntity` rows & lagging `sqlite_sequence` (#336)**: stock 5.3.0's delete trigger only cleans when `OLD.trackId > 0` and allows duplicate `NULL`-UUID rows; EngineX repairs chains, orphans, duplicates, and sequence floors at mount.
- **Silent 0-playlist library wipes & corrupt database handling (#336)**: stock 5.3.0 unlinks corrupt `m.db` and blocks drives on corrupt `hm.db`; EngineX keeps crash-safe library snapshots, restores wiped/corrupt libraries, and quarantines corrupt `hm.db`.
- **Zoomed scrolling waveforms intermittently turning blank (#336)**: stock 5.3.0 latches `m_waveformBuilderStarted` before failure exits and omits visibility/GL guards in `RMSNodeCache::populateNode`; EngineX guards both paths (verified on real SC5000 decks).
- **Wi-Fi power-save lag and 5-second online-check disconnects (#309, #336)**: stock 5.3.0 enables `brcmfmac` `pwr_save=1`; EngineX keeps Wi-Fi `power_save off` and ARP isolation across reconnects on all 16 models.
- **2–3 hour session UI slowdown & frame drops (#336)**: stock 5.3.0 leaks QML `BreadcrumbStackView` proxy models on folder navigation and decodes unscaled album-art slots synchronously; EngineX destroys old proxy models and bounds artwork decode dimensions.
- **FLAC tracks going silent mid-track while playhead keeps moving (#336)**: stock 5.3.0's single-shot `avcodec_decode_audio4` drops audio frames when FLAC packets hit false sync headers; EngineX scrubs false sync words and drains multi-frame packets.
- **Auto-loops drifting off the beat grid across wrap boundaries in Sync (#336)**: stock 5.3.0's `LoopRegion::isLengthMultipleOf` divides `0 - rem` by `rem` (`-1.0`); EngineX fixes the remainder check so wrapped auto-loops stay phase-locked (verified on real SC5000 decks).
- **TIDAL token-refresh dropouts triggering full logout & ejecting tracks (#336)**: stock 5.3.0 calls `Triggering logout` on any failed `refreshAccessToken()`; EngineX's gateway persists in-flight and spent refresh-grant markers and returns transient `503` without logging out.
- **Post-5.0 artwork migration missing covers & playback stalls (#336)**: stock 5.3.0 decodes full-resolution artwork on the GUI path and leaves empty/text-hash migration rows unrepaired; EngineX reconciles `AlbumArt` rows and downscales oversized covers at mount.
- **USB set recording stopping after ~10 minutes (#336)**: stock 5.3.0 hardcodes a 4-second `RecorderDsp` ring buffer; EngineX expands it to 24 seconds.
- **Loud pop followed by master silence until reboot (#336)**: stock 5.3.0 lacks `NaN`/`Inf` clamping on master `float → S32_LE` output and ignores `-EBADFD` in ALSA `xrun_recovery`; EngineX scrubs `NaN`/`Inf` and recovers `-EBADFD` without rebooting.
- **HFS+ mount failures & read-only hot `m.db-journal` handling (#336)**: stock 5.3.0 rewrites `hfsplus` mounts to missing `ufsd` (`ENODEV`) and drops read-only drives; EngineX mounts clean HFS+ read-write across all 16 models and tracks `m.db-journal` when seeding read-only views.
- **Engine DJ Desktop 5.0.0 Sync Manager hiding playlists (`isPersisted=0`) (#336)**: stock 5.3.0 queries `WHERE isPersisted = 1`; EngineX restores stripped playlist flags when `.recover-playlists` is present.
- **History database (`hm.db`) soft-delete tombstone bloat (#336)**: stock 5.3.0 leaves `isDeleted=1` rows and unindexed `Historylist` rows forever; EngineX purges tombstones and orphans at mount without deleting visible history sessions.
- **False `"Streaming quality mismatch"` aborting Instant Double (#336)**: stock 5.3.0 only exempts `TrackLength < 0` in `InstantDoubleControl::doPositionSync()`; EngineX also exempts `0`.
- **Twin cloned USB/SD drives losing RGB overview waveforms on reboot (#336)**: stock 5.3.0 resets `Information.uuid` in `m.db` without renaming `OverviewData/<old-uuid>/*.rgb`; EngineX migrates the overview folder to the new UUID.
- **`Hide Title/Artist` disabling physical Stems buttons & `StemsLevel` (#336)**: stock 5.3.0 clears `Track/Stemmed` whenever `Hide Title/Artist` turns on; EngineX preserves `Track/Stemmed`.
- **Offline-downloaded Dropbox tracks refusing to play offline (#336)**: stock 5.3.0 returns `false` for `DropboxProvider::supportsOfflineLibrary`; EngineX localizes Dropbox rows whose audio file is complete on the drive.
- **Search-filter checkboxes resetting after restart (#336)**: stock 5.3.0 skips saving `SearchRestraintRoles` on embedded units; EngineX persists selected search fields in `settings.conf`.
- **Overlapping Ejects hiding `"Failed to eject"` prompts**: stock 5.3.0 `EjectDialog.qml` uses a single global `EjectionInProgress` flag that clears when the first drive finishes, hiding a second drive's failure prompt while `EjectDriveJob` waits forever; EngineX posts the failure prompt whenever `EjectionFailed` becomes true.
- **Peer restarts dropping Link remote state for Instant Double**: stock 5.3.0 `JsonRetriever.qml` writes `/RemoteState/<uuid>/Register` only once and never retries if the peer was restarting; EngineX re-registers unfilled retriever nodes automatically.
- **4-Deck & 2-Deck Split layer toggles rebuilding 299–497 QML objects per press**: stock 5.3.0 destroys and recreates `DeckPads` and `DeckTrackData` on every layer press and keeps hidden `bottomPads` loaders active; EngineX keeps them instantiated and toggles visibility only.
- **`Eject → Eject anyway` unloading cached local tracks & per-2-MiB `fdatasync`**: stock 5.3.0 unconditionally unloads playing local tracks and syncs flash every 2 MiB; EngineX's `Drive Removal Protection` keeps playing cached tracks (up to 150 MiB) from `/data/inMusicTempFiles` and skips per-2-MiB `fdatasync` on temp copies.
- **Blocked core dumps when `/data/coredumps.enabled` is present**: stock 5.3.0 calls `prctl(PR_SET_DUMPABLE, 0)` on non-Radxa units at every start; EngineX preserves dumpability when `/data/coredumps.enabled` exists.

#### 2. EngineX Fixes in r2

- **Built-in `Apple Music`, `Amazon Music`, and `Dropbox` sign-in boxes restored (#323, #257)**: keeps stock `Apple Music` untouched and labels EngineX's helper service `Apple Music (EngineX)`.
- **Boot safety net & 64-bit Mode C `/data` storage (#311, #244, #291, #353, #355)**: first-boot intentional restarts no longer trip crash fallback; boot markers fall back to `/run/enginex/guard` when `/data` is full; `PRIME 4 G2` and `SYSTEM ONE` Mode C `/data` partitions expand online on boot and pre-update (`64 MiB → ~20.8 GiB`) with a full-disk settings backstop and safe macOS USB write retries.
- **4-Deck & 2-Deck Instant Double**: skips silent shadow copies in both 4-Deck and 2-Deck views, and holding `SYNC` (or double-pressing `LOAD` / the browse knob) on an empty deck switches to the partner player's drive and restores your browse source afterward even if `Source` was never opened—while skipping unpopulated slots 3–4 on a 2-deck peer (`1.3–1.7 s` in 2-deck twin checks; consoles and 64-bit AZ04 stay stock).
- **Motorized platter `Stop Time` in Linked View (#329)**: on `SC5000M` and `SC6000M`, the physical `Stop Time` knob's platter braking now works in Linked View (`Show Linked Player → On`: `4 Decks` and `Paired Player`) as well as `Stock`.
- **Eject & HFS+ unmount reliability**: `edisksd-hook` skips `systemctl stop` for unloaded units, skips cue write-back when in sync (or calls the loopback gateway), marks pulled HFS+ drives clean after one passing `fsck.hfsplus -n -f` check (instead of exceeding the 17 s budget on 256 GB+ sticks), clears stale empty `/media/<label>` directories from pulled drives, and carries back `/data` cues from read-only periods on the next writable mount.
- **Rekordbox in-place covers, non-stalling background imports & on-demand cancellation (#253, #301, #328)**: serves artwork directly from `PIONEER/Artwork` (and `.PIONEER/Artwork`) locally, over Engine Link, and into MP3/FLAC shadow copies with zero cover files copied at mount; continues background imports at idle priority while playing (pausing only during track loads); clears stale `"conversion in progress"` locks after 5 s; and drops cancelled on-demand lookups from all three single-flight maps immediately.
- **Streamed track temp cleanup guard**: `stream-sync` temp cleanup preserves closed `/data/inMusicTempFiles` copies of currently loaded or recent (<15 min) tracks (`Failed to open cachend file` fix).
- **Streamed RGB overviews, shadow beat grids, shadow loops & smooth lead bars (#346)**: generates validated per-bin RGB overviews and progressive live analysis waveforms for streamed tracks, fills shadow copies both ways with title verification and cached fingerprints, updates shadow beat grids live in place (#346), mirrors active/exited loops and loop lengths on copy decks, and glides the shadow `PhaseMeter` lead bar using tempo-difference extrapolation and age compensation.
- **Settings reliability, `Dual-Column Browser` & cover miss caching (#336, #316)**: atomic setting/login snapshots apply on a single tap; `Dual-Column Browser` displays `Genre` for every sort (or `Year`, `Date Added`, or `Comment` when sorted by it); and streamed list rows cache 404 cover misses instead of re-fetching on every list refresh.
- **4-pad `STEMS`, TIDAL, UI & hardware fixes (#332, #316, #325, #326, #337, #344)**: keeps `SC LIVE 2` 4-pad `STEMS` on Bank 1 and ignores `BANK` in `STEMS`; removes unsupported Stems swipe actions and stuck `"Download failed"` badges on real TIDAL accounts while returning HTTP 502 on upstream TIDAL errors; restricts preview taps to the drawn preview waveform (#337); shows localized `:8080` Web Console login errors (#344); applies `Pad LED Brightness` on hardware within ~0.5 s (#325); persists Wi-Fi/Bluetooth off state across reboots (#326); preserves manual `Pitch Range` when turning off `Smart Sync` (#316); re-pauses `minimal-club-mode` v1.2.2 services across reboots; retains pre-NTP boot logs while redacting credentials; and prunes ghost Link peers after timeout.
- **LAN Stems fallback & CPU guard split (#197)**: removes the local separator's CPU3 `SCHED_IDLE` guard from the LAN Stems proxy and resumes mid-track on the deck's own separator from the first missing frame if the LAN renderer stalls or disconnects.

#### 3. New in r2 (With Exact Menu Paths)

- **`Profile → Safety → Drive Removal Protection`** (also `:8080` Web Console `Deck → Library, network & system → Drive Removal Protection`; default `On`, per unit): keeps a loaded local track (up to 150 MiB, once cached in `/data/inMusicTempFiles` while keeping `min(256 MiB, /data ÷ 4)` free `/data` space) playing when you confirm `Eject → Eject anyway` or pull the drive.
- **`Layout → ENGINEX VIEW PRESET → Show Linked Player`** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`): single `Off / On` switch replacing the 3-way player `Linked View` list; when `On`, switching stock `Layout → PERFORMANCE LAYOUT → Waveforms` (`2 Waveforms` vs. `4 Waveforms`) switches live without restarting Engine between 2-lane Paired Player and 4-lane 4 Decks (migrating existing `Paired Player` / `4 Decks` views automatically).
- **`Layout → ENGINEX VIEW PRESET → Linked View → Line In`, `Share Decks`, and `Show Console` (#329)**: 4-channel consoles (`PRIME 4`, `PRIME 4+`, `SC LIVE 4`, `PRIME 4 G2`) set `Layout → ENGINEX VIEW PRESET → Linked View` to `Line In` (`Stock / Line In`) to show linked players on `Line` / `AUX` channels; standalone players add `Layout → ENGINEX VIEW PRESET → Share Decks` (when `Show Linked Player` is `Off`) and `Show Console` (when `Show Linked Player` is `On`).
- **`Settings → Services → Cloud → WebDAV` (`WebDAV Servers`) and `NAS` (`NAS Servers`) (#335)**: separate switches and multi-server managers (phone QR or on-deck `Enter manually`, synced with `:8080` Web Console `Music → Network source`) listing each enabled server by name in `Sources`, with Cloudreve/AList/OpenList `/dav/` auto-resolution and credential-safe signed redirects.
- **`Settings → Device → Copy logins from another deck` & `Undo copied logins` (#335)**: copies streaming logins and WebDAV/NAS servers between linked decks using the 8-character `Device code` (`SRP-6a`), with account-aware `Undo copied logins`.
- **`Profile → Library → rekordbox Library View` (#327)** (and `:8080` Web Console `Deck → Library, network & system → rekordbox Library View`): switches dual-library rekordbox 7 sticks among `Three Folders` (default: `Merged Library`, `Device Library`, `OneLibrary`), `Merged`, `Device Library`, and `OneLibrary` (`Applies at next insert`).
- **Engine's `Stems` row inside each rekordbox folder**: in `Three Folders` view on 32-bit units, `Merged Library`, `Device Library`, and `OneLibrary` each show Engine's `Stems` row at the top of the folder (touch or `BROWSE` knob, supporting drag-and-drop to render Stems).
- **Automatic & on-eject rekordbox Hot Cue, Memory Cue & Loop write-back (#321)**: saves cue/loop edits back to ANLZ files and `exportLibrary.db` / `export.pdb` after 5 s idle and on Eject (with a backup in `/.enginex-backup/`, plus manual trigger at `:8080` Web Console `Extras → Write cues back to rekordbox USB`).
- **On-deck `Track Info` editing for `Label`, `Comment`, and `Genre` (#314)**: long-press a track (`Track Info`), tap a field to edit with the on-screen keyboard, and write back safely to Engine and rekordbox 6/7 exports.
- **Double-tap FX `Frequency` bar reset to `All Bands` (#317) & `SC LIVE 2` / `SC LIVE 4` FX assignment badge (#276)**: on consoles with FX units, double-tapping an effect's `Frequency` bar resets it to `All Bands` (center); on `SC LIVE 2` and `SC LIVE 4`, the on-screen FX bar also shows a read-only `FX` target badge (`1`–`2` on `SC LIVE 2`, `1`–`4` on `SC LIVE 4`, `Main`, or `–` when unset) left of the effect name synced to the hardware FX assignment selector.
- **`Layout → ENGINEX VIEW PRESET → Beat Jump Pad Bank` (#261, #286)**: adds `Shift + LOOP` Beat Jump pad mode on `SC5000`, `SC5000M`, `SC6000`, and `SC6000M` (`Off` by default, with inline note `"Shift + LOOP: Pad 1 jumps back, Pad 2 jumps forward"`).
- **Streaming playlist Sort button & per-track service icons (#305, #316)**: top-bar Sort button (`BPM`, `Key`, `Rating`, `Song`, `Artist`) on streaming playlists across all 16 models, plus actual service icons (`Deezer`, `Spotify`, `Apple Music`, `NetEase Cloud Music`, `SoundCloud`, `Beatport`, `rekordbox`) on browse rows and offline playlists.
- **`:8080` Web Console `Deck → Library, network & system → Audio underruns (xruns)` (#235)**: lock-free ALSA xrun and `-EBADFD` recovery counter shown in the web console, `/v1/enginex/audio-xruns`, and the `# audio-xruns:` header of exported logs.
- **`:8080` Live Stream `Shoutcast (AAC)` broadcast mode (#138, #345)**: `Remote & live → Live Stream` now supports `Shoutcast (AAC)` (`AAC-LC · 48 kHz · stereo` at `128`, `192` default, or `320 kbps`, encoded on demand on the background core only while streaming, connecting on `port + 1`, supporting Shoutcast 2 stream ID in the username field, and sending `admin.cgi` track title updates; mount point unused) alongside `Icecast (WAV)` and direct `/live.wav` listening.
- **64-bit `PRIME 4 G2` & `SYSTEM ONE` additions (#244, #291, #353, #355)**: `Profile → Playback → Stems EQ Mode` and swipe-left streaming Stems (into stock Stems Pro) on both models, `Settings → Mixer → Crossfader Reverse` and `Layout → ENGINEX VIEW PRESET → Linked View → Line In` on `PRIME 4 G2`, all 21 DSP guards, and automatic online Mode C `/data` partition expansion (`64 MiB → ~20.8 GiB`).

#### 4. What Got Faster in r2

- **LAN computer Stems rendering (#197)**:
  - **Measured on a real SC5000 deck paired with a Mac mini**: rendered a **6:33 (393 s) track in 74.8 s (~5.3× real time, 16,916 AAC packets encoded by the renderer)** by encoding 8-channel AAC on the LAN computer (`stems-encode`).
  - **Measured on a build-host deck-speed replica (18% of one ARM core)**: a 5-minute (300 s) track renders in **35.0–37.9 s vs. 101.5–103.0 s (`2.7×–2.9×` faster)** while cutting Engine `StemRender` thread CPU from **19.2 s to 4.6 s**, and the deck Go helper proxy speeds up from **8.1× to 24.4× real time (`3×` faster, GC cycles reduced from 455–514 to 29–30)**.
- **Rekordbox USB mount, in-place artwork, unchanged re-insert & encrypted cue write-back (#253, #301, #321)**:
  - **Measured on a real SC5000 deck**: a dual-library HFS+ rekordbox stick mounts its 24 tracks and 6 lists in **545 ms** after `rb-bridge` starts (`stat 1 ms, read 56 ms, view 2 ms, build 186 ms, install 174 ms`, 0 audio xruns); reading covers in place eliminates the **~20-minute (1.8 files/s for 2,267 covers)** background cover-copy job on a 2,440-track FAT32 stick; cold on-demand load from a 6,000-track OneLibrary stick copies to the linked peer with analysis in **1.5 s** (`1.3 ms` overview serve); and an unchanged cue write-back check drops from **1.9 s to 125 ms**.
  - **Measured on a build-host deck-speed replica (18% CPU + 12 ms `dm-delay` I/O)**:
    - Clean journaled HFS+ pre-mount uses `fsck.hfsplus -q -n`; after an unclean pull of a 256 GB HFS+ stick, the Volume Header marks clean in **6 ms (`4 ms` mark + `2 ms` quick check)** after the 9.3–10.0 s read-only check so it mounts read-write at 10.0 s instead of exceeding the 17 s timeout (~28 s before).
    - Unchanged re-insert drops from **888 → 339 ms (HFS+)**, **693 → 205 ms (exFAT)**, and **1,486 → 564 ms (FAT32)** on a 2,420-track export, and from **1,192 → 362 ms (HFS+)**, **1,155 → 374 ms (exFAT)**, and **2,443 → 917 ms (FAT32)** on a 5,962-track OneLibrary export (on a 2,400-track FAT32 stick with covers: **7,810 → 1,027–1,110 ms**, with **0 background cover jobs vs. 2 min 51 s on the replica**).
    - Cold first track load on a 5,962-track OneLibrary stick drops from **424.2 → 336.2 ms (HFS+)** and **586.7 → 500.4 ms (FAT32)**.
    - Incremental SQLCipher 4 OneLibrary hot-cue write-back re-encrypts **3 / 290 pages (1.0%)** on a 2,420-track stick and **3 / 688 pages (0.4%)** on a 5,962-track stick instead of 100%, cutting total write-back from **2,517 → 1,981 ms (HFS+ 2.4k)**, **3,853 → 3,250 ms (HFS+ 6k)**, **3,984 → 3,180 ms (exFAT 6k)**, and **5,449 → 4,768 ms (FAT32 6k)**.
- **Drive Eject latency**:
  - **Measured on a real SC5000 deck**: HFS+ drive unmounts immediately on Eject instead of failing 30 times over 40 s (`target is busy`) after an overlapping eject.
  - **Measured on a build-host mount replica**: pre-unmount hook window on an in-sync stick drops from **585 ms (3 spawned helpers) to 2–5 ms (0 spawned helpers)** on real `hfsplus`/`vfat` images (`0–1 ms` in the unit harness), and pending-cue write-back via loopback gateway drops unmount time from **583+ ms to 201–220 ms**.
- **4-Deck & 2-Deck Split layer switching**:
  - **Measured in the build-host live Engine sandbox**: rebuilt QML objects per layer press drop from **367 → 3** (`4 Decks / 4 Waveforms`), **497 → 3** (`4-Deck 2 Waveforms`), **315 → 3** (`2-Deck Split`), and **482 → 0** (`SC LIVE 4 View 1`). Synchronous QML switch time drops from **53 → 17 ms unthrottled (`785.5 → 135 ms` at 18% deck-speed CPU, `5.8×` faster)** in 4-waveform mode, **95 → 53.5 ms unthrottled (`1,590 → 732 ms` at 18% CPU)** in 2-waveform mode, and **67.5 → 44.5 ms unthrottled (`1,035.5 → 692 ms` at 18% CPU)** in 2-Deck Split.
- **Shadow copy `PhaseMeter` lead bar lag**:
  - **Measured in a build-host 2-unit Engine twin**: median needle lag drops from **831.1 → 55.0 ms (`15.1×` lower)** at 128 vs. 132 BPM, **831.8 → 128.4 ms (`6.5×` lower)** in reverse, and **803.1 → 66.1 ms (`12.1×` lower)** at +4% pitch, while frame coverage rises from **82–87% to 98–99%** with no extra HTTP posts (~1.85 Hz).
- **History database (`hm.db`) mount attach & streamed lookups (#336)**:
  - **Measured in the build-host Engine sandbox**: pruning 25k soft-deleted rows and 15k orphans cuts `hm.db` attach time from **73.20 ms to 3.77 ms (`19.4×` faster)** and shrinks `hm.db` from **25.1 MiB to 164 KiB**.
  - **Measured in the UI pack & gateway harnesses**: missing-cover requests on 10 streamed rows refreshing every 3 s drop from **162/min (first min) and 160/min (later min) to 10/min (first min) and 0/min (later min)**; streamed audio fingerprint reads across 2 resolving deck posts + 10 `/perf` polls drop from **12 reads to 1**.
- **Hardware `Pad LED Brightness` response (#325)**: applies on hardware pads within **~0.5 s instead of up to 10 s** on an idle deck.

---

### For 64-bit Owners (PRIME 4 G2, SYSTEM ONE)

- **Online Mode C `/data` partition expansion & boot resilience (#244, #291, #353, #355)**: Mode C `64 MiB` `/data` partitions expand online at boot and before updates to use the full ~20.8 GiB partition, backed by a full-disk settings save backstop, `/run/enginex/guard` boot-marker fallback, and safe pre-write macOS USB retries.
- **`Stems EQ Mode` & streaming Stems on both models**: `Profile → Playback → Stems EQ Mode` and swipe-left streaming Stems (using stock Stems Pro) work on both **PRIME 4 G2** and **SYSTEM ONE**, alongside `Settings → Profile → Safety → Drive Removal Protection` and all **21 DSP event & transition guards**.
- **`Crossfader Reverse` & `Linked View → Line In` on PRIME 4 G2**: `Settings → Mixer → Crossfader Reverse` and `Layout → ENGINEX VIEW PRESET → Linked View → Line In` are active on **PRIME 4 G2** (**SYSTEM ONE** keeps its hardware Crossfader Reverse switch).
- Remaining 64-bit Batch 2+ engine hooks (`Color FX Style`, extended `Reverb` tail, and 64-bit `rb-ondemand` / shadow analysis C hooks) continue in upcoming releases.

---

### Known Limits

- Remaining open hardware/unmerged items deferred past r2: `#250` `QQuickPixmapRea` measurement on SC LIVE 4 and 64-bit Batch 2+ hooks noted above (`#329` motorized platter `Stop Time` in Linked View is fixed in this release).
- Bluetooth audio output adds ~150–250 ms latency (suitable for monitoring, not beatmatching); on-deck Stems on 32-bit units remain basic spectral separation compared to LAN `htdemucs`; do not unplug HFS+ drives during writes without Eject (2 TB+ pulled HFS+ drives that exceed the 17 s pre-mount check budget fall back read-only safely); and Spotify matches audio on another signed-in service due to upstream key restrictions.

---

### How to Upgrade or Install

- **Already running EngineX OS `5.3.0.5-r1` or earlier (all 16 models)**: connect to Wi-Fi or Ethernet and tap `Settings → About / Update → Update`. Music, libraries, and settings are kept. Units on `5.3.0.5-r1` verify `RELEASE-TAG.txt` (`v5.3.0.5-r2`) and `SHA256SUMS.txt.sig` and upgrade cleanly over the same `5.3.0.5` version number. Legacy 2nd-gen units on `5.3.0.2` / `5.3.0.3` bridge through `*-Data-Bundle.tar.gz` one final cycle before bundles retire in `5.3.0.6+`.
- **First-time install on a 1st-gen unit** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`, `PRIME 4`, `PRIME 2`, `PRIME GO`, `Mixstream Pro`): copy your model's `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive and select it in `Settings → About / Update → Firmware Update Mode → Options`.
- **First-time install on a stock 2nd-gen unit** (`SC LIVE 4`, `SC LIVE 2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+`, `Mixstream Pro Go`, `PRIME 4 G2`, `SYSTEM ONE`): update to official Engine OS `5.3.0` or newer first using Engine DJ's official updater (`EngineX-Installer` checks the installed stock version and refuses older firmware), back up internal music/settings while running (USB `/data` flash erases `/data`), and run `EngineX-Installer-5.3.0.5-*`.
- **Going back to stock**: boot `5.3.0.5` once, shut down normally, and run `Restore-Official-Firmware.*` (`enginex-installer --restore-stock`).

---

### SHA-256 Checksums (28 Release Artifacts)

> **Placeholder — Final Build Artifacts:** `SHA256SUMS.txt`, `SHA256SUMS.txt.sig`, and `RELEASE-TAG.txt` (`v5.3.0.5-r2`) are uploaded alongside the 28 artifacts below (31 files total). Populate all 28 checksums from `SHA256SUMS.txt` after the final release build and signature verification pass.

| File | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME4G2-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIME4PLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `PRIMEGOPLUS-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SCLIVE2-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SCLIVE4-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `SYSTEMONE-5.3.0.5-EngineX-OS-Data-Bundle.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `EngineX-Installer-5.3.0.5-linux-amd64.tar.gz` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `EngineX-Installer-5.3.0.5-macos-amd64.zip` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `EngineX-Installer-5.3.0.5-macos-arm64.zip` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
| `EngineX-Installer-5.3.0.5-windows-amd64.zip` | `<!-- TBD: SHA-256 from SHA256SUMS.txt -->` |
