/* #493 / #511 in the hook: the Mic FX on the mixer's input buffers and the Output EQ on the master pairs.
 *   gcc -std=gnu11 -O2 -Wall -Wextra tools/ui-mod/test_mic_fx_hook.c -ldl -lpthread -lm -o /tmp/t && /tmp/t
 *   arm-linux-gnueabihf-gcc ... && ./t <5.4.0-sclive4 Engine>   (armhf also runs the installed site against the real Engine) */
#define ENGINE_UI_HOOK_TEST
int hook_test_engine;
#include "engine_ui_hook.c"
#include <assert.h>
#include <math.h>

#define N 225
static float samples[0x52][N], heard[4][N];
static int native_calls, aux_seen;
static float *stock_io[0x52];

static void native(void *mixer, void *buffers) {
    float **io = buffers;
    (void)mixer;
    native_calls++;
    for (int i = 0; i < 4; i++) memcpy(heard[i], io[0x2c + i], sizeof heard[i]);
    for (unsigned i = 0; i < 0x50; i++) if (i < 0x2c || i > 0x2f) assert(io[i] == stock_io[i]); /* nothing but the two microphones */
}
static void settings(const char *text) {
    static char path[] = "/tmp/enginex-test-micfx-conf";
    static long stamp = 1700000000;
    FILE *f = fopen(path, "w");
    assert(f && fputs(text, f) >= 0 && !fclose(f));
    struct timespec t[2] = {{stamp, 0}, {stamp, 0}};
    stamp += 5;
    assert(!utimensat(AT_FDCWD, path, t, 0));
    four_deck_settings = path;
    lim_poll_once();
}
static void board(const char *code) {
    static char path[] = "/tmp/enginex-test-micfx-board";
    FILE *f = fopen(path, "w");
    assert(f && fputs(code, f) >= 0 && !fclose(f));
    product_code_path = path;
}
static float **block(float level1, float level2) {
    static float *io[0x54];
    for (unsigned i = 0; i < 0x50; i++) {
        io[i] = samples[i];
        for (unsigned j = 0; j < N; j++) samples[i][j] = i == 0x2c || i == 0x2d ? level1 : i == 0x2e || i == 0x2f ? level2 : (float)i;
    }
    *(unsigned *)((char *)io + 0x140) = N;
    memcpy(stock_io, io, sizeof stock_io);
    return io;
}
static void run(float level1, float level2) {
    float **io = block(level1, level2), *saved[0x50];
    memcpy(saved, io, sizeof saved);
    int before = native_calls;
    mic_fx_process(NULL, io);
    assert(native_calls == before + 1 && !memcmp(saved, io, sizeof saved)); /* Engine runs once and gets its pointers back */
    for (unsigned j = 0; j < N; j++) assert(samples[0x2c][j] == level1 && samples[0x2e][j] == level2); /* the capture is only read */
}
static float loudest(int side) {
    float m = 0;
    for (int j = 0; j < N; j++) m = fmaxf(m, fabsf(heard[side][j]));
    return m;
}

static void test_mic(void) {
    static char bpm[] = "/tmp/enginex-test-micfx-bpm";
    FILE *f = fopen(bpm, "w");
    assert(f && fputs("150.00\n", f) >= 0 && !fclose(f));
    mic_fx_tempo_path = bpm;
    cfx_render_rate = 48000;
    aux_input_select = 0;
    /* not this board: the setting does nothing and takes no memory */
    micfx_next = NULL;
    settings("mic_fx=echo\n");
    assert(mfx_type == SC_MFX_OFF && !mfx_memory);
    micfx_next = native;
    settings("lang=en\n");
    assert(!mfx_memory);
    run(0.25f, 0.5f);
    assert(heard[0][0] == 0.25f && heard[2][0] == 0.5f);
    /* echo on the lead deck's beat: 1/2 beat at 150 BPM = 0.2 s, and only then */
    settings("mic_fx=echo\nmic_fx_amount=100\nmic_fx_beats=0.5\n");
    float sec;
    memcpy(&sec, &mfx_seconds_bits, sizeof sec);
    assert(mfx_type == SC_MFX_ECHO && mfx_memory && fabsf(sec - 0.2f) < 1e-5f && lim_poll_timeout(1) <= 250);
    for (int b = 0; b < 48000 / N; b++) run(0, 0);
    run(0.5f, 0);
    assert(heard[0][0] == 0.5f && heard[1][N - 1] == 0.5f);
    int first = -1;
    for (int b = 1; b < 60; b++) { run(0, 0); if (first < 0 && loudest(0) > 0.2f) first = b; assert(loudest(2) == 0); }
    assert(first == 9600 / N);
    /* the second microphone has its own; it is left alone while its input is AUX, or is being switched */
    for (int sel = 0; sel >= -2; sel = sel == 0 ? 1 : sel == 1 ? -2 : -3) {
        aux_input_select = sel;
        for (int b = 0; b < 3 * 48000 / N; b++) run(0, 0);
        run(0, 0.5f);
        float later = 0;
        for (int b = 0; b < 60; b++) { run(0, 0); later = fmaxf(later, loudest(2)); }
        assert(sel ? later == 0 : later > 0.2f);
        aux_seen++;
    }
    aux_input_select = 0;
    /* a block we have no room for, and a rate not measured yet: Engine's own buffers */
    float **io = block(0.25f, 0.5f);
    *(unsigned *)((char *)io + 0x140) = MFX_FRAMES + 1;
    void (*real)(void *, void *) = micfx_next;
    mic_fx_process(NULL, (*(unsigned *)((char *)io + 0x140) = N, cfx_render_rate = 0, io));
    assert(heard[0][0] == 0.25f && heard[2][0] == 0.5f && micfx_next == real);
    cfx_render_rate = 48000;
    /* reverb, then off: a tail, then nothing of ours is left in the way */
    settings("mic_fx=reverb\nmic_fx_amount=70\n");
    for (int b = 0; b < 48000 / N; b++) run(0.3f, 0);
    settings("mic_fx=off\n");
    run(0, 0);
    assert(loudest(0) > 0.001f);
    for (int b = 0; b < 20 * 48000 / N; b++) run(0, 0);
    run(0.25f, 0.5f);
    for (int j = 0; j < N; j++) assert(heard[0][j] == 0.25f && heard[2][j] == 0.5f);
    assert(mfx[0].type == SC_MFX_OFF && !mfx_clear[0]);
    puts("Mic FX: Engine called once with its own pointers back, capture read-only, echo on the beat, AUX left alone, off = untouched: PASS");
}

static float master_in = 0.25f;
static uint32_t fake_master(void *h, void *c, int ni, const float *const *in, int no, float *const *out, int frames) {
    (void)h; (void)c; (void)ni; (void)in;
    for (int ch = 0; ch < no; ch++) for (int i = 0; i < frames; i++) out[ch][i] = master_in;
    return (uint32_t)no;
}
static float master_dc(int channels, int ch, int blocks) { /* a constant signal is all Low band */
    static float buf[8][N];
    float *out[8];
    for (int i = 0; i < 8; i++) out[i] = buf[i];
    for (int b = 0; b < blocks; b++) hook_master_output(NULL, NULL, 0, NULL, channels, out, N);
    return buf[ch][N - 1];
}
static void test_eq(void) {
    dsp_originals[DSP_MASTER] = (void *)fake_master;
    master_rate = 96000;
    board("JC11\n");
    settings("lang=en\n");
    for (int ch = 0; ch < 8; ch++) assert(master_dc(8, ch, 3) == master_in);
    settings("output_eq=1\noutput_eq_low=6\n"); /* Main only, then Booth as well; headphones and Zone never */
    assert(fabsf(master_dc(8, 0, 900) / master_in - 1.9953f) < 0.01f && master_dc(8, 2, 1) == master_in && master_dc(8, 4, 1) == master_in);
    settings("output_eq=1\noutput_eq_low=6\noutput_eq_booth=1\n");
    assert(fabsf(master_dc(8, 3, 900) / master_in - 1.9953f) < 0.01f && master_dc(8, 4, 1) == master_in && master_dc(8, 7, 1) == master_in);
    master_in = 0.9f; /* a boost ends in the limiter even with the soft clipper switched off; other pairs stay exact */
    assert(master_dc(8, 0, 900) <= SC_LIM_CEIL && master_dc(8, 4, 1) == 0.9f && !lim_enabled);
    settings("output_eq=0\noutput_eq_low=6\noutput_eq_booth=1\n");
    master_dc(8, 0, 2000);
    assert(master_dc(8, 0, 1) == 0.9f && !master_oeq[0].running); /* off: not run, bit-exact */
    board("JP07\n"); /* a player feeds a mixer: no Output EQ, whatever the file says */
    settings("output_eq=1\noutput_eq_low=6\n");
    assert(!oeq_pairs && master_dc(4, 0, 5) == 0.9f);
    puts("Output EQ: Main or Main+Booth only, boost held by the limiter, off = bit-exact, never on a player: PASS");
}

#if defined(__arm__)
static void test_site(const char *engine) { /* the real SC LIVE Engine's mixer site */
    FILE *f = fopen(engine, "rb");
    assert(f && !fseek(f, 0, SEEK_END));
    long size = ftell(f);
    rewind(f);
    size_t page = (size_t)sysconf(_SC_PAGESIZE), room = 0xd74000;
    assert((long)room < size);
    char *image = mmap(NULL, room, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    assert(image != MAP_FAILED && fread(image, 1, room, f) == room && !fclose(f));
    const struct engine_build *saved = build;
    static struct engine_build sclive;
    for (unsigned i = 0; i < sizeof engine_builds / sizeof *engine_builds; i++) if (!strcmp(engine_builds[i].name, "5.4.0-sclive4")) sclive = engine_builds[i];
    build = &sclive;
    assert(!memcmp(image + 0xd7334c, "\xf4\x42\x6d\xe1\xf8\x60\xcd\xe1", 8));
    assert(!memcmp(image + 0xd733bc, "\xb0\x30\x96\xe5", 4) && !memcmp(image + 0xd73418, "\xb8\x30\x96\xe5", 4)); /* ldr r3,[r6,#0xb0] Mic 1, [r6,#0xb8] Mic 2 */
    char stock[8];
    memcpy(stock, image + 0xd7334c, sizeof stock);
    uintptr_t at = (uintptr_t)image + 0xd7334c;
    /* aux: the AUX input feature already has the site; alone: the site is patched here */
    const struct { const char *code; int aux, alone, next; } want[] = {{"JP20\n", 0, 1, 1}, {"JP21\n", 0, 1, 1}, {"JP21\n", 1, 0, 1}, {"JC11S\n", 0, 0, 0}, {"JP11S\n", 0, 0, 0}, {"NH08S\n", 0, 0, 0}};
    for (unsigned i = 0; i < sizeof want / sizeof *want; i++) {
        board(want[i].code);
        aux_ready = want[i].aux;
        aux_process_jump[1] = want[i].aux ? (uint32_t)(uintptr_t)sclive_aux_process : 0;
        prepare_mic_fx((uintptr_t)image, page);
        assert(!!micfx_next == want[i].next);
        const uint32_t jump[2] = {0xe51ff004, (uint32_t)(uintptr_t)mic_fx_process};
        assert(!memcmp((void *)at, want[i].alone ? (const void *)jump : stock, 8));
        assert(!mprotect((void *)(at - at % page), page, PROT_READ | PROT_WRITE));
        memcpy((void *)at, stock, sizeof stock);
        if (want[i].aux) assert(micfx_next == sclive_aux_process && aux_process_jump[1] == (uint32_t)(uintptr_t)mic_fx_process);
    }
    image[0xd7334c] ^= 1; /* another Engine: never installed */
    board("JP20\n");
    aux_ready = 0;
    prepare_mic_fx((uintptr_t)image, page);
    assert(!micfx_next && (unsigned char)image[0xd7334c] == ((unsigned char)stock[0] ^ 1));
    build = saved;
    puts("Mic FX site: SC LIVE 2 and 4 only, in front of the AUX routing where that is on, refused on other code: PASS");
}
#endif

int main(int argc, char **argv) {
    hook_test_engine = 1;
    test_mic();
    test_eq();
#if defined(__arm__)
    if (argc > 1) test_site(argv[1]);
    else puts("no Engine given: site test skipped");
#else
    (void)argc; (void)argv;
#endif
    return 0;
}
