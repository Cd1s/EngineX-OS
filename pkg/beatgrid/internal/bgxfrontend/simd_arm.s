//go:build arm

#include "textflag.h"

// All ARMv7 NEON 32-bit WORD opcodes below were assembled and verified with
// arm-linux-gnueabihf-as (-march=armv7-a -mfpu=neon-vfpv4) + objdump.
// R10 (g) and R11 (linker temp) are never modified.

// func dotF32NEON(a, b *float32, n int) float32
TEXT ·dotF32NEON(SB), NOSPLIT, $0-16
	MOVW	a+0(FP), R0
	MOVW	b+4(FP), R1
	MOVW	n+8(FP), R2

	WORD	$0xf2c00050 // vmov.i32 q8, #0
	WORD	$0xf2c02050 // vmov.i32 q9, #0
	WORD	$0xf2c04050 // vmov.i32 q10, #0
	WORD	$0xf2c06050 // vmov.i32 q11, #0

	CMP	$16, R2
	BLT	dot4_check

dot16_loop:
	WORD	$0xf420028d // vld1.32 {d0-d3}, [r0]!
	WORD	$0xf421828d // vld1.32 {d8-d11}, [r1]!
	WORD	$0xf2400d58 // vmla.f32 q8, q0, q4
	WORD	$0xf2422d5a // vmla.f32 q9, q1, q5
	WORD	$0xf420428d // vld1.32 {d4-d7}, [r0]!
	WORD	$0xf421c28d // vld1.32 {d12-d15}, [r1]!
	WORD	$0xf2444d5c // vmla.f32 q10, q2, q6
	WORD	$0xf2466d5e // vmla.f32 q11, q3, q7
	SUB	$16, R2
	CMP	$16, R2
	BGE	dot16_loop

	WORD	$0xf2400de2 // vadd.f32 q8, q8, q9
	WORD	$0xf2444de6 // vadd.f32 q10, q10, q11
	WORD	$0xf2400de4 // vadd.f32 q8, q8, q10

dot4_check:
	CMP	$4, R2
	BLT	dot_reduce

dot4_loop:
	WORD	$0xf4200a8d // vld1.32 {d0-d1}, [r0]!
	WORD	$0xf4218a8d // vld1.32 {d8-d9}, [r1]!
	WORD	$0xf2400d58 // vmla.f32 q8, q0, q4
	SUB	$4, R2
	CMP	$4, R2
	BGE	dot4_loop

dot_reduce:
	WORD	$0xf2000da1 // vadd.f32 d0, d16, d17
	WORD	$0xf3000d00 // vpadd.f32 d0, d0, d0 (result in s0 = F0)

	CMP	$0, R2
	BLE	dot_done

dot1_loop:
	MOVF	(R0), F1
	ADD	$4, R0
	MOVF	(R1), F2
	ADD	$4, R1
	MULF	F2, F1
	ADDF	F1, F0
	SUB.S	$1, R2
	BNE	dot1_loop

dot_done:
	MOVF	F0, ret+12(FP)
	RET

// func resampleDecim2SymNEON(src, fHalf *float32, fCenter float32, dst *float32, nOut, half int)
// Requires nOut > 0, nOut % 4 == 0, half > 0.
TEXT ·resampleDecim2SymNEON(SB), NOSPLIT, $0-24
	MOVW	src+0(FP), R0
	MOVW	fHalf+4(FP), R1
	MOVW	fCenter+8(FP), R5
	MOVW	dst+12(FP), R2
	MOVW	nOut+16(FP), R3
	MOVW	half+20(FP), R4

	WORD	$0xeeae5b90 // vdup.32 q15, r5 (fCenter)
	MOVW	R4<<3, R12  // 2 * half * 4 bytes

res_outer:
	ADD	R4<<2, R0, R6
	WORD	$0xf426038f // vld2.32 {d0-d3}, [r6] -> q0 = 4 stride-2 center samples
	WORD	$0xf3400d7e // vmul.f32 q8, q0, q15
	WORD	$0xf2c02050 // vmov.i32 q9, #0

	MOVW	R0, R6
	ADD	R12, R0, R7
	MOVW	R1, R8
	MOVW	R4, R9

	CMP	$2, R9
	BLT	res_k_tail

res_k2_loop:
	WORD	$0xf428c78d // vld1.32 {d12}, [r8]! -> d12[0]=f[k], d12[1]=f[k+1]

	WORD	$0xf426038f // vld2.32 {d0-d3}, [r6]
	WORD	$0xf427438f // vld2.32 {d4-d7}, [r7]
	WORD	$0xf2000d44 // vadd.f32 q0, q0, q2
	WORD	$0xf3e0014c // vmla.f32 q8, q0, d12[0]
	ADD	$4, R6
	SUB	$4, R7

	WORD	$0xf426038f // vld2.32 {d0-d3}, [r6]
	WORD	$0xf427438f // vld2.32 {d4-d7}, [r7]
	WORD	$0xf2000d44 // vadd.f32 q0, q0, q2
	WORD	$0xf3e0216c // vmla.f32 q9, q0, d12[1]
	ADD	$4, R6
	SUB	$4, R7

	SUB	$2, R9
	CMP	$2, R9
	BGE	res_k2_loop

res_k_tail:
	CMP	$1, R9
	BLT	res_store
	WORD	$0xf4a8c80f // vld1.32 {d12[0]}, [r8]
	WORD	$0xf426038f // vld2.32 {d0-d3}, [r6]
	WORD	$0xf427438f // vld2.32 {d4-d7}, [r7]
	WORD	$0xf2000d44 // vadd.f32 q0, q0, q2
	WORD	$0xf3e0014c // vmla.f32 q8, q0, d12[0]

res_store:
	WORD	$0xf2400de2 // vadd.f32 q8, q8, q9
	WORD	$0xf4420a8d // vst1.32 {d16-d17}, [r2]!
	ADD	$32, R0     // advance src by 8 samples (4 stride-2 outputs)
	SUB.S	$4, R3
	BGT	res_outer
	RET

// func magScaleF32NEON(re, im, dst *float32, scale float32, n int)
// Requires n > 0, n % 4 == 0.
TEXT ·magScaleF32NEON(SB), NOSPLIT, $0-20
	MOVW	re+0(FP), R0
	MOVW	im+4(FP), R1
	MOVW	dst+8(FP), R2
	MOVW	scale+12(FP), R4
	MOVW	n+16(FP), R3

	WORD	$0xeeae4b90 // vdup.32 q15, r4

mag_loop:
	WORD	$0xf4200a8d // vld1.32 {d0-d1}, [r0]!
	WORD	$0xf4212a8d // vld1.32 {d2-d3}, [r1]!
	WORD	$0xf3000d50 // vmul.f32 q0, q0, q0
	WORD	$0xf2020d52 // vmla.f32 q0, q1, q1
	WORD	$0xeeb10ac0 // vsqrt.f32 s0, s0
	WORD	$0xeef10ae0 // vsqrt.f32 s1, s1
	WORD	$0xeeb11ac1 // vsqrt.f32 s2, s2
	WORD	$0xeef11ae1 // vsqrt.f32 s3, s3
	WORD	$0xf3000d7e // vmul.f32 q0, q0, q15
	WORD	$0xf4020a8d // vst1.32 {d0-d1}, [r2]!
	SUB.S	$4, R3
	BGT	mag_loop
	RET

// func onsetFluxNEON(re, im, prevLog, coeffs *float32, n, initOnly int) float32
// Requires n > 0, n % 4 == 0.
TEXT ·onsetFluxNEON(SB), NOSPLIT, $0-28
	MOVW	re+0(FP), R0
	MOVW	im+4(FP), R1
	MOVW	prevLog+8(FP), R2
	MOVW	coeffs+12(FP), R4
	MOVW	n+16(FP), R3

	// Load constants into q8..q15 and polynomial coeffs into q4, q5
	MOVW	$0x42c80000, R5  // float32(100.0)
	MOVW	$0x3f800000, R6  // float32(1.0)
	MOVW	$0x004afb0d, R7  // 0x3f800000 - 0x3f3504f3
	MOVW	$127, R8
	MOVW	$0x007fffff, R9
	MOVW	$0x3f3504f3, R12
	WORD	$0xeea05b90 // vdup.32 q8, r5   (100.0)
	WORD	$0xeea26b90 // vdup.32 q9, r6   (1.0)
	WORD	$0xeea47b90 // vdup.32 q10, r7  (off)
	WORD	$0xeea68b90 // vdup.32 q11, r8  (127)
	WORD	$0xeea89b90 // vdup.32 q12, r9  (0x007fffff)
	WORD	$0xeeaacb90 // vdup.32 q13, r12 (0x3f3504f3)
	WORD	$0xf2c0c050 // vmov.i32 q14, #0 (0.0)
	WORD	$0xf2c0e050 // vmov.i32 q15, #0 (fluxAcc)
	WORD	$0xf424828f // vld1.32 {d8-d11}, [r4] -> q4, q5 = [c8..c2, ln2]

	MOVW	initOnly+20(FP), R5

onset_loop:
	WORD	$0xf4200a8d // vld1.32 {d0-d1}, [r0]! (re)
	WORD	$0xf4212a8d // vld1.32 {d2-d3}, [r1]! (im)
	WORD	$0xf3000d50 // vmul.f32 q0, q0, q0
	WORD	$0xf2020d52 // vmla.f32 q0, q1, q1
	WORD	$0xeeb10ac0 // vsqrt.f32 s0, s0
	WORD	$0xeef10ae0 // vsqrt.f32 s1, s1
	WORD	$0xeeb11ac1 // vsqrt.f32 s2, s2
	WORD	$0xeef11ae1 // vsqrt.f32 s3, s3
	WORD	$0xf3000d70 // vmul.f32 q0, q0, q8  (x = 100 * mag)
	WORD	$0xf2002d62 // vadd.f32 q1, q0, q9  (y = 1 + x)
	WORD	$0xf2224864 // vadd.i32 q2, q1, q10 (b2 = y_u32 + off)
	WORD	$0xf3a96054 // vshr.u32 q3, q2, #23
	WORD	$0xf3266866 // vsub.i32 q3, q3, q11 (e)
	WORD	$0xf3bb6646 // vcvt.f32.s32 q3, q3  (float32(e))
	WORD	$0xf2044178 // vand q2, q2, q12
	WORD	$0xf224486a // vadd.i32 q2, q2, q13 (mBits)
	WORD	$0xf2244d62 // vsub.f32 q2, q2, q9  (f = m - 1.0)

	// Degree-8 Horner polynomial using q4, q5 = [c8, c7, c6, c5, c4, c3, c2, ln2]
	WORD	$0xf3b4cc48 // vdup.32 q6, d8[0]  (c8)
	WORD	$0xf3bcec48 // vdup.32 q7, d8[1]  (c7)
	WORD	$0xf20ced54 // vmla.f32 q7, q6, q2
	WORD	$0xf3b4cc49 // vdup.32 q6, d9[0]  (c6)
	WORD	$0xf20ecd54 // vmla.f32 q6, q7, q2
	WORD	$0xf3bcec49 // vdup.32 q7, d9[1]  (c5)
	WORD	$0xf20ced54 // vmla.f32 q7, q6, q2
	WORD	$0xf3b4cc4a // vdup.32 q6, d10[0] (c4)
	WORD	$0xf20ecd54 // vmla.f32 q6, q7, q2
	WORD	$0xf3bcec4a // vdup.32 q7, d10[1] (c3)
	WORD	$0xf20ced54 // vmla.f32 q7, q6, q2
	WORD	$0xf3b4cc4b // vdup.32 q6, d11[0] (c2)
	WORD	$0xf20ecd54 // vmla.f32 q6, q7, q2
	WORD	$0xf304ed54 // vmul.f32 q7, q2, q2 (f*f)
	WORD	$0xf20e4d5c // vmla.f32 q2, q7, q6 (f + f*f*p)
	WORD	$0xf3a6416b // vmla.f32 q2, q3, d11[1] (lv = e*ln2 + f + f*f*p)

	CMP	$0, R5
	BNE	onset_init_only

	WORD	$0xf4220a8f // vld1.32 {d0-d1}, [r2]  (prev)
	WORD	$0xf4024a8d // vst1.32 {d4-d5}, [r2]! (prevLog = lv)
	WORD	$0xf2240d40 // vsub.f32 q0, q2, q0    (diff)
	WORD	$0xf2000f6c // vmax.f32 q0, q0, q14   (max(diff, 0))
	WORD	$0xf24eedc0 // vadd.f32 q15, q15, q0  (fluxAcc += diff)
	SUB.S	$4, R3
	BGT	onset_loop
	B	onset_done

onset_init_only:
	WORD	$0xf4024a8d // vst1.32 {d4-d5}, [r2]! (prevLog = lv)
	SUB.S	$4, R3
	BGT	onset_loop

onset_done:
	WORD	$0xf20e0daf // vadd.f32 d0, d30, d31
	WORD	$0xf3000d00 // vpadd.f32 d0, d0, d0
	MOVF	F0, ret+24(FP)
	RET

// func fft32Radix4StageNEON(re, im, stageW *float32, nGroups, q int)
// Executes one complete radix-4 FFT stage (nGroups groups of 4*q complex elements)
// processing 4 complex butterflies simultaneously in ARMv7 NEON.
// Requires q >= 4, q % 4 == 0, nGroups > 0.
TEXT ·fft32Radix4StageNEON(SB), NOSPLIT, $0-20
	MOVW	re+0(FP), R0
	MOVW	im+4(FP), R4
	MOVW	nGroups+12(FP), R12
	MOVW	q+16(FP), R9
	MOVW	R9<<2, R9          // qBytes = q * 4

	ADD	R9, R0, R1         // re1
	ADD	R9, R1, R2         // re2
	ADD	R9, R2, R3         // re3
	ADD	R9, R4, R5         // im1
	ADD	R9, R5, R6         // im2
	ADD	R9, R6, R7         // im3

fft4_group:
	MOVW	stageW+8(FP), R8
	MOVW	q+16(FP), R9
	MOVW	R9>>2, R9          // j4 = q / 4

fft4_inner:
	// x1' = w1 * x1 -> q4 (r1), q5 (i1)
	WORD	$0xf428028d // vld1.32 {d0-d3}, [r8]!
	WORD	$0xf4214a8f // vld1.32 {d4-d5}, [r1]
	WORD	$0xf4256a8f // vld1.32 {d6-d7}, [r5]
	WORD	$0xf3008d54 // vmul.f32 q4, q0, q2
	WORD	$0xf2228d56 // vmls.f32 q4, q1, q3
	WORD	$0xf300ad56 // vmul.f32 q5, q0, q3
	WORD	$0xf202ad54 // vmla.f32 q5, q1, q2

	// x2' = w2 * x2 -> q6 (r2), q7 (i2)
	WORD	$0xf428028d // vld1.32 {d0-d3}, [r8]!
	WORD	$0xf4224a8f // vld1.32 {d4-d5}, [r2]
	WORD	$0xf4266a8f // vld1.32 {d6-d7}, [r6]
	WORD	$0xf300cd54 // vmul.f32 q6, q0, q2
	WORD	$0xf222cd56 // vmls.f32 q6, q1, q3
	WORD	$0xf300ed56 // vmul.f32 q7, q0, q3
	WORD	$0xf202ed54 // vmla.f32 q7, q1, q2

	// x3' = w3 * x3 -> q8 (r3), q9 (i3)
	WORD	$0xf428028d // vld1.32 {d0-d3}, [r8]!
	WORD	$0xf4234a8f // vld1.32 {d4-d5}, [r3]
	WORD	$0xf4276a8f // vld1.32 {d6-d7}, [r7]
	WORD	$0xf3400d54 // vmul.f32 q8, q0, q2
	WORD	$0xf2620d56 // vmls.f32 q8, q1, q3
	WORD	$0xf3402d56 // vmul.f32 q9, q0, q3
	WORD	$0xf2422d54 // vmla.f32 q9, q1, q2

	// Load x0 -> q0 (r0), q1 (i0)
	WORD	$0xf4200a8f // vld1.32 {d0-d1}, [r0]
	WORD	$0xf4242a8f // vld1.32 {d2-d3}, [r4]

	// Radix-4 butterfly
	WORD	$0xf2404d4c // vadd.f32 q10, q0, q6
	WORD	$0xf2606d4c // vsub.f32 q11, q0, q6
	WORD	$0xf2428d4e // vadd.f32 q12, q1, q7
	WORD	$0xf262ad4e // vsub.f32 q13, q1, q7
	WORD	$0xf248cd60 // vadd.f32 q14, q4, q8
	WORD	$0xf26aed62 // vsub.f32 q15, q5, q9
	WORD	$0xf20a4d62 // vadd.f32 q2, q5, q9
	WORD	$0xf2206dc8 // vsub.f32 q3, q8, q4

	// Store out0..out3 and post-increment all 8 pointers by 16 bytes
	WORD	$0xf2040dec // vadd.f32 q0, q10, q14
	WORD	$0xf2082dc4 // vadd.f32 q1, q12, q2
	WORD	$0xf4000a8d // vst1.32 {d0-d1}, [r0]!
	WORD	$0xf4042a8d // vst1.32 {d2-d3}, [r4]!

	WORD	$0xf2240dec // vsub.f32 q0, q10, q14
	WORD	$0xf2282dc4 // vsub.f32 q1, q12, q2
	WORD	$0xf4020a8d // vst1.32 {d0-d1}, [r2]!
	WORD	$0xf4062a8d // vst1.32 {d2-d3}, [r6]!

	WORD	$0xf2060dee // vadd.f32 q0, q11, q15
	WORD	$0xf20a2dc6 // vadd.f32 q1, q13, q3
	WORD	$0xf4010a8d // vst1.32 {d0-d1}, [r1]!
	WORD	$0xf4052a8d // vst1.32 {d2-d3}, [r5]!

	WORD	$0xf2260dee // vsub.f32 q0, q11, q15
	WORD	$0xf22a2dc6 // vsub.f32 q1, q13, q3
	WORD	$0xf4030a8d // vst1.32 {d0-d1}, [r3]!
	WORD	$0xf4072a8d // vst1.32 {d2-d3}, [r7]!

	SUB.S	$1, R9
	BGT	fft4_inner

	SUB.S	$1, R12
	BLE	fft4_done

	// Advance all 8 pointers by 3 * q * 4 bytes to the next radix-4 group
	MOVW	q+16(FP), R9
	ADD	R9<<1, R9, R9      // 3 * q
	MOVW	R9<<2, R9          // 3 * q * 4 bytes
	ADD	R9, R0
	ADD	R9, R1
	ADD	R9, R2
	ADD	R9, R3
	ADD	R9, R4
	ADD	R9, R5
	ADD	R9, R6
	ADD	R9, R7
	B	fft4_group

fft4_done:
	RET
