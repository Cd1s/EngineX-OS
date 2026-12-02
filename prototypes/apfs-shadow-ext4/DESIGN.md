# Shadow-ext4 APFS read-only for AZ04 — design / integration RFC

Status: **RFC**. The technique is proven byte-exact in the build container (see `README.md`), but
nothing here is wired into the firmware yet, and it cannot be hardware-validated without a PRIME 4 G2 /
SYSTEM ONE. This doc is the plan for turning the prototype into a gated driver, for maintainer sign-off
**before** any edisksd-hook or release-build change lands.

## Why a new technique instead of the usual path

On the armhf Gen-2 decks APFS read-only ships as `apfs-fuse` (PR #370). AZ04 cannot use it, or
`lklfuse`, or a custom `fuse.ko`, or a rebuilt kernel — the full teardown is in the `apfs-readonly-fuse`
memory note and `README.md`. In one line: **no FUSE in the kernel, LoadPin+verity blocks out-of-tree
modules, and a signed boot chain (OTP fuses → RSA2048 SPL/U-Boot → verified `kernel.fit`) blocks a
rebuilt kernel.** The only userspace→kernel surface the AZ04 kernel accepts is a real block device with
a real filesystem, plus `loop` and device-mapper. Shadow-ext4 uses exactly those.

## Runtime model

Per inserted APFS stick, the edisksd hook would:

1. **Probe.** edisksd already reports `ID_FS_TYPE=apfs` (libblkid). On AZ04 only, instead of the RO HFS
   view path, enter the shadow flow. Refuse volumes with `decmpfs` compression or encryption (fall back
   to no mount, like a corrupt HFS+ volume falls back to RO).
2. **Scan.** Run the on-deck reader (libapfs) over the stick's APFS partition to enumerate every
   regular file's name, size, mode, mtime and physical extents. Budget it (nice, memory cap) like the
   `apfs-fuse`/`lklfuse` paths already are.
3. **Build the metadata image** on `/data` (small — directories + inodes only; a few MB for a big
   library). ext4, block size 4096 (matches APFS), extent-mapped, `^has_journal`. The image's logical
   size is `META + partition_size`; only the front `META` is ever populated. Reserve the external block
   range so extent-tree nodes stay in the front (see `apfs_shadow_mkfs.c`). This is the only novel
   artifact; everything downstream is stock kernel.
4. **Assemble** `dm-linear`: `[meta.img on /data][the stick's APFS partition]`. Two `loop` devices (the
   meta image, and the stick — or map the partition directly), one `dmsetup` table. The inode extents
   were offset by `META` so they land on the real file data.
5. **Mount** the dm device read-only, then give it the same writable `Engine Library` overlay view on
   `/data` the HFS+/APFS paths already use (`HFS_READONLY` handling in the hook).
6. **Eject / pull.** Unmount the view, unmount the dm device, `dmsetup remove`, detach the loops, delete
   the meta image. On a pulled stick, lazy-detach like the other paths. Nothing is ever written to the
   stick (it is mounted through a read-only loop; the ext4 is RO; the APFS bytes are never opened RW).

Rescan cost on insert is the main UX question (seconds on a big library). Options: cache the meta image
keyed by the APFS checkpoint xid + volume uuid, rebuild only when the stick changed.

## Components to build

| Piece | From the prototype | Production form |
| --- | --- | --- |
| APFS reader | `apfs_extents.py` | `libapfs` (sgan81/apfs-fuse, pinned in `tools/apfs-fuse/`) in a small C++ tool; walks the checkpoint ring, verifies Fletcher, detects `decmpfs`/crypto |
| ext4 builder | `apfs_shadow_mkfs.c` | same approach, static `libext2fs`; emits the directory tree + extent-tree inodes for the whole volume |
| Runtime | `assemble_shadow.sh` | C in the edisksd hook: loop + dm-linear + mount + view + teardown, mirroring the HFS+/`lklfuse` policy state machine |
| Packaging | — | `build-data-bundle.py`: ship `bin/apfs-shadow` in the **AZ04** bundle (the inverse of the current `--apfs-fuse`, which refuses AZ04); static aarch64, machine-checked like `fsck.hfsplus` |
| Build | — | `tools/apfs-shadow/build.sh` building libapfs + static libext2fs for aarch64, cached like `~/.cache/enginex-apfs-fuse/`; `e2fslibs-dev` + static e2fsprogs in the build host |
| Gate | — | static audit: `bin/apfs-shadow` is a static ARM64 ELF; AZ04 bootstrap sandbox builds a shadow mount over a captured APFS fixture and checks a byte-exact read |

## Tests (fail-before/pass-after)

- `apfs_shadow_mkfs` unit: contiguous, fragmented (>4 extents → extent tree), multi-file, max inline,
  and the raw-region-reservation invariant (no tree node ≥ `meta_blocks`).
- reader unit: single/multi-level b-tree, fragmented file, decmpfs → refused, crypto → refused.
- hook policy (mirror `test_edisksd_hook.c`): apfs probe → shadow build → mount → view; scan failure →
  no mount; decmpfs/crypto → no mount; eject busy → refused; pulled → lazy; build failure → no mount.
- `test_data_bundle`: `bin/apfs-shadow` packaged for PRIME 4 G2 / SYSTEM ONE, never for armhf; static;
  arch-checked. Fails on `main`.
- AZ04 bootstrap sandbox: end-to-end byte-exact read over a captured APFS image.
- `REGRESSION-CHECKLIST.md`: a new row, `[NO AUTOMATED TEST]` for the real-deck part.

## Open questions for the maintainer

1. Is the shadow-ext4 technique acceptable in principle for AZ04, or do you prefer leaving AZ04 APFS
   unsupported (as today)?
2. Rescan-on-insert latency vs. caching the meta image — acceptable budget?
3. `decmpfs` is common on macOS-authored sticks. Refuse those files, or decompress them into the meta
   image (copies data to `/data`, bounded by a size cap)?
4. A captured real APFS stick image as an `ENGINEX_LAB` fixture for the gate — who provides it?
