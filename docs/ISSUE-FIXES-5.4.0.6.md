# EngineX OS 5.4.0.6 Release and Issue Fix Record

- **Published**: not published yet.
- **Release tag in the manifest**: `v5.4.0.6` (new version; `newerVersion` sees `5.4.0.6` as newer than `5.4.0.5` and every `v5.4.0.5-rN`).
- **Scope**: `v5.4.0.5-r10` → `v5.4.0.6`. For decks on an earlier 5.4.0.5 build it also carries every r2 to r10 change (see `docs/ISSUE-FIXES-5.4.0.5.md`).
- **Build commit**: pending.
- **Rollback point**: tag `v5.4.0.5-r10`.
- **Artifacts**: 20 release artifacts (`16 *-Update.img` [8 Gen-1 + 8 Gen-2] + `4 EngineX-Installer-5.4.0.6-*`), plus `RELEASE-TAG.txt`, `SHA256SUMS.txt` and `SHA256SUMS.txt.sig` (23 files).
- **Signature**: pending.

---

## 1. Change & Issue Fix Summary (`v5.4.0.5-r10` → `v5.4.0.6`)

The user-visible text is in the GitHub Release notes for `v5.4.0.6`. Row numbers refer to the integrated regression checklist.

| Topic / Issue | Scope | Regression row | Commit | Real-deck status |
| --- | --- | --- | --- | --- |
| **#571, second generation: a press of VIEW counts from the EngineX picture on, not only in the last three seconds** | `rootfs-overlay/etc/enginex/engine-ui-guard`, `tools/az01-packer/build-data-bundle.py`, `tests/test_computer_mode_start.sh` | 1357 | 51304c0c2, 0fbe83caf, c04841a93, 4178b24aa, f1376561f | `With VIEW` on a Mixstream Pro Go |
| **#506, a deck beside a turning control record says why it does not follow** | `tools/dvs/dvs_why.h`, `tools/dvs/dvsd.c`, `pkg/webui/dvs_log.go`, `pkg/webui/logs.go`, `pkg/webui/ui_settings.go`, `pkg/webui/index.html`, `tools/ui-mod/build_packs.py`, `tools/ui-mod/i18n.tsv` | 1358 | 0ae87819c, afc7540b8, aa3636b55 | what the owner's CH4 is like the next time |
| **#579, our beats reach a CDJ with the sound, after every PLAY and on every model** | `pkg/webui/link_unit.go`, `pkg/webui/link_unit_test.go`, `pkg/webui/shadow.go`, `tools/ui-mod/build_packs.py`, `tools/ui-mod/test_beat_place.py`, `tools/az01-packer/link-beat-check.py`, `tools/az01-packer/test_ui_mod.py` | 1359 | 8af6e05e2 | a unit's own sound card beside a CDJ's: the 11 ms (32-bit) and 4 ms (64-bit) between picture and sound are measured on the bench |
| **#579, SYNC on a deck of ours follows a CDJ that is MASTER** | `pkg/prolink/follow.go`, `pkg/prolink/follow_test.go`, `pkg/prolink/export.go`, `pkg/webui/link_follow.go`, `pkg/webui/link_follow_test.go`, `pkg/webui/link_unit.go`, `pkg/webui/shadow.go`, `tools/ui-mod/build_packs.py`, `tools/ui-mod/test_link_follow.py`, `tools/az01-packer/link-beat-check.py` | 1360, 1361 | 8a9571ee3 | a CDJ on a table (its owner has not tried it); two units of ours together with a CDJ; Sync Mode Bar beside the player's own software (measured in the simulation only) |
| **#579, beats of a CDJ that come all at once do not move a deck (test)** | `pkg/prolink/follow_test.go` | 1360 | b795b66e3 | nothing |
| **#579, the answers in the test are those of a CDJ-3000's software, not of a player on a table (wording)** | `pkg/prolink/dbcategories.go`, `pkg/prolink/dbcategories_test.go`, `pkg/prolink/prolink_test.go`, `pkg/prolink/testdata/cdj3000-answers.json` | - | 274d2467e | nothing |
| **playalong: a song of the DJ's own server, NetEase or SoundCloud is on the deck while it still comes in, with its hot cues, loops, SYNC and jumps** | `pkg/webui/play_along*.go`, `pkg/analyzer/coming.go`, `tools/ui-mod/play_along.h`, `tools/ui-mod/engine_ui_hook.c`, `pkg/webui/jobs.go`, `pkg/webui/tidal_gateway.go`, `pkg/providers/line_retry.go` | 1362–1367, 1371, 1372, 1375 | 7c2d5fb33, 5d8196e75, be3f42200, 13ae4a741, tests b3d844ff7, 1c1670a75 | a real unit on a slow Wi-Fi with SoundCloud, NetEase or a server |
| **playalong: a deck says when the network is slower than its song, or when the rest of a song did not come in** | `tools/ui-mod/build_packs.py`, `tools/ui-mod/i18n.tsv`, `pkg/webui/ui_settings.go` | 1369 | f6c7a4062 | the words on a unit |
| **playalong: a page that a server sends instead of a song is not kept as one** | `pkg/providers/selfhosted.go`, `internal/soundfile/sound.go`, `pkg/webui/jobs.go` | 1368, 1373 | 7872869e7, b0e0e42e8 | a server that answers with a sign-in page |
| **playalong: a song's cover is fetched beside the song and not behind it** | `pkg/webui/tidal_gateway.go` | 1370 | 11cbef2e3 | none |
| **playalong: a song whose analysis came after it had been played has it in the history** | `pkg/dbhealer/history_analysis.go`, `pkg/dbhealer/db.go`, `internal/cli/guardian_edits.go` | 1374 | fa7165836, 4d8615733 | the history of a unit that plays new songs from a server |
| **Auto Mix says which fader it is waiting for** | `tools/ui-mod/auto_mix.qml`, `tools/ui-mod/build_packs.py`, `tools/ui-mod/i18n.tsv`, `tools/az01-packer/auto-mix-driver.py` | 1376 | 3adbd59a8, f88f1434a, f80470e56, 9558bf38f | the line on a unit with a mixer |
| **A song that starts while one of our loads is on its way keeps playing (#536)** | `tools/ui-mod/engine_ui_hook.c`, `tools/ui-mod/build_packs.py`, `docs/remote-load-api.md`, `tools/shadow-twin/check_locked_deck.py` | 1377 | 4c972770c, 0ecb1907f | the slow stick on a unit |
| **#587, Open Decks Manager by AEON for all 16 models, in the Mod list** | `docs/mods/src/open-decks/`, `docs/mods/registry.json`, `tools/mods/build_official_mods.py`, `tools/shadow-twin/check_open_decks.py`, `tools/shadow-twin/twin.py` | 1378 | 15593bb7f | the other models than SC LIVE 4 |
| **A rekordbox stick that is full to its last MB shows its songs, from a library on the unit** | `pkg/bridge/noroom.go`, `pkg/bridge/mount.go`, `pkg/bridge/writeback.go`, `internal/cli/rbbridge.go`, `internal/cli/rbbridge_import.go`, `tools/edisksd-hook/edisksd_hook.c`, `pkg/webui/media_prompt.go`, `tools/ui-mod/build_packs.py`, `tools/ui-mod/i18n.tsv` | 1379–1385 | 351294e3b, e41023a93, 046d94737, 8e6fd5f53 | a stick filled up on a computer: songs, a hot cue, Eject, again; then with room |
| **A damaged number of cues or loops is an error and never fewer cues** | `pkg/enginedb/display.go`, `pkg/enginedb/enginedbtest/damaged.go`, `pkg/webui/hotcues.go` | 1386, 1387 | a651b73fc, 0051b44de | none |
| **Loading a song and ejecting adds no memory cue to rekordbox's files** | `pkg/bridge/writeback.go` | 1388 | 5ca359ac8 | a real rekordbox 7 stick with a song without a grid and a memory cue |
| **A Stems FX pad press while the deck reads a block keeps its echo** | `tools/ui-mod/engine_ui_hook.c`, `tools/ui-mod/test_stem_fx_hook.c` | 1389 | ef1b8330e | by ear on a unit |
| **discussion 554, Track Gain on Load: readings found again after a new export; FAT32 and the time zone; a pulled card** | `pkg/analyzer/loudness_byfile.go`, `loudness_sidecar.go`, `pkg/webui/track_gain_refind.go`, `track_gain_queue.go`, `track_gain_backfill.go`, `track_gain_drive.go` | 1390–1392 | 4137d6b77, d6c8d30f2 | an SC LIVE 4 whose card was exported anew |
| **Linked players: a lane stays while the other player's screen is busy (found in simulated DJ sets)** | `pkg/webui/shadow.go`, `engine_watch_linux.go`, `tools/shadow-twin/dj_set.py` | 1393 | 47fc4cbdb, 12943a06b, 2f5b180dd, 13c7127aa | none reported by an owner |
| **#590, Auto Mix: a deck whose song was played before is free; SYNC lit by the DJ; one line in the log** | `tools/ui-mod/auto_mix.qml`, `pkg/webui/auto_mix.go`, `tools/az01-packer/auto-mix-driver.py` | 1394–1396 | e32afa06b, 6ff9ba7f2 | its reporter's Mixstream Pro Go |
| **A drive that is missing from Source, a song without its cues after a load while the drive was out (found while hunting)** | `tools/ui-mod/engine_ui_hook.c`, `tools/az01-packer/*-sandbox.sh` | 1397 | 52f34f0d2, f18d81db3 | none reported by an owner |
| **Loudness values found again by the file: only for their own songs, and measured at the first LOAD (discussion 554; found by the last reading)** | `pkg/webui/track_gain_refind.go`, `track_gain_queue.go`, `pkg/analyzer/loudness_*.go` | 1398–1399 | 234be1a9c | none reported by an owner |
| **A damaged beat grid or overview no longer takes the unit down** | `tools/ui-mod/field_guard.h`, `engine_ui_hook.c` | 1400 | 897b372e8, ac1ba65c8, bc8ca4985, f994199d0, 097ceede4 | none reported by an owner |
| **Loudness values: a new library on a known card is seen at once (discussion 554; found by the public tests)** | `pkg/webui/track_gain_drive.go` | 1401 | 4035397fb | none reported by an owner |
| **Loudness values found by the file: once heard, no other unit measures them again (discussion 554)** | `pkg/analyzer/loudness_drive.go` | 1402 | 892d9ead8 | none reported by an owner |
| **#517, Automix DJ 3.3.2 by Loris Linic in the Mod list** | `docs/mods/packages/automix-go-3.3.2.tar.gz`, `docs/mods/registry.json`, `tools/mods/build_official_mods.py`, `docs/mods/test_mods.py` | 1403 | 78fc37106, b07539510, 1dd78f60b | a real PRIME GO, by its author |
| **The Mods' packages are rebuilt and compared by the automatic tests** | `internal/soundfile/sound.go`, `pkg/providers/selfhosted.go`, `tools/dev/suites.py` | 1404 | 0fc14d7c8 | - |
| **#506, #333: Key Lock on a record holds through dust, pops and a run-down; SLIP the same** | `tools/ui-mod/dvs_run.h`, `tools/ui-mod/dvs_slip.h`, `tools/ui-mod/engine_ui_hook.c` | 1405 | cad97351b | the reporters' PRIME 4 and PRIME 4+ |
| **#506: with DVS on Deck 1 to 3 of PRIME 4 / 4+ the level stays while mixing** | `tools/ui-mod/master_limiter.h`, `tools/ui-mod/mixer_inputs.h`, `pkg/webui/index.html` | 1406 | fcd820b1d | the reporter's PRIME 4 |
| **#506: and the headphones are as loud as ever at the end of Headphone Gain** | `tools/ui-mod/mixer_inputs.h`, `tools/ui-mod/engine_ui_hook.c` | 1407 | 0676ed6ee | the reporter's PRIME 4 |
| **#506: the log says when the screen stood still, and why** | `tools/ui-mod/screen_gap.h`, `tools/ui-mod/engine_ui_hook.c`, `pkg/webui/logs_export.go` | 1408 | 712b517b5 | the reporter's PRIME 4 |
| **A loaded song keeps its small waveform in the list of a rekordbox stick (found on the way to discussion 567)** | `tools/ui-mod/build_packs.py` (`Overview.qml`) | 1409 | a24bd2556, b3a2adc36 | nobody has reported it |
| **Discussion 567: a rekordbox stick's list on the linked player has its small waveforms** | `pkg/bridge/listwave.go`, `pkg/webui/rekordbox_list_wave.go`, `tools/ui-mod/rekordbox_browse.h`, `tools/ui-mod/rekordbox_list_link.h` | 1410–1413 | c8e938d21, aff8eb563, a3274ad85, 7868de7de, 660ca7a9a, 3f063ed84, 1f94e0167 | two linked units, the reporter's SC6000s |
| **Discussion 567: every unit knows its own Engine Link id from its screen, so a console with the stick answers without Console linking** | `tools/ui-mod/build_packs.py`, `pkg/webui/ui_settings.go` | 1414 | 8232d8fb7 | a console with a stick and a second unit |
| **#583: `Deck Role` 1 and 2 in the two-deck view keep both layers** | `tools/ui-mod/build_packs.py` (`FOUR_DECK_ENTRIES`) | 1415 | 461e46cd9 | the reporter's two SC6000M with an X1850 |
| **A song with a cover on a rekordbox stick is written into History (found beside discussion 567; our own fault since `v5.3.0.5-r2`)** | `tools/ui-mod/rekordbox_browse.h` | 1416 | 62f642224, 299a7fc6c | play three songs with artwork from a rekordbox stick for a minute each: all three are in History; nobody has reported it |
| **An SC5000 / SC6000 announces itself on the network when its software can answer, so an X1800 / X1850 that is already on gets tempo and beats of a player that was started or restarted (#583; an official bug)** | `tools/ui-mod/engine_ui_hook.c` (`hook_sendmsg`, `QApplication::exec`; the four players), `tools/ui-mod/hook_features.h` (`link-ready`), `pkg/webui/hook_features.go`, `pkg/webui/index.html` | 1417 | 7781c6075, cb572f2ab, 8b45c63d1 | the owner of a real X1850 is asked to restart both players beside the running mixer |

## 1b. Deferred to the next update

Nothing recorded yet.

---

## 2. Verification & Release Gate Results

### 2.1 Automated suites

| Suite | Result | Notes |
| --- | --- | --- |

### 2.2 Regression checklist walk

Pending; per row in Appendix A.

### 2.3 Upgrade gates (`v5.4.0.5-r10` → `v5.4.0.6`)

| Gate | Model | Result | Notes |
| --- | --- | --- | --- |

### 2.4 Final images and splash

| Check | Result |
| --- | --- |

---

## 3. Release Artifacts SHA-256 (`v5.4.0.6`, 20 Artifacts + `RELEASE-TAG.txt`)

| File | SHA-256 |
| --- | --- |

---

## 4. Physical verification scope

No real unit has run 5.4.0.6. The rows that need a real deck stay open.

## 5. Issues commented or closed

| Issue | Action |
| --- | --- |

## 6. Build-host cleanup

Pending.

---

## Appendix A. Regression checklist walk, per row

| Row | Status | Evidence in this run (final tree) | Notes |
| --- | --- | --- | --- |
