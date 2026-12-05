/* Component-only timing. Maximum of each block's least time across three
 * passes filters shared-runner preemption; not a deck/scheduler certificate. */
#define _POSIX_C_SOURCE 200809L
#include "dsp_insert_internal.h"
#include <assert.h>
#include <stdio.h>
#include <time.h>

enum { ROUTES = 8, BLOCKS = 128 };
static struct ex_dsp_instance states[ROUTES];
static float samples[ROUTES][2][EX_DSP_MAX_FRAMES];
static uint64_t least[BLOCKS];
static volatile float observed;

static uint64_t clock_ns(void)
{
    struct timespec t;
    assert(!clock_gettime(CLOCK_MONOTONIC, &t));
    return (uint64_t)t.tv_sec * UINT64_C(1000000000) + (uint64_t)t.tv_nsec;
}

int main(void)
{
    const unsigned sizes[] = {64, 225, 1024, EX_DSP_MAX_FRAMES};
    unsigned misses = 0;
    for (unsigned n = 0; n < sizeof sizes / sizeof *sizes; ++n) {
        unsigned frames = sizes[n];
        for (unsigned i = 0; i < BLOCKS; ++i) least[i] = UINT64_MAX;
        for (unsigned pass = 0; pass < 3; ++pass) {
            for (unsigned route = 0; route < ROUTES; ++route) {
                struct ex_dsp_capability c = {
                    EX_DSP_ABI_V1, sizeof c, EX_DSP_CAP_OBSERVED,
                    {route < 4 ? EX_DSP_CHANNEL : EX_DSP_OUTPUT,
                     route < 4 ? route + 1 : route - 4,
                     route < 4 ? EX_DSP_PRE_FADER : EX_DSP_POST_MIX},
                    route + 1, 1, 96000, EX_DSP_MAX_FRAMES, 2
                };
                assert(ex_dsp_init(&states[route], &c) == EX_DSP_OK);
                for (unsigned ch = 0; ch < 2; ++ch)
                    for (unsigned i = 0; i < EX_DSP_MAX_FRAMES; ++i) samples[route][ch][i] = .5f;
            }
            for (unsigned block = 0; block < BLOCKS; ++block) {
                struct ex_dsp_block b[ROUTES];
                for (unsigned route = 0; route < ROUTES; ++route) {
                    struct ex_dsp_capability *c = &states[route].capability;
                    struct ex_dsp_command q = {
                        EX_DSP_ABI_V1, sizeof q, c->route, c->owner_token, 1,
                        EX_DSP_GAIN, block % 2 ? .25f : .75f, 1000000000
                    };
                    assert(ex_dsp_publish(&states[route], &q, 1) == EX_DSP_OK);
                    b[route] = (struct ex_dsp_block){
                        EX_DSP_ABI_V1, sizeof b[route], c->route, c->owner_token,
                        1, 96000, 2, frames, samples[route][0], samples[route][1]
                    };
                    for (unsigned i = 0; i < frames; ++i)
                        samples[route][0][i] = samples[route][1][i] = .5f;
                }
                uint64_t start = clock_ns();
                for (unsigned route = 0; route < ROUTES; ++route)
                    assert(ex_dsp_process(&states[route], &b[route], 1) == EX_DSP_PROCESSED);
                uint64_t elapsed = clock_ns() - start;
                if (elapsed < least[block]) least[block] = elapsed;
                observed = samples[7][0][frames - 1];
            }
        }
        uint64_t maximum = 0, budget = (uint64_t)frames * UINT64_C(1000000000) / 96000;
        for (unsigned i = 0; i < BLOCKS; ++i) {
            if (least[i] > maximum) maximum = least[i];
            if (least[i] > budget) ++misses;
        }
        printf("DSP insert 8 routes: frames=%u max_of_min_ns=%llu budget_ns=%llu\n",
               frames, (unsigned long long)maximum, (unsigned long long)budget);
    }
    return misses ? 1 : 0;
}
