//go:build cgo

package dvs

/*
#cgo CFLAGS: -std=c11 -O2 -Wall -Wextra
#include <stdlib.h>
#include "../../tools/dvs/capture_ring.h"
#include "../../tools/dvs/dvs_timecode.h"
struct pipeline {
    struct dvs_ring ring;
    struct dvs_timecode state;
    struct dvs_vinyl_profile profile;
    unsigned rate;
    uint32_t lut[1u << 20];
};
static int init_pipeline(struct pipeline *p,unsigned rate,unsigned swap,int invert) {
    // Synthetic bench profile, NOT a licensed or verified CV02.5 calibration.
    p->profile=(struct dvs_vinyl_profile){1000,20,0x20001u,0x4d5a7u,invert?-1.f:1.f,1.f,.54f,.035f,swap};
    p->rate=rate;
    dvs_ring_init(&p->ring);
    return dvs_prepare_lut(&p->profile,p->lut,1u<<20) &&
           dvs_init(&p->state,&p->profile,rate,p->lut,1u<<20);
}
static unsigned get_packet(struct pipeline *p,int16_t *dest,unsigned *gap) {
    const struct dvs_packet *frame=dvs_ring_front(&p->ring);
    if (!frame) return 0;
    unsigned n=frame->frames;
    for(unsigned i=0;i<n*2;i++) dest[i]=frame->pcm[i];
    *gap=frame->gap;
    if(*gap) dvs_init(&p->state,&p->profile,p->rate,p->lut,1u<<20);
    dvs_ring_release(&p->ring);
    return n;
}
static struct dvs_result decode(struct pipeline *p,const int16_t *in,unsigned n) {
    float f[DVS_FRAMES*2];
    for(unsigned i=0;i<n*2;i++) f[i]=in[i]*(1.0f/32768.0f);
    return dvs_process(&p->state,f,f+1,2,n);
}
static unsigned dropped(struct pipeline *p) { return atomic_load_explicit(&p->ring.drops,memory_order_relaxed); }
*/
import "C"
import (
	"errors"
	"unsafe"
)

// Native is single-producer/single-consumer. Stop and join both before Close.
// The Go wrapper runs on a normal worker, not Engine's real-time thread.
type Native struct {
	p       *C.struct_pipeline
	samples [512]int16
	gap     C.uint
	rate    int
}

// NewSynthetic initializes one decoder (~4 MiB LUT) off RT. Calibration is
// explicit: swapping channels and inverting one channel both reverse rotation.
func NewSynthetic(rate int, swap, invertI bool) (*Native, error) {
	if !validRate(rate) {
		return nil, errors.New("unsupported stereo capture rate")
	}
	p := (*C.struct_pipeline)(C.malloc(C.size_t(C.sizeof_struct_pipeline)))
	if p == nil {
		return nil, errors.New("DVS allocation failed")
	}
	var s C.uint
	var i C.int
	if swap {
		s = 1
	}
	if invertI {
		i = 1
	}
	if C.init_pipeline(p, C.uint(rate), s, i) == 0 {
		C.free(unsafe.Pointer(p))
		return nil, errors.New("invalid DVS profile")
	}
	return &Native{p: p, rate: rate}, nil
}
func (n *Native) Close() {
	if n.p != nil {
		C.free(unsafe.Pointer(n.p))
		n.p = nil
	}
}

// CaptureRing returns a borrowed C-owned struct dvs_ring* for an in-process
// native integration. Pass it to the callback before starting capture. Use
// dvs_ring_push directly from C, NEVER call Go from an audio callback. It is
// not an IPC handle. Stop/join native capture before calling Close.
func (n *Native) CaptureRing() unsafe.Pointer { return unsafe.Pointer(&n.p.ring) }

func (n *Native) PushPCM(p []int16) bool {
	if len(p) == 0 || len(p) > 512 || len(p)%2 != 0 {
		return false
	}
	return C.dvs_ring_push(&n.p.ring, (*C.int16_t)(unsafe.Pointer(&p[0])), C.uint(len(p)/2)) != 0
}

// DrainOne is a non-RT single-consumer operation. Decode at exact telemetry
// window boundaries so motion and metrics always refer to the same samples.
func (n *Native) DrainOne(s *Scope) bool {
	if s.rate != n.rate {
		panic("capture and scope sample rates differ")
	}
	pcm := (*C.int16_t)(unsafe.Pointer(&n.samples[0]))
	frames := int(C.get_packet(n.p, pcm, &n.gap))
	if frames == 0 {
		return false
	}
	if n.gap != 0 {
		s.gap()
	}
	drops := uint32(C.dropped(n.p))
	data := n.samples[:2*frames]
	for len(data) > 0 {
		k := min(len(data)/2, s.remaining())
		r := C.decode(n.p, (*C.int16_t)(unsafe.Pointer(&data[0])), C.uint(k))
		s.ingest(data[:2*k], motion{float64(r.position_ms), float64(r.pitch), float64(r.phase_error), r.signal_present != 0, r.abs_locked != 0}, drops)
		data = data[2*k:]
	}
	return true
}
