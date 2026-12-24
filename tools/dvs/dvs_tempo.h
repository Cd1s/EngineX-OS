/*
 * EngineX OS — the speed of a timecode record as a number to read (#537)
 *
 * The deck runs with the record sample by sample; a number that did would dance. This is the calm one for the screen: how far
 * the record moved (dvs_motion.h, exact) over one turn of the platter, which cancels wow and an off-centre hole, since both
 * repeat once a turn. Moving the turntable's pitch slider is seen by comparing with the same place of the turn before; the
 * mean begins anew where the slider stops, so the number follows within half a second and then settles. While the record is
 * scratched, stopped or turned backwards the last steady number stays.
 *
 * Original EngineX code, no xwax/Mixxx in here.
 * SPDX-License-Identifier: GPL-3.0-or-later
 */
#ifndef ENGINEX_DVS_TEMPO_H
#define ENGINEX_DVS_TEMPO_H

#include "../ui-mod/dvs_motion.h"

#include <math.h>

#define DVS_TEMPO_TURN 1.8           /* one turn at 33 1/3 rpm: seconds of the record */
#define DVS_TEMPO_POINT 0.010        /* s: what is kept of the past */
#define DVS_TEMPO_POINTS 900u        /* three turns at two thirds of the speed */
#define DVS_TEMPO_SHORT 0.3          /* s: the speed right now */
#define DVS_TEMPO_FIRST 0.5          /* s of steady turning before there is a number */
#define DVS_TEMPO_STEADY 0.03        /* three tenths of a second within 3 %: nobody's hand is on the record */
#define DVS_TEMPO_MOVED 0.0025       /* another speed than one turn ago: the slider was moved, */
#define DVS_TEMPO_MOVING 0.0015      /* and still is */
#define DVS_TEMPO_AWAY 0.012         /* the same, without a steady turn to compare with: more than a badly centred record does */
#define DVS_TEMPO_SURE 0.15          /* s: a hand on the record is far beyond 3 % by then, a slider is not */
#define DVS_TEMPO_SLOPE 0.008        /* in two tenths of a second */
#define DVS_TEMPO_LATE 0.1           /* s that are left out: a hand may just have come down on the record */
#define DVS_TEMPO_STILL 0.0003       /* the last digit stands still */
#define DVS_TEMPO_FINE 3.0           /* turns: then the number is set right once, to the last digit */
#define DVS_TEMPO_EVERY 0.1          /* s between two numbers */
#define DVS_TEMPO_BIT 64u            /* samples: the speed of a record that is just being let go */
#define DVS_TEMPO_STANDS 0.05
#define DVS_TEMPO_HUM 0.2            /* slower than this it may as well be the mains (50 to 150 Hz) in the lead of a record that stands, */
#define DVS_TEMPO_MAINS 0.04         /* s: over two of its cycles; within one it turns by fits and starts */

struct dvs_tempo {
    struct dvs_motion motion;
    struct dvs_motion_coef coef;
    double block;                    /* how far the last block moved the record, in seconds of it */
    double rest;                     /* s without a movement that could be measured; the reader sets it back */
    double slow;                     /* s on the way from standing to turning, the last time: a needle put down on a turning platter has none */
    double sure;                     /* how far it moved in all, without what may be hum; the reader sets it back, */
    double hums;                     /* and the seconds of that */
    double bit, part;                /* the movement in the DVS_TEMPO_BIT samples and in the DVS_TEMPO_MAINS under way */
    double alone;                    /* one DVS_TEMPO_MAINS at a record's speed: noise can do that; counts once the next is as fast */
    unsigned bits, parts;
    int going;                       /* its direction */
    double way, time;                /* of the point under way: seconds of the record, seconds */
    double ways[DVS_TEMPO_POINTS], times[DVS_TEMPO_POINTS]; /* sums since the start, at every point */
    unsigned n;                      /* points so far */
    double since;                    /* the mean may begin here */
    double steady;                   /* seconds of steady turning in a row */
    double moved;                    /* the slider was, since then: show the new speed before a whole turn is through; 0 = not */
    double told;                     /* when `speed` changed last */
    int fine;                        /* `speed` is the mean of three turns */
    double speed;                    /* 1.0 = as it was cut; 0 = no number yet */
};

static inline void dvs_tempo_forget(struct dvs_tempo *t) {
    t->block = t->sure = t->hums = t->rest = t->slow = t->bit = t->part = t->alone = t->way = t->time = t->since = t->steady = t->told = t->speed = t->moved = 0.0;
    t->fine = t->going = 0;
    t->n = t->bits = t->parts = 0u;
    dvs_motion_stand(&t->motion);
}

/* Blocks are missing here: what comes next owes nothing to what was before. The number stays. */
static inline void dvs_tempo_gap(struct dvs_tempo *t) { t->steady = 0.0; }

static inline void dvs_tempo_moved(struct dvs_tempo *t, double way, unsigned rate) {
    t->bit += way;
    if (++t->bits == DVS_TEMPO_BIT) {
        const double v = fabs(t->bit) * (double)rate / (double)DVS_TEMPO_BIT;
        if (v < DVS_TEMPO_STANDS) t->slow = 0.0;
        else if (v >= 2.0 * DVS_TEMPO_STANDS && v < 0.75) t->slow += (double)DVS_TEMPO_BIT / (double)rate;
        t->bit = 0.0;
        t->bits = 0u;
    }
    t->part += way;
    if ((double)++t->parts >= DVS_TEMPO_MAINS * (double)rate) {
        if (fabs(t->part) < DVS_TEMPO_HUM * DVS_TEMPO_MAINS) {
            t->hums += DVS_TEMPO_MAINS;
            t->alone = 0.0;
            t->going = 0;
        } else if (t->going && t->part * t->going > 0.0) {
            t->sure += t->alone + t->part;
            t->alone = 0.0;
        } else {
            t->alone = t->part;
            t->going = t->part > 0.0 ? 1 : -1;
        }
        t->part = 0.0;
        t->parts = 0u;
    }
}

static inline const double *dvs_tempo_at(const double *v, const struct dvs_tempo *t, unsigned back) {
    return &v[(t->n - 1u - back) % DVS_TEMPO_POINTS];
}

/* The mean speed from `a` seconds ago to `b` seconds ago; 0 when that is not known (any more). */
static inline double dvs_tempo_mean(const struct dvs_tempo *t, double a, double b) {
    const double now = t->n ? *dvs_tempo_at(t->times, t, 0u) : 0.0;
    double w[2] = {0.0, 0.0}, s[2] = {0.0, 0.0};
    const double want[2] = {b, a};
    unsigned back = 0u, have = t->n < DVS_TEMPO_POINTS ? t->n : DVS_TEMPO_POINTS;
    for (int k = 0; k < 2; k++) {
        while (back < have && now - *dvs_tempo_at(t->times, t, back) < want[k] - 1e-9) back++;
        if (back >= have) return 0.0;
        w[k] = *dvs_tempo_at(t->ways, t, back);
        s[k] = *dvs_tempo_at(t->times, t, back);
    }
    return s[0] - s[1] > 1e-6 ? (w[0] - w[1]) / (s[0] - s[1]) : 0.0;
}

static inline void dvs_tempo_point(struct dvs_tempo *t, double step) {
    const double now = *dvs_tempo_at(t->times, t, 0u), third = DVS_TEMPO_SHORT / 3.0;
    const double v = dvs_tempo_mean(t, DVS_TEMPO_SHORT, 0.0);
    double low = v, high = v, newest = 0.0, part = 0.0;
    for (int k = 0; k < 3; k++) {
        part = dvs_tempo_mean(t, third * (k + 1), third * k);
        if (k == 0) newest = part;
        if (part < low) low = part;
        if (part > high) high = part;
    }
    if (!(v > 0.3 && v < 3.0) || high - low > DVS_TEMPO_STEADY * v) {
        t->steady = 0.0;
        return;
    }
    if (t->steady == 0.0) {
        t->since = now - third; /* three tenths were steady, the first of them less so */
        t->steady = DVS_TEMPO_SHORT;
        t->moved = 0.0;
    }
    t->steady += step;
    const double turn = DVS_TEMPO_TURN / v, before = t->steady >= turn + 2.0 * DVS_TEMPO_SHORT ? dvs_tempo_mean(t, turn + DVS_TEMPO_SHORT, turn) : 0.0;
    if (before > 0.0) {
        const double now_to_then = v / before, past = dvs_tempo_mean(t, 2.0 * DVS_TEMPO_SHORT, DVS_TEMPO_SHORT),
                     past_then = dvs_tempo_mean(t, turn + 2.0 * DVS_TEMPO_SHORT, turn + DVS_TEMPO_SHORT);
        if (fabs(now_to_then - 1.0) > DVS_TEMPO_MOVED && past > 0.0 && past_then > 0.0 && fabs(now_to_then * past_then / past - 1.0) > DVS_TEMPO_MOVING) {
            t->since = now - DVS_TEMPO_SHORT;
            if (t->moved == 0.0) t->moved = now;
        }
    }
    else if (fabs(newest / part - 1.0) > DVS_TEMPO_SLOPE) t->since = now - DVS_TEMPO_SHORT; /* still on its way to its new speed */
    double span = now - t->since, mean = dvs_tempo_mean(t, span < turn + DVS_TEMPO_LATE ? span : turn + DVS_TEMPO_LATE, DVS_TEMPO_LATE);
    if (mean <= 0.0 || (before <= 0.0 && fabs(v / mean - 1.0) > DVS_TEMPO_AWAY)) {
        t->since = now - DVS_TEMPO_SHORT;
        span = DVS_TEMPO_SHORT;
        mean = dvs_tempo_mean(t, DVS_TEMPO_SHORT, DVS_TEMPO_LATE);
    }
    if (mean <= 0.0 || t->steady < DVS_TEMPO_FIRST || (t->speed > 0.0 && now - t->told < DVS_TEMPO_EVERY)) return;
    const int whole = span >= turn + DVS_TEMPO_LATE;
    if (whole) t->moved = 0.0;
    if (!t->fine && span >= (DVS_TEMPO_FINE + 1.0) * turn) { /* the first turn may still hold the end of the change */
        const double all = dvs_tempo_mean(t, DVS_TEMPO_FINE * turn + DVS_TEMPO_LATE, DVS_TEMPO_LATE);
        t->fine = 1;
        if (all > 0.0 && fabs(all / mean - 1.0) < DVS_TEMPO_MOVED) t->speed = all;
        return;
    }
    if (t->speed > 0.0 && fabs(mean / t->speed - 1.0) < (whole ? DVS_TEMPO_STILL : t->moved > 0.0 && now - t->moved > DVS_TEMPO_SURE ? 0.001 : DVS_TEMPO_AWAY)) return;
    t->speed = mean;
    t->told = now;
    t->fine = 0;
}

/* One captured block of the deck's input. carrier: the record's tone in Hz, negative when it turns the other way; 0 = no record is known. */
static inline double dvs_tempo_feed(struct dvs_tempo *t, const int16_t *pcm, uint32_t frames, unsigned rate, int carrier) {
    t->block = 0.0;
    if (!carrier) {
        if (t->n || t->speed > 0.0) dvs_tempo_forget(t);
        return 0.0;
    }
    if (t->coef.box == 0u || t->coef.carrier != carrier || t->coef.rate != rate) {
        dvs_motion_coef_set(&t->coef, rate, carrier);
        dvs_tempo_forget(t);
    }
    for (uint32_t i = 0u; i < frames; i++) {
        const double way = (double)dvs_motion_sample(&t->motion, &t->coef, (float)pcm[i * 2u], (float)pcm[i * 2u + 1u]) / (double)carrier;
        t->way += way;
        t->block += way;
        dvs_tempo_moved(t, way, rate);
        if (!t->motion.moving) t->rest += 1.0 / (double)rate;
        t->time += 1.0 / (double)rate;
        if (t->time < DVS_TEMPO_POINT) continue;
        const double step = t->time;
        const double w = t->n ? *dvs_tempo_at(t->ways, t, 0u) : 0.0, s = t->n ? *dvs_tempo_at(t->times, t, 0u) : 0.0;
        t->ways[t->n % DVS_TEMPO_POINTS] = w + t->way;
        t->times[t->n % DVS_TEMPO_POINTS] = s + step;
        t->n++;
        t->way = t->time = 0.0;
        dvs_tempo_point(t, step);
    }
    return t->speed;
}

#endif /* ENGINEX_DVS_TEMPO_H */
