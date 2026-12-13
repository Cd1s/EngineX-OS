/*
 * Native/armhf unit test for the stock ALSA USBPort topology (#436).
 * gcc -O2 -Wall -Wextra -Werror -DLC6000_USB_HUB_TEST tools/ui-mod/test_lc6000_usb_hub.c -lpthread -o /tmp/lc6000
 */
#ifndef _GNU_SOURCE
#define _GNU_SOURCE
#endif
#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>
#include "lc6000_usb_hub.h"

static void mkdir_p(const char *p) {
    char cmd[8192];
    int n = snprintf(cmd, sizeof cmd, "mkdir -p '%s'", p);
    assert(n > 0 && (size_t)n < sizeof cmd);
    assert(system(cmd) == 0);
}

static void write_text(const char *p, const char *v) {
    FILE *f = fopen(p, "w");
    assert(f != NULL);
    fputs(v, f);
    fclose(f);
}

static void add_usb(const char *root, const char *parent) {
    char p[4096], q[4096 + 32];
    int n = snprintf(p, sizeof p, "%s/bus/usb/devices/%s", root, parent);
    assert(n > 0 && (size_t)n < sizeof p);
    mkdir_p(p);
    n = snprintf(q, sizeof q, "%s/idVendor", p);
    assert(n > 0 && (size_t)n < sizeof q);
    write_text(q, "15e4\n");
    n = snprintf(q, sizeof q, "%s/idProduct", p);
    assert(n > 0 && (size_t)n < sizeof q);
    write_text(q, "b010\n");
    n = snprintf(q, sizeof q, "%s/product", p);
    assert(n > 0 && (size_t)n < sizeof q);
    write_text(q, "LC6000 Controller\n");
}

static void test_direct_and_hub(const char *root) {
    char out[256];
    add_usb(root, "2-1"); add_usb(root, "2-1.1"); add_usb(root, "2-1.2");
    add_usb(root, "1-1"); add_usb(root, "1-1.1"); add_usb(root, "1-1.2");
    add_usb(root, "2-1.3"); add_usb(root, "2-1.3.1"); add_usb(root, "2-1.3.2");
    add_usb(root, "2-1.4"); add_usb(root, "2-1.4.1"); add_usb(root, "2-1.4.2");
    add_usb(root, "2-1.5"); add_usb(root, "2-1.5.1");

    lc6000_hub_test_reset();
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.1:1.0"));
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.3.2:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.2:1.0"));
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.4.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../1-1.1:1.0"));
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.4.2:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../1-1.2:1.0"));
    /* 3rd concurrent hub controller must be rejected once Deck 3 and Deck 4 are occupied. */
    assert(!lc6000_hub_test_rewrite("JP21", root, "../../../2-1.5.1:1.0", out, sizeof out));

    /* Direct port 2-1 occupies Deck 3, so a hub controller gets Deck 4 (1-1). */
    lc6000_hub_test_reset();
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.1:1.0"));
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../1-1.1:1.0"));

    /* Direct port 1-1 occupies Deck 4, so a hub controller gets Deck 3 (2-1). */
    lc6000_hub_test_reset();
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../1-1.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../1-1.1:1.0"));
    assert(lc6000_hub_test_rewrite("JP21", root, "../../../2-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.1:1.0"));

    /* JP21X and JP22 share the 2-1 / 1-1 stock USBPort topology. */
    lc6000_hub_test_reset();
    assert(lc6000_hub_test_rewrite("JP21X", root, "../../../2-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.1:1.0"));
    lc6000_hub_test_reset();
    assert(lc6000_hub_test_rewrite("JP22", root, "../../../2-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../2-1.1:1.0"));
}

static void test_jc11_and_prune(const char *root) {
    char out[256];
    lc6000_hub_test_reset();
    add_usb(root, "3-1.2"); add_usb(root, "3-1.2.1");
    add_usb(root, "3-1.3"); add_usb(root, "3-1.3.1");
    add_usb(root, "3-1.4"); add_usb(root, "3-1.4.1");
    assert(lc6000_hub_test_rewrite("JC11", root, "../../../3-1.3.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../3-1.2.1:1.0"));
    assert(lc6000_hub_test_rewrite("JC11S", root, "../../../3-1.4.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../3-1.1.1:1.0"));

    char cmd[1024], file[1024];
    snprintf(file, sizeof file, "%s/bus/usb/devices/3-1.3/idVendor", root); unlink(file);
    snprintf(file, sizeof file, "%s/bus/usb/devices/3-1.3/idProduct", root); unlink(file);
    snprintf(file, sizeof file, "%s/bus/usb/devices/3-1.3/product", root); unlink(file);
    snprintf(cmd, sizeof cmd, "rmdir '%s/bus/usb/devices/3-1.3'", root);
    assert(system(cmd) == 0);

    add_usb(root, "3-1.5"); add_usb(root, "3-1.5.1");
    assert(lc6000_hub_test_rewrite("JC11", root, "../../../3-1.5.1:1.0", out, sizeof out));
    assert(!strcmp(out, "../../../3-1.2.1:1.0"));
}

int main(void) {
    char root[] = "/tmp/lc6000-sys-XXXXXX";
    assert(mkdtemp(root) != NULL);
    test_direct_and_hub(root);
    test_jc11_and_prune(root);
    assert(!lc6000_hub_test_identity("15e4", "8006", "SC5000 Prime Controller"));
    assert(!lc6000_hub_test_identity("15e4", "800a", "SC5000M Prime Controller"));
    assert(!lc6000_hub_test_identity("15e4", "800d", "SC6000 Prime Controller"));
    assert(!lc6000_hub_test_identity("1234", "b010", "LC6000 Controller"));
    assert(lc6000_hub_test_identity("15e4", "b010", "LC6000 Controller"));
    assert(!lc6000_hub_test_rewrite("JP07", root, "../../../2-1.3.1:1.0", (char[256]){0}, 256));
    char rmcmd[1024];
    snprintf(rmcmd, sizeof rmcmd, "rm -rf '%s'", root);
    assert(system(rmcmd) == 0);
    puts("test_lc6000_usb_hub PASS");
    return 0;
}
