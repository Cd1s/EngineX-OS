package id3tag

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

func syncsafeTestBytes(n int) []byte {
	return []byte{byte(n >> 21 & 0x7f), byte(n >> 14 & 0x7f), byte(n >> 7 & 0x7f), byte(n & 0x7f)}
}

func v24Frame(id string, plainSize bool, body []byte) []byte {
	h := make([]byte, 10)
	copy(h[:4], id)
	if plainSize {
		binary.BigEndian.PutUint32(h[4:8], uint32(len(body)))
	} else {
		copy(h[4:8], syncsafeTestBytes(len(body)))
	}
	return append(h, body...)
}

func v24Tag(body []byte) []byte {
	h := append([]byte{'I', 'D', '3', 4, 0, 0}, syncsafeTestBytes(len(body))...)
	return append(h, body...)
}

func TestV24PlainFrameSizeWithZerosInsidePicture(t *testing.T) {
	// 0x00010203 (66051): every byte is < 0x80, so Syncsafe decodes it as 16643.
	const plainLen = 0x00010203
	const wrongSyncLen = (1 << 14) | (2 << 7) | 3

	for name, zeroRun := range map[string]int{
		"one zero byte inside picture":   1,
		"twenty zero bytes inside cover": 20,
	} {
		t.Run(name, func(t *testing.T) {
			pic := bytes.Repeat([]byte{0xff, 0xd8}, plainLen/2+1)[:plainLen]
			for i := range zeroRun {
				pic[wrongSyncLen+i] = 0
			}
			pic[wrongSyncLen+zeroRun] = 0xd9

			raw := slices.Concat(
				v24Frame("APIC", true, pic),
				v24Frame("PRIV", true, []byte("TRAKTOR4\x00payload")),
				v24Frame("GEOB", true, []byte("\x00application/octet-stream\x00\x00Serato Markers2\x00data")),
				make([]byte, 32),
			)
			tag := v24Tag(raw)

			var got []string
			var sizes []int64
			end, err := Walk(bytes.NewReader(tag), int64(len(tag)), 0, func(f Frame) (bool, error) {
				got = append(got, f.ID)
				sizes = append(sizes, f.Size)
				return false, nil
			})
			if err != nil || end != int64(len(tag)) {
				t.Fatalf("Walk: end=%d err=%v", end, err)
			}
			if !slices.Equal(got, []string{"APIC", "PRIV", "GEOB"}) || sizes[0] != plainLen {
				t.Fatalf("frames=%v sizes=%v, want [APIC PRIV GEOB] with APIC=%d", got, sizes, plainLen)
			}
		})
	}

	// A genuine syncsafe frame followed by large zero padding where the plain reading also lands
	// inside the padding must keep its syncsafe length.
	syncBody := bytes.Repeat([]byte{'x'}, wrongSyncLen)
	padded := v24Tag(slices.Concat(v24Frame("APIC", false, syncBody), make([]byte, 60000)))
	var sizes []int64
	if _, err := Walk(bytes.NewReader(padded), int64(len(padded)), 0, func(f Frame) (bool, error) {
		sizes = append(sizes, f.Size)
		return false, nil
	}); err != nil || !slices.Equal(sizes, []int64{wrongSyncLen}) {
		t.Fatalf("syncsafe before large padding: sizes=%v err=%v", sizes, err)
	}

	// Dirty trailing bytes after a single zero padding byte behind a valid syncsafe frame still read without error.
	dirty := v24Tag(slices.Concat(v24Frame("TIT2", false, bytes.Repeat([]byte{'a'}, wrongSyncLen)), []byte{0x00, 0xff, 0xfe, 0xfd}))
	sizes = nil
	if _, err := Walk(bytes.NewReader(dirty), int64(len(dirty)), 0, func(f Frame) (bool, error) {
		sizes = append(sizes, f.Size)
		return false, nil
	}); err != nil || !slices.Equal(sizes, []int64{wrongSyncLen}) {
		t.Fatalf("dirty trailing padding: sizes=%v err=%v", sizes, err)
	}
}
