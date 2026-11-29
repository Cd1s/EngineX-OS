package dmxstudio

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type planMarker struct {
	AtMS  int    `json:"atMs"`
	CueID string `json:"cueId"`
}
type trackPlan struct {
	Version    int          `json:"version"`
	ShowID     string       `json:"showId"`
	DurationMS int          `json:"durationMs"`
	Titles     []string     `json:"titles"`
	Markers    []planMarker `json:"markers"`
}

var planUUID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func readTrackPlan(path string) (*trackPlan, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	var p trackPlan
	if len(data) > 1<<20 || json.Unmarshal(data, &p) != nil || p.Version != 1 || !planUUID.MatchString(p.ShowID) ||
		p.DurationMS <= 0 || p.DurationMS > 24*60*60*1000 || len(p.Markers) == 0 || len(p.Markers) > 4096 ||
		p.Markers[0].AtMS != 0 || len(p.Titles) == 0 || len(p.Titles) > 16 {
		return nil, errors.New("invalid track plan")
	}
	for _, t := range p.Titles {
		if strings.TrimSpace(t) == "" || len(t) > 512 {
			return nil, errors.New("invalid track name")
		}
	}
	previous := -1
	for _, s := range p.Markers {
		if s.AtMS <= previous || s.AtMS >= p.DurationMS || !planUUID.MatchString(s.CueID) {
			return nil, errors.New("invalid lighting cue")
		}
		previous = s.AtMS
	}
	return &p, nil
}
func (m *maestro) loadPlans(dirs ...string) error {
	plans := map[string]*trackPlan{}
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(dir, "track-plans"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, e := range entries {
			if !e.Type().IsRegular() || filepath.Ext(e.Name()) != ".json" {
				continue
			}
			p, err := readTrackPlan(filepath.Join(dir, "track-plans", e.Name()))
			if err != nil {
				return err
			}
			tag := strings.ReplaceAll(p.ShowID, "-", "")
			if seen[tag] || len(plans) >= 128 && plans[tag] == nil {
				return errors.New("duplicate track plan or too many track plans")
			}
			seen[tag] = true
			plans[tag] = p
		}
	}
	m.plans = plans
	return nil
}

func (p *trackPlan) cueAt(ms float64) string {
	if ms < 0 || ms >= float64(p.DurationMS) || math.IsNaN(ms) {
		return ""
	}
	i := sort.Search(len(p.Markers), func(i int) bool { return float64(p.Markers[i].AtMS) > ms })
	if i == 0 {
		return ""
	}
	return p.Markers[i-1].CueID
}
func (p *trackPlan) matches(title string) bool {
	for _, s := range p.Titles {
		if strings.EqualFold(strings.TrimSpace(title), s) {
			return true
		}
	}
	return false
}

type cueRequest struct {
	id    string
	index int
	at    time.Time
}
type deckFollow struct {
	plan    *trackPlan
	cue     string
	message string
	asked   cueRequest
	load    time.Time
}

func oscCue(index int) []byte {
	data := oscString(oscString(nil, "/show/cue"), ",i")
	return binary.BigEndian.AppendUint32(data, uint32(index))
}

// followPackets runs under mu. It uses the deck position sampled by observe, including backwards
// jumps. Never advance time here: extrapolating into a cue just beyond a loop end would flash it.
func (m *maestro) followPackets(now time.Time) [][]byte {
	f := &m.follow
	p := f.plan
	if p == nil {
		return nil
	}
	f.message = ""
	if f.cue == "" {
		f.message = "Waiting for a matching track position"
		return nil
	}
	if !m.catalog.Reachable {
		f.message = "Waiting for Maestro MCP"
		return nil
	}
	var info *catalogShow
	for i := range m.catalog.Shows {
		if m.catalog.Shows[i].ID == p.ShowID {
			info = &m.catalog.Shows[i]
			break
		}
	}
	if info == nil {
		f.message = "Track show is missing from Maestro"
		return nil
	}
	index, ok := info.holdCues[f.cue]
	if !ok || !info.allHold {
		f.message = "Check cue IDs and hold times on Maestro"
		return nil
	}
	if m.catalog.Selected != p.ShowID {
		f.asked = cueRequest{}
		if f.load.IsZero() || now.Sub(f.load) >= 1500*time.Millisecond {
			f.load = now
			m.wakeCatalog()
			return [][]byte{oscMessage("/show", p.ShowID)}
		}
		f.message = "Loading track show"
		return nil
	}
	f.load = time.Time{}
	playing := m.catalog.Playing
	confirmed := playing != nil && playing.Status == "playing" && playing.ShowID == p.ShowID && playing.CueID == f.cue
	if f.asked.id == f.cue && f.asked.index == index {
		if confirmed || m.catalogAt.Before(f.asked.at) || now.Sub(f.asked.at) < 700*time.Millisecond {
			return nil
		}
	}
	// A fresh cue following a jump must be sent even if the last (older) MCP reply
	// happened to name it: the intervening OSC request may already have changed the desk.
	f.asked = cueRequest{id: f.cue, index: index, at: now}
	m.wakeCatalog()
	return [][]byte{oscCue(index)}
}
func (m *maestro) wakeCatalog() {
	select {
	case m.catalogWake <- struct{}{}:
	default:
	}
}
func (m *maestro) followStatus() map[string]any {
	f := m.follow
	if f.plan == nil {
		return nil
	}
	confirmed := f.asked.id != "" && !m.catalogAt.Before(f.asked.at) && m.catalog.Reachable && m.catalog.Playing != nil &&
		m.catalog.Playing.ShowID == f.plan.ShowID && m.catalog.Playing.CueID == f.asked.id && m.catalog.Playing.Status == "playing"
	return map[string]any{"requested": f.asked.id, "index": f.asked.index + 1, "confirmed": confirmed, "message": f.message, "target": f.cue}
}
