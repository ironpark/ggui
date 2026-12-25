//go:build arm64

#include "textflag.h"

// TBL shuffle masks to expand 4 uint8 Y bytes directly into 4 int32 values of
// y * 0x10101 = (y << 16) | (y << 8) | y (little-endian: [y, y, y, 0]).
// Index 0xFF outputs 0 in ARM64 TBL.
DATA tblY0<>+0(SB)/8, $0xFF010101FF000000
DATA tblY0<>+8(SB)/8, $0xFF030303FF020202
GLOBL tblY0<>(SB), RODATA|NOPTR, $16

DATA tblY1<>+0(SB)/8, $0xFF050505FF040404
DATA tblY1<>+8(SB)/8, $0xFF070707FF060606
GLOBL tblY1<>(SB), RODATA|NOPTR, $16

// func nrgbaRowNEON(dst, src *byte, n int)
//
// Converts n straight-alpha NRGBA pixels (n must be a multiple of 16) to
// premultiplied RGBA pixels matching Go stdlib image/draw (drawNRGBASrc)
// bit-for-bit across all 65,536 (c, a) pairs:
//   p = uint16(c) * uint16(a)
//   t = p + (p >> 8)
//   out = (p + (t >> 7)) >> 8
TEXT ·nrgbaRowNEON(SB), NOSPLIT, $0-24
	MOVD	dst+0(FP), R0
	MOVD	src+8(FP), R1
	MOVD	n+16(FP), R2

	CMP	$16, R2
	BLT	done

loop:
	// Load 16 interleaved RGBA pixels -> R=V0, G=V1, B=V2, A=V3 (16B each).
	VLD4.P	64(R1), [V0.B16, V1.B16, V2.B16, V3.B16]

	// Multiply R, G, B by A (uint8 * uint8 -> uint16) using independent temp
	// registers so out-of-order NEON pipes execute all three channels in parallel.
	VUMULL	V3.B8,  V0.B8,  V4.H8
	VUMULL2	V3.B16, V0.B16, V5.H8
	VUMULL	V3.B8,  V1.B8,  V8.H8
	VUMULL2	V3.B16, V1.B16, V9.H8
	VUMULL	V3.B8,  V2.B8,  V12.H8
	VUMULL2	V3.B16, V2.B16, V13.H8

	// t = p >> 8
	VUSHR	$8, V4.H8,  V6.H8
	VUSHR	$8, V5.H8,  V7.H8
	VUSHR	$8, V8.H8,  V10.H8
	VUSHR	$8, V9.H8,  V11.H8
	VUSHR	$8, V12.H8, V14.H8
	VUSHR	$8, V13.H8, V15.H8

	// t = p + (p >> 8)
	VADD	V4.H8,  V6.H8,  V6.H8
	VADD	V5.H8,  V7.H8,  V7.H8
	VADD	V8.H8,  V10.H8, V10.H8
	VADD	V9.H8,  V11.H8, V11.H8
	VADD	V12.H8, V14.H8, V14.H8
	VADD	V13.H8, V15.H8, V15.H8

	// p += t >> 7
	VUSRA	$7, V6.H8,  V4.H8
	VUSRA	$7, V7.H8,  V5.H8
	VUSRA	$7, V10.H8, V8.H8
	VUSRA	$7, V11.H8, V9.H8
	VUSRA	$7, V14.H8, V12.H8
	VUSRA	$7, V15.H8, V13.H8

	// Narrow (p >> 8) back to uint8.
	VSHRN	$8, V4.H8,  V0.B8
	VSHRN2	$8, V5.H8,  V0.B16
	VSHRN	$8, V8.H8,  V1.B8
	VSHRN2	$8, V9.H8,  V1.B16
	VSHRN	$8, V12.H8, V2.B8
	VSHRN2	$8, V13.H8, V2.B16

	// Store 16 interleaved premultiplied RGBA pixels (A in V3 untouched).
	VST4.P	[V0.B16, V1.B16, V2.B16, V3.B16], 64(R0)

	SUB	$16, R2
	CMP	$16, R2
	BGE	loop

done:
	RET

// func ycbcr42xRowNEON(dst, y, cb, cr *byte, n int)
//
// Converts n pixels (n multiple of 16) from horizontally 2:1 subsampled YCbCr
// (4:2:0 or 4:2:2) to RGBA using Go's exact BT.601 fixed-point math:
//   yy1 = y * 0x10101
//   cb1 = cb - 128, cr1 = cr - 128
//   r = clamp((yy1 + 91881*cr1) >> 16, 0, 255)
//   g = clamp((yy1 - 22554*cb1 - 46802*cr1) >> 16, 0, 255)
//   b = clamp((yy1 + 116130*cb1) >> 16, 0, 255)
//   a = 255
TEXT ·ycbcr42xRowNEON(SB), NOSPLIT, $0-40
	MOVD	dst+0(FP), R0
	MOVD	y+8(FP), R1
	MOVD	cb+16(FP), R2
	MOVD	cr+24(FP), R3
	MOVD	n+32(FP), R4

	CMP	$16, R4
	BLT	done42x

	// Load invariant constants.
	// V23 = 0xFF (alpha channel for VST4)
	VMOVI	$0xFF, V23.B16
	// V24 = tblY0, V25 = tblY1
	MOVD	$tblY0<>(SB), R5
	VLD1	(R5), [V24.B16]
	MOVD	$tblY1<>(SB), R5
	VLD1	(R5), [V25.B16]
	// BT.601 coefficients in V26..V29.
	MOVD	$91881, R5
	VDUP	R5, V26.S4
	MOVD	$-22554, R5
	VDUP	R5, V27.S4
	MOVD	$-46802, R5
	VDUP	R5, V28.S4
	MOVD	$116130, R5
	VDUP	R5, V29.S4
	// V30 = 0x80 (XOR mask to convert uint8 [0..255] -> int8 [-128..127])
	VMOVI	$0x80, V30.B16

loop42x:
	// Load 16 Y bytes deinterleaved into even (V0.B8) and odd (V1.B8).
	VLD2.P	16(R1), [V0.B8, V1.B8]

	// Load 8 Cb bytes into V2.D[0] and 8 Cr bytes into V2.D[1].
	VLD1.P	8(R2), V2.D[0]
	VLD1.P	8(R3), V2.D[1]

	// Expand Y_even and Y_odd directly to 4x4 int32 (y * 0x10101) via TBL.
	VTBL	V24.B16, [V0.B16], V9.B16	// yyE0 = [y0, y2, y4, y6] * 0x10101
	VTBL	V25.B16, [V0.B16], V10.B16	// yyE1 = [y8, y10, y12, y14] * 0x10101
	VTBL	V24.B16, [V1.B16], V11.B16	// yyO0 = [y1, y3, y5, y7] * 0x10101
	VTBL	V25.B16, [V1.B16], V12.B16	// yyO1 = [y9, y11, y13, y15] * 0x10101

	// Convert Cb, Cr from uint8 [0..255] to signed int32 [-128..127].
	VEOR	V30.B16, V2.B16, V2.B16
	VSSHLL	$0, V2.B8,  V3.H8		// cb (8 x int16)
	VSSHLL2	$0, V2.B16, V4.H8		// cr (8 x int16)
	VSSHLL	$0, V3.H4,  V5.S4		// cb0 (4 x int32)
	VSSHLL2	$0, V3.H8,  V6.S4		// cb1 (4 x int32)
	VSSHLL	$0, V4.H4,  V7.S4		// cr0 (4 x int32)
	VSSHLL2	$0, V4.H8,  V8.S4		// cr1 (4 x int32)

	// Compute 8 chroma deltas (shared by even and odd Y pixels).
	VMUL	V26.S4, V7.S4, V13.S4		// dR0 = 91881 * cr0
	VMUL	V26.S4, V8.S4, V14.S4		// dR1 = 91881 * cr1
	VMUL	V27.S4, V5.S4, V15.S4		// dG0 = -22554 * cb0
	VMUL	V27.S4, V6.S4, V16.S4		// dG1 = -22554 * cb1
	VMLA	V28.S4, V7.S4, V15.S4		// dG0 += -46802 * cr0
	VMLA	V28.S4, V8.S4, V16.S4		// dG1 += -46802 * cr1
	VMUL	V29.S4, V5.S4, V17.S4		// dB0 = 116130 * cb0
	VMUL	V29.S4, V6.S4, V18.S4		// dB1 = 116130 * cb1

	// R channel -> V20.B16
	VADD	V9.S4,  V13.S4, V0.S4
	VADD	V10.S4, V14.S4, V1.S4
	VADD	V11.S4, V13.S4, V2.S4
	VADD	V12.S4, V14.S4, V3.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSHRN	$16, V2.S4, V2.H4
	VSHRN2	$16, V3.S4, V2.H8
	VSQXTUN	V0.H8, V0.B8
	VSQXTUN	V2.H8, V2.B8
	VZIP1	V2.B16, V0.B16, V20.B16

	// G channel -> V21.B16
	VADD	V9.S4,  V15.S4, V0.S4
	VADD	V10.S4, V16.S4, V1.S4
	VADD	V11.S4, V15.S4, V2.S4
	VADD	V12.S4, V16.S4, V3.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSHRN	$16, V2.S4, V2.H4
	VSHRN2	$16, V3.S4, V2.H8
	VSQXTUN	V0.H8, V0.B8
	VSQXTUN	V2.H8, V2.B8
	VZIP1	V2.B16, V0.B16, V21.B16

	// B channel -> V22.B16
	VADD	V9.S4,  V17.S4, V0.S4
	VADD	V10.S4, V18.S4, V1.S4
	VADD	V11.S4, V17.S4, V2.S4
	VADD	V12.S4, V18.S4, V3.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSHRN	$16, V2.S4, V2.H4
	VSHRN2	$16, V3.S4, V2.H8
	VSQXTUN	V0.H8, V0.B8
	VSQXTUN	V2.H8, V2.B8
	VZIP1	V2.B16, V0.B16, V22.B16

	// Interleave and store 16 RGBA pixels (V23 = 0xFF).
	VST4.P	[V20.B16, V21.B16, V22.B16, V23.B16], 64(R0)

	SUB	$16, R4
	CMP	$16, R4
	BGE	loop42x

done42x:
	RET

// func ycbcr444RowNEON(dst, y, cb, cr *byte, n int)
//
// Converts n pixels (n multiple of 8) from 4:4:4 YCbCr to RGBA using Go's
// exact BT.601 fixed-point math.
TEXT ·ycbcr444RowNEON(SB), NOSPLIT, $0-40
	MOVD	dst+0(FP), R0
	MOVD	y+8(FP), R1
	MOVD	cb+16(FP), R2
	MOVD	cr+24(FP), R3
	MOVD	n+32(FP), R4

	CMP	$8, R4
	BLT	done444

	VMOVI	$0xFF, V23.B16
	MOVD	$tblY0<>(SB), R5
	VLD1	(R5), [V24.B16]
	MOVD	$tblY1<>(SB), R5
	VLD1	(R5), [V25.B16]
	MOVD	$91881, R5
	VDUP	R5, V26.S4
	MOVD	$-22554, R5
	VDUP	R5, V27.S4
	MOVD	$-46802, R5
	VDUP	R5, V28.S4
	MOVD	$116130, R5
	VDUP	R5, V29.S4
	VMOVI	$0x80, V30.B16

loop444:
	// Load 8 Y, 8 Cb, 8 Cr bytes.
	VLD1.P	8(R1), V0.D[0]
	VLD1.P	8(R2), V2.D[0]
	VLD1.P	8(R3), V2.D[1]

	// Expand 8 Y bytes -> two int32 vectors (y * 0x10101).
	VTBL	V24.B16, [V0.B16], V9.B16
	VTBL	V25.B16, [V0.B16], V10.B16

	// Convert Cb, Cr to signed int32 [-128..127].
	VEOR	V30.B16, V2.B16, V2.B16
	VSSHLL	$0, V2.B8,  V3.H8
	VSSHLL2	$0, V2.B16, V4.H8
	VSSHLL	$0, V3.H4,  V5.S4
	VSSHLL2	$0, V3.H8,  V6.S4
	VSSHLL	$0, V4.H4,  V7.S4
	VSSHLL2	$0, V4.H8,  V8.S4

	// Compute chroma deltas.
	VMUL	V26.S4, V7.S4, V13.S4
	VMUL	V26.S4, V8.S4, V14.S4
	VMUL	V27.S4, V5.S4, V15.S4
	VMUL	V27.S4, V6.S4, V16.S4
	VMLA	V28.S4, V7.S4, V15.S4
	VMLA	V28.S4, V8.S4, V16.S4
	VMUL	V29.S4, V5.S4, V17.S4
	VMUL	V29.S4, V6.S4, V18.S4

	// R -> V20.B8
	VADD	V9.S4,  V13.S4, V0.S4
	VADD	V10.S4, V14.S4, V1.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSQXTUN	V0.H8, V20.B8

	// G -> V21.B8
	VADD	V9.S4,  V15.S4, V0.S4
	VADD	V10.S4, V16.S4, V1.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSQXTUN	V0.H8, V21.B8

	// B -> V22.B8
	VADD	V9.S4,  V17.S4, V0.S4
	VADD	V10.S4, V18.S4, V1.S4
	VSHRN	$16, V0.S4, V0.H4
	VSHRN2	$16, V1.S4, V0.H8
	VSQXTUN	V0.H8, V22.B8

	// Store 8 interleaved RGBA pixels (32 bytes).
	VST4.P	[V20.B8, V21.B8, V22.B8, V23.B8], 32(R0)

	SUB	$8, R4
	CMP	$8, R4
	BGE	loop444

done444:
	RET
