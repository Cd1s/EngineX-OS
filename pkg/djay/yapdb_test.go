package djay

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

type tsafBuilder struct {
	buf bytes.Buffer
}

func newTSAFDict(fields map[string]func(*tsafBuilder)) []byte {
	var b tsafBuilder
	b.buf.WriteString("TSAF")
	b.writeU32(2)
	b.writeU32(0)
	b.writeU32(0)
	b.writeU32(0)
	b.buf.WriteByte(0x2b) // root dict
	b.writeString("NSDictionary")
	for k, writeVal := range fields {
		writeVal(&b)
		b.writeString(k)
	}
	b.buf.WriteByte(0x00) // tsafEnd
	return b.buf.Bytes()
}

func (b *tsafBuilder) align(n int) {
	for b.buf.Len()%n != 0 {
		b.buf.WriteByte(0)
	}
}

func (b *tsafBuilder) writeU16(v uint16) {
	var tmp [2]byte
	binary.LittleEndian.PutUint16(tmp[:], v)
	b.buf.Write(tmp[:])
}

func (b *tsafBuilder) writeU32(v uint32) {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	b.buf.Write(tmp[:])
}

func (b *tsafBuilder) writeU64(v uint64) {
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], v)
	b.buf.Write(tmp[:])
}

func (b *tsafBuilder) writeString(s string) {
	b.buf.WriteByte(0x08)
	b.buf.WriteString(s)
	b.buf.WriteByte(0)
}

func (b *tsafBuilder) writeStringArray(items []string) {
	b.buf.WriteByte(0x0a)
	b.align(4)
	b.writeU32(uint32(len(items)))
	for _, s := range items {
		b.writeString(s)
	}
}

func (b *tsafBuilder) writeInt32(v int32) {
	b.buf.WriteByte(0x11)
	b.align(4)
	b.writeU32(uint32(v))
}

func (b *tsafBuilder) writeFloat64(v float64) {
	b.buf.WriteByte(0x14)
	b.align(8)
	b.writeU64(math.Float64bits(v))
}

func (b *tsafBuilder) writeData(raw []byte) {
	b.buf.WriteByte(0x15)
	b.align(4)
	b.writeU32(uint32(len(raw)))
	b.buf.Write(raw)
	b.align(4)
}

func (b *tsafBuilder) writeNestedDict(fields map[string]func(*tsafBuilder)) {
	b.buf.WriteByte(0x2b)
	b.writeString("NSDictionary")
	for k, writeVal := range fields {
		writeVal(b)
		b.writeString(k)
	}
	b.buf.WriteByte(0x00)
}

func TestParseTSAFPrimitivesAndContainers(t *testing.T) {
	blob := newTSAFDict(map[string]func(*tsafBuilder){
		"title": func(b *tsafBuilder) { b.writeString("Test Track") },
		"bpm":   func(b *tsafBuilder) { b.writeFloat64(126.5) },
		"key":   func(b *tsafBuilder) { b.writeInt32(1) },
		"tags":  func(b *tsafBuilder) { b.writeStringArray([]string{"house", "club"}) },
		"raw":   func(b *tsafBuilder) { b.writeData([]byte{1, 2, 3}) },
		"nested": func(b *tsafBuilder) {
			b.writeNestedDict(map[string]func(*tsafBuilder){
				"artist": func(b *tsafBuilder) { b.writeString("Nested Artist") },
			})
		},
	})

	got, err := parseTSAF(blob)
	if err != nil {
		t.Fatalf("parseTSAF failed: %v", err)
	}
	if tsafString(got, "title") != "Test Track" {
		t.Fatalf("title = %q, want Test Track", tsafString(got, "title"))
	}
	if tsafFloat(got, "bpm") != 126.5 {
		t.Fatalf("bpm = %v, want 126.5", tsafFloat(got, "bpm"))
	}
	if idx, ok := tsafInt(got, "key"); !ok || idx != 1 {
		t.Fatalf("key = (%d, %v), want (1, true)", idx, ok)
	}
	if tags := tsafStringSlice(got, "tags"); len(tags) != 2 || tags[0] != "house" || tags[1] != "club" {
		t.Fatalf("tags = %v, want [house club]", tags)
	}
	nested, _ := got["nested"].(map[string]any)
	if tsafString(nested, "artist") != "Nested Artist" {
		t.Fatalf("nested.artist = %q, want Nested Artist", tsafString(nested, "artist"))
	}
}

func TestDjayDiscoverYapDatabaseMediaLibrary(t *testing.T) {
	mountRoot := t.TempDir()
	libDir := filepath.Join(mountRoot, "djay Media Library.djayMediaLibrary")
	audioDir := filepath.Join(mountRoot, "Music", "Set")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(audioDir, 0o755); err != nil {
		t.Fatal(err)
	}

	track1Path := filepath.Join(audioDir, "Track One.mp3")
	track2Path := filepath.Join(audioDir, "Track Two.flac")
	for _, p := range []string{track1Path, track2Path} {
		if err := os.WriteFile(p, []byte("dummy"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	dbPath := filepath.Join(libDir, "MediaLibrary.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE yap2 (extension TEXT, key TEXT, data BLOB);
		CREATE TABLE database2 (rowid INTEGER PRIMARY KEY, collection TEXT, key TEXT, data BLOB, metadata BLOB);
	`)
	if err != nil {
		t.Fatal(err)
	}

	insert := func(col, key string, blob []byte) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO database2 (collection, key, data) VALUES (?, ?, ?)`, col, key, blob); err != nil {
			t.Fatal(err)
		}
	}

	insert("mediaArtists", "art-1", newTSAFDict(map[string]func(*tsafBuilder){
		"name": func(b *tsafBuilder) { b.writeString("DJ Alpha") },
	}))
	insert("mediaAlbums", "alb-1", newTSAFDict(map[string]func(*tsafBuilder){
		"name": func(b *tsafBuilder) { b.writeString("Club EP") },
	}))
	insert("localMediaItemLocations", "item-1", newTSAFDict(map[string]func(*tsafBuilder){
		"sourceURIs": func(b *tsafBuilder) {
			b.writeStringArray([]string{"file:///Volumes/MYUSB/Music/Set/Track%20One.mp3"})
		},
	}))
	insert("localMediaItemLocations", "item-2", newTSAFDict(map[string]func(*tsafBuilder){
		"sourceURIs": func(b *tsafBuilder) {
			b.writeStringArray([]string{"file:///Volumes/MYUSB/Music/Set/Track%20Two.flac"})
		},
	}))
	insert("mediaItemAnalyzedData", "item-1", newTSAFDict(map[string]func(*tsafBuilder){
		"bpm":               func(b *tsafBuilder) { b.writeFloat64(126.0) },
		"keySignatureIndex": func(b *tsafBuilder) { b.writeInt32(0) }, // 8B
	}))
	insert("mediaItems", "item-1", newTSAFDict(map[string]func(*tsafBuilder){
		"title":     func(b *tsafBuilder) { b.writeString("Track One") },
		"albumUUID": func(b *tsafBuilder) { b.writeString("alb-1") },
		"artistUUIDs": func(b *tsafBuilder) {
			b.writeStringArray([]string{"art-1"})
		},
		"duration": func(b *tsafBuilder) { b.writeFloat64(210.5) },
	}))
	insert("mediaItems", "item-2", newTSAFDict(map[string]func(*tsafBuilder){
		"bpm":                      func(b *tsafBuilder) { b.writeFloat64(128.0) },
		"musicalKeySignatureIndex": func(b *tsafBuilder) { b.writeInt32(9) }, // 12A
		"titleID": func(b *tsafBuilder) {
			b.writeNestedDict(map[string]func(*tsafBuilder){
				"title":    func(b *tsafBuilder) { b.writeString("Track Two") },
				"artist":   func(b *tsafBuilder) { b.writeString("DJ Beta") },
				"duration": func(b *tsafBuilder) { b.writeFloat64(300.0) },
			})
		},
	}))
	// Malformed blob should be skipped gracefully without failing library discovery.
	insert("mediaItems", "bad-item", []byte("not-tsaf"))

	insert("mediaItemPlaylistItems", "pi-1", newTSAFDict(map[string]func(*tsafBuilder){
		"playlistUUID":  func(b *tsafBuilder) { b.writeString("pl-1") },
		"mediaItemUUID": func(b *tsafBuilder) { b.writeString("item-2") },
	}))
	insert("mediaItemPlaylistItems", "pi-2", newTSAFDict(map[string]func(*tsafBuilder){
		"playlistUUID":  func(b *tsafBuilder) { b.writeString("pl-1") },
		"mediaItemUUID": func(b *tsafBuilder) { b.writeString("item-1") },
	}))
	insert("mediaItemPlaylists", "mediaItemPlaylist-root", newTSAFDict(map[string]func(*tsafBuilder){
		"uuid":       func(b *tsafBuilder) { b.writeString("mediaItemPlaylist-root") },
		"type":       func(b *tsafBuilder) { b.writeInt32(1) },
		"childUUIDs": func(b *tsafBuilder) { b.writeStringArray([]string{"pl-1"}) },
	}))
	insert("mediaItemPlaylists", "pl-1", newTSAFDict(map[string]func(*tsafBuilder){
		"uuid":      func(b *tsafBuilder) { b.writeString("pl-1") },
		"name":      func(b *tsafBuilder) { b.writeString("Warmup") },
		"itemUUIDs": func(b *tsafBuilder) { b.writeStringArray([]string{"pi-1", "pi-2"}) },
	}))
	insert("mediaItemPlaylists", "pl-fallback", newTSAFDict(map[string]func(*tsafBuilder){
		"uuid": func(b *tsafBuilder) { b.writeString("pl-1") },
		"name": func(b *tsafBuilder) { b.writeString("Fallback Order") },
	}))

	libs, err := Discover(mountRoot)
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	if len(libs) != 1 {
		t.Fatalf("len(libs) = %d, want 1", len(libs))
	}
	lib := libs[0]
	if len(lib.Tracks) != 2 {
		t.Fatalf("len(lib.Tracks) = %d, want 2", len(lib.Tracks))
	}
	if lib.Tracks[0].Title != "Track One" || lib.Tracks[0].Artist != "DJ Alpha" || lib.Tracks[0].Album != "Club EP" || lib.Tracks[0].Key != "8B" || lib.Tracks[0].BPM != 126.0 {
		t.Fatalf("unexpected track[0]: %+v", lib.Tracks[0])
	}
	if lib.Tracks[1].Title != "Track Two" || lib.Tracks[1].Artist != "DJ Beta" || lib.Tracks[1].Key != "12A" || lib.Tracks[1].BPM != 128.0 {
		t.Fatalf("unexpected track[1]: %+v", lib.Tracks[1])
	}
	if len(lib.Playlists) != 2 {
		t.Fatalf("len(lib.Playlists) = %d, want 2", len(lib.Playlists))
	}
	// Sorted alphabetically: "Fallback Order", then "Warmup".
	warmup := lib.Playlists[1]
	if warmup.Name != "Warmup" || len(warmup.Tracks) != 2 {
		t.Fatalf("unexpected Warmup playlist: %+v", warmup)
	}
	if warmup.Tracks[0].ID != "item-2" || warmup.Tracks[1].ID != "item-1" {
		t.Fatalf("Warmup order = [%s, %s], want [item-2, item-1]", warmup.Tracks[0].ID, warmup.Tracks[1].ID)
	}
}

func TestParseTSAFMalformedAndEdgeCases(t *testing.T) {
	header := func() []byte {
		var b tsafBuilder
		b.buf.WriteString("TSAF")
		b.writeU32(2)
		b.writeU32(0)
		b.writeU32(0)
		b.writeU32(0)
		return b.buf.Bytes()
	}

	makeBlob := func(body ...byte) []byte {
		out := header()
		return append(out, body...)
	}

	cases := []struct {
		name string
		blob []byte
	}{
		{
			name: "oversized array count 0x80000000",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				b.buf.WriteByte(0x2b)
				b.writeString("NSDictionary")
				b.buf.WriteByte(0x0a)
				b.align(4)
				b.writeU32(0x80000000)
				return b.buf.Bytes()
			}(),
		},
		{
			name: "oversized data length 0x80000000",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				b.buf.WriteByte(0x2b)
				b.writeString("NSDictionary")
				b.buf.WriteByte(0x15)
				b.align(4)
				b.writeU32(0x80000000)
				return b.buf.Bytes()
			}(),
		},
		{
			name: "out-of-range str ref 0x05",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				b.buf.WriteByte(0x2b)
				b.buf.WriteByte(0x05)
				b.buf.WriteByte(0x7f)
				return b.buf.Bytes()
			}(),
		},
		{
			name: "out-of-range val ref 0x02",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				b.buf.WriteByte(0x2b)
				b.writeString("NSDictionary")
				b.buf.WriteByte(0x02)
				b.buf.WriteByte(0x7f)
				return b.buf.Bytes()
			}(),
		},
		{
			name: "non-string dict key",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				b.buf.WriteByte(0x2b)
				b.writeString("NSDictionary")
				b.writeInt32(42)
				b.writeInt32(99)
				b.buf.WriteByte(0x00)
				return b.buf.Bytes()
			}(),
		},
		{
			name: "unknown tag",
			blob: makeBlob(0x7f),
		},
		{
			name: "max nesting depth exceeded",
			blob: func() []byte {
				var b tsafBuilder
				b.buf.Write(header())
				for i := 0; i < tsafMaxDepth+5; i++ {
					b.buf.WriteByte(0x0a)
					b.align(4)
					b.writeU32(1)
				}
				return b.buf.Bytes()
			}(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseTSAF(tc.blob); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
