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
| **#517, Automix DJ 3.3.2 by LoxlC in the Mod list** | `docs/mods/packages/automix-go-3.3.2.tar.gz`, `docs/mods/registry.json`, `tools/mods/build_official_mods.py`, `docs/mods/test_mods.py` | 1403 | 78fc37106, b07539510, 1dd78f60b | a real PRIME GO, by its author |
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
| **A temporary file of the streamed songs' list no longer stays behind after a power cut (found by ourselves)** | `pkg/deemixclient/fetch.go` | 1418 | 96880e236 | nobody has reported it |
| **#592: Stems from the Folder view found no song (the list's numbers went to the queue); found by the file in the drive's library instead, imported first if needed, with a sentence when it cannot be done** | `tools/ui-mod/build_packs.py` (`scStemFile`), `pkg/webui/tidal_gateway.go` (`stemsTrackID`), `tools/ui-mod/i18n.tsv` | 1419 | 612c41d2a, 609cffa69, d46ff4eda, 7ab7d9f88, be55e8cb2 | the reporter's PRIME 4+ (SD card and internal SSD) |
| **#464: with Key Lock on and the tempo a hair above 0 the clean track sound was 3.4 cents flat and rough: the stretcher is asked for a key higher by that hair and leaves the song as it is** | `tools/ui-mod/engine_ui_hook.c` (`keylock_key`, `hook_keylock_stretch`, `hook_keylock_tempo`), `tools/ui-mod/keylock_curve.h` | 1420 | d94d55140 | an SC5000M, the measurement of the report once more |
| **#591: Serato hot cues and saved loops from MP3 tags into the drive's library, on the Traktor import page (`Traktor` or `Serato`)** | `pkg/serato`, `pkg/id3tag` (ID3 reading shared with `pkg/traktor`), `pkg/enginedb/serato_import.go`, `pkg/offsetengine` (Serato timeline), `pkg/webui` | 1421 | f2bb07229, 61c764efb, f3fce07e8, fafba5b4b | the reporter's PRIME 4+ |
| **#593: a Stems removal that does not count says why (reason on the request, `detail`, one line in each log) instead of "the deck did not answer"; why the reporter's removal does not count is not known** | `pkg/webui/stems_manager.go` (`stemsVerifyProblem`, `stemsNoteCheck`), `tools/ui-mod/build_packs.py` (`scMgrVerify`, `scReTimeout`, `scMgrReport`), `pkg/webui/index.html`, `tools/ui-mod/i18n.tsv` | 1422 | e853a984d | a PRIME 4+ with an SD card library and an internal drive |
| **#593: a second try within a minute of a failed Recalculate or Delete asks again whether the files are gone** | `tools/ui-mod/build_packs.py` (`scMgrCheckRemoved`) | 1423 | 2017a068b | found on the bench; not the reporter's five tries (155 s or more apart) |
| **#505, #591: the import page's drive menu stood on `NAS` although a drive was plugged in** | `pkg/webui/index.html` (`renderDrives`) | 1424 | 44e37f5a4 | - |
| **#589: Mic FX (reverb, echo on the beat) on the three Mixstreams** | `tools/ui-mod/engine_ui_hook.c` (`mic_fx_site`, `mic_fx_process`), `tools/ui-mod/build_packs.py` (`scHasMicFx`), `pkg/webui/ui_settings.go` (`MicFX`) | 1425 | 2643f88f5 | a real Mixstream Pro Go (the reporter's): by ear, and that the microphone is where Engine reads it |
| **#589: no second effect where the mixer has no second microphone** | `tools/ui-mod/engine_ui_hook.c` (`mic_fx_process`) | 1426 | 6c764fc10 | - |
| **#593: a Stems removal that Engine does not answer says what Engine was doing.** (Until the code check it also set Engine's job controller going again; taken back: only Engine's own Turn Off stops it, and no unit ever showed it) | `tools/ui-mod/build_packs.py` (`scReJobState`, `scReTimeout`, `scMgrReport`), `pkg/webui/stems_manager.go` (the result's `detail`) | 1427 | 2611dddae | a PRIME 4+ with an SD card library and an internal drive |
| **#594: the source label beside the Stems icon can be hidden in the Web Console** | `pkg/webui/ui_settings.go`, `pkg/webui/settings_copy.go`, `pkg/webui/index.html`, `tools/ui-mod/build_packs.py` (`StemsIcon.qml`, `scShowStemsSource`) | 1428 | a6e3b55b1 | a real unit: that the title's new place reads well on its screen |
| **#582: shorter Stems FX echo** | `tools/ui-mod/stem_fx.h` | 1429 | 67ade1005 | a real unit, by ear: the length in a mix |
| **#582: the official arrow choice on the 32-bit models with arrows** | `tools/ui-mod/build_packs.py` (`StemFxBehavior.qml`, `scStemsFxArrow`) | 1430 | a273d907b | a real unit with arrow buttons: both choices |
| **#464, Key Lock keeps the key at every tempo, with no second movement after a tempo step; two places where its sound was read beside the memory** | `tools/ui-mod/keylock_turns.h`, `tools/ui-mod/keylock_curve.h`, `tools/ui-mod/keylock_grid.h`, `tools/ui-mod/engine_ui_hook.c` (`keylock_turn`, `hook_keylock_need`, `hook_keylock_curve`, `hook_keylock_place`), `tools/az01-packer/track-sound-driver.py` | 1431 | 14d8ee0b6, 5e6496f24, 7183829ae, aa9d2aa9b, cd7283c81, 16d501f0d, 8883a8c80, 66447f78e, 27307733a, 3583504ef, cf20af892, e3525d7aa, e446ef85a | a tuner on a real unit, and the DJ's ears on long pads with Key Lock |
| **Discussion 567: stars given on the unit go back into both rekordbox libraries of the stick; changed on both sides they are rekordbox's** | `pkg/bridge/writeback.go`, `writeback_files.go`, `stars.go`, `pkg/rekordbox/pdb_rating.go`, `sqlite_write.go`, `pkg/enginedb/library.go`, `pkg/webui/index.html` (the hint) | 1432–1434 | 68214ec8e, 4a68e57c2, b491154ef, d9a409753, 4ac9435a3, 511a5d8b3, b91077f50 | rekordbox on a computer (Update Collection) and a CDJ: whether they take the stars over |
| **#505: `Browse` for the folder of the Traktor / Serato import; the chosen folder is matched as the drive's file system sees it** | `pkg/webui/traktor_folders.go`, `pkg/enginedb/traktor_import.go` (`folderFilter`), `pkg/webui/index.html` | 1435, 1436 | 3b5d0f0bb | the reporter's PRIME 4+ with their own drive or NAS |
| **#578: the Sweep FX and the crossfader do not end Auto Mix** | `tools/ui-mod/auto_mix.qml` | 1437 | 690ee1750 | piatekdamian08-lang (PRIME 4 G2); maintainer's decision 2026-12-27 |
| **#578: Back to Own BPM `Auto` and `2 Bars`, Auto Mix Length `16 Bars`** | `pkg/webui/auto_mix.go`, `tools/ui-mod/auto_mix.qml`, `tools/ui-mod/build_packs.py` | 1438 | 0681de5e4 | maintainer's decision 2026-12-27 |
| **#578: Auto Mix Style `EQ`** | `tools/ui-mod/auto_mix_eq.h`, `tools/ui-mod/auto_mix.h`, `engine_ui_hook.c` (`auto_mix_piece`, `auto_mix_one`), `pkg/webui/auto_mix.go` | 1439 | 802a489de | maintainer's decision 2026-12-27; order of the mix by @LoxlC |
| **#578: a deck emptied or reloaded on its way back keeps no in-between tempo (since r8)** | `tools/ui-mod/auto_mix.qml` (`scAmWaysLeft`, `scAmWayBack`) | 1440 | 5e87d52cd | found by the real-Engine cases `back` after `tempo`; the base does the same |
| **#595: Sync Guard Tolerance let half and double time pairs through, which Engine plays at +100 % or -50 %** | `tools/ui-mod/build_packs.py` (`scSyncGuardBlocks`, `scMainSyncGuardBlocks`, `scSyncGuardBlocksLoad`) | 1441 | 90fa7462b | found by @djkavika (PRIME GO); official and ours measured side by side on JP11 and JP21 |
| **#470: a streamed song keeps its hot cues, cue point, loops and grid when it is loaded with its Stems** | `pkg/webui/stems_carry.go`, `stems_carry_sound.go`, `stems_lists.go`; `tools/ui-mod/stems_carry.h`, `engine_ui_hook.c` | 1442 | f4d34fa27, 6e8c89e88, cee3bcd38 | the reporter's PRIME GO+ with real TIDAL |
| **#578: the song that is ready on a free deck is the next one, from where the DJ left it** | `tools/ui-mod/auto_mix.qml` (`scAmTheirs`, `scAmPrepared`), `pkg/webui/auto_mix.go` (`planFrom`) | 1443 | 7233ba045 | maintainer's decision 2026-12-27 |
| **#578: Auto Mix Style `EQ Light`** | `tools/ui-mod/auto_mix_eq.h` (`sc_am_bass_of`), `tools/ui-mod/auto_mix.h`, `pkg/webui/auto_mix.go` | 1444 | ea9335b4a | maintainer's decision 2026-12-27 |
| **#590, #578: Auto Mix Range** | `tools/ui-mod/auto_mix.qml` (`scAmWiden`, `scAmRangesBack`), `pkg/webui/auto_mix.go`, `tools/ui-mod/build_packs.py` | 1445 | bbd9a54d4 | maintainer's decision 2026-12-27 |
| **#545: Delete Stems for streamed songs, on the held song and in a service's `Stems` list** | `pkg/webui/stems_streamed.go`, `stems_manager.go` (`stemsDeckResult`), `tools/ui-mod/build_packs.py` (Track Info, swipe, `scReStreamed`) | 1446 | 92126f6c8..35098cb77 | wish of an SC LIVE 4 owner (discussion 554) and the maintainer's order of 2026-12-27 |
| **The linked player got nothing of rekordbox's by file: the drive's name on the network has its socket behind the label** | `pkg/webui/rekordbox_link_file.go` (`volumeFile`), `pkg/webui/shadow_wave.go` | 1447 | 34c92d033 | the maintainer's two SC5000 (log of 2026-12-27) |
| **#579: the list of streamed songs for a CDJ is made anew when only their number changed** | `pkg/webui/cdj_streams.go` (`stampOf`) | 1448 | 9ecc225f5 | - |
| **#506: a known record is not called "not recognised" for a moment without a place** | `pkg/webui/index.html`, `pkg/webui/console_dvs_status_test.go` | 1449 | f2cd94936 | ArthurEschner (PRIME 4) |
| **The log line about a gap in the sound says at which clock the processor ran** | `tools/ui-mod/sound_gap.h`, `tools/ui-mod/engine_ui_hook.c` | 1450 | 63ecd5cd3 | the next log of a unit with a gap |
| **A slow rekordbox stick in the other player: its rows have as long as those of a stick in this player** | `pkg/webui/rekordbox_link_ondemand.go`, `tools/ui-mod/rekordbox_stage.h` | 1451 | 4d8796f51 | the maintainer's two linked SC5000 |
| **#470: the corrected beat grid stays on the copy with Stems at its first load (Engine's loader could read the copy before it was filled)** | `tools/ui-mod/engine_ui_hook.c` (`rbx_bind_text`), `tools/ui-mod/stems_carry.h` | 1452 | 0e7050b9f | the reporter's PRIME GO+ |
| **#470: what the DJ sets on the copy with Stems is on the streamed song again after Delete Stems, and follows it again** | `pkg/webui/stems_carry_pairs.go`, `stems_carry.go`, `stems_manager.go`, `tools/ui-mod/stems_carry.h` | 1453 | cb1b1d03f, 102b30288, 9e0a282eb | the reporter's PRIME GO+ with real TIDAL |
| **Linked players: the shadow deck's large waveform is the one of the player that plays the song (the maintainer's two SC5000; only some songs)** | `pkg/webui/shadow_wave.go`, `shadow_engine_wave.go`, `shadow_analysis.go`, `shadow.go`, `pkg/enginedb/peaks_guess.go`, `tools/ui-mod/engine_ui_hook.c` (`wf_fill_copy`), `wave_share.h` | 1454 | d3616d671, 6702ba470, e42bd71c2 | the maintainer's two SC5000 with the songs of 27 December |
| **Auto Mix: a screen that stands still for a moment no longer takes a transition off the beat or leaves two songs playing; a new streamed song is no hand; a song loaded where another one ran out is not left out (discussion 554: streamed songs that were not beatmatched at first; found on the bench)** | `tools/ui-mod/auto_mix.qml` (`scAmTick`, `scAmKeepBook`, `scAmArmed`, `scAmMix`, `scAmClose`, `scAmHush`, `scAmBeforeTold`) | 1455–1457 | a279e08d2, bad6590bd, 88dc5860b, 4c6790fd9 | the reporter's SC LIVE 4: whether this was the reason there; the log of the next version says it for each mix |
| **The knob and BACK on every window: Instant Double of a player, recording, lighting, Engine Connect, sign-ins, sort menu (the maintainer's SC5000: "tapping the knob does nothing, and the back button does nothing either")** | `tools/ui-mod/build_packs.py` (`ScRemoteDeckPicker`, `ScAnyWindow`, `scPickMarked()`, `scCloseWindow()`), `tools/az01-packer/ui-monkey-probe.qml` | 1458 | 7a07b8206, b40602b90 | the maintainer's SC5000 |
| **The start film of the first generation comes to its end (the maintainer's SC5000: "only displays the first few seconds and never plays through to the end")** | `rootfs-overlay/etc/systemd/system/enginex-start-film.service`, `tools/bootvid/start_film.h`, `tools/ui-mod/bootvid_hook.h`, `splash_anim.py`, `build_packs.py` (`SPLASH_STAYS`), `tools/az01-packer/build-release.sh` | 1127 | 63d45e9ff | the maintainer's SC5000: film the start from power-on to the decks |
| **The on-screen keyboard has ě and ů (an owner's PRIME 4+: "Only ě and ů are missing")** | `tools/ui-mod/build_packs.py`, `tools/ui-mod/keyboard_layouts/en_US/main.qml` | 1459 | b12bf82ec | an owner's PRIME 4+ |
| **`start-stems.sh`: Stems for a drive, question by question (written by jacekruf, PRIME 4 G2)** | `tools/stems/start-stems.sh`, `tools/az01-packer/build-installer.sh` | 1460 | c2e44cc74 | an owner's Linux computer |
| **The rating window says what made the Stems, and in which quality (asked for by apiccione76, SC LIVE 4)** | `tools/ui-mod/build_packs.py` (Track Info), `pkg/webui/tidal_gateway.go`, `pkg/webui/deck_track.go` | 1461 | 671e45195 | not yet on a unit |
| **A Traktor record of the second generation runs evenly and at its speed, and its place is right, also straight from the cartridge on a microphone input (mazyngaz, PRIME 4 and PRIME 4+: "wow and flutter")** | `tools/ui-mod/dvs_motion.h`, `tools/ui-mod/dvs_curve.h`, `tools/dvs/dvs_decoder.c`, `tools/dvs/tc_synth.h`, `tools/ui-mod/engine_ui_hook.c` | 1462–1463 | 721afe0df | not yet on a unit |
| **The log of a PRIME 4 / 4+ says how its mixer stands (ArthurEschner: CUE of a channel on LINE heard at the Main output; its cause was not found, and nothing you hear changes)** | `tools/ui-mod/mixer_inputs.h`, `tools/ui-mod/engine_ui_hook.c`, `rootfs-overlay/etc/enginex/engine-ui-guard` | 1464 | 05b9221c2, 0bcd8e576, 59b80537f | not yet on a unit |
| **A re-release has its number in the names of its files, and the installer picks the file that its signed list names (apiccione76)** | `tools/az01-packer/{build-release.sh,build-installer.sh,build-data-bundle.py,check-release-manifest.sh}`, `cmd/enginex-installer/main.go`, `tools/site/release_links.py`, `docs/site/content.js`, the three READMEs | 1465–1466 | c1c5cd9bc | tried on the official software of three models, not on a unit |
| **Insertions of drives with normal and very large libraries: what was in order is not looked at again, edits always go in, a check that cannot end is not begun every time** | `pkg/dbhealer/{checked,db,performance,own_analysis,artwork,paths,snapshot}.go`, `pkg/enginedb/pending.go`, `pkg/rbstate/readahead.go`, `docs/engine-guardian.md` | 1467–1469 | 249beca0d, efda03972 | measured on a slowed drive with the unit's own program, not on a unit |
| **Quick playlist switching with three buttons at the top of the library, like the G2 (asked for by a PRIME 4 owner and a second owner, #601)** | `tools/ui-mod/build_packs.py` (PLAYLIST_BUTTONS, status bar of the library), `pkg/webui/ui_settings.go`, `settings_copy.go`, `index.html`, `tools/ui-mod/i18n.tsv` | 1470–1472 | 2861dd917, 9fc2873f1, 392982c13 | not yet on a unit |
| **The lane of a resting deck of the other player went on saying OFFLINE after this player's own screen had been busy (the maintainer's two SC5000: "it still shows as disconnected. If I go back out and come back in, it shows connected again")** | `tools/ui-mod/build_packs.py` (`SHADOW_LAYER`), `tools/shadow-twin/check_offline_mark.py` | 1473 | 784582b88 | the maintainer's two SC5000 |
| **The newer models' clock came down to 1.2 GHz since 5.3.0.5-r2, which nobody had decided for them (found while looking for the reason of the gaps on an SC LIVE 4, discussion 554)** | `rootfs-overlay/usr/local/bin/enginex-perf-tune` | 1474 | d4570ba50 | the owner's SC LIVE 4 |
| **Two Mods on one screen: one Mod's start and stop step was lost (found while trying the community Mod Track Tags beside others, #603)** | `internal/qmlpage/carry.go`, `pkg/mods/carry.go` | 1475 | 744cba23b, 070368a05 | not yet on a unit |
| **With Show Linked Player on, a player's Shift + Eject unloaded nothing** | `tools/ui-mod/build_packs.py` (the pack's `Media.qml`) | 1476 | c718021d6 | the maintainer's SC5000 |
| **The knob stood in the empty list of a linked player that had gone or restarted (official fault, 1 of 6 tries on the official software, too)** | `tools/ui-mod/build_packs.py` (the pack's `EmbeddedFocusAreaStateProperty.qml`), `docs/OFFICIAL-BUGS.md` | 1477 | 4c6b392f3 | the maintainer's two SC5000 |
| **Auto-Gain got +9 dB for every song on PRIME 4 and 4+, and less of the same on PRIME 2, GO, GO+, SYSTEM ONE and the Mixstream Pro Go's speakers** | `tools/ui-mod/master_limiter.h`, `tools/ui-mod/engine_ui_hook.c` (`auto_gain_full_of`) | 1478 | b1b877c8e, 00a7d7518 | a PRIME 4 and a PRIME 2 |
| **Auto-Gain pulled up the end of a song that fades out** | `tools/ui-mod/master_limiter.h` | 1479 | 3038092db | any unit with a mixer |
| **Auto-Gain took back what MASTER, Booth, the headphone knob and the speakers' level turned down** | `tools/ui-mod/engine_ui_hook.c` (`install_gain_knobs`) | 1480 | 372d22849, 00a7d7518 | an SC LIVE 4 |
| **A PX delay time in milliseconds came too early with Spiral and Pitch Echo** | `tools/ui-mod/pioneer_ms.h` | 1481 | 40b9cf89c | a PRIME 4 |
| **Apple Music (EngineX) played nothing without a helper program** | `pkg/webui/jobs.go` (`acquireAppleMusic`), `pkg/webui/tidal_gateway.go` | 1482 | 8797351ab | not yet on a unit |
| **The wrong song in a playlist from a drive's fifth insertion on** | `tools/ui-mod/build_packs.py` (`root.scExactId`, `Select.qml`, `TrackList.qml`) | 1483 | dfacb39eb | played in the software of the SC LIVE 4 and the SC5000 at library numbers 16, 40 (and 200); not yet on a unit |
| **Stems, Re-analyze and Delete Stems hit a neighbouring song from a drive's fifth insertion on** | `tools/ui-mod/build_packs.py` (`scExactNumber`, `scExactAddress`, `scReParse`) | 1484 | 942a193fd | played with a finger in the software of the SC LIVE 4 and the PRIME 4 at library numbers 16 and 40, 20 of 20 each; Analyze Playlist and streamed rows by unit tests only; not yet on a unit |
| **The Mod Track Tags 1.0.1 (#603) in the Mod list** | `docs/mods/src/track-tags`, `docs/mods/registry.json`, `tools/mods/build_official_mods.py` | 1485 | 21fe22cbf | on a unit by its author only (SC LIVE 4) |
| **A library that was being written when its drive went is made whole at the next insertion (#336, official fault)** | `pkg/dbhealer/indexes.go`, `pkg/dbhealer/rowcopy.go`, `internal/cli/guardian.go`, `tools/edisksd-hook/edisksd_hook.c`; how Engine writes is unchanged, rekordbox sticks and the unit's internal library are not covered | 1486–1487 | 06d9b932a, 45485d6fe, b9b49420b, ea1f7ab88 | 294 cards cut at every write of one session: 26 damaged before, 2 after one insertion, no value older than before; on a unit not tried yet |
| **`Recalculate` and `Re-analyze` with the Stems list on the unit's screen (#593; our own fault since #549)** | `tools/ui-mod/engine_ui_hook.c` (`stems_aside_note`, `stems_aside_ours`, `stems_old_back`) | 1488 | 43e507929 | the owner's steps in the software of PRIME 4+, SC5000 and PRIME 4: fails before, 4 of 4 after; not on a unit yet |
| **A rekordbox stick that was cut off while its library was written (#336; the first of the two is ours, the second how Engine writes)** | `pkg/bridge/rollback.go`, `pkg/bridge/aside.go`, `internal/cli/rbbridge.go`, `tools/edisksd-hook/edisksd_hook.c`; how Engine writes is unchanged | 1489–1490 | 814def53f, ad51cfa63, 74e93eefa | every write of three sessions cut once, sticks in order after one insertion before and after: update 123 and 168 of 168, first conversion 570 and 576 of 576, a DJ playing 1,058 and 1,082 of 1,111 (songs listed on 1,107); of the other 29: 25 keep a damaged index, page or one song's values behind a complete list, 1 an unreadable library behind an unchanged export, 3 a damaged file system; not on a unit yet |
| **Color FX that click when they begin, or when the knob jumps back to the middle (found by our own sound tests)** | `tools/ui-mod/pioneer_fx.h`, `tools/ui-mod/pioneer_ms.h`, `tools/ui-mod/colorfx/`, `tools/ui-mod/engine_ui_hook.c` (`cfxn_run`) | 1491 | 620764bf7, 73600c802 | tone tests before and after; the real software again after the merge; not heard on a unit |
| **Auto-Gain on SYSTEM ONE goes by a song's level** | `tools/ui-mod/engine_ui_hook.c` (`auto_gain_full_of`) | 1492 | 3a599a137 | measured in the official and in our software; not on a unit yet |
| **Stems from the Folder view and the Stems Manager after many insertions (our own tests)** | `tools/ui-mod/build_packs.py` (`scHighSlot`), `pkg/webui/stems_streamed.go` | 1493 | b99657094, 98ff0d4e7 | real software at library numbers 16 and 40, times on a card of 3,000 songs; not on a unit |
| **Memory held for Engine's blocked crash reporter (found by our own long runs)** | `tools/ui-mod/engine_ui_hook.c` (`telemetry-block`, one site for each program) | 1494 | 70adcd670 | the official software, ours before and ours with the block off side by side; not on a unit |
| **A hot cue lost on two linked players with the same song (#606)** | `tools/ui-mod/build_packs.py` (`scShadowOwnCues`), `pkg/webui/shadow.go` (`ownFile`) | 1495 | a4822265b | the official software, ours before and ours now played the same steps on two linked SC5000: four rounds with the cable out, eleven quick presses, nine calm ones; not on two real units |
| **A Mod switched on in Performance Mode Club started (#606)** | `pkg/mods` (`HoldWhile`), `pkg/webui` | 1496 | 6eee50c7f | tests with a real script; 48 windows of ten seconds recorded while the mode was switched, on four models: no gap in the sound |
| **Web Console: a turntable's reason was gone between two beats (#606)** | `pkg/webui/index.html` | 1497 | 54de1c3a1 | the page's own function with the unit's answers, before and after |
| **Silent Cue did nothing on ten models with a Censor button (#606)** | `tools/ui-mod/engine_ui_hook.c` (`silent_cue_board_for`, `sc_jp24_config`), `tools/ui-mod/build_packs.py` | 1498 | f45fef8d9 | the recorded sound of the real Engine on every model; not on a real unit |
| **Two linked players stayed apart after short network hiccups (#606)** | `tools/ui-mod/engine_ui_hook.c` (`sc_tcp_harden_fd`) | 1499 | 393f82d70 | seen in the 24-hour set, once in 48 breaks; two linked players with their real software through breaks of 3 and 10 seconds: with the limit the pair came apart twice in ten breaks, without it all five short ones left it together (after ten seconds both have MASTER and SYNC is pressed again, official too); 160 connections alone through breaks 16 minutes apart, on Linux 6.12 and 7.2: none ended; not on two real units |
| **A genre, comment or label typed on the unit reached the drive's library only at its next insertion into a unit; an edit that was kept nowhere was called queued (#606)** | `tools/edisksd-hook/edisksd_hook.c` (`save_waiting_edits`), `pkg/webui/queued_edits.go`, `pkg/webui/track_metadata.go`, `tools/ui-mod/build_packs.py` | 1500–1501 | cc9e12daa | played in the real Engine of SC5000, PRIME 4, SC LIVE 4 and PRIME 4 G2 with our mount hook and service: typed, ejected in 0.6 to 0.7 s, the stick read outside the unit has the new genre and nothing waits; pulled instead, it is there after the next insertion; not on a real unit |
| **An import of Traktor or Serato cues while Engine still had the old analysis of a replaced file noted the song as done for good (#606)** | `pkg/enginedb/traktor_import.go` (`applyTraktorJob`) | 1502 | fb87cd3f8 | Go test that fails on the old code; not on a real unit |
| **Two folders of a WebDAV server whose names differ by a percent sign were one folder for the import of cues (#606)** | `pkg/webui/traktor_import.go` (`traktorNASRemotes`) | 1503 | a8cfde89e | Go test that fails on the old code; not on a real server |
| **A song that Engine had analysed without marking it stayed without BPM and key in the History (#606)** | `pkg/dbhealer/history_analysis.go` (`analysedRow`) | 1504 | 243190036 | Go test on libraries made by hand after the real rows; not on a real unit |
| **Auto-Gain's switch moved the level by up to 9 dB from one sample to the next (#606)** | `tools/ui-mod/engine_ui_hook.c` (`hook_master_output`), `tools/ui-mod/master_limiter.h` (`sc_gain_planar`) | 1505 | 83651ecb1 | C tests on the output of the sound callback, 32 and 64 bit; not by ear |
| **A thump every four seconds in Stems that are played while they are made, with Key Lock on (#606)** | `tools/ui-mod/live_stems.h` (`ls_goes_on`, `ls_transition`) | 1506 | 8bf2ba3f4 | measured on the recorded sound of the real Engine of SC5000, SC5000M and SC6000 before; the repair by a C test on a continuous tone over 5 pieces, 9 block sizes and 5 lengths; not by ear on a unit |
| **An answer in the Web Console could reach another stick with the same name, an import could lose its folder, Relocate could include a newly inserted drive and a copy could change destination (#606)** | `pkg/webui/index.html`, `pkg/webui/drive_mount_linux.go`, `pkg/webui/drop.go`, `pkg/webui/relocate.go`, `pkg/rbstate/hold.go`, `pkg/bridge/writeback.go` | 1507–1510 | ded2eae1b, 7f383ccbf | The six page reports no longer reproduce. Two exFAT images with the same label at the same place, one after the other, on the built service. The first upload reached the first drive. Eight stale requests returned 409 and every file on the second drive matched byte for byte after a read-only remount. No physical unit tested |
| **Songs of a NAS with more than 5,000 were not found by the search (#606)** | `pkg/providers/selfhosted_smb.go` (`smbWalkCache`, `smbSearch`), `pkg/providers/webdav_walk.go` (`filenameSearch`) | 1511 | 892ea713b | found in the real Engine of an SC5000 with a NAS of 5,002 songs, the same in r10; the repair by a Go test against a real SMB server; not on a real NAS |
| **#606: a song cued before Auto Mix is chosen started at its Cue point** | `tools/ui-mod/auto_mix.qml` (`scAmPlaces`, `scAmMovedSinceLoad`) | 1512 | 6194876b1 | real SC PRIME 4 and SC6000 software: cued at 30 s, not moved, and a never-analysed song cued at 30 s; not on a real unit |
| **#606: a song previewed for over a minute was loaded over** | `tools/ui-mod/auto_mix.qml` (`scAmKeepBook`, `scAmWasPlayed`) | 1513 | ead48915d | real SC PRIME 4 software: 65 s with the fader down read as not played (65.2 of 65.3 s unheard) and that song came in next; not on a real unit |
| **#606: a tempo set right after a mix was taken back** | `tools/ui-mod/auto_mix.qml` (`scAmGlide`, `scAmClose`, `scAmTempoHanded`) | 1514 | b7d67920f | real SC PRIME 4 software with its panel fader at once and 0.5 s after the mix (95.000 BPM set and still there 9 s later); SC6000 software with a page write; not on a real unit |
| **#606: a mix broken off before it was heard left the next song at the old one's tempo** | `tools/ui-mod/auto_mix.qml` (`scAmBack`, `scAmPitchDue`) | 1515 | 57919a6f2 | real SC PRIME 4 and SC6000 software: paused at once and 0.5 s after SYNC lit, the waiting song played at its own 101 BPM (96 while the mix was set up); not on a real unit |
| **#606: a tempo set by hand after a wide mix was lost at the next load** | `tools/ui-mod/auto_mix.qml` (`scAmRangesBack`, `scAmClose`, `scAmLetGo`, `scAmGlide`) | 1516 | 4732b40ad | real SC PRIME 4 software with its panel fader and SC6000 software with a page write: set by hand on a ±50 % deck, the next song loaded kept it; not on a real unit |
| **A click at the second Stems pad, and a small thump when the last part comes back, in Stems that are played while they are made, with Key Lock on (#606)** | `tools/ui-mod/live_stems.h` (`ls_mix_block`, `ls_stage`, `ls_to_single`, `ls_to_blocks`), `tools/ui-mod/engine_ui_hook.c` (`ls_rt_clear`) | 1517 | d71b18002 | real Engine of SC5000: 10 of 22 pad readings stepped before, up to 12 times the song's own step, none after; not by ear on a unit |
| **Songs that rekordbox has no beat grid for came without their hot cues and loops from a stick with only `export.pdb` (#606)** | `pkg/bridge/cue_fill.go`, `ondemand.go`, `writeback.go`, `pkg/webui/rekordbox_ondemand.go`, `rekordbox_link_ondemand.go`, `tools/ui-mod/rekordbox_stage.h` | 1518 | 26c0f876a, 4630fad4b, 05270fe65, fc0931d62, f21cc0c1f | real Engine of SC5000: pads, CUE point and loop at the same places as in a song with a grid, seven files of the stick unchanged at load, play, eject and insert; one stick with v5.4.0.5-r10 in 24 cases, nothing doubled or lost; not on a real unit |
| **A quiet song about 6 dB too loud for a tenth of a second when Track Gain is switched on over Auto-Gain (#606)** | `tools/ui-mod/master_limiter.h` (`SC_GAIN_GIVEN`), `engine_ui_hook.c` (`tg_gave`, `hook_master_output`) | 1519 | 7cc5c724f | measured in the real Engine of PRIME 4 before: +5.6 to +7.5 dB in 4 of 4 tries; not on a unit |
| **Every short call of EngineX's own program at power-on built 105 text rules it did not need (#606 No. 26)** | `internal/lazyre/`, the files that made a rule at the top level | 1520 | edd6e8465 | measured with the 32-bit program on the test host: own part of the program start 10 ms to 0.5 ms; not on a unit |
| **The second-generation models switched EngineX on slowly after the official start (#606 No. 26)** | `build-data-bundle.py` (`BOOT_ACTIVATE`), `engine-ui-guard` | 1521 | 9349df042, c9074d011, 7f93dc5e3 | whole starts at a quarter of a core, five each: from our hook in the official Engine to our own Engine's, median SC LIVE 4 4.56 to 3.80 s, SYSTEM ONE 4.45 to 3.66 s; safe mode, a new rekordbox stick and four pulled plugs each; not on a unit |
| **The Record screen called a recording saved whose drive had been pulled out (#606, official)** | `tools/ui-mod/build_packs.py` (`RecordingView.qml`), `tools/ui-mod/i18n.tsv` | 1522 | 9c5d33bb8, 5089372b1, 8f0cbd9f4 | in the official software too, 3 of 3; files on the drive read afterwards; not on a unit |
| **With Stems that are still being made a muted part came back at every pass of a loop (#606)** | `internal/stems/live_scheduler.go` (`seek`) | 1523 | ff16140d5, f4c0aed27 | found by the play test on SC LIVE 4 and PRIME 4 G2 software: 269 and 284 ms at every pass of four beats; not on a unit |
| **Hold Echo went on after it was switched off (#606, official)** | `tools/ui-mod/hold_echo_off.h`, `install_hold_echo_off()`; switch `hold-echo-off` | 1524 | ef47d6d2e | the official software does it too; PRIME 4's software before and after; not on a unit |
| **Engine's own filter clicked after it had stood at its far end (#606, official)** | `tools/ui-mod/filter_endstop.h`, `install_filter_endstop()`; switch `filter-endstop` | 1525 | 7e06aec48, 2daa9efb9 | the official software does it too; two models' software before and after; not on a unit |
| **An effect switched on during a LOAD was switched off by FX Off on Track Load (#606)** | `tools/ui-mod/build_packs.py` (`scFxHandEnabledInLoad`) | 1526 | fd82de689 | SC LIVE 4's software before and after; not on a unit |
| **Work at rest without a linked player (#606, final round)** | `pkg/webui/rekordbox_link_ondemand.go` | 1527 | 7d883a7de | counted in PRIME 4's software: 414 file names in 20 s before, none after |
| **Long loops over Stems that are being made (#606, final round)** | `internal/stems/live_scheduler.go`, `internal/stems/live_shm.go`, `pkg/webui/stems_live.go`, `pkg/webui/stems_live_wiring.go`, `tools/ui-mod/build_packs.py` | 1528 | e672bf842 | tests on the code before and after; played on the bench by the tester |
| **SYNC beside a CDJ and loops (#579)** | `tools/ui-mod/build_packs.py` | 1529 | e672bf842 | page test before and after |
| **Stems that are being made and a deck in reverse (#606, final round)** | `tools/ui-mod/engine_ui_hook.c` | 1530 | 790421b22 | hook test before and after on the 64-bit and the 32-bit build; played on the bench by the tester |
| **Work after a LOAD (#606, final round)** | `pkg/webui/track_gain_backfill.go`, `pkg/webui/track_gain.go`, `pkg/webui/stream_overview.go` | 1531 | 4b3b4a9b6 | counted in PRIME 4's software: 11 openings of a library before, 7 after |
| **Library search and capitals (#606 No. 46, official)** | `tools/ui-mod/unicode_like.h`, `tools/ui-mod/engine_ui_hook.c` | 1532 | 7aa5ad2ed | SC5000's and PRIME 4 G2's software: 22 songs each for `Кино`, `кино` and `КИНО`, all 26 letters give the same lists as before; 25,000 songs at a quarter of a core: 0.9 to 1.5 times the time |
| **Room in a first-generation image** | `tools/az01-packer/build-release.sh`, `tools/ui-mod/icons/splash/1280x800/*.jpg`, `tools/ui-mod/icons/splash/800x1280/*.jpg` | 1533 | 5fe2970d1, 634f6dda3 | the pictures decoded with two programs: every pixel the same before and after |
| **The Mod Splash Manager could not be switched on: its port was taken by our own listener** | `pkg/webui/forward.go` | 1534 | 0a137fa2e | its page on a real unit |
| **#464, Key Lock after a start at a tempo of whole lengths** | `tools/ui-mod/engine_ui_hook.c`, both copies of the hook | 1535 | 40b026394 | the note at -20 % on a real unit |
| **#610 No. 1: A library that was put aside as damaged could** | `pkg/bridge/noroom.go` | 1536 | e8d39aa57, 5df325992 | - |
| **#610 No. 2: The last good backup of a song's cues could** | `pkg/dbhealer/checked.go`, `pkg/dbhealer/db.go`, `pkg/dbhealer/snapshot.go`, `pkg/dbhealer/rowcopy.go` | 1537 | 4d5826abd, f2eaa49b6 | - |
| **#610 No. 3: Stars set on the unit could take a comment** | `pkg/bridge/stars.go`, `pkg/bridge/writeback.go`, `pkg/bridge/writeback_files.go`, `pkg/rbstate/rbstate.go` | 1538 | 48a8a1cb9 | - |
| **#610 No. 4: The preview of a write-back to rekordbox writes a** | `pkg/bridge/writeback.go` | 1539 | 49853cd36 | - |
| **#610 No. 5: Cues set while a rekordbox stick was full could** | `pkg/bridge/noroom.go`, `pkg/bridge/writeback.go` | 1540 | fdfbc6662, df079d1ca | - |
| **#610 No. 6: A cue brought back on the computer could be** | `pkg/bridge/cue_fill.go`, `pkg/bridge/writeback.go` | 1541 | cec3ce4c1 | - |
| **#610 No. 7: An edit that still waits could land on another** | `pkg/bridge/aside.go` | 1542 | 214da4af5 | - |
| **#610 No. 9: A song in History could keep an unfinished analysis** | `pkg/dbhealer/history_analysis.go` | 1543 | a9fe81508 | - |
| **#610 No. 10: Track Gain could keep the level of the old** | `pkg/analyzer/loudness_byfile.go`, `pkg/analyzer/loudness_drive.go`, `pkg/analyzer/loudness_sidecar.go`, `pkg/webui/track_gain.go`, `pkg/webui/track_gain_backfill.go` and 3 more | 1544 | 34038c5fe | - |
| **#610 No. 11: Track Gain could take a level that was only** | `pkg/webui/track_gain_queue.go` | 1545 | dc6ebb12f | - |
| **#610 No. 12: Two sticks with the same name in one player** | `pkg/webui/rekordbox_link_file.go` | 1546 | d0f0bdc5b, b956210a2 | - |
| **#610 No. 13: A song in the list of a linked player's** | `pkg/webui/rekordbox_list_wave.go`, `pkg/bridge/listwave.go` | 1547 | 75a2cdcab, 04a23a05c | - |
| **#610 No. 14: Relocate in the Web Console says "nothing was done"** | `pkg/webui/relocate.go` | 1548 | 5593ec805 | - |
| **#610 No. 15: The Track Gain service keeps old tables in memory** | `pkg/webui/track_gain_refind.go` | 1549 | 874be6cff | - |
| **#610 No. 16: Track Gain could search very long** | `pkg/webui/track_gain_refind.go` | 1550 | 41ffeed57 | - |
| **#610 No. 17: A card with a completely new library could miss** | `pkg/webui/track_gain_drive.go` | 1551 | 6c2d5db29 | - |
| **#610 No. 18: The program that reads control records could stop when** | `tools/dvs/dvs_decoder.c` | 1552 | 481af4992 | - |
| **#610 No. 19: The log could go on saying that a control** | `tools/dvs/dvs_why.h` | 1553 | 33b5bdc72 | - |
| **#610 No. 20: The log could note a frozen screen when only** | `tools/ui-mod/screen_gap.h` | 1554 | 7b7da971a, ac151381f | - |
| **#610 No. 22: On a slow drive the check of a library** | `pkg/dbhealer/checked.go` | 1555 | 5b6558282 | - |
| **#610 No. 23: A drive that was pulled during its check could** | `pkg/dbhealer/db.go` | 1556 | 1afcda848 | - |
| **#610 No. 24: A damaged library made with Engine DJ could be** | `pkg/bridge/aside.go` | 1557 | d08b42705, 96f00930b | - |
| **#610 No. 25: The note about cues of songs without a beat** | `pkg/bridge/cue_fill.go`, `pkg/bridge/writeback.go` | 1558 | a0be63682, 5cc1d8608 | - |
| **#610 No. 26: Opening a list on a linked player could read** | `pkg/bridge/listwave.go` | 1559 | 07d623352, 08646d36d | - |
| **#610 No. 28: A unit whose own storage is full could take** | `pkg/bridge/apply.go`, `pkg/bridge/next.go`, `pkg/bridge/noroom.go`, `pkg/bridge/source.go` | 1560 | 4f4f4215d | - |
| **#610 No. 29: A card pulled during the very last song of** | `pkg/webui/track_gain_queue.go` | 1561 | b18cd0c78 | - |
| **#610 No. 30: A stick pulled while stars and other song information** | `pkg/bridge/writeback_files.go` | 1562 | d136a4dfb | - |
| **#610 No. 31: A Track Gain level that was only looked up** | `pkg/analyzer/loudness_drive.go`, `pkg/webui/track_gain_drive.go` | 1563 | 406a984f8 | - |
| **#610 No. 32: PRIME 4 and PRIME 4+: the headphones could stay** | `tools/ui-mod/engine_ui_hook.c`, `tools/ui-mod/mixer_inputs.h` | 1564 | c1910d64a | - |
| **#610 No. 34: A cue set in the Web Console could get** | `pkg/dbhealer/db.go`, `pkg/dbhealer/rowcopy.go`, `pkg/enginedb/pending.go` | 1565 | c23195446 | - |
| **#610 No. 35: The repair of the unit's own History does not** | `pkg/dbhealer/history_analysis.go` | 1566 | 6683e1ee8 | - |
| **#610 No. 36: A song without a beat grid could get old** | `pkg/webui/rekordbox_ondemand.go` | 1567 | ed945fe51 | - |
| **#610 No. 37: The small waveforms of a linked player could stay** | `pkg/webui/rekordbox_list_wave.go` | 1568 | 80db774fd | - |
| **#610 No. 38: Two parts of the Track Gain service could read** | `pkg/webui/track_gain_drive.go` | 1569 | 45152491f | - |
| **#610 No. 40: A cue that only one of a song's two** | `pkg/bridge/cue_fill.go`, `pkg/bridge/writeback.go` | 1570 | 4f99cbeb4 | - |
| **#610 No. 43: Lists of a linked player could stop filling up** | `tools/ui-mod/engine_ui_hook.c`, `tools/ui-mod/rekordbox_browse.h` | 1571 | 8a4546d4b | - |
| **#610 No. 44: An upload from a phone that hangs before its** | `pkg/webui/drop.go` | 1572 | 34768d421 | - |
| **#610 No. 45: The repair of a song's damaged cues could bring** | `pkg/dbhealer/rowcopy.go` | 1573 | 1f529b547 | - |
| **#610 No. 46: A song from a network drive that is already** | `pkg/webui/jobs.go` | 1574 | 8b29e4800, c37bc4df5 | - |
| **#610 No. 47, 48, 49, 50, 52, 75, 127: Deleting the Stems of a streamed song could delete** | `pkg/webui/stems_carry.go`, `pkg/webui/stems_carry_ear.go`, `pkg/webui/stems_carry_pairs.go`, `pkg/webui/stems_carry_sound.go`, `tools/ui-mod/stems_carry.h` | 1575 | 128621bae, 527c7436b | - |
| **#610 No. 51: On a slow drive a streamed song could start** | `pkg/webui/stems_carry.go`, `pkg/webui/stems_carry_ear.go`, `pkg/webui/stems_carry_pairs.go`, `pkg/webui/stems_carry_sound.go`, `tools/ui-mod/stems_carry.h` | 1576 | 128621bae, 527c7436b, 7817db255 | - |
| **#610 No. 53, 83: Two decks that load two different streamed songs at** | `pkg/webui/play_along.go`, `pkg/webui/play_along_page_linux.go`, `pkg/webui/play_along_page_other.go` | 1577 | f50c92a1d | - |
| **#610 No. 54: A damaged WAV file from a network drive could** | `pkg/analyzer/coming.go` | 1578 | 90c5f8a04 | - |
| **#610 No. 55, 126: A streamed song whose line hangs could keep the** | `pkg/deemixclient/fetch.go`, `pkg/providers/line_retry.go`, `pkg/providers/media_do.go`, `pkg/webui/play_along.go`, `pkg/webui/play_along_source.go` | 1579 | 8ecee7650 | - |
| **#610 No. 56: A sign-in page of a network drive that was** | `pkg/providers/selfhosted.go`, `pkg/webui/jobs.go`, `pkg/webui/peer_servers.go` | 1580 | cfdb3b576 | - |
| **#610 No. 57: A picture sent by a network drive in the** | `internal/soundfile/sound.go` | 1581 | 3f2141a66 | - |
| **#610 No. 58: A good AAC file could be taken for something** | `internal/soundfile/sound.go` | 1582 | fd8eb4e5e | - |
| **#610 No. 59: The search in a network drive could stay empty** | `pkg/providers/selfhosted_smb.go` | 1583 | 409d1adae | - |
| **#610 No. 60: The search in a Windows share does not find** | `pkg/providers/webdav_walk.go` | 1584 | 9bcdf7acf | - |
| **#610 No. 62: A song whose cues are damaged could be passed** | `pkg/dbhealer/performance.go` | 1585 | d2221635a | - |
| **#610 No. 64: A cue point set at the very start of** | `pkg/bridge/writeback.go` | 1586 | 8f2f26acc | - |
| **#610 No. 66: A Serato import could be marked as done although** | `pkg/enginedb/traktor_import.go` | 1587 | 8f57f3022 | - |
| **#610 No. 67, 150: Copying the settings to a unit that still runs** | `pkg/webui/settings_copy.go`, `pkg/webui/settings_file.go` | 1588 | 2b5495ec6 | - |
| **#610 No. 68: A CDJ that has left could still set the** | `pkg/prolink/export.go`, `pkg/prolink/follow.go` | 1589 | 12b36003e, ca954b1d3 | - |
| **#610 No. 69: On two linked players a colour changed on one** | `tools/ui-mod/build_packs.py` | 1590 | 187930eac, 1c51db998 | - |
| **#610 No. 70: An import could go to another card with the** | `pkg/webui/index.html` | 1591 | 211591975 | - |
| **#610 No. 71: An import could take another folder** | `pkg/webui/index.html`, `pkg/webui/traktor_import.go` | 1592 | eac2c5096 | - |
| **#610 No. 72: A deck in SYNC with a CDJ could stay** | `pkg/webui/link_follow.go` | 1593 | c6fb2f1e7 | - |
| **#610 No. 73: The library that the unit keeps for a full** | `tools/edisksd-hook/edisksd_hook.c` | 1594 | 770c9cc83 | - |
| **#610 No. 74: With REVERSE held on a slow drive, a Stems** | `tools/ui-mod/engine_ui_hook.c` | 1595 | 4a31bc5d9 | - |
| **#610 No. 76, 161: Deleting the Stems of one streamed song could take** | `pkg/webui/stems_streamed.go` | 1596 | a8c9afedc, 19b5d1a7d | - |
| **#610 No. 77: Delete Stems could offer the wrong recording** | `pkg/webui/stems_streamed.go` | 1597 | dfb2bdd4f | - |
| **#610 No. 78, 79: A muted part could come back for a moment** | `internal/stems/live_scheduler.go`, `pkg/webui/stems_live_wiring.go` | 1598 | c28d4c8e8 | - |
| **#610 No. 80: A swipe in the Folder list could make the** | `tools/ui-mod/build_packs.py` | 1599 | 616f2a59c | - |
| **#610 No. 81: Making Stems could fail for a drive with a** | `tools/ui-mod/build_packs.py` | 1600 | 661aedb85, 8811963b4 | - |
| **#610 No. 82: Delete Stems does not notice when the same song** | `tools/ui-mod/build_packs.py` | 1601 | dacd7ba0e, 843f165b4 | - |
| **#610 No. 84: A drive could be noted as whole although it** | `tools/edisksd-hook/edisksd_hook.c` | 1602 | a12fefc17 | - |
| **#610 No. 85: With the rekordbox part switched off, a streamed song** | `tools/ui-mod/engine_ui_hook.c` | 1603 | 87d0a4505, 96dafac5a, 47fd08d08, 7d2b30dc7 | - |
| **#610 No. 87: A streamed song that broke off and was loaded** | `pkg/webui/play_along.go`, `pkg/webui/play_along_source.go` | 1604 | d4f3dfc7d, 60bfa2018 | - |
| **#610 No. 88: The words "Load it again" could stay on the** | `pkg/webui/play_along.go` | 1605 | d4f3dfc7d | - |
| **#610 No. 89: The first look into a list of a linked** | `tools/ui-mod/rekordbox_browse.h` | 1606 | 4a97b2d9a, b71996ccd | - |
| **#610 No. 90: The first row of a list of a linked** | `tools/ui-mod/rekordbox_browse.h` | 1607 | dd5d67256 | - |
| **#610 No. 91: A streamed song could end too early without a** | `pkg/webui/play_along_source.go`, `pkg/webui/play_along.go` | 1608 | 5f6c71638, 60bfa2018 | - |
| **#610 No. 92: A streamed song that has left every deck could** | the test alone | 1609 | 3ae7ae16d | - |
| **#610 No. 93: After a power cut the cues kept on the** | `internal/cli/rbbridge.go`, `tools/edisksd-hook/edisksd_hook.c` | 1610 | 220134dd4 | - |
| **#610 No. 94: A Mod that fails in an unusual way could** | `internal/qmlpage/carry.go` | 1611 | 454eb0722 | - |
| **#610 No. 95: Auto Mix does not look whether a song that** | `tools/ui-mod/auto_mix.qml` | 1612 | fb68aba16, 50b13d7a7 | - |
| **#610 No. 98: The bass of a third song could come in** | `tools/ui-mod/auto_mix.h` | 1613 | 122e7826f | - |
| **#610 No. 101: On a Mac the shortcut that makes Stems for** | `tools/stems/STEMS-SD.command`, `tools/stems/drive_stems.py`, `tools/stems/run-home-worker.sh` | 1614 | 87b6a6cd7, e7a4c8d23 | - |
| **#610 No. 102: On a Mac a copied Stems shortcut could pick** | `tools/stems/STEMS-LAN.command`, `tools/stems/STEMS-REMOTE.command`, `tools/stems/STEMS-SD.command` | 1615 | d171ddbe1, 558d955d7 | - |
| **#610 No. 104: Two of our own tools would not notice a** | `tools/az01-packer/edisksd_fixture.py`, `tools/site/release_links.py` | 1616 | 8787de32a | - |
| **#610 No. 105: A CDJ-3000 could stand as MASTER on our screen** | `pkg/webui/prolink.go` | 1617 | 38b9c2253 | - |
| **#610 No. 107: The Stems program for Linux and Mac could refuse** | `tools/stems/start-stems.sh` | 1618 | 323b9d03b | - |
| **#610 No. 110: With three linked players a change of the Deck** | `tools/ui-mod/build_packs.py` | 1619 | 8c9576359, 740180c04, b545e4af3, 3d5aea732 | - |
| **#610 No. 111: A Mod could start in spite of the chosen** | `pkg/webui/perf_mode.go` | 1620 | 999f47331 | - |
| **#610 No. 112: Between 75 and 85 °C a newer model could** | `rootfs-overlay/usr/local/bin/enginex-perf-tune` | 1621 | 59312fdee, 28c4f3e6e | - |
| **#610 No. 113: On newer models a press on VIEW during the** | `rootfs-overlay/etc/enginex/engine-ui-guard` | 1622 | c3fd5aec6 | - |
| **#610 No. 114: PRIME 4 G2: with LC6000 support switched off, Silent** | `pkg/webui/hook_features.go`, `tools/ui-mod/engine_ui_hook.c` | 1623 | 3907cda21 | - |
| **#610 No. 115: Auto Mix could load another song over one that** | `tools/az01-packer/auto_mix_sim.js`, `tools/ui-mod/auto_mix.qml` | 1624 | 664fa301f | - |
| **#610 No. 117: Auto Mix could end a transition while the crossfader** | `tools/ui-mod/auto_mix.qml` | 1625 | de1873aba | - |
| **#610 No. 118: A song name or star that could not be** | `tools/ui-mod/build_packs.py` | 1626 | 4fbc25827, 8d7f9dc4a, d9534d5f2 | - |
| **#610 No. 119: A deck in SYNC with a CDJ could jump** | `tools/ui-mod/build_packs.py` | 1627 | 59f2eb4bc | - |
| **#610 No. 121: Track Info could say "saved at the next Eject"** | `tools/ui-mod/build_packs.py` | 1628 | 03b4df951 | - |
| **#610 No. 122: With a linked player on the screen and a** | `tools/ui-mod/build_packs.py` | 1629 | 088b5577b | - |
| **#610 No. 123: A slow Offline load could still replace a song** | `tools/ui-mod/build_packs.py` | 1630 | d83add530, 3f6b951c4, dcd2c3a35 | - |
| **#610 No. 124: Before each Stems removal we switched on a queue** | `tools/ui-mod/build_packs.py` | 1631 | 8e2873962 | - |
| **#610 No. 125: After a jump back to an earlier cue the** | `internal/stems/live_scheduler.go`, `pkg/webui/stems_live_wiring.go` | 1632 | 252c224b2, 234b5ba6e | - |
| **#610 No. 128: On a player that shows a linked player's decks** | `pkg/webui/shadow.go` | 1633 | 0680aabbf, cefedec2f, 2dec5c39b | - |
| **#610 No. 129, 130: Two parts of ours could write the report about** | `pkg/webui/boot.go`, `pkg/webui/boot_report.go` | 1634 | c9ebcac90 | - |
| **#610 No. 132: Track Info no longer says what made a song's** | `tools/ui-mod/build_packs.py` | 1635 | e1e14cde3, 5fd4e822b, d6f206f19 | - |
| **#610 No. 133: An effect switched on while a streamed song loads** | `tools/ui-mod/build_packs.py` | 1636 | 3fa7e192d | - |
| **#610 No. 134: On a unit that has never measured a song** | `pkg/analyzer/loudness_byfile.go` | 1637 | 63e059fa2 | - |
| **#610 No. 135: The large waveform of a linked player's song could** | `pkg/webui/shadow_wave.go` | 1638 | 2e45b8d19 | - |
| **#610 No. 137: The list of streamed songs that a CDJ sees** | `pkg/webui/cdj_streams.go` | 1639 | 0529dba9c | - |
| **#610 No. 138: An import from a network drive could be refused** | `pkg/webui/traktor_import.go` | 1640 | 52e75036d | - |
| **#610 No. 140: Without internet the installer could name the oldest of** | `cmd/enginex-installer/main.go` | 1641 | 9e0fab173 | - |
| **#610 No. 141: A drive dragged from the Mac's Finder into the** | `tools/stems/start-stems.sh` | 1642 | 3b0c600c4 | - |
| **#610 No. 142: The Stems program for Mac and Linux first set** | `tools/stems/run-home-worker.sh`, `tools/stems/start-stems.sh`, `tools/stems/run-home-worker.ps1` | 1643 | 827926145, b56f23bf1 | - |
| **#610 No. 143: A deck that follows a CDJ could be slowed** | `pkg/prolink/follow.go` | 1644 | cd4fc91d8 | - |
| **#610 No. 144: A new backup of a drive's library could be** | `pkg/dbhealer/snapshot.go` | 1645 | 7e807c01d | - |
| **#610 No. 145: A song that the DJ puts on the free** | `tools/ui-mod/auto_mix.qml` | 1646 | 785bb3f6b | - |
| **#610 No. 146: A channel switched to LINE while Auto Mix has** | `tools/ui-mod/auto_mix.qml` | 1647 | 23813b6a2 | - |
| **#610 No. 147: An M4A song with a tag in front of** | `internal/audioheader/id3.go`, `internal/soundfile/sound.go` | 1648 | 5355b3f8b, 1ecb5b319 | - |
| **#610 No. 148: An import from Serato or Traktor could overlook the** | `pkg/id3tag/id3tag.go` | 1649 | 31c9b3b03 | - |
| **#610 No. 149: A Stems server set up with our install script** | `deploy/one-click-backend.sh`, `deploy/stems/install-backend.sh` | 1650 | b44e5426b | - |
| **#610 No. 151: A Stems program on the computer that hangs while** | `internal/stems/songs_server.go` | 1651 | a309fbed6, 96ed3da09, e807fcf1d | - |
| **#610 No. 152, 153: A failure that the official Stems program reports at** | `tools/stems/worker.py` | 1652 | e5412ab93, 94efeaad6, 3ff792698 | - |
| **#610 No. 154: "Find moved songs" does not notice an exchange of** | `pkg/webui/relocate.go` | 1653 | 756960ebe | - |
| **#610 No. 155: A corrected place of a song that waits for** | `pkg/enginedb/pending.go` | 1654 | e9c9cc50b, 772680b3c | - |
| **#610 No. 157: An expired sign-in page could block new sign-ins from** | `cmd/enginex-relay/main.go` | 1655 | 0ffbb89a9 | - |
| **#610 No. 158: Signing in to Beatport and Deezer did not work** | `cmd/enginex-relay/i18n.go`, `cmd/enginex-relay/pages.go`, `cmd/enginex-relay/main.go` | 1656 | 7c049d1ed, 352b91382 | - |
| **#610 No. 160: A song whose sound format changes in the middle** | `tools/avdec/enginex-avdec.c` | 1657 | cee08c5c0 | - |
| **#610 No. 179: On a stick from rekordbox 5 or older, a** | `pkg/bridge/writeback.go`, `pkg/rekordbox/pdb_write.go` | 1658 | 69eb65977 | - |
| **#610 No. 180: A Mac drive (APFS) could be refused as a** | `internal/apfsro/apfsro.go` | 1659 | bc2de4ac1 | - |
| **#610 No. 181: An import from Traktor could overlook the cues of** | `pkg/id3tag/id3tag.go`, `pkg/serato/serato.go`, `pkg/traktor/traktor.go` | 1660 | 63b940051 | - |
| **#610 No. 182: Playlists from djay on Windows, or on a Linux** | `pkg/djay/djay.go` | 1661 | d18ca5bdf | - |
| **#610 No. 188: The first time cues go over to a song's** | `pkg/webui/stems_carry.go` | 1662 | 7419e04a7 | - |
| **#610 No. 189: A corrected place of a song that waits for** | `pkg/enginedb/pending.go` | 1663 | 565c74a26 | - |
| **#610 No. 190: Cues of a streamed song could be lost when** | `pkg/webui/stems_carry_pairs.go` | 1664 | 12f6c16f7 | - |
| **#610 No. 191: Track Gain could keep a looked-up peak when the** | `pkg/webui/track_gain_queue.go` | 1665 | 350901d88, c8c4d2e0d | - |
| **#610 No. 192: Up to three minutes after an Auto Mix transition** | `tools/ui-mod/auto_mix.qml` | 1666 | 86a733066, 50b13d7a7 | - |
| **#610 No. 193: When DVS is switched off while nothing plays at** | `tools/ui-mod/mixer_inputs.h` | 1667 | 0f7221b10 | - |
| **#610 No. 194: PRIME 4 and PRIME 4+ with DVS: a check** | `tools/ui-mod/mixer_inputs.h` | 1668 | 7e932e6dc | - |
| **#610 No. 195: A song whose Track Gain is just being measured** | `pkg/webui/track_gain_backfill.go`, `pkg/webui/track_gain_queue.go` | 1669 | f8708e6d1 | - |
| **#610 No. 196: A Track Gain run that is stopped and started** | `pkg/webui/track_gain_backfill.go`, `pkg/webui/track_gain_queue.go` | 1670 | 11cc8ee0c | - |
| **#610 No. 197: A stick whose own library is empty is taken** | `pkg/bridge/noroom.go` | 1671 | 9c21714db, df75dcaf7 | - |
| **#610 No. 198: After a fast backspin a record on another input** | `tools/dvs/dvs_decoder.c` | 1672 | 73f349f78 | - |
| **#610 No. 199: A hot cue could be undone a moment later** | `tools/ui-mod/build_packs.py` | 1673 | 6aba6a4e6 | - |
| **#610 No. 200: A cue point and a beat grid that the** | `pkg/webui/stems_carry_pairs.go` | 1674 | 06745b1cd | - |
| **#613, the way back to the official firmware finds the unit** | `cmd/enginex-installer/main.go` | 1675 | 6ae81d922, 09abdbee8, f891df884 | the reporter's own network |
| **#610 No. 201: an address that nobody can find** | `internal/stemsd/tunnel.go` | 1676 | 95d1feba8 | - |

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
