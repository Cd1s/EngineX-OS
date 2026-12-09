package analyzer

func decodeStereo16Scalar(raw []byte, dst []float32, frames int) {
	const scaleStereo16 = float32(0.5 / 32768.0)
	i := 0
	for ; i+3 < frames; i += 4 {
		off := i * 4
		b := raw[off : off+16]
		l0 := int32(int16(uint16(b[0]) | uint16(b[1])<<8))
		r0 := int32(int16(uint16(b[2]) | uint16(b[3])<<8))
		l1 := int32(int16(uint16(b[4]) | uint16(b[5])<<8))
		r1 := int32(int16(uint16(b[6]) | uint16(b[7])<<8))
		l2 := int32(int16(uint16(b[8]) | uint16(b[9])<<8))
		r2 := int32(int16(uint16(b[10]) | uint16(b[11])<<8))
		l3 := int32(int16(uint16(b[12]) | uint16(b[13])<<8))
		r3 := int32(int16(uint16(b[14]) | uint16(b[15])<<8))
		dst[i] = float32(l0+r0) * scaleStereo16
		dst[i+1] = float32(l1+r1) * scaleStereo16
		dst[i+2] = float32(l2+r2) * scaleStereo16
		dst[i+3] = float32(l3+r3) * scaleStereo16
	}
	for ; i < frames; i++ {
		off := i * 4
		l := int32(int16(uint16(raw[off]) | uint16(raw[off+1])<<8))
		r := int32(int16(uint16(raw[off+2]) | uint16(raw[off+3])<<8))
		dst[i] = float32(l+r) * scaleStereo16
	}
}
