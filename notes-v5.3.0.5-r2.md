## EngineX OS 5.3.0.5 r2

Custom system built on the official Engine OS 5.3.0+ base for all 16 Denon DJ, Numark, and Rane standalone units. Build commit: `<!-- TBD: final r2 build commit -->`. Release tag: `v5.3.0.5-r2`. Rollback point: tag `v5.3.0.5-r1`.

> **Placeholder — Release Verification Pending:** `<!-- TBD: record final release-gate results, real-deck verification status, and full change record reference after the release build completes. -->`

- **Version & filename convention**: `EngineX OS 5.3.0.5 r2` keeps version `5.3.0.5` in `Settings → About / Update` and in all 28 download filenames, while publishing under release tag `v5.3.0.5-r2`. Because decks compare the release tag segment-by-segment, units already running `v5.3.0.5-r1`, `v5.3.0.5-beta1`, `5.3.0.4`, or earlier will receive this update automatically.
- **28-artifact compatibility preserved**: this release continues to ship all 28 artifacts—16 `*-Update.img` images (8 Gen-1 + 8 Gen-2), 8 legacy `*-Data-Bundle.tar.gz` archives for 2nd-gen decks still on `5.3.0.2` / `5.3.0.3`, and 4 `EngineX-Installer-5.3.0.5-*` archives. Retirement of `*-Data-Bundle.tar.gz` is planned for `5.3.0.6+` (#215).
- **Online User Guide (English / Simplified Chinese / Traditional Chinese)**: [https://enginexdj.com](https://enginexdj.com)

---

### What Changed Since 5.3.0.5 r1

#### WebDAV / NAS & Deck Share over Link

- **Dedicated `WebDAV` & `NAS` sources with multiple named servers (#335)**: `Settings → Services → Cloud` now has separate switches and server managers (`WebDAV` / `WebDAV Servers` and `NAS` / `NAS Servers`). You can add, edit, or remove multiple named WebDAV (`http://` / `https://`) and SMB NAS (`smb://`) servers via phone QR scan or on-deck `Enter manually`, and each configured server appears as its own Source entry under `Sources`.
- **WebDAV cloud-drive compatibility & credential safety (#335)**: bare hosts for Cloudreve / AList / OpenList automatically resolve `/dav/`, non-DAV responses report clear errors, track durations are probed accurately from audio headers, and cross-origin signed redirects (such as Cloudreve redirecting to OneDrive) download cleanly without forwarding your WebDAV credentials or `Referer` to the storage host. Server root/address changes discard stale per-server state cleanly *(if you used an earlier NAS setup, pre-r2 cached NAS state is cleared once on upgrade so you browse each NAS once)*.
- **Copy logins & servers between linked decks**: `Settings → Device → Copy logins from another deck` transfers streaming logins and WebDAV/NAS server setups over Engine Link using the 8-character Device code (`XXXX-XXXX`, `SRP-6a` key exchange with brute-force lockout protection and crash-safe rollback). `Undo copied logins` removes copied accounts and server entries by account/server identity while preserving any logins you changed afterward.

#### Streaming, Overviews & Linked / Shadow Decks

- **Real overview waveforms for streamed tracks**: streamed tracks (WebDAV, NAS, Deezer, Spotify, etc.) now generate and validate full per-bin RGB overview waveforms instead of remaining black during analysis or showing flat placeholders.
- **Shadow copies of streamed tracks**: linked decks can now load and display a shadow copy of a streamed track playing on another deck, using the source deck's analysis and overview waveform without re-analyzing locally.
- **Smoother lead bar & tighter beat-grid alignment on copies**: the shadow `PhaseMeter` needle animates smoothly between deck updates rather than jumping in coarse steps, and synced shadow lanes stay aligned with the source deck's beat grid using render-position filtering and UDP round-trip compensation.
- **Live beat-grid updates on shadow copies (#346)**: editing a track's beat grid on the source deck updates the already-loaded shadow copy live in place without reloading or triggering `OfflineAnalyzer`.
- **Stock Apple Music, Amazon Music & Dropbox preserved (#323, #257)**: Engine's built-in `Apple Music`, `Amazon Music`, and `Dropbox` rows and sign-in boxes stay untouched as stock Engine services, while EngineX's helper-backed service is labeled `Apple Music (EngineX)` in `Sources` and `Settings → Services`.
- **Accurate browse-list service icons (#305), Sort button & TIDAL Stems (#332)**: streamed rows and offline-playlist badges in the browser now display the icon of the service each track actually comes from instead of showing TIDAL everywhere; the streaming playlist Sort button now appears on all models (including SC LIVE 4 and Gen-1 players); tracks from a signed-in real TIDAL account no longer show unsupported Stems swipe actions or leave `"Download failed"` stuck after loading; upstream errors on TIDAL `favoriteTracks` / `favoriteAlbums` show an error state rather than a silent empty list; and ghost Link peers that power off or drop Wi-Fi clear automatically after timeout.
- **Console Linking & Share Decks (#329)**: 4-channel consoles (`PRIME 4`, `PRIME 4+`, `SC LIVE 4`, `PRIME 4 G2`) add `Layout → ENGINEX VIEW PRESET → Linked View → Line In` (`Stock` / `Line In`) to show linked players on `Line` / `AUX` mixer channels (display-only, without taking over internal decks). Standalone players (`SC5000`, `SC5000M`, `SC6000`, `SC6000M`) add `Show Console` (in 4-deck mode) to show linked console decks in free lanes, and `Share Decks` (in `Stock` layout, off by default) to share the active layer to a `Line In` console while keeping stock layout and controls.

#### Rekordbox Import, Instant Reading & Cue Write-Back

- **Instant rekordbox reading at mount & over Engine Link (#253, #301, #328)**: the rewritten rekordbox bridge reads sticks immediately when inserted—including `HFS+` sticks when OneLibrary's key is not cached yet, showing `Device Library` lists right away and completing the full background pass while you play (pausing only during track loads, then remounting cleanly). Re-exports reuse known paths without cold `Contents/` directory walks; tracks loaded before background import completes—or loaded over Engine Link from another deck's rekordbox USB—receive rekordbox grids, cues, and waveforms immediately at load (`rb-ondemand`) with zero `OfflineAnalyzer` re-analysis; stick insert performs a one-time repair of rekordbox rows previously overwritten by stock Engine; deck cue/grid edits made mid-import are preserved; RGB mini-overviews render from `PWV6`/`PWV4`; the doubled comma in import banners (`6,,031` → `6,031`) is fixed; and killed conversion jobs no longer leave `"conversion in progress"` stuck until eject.
- **Dual-library rekordbox 7 sticks (#327)**: reads both `Device Library` (`export.pdb`) and `OneLibrary` (`exportLibrary.db`), with `Profile → Library → rekordbox Library View` (`Three Folders` default, `Merged`, `Device Library`, or `OneLibrary`; also in `:8080` Web Console; applies at next insert).
- **Automatic Hot Cue, Memory Cue & Loop write-back (#321)**: writes Hot Cues, Memory Cues, and Saved Loops modified on the deck back to the stick's ANLZ files (matching rekordbox's hot-cue-before-memory-cue layout and colors) and `exportLibrary.db` / `export.pdb` a few seconds after `m.db` goes idle (as well as on Eject and via `:8080` Web Console), with crash-safe FAT/exFAT staging and backups in `/.enginex-backup/`.
- **HFS+ & macOS filename reliability (#322, #336 S14)**: macOS-synced tracks with accented Latin, Vietnamese, or Korean characters normalize cleanly on mount so tracks do not appear red or fail to load, and read-only HFS+ library seeding tracks `Database2/m.db-journal` alongside `m.db` and `m.db-wal`. *(Note: the pre-mount HFS+ filesystem check still adds ~10–12 s before `rb-bridge` starts; see Placeholders below.)*

#### Library, Database & Reliability Fixes

- **Mount-time library & history repairs (#336)**: heals `PlaylistEntity` orphan rows, duplicate local UUID rows, and `sqlite_sequence` counters (`S3`); safely restores Desktop 5.0.0 stripped playlist flags without undoing intentional demotions (`S15`); prunes `hm.db` soft-deleted tombstones and orphan rows (`S16`); preserves RGB list overviews when twin cloned drives trigger a UUID reset (`S19`); reconciles post-5.0 artwork without slowing playback (`S11`); enables offline playback for Dropbox-synced SD/USB tracks that already have complete local audio (`S22`); prevents concurrent library writers/swappers from corrupting a volume's database; and logs one concise `engine-guardian: heal ...` summary line per mount.
- **Settings, browser, sign-in & boot reliability**: Settings switches, streaming source toggles, selectors, Remote access, and Bluetooth output source apply on a single tap (`#336 E4`); search-filter checkboxes persist across restarts (`#336 S23`); browser preview taps only trigger on the drawn preview waveform (`#337`); `:8080` Web Console sign-in shows clear, localized error messages instead of raw JSON (`#344`); first-boot language/layout restarts and reboots no longer fall back to stock UI (`#311` follow-up); Wi-Fi and Bluetooth keep their saved off/on state across reboots (`#326`); full `/data` storage automatically frees regenerable EngineX files so the deck still boots; `BreadcrumbView` proxy leaks and album art caches are bounded for long sessions (`#336 S7`); diagnostic log exports retain pre-NTP boot logs and non-secret errors while redacting credentials; and `minimal-club-mode` v1.2.2 re-pauses configured background services after every reboot.

#### Audio, FX, Sync, Stems & Hardware Controls

- **ALSA underrun counter (#235) & audio-core isolation (#236)**: counts ALSA playback xruns and `-EBADFD` recoveries lock-free on Engine's audio thread and displays them in `:8080` Web Console (`Deck → Library, network & system → Audio underruns (xruns)`), `/v1/enginex/audio-xruns`, and the first header line of exported logs. All Gen-1/Gen-2 background services, transient import/mount jobs, Stems helpers, and Tailscale run isolated on CPU3 with idle/batch scheduling (`enginex-background.slice`).
- **Audio & playback stability (#336)**: guards FFmpeg FLAC decoding against false sync headers that caused silent tracks or seeks (`S8`); keeps auto-loops locked to the beat grid across wrap boundaries (`S9`); expands the USB set recorder buffer to 24 s to survive USB write stalls (`S12`); scrubs `NaN`/`Inf` on the master bus and recovers ALSA `-EBADFD` without rebooting (`S13`); prevents zoomed scrolling waveforms from getting stuck blank (`S5`); removes false `"Streaming quality mismatch"` popups on Instant Double (`S17`); and keeps physical Acapella/Instrumental Stems buttons and `StemsLevel` working when `Hide Title/Artist` is enabled (`S20`).
- **Color FX Style hardware knob fix**: routes `Profile → Playback → Color FX Style` through the hardware `SweepFxKnob` vtable path so each channel's physical `FILTER` knob applies Color FX on supported 32-bit all-in-one consoles.
- **Double-tap FX Frequency reset (#317)**: on consoles with FX units, double-tapping an effect's `Frequency` bar resets it to `All Bands` (single tap, drag, and long press stay stock).
- **Smart Sync pitch range & Stems workflow**: disengaging Smart Sync keeps any pitch range you manually selected while Sync was on; streaming Stems taps require an empty deck (never overwriting a cued/paused track) and queue rapid taps sequentially; on-deck Stems separation uses faster unity-gain half-overlap processing; and `Pad LED Brightness` now updates hardware pads within ~0.5 s (`#325`).
- **Cross-board Stems pads, Beat Jump Pad Bank & track tag editing (#314)**: `4-pad STEMS` respects stock availability across all 16 models (`SC LIVE 2` stays on Bank 1 and ignores `BANK` while in `STEMS`); `Layout → ENGINEX VIEW PRESET → Beat Jump Pad Bank` (Off by default) adds `Shift + LOOP` Beat Jump pad mode (pad 1 back, pad 2 forward) on `SC5000` / `SC5000M` / `SC6000` / `SC6000M` (and saved views no longer disable it); and long-pressing a track lets you edit `Label`, `Comment`, and `Genre` directly from Track Info (`#314`) and write edits back to Engine and rekordbox libraries.

---

### For 64-bit Owners (PRIME 4 G2, SYSTEM ONE)

The following **Batch 1** 64-bit (`AZ04`) improvements are verified in this tree:

- **`Stems EQ Mode` on PRIME 4 G2 & SYSTEM ONE**: `Profile → Playback → Stems EQ Mode` is now available on **PRIME 4 G2** as well as **SYSTEM ONE**.
- **`Crossfader Reverse` on PRIME 4 G2**: `Settings → Mixer → Crossfader Reverse` is now enabled on **PRIME 4 G2** (**SYSTEM ONE** retains its physical Crossfader Reverse switch).
- **Streaming Stems on 64-bit units**: gateway-backed streaming tracks can now use stock Stems separation on **PRIME 4 G2** and **SYSTEM ONE**.
- **All 21 DSP event & transition guards enabled**: verified 64-bit event layouts so all 21 audio DSP guards and transitions run on **PRIME 4 G2** and **SYSTEM ONE**.
- **`Linked View → Line In` on PRIME 4 G2**: `Layout → ENGINEX VIEW PRESET → Linked View` supports `Stock` / `Line In` on **PRIME 4 G2**.

> **Placeholder — Additional 64-bit (`AZ04`) Fixes Pending:** `<!-- TBD: az04-r2.md report was not yet available at draft time. Update this section before release with any verified 64-bit Batch 2/3 items (such as 64-bit Color FX hook parity, Reverb tail, rekordbox on-demand / streamed overview stored-row fallback, and #244 PRIME 4 G2 / SYSTEM ONE /data partition sizing) or mark them deferred to 5.3.0.6+. -->`

---

### In Progress & Known Limits (Placeholders)

> **Placeholder — In-Flight Features Not Yet Merged in This Draft:**
> - **Loop display on shadow copy decks**: `<!-- TBD: still in flight (shadow-loops); shadow decks do not yet mirror active loop regions/lengths from the source deck in this commit. Update if merged before final r2 tag, or move to Known Limits / 5.3.0.6+. -->`
> - **HFS+ instant pre-mount check bypass & pulled-stick folder cleanup**: `<!-- TBD: still in flight (hfs-instant). While rb-instant already lets HFS+ sticks read immediately once mounted, the pre-mount filesystem check still waits ~10–12 s before rb-bridge starts, and an improperly pulled stick can leave a stale /media folder name until reboot. Update if merged before final r2 tag, or keep as a known limit. -->`
> - **Additional 64-bit (`AZ04`) fixes**: `<!-- TBD: pending 64-bit r2 verification report (az04-r2.md missing at draft time). -->`

- **Other known limits & deferred items**:
  - Some `#336` forum follow-ups remain open or deferred past this cut (`S4` short-budget collapsed-library check, `S10` Wi-Fi-drop TIDAL token refresh race, `S18` resumed path-sweep deadline cursor edge case), as do `#329` motorized platter `Stop Time` sync in player Linked View, `#244` PRIME 4 G2 / SYSTEM ONE `/data` partition resizing, and `#250` `QQuickPixmapRea` artwork CPU-pinning measurements on SC LIVE 4.
  - Bluetooth audio output adds ~150–250 ms latency (suitable for monitoring, not beatmatching); on-deck Stems on 32-bit units remain basic separation compared to LAN `htdemucs`; do not unplug HFS+ drives during writes (use Eject); and Spotify playback matches tracks on another signed-in service due to upstream key restrictions.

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
