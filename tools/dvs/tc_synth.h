/*
 * EngineX OS — test-only timecode synthesizer that can be read at any record position (#333).
 *
 * tc_synth_sample() gives the stereo signal of a timecode record at a fractional carrier cycle, so a test can play it at
 * any speed profile (steady, wow and flutter, scratches, stop and start) and knows the exact record position behind every
 * sample. Bits come from xwax's own definitions; the waveform matches test_dvs_decoder.c.
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 */
#ifndef ENGINEX_TC_SYNTH_H
#define ENGINEX_TC_SYNTH_H

#include "timecoder.h"
#include "timecoder_mk2.h"
#include "lut_mk2.h"

#include <math.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

struct tc_synth {
    const struct timecode_def *def;
    uint8_t *bits;
    size_t nbits;
};

static inline int tc_synth_open(struct tc_synth *s, const char *profile, double seconds) {
    memset(s, 0, sizeof *s);
    for (size_t i = 0; i < timecoder_definition_count(); i++) {
        const struct timecode_def *d = timecoder_definition_at(i);
        if (d && !strcmp(d->name, profile)) s->def = d;
    }
    if (!s->def) return 0;
    s->nbits = (size_t)(seconds * s->def->resolution) + 256u;
    if (!(s->bits = calloc(s->nbits, 1))) return 0;
    if (s->def->flags & TIMECODER_TRAKTOR_MK2) {
        struct timecode_def tmp = *s->def;
        mk2bits_t st = s->def->seed_mk2;
        for (size_t k = 0; k < s->nbits; k++) {
            s->bits[k] = (uint8_t)(u128_rshift(st, s->def->bits - 1).low & 1u);
            st = fwd_mk2(st, &tmp);
        }
        return 1;
    }
    unsigned st = s->def->seed;
    for (size_t k = 0; k < s->nbits; k++) {
        s->bits[k] = (uint8_t)((st >> (s->def->bits - 1)) & 1u);
        unsigned t = st & (s->def->taps | 1u), p = 0;
        for (; t; t >>= 1) p ^= t & 1u;
        st = (st >> 1) | (p << (s->def->bits - 1));
    }
    return 1;
}

static inline void tc_synth_close(struct tc_synth *s) { free(s->bits); s->bits = NULL; }

/* The record at `cyc` carrier cycles from its start, at full level 1.0. */
static inline void tc_synth_sample(const struct tc_synth *s, double cyc, double *l, double *r) {
    int f = s->def->flags;
    double ph = 2.0 * M_PI * cyc;
    if (f & TIMECODER_TRAKTOR_MK2) {
        double k = floor(cyc);
        size_t i = k < 0.0 ? 0u : (size_t)k < s->nbits ? (size_t)k : s->nbits - 1u;
        *l = (s->bits[i] ? 1.0 : 4500.0 / 23500.0) * sin(ph);
        *r = 14000.0 / 23500.0 * cos(ph);
        return;
    }
    double k = floor(cyc + 0.25);
    size_t i = k < 0.0 ? 0u : (size_t)k < s->nbits ? (size_t)k : s->nbits - 1u;
    double amp = s->bits[i] ? 1.0 : 7500.0 / 16000.0;
    if (f & TIMECODER_SWITCH_POLARITY) ph += M_PI;
    double prim = amp * cos(ph), sec = amp * sin(ph) * ((f & TIMECODER_SWITCH_PHASE) ? -1.0 : 1.0);
    *l = (f & TIMECODER_SWITCH_PRIMARY) ? prim : sec;
    *r = (f & TIMECODER_SWITCH_PRIMARY) ? sec : prim;
}

/* A turntable through a phono input: level follows the needle's speed (flat above half speed), channel gain and azimuth
 * errors, surface noise, turntable rumble and mains hum. `level` is the peak at playing speed. */
struct tc_turntable {
    double level, gain_r, azimuth_cyc, noise, rumble, hum;
    uint32_t rng;
};

static inline double tc_synth_noise(uint32_t *g) {
    double a = 0.0;
    for (int i = 0; i < 6; i++) {
        *g ^= *g << 13; *g ^= *g >> 17; *g ^= *g << 5;
        a += (double)(*g & 0xffffffu) / 16777216.0 - 0.5;
    }
    return a * 1.41421356; /* sum of 6 uniforms: sigma 0.7071 */
}

static inline void tc_turntable_sample(const struct tc_synth *s, struct tc_turntable *t, double cyc, double speed,
                                       double time_s, int16_t out[2]) {
    double l, r, unused, a = fabs(speed) * 2.0, still = fabs(speed) < 1e-3 ? 0.0 : 1.0;
    if (a > 1.0) a = 1.0;
    tc_synth_sample(s, cyc, &l, &unused);
    tc_synth_sample(s, cyc + t->azimuth_cyc, &unused, &r);
    double low = t->rumble * still * sin(2.0 * M_PI * 8.0 * time_s) + t->hum * sin(2.0 * M_PI * 50.0 * time_s);
    double v[2] = {l * t->level * a + low + t->noise * tc_synth_noise(&t->rng),
                   r * t->level * a * t->gain_r + low + t->noise * tc_synth_noise(&t->rng)};
    for (int c = 0; c < 2; c++) out[c] = (int16_t)lrint(v[c] > 32767.0 ? 32767.0 : v[c] < -32768.0 ? -32768.0 : v[c]);
}

/* The speed of a turntable session, 31 s: the platter starts with the needle on the record (0.7 s to full speed), steady,
 * wow and flutter, slow and fast scratches, a hand stop with a release, and a stop longer than the 2 s after which a deck
 * goes back to the DJ. */
static inline double tc_feel_ramp(double t, double at, double len, double a, double b) {
    double x = (t - at) / len;
    return x <= 0.0 ? a : x >= 1.0 ? b : a + (b - a) * (0.5 - 0.5 * cos(M_PI * x));
}
#define TC_FEEL_SECONDS 31.0
static inline double tc_feel_speed(double t) {
    if (t < 5.0) return t < 0.3 ? 0.0 : t < 1.0 ? (t - 0.3) / 0.7 : 1.0;
    if (t < 11.0) return 1.0 + 0.001 * sin(2.0 * M_PI * 0.5556 * t) + 0.0006 * sin(2.0 * M_PI * 6.3 * t) + 0.0003 * sin(2.0 * M_PI * 22.0 * t);
    if (t < 16.0) return 2.5 * sin(2.0 * M_PI * 2.5 * (t - 11.0));
    if (t < 18.0) return 5.0 * sin(2.0 * M_PI * 5.0 * (t - 16.0));
    if (t < 19.0) return 0.0;
    if (t < 23.0) return tc_feel_ramp(t, 19.0, 0.06, 0.0, 1.0);
    if (t < 26.5) return tc_feel_ramp(t, 23.0, 0.04, 1.0, 0.0);
    return tc_feel_ramp(t, 26.5, 0.06, 0.0, 1.0);
}

#endif
