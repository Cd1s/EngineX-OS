# EngineX OS 5.4.0.4 Release and Issue Fix Record

- **Published**: 2026-12-19 00:05:11 UTC, <https://github.com/Cd1s/EngineX-OS/releases/tag/v5.4.0.4>, tag `v5.4.0.4` on the build commit, marked Latest (`releases/latest` returns `v5.4.0.4`).
- **Release tag in the manifest**: `v5.4.0.4` (new version; `newerVersion` sees `5.4.0.4` as newer than `5.4.0.3` and every `v5.4.0.3-rN`).
- **Scope**: `v5.4.0.3-r5` → `v5.4.0.4`. `v5.4.0.3-r5` was the beta of 5.4.0.4, so 5.4.0.4 also carries every r5 change for decks that skipped r5 (see `docs/ISSUE-FIXES-5.4.0.3.md`, section 1a, "5.4.0.3 r5").
- **Build commit**: `b0f3aa74dfb89c52f5df962d6f06ffe7da1b9af2` (`origin/main` when built), built in a clean directory (`build-release.sh 5.4.0.4 … none …`, `build-installer.sh`, `sign-release.sh`).
- **Rollback point**: tag `v5.4.0.3-r5` (`b0aab47d429a572817ad8e80d5c8926d859d6a6a`).
- **Artifacts**: 20 release artifacts (`16 *-Update.img` [8 Gen-1 + 8 Gen-2] + `4 EngineX-Installer-5.4.0.4-*`), plus `RELEASE-TAG.txt`, `SHA256SUMS.txt` and `SHA256SUMS.txt.sig` (23 files).
- **Signature**: `SHA256SUMS.txt.sig` made by `sign-release.sh` and verified on the build host; checked again from the output with `enginex-sign --verify --tag v5.4.0.4`: verified (a control with `--tag v5.4.0.5` is refused). After the upload: the Release has 23 assets and each asset's digest equals the build's (`SHA256SUMS.txt` lines plus `SHA256SUMS.txt` and `.sig` themselves, 23 of 23); `SHA256SUMS.txt` and `.sig` downloaded again into a fresh directory are byte-identical to the build's and verify with `enginex-sign --verify --tag v5.4.0.4`. All 20 download links of the READMEs and the docs site (`releases/latest/download/...`) return 200.
- **Upgrade gates** (old image: `release-5.4.0.3-r5`): Gen-1 SC5000 JP07 217 PASS / 0 FAIL, SC6000 JP13 217 / 0, PRIME 4 JC11 217 / 0; Gen-2 SC LIVE 4 JP21 201 / 0, SYSTEM ONE RMZ2 155 / 0 (exit 0 each, no WARN line, `systemd-analyze verify` output empty). Engine patches applied 23 / 23 / 30, 35, 27 and 21 DSP guards on every model: unchanged from r5.
- **Real-deck impact**: no deck run before publication (section 4 lists the checks owed). Expected: the rebuilt `libengine-ui-hook.so` and UI pack load on first boot; the new settings start at the stock behaviour (`Tap waveform to preview` off, `SoundSwitch Quick Access` off); Performance Mode keeps its level; settings, library and music are kept.
- **Issues**: see section 5.
- **Re-release `v5.4.0.4-r2` (2026-12-19)**: rekordbox hot cues (the on-demand wait back to 1500 ms), #497 console notices, #494 SSH password; see section 7. Its files replace this build's on the `v5.4.0.4` Release.

---

## 1. Change & Issue Fix Summary (`v5.4.0.3-r5` → `v5.4.0.4`)

The user-visible text is in the GitHub Release notes for `v5.4.0.4`. Row numbers refer to the integrated regression checklist. Rows and commits are those of `integrate/5404` as pushed to `main` (wave 1 renumbered in `27d5c1fc4`, wave 2 in `6d018782f`, `cb3c82833`, `028b09756`, `68258060a`, `f9f797b03`); each lane merge is named with the lane head it took.

| Topic / Issue | Scope | Regression row | Commit | Real-deck status |
| --- | --- | --- | --- | --- |
| **#490 Tap waveform to preview (opt-in)** | `build_packs.py`, `pkg/webui` (`tap_waveform_preview`), `i18n.tsv` | 721 | `970b942c4` (merge of `705d99cb5`; parse as Go reads it: `2cd470c1d`) | real-Engine helper path on JP07 / JC11; touch on a deck not checked |
| **#489 SoundSwitch quick access (opt-in, follows Lighting)** | `build_packs.py` (inline top-bar button), `pkg/webui`, `i18n.tsv` | 722 | `8d32cf7c2` (merge of `610b935cf`) | JC11 sandbox on / off / tap; real lighting backend not checked |
| **Performance Mode confirm, paused hints, Layer A/B stepper, translated prompt buttons** | `build_packs.py`, `pkg/webui/index.html`, `i18n.tsv` | 723 | `6ca09b38f` (merge of `c89a5693a`; harness `947000788`) | JP07 probes in four languages |
| **B2B USB preparation gate and Instant Double timer guard** | `build_packs.py`, `pkg/bridge`, `internal/cli` | 720 | `7b355730b` (merge of `06fef5b05`; harness `947000788`) | JC11 / JP21 real-Engine probes; the original freeze not reproduced |
| **#492 PQTZ-only constant grids collapse to two anchors** | `pkg/enginedb` | 718 | `961441a83` (merge of `3024a21c2`; tests `720c43a4d`) | - |
| **#491 Dynamic PQT2 grids use a bounded global fit; on-demand wait capped at 75 ms (reverted in r2, row 750); the Link serves the owner's staged row** | `pkg/enginedb`, `pkg/bridge`, `pkg/webui` (`rekordbox_owner_grid.go`), `rekordbox_stage.h` | 719 | `961441a83` (merge of `3024a21c2`); `720c43a4d`; owner grid `2cd470c1d`, `9d86fbc75`, `1d8b74617`, `7dfba2561` | deck BPM read not checked (sandbox stalls before `SongLoaded` on main too) |
| **Startup film (AAA), reviewed seams, version badge, EngineX firmware splash** | `tools/bootvid`, `tools/ui-mod` (`bootvid_hook.h`, `splash_anim.py`), `build_packs.py`, `build-release.sh`, `build-data-bundle.py`, `splash_tool.py` | 717, 730 | `0a7aa2151` (merge of `4f7374775`); hook `c6f665aa3` | real-Engine seam grabs on JP07, JC11 / SYSTEM ONE layout; the physical panel hand-over is owed (gap entry 57) |
| **PR #495 (sklempert) and UI-scale lane: deck header keeps title and artist** | `build_packs.py` (shadow Loader) | 728–729 | `ace227ddf` (cda4ce9a6, author Simon Klempert), `3e876d0f6` (0bf521019) | real-Engine header renders on armhf boards; AZ04 by the static QML check; not checked on a deck |
| **#496 4-deck view: title and artist fit without overlapping** | `build_packs.py` (4-deck header) | 745 | `c4bc791b5` (fd32a27d0); probe and tests `af601eda1` (df682dfa0), `f5349e900` (7eecc9fdc), `3f7e36523` (df21e5f30), `6ae37a93c` (bebe61d28) | real-Engine deck-header probe (lines measured at every UI Scale, 2-deck and 4-deck); not checked on a deck |
| **Color FX hand-over and start on all mixer models** | `engine_ui_hook.c`, `build_packs.py`, `i18n.tsv` | 726–727 | `ada6d8ca0` (merge of `7236298df`); hook `559678e15` | C tests native / armhf / ASan and RT budget; CPU of the off-centre wake not measured on a deck |
| **#481 FX Off on Track Load on one-button FX boards; #475 SC LIVE 4 pad levels** | `build_packs.py` (controller QML) | 724–725 | `e254c0d6b` (merge of `9dbcad92e`) | JP21 real-Engine probes (`fx-led-sandbox.sh`, `PADLED … PASS`); LED levels not seen on hardware |
| **#451 cold-boot sign-in, log export, Engine exit lines** | `engine-ui-guard`, `build_packs.py`, `pkg/webui/logs*.go`, `internal/cli` | 739–741 | `2e729d474` (merge of `f56fd489f`) | cause read from the reported PRIME 4 G2 export; overlay / boot-safety / Go tests; not shown on a deck |
| **#451 AZ04 Mode C sizing, unchanged files kept, bounded UI-pack staging, copy fallback, parked stand-in** | `cmd/enginex-installer`, `internal/installer/ext4`, `build-data-bundle.py`, `release-gate-gen2.sh` | 731–738 | `954132c48` (merge of `894a75957`) | Gen-2 gate with a realistic AZ04 `/data` (lane); RMZ2 gate at release |
| **MIXSTREAM PRO: a DVS deck without timecode leaves its jog to the DJ; panel meters follow their own decks** | `build_packs.py` (DVS follower) | 742–743 | `39ee7e3e9` (merge of `52cf3ea1d`) | real NH08 / JC11 / JC16 Engine sandboxes with the real stream-sync and enginex-dvsd (all checks pass), panel meter probe on NH08; the reporter's own deck not checked yet |
| **rekordbox: playlists added in rekordbox after a re-export appear again (r5 regression of the #423 tightening), also a new top-level playlist** | `pkg/bridge/consent.go` (`recoverEmptyRoots` source-side check) | 744 | `ce71d6b06` (merge of `1762bd7a7`: lane `d5161e983` plus the reviewer's `5d20a7234`, `1762bd7a7`) | fail-before on r5 and pass on r4 in `TestPort5NewNestedPlaylistAfterEngineRebuild`; #423 / #418 / Port5 tests; not checked with the reporter's own library |
| **Integration: a late deck-state answer after the deck object is rebuilt is dropped (JC11 `scDeckStateReq` error)** | `build_packs.py` (BeatGridX deck-state bridge) | - (sandbox-only log error; guarded by `DeckStateNotifierTest.test_late_answer_after_the_deck_object_is_rebuilt_is_ignored`) | `abdd94582` | JC11 overlap renders show no `scDeckStateReq` line |
| **r2: rekordbox hot cues back: the on-demand wait is 1500 ms again (revert of `1e872d400`)** | `rekordbox_stage.h`, hook binaries, `test_rekordbox_stage.c`, `pkg/bridge` test | 750 | `f6eb31dd9`, `8a7398249`, `8b0add845` (section 7) | cold-stick hot cues owed on a deck |
| **r2: #497 safe-mode and full-storage notices in the Web Console** | `pkg/webui` (`index.html`, `space_backstop.go`, `ui_settings.go`) | 746–747 | `21b1ee1a5`, `5ea28f111` (section 7) | notices owed on a deck |
| **r2: #494 root password over SSH on first-generation decks; second-generation decks serve a host key of their own** | `pkg/webui` (`system_admin.go`, `views.go`, `index.html`), `az01_packer.py`, `build-data-bundle.py` | 748–749 | `66d4758eb`, `0de6c9eea`, `4662e266e`, `a0700de4b` (section 7) | sandbox logins on the 5.4.0.4 JP07 rootfs and the stock SC LIVE 4 / SYSTEM ONE rootfs; no deck run (maintainer: release directly) |
| **r2: an old "Auto" Stems processing setting from 5.3.0.5-5.4.0.1 returns to "Official (Engine)" once (settings schema 2)** | `az01_packer.py`, `build-data-bundle.py` | 751 | `d5d44840d` (lane `9c6230209`, section 7) | - |
| **r2: a second-generation Factory Reset equals the stock reset; EngineX stays installed as a fresh install** | `engine_ui_hook.c` (Factory Reset hook, service stop check and retry), `test_gen2_img.c` | 752 | `0535f6252`, `6b6725f31` (lane `36d49e0b7`, `93102e3ea`); hook binaries `2c42edd9d` (section 7) | reset on a deck owed (gap entry 59) |
| **r2: a Mod EngineX quarantined by itself is shown in the Web Console with its error** | `pkg/webui` (`mods.go`, `index.html`) | 753 | `8dd3c304b` (lane `eea331d84`, section 7) | - |
| **r2: #339 closing Bluetooth audio with the on-screen X gives the deck's platter back (stock's "-1" release, all models)** | `build_packs.py`, `test_ui_mod.py`; sandbox tools `jog-midi-probe.qml`, `fake-bluez.py`, `jog-scratch-sandbox.sh` (not packaged) | 754 | `cae4c385b` (lane `9c54b7aeb`); tooling `01b293487`, `995d9aed0` (lane `23fd42f7f`, `aff64e52f`) (section 7) | JP07 / JC11 real-Engine renders; the X on a deck owed |
| **r2: #451 an unexpected Engine stop keeps its log as "Last crash" within about a second; a requested stop writes nothing; the log copies of a long session fit their budgets at deck speed** | `pkg/webui` (`logs_crash.go`, `engine_watch_linux.go`, `logs_export.go`, `logs.go`), `engine-ui-guard`; sandboxes `crash-log-sandbox.sh`, `log-copy-sandbox.sh`, `pid1-stop-sandbox.sh` (not packaged) | 755–757 | `8acea761e` (merge of lane `4891c3c27`; checklist `7eba46904`) (section 7) | real Engine and the deck's systemd 255 as PID 1 in the sandbox; no real deck yet; known limit: a `Reboot` / `UpdateFrom*` quit during stream-sync's own ~3 s restart is lost |
| **r2: the Gen-2 release gate brings the 64-bit AZ04 Engine to its UI, so the live-UI checks run on PRIME 4 G2 and SYSTEM ONE too; 64-bit exemptions and board lists ratcheted** | `release-gate-gen2.sh`, `cc-fit-identity.c` (sandbox only), `test_gen2_gate_guards.py`, `test_64bit_board_lists.py`, `test_hook_feature_coverage.py`, `check_hook_features.py`, `test_az04_hook.c`, doc-shots capture modes, `build_packs.py` (SYSTEMONE console-deck name), `release-workflow.md` | 758 | `d2f1af904` (merge of lane `fd53de882`; checklist `711c57dac`) (section 7) | gate only; AZ04 applied stays 27 (lane B not in r2) |
| **r2: 64-bit (PRIME 4 G2, SYSTEM ONE): the standalone players' shadow and sync features are hardware N/A, the A64 streamed-overview replay stays guarded in the shipped hook, and the PX selector and the #369 Reverb tail choices are not offered (the Web Console hides the tail row)** | `engine_ui_hook.c` (AZ04 exemption reasons, A64 replay guard), `test_az04_hook.c`, `test_hook_feature_coverage.py` (release-mode guard), `check_hook_features.py` (ratchet allowlist shrunk by the 7 resolved entries), `index.html` (comment) | 761–762 | `e65c242e1` (merge of lane `1de2c84f9`; checklist `d20a6d2cf`) (section 7) | AZ04 native hook tests; no deck run; #369 on 64-bit waits for the maintainer |
| **r2: DVS (#333) on the all-in-ones takes the right input from the unit's 8-channel capture, runs on several decks at once (up to four on 8-channel units), refuses an unavailable input safely and shows the input, its level and the reason in the Web Console; units with one stereo input run DVS on Deck 1** | `engine_ui_hook.c`, `dvs_rt.h`, `tools/dvs/dvsd.c`, `pkg/webui/index.html`, tests (`test_dvs_rt.c`, `test_dvsd.c`, `test_rt_budget.c`, `test_rt_callback.c`, `dvs_test.go`); sandbox `dvs-sandbox.sh`, `dvs-sandbox-fixture.c`, `dvs-sandbox-multi-probe.qml` (not packaged) | 702 | `09beaf71f` (merge of lane `4815dcd98`) (section 7) | JC11 two-pair sandbox, JC16 / NH08 / JP11 routing; no deck run yet |
| **r2: #51 a CDJ posted through the Pro DJ Link API right after sharing is switched off is no longer wiped by the delayed stop (each stop clears only what came before its request)** | `internal/cli/prolink_embed.go`, `pkg/webui/prolink.go`, `prolinkstop.go`, `server.go`, `internal/cli/prolink_stop_race_test.go`; sandbox `prolink-stop-replay.sh` (not packaged) | 764 | `b98e4d8d7` (merge of lane `e2eed6861`, GPT review re-check 1 PASS) (section 7) | found by the r2 RMZ2 gate; replay 20 / 20 (16 / 20 before); no deck run |
| **r2: #503 with Tap waveform to preview off, the tap that selects a track row only selects it (the setting made no difference)** | `build_packs.py` (`TrackList.qml` row press), `test_ui_mod.py`; sandbox tools `tap-preview-probe.qml`, `doc-shots.sh` (not packaged) | 759 | `1c424c369`; tooling `fa9a9a0fe`, `bea26e0d3`, `16f7d3ecc` (lane `lane/503-tap-preview`) | JP21 / JP07 / JC11 real-Engine runs with real touch events; the taps on a deck owed |
| **r2: #463 channel EQ/Stems mode badges off by default, with a Show EQ/Stems Mode Badges switch (deck and Web Console, live)** | `build_packs.py`, `i18n.tsv`, `pkg/webui` (`ui_settings.go`, `settings_copy.go`, `index.html`), tests; sandbox tools `eq-badges-probe.qml`, `doc-shots.sh` (not packaged) | 760 | lane `lane/503-tap-preview` (after the #503 commits) | JC11 / JP21 real-Engine status bar renders off and on; the badges on a deck owed |
| **r2: the startup film plays on every deck: Engine's unlock-to-boot state (true before the splash exists) no longer cuts it to the finale, and the stock hand-over waits for the finale** | `splash_anim.py`, `build_packs.py` (`SplashScreen.qml` hand-over), `test_boot_anim.py` | 763 | lane `bootfilm-real-deck` | the film on a deck owed |
| **r2: #506 a channel switched to LINE and back (PRIME 4 / 4+ switch, SC LIVE 4 / PRIME 4 G2 Mixer menu) gets its deck's track back, paused, where it was; review 49d5e4e5 closed (escaped URL, kept switch-time proof, bounded dialog wait), one load at a time; review 2: a track the DJ takes over (same-track reload, hot cue, play, CUE, jog) is never moved; review 3: nor a DJ load made while the keeper's load is on its way** | `build_packs.py` (`scLineKeep*`), `pkg/webui/line_keep.go` and its loopback route, `test_ui_mod.py`, `line_keep_test.go`; sandbox tools `fx-led-sandbox.sh` (`FXLED_SUITE`, `FXLED_MEDIA`), `jog-midi-probe.qml` (`keep` mode) (not packaged) | 765 | `75ee16908` (merge of lane `allinone-source-switch`, head `dbbe4364b`) | JC11S / JC11 / JP21 / JP24 real-Engine sandboxes; the switch on real decks owed |
| **r2: #501 the 4-deck title and artist at the stock Engine sizes (maintainer: "use the factory default"): the Grouped mini header sets no font, so stock `ArtistSong.qml`'s sizes apply; on a loaded deck the artist sits beside the title, never overlapping or shrunk, also for headers created on decks that were loaded before the switch to 4 decks (review fix)** | `build_packs.py` (Grouped mini header), `test_ui_mod.py`; sandbox tools `deck-header-probe.qml`, `doc-shots.sh` (JP21 audio stub; not packaged) | 766 | `a480e1e43` (merge of lane `501-4deck-text`, head `efd70f72b`) | JP21 / JC11 real-Engine 4-deck renders (`FIT ok mode=beside` on every loaded deck, both load orders, four languages); the 4-deck view on a deck owed |
| **r2: every EngineX text follows the deck's Language row live, with no Engine restart (maintainer report: after switching to English the playlist and some sidebar items stayed Chinese); shared Chinese spellings get their right English; the History root's breadcrumb title follows too** | `build_packs.py` (`scT` / `scI18n`, sidebar branches, hints, prompts, UIKit files), `test_ui_mod.py`, `test_lang_switch_compare.py`; sandbox tools `lang-switch-probe.qml`, `lang_switch_compare.py`, `doc-shots.sh` `DOC_SHOT_LANG_SWITCH` (not packaged) | 767 | `18e8c5326` (merge of lane `lang-follow-engine`, head `7c527f2d8`) | JP07 / JC11 real-Engine live switches zh-Hans→en, en→zh-Hans, es→zh-Hant equal a fresh start (FAIL on `31e9d6cd5`); the switch on a deck owed |
| **r2: rekordbox 5 stick (no AIFF tracks, empty playlists, red rows; not reproduced in three rounds): regression tests for an RKB5-shaped export (AIFF variants, playlist memberships, PCOB / PCO2 cues on both paths, Mac-stick AppleDouble and Unicode paths) and a capped missing-file journal line (at most 20 paths per fill, the rest counted in the fill summary)** | `pkg/bridge/fill.go`, `rb5_export_test.go`, `rb5_mac_stick_test.go`, `missing_log_test.go` | 768 | `c79d8f362` (merge of lane `rb5-export`, head `55073f470`) | JC11S real-Engine sandbox accepts the AIFF variants; playlist visibility on a deck and the reporter's stick owed |
| **r2: rekordbox tracks no longer rebuild their overview waveform when loaded (5.4.0.4 regression of `1e872d400`'s 75 ms wait, fixed by the row-750 revert); the cold-stick test now requires `trackData` and `overviewWaveFormData` in the row after the on-demand fill. The scrolling waveform is built from audio by stock Engine, not a regression** | `tools/ui-mod/test_rekordbox_stage.c` (test only) | 769 | `963326eaf` (merge of lane `rb-waveforms`, head `527994465`); the fix itself `f6eb31dd9` | JP07 / JC11 real-Engine runs: the on-demand fill, no `OfflineAnalyzer` pass for the filled track; the overview on a deck owed |
| **r2: #502 PX effects on SC LIVE 4 and the other boards whose FX units share one ChannelDJFx owner play the selected effect instead of the stock Flanger: one route state machine per owner (the latest completed selection owns the route; the unit holding the stock carrier Mix hands it over with the user's Mix), a try-only gate with coalesced recorded state so no hook on an audio thread waits (the control hooks run on SCHED_RR 49 render threads); eight review rounds** | `fx_selector.h`, `engine_ui_hook.c`, `docs/fx-selector.md`, `test_pioneer_selector.c` (transition matrix, interleaving explorer, TSan stress), `test_flanger_scope.c`, `test_rt_callback.c` (RT contention), `test_fx_selector.sh` | 770 | `1c9c72426` (merge of lane `502-px-sclive4`, head `0dfea21e7`) | selector tests plain, ASan/UBSan, TSan and armhf; RT budget / callback native and armhf; the six PX modes on a JP21 owed |
| **r2: every deck header item (title, time, key, BPM, Auto Loop, Beat Jump, LEAD, Cue, soft takeover arrows, pitch range, pitch %) stays inside its header at every UI Scale (75-110 %), in the 2-deck and 4-deck views (maintainer photo: the pitch % was cut off): the FINE ±8% range width only on Mixstream (NH08 / NH08S / NH10), LEAD elastic from 164 / 135 px down to 88 px, no text made smaller** | `build_packs.py`, `test_ui_mod.py` (`DeckHeaderRowFitTest`); sandbox tools `deck-header-probe.qml`, `doc-shots.sh` `DOC_SHOT_UI_SCALES` / `DOC_SHOT_VIEWS` (not packaged) | 771 | `5bf240524` (merge of lane `deck-header-cutoff`, head `1a934bd9c`) | real-Engine renders at every UI Scale and view (the probe fails on any item outside its header; FAIL on `45920f89a`); the header at 110 % on a deck owed |
| **r2: the DJM-450 Mod (`usb-4ch-mixer` 1.2.0) no longer turns choppy while a USB stick mounts. Two fixes: Mod daemons now start in a scope of their own in `system.slice` (ordinary service weights, best-effort I/O) instead of inheriting stream-sync's background group (`cpu.weight` 10, idle I/O), for every Mod, with a clean environment from an allowlist (no cloud credential from `cloud.env`, no stream-sync Go limits); and the helper runs only its audio loops (ALSA writer, LAN receiver and sender, USB capture) on their own `SCHED_FIFO` 10 threads (below Engine's audio and the IRQ threads; the Go runtime, GC and HTTP stay normal) with locked memory, because the group fix alone still left 3-7 underruns per 20 s under load; those loops allocate nothing and take no lock or channel per period (lock-free hand-offs, waits only in the kernel), and a Mod script falls back to a direct start only when its scope never started (a marker byte, never the script's output), so it is never run twice** | `pkg/mods/scope.go`, `pkg/mods/env.go`, `pkg/mods/mods.go`; `docs/mods/src/usb-4ch-mixer/` (`rt_linux.go`, `rtloops.go`, `drift.go`, `feature.go`, `lan.go`, tests), `docs/mods/packages/usb-4ch-mixer-1.2.0.tar.gz`, `docs/mods/registry.json` | 772, 773, 774 | `64dfe7b4f` (merge of lane `djm450-usb-choppy`, head `216fc75d9`) | build-host harness (real helper into `snd-aloop`, real tap ring, deck cgroup layout): shipped 1-99 ALSA underruns per 20 s, group fix alone 3-7, both fixes 0; real systemd scope check; two SC5000 + DJM-450 with a stick inserted on each deck owed |
| **r2: the official Mod archives rebuild from their committed sources again (`build_official_mods.py --check` had failed since 2026-12-16): Minimal Club Mode's superseded catalogue entry moved into the builder's metadata; seven shared-helper archives rebuilt (`golang.org/x/sys` v0.49.0 -> v0.50.0 in the helper only), the two keyboard archives without their macOS `._numbers.qml`; dual-os-switch and splash-manager kept as built with go1.27.3 (accepted by their sha256, sources still compared); the builder refuses `._`, `.DS_Store` and `__MACOSX`** | `tools/mods/build_official_mods.py`, `docs/mods/test_mods.py`, `docs/mods/packages/*` (nine archives), `docs/mods/registry.json` | 285 | `243ba6ea0`, `ef522021e`, `8aa891117`, `1b6984636` | `--check` passes in full, `test_mods.py` 8 OK; every Mod with a helper starts, answers its health check and stops in a chroot on the SC LIVE 4 (armv7) and SYSTEM ONE (arm64) rootfs |
| **r2: a streamed track mastered loud keeps the shape of its overview waveform (maintainer photo: two streamed NetEase DJ remixes drawn as a flat band): the stream-sync peak sidecar maps each band to its own loudest bin instead of clamping at 127; Track Gain reads a loudness measured in the same overview pass (exact, or none for a helper downmix of more than two channels or the ffmpeg fallback), never the drawn scale; quiet tracks draw as in 5.4.0.4** | `pkg/analyzer/overview_peaks.go`, `pkg/webui/stream_overview.go`, `pkg/webui/track_gain.go`, tests | 779 | `758b88935` (merge of lane `streamed-overview-flat`; the reviewed head `9ced08661` with one test comment reworded, merged as `43506959b`) | five review rounds; the overview on a deck and Track Gain on Load owed |
| **r2: Settings → About keeps the Console Access Code and the console QR code hidden until a tap (maintainer, after the screenshot in #510): the version line still shows the Web Console address; `Access Code  [Tap to show]` and `Scan to open the console  [Tap to show]` are stock button rows; a second tap, another page or tab, the Control Center shut, one minute and the screensaver hide both again** | `build_packs.py` (`Entries/Version.qml`, `ABOUT_CONSOLE_QR`, `SERVICES_MAIN`), `i18n.tsv`, `test_ui_mod.py`; sandbox tools `about-reveal-probe.qml`, `doc-shots.sh` (a custom probe stops Engine once saved; not packaged) | 775 (gap entry 65) | `8f14c3195` (merge of lane `f-qr-privacy`, head `2c600a128`) | real-Engine sandbox, real touch taps: JP07 and JP24 (64-bit, lane A's AZ04 path) 35/35 each (hidden until tapped, the tap not a secret tap, a second tap, another page, the screensaver, the Control Center shut, the one-minute timer); overlap renders JP07 / JC11 / JP24 in 4 languages pass; real deck not checked |
| **r2: #510 the stock screen saver dims the whole screen at every UI Scale (PRIME 4 G2 photo at 90 %: the top bar and a band round the edges stayed bright). It is a Popup in the scaled Overlay sized to the screen, so below 100 % it covered only the middle; it now takes the scaled canvas like the other full-screen views. The faint second top bar in the photo is a reflection in the glass** | `build_packs.py`, `test_ui_mod.py` (`UIScaleScreensaverIssue510Test`, with a ratchet over every stock item bound to the screen size); sandbox tools `screensaver-probe.qml`, `doc-shots.sh` `DOC_SHOT_SCREENSAVER` (not packaged) | 776 (gap entry 66) | `848a9d834` (merge of lane `510-screensaver`, head `59aa6cf91`; fix `834895c21`) | real-Engine renders at 90 % on JP07, JC11, JP21, JC11S and JP24 (FAIL on `d4c212fea`: dim layer 64,40 to 1216,760; PASS after, edge pixels dimmed); the timer-started screen saver on a deck owed |
| **r2: #504 Track Gain's loudness sidecar drops the readings of tracks that left their library: only from two matching reads of every mounted copy of the library, never a reading above Track's AUTOINCREMENT mark and never another library's; compaction amortized (40 of 40 readings rewrote a 50,000-track file before), lookups 53.6 -> 1.6 ms for 40,000 lines** | `pkg/analyzer/loudness_sidecar.go`, `pkg/webui/track_gain_backfill.go`, `pkg/webui/track_gain_queue.go`, tests (`TestTrackGainBackfillWaitsForTheDecksAndCanBeStopped` now waits for its track to be back before the stop, a racy-test fix) | 777 (gap entry 67) | `217205f90` (merge of lane `perf-system`, head `47626ecaf`) | stand-in libraries and copies on the build host; the prune on a deck owed |
| **r2: the deck's device-tree compatible is read once instead of on every call (a sixth of the UI poll handler's CPU in a 3,000-poll profile); a failed read is not kept** | `pkg/webui/update.go`, `device_compatible_test.go` | 778 | `217205f90` (merge of lane `perf-system`, head `47626ecaf`) | `pkg/webui` board tests; the release gates read the board from the sandbox device tree |
| **r2: #508 a folder lists at once again on a deck signed in to no EngineX service: the #451 carrier recovery signs Engine's TIDAL client back in only for a service the DJ is signed in to; before, it signed in for the selected service (Deezer by default) with nobody signed in, and that relogin aborted Engine's folder import (a 630-track folder took 100-105 s in Standard)** | `build_packs.py` (`scCarrierRecover`), `test_ui_mod.py` | 780 (gap entry 68) | `832cc79ad` (merge of lane `508-folder`, head `5fc19f7fa`) | real-Engine sandbox repro on JC11 and JP07 (full Standard pack, `gateway` and `sso` on); a cold boot of a real PRIME 4+ owed |
| **r2: #509 a Beat FX Reverb (Classic) held on at the top of Parameter no longer crackles: the #207 long decay (up to 0.99) built up about 7.5 dB above stock's top (0.90) and clipped the output; while the FX is on and the decay is above 0.90 the hook scales the Classic Reverb's own input send (gated to type 0), so a held Reverb settles at stock's maximum; the decay, the tails and #369 OFF are unchanged, the other reverb types untouched** | `tools/ui-mod/reverb_time.h`, the two armhf `libengine-ui-hook.so` copies (rebuilt from the merged source), `test_reverb_time.c`; sandbox `test_reverb_beatfx_540.c`, `test_reverb_beatfx_sandbox.sh` | 781 | `8bb2e11b7` (merge of lane `509-beatfx`, head `61b9fff55`; fixes `7865cd0f8`, `61b9fff55`) | real JC11 5.4.0 Beat FX Reverb offline in the sandbox; listening on a real all-in-one owed |
| **r3: #502 SC LIVE 4 (and other shared-owner boards) PX effects are audible again: the hook no longer feeds Flanger's beat-phase parameter (set to ~0.9985 at deck load) into PX FX Bands, which had put an ~18 kHz high-pass on the wet path; PX bands now remain full-range unless driven by real FX Bands** | `tools/ui-mod/fx_selector.h`, `engine_ui_hook.c`, `test_px_phase_bands.c`, `test_fx_selector.sh`, both armhf `libengine-ui-hook.so` copies | 782 | `d7968c067` (merge of `lane/502-px-bands`, head `2e99341b9`) | `test_px_phase_bands`, `test_fx_selector.sh` 25/25, RT budget/callback, and JP21/JP20 real-Engine sandboxes; physical SC LIVE 4 verification owed |
| **r3: #512 Windows rekordbox 7.3.0 Pro DJ Link track loading (`NFS error 13`): `prolink` queries `MOUNTPROC_EXPORT` (proc 5), handles UTF-16LE and UTF-8 wire encodings, falls back cleanly across Windows drive-letter export paths (`/J/`, `/J:/`, `J:/`, `J:\`, `J:`, `/j/`, `/`) when mountd refuses `/`, supports `;`-separated multi-drive share folders, and probes portmap `50111` exports in `/api/prolink/diag`** | `pkg/prolink/nfs.go`, `nfs_server.go`, `nfs_exports_test.go`, `pkg/webui/rekordbox_link.go`, `rekordbox_link_test.go`, `prolink_diag.go`, `prolink_diag_test.go`, `index.html` | 783 (gap entry 69) | `c67b4c30f` | `go test -race ./pkg/prolink/...` and `TestRekordbox*` / `TestProlinkDiag*` / `TestConsoleSettings*`; Windows rekordbox 7.3.0 on a real deck owed |
| **r3: #451 / #513 stock streaming rows (Apple Music, SoundCloud Go+, Amazon Music) and real-account TIDAL rows under settled TIDAL scope delegate Stems taps to Engine's stock Stems action on Official when `Config.device.hasStemsProEmbeddedRendering` is true, while EngineX gateway rows keep EngineX's Stems path** | `tools/ui-mod/build_packs.py`, `tools/az01-packer/test_ui_mod.py` (`PrimeGoSwipeStemsTest`), `tools/az01-packer/test_stems_deck_list_qml.py` | 784 (gap entry 70) | `141825fdb` (merge of `lane/451-stems-r2`, head `29872d660`) | `PrimeGoSwipeStemsTest` (280 scope/row/target matrix cases) and QML Stems suites; real-deck check with a real streaming sign-in owed |
| **r3: #500 Mixstream (`NH08` / `NH08S` / `NH10`) exposes all 10 stock Touch FX by clearing the plain board config byte `Config.audio.fx.hasLimitedTouchFx` (`+0x12d`) conditionally on `hasNHFx` and `HF_SWEEP_FX` without touching any inMusic license feature (`ENFX0` / `ENFX1`)** | `tools/ui-mod/engine_ui_hook.c`, `test_mixstream_hook.c`, both armhf `libengine-ui-hook.so` copies | 785 (gap entry 71) | `bd9641dc9` (merge of `lane/500-nh10-touchfx`, head `9c85846f2`) | `test_mixstream_hook` on both 5.4.0 armhf Engines, `test_hook_features`, `test_stems_feature`, RT budget/callback; real Mixstream Pro Go touch/audio check owed |
| **r3: #509 part 1 hide unused Beat FX from the touch popup, player Touch FX list, PX selector, and hardware knobs via a per-board Web Console list (all shown by default, at least one kept, running effect survives hiding)** | `tools/ui-mod/build_packs.py`, `pkg/webui/ui_settings.go`, `index.html`, `tools/az01-packer/test_ui_mod.py` (`BeatFxHideTest`) | 786 (gap entry 72) | `798d94d00` (merge of `lane/509p1-hide-beatfx`, head `427d34e95`) | `BeatFxHideTest`, `pkg/webui` BeatFx race tests, JC11 PX + JP21 panel sandboxes; physical knob/encoder check owed |
| **r3: #504 Track Gain's loudness readings travel with the library on its USB drive or SD card (`Engine Library/.enginex/loudness/<uuid>.jsonl`): a second deck, or this deck after a reset or reflash, takes them instead of measuring again; the deck keeps its own copy (the one every load reads); the drive copy is rewritten whole (temp file and rename) only while the decks rest and the drive is writable, not ejecting and not held by rb-bridge; the newest reading that matches the file wins; existing readings migrate; Web Console switch, on by default** | `pkg/analyzer/loudness_drive.go`, `loudness_sidecar.go` (reading time, this-deck-only mark, `ImportLoudness`), `pkg/webui/track_gain_drive.go`, `track_gain_queue.go`, `track_gain_backfill.go`, `stream_overview.go`, `ui_settings.go`, `server.go`, `index.html`; tests `loudness_drive_test.go`, `track_gain_drive_test.go`, `track_gain_drive_card_test.go` | 787 (gap entry 73) | `6ac677ab5` (merge of `lane/504-loudness-drive`, head `d6a441400`) | real `stream-sync` (armhf and arm64) on exFAT and FAT32 images in a build-host sandbox; two real decks sharing a card and Engine DJ desktop on a real computer owed |
| **r3: #505 import embedded Traktor ID3 (`TRAKTOR4`) hot cues, loops, beatgrid, and key from local drive and SMB/WebDAV NAS MP3s (read-only on MP3s, off by default, Web Console Extras card, locked queued edits for `stm.db` NAS rows)** | `pkg/traktor/`, `pkg/offsetengine/`, `pkg/enginedb/`, `pkg/providers/`, `pkg/webui/traktor_import*.go`, `internal/cli/guardian.go`, `rootfs-overlay/` | 788 (gap entry 74) | `5e1c0eade` (merge of `lane/505-traktor-id3`, head `57fc73389`) | fuzzed parser, real Samba share race tests, pre-start `stm.db` queued edit test, JC11 real-Engine pad check; reporter's real MP3s and NAS check owed |
| **r3: #507 High Quality (`htdemucs_ft`) Stems option for LAN/server workers (Standard default, optional protocol field) and extended Stems re-analyse check wait for large libraries** | `internal/stems/`, `internal/stemsd/`, `internal/stemsproc/`, `cmd/enginex-relay/`, `pkg/webui/`, `tools/stems/`, `tools/ui-mod/build_packs.py` | 789–790 (gap entries 75–76) | `99f731bb1` | `tools/stems` 111 tests, QML Stems suites 104 tests, Go race suites; real MLX/PyTorch `htdemucs_ft` render and large-library deck re-analyse owed |
| **r3: perf wave 2 stops hidden stock busy spinners from animating every frame, rests hidden deck waveforms while fully covered by Browser/Control Center/Settings via `QQuickItem::update` PLT interposition (Web Console switch), and builds Control Center EngineX rows lazily per page on first visit** | `tools/ui-mod/engine_ui_hook.c`, `test_rest_hidden_waveforms.c`, `build_packs.py`, `pkg/webui/ui_settings.go`, `index.html`, both armhf `libengine-ui-hook.so` copies, `tools/az01-packer/test_ui_mod.py` | 791, 792, 793 (gap entries 77–79) | `6bf587d7a`, `00c0d2242` (merge of `lane/perf-wave2`, head `68ca3ed40`) | `test_rest_hidden_waveforms` (armhf + aarch64), `test_az04_hook`, RT budget/callback, `HiddenSpinnersRestTest`, `PerfWave2*` tests, overlap renders; real-deck GPU/panel/tap check owed |
| **r3: #516 a first second-generation install asks for the stock version again after a blank answer (an extra Enter after `yes`) instead of reporting a 5.4.0 deck as older than 5.4.0; an empty answer, text that is not a version and a base below 5.4.0 each get their own error, every one ending with "nothing flashed"** | `cmd/enginex-installer/main.go` (`confirmStockBase`, `readLineEOF`), `main_test.go` | 794 | `0393cfca0` | `TestConfirmStockBaseRepromptsBlankAndSeparatesErrors` on an ARM build host; the reporter's deck not rerun |
| **After r3: #513 Stems on official streaming rows, with every Stems target** (maintainer; the recording comes from a service the DJ is signed in to, nothing is read from the official stream; replaces the r3 line on #451 / #513) | `pkg/webui/stems_official.go`, `pkg/webui/jobs.go`, `pkg/webui/stems_lists.go`, `tools/ui-mod/build_packs.py` | 795 | `main` after r3 | Go race tests with a mock service, node tests of both swipe sides, the tap, the row mark and the load; account check owed |
| **After r3: #511 EngineX's own Output EQ** (Low / Mid / High on Main, on the PRIME 4 also Booth; Engine's licensed Output Equalizer stays as it is) | `tools/ui-mod/output_eq.h`, `tools/ui-mod/engine_ui_hook.c`, `pkg/webui/sound_settings.go`, `tools/ui-mod/build_packs.py` | 796 | `main` after r3 | DSP, hook and real-time tests on both ABIs; four-language renders; listening check owed |
| **After r3: #493 EngineX's own Mic FX on SC LIVE 2 / SC LIVE 4** (Reverb, or Echo on the lead deck's beat; Engine's licensed Mic FX stays as it is) | `tools/ui-mod/mic_fx.h`, `tools/ui-mod/engine_ui_hook.c`, `pkg/webui/sound_settings.go`, `tools/ui-mod/build_packs.py` | 797 | `main` after r3 | hook test against the real Engine; echoes measured on Engine's own mic channel on JP20 and JP21; microphone check owed |

## 1b. Deferred to the next update

- **#493 microphone reverb on SC LIVE 2 / SC LIVE 4**: the armhf Engine has the Mic FX classes but does not construct the processor on JP20 / JP21; an injected stock assignment does not create it. No change shipped (`docs/issue493-micreverb.md` on `lane/5404-micreverb`). Built after r3 as EngineX's own effect (row 797).
- **#494 SSH password login**: waiting for the maintainer's decision at release; shipped in r2 (section 7).
- Every other wave-2 lane is in the build (film, Color FX, SC LIVE 4 LEDs, UI-scale header with #496, AZ04 space, #451, MIXSTREAM PRO DVS jog/meters, rekordbox re-export playlists).

---

## 2. Verification & Release Gate Results

### 2.1 Automated suites

All on the build host family (native armhf where the test is 32-bit), on the build commit's tree or a tree whose code under test is identical to it:

- `gofmt -l .` empty, `go vet ./...` clean. `go test -race ./...`: every package ok. `pkg/bridge` is ok in its own full run on the final Go sources (`pkg/bridge` 721 s, `pkg/webui` 1273 s, `internal/cli`, `cmd/enginex-suite`); in the run of all packages beside the Python suites two timing tests of `pkg/bridge` failed once under that load (`TestMountLeavesWhatDoesNotFitToTheJob`, a known deadline flake on main, and `TestPort4WatcherWaitsForQuietAndDoesNotRepoll`) and pass 3 of 3 alone.
- `test_ui_mod.py`: 636 tests OK. `unittest discover -s tools/az01-packer`: 1327 tests; its two failures were fixed before the build (`b0f3aa74d`: the opt-in early-boot video unit now runs after `enginex-prepare.service`, as #103's ordering guard requires; `5df034dca`: no issue number in a README line) and their modules pass on the build commit. `tools/stems` (99), `tools/ui-mod`, `tools/dev`, `docs/mods`, `tests/*.py`, `tools/avdec`, `tools/splash` (17), `test_boot_anim` (13): OK.
- Shell: `tests/test_rootfs_overlay.sh` PASS 64, `tests/test_boot_safety.sh` 14 PASS, `test_backend*.sh`, `test_battery_power_opt.sh`, `test_rkb_switch.sh`, `test_safe_mode_helpers.sh`, `test_tier2_arch_guard.sh`, `test_usb_audio_bind.sh`, `tools/dev/test_integrate.sh`: pass; `test_sclive4_bootstrap.sh` SC LIVE 4 + PRIME 4+ (JC11S) and `AZ04=1`: pass.
- C: `test_dsp_smooth` (plain, ASan/UBSan, TSan), `test_az04_hook` (repo Engine and SYSTEM ONE fixture), `test_edisksd_hook` (`--mounts`, `--media-ro`), `test_stems_feature` (three 32-bit 5.4.0 Engines), `test_bootvid_hook` and `test_qml_cache` (native and armhf), `test_color_fx_new` (armhf, aarch64, ASan): pass. RT, native and armhf: `test_rt_budget` 0 misses; `test_rt_callback` `blocks=8400 misses=0`, worst 72 µs native / 97 µs armhf of the 667 µs budget, `banned=0`, selftest `banned=33600`. The other C tests the checklist names: Appendix A.
- Real Engine: settings overlap renders JP07 (51 rows) and JC11 (66 rows) in four languages, `bad=0`, no QML error.

### 2.2 Regression checklist walk

All 736 rows, walked against the runs on the final tree (Appendix A; generated from each row's "how it is checked" and gate cells, every named test resolved to the run that covered it):

- **PASS 645**: every test the row names passed on the final tree (Go by package, Python by suite, C tests by name, shell tests, the gates, the renders).
- **PASS\* 74**: every test that ran passed; the row also names a real-Engine sandbox script (for example `test_fx_selector_sandbox.sh`, `mixstream-sandbox.sh`, `fx-led-sandbox.sh`, `jog-scratch-sandbox.sh`) that was not rerun on the final tree. For the 5.4.0.4 rows the lane and its reviewer ran it on the lane head; for older rows it ran when the row shipped.
- **NOT RUN 1**: row 668, checked only by `layer-switch-sandbox.sh` (not rerun).
- **STALE 15**: the row names only tests that no longer exist (renamed or removed before 5.4.0.4; this release removed none); 65 rows carry at least one such name. They need re-pointing at the current tests in a later update.
- **SUPERSEDED 1**: row 339 (by row 509). **FAIL 0.**
- C tests: all 62 standalone C tests the checklist names compile and pass on the final tree (15 of them with their own header build line and the stock 5.4.0 Engines as arguments); `test_colorfx_native.c`, `test_colorfx_property.c` and `test_fx_selector_native.c` are drivers of the real-Engine FX sandbox, not standalone tests. `test_controller_qml_compile.sh`: all 14 boards `CQC_PASS` (the pack compiles everything stock compiles, 141/146 on each).
- Not run, environment: `tests/test_issue311_firstboot.sh` (needs the v5.3.0.5-r1 assets), `test_gen2_systemd_activate.sh` (needs a systemd container), `tools/src-lab` (needs matplotlib); `tools/shadow-twin` has one failure that clean main `1e4926e27` has too (its test still builds against the retired 5.3.0 qrc); no row cites either.
- Real-deck steps: 14 rows new or changed in 5.4.0.4 owe one (section 4); 324 older rows carry a deck step recorded when they shipped, not repeated here.

### 2.3 Upgrade gates (`v5.4.0.3-r5` → `v5.4.0.4`)

`release-gate.sh` (JP07, JP13, JC11) and `release-gate-gen2.sh` (JP21, RMZ2), each alone under the build host's exclusive slot, old image from the lab's `release-5.4.0.3-r5` (the published r5 assets), `GATE_DEEMIXD_LAZY=1` (DeeMix starts on first use since r5):

| Gate | Exit | PASS | FAIL | Patches / DSP | Time |
| --- | --- | --- | --- | --- | --- |
| SC5000 JP07 | 0 | 217 | 0 | 23 / 21 | 352 s |
| SC6000 JP13 | 0 | 217 | 0 | 23 / 21 | 353 s |
| PRIME 4 JC11 | 0 | 217 | 0 | 30 / 21 | 418 s |
| SC LIVE 4 JP21 | 0 | 201 | 0 | 35 / 21 | 433 s |
| SYSTEM ONE RMZ2 | 0 | 155 | 0 | 27 / 21 | 352 s |

Every gate: the previous release takes the signed online update and boots the new image (Gen-2: installs the new bundle itself, on the realistic 22,336,224,256-byte AZ04 `/data` for SYSTEM ONE, keeping the user's SSH key, settings, state and track), the new release is not offered again, and the unsigned, wrong-key, edited-list, tampered-image and old-list-under-new-tag releases are refused without installing (11-12 refusal checks per gate); power cut and second boot clean. The AZ04 Engine stops before its UI in the sandbox (no OP-TEE), so its rendered screen, liveness, QML bytecode and safe-mode checks are reported as not covered (the documented exemption).

### 2.4 Final images and splash

- 16 `*-Update.img`, 4 installers, `RELEASE-TAG.txt` (`v5.4.0.4`), `SHA256SUMS.txt` (21 lines, `sha256sum -c` OK) and `.sig`: 23 files. One sha256 per Gen-1 group (SC5000 / SC5000M / PRIME GO; SC6000 / SC6000M; PRIME 4 / PRIME 2 / MIXSTREAM PRO).
- One unpack per Gen-1 group (JP07, JP13, JC11): `"verified": true`, `/etc/enginex/version.txt` `5.4.0.4`, `/etc/enginex/release-tag` `v5.4.0.4`, `libengine-ui-hook.so` equal to the committed `445f2497…`, `enginex-bootvid` present.
- Gen-2 (SC LIVE 4, PRIME 4+, PRIME 4 G2, SYSTEM ONE): header and payload sha256 OK, no manifest mismatch or unlisted file, version `5.4.0.4`, tag `v5.4.0.4`, `bin/enginex-bootvid` and the model's film clip in the UI pack (`gen2-960x600.mp4`, `az04-prime4g2.mp4`, portrait `az04-systemone.mp4`).
- Splash: the decoded firmware splashes of SC5000, SC6000 and PRIME 4, and the Gen-2 UI packs' `SplashScreen.png`, are byte-identical to `docs/assets/boot-splash-enginex.png` (SYSTEM ONE's `SplashScreen_portrait.png` to the portrait preview).

The startup film is in the build and the Gen-1 images carry the EngineX pre-Linux splash again, so the step-4 decode must show the EngineX lockup with `5.4.0.4`. The previews were rendered from the official SC5000 5.4.0 splash with the merged tree's tool, the same call `build-release.sh` makes: `splash_tool.py render --preset enginex-logo --version 5.4.0.4 --png docs/assets/boot-splash-enginex.png --portrait-png docs/assets/boot-splash-enginex-portrait.png` (sha256 `91d69b8e…f5ef` landscape, `0a8dd941…a044` portrait, digits checked at 400 %).

## 3. Release Artifacts SHA-256 (`v5.4.0.4`, 20 Artifacts + `RELEASE-TAG.txt`)

| File | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `021c7b2189452574343a90265481114249c2bc0142f5e167f625d44a2342973e` |
| `MIXSTREAMPROGO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `8662e6e49d980d0d1087e3f7ac72b05c962e7d89afb089b6bf9e614ff179b4a5` |
| `MIXSTREAMPROPLUS-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `1fcc53de97af471f8d758ff681a9a1e79457cfad49fe907e46e5d1ca2e5e9323` |
| `PRIME2-5.4.0.4-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `021c7b2189452574343a90265481114249c2bc0142f5e167f625d44a2342973e` |
| `PRIME4-5.4.0.4-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `021c7b2189452574343a90265481114249c2bc0142f5e167f625d44a2342973e` |
| `PRIME4G2-5.4.0.4-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `bbe3a7e7b7be4019c3adfe780531ff0a7912cd95d325f8f4afce78311150c999` |
| `PRIME4PLUS-5.4.0.4-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `0b74deae5681ee1b059ea9945b63c0ceec887a83d7789ed43c563d60a06e22c8` |
| `PRIMEGO-5.4.0.4-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `59855f33ac6971462dc534efbfcc99f6de61c810ff21083220342260193d434e` |
| `PRIMEGOPLUS-5.4.0.4-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `727be10300969d70473c96ca701df4bcc97786d2e9cf664e9611730ab8589c5b` |
| `SC5000-5.4.0.4-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `59855f33ac6971462dc534efbfcc99f6de61c810ff21083220342260193d434e` |
| `SC5000M-5.4.0.4-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `59855f33ac6971462dc534efbfcc99f6de61c810ff21083220342260193d434e` |
| `SC6000-5.4.0.4-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `3292d71d305520d64c14bc7cda1cc1d3e7676f1374e4e1700cef5d7c52337056` |
| `SC6000M-5.4.0.4-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `3292d71d305520d64c14bc7cda1cc1d3e7676f1374e4e1700cef5d7c52337056` |
| `SCLIVE2-5.4.0.4-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `516315a0cb0199b62aed25d1fe98e51a54167e845194e5b7f225205849150252` |
| `SCLIVE4-5.4.0.4-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `305954c0b7298f6ef0553e5752baaf9287e7f7699c4272ea4a018b04208a0080` |
| `SYSTEMONE-5.4.0.4-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `981025eeea8964c658cc051c19dede584d1e6ef1c8700f8603108ad79348e5e6` |
| `EngineX-Installer-5.4.0.4-linux-amd64.tar.gz` | `f7466f5587708da9831660b9d4a4751da4f40cb6dac1813f3898ad38163fb781` |
| `EngineX-Installer-5.4.0.4-macos-amd64.zip` | `76097eda16d85b593374d663e1a07f67e99276d2369cb62714e5344fa220621f` |
| `EngineX-Installer-5.4.0.4-macos-arm64.zip` | `b332a3063a453be1b82ce199c0691f590f50024e4b125195d0fbd59b10ae16c4` |
| `EngineX-Installer-5.4.0.4-windows-amd64.zip` | `18d46643e321d1ded35b0e7b0b57ec80c7708867ffec1c9e370f555b61f838fb` |
| `RELEASE-TAG.txt` | `4656b9952a4150289b8ee880cbd9896e50da8e305a2d654f5fa7afe3762c8bf6` |

`SHA256SUMS.txt` `52279f0dec6dfb9a84aedbd07c9bc6b7f4f04dd98dad2e75711699e4d22278e2`, `SHA256SUMS.txt.sig` `a76fb379746082f1a91f142dd4a2e1ac84a9e59a21ba3a9f034b4af23ec003d5`.

## 4. Physical verification scope

No deck run in this release; every change was proven in sandboxes, the real Engine and the five gates. Owed on real decks (the rows' own steps):

- Row 709 / 724 / 725 (SC LIVE 4, `#481` / `#475`): FX LED with `FX Off on Track Load`, 50-load loop per deck; Pad LED Brightness 100 / 60 / 20 % by eye.
- Row 720 (B2B): the local/remote USB tap loop on both JP07 decks and a restart.
- Row 722 (`#489`): SoundSwitch Quick Access with Lighting on.
- Rows 726 / 727 (Color FX): button-assigned Color FX against the Sweep FX knob; start right after a hand-back.
- Row 730 (startup film): 60 fps panel hand-over, hazard blink and live Engine transition on Gen-1, PRIME 4 and SYSTEM ONE (gap entry 57).
- Rows 736 / 737 (`#451` Gen-2): power cut during and right after an on-device update; failed update on a nearly full `/data`.
- Row 741 (`#451`): Detailed log on, download, the Engine stop and exit lines.
- Rows 742 / 743 (MIXSTREAM PRO): `DVS Deck 1 = Auto` with nothing on the input, the left platter scratches and lets go; VU Meter Mode `Channel`, each column follows its deck.
- Row 744 (rekordbox): a re-export that adds a playlist after Engine rebuilt the tree (gap entry 58).

## 5. Issues commented or closed

The replies (#489, #490, #491, #492, #475, #481, #451, #495 thanks and close, #493 and #496 status) are posted by the maintainer's lead after the published release was verified; they are not recorded here.

## 6. Build-host cleanup

- Lab baseline: `release-5.4.0.4/` holds the 3 Gen-1 gate images (JP07, JP13, JC11), the 4 Gen-2 baselines (SC LIVE 4, PRIME 4+, PRIME 4 G2, SYSTEM ONE), `SHA256SUMS.txt` and `SHA256SUMS.gen2.txt` (all verified). `release-5.4.0.3-r5/` was removed (its assets stay on its Release); `release-5.4.0.3/` stays with its `WHY-KEPT.txt` (the only copy of the original 5.4.0.3 build).
- Step 9 on the three ARM build hosts: build, gate, sandbox and scratch directories removed (nothing mounted under them; entries a running process used, and fresh `/tmp` entries, left alone); the firmware lab, the BeatGridX directories and the `hfsplusx` / `apfs-fuse` build caches kept; `go clean -cache -testcache`. Free space afterwards: 70 GB (63 % used), 111 GB (41 %) and 24 GB (73 %).

## 7. Re-release `v5.4.0.4-r2`

- **Published**: 2026-12-21 01:21:14 UTC on the maintainer's approval, <https://github.com/Cd1s/EngineX-OS/releases/tag/v5.4.0.4-r2>, titled "EngineX OS 5.4.0.4 r2", Latest; tag `v5.4.0.4-r2` = build commit `3ff234030b283d9935c0bc62ec7e424032ba1645`. Checked after the upload: 23 assets, every asset digest equal to `SHA256SUMS.txt` (and to the two signature files' own SHA-256); the downloaded `SHA256SUMS.txt`, `SHA256SUMS.txt.sig` and `RELEASE-TAG.txt` byte-identical to the build; `enginex-sign --verify --tag v5.4.0.4-r2` exit 0, and the same list under the tag `v5.4.0.5` refused (exit 1). `v5.4.0.4` (tag unchanged at `b0f3aa74d`): the same 23 file names replaced with `--clobber` (01:21-01:23 UTC), the same checks passed, a note at the top of its notes names the r2 build and the table lists the new SHA-256, and it is no longer Latest; `releases/latest` returns `v5.4.0.4-r2`. The docs (site, READMEs, manual, Mod Hub list, About screenshots) are merge `b6801ae77`, after the build commit.
- **Why**: on 2026-12-19 the maintainer ordered an urgent patch for the missing rekordbox hot cues, the #497 console notices and #494 SSH; the scope was then widened ("Get everything into r2 ... ship it only after everything has been handled"), and on 2026-12-20 the fixes for the maintainer's and users' new deck reports were added. Earlier r2 candidates (`6d15c16ec`, `92e66fb7b`, `af008e0c6`) were built and gated as baselines only, never published.
- **Release tag**: `v5.4.0.4-r2` (release-workflow section 0 "-rN": version, file names, `version.txt` and About stay `5.4.0.4`; a deck on `v5.4.0.4` sees `v5.4.0.4-r2` as newer, is not offered it again once installed, and still sees the next version).
- **Build commit**: `3ff234030b283d9935c0bc62ec7e424032ba1645` (`origin/release/5404-rpatch` when built, checked with `git ls-remote`), `git archive` into a fresh directory, `RELEASE_TAG=v5.4.0.4-r2` inside the remote build script right before `build-release.sh 5.4.0.4 … none …`, then `build-installer.sh` and `sign-release.sh`.
- **Rollback point**: `v5.4.0.4` as first built, `b0f3aa74dfb89c52f5df962d6f06ffe7da1b9af2`.
- **Not in r2**: #451 Beatport Stems on 64-bit (decided 2026-12-20; next update); 64-bit lane B (rekordbox extras on AZ04); Roll FX option A; the rekordbox late-delivery worker.

### 7.1 Scope

Every r2 change has its own line in section 1 (rows marked "r2:"), with the files, checklist rows and commits. In short: rekordbox on-demand wait back to 1500 ms (row 750) and the overview guard (769); #497 notices (746-747); #494 SSH (748-749); clean-state (751-753); #339 (754); #451 crash logs (755-757); 64-bit lanes A and C (758, 761-762); #503 / #463 (759-760); #333 DVS (702); boot film (763); #51 Pro DJ Link stop race (764); #506 LINE keep (765); #501 4-deck text (766); language follows the deck (767); rekordbox 5 tests and missing-file log (768); #502 PX on shared owners (770); deck header at every UI Scale (771); DJM-450 Mod and Mod scope / environment (772-774); About hides the access code and QR (775); #510 screen saver (776); #504 sidecar prune and device-tree read once (777-778); streamed overview shape and Track Gain reading (779); #508 folder import (780); #509 Beat FX Reverb level (781); official Mod archives reproducible again (285). Hook binaries: rebuilt from the merged source after every hook-source change; the shipped armhf `libengine-ui-hook.so` is `a7812246…` (both copies), byte-identical to a fresh build (overlay test) and to the #509 lane's own build; the AArch64 hook is unchanged by #509 (`dec54fcf…` from the merge base and from the head).

### 7.2 Verification

All on ARM build hosts. On the build commit's code (`3ff234030b283d9935c0bc62ec7e424032ba1645`; the only change after `53aafe09f` is #509 in `reverb_time.h`, its tests and docs):
- C and sandbox suites: rootfs overlay 64 PASS (hooks byte-identical); DSP smooth plain, ASan/UBSan and TSan; AZ04 hook; edisksd; rekordbox stage (native, armhf, ASan/UBSan); stems; boot safety; bootvid native and armhf; QML cache; Color FX; RT budget and callback native and armhf with selftests (0 misses); 5.4.0 fixtures; `test_stems_feature.c` against the three 32-bit 5.4.0 Engines; both bootstraps (SC LIVE 4 + PRIME 4+, AZ04); `test_reverb_time` armhf; `test_reverb_beatfx_sandbox.sh` (real JC11 5.4.0 Beat FX Reverb, 22 PASS); `test_fx_selector.sh` (all modes, armhf) on `033261567` (on the build commit the script's own link of `test_reverb_time` failed: #509 added `log10f` and the script had no `-lm`; `033261567` adds `-lm` to that test script only, no shipped file changes); overlap renders JP07 51 / JC11 66 rows bad=0 in four languages, 0 binding loops, 0 QML errors.
- Python and docs: full `test_ui_mod.py` 696 OK (2 skipped); `docs/mods/test_mods.py` 8 OK; checklist shape, docs labels (fix-record citations), docs audit, rename and renumber tests OK; `build_official_mods.py --check` passes in full (at `1b6984636`; `docs/mods` unchanged since).
- Go (unchanged since `53aafe09f`): gofmt empty, `go vet ./...` clean; race `pkg/analyzer` 440 PASS; race of `pkg/analyzer` and `pkg/webui` for TrackGain / Loudness / StreamOverview / Overview 182 PASS; full race `internal/cli` and `pkg/webui` ok (no failed test); full race `pkg/webui` again at `3ff234030b283d9935c0bc62ec7e424032ba1645` ok (1264 s). `TestStreamOverviewGatewayScope` fails only when a process named `OfflineAnalyzer` (a real-Engine sandbox) runs on the same host: the test does not stub the analyser scan and the decode then waits 15 s + 3 s, past its 5 s deadline; older than r2 (`8c4a24265`), test-only, fix owed.
- Real-Engine probes on earlier heads of the same code: QR about-reveal JP07 35 / 35 and screen saver JP07 at 90 % and 110 % (`a70ffefa2`); #508 folder repro JC11 630 rows in 2.17 s (`53aafe09f`).

Build (2026-12-20, 21:12-21:36Z, on an ARM build host): `build-release.sh` exit 0 in 1399 s, then `build-installer.sh` and `sign-release.sh`; `check-release-manifest.sh` and `sha256sum -c` 0 failures (16 `*-Update.img` + 4 installers + `RELEASE-TAG.txt`, which reads `v5.4.0.4-r2`); the signature verifies with the built-in public key under the tag `v5.4.0.4-r2`. One SHA-256 per Gen-1 group. Step 4: JP07, JP13 and JC11 unpack with `"verified": true`; in each `rootfs.ext2`, `/etc/enginex/version.txt` is `5.4.0.4`, `/etc/enginex/release-tag` is `v5.4.0.4-r2`, and the armhf hook `/usr/local/lib/enginex/libengine-ui-hook.so` is `a7812246…`. Splash: the SC5000, SC6000 and PRIME 4 decodes and the SC LIVE 4, PRIME 4+ and PRIME 4 G2 `img/SplashScreen.png` are one image (`91d69b8e…`, upright, `5.4.0.4` bottom right); SYSTEM ONE's portrait splash is `0a8dd941…`. Gen-2: the four gate models' bundles read version `5.4.0.4` and tag `v5.4.0.4-r2`. `SHA256SUMS.txt` is `adf51390c7cea0a2917cf1e605665d8375c337a80c072383f3e64718ebffcee8`, `SHA256SUMS.txt.sig` is `a48dfcc053bb63158ea4e88aee4d36c1b3d1b83d0abd6475e561de8b5215a5cd`.


### 7.3 Upgrade gates (`v5.4.0.4` → `v5.4.0.4-r2`)

Old images: the lab's `release-5.4.0.4` (the published 5.4.0.4 build); `GATE_RELEASE_TAG=v5.4.0.4-r2`, `GATE_DEEMIXD_LAZY=1`; the 64-bit gates reach the Engine's UI (lane A).

| Gate | Exit | PASS | FAIL | WARN | Patches / DSP | Refusals | Time |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SC5000 JP07 | 0 | 217 | 0 | 0 | 23 / 21 | 5 / 5 | 347 s |
| SC6000 JP13 | 0 | 217 | 0 | 0 | 23 / 21 | 5 / 5 | 351 s |
| PRIME 4 JC11 | 0 | 217 | 0 | 0 | 30 / 21 | 5 / 5 | 442 s |
| SC LIVE 4 JP21 | 0 | 203 | 0 | 0 | 35 / 21 | 5 / 5 | 461 s |
| SYSTEM ONE RMZ2 | 0 | 200 | 0 | 0 | 27 / 21 | 5 / 5 | 402 s |
| PRIME 4 G2 JP24 | 0 | 200 | 0 | 0 | 27 / 21 | 5 / 5 | 687 s |

Every gate: `systemd-analyze verify` clean; 5.4.0.4 is offered `v5.4.0.4-r2` and installs it; the installed r2 is not offered again; unsigned, bad-signature, edited-list, tampered-image and old-list-under-new-tag releases are refused and the signed next version is offered after them; power cut and second boot clean.

### 7.4 Artifacts SHA-256 (`v5.4.0.4-r2`, 20 artifacts + `RELEASE-TAG.txt`)

| Artifact | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `6a5453c029187b53f1b6008b24ea26a3206c7829911e7cbb218d003776122454` |
| `PRIME2-5.4.0.4-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `6a5453c029187b53f1b6008b24ea26a3206c7829911e7cbb218d003776122454` |
| `PRIME4-5.4.0.4-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `6a5453c029187b53f1b6008b24ea26a3206c7829911e7cbb218d003776122454` |
| `PRIMEGO-5.4.0.4-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `dd1d9c8abe37858dcd767ae79e87bbfd76972966f7f9c3869adfa34a6d948b50` |
| `SC5000-5.4.0.4-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `dd1d9c8abe37858dcd767ae79e87bbfd76972966f7f9c3869adfa34a6d948b50` |
| `SC5000M-5.4.0.4-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `dd1d9c8abe37858dcd767ae79e87bbfd76972966f7f9c3869adfa34a6d948b50` |
| `SC6000-5.4.0.4-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `069fbaca74117387b02d764124c05e8e2b01c2f11e2ad53c12bd2aeb19ad6f61` |
| `SC6000M-5.4.0.4-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `069fbaca74117387b02d764124c05e8e2b01c2f11e2ad53c12bd2aeb19ad6f61` |
| `MIXSTREAMPROGO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `9bfea6531f9f949dd0784b85f1765757fea3f07f6e480bc2d76088800b2131c7` |
| `MIXSTREAMPROPLUS-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `a23e46d69a47ca2c031b92b22c2b1420cfd57e81280f7d3987dbfd512c49a8e3` |
| `PRIME4G2-5.4.0.4-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `97d024f8100a155f948b4709bf15f64da42875ce3583d8a5df9e70a728c90808` |
| `PRIME4PLUS-5.4.0.4-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `5a7930fa8abba2a9dc53983de5710e257ee52d951f764e3d345069af4a233ca7` |
| `PRIMEGOPLUS-5.4.0.4-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `a8264c6856908f66f12954347ae7c578f472a7cf7c14489b940cf6a866959757` |
| `SCLIVE2-5.4.0.4-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `f710c2c53f5cbb6d7cb425e5514a512f0939ecd9d83110a7cf9b215341dadc83` |
| `SCLIVE4-5.4.0.4-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `50d2b58ac5de27dc6301accf2c3c2c7fb16fc65c4db8bf59f33aaa125c7fc8b6` |
| `SYSTEMONE-5.4.0.4-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `f4cf087d4e6c3ade8c99327614d64d08b323c74ca393ad852b42b994af245cb6` |
| `EngineX-Installer-5.4.0.4-linux-amd64.tar.gz` | `ab3380099983dcd97dcf3110aac58e2936cbb89259e329121390cfdb9d72eec9` |
| `EngineX-Installer-5.4.0.4-macos-amd64.zip` | `3e1133eef4fe55257edbddb63379c6b4c4102153f63899404a362a4cdb721d4e` |
| `EngineX-Installer-5.4.0.4-macos-arm64.zip` | `db134d686df5955f9f68adcfbd3eeb52f4d585842b5fb7585555d12c08648abc` |
| `EngineX-Installer-5.4.0.4-windows-amd64.zip` | `bce56f63267ba1a21001911f89eb3e9c2869ca097c72508427bed253116ae96c` |
| `RELEASE-TAG.txt` | `9ca43a10e4a38509d338477d8e6f637fecac30acff7f34d11a7c62696ebe3319` |

### 7.5 Real-deck impact

No deck run before publication. Owed, each row's own deck step: 750 / 769 (rekordbox stick: hot cues and overview on the first load), 748 / 749 (SSH password; one host-key warning on Gen-2), 752 (Gen-2 Factory Reset), 754 (Bluetooth X), 755-757 (crash log after a SEGV and a power cut), 702 (DVS on PRIME 4 / 4+ turntables), 763 (boot film), 765 (LINE switch), 766 / 771 (deck header and 4-deck text at 110 %), 767 (language switch), 770 (six PX modes on JP21), 772-774 (DJM-450 with a stick inserted), 775 (About reveal), 776 (screen saver at 90 %), 779 (loud streamed track), 780 (folder after a cold boot), 781 (Reverb held at 100 %).

### 7.6 Regression checklist walk

Rows 285, 702 and 746-781 walked on the code of the build commit; every named automated test passed (section 7.2), with one expected skip (`TestRedactionPreChecksChangeNothingOnARealJournal_451` needs `ENGINEX_LOG_FIXTURE`, as row 756 says). Rows 772-774 (DJM-450 Mod, Mod scope and environment): race of `pkg/mods`, `docs/mods/src/usb-4ch-mixer` and `docs/mods/src/helper` ok at `d4c212fea`, and that code is unchanged up to the build commit; row 285: `build_official_mods.py --check` and `docs/mods/test_mods.py` at `1b6984636` (`docs/mods` and `tools/mods` unchanged since) plus the start smoke of every Mod with a helper on SC LIVE 4 and SYSTEM ONE; rows 775 and 776: the real-Engine probes at `a70ffefa2` (QR 35 / 35, screen saver at 90 % and 110 %), on the same pack code; rows 777-779 by the Go races above; row 780 by `test_ui_mod.py` and the JC11 folder repro; row 781 by `test_reverb_time`, `test_stems_feature.c` and the Beat FX sandbox on the build commit's code. Rows whose own sandbox runs were the lanes' (751 stems route check, 752 reset sandbox, 754 jog / LED sandboxes, 755-757 crash-log and log-copy sandboxes, 759 / 760 / 765 / 767 doc-shots probes, 763 boot-view probe) passed in the lanes and their reviews and were not rerun on the final tree. Every `[NO AUTOMATED TEST]` deck step is owed (7.5). The rest of the checklist is covered by the full suites above and the six gates. No existing row or test was removed or weakened; one test was changed as a fix of a racy test (`TestTrackGainBackfillWaitsForTheDecksAndCanBeStopped`, reviewed).

### 7.7 Issues

Replied on 2026-12-21 (01:25-01:26 UTC) after publication, each reply naming `v5.4.0.4-r2` and how to update:
- Fixed in r2 and closed: #501 (4-deck text), #502 (PX on SC LIVE 4), #503 (tap to preview), #506 (DVS on the all-in-ones and the LINE switch), #508 (folders in Standard), #510 (screen saver), #497 (notices; the reporter had confirmed the switch works), #494 (SSH password on first-generation units).
- Already closed when the fix reached `main`, reply only: #339 (Bluetooth X), #463 (EQ/Stems badges switch), #333 (DVS).
- Kept open: #509 (part 2, the Reverb crackle, is fixed in r2; part 1, choosing the Beat FX list, is for the next update) and #451 (crash logs are in r2; Beatport Stems waits for the log asked for on 2026-12-20).
- Not commented: #504 (r2 only prunes old readings; the request, readings on the library drive, is for the next update) and #51 (the maintainer's own feature issue; r2 has only the Pro DJ Link stop-race fix).

## 8. Re-release `v5.4.0.4-r3`

- **Published**: 2026-12-21 18:31:47 UTC on the maintainer's approval, <https://github.com/Cd1s/EngineX-OS/releases/tag/v5.4.0.4-r3>, titled "EngineX OS 5.4.0.4 r3", Latest; tag `v5.4.0.4-r3` = build commit `ead23b119b5588d875d3c1591b333c10b878e51c`. Checked after the upload: 23 assets, every asset digest equal to `SHA256SUMS.txt` (and to the two signature files' own SHA-256); the downloaded `SHA256SUMS.txt`, `SHA256SUMS.txt.sig` and `RELEASE-TAG.txt` byte-identical to the build; `enginex-sign --verify --tag v5.4.0.4-r3` exit 0, and the same list under the tag `v5.4.0.5` refused (exit 1). `v5.4.0.4` (tag unchanged, `b0f3aa74d`) got the same 23 files with `--clobber` (same checks, all equal), a note at the top of its notes and is not Latest; `v5.4.0.4-r2` is unchanged. `releases/latest` = `v5.4.0.4-r3`; the 20 README download links answer 200.
- **Why**: the maintainer approved r3 on 2026-12-21 (about 15:05 UTC) to ship the fixes that followed r2: #502 (r2's PX effects were silent on SC LIVE 4), #512, #451 part 2 / #513, #500, #509 part 1, #504, #505, #507, perf wave 2, the Deck language live switch and #516.
- **Release tag**: `v5.4.0.4-r3` (release-workflow section 0 "-rN": version, file names, `version.txt` and About stay `5.4.0.4`; a deck on `v5.4.0.4` or `v5.4.0.4-r2` sees `v5.4.0.4-r3` as newer, is not offered it again once installed, and still sees the next version).
- **Build commit**: `ead23b119b5588d875d3c1591b333c10b878e51c` (`origin/release/5404-r3` when built, checked with `git ls-remote`), `git archive` into a fresh directory, `RELEASE_TAG=v5.4.0.4-r3` inside the remote build script right before `build-release.sh 5.4.0.4 … none …`, then `build-installer.sh` and `sign-release.sh`.
- **Rollback point**: `v5.4.0.4-r2`, build commit `3ff234030b283d9935c0bc62ec7e424032ba1645` (its Release and tag are unchanged).
- **Not in r3**: #511 / #493 (no license bypass, decision 115; the parked Output EQ patch was not applied); #451 part 1 (Beatport Stems on 64-bit, the reporter's new log is still being analysed); PR #357.

### 8.1 Scope

Every r3 change has its own line in section 1 (rows marked "r3:"), with the files, checklist rows and commits: #502 PX bands (row 782), #512 Windows rekordbox NFS (783), #451 part 2 / #513 stock Stems on Official (784), #500 Mixstream Touch FX (785), #509 part 1 Beat FX list (786), #504 loudness on the drive (787), #505 Traktor ID3 import (788), #507 Stems quality and the re-analyse wait (789-790), perf wave 2 (791-793, the armhf hook rebuilt in `00c0d2242`), the Deck language live switch (`ff1d70bd8`), #516 installer re-prompt (794).

### 8.2 Verification

All on ARM build hosts, on the build commit's code (`ead23b119`; local main's verified 28 commits, `0393cfca0` #516 and its checklist row):
- Go: gofmt empty, `go vet ./...` clean; the full race run 70 packages ok, one failure `pkg/bridge::TestMountLeavesWhatDoesNotFitToTheJob` (`next_test.go:837`, the load-dependent flake already listed after r2): alone 10 of 10 on the r2 base `b5e1cf5ac` and 10 of 10 on the build commit, interleaved, plus 3 of 3 right after the run; `pkg/bridge` has no change between the two. A second full `pkg/webui` race run on another host: ok, no failed test. `cmd/enginex-installer` race with `-v`: 298 PASS (#516; fail-before of its new test on `c8ca7b4b5`).
- Python: `test_ui_mod.py` 724 OK (2 skipped); `unittest discover -s tools/az01-packer` 1437 OK (11 skipped), no failure; `tools/stems` OK; `tools/ui-mod` discover OK; checklist shape, docs labels and docs audit OK with row 794.
- C and sandbox suites: rootfs overlay (both 32-bit hooks byte-identical to fresh builds); DSP smooth plain, ASan/UBSan and TSan; AZ04 hook on both stock AZ04 Engines; edisksd (`--mounts`, `--media-ro`); rekordbox stage (native, armhf); boot safety; bootvid and QML cache native and armhf; Color FX armhf and aarch64; RT budget and callback native and armhf with selftests; 5.4.0 fixtures; `test_stems_feature.c` against the three 32-bit 5.4.0 Engines; both bootstraps (SC LIVE 4 with the PRIME 4+ rootfs, AZ04); `test_gen2_img`; Gen-2 SSH host key (SC LIVE 4, SYSTEM ONE) and Gen-1 SSH password sandboxes; gate guards; hook feature coverage; board lists; DVS RT, decoder and daemon IPC (no daemon left); boot animation and splash tools; r3's own: `test_mixstream_hook.c` armhf on the 5.4.0 Gen-1 and SC LIVE 4 Engines, `test_hook_features.c` armhf, `test_rest_hidden_waveforms.c` armhf and aarch64, `test_link_socket.c` ASan/UBSan, `test_fx_selector.sh` (all modes, incl. `test_px_phase_bands.c` armhf).
- Gate probe fix after the build (test-only, never shipped): the first gate run failed one check on JP21 and JP24, "new: real Engine screenshot captured". r3's still screen draws no frame of its own (hidden spinners and the hidden BusyIndicator no longer animate, rows 791-792), so the probe's next step, a whole-tree walk of about 23 s, ran before the frame that serves its `grabToImage`, and the screenshot came one walk after the gate's look at 90 s (r3 105-107 s; the r2 code on the same host 87 s; `report()` itself at 59 s on r3 and 61 s on r2, with the screen-rest switch on or off). Stock 5.4.0 and the packs never call `grabToImage`. `ea0049094` makes the probe hold its next step until its grab is saved (up to 10 ticks), with a regression test that fails on the previous probe; the gate's checks are unchanged. All six gates were then run again on the unchanged images.

Build (2026-12-21 15:32-15:44 UTC, 693 s, exit 0): `IMAGES_OK`, `INSTALLERS_OK`, `SIGN_VERIFY_OK`, `sha256sum -c` all OK, 21 manifest lines, `RELEASE-TAG.txt` = `v5.4.0.4-r3`; `SHA256SUMS.txt` `595f5f9f2a9fd13c2b15e9d4599d7c7b8982c6971ec9cf8af64c456195ca5a65`, `SHA256SUMS.txt.sig` `b4e60cfee488de8401a83004d767e9f4e037de9b415ebb45835190a47d7e41bd`. GitHub's `lkl/linux.git` stalled from the build host during the first attempt (an idle connection, no bytes for 8 minutes), so the pinned LKL commit `d0f76a77e8c2ca68bd7d96190b8da09040eab072` (`build_lklfuse.sh` `LKL_REF`) was fetched on another ARM build host, its `.git` copied over with a sha256 check, checked out clean and placed at `prototypes/hfs-lkl/.build/src/lkl-linux` in the fresh archive tree, the prefetched-source path `build-release.sh` supports; everything else, `lklfuse` included, was built from source as usual (`prototypes/hfs-lkl` is unchanged since r2).
Image checks: JP07 / JP13 / JC11 unpack `"verified": true`, `version.txt` 5.4.0.4, release tag `v5.4.0.4-r3`, shipped armhf hook = committed `7cad98a08c2fec3c62591d485ed114ede3c694b01dc32e107d509b5018299bb8`, bootvid present; one sha256 per Gen-1 group; Gen-2 SC LIVE 4 / PRIME 4+ / PRIME 4 G2 / SYSTEM ONE: header, payload sha256, version, tag, bootvid, opening clip; the armhf bundles carry the committed hook and the AZ04 bundles the hook a fresh native build of the same tree gives (`116ac0397c3fb33b4830b160f4f7db2accf0b6205dfafbd21d3a2c9b88bd4637`); splash decodes of SC5000, SC6000, PRIME4 and the Gen-2 `SplashScreen.png` = `91d69b8e…` (= `docs/assets/boot-splash-enginex.png`), SYSTEM ONE portrait `0a8dd941…`, upright, `5.4.0.4`.

### 8.3 Upgrade gates (`v5.4.0.4` r2 images → `v5.4.0.4-r3`)

Old images: the lab's `release-5.4.0.4` (the r2 build, equal to the public `v5.4.0.4` and `v5.4.0.4-r2` assets); `GATE_RELEASE_TAG=v5.4.0.4-r3`, `GATE_DEEMIXD_LAZY=1`. New images: the build's, unchanged. Gate tree: a fresh `git archive` of `ea0049094` (the build commit's tree plus the r3 docs and the gate probe fix of 8.2; no shipped file differs). The first run on the build commit's own tree (2026-12-21 15:45-16:32 UTC) had 0 FAIL on JP07, JP13, JC11 and RMZ2 with the same counts, and one FAIL each on JP21 and JP24, the probe's screenshot timing (8.2).

| Gate | Exit | PASS | FAIL | WARN | Patches / DSP | Refusals | Time |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SC LIVE 4 JP21 | 0 | 203 | 0 | 0 | 35 / 21 | 5 / 5 | 450 s |
| PRIME 4 G2 JP24 | 0 | 200 | 0 | 0 | 27 / 21 | 5 / 5 | 471 s |
| SC5000 JP07 | 0 | 217 | 0 | 0 | 23 / 21 | 5 / 5 | 353 s |
| SC6000 JP13 | 0 | 217 | 0 | 0 | 23 / 21 | 5 / 5 | 349 s |
| PRIME 4 JC11 | 0 | 217 | 0 | 0 | 30 / 21 | 5 / 5 | 442 s |
| SYSTEM ONE RMZ2 | 0 | 200 | 0 | 0 | 27 / 21 | 5 / 5 | 401 s |

Every gate: `systemd-analyze verify` clean; the r2 image is offered `v5.4.0.4-r3` and installs it; the installed r3 is not offered again; unsigned, bad-signature, edited-list, tampered-image and old-list-under-new-tag releases are refused and the signed next version is offered after them; power cut and second boot clean.

### 8.4 Artifacts SHA-256 (`v5.4.0.4-r3`, 20 artifacts + `RELEASE-TAG.txt`)

| Artifact | SHA-256 |
| --- | --- |
| `MIXSTREAMPRO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img` | `a96aedae0729a4a3b0ff457cc354a97932b7e92f27e65753a27b1053970f6afe` |
| `PRIME2-5.4.0.4-EngineX-OS-Denon-PRIME-2-JC16-Update.img` | `a96aedae0729a4a3b0ff457cc354a97932b7e92f27e65753a27b1053970f6afe` |
| `PRIME4-5.4.0.4-EngineX-OS-Denon-PRIME-4-JC11-Update.img` | `a96aedae0729a4a3b0ff457cc354a97932b7e92f27e65753a27b1053970f6afe` |
| `PRIMEGO-5.4.0.4-EngineX-OS-Denon-PRIME-GO-JP11-Update.img` | `00df7c52675b15c7e05f53c39a10af7244d998eea29a12cf41ebc50606335b66` |
| `SC5000-5.4.0.4-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img` | `00df7c52675b15c7e05f53c39a10af7244d998eea29a12cf41ebc50606335b66` |
| `SC5000M-5.4.0.4-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img` | `00df7c52675b15c7e05f53c39a10af7244d998eea29a12cf41ebc50606335b66` |
| `SC6000-5.4.0.4-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img` | `0d106c54274481ec3351e32e9aaab31ef6388cfa1351f81cc69a3f0933240c65` |
| `SC6000M-5.4.0.4-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img` | `0d106c54274481ec3351e32e9aaab31ef6388cfa1351f81cc69a3f0933240c65` |
| `MIXSTREAMPROGO-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img` | `1cc777b0e4b34b4c97ac6c75a4d9fce0afcee3c14c71073bc3e3c4bcbe234969` |
| `MIXSTREAMPROPLUS-5.4.0.4-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img` | `ad54c46a9b531e54ce14b42a86f50da2e1b40cc44b94400d2a89279ce1bca64f` |
| `PRIME4G2-5.4.0.4-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img` | `af1fbabde4836b46744bf77fe322f5e0aa140f0f8f29313b121323879be160ba` |
| `PRIME4PLUS-5.4.0.4-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img` | `bf4a6d02ec581cb23cd23b72f4d845f2a0fb7cb0b922b5e0a3e16ac135ff47fa` |
| `PRIMEGOPLUS-5.4.0.4-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img` | `395d945ae7b11849174711de167f3f38569c157ace3b81397aa5853296a817a9` |
| `SCLIVE2-5.4.0.4-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img` | `a54e1e05d218684eec202638f71a29970de8aecf1566c86f7a12b4586053d01b` |
| `SCLIVE4-5.4.0.4-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img` | `48eded0f75555745f92255141f8cda70507747c7bb92555337a77f6633315702` |
| `SYSTEMONE-5.4.0.4-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img` | `9ec2bb5f33f049f80331891fbe9ff21b6746929d71845c31f58517935e006607` |
| `EngineX-Installer-5.4.0.4-linux-amd64.tar.gz` | `7d998239c3e791681d81d3e5bea08709a8a2b5569da83a1240b5d36298ad1b6d` |
| `EngineX-Installer-5.4.0.4-macos-amd64.zip` | `9b6fffdf3879f43628f057101dbe751796c513935dd3dfcebc7b331252e96ab5` |
| `EngineX-Installer-5.4.0.4-macos-arm64.zip` | `aa64f021c8d18fc92192b1b968d1814c7fed9e1778a6453a602f19e2e157a893` |
| `EngineX-Installer-5.4.0.4-windows-amd64.zip` | `e8d2755881f4253eec0dead02082a17fc2ecfe2ebaf02dfcee9af5441e9e6c57` |
| `RELEASE-TAG.txt` | `c112558a741641e20371dd27c3706b2b872f91136f154453d8c6be3a7105f7cb` |

### 8.5 Real-deck impact and regression checklist walk

No deck run before publication. Owed, each row's own deck step: 782 (every PX effect heard on a SC LIVE 4 / PRIME GO with Wet/Dry up), 783 (gap 69: a Windows PC with rekordbox 7.3.0 and tracks on `C:` and another drive), 784 (gap 70: a stock streaming row and a real TIDAL row on a deck that renders Stems itself), 785 (gap 71: the 10 Touch FX on Mixstream Pro Go / Pro+), 786 (gap 72: hidden Beat FX skipped by FX SELECT and the touch list), 787 (a second deck takes the card's readings), 788 (a Traktor-prepared MP3 imported and loaded), 789-790 (gaps 75-76: a real `htdemucs_ft` render; Analyze Again on a large library), 791-793 (gaps 77-79: spinners, the resting screen and Control Center pages on a deck's GPU), 794 (a first Gen-2 install with an extra Enter).

Regression checklist walk on the build commit's code, rows 782-794 (the rows added since r2) plus every automated row through the full suites and the six gates:
- 782: `test_px_phase_bands.c` armhf inside `test_fx_selector.sh` (all modes, exit 0), `test_flanger_scope.c` in the same script; the lane's real-Engine JP21 panel sandbox was not rerun.
- 783, 787, 788, 789, 794: the named Go tests are in packages that passed the full race run (`pkg/prolink`, `pkg/webui` twice, `pkg/analyzer`, `pkg/traktor`, `pkg/offsetengine`, `pkg/enginedb`, `internal/stems`, `internal/stemsproc`, `cmd/enginex-relay`, `cmd/enginex-installer`); 794 also alone with `-v` (`TestConfirmStockBaseRepromptsBlankAndSeparatesErrors`, `TestStockBaseOK`, `TestFirstInstallStopsOnAStockBaseBelow540`) and its fail-before on `c8ca7b4b5`.
- 784, 786, 791, 792, 793: `test_ui_mod.py` 724 OK (`PrimeGoSwipeStemsTest`, `BeatFxHideTest`, `HiddenSpinnersRestTest`, `PerfWave2RestHiddenTest`, `PerfWave2LazyControlCenterRowsTest`), the `pkg/webui` tests, and `test_rest_hidden_waveforms.c` armhf and aarch64.
- 785: `test_hook_features.c` armhf, `test_mixstream_hook.c` armhf against the 5.4.0 Gen-1 and SC LIVE 4 Engines, `test_stems_feature.c` against the three 32-bit Engines, RT budget and callback native and armhf with selftests; the lane's real-Engine NH10 / NH08S Touch FX probes were not rerun.
- 789-790: `tools/stems` (numpy) OK, `test_stems_deck_list_qml.py` and `test_stems_prepare507_qml.py` in the `tools/az01-packer` discover (1437 OK).
- Rows whose own sandbox runs were the lanes' (782 JP21 panel, 785 Touch FX picker, 786 `fx-led-sandbox.sh`, 792-793 real-Engine rest and Control Center probes) passed in the lanes and their reviews and were not rerun on the final tree. No existing row or test was removed or weakened; one test was added for the gate probe (`test_gate_probe_waits_for_its_screenshot_grab_before_the_next_step`).

### 8.6 Issues

Commented after publication (2026-12-21): #502, #512, #500, #509, #504, #505 and #507 closed as done; #513 left open until the reporter confirms Stems on a Mixstream Pro Go; #516 (already closed) told the installer now asks again.

## Appendix A. Regression checklist walk, per row

Evidence: Go packages (`go test -race`), Python suites, C tests (own build lines), shell tests, the five upgrade gates and the real-Engine renders, all on the final tree. PASS\* = passed, and the row also names a sandbox script not rerun on the final tree (named in Notes).

| Row | Status | Evidence in this run (final tree) | Notes |
| --- | --- | --- | --- |
| 1 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 2 | PASS | go:pkg/webui, py:test_ui_mod.py, test_shadow_master.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 3 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 4 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 5 | PASS* | py:test_ui_mod.py | doc-shots.sh probe: real-Engine render, not rerun on the final tree |
| 6 | PASS | test_az04_hook.c, test_stems_feature.c, test_rootfs_overlay.sh, go:pkg/providers, go:pkg/webui | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 7 | PASS | test_stems_feature.c, release-gate.sh (5 gates), test_rootfs_overlay.sh | gate (5.4.0.4) |
| 8 | PASS | build.sh, test_rootfs_overlay.sh | - |
| 9 | PASS | py:test_ui_mod.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 10 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 11 | PASS | py:test_ui_mod.py, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 12 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 13 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 14 | PASS | go:pkg/enginedb, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 15 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 16 | PASS | go:pkg/webui, py:test_ui_mod.py, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 17 | PASS | py:test_rootfs_audit.py, release-gate.sh (5 gates) | gate (5.4.0.4) |
| 18 | PASS* | py:test_data_bundle.py, py:test_az01_packer.py, release-gate.sh (5 gates), go:pkg/webui | gate (5.4.0.4); test_gen2_systemd_activate.sh: needs a real systemd container (podman --systemd); not run |
| 19 | PASS | py:test_ui_mod.py, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 20 | PASS | py:test_ui_mod.py, release-gate.sh (5 gates) | gate (5.4.0.4) |
| 21 | PASS* | go:pkg/webui, py:test_ui_mod.py, release-gate.sh (5 gates) | gate (5.4.0.4); doc-shots.sh probe: real-Engine render, not rerun on the final tree |
| 22 | PASS | py:test_ui_mod.py, test_az04_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 23 | PASS* | test_dsp_smooth.c, test_flanger_scope.c, test_pioneer_selector.c, release-workflow step 2 suites (all run on the final tree) | test_fx_selector_native.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree; validate_fx_selector.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; stale test name(s), gone before 5.4.0.4 (not removed by this release): test_master_golden.c |
| 24 | PASS* | test_mixstream_hook.c, test_sclive_aux.c, test_sclive4_bootstrap.sh, release-workflow step 2 suites (all run on the final tree) | mixstream-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; sclive-aux-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 25 | PASS | py:test_data_bundle.py, test_az04_hook.c, test_stems_feature.c, test_sclive4_bootstrap.sh, go:cmd/enginex-installer, release-workflow step 2 suites (all run on the final tree) | - |
| 26 | PASS | test_edisksd_hook.c, release-gate.sh (5 gates), test_rootfs_overlay.sh, go:pkg/rekordbox, go:pkg/enginedb, go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | gate (5.4.0.4) |
| 27 | PASS | go:pkg/mods, py:test_mods.py, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 28 | PASS* | py:test_fx_ms_ui.py, test_fx_ms.c, test_ms_lazy.c, test_ms_master_hook.c, test_px_off_golden.c, go:pkg/webui | test_fx_selector.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; stale test name(s), gone before 5.4.0.4 (not removed by this release): test_master_golden.c |
| 29 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 30 | PASS | py:test_ui_mod.py, test_az04_hook.c, test_stems_feature.c | gate (5.4.0.4) |
| 31 | PASS* | py:test_data_bundle.py, py:test_ui_mod.py, py:test_az01_packer.py, test_rootfs_overlay.sh, go:internal/cli, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | test_gen2_systemd_activate.sh: needs a real systemd container (podman --systemd); not run; test_timesync_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 32 | PASS | go:internal/testlibrary, py:test_ui_mod.py, release-gate.sh (5 gates), test_rootfs_overlay.sh, go:internal/testfixture | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 33 | PASS | py:test_ui_mod.py, test_boot_safety.sh, test_rootfs_overlay.sh, go:pkg/webui | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 34 | PASS | go:internal/audioheader, go:pkg/compat, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue178MP3OffsetClassesAndExistingLibraryResync |
| 35 | PASS | py:test_ui_mod.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 36 | PASS | test_stems_feature.c, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 37 | PASS* | go:pkg/mods, py:test_mods.py | + deck step (recorded when the row shipped; not repeated in this release); start.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_mods_chroot.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 38 | PASS | py:test_ui_mod.py, test_az04_hook.c, test_stems_feature.c, test_sclive4_bootstrap.sh | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 39 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 40 | PASS | py:test_fx_ms_ui.py, py:test_ui_mod.py, test_ms_master_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 41 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 42 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 43 | PASS* | go:pkg/mods, go:pkg/webui, py:test_ui_mod.py, go:docs/mods/src/dmx-studio | + deck step (recorded when the row shipped; not repeated in this release); test_mods_chroot.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 44 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 45 | PASS | go:pkg/webui, test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 46 | PASS | py:test_ui_mod.py, go:pkg/bridge, go:pkg/webui, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestHasPopulatedLibrary, TestLibraryStatusEndpointAndSkeletonRejection |
| 47 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 48 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 49 | PASS | release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestLargeLibraryGetsItsCuesLoopsAndGridOnTheNextMount, TestLargeLibraryResumesAndHealsAnOldStamp, TestLargeMountIncrementalSyncAddsNewTracksAndPlaylists_GL011 |
| 50 | PASS | py:test_ui_mod.py, release-gate.sh (5 gates), py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 51 | PASS | go:pkg/broadcast, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 52 | PASS | go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | - |
| 53 | PASS | go:pkg/webui, go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | - |
| 54 | PASS | go:pkg/prolink, go:pkg/webui, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 55 | PASS | go:pkg/webui, py:test_ui_mod.py | gate (5.4.0.4) |
| 56 | PASS | go:pkg/providers, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 57 | PASS | go:cmd/enginex-installer, go:pkg/webui, test_sclive4_bootstrap.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 58 | PASS | py:test_splash_tool.py, py:tools/splash, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 59 | PASS | go:pkg/deemixclient, release-workflow step 2 suites (all run on the final tree) | - |
| 60 | PASS | go:internal/stems, release-workflow step 2 suites (all run on the final tree) | - |
| 61 | PASS | go:internal/stems, go:cmd/enginex-relay, release-workflow step 2 suites (all run on the final tree) | - |
| 62 | PASS | go:internal/stems, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | - |
| 63 | PASS | py:test_worker.py, py:tools/stems, release-workflow step 2 suites (all run on the final tree) | - |
| 64 | PASS | go:pkg/providers, release-workflow step 2 suites (all run on the final tree) | - |
| 65 | PASS | go:pkg/providers, release-workflow step 2 suites (all run on the final tree) | - |
| 66 | PASS | go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | - |
| 67 | PASS | go:internal/stems, go:pkg/webui, py:test_worker.py, release-workflow step 2 suites (all run on the final tree) | - |
| 68 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 69 | PASS | py:test_ui_mod.py, test_stems_feature.c, release-gate.sh (5 gates) | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 70 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 71 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 72 | PASS | go:pkg/enginedb, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 73 | PASS | go:pkg/enginedb, go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | - |
| 74 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | - |
| 75 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 76 | PASS | go:pkg/webui, go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 77 | PASS | go:pkg/webui, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 78 | PASS | go:pkg/webui, go:cmd/enginex-installer, release-workflow step 2 suites (all run on the final tree) | - |
| 79 | PASS | go:pkg/webui, py:test_data_bundle.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 80 | PASS | go:pkg/webui, go:pkg/prolink, release-workflow step 2 suites (all run on the final tree) | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 81 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 82 | PASS | go:pkg/dbhealer, release-workflow step 2 suites (all run on the final tree) | - |
| 83 | PASS | test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 84 | PASS | py:test_data_bundle.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 85 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 86 | PASS | py:test_data_bundle.py, test_gen2_img.c | gate (5.4.0.4) |
| 87 | PASS | go:cmd/enginex-installer | + deck step (recorded when the row shipped; not repeated in this release) |
| 88 | PASS | py:test_data_bundle.py, go:cmd/enginex-installer | + deck step (recorded when the row shipped; not repeated in this release) |
| 89 | PASS | py:test_data_bundle.py, test_sclive4_bootstrap.sh | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 90 | PASS | test_edisksd_hook.c | - |
| 91 | PASS | test_az04_hook.c, test_mixstream_hook.c, test_stems_feature.c | - |
| 92 | PASS | py:test_data_bundle.py | - |
| 93 | PASS | go:cmd/enginex-installer | + deck step (recorded when the row shipped; not repeated in this release) |
| 94 | PASS | go:cmd/enginex-installer | + deck step (recorded when the row shipped; not repeated in this release) |
| 95 | PASS | test_gen2_img.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 96 | PASS | test_rootfs_overlay.sh | - |
| 97 | PASS | py:test_data_bundle.py, test_sclive4_bootstrap.sh | - |
| 98 | PASS | test_az04_hook.c | - |
| 99 | PASS | go:pkg/broadcast | - |
| 100 | PASS | go:pkg/broadcast, test_rootfs_overlay.sh | - |
| 101 | PASS | go:pkg/dbhealer | - |
| 102 | PASS | go:pkg/enginedb | - |
| 103 | PASS | go:pkg/webui | - |
| 104 | PASS | go:pkg/webui, test_rootfs_overlay.sh | - |
| 105 | PASS | test_edisksd_hook.c | - |
| 106 | PASS | test_edisksd_hook.c | - |
| 107 | PASS | test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 108 | PASS | test_edisksd_hook.c | - |
| 109 | PASS | go:pkg/enginedb, go:pkg/bridge | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestConvertAtMountAppliesQueuedEdits |
| 110 | PASS | test_edisksd_hook.c | - |
| 111 | PASS | go:pkg/enginedb | - |
| 112 | PASS | go:pkg/webui | - |
| 113 | PASS | go:pkg/webui | - |
| 114 | PASS | go:pkg/webui | - |
| 115 | PASS | go:pkg/webui | - |
| 116 | PASS | py:test_docs_audit.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 117 | PASS | py:test_docs_audit.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 118 | PASS | py:test_docs_audit.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 119 | PASS | py:test_docs_audit.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 120 | PASS | go:pkg/webui, go:internal/stems, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 121 | PASS | go:internal/stemsproc, go:internal/stemsproc/..., release-workflow step 2 suites (all run on the final tree) | - |
| 122 | PASS | go:internal/stems, go:pkg/webui, go:internal/stems/..., go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 123 | PASS | go:internal/stems, go:internal/stems/..., release-workflow step 2 suites (all run on the final tree) | - |
| 124 | PASS | go:internal/stems, go:internal/stems/..., release-workflow step 2 suites (all run on the final tree) | - |
| 125 | PASS | go:internal/stemsd, go:internal/stemsd/..., release-workflow step 2 suites (all run on the final tree) | - |
| 126 | PASS | go:internal/stems, go:internal/stems/..., release-workflow step 2 suites (all run on the final tree) | - |
| 127 | PASS | go:internal/stemsproc, go:internal/stemsproc/..., release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 128 | PASS | py:test_bh2_a9.py, py:tools/stems, release-workflow step 2 suites (all run on the final tree) | - |
| 129 | PASS | py:test_bh2_a9.py, py:tools/stems, release-workflow step 2 suites (all run on the final tree) | - |
| 130 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 131 | PASS | go:cmd/enginex-relay, go:cmd/enginex-relay/..., release-workflow step 2 suites (all run on the final tree) | - |
| 132 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 133 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 134 | PASS | py:test_docs_audit.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 135 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 136 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 137 | PASS | go:internal/deezer, go:internal/deezer/..., release-workflow step 2 suites (all run on the final tree) | - |
| 138 | PASS | go:pkg/bridge/..., release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestSmallLibraryDeferredMountWritesPendingAndResumes |
| 139 | PASS | go:pkg/enginedb/..., release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestPlaylistHashIgnoresFastAndDatabaseDir |
| 140 | PASS | go:pkg/enginedb, go:pkg/enginedb/..., release-workflow step 2 suites (all run on the final tree) | - |
| 141 | PASS | go:pkg/webui, go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | - |
| 142 | PASS | go:internal/deemixd, go:internal/deemixd/..., release-workflow step 2 suites (all run on the final tree) | - |
| 143 | PASS | go:pkg/rekordbox, go:pkg/rekordbox/..., release-workflow step 2 suites (all run on the final tree) | - |
| 144 | PASS | go:pkg/providers, go:pkg/providers/..., release-workflow step 2 suites (all run on the final tree) | - |
| 145 | PASS | go:pkg/providers, go:pkg/providers/..., release-workflow step 2 suites (all run on the final tree) | - |
| 146 | PASS | py:test_ui_mod.py | - |
| 147 | PASS | go:pkg/dbhealer, release-workflow step 2 suites (all run on the final tree) | - |
| 148 | PASS | go:pkg/dbhealer, release-workflow step 2 suites (all run on the final tree) | - |
| 149 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | - |
| 150 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | - |
| 151 | PASS | test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | - |
| 152 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 153 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 154 | PASS | release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestLiveMP3DropsAListenerThatStoppedReading, TestLiveMP3UsesExternalEncoder |
| 155 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 156 | PASS | test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 157 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 158 | PASS | go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 159 | PASS | py:test_az01_packer.py, release-workflow step 2 suites (all run on the final tree) | - |
| 160 | PASS | py:test_data_bundle.py, release-workflow step 2 suites (all run on the final tree) | - |
| 161 | PASS | py:test_data_bundle.py, release-workflow step 2 suites (all run on the final tree) | - |
| 162 | PASS | go:cmd/enginex-installer, release-workflow step 2 suites (all run on the final tree) | - |
| 163 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 164 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | - |
| 165 | PASS | py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 166 | PASS | go:pkg/rekordbox, release-workflow step 2 suites (all run on the final tree) | - |
| 167 | PASS | go:pkg/webui, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 168 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 169 | PASS | go:internal/testfixture, go:pkg/compat | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue233ReconcileCanceledLeavesLibraryUntouched, TestIssue233ExpiredIncrementalBudgetDoesNotReadEveryNewMP3, TestIssue233LargeIncrementalExportDefersNewTracks, TestIssue233ArtworkDeadlineCommitsProgressAndRetries, TestIssue233StampBypassDoesNotReloadMigratedArtwork |
| 170 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue233LargeSkeletonAndEngineAnalyzedResume, TestIssue233LargeLegacyOffsetMigrationResumes, TestIssue233CompletedV2LibraryReexportKeepsFinishedTracks, TestIssue233UninspectedExistingOffsetStaysPending, TestIssue178MP3OffsetClassesAndExistingLibraryResync |
| 171 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 172 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 173 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 174 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 175 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 176 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 177 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 178 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 179 | PASS | py:test_ui_mod_bh2.py, py:tools/az01-packer, release-workflow step 2 suites (all run on the final tree) | - |
| 180 | PASS | go:pkg/webui, py:test_ui_mod.py, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 181 | PASS | py:test_fx_ms_ui.py, test_stems_feature.c, release-workflow step 2 suites (all run on the final tree) | - |
| 182 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 183 | PASS | go:pkg/webui, py:test_shadow_review.py, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 184 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 185 | PASS | py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 186 | PASS | py:test_ui_mod.py, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 187 | PASS | go:pkg/webui, test_bt_out.c, test_mixstream_hook.c, test_sclive_aux.c, test_stems_feature.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 188 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 189 | PASS | release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue264LargeExportWithMissingFilesResumesAndFinishes, TestIssue264ResumeNeverDeadlocksOnExpiredDeadline |
| 190 | PASS | py:test_fx_ms_ui.py, test_ms_master_hook.c, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 191 | PASS | release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue272BridgeAnalysisCappedAndResumed, TestIssue272BridgeAnalysisSizeCapped, TestBridgeDetailsBelongToLibraryPathAndDuration |
| 192 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 193 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 194 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 195 | PASS | go:pkg/enginedb, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestFillOverviewMaximaCompletesEveryZeroTrailer, TestFillOverviewMaximaKeepsWhatItCompletedBeforeTheDeadline, TestFillOverviewMaximaGoesOnWhereTheLastMountStopped, TestFillOverviewMaximaReadsABatchAgainWhenItsPlaceWasNotRecorded, TestOverviewProgressOutlastsOnlyAnImportThatKeepsIt, TestOverviewProgressWithoutAGenerationGoesRound, TestStampBypassCompletesOldOverviewsOnce, TestImportByAnEarlierBuildIsCompletedAtTheNextInsert, TestOwnImportDoesNotScanACompletedLibraryAgain, TestOverviewBackfillCutShortGoesOnAtTheNextInsert, TestOverviewBackfillGoesOnAfterTheRecordedTrack, TestOwnImportKeepsThePlaceOfTheBackfill, TestOwnImportDoesNotVouchForAPlaceRecordedWithoutAGeneration, TestResumedImportCompletesOldOverviews, TestOverviewBackfillStopsOnReadError |
| 196 | PASS | go:pkg/prolink, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release) |
| 197 | PASS | go:pkg/broadcast, go:pkg/webui, go:pkg/broadcast/..., go:pkg/webui/..., release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestUpdateMetadataSkipsAShoutcastTarget, TestBroadcastAPIHasNoBitrateAndIgnoresOldClients, TestSavedShoutcastConfigDoesNotPushAndSaysSo, TestConsoleBroadcastCardIsWAVOnly, TestConsoleIsFullyTrilingual |
| 198 | PASS | py:test_shadow_review.py, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 199 | PASS | py:test_shadow_review.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 200 | PASS | py:test_ui_mod.py | - |
| 201 | PASS | py:test_data_bundle.py, py:test_ui_mod.py, test_qml_cache.c, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 202 | PASS | py:test_ui_mod.py, test_rootfs_overlay.sh | - |
| 203 | PASS | go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestFillOverviewMaximaCompletesEveryZeroTrailer, TestBackfillCompletesTheTracksEngineHasLoaded, TestOverviewsDoNotWaitForAnImportThatDoesNotFinish |
| 204 | PASS* | py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | mixstream-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 205 | PASS | go:pkg/webui, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestConsoleIsFullyTrilingual |
| 206 | PASS | go:pkg/webui | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestConsoleIsFullyTrilingual |
| 207 | PASS | go:pkg/enginedb, go:internal/cli, py:test_data_bundle.py, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | gate (5.4.0.4); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestConvertAtMountFixesEngineXMP3Grids, TestConvertAtMountMP3GridsShareReadBudget |
| 208 | PASS | go:internal/stemsd, py:test_ui_mod.py, py:test_worker.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 209 | PASS | test_edisksd_hook.c | - |
| 210 | PASS* | go:pkg/webui, py:test_settings_copy_ui.py, test_settings_copy_profile.c | + deck step (recorded when the row shipped; not repeated in this release); settings-copy-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 211 | PASS | go:internal/cli | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestStagedLibrariesShareOneBudgetOfTheDrive, TestStagingRemovesWhatNoImportCanUse, TestStagingDropsLongUnseenPlayersForRoom, TestStagingNeverCopiesADeckOfOurs |
| 212 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 213 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 214 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestLegacyImportPreservesEngineRowsAndEdits, TestLegacyImportMissingSourceRecordsUsesOwnedPaths |
| 215 | PASS | go:pkg/webui, go:cmd/enginex-installer, py:test_release_manifest.py, py:test_ui_mod.py, go:internal/releasesig, go:cmd/enginex-sign | + deck step (recorded when the row shipped; not repeated in this release) |
| 216 | PASS | go:cmd/enginex-installer, go:internal/installer/usb, go:pkg/analyzer, py:test_data_bundle.py | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestActivationFilesAcceptEitherAlsaName |
| 217 | PASS | go:cmd/enginex-installer, py:test_data_bundle.py | - |
| 218 | PASS | go:cmd/enginex-installer, py:test_data_bundle.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 219 | PASS | go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestOverviewsDoNotWaitForAnExportThatIsStillBeingRead, TestOverviewsDoNotWaitForAnImportThatDoesNotFinish, TestConvertAtMountKeepsOverviewDeadlineWhenImportFails, TestConvertAtMountMP3GridsShareReadBudget |
| 220 | PASS | test_boot_safety.sh | - |
| 221 | PASS | test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 222 | PASS | go:internal/stems, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 223 | PASS | go:pkg/broadcast, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 224 | PASS | py:test_data_bundle.py, py:test_az01_packer.py, test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 225 | PASS | py:test_ui_mod_bh2.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 226 | PASS | go:pkg/webui, go:cmd/enginex-relay, go:pkg/deemixclient, go:pkg/providers | - |
| 227 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 228 | PASS | go:pkg/broadcast | + deck step (recorded when the row shipped; not repeated in this release) |
| 229 | PASS | test_rt_budget.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 230 | PASS | test_rt_callback.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 231 | PASS | py:test_data_bundle.py, py:test_upgrade_contract.py, py:test_az01_packer.py, py:test_rename234_names.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 232 | PASS | py:test_data_bundle.py, test_gen2_img.c, go:cmd/enginex-installer, go:internal/leave | - |
| 233 | PASS | go:docs/mods/src/cpu-ram-monitor, release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestRename234PauseSavedUnderAnotherReleasesUnitIsUndone |
| 234 | PASS | go:pkg/broadcast, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | - |
| 235 | PASS | py:test_az01_packer.py, release-gate.sh (5 gates) | gate (5.4.0.4) |
| 236 | PASS | go:pkg/webui, py:test_upgrade_contract.py | - |
| 237 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 238 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 239 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 240 | PASS | release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestBridgeAnalysisRowsAreCompressedAndLossless, TestUnpackAnalysisReadsPlainRowsAndBoundsSize, TestPooledAnalysisWritersKeepRowsIndependent, TestEndToEndPDBAnalysisNFDIncrementalSmartMatch, TestBridgeDetailsBelongToLibraryPathAndDuration |
| 241 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestRepeatImportDoesNotReadUnneededAnalysis253, TestLargePDBPreparationProgress253, TestLegacyIdentityDoesNotReadAnalysisPayload, TestLargePDBRepeatMountTimings253 |
| 242 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 243 | PASS | go:pkg/webui, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 244 | PASS | go:internal/stems, go:internal/stemsproc, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 245 | PASS | go:internal/stems, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 246 | PASS* | py:test_ui_mod_bh2.py, py:test_ui_mod.py, py:test_fx_ms_ui.py, py:test_ui_perf.py | test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 247 | PASS* | py:test_ui_mod.py | test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 248 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 249 | PASS* | py:test_ui_mod.py | test_prime4_views_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 250 | PASS* | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); test_prime4_views_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 251 | PASS* | py:test_ui_mod.py | test_prime4_views_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 252 | PASS | go:pkg/webui, py:test_ui_mod.py, py:test_data_bundle.py, test_rootfs_overlay.sh | - |
| 253 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 254 | PASS | go:pkg/webui | - |
| 255 | PASS | go:pkg/providers, go:pkg/webui, go:cmd/enginex-relay, py:test_ui_mod.py, py:test_ui_perf.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 256 | PASS | py:test_az01_packer.py | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 257 | PASS | py:test_ui_mod.py | - |
| 258 | PASS | test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 259 | PASS | go:pkg/deemixclient, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 260 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 261 | PASS | go:pkg/webui, py:test_ui_mod_shift_view.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 262 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue272CompactRowSize, TestIssue272CompactLibraryFitsCap, TestIssue272CompactConsumerFields, TestIssue272CompactPWV5FallbackAndEmpty, TestIssue272CompactLegacyAndBounds, TestBridgeDetailsReadCompactRows |
| 263 | PASS | py:test_ui_mod.py | - |
| 264 | PASS | go:pkg/webui, go:internal/cli, py:test_ui_mod.py | - |
| 265 | PASS | py:test_ui_mod.py | - |
| 266 | PASS | go:pkg/rekordbox, go:pkg/webui | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestWriteBackCuesEndToEndAndBridgeFastReinsert, TestWriteBackCuesPullOutMidWriteLeavesOriginalIntact |
| 267 | PASS | go:pkg/webui, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestFillOverviewMaximaSlowWriteProgressesAcrossMountBudgets |
| 268 | PASS* | test_reverb_time.c, test_stems_feature.c, release-workflow step 2 suites (all run on the final tree) | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release); test_reverb_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 269 | PASS* | go:pkg/webui, py:test_ui_mod.py, test_fx_ms.c, test_jet_flanger.c, test_pioneer_selector.c, test_rt_budget.c, test_rt_callback.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 270 | PASS | py:test_ui_mod_shift_view.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 271 | PASS | go:docs/mods/src/minimal-club-mode, go:docs/mods/src/sampler-sequencer, py:test_mods.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 272 | PASS | py:test_ui_mod.py, test_overview_maxima.c via test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 273 | PASS | go:pkg/webui, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 274 | PASS | py:test_ui_mod.py, py:test_ui_mod_bh2.py, py:test_spotify_review.py | - |
| 275 | PASS | py:test_ui_mod.py | - |
| 276 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 277 | PASS | py:test_ui_mod.py, py:test_shadow_review.py | - |
| 278 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 279 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 280 | PASS | go:cmd/enginex-installer, py:test_data_bundle.py | - |
| 281 | PASS* | py:test_data_bundle.py, test_edisksd_hook.c, test_rootfs_overlay.sh | test_hfsplusx_qemu.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 282 | PASS | go:pkg/webui | - |
| 283 | PASS | go:pkg/webui | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestRekordboxCacheSharesTheDrivesStagingBudget |
| 284 | PASS | go:pkg/webui | - |
| 285 | PASS | py:test_mods.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 286 | PASS* | go:pkg/webui, py:test_data_bundle.py | test_gen2_ssh_password.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 287 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 288 | PASS* | py:test_data_bundle.py, test_edisksd_hook.c | test_lklfuse_qemu.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 289 | PASS | py:test_ui_mod.py | - |
| 290 | PASS | py:test_ui_mod.py | - |
| 291 | PASS | py:test_ui_mod.py | - |
| 292 | PASS | py:test_ui_mod.py | - |
| 293 | PASS* | py:test_ui_mod.py | mixstream-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 294 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 295 | PASS | go:pkg/providers, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 296 | PASS | go:internal/cli, py:test_ui_mod.py, test_edisksd_hook.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue301FirstImportPastTheMountWindowFinishesInTheBackground, TestIssue301EjectOrKillKeepsTheFinishedPasses, TestIssue301SkeletonChangedDuringTheImportIsKept, TestIssue301StageDroppedForALibraryOfItsOwn, TestIssue301LargeFirstImportRepeatMounts253, TestHasPopulatedLibrary, TestMountImportPreservesConcurrentEngineWrite, TestLibraryStatusEndpointAndSkeletonRejection |
| 297 | PASS | release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue301BulkFastImportIsTheOrdinaryLibrary, TestIssue301BulkRefusesTheLiveLibrary, TestIssue301FastCuesFromTheExportDatabase, TestIssue301TrustPathsSkipsTheLookup, TestLargeLibraryGetsItsCuesLoopsAndGridOnTheNextMount, TestLargeLibraryResumesAndHealsAnOldStamp, TestSmallLibraryDeferredMountWritesPendingAndResumes, TestMountPastItsReadBudgetStillImportsPlaylists, TestIssue301LargeFirstImportRepeatMounts253 |
| 298 | PASS | release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue301UpdateCarriesWhatEngineWroteMeanwhile, TestIssue301UpdateLeavesALibraryEngineChanged, TestDefaultMountCompressionThroughputDelta, TestIssue301EjectOrKillKeepsTheFinishedPasses, TestIssue301FirstImportPastTheMountWindowFinishesInTheBackground |
| 299 | PASS | go:internal/cli, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 300 | PASS | py:test_mods.py, go:docs/mods/src/cpu-ram-monitor, go:pkg/mods | - |
| 301 | PASS | go:pkg/prolink, go:internal/cli, py:test_ui_mod.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 302 | PASS | go:pkg/prolink, go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 303 | PASS* | py:test_ui_mod.py | cc-fit-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 304 | PASS* | go:pkg/webui, py:test_fx_ms_ui.py, test_color_fx_hook.c, test_ms_master_hook.c, test_rt_callback.c, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release); test_colorfx_native.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree |
| 305 | PASS | go:cmd/enginex-installer, test_backend.sh | - |
| 306 | PASS* | go:pkg/prolink, go:pkg/webui | test_rekordbox_unwind.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 307 | PASS | py:test_ui_mod.py | - |
| 308 | PASS | py:test_ui_mod.py | - |
| 309 | PASS | test_pioneer_selector.c, test_rt_callback.c | - |
| 310 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 311 | PASS | go:pkg/providers, go:pkg/webui | - |
| 312 | PASS | test_rootfs_overlay.sh, go:pkg/dbhealer | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestDebloatRuntimeLeavesIRQsAndSetsWiFiAndEthernet |
| 313 | PASS* | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); cue-countdown-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 314 | PASS | go:pkg/webui, go:pkg/prolink, go:internal/cli, py:test_ui_mod.py | - |
| 315 | PASS | py:test_settings_copy_ui.py | - |
| 316 | PASS* | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); layer-switch-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; mixstream-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 317 | PASS | py:test_ui_mod.py | - |
| 318 | PASS | test_rootfs_overlay.sh, go:pkg/wifi | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestDebloatUsesSuiteOnlyWhenStockIWMissing, TestWiFiPowerSaveWaitsForUpAndAppliesOnce |
| 319 | PASS* | go:pkg/webui, py:test_ui_mod.py | slot-icon-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 320 | PASS | test_profile_sso.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 321 | PASS | go:pkg/webui | - |
| 322 | PASS | go:cmd/enginex-installer | - |
| 323 | PASS | py:test_ui_mod.py | - |
| 324 | PASS* | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); restore-bpm-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 325 | PASS | go:pkg/webui, py:test_rekordbox_analysis.py, test_rekordbox_analysis.c via test_rekordbox_analysis.py, go:pkg/prolink | + deck step (recorded when the row shipped; not repeated in this release) |
| 326 | PASS | py:test_rekordbox_analysis.py, test_rekordbox_analysis.c via test_rekordbox_analysis.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 327 | PASS | go:pkg/webui, test_shadow_analysis.c, test_stems_feature.c | - |
| 328 | PASS* | py:test_ui_mod.py | cc-fit-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 329 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 330 | PASS | go:pkg/mods, py:test_mods.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 331 | PASS | test_boot_safety.sh | - |
| 332 | PASS | py:test_hook_feature_coverage.py, test_hook_features.c, test_stems_feature.c | - |
| 333 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestAACGridMigratesAnUnchangedV2Export, TestRekordboxLinkAnalysisIsRbBridgesForTheSameTrack |
| 334 | PASS | go:pkg/prolink, go:pkg/webui | - |
| 335 | PASS | go:pkg/webui | - |
| 336 | PASS | test_rekordbox_analysis.c via test_rekordbox_analysis.py | - |
| 337 | PASS | go:pkg/webui | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestInfoLavcLinkOffsetKeepsUSBCorrectionSeparate |
| 338 | PASS* | py:test_ui_perf.py, py:test_ui_mod.py | cue-countdown-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 339 | SUPERSEDED | - | superseded by row 509 |
| 340 | PASS | go:pkg/webui | - |
| 341 | PASS | go:pkg/webui | - |
| 342 | PASS | test_rekordbox_analysis.c via test_rekordbox_analysis.py | - |
| 343 | PASS | test_rekordbox_analysis.c via test_rekordbox_analysis.py, test_stems_feature.c | - |
| 344 | PASS | test_shadow_analysis.c | - |
| 345 | PASS | test_hook_features.c, test_shadow_position_follow.c, test_stems_feature.c | - |
| 346 | PASS | go:internal/audioheader, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue178MP3OffsetClassesAndExistingLibraryResync, TestRekordboxLinkAnalysisIsRbBridgesForTheSameTrack |
| 347 | PASS | go:pkg/enginedb, go:pkg/webui | - |
| 348 | PASS | go:pkg/webui | - |
| 349 | PASS | go:internal/installer/usb | - |
| 350 | PASS | test_rt_callback.c | - |
| 351 | PASS | test_edisksd_hook.c | - |
| 352 | PASS | test_dsp_smooth.c | - |
| 353 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestUpdateKeepsTheTracksWhoseFilesCannotBeFound, TestUpdateKeepsTheTracksOfAStickListedFromItsExport, TestUpdateStillRemovesWhatIsGone |
| 354 | PASS | py:test_ui_mod.py | - |
| 355 | PASS | py:test_fx_ms_ui.py, go:pkg/webui | - |
| 356 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestUpdatePublishComparesOnlyTheTracksEngineWrote, TestUpdatePublishComparesEveryTrackOfALibraryWithoutDates, TestUpdatePublishOnADeckWhoseClockIsBehindTheLibrary, TestIssue301UpdateCarriesWhatEngineWroteMeanwhile, TestOneOffsetRuleStagedUpdateCorrectsARowEngineHasLoaded |
| 357 | PASS | py:test_ui_mod.py | - |
| 358 | PASS | go:pkg/webui | - |
| 359 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestLargeReexportKeepsDeckCueWhenBridgeAnalysisCapped |
| 360 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 361 | PASS | go:pkg/analyzer, go:pkg/webui, test_stems_feature.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 362 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestRGBOverview |
| 363 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 364 | PASS | go:pkg/prolink, test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 365 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 366 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 367 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 368 | PASS | py:test_ui_mod.py, go:pkg/webui | - |
| 369 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 370 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 371 | PASS | go:pkg/webui, go:pkg/enginedb | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestWriteBackTrackMetadataToPDBAndOneLibrary, TestWriteBackCuesFailureBeforeSecondRenameLeavesStickUntouched |
| 372 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 373 | PASS | go:pkg/rekordbox, go:internal/cli, go:pkg/bridge, go:pkg/webui, test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestWriteBackCuesDotPioneerMacOSStickAndExactPadSlots, TestWriteBackCuesRestoresMP3RekordboxOffsetAndSkipsUntouched, TestWriteBackCuesDetectsActiveLoopDeactivation, TestIssue321UntouchedTracksAreNotRead, TestIssue321EditIsFoundAndOnlyItIsRead, TestIssue321WatcherWritesAQuietTimeAfterEnginesLastWrite, TestIssue321WatcherWaitsForAConversionAndLeavesAnEjectToItsPass, TestIssue321WatcherPassCutAtEveryWriteStep, TestIssue321WatcherPassCutAtEveryWriteStepOfExportPDB, TestIssue321ReplacedFileStaysAllocatedUntilTheNewEntryIsSynced, TestIssue321OneLogLinePerPass, TestIssue321AStickThatHangsAtInsertHoldsOnlyItself, TestIssue321AStickWithStaleEntriesIsNotWrittenUntilADiskCheck, TestIssue321EjectDuringTheFinalPassFailsVisiblyAndTheNextOneWorks, TestIssue321ARefusedFirstPassLeavesTheStickAsItWas, TestIssue321TheNextInsertRemovesStagedCopies, TestIssue321ARenameCutThatLeftATargetMissingIsPutBack, TestIssue321BackupDirectoriesAreMadeBeforeTheMark, TestIssue321AStagedCopyCutAnywhereIsNotPutBack, TestIssue321AnExportPutBackFromItsOriginalIsWrittenAgain, TestIssue321AMarkLineThroughASymbolicLinkStaysInsideTheMount, TestIssue321AStagedFilesDirectoryIsSyncedBeforeTheFile |
| 374 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 375 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 376 | PASS | go:pkg/webui, go:pkg/enginedb | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestWriteBackTrackMetadataToPDBAndOneLibrary, TestWriteBackCuesFailureBeforeSecondRenameLeavesStickUntouched |
| 377 | PASS | go:pkg/webui, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 378 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 379 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 380 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 381 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 382 | PASS | go:pkg/rekordbox, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue253ReexportShowsItsPlaylistsAndNewTracksAtTheMount, TestIssue253QuickUpdateThatDoesNotFitWritesNothing, TestIssue253QuickUpdateLeavesAMovedTrackToTheUpdate, TestIssue253FastPublishStartsTheBackgroundUpdate, TestIssue253UpdateLeavesTheWaveformCopiesBehind, TestIssue253SmallUpdateOfALargeLibraryIsReadInPlace, TestIssue253ReexportTooLargeForTheMountPublishesItsListFirst, TestIssue253QuickUpdateEstimateIsTheDecks, TestIssue253StateStaysWithinAPerTrackBudget, TestIssue253CutInPlaceUpdate, TestIssue253CutStagedUpdate, TestIssue253CutListFirstUpdate, TestIssue253CutMountOnlyUpdate, TestIssue253BrokenANLZKeepsItsWaveformRow, TestIssue253MountReadsNoANLZFileForTheWaveformCopies, TestIssue253ChecksArePacedAndStopCleanly, TestIssue253GateIsTheDetailReader, TestIssue253GateReadsTheFileAsTheDisplayDoes, TestIssue253PacedReadsLeaveTheRestOfTheFileUnread, TestIssue253StateRowNamesTheANLZFilesInsteadOfCopyingTheWaveform, TestIssue253ImportLeavesTheEXTWaveformsUnread |
| 383 | STALE | - | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestIssue253StateStaysWithinAPerTrackBudget, TestIssue253QuickUpdateEstimateIsTheDecks |
| 384 | PASS | go:internal/stems, py:test_worker.py, test_backend.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 385 | PASS | test_backend_private_flag.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 386 | PASS | go:internal/cli, go:pkg/webui, go:internal/stemsproc, go:pkg/bridge, go:pkg/broadcast, release-workflow step 2 suites (all run on the final tree) | - |
| 387 | PASS | go:internal/cli, release-workflow step 2 suites (all run on the final tree) | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestLocalExportsFollowMediaRoot |
| 388 | PASS | test_boot_safety.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 389 | PASS | go:pkg/providers, release-workflow step 2 suites (all run on the final tree) | - |
| 390 | PASS | go:pkg/deemixclient, release-workflow step 2 suites (all run on the final tree) | - |
| 391 | PASS | go:pkg/webui, release-workflow step 2 suites (all run on the final tree) | - |
| 392 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 393 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 394 | PASS* | test_color_fx_hook.c | + deck step (recorded when the row shipped; not repeated in this release); test_colorfx_native.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree; test_colorfx_property.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree; test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 395 | PASS* | py:test_ui_mod.py, test_az04_hook.c | + deck step (recorded when the row shipped; not repeated in this release); test_led_brightness_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 396 | PASS | py:test_data_bundle.py, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 397 | PASS | test_boot_safety.sh, release-workflow step 2 suites (all run on the final tree) | - |
| 398 | PASS | go:docs/mods/src/minimal-club-mode, go:docs/mods/src/midi-controller-mapper, go:docs/mods/src/jog-logo-studio, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 399 | PASS* | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); test_console_link_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 400 | PASS* | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); test_console_link_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 401 | PASS* | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); browse-icon-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 402 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 403 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 404 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 405 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 406 | PASS | go:pkg/dbhealer, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release) |
| 407 | PASS* | go:pkg/webui, py:test_az01_packer.py, test_rootfs_overlay.sh, release-workflow step 2 suites (all run on the final tree) | test_data_full_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 408 | PASS | py:test_ui_mod.py | - |
| 409 | PASS* | py:test_layout_notes.py, py:test_ui_mod.py, py:test_ui_mod_shift_view.py, test_controller_qml_compile.sh, go:pkg/webui, go:pkg/webui/... | test_beatjump_pads_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 410 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestResolveRekordboxTrackUsesPathBeforeShiftedID, TestResolveRekordboxTrackRejectsIDWithDifferentPath, TestWriteBackStampReason, TestImportedRecordChangedTreatsOpaqueFingerprintAsChanged, TestMergeEngineCuesClampAtZeroPreserved, TestTrackRekordboxOffsetRejectsUnreadableMP3AndMP4, TestMergeEngineCuesPreservesLegacyMP3OffsetDrift, TestStripShiftedForeignCuesPreservesOwnDeckCues, TestInvalidateUnsyncedEditsKeepsWrittenAndDropsEdited, TestQuickUpdateAndFullUpdateKeepStableIDsAndUUIDWhenSourceIDsShift, TestWriteBackAnalysisOnlyBeatDataChangeSkipsDecrypt, TestIssue321AnalysisOnlyChangeSkipsExportDecrypt, TestIssue321AStickThatHangsAtInsertHoldsOnlyItself |
| 411 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestPruneRGBOverviewsRespectsMountBudget, TestConvertAtMountHandsOffBeforeHookKillWhenPruneConsumesBudget, TestConvertAtMountKeepsOverviewDeadlineWhenImportFails, TestStageImportAndUpdateKeepOverviewProgressAndFastIndex, TestRGBVerifiedCacheAndCountMissing, TestMigrateArtworkUsesCoveringHashIndex |
| 412 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestReconcileOwnedContextDoesNotWalkKnownTrackDirectories, TestReconcileOwnedContextRejectsMismatchedIDOwnership, TestQuickUpdateFoldsSecondaryCaseSpelling |
| 413 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestDualExportDropsGhostEmptyRootPlaylistsAbsentFromPDB |
| 414 | PASS | go:pkg/rekordbox, go:pkg/enginedb, go:pkg/bridge, go:pkg/webui, py:test_ui_mod.py | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestPruneRGBOverviewsAgainstThePreviousLibrary, TestRGBVerifiedCacheAndCountMissing, TestOrderTracksForPreparePriorityThenPathSorted, TestPublishGeneratesAndPreservesRGBOverviews, TestPublishRemovesRGBOverviewsOfAnotherTrack, TestPriorityImportsTargetTrackFirstInBackground, TestImportInBackgroundConsumesAndAcksPriority, TestBackgroundPassOptionsIdleVsPlaying, TestConfirmedRefsSkipsPacingWhenIdleAndPacesWhenPlaying |
| 415 | PASS* | test_boot_safety.sh, test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | test_issue311_firstboot.sh: needs the v5.3.0.5-r1 release assets as a fixture (ISSUE311_RELEASE_ASSETS); not run |
| 416 | PASS | test_rekordbox_stage.c via test_rekordbox_stage.py, test_stems_feature.c, go:pkg/rbstate | + deck step (recorded when the row shipped; not repeated in this release) |
| 417 | PASS* | py:test_ui_mod.py, py:test_ui_mod_shift_view.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release); test_beatjump_pads_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 418 | PASS* | go:pkg/webui, test_shadow_analysis.c, test_integrate.sh | integrate.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 419 | PASS | go:pkg/webui, py:test_ui_mod.py, test_shadow_analysis.c, test_stems_feature.c | - |
| 420 | PASS* | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); share-decks-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 421 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 422 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 423 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 424 | PASS | go:pkg/webui, py:test_ui_mod.py, test_controller_qml_compile.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 425 | PASS | go:pkg/webui, go:pkg/wifi, go:internal/cli | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestWiFiPowerSaveWaitsForUpAndAppliesOnce, TestWiFiPowerSaveUsesStockIW, TestWiFiPowerSaveRetriesAfterTransientError, TestWiFiPowerSaveReappliesAfterDownUp, TestWiFiPowerSaveReappliesOnInterfaceIndexChange, TestWiFiPowerSaveReappliesWhenKernelResetsPowerSaveOn |
| 426 | PASS | go:pkg/dbhealer, release-workflow step 2 suites (all run on the final tree) | - |
| 427 | PASS | go:pkg/dbhealer, test_uuid_overview_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 428 | PASS | go:pkg/dbhealer, go:pkg/enginedb, go:internal/cli | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestHealedArtworkKeepsBridgeDeduplication, TestArtworkIsServedToOtherDecks |
| 429 | PASS | go:pkg/dbhealer, go:internal/cli, go:pkg/dbhealer/..., go:internal/cli/..., go:pkg/enginedb/... | - |
| 430 | PASS | go:pkg/dbhealer, test_edisksd_hook.c, build.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 431 | PASS | py:test_ui_perf.py, py:test_ui_mod.py, py:test_rename234_names.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 432 | PASS | go:pkg/webui, py:test_hook_feature_coverage.py, py:test_ui_mod.py, test_az04_hook.c, test_hook_features.c, test_stems_feature.c, test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 433 | PASS | test_az04_hook.c, test_hide_title_stems.c, test_hook_features.c, test_profile_sso.c, test_rt_callback.c | - |
| 434 | PASS | test_az04_hook.c, test_hook_features.c, test_rt_budget.c, test_rt_callback.c, test_s12_recorder_buffer.c, build.sh | - |
| 435 | PASS | test_az04_hook.c, test_hook_features.c, test_profile_sso.c, test_rt_callback.c, test_s9_autoloop_sync.c, build.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 436 | PASS | test_hook_features.c, test_waveform_guard.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 437 | PASS | test_dsp_smooth.c, test_rt_budget.c, test_rt_callback.c, test_s13_audio_guards.c, build.sh | - |
| 438 | PASS | test_az04_hook.c, test_hook_features.c, test_rt_budget.c, test_rt_callback.c, test_s8_flac_guard.c | - |
| 439 | PASS | go:pkg/bridge, go:pkg/webui, go:pkg/rbstate, go:pkg/dbhealer, go:internal/cli, go:pkg/enginedb | - |
| 448 | PASS | py:test_ui_mod.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestEvent |
| 449 | PASS | go:pkg/compat, go:pkg/providers, go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 450 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 451 | PASS* | go:pkg/webui, py:test_ui_mod.py, py:test_settings_click_e4.py, py:test_ui_perf.py, py:test_fx_ms_ui.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release); test_fx_selector_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_led_brightness_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_settings_click_restart_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_settings_click_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 452 | PASS* | go:pkg/webui, py:test_docs_audit.py, py:test_ui_mod.py, py:test_ui_perf.py, py:test_settings_click_e4.py, py:test_rename234_names.py, py:test_search_fields.py, test_controller_qml_compile.sh, go:pkg/webui/... | + deck step (recorded when the row shipped; not repeated in this release); test_search_fields_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 453 | PASS | go:pkg/dbhealer, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release) |
| 454 | PASS | go:pkg/dbhealer, go:internal/cli, go:pkg/enginedb, go:pkg/rbstate | + deck step (recorded when the row shipped; not repeated in this release) |
| 455 | PASS | go:pkg/webui, py:test_ui_mod.py, test_controller_qml_compile.sh | - |
| 456 | PASS | go:pkg/webui, test_az04_hook.c, test_hook_features.c, test_rt_budget.c, test_rt_callback.c, test_s13_audio_guards.c, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 457 | PASS | go:pkg/resourceguard, go:internal/cli, go:internal/deemixd, go:internal/stemsproc, go:pkg/webui, py:test_data_bundle.py, test_rootfs_overlay.sh | - |
| 458 | PASS | go:pkg/webui, py:test_ui_mod.py, py:test_phase_meter.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 459 | PASS | go:pkg/bridge | + deck step (recorded when the row shipped; not repeated in this release) |
| 460 | PASS | go:pkg/bridge | + deck step (recorded when the row shipped; not repeated in this release) |
| 461 | PASS | go:pkg/bridge, go:internal/cli, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 462 | PASS | go:internal/cli, go:pkg/dbhealer | + deck step (recorded when the row shipped; not repeated in this release) |
| 463 | PASS | test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 464 | PASS | test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 465 | PASS | go:internal/cli, go:pkg/dbhealer, go:pkg/enginedb, go:pkg/rbstate | - |
| 466 | PASS | go:pkg/dbhealer, go:pkg/enginedb, go:pkg/bridge, go:pkg/webui, go:pkg/rbstate | + deck step (recorded when the row shipped; not repeated in this release) |
| 467 | PASS | go:internal/stemsproc | - |
| 468 | PASS | py:test_instant_double.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 469 | PASS | py:test_instant_double.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 470 | PASS | go:internal/stems, go:internal/stemsproc, py:test_readahead.py, go:cmd/stems-probe | - |
| 471 | PASS* | go:internal/datagrow, go:internal/leave, go:pkg/webui, py:test_data_bundle.py, py:test_data_bundle_backstop.py | test_gen2_systemd_activate.sh: needs a real systemd container (podman --systemd); not run |
| 472 | PASS | go:pkg/webui, test_boot_safety.sh | - |
| 473 | PASS | go:internal/installer/proto/azupdate, go:cmd/enginex-installer | - |
| 474 | PASS | go:pkg/bridge, go:pkg/prolink, go:pkg/rbstate, test_rekordbox_browse.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 475 | PASS | go:pkg/bridge, go:internal/cli, test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 476 | PASS | go:pkg/webui, go:pkg/deemixclient | + deck step (recorded when the row shipped; not repeated in this release) |
| 477 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 478 | PASS | go:internal/cli, go:pkg/rbstate, go:pkg/rekordbox, go:pkg/bridge, go:pkg/webui, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release) |
| 479 | PASS | py:test_instant_double.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 480 | PASS | py:test_instant_double.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 481 | PASS | py:test_instant_double.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 482 | PASS | go:pkg/bridge, py:test_eject_dialog.py, test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 483 | PASS | test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 484 | PASS | go:pkg/bridge, go:pkg/dbhealer | + deck step (recorded when the row shipped; not repeated in this release) |
| 485 | PASS | go:internal/stems, py:test_engine_aac.py, test_stems_encode.sh, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 486 | PASS | go:internal/stems, go:internal/stemsd, py:test_worker.py, py:test_engine_aac.py, test_stems_encode.c, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 487 | PASS | go:internal/stems, py:test_engine_aac.py, release-workflow step 2 suites (all run on the final tree) | + deck step (recorded when the row shipped; not repeated in this release) |
| 488 | PASS | test_stems_folder_row.c, go:pkg/bridge | + deck step (recorded when the row shipped; not repeated in this release) |
| 489 | PASS | go:pkg/webui, py:test_row_art.py, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 490 | PASS | go:pkg/bridge | + deck step (recorded when the row shipped; not repeated in this release) |
| 491 | PASS | py:test_layout_notes.py, py:test_dual_column.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 492 | PASS* | py:test_layer_switch_fast.py, py:test_ui_mod.py, py:test_ui_perf.py, py:test_instant_double.py, py:test_perf_telemetry.py, py:test_layer_switch_sandbox.py, test_az04_hook.c, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release); mixstream-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_prime4_views_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 493 | PASS* | py:test_fx_assign_badge.py | + deck step (recorded when the row shipped; not repeated in this release); fx-assign-badge-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 494 | PASS* | py:test_ui_mod.py, test_controller_qml_compile.sh | stop-time-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 495 | PASS* | go:pkg/broadcast, go:pkg/webui, py:test_data_bundle.py | + deck step (recorded when the row shipped; not repeated in this release); test_elf_loader_audit.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 496 | PASS | go:pkg/webui, go:pkg/bridge, py:test_ui_mod.py | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestUiSettingsRoundTripAndValidation |
| 497 | PASS | go:pkg/webui, py:test_show_linked_player.py, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 498 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 499 | PASS | go:internal/audioheader, go:pkg/compat, go:pkg/enginedb, go:pkg/bridge, test_rootfs_overlay.sh | - |
| 500 | PASS | test_edisksd_hook.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 501 | PASS* | test_az04_hook.c, test_color_fx_hook.c, test_dsp_smooth.c, test_flanger_scope.c, test_fx_ms.c, test_jet_flanger.c, test_ms_lazy.c, test_ms_master_hook.c, test_pioneer_selector.c, test_px_off_golden.c, test_rt_budget.c, test_rt_callback.c, test_stems_feature.c, test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release); test_colorfx_property.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree; stale test name(s), gone before 5.4.0.4 (not removed by this release): test_master_golden.c |
| 502 | PASS* | py:test_data_bundle.py, py:test_rootfs_audit.py, py:test_az01_packer.py, test_boot_safety.sh, test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release); test_gen2_systemd_activate.sh: needs a real systemd container (podman --systemd); not run |
| 503 | PASS | go:pkg/prolink, test_battery_power_opt.sh, go:pkg/dbhealer, go:pkg/webui | - |
| 504 | PASS* | py:test_ui_perf.py, test_az04_hook.c, test_perf_optimizations.c, test_rt_budget.c, test_rt_callback.c, test_stems_feature.c, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release); test_beatjump_pads_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_led_brightness_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 505 | PASS* | go:internal/cli, go:pkg/webui, go:pkg/bridge, py:test_data_bundle.py, release-gate.sh (5 gates), test_rootfs_overlay.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release); test_data_full_sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; test_gen2_systemd_activate.sh: needs a real systemd container (podman --systemd); not run |
| 506 | PASS | py:test_ui_mod.py, py:test_phono_response.py, test_phono_output.c, test_rt_budget.c, test_rt_callback.c, test_controller_qml_compile.sh, test_rootfs_overlay.sh, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 507 | PASS* | py:test_ui_mod.py, test_az04_hook.c, test_color_fx_hook.c, test_rt_budget.c, test_rt_callback.c, test_rootfs_overlay.sh, go:pkg/webui/..., go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release); test_colorfx_property.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree |
| 508 | PASS | py:tools/az01-packer, py:tools/ui-mod | - |
| 509 | PASS | py:test_docs_audit.py, go:pkg/webui | - |
| 510 | PASS | test_color_fx_hook.c, test_pioneer_selector.c, test_rt_budget.c, test_rt_callback.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 511 | PASS | go:pkg/prolink, go:pkg/webui | - |
| 512 | PASS | test_rootfs_overlay.sh, go:pkg/webui, go:internal/cli | + deck step (recorded when the row shipped; not repeated in this release) |
| 513 | PASS | test_rootfs_overlay.sh, go:internal/stems, py:tools/stems | - |
| 514 | PASS | test_sclive4_bootstrap.sh | - |
| 515 | PASS | go:pkg/compat, go:pkg/rbstate, go:pkg/bridge | - |
| 516 | PASS | go:pkg/webui, py:test_ui_mod.py, test_stems_import_only.c | - |
| 517 | PASS | test_edisksd_hook.c | - |
| 518 | PASS | py:test_ui_mod.py | - |
| 519 | PASS | go:internal/cli | - |
| 520 | PASS | go:pkg/webui | - |
| 521 | PASS | go:pkg/bridge, py:test_ui_mod.py | - |
| 522 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 523 | PASS | go:pkg/analyzer | + deck step (recorded when the row shipped; not repeated in this release) |
| 524 | PASS | go:pkg/webui, test_rekordbox_analysis.c via test_rekordbox_analysis.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 525 | PASS | go:pkg/deemixclient, go:pkg/webui, py:test_ui_mod.py, test_shadow_analysis.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 526 | PASS | test_phono_output.c, test_rt_budget.c | - |
| 527 | PASS | py:test_ui_mod.py, test_controller_qml_compile.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 528 | PASS | py:test_ui_mod.py, py:test_shadow_loops.py | - |
| 529 | PASS | py:test_ui_mod.py, go:pkg/webui | - |
| 530 | PASS | py:test_ui_mod.py, test_mixstream_hook.c, test_roll_triplets.c, test_stems_feature.c, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 531 | PASS | test_roll_triplets.c, go:pkg/webui | - |
| 532 | PASS | py:test_ui_mod.py, test_controller_qml_compile.sh, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 533 | PASS | go:pkg/webui | - |
| 534 | PASS | go:pkg/rekordbox, go:pkg/bridge, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 535 | PASS | py:test_data_bundle.py | - |
| 536 | PASS | py:test_data_bundle.py, go:internal/baseupgrade | - |
| 537 | PASS | py:test_ui_mod.py, test_color_fx_hook.c, go:pkg/webui | - |
| 538 | PASS | py:test_ui_mod.py | - |
| 539 | PASS* | test_az04_hook.c, test_color_fx_hook.c, test_px_off_golden.c, test_rt_callback.c, test_rootfs_overlay.sh | test_fx_selector.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 541 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11 | + deck step (recorded when the row shipped; not repeated in this release) |
| 542 | PASS | go:pkg/bridge, go:internal/cli | - |
| 543 | PASS | go:pkg/webui | - |
| 544 | PASS | go:pkg/webui | - |
| 545 | PASS | go:pkg/providers | - |
| 546 | PASS | go:pkg/lighting | + deck step (recorded when the row shipped; not repeated in this release) |
| 547 | PASS | go:pkg/history | + deck step (recorded when the row shipped; not repeated in this release) |
| 548 | PASS | go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release) |
| 549 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 550 | PASS | go:pkg/webui, py:test_perf_telemetry.py | - |
| 551 | PASS | go:pkg/enginedb | - |
| 552 | PASS | go:pkg/bridge | - |
| 553 | PASS | py:test_ui_mod.py | - |
| 554 | PASS | go:pkg/mods, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 555 | PASS | go:pkg/bridge | - |
| 556 | PASS | go:pkg/bridge | - |
| 557 | PASS | go:pkg/webui | - |
| 558 | PASS | go:pkg/mods | - |
| 559 | PASS | go:pkg/mods, py:test_mods.py, go:pkg/mods/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 560 | PASS | py:test_shift_windows.py, py:test_engine_choice.py | - |
| 561 | PASS | go:pkg/webui, go:internal/stemsproc, test_az04_hook.c, test_mixstream_hook.c, test_stems_feature.c | - |
| 562 | PASS | go:pkg/enginedb, go:pkg/bridge | + deck step (recorded when the row shipped; not repeated in this release) |
| 563 | PASS | go:pkg/mods, py:test_az01_packer.py, py:test_data_bundle.py, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 564 | STALE | - | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestTidalDirectPairingPayloadNormalization |
| 565 | PASS | go:pkg/rekordbox/... | - |
| 566 | PASS | go:pkg/prolink/... | - |
| 567 | PASS | py:test_mods.py, go:pkg/mods/... | - |
| 568 | PASS | py:test_ui_mod.py, test_color_fx_hook.c, test_dsp_smooth.c, test_rt_callback.c, go:pkg/webui/... | - |
| 569 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 570 | PASS | go:cmd/enginex-relay, go:cmd/enginex-relay/... | - |
| 571 | PASS | go:pkg/webui, go:pkg/webui/... | - |
| 572 | PASS | py:test_ui_mod.py, go:pkg/mods/..., go:pkg/webui/... | - |
| 573 | PASS | test_bt_out.c, test_rt_budget.c, test_rt_callback.c | - |
| 574 | PASS | go:pkg/webui/... | - |
| 575 | PASS | test_mic_live.c, test_rt_budget.c, test_rt_callback.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 576 | PASS | py:tools/splash | - |
| 577 | PASS | py:test_ui_mod.py | - |
| 578 | PASS | py:test_stagelinq_timeout_ui.py, test_stagelinq_wlan.c, go:pkg/webui | - |
| 579 | PASS | py:test_remote_hint_ui.py, go:pkg/webui | - |
| 580 | PASS | py:test_data_bundle.py | - |
| 581 | PASS | py:test_ui_mod.py | - |
| 582 | PASS | py:test_sc6000_touch.py, release-gate.sh (5 gates), test_rootfs_overlay.sh | - |
| 583 | PASS* | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release); layer-switch-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 584 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 585 | PASS | go:pkg/webui, go:pkg/mods, go:docs/mods/src/usb-4ch-mixer, py:test_mods.py, test_rt_budget.c, test_rt_callback.c, test_tap4_hook.c, test_rootfs_overlay.sh, go:pkg/mods/... | - |
| 586 | PASS | go:pkg/analyzer, go:internal/audioheader, go:pkg/enginedb | - |
| 587 | PASS | go:pkg/offsetengine, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release); stale test name(s), gone before 5.4.0.4 (not removed by this release): TestRekordboxToEngineKeepsLegacyOnRealFixtures, TestOpenOrInferredRulesNeverMoveALegacyOffset |
| 588 | PASS | go:pkg/offsetengine | - |
| 589 | PASS | go:pkg/offsetengine, go:pkg/analyzer | + deck step (recorded when the row shipped; not repeated in this release) |
| 590 | PASS | py:test_mixstream_fx_amount.py, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 591 | PASS | go:pkg/beatgrid/..., go:pkg/enginedb/..., go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 592 | PASS | go:pkg/bridge | - |
| 593 | PASS | go:cmd/enginex-relay, go:pkg/providers, go:pkg/webui | - |
| 594 | PASS | go:pkg/analyzer, go:pkg/webui | - |
| 595 | PASS | go:cmd/enginex-relay, go:pkg/providers, go:pkg/webui, go:docs/mods/src/dmx-studio, go:pkg/analyzer, go:pkg/beatgrid, go:pkg/beatgrid/internal/bgxmodel, go:pkg/broadcast | - |
| 596 | PASS | go:pkg/dbhealer, go:pkg/webui, go:pkg/rekordbox | - |
| 597 | PASS | py:test_ui_mod.py, go:pkg/webui | - |
| 598 | PASS | py:test_ui_mod.py, go:pkg/webui | - |
| 599 | PASS* | py:test_mods.py, go:pkg/mods/... | + deck step (recorded when the row shipped; not repeated in this release); test_mods_chroot.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 600 | PASS | go:pkg/providers, go:pkg/webui, py:test_data_bundle.py, test_rootfs_overlay.sh | - |
| 601 | PASS | go:pkg/webui, go:pkg/providers, go:cmd/enginex-relay, py:test_wifi_suppression.py, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 602 | PASS | go:pkg/webui, py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 603 | PASS | go:pkg/prolink, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 604 | PASS | go:cmd/enginex-relay, go:pkg/providers, go:pkg/webui | - |
| 605 | PASS | go:pkg/webui, py:test_show_linked_player.py, py:test_ui_mod.py, test_stems_feature.c, test_rootfs_overlay.sh | - |
| 606 | PASS | go:pkg/webui, py:test_ui_mod.py, test_flanger_scope.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 607 | PASS | go:pkg/webui, test_link_socket.c | - |
| 608 | PASS | go:pkg/webui, go:pkg/analyzer, py:test_ui_mod.py, go:pkg/analyzer/... | - |
| 609 | PASS | py:test_recording_ui_escape.py, test_edisksd_hook.c, test_recording_usb_guard.c, test_s12_recorder_buffer.c, test_battery_power_opt.sh, test_boot_safety.sh, test_rootfs_overlay.sh, go:pkg/bridge/..., go:internal/cli/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 610 | PASS | py:test_az01_packer.py, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 611 | PASS | py:test_ui_perf.py, py:test_ui_mod.py, test_qml_cache.c, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 612 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 613 | PASS | py:test_ui_mod.py | - |
| 614 | PASS | test_battery_brightness.c, build.sh, test_rootfs_overlay.sh | - |
| 615 | PASS | py:test_ui_mod.py | - |
| 616 | PASS | go:cmd/enginex-relay, go:pkg/providers, go:pkg/webui, py:test_ui_mod.py | - |
| 617 | PASS | go:pkg/enginedb, go:pkg/enginedb/..., go:pkg/bridge/... | - |
| 618 | PASS | go:pkg/webui, test_lc6000_usb_hub.c, test_rt_budget.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 619 | PASS | go:pkg/webui, py:test_data_bundle.py, build.sh, release-gate.sh (5 gates), go:pkg/beatgrid/..., go:pkg/analyzer/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 620 | PASS* | py:test_az01_packer.py, py:test_data_bundle.py, build-release.sh, test_sclive4_bootstrap.sh | + deck step (recorded when the row shipped; not repeated in this release); fetch-lab.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 621 | PASS* | go:cmd/enginex-relay, go:pkg/webui, go:internal/stems, py:test_official_backend.py, py:test_docs_audit.py, py:test_ui_mod.py, go:internal/stems/..., go:internal/stemsd/..., go:internal/stemsproc/..., go:cmd/enginex-relay/..., go:pkg/webui/..., py:tools/stems | + deck step (recorded when the row shipped; not repeated in this release); run-home-worker.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 622 | PASS | go:pkg/webui, go:internal/stems, go:internal/stems/..., go:internal/stemsd/..., go:internal/stemsproc/..., go:pkg/webui/..., py:tools/stems | + deck step (recorded when the row shipped; not repeated in this release) |
| 623 | PASS | py:test_splash_tool.py, py:tools/splash | - |
| 624 | PASS | py:test_gen2_gate_guards.py, py:test_gen2_gate_tool.py, release-gate-gen2.sh (5 gates), py:tools/az01-packer | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 625 | PASS | go:pkg/webui, go:pkg/deemixclient | + deck step (recorded when the row shipped; not repeated in this release) |
| 626 | PASS | py:test_stems_console_page.py | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 627 | PASS | py:test_stems_reanalyze_qml.py, py:test_stems_manager_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 628 | PASS | py:test_stems_reanalyze_qml.py, py:test_stems_manager_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 629 | PASS | py:test_stems_manager_qml.py, py:test_stems_reanalyze_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 630 | PASS | go:pkg/webui, go:internal/stems, py:test_stems_console_page.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 631 | PASS | go:pkg/webui, py:test_stems_console_page.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 632 | PASS | go:pkg/webui, py:test_stems_console_page.py, py:test_stems_manager_qml.py, py:test_stems_reanalyze_qml.py | gate (5.4.0.4) |
| 633 | PASS | go:internal/stems, go:internal/stems/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 634 | PASS | go:internal/stems, go:internal/stems/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 635 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11 | + deck step (recorded when the row shipped; not repeated in this release) |
| 636 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11 | + deck step (recorded when the row shipped; not repeated in this release) |
| 637 | PASS | py:test_ui_mod.py, test_cfx_454.c, test_color_fx_hook.c, test_color_fx_new.c, test_color_fx_rate.c, test_rt_budget.c, test_rt_callback.c, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 638 | PASS | py:test_stems_deck_list_qml.py, py:test_stems_manager_qml.py, py:test_stems_reanalyze_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 639 | PASS | py:test_stems_deck_list_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 640 | PASS | py:test_stems_deck_list_qml.py, go:internal/stems, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 641 | PASS | py:test_stems_identity_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 642 | PASS | go:pkg/webui, py:test_stems_identity_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 643 | PASS | go:pkg/webui, py:test_stems_console_page.py | gate (5.4.0.4) |
| 644 | PASS* | go:pkg/rekordbox, go:pkg/webui, go:internal/audioheader, go:pkg/analyzer, py:test_ui_mod.py, go:pkg/analyzer/... | + deck step (recorded when the row shipped; not repeated in this release); test_analyzer_conformance.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 645 | PASS | go:pkg/webui, py:test_stems_manager_qml.py, py:test_stems_console_page.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 646 | PASS | go:pkg/webui, py:test_stems_console_page.py, py:test_stems_manager_qml.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 647 | PASS | go:pkg/webui | - |
| 648 | PASS | go:pkg/webui | - |
| 649 | PASS | go:pkg/webui, py:test_stems_identity_qml.py, py:test_stems_console_pin_qml.py, py:test_stems_console_page.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 650 | PASS | go:pkg/analyzer | + deck step (recorded when the row shipped; not repeated in this release) |
| 651 | PASS | go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 652 | PASS | py:test_ui_mod.py | - |
| 653 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 654 | PASS | py:test_ui_mod.py | - |
| 655 | PASS | go:pkg/webui, py:test_stems_console_page.py | - |
| 656 | PASS | py:test_stems_deck_list_qml.py | - |
| 657 | PASS | py:test_ui_mod.py, py:test_stems_deck_list_qml.py | - |
| 658 | PASS | py:test_stems_reanalyze_qml.py | - |
| 659 | PASS | go:pkg/webui, py:test_stems_manager_qml.py | - |
| 660 | PASS | go:pkg/bridge | - |
| 661 | PASS | go:pkg/bridge | - |
| 662 | PASS | go:pkg/bridge | - |
| 663 | PASS | py:test_ui_mod.py | - |
| 664 | PASS | go:pkg/webui, py:test_mods.py | - |
| 665 | PASS | go:pkg/webui, go:pkg/analyzer | - |
| 666 | PASS | go:pkg/webui | - |
| 667 | PASS | py:test_ui_mod.py, test_stems_feature.c | - |
| 668 | NOTRUN | - | layer-switch-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 669 | PASS | go:pkg/mods, py:test_mods.py | - |
| 670 | PASS | go:pkg/webui, test_analysis_takeover.c, test_stems_feature.c | - |
| 671 | PASS | py:test_ui_mod.py | - |
| 672 | PASS | go:pkg/webui, py:test_ui_mod.py | - |
| 673 | PASS | go:pkg/webui, test_edisksd_hook.c | - |
| 674 | PASS | py:test_ui_mod.py | - |
| 675 | PASS | go:pkg/bridge, go:pkg/prolink | - |
| 676 | PASS | go:pkg/enginedb, go:pkg/bridge, go:pkg/offsetengine | - |
| 677 | PASS | go:pkg/analyzer | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestAnalyzeFileFormatsShiftsOverviewOnceOnPositiveTimelineShift |
| 678 | PASS | test_analysis_takeover.c, go:pkg/resourceguard, go:pkg/beatgrid | + deck step (recorded when the row shipped; not repeated in this release) |
| 679 | PASS | py:test_ui_mod.py, test_live_stems.c, test_live_stems_hook.c, test_rt_callback.c, go:cmd/enginex-relay | gate (5.4.0.4); + deck step (recorded when the row shipped; not repeated in this release) |
| 680 | PASS | test_stems_feature.c, go:internal/stems, go:pkg/webui | - |
| 681 | PASS | go:pkg/analyzer, py:test_avdec_stereo.py | - |
| 682 | PASS | go:pkg/webui, py:test_ui_mod.py, test_az04_hook.c, test_rt_callback.c, test_trackgain.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 683 | PASS | py:test_ui_perf.py | - |
| 684 | PASS | py:test_ui_mod.py, go:pkg/providers | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestBeatportRefreshLockHonorsCallerContext_451, TestBeatportLinkVerifyUsesSingleLightweightEndpoint_451 |
| 685 | PASS | py:test_ui_mod.py, go:pkg/providers | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestBeatportPlaylistsOwnOnlyAndCatalogEndpoints_459, TestBeatportSaveStreamReturnsSubscriptionRequiredOn403_459, TestBeatportGatewayBrowseCatalogAndNonStreamingErrors_459 |
| 686 | PASS | py:test_ui_mod.py | - |
| 687 | PASS | go:pkg/analyzer, go:pkg/webui, py:test_ui_mod.py, test_analysis_takeover.c, test_rt_budget.c, test_rt_callback.c, doc-shots overlap JP07/JC11 | - |
| 688 | PASS | py:test_ui_mod.py, test_az04_hook.c, test_stems_feature.c | - |
| 689 | PASS* | go:pkg/webui, py:test_ui_mod.py, test_edisksd_hook.c | doc-shots.sh probe: real-Engine render, not rerun on the final tree |
| 690 | PASS* | go:pkg/webui, py:test_data_bundle.py, test_edisksd_hook.c, go:internal/apfsro/..., go:internal/shadowext4, go:internal/shadowmount | + deck step (recorded when the row shipped; not repeated in this release); test_mount.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 691 | PASS | py:test_ui_mod.py | - |
| 692 | PASS | py:test_stems_deck_list_qml.py | - |
| 693 | PASS | go:pkg/webui, test_az04_hook.c, test_lc6000_usb_hub.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 694 | PASS* | py:test_engine_choice.py | run-home-worker.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 695 | PASS | go:pkg/webui, py:test_ui_mod.py, test_phono_output.c | - |
| 696 | PASS | go:pkg/webui, py:test_ui_mod.py, test_reverb_time.c | - |
| 697 | PASS | go:pkg/webui, py:test_ui_mod.py, test_jog_nudge.c | - |
| 698 | PASS | go:pkg/webui, py:test_ui_mod.py, test_src_mode.c | - |
| 699 | PASS* | go:internal/cli, py:test_ui_perf.py, py:test_ui_mod.py | doc-shots.sh probe: real-Engine render, not rerun on the final tree; stale test name(s), gone before 5.4.0.4 (not removed by this release): TestUIBusyYieldsAndTriggersBoost |
| 700 | PASS | go:pkg/webui, test_hook_features.c, test_rt_budget.c, test_rt_callback.c, test_boot_safety.sh, test_rootfs_overlay.sh | - |
| 701 | PASS* | py:test_gen1_turbo.py, test_rootfs_overlay.sh | + deck step (recorded when the row shipped; not repeated in this release); turbo-stress.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 702 | PASS* | py:test_ui_mod.py, test_dvs_decoder.c, test_dvs_rt.c, test_rt_budget.c, test_rt_callback.c, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release); dvs-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 703 | PASS | py:test_ui_mod.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 704 | PASS | go:pkg/webui, py:test_ui_mod.py, py:test_data_bundle.py, py:test_az01_packer.py, py:test_mods.py, test_qml_cache.c, go:pkg/mods | + deck step (recorded when the row shipped; not repeated in this release) |
| 705 | PASS | test_cfx_454.c, test_flanger_scope.c, test_jet_flanger.c, test_pioneer_selector.c, test_rt_budget.c, test_rt_callback.c, test_stems_feature.c | + deck step (recorded when the row shipped; not repeated in this release) |
| 706 | PASS | py:test_mods.py, test_enginex_rmxd.c, test_rt_budget.c, test_rt_callback.c, build.sh | + deck step (recorded when the row shipped; not repeated in this release) |
| 707 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11, go:pkg/stagelinq/..., go:pkg/tracklist/..., go:pkg/webui/... | + deck step (recorded when the row shipped; not repeated in this release) |
| 708 | PASS | py:test_data_bundle.py, go:cmd/enginex-installer/..., go:internal/datagrow/..., go:internal/installer/... | - |
| 709 | PASS | py:test_ui_mod.py, test_az04_hook.c, doc-shots overlap JP07/JC11 | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 710 | PASS | test_analysis_takeover.c, test_az04_hook.c, test_hook_features.c, test_overview_maxima.c via test_ui_mod.py, test_overview_rgb_3band.c, test_rt_budget.c, test_rt_callback.c, test_stems_feature.c, test_stream_overview.c, test_trackgain.c, test_rootfs_overlay.sh, go:pkg/enginedb, go:pkg/bridge, go:pkg/dbhealer, go:pkg/analyzer, go:pkg/webui | - |
| 711 | PASS* | py:test_mods.py, test_rkb_switch.sh, go:pkg/webui/..., go:pkg/mods/... | + deck step (recorded when the row shipped; not repeated in this release); test_mods_chroot.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 712 | PASS | py:test_ui_mod.py, py:test_ui_mod_bh2.py, py:test_spotify_review.py, doc-shots overlap JP07/JC11, go:pkg/providers | + deck step (recorded when the row shipped; not repeated in this release) |
| 713 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11 | + deck step (recorded when the row shipped; not repeated in this release) |
| 714 | PASS* | go:pkg/webui, go:pkg/prolink, py:test_ui_mod_issue485.py, py:test_ui_mod.py, go:pkg/enginedb | + deck step (recorded when the row shipped; not repeated in this release); doc-shots.sh probe: real-Engine render, not rerun on the final tree |
| 715 | PASS | py:test_ui_mod.py, doc-shots overlap JP07/JC11 | + deck step (recorded when the row shipped; not repeated in this release) |
| 716 | PASS | py:test_ui_mod.py, py:test_ui_perf.py, py:test_settings_copy_ui.py, doc-shots overlap JP07/JC11, go:pkg/webui | + deck step (recorded when the row shipped; not repeated in this release) |
| 717 | PASS | py:test_site_redesign.py, py:test_data_bundle.py, py:test_ui_mod.py, py:test_boot_anim.py, py:test_splash_tool.py | + deck step (recorded when the row shipped; not repeated in this release) |
| 718 | PASS | go:pkg/enginedb | stale test name(s), gone before 5.4.0.4 (not removed by this release): TestPQTZConstantBPMCollapsesToTwoAnchors |
| 719 | PASS | go:pkg/enginedb, go:pkg/webui, go:pkg/bridge, go:pkg/rbstate | - |
| 720 | PASS | go:internal/cli, go:pkg/webui, py:test_instant_double.py, py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 721 | PASS | py:test_ui_mod.py, go:pkg/webui | - |
| 722 | PASS | go:pkg/webui, py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 723 | PASS | py:test_ui_mod.py, go:pkg/webui | gate (5.4.0.4) |
| 724 | PASS* | py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); fx-led-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 725 | PASS* | py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); fx-led-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 726 | PASS* | test_color_fx_hook.c, test_color_fx_new.c | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); test_colorfx_native.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree |
| 727 | PASS* | test_color_fx_new.c, test_rt_budget.c, test_rt_callback.c | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); test_colorfx_native.c: FX driver of test_fx_selector_sandbox.sh (real-Engine sandbox), not a standalone test; run by the Color FX lane and its reviewer on the lane head, not rerun on the final tree |
| 728 | PASS | py:test_ui_mod.py, py:test_ui_perf.py | - |
| 729 | PASS | py:test_ui_mod.py | - |
| 730 | PASS | py:test_data_bundle.py, py:test_boot_anim.py, py:test_splash_tool.py, test_bootvid_hook.c | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 731 | PASS | py:test_data_bundle.py, go:cmd/enginex-installer | gate (5.4.0.4) |
| 732 | PASS | py:test_data_bundle.py, go:internal/installer/ext4 | - |
| 733 | PASS | go:internal/installer/ext4 | - |
| 734 | PASS | py:test_data_bundle.py | - |
| 735 | PASS | py:test_data_bundle.py | - |
| 736 | PASS | py:test_data_bundle.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 737 | PASS | py:test_data_bundle.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 738 | PASS | go:pkg/webui, py:test_data_bundle.py | - |
| 739 | PASS | go:pkg/webui | - |
| 740 | PASS | py:test_ui_mod.py, test_rootfs_overlay.sh | - |
| 741 | PASS | test_boot_safety.sh | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 742 | PASS* | py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); dvs-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree; jog-scratch-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 743 | PASS* | py:test_ui_mod.py | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release); jog-scratch-sandbox.sh: real-Engine sandbox script, last run when its row shipped (lane review for 5.4.0.4 rows); not rerun on the final tree |
| 744 | PASS | go:pkg/bridge | real-deck step OWED (row new or changed in 5.4.0.4; no deck run in this release) |
| 745 | PASS | py:test_ui_mod.py | - |
