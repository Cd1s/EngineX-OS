// #583, native ARMv7, with the official 5.4.0 Engine as the anchor fixture: in the 4-deck layout a player makes PlayerJogColorA and B, the two values an
// X1800 / X1850 waits for, and they lead to the colours of the two decks it has. The stub runs here as Engine enters it; the real thing with a mixer:
// tools/az01-packer/connect-mixer-sandbox.py --mixer real.
#define ENGINE_UI_HOOK_TEST
int hook_test_engine;
#include "engine_ui_hook.c"
#include <assert.h>

static struct { void **link; void *map; char name[64], colour[64]; } seen[2];
static unsigned made, led;
static int link_object[2];
static void fake_make(void **link, void *map, const struct engine_string *path) {
    assert(made < 2 && path->size == strlen(path->text));
    seen[made].link = link, seen[made].map = map;
    snprintf(seen[made].name, sizeof seen[made].name, "%s", path->text);
    *link = &link_object[made++];
}
static void fake_lead(void *link, const struct engine_string *path) {
    assert(led < 2 && link == &link_object[led] && path->size == strlen(path->text));
    snprintf(seen[led++].colour, sizeof seen[0].colour, "%s", path->text);
}

// Enters the site as the constructor does (r5 the object, fp its frame, r3 = isPlayer = 0) and comes back from the instruction behind it.
__attribute__((naked, noinline, target("arm"))) static void enter(void *site, void *object, void *frame, uint32_t *out) {
    __asm__("push {r3, r4-r11, lr}\n mov r5, r1\n mov r11, r2\n mov r4, #44\n mov r6, #66\n mov r7, #77\n mov r8, #88\n mov r9, #99\n mov r10, #110\n mov r3, #0\n bx r0\n"
            ".global layer_colours_back\n layer_colours_back:\n ldr r0, [sp]\n stm r0, {r2-r11}\n pop {r3, r4-r11, pc}\n");
}
extern char layer_colours_back[];

int main(int argc, char **argv) {
    assert(argc == 2);
    const size_t page = (size_t)sysconf(_SC_PAGESIZE), site = 0x1c9e8b0, size = (site / page + 1) * page;
    uchar *image = mmap(NULL, size, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    assert(image != MAP_FAILED);
    int fd = open(argv[1], O_RDONLY);
    static const size_t anchors[] = {0x1c9e8b0, 0x16f4554, 0x16f36f0};
    for (unsigned i = 0; i < 3; i++) assert(fd >= 0 && pread(fd, image + anchors[i], 16, (off_t)anchors[i]) == 16);
    close(fd);
    for (unsigned i = 0; i < sizeof engine_builds / sizeof *engine_builds; i++)
        if (!strcmp(engine_builds[i].name, "5.4.0")) build = &engine_builds[i];
    assert(build);
    const struct engine_build *stock = build;
    const struct engine_edit *edit = NULL;
    for (unsigned i = 0; i < build->edit_count; i++)
        if (build->edits[i].offset == site) edit = &build->edits[i];
    assert(edit && edit->size == 8 && edit->feature == HF_FOUR_DECK && edit->replacement == (const char *)layer_colours_jump);
    assert(!memcmp(image + site, edit->expected, 8));

    // Without the layout, on the consoles (four_deck_pad_on is a player's) and for another Engine the site stays the official one.
    prepare_layer_colours((uintptr_t)image, page);
    assert(!layer_colours_jump[1]);
    four_deck_pad_on = 1;
    build = &engine_builds[1];
    assert(build != stock);
    prepare_layer_colours((uintptr_t)image, page);
    assert(!layer_colours_jump[1]);
    build = stock;
    for (unsigned a = 0; a < 3; a++)
        for (unsigned i = 0; i < 12; i += 4) {
            image[anchors[a] + i] ^= 1;
            prepare_layer_colours((uintptr_t)image, page);
            assert(!layer_colours_jump[1]);
            image[anchors[a] + i] ^= 1;
        }
    prepare_layer_colours((uintptr_t)image, page);
    assert(layer_colours_jump[1] && colour_link_make == (void *)(image + anchors[1]) && colour_link_lead == (void *)(image + anchors[2]));
    colour_link_make = fake_make;
    colour_link_lead = fake_lead;
    const uint32_t back[] = {0xe51ff004, (uint32_t)(uintptr_t)layer_colours_back};
    memcpy(image + site, layer_colours_jump, 8);
    memcpy(image + site + 8, back, sizeof back);
    assert(!mprotect(image + site / page * page, page, PROT_READ | PROT_EXEC));
    __builtin___clear_cache((char *)image + site, (char *)image + site + 16);

    unsigned checks = 0;
    const struct { signed char a, b; int first, second; } roles[] = {{0, 2, 1, 3}, {1, 3, 2, 4}, {0, 1, 1, 2}, {2, 3, 3, 4}, {0, -1, 1, 3}, {1, -1, 2, 4}, {2, -1, 3, 1}, {3, -1, 4, 2}};
    for (unsigned r = 0; r < sizeof roles / sizeof *roles; r++)
        for (int console = 0; console < 2; console++) {
            uint32_t object[64] = {0}, frame[128] = {0}, out[10] = {0};
            uchar config[0x240] = {0};
            int map;
            char colour[32];
            config[0x23e] = (uchar)console;
            object[3] = (uint32_t)(uintptr_t)&map;
            frame[127 - 66] = (uint32_t)(uintptr_t)config; // [fp, #-264]
            made = led = 0;
            four_deck_route[0] = roles[r].a, four_deck_route[1] = roles[r].b;
            enter(image + site, object, &frame[127], out);
            assert(made == 2 && led == 2);
            assert(seen[0].link == (void **)&object[41] && seen[1].link == (void **)&object[42] && seen[0].map == &map && seen[1].map == &map);
            assert(object[41] == (uint32_t)(uintptr_t)&link_object[0] && object[42] == (uint32_t)(uintptr_t)&link_object[1]);
            assert(!strcmp(seen[0].name, "/Client/Preferences/PlayerJogColorA") && !strcmp(seen[1].name, "/Client/Preferences/PlayerJogColorB"));
            snprintf(colour, sizeof colour, "/Engine/Deck%d/Color", roles[r].first);
            assert(!strcmp(seen[0].colour, colour));
            snprintf(colour, sizeof colour, "/Engine/Deck%d/Color", roles[r].second);
            assert(!strcmp(seen[1].colour, colour));
            // what the two displaced loads leave behind, r3 = 0 as before, and nothing else touched
            const uint32_t want[] = {(uint32_t)console, 0, 44, (uint32_t)(uintptr_t)object, 66, 77, 88, 99, 110, (uint32_t)(uintptr_t)&frame[127]};
            assert(!memcmp(out, want, sizeof want));
            checks++;
            // made once: a second visit leaves them
            made = led = 0;
            enter(image + site, object, &frame[127], out);
            assert(!made && !led);
        }
    printf("layer colours for a mixer (#583): %u roles and entries; layout, build and anchor guards PASS\n", checks);
    return 0;
}
