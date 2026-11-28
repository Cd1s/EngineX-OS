// Unit tests for OfflineAnalyzer stream overview peak swap and Engine next-load fallback:
//   cc -O2 -Wall -Wextra -Itools/ui-mod tools/ui-mod/test_stream_overview.c -lsqlite3 -ldl -lpthread -lm -o out/test_stream_overview
#define ENGINE_UI_HOOK_TEST
int hook_test_engine;
#include "engine_ui_hook.c"
#include <assert.h>
#include <sqlite3.h>

static const char *fake_db_name_override;
static int fake_db_ro_override;

static int ov_exec(void *db, const char *sql, int (*row)(void *, int, char **, char **), void *arg, char **err) {
    return sqlite3_exec(db, sql, row, arg, err);
}
static const char *ov_main(void *db, const char *name) {
    return fake_db_name_override ? fake_db_name_override : sqlite3_db_filename(db, name);
}
static int ov_ro(void *db, const char *name) {
    (void)db;
    (void)name;
    return fake_db_ro_override;
}

static void put_be64(uchar *p, uint64_t v) {
    for (int i = 0; i < 8; i++) p[i] = (uchar)(v >> (56 - 8 * i));
}

static void put_le32(uchar *p, uint32_t v) {
    p[0] = (uchar)v;
    p[1] = (uchar)(v >> 8);
    p[2] = (uchar)(v >> 16);
    p[3] = (uchar)(v >> 24);
}

static void build_raw_overview(uchar raw[SC_STREAM_OV_RAW_LEN], uchar low, uchar mid, uchar high) {
    memset(raw, 0, SC_STREAM_OV_RAW_LEN);
    put_be64(raw, SC_STREAM_OV_BINS);
    put_be64(raw + 8, SC_STREAM_OV_BINS);
    double step = 4410.0;
    uint64_t step_bits = 0;
    memcpy(&step_bits, &step, 8);
    put_be64(raw + 16, step_bits);
    for (size_t i = 0; i < SC_STREAM_OV_BINS; i++) {
        raw[24 + i * 3 + 0] = low;
        raw[24 + i * 3 + 1] = mid;
        raw[24 + i * 3 + 2] = high;
    }
    raw[SC_STREAM_OV_RAW_LEN - 3] = low;
    raw[SC_STREAM_OV_RAW_LEN - 2] = mid;
    raw[SC_STREAM_OV_RAW_LEN - 1] = high;
}

static size_t build_sidecar(uchar *out, size_t cap, const uchar raw[SC_STREAM_OV_RAW_LEN], const uchar *z, size_t z_len) {
    size_t total = SC_STREAM_OV_HDR_LEN + SC_STREAM_OV_RAW_LEN + z_len;
    assert(total <= cap);
    memcpy(out, SC_STREAM_OV_MAGIC, 5);
    put_le32(out + 5, SC_STREAM_OV_RAW_LEN);
    put_le32(out + 9, (uint32_t)z_len);
    memcpy(out + SC_STREAM_OV_HDR_LEN, raw, SC_STREAM_OV_RAW_LEN);
    memcpy(out + SC_STREAM_OV_HDR_LEN + SC_STREAM_OV_RAW_LEN, z, z_len);
    uint32_t crc = sc_ov_crc32(out + SC_STREAM_OV_HDR_LEN, SC_STREAM_OV_RAW_LEN + z_len);
    put_le32(out + 13, crc);
    return total;
}

static int emit_calls;
static int emit_sig;
static size_t emit_len;
static uchar emit_buf[SC_STREAM_OV_RAW_LEN + 64];

static void fake_activate(void *sender, const void *meta, int sig, void **args) {
    (void)sender;
    (void)meta;
    emit_calls++;
    emit_sig = sig;
    if (args && args[1] && (sig == OA_OVERVIEW || sig == OA_OVERVIEW_RGB)) {
        const struct oa_bytes *b = args[1];
        emit_len = (size_t)b->size;
        if (emit_len <= sizeof emit_buf) memcpy(emit_buf, b->ptr, emit_len);
    }
}

static void feed_chunked_overview(void *runner, const uchar stock_raw[SC_STREAM_OV_RAW_LEN], size_t chunks) {
    assert(SC_STREAM_OV_BINS % chunks == 0);
    size_t step_bins = SC_STREAM_OV_BINS / chunks;
    uchar chunk[SC_STREAM_OV_RAW_LEN];
    for (size_t c = 0; c < chunks; c++) {
        size_t len = 24u + step_bins * 3u + 3u;
        put_be64(chunk, step_bins);
        put_be64(chunk + 8, SC_STREAM_OV_BINS);
        memcpy(chunk + 16, stock_raw + 16, 8);
        memcpy(chunk + 24, stock_raw + 24 + c * step_bins * 3u, step_bins * 3u);
        memcpy(chunk + 24 + step_bins * 3u, stock_raw + SC_STREAM_OV_RAW_LEN - 3u, 3);
        struct oa_bytes qb = {NULL, (char *)chunk, (ssize_t)len};
        void *cargs[2] = {NULL, &qb};
        oa_activate_stream_ov(runner, oa_meta, OA_OVERVIEW, cargs);
    }
    double bpm = 155.0;
    void *dargs[2] = {NULL, &bpm};
    oa_activate_stream_ov(runner, oa_meta, OA_DONE, dargs);
}

static int fake_refs;
static uchar fake_alloc[SC_STREAM_OV_RAW_LEN + 64];
static void fake_make_bytes(struct oa_bytes *out, const char *data, ssize_t len) {
    assert(len >= 0 && (size_t)len <= sizeof fake_alloc);
    fake_refs = 2; // prevent free(&fake_refs) inside inline ~QByteArray
    memcpy(fake_alloc, data, (size_t)len);
    out->d = &fake_refs;
    out->ptr = (char *)fake_alloc;
    out->size = len;
}

static void touch_file(const char *path, const void *data, size_t len) {
    FILE *f = fopen(path, "wb");
    assert(f && fwrite(data, 1, len, f) == len && !fclose(f));
}

static size_t ascii_to_u16(const char *s, uint16_t *out, size_t cap) {
    size_t n = strlen(s);
    assert(n < cap);
    for (size_t i = 0; i < n; i++) out[i] = (unsigned char)s[i];
    out[n] = 0;
    return n;
}

static int file_count(const char *path, const char *needle) {
    FILE *f = fopen(path, "r");
    if (!f) return 0;
    char line[1024];
    int n = 0;
    while (fgets(line, sizeof line, f)) {
        if (strstr(line, needle)) n++;
    }
    fclose(f);
    return n;
}

static const uchar *oa_orig_raw;
static int oa_orig_mode; // 0=full, 1=partial(2/4), 2=stopped, 3=odd passthrough, 4=empty
static void fake_oa_orig(void *o, const struct oa_string *path, const uchar *prefs, int overview_size) {
    (void)path;
    (void)prefs;
    (void)overview_size;
    if (oa_orig_mode == 3) {
        uchar odd[SC_STREAM_OV_RAW_LEN];
        memcpy(odd, oa_orig_raw, sizeof odd);
        put_be64(odd + 8, 512);
        struct oa_bytes qb = {NULL, (char *)odd, SC_STREAM_OV_RAW_LEN};
        void *args[2] = {NULL, &qb};
        oa_activate_stream_ov(o, oa_meta, OA_OVERVIEW, args);
        double bpm = 155.0;
        void *dargs[2] = {NULL, &bpm};
        oa_activate_stream_ov(o, oa_meta, OA_DONE, dargs);
        return;
    }
    if (oa_orig_mode == 4) {
        double bpm = 155.0;
        void *dargs[2] = {NULL, &bpm};
        oa_activate_stream_ov(o, oa_meta, OA_DONE, dargs);
        return;
    }
    size_t emit_chunks = (oa_orig_mode == 0) ? 4 : 2;
    size_t step_bins = SC_STREAM_OV_BINS / 4;
    uchar chunk[SC_STREAM_OV_RAW_LEN];
    for (size_t c = 0; c < emit_chunks; c++) {
        size_t len = 24u + step_bins * 3u + 3u;
        put_be64(chunk, step_bins);
        put_be64(chunk + 8, SC_STREAM_OV_BINS);
        memcpy(chunk + 16, oa_orig_raw + 16, 8);
        memcpy(chunk + 24, oa_orig_raw + 24 + c * step_bins * 3u, step_bins * 3u);
        memcpy(chunk + 24 + step_bins * 3u, oa_orig_raw + SC_STREAM_OV_RAW_LEN - 3u, 3);
        struct oa_bytes qb = {NULL, (char *)chunk, (ssize_t)len};
        void *cargs[2] = {NULL, &qb};
        oa_activate_stream_ov(o, oa_meta, OA_OVERVIEW, cargs);
    }
    if (oa_orig_mode == 2) {
        __atomic_store_n((uchar *)o + OA_STOP, 1, __ATOMIC_RELEASE);
        oa_activate_stream_ov(o, oa_meta, OA_STOPPED, NULL);
        return;
    }
    double bpm = 155.0;
    void *dargs[2] = {NULL, &bpm};
    oa_activate_stream_ov(o, oa_meta, OA_DONE, dargs);
}

#if !defined(__aarch64__)
static const char *fake_stmt_sql_str;
static void *fake_stmt_db_ptr;
static int fake_rbx_bind_fn(void *stmt, int i, long long v) {
    (void)stmt;
    (void)i;
    (void)v;
    return 0;
}
static int fake_rbx_prepare_fn(void *db, const char *s, int n, unsigned f, void *o, void **st, const char **t) {
    (void)db;
    (void)s;
    (void)n;
    (void)f;
    (void)o;
    (void)st;
    (void)t;
    return 0;
}
static const char *fake_stmt_sql_fn(void *stmt) {
    (void)stmt;
    return fake_stmt_sql_str;
}
static void *fake_stmt_db_fn(void *stmt) {
    (void)stmt;
    return fake_stmt_db_ptr;
}
#endif

static void assert_perf_hex(sqlite3 *db, long long track_id, const char *expected) {
    sqlite3_stmt *st = NULL;
    char sql[256];
    snprintf(sql, sizeof sql,
             "SELECT hex(trackData)||'/'||hex(overviewWaveFormData)||'/'||hex(beatData)||'/'||hex(quickCues)||'/'||hex(loops) "
             "FROM PerformanceData WHERE trackId=%lld",
             track_id);
    assert(sqlite3_prepare_v2(db, sql, -1, &st, NULL) == SQLITE_OK);
    assert(sqlite3_step(st) == SQLITE_ROW);
    const char *got = (const char *)sqlite3_column_text(st, 0);
    assert(got && !strcmp(got, expected));
    sqlite3_finalize(st);
}

int main(void) {
    char tmp[] = "/tmp/stream-ov-test-XXXXXX";
    assert(mkdtemp(tmp));
    char ovdir[128], dldir[128], reldir[32], logpath[128];
    assert(snprintf(ovdir, sizeof ovdir, "%s/ov", tmp) < (int)sizeof ovdir);
    assert(snprintf(dldir, sizeof dldir, "%s/dl/", tmp) < (int)sizeof dldir);
    assert(snprintf(logpath, sizeof logpath, "%s/oa.log", tmp) < (int)sizeof logpath);
    snprintf(reldir, sizeof reldir, "rel/");
    assert(!mkdir(ovdir, 0755));
    assert(!mkdir(dldir, 0755));

    sc_stream_ov_dir = ovdir;
    sc_stream_ov_downloads = dldir;
    sc_stream_ov_downloads_rel = reldir;
    oa_log_path = logpath;

    // Download path matching 40-hex key
    const char *key = "0123456789abcdef0123456789abcdef01234567";
    char audio[256];
    snprintf(audio, sizeof audio, "%s%s.flac", dldir, key);
    uchar fake_audio[128] = "fLaC-test-payload";
    touch_file(audio, fake_audio, sizeof fake_audio);

    assert(sc_stream_ov_download_key(audio, dldir) != NULL);
    char am_mp4[256];
    snprintf(am_mp4, sizeof am_mp4, "%s%s.mp4", dldir, key);
    assert(sc_stream_ov_download_key(am_mp4, dldir) == NULL);
    assert(sc_stream_ov_download_key("/media/usb/song.flac", dldir) == NULL);

    char fp[65];
    assert(sc_stream_ov_fingerprint(audio, fp));

    uchar stock_raw[SC_STREAM_OV_RAW_LEN], peak_raw[SC_STREAM_OV_RAW_LEN];
    build_raw_overview(stock_raw, 10, 12, 8);
    build_raw_overview(peak_raw, 90, 110, 45);
    static const uchar z_payload[] = {0x00, 0x00, 0x0c, 0x1b, 0x78, 0x9c, 0x03, 0x00, 0x00, 0x00, 0x00, 0x01};
    uchar sc[8192];
    size_t sc_len = build_sidecar(sc, sizeof sc, peak_raw, z_payload, sizeof z_payload);

    // Sidecar validation cases
    const unsigned char *p_raw = NULL, *p_z = NULL;
    size_t p_zlen = 0;
    assert(sc_stream_ov_parse(sc, sc_len, &p_raw, &p_z, &p_zlen));
    sc[25] ^= 1;
    assert(!sc_stream_ov_parse(sc, sc_len, &p_raw, &p_z, &p_zlen));
    sc[25] ^= 1;
    assert(!sc_stream_ov_parse(sc, sc_len - 1, &p_raw, &p_z, &p_zlen));

    // Setup OfflineAnalyzer hook simulation
    int dummy_meta = 0;
    uchar fake_runner[64] = {0};
    oa_meta = &dummy_meta;
    oa_activate = fake_activate;
    oa_make_bytes = fake_make_bytes;
    struct oa_bytes stock_qb = {NULL, (char *)stock_raw, SC_STREAM_OV_RAW_LEN};
    void *args[2] = {NULL, &stock_qb};

    // 1. Missing sidecar -> chunked stock assembled and emitted untouched at OA_DONE
    oa_stream_ov_ctx.active = 1;
    oa_stream_ov_ctx.emitted = 0;
    sc_stream_ov_accum_reset(&oa_stream_ov_ctx.accum);
    oa_stream_ov_ctx.obj = fake_runner;
    snprintf(oa_stream_ov_ctx.path, sizeof oa_stream_ov_ctx.path, "%s", audio);
    emit_calls = 0;
    feed_chunked_overview(fake_runner, stock_raw, 4);
    assert(emit_calls == 2 && emit_sig == OA_DONE && emit_len == SC_STREAM_OV_RAW_LEN &&
           !memcmp(emit_buf, stock_raw, SC_STREAM_OV_RAW_LEN));

    // 2. Broken sidecar -> fail open with assembled stock
    char sc_path[512], ready_path[256];
    snprintf(sc_path, sizeof sc_path, "%s/%s.ov", ovdir, fp);
    snprintf(ready_path, sizeof ready_path, "%s/.ready", ovdir);
    sc[30] ^= 0xff;
    touch_file(sc_path, sc, sc_len);
    sc[30] ^= 0xff;
    oa_stream_ov_ctx.emitted = 0;
    sc_stream_ov_accum_reset(&oa_stream_ov_ctx.accum);
    emit_calls = 0;
    feed_chunked_overview(fake_runner, stock_raw, 4);
    assert(emit_calls == 2 && emit_sig == OA_DONE && emit_len == SC_STREAM_OV_RAW_LEN &&
           !memcmp(emit_buf, stock_raw, SC_STREAM_OV_RAW_LEN));

    // 3. Valid sidecar -> swaps OA_OVERVIEW at OA_DONE, keeps OA_OVERVIEW_RGB and unexpected formats untouched
    touch_file(sc_path, sc, sc_len);
    touch_file(ready_path, "", 0);
    oa_stream_ov_ctx.emitted = 0;
    sc_stream_ov_accum_reset(&oa_stream_ov_ctx.accum);
    emit_calls = 0;
    feed_chunked_overview(fake_runner, stock_raw, 4);
    assert(emit_calls == 2 && emit_sig == OA_DONE && emit_len == SC_STREAM_OV_RAW_LEN &&
           !memcmp(emit_buf, peak_raw, SC_STREAM_OV_RAW_LEN));

    emit_calls = 0;
    oa_activate_stream_ov(fake_runner, oa_meta, OA_OVERVIEW_RGB, args);
    assert(emit_calls == 1 && !memcmp(emit_buf, stock_raw, SC_STREAM_OV_RAW_LEN));

    uchar odd_raw[SC_STREAM_OV_RAW_LEN];
    memcpy(odd_raw, stock_raw, sizeof odd_raw);
    put_be64(odd_raw + 8, 512);
    struct oa_bytes odd_qb = {NULL, (char *)odd_raw, SC_STREAM_OV_RAW_LEN};
    void *odd_args[2] = {NULL, &odd_qb};
    oa_stream_ov_ctx.emitted = 0;
    sc_stream_ov_accum_reset(&oa_stream_ov_ctx.accum);
    emit_calls = 0;
    oa_activate_stream_ov(fake_runner, oa_meta, OA_OVERVIEW, odd_args);
    assert(emit_calls == 1 && !memcmp(emit_buf, odd_raw, SC_STREAM_OV_RAW_LEN));
    oa_stream_ov_ctx.active = 0;

    // 4. Engine next-load SQLite fallback: updates ONLY overviewWaveFormData on analyzed streaming row
    char db_path[128];
    snprintf(db_path, sizeof db_path, "%s/stm.db", tmp);
    sqlite3 *db = NULL;
    assert(sqlite3_open(db_path, &db) == SQLITE_OK);
    char rel_dl[128];
    assert(snprintf(rel_dl, sizeof rel_dl, "%s%s.flac", reldir, key) < (int)sizeof rel_dl);
    assert(sqlite3_exec(db,
                        "CREATE TABLE Track (id INTEGER PRIMARY KEY, uri TEXT, label TEXT, path TEXT, isAnalyzed INTEGER);"
                        "CREATE TABLE PerformanceData (trackId INTEGER PRIMARY KEY, trackData BLOB, overviewWaveFormData BLOB, beatData BLOB, quickCues BLOB, loops BLOB);"
                        "INSERT INTO Track VALUES (1, 'streaming://TIDAL/Track/99', '', '', 1);"
                        "INSERT INTO Track VALUES (2, 'streaming://TIDAL/Track/100', 'rekordbox [128 BPM]', '', 1);"
                        "INSERT INTO Track VALUES (3, 'streaming://TIDAL/Track/101', '', '', 0);",
                        NULL, NULL, NULL) == SQLITE_OK);
    char upd_paths[512];
    snprintf(upd_paths, sizeof upd_paths,
             "UPDATE Track SET path = '%s' WHERE id IN (1,2,3);"
             "INSERT INTO PerformanceData VALUES (1, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (2, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (3, NULL, NULL, NULL, NULL, NULL);",
             rel_dl);
    assert(sqlite3_exec(db, upd_paths, NULL, NULL, NULL) == SQLITE_OK);

    struct sc_stream_ov_sqlite q = {ov_exec, ov_main, ov_ro};
    char audio_out[256];
    const char *r1 = sc_stream_ov_fill_track(&q, db, 1, audio_out, sizeof audio_out);
    assert(r1 && !strcmp(r1, "stream-ov-db-swap") && !strcmp(audio_out, audio));
    const char *r1b = sc_stream_ov_fill_track(&q, db, 1, audio_out, sizeof audio_out);
    assert(r1b && !strcmp(r1b, "stream-ov-db-current"));
    assert(!sc_stream_ov_fill_track(&q, db, 2, NULL, 0)); // rekordbox label ignored
    assert(!sc_stream_ov_fill_track(&q, db, 3, NULL, 0)); // unanalyzed trackData NULL ignored
    assert_perf_hex(db, 1, "DEADBEEF/00000C1B789C030000000001/CAFE/BABE/F00D");
    sqlite3_close(db);

    // 5. Stage 3 regressions: drive m.db / stream-save relative paths, rbx_bind dispatch,
    //    local SD non-interference, and complete oa.log outcome logging + dedup.
    char mdb_path[128];
    snprintf(mdb_path, sizeof mdb_path, "%s/m.db", tmp);
    sqlite3 *mdb = NULL;
    assert(sqlite3_open(mdb_path, &mdb) == SQLITE_OK);
    assert(sqlite3_exec(mdb,
                        "CREATE TABLE Track (id INTEGER PRIMARY KEY, uri TEXT, label TEXT, path TEXT, isAnalyzed INTEGER);"
                        "CREATE TABLE PerformanceData (trackId INTEGER PRIMARY KEY, trackData BLOB, overviewWaveFormData BLOB, beatData BLOB, quickCues BLOB, loops BLOB);",
                        NULL, NULL, NULL) == SQLITE_OK);
    char drive_sql[2048];
    snprintf(drive_sql, sizeof drive_sql,
             "INSERT INTO Track VALUES (10, NULL, '', '../Contents/Artist/Track.flac', 1);"
             "INSERT INTO Track VALUES (11, 'streaming://TIDAL/Track/1796', 'Deezer', '../../../data/downloads/TIDAL/%s.flac', 1);"
             "INSERT INTO Track VALUES (12, 'streaming://TIDAL/Track/1797', 'Deezer', '../../../downloads/TIDAL/%s.flac', 1);"
             "INSERT INTO Track VALUES (13, 'streaming://TIDAL/Track/1798', 'Deezer', '../../../data/downloads/TIDAL/%s.temp', 1);"
             "INSERT INTO Track VALUES (14, 'streaming://TIDAL/Track/1799', 'Deezer', '../../../data/downloads/TIDAL/%s.mp4', 1);"
             "INSERT INTO PerformanceData VALUES (10, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (11, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (12, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (13, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');"
             "INSERT INTO PerformanceData VALUES (14, X'deadbeef', X'0102', X'cafe', X'babe', X'f00d');",
             key, key, key, key);
    assert(sqlite3_exec(mdb, drive_sql, NULL, NULL, NULL) == SQLITE_OK);

    // 5a. Selected SD/USB drive (/media/TESTSD/.../m.db) with ../../../data/downloads/TIDAL/
    fake_db_name_override = "/media/TESTSD/Engine Library/Database2/m.db";
    assert(!sc_stream_ov_fill_track(&q, mdb, 10, NULL, 0)); // local SD track untouched
    assert_perf_hex(mdb, 10, "DEADBEEF/0102/CAFE/BABE/F00D");
    const char *r11 = sc_stream_ov_fill_track(&q, mdb, 11, audio_out, sizeof audio_out);
    assert(r11 && !strcmp(r11, "stream-ov-db-swap") && !strcmp(audio_out, audio));
    assert_perf_hex(mdb, 11, "DEADBEEF/00000C1B789C030000000001/CAFE/BABE/F00D");
    const char *r11b = sc_stream_ov_fill_track(&q, mdb, 11, NULL, 0);
    assert(r11b && !strcmp(r11b, "stream-ov-db-current"));
    assert(!sc_stream_ov_fill_track(&q, mdb, 13, NULL, 0)); // .temp still downloading
    const char *r14 = sc_stream_ov_fill_track(&q, mdb, 14, NULL, 0);
    assert(r14 && !strcmp(r14, "stream-ov-db-skip-ext")); // .mp4 unsupported container
    assert_perf_hex(mdb, 14, "DEADBEEF/0102/CAFE/BABE/F00D");

    // 5b. Internal stream-save drive (/data/enginex/stream-save/.../m.db) with ../../../downloads/TIDAL/
    fake_db_name_override = "/data/enginex/stream-save/Engine Library/Database2/m.db";
    const char *r12 = sc_stream_ov_fill_track(&q, mdb, 12, audio_out, sizeof audio_out);
    assert(r12 && !strcmp(r12, "stream-ov-db-swap"));
    assert_perf_hex(mdb, 12, "DEADBEEF/00000C1B789C030000000001/CAFE/BABE/F00D");

    // 5c. Remote Link net:// ignored, read-only DB skipped
    assert(sqlite3_exec(mdb, "UPDATE PerformanceData SET overviewWaveFormData = X'0102' WHERE trackId = 12", NULL, NULL, NULL) == SQLITE_OK);
    fake_db_name_override = "net://1234/m.db";
    assert(!sc_stream_ov_fill_track(&q, mdb, 12, NULL, 0));
    fake_db_name_override = "/media/TESTSD/Engine Library/Database2/m.db";
    fake_db_ro_override = 1;
    const char *r12ro = sc_stream_ov_fill_track(&q, mdb, 12, NULL, 0);
    assert(r12ro && !strcmp(r12ro, "stream-ov-db-ro"));
    assert_perf_hex(mdb, 12, "DEADBEEF/0102/CAFE/BABE/F00D");
    fake_db_ro_override = 0;

    // 5d. Evicted/waiting audio, corrupt sidecar, missing sidecar status tags
    assert(sqlite3_exec(mdb, "UPDATE PerformanceData SET overviewWaveFormData = X'0102' WHERE trackId = 11", NULL, NULL, NULL) == SQLITE_OK);
    char audio_tmp[264];
    assert(snprintf(audio_tmp, sizeof audio_tmp, "%s.off", audio) < (int)sizeof audio_tmp);
    assert(!rename(audio, audio_tmp));
    const char *rwait = sc_stream_ov_fill_track(&q, mdb, 11, NULL, 0);
    assert(rwait && !strcmp(rwait, "stream-ov-db-wait"));
    assert(!rename(audio_tmp, audio));

    sc[30] ^= 0xff;
    touch_file(sc_path, sc, sc_len);
    sc[30] ^= 0xff;
    const char *rbad = sc_stream_ov_fill_track(&q, mdb, 11, NULL, 0);
    assert(rbad && !strcmp(rbad, "stream-ov-db-bad"));

    unlink(sc_path);
    const char *rmiss = sc_stream_ov_fill_track(&q, mdb, 11, NULL, 0);
    assert(rmiss && !strcmp(rmiss, "stream-ov-db-miss"));
    touch_file(sc_path, sc, sc_len);

#if !defined(__aarch64__)
    // 5e. Exact Stage 3 deck regression: rbx_bind with sc_rbs_enabled=1 and /media/TESTSD drive
    //     must still invoke stream_ov_fill on PerformanceData reads and log one stream-ov-db-swap line.
    unlink(logpath);
    rbx_bind_original = fake_rbx_bind_fn;
    rbx_prepare_original = fake_rbx_prepare_fn;
    rbx_statement_sql = fake_stmt_sql_fn;
    rbx_statement_db = fake_stmt_db_fn;
    rbx_sqlite.exec = ov_exec;
    rbx_sqlite.filename = ov_main;
    rbx_sqlite.db_readonly = ov_ro;
    sc_rbs_enabled = 1;
    shadow_analysis_enabled = 0;
    fake_stmt_db_ptr = mdb;
    fake_stmt_sql_str = SC_SHADOW_SELECT "?";
    fake_db_name_override = "/media/TESTSD/Engine Library/Database2/m.db";
    int dummy_stmt = 0;

    // Local SD track read: must leave PerformanceData and oa.log untouched.
    assert(rbx_bind(&dummy_stmt, 1, 10) == 0);
    assert_perf_hex(mdb, 10, "DEADBEEF/0102/CAFE/BABE/F00D");
    assert(file_count(logpath, "stream-ov-db-") == 0);

    // Analyzed streamed track on drive m.db: first bind swaps; 3 immediate repeat binds deduplicate.
    for (int k = 0; k < 4; k++) assert(rbx_bind(&dummy_stmt, 1, 11) == 0);
    assert_perf_hex(mdb, 11, "DEADBEEF/00000C1B789C030000000001/CAFE/BABE/F00D");
    assert(file_count(logpath, "stream-ov-db-swap ") == 1);
    assert(file_count(logpath, "stream-ov-db-current ") == 0);
#endif

    // 5f. Complete OfflineAnalyzer oa_process outcome logging coverage
    unlink(logpath);
    oa_orig = fake_oa_orig;
    oa_orig_raw = stock_raw;
    oa_stream_ov_slot = (uintptr_t *)&oa_activate;
    uint16_t u16_audio[256], u16_mp4[256];
    struct oa_string s_audio = {NULL, u16_audio, (ssize_t)ascii_to_u16(audio, u16_audio, 256)};
    struct oa_string s_mp4 = {NULL, u16_mp4, (ssize_t)ascii_to_u16(am_mp4, u16_mp4, 256)};
    uchar prefs_main[32] = {0}, prefs_rgb[32] = {0};
    prefs_rgb[12] = 1;

    oa_orig_mode = 0;
    oa_process(fake_runner, &s_mp4, prefs_main, SC_STREAM_OV_BINS);
    oa_process(fake_runner, &s_audio, prefs_rgb, SC_STREAM_OV_BINS);
    touch_file(sc_path, sc, sc_len);
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // swap
    unlink(sc_path);
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // miss
    sc[30] ^= 0xff;
    touch_file(sc_path, sc, sc_len);
    sc[30] ^= 0xff;
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // bad
    oa_orig_mode = 1;
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // partial
    oa_orig_mode = 2;
    memset(fake_runner, 0, sizeof fake_runner);
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // stopped
    memset(fake_runner, 0, sizeof fake_runner);
    oa_orig_mode = 3;
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // passthrough
    oa_orig_mode = 4;
    oa_process(fake_runner, &s_audio, prefs_main, SC_STREAM_OV_BINS); // empty

    assert(file_count(logpath, "stream-ov-skip-ext ") == 1);
    assert(file_count(logpath, "stream-ov-skip-rgb ") == 1);
    assert(file_count(logpath, "stream-ov-swap ") == 1);
    assert(file_count(logpath, "stream-ov-miss ") == 1);
    assert(file_count(logpath, "stream-ov-bad ") == 1);
    assert(file_count(logpath, "stream-ov-partial ") == 1);
    assert(file_count(logpath, "stream-ov-stopped ") == 1);
    assert(file_count(logpath, "stream-ov-passthrough ") == 1);
    assert(file_count(logpath, "stream-ov-empty ") == 1);

    fake_db_name_override = NULL;
    sqlite3_close(mdb);

    puts("test_stream_overview PASS");
    return 0;
}
