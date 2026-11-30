/* Unit tests for drive_protect.h (host + armhf). */
#define _POSIX_C_SOURCE 200809L
#include <assert.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "drive_protect.h"

static uint64_t mock_total_bytes;
static uint64_t mock_avail_bytes;
static int mock_statvfs_fail;

static int mock_statvfs(const char *path, struct statvfs *buf) {
    (void)path;
    if (mock_statvfs_fail) {
        errno = ENOENT;
        return -1;
    }
    memset(buf, 0, sizeof *buf);
    buf->f_frsize = 4096;
    buf->f_blocks = (fsblkcnt_t)(mock_total_bytes / 4096ULL);
    buf->f_bavail = (fsblkcnt_t)(mock_avail_bytes / 4096ULL);
    return 0;
}

struct mock_task {
#if defined(__aarch64__)
    uint64_t pad[2];
#else
    uint32_t pad[2];
#endif
    int state;
};

struct mock_cf {
#if defined(__aarch64__)
    uint64_t pad[2];
#else
    uint32_t pad[2];
#endif
    struct mock_task *task;
};

struct mock_node {
    uint8_t raw[128];
    void *next;
    int calls;
};

static void *mock_rb_inc(void *n) {
    return ((struct mock_node *)n)->next;
}

static void mock_invoker(void *functor) {
    struct mock_cf *cf = *(struct mock_cf **)functor;
    // Recover node by scanning pointer match isn't needed; increment state marker to 99 to prove call
    cf->task->state = 99;
}

static void init_mock_node(struct mock_node *n, void *next, struct mock_cf *cf, const char *path) {
    memset(n, 0, sizeof *n);
    n->next = next;
    void **key_slot = (void **)(n->raw + DP_RB_KEY_OFF);
    const char **ptr_slot = (const char **)(n->raw + DP_RB_PATH_OFF);
    size_t *len_slot = (size_t *)(n->raw + DP_RB_PATH_OFF + sizeof(void *));
    void **fun_slot = (void **)(n->raw + DP_RB_FUN_OFF);
    void **mgr_slot = (void **)(n->raw + DP_RB_MGR_OFF);
    sc_dp_rb_invoker_fn *inv_slot = (sc_dp_rb_invoker_fn *)(n->raw + DP_RB_INV_OFF);

    *key_slot = cf;
    *ptr_slot = path;
    *len_slot = strlen(path);
    *fun_slot = cf;
    *mgr_slot = (void *)0x1;
    *inv_slot = mock_invoker;
}

static void test_policy_math(void) {
    assert(sc_dp_headroom(4ULL << 30) == (256ULL << 20));
    assert(sc_dp_headroom(1024ULL << 20) == (256ULL << 20));
    assert(sc_dp_headroom(200ULL << 20) == (50ULL << 20));
    assert(sc_dp_headroom(54ULL << 20) == (54ULL << 20) / 4ULL);

    // Within 150 MiB and 256 MiB headroom on a 4 GiB /data
    assert(sc_dp_within_limits(150ULL << 20, 4ULL << 30, (150ULL + 256ULL) << 20) == 1);
    // 1 byte over 150 MiB limit
    assert(sc_dp_within_limits((150ULL << 20) + 1ULL, 4ULL << 30, 2ULL << 30) == 0);
    // 1 byte short of 256 MiB headroom
    assert(sc_dp_within_limits(50ULL << 20, 4ULL << 30, ((50ULL + 256ULL) << 20) - 1ULL) == 0);
    // Adaptive total/4 headroom on unexpanded 200 MiB AZ04 /data -> reserve 50 MiB
    assert(sc_dp_within_limits(50ULL << 20, 200ULL << 20, 100ULL << 20) == 1);
    assert(sc_dp_within_limits(50ULL << 20, 200ULL << 20, (100ULL << 20) - 4096ULL) == 0);
    puts("drive-protect policy math: PASS");
}

static void test_open_and_sync_gating(void) {
    const char *temp_big = "/data/inMusicTempFiles/abcd-1234_BigTrack.wav";
    const char *temp_ok = "/data/inMusicTempFiles/abcd-1234_SmallTrack.mp3";
    const char *temp_stream = "/data/inMusicTempFiles/abcd-9999_StreamTrack.flac";

    sc_dp_record_media_open("/media/USB1/BigTrack.wav", 180ULL << 20);
    sc_dp_record_media_open("/media/USB1/SmallTrack.mp3", 12ULL << 20);
    mock_statvfs_fail = 0;
    mock_total_bytes = 4ULL << 30;
    mock_avail_bytes = 512ULL << 20;

    // OFF = stock untouched even for 180 MiB or tight headroom
    assert(sc_dp_on_open_before(temp_big, O_WRONLY | O_CREAT | O_TRUNC, 0, mock_statvfs) == 0);

    // ON: reject > 150 MiB with ENOSPC
    errno = 0;
    assert(sc_dp_on_open_before(temp_big, O_WRONLY | O_CREAT | O_TRUNC, 1, mock_statvfs) == -1 && errno == ENOSPC);

    // ON: allow <= 150 MiB with >= 256 MiB remaining after copy
    assert(sc_dp_on_open_before(temp_ok, O_WRONLY | O_CREAT | O_TRUNC, 1, mock_statvfs) == 0);

    // ON: reject when remaining space would dip below 256 MiB headroom
    mock_avail_bytes = (260ULL << 20); // 260 - 12 = 248 < 256
    errno = 0;
    assert(sc_dp_on_open_before(temp_ok, O_WRONLY | O_CREAT | O_TRUNC, 1, mock_statvfs) == -1 && errno == ENOSPC);

    // Reading existing temp copy or opening streaming temp file is never blocked
    assert(sc_dp_on_open_before(temp_ok, O_RDONLY, 1, mock_statvfs) == 0);
    assert(sc_dp_on_open_before(temp_stream, O_WRONLY | O_CREAT | O_TRUNC, 1, mock_statvfs) == 0);

    // fd tracking for fdatasync elision & reuse
    sc_dp_on_open_after(42, temp_ok, O_WRONLY | O_CREAT | O_TRUNC);
    sc_dp_on_open_after(43, "/data/Engine Library/m.db", O_RDWR);
    assert(sc_dp_should_elide_sync(42, 1) == 1);
    assert(sc_dp_should_elide_sync(42, 0) == 0); // OFF does not elide fdatasync
    assert(sc_dp_should_elide_sync(43, 1) == 0); // DB never elided
    sc_dp_on_close(42);
    assert(sc_dp_should_elide_sync(42, 1) == 0);

    // Reused fd without close clears temp bit
    sc_dp_on_open_after(44, temp_ok, O_WRONLY | O_CREAT | O_TRUNC);
    assert(sc_dp_should_elide_sync(44, 1) == 1);
    sc_dp_on_open_after(44, "/data/Engine Library/stm.db", O_RDWR);
    assert(sc_dp_should_elide_sync(44, 1) == 0);

    puts("drive-protect open/fdatasync gating: PASS");
}

static void test_eject_release(void) {
    char tmp[] = "/tmp/dp-test-XXXXXX";
    int fd = mkstemp(tmp);
    assert(fd >= 0);
    char buf[1024] = {0};
    assert(write(fd, buf, sizeof buf) == sizeof buf);
    close(fd);

    uint8_t header[64] = {0};
    struct mock_task t1 = {.state = 4}, t2 = {.state = 4};
    struct mock_cf cf1 = {.task = &t1}, cf2 = {.task = &t2};
    struct mock_node n2, n1;
    init_mock_node(&n2, header, &cf2, tmp);
    init_mock_node(&n1, &n2, &cf1, tmp);
    *(void **)(header + DP_RB_LEFT_OFF) = &n1;
    pthread_mutex_t mtx = PTHREAD_MUTEX_INITIALIZER;

    // 1. Mixed state (one state=4, one state=1): must NOT release any handle, returns 0
    t2.state = 1;
    assert(sc_dp_release_if_fully_cached(&mtx, header, mock_rb_inc, tmp, strlen(tmp), SC_DP_MAX_TRACK_BYTES) == 0);
    assert(t1.state == 4 && t2.state == 1);

    // 2. Above size limit (max_bytes = 512): must NOT release, returns 0
    t2.state = 4;
    assert(sc_dp_release_if_fully_cached(&mtx, header, mock_rb_inc, tmp, strlen(tmp), 512) == 0);
    assert(t1.state == 4 && t2.state == 4);

    // 3. Unmatched path: returns 0
    assert(sc_dp_release_if_fully_cached(&mtx, header, mock_rb_inc, "/media/NO/nope.mp3", 18, SC_DP_MAX_TRACK_BYTES) == 0);

    // 4. All matching entries state == 4 and within cap: invokes BOTH and returns 1
    assert(sc_dp_release_if_fully_cached(&mtx, header, mock_rb_inc, tmp, strlen(tmp), SC_DP_MAX_TRACK_BYTES) == 1);
    assert(t1.state == 99 && t2.state == 99);

    // 5. Real sc_dp_rb_increment over a 3-node RB tree + header: left -> root -> right -> header.
    struct sc_dp_rb_node rb_hdr = {0, NULL, NULL, NULL};
    struct sc_dp_rb_node rb_root = {0, &rb_hdr, NULL, NULL};
    struct sc_dp_rb_node rb_left = {1, &rb_root, NULL, NULL};
    struct sc_dp_rb_node rb_right = {1, &rb_root, NULL, NULL};
    rb_hdr.parent = &rb_root;
    rb_hdr.left = &rb_left;
    rb_hdr.right = &rb_right;
    rb_root.left = &rb_left;
    rb_root.right = &rb_right;
    assert(sc_dp_rb_increment(&rb_left) == &rb_root);
    assert(sc_dp_rb_increment(&rb_root) == &rb_right);
    assert(sc_dp_rb_increment(&rb_right) == &rb_hdr);

    unlink(tmp);
    puts("drive-protect eject release: PASS");
}

int main(void) {
    assert(sizeof(void *) == 8 ? (DP_RB_PATH_OFF == 0x28u && DP_RB_INV_OFF == 0x60u)
                               : (DP_RB_PATH_OFF == 0x14u && DP_RB_INV_OFF == 0x38u));
    test_policy_math();
    test_open_and_sync_gating();
    test_eject_release();
    return 0;
}
