# Closed on 30 December: 5.4.0.6 is released

There is nothing left to take from this list. Every find that was shown by a run is in the release, and each answer stands in issue #610. Thank you. What follows is the list as it was.

## Tasks for the Dot developers, third list (30 December)

Base of everything: branch `test/next11-1` at `5db46efa9`. All of your finds and patches so far are in it. The list of finds is issue #610, their places in the code are in `WIP-CODE-CHECK.md` on this branch.

**Each of you runs 5 Dot subtasks at the same time (6.3 Astra).** One point is one subtask; as soon as one ends, start the next, so that five are always running. When your part is empty, take a point from a colleague who has not started it, and say so in the thread. liuqidcnx and cnx4282 are not in this list; whoever comes back takes any point nobody has started.

## What it is about
Every commit below is a repair of this check (or the correction of one) since the last base. One person has read it, most have a test of their author. That is not enough before a release: **try to break each one with a case its author did not think of, and run it.** Four questions: Was it really a fault? Does the repair do more than it should? Does it take something away that worked in 5.4.0.5 r10? Do two repairs lean on each other, so that only both together look right?

- Verdict for each commit: `RIGHT`, `WRONG` (it does not end the fault), `OVER` (no fault, or more than needed) or `SIDE` (something else breaks). `RIGHT` says which case of your own you have run. Anything else comes with a small test that shows it on the base.
- **"The test suite passes" proves nothing**, and neither does reading alone.
- Say how a DJ gets there. A case that needs the same millisecond, a file nobody has, or a damaged clock is worth one line, no more.
- Do not repair a wrong repair yourself: show it, and it goes back to its author.
- Never delete or weaken a test. No pull request, no push to `main`, `test/next11-1` or `wip/code-check`.

One message in the thread for each finished point: commits, verdict, the two results, what you have not tested. If you ever come upon a security hole, write about it in the Slack thread only, never on GitHub.

## Looked at already, and staying as it is
`234b5ba6e`, `c37bc4df5`, `1ecb5b319`, `0680aabbf`, `3b0c600c4`, `87b6a6cd7`, `cec3ce4c1`, `5cc1d8608`, `c6fb2f1e7`, and everything #610 lists as left as it is. Not again, please.


## duomi


1. **Check and repair of the library** (9)
   - `756960ebe` fix(relocate): guard drives by their initial mount mark when a request omits mount
   - `e9c9cc50b` fix(enginedb): keep queued relocations on transient stat errors while dropping permanent path errors
   - `0fd971d60` fix(dbhealer): require integrity check before queued edits when a verified snapshot exists
   - `974dbe0f5` revert(dbhealer): keep cut-off check edit fallback with a verified backup
   - `772680b3c` fix(enginedb): keep only failing relocations with PendingFailed so other queued edits still apply
   - `c23195446` fix(dbhealer,enginedb): recover damaged performance rows before queued hot cues and keep edits on torn blobs
   - `a12fefc17` fix(edisksd-hook): do not promote a torn verified note to in-use on refused eject
   - `565c74a26` fix(enginedb): validate relocation target file, exact size, and absent old path before updating Track
   - `f2eaa49b6` fix(guardian): a check that goes over several insertions keeps the newest copy, too

2. **rekordbox drives: lists, rows, export.pdb** (11)
   - `4a97b2d9a` fix(rekordbox): back off after a missing linked library ID
   - `b71996ccd` fix(rekordbox): keep known linked library ID during refresh or retry
   - `4f4f4215d` fix(rb-bridge): do not treat local staging ENOSPC as a full stick
   - `199cd19dc` test(rekordbox): verify known linked library ID survives refresh and failed retry
   - `8f2f26acc` fix(rb-bridge): preserve deliberate zero main cue on zero-offset lossless tracks
   - `69eb65977` fix(rekordbox): a comment written back leaves the pages of export.pdb where they are
   - `9c21714db` fix(rb-bridge): keep non-empty sm.db and stm.db when a full stick has room again
   - `df75dcaf7` fix(rb-bridge): restore engineEmptyEntry comment and query only existing side-DB tables
   - `47fd08d08` fix(hook): with rekordbox off, reading a song by its path does no work of its
   - `df079d1ca` fix(rb-bridge): the unit's library stays while a changed song of it is passed over
   - `04a23a05c` fix(rekordbox): a list's table replaced while a linked player waits is read anew

3. **Auto Mix** (6)
   - `664fa301f` fix(auto-mix): a song heard only in the headphones is not played, also before Auto Mix is chosen
   - `86a733066` fix(auto-mix): a song started long after a transition is no late one of Continue
   - `23813b6a2` fix(auto-mix): a deck whose channel goes to Line after it was chosen is let go
   - `785bb3f6b` fix(auto-mix): another song on the free deck in the last moment is not brought in
   - `fb68aba16` fix(auto-mix): a prepared song left close to its end comes in from its cue point
   - `de1873aba` fix(auto-mix): no silence when the crossfader stays on the old side to the end

## lun

**First, from the last list:** The same second half of Track Gain and "Import and moved songs", the other way round: start at the end of eco's list, so that you meet in the middle.


1. **Track Gain** (5)
   - `63e059fa2` fix(track-gain): create the loudness folder before saving gone tracks
   - `350901d88` fix(track-gain): compare peak when checking whether a deck already holds the reading
   - `f8708e6d1` fix(track-gain): promote a waiting bulk job in place when a deck loads it
   - `11cc8ee0c` fix(track-gain): ignore scan completion from an earlier stopped backfill run
   - `c8c4d2e0d` fix(track-gain): a reading without a peak does not replace one that has it

2. **Track Info** (5)
   - `4fbc25827` fix(track-info): serialize metadata edits so a late rejection cannot undo a newer value
   - `03b4df951` fix(track-info): name the actual destination of a queued metadata edit
   - `8d7f9dc4a` fix(track-info): expire unanswered metadata save lock after ten seconds
   - `d9534d5f2` fix(track-info): let metadata edit buttons recover after timeout
   - `e8f8ca990` test(track-info): cover metadata save 10s expiry and late reply suppression

3. **Playing while a song comes in, Offline** (8)
   - `d83add530` fix(offline): keep a different playing song when an earlier Offline Load lands
   - `3f6b951c4` fix(offline): keep tap load permission when playing track identity is unknown
   - `5f6c71638` fix(play-along): report replacement errors before EOF
   - `d4f3dfc7d` fix(play-along): transfer file ownership to the newest song
   - `3ae7ae16d` test(play-along): cover deck presence retry gating
   - `dcd2c3a35` fix(offline): keep wasPlaying separate from unknown track identity
   - `60bfa2018` fix(play-along): preserve partial audio and exclude whole files
   - `67b1d43e7` test(offline): match wasPlaying load dispatch signature

4. **Files of other programs, damaged drives** (6)
   - `31c9b3b03` fix(id3tag): read Serato and Traktor frames behind plain-sized ID3v2.4 cover pictures
   - `8f57f3022` fix(import): retry a dependent import after its queued source is discarded
   - `63b940051` fix(id3tag): walk consecutive ID3v2 tags across inter-tag zero padding
   - `bc2de4ac1` fix(apfsro): allow sparse holes longer than the container and bound dstream size fields
   - `d18ca5bdf` fix(djay): resolve Windows drive-letter, backslash and Linux user-media track paths
   - `52e75036d` fix(import): an import from the network does not ask for a drive in this unit

## eco

**First, from the last list:** `b18cd0c78`, `406a984f8`, `45152491f` (Track Gain, second half), `d0f0bdc5b`, `211591975`, `5593ec805`, `eac2c509` (import and moved songs): with a run of your own for each.


1. **Linked players** (13)
   - `088b5577b` fix(link): use the same track identity for both beat reporters
   - `2e45b8d19` fix(link): ask the source player’s current deck when re-fetching a shadow waveform
   - `38b9c2253` fix(prolink): expire stale CDJ status flags when only position packets continue
   - `ef7d8f178` test(prolink): advance synthetic StatusAt with LastSeen in CDJ sequence test
   - `0529dba9c` fix(prolink): hash sorted stream filenames and ignore partial downloads in CDJ stamp
   - `187930eac` fix(link): reconcile cue names and colours independently
   - `e53afa307` test(link): cover the reverse cue field merge
   - `8c9576359` fix(link): check prospective deck roles against all peers
   - `740180c04` fix(link): preserve role compatibility while checking peers
   - `1531a17fa` style(prolink): the test of the stream folder's stamp as gofmt writes it
   - `b545e4af3` fix(link): the decks other players hold are counted beside a conflict, too
   - `1c51db998` fix(link): a cue the other player sets comes with its name and its colour
   - `6aba6a4e6` fix(link): a hot cue is not undone by the answer to an older report

2. **Turntables, mixer, sound files** (8)
   - `3907cda21` fix(censor): keep Silent Cue independent of LC6000 support on PRIME 4 G2
   - `3fa7e192d` fix(fx): keep DJ FX active when a streamed track swaps to its local Stems
   - `7e932e6dc` fix(mixer): count right-channel output as loud during DVS handback
   - `481af4992` fix(dvs): clear lock and guard active_def when profile activation fails
   - `33b5bdc72` fix(dvs): decay dvs_why counters so record diagnosis clears on ordinary sound
   - `0f7221b10` fix(dvs): a headphone cue after a silent hand-back does not wait for the speakers
   - `73f349f78` fix(dvs): a record on another input is listened to at once after a backspin
   - `cee08c5c0` fix(avdec): a song whose sound format changes in the middle keeps its pitch

## chvivik

**First, from the last list:** The first half of the linked rekordbox lists, and of "A full stick, a damaged library": set aside pending edits, matching library identity, refuse set-aside.


1. **Stems: the maker in Track Info and its rows** (8)
   - `e1e14cde3` fix(stems): keep the Track Info Stems maker after reinserting a drive
   - `5fd4e822b` fix(stems): resolve high Track Info IDs on a timer outside the label binding
   - `dfb2bdd4f` fix(stems): reject old gateway IDs colliding with TIDAL rows
   - `661aedb85` fix(stems): decode encoded drive mounts before row checks
   - `d6f206f19` fix(stems): guard and reset Track Info exact-ID pin outside the label binding
   - `616f2a59c` fix(stems): match low rows to their mounted drive
   - `8811963b4` fix(stems): normalize mounted drive names safely
   - `843f165b4` fix(stems): the last look before a deletion knows the streamed song, too

2. **Stems: the start programs on a computer** (5)
   - `d171ddbe1` fix(stems): pick only a macOS installer for this Mac from a copied shortcut
   - `323b9d03b` fix(stems): ignore CDPATH in start-stems.sh
   - `558d955d7` fix(stems): allow Apple Silicon copied shortcuts to fall back to macos-amd64
   - `b56f23bf1` fix(stems): saying what there is to do on a drive fetches nothing
   - `e7a4c8d23` test(stems): a typed answer is only tried where the keyboard is a file

3. **Stems: cues between a song and its copy** (4)
   - `7419e04a7` fix(stems): guard first cue handover by analysis data
   - `12f6c16f7` fix(stems): ignore cleared banks from a fresh analysis
   - `7817db255` fix(stems): cues taken back with Engine's own transaction are carried again
   - `9e060e686` test(stems): the cue point goes along when a first transfer is made again

4. **The unit itself, Web Console, installer** (19)
   - `ae3c96f08` fix(perf): align thermal fallback and cover all eight RK3588 cores
   - `c3fd5aec6` fix(computer-mode): keep the VIEW window open through a busy panel handoff
   - `37bb591ee` Revert "fix(perf): align thermal fallback and cover all eight RK3588 cores"
   - `59312fdee` fix(perf): drop CPU full clock at 80 C to match the thermal watchdog
   - `28c4f3e6e` test(perf): verify exact 80 C thermal edge in Minimal mode
   - `454eb0722` fix(qmlpage): guard null or undefined throws in merged lifecycle handlers
   - `2b5495ec6` fix(settings): keep old decks compatible with empty copies
   - `7c049d1ed` fix(relay): keep relative page, form and language links under /enginex
   - `e657c2cd9` fix(hook): each way of the song binding names its own switch
   - `7b7da971a` fix(hook): fix screen_gap browser false positive, timestamp order and atomic streak
   - `0ffbb89a9` fix(relay): stop counting unknown session polls against new-session quota
   - `ac151381f` fix(hook): a gap of the screen that nobody has looked into is still written down
   - `c9ebcac90` fix(boot): safe mode can be left from the Web Console while the memory is full
   - `9e0fab173` fix(installer): of two packages with the same time the later revision comes first
   - `836a5cf3d` fix(relay): keep only http and https consoleUrl values with a host
   - `8787de32a` fix(site): the check of the download links looks at the version the file names are made from
   - `999f47331` fix(mods): while the memory is full a Mod goes by the Performance Mode in force
   - `6ae81d922` fix(installer): a deck in another part of a larger home network is found (#613)
   - `a896f84c6` fix(webui): a network drive has one folder of its own beside the drives


## When everything above is done
Look for new faults, but only for the serious kind: the music stops or jumps, a song's cues, loops or grid are lost, a drive or a library is damaged, a unit does not start. Places that were read less often than the rest: `tools/ui-mod/rekordbox_browse.h`, `tools/dvs/`, `pkg/bridge/`, `pkg/prolink/`. Each one with a test that fails on the base, and with the steps by which a DJ gets there.

