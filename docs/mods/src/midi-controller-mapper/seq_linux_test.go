//go:build linux

package midimapper

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestSequencerUAPILayout(t *testing.T) {
	// asequencer.h: client_info has no native long/pointer; port_info.kernel
	// follows write_use at byte 96. Both ABIs put event.data at byte 16.
	wantPort, wantFlags := uintptr(164), uintptr(100)
	switch runtime.GOARCH {
	case "amd64", "arm64":
		wantPort, wantFlags = 168, 104
	case "arm", "386":
	default:
		t.Skip("UAPI expectations are for the supported little-endian architectures")
	}
	for _, tc := range []struct {
		name      string
		got, want uintptr
	}{
		{"addr size", unsafe.Sizeof(seqAddr{}), 2},
		{"client_info size", unsafe.Sizeof(seqClientInfo{}), 188},
		{"client name", unsafe.Offsetof(seqClientInfo{}.Name), 8},
		{"client card", unsafe.Offsetof(seqClientInfo{}.Card), 124},
		{"client reserved", unsafe.Offsetof(seqClientInfo{}.Reserved), 132},
		{"port_info size", unsafe.Sizeof(seqPortInfo{}), wantPort},
		{"port capability", unsafe.Offsetof(seqPortInfo{}.Capability), 68},
		{"port kernel", unsafe.Offsetof(seqPortInfo{}.Kernel), 96},
		{"port flags", unsafe.Offsetof(seqPortInfo{}.Flags), wantFlags},
		{"subscription size", unsafe.Sizeof(seqSubscription{}), 80},
		{"event size", unsafe.Sizeof(seqEvent{}), 28},
		{"event source", unsafe.Offsetof(seqEvent{}.Source), 12},
		{"event data", unsafe.Offsetof(seqEvent{}.Data), 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("%s: got %d, want %d on %s", tc.name, tc.got, tc.want, runtime.GOARCH)
			}
		})
	}
	createPort := uintptr(0xc0a45320)
	if wantPort == 168 {
		createPort = 0xc0a85320
	}
	for _, tc := range []struct {
		name      string
		got, want uintptr
	}{
		{"CLIENT_ID", ioctlClientID, 0x80045301},
		{"GET_CLIENT_INFO", ioctlGetClientInfo, 0xc0bc5310},
		{"SET_CLIENT_INFO", ioctlSetClientInfo, 0x40bc5311},
		{"CREATE_PORT", ioctlCreatePort, createPort},
		{"SUBSCRIBE_PORT", ioctlSubscribePort, 0x40505330},
		{"UNSUBSCRIBE_PORT", ioctlUnsubscribePort, 0x40505331},
		{"QUERY_NEXT_CLIENT", ioctlQueryNextClient, 0xc0bc5351},
		{"QUERY_NEXT_PORT", ioctlQueryNextPort, (createPort &^ 0xff) | 0x52},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %#x, want %#x", tc.got, tc.want)
			}
		})
	}
}

func makeInput(eventType uint8, channel, param, value int) inputEvent {
	return inputEvent{Event: seqEvent{Type: eventType, Data: [3]uint32{uint32(channel), uint32(param), uint32(value)}}}
}
func makeNote(eventType uint8, channel, note, velocity int) inputEvent {
	var b [4]byte
	b[0], b[1], b[2] = byte(channel), byte(note), byte(velocity)
	return inputEvent{Event: seqEvent{Type: eventType, Data: [3]uint32{binary.NativeEndian.Uint32(b[:])}}}
}
func encodeEvent(e inputEvent) []byte {
	raw := make([]byte, 28+len(e.Payload))
	event := e.Event
	raw[0], raw[1], raw[2], raw[3] = event.Type, event.Flags, event.Tag, event.Queue
	raw[12], raw[13], raw[14], raw[15] = event.Source.Client, event.Source.Port, event.Dest.Client, event.Dest.Port
	for i, v := range event.Data {
		binary.NativeEndian.PutUint32(raw[16+i*4:], v)
	}
	copy(raw[28:], e.Payload)
	return raw
}
func TestDecodeALSAEvents(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event inputEvent
		want  []int
	}{
		{"note on", makeNote(6, 2, 32, 127), []int{0x92, 32, 127}},
		{"note off", makeNote(7, 3, 1, 64), []int{0x83, 1, 64}},
		{"poly pressure", makeNote(8, 4, 10, 50), []int{0xa4, 10, 50}},
		{"controller", makeInput(10, 1, 29, 64), []int{0xb1, 29, 64}},
		{"program", makeInput(11, 5, 0, 20), []int{0xc5, 20}},
		{"pressure", makeInput(12, 6, 0, 21), []int{0xd6, 21}},
		{"pitch min", makeInput(13, 0, 0, -8192), []int{0xe0, 0, 0}},
		{"pitch center", makeInput(13, 0, 0, 0), []int{0xe0, 0, 64}},
		{"pitch max", makeInput(13, 15, 0, 8191), []int{0xef, 127, 127}},
		{"14 bit controller", makeInput(14, 1, 3, 8193), []int{0xb1, 3, 64, 0xb1, 35, 1}},
		{"7 bit controller", makeInput(14, 1, 40, 65), []int{0xb1, 40, 65}},
		{"NRPN", makeInput(15, 1, 130, 259), []int{0xb1, 99, 1, 0xb1, 98, 2, 0xb1, 6, 2, 0xb1, 38, 3}},
		{"RPN", makeInput(16, 1, 130, 259), []int{0xb1, 101, 1, 0xb1, 100, 2, 0xb1, 6, 2, 0xb1, 38, 3}},
		{"song position", makeInput(20, 0, 0, 129), []int{0xf2, 1, 1}},
		{"song select", makeInput(21, 0, 0, 20), []int{0xf3, 20}},
		{"qframe", makeInput(22, 0, 0, 21), []int{0xf1, 21}},
		{"start", makeInput(30, 0, 0, 0), []int{0xfa}},
		{"continue", makeInput(31, 0, 0, 0), []int{0xfb}},
		{"stop", makeInput(32, 0, 0, 0), []int{0xfc}},
		{"clock", makeInput(36, 0, 0, 0), []int{0xf8}},
		{"tune", makeInput(40, 0, 0, 0), []int{0xf6}},
		{"reset", makeInput(41, 0, 0, 0), []int{0xff}},
		{"sensing", makeInput(42, 0, 0, 0), []int{0xfe}},
		{"unknown", makeInput(255, 0, 0, 0), nil},
		{"sysex", inputEvent{Event: seqEvent{Type: 130}, Payload: []byte{0xf0, 1, 2, 0xf7}}, []int{0xf0, 1, 2, 0xf7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := decodeSeqMIDI(tc.event); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// encodeKernelEvent encodes one event exactly as snd_seq_read writes it:
// a 28-byte header, then for VARIABLE events the payload zero-padded to a
// multiple of 28 (snd_seq_expand_var_event with size_aligned=28).
func encodeKernelEvent(e inputEvent) []byte {
	size := len(e.Payload)
	padded := (size + 27) / 28 * 28
	raw := make([]byte, 28+padded)
	event := e.Event
	if event.Flags&0x0c == 0x04 {
		event.Data[0] = uint32(size)
	}
	raw[0], raw[1], raw[2], raw[3] = event.Type, event.Flags, event.Tag, event.Queue
	raw[12], raw[13], raw[14], raw[15] = event.Source.Client, event.Source.Port, event.Dest.Client, event.Dest.Port
	for i, v := range event.Data {
		binary.NativeEndian.PutUint32(raw[16+i*4:], v)
	}
	copy(raw[28:], e.Payload)
	return raw
}

func TestSequencerReadFraming(t *testing.T) {
	note := makeNote(6, 0, 60, 100)
	note.Event.Source = seqAddr{20, 0}

	// 1. Single fixed event.
	events, consumed := parseSeqEvents(encodeKernelEvent(note))
	if len(events) != 1 || consumed != 28 || events[0].Event.Source != (seqAddr{20, 0}) {
		t.Fatalf("single fixed: %d events, consumed %d", len(events), consumed)
	}

	// 2. Several consecutive fixed events.
	buf := append(encodeKernelEvent(note), encodeKernelEvent(makeNote(7, 0, 60, 0))...)
	buf = append(buf, encodeKernelEvent(makeInput(10, 0, 29, 64))...)
	events, consumed = parseSeqEvents(buf)
	if len(events) != 3 || consumed != len(buf) {
		t.Fatalf("three fixed: %d events, consumed %d of %d", len(events), consumed, len(buf))
	}

	// 3. Variable event with payload: the kernel pads 5 bytes to 28.
	sysex := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: []byte{0xf0, 1, 2, 3, 0xf7}}
	enc := encodeKernelEvent(sysex)
	if len(enc) != 56 {
		t.Fatalf("sysex encoding: %d bytes, want 56", len(enc))
	}
	events, consumed = parseSeqEvents(enc)
	if len(events) != 1 || consumed != 56 || !reflect.DeepEqual(events[0].Payload, sysex.Payload) {
		t.Fatalf("sysex: %d events, consumed %d, payload %v", len(events), consumed, events[0].Payload)
	}

	// 4. VARUSR event: bare 28-byte header, no payload in the stream.
	varusr := inputEvent{Event: seqEvent{Type: 135, Flags: 8, Data: [3]uint32{99}}}
	events, consumed = parseSeqEvents(encodeKernelEvent(varusr))
	if len(events) != 1 || consumed != 28 || len(events[0].Payload) != 0 {
		t.Fatalf("varusr: %d events, consumed %d, payload %v", len(events), consumed, events[0].Payload)
	}

	// 5. Numark regression: a 6-byte variable payload leaves exactly 22
	// padding bytes. The old parser consumed 28+6 and died with "short ALSA
	// sequencer event (22 bytes)"; the kernel-aware parser consumes 56.
	tail := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: []byte{0xf0, 1, 2, 3, 4, 5}}
	buf = append(encodeKernelEvent(tail), encodeKernelEvent(note)...)
	events, consumed = parseSeqEvents(buf)
	if len(events) != 2 || consumed != len(buf) {
		t.Fatalf("22-byte padding regression: %d events, consumed %d of %d", len(events), consumed, len(buf))
	}

	// 6. Incomplete trailing header is buffered, not an error.
	buf = append(encodeKernelEvent(note), 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	events, consumed = parseSeqEvents(buf)
	if len(events) != 1 || consumed != 28 {
		t.Fatalf("incomplete header: %d events, consumed %d", len(events), consumed)
	}

	// 7. Incomplete variable payload is buffered, not an error.
	big := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: make([]byte, 100)}
	events, consumed = parseSeqEvents(encodeKernelEvent(big)[:100])
	if len(events) != 0 || consumed != 0 {
		t.Fatalf("incomplete payload: %d events, consumed %d", len(events), consumed)
	}

	// 8. Several events with payloads, then a fixed one.
	s1 := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: []byte{0xf0, 0xf7}}
	s2 := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: []byte{0xf0, 1, 2, 0xf7}}
	buf = append(append(encodeKernelEvent(s1), encodeKernelEvent(s2)...), encodeKernelEvent(note)...)
	events, consumed = parseSeqEvents(buf)
	if len(events) != 3 || consumed != len(buf) {
		t.Fatalf("multi payload: %d events, consumed %d of %d", len(events), consumed, len(buf))
	}

	// 9. Other flag bits (timestamped) do not affect framing.
	timestamped := makeNote(6, 0, 60, 100)
	timestamped.Event.Flags = 0x02
	events, consumed = parseSeqEvents(encodeKernelEvent(timestamped))
	if len(events) != 1 || consumed != 28 {
		t.Fatalf("timestamped: %d events, consumed %d", len(events), consumed)
	}

	// 10. Empty buffer and boundary sizes.
	if events, consumed := parseSeqEvents(nil); len(events) != 0 || consumed != 0 {
		t.Fatal("empty buffer")
	}
	if events, consumed := parseSeqEvents(make([]byte, 27)); len(events) != 0 || consumed != 0 {
		t.Fatalf("27 bytes: %d events, consumed %d", len(events), consumed)
	}
	if events, consumed := parseSeqEvents(encodeKernelEvent(note)); len(events) != 1 || consumed != 28 {
		t.Fatalf("28 bytes: %d events, consumed %d", len(events), consumed)
	}

	// 11. A payload size that can never fit is buffered, never a panic.
	// Built by hand: encodeKernelEvent would overwrite Data[0] with the real
	// payload length.
	corrupt := make([]byte, 28+4)
	corrupt[0] = 130    // SNDRV_SEQ_EVENT_SYSEX
	corrupt[1] = 0x04   // SNDRV_SEQ_EVENT_LENGTH_VARIABLE
	binary.NativeEndian.PutUint32(corrupt[16:], 0xFFFFFFFF)
	copy(corrupt[28:], []byte{1, 2, 3, 4})
	if events, consumed := parseSeqEvents(corrupt); len(events) != 0 || consumed != 0 {
		t.Fatalf("corrupt size: %d events, consumed %d", len(events), consumed)
	}

	if cString([]byte(" Port \x00garbage")) != "Port" || cString([]byte{'a', 0xff}) != "a\ufffd" {
		t.Fatal("C name decoding")
	}
}

func FuzzParseSeqEvents(f *testing.F) {
	note := makeNote(6, 0, 60, 100)
	f.Add(encodeKernelEvent(note))
	sysex := inputEvent{Event: seqEvent{Type: 130, Flags: 4}, Payload: []byte{0xf0, 1, 2, 3, 0xf7}}
	f.Add(encodeKernelEvent(sysex))
	f.Add([]byte{})
	f.Add(make([]byte, 27))
	f.Fuzz(func(t *testing.T, data []byte) {
		events, consumed := parseSeqEvents(data)
		if consumed > len(data) || consumed < 0 {
			t.Fatalf("consumed %d out of %d", consumed, len(data))
		}
		// The consumed prefix must re-parse to the same events and consume
		// everything it was given.
		events2, consumed2 := parseSeqEvents(data[:consumed])
		if consumed2 != consumed || len(events2) != len(events) {
			t.Fatalf("prefix re-parse mismatch: %d/%d vs %d/%d", consumed2, consumed, len(events2), len(events))
		}
		for _, e := range events {
			if e.Event.Flags&0x0c == 0x04 && uint64(len(e.Payload)) > uint64(e.Event.Data[0]) {
				t.Fatal("payload larger than declared size")
			}
		}
	})
}

func TestDeviceSelection(t *testing.T) {
	for _, tc := range []struct {
		name     string
		device   midiDevice
		selected string
		want     bool
	}{
		{"unmatched", midiDevice{ID: "128:0", Client: 128, ClientName: "SandboxTwist", Label: "SandboxTwist [128:0]"}, "auto", false},
		{"name pattern", midiDevice{ID: "20:0", Client: 20, ClientName: "PIONEER CDJ-400", Label: "CDJ [20:0]"}, "auto", true},
		{"port pattern", midiDevice{ID: "20:0", Client: 20, ClientName: "USB MIDI", PortName: "CDJ-400 Port", Label: "USB [20:0]"}, "auto", true},
		{"usb", midiDevice{ID: "24:0", Client: 24, ClientName: "Generic", USBID: " 08E4:0143 ", Label: "Generic [24:0]"}, "auto", true},
		{"explicit port", midiDevice{ID: "128:0", Client: 128, ClientName: "SandboxTwist", Label: "SandboxTwist [128:0]"}, "128:0", true},
		{"explicit name", midiDevice{ID: "128:0", Client: 128, ClientName: "SandboxTwist", Label: "SandboxTwist [128:0]"}, "SandboxTwist", true},
		{"explicit missing", midiDevice{ID: "20:0", Client: 20, ClientName: "CDJ-400", Label: "CDJ [20:0]"}, "99:0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testMapper(t)
			f.enabled = true
			f.selectedDevice = tc.selected
			f.backend.(*fakeSequencer).devices = []midiDevice{tc.device}
			if got := f.tryConnectDeviceLocked(); got != tc.want {
				t.Fatalf("got %v, want %v: %s", got, tc.want, f.matchHint)
			}
			if tc.want && f.connectedClient != tc.device.Client {
				t.Fatal("wrong client")
			}
			if !tc.want && !strings.Contains(f.matchHint, tc.device.Label) {
				t.Fatal(f.matchHint)
			}
		})
	}
}

func TestWorkerReadsMIDIAndAnnounce(t *testing.T) {
	f := testMapper(t)
	f.backend = nil
	fake := &fakeSequencer{events: make(chan []inputEvent, 8), devices: []midiDevice{{ID: "20:0", Client: 20, ClientName: "CDJ-400", Label: "CDJ [20:0]"}}}
	f.openSequencer = func() (sequencer, error) { return fake, nil }
	st := action(t, f, object{"action": "enable"})
	mustBool(t, st["running"], true)
	from := func(client, port uint8, e inputEvent) inputEvent { e.Event.Source = seqAddr{client, port}; return e }
	fake.events <- []inputEvent{from(21, 0, makeNote(6, 0, 1, 127)), from(20, 0, makeNote(6, 0, 0, 127)), from(20, 0, makeNote(6, 0, 1, 127))}
	// The worker's lock synchronizes these observations with transport decoding.
	waitFor := func(check func() bool) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			f.mu.Lock()
			ok := check()
			f.mu.Unlock()
			if ok {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("worker condition timed out")
	}
	waitFor(func() bool { return f.eventCount == 2 })
	b := action(t, f, object{"action": "poll"})
	mustBool(t, values(b)["cueHold"], true)
	if !reflect.DeepEqual(b["actions"], []object{{"action": "toggle_play"}}) {
		t.Fatal(b)
	}
	fake.events <- []inputEvent{from(0, 1, makeInput(61, 99, 0, 0)), from(0, 1, makeInput(64, 20|1<<8, 0, 0))}
	fake.events <- []inputEvent{from(20, 0, makeNote(6, 0, 0, 127))}
	waitFor(func() bool { return f.eventCount == 3 })
	fake.events <- []inputEvent{from(0, 1, makeInput(64, 20, 0, 0))}
	waitFor(func() bool { return !f.enabled })
	flush := action(t, f, object{"action": "poll"})
	mustBool(t, values(flush)["cueHold"], false)
	mustBool(t, values(flush)["jogTouch"], false)
	if len(flush["actions"].([]object)) != 0 {
		t.Fatal("unplug dispatched stale action")
	}
	f.Close()
	f.Close() // Idempotent shutdown and no dangling worker.
	if _, err := f.Status(); err != nil {
		t.Fatal(fmt.Sprint(err))
	}
}
