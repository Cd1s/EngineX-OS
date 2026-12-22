package webui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Cd1s/EngineX-OS/pkg/deemixclient"
	"github.com/Cd1s/EngineX-OS/pkg/providers"
)

// Stems for a track of Engine's own streaming services (#513): TIDAL with the DJ's account, Apple Music, SoundCloud, Amazon Music.
// Engine makes no Stems of a streamed track and gives nobody its audio, so EngineX looks the same recording up on a service the DJ
// is signed in to, as it does for Spotify, and hands that file to the selected Stems target (this deck, a LAN Computer or a Server).
// Nothing is read from the official service's own stream.
//
// The track's ID is "<service>-<id at that service>" ("tidal-77640617"), so it never meets a gateway row of the same number.
const officialProvider = "official"

var officialURI = regexp.MustCompile(`^(?i:streaming)://([A-Za-z0-9 ]{1,32})/(?i:Track)/([A-Za-z0-9._]{1,128})$`)

// officialTrackID is the ID of the track Engine names by uri ("streaming://AppleMusic/Track/1440818588").
func officialTrackID(uri string) (string, bool) {
	if plain, err := url.PathUnescape(uri); err == nil {
		uri = plain // "Amazon%20Music"
	}
	m := officialURI.FindStringSubmatch(strings.TrimSpace(uri))
	if m == nil {
		return "", false
	}
	return strings.ToLower(strings.ReplaceAll(m[1], " ", "")) + "-" + m[2], true
}

// rowLengthMS reads the length a track row shows: "3:45", "1:02:03" or seconds; 0 when it says nothing.
func rowLengthMS(s string) int64 {
	var sec float64
	for _, part := range strings.Split(strings.TrimSpace(s), ":") {
		n, err := strconv.ParseFloat(part, 64)
		if err != nil || !(n >= 0 && n < 1e6) {
			return 0
		}
		sec = sec*60 + n
	}
	return int64(sec * 1000)
}

// stemsOfficial gives an official streaming row a gateway id: its Stems then go the way of every EngineX row (stems/source).
func (g *tidalGateway) stemsOfficial(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, ok := officialTrackID(q.Get("uri"))
	title, artist := strings.TrimSpace(q.Get("title")), strings.TrimSpace(q.Get("artist"))
	if !ok || title == "" || len(title) > 1024 || len(artist) > 1024 || !utf8.ValidString(title+artist) {
		fail(w, http.StatusBadRequest, errors.New("a streaming track's uri and title are required"))
		return
	}
	respond(w, map[string]any{"id": g.addTrack(trackRef{track: providers.Track{
		Provider: officialProvider, ID: id, Title: title, Artist: artist, DurationMS: rowLengthMS(q.Get("length")),
	}})})
}

// acquireOfficial fetches the recording: from the same service when the DJ's own EngineX sign-in there can play it (the ID is the
// same), else by matching it on the other services they are signed in to. A match is the same song in the same version, within two
// seconds of the row's length.
func (j *Jobs) acquireOfficial(ctx context.Context, session string, t providers.Track, guest bool, progress func(deemixclient.QueueStatus)) (*deemixclient.Download, error) {
	name := officialProvider + "-" + t.ID
	if cached := j.p.Deemix.Cached(name); cached != nil {
		return cached, nil
	}
	service, id, _ := strings.Cut(t.ID, "-")
	if dl, err := j.sameServiceDownload(ctx, service, id, t); err == nil {
		return j.p.Deemix.LinkAs(dl, name)
	} else if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for _, source := range []string{"deezer", "netease", "beatport", "applemusic", "soundcloud"} {
		if dl, err := j.matchAudioSource(ctx, session, t, guest, name, source, progress); err == nil {
			return dl, nil
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("no service you are signed in to under Settings > Services has this track in full")
}

func (j *Jobs) sameServiceDownload(ctx context.Context, service, id string, t providers.Track) (*deemixclient.Download, error) {
	j.mu.Lock()
	beatport, soundcloud, deezerReady := j.beatport, j.soundcloud, j.deezerReady
	j.mu.Unlock()
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		return nil, errNoOtherService // a library item, not the service's catalogue number
	}
	t.ID = id
	switch service {
	case "applemusic":
		t.Provider = "applemusic"
		return j.fromAppleMusic(ctx, t)
	case "beatport":
		if beatport != nil && beatport() != nil {
			t.Provider = "beatport"
			return j.fromBeatport(ctx, t)
		}
	case "soundcloud":
		if soundcloud != nil {
			if sc := soundcloud(); sc != nil && (sc.UserID != 0 || sc.Username != "" || sc.Token != "" || sc.Auth != nil && sc.Auth.HasUser()) {
				t.Provider = "soundcloud"
				return j.fromSoundCloud(ctx, t)
			}
		}
	case "deezer":
		if deezerReady != nil && deezerReady() {
			t.Provider = "deezer"
			return j.p.Deemix.Download(ctx, t, nil)
		}
	}
	return nil, errNoOtherService
}
