# Engine Guardian (Engine OS 5.0.4 / schema 3.0.2)

`engine-guardian` uses the pure Go `modernc.org/sqlite` driver. It does not require
CGO or a device-side SQLite executable. Firmware findings are documented in
`re-report/FIRMWARE-BUGS-AND-DEBLOAT.md` and `re-report/ENGINE-OS-KNOWN-BUGS.md`;
binary layouts come from section 7 of `re-report/ENGINE-5.0.4-ANALYSIS.md`.

## Build and use

```sh
go test ./... -v
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/enginex-suite ./cmd/enginex-suite
bash -n rootfs-overlay/usr/local/bin/enginex-debloat

engine-guardian --heal-mount /media/USB
engine-guardian --heal-mount /media/USB --max-sessions 50
engine-guardian --status --heal-mount /media/USB
engine-guardian --status --mount-root /media
```

Commands emit a JSON array and return nonzero for a failed library.
`--status` always opens databases read-only and does not repair anything.
Without `--heal-mount`, `--status` discovers libraries at most two levels under
`--mount-root` and never walks audio directories.

Every heal (`--heal-mount` without `--status`, with or without `--data-only`)
also writes exactly one line to stderr, whether it changed anything or not:

```text
engine-guardian: heal "/media/USB": ok in 1.84s of 17s (data-only); queued-edits: applied=0 (3ms); reserve: fixed=0; paths: normalized=0 remaining=0 dropbox=0 dropbox-remaining=0 (12ms); library: playlists=0 entities=0 waveforms=0 loops=0 artwork-resized=0 reanalysis-pending=0 (640ms); artwork: reconciled=0 resized=0 orphans=0 (20ms); overviews: migrated=0 (1ms); history: cleaned=0 compacted=false pruned=false playlists=0 entities=0 waveforms=0 loops=0 artwork-resized=0 artwork-reconciled=0 (210ms); mp3-grids: corrected=0 unchanged=0 skipped=0 (5ms); deferred: none; changed=0; warnings=0
```

It names each step in the order it runs (queued Web Console edits, page
reserve, track paths, the `m.db` repairs with the playlists, artwork, RGB
overviews, the `hm.db` cleanup and repairs, the MP3 grid fix), with what the
step changed and how long it took. A step that did not run says why
(`not run (...)`), `deferred:` lists what a later mount still has to do and
why, and a failed heal says `failed (<error>)` in place of `ok`. The JSON
report is unchanged. On a deck the mount hook runs the heal as a child of
`edisksd`, before the volume becomes visible, so the line is in that unit's
journal: `journalctl -u edisksd -g "engine-guardian: heal"` (the journal is
kept in memory and starts empty after a reboot). No line means no heal ran:
the hook runs `rb-bridge` in its place on a volume with a rekordbox export,
skips a library it has marked as too large to heal inside the mount budget
(`edisksd-hook: Engine library too large to heal at mount, skipped on ...`),
and does not start a heal with less than one second of the budget left.

`--watch` is retired and exits at once. Healing a library while Engine has it
open races Engine's own writes; the edisksd mount hook repairs each volume
before Engine attaches. The unit in the player's read-only base `/etc` still
runs `--watch`, so the flag stays accepted.

## Repair behavior

- A quick integrity check and an explicit 3.0.2 schema check precede writes.
  Unknown schema versions produce an error; databases are never recreated.
  Each m.db/hm.db repair, trigger/index installation and cache refresh commits
  together; both databases receive the full repair suite. JSON repair counters
  combine both libraries.
  hm.db pruning is a separate transaction, followed by VACUUM only after deletion.
- Chains preserve surviving topology. Heads are visited by ascending ID;
  disconnected cycles start at their lowest ID. All rows survive. Playlist
  parent cycles/dangling parents are rooted at 0. Root title collisions gain a
  deterministic `[recovered ID-N]` suffix. NULL tails become 0. Existing sibling
  uniqueness constraints stay enabled; temporary NULL links are transactional.
- `MaterializedPlaylistPath` stores paths, parent/next pointers and positions.
  `PlaylistPath` transparently reads it while clean. O(1) dirty triggers detect
  edits; an ordered live traversal serves current paths until the next refresh (the original GROUP_CONCAT order is also unstable).
  The original vendor view is retained as `GuardianOriginalPlaylistPath` for
  inspection. Cache positions use breadth-first depth and linked sibling order.
- qCompress parsing checks the declared length, zlib checksum, trailing data and
  a 32 MiB decode budget. Invalid overview blobs receive a 3099-byte, three-channel
  placeholder with 1024 logical bins and one extra bin. This is not a waveform
  derived from the audio. `GuardianReanalysis(trackId,field,reason)` records
  fields needing actual device-side analysis; no WaveformBuilder is invoked by
  this standalone tool. `reanalysis_pending` counts queued fields. Unknown
  track/beat formats are preserved and queued. Cues and beatData are never
  overwritten, and isAnalyzed's undocumented bit mask is never guessed.
- Loop slots use the documented uncompressed mixed-endian format. The adjusted
  beatgrid takes precedence, with piecewise interpolation across tempo changes.
  There is no stored beat-count field: only loops starting within about 1 ms of
  a beat boundary, and whose durations fit a 1/128-beat grid within that tolerance,
  are reanchored. All labels, colors, flags and unset slots survive. Unknown
  layouts and free loops are preserved. Playback-time phase accumulation inside
  the closed-source Engine executable cannot be changed by this database tool.
- Artwork reconciliation aligns both `AlbumArt` blobs and post-5.0 external
  `Engine Library/Artwork/<base64url(hash)>.jpg` files with Engine 5.3.0's
  `IFNULL(AlbumArt.albumArt, GET_ALBUM_ART(AlbumArt.hash))` read path. Any
  artwork larger than 1024 pixels on either axis or 1 MiB (including external
  files below 256 KiB and PNG/GIF payloads stored with a `.jpg` extension) is
  converted to JPEG within 512x512, maintaining aspect ratio and compositing
  alpha over white. Existing `AlbumArt.hash` values on resized DB blobs are
  preserved for bridge deduplication; empty non-NULL `AlbumArt.albumArt`
  (`X''`) is normalized to `NULL`; legacy 40-char hex `TEXT` hashes are
  upgraded to 20-byte `BLOB` hashes once the external JPEG exists; invalid
  numeric hashes that cause `GET_ALBUM_ART` to throw are recovered from
  populated blobs or embedded audio tags (or cleared to `NULL` if
  unrecoverable). Missing or zero-byte external files are reconstructed
  atomically from `AlbumArt.albumArt` or referenced tracks' embedded audio tags
  under the mount timeout budget. The stock `id=1` `NULL` sentinel and
  `image://streaming/` / `image://fileart/` URI rows are preserved. Corrupt
  images, symlinks, and images exceeding the 36-megapixel (`<= 32 MiB`) decode
  budget are preserved with warnings. Dangling `albumArtId` references become
  `NULL`, preserving `albumArtSourceHash`. In `--data-only` mount mode, DB blob
  resizing streams rows one at a time and stops cleanly when the mount deadline
  expires, deferring remaining covers to the next mount.
- History supports listId/historylistId references and recognized session date
  columns, with descending ID as a fallback/tiebreaker. An explicit full heal
  retains the newest 50 visible sessions by default (sessions deleted on the
  deck, `isDeleted`, do not count and are removed) and removes any unreferenced
  `Track`, `PerformanceData` and `AlbumArt` rows; the mount hook's `--data-only`
  heal never deletes visible sessions (`isDeleted=0`) and never alters `hm.db`'s
  schema or adds `sqlite_stat1`, while safely removing soft-deleted
  `Historylist` tombstones (`isDeleted!=0`), dangling `HistorylistEntity` rows,
  and orphan `Track`/`PerformanceData`/`AlbumArt` rows (preserving an empty
  `id=1` sentinel) and compacting freed space within the mount budget and disk
  headroom.
  The layout matches Engine 5.3.0's `hm.db` (`Historylist.id/startTime`,
  `HistorylistEntity.listId/trackId`). Tracks referenced by any independent trackId table, including
  playlists/preparation lists, survive with their PerformanceData. Unsupported
  history structures fail before deletions. The supplied reports lack the full
  hm.db DDL, so tests cover explicit supported fixtures rather than claim a
  verification against an unavailable real history database.
- Read-only media is inspected without repair. Pending WAL/journal data requires
  recovery on writable media first; immutable reads never silently ignore it.
  Tuning sets synchronous=NORMAL, mmap_size=128 MiB and temp_store=MEMORY without
  forcing journal_mode=WAL. No journal tuning is attempted on read-only media.

## Overlay integration

Copy the overlay into a **writable staging root**, install the ARM binary as
`usr/local/bin/engine-guardian`, then run:

```sh
sh rootfs-overlay/usr/local/bin/enginex-debloat --root /path/to/staging-root
```

This patches the original engine/prerequisite scripts, fixes `shift1`, disables
explicit automatic `az01-update --erase-data` calls, installs the cleanup link,
limits core dumps and volatile journal size, and adds telemetry hosts entries.
It preserves existing hosts entries and does not erase downloads or stems.
Persistent downloaded music should live under `/media/enginex-sd-cache/Downloads`;
the vendor's remaining encryption/storage behavior is not replaced here.

The overlay enables both systemd units through relative wants links. The engine
drop-in runs runtime tuning before startup, and `enginex-debloat.service` repeats
it after the vendor prerequisites. Runtime mode never rewrites the rootfs.
IRQs and their threads keep the placement stock gives them (#298), and guardian runs with
idle CPU/I/O scheduling on CPU 3. Missing hardware utilities are tolerated;
gigabit negotiation failure falls back to 100 Mbps. Wi-Fi power saving is
turned off on service execution; `stream-sync` persists `power_save off` and
per-interface ARP isolation across transient failures, `wlan0` down/up cycles,
and driver/SDIO interface resets without changing network manager ownership.

Hosts entries block known inmusicbrands.com/PostHog endpoints. The staged
`dnsmasq.d` file additionally blocks subdomains **only on images actually using
dnsmasq**; installing this file does not change the resolver or start dnsmasq.
Disabling core dumps avoids the vendor crash-upload path; it does not replace
all Reporter call sites in the proprietary binary.

Tests execute the offline patcher twice against a fake root and execute its
runtime block against redirected fake proc files and mocked hardware commands,
including Ethernet fallback and audio scheduling. No hardware/firmware tree is
accessed. Actual SC5000 hardware timing and UI playback need device validation.
