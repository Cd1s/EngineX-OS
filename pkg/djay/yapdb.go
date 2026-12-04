package djay

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
)

const tsafMaxDepth = 64

type tsafEnd struct{}

// djayKeySignatureCamelot maps djay Pro's keySignatureIndex (0..23, ordered by
// circle-of-fifths sharps/flats alternating major/minor) to Camelot notation.
var djayKeySignatureCamelot = [24]string{
	"8B", "8A", // 0: C maj, A min
	"9B", "9A", // 2: G maj, E min
	"10B", "10A", // 4: D maj, B min
	"11B", "11A", // 6: A maj, F# min
	"12B", "12A", // 8: E maj, C# min
	"1B", "1A", // 10: B maj, G# min
	"2B", "2A", // 12: F# maj, D# min
	"3B", "3A", // 14: Db maj, Bb min
	"4B", "4A", // 16: Ab maj, F min
	"5B", "5A", // 18: Eb maj, C min
	"6B", "6A", // 20: Bb maj, G min
	"7B", "7A", // 22: F maj, D min
}

func camelotFromKeyIndex(idx int, ok bool) string {
	if !ok || idx < 0 || idx >= len(djayKeySignatureCamelot) {
		return ""
	}
	return djayKeySignatureCamelot[idx]
}

// parseTSAF decodes an Algoriddim TSAF binary archive blob (used in djay Pro 6.0
// YapDatabase `database2` rows) into Go maps, slices, strings, and primitives.
func parseTSAF(data []byte) (map[string]any, error) {
	if len(data) < 20 || string(data[:4]) != "TSAF" {
		return nil, errors.New("not a TSAF blob")
	}
	p := &tsafParser{
		data: data,
		pos:  20,
	}
	val, err := p.readVal(true, 0)
	if err != nil {
		return nil, err
	}
	obj, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected TSAF root type %T", val)
	}
	return obj, nil
}

type tsafParser struct {
	data []byte
	pos  int
	strs []string
	vals []any
}

func (p *tsafParser) align(n int) error {
	rem := p.pos % n
	if rem != 0 {
		p.pos += n - rem
	}
	if p.pos > len(p.data) {
		return errors.New("tsaf: unexpected EOF on align")
	}
	return nil
}

func (p *tsafParser) readByte() (byte, error) {
	if p.pos >= len(p.data) {
		return 0, errors.New("tsaf: unexpected EOF")
	}
	b := p.data[p.pos]
	p.pos++
	return b, nil
}

func (p *tsafParser) readU16() (uint16, error) {
	if p.pos+2 > len(p.data) {
		return 0, errors.New("tsaf: unexpected EOF")
	}
	v := binary.LittleEndian.Uint16(p.data[p.pos : p.pos+2])
	p.pos += 2
	return v, nil
}

func (p *tsafParser) readU32Aligned() (uint32, error) {
	if err := p.align(4); err != nil {
		return 0, err
	}
	if p.pos+4 > len(p.data) {
		return 0, errors.New("tsaf: unexpected EOF")
	}
	v := binary.LittleEndian.Uint32(p.data[p.pos : p.pos+4])
	p.pos += 4
	return v, nil
}

func (p *tsafParser) readU64Aligned() (uint64, error) {
	if err := p.align(8); err != nil {
		return 0, err
	}
	if p.pos+8 > len(p.data) {
		return 0, errors.New("tsaf: unexpected EOF")
	}
	v := binary.LittleEndian.Uint64(p.data[p.pos : p.pos+8])
	p.pos += 8
	return v, nil
}

func (p *tsafParser) readCString() (string, error) {
	for i := p.pos; i < len(p.data); i++ {
		if p.data[i] == 0 {
			s := string(p.data[p.pos:i])
			p.pos = i + 1
			p.strs = append(p.strs, s)
			return s, nil
		}
	}
	return "", errors.New("tsaf: unterminated string")
}

func (p *tsafParser) readVal(isRoot bool, depth int) (any, error) {
	if depth > tsafMaxDepth {
		return nil, errors.New("tsaf: max nesting depth exceeded")
	}
	tag, err := p.readByte()
	if err != nil {
		return nil, err
	}
	switch tag {
	case 0x00:
		return tsafEnd{}, nil
	case 0x02:
		idx, err := p.readByte()
		if err != nil {
			return nil, err
		}
		if int(idx) >= len(p.vals) {
			return nil, fmt.Errorf("tsaf: val ref %d out of range", idx)
		}
		return p.vals[idx], nil
	case 0x05:
		idx, err := p.readByte()
		if err != nil {
			return nil, err
		}
		if int(idx) >= len(p.strs) {
			return nil, fmt.Errorf("tsaf: str ref %d out of range", idx)
		}
		return p.strs[idx], nil
	case 0x06:
		idx, err := p.readU16()
		if err != nil {
			return nil, err
		}
		if int(idx) >= len(p.strs) {
			return nil, fmt.Errorf("tsaf: str16 ref %d out of range", idx)
		}
		return p.strs[idx], nil
	case 0x08:
		return p.readCString()
	case 0x0a, 0x0b, 0x0c, 0x19, 0x1a:
		cnt, err := p.readU32Aligned()
		if err != nil {
			return nil, err
		}
		if uint64(cnt) > uint64(len(p.data)-p.pos) {
			return nil, fmt.Errorf("tsaf: array count %d exceeds remaining bytes", cnt)
		}
		arr := make([]any, 0, cnt)
		for i := uint32(0); i < cnt; i++ {
			elem, err := p.readVal(false, depth+1)
			if err != nil {
				return nil, err
			}
			arr = append(arr, elem)
		}
		if tag != 0x1a {
			p.vals = append(p.vals, arr)
		}
		return arr, nil
	case 0x0d:
		return false, nil
	case 0x0e:
		return true, nil
	case 0x0f:
		b, err := p.readByte()
		if err != nil {
			return nil, err
		}
		return int64(int8(b)), nil
	case 0x10:
		if err := p.align(2); err != nil {
			return nil, err
		}
		v, err := p.readU16()
		if err != nil {
			return nil, err
		}
		return int64(int16(v)), nil
	case 0x11:
		v, err := p.readU32Aligned()
		if err != nil {
			return nil, err
		}
		return int64(int32(v)), nil
	case 0x12:
		v, err := p.readU64Aligned()
		if err != nil {
			return nil, err
		}
		return int64(v), nil
	case 0x13:
		v, err := p.readU32Aligned()
		if err != nil {
			return nil, err
		}
		return float64(math.Float32frombits(v)), nil
	case 0x14, 0x30:
		v, err := p.readU64Aligned()
		if err != nil {
			return nil, err
		}
		f := math.Float64frombits(v)
		if tag == 0x30 {
			p.vals = append(p.vals, f)
		}
		return f, nil
	case 0x15:
		ln, err := p.readU32Aligned()
		if err != nil {
			return nil, err
		}
		if uint64(ln) > uint64(len(p.data)-p.pos) {
			return nil, errors.New("tsaf: data length exceeds remaining bytes")
		}
		raw := p.data[p.pos : p.pos+int(ln)]
		p.pos += int(ln)
		if err := p.align(4); err != nil {
			return nil, err
		}
		p.vals = append(p.vals, raw)
		return raw, nil
	case 0x16:
		return nil, nil
	case 0x21:
		u, err := p.readVal(false, depth+1)
		if err != nil {
			return nil, err
		}
		if _, err := p.readVal(false, depth+1); err != nil {
			return nil, err
		}
		p.vals = append(p.vals, u)
		return u, nil
	case 0x2b:
		cls, err := p.readVal(false, depth+1)
		if err != nil {
			return nil, err
		}
		obj := map[string]any{"__class__": cls}
		if !isRoot {
			p.vals = append(p.vals, obj)
		}
		for {
			v, err := p.readVal(false, depth+1)
			if err != nil {
				return nil, err
			}
			if _, ok := v.(tsafEnd); ok {
				break
			}
			kRaw, err := p.readVal(false, depth+1)
			if err != nil {
				return nil, err
			}
			k, ok := kRaw.(string)
			if !ok {
				return nil, fmt.Errorf("tsaf: expected string key, got %T", kRaw)
			}
			obj[k] = v
		}
		return obj, nil
	case 0x2d:
		return int64(1), nil
	case 0x2e:
		return int64(0), nil
	default:
		return nil, fmt.Errorf("tsaf: unknown tag 0x%02x at 0x%x", tag, p.pos-1)
	}
}

func tsafString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func tsafFloat(m map[string]any, key string) float64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	default:
		return 0
	}
}

func tsafInt(m map[string]any, key string) (int, bool) {
	if m == nil {
		return 0, false
	}
	switch v := m[key].(type) {
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

func tsafStringSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[key].([]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// readYapDatabaseLibrary reads djay Pro 6.0+ YapDatabase (`yap2`/`database2`)
// libraries whose records are serialized as TSAF blobs.
func readYapDatabaseLibrary(ctx context.Context, db *sql.DB, mountRoot, dbPath string) (*Library, error) {
	const query = `SELECT collection, key, data FROM database2
		WHERE collection IN (
			'mediaArtists',
			'mediaAlbums',
			'localMediaItemLocations',
			'mediaItemAnalyzedData',
			'mediaItems',
			'mediaItemPlaylistItems',
			'mediaItemPlaylists'
		)`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	artists := make(map[string]string)
	albums := make(map[string]string)
	locations := make(map[string][]string)
	analyzed := make(map[string]map[string]any)
	mediaItems := make(map[string]map[string]any)
	playlistItems := make(map[string]map[string]any)
	var rawPlaylists []struct {
		key  string
		data map[string]any
	}

	for rows.Next() {
		var col, key string
		var blob []byte
		if err := rows.Scan(&col, &key, &blob); err != nil {
			return nil, err
		}
		if len(blob) == 0 {
			continue
		}
		obj, err := parseTSAF(blob)
		if err != nil {
			continue
		}
		switch col {
		case "mediaArtists":
			if name := tsafString(obj, "name"); name != "" {
				artists[key] = name
			}
		case "mediaAlbums":
			if name := tsafString(obj, "name"); name != "" {
				albums[key] = name
			}
		case "localMediaItemLocations":
			if uris := tsafStringSlice(obj, "sourceURIs"); len(uris) > 0 {
				locations[key] = uris
			}
		case "mediaItemAnalyzedData":
			analyzed[key] = obj
		case "mediaItems":
			mediaItems[key] = obj
		case "mediaItemPlaylistItems":
			playlistItems[key] = obj
		case "mediaItemPlaylists":
			rawPlaylists = append(rawPlaylists, struct {
				key  string
				data map[string]any
			}{key: key, data: obj})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tracksByID := make(map[string]*Track)
	allTracks := make([]Track, 0, len(mediaItems))

	itemKeys := make([]string, 0, len(mediaItems))
	for k := range mediaItems {
		itemKeys = append(itemKeys, k)
	}
	sort.Strings(itemKeys)

	for _, id := range itemKeys {
		item := mediaItems[id]
		uris := locations[id]
		var absPath, relPath string
		var resolved bool
		for _, uri := range uris {
			if a, r, ok := resolveTrackPath(mountRoot, uri); ok {
				absPath, relPath, resolved = a, r, true
				break
			}
		}
		if !resolved {
			continue
		}

		titleID, _ := item["titleID"].(map[string]any)
		title := tsafString(item, "title")
		if title == "" {
			title = tsafString(titleID, "title")
		}
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(absPath), filepath.Ext(absPath))
		}

		artist := tsafString(titleID, "artist")
		if artist == "" {
			var artistNames []string
			for _, aID := range tsafStringSlice(item, "artistUUIDs") {
				if name := artists[aID]; name != "" {
					artistNames = append(artistNames, name)
				}
			}
			artist = strings.Join(artistNames, ", ")
		}

		album := albums[tsafString(item, "albumUUID")]
		ana := analyzed[id]

		bpm := tsafFloat(item, "bpm")
		if bpm <= 0 {
			bpm = tsafFloat(ana, "bpm")
		}
		dur := tsafFloat(item, "duration")
		if dur <= 0 {
			dur = tsafFloat(titleID, "duration")
		}

		keyIdx, hasKey := tsafInt(ana, "keySignatureIndex")
		if !hasKey {
			keyIdx, hasKey = tsafInt(item, "musicalKeySignatureIndex")
		}

		tr := &Track{
			ID:           id,
			Title:        title,
			Artist:       artist,
			Album:        album,
			Key:          camelotFromKeyIndex(keyIdx, hasKey),
			BPM:          bpm,
			DurationSec:  dur,
			RelativePath: relPath,
			AbsPath:      absPath,
		}
		tracksByID[id] = tr
		allTracks = append(allTracks, *tr)
	}

	// Fallback map in case a playlist omits itemUUIDs.
	itemsByPlaylist := make(map[string][]string)
	for _, pi := range playlistItems {
		plID := tsafString(pi, "playlistUUID")
		mID := tsafString(pi, "mediaItemUUID")
		if plID != "" && mID != "" {
			itemsByPlaylist[plID] = append(itemsByPlaylist[plID], mID)
		}
	}

	var playlists []Playlist
	for _, rp := range rawPlaylists {
		plObj := rp.data
		plID := tsafString(plObj, "uuid")
		if plID == "" {
			plID = rp.key
		}
		if plID == "mediaItemPlaylist-root" {
			continue
		}
		itemUUIDs := tsafStringSlice(plObj, "itemUUIDs")
		childUUIDs := tsafStringSlice(plObj, "childUUIDs")
		plType, hasType := tsafInt(plObj, "type")
		// Folder / root container playlists have type == 1 or childUUIDs without items.
		if (hasType && plType == 1) || (len(childUUIDs) > 0 && len(itemUUIDs) == 0) {
			continue
		}

		name := tsafString(plObj, "name")
		if name == "" {
			name = fmt.Sprintf("Playlist %s", plID)
		}

		var plTracks []Track
		if len(itemUUIDs) > 0 {
			for _, itemUUID := range itemUUIDs {
				pi := playlistItems[itemUUID]
				mID := tsafString(pi, "mediaItemUUID")
				if tr := tracksByID[mID]; tr != nil {
					plTracks = append(plTracks, *tr)
				}
			}
		} else {
			for _, mID := range itemsByPlaylist[plID] {
				if tr := tracksByID[mID]; tr != nil {
					plTracks = append(plTracks, *tr)
				}
			}
		}

		playlists = append(playlists, Playlist{
			ID:     plID,
			Name:   name,
			Tracks: plTracks,
		})
	}
	sort.Slice(playlists, func(i, j int) bool {
		if playlists[i].Name != playlists[j].Name {
			return playlists[i].Name < playlists[j].Name
		}
		return playlists[i].ID < playlists[j].ID
	})

	return &Library{
		Name:      filepath.Base(filepath.Dir(dbPath)),
		Path:      dbPath,
		Playlists: playlists,
		Tracks:    allTracks,
	}, nil
}
