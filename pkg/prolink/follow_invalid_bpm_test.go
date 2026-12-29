package prolink

import (
	"encoding/binary"
	"net"
	"testing"
	"time"
)

// A beat packet with a valid bar position may still say that its BPM is
// unknown. It cannot be the source of a tempo command until a real tempo
// arrives. Drive this through the wire parser and the exporter, not just
// through the leadLine helper.
func TestBesideDoesNotFollowUnknownMasterBPM(t *testing.T) {
	for _, c := range []struct {
		name  string
		bpm   uint16
		pitch uint32
	}{
		{"zero", 0, 0x100000},
		{"sentinel", 0xffff, 0x100000},
		{"zero-effective-tempo", 12800, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &exportRun{player: 3, players: []byte{3}, yielded: true}
			e := &Exporter{run: r}
			remote := &exportRun{name: "CDJ-3000", player: 1, players: []byte{1}}
			ip := net.IPv4(169, 254, 1, 1)
			now := time.Now()
			r.deck = ExportDeck{Playing: true, Master: true, BPM: 124, Beat: 1.5, At: now}
			r.heardLocked(ip, peerStatus(1, "CDJ-3000", 0xe4, 0, 0xff, 1))
			if _, ok := e.Beside(now); ok {
				t.Fatal("MASTER without any beat must not produce a tempo")
			}
			receive := func(raw uint16, pitch uint32) {
				t.Helper()
				packet := remote.beatPacketOf(1, ExportDeck{BPM: 128}, 0, [6]float64{}, 0)
				binary.BigEndian.PutUint16(packet[0x5a:], raw)
				binary.BigEndian.PutUint32(packet[0x54:], pitch)
				d, err := ParsePacket(packet, 50001, ip)
				if err != nil {
					t.Fatal(err)
				}
				d.LastSeen = now
				r.leadHeard(d)
			}
			receive(c.bpm, c.pitch)
			if s, ok := e.Beside(now); ok {
				var f Follower
				pitch, jump := f.Step(now, s, true, false)
				t.Fatalf("unknown CDJ BPM produced follow order: BPM=%v pitch=%v jump=%v", s.BPM, pitch, jump)
			}
			receive(12800, 0x100000)
			if s, ok := e.Beside(now); !ok || s.BPM != 128 || s.BeatKnown {
				t.Fatalf("first valid tempo must restore tempo-only following: %+v, ok=%v", s, ok)
			}
			// One missing BPM packet must not erase an already valid tempo.
			receive(c.bpm, c.pitch)
			if s, ok := e.Beside(now); !ok || s.BPM != 128 {
				t.Fatalf("sporadic unknown BPM lost valid tempo: %+v, ok=%v", s, ok)
			}
		})
	}
}
