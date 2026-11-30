/* Drive Removal Protection (drive_protect.h and its hook paths in engine_ui_hook.c).
 * Native on an ARM build host; the Engine images are optional and checked when given:
 *   armhf:   arm-linux-gnueabihf-gcc -O2 -Wall -Wextra -Werror tools/ui-mod/test_drive_protect.c -ldl -lpthread -lm \
 *              -o /tmp/test_drive_protect32 && /tmp/test_drive_protect32 <5.3.0 Engine> <5.3.0-sclive4 Engine>
 *   aarch64: gcc -O2 -Wall -Wextra -Werror tools/ui-mod/test_drive_protect.c -ldl -lpthread -lm \
 *              -o /tmp/test_drive_protect64 && /tmp/test_drive_protect64 <5.3.0-az04 Engine>
 * Engine images: <firmware lab>/re-library/inputs/engine-5.3.0-{gen1,sclive4,az04}. */
#define ENGINE_UI_HOOK_TEST
int hook_test_engine = 1;
#define SC_DP_TEST_ROOT "/tmp/enginex-test-drive-protect"
#define SC_DP_TEMP_DIR SC_DP_TEST_ROOT "/inMusicTempFiles"
static char stems_bundle_file[4096], stems_bin_file[4096];
#define STEMS_BUNDLE_PROCESSOR stems_bundle_file
#define STEMS_BUNDLE_BIN_PROCESSOR stems_bin_file
static char stems_no_enginex[1];
#define STEMS_ENGINEX_PROCESSOR stems_no_enginex
#define STEMS_ENGINEX_BIN_PROCESSOR stems_no_enginex
#include "engine_ui_hook.c"
#include <assert.h>
#include <sys/mman.h>

#define MiB (1ULL << 20)

__attribute__((unused)) static uint64_t quad(const void *p) { uint64_t v; memcpy(&v, p, 8); return v; }

/* ------------------------------------------------------------------ policy */
static void test_policy(void) {
    assert(sc_dp_headroom(8192 * MiB) == 256 * MiB);  /* big /data: 256 MiB */
    assert(sc_dp_headroom(1024 * MiB) == 256 * MiB);  /* a quarter is exactly 256 MiB */
    assert(sc_dp_headroom(200 * MiB) == 50 * MiB);    /* unexpanded AZ04 /data: a quarter */

    /* What the stock check sees; stock copies when this >= the track size. */
    assert(sc_dp_cache_avail(8192 * MiB, 4096 * MiB) == 150 * MiB);           /* plenty: the 150 MiB limit */
    assert(sc_dp_cache_avail(8192 * MiB, (256 + 100) * MiB) == 100 * MiB);    /* headroom bites first */
    assert(sc_dp_cache_avail(8192 * MiB, 256 * MiB) == 0);                    /* exactly the headroom */
    assert(sc_dp_cache_avail(8192 * MiB, 10 * MiB) == 0);                     /* below the headroom */
    assert(sc_dp_cache_avail(200 * MiB, 120 * MiB) == 70 * MiB);              /* small /data, quarter headroom */
    /* The decision at the edges: a 150 MiB track copies, one byte more does not. */
    uint64_t seen = sc_dp_cache_avail(8192 * MiB, 4096 * MiB);
    assert(seen >= 150 * MiB && !(seen >= 150 * MiB + 1));
    /* A track whose copy leaves exactly the headroom copies; one byte bigger does not. */
    seen = sc_dp_cache_avail(8192 * MiB, (256 + 40) * MiB);
    assert(seen >= 40 * MiB && !(seen >= 40 * MiB + 1));

    /* In 4 KiB blocks, rounded down, never above the real value. */
    assert(sc_dp_cache_bavail(8192 * 256, 4096 * 256, 4096) == 150 * 256);
    assert(sc_dp_cache_bavail(8192 * 256, 1, 4096) == 0);
    assert(sc_dp_cache_bavail(10, 7, 0) == 7);
    assert(sc_dp_cache_bavail(8192 * 256, 300 * 256 + 3, 4096) == 44 * 256 + 3);

    assert(sc_dp_is_temp_dir(SC_DP_TEMP_DIR) && sc_dp_is_temp_dir(SC_DP_TEMP_DIR "/") &&
           sc_dp_is_temp_dir(SC_DP_TEMP_DIR "//"));
    assert(!sc_dp_is_temp_dir(SC_DP_TEMP_DIR "/x") && !sc_dp_is_temp_dir(SC_DP_TEMP_DIR "x") &&
           !sc_dp_is_temp_dir(SC_DP_TEST_ROOT) && !sc_dp_is_temp_dir(NULL) && !sc_dp_is_temp_dir("/"));

    assert(dp_setting_line("drive_protect=0\n") == 0 && dp_setting_line("drive_protect=false\n") == 0);
    assert(dp_setting_line("drive_protect=1\n") == 1 && dp_setting_line("cue_countdown=0\n") == -1);
    puts("drive-protect policy: 150 MiB limit, min(256 MiB, /data/4) headroom, temp dir match, setting line: PASS");
}

/* ------------------------------------------------------------------ statvfs */
/* Free space on the host moves while the test runs, so the checks rely on a volume with far
 * more room than 150 MiB + 256 MiB: the capped answer is then exactly 150 MiB, the stock one more. */
static void test_statvfs(void) {
    int (*real)(const char *, void *) = dlsym(RTLD_NEXT, "statvfs");
    int (*real64)(const char *, void *) = dlsym(RTLD_NEXT, "statvfs64");
    assert(real && real64);
    union { struct dp_statvfs_native s; unsigned char raw[512]; } n;
    union { struct dp_statvfs_64 s; unsigned char raw[512]; } b;
    assert(!real64(SC_DP_TEMP_DIR, &b));
    uint64_t frsize = b.s.frsize, cap = SC_DP_MAX_TRACK_BYTES / frsize;
    if (b.s.bavail * frsize < (150 + 256 + 512) * MiB) {
        puts("drive-protect statvfs: SKIP (test volume has under 918 MiB free)");
        return;
    }
    __atomic_store_n(&drive_protect_enabled, 1, __ATOMIC_RELEASE);
    assert(!hook_statvfs64(SC_DP_TEMP_DIR, &b) && b.s.bavail == cap);
    assert(!hook_statvfs64(SC_DP_TEMP_DIR "/", &b) && b.s.bavail == cap);
    assert(!hook_statvfs(SC_DP_TEMP_DIR, &n) && n.s.frsize == frsize && n.s.bavail == cap);
    assert(n.s.blocks > cap); /* only the available count changes */

    /* Any other path, the setting off, another process than Engine: the stock answer. */
    assert(!hook_statvfs64(SC_DP_TEST_ROOT, &b) && b.s.bavail > cap);
    __atomic_store_n(&drive_protect_enabled, 0, __ATOMIC_RELEASE);
    assert(!hook_statvfs64(SC_DP_TEMP_DIR, &b) && b.s.bavail > cap);
    assert(!hook_statvfs(SC_DP_TEMP_DIR, &n) && n.s.bavail > cap);
    __atomic_store_n(&drive_protect_enabled, 1, __ATOMIC_RELEASE);
    hook_test_engine = 0;
    assert(!hook_statvfs64(SC_DP_TEMP_DIR, &b) && b.s.bavail > cap);
    hook_test_engine = 1;
    /* Errors pass through. */
    errno = 0;
    assert(hook_statvfs64(SC_DP_TEMP_DIR "/missing/x", &b) == -1 && errno == ENOENT);
    (void)real;
    printf("drive-protect statvfs: temp dir capped to %llu blocks of %llu, off/other path/other process stock: PASS\n",
           (unsigned long long)cap, (unsigned long long)frsize);
}

/* ------------------------------------------------------------------ fdatasync */
static void test_fdatasync(void) {
    /* A FIFO in the temp dir: the real fdatasync fails on it (EINVAL), so 0 proves it was skipped. */
    char fifo[] = SC_DP_TEMP_DIR "/abcd-1234_fifo.wav", other[] = SC_DP_TEST_ROOT "/other-fifo";
    char sub[] = SC_DP_TEMP_DIR "/sub/abcd_fifo.wav";
    unlink(fifo); unlink(other); unlink(sub);
    assert(!mkfifo(fifo, 0600) && !mkfifo(other, 0600));
    mkdir(SC_DP_TEMP_DIR "/sub", 0700);
    assert(!mkfifo(sub, 0600));
    int in = open(fifo, O_RDWR), out = open(other, O_RDWR), deep = open(sub, O_RDWR);
    assert(in >= 0 && out >= 0 && deep >= 0);
    assert(sc_dp_is_temp_copy_fd(in) && !sc_dp_is_temp_copy_fd(out) && !sc_dp_is_temp_copy_fd(deep));
    assert(!sc_dp_is_temp_copy_fd(-1) && !sc_dp_is_temp_copy_fd(9999));

    __atomic_store_n(&drive_protect_enabled, 1, __ATOMIC_RELEASE);
    assert(fdatasync(in) == 0);
    errno = 0;
    assert(fdatasync(out) == -1 && errno == EINVAL);
    errno = 0;
    assert(fdatasync(deep) == -1 && errno == EINVAL);
    /* Still a copy after the cleanup unlinked it ("... (deleted)"). */
    assert(!unlink(fifo) && sc_dp_is_temp_copy_fd(in) && fdatasync(in) == 0);
    /* Off: the real call. */
    __atomic_store_n(&drive_protect_enabled, 0, __ATOMIC_RELEASE);
    errno = 0;
    assert(fdatasync(in) == -1 && errno == EINVAL);
    close(in); close(out); close(deep);
    unlink(other); unlink(sub); rmdir(SC_DP_TEMP_DIR "/sub");
    puts("drive-protect fdatasync: skipped only for an fd directly in the temp dir and only when on: PASS");
}

/* ------------------------------------------------------------------ cachedFileMap */
/* A fake std::multimap laid out at the offsets of drive_protect.h: header node + nodes in a list. */
struct fake_task { unsigned char pad[DP_TASK_STATE_OFF]; int state; };
struct fake_cf { unsigned char pad[DP_CF_TASK_OFF]; struct fake_task *task; int released; };
struct fake_node { unsigned char raw[DP_RB_INV_OFF + sizeof(void *)]; void *next; };
static pthread_mutex_t fake_mtx = PTHREAD_MUTEX_INITIALIZER;
static int invoked, invoked_unlocked;
static unsigned char fake_header[64];

void *hook_test_rb_increment(void *node) { return ((struct fake_node *)node)->next; }

static void fake_invoker(void *functor) { /* stock: if (cf->task->state == 4) releaseOriginalFile(cf) */
    struct fake_cf *cf = *(struct fake_cf **)functor;
    invoked++;
    if (pthread_mutex_trylock(&fake_mtx) == 0) { invoked_unlocked++; pthread_mutex_unlock(&fake_mtx); }
    if (cf->task->state == 4) cf->released++;
}

static void put(void *at, const void *v) { memcpy(at, &v, sizeof v); }
static void fake_node_init(struct fake_node *n, struct fake_cf *cf, const char *path) {
    memset(n, 0, sizeof *n);
    put(n->raw + DP_RB_KEY_OFF, cf);
    put(n->raw + DP_RB_PATH_OFF, path);
    size_t len = strlen(path);
    memcpy(n->raw + DP_RB_PATH_OFF + sizeof(void *), &len, sizeof len);
    put(n->raw + DP_RB_FUN_OFF, cf);
    put(n->raw + DP_RB_MGR_OFF, (void *)fake_invoker); /* any non-null manager */
    void (*inv)(void *) = fake_invoker;
    memcpy(n->raw + DP_RB_INV_OFF, &inv, sizeof inv);
}

static void fake_map(struct fake_node *nodes, unsigned count) {
    memset(fake_header, 0, sizeof fake_header);
    put(fake_header + DP_RB_LEFT_OFF, count ? (void *)&nodes[0] : (void *)fake_header);
    for (unsigned i = 0; i < count; i++) nodes[i].next = i + 1 < count ? (void *)&nodes[i + 1] : (void *)fake_header;
}

static _Bool fake_stock_answer = 1;
static uint32_t fake_blocked = 1;
static uint32_t fake_blocker(void *devices, const void *path) { (void)devices; (void)path; return fake_blocked; }
static _Bool fake_stock_cb(void *capture, const uint32_t *deck, const void *track) {
    (void)capture; (void)deck; (void)track;
    return fake_stock_answer;
}

static void test_eject(void) {
    static char track[] = SC_DP_TEST_ROOT "/media/STICK/Contents/a.mp3";
    static char other[] = SC_DP_TEST_ROOT "/media/STICK/Contents/b.mp3";
    static char bigger[] = SC_DP_TEST_ROOT "/media/STICK/Contents/a.mp3.extra";
    struct fake_task t_deck = {{0}, 4}, t_wave = {{0}, 4}, t_other = {{0}, 3};
    struct fake_cf cf_deck = {{0}, &t_deck, 0}, cf_wave = {{0}, &t_wave, 0}, cf_other = {{0}, &t_other, 0};
    struct fake_node n[4];
    fake_node_init(&n[0], &cf_other, other);
    fake_node_init(&n[1], &cf_deck, track);   /* the deck's copy */
    fake_node_init(&n[2], &cf_wave, track);   /* the analysis copy of the same file */
    fake_node_init(&n[3], &cf_other, bigger); /* a longer path with the same prefix */
    fake_map(n, 4);
    size_t len = strlen(track);

    /* Both copies complete: both entries released through their own invoker, under the map mutex. */
    invoked = invoked_unlocked = 0;
    assert(sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, track, len, 7 * MiB) == 1);
    assert(invoked == 2 && !invoked_unlocked && cf_deck.released == 1 && cf_wave.released == 1 && !cf_other.released);
    assert(pthread_mutex_trylock(&fake_mtx) == 0);
    pthread_mutex_unlock(&fake_mtx);

    /* One copy not complete: nothing touched, stock unload. */
    t_wave.state = 3;
    invoked = 0;
    assert(sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, track, len, 7 * MiB) == 0);
    assert(invoked == 0 && cf_deck.released == 1 && cf_wave.released == 1);
    t_wave.state = 4;
    /* Above 150 MiB, no copy at all, a different track, a broken entry: stock unload. */
    assert(!sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, track, len, 150 * MiB + 1));
    assert(!sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, "/nope", 5, 7 * MiB));
    fake_map(n, 0);
    assert(!sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, track, len, 7 * MiB));
    fake_map(n, 4);
    put(n[2].raw + DP_RB_FUN_OFF, &cf_other);
    assert(!sc_dp_release_if_fully_cached(&fake_mtx, fake_header, hook_test_rb_increment, track, len, 7 * MiB));
    put(n[2].raw + DP_RB_FUN_OFF, &cf_wave);
    assert(invoked == 0);

    /* The hook around the stock callback: a real file stands in for the track on the stick. */
    mkdir(SC_DP_TEST_ROOT "/media", 0700); mkdir(SC_DP_TEST_ROOT "/media/STICK", 0700);
    mkdir(SC_DP_TEST_ROOT "/media/STICK/Contents", 0700);
    FILE *f = fopen(track, "wb"); assert(f && fwrite("ID3", 1, 3, f) == 3); fclose(f);
    struct { const char *ptr; size_t len; char sso[16]; } s = {track, len, {0}};
    static char job[0x200];                     /* the EjectDriveJob: capture[1], drive path at +off */
    void *capture[2] = {NULL, job};
    const void *drive = job + DP_JOB_PATH_OFF;
    uint32_t deck = 0;
    dp_eject_cb_orig = fake_stock_cb;
    dp_eject_blocker_orig = fake_blocker;
    dp_map_mutex = &fake_mtx;
    dp_map_header = fake_header;
    dp_rb_increment = hook_test_rb_increment;
    cf_deck.released = cf_wave.released = 0;

    __atomic_store_n(&drive_protect_enabled, 0, __ATOMIC_RELEASE); /* off: stock answer, nothing released */
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 1 && !cf_deck.released);
    assert(hook_eject_blocker(NULL, drive) == 1);                  /* off: the job keeps waiting */
    __atomic_store_n(&drive_protect_enabled, 1, __ATOMIC_RELEASE);
    fake_stock_answer = 0;                                         /* stock keeps the deck: unchanged */
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 0 && !cf_deck.released);
    assert(hook_eject_blocker(NULL, drive) == 1);                  /* no deck on the drive in that pass */
    fake_stock_answer = 1;

    /* Pass 1: the copied deck is kept, another deck on the drive is unloaded: still waiting. */
    assert(hook_eject_blocker(NULL, drive) == 1);                  /* forceStop's own check starts the pass */
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 0);  /* fully copied: keep the deck */
    assert(cf_deck.released == 1 && cf_wave.released == 1);
    t_deck.state = 2;                                              /* copy failed: unload */
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 1 && cf_deck.released == 1);
    t_deck.state = 4;
    fake_blocked = 1 | 4;                                          /* loaded + analysis */
    assert(hook_eject_blocker(NULL, drive) == (1 | 4));
    /* Pass 2: only the kept deck is left on the drive: the loaded bit goes, the rest stays. */
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 0);
    assert(hook_eject_blocker(NULL, drive) == 4);
    assert(hook_eject_blocker(NULL, drive) == (1 | 4));           /* the pass was taken: a new one starts */
    fake_blocked = 1;
    /* Another job, a stale pass, a job that never had one: untouched. */
    static char job2[0x200];
    void *capture2[2] = {NULL, job2};
    assert(hook_eject_check_track_on_deck(capture2, &deck, &s) == 0);
    assert(hook_eject_blocker(NULL, job + DP_JOB_PATH_OFF) == 1 && hook_eject_blocker(NULL, job2 + DP_JOB_PATH_OFF) == 0);
    sc_dp_note_deck(job, 1, dp_now_ns() - SC_DP_PASS_WINDOW_NS - 1);
    assert(hook_eject_blocker(NULL, drive) == 1);
    /* Not Engine, a missing track: stock. */
    s.ptr = other; s.len = strlen(other);
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 1);
    hook_test_engine = 0;
    s.ptr = track; s.len = len;
    assert(hook_eject_check_track_on_deck(capture, &deck, &s) == 1);
    hook_test_engine = 1;
    unlink(track);
    dp_eject_cb_orig = NULL; dp_eject_blocker_orig = NULL; dp_map_mutex = NULL; dp_map_header = NULL; dp_rb_increment = NULL;
    puts("drive-protect Eject anyway: kept only when every copy is complete; the Eject goes on once only kept decks use the drive: PASS");
}

/* ------------------------------------------------------------------ real Engine images */
static uchar *map_engine(const char *filename, size_t *len_out) {
    FILE *f = fopen(filename, "rb"); assert(f);
    assert(!fseek(f, 0, SEEK_END)); size_t size = (size_t)ftell(f); rewind(f);
    size_t page = (size_t)sysconf(_SC_PAGESIZE), len = (size + page - 1) / page * page;
    uchar *image = mmap(NULL, len, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    assert(image != MAP_FAILED && fread(image, 1, size, f) == size); fclose(f);
    *len_out = len;
    return image;
}

static void test_engine_site(const char *filename) {
    size_t len, page = (size_t)sysconf(_SC_PAGESIZE);
    uchar *image = map_engine(filename, &len);
    const ElfW(Ehdr) *eh = (const void *)image;
    struct dl_phdr_info info = {0};
    info.dlpi_addr = (uintptr_t)image;
    info.dlpi_phdr = (const void *)(image + eh->e_phoff);
    info.dlpi_phnum = eh->e_phnum;
    uintptr_t base = 0;
    build = NULL;
    engine_base(&info, sizeof info, &base);
    assert(base == (uintptr_t)image && build);
    assert(build->eject_deck_cb && build->eject_blocker && build->cached_file_map_mutex && build->cached_file_map_header);
    /* The mutex and the map live in the writable segment (.data/.bss), past the code. */
    uintptr_t rw = 0;
    const ElfW(Phdr) *ph = info.dlpi_phdr;
    for (unsigned i = 0; i < eh->e_phnum; i++)
        if (ph[i].p_type == PT_LOAD && (ph[i].p_flags & PF_W)) rw = ph[i].p_vaddr;
    assert(rw && build->cached_file_map_mutex > rw && build->cached_file_map_header > build->cached_file_map_mutex);
    assert(build->cached_file_map_header - build->cached_file_map_mutex ==
           sizeof(pthread_mutex_t) + sizeof(void *)); /* mutex, empty compare, then the header node */

    uintptr_t entry = base + build->eject_deck_cb, gate = base + build->eject_blocker;
    uchar saved[16], saved_gate[16];
    memcpy(saved, (const void *)entry, sizeof saved);
    memcpy(saved_gate, (const void *)gate, sizeof saved_gate);
    /* A changed prologue at either site is refused, and neither site is touched. */
    image[build->eject_deck_cb + 4] ^= 1u;
    install_drive_protect_hook(base, page);
    assert(!dp_eject_cb_orig && !dp_eject_blocker_orig && !memcmp((const void *)gate, saved_gate, sizeof saved_gate));
    image[build->eject_deck_cb + 4] ^= 1u;
    image[build->eject_blocker + 4] ^= 1u;
    install_drive_protect_hook(base, page);
    assert(!dp_eject_cb_orig && !dp_eject_blocker_orig && !memcmp((const void *)entry, saved, sizeof saved));
    image[build->eject_blocker + 4] ^= 1u;
    /* Installed: entry jumps to the hook, the trampoline replays the displaced prologue. */
    install_drive_protect_hook(base, page);
    assert(dp_eject_cb_orig && dp_map_mutex == (void *)(base + build->cached_file_map_mutex) &&
           dp_map_header == (void *)(base + build->cached_file_map_header) && dp_rb_increment);
    const uint32_t *at = (const uint32_t *)entry, *tramp = (const uint32_t *)(uintptr_t)dp_eject_cb_orig;
    const uint32_t *gat = (const uint32_t *)gate, *gtramp = (const uint32_t *)(uintptr_t)dp_eject_blocker_orig;
#if defined(__aarch64__)
    assert(at[0] == 0x58000050u && at[1] == 0xd61f0200u && quad(&at[2]) == (uintptr_t)hook_eject_check_track_on_deck);
    assert(tramp[0] == 0xd503233fu && tramp[1] == 0xd10303ffu && tramp[2] == 0x58000083u && tramp[3] == 0xf9400063u);
    assert(quad(&tramp[6]) == base + 0x2db8860u && quad(&tramp[8]) == entry + 16);
    assert(gat[0] == 0x58000050u && gat[1] == 0xd61f0200u && quad(&gat[2]) == (uintptr_t)hook_eject_blocker);
    assert(gtramp[0] == 0xd503233fu && gtramp[1] == 0xd10543ffu && gtramp[2] == 0x58000082u && gtramp[3] == 0xf9400042u);
    assert(quad(&gtramp[6]) == base + 0x2db8860u && quad(&gtramp[8]) == gate + 16);
    /* The job's drive path offset in both callers of the check and in the callback. */
    assert(*(const uint32_t *)(base + 0x7c6ddc) == 0x910522e1u && *(const uint32_t *)(base + 0x7c55e0) == 0x91052281u);
    assert(*(const uint32_t *)(base + 0x7ba8a0) == 0x91052000u);
#else
    assert(at[0] == 0xe51ff004u && at[1] == (uint32_t)(uintptr_t)hook_eject_check_track_on_deck);
    assert(tramp[0] == 0xe16d42f0u && tramp[1] == 0xe1a05000u && tramp[2] == 0xe51ff004u && tramp[3] == entry + 8);
    assert(gat[0] == 0xe51ff004u && gat[1] == (uint32_t)(uintptr_t)hook_eject_blocker);
    assert(gtramp[0] == 0xe59f3008u && gtramp[1] == 0xe16d42f4u && gtramp[2] == 0xe51ff004u && gtramp[3] == gate + 8);
    assert(gtramp[4] == *(const uint32_t *)(gate + 8 + 0xa68)); /* the literal the displaced ldr read */
    /* The callback reads the job's drive path at capture[1] + 0xb4. */
    assert(*(const uint32_t *)(entry + 0x50) == 0xe28110b4u);
#endif
    printf("drive-protect site %s (%s): callback 0x%x, precondition check 0x%x, map mutex 0x%x, header 0x%x: PASS\n",
           filename, build->name, build->eject_deck_cb, build->eject_blocker, build->cached_file_map_mutex,
           build->cached_file_map_header);
    dp_eject_blocker_orig = NULL;
    dp_eject_cb_orig = NULL; dp_map_mutex = NULL; dp_map_header = NULL; dp_rb_increment = NULL;
    munmap(image, len);
}

int main(int argc, char **argv) {
    mkdir(SC_DP_TEST_ROOT, 0700);
    mkdir(SC_DP_TEMP_DIR, 0700);
    test_policy();
    test_statvfs();
    test_fdatasync();
    test_eject();
    for (int i = 1; i < argc; i++) test_engine_site(argv[i]);
    if (argc == 1) puts("drive-protect: no Engine image given, site checks skipped");
    return 0;
}
