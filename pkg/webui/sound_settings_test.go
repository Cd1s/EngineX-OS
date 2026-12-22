package webui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #511 / #493: the settings are off by default, written the way engine_ui_hook.c reads them, survive a restart, and a request with one
// bad value changes nothing.
func TestOutputEQAndMicFXSettings_511_493(t *testing.T) {
	dir := t.TempDir()
	ui := New(Config{AccessToken: "c", UIDir: dir, StateDir: t.TempDir()}, nil)
	srv := httptest.NewServer(ui)
	defer srv.Close()
	conf := func() string { b, _ := os.ReadFile(filepath.Join(dir, "settings.conf")); return string(b) }
	if v := ui.loadUI(); v.OutputEQ || v.OutputEQBooth || v.OutputEQLow != 0 || v.MicFX != "off" || v.MicFXAmount != 50 || v.MicFXBeats != "0.5" {
		t.Fatalf("defaults: %+v", v)
	}
	if code, _ := uiPost(t, srv.URL, "bpmDecimals=2"); code != 200 || strings.Contains(conf(), "output_eq") || strings.Contains(conf(), "mic_fx") {
		t.Fatalf("defaults were written: %d %q", code, conf())
	}
	code, v := uiPost(t, srv.URL, "outputEq=1&outputEqLow=-3&outputEqHigh=12&outputEqBooth=1&micFx=echo&micFxAmount=80&micFxBeats=0.75")
	if code != 200 || !v.OutputEQ || v.OutputEQLow != -3 || v.OutputEQMid != 0 || v.OutputEQHigh != 12 || !v.OutputEQBooth || v.MicFX != "echo" || v.MicFXAmount != 80 || v.MicFXBeats != "0.75" {
		t.Fatalf("not taken: %d %+v", code, v)
	}
	for _, line := range []string{"output_eq=1", "output_eq_booth=1", "output_eq_low=-3", "output_eq_high=12", "mic_fx=echo", "mic_fx_amount=80", "mic_fx_beats=0.75"} {
		if !strings.Contains(conf(), "\n"+line+"\n") {
			t.Errorf("settings.conf lacks %q", line)
		}
	}
	if again := New(Config{AccessToken: "c", UIDir: dir, StateDir: t.TempDir()}, nil).loadUI(); again.OutputEQHigh != 12 || again.MicFX != "echo" || again.MicFXBeats != "0.75" || again.MicFXAmount != 80 {
		t.Fatalf("lost over a restart: %+v", again)
	}
	before := conf()
	for _, bad := range []string{"outputEq=on", "outputEqLow=13", "outputEqMid=1.5", "outputEqHigh=", "micFx=delay", "micFxAmount=101", "micFxAmount=-1", "micFxBeats=2", "outputEqLow=1&micFx=x"} {
		if code, _ := uiPost(t, srv.URL, bad); code != 400 || conf() != before {
			t.Errorf("%s: %d, file changed %v", bad, code, conf() != before)
		}
	}
	if code, v := uiPost(t, srv.URL, "outputEq=0&micFx=off"); code != 200 || v.OutputEQ || v.OutputEQLow != -3 || strings.Contains(conf(), "\noutput_eq=1") || strings.Contains(conf(), "mic_fx=") {
		t.Fatalf("switching off keeps the values, not the effect: %d %+v", code, v)
	}
	// Which models offer them: ours never beside Engine's own (64-bit), never on a player.
	for board, want := range map[string][3]bool{"PRIME4": {true, true, false}, "PRIME2": {true, false, false}, "SCLIVE4": {true, false, true}, "SCLIVE2": {true, false, true},
		"MIXSTREAMPRO": {true, false, false}, "SC5000": {}, "SC6000M": {}, "PRIME4G2": {}, "SYSTEMONE": {}} {
		if c := boardCapabilities(board); [3]bool{c.OutputEQ, c.OutputEQBooth, c.MicFX} != want {
			t.Errorf("%s: %v %v %v, want %v", board, c.OutputEQ, c.OutputEQBooth, c.MicFX, want)
		}
	}
}

func TestMicFXTempo_493(t *testing.T) {
	old := micFXTempoPath
	micFXTempoPath = filepath.Join(t.TempDir(), "run", "mic-fx-bpm")
	defer func() { micFXTempoPath = old }()
	s := &Server{}
	post := func(q string) int {
		w := httptest.NewRecorder()
		s.micFXTempo(w, httptest.NewRequest(http.MethodPost, "/v1/enginex/mic-fx/tempo?bpm="+q, nil))
		return w.Code
	}
	if post("128.004") != 200 {
		t.Fatal("tempo refused")
	}
	if b, _ := os.ReadFile(micFXTempoPath); string(b) != "128.00\n" {
		t.Fatalf("the hook reads %q", b)
	}
	for _, bad := range []string{"", "NaN", "0", "29", "301", "x", "1e999"} {
		if post(bad) != 400 {
			t.Errorf("%q accepted", bad)
		}
	}
	if b, _ := os.ReadFile(micFXTempoPath); string(b) != "128.00\n" {
		t.Fatalf("a refused tempo was written: %q", b)
	}
}
