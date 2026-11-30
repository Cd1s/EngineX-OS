/* Drive Removal Protection (libengine-ui-hook.so, settings.conf drive_protect, default on).
 *
 * Stock Engine on every standalone unit already copies a loaded local track to
 * /data/inMusicTempFiles (airCachedFileFactory + FileCachingThread). Once a copy is complete
 * (task state 4) a surprise pull keeps the deck playing from it: notifyDeviceChanged calls
 * releaseOriginalFile on every cachedFileMap entry of the drive. This header only feeds that
 * stock path; it never copies, reads or plays anything itself:
 *
 *   1. Free space (sc_dp_cache_bavail): the factory skips the copy ("Couldn't cache file") when
 *      boost::filesystem::space("/data/inMusicTempFiles").available is below the track size.
 *      With the setting on, that one statvfs answer is lowered to min(available - headroom,
 *      150 MiB), headroom = min(256 MiB, a quarter of /data), so stock logic itself skips tracks
 *      above 150 MiB and copies that would eat into the headroom.
 *   2. Sooner (sc_dp_is_temp_copy_fd): FileCachingThread calls fdatasync every 2 MiB on the copy.
 *      The copy is a throw-away file Engine makes again after a restart, so with the setting on
 *      that fdatasync returns 0 at once; every other fd (databases, settings, sticks) is synced.
 *   3. "Eject anyway" (sc_dp_release_if_fully_cached): EjectDriveJob::forceStop asks a callback
 *      per deck whether to unload it. With the setting on, a deck whose track is at most 150 MiB
 *      and whose every cachedFileMap entry reached state 4 has the stick handles released the
 *      way stock does on a pull (the entries' own invokers, under the map's own mutex), and is
 *      not unloaded. Anything else (copy not complete, no copy, too big) unloads as in stock.
 *      The job then waits for "no deck uses the drive" before it releases and unmounts it; once a
 *      forceStop pass kept every deck it found on the drive (sc_dp_take_pass), that wait ends.
 *
 * Off (drive_protect=0, or hook feature drive-protect off): every path above is skipped.
 * Nothing here runs on the audio thread.
 */
#ifndef ENGINEX_DRIVE_PROTECT_H
#define ENGINEX_DRIVE_PROTECT_H

#include <limits.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#ifndef SC_DP_TEMP_DIR
#define SC_DP_TEMP_DIR "/data/inMusicTempFiles"
#endif

#define SC_DP_MAX_TRACK_BYTES (150ULL << 20)
#define SC_DP_MAX_HEADROOM_BYTES (256ULL << 20)
#define SC_DP_MAP_WALK_LIMIT 4096u

/* cachedFileMap is a static std::multimap<airCachedFile *, std::pair<std::string, std::function<void()>>>.
 * Offsets inside one _Rb_tree node (libstdc++ CXX11 ABI), checked against the stock code that
 * walks it (notifyDeviceChanged: gen1 0x6c8ec0, az04 0x82ea80), erases it (~airCachedFile: gen1
 * 0x17c6b90) and the invokers it stores (gen1 0x17c6804, az04 0x184b9a4: "cf->task->state == 4,
 * then releaseOriginalFile(cf)"). Offsets are relative to the header node / a node. */
#if defined(__aarch64__)
#define DP_RB_LEFT_OFF 0x10u    /* header._M_left = begin() */
#define DP_RB_KEY_OFF 0x20u     /* airCachedFile * */
#define DP_RB_PATH_OFF 0x28u    /* std::string original path: ptr, then size */
#define DP_RB_FUN_OFF 0x48u     /* std::function _Any_data: [0] = the airCachedFile * */
#define DP_RB_MGR_OFF 0x58u     /* _M_manager */
#define DP_RB_INV_OFF 0x60u     /* _M_invoker */
#define DP_CF_TASK_OFF 0x10u    /* airCachedFile -> caching task */
#define DP_TASK_STATE_OFF 0x10u /* task state, 4 = copy complete */
#else
#define DP_RB_LEFT_OFF 0x08u
#define DP_RB_KEY_OFF 0x10u
#define DP_RB_PATH_OFF 0x14u
#define DP_RB_FUN_OFF 0x2cu
#define DP_RB_MGR_OFF 0x34u
#define DP_RB_INV_OFF 0x38u
#define DP_CF_TASK_OFF 0x08u
#define DP_TASK_STATE_OFF 0x08u
#endif

static inline uint64_t sc_dp_headroom(uint64_t total_bytes) {
    uint64_t quarter = total_bytes / 4u;
    return quarter < SC_DP_MAX_HEADROOM_BYTES ? quarter : SC_DP_MAX_HEADROOM_BYTES;
}

/* Bytes the stock space check may see: min(avail - headroom, 150 MiB), 0 when below the headroom.
 * Stock copies a track when this is >= its size, so the copy happens exactly when
 * size <= 150 MiB and avail - size >= headroom. */
static inline uint64_t sc_dp_cache_avail(uint64_t total_bytes, uint64_t avail_bytes) {
    uint64_t reserve = sc_dp_headroom(total_bytes);
    uint64_t left = avail_bytes > reserve ? avail_bytes - reserve : 0;
    return left < SC_DP_MAX_TRACK_BYTES ? left : SC_DP_MAX_TRACK_BYTES;
}

/* New f_bavail in f_frsize blocks (rounded down) for the given statvfs block counts. */
static inline uint64_t sc_dp_cache_bavail(uint64_t blocks, uint64_t bavail, uint64_t frsize) {
    if (!frsize) return bavail;
    uint64_t keep = sc_dp_cache_avail(blocks * frsize, bavail * frsize) / frsize;
    return keep < bavail ? keep : bavail;
}

/* The exact directory the cache factory asks about: SC_DP_TEMP_DIR, with or without trailing '/'. */
static inline int sc_dp_is_temp_dir(const char *path) {
    static const char dir[] = SC_DP_TEMP_DIR;
    if (!path || strncmp(path, dir, sizeof dir - 1)) return 0;
    for (path += sizeof dir - 1; *path == '/'; path++) {}
    return *path == 0;
}

/* 1 when fd is an open file directly inside SC_DP_TEMP_DIR (a copy, also after cleanup unlinked it). */
static inline int sc_dp_is_temp_copy_fd(int fd) {
    static const char dir[] = SC_DP_TEMP_DIR "/";
    char link[32], target[PATH_MAX];
    if (fd < 0) return 0;
    snprintf(link, sizeof link, "/proc/self/fd/%d", fd);
    ssize_t n = readlink(link, target, sizeof target - 1);
    if (n <= (ssize_t)(sizeof dir - 1)) return 0;
    target[n] = 0;
    return !strncmp(target, dir, sizeof dir - 1) && !strchr(target + sizeof dir - 1, '/');
}

typedef void (*sc_dp_rb_invoker_fn)(void *functor);
typedef void *(*sc_dp_rb_inc_fn)(void *node);

/* EjectDriveJob keeps its drive path (QString) at this offset: the precondition check gets
 * job + DP_JOB_PATH_OFF (run: az04 0x7c6ddc; forceStop: gen1 0x6440ec, az04 0x7c55e0), the
 * per-deck callback's capture[1] is the job (gen1 0x635c3c, az04 0x7ba874). */
#if defined(__aarch64__)
#define DP_JOB_PATH_OFF 0x148u
#else
#define DP_JOB_PATH_OFF 0xb4u
#endif
#define SC_DP_JOBS 4u
#define SC_DP_PASS_WINDOW_NS 5000000000ull

/* One "Eject anyway" pass per job: how many decks stock wanted to unload and how many were kept.
 * EjectDriveJob::run loops "check preconditions; if still in use and forced, forceStop", and
 * forceStop checks the preconditions itself before it asks about each deck, so the pass a
 * precondition check takes is the deck pass that ran since the job's previous check. */
struct sc_dp_job { const void *job; uint32_t on_drive, kept; uint64_t ns; };
static struct sc_dp_job dp_jobs[SC_DP_JOBS];
static pthread_mutex_t dp_jobs_mtx = PTHREAD_MUTEX_INITIALIZER;

static void sc_dp_note_deck(const void *job, int kept, uint64_t now) {
    if (!job) return;
    pthread_mutex_lock(&dp_jobs_mtx);
    struct sc_dp_job *slot = NULL;
    for (unsigned i = 0; i < SC_DP_JOBS && !slot; i++)
        if (dp_jobs[i].job == job) slot = &dp_jobs[i];
    for (unsigned i = 0; i < SC_DP_JOBS && !slot; i++) /* a free or the oldest slot */
        if (!dp_jobs[i].job || now - dp_jobs[i].ns > SC_DP_PASS_WINDOW_NS) slot = &dp_jobs[i];
    if (!slot) {
        slot = &dp_jobs[0];
        for (unsigned i = 1; i < SC_DP_JOBS; i++)
            if (dp_jobs[i].ns < slot->ns) slot = &dp_jobs[i];
    }
    if (slot->job != job) *slot = (struct sc_dp_job){job, 0, 0, now};
    slot->on_drive++;
    slot->kept += kept ? 1u : 0u;
    slot->ns = now;
    pthread_mutex_unlock(&dp_jobs_mtx);
}

/* At a precondition check of `job`: 1 when the deck pass since its previous check found decks on
 * the drive and kept every one of them, within the last few seconds. Starts the next pass. */
static int sc_dp_take_pass(const void *job, uint64_t now) {
    int only_kept = 0;
    pthread_mutex_lock(&dp_jobs_mtx);
    for (unsigned i = 0; i < SC_DP_JOBS; i++) {
        struct sc_dp_job *s = &dp_jobs[i];
        if (s->job != job) continue;
        only_kept = s->on_drive && s->kept == s->on_drive && now - s->ns <= SC_DP_PASS_WINDOW_NS;
        s->on_drive = s->kept = 0;
        break;
    }
    pthread_mutex_unlock(&dp_jobs_mtx);
    return only_kept;
}

static inline const char *sc_dp_node_path(const void *node, size_t *len) {
    *len = *(const size_t *)((const char *)node + DP_RB_PATH_OFF + sizeof(void *));
    return *(const char *const *)((const char *)node + DP_RB_PATH_OFF);
}

/* "Eject anyway" asked to unload the deck playing track_path (track_len bytes, a regular file of
 * track_size bytes). Under the map's own mutex: when the track is within the limit, at least one
 * cachedFileMap entry has that exact original path and every such entry's copy is complete
 * (state 4), call each entry's own invoker (stock releaseOriginalFile, as on a pull) and return
 * 1: keep the deck. Otherwise touch nothing and return 0: stock unload. */
static int sc_dp_release_if_fully_cached(pthread_mutex_t *map_mtx, void *map_header, sc_dp_rb_inc_fn rb_inc,
                                         const char *track_path, size_t track_len, uint64_t track_size) {
    if (!map_mtx || !map_header || !rb_inc || !track_path || !track_len || !track_size ||
        track_size > SC_DP_MAX_TRACK_BYTES)
        return 0;
    if (pthread_mutex_lock(map_mtx)) return 0;
    unsigned matched = 0;
    int ready = 1;
    void *begin = *(void *const *)((const char *)map_header + DP_RB_LEFT_OFF), *node = begin;
    unsigned step = 0;
    for (; node && node != map_header && step < SC_DP_MAP_WALK_LIMIT; step++, node = rb_inc(node)) {
        size_t len;
        const char *path = sc_dp_node_path(node, &len);
        if (!path || len != track_len || memcmp(path, track_path, track_len)) continue;
        matched++;
        void *cf = *(void *const *)((const char *)node + DP_RB_KEY_OFF);
        void *fun_cf = *(void *const *)((const char *)node + DP_RB_FUN_OFF);
        void *mgr = *(void *const *)((const char *)node + DP_RB_MGR_OFF);
        void *inv = *(void *const *)((const char *)node + DP_RB_INV_OFF);
        void *task = cf ? *(void *const *)((const char *)cf + DP_CF_TASK_OFF) : NULL;
        if (!cf || cf != fun_cf || !mgr || !inv || !task ||
            __atomic_load_n((const int *)((const char *)task + DP_TASK_STATE_OFF), __ATOMIC_ACQUIRE) != 4) {
            ready = 0;
            break;
        }
    }
    if (node && node != map_header) ready = 0; /* broke out early or the walk limit was hit */
    if (matched && ready) {
        for (node = begin; node && node != map_header; node = rb_inc(node)) {
            size_t len;
            const char *path = sc_dp_node_path(node, &len);
            if (!path || len != track_len || memcmp(path, track_path, track_len)) continue;
            sc_dp_rb_invoker_fn inv = *(const sc_dp_rb_invoker_fn *)((const char *)node + DP_RB_INV_OFF);
            inv((char *)node + DP_RB_FUN_OFF);
        }
    }
    pthread_mutex_unlock(map_mtx);
    return matched && ready;
}

#endif
