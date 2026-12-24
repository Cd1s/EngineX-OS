/* When the clean track sound (song_reader.h and keylock_curve.h, #464) has to do with less. No unit was there to try it on, so it looks after itself.
 *
 * Once per block, on the audio thread, with what the whole callback took: everything Engine and the hook compute for that block. The steps:
 * 0 the full filter, 1 the short one (32 taps), 2 Engine's own curve. Down when
 *  - the sound card reported a gap while a deck was read this way, or
 *  - SONG_GUARD_FULL / SONG_GUARD_HEAVY = 4 blocks close together took longer than they last: the card is living on what it has in hand, and a gap is
 *    next. Not earlier: with four decks, their Stems and effects Engine itself takes about four fifths of a block on the oldest units (24 % on the bench,
 *    which is 3.2 times faster; nobody could measure it on a unit), and reading and filtering a song cost what Engine's curve costs, half a per cent
 *    more at most. A lower limit would take the clean sound away from a unit that is well. A single late block says nothing: a load or a new page
 *    costs one now and then.
 * A deck without key lock is read in every block. One with key lock works for 10 to 25 ms at a time, in every fourth block or so: the blocks between two of
 * those are not counted, but what was seen before them is not forgotten, and a gap in one of them counts with the next.
 * After a step it waits SONG_GUARD_HOLD blocks (a third of a second), to see what that one brought. Up again only with the next load, so that it does not
 * go to and fro within a song. The reader fades every step (SR_FADE). */
#ifndef ENGINEX_SONG_GUARD_H
#define ENGINEX_SONG_GUARD_H

#include <stdint.h>

enum { SONG_GUARD_HEAVY = 4, SONG_GUARD_FULL = 16, SONG_GUARD_HOLD = 64, SONG_GUARD_LAST = 2, SONG_GUARD_NEAR = 16 };
enum { SONG_GUARD_NO_REASON, SONG_GUARD_TIME, SONG_GUARD_GAP };

struct song_guard {
    unsigned step, heat, hold, loads, percent; /* percent: of its time that the block took which made the last step */
    int why;
    uint64_t gaps;
    unsigned near; /* so many blocks more is the last one with the filter not long ago */
    int gapped;    /* a gap since then */
};

/* used: a deck was read by the filter in this block. gaps, loads: counters. Returns the step for the next block. */
static inline unsigned song_guard_block(struct song_guard *g, int used, uint64_t took_ns, uint64_t block_ns, uint64_t gaps, unsigned loads)
{
    const int gap = gaps != g->gaps;
    g->gaps = gaps;
    if (loads != g->loads) {
        g->loads = loads;
        g->step = g->heat = g->hold = g->near = 0;
        g->gapped = 0;
        g->why = SONG_GUARD_NO_REASON;
    }
    if (used && block_ns) g->near = SONG_GUARD_NEAR;
    else if (g->near) g->near--;
    g->gapped = g->near ? g->gapped | gap : 0;
    if (!g->near) g->heat = 0;
    if (!used || !block_ns) return g->step;
    const int had = g->gapped;
    g->gapped = 0;
    if (took_ns > block_ns) g->heat += SONG_GUARD_HEAVY;
    else if (g->heat) g->heat--;
    if (g->hold) {
        g->hold--;
        g->heat = 0;
        return g->step;
    }
    if ((had || g->heat >= SONG_GUARD_FULL) && g->step < SONG_GUARD_LAST) {
        const uint64_t percent = took_ns / (block_ns / 100 + 1);
        g->step++;
        g->heat = 0;
        g->hold = SONG_GUARD_HOLD;
        g->why = had ? SONG_GUARD_GAP : SONG_GUARD_TIME;
        g->percent = percent > 9999 ? 9999 : (unsigned)percent;
    }
    return g->step;
}

#endif
