/* Engine trusts the counts inside two fields of a song's library row (official bug; feature field-guard, docs/OFFICIAL-BUGS.md).
 *
 * beatData, uncompressed: two doubles and a byte, then two beat grids, each a 64-bit count and count * 24 bytes of markers. The 32-bit
 * programs make room for the low half of the count and then read by all of it: a count with its upper half set writes past the memory
 * that was asked for. Every program ends by an uncaught exception at a count that is merely far too large. Two bytes too many in front
 * of the first count are enough for either.
 * overviewWaveFormData, uncompressed: a 64-bit count, a second one, a double, then count * 3 bytes. A count far too large ends the
 * program the same way.
 *
 * A field whose counts name more than it holds cannot be right: Engine is given an empty one instead, which it takes for a song that
 * has no grid or overview yet. Nothing is changed in the library. A field with its counts inside its own bytes, every one that a
 * program writes, goes to Engine as it is. */
#ifndef ENGINEX_FIELD_GUARD_H
#define ENGINEX_FIELD_GUARD_H
#include <stddef.h>
#include <stdint.h>

/* Qt 6: what a decoder is handed, a QByteArray. All zero is an empty one. */
struct sc_fg_bytes {
    void *data;
    const unsigned char *ptr;
    ptrdiff_t size;
};

static inline uint64_t sc_fg_be64(const unsigned char *p) {
    uint64_t v = 0;
    for (int i = 0; i < 8; i++) v = v << 8 | p[i];
    return v;
}

/* Every marker that a grid's count names is in the field. With fewer than 8 bytes left Engine reads a count of 0. */
static inline int sc_fg_beats_fit(const unsigned char *p, ptrdiff_t size) {
    ptrdiff_t at = 17;
    for (int grid = 0; grid < 2 && size - at >= 8; grid++) {
        uint64_t count = sc_fg_be64(p + at);
        at += 8;
        if (count > (uint64_t)(size - at) / 24) return 0;
        at += (ptrdiff_t)count * 24;
    }
    return 1;
}

/* Every column that the first count names is in the field (Engine reads no more of them than the second allows). */
static inline int sc_fg_overview_fits(const unsigned char *p, ptrdiff_t size) {
    if (size < 8) return 1;
    uint64_t count = sc_fg_be64(p);
    return !count || (size >= 24 && count <= (uint64_t)(size - 24) / 3);
}
#endif
