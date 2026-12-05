/* Compile as a freestanding object, not a standalone linked program:
 * cc -O2 -ffreestanding -fno-builtin -include dvs_rt_poison.h -c rt_capture_probe.c
 * nm -u on the resulting object should be empty on supported platforms. */
#include "capture_ring.h"
int dvs_probe_push(struct dvs_ring *r, const int16_t *pcm, unsigned frames)
{
    return dvs_ring_push(r, pcm, frames);
}
