package webui

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Cd1s/EngineX-OS/pkg/resourceguard"
	"github.com/Cd1s/EngineX-OS/pkg/stagelinq"
)

// #583: an X1850 has a partner in Engine (Engine Connect). Our own connection to it follows the faders for the set
// tracklist, so it may be there only while a set runs: opening the Web Console or asking for the tracklist is no reason.
func TestPlayerTalksToTheMixerOnlyWhileASetRuns(t *testing.T) {
	setBoardForTest(t, "inmusic,jp14")
	oldOpens := opensDiscoveryPort
	opensDiscoveryPort = func(string) bool { return true }
	t.Cleanup(func() { opensDiscoveryPort = oldOpens })

	// The mixer's directory. It counts its partners and tells each of them nothing, like a mixer that is still thinking.
	dir, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	came, left := make(chan struct{}, 16), make(chan struct{}, 16)
	go func() {
		for {
			c, err := dir.Accept()
			if err != nil {
				return
			}
			came <- struct{}{}
			go func() {
				defer c.Close()
				_, _ = io.Copy(io.Discard, c)
				left <- struct{}{}
			}()
		}
	}()

	// Its announcement, once every 50 ms.
	hello, err := stagelinq.EncodeDiscovery(stagelinq.DiscoveryPacket{Token: [16]byte{5, 8, 3}, Source: "X1850 PRIME",
		Action: stagelinq.ActionHowdy, SoftwareName: "X1850", SoftwareVersion: "1.7", Port: uint16(dir.Addr().(*net.TCPAddr).Port)})
	if err != nil {
		t.Fatal(err)
	}
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var serr error
		if err := c.Control(func(fd uintptr) { serr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_BROADCAST, 1) }); err != nil {
			return err
		}
		return serr
	}}
	air, err := lc.ListenPacket(t.Context(), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			_, _ = air.WriteTo(hello, &net.UDPAddr{IP: net.IPv4(127, 255, 255, 255), Port: stagelinq.DiscoveryPort})
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}()
	defer func() { close(stop); <-stopped; _ = air.Close() }()

	jobs := NewJobs(Pipeline{Guard: resourceguard.New(resourceguard.Config{Disabled: true})})
	defer jobs.Close()
	srv := New(Config{AccessToken: "tok", StateDir: t.TempDir(), UIDir: t.TempDir()}, jobs)
	srv.RegisterBroadcastRoutes()
	defer srv.Close()
	ask := func(method, path string) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer tok")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
	}

	ask("GET", "/api/broadcast") // the Live Stream card: every opening of the Web Console
	ask("GET", "/api/tracklist") // its button "Load"
	select {
	case <-came:
		t.Fatal("no set is running, and the player connected to the mixer beside Engine")
	case <-time.After(time.Second):
	}

	ask("POST", "/api/tracklist?active=1")
	select {
	case <-came:
	case <-time.After(5 * time.Second):
		t.Fatal("a set is running, and the player never asked the mixer for its faders")
	}

	ask("POST", "/api/tracklist?active=0")
	select {
	case <-left:
	case <-time.After(5 * time.Second):
		t.Fatal("the set is over, and the player is still connected to the mixer")
	}
	select {
	case <-came:
		t.Fatal("the set is over, and the player connected to the mixer again")
	case <-time.After(time.Second):
	}
}
