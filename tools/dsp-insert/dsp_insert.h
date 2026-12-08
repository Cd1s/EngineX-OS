/* Experimental source-level C interface. No Engine adapter or plug-in loader. */
#ifndef ENGINEX_DSP_INSERT_H
#define ENGINEX_DSP_INSERT_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

#define EX_DSP_ABI_V1 1u
#define EX_DSP_MAX_FRAMES 8192u
#define EX_DSP_MAX_LEASE_NS UINT64_C(3000000000)
#define EX_DSP_CAP_OBSERVED 1u

enum ex_dsp_route_kind { EX_DSP_CHANNEL = 1, EX_DSP_OUTPUT = 2 };
enum ex_dsp_stage { EX_DSP_PRE_FADER = 1, EX_DSP_POST_FADER = 2, EX_DSP_POST_MIX = 3 };
enum ex_dsp_output { EX_DSP_MAIN, EX_DSP_BOOTH, EX_DSP_HEADPHONES, EX_DSP_ZONE };
enum ex_dsp_processor { EX_DSP_BYPASS, EX_DSP_GAIN };
enum ex_dsp_result {
    EX_DSP_OK = 0, EX_DSP_PROCESSED = 1,
    EX_DSP_INVALID = -1, EX_DSP_UNSUPPORTED = -2, EX_DSP_BUSY = -3
};

struct ex_dsp_route {
    uint32_t kind, index, stage; /* channels 1..4; outputs ex_dsp_output */
};

/* Issued by a trusted future adapter after observing the actual render owner.
 * The declaration of a route does not establish that a device supplies it. */
struct ex_dsp_capability {
    uint32_t abi_version, struct_bytes, flags;
    struct ex_dsp_route route;
    uint32_t owner_token, format_epoch, sample_rate, max_frames, channels;
};

/* One validated command for one bound instance. All timestamps use the same
 * monotonic clock. The host supplies time; this library never reads a clock. */
struct ex_dsp_command {
    uint32_t abi_version, struct_bytes;
    struct ex_dsp_route route;
    uint32_t owner_token, format_epoch, processor;
    float gain; /* reference attenuator only: 0..1; BYPASS requires 1 */
    uint64_t valid_until_ns;
};

struct ex_dsp_block {
    uint32_t abi_version, struct_bytes;
    struct ex_dsp_route route;
    uint32_t owner_token, format_epoch, sample_rate, channels, frames;
    float *left, *right; /* disjoint writable planar float32 arrays */
};

/* Storage is private to the C host; a C++ format adapter sees only a handle. */
struct ex_dsp_instance;

/* Control-side setup, only before threads start or after full quiescence.
 * On failure the instance is inert. Storage must remain resident and alive
 * until both publisher and renderer have stopped. There is no hot reset. */
int ex_dsp_init(struct ex_dsp_instance *, const struct ex_dsp_capability *);
int ex_dsp_describe(const struct ex_dsp_instance *, struct ex_dsp_capability *);

/* No allocation/I/O. Competing publishers return BUSY, never wait. Invalid
 * commands do not renew the previous lease. No executable callbacks accepted. */
int ex_dsp_publish(struct ex_dsp_instance *, const struct ex_dsp_command *, uint64_t now_ns);

/* Optional in-place insert. Returns OK for bypass; all rejection paths leave
 * the buffers untouched. Reentrant consumers return BUSY. A 10 ms gain ramp
 * is processing, not delayed audio. Zero frames consume no command. */
int ex_dsp_process(struct ex_dsp_instance *, const struct ex_dsp_block *, uint64_t now_ns);

#ifdef __cplusplus
}
#endif
#endif
