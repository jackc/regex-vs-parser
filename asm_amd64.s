#include "textflag.h"

// func findAllAsmRaw(data unsafe.Pointer, n int, out unsafe.Pointer, outCap int) int
//
// Strategy: both supported formats end in "-NNNN". Use AVX2 VPCMPEQB on 32-byte
// chunks to find dashes quickly, then for each dash verify that it's the
// terminal dash of a phone number.
//
// Register use during the hot loop:
//   SI  = base of data
//   R10 = n                              (scan end)
//   R11 = i (scan cursor)
//   DI  = output write pointer
//   R12 = output end pointer (exclusive)
//   R13 = output base pointer
//   Y0  = broadcast of '-' (32x 0x2D)
TEXT ·findAllAsmRaw(SB), NOSPLIT, $0-40
	MOVQ	data+0(FP), SI
	MOVQ	n+8(FP), R10
	MOVQ	out+16(FP), DI
	MOVQ	DI, R13
	MOVQ	outCap+24(FP), R12
	SHLQ	$3, R12
	ADDQ	DI, R12

	XORQ	R11, R11

	// Y0 = 32x '-'.
	MOVL	$0x2D, AX
	MOVD	AX, X0
	VPBROADCASTB X0, Y0

scan:
	// Fast path: search for '-' 32 bytes at a time.
	MOVQ	R10, DX
	SUBQ	R11, DX
	CMPQ	DX, $32
	JL	scan_tail

	VMOVDQU	(SI)(R11*1), Y1
	VPCMPEQB Y0, Y1, Y1
	VPMOVMSKB Y1, AX
	TESTL	AX, AX
	JZ	skip32

	BSFL	AX, BX
	ADDQ	BX, R11
	JMP	at_dash

skip32:
	ADDQ	$32, R11
	JMP	scan

scan_tail:
	// <32 bytes left; scan byte-by-byte for '-'.
	CMPQ	R11, R10
	JGE	done
	MOVBLZX	(SI)(R11*1), AX
	CMPB	AL, $'-'
	JE	at_dash
	INCQ	R11
	JMP	scan_tail

at_dash:
	// R11 points at a '-'. Validate the phone-number pattern.
	// Bounds: need i+5 <= n and i >= 3.
	MOVQ	R11, DX
	ADDQ	$5, DX
	CMPQ	DX, R10
	JA	next_dash
	CMPQ	R11, $3
	JB	next_dash

	// Four digits after dash.
	MOVBLZX	1(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	2(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	3(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	4(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash

	// Three digits before dash.
	MOVBLZX	-1(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	-2(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	-3(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash

	// Try paren format at offset -9.
	CMPQ	R11, $9
	JB	try_dash_form
	MOVBLZX	-9(SI)(R11*1), BX
	CMPB	BL, $'('
	JNE	try_dash_form
	MOVBLZX	-5(SI)(R11*1), BX
	CMPB	BL, $')'
	JNE	try_dash_form
	MOVBLZX	-4(SI)(R11*1), BX
	CMPB	BL, $' '
	JNE	try_dash_form
	MOVBLZX	-8(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	try_dash_form
	MOVBLZX	-7(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	try_dash_form
	MOVBLZX	-6(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	try_dash_form

	// Emit (i-9, 14).
	CMPQ	DI, R12
	JAE	skip_emit_paren
	MOVQ	R11, AX
	SUBQ	$9, AX
	MOVQ	AX, (DI)
	MOVQ	$14, 8(DI)
	ADDQ	$16, DI
skip_emit_paren:
	ADDQ	$5, R11
	JMP	scan

try_dash_form:
	// Dash format: data[i-4] == '-', data[i-7..i-5] digits.
	CMPQ	R11, $7
	JB	next_dash
	MOVBLZX	-4(SI)(R11*1), BX
	CMPB	BL, $'-'
	JNE	next_dash
	MOVBLZX	-5(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	-6(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash
	MOVBLZX	-7(SI)(R11*1), BX
	SUBB	$'0', BL
	CMPB	BL, $9
	JA	next_dash

	// Emit (i-7, 12).
	CMPQ	DI, R12
	JAE	skip_emit_dash
	MOVQ	R11, AX
	SUBQ	$7, AX
	MOVQ	AX, (DI)
	MOVQ	$12, 8(DI)
	ADDQ	$16, DI
skip_emit_dash:
	ADDQ	$5, R11
	JMP	scan

next_dash:
	INCQ	R11
	JMP	scan

done:
	VZEROUPPER
	SUBQ	R13, DI
	SHRQ	$3, DI
	MOVQ	DI, ret+32(FP)
	RET
