#!/usr/bin/env python3
# Minimal read-only APFS reader for the shadow-ext4 prototype: given a raw disk image (GPT + APFS),
# find a file's physical extents (phys block + length) on the APFS partition, WITHOUT the kernel
# or FUSE. Validates the premise that uncompressed APFS file data can be referenced by block.
# Not production: handles the common single/low-level b-tree shapes a freshly written volume makes.
import struct, sys, json, hashlib

SECTOR = 512
# GPT type GUID 7C3457EF-0000-11AA-AA11-00306543ECAC as stored on disk (first three fields little-endian)
APFS_PART_GUID = bytes.fromhex("ef57347c0000aa11aa1100306543ecac")
OBJ_PHYS = 32
# b-tree node flags
BTNODE_ROOT, BTNODE_LEAF, BTNODE_FIXED = 0x1, 0x2, 0x4
BTREE_INFO_SZ = 40
# object types (low 16 bits of o_type) / j_key types (high 4 bits of obj_id_and_type)
TYPE_FILE_EXTENT = 8

def u16(b, o): return struct.unpack_from("<H", b, o)[0]
def u32(b, o): return struct.unpack_from("<I", b, o)[0]
def u64(b, o): return struct.unpack_from("<Q", b, o)[0]

class Img:
    def __init__(self, path):
        self.f = open(path, "rb"); self.size = self.f.seek(0, 2)
    def read_at(self, off, n): self.f.seek(off); return self.f.read(n)

def find_apfs_partition(img):
    """Return (whole-disk byte offset, byte length) of the one APFS partition.
    A partition counts only if its GPT type GUID is APFS, it lies inside the image and it starts with
    a container superblock; an EFI or other partition in front of it is skipped. No GPT but NXSB at
    byte 0 means the image is an already identified APFS partition (offset 0)."""
    if img.read_at(OBJ_PHYS, 4) == b"NXSB": return 0, img.size
    hdr = img.read_at(1 * SECTOR, SECTOR)
    if hdr[:8] != b"EFI PART": raise SystemExit("neither a GPT disk nor an APFS partition")
    part_lba = u64(hdr, 72); nparts = u32(hdr, 80); psize = u32(hdr, 84)
    if not (128 <= psize <= 4096 and nparts <= 1024): raise SystemExit("implausible GPT entry table")
    table = img.read_at(part_lba * SECTOR, nparts * psize)
    found = []
    for i in range(nparts):
        e = table[i*psize:(i+1)*psize]
        if len(e) < 48 or e[:16] != APFS_PART_GUID: continue
        first, last = u64(e, 32), u64(e, 40)
        if not (first <= last and (last + 1) * SECTOR <= img.size):
            raise SystemExit(f"GPT entry {i}: APFS partition outside the image")
        if img.read_at(first * SECTOR + OBJ_PHYS, 4) != b"NXSB":
            raise SystemExit(f"GPT entry {i}: APFS type GUID but no container superblock")
        found.append((first * SECTOR, (last - first + 1) * SECTOR))
    if len(found) != 1: raise SystemExit(f"expected exactly one APFS partition, found {len(found)}")
    return found[0]

class Apfs:
    def __init__(self, img, part_off, part_len):
        self.img = img; self.base = part_off; self.part_len = part_len
        nxsb = self.blk0 = img.read_at(part_off, 4096)
        assert nxsb[OBJ_PHYS:OBJ_PHYS+4] == b"NXSB", "no NXSB"
        self.bs = u32(nxsb, 36)
        assert self.bs == 4096, f"block size {self.bs} unsupported by prototype"
        self.nx_omap_oid = u64(nxsb, 160)
        self.max_fs = u32(nxsb, 180)
        self.fs_oid0 = u64(nxsb, 184)  # nx_fs_oid[0], virtual oid of first volume APSB

    def block(self, paddr):
        if (paddr + 1) * self.bs > self.part_len: raise SystemExit(f"block {paddr} outside the APFS partition")
        return self.img.read_at(self.base + paddr * self.bs, self.bs)

    def btree_root_of_omap(self, omap_paddr):
        om = self.block(omap_paddr)
        return u64(om, 48)  # om_tree_oid (physical)

    def node_entries(self, paddr):
        """Return (level, is_leaf, [(key_bytes, val_bytes), ...]) for a b-tree node block."""
        n = self.block(paddr)
        flags = u16(n, 32); level = u16(n, 34); nkeys = u32(n, 36)
        ts_off, ts_len = u16(n, 40), u16(n, 42)
        fixed = bool(flags & BTNODE_FIXED); leaf = bool(flags & BTNODE_LEAF); root = bool(flags & BTNODE_ROOT)
        toc = 56 + ts_off
        key_area = 56 + ts_off + ts_len
        val_base = self.bs - (BTREE_INFO_SZ if root else 0)
        out = []
        for i in range(nkeys):
            if fixed:
                k_off = u16(n, toc + i*4 + 0); v_off = u16(n, toc + i*4 + 2)
                k_len = 16  # omap_key
                v_len = 16 if leaf else 8
            else:
                k_off = u16(n, toc + i*8 + 0); k_len = u16(n, toc + i*8 + 2)
                v_off = u16(n, toc + i*8 + 4); v_len = u16(n, toc + i*8 + 6)
            INVALID = 0xffff
            key = n[key_area + k_off: key_area + k_off + k_len]
            val = b"" if v_off == INVALID else n[val_base - v_off: val_base - v_off + v_len]
            out.append((key, val))
        return level, leaf, out

    def omap_resolve(self, tree_paddr, target_oid):
        """Resolve a virtual oid to a physical block via an omap b-tree (fixed kv)."""
        level, leaf, ents = self.node_entries(tree_paddr)
        if not leaf:
            # descend: pick child whose key oid <= target (entries sorted); simplest: last <= target
            child = None
            for key, val in ents:
                ok_oid = u64(key, 0)
                if ok_oid <= target_oid: child = u64(val, 0)
            return self.omap_resolve(child, target_oid)
        best = None
        for key, val in ents:
            ok_oid = u64(key, 0); ok_xid = u64(key, 8)
            if ok_oid == target_oid:
                ov_paddr = u64(val, 8)
                if best is None or ok_xid >= best[0]: best = (ok_xid, ov_paddr)
        if best is None: raise SystemExit(f"oid {target_oid} not in omap")
        return best[1]

    def walk_fs_file_extents(self, fs_root_paddr, vol_tree):
        """Collect FILE_EXTENT records from the volume fs-tree: {oid: [(logical, length, phys_block)]}.
        The fs-tree is a VIRTUAL b-tree: internal child pointers are virtual oids resolved via the
        volume omap (vol_tree) to physical blocks."""
        extents = {}
        def walk(paddr):
            level, leaf, ents = self.node_entries(paddr)
            if not leaf:
                for key, val in ents:
                    child_oid = u64(val, 0)                       # virtual oid, not a paddr
                    walk(self.omap_resolve(vol_tree, child_oid))
                return
            for key, val in ents:
                if len(key) < 8: continue
                oid_and_type = u64(key, 0)
                rtype = (oid_and_type >> 60) & 0xf
                oid = oid_and_type & 0x0fffffffffffffff
                if rtype != TYPE_FILE_EXTENT: continue
                # j_file_extent_key: j_key(8) + le64 logical_addr
                logical = u64(key, 8)
                # j_file_extent_val: le64 len_and_flags, le64 phys_block_num, le64 crypto_id
                length = u64(val, 0) & 0x00ffffffffffffff
                phys = u64(val, 8)
                extents.setdefault(oid, []).append((logical, length, phys))
        walk(fs_root_paddr)
        for oid in extents: extents[oid].sort()
        return extents

def main():
    img_path, expect_path, out_json = sys.argv[1], sys.argv[2], sys.argv[3]
    img = Img(img_path)
    part_off, part_len = find_apfs_partition(img)
    print(f"APFS partition: offset {part_off} ({part_off//SECTOR} LBA), {part_len} bytes")
    a = Apfs(img, part_off, part_len)
    print(f"NXSB: block_size={a.bs}, nx_omap_oid={a.nx_omap_oid}, fs_oid[0]={a.fs_oid0}")
    # container omap -> resolve volume APSB (virtual) to a physical block
    nx_tree = a.btree_root_of_omap(a.nx_omap_oid)
    apsb_paddr = a.omap_resolve(nx_tree, a.fs_oid0)
    apsb = a.block(apsb_paddr)
    assert apsb[OBJ_PHYS:OBJ_PHYS+4] == b"APSB", "no APSB at resolved block"
    vol_omap_oid = u64(apsb, 128); root_tree_oid = u64(apsb, 136)
    volname = apsb[704:736].split(b"\0")[0].decode(errors="replace")
    print(f"volume APSB @blk {apsb_paddr}: name={volname!r}, omap_oid={vol_omap_oid}, root_tree_oid(virtual)={root_tree_oid}")
    # volume omap -> resolve fs-tree root (virtual) to physical
    vol_tree = a.btree_root_of_omap(vol_omap_oid)
    fs_root = a.omap_resolve(vol_tree, root_tree_oid)
    print(f"fs-tree root @blk {fs_root}")
    extents = a.walk_fs_file_extents(fs_root, vol_tree)
    expect = open(expect_path, "rb").read()
    want = len(expect)
    # pick the file whose total extent length == our known file size
    target = None
    for oid, exs in extents.items():
        total = sum(l for _, l, _ in exs)
        print(f"  inode {oid}: {len(exs)} extent(s), total {total} bytes")
        if total == want: target = (oid, exs)
    if not target: raise SystemExit("no inode matches the known file size")
    oid, exs = target
    print(f"=> target inode {oid}: {len(exs)} extent(s)")
    # reassemble the file straight from raw bytes via the physical extents, compare to the original
    buf = bytearray()
    plan = []
    for logical, length, phys in exs:
        nblocks = (length + a.bs - 1) // a.bs
        part_rel = phys * a.bs                      # byte offset inside the APFS partition
        if part_rel + nblocks * a.bs > part_len: raise SystemExit(f"extent at block {phys} runs past the APFS partition")
        abs_off = part_off + part_rel               # byte offset on the whole disk
        data = img.read_at(abs_off, length)
        buf += data
        plan.append({"logical": logical, "length": length, "phys_block": phys,
                     "part_byte_offset": part_rel, "abs_byte_offset": abs_off, "nblocks": nblocks})
    ok = bytes(buf) == expect
    print(f"reassembled {len(buf)} bytes; sha {hashlib.sha256(buf).hexdigest()[:16]} vs {hashlib.sha256(expect).hexdigest()[:16]}")
    print("BYTE-EXACT MATCH" if ok else "MISMATCH")
    json.dump({"part_off": part_off, "part_len": part_len, "block_size": a.bs, "file_size": want,
               "match": ok, "extents": plan}, open(out_json, "w"), indent=2)
    sys.exit(0 if ok else 1)

if __name__ == "__main__":
    main()
