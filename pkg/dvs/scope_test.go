package dvs

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"
)

type memorySink struct{ data []int16 }

func (m *memorySink) PushPCM(p []int16) bool { m.data = append(m.data, p...); return true }

type chunked struct{ io.Reader }

func (c chunked) Read(b []byte) (int, error) { return c.Reader.Read(b[:min(7, len(b))]) }
func TestRawAdapter(t *testing.T) {
	var b bytes.Buffer
	var values []int16
	for i := 0; i < 307; i++ {
		values = append(values, int16(i), int16(-i))
	}
	if e := binary.Write(&b, binary.LittleEndian, values); e != nil {
		t.Fatal(e)
	}
	var s memorySink
	if e := ReadPCM(chunked{&b}, &s); e != nil {
		t.Fatal(e)
	}
	if len(s.data) != len(values) {
		t.Fatal(len(s.data))
	}
	for i, v := range s.data {
		if v != values[i] {
			t.Fatal(i, v)
		}
	}
	if e := ReadPCM(bytes.NewReader([]byte{1, 2, 3}), &s); e == nil {
		t.Fatal("unaligned input accepted")
	}
}
func synthWindow(s *Scope) {
	p := make([]int16, 2*s.rate/20)
	for i := 0; i < len(p)/2; i++ {
		p[2*i] = int16(i)
		p[i*2+1] = int16(-i)
	}
	s.ingest(p, motion{}, 0)
}
func TestDecimationAndLeases(t *testing.T) {
	for _, rate := range []int{44100, 48000} {
		s, _ := NewScope(rate)
		synthWindow(s)
		i, v := s.borrow()
		for j, point := range v.XY {
			want := int16(((j+1)*(rate/20)+255)/256 - 1)
			if point != [2]int16{want, -want} {
				t.Fatalf("%d XY %d %v != %d", rate, j, point, want)
			}
		}
		synthWindow(s)
		j, w := s.borrow()
		synthWindow(s)
		k, u := s.borrow()
		synthWindow(s)
		if v.Sequence != 1 || w.Sequence != 2 || u.Sequence != 3 {
			t.Fatal("leased memory mutated")
		}
		s.release(i)
		synthWindow(s)
		n, z := s.borrow()
		if z.Sequence != 5 {
			t.Fatal("writer didn't resume", z.Sequence)
		}
		s.release(n)
		s.release(j)
		s.release(k)
	}
	if _, e := NewScope(32000); e == nil {
		t.Fatal("unsupported rate")
	}
}
func TestHTTP(t *testing.T) {
	s, _ := NewScope(48000)
	check := func(method, path string, status int, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != status || !bytes.Contains(w.Body.Bytes(), []byte(body)) {
			t.Fatalf("%s %s: %d", method, path, w.Code)
		}
	}
	check("GET", "/snapshot", 503, "offline")
	check("POST", "/snapshot", 405, "")
	check("GET", "/other", 404, "")
	check("GET", "/", 200, "canvas")
	synthWindow(s)
	check("GET", "/snapshot", 200, `"xy":[[`)
	s.slots[s.current].published = time.Now().Add(-time.Second)
	check("GET", "/snapshot", 503, "offline")
	s.gap()
	check("GET", "/snapshot", 503, "offline")
	for i := 0; i < cap(s.httpReaders); i++ {
		s.httpReaders <- struct{}{}
	}
	check("GET", "/snapshot", 429, "busy")
}
func TestRaceReaders(t *testing.T) {
	s, _ := NewScope(48000)
	done := make(chan struct{})
	started := make(chan struct{})
	go func() {
		defer close(done)
		close(started)
		for i := 0; i < 100; i++ {
			s.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/snapshot", nil))
		}
	}()
	<-started
	for i := 0; i < 100; i++ {
		synthWindow(s)
	}
	<-done
}

func TestALSAAdapter(t *testing.T) {
	if os.Getenv("DVS_CHILD_PCM") == "1" {
		_, _ = os.Stdout.Write([]byte{0x11, 0x22, 0x80, 0xff})
		os.Exit(0)
	}
	var args []string
	var sink memorySink
	fake := func(ctx context.Context, name string, a ...string) *exec.Cmd {
		args = append([]string{name}, a...)
		c := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestALSAAdapter$")
		c.Env = append(os.Environ(), "DVS_CHILD_PCM=1")
		return c
	}
	if err := captureCommand(context.Background(), "hw:0,1", 44100, &sink, io.Discard, fake); err != nil {
		t.Fatal(err)
	}
	want := []string{"arecord", "-D", "hw:0,1", "-t", "raw", "-c", "2", "-f", "S16_LE", "-r", "44100", "-"}
	if !slices.Equal(want, args) || !slices.Equal(sink.data, []int16{0x2211, -128}) {
		t.Fatal(args, sink.data)
	}
	if e := captureCommand(context.Background(), "default", 44100, &sink, io.Discard, fake); e == nil {
		t.Fatal("implicit device accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := captureCommand(ctx, "plughw:1,0", 44100, &sink, io.Discard, fake); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
