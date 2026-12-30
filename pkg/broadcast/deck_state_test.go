package broadcast

import "testing"

func TestDeckStateTracksOnlyExternalAudio(t *testing.T) {
	b := &Broadcaster{}
	check := func(on bool, state string) {
		t.Helper()
		if enabled, got := b.DeckState(); enabled != on || got != state {
			t.Fatalf("got (%v, %q), want (%v, %q)", enabled, got, on, state)
		}
	}
	b.capturing = true
	b.cfg.Enabled = true
	b.bytesSent.Store(9000)
	check(true, "unconfigured")
	b.cfg.ServerURL = "http://example.invalid:8000"
	b.cfg.Enabled = false
	check(false, "off")
	b.cfg.Enabled = true
	check(true, "connecting")
	b.streaming = true // handshake and WAV header alone do not count
	check(true, "connecting")
	b.audioSent.Store(true)
	b.lanErr = "LAN disconnected"
	b.lastError = "metadata failed"
	check(true, "live")
	b.streaming = false
	b.pushFailed = true
	check(true, "error")
	b.cfg.Enabled = false
	check(false, "off")
}
