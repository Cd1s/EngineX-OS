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
	binary.BigEndian.PutUint32(vidElstBody[16:20], 0x00010000)
	vidTrak := makeBox("trak", append(makeBox("edts", makeBox("elst", vidElstBody)), makeBox("mdia", makeHDLR("vide"))...))

	// Sound trak with elst media_time=1024, mdhd timescale=44100, stsd mp4a 44100
	elstBody := make([]byte, 20)
	binary.BigEndian.PutUint32(elstBody[4:8], 1)
	binary.BigEndian.PutUint32(elstBody[8:12], 1000)
	binary.BigEndian.PutUint32(elstBody[12:16], 1024)
	binary.BigEndian.PutUint32(elstBody[16:20], 0x00010000)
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

func makeSTSD(codec string, sr uint16) []byte {
	entry := make([]byte, 36)
	binary.BigEndian.PutUint32(entry[0:4], 36)
	copy(entry[4:8], codec)
	binary.BigEndian.PutUint16(entry[32:34], sr)
	body := append(make([]byte, 8), entry...)
	binary.BigEndian.PutUint32(body[4:8], 1)
	return makeBox("stsd", body)
}

func makeMDHD(timescale uint32) []byte {
	body := make([]byte, 24)
	binary.BigEndian.PutUint32(body[12:16], timescale)
	return makeBox("mdhd", body)
}

func makeELSTv0(entries [][3]uint32) []byte {
	body := make([]byte, 8+12*len(entries))
	binary.BigEndian.PutUint32(body[4:8], uint32(len(entries)))
	for i, e := range entries {
		off := 8 + 12*i
		binary.BigEndian.PutUint32(body[off:off+4], e[0])
		binary.BigEndian.PutUint32(body[off+4:off+8], e[1])
		binary.BigEndian.PutUint32(body[off+8:off+12], e[2])
	}
	return makeBox("elst", body)
}

func makeELSTv1(entries []struct {
	dur  uint64
	mt   int64
	rate uint32
}) []byte {
	body := make([]byte, 8+20*len(entries))
	body[0] = 1
	binary.BigEndian.PutUint32(body[4:8], uint32(len(entries)))
	for i, e := range entries {
		off := 8 + 20*i
		binary.BigEndian.PutUint64(body[off:off+8], e.dur)
		binary.BigEndian.PutUint64(body[off+8:off+16], uint64(e.mt))
		binary.BigEndian.PutUint32(body[off+16:off+20], e.rate)
	}
	return makeBox("elst", body)
}

func buildTestMP4(trakBoxes ...[]byte) []byte {
	ftyp := makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))
	var moovBody []byte
	for _, b := range trakBoxes {
		moovBody = append(moovBody, b...)
	}
	return append(ftyp, makeBox("moov", moovBody)...)
}

func buildAudioTrak(codec string, sr uint16, mdhdScale uint32, elstBox []byte) []byte {
	var mdiaBody []byte
	mdiaBody = append(mdiaBody, makeMDHD(mdhdScale)...)
	mdiaBody = append(mdiaBody, makeHDLR("soun")...)
	if codec != "" {
		mdiaBody = append(mdiaBody, makeBox("minf", makeBox("stbl", makeSTSD(codec, sr)))...)
	}
	var trakBody []byte
	if elstBox != nil {
		trakBody = append(trakBody, makeBox("edts", elstBox)...)
	}
	trakBody = append(trakBody, makeBox("mdia", mdiaBody)...)
	return makeBox("trak", trakBody)
}

func TestProbeTimelineMP4Hardening(t *testing.T) {
	t.Run("no_moov_not_exact", func(t *testing.T) {
		ftypOnly := makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))
		info, err := ProbeTimelineReader(bytes.NewReader(ftypOnly))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Exact {
			t.Fatalf("no moov: got %+v, want Exact=false", info)
		}
	})

	t.Run("video_only_not_exact", func(t *testing.T) {
		vidTrak := makeBox("trak", makeBox("mdia", makeHDLR("vide")))
		info, err := ProbeTimelineReader(bytes.NewReader(buildTestMP4(vidTrak)))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Exact {
			t.Fatalf("video-only MP4: got %+v, want Exact=false", info)
		}
	})

	t.Run("unknown_codec_not_exact", func(t *testing.T) {
		mp4 := buildTestMP4(buildAudioTrak("ac-3", 48000, 48000, nil))
		info, err := ProbeTimelineReader(bytes.NewReader(mp4))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Exact || info.Codec != "ac-3" {
			t.Fatalf("unknown codec ac-3: got %+v, want Exact=false codec=ac-3", info)
		}
	})

	t.Run("missing_stsd_not_exact", func(t *testing.T) {
		mp4 := buildTestMP4(buildAudioTrak("", 44100, 44100, nil))
		info, err := ProbeTimelineReader(bytes.NewReader(mp4))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Exact {
			t.Fatalf("missing stsd: got %+v, want Exact=false", info)
		}
	})

	t.Run("id3_prefixed_mp4_parsed_cleanly", func(t *testing.T) {
		id3 := []byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 4, 'T', 'A', 'G', '!'}
		elst := makeELSTv0([][3]uint32{{44100, 1024, 0x00010000}})
		mp4 := append(id3, buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, elst))...)
		info, err := ProbeTimelineReader(bytes.NewReader(mp4))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Codec != "aac" || !info.Exact || info.FFmpegToEngineSamples != -1024 {
			t.Fatalf("ID3-prefixed MP4: got %+v, want Exact=true -1024", info)
		}
		// ID3-prefixed truncated MP4 without moov must be Exact=false.
		trunc := append(id3, makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))...)
		info, err = ProbeTimelineReader(bytes.NewReader(trunc))
		if err != nil {
			t.Fatal(err)
		}
		if info.Format != "mp4" || info.Exact {
			t.Fatalf("ID3-prefixed truncated MP4: got %+v, want Exact=false", info)
		}
	})

	t.Run("elst_ver_gt_1_not_exact", func(t *testing.T) {
		body := make([]byte, 20)
		body[0] = 2 // unsupported version
		binary.BigEndian.PutUint32(body[4:8], 1)
		binary.BigEndian.PutUint32(body[8:12], 1000)
		binary.BigEndian.PutUint32(body[12:16], 1024)
		binary.BigEndian.PutUint32(body[16:20], 0x00010000)
		mp4 := buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, makeBox("elst", body)))
		info, err := ProbeTimelineReader(bytes.NewReader(mp4))
		if err != nil {
			t.Fatal(err)
		}
		if info.Exact || info.FFmpegToEngineSamples != 0 {
			t.Fatalf("elst ver=2: got %+v, want Exact=false shift=0", info)
		}
	})

	t.Run("elst_non_unit_media_rate_not_exact", func(t *testing.T) {
		for _, rate := range []uint32{0x00000000, 0x00020000, 0x00010001} {
			elst := makeELSTv0([][3]uint32{{44100, 1024, rate}})
			mp4 := buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, elst))
			info, err := ProbeTimelineReader(bytes.NewReader(mp4))
			if err != nil {
				t.Fatal(err)
			}
			if info.Exact || info.FFmpegToEngineSamples != 0 {
				t.Fatalf("elst rate=0x%08x: got %+v, want Exact=false shift=0", rate, info)
			}
		}
	})

	t.Run("elst_v1_valid_and_overflow_and_priming_cap", func(t *testing.T) {
		// Valid v1 priming < 16384
		elstOK := makeELSTv1([]struct {
			dur  uint64
			mt   int64
			rate uint32
		}{{44100, 2112, 0x00010000}})
		info, err := ProbeTimelineReader(bytes.NewReader(buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, elstOK))))
		if err != nil {
			t.Fatal(err)
		}
		if !info.Exact || info.FFmpegToEngineSamples != -2112 {
			t.Fatalf("elst v1 2112: got %+v", info)
		}

		// Boundary 16383 -> Exact=true; 16384 and 3-second offset -> Exact=false, shift=0
		elst16383 := makeELSTv0([][3]uint32{{44100, 16383, 0x00010000}})
		info, _ = ProbeTimelineReader(bytes.NewReader(buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, elst16383))))
		if !info.Exact || info.FFmpegToEngineSamples != -16383 {
			t.Fatalf("elst 16383: got %+v", info)
		}
		for _, mt := range []uint32{16384, 44100 * 3} {
			elstBig := makeELSTv0([][3]uint32{{44100, mt, 0x00010000}})
			info, _ = ProbeTimelineReader(bytes.NewReader(buildTestMP4(buildAudioTrak("mp4a", 44100, 44100, elstBig))))
			if info.Exact || info.FFmpegToEngineSamples != 0 {
				t.Fatalf("elst %d: got %+v, want Exact=false shift=0", mt, info)
			}
		}

		// int64 multiplication overflow in media_time * sr
		elstOv := makeELSTv1([]struct {
			dur  uint64
			mt   int64
			rate uint32
		}{{1000, 1 << 62, 0x00010000}})
		info, err = ProbeTimelineReader(bytes.NewReader(buildTestMP4(buildAudioTrak("mp4a", 44100, 1000, elstOv))))
		if err != nil {
			t.Fatal(err)
		}
		if info.Exact || info.FFmpegToEngineSamples != 0 {
			t.Fatalf("elst overflow: got %+v, want Exact=false shift=0", info)
		}
	})

	t.Run("readMP4BoxHeader_overflow_guards", func(t *testing.T) {
		for _, rawSize := range []uint64{0x7fffffffffffffff, 0xffffffffffffffff, 0x8000000000000000, 15} {
			buf := make([]byte, 32)
			// Box at pos=8 with size=1 (64-bit extended size)
			binary.BigEndian.PutUint32(buf[8:12], 1)
			copy(buf[12:16], "moov")
			binary.BigEndian.PutUint64(buf[16:24], rawSize)
			if _, _, _, ok := readMP4BoxHeader(bytes.NewReader(buf), 8, int64(len(buf))); ok {
				t.Fatalf("readMP4BoxHeader accepted overflowing/invalid 64-bit size 0x%x", rawSize)
			}
		}
		if _, _, _, ok := readMP4BoxHeader(bytes.NewReader(make([]byte, 16)), -1, 16); ok {
			t.Fatal("readMP4BoxHeader accepted negative pos")
		}
		if _, _, _, ok := readMP4BoxHeader(bytes.NewReader(make([]byte, 16)), 20, 16); ok {
			t.Fatal("readMP4BoxHeader accepted pos > end")
		}
	})
}
