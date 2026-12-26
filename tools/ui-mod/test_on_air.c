/* On Air Mode: the platter takes the deck's colour at a fifth of the channel fader's way (#585; install_on_air in engine_ui_hook.c).
 *
 * In the stock 5.4.0 Engines: the number is where the table says, one instruction reads it and nothing else does, and the hook changes those bytes and no others.
 * When the platter changes its colour is looked at in the real Engine, tools/az01-packer/dvs-onair-check.py.
 *
 *   gcc -std=gnu11 -O2 -Wall -Wextra -Werror tools/ui-mod/test_on_air.c -ldl -lpthread -lm -o t && ./t <engine-5.4.0-az04>
 *   arm-linux-gnueabihf-gcc -std=gnu11 -O2 -Wall -Wextra -Werror -mthumb -march=armv7-a -mfpu=neon -mfloat-abi=hard \
 *       tools/ui-mod/test_on_air.c -ldl -lpthread -lm -o t && ./t <engine-5.4.0-gen1> <engine-5.4.0-sclive4> */
#define _GNU_SOURCE
#define ENGINE_UI_HOOK_TEST
int hook_test_engine = 1;
#include "engine_ui_hook.c"
#include <assert.h>
#include <sys/mman.h>
#include "test_engine_image.h"

/* What Engine makes of steps 24, 25 and 51, 52 of the fader's 127 (measured in the real Engine of PRIME 4 and PRIME 4 G2; 25 is a fifth of the way, the official light comes at 52).
 * An X1800 or X1850 tells a player its level, behind its own curve and the crossfader, in hundredths and cut off: 0.01 is the first thing that is not silence. */
static const float step24 = 0.00734f, step25 = 0.00848f, step51 = 0.09894f, step52 = 0.10485f, mixers_first = 0.01f;

static char conf[] = "/tmp/on-air-XXXXXX";
static uintptr_t base;
static const struct engine_build *b;

static float limit(void) { /* what Engine compares the channel's level with */
    const uint32_t *p = (const uint32_t *)(base + b->on_air_at);
    uint32_t v = p[0];
    float f;
#if defined(__aarch64__)
    assert((p[0] & 0xffe0001fu) == 0x52800000u && (p[1] & 0xffe0001fu) == 0x72a00000u); /* mov w0, #low; movk w0, #high, lsl #16 */
    v = ((p[0] >> 5) & 0xffffu) | ((p[1] >> 5) & 0xffffu) << 16;
#endif
    memcpy(&f, &v, sizeof f);
    return f;
}

static int readers(void) {
#if defined(__aarch64__)
    return 1; /* the number is in the instructions themselves */
#else
    int n = 0;
    for (uintptr_t at = base + b->on_air_at - 4096; at < base + b->on_air_at; at += 4) {
        const uint32_t w = *(const uint32_t *)at;
        n += (w & 0x0f3f0e00u) == 0x0d1f0a00u && (w & 0x00800000u) && at + 8 + (w & 255u) * 4 == base + b->on_air_at; /* vldr, [pc, #n] */
        n += (w & 0x0f7f0000u) == 0x051f0000u && (w & 0x00800000u) && at + 8 + (w & 4095u) == base + b->on_air_at;     /* ldr, [pc, #n] */
    }
    return n;
#endif
}

static void check(const char *path) {
    base = load_engine(path, &b);
    const size_t page = (size_t)getpagesize();
    const Ehdr *eh = (const Ehdr *)base;
    const Phdr *ph = (const Phdr *)(base + eh->e_phoff);
    size_t size = 0;
    for (int i = 0; i < eh->e_phnum; i++) if (ph[i].p_type == PT_LOAD && (ph[i].p_flags & PF_X)) size = ph[i].p_vaddr + ph[i].p_filesz;
    assert(size > b->on_air_at + 8u);
    char *was = malloc(size);
    assert(was);
    memcpy(was, (const void *)base, size);
    assert(limit() == 0.1f && readers() == 1);
    assert(step51 < limit() && step52 >= limit()); /* official: 41 % of the way */

    select_build(b);
    FILE *f = fopen(conf, "w"); assert(f); fputs("on-air\n", f); fclose(f);
    hf_path = conf; hf_reload();
    install_on_air(base, page);
    assert(!memcmp(was, (const void *)base, size)); /* switched off: as stock */

    unlink(conf); hf_reload();
    uint32_t *number = (uint32_t *)(base + b->on_air_at), kept = *number; /* another program than the one that was looked at: left alone */
    assert(!mprotect((void *)((uintptr_t)number & ~(page - 1)), 2 * page, PROT_READ | PROT_WRITE));
    *number ^= 0x20u;
    install_on_air(base, page);
    assert(*number == (kept ^ 0x20u));
    assert(!mprotect((void *)((uintptr_t)number & ~(page - 1)), 2 * page, PROT_READ | PROT_WRITE));
    *number = kept;

    install_on_air(base, page);
    if (!(step24 < limit() && step25 >= limit())) { fprintf(stderr, "FAIL %s: the platter changes its colour at a level of %g, not at a fifth of the fader's way\n", b->name, limit()); exit(1); }
    assert(mixers_first >= limit() && limit() > 0); /* a closed fader stays grey */
    size_t changed = 0;
    for (size_t i = 0; i < size; i++) if (was[i] != ((const char *)base)[i]) { assert(i >= b->on_air_at && i < b->on_air_at + (sizeof(void *) == 8 ? 8u : 4u)); changed++; }
    assert(changed);
    free(was);
    printf("PASS %s: colour from %g on, was 0.1; %zu bytes changed\n", b->name, limit(), changed);
}

int main(int argc, char **argv) {
    assert(argc > 1);
    int fd = mkstemp(conf);
    assert(fd >= 0);
    close(fd);
    for (int i = 1; i < argc; i++) check(argv[i]);
    unlink(conf);
    return 0;
}
