package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/installer/proto/azupdate"
	"github.com/Cd1s/EngineX-OS/internal/installer/usb"
)

// testUSB exchanges real protocol packets with the production clients.
type testUSB struct {
	info        usb.DeviceInfo
	dir, img    string
	responses   [][]byte
	payload     bytes.Buffer
	remaining   int64
	seq         uint32
	status      uint16
	calls       int
	opens       int
	closes      int
	polls       int
	appearAfter int
	openErr     error
	enumerate   func() []usb.DeviceInfo
	beforeFlash func(context.Context) error
}

func usbInfo(vid, pid uint16, product string, az bool) usb.DeviceInfo {
	it := usb.Interface{Class: 0xff, Subclass: 0x42, Protocol: 3,
		Endpoints: []usb.Endpoint{{Address: 0x81, Attributes: 2, MaxPacketSize: 512}, {Address: 1, Attributes: 2, MaxPacketSize: 512}}}
	if az {
		it.Subclass, it.Protocol = 0x61, 0x7a
	}
	return usb.DeviceInfo{ID: "fixture-device", VID: vid, PID: pid, Product: product, Interfaces: []usb.Interface{it}}
}

func (d *testUSB) Enumerate(context.Context) ([]usb.DeviceInfo, error) {
	d.polls++
	if d.enumerate != nil {
		return d.enumerate(), nil
	}
	if d.info.ID == "" || d.polls < d.appearAfter {
		return nil, nil
	}
	return []usb.DeviceInfo{d.info}, nil
}

func (d *testUSB) Open(_ context.Context, id usb.DeviceID, _, _ uint8) (usb.Device, error) {
	d.opens++
	if id != d.info.ID {
		return nil, errors.New("opened the wrong USB attachment")
	}
	if d.openErr != nil {
		return nil, d.openErr
	}
	return d, nil
}

func (d *testUSB) Info() usb.DeviceInfo                   { return d.info }
func (d *testUSB) Close() error                           { d.closes++; return nil }
func (d *testUSB) ClearHalt(context.Context, uint8) error { return nil }
func (d *testUSB) Control(context.Context, uint8, uint8, uint16, uint16, []byte) (int, error) {
	return 0, errors.New("unexpected control transfer")
}

func (d *testUSB) ReadBulk(ctx context.Context, _ uint8, b []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(d.responses) == 0 {
		return 0, errors.New("unexpected protocol read")
	}
	response := d.responses[0]
	d.responses = d.responses[1:]
	return copy(b, response), nil
}

func (d *testUSB) WriteBulk(ctx context.Context, _ uint8, b []byte) (int, error) {
	if d.info.VID == 0x1cc5 || (d.info.VID == 0x15e4 && d.info.PID == 0xd014) {
		if d.remaining > 0 {
			d.payload.Write(b)
			d.remaining -= int64(len(b))
		} else if len(b) == 0 {
			d.calls++
			if err := os.WriteFile(d.img, d.payload.Bytes(), 0o600); err != nil {
				return 0, err
			}
			d.azReply(azupdate.StatusWritten)
		} else {
			d.seq = binary.LittleEndian.Uint32(b[16:20])
			d.remaining = int64(binary.LittleEndian.Uint64(b[8:16]))
			status := d.status
			if status == 0 {
				status = azupdate.StatusReady
			}
			d.azReply(status)
		}
		return len(b), nil
	}
	if d.remaining > 0 {
		d.payload.Write(b)
		d.remaining -= int64(len(b))
		if d.remaining == 0 {
			d.responses = append(d.responses, []byte("OKAY"))
		}
		return len(b), nil
	}
	command := string(b)
	call := strings.Replace(command, ":", " ", 1)
	if strings.HasPrefix(command, "flash:") {
		call += " native-image"
	}
	f, err := os.OpenFile(filepath.Join(d.dir, "calls.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(f, call)
	f.Close()
	reply := "OKAY"
	switch {
	case command == "getvar:product":
		product, _ := os.ReadFile(filepath.Join(d.dir, "product"))
		if len(product) == 0 {
			reply = "FAILVariable not implemented"
		} else {
			reply += string(product)
		}
	case command == "getvar:partition-size:data":
		if fileExists(filepath.Join(d.dir, "nodata")) {
			reply = "FAILGetVar Variable Not found"
		} else {
			reply += "0x4000000"
		}
	case command == "getvar:partition-size:userdata":
		reply += "0x4000000"
	case command == "getvar:partition-type:data":
		if fileExists(filepath.Join(d.dir, "rawdata")) {
			reply += "raw"
		} else {
			reply += "ext4"
		}
	case command == "getvar:max-download-size":
		reply += "0x20000000"
	case strings.HasPrefix(command, "download:"):
		d.remaining, _ = strconv.ParseInt(strings.TrimPrefix(command, "download:"), 16, 64)
		d.payload.Reset()
		reply = fmt.Sprintf("DATA%08x", d.remaining)
	case strings.HasPrefix(command, "flash:"):
		if d.beforeFlash != nil {
			if err := d.beforeFlash(ctx); err != nil {
				return 0, err
			}
		}
		if err := os.WriteFile(filepath.Join(d.dir, "flashed-"+strings.TrimPrefix(command, "flash:")+".img"), d.payload.Bytes(), 0o600); err != nil {
			return 0, err
		}
	}
	d.responses = append(d.responses, []byte(reply))
	return len(b), nil
}

func (d *testUSB) azReply(status uint16) {
	b := make([]byte, azupdate.ReplySize)
	copy(b, azupdate.ReplyMagic)
	binary.LittleEndian.PutUint32(b[4:8], azupdate.CmdWritePart)
	binary.LittleEndian.PutUint32(b[16:20], d.seq)
	binary.LittleEndian.PutUint16(b[20:22], status)
	binary.LittleEndian.PutUint16(b[22:24], uint16(len(b)))
	d.responses = append(d.responses, b)
}

type fbShim struct {
	Bin *testUSB
	Dir string
}

func newFastboot(t *testing.T, product string, hasData bool) fbShim {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "product"), []byte(product), 0o600)
	if !hasData {
		os.WriteFile(filepath.Join(dir, "nodata"), nil, 0o600)
	}
	return fbShim{Bin: &testUSB{info: usbInfo(0x18d1, 0x4ee0, product, false), dir: dir}, Dir: dir}
}

func (f fbShim) Calls() []string {
	b, _ := os.ReadFile(filepath.Join(f.Dir, "calls.log"))
	return strings.FieldsFunc(strings.TrimSpace(string(b)), func(r rune) bool { return r == '\n' })
}

func (f fbShim) Flashed() []string {
	var out []string
	for _, call := range f.Calls() {
		if strings.HasPrefix(call, "flash ") {
			out = append(out, call)
		}
	}
	return out
}

func TestNativeUSBSelection(t *testing.T) {
	saved := goos
	goos = "linux"
	t.Cleanup(func() { goos = saved })
	deck := usbInfo(0x18d1, 0x4ee0, "SC LIVE 4", false)
	normal := usbInfo(0x15e4, 0xd012, "SC LIVE 4", false)
	normal.Interfaces[0].Class = 1
	for _, tc := range []struct {
		name      string
		devices   []usb.DeviceInfo
		ambiguous bool
	}{
		{"none", nil, false},
		{"normal-mode", []usb.DeviceInfo{normal}, false},
		{"rockchip-loader", []usb.DeviceInfo{usbInfo(0x2207, 0x320a, "Rockchip", false)}, false},
		{"two-decks", []usb.DeviceInfo{deck, deck}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &testUSB{enumerate: func() []usb.DeviceInfo { return tc.devices }}
			o := testOpts(t)
			o.USB = d
			o.defaults()
			found, err := tryUSB(ctxT(t), o, "")
			if found != tc.ambiguous || (err != nil) != tc.ambiguous || d.opens != 0 {
				t.Fatalf("found=%t err=%v opens=%d", found, err, d.opens)
			}
		})
	}
}

func TestWindowsLoaderSetupDoesNotFlash(t *testing.T) {
	saved := goos
	goos = "windows"
	t.Cleanup(func() { goos = saved })
	for _, pid := range []uint16{0x320a, 0x350b} {
		d := &testUSB{info: usbInfo(0x2207, pid, "Rockchip", false), dir: t.TempDir()}
		o := testOpts(t)
		o.USB = d
		o.defaults()
		found, err := tryUSB(ctxT(t), o, "")
		if !found || err == nil || !strings.Contains(err.Error(), "writes remain disabled") || d.opens != 1 || d.closes != 1 {
			t.Fatalf("loader %04x: found=%t err=%v opens=%d closes=%d", pid, found, err, d.opens, d.closes)
		}
		if _, err := os.Stat(filepath.Join(d.dir, "calls.log")); !os.IsNotExist(err) {
			t.Fatal("sent a protocol command to the loader")
		}
	}
}

func TestNativeUSBRefusesLANBoardMismatch(t *testing.T) {
	bundle := buildBundle(t, "SCLIVE4", "5.3.0.5")
	fb := newFastboot(t, "jp21", true)
	o := testOpts(t)
	o.USB, o.Bundle = fb.Bin, bundle.Path
	o.defaults()
	found, err := tryUSB(ctxT(t), o, "jp20")
	if !found || err == nil || !strings.Contains(err.Error(), "LAN board and selected USB deck disagree") {
		t.Fatalf("found=%t err=%v", found, err)
	}
	if flashed := fb.Flashed(); len(flashed) != 0 {
		t.Fatalf("flashed despite LAN/USB mismatch: %v", flashed)
	}
}

func TestWindowsNativeDriverHint(t *testing.T) {
	oldOS := goos
	goos = "windows"
	t.Cleanup(func() { goos = oldOS })
	o := testOpts(t)
	o.ListUSB = func(context.Context) string {
		return usbLine(usbInfo(0x15e4, 0x303f, "Numark MIXSTREAM PRO PLUS", false))
	}
	o.defaults()
	diagnoseUSB(ctxT(t), o)
	out := o.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "WinUSB") || !strings.Contains(out, "Firmware Update Mode") {
		t.Fatal(out)
	}
	for _, obsolete := range []string{"WSL", "Zadig", "Android Bootloader"} {
		if strings.Contains(out, obsolete) {
			t.Errorf("obsolete native instruction %s: %s", obsolete, out)
		}
	}
}

type observingReader struct {
	text  string
	read  int
	onGet func()
}

func (r *observingReader) Read(p []byte) (int, error) {
	if r.onGet != nil {
		r.onGet()
		r.onGet = nil
	}
	if r.read >= len(r.text) {
		return 0, io.EOF
	}
	n := copy(p, r.text[r.read:])
	r.read += n
	return n, nil
}

type azFaultUSB struct {
	*testUSB
	failAttempts int
	dropAfter    int64
	written      int64
	seqs         []uint32
	dropNext     bool
	openErrNext  bool
}

func (a *azFaultUSB) Open(ctx context.Context, id usb.DeviceID, num, alt uint8) (usb.Device, error) {
	if a.openErrNext {
		a.openErrNext = false
		return nil, &usb.Error{Op: "open", Kind: usb.Disconnected, Err: errors.New("attachment disappeared")}
	}
	if _, err := a.testUSB.Open(ctx, id, num, alt); err != nil {
		return nil, err
	}
	a.payload.Reset()
	a.remaining = 0
	a.written = 0
	a.responses = nil
	if a.opens > 1 && a.opens <= a.failAttempts+1 {
		// Stale watchdog reply from the interrupted previous attempt still sitting in bulk IN.
		b := make([]byte, azupdate.ReplySize)
		copy(b, azupdate.ReplyMagic)
		binary.LittleEndian.PutUint32(b[4:8], azupdate.CmdWritePart)
		binary.LittleEndian.PutUint32(b[16:20], a.seqs[len(a.seqs)-1])
		binary.LittleEndian.PutUint16(b[20:22], azupdate.StatusNoEntry)
		binary.LittleEndian.PutUint16(b[22:24], azupdate.ReplySize)
		a.responses = append(a.responses, b)
	}
	a.dropNext = a.opens <= a.failAttempts
	return a, nil
}

func (a *azFaultUSB) WriteBulk(ctx context.Context, ep uint8, b []byte) (int, error) {
	wasHeader := a.remaining == 0 && len(b) > 0
	if wasHeader {
		a.seqs = append(a.seqs, binary.LittleEndian.Uint32(b[16:20]))
	}
	if a.dropNext && a.remaining > 0 && a.written >= a.dropAfter {
		return 0, &usb.Error{Op: "transfer", Kind: usb.Disconnected, MayHaveWritten: true, Err: errors.New("IOKit status 0xe00002eb")}
	}
	n, err := a.testUSB.WriteBulk(ctx, ep, b)
	if !wasHeader && len(b) > 0 {
		a.written += int64(n)
	}
	return n, err
}

func TestAZ04USBDeferredOpenAutoRecoveryAndGuidance(t *testing.T) {
	need(t, "python3", "mke2fs", "debugfs", "e2fsck")
	origSettle, origReconnect := azRetrySettle, azReconnectWait
	azRetrySettle, azReconnectWait = time.Millisecond, 50*time.Millisecond
	t.Cleanup(func() { azRetrySettle, azReconnectWait = origSettle, origReconnect })

	b := buildBundle(t, "SYSTEMONE", "5.3.0.5")

	// 1. Deferred Open + mid-write 0xe00002eb disconnect + stale watchdog AZ0I(Status=3) auto-recovers without re-prompting.
	base := &testUSB{info: usbInfo(0x1cc5, 0x2027, "SYSTEM ONE", true), img: filepath.Join(t.TempDir(), "flashed.img")}
	fault := &azFaultUSB{testUSB: base, failAttempts: 1, dropAfter: 6 << 20}
	o := testOpts(t)
	useRelease(o, releaseServer(t, b, "", nil))
	o.USB = fault
	opensAtPrompt := -1
	o.Yes, o.In = false, &observingReader{
		text: "yes\n5.3.0\n",
		onGet: func() {
			opensAtPrompt = base.opens
		},
	}
	if err := run(ctxT(t), o); err != nil {
		t.Fatalf("expected auto-recovery, got err=%v\n%s", err, o.Out)
	}
	if opensAtPrompt != 0 {
		t.Fatalf("USB interface was opened before confirmation prompt completed (opensAtPrompt=%d)", opensAtPrompt)
	}
	if base.opens != 2 || base.calls != 1 {
		t.Fatalf("opens=%d calls=%d, want 2 opens (1 failed + 1 recovered) and 1 completed write", base.opens, base.calls)
	}
	if len(fault.seqs) != 2 || fault.seqs[0] == fault.seqs[1] {
		t.Fatalf("expected strictly fresh sequence across retry, got %v", fault.seqs)
	}
	if fi, err := os.Stat(base.img); err != nil || fi.Size() != 64<<20 {
		t.Fatalf("recovered image size=%v (%v), want 64 MiB", fi, err)
	}
	sh(t, "e2fsck", "-fn", base.img)

	// 2. Persistent disconnect across all attempts fails with clear cable + Firmware Update Mode guidance.
	baseFail := &testUSB{info: usbInfo(0x1cc5, 0x2027, "SYSTEM ONE", true), img: filepath.Join(t.TempDir(), "never.img")}
	permFault := &azFaultUSB{testUSB: baseFail, failAttempts: 5, dropAfter: 1 << 20}
	o2 := testOpts(t)
	useRelease(o2, releaseServer(t, b, "", nil))
	o2.USB = permFault
	err := run(ctxT(t), o2)
	if err == nil || !strings.Contains(err.Error(), "Firmware Update Mode") || !strings.Contains(err.Error(), "hubs") {
		t.Fatalf("expected actionable guidance in error, got %v", err)
	}
	out := o2.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "data-rated USB cable") || !strings.Contains(out, "Firmware Update Mode") {
		t.Fatalf("expected bilingual recovery guidance in output, got:\n%s", out)
	}
	if baseFail.calls != 0 {
		t.Fatalf("incomplete write should not have committed, calls=%d", baseFail.calls)
	}
}
