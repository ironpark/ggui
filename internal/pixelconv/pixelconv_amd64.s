//go:build amd64

#include "textflag.h"

// 8 x uint16(0x8101) = 33025; PMULHUW(c*a, 0x8101) >> 7 == ((c*(a*0x101))/0xff)>>8
// with 0 LSB difference across all 65,536 (c, a) pairs.
DATA magicNRGBA<>+0(SB)/8, $0x8101810181018101
DATA magicNRGBA<>+8(SB)/8, $0x8101810181018101
GLOBL magicNRGBA<>(SB), RODATA|NOPTR, $16

// [0, 0, 0, 255, 0, 0, 0, 255] as uint16 lanes to keep alpha unchanged.
DATA alpha255<>+0(SB)/8, $0x00FF000000000000
DATA alpha255<>+8(SB)/8, $0x00FF000000000000
GLOBL alpha255<>(SB), RODATA|NOPTR, $16

// 8 x int16(128)
DATA c128w<>+0(SB)/8, $0x0080008000800080
DATA c128w<>+8(SB)/8, $0x0080008000800080
GLOBL c128w<>(SB), RODATA|NOPTR, $16

// PMADDWD constants for exact BT.601 fixed-point math without SSE4.1 PMULLD:
//   yy1 = (y << 16) + 257*y
//   dR  = (cr << 16) + 26345*cr                    (65536 + 26345 = 91881)
//   dG  = -(cr << 16) - 22554*cb + 18734*cr        (-65536 + 18734 = -46802)
//   dB  = (cb << 17) - 14942*cb                    (131072 - 14942 = 116130)
DATA c257d<>+0(SB)/8, $0x0000010100000101
DATA c257d<>+8(SB)/8, $0x0000010100000101
GLOBL c257d<>(SB), RODATA|NOPTR, $16

// 26345 = 0x66E9
DATA cR26345<>+0(SB)/8, $0x000066E9000066E9
DATA cR26345<>+8(SB)/8, $0x000066E9000066E9
GLOBL cR26345<>(SB), RODATA|NOPTR, $16

// [-22554 (0xA7E6), 18734 (0x492E)] repeated 4 times
DATA cGpair<>+0(SB)/8, $0x492EA7E6492EA7E6
DATA cGpair<>+8(SB)/8, $0x492EA7E6492EA7E6
GLOBL cGpair<>(SB), RODATA|NOPTR, $16

// -14942 = 0xC5A2
DATA cBneg14942<>+0(SB)/8, $0x0000C5A20000C5A2
DATA cBneg14942<>+8(SB)/8, $0x0000C5A20000C5A2
GLOBL cBneg14942<>(SB), RODATA|NOPTR, $16

DATA cAlphaFF<>+0(SB)/8, $0xFFFFFFFFFFFFFFFF
DATA cAlphaFF<>+8(SB)/8, $0xFFFFFFFFFFFFFFFF
GLOBL cAlphaFF<>(SB), RODATA|NOPTR, $16

// func nrgbaRowSSE2(dst, src *byte, n int)
//
// Converts n straight-alpha NRGBA pixels (n multiple of 4) to premultiplied
// RGBA using baseline SSE2 instructions.
TEXT ·nrgbaRowSSE2(SB), NOSPLIT, $0-24
	MOVQ	dst+0(FP), DI
	MOVQ	src+8(FP), SI
	MOVQ	n+16(FP), CX

	CMPQ	CX, $4
	JL	done

	PXOR	X15, X15
	MOVOU	magicNRGBA<>(SB), X14
	MOVOU	alpha255<>(SB), X13

loop:
	MOVOU	(SI), X0
	MOVO	X0, X1
	MOVO	X0, X2
	PUNPCKLBW X15, X1		// pixels 0, 1 as uint16
	PUNPCKHBW X15, X2		// pixels 2, 3 as uint16

	// Broadcast alpha across each pixel's 4 channels and set alpha lane to 255
	// so A * 255 * 0x8101 >> 23 == A.
	MOVO	X1, X3
	PSHUFLW	$0xFF, X3, X3
	PSHUFHW	$0xFF, X3, X3
	POR	X13, X3

	MOVO	X2, X4
	PSHUFLW	$0xFF, X4, X4
	PSHUFHW	$0xFF, X4, X4
	POR	X13, X4

	PMULLW	X3, X1
	PMULLW	X4, X2
	PMULHUW	X14, X1
	PMULHUW	X14, X2
	PSRLW	$7, X1
	PSRLW	$7, X2

	PACKUSWB X2, X1
	MOVOU	X1, (DI)

	ADDQ	$16, SI
	ADDQ	$16, DI
	SUBQ	$4, CX
	CMPQ	CX, $4
	JGE	loop

done:
	RET

// func ycbcr42xRowSSE2(dst, y, cb, cr *byte, n int)
//
// Converts n pixels (n multiple of 8) from horizontally 2:1 subsampled YCbCr
// (4:2:0 or 4:2:2) to RGBA using baseline SSE2 and Go's exact BT.601 math.
TEXT ·ycbcr42xRowSSE2(SB), NOSPLIT, $0-40
	MOVQ	dst+0(FP), DI
	MOVQ	y+8(FP), SI
	MOVQ	cb+16(FP), DX
	MOVQ	cr+24(FP), R8
	MOVQ	n+32(FP), CX

	CMPQ	CX, $8
	JL	done42x

	PXOR	X15, X15
	MOVOU	cAlphaFF<>(SB), X14

loop42x:
	// Load 4 Cb and 4 Cr bytes -> signed int16 in [-128..127].
	MOVL	(DX), X2
	MOVL	(R8), X3
	PUNPCKLBW X15, X2
	PUNPCKLBW X15, X3
	MOVOU	c128w<>(SB), X13
	PSUBW	X13, X2			// X2 = [cb0..cb3, ...]
	PSUBW	X13, X3			// X3 = [cr0..cr3, ...]

	// dG = -(cr << 16) + (-22554*cb + 18734*cr)
	MOVO	X2, X4
	PUNPCKLWL X3, X4		// [cb0, cr0, cb1, cr1, cb2, cr2, cb3, cr3]
	MOVOU	cGpair<>(SB), X13
	PMADDWL	X13, X4
	MOVO	X3, X5
	PUNPCKLWL X15, X5		// [cr0, 0, cr1, 0, cr2, 0, cr3, 0]
	MOVO	X5, X6			// save [cr, 0] for dR
	PSLLL	$16, X5			// cr << 16 (sign bit preserved)
	PSUBL	X5, X4			// X4 = dG (4 x int32)

	// dR = (cr << 16) + 26345*cr
	MOVOU	cR26345<>(SB), X13
	PMADDWL	X13, X6
	PADDL	X5, X6			// X6 = dR (4 x int32)

	// dB = (cb << 17) - 14942*cb
	MOVO	X2, X7
	PUNPCKLWL X15, X7		// [cb0, 0, cb1, 0, cb2, 0, cb3, 0]
	MOVO	X7, X8
	PSLLL	$17, X8			// cb << 17 (sign bit preserved since |cb|<=128)
	MOVOU	cBneg14942<>(SB), X13
	PMADDWL	X13, X7
	PADDL	X8, X7			// X7 = dB (4 x int32)

	// Load 8 Y bytes -> yy_lo (X1) and yy_hi (X0) = y * 0x10101.
	MOVQ	(SI), X0
	PUNPCKLBW X15, X0		// [y0..y7] as uint16
	MOVO	X0, X1
	PUNPCKLWL X15, X1		// [y0, 0, y1, 0, y2, 0, y3, 0]
	PUNPCKHWL X15, X0		// [y4, 0, y5, 0, y6, 0, y7, 0]
	MOVOU	c257d<>(SB), X13
	MOVO	X1, X2
	PSLLL	$16, X2
	PMADDWL	X13, X1
	PADDL	X2, X1			// X1 = yy_lo
	MOVO	X0, X2
	PSLLL	$16, X2
	PMADDWL	X13, X0
	PADDL	X2, X0			// X0 = yy_hi

	// R (8 pixels -> X10 low 8 bytes)
	MOVO	X6, X8
	MOVO	X6, X9
	PUNPCKLLQ X6, X8		// [dR0, dR0, dR1, dR1]
	PUNPCKHLQ X6, X9		// [dR2, dR2, dR3, dR3]
	PADDL	X1, X8
	PADDL	X0, X9
	PSRAL	$16, X8
	PSRAL	$16, X9
	PACKSSLW X9, X8
	PACKUSWB X8, X8
	MOVO	X8, X10

	// G (8 pixels -> X11 low 8 bytes)
	MOVO	X4, X8
	MOVO	X4, X9
	PUNPCKLLQ X4, X8
	PUNPCKHLQ X4, X9
	PADDL	X1, X8
	PADDL	X0, X9
	PSRAL	$16, X8
	PSRAL	$16, X9
	PACKSSLW X9, X8
	PACKUSWB X8, X8
	MOVO	X8, X11

	// B (8 pixels -> X12 low 8 bytes)
	MOVO	X7, X8
	MOVO	X7, X9
	PUNPCKLLQ X7, X8
	PUNPCKHLQ X7, X9
	PADDL	X1, X8
	PADDL	X0, X9
	PSRAL	$16, X8
	PSRAL	$16, X9
	PACKSSLW X9, X8
	PACKUSWB X8, X8
	MOVO	X8, X12

	// Interleave R=X10, G=X11, B=X12, A=X14 into 8 RGBA pixels (32 bytes).
	PUNPCKLBW X11, X10		// [r0,g0, r1,g1, ..., r7,g7]
	PUNPCKLBW X14, X12		// [b0,ff, b1,ff, ..., b7,ff]
	MOVO	X10, X13
	PUNPCKLWL X12, X10		// pixels 0..3
	PUNPCKHWL X12, X13		// pixels 4..7
	MOVOU	X10, 0(DI)
	MOVOU	X13, 16(DI)

	ADDQ	$32, DI
	ADDQ	$8, SI
	ADDQ	$4, DX
	ADDQ	$4, R8
	SUBQ	$8, CX
	CMPQ	CX, $8
	JGE	loop42x

done42x:
	RET

// func ycbcr444RowSSE2(dst, y, cb, cr *byte, n int)
//
// Converts n pixels (n multiple of 4) from 4:4:4 YCbCr to RGBA using baseline
// SSE2 and Go's exact BT.601 math.
TEXT ·ycbcr444RowSSE2(SB), NOSPLIT, $0-40
	MOVQ	dst+0(FP), DI
	MOVQ	y+8(FP), SI
	MOVQ	cb+16(FP), DX
	MOVQ	cr+24(FP), R8
	MOVQ	n+32(FP), CX

	CMPQ	CX, $4
	JL	done444

	PXOR	X15, X15
	MOVOU	cAlphaFF<>(SB), X14
	MOVOU	c128w<>(SB), X9
	MOVOU	c257d<>(SB), X10
	MOVOU	cGpair<>(SB), X11
	MOVOU	cR26345<>(SB), X12
	MOVOU	cBneg14942<>(SB), X13

loop444:
	// Load 4 Y, 4 Cb, 4 Cr bytes.
	MOVL	(SI), X0
	MOVL	(DX), X2
	MOVL	(R8), X3
	PUNPCKLBW X15, X0
	PUNPCKLBW X15, X2
	PUNPCKLBW X15, X3
	PSUBW	X9, X2
	PSUBW	X9, X3

	// yy1 = y * 0x10101
	PUNPCKLWL X15, X0
	MOVO	X0, X1
	PSLLL	$16, X1
	PMADDWL	X10, X0
	PADDL	X1, X0			// X0 = yy1 (4 x int32)

	// dG
	MOVO	X2, X4
	PUNPCKLWL X3, X4
	PMADDWL	X11, X4
	MOVO	X3, X5
	PUNPCKLWL X15, X5
	MOVO	X5, X6
	PSLLL	$16, X5
	PSUBL	X5, X4			// X4 = dG

	// dR
	PMADDWL	X12, X6
	PADDL	X5, X6			// X6 = dR

	// dB
	MOVO	X2, X7
	PUNPCKLWL X15, X7
	MOVO	X7, X8
	PSLLL	$17, X8
	PMADDWL	X13, X7
	PADDL	X8, X7			// X7 = dB

	// R, G, B = clamp((yy1 + d) >> 16, 0, 255)
	PADDL	X0, X6
	PADDL	X0, X4
	PADDL	X0, X7
	PSRAL	$16, X6
	PSRAL	$16, X4
	PSRAL	$16, X7
	PACKSSLW X6, X6
	PACKSSLW X4, X4
	PACKSSLW X7, X7
	PACKUSWB X6, X6			// [r0..r3, ...]
	PACKUSWB X4, X4			// [g0..g3, ...]
	PACKUSWB X7, X7			// [b0..b3, ...]

	PUNPCKLBW X4, X6		// [r0,g0, r1,g1, r2,g2, r3,g3, ...]
	PUNPCKLBW X14, X7		// [b0,ff, b1,ff, b2,ff, b3,ff, ...]
	PUNPCKLWL X7, X6		// [r0,g0,b0,ff, ..., r3,g3,b3,ff]
	MOVOU	X6, (DI)

	ADDQ	$16, DI
	ADDQ	$4, SI
	ADDQ	$4, DX
	ADDQ	$4, R8
	SUBQ	$4, CX
	CMPQ	CX, $4
	JGE	loop444

done444:
	RET
