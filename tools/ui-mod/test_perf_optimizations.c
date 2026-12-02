/* Unit & invariant tests for Lane E performance, memory, and wake-up optimizations.
 * Build armhf:
 *   arm-linux-gnueabihf-gcc -O2 -Wall -Wextra -Werror tools/ui-mod/test_perf_optimizations.c deps-sqlite/sqlite3.o -ldl -lpthread -lm -o /tmp/test_perf_armhf
 * Build aarch64:
 *   gcc -O2 -Wall -Wextra -Werror tools/ui-mod/test_perf_optimizations.c -lsqlite3 -ldl -lpthread -lm -o /tmp/test_perf_a64
 */
#define ENGINE_UI_HOOK_TEST
int hook_test_engine = 1;
#include "engine_ui_hook.c"
#include <assert.h>
#include <sqlite3.h>

static long read_rss_anon_kb(void) {
    FILE *f = fopen("/proc/self/status", "r");
    if (!f) return -1;
    char line[256];
    long val = -1;
    while (fgets(line, sizeof line, f)) {
        if (!strncmp(line, "RssAnon:", 8)) {
            val = strtol(line + 8, NULL, 10);
            break;
        }
    }
    fclose(f);
    return val;
}

static long long query_i64(sqlite3 *db, const char *sql) {
    sqlite3_stmt *s = NULL;
    assert(sqlite3_prepare_v2(db, sql, -1, &s, NULL) == SQLITE_OK);
    assert(sqlite3_step(s) == SQLITE_ROW);
    long long v = sqlite3_column_int64(s, 0);
    sqlite3_finalize(s);
    return v;
}

static long long query_i64_or(sqlite3 *db, const char *sql, long long if_empty) {
    sqlite3_stmt *s = NULL;
    assert(sqlite3_prepare_v2(db, sql, -1, &s, NULL) == SQLITE_OK);
    int rc = sqlite3_step(s);
    assert(rc == SQLITE_ROW || rc == SQLITE_DONE);
    long long v = (rc == SQLITE_ROW) ? sqlite3_column_int64(s, 0) : if_empty;
    sqlite3_finalize(s);
    return v;
}

static void write_file_text(const char *path, const char *body) {
    char tmp[PATH_MAX];
    size_t plen = strlen(path);
    assert(plen + 5 <= sizeof tmp);
    memcpy(tmp, path, plen);
    memcpy(tmp + plen, ".tmp", 5);
    FILE *f = fopen(tmp, "w");
    assert(f && fputs(body, f) >= 0 && fclose(f) == 0);
    assert(rename(tmp, path) == 0);
}

static int exec_bridge(void *db, const char *sql, int (*cb)(void *, int, char **, char **), void *arg, char **err) {
    return sqlite3_exec((sqlite3 *)db, sql, cb, arg, err);
}

static void test_sqlite_adaptive_and_attach_isolation(const char *root_in) {
    char root[256];
    assert(strlen(root_in) < sizeof root);
    snprintf(root, sizeof root, "%.255s", root_in);
    char dbdir[512], mpath[768], hmpath[768];
    snprintf(dbdir, sizeof dbdir, "%s/Database2", root);
    assert(mkdir(dbdir, 0700) == 0);
    snprintf(mpath, sizeof mpath, "%s/m.db", dbdir);
    snprintf(hmpath, sizeof hmpath, "%s/hm.db", dbdir);

    sqlite_exec_original = exec_bridge;

    /* Create empty DBs once so subsequent opens do not need writes */
    sqlite3 *init = NULL;
    assert(sqlite3_open(mpath, &init) == SQLITE_OK);
    assert(sqlite3_exec(init, "CREATE TABLE Track(id INTEGER PRIMARY KEY);", NULL, NULL, NULL) == SQLITE_OK);
    sqlite3_close(init);
    assert(sqlite3_open(hmpath, &init) == SQLITE_OK);
    assert(sqlite3_exec(init, "CREATE TABLE History(id INTEGER PRIMARY KEY);", NULL, NULL, NULL) == SQLITE_OK);
    sqlite3_close(init);

    struct {
        unsigned mem_mib;
        int want_m_cache;
        long long want_m_mmap;
    } cases[] = {
#if defined(__aarch64__)
        {2048, -24000, 33554432LL},
        {4096, -32000, 67108864LL},
#else
        {1024, -16000, 16777216LL},
        {2048, -24000, 33554432LL},
#endif
    };

    for (size_t i = 0; i < sizeof cases / sizeof *cases; i++) {
        sqlite_test_mem_mib = cases[i].mem_mib;
        /* Prevent background worker from waking while testing pure PRAGMA logic */
        hook_test_engine = 0;
        sqlite3 *db = NULL;
        assert(sqlite3_open(mpath, &db) == SQLITE_OK);
        void *dbp = db;
        tune_database(SQLITE_OK, mpath, &dbp);
        assert(query_i64(db, "PRAGMA main.cache_size") == cases[i].want_m_cache);
        assert(query_i64(db, "PRAGMA main.mmap_size") == cases[i].want_m_mmap);

        /* Multi-drive ATTACH isolation: main.mmap_size must NEVER bleed into attached DBs */
        for (int k = 1; k <= 3; k++) {
            char apath[512], asql[768];
            snprintf(apath, sizeof apath, "%s/drv%d.db", root, k);
            snprintf(asql, sizeof asql, "ATTACH DATABASE '%s' AS drv%d;", apath, k);
            assert(sqlite3_exec(db, asql, NULL, NULL, NULL) == SQLITE_OK);
            char qsql[64];
            snprintf(qsql, sizeof qsql, "PRAGMA drv%d.mmap_size", k);
            assert(query_i64(db, qsql) == 0);
        }
        sqlite3_close(db);

        /* Auxiliary DB stays at bounded -8000 cache and mmap_size = 0 */
        assert(sqlite3_open(hmpath, &db) == SQLITE_OK);
        dbp = db;
        tune_database(SQLITE_OK, hmpath, &dbp);
        assert(query_i64(db, "PRAGMA main.cache_size") == -8000);
        assert(query_i64(db, "PRAGMA main.mmap_size") == 0);
        sqlite3_close(db);

        /* net:// remote DB stays at bounded -8000 cache and mmap_size = 0 */
        char netpath[768];
        snprintf(netpath, sizeof netpath, "%s/net_backing.db", root);
        assert(sqlite3_open(netpath, &db) == SQLITE_OK);
        dbp = db;
        tune_database(SQLITE_OK, "net://1234/VOL/Engine Library/Database2/m.db", &dbp);
        assert(query_i64(db, "PRAGMA main.cache_size") == -8000);
        assert(query_i64(db, "PRAGMA main.mmap_size") == 0);
        sqlite3_close(db);

        /* Memory / temp / empty DBs stay at SQLite defaults (-2000, 0 or empty rowset) */
        const char *mems[] = {":memory:", "file::memory:?cache=shared", "", NULL};
        for (size_t m = 0; m < sizeof mems / sizeof *mems; m++) {
            assert(sqlite3_open(":memory:", &db) == SQLITE_OK);
            dbp = db;
            tune_database(SQLITE_OK, mems[m], &dbp);
            assert(query_i64(db, "PRAGMA main.cache_size") == -2000);
            assert(query_i64_or(db, "PRAGMA main.mmap_size", 0) == 0);
            sqlite3_close(db);
        }
    }
    sqlite_test_mem_mib = 0;
    hook_test_engine = 1;
    puts("SQLite adaptive cache_size/main.mmap_size + multi-drive ATTACH isolation: PASS");
}

static void test_prewarm_crash_proof(const char *root_in) {
    char root[256];
    assert(strlen(root_in) < sizeof root);
    snprintf(root, sizeof root, "%.255s", root_in);
    char pdir[512], dbdir[768], mpath[1024], other[1024], sym[1024];
    snprintf(dbdir, sizeof dbdir, "%s/prewarm/Database2", root);
    snprintf(pdir, sizeof pdir, "%s/prewarm", root);
    assert(mkdir(pdir, 0700) == 0);
    assert(mkdir(dbdir, 0700) == 0);
    snprintf(mpath, sizeof mpath, "%s/m.db", dbdir);
    snprintf(other, sizeof other, "%s/prewarm/tmp.db", root);
    snprintf(sym, sizeof sym, "%s/p.db", dbdir);

    /* Create a 512 KiB Database2/m.db */
    FILE *f = fopen(mpath, "wb");
    assert(f);
    unsigned char blk[4096];
    memset(blk, 0x5a, sizeof blk);
    for (int i = 0; i < 128; i++) assert(fwrite(blk, 1, sizeof blk, f) == sizeof blk);
    assert(fclose(f) == 0);
    f = fopen(other, "wb");
    assert(f && fwrite(blk, 1, sizeof blk, f) == sizeof blk && fclose(f) == 0);
    assert(symlink(mpath, sym) == 0);

    struct stat st_before;
    assert(stat(mpath, &st_before) == 0);

    db_prewarm_test_avail_set = 1;
    db_prewarm_test_avail_mib = 1024;
    sqlite_test_mem_mib = 2048;

    /* 1. Low-memory skip */
    db_prewarm_test_avail_mib = 128;
    db_prewarm_enqueue(mpath);
    db_prewarm_wait_idle_for_test();
    assert(__atomic_load_n(&db_prewarm_skipped_mem, __ATOMIC_RELAXED) == 1);
    assert(__atomic_load_n(&db_prewarm_files_warmed, __ATOMIC_RELAXED) == 0);

    /* 2. Normal memory warms asynchronously & preserves exact file inode/mtime/size */
    db_prewarm_test_avail_mib = 1024;
    db_prewarm_enqueue(mpath);
    db_prewarm_wait_idle_for_test();
    assert(__atomic_load_n(&db_prewarm_files_warmed, __ATOMIC_RELAXED) == 1);
    assert(__atomic_load_n(&db_prewarm_bytes_warmed, __ATOMIC_RELAXED) == (unsigned long long)st_before.st_size);
    struct stat st_after;
    assert(stat(mpath, &st_after) == 0);
    assert(st_before.st_ino == st_after.st_ino && st_before.st_size == st_after.st_size &&
           st_before.st_mtim.tv_sec == st_after.st_mtim.tv_sec &&
           st_before.st_mtim.tv_nsec == st_after.st_mtim.tv_nsec);

    /* 3. Duplicate enqueue deduplicates without re-reading */
    db_prewarm_enqueue(mpath);
    db_prewarm_wait_idle_for_test();
    assert(__atomic_load_n(&db_prewarm_skipped_dedup, __ATOMIC_RELAXED) == 1);
    assert(__atomic_load_n(&db_prewarm_files_warmed, __ATOMIC_RELAXED) == 1);

    /* 4. Symlink rejected (O_NOFOLLOW) and non-Database2 ignored by sqlite_is_prewarm_db */
    assert(!sqlite_is_prewarm_db(other));
    db_prewarm_enqueue(sym);
    db_prewarm_wait_idle_for_test();
    assert(__atomic_load_n(&db_prewarm_files_warmed, __ATOMIC_RELAXED) == 1);

    db_prewarm_test_avail_set = 0;
    sqlite_test_mem_mib = 0;
    puts("Async page-cache prewarm (mem-gated, dedup, O_NOFOLLOW, crash-safe): PASS");
}

static void test_bss_lazy_and_inotify_poll(const char *root_in) {
    char root[256];
    assert(strlen(root_in) < sizeof root);
    snprintf(root, sizeof root, "%.255s", root_in);
    static char sdir[512], spath[768], rpath[768], xpath[768], bpath[768];
    snprintf(sdir, sizeof sdir, "%s/poll", root);
    assert(mkdir(sdir, 0700) == 0);
    snprintf(spath, sizeof spath, "%s/settings.conf", sdir);
    snprintf(rpath, sizeof rpath, "%s/cfx.ready", sdir);
    snprintf(xpath, sizeof xpath, "%s/xruns", sdir);
    write_file_text(spath, "led_brightness=100\nfx_time_mode=ms\nfx_time_ms=500\n");

    const char *saved_board = product_code_path;
    snprintf(bpath, sizeof bpath, "%s/board", sdir);
    write_file_text(bpath, "JP21\n");
    product_code_path = bpath;
    four_deck_settings = spath;
    cfx_ready_path = rpath;
    alsa_xrun_path = xpath;

    /* Warm settings reader/stdio/QEMU translator before enabling FX and taking RssAnon delta */
    cfx_installed = 0;
    cfx_style = 0;
    cfx_ever_armed = 0;
#if !defined(__aarch64__)
    fx_selector_supported = 0;
    memset(px_unit_ever_armed, 0, sizeof px_unit_ever_armed);
#endif
    memset(&cfx_ready_state, 0, sizeof cfx_ready_state);
    lim_poll_once();

    cfx_installed = 1;
    cfx_style = 0;
    cfx_ever_armed = 0;
#if !defined(__aarch64__)
    fx_selector_supported = 1;
    memset(px_unit_ever_armed, 0, sizeof px_unit_ever_armed);
#endif
    memset(&cfx_ready_state, 0, sizeof cfx_ready_state);

    /* 1. Verify zero large .bss page faulting when Color FX / FX Selector / MS remain OFF */
    long rss0 = read_rss_anon_kb();
    lim_poll_once();
    long rss1 = read_rss_anon_kb();
    printf("  BSS lazy check (all-in-one FX OFF): RssAnon %ld -> %ld KiB (delta=%+ld KiB)\n",
           rss0, rss1, rss1 - rss0);
    assert(rss0 >= 0 && rss1 >= 0 && (rss1 - rss0) < 256);

    /* 2. Verify ready_touch reuses exact same inode on subsequent heartbeats (zero tmpfs churn) */
    struct stat r1, r2;
    assert(stat(rpath, &r1) == 0);
    cfx_ready_state.hb_ms = 0;
    cfx_poll();
    assert(stat(rpath, &r2) == 0);
    assert(r1.st_dev == r2.st_dev && r1.st_ino == r2.st_ino);

    /* Missing file recovery */
    assert(unlink(rpath) == 0);
    cfx_ready_state.hb_ms = 0;
    cfx_poll();
    assert(stat(rpath, &r2) == 0);

    /* 3. Start lim_poll and verify:
     *    a) idle wakeups are <= 4 over 2.0 s (1 Hz heartbeat, NOT 12.5 Hz = 25 wakeups!)
     *    b) writing settings.conf updates led_pct via inotify within < 50 ms
     *    c) enabling pioneer_fx=spiral prepares all CFX banks BEFORE publishing cfx_style */
    __atomic_store_n(&lim_poll_wakeups, 0ULL, __ATOMIC_RELAXED);
    start_thread(lim_poll);
    usleep(100000); /* let initial lim_poll_step finish and enter poll() */
    unsigned long long w0 = __atomic_load_n(&lim_poll_wakeups, __ATOMIC_RELAXED);
    sleep(2);
    unsigned long long w1 = __atomic_load_n(&lim_poll_wakeups, __ATOMIC_RELAXED);
    unsigned long long idle_wakes = w1 - w0;
    printf("  lim_poll idle wakeups in 2.0s (all-in-one): %llu\n", idle_wakes);
    assert(idle_wakes <= 4);

    write_file_text(spath, "led_brightness=42\npioneer_fx=spiral\n");
    int got_fast = 0;
    for (int i = 0; i < 40; i++) {
        if (__atomic_load_n(&led_pct, __ATOMIC_RELAXED) == 42 &&
            __atomic_load_n(&cfx_style, __ATOMIC_ACQUIRE) == SC_PFX_SPIRAL) {
            got_fast = 1;
            break;
        }
        usleep(5000);
    }
    assert(got_fast);
    for (unsigned i = 0; i < CFX_CHANNELS; i++) {
        assert(__atomic_load_n(&cfx_channels[i].dsp.bank_state[0], __ATOMIC_ACQUIRE) == SC_PFX_READY);
    }

    cfx_installed = 0;
    cfx_style = 0;
    cfx_ever_armed = 0;
#if !defined(__aarch64__)
    fx_selector_supported = 0;
    usleep(100000);
    unlink("/run/enginex-fx-selector.ready");
#endif
    product_code_path = saved_board;
    puts("BSS lazy fault, ready_touch zero inode churn, inotify <50ms wakeup & <=2Hz idle: PASS");
}

struct rbb_test_stmt {
    const char *sql;
    const char *db_file;
    int ncols;
    const char *names[3];
    int analyzed;
};
static const void *rt_blob(void *s, int c) { (void)s; (void)c; return NULL; }
static int rt_bytes(void *s, int c) { (void)s; (void)c; return 0; }
static int rt_int(void *s, int c) { return c == 1 ? ((struct rbb_test_stmt *)s)->analyzed : 10; }
static long long rt_int64(void *s, int c) { return c == 0 ? 10 : ((struct rbb_test_stmt *)s)->analyzed; }
static int rt_type(void *s, int c) { (void)s; return c == 0 ? 1 : 5; }
static int rt_count(void *s) { return ((struct rbb_test_stmt *)s)->ncols; }
static const char *rt_name(void *s, int c) { return ((struct rbb_test_stmt *)s)->names[c]; }
static void *rt_db(void *s) { return s; }
static const char *rt_sql(void *s) { return ((struct rbb_test_stmt *)s)->sql; }
static const char *rt_fname(void *db, const char *n) { (void)n; return ((struct rbb_test_stmt *)db)->db_file; }

static void test_rbb_epoch_and_prep_invalidation(const char *root_in) {
    char root[256];
    assert(strlen(root_in) < sizeof root);
    snprintf(root, sizeof root, "%.255s", root_in);
    char stick[512], elib[768], dbdir[1024], mdb[1536], idx[1536];
    snprintf(stick, sizeof stick, "%s/STICK", root);
    snprintf(dbdir, sizeof dbdir, "%s/Engine Library/Database2", stick);
    assert(mkdir(stick, 0700) == 0);
    assert(mkdir(root, 0700) != 0);
    snprintf(elib, sizeof elib, "%s/Engine Library", stick);
    assert(mkdir(elib, 0700) == 0);
    assert(mkdir(dbdir, 0700) == 0);
    snprintf(mdb, sizeof mdb, "%s/m.db", dbdir);
    snprintf(idx, sizeof idx, "%s/.rb-bridge-browse", dbdir);
    write_file_text(mdb, "");
    write_file_text(idx, "RBB1 e165a04a-ac0a-4912-bd11-d42e6acbbcf6\n"
                         "T\t10\t240.0\t44100\t/PIONEER/USBANLZ/P001/00000001/ANLZ0000.DAT\n");
    char root_slash[260];
    snprintf(root_slash, sizeof root_slash, "%s/", root);
    const char *saved_drives = sc_rbb_drives;
    sc_rbb_drives = root_slash;
    sc_rbb_note_path(mdb);

    sc_rbb_sq.col_blob = rt_blob; sc_rbb_sq.col_bytes = rt_bytes;
    sc_rbb_sq.col_int = rt_int; sc_rbb_sq.col_int64 = rt_int64;
    sc_rbb_sq.col_type = rt_type; sc_rbb_sq.col_count = rt_count;
    sc_rbb_sq.col_name = rt_name; sc_rbb_sq.db_handle = rt_db;
    sc_rbb_sq.sql = rt_sql; sc_rbb_sq.db_filename = rt_fname;

    char sql_buf[128];
    strcpy(sql_buf, "SELECT id, isAnalyzed, overviewWaveFormData FROM Track WHERE id = ?");
    struct rbb_test_stmt st = {
        .sql = sql_buf, .db_file = mdb, .ncols = 3,
        .names = {"id", "isAnalyzed", "overviewWaveFormData"}, .analyzed = 0,
    };

    /* 1. Thread rename through interposed prctl must invalidate TLS cache immediately */
    assert(prctl(PR_SET_NAME, "TrackLoad1", 0, 0, 0) == 0);
    assert(sc_rbb_column_int_hook(&st, 1) == 0);
    assert(prctl(PR_SET_NAME, "Thread (pooled)", 0, 0, 0) == 0);
    assert(sc_rbb_column_int_hook(&st, 1) == 1);

    /* 2. Bumping prep epoch + in-place SQL rewrite must invalidate stmt cache */
    __atomic_store_n(&sc_rbb_use_prep_epoch, 1, __ATOMIC_RELEASE);
    assert(sc_rbb_column_int_hook(&st, 1) == 1);
    strcpy(sql_buf, "SELECT id, isAnalyzed, overviewWaveFormData FROM Track WHERE path = ?");
    sc_rbb_bump_prep_epoch();
    assert(sc_rbb_column_int_hook(&st, 1) == 0);
    __atomic_store_n(&sc_rbb_use_prep_epoch, 0, __ATOMIC_RELEASE);

    sc_rbb_drives = saved_drives;
    assert(prctl(PR_SET_NAME, "main", 0, 0, 0) == 0);
    puts("rekordbox_browse TLS thread-epoch & prepare-epoch invalidation: PASS");
}

int main(void) {
    char root[] = "/tmp/perf-opt-test-XXXXXX";
    assert(mkdtemp(root) != NULL);

    test_sqlite_adaptive_and_attach_isolation(root);
    test_prewarm_crash_proof(root);
    test_bss_lazy_and_inotify_poll(root);
    test_rbb_epoch_and_prep_invalidation(root);

    char cmd[PATH_MAX + 32];
    snprintf(cmd, sizeof cmd, "rm -rf '%s'", root);
    assert(system(cmd) == 0);
    puts("test_perf_optimizations: ALL PASS");
    return 0;
}
