package prolink

// Read-only dbserver subset for browsing one USB export. Wire references:
// https://djl-analysis.deepsymmetry.org/djl-analysis/track_metadata.html
// https://djl-analysis.deepsymmetry.org/djl-analysis/menus.html

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/Cd1s/EngineX-OS/pkg/rekordbox"
)

const dbMagic uint32 = 0x872349ae

type dbField struct {
	tag  byte
	n    uint32
	data []byte
}

func dbNumber(n uint32) dbField { return dbField{tag: 0x11, n: n} }
func dbString(s string) dbField {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2*(len(u)+1))
	for i, n := range u {
		binary.BigEndian.PutUint16(b[2*i:], n)
	}
	return dbField{tag: 0x26, data: b}
}
func (f dbField) text() string {
	u := make([]uint16, len(f.data)/2)
	for i := range u {
		u[i] = binary.BigEndian.Uint16(f.data[2*i:])
	}
	return strings.TrimSuffix(string(utf16.Decode(u)), "\x00")
}
func (f dbField) argumentTag() byte {
	switch f.tag {
	case 0x11:
		return 6
	case 0x26:
		return 2
	case 0x14:
		return 3
	}
	return 0
}
func (f dbField) appendTo(b []byte) []byte {
	b = append(b, f.tag)
	switch f.tag {
	case 0x0f:
		return append(b, byte(f.n))
	case 0x10:
		return binary.BigEndian.AppendUint16(b, uint16(f.n))
	case 0x11:
		return binary.BigEndian.AppendUint32(b, f.n)
	default:
		n := len(f.data)
		if f.tag == 0x26 {
			n /= 2
		}
		b = binary.BigEndian.AppendUint32(b, uint32(n))
		return append(b, f.data...)
	}
}
func readDBField(r io.Reader) (dbField, error) { return readDBFieldMax(r, 65536) }

// readDBFieldMax reads a field whose blob may hold up to maxBlob bytes: rekordbox sends
// analysis data of hundreds of KiB, where a deck's client has no reason to send more than 64 KiB.
func readDBFieldMax(r io.Reader, maxBlob uint32) (dbField, error) {
	var head [5]byte
	if _, err := io.ReadFull(r, head[:1]); err != nil {
		return dbField{}, err
	}
	f := dbField{tag: head[0]}
	n := 4
	switch f.tag {
	case 0x0f:
		n = 1
	case 0x10:
		n = 2
	case 0x11, 0x14, 0x26:
	default:
		return f, errors.New("prolink: invalid dbserver field")
	}
	if _, err := io.ReadFull(r, head[1:n+1]); err != nil {
		return f, err
	}
	for _, b := range head[1 : n+1] {
		f.n = f.n<<8 | uint32(b)
	}
	if f.tag == 0x14 || f.tag == 0x26 {
		// Bound untrusted lengths before multiplying or allocating.
		if f.n > 65536 && (f.tag == 0x26 || f.n > maxBlob) {
			return f, errors.New("prolink: dbserver field too large")
		}
		n = int(f.n)
		if f.tag == 0x26 {
			n *= 2
		}
		f.data = make([]byte, n)
		if _, err := io.ReadFull(r, f.data); err != nil {
			return f, err
		}
		if f.tag == 0x26 && (n < 2 || f.data[n-1] != 0 || f.data[n-2] != 0) {
			return f, errors.New("prolink: unterminated dbserver string")
		}
	}
	return f, nil
}

type dbMessage struct {
	tx   uint32
	kind uint16
	args []dbField
}

func (m dbMessage) bytes() []byte {
	b := dbNumber(dbMagic).appendTo(nil)
	b = dbNumber(m.tx).appendTo(b)
	b = (dbField{tag: 0x10, n: uint32(m.kind)}).appendTo(b)
	b = (dbField{tag: 0x0f, n: uint32(len(m.args))}).appendTo(b)
	tags := make([]byte, max(12, len(m.args)))
	for i, f := range m.args {
		tags[i] = f.argumentTag()
	}
	b = (dbField{tag: 0x14, data: tags}).appendTo(b)
	for _, f := range m.args {
		if f.tag == 0x14 && len(f.data) == 0 {
			continue // an empty blob is left off the wire: a player reads the next field in its place
		}
		b = f.appendTo(b)
	}
	return b
}
func readDBMessage(r io.Reader) (dbMessage, error) { return readDBMessageMax(r, 65536) }

func readDBMessageMax(r io.Reader, maxBlob uint32) (dbMessage, error) {
	var h [5]dbField
	for i := range h {
		f, err := readDBFieldMax(r, maxBlob)
		if err != nil {
			return dbMessage{}, err
		}
		h[i] = f
	}
	// Players pad the tag list to 12; rekordbox sends exactly one tag per argument.
	if h[0].tag != 0x11 || h[0].n != dbMagic || h[1].tag != 0x11 || h[2].tag != 0x10 || h[3].tag != 0x0f || h[4].tag != 0x14 || len(h[4].data) < int(h[3].n) || len(h[4].data) > 32 {
		return dbMessage{}, errors.New("prolink: invalid dbserver header")
	}
	m := dbMessage{tx: h[1].n, kind: uint16(h[2].n)}
	for i := uint32(0); i < h[3].n; i++ {
		if h[4].data[i] == 3 && i > 0 && m.args[i-1].tag == 0x11 && m.args[i-1].n == 0 {
			m.args = append(m.args, dbField{tag: 0x14}) // an empty blob is left off the wire
			continue
		}
		f, err := readDBFieldMax(r, maxBlob)
		if err != nil {
			return m, err
		}
		if f.argumentTag() == 0 || f.argumentTag() != h[4].data[i] {
			return m, errors.New("prolink: mismatched dbserver argument tag")
		}
		m.args = append(m.args, f)
	}
	return m, nil
}

type dbItem struct {
	parent, id, kind, position, art uint32
	flags, keyID, bpm, last         uint32
	label, secondary, keyName       string
	cdj3000                         bool
}

func (i dbItem) fields() []dbField {
	a, b := dbString(i.label), dbString(i.secondary)
	fields := []dbField{dbNumber(i.parent), dbNumber(i.id), dbNumber(uint32(len(a.data))), a, dbNumber(uint32(len(b.data))), b, dbNumber(i.kind), dbNumber(i.flags), dbNumber(i.art), dbNumber(i.position), dbNumber(i.last), dbNumber(0)}
	if i.cdj3000 {
		key := dbString(i.keyName)
		fields = append(fields, dbNumber(i.keyID), dbNumber(uint32(len(key.data))), key, dbNumber(i.bpm))
	}
	return fields
}

// DBServer implements the TCP 12523 port query and dbserver on the same port.
// dbserver is not an ONC RPC program: the port query, rather than portmapper,
// tells a CDJ where to connect. Library is immutable while listening.
type DBServer struct {
	Library    *rekordbox.Library
	Root       string
	Number     func() byte                      // zero means probing, collision, or unavailable media
	Streams    Streams                          // the songs of our SD slot, nil: there is none
	Read       func(rel string) ([]byte, error) // a file of Root; nil: read it there
	mu         sync.Mutex
	listener   net.Listener
	clients    map[net.Conn]bool
	tracks     map[uint32]rekordbox.Track
	trackItems []dbItem
	streamed   *dbMedium // the last Library of Streams, prepared
	answers    answerCache
	wg         sync.WaitGroup
}

// dbMedium is one slot's library, prepared for the questions of a player.
type dbMedium struct {
	slot   byte
	lib    *rekordbox.Library
	tracks map[uint32]rekordbox.Track
	items  []dbItem // every song by title
	keys   map[string]uint32
	art    map[string]uint32
}

const (
	slotSD  = 2 // our streaming songs (Streams)
	slotUSB = 3 // the drive that is exported
)

func newDBMedium(slot byte, lib *rekordbox.Library) *dbMedium {
	m := &dbMedium{slot: slot, lib: lib, tracks: make(map[uint32]rekordbox.Track, len(lib.Tracks)), keys: make(map[string]uint32, len(lib.Keys)), art: make(map[string]uint32, len(lib.Artwork))}
	for id, name := range lib.Keys {
		if old, ok := m.keys[name]; !ok || id < old {
			m.keys[name] = id
		}
	}
	for id, path := range lib.Artwork {
		if old, ok := m.art[path]; !ok || id < old {
			m.art[path] = id
		}
	}
	m.items = make([]dbItem, 0, len(lib.Tracks))
	for _, t := range lib.Tracks {
		m.tracks[t.ID] = t
		m.items = append(m.items, m.item(t, 0))
	}
	sort.SliceStable(m.items, func(i, j int) bool {
		return strings.ToUpper(m.items[i].label) < strings.ToUpper(m.items[j].label)
	})
	return m
}

// medium is what our player has in slot; nil: nothing.
func (s *DBServer) medium(slot byte) *dbMedium {
	switch {
	case slot == slotUSB && s.Library != nil:
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.tracks == nil {
			m := newDBMedium(slotUSB, s.Library)
			s.tracks, s.trackItems = m.tracks, m.items
		}
		return &dbMedium{slot: slotUSB, lib: s.Library, tracks: s.tracks, items: s.trackItems}
	case slot == slotSD && s.Streams != nil:
		lib := s.Streams.Library()
		if lib == nil {
			return nil
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.streamed == nil || s.streamed.lib != lib {
			s.streamed = newDBMedium(slotSD, lib)
		}
		return s.streamed
	}
	return nil
}

// answerCache keeps the analyses asked for last: a player asks for one song's in half a dozen requests, and goes on asking after the
// stick was pulled while the song plays from memory.
type answerCache struct {
	mu   sync.Mutex
	keys []answerKey // the oldest first
	of   map[answerKey]*trackAnalysis
}

type answerKey struct {
	slot byte
	id   uint32
	path string
}

const answersKept = 8

func (c *answerCache) get(k answerKey) *trackAnalysis {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := c.of[k]
	if a != nil {
		c.keys = append(slices.DeleteFunc(c.keys, func(o answerKey) bool { return o == k }), k)
	}
	return a
}

func (c *answerCache) put(k answerKey, a *trackAnalysis) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.of == nil {
		c.of = map[answerKey]*trackAnalysis{}
	}
	c.keys = append(slices.DeleteFunc(c.keys, func(o answerKey) bool { return o == k }), k)
	c.of[k] = a
	for len(c.keys) > answersKept {
		delete(c.of, c.keys[0])
		c.keys = c.keys[1:]
	}
}

// streamAnalysisWait is how long an answer waits for a streamed song's analysis that is being made. The player shows its other lists
// meanwhile late, but it does not give up.
const streamAnalysisWait = 700 * time.Millisecond

// analysis is what the files of song t say, nil without any.
func (s *DBServer) analysis(m *dbMedium, t rekordbox.Track, wait time.Duration) *trackAnalysis {
	if m.slot == slotSD {
		a := s.Streams.Analysis(t.ID, wait)
		if a == nil {
			return nil
		}
		k := answerKey{m.slot, t.ID, fmt.Sprintf("%p", a)}
		if kept := s.answers.get(k); kept != nil {
			return kept
		}
		kept := analysisOf(t.Path, a)
		if kept != nil {
			kept.of = a // keeps the address in the key this analysis' own
			s.answers.put(k, kept)
		}
		return kept
	}
	k := answerKey{m.slot, t.ID, t.AnalysisPath}
	if kept := s.answers.get(k); kept != nil {
		return kept
	}
	if t.AnalysisPath == "" {
		return nil
	}
	a := readTrackAnalysis(t.AnalysisPath, s.read)
	if a != nil {
		s.answers.put(k, a)
	}
	return a
}

// read is a file of the exported drive.
func (s *DBServer) read(path string) ([]byte, error) {
	rel, ok := SafeRel(path)
	if !ok || s.Root == "" && s.Read == nil {
		return nil, os.ErrNotExist
	}
	if s.Read != nil {
		return s.Read(filepath.ToSlash(rel))
	}
	f, err := os.Open(filepath.Join(s.Root, rel))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f)
}

// cover is a picture of a medium as the player wants it: 80 or 240 pixels.
func (s *DBServer) cover(m *dbMedium, id uint32, large bool) []byte {
	if m.slot == slotSD {
		return playerCover(s.Streams.Cover(id), large)
	}
	path := m.lib.Artwork[id]
	if path == "" {
		return nil
	}
	if large { // rekordbox writes the larger one beside it
		if b, err := s.read(strings.TrimSuffix(path, filepath.Ext(path)) + "_m" + filepath.Ext(path)); err == nil {
			return playerCover(b, large)
		}
	}
	b, _ := s.read(path)
	return playerCover(b, large)
}

// analysisReply answers what a player asks about one song, ok false for another request.
func (s *DBServer) analysisReply(m dbMessage) (dbMessage, bool) {
	want := map[uint16]uint16{0x2003: 0x4002, 0x2004: 0x4402, 0x2104: 0x4702, 0x2204: 0x4602, 0x2504: 0x4502, 0x2904: 0x4a02, 0x2b04: 0x4e02, 0x2c04: 0x4f02}
	replyKind, ok := want[m.kind]
	if !ok || len(m.args) < 2 {
		return dbMessage{}, false
	}
	med := s.medium(byte(m.args[0].n >> 8))
	if med == nil {
		return dbMessage{}, false
	}
	id := m.args[1].n
	if m.kind == 0x2004 {
		if len(m.args) < 3 {
			return dbMessage{}, false
		}
		id = m.args[2].n
	}
	args := []dbField{dbNumber(uint32(m.kind)), dbNumber(0)}
	blob := func(b []byte) []dbField { return append(args, dbNumber(uint32(len(b))), dbField{tag: 0x14, data: b}) }
	reply := func(fields []dbField) (dbMessage, bool) {
		return dbMessage{tx: m.tx, kind: replyKind, args: fields}, true
	}
	if m.kind == 0x2003 {
		return reply(blob(s.cover(med, id, len(m.args) > 2 && m.args[2].n == 1)))
	}
	var a *trackAnalysis
	if t, found := med.tracks[id]; found {
		wait := time.Duration(0)
		if m.kind != 0x2004 && m.kind != 0x2104 && m.kind != 0x2b04 { // these come before the player has begun to read the song
			wait = streamAnalysisWait
		}
		a = s.analysis(med, t, wait)
	}
	if a == nil {
		a = &trackAnalysis{Analysis: &rekordbox.Analysis{}}
	}
	switch m.kind {
	case 0x2004:
		return reply(blob(a.preview()))
	case 0x2104:
		return reply(append(args, a.cueArgs()...))
	case 0x2204:
		return reply(append(blob(a.grid()), dbNumber(0)))
	case 0x2504:
		return reply(blob(a.vbrIndex()))
	case 0x2904:
		return reply(blob(a.detail()))
	case 0x2b04:
		return reply(append(args, a.cueArgsColor()...))
	}
	var section []byte // 0x2c04: the section and the file are named as numbers, their letters from the low byte up
	if len(m.args) >= 4 {
		letters := func(n uint32) string {
			return strings.TrimRight(string([]byte{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}), "\x00")
		}
		section = a.section(letters(m.args[2].n), letters(m.args[3].n))
	}
	return reply(append(blob(section), dbNumber(0)))
}

func (s *DBServer) Listen(address string) error {
	if s.Library == nil && s.Streams == nil {
		return errors.New("prolink: dbserver needs a Rekordbox library")
	}
	s.mu.Lock()
	active := s.listener != nil
	s.mu.Unlock()
	if active {
		return errors.New("prolink: dbserver already listening")
	}
	var tracks map[uint32]rekordbox.Track
	var trackItems []dbItem
	if s.Library != nil {
		usb := newDBMedium(slotUSB, s.Library)
		tracks, trackItems = usb.tracks, usb.items
	}
	l, err := net.Listen("tcp4", address)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.listener != nil { // lost a race with another Listen
		s.mu.Unlock()
		l.Close()
		return errors.New("prolink: dbserver already listening")
	}
	s.tracks, s.trackItems = tracks, trackItems
	s.listener, s.clients = l, make(map[net.Conn]bool)
	s.mu.Unlock()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				time.Sleep(20 * time.Millisecond) // e.g. EMFILE: retry without spinning
				continue
			}
			s.mu.Lock()
			if s.listener == nil || len(s.clients) >= 16 {
				s.mu.Unlock()
				c.Close()
				continue
			}
			s.clients[c] = true
			s.wg.Add(1)
			s.mu.Unlock()
			go func() {
				defer s.wg.Done()
				defer func() { c.Close(); s.mu.Lock(); delete(s.clients, c); s.mu.Unlock() }()
				s.serve(c, uint16(l.Addr().(*net.TCPAddr).Port))
			}()
		}
	}()
	return nil
}
func (s *DBServer) Addr() net.Addr {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return nil
	}
	return s.listener.Addr()
}
func (s *DBServer) closeClients() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.clients {
		c.Close()
	}
}
func (s *DBServer) Close() {
	s.mu.Lock()
	l := s.listener
	s.listener = nil
	if l != nil {
		l.Close()
	}
	for c := range s.clients {
		c.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}
func (s *DBServer) number() byte {
	if s.Number == nil {
		return 0
	}
	return s.Number()
}
func (s *DBServer) serve(c net.Conn, port uint16) {
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(c)
	first, err := r.Peek(5)
	if err != nil {
		return
	}
	if bytes.Equal(first, []byte{0, 0, 0, 15, 'R'}) {
		q := make([]byte, 19)
		if _, err := io.ReadFull(r, q); err != nil || string(q[4:]) != "RemoteDBServer\x00" || s.number() == 0 {
			return
		}
		_, _ = c.Write(binary.BigEndian.AppendUint16(nil, port))
		return
	}
	f, err := readDBField(r)
	if err != nil || f.tag != 0x11 || f.n != 1 {
		return
	}
	if _, err := c.Write(f.appendTo(nil)); err != nil {
		return
	}
	menus := make(map[uint32][]dbItem)
	var menuOrder []uint32
	introduced := false
	var requester byte
	for {
		_ = c.SetDeadline(time.Now().Add(30 * time.Second))
		m, err := readDBMessage(r)
		if err != nil {
			return
		}
		number := s.number()
		if number == 0 {
			return
		}
		if m.kind == 0x0100 {
			return
		}
		reply := func(kind uint16, args ...dbField) error {
			_, err := c.Write((dbMessage{m.tx, kind, args}).bytes())
			return err
		}
		unavailable := func() error { return reply(0x4003, dbNumber(uint32(m.kind))) }
		if m.kind == 0 {
			if len(m.args) != 1 || m.args[0].tag != 0x11 || m.args[0].n < 1 || m.args[0].n > 6 {
				return
			}
			introduced = true
			requester = byte(m.args[0].n)
			if reply(0x4000, dbNumber(0), dbNumber(uint32(number))) != nil {
				return
			}
			continue
		}
		if !introduced {
			return
		}
		if m.kind == 0x3007 {
			if reply(0x4000) != nil {
				return
			}
			continue
		}
		valid := len(m.args) > 0
		for i, f := range m.args {
			// The preview's request (0x2004) ends with a blob that is named and never sent.
			valid = valid && (f.tag == 0x11 || i > 0 && i == len(m.args)-1 && f.tag == 0x14 && len(f.data) == 0)
		}
		if !valid || byte(m.args[0].n>>16) > 0x0f || byte(m.args[0].n>>24) != requester || byte(m.args[0].n) != 1 || s.medium(byte(m.args[0].n>>8)) == nil {
			if unavailable() != nil {
				return
			}
			continue
		}
		if m.kind == 0x3000 {
			items := menus[m.args[0].n]
			if len(m.args) != 6 || items == nil {
				if unavailable() != nil {
					return
				}
				continue
			}
			if reply(0x4001, dbNumber(1), dbNumber(0)) != nil {
				return
			}
			start := min(uint64(m.args[1].n), uint64(len(items)))
			end := min(start+uint64(m.args[2].n), uint64(len(items)))
			for idx, item := range items[start:end] {
				if idx > 0 && idx%256 == 0 {
					_ = c.SetDeadline(time.Now().Add(30 * time.Second))
				}
				if reply(0x4101, item.fields()...) != nil {
					return
				}
			}
			if reply(0x4201) != nil {
				return
			}
			continue
		}
		if reply, ok := s.analysisReply(m); ok {
			if err := func() error { _, err := c.Write(reply.bytes()); return err }(); err != nil {
				return
			}
			continue
		}
		if m.kind == 0x3e03 { // asked once when a player opens us: its answer from a player is an empty text
			if reply(0x4b02, dbNumber(uint32(m.kind)), dbNumber(0), dbNumber(2), dbString("")) != nil {
				return
			}
			continue
		}
		if m.kind == 0x3100 { // where a row stands in the list shown there
			at := uint32(0)
			if len(m.args) > 1 {
				for i, item := range menus[m.args[0].n] {
					if item.id == m.args[1].n {
						at = uint32(i)
						break
					}
				}
			}
			if reply(0x4000, dbNumber(uint32(m.kind)), dbNumber(at)) != nil {
				return
			}
			continue
		}
		items, err := s.query(m)
		if errors.Is(err, errNoSuchTrack) {
			if reply(0x4000, dbNumber(uint32(m.kind)), dbNumber(0xffffffff)) != nil {
				return
			}
			continue
		}
		if err != nil {
			if unavailable() != nil {
				return
			}
			continue
		}
		// Menu locations are independent (main, submenu, metadata, etc.).
		key := m.args[0].n
		if _, ok := menus[key]; ok {
			for i, k := range menuOrder {
				if k == key {
					menuOrder = append(menuOrder[:i], menuOrder[i+1:]...)
					break
				}
			}
		} else if len(menuOrder) == 4 {
			delete(menus, menuOrder[0])
			menuOrder = menuOrder[1:]
		}
		menuOrder = append(menuOrder, key)
		menus[key] = items
		if reply(0x4000, dbNumber(uint32(m.kind)), dbNumber(uint32(len(items)))) != nil {
			return
		}
	}
}

// item is a song's row in a list.
func (m *dbMedium) item(t rekordbox.Track, position uint32) dbItem {
	item := dbItem{id: t.ID, kind: 0x0001_0004, label: t.Title, secondary: t.Artist, position: position, flags: 0x0100_0000, bpm: uint32(math.Round(t.BPM * 100)), cdj3000: true}
	if id, ok := m.keyID(t.Key); ok {
		item.keyID, item.keyName = id, t.Key
	}
	item.art = m.artID(t.ArtworkPath)
	return item
}

func (m *dbMedium) keyID(name string) (uint32, bool) {
	if m.keys != nil {
		id, ok := m.keys[name]
		return id, ok
	}
	for id, key := range m.lib.Keys {
		if key == name {
			return id, true
		}
	}
	return 0, false
}

func (m *dbMedium) artID(path string) uint32 {
	if path == "" {
		return 0
	}
	if m.art != nil {
		return m.art[path]
	}
	for id, p := range m.lib.Artwork {
		if p == path {
			return id
		}
	}
	return 0
}

var errNoSuchTrack = errors.New("prolink: no such track")

func (s *DBServer) query(m dbMessage) ([]dbItem, error) {
	items := make([]dbItem, 0)
	if len(m.args) == 0 {
		return nil, fmt.Errorf("prolink: unavailable dbserver query 0x%04x", m.kind)
	}
	med := s.medium(byte(m.args[0].n >> 8))
	if med == nil {
		return nil, fmt.Errorf("prolink: no medium for dbserver query 0x%04x", m.kind)
	}
	switch m.kind {
	case 0x1000:
		if len(m.args) != 3 {
			break
		}
		return []dbItem{{id: 5, kind: 0x84, label: "\ufffaPLAYLIST\ufffb"}, {id: 4, kind: 0x83, label: "\ufffaTRACK\ufffb"}}, nil
	case 0x1004:
		if len(m.args) != 2 {
			break
		}
		return med.items, nil
	case 0x1105:
		if len(m.args) != 4 {
			break
		}
		id, folder := m.args[2].n, m.args[3].n
		if folder == 1 {
			if id != 0 {
				found := false
				for _, p := range med.lib.Playlists {
					found = found || p.ID == id && p.Folder
				}
				if !found {
					break
				}
			}
			for _, p := range med.lib.Playlists {
				if p.ParentID == id {
					kind := uint32(8)
					if p.Folder {
						kind = 1
					}
					items = append(items, dbItem{parent: id, id: p.ID, kind: kind, label: p.Name})
				}
			}
			return items, nil
		}
		if folder == 0 {
			for _, p := range med.lib.Playlists {
				if p.ID != id || p.Folder {
					continue
				}
				if s.Streams != nil && med.slot == slotSD {
					s.Streams.Opened(id)
				}
				for i, tid := range p.Tracks {
					if t, ok := med.tracks[tid]; ok {
						items = append(items, med.item(t, uint32(i+1)))
					}
				}
				return items, nil
			}
		}
	case 0x2002, 0x2102:
		if len(m.args) != 2 {
			break
		}
		t, ok := med.tracks[m.args[1].n]
		if !ok {
			return nil, errNoSuchTrack
		}
		seconds, tempo := uint32(math.Round(t.Duration)), uint32(math.Round(t.BPM*100))
		if m.kind == 0x2102 {
			if med.slot == slotSD {
				s.Streams.Loading(t.ID)
			}
			// The six rows of a real player, the audio file the fifth of them.
			return []dbItem{{id: 1, kind: 4}, {id: seconds, kind: 0xb}, {id: tempo, kind: 0xd}, {id: t.ID, kind: 0x23, label: t.Comment},
				{parent: uint32(min(t.FileSize, math.MaxUint32)), id: t.ID, kind: 0, label: t.Path}, {id: 1, kind: 0x2f}}, nil
		}
		keyID, _ := med.keyID(t.Key)
		return []dbItem{{parent: 1, id: t.ID, kind: 4, label: t.Title, flags: 0x0100_0000, art: med.artID(t.ArtworkPath), last: 0x100}, {parent: 1, kind: 7, label: t.Artist}, {parent: 1, kind: 2, label: t.Album},
			{kind: 0xb, id: seconds}, {kind: 0xd, id: tempo}, {id: t.ID, kind: 0x23, label: t.Comment}, {parent: 1, id: keyID, kind: 0xf, label: t.Key},
			{kind: 0xa, id: uint32(min(5, max(0, t.Rating)))}, {kind: 0x13}, {parent: 1, kind: 6, label: t.Genre}}, nil
	}
	return nil, fmt.Errorf("prolink: unavailable dbserver query 0x%04x", m.kind)
}
