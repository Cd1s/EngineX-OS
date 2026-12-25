package webui

// What another maker's player hears of this unit while its decks are not shown beside those of a second EngineX unit: a player in the
// Stock layout, and every all-in-one. Engine's screen posts a light deck clock (deckClockPost) while somebody wants it, and a CDJ on
// the link does (deckClockWanted). The unit is one player there: it speaks for the deck that leads, with its song, its place in it, its
// tempo and MASTER (prolink.SetUnit). Without this a CDJ saw an idle player with a stick, "as if it is not linked to any player" (#579).
//
// With the four-deck layout each deck is a player of its own, fed by decksPost.

import (
	"cmp"
	"context"
	"os"
	"strings"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/prolink"
)

// linkUnit is under shadowState.mu.
type linkUnit struct {
	deck    int       // the deck the unit speaks for
	presses [5]int    // MASTER presses on each deck as far as they were heeded; -1: not known yet
	pressed int       // MASTER was pressed on this deck, and Engine makes it its master in a moment
	until   time.Time // and no longer than that
	files   [5]linkFile
}

type linkFile struct {
	net, file string
	at        time.Time
	looking   bool
}

const (
	linkFileAgain  = 5 * time.Second // a song whose file was not found is looked for again
	linkPressedFor = time.Second
)

// linkRank is how much a deck is the one the unit speaks for: the master that plays, one that plays, a loaded master, a loaded one.
func linkRank(d deckState) int {
	master := d.Master != nil && *d.Master
	switch {
	case d.Playing && master:
		return 4
	case d.Playing:
		return 3
	case linkSong(d) != "" && master:
		return 2
	case linkSong(d) != "":
		return 1
	}
	return 0
}

// linkSong is what Engine calls the song on a deck: the address of a streamed one, else its path.
func linkSong(d deckState) string { return cmp.Or(d.StreamURI, d.Net) }

// feedLinkUnit tells the other players what this unit's decks do.
func (s *Server) feedLinkUnit(decks []deckState) {
	if s.prolinkExport == nil || !s.prolinkShareOn.Load() {
		return
	}
	now := time.Now()
	sh := s.shadow
	sh.mu.Lock()
	u := &sh.unit
	var lead *deckState
	for i := range decks {
		d := &decks[i]
		if d.Deck < 1 || d.Deck > 4 {
			continue
		}
		if was := u.presses[d.Deck]; was >= 0 && d.MasterPress > was {
			u.pressed, u.until = d.Deck, now.Add(linkPressedFor)
		}
		u.presses[d.Deck] = d.MasterPress
		if lead == nil || linkRank(*d) > linkRank(*lead) || linkRank(*d) == linkRank(*lead) && d.Deck == u.deck {
			lead = d
		}
	}
	pressed := false
	if u.pressed != 0 {
		for i := range decks {
			if d := &decks[i]; d.Deck == u.pressed && d.Master != nil && *d.Master {
				lead, pressed = d, true
			}
		}
		if pressed || now.After(u.until) {
			u.pressed = 0
		}
	}
	ex := prolink.ExportDeck{At: now}
	if lead != nil && linkRank(*lead) > 0 {
		u.deck = lead.Deck
		ex = prolink.ExportDeck{Playing: lead.Playing, Master: lead.Master != nil && *lead.Master, BPM: lead.BPM, Pitch: lead.Pitch, Beat: lead.Beat,
			At: time.UnixMilli(lead.At), PositionMS: lead.PositionMS}
		if lead.Pitch == 0 && lead.BPM > 0 && lead.CurrentBPM > 0 {
			ex.Pitch = (lead.CurrentBPM/lead.BPM - 1) * 100
		}
		if !lead.SongLoading && !lead.Loading {
			ex.File = s.linkFileLocked(lead.Deck, linkSong(*lead), now)
		}
	}
	sh.mu.Unlock()
	s.prolinkExport.SetUnit(ex, pressed)
}

// linkFileLocked is the file behind what a deck has loaded, "" while it is not known. Looking for it can read a directory of a drive or
// Engine's library, so it is done beside, once for each song. Caller holds s.shadow.mu.
func (s *Server) linkFileLocked(deck int, net string, now time.Time) string {
	f := &s.shadow.unit.files[deck]
	if f.net == net && (f.file != "" || f.looking || now.Sub(f.at) < linkFileAgain) || net == "" {
		if f.net == net {
			return f.file
		}
		return ""
	}
	*f = linkFile{net: net, at: now, looking: true}
	go func() {
		file := s.linkFileOf(net)
		s.shadow.mu.Lock()
		defer s.shadow.mu.Unlock()
		if f := &s.shadow.unit.files[deck]; f.net == net {
			f.file, f.looking, f.at = file, false, time.Now()
		}
	}()
	return ""
}

// linkFileOf is the song's own file: the one on its drive also when Engine plays a copy of it, a download of ours for a streamed one.
func (s *Server) linkFileOf(net string) string {
	sh := s.shadow
	f := resolveNetPathFile(net, sh.dataRoot, sh.mediaRoot, true)
	if f == "" && s.tidal != nil {
		f = s.tidal.streamedFile(net)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if f == "" && strings.HasPrefix(net, "streaming://") {
		f = sh.streamingDownload(ctx, net).path
	}
	if orig, ok := inMusicTempOrig(f, sh.dataRoot); ok {
		if st, err := os.Stat(f); err == nil {
			if real := resolveInMusicTempPath(ctx, orig, st.Size(), sh.dataRoot); real != "" {
				return real
			}
		}
	}
	return f
}

// linkNames is what a CDJ shows for each model, 19 letters at most with "EngineX " in front.
var linkNames = map[string]string{"SC5000": "SC5000", "SC5000M": "SC5000M", "SC6000": "SC6000", "SC6000M": "SC6000M", "PRIMEGO": "PRIME GO", "PRIME4": "PRIME 4", "PRIME2": "PRIME 2",
	"MIXSTREAMPRO": "MIXSTREAM", "SCLIVE4": "SC LIVE 4", "SCLIVE2": "SC LIVE 2", "PRIME4PLUS": "PRIME 4+", "PRIMEGOPLUS": "PRIME GO+", "MIXSTREAMPROPLUS": "MIXSTREAM+",
	"MIXSTREAMPROGO": "MIXSTR. GO", "PRIME4G2": "PRIME 4 G2", "SYSTEMONE": "SYSTEM ONE"}

// linkName is this unit's name on the link, "" for the exporter's own where the board is not known.
func linkName(board string) string {
	if n := linkNames[board]; n != "" {
		return "EngineX " + n
	}
	return ""
}
