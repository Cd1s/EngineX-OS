/* EngineX OS - Real-time RMX FX & Micro-Sampler DSP (#237 RT-safe).
 *
 * Header-only C11 for Engine's master audio callback:
 *   - Zero allocation, zero locks, zero syscalls, zero libm, zero bulk memset/memcpy.
 *   - Lock-free triple-buffered control snapshot (wait-free, TSan-clean).
 *   - Private double-buffered int16_t sample banks with acquire/release bank handoff
 *     (Engine never mmaps /dev/shm; zero SIGBUS risk, zero TSan data races).
 *   - Reuses EngineX's own sc_pfx_instance (pioneer_fx.h) for the 7 Pioneer Scene FX
 *     modes, prepared off-RT by rmx_reader.h, plus a lazy dedicated BPM-synced Stereo Echo.
 *   - Zero-libm 3-band bilinear EQ isolator (300 Hz / 3 kHz) with click-free gain glide.
 *   - Fail-closed smooth ramp to bit-exact bypass when disabled, idle, or producer dies.
 */
#ifndef SC_RMX_DSP_H
#define SC_RMX_DSP_H

#include <stdint.h>
#include <stddef.h>
#include <string.h>

#include "rmx_shm.h"
#include "pioneer_fx.h"

#define SC_RMX_ECHO_RING 65536u /* power-of-two (~1.36 s @ 48 kHz, ~0.68 s @ 96 kHz) */
#define SC_RMX_ECHO_MASK (SC_RMX_ECHO_RING - 1u)
#define SC_RMX_ECHO_CLEAR_BUDGET 2048u /* <= 8 KB per audio block on rate change */
#define SC_RMX_VOICES 8u
#define SC_RMX_OVERDUB_STEPS 16u
#define SC_RMX_CHUNK 64u

#define SC_RMX_ISO_LOW_HZ 300.0f
#define SC_RMX_ISO_HIGH_HZ 3000.0f
#define SC_RMX_ISO_GLIDE_HZ 10.0f

/* Control snapshot copied by worker into triple-buffer slot; owned exclusively by
 * whichever thread holds the index via __atomic_exchange_n on snap_shared. */
struct sc_rmx_ctrl_snap {
    uint32_t active; /* 1 = enabled & producer alive; 0 = fail-closed bypass */
    float bpm;
    float beat_phase;
    uint32_t beat_seq;
    uint32_t quantize;
    uint32_t scene_type;
    float scene_knob;
    float subparam_time;
    float subparam_res;
    uint32_t source_input;
    uint32_t source_xpad;
    float band_knob[3];
    uint32_t xpad_instrument;
    uint32_t xpad_roll_div;
    uint32_t overdub_on;
    uint32_t overdub_clear_seq;
    float sampler_pitch;
    float sampler_level;
    uint32_t trig_seq[SC_RMX_SAMPLE_SLOTS];
    float trig_vel[SC_RMX_SAMPLE_SLOTS];
};

/* Private Engine-owned immutable sample bank copy (allocated lazily off-RT). */
struct sc_rmx_rt_bank {
    uint32_t generation;
    uint32_t sample_rate;
    uint32_t frames;
    int16_t pcm[SC_RMX_SAMPLE_MAX_FRAMES * 2u];
};

struct sc_rmx_rt_slot {
    uint32_t desired_bank; /* written by worker (RELEASE), read by audio (ACQUIRE) */
    uint32_t audio_bank;   /* written by audio (RELEASE), read by worker (ACQUIRE) */
    uint32_t worker_gen;   /* last generation committed by worker (worker-only) */
    struct sc_rmx_rt_bank bank[2];
};

/* Lazy dedicated stereo echo ring (512 KB, allocated off-RT only when Echo is used). */
struct sc_rmx_echo_buf {
    float l[SC_RMX_ECHO_RING];
    float r[SC_RMX_ECHO_RING];
};

struct sc_rmx_voice {
    uint8_t active;
    uint8_t slot;
    uint8_t bank;
    uint8_t fading;
    float pos;
    float vel;
    float env;
    float last_l;
    float last_r;
};

struct sc_rmx_rt {
    /* Lock-free triple-buffered control snapshot:
     * snap_shared holds (idx & 3u) | (new_flag ? 4u : 0u).
     * Initial state: snap_shared = 0, snap_write_idx = 1, snap_read_idx = 2. */
    struct sc_rmx_ctrl_snap snap[3];
    uint32_t snap_shared;
    uint32_t snap_write_idx; /* worker-only */
    uint32_t snap_read_idx;  /* audio-only */

    /* Audio-thread telemetry published atomically to worker */
    uint32_t tel_peak_in_bits;
    uint32_t tel_peak_out_bits;
    uint32_t tel_active_scene;
    uint32_t tel_overdub_step;
    uint32_t tel_overdub_count;
    uint32_t tel_dsp_rate;

    /* Audio-thread master fail-closed envelope & rate tracking */
    unsigned rate;
    float master_mix;      /* 0.0 (bypass) .. 1.0 (engaged), ~5 ms fail-closed ramp */
    float master_mix_step;
    int failing_closed;

    /* 3-Band EQ Isolator (zero-libm bilinear crossover, 300 Hz / 3 kHz) */
    float iso_gain[3];
    float iso_low[2], iso_high[2];
    float iso_a_low, iso_a_high, iso_a_gain;
    int iso_running;

    /* Sampler + Beat Roll + 16-step Overdub */
    struct sc_rmx_voice voices[SC_RMX_VOICES];
    uint32_t last_trig_seq[SC_RMX_SAMPLE_SLOTS];
    uint32_t last_beat_seq;
    uint32_t last_overdub_clear_seq;
    uint32_t last_roll_div;
    int trig_primed;
    float level_cur;
    float level_a;
    float beat_phase;      /* continuous 0..4 beat bar phase */
    float roll_accum;      /* beats since last roll hit */
    int last_step;
    float overdub_grid[SC_RMX_OVERDUB_STEPS][SC_RMX_SAMPLE_SLOTS];
    uint32_t overdub_count;

    /* Dedicated RMX BPM-Synced Stereo Echo (pointer published RELEASE by worker) */
    struct sc_rmx_echo_buf *echo_buf;
    uint32_t echo_wpos;
    unsigned echo_rate;
    uint32_t echo_clr_off;
    int echo_clearing;
    float echo_delay_cur;
    float echo_wet_cur;
    float echo_hp_l, echo_hp_r;
    float echo_lp_l, echo_lp_r;
    float echo_a_hp, echo_a_lp, echo_a_wet, echo_a_del;
    float echo_energy;

    /* Reused EngineX Pioneer FX instance (banks prepared off-RT by worker) */
    struct sc_pfx_instance pfx;

    /* Private double-buffered sample slots */
    struct sc_rmx_rt_slot slots[SC_RMX_SAMPLE_SLOTS];
};

static inline float sc_rmx_absf(float x) { return x < 0.0f ? -x : x; }

static inline float sc_rmx_finite(float x, float fallback) {
    return (x <= 3.0e38f && x >= -3.0e38f) ? x : fallback;
}

static inline float sc_rmx_clampf(float x, float lo, float hi) {
    if (!(x <= 3.0e38f && x >= -3.0e38f)) return lo;
    return x < lo ? lo : (x > hi ? hi : x);
}

static inline float sc_rmx_bound(float x) {
    if (!(x <= 3.0e38f && x >= -3.0e38f)) return 0.0f;
    return x > 64.0f ? 64.0f : (x < -64.0f ? -64.0f : x);
}

static inline float sc_rmx_flush(float x) {
    return (x > -1.0e-18f && x < 1.0e-18f) ? 0.0f : sc_rmx_bound(x);
}

/* Bilinear pole g / (1 + g) with g = tan(pi * hz / rate) via Pade approximant (zero libm). */
static inline float sc_rmx_pole(float hz, unsigned rate) {
    float x = 3.14159265f * hz / (float)rate;
    if (x > 1.0f) x = 1.0f;
    if (x < 0.0f) x = 0.0f;
    float g = x * (15.0f - x * x) / (15.0f - 6.0f * x * x);
    return g / (1.0f + g);
}

/* Initialize a freshly zeroed sc_rmx_rt before publishing it to the audio thread. */
static inline void sc_rmx_rt_init(struct sc_rmx_rt *rt) {
    if (!rt) return;
    rt->snap_shared = 0u;
    rt->snap_write_idx = 1u;
    rt->snap_read_idx = 2u;
    rt->iso_gain[0] = rt->iso_gain[1] = rt->iso_gain[2] = 1.0f;
    rt->level_cur = 0.8f;
    rt->last_step = -1;
    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        rt->slots[s].desired_bank = 0u;
        rt->slots[s].audio_bank = 0u;
        rt->slots[s].worker_gen = 0u;
    }
    for (unsigned i = 0; i < 3u; i++) {
        rt->snap[i].bpm = 128.0f;
        rt->snap[i].band_knob[0] = 0.5f;
        rt->snap[i].band_knob[1] = 0.5f;
        rt->snap[i].band_knob[2] = 0.5f;
        rt->snap[i].source_input = 1u;
        rt->snap[i].sampler_pitch = 1.0f;
        rt->snap[i].sampler_level = 0.8f;
        rt->snap[i].quantize = 1u;
    }
}

/* Worker-thread only: publish a new control snapshot without locks. */
static inline void sc_rmx_rt_publish_ctrl(struct sc_rmx_rt *rt, const struct sc_rmx_ctrl_snap *in) {
    if (!rt || !in) return;
    uint32_t w = rt->snap_write_idx & 3u;
    if (w > 2u) w = 1u;
    rt->snap[w] = *in;
    uint32_t prev = __atomic_exchange_n(&rt->snap_shared, w | 4u, __ATOMIC_ACQ_REL);
    rt->snap_write_idx = prev & 3u;
}

/* Audio-thread only: wait-free acquire of the latest control snapshot. */
static inline const struct sc_rmx_ctrl_snap *sc_rmx_rt_read_ctrl(struct sc_rmx_rt *rt) {
    uint32_t s = __atomic_load_n(&rt->snap_shared, __ATOMIC_RELAXED);
    if (s & 4u) {
        uint32_t prev = __atomic_exchange_n(&rt->snap_shared, rt->snap_read_idx & 3u, __ATOMIC_ACQ_REL);
        rt->snap_read_idx = prev & 3u;
    }
    return &rt->snap[rt->snap_read_idx & 3u];
}

static inline int sc_rmx_scene_to_pfx_mode(uint32_t scene_type) {
    switch (scene_type) {
    case SC_RMX_SCENE_FILTER:     return SC_PFX_FILTER;
    case SC_RMX_SCENE_DUB_ECHO:   return SC_PFX_DUB_ECHO;
    case SC_RMX_SCENE_SPIRAL:     return SC_PFX_SPIRAL;
    case SC_RMX_SCENE_PITCH_ECHO: return SC_PFX_PITCH_ECHO;
    case SC_RMX_SCENE_SPACE:      return SC_PFX_SPACE;
    case SC_RMX_SCENE_SLIP_ROLL:  return SC_PFX_SLIP_ROLL;
    case SC_RMX_SCENE_FLANGER:    return SC_PFX_FLANGER;
    default:                      return SC_PFX_OFF;
    }
}

/* Map K5/K6/K7 (0..1) -> linear gain (0.0 kill, 1.0 flat with +-0.005 deadband, 2.0 +6dB boost). */
static inline float sc_rmx_iso_target(float knob) {
    knob = sc_rmx_clampf(knob, 0.0f, 1.0f);
    if (knob >= 0.495f && knob <= 0.505f) return 1.0f;
    if (knob < 0.5f) {
        float t = knob * 2.0f; /* 0..1 */
        return t * t;          /* smooth musical kill curve down to exact 0.0 */
    }
    return 1.0f + (knob - 0.5f) * 2.0f; /* 1.0 .. 2.0 (+6 dB) */
}

static inline void sc_rmx_voice_trigger(struct sc_rmx_rt *rt, unsigned slot, unsigned bank, float vel) {
    if (slot >= SC_RMX_SAMPLE_SLOTS) return;
    const struct sc_rmx_rt_bank *b = &rt->slots[slot].bank[bank & 1u];
    if (!b->generation || !b->frames || b->frames > SC_RMX_SAMPLE_MAX_FRAMES) return;

    /* Prefer an inactive voice; otherwise steal the oldest voice on the same slot or lowest-env voice. */
    int pick = -1;
    float best_score = 1e9f;
    for (unsigned v = 0; v < SC_RMX_VOICES; v++) {
        if (!rt->voices[v].active) { pick = (int)v; break; }
        float score = rt->voices[v].fading ? (rt->voices[v].env * 0.25f) : (1.0f + rt->voices[v].env);
        if (rt->voices[v].slot == slot) score -= 0.5f;
        if (score < best_score) { best_score = score; pick = (int)v; }
    }
    if (pick < 0) pick = 0;

    /* If we are re-triggering the same slot while another voice on this slot is active, gently fade it out
     * instead of hard-chopping so fast 1/16 rolls stay crisp without DC pops. */
    for (unsigned v = 0; v < SC_RMX_VOICES; v++) {
        if ((int)v != pick && rt->voices[v].active && rt->voices[v].slot == slot) {
            rt->voices[v].fading = 1;
        }
    }

    struct sc_rmx_voice *vc = &rt->voices[pick];
    vc->active = 1;
    vc->slot = (uint8_t)slot;
    vc->bank = (uint8_t)(bank & 1u);
    vc->fading = 0;
    vc->pos = 0.0f;
    vc->vel = sc_rmx_clampf(vel, 0.05f, 1.0f);
    vc->env = 0.0f; /* 1 ms de-click attack */
    vc->last_l = 0.0f;
    vc->last_r = 0.0f;
}

static inline void sc_rmx_rate_cfg(struct sc_rmx_rt *rt, unsigned rate) {
    if (rate < 8000u) rate = 48000u;
    if (rate > 192000u) rate = 192000u;
    if (rt->rate == rate) return;
    rt->rate = rate;
    rt->master_mix_step = 1.0f / (0.005f * (float)rate); /* ~5 ms click-free fail-closed ramp */
    rt->iso_a_low = sc_rmx_pole(SC_RMX_ISO_LOW_HZ, rate);
    rt->iso_a_high = sc_rmx_pole(SC_RMX_ISO_HIGH_HZ, rate);
    rt->iso_a_gain = sc_rmx_clampf(6.2831853f * SC_RMX_ISO_GLIDE_HZ / (float)rate, 1e-4f, 0.5f);
    rt->level_a = sc_rmx_clampf(6.2831853f * 14.0f / (float)rate, 1e-4f, 0.5f);
    rt->echo_a_hp = sc_rmx_pole(180.0f, rate);
    rt->echo_a_lp = sc_rmx_pole(6500.0f, rate);
    rt->echo_a_wet = sc_rmx_clampf(6.2831853f * 16.0f / (float)rate, 1e-4f, 0.5f);
    rt->echo_a_del = sc_rmx_clampf(6.2831853f * 4.0f / (float)rate, 1e-5f, 0.1f);
}

static inline void sc_rmx_iso_process(struct sc_rmx_rt *rt, float *l, float *r, unsigned n,
                                      const float target[3]) {
    int flat = (target[0] == 1.0f && target[1] == 1.0f && target[2] == 1.0f);
    if (!rt->iso_running) {
        if (flat) return;
        rt->iso_gain[0] = rt->iso_gain[1] = rt->iso_gain[2] = 1.0f;
        rt->iso_low[0] = rt->iso_low[1] = 0.0f;
        rt->iso_high[0] = rt->iso_high[1] = 0.0f;
        rt->iso_running = 1;
    }
    float g0 = rt->iso_gain[0], g1 = rt->iso_gain[1], g2 = rt->iso_gain[2];
    const float al = rt->iso_a_low, ah = rt->iso_a_high, ag = rt->iso_a_gain;
    float ll = rt->iso_low[0], lh = rt->iso_high[0];
    float rl = rt->iso_low[1], rh = rt->iso_high[1];
    for (unsigned i = 0; i < n; i++) {
        g0 += ag * (target[0] - g0);
        g1 += ag * (target[1] - g1);
        g2 += ag * (target[2] - g2);
        float x = sc_rmx_bound(l[i]);
        float v = al * (x - ll), w = ah * (x - lh);
        float lo = v + ll, hi = w + lh;
        ll = lo + v;
        lh = hi + w;
        l[i] = g0 * lo + g1 * (hi - lo) + g2 * (x - hi);
        if (r) {
            x = sc_rmx_bound(r[i]);
            v = al * (x - rl);
            w = ah * (x - rh);
            lo = v + rl;
            hi = w + rh;
            rl = lo + v;
            rh = hi + w;
            r[i] = g0 * lo + g1 * (hi - lo) + g2 * (x - hi);
        }
    }
    rt->iso_low[0] = sc_rmx_flush(ll);
    rt->iso_high[0] = sc_rmx_flush(lh);
    rt->iso_low[1] = sc_rmx_flush(rl);
    rt->iso_high[1] = sc_rmx_flush(rh);
    rt->iso_gain[0] = g0;
    rt->iso_gain[1] = g1;
    rt->iso_gain[2] = g2;
    if (flat) {
        const float e = 5e-4f;
        if (g0 > 1.0f - e && g0 < 1.0f + e &&
            g1 > 1.0f - e && g1 < 1.0f + e &&
            g2 > 1.0f - e && g2 < 1.0f + e) {
            rt->iso_running = 0;
        }
    }
}

/* Dedicated RT-safe BPM-synced stereo echo (lazy buffer, incremental rate clear, zero libm). */
static inline void sc_rmx_echo_process(struct sc_rmx_rt *rt, float *l, float *r, unsigned n,
                                       float wet_target, float bpm, float time_k, float res_k,
                                       uint32_t quantize, unsigned rate) {
    struct sc_rmx_echo_buf *eb = __atomic_load_n(&rt->echo_buf, __ATOMIC_ACQUIRE);
    if (!eb) {
        rt->echo_wet_cur = 0.0f;
        rt->echo_energy = 0.0f;
        return;
    }

    if (rt->echo_rate != rate) {
        if (!rt->echo_rate) {
            rt->echo_rate = rate;
            rt->echo_wpos = 0u;
            rt->echo_delay_cur = (float)rate * 0.25f;
        } else {
            rt->echo_clearing = 1;
            rt->echo_clr_off = 0u;
            rt->echo_rate = rate;
            rt->echo_hp_l = rt->echo_hp_r = rt->echo_lp_l = rt->echo_lp_r = 0.0f;
        }
    }

    if (rt->echo_clearing) {
        /* Incremental clear capped at SC_RMX_ECHO_CLEAR_BUDGET floats/channel (<= 16 KB total). */
        uint32_t todo = SC_RMX_ECHO_RING - rt->echo_clr_off;
        if (todo > SC_RMX_ECHO_CLEAR_BUDGET) todo = SC_RMX_ECHO_CLEAR_BUDGET;
        for (uint32_t k = 0; k < todo; k++) {
            eb->l[rt->echo_clr_off + k] = 0.0f;
            eb->r[rt->echo_clr_off + k] = 0.0f;
        }
        rt->echo_clr_off += todo;
        if (rt->echo_clr_off >= SC_RMX_ECHO_RING) {
            rt->echo_clearing = 0;
            rt->echo_wpos = 0u;
            rt->echo_energy = 0.0f;
        }
        rt->echo_wet_cur = 0.0f;
        return;
    }

    if (wet_target < 1e-4f && rt->echo_wet_cur < 1e-5f && rt->echo_energy < 1e-6f) {
        rt->echo_wet_cur = 0.0f;
        rt->echo_energy = 0.0f;
        return;
    }

    const float max_delay = (float)(SC_RMX_ECHO_RING - 16u);
    float delay_tgt;
    if (quantize) {
        static const float divs[7] = {0.125f, 0.25f, 0.5f, 0.75f, 1.0f, 1.5f, 2.0f};
        int idx = (int)(sc_rmx_clampf(time_k, 0.0f, 0.9999f) * 7.0f);
        if (idx < 0) idx = 0;
        if (idx > 6) idx = 6;
        float sec = divs[idx] * (60.0f / sc_rmx_clampf(bpm, 40.0f, 240.0f));
        delay_tgt = sec * (float)rate;
    } else {
        float sec = 0.015f + sc_rmx_clampf(time_k, 0.0f, 1.0f) * 0.985f;
        delay_tgt = sec * (float)rate;
    }
    if (delay_tgt < 64.0f) delay_tgt = 64.0f;
    if (delay_tgt > max_delay) delay_tgt = max_delay;
    if (rt->echo_delay_cur < 64.0f || rt->echo_delay_cur > max_delay) rt->echo_delay_cur = delay_tgt;

    const float fb = 0.15f + 0.72f * sc_rmx_clampf(res_k, 0.0f, 1.0f);
    const float ahp = rt->echo_a_hp, alp = rt->echo_a_lp;
    const float awet = rt->echo_a_wet, adel = rt->echo_a_del;
    uint32_t wp = rt->echo_wpos & SC_RMX_ECHO_MASK;
    float dcur = rt->echo_delay_cur;
    float wcur = rt->echo_wet_cur;
    float hpl = rt->echo_hp_l, hpr = rt->echo_hp_r;
    float lpl = rt->echo_lp_l, lpr = rt->echo_lp_r;
    float energy = 0.0f;

    for (unsigned i = 0; i < n; i++) {
        wcur += awet * (wet_target - wcur);
        dcur += adel * (delay_tgt - dcur);

        float rpos = (float)wp - dcur;
        if (rpos < 0.0f) rpos += (float)SC_RMX_ECHO_RING;
        uint32_t i0 = (uint32_t)rpos & SC_RMX_ECHO_MASK;
        uint32_t i1 = (i0 + 1u) & SC_RMX_ECHO_MASK;
        float frac = rpos - (float)(uint32_t)rpos;

        float dl = eb->l[i0] + frac * (eb->l[i1] - eb->l[i0]);
        float dr = eb->r[i0] + frac * (eb->r[i1] - eb->r[i0]);

        float in_l = sc_rmx_bound(l[i]);
        float in_r = r ? sc_rmx_bound(r[i]) : in_l;

        /* Feed send gated by wet so turning K1 to 0 lets existing echoes tail out cleanly. */
        float send = wcur > 0.01f ? 1.0f : (wcur * 100.0f);
        float fl = in_l * send + dl * fb;
        float fr = in_r * send + dr * fb;

        /* 1-pole HPF (remove mud) + LPF (analog warmth) + gentle soft clip in feedback loop */
        hpl += ahp * (fl - hpl);
        fl -= hpl;
        lpl += alp * (fl - lpl);
        fl = lpl / (1.0f + 0.25f * sc_rmx_absf(lpl));

        hpr += ahp * (fr - hpr);
        fr -= hpr;
        lpr += alp * (fr - lpr);
        fr = lpr / (1.0f + 0.25f * sc_rmx_absf(lpr));

        eb->l[wp] = sc_rmx_flush(fl);
        eb->r[wp] = sc_rmx_flush(fr);
        wp = (wp + 1u) & SC_RMX_ECHO_MASK;

        float a = sc_rmx_absf(dl) + sc_rmx_absf(dr);
        if (a > energy) energy = a;

        /* Dry stays intact up to 50%, then gently ducks toward 70% while wet rises to 100% */
        float dry_g = 1.0f - 0.3f * wcur;
        l[i] = sc_rmx_bound(in_l * dry_g + dl * wcur);
        if (r) r[i] = sc_rmx_bound(in_r * dry_g + dr * wcur);
    }

    rt->echo_wpos = wp;
    rt->echo_delay_cur = dcur;
    rt->echo_wet_cur = wcur < 1e-6f && wet_target == 0.0f ? 0.0f : wcur;
    rt->echo_hp_l = sc_rmx_flush(hpl);
    rt->echo_hp_r = sc_rmx_flush(hpr);
    rt->echo_lp_l = sc_rmx_flush(lpl);
    rt->echo_lp_r = sc_rmx_flush(lpr);
    rt->echo_energy = energy > rt->echo_energy * 0.9f ? energy : rt->echo_energy * 0.9f;
}

/* Render one stereo block in place (Main pair).
 * Returns 1 when RMX modified the buffer (caller should run master limiter);
 * returns 0 on bit-exact bypass (l/r untouched). */
static inline int sc_rmx_dsp_planar(struct sc_rmx_rt *rt, float *l, float *r,
                                    unsigned frames, unsigned rate) {
    if (!rt || !l || !frames) return 0;
    if (rate < 8000u || rate > 192000u) rate = 48000u;
    sc_rmx_rate_cfg(rt, rate);
    __atomic_store_n(&rt->tel_dsp_rate, rate, __ATOMIC_RELAXED);

    /* Acquire latest lock-free snapshot & publish our active sample banks to worker. */
    const struct sc_rmx_ctrl_snap *snap = sc_rmx_rt_read_ctrl(rt);
    unsigned cur_bank[SC_RMX_SAMPLE_SLOTS];
    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        unsigned b = __atomic_load_n(&rt->slots[s].desired_bank, __ATOMIC_ACQUIRE) & 1u;
        cur_bank[s] = b;
        /* Any playing voice still referencing the old bank fades out from its cached sample
         * without ever touching the released bank memory again (strict TSan happens-before). */
        for (unsigned v = 0; v < SC_RMX_VOICES; v++) {
            if (rt->voices[v].active && rt->voices[v].slot == s && rt->voices[v].bank != b) {
                rt->voices[v].fading = 1;
                rt->voices[v].bank = (uint8_t)b;
                rt->voices[v].pos = (float)SC_RMX_SAMPLE_MAX_FRAMES; /* force cached tail fade only */
            }
        }
        __atomic_store_n(&rt->slots[s].audio_bank, b, __ATOMIC_RELEASE);
    }

    /* Prime trigger counters on first callback so pre-existing triggers never burst on attach. */
    if (!rt->trig_primed) {
        for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) rt->last_trig_seq[s] = snap->trig_seq[s];
        rt->last_beat_seq = snap->beat_seq;
        rt->last_overdub_clear_seq = snap->overdub_clear_seq;
        rt->last_roll_div = snap->xpad_roll_div;
        rt->trig_primed = 1;
    }

    const int active = (snap->active != 0u);
    const float bpm = sc_rmx_clampf(snap->bpm, 40.0f, 240.0f);
    const float scene_knob = active ? sc_rmx_clampf(snap->scene_knob, 0.0f, 1.0f) : 0.0f;
    const float sub_time = sc_rmx_clampf(snap->subparam_time, 0.0f, 1.0f);
    const float sub_res = sc_rmx_clampf(snap->subparam_res, 0.0f, 1.0f);
    const float pitch = sc_rmx_clampf(snap->sampler_pitch, 0.5f, 2.0f);
    const float level_tgt = active ? sc_rmx_clampf(snap->sampler_level, 0.0f, 1.5f) : 0.0f;
    const uint32_t scene_type = snap->scene_type < SC_RMX_SCENE_COUNT ? snap->scene_type : SC_RMX_SCENE_FILTER;
    const uint32_t roll_div = active && snap->xpad_roll_div < SC_RMX_ROLL_DIV_COUNT ? snap->xpad_roll_div : SC_RMX_ROLL_OFF;
    const uint32_t xpad_inst = snap->xpad_instrument < SC_RMX_SAMPLE_SLOTS ? snap->xpad_instrument : 0u;
    const uint32_t src_in = snap->source_input ? 1u : 0u;
    const uint32_t src_xpad = snap->source_xpad ? 1u : 0u;

    float iso_tgt[3];
    for (unsigned b = 0; b < 3u; b++) {
        iso_tgt[b] = active ? sc_rmx_iso_target(snap->band_knob[b]) : 1.0f;
    }

    /* Handle overdub clear */
    if (snap->overdub_clear_seq != rt->last_overdub_clear_seq) {
        rt->last_overdub_clear_seq = snap->overdub_clear_seq;
        for (unsigned st = 0; st < SC_RMX_OVERDUB_STEPS; st++)
            for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++)
                rt->overdub_grid[st][s] = 0.0f;
        rt->overdub_count = 0u;
    }

    /* Sync beat phase gently when Engine clock ticks */
    if (snap->beat_seq != rt->last_beat_seq) {
        rt->last_beat_seq = snap->beat_seq;
        float ph = sc_rmx_clampf(snap->beat_phase, 0.0f, 0.9999f);
        float bar_floor = (float)(int)rt->beat_phase;
        if (bar_floor < 0.0f || bar_floor >= 4.0f) bar_floor = 0.0f;
        rt->beat_phase = bar_floor + ph;
    }

    /* Manual pad triggers (and record into active overdub step if overdub_on) */
    int any_new_trig = 0;
    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        if (snap->trig_seq[s] != rt->last_trig_seq[s]) {
            rt->last_trig_seq[s] = snap->trig_seq[s];
            if (active) {
                float vel = sc_rmx_clampf(snap->trig_vel[s], 0.1f, 1.0f);
                sc_rmx_voice_trigger(rt, s, cur_bank[s], vel);
                any_new_trig = 1;
                if (snap->overdub_on) {
                    int step = (int)(rt->beat_phase * 4.0f) & 15;
                    if (rt->overdub_grid[step][s] <= 0.0f) rt->overdub_count++;
                    rt->overdub_grid[step][s] = vel;
                }
            }
        }
    }

    /* Roll edge trigger: hit immediately when latching a new roll speed */
    if (roll_div != rt->last_roll_div) {
        rt->last_roll_div = roll_div;
        if (roll_div != SC_RMX_ROLL_OFF && active) {
            rt->roll_accum = 0.0f;
            sc_rmx_voice_trigger(rt, xpad_inst, cur_bank[xpad_inst], 0.95f);
            any_new_trig = 1;
        }
    }

    /* Check if any sampler voice is currently playing */
    int voices_active = any_new_trig;
    for (unsigned v = 0; v < SC_RMX_VOICES && !voices_active; v++) {
        if (rt->voices[v].active) voices_active = 1;
    }

    /* Determine whether RMX is completely idle -> bit-exact bypass (zero bytes written to l/r). */
    const int iso_flat = (iso_tgt[0] == 1.0f && iso_tgt[1] == 1.0f && iso_tgt[2] == 1.0f);
    const int iso_needed = !iso_flat || rt->iso_running;
    const int echo_needed = (scene_type == SC_RMX_SCENE_ECHO && scene_knob >= 0.003f) ||
                            rt->echo_wet_cur > 1e-5f || rt->echo_energy > 1e-6f || rt->echo_clearing;
    const int pfx_mode = (scene_type != SC_RMX_SCENE_ECHO && scene_knob >= 0.003f)
                             ? sc_rmx_scene_to_pfx_mode(scene_type)
                             : SC_PFX_OFF;
    const int pfx_needed = (pfx_mode != SC_PFX_OFF) || (rt->pfx.current && rt->pfx.wet > 1e-5f);
    const int sampler_needed = voices_active || roll_div != SC_RMX_ROLL_OFF ||
                               (active && snap->overdub_on && rt->overdub_count > 0u);
    const int anything_active = iso_needed || echo_needed || pfx_needed || sampler_needed;

    if (!active && rt->master_mix <= 0.0f) {
        /* Fail-closed idle: reset voice/effect tails and return bit-exact bypass. */
        rt->failing_closed = 0;
        rt->iso_running = 0;
        rt->echo_wet_cur = 0.0f;
        rt->echo_energy = 0.0f;
        if (rt->pfx.current) sc_pfx_instance_reset(&rt->pfx);
        for (unsigned v = 0; v < SC_RMX_VOICES; v++) rt->voices[v].active = 0;
        __atomic_store_n(&rt->tel_active_scene, 0u, __ATOMIC_RELAXED);
        return 0;
    }
    if (active && !anything_active && !rt->failing_closed) {
        /* Active with neutral knobs and no playing voices/tails: bit-exact bypass. */
        rt->master_mix = 0.0f;
        __atomic_store_n(&rt->tel_active_scene, 0u, __ATOMIC_RELAXED);
        return 0;
    }
    if (!active) {
        rt->failing_closed = 1;
    } else if (!rt->failing_closed && rt->master_mix <= 0.0f) {
        /* Waking cleanly from idle: each sub-engine has its own click-free attack/glide,
         * so engage master_mix at unity to preserve full percussive pad transient punch. */
        rt->master_mix = 1.0f;
    }

    /* Update continuous bar clock & telemetry */
    const float beats_per_sample = bpm / (60.0f * (float)rate);
    const float roll_interval = (roll_div >= SC_RMX_ROLL_1_1 && roll_div <= SC_RMX_ROLL_1_16)
                                    ? (1.0f / (float)(1u << (roll_div - 1u)))
                                    : 0.0f;

    float peak_in = 0.0f, peak_out = 0.0f;
    const float atk_step = 1.0f / (0.001f * (float)rate); /* 1 ms de-click attack */
    const float rel_step = 1.0f / (0.002f * (float)rate); /* 2 ms de-click release */

    /* Configure Pioneer FX instance timing before chunk loop (zero allocation). */
    rt->pfx.rate = rate;
    rt->pfx.unit_rate = (float)rate;
    rt->pfx.beat_fx = 0;
    if (snap->quantize && pfx_mode != SC_PFX_FILTER && pfx_mode != SC_PFX_SPACE) {
        static const float pfx_divs[6] = {0.125f, 0.25f, 0.5f, 0.75f, 1.0f, 2.0f};
        int idx = (int)(sc_rmx_clampf(sub_time, 0.0f, 0.9999f) * 6.0f);
        if (idx < 0) idx = 0;
        if (idx > 5) idx = 5;
        rt->pfx.beat_ms = pfx_divs[idx] * (60000.0f / bpm);
    } else {
        rt->pfx.beat_ms = 0.0f;
    }

    unsigned offset = 0u;
    while (offset < frames) {
        unsigned n = frames - offset;
        if (n > SC_RMX_CHUNK) n = SC_RMX_CHUNK;

        float dry_l[SC_RMX_CHUNK], dry_r[SC_RMX_CHUNK];
        float wet_l[SC_RMX_CHUNK], wet_r[SC_RMX_CHUNK];
        float smp_l[SC_RMX_CHUNK], smp_r[SC_RMX_CHUNK];

        for (unsigned i = 0; i < n; i++) {
            float il = sc_rmx_bound(l[offset + i]);
            float ir = r ? sc_rmx_bound(r[offset + i]) : il;
            dry_l[i] = il;
            dry_r[i] = ir;
            float ai = sc_rmx_absf(il);
            float bi = sc_rmx_absf(ir);
            if (ai > peak_in) peak_in = ai;
            if (bi > peak_in) peak_in = bi;

            /* Advance beat clock + Beat Roll + Overdub 16th-note sequencer */
            rt->beat_phase += beats_per_sample;
            if (rt->beat_phase >= 4.0f) rt->beat_phase -= 4.0f;
            int step = (int)(rt->beat_phase * 4.0f) & 15;
            if (step != rt->last_step) {
                rt->last_step = step;
                if (active && snap->overdub_on && rt->overdub_count > 0u) {
                    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
                        float ov = rt->overdub_grid[step][s];
                        if (ov > 0.0f) sc_rmx_voice_trigger(rt, s, cur_bank[s], ov);
                    }
                }
            }
            if (roll_interval > 0.0f) {
                rt->roll_accum += beats_per_sample;
                if (rt->roll_accum >= roll_interval) {
                    rt->roll_accum -= roll_interval;
                    if (rt->roll_accum >= roll_interval) rt->roll_accum = 0.0f;
                    sc_rmx_voice_trigger(rt, xpad_inst, cur_bank[xpad_inst], 0.95f);
                }
            }

            /* Render polyphonic X-Pad sampler with linear interpolation & smooth K8 volume */
            rt->level_cur += rt->level_a * (level_tgt - rt->level_cur);
            float sl = 0.0f, sr = 0.0f;
            for (unsigned v = 0; v < SC_RMX_VOICES; v++) {
                struct sc_rmx_voice *vc = &rt->voices[v];
                if (!vc->active) continue;
                const struct sc_rmx_rt_bank *bk = &rt->slots[vc->slot].bank[vc->bank & 1u];
                float vl = vc->last_l, vr = vc->last_r;
                if (!vc->fading && bk->generation && bk->frames > 1u &&
                    bk->frames <= SC_RMX_SAMPLE_MAX_FRAMES && vc->pos < (float)(bk->frames - 1u)) {
                    uint32_t i0 = (uint32_t)vc->pos;
                    float frac = vc->pos - (float)i0;
                    const int16_t *p0 = &bk->pcm[i0 * 2u];
                    const int16_t *p1 = &bk->pcm[(i0 + 1u) * 2u];
                    vl = ((float)p0[0] + frac * (float)(p1[0] - p0[0])) * (1.0f / 32768.0f);
                    vr = ((float)p0[1] + frac * (float)(p1[1] - p0[1])) * (1.0f / 32768.0f);
                    vc->last_l = vl;
                    vc->last_r = vr;
                    float srate = (bk->sample_rate >= 8000u && bk->sample_rate <= 192000u)
                                      ? (float)bk->sample_rate
                                      : 48000.0f;
                    vc->pos += (srate / (float)rate) * pitch;
                    if (vc->env < 1.0f) {
                        vc->env += atk_step;
                        if (vc->env > 1.0f) vc->env = 1.0f;
                    }
                    if (vc->pos >= (float)(bk->frames - 1u)) vc->fading = 1;
                } else {
                    vc->fading = 1;
                    vc->env -= rel_step;
                    if (vc->env <= 0.0f) {
                        vc->env = 0.0f;
                        vc->active = 0;
                        continue;
                    }
                }
                float g = vc->vel * vc->env;
                sl += vl * g;
                sr += vr * g;
            }
            smp_l[i] = sc_rmx_bound(sl * rt->level_cur);
            smp_r[i] = sc_rmx_bound(sr * rt->level_cur);
        }

        /* Route Main + X-Pad through Isolator + Scene FX according to source_input / source_xpad */
        if (src_in) {
            for (unsigned i = 0; i < n; i++) {
                wet_l[i] = dry_l[i] + (src_xpad ? smp_l[i] : 0.0f);
                wet_r[i] = dry_r[i] + (src_xpad ? smp_r[i] : 0.0f);
            }
            if (iso_needed) sc_rmx_iso_process(rt, wet_l, wet_r, n, iso_tgt);
            if (echo_needed) {
                float ewet = (scene_type == SC_RMX_SCENE_ECHO) ? scene_knob : 0.0f;
                sc_rmx_echo_process(rt, wet_l, wet_r, n, ewet, bpm, sub_time, sub_res, snap->quantize, rate);
            }
            if (pfx_needed) {
                float pwet = (pfx_mode != SC_PFX_OFF) ? scene_knob : 0.0f;
                sc_pfx_process(&rt->pfx, wet_l, wet_r, n, pfx_mode, sub_time, sub_res, pwet);
            }
            if (!src_xpad) {
                for (unsigned i = 0; i < n; i++) {
                    wet_l[i] += smp_l[i];
                    wet_r[i] += smp_r[i];
                }
            }
        } else if (src_xpad) {
            for (unsigned i = 0; i < n; i++) {
                wet_l[i] = smp_l[i];
                wet_r[i] = smp_r[i];
            }
            if (iso_needed) sc_rmx_iso_process(rt, wet_l, wet_r, n, iso_tgt);
            if (echo_needed) {
                float ewet = (scene_type == SC_RMX_SCENE_ECHO) ? scene_knob : 0.0f;
                sc_rmx_echo_process(rt, wet_l, wet_r, n, ewet, bpm, sub_time, sub_res, snap->quantize, rate);
            }
            if (pfx_needed) {
                float pwet = (pfx_mode != SC_PFX_OFF) ? scene_knob : 0.0f;
                sc_pfx_process(&rt->pfx, wet_l, wet_r, n, pfx_mode, sub_time, sub_res, pwet);
            }
            for (unsigned i = 0; i < n; i++) {
                wet_l[i] += dry_l[i];
                wet_r[i] += dry_r[i];
            }
        } else {
            for (unsigned i = 0; i < n; i++) {
                wet_l[i] = dry_l[i] + smp_l[i];
                wet_r[i] = dry_r[i] + smp_r[i];
            }
        }

        /* Apply master fail-closed mix envelope so enabling/disabling or daemon death never clicks. */
        const float mix_tgt = (active && anything_active) ? 1.0f : 0.0f;
        float mm = rt->master_mix;
        const float mstep = rt->master_mix_step;
        for (unsigned i = 0; i < n; i++) {
            if (mm < mix_tgt) {
                mm += mstep;
                if (mm > mix_tgt) mm = mix_tgt;
            } else if (mm > mix_tgt) {
                mm -= mstep;
                if (mm < mix_tgt) mm = mix_tgt;
            }
            float ol = sc_rmx_bound(dry_l[i] + mm * (wet_l[i] - dry_l[i]));
            float or_ = sc_rmx_bound(dry_r[i] + mm * (wet_r[i] - dry_r[i]));
            l[offset + i] = ol;
            if (r) r[offset + i] = or_;
            float ao = sc_rmx_absf(ol);
            float bo = sc_rmx_absf(or_);
            if (ao > peak_out) peak_out = ao;
            if (bo > peak_out) peak_out = bo;
        }
        rt->master_mix = mm;
        if (active && mm >= 1.0f) rt->failing_closed = 0;
        offset += n;
    }

    uint32_t pi_bits = 0, po_bits = 0;
    memcpy(&pi_bits, &peak_in, sizeof pi_bits);
    memcpy(&po_bits, &peak_out, sizeof po_bits);
    __atomic_store_n(&rt->tel_peak_in_bits, pi_bits, __ATOMIC_RELAXED);
    __atomic_store_n(&rt->tel_peak_out_bits, po_bits, __ATOMIC_RELAXED);
    uint32_t act_scene = 0u;
    if (active && scene_knob >= 0.003f) {
        act_scene = (scene_type == SC_RMX_SCENE_ECHO) ? 101u : (uint32_t)pfx_mode;
    }
    __atomic_store_n(&rt->tel_active_scene, act_scene, __ATOMIC_RELAXED);
    __atomic_store_n(&rt->tel_overdub_step, (uint32_t)(rt->last_step >= 0 ? rt->last_step : 0), __ATOMIC_RELAXED);
    __atomic_store_n(&rt->tel_overdub_count, rt->overdub_count, __ATOMIC_RELAXED);
    return 1;
}

#endif /* SC_RMX_DSP_H */
