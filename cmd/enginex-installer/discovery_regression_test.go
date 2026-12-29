package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/Cd1s/EngineX-OS/internal/installer/azimg"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/internal/installer/usb"
)

func TestPrimeHubIsNotAnUpdateTarget(t *testing.T) {
	hub := usbInfo(0x15e4, 0xe008, "PRIME 4 Plus Hub", false)
	if isDeckUSB(usbLine(hub)) {
		t.Error("internal hub diagnosed as deck")
	}
	for _, platform := range []string{"darwin", "windows", "linux"} {
		t.Run(platform, func(t *testing.T) {
			old := goos
			goos = platform
			defer func() { goos = old }()
			deck := usbInfo(0x15e4, 0xd007, "PRIME 4 Plus", false)
			deck.Interfaces = append(deck.Interfaces, deck.Interfaces[0])
			d := &testUSB{info: deck, openErr: errors.New("probe only")}
			d.enumerate = func() []usb.DeviceInfo { return []usb.DeviceInfo{hub, hub, deck} }
			o := testOpts(t)
			o.USB = d
			o.defaults()
			_, err := tryUSB(ctxT(t), o, "")
			if d.opens != 1 || !errors.Is(err, d.openErr) {
				t.Fatalf("expected exactly one deck, opens=%d err=%v", d.opens, err)
			}
			d.opens = 0
			deck.Interfaces[1].Number = 1
			_, err = tryUSB(ctxT(t), o, "")
			if err == nil || d.opens != 0 || !strings.Contains(err.Error(), "15e4:d007") || strings.Contains(err.Error(), "e008") {
				t.Fatalf("distinct interfaces: %v", err)
			}
		})
	}
	o := testOpts(t)
	o.ListUSB = func(context.Context) string { return usbLine(hub) + "\n" + usbLine(hub) + "\n15e4:d007 PRIME 4 Plus" }
	diagnoseUSB(ctxT(t), o)
	if out := o.Out.(*bytes.Buffer).String(); strings.Contains(out, "e008") || !strings.Contains(out, "d007") {
		t.Fatal(out)
	}
}

func TestInstallerLANModelEvidence(t *testing.T) {
	for _, models := range []map[string]model{gen1Boards, gen2Boards} {
		for board, m := range models {
			for _, name := range []string{m.Name, m.Prefix, strings.ToUpper(board)} {
				if im, ok := azimg.LookupModel(name); !ok || im.Board != board {
					t.Errorf("image model mismatch for %s", name)
				}
				if got := boardCode(name); got != board {
					t.Errorf("%q => %q want %q", name, got, board)
				}
			}
		}
	}
	for _, bad := range []string{"PRIME 4 Plus Hub", "adapter for PRIME GO", "SC LIVE 4 backup", "PRIME 4 G20"} {
		if _, _, ok := lookupBoard(bad); ok {
			t.Errorf("unsafe fuzzy match %q", bad)
		}
	}
	o := testOpts(t)
	serveHTTP(t, fmt.Sprintf("127.0.0.2:%d", o.UIPort), func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "{\"padding\":%q,\"board\":\"PRIME4PLUS\"}", strings.Repeat("x", 5000))
	})
	serveHTTP(t, fmt.Sprintf("127.0.0.3:%d", o.UIPort), func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "{\"status\":\"printer\"}")
	})
	announceFrom(t, "127.0.0.4", freeUDPFrom(o), airD("Booth", "DISCOVERER_HOWDY_", "Denon DJ PRIME 4 G2", "5.4.0", 1))
	found := map[string]deck{}
	for _, d := range discover(ctxT(t), o) {
		found[d.IP] = d
	}
	if !strings.Contains(found["127.0.0.2"].Name, "PRIME 4+") {
		t.Errorf("lost console model: %+v", found)
	}
	if found["127.0.0.3"].Known {
		t.Error("unrelated JSON server is not a deck")
	}
	if found["127.0.0.4"].Board != "jp24" {
		t.Errorf("marketing name not recognized: %+v", found)
	}
}

func TestDiscoveryRejectsCrossModel(t *testing.T) {
	o := testOpts(t)
	serveHTTP(t, fmt.Sprintf("127.0.0.2:%d", o.UIPort), func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "{\"board\":\"PRIME4PLUS\"}")
	})
	announceFrom(t, "127.0.0.2", freeUDPFrom(o), airD("Booth", "DISCOVERER_HOWDY_", "JC11", "5.4.0", 1))
	if err := run(ctxT(t), o); err == nil || !strings.Contains(err.Error(), "conflicting LAN models") {
		t.Fatal(err)
	}
	fb := newFastboot(t, "jc11", true)
	o.USB = fb.Bin
	if _, err := tryUSBWithHint(ctxT(t), o, "", "jc11s"); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatal(err)
	}
	fb.Bin.info.VID, fb.Bin.info.PID = 0x15e4, 0xd007
	if _, err := tryUSB(ctxT(t), o, ""); err == nil || !strings.Contains(err.Error(), "disagree") {
		t.Fatal(err)
	}
	if len(fb.Flashed()) != 0 {
		t.Fatal("wrote despite conflicting model")
	}
}

func TestCancelDiscovery(t *testing.T) {
	o := testOpts(t)
	o.AirDWait = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := run(ctx, o); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 2*time.Second {
		t.Fatalf("slow cancellation: %v", err)
	}
}

func TestDetectNeverClaimsUSB(t *testing.T) {
	o := testOpts(t)
	o.Detect = true
	o.Subnets = []string{}
	o.AirDWait = 40 * time.Millisecond
	deck := usbInfo(0x15e4, 0xd007, "PRIME 4 Plus", false)
	deck.Serial = "private"
	d := &testUSB{info: deck, enumerate: func() []usb.DeviceInfo { return []usb.DeviceInfo{usbInfo(0x15e4, 0xe008, "Hub", false), deck} }}
	o.USB = d
	if err := run(ctxT(t), o); err != nil {
		t.Fatal(err)
	}
	out := o.Out.(*bytes.Buffer).String()
	if d.opens != 0 || strings.Contains(out, "private") || !strings.Contains(out, "hub (ignored)") || !strings.Contains(out, "15e4:d007 Denon DJ PRIME 4+") {
		t.Fatal(out)
	}
}

func TestDiscoverTargetsHostFlag(t *testing.T) {
	o := testOpts(t)
	o.Host = "not-an-ip"
	if _, err := discoverTargets(ctxT(t), o); err == nil || !strings.Contains(err.Error(), "invalid --host IP") {
		t.Fatalf("expected invalid --host IP error, got %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/enginex/ui" {
			_, _ = w.Write([]byte(`{"Board":"jp07"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}

	o = testOpts(t)
	o.Host = "127.0.0.1"
	o.UIPort = port
	o.Subnets = []string{}
	o.AirDWait = time.Millisecond
	decks, err := discoverTargets(ctxT(t), o)
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) != 1 {
		t.Fatalf("got %d decks, want 1", len(decks))
	}
	if decks[0].IP != "127.0.0.1" || !decks[0].Known || decks[0].UIBoard != "jp07" || decks[0].Name != "Denon DJ SC5000" {
		t.Fatalf("unexpected deck: %+v", decks[0])
	}
}

func TestFirewallHintDarwinLocalNetworkAndHost(t *testing.T) {
	old := goos
	goos = "darwin"
	defer func() { goos = old }()

	o := testOpts(t)
	firewallHint(o)
	out := o.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "Local Network") {
		t.Fatalf("expected Local Network hint on darwin, got:\n%s", out)
	}
	if !strings.Contains(out, "--host") {
		t.Fatalf("expected --host hint, got:\n%s", out)
	}
}

func TestUnverifiedEAASMentionsHostFlag(t *testing.T) {
	o := testOpts(t)
	o.USB = &testUSB{}
	o.WaitUSB = -time.Second
	_ = modeAB(ctxT(t), o, deck{IP: "192.168.4.143", Name: "Unverified EAAS device", Announced: true, FromEAAS: true})
	out := o.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "--host 192.168.4.143") {
		t.Fatalf("expected --host 192.168.4.143 hint in modeAB output, got:\n%s", out)
	}

	o = testOpts(t)
	o.RestoreStock = true
	o.Subnets = []string{}
	announceFrom(t, "127.0.0.9", freeUDPFromAddr(o.EAASAddr), []byte("EAAS\x01\x00"))
	err := run(ctxT(t), o)
	if err == nil {
		t.Fatal("expected restore-stock error when only unverified EAAS beacon is present")
	}
	out = o.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "--restore-stock --host 127.0.0.9") {
		t.Fatalf("expected --restore-stock --host 127.0.0.9 hint, got:\n%s", out)
	}
}
