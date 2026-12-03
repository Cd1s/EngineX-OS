#!/bin/bash
# Final prototype step (run in tools/buildhost container): build a shadow ext4 whose file data
# blocks point at a real APFS file's physical extents, glue [meta][raw-apfs-image] with dm-linear,
# mount read-only, and confirm the file reads back byte-identical to the macOS original.
# Fragmented files get a real ext4 extent tree via libext2fs (apfs_shadow_mkfs), not a <=4 inline hack.
#   usage: assemble_shadow.sh [<raw.img> <track.src> <plan.json> [<materialize>]]   (defaults to .fixture/*)
# Hybrid: <materialize> is a file whose bytes are copied into the metadata region instead of being
# referenced. That is how a driver would serve the files it cannot reference (decmpfs-compressed ones,
# after decompressing them): same file system, same mount, data on /data instead of on the stick.
set -euo pipefail
BS=4096
HERE=/src/prototypes/apfs-shadow-ext4
FIX=$HERE/.fixture
RAW=$(readlink -f "${1:-$FIX/raw.img}"); SRC=$(readlink -f "${2:-$FIX/track.src}"); PLAN=$(readlink -f "${3:-$FIX/plan.json}")
MAT=${4:+$(readlink -f "$4")}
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

if [ -n "$MAT" ]; then
  echo "== hybrid: copy one file into the metadata region (stand-in for a decompressed decmpfs file)"
  debugfs -w -R "write $MAT copied.bin" meta.img >/dev/null 2>&1
  LAST=$(debugfs -R "blocks copied.bin" meta.img 2>/dev/null | tr ' ' '\n' | grep -E '^[0-9]+$' | sort -n | tail -1)
  [ -n "$LAST" ] && [ "$LAST" -lt $((META/BS)) ] || { echo "FAIL: copied file has a block outside the metadata region ($LAST)"; exit 1; }
  echo "   copied.bin: $(stat -c %s "$MAT") bytes, highest block $LAST < $((META/BS)) (metadata region)"
fi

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
  if [ -n "$MAT" ]; then
    cmp -s mnt/copied.bin "$MAT" || { echo "FAIL: copied file differs"; exit 1; }
    echo "   hybrid: copied.bin reads back byte-identical next to the referenced file"
  fi
  echo; echo "PASS: APFS file served read-only via shadow ext4 + dm-linear, byte-exact, zero data copied."
else
  echo "FAIL: content mismatch"; exit 1
fi
