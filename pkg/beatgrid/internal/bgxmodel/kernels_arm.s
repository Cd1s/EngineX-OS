//go:build arm

#include "textflag.h"

// All ARMv7 NEON 32-bit WORD opcodes below were assembled and verified with
// arm-linux-gnueabihf-as (-march=armv7-a -mfpu=neon-vfpv4) + objdump.
// R10 (g) and R11 (linker temp) are never modified.

// func sgemmMicro4x8NEON(a, w, c *float32, kPad, ldaBytes, ldcBytes int)
// Computes C[0..3, 0..7] = A[0..3, 0..kPad-1] * W_panel[0..kPad-1, 0..7].
// Requires kPad > 0 and kPad % 4 == 0.
TEXT ·sgemmMicro4x8NEON(SB), NOSPLIT, $0-24
	MOVW	a+0(FP), R0
	MOVW	ldaBytes+16(FP), R12
	ADD	R12, R0, R1
	ADD	R12, R1, R2
	ADD	R12, R2, R3
	MOVW	w+4(FP), R4
	MOVW	kPad+12(FP), R9
	MOVW	R9>>2, R9

	// Zero 8 quad accumulators q8..q15 (4 rows x 8 cols)
	WORD	$0xf2c00050 // vmov.i32 q8, #0
	WORD	$0xf2c02050 // vmov.i32 q9, #0
	WORD	$0xf2c04050 // vmov.i32 q10, #0
	WORD	$0xf2c06050 // vmov.i32 q11, #0
	WORD	$0xf2c08050 // vmov.i32 q12, #0
	WORD	$0xf2c0a050 // vmov.i32 q13, #0
	WORD	$0xf2c0c050 // vmov.i32 q14, #0
	WORD	$0xf2c0e050 // vmov.i32 q15, #0

sg4x8_loop:
	// Load 4 elements from each of 4 input rows into q4..q7 (d8..d15)
	WORD	$0xf4208a8d // vld1.32 {d8-d9}, [r0]!
	WORD	$0xf421aa8d // vld1.32 {d10-d11}, [r1]!
	WORD	$0xf422ca8d // vld1.32 {d12-d13}, [r2]!
	WORD	$0xf423ea8d // vld1.32 {d14-d15}, [r3]!

	// k + 0
	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00148 // vmla.f32 q8, q0, d8[0]
	WORD	$0xf3e28148 // vmla.f32 q12, q1, d8[0]
	WORD	$0xf3e0214a // vmla.f32 q9, q0, d10[0]
	WORD	$0xf3e2a14a // vmla.f32 q13, q1, d10[0]
	WORD	$0xf3e0414c // vmla.f32 q10, q0, d12[0]
	WORD	$0xf3e2c14c // vmla.f32 q14, q1, d12[0]
	WORD	$0xf3e0614e // vmla.f32 q11, q0, d14[0]
	WORD	$0xf3e2e14e // vmla.f32 q15, q1, d14[0]

	// k + 1
	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00168 // vmla.f32 q8, q0, d8[1]
	WORD	$0xf3e28168 // vmla.f32 q12, q1, d8[1]
	WORD	$0xf3e0216a // vmla.f32 q9, q0, d10[1]
	WORD	$0xf3e2a16a // vmla.f32 q13, q1, d10[1]
	WORD	$0xf3e0416c // vmla.f32 q10, q0, d12[1]
	WORD	$0xf3e2c16c // vmla.f32 q14, q1, d12[1]
	WORD	$0xf3e0616e // vmla.f32 q11, q0, d14[1]
	WORD	$0xf3e2e16e // vmla.f32 q15, q1, d14[1]

	// k + 2
	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00149 // vmla.f32 q8, q0, d9[0]
	WORD	$0xf3e28149 // vmla.f32 q12, q1, d9[0]
	WORD	$0xf3e0214b // vmla.f32 q9, q0, d11[0]
	WORD	$0xf3e2a14b // vmla.f32 q13, q1, d11[0]
	WORD	$0xf3e0414d // vmla.f32 q10, q0, d13[0]
	WORD	$0xf3e2c14d // vmla.f32 q14, q1, d13[0]
	WORD	$0xf3e0614f // vmla.f32 q11, q0, d15[0]
	WORD	$0xf3e2e14f // vmla.f32 q15, q1, d15[0]

	// k + 3
	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00169 // vmla.f32 q8, q0, d9[1]
	WORD	$0xf3e28169 // vmla.f32 q12, q1, d9[1]
	WORD	$0xf3e0216b // vmla.f32 q9, q0, d11[1]
	WORD	$0xf3e2a16b // vmla.f32 q13, q1, d11[1]
	WORD	$0xf3e0416d // vmla.f32 q10, q0, d13[1]
	WORD	$0xf3e2c16d // vmla.f32 q14, q1, d13[1]
	WORD	$0xf3e0616f // vmla.f32 q11, q0, d15[1]
	WORD	$0xf3e2e16f // vmla.f32 q15, q1, d15[1]

	SUB.S	$1, R9
	BGT	sg4x8_loop

	MOVW	c+8(FP), R5
	MOVW	ldcBytes+20(FP), R12
	ADD	R12, R5, R6
	ADD	R12, R6, R7
	ADD	R12, R7, R8

	WORD	$0xf4450a8d // vst1.32 {d16-d17}, [r5]!
	WORD	$0xf4458a8f // vst1.32 {d24-d25}, [r5]
	WORD	$0xf4462a8d // vst1.32 {d18-d19}, [r6]!
	WORD	$0xf446aa8f // vst1.32 {d26-d27}, [r6]
	WORD	$0xf4474a8d // vst1.32 {d20-d21}, [r7]!
	WORD	$0xf447ca8f // vst1.32 {d28-d29}, [r7]
	WORD	$0xf4486a8d // vst1.32 {d22-d23}, [r8]!
	WORD	$0xf448ea8f // vst1.32 {d30-d31}, [r8]
	RET

// func sgemmMicro1x8NEON(a, w, c *float32, kPad int)
// Computes C[0..7] = A[0..kPad-1] * W_panel[0..kPad-1, 0..7].
// Requires kPad > 0 and kPad % 4 == 0.
TEXT ·sgemmMicro1x8NEON(SB), NOSPLIT, $0-16
	MOVW	a+0(FP), R0
	MOVW	w+4(FP), R4
	MOVW	c+8(FP), R5
	MOVW	kPad+12(FP), R9
	MOVW	R9>>2, R9

	WORD	$0xf2c00050 // vmov.i32 q8, #0
	WORD	$0xf2c08050 // vmov.i32 q12, #0

sg1x8_loop:
	WORD	$0xf4208a8d // vld1.32 {d8-d9}, [r0]!

	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00148 // vmla.f32 q8, q0, d8[0]
	WORD	$0xf3e28148 // vmla.f32 q12, q1, d8[0]

	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00168 // vmla.f32 q8, q0, d8[1]
	WORD	$0xf3e28168 // vmla.f32 q12, q1, d8[1]

	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00149 // vmla.f32 q8, q0, d9[0]
	WORD	$0xf3e28149 // vmla.f32 q12, q1, d9[0]

	WORD	$0xf424028d // vld1.32 {d0-d3}, [r4]!
	WORD	$0xf3e00169 // vmla.f32 q8, q0, d9[1]
	WORD	$0xf3e28169 // vmla.f32 q12, q1, d9[1]

	SUB.S	$1, R9
	BGT	sg1x8_loop

	WORD	$0xf4450a8d // vst1.32 {d16-d17}, [r5]!
	WORD	$0xf4458a8f // vst1.32 {d24-d25}, [r5]
	RET

// func diagSSMPassNEON(x, buf, params, state *float32, T, hVec4, deltaRowBytes, addToBuf int)
// Runs a full forward (addToBuf==0) or backward-add (addToBuf!=0) complex diagonal SSM pass
// across T frames x (hVec4*4) channels in 4-channel-wide float32 NEON.
TEXT ·diagSSMPassNEON(SB), NOSPLIT, $0-32
	MOVW	x+0(FP), R0
	MOVW	buf+4(FP), R1
	MOVW	params+8(FP), R8
	MOVW	state+12(FP), R9
	MOVW	T+16(FP), R5
	MOVW	hVec4+20(FP), R12
	MOVW	deltaRowBytes+24(FP), R6
	MOVW	addToBuf+28(FP), R7

	CMP	$0, R7
	BNE	ssm_bw_frame

ssm_fw_frame:
	MOVW	R8, R2
	MOVW	R9, R3
	MOVW	R12, R4

ssm_fw_ch:
	WORD	$0xf4200a8d // vld1.32 {d0-d1}, [r0]!    (x)
	WORD	$0xf422428d // vld1.32 {d4-d7}, [r2]!    (bnS, bnB)
	WORD	$0xf2006d54 // vmla.f32 q3, q0, q2       (u = bnB + x*bnS)
	WORD	$0xf422828d // vld1.32 {d8-d11}, [r2]!   (ar, ai)
	WORD	$0xf422c28d // vld1.32 {d12-d15}, [r2]!  (gam, cr)
	WORD	$0xf462028d // vld1.32 {d16-d19}, [r2]!  (ci, skip)
	WORD	$0xf463428f // vld1.32 {d20-d23}, [r3]   (sr, si)
	WORD	$0xf3488d74 // vmul.f32 q12, q4, q10     (ar*sr)
	WORD	$0xf26a8d76 // vmls.f32 q12, q5, q11     (ar*sr - ai*si)
	WORD	$0xf24c8d56 // vmla.f32 q12, q6, q3      (nsr)
	WORD	$0xf34aad74 // vmul.f32 q13, q5, q10     (ai*sr)
	WORD	$0xf248ad76 // vmla.f32 q13, q4, q11     (nsi)
	WORD	$0xf443828d // vst1.32 {d24-d27}, [r3]!  (store sr, si)
	WORD	$0xf34ecd78 // vmul.f32 q14, q7, q12     (cr*nsr)
	WORD	$0xf260cdfa // vmls.f32 q14, q8, q13     (cr*nsr - ci*nsi)
	WORD	$0xf242cdd6 // vmla.f32 q14, q9, q3      (y)
	WORD	$0xf441ca8d // vst1.32 {d28-d29}, [r1]!  (buf = y)
	SUB.S	$1, R4
	BGT	ssm_fw_ch

	ADD	R6, R0
	ADD	R6, R1
	SUB.S	$1, R5
	BGT	ssm_fw_frame
	RET

ssm_bw_frame:
	MOVW	R8, R2
	MOVW	R9, R3
	MOVW	R12, R4

ssm_bw_ch:
	WORD	$0xf4200a8d // vld1.32 {d0-d1}, [r0]!    (x)
	WORD	$0xf422428d // vld1.32 {d4-d7}, [r2]!    (bnS, bnB)
	WORD	$0xf2006d54 // vmla.f32 q3, q0, q2       (u)
	WORD	$0xf422828d // vld1.32 {d8-d11}, [r2]!   (ar, ai)
	WORD	$0xf422c28d // vld1.32 {d12-d15}, [r2]!  (gam, cr)
	WORD	$0xf462028d // vld1.32 {d16-d19}, [r2]!  (ci, skip)
	WORD	$0xf463428f // vld1.32 {d20-d23}, [r3]   (sr, si)
	WORD	$0xf3488d74 // vmul.f32 q12, q4, q10
	WORD	$0xf26a8d76 // vmls.f32 q12, q5, q11
	WORD	$0xf24c8d56 // vmla.f32 q12, q6, q3      (nsr)
	WORD	$0xf34aad74 // vmul.f32 q13, q5, q10
	WORD	$0xf248ad76 // vmla.f32 q13, q4, q11     (nsi)
	WORD	$0xf443828d // vst1.32 {d24-d27}, [r3]!  (store sr, si)
	WORD	$0xf34ecd78 // vmul.f32 q14, q7, q12
	WORD	$0xf260cdfa // vmls.f32 q14, q8, q13
	WORD	$0xf242cdd6 // vmla.f32 q14, q9, q3      (y_bw)
	WORD	$0xf461ea8f // vld1.32 {d30-d31}, [r1]   (y_fw)
	WORD	$0xf24ccdee // vadd.f32 q14, q14, q15    (y_fw + y_bw)
	WORD	$0xf441ca8d // vst1.32 {d28-d29}, [r1]!  (buf = y_fw + y_bw)
	SUB.S	$1, R4
	BGT	ssm_bw_ch

	ADD	R6, R0
	ADD	R6, R1
	SUB.S	$1, R5
	BGT	ssm_bw_frame
	RET

// func geluInplaceNEON(x, coeffs *float32, n4 int)
// Evaluates GELU(x) = x * sigmoid(x*(1.5957691216 + 0.0713548163*x^2)) in-place
// across n4*4 float32 elements in ARMv7 NEON (< 5e-4 max error vs exact erf GELU).
TEXT ·geluInplaceNEON(SB), NOSPLIT, $0-12
	MOVW	x+0(FP), R0
	MOVW	coeffs+4(FP), R3
	MOVW	n4+8(FP), R2

	WORD	$0xf423828d // vld1.32 {d8-d11}, [r3]!
	WORD	$0xf423c28f // vld1.32 {d12-d15}, [r3]
	WORD	$0xf3fc8c4b // vdup.32 q12, d11[1] (-86.0)
	WORD	$0xf3f4ac4c // vdup.32 q13, d12[0] (+86.0)
	WORD	$0xf3fccc4c // vdup.32 q14, d12[1] (127.5)
	WORD	$0xf3f4ec4d // vdup.32 q15, d13[0] (127.0)

gelu_loop:
	WORD	$0xf4200a8f // vld1.32 {d0-d1}, [r0]
	WORD	$0xf3002d50 // vmul.f32 q1, q0, q0
	WORD	$0xf3bc4c4d // vdup.32 q2, d13[1]
	WORD	$0xf3a2414e // vmla.f32 q2, q1, d14[0]
	WORD	$0xf3002d54 // vmul.f32 q1, q0, q2
	WORD	$0xf3b927c2 // vneg.f32 q1, q1
	WORD	$0xf2022f68 // vmax.f32 q1, q1, q12
	WORD	$0xf2222f6a // vmin.f32 q1, q1, q13
	WORD	$0xf3a2296a // vmul.f32 q1, q1, d10[1]
	WORD	$0xf2024d6c // vadd.f32 q2, q1, q14
	WORD	$0xf3fb0744 // vcvt.s32.f32 q8, q2
	WORD	$0xf3bb6660 // vcvt.f32.s32 q3, q8
	WORD	$0xf2022d6e // vadd.f32 q1, q1, q15
	WORD	$0xf2222d46 // vsub.f32 q1, q1, q3
	WORD	$0xf2f70570 // vshl.s32 q8, q8, #23
	WORD	$0xf3f42c4a // vdup.32 q9, d10[0]
	WORD	$0xf3fc4c49 // vdup.32 q10, d9[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c49 // vdup.32 q9, d9[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3fc4c48 // vdup.32 q10, d8[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c48 // vdup.32 q9, d8[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3400df2 // vmul.f32 q8, q8, q9
	WORD	$0xf3f42c4b // vdup.32 q9, d11[0]
	WORD	$0xf2400de2 // vadd.f32 q8, q8, q9
	WORD	$0xf3fb2560 // vrecpe.f32 q9, q8
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf3000d72 // vmul.f32 q0, q0, q9
	WORD	$0xf4000a8d // vst1.32 {d0-d1}, [r0]!
	SUB.S	$1, R2
	BGT	gelu_loop
	RET

// func addBiasGeluRowsNEON(data, bias, coeffs *float32, rows, cols4, deltaRowBytes int)
TEXT ·addBiasGeluRowsNEON(SB), NOSPLIT, $0-24
	MOVW	data+0(FP), R0
	MOVW	bias+4(FP), R8
	MOVW	coeffs+8(FP), R3
	MOVW	rows+12(FP), R2
	MOVW	cols4+16(FP), R9
	MOVW	deltaRowBytes+20(FP), R7

	WORD	$0xf423828d // vld1.32 {d8-d11}, [r3]!
	WORD	$0xf423c28f // vld1.32 {d12-d15}, [r3]
	WORD	$0xf3fc8c4b // vdup.32 q12, d11[1] (-86.0)
	WORD	$0xf3f4ac4c // vdup.32 q13, d12[0] (+86.0)
	WORD	$0xf3fccc4c // vdup.32 q14, d12[1] (127.5)
	WORD	$0xf3f4ec4d // vdup.32 q15, d13[0] (127.0)

abg_row:
	MOVW	R8, R1
	MOVW	R9, R6

abg_col:
	WORD	$0xf4200a8f // vld1.32 {d0-d1}, [r0]
	WORD	$0xf4214a8d // vld1.32 {d4-d5}, [r1]!
	WORD	$0xf2000d44 // vadd.f32 q0, q0, q2
	WORD	$0xf3002d50 // vmul.f32 q1, q0, q0
	WORD	$0xf3bc4c4d // vdup.32 q2, d13[1]
	WORD	$0xf3a2414e // vmla.f32 q2, q1, d14[0]
	WORD	$0xf3002d54 // vmul.f32 q1, q0, q2
	WORD	$0xf3b927c2 // vneg.f32 q1, q1
	WORD	$0xf2022f68 // vmax.f32 q1, q1, q12
	WORD	$0xf2222f6a // vmin.f32 q1, q1, q13
	WORD	$0xf3a2296a // vmul.f32 q1, q1, d10[1]
	WORD	$0xf2024d6c // vadd.f32 q2, q1, q14
	WORD	$0xf3fb0744 // vcvt.s32.f32 q8, q2
	WORD	$0xf3bb6660 // vcvt.f32.s32 q3, q8
	WORD	$0xf2022d6e // vadd.f32 q1, q1, q15
	WORD	$0xf2222d46 // vsub.f32 q1, q1, q3
	WORD	$0xf2f70570 // vshl.s32 q8, q8, #23
	WORD	$0xf3f42c4a // vdup.32 q9, d10[0]
	WORD	$0xf3fc4c49 // vdup.32 q10, d9[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c49 // vdup.32 q9, d9[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3fc4c48 // vdup.32 q10, d8[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c48 // vdup.32 q9, d8[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3400df2 // vmul.f32 q8, q8, q9
	WORD	$0xf3f42c4b // vdup.32 q9, d11[0]
	WORD	$0xf2400de2 // vadd.f32 q8, q8, q9
	WORD	$0xf3fb2560 // vrecpe.f32 q9, q8
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf3000d72 // vmul.f32 q0, q0, q9
	WORD	$0xf4000a8d // vst1.32 {d0-d1}, [r0]!
	SUB.S	$1, R6
	BGT	abg_col

	ADD	R7, R0
	SUB.S	$1, R2
	BGT	abg_row
	RET

// func gluResidualNEON(x, oA, oG, bA, bG, coeffs *float32, n4 int)
// Computes x[i] += (oA[i] + bA[i]) * sigmoid(oG[i] + bG[i]) for i = 0..n4*4-1 in NEON (< 2e-6 err).
TEXT ·gluResidualNEON(SB), NOSPLIT, $0-28
	MOVW	x+0(FP), R0
	MOVW	oA+4(FP), R1
	MOVW	oG+8(FP), R2
	MOVW	bA+12(FP), R4
	MOVW	bG+16(FP), R5
	MOVW	coeffs+20(FP), R3
	MOVW	n4+24(FP), R6

	WORD	$0xf423828d // vld1.32 {d8-d11}, [r3]!
	WORD	$0xf423c28f // vld1.32 {d12-d15}, [r3]
	WORD	$0xf3fc8c4b // vdup.32 q12, d11[1] (-86.0)
	WORD	$0xf3f4ac4c // vdup.32 q13, d12[0] (+86.0)
	WORD	$0xf3fccc4c // vdup.32 q14, d12[1] (127.5)
	WORD	$0xf3f4ec4d // vdup.32 q15, d13[0] (127.0)

glu_loop:
	WORD	$0xf4210a8d // vld1.32 {d0-d1}, [r1]! (oA)
	WORD	$0xf4646a8d // vld1.32 {d22-d23}, [r4]! (bA)
	WORD	$0xf2000d66 // vadd.f32 q0, q0, q11 (a)
	WORD	$0xf4222a8d // vld1.32 {d2-d3}, [r2]! (oG)
	WORD	$0xf4656a8d // vld1.32 {d22-d23}, [r5]! (bG)
	WORD	$0xf2022d66 // vadd.f32 q1, q1, q11 (g)
	WORD	$0xf3b927c2 // vneg.f32 q1, q1
	WORD	$0xf2022f68 // vmax.f32 q1, q1, q12
	WORD	$0xf2222f6a // vmin.f32 q1, q1, q13
	WORD	$0xf3a2296a // vmul.f32 q1, q1, d10[1]
	WORD	$0xf2024d6c // vadd.f32 q2, q1, q14
	WORD	$0xf3fb0744 // vcvt.s32.f32 q8, q2
	WORD	$0xf3bb6660 // vcvt.f32.s32 q3, q8
	WORD	$0xf2022d6e // vadd.f32 q1, q1, q15
	WORD	$0xf2222d46 // vsub.f32 q1, q1, q3
	WORD	$0xf2f70570 // vshl.s32 q8, q8, #23
	WORD	$0xf3f42c4a // vdup.32 q9, d10[0]
	WORD	$0xf3fc4c49 // vdup.32 q10, d9[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c49 // vdup.32 q9, d9[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3fc4c48 // vdup.32 q10, d8[1]
	WORD	$0xf2424dd2 // vmla.f32 q10, q9, q1
	WORD	$0xf3f42c48 // vdup.32 q9, d8[0]
	WORD	$0xf2442dd2 // vmla.f32 q9, q10, q1
	WORD	$0xf3400df2 // vmul.f32 q8, q8, q9
	WORD	$0xf3f42c4b // vdup.32 q9, d11[0]
	WORD	$0xf2400de2 // vadd.f32 q8, q8, q9
	WORD	$0xf3fb2560 // vrecpe.f32 q9, q8
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf2404ff2 // vrecps.f32 q10, q8, q9
	WORD	$0xf3422df4 // vmul.f32 q9, q9, q10
	WORD	$0xf4606a8f // vld1.32 {d22-d23}, [r0] (x)
	WORD	$0xf2406d72 // vmla.f32 q11, q0, q9 (x += a * sig(g))
	WORD	$0xf4406a8d // vst1.32 {d22-d23}, [r0]!
	SUB.S	$1, R6
	BGT	glu_loop
	RET
