## EngineX OS 5.4.0.1

Custom system built on the official Engine OS 5.4.0 base for all 16 Denon DJ, Numark, and Rane standalone units. Build commit: `b679bda1acbc64033131e8d246d640c39a2cae5f`. Release tag: `v5.4.0.1`. Rollback point: tag `v5.3.0.5-r2` (`8eb94805`).

> **All 3 release gates passed (`200 PASS / 0 FAIL` each across SC5000 `JP07`, SC6000 `JP13`, and PRIME 4 `JC11`).** All 20 release artifacts, `RELEASE-TAG.txt`, and `SHA256SUMS.txt` are signed with the EngineX Ed25519 release key (`SHA256SUMS.txt.sig`). The full change and verification record is in `docs/ISSUE-FIXES-5.4.0.1.md`.

- **Online User Guide (English / 简体中文 / 繁體中文)**: [https://enginexdj.com](https://enginexdj.com)

---

### New

- **Official Engine OS 5.4.0 base + Gen-2 1-click official `5.4.0` base OTA (all 16 models)**: Migrated all Gen-1 (`5.4.0`), Gen-2 32-bit armhf (`5.4.0-sclive4`), and Gen-2 64-bit aarch64 (`5.4.0-az04`) hook tables, QML packs, database schema (`3.0.2` and `3.0.3` across `m.db` / `hm.db`), and installers to official Engine OS `5.4.0`. Existing 2nd-gen EngineX `5.3.0.x` units (`SC LIVE 4/2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+/Go`, `PRIME 4 G2`, `SYSTEM ONE`) can now upgrade straight to official `5.4.0` + EngineX `5.4.0.1` in a single on-screen OTA tap (automatically staging & SHA-256-verifying Denon's official `5.4.0` firmware from USB or public CDN before modifying `/data/enginex`, never downgrading newer/unknown builds, and keeping all music, library, and settings). Adopts Engine 5.4.0's native 32-tap Kaiser Sinc `FFmpegResampler` and reduces armhf `libengine-ui-hook.so` BSS by 15.33 MiB (`mlockall` RAM savings).
- **Control Center `Color FX` quick switcher & Option A defaults**: Added a `Color FX` tile (`<` / modal style & trigger-slot picker / `>`) directly in the Control Center pull-down drawer so DJs can switch all 7 Pioneer-style Color FX styles and 6 trigger buttons without entering Settings. `Color FX Button` now defaults to `All` (triggering across `Filter`, `Echo`, `Wash`, `Noise`, and `PRIME 4 G2`'s `Reverb`, while leaving `None` untouched as stock bypass).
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
- **Color FX slot activation, `ListEntry` text overlap & console polish**: Fixed Pioneer-style Color FX appearing inactive when the hardware Sweep FX button did not match the old `Echo`-only default (`Color FX Button` now defaults to `All` with distinct `Reverb` slot support for `PRIME 4 G2`), fixed `PrefsEntry` / `ListEntry` option-label overlap on both wide (`1280×800`) and narrow (`800×480`) screens (compact auto-fit rows on wide, centered `[-] Value [+]` SpinBoxes on narrow), fixed Windows installer UTF-8 console output (`CP 65001`), and fixed Web Console text-input width crowding.
- **Gen-2 `/data` automatic expansion on skipped activation (`#244` backstop)**: `boot-activate.sh` now writes and starts `enginex-data-grow.service` even when activation is skipped at the `5.4.0` BuildID gate, preventing 64 MiB `/data` exhaustion (insufficient-space alerts and empty `Folder` views caused by `fsm.db` failing to write) on `PRIME 4 G2` / `SYSTEM ONE` units coming from `5.3.0.5-r1` or reverting to stock.
- **Deck UI & audio fixes**: Fixes SC5000 first-load turntable cover art, offline track titles/waveforms, PHONO `card2` DAC binding, TIDAL source icon bleed in BrowseView, and Rekordbox cover retry.

---

### Changed & Known Limits

- **Unified `*-Update.img` across all 16 models (#215)**: Legacy `*-Data-Bundle.tar.gz` archives are retired starting in `5.4.0.1` (20 release artifacts total: 16 `*-Update.img` + 4 `EngineX-Installer`). If a 2nd-gen unit is still on EngineX `5.3.0.2` / `5.3.0.3`, update to `5.3.0.5` first (or flash via `EngineX-Installer-5.4.0.1-*`).
- **Hi-Fi Output (#172) removed**: Replaced by Engine 5.4.0's built-in 32-tap Kaiser Sinc `FFmpegResampler` (legacy `hifi_output=1` settings are safely ignored on upgrade).
- **2nd-gen first-time installs require official Engine OS 5.4.0+**: Check `Settings → About / Update` and update via official Engine DJ first before running `EngineX-Installer-5.4.0.1-*`.

---

### How to update

- **Already running EngineX OS 5.3.0.x (all 16 models, including all 8 Gen-2 units)**: Connect to Wi-Fi or Ethernet and tap `Settings → About / Update → Update` (music, library, and settings are kept). On 2nd-gen units still on a `5.3.0` stock base, `5.4.0.1` automatically downloads, SHA-256-verifies, and flashes official Engine OS `5.4.0` in one step before booting straight into EngineX `5.4.0.1` (no PC or data wipe needed; placing the official `<PREFIX>-5.4.0-Update.img` on a USB stick also works offline).
- **First-time install on a 1st-gen unit** (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`, `PRIME 4`, `PRIME 2`, `PRIME GO`, `Mixstream Pro`): Copy your model's `*-Update.img` unrenamed to the root of a FAT32 or exFAT USB drive and select it in `Settings → About / Update → Firmware Update Mode → Options`.
- **First-time install on a stock 2nd-gen unit** (`SC LIVE 4`, `SC LIVE 2`, `PRIME 4+`, `PRIME GO+`, `Mixstream Pro+`, `Mixstream Pro Go`, `PRIME 4 G2`, `SYSTEM ONE`): Update to official Engine OS `5.4.0` or newer first, back up your deck while running (USB `/data` flash erases internal music, library, and settings), and run `EngineX-Installer-5.4.0.1-*`.
- **Going back to stock**: Boot `5.4.0.1` once, shut down normally, then run `Restore-Official-Firmware.*` (`enginex-installer --restore-stock`).

---

### SHA-256 Checksums (20 Release Artifacts + `RELEASE-TAG.txt`)

`SHA256SUMS.txt`, `SHA256SUMS.txt.sig`, and `RELEASE-TAG.txt` are uploaded alongside the 20 artifacts below, for 23 files in total.

| File | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `a029ed72c33c5dc9d06ea70ae5b6a7dbafff1dfb15a6b56edbb404517bd8fd27` |
| `MIXSTREAMPROGO-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `c0bc69f154958221fe004751e0cb083113adfff9deb49424d17656f5cc472a69` |
| `MIXSTREAMPROPLUS-5.4.0.1-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `b83f76c503bf89fb5d6a42003f13ad05d57f91773f18e2bd906581e349d60cdc` |
| `PRIME2-5.4.0.1-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `a029ed72c33c5dc9d06ea70ae5b6a7dbafff1dfb15a6b56edbb404517bd8fd27` |
| `PRIME4-5.4.0.1-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `a029ed72c33c5dc9d06ea70ae5b6a7dbafff1dfb15a6b56edbb404517bd8fd27` |
| `PRIME4G2-5.4.0.1-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `fcd3bc03f06a4e057c334472b53f13e89857fed9148944401798ba5ac3cc9353` |
| `PRIME4PLUS-5.4.0.1-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `0b1bc9df1275f43a5a1cde56b55a6358c0a8df83cca329fe004cb2f1e0450578` |
| `PRIMEGO-5.4.0.1-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `cedcce8d8e3752d40c500a2869288a9f4c8e4b15ba47786300640fce2f4ff47b` |
| `PRIMEGOPLUS-5.4.0.1-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `7fba9ca80d439ea03f061f8b93871f327127eed36eb4cccf12623a6010effdc3` |
| `SC5000-5.4.0.1-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `cedcce8d8e3752d40c500a2869288a9f4c8e4b15ba47786300640fce2f4ff47b` |
| `SC5000M-5.4.0.1-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `cedcce8d8e3752d40c500a2869288a9f4c8e4b15ba47786300640fce2f4ff47b` |
| `SC6000-5.4.0.1-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `061c5e902a12eabdb03f60b85b226536e669a0c77ec6366ccf51882bf845e866` |
| `SC6000M-5.4.0.1-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `061c5e902a12eabdb03f60b85b226536e669a0c77ec6366ccf51882bf845e866` |
| `SCLIVE2-5.4.0.1-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `6267c852a9655f2da1d4561a1021f11a9d72d75a736f61912091cdbb54925d3d` |
| `SCLIVE4-5.4.0.1-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `d0588c2365c8bd50b93dd52e1f678ed1ebb3d442a182fad8bb9f27f9a4bb10a2` |
| `SYSTEMONE-5.4.0.1-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `2e948f9493a2af0f3a8a2b971d142f4f49b599928a5502f430b36029df2fed8a` |
| `EngineX-Installer-5.4.0.1-linux-amd64.tar.gz` | `7d24cdb5a17814468d87fa0ebbfb919e89bb65c81dc27b46644e37f4f2002797` |
| `EngineX-Installer-5.4.0.1-macos-amd64.zip` | `805c2d03c9f14163b86f44543ea0124500a33c44c4435189f165a6bd0369f0a4` |
| `EngineX-Installer-5.4.0.1-macos-arm64.zip` | `6eb9c8bd8f56765631a44479ae09c6bc1af43967c01b6664221c10e02191bfa4` |
| `EngineX-Installer-5.4.0.1-windows-amd64.zip` | `2d3799b6622d944961fcbc1e0953131cedeca8c47e32c56300372ebaab64a5e3` |
| `RELEASE-TAG.txt` | `9612a03e04b6ab1b385b6591903f35cf3bd766a0719c01bbe759eae4f7320f2f` |
