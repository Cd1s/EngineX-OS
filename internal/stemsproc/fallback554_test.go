package stemsproc

import (
	"encoding/json"
	"os"
	"testing"
)

func TestStemsFallbackNoteWhenComputerUnreachable(t *testing.T) {
	cases := []struct {
		name, settings, target string
		wantNote               bool
	}{
		{"server-standard", "stems_target=server\nstems_quality=standard\n", stemsTargetServer, true},
		{"lan-standard", "stems_target=lan\nstems_quality=standard\n", stemsTargetLAN, true},
		{"auto-high", "stems_target=auto\nstems_quality=high\n", stemsTargetAuto, true},
		{"auto-standard", "stems_target=auto\nstems_quality=standard\n", stemsTargetAuto, false},
		{"local-high", "stems_target=local\nstems_quality=high\n", stemsTargetLocal, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig576(t, tc.settings, false)
			r.a.fallback = r.a.fallback
			r.song()
			b, err := os.ReadFile(r.a.fallback)
			if tc.wantNote {
				if err != nil {
					t.Fatalf("fallback note missing: %v", err)
				}
				var f struct {
					At     int64  `json:"at"`
					Target string `json:"target"`
				}
				if json.Unmarshal(b, &f) != nil || f.At <= 0 || f.Target != tc.target {
					t.Fatalf("bad fallback note: %s", b)
				}
			} else if err == nil {
				t.Fatalf("unexpected fallback note: %s", b)
			}
		})
	}
	t.Run("lan-reachable", func(t *testing.T) {
		r := newRig576(t, "stems_target=lan\nstems_quality=standard\n", false)
		r.there.Store(true)
		r.song()
		if _, err := os.Stat(r.a.fallback); err == nil {
			t.Fatal("reachable LAN wrote fallback note")
		}
	})
}
