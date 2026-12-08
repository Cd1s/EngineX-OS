#include "dsp_insert_internal.h"
#include <assert.h>
#include <math.h>
#include <pthread.h>
#include <stdio.h>

static struct ex_dsp_instance instance;
static struct ex_dsp_capability cap = {
    EX_DSP_ABI_V1, sizeof cap, EX_DSP_CAP_OBSERVED,
    {EX_DSP_CHANNEL, 2, EX_DSP_PRE_FADER}, 1, 1, 48000, 64, 2
};

static void *publish(void *arg)
{
    unsigned tag = *(unsigned *)arg;
    struct ex_dsp_command c = {
        EX_DSP_ABI_V1, sizeof c, cap.route, 1, 1, EX_DSP_GAIN,
        tag == 11 ? .25f : .75f, tag + (tag == 11 ? UINT64_C(1000000000) : UINT64_C(2000000000))
    };
    for (unsigned i = 0; i < 20000; ++i) {
        int rc = ex_dsp_publish(&instance, &c, tag);
        assert(rc == EX_DSP_OK || rc == EX_DSP_BUSY);
    }
    return NULL;
}

static void render(void)
{
    float l[64], r[64];
    for (unsigned i = 0; i < 64; ++i) { l[i] = .5f; r[i] = -.25f; }
    struct ex_dsp_block b = {
        EX_DSP_ABI_V1, sizeof b, cap.route, 1, 1, 48000, 2, 64, l, r
    };
    int rc = ex_dsp_process(&instance, &b, 100);
    assert(rc == EX_DSP_OK || rc == EX_DSP_PROCESSED || rc == EX_DSP_BUSY);
    for (unsigned i = 0; i < 64; ++i)
        assert(isfinite(l[i]) && l[i] >= 0 && l[i] <= .5f && r[i] == -l[i] * .5f);
}

static void *consume(void *unused)
{
    (void)unused;
    for (unsigned i = 0; i < 12000; ++i) render();
    return NULL;
}

int main(void)
{
    assert(ex_dsp_init(&instance, &cap) == EX_DSP_OK);
    unsigned tags[] = {11, 22}; pthread_t publishers[2];
    for (unsigned i = 0; i < 2; ++i) assert(!pthread_create(&publishers[i], NULL, publish, &tags[i]));
    for (unsigned i = 0; i < 20000; ++i) {
        render();
        /* Only the render owner touches these fields. A torn snapshot fails
         * correlated timestamp/gain checks even if its output is finite. */
        if (instance.published_ns == 11) {
            assert(instance.deadline_ns == UINT64_C(1000000011));
            assert(instance.target == .25f);
        } else if (instance.published_ns == 22) {
            assert(instance.deadline_ns == UINT64_C(2000000022));
            assert(instance.target == .75f);
        } else assert(instance.published_ns == 0);
    }
    for (unsigned i = 0; i < 2; ++i) assert(!pthread_join(publishers[i], NULL));
    render(); assert(instance.version != 0);
    pthread_t consumers[2];
    for (unsigned i = 0; i < 2; ++i) assert(!pthread_create(&consumers[i], NULL, consume, NULL));
    for (unsigned i = 0; i < 2; ++i) assert(!pthread_join(consumers[i], NULL));
    puts("PASS DSP insert: competing publishers, coherent snapshots and reentrant consumers");
    return 0;
}
