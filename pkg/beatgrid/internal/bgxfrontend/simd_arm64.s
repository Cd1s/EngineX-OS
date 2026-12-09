//go:build arm64

#include "textflag.h"

// func dotF32NEON64(a, b *float32, n int) float32
TEXT ·dotF32NEON64(SB), NOSPLIT, $0-28
	MOVD	a+0(FP), R0
	MOVD	b+8(FP), R1
	MOVD	n+16(FP), R2

	VEOR	V8.B16, V8.B16, V8.B16
	VEOR	V9.B16, V9.B16, V9.B16
	VEOR	V10.B16, V10.B16, V10.B16
	VEOR	V11.B16, V11.B16, V11.B16

	CMP	$16, R2
	BLT	dot64_4_check

dot64_16_loop:
	VLD1.P	32(R0), [V0.S4, V1.S4]
	VLD1.P	32(R1), [V4.S4, V5.S4]
	VFMLA	V4.S4, V0.S4, V8.S4
	VFMLA	V5.S4, V1.S4, V9.S4
	VLD1.P	32(R0), [V2.S4, V3.S4]
	VLD1.P	32(R1), [V6.S4, V7.S4]
	VFMLA	V6.S4, V2.S4, V10.S4
	VFMLA	V7.S4, V3.S4, V11.S4
	SUB	$16, R2
	CMP	$16, R2
	BGE	dot64_16_loop

	VFADD	V9.S4, V8.S4, V8.S4
	VFADD	V11.S4, V10.S4, V10.S4
	VFADD	V10.S4, V8.S4, V8.S4

dot64_4_check:
	CMP	$4, R2
	BLT	dot64_reduce

dot64_4_loop:
	VLD1.P	16(R0), [V0.S4]
	VLD1.P	16(R1), [V4.S4]
	VFMLA	V4.S4, V0.S4, V8.S4
	SUB	$4, R2
	CMP	$4, R2
	BGE	dot64_4_loop

dot64_reduce:
	// Horizontal sum of V8.S4 into F0 (s0)
	VFADDP	V8.S4, V8.S4, V0.S4
	VFADDP	V0.S2, V0.S2, V0.S2

	CBZ	R2, dot64_done

dot64_1_loop:
	FMOVS.P	4(R0), F1
	FMOVS.P	4(R1), F2
	FMULS	F2, F1, F1
	FADDS	F1, F0, F0
	SUBS	$1, R2
	BNE	dot64_1_loop

dot64_done:
	FMOVS	F0, ret+24(FP)
	RET

// func resampleDecim2SymNEON64(src, fHalf *float32, fCenter float32, dst *float32, nOut, half int)
// Requires nOut > 0, nOut % 4 == 0, half > 0.
TEXT ·resampleDecim2SymNEON64(SB), NOSPLIT, $0-48
	MOVD	src+0(FP), R0
	MOVD	fHalf+8(FP), R1
	FMOVS	fCenter+16(FP), F15
	MOVD	dst+24(FP), R2
	MOVD	nOut+32(FP), R3
	MOVD	half+40(FP), R4

	VDUP	V15.S[0], V15.S4
	LSL	$3, R4, R12     // 2 * half * 4 bytes
	LSL	$2, R4, R11     // half * 4 bytes

res64_outer:
	ADD	R11, R0, R6
	VLD2	(R6), [V0.S4, V1.S4]
	VFMUL	V15.S4, V0.S4, V8.S4
	VEOR	V9.B16, V9.B16, V9.B16

	MOVD	R0, R6
	ADD	R12, R0, R7
	MOVD	R1, R8
	MOVD	R4, R9

	CMP	$2, R9
	BLT	res64_k_tail

res64_k2_loop:
	VLD1.P	8(R8), [V12.S2]
	VDUP	V12.S[0], V13.S4
	VDUP	V12.S[1], V14.S4

	VLD2	(R6), [V0.S4, V1.S4]
	VLD2	(R7), [V2.S4, V3.S4]
	VFADD	V2.S4, V0.S4, V0.S4
	VFMLA	V13.S4, V0.S4, V8.S4
	ADD	$4, R6
	SUB	$4, R7

	VLD2	(R6), [V0.S4, V1.S4]
	VLD2	(R7), [V2.S4, V3.S4]
	VFADD	V2.S4, V0.S4, V0.S4
	VFMLA	V14.S4, V0.S4, V9.S4
	ADD	$4, R6
	SUB	$4, R7

	SUB	$2, R9
	CMP	$2, R9
	BGE	res64_k2_loop

res64_k_tail:
	CMP	$1, R9
	BLT	res64_store
	FMOVS	(R8), F13
	VDUP	V13.S[0], V13.S4
	VLD2	(R6), [V0.S4, V1.S4]
	VLD2	(R7), [V2.S4, V3.S4]
	VFADD	V2.S4, V0.S4, V0.S4
	VFMLA	V13.S4, V0.S4, V8.S4

res64_store:
	VFADD	V9.S4, V8.S4, V8.S4
	VST1.P	[V8.S4], 16(R2)
	ADD	$32, R0
	SUBS	$4, R3
	BGT	res64_outer
	RET
