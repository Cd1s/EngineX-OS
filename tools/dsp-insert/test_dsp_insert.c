#include "dsp_insert_internal.h"
#include <assert.h>
#include <float.h>
#include <math.h>
#include <stdio.h>
#include <string.h>

static struct ex_dsp_capability capability(unsigned kind, unsigned index, unsigned stage)
{
    struct ex_dsp_capability c = {
        EX_DSP_ABI_V1, sizeof c, EX_DSP_CAP_OBSERVED, {kind, index, stage},
        123, 1, 48000, EX_DSP_MAX_FRAMES, 2
    };
    return c;
}

static struct ex_dsp_command command(const struct ex_dsp_capability *c, float gain, uint64_t deadline)
{
    struct ex_dsp_command q = {
        EX_DSP_ABI_V1, sizeof q, c->route, c->owner_token, c->format_epoch,
        EX_DSP_GAIN, gain, deadline
    };
    return q;
}

static struct ex_dsp_block block(const struct ex_dsp_capability *c, float *l, float *r, unsigned n)
{
    struct ex_dsp_block b = {
        EX_DSP_ABI_V1, sizeof b, c->route, c->owner_token, c->format_epoch,
        c->sample_rate, c->channels, n, l, r
    };
    return b;
}

static void fill(float *l, float *r, unsigned n)
{
    for (unsigned i = 0; i < n; ++i) { l[i] = 0.5f; r[i] = -0.25f; }
}

static void routes_and_rejections(void)
{
    struct ex_dsp_instance s;
    for (unsigned ch = 1; ch <= 4; ++ch)
        for (unsigned stage = EX_DSP_PRE_FADER; stage <= EX_DSP_POST_FADER; ++stage) {
            struct ex_dsp_capability c = capability(EX_DSP_CHANNEL, ch, stage), out;
            assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
            assert(ex_dsp_describe(&s, &out) == EX_DSP_OK);
            assert(out.route.index == ch && out.route.stage == stage);
        }
    for (unsigned out = EX_DSP_MAIN; out <= EX_DSP_ZONE; ++out) {
        struct ex_dsp_capability c = capability(EX_DSP_OUTPUT, out, EX_DSP_POST_MIX);
        assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
    }
    struct ex_dsp_capability c = capability(EX_DSP_CHANNEL, 1, EX_DSP_POST_MIX);
    assert(ex_dsp_init(&s, &c) == EX_DSP_INVALID);
    c = capability(EX_DSP_OUTPUT, 0, EX_DSP_POST_MIX);
    c.flags = 0; assert(ex_dsp_init(&s, &c) == EX_DSP_INVALID);
    c.flags = EX_DSP_CAP_OBSERVED; c.owner_token = 0;
    assert(ex_dsp_init(&s, &c) == EX_DSP_INVALID);
    c.owner_token = 1; c.channels = 1; assert(ex_dsp_init(&s, &c) == EX_DSP_INVALID);
    c.channels = 2; c.abi_version++; assert(ex_dsp_init(&s, &c) == EX_DSP_INVALID);
    assert(ex_dsp_describe(&s, &c) == EX_DSP_UNSUPPORTED);
}

static void bit_exact_bypass_and_bounds(void)
{
    static const uint32_t bits[] = {
        0, 0x80000000u, 1, 0x80000001u, 0x3f800000u, 0xbf800000u, 0x7f7fffffu, 0x7fc01234u
    };
    struct ex_dsp_instance s;
    struct ex_dsp_capability c = capability(EX_DSP_OUTPUT, EX_DSP_MAIN, EX_DSP_POST_MIX);
    assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
    float l[8], r[8];
    memcpy(l, bits, sizeof l); memcpy(r, bits, sizeof r);
    struct ex_dsp_block b = block(&c, l, r, 8);
    assert(ex_dsp_process(&s, &b, 10) == EX_DSP_OK);
    assert(!memcmp(l, bits, sizeof l) && !memcmp(r, bits, sizeof r));
    b.owner_token++; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_UNSUPPORTED); b.owner_token--;
    b.route.index++; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_UNSUPPORTED); b.route.index--;
    b.format_epoch++; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_UNSUPPORTED); b.format_epoch--;
    b.sample_rate++; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_UNSUPPORTED); b.sample_rate--;
    b.frames = EX_DSP_MAX_FRAMES + 1; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_UNSUPPORTED); b.frames = 8;
    b.right = l + 1; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_INVALID); b.right = r;
    b.left = NULL; assert(ex_dsp_process(&s, &b, 10) == EX_DSP_INVALID); b.left = l;
    atomic_store(&s.consumer, 1);
    assert(ex_dsp_process(&s, &b, 10) == EX_DSP_BUSY);
    atomic_store(&s.consumer, 0);
    assert(!memcmp(l, bits, sizeof l) && !memcmp(r, bits, sizeof r));
}

static void commands_and_snapshot(void)
{
    struct ex_dsp_instance s;
    struct ex_dsp_capability c = capability(EX_DSP_CHANNEL, 4, EX_DSP_PRE_FADER);
    assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
    struct ex_dsp_command q = command(&c, .5f, 1000000100);
    q.gain = NAN; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.gain = INFINITY; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.gain = 1.01f; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.gain = -.01f; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.gain = .5f; q.owner_token++; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID); q.owner_token--;
    q.format_epoch++; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID); q.format_epoch--;
    q.route.index--; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID); q.route.index++;
    q.processor = 100; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_UNSUPPORTED);
    q.processor = EX_DSP_BYPASS; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.processor = EX_DSP_GAIN;
    q.valid_until_ns = 100; assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.valid_until_ns = EX_DSP_MAX_LEASE_NS + 101;
    assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_INVALID);
    q.valid_until_ns = EX_DSP_MAX_LEASE_NS + 100;
    atomic_store(&s.publisher, 1);
    assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_BUSY);
    atomic_store(&s.publisher, 0);
    assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_OK);
    float l[512], r[512]; fill(l, r, 512);
    struct ex_dsp_block b = block(&c, l, r, 0);
    assert(ex_dsp_process(&s, &b, 100) == EX_DSP_OK);
    assert(s.version == 0); /* no control transaction on an empty callback */
    b.frames = 512;
    assert(ex_dsp_process(&s, &b, 100) == EX_DSP_PROCESSED);
    assert(l[511] == .25f && r[511] == -.125f);
    /* A publisher suspended halfway through an update cannot extend the lease. */
    atomic_fetch_add(&s.sequence, 1);
    atomic_store(&s.words[4], UINT32_MAX);
    fill(l, r, 512);
    assert(ex_dsp_process(&s, &b, q.valid_until_ns) == EX_DSP_PROCESSED);
    assert(l[511] == .5f && r[511] == -.25f);
    /* No worker call is necessary to reach exact dry bypass. */
    assert(ex_dsp_process(&s, &b, q.valid_until_ns + 1) == EX_DSP_OK);
}

static void block_cuts_and_heartbeats(void)
{
    static float l[4096], r[4096], a[4096], b[4096];
    struct ex_dsp_instance one, many;
    struct ex_dsp_capability c = capability(EX_DSP_OUTPUT, EX_DSP_BOOTH, EX_DSP_POST_MIX);
    assert(ex_dsp_init(&one, &c) == EX_DSP_OK && ex_dsp_init(&many, &c) == EX_DSP_OK);
    struct ex_dsp_command q = command(&c, .25f, 1000000000);
    assert(ex_dsp_publish(&one, &q, 1) == EX_DSP_OK);
    assert(ex_dsp_publish(&many, &q, 1) == EX_DSP_OK);
    for (unsigned i = 0; i < 4096; ++i) { l[i] = a[i] = (float)i / 8192; r[i] = b[i] = -l[i]; }
    struct ex_dsp_block all = block(&c, l, r, 4096);
    assert(ex_dsp_process(&one, &all, 1) == EX_DSP_PROCESSED);
    unsigned cuts[] = {1, 63, 225, 7, 512};
    for (unsigned i = 0, j = 0; i < 4096; ++j) {
        unsigned n = cuts[j % 5]; if (n > 4096 - i) n = 4096 - i;
        /* Lease renewal at unchanged gain must not restart its ramp. */
        assert(ex_dsp_publish(&many, &q, 1) == EX_DSP_OK);
        struct ex_dsp_block part = block(&c, a + i, b + i, n);
        assert(ex_dsp_process(&many, &part, 1) == EX_DSP_PROCESSED);
        i += n;
    }
    assert(!memcmp(l, a, sizeof l) && !memcmp(r, b, sizeof r));
    assert(l[0] == 0 && l[1000] == (float)1000 / 32768);
}

static void expiry_clock_wrap_and_isolation(void)
{
    float l[512], r[512];
    struct ex_dsp_instance s, other;
    struct ex_dsp_capability c = capability(EX_DSP_OUTPUT, EX_DSP_MAIN, EX_DSP_POST_MIX);
    assert(ex_dsp_init(&s, &c) == EX_DSP_OK && ex_dsp_init(&other, &c) == EX_DSP_OK);
    struct ex_dsp_command q = command(&c, 0, 200);
    /* Exercise publication counter wrap, not only its ordinary low values. */
    atomic_store(&s.sequence, UINT32_MAX - 1); s.version = UINT32_MAX - 1;
    assert(ex_dsp_publish(&s, &q, 100) == EX_DSP_OK);
    struct ex_dsp_block b = block(&c, l, r, 512);
    fill(l, r, 512);
    assert(ex_dsp_process(&s, &b, 100) == EX_DSP_PROCESSED);
    assert(l[511] == 0 && s.version == 0);
    fill(l, r, 512);
    assert(ex_dsp_process(&s, &b, 99) == EX_DSP_PROCESSED); /* clock regression */
    assert(l[511] == .5f);
    assert(ex_dsp_process(&s, &b, 150) == EX_DSP_OK); /* old lease never resumes */
    assert(ex_dsp_process(&other, &b, 150) == EX_DSP_OK);
    q.valid_until_ns = 300;
    assert(ex_dsp_publish(&s, &q, 150) == EX_DSP_OK);
    fill(l, r, 512); assert(ex_dsp_process(&s, &b, 150) == EX_DSP_PROCESSED);
    assert(l[511] == 0);
    /* A newer publication already expired at delivery cannot engage the gain. */
    q.gain = .5f; q.valid_until_ns = 310;
    assert(ex_dsp_publish(&s, &q, 300) == EX_DSP_OK);
    fill(l, r, 512); assert(ex_dsp_process(&s, &b, 311) == EX_DSP_PROCESSED);
    assert(l[511] == .5f);
}

static void sample_rates_and_signal(void)
{
    unsigned rates[] = {32000, 44100, 48000, 88200, 96000, 192000};
    static float l[4096], r[4096];
    for (unsigned i = 0; i < sizeof rates / sizeof *rates; ++i) {
        struct ex_dsp_instance s;
        struct ex_dsp_capability c = capability(EX_DSP_CHANNEL, 1, EX_DSP_POST_FADER);
        c.sample_rate = rates[i];
        assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
        struct ex_dsp_command q = command(&c, .5f, 1000000000);
        assert(ex_dsp_publish(&s, &q, 1) == EX_DSP_OK);
        fill(l, r, 4096);
        struct ex_dsp_block b = block(&c, l, r, 4096);
        assert(ex_dsp_process(&s, &b, 1) == EX_DSP_PROCESSED);
        for (unsigned n = 1; n < rates[i] / 100; ++n)
            assert(l[n] <= l[n - 1] && l[n] >= .25f);
        /* No inserted delay: an impulse appears at its own sample position. */
        memset(l, 0, sizeof l); memset(r, 0, sizeof r); l[0] = 1;
        b.frames = 128; assert(ex_dsp_process(&s, &b, 1) == EX_DSP_PROCESSED);
        assert(l[0] == .5f);
        for (unsigned n = 1; n < 128; ++n) assert(l[n] == 0 && r[n] == 0);
        l[0] = NAN; l[1] = INFINITY; l[2] = -INFINITY; l[3] = FLT_MAX;
        assert(ex_dsp_process(&s, &b, 1) == EX_DSP_PROCESSED);
        assert(l[0] == 0 && l[1] == 0 && l[2] == 0 && isfinite(l[3]));
        q.processor = EX_DSP_BYPASS; q.gain = 1;
        assert(ex_dsp_publish(&s, &q, 1) == EX_DSP_OK);
        b.frames = 4096; fill(l, r, 4096);
        assert(ex_dsp_process(&s, &b, 1) == EX_DSP_PROCESSED);
        assert(l[4095] == .5f && r[4095] == -.25f);
        assert(ex_dsp_process(&s, &b, 1) == EX_DSP_OK);
    }
}

static void timestamp_width_and_rebind(void)
{
    struct ex_dsp_instance s;
    struct ex_dsp_capability c = capability(EX_DSP_CHANNEL, 3, EX_DSP_POST_FADER);
    uint64_t now = UINT64_C(0x2fffffff0); /* deadline crosses a 32-bit word */
    assert(ex_dsp_init(&s, &c) == EX_DSP_OK);
    struct ex_dsp_command q = command(&c, .5f, now + 1000);
    assert(ex_dsp_publish(&s, &q, now) == EX_DSP_OK);
    float l[512], r[512]; fill(l, r, 512);
    struct ex_dsp_block b = block(&c, l, r, 512);
    assert(ex_dsp_process(&s, &b, now) == EX_DSP_PROCESSED);
    assert(s.published_ns == now && s.deadline_ns == now + 1000 && l[511] == .25f);
    q.valid_until_ns = now + 1000000000; q.gain = NAN;
    assert(ex_dsp_publish(&s, &q, now + 500) == EX_DSP_INVALID);
    fill(l, r, 512);
    assert(ex_dsp_process(&s, &b, now + 1000) == EX_DSP_PROCESSED);
    assert(l[511] == .5f); /* invalid publication did not renew the old lease */
    c.format_epoch++;
    assert(ex_dsp_init(&s, &c) == EX_DSP_OK); /* callers are quiescent */
    q.gain = .5f;
    assert(ex_dsp_publish(&s, &q, now + 1000) == EX_DSP_INVALID);
    assert(ex_dsp_process(&s, &b, now + 1000) == EX_DSP_UNSUPPORTED);
    b.format_epoch = c.format_epoch;
    assert(ex_dsp_process(&s, &b, now + 1000) == EX_DSP_OK);
}

int main(void)
{
    routes_and_rejections(); bit_exact_bypass_and_bounds(); commands_and_snapshot();
    block_cuts_and_heartbeats(); expiry_clock_wrap_and_isolation(); sample_rates_and_signal();
    timestamp_width_and_rebind();
    puts("PASS DSP insert: routes, bypass, bounds, leases, suspended publisher, block cuts, signal and rates");
    return 0;
}
