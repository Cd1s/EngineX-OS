package prolink

import (
	"net"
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
