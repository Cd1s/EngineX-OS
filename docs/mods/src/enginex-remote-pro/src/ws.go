package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Minimal, zero-dependency RFC 6455 WebSocket broadcaster for pushing live
// deck telemetry and AutoMix queue updates to connected Android clients.

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

type wsClient struct {
	conn net.Conn
	send chan []byte
	done chan struct{}
	once sync.Once
}

func (c *wsClient) close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

type wsHub struct {
	mu      sync.Mutex
	clients map[*wsClient]struct{}
}

func newWSHub() *wsHub {
	return &wsHub{clients: map[*wsClient]struct{}{}}
}

func (h *wsHub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

func (h *wsHub) add(c *wsClient) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *wsHub) remove(c *wsClient) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	c.close()
}

func (h *wsHub) broadcast(payload []byte) {
	h.mu.Lock()
	list := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		list = append(list, c)
	}
	h.mu.Unlock()

	for _, c := range list {
		select {
		case c.send <- payload:
		default:
			// Drop stale frame if client is momentarily slow
		}
	}
}

func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (*wsClient, *bufio.ReadWriter, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return nil, nil, errors.New("not a websocket upgrade")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, nil, errors.New("missing Sec-WebSocket-Key")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("hijack unsupported")
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, nil, err
	}

	sum := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := rw.WriteString(resp); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}

	c := &wsClient{
		conn: conn,
		send: make(chan []byte, 16),
		done: make(chan struct{}),
	}
	return c, rw, nil
}

func writeWSFrame(conn net.Conn, opcode byte, payload []byte) error {
	_ = conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
	n := len(payload)
	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0F)
	var hlen int
	switch {
	case n < 126:
		hdr[1] = byte(n)
		hlen = 2
	case n < 65536:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hlen = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hlen = 10
	}
	if _, err := conn.Write(hdr[:hlen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := conn.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func (h *wsHub) serveClient(c *wsClient, rw *bufio.ReadWriter, initial []byte) {
	h.add(c)
	defer h.remove(c)

	if len(initial) > 0 {
		_ = writeWSFrame(c.conn, 0x1, initial)
	}

	// Writer goroutine
	go func() {
		pingTick := time.NewTicker(15 * time.Second)
		defer pingTick.Stop()
		for {
			select {
			case <-c.done:
				return
			case msg := <-c.send:
				if err := writeWSFrame(c.conn, 0x1, msg); err != nil {
					c.close()
					return
				}
			case <-pingTick.C:
				if err := writeWSFrame(c.conn, 0x9, []byte("ping")); err != nil {
					c.close()
					return
				}
			}
		}
	}()

	// Reader loop (handles client close & ping/pong)
	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(45 * time.Second))
		var b [2]byte
		if _, err := io.ReadFull(rw, b[:]); err != nil {
			return
		}
		opcode := b[0] & 0x0F
		masked := (b[1] & 0x80) != 0
		plen := int64(b[1] & 0x7F)
		switch plen {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(rw, ext[:]); err != nil {
				return
			}
			plen = int64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(rw, ext[:]); err != nil {
				return
			}
			plen = int64(binary.BigEndian.Uint64(ext[:]))
		}
		if plen > 256*1024 {
			return
		}
		var mask [4]byte
		if masked {
			if _, err := io.ReadFull(rw, mask[:]); err != nil {
				return
			}
		}
		buf := make([]byte, plen)
		if plen > 0 {
			if _, err := io.ReadFull(rw, buf); err != nil {
				return
			}
			if masked {
				for i := range buf {
					buf[i] ^= mask[i%4]
				}
			}
		}
		switch opcode {
		case 0x8: // close
			_ = writeWSFrame(c.conn, 0x8, nil)
			return
		case 0x9: // ping -> pong
			_ = writeWSFrame(c.conn, 0xA, buf)
		case 0xA: // pong
		}
	}
}
