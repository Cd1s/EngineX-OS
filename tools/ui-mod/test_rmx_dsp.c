/* Unit, sanitizer, and TSan concurrency tests for RMX RT-safe DSP & SHM reader
 * (tools/ui-mod/rmx_shm.h, rmx_dsp.h, rmx_reader.h).
 *
 *   gcc -std=gnu11 -O2 -Wall -Wextra -Werror -pthread tools/ui-mod/test_rmx_dsp.c -lm -o /tmp/t && /tmp/t
 *   gcc -std=gnu11 -O1 -g -fsanitize=address,undefined -fno-sanitize-recover=undefined -pthread tools/ui-mod/test_rmx_dsp.c -lm -o /tmp/t && /tmp/t
 *   gcc -std=gnu11 -O1 -g -fsanitize=thread -pthread tools/ui-mod/test_rmx_dsp.c -lm -o /tmp/t && TSAN_OPTIONS=halt_on_error=1 /tmp/t
 */
#define _GNU_SOURCE
#include <assert.h>
#include <fcntl.h>
#include <math.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <unistd.h>

#include "rmx_reader.h"

static float rms_of(const float *x, unsigned n) {
    double sum = 0.0;
    for (unsigned i = 0; i < n; i++) sum += (double)x[i] * (double)x[i];
    return (float)sqrt(sum / (double)(n ? n : 1u));
}

static void fill_sine(float *l, float *r, unsigned n, float hz, unsigned rate, float amp, unsigned *phase) {
    for (unsigned i = 0; i < n; i++) {
        float t = (float)(*phase + i) / (float)rate;
        float v = amp * sinf(6.28318530718f * hz * t);
        l[i] = v;
        r[i] = -v;
    }
    *phase += n;
}

static void load_test_bank(struct sc_rmx_rt *rt, unsigned slot, unsigned bank, uint32_t gen,
                           unsigned frames, float hz) {
    struct sc_rmx_rt_bank *b = &rt->slots[slot].bank[bank & 1u];
    b->generation = gen;
    b->sample_rate = 48000u;
    b->frames = frames;
    for (unsigned i = 0; i < frames; i++) {
        float env = expf(-(float)i / (0.04f * 48000.0f));
        int16_t s = (int16_t)(24000.0f * env * sinf(6.28318530718f * hz * (float)i / 48000.0f));
        b->pcm[i * 2u + 0u] = s;
        b->pcm[i * 2u + 1u] = s;
    }
    __atomic_store_n(&rt->slots[slot].desired_bank, bank & 1u, __ATOMIC_RELEASE);
    rt->slots[slot].worker_gen = gen;
}

static void test_bit_exact_bypass_and_nan(void) {
    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);

    float l[256], r[256], l0[256], r0[256];
    unsigned ph = 0;
    fill_sine(l, r, 256, 440.0f, 48000, 0.4f, &ph);
    memcpy(l0, l, sizeof l);
    memcpy(r0, r, sizeof r);

    /* Disabled -> bit-exact untouched */
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 0);
    assert(memcmp(l, l0, sizeof l) == 0 && memcmp(r, r0, sizeof r) == 0);

    /* Enabled with neutral controls & no voices -> still bit-exact untouched */
    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = 1u;
    snap.bpm = 128.0f;
    snap.band_knob[0] = snap.band_knob[1] = snap.band_knob[2] = 0.5f;
    snap.source_input = 1u;
    snap.sampler_pitch = 1.0f;
    snap.sampler_level = 0.8f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 0);
    assert(memcmp(l, l0, sizeof l) == 0 && memcmp(r, r0, sizeof r) == 0);

    /* Hostile NaN / Inf inputs and SHM floats must never produce non-finite output */
    snap.band_knob[0] = NAN;
    snap.band_knob[1] = INFINITY;
    snap.band_knob[2] = -INFINITY;
    snap.bpm = NAN;
    snap.scene_knob = INFINITY;
    snap.sampler_pitch = NAN;
    snap.sampler_level = INFINITY;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    l[0] = NAN;
    l[1] = INFINITY;
    r[2] = -INFINITY;
    r[3] = 1.0e30f;
    (void)sc_rmx_dsp_planar(rt, l, r, 256, 48000);
    for (unsigned i = 0; i < 256; i++) {
        assert(isfinite(l[i]) && isfinite(r[i]));
        assert(fabsf(l[i]) <= 64.0f && fabsf(r[i]) <= 64.0f);
    }

    free(rt);
    puts("ok: bit-exact bypass & hostile NaN/Inf guards");
}

static void test_isolator_kill_boost_and_settle(void) {
    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);

    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = 1u;
    snap.bpm = 128.0f;
    snap.source_input = 1u;
    snap.band_knob[0] = 0.0f; /* kill Low */
    snap.band_knob[1] = 0.5f;
    snap.band_knob[2] = 0.5f;
    sc_rmx_rt_publish_ctrl(rt, &snap);

    float l[256], r[256];
    unsigned ph = 0;
    float low_rms = 0.0f;
    for (int b = 0; b < 40; b++) {
        fill_sine(l, r, 256, 70.0f, 48000, 0.5f, &ph);
        assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
        low_rms = rms_of(l, 256);
    }
    /* 70 Hz sine with low band killed should drop strongly below 0.35 * 0.707 */
    assert(low_rms < 0.12f);

    /* Boost Low (+6 dB) */
    snap.band_knob[0] = 1.0f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    for (int b = 0; b < 40; b++) {
        fill_sine(l, r, 256, 70.0f, 48000, 0.3f, &ph);
        assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
        low_rms = rms_of(l, 256);
    }
    assert(low_rms > 0.35f);

    /* Return flat -> settles back to bit-exact bypass */
    snap.band_knob[0] = 0.5f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    int settled = 0;
    for (int b = 0; b < 80; b++) {
        fill_sine(l, r, 256, 440.0f, 48000, 0.3f, &ph);
        if (sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 0) {
            settled = 1;
            break;
        }
    }
    assert(settled);

    free(rt);
    puts("ok: 3-band EQ isolator kill, boost, and flat bypass settle");
}

static void test_sampler_roll_overdub_and_routing(void) {
    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);
    load_test_bank(rt, 0, 0, 1u, 4800u, 90.0f);
    load_test_bank(rt, 1, 0, 1u, 4800u, 260.0f);

    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = 1u;
    snap.bpm = 120.0f;
    snap.band_knob[0] = snap.band_knob[1] = snap.band_knob[2] = 0.5f;
    snap.source_input = 1u;
    snap.source_xpad = 0u;
    snap.sampler_pitch = 1.0f;
    snap.sampler_level = 1.0f;
    sc_rmx_rt_publish_ctrl(rt, &snap);

    /* Prime once */
    float l[256], r[256];
    memset(l, 0, sizeof l);
    memset(r, 0, sizeof r);
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 0);

    /* Trigger Kick + record into Overdub */
    snap.overdub_on = 1u;
    snap.trig_seq[0] = 1u;
    snap.trig_vel[0] = 1.0f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    memset(l, 0, sizeof l);
    memset(r, 0, sizeof r);
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
    assert(rms_of(l, 256) > 0.1f);
    assert(rt->overdub_count == 1u);

    /* Smooth K8 volume ramp down: max sample-to-sample jump stays tiny (no vinyl crackle) */
    snap.sampler_level = 0.0f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    memset(l, 0, sizeof l);
    memset(r, 0, sizeof r);
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
    float max_step = 0.0f;
    for (unsigned i = 1; i < 256; i++) {
        float d = fabsf(l[i] - l[i - 1]);
        if (d > max_step) max_step = d;
    }
    assert(max_step < 0.08f);

    /* Clear overdub + engage latched 1/8 beat roll on slot 1 */
    snap.sampler_level = 1.0f;
    snap.overdub_clear_seq = 1u;
    snap.xpad_instrument = 1u;
    snap.xpad_roll_div = SC_RMX_ROLL_1_8;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    int roll_blocks_loud = 0;
    for (int b = 0; b < 60; b++) {
        memset(l, 0, sizeof l);
        memset(r, 0, sizeof r);
        assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
        if (rms_of(l, 256) > 0.05f) roll_blocks_loud++;
    }
    assert(rt->overdub_count == 0u);
    assert(roll_blocks_loud > 30);

    free(rt);
    puts("ok: X-Pad sampler, smooth K8 volume ramp, beat roll, and overdub");
}

static void test_all_eight_scene_fx_and_echo_rate_change(void) {
    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);
    struct sc_rmx_echo_buf *eb = (struct sc_rmx_echo_buf *)calloc(1, sizeof *eb);
    assert(eb);
    __atomic_store_n(&rt->echo_buf, eb, __ATOMIC_RELEASE);
    assert(sc_pfx_instance_prepare(&rt->pfx) == 1);

    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = 1u;
    snap.bpm = 128.0f;
    snap.quantize = 1u;
    snap.band_knob[0] = snap.band_knob[1] = snap.band_knob[2] = 0.5f;
    snap.source_input = 1u;
    snap.scene_knob = 0.75f;
    snap.subparam_time = 0.45f;
    snap.subparam_res = 0.55f;

    float l[256], r[256], ref_l[256];
    unsigned ph = 0;

    for (uint32_t m = 0; m < SC_RMX_SCENE_COUNT; m++) {
        snap.scene_type = m;
        sc_rmx_rt_publish_ctrl(rt, &snap);
        int modified = 0;
        for (int b = 0; b < 32; b++) {
            sc_pfx_instance_prepare(&rt->pfx);
            fill_sine(l, r, 256, 660.0f, 48000, 0.4f, &ph);
            memcpy(ref_l, l, sizeof ref_l);
            assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
            for (unsigned i = 0; i < 256; i++) {
                assert(isfinite(l[i]) && isfinite(r[i]));
                if (fabsf(l[i] - ref_l[i]) > 1e-4f) modified = 1;
            }
        }
        assert(modified);
    }

    /* Dedicated RMX Echo: verify echo tail persists on silence and handles 48k -> 96k rate change cleanly */
    snap.scene_type = SC_RMX_SCENE_ECHO;
    snap.scene_knob = 0.8f;
    snap.subparam_time = 0.0f; /* 1/8 beat @ 128 BPM (~58 ms) */
    snap.subparam_res = 0.75f;
    sc_rmx_rt_publish_ctrl(rt, &snap);
    for (int b = 0; b < 20; b++) {
        fill_sine(l, r, 256, 880.0f, 48000, 0.5f, &ph);
        sc_rmx_dsp_planar(rt, l, r, 256, 48000);
    }
    /* Feed silence -> echo must still ring out */
    float tail_peak = 0.0f;
    for (int b = 0; b < 20; b++) {
        memset(l, 0, sizeof l);
        memset(r, 0, sizeof r);
        sc_rmx_dsp_planar(rt, l, r, 256, 48000);
        float rm = rms_of(l, 256);
        if (rm > tail_peak) tail_peak = rm;
    }
    assert(tail_peak > 0.05f);

    /* Rate switch 48k -> 96k triggers incremental clear without hanging or NaN */
    for (int b = 0; b < 40; b++) {
        fill_sine(l, r, 256, 440.0f, 96000, 0.3f, &ph);
        sc_rmx_dsp_planar(rt, l, r, 256, 96000);
        for (unsigned i = 0; i < 256; i++) assert(isfinite(l[i]) && isfinite(r[i]));
    }
    assert(rt->echo_clearing == 0);

    free(rt->pfx.bank);
    free(eb);
    free(rt);
    puts("ok: all 8 Scene FX modes & BPM-synced Echo rate-switch clear");
}

static void test_reader_validation_ack_and_fail_closed(void) {
    char shm_path[] = "/tmp/test-rmx-shm-XXXXXX";
    int fd = mkstemp(shm_path);
    assert(fd >= 0);

    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);
    struct sc_rmx_reader rd;
    sc_rmx_reader_init(&rd);

    /* 1. Truncated SHM file must fail closed immediately */
    assert(ftruncate(fd, 64) == 0);
    uint64_t now = 1000000000ULL;
    assert(sc_rmx_reader_step(&rd, rt, shm_path, now) == 1);
    assert(sc_rmx_rt_read_ctrl(rt)->active == 0u);

    /* 2. Full-sized valid SHM file with live PID & sample generation 1 */
    struct sc_rmx_shm *shm = (struct sc_rmx_shm *)calloc(1, sizeof *shm);
    assert(shm);
    shm->magic = SC_RMX_SHM_MAGIC;
    shm->version = SC_RMX_SHM_VERSION;
    shm->connected = 1u;
    shm->enabled = 1u;
    shm->producer_pid = (uint32_t)getpid();
    shm->heartbeat = 1u;
    shm->bpm = 128.0f;
    shm->band_knob[0] = 0.0f; /* low kill active */
    shm->band_knob[1] = 0.5f;
    shm->band_knob[2] = 0.5f;
    shm->source_input = 1u;
    shm->sampler_pitch = 1.0f;
    shm->sampler_level = 0.9f;
    shm->slots[0].pub.published_bank = 0u;
    shm->slots[0].pub.published_gen = 1u;
    shm->slots[0].bank[0].generation = 1u;
    shm->slots[0].bank[0].sample_rate = 48000u;
    shm->slots[0].bank[0].frames = 1024u;
    for (unsigned i = 0; i < 1024u * 2u; i++) shm->slots[0].bank[0].pcm[i] = 12000;
    assert(pwrite(fd, shm, sizeof *shm, 0) == (ssize_t)sizeof *shm);

    now += 20000000ULL;
    assert(sc_rmx_reader_step(&rd, rt, shm_path, now) == 1);
    assert(sc_rmx_rt_read_ctrl(rt)->active == 1u);
    assert(rt->slots[0].worker_gen == 1u);

    /* Verify reader wrote ack_bank=0, ack_gen=1 back to SHM via pwrite() */
    struct sc_rmx_sample_slot_ack ack;
    assert(pread(fd, &ack, sizeof ack,
                 (off_t)offsetof(struct sc_rmx_shm, slots[0].ack)) == (ssize_t)sizeof ack);
    assert(ack.ack_bank == 0u && ack.ack_gen == 1u);

    /* Run audio block so RMX engages at full mix */
    float l[256], r[256], l0[256], r0[256];
    unsigned ph = 0;
    fill_sine(l, r, 256, 70.0f, 48000, 0.4f, &ph);
    assert(sc_rmx_dsp_planar(rt, l, r, 256, 48000) == 1);
    assert(rt->master_mix == 1.0f);

    /* 3. Frozen heartbeat (> 500 ms) must fail closed immediately */
    now += SC_RMX_HB_TIMEOUT_NS + 10000000ULL;
    assert(sc_rmx_reader_step(&rd, rt, shm_path, now) == 1);
    assert(sc_rmx_rt_read_ctrl(rt)->active == 0u);

    /* Audio smoothly ramps down over ~5 ms (~240 samples @ 48 kHz) then becomes bit-exact bypass */
    int reached_bypass = 0;
    for (int b = 0; b < 8; b++) {
        fill_sine(l, r, 256, 70.0f, 48000, 0.4f, &ph);
        memcpy(l0, l, sizeof l);
        memcpy(r0, r, sizeof r);
        int ran = sc_rmx_dsp_planar(rt, l, r, 256, 48000);
        if (!ran) {
            assert(memcmp(l, l0, sizeof l) == 0 && memcmp(r, r0, sizeof r) == 0);
            reached_bypass = 1;
            break;
        }
    }
    assert(reached_bypass);

    /* 4. Dead producer PID (ESRCH) must fail closed immediately even with fresh heartbeat */
    pid_t child = fork();
    assert(child >= 0);
    if (child == 0) _exit(0);
    int status = 0;
    assert(waitpid(child, &status, 0) == child);

    shm->producer_pid = (uint32_t)child;
    shm->heartbeat = 2u;
    assert(pwrite(fd, shm, SC_RMX_SHM_CTRL_BYTES, 0) == (ssize_t)SC_RMX_SHM_CTRL_BYTES);
    now += 20000000ULL;
    assert(sc_rmx_reader_step(&rd, rt, shm_path, now) == 1);
    assert(sc_rmx_rt_read_ctrl(rt)->active == 0u);

    /* 5. After > 2 s dead, reader returns 0 so worker thread exits cleanly */
    now += SC_RMX_IDLE_EXIT_NS + 10000000ULL;
    assert(sc_rmx_reader_step(&rd, rt, shm_path, now) == 0);

    sc_rmx_reader_close(&rd);
    close(fd);
    unlink(shm_path);
    free(shm);
    free(rt);
    puts("ok: SHM validation, reader ack, heartbeat/PID fail-closed, and clean worker exit");
}

struct tsan_ctx {
    struct sc_rmx_rt *rt;
    int stop;
};

static void *tsan_worker(void *arg) {
    struct tsan_ctx *tc = (struct tsan_ctx *)arg;
    struct sc_rmx_rt *rt = tc->rt;
    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = 1u;
    snap.bpm = 128.0f;
    snap.quantize = 1u;
    snap.source_input = 1u;
    snap.source_xpad = 1u;
    snap.band_knob[0] = snap.band_knob[1] = snap.band_knob[2] = 0.5f;
    snap.sampler_pitch = 1.0f;
    snap.sampler_level = 0.9f;

    uint32_t gen = 1u;
    for (int iter = 0; !__atomic_load_n(&tc->stop, __ATOMIC_ACQUIRE) && iter < 800; iter++) {
        (void)sc_pfx_instance_prepare(&rt->pfx);
        /* Concurrently rotate sample banks respecting strict audio_bank acknowledgement */
        unsigned s = (unsigned)iter & 3u;
        uint32_t cur = rt->slots[s].desired_bank & 1u;
        uint32_t ab = __atomic_load_n(&rt->slots[s].audio_bank, __ATOMIC_ACQUIRE) & 1u;
        if (ab == cur) {
            uint32_t next = cur ^ 1u;
            load_test_bank(rt, s, next, ++gen, 2048u, 110.0f + 40.0f * (float)s);
        }
        snap.scene_type = (uint32_t)(iter / 25) % SC_RMX_SCENE_COUNT;
        snap.scene_knob = (iter & 15) ? 0.65f : 0.0f;
        snap.subparam_time = 0.2f + 0.05f * (float)(iter % 12);
        snap.subparam_res = 0.5f;
        snap.band_knob[0] = (iter & 32) ? 0.25f : 0.5f;
        snap.trig_seq[s]++;
        snap.trig_vel[s] = 0.85f;
        snap.xpad_roll_div = (iter & 64) ? SC_RMX_ROLL_1_8 : SC_RMX_ROLL_OFF;
        sc_rmx_rt_publish_ctrl(rt, &snap);
        (void)__atomic_load_n(&rt->tel_dsp_rate, __ATOMIC_RELAXED);
        (void)__atomic_load_n(&rt->tel_peak_out_bits, __ATOMIC_RELAXED);
        struct timespec slp = {0, 200000L}; /* 0.2 ms */
        nanosleep(&slp, NULL);
    }
    return NULL;
}

static void test_tsan_concurrency(void) {
    struct sc_rmx_rt *rt = (struct sc_rmx_rt *)calloc(1, sizeof *rt);
    assert(rt);
    sc_rmx_rt_init(rt);
    struct sc_rmx_echo_buf *eb = (struct sc_rmx_echo_buf *)calloc(1, sizeof *eb);
    assert(eb);
    __atomic_store_n(&rt->echo_buf, eb, __ATOMIC_RELEASE);
    assert(sc_pfx_instance_prepare(&rt->pfx) == 1);

    struct tsan_ctx tc = { .rt = rt, .stop = 0 };
    pthread_t th;
    assert(pthread_create(&th, NULL, tsan_worker, &tc) == 0);

    float l[256], r[256];
    unsigned ph = 0;
    for (int b = 0; b < 1500; b++) {
        fill_sine(l, r, 256, 330.0f, 48000, 0.35f, &ph);
        (void)sc_rmx_dsp_planar(rt, l, r, 256, 48000);
        for (unsigned i = 0; i < 256; i++) assert(isfinite(l[i]) && isfinite(r[i]));
    }
    __atomic_store_n(&tc.stop, 1, __ATOMIC_RELEASE);
    assert(pthread_join(th, NULL) == 0);

    free(rt->pfx.bank);
    free(eb);
    free(rt);
    puts("ok: 2-thread lock-free control + double-buffered sample bank concurrency");
}

int main(void) {
    test_bit_exact_bypass_and_nan();
    test_isolator_kill_boost_and_settle();
    test_sampler_roll_overdub_and_routing();
    test_all_eight_scene_fx_and_echo_rate_change();
    test_reader_validation_ack_and_fail_closed();
    test_tsan_concurrency();
    puts("test_rmx_dsp: ALL TESTS PASSED");
    return 0;
}
