#ifndef ENGINEX_LC6000_USB_HUB_H
#define ENGINEX_LC6000_USB_HUB_H

#ifndef _GNU_SOURCE
#define _GNU_SOURCE
#endif

#include <limits.h>
#include <pthread.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <sys/stat.h>

#ifndef PATH_MAX
#define PATH_MAX 4096
#endif

#define LC6000_USB_HUB_MAX 8u
#define LC6000_USB_PATH_MAX 256u

struct lc6000_board_ports {
    const char *code;
    const char *deck3;
    const char *deck4;
};

/* Stock Engine USBPort direct rear-port topology per board:
 *   JP21  (SC LIVE 4), JP21X (SC LIVE 4 variant), JP22 (JP22SideScreen variant): 2-1 / 1-1
 *   JC11  (PRIME 4),   JC11S (PRIME 4+):                                         3-1.2 / 3-1.1 */
static const struct lc6000_board_ports lc6000_boards[] = {
    {"JP21", "2-1", "1-1"},
    {"JP21X", "2-1", "1-1"},
    {"JP22", "2-1", "1-1"},
    {"JC11", "3-1.2", "3-1.1"},
    {"JC11S", "3-1.2", "3-1.1"},
};

struct lc6000_hub_slot {
    int active;
    unsigned deck;
    char parent[LC6000_USB_PATH_MAX];
};

static struct lc6000_hub_slot lc6000_hub_slots[LC6000_USB_HUB_MAX];
static pthread_mutex_t lc6000_hub_mu = PTHREAD_MUTEX_INITIALIZER;

static const struct lc6000_board_ports *lc6000_board(const char *code) {
    if (!code) return NULL;
    for (size_t i = 0; i < sizeof lc6000_boards / sizeof *lc6000_boards; i++) {
        if (!strcasecmp(code, lc6000_boards[i].code)) return &lc6000_boards[i];
    }
    return NULL;
}

static int lc6000_identity_is_target(const char *vendor, const char *pid, const char *model) {
    if (!vendor || strcasecmp(vendor, "15e4") || !pid || !*pid || !model) return 0;
    if (!strcasecmp(pid, "8006") || !strcasecmp(pid, "800a") || !strcasecmp(pid, "800d")) return 0;
    return strcasestr(model, "lc6000") != NULL || strcasestr(model, "lc_6000") != NULL;
}

static int lc6000_token(const char *link, char *token, size_t cap, char *suffix, size_t suffix_cap) {
    const char *p = link;
    while (!strncmp(p, "../", 3)) p += 3;
    const char *end = strchr(p, '/');
    if (!end) end = p + strlen(p);
    const char *colon = (const char *)memchr(p, ':', (size_t)(end - p));
    const char *te = colon ? colon : end;
    size_t n = (size_t)(te - p);
    if (!n || n >= cap) return 0;
    memcpy(token, p, n);
    token[n] = 0;
    if (colon) {
        size_t sn = (size_t)(end - colon);
        if (sn + 1u > suffix_cap) return 0;
        memcpy(suffix, colon, sn);
        suffix[sn] = 0;
    } else if (suffix_cap) {
        suffix[0] = 0;
    }
    return 1;
}

static int lc6000_parent_leaf(const char *token, char *parent, size_t cap, char *leaf) {
    size_t n = strlen(token);
    if (n < 3u || token[n - 2u] != '.') return 0;
    *leaf = token[n - 1u];
    if (*leaf != '1' && *leaf != '2') return 0;
    if (n - 2u >= cap) return 0;
    memcpy(parent, token, n - 2u);
    parent[n - 2u] = 0;
    return 1;
}

static int lc6000_read_text(const char *path, char *buf, size_t cap) {
    FILE *f = fopen(path, "r");
    if (!f) return 0;
    size_t n = fread(buf, 1, cap - 1u, f);
    fclose(f);
    buf[n] = 0;
    while (n && (buf[n - 1u] == '\n' || buf[n - 1u] == '\r')) buf[--n] = 0;
    return n != 0;
}

static void lc6000_prune(const char *root) {
    char p[PATH_MAX];
    struct stat st;
    for (unsigned i = 0; i < LC6000_USB_HUB_MAX; i++) {
        if (lc6000_hub_slots[i].active) {
            int n = snprintf(p, sizeof p, "%s/bus/usb/devices/%s", root, lc6000_hub_slots[i].parent);
            if (n < 0 || (size_t)n >= sizeof p || stat(p, &st) != 0) {
                lc6000_hub_slots[i].active = 0;
            }
        }
    }
}

static int lc6000_rewrite_link(const char *board_code, const char *root,
                               const char *link, char *out, size_t cap) {
    const struct lc6000_board_ports *board = lc6000_board(board_code);
    char token[LC6000_USB_PATH_MAX], suffix[32], parent[LC6000_USB_PATH_MAX], leaf;
    char path[PATH_MAX], vendor[32], pid[32], model[128];
    if (!board || !root || !link || !out || !cap ||
        !lc6000_token(link, token, sizeof token, suffix, sizeof suffix) ||
        !lc6000_parent_leaf(token, parent, sizeof parent, &leaf)) {
        return 0;
    }
    int pn = snprintf(path, sizeof path, "%s/bus/usb/devices/%s/idVendor", root, token);
    if (pn < 0 || (size_t)pn >= sizeof path || !lc6000_read_text(path, vendor, sizeof vendor)) return 0;
    pn = snprintf(path, sizeof path, "%s/bus/usb/devices/%s/idProduct", root, token);
    if (pn < 0 || (size_t)pn >= sizeof path || !lc6000_read_text(path, pid, sizeof pid)) return 0;
    pn = snprintf(path, sizeof path, "%s/bus/usb/devices/%s/product", root, token);
    if (pn < 0 || (size_t)pn >= sizeof path || !lc6000_read_text(path, model, sizeof model) ||
        !lc6000_identity_is_target(vendor, pid, model)) {
        return 0;
    }
    pthread_mutex_lock(&lc6000_hub_mu);
    lc6000_prune(root);
    unsigned deck = 0;
    int found = 0;
    for (unsigned i = 0; i < LC6000_USB_HUB_MAX; ++i) {
        if (lc6000_hub_slots[i].active && !strcmp(lc6000_hub_slots[i].parent, parent)) {
            deck = lc6000_hub_slots[i].deck;
            found = 1;
            break;
        }
    }
    if (!found) {
        if (!strcmp(parent, board->deck3)) deck = 3u;
        if (!strcmp(parent, board->deck4)) deck = 4u;
    }
    if (!found && !deck) {
        int used3 = 0, used4 = 0;
        for (unsigned i = 0; i < LC6000_USB_HUB_MAX; ++i) {
            if (lc6000_hub_slots[i].active) {
                used3 |= (lc6000_hub_slots[i].deck == 3u);
                used4 |= (lc6000_hub_slots[i].deck == 4u);
            }
        }
        deck = !used3 ? 3u : !used4 ? 4u : 0u;
    }
    if (!found && deck) {
        size_t plen = strlen(parent);
        for (unsigned i = 0; i < LC6000_USB_HUB_MAX; ++i) {
            if (!lc6000_hub_slots[i].active) {
                lc6000_hub_slots[i].active = 1;
                lc6000_hub_slots[i].deck = deck;
                if (plen < sizeof lc6000_hub_slots[i].parent) {
                    memcpy(lc6000_hub_slots[i].parent, parent, plen + 1u);
                } else {
                    lc6000_hub_slots[i].parent[0] = 0;
                }
                break;
            }
        }
    }
    pthread_mutex_unlock(&lc6000_hub_mu);
    if (!deck) return 0;
    if (!strcmp(parent, board->deck3) || !strcmp(parent, board->deck4)) {
        size_t llen = strlen(link);
        if (llen + 1u > cap) return 0;
        memcpy(out, link, llen + 1u);
        return 1;
    }
    const char *base = deck == 3u ? board->deck3 : board->deck4;
    char target[LC6000_USB_PATH_MAX];
    int n = snprintf(target, sizeof target, "%s.%c%s", base, leaf, suffix);
    if (n < 0 || (size_t)n >= sizeof target) return 0;
    const char *prefix = link;
    while (!strncmp(prefix, "../", 3)) prefix += 3;
    size_t prefix_len = (size_t)(prefix - link);
    if (prefix_len + (size_t)n + 1u > cap) return 0;
    memcpy(out, link, prefix_len);
    memcpy(out + prefix_len, target, (size_t)n + 1u);
    return 1;
}

#ifdef LC6000_USB_HUB_TEST
static void lc6000_hub_test_reset(void) {
    pthread_mutex_lock(&lc6000_hub_mu);
    memset(lc6000_hub_slots, 0, sizeof lc6000_hub_slots);
    pthread_mutex_unlock(&lc6000_hub_mu);
}
static int lc6000_hub_test_rewrite(const char *b, const char *r, const char *l, char *o, size_t c) {
    return lc6000_rewrite_link(b, r, l, o, c);
}
static int lc6000_hub_test_identity(const char *v, const char *p, const char *m) {
    return lc6000_identity_is_target(v, p, m);
}
#endif

#endif
