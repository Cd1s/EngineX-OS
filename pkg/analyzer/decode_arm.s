//go:build arm

#include "textflag.h"

// func decodeWAVStereo16NEON(src *byte, dst *float32, frames int)
// Converts interleaved little-endian stereo int16 PCM to mono float32 in [-1, 1].
// Requires frames > 0 and frames % 4 == 0.
TEXT ·decodeWAVStereo16NEON(SB), NOSPLIT, $0-12
	MOVW	src+0(FP), R0
	MOVW	dst+4(FP), R1
	MOVW	frames+8(FP), R2

	// float32(0.5 / 32768.0) = float32(1.0 / 65536.0) = 0x37800000
	MOVW	$0x37800000, R3
	WORD	$0xeeae3b90 // vdup.32 q15, r3

wav16_loop:
	WORD	$0xf420084d // vld2.16 {d0-d1}, [r0]!
	WORD	$0xf2902001 // vaddl.s16 q1, d0, d1
	WORD	$0xf3bb2642 // vcvt.f32.s32 q1, q1
	WORD	$0xf3022d7e // vmul.f32 q1, q1, q15
	WORD	$0xf4012a8d // vst1.32 {d2-d3}, [r1]!
	SUB.S	$4, R2
	BGT	wav16_loop
	RET
