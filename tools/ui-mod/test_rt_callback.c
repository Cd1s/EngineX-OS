/* #237: the hook's own audio-thread functions call nothing that allocates, locks, waits or
 * does I/O, and each block stays inside its real-time duration with everything switched on:
 * the four-deck pad, auto gain, the limiter, PHONO RIAA, the live tap, a Bluetooth speaker,
 * and the DSP guards and event hooks around them
 * (armhf also: an FX unit playing the selector's Jet Flanger, #195, and a channel filter knob
 * playing a Color FX style, switching styles and coming back to centre).
 *
 * test_rt_budget.c bans those calls in the DSP headers at build time. engine_ui_hook.c uses
 * them outside the audio path, so here the linker wraps them and a wrapper reached while an
 * audio function runs fails the test. What this does not see: calls made inside libc, and
 * the file calls the hook interposes itself (open, stat, access); their first use is caught
 * through dlsym. clock_gettime is allowed: one read a master block measures its rate.
 *
 *   W=-Wl,--wrap=malloc,--wrap=calloc,--wrap=realloc,--wrap=free,--wrap=pthread_mutex_lock
 *   W=$W,--wrap=pthread_cond_wait,--wrap=read,--wrap=write,--wrap=close,--wrap=usleep
 *   W=$W,--wrap=nanosleep,--wrap=poll,--wrap=fwrite,--wrap=fputs,--wrap=puts,--wrap=fprintf
 *   W=$W,--wrap=vfprintf,--wrap=printf,--wrap=fopen,--wrap=readlink,--wrap=dlsym
 *   W=$W,--wrap=memset,--wrap=memcpy,--wrap=memmove,--wrap=sched_yield,--wrap=clock_nanosleep
 *   W=$W,--wrap=sem_wait,--wrap=pthread_cond_timedwait,--wrap=pthread_spin_lock
 *   gcc -std=gnu11 -O2 -U_FORTIFY_SOURCE tools/ui-mod/test_rt_callback.c $W -ldl -lpthread -lm -o rt-callback
 *   ./rt-callback && ./rt-callback selftest
 * Also armhf: arm-linux-gnueabihf-gcc -mthumb -march=armv7-a -mfpu=neon -mfloat-abi=hard.
 * "selftest" sleeps inside an audio block on purpose and passes only when the guard saw it.
 * Host-side like test_rt_budget.c: the budget is the block's duration at 96 kHz, on the
 * build host's CPU, and a block's time is the least it took in three identical passes (a
 * shared host preempts a block now and then; a wait in the code costs every pass). The
 * least only filters the host out: a banned call fails the test however quick it is.
 * No Engine, rootfs or device is needed.
 * armhf also runs the selector's control hooks (Mix, Parameter, Type change/switch, Enable, Turn
 * on/off) while another thread's Flanger block holds the selector gate, on a SCHED_FIFO thread
 * (Engine runs them on its SCHED_RR 49 render threads; #502 round 9): no banned call, no wait,
 * and the next block applies what they left before it renders. */
#define _GNU_SOURCE
#include <sys/syscall.h>
#include <unistd.h>
static void seen(const char *name);
#define syscall(...) (seen("syscall"), (syscall)(__VA_ARGS__))
#define ENGINE_UI_HOOK_TEST
int hook_test_engine;
#include "engine_ui_hook.c"
#include <assert.h>
#include <math.h>
#include <poll.h>
#include <semaphore.h>

static __thread int in_audio; /* an audio function of the hook is on the stack */
static unsigned banned;
static const char *banned_name = "";
static size_t rt_copy_bytes;
static size_t rt_copy_max;
static void seen(const char *name) {
    if (in_audio) { banned++; banned_name = name; }
}

#define WRAP(ret, name, params, args) \
    ret __real_##name params;         \
    ret __wrap_##name params { seen(#name); return __real_##name args; }
WRAP(void *, malloc, (size_t n), (n))
WRAP(void *, calloc, (size_t n, size_t m), (n, m))
WRAP(void *, realloc, (void *p, size_t n), (p, n))
WRAP(void, free, (void *p), (p))
WRAP(int, pthread_mutex_lock, (pthread_mutex_t *m), (m))
WRAP(int, pthread_cond_wait, (pthread_cond_t *c, pthread_mutex_t *m), (c, m))
WRAP(ssize_t, read, (int fd, void *b, size_t n), (fd, b, n))
WRAP(ssize_t, write, (int fd, const void *b, size_t n), (fd, b, n))
WRAP(int, close, (int fd), (fd))
WRAP(int, usleep, (useconds_t u), (u))
WRAP(int, nanosleep, (const struct timespec *a, struct timespec *b), (a, b))
WRAP(int, poll, (struct pollfd *f, nfds_t n, int t), (f, n, t))
WRAP(size_t, fwrite, (const void *p, size_t s, size_t n, FILE *f), (p, s, n, f))
WRAP(int, fputs, (const char *s, FILE *f), (s, f))
WRAP(int, puts, (const char *s), (s))
WRAP(int, vfprintf, (FILE *f, const char *fmt, va_list ap), (f, fmt, ap))
WRAP(FILE *, fopen, (const char *p, const char *m), (p, m))
WRAP(ssize_t, readlink, (const char *p, char *b, size_t n), (p, b, n))
WRAP(void *, dlsym, (void *h, const char *n), (h, n))
WRAP(int, sched_yield, (void), ())
WRAP(int, clock_nanosleep, (clockid_t c, int f, const struct timespec *a, struct timespec *b), (c, f, a, b))
WRAP(int, sem_wait, (sem_t *s), (s))
WRAP(int, pthread_cond_timedwait, (pthread_cond_t *c, pthread_mutex_t *m, const struct timespec *t), (c, m, t))
WRAP(int, pthread_spin_lock, (pthread_spinlock_t *l), (l))
void *__real_memset(void *, int, size_t);
void *__real_memcpy(void *, const void *, size_t);
void *__real_memmove(void *, const void *, size_t);
/* Ignore scalar bit-casts in cfx_prim.h. The bound is for bulk state clears and copies. */
void *__wrap_memset(void *p, int c, size_t n) { if (in_audio && n >= 64u) { rt_copy_bytes += n; if (n > rt_copy_max) rt_copy_max = n; if (rt_copy_bytes > 65536u) seen("memset>64k"); } return __real_memset(p, c, n); }
void *__wrap_memcpy(void *d, const void *s, size_t n) { if (in_audio && n >= 64u) { rt_copy_bytes += n; if (n > rt_copy_max) rt_copy_max = n; if (rt_copy_bytes > 65536u) seen("memcpy>64k"); } return __real_memcpy(d, s, n); }
void *__wrap_memmove(void *d, const void *s, size_t n) { if (in_audio && n >= 64u) { rt_copy_bytes += n; if (n > rt_copy_max) rt_copy_max = n; if (rt_copy_bytes > 65536u) seen("memmove>64k"); } return __real_memmove(d, s, n); }
int __wrap_fprintf(FILE *f, const char *fmt, ...) {
    seen("fprintf");
    va_list ap;
    va_start(ap, fmt);
    int rc = __real_vfprintf(f, fmt, ap);
    va_end(ap);
    return rc;
}
int __wrap_printf(const char *fmt, ...) {
    seen("printf");
    va_list ap;
    va_start(ap, fmt);
    int rc = __real_vfprintf(stdout, fmt, ap);
    va_end(ap);
    return rc;
}

enum { MAX_FRAMES = 1024, WAVE = 1024 };
static float wave[WAVE], buffers[8][MAX_FRAMES];
static float *out[8], *pair[2] = {buffers[0], buffers[1]};
static unsigned char sender_self[128], owner[0x400], handler[64], event[64];
static unsigned long long clock_ns = 1;
static unsigned phase;
static int trip; /* selftest: make one banned call inside an audio block */
#if !defined(__aarch64__)
static int px_owner, px_effect; /* #195: an FX unit whose selector plays the Jet Flanger */
static int px_effect2;          /* #502: the carrier of `owner`, the event hooks' bound object */
#endif
static struct { char head[sizeof(void *) == 8 ? 0x60 : 0x38]; void *node, *spare; } cfx_control; /* a SweepFxControl and its two nodes */
static char cfx_nodes[2];
static float cfx_peak;
static unsigned char ls_rt_sas[512];
static uint32_t ls_rt_pb[16];
enum { LS_RT_MAX_FRAMES = 2048, LS_RT_STRIDE = (40 + 2 * 2 * 4 * LS_RT_MAX_FRAMES + 7) & ~7 };
static unsigned char ls_rt_shm_bytes[64 + 4 * LS_RT_STRIDE] __attribute__((aligned(8)));
static int fake_ls_stem_read(void *self, float *const *ch, uint32_t nc, int64_t start, uint32_t frames) {
    (void)self; (void)start;
    for (uint32_t c = 0; c < nc && c < 2; c++)
        for (uint32_t i = 0; i < frames; i++)
            ch[c][i] = 0.4f * wave[(phase + i * (c + 3)) & (WAVE - 1)];
    return 1;
}
/* The Sweep FX button the control has active: its std::string at +0x20/+0x24 (armhf) or +0x40/+0x48 (aarch64). */
static void cfx_control_type(const char *name) {
    size_t at = sizeof(void *) == 8 ? 0x40 : 0x20, len = name ? strlen(name) : 0;
    memcpy(cfx_control.head + at, &name, sizeof name);
    if (sizeof(void *) == 8) memcpy(cfx_control.head + at + 8, &len, sizeof len);
    else { uint32_t n = (uint32_t)len; memcpy(cfx_control.head + at + 4, &n, sizeof n); }
}
static void fake_cfx_value(void *c, float v) { (void)c; (void)v; }
static void fake_cfx_process(void *node, int ins, float **in, int outs, float **o, int frames, void *a, void *b) {
    (void)node; (void)ins; (void)in; (void)outs; (void)o; (void)frames; (void)a; (void)b;
}

static unsigned event_calls;
static int rt_alsa_pcm;
static int rt_capture_handle;
static int rt_capture_enabled;
static struct alsa_pcm_info rt_capture_info;
static int32_t rt_phono_pcm[MAX_FRAMES * 4];
static int32_t rt_capture_pcm[MAX_FRAMES * 8];
static int32_t rt_dvs_pcm[MAX_FRAMES * 8];
static unsigned rt_dvs_blocks;
static long rt_alsa_writei_ok(void *p, const void *b, unsigned long n) { (void)p; (void)b; return (long)n; }
static long rt_alsa_writei_epipe(void *p, const void *b, unsigned long n) { (void)p; (void)b; (void)n; return -EPIPE; }
static unsigned long long fake_clock(void) { return clock_ns; }
static void fake_sender(void *self, const float *const *in, int frames) { (void)self; (void)in; (void)frames; }
static void fake_event(void *h, const void *e) { (void)h; (void)e; event_calls++; }
static void fake_process(void *self, float *const *in, float *const *o, uint32_t frames) {
    (void)self; (void)in; (void)o; (void)frames;
}

static void test_dvs_pair_gate(const char *product_path) {
    FILE *product = fopen(product_path, "w");
    assert(product && fputs("JC16\n", product) >= 0 && !fclose(product));
    memset(dvs_requested_modes, 0, sizeof dvs_requested_modes);
    for (unsigned d = 1u; d < 4u; d++) {
        dvs_requested_modes[d] = 3;
        dvs_refresh_deck_bindings("JC16", 1u);
        assert(__atomic_load_n(&dvs_ring.active_mask, __ATOMIC_ACQUIRE) == 0u);
        assert(dvs_deck_modes[d] == 0 && dvs_deck_refusal[d][0]);
        dvs_requested_modes[d] = 0;
    }
    dvs_requested_modes[0] = 3;
    dvs_refresh_deck_bindings("JC16", 1u);
    assert(__atomic_load_n(&dvs_ring.active_mask, __ATOMIC_ACQUIRE) == 1u);
    dvs_requested_modes[0] = 0;
    dvs_refresh_deck_bindings("JC16", 1u);
    product = fopen(product_path, "w");
    assert(product && fputs("JC11\n", product) >= 0 && !fclose(product));
    memset(dvs_requested_modes, 0, sizeof dvs_requested_modes);
    dvs_refresh_deck_bindings("JC11", 4u);
}
/* Engine fills every output and calls its Bluetooth sender inside the callback. */
static uint32_t fake_master(void *host, void *context, int ic, const float *const *in, int oc, float *const *o, int frames) {
    (void)host; (void)context; (void)ic; (void)in;
    for (int ch = 0; ch < oc; ch++)
        for (int i = 0; i < frames; i++) o[ch][i] = 0.4f * wave[(phase + (unsigned)i * (unsigned)(ch + 3)) & (WAVE - 1)];
    hook_bt_send(sender_self, NULL, frames);
    return (uint32_t)oc;
}

/* Everything the hook runs on Engine's audio and render threads for one block. */
static void audio_block(int channels, int frames) {
    rt_copy_bytes = 0;
    rt_copy_max = 0;
    in_audio = 1;
    assert(hook_master_output(NULL, NULL, 0, NULL, channels, out, frames) == (uint32_t)(four_deck_pad_on && channels == 4 ? 8 : channels));
    hook_autogate_process(owner, pair, pair, (uint32_t)frames);
    hook_dub_echo(owner, pair, pair, (uint32_t)frames);
    hook_wash(owner, pair, pair, (uint32_t)frames);
    hook_flanger(owner, pair, pair, (uint32_t)frames);
#if !defined(__aarch64__)
    hook_flanger(&px_effect, pair, (float *const *)2, (uint32_t)frames);
#endif
    hook_cfx_process(cfx_nodes, 2, pair, 2, pair, frames, NULL, NULL);
    hook_cfx_process(cfx_nodes + 1, 2, pair, 2, pair, frames, NULL, NULL);
    assert(hook_ls_stem_read(ls_rt_sas, pair, 2u, 0, (uint32_t)frames) == 1);
    hook_fx_common_chain(owner, pair, pair, (uint32_t)frames);
    hook_fx_turn_off(handler, event); hook_fx_turn_on(handler, event); hook_fx_switch(handler, event);
    hook_fx_change(handler, event); hook_fx_enable(handler, event);
    hook_fx_mix(handler, event); hook_fx_parameter(handler, event);
    hook_playback_nudge(handler, event); hook_playback_tempo(handler, event); hook_time_stretch_jump(handler, event);
#if !defined(__aarch64__)
    assert(sc_jog_wheel_eval_hook(180.0, 1.0) > 1.0);
    assert(sc_jog_motor_off_eval_hook(1.10) > 1.0);
#endif
    hook_ramp_time(handler, event); hook_motor_ramp_time(handler, event);
    hook_sampler_immediate(handler, event); hook_sampler_stop(handler, event); hook_sampler_play(handler, event);
    assert(alsa_writei_recover(&rt_alsa_pcm, out[0], (unsigned long)frames, rt_alsa_writei_ok, NULL, NULL) == frames);
    assert(alsa_writei_recover(&rt_alsa_pcm, out[0], (unsigned long)frames, rt_alsa_writei_epipe, NULL, NULL) == -EPIPE);
    assert(phono_writei_dispatch(&rt_alsa_pcm, rt_phono_pcm, (unsigned long)frames, rt_alsa_writei_ok, NULL, NULL) == frames);
    /* Exercise the same RT DVS tap with two and four active physical pairs.
     * The alternating masks model decks switching independently without any
     * allocation, lock, syscall, or wait on this callback. */
    dvs_ring.tail = dvs_ring.head;
    dvs_ring.active_mask = (rt_dvs_blocks++ & 1u) ? UINT32_C(0xf) : UINT32_C(0x3);
    dvs_ring.packed_aux_mic = 0;
    for (int i = 0; i < frames * 8; i++) rt_dvs_pcm[i] = (int32_t)(0x12340000u + (unsigned)i);
    assert(dvs_rt_capture_tap_and_mute(&dvs_ring, rt_dvs_pcm, (uint32_t)frames,
                                       DVS_ALSA_FMT_S32_LE, 8u, 32u, 48000u) == 1);
    for (int i = 0; i < frames; i++) {
        for (unsigned p = 0u; p < 4u; p++) {
            if (dvs_ring.active_mask & (UINT32_C(1) << p)) {
                assert(rt_dvs_pcm[i * 8 + p * 2] == 0 && rt_dvs_pcm[i * 8 + p * 2 + 1] == 0);
            }
        }
    }
    if (rt_capture_enabled) live_capture_push(rt_capture_pcm, (uint32_t)frames, &rt_capture_info);
    if (trip) usleep(0);
    in_audio = 0;
    assert(rt_copy_bytes <= 65536u);
}

static unsigned long long now_ns(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return (unsigned long long)t.tv_sec * 1000000000ull + (unsigned long long)t.tv_nsec;
}

#if !defined(__aarch64__)
/* #502 round 9: `owner` has a live PX route holding its stock Mix at unity, and another thread's
 * Flanger block holds the selector gate. The control hooks run with the trap armed: they record what
 * they cannot do, give the stock Mix back at a Type change at once, and return; the next block takes
 * the gate, applies what was left and renders. */
enum { RT_CTL_ROUNDS = 400 };
static unsigned rt_ctl_calls, rt_ctl_left, rt_ctl_applied, rt_ctl_restored, rt_ctl_mix_calls;
static void rt_ctl_mix_event(void *h, const void *e) { (void)h; (void)e; rt_ctl_mix_calls++; }
static unsigned long long rt_ctl_worst;
static void *rt_contended_controls(void *unused) {
    (void)unused;
    struct sc_pfx_route *r = &sc_pfx_routes[1];
    void *mix_original = dsp_originals[DSP_MIX];
    dsp_originals[DSP_MIX] = (void *)rt_ctl_mix_event; /* count every stock Mix call */
    for (unsigned round = 0; round < RT_CTL_ROUNDS; ++round) {
        sc_pfx_select(1, SC_PFX_FLANGER);
        assert(sc_pfx_bind(1, owner, &px_effect2));
        __atomic_store_n(&r->native_owner, (void *)owner, __ATOMIC_RELEASE);
        __atomic_store_n(&r->mix_handler, (void *)handler, __ATOMIC_RELEASE);
        __atomic_store_n(&r->mix, sc_pfx_bits(0.5f), __ATOMIC_RELEASE);
        __atomic_store_n(&r->native_override, 1, __ATOMIC_RELEASE);
        __atomic_store_n(&sc_pfx_gate, SC_PFX_AUDIO, __ATOMIC_SEQ_CST); /* another thread's block holds it */
        in_audio = 1;
        unsigned long long start = now_ns();
        hook_fx_mix(handler, event);       /* recorded (the gate is busy), not forwarded */
        hook_fx_parameter(handler, event);
        hook_fx_change(handler, event);    /* the stock Mix goes back now, lock-free; the rest is recorded */
        hook_fx_switch(handler, event); hook_fx_enable(handler, event);
        hook_fx_turn_on(handler, event); hook_fx_turn_off(handler, event);
        unsigned long long elapsed = now_ns() - start;
        in_audio = 0;
        rt_ctl_calls += 7;
        if (elapsed > rt_ctl_worst) rt_ctl_worst = elapsed;
        rt_ctl_left += __atomic_load_n(&sc_pfx_pending, __ATOMIC_SEQ_CST) != 0;
        rt_ctl_restored += !__atomic_load_n(&r->native_override, __ATOMIC_SEQ_CST);
        __atomic_store_n(&sc_pfx_gate, SC_PFX_FREE, __ATOMIC_SEQ_CST); /* that block ends */
        in_audio = 1;
        hook_flanger(&px_effect, pair, (float *const *)2, 225u); /* the next block applies it, then renders */
        in_audio = 0;
        rt_ctl_applied += !__atomic_load_n(&sc_pfx_pending, __ATOMIC_SEQ_CST) &&
                          __atomic_load_n(&r->owner, __ATOMIC_SEQ_CST) == NULL;
    }
    dsp_originals[DSP_MIX] = mix_original;
    return NULL;
}
#endif

int main(int argc, char **argv) {
    trip = argc > 1 && !strcmp(argv[1], "selftest");
    for (int i = 0; i < WAVE; i++) wave[i] = sinf((float)i * 6.2831853f / WAVE);
    for (unsigned i = 0; i < MAX_FRAMES * 8u; i++) rt_capture_pcm[i] = (i & 1u) ? -100000000 : 100000000;
    for (int ch = 0; ch < 8; ch++) out[ch] = buffers[ch];
    for (int slot = 0; slot < DSP_HOOK_COUNT; slot++) dsp_originals[slot] = (void *)fake_event;
    dsp_originals[DSP_AUTOGATE] = dsp_originals[DSP_COMMON] = dsp_originals[DSP_DUB_ECHO] = (void *)fake_process;
    dsp_originals[DSP_WASH] = dsp_originals[DSP_FLANGER] = (void *)fake_process;
    dsp_originals[DSP_MASTER] = (void *)fake_master;
    /* A MemberFunctionHandler bound to `owner` (dsp_bound_owner), and a finite event for every hook. */
    void *bound = owner;
    memcpy(handler + (sizeof(void *) == 8 ? 24 : 0x0c), &bound, sizeof bound);
    const double one = 1.0;
    const float half = 0.5f;
#if defined(__aarch64__)
    memcpy(event + 0x10, &one, sizeof one);
    memcpy(event + 0x18, &half, sizeof half);
    memcpy(event + 0x30, &half, sizeof half);
#else
    memcpy(event + 0x08, &one, sizeof one);
    memcpy(event + 0x20, &half, sizeof half);
#endif
    hook_test_clock = fake_clock;
    bt_send_orig = fake_sender;
    stream_rate = 44100;
    gain_enabled = lim_enabled = 1;
    oeq_pairs = 2; /* #511 Output EQ on Main and Booth, every band turned */
    for (int b = 0; b < SC_OEQ_BANDS; b++) { float g = sc_oeq_db(b == 1 ? -6 : 9); memcpy(&oeq_gain_bits[b], &g, sizeof g); }
    live_tap.on = 1;
    static struct sc_tap4_shm rt_tap4;
    rt_tap4.armed = 1;
    live_tap4 = &rt_tap4;
    hook_test_engine = 1;
    static char product_path[] = "/tmp/enginex-test-rt-product";
    FILE *product = fopen(product_path, "w");
    assert(product && fputs("JC11\n", product) >= 0 && !fclose(product));
    product_code_path = product_path;
    test_dvs_pair_gate(product_path);
    alsa_pcm_record_capture(&rt_capture_handle, "hw:JC11", 48000u, 8u,
                            SC_PHONO_FMT_S32_LE, 32u, 3, 0);
    rt_capture_info = (struct alsa_pcm_info){
        .pcm = &rt_capture_handle, .rate = 48000u, .channels = 8u,
        .frame_bytes = 32u, .format = SC_PHONO_FMT_S32_LE, .is_playback = 0, .access_ok = 1
    };
    rt_capture_enabled = __atomic_load_n(&alsa_capture_pcm, __ATOMIC_ACQUIRE) == (uintptr_t)&rt_capture_handle;
    phono_is_player = 1;
    jog_nudge_curve_mode = SC_JOG_CURVE_CDJ;
    jog_nudge_max_mode = SC_JOG_MAX_150;
    alsa_pcm_record_dac(&rt_alsa_pcm, "hw:0", 96000u, 4u, SC_PHONO_FMT_S32_LE, 32u, 3, 1);
    for (int i = 0; i < MAX_FRAMES * 4; i++)
        rt_phono_pcm[i] = ((int32_t)(0.4f * wave[(unsigned)i & (WAVE - 1)] * 2147483647.5)) | 1;
#if !defined(__aarch64__)
    fx_selector_supported = 1;
    sc_pfx_select(0, SC_PFX_FLANGER);
    assert(sc_pfx_bind(0, &px_owner, &px_effect));
    sc_pfx_control(&px_owner, 0, 1.0f); sc_pfx_control(&px_owner, 1, 1.0f); sc_pfx_control(&px_owner, 2, 0.0f);
    sc_pfx_routes[0].input_a = pair;
    sc_pfx_activate(&sc_pfx_routes[0]);
    /* Unbound/null handlers must not clear an active route's native_override. */
    static unsigned char zero_handler[64];
    hook_fx_switch(zero_handler, event);
    hook_fx_switch(NULL, event);
    assert(__atomic_load_n(&sc_pfx_routes[0].native_override, __ATOMIC_ACQUIRE) == 1);
    sc_pfx_instance_prepare(&sc_pfx_routes[0].dsp); /* the worker's part as well */
#endif
    cfx_value_original = (void *)fake_cfx_value;
    cfx_process_original = (void *)fake_cfx_process;
    cfx_control.node = cfx_nodes; cfx_control.spare = cfx_nodes + 1;
    __atomic_store_n(&cfx_engine_new, 1, __ATOMIC_RELEASE);
    __atomic_store_n(&cfx_render_rate, 48000u, __ATOMIC_RELEASE);
    unsigned cfx_overrides_mix = 0;
    cfx_overrides_mix = cfx_override_line(cfx_overrides_mix, "pioneer_fx_filter=filter");
    cfx_overrides_mix = cfx_override_line(cfx_overrides_mix, "pioneer_fx_echo=dub_echo");
    cfx_overrides_mix = cfx_override_line(cfx_overrides_mix, "pioneer_fx_wash=slip_roll");
    cfx_overrides_mix = cfx_override_line(cfx_overrides_mix, "pioneer_fx_noise=off");

    for (size_t i = 0; i < sizeof engine_builds / sizeof *engine_builds; i++)
        if (!strcmp(engine_builds[i].name, sizeof(void *) == 8 ? "5.4.0-az04" : "5.4.0"))
            build = &engine_builds[i];
    assert(build && build->ls_stem_read_fn);
    ls_stem_read_original = fake_ls_stem_read;
    memset(ls_rt_pb, 0, sizeof ls_rt_pb);
    memset(ls_rt_sas, 0, sizeof ls_rt_sas);
    void *pb_ptr = ls_rt_pb;
    memcpy(ls_rt_sas + build->ls_sas_playback_state_off, &pb_ptr, sizeof pb_ptr);
    const float ls_gains[4] = {0.8f, 0.5f, 0.0f, 1.0f};
    for (unsigned k = 0; k < 4; k++)
        memcpy(ls_rt_sas + build->ls_sas_gain_off[k], &ls_gains[k], sizeof(float));
    struct ls_shm_header ls_hdr = {
        .magic = LS_MAGIC, .version = 1, .num_slots = 4,
        .max_slot_frames = LS_RT_MAX_FRAMES, .sample_rate = 48000,
        .channels = 2, .packed_stems = 4, .generation = 1,
        .active = 1, .total_frames = 1000000
    };
    memcpy(ls_rt_shm_bytes, &ls_hdr, sizeof ls_hdr);
    struct ls_shm_slot *ls_slot0 = (struct ls_shm_slot *)(ls_rt_shm_bytes + 64);
    ls_slot0->seq = 2;
    ls_slot0->generation = 1;
    ls_slot0->start_frame = 0;
    ls_slot0->frame_count = LS_RT_MAX_FRAMES;
    ls_slot0->packed_stems = 4;
    ls_slot0->sample_rate = 48000;
    ls_slot0->channels_flags = 2u | (1u << 16);
    ls_hook_decks[0].sas = ls_rt_sas;
    ls_hook_decks[0].slots[0].shm = (const struct ls_shm_region *)ls_rt_shm_bytes;
    ls_hook_decks[0].slots[0].bytes = sizeof ls_rt_shm_bytes;
    ls_hook_decks[0].published_slot = 1;

    static const int sizes[] = {64, 225, 256, MAX_FRAMES};
    enum { SIZES = sizeof sizes / sizeof *sizes, LAYOUTS = 3, BLOCKS = 700, PASSES = 4 };
    static unsigned long long best[SIZES][LAYOUTS][BLOCKS];
    unsigned misses = 0, blocks = 0, bt_rates_seen = 0;
    unsigned long long worst = 0, worst_budget = 1;
    event_calls = 0;
    /* Pass 0 makes the state resident, as Engine's locked memory is on a deck; the others are timed. */
    memset(&tg, 0, sizeof tg);
    memset(tg_player_smooth, 0, sizeof tg_player_smooth);
    tg.installed = 1;
    tg.player_mode = 1;
    __atomic_store_n(&tg_level, 0, __ATOMIC_RELAXED);
    for (int pass = 0; pass < PASSES; pass++)
        for (unsigned n = 0; n < SIZES; n++)
            for (int layout = 0; layout < LAYOUTS; layout++) { /* a player, a player in the four-deck layout, eight outputs */
                int frames = sizes[n], channels = layout == 2 ? 8 : 4;
                four_deck_pad_on = layout == 1;
                unsigned long long budget = (unsigned long long)frames * 1000000000ull / 96000ull;
                for (unsigned block = 0; block < BLOCKS; block++) { /* over 1 s at 48 kHz: the Bluetooth rate is measured */
                    static const float tg_gains[] = {0.5f, 0.8f, 1.2f, 1.0f};
                    uint32_t tg_bits;
                    memcpy(&tg_bits, &tg_gains[(block >> 5) & 3u], sizeof tg_bits);
                    __atomic_store_n(&tg_player_target_bits[block & 3u], tg_bits, __ATOMIC_RELAXED);
                    __atomic_store_n(&tg_level, (block & 1u) ? 0 : SC_TG_OFF, __ATOMIC_RELAXED);
                    __atomic_store_n(&pfx_time_ms, block / 48 % 2 ? 10u : 0u, __ATOMIC_RELEASE);
                    __atomic_store_n(&phono_mode[0], (int)((block / 32) % SC_PHONO_MODE_COUNT), __ATOMIC_RELAXED);
                    __atomic_store_n(&phono_mode[1], (int)(((block / 64) + 2u) % SC_PHONO_MODE_COUNT), __ATOMIC_RELAXED);
                    static const unsigned rates[] = {44100, 16000, 32000};
                    unsigned rate = rates[block / 64 % 3];
                    __atomic_store_n(&stream_rate, rate, __ATOMIC_RELAXED);
                    __atomic_add_fetch(&bt_encodes, 1, __ATOMIC_RELEASE); /* the speaker's encoder ran */
                    clock_ns += (unsigned long long)frames * 1000000000ull / 48000ull;
                    phase += (unsigned)frames;
                    /* Engine's thread turns the knob; the worker clears handed-back banks. */
                    /* and switches its Sweep FX button; Color FX Button = Per Sweep FX half the time (pioneer_fx_<type>=) */
                    static const int cfx_styles[] = {SC_PFX_FILTER, SC_PFX_DUB_ECHO, SC_PFX_SPACE, SC_PFX_FLANGER,
                                                     SC_PFX_CRUSH, SC_PFX_ECHO, SC_PFX_NOISE, SC_PFX_PITCH,
                                                     SC_PFX_REVERB, SC_PFX_SWEEP, SC_PFX_GATE_COMP, SC_PFX_AUTO_TUNE, SC_PFX_LOW_CUT_ECHO, SC_PFX_MOBIUS_SAW};
                    static const unsigned cfx_rates[] = {48000u, 96000u, 44100u};
                    cfx_control_type("Filter");
                    hook_cfx_value(&cfx_control, block / 16 % 3 ? 0.95f : 0.5f);
                    __atomic_store_n(&cfx_style, cfx_styles[block / 32 % (sizeof cfx_styles / sizeof *cfx_styles)], __ATOMIC_RELAXED);
                    __atomic_store_n(&cfx_overrides, block / 256 % 2 ? cfx_overrides_mix : 0u, __ATOMIC_RELAXED);
                    __atomic_store_n(&cfx_slot, CFX_SLOT_ALL, __ATOMIC_RELAXED);
                    __atomic_store_n(&cfx_render_rate, cfx_rates[block / 64 % (sizeof cfx_rates / sizeof *cfx_rates)], __ATOMIC_RELAXED);
                    sc_pfx_instance_prepare(&cfx_channels[0].dsp);
                    cfx_new_service(1, __atomic_load_n(&cfx_style, __ATOMIC_RELAXED), CFX_SLOT_ALL, 0);
                    unsigned long long start = now_ns();
                    audio_block(channels, frames);
                    unsigned long long elapsed = now_ns() - start, *least = &best[n][layout][block];
                    if (bt_rate == rate) bt_rates_seen |= 1u << (block / 64 % 3);
                    if (cfx_channels[0].dsp.wet > cfx_peak) cfx_peak = cfx_channels[0].dsp.wet;
                    if (cfxn[0].g > cfx_peak) cfx_peak = cfxn[0].g;
                    if (pass && (pass == 1 || elapsed < *least)) *least = elapsed;
                    if (pass < PASSES - 1) continue;
                    blocks++;
                    if (*least > budget) misses++;
                    if (*least * worst_budget > worst * budget) { worst = *least; worst_budget = budget; }
                }
            }
    assert(bt_render == 48000 && bt_idle < BT_IDLE && bt_rates_seen == 7); /* all three Bluetooth paths ran */
    assert(event_calls == (unsigned)(PASSES * SIZES * LAYOUTS * BLOCKS * 15));
#if !defined(__aarch64__)
    assert(sc_pfx_routes[0].dsp.mode == SC_PFX_FLANGER && sc_pfx_routes[0].dsp.wet > 0.99f); /* and so did the Jet Flanger */
    {
        pthread_attr_t attr;
        pthread_t ctl;
        struct sched_param sp = { .sched_priority = 49 };
        int fifo = !pthread_attr_init(&attr) && !pthread_attr_setinheritsched(&attr, PTHREAD_EXPLICIT_SCHED) &&
                   !pthread_attr_setschedpolicy(&attr, SCHED_FIFO) && !pthread_attr_setschedparam(&attr, &sp) &&
                   !pthread_create(&ctl, &attr, rt_contended_controls, NULL);
        if (!fifo) assert(!pthread_create(&ctl, NULL, rt_contended_controls, NULL));
        assert(!pthread_join(ctl, NULL));
        pthread_attr_destroy(&attr);
        assert(rt_ctl_left == RT_CTL_ROUNDS && rt_ctl_restored == RT_CTL_ROUNDS && rt_ctl_applied == RT_CTL_ROUNDS);
        assert(rt_ctl_mix_calls == RT_CTL_ROUNDS); /* one stock Mix call per round: the give-back at the Type change */
        printf("rt-callback contended control hooks: thread=%s rounds=%u calls=%u left_for_next_block=%u stock_mix_back_at_type=%u "
               "applied_by_next_block=%u stock_mix_calls=%u worst_ns=%llu banned=%u %s\n", fifo ? "SCHED_FIFO-49" : "default(no privilege)",
               (unsigned)RT_CTL_ROUNDS, rt_ctl_calls, rt_ctl_left, rt_ctl_restored, rt_ctl_applied, rt_ctl_mix_calls, rt_ctl_worst, banned, banned_name);
    }
#endif
    assert(cfx_peak > 0.85f); /* and a channel knob's Color FX */
    assert(tg_player_smooth[0].init == 1);
    tg.installed = 0;
    tg.player_mode = 0;
    __atomic_store_n(&tg_level, SC_TG_OFF, __ATOMIC_RELAXED);
    /* A Color FX render-rate change (round-2 review, P2): the banks are emptied in steps of SC_PFX_CLEAR_BUDGET floats per callback while
     * the wet path is silent, so no block of a rate sequence 96 -> 44.1 -> 48 -> 96 -> 0 kHz does more than the usual work (a one-shot
     * clear wrote 786 KB in one block). Same rules as above: nothing banned in the callback, every block inside its budget (least of
     * three passes), and the banks do take the last rate. test_color_fx_work.c counts the bytes. */
    {
        enum { RC_FRAMES = 225, RC_BLOCKS = 1800, RC_PASSES = 3 };
        static const unsigned rc_rates[] = {96000, 44100, 48000, 96000, 0};
        static unsigned long long rc_best[RC_BLOCKS];
        unsigned long long rc_budget = (unsigned long long)RC_FRAMES * 1000000000ull / 96000ull, rc_worst = 0;
        unsigned rc_misses = 0;
        const int saved_engine = __atomic_load_n(&cfx_engine_new, __ATOMIC_ACQUIRE);

        /* Round-2 coverage runs with the classic engine. The merged lane also exercises the new
         * engine above, so this stage must keep its original classic-bank assertions. */
        __atomic_store_n(&cfx_engine_new, 0, __ATOMIC_RELEASE);
        for (int pass = 0; pass < RC_PASSES; pass++) {
            memset(cfxn, 0, sizeof cfxn);
            memset(&cfx_channels[0].dsp, 0, sizeof cfx_channels[0].dsp);
            __atomic_store_n(&cfx_style, SC_PFX_SPACE, __ATOMIC_RELAXED);
            __atomic_store_n(&cfx_overrides, 0u, __ATOMIC_RELAXED);
            __atomic_store_n(&cfx_slot, CFX_SLOT_ALL, __ATOMIC_RELAXED);
            cfx_channels[0].dsp_post = 0;
            cfx_channels[0].dsp_time = 0.5f;
            cfx_control_type("Filter");
            hook_cfx_value(&cfx_control, 0.95f);
            for (unsigned block = 0; block < RC_BLOCKS; block++) {
                __atomic_store_n(&cfx_render_rate, rc_rates[block / 360 % 5], __ATOMIC_RELAXED);
                for (int ch = 0; ch < 2; ch++)
                    for (int i = 0; i < RC_FRAMES; i++) buffers[ch][i] = 0.3f * wave[(phase + (unsigned)i * (unsigned)(ch + 3)) & (WAVE - 1)];
                phase += RC_FRAMES;
                sc_pfx_instance_prepare(&cfx_channels[0].dsp);
                unsigned long long start = now_ns();
                rt_copy_bytes = 0;
                rt_copy_max = 0;
                in_audio = 1;
                hook_cfx_process(cfx_nodes, 2, pair, 2, pair, RC_FRAMES, NULL, NULL);
                hook_cfx_process(cfx_nodes + 1, 2, pair, 2, pair, RC_FRAMES, NULL, NULL); /* Space plays after the fader */
                in_audio = 0;
                assert(rt_copy_bytes <= 65536u);
                unsigned long long elapsed = now_ns() - start;
                if (!pass || elapsed < rc_best[block]) rc_best[block] = elapsed;
            }
        }
        for (unsigned block = 0; block < RC_BLOCKS; block++) {
            if (rc_best[block] > rc_budget) rc_misses++;
            if (rc_best[block] > rc_worst) rc_worst = rc_best[block];
        }
        assert(rc_misses == 0);
        assert(cfx_channels[0].dsp.current && cfx_channels[0].dsp.mode == SC_PFX_SPACE && cfx_channels[0].dsp.wet > 0.5f); /* it really played */
        assert(cfx_channels[0].dsp.rate == 0 && cfx_channels[0].dsp.rate_use == 0 && cfx_channels[0].dsp.duck == 0.0f);
        printf("rt-callback classic Color FX rate changes: blocks=%u misses=%u worst_ns=%llu of budget_ns=%llu\n", (unsigned)RC_BLOCKS, rc_misses, rc_worst, rc_budget);
        misses += rc_misses;

        /* New-engine coverage uses the same rate sequence and bulk-copy guard. The worker prepares
         * each requested bank off the audio thread, while the callback only fades between banks. */
        __atomic_store_n(&cfx_engine_new, 1, __ATOMIC_RELEASE);
        rc_misses = 0;
        rc_worst = 0;
        memset(cfxn, 0, sizeof cfxn);
        memset(&cfx_channels[0].dsp, 0, sizeof cfx_channels[0].dsp);
        __atomic_store_n(&cfx_style, SC_PFX_SPACE, __ATOMIC_RELAXED);
        __atomic_store_n(&cfx_overrides, 0u, __ATOMIC_RELAXED);
        __atomic_store_n(&cfx_slot, CFX_SLOT_ALL, __ATOMIC_RELAXED);
        cfx_control_type("Filter");
        hook_cfx_value(&cfx_control, 0.95f);
        for (int pass = 0; pass < RC_PASSES; pass++) {
            memset(cfxn, 0, sizeof cfxn);
            memset(&cfx_channels[0].dsp, 0, sizeof cfx_channels[0].dsp);
            hook_cfx_value(&cfx_control, 0.95f);
            for (unsigned block = 0; block < RC_BLOCKS; block++) {
                const unsigned rate = block < 360 ? 0u : (block < 720 ? 48000u : (block < 1080 ? 96000u : 44100u));
                __atomic_store_n(&cfx_render_rate, rate, __ATOMIC_RELAXED);
                cfx_new_service(1, SC_PFX_SPACE, CFX_SLOT_ALL, 0);
                for (int ch = 0; ch < 2; ch++)
                    for (int i = 0; i < RC_FRAMES; i++) buffers[ch][i] = 0.3f * wave[(phase + (unsigned)i * (unsigned)(ch + 3)) & (WAVE - 1)];
                phase += RC_FRAMES;
                unsigned long long start = now_ns();
                rt_copy_bytes = 0;
                rt_copy_max = 0;
                in_audio = 1;
                hook_cfx_process(cfx_nodes, 2, pair, 2, pair, RC_FRAMES, NULL, NULL);
                hook_cfx_process(cfx_nodes + 1, 2, pair, 2, pair, RC_FRAMES, NULL, NULL);
                in_audio = 0;
                assert(rt_copy_bytes <= 65536u);
                unsigned long long elapsed = now_ns() - start;
                if (!pass || elapsed < rc_best[block]) rc_best[block] = elapsed;
            }
        }
        for (unsigned block = 0; block < RC_BLOCKS; block++) {
            if (rc_best[block] > rc_budget) rc_misses++;
            if (rc_best[block] > rc_worst) rc_worst = rc_best[block];
        }
        assert(rc_misses == 0);
        assert(cfxn[0].live && cfxn[0].bank[cfxn[0].live - 1].effect == CFX_SPACE);
        assert(cfxn[0].bank[cfxn[0].live - 1].rate == 44100u);
        assert(!cfx_channels[0].dsp.current);
        printf("rt-callback new Color FX rate changes: blocks=%u misses=%u worst_ns=%llu of budget_ns=%llu\n", (unsigned)RC_BLOCKS, rc_misses, rc_worst, rc_budget);
        misses += rc_misses;
        __atomic_store_n(&cfx_engine_new, saved_engine, __ATOMIC_RELEASE);
    }
    alsa_pcm_forget_capture(&rt_capture_handle);
    unlink(product_path);
    printf("rt-callback blocks=%u misses=%u worst_ns=%llu of budget_ns=%llu banned=%u %s\n", blocks, misses, worst, worst_budget, banned, banned_name);
    if (trip) return banned && !strcmp(banned_name, "usleep") ? EXIT_SUCCESS : EXIT_FAILURE;
    return banned || misses ? EXIT_FAILURE : EXIT_SUCCESS;
}
