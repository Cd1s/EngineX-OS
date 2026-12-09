package analyzer

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestProbeTimelineWAVAndMP3TagBehindBytes(t *testing.T) {
	// 1. WAV -> zero offset
	var wav bytes.Buffer
	wav.WriteString("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00")
	info, err := ProbeTimelineReader(bytes.NewReader(wav.Bytes()))
	if err != nil {
		t.Fatalf("ProbeTimelineReader WAV: %v", err)
	}
	if info.Format != "wav" || info.FFmpegToEngineSamples != 0 || !info.Exact {
		t.Fatalf("WAV info = %+v", info)
	}

	// 2. Normal MP3 (MPEG-1 L3, 128 kbps, 44100 Hz, stereo, frameBytes = 417) with Xing tag at offset 0 -> 0 offset
	makeMP3Frame := func(withXing, crc, vbri bool) []byte {
		f := make([]byte, 417)
		// 0xFF 0xFB (MPEG1, Layer III, no CRC) or 0xFA (with CRC), 0x90 (128kbps, 44100Hz, no pad), 0x00 (stereo)
		b1 := byte(0xFB)
		if crc {
			b1 = 0xFA
		}
		f[0], f[1], f[2], f[3] = 0xFF, b1, 0x90, 0x00
		if withXing {
			off := 4 + 32
			if crc {
				off += 2
			}
			copy(f[off:], "Xing")
		} else if vbri {
			copy(f[36:], "VBRI")
		}
		return f
	}
	normalMP3 := append(makeMP3Frame(true, false, false), makeMP3Frame(false, false, false)...)
	info, err = ProbeTimelineReader(bytes.NewReader(normalMP3))
	if err != nil {
		t.Fatalf("normal MP3: %v", err)
	}
	if info.Format != "mp3" || info.FFmpegToEngineSamples != 0 {
		t.Fatalf("normal MP3 info = %+v, want 0 offset", info)
	}

	// 3. Consecutive ID3v2 tags directly before Xing -> 0 offset (TRANSFER-SPEC §10)
	id3 := []byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 4, 'T', 'E', 'S', 'T'}
	dualID3 := append(append(append([]byte(nil), id3...), id3...), normalMP3...)
	info, err = ProbeTimelineReader(bytes.NewReader(dualID3))
	if err != nil {
		t.Fatalf("dual ID3 MP3: %v", err)
	}
	if info.Format != "mp3" || info.FFmpegToEngineSamples != 0 {
		t.Fatalf("dual ID3 MP3 info = %+v, want 0 offset", info)
	}

	// 4. MP3 with non-ID3 junk bytes before Xing tag frame -> AudioTimeline E24E/F: -1152 samples
	junkMP3 := append([]byte{0x00, 0x11, 0x22, 0x33}, normalMP3...)
	info, err = ProbeTimelineReader(bytes.NewReader(junkMP3))
	if err != nil {
		t.Fatalf("junk MP3: %v", err)
	}
	if info.Format != "mp3" || info.FFmpegToEngineSamples != -1152 {
		t.Fatalf("tag_behind_bytes MP3 info = %+v, want -1152 samples", info)
	}

	// 5. CRC-protected Xing behind junk -> -1152 samples
	crcMP3 := append([]byte{0xAA, 0xBB}, append(makeMP3Frame(true, true, false), makeMP3Frame(false, true, false)...)...)
	info, err = ProbeTimelineReader(bytes.NewReader(crcMP3))
	if err != nil {
		t.Fatalf("CRC junk MP3: %v", err)
	}
	if info.Format != "mp3" || info.FFmpegToEngineSamples != -1152 {
		t.Fatalf("CRC tag_behind_bytes MP3 info = %+v, want -1152 samples", info)
	}

	// 6. VBRI behind junk -> -1152 samples
	vbriMP3 := append([]byte{0xAA, 0xBB}, append(makeMP3Frame(false, false, true), makeMP3Frame(false, false, false)...)...)
	info, err = ProbeTimelineReader(bytes.NewReader(vbriMP3))
	if err != nil {
		t.Fatalf("VBRI junk MP3: %v", err)
	}
	if info.Format != "mp3" || info.FFmpegToEngineSamples != -1152 {
		t.Fatalf("VBRI tag_behind_bytes MP3 info = %+v, want -1152 samples", info)
	}
}

func makeBox(typ string, body []byte) []byte {
	out := make([]byte, 8+len(body))
	binary.BigEndian.PutUint32(out[0:4], uint32(len(out)))
	copy(out[4:8], typ)
	copy(out[8:], body)
	return out
}

func makeHDLR(handler string) []byte {
	body := make([]byte, 24)
	copy(body[8:12], handler)
	return makeBox("hdlr", body)
}

func TestProbeTimelineMP4AACEditListAndCoverTrack(t *testing.T) {
	// Preceding cover-art video trak with bogus elst=5000 must be ignored in favor of the soun trak!
	vidElstBody := make([]byte, 20)
	binary.BigEndian.PutUint32(vidElstBody[4:8], 1)
	binary.BigEndian.PutUint32(vidElstBody[8:12], 1000)
	binary.BigEndian.PutUint32(vidElstBody[12:16], 5000)
	vidTrak := makeBox("trak", append(makeBox("edts", makeBox("elst", vidElstBody)), makeBox("mdia", makeHDLR("vide"))...))

	// Sound trak with elst media_time=1024, mdhd timescale=44100, stsd mp4a 44100
	elstBody := make([]byte, 20)
	binary.BigEndian.PutUint32(elstBody[4:8], 1)
	binary.BigEndian.PutUint32(elstBody[8:12], 1000)
	binary.BigEndian.PutUint32(elstBody[12:16], 1024)
	edts := makeBox("edts", makeBox("elst", elstBody))

	mdhdBody := make([]byte, 24)
	binary.BigEndian.PutUint32(mdhdBody[12:16], 44100)
	mdhd := makeBox("mdhd", mdhdBody)

	mp4aEntry := make([]byte, 36)
	binary.BigEndian.PutUint32(mp4aEntry[0:4], 36)
	copy(mp4aEntry[4:8], "mp4a")
	binary.BigEndian.PutUint16(mp4aEntry[32:34], 44100)
	stsdBody := append(make([]byte, 8), mp4aEntry...)
	binary.BigEndian.PutUint32(stsdBody[4:8], 1)
	stsd := makeBox("stsd", stsdBody)

	mdiaBody := append(append(mdhd, makeHDLR("soun")...), makeBox("minf", makeBox("stbl", stsd))...)
	sounTrak := makeBox("trak", append(edts, makeBox("mdia", mdiaBody)...))
	moov := makeBox("moov", append(vidTrak, sounTrak...))
	ftyp := makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))
	mp4 := append(ftyp, moov...)

	info, err := ProbeTimelineReader(bytes.NewReader(mp4))
	if err != nil {
		t.Fatalf("MP4 probe: %v", err)
	}
	if info.Format != "mp4" || info.Codec != "aac" || info.FFmpegToEngineSamples != -1024 || !info.Exact {
		t.Fatalf("MP4 AAC elst=1024 with vide cover trak info = %+v, want -1024 samples exact", info)
	}

	// ALAC track -> 0 offset
	alacEntry := make([]byte, 36)
	binary.BigEndian.PutUint32(alacEntry[0:4], 36)
	copy(alacEntry[4:8], "alac")
	binary.BigEndian.PutUint16(alacEntry[32:34], 44100)
	alacStsdBody := append(make([]byte, 8), alacEntry...)
	binary.BigEndian.PutUint32(alacStsdBody[4:8], 1)
	alacMdia := append(append(mdhd, makeHDLR("soun")...), makeBox("minf", makeBox("stbl", makeBox("stsd", alacStsdBody)))...)
	alacMP4 := append(ftyp, makeBox("moov", makeBox("trak", makeBox("mdia", alacMdia)))...)
	info, err = ProbeTimelineReader(bytes.NewReader(alacMP4))
	if err != nil {
		t.Fatalf("ALAC probe: %v", err)
	}
	if info.Format != "mp4" || info.Codec != "alac" || info.FFmpegToEngineSamples != 0 {
		t.Fatalf("ALAC info = %+v, want 0 offset", info)
	}
}
