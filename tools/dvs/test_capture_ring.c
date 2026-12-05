/* Host fixture. Real-time producer has no OS, allocation, or blocking calls. */
#include <assert.h>
#include <pthread.h>
#include <sched.h>
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <stdatomic.h>
#include <stdint.h>
#include <limits.h>
#pragma GCC poison malloc calloc realloc free printf open close read write pthread_mutex_lock pthread_mutex_unlock
#include "capture_ring.h"

static struct dvs_ring ring;
static const unsigned iterations=150000;
static void *produce(void *ignored) {
    (void)ignored;
    for (unsigned i=0;i<iterations;i++){
        int16_t p[2]={(int16_t)(i%16384),(int16_t)-(int)(i%16384)};
        while (!dvs_ring_push(&ring,p,1)) sched_yield(); /* test producer retries; live callbacks NEVER retry */
    }
    return NULL;
}
int main(void) {
    dvs_ring_init(&ring);
    atomic_store(&ring.read_pos,UINT_MAX-4u);atomic_store(&ring.write_pos,UINT_MAX-4u);
    int16_t p[2]={1,-1};
    for (unsigned i=0;i<DVS_SLOTS;i++)assert(dvs_ring_push(&ring,p,1));
    assert(!dvs_ring_push(&ring,p,1));assert(atomic_load(&ring.drops)==1);
    for (unsigned i=0;i<DVS_SLOTS;i++){const struct dvs_packet *s=dvs_ring_front(&ring);assert(s && !s->gap);dvs_ring_release(&ring);}
    assert(!dvs_ring_front(&ring));assert(dvs_ring_push(&ring,p,1));assert(dvs_ring_front(&ring)->gap);
    dvs_ring_release(&ring);
    pthread_t writer;assert(!pthread_create(&writer,NULL,produce,NULL));
    for (unsigned i=0;i<iterations;i++){
        const struct dvs_packet *s;while (!(s=dvs_ring_front(&ring)))sched_yield();
        assert(s->frames==1 && s->pcm[0]==(int)(i%16384) && s->pcm[1]==-(int)(i%16384));
        dvs_ring_release(&ring);
    }
    assert(!pthread_join(writer,NULL));assert(!dvs_ring_front(&ring));puts("capture ring PASS: u32 wrap, gap marking, FIFO 150000 concurrent packets");
}
