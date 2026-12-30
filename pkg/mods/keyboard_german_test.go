package mods

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestGermanKeyboardJC11S(t *testing.T) {
	deck := testCompatibilityDeck(t)
	deck.host = modHost{"5.4.0", "jc11s"}
	mgr := deck.manager
	files := make(map[string]string)
	for _, name := range []string{
		"mod.json", "LICENSE", "README.md",
		"keyboard_layouts/de_DE/main.qml",
		"keyboard_layouts/de_DE/numbers.qml",
		"keyboard_layouts/de_DE/symbols.qml",
	} {
		body, err := os.ReadFile("../../docs/mods/src/keyboard-german/" + name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(body)
	}
	data := testArchive(t, files, "")
	mod, err := mgr.InstallArchive(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if !mod.Valid || mod.Official || mod.Enabled || mod.ID != "keyboard-german" || mod.Category != "keyboard" || mod.QMLCount != 3 {
		t.Fatalf("unexpected community keyboard: %+v", mod)
	}
	if err := mgr.SetModEnabled(mod.ID, true); err != nil {
		t.Fatal(err)
	}
	if got := mgr.AvailableKeyboardLayouts(); !slices.Equal(got, []string{"de_DE", "en_US"}) {
		t.Fatalf("enabled layouts: %v", got)
	}
	if err := mgr.SetModEnabled(mod.ID, false); err != nil {
		t.Fatal(err)
	}
	if got := mgr.AvailableKeyboardLayouts(); !slices.Equal(got, []string{"en_US"}) {
		t.Fatalf("disabled layouts: %v", got)
	}
}
