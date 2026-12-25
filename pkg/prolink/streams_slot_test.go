package prolink

import (
	"bytes"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

// comingAndGoing is a unit whose only streaming song is there at one question and gone at the next.
type comingAndGoing struct {
	Streams
	mu    sync.Mutex
	lib   *rekordbox.Library
	asked int
	songs map[string]uint32
}

func (c *comingAndGoing) Library() *rekordbox.Library {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.asked++; c.asked%2 == 0 {
		return nil
	}
	return c.lib
}

func (c *comingAndGoing) SongOf(file string) uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.songs[file]
}

// The last streaming song can go between two looks at the library, also while a player asks for the card: the export used to end there.
func TestTheCardCanGoWhileAPlayerAsksForIt(t *testing.T) {
	_, link, _ := net.ParseCIDR("127.63.9.0/24")
	r := &exportRun{network: link, player: 4, players: []byte{4}, linkOnly: true, name: "EngineX SC6000", streams: &comingAndGoing{lib: &rekordbox.Library{Tracks: make([]rekordbox.Track, 3)}}}
	var err error
	if r.status, err = net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 63, 9, 11)}); err != nil {
		t.Skip("no loopback network:", err)
	}
	r.wg.Add(1)
	go r.receiveMedia(r.status)
	defer func() { r.status.Close(); r.wg.Wait() }()
	p, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 63, 9, 12)})
	if err != nil {
		t.Skip("no loopback network:", err)
	}
	defer p.Close()
	q := make([]byte, 0x30)
	copy(q, magic)
	q[10], q[0x2b], q[0x2f] = 5, 4, slotSD
	b, told := make([]byte, 512), 0
	for range 6 {
		if _, err := p.WriteToUDP(q, r.status.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		_ = p.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
		if n, _, err := p.ReadFromUDP(b); err == nil && n == 0xc0 && b[0xa7] == 3 {
			told++
		}
	}
	if told != 3 {
		t.Fatalf("the card was there at 3 of 6 questions, and was described at %d", told)
	}
}

// A streamed song that is on a deck before it is in our lists is named as soon as it is there.
func TestAStreamedSongOnADeckIsNamedWhenItIsInTheLists(t *testing.T) {
	s := &comingAndGoing{asked: 0, songs: map[string]uint32{}}
	r := &exportRun{streams: s, done: make(chan struct{})}
	look := func() *exportSong {
		r.mu.Lock()
		defer r.mu.Unlock()
		s.mu.Lock()
		s.asked = 0
		s.mu.Unlock()
		return r.songLocked("/data/Stream/a.mp3")
	}
	if look() != nil {
		t.Fatal("a song that is not there is named")
	}
	s.lib, s.songs["/data/Stream/a.mp3"] = &rekordbox.Library{}, 77
	if got := look(); got == nil || got.id != 77 || got.slot != slotSD {
		t.Fatalf("the song is in the lists now, and the CDJ is not told: %+v", got)
	}
}

// oneSong is a unit with songs that are all here, and whose analysis is still being made.
type oneSong struct {
	Streams
	lib  *rekordbox.Library
	song []byte
}

func (o *oneSong) Library() *rekordbox.Library { return o.lib }
func (o *oneSong) Analysis(_ uint32, wait time.Duration) *rekordbox.Analysis {
	time.Sleep(wait)
	return nil
}
func (o *oneSong) Open(uint32) (StreamAudio, error) { return songBytes{bytes.NewReader(o.song)}, nil }

type songBytes struct{ *bytes.Reader }

func (songBytes) ModTime() time.Time { return time.Unix(1_700_000_000, 0) }
func (s songBytes) ReadAt(p []byte, off int64, _ time.Duration) (int, error) {
	return s.Reader.ReadAt(p, off)
}

// One player looks for the analysis file of a song that is still being analysed, and waits for it. The song that another player reads
// from us meanwhile does not wait with it.
func TestAPlayingSongIsReadWhileAnAnalysisIsMade(t *testing.T) {
	const analysis = "/PIONEER/USBANLZ/P001/00000001/ANLZ0000."
	o := &oneSong{song: bytes.Repeat([]byte("sound "), 20000), lib: &rekordbox.Library{Tracks: []rekordbox.Track{{ID: 1, Title: "One", Path: "/Contents/one.mp3", AnalysisPath: analysis + "DAT"}}}}
	s := &NFSServer{Streams: o}
	if err := s.Listen("127.63.0.41:0"); err != nil {
		t.Skip("no loopback network:", err)
	}
	defer s.Close()
	const host = "127.63.0.41"
	where := func(prog, vers uint32) int {
		return int(nfsAsk(t, host, s.PortmapPort(), rpcPortmap, 2, 3, func(x *xdr) { x.u32(prog).u32(vers).u32(17).u32(0) }).u32())
	}
	mount := nfsAsk(t, host, where(rpcMount, 1), rpcMount, 1, 1, func(x *xdr) { x.opaque(pioneerName("/B/")) })
	if st := mount.u32(); st != 0 {
		t.Fatal("mount:", st)
	}
	files := where(rpcNFS, 2)
	walk := func(names string) (handle []byte, st uint32) {
		handle = bytes.Clone(mount.b[:fhSize])
		for _, name := range strings.Split(names, "/") {
			r := nfsAsk(t, host, files, rpcNFS, 2, 4, func(x *xdr) { x.Write(handle); x.opaque(pioneerName(name)) })
			if st = r.u32(); st != 0 {
				return nil, st
			}
			handle = bytes.Clone(r.b[:fhSize])
		}
		return handle, 0
	}
	song, st := walk("Contents/one.mp3")
	if st != 0 {
		t.Fatal("the song:", st)
	}
	looked := make(chan uint32, 1)
	go func() {
		_, st := walk(strings.TrimPrefix(analysis, "/") + "EXT")
		looked <- st
	}()
	time.Sleep(60 * time.Millisecond) // the other player waits now
	var got []byte
	for longest := time.Duration(0); len(got) < len(o.song); {
		from := time.Now()
		r := nfsAsk(t, host, files, rpcNFS, 2, 6, func(x *xdr) { x.Write(song); x.u32(uint32(len(got))).u32(8 << 10).u32(0) })
		if longest = max(longest, time.Since(from)); longest > streamAnalysisWait/2 {
			t.Fatalf("a piece of the song that plays took %v", longest)
		}
		if st := r.u32(); st != 0 {
			t.Fatal("read:", st)
		}
		for range 17 {
			r.u32()
		}
		got = append(got, r.opaque(64<<10)...)
	}
	if !bytes.Equal(got, o.song) {
		t.Fatal("not the song")
	}
	select {
	case st := <-looked:
		if st != nfsNoEnt {
			t.Fatal("the analysis file that is not there:", st)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the other player waits for ever")
	}
}
