package cli

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/Cd1s/EngineX-OS/pkg/prolink"
	"github.com/Cd1s/EngineX-OS/pkg/webui"
)

var rbBridgeOff = func() bool { return webui.HookFeatureOff("rb-bridge") }

// embeddedProlink manages in-process Pro DJ Link discovery and state publishing
// inside stream-sync. It allocates ZERO UDP sockets, ZERO discovery caches, and
// ZERO background goroutines while prolink_share=0 or rb-bridge is disabled in
// hook-disable.conf.
type embeddedProlink struct {
	mu           sync.Mutex
	enabled      bool
	bindIP       net.IP
	stateFile    string
	anlzRoot     string
	mediaCache   string
	uiSettings   string
	wantEnabled  func() bool
	onDevice     func(prolink.Device)
	onStopClear  func()
	runLoop      func(context.Context, prolinkRunOpts) error
	cancel       context.CancelFunc
	done         chan struct{}
	stateWritten atomic.Bool
	busyLogged   bool
	stopped      bool
}

func newEmbeddedProlink(enabled bool, bindIP net.IP, stateFile, anlzRoot, mediaCache, uiSettings string, ui *webui.Server) *embeddedProlink {
	m := &embeddedProlink{
		enabled:    enabled,
		bindIP:     bindIP,
		stateFile:  stateFile,
		anlzRoot:   anlzRoot,
		mediaCache: mediaCache,
		uiSettings: uiSettings,
		runLoop:    runProlinkLoop,
	}
	if ui != nil {
		m.wantEnabled = ui.ProlinkShareEnabled
		m.onDevice = ui.ObserveProlinkDevice
		m.onStopClear = ui.ClearEmbeddedProlink
	}
	return m
}

func (m *embeddedProlink) wantActive() bool {
	if !m.enabled || rbBridgeOff() {
		return false
	}
	if m.wantEnabled != nil {
		return m.wantEnabled()
	}
	return prolinkSettingOn(m.uiSettings)
}

func (m *embeddedProlink) Reconcile() {
	want := m.wantActive()

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return
	}
	if !want {
		cancel := m.cancel
		done := m.done
		m.cancel = nil
		m.done = nil
		m.busyLogged = false
		wroteState := m.stateWritten.Swap(false)
		m.mu.Unlock()

		if cancel != nil {
			cancel()
		}
		if done != nil {
			<-done
		}
		if wroteState && m.stateFile != "" {
			_ = os.Remove(m.stateFile)
		}
		if m.onStopClear != nil {
			m.onStopClear()
		}
		if cancel != nil {
			debug.FreeOSMemory()
			log.Printf("stream-sync: embedded prolink stopped and memory released")
		}
		return
	}

	// If the previous loop exited (e.g. external EADDRINUSE), clear finished handle.
	if m.done != nil {
		select {
		case <-m.done:
			m.cancel = nil
			m.done = nil
		default:
			m.mu.Unlock()
			return
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	m.cancel = cancel
	m.done = done
	m.stateWritten.Store(false)
	opts := prolinkRunOpts{
		BindIP:        m.bindIP,
		StateFile:     m.stateFile,
		AnlzRoot:      m.anlzRoot,
		MediaCacheDir: m.mediaCache,
		UISettings:    m.uiSettings,
		EnabledCheck:  m.wantEnabled,
		OnDevice:      m.onDevice,
		DeferOnBusy:   true,
		StateWritten:  &m.stateWritten,
	}
	runner := m.runLoop
	if runner == nil {
		runner = runProlinkLoop
	}
	m.mu.Unlock()

	log.Printf("stream-sync: embedded prolink starting (bind=%s)", opts.BindIP)
	go func() {
		defer close(done)
		err := runner(ctx, opts)
		if err != nil && ctx.Err() == nil {
			m.mu.Lock()
			busy := errors.Is(err, syscall.EADDRINUSE)
			if busy {
				if !m.busyLogged {
					m.busyLogged = true
					log.Printf("stream-sync: embedded prolink deferred (Pro DJ Link UDP port already bound externally)")
				}
			} else {
				log.Printf("stream-sync: embedded prolink exited: %v", err)
			}
			m.mu.Unlock()
		}
	}()
}

func (m *embeddedProlink) Running() bool {
	m.mu.Lock()
	done := m.done
	m.mu.Unlock()
	if done == nil {
		return false
	}
	select {
	case <-done:
		return false
	default:
		return true
	}
}

func (m *embeddedProlink) Stop() {
	m.mu.Lock()
	m.stopped = true
	cancel := m.cancel
	done := m.done
	m.cancel = nil
	m.done = nil
	wroteState := m.stateWritten.Swap(false)
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	if wroteState && m.stateFile != "" {
		_ = os.Remove(m.stateFile)
	}
	if m.onStopClear != nil {
		m.onStopClear()
	}
}
