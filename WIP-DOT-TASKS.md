# Tasks for the Dot developers (30 December)

Base of everything: branch `test/next11-1` at `4b7dbf24e`. The list of finds is issue #610, their places in the code are in `WIP-CODE-CHECK.md` on this branch.

**How to work: each of you runs 5 Dot subtasks at the same time (6.3 Astra).** Everything below your name is yours alone. One point is one subtask; as soon as one ends, start the next, so that five are always running. When your part is empty, take a point from a colleague who has not started it, and say so in the thread.

## Rules for the repairs
- One find, one branch `dot/610-no<number>` from the base above, one commit, `[skip ci]` in the last line of its message. No pull request, no push to `main`, `test/next11-1` or `wip/code-check`.
- A test that fails without the repair and passes with it; show both results. The smallest change that ends the fault: no new setting, no new feature, nothing tidied up on the side.
- Never delete or weaken a test, and do not change a helper so that a new condition passes. Hands off `docs/REGRESSION-CHECKLIST.md` and the two built `libengine-ui-hook.so`.
- When the fault cannot happen to a DJ, or a repair would bring more risk than it takes away, write `LEFT` with the reason. That is a good result, too.

## Rules for the second reading
These repairs were made during this check and have been read by one person so far. For every commit, read the whole diff and the code around it, then try to break it with a case its author did not think of. Four questions: Was it really a fault? Does the repair do more than it should? Does it take something away that worked in 5.4.0.5 r10? Do two repairs lean on each other, so that only both together look right?
- Verdict for each commit: `RIGHT`, `WRONG` (it does not end the fault), `OVER` (no fault, or more than needed) or `SIDE` (something else breaks). Anything but `RIGHT` needs a small test of your own that shows it on the base. **"The test suite passes" proves nothing.**
- Do not repair a wrong repair yourself: show it, and it goes back to its author.

## What to send
One message each in the thread when a point is finished: number or commits, verdict, branch, the two results, what you have not tested. On #610 at most one comment per person, edited in place. If you ever come upon a security hole, write about it in the Slack thread only, never on GitHub.


## liuqidcnx

### Repairs
- **No. 18** `tools/dvs/dvs_decoder.c`: when the table for a mirrored Serato record cannot be had (no memory), the next block uses a decoder that is not there. You have shown the crash already. One guard; no other change in the sound path.
- **No. 19** `tools/dvs/dvs_why.h`: the two counters stop at 255, so the words "control record" can stay in the log after another sound came. Only the log is concerned: the smallest change.

### Second reading

1. **Check and repair of the library, its backups** (6)
   - `1afcda848` fix(dbhealer): cap cut-off check retry interval when a verified backup exists
   - `1f529b547` fix(dbhealer): treat readable absence in the newest backup as authoritative
   - `7e807c01d` fix(dbhealer): the backup that the new list names stays when the folder cannot be written
   - `d2221635a` fix(dbhealer): never cache rows with unreadable performance blobs as clean
   - `6683e1ee8` fix(dbhealer): validate history schema version before updating internal history
   - `a9fe81508` fix(dbhealer): do not treat placeholder overviews as finished history analysis

2. **Pro DJ Link and the linked players** (6)
   - `12b36003e` fix(prolink): do not follow tempo from a replaced linked player
   - `ca954b1d3` fix(prolink): a computer that is MASTER can still be followed
   - `9003af2ac` test(prolink): SYNC follows rekordbox on a computer that is MASTER
   - `c6fb2f1e7` fix(link): avoid replaying the first seek ID after a service restart
   - `cd4fc91d8` fix(prolink): a CDJ that is MASTER without a tempo no longer stops our deck
   - `59f2eb4bc` fix(link): drop delayed seeks when the deck is no longer ready

3. **Write-back to a rekordbox stick, its notes** (7)
   - `48a8a1cb9` fix(rb-bridge): separate partial rating and tag write-back receipts
   - `d136a4dfb` fix(rb-bridge): keep both exports in sync after a mixed edit is interrupted
   - `49853cd36` fix(rb-bridge): do not write cue-fill notes during write-back preview or before settling
   - `cec3ce4c1` fix(rb-bridge): allow gridless cue deletions only from the last committed state
   - `a0be63682` fix(rb-bridge): compact and bound the gridless cue-fill note
   - `4f99cbeb4` fix(rb-bridge): preserve conflicting DAT cues on gridless tracks
   - `5cc1d8608` fix(rb-bridge): append gridless cue loads, compact lazily via fixed temp file, and self-heal oversized notes

## lun

### Repairs
- **No. 104** `tools/site/release_links.py --check` must also look at the version constant from which the website builds its file names. In the same commit `edisksd_fixture.py`: in the address of the test bus only plain ASCII stays unescaped.
- **No. 140** `cmd/enginex-installer/main.go`, about line 757: two packages with the same time: the higher `revisionOf` comes first. One line and its test.

### Second reading

1. **Network drives** (6)
   - `fd8eb4e5e` fix(nas): an M4A with a leading tag stays in the library
   - `409d1adae` fix(nas): search recovers after a slow network drive answers
   - `9bcdf7acf` fix(nas): search finds SMB folders with a number sign or percent sign
   - `8b29e4800` fix(nas): bad media cannot replace a cached song
   - `c37bc4df5` fix(nas): valid M4A and AAC replacements normalize after song validation
   - `cfdb3b576` fix(nas): reject cached and peer non-song server answers

2. **Reading sound files** (5)
   - `90c5f8a04` fix(analyzer): a WAV without channels no longer stops playback
   - `34768d421` fix(drop): leave a drive unpinned until Wi-Fi Drop receives the first file
   - `3f2141a66` fix(soundfile): reject WebP RIFF payloads as non-audio
   - `5355b3f8b` fix(audioheader): preserve the MP4 box start after ID3 padding
   - `1ecb5b319` fix(audioheader): detect MP4 boxes after arbitrary ID3 padding

3. **Playing while a song comes in, Auto Mix, DVS hand-back** (4)
   - `122e7826f` fix(auto-mix): keep a replaced deck silent after its EQ fade
   - `f50c92a1d` fix(playback): two simultaneous loads keep separate slots and a broken song keeps reporting errors
   - `c1910d64a` fix(dvs): keep a lone headphone cue audible on handback
   - `8ecee7650` fix(playback): one line deadline survives retries and a truncated part keeps its head

## eco

### Repairs
- **No. 33** `enginex-start-film.service` looks for `boot_film=0` only; the Web Console and the hook also take `false`. Which program of ours ever writes `false`? If none does, say so (`LEFT`); else the one word.
- **No. 111** `pkg/webui/mods.go`, about line 79: it reads the stored Performance Mode, not the one in force when `/data` is full. One call.
- **No. 101, the test on Windows** `tools/stems/test_drive_stems.py`, `LauncherTests.test_no_question_when_there_is_nothing_to_do`: the new line with `drive_only=True` prints nothing on Windows (GitHub run 52593825127). See how its neighbours treat Windows. If a user on Windows would see nothing, repair the program, else the test.

### Second reading

1. **Track Gain, first half** (5)
   - `34038c5fe` fix(track-gain): limit timestamp-shift matching to FAT filesystems
   - `dc6ebb12f` fix(track-gain): measure an imported guess on the first deck load
   - `874be6cff` fix(track-gain): release old Track Gain file indexes on refresh
   - `41ffeed57` fix(track-gain): avoid comparing every equal-size song with every other take
   - `6c2d5db29` fix(track-gain): notice a replaced library even when its file number stays the same

2. **Track Gain, second half** (3)
   - `b18cd0c78` fix(track-gain): stop loudness backfill if the last track disappears with its drive
   - `406a984f8` fix(track-gain): keep guessed levels off portable Track Gain copies
   - `45152491f` fix(track-gain): read periodic Track Gain state as a locked snapshot

3. **Import and moved songs** (4)
   - `d0f0bdc5b` fix(rekordbox): decline ambiguous linked tracks on duplicate drive labels
   - `211591975` fix(import): keep a picked folder tied to its drive
   - `5593ec805` fix(relocate): report relocations completed before another drive was removed
   - `eac2c5096` fix(import): do not broaden an import when its picked folder disappears

## chvivik

### Repairs
- **No. 20** `tools/ui-mod/screen_gap.h`: opening the browser can be logged as a frozen screen; the counter `run` is read by another thread without being atomic; a request that comes while the time is being taken gives a negative time. Only the log is concerned: the smallest change, no new work in the drawing thread.
- **No. 96** `engine-ui-guard`: a press on VIEW noted at an earlier start in the same power-on could count later. Can Engine start twice in one power-on with such a note left behind? If that takes something nobody does, say so (`LEFT`).

### Second reading

1. **Linked rekordbox lists, first half** (4)
   - `75a2cdcab` fix(rekordbox): keep linked list replies with the library open that asked
   - `b956210a2` fix(rekordbox): two copies of one stick in a player keep their pictures on the linked one
   - `07d623352` fix(rekordbox): make linked list index reads wait for deck loads
   - `ed945fe51` fix(rekordbox): recheck a gridless cue result before giving it to the deck

2. **Linked rekordbox lists, second half** (4)
   - `08646d36d` fix(rekordbox): the pictures this unit already has reach a linked list during a load, too
   - `80db774fd` fix(rekordbox): forget a linked deck address as soon as a different owner answers
   - `8a4546d4b` fix(rekordbox): retry starting the linked list worker after a failed start
   - `dd5d67256` fix(rekordbox): invalidate a reopened linked library before accepting any waveform

3. **Drives, the guardian, the hook** (5)
   - `770c9cc83` fix(edisksd-hook): spare a full drive’s library when reclaiming cache space
   - `5b6558282` fix(guardian): resume a slow scan even without enough cached songs
   - `4d5826abd` fix(guardian): keep the pre-round backup until the song scan finishes
   - `87d0a4505` fix(hook): keep Stems carry binding independent of rekordbox bridge
   - `96dafac5a` fix(hook): log Stems-only hook installation distinctly

## duomi

### Repairs
- **No. 130, with No. 129** `pkg/webui/boot.go`, `bootReset`: leaving safe mode while `/data` is full: use the same way out as its two neighbours (`writeBootMarker`). With it `pkg/webui/boot_report.go`, about line 284: a lock that somebody else holds (`EWOULDBLOCK`) is no full storage, so it must not go round it through `/run`.
- **No. 138** `pkg/webui/traktor_import.go`, about line 150, and its three neighbours: the question "is it still the same drive" comes before "does the request name a drive at all". Does our own page ever send that (`mount` together with `source=nas`)? If it does not: put the two lines in the order `traktor_folders.go` has, nothing more.
- **No. 110** `tools/ui-mod/build_packs.py`, Deck Role: the decks of a third player are looked up only for the pair this player has now, not for the one that is being chosen. (This is QML inside ordinary Python strings: a regular expression needs `\\/` there.)

### Second reading

1. **Stems server and worker** (5)
   - `b44e5426b` fix(deploy): the Stems server set up by the script can make whole songs, too
   - `e5412ab93` fix(stems-worker): validate native completion and write whole-song output fully
   - `96ed3da09` fix(stems): allow whole-song upload cancellation between chunks
   - `94efeaad6` fix(stems-worker): accept any non-failure native done marker
   - `a309fbed6` fix(stems): interrupt blocked whole-song pipes on cancellation or silence

2. **The start programs, Stems and copies of a song** (6)
   - `8e2873962` revert(stems): a removal leaves Engine's job controller as it is
   - `dacd7ba0e` fix(ui-mod): include streamed occupancy in final Stems deletion checks
   - `a8c9afedc` fix(stems): prefer exact Stems copy paths before hard-link identity
   - `3b0c600c4` fix(stems): accept a folder dragged from the Finder into start-stems.sh
   - `827926145` fix(stems): list playlists on a drive without installing or loading an engine
   - `87b6a6cd7` fix(stems): end STEMS-SD.command with an explanation when no drive has work

## cnx4282

### Repairs
- **No. 160** `tools/avdec/enginex-avdec.c`, about line 348: the converter is made for the first odd frame and kept for all later ones. Does the format of a song change in the middle in real files (an MP3 joined from two, an AAC that says after its first frame that it is stereo)? Make such a file with ffmpeg. If its length or pitch comes out wrong: make the converter anew when layout, format or rate change, its rest comes out first; and `slice_start + slice_count` must not overflow. If no real file does it, say so (`LEFT`).

### Second reading

1. **Cues between a streamed song and its Stems copy** (2)
   - `128621bae` fix(stems): a copy returns only the pads and settings the DJ changed
   - `527c7436b` fix(stems): the first load keeps cues when Engine owns the transaction

2. **Live Stems going backwards and in loops** (6)
   - `c28d4c8e8` fix(stems): backward cues and explicit zero loops keep the right live pieces
   - `252c224b2` fix(stems): bound unreported backward-loop inference by resident memory
   - `4a31bc5d9` fix(stems): prefetch the right Stems piece while playback runs in reverse
   - `0680aabbf` fix(stems): feed live Stems from heartbeat playhead samples
   - `cefedec2f` fix(stems): keep heartbeat extrapolation out of link-follow state
   - `234b5ba6e` fix(stems): infer bounded backward loops regardless of telemetry

3. **A full stick, a damaged library** (7)
   - `e8d39aa57` fix(rb-bridge): keep recovery files when a full stick has room again
   - `5df325992` fix(rb-bridge): move the unit library over Engine’s empty Database2 files
   - `fdfbc6662` fix(rb-bridge): keep the full-stick library until cue handover finishes
   - `220134dd4` fix(rb-bridge): recover a cut-off journal before handing over saved cues
   - `214da4af5` fix(rb-bridge): set aside pending edits when replacing a damaged library
   - `d08b42705` fix(rb-bridge): require matching library identity before setting aside a damaged database
   - `96f00930b` fix(rb-bridge): refuse set-aside only when a readable library UUID disagrees with bridge snapshots

## When everything above is done
Look for new faults, but only for the serious kind: the music stops or jumps, a song's cues, loops or grid are lost, a drive or a library is damaged, a unit does not start. Places that were read less often than the rest: `tools/ui-mod/rekordbox_browse.h`, `tools/dvs/`, `pkg/bridge/`, `pkg/prolink/`. Each one with a test that fails on the base. Not again: everything that #610 lists as left as it is.

