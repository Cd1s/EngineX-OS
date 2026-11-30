/* Drive Removal Protection helpers for Engine (libengine-ui-hook.so).
 *
 * Keeps local /media/... tracks playing across surprise removal and "Eject anyway"
 * when fully cached in /data/inMusicTempFiles/:
 *   - Enforces a 150 MiB per-track cache cap and min(256 MiB, total/4) /data
 *     headroom reserve on new /data/inMusicTempFiles/ copies for /media/ tracks.
 *   - Elides per-2-MiB fdatasync()/fsync() calls on /data/inMusicTempFiles/ temp fds.
 *   - When "Eject anyway" asks EjectDriveJob::forceStop which decks to unload,
 *     verifies whether all cachedFileMap handles for that track reached state == 4,
 *     invokes each entry's releaseOriginalFile callback to close every stick fd
 *     before edisksd unmounts the drive, and keeps that deck playing.
 *   - When disabled (drive_protect=0), leaves stock Engine caching and eject
 *     unloading completely untouched.
 */
#ifndef ENGINEX_DRIVE_PROTECT_H
#define ENGINEX_DRIVE_PROTECT_H

#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <pthread.h>
#include <stdint.h>
#include <string.h>
#include <strings.h>
#include <sys/stat.h>
#include <sys/statvfs.h>
#include <unistd.h>

#ifndef SC_DP_TEMP_PREFIX
#define SC_DP_TEMP_PREFIX "/data/inMusicTempFiles/"
#endif
#ifndef SC_DP_MEDIA_PREFIX
#define SC_DP_MEDIA_PREFIX "/media/"
#endif
#ifndef SC_DP_TEMP_DIR
#define SC_DP_TEMP_DIR "/data/inMusicTempFiles"
#endif
#ifndef SC_DP_DATA_DIR
#define SC_DP_DATA_DIR "/data"
#endif

#define SC_DP_MAX_TRACK_BYTES (150ULL << 20)
#define SC_DP_MAX_HEADROOM_BYTES (256ULL << 20)
#define SC_DP_FD_MAX 4096
#define SC_DP_MEDIA_RING 32
#define SC_DP_MAP_WALK_LIMIT 4096

#if defined(__aarch64__)
#define DP_RB_LEFT_OFF 0x10u
#define DP_RB_KEY_OFF 0x20u
#define DP_RB_PATH_OFF 0x28u
#define DP_RB_FUN_OFF 0x48u
#define DP_RB_MGR_OFF 0x58u
#define DP_RB_INV_OFF 0x60u
#define DP_CF_TASK_OFF 0x10u
#define DP_TASK_STATE_OFF 0x10u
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

typedef int (*sc_dp_statvfs_fn)(const char *path, struct statvfs *buf);

struct sc_dp_media_ref {
    char base[256];
    uint64_t size;
    uint64_t seq;
};

static uint64_t dp_temp_fd_bits[SC_DP_FD_MAX / 64];
static pthread_mutex_t dp_media_mtx = PTHREAD_MUTEX_INITIALIZER;
static struct sc_dp_media_ref dp_recent_media[SC_DP_MEDIA_RING];
static unsigned dp_media_next;
static uint64_t dp_media_seq;
static __thread struct sc_dp_media_ref dp_tls_media;

static inline uint64_t sc_dp_headroom(uint64_t total_bytes) {
    uint64_t quarter = total_bytes / 4u;
    return quarter < SC_DP_MAX_HEADROOM_BYTES ? quarter : SC_DP_MAX_HEADROOM_BYTES;
}

static inline int sc_dp_within_limits(uint64_t file_size, uint64_t fs_total, uint64_t fs_avail) {
    uint64_t reserve = sc_dp_headroom(fs_total);
    return file_size > 0 && file_size <= SC_DP_MAX_TRACK_BYTES &&
           fs_avail >= file_size && (fs_avail - file_size) >= reserve;
}

static inline int sc_dp_is_temp_path(const char *path) {
    return path && strncmp(path, SC_DP_TEMP_PREFIX, sizeof(SC_DP_TEMP_PREFIX) - 1) == 0;
}

static inline int sc_dp_is_media_path(const char *path) {
    return path && strncmp(path, SC_DP_MEDIA_PREFIX, sizeof(SC_DP_MEDIA_PREFIX) - 1) == 0;
}

static inline const char *sc_dp_path_base(const char *path) {
    if (!path) return NULL;
    const char *slash = strrchr(path, '/');
    const char *base = slash ? slash + 1 : path;
    return *base ? base : NULL;
}

// Engine temp files use "<uuid>_<original_basename>". Return "<original_basename>" or NULL.
static inline const char *sc_dp_temp_basename(const char *path) {
    if (!sc_dp_is_temp_path(path)) return NULL;
    const char *fname = path + sizeof(SC_DP_TEMP_PREFIX) - 1;
    if (!*fname || strchr(fname, '/')) return NULL;
    const char *under = strchr(fname, '_');
    if (!under || !under[1]) return NULL;
    return under + 1;
}

static inline int sc_dp_has_suffix_ci(const char *s, const char *suf) {
    size_t slen = strlen(s), suflen = strlen(suf);
    return slen >= suflen && strcasecmp(s + slen - suflen, suf) == 0;
}

static inline int sc_dp_is_db_or_meta_file(const char *path) {
    return sc_dp_has_suffix_ci(path, ".db") ||
           sc_dp_has_suffix_ci(path, ".db-wal") ||
           sc_dp_has_suffix_ci(path, ".db-shm") ||
           sc_dp_has_suffix_ci(path, ".db-journal");
}

static inline void sc_dp_fd_set(int fd, int on) {
    if (fd < 0 || fd >= SC_DP_FD_MAX) return;
    unsigned idx = (unsigned)fd / 64u;
    uint64_t mask = 1ULL << ((unsigned)fd % 64u);
    if (on)
        __atomic_fetch_or(&dp_temp_fd_bits[idx], mask, __ATOMIC_RELEASE);
    else
        __atomic_fetch_and(&dp_temp_fd_bits[idx], ~mask, __ATOMIC_RELEASE);
}

static inline void sc_dp_on_close(int fd) {
    if (fd < 0 || fd >= SC_DP_FD_MAX) return;
    unsigned idx = (unsigned)fd / 64u;
    uint64_t mask = 1ULL << ((unsigned)fd % 64u);
    if (__atomic_load_n(&dp_temp_fd_bits[idx], __ATOMIC_RELAXED) & mask)
        __atomic_fetch_and(&dp_temp_fd_bits[idx], ~mask, __ATOMIC_RELEASE);
}

static inline int sc_dp_should_elide_sync(int fd, int enabled) {
    if (!enabled || fd < 0 || fd >= SC_DP_FD_MAX) return 0;
    unsigned idx = (unsigned)fd / 64u;
    uint64_t mask = 1ULL << ((unsigned)fd % 64u);
    return (__atomic_load_n(&dp_temp_fd_bits[idx], __ATOMIC_ACQUIRE) & mask) != 0;
}

static void sc_dp_record_media_open(const char *path, uint64_t size) {
    const char *base = sc_dp_path_base(path);
    if (!base || size == 0 || sc_dp_is_db_or_meta_file(path)) return;
    size_t blen = strlen(base);
    if (blen == 0 || blen >= sizeof(dp_tls_media.base)) return;

    uint64_t seq = __atomic_fetch_add(&dp_media_seq, 1u, __ATOMIC_RELAXED) + 1u;
    memcpy(dp_tls_media.base, base, blen + 1u);
    dp_tls_media.size = size;
    dp_tls_media.seq = seq;

    pthread_mutex_lock(&dp_media_mtx);
    struct sc_dp_media_ref *slot = &dp_recent_media[dp_media_next % SC_DP_MEDIA_RING];
    dp_media_next++;
    memcpy(slot->base, base, blen + 1u);
    slot->size = size;
    slot->seq = seq;
    pthread_mutex_unlock(&dp_media_mtx);
}

static int sc_dp_lookup_media_size(const char *base, uint64_t *size_out) {
    if (!base || !*base) return 0;
    if (dp_tls_media.size > 0 && strcmp(dp_tls_media.base, base) == 0) {
        *size_out = dp_tls_media.size;
        return 1;
    }
    uint64_t best_seq = 0, best_size = 0;
    pthread_mutex_lock(&dp_media_mtx);
    for (unsigned i = 0; i < SC_DP_MEDIA_RING; i++) {
        if (dp_recent_media[i].seq > best_seq && strcmp(dp_recent_media[i].base, base) == 0) {
            best_seq = dp_recent_media[i].seq;
            best_size = dp_recent_media[i].size;
        }
    }
    pthread_mutex_unlock(&dp_media_mtx);
    if (!best_seq) return 0;
    *size_out = best_size;
    return 1;
}

static inline int sc_dp_is_write_create(int flags) {
    return (flags & O_CREAT) != 0 || (flags & O_ACCMODE) != O_RDONLY;
}

// Enforce size & headroom caps only when enabled and creating a temp copy for a correlated /media/ track.
static int sc_dp_on_open_before(const char *path, int flags, int enabled, sc_dp_statvfs_fn statvfs_fn) {
    if (!enabled || !sc_dp_is_write_create(flags)) return 0;
    const char *base = sc_dp_temp_basename(path);
    if (!base) return 0;

    uint64_t src_size = 0;
    if (!sc_dp_lookup_media_size(base, &src_size)) return 0;
    if (src_size > SC_DP_MAX_TRACK_BYTES) {
        errno = ENOSPC;
        return -1;
    }
    if (!statvfs_fn) return 0;

    struct statvfs sv;
    if (statvfs_fn(SC_DP_TEMP_DIR, &sv) != 0 && statvfs_fn(SC_DP_DATA_DIR, &sv) != 0) return 0;
    if (sv.f_frsize == 0) return 0;
    uint64_t total = (uint64_t)sv.f_blocks * (uint64_t)sv.f_frsize;
    uint64_t avail = (uint64_t)sv.f_bavail * (uint64_t)sv.f_frsize;
    if (!sc_dp_within_limits(src_size, total, avail)) {
        errno = ENOSPC;
        return -1;
    }
    return 0;
}

static void sc_dp_on_open_after(int fd, const char *path, int flags) {
    if (fd < 0) return;
    if (sc_dp_is_temp_path(path) && sc_dp_is_write_create(flags)) {
        sc_dp_fd_set(fd, 1);
        return;
    }
    sc_dp_fd_set(fd, 0);
    if (sc_dp_is_media_path(path) && (flags & O_ACCMODE) == O_RDONLY && !sc_dp_is_db_or_meta_file(path)) {
        struct stat st;
        if (fstat(fd, &st) == 0 && S_ISREG(st.st_mode) && st.st_size > 0) {
            sc_dp_record_media_open(path, (uint64_t)st.st_size);
        }
    }
}

typedef void (*sc_dp_rb_invoker_fn)(void *functor);
typedef void *(*sc_dp_rb_inc_fn)(void *node);

struct sc_dp_rb_node {
    int color;
    struct sc_dp_rb_node *parent, *left, *right;
};

static inline void *sc_dp_rb_increment(void *x) {
    struct sc_dp_rb_node *n = (struct sc_dp_rb_node *)x;
    if (!n) return NULL;
    if (n->right) {
        n = n->right;
        while (n->left) n = n->left;
    } else {
        struct sc_dp_rb_node *y = n->parent;
        while (n == y->right) {
            n = y;
            y = y->parent;
        }
        if (n->right != y) n = y;
    }
    return n;
}

// Called from EjectDriveJob::forceStop::checkTrackOnDeckCallback when Engine wants to unload a track.
// Returns 1 if the track is within max_bytes and EVERY matching cachedFileMap entry is complete (state == 4),
// after invoking each entry's releaseOriginalFile callback so zero stick fds remain before unmount.
// Otherwise leaves every handle untouched and returns 0 (caller falls back to stock unload/stop).
static int sc_dp_release_if_fully_cached(pthread_mutex_t *map_mtx, void *map_header, sc_dp_rb_inc_fn rb_inc,
                                         const char *track_path, size_t track_len, uint64_t max_bytes) {
    if (!map_mtx || !map_header || !rb_inc || !track_path || track_len == 0) return 0;

    struct stat st;
    if (stat(track_path, &st) != 0 || !S_ISREG(st.st_mode) || st.st_size <= 0 ||
        (uint64_t)st.st_size > max_bytes) {
        return 0;
    }

    pthread_mutex_lock(map_mtx);
    unsigned matched = 0;
    int all_ready = 1;
    void *begin = *(void *const *)((const char *)map_header + DP_RB_LEFT_OFF);
    void *node = begin;
    for (unsigned step = 0; node && node != map_header && step < SC_DP_MAP_WALK_LIMIT; step++) {
        const char *orig_ptr = *(const char *const *)((const char *)node + DP_RB_PATH_OFF);
        size_t orig_len = *(const size_t *)((const char *)node + DP_RB_PATH_OFF + sizeof(void *));
        if (orig_ptr && orig_len == track_len && memcmp(orig_ptr, track_path, track_len) == 0) {
            matched++;
            void *cf = *(void *const *)((const char *)node + DP_RB_KEY_OFF);
            void *fun_cf = *(void *const *)((const char *)node + DP_RB_FUN_OFF);
            void *mgr = *(void *const *)((const char *)node + DP_RB_MGR_OFF);
            sc_dp_rb_invoker_fn inv = *(const sc_dp_rb_invoker_fn *)((const char *)node + DP_RB_INV_OFF);
            if (!cf || cf != fun_cf || !mgr || !inv) {
                all_ready = 0;
                break;
            }
            void *task = *(void *const *)((const char *)cf + DP_CF_TASK_OFF);
            if (!task) {
                all_ready = 0;
                break;
            }
            int state = __atomic_load_n((const int *)((const char *)task + DP_TASK_STATE_OFF), __ATOMIC_ACQUIRE);
            if (state != 4) {
                all_ready = 0;
                break;
            }
        }
        node = rb_inc(node);
        if (step + 1u == SC_DP_MAP_WALK_LIMIT && node != map_header) {
            all_ready = 0;
            break;
        }
    }

    if (matched > 0 && all_ready) {
        node = begin;
        for (unsigned step = 0; node && node != map_header && step < SC_DP_MAP_WALK_LIMIT; step++) {
            const char *orig_ptr = *(const char *const *)((const char *)node + DP_RB_PATH_OFF);
            size_t orig_len = *(const size_t *)((const char *)node + DP_RB_PATH_OFF + sizeof(void *));
            if (orig_ptr && orig_len == track_len && memcmp(orig_ptr, track_path, track_len) == 0) {
                sc_dp_rb_invoker_fn inv = *(const sc_dp_rb_invoker_fn *)((const char *)node + DP_RB_INV_OFF);
                inv((char *)node + DP_RB_FUN_OFF);
            }
            node = rb_inc(node);
        }
    }
    pthread_mutex_unlock(map_mtx);
    return (matched > 0 && all_ready) ? 1 : 0;
}

#endif
