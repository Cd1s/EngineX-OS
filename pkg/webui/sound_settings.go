package webui

import (
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// EngineX's own Output EQ (#511) and Mic FX (#493). Both run in engine_ui_hook.c (output_eq.h, mic_fx.h) from settings.conf; neither
// uses Engine's own licensed features of the same names.

const outputEQMaxDB = 12 // SC_OEQ_MAX_DB

var (
	uiMicFXTypes = []string{"off", "reverb", "echo"}
	uiMicFXBeats = []string{"0.25", "0.5", "0.75", "1"}
)

func validOutputEQ(n int) bool { return n >= -outputEQMaxDB && n <= outputEQMaxDB }

func (v *uiSettings) outputEQBand(key string) *int {
	switch key {
	case "output_eq_low", "outputEqLow":
		return &v.OutputEQLow
	case "output_eq_mid", "outputEqMid":
		return &v.OutputEQMid
	}
	return &v.OutputEQHigh
}

// soundText is their part of settings.conf: only what differs from the defaults. The values of a switched-off EQ are kept.
func (v uiSettings) soundText() string {
	text := ""
	if v.OutputEQ {
		text += "output_eq=1\n"
	}
	if v.OutputEQBooth {
		text += "output_eq_booth=1\n"
	}
	for _, key := range []string{"output_eq_low", "output_eq_mid", "output_eq_high"} {
		if n := *v.outputEQBand(key); n != 0 && validOutputEQ(n) {
			text += key + "=" + strconv.Itoa(n) + "\n"
		}
	}
	if v.MicFX != "off" && slices.Contains(uiMicFXTypes, v.MicFX) {
		text += "mic_fx=" + v.MicFX + "\n"
	}
	if v.MicFXAmount != 50 && v.MicFXAmount >= 0 && v.MicFXAmount <= 100 {
		text += "mic_fx_amount=" + strconv.Itoa(v.MicFXAmount) + "\n"
	}
	if v.MicFXBeats != "0.5" && slices.Contains(uiMicFXBeats, v.MicFXBeats) {
		text += "mic_fx_beats=" + v.MicFXBeats + "\n"
	}
	return text
}

// updateSound takes their keys of a settings request; nothing is changed when one of them is not valid.
func (v *uiSettings) updateSound(q url.Values) error {
	bad := errors.New("invalid setting")
	next := *v
	for key, on := range map[string]*bool{"outputEq": &next.OutputEQ, "outputEqBooth": &next.OutputEQBooth} {
		if q.Has(key) {
			if val := q.Get(key); val != "0" && val != "1" {
				return bad
			}
			*on = q.Get(key) == "1"
		}
	}
	for _, key := range []string{"outputEqLow", "outputEqMid", "outputEqHigh"} {
		if q.Has(key) {
			n, err := strconv.Atoi(q.Get(key))
			if err != nil || !validOutputEQ(n) {
				return bad
			}
			*next.outputEQBand(key) = n
		}
	}
	if q.Has("micFx") {
		if next.MicFX = q.Get("micFx"); !slices.Contains(uiMicFXTypes, next.MicFX) {
			return bad
		}
	}
	if q.Has("micFxAmount") {
		n, err := strconv.Atoi(q.Get("micFxAmount"))
		if err != nil || n < 0 || n > 100 {
			return bad
		}
		next.MicFXAmount = n
	}
	if q.Has("micFxBeats") {
		if next.MicFXBeats = q.Get("micFxBeats"); !slices.Contains(uiMicFXBeats, next.MicFXBeats) {
			return bad
		}
	}
	*v = next
	return nil
}

// micFXTempoPath is in RAM: the tempo changes with every mix and must not wear the deck's storage.
var micFXTempoPath = "/run/enginex/mic-fx-bpm"

// micFXTempo keeps the lead deck's tempo where the hook reads it for the Mic FX Echo (POST /v1/enginex/mic-fx/tempo?bpm=).
func (s *Server) micFXTempo(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 1024))
	bpm, err := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("bpm")), 64)
	if err != nil || math.IsNaN(bpm) || bpm < 30 || bpm > 300 {
		fail(w, http.StatusBadRequest, errors.New("bpm must be 30 to 300"))
		return
	}
	text := []byte(strconv.FormatFloat(bpm, 'f', 2, 64) + "\n")
	tmp := micFXTempoPath + ".new"
	if err = os.MkdirAll(filepath.Dir(micFXTempoPath), 0o755); err == nil {
		if err = os.WriteFile(tmp, text, 0o644); err == nil {
			err = os.Rename(tmp, micFXTempoPath)
		}
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	respond(w, map[string]any{"bpm": bpm})
}
