#ifndef ENGINEX_DVS_CAPTURE_RING_H
#define ENGINEX_DVS_CAPTURE_RING_H
/* One native audio producer, one analysis consumer. Call init off RT.
 * Never share one instance between multiple capture devices or writers. */
#include <stdatomic.h>
#include <limits.h>
#include <stdint.h>
#define DVS_FRAMES 256u
#define DVS_SLOTS 16u
_Static_assert(UINT_MAX == UINT32_MAX && ATOMIC_INT_LOCK_FREE == 2, "requires lock-free u32 indices");
struct dvs_packet { unsigned frames, gap; int16_t pcm[2*DVS_FRAMES]; };
struct dvs_ring {
    atomic_uint write_pos, read_pos, drops;
    unsigned missed; /* producer-owned; mark first packet following a gap */
    struct dvs_packet slot[DVS_SLOTS];
};
static inline void dvs_ring_init(struct dvs_ring *r) {
    atomic_init(&r->write_pos,0); atomic_init(&r->read_pos,0); atomic_init(&r->drops,0);
    r->missed=0;
    /* Pre-touch storage off RT on first initialization (not an OS mlock). */
    volatile unsigned char *storage=(volatile unsigned char *)r->slot;
    for (unsigned i=0;i<sizeof r->slot;i++) storage[i]=0;
}
static inline int dvs_ring_push(struct dvs_ring *r,const int16_t *pcm,unsigned n) {
    unsigned w=atomic_load_explicit(&r->write_pos,memory_order_relaxed);
    if (!n) return 0;
    if (!pcm || n>DVS_FRAMES || w-atomic_load_explicit(&r->read_pos,memory_order_acquire)>=DVS_SLOTS) {
        r->missed=1; /* single writer: no RMW retry loop needed on ARM */
        unsigned d=atomic_load_explicit(&r->drops,memory_order_relaxed);
        atomic_store_explicit(&r->drops,d+1,memory_order_relaxed); return 0;
    }
    struct dvs_packet *p=&r->slot[w%DVS_SLOTS]; p->frames=n; p->gap=r->missed; r->missed=0;
    for (unsigned i=0;i<n*2;i++) p->pcm[i]=pcm[i];
    atomic_store_explicit(&r->write_pos,w+1,memory_order_release);
    return 1;
}
/* Returned packet valid only until this consumer calls release. */
static inline const struct dvs_packet *dvs_ring_front(struct dvs_ring *r) {
    unsigned i=atomic_load_explicit(&r->read_pos,memory_order_relaxed);
    return i==atomic_load_explicit(&r->write_pos,memory_order_acquire)?0:&r->slot[i%DVS_SLOTS];
}
static inline void dvs_ring_release(struct dvs_ring *r) {
    unsigned i=atomic_load_explicit(&r->read_pos,memory_order_relaxed);
    atomic_store_explicit(&r->read_pos,i+1,memory_order_release);
}
#endif
