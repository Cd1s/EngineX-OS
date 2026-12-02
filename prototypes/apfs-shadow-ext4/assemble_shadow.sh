#!/bin/bash
# Final prototype step (run in tools/buildhost container): build a shadow ext4 whose file data
# blocks point at a real APFS file's physical extents, glue [meta][raw-apfs-image] with dm-linear,
# mount read-only, and confirm the file reads back byte-identical to the macOS original.
# Fragmented files get a real ext4 extent tree via libext2fs (apfs_shadow_mkfs), not a <=4 inline hack.
#   usage: assemble_shadow.sh [<raw.img> <track.src> <plan.json>]   (defaults to .fixture/*)
set -euo pipefail
BS=4096
HERE=/src/prototypes/apfs-shadow-ext4
FIX=$HERE/.fixture
RAW=${1:-$FIX/raw.img}; SRC=${2:-$FIX/track.src}; PLAN=${3:-$FIX/plan.json}
W=/work/tmp/shadow-apfs; rm -rf "$W"; mkdir -p "$W"/mnt; cd "$W"
command -v dmsetup >/dev/null || { apt-get update -qq && apt-get install -y -qq dmsetup >/dev/null 2>&1; }
[ -f /usr/include/ext2fs/ext2fs.h ] || { apt-get update -qq && apt-get install -y -qq e2fslibs-dev >/dev/null 2>&1; }

echo "== compile the libext2fs shadow builder (extent-tree capable)"
cc -O2 -o apfs_shadow_mkfs "$HERE/apfs_shadow_mkfs.c" -lext2fs -lcom_err

META=$((32 * 1024 * 1024))                 # front region for ext4 metadata (stand-in for eMMC /data)
RAWSZ=$(stat -c %s "$RAW")
TOTAL=$((META + RAWSZ))
NEXT=$(python3 -c "import json;print(len(json.load(open('$PLAN'))['extents']))")
echo "kernel: $(uname -r)   META=$META raw=$RAWSZ total=$TOTAL   file extents=$NEXT"

echo "== build the ext4 metadata image (front holds all read metadata; later groups land in the raw region)"
truncate -s "$TOTAL" meta.img
mke2fs -q -t ext4 -b $BS -O ^has_journal,^resize_inode,^flex_bg,^metadata_csum,^64bit -N 256 -I 256 meta.img >/dev/null

echo "== map the APFS physical extents into the shadow inode (device-block coordinates)"
python3 -I - "$PLAN" "$META" "$BS" > map.txt <<'PY'
import json, sys
plan = json.load(open(sys.argv[1])); META = int(sys.argv[2]); BS = int(sys.argv[3])
for e in plan["extents"]:
    assert (META + e["abs_byte_offset"]) % BS == 0, "extent not block-aligned"
    lblk = e["logical"] // BS
    dblk = (META + e["abs_byte_offset"]) // BS     # device block in the assembled dm-linear device
    nblk = (e["length"] + BS - 1) // BS
    print(lblk, dblk, nblk)
PY
SIZE=$(python3 -c "import json;print(json.load(open('$PLAN'))['file_size'])")
./apfs_shadow_mkfs meta.img track.bin "$SIZE" $((META/BS)) < map.txt

echo "== glue [meta][raw-apfs] with dm-linear, mount RO"
LM=$(losetup --show -rf meta.img)
LR=$(losetup --show -rf "$RAW")
cleanup(){ mountpoint -q mnt && umount mnt||true; dmsetup remove shadow 2>/dev/null||true; losetup -d "$LM" 2>/dev/null||true; losetup -d "$LR" 2>/dev/null||true; }
trap cleanup EXIT
dmsetup create shadow --table "0 $((META/512)) linear $LM 0
$((META/512)) $((RAWSZ/512)) linear $LR 0"
dmsetup mknodes shadow || true
DM=/dev/mapper/shadow; [ -b "$DM" ] || DM=$(readlink -f "/dev/$(dmsetup info -c --noheadings -o blkdevname shadow)")
mount -o ro "$DM" mnt

echo "== verify: the shadow file reads back byte-identical to the macOS APFS original"
if cmp -s mnt/track.bin "$SRC"; then
  echo "   sha shadow: $(sha256sum < mnt/track.bin | cut -c1-16)   origin: $(sha256sum < "$SRC" | cut -c1-16)"
  echo "   size: $(stat -c %s mnt/track.bin) bytes, served through $NEXT APFS extent(s)"
  (echo x > mnt/track.bin) 2>&1 | sed 's/^/   RO check: /' || true
  echo; echo "PASS: APFS file served read-only via shadow ext4 + dm-linear, byte-exact, zero data copied."
else
  echo "FAIL: content mismatch"; exit 1
fi
