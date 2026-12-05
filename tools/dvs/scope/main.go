//go:build cgo

// Local lab scope. Feed signed little-endian stereo PCM on stdin, e.g. from
// arecord. Does not open, retune or claim the deck's shared ALSA device.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/Cd1s/EngineX-OS/pkg/dvs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	rate := flag.Int("rate", 48000, "input rate (44100 or 48000)")
	device := flag.String("device", "", "optional explicitly selected ALSA hardware device (default raw stdin)")
	port := flag.Int("port", 8187, "loopback scope port")
	swap := flag.Bool("swap", false, "swap decoder I/Q (scope remains raw)")
	invert := flag.Bool("invert-i", false, "invert calibrated I channel")
	flag.Parse()
	n, e := dvs.NewSynthetic(*rate, *swap, *invert)
	if e != nil {
		log.Fatal(e)
	}
	defer n.Close()
	s, _ := dvs.NewScope(*rate)
	address := fmt.Sprintf("127.0.0.1:%d", *port)
	l, e := net.Listen("tcp4", address)
	if e != nil {
		log.Fatal(e)
	}
	acceptHost := l.Addr().String()
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != acceptHost {
			http.Error(w, "local diagnostic only", http.StatusForbidden)
			return
		}
		s.ServeHTTP(w, r)
	}), ReadHeaderTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(l) }()
	readerDone := make(chan error, 1)
	go func() {
		if *device == "" {
			readerDone <- dvs.ReadPCM(os.Stdin, n)
		} else {
			readerDone <- dvs.ALSACapture(ctx, *device, *rate, n, os.Stderr)
		}
	}()
	ticker := time.NewTicker(2 * time.Millisecond)
	defer ticker.Stop()
	log.Printf("synthetic scope: http://%s/", acceptHost)
	var end error
	// Limit each drain so input saturation cannot starve shutdown. On any
	// exit, join the producer BEFORE freeing decoder/ring storage.
	running := true
	joined := false
	for running {
		select {
		case <-ticker.C:
			for i := 0; i < 16 && n.DrainOne(s); i++ {
			}
		case end = <-readerDone:
			joined = true
			running = false
		case end = <-serveDone:
			running = false
		case <-ctx.Done():
			running = false
		}
	}
	if !joined {
		stop()
		if *device == "" {
			_ = os.Stdin.Close()
		}
		<-readerDone
	}
	for n.DrainOne(s) {
	}
	_ = server.Close()
	if end != nil && !errors.Is(end, http.ErrServerClosed) && !errors.Is(end, context.Canceled) {
		fmt.Fprintln(os.Stderr, end)
		n.Close()
		os.Exit(1)
	}
}
