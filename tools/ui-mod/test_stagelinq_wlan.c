// Build host, native armhf (or qemu-arm); reads the real stock SC LIVE 4 Engine.
// arm-linux-gnueabihf-gcc -O2 -Wall -Wextra -o test_stagelinq_wlan test_stagelinq_wlan.c -ldl -lpthread
// ./test_stagelinq_wlan <5.4.0-sclive4 Engine>
//
// The SC LIVE 4 has no wired port: its only network is wlan0. Engine's StageLinQ
// beacon sender (airNetworkDiscoverer::Sender) and its twin address filter skip every
// interface named "wl*" and keep only Ethernet and loopback, so the deck announces
// nothing over WLAN. stagelinq-wlan lets "wl*" through the same accept path loopback takes.
#define ENGINE_UI_HOOK_TEST
int hook_test_engine;
#include "engine_ui_hook.c"
#include <assert.h>
#if !defined(__arm__)
#error armhf test required
#endif

static uint32_t word_at(const uchar *image, uint32_t at) {
    uint32_t w;
    memcpy(&w, image + at, 4);
    return w;
}

// A32 B<cond> target, or 0 for anything that is not a branch with that condition.
static uint32_t branch_target(uint32_t w, uint32_t at, unsigned cond) {
    if (w >> 28 != cond || (w >> 24 & 0xf) != 0xa) return 0;
    int32_t imm = (int32_t)(w << 8) >> 6;
    return at + 8 + (uint32_t)imm;
}

int main(int argc, char **argv) {
    assert(argc == 2);
    FILE *f = fopen(argv[1], "rb"); assert(f);
    assert(!fseek(f, 0, SEEK_END)); size_t size = (size_t)ftell(f); rewind(f);
    size_t page = (size_t)sysconf(_SC_PAGESIZE), len = (size + page - 1) / page * page;
    uchar *image = mmap(NULL, len, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    assert(image != MAP_FAILED && fread(image, 1, size, f) == size); fclose(f);
    ElfW(Ehdr) *h = (void *)image;
    struct dl_phdr_info info = {.dlpi_addr = (uintptr_t)image,
        .dlpi_phdr = (void *)(image + h->e_phoff), .dlpi_phnum = h->e_phnum};
    uintptr_t found = 0; engine_base(&info, sizeof info, &found);
    assert(found == (uintptr_t)image && !strcmp(build->name, "5.4.0-sclive4"));

    // "wl" is the literal both filters compare the interface name with.
    assert(!memcmp(image + 0x20d91e0, "wl", 3));
    unsigned sites = 0;
    for (unsigned i = 0; i < build->edit_count; i++) {
        const struct engine_edit *e = &build->edits[i];
        if (e->group != EDIT_STAGELINQ_WLAN) continue;
        sites++;
        assert(e->feature == HF_STAGELINQ_WLAN && e->size == 4);
        assert(edit_state((uintptr_t)image, e) == 1);
        uint32_t stock = word_at(image, e->offset), patched;
        memcpy(&patched, e->replacement, 4);
        // Stock: "name starts with wl" (r5 != 0) skips to the next interface.
        assert(word_at(image, e->offset - 4) == 0xe3550000); // cmp r5, #0
        uint32_t skip = branch_target(stock, e->offset, 0x1); // bne
        assert(skip);
        // Four instructions on, loopback (type 1) is accepted: beq <accept>.
        assert(word_at(image, e->offset + 0xc) == 0xe3500001); // cmp r0, #1
        uint32_t accept = branch_target(word_at(image, e->offset + 0x10), e->offset + 0x10, 0x0);
        assert(accept && accept != skip);
        // Patched: "wl" goes where loopback goes, everything else is as stock.
        assert(branch_target(patched, e->offset, 0x1) == accept);
        printf("0x%x: wl* bne 0x%x -> 0x%x (loopback's accept path)\n", e->offset, skip, accept);
    }
    assert(sites == 2);
    // The beacon sender is the first site: its accept path is right after the
    // Ethernet check (cmp r0, #3; bne <fallback>), so it sends from that interface.
    assert(word_at(image, 0x1932b3c) == 0xe3500003);
    assert(branch_target(word_at(image, 0x1932eac), 0x1932eac, 0x0) == 0x1932b44);
    puts("SC LIVE 4: StageLinQ sender and address filter accept wl* via the loopback path: PASS");

    // The other Engine builds have no such sites (those decks have Ethernet).
    for (unsigned b = 0; b < sizeof engine_builds / sizeof *engine_builds; b++) {
        if (&engine_builds[b] == build) continue;
        for (unsigned i = 0; i < engine_builds[b].edit_count; i++)
            assert(engine_builds[b].edits[i].group != EDIT_STAGELINQ_WLAN);
    }
    puts("Other Engine builds: no stagelinq-wlan site: PASS");
    munmap(image, len);
    return 0;
}
