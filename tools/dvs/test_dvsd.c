/*
 * End-to-end IPC test for standalone enginex-dvsd (#333).
 *
 * Spawns enginex-dvsd with a temp Unix socket and temp status JSON path,
 * streams synthetic serato_cd timecode packets using struct dvs_ipc_hdr
 * (exact wire format used by libengine-ui-hook.so), and verifies:
 *   1. JSON reports locked=true, profile="serato_cd", pitch ~ +1.000;
 *   2. Pitch reversal reports pitch ~ -1.000;
 *   3. Turning all decks off frees decoders and reports active=false;
 *   4. SIGTERM shuts enginex-dvsd down cleanly and removes the socket.
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 */

#define _GNU_SOURCE

#include "timecoder.h"
#include "../ui-mod/dvs_rt.h"

#include <errno.h>
#include <math.h>
#include <sched.h>
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

static volatile sig_atomic_t test_stop_signal;
static pid_t test_child_pid = -1;
static int test_fd = -1;
static char test_dir[96];
static char test_sock[96];
static char test_status[96];

static void sleep_us(long us);

static void test_signal_handler(int sig) {
    test_stop_signal = sig;
    if (test_child_pid > 0) (void)kill(test_child_pid, SIGTERM);
}

static int test_finish(int rc) {
    if (test_fd >= 0) {
        close(test_fd);
        test_fd = -1;
    }
    if (test_child_pid > 0) {
        int st = 0;
        (void)kill(test_child_pid, SIGTERM);
        int reaped = 0;
        for (unsigned i = 0u; i < 100u; i++) {
            pid_t w = waitpid(test_child_pid, &st, WNOHANG);
            if (w == test_child_pid) { reaped = 1; break; }
            if (w < 0 && errno != EINTR) break;
            sleep_us(10 * 1000L);
        }
        if (!reaped) {
            (void)kill(test_child_pid, SIGKILL);
            while (waitpid(test_child_pid, &st, 0) < 0 && errno == EINTR) {}
        }
        test_child_pid = -1;
    }
    if (test_sock[0]) (void)unlink(test_sock);
    if (test_status[0]) (void)unlink(test_status);
    if (test_dir[0]) (void)rmdir(test_dir);
    return rc;
}

static void sleep_us(long us) {
    struct timespec ts = { us / 1000000L, (us % 1000000L) * 1000L };
    nanosleep(&ts, NULL);
}

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

static int write_all(int fd, const void *buf, size_t n) {
    const uint8_t *p = (const uint8_t *)buf;
    while (n > 0) {
        if (test_stop_signal) return -EINTR;
        ssize_t w = write(fd, p, n);
        if (w < 0) {
            if (errno == EINTR) continue;
            return -1;
        }
        p += (size_t)w;
        n -= (size_t)w;
    }
    return 0;
}

static double parse_pitch(const char *json) {
    const char *p = strstr(json, "\"pitch\":");
    if (!p) return 999.0;
    return strtod(p + 8, NULL);
}

static int read_file(const char *path, char *buf, size_t cap) {
    FILE *fp = fopen(path, "rb");
    if (!fp) return -1;
    size_t n = fread(buf, 1, cap - 1, fp);
    buf[n] = '\0';
    fclose(fp);
    return (int)n;
}

static int wait_for_two_locked_profiles(const char *path, char *json, size_t cap, unsigned timeout_ms) {
    unsigned waited = 0u;
    while (waited <= timeout_ms) {
        int n = read_file(path, json, cap);
        if (n > 0 && strstr(json, "\"profile\":\"traktor_a\"") &&
            strstr(json, "\"profile\":\"serato_2a\"")) {
            const char *p = json;
            unsigned locks = 0u;
            while ((p = strstr(p, "\"locked\":true")) != NULL) {
                locks++;
                p += 14;
            }
            if (locks >= 2u) return 1;
        }
        sleep_us(20 * 1000L);
        waited += 20u;
    }
    return 0;
}

static void gen_profile(const char *prof, int16_t *pcm, size_t nframes, unsigned sr) {
    const struct timecode_def *def = NULL;
    for (size_t i = 0; i < timecoder_definition_count(); i++) {
        const struct timecode_def *d = timecoder_definition_at(i);
        if (d && strcmp(d->name, prof) == 0) { def = d; break; }
    }
    if (!def) abort();
    size_t nbits = (nframes / sr + 2) * (size_t)def->resolution + 64;
    uint8_t *bits = malloc(nbits);
    if (!bits) abort();
    unsigned st = def->seed;
    for (size_t k = 0; k < nbits; k++) {
        bits[k] = (uint8_t)((st >> (def->bits - 1)) & 1u);
        unsigned t = st & (def->taps | 1u), p = 0;
        while (t) { p ^= (t & 1u); t >>= 1; }
        st = (st >> 1) | (p << (def->bits - 1));
    }
    int sw_prim = (def->flags & TIMECODER_SWITCH_PRIMARY) != 0;
    int sw_ph = (def->flags & TIMECODER_SWITCH_PHASE) != 0;
    int sw_pol = (def->flags & TIMECODER_SWITCH_POLARITY) != 0;
    double ph0 = sw_pol ? M_PI : 0.0;
    for (size_t i = 0; i < nframes; i++) {
        double cyc = ((double)i / (double)sr) * (double)def->resolution;
        size_t bi = (size_t)floor(cyc + 0.25);
        if (bi >= nbits) bi = nbits - 1;
        double a = bits[bi] ? 16000.0 : 7500.0;
        double ph = 2.0 * M_PI * cyc + ph0;
        double prim = a * cos(ph);
        double sec = a * sin(ph) * (sw_ph ? -1.0 : 1.0);
        pcm[i * 2 + 0] = (int16_t)lrint(sw_prim ? prim : sec);
        pcm[i * 2 + 1] = (int16_t)lrint(sw_prim ? sec : prim);
    }
    free(bits);
}

static int send_pcm(int fd, const int16_t *pcm, size_t nframes, unsigned sr, uint8_t m1) {
    size_t pos = 0;
    while (pos < nframes) {
        size_t chunk = nframes - pos;
        if (chunk > 256) chunk = 256;
        struct dvs_ipc_hdr hdr;
        memset(&hdr, 0, sizeof hdr);
        hdr.magic = DVS_IPC_MAGIC;
        hdr.rate = sr;
        hdr.frames = (uint16_t)chunk;
        hdr.flags = DVS_IPC_FLAG_CAPTURE_BOUND;
        hdr.modes[0] = m1;
        hdr.pair_peak[0] = 111u;
        hdr.pair_peak[1] = 222u;
        hdr.pair_peak[2] = 333u;
        hdr.pair_peak[3] = 444u;
        if (write_all(fd, &hdr, sizeof hdr) != 0) return -1;
        if (write_all(fd, pcm + pos * 2, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        int16_t zero[512] = {0};
        for (int p = 1; p < 4; p++) {
            if (write_all(fd, zero, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        }
        pos += chunk;
        sleep_us(1000);
    }
    return 0;
}

static int send_pcm_two(int fd, const int16_t *pcm_a, const int16_t *pcm_b,
                        size_t nframes, unsigned sr, uint8_t mode_a, uint8_t mode_b) {
    size_t pos = 0;
    while (pos < nframes) {
        size_t chunk = nframes - pos;
        if (chunk > 256) chunk = 256;
        struct dvs_ipc_hdr hdr;
        memset(&hdr, 0, sizeof hdr);
        hdr.magic = DVS_IPC_MAGIC;
        hdr.rate = sr;
        hdr.frames = (uint16_t)chunk;
        hdr.flags = DVS_IPC_FLAG_CAPTURE_BOUND;
        hdr.modes[2] = mode_a;
        hdr.modes[3] = mode_b;
        hdr.pair_peak[0] = 111u;
        hdr.pair_peak[1] = 222u;
        hdr.pair_peak[2] = 333u;
        hdr.pair_peak[3] = 444u;
        if (write_all(fd, &hdr, sizeof hdr) != 0) return -1;
        int16_t zero[512] = {0};
        if (write_all(fd, zero, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        if (write_all(fd, zero, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        if (write_all(fd, pcm_a + pos * 2, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        if (write_all(fd, pcm_b + pos * 2, chunk * 2 * sizeof(int16_t)) != 0) return -1;
        pos += chunk;
        sleep_us(1000);
    }
    return 0;
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "usage: %s /path/to/enginex-dvsd\n", argv[0]);
        return 2;
    }
    const char *bin = argv[1];
    char dir[] = "/tmp/dvsd-test-XXXXXX";
    if (!mkdtemp(dir)) { perror("mkdtemp"); return test_finish(1); }
    snprintf(test_dir, sizeof test_dir, "%s", dir);
    char sock[96], status[96];
    snprintf(sock, sizeof sock, "%s/dvs.sock", dir);
    snprintf(status, sizeof status, "%s/dvs.json", dir);
    snprintf(test_sock, sizeof test_sock, "%s", sock);
    snprintf(test_status, sizeof test_status, "%s", status);
    struct sigaction sa;
    memset(&sa, 0, sizeof sa);
    sa.sa_handler = test_signal_handler;
    sigemptyset(&sa.sa_mask);
    sigaction(SIGINT, &sa, NULL);
    sigaction(SIGTERM, &sa, NULL);

    pid_t pid = fork();
    if (pid < 0) { perror("fork"); return test_finish(1); }
    test_child_pid = pid;
    if (pid == 0) {
        long max_fd = sysconf(_SC_OPEN_MAX);
        if (max_fd < 0) max_fd = 1024;
        if (max_fd > 65536) max_fd = 65536;
        for (int fd = 3; fd < max_fd; fd++) close(fd);
#ifdef SCHED_IDLE
        {
            struct sched_param sp;
            memset(&sp, 0, sizeof sp);
            (void)sched_setscheduler(0, SCHED_IDLE, &sp);
        }
#endif
        (void)setpriority(PRIO_PROCESS, 0, 19);
        execl(bin, bin, "--sock", sock, "--status", status, (char *)NULL);
        _exit(127);
    }

    int fd = -1;
    struct sockaddr_un addr;
    memset(&addr, 0, sizeof addr);
    addr.sun_family = AF_UNIX;
    snprintf(addr.sun_path, sizeof addr.sun_path, "%s", sock);
    for (int i = 0; i < 100; i++) {
        fd = socket(AF_UNIX, SOCK_STREAM, 0);
        if (fd >= 0 && connect(fd, (struct sockaddr *)&addr, sizeof addr) == 0) break;
        if (fd >= 0) { close(fd); fd = -1; }
        sleep_us(20000);
    }
    if (fd < 0) {
        fprintf(stderr, "FAIL: could not connect to %s\n", sock);
        return test_finish(1);
    }
    test_fd = fd;
#ifdef SCHED_OTHER
    if (geteuid() == 0) {
        int pol = sched_getscheduler(pid);
        if (pol != SCHED_OTHER) {
            fprintf(stderr, "FAIL: enginex-dvsd policy=%d expected SCHED_OTHER (%d)\n", pol, SCHED_OTHER);
            return test_finish(1);
        }
    }
#endif
    errno = 0;
    int prio = getpriority(PRIO_PROCESS, pid);
    if (geteuid() == 0 && (errno != 0 || prio > 0)) {
        fprintf(stderr, "FAIL: enginex-dvsd nice=%d errno=%d expected <= 0\n", prio, errno);
        return test_finish(1);
    }

    unsigned sr = 44100;
    size_t nframes = sr * 2; /* 2 seconds */
    int16_t *pcm = malloc(nframes * 2 * sizeof(int16_t));
    if (!pcm) abort();
    gen_profile("serato_cd", pcm, nframes, sr);

    int16_t *pcm_pair3 = malloc(nframes * 2 * sizeof(int16_t));
    int16_t *pcm_pair4 = malloc(nframes * 2 * sizeof(int16_t));
    if (!pcm_pair3 || !pcm_pair4) abort();
    gen_profile("traktor_a", pcm_pair3, nframes, sr);
    gen_profile("serato_2a", pcm_pair4, nframes, sr);

    /* 0. Two physical DVS pairs at once: deck 3 gets pair 2 and deck 4 gets
     * pair 3. Each decoder must lock its own stream and status must expose the
     * one-based physical pair and level. */
    if (send_pcm_two(fd, pcm_pair3, pcm_pair4, nframes, sr, 3, 2) != 0) {
        fprintf(stderr, "FAIL: send_pcm_two simultaneous\n");
        return test_finish(1);
    }
    char json[4096];
    if (!wait_for_two_locked_profiles(status, json, sizeof json, 5000u) ||
        !strstr(json, "\"deck\":3") || !strstr(json, "\"deck\":4") ||
        !strstr(json, "\"pair\":3,\"pairPeak\":333") ||
        !strstr(json, "\"pair\":4,\"pairPeak\":444") ||
        !strstr(json, "\"profile\":\"traktor_a\"") ||
        !strstr(json, "\"profile\":\"serato_2a\"")) {
        fprintf(stderr, "FAIL: simultaneous status timeout/unexpected: %s\n", json);
        return test_finish(1);
    }

    /* Switch deck 3 off while deck 4 continues to receive its own pair. */
    if (send_pcm_two(fd, pcm_pair4, pcm_pair4, nframes, sr, 0, 2) != 0) {
        fprintf(stderr, "FAIL: send_pcm_two deck-off\n");
        return test_finish(1);
    }
    sleep_us(50000);
    read_file(status, json, sizeof json);
    if (!strstr(json, "\"deck\":3,\"mode\":\"off\",\"active\":false") ||
        !strstr(json, "\"deck\":4,\"mode\":\"serato\",\"active\":true")) {
        fprintf(stderr, "FAIL: deck-off status unexpected: %s\n", json);
        return test_finish(1);
    }

    /* 1. Forward playback in serato mode (2) */
    if (send_pcm(fd, pcm, nframes, sr, 2) != 0) {
        fprintf(stderr, "FAIL: send_pcm forward\n");
        return test_finish(1);
    }
    sleep_us(50000);
    if (read_file(status, json, sizeof json) <= 0) {
        fprintf(stderr, "FAIL: status json missing\n");
        return test_finish(1);
    }
    if (!strstr(json, "\"locked\":true") || !strstr(json, "\"profile\":\"serato_cd\"") ||
        !strstr(json, "\"capturePairs\":[111,222,333,444]") ||
        fabs(parse_pitch(json) - 1.0) > 0.02) {
        fprintf(stderr, "FAIL: forward status unexpected: %s\n", json);
        return test_finish(1);
    }

    /* 2. Reverse playback */
    int16_t *rev = malloc(nframes * 2 * sizeof(int16_t));
    if (!rev) abort();
    for (size_t i = 0; i < nframes; i++) {
        rev[i * 2 + 0] = pcm[(nframes - 1 - i) * 2 + 0];
        rev[i * 2 + 1] = pcm[(nframes - 1 - i) * 2 + 1];
    }
    if (send_pcm(fd, rev, nframes, sr, 2) != 0) {
        fprintf(stderr, "FAIL: send_pcm reverse\n");
        return test_finish(1);
    }
    sleep_us(50000);
    read_file(status, json, sizeof json);
    if (!strstr(json, "\"locked\":true") || fabs(parse_pitch(json) - (-1.0)) > 0.02) {
        fprintf(stderr, "FAIL: reverse status unexpected: %s\n", json);
        return test_finish(1);
    }

    /* 3. Switch to traktor_a (2000 Hz, 1.5M-slot LUT) + reconnect must stay warm & lock cleanly */
    gen_profile("traktor_a", pcm, nframes, sr);
    if (send_pcm(fd, pcm, nframes, sr, 3) != 0) {
        fprintf(stderr, "FAIL: send_pcm traktor_a\n");
        return test_finish(1);
    }
    sleep_us(50000);
    read_file(status, json, sizeof json);
    if (!strstr(json, "\"locked\":true") || !strstr(json, "\"profile\":\"traktor_a\"") ||
        fabs(parse_pitch(json) - 1.0) > 0.02) {
        fprintf(stderr, "FAIL: traktor_a status unexpected: %s\n", json);
        return test_finish(1);
    }
    /* Transient reconnect preserves cached LUT and locks again cleanly. */
    close(fd);
    test_fd = -1;
    sleep_us(20000);
    fd = socket(AF_UNIX, SOCK_STREAM, 0);
    if (fd < 0 || connect(fd, (struct sockaddr *)&addr, sizeof addr) != 0) {
        if (fd >= 0) close(fd);
        fprintf(stderr, "FAIL: reconnect failed\n");
        return test_finish(1);
    }
    test_fd = fd;
    if (send_pcm(fd, pcm, nframes, sr, 3) != 0) return test_finish(1);
    sleep_us(50000);
    read_file(status, json, sizeof json);
    if (!strstr(json, "\"locked\":true") || !strstr(json, "\"profile\":\"traktor_a\"")) {
        fprintf(stderr, "FAIL: traktor_a post-reconnect unexpected: %s\n", json);
        return test_finish(1);
    }

    /* 4. Turn deck off -> active:false */
    struct dvs_ipc_hdr off = { DVS_IPC_MAGIC, sr, 0, DVS_IPC_FLAG_CAPTURE_BOUND,
                               {0, 0, 0, 0}, {0, 0, 0, 0} };
    if (write_all(fd, &off, sizeof off) != 0) return test_finish(1);
    sleep_us(50000);
    read_file(status, json, sizeof json);
    if (!strstr(json, "\"deck\":1,\"mode\":\"off\",\"active\":false")) {
        fprintf(stderr, "FAIL: off status unexpected: %s\n", json);
        return test_finish(1);
    }

    close(fd);
    test_fd = -1;
    kill(pid, SIGTERM);
    int st = 0;
    while (waitpid(pid, &st, 0) < 0 && errno == EINTR) {}
    test_child_pid = -1;
    if (!WIFEXITED(st) || WEXITSTATUS(st) != 0) {
        fprintf(stderr, "FAIL: enginex-dvsd exit status %d\n", st);
        return test_finish(1);
    }
    struct stat sb;
    if (stat(sock, &sb) == 0) {
        fprintf(stderr, "FAIL: socket %s not cleaned up\n", sock);
        return test_finish(1);
    }

    free(pcm);
    free(pcm_pair3);
    free(pcm_pair4);
    free(rev);
    if (test_stop_signal) return test_finish(128 + test_stop_signal);
    (void)test_finish(0);
    printf("PASS: test_dvsd IPC (forward lock, reverse, off reset, clean SIGTERM)\n");
    return 0;
}
