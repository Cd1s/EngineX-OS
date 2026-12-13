package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Color FX Engine (color_fx_engine=classic|new, engine_ui_hook.c): classic is the default and is never written, so a
// settings.conf from before the switch reads and saves byte for byte as it did; new is saved, validated against the same
// list as the hook, round-trips, and the new engine's styles are accepted everywhere the classic ones are.
func TestColorFXEngineSetting(t *testing.T) {
	dir := t.TempDir()
	s := New(Config{UIDir: dir, StateDir: t.TempDir(), FXSelectorReadyFile: filepath.Join(dir, "fx-selector.ready"), ColorFXReadyFile: filepath.Join(dir, "colorfx.ready")}, nil)
	path := filepath.Join(dir, "settings.conf")
	legacy := "lang=en\npioneer_fx=dub_echo\ncolor_fx_slot=echo\n"
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	v := s.loadUI()
	if v.ColorFxEngine != "classic" {
		t.Fatalf("default engine %q", v.ColorFxEngine)
	}
	if err := s.saveUI(v); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); strings.Contains(string(b), "color_fx_engine") {
		t.Fatalf("classic written:\n%s", b)
	}

	post := func(query string) (int, uiSettings) {
		w := httptest.NewRecorder()
		s.uiUpdate(w, httptest.NewRequest("POST", "/api/ui?"+query, nil))
		var got uiSettings
		_ = json.Unmarshal(w.Body.Bytes(), &got)
		return w.Code, got
	}
	code, got := post("colorFxEngine=new&pioneerFx=reverb")
	if code != http.StatusOK || got.ColorFxEngine != "new" || got.PioneerFx != "reverb" {
		t.Fatalf("new engine: %d %+v", code, got)
	}
	b, _ := os.ReadFile(path)
	lines := strings.Split(string(b), "\n")
	for _, want := range []string{"color_fx_engine=new", "pioneer_fx=reverb"} {
		if !slices.Contains(lines, want) {
			t.Errorf("settings.conf misses %q:\n%s", want, b)
		}
	}
	if r := s.loadUI(); r.ColorFxEngine != "new" || r.PioneerFx != "reverb" {
		t.Fatalf("reload %+v", r)
	}
	// every style of the new engine, global and per button, in and out
	for _, style := range []string{"jet", "crush", "echo", "noise", "pitch", "reverb", "sweep", "gate_comp", "auto_tune"} {
		code, got = post("pioneerFx=" + style + "&colorFxSlot=per_sweep&pioneerFxFilter=" + style + "&pioneerFxReverb=" + style)
		if code != http.StatusOK || got.PioneerFx != style || got.PioneerFxFilter != style || got.PioneerFxReverb != style {
			t.Errorf("style %s: %d %+v", style, code, got)
		}
		lines = strings.Split(string(mustRead(t, path)), "\n")
		for _, want := range []string{"pioneer_fx=" + style, "pioneer_fx_filter=" + style, "pioneer_fx_reverb=" + style} {
			if !slices.Contains(lines, want) {
				t.Errorf("settings.conf misses %q", want)
			}
		}
	}
	// the old values read and write unchanged
	for _, style := range []string{"off", "spiral", "pitch_echo", "slip_roll", "dub_echo", "space", "filter"} {
		if code, got = post("pioneerFx=" + style); code != http.StatusOK || got.PioneerFx != style {
			t.Errorf("classic style %s: %d %+v", style, code, got)
		}
	}
	// a refused update changes nothing
	before := mustRead(t, path)
	for _, bad := range []string{"colorFxEngine=New", "colorFxEngine=", "colorFxEngine=old", "colorFxEngine=1", "pioneerFx=jet_flanger", "pioneerFx=autotune", "pioneerFxEcho=Reverb"} {
		if code, _ := post(bad); code != http.StatusBadRequest {
			t.Errorf("%s accepted: %d", bad, code)
		}
	}
	if string(mustRead(t, path)) != string(before) {
		t.Fatal("a refused update changed settings.conf")
	}
	// back to classic removes the line
	if code, got = post("colorFxEngine=classic"); code != http.StatusOK || got.ColorFxEngine != "classic" || strings.Contains(string(mustRead(t, path)), "color_fx_engine") {
		t.Fatalf("classic: %d %+v\n%s", code, got, mustRead(t, path))
	}
	// a hand-edited unknown value reads as classic
	if err := os.WriteFile(path, []byte("color_fx_engine=turbo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := s.loadUI(); v.ColorFxEngine != "classic" {
		t.Fatalf("unknown engine read as %q", v.ColorFxEngine)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The settings copy carries the engine like the other Color FX keys: validated, mixer boards only, absent from an old export.
func TestColorFXEngineSettingsCopy(t *testing.T) {
	dir := t.TempDir()
	s := New(Config{UIDir: dir, StateDir: t.TempDir()}, nil)
	source := s.loadUI()
	source.ColorFxEngine = "new"
	source.PioneerFxFilter = "reverb"
	exported := copyUIExport(source)
	if string(exported["colorFxEngine"]) != `"new"` {
		t.Fatalf("export %s", exported["colorFxEngine"])
	}
	got, skipped, err := copyUIMerge(s.loadUI(), exported, "SCLIVE4")
	if err != nil || got.ColorFxEngine != "new" || got.PioneerFxFilter != "reverb" {
		t.Fatalf("merge: %v %+v skipped=%v", err, got, skipped)
	}
	player, skipped, err := copyUIMerge(s.loadUI(), exported, "SC6000")
	if err != nil || player.ColorFxEngine != "classic" || !slices.Contains(skipped, "colorFxEngine") {
		t.Fatalf("player: %v %+v skipped=%v", err, player, skipped)
	}
	for _, bad := range []string{`"fast"`, `"New"`, `1`} {
		if _, _, err := copyUIMerge(s.loadUI(), map[string]json.RawMessage{"colorFxEngine": json.RawMessage(bad)}, "SCLIVE4"); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	oldValue := s.loadUI()
	oldValue.PioneerFx = "space"
	oldValue.ColorFxSlot = "all"
	old := copyUIExport(oldValue)
	if got, _, err := copyUIMerge(s.loadUI(), old, "SCLIVE4"); err != nil || got.ColorFxEngine != "classic" {
		t.Fatalf("old export: %v %+v", err, got)
	}
}

// The console offers the engine row and the new styles, the new ones only while the engine is on.
func TestConsoleColorFXEngineRow(t *testing.T) {
	b, err := assets.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{
		`<select id="colorFxEngine"`,
		"cfxOpt($('colorFxEngine'),'classic','','cfxEngClassic');cfxOpt($('colorFxEngine'),'new','','cfxEngNew');",
		"setVal('colorFxEngine',v.colorFxEngine||'classic')",
		"o.hidden=o.disabled=!cfxNew&&(v[id]||'off')!==nv",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("index.html misses %q", want)
		}
	}
	if strings.Index(page, `<select id="colorFxEngine"`) > strings.Index(page, `<select id="colorFxSlot"`) {
		t.Error("the engine row is not next to (before) the Color FX rows")
	}
	for _, v := range uiColorFxEngines {
		if !strings.Contains(page, "cfxOpt($('colorFxEngine'),'"+v+"','','cfxEng"+strings.ToUpper(v[:1])+v[1:]+"')") {
			t.Errorf("engine %s not offered", v)
		}
	}
}

// The console names the two engines as the deck does, in the console's language: the deck shows the
// Color FX Engine values through i18n.tsv ("Classic" -> 经典, "New" -> 新引擎), and the console's options
// used to stay "Classic" / "New" in every language. The row's description uses the same names.
func TestConsoleColorFXEngineLabelsMatchTheDeck(t *testing.T) {
	b, err := assets.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	tsv, err := os.ReadFile("../../tools/ui-mod/i18n.tsv")
	if err != nil {
		t.Fatal(err)
	}
	deck := map[string][]string{}
	for _, line := range strings.Split(string(tsv), "\n") {
		if cols := strings.Split(line, "\t"); len(cols) == 4 && !strings.HasPrefix(line, "#") {
			deck[cols[0]] = cols
		}
	}
	langs := consoleTableRow(t, page, "sColorFxEngine")
	for _, label := range []string{"Classic", "New"} {
		want := deck[label]
		if want == nil {
			t.Fatalf("i18n.tsv has no row %q", label)
		}
		key := "cfxEng" + label
		if !strings.Contains(page, ",'','"+key+"')") {
			t.Errorf("the %s option is not looked up through %s", label, key)
		}
		got := consoleTableRow(t, page, key)
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s language %d: console %q, deck %q", key, i, got[i], want[i])
			}
			if !strings.Contains(langs[i], want[i]) {
				t.Errorf("sColorFxEngine language %d does not name the engine %q: %q", i, want[i], langs[i])
			}
		}
	}
}

// consoleTableRow returns the four texts of one key of the console's translation table T.
func consoleTableRow(t *testing.T, page, key string) []string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + key + `:\[((?:'(?:\\.|[^'\\])*',?){4})\]`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("%s is not in the translation table in four languages", key)
	}
	var out []string
	for _, s := range regexp.MustCompile(`'((?:\\.|[^'\\])*)'`).FindAllStringSubmatch(m[1], -1) {
		out = append(out, strings.ReplaceAll(s[1], `\'`, "'"))
	}
	return out
}
