/* EngineX OS - Real-time RMX DSP Engine (Pioneer FX + 3-Band EQ + X-Pad Sampler).
 *
 * Uses ONLY EngineX's verified Pioneer DJ FX core (pioneer_fx.h SC_PFX_*),
 * a clean 3-band LR4 EQ Isolator (300 Hz / 3 kHz), and the BPM-locked X-Pad
 * polyphonic sampler & latched Beat Roll engine (#237 RT-safe: zero malloc,
 * zero locks, zero syscalls, zero libm in audio callback).
 */
#ifndef SC_RMX_DSP_H
#define SC_RMX_DSP_H

#include <stdint.h>
#include <stddef.h>
#include <string.h>
#include "pioneer_fx.h"
#include "rmx_shm.h"

#define SC_RMX_VOICES    8u      /* 4-slot polyphonic sampler voices */
#define SC_RMX_STEPS     16u     /* 1-bar 16th-note overdub pattern */
#define SC_RMX_FX_CHUNK  256u
#define SC_RMX_ECHO_RING 131072u /* power-of-2 (~2.97 s @ 44.1 kHz, ~1.36 s @ 96 kHz) */

enum { SC_RMX_DIRTY = 0, SC_RMX_PREPARING = 1, SC_RMX_READY = 2, SC_RMX_LIVE = 3 };

struct sc_rmx_svf2 {
    float ic1, ic2;
};

struct sc_rmx_voice {
    int active;
    uint32_t slot;
    double pos;
    float gain;
    float fade_out; /* >0 when cleanly choking same-slot retrigger */
};

struct sc_rmx_dsp {
    unsigned state; /* SC_RMX_DIRTY .. SC_RMX_LIVE */
    unsigned sample_rate;

    /* 3-Band LR4 Crossover (300 Hz / 3 kHz) & smooth band gains */
    struct sc_rmx_svf2 lo_lp1[2], lo_lp2[2], lo_hp1[2], lo_hp2[2];
    struct sc_rmx_svf2 ap_lp1[2], ap_lp2[2], ap_hp1[2], ap_hp2[2];
    struct sc_rmx_svf2 hi_lp1[2], hi_lp2[2], hi_hp1[2], hi_hp2[2];
    float band_smooth[3];

    /* Built-in EngineX Pioneer FX instance (ping-pong banks prepared off-RT) */
    struct sc_pfx_instance pfx;
    float pfx_last_time;
    float pfx_last_param;

    /* Dedicated RMX BPM-Synced Echo (delay buffer zeroed off-RT on SC_RMX_DIRTY) */
    unsigned echo_state;
    float echo_l[SC_RMX_ECHO_RING];
    float echo_r[SC_RMX_ECHO_RING];
    uint32_t echo_wpos;
    float echo_delay_smooth;
    float echo_wet_smooth;
    float echo_hp_l, echo_hp_r;
    float echo_lp_l, echo_lp_r;

    /* Beat grid, 16-step Overdub & X-Pad latched Beat Roll */
    double bar_phase;
    double beat_cont;
    int64_t last_roll_step;
    uint32_t last_xpad_roll_div;
    uint32_t last_beat_seq;
    int last_step;
    uint32_t last_overdub_clear_seq;
    float overdub_vel[SC_RMX_STEPS][SC_RMX_SAMPLE_SLOTS];

    /* 4-Slot Polyphonic Sampler */
    struct sc_rmx_voice voices[SC_RMX_VOICES];
    uint32_t next_voice;
    uint32_t last_trig_seq[SC_RMX_SAMPLE_SLOTS];
    float smp_level_smooth;
    int smp_level_init;
    float master_fade; /* smooth 0->1 engage / 1->0 unplug fade */
};

/* Ordinary worker/init thread only: prepares RMX DSP state & cleans any DIRTY FX banks. */
static inline void sc_rmx_prepare(struct sc_rmx_dsp *d) {
    if (!d) return;
    unsigned st = __atomic_load_n(&d->state, __ATOMIC_ACQUIRE);
    if (st == SC_RMX_DIRTY) {
        if (__atomic_compare_exchange_n(&d->state, &st, SC_RMX_PREPARING,
                                        0, __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE)) {
            memset(d, 0, sizeof(*d));
            d->last_step = -1;
            d->last_roll_step = -1;
            d->pfx_last_time = 0.5f;
            d->pfx_last_param = 0.5f;
            for (unsigned b = 0; b < 3; b++) d->band_smooth[b] = 1.0f;
            sc_pfx_instance_prepare(&d->pfx);
            __atomic_store_n(&d->echo_state, SC_RMX_READY, __ATOMIC_RELEASE);
            __atomic_store_n(&d->state, SC_RMX_READY, __ATOMIC_RELEASE);
            return;
        }
    }
    if (st == SC_RMX_READY || st == SC_RMX_LIVE) {
        sc_pfx_instance_prepare(&d->pfx);
        unsigned est = SC_RMX_DIRTY;
        if (__atomic_compare_exchange_n(&d->echo_state, &est, SC_RMX_PREPARING,
                                        0, __ATOMIC_ACQ_REL, __ATOMIC_RELAXED)) {
            memset(d->echo_l, 0, sizeof(d->echo_l));
            memset(d->echo_r, 0, sizeof(d->echo_r));
            d->echo_wpos = 0;
            d->echo_hp_l = d->echo_hp_r = d->echo_lp_l = d->echo_lp_r = 0.0f;
            __atomic_store_n(&d->echo_state, SC_RMX_READY, __ATOMIC_RELEASE);
        }
    }
}

static inline void sc_rmx_reset_request(struct sc_rmx_dsp *d) {
    if (!d) return;
    if (__atomic_load_n(&d->state, __ATOMIC_RELAXED) == SC_RMX_LIVE)
        __atomic_store_n(&d->state, SC_RMX_DIRTY, __ATOMIC_RELEASE);
}

static inline float sc_rmx_load_f32(const float *p) {
    uint32_t u = __atomic_load_n((const uint32_t *)(const void *)p, __ATOMIC_RELAXED);
    float f;
    memcpy(&f, &u, sizeof f);
    return f;
}

static inline void sc_rmx_store_f32(float *p, float f) {
    uint32_t u;
    memcpy(&u, &f, sizeof u);
    __atomic_store_n((uint32_t *)(void *)p, u, __ATOMIC_RELAXED);
}

static inline float sc_rmx_clampf(float x, float lo, float hi) {
    if (!(x >= lo)) return lo;
    if (x > hi) return hi;
    return x;
}

static inline float sc_rmx_svf_step(struct sc_rmx_svf2 *s, float x, float g, float k, int type) {
    /* type: 0 = LP, 2 = HP */
    float a1 = 1.0f / (1.0f + g * (g + k));
    float a2 = g * a1;
    float a3 = g * a2;
    float v3 = x - s->ic2;
    float v1 = a1 * s->ic1 + a2 * v3;
    float v2 = s->ic2 + a2 * s->ic1 + a3 * v3;
    s->ic1 = sc_pfx_state(2.0f * v1 - s->ic1);
    s->ic2 = sc_pfx_state(2.0f * v2 - s->ic2);
    if (type == 0) return v2;
    return x - k * v1 - v2;
}

static inline int sc_rmx_scene_to_pfx(uint32_t scene_type) {
    static const int map[SC_RMX_SCENE_COUNT] = {
        SC_PFX_FILTER,     /* 0: Filter */
        SC_PFX_OFF,        /* 1: Dedicated RMX BPM Echo */
        SC_PFX_DUB_ECHO,   /* 2: Dub Echo */
        SC_PFX_SPIRAL,     /* 3: Spiral */
        SC_PFX_PITCH_ECHO, /* 4: Pitch Echo */
        SC_PFX_SPACE,      /* 5: Space */
        SC_PFX_SLIP_ROLL,  /* 6: Slip Roll */
        SC_PFX_FLANGER     /* 7: Jet Flanger */
    };
    return (scene_type < SC_RMX_SCENE_COUNT) ? map[scene_type] : SC_PFX_FILTER;
}

static inline float sc_rmx_xpad_roll_beats(uint32_t div) {
    switch (div) {
    case SC_RMX_ROLL_1_1:  return 1.0f;
    case SC_RMX_ROLL_1_2:  return 0.5f;
    case SC_RMX_ROLL_1_4:  return 0.25f;
    case SC_RMX_ROLL_1_8:  return 0.125f;
    case SC_RMX_ROLL_1_16: return 0.0625f;
    default:               return 0.0f;
    }
}

static inline void sc_rmx_trigger_voice_ex(struct sc_rmx_dsp *d, uint32_t slot, float vel, int choke_same) {
    if (slot >= SC_RMX_SAMPLE_SLOTS) return;
    if (choke_same) {
        float fade_step = 1.0f / (0.003f * (float)(d->sample_rate ? d->sample_rate : 48000u));
        for (unsigned i = 0; i < SC_RMX_VOICES; i++) {
            if (d->voices[i].active && d->voices[i].slot == slot && d->voices[i].fade_out <= 0.0f)
                d->voices[i].fade_out = fade_step;
        }
    }
    int pick = -1;
    for (unsigned i = 0; i < SC_RMX_VOICES; i++) {
        if (!d->voices[i].active) { pick = (int)i; break; }
    }
    if (pick < 0) {
        pick = (int)(d->next_voice % SC_RMX_VOICES);
        d->next_voice++;
    }
    struct sc_rmx_voice *v = &d->voices[pick];
    v->active = 1;
    v->slot = slot;
    v->pos = 0.0;
    v->gain = sc_rmx_clampf(vel, 0.05f, 1.0f);
    v->fade_out = 0.0f;
}

static inline void sc_rmx_trigger_voice(struct sc_rmx_dsp *d, uint32_t slot, float vel) {
    sc_rmx_trigger_voice_ex(d, slot, vel, 1);
}

/* Process one audio block on Master output pair (in-place on l, r).
 * Strict #237 RT-safe: zero locks, zero allocs, zero syscalls, zero libm. */
static inline void sc_rmx_process(struct sc_rmx_dsp *d, const struct sc_rmx_shm *shm,
                                  struct sc_rmx_shm *shm_telem,
                                  float *l, float *r, unsigned frames, unsigned rate) {
    if (!d || !shm || !l || !r || frames == 0) return;
    if (rate < 22050u || rate > 192000u) rate = 48000u;

    unsigned st = __atomic_load_n(&d->state, __ATOMIC_ACQUIRE);
    if (st == SC_RMX_READY) {
        if (__atomic_compare_exchange_n(&d->state, &st, SC_RMX_LIVE,
                                        0, __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE))
            d->sample_rate = rate;
        else
            return;
    } else if (st != SC_RMX_LIVE) {
        return;
    }
    if (d->sample_rate != rate) d->sample_rate = rate;

    int connected = __atomic_load_n(&shm->connected, __ATOMIC_ACQUIRE) &&
                    __atomic_load_n(&shm->enabled, __ATOMIC_ACQUIRE);

    float target_master = connected ? 1.0f : 0.0f;
    if (!connected && d->master_fade <= 0.0001f) {
        d->master_fade = 0.0f;
        return;
    }

    /* Atomic snapshot of controls once per block */
    float bpm = sc_rmx_clampf(sc_rmx_load_f32(&shm->bpm), 40.0f, 240.0f);
    float band_knob[3] = {
        sc_rmx_clampf(sc_rmx_load_f32(&shm->band_knob[0]), 0.0f, 1.0f),
        sc_rmx_clampf(sc_rmx_load_f32(&shm->band_knob[1]), 0.0f, 1.0f),
        sc_rmx_clampf(sc_rmx_load_f32(&shm->band_knob[2]), 0.0f, 1.0f),
    };
    uint32_t scene_type = __atomic_load_n(&shm->scene_type, __ATOMIC_RELAXED);
    float sc_amt = sc_rmx_clampf(sc_rmx_load_f32(&shm->scene_knob), 0.0f, 1.0f);
    float sub_time = sc_rmx_clampf(sc_rmx_load_f32(&shm->subparam_time), 0.0f, 1.0f);
    float sub_res = sc_rmx_clampf(sc_rmx_load_f32(&shm->subparam_res), 0.0f, 1.0f);
    uint32_t src_input = __atomic_load_n(&shm->source_input, __ATOMIC_RELAXED) ? 1u : 0u;
    uint32_t src_xpad = __atomic_load_n(&shm->source_xpad, __ATOMIC_RELAXED) ? 1u : 0u;

    uint32_t raw_inst = __atomic_load_n(&shm->xpad_instrument, __ATOMIC_RELAXED);
    uint32_t xpad_inst = raw_inst < SC_RMX_SAMPLE_SLOTS ? raw_inst : 0u;
    uint32_t xpad_rdiv = __atomic_load_n(&shm->xpad_roll_div, __ATOMIC_RELAXED);
    float pitch = sc_rmx_clampf(sc_rmx_load_f32(&shm->sampler_pitch), 0.5f, 2.0f);
    if (pitch > 0.96f && pitch < 1.04f) pitch = 1.0f;
    float smp_level = sc_rmx_clampf(sc_rmx_load_f32(&shm->sampler_level), 0.0f, 1.5f);
    uint32_t overdub_on = __atomic_load_n(&shm->overdub_on, __ATOMIC_RELAXED);

    /* Overdub clear */
    uint32_t clr = __atomic_load_n(&shm->overdub_clear_seq, __ATOMIC_ACQUIRE);
    if (clr != d->last_overdub_clear_seq) {
        d->last_overdub_clear_seq = clr;
        memset(d->overdub_vel, 0, sizeof(d->overdub_vel));
    }

    /* Soft PLL beat sync from Main Deck */
    uint32_t bseq = __atomic_load_n(&shm->beat_seq, __ATOMIC_ACQUIRE);
    if (bseq != d->last_beat_seq) {
        d->last_beat_seq = bseq;
        float ph = sc_rmx_clampf(shm->beat_phase, 0.0f, 0.9999f);
        double frac_beat = d->beat_cont - (double)(int64_t)d->beat_cont;
        if (frac_beat < 0.0) frac_beat += 1.0;
        double err = (double)ph - frac_beat;
        if (err >= 0.5) err -= 1.0;
        if (err < -0.5) err += 1.0;

        if (err > 0.25 || err < -0.25) {
            double next_c = d->beat_cont + err;
            if (next_c < 0.0) next_c += 1.0;
            d->beat_cont = next_c;
            if (xpad_rdiv >= SC_RMX_ROLL_1_1 && xpad_rdiv < SC_RMX_ROLL_DIV_COUNT) {
                float sb = sc_rmx_xpad_roll_beats(xpad_rdiv);
                d->last_roll_step = (int64_t)(d->beat_cont / (double)sb);
            }
        } else if (err > 0.0) {
            d->beat_cont += err * 0.25;
        } else if (err < -0.005) {
            double nudge = err * 0.25;
            if (xpad_rdiv >= SC_RMX_ROLL_1_1 && xpad_rdiv < SC_RMX_ROLL_DIV_COUNT) {
                float sb = sc_rmx_xpad_roll_beats(xpad_rdiv);
                double floor_step = (double)d->last_roll_step * (double)sb;
                if (d->beat_cont + nudge >= floor_step) d->beat_cont += nudge;
            } else {
                double nc = d->beat_cont + nudge;
                if (nc >= 0.0) d->beat_cont = nc;
            }
        }

        double f_bar = d->bar_phase * 4.0;
        int whole_beat = ((int)f_bar) & 3;
        d->bar_phase = ((double)whole_beat + (double)ph) * 0.25;
    }

    /* Check immediate X-Pad pad triggers */
    int cur_step = ((int)(d->bar_phase * (double)SC_RMX_STEPS)) & 15;
    for (uint32_t s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        uint32_t tseq = __atomic_load_n(&shm->trig_seq[s], __ATOMIC_ACQUIRE);
        if (tseq != d->last_trig_seq[s]) {
            d->last_trig_seq[s] = tseq;
            float vel = sc_rmx_clampf(sc_rmx_load_f32(&shm->trig_vel[s]), 0.1f, 1.0f);
            sc_rmx_trigger_voice(d, s, vel);
            if (overdub_on) d->overdub_vel[cur_step][s] = vel;
        }
    }

    if (xpad_rdiv == 0u) d->last_xpad_roll_div = 0u;

    /* Check if 3-Band EQ Isolator needs processing */
    float band_target[3];
    int band_active = 0;
    for (int b = 0; b < 3; b++) {
        float v = band_knob[b];
        if (v < 0.485f) {
            float t = v * (1.0f / 0.485f);
            band_target[b] = t * t;
            band_active = 1;
        } else if (v > 0.515f) {
            float t = (v - 0.515f) * (1.0f / 0.485f);
            band_target[b] = 1.0f + t * 0.5f;
            band_active = 1;
        } else {
            band_target[b] = 1.0f;
            float diff = d->band_smooth[b] - 1.0f;
            if (diff < -0.002f || diff > 0.002f) band_active = 1;
        }
    }

    /* EngineX Pioneer FX + dedicated RMX BPM Echo setup */
    int is_custom_echo = (scene_type == SC_RMX_SCENE_ECHO);
    int pfx_mode = sc_rmx_scene_to_pfx(scene_type);
    float eff_time = sub_time, eff_param = sub_res, eff_wet = 0.0f;
    if (!is_custom_echo && sc_amt > 0.002f) {
        if (pfx_mode == SC_PFX_FILTER) {
            if (sub_time >= 0.46f && sub_time <= 0.54f)
                eff_time = 0.5f - sc_amt * 0.44f; /* resonant LPF sweep by default */
            else
                eff_time = 0.5f + sc_amt * (sub_time - 0.5f);
            eff_param = sub_res;
            eff_wet = (sc_amt < 0.08f) ? (sc_amt * (1.0f / 0.08f)) : 1.0f;
        } else if (pfx_mode == SC_PFX_DUB_ECHO || pfx_mode == SC_PFX_SPACE) {
            float sign = (sub_time < 0.5f) ? -1.0f : 1.0f;
            float dist = (sub_time < 0.5f) ? (0.5f - sub_time) : (sub_time - 0.5f);
            eff_time = 0.5f + sign * sc_amt * (0.25f + dist * 0.5f);
            eff_param = sub_res;
            eff_wet = (sc_amt < 0.20f) ? (sc_amt * 5.0f) : 1.0f;
        } else if (pfx_mode == SC_PFX_SPIRAL || pfx_mode == SC_PFX_PITCH_ECHO) {
            float rem = 1.0f - sc_amt;
            eff_wet = (1.0f - rem * rem) * 0.82f;
            eff_time = sub_time;
            eff_param = 0.35f + 0.60f * sub_res;
        } else { /* SC_PFX_SLIP_ROLL or SC_PFX_FLANGER */
            float rem = 1.0f - sc_amt;
            eff_wet = 1.0f - rem * rem;
            eff_time = sub_time;
            eff_param = 0.35f + 0.60f * sub_res;
        }
        d->pfx_last_time = eff_time;
        d->pfx_last_param = eff_param;
    } else {
        eff_time = d->pfx_last_time;
        eff_param = d->pfx_last_param;
        eff_wet = 0.0f;
    }

    int pfx_active = (!is_custom_echo && sc_amt > 0.002f) || (d->pfx.wet > 1.0e-5f) || (d->pfx.fade != 0u);
    if (!pfx_active && d->pfx.current) {
        sc_pfx_instance_reset(&d->pfx);
    }

    /* BPM-Synced RMX Echo parameters */
    static const float echo_divs[7] = {0.125f, 0.25f, 0.375f, 0.5f, 0.75f, 1.0f, 2.0f};
    int ediv = (int)(sub_time * 7.0f);
    if (ediv < 0) ediv = 0;
    if (ediv > 6) ediv = 6;
    float frames_per_beat = (float)rate * (60.0f / bpm);
    float echo_target_frames = sc_rmx_clampf(frames_per_beat * echo_divs[ediv], 256.0f, (float)(SC_RMX_ECHO_RING - 16u));
    float echo_target_wet = (is_custom_echo && sc_amt > 0.002f && (src_input || src_xpad)) ? sc_amt : 0.0f;
    float echo_fb = 0.22f + 0.66f * sub_res;
    if (!(src_input || src_xpad)) d->echo_wet_smooth = 0.0f;
    int echo_active = (echo_target_wet > 0.0f) || (d->echo_wet_smooth > 1.0e-5f);
    if (echo_active) {
        unsigned est = __atomic_load_n(&d->echo_state, __ATOMIC_ACQUIRE);
        if (est == SC_RMX_READY) {
            if (__atomic_compare_exchange_n(&d->echo_state, &est, SC_RMX_LIVE,
                                            0, __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE)) {
                d->echo_delay_smooth = echo_target_frames;
            }
        }
        if (__atomic_load_n(&d->echo_state, __ATOMIC_ACQUIRE) != SC_RMX_LIVE)
            echo_active = 0;
    } else {
        d->echo_wet_smooth = 0.0f;
        if (__atomic_load_n(&d->echo_state, __ATOMIC_RELAXED) == SC_RMX_LIVE)
            __atomic_store_n(&d->echo_state, SC_RMX_DIRTY, __ATOMIC_RELEASE);
    }

    const float k_bw = 1.41421356f;
    float g_lo = sc_pfx_tan(3.14159265f * 300.0f / (float)rate);
    float g_hi = sc_pfx_tan(3.14159265f * 3000.0f / (float)rate);
    double bar_inc = (double)bpm / ((double)rate * 60.0 * 4.0);
    double beat_inc = (double)bpm / ((double)rate * 60.0);

    float max_in = 0.0f, max_out = 0.0f;
    float xl[SC_RMX_FX_CHUNK], xr[SC_RMX_FX_CHUNK];
    float byp_l[SC_RMX_FX_CHUNK], byp_r[SC_RMX_FX_CHUNK];
    float raw_l[SC_RMX_FX_CHUNK], raw_r[SC_RMX_FX_CHUNK];

    unsigned offset = 0;
    while (offset < frames) {
        unsigned chunk = frames - offset;
        if (chunk > SC_RMX_FX_CHUNK) chunk = SC_RMX_FX_CHUNK;

        int any_fx_bus = (src_input || src_xpad) && (band_active || pfx_active || echo_active);
        int any_smp = 0;

        for (unsigned i = 0; i < chunk; i++) {
            float in_l = sc_pfx_sanitize(l[offset + i]);
            float in_r = sc_pfx_sanitize(r[offset + i]);
            raw_l[i] = in_l;
            raw_r[i] = in_r;

            float al = in_l < 0.0f ? -in_l : in_l;
            float ar = in_r < 0.0f ? -in_r : in_r;
            if (al > max_in) max_in = al;
            if (ar > max_in) max_in = ar;

            /* Advance 1-bar phase, continuous beat counter & latched Beat Roll */
            d->bar_phase += bar_inc;
            if (d->bar_phase >= 1.0) d->bar_phase -= 1.0;
            d->beat_cont += beat_inc;

            if (xpad_rdiv >= SC_RMX_ROLL_1_1 && xpad_rdiv < SC_RMX_ROLL_DIV_COUNT) {
                float sb = sc_rmx_xpad_roll_beats(xpad_rdiv);
                double step_pos = d->beat_cont / (double)sb;
                int64_t rstep = (int64_t)step_pos;
                int trigger_now = 0;
                if (d->last_xpad_roll_div == 0u) {
                    double in_step = step_pos - (double)rstep;
                    d->last_xpad_roll_div = xpad_rdiv;
                    d->last_roll_step = rstep;
                    trigger_now = (in_step < 0.80);
                } else if (xpad_rdiv != d->last_xpad_roll_div) {
                    d->last_xpad_roll_div = xpad_rdiv;
                    d->last_roll_step = rstep;
                } else if (rstep > d->last_roll_step) {
                    d->last_roll_step = rstep;
                    trigger_now = 1;
                }
                if (trigger_now) {
                    sc_rmx_trigger_voice_ex(d, xpad_inst, 0.92f, 0);
                    if (overdub_on) {
                        int ostp = ((int)(d->bar_phase * (double)SC_RMX_STEPS)) & 15;
                        d->overdub_vel[ostp][xpad_inst] = 0.92f;
                    }
                }
            }

            int step = ((int)(d->bar_phase * (double)SC_RMX_STEPS)) & 15;
            if (step != d->last_step) {
                d->last_step = step;
                if (overdub_on) {
                    for (uint32_t s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
                        int rolling_this = (xpad_rdiv >= SC_RMX_ROLL_1_1 && s == xpad_inst);
                        if (!rolling_this && d->overdub_vel[step][s] > 0.0f)
                            sc_rmx_trigger_voice(d, s, d->overdub_vel[step][s]);
                    }
                }
            }

            /* Zipper-free K8 volume smoothing */
            if (!d->smp_level_init) {
                d->smp_level_smooth = smp_level;
                d->smp_level_init = 1;
            } else {
                d->smp_level_smooth += (smp_level - d->smp_level_smooth) * 0.005f;
            }
            float smpg = d->smp_level_smooth;

            /* Polyphonic sampler playback */
            float smp_l = 0.0f, smp_r = 0.0f;
            if (smpg > 0.0005f || smp_level > 0.0005f) {
                for (unsigned v = 0; v < SC_RMX_VOICES; v++) {
                    struct sc_rmx_voice *vc = &d->voices[v];
                    if (!vc->active) continue;
                    const struct sc_rmx_sample_slot *sl = &shm->slots[vc->slot];
                    if (!__atomic_load_n(&sl->ready, __ATOMIC_ACQUIRE) ||
                        sl->frames < 2u || sl->sample_rate < 8000u) {
                        vc->active = 0;
                        continue;
                    }
                    uint32_t idx = (uint32_t)vc->pos;
                    if (idx + 1u >= sl->frames) {
                        vc->active = 0;
                        continue;
                    }
                    if (vc->fade_out > 0.0f) {
                        vc->gain -= vc->fade_out;
                        if (vc->gain <= 0.0f) { vc->active = 0; continue; }
                    }
                    float frac = (float)(vc->pos - (double)idx);
                    float vl = sl->l[idx] + frac * (sl->l[idx + 1u] - sl->l[idx]);
                    float vr = sl->r[idx] + frac * (sl->r[idx + 1u] - sl->r[idx]);
                    smp_l += vl * vc->gain * smpg;
                    smp_r += vr * vc->gain * smpg;
                    vc->pos += ((double)sl->sample_rate / (double)rate) * (double)pitch;
                }
            }
            if (smp_l != 0.0f || smp_r != 0.0f) any_smp = 1;

            /* Source routing: FX Bus vs Bypass Bus */
            float fx_in_l = (src_input ? in_l : 0.0f) + (src_xpad ? smp_l : 0.0f);
            float fx_in_r = (src_input ? in_r : 0.0f) + (src_xpad ? smp_r : 0.0f);
            byp_l[i] = (src_input ? 0.0f : in_l) + (src_xpad ? 0.0f : smp_l);
            byp_r[i] = (src_input ? 0.0f : in_r) + (src_xpad ? 0.0f : smp_r);

            /* 3-Band EQ Isolator (300 Hz / 3 kHz) */
            if (band_active && (src_input || src_xpad)) {
                float lo_l = sc_rmx_svf_step(&d->lo_lp2[0], sc_rmx_svf_step(&d->lo_lp1[0], fx_in_l, g_lo, k_bw, 0), g_lo, k_bw, 0);
                float lo_r = sc_rmx_svf_step(&d->lo_lp2[1], sc_rmx_svf_step(&d->lo_lp1[1], fx_in_r, g_lo, k_bw, 0), g_lo, k_bw, 0);
                float mh_l = sc_rmx_svf_step(&d->lo_hp2[0], sc_rmx_svf_step(&d->lo_hp1[0], fx_in_l, g_lo, k_bw, 2), g_lo, k_bw, 2);
                float mh_r = sc_rmx_svf_step(&d->lo_hp2[1], sc_rmx_svf_step(&d->lo_hp1[1], fx_in_r, g_lo, k_bw, 2), g_lo, k_bw, 2);

                float lo_ap_l = sc_rmx_svf_step(&d->ap_lp2[0], sc_rmx_svf_step(&d->ap_lp1[0], lo_l, g_hi, k_bw, 0), g_hi, k_bw, 0)
                              + sc_rmx_svf_step(&d->ap_hp2[0], sc_rmx_svf_step(&d->ap_hp1[0], lo_l, g_hi, k_bw, 2), g_hi, k_bw, 2);
                float lo_ap_r = sc_rmx_svf_step(&d->ap_lp2[1], sc_rmx_svf_step(&d->ap_lp1[1], lo_r, g_hi, k_bw, 0), g_hi, k_bw, 0)
                              + sc_rmx_svf_step(&d->ap_hp2[1], sc_rmx_svf_step(&d->ap_hp1[1], lo_r, g_hi, k_bw, 2), g_hi, k_bw, 2);

                float mid_l = sc_rmx_svf_step(&d->hi_lp2[0], sc_rmx_svf_step(&d->hi_lp1[0], mh_l, g_hi, k_bw, 0), g_hi, k_bw, 0);
                float mid_r = sc_rmx_svf_step(&d->hi_lp2[1], sc_rmx_svf_step(&d->hi_lp1[1], mh_r, g_hi, k_bw, 0), g_hi, k_bw, 0);
                float hi_l  = sc_rmx_svf_step(&d->hi_hp2[0], sc_rmx_svf_step(&d->hi_hp1[0], mh_l, g_hi, k_bw, 2), g_hi, k_bw, 2);
                float hi_r  = sc_rmx_svf_step(&d->hi_hp2[1], sc_rmx_svf_step(&d->hi_hp1[1], mh_r, g_hi, k_bw, 2), g_hi, k_bw, 2);

                for (int b = 0; b < 3; b++)
                    d->band_smooth[b] += (band_target[b] - d->band_smooth[b]) * (1.0f / 128.0f);

                xl[i] = lo_ap_l * d->band_smooth[0] + mid_l * d->band_smooth[1] + hi_l * d->band_smooth[2];
                xr[i] = lo_ap_r * d->band_smooth[0] + mid_r * d->band_smooth[1] + hi_r * d->band_smooth[2];
            } else {
                for (int b = 0; b < 3; b++) d->band_smooth[b] = 1.0f;
                xl[i] = fx_in_l;
                xr[i] = fx_in_r;
            }
        }

        /* Scene FX: EngineX Pioneer FX + dedicated RMX BPM Echo */
        if (pfx_active && (src_input || src_xpad)) {
            (void)sc_pfx_process(&d->pfx, xl, xr, chunk, pfx_mode, eff_time, eff_param, eff_wet);
        }
        if (echo_active && (src_input || src_xpad)) {
            const uint32_t mask = SC_RMX_ECHO_RING - 1u;
            for (unsigned i = 0; i < chunk; i++) {
                d->echo_delay_smooth += (echo_target_frames - d->echo_delay_smooth) * (1.0f / 512.0f);
                d->echo_wet_smooth += (echo_target_wet - d->echo_wet_smooth) * (1.0f / 256.0f);
                float dl_at = (float)d->echo_wpos - d->echo_delay_smooth;
                while (dl_at < 0.0f) dl_at += (float)SC_RMX_ECHO_RING;
                uint32_t i0 = ((uint32_t)dl_at) & mask;
                uint32_t i1 = (i0 + 1u) & mask;
                float frac = dl_at - (float)(uint32_t)dl_at;
                float tap_l = d->echo_l[i0] + frac * (d->echo_l[i1] - d->echo_l[i0]);
                float tap_r = d->echo_r[i0] + frac * (d->echo_r[i1] - d->echo_r[i0]);

                d->echo_hp_l = sc_pfx_state(d->echo_hp_l + 0.012f * (tap_l - d->echo_hp_l));
                d->echo_hp_r = sc_pfx_state(d->echo_hp_r + 0.012f * (tap_r - d->echo_hp_r));
                float clean_l = tap_l - d->echo_hp_l;
                float clean_r = tap_r - d->echo_hp_r;
                d->echo_lp_l = sc_pfx_state(d->echo_lp_l + 0.65f * (clean_l - d->echo_lp_l));
                d->echo_lp_r = sc_pfx_state(d->echo_lp_r + 0.65f * (clean_r - d->echo_lp_r));

                float in_el = xl[i], in_er = xr[i];
                d->echo_l[d->echo_wpos] = sc_pfx_state(in_el + sc_pfx_soft_clip(d->echo_lp_l) * echo_fb);
                d->echo_r[d->echo_wpos] = sc_pfx_state(in_er + sc_pfx_soft_clip(d->echo_lp_r) * echo_fb);
                d->echo_wpos = (d->echo_wpos + 1u) & mask;

                float w = d->echo_wet_smooth;
                xl[i] = sc_pfx_soft_clip(in_el * (1.0f - 0.20f * w) + d->echo_lp_l * (w * 0.88f));
                xr[i] = sc_pfx_soft_clip(in_er * (1.0f - 0.20f * w) + d->echo_lp_r * (w * 0.88f));
            }
        }

        int block_active = any_fx_bus || any_smp;
        for (unsigned i = 0; i < chunk; i++) {
            d->master_fade += (target_master - d->master_fade) * (1.0f / 512.0f);

            float out_l, out_r;
            if (!block_active && d->master_fade > 0.9999f) {
                out_l = raw_l[i];
                out_r = raw_r[i];
            } else {
                float sum_l = xl[i] + byp_l[i];
                float sum_r = xr[i] + byp_r[i];
                float bl_l = raw_l[i] * (1.0f - d->master_fade) + sum_l * d->master_fade;
                float bl_r = raw_r[i] * (1.0f - d->master_fade) + sum_r * d->master_fade;
                out_l = sc_pfx_clamp_out(sc_pfx_soft_clip(bl_l));
                out_r = sc_pfx_clamp_out(sc_pfx_soft_clip(bl_r));
            }
            l[offset + i] = out_l;
            r[offset + i] = out_r;

            float ol = out_l < 0.0f ? -out_l : out_l;
            float or_ = out_r < 0.0f ? -out_r : out_r;
            if (ol > max_out) max_out = ol;
            if (or_ > max_out) max_out = or_;
        }

        offset += chunk;
    }

    if (shm_telem) {
        uint32_t ov_cnt = 0;
        for (uint32_t stp = 0; stp < SC_RMX_STEPS; stp++)
            for (uint32_t s = 0; s < SC_RMX_SAMPLE_SLOTS; s++)
                if (d->overdub_vel[stp][s] > 0.0f) ov_cnt++;
        sc_rmx_store_f32(&shm_telem->peak_in, max_in);
        sc_rmx_store_f32(&shm_telem->peak_out, max_out);
        __atomic_store_n(&shm_telem->active_scene,
                         (sc_amt > 0.002f) ? (is_custom_echo ? 100u : (uint32_t)pfx_mode) : 0u,
                         __ATOMIC_RELAXED);
        __atomic_store_n(&shm_telem->overdub_step,
                         (uint32_t)(d->last_step >= 0 ? d->last_step : 0),
                         __ATOMIC_RELAXED);
        __atomic_store_n(&shm_telem->overdub_count, ov_cnt, __ATOMIC_RELAXED);
        __atomic_store_n(&shm_telem->dsp_rate, (uint32_t)rate, __ATOMIC_RELAXED);
    }
}

#endif /* SC_RMX_DSP_H */
