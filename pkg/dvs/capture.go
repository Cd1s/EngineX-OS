// Package dvs provides isolated, read-only DVS lab instrumentation. No default
// Engine hook or WebUI route calls this package.
package dvs

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

func validRate(rate int) bool { return rate == 44100 || rate == 48000 }

type Sink interface{ PushPCM([]int16) bool }

// ReadPCM converts a blocking raw S16_LE stereo reader into capture packets.
// Run off RT. The caller must close/unblock the reader to cancel. A final
// short complete packet is delivered; a truncated stereo frame is an error.
// Backpressure never blocks the callback: a full ring drops the incoming packet.
func ReadPCM(r io.Reader, s Sink) error {
	var bytes [1024]byte
	var pcm [512]int16
	for {
		n, err := io.ReadFull(r, bytes[:])
		if n%4 != 0 {
			return errors.New("truncated stereo S16_LE frame")
		}
		if n > 0 {
			for i := range pcm[:n/2] {
				pcm[i] = int16(binary.LittleEndian.Uint16(bytes[2*i:]))
			}
			s.PushPCM(pcm[:n/2])
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("capture: %w", err)
		}
	}
}
