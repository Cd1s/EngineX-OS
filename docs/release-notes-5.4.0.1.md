## EngineX OS 5.4.0.1

Custom system built on the official Engine OS 5.4.0 base for all 16 Denon DJ, Numark, and Rane standalone units. Build commit: `944b6fa53c7089548b316a0044d2b65851f9c2ef`. Release tag: `v5.4.0.1`. Rollback point: tag `v5.3.0.5-r2` (`8eb94805`).

> **All 3 release gates passed (`200 PASS / 0 FAIL` each across SC5000 `JP07`, SC6000 `JP13`, and PRIME 4 `JC11`).** All 20 release artifacts, `RELEASE-TAG.txt`, and `SHA256SUMS.txt` are signed with the EngineX Ed25519 release key (`SHA256SUMS.txt.sig`). The full change and verification record is in `docs/ISSUE-FIXES-5.4.0.1.md`.

- **Online User Guide (English / 简体中文 / 繁體中文)**: [https://enginexdj.com](https://enginexdj.com)

---

### New

- **Official Engine OS 5.4.0 base (all 16 models)**: Migrated all Gen-1 (`5.4.0`), Gen-2 32-bit armhf (`5.4.0-sclive4`), and Gen-2 64-bit aarch64 (`5.4.0-az04`) hook tables, QML packs, database schema (`3.0.2` and `3.0.3` across `m.db` / `hm.db`), and installers to official Engine OS `5.4.0`. Adopts Engine 5.4.0's native 32-tap Kaiser Sinc `FFmpegResampler` and reduces armhf `libengine-ui-hook.so` BSS by 15.33 MiB (`mlockall` RAM savings).
- **Multi-Service Offline Library Browser**: Browse and play cached tracks from Spotify, Deezer, NetEase, Apple Music, SoundCloud, Beatport, and stock `TIDAL (Engine)` completely offline directly inside the deck's Offline Library browser (`CollectionCategoryOfflineLibrary`), without touching Engine's SQLite library.
- **Streaming Stems deck-free import & immediate playback**: Tapping Stems on a streamed track imports it silently in the background without needing a free deck or interrupting playback, and never reloads a playing deck prematurely while rendering. Includes pure open-source Plan A Stems (`aac2`) and Wi-Fi speed improvements.
- **Read-only `APFS` on 1st-gen decks**: `SC5000`, `SC5000M`, `PRIME GO`, `SC6000`, `SC6000M`, `PRIME 4`, `PRIME 2`, and `Mixstream Pro` now mount unencrypted Mac `APFS` drives read-only via static `apfs-fuse` (music plays and rekordbox exports convert as usual; Engine library/analysis stays on internal storage).
- **Issue #381 performance & controller enhancements**:
  - **Hot Cue Loops in `CUES` pad mode**: A Hot Cue sharing a position with a Saved Loop now triggers the loop directly in `CUES` mode, flashes tempo-synced while active, shows a loop badge on the pad label, and deletes cleanly via `Shift + Pad`.
  - **Hide Roll pad triplets**: Optional toggle in `Profile → Playback` hides `1/16T`–`1T` triplet rolls from the Roll pad bank.
  - **Beat Jump popover & Deck Bar Quick Action**: Tapping the on-screen Beat Jump length opens a 5-second `×1/2 / ×2` popover; Mixstream units also gain a configurable Deck Bar quick action (`SLIP`, `×1/2 ×2`, or `Off`) in `Profile → Playback`.
  - **Mixstream 26-FX interactive selector**: All 26 Beat FX are unlocked on Mixstream Pro / Pro+ / Pro Go, with a touch carousel popup and 4 FX slot buttons directly from the `DJFx` bar.
  - **Custom Pad Mode Buttons 1–4**: Reassign hardware Pad Mode slots 1–4 in `Settings → Device` (`Default`, `CUES`, `LOOPS`, `AUTO`, `ROLL`, `SLICER`, `FIXED`, `SAMPLER`, `STEMS`, or 4-pad `BEAT_JUMP`).
  - **Pad bar & cue visual polish**: Tighter Mixstream pad bar margins, fallback `Cue N` / `Loop N` labels when a cue has no custom name, and numbered Hot Cue badges on the waveform overview.

---

### Fixed

- **Rekordbox on-demand beat grid / cue offset refill & M4A edit-list fix (#318)**: First insert of a rekordbox USB stick previously filled under `5.3.0.5` r1/r2 (`ondemand` or full mode) resets untouched stale tracks so they refill with corrected offsets on next load while preserving on-deck analyses and user edits (cues, loops, beatgrids). Fixes leading-empty `elst` M4A encoder-delay offsets (~23 ms).
- **ShowStemsList boot persistence & re-exported rekordbox cue sync (#381)**: Turning off the Stems sidebar now survives reboot, and re-exported rekordbox USBs sync updated Cue Points even in `ondemand` mode while preserving deck-side edits.
- **PRIME 4 G2 / SYSTEM ONE (`AZ04`) Web Console storage & 5% upload freeze (#311)**: `:8080` Web Console `Music` (Wi-Fi Drop) now detects the 20 GB internal `/data` storage on AZ04 units instead of showing `"No drive"`, and resolves uploads stalling at `5%`.
- **djay Pro 6 OneLibrary cue write-back protection (#112)**: Automatically detects Algoriddim djay Pro OneLibrary USB sticks (`djay_content` / `djay_migrations`) and safely skips Rekordbox cue write-back so `PIONEER/` is never modified (showing a clear notice in the `:8080` console). Native Rekordbox OneLibrary cue write-back also populates all 10 MPEG/block seek columns with `0` instead of `NULL`.
- **USB mount lock & bounded reaping (#372, #373)**: Removes redundant volume root rescan under `post_lock` and replaces unbounded post-`SIGKILL` `waitpid` calls in `edisksd-hook` with bounded lock-free reaping.
- **Pro DJ Link, cache & stability fixes (#374, #375, #376, #377, #378)**: Refreshes late-registered deck handles in `scGcCheck`, avoids pruning fresh temp tracks when Engine `/proc` start time is unreadable, fixes skipped gateway ID alignment, paginates >40k rekordbox collections without evicting page 1, and enforces a 32 MiB tmpfs analysis cache cap with loaded-track protection.
- **Deck UI & audio fixes**: Fixes SC5000 first-load turntable cover art, offline track titles/waveforms, PHONO `card2` DAC binding, TIDAL source icon bleed in BrowseView, and Rekordbox cover retry.

---

### Changed & Known Limits

- **Unified `*-Update.img` across all 16 models (#215)**: Legacy `*-Data-Bundle.tar.gz` archives are retired starting in `5.4.0.1` (20 release artifacts total: 16 `*-Update.img` + 4 `EngineX-Installer`). If a 2nd-gen unit is still on EngineX `5.3.0.2` / `5.3.0.3`, update to `5.3.0.5` first (or flash via `EngineX-Installer-5.4.0.1-*`).
- **Hi-Fi Output (#172) removed**: Replaced by Engine 5.4.0's built-in 32-tap Kaiser Sinc `FFmpegResampler` (legacy `hifi_output=1` settings are safely ignored on upgrade).
- **2nd-gen first-time installs require official Engine OS 5.4.0+**: Check `Settings → About / Update` and update via official Engine DJ first before running `EngineX-Installer-5.4.0.1-*`.

---

### How to update

- **Already running EngineX OS 5.3.0.5 (all 16 models)**: Connect to Wi-Fi or Ethernet and tap `Settings → About / Update → Update` (music, library, and settings are kept).
- **First-time install on a 1st-gen unit** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`, `PRIME 4`, `PRIME 2`, `PRIME GO`, `Mixstream Pro`): Copy your model's `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive and select it in `Settings → About / Update → Firmware Update Mode → Options`.
- **First-time install on a stock 2nd-gen unit** (`SC LIVE 4`, `SC LIVE 2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+`, `Mixstream Pro Go`, `PRIME 4 G2`, `SYSTEM ONE`): Update to official Engine OS `5.4.0` or newer first, back up your deck while running (USB `/data` flash erases internal music, library, and settings), and run `EngineX-Installer-5.4.0.1-*`.
- **Going back to stock**: Boot `5.4.0.1` once, shut down normally, then run `Restore-Official-Firmware.*` (`enginex-installer --restore-stock`).

---

### SHA-256 Checksums (20 Release Artifacts + `RELEASE-TAG.txt`)

`SHA256SUMS.txt`, `SHA256SUMS.txt.sig`, and `RELEASE-TAG.txt` are uploaded alongside the 20 artifacts below, for 23 files in total.

| File | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `7fe01c4853cb67f9ee0ce7034a4fe35c9b2510414a1d27ee93700c04efdf7e66` |
| `MIXSTREAMPROGO-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `274f01d62ea09a5912b45a16e5007a87fa2601d629efe5cc6cae01cccee080a2` |
| `MIXSTREAMPROPLUS-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `78fe474c04e35bcf69a5f42bd6ae69881ced7a673d16040844e3424f5462d126` |
| `PRIME2-5.4.0.1-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `7fe01c4853cb67f9ee0ce7034a4fe35c9b2510414a1d27ee93700c04efdf7e66` |
| `PRIME4-5.4.0.1-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `7fe01c4853cb67f9ee0ce7034a4fe35c9b2510414a1d27ee93700c04efdf7e66` |
| `PRIME4G2-5.4.0.1-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `dfeac22914f497ba713ef6b3e846d611f2ab9c35655b4cb39061ccb4b2210d7f` |
| `PRIME4PLUS-5.4.0.1-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `1c588585540fe71ff8cbe0d97b0bdf6dc2fc15ac73067fc8cc26119d43a90f61` |
| `PRIMEGO-5.4.0.1-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `ccdbfbb4ff024f6920a7c6c132ea358629765a372e53690a54c34a88f21be641` |
| `PRIMEGOPLUS-5.4.0.1-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `840e469cb85bb50422652b8aba54a1f4e4685baebf1708eae780a10b291ef38a` |
| `SC5000-5.4.0.1-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `ccdbfbb4ff024f6920a7c6c132ea358629765a372e53690a54c34a88f21be641` |
| `SC5000M-5.4.0.1-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `ccdbfbb4ff024f6920a7c6c132ea358629765a372e53690a54c34a88f21be641` |
| `SC6000-5.4.0.1-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `9d10ce0652155a88d66971126fafaaea6545a578cb56cb1321a293751cc35b1e` |
| `SC6000M-5.4.0.1-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `9d10ce0652155a88d66971126fafaaea6545a578cb56cb1321a293751cc35b1e` |
| `SCLIVE2-5.4.0.1-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `a70fbe8409323accd73a796a073de694696ad013b7628de7e95512e6f3749716` |
| `SCLIVE4-5.4.0.1-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `32379cd3389b5d8159af25f7c1d3164ea71e96e2b433f6c87fce19dcd4e4021e` |
| `SYSTEMONE-5.4.0.1-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `62a07af2ce94b378793ac94a5c12737410e0b5211d722cf790d859ccf3f75cd5` |
| `EngineX-Installer-5.4.0.1-linux-amd64.tar.gz` | `72ec0456fa46ad488b04276ef667b04d45a560b9e0bc24f74c14f1d9e6154953` |
| `EngineX-Installer-5.4.0.1-macos-amd64.zip` | `8938adb7c78373a2f74fe9073c7d810ead1d58e61e63d5b05bb23a30eb345a26` |
| `EngineX-Installer-5.4.0.1-macos-arm64.zip` | `8eeb9b862902c15abe924c80acaed9bfaa512288ac1f8bad5188093156f886aa` |
| `EngineX-Installer-5.4.0.1-windows-amd64.zip` | `28e7cfbd3d766e0386348f1993bb8c7708f35bf9a08f92215962dcc2a70cd2ec` |
| `RELEASE-TAG.txt` | `9612a03e04b6ab1b385b6591903f35cf3bd766a0719c01bbe759eae4f7320f2f` |
