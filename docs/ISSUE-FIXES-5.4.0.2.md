# EngineX OS 5.4.0.2 Release and Issue Fix Record

- **Date**: `2026-12-07` (UTC+7)
- **Scope**: `v5.4.0.1` (`b679bda1acbc64033131e8d246d640c39a2cae5f`) → `v5.4.0.2` (build commit `069ee2afcc9583b198313249d74f73a9b3b9ca50`)
- **Rollback point**: tag `v5.4.0.1` (`b679bda1acbc64033131e8d246d640c39a2cae5f`)
- **Artifacts**: 20 release artifacts (`16 *-Update.img` [8 Gen-1 + 8 Gen-2] + `4 EngineX-Installer-5.4.0.2-*`), plus `RELEASE-TAG.txt`, `SHA256SUMS.txt`, and `SHA256SUMS.txt.sig` (23 files total)
- **Signature**: `SHA256SUMS.txt` signed with the EngineX Ed25519 release key on the build host (`sign-release.sh`) and verified against the embedded public key via `enginex-sign --verify --tag v5.4.0.2`; no private key material is stored in this repository or evidence
- **Publication status**: Uploaded as **GitHub Draft Release `v5.4.0.2`** targeting `069ee2afcc9583b198313249d74f73a9b3b9ca50` awaiting maintainer smoke test and `--latest` promotion. All 3 mandatory release gates (`SC5000`, `SC6000`, `PRIME4`) passed `200 PASS / 0 FAIL` each (`600/600`), 4/4 splash PNGs matched and visually verified upright displaying `5.4.0.2`, and all 3 Gen-2 `5.4.0` bootstraps (`SCLIVE4`, `PRIME4PLUS` `JC11S`, `PRIME4G2` `AZ04`) passed.

---

## 1. Change & Issue Fix Summary (`v5.4.0.1` → `v5.4.0.2`)

| Topic / Issue | Scope | Summary of Changes | Verification |
| --- | --- | --- | --- |
| **Engine 5.4.0 Layer-Switch Stutter Fix** | `tools/ui-mod/build_packs.py`<br>`tools/az01-packer/{test_ui_mod.py,layer-switch-probe.qml,layer-switch-sandbox.sh}` | Root-caused 5.4.0 layer-switch stutters on the live ARM Engine binary: stock `Deck.qml` toggled `layer.enabled: deck.contentOpacity < 1` on `activeDeck` changes, triggering offscreen FBO/scenegraph allocation and rebuilding up to 324–341 proxy subtree objects (`QQuickShaderEffectSource`, loaders, `Stems30x30`) per toggle. Setting `layer.enabled: false` while preserving `DeckContent` item opacity eliminates object churn to `0` (`b9f44c9`). | `LayerSwitchDeckSceneGraphTest`, `test_ui_mod.py` (473/473 on 5.4.0 QRC), live 5.4.0 ARM `layer-switch-sandbox.sh`, Row `583`. |
| **Official Engine Stems Default, Live Switching & Apple Silicon HTDemucs (`#427`, PR `#430`)** | `internal/stemsproc/`<br>`pkg/webui/`<br>`tools/ui-mod/`<br>`tools/stems/`<br>`README*.md`, `docs/site/content.js` | Defaults `Stems Processing` to `Official (Engine)` after install (stock processor on 64-bit AZ04, `Auto` fallback on 32-bit), enables live backend switching (`Official`, `Auto`, `LAN Computer`, `Server`, `On Deck`) across all 16 models including AZ04 without restarting Engine, and fixes Apple Silicon PyTorch/MLX HTDemucs shift windowing and strict `--engine` selection (`f991949`, `71ad8e2`). | `tools/stems` (45 OK, 1 skipped), `test_az04_hook`, `test_mixstream_hook`, `test_stems_feature`, `go test -race ./internal/stemsproc/... ./pkg/webui/...`, Rows `560`–`561`. |
| **Color FX `Per Sweep FX` (`#420`, PR `#429`)** | `tools/ui-mod/{engine_ui_hook.c,build_packs.py,test_color_fx_hook.c}`<br>`pkg/webui/`<br>`README*.md`, `docs/site/content.js` | Adds `Color FX Button = Per Sweep FX` (`color_fx_slot=per_sweep`) with per-button styles (`pioneer_fx_filter`..`pioneer_fx_reverb`) per channel and click-free mid-turn crossfading (`46b1c20..7789595`, author Christian Zucchelli). | `test_color_fx_hook` (`5j` max step `0.0194`), `test_dsp_smooth` (`-O2` + ASan/UBSan + TSan), `test_rt_callback`, `test_ui_mod.py`, Row `568`. |
| **Short-Fader Fine Tempo Mode (`#426`, PR `#428`)** | `tools/ui-mod/{build_packs.py,i18n.tsv}`<br>`pkg/webui/{ui_settings,settings_copy,index.html}`<br>`tools/az01-packer/test_ui_mod.py` | Adds Fine Tempo Mode & Fine Tempo Range on short-fader Mixstream decks with 4-locale UI strings (`en`, `zh-Hans`, `zh-Hant`, `es`), WebUI `!isMixstream` hiding, and Mixstream-only Settings Copy (`96c1809`, author Lewis Dixon). | `go test -race ./pkg/webui` (`TestFineTempoModeAndRange`, `TestSettingsCopyFineTempoIsMixstreamOnly`, `TestConsoleIsFullyTranslated`), `MixstreamPadsLayoutTest`, `DeckHeaderLayoutTest`, Row `584`. |
| **Mixstream Beat Jump Popover & NH10 Cue Countdown (`#422`, `#425`)** | `tools/ui-mod/build_packs.py`<br>`tools/az01-packer/test_ui_mod.py` | Aligns Beat Jump popover to `Overlay.overlay` importing both `QtQuick.Controls 2.12` and `QtQuick.Controls.Basic` (`3454cba`), and sets `Layout.fillWidth: Config.audio.fx.hasNHFx` on `EngineX_CueCountdown` so pitch % fits cleanly at 100% zoom on NH10 (`22f8597`). | `Issue422MixstreamBeatJumpTest`, `Issue425Nh10PitchClippingTest`, Row `581`. |
| **SC LIVE 4 StageLinQ WLAN/Timeout, Remote Load Hints & 5.4.0 Offline Streaming Drive Fix (PRs `#367`, `#368`, `#388`, `#389`)** | `tools/ui-mod/{engine_ui_hook.c,build_packs.py,hook_features.h,i18n.tsv}`<br>`pkg/webui/`<br>`docs/` | Excludes Engine 5.4.0 Offline Streaming from dual-drive detection (`34a8644`), adds `stagelinq-wlan` (`0480411`) and configurable `stagelinq-timeout` (`4da8b1e`) on SC LIVE 4 (`5.4.0-sclive4`), and displays Remote Load transition hints on deck waveforms (`267b18e`, author Simon Klempert). | `test_stagelinq_wlan`, `test_stagelinq_timeout_ui.py`, `test_remote_hint_ui.py`, `go test -race ./pkg/webui`, `SCLIVE4`/`PRIME4PLUS` `5.4.0` bootstraps (`33` edits), Rows `577`–`579`. |
| **All-in-One Mic in Live Stream (`#390`) & Low-Rate Bluetooth SBC Filter (`#403`, PR `#411`)** | `tools/ui-mod/{engine_ui_hook.c,test_mic_live.c,test_bt_out.c}` | Captures mic audio in `/live.wav` via lock-free internal Master bus capture on all-in-ones (excluding packed `JP21` `AUX|MIC2`, with silence/error/stale fallback; `7038802`), and adds an RT-safe anti-aliasing low-pass filter for 16/32 kHz Bluetooth SBC output (`dd58720`). | `test_mic_live` (`-O2` + ASan/UBSan), `test_bt_out`, `test_rt_budget` (`misses=0`), `test_rt_callback` + `selftest`, Rows `573`, `575`. |
| **SC6000 Touchscreen Probe Retry (PR `#385`)** | `rootfs-overlay/etc/systemd/system/`<br>`rootfs-overlay/usr/libexec/enginex-sc6000-touch`<br>`tools/az01-packer/test_sc6000_touch.py` | Adds bounded (`TimeoutStartSec=8`, once per boot, `Wants=`/`After=`) I2C touchscreen retry on `inmusic,jp13` before `engine.service` starts, no-oping immediately on other boards, healthy logs, active IRQs, or running Engine (`57831ec`, author Syntrociety). | `test_sc6000_touch.py` (7/7), `test_rootfs_overlay.sh`, `release-gate.sh` `systemd-analyze verify` clean across all 3 groups, Row `582`. |
| **Gen-2 Base-Upgrade Recovery (`#396`, `#398`)** | `tools/az01-packer/{build-data-bundle.py,test_data_bundle.py}` | Fails closed before `/data/enginex` swap on check errors, rolls back cleanly while keeping staged images on flash failure, and recovers on boot if interrupted across the flash boundary (`3420d79`). | `test_data_bundle.py` (4 targeted `#396`/`#398` recovery tests + full suite), Row `580`. |
| **Nested SMB NAS Browsing (PR `#386`)** | `pkg/providers/`, `pkg/webui/` | Walks nested SMB folders up to depth 4 (500 folders, 4 s budget, 30 s cache reuse) while filtering symlinks and NAS housekeeping directories (`0285c77`, `d282847`, `8636bcf`, author/co-author KirovAir). | `go test -race ./pkg/providers/... ./pkg/webui/...`, Row `574`. |
| **RMZ2 Portrait Fit & `enginex-relay` i18n (`#384`)** | `tools/ui-mod/build_packs.py`<br>`cmd/enginex-relay/` | Fixes Rane SYSTEM ONE (`RMZ2` 800×1280 portrait) Control Center `scFit` span & `LOGIN_DIALOG` narrow scaling (`c91c74c`), and adds English-default i18n (`en`, `zh-CN`, `zh-TW`) to `enginex-relay` QR auth & console pages with strict BCP-47 / `q=` validation (`0f110bc`). | `PortraitMenuFitTest`, `go test -race ./cmd/enginex-relay/...`, Rows `569`–`570`. |
| **OneLibrary Beatgrids/FastCues (`#419`), Upgrade Cache/Mod Purge (`#421`), Wi-Fi Drop/Mods/FX Hardening (`#399`–`#402`, PRs `#407`–`#410`)** | `pkg/enginedb/`, `pkg/bridge/`, `pkg/mods/`, `pkg/webui/`, `rootfs-overlay/`, `tools/` | Repairs single-anchor beatgrids & OneLibrary FastCues decoding (`4c5bc22`), purges stale QML cache/markers/old mod overlays on upgrades (`2e8d713`), publishes Wi-Fi Drop files without collisions and enforces actual destination-volume space reserve (`96f0dba`, `2e6e9b3`, `4caaabd`), publishes Mod QML backups atomically (`db880c9`), and keeps newest PRIME 4 FX intent across delayed ACKs (`1265c89`). | `go test -race`, `test_rootfs_overlay.sh`, `test_az01_packer.py`, `test_data_bundle.py`, Rows `562`–`563`, `571`–`572`. |
| **TIDAL Pairing (`#371`), Rekordbox `exportExt.pdb`, Pro DJ Link Overviews, MIDI Mapper v1.2.0 (`#254`), APFS Prototype (PR `#379`), Boot Splash Digit `'2'`** | `pkg/webui/`, `pkg/rekordbox/`, `pkg/prolink/`, `docs/mods/`, `prototypes/`, `tools/splash/` | Hardens TIDAL direct pairing (`ca0e800`), parses `exportExt.pdb` MyTag & track/palette colors (`726375b`), exports `PWAV`/`PWV4`/`PWV6` overview waveforms in ANLZ (`6bf5520`), ships USB MIDI Controller Mapper v1.2.0 (`c8fd440`), merges AZ04 read-only APFS `shadow-ext4` prototype (PR `#379`), and adds drawn sans-serif digit `'2'` to `splash_tool.py` (`1c41276`). | `tools/splash` (8/8), `docs/mods/test_mods.py` (3/3), `go test -race`, native ARM APFS test kit PASS, Rows `564`–`567`, `576`. |

---

## 2. Verification & Release Gate Results

### 2.1 Automated Suites (`069ee2af`)
- **Go (`-race` on ARM64)**: `gofmt -l internal pkg cmd` clean, `go vet ./...` exit 0. Full-repository `go test -race -timeout 25m ./...` passed across every package (`cmd/*`, `docs/mods/src/*`, `internal/*`, `pkg/*`, zero data races) with one pre-existing `5.4.0.1` assertion failure in `pkg/webui::TestDeckShareBundleCopyBrowsePlayAllServicesAndUndo` (NetEase MP3 stream returns `53485` bytes vs raw fixture `53376` bytes because `5.4.0.1`'s `deemixclient.TagInPlace` embeds a 109-byte ID3v2 tag in-place; tracked for follow-up without weakening tests).
- **C Hooks, RT Audio & Overlay (`armhf` + `aarch64`)**:
  - `check_hook_features.py` PASS, `tests/test_rootfs_overlay.sh` **48/48 PASS** (including `ok 37` byte-for-byte hook parity on the build host).
  - `test_dsp_smooth` (`-O2`, ASan/UBSan, TSan) ALL PASS, `test_color_fx_hook` PASS, `test_mic_live` (`-O2` + ASan/UBSan) PASS, `test_bt_out` PASS, `test_stagelinq_wlan` PASS, `test_rt_budget` (`misses=0`) PASS, `test_rt_callback` + `selftest` PASS.
  - Real 5.4.0 Engine binary tests: `test_az04_hook` (`engine-5.4.0-az04`) PASS, `test_mixstream_hook` (`engine-5.4.0-gen1` + `engine-5.4.0-sclive4`) PASS, `test_stems_import_only` (all 3 ELFs, armhf + arm64) PASS, `test_stems_feature` (`engine-5.4.0-gen1` + `engine-5.4.0-sclive4` with `sqlite3.o`) PASS.
  - `test_edisksd_hook` + `unshare -m --mounts` PASS on the ARM64 build host.
- **Python / QML / Packer Suites**:
  - `tools/az01-packer/test_ui_mod.py` (5.4.0 QRC): **473 OK (2 skipped)**
  - `tools/stems`: **45 OK (1 skipped)**
  - `tools/splash`: **8/8 OK**
  - `docs/mods/test_mods.py`: **3/3 OK**
  - `test_docs_audit.py` (7/7), `test_sc6000_touch.py` (7/7), `test_stagelinq_timeout_ui.py` + `test_remote_hint_ui.py` (26/26), `test_data_bundle.py`, `test_az01_packer.py`, `test_release_manifest.py` — ALL PASS; `node --check docs/site/content.js` clean.
- **Gen-2 `5.4.0` End-to-End Bootstraps (`test_sclive4_bootstrap.sh`, updated `EDITS=33` for `+2` `stagelinq-wlan` sites on `5.4.0-sclive4`)**:
  - **`SCLIVE4-5.4.0` (armhf)**: **PASS** (Method A, Gen-2 SSH password/restore, Stage 1 ALSA activation, Stage 2 `33` edits + UI pack, Method B, legacy upgrade, preloaded `*-Update.img`).
  - **`PRIME4PLUS-5.4.0` (`JC11S`)**: **PASS** (`JC11S stock mkfs and fscrypt first boot: PASS`, Stage 2 `33` edits, Method A/B, legacy upgrade, preloaded `*-Update.img`).
  - **`PRIME4G2-5.4.0` (`AZ04=1`, aarch64)**: **PASS** (Stage 2 `28` edits, Method A/B, legacy upgrade, preloaded `SYSTEMONE` `*-Update.img`).

### 2.2 Mandatory Release Gates (`5.4.0.1 -> 5.4.0.2`)

| Image Group | Baseline (`5.4.0.1`) | Candidate (`5.4.0.2`) | Result | Key Checks |
| --- | --- | --- | --- | --- |
| **SC5000 (`JP07`)** | `SC5000-5.4.0.1-...-JP07-Update.img` | `SC5000-5.4.0.2-...-JP07-Update.img` | **200 PASS, 0 FAIL** (`rc=0`) | Static audit (69 files, 0 FAIL, `systemd-analyze verify` 20 units clean incl. `enginex-sc6000-touch`), signed `5.4.0.1 -> v5.4.0.2` upgrade, live Engine `5.4.0` render, 8 Gen-2 `enginex-aacenc` checks, Stems render, Rekordbox convert, SIGKILL power-cut recovery, signed `v5.4.0.3` offer & all 5 signature refusals |
| **SC6000 (`JP13`)** | `SC6000-5.4.0.1-...-JP13-Update.img` | `SC6000-5.4.0.2-...-JP13-Update.img` | **200 PASS, 0 FAIL** (`rc=0`) | Full static audit, upgrade, live Engine `5.4.0` render, 8 Gen-2 checks, power-cut recovery, and signature enforcement |
| **PRIME 4 (`JC11`)** | `PRIME4-5.4.0.1-...-JC11-Update.img` | `PRIME4-5.4.0.2-...-JC11-Update.img` | **200 PASS, 0 FAIL** (`rc=0`) | All-in-one boot (`31` patches, `21` DSP guards, Color FX channel knobs, `#206` recording with streaming), 8 Gen-2 checks, power-cut recovery, and signature enforcement |

### 2.3 Gen-1 Spot-Checks, Splash Verification & Same-Group Hash Parity
- Unpack verification (`az01_packer.py unpack`): `SC5000`, `SC6000`, `PRIME4` all `"verified": true`, `/etc/enginex/version.txt == 5.4.0.2`, `/etc/enginex/release-tag == v5.4.0.2`.
- All 4 splash PNGs (`SC5000`, `SC6000`, `PRIME4` decoded splash payloads + Gen-2 `SplashScreen.png` extracted from `SCLIVE4-5.4.0.2`) match `docs/assets/boot-splash-enginex.png` byte-for-byte (`12,880 B`) and passed visual inspection (upright landscape orientation, crisp baseline-aligned `5.4.0.2` with digit `'2'`).
- Same-group byte identity confirmed: `SC5000 == SC5000M == PRIMEGO`, `SC6000 == SC6000M`, `PRIME4 == PRIME2 == MIXSTREAMPRO`.

---

## 3. Release Artifacts SHA-256 (`v5.4.0.2`, 20 Artifacts + `RELEASE-TAG.txt`)

`check-release-manifest.sh`: **21 entries for `v5.4.0.2`, complete** (`SHA256SUMS.txt.sig` verified).

| Artifact | SHA-256 |
| --- | --- |
| `SC5000-5.4.0.2-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `f4b97f0da2b8bfe3edc3f84d4952621dee2bacddc6b460efdbb26ccb5f4ef89b` |
| `SC5000M-5.4.0.2-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `f4b97f0da2b8bfe3edc3f84d4952621dee2bacddc6b460efdbb26ccb5f4ef89b` |
| `PRIMEGO-5.4.0.2-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `f4b97f0da2b8bfe3edc3f84d4952621dee2bacddc6b460efdbb26ccb5f4ef89b` |
| `SC6000-5.4.0.2-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `1968fde8c090705d54d3d97eee90fa0ab8c19d77828fa1c04369e014c0970542` |
| `SC6000M-5.4.0.2-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `1968fde8c090705d54d3d97eee90fa0ab8c19d77828fa1c04369e014c0970542` |
| `PRIME4-5.4.0.2-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `617527a2a5deaf593e54e807be9653a438629e97985dde3640d13435dca6925f` |
| `PRIME2-5.4.0.2-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `617527a2a5deaf593e54e807be9653a438629e97985dde3640d13435dca6925f` |
| `MIXSTREAMPRO-5.4.0.2-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `617527a2a5deaf593e54e807be9653a438629e97985dde3640d13435dca6925f` |
| `SCLIVE4-5.4.0.2-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `34abaa3d822c758768e79851e47c9713a62606a1fc2558e2552334b43c989556` |
| `SCLIVE2-5.4.0.2-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `4bfeef4e94fa9d1ed7662884f5e3b65794782aa5a905b979d1c60a4d61cb1e40` |
| `PRIME4PLUS-5.4.0.2-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `184028a65f31ae8ad9caed003ed080f7a81a29f867834f482086cd678fa5919a` |
| `PRIMEGOPLUS-5.4.0.2-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `70fd30852240bf52068c2df4fcc155dc8ff36f85fd06e69141412dcb5ca970c6` |
| `MIXSTREAMPROPLUS-5.4.0.2-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `0d554717916bf14e09d9aa58f817a7f6d545d2b4f1de88cf971479cb83a73f82` |
| `MIXSTREAMPROGO-5.4.0.2-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `2d729b77e9600018afea7fe9f4f4b3a80e7a4a5adb69f6c93fb723299676d4b6` |
| `PRIME4G2-5.4.0.2-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `72e5d193885ad47864071da81a9895db3eaebede174a211623f1384f0f7c25d6` |
| `SYSTEMONE-5.4.0.2-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `24152f25d6c81069f163bdf06580dff109c63c832354a3b97cd604d087daa047` |
| `EngineX-Installer-5.4.0.2-linux-amd64.tar.gz` | `9ae5ff293192658e9f7f84d8df221b692b854630947fca9508fa4b2db9d8cdc7` |
| `EngineX-Installer-5.4.0.2-macos-amd64.zip` | `b10a008bd85d028d502c07cc2cbe03c7c0ac31d01510368eadf4eae1696cb15d` |
| `EngineX-Installer-5.4.0.2-macos-arm64.zip` | `add025a19323a8dd7aa4856b74a8b7c5ab0bf33c598183f721d7ecf1c60eced9` |
| `EngineX-Installer-5.4.0.2-windows-amd64.zip` | `0d784e2c09b7253133ee84be6294cbd2ca1319b05657a0865a1bbcce92649c19` |
| `RELEASE-TAG.txt` | `4437ffb9654eb20d36ca9c7e44d156564b0df82717783c3f130170cba54b4ee9` |

---

## 4. Real-Deck Verification Notes (Pending Hardware Check Before `--latest` Promotion)
- Layer switching smoothness across 2-deck and 4-deck layouts on physical 5.4.0 hardware (Row `583`).
- `Official (Engine)` Stems install default and live backend switching without restarting Engine across 32-bit and 64-bit models (Row `561`).
- `Per Sweep FX` Color FX multi-channel switching mid-turn without audio clicks (Row `568`).
- Short-fader Fine Tempo Mode (`#426`), Beat Jump popover (`#422`), and 100% zoom pitch % fit (`#425`) on Mixstream Pro Go (`NH10`) (Rows `581`, `584`).
- All-in-one mic capture in `/live.wav` (`#390`) on PRIME GO / consoles (Row `575`) and `RMZ2` portrait Control Center/login check (`#384`, Row `569`).
- Standard `[NO AUTOMATED TEST]` hardware checklist items (manual dual-deck `MASTER` handoff, stock `LOAD` streaming playback, physical LED check).
