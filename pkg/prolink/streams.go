package prolink

// The unit's streaming songs as a medium of their own: the SD slot of our player. A player that has a USB stick and an SD card
// shows both on the link (S15b of Deep Symmetry's captures), so the lists stand beside any stick, a rekordbox one too, nothing
// about them is written to the DJ's stick, and they can change while a player looks at them: it asks for a list each time it
// opens one. The songs are files of a small tree made here, served over NFS as "/B/", an audio file while it still comes in.

import (
	"errors"
	"io"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

// Streams is where those songs come from.
type Streams interface {
	// Library is the songs and lists now: the same pointer until one of them changes, nil while there is nothing to offer.
	// A song's Path is its place in the tree ("/Contents/SoundCloud/Artist - Title.mp3").
	Library() *rekordbox.Library
	// Analysis is a song's grid, waveforms and cues on rekordbox's timeline of its file, nil while there are none. It may
	// wait that long for one that is being made.
	Analysis(id uint32, wait time.Duration) *rekordbox.Analysis
	// Cover is the picture with this artwork id, nil without one.
	Cover(id uint32) []byte
	// Opened says that a player looks at a list, Loading that it takes a song: what it takes goes before everything else.
	Opened(list uint32)
	Loading(id uint32)
	// Open is a song's audio. It answers at once, with the size the whole file will have.
	Open(id uint32) (StreamAudio, error)
}

// StreamAudio is one song's audio file, all of it or as far as it has come in.
type StreamAudio interface {
	Size() int64
	ModTime() time.Time
	// ReadAt waits up to that long for bytes that are not there yet; ErrNotYet when they do not come.
	ReadAt(p []byte, off int64, wait time.Duration) (int, error)
}

// ErrNotYet is the answer for audio that is still on its way.
var ErrNotYet = errors.New("prolink: this part of the song is not here yet")

// streamTree is the files and folders of one Library of Streams.
type streamTree struct {
	lib   *rekordbox.Library
	dirs  map[string][]string // folder -> names in it, sorted
	files map[string]streamNode
	made  time.Time

	mu  sync.Mutex
	pdb []byte
	// the analysis files made last: a player reads them in pieces
	of            *rekordbox.Analysis
	dat, ext, two []byte
}

type streamNode struct {
	kind byte // 'a' audio, 'd' .DAT, 'e' .EXT, '2' .2EX, 'c' cover, 'p' export.pdb
	id   uint32
}

const streamPDB = "PIONEER/rekordbox/export.pdb"

func newStreamTree(lib *rekordbox.Library) *streamTree {
	t := &streamTree{lib: lib, dirs: map[string][]string{"": nil}, files: map[string]streamNode{}, made: time.Now()}
	add := func(p string, n streamNode) {
		p = strings.TrimPrefix(path.Clean("/"+p), "/")
		if _, there := t.files[p]; p == "" || there {
			return
		}
		t.files[p] = n
		for p != "" {
			dir, name := path.Split(p)
			dir = strings.TrimSuffix(dir, "/")
			_, known := t.dirs[dir]
			t.dirs[dir] = append(t.dirs[dir], name)
			if known {
				return
			}
			p = dir
		}
	}
	add(streamPDB, streamNode{kind: 'p'})
	for _, tr := range lib.Tracks {
		add(tr.Path, streamNode{'a', tr.ID})
		if base := strings.TrimSuffix(tr.AnalysisPath, path.Ext(tr.AnalysisPath)); base != "" {
			add(base+".DAT", streamNode{'d', tr.ID})
			add(base+".EXT", streamNode{'e', tr.ID})
			add(base+".2EX", streamNode{'2', tr.ID})
		}
	}
	for id, p := range lib.Artwork {
		add(p, streamNode{'c', id})
		add(strings.TrimSuffix(p, path.Ext(p))+"_m"+path.Ext(p), streamNode{'c', id})
	}
	for dir := range t.dirs {
		sort.Strings(t.dirs[dir])
	}
	return t
}

// streamFiles serves a Streams as files. It is a Streams itself: the one the whole export works with.
type streamFiles struct {
	Streams
	mu   sync.Mutex
	tree *streamTree
	// open is the songs that players read, by the path in their handles: every READ of a load reads the same file, also after a better one
	// took its place or the DJ deleted the song. A new LOOKUP goes by the tree.
	open  map[string]*openAudio
	sweep *time.Timer // while a song is open
}

type openAudio struct {
	StreamAudio
	id   uint32
	used time.Time
}

const (
	// streamOpenKept is how long a song stays open after the last READ of it, or after the last status of a player that has it loaded: a
	// player that is paused reads nothing. NFS knows no close.
	streamOpenKept  = 2 * time.Minute
	streamOpenSweep = 20 * time.Second
)

// Library is the songs as they are now. The card does not go while a player still reads from it: it stays with the last songs there were,
// and a player that asks for one of those anew is told that it is gone.
func (f *streamFiles) Library() *rekordbox.Library {
	if lib := f.Streams.Library(); lib != nil {
		return lib
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tree != nil && len(f.open) > 0 {
		return f.tree.lib
	}
	return nil
}

// SongOf is the song in a file that one of our decks plays, where the Streams can tell.
func (f *streamFiles) SongOf(file string) uint32 {
	if of, ok := f.Streams.(interface{ SongOf(file string) uint32 }); ok {
		return of.SongOf(file)
	}
	return 0
}

func (f *streamFiles) current() *streamTree {
	lib := f.Library()
	if lib == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tree == nil || f.tree.lib != lib {
		f.tree = newStreamTree(lib)
	}
	return f.tree
}

type streamInfo struct {
	dir  bool
	size int64
	mod  time.Time
}

// lookup finds one name in a folder, whatever its case.
func (f *streamFiles) lookup(dir, name string) (string, bool) {
	t := f.current()
	if t == nil {
		return "", false
	}
	names, ok := t.dirs[dir]
	if !ok {
		return "", false
	}
	for _, exact := range []bool{true, false} {
		for _, n := range names {
			if n == name || !exact && strings.EqualFold(n, name) {
				return path.Join(dir, n), true
			}
		}
	}
	return "", false
}

// opened is the song behind a handle that a player has read from, whatever became of the song since; nil: nobody has it open.
func (f *streamFiles) opened(p string) StreamAudio {
	f.mu.Lock()
	defer f.mu.Unlock()
	if o := f.open[p]; o != nil {
		o.used = time.Now()
		return o.StreamAudio
	}
	return nil
}

func (f *streamFiles) audio(p string, id uint32) (StreamAudio, error) {
	if a := f.opened(p); a != nil {
		return a, nil
	}
	a, err := f.Open(id)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if o := f.open[p]; o != nil { // another request was quicker
		closeAudio(a)
		return o.StreamAudio, nil
	}
	if f.open == nil {
		f.open = map[string]*openAudio{}
	}
	f.open[p] = &openAudio{a, id, time.Now()}
	if f.sweep == nil {
		f.sweep = time.AfterFunc(streamOpenSweep, f.letGo)
	}
	return a, nil
}

func closeAudio(a StreamAudio) {
	if c, ok := a.(io.Closer); ok {
		c.Close()
	}
}

// loaded: a player says that it has this song of ours loaded.
func (f *streamFiles) loaded(id uint32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.open {
		if o.id == id {
			o.used = time.Now()
		}
	}
}

// letGo closes what no player has any more.
func (f *streamFiles) letGo() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for p, o := range f.open {
		if time.Since(o.used) > streamOpenKept {
			delete(f.open, p)
			closeAudio(o.StreamAudio)
		}
	}
	if f.sweep = nil; len(f.open) > 0 {
		f.sweep = time.AfterFunc(streamOpenSweep, f.letGo)
	}
}

// release lets go of every open song.
func (f *streamFiles) release() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, o := range f.open {
		closeAudio(o.StreamAudio)
	}
	if f.open = nil; f.sweep != nil {
		f.sweep.Stop()
		f.sweep = nil
	}
}

// file is the content of what is made here: the analysis files, covers and export.pdb; nil for a song's audio.
func (f *streamFiles) file(t *streamTree, p string, n streamNode, wait time.Duration) ([]byte, error) {
	switch n.kind {
	case 'p':
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.pdb == nil {
			b, err := buildPDB(t.lib.Tracks, t.lib.Playlists)
			if err != nil {
				return nil, err
			}
			t.pdb = b
		}
		return t.pdb, nil
	case 'c':
		return playerCover(f.Cover(n.id), strings.HasSuffix(strings.TrimSuffix(p, path.Ext(p)), "_m")), nil
	}
	a := f.Analysis(n.id, min(wait, streamAnalysisWait))
	if a == nil {
		return nil, ErrNotYet
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.of != a {
		song := ""
		for _, tr := range t.lib.Tracks {
			if tr.ID == n.id {
				song = tr.Path
				break
			}
		}
		dat, ext, two, err := analysisFiles(song, a)
		if err != nil {
			return nil, err
		}
		t.of, t.dat, t.ext, t.two = a, dat, ext, two
	}
	return map[byte][]byte{'d': t.dat, 'e': t.ext, '2': t.two}[n.kind], nil
}

// stat returns ErrNotYet for a file that is still being made and did not come within wait.
func (f *streamFiles) stat(p string, wait time.Duration) (streamInfo, uint32, error) {
	if a := f.opened(p); a != nil {
		return streamInfo{size: a.Size(), mod: a.ModTime()}, nfsOK, nil
	}
	t := f.current()
	if t == nil {
		return streamInfo{}, nfsStale, nil
	}
	if _, ok := t.dirs[p]; ok {
		return streamInfo{dir: true, mod: t.made}, nfsOK, nil
	}
	n, ok := t.files[p]
	if !ok {
		return streamInfo{}, nfsNoEnt, nil
	}
	if n.kind == 'a' {
		a, err := f.audio(p, n.id)
		if err != nil {
			return streamInfo{}, nfsNoEnt, nil
		}
		return streamInfo{size: a.Size(), mod: a.ModTime()}, nfsOK, nil
	}
	b, err := f.file(t, p, n, wait)
	if errors.Is(err, ErrNotYet) {
		return streamInfo{}, nfsNoEnt, ErrNotYet
	}
	if err != nil || len(b) == 0 {
		return streamInfo{}, nfsNoEnt, nil
	}
	return streamInfo{size: int64(len(b)), mod: t.made}, nfsOK, nil
}

// read returns ErrNotYet for audio that did not come within wait.
func (f *streamFiles) read(p string, off int64, count int, wait time.Duration) ([]byte, uint32, error) {
	a := f.opened(p)
	if a == nil {
		t := f.current()
		if t == nil {
			return nil, nfsStale, nil
		}
		n, ok := t.files[p]
		if !ok {
			return nil, nfsNoEnt, nil
		}
		if n.kind != 'a' {
			b, err := f.file(t, p, n, wait)
			if err != nil {
				return nil, nfsIO, nil
			}
			from := min(off, int64(len(b)))
			return b[from:min(from+int64(count), int64(len(b)))], nfsOK, nil
		}
		var err error
		if a, err = f.audio(p, n.id); err != nil {
			return nil, nfsIO, nil
		}
	}
	if off >= a.Size() {
		return nil, nfsOK, nil
	}
	b := make([]byte, min(int64(count), a.Size()-off))
	got, err := a.ReadAt(b, off, wait)
	switch {
	case err == nil || errors.Is(err, io.EOF):
		return b[:got], nfsOK, nil
	case errors.Is(err, ErrNotYet):
		return nil, nfsIO, ErrNotYet
	}
	return nil, nfsIO, nil
}
