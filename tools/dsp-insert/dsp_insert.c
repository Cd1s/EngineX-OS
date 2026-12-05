#include "dsp_insert_internal.h"
#include <float.h>
#include <limits.h>
#include <stddef.h>
#include <string.h>

_Static_assert(ATOMIC_INT_LOCK_FREE == 2 && UINT_MAX == UINT32_MAX,
               "requires always-lock-free 32-bit unsigned atomics");
_Static_assert(sizeof(float) == 4 && FLT_RADIX == 2 && FLT_MANT_DIG == 24,
               "requires binary32 PCM");

static int route_valid(struct ex_dsp_route r)
{
    if (r.kind == EX_DSP_CHANNEL)
        return r.index >= 1 && r.index <= 4 &&
               (r.stage == EX_DSP_PRE_FADER || r.stage == EX_DSP_POST_FADER);
    return r.kind == EX_DSP_OUTPUT && r.index <= EX_DSP_ZONE && r.stage == EX_DSP_POST_MIX;
}

static int route_equal(struct ex_dsp_route a, struct ex_dsp_route b)
{
    return a.kind == b.kind && a.index == b.index && a.stage == b.stage;
}

static int capability_valid(const struct ex_dsp_capability *c)
{
    return c && c->abi_version == EX_DSP_ABI_V1 && c->struct_bytes == sizeof *c &&
           c->flags == EX_DSP_CAP_OBSERVED && route_valid(c->route) &&
           c->owner_token && c->format_epoch && c->channels == 2 &&
           c->sample_rate >= 32000 && c->sample_rate <= 192000 &&
           c->max_frames && c->max_frames <= EX_DSP_MAX_FRAMES;
}

int ex_dsp_init(struct ex_dsp_instance *s, const struct ex_dsp_capability *c)
{
    if (!s) return EX_DSP_INVALID;
    /* Quiescent setup only. Nothing here clears active render-owned state. */
    memset(s, 0, sizeof *s);
    atomic_init(&s->publisher, 0); atomic_init(&s->consumer, 0);
    atomic_init(&s->sequence, 0);
    for (unsigned i = 0; i < EX_DSP_WORDS; ++i) atomic_init(&s->words[i], 0);
    s->gain = s->target = 1.0f;
    if (!capability_valid(c)) return EX_DSP_INVALID;
    s->capability = *c;
    return EX_DSP_OK;
}

int ex_dsp_describe(const struct ex_dsp_instance *s, struct ex_dsp_capability *out)
{
    if (!s || !out || !capability_valid(&s->capability)) return EX_DSP_UNSUPPORTED;
    *out = s->capability;
    return EX_DSP_OK;
}

int ex_dsp_publish(struct ex_dsp_instance *s, const struct ex_dsp_command *c, uint64_t now)
{
    if (!s || !c || !capability_valid(&s->capability)) return EX_DSP_INVALID;
    const struct ex_dsp_capability *cap = &s->capability;
    if (c->abi_version != EX_DSP_ABI_V1 || c->struct_bytes != sizeof *c ||
        !route_equal(c->route, cap->route) || c->owner_token != cap->owner_token ||
        c->format_epoch != cap->format_epoch || !(c->gain >= 0.0f && c->gain <= 1.0f) ||
        c->valid_until_ns <= now || c->valid_until_ns - now > EX_DSP_MAX_LEASE_NS)
        return EX_DSP_INVALID;
    if (c->processor != EX_DSP_BYPASS && c->processor != EX_DSP_GAIN) return EX_DSP_UNSUPPORTED;
    if (c->processor == EX_DSP_BYPASS && c->gain != 1.0f) return EX_DSP_INVALID;
    unsigned expected = 0;
    if (!atomic_compare_exchange_strong(&s->publisher, &expected, 1)) return EX_DSP_BUSY;
    uint32_t gain;
    memcpy(&gain, &c->gain, sizeof gain);
    uint32_t w[EX_DSP_WORDS] = {
        c->processor, gain, (uint32_t)now, (uint32_t)(now >> 32),
        (uint32_t)c->valid_until_ns, (uint32_t)(c->valid_until_ns >> 32)
    };
    unsigned seq = atomic_load(&s->sequence);
    atomic_store(&s->sequence, seq + 1u);
    for (unsigned i = 0; i < EX_DSP_WORDS; ++i) atomic_store(&s->words[i], w[i]);
    atomic_store(&s->sequence, seq + 2u); /* unsigned wrap is defined; 0 is valid */
    atomic_store(&s->publisher, 0);
    return EX_DSP_OK;
}

static int receive(struct ex_dsp_instance *s, uint32_t *w)
{
    unsigned seq = atomic_load(&s->sequence);
    if ((seq & 1u) || seq == s->version) return 0;
    for (unsigned i = 0; i < EX_DSP_WORDS; ++i) w[i] = atomic_load(&s->words[i]);
    if (seq != atomic_load(&s->sequence)) return 0;
    s->version = seq;
    return 1;
}

static void target(struct ex_dsp_instance *s, float gain)
{
    /* Heartbeats must not restart a transition to the same target. */
    if (gain == s->target) return;
    s->target = gain;
    s->remaining = s->capability.sample_rate / 100u;
    s->step = (gain - s->gain) / (float)s->remaining;
}

static float sample(float x, float gain)
{
    uint32_t bits;
    memcpy(&bits, &x, sizeof bits);
    unsigned exponent = bits & UINT32_C(0x7f800000);
    /* Active reference gain only: reject non-finite samples and flush
     * subnormals before multiplication; an inactive insert touches no bits. */
    if (!exponent || exponent == UINT32_C(0x7f800000)) return 0.0f;
    float y = x * gain;
    memcpy(&bits, &y, sizeof bits);
    return (bits & UINT32_C(0x7f800000)) ? y : 0.0f;
}

int ex_dsp_process(struct ex_dsp_instance *s, const struct ex_dsp_block *b, uint64_t now)
{
    if (!s || !b || !capability_valid(&s->capability)) return EX_DSP_INVALID;
    const struct ex_dsp_capability *c = &s->capability;
    if (b->abi_version != EX_DSP_ABI_V1 || b->struct_bytes != sizeof *b ||
        !route_equal(b->route, c->route) || b->owner_token != c->owner_token ||
        b->format_epoch != c->format_epoch || b->sample_rate != c->sample_rate ||
        b->channels != 2 || b->frames > c->max_frames)
        return EX_DSP_UNSUPPORTED;
    if (!b->frames) return EX_DSP_OK;
    uintptr_t l = (uintptr_t)b->left, r = (uintptr_t)b->right;
    size_t bytes = (size_t)b->frames * sizeof(float);
    if (!l || !r || l % _Alignof(float) || r % _Alignof(float) ||
        (l > r ? l - r : r - l) < bytes)
        return EX_DSP_INVALID;
    unsigned expected = 0;
    if (!atomic_compare_exchange_strong(&s->consumer, &expected, 1)) return EX_DSP_BUSY;
    if (now < s->last_now_ns) {
        s->deadline_ns = 0;
        target(s, 1.0f);
    } else {
        uint32_t w[EX_DSP_WORDS];
        if (receive(s, w)) {
            s->published_ns = ((uint64_t)w[3] << 32) | w[2];
            s->deadline_ns = ((uint64_t)w[5] << 32) | w[4];
            float gain;
            memcpy(&gain, &w[1], sizeof gain);
            int fresh = now >= s->published_ns && now < s->deadline_ns;
            target(s, fresh && w[0] == EX_DSP_GAIN ? gain : 1.0f);
        }
    }
    s->last_now_ns = now;
    if (!s->deadline_ns || now < s->published_ns || now >= s->deadline_ns) target(s, 1.0f);
    int result = EX_DSP_OK;
    if (s->gain != 1.0f || s->remaining) {
        result = EX_DSP_PROCESSED;
        for (unsigned i = 0; i < b->frames; ++i) {
            if (s->remaining) {
                if (--s->remaining) s->gain += s->step;
                else s->gain = s->target;
            }
            if (s->gain != 1.0f) {
                b->left[i] = sample(b->left[i], s->gain);
                b->right[i] = sample(b->right[i], s->gain);
            }
        }
    }
    atomic_store(&s->consumer, 0);
    return result;
}
