/* EngineX OS - Non-RT RMX Shared Memory Reader & Bank Preparer (worker thread only).
 *
 * Reads /dev/shm/enginex_rmx exclusively via pread() and writes telemetry / sample-bank
 * acknowledgements via targeted pwrite() — NEVER mmap()s /dev/shm in Engine, eliminating
 * SIGBUS on daemon truncate/restart and keeping mlockall overhead at zero when unused.
 *
 * Enforces:
 *   - Strict header validation (O_NOFOLLOW, S_ISREG, size, magic, version).
 *   - Producer-death fail-closed (PID ESRCH check + 500 ms heartbeat timeout).
 *   - Immutable generation-published sample banks with double-checked pread() and
 *     explicit ack_bank/ack_gen write-back to the daemon.
 *   - Lazy off-RT allocation of Pioneer FX banks (sc_pfx_instance_prepare) and the
 *     dedicated RMX Stereo Echo ring via sc_mem_take().
 */
#ifndef SC_RMX_READER_H
#define SC_RMX_READER_H

#include <errno.h>
#include <fcntl.h>
#include <signal.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "hook_mem.h"
#include "rmx_dsp.h"

#define SC_RMX_POLL_MS 12
#define SC_RMX_HB_TIMEOUT_NS 500000000ULL  /* 500 ms without heartbeat -> fail closed */
#define SC_RMX_IDLE_EXIT_NS  2000000000ULL /* 2 s dead/absent -> exit worker thread */

/* Leading daemon-written portion of struct sc_rmx_shm (up to tel). */
#define SC_RMX_SHM_CTRL_BYTES sizeof(struct sc_rmx_shm_ctrl)
_Static_assert(sizeof(struct sc_rmx_shm_ctrl) == offsetof(struct sc_rmx_shm, tel),
               "sc_rmx_shm_ctrl must match leading prefix of sc_rmx_shm");

struct sc_rmx_reader {
    int fd;
    int writable;
    int have_hb;
    dev_t dev;
    ino_t ino;
    uint32_t last_hb;
    uint64_t last_hb_ns;
    uint64_t dead_since_ns;
    uint32_t reader_hb;
    int echo_said;
};

static inline void sc_rmx_reader_init(struct sc_rmx_reader *rd) {
    if (!rd) return;
    memset(rd, 0, sizeof *rd);
    rd->fd = -1;
}

static inline void sc_rmx_reader_close(struct sc_rmx_reader *rd) {
    if (!rd) return;
    if (rd->fd >= 0) {
        close(rd->fd);
        rd->fd = -1;
    }
    rd->writable = 0;
    rd->have_hb = 0;
    rd->dev = 0;
    rd->ino = 0;
}

static inline int sc_rmx_pread_all(int fd, void *buf, size_t len, off_t off) {
    unsigned char *p = (unsigned char *)buf;
    size_t done = 0;
    while (done < len) {
        ssize_t n = pread(fd, p + done, len - done, off + (off_t)done);
        if (n < 0) {
            if (errno == EINTR) continue;
            return -1;
        }
        if (n == 0) return -1;
        done += (size_t)n;
    }
    return 0;
}

static inline int sc_rmx_pwrite_all(int fd, const void *buf, size_t len, off_t off) {
    const unsigned char *p = (const unsigned char *)buf;
    size_t done = 0;
    while (done < len) {
        ssize_t n = pwrite(fd, p + done, len - done, off + (off_t)done);
        if (n < 0) {
            if (errno == EINTR) continue;
            return -1;
        }
        if (n == 0) return -1;
        done += (size_t)n;
    }
    return 0;
}

static inline int sc_rmx_pid_alive(uint32_t pid) {
    if (pid <= 1u) return 1; /* tests or sandbox without PID still guarded by heartbeat */
    if (kill((pid_t)pid, 0) == 0) return 1;
    return errno != ESRCH;
}

static inline void sc_rmx_fail_closed(struct sc_rmx_rt *rt) {
    struct sc_rmx_ctrl_snap off;
    memset(&off, 0, sizeof off);
    off.active = 0u;
    off.bpm = 128.0f;
    off.band_knob[0] = off.band_knob[1] = off.band_knob[2] = 0.5f;
    off.source_input = 1u;
    off.sampler_pitch = 1.0f;
    off.sampler_level = 0.8f;
    sc_rmx_rt_publish_ctrl(rt, &off);
}

static inline void sc_rmx_sync_slot(struct sc_rmx_reader *rd, struct sc_rmx_rt *rt, unsigned s) {
    const off_t slot_off = (off_t)offsetof(struct sc_rmx_shm, slots) +
                           (off_t)s * (off_t)sizeof(struct sc_rmx_sample_slot);
    struct sc_rmx_sample_slot_hdr sh;
    if (sc_rmx_pread_all(rd->fd, &sh, sizeof sh, slot_off + (off_t)offsetof(struct sc_rmx_sample_slot, pub)) != 0)
        return;

    struct sc_rmx_rt_slot *rs = &rt->slots[s];
    if (sh.published_gen == rs->worker_gen) return;

    /* Strict lock-free handoff: wait until audio thread has switched off (desired_bank ^ 1). */
    const uint32_t cur = rs->desired_bank & 1u;
    const uint32_t ab = __atomic_load_n(&rs->audio_bank, __ATOMIC_ACQUIRE) & 1u;
    if (ab != cur) return;

    const uint32_t eb = cur ^ 1u;
    struct sc_rmx_rt_bank *dst = &rs->bank[eb];

    if (sh.published_gen == 0u) {
        dst->generation = 0u;
        dst->sample_rate = 0u;
        dst->frames = 0u;
        __atomic_store_n(&rs->desired_bank, eb, __ATOMIC_RELEASE);
        rs->worker_gen = 0u;
        if (rd->writable) {
            struct sc_rmx_sample_slot_ack ack = {0u, 0u};
            (void)sc_rmx_pwrite_all(rd->fd, &ack, sizeof ack,
                                    slot_off + (off_t)offsetof(struct sc_rmx_sample_slot, ack));
        }
        return;
    }

    const uint32_t pb = sh.published_bank & 1u;
    const off_t bank_off = slot_off + (off_t)offsetof(struct sc_rmx_sample_slot, bank) +
                           (off_t)pb * (off_t)sizeof(struct sc_rmx_sample_bank);

    /* Read immutable bank metadata first (16 bytes). */
    uint32_t meta[4];
    if (sc_rmx_pread_all(rd->fd, meta, sizeof meta, bank_off) != 0) return;
    const uint32_t b_gen = meta[0];
    const uint32_t b_rate = meta[1];
    const uint32_t b_frames = meta[2];
    if (b_gen != sh.published_gen || b_frames == 0u || b_frames > SC_RMX_SAMPLE_MAX_FRAMES ||
        b_rate < 8000u || b_rate > 192000u) {
        return;
    }

    /* Read exact PCM payload directly into Engine's private inactive bank. */
    const size_t pcm_bytes = (size_t)b_frames * 2u * sizeof(int16_t);
    if (sc_rmx_pread_all(rd->fd, dst->pcm, pcm_bytes,
                         bank_off + (off_t)offsetof(struct sc_rmx_sample_bank, pcm)) != 0) {
        return;
    }

    /* Re-verify published header + bank generation after copy to guarantee tear-free snapshot. */
    struct sc_rmx_sample_slot_hdr sh2;
    uint32_t gen2 = 0u;
    if (sc_rmx_pread_all(rd->fd, &sh2, sizeof sh2,
                         slot_off + (off_t)offsetof(struct sc_rmx_sample_slot, pub)) != 0 ||
        sc_rmx_pread_all(rd->fd, &gen2, sizeof gen2, bank_off) != 0) {
        return;
    }
    if (sh2.published_gen != sh.published_gen || sh2.published_bank != sh.published_bank ||
        gen2 != b_gen) {
        return;
    }

    dst->generation = b_gen;
    dst->sample_rate = b_rate;
    dst->frames = b_frames;
    __atomic_store_n(&rs->desired_bank, eb, __ATOMIC_RELEASE);
    rs->worker_gen = b_gen;

    if (rd->writable) {
        struct sc_rmx_sample_slot_ack ack = {pb, b_gen};
        (void)sc_rmx_pwrite_all(rd->fd, &ack, sizeof ack,
                                slot_off + (off_t)offsetof(struct sc_rmx_sample_slot, ack));
    }
}

/* One polling step on the non-RT worker thread.
 * Returns 1 while the worker should keep running, 0 when SHM has been gone/dead long enough to exit. */
static inline int sc_rmx_reader_step(struct sc_rmx_reader *rd, struct sc_rmx_rt *rt,
                                     const char *path, uint64_t now_ns) {
    if (!rd || !rt || !path || !path[0]) return 0;

    struct stat st;
    if (stat(path, &st) != 0 || !S_ISREG(st.st_mode) ||
        (size_t)st.st_size < sizeof(struct sc_rmx_shm)) {
        sc_rmx_reader_close(rd);
        sc_rmx_fail_closed(rt);
        if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
        return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
    }

    if (rd->fd < 0 || st.st_dev != rd->dev || st.st_ino != rd->ino) {
        sc_rmx_reader_close(rd);
        int writable = 1;
        int fd = open(path, O_RDWR | O_NOFOLLOW | O_CLOEXEC);
        if (fd < 0) {
            writable = 0;
            fd = open(path, O_RDONLY | O_NOFOLLOW | O_CLOEXEC);
        }
        if (fd < 0) {
            sc_rmx_fail_closed(rt);
            if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
            return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
        }
        struct stat fst;
        if (fstat(fd, &fst) != 0 || !S_ISREG(fst.st_mode) ||
            (size_t)fst.st_size < sizeof(struct sc_rmx_shm)) {
            close(fd);
            sc_rmx_fail_closed(rt);
            if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
            return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
        }
        rd->fd = fd;
        rd->writable = writable;
        rd->dev = fst.st_dev;
        rd->ino = fst.st_ino;
        rd->have_hb = 0;
    }

    /* Read only the leading control block (~144 bytes) into a small stack struct. */
    struct sc_rmx_shm_ctrl ctrl;
    if (sc_rmx_pread_all(rd->fd, &ctrl, sizeof ctrl, 0) != 0) {
        sc_rmx_reader_close(rd);
        sc_rmx_fail_closed(rt);
        if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
        return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
    }

    const struct sc_rmx_shm_ctrl *h = &ctrl;
    if (h->magic != SC_RMX_SHM_MAGIC || h->version != SC_RMX_SHM_VERSION) {
        sc_rmx_fail_closed(rt);
        if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
        return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
    }

    if (!rd->have_hb || h->heartbeat != rd->last_hb) {
        rd->last_hb = h->heartbeat;
        rd->last_hb_ns = now_ns;
        rd->have_hb = 1;
    }

    const int hb_ok = (now_ns >= rd->last_hb_ns) && ((now_ns - rd->last_hb_ns) <= SC_RMX_HB_TIMEOUT_NS);
    const int pid_ok = sc_rmx_pid_alive(h->producer_pid);
    const int alive = (h->connected == 1u) && hb_ok && pid_ok;

    if (!alive) {
        sc_rmx_fail_closed(rt);
        if (!rd->dead_since_ns) rd->dead_since_ns = now_ns ? now_ns : 1ULL;
        return (now_ns - rd->dead_since_ns) < SC_RMX_IDLE_EXIT_NS;
    }

    rd->dead_since_ns = 0ULL;

    /* Lazy off-RT allocation of Echo ring / Pioneer FX banks only when actually requested. */
    if (h->enabled && h->scene_knob > 0.002f) {
        if (h->scene_type == SC_RMX_SCENE_ECHO) {
            if (!__atomic_load_n(&rt->echo_buf, __ATOMIC_RELAXED)) {
                struct sc_rmx_echo_buf *eb = (struct sc_rmx_echo_buf *)sc_mem_take(
                    sizeof *eb, "RMX stereo echo", &rd->echo_said);
                if (eb) __atomic_store_n(&rt->echo_buf, eb, __ATOMIC_RELEASE);
            }
        } else if (h->scene_type < SC_RMX_SCENE_COUNT) {
            (void)sc_pfx_instance_prepare(&rt->pfx);
        }
    } else if (rt->pfx.bank) {
        /* Keep any DIRTY Pioneer FX banks cleaned off-RT once banks exist. */
        (void)sc_pfx_instance_prepare(&rt->pfx);
    }

    /* Synchronize any updated immutable sample slots before publishing triggers. */
    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        sc_rmx_sync_slot(rd, rt, s);
    }

    /* Publish wait-free control snapshot to the RT audio thread. */
    struct sc_rmx_ctrl_snap snap;
    memset(&snap, 0, sizeof snap);
    snap.active = (h->enabled != 0u) ? 1u : 0u;
    snap.bpm = h->bpm;
    snap.beat_phase = h->beat_phase;
    snap.beat_seq = h->beat_seq;
    snap.quantize = h->quantize;
    snap.scene_type = h->scene_type;
    snap.scene_knob = h->scene_knob;
    snap.subparam_time = h->subparam_time;
    snap.subparam_res = h->subparam_res;
    snap.source_input = h->source_input;
    snap.source_xpad = h->source_xpad;
    for (unsigned b = 0; b < 3u; b++) snap.band_knob[b] = h->band_knob[b];
    snap.xpad_instrument = h->xpad_instrument;
    snap.xpad_roll_div = h->xpad_roll_div;
    snap.overdub_on = h->overdub_on;
    snap.overdub_clear_seq = h->overdub_clear_seq;
    snap.sampler_pitch = h->sampler_pitch;
    snap.sampler_level = h->sampler_level;
    for (unsigned s = 0; s < SC_RMX_SAMPLE_SLOTS; s++) {
        snap.trig_seq[s] = h->trig_seq[s];
        snap.trig_vel[s] = h->trig_vel[s];
    }
    sc_rmx_rt_publish_ctrl(rt, &snap);

    /* Write telemetry back into the non-overlapping tel block. */
    if (rd->writable) {
        struct sc_rmx_telemetry tel;
        memset(&tel, 0, sizeof tel);
        uint32_t pi = __atomic_load_n(&rt->tel_peak_in_bits, __ATOMIC_RELAXED);
        uint32_t po = __atomic_load_n(&rt->tel_peak_out_bits, __ATOMIC_RELAXED);
        memcpy(&tel.peak_in, &pi, sizeof tel.peak_in);
        memcpy(&tel.peak_out, &po, sizeof tel.peak_out);
        tel.active_scene = __atomic_load_n(&rt->tel_active_scene, __ATOMIC_RELAXED);
        tel.overdub_step = __atomic_load_n(&rt->tel_overdub_step, __ATOMIC_RELAXED);
        tel.overdub_count = __atomic_load_n(&rt->tel_overdub_count, __ATOMIC_RELAXED);
        tel.dsp_rate = __atomic_load_n(&rt->tel_dsp_rate, __ATOMIC_RELAXED);
        tel.reader_heartbeat = ++rd->reader_hb;
        (void)sc_rmx_pwrite_all(rd->fd, &tel, sizeof tel, (off_t)offsetof(struct sc_rmx_shm, tel));
    }

    return 1;
}

#endif /* SC_RMX_READER_H */
