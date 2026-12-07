/* Unit tests for tools/ui-mod/rmx_dsp.h (EngineX Pioneer FX + 3-Band EQ + X-Pad Sampler).
 * Compile: gcc -std=c11 -O2 -Wall -Wextra -Werror -fsanitize=address,undefined tools/ui-mod/test_rmx_dsp.c -lm -o /tmp/test_rmx_dsp
 */
#define _POSIX_C_SOURCE 200809L
#include <assert.h>
#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#ifdef RMX_TEST_CONCURRENT
#include <pthread.h>
#endif

#include "rmx_dsp.h"

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

static struct sc_rmx_dsp dsp;
static struct sc_rmx_shm shm;

static void init_fixture(void) {
    memset(&dsp, 0, sizeof dsp);
    memset(&shm, 0, sizeof shm);
    shm.magic = SC_RMX_SHM_MAGIC;
    shm.version = SC_RMX_SHM_VERSION;
    shm.connected = 1;
    shm.enabled = 1;
    shm.bpm = 128.0f;
    shm.source_input = 1u;
    shm.source_xpad = 0u;
    shm.band_knob[0] = 0.5f;
    shm.band_knob[1] = 0.5f;
    shm.band_knob[2] = 0.5f;
    shm.scene_type = SC_RMX_SCENE_FILTER;
    shm.scene_knob = 0.0f;
    shm.subparam_time = 0.5f;
    shm.subparam_res = 0.5f;
    shm.sampler_pitch = 1.0f;
    shm.sampler_level = 0.85f;
    shm.slots[0].frames = 4096u;
    shm.slots[0].sample_rate = 48000u;
    for (unsigned i = 0; i < 4096u; i++) {
        float x = 0.4f * sinf((float)i * 0.1f);
        shm.slots[0].l[i] = x;
        shm.slots[0].r[i] = -x;
    }
    shm.slots[0].ready = 1u;
    sc_rmx_prepare(&dsp);
}

static void assert_block_finite(const float *l, const float *r, unsigned n) {
    for (unsigned i = 0; i < n; i++) {
        assert(isfinite(l[i]) && isfinite(r[i]));
        assert(fabsf(l[i]) <= 8.0f && fabsf(r[i]) <= 8.0f);
    }
}

static void test_crossover_flat_and_kill(void) {
    init_fixture();
    float l[256], r[256];
    double in_rms = 0.0, out_rms = 0.0;
    for (int b = 0; b < 12; b++) {
        for (unsigned i = 0; i < 256; i++) {
            float x = 0.3f * sinf(2.0f * (float)M_PI * 1000.0f * (float)((unsigned)b * 256u + i) / 48000.0f);
            l[i] = r[i] = x;
            if (b >= 8) in_rms += x * x;
        }
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        assert_block_finite(l, r, 256u);
        if (b >= 8) {
            for (unsigned i = 0; i < 256; i++) out_rms += l[i] * l[i];
        }
    }
    double ratio = sqrt(out_rms / in_rms);
    assert(ratio > 0.90 && ratio < 1.10);

    /* Kill MID band on a 1 kHz tone with band_knob[1] = 0.0 */
    shm.band_knob[1] = 0.0f;
    double killed_rms = 0.0;
    for (int b = 0; b < 16; b++) {
        for (unsigned i = 0; i < 256; i++) {
            float x = 0.3f * sinf(2.0f * (float)M_PI * 1000.0f * (float)((unsigned)b * 256u + i) / 48000.0f);
            l[i] = r[i] = x;
        }
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        if (b >= 12) {
            for (unsigned i = 0; i < 256; i++) killed_rms += l[i] * l[i];
        }
    }
    double killed_ratio = sqrt(killed_rms / in_rms);
    assert(killed_ratio < 0.08);
}

static void test_all_pioneer_fx_modes_and_switch(void) {
    init_fixture();
    float l[256], r[256];

    /* Exercise all 8 Scene FX modes (7 EngineX Pioneer FX + dedicated BPM-Synced RMX Echo) */
    for (uint32_t st = 0; st < SC_RMX_SCENE_COUNT; st++) {
        shm.scene_type = st;
        shm.scene_knob = 0.85f;
        shm.subparam_time = (st == SC_RMX_SCENE_ECHO) ? 0.50f : ((st & 1u) ? 0.30f : 0.72f);
        shm.subparam_res = 0.65f;
        shm.band_knob[0] = 0.25f;
        shm.band_knob[1] = 0.5f;
        shm.band_knob[2] = 0.85f;
        for (int b = 0; b < 8; b++) {
            for (unsigned i = 0; i < 256; i++) {
                l[i] = 0.25f * sinf((float)((unsigned)b * 256u + i) * 0.06f);
                r[i] = 0.25f * cosf((float)((unsigned)b * 256u + i) * 0.09f);
            }
            sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 44100u);
            assert_block_finite(l, r, 256u);
            /* Worker prepares retired DIRTY banks between blocks cleanly */
            sc_rmx_prepare(&dsp);
        }
        if (st == SC_RMX_SCENE_ECHO)
            assert(shm.active_scene == 100u);
        else
            assert(shm.active_scene == (uint32_t)sc_rmx_scene_to_pfx(st));
    }

    /* Turning K1 down to 0 smoothly fades and resets to OFF without leaving tail stuck */
    shm.scene_knob = 0.0f;
    for (int b = 0; b < 24; b++) {
        for (unsigned i = 0; i < 256; i++) l[i] = r[i] = 0.25f * sinf((float)i * 0.05f);
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 44100u);
        sc_rmx_prepare(&dsp);
        assert_block_finite(l, r, 256u);
    }
    assert(shm.active_scene == 0u);

    /* Dedicated RMX BPM Echo repeats burst after delay interval even after input stops */
    shm.scene_type = SC_RMX_SCENE_ECHO;
    shm.scene_knob = 0.90f;
    shm.subparam_time = 0.0f; /* 1/8 beat @ 128 BPM @ 48 kHz = 2812.5 frames */
    shm.subparam_res = 0.70f;
    shm.band_knob[0] = shm.band_knob[1] = shm.band_knob[2] = 0.5f;
    for (int b = 0; b < 10; b++) {
        for (unsigned i = 0; i < 256; i++)
            l[i] = r[i] = (b == 0) ? 0.5f * sinf((float)i * 0.2f) : 0.0f;
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        assert_block_finite(l, r, 256u);
    }
    double echo_tail = 0.0;
    for (int b = 0; b < 4; b++) {
        memset(l, 0, sizeof l);
        memset(r, 0, sizeof r);
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        for (unsigned i = 0; i < 256; i++) echo_tail += l[i] * l[i];
    }
    assert(echo_tail > 0.01);
}

static void test_sampler_overdub_and_roll(void) {
    init_fixture();
    float l[256], r[256];
    memset(l, 0, sizeof l);
    memset(r, 0, sizeof r);

    /* Trigger sample on silent dry bus: output must carry sample energy */
    shm.overdub_on = 1u;
    shm.sampler_pitch = 1.5f;
    shm.sampler_level = 1.0f;
    shm.trig_vel[0] = 1.0f;
    __atomic_add_fetch(&shm.trig_seq[0], 1u, __ATOMIC_RELEASE);

    double energy = 0.0;
    for (int b = 0; b < 12; b++) {
        memset(l, 0, sizeof l);
        memset(r, 0, sizeof r);
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        assert_block_finite(l, r, 256u);
        for (unsigned i = 0; i < 256; i++) energy += l[i] * l[i];
    }
    assert(energy > 0.5);
    assert(shm.overdub_count >= 1u);

    __atomic_add_fetch(&shm.overdub_clear_seq, 1u, __ATOMIC_RELEASE);
    memset(l, 0, sizeof l);
    memset(r, 0, sizeof r);
    sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
    assert(shm.overdub_count == 0u);

    /* X-Pad beat rolls (1/16) fire on silent dry bus */
    shm.overdub_on = 0u;
    shm.sampler_pitch = 1.0f;
    shm.xpad_instrument = 0u;
    shm.xpad_roll_div = SC_RMX_ROLL_1_16;
    shm.sampler_level = 0.8f;
    double e = 0.0;
    for (int b = 0; b < 16; b++) {
        memset(l, 0, sizeof l);
        memset(r, 0, sizeof r);
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 44100u);
        assert_block_finite(l, r, 256u);
        for (unsigned i = 0; i < 256; i++) e += l[i] * l[i];
    }
    assert(e > 0.5);
    shm.xpad_roll_div = SC_RMX_ROLL_OFF;
}

static void test_nan_and_disconnect_safety(void) {
    init_fixture();
    float l[64], r[64];
    for (unsigned i = 0; i < 64; i++) {
        l[i] = (i & 1) ? NAN : INFINITY;
        r[i] = -INFINITY;
    }
    sc_rmx_process(&dsp, &shm, &shm, l, r, 64u, 48000u);
    assert_block_finite(l, r, 64u);

    shm.connected = 0u;
    for (int b = 0; b < 40; b++) {
        for (unsigned i = 0; i < 64; i++) l[i] = r[i] = 0.25f;
        sc_rmx_process(&dsp, &shm, &shm, l, r, 64u, 48000u);
    }
    for (unsigned i = 0; i < 64; i++) {
        assert(fabsf(l[i] - 0.25f) < 1e-6f);
    }
}

#ifdef RMX_TEST_CONCURRENT
static int tsan_stop;
static void *tsan_prepare_worker(void *arg) {
    (void)arg;
    while (!__atomic_load_n(&tsan_stop, __ATOMIC_ACQUIRE)) {
        sc_rmx_prepare(&dsp);
    }
    return NULL;
}

static void *tsan_ctrl_worker(void *arg) {
    (void)arg;
    for (unsigned step = 0; step < 5000u && !__atomic_load_n(&tsan_stop, __ATOMIC_ACQUIRE); step++) {
        __atomic_store_n(&shm.scene_type, step % SC_RMX_SCENE_COUNT, __ATOMIC_RELAXED);
        sc_rmx_store_f32(&shm.scene_knob, (step & 31u) > 4u ? 0.8f : 0.0f);
        sc_rmx_store_f32(&shm.band_knob[0], (float)(step & 15u) / 15.0f);
        __atomic_store_n(&shm.source_input, (step & 64u) ? 0u : 1u, __ATOMIC_RELAXED);
        sc_rmx_store_f32(&shm.trig_vel[0], 0.9f);
        if ((step % 50u) == 0u) __atomic_add_fetch(&shm.trig_seq[0], 1u, __ATOMIC_RELEASE);
    }
    return NULL;
}

static void test_concurrent_tsan(void) {
    init_fixture();
    __atomic_store_n(&tsan_stop, 0, __ATOMIC_RELEASE);
    pthread_t pw, cw;
    assert(pthread_create(&pw, NULL, tsan_prepare_worker, NULL) == 0);
    assert(pthread_create(&cw, NULL, tsan_ctrl_worker, NULL) == 0);
    float l[256], r[256];
    for (int b = 0; b < 400; b++) {
        for (unsigned i = 0; i < 256; i++) {
            l[i] = 0.2f * sinf((float)i * 0.08f);
            r[i] = 0.2f * cosf((float)i * 0.08f);
        }
        sc_rmx_process(&dsp, &shm, &shm, l, r, 256u, 48000u);
        assert_block_finite(l, r, 256u);
    }
    __atomic_store_n(&tsan_stop, 1, __ATOMIC_RELEASE);
    pthread_join(cw, NULL);
    pthread_join(pw, NULL);
}
#endif

int main(void) {
    test_crossover_flat_and_kill();
    test_all_pioneer_fx_modes_and_switch();
    test_sampler_overdub_and_roll();
    test_nan_and_disconnect_safety();
#ifdef RMX_TEST_CONCURRENT
    test_concurrent_tsan();
#endif
    printf("test_rmx_dsp: ALL TESTS PASSED\n");
    return 0;
}
