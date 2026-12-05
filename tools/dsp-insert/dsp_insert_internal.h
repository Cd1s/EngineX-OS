/* C-host storage; not a serialized, cross-process or plug-in ABI. */
#ifndef ENGINEX_DSP_INSERT_INTERNAL_H
#define ENGINEX_DSP_INSERT_INTERNAL_H
#include "dsp_insert.h"
#include <stdatomic.h>

enum { EX_DSP_WORDS = 6 }; /* processor, gain bits, published-at, deadline */
struct ex_dsp_instance {
    struct ex_dsp_capability capability; /* immutable while threads run */
    atomic_uint publisher, consumer, sequence;
    atomic_uint words[EX_DSP_WORDS];
    /* Render-owner state: never read or written by the control thread. */
    uint32_t version, remaining;
    uint64_t last_now_ns, published_ns, deadline_ns;
    float gain, target, step;
};
#endif
