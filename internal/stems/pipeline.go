package stems

// Engine sends one block and waits for one reply. Relaying that over the
// network put a deck-to-renderer round trip inside every 1024-frame block,
// which held renders below real time. The pipeline answers each block on the
// deck at once with whatever separated frames have already come back (often
// none, which worker.py itself does for its first blocks), while the block
// goes upstream. After done the rest follows in maxBlock pieces, then
// returnFrames=0, as the worker's own drain does.
//
// Replies are planar (each return channel's frames in turn), so frames are
// queued per plane and every reply to Engine is reassembled plane by plane.

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"sync"
)

type pipeline struct {
	mu       sync.Mutex
	out      io.Writer // to Engine
	eng      *Session  // checks what Engine receives
	up, down stream
	maxBlock int
	packed   bool     // replies carry three int16 stems; melody is rebuilt here (assumed until the renderer answers)
	nplanes  int      // numReturnChannels
	planes   [][]byte // queued float32 frames per return channel; the first head bytes of each are already with Engine
	head     int      // bytes of every plane Engine already has (compact drops them)
	rbuf     []byte   // the reply being assembled, reused
	input    [][]byte // with packed: Engine's float32 frames per channel not yet matched
	cur, in  []byte   // the renderer reply, Engine block being received
	want     int      // its payload size
	inWant   int
	inGot    int
	upOut    []byte // bytes for the renderer from the current read
	started  bool
	done     bool
	blocks   int  // blocks sent upstream
	owed     int  // replies due before the renderer said how wide they are
	replies  int  // renderer replies seen after started
	final    bool // the renderer's own final reply came
	ended    bool // Engine has its final reply (endedCh is closed)
	endedCh  chan struct{}
	err      error
	aac      *aacLink // #197: Engine's stems are held while the hook's check window is prepared (aac.go)
	hold     bool
}

func newPipeline(out io.Writer) *pipeline {
	p := &pipeline{out: out, eng: &Session{}, packed: true, endedCh: make(chan struct{})}
	p.down.keep, p.up.keep = true, true
	p.down.data = func(b []byte) {
		if len(p.cur) == 0 && len(b) == p.want { // the whole reply in one piece: no copy
			p.queue(b)
			p.checkHold(false)
		} else if p.cur = append(p.cur, b...); len(p.cur) == p.want {
			p.queue(p.cur)
			p.checkHold(false)
		}
	}
	p.up.data = func(b []byte) {
		p.inGot += len(b)
		if !p.packed {
			p.upOut = append(p.upOut, b...)
		} else if p.in = append(p.in, b...); len(p.in) == p.inWant && len(p.input) > 0 {
			for c, n := 0, len(p.in)/len(p.input); c < len(p.input); c++ {
				p.input[c] = append(p.input[c], p.in[c*n:(c+1)*n]...)
			}
			at, n := len(p.upOut), len(p.in)/2
			p.upOut = slices.Grow(p.upOut, n)[:at+n]
			packSamples(p.upOut[at:], p.in)
		}
		if p.inWant > 0 && p.inGot == p.inWant {
			p.finishBlock()
		}
	}
	return p
}

// decide records whether the renderer packs. Uploads are packed from the
// start without waiting for its answer (an edge proxy may hold the answer
// until the upload arrives); Engine sends no block before the renderer's
// greeting, so an older renderer is normally known before any block went up.
func (p *pipeline) decide(packed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !packed && p.packed && p.blocks > 0 {
		p.err = fmt.Errorf("stems pipeline: renderer cannot unpack blocks already sent; update enginex-stemsd")
	}
	if p.packed = packed; !packed {
		p.input = nil
	}
}

func (p *pipeline) unpacked() { p.decide(false) }

// compact drops the frames Engine already has from the front of every plane, so a plane's memory is
// reused instead of grown and copied again for every reply.
func (p *pipeline) compact() {
	if p.head == 0 || len(p.planes) == 0 {
		return
	}
	switch n := len(p.planes[0]); {
	case p.head == n:
		for i := range p.planes {
			p.planes[i] = p.planes[i][:0]
		}
		p.head = 0
	case p.head >= n/2:
		for i := range p.planes {
			p.planes[i] = p.planes[i][:copy(p.planes[i], p.planes[i][p.head:])]
		}
		p.head = 0
	}
}

// extend returns b longer by n bytes and the new tail.
func extend(b []byte, n int) ([]byte, []byte) {
	l := len(b)
	b = slices.Grow(b, n)[:l+n]
	return b, b[l:]
}

// queue appends a complete renderer reply to the planes.
func (p *pipeline) queue(data []byte) {
	p.compact()
	if !p.packed {
		n := len(data) / p.nplanes
		for i := range p.planes {
			p.planes[i] = append(p.planes[i], data[i*n:(i+1)*n]...)
		}
		return
	}
	ch := p.nplanes / 4
	n := len(data) / (3 * ch * 2) // frames
	for i := 0; i < 3*ch; i++ {
		var dst []byte
		p.planes[i], dst = extend(p.planes[i], n*4)
		unpackPlane(dst, data[i*n*2:(i+1)*n*2])
	}
	for c := 0; c < ch; c++ {
		var m []byte
		p.planes[3*ch+c], m = extend(p.planes[3*ch+c], n*4)
		at := len(p.planes[c]) - n*4
		x := p.input[c]
		rebuildMelody(m, x[:n*4], p.planes[c][at:], p.planes[ch+c][at:], p.planes[2*ch+c][at:])
		p.input[c] = x[n*4:]
	}
}

// unpackPlane turns packed int16 samples into float32 bytes (dst is twice as long as src). The loops
// below shrink their slices instead of indexing, so the compiler needs no bounds checks: these two
// loops are most of what the deck helper computes.
func unpackPlane(dst, src []byte) {
	le := binary.LittleEndian
	for len(src) >= 2 && len(dst) >= 4 {
		le.PutUint32(dst, math.Float32bits(float32(int16(le.Uint16(src)))/packScale))
		src, dst = src[2:], dst[4:]
	}
}

// rebuildMelody sets dst to Engine's input minus the three stems, sample by sample in float32.
func rebuildMelody(dst, x, a, b, d []byte) {
	le := binary.LittleEndian
	for len(dst) >= 4 && len(x) >= 4 && len(a) >= 4 && len(b) >= 4 && len(d) >= 4 {
		f := math.Float32frombits(le.Uint32(x)) - math.Float32frombits(le.Uint32(a)) -
			math.Float32frombits(le.Uint32(b)) - math.Float32frombits(le.Uint32(d))
		le.PutUint32(dst, math.Float32bits(f))
		dst, x, a, b, d = dst[4:], x[4:], a[4:], b[4:], d[4:]
	}
}

func (p *pipeline) write(b []byte) {
	if p.err == nil {
		p.eng.FeedOut(b)
		if _, e := p.out.Write(b); e != nil {
			p.err = e
		}
	}
}

func (p *pipeline) queued() int {
	if len(p.planes) == 0 {
		return 0
	}
	return (len(p.planes[0]) - p.head) / 4
}

// reply hands Engine up to n queued frames: the header and every plane in one write.
func (p *pipeline) reply(n int) {
	n = min(n, p.queued())
	b := strconv.AppendInt(append(p.rbuf[:0], "returnFrames="...), int64(n), 10)
	b = append(b, '\n', '\n')
	if n > 0 {
		for i := range p.planes {
			b = append(b, p.planes[i][p.head:p.head+n*4]...)
		}
		p.head += n * 4
	}
	p.rbuf = b
	p.write(b)
}

// finishBlock emits or records the single reply owed for a completed Engine block.
func (p *pipeline) finishBlock() {
	if p.nplanes == 0 {
		p.owed++
	} else if p.hold {
		p.reply(0)
	} else {
		p.reply(p.maxBlock)
	}
}

// flush sends every queued frame, in maxBlock pieces.
func (p *pipeline) flush() {
	for !p.hold && p.queued() > 0 {
		p.reply(p.maxBlock)
	}
}

// holdFor starts holding Engine's stems for an Engine-encoder session (#197), before any reply is read.
func (p *pipeline) holdFor(l *aacLink) {
	p.mu.Lock()
	p.aac, p.hold = l, l != nil
	p.mu.Unlock()
}

// checkHold lets Engine's stems go once the link says so; final: the renderer has sent everything.
func (p *pipeline) checkHold(final bool) {
	if p.hold && p.aac.hold(p.planes, p.queued(), int(math.Round(p.eng.SampleRate)), final) {
		p.hold = false
		if p.done && !p.ended {
			p.flush()
			p.end(false)
		}
	}
}

// end gives Engine its final reply once every frame it sent is back with it (#197 round 3), or with the renderer's
// own final reply (final). Engine then finishes at once: a renderer that stalls after its last stems, as an 8 GB
// Mac short of memory did for 32 s on a deck, no longer holds Engine at 97 %. What the renderer sends afterwards
// is still read and checked, only never forwarded.
func (p *pipeline) end(final bool) {
	if p.ended || !p.done || !final && (p.hold || p.owed > 0 || p.nplanes == 0 || p.queued() > 0 || p.eng.FramesOut != p.eng.FramesIn) {
		return
	}
	p.write([]byte("returnFrames=0\n\n"))
	p.ended = true
	close(p.endedCh)
}

// aacArrived re-checks the hold after the link forwarded a renderer packet.
func (p *pipeline) aacArrived() {
	p.mu.Lock()
	p.checkHold(false)
	p.mu.Unlock()
}

// fromEngine takes bytes Engine sends and returns what goes to the renderer:
// the same bytes, or with packing each block's PCM as int16. The result is
// valid until the next call.
func (p *pipeline) fromEngine(b []byte) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.eng.FeedIn(b)
	p.upOut = p.upOut[:0] // reused: the caller copies what it gets before its next call
	e := p.up.feed(b, func(f map[string]string) (int64, error) {
		p.upOut = append(p.upOut, p.up.raw...)
		if p.maxBlock == 0 {
			n, err := strconv.Atoi(f["maxBlockSize"])
			if err != nil || n <= 0 || p.eng.Channels <= 0 {
				return 0, fmt.Errorf("stems pipeline: bad init %v", f)
			}
			p.maxBlock = n
			return 0, nil
		}
		switch f["action"] {
		case "block":
			if p.done {
				return 0, fmt.Errorf("stems protocol: block after done")
			}
			if p.eng.Channels <= 0 {
				return 0, fmt.Errorf("stems pipeline: missing input channels")
			}
			n, err := count(f, "numSamples", int64(p.maxBlock))
			if err != nil {
				return 0, err
			}
			p.started = true
			p.blocks++
			if p.input == nil && p.packed {
				p.input = make([][]byte, p.eng.Channels)
			}
			p.in, p.inGot, p.inWant = p.in[:0], 0, int(n)*p.eng.Channels*4
			if p.inWant == 0 {
				p.finishBlock()
			}
			return int64(p.inWant), nil
		case "done":
			p.done = true
			if p.owed == 0 {
				p.flush()
				p.end(false)
			}
		}
		return 0, nil
	})
	if e == nil {
		e = p.eng.Err()
	}
	return p.upOut, cmpErr(e, p.err)
}

// Write takes the renderer's stream. Headers other than replies (its
// greeting) go to Engine as sent; replies feed the queue.
func (p *pipeline) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e := p.down.feed(b, func(f map[string]string) (int64, error) {
		v, ok := f["returnFrames"]
		if !ok {
			if c, has := f["numReturnChannels"]; has {
				n, err := strconv.Atoi(c)
				if err != nil || n <= 0 || n > 64 || n%4 != 0 || p.eng.Channels <= 0 || n != 4*p.eng.Channels {
					return 0, fmt.Errorf("stems pipeline: bad numReturnChannels %q", c)
				}
				p.write(p.down.raw)
				p.nplanes, p.planes = n, make([][]byte, n)
				for ; p.owed > 0; p.owed-- {
					p.reply(p.maxBlock)
				}
				return 0, nil
			}
			p.write(p.down.raw)
			return 0, nil
		}
		n64, err := count(f, "returnFrames", 1<<20)
		if err != nil || p.nplanes == 0 || !(p.started || p.done) {
			return 0, fmt.Errorf("stems pipeline: unexpected returnFrames %q", v)
		}
		n := int(n64)
		if p.ended && n > 0 {
			return 0, fmt.Errorf("stems pipeline: %d frames returned after every frame was back", n)
		}
		if p.packed && n > 0 && (len(p.input) != p.nplanes/4 || n > len(p.input[0])/4) {
			return 0, fmt.Errorf("stems pipeline: %d frames returned beyond the input", n)
		}
		p.replies++
		if n == 0 && p.done && p.replies > p.blocks {
			p.final = true
		}
		p.want, p.cur = n*p.nplanes*4, p.cur[:0]
		if p.packed {
			p.want = n * p.nplanes * 3 / 4 * 2
		}
		return int64(p.want), nil
	})
	if e == nil && p.final {
		p.checkHold(true) // everything is here: decide now, before the final reply
	}
	if e == nil && p.done && !p.ended {
		p.flush()
		p.end(p.final)
	}
	return len(b), cmpErr(e, p.err)
}

// EngineComplete reports whether Engine has its whole session, whatever the renderer still sends: Engine sent
// done and got every frame back and its final reply.
func (p *pipeline) EngineComplete() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	if !p.ended {
		return fmt.Errorf("stems pipeline: Engine has %d of %d frames", p.eng.FramesOut, p.eng.FramesIn)
	}
	return p.eng.Complete()
}

// Complete reports whether Engine got a whole session.
func (p *pipeline) Complete() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	if (p.started || p.done) && !p.final {
		return fmt.Errorf("stems pipeline: renderer ended before its final reply")
	}
	return p.eng.Complete()
}

func cmpErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// uploader is the upload: Engine's stream as fromEngine rewrites it. Its own goroutine reads
// Engine and answers every block at once, so the feed to Engine never waits for the network or
// for a renderer that is busy; the rewritten bytes wait in a bounded buffer for the HTTP
// transport. When the buffer is full the goroutine waits, so memory stays bounded.
type uploader struct {
	start   sync.Once // the goroutine starts with the first Read: a dial that fails leaves Engine's stdin untouched
	in      io.Reader
	p       *pipeline
	mu      sync.Mutex
	cond    *sync.Cond
	data    []byte // data[r:w] is waiting for the transport
	r, w    int
	limit   int
	err     error // how the stream ended, once the buffer has drained
	stopped bool
}

func newUploader(in io.Reader, p *pipeline, limit int) *uploader {
	u := &uploader{in: in, p: p, limit: limit}
	u.cond = sync.NewCond(&u.mu)
	return u
}

func (u *uploader) pump(in io.Reader, p *pipeline) {
	buf := make([]byte, 64<<10)
	for {
		n, e := in.Read(buf)
		if n > 0 {
			up, err := p.fromEngine(buf[:n])
			if err != nil {
				u.finish(err, true)
				return
			}
			if !u.push(up) {
				return
			}
		}
		if e != nil {
			u.finish(e, false)
			return
		}
	}
}

// push queues b, waiting while the buffer is full. It reports false once the upload is stopped.
func (u *uploader) push(b []byte) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	for u.w-u.r >= u.limit && !u.stopped {
		u.cond.Wait()
	}
	if u.stopped {
		return false
	}
	if u.w+len(b) > len(u.data) {
		if u.r > 0 { // reuse the space the transport has already taken
			u.w = copy(u.data, u.data[u.r:u.w])
			u.r = 0
		}
		if u.w+len(b) > len(u.data) {
			u.data = append(u.data[:u.w], make([]byte, max(u.w+len(b), 2*len(u.data))-u.w)...)
		}
	}
	u.w += copy(u.data[u.w:], b)
	u.cond.Broadcast()
	return true
}

// finish ends the stream with err; drop discards what the transport has not taken yet.
func (u *uploader) finish(err error, drop bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.err == nil {
		u.err = err
	}
	if drop {
		u.r, u.w = 0, 0
	}
	u.cond.Broadcast()
}

func (u *uploader) Read(b []byte) (int, error) {
	u.start.Do(func() { go u.pump(u.in, u.p) })
	u.mu.Lock()
	defer u.mu.Unlock()
	for u.r == u.w && u.err == nil && !u.stopped {
		u.cond.Wait()
	}
	if u.r < u.w {
		n := copy(b, u.data[u.r:u.w])
		if u.r += n; u.r == u.w {
			u.r, u.w = 0, 0
		}
		u.cond.Broadcast()
		return n, nil
	}
	if u.err != nil {
		return 0, u.err
	}
	return 0, io.ErrClosedPipe
}

// failure is how Engine's side of the upload ended when that was not Engine's end of stream.
func (u *uploader) failure() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.err != nil && u.err != io.EOF {
		return u.err
	}
	return nil
}

// stop ends the upload: a blocked Read returns and the goroutine stops queueing.
func (u *uploader) stop() {
	u.mu.Lock()
	u.stopped = true
	u.cond.Broadcast()
	u.mu.Unlock()
}
