package cli

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/prolink"
	"github.com/Cd1s/EngineX-OS/pkg/webui"
)

func TestEmbeddedProlinkFeatureGatedAndReleased(t *testing.T) {
	oldOff := rbBridgeOff
	t.Cleanup(func() { rbBridgeOff = oldOff })
	var off atomic.Bool
	rbBridgeOff = func() bool { return off.Load() }

	uiDir := t.TempDir()
	stateDir := t.TempDir()
	prolinkState := filepath.Join(t.TempDir(), "prolink.json")
	if err := os.WriteFile(filepath.Join(uiDir, "settings.conf"), []byte("prolink_share=0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ui := webui.New(webui.Config{AccessToken: "tok", UIDir: uiDir, StateDir: stateDir}, nil)
	t.Cleanup(ui.Close)

	var starts, stops atomic.Int32
	loopDone := make(chan struct{}, 4)

	mgr := newEmbeddedProlink(true, net.IPv4(127, 0, 0, 1), prolinkState, t.TempDir(), "", ui.SettingsConfPath(), ui)
	mgr.runLoop = func(ctx context.Context, opts prolinkRunOpts) error {
		starts.Add(1)
		_ = os.WriteFile(opts.StateFile, []byte(`{"devices":[]}`), 0o644)
		opts.StateWritten.Store(true)
		if opts.OnDevice != nil {
			opts.OnDevice(prolink.Device{
				Number:   2,
				Name:     "CDJ-3000",
				Address:  "127.0.0.2",
				BPM:      126,
				Playing:  true,
				LastSeen: time.Now(),
			})
		}
		<-ctx.Done()
		stops.Add(1)
		loopDone <- struct{}{}
		return nil
	}
	t.Cleanup(mgr.Stop)

	reconcileCh := make(chan struct{}, 4)
	ui.SetOnProlinkChange(func(bool) {
		select {
		case reconcileCh <- struct{}{}:
		default:
		}
	})

	// Idle/default prolink_share=0 must NOT start listener loop or allocate sockets.
	mgr.Reconcile()
	if mgr.Running() || starts.Load() != 0 {
		t.Fatalf("embedded prolink started while prolink_share=0: running=%v starts=%d", mgr.Running(), starts.Load())
	}

	// Flip prolink_share=1 via WebUI toggle -> fires OnProlinkChange and feeds UI in-process.
	req := httptest.NewRequest(http.MethodPost, "/v1/enginex/prolink?share=1", nil)
	req.RemoteAddr = "127.0.0.1:4000"
	rec := httptest.NewRecorder()
	ui.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable prolink: %d %s", rec.Code, rec.Body.String())
	}
	select {
	case <-reconcileCh:
	default:
		t.Fatal("toggling prolink_share=1 did not fire OnProlinkChange")
	}
	mgr.Reconcile()
	if !mgr.Running() {
		t.Fatalf("embedded prolink not running on prolink_share=1")
	}
	waitFor(t, "embedded prolink runner did not start", func() bool { return starts.Load() == 1 })

	waitFor(t, "in-process device observation never reached /api/prolink", func() bool {
		r := httptest.NewRequest(http.MethodGet, "/v1/enginex/prolink", nil)
		r.RemoteAddr = "127.0.0.1:4000"
		w := httptest.NewRecorder()
		ui.ServeHTTP(w, r)
		var resp struct {
			Decks map[string]prolink.Device `json:"decks"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Decks["2"].Name == "CDJ-3000"
	})

	// hook-disable.conf disabling rb-bridge must tear down running listener and clear stateFile.
	off.Store(true)
	mgr.Reconcile()
	if mgr.Running() || stops.Load() != 1 {
		t.Fatalf("rb-bridge disabled did not stop loop: running=%v stops=%d", mgr.Running(), stops.Load())
	}
	if _, err := os.Stat(prolinkState); !os.IsNotExist(err) {
		t.Fatalf("stale prolink state file remained after disable: %v", err)
	}

	// Re-enable rb-bridge, then turn off prolink_share=0 -> stops and clears embedded state.
	off.Store(false)
	mgr.Reconcile()
	if !mgr.Running() {
		t.Fatalf("embedded prolink did not restart after rb-bridge re-enabled")
	}
	waitFor(t, "embedded prolink runner did not restart", func() bool { return starts.Load() == 2 })
	req = httptest.NewRequest(http.MethodPost, "/v1/enginex/prolink?share=0", nil)
	req.RemoteAddr = "127.0.0.1:4000"
	rec = httptest.NewRecorder()
	ui.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable prolink: %d %s", rec.Code, rec.Body.String())
	}
	mgr.Reconcile()
	if mgr.Running() || stops.Load() != 2 {
		t.Fatalf("turning prolink_share=0 did not stop embedded prolink: running=%v stops=%d", mgr.Running(), stops.Load())
	}
}
