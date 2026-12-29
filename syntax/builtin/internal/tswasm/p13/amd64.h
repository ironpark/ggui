#define Aa MOVQ AX, (SP)
#define Aa0 JHI	a1
#define Aa1 JHI	a5
#define Aa2 JHI	a6
#define Aa3 JLS	a2
#define Aa4 JLS	a4
#define Aa5 JLS	ag
#define Aa6 JMP	a0
#define Aa7 JMP	am
#define Aa8 JMP	ar
#define Aa9 JMP	bj
#define AaA SETGE	CL
#define AaB SHLQ	$4, R9
#define AaC SHLQ	CX, R10
#define AaD XORL	R15, R15
#define AaE ADDL	$-32, R10
#define AaF ADDL	$4, DX
#define AaG ADDQ	$-32, R10
#define AaH ADDQ	$-32, R11
#define AaI ADDQ	R10, SI
#define AaJ BSRQ	R10, R10
#define AaK BTL	$0, DI
#define AaL BTL	$0, DX
#define AaM CMPL	DI, R15
#define AaN CMPL	R10, $1
#define AaO CMPL	R12, R9
#define AaP CMPL	R15, R13
#define AaQ CMPL	R8, $10
#define AaR CMPL	R8, DI
#define AaS CMPL	R9, R11
#define AaT CMPQ	R11, SI
#define AaU CMPQ	R13, BX
#define AaV DECL	R12
#define AaW JCC	a2
#define AaX JCC	a3
#define AaY JCC	aa
#define AaZ JGE	a4
#define Aaa MOVL	R11, 68(SP)
#define Aab MOVL	R11, DX
#define Aac MOVL	R13, R10
#define Aad MOVL	R15, AX
#define Aae MOVL	R15, BX
#define Aaf MOVL	R8, 40(SP)
#define Aag MOVL	R8, 48(SP)
#define Aah MOVL	R8, R15
#define Aai MOVL	SI, DX
#define Aaj MOVL	l1+12(FP), R9
#define Aak MOVLQSX	(R9), R9
#define Aal MOVQ	112(SP), R8
#define Aam MOVQ	112(SP), R9
#define Aan MOVQ	8(R8)(SI*1), SI
#define Aao MOVQ	BX, 168(CX)
#define Aap MOVQ	BX, R8
#define Aaq MOVQ	DX, 48(SP)
#define Aar MOVQ	DX, 88(SP)
#define Aas MOVQ	R8, 80(SP)
#define Aat MOVQ	SI, 80(SP)
#define Aau MOVQ	SI, 88(SP)
#define Aav MOVQ	Ty0(SB), DI
#define Aaw MOVQ l2+24(FP), DI
#define Aax NEGL	R10
#define Aay NEGL	R8
#define Aaz NEGL	SI
#define Ab MOVQ	m+0(FP), AX
#define Ab0 MOVQ	96(SP), R8
#define Ab1 MOVQ	R8, 72(SP)
#define Ab2 MOVQ	R9, 168(DX)
#define Ab3 NEGQ	R10
#define Ab4 NEGQ	R11
#define Ab5 ORL	$128, CX
#define Ab6 SETNE	CL
#define Ab7 SHLQ	CX, R11
#define Ab8 SHRL	$1, CX
#define Ab9 SUBL	CX, R9
#define AbA MOVL	CX, 40(SP)
#define AbB MOVL	CX, R11
#define AbC MOVL	DI, 68(SP)
#define AbD MOVL	DX, BX
#define AbE MOVL	DX, R8
#define AbF MOVL	R12, 52(SP)
#define AbG MOVL	R12, R13
#define AbH MOVL	R13, CX
#define AbI MOVL	R13, R12
#define AbJ MOVL	R15, (SI)(DI*1)
#define AbK MOVL	R8, 72(SP)
#define AbL MOVL	R9, (SI)(R10*1)
#define AbM MOVL	R9, (SI)(R8*1)
#define AbN MOVL	R9, R13
#define AbO MOVL	SI, 44(SP)
#define AbP MOVL	SI, AX
#define AbQ MOVL	SI, R9
#define AbR MOVL	SI, l3+20(FP)
#define AbS MOVL	l0+8(FP), SI
#define AbT MOVQ	$0, (DX)(CX*1)
#define AbU MOVQ	$0, (SI)(R8*1)
#define AbV MOVQ	(DI)(SI*1), R8
#define AbW MOVQ	(SI)(R9*1), R10
#define AbX MOVQ	168(DX), R9
#define AbY MOVQ	64(SP), DX
#define AbZ MOVQ	72(SP), R10
#define Aba JNE	aj
#define Abb JNE	an
#define Abc LEAL	-16(R8), R9
#define Abd LEAL	4(BX), R10
#define Abe LEAL	4(BX), SI
#define Abf LEAL	8(AX), CX
#define Abg LEAQ	(DX)(SI*1), CX
#define Abh LEAQ	-1(BX), CX
#define Abi LEAQ	-1(BX), R8
#define Abj MOVL	$22107124, CX
#define Abk MOVL	(DX)(CX*1), SI
#define Abl MOVL	(DX)(SI*1), DI
#define Abm MOVL	100(SP), R9
#define Abn MOVL	140(SP), R9
#define Abo MOVL	44(SP), SI
#define Abp MOVL	52(SP), BX
#define Abq MOVL	60(SP), BX
#define Abr MOVL	68(SP), R10
#define Abs MOVL	76(SP), DX
#define Abt MOVL	76(SP), R9
#define Abu MOVL	80(SP), DI
#define Abv MOVL	80(SP), R8
#define Abw MOVL	88(SP), R8
#define Abx MOVL	96(SP), R8
#define Aby MOVL	AX, DI
#define Abz MOVL	AX, R9
#define Ac RET
#define Ac0 MOVL	(DI)(R8*1), R11
#define Ac1 MOVL	(DX)(AX*1), DX
#define Ac2 MOVL	(DX)(R11*1), R11
#define Ac3 MOVL	(R10)(R8*1), R11
#define Ac4 MOVL	(R10)(SI*1), R10
#define Ac5 MOVL	(R11)(R8*1), R12
#define Ac6 MOVL	(R8)(R9*1), R10
#define Ac7 MOVL	(SI)(DI*1), R8
#define Ac8 MOVL	(SI)(DX*1), R8
#define Ac9 MOVL	104(SP), DX
#define AcA JEQ	aj
#define AcB JGE	aa
#define AcC JGE	ac
#define AcD JHI	aa
#define AcE JLS	aj
#define AcF JLS	am
#define AcG JLS	ap
#define AcH JMP	at
#define AcI JNE	am
#define AcJ LEAL	(CX)(DI*8), R10
#define AcK LEAL	-32(R8), R9
#define AcL LEAL	-4(DX), DX
#define AcM LEAL	-8(R8), CX
#define AcN LEAL	12(BX), R9
#define AcO LEAL	12(BX), SI
#define AcP LEAL	8(DI), DI
#define AcQ LEAQ	(R12)(R12*1), R12
#define AcR LEAQ	1(R12), R12
#define AcS MOVB	$0, (DX)(DI*1)
#define AcT MOVB	$0, (SI)(R8*1)
#define AcU MOVB	SIB, (DX)(R8*1)
#define AcV MOVBLZX	(R8)(SI*1), R8
#define AcW MOVBLZX	R10B, R10
#define AcX MOVL	$0, CX
#define AcY MOVL	$48, (SI)(CX*1)
#define AcZ MOVL	(CX), AX
#define Aca TESTQ	R9, R9
#define Acb ADDL	$-32, R11
#define Acc ADDL	$1160, BX
#define Acd ADDL	$4, R8
#define Ace ADDQ	32(AX), CX
#define Acf ADDQ	CX, R8
#define Acg BTL	$0, R10
#define Ach CALL ·Fn195(SB)
#define Aci CALL ·Fn248(SB)
#define Acj CMOVLHI	R10, R9
#define Ack CMPL	CX, AX
#define Acl CMPL	DI, R8
#define Acm CMPL	DX, CX
#define Acn CMPL	R10, R8
#define Aco CMPL	R12, R10
#define Acp CMPL	R13, R11
#define Acq CMPL	R9, DI
#define Acr CMPQ	AX, DI
#define Acs CMPQ	R11, BX
#define Act CMPQ	R9, BX
#define Acu CMPQ	R9, R8
#define Acv DECL	DX
#define Acw JCS	a6
#define Acx JCS	a8
#define Acy JCS	a9
#define Acz JEQ	ah
#define Ad MOVL	l0+8(FP), BX
#define Ad0 SHLL	CX, R10
#define Ad1 SHLQ	$5, R10
#define Ad2 ADDL	$-32, DX
#define Ad3 ADDL	$12, CX
#define Ad4 ADDL	$16, BX
#define Ad5 ADDL	$16, CX
#define Ad6 ADDL	SI, BX
#define Ad7 ADDQ	$-32, DX
#define Ad8 ANDL	$1, DX
#define Ad9 BSRQ	R11, R11
#define AdA MOVL	SI, 68(SP)
#define AdB MOVL	l5+28(FP), R9
#define AdC MOVLQSX 32(SP), AX
#define AdD MOVLQSX l4+24(FP), R8
#define AdE MOVQ	(SI)(DI*1), AX
#define AdF MOVQ	(SI), CX
#define AdG MOVQ	104(SP), SI
#define AdH MOVQ	32(DX), DI
#define AdI MOVQ	32(DX), R8
#define AdJ MOVQ	80(SP), R10
#define AdK MOVQ	88(SP), R8
#define AdL MOVQ	96(SP), DX
#define AdM MOVQ	AX, DI
#define AdN MOVQ	BX, 168(DX)
#define AdO MOVQ	DI, R8
#define AdP MOVQ	R10, 72(SP)
#define AdQ MOVQ	R15, AX
#define AdR MOVQ	R8, 88(SP)
#define AdS MOVQ	SI, 168(CX)
#define AdT MOVQ	SI, 72(SP)
#define AdU MOVQ	Ty1(SB), DI
#define AdV MOVQ	Ty3(SB), SI
#define AdW MOVWLZX	(SI)(DX*1), SI
#define AdX SETCS	CL
#define AdY SETEQ	R8B
#define AdZ SETNE	R8B
#define Ada MOVL	140(SP), BX
#define Adb MOVL	64(SP), DX
#define Adc MOVL	64(SP), R13
#define Add MOVL	68(SP), R11
#define Ade MOVL	72(SP), DX
#define Adf MOVL	72(SP), R9
#define Adg MOVL	84(SP), DX
#define Adh MOVL	92(SP), DX
#define Adi MOVL	DI, R10
#define Adj MOVL	DX, 52(SP)
#define Adk MOVL	R10, 68(SP)
#define Adl MOVL	R10, 72(SP)
#define Adm MOVL	R10, DI
#define Adn MOVL	R11, 52(SP)
#define Ado MOVL	R11, 64(SP)
#define Adp MOVL	R12, DI
#define Adq MOVL	R13, 60(SP)
#define Adr MOVL	R13, R15
#define Ads MOVL	R8, 52(SP)
#define Adt MOVL	R8, 68(SP)
#define Adu MOVL	R8, 84(SP)
#define Adv MOVL	R9, 44(SP)
#define Adw MOVL	R9, 76(SP)
#define Adx MOVL	R9, R12
#define Ady MOVL	SI, 48(SP)
#define Adz MOVL	SI, 60(SP)
#define Ae CALL Hp0(SB)
#define Ae0 MOVL	64(AX), DI
#define Ae1 MOVL	68(SP), BX
#define Ae2 MOVL	68(SP), CX
#define Ae3 MOVL	72(SP), BX
#define Ae4 MOVL	72(SP), DI
#define Ae5 MOVL	72(SP), SI
#define Ae6 MOVL	76(SP), R11
#define Ae7 MOVL	80(SP), R10
#define Ae8 MOVL	88(SP), SI
#define Ae9 MOVL	96(SP), R12
#define AeA MOVB	CL, (DX)(BX*1)
#define AeB MOVB	CL, (DX)(DI*1)
#define AeC MOVBLZX	(DX)(SI*1), SI
#define AeD MOVBLZX	R11B, R11
#define AeE MOVBLZX	R15B, R15
#define AeF MOVL	$-1, AX
#define AeG MOVL	$-1, CX
#define AeH MOVL	$1, R13
#define AeI MOVL	$2, AX
#define AeJ MOVL	$2, R12
#define AeK MOVL	$25053440, CX
#define AeL MOVL	$48, (SI)(AX*1)
#define AeM MOVL	$8, CX
#define AeN MOVL	(DX)(CX*1), DX
#define AeO MOVL	(R10)(CX*1), R10
#define AeP MOVL	(R12)(DX*1), R12
#define AeQ MOVL	(R13)(DX*1), R13
#define AeR MOVL	(R8)(R10*1), R10
#define AeS MOVL	(R9)(DX*1), R9
#define AeT MOVL	(R9)(R8*1), R9
#define AeU MOVL	100(SP), R13
#define AeV MOVL	108(SP), DI
#define AeW MOVL	216(SP), R8
#define AeX MOVL	44(SP), R9
#define AeY MOVL	48(SP), R9
#define AeZ MOVL	60(SP), R12
#define Aea CALL ·Fn189(SB)
#define Aeb CALL ·Fn23(SB)
#define Aec CMPL	AX, $-1
#define Aed CMPL	BX, R15
#define Aee CMPL	CX, $1
#define Aef CMPL	DI, $2
#define Aeg CMPL	DI, R10
#define Aeh CMPL	R10, R9
#define Aei CMPL	R11, R8
#define Aej CMPL	R13, $1
#define Aek CMPL	R15, R9
#define Ael CMPL	R8, $63
#define Aem CMPQ	R12, BX
#define Aen LEAL	(CX)(CX*2), CX
#define Aeo LEAL	-16(DX), SI
#define Aep LEAL	12(BX), DI
#define Aeq LEAL	16(BX), SI
#define Aer LEAL	16(SI), SI
#define Aes LEAL	4(BX), DI
#define Aet LEAL	4(CX), R8
#define Aeu LEAL	40(DI), R8
#define Aev LEAL	44(BX), R10
#define Aew LEAL	8(CX), R11
#define Aex LEAL	8(CX), SI
#define Aey LEAQ	(R11)(R11*1), R11
#define Aez LEAQ	1(R11), R11
#define Af MOVQ 16(SP), AX
#define Af0 MOVQ	R11, 168(AX)
#define Af1 MOVQ	R11, 96(SP)
#define Af2 MOVQ	R8, 120(SP)
#define Af3 MOVQ	R8, 96(SP)
#define Af4 MOVQ	R9, DX
#define Af5 MOVQ	SI, 64(SP)
#define Af6 MOVQ	Ty5(SB), SI
#define Af7 MOVQ	·_consts+112(SB), DI
#define Af8 MOVQ	·_consts+16(SB), AX
#define Af9 MOVQ l3+32(FP), SI
#define AfA MOVQ	120(SP), R8
#define AfB MOVQ	136(SP), DI
#define AfC MOVQ	168(CX), R10
#define AfD MOVQ	168(SI), BX
#define AfE MOVQ	40(AX), R10
#define AfF MOVQ	48(AX), R10
#define AfG MOVQ	48(SP), DI
#define AfH MOVQ	72(SP), R11
#define AfI MOVQ	72(SP), SI
#define AfJ MOVQ	8(R8)(DI*1), DX
#define AfK MOVQ	8(SI)(DI*1), SI
#define AfL MOVQ	88(SP), R12
#define AfM MOVQ	96(SP), CX
#define AfN MOVQ	96(SP), R11
#define AfO MOVQ	AX, R9
#define AfP MOVQ	BX, (SI)(CX*1)
#define AfQ MOVQ	BX, AX
#define AfR MOVQ	CX, (AX)(DX*1)
#define AfS MOVQ	CX, R10
#define AfT MOVQ	DI, 168(CX)
#define AfU MOVQ	DI, 64(SP)
#define AfV MOVQ	DI, R12
#define AfW MOVQ	DX, 56(SP)
#define AfX MOVQ	DX, 64(SP)
#define AfY MOVQ	DX, 72(SP)
#define AfZ MOVQ	R10, (SI)(R8*1)
#define Afa MOVL	AX, (SI)(DI*1)
#define Afb MOVL	AX, (SI)(R8*1)
#define Afc MOVL	AX, DX
#define Afd MOVL	AX, R10
#define Afe MOVL	BX, 52(SP)
#define Aff MOVL	CX, (DX)(DI*1)
#define Afg MOVL	CX, (DX)(SI*1)
#define Afh MOVL	CX, 64(DX)
#define Afi MOVL	CX, R12
#define Afj MOVL	DI, 60(SP)
#define Afk MOVL	DI, 64(AX)
#define Afl MOVL	DX, 64(SI)
#define Afm MOVL	R11, 76(SP)
#define Afn MOVL	R13, (SI)(DI*1)
#define Afo MOVL	R13, DI
#define Afp MOVL	R15, 68(SP)
#define Afq MOVL	R8, (SI)(DX*1)
#define Afr MOVL	R8, 64(SP)
#define Afs MOVL	R8, SI
#define Aft MOVL	SI, 52(SP)
#define Afu MOVL	l1+12(FP), R13
#define Afv MOVQ	$0, (DI)(R8*1)
#define Afw MOVQ	$0, (DI)(SI*1)
#define Afx MOVQ	$0, (R12)(SI*1)
#define Afy MOVQ	(R8)(DI*1), R9
#define Afz MOVQ	(R8)(SI*1), R13
#define Ag MOVQ BX, 8(SP)
#define Ag0 LEAL	(SI)(DI*4), SI
#define Ag1 LEAL	(SI)(DX*1), CX
#define Ag2 LEAL	-16(SI), R8
#define Ag3 LEAL	-4(CX), CX
#define Ag4 LEAL	1(CX), DI
#define Ag5 LEAL	12(DI), R8
#define Ag6 LEAL	16(AX), R8
#define Ag7 LEAL	16(BX), R8
#define Ag8 LEAL	16(DX), DX
#define Ag9 LEAL	16(R11), R11
#define AgA CMPL	BX, $131071
#define AgB CMPL	BX, CX
#define AgC CMPL	CX, R12
#define AgD CMPL	DI, CX
#define AgE CMPL	R10, $9
#define AgF CMPL	R12, $1
#define AgG CMPL	R12, $2
#define AgH CMPL	R13, R15
#define AgI CMPL	R15, R12
#define AgJ CMPL	R8, R10
#define AgK CMPL	R9, $2
#define AgL CMPL	R9, $63
#define AgM CMPL	SI, DX
#define AgN CMPL	SI, R8
#define AgO CMPQ	DI, R8
#define AgP CMPQ	R13, SI
#define AgQ CMPQ	R8, DI
#define AgR DECQ	R10
#define AgS IMUL3L	$28, CX, CX
#define AgT LEAL	(CX)(DI*8), R9
#define AgU LEAL	(DI)(DI*2), DI
#define AgV LEAL	(DX)(SI*1), BX
#define AgW LEAL	(R11)(R11*2), R11
#define AgX LEAL	(R8)(CX*1), AX
#define AgY LEAL	(R8)(R8*2), R8
#define AgZ LEAL	(SI)(AX*1), DI
#define Aga MOVWLZX	CX, CX
#define Agb NEGQ	DX
#define Agc NOTL	DI
#define Agd ORQ	$4, R10
#define Age SETHI	CL
#define Agf SHLL	$2, DI
#define Agg SHLL	$2, R11
#define Agh SHLQ	$4, R10
#define Agi SHLQ	CX, R12
#define Agj SHRL	$16, R9
#define Agk SUBL	SI, R8
#define Agl TESTQ	R10, R10
#define Agm ADDL	$4, BX
#define Agn ADDL	$4, R9
#define Ago ADDL	$8, BX
#define Agp ADDL	(DX)(SI*1), CX
#define Agq ADDQ	DX, R8
#define Agr ADDQ	DX, R9
#define Ags ADDQ	R10, DI
#define Agt ADDQ	R10, R9
#define Agu ADDQ	R11, R8
#define Agv ADDQ	R11, SI
#define Agw ADDQ	R13, DI
#define Agx BSRQ	DX, DX
#define Agy BTL	$0, SI
#define Agz CMPL	AX, DI
#define Ah MOVQ m+0(FP), AX
#define Ah0 MOVL	(SI)(CX*1), R8
#define Ah1 MOVL	(SI)(R12*1), R12
#define Ah2 MOVL	(SI)(R9*1), R10
#define Ah3 MOVL	(SI)(R9*1), R9
#define Ah4 MOVL	132(SP), R12
#define Ah5 MOVL	208(SP), R10
#define Ah6 MOVL	40(SP), CX
#define Ah7 MOVL	40(SP), R9
#define Ah8 MOVL	40(SP), SI
#define Ah9 MOVL	44(SP), R11
#define AhA MOVL	$-1, R10
#define AhB MOVL	$0, (DI)(DX*1)
#define AhC MOVL	$0, (DX)(SI*1)
#define AhD MOVL	$0, (R9)(R10*1)
#define AhE MOVL	$0, (SI)(DI*1)
#define AhF MOVL	$0, (SI)(DX*1)
#define AhG MOVL	$0, AX
#define AhH MOVL	$3, AX
#define AhI MOVL	$4, AX
#define AhJ MOVL	$4096, CX
#define AhK MOVL	(DI)(R12*1), DI
#define AhL MOVL	(DI)(R8*1), R10
#define AhM MOVL	(DI)(R8*1), R9
#define AhN MOVL	(DX)(DI*1), DX
#define AhO MOVL	(DX)(R9*1), DX
#define AhP MOVL	(DX)(SI*1), DX
#define AhQ MOVL	(R10)(DX*1), R10
#define AhR MOVL	(R10)(R8*1), R10
#define AhS MOVL	(R12)(R8*1), R12
#define AhT MOVL	(R15)(DX*1), R15
#define AhU MOVL	(R15)(SI*1), R15
#define AhV MOVL	(R8)(DX*1), R9
#define AhW MOVL	(R8)(R9*1), CX
#define AhX MOVL	(R9)(DI*1), R9
#define AhY MOVL	(R9)(SI*1), R10
#define AhZ MOVL	(SI)(CX*1), CX
#define Aha LEAL	16(R12), R12
#define Ahb LEAL	32(CX), CX
#define Ahc LEAL	4(CX), DI
#define Ahd LEAL	4(R11), R11
#define Ahe LEAL	4(R13), R15
#define Ahf LEAL	4(R15), R15
#define Ahg LEAL	40(BX), CX
#define Ahh LEAL	40(BX), R8
#define Ahi LEAL	40(R8), R9
#define Ahj LEAL	8(BX), DI
#define Ahk LEAL	8(BX), DX
#define Ahl LEAL	8(BX), SI
#define Ahm LEAL	8(CX), R10
#define Ahn LEAL	8(CX), R12
#define Aho LEAL	8(DX), DX
#define Ahp LEAQ	(DX)(DX*1), DX
#define Ahq LEAQ	-1(BX), DI
#define Ahr LEAQ	-1(DI), SI
#define Ahs LEAQ	-1(SI), BX
#define Aht LEAQ	1(DX), DX
#define Ahu MOVBLZX	(DI)(DX*1), DI
#define Ahv MOVBLZX	(DI)(R8*1), DI
#define Ahw MOVBLZX	(R13)(SI*1), R13
#define Ahx MOVBLZX	SIB, DI
#define Ahy MOVBQSX	(R13), R13
#define Ahz MOVL	$-1, BX
#define Ai NO_LOCAL_POINTERS
#define Ai0 MOVLQSX	DX, CX
#define Ai1 MOVLQSX	R8, R8
#define Ai2 MOVLQSX	R9, R9
#define Ai3 MOVQ	$0, (R9)(R10*1)
#define Ai4 MOVQ	$0, (SI)(DX*1)
#define Ai5 MOVQ	(DX)(R12*1), DX
#define Ai6 MOVQ	(DX), R8
#define Ai7 MOVQ	(R8)(SI*1), R10
#define Ai8 MOVQ	(R8)(SI*1), R12
#define Ai9 MOVQ	(SI)(R9*1), R9
#define AiA MOVL	R10, 92(SP)
#define AiB MOVL	R10, AX
#define AiC MOVL	R10, DX
#define AiD MOVL	R10, R12
#define AiE MOVL	R11, 72(SP)
#define AiF MOVL	R11, R8
#define AiG MOVL	R12, 60(SP)
#define AiH MOVL	R12, 80(SP)
#define AiI MOVL	R12, BX
#define AiJ MOVL	R12, R9
#define AiK MOVL	R13, 64(SP)
#define AiL MOVL	R13, 76(SP)
#define AiM MOVL	R13, BX
#define AiN MOVL	R13, R11
#define AiO MOVL	R15, 96(SP)
#define AiP MOVL	R8, R11
#define AiQ MOVL	R8, R12
#define AiR MOVL	R9, 48(SP)
#define AiS MOVL	R9, DX
#define AiT MOVL	SI, 40(SP)
#define AiU MOVL	SI, 72(SP)
#define AiV MOVL	l0+8(FP), R10
#define AiW MOVL	l1+12(FP), DX
#define AiX MOVL AX, r0+32(FP)
#define AiY MOVLQSX	(R10), R10
#define AiZ MOVLQSX	(R11), R11
#define Aia MOVL	44(SP), R8
#define Aib MOVL	48(SP), R13
#define Aic MOVL	56(SP), AX
#define Aid MOVL	56(SP), BX
#define Aie MOVL	56(SP), DI
#define Aif MOVL	56(SP), R12
#define Aig MOVL	60(SP), R13
#define Aih MOVL	68(SP), AX
#define Aii MOVL	76(SP), DI
#define Aij MOVL	76(SP), R13
#define Aik MOVL	88(SP), R15
#define Ail MOVL	92(SP), R8
#define Aim MOVL	92(SP), R9
#define Ain MOVL	AX, R11
#define Aio MOVL	BX, 72(SP)
#define Aip MOVL	BX, R13
#define Aiq MOVL	CX, 60(SP)
#define Air MOVL	CX, 64(SP)
#define Ais MOVL	CX, 68(SP)
#define Ait MOVL	DI, (SI)(R8*1)
#define Aiu MOVL	DI, 56(SP)
#define Aiv MOVL	DX, R9
#define Aiw MOVL	R10, (SI)(R8*1)
#define Aix MOVL	R10, 104(SP)
#define Aiy MOVL	R10, 48(SP)
#define Aiz MOVL	R10, 84(SP)
#define Aj MOVL BX, 8(SP)
#define Aj0 ADDL	$-32, R8
#define Aj1 ADDL	$65539, DX
#define Aj2 ADDL	$8, R11
#define Aj3 ADDL	(DX)(R8*1), DI
#define Aj4 ADDL	CX, CX
#define Aj5 ADDL	CX, R10
#define Aj6 ADDQ	$-32, R12
#define Aj7 ADDQ	$-32, R8
#define Aj8 ADDQ	$-32, SI
#define Aj9 ADDQ	$-63, CX
#define AjA MOVQ	R9, 64(SP)
#define AjB MOVQ	R9, 80(SP)
#define AjC MOVQ	SI, 144(SP)
#define AjD MOVQ	SI, R11
#define AjE MOVQ	Ty5(SB), BX
#define AjF MOVQ	l1+16(FP), CX
#define AjG MOVQ	m+0(FP), R8
#define AjH MOVQ	·_consts+104(SB), CX
#define AjI MOVQ	·_consts+16(SB), DI
#define AjJ MOVQ	·_consts+32(SB), SI
#define AjK MOVQ l0+8(FP), BX
#define AjL MOVWLZX	(CX)(DX*1), CX
#define AjM NEGL	R12
#define AjN ORL	R11, R12
#define AjO ORL	R13, R15
#define AjP ORQ	$4, BX
#define AjQ SETEQ	CL
#define AjR SHLL	$6, R13
#define AjS SHLQ	$4, R11
#define AjT SHLQ	$5, BX
#define AjU SHLQ	CX, DX
#define AjV SHRL	$16, DI
#define AjW SHRL	$16, R12
#define AjX SHRL	$8, BX
#define AjY ADDL	$-16, SI
#define AjZ ADDL	$-32, R12
#define Aja MOVQ	(SI), R8
#define Ajb MOVQ	120(SP), R10
#define Ajc MOVQ	120(SP), SI
#define Ajd MOVQ	128(SP), DX
#define Aje MOVQ	128(SP), R8
#define Ajf MOVQ	136(SP), SI
#define Ajg MOVQ	144(SP), SI
#define Ajh MOVQ	152(SP), DI
#define Aji MOVQ	168(AX), R11
#define Ajj MOVQ	40(DX), DI
#define Ajk MOVQ	48(DX), DI
#define Ajl MOVQ	64(SP), CX
#define Ajm MOVQ	80(SP), DI
#define Ajn MOVQ	80(SP), R9
#define Ajo MOVQ	88(SP), R11
#define Ajp MOVQ	96(SP), R10
#define Ajq MOVQ	96(SP), R9
#define Ajr MOVQ	BX, R10
#define Ajs MOVQ	CX, (DI)(DX*1)
#define Ajt MOVQ	CX, 64(SP)
#define Aju MOVQ	CX, l1+16(FP)
#define Ajv MOVQ	DI, CX
#define Ajw MOVQ	DX, R8
#define Ajx MOVQ	R8, 112(SP)
#define Ajy MOVQ	R8, DX
#define Ajz MOVQ	R8, R9
#define Ak MOVLQSX l0+8(FP), BX
#define Ak0 LEAL	24(BX), R9
#define Ak1 LEAL	24(R11), R11
#define Ak2 LEAL	32(BX), SI
#define Ak3 LEAL	36(BX), CX
#define Ak4 LEAL	36(BX), SI
#define Ak5 LEAL	36(DI), R10
#define Ak6 LEAL	36(DI), R9
#define Ak7 LEAL	36(R8), R10
#define Ak8 LEAL	4(BX), BX
#define Ak9 LEAL	4(BX), CX
#define AkA CMPL	R8, $35
#define AkB CMPL	R8, $9
#define AkC CMPL	R8, R15
#define AkD CMPL	R8, R9
#define AkE CMPL	R9, CX
#define AkF CMPQ	DX, R9
#define AkG DECQ	168(CX)
#define AkH LEAL	(AX)(AX*2), AX
#define AkI LEAL	(CX)(BX*1), DX
#define AkJ LEAL	(CX)(CX*1), R10
#define AkK LEAL	(SI)(CX*8), CX
#define AkL LEAL	(SI)(CX*8), R8
#define AkM LEAL	-33(BX), CX
#define AkN LEAL	-8(DX), BX
#define AkO LEAL	-8(R10), R10
#define AkP LEAL	-8232(R8), R9
#define AkQ LEAL	1(CX), R10
#define AkR LEAL	1(R12), R11
#define AkS LEAL	104(BX), DX
#define AkT LEAL	16(BX), DX
#define AkU LEAL	16(BX), R9
#define AkV LEAL	16(CX), CX
#define AkW LEAL	16(DI), DI
#define AkX LEAL	2(BX), DI
#define AkY LEAL	20(BX), SI
#define AkZ LEAL	24(BX), R12
#define Aka ADDQ	DI, R10
#define Akb ADDQ	DX, SI
#define Akc ADDQ	R11, DI
#define Akd ADDQ	R12, R8
#define Ake ADDQ	SI, R13
#define Akf ANDL	$3, R11
#define Akg ANDL	$31, R10
#define Akh ANDL	$63, SI
#define Aki BSRQ	R12, R12
#define Akj BSRQ	SI, SI
#define Akk BTL	$0, R8
#define Akl CALL Hp5(SB)
#define Akm CALL ·Fn21(SB)
#define Akn CMOVLCS	R9, R10
#define Ako CMOVLNE	R8, CX
#define Akp CMPL	BX, $1
#define Akq CMPL	CX, $2
#define Akr CMPL	CX, BX
#define Aks CMPL	CX, DX
#define Akt CMPL	CX, R10
#define Aku CMPL	CX, R11
#define Akv CMPL	DI, DX
#define Akw CMPL	R10, R15
#define Akx CMPL	R11, $63
#define Aky CMPL	R13, R8
#define Akz CMPL	R8, $1
#define Al MOVQ	DX, 168(AX)
#define Al0 MOVL	(DX)(BX*1), BX
#define Al1 MOVL	(DX)(R10*1), R10
#define Al2 MOVL	(DX)(R8*1), R8
#define Al3 MOVL	(R10)(DI*1), R10
#define Al4 MOVL	(R10)(R9*1), R10
#define Al5 MOVL	(R10)(SI*1), R11
#define Al6 MOVL	(R11)(DI*1), R11
#define Al7 MOVL	(R11)(R8*1), R11
#define Al8 MOVL	(R13)(SI*1), R13
#define Al9 MOVL	(R15)(CX*1), R15
#define AlA MOVBLZX	(SI)(R15*1), R15
#define AlB MOVBLZX	BL, BX
#define AlC MOVBLZX	DL, DX
#define AlD MOVBLZX	SIB, AX
#define AlE MOVBQSX	(R10), R10
#define AlF MOVL	$-1, DI
#define AlG MOVL	$-1, R12
#define AlH MOVL	$0, (R10)(R11*1)
#define AlI MOVL	$0, (R8)(CX*1)
#define AlJ MOVL	$22107124, BX
#define AlK MOVL	$22107124, SI
#define AlL MOVL	$25, (DX)(CX*1)
#define AlM MOVL	$25053432, CX
#define AlN MOVL	$25053456, CX
#define AlO MOVL	$3, CX
#define AlP MOVL	$8, R10
#define AlQ MOVL	$8, R9
#define AlR MOVL	(AX)(CX*1), CX
#define AlS MOVL	(AX)(DI*1), DI
#define AlT MOVL	(AX)(R8*1), R8
#define AlU MOVL	(BX)(R8*1), BX
#define AlV MOVL	(BX)(SI*1), BX
#define AlW MOVL	(CX)(DI*1), DI
#define AlX MOVL	(CX)(R12*1), CX
#define AlY MOVL	(DI)(R8*1), R8
#define AlZ MOVL	(DX)(AX*1), AX
#define Ala LEAL	4(BX), DX
#define Alb LEAL	4(R10), R10
#define Alc LEAL	42(BX), R10
#define Ald LEAL	42(BX), R11
#define Ale LEAL	48(R10), CX
#define Alf LEAL	52(BX), R8
#define Alg LEAL	52(BX), R9
#define Alh LEAL	72(BX), R10
#define Ali LEAL	8(BX), BX
#define Alj LEAL	8(BX), R11
#define Alk LEAL	8(CX), DI
#define All LEAL	8(CX), R8
#define Alm LEAL	8(CX), R9
#define Aln LEAL	8(R12), R12
#define Alo LEAL	8(R15), R15
#define Alp LEAL	8(R8), R8
#define Alq LEAQ	(SI)(SI*1), SI
#define Alr LEAQ	-1(BX), R10
#define Als LEAQ	-1(BX), R11
#define Alt LEAQ	-1(DI), DX
#define Alu LEAQ	-1(DX), BX
#define Alv LEAQ	1(SI), SI
#define Alw MOVB	SIB, (DX)(CX*1)
#define Alx MOVBLZX	(DX)(R9*1), R9
#define Aly MOVBLZX	(R11)(DX*1), R11
#define Alz MOVBLZX	(R9)(SI*1), R9
#define Am MOVL CX, 12(SP)
#define Am0 MOVL	BX, 64(SP)
#define Am1 MOVL	CX, (R12)(BX*1)
#define Am2 MOVL	CX, 64(AX)
#define Am3 MOVL	CX, R13
#define Am4 MOVL	DI, (SI)(R9*1)
#define Am5 MOVL	DI, 48(SP)
#define Am6 MOVL	DI, 76(SP)
#define Am7 MOVL	DI, 92(SP)
#define Am8 MOVL	DI, R11
#define Am9 MOVL	DI, R9
#define AmA MOVL	40(SP), DI
#define AmB MOVL	44(SP), BX
#define AmC MOVL	48(SP), BX
#define AmD MOVL	48(SP), R11
#define AmE MOVL	52(SP), R15
#define AmF MOVL	64(AX), CX
#define AmG MOVL	64(SP), R12
#define AmH MOVL	64(SP), SI
#define AmI MOVL	68(SP), R13
#define AmJ MOVL	72(SP), R12
#define AmK MOVL	72(SP), R15
#define AmL MOVL	76(SP), AX
#define AmM MOVL	80(SP), BX
#define AmN MOVL	80(SP), CX
#define AmO MOVL	80(SP), DX
#define AmP MOVL	84(SP), BX
#define AmQ MOVL	88(SP), R12
#define AmR MOVL	88(SP), R9
#define AmS MOVL	92(SP), DI
#define AmT MOVL	96(SP), R11
#define AmU MOVL	AX, 64(SP)
#define AmV MOVL	AX, R13
#define AmW MOVL	AX, R8
#define AmX MOVL	AX, SI
#define AmY MOVL	BX, (AX)(DX*1)
#define AmZ MOVL	BX, 56(SP)
#define Ama MOVL	(R8)(AX*1), R8
#define Amb MOVL	(R8)(DI*1), CX
#define Amc MOVL	(R8)(DI*1), DI
#define Amd MOVL	(R8)(DI*1), R8
#define Ame MOVL	(R8)(DX*1), DX
#define Amf MOVL	(R9)(DI*1), R10
#define Amg MOVL	(SI)(CX*1), BX
#define Amh MOVL	(SI)(DI*1), DI
#define Ami MOVL	(SI)(R10*1), R11
#define Amj MOVL	(SI)(R12*1), SI
#define Amk MOVL	(SI)(R8*1), CX
#define Aml MOVL	(SI)(R8*1), R10
#define Amm MOVL	(SI)(R8*1), R9
#define Amn MOVL	100(SP), CX
#define Amo MOVL	104(SP), R9
#define Amp MOVL	108(SP), BX
#define Amq MOVL	120(SP), R10
#define Amr MOVL	120(SP), R8
#define Ams MOVL	120(SP), R9
#define Amt MOVL	124(SP), R13
#define Amu MOVL	128(SP), R10
#define Amv MOVL	136(SP), R10
#define Amw MOVL	160(SP), R8
#define Amx MOVL	176(SP), R12
#define Amy MOVL	200(SP), R13
#define Amz MOVL	204(SP), R12
#define An MOVL	l1+12(FP), CX
#define An0 MOVQ	(R9)(DX*1), R9
#define An1 MOVQ	(SI)(DI*1), DI
#define An2 MOVQ	(SI)(DX*1), SI
#define An3 MOVQ	(SI)(R11*1), R12
#define An4 MOVQ	(SI)(R9*1), DI
#define An5 MOVQ	104(SP), R9
#define An6 MOVQ	120(SP), R9
#define An7 MOVQ	128(SP), DI
#define An8 MOVQ	136(SP), R10
#define An9 MOVQ	136(SP), R8
#define AnA MOVL	R9, (DI)(R8*1)
#define AnB MOVL	R9, (DX)(R11*1)
#define AnC MOVL	R9, SI
#define AnD MOVL	SI, (AX)(DX*1)
#define AnE MOVL	SI, (DX)(DI*1)
#define AnF MOVL	SI, (DX)(R8*1)
#define AnG MOVL	SI, 64(SP)
#define AnH MOVL	l2+16(FP), AX
#define AnI MOVL	l2+16(FP), R15
#define AnJ MOVL	l2+16(FP), SI
#define AnK MOVL R9, 28(SP)
#define AnL MOVLQSX	BX, CX
#define AnM MOVLQSX	R10, CX
#define AnN MOVLQSX	R10, R10
#define AnO MOVQ	$-1, R11
#define AnP MOVQ	$0, (CX)(SI*1)
#define AnQ MOVQ	$0, (R8)(CX*1)
#define AnR MOVQ	$0, (R8)(R10*1)
#define AnS MOVQ	(AX)(CX*1), CX
#define AnT MOVQ	(DI)(DX*1), DI
#define AnU MOVQ	(DI)(DX*1), DX
#define AnV MOVQ	(DI)(SI*1), DI
#define AnW MOVQ	(DI)(SI*1), R9
#define AnX MOVQ	(R10)(SI*1), R10
#define AnY MOVQ	(R12)(DI*1), R12
#define AnZ MOVQ	(R8)(SI*1), R9
#define Ana MOVL	DX, (AX)(CX*1)
#define Anb MOVL	DX, 68(SP)
#define Anc MOVL	DX, DI
#define And MOVL	R10, (R8)(R11*1)
#define Ane MOVL	R11, (SI)(DI*1)
#define Anf MOVL	R11, 44(SP)
#define Ang MOVL	R11, 80(SP)
#define Anh MOVL	R11, R13
#define Ani MOVL	R11, R15
#define Anj MOVL	R12, 48(SP)
#define Ank MOVL	R12, 56(SP)
#define Anl MOVL	R12, 64(SP)
#define Anm MOVL	R12, DX
#define Ann MOVL	R13, 88(SP)
#define Ano MOVL	R13, 92(SP)
#define Anp MOVL	R13, DX
#define Anq MOVL	R15, 64(SP)
#define Anr MOVL	R15, DI
#define Ans MOVL	R15, R11
#define Ant MOVL	R8, (CX)(BX*1)
#define Anu MOVL	R8, (DX)(DI*1)
#define Anv MOVL	R8, (DX)(SI*1)
#define Anw MOVL	R8, (SI)(R10*1)
#define Anx MOVL	R8, 44(SP)
#define Any MOVL	R8, 56(SP)
#define Anz MOVL	R8, 76(SP)
#define Ao CALL	Tbnd(SB)
#define Ao0 SETCS	R10B
#define Ao1 SETCS	R11B
#define Ao2 SETCS	R9B
#define Ao3 SETCS	SIB
#define Ao4 SHLL	$2, SI
#define Ao5 SHLL	$3, DI
#define Ao6 SHLQ	$5, R11
#define Ao7 SHRL	$16, DX
#define Ao8 SHRL	$16, R10
#define Ao9 SHRL	$6, SI
#define AoA MOVQ	R11, CX
#define AoB MOVQ	R12, 80(SP)
#define AoC MOVQ	R8, (DI)(SI*1)
#define AoD MOVQ	R8, 168(CX)
#define AoE MOVQ	R9, (DX)(R11*1)
#define AoF MOVQ	R9, 72(SP)
#define AoG MOVQ	R9, 96(SP)
#define AoH MOVQ	R9, CX
#define AoI MOVQ	R9, DI
#define AoJ MOVQ	SI, (DX)(BX*1)
#define AoK MOVQ	SI, 104(SP)
#define AoL MOVQ	SI, 120(SP)
#define AoM MOVQ	SI, 136(SP)
#define AoN MOVQ	SI, 56(SP)
#define AoO MOVQ	SI, R9
#define AoP MOVQ	Ty4(SB), R8
#define AoQ MOVQ	·_consts+160(SB), DX
#define AoR MOVQ	·_consts+224(SB), R10
#define AoS MOVQ CX, 16(SP)
#define AoT MOVW	R9, (DI)(R8*1)
#define AoU MOVW	R9, (SI)(R10*1)
#define AoV MOVWLZX	(DX)(CX*1), CX
#define AoW MOVWLZX	(DX)(SI*1), SI
#define AoX MOVWLZX	(R12)(DX*1), R12
#define AoY MOVWLZX	(R8)(DX*1), R8
#define AoZ ORL	$128, SI
#define Aoa MOVQ	152(SP), AX
#define Aob MOVQ	152(SP), DX
#define Aoc MOVQ	160(SP), R8
#define Aod MOVQ	168(CX), DX
#define Aoe MOVQ	32(DX), CX
#define Aof MOVQ	32(DX), R9
#define Aog MOVQ	40(AX), R11
#define Aoh MOVQ	48(AX), DX
#define Aoi MOVQ	48(AX), R11
#define Aoj MOVQ	64(SP), R11
#define Aok MOVQ	8(DI)(SI*1), SI
#define Aol MOVQ	80(SP), CX
#define Aom MOVQ	88(SP), CX
#define Aon MOVQ	AX, R10
#define Aoo MOVQ	BX, DI
#define Aop MOVQ	BX, R9
#define Aoq MOVQ	CX, R9
#define Aor MOVQ	CX, SI
#define Aos MOVQ	DI, 80(SP)
#define Aot MOVQ	DI, 88(SP)
#define Aou MOVQ	DX, (R12)(DI*1)
#define Aov MOVQ	DX, 168(CX)
#define Aow MOVQ	DX, 96(SP)
#define Aox MOVQ	DX, R10
#define Aoy MOVQ	R10, 168(DX)
#define Aoz MOVQ	R11, BX
#define Ap CALL	Tsig(SB)
#define Ap0 CMPL	DI, $13
#define Ap1 CMPL	R10, $3
#define Ap2 CMPL	R10, $4
#define Ap3 CMPL	R10, $45
#define Ap4 CMPL	R10, $5
#define Ap5 CMPL	R10, R13
#define Ap6 CMPL	R11, R13
#define Ap7 CMPL	R12, R15
#define Ap8 CMPL	R13, $-1
#define Ap9 CMPL	R13, $8
#define ApA ANDL	$31, R11
#define ApB ANDL	$31, R9
#define ApC ANDL	$4095, DI
#define ApD ANDL	$4095, R15
#define ApE ANDL	$63, R13
#define ApF ANDL	$63, R15
#define ApG BTRQ	$63, DI
#define ApH CALL Fn308(SB)
#define ApI CALL Fn327(SB)
#define ApJ CALL ·Fn182(SB)
#define ApK CALL ·Fn205(SB)
#define ApL CALL ·Fn243(SB)
#define ApM CALL ·Fn247(SB)
#define ApN CALL ·gcasmH3(SB)
#define ApO CMOVLCS	DX, DI
#define ApP CMOVLHI	R11, R13
#define ApQ CMOVLNE	CX, AX
#define ApR CMOVQEQ	R11, CX
#define ApS CMPL	AX, R15
#define ApT CMPL	BX, $133
#define ApU CMPL	CX, $1048576
#define ApV CMPL	CX, $254
#define ApW CMPL	CX, $55136
#define ApX CMPL	CX, $7935
#define ApY CMPL	CX, R13
#define ApZ CMPL	CX, R15
#define Apa SHRQ	$5, R9
#define Apb SHRQ	CX, DI
#define Apc ADDL	$-16, BX
#define Apd ADDL	$-4, R8
#define Ape ADDL	$-4, R9
#define Apf ADDL	$-4, SI
#define Apg ADDL	$-65, R8
#define Aph ADDL	$-65534, CX
#define Api ADDL	$-9, R10
#define Apj ADDL	$12, BX
#define Apk ADDL	$16, SI
#define Apl ADDL	$28, CX
#define Apm ADDL	$4, R12
#define Apn ADDL	$4, R15
#define Apo ADDL	$44, R8
#define App ADDL	$65539, R10
#define Apq ADDL	(AX)(R9*1), SI
#define Apr ADDL	(DX)(SI*1), DI
#define Aps ADDQ	32(AX), DX
#define Apt ADDQ	32(AX), SI
#define Apu ADDQ	R13, CX
#define Apv ADDQ	R13, R8
#define Apw ADDQ	R15, DI
#define Apx ANDL	$-33, R8
#define Apy ANDL	$15, R13
#define Apz ANDL	$31, DI
#define Aq MOVQ	Ty2(SB), CX
#define Aq0 LEAL	-32(SI), DX
#define Aq1 LEAL	-4(DI), DI
#define Aq2 LEAL	-48(R9), R8
#define Aq3 LEAL	-57344(BX), CX
#define Aq4 LEAL	-64(DX), R8
#define Aq5 LEAL	-65280(BX), CX
#define Aq6 LEAL	-65536(BX), CX
#define Aq7 LEAL	-8(BX), R9
#define Aq8 LEAL	-8(DX), R8
#define Aq9 LEAL	-8(R11), R12
#define AqA LEAL	(DI)(BX*1), DI
#define AqB LEAL	(R10)(CX*8), SI
#define AqC LEAL	(R10)(R10*2), R10
#define AqD LEAL	(R10)(R13*8), DI
#define AqE LEAL	(R10)(R13*8), R10
#define AqF LEAL	(R10)(R15*8), R11
#define AqG LEAL	(R10)(SI*1), R13
#define AqH LEAL	(R10)(SI*1), SI
#define AqI LEAL	(R11)(CX*1), R12
#define AqJ LEAL	(R12)(R10*1), R13
#define AqK LEAL	(R12)(R11*1), R13
#define AqL LEAL	(R13)(R15*8), R11
#define AqM LEAL	(R8)(BX*1), R9
#define AqN LEAL	(R8)(R11*1), R15
#define AqO LEAL	(R8)(SI*1), R12
#define AqP LEAL	(R8)(SI*1), R15
#define AqQ LEAL	(R8)(SI*1), R9
#define AqR LEAL	(R9)(CX*1), DI
#define AqS LEAL	(SI)(DX*4), SI
#define AqT LEAL	(SI)(R10*2), SI
#define AqU LEAL	(SI)(SI*2), SI
#define AqV LEAL	-1(DX), SI
#define AqW LEAL	-16(CX), R9
#define AqX LEAL	-160(BX), CX
#define AqY LEAL	-24(CX), R8
#define AqZ LEAL	-29(SI), DI
#define Aqa CMPL	R13, R12
#define Aqb CMPL	R13, SI
#define Aqc CMPL	R15, DI
#define Aqd CMPL	R15, R11
#define Aqe CMPL	R8, $26
#define Aqf CMPL	R8, $46
#define Aqg CMPL	R9, $1114080
#define Aqh CMPL	R9, $45
#define Aqi CMPL	SI, $63
#define Aqj CMPL	SI, R15
#define Aqk CMPQ	R10, R11
#define Aql CMPQ	R10, R8
#define Aqm CMPQ	R11, DI
#define Aqn CMPQ	R11, R9
#define Aqo CMPQ	R15, SI
#define Aqp CMPQ	R8, R10
#define Aqq DECL	(DX)(R8*1)
#define Aqr DECL	(DX)(SI*1)
#define Aqs IMUL3L	$28, DI, DI
#define Aqt IMUL3L	$28, R8, R8
#define Aqu INCL	(R12)(CX*1)
#define Aqv LEAL	(AX)(BX*8), DI
#define Aqw LEAL	(AX)(DI*8), R9
#define Aqx LEAL	(AX)(SI*8), DX
#define Aqy LEAL	(BX)(CX*4), CX
#define Aqz LEAL	(BX)(R9*4), DX
#define Ar XORL	CX, CX
#define Ar0 LEAL	44(BX), R8
#define Ar1 LEAL	44(BX), R9
#define Ar2 LEAL	44(CX), R9
#define Ar3 LEAL	44(CX), SI
#define Ar4 LEAL	44(R10), DX
#define Ar5 LEAL	56(BX), DX
#define Ar6 LEAL	64(BX), DI
#define Ar7 LEAL	64(BX), R11
#define Ar8 LEAL	8(BX), R13
#define Ar9 LEAL	8(CX), CX
#define ArA LEAL	16(R13), R13
#define ArB LEAL	16(R8), R8
#define ArC LEAL	18(DI), DI
#define ArD LEAL	2(BX), SI
#define ArE LEAL	2(R13), R13
#define ArF LEAL	20(BX), DX
#define ArG LEAL	20(BX), R12
#define ArH LEAL	20(CX), R8
#define ArI LEAL	24(BX), CX
#define ArJ LEAL	24(BX), R8
#define ArK LEAL	24(BX), SI
#define ArL LEAL	24(R9), R9
#define ArM LEAL	32(BX), DX
#define ArN LEAL	32(BX), R8
#define ArO LEAL	32(R10), R11
#define ArP LEAL	36(BX), R9
#define ArQ LEAL	4(AX), AX
#define ArR LEAL	4(BX), R12
#define ArS LEAL	4(CX), DX
#define ArT LEAL	4(CX), R11
#define ArU LEAL	4(CX), R12
#define ArV LEAL	4(DI), R10
#define ArW LEAL	4(DI), R8
#define ArX LEAL	4(SI), DI
#define ArY LEAL	40(BX), R9
#define ArZ LEAL	42(BX), R8
#define Ara LEAL	-8(R13), R9
#define Arb LEAL	-8(R9), R10
#define Arc LEAL	1(BX), SI
#define Ard LEAL	1(CX), DX
#define Are LEAL	1(CX), R9
#define Arf LEAL	1(DI), DI
#define Arg LEAL	1(R13), R10
#define Arh LEAL	1(R15), R9
#define Ari LEAL	1(R8), R9
#define Arj LEAL	100(BX), CX
#define Ark LEAL	104(BX), CX
#define Arl LEAL	112(BX), SI
#define Arm LEAL	12(BX), CX
#define Arn LEAL	12(BX), R10
#define Aro LEAL	12(CX), R8
#define Arp LEAL	12(CX), R9
#define Arq LEAL	12(DI), DI
#define Arr LEAL	15(BX), R11
#define Ars LEAL	16(AX), BX
#define Art LEAL	16(BX), BX
#define Aru LEAL	16(BX), CX
#define Arv LEAL	16(BX), DI
#define Arw LEAL	16(CX), BX
#define Arx LEAL	16(CX), R8
#define Ary LEAL	16(CX), SI
#define Arz LEAL	16(DI), R8
#define As MOVLQSX l1+12(FP), CX
#define As0 MOVL	(AX)(DX*1), AX
#define As1 MOVL	(AX)(DX*1), DX
#define As2 MOVL	(AX)(R9*1), R8
#define As3 MOVL	(BX)(DX*1), DX
#define As4 MOVL	(CX)(R8*1), CX
#define As5 MOVL	(CX)(SI*1), R8
#define As6 MOVL	(DI)(CX*1), R8
#define As7 MOVL	(DI)(DX*1), R8
#define As8 MOVL	(DI)(R8*1), DI
#define As9 MOVL	(DI)(R8*1), R12
#define AsA MOVBLZX	(SI)(R8*1), R9
#define AsB MOVBLZX	(SI)(R9*1), R9
#define AsC MOVBLZX	DIB, R12
#define AsD MOVBLZX	DL, SI
#define AsE MOVBLZX	R12B, R12
#define AsF MOVBLZX	R13B, R15
#define AsG MOVBLZX	R8B, AX
#define AsH MOVL	$-1, (SI)(DI*1)
#define AsI MOVL	$-1, R13
#define AsJ MOVL	$-1, R15
#define AsK MOVL	$-1, R9
#define AsL MOVL	$-1, SI
#define AsM MOVL	$0, (DI)(CX*1)
#define AsN MOVL	$0, (DI)(R9*1)
#define AsO MOVL	$0, (DX)(CX*1)
#define AsP MOVL	$0, (DX)(DI*1)
#define AsQ MOVL	$0, (R10)(R15*1)
#define AsR MOVL	$0, (R12)(SI*1)
#define AsS MOVL	$0, (R9)(R8*1)
#define AsT MOVL	$0, (SI)(CX*1)
#define AsU MOVL	$0, R13
#define AsV MOVL	$1024, BX
#define AsW MOVL	$112, DI
#define AsX MOVL	$20, BX
#define AsY MOVL	$25065588, (DX)(SI*1)
#define AsZ MOVL	$48, (SI)(DI*1)
#define Asa LEAL	8(DI), R8
#define Asb LEAL	8(R10), R10
#define Asc LEAL	8(R11), R11
#define Asd LEAL	8(SI), CX
#define Ase LEAQ	(R8)(R8*1), R8
#define Asf LEAQ	-1(R11), DX
#define Asg LEAQ	-1(R9), DX
#define Ash LEAQ	-1(SI), CX
#define Asi LEAQ	1(R8), R8
#define Asj MOVB	$0, (DX)(CX*1)
#define Ask MOVB	$0, (DX)(R8*1)
#define Asl MOVB	$0, (DX)(R9*1)
#define Asm MOVB	$0, (SI)(DX*1)
#define Asn MOVB	CL, (AX)(DX*1)
#define Aso MOVB	R8B, (SI)(R11*1)
#define Asp MOVBLZX	(DI)(R8*1), R9
#define Asq MOVBLZX	(DX)(BX*1), BX
#define Asr MOVBLZX	(DX)(R15*1), R15
#define Ass MOVBLZX	(R10)(SI*1), R10
#define Ast MOVBLZX	(R11)(SI*1), R11
#define Asu MOVBLZX	(R8)(DI*1), DI
#define Asv MOVBLZX	(R8)(R10*1), R10
#define Asw MOVBLZX	(R9)(DX*1), R9
#define Asx MOVBLZX	(SI)(R10*1), R10
#define Asy MOVBLZX	(SI)(R11*1), R11
#define Asz MOVBLZX	(SI)(R8*1), R8
#define At ADJSP $-24
#define At0 MOVL	40(SP), AX
#define At1 MOVL	40(SP), R11
#define At2 MOVL	48(SP), R12
#define At3 MOVL	64(AX), BX
#define At4 MOVL	80(SP), R13
#define At5 MOVL	84(SP), CX
#define At6 MOVL	84(SP), SI
#define At7 MOVL	88(SP), R10
#define At8 MOVL	92(SP), SI
#define At9 MOVL	AX, (R8)(CX*1)
#define AtA MOVL	(R8)(R10*1), R11
#define AtB MOVL	(R8)(R12*1), R12
#define AtC MOVL	(R8)(R9*1), R9
#define AtD MOVL	(SI)(CX*1), DI
#define AtE MOVL	(SI)(CX*1), SI
#define AtF MOVL	(SI)(DX*1), DI
#define AtG MOVL	(SI)(DX*1), R11
#define AtH MOVL	(SI)(R10*1), BX
#define AtI MOVL	(SI)(R10*1), R10
#define AtJ MOVL	(SI)(R11*1), R11
#define AtK MOVL	(SI)(R11*1), R12
#define AtL MOVL	(SI)(R13*1), R13
#define AtM MOVL	(SI)(R15*1), R15
#define AtN MOVL	(SI)(R8*1), DI
#define AtO MOVL	(SI)(R9*1), CX
#define AtP MOVL	(SI)(R9*1), DI
#define AtQ MOVL	(SI)(R9*1), SI
#define AtR MOVL	104(SP), CX
#define AtS MOVL	104(SP), R8
#define AtT MOVL	112(SP), AX
#define AtU MOVL	116(SP), R10
#define AtV MOVL	116(SP), R13
#define AtW MOVL	132(SP), R9
#define AtX MOVL	156(SP), R13
#define AtY MOVL	196(SP), R15
#define AtZ MOVL	208(SP), SI
#define Ata MOVL	(DI)(SI*1), SI
#define Atb MOVL	(DX)(AX*1), SI
#define Atc MOVL	(DX)(DI*1), R9
#define Atd MOVL	(DX)(R12*1), DX
#define Ate MOVL	(DX)(R12*1), R13
#define Atf MOVL	(DX)(R13*1), R15
#define Atg MOVL	(DX)(R15*1), R15
#define Ath MOVL	(DX)(R8*1), BX
#define Ati MOVL	(DX)(R8*1), R11
#define Atj MOVL	(DX)(R8*1), R15
#define Atk MOVL	(DX)(R9*1), R11
#define Atl MOVL	(DX)(R9*1), R9
#define Atm MOVL	(DX)(R9*1), SI
#define Atn MOVL	(DX)(SI*1), R8
#define Ato MOVL	(R10)(DI*1), R11
#define Atp MOVL	(R11)(R9*1), R11
#define Atq MOVL	(R12)(AX*1), AX
#define Atr MOVL	(R12)(R11*1), R11
#define Ats MOVL	(R12)(R8*1), R8
#define Att MOVL	(R12)(R9*1), R9
#define Atu MOVL	(R13)(R8*1), R13
#define Atv MOVL	(R8)(CX*1), CX
#define Atw MOVL	(R8)(CX*1), R10
#define Atx MOVL	(R8)(CX*1), R8
#define Aty MOVL	(R8)(DI*1), BX
#define Atz MOVL	(R8)(DX*1), BX
#define Au ADJSP $24
#define Au0 MOVL	R13, 80(SP)
#define Au1 MOVL	R13, R9
#define Au2 MOVL	R15, 56(SP)
#define Au3 MOVL	R15, 72(SP)
#define Au4 MOVL	R15, R13
#define Au5 MOVL	R15, R9
#define Au6 MOVL	R15, SI
#define Au7 MOVL	R8, 100(SP)
#define Au8 MOVL	R8, l4+24(FP)
#define Au9 MOVL	R9, (CX)(BX*1)
#define AuA MOVL	DX, 64(SP)
#define AuB MOVL	DX, 84(SP)
#define AuC MOVL	DX, R10
#define AuD MOVL	DX, R12
#define AuE MOVL	R10, (DI)(R9*1)
#define AuF MOVL	R10, (DX)(R11*1)
#define AuG MOVL	R10, (SI)(R11*1)
#define AuH MOVL	R10, 116(SP)
#define AuI MOVL	R10, 44(SP)
#define AuJ MOVL	R10, 64(DX)
#define AuK MOVL	R10, 76(SP)
#define AuL MOVL	R10, 80(SP)
#define AuM MOVL	R10, 88(SP)
#define AuN MOVL	R10, R13
#define AuO MOVL	R11, (SI)(R9*1)
#define AuP MOVL	R11, 64(AX)
#define AuQ MOVL	R11, 64(DX)
#define AuR MOVL	R12, (DI)(R9*1)
#define AuS MOVL	R12, 68(SP)
#define AuT MOVL	R12, 76(SP)
#define AuU MOVL	R12, 96(SP)
#define AuV MOVL	R12, R10
#define AuW MOVL	R13, 48(SP)
#define AuX MOVL	R13, 52(SP)
#define AuY MOVL	R13, 56(SP)
#define AuZ MOVL	R13, 72(SP)
#define Aua MOVL	AX, 40(SP)
#define Aub MOVL	AX, 44(SP)
#define Auc MOVL	AX, 56(SP)
#define Aud MOVL	AX, 68(SP)
#define Aue MOVL	AX, 84(SP)
#define Auf MOVL	AX, R12
#define Aug MOVL	BX, 100(SP)
#define Auh MOVL	BX, 60(SP)
#define Aui MOVL	CX, (AX)(DX*1)
#define Auj MOVL	CX, (DX)(R12*1)
#define Auk MOVL	CX, (DX)(R8*1)
#define Aul MOVL	CX, 76(SP)
#define Aum MOVL	CX, 84(SP)
#define Aun MOVL	DI, (DX)(CX*1)
#define Auo MOVL	DI, 124(SP)
#define Aup MOVL	DI, 64(SP)
#define Auq MOVL	DI, 80(SP)
#define Aur MOVL	DI, 88(SP)
#define Aus MOVL	DI, R13
#define Aut MOVL	DI, R15
#define Auu MOVL	DI, l2+24(FP)
#define Auv MOVL	DX, (AX)(DI*1)
#define Auw MOVL	DX, (CX)(SI*1)
#define Aux MOVL	DX, 104(SP)
#define Auy MOVL	DX, 48(SP)
#define Auz MOVL	DX, 60(SP)
#define Av MOVL AX, r0+16(FP)
#define Av0 MOVQ	112(SP), BX
#define Av1 MOVQ	112(SP), CX
#define Av2 MOVQ	112(SP), SI
#define Av3 MOVQ	120(SP), R12
#define Av4 MOVQ	136(SP), DX
#define Av5 MOVQ	144(SP), R10
#define Av6 MOVQ	144(SP), R9
#define Av7 MOVQ	168(CX), R8
#define Av8 MOVQ	168(DX), R10
#define Av9 MOVQ	272(SP), R10
#define AvA MOVQ	$0, (DX)(SI*1)
#define AvB MOVQ	$0, (R8)(DX*1)
#define AvC MOVQ	$0, (R8)(R9*1)
#define AvD MOVQ	$0, (R8)(SI*1)
#define AvE MOVQ	(AX)(SI*1), SI
#define AvF MOVQ	(CX)(DX*1), DX
#define AvG MOVQ	(DI)(CX*1), CX
#define AvH MOVQ	(DI)(SI*1), AX
#define AvI MOVQ	(DI)(SI*1), R12
#define AvJ MOVQ	(DI)(SI*1), R13
#define AvK MOVQ	(DI)(SI*1), R15
#define AvL MOVQ	(DX)(SI*1), SI
#define AvM MOVQ	(R10)(DI*1), R10
#define AvN MOVQ	(R10)(DX*1), SI
#define AvO MOVQ	(R12)(DX*1), R9
#define AvP MOVQ	(R13)(R9*1), R13
#define AvQ MOVQ	(R15)(DX*1), R9
#define AvR MOVQ	(R8)(SI*1), R11
#define AvS MOVQ	(R8)(SI*1), R8
#define AvT MOVQ	(R9)(DI*1), R10
#define AvU MOVQ	(R9)(DI*1), R9
#define AvV MOVQ	(SI)(R10*1), R11
#define AvW MOVQ	(SI)(R8*1), AX
#define AvX MOVQ	(SI)(R8*1), R10
#define AvY MOVQ	104(SP), CX
#define AvZ MOVQ	104(SP), R8
#define Ava MOVL	R9, (DI)(R10*1)
#define Avb MOVL	R9, (DX)(CX*1)
#define Avc MOVL	R9, 40(SP)
#define Avd MOVL	R9, 80(SP)
#define Ave MOVL	R9, 92(SP)
#define Avf MOVL	R9, 96(SP)
#define Avg MOVL	R9, R11
#define Avh MOVL	SI, (AX)(DI*1)
#define Avi MOVL	SI, (R8)(R9*1)
#define Avj MOVL	SI, R10
#define Avk MOVL	SI, R13
#define Avl MOVL	l0+8(FP), DX
#define Avm MOVL	l0+8(FP), R15
#define Avn MOVL	l2+16(FP), CX
#define Avo MOVL	l2+16(FP), R10
#define Avp MOVL	l2+16(FP), R12
#define Avq MOVL	l2+24(FP), DI
#define Avr MOVL	l3+20(FP), CX
#define Avs MOVL	l3+20(FP), DI
#define Avt MOVL	l4+24(FP), R11
#define Avu MOVLQSX	R13, R11
#define Avv MOVLQSX l2+24(FP), DI
#define Avw MOVLQSX l3+32(FP), SI
#define Avx MOVLQSX l5+28(FP), R9
#define Avy MOVQ	$0, (CX)(R8*1)
#define Avz MOVQ	$0, (DI)(DX*1)
#define Aw MOVQ	SI, BX
#define Aw0 MOVQ	·_consts+128(SB), SI
#define Aw1 MOVQ	·_consts+152(SB), R13
#define Aw2 MOVQ	·_consts+152(SB), R9
#define Aw3 MOVQ	·_consts+160(SB), R15
#define Aw4 MOVQ	·_consts+224(SB), R8
#define Aw5 MOVQ	·_consts+24(SB), CX
#define Aw6 MOVQ	·_consts+72(SB), DI
#define Aw7 MOVQ	·_consts+8(SB), SI
#define Aw8 MOVQ l4+40(FP), R8
#define Aw9 MOVW	$2, (CX)(SI*1)
#define AwA MOVQ	R11, 72(SP)
#define AwB MOVQ	R11, 88(SP)
#define AwC MOVQ	R11, R8
#define AwD MOVQ	R11, R9
#define AwE MOVQ	R12, (R10)(R13*1)
#define AwF MOVQ	R12, 88(SP)
#define AwG MOVQ	R12, R8
#define AwH MOVQ	R13, CX
#define AwI MOVQ	R15, BX
#define AwJ MOVQ	R8, (SI)(R9*1)
#define AwK MOVQ	R8, 104(SP)
#define AwL MOVQ	R8, 160(SP)
#define AwM MOVQ	R8, 168(SI)
#define AwN MOVQ	R8, R10
#define AwO MOVQ	R9, (DX)(R10*1)
#define AwP MOVQ	R9, (DX)(R13*1)
#define AwQ MOVQ	R9, (DX)(SI*1)
#define AwR MOVQ	R9, (SI)(R10*1)
#define AwS MOVQ	R9, 128(SP)
#define AwT MOVQ	R9, 56(SP)
#define AwU MOVQ	SI, 112(SP)
#define AwV MOVQ	Ty0(SB), R8
#define AwW MOVQ	Ty3(SB), R9
#define AwX MOVQ	Ty4(SB), SI
#define AwY MOVQ	Ty6(SB), SI
#define AwZ MOVQ	m+0(FP), R13
#define Awa MOVQ	32(AX), R11
#define Awb MOVQ	32(CX), DI
#define Awc MOVQ	32(R8), R9
#define Awd MOVQ	40(CX), DI
#define Awe MOVQ	40(CX), R8
#define Awf MOVQ	40(SI), R8
#define Awg MOVQ	48(CX), DI
#define Awh MOVQ	48(CX), R8
#define Awi MOVQ	48(SI), R8
#define Awj MOVQ	72(AX), DX
#define Awk MOVQ	8(DI)(R8*1), DX
#define Awl MOVQ	8(R9)(DI*1), DX
#define Awm MOVQ	8(R9)(SI*1), DX
#define Awn MOVQ	8(SI)(R10*1), DX
#define Awo MOVQ	8(SI)(R11*1), DX
#define Awp MOVQ	80(SP), R12
#define Awq MOVQ	88(SP), R9
#define Awr MOVQ	BX, R11
#define Aws MOVQ	DI, (DX)(SI*1)
#define Awt MOVQ	DI, (SI)(R9*1)
#define Awu MOVQ	DX, (CX)(DI*1)
#define Awv MOVQ	DX, 80(SP)
#define Aww MOVQ	R10, 104(SP)
#define Awx MOVQ	R10, CX
#define Awy MOVQ	R10, DI
#define Awz MOVQ	R10, DX
#define Ax JGE	a0
#define Ax0 LEAL	(R15)(R11*1), DX
#define Ax1 LEAL	(R15)(R11*1), R9
#define Ax2 LEAL	(R15)(R15*2), R15
#define Ax3 LEAL	(R8)(DI*1), R11
#define Ax4 LEAL	(R8)(R11*1), R10
#define Ax5 LEAL	(R9)(BX*1), R10
#define Ax6 LEAL	(R9)(CX*1), R10
#define Ax7 LEAL	(R9)(R10*4), R9
#define Ax8 LEAL	(R9)(R8*1), R15
#define Ax9 LEAL	(SI)(R10*4), SI
#define AxA LEAL	(CX)(R13*8), SI
#define AxB LEAL	(CX)(R15*1), R11
#define AxC LEAL	(DI)(SI*1), R10
#define AxD LEAL	(DX)(R11*1), BX
#define AxE LEAL	(DX)(R13*8), BX
#define AxF LEAL	(DX)(R13*8), R8
#define AxG LEAL	(R10)(DI*8), DI
#define AxH LEAL	(R10)(R12*8), R10
#define AxI LEAL	(R10)(R15*1), DI
#define AxJ LEAL	(R10)(SI*1), R11
#define AxK LEAL	(R11)(CX*1), R8
#define AxL LEAL	(R11)(DX*1), R8
#define AxM LEAL	(R11)(R10*2), R11
#define AxN LEAL	(R11)(R11*2), CX
#define AxO LEAL	(R11)(R12*1), R15
#define AxP LEAL	(R11)(R9*1), R12
#define AxQ LEAL	(R12)(AX*8), SI
#define AxR LEAL	(R12)(R11*8), BX
#define AxS LEAL	(R12)(R12*2), DI
#define AxT LEAL	(R12)(R12*2), R13
#define AxU LEAL	(R12)(R12*2), R15
#define AxV LEAL	(R12)(R13*1), R15
#define AxW LEAL	(R12)(R9*1), DI
#define AxX LEAL	(R13)(R10*8), DI
#define AxY LEAL	(R13)(R13*1), DI
#define AxZ LEAL	(R13)(R15*8), SI
#define Axa MOVW	DI, (R12)(DX*1)
#define Axb MOVW	R10, (SI)(R8*1)
#define Axc MOVWLZX	(BX)(DX*1), BX
#define Axd MOVWLZX	(DI)(R8*1), R9
#define Axe MOVWLZX	(DI)(SI*1), DI
#define Axf MOVWLZX	(R9)(R12*1), R9
#define Axg ORQ	R11, R10
#define Axh SHLL	$16, DI
#define Axi SHRL	$1, R12
#define Axj SUBL	R15, DI
#define Axk ADDL	(DX)(R10*1), CX
#define Axl ADDL	(R12)(BX*1), CX
#define Axm ADDL	(R12)(R8*1), SI
#define Axn ADDL	(SI)(R10*1), R9
#define Axo ADDL	(SI)(R12*1), AX
#define Axp ADDL	(SI)(R13*1), R11
#define Axq IMUL3L	$28, R15, R11
#define Axr LEAL	(BX)(R10*1), R11
#define Axs LEAL	(BX)(R12*8), R10
#define Axt LEAL	(CX)(CX*2), R12
#define Axu LEAL	(CX)(R10*1), DX
#define Axv LEAL	(CX)(R10*1), R11
#define Axw LEAL	(CX)(R10*1), R12
#define Axx LEAL	(CX)(R11*1), R12
#define Axy LEAL	(CX)(R13*8), BX
#define Axz LEAL	(CX)(R13*8), CX
#define Ay MOVQ	32(AX), SI
#define Ay0 MOVL	(DX)(R12*1), R12
#define Ay1 MOVL	(DX)(R12*1), R15
#define Ay2 MOVL	(DX)(SI*1), R10
#define Ay3 MOVL	(R10)(DI*1), DI
#define Ay4 MOVL	(R10)(DX*1), BX
#define Ay5 MOVL	(R10)(DX*1), R11
#define Ay6 MOVL	(R10)(R13*1), R13
#define Ay7 MOVL	(R10)(R8*1), BX
#define Ay8 MOVL	(R10)(R9*1), R11
#define Ay9 MOVL	(R10)(SI*1), BX
#define AyA MOVBLZX	(R12)(R9*1), R9
#define AyB MOVBLZX	(R13)(DX*1), R13
#define AyC MOVBLZX	(R8)(DX*1), R8
#define AyD MOVBLZX	(R8)(R11*1), SI
#define AyE MOVBLZX	(R8)(SI*1), R9
#define AyF MOVBLZX	(R9)(R8*1), R12
#define AyG MOVBLZX	(SI)(DI*1), DI
#define AyH MOVBLZX	(SI)(DX*1), DX
#define AyI MOVBLZX	(SI)(R10*1), R11
#define AyJ MOVBLZX	(SI)(R9*1), R10
#define AyK MOVL	$-1, (AX)(DX*1)
#define AyL MOVL	$-1, (DX)(R11*1)
#define AyM MOVL	$-1, (DX)(R9*1)
#define AyN MOVL	$-1, (R8)(DX*1)
#define AyO MOVL	$-1, (SI)(DX*1)
#define AyP MOVL	$0, (R8)(R10*1)
#define AyQ MOVL	$0, (SI)(R11*1)
#define AyR MOVL	$1024, (SI)(DX*1)
#define AyS MOVL	$1024, (SI)(R10*1)
#define AyT MOVL	$2863311531, R13
#define AyU MOVL	$4294967295, R12
#define AyV MOVL	$82, (SI)(DX*1)
#define AyW MOVL	(BX)(R12*1), BX
#define AyX MOVL	(DI)(CX*1), R10
#define AyY MOVL	(DI)(SI*1), R10
#define AyZ MOVL	(DX)(R11*1), R12
#define Aya LEAL	(SI)(R12*8), R8
#define Ayb LEAL	(SI)(R15*8), AX
#define Ayc LEAL	-56613888(BX), BX
#define Ayd LEAL	-57344(R12), R13
#define Aye LEAL	-65280(R12), R13
#define Ayf LEAL	-65536(R12), R13
#define Ayg LEAL	-8232(R10), R11
#define Ayh LEAQ	(R8)(R12*1), SI
#define Ayi MOVB	$0, (DX)(R10*1)
#define Ayj MOVB	$1, (R9)(R11*1)
#define Ayk MOVB	R10B, (SI)(R11*1)
#define Ayl MOVB	R11B, (R8)(R9*1)
#define Aym MOVB	R13B, (SI)(R11*1)
#define Ayn MOVB	R15B, (DX)(DI*1)
#define Ayo MOVB	SIB, (R8)(R11*1)
#define Ayp MOVBLZX	(AX)(CX*1), CX
#define Ayq MOVBLZX	(BX)(DX*1), BX
#define Ayr MOVBLZX	(DX)(CX*1), CX
#define Ays MOVBLZX	(DX)(DI*1), DI
#define Ayt MOVBLZX	(DX)(R10*1), R10
#define Ayu MOVBLZX	(DX)(R10*1), R11
#define Ayv MOVBLZX	(DX)(SI*1), DX
#define Ayw MOVBLZX	(R10)(DI*1), R10
#define Ayx MOVBLZX	(R10)(DX*1), R10
#define Ayy MOVBLZX	(R12)(CX*1), R12
#define Ayz MOVBLZX	(R12)(DX*1), DX
#define Az DECQ	DX
#define Az0 MOVL	R12, (SI)(DI*1)
#define Az1 MOVL	R13, (DX)(R8*1)
#define Az2 MOVL	R13, (R8)(R12*1)
#define Az3 MOVL	R15, (DI)(R12*1)
#define Az4 MOVL	R15, (R10)(CX*1)
#define Az5 MOVL	R15, (R8)(DX*1)
#define Az6 MOVL	R15, (SI)(DX*1)
#define Az7 MOVL	R9, (DX)(R12*1)
#define Az8 MOVL	R9, (R8)(R10*1)
#define Az9 MOVL	R9, (SI)(R11*1)
#define AzA MOVL	(SI)(DX*1), R13
#define AzB MOVL	(SI)(R10*1), R13
#define AzC MOVL	(SI)(R10*1), R8
#define AzD MOVL	(SI)(R12*1), R11
#define AzE MOVL	(SI)(R13*1), R15
#define AzF MOVL	(SI)(R8*1), R12
#define AzG MOVL	AX, (R9)(R10*1)
#define AzH MOVL	AX, (SI)(R11*1)
#define AzI MOVL	CX, (R10)(R12*1)
#define AzJ MOVL	CX, (R8)(R10*1)
#define AzK MOVL	CX, (R8)(R12*1)
#define AzL MOVL	DI, (DX)(R15*1)
#define AzM MOVL	DI, (R9)(R10*1)
#define AzN MOVL	DX, (DI)(R10*1)
#define AzO MOVL	DX, (R12)(AX*1)
#define AzP MOVL	R10, (DX)(CX*1)
#define AzQ MOVL	R10, (R8)(R15*1)
#define AzR MOVL	R11, (DI)(R12*1)
#define AzS MOVL	R11, (DI)(R9*1)
#define AzT MOVL	R11, (R8)(CX*1)
#define AzU MOVL	R11, (R9)(R12*1)
#define AzV MOVL	R11, (R9)(R13*1)
#define AzW MOVL	R11, (SI)(R8*1)
#define AzX MOVL	R12, (DX)(R11*1)
#define AzY MOVL	R12, (R8)(R13*1)
#define AzZ MOVL	R12, (R8)(R9*1)
#define Aza MOVL	(R10)(SI*1), SI
#define Azb MOVL	(R11)(R10*1), R12
#define Azc MOVL	(R11)(R8*1), BX
#define Azd MOVL	(R11)(R8*1), R13
#define Aze MOVL	(R11)(R9*1), R13
#define Azf MOVL	(R11)(SI*1), R10
#define Azg MOVL	(R11)(SI*1), R12
#define Azh MOVL	(R12)(DI*1), R13
#define Azi MOVL	(R12)(R10*1), R13
#define Azj MOVL	(R12)(R8*1), R13
#define Azk MOVL	(R12)(R9*1), R13
#define Azl MOVL	(R12)(SI*1), R13
#define Azm MOVL	(R12)(SI*1), SI
#define Azn MOVL	(R13)(DI*1), CX
#define Azo MOVL	(R13)(DI*1), R13
#define Azp MOVL	(R13)(R9*1), R13
#define Azq MOVL	(R15)(DI*1), R15
#define Azr MOVL	(R15)(R10*1), R15
#define Azs MOVL	(R8)(R10*1), R9
#define Azt MOVL	(R8)(R15*1), R15
#define Azu MOVL	(R8)(SI*1), R10
#define Azv MOVL	(R9)(CX*1), R12
#define Azw MOVL	(R9)(DX*1), R10
#define Azx MOVL	(R9)(R11*1), R11
#define Azy MOVL	(SI)(DI*1), R10
#define Azz MOVL	(SI)(DI*1), R15
#define Ba MOVQ	m+0(FP), DX
#define Ba0 MOVQ	·_consts+224(SB), R9
#define Ba1 MOVQ	·_consts+232(SB), R15
#define Ba2 MOVQ	·_consts+240(SB), BX
#define Ba3 MOVQ	·_consts+272(SB), R10
#define Ba4 MOVQ	·_consts+280(SB), R10
#define Ba5 MOVQ	·_consts+32(SB), R10
#define Ba6 MOVQ	·_consts+40(SB), SI
#define Ba7 MOVQ	·_consts+48(SB), SI
#define Ba8 MOVQ	·_consts+56(SB), R8
#define Ba9 MOVQ	·_consts+64(SB), R10
#define BaA MOVQ	8(R8)(R10*1), DX
#define BaB MOVQ	8(R8)(R9*1), DX
#define BaC MOVQ	8(R9)(R8*1), DX
#define BaD MOVQ	8(SI)(DX*1), DX
#define BaE MOVQ	8(SI)(R12*1), DX
#define BaF MOVQ	8(SI)(R9*1), SI
#define BaG MOVQ	DI, (R10)(CX*1)
#define BaH MOVQ	DI, (R10)(R8*1)
#define BaI MOVQ	R10, (DI)(R11*1)
#define BaJ MOVQ	R10, (SI)(DI*1)
#define BaK MOVQ	R10, (SI)(R9*1)
#define BaL MOVQ	R11, (R9)(R12*1)
#define BaM MOVQ	R12, (R9)(R13*1)
#define BaN MOVQ	R13, (R9)(AX*1)
#define BaO MOVQ	R8, (DX)(R11*1)
#define BaP MOVQ	SI, (R12)(DI*1)
#define BaQ MOVQ	·_consts+104(SB), R11
#define BaR MOVQ	·_consts+112(SB), AX
#define BaS MOVQ	·_consts+112(SB), CX
#define BaT MOVQ	·_consts+120(SB), DI
#define BaU MOVQ	·_consts+144(SB), R8
#define BaV MOVQ	·_consts+152(SB), R15
#define BaW MOVQ	·_consts+152(SB), R8
#define BaX MOVQ	·_consts+160(SB), BX
#define BaY MOVQ	·_consts+160(SB), R13
#define BaZ MOVQ	·_consts+224(SB), R11
#define Baa MOVL	SI, (R12)(R11*1)
#define Bab MOVQ	$-1, (DI)(SI*1)
#define Bac MOVQ	$0, (R10)(R15*1)
#define Bad MOVQ	$0, (R12)(AX*1)
#define Bae MOVQ	$0, (SI)(R10*1)
#define Baf MOVQ	$132, (SI)(CX*1)
#define Bag MOVQ	$281474976710655, R9
#define Bah MOVQ	$32772, (SI)(R8*1)
#define Bai MOVQ	$4611404543450677248, R9
#define Baj MOVQ	(DI)(SI*1), R11
#define Bak MOVQ	(R10)(CX*1), CX
#define Bal MOVQ	(R10)(DI*1), DI
#define Bam MOVQ	(R10)(R12*1), R12
#define Ban MOVQ	(R10)(R8*1), R8
#define Bao MOVQ	(R10)(R9*1), R10
#define Bap MOVQ	(R12)(R10*1), R12
#define Baq MOVQ	(R12)(R9*1), R12
#define Bar MOVQ	(R8)(R10*1), R9
#define Bas MOVQ	(R8)(R9*1), R10
#define Bat MOVQ	(R9)(SI*1), R10
#define Bau MOVQ	(SI)(R10*1), R10
#define Bav MOVQ	(SI)(R12*1), DX
#define Baw MOVQ	(SI)(R12*1), R13
#define Bax MOVQ	(SI)(R12*1), SI
#define Bay MOVQ	8(R10)(SI*1), SI
#define Baz MOVQ	8(R11)(R10*1), R10
#define Bb MOVL DI, 16(SP)
#define BbA MOVWLZX	(R15)(SI*1), R15
#define BbB MOVWLZX	(R8)(AX*1), R8
#define BbC MOVWLZX	(R8)(R10*1), R11
#define BbD MOVWLZX	(R8)(SI*1), R9
#define BbE MOVWLZX	(R9)(SI*1), R9
#define BbF MOVWLZX	(SI)(AX*1), AX
#define BbG MOVWLZX	(SI)(R12*1), SI
#define BbH MOVWLZX	(SI)(R8*1), R10
#define BbI MOVWLZX	(SI)(R8*1), R8
#define Bba MOVQ	·_consts+72(SB), R11
#define Bbb MOVQ	·_consts+8(SB), DI
#define Bbc MOVQ	·_consts+8(SB), DX
#define Bbd MOVQ	·_consts+8(SB), R11
#define Bbe MOVQ	·_consts+80(SB), R11
#define Bbf MOVQ	·_consts+88(SB), SI
#define Bbg MOVQ	·_consts+96(SB), SI
#define Bbh MOVW	DI, (R12)(R8*1)
#define Bbi MOVW	R10, (R8)(R11*1)
#define Bbj MOVW	R10, (SI)(DI*1)
#define Bbk MOVW	R11, (R8)(R10*1)
#define Bbl MOVW	R12, (DI)(R10*1)
#define Bbm MOVW	R8, (R12)(R9*1)
#define Bbn MOVWLZX	(AX)(R12*1), AX
#define Bbo MOVWLZX	(DI)(DX*1), DI
#define Bbp MOVWLZX	(DI)(R10*1), R12
#define Bbq MOVWLZX	(DX)(R11*1), R11
#define Bbr MOVWLZX	(R10)(CX*1), R10
#define Bbs MOVWLZX	(R10)(DX*1), R10
#define Bbt MOVWLZX	(R11)(DX*1), R11
#define Bbu MOVWLZX	(R11)(R8*1), R13
#define Bbv MOVWLZX	(R12)(CX*1), CX
#define Bbw MOVWLZX	(R12)(DX*1), DI
#define Bbx MOVWLZX	(R12)(R8*1), R9
#define Bby MOVWLZX	(R12)(SI*1), R12
#define Bbz MOVWLZX	(R12)(SI*1), SI
#define Bc XORL	AX, AX
#define Bd MOVL	l2+16(FP), DI
#define Be MOVQ	AX, DX
#define Bf MOVQ	SI, 168(AX)
#define Bg MOVQ	DX, BX
#define Bh DECQ	SI
#define Bi MOVQ	DX, AX
#define Bj MOVQ	168(AX), DX
#define Bk TESTQ	DX, DX
#define Bl MOVLQSX 16(SP), AX
#define Bm TESTL	AX, AX
#define Bn MOVL AX, r0+24(FP)
#define Bo MOVLQSX l2+16(FP), DI
#define Bp JMP	a2
#define Bq MOVQ	m+0(FP), CX
#define Br MOVL	DI, DI
#define Bs JEQ	a1
#define Bt CALL	SI
#define Bu MOVQ	(DX), SI
#define Bv MOVL	CX, CX
#define Bw TESTL	CX, CX
#define Bx MOVQ	AX, SI
#define By MOVL	R8, R8
#define Bz MOVQ	32(AX), DX
#define Ca MOVQ	40(AX), SI
#define Cb MOVQ	AX, BX
#define Cc TESTQ	SI, SI
#define Cd TESTQ	BX, BX
#define Ce MOVQ	168(AX), SI
#define Cf MOVQ	48(AX), SI
#define Cg JMP	a5
#define Ch MOVL	R11, R11
#define Ci JMP	a3
#define Cj JMP	a4
#define Ck MOVL	R9, R9
#define Cl TESTL	DI, DI
#define Cm JMP	a1
#define Cn MOVL	SI, SI
#define Co MOVL	$1, AX
#define Cp MOVLQSX	(SI), SI
#define Cq MOVQ	SI, DX
#define Cr SHLQ	$4, SI
#define Cs MOVL	R10, R10
#define Ct CALL	CX
#define Cu MOVQ	CX, AX
#define Cv MOVQ	32(DX), SI
#define Cw MOVL	DX, DX
#define Cx XCHGL	AX, AX
#define Cy MOVL	$1, CX
#define Cz TESTL	R8, R8
#define Da JMP	a6
#define Db JNE	a1
#define Dc MOVQ	(DX), CX
#define Dd TESTL	R9, R9
#define De JEQ	a3
#define Df MOVL	BX, l0+8(FP)
#define Dg SHLQ	$4, DI
#define Dh TESTL	BX, BX
#define Di MOVLQSX	(DI), DI
#define Dj DECQ	BX
#define Dk JMP	a8
#define Dl MOVQ	DI, SI
#define Dm JMP	ab
#define Dn MOVQ	168(AX), BX
#define Do MOVQ	32(CX), SI
#define Dp TESTL	R10, R10
#define Dq JEQ	a7
#define Dr JMP	a9
#define Ds MOVQ	32(AX), R8
#define Dt CMPQ	SI, DI
#define Du JEQ	a2
#define Dv MOVL	BX, BX
#define Dw JMP	a7
#define Dx JMP	af
#define Dy MOVL	CX, BX
#define Dz MOVL	R12, R12
#define Ea MOVQ	CX, 168(AX)
#define Eb TESTL	SI, SI
#define Ec MOVL	DI, CX
#define Ed JNE	a3
#define Ee MOVQ	m+0(FP), SI
#define Ef JEQ	a4
#define Eg MOVL	R15, R15
#define Eh MOVL	R13, R13
#define Ei TESTL	R11, R11
#define Ej MOVQ	32(AX), DI
#define Ek MOVQ	R10, AX
#define El TESTL	R12, R12
#define Em JEQ	a5
#define En JNE	a9
#define Eo MOVL	CX, l1+12(FP)
#define Ep MOVQ	8(DI)(SI*1), DX
#define Eq MOVQ	R8, 168(AX)
#define Er JMP	aa
#define Es MOVL	60(SP), R9
#define Et CALL ·Fn20(SB)
#define Eu MOVQ	AX, m+0(FP)
#define Ev MOVQ	R9, AX
#define Ew JEQ	a0
#define Ex MOVL	BX, CX
#define Ey MOVQ	DI, BX
#define Ez JNE	a6
#define Fa MOVL	$1, SI
#define Fb MOVL	(SI)(DX*1), SI
#define Fc MOVL	CX, AX
#define Fd SHLQ	$4, R8
#define Fe CMPQ	R8, SI
#define Ff MOVLQSX	(R8), R8
#define Fg MOVQ	Ty0(SB), BX
#define Fh JNE	a2
#define Fi MOVL	BX, R8
#define Fj MOVL	R9, CX
#define Fk JEQ	a6
#define Fl JNE	a4
#define Fm JNE	a5
#define Fn MOVL AX, r0+8(FP)
#define Fn196 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p10·Fn196
#define Fn228 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn228
#define Fn241 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn241
#define Fn242 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn242
#define Fn302 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn302
#define Fn308 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn308
#define Fn327 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn327
#define Fn344 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn344
#define Fn379 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn379
#define Fn406 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p8·Fn406
#define Fn413 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn413
#define Fo XORL	DX, DX
#define Fp MOVL	CX, R9
#define Fq MOVL	l3+20(FP), SI
#define Fr MOVQ	R8, AX
#define Fs JMP	ad
#define Ft MOVL	DX, CX
#define Fu MOVLQSX 24(SP), AX
#define Fv MOVQ	32(AX), CX
#define Fw JMP	aj
#define Fx JNE	a8
#define Fy MOVL	(DI)(DX*1), DI
#define Fz MOVLQSX	DI, CX
#define Ga MOVQ	168(AX), R8
#define Gb CALL ·Fn19(SB)
#define Gc CMPQ	R9, SI
#define Gd MOVBLZX	CL, AX
#define Ge MOVL	DI, l2+16(FP)
#define Gf MOVL	l0+8(FP), R8
#define Gg MOVL	l1+12(FP), BX
#define Gh MOVQ	168(DX), BX
#define Gi MOVQ	168(DX), SI
#define Gj MOVQ	64(SP), R8
#define Gk MOVQ	DI, 168(AX)
#define Gl MOVQ	R8, BX
#define Gm CMPQ	SI, R8
#define Gn DECQ	DI
#define Gp JMP	ae
#define Gq MOVL	(CX)(DX*1), CX
#define Gr MOVL	56(SP), R10
#define Gs MOVL	R10, CX
#define Gt MOVLQSX	SI, SI
#define Gu MOVQ	168(AX), R9
#define Gv MOVQ	BX, SI
#define Gw CMPQ	R10, SI
#define Gx MOVL	DI, BX
#define Gy MOVL	SI, CX
#define Gz MOVQ	168(DX), DI
#define Ha MOVQ	56(SP), DI
#define Hb MOVQ	72(SP), DI
#define Hc SHLL	CX, SI
#define Hd SHRQ	$5, SI
#define He TESTL	DX, DX
#define Hf XORL	R8, R8
#define Hg ADDQ	R8, SI
#define Hh MOVL	60(SP), R8
#define Hi MOVL	96(SP), R9
#define Hj MOVQ	168(CX), BX
#define Hk MOVQ	56(SP), R8
#define Hl MOVQ	64(SP), DI
#define Hm MOVQ	SI, DI
#define Hn MOVQ	SI, R8
#define Ho MOVQ	Ty0(SB), SI
#define Hp CALL Hp1(SB)
#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp4 ·gcasmH4
#define Hp5 ·gcasmH5
#define Hq JNE	a7
#define Hr MOVL	64(SP), R9
#define Hs MOVL	R8, CX
#define Ht MOVL	R8, R9
#define Hu MOVL	R9, 64(AX)
#define Hv MOVQ	Ty1(SB), SI
#define Hw XORL	DI, DI
#define Hx CMPL	DI, SI
#define Hy JMP	ah
#define Hz JNE	ac
#define Ia MOVL	$1, DI
#define Ib MOVL	(DI)(SI*1), R8
#define Ic MOVL	BX, SI
#define Id MOVL	CX, R10
#define Ie MOVL	CX, R8
#define If MOVL SI, 20(SP)
#define Ig MOVLQSX	SI, DX
#define Ih MOVQ	40(AX), R8
#define Ii MOVQ	48(AX), R8
#define Ij XORL	R11, R11
#define Ik CMPL	CX, DI
#define Il CMPL	DI, R12
#define Im JEQ	a8
#define In JMP	ac
#define Io JNE	ae
#define Ip LEAQ	-1(SI), DX
#define Iq MOVL	$1, R12
#define Ir MOVL	48(SP), SI
#define Is MOVL	52(SP), CX
#define It MOVL	52(SP), DX
#define Iu MOVL	60(SP), DI
#define Iv MOVL	72(SP), R11
#define Iw MOVL	AX, BX
#define Ix MOVL	CX, DI
#define Iy MOVL	R8, BX
#define Iz MOVL	R8, R10
#define Ja MOVL	R9, 60(SP)
#define Jb MOVL	l0+8(FP), DI
#define Jc MOVQ	BX, DX
#define Jd MOVQ	R13, AX
#define Je INCL	R11
#define Jf INCL	SI
#define Jg JGE	a2
#define Jh JGE	a3
#define Ji JNE	ab
#define Jj MOVL	(DI)(SI*1), DI
#define Jk MOVL	52(SP), R9
#define Jl MOVL	R8, 64(AX)
#define Jm MOVLQSX l3+20(FP), SI
#define Jn MOVQ	168(CX), DI
#define Jo MOVQ	40(AX), DI
#define Jp MOVQ	AX, CX
#define Jq MOVQ	CX, DX
#define Jr MOVQ	SI, AX
#define Js MOVQ	SI, CX
#define Jt ADDQ	R9, R8
#define Ju JCS	a4
#define Jv JGE	a5
#define Jw JMP	ai
#define Jx MOVBLZX	DIB, DI
#define Jy MOVL	$2264400, BX
#define Jz MOVL	$4, CX
#define Ka MOVL	(R11)(SI*1), R11
#define Kb MOVL	52(SP), R10
#define Kc MOVL	BX, DX
#define Kd MOVL	R9, BX
#define Ke MOVL	R9, DI
#define Kf MOVL	R9, R10
#define Kg MOVQ	48(AX), DI
#define Kh MOVQ	8(SI)(R8*1), DX
#define Ki MOVQ	R8, SI
#define Kj MOVQ	R9, 168(AX)
#define Kk MOVQ	R9, BX
#define Kl MOVQ	SI, 168(DX)
#define Km XORL	R9, R9
#define Kn XORL	SI, SI
#define Ko ADDQ	R9, DI
#define Kp CALL ·Fn11(SB)
#define Kq CMPQ	DI, SI
#define Kr JNE	aa
#define Ks LEAQ	-1(BX), DX
#define Kt MOVL	(R8)(DX*1), R8
#define Ku MOVL	56(SP), R8
#define Kv MOVL	72(SP), R8
#define Kw MOVL	CX, SI
#define Kx MOVL	l0+8(FP), R9
#define Ky MOVQ	32(SI), DI
#define Kz ADJSP $-32
#define La ADJSP $32
#define Lb JEQ	a9
#define Lc JGT	a4
#define Ld JNE	a0
#define Le JNE	ad
#define Lf LEAL	(BX)(R10*8), CX
#define Lg LEAQ	-1(BX), SI
#define Lh LEAQ	-1(DX), CX
#define Li MOVL	(CX)(SI*1), CX
#define Lj MOVL	52(SP), DI
#define Lk MOVL	52(SP), R11
#define Ll MOVL	56(SP), R9
#define Lm MOVL	68(SP), R15
#define Ln MOVL	68(SP), R8
#define Lo MOVL	BX, DI
#define Lp MOVL	DI, R8
#define Lq MOVL	R9, 52(SP)
#define Lr MOVQ	168(AX), DI
#define Lt MOVQ	56(SP), SI
#define Lu MOVQ	64(SP), R9
#define Lv MOVQ	8(R8)(SI*1), DX
#define Lw MOVQ	8(SI)(DI*1), DX
#define Lx MOVQ	CX, BX
#define Ly TESTQ	CX, CX
#define Lz CALL	DI
#define Ma DECQ	R8
#define Mb JNE	ag
#define Mc LEAL	-8(BX), R8
#define Md LEAL	4(CX), CX
#define Me LEAQ	(SI)(DX*1), CX
#define Mf MOVL	56(SP), R11
#define Mg MOVL	68(SP), R9
#define Mh MOVL	R10, 52(SP)
#define Mi MOVL	R10, 60(SP)
#define Mj MOVL	R11, BX
#define Mk MOVL	R11, CX
#define Ml MOVL	R11, R12
#define Mm MOVQ	(DI)(SI*1), R10
#define Mn MOVQ	(SI)(R8*1), DI
#define Mo MOVQ	(SI), DI
#define Mp MOVQ	168(AX), CX
#define Mq MOVQ	168(SI), R8
#define Mr NEGL	DI
#define Ms XORL	BX, BX
#define Mt CMPL	R9, R10
#define Mu JCS	a1
#define Mv JEQ	aa
#define Mw JEQ	ab
#define Mx MOVBLZX	R8B, R8
#define My MOVL	(DX)(SI*1), SI
#define Mz MOVL	60(SP), R10
#define Na MOVL	60(SP), R11
#define Nb MOVL	64(SP), R10
#define Nc MOVL	76(SP), R12
#define Nd MOVL	AX, AX
#define Ne MOVL	R10, 56(SP)
#define Nf MOVL	R11, 56(SP)
#define Ng MOVL	R12, CX
#define Nh MOVL	SI, 64(AX)
#define Ni MOVQ	32(AX), AX
#define Nj MOVQ	40(AX), R9
#define Nk MOVQ	48(AX), R9
#define Nl MOVQ	88(SP), DI
#define Nm MOVQ	R10, BX
#define Nn MOVQ	R11, AX
#define No ADDQ	R8, DI
#define Np CALL Fn241(SB)
#define Nq CALL ·Fn18(SB)
#define Nr INCL	R9
#define Ns JCS	a2
#define Nt JEQ	ac
#define Nu JLS	ab
#define Nv LEAL	8(BX), R9
#define Nw MOVL	$1, R15
#define Nx MOVL	(DX)(CX*1), CX
#define Ny MOVL	(R12)(SI*1), R12
#define Nz MOVL	68(SP), DI
#define Oa MOVL	76(SP), R8
#define Ob MOVL	R11, 60(SP)
#define Oc MOVQ	80(SP), R8
#define Od MOVQ	R12, AX
#define Oe MOVQ	R9, SI
#define Of MOVQ	·_consts+16(SB), CX
#define Og CMPL	DI, R9
#define Oh CMPL	R10, SI
#define Oi DECQ	CX
#define Oj DECQ	R9
#define Ok JCS	a0
#define Ol JEQ	ad
#define Om JHI	a0
#define On JLS	a8
#define Oo LEAL	12(BX), R8
#define Op MOVL	$1, R10
#define Oq MOVL	52(SP), R8
#define Or MOVL	60(SP), DX
#define Os MOVL	64(AX), R8
#define Ot MOVL	64(SP), BX
#define Ou MOVL	76(SP), SI
#define Ov MOVL	AX, CX
#define Ow MOVL	BX, R9
#define Ox MOVL	CX, 52(SP)
#define Oy MOVL	CX, DX
#define Oz MOVL	DI, SI
#define Pa MOVL	R10, BX
#define Pb MOVL	R10, R8
#define Pc MOVL	R8, DI
#define Pd MOVL	l0+8(FP), CX
#define Pe MOVQ	(SI)(R8*1), R9
#define Pf MOVQ	104(SP), DI
#define Pg MOVQ	112(SP), R12
#define Ph MOVQ	80(SP), SI
#define Pi MOVQ	CX, DI
#define Pj MOVQ	·_consts+16(SB), R8
#define Pk MOVQ l1+16(FP), CX
#define Pl SUBL	SI, BX
#define Pm TESTL	R15, R15
#define Pn CMPQ	R8, BX
#define Po INCL	CX
#define Pp JCS	a3
#define Pq JEQ	ag
#define Pr JLS	a5
#define Ps JLS	a7
#define Pt JLS	a9
#define Pu JLS	aa
#define Pv JLS	ad
#define Pw JLS	ai
#define Px JNE	ai
#define Py MOVL	$1, BX
#define Pz MOVL	$48, (SI)(R8*1)
#define Qa MOVL	(R8)(SI*1), R8
#define Qb MOVL	(SI)(R8*1), R8
#define Qc MOVL	220(SP), SI
#define Qd MOVL	48(SP), R8
#define Qe MOVL	64(AX), SI
#define Qf MOVL	72(SP), R10
#define Qg MOVL	BX, R10
#define Qh MOVL	DI, AX
#define Qi MOVL	R10, 64(AX)
#define Qj MOVL	R8, 60(SP)
#define Qk MOVL	l1+12(FP), DI
#define Ql MOVQ	(SI)(DI*1), R8
#define Qm MOVQ	168(CX), SI
#define Qn MOVQ	168(DX), R8
#define Qo MOVQ	32(CX), DX
#define Qp MOVQ	56(SP), DX
#define Qq MOVQ	8(SI)(R9*1), DX
#define Qr MOVQ	R8, DI
#define Qs MOVQ	SI, 48(SP)
#define Qt MOVQ	Ty1(SB), BX
#define Qu MOVQ	Ty3(SB), BX
#define Qv SETNE	DIB
#define Qw SHLQ	CX, DI
#define Qx XORL	R12, R12
#define Qy ADDQ	$-32, DI
#define Qz CMPL	CX, R9
#define Ra CMPL	R8, SI
#define Rb CMPL	R9, $1
#define Rc CMPQ	R10, BX
#define Rd DECQ	168(AX)
#define Re INCL	R10
#define Rf JLS	a0
#define Rg JLS	ac
#define Rh JLS	af
#define Ri JMP	al
#define Rj JNE	af
#define Rk MOVL	$2, CX
#define Rl MOVL	44(SP), CX
#define Rm MOVL	68(SP), DX
#define Rn MOVL	BX, AX
#define Ro MOVL	R9, 68(SP)
#define Rp MOVL	R9, R8
#define Rq MOVL	SI, BX
#define Rr MOVL	SI, R8
#define Rs MOVL	l1+12(FP), R8
#define Rt MOVL	l4+24(FP), R8
#define Ru MOVQ	48(SP), SI
#define Rv MOVQ	64(SP), SI
#define Rw MOVQ	96(SP), AX
#define Rx MOVQ	BX, 168(AX)
#define Ry MOVQ	DI, 168(DX)
#define Rz MOVQ	DI, 72(SP)
#define Sa MOVQ	DI, DX
#define Sb NEGL	R9
#define Sc NEGQ	DI
#define Sd SHLQ	CX, R15
#define Se TESTL	R13, R13
#define Sf TESTQ	DI, DI
#define Sg XORL	R10, R10
#define Sh ADDL	$-32, DI
#define Si ADDQ	R9, SI
#define Sj BSRQ	DI, DI
#define Sk CMPL	R9, R8
#define Sl DECL	DI
#define Sm DECL	R9
#define Sn JCC	a1
#define So JLS	a1
#define Sp JLS	ah
#define Sq JMP	an
#define Sr JMP	as
#define Ss JNE	ah
#define St JNE	ak
#define Su JNE	aq
#define Sv LEAL	(R11)(R12*1), R13
#define Sw LEAL	-8(R8), R9
#define Sx LEAL	8(AX), R8
#define Sy LEAL	8(BX), R10
#define Sz LEAL	8(SI), SI
#define Ta LEAQ	(DI)(DI*1), DI
#define Tb LEAQ	(R9)(R9*1), R9
#define Tbnd ·gcasmTrapBounds
#define Tc LEAQ	-1(BX), R9
#define Td LEAQ	-1(R8), DX
#define Tdiv ·gcasmTrapDivZero
#define Te LEAQ	1(DI), DI
#define Tf LEAQ	1(R9), R9
#define Tg MOVBLZX	CL, CX
#define Th MOVL	$1, R8
#define Ti MOVL	(R11)(DX*1), R11
#define Tj MOVL	(R9)(R8*1), R10
#define Tk MOVL	44(SP), DI
#define Tl MOVL	44(SP), R10
#define Tm MOVL	48(SP), DI
#define Tn MOVL	56(SP), CX
#define To MOVL	64(SP), R8
#define Tp MOVL	68(SP), R12
#define Tq MOVL	84(SP), R10
#define Tr MOVL	CX, 44(SP)
#define Ts MOVL	CX, 48(SP)
#define Tsig ·gcasmTrapIndirectSig
#define Tt MOVL	DX, 64(AX)
#define Tu MOVL	R10, SI
#define Tv MOVL	R11, DI
#define Tw MOVL	R8, (SI)(R9*1)
#define Tx MOVL	R9, 56(SP)
#define Ty MOVQ	168(AX), R10
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Tz MOVQ	32(AX), R10
#define Ua MOVQ	72(SP), R8
#define Ub MOVQ	88(SP), SI
#define Uc MOVQ	AX, R8
#define Ud MOVQ	DX, SI
#define Ue MOVQ	R10, 168(AX)
#define Uf MOVQ	R10, SI
#define Ug MOVQ	R8, CX
#define Uh NEGL	R11
#define Ui NEGQ	R9
#define Uj SHLQ	CX, R9
#define Uk TESTB	AL, (AX)
#define Ul TESTQ	R8, R8
#define Um ADDL	$-32, R9
#define Un ADDL	$4, DI
#define Uo ADDQ	$-32, R9
#define Up ADDQ	R10, R8
#define Uq CALL	R8
#define Ur CMPL	DI, $1
#define Us CMPL	R10, R11
#define Ut CMPL	R11, R10
#define Uu CMPL	R12, R11
#define Uv CMPQ	AX, BX
#define Uw CMPQ	R9, DI
#define Ux INCL	BX
#define Uy INCL	DI
#define Uz INCL	R12
#define Va JCC	a0
#define Vb JCC	a4
#define Vc JEQ	ae
#define Vd JGE	a7
#define Ve JGT	a3
#define Vf JLS	ae
#define Vg JNE	al
#define Vh LEAL	(R11)(R8*1), R15
#define Vi LEAL	8(BX), CX
#define Vj LEAQ	-1(R9), R8
#define Vk MOVB	R13B, (SI)(R15*1)
#define Vl MOVB	SIB, (DX)(DI*1)
#define Vm MOVL	$1, DX
#define Vn MOVL	$1, R11
#define Vo MOVL	$1, R9
#define Vp MOVL	(BX)(DX*1), BX
#define Vq MOVL	(R8)(DI*1), R9
#define Vr MOVL	(SI)(AX*1), SI
#define Vs MOVL	(SI)(DX*1), DX
#define Vt MOVL	104(SP), R10
#define Vu MOVL	48(SP), CX
#define Vv MOVL	48(SP), R10
#define Vw MOVL	52(SP), AX
#define Vx MOVL	52(SP), R12
#define Vy MOVL	52(SP), SI
#define Vz MOVL	56(SP), DX
#define Wa MOVL	60(SP), CX
#define Wb MOVL	64(SP), DI
#define Wc MOVL	68(SP), SI
#define Wd MOVL	80(SP), R9
#define We MOVL	84(SP), DI
#define Wf MOVL	96(SP), R15
#define Wg MOVL	DI, 44(SP)
#define Wh MOVL	DI, 52(SP)
#define Wi MOVL	R10, 64(SP)
#define Wj MOVL	R10, R11
#define Wk MOVL	R12, R11
#define Wl MOVL	R15, R8
#define Wm MOVL	R8, AX
#define Wn MOVL	R9, 64(SP)
#define Wo MOVL	R9, AX
#define Wp MOVL	SI, 76(SP)
#define Wq MOVL	SI, DI
#define Wr MOVL	l2+16(FP), R9
#define Ws MOVL R8, 24(SP)
#define Wt MOVLQSX	AX, R8
#define Wu MOVQ	32(AX), R9
#define Wv MOVQ	48(SP), DX
#define Ww MOVQ	72(SP), DX
#define Wx MOVQ	72(SP), R9
#define Wy MOVQ	80(SP), BX
#define Wz MOVQ	88(SP), DX
#define Xa MOVQ	CX, R11
#define Xb MOVQ	DI, 104(SP)
#define Xc MOVQ	R8, 56(SP)
#define Xd MOVQ	R8, 64(SP)
#define Xe NEGL	DX
#define Xf SHLL	$2, CX
#define Xg SHLL	$5, CX
#define Xh SHLL	$5, DI
#define Xi XORL	R13, R13
#define Xj ADDL	$16, AX
#define Xk ADDL	$4, CX
#define Xl ADDQ	DI, SI
#define Xm ANDL	$63, CX
#define Xn BSRQ	R9, R9
#define Xo BTL	$0, CX
#define Xp CALL Hp4(SB)
#define Xq CALL ·Fn22(SB)
#define Xr CMPL	R11, DI
#define Xs CMPL	R8, $2
#define Xt CMPL	SI, $1
#define Xu CMPQ	R12, SI
#define Xv DECL	R10
#define Xw DECL	R8
#define Xx JCC	a7
#define Xy JCS	a5
#define Xz JCS	a7
#define Ya JEQ	af
#define Yb JGE	a6
#define Yc JGT	a7
#define Yd JHI	a2
#define Ye JHI	a4
#define Yf JLS	a6
#define Yg JLS	ar
#define Yh JMP	ag
#define Yi JMP	ak
#define Yj JMP	ap
#define Yk JMP	b0
#define Yl JNE	ao
#define Ym LEAL	(BX)(R10*8), R11
#define Yn LEAL	(BX)(R10*8), R12
#define Yo LEAL	(CX)(R8*1), R10
#define Yp LEAL	-16(R9), R10
#define Yq LEAL	4(BX), R8
#define Yr LEAL	4(BX), R9
#define Ys LEAL	4(R12), R12
#define Yt LEAL	8(BX), R8
#define Yu LEAQ	(R10)(R10*1), R10
#define Yv LEAQ	1(R10), R10
#define Yw MOVBLZX	(SI)(DX*1), SI
#define Yx MOVBLZX	(SI)(R13*1), R13
#define Yy MOVBLZX	R9B, R9
#define Yz MOVBLZX	SIB, SI
#define Za MOVL	$-1, DX
#define Zb MOVL	$0, (SI)(R8*1)
#define Zc MOVL	(DI)(SI*1), CX
#define Zd MOVL	(R8)(SI*1), R9
#define Ze MOVL	(R9)(SI*1), R9
#define Zf MOVL	100(SP), R8
#define Zg MOVL	40(SP), R8
#define Zh MOVL	60(SP), SI
#define Zi MOVL	64(AX), DX
#define Zj MOVL	64(AX), R9
#define Zk MOVL	64(SP), CX
#define Zl MOVL	64(SP), R11
#define Zm MOVL	76(SP), CX
#define Zn MOVL	80(SP), R11
#define Zo MOVL	84(SP), R8
#define Zp MOVL	84(SP), R9
#define Zq MOVL	88(SP), DX
#define Zr MOVL	92(SP), CX
#define Zs MOVL	92(SP), R13
#define Zt MOVL	AX, 52(SP)
#define Zu MOVL	BX, R11
#define Zv MOVL	BX, R12
#define Zw MOVL	CX, 56(SP)
#define Zx MOVL	DI, DX
#define Zy MOVL	DI, R12
#define Zz MOVL	R10, R9

TEXT ·Fn10(SB), $64-24
Ai;Ah;Ak;As;Bo;Jm;Bj;Ds;Cl;Ew;Eu;Df;Ge;AbR;MOVQ	R8, 48(SP);Km;Bp;a0:;Ex;AnQ;Al;Ac;a1:;Xk;Nr;a2:;Az;Bk;Jh;AbA;Adv;Bg;Aa;Ag;Ae;Af;Ah6;Ad;Fq;Bd;MOVQ	48(SP), R8;AeX;Be;Ab;a3:;Og;Ef;Id;AeR;Oh;Db;Ak9;MOVB	$1, (R8)(CX*1);Ex;MOVL	R9, (R8)(CX*1);Al;Ac;a4:;Ex;AnQ;Al;Ac

TEXT ·Fn100(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Dh;Bs;Ay;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a1:;Al;Ac

TEXT ·Fn101(SB), $0-12
Ai;Ah;MOVL	$6964872, AX;Fn;Ac

TEXT ·Fn103(SB), $72-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Ks;Al;MOVL	$36, BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Of;AcY;Ar;Bp;a1:;Abf;MOVQ	$644, (SI)(CX*1);LEAL	16(AX), CX;a2:;Ox;LEAQ	-1(DI), CX;MOVQ	CX, 168(DX);Bi;MOVL	$4, BX;Aa;Aj;Nq;Bl;Bq;Qo;Hj;Bm;De;Aub;AfW;Kn;Da;a3:;Bc;a4:;Vy;LEAL	12(SI), DI;AsP;Wq;MOVQ	$0, (DX)(DI*1);LEAL	8(SI), DI;MOVL	AX, (DX)(DI*1);LEAL	16(SI), DI;AcS;Aao;AbP;Fn;Ac;a5:;AgZ;Br;AcS;Jf;a6:;Dj;Cd;Vd;Ady;Cu;Aa;Ag;Ae;Af;Bq;Qp;Ir;Cb;MOVL	44(SP), AX;a7:;CMPL	SI, $4;Fm;Cj

TEXT ·Fn104(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Eu;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;LEAL	17(BX), SI;Apt;MOVB	$0, (SI);Az;Al;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn105(SB);Fu;Bn;Ac

TEXT ·Fn107(SB), $128-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Lo;Ib;Yr;AhY;Acn;Hq;Xb;Sy;Adk;LEAL	(R8)(R8*1), R11;Cz;MOVL	$8, BX;CMOVLNE	R11, BX;MOVL	BX, (SI)(R9*1);SHLL	$2, BX;MOVL	(R10)(SI*1), R8;Dh;Fk;Cz;Em;Qj;Am0;Sw;Ck;Ai9;AoF;MOVLQSX	R9, R11;AoA;AeH;SHLL	CX, R13;Avu;Af1;MOVLQSX	BX, R15;ADDQ	R11, R15;LEAL	4(R15), CX;Apa;MOVQ	R9, 88(SP);Ai2;ADDQ	R11, R9;AjB;Agn;SUBL	R13, R8;Aag;ApZ;AlG;CMOVLCS	R12, CX;ApY;AbI;CMOVLHI	CX, R13;AaO;CMOVLCS	R9, R12;CMPL	R12, $32768;So;LEAL	65539(R12), R9;Agj;Sm;LEAL	65539(R13), R12;AjW;AaV;Ck;Tb;Tf;Dz;AcQ;AcR;Xn;Uo;Ui;Um;Sb;Fj;Vo;Uj;Aki;Aj6;NEGQ	R12;AjZ;AjM;Ng;Iq;Agi;AaO;Ef;Bp;a1:;LEAL	-1(R13), R9;Ck;Tb;Tf;Xn;Uo;Ui;Dd;Du;AaV;Um;Sb;Fj;Vo;Uj;Dz;AcQ;AcR;Aki;Aj6;NEGQ	R12;AjZ;AjM;Ng;Iq;Agi;CMPL	R9, R12;Ef;a2:;Az;Al;AwI;MOVQ	72(SP), CX;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;De;Wt;Ajq;Jt;Af3;Awq;Nb;Mt;Acj;Dd;Mw;AwU;Lq;Ij;AeZ;In;a3:;Af8;AeL;Bc;Dr;a4:;MOVLQSX	R8, CX;LEAQ	(CX)(R11*1), R8;Er;a5:;Lh;Ea;Aa;Aj;Nq;Bl;Bq;Do;Hj;Jq;Dr;a6:;Lh;Ea;Iy;Aa;Aj;Xq;Bq;Do;Hj;Jq;Bc;Dr;a7:;Ago;AlV;a8:;Ari;MOVL	R9, (SI)(DI*1);LEAL	(BX)(R8*4), BX;Dv;MOVL	CX, (SI)(BX*1);Al;Ac;a9:;Mg;MOVL	AX, (SI)(R9*1);Pf;Ac7;An;Abz;Bi;Jc;Kd;Dk;aa:;AcM;Bv;Wx;ApB;Zu;Ao6;ORQ	R11, R9;MOVQ	R9, (SI)(CX*1);Bg;Be;Wm;Dr;ab:;Lg;Kl;Bi;AmC;Aol;Hb;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ot;Pf;Abr;Ab0;Er;ac:;Dj;Cd;JGE	ad;Nf;Bi;Aa;Ag;Ae;Af;Ba;Av2;Ab0;Jk;Nb;Mf;AeZ;Cb;ad:;Sv;Eh;Yx;Vh;Eg;Vk;Je;AaS;JHI	ac;Dm

TEXT ·Fn11(SB), $88-20
Ai;Ah;Ak;As;Zi;MOVL	DX, 44(SP);Aeo;Lr;Ds;Ab1;Nh;AsL;Ow;Cm;a0:;Agm;a1:;Gn;Sf;Jg;AmZ;Ady;Ey;Aa;Ag;Ae;Af;An;MOVL	44(SP), DX;Aid;Ir;Ua;Kx;AdM;Ab;a2:;Qg;AeR;MOVL	SI, R11;Jf;Dp;Ld;Bw;Ef;LEAL	-8(DX), R10;Je;De;AdA;Wi;Ij;Kd;Dr;a3:;Gs;AnQ;Da;a4:;LEAL	(R9)(R11*4), CX;Md;a5:;Tt;Gk;Fc;Av;Ac;a6:;LEAL	-8(DX), CX;MOVQ	(R8)(CX*1), CX;BTQ	$32, CX;Xz;Ar;Cg;a7:;LEAL	(R9)(CX*4), CX;Cg;a8:;Agn;Je;a9:;Gn;Sf;AcB;Lq;Ob;Ey;Aa;Ag;Ae;Af;An;MOVL	44(SP), DX;Ad;Wc;Ua;Jk;Nb;Na;AdM;Ab;aa:;CMPL	SI, R11;Mw;Adx;AtB;CMPL	R12, CX;Fx;LEAL	-4(DX), CX;MOVB	$1, (R8)(CX*1);Gs;AzT;Ow;Da;ab:;Gs;AnQ;Ow;Da

TEXT ·Fn110(SB), $96-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Ge;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;ADDL	$14, DI;Asp;Rb;Fl;LEAL	15(BX), R9;Id;AtA;AyF;CMPL	R11, $9;Db;Ij;Bp;a1:;AkR;Akf;a2:;Ayl;Aew;Agu;Ff;Bh;Bf;Cf;Gm;JLS	aq;Ca;Fd;Ai8;Lv;Ho;Xu;JNE	ap;AbC;Wn;AdP;Ob;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Jb;LEAL	17(DI), R8;Any;AyE;Dn;Dd;Ed;Aaj;LEAL	12(R9), R10;AaI;Cp;Alr;Ue;AfF;Gw;JLS	ao;AfE;Cr;AvV;Awn;Qt;Acs;Abb;Dc;Kd;At;Ct;Au;Ab;Ay;Dn;Jb;Ku;a3:;Cy;Da;a4:;Bf;Bc;Bn;Ac;a5:;Ox;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Dn;Jb;Ku;Is;a6:;Dj;Cd;Vd;Ts;Aat;Aa;Ag;Ae;Af;Vu;Ph;Jb;Ku;Cb;Ab;a7:;Wx;Ah2;Wj;Api;AaN;JGT	a8;Ml;ADDL	$-9, R11;Mv;AaN;En;Gp;a8:;Ap1;JLE	ai;Ap2;Vc;Ml;a9:;CMPL	R12, $32;Hz;aa:;Nb;AyI;CMPL	R12, $9;Ji;Ij;Fs;ab:;Je;Akf;Fs;ac:;CMPL	R12, $95;Px;Nb;AyI;Je;Akf;Po;ad:;MOVB	R11B, (SI)(R10*1);Na;Agv;Cp;LEAQ	-1(BX), R12;MOVQ	R12, 168(AX);MOVQ	48(AX), R12;Xu;AcF;MOVQ	40(AX), R12;Cr;Baw;BaE;Fg;AaU;Em;Ri;ae:;CMPL	CX, $3;JCC	af;Gv;Cj;af:;Mg;AsB;Rb;Pq;Gv;Cj;ag:;Aaj;LEAL	4(R9), R10;MOVW	$14, (SI)(R10*1);Asz;Cz;Ss;LEAL	12(R9), R8;Hg;Cp;Abi;Eq;Ii;Fe;JLS	ak;Ih;Cr;AvX;Kh;Qt;Rc;Aba;Dc;Kd;At;Ct;Au;Bq;Do;Hj;Cu;Jb;ah:;LEAL	14(DI), CX;MOVB	$0, (SI)(CX*1);Rx;Co;Bn;Ac;ai:;Gv;Cj;aj:;Ek;Aq;Ap;ak:;Ao;al:;Jd;Aq;Ap;am:;Ao;an:;Nn;Aq;Ap;ao:;Ao;ap:;Od;Aw;Aq;Ap;aq:;Ao;Cx

TEXT ·Fn111(SB), $88-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Ge;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Un;Ahv;Ur;Kr;LEAL	15(BX), R9;Id;AtA;AyF;CMPL	R11, $9;Db;Ij;Bp;a1:;AkR;Akf;a2:;Ayl;Aew;Agu;Ff;Bh;Bf;Cf;Gm;Vf;Ca;Fd;Ai8;Lv;Ho;Xu;Le;Ro;AdP;Ado;Afj;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Jb;LEAL	14(DI), R8;Gu;AcT;AbZ;Ac4;CMPL	R10, $32;De;AgE;Ez;a3:;Add;MOVBLZX	(R11)(SI*1), R12;AgE;Fl;Xi;Cg;a4:;LEAL	1(R12), R13;ANDL	$3, R13;a5:;Aym;Zl;Agv;Cp;Oj;Kj;Nk;Gc;Rg;Nj;Cr;MOVQ	(SI)(R9*1), R11;Qq;Fg;Acs;Ji;Adt;Mh;Ank;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Nz;MOVBLZX	(DI)(SI*1), R8;Ll;ADDL	$-3, R9;Sb;Kb;AgE;MOVL	$0, R10;CMOVLEQ	R9, R10;ADDL	R10, R8;Gu;MOVB	R8B, (SI)(DI*1);Jb;a6:;AiW;AaF;MOVW	$4, (SI)(DX*1);LEAL	17(DI), DX;Ayv;He;Dq;Iu;Oe;Er;a7:;Zx;Ac8;ArV;Ami;Aei;Im;LEAL	8(DI), CX;AhZ;Dr;a8:;AfY;Asg;ADDL	$8, DI;AbC;LEAL	(R8)(R8*1), R9;Cz;AeM;CMOVLNE	R9, CX;MOVL	CX, (SI)(R10*1);MOVL	(SI)(DI*1), BX;Al;Xf;Aa;Aj;Am;Aeb;Bl;Ba;Cv;AbX;Nz;Afa;Hb;Ib;Ov;Bi;Sa;a9:;LEAL	1(R8), BX;MOVL	BX, (SI)(DX*1);LEAL	(CX)(R8*4), CX;Bv;AsT;Iu;Oe;aa:;Bf;Qh;Bn;Ac;ab:;Nn;Aq;Ap;ac:;Ao;ad:;Od;Aw;Aq;Ap;ae:;Ao;Cx

TEXT ·Fn112(SB), $96-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Ge;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;ADDL	$6, DI;Ahv;Ur;Kr;LEAL	14(BX), DI;Asp;CMPL	R9, $3;AcD;AbC;LEAL	17(BX), R9;Wn;MOVBLZX	(R9)(R8*1), R10;Dp;Db;LEAL	12(CX), R10;Up;Ff;Bh;Bf;Cf;Gm;JLS	al;Ca;Fd;Ai7;Lv;Hv;Gw;St;Bu;Dy;At;Bt;Au;Ab;Ds;Ce;An;Ad;Nz;Hr;a1:;Id;Ac3;CMPL	R11, $35;Du;MOVL	$5, DX;Dr;a2:;AdP;Arr;Ob;Ahn;Ank;Fo;Cj;a3:;LEAL	1(R10), DX;An;Nz;AbZ;Na;Aif;Hn;Oe;Hr;a4:;Adj;Ahs;Cd;Jv;Aas;Aa;Ag;Ae;Af;An;It;Nz;Oc;Hr;AbZ;Na;Aif;Cb;Ab;a5:;AyD;Jf;ANDL	$3, SI;Ayo;Ayh;Cp;Abi;Eq;Ii;Fe;AcE;Ih;Cr;MOVQ	(SI)(R8*1), R13;MOVQ	8(SI)(R8*1), SI;Fg;AaU;Px;Mo;Dy;Ar;Cq;At;Lz;Au;Ab;Ay;Hb;Ib;Gu;AkA;Ez;Kb;MOVWLZX	R10, R11;CMPL	R11, $6;Pp;Dw;a6:;Kb;a7:;MOVWLZX	R10, DI;CMPL	DI, $5;On;Jp;Bc;Oe;Dx;a8:;LEAL	6(R10), DI;An;AiP;Hn;Zx;Nz;Oe;Hr;a9:;LEAL	-9(R11), R10;CMPL	R10, $23;Nu;aa:;Bf;Bc;Bn;Ac;ab:;AnN;Dy;Awx;Vn;SHLL	CX, R11;TESTL	$8388627, R11;Hz;Jp;Bc;Dx;ac:;MOVB	$0, (R8)(DI*1);Aes;MOVW	DX, (R8)(DI*1);MOVBLZX	(R8)(R9*1), DI;Cl;Ol;Jp;Gp;ad:;Aep;No;Di;Bh;Bf;Cf;Dt;Sp;Ca;Dg;AbV;Ep;Hv;Fe;Mb;Dc;At;Ct;Au;Bq;Qm;ae:;Co;af:;AdS;Bn;Ac;ag:;Fr;Aw;Aq;Ap;ah:;Ao;ai:;Jd;Aq;Ap;aj:;Ao;ak:;Ek;Aw;Aq;Ap;al:;Ao;Cx

TEXT ·Fn113(SB), $88-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Ge;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;ADDL	$12, DI;Ahv;Ur;Ed;Lo;LEAL	13(BX), R9;MOVBLZX	(R9)(R8*1), R9;As8;Og;Fh;LEAL	17(BX), DI;Afj;Asp;Dd;Db;Arp;Jt;Ff;Bh;Bf;Cf;Gm;Yg;Ca;Fd;AnZ;Lv;Hv;Gc;Su;Bu;Dy;At;Bt;Au;Ab;Ds;Ce;An;Ad;Iu;a1:;Fp;AjA;Ac6;CMPL	R10, $61;Fx;LEAL	15(BX), R10;Ne;Aew;Adn;Da;a2:;Ar;Cj;a3:;Ar;a4:;Bf;Fc;Bn;Ac;a5:;An;Iu;Lu;Gr;Lk;Hn;Gv;Ad;a6:;Bh;Cc;Vd;Ab1;Aw;Aa;Ag;Ae;Af;An;Ad;Iu;Ua;Lu;Gr;Lk;Bx;Ab;a7:;MOVBLZX	(R8)(R10*1), R12;Uz;ANDL	$3, R12;MOVB	R12B, (R8)(R10*1);Agu;Ff;Bh;Bf;Cf;Gm;AcG;Ca;Fd;Ai8;Lv;Ho;Xu;Yl;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Hl;Ib;Dn;CMPL	R8, $61;Em;An;Iu;Lu;Iz;Hn;Gv;Ad;a8:;Arr;Nf;Ahn;AbF;Er;a9:;Bu;Dy;Ar;At;Bt;Au;Ab;Ds;Ce;Lu;Tj;An;Iu;Mf;Vx;aa:;Ahs;Cd;JGE	ab;Ab1;Aiy;Aa;Ag;Ae;Af;An;Iu;Ua;Lu;Vv;Mf;Vx;Cb;Ab;ab:;Tu;Api;AaN;JGT	ac;Avk;ADDL	$-9, SI;Vc;AaN;Le;Hy;ac:;Ap1;JLE	aj;Ap2;Acz;Avk;ad:;CMPL	R13, $32;Aba;ae:;AyD;CMPL	R13, $9;Rj;Kn;Yh;af:;Jf;ANDL	$3, SI;ag:;Ayo;Ayh;Cp;Abi;Eq;Ii;Fe;JLS	an;Ih;Cr;AvX;Kh;Fg;Rc;Lb;Aa7;ah:;LEAL	4(CX), SI;MOVW	$12, (R8)(SI*1);MOVBLZX	(R8)(DI*1), SI;Eb;JEQ	ai;Cy;Gv;Cj;ai:;LEAL	12(CX), SI;Hg;Cp;Ahq;Gk;Kg;Kq;JLS	al;Jo;Cr;Ql;Lw;Qt;Pn;St;Bu;Dy;At;Bt;Au;Co;Bn;Ac;aj:;Ar;Gv;Cj;ak:;Fr;Aq;Ap;al:;Ao;am:;Ek;Aq;Ap;an:;Ao;ao:;Od;Aw;Aq;Ap;ap:;Ao;aq:;Ev;Aw;Aq;Ap;ar:;Ao;Cx

TEXT ·Fn118(SB), $64-20
Ai;Ah;Ak;As;Bz;AcO;Yw;Ie;AcU;LEAL	13(BX), SI;Yw;LEAL	1(CX), R8;AcU;LEAL	14(BX), SI;Yw;LEAL	2(CX), R8;AcU;LEAL	15(BX), SI;Yw;LEAL	3(CX), R8;AcU;Aeq;Yw;Aet;AcU;Ic;My;Eb;Ew;Yt;Ame;LEAL	5(CX), BX;CMPL	SI, $254;MOVL	$254, DI;CMOVLCS	SI, DI;Agf;Wh;Ft;Aa;Aj;Am;Bb;Hp;Vw;ADDL	$5, AX;Av;Ac;a0:;MOVL	$5, AX;Av;Ac

TEXT ·Fn119(SB), $152-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Oo;Zb;Ow;MOVQ	$0, (SI)(R9*1);LEAL	16(BX), R10;MOVB	$0, (SI)(R10*1);Cl;Mv;AbB;Ast;MOVB	R11B, (SI)(R8*1);LEAL	1(CX), R8;AcV;LEAL	13(BX), R11;Aso;LEAL	2(CX), R8;AcV;LEAL	14(BX), R11;Aso;LEAL	3(CX), R8;AcV;Arr;Aso;Aet;AcV;MOVB	R8B, (SI)(R10*1);ADDL	$-5, DI;Mv;AwS;Lp;SHRL	$2, R8;Adu;Cz;Im;Afj;Sy;AuL;LEAL	-1(R8), R11;Ml;SHRL	$1, R11;ORL	R12, R11;Ml;SHRL	$2, R11;AjN;Wk;SHRL	$4, R12;AjN;Wk;SHRL	$8, R12;AjN;Wk;AjW;ORL	R12, R11;Je;Afm;Ml;Agg;AzB;Ei;Dq;Se;Fk;AiK;Aaa;LEAL	-8(R13), R15;Eg;MOVQ	(SI)(R15*1), R15;MOVQ	R15, 88(SP);MOVLQSX	R15, R8;Ug;Vo;SHLL	CX, R9;MOVLQSX	R9, R8;Af2;MOVLQSX	R11, CX;ADDQ	R8, CX;Ahc;SHRQ	$5, R15;MOVQ	R15, 112(SP);MOVLQSX	R15, R15;ADDQ	R8, R15;MOVQ	R15, 104(SP);Apn;SUBL	R9, R13;AuZ;AgD;AhA;CMOVLCS	R10, DI;Og;Kf;CMOVLHI	DI, R9;Akw;CMOVLCS	R15, R10;CMPL	R10, $32768;So;App;Ao8;Xv;ADDL	$65539, R9;Agj;Sm;Cs;Yu;Yv;Ck;Tb;Tf;AaJ;AaG;Ab3;AaE;Aax;Cs;Pi;Gs;Nw;Sd;Xn;Uo;Ui;Um;Sb;Fj;Vo;Uj;CMPL	R9, R15;Em;Ci;a1:;Sm;Ck;Tb;Tf;Xn;Uo;Ui;Dd;Fh;Pi;Ci;a2:;Xv;Um;Sb;Ck;Pi;Fj;Nw;Sd;Zz;Tb;Tf;Xn;Uo;Ui;Um;Sb;Fj;Vo;Uj;Aek;Em;a3:;Az;Al;Ey;Aom;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Ef;Wt;An6;Jt;Af2;Aam;Abr;Mt;Acj;Dd;Ol;AoM;Lq;Ij;AmG;Gp;a4:;Pj;Pz;Bc;Dm;a5:;MOVLQSX	R13, R9;Jt;In;a6:;Lh;Ea;Mj;Aa;Aj;Nq;Bl;Bq;Do;Hj;Jq;Dm;a7:;Lh;Ea;AiM;Aa;Aj;Xq;Ab;Ay;Dn;Be;Bc;Dm;a8:;Sy;AtH;a9:;AoM;Aow;ADDL	$5, CX;Aa;Aj;Am;Bb;Hp;Ajd;At6;An9;MOVL	SI, (R8)(DX*1);Ab;AdL;aa:;Al;Ac;ab:;Gf;Acd;Abt;AbM;Abv;Afb;An;Iu;Jc;Iw;Ab;Dr;ac:;Sw;Ck;MOVQ	88(SP), R10;Akg;Ch;Ao6;Axg;BaK;Wm;Bg;Ba;Dm;ad:;Lg;Kl;Bi;Ae3;AvY;Nl;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;Add;Nc;AfA;In;ae:;Dj;Cd;JGE	af;Nf;Bi;Aa;Ag;Ae;Af;Ba;Ajf;AfA;Jk;Abr;Mf;AmG;Cb;af:;Sv;Eh;Ahw;Vh;Eg;Vk;Je;AaS;JHI	ae;Fs

TEXT ·Fn12(SB), $64-20
Ai;Ah;Ak;As;Bj;Ay;Qs;Hw;Cm;a0:;Uy;a1:;Az;Bk;Jg;Wg;Bg;Aa;Ag;Ae;Af;An;Ad;Ru;Tk;Be;Ab;a2:;Ik;De;LEAL	(DI)(BX*1), R8;By;Asz;Cz;Ld;Cj;a3:;Ix;a4:;Al;Qh;Av;Ac

TEXT ·Fn120(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Yt;Qb;Cz;Bs;Sw;Ck;MOVQ	(R9)(SI*1), DI;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a1:;Dh;Du;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a2:;Al;Ac

TEXT ·Fn121(SB), $0-12
Ai;Ah;MOVL	$7197640, AX;Fn;Ac

TEXT ·Fn123(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn126(SB), $104-20
Ai;Ah;Ak;As;Bz;Aar;ArK;AeC;Ie;AkU;AkQ;Aji;AcU;MOVL	(R9)(DX*1), SI;CMPL	SI, $255;MOVL	$255, DI;CMOVLCS	SI, DI;Afj;MOVB	DIB, (DX)(R10*1);Eb;Ew;Cl;Ew;Df;Eo;AwA;AcO;Vs;LEAL	2(CX), BX;Ft;Aa;Aj;Am;Bb;Hp;Ab;An;Wz;Ad;Iu;AfH;a0:;Abe;Atn;Xs;Mu;AdA;Fi;Aas;ADDL	DI, CX;Air;Km;MOVL	$2, R10;Cj;a1:;LEAL	2(DI), CX;a2:;Af0;Fc;Av;Ac;a3:;ADDL	$2, R9;Re;Awr;a4:;LEAQ	-1(R11), BX;Cd;Jv;Mh;Tx;Aa;Ag;Ae;Af;Zk;Wz;Wc;Iu;Oc;Ll;Kb;Cb;Ab;a5:;Ati;LEAL	(R9)(R11*1), R11;LEAL	2(R11), R11;Ch;Bbq;LEAL	(R9)(CX*1), R12;LEAL	2(R12), R12;Dz;MOVW	R11, (DX)(R12*1);AtG;Ut;Yf;LEAL	(R9)(DI*1), R11;LEAL	2(R11), R11;CMPL	R11, $1022;Pp;a6:;LEAL	(R9)(DI*1), CX;Md;Awr;Bp

TEXT ·Fn128(SB), $80-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Abh;Ea;MOVL	$28, BX;Aa;Aj;Nq;Bl;Bq;Hj;Bm;Bs;Auc;Qo;AfX;Kn;Cj;a1:;Bc;a2:;Zt;Ks;Aov;Iw;Hw;Cu;Ec;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn127(SB);Vw;Fn;Ac;a3:;LEAL	(SI)(AX*1), R8;By;Ask;Jf;a4:;Dj;Cd;Jv;Adz;Cu;Aa;Ag;Ae;Af;Bq;AbY;Zh;Cb;Aic;a5:;CMPL	SI, $28;Ed;Bp

TEXT ·Fn129(SB), $64-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Fi;Zd;Dd;Bs;MOVQ	R8, 48(SP);LEAL	-8(R9), R8;By;MOVQ	(R8)(SI*1), DI;Fz;Fa;Hc;Az;Al;SUBL	SI, R9;Ig;Dl;Hd;Gt;Me;Kd;Aa;Aj;Am;Bb;Et;Ab;Ay;Ad;Ahk;Ga;AhF;Wv;Ai4;Ajy;a1:;Oo;Qa;Cz;Du;Sw;Ck;An4;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a2:;Dh;De;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a3:;Al;Ac

TEXT ·Fn13(SB), $64-20
Ai;Ah;Ak;As;Bj;Akr;Ew;Eu;Df;Eo;Ay;Qs;Hw;Ci;a0:;Ar;a1:;Al;Fc;Av;Ac;a2:;Uy;a3:;Az;Bk;AaZ;Wg;Bg;Aa;Ag;Ae;Af;An;Ad;Ru;Tk;Be;Ab;a4:;LEAL	(DI)(BX*1), R8;By;AcV;LEAL	(DI)(CX*1), R9;Ck;Alz;Sk;Ez;Cz;Em;CMPL	DI, $-1;Fh;Ar;Cm;a5:;Ar;Cm;a6:;CMPL	DI, $-1;Ew;Sk;Cy;Ahz;CMOVLHI	BX, CX;Cm

TEXT ·Fn130(SB), $0-12
Ai;Ah;MOVL	$7629280, AX;Fn;Ac

TEXT ·Fn132(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn134(SB), $64-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Abh;Ea;Py;Aa;Aj;Nq;Bl;Bq;Hj;Bm;Bs;Aua;Qo;Aaq;Kn;Cj;a1:;Bc;a2:;Aao;Fn;Ac;a3:;AgZ;Br;AcS;Jf;a4:;Dj;Cd;Jv;AbO;Cu;Aa;Ag;Ae;Af;Bq;Wv;Abo;Cb;At0;a5:;Xt;Ed;Bp

TEXT ·Fn135(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Dh;Bs;Ay;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a1:;Al;Ac

TEXT ·Fn136(SB), $0-20
Ai;Ah;Ak;As;Bz;Dv;Asq;Bv;MOVB	BL, (DX)(CX*1);Co;Av;Ac

TEXT ·Fn137(SB), $0-20
Ai;Ah;Ak;As;Bo;Ni;Kc;MOVB	$0, (AX)(DX*1);Ur;Ld;Bv;Ayp;Asn;a0:;Ac

TEXT ·Fn139(SB), $88-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xd;Ak0;Ja;Sy;Ne;Ar;Bp;a1:;Bu;Cu;Ad;Ar;At;Bt;Au;Ab;Ej;Ce;Ad;Gj;Es;Gr;Cy;a2:;Ox;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;Is;Ad;Hb;Gj;Es;Gr;Bx;Ab;a3:;Ac0;CMPL	R11, $34;Em;CMPL	R11, $92;Em;Ko;Di;Bh;Bf;Cf;Dt;Rg;Ca;Dg;Baj;Ep;AdV;AaT;Ji;Dc;At;Ct;Au;Bq;Qm;Bm;Fl;Awb;Ku;No;Di;Bh;AdS;MOVQ	48(CX), SI;Dt;Pu;MOVQ	40(CX), SI;Dg;AvH;Ep;Fg;Uv;Bs;Dr;a4:;Bc;Da;a5:;Yq;MOVW	$0, (DI)(R8*1);Oo;No;Di;Bh;Bf;Cf;Dt;On;Ca;Dg;AbV;Ep;Hv;Fe;Hq;Dc;At;Ct;Au;Bq;Qm;Vw;a6:;AdS;Av;Ac;a7:;Fr;Aw;Aq;Ap;a8:;Ao;a9:;Aq;Ap;aa:;Ao;ab:;Nn;Aw;Aq;Ap;ac:;Ao;Cx

TEXT ·Fn14(SB), $80-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Af5;Hf;Cm;a0:;INCL	R8;a1:;Az;Bk;Jg;Qj;Bg;Aa;Ag;Ae;Af;An;Ad;Rv;Bd;Hh;Be;Ab;a2:;Acl;De;LEAL	(R8)(CX*1), R9;Ck;AsB;Dd;Ld;Cj;a3:;Lp;a4:;Acl;CMOVLCS	DI, R8;Cz;Dq;Any;Km;a5:;Az;Bk;Yb;Lq;Bg;Aa;Ag;Ae;Af;An;Ad;Rv;Bd;Ku;Jk;Be;Ab;a6:;Ax6;Cs;Asx;LEAL	(R9)(BX*1), R11;Ch;Ayk;Nr;AkD;Aa1;a7:;LEAL	(R8)(BX*1), CX;AbA;SUBL	R8, DI;Dy;Dr;a8:;Ie;AcT;Sl;Po;a9:;Az;Bk;AcB;Tr;Am5;Bg;Aa;Ag;Ae;Af;Rl;MOVL	40(SP), BX;Rv;Tm;Be;Ab;aa:;Cl;Fx;Al;Rn;Bn;Ac

TEXT ·Fn140(SB), $80-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;Xc;Vq;Kf;ANDL	$-2, R9;CMPL	R9, $98;Db;Alm;Ko;Di;Bh;Bf;Cf;Dt;Rh;Ca;Dg;AnW;Ep;Ho;Gc;Io;Bu;Dy;Ar;At;Bt;Au;Ab;Ej;Ce;Hk;Vq;An;Ad;Kf;a1:;CMPL	R10, $114;Fh;Alm;Ko;Di;Bh;Bf;Cf;Dt;Pv;Ca;Dg;Mm;Ep;Ho;Gw;Hz;Lq;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Dn;Ar;Cj;a2:;Bf;Bc;Av;Ac;a3:;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Dn;Vu;Po;a4:;Ts;Dj;Cd;Jv;Af5;Aa;Ag;Ae;Af;Vu;Rv;Cb;Ab;a5:;Ha;Ac7;AkA;Ez;Oq;Hg;Cp;Tc;Kj;Nk;Gc;Nu;Nj;Cr;AbW;Qq;Fg;Rc;De;Er;a6:;CMPL	R8, $34;Dq;Gv;Bp;a7:;Lj;Xl;Cp;Ahq;Gk;Kg;Kq;Pt;Jo;Cr;Ql;Lw;Fg;Pn;Fx;Bu;Gg;Ar;At;Bt;Au;Ee;Ky;Mq;Aaj;Agn;MOVW	$2, (DI)(R9*1);Kx;Ck;Vv;MOVB	R10B, (DI)(R9*1);AwM;Co;Av;Ac;a8:;Fr;Aq;Ap;a9:;Ao;aa:;Ek;Aq;Ap;ab:;Ao;ac:;Ek;Aw;Aq;Ap;ad:;Ao;ae:;Ev;Aw;Aq;Ap;af:;Ao;Cx

TEXT ·Fn141(SB), $104-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;LEAL	24(CX), R8;No;Di;Bh;Bf;Cf;Dt;JLS	ao;Ca;Dg;AnW;Ep;AdV;Gc;Abb;Qj;Bu;Dy;At;Bt;Au;Bq;Hj;Bm;Db;Do;Ci;a1:;Aao;Bc;Av;Ac;a2:;Awb;Aw;Dl;a3:;Dj;Cd;AaZ;Aat;Cu;Aa;Ag;Ae;Af;Bq;Ph;Cb;a4:;Qk;Lp;Amm;CMPL	R9, $34;Em;Asa;Hg;Cp;Abi;AoD;Awh;Fe;AcF;Awe;Cr;AvW;Kh;Fg;Uv;Vg;Bu;Cu;Gx;Ar;At;Bt;Au;Ab;Ay;Lr;Gf;Ey;Dm;a5:;LEAL	12(DI), R9;Si;Cp;Tc;MOVQ	R9, 168(CX);MOVQ	48(CX), R9;Gc;JLS	ak;MOVQ	40(CX), R9;Cr;MOVQ	(SI)(R9*1), AX;Qq;Qt;Uv;Aba;Ab1;Bu;Cu;Gx;At;Bt;Au;Ab;Fv;Gg;Ahl;ADDQ	SI, CX;MOVLQSX	(CX), CX;Rd;Kg;CMPQ	DI, CX;Pw;Jo;SHLQ	$4, CX;MOVQ	(CX)(DI*1), R8;MOVQ	8(CX)(DI*1), DX;Aav;AgQ;Ss;MOVL	SI, 56(SP);Bu;Ar;At;Bt;Au;Ab;Ay;Hb;Ib;Dn;AkA;Fk;Gf;Ar;Er;a6:;Gf;Ht;AjA;Ar;Dk;a7:;Gf;Kk;Gs;Lu;a8:;Ox;Dj;Cd;JGE	a9;Aau;Aa;Ag;Ae;Af;Is;Ub;Hb;Gf;Lu;Cb;Ab;a9:;AyJ;Akt;AaY;Gr;AaI;Cp;Als;Af0;Aoi;AaT;Aa5;Aog;Cr;An3;Awo;Fg;Aem;Rj;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Hb;Ib;Gu;Kb;Re;AkA;Dq;Gf;Gs;Kk;aa:;Pc;AyG;Ik;Nt;ab:;Iu;Xl;Cp;Tc;Kj;Nk;Gc;Vf;Nj;Cr;AbW;Qq;Qu;Rc;Le;Dc;Gg;At;Ct;Au;Bq;Qm;Bm;Du;Aw;Cm;ac:;An;Xk;MOVW	$3, (SI)(CX*1);Rx;Co;Av;Ac;ad:;Ek;Aq;Ap;ae:;Ao;af:;Od;Aq;Ap;ag:;Ao;ah:;Fr;Ey;Aq;Ap;ai:;Ao;aj:;Aq;Ap;ak:;Ao;al:;Aq;Ap;am:;Ao;an:;Ev;Aw;Aq;Ap;ao:;Ao;Cx

TEXT ·Fn143(SB), $0-20
Ai;Ah;Ak;AnL;CMPQ	CX, $17;JHI	ai;LEAQ ·Fn143_jt9(SB), AX;JMP (AX)(CX*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x223EB1AB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDC14E54;JMP a0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22471A94;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDB8E56B;JMP a1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2243FDA5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDBC025A;JMP a2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2243F373;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDBC0C8C;JMP a3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x224D4374;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDB2BC8B;JMP a4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x224D3942;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDB2C6BD;JMP a5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x224A29EB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDB5D614;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22526A0C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAD95F3;JMP a7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x225266A6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAD9959;JMP a8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22502A03;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAFD5FC;JMP a9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22503B01;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAFC4FE;JMP aa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2258A3EA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDA75C15;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x225586FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAA7904;JMP ac;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2255912D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDAA6ED2;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x306DD309;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF922CF6;JMP ae;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x306DDD3B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF9222C4;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3070EC92;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF8F136D;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x307402B5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF8BFD4A;JMP ah;a0:;MOVL	$6162044, AX;Av;Ac;a1:;MOVL	$7629280, AX;Av;Ac;a2:;MOVL	$7197640, AX;Av;Ac;a3:;MOVL	$6374552, AX;Av;Ac;a4:;MOVL	$23511332, AX;Av;Ac;a5:;MOVL	$22107280, AX;Av;Ac;a6:;MOVL	$6753540, AX;Av;Ac;a7:;MOVL	$24888804, AX;Av;Ac;a8:;MOVL	$22091968, AX;Av;Ac;a9:;MOVL	$8712112, AX;Av;Ac;aa:;MOVL	$1048576, AX;Av;Ac;ab:;MOVL	$6101940, AX;Av;Ac;ac:;MOVL	$6360960, AX;Av;Ac;ad:;MOVL	$2268400, AX;Av;Ac;ae:;MOVL	$2816324, AX;Av;Ac;af:;MOVL	$6964872, AX;Av;Ac;ag:;MOVL	$6756276, AX;Av;Ac;ah:;MOVL	$6150920, AX;Fw;ai:;Bc;aj:;Av;Ac

TEXT ·Fn144(SB), $48-20
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Az;Al;Ad4;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Of;AcY;Bc;Bp;a1:;Abf;Ad;Dv;AjT;AjP;AfP;Xj;a2:;Ry;Av;Ac

TEXT ·Fn145(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Dh;Bs;Ay;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a1:;Al;Ac

TEXT ·Fn146(SB), $56-20
Ai;Ah;Ak;Mp;Ly;Ax;Lx;Aa;Ag;Ae;Af;Jp;Ab;a0:;Oi;Ea;Aa;CALL ·Fn237(SB);MOVLQSX 8(SP), AX;Aub;Bq;AkG;Iw;Cu;Aa;Aj;ApL;Ab;Fv;AmB;LEAL	1184(BX), DX;Ce;MOVL	$0, (CX)(DX*1);Jb;Cl;Bs;Lp;MOVL	(CX)(R8*1), R8;ADDL	$-16, R8;CMPL	R8, $-3;Sn;Ar;Bp;a1:;MOVL	DI, (CX)(DX*1);Cy;a2:;Bw;Ed;Ash;Ea;Aa;Aj;CALL Fn242(SB);Bq;Qm;Cu;Ms;a3:;Bf;Rn;Av;Ac

TEXT ·Fn147(SB), $48-12
Ai;Ah;Ak;Mp;Ly;Ax;Eu;Df;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Oi;Ea;Aa;Aj;CALL Fn242(SB);Ac

TEXT ·Fn148(SB), $72-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Eo;Ge;AbR;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;Ds;Zj;Tx;LEAL	-48(R9), R10;Qi;LEAL	-20(R9), R10;MOVL	$92, (R8)(R10*1);Yp;AnR;LEAL	-32(R9), R10;AnR;LEAL	-4(R9), R10;MOVL	SI, (R8)(R10*1);LEAL	-8(R9), SI;MOVL	DI, (R8)(SI*1);LEAL	-24(R9), SI;Arb;MOVL	R10, (R8)(SI*1);MOVQ	(R8)(SI*1), SI;LEAL	-40(R9), R10;MOVQ	SI, (R8)(R10*1);Az;Al;LEAL	-40(R9), DI;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p5·Fn249(SB);Fu;Ba;Gi;Ku;MOVL	R8, 64(DX);Bm;Db;MOVL	AX, 60(SP);Ash;MOVQ	CX, 168(DX);Bi;Ad;Aa;Aj;ApL;Bq;Qm;MOVL	60(SP), AX;Jq;a1:;Kl;Bn;Ac

TEXT ·Fn149(SB), $48-12
Ai;Ah;Ak;Mp;Ly;Ax;Eu;Df;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Oi;Ea;Aa;Aj;CALL ·Fn345(SB);Ac

TEXT ·Fn15(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Akr;Ew;Eu;Df;Eo;Ge;Ay;Qs;Hf;Bp;a0:;Al;Bc;Bn;Ac;a1:;INCL	R8;a2:;Az;Bk;Jh;Anx;Bg;Aa;Ag;Ae;Af;An;Ad;Ru;Bd;Aia;Be;Ab;a3:;AqM;Ck;Alz;LEAL	(R8)(CX*1), R10;Cs;Ass;Aeh;Fm;Dd;Ef;Acl;Aa0;Ar;Da;a4:;Ar;Da;a5:;Acl;Rf;Aeh;Cy;Ahz;CMOVLHI	BX, CX;a6:;Al;Fc;Bn;Ac

TEXT ·Fn151(SB), $88-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;Wu;Os;AbK;LEAL	-16(R8), R10;Qi;LEAL	-4(R8), R10;AuK;AhD;Az;Al;Apd;Aa;Aj;Am;Bb;If;Ws;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p9·Fn277(SB);AdC;Ba;Aof;Av8;Ae6;Azx;MOVL	l3+20(FP), R12;Apm;AzU;Adf;MOVL	R9, 64(DX);Aoy;Bn;Ac

TEXT ·Fn152(SB), $48-12
Ai;Ah;Ak;Mp;Ly;Ax;Eu;Df;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Oi;Ea;Aa;Aj;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn282(SB);Ac

TEXT ·Fn153(SB), $0-20
Ai;Ah;Ak;Arj;Ace;AcZ;Av;Ac

TEXT ·Fn154(SB), $0-20
Ai;Ah;Ak;Aru;Ace;AcZ;Av;Ac

TEXT ·Fn155(SB), $0-20
Ai;Ah;Ak;Ahg;Ace;AcZ;Av;Ac

TEXT ·Fn156(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;AcO;Fb;Aga;AkL;By;Kt;AkK;Md;Bv;Gq;Oz;Afg;Ex;Gq;AgX;Bn;Ac

TEXT ·Fn157(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;Ak4;Fb;Aga;AkL;By;Kt;AkK;Md;Bv;Gq;Oz;Afg;ArI;Gq;AgX;Bn;Ac

TEXT ·Fn158(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;LEAL	96(BX), SI;AgS;Agp;Aex;Ad3;Gq;Br;Fb;Aff;Bw;Ew;LEAL	84(BX), CX;Gq;LEAL	(CX)(SI*8), AX;Cm;a0:;Bc;a1:;Bn;Ac

TEXT ·Fn159(SB), $0-20
Ai;Ah;Ak;As;Bz;ADDL	$96, BX;AgS;ADDL	(DX)(BX*1), CX;Ad5;MOVL	(DX)(CX*1), AX;Av;Ac

TEXT ·Fn16(SB), $72-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Bd;Be;Ab;a0:;Az;Al;Dy;Ec;Aa;Aj;Am;CALL ·Fn12(SB);Bl;Ba;Cv;AoN;Gh;Bd;Agz;CMOVLHI	DI, AX;Bm;Db;Kx;Cj;a1:;Zt;Ar;Rs;Kx;a2:;Dj;Cd;Jh;Ts;Bi;Aa;Ag;Ae;Af;Vu;Ba;Lt;Bd;Rs;Kx;Cb;Vw;a3:;Yo;Cs;Asx;LEAL	(CX)(R9*1), R11;Ch;Ayk;Po;CMPL	AX, CX;Yd;a4:;SUBL	AX, DI;LEAL	(AX)(R9*1), CX;Da;a5:;Ie;AcT;Sl;Po;a6:;Dj;Cd;Vd;AbA;Wg;Bi;Aa;Ag;Ae;Af;Ah6;Ba;Lt;Tk;Kx;Cb;a7:;Cl;Fm;AdN;Wo;Bn;Ac

TEXT ·Fn160(SB), $344-36
Ai;Ah;Ak;As;Bo;Jm;AdD;Avx;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;AdB;Be;Ab;a0:;Tz;MOVL	64(AX), R11;MOVL	R11, 96(SP);LEAL	-112(R11), R12;MOVL	R12, 88(SP);MOVL	R12, 64(AX);MOVQ	·_consts+96(SB), R13;Ay6;Se;Db;Lh;Ea;Aa;CALL ·Fn299(SB);MOVLQSX 8(SP), AX;Bq;MOVQ	32(CX), R10;MOVQ	·_consts+96(SB), DX;Hj;MOVL	AX, (R10)(DX*1);An;Fq;Bd;Rt;AdB;AmT;AmQ;AmV;Jc;Ab;Ad;a1:;ADDL	$76, R13;MOVL	R8, (R10)(R13*1);MOVQ	·_consts+96(SB), R8;MOVL	(R10)(R8*1), R8;Eb;AsI;CMOVLNE	SI, R13;CMPL	DI, R13;Yd;LEAL	112(R8), SI;MOVL	R13, (R10)(SI*1);LEAL	108(R8), SI;MOVL	DI, (R10)(SI*1);a2:;Bbg;Ix;Ay3;Aza;AaK;Pp;Ag5;LEAL	8(DI), R13;Un;MOVL	(R8)(R10*1), R8;MOVL	(R13)(R10*1), R13;MOVL	(DI)(R10*1), DI;Cj;a3:;LEAL	5(CX), R15;MOVBLZX	(R15)(R10*1), R13;LEAL	4(CX), R15;LEAL	6(CX), DI;MOVBLZX	(R15)(R10*1), R8;MOVBLZX	(DI)(R10*1), DI;Apy;a4:;Wp;LEAL	-24(R11), R9;LEAL	-4(R11), R12;AzI;Aq9;AzI;LEAL	-12(R11), R15;AsQ;LEAL	-16(R11), R15;MOVL	R8, (R10)(R15*1);LEAL	-20(R11), R8;MOVL	R13, (R10)(R8*1);Rp;MOVL	DI, (R10)(R8*1);MOVQ	(R10)(R12*1), DI;LEAL	-48(R11), R8;BaH;MOVQ	(R10)(R15*1), DI;LEAL	-56(R11), R9;MOVQ	DI, (R10)(R9*1);LEAL	-24(R11), DI;Bal;LEAL	-64(R11), R12;MOVQ	DI, (R10)(R12*1);LEAL	-64(R11), DI;AmF;MOVL	CX, 92(SP);LEAL	-32(CX), R11;AuP;LEAL	48(SI), R11;AlH;LEAL	40(SI), R11;AlH;LEAL	28(SI), R11;AlH;Ban;LEAL	-8(CX), R11;MOVQ	R8, (R10)(R11*1);MOVQ	(R10)(R9*1), R8;AqW;MOVQ	R8, (R10)(R9*1);Br;Bal;AqY;BaH;Az;Al;LEAL	4(SI), BX;ADDL	$-24, CX;Aa;Aj;Am;CALL Fn302(SB);Ab;Bz;Ou;LEAL	56(SI), DI;Fy;Dn;Cl;Im;MOVQ	DX, 280(SP);MOVL	DI, 184(SP);LEAL	52(SI), R8;Kt;Acd;Ec;Da;a5:;ADDL	$12, R8;a6:;Dj;Cd;Vd;Auo;MOVL	R8, 180(SP);Aa;Ag;Ae;Af;MOVL	184(SP), CX;MOVQ	280(SP), DX;Ou;MOVL	124(SP), DI;MOVL	180(SP), R8;Cb;Ab;a7:;Ht;AyM;Sl;Fm;Ix;a8:;LEAL	164(SI), R8;MOVB	$1, (DX)(R8*1);LEAL	80(SI), R8;MOVL	DI, (DX)(R8*1);LEAL	140(SI), R8;MOVQ	$0, (DX)(R8*1);LEAL	165(SI), R8;MOVW	$0, (DX)(R8*1);LEAL	84(SI), R8;MOVL	$0, (DX)(R8*1);LEAL	167(SI), R8;Ask;Rr;Kx;MOVL	R9, (DX)(R8*1);LEAL	148(SI), R8;MOVQ	$0, (DX)(R8*1);ADDL	$156, SI;AvA;At8;Nh;MOVQ	·_consts+104(SB), SI;AhC;Bbg;Abl;MOVL	DI, 84(SP);LEAL	40(DI), SI;MOVL	SI, 220(SP);Ac8;Hi;LEAL	-36(R9), R10;Mh;Cz;Kr;Ks;Al;Gx;Ar;Aa;Aj;Am;ApH;Bl;Ba;Cv;Gh;Bm;En;Bi;Hi;Ar;Cq;JMP	aq;a9:;Bi;We;Hi;Kb;Cq;Qc;aa:;LEAL	48(DI), R8;MOVL	R8, 216(SP);Ati;LEAL	36(DI), R12;MOVL	R12, 176(SP);Ei;Ji;Xi;Cy;Fw;ab:;Abh;Ea;Gx;Aa;Aj;CALL ·Fn309(SB);Ab;Fv;MOVL	216(SP), DX;Abk;Dn;Eb;Hz;Qc;We;Hi;Kb;Amx;Jq;Xi;Cy;Fw;ac:;Qc;Ah0;Xs;JCC	ad;We;Hi;Kb;Amx;Jq;Xi;Ar;Fw;ad:;MOVQ	CX, 328(SP);MOVL	R8, 120(SP);MOVL	176(SP), R9;Kf;AeO;AuH;ArO;Qx;AeH;Dx;ae:;ADDL	$24, R11;Adp;AbI;Aus;af:;Dj;Cd;JGE	ag;MOVL	R13, 164(SP);MOVL	R12, 172(SP);MOVL	R11, 168(SP);Aa;Ag;Ae;Af;MOVQ	328(SP), CX;MOVL	216(SP), DX;Qc;Amr;MOVL	176(SP), R9;AtU;MOVL	168(SP), R11;MOVL	172(SP), R12;MOVL	164(SP), R13;Cb;Ab;ag:;Ani;Al9;AxS;AxG;AcP;Br;AlW;AaM;Sp;Afo;Jw;ah:;Afo;AbG;ai:;LEAL	1(DI), R12;CMPL	R8, R12;Io;We;Hi;Kb;Amx;Jq;Ar;aj:;Wk;LEAL	(R13)(R13*2), R15;SHLL	$3, R15;ADDL	(DX)(R11*1), R15;Ans;MOVL	(DX)(R11*1), R8;CMPL	R8, $-1;St;LEAL	140(DI), R8;MOVL	(DX)(R8*1), R12;AzX;AkR;MOVL	R11, (DX)(R8*1);MOVL	R12, R8;Amx;ak:;Wj;MOVL	R8, (DX)(R11*1);LEAL	16(R15), R8;MOVWLZX	(DX)(R8*1), R8;LEAL	-32(R9), R11;MOVW	R8, (DX)(R11*1);LEAL	4(R15), R8;Al2;LEAL	56(DI), R11;Ac2;Aei;JLS	al;LEAL	80(DI), R11;INCL	(DX)(R11*1);LEAL	52(DI), R11;AgY;SHLL	$2, R8;ADDL	(DX)(R11*1), R8;LEAL	4(R8), R11;By;MOVL	(DX)(R11*1), R10;AyL;Al2;Wj;Aa7;al:;LEAL	68(DI), R11;LEAL	64(DI), R8;Ac2;Al2;am:;LEAL	-30(R9), R10;MOVW	R11, (DX)(R10*1);LEAL	-28(R9), R10;MOVL	R8, (DX)(R10*1);Bw;JEQ	ao;NOTL	R13;ADDL	(DX)(SI*1), R13;LEAL	(R13)(R13*2), DI;Ao5;Cl;JEQ	an;MOVQ	DX, 320(SP);MOVQ	BX, 224(SP);LEAL	24(R15), CX;Aae;Aa;Aj;Am;Bb;Hp;Ab;MOVQ	320(SP), DX;MOVQ	224(SP), BX;Qc;Hi;an:;Aqr;Yj;ao:;Ks;Al;ADDL	$52, DI;AiI;AbH;Aa;Aj;Am;Bb;CALL ·Fn310(SB);Ab;Bz;Qc;Fb;Dn;AeW;AnF;Hi;ap:;Cy;aq:;Bw;JNE	as;ar:;AjH;Nx;MOVL	l5+28(FP), SI;Cn;Afg;BaS;Nx;Hu;Rx;Fc;AiX;Ac;as:;Dj;Cd;JGE	at;MOVQ	DX, 312(SP);Aa;Ag;Ae;Af;MOVQ	312(SP), DX;Hi;Cb;Ab;at:;LEAL	-32(R9), SI;MOVL	SI, 220(SP);MOVQ	·_consts+112(SB), R8;MOVQ	·_consts+104(SB), R10;Al1;MOVQ	·_consts+120(SB), R11;AyZ;MOVWLZX	(DX)(SI*1), R13;Al2;Aco;JNE	au;Adl;MOVL	R13, 212(SP);Lg;LEAL	(R10)(R10*1), DI;Dp;AhJ;CMOVLNE	DI, CX;MOVL	CX, (DX)(R11*1);Bf;Xf;Iy;Aa;Aj;Am;Aeb;Bl;Ba;Cv;Af7;Gh;Afa;Hi;Qf;MOVL	212(SP), R13;Cq;AmW;Ab;Qc;au:;BaQ;LEAL	1(R10), R12;AzX;LEAL	(R8)(R10*4), R8;By;Az1;LEAL	-30(R9), R8;MOVL	R8, 216(SP);MOVQ	·_consts+112(SB), R10;BaQ;Ac2;MOVQ	·_consts+120(SB), R12;Ate;MOVWLZX	(DX)(R8*1), R15;Al1;Acp;JNE	av;Aaa;MOVL	R15, 212(SP);Lg;LEAL	(R11)(R11*1), DI;Ei;AhJ;CMOVLNE	DI, CX;Auj;Bf;Xf;Pa;Aa;Aj;Am;Aeb;Bl;Ba;Cv;Af7;Gh;Afa;AeW;Hi;Add;MOVL	212(SP), R15;Cq;Afd;Ab;Qc;av:;MOVQ	·_consts+104(SB), R12;LEAL	1(R11), R13;MOVL	R13, (DX)(R12*1);LEAL	(R10)(R11*4), R10;Cs;MOVL	R15, (DX)(R10*1);MOVWLZX	(DX)(R8*1), R10;Dp;JEQ	b4;LEAL	-88(R9), R10;LEAL	-28(R9), R11;MOVL	R11, 208(SP);LEAL	-72(R9), R12;MOVL	R12, 204(SP);LEAL	-80(R9), R13;MOVL	R13, 200(SP);LEAL	-88(R9), R15;MOVL	R15, 196(SP);Cs;MOVQ	R10, 272(SP);LEAL	-104(R9), CX;MOVL	CX, 192(SP);Wq;Ae8;Cn;MOVQ	SI, 264(SP);ADDL	$-96, R9;MOVL	R9, 188(SP);MOVL	$24, R8;Kn;JMP	ax;aw:;ADDL	$28, R8;Ab;Mk;MOVL	220(SP), DI;Zz;Av9;MOVL	208(SP), R11;AtY;ax:;MOVL	SI, 132(SP);MOVL	R8, 160(SP);Dj;Cd;JGE	ay;MOVQ	DX, 304(SP);Aa;Ag;Ae;Af;MOVQ	304(SP), DX;Amw;MOVL	188(SP), R9;Av9;MOVL	208(SP), R11;Amz;Amy;AtY;Cb;ay:;MOVL	(DX)(R11*1), DI;LEAL	(DI)(R8*1), R11;Ch;MOVQ	·_consts+112(SB), SI;MOVQ	·_consts+104(SB), AX;AlZ;MOVQ	·_consts+120(SB), CX;MOVQ	CX, 256(SP);Nx;Ac2;My;Ack;JNE	az;MOVL	DI, 112(SP);MOVL	R11, 108(SP);AmU;Ahq;LEAL	(AX)(AX*1), R8;Bm;AhJ;Ako;MOVQ	256(SP), R8;Auk;Ab;Gk;Xf;Rq;Aa;Aj;Am;Aeb;Bl;Ba;Cv;Af7;Gh;Afa;MOVL	112(SP), DI;Amw;Av9;MOVL	108(SP), R11;Amz;Amy;AtY;Cq;AmX;MOVL	64(SP), AX;az:;AjH;LEAL	1(AX), R9;Avb;LEAL	(SI)(AX*4), SI;Cn;MOVL	R11, (DX)(SI*1);LEAL	(R8)(DI*1), SI;LEAL	-24(SI), SI;LEAL	(R8)(DI*1), R9;LEAL	-8(R9), R9;Ck;MOVQ	(DX)(R9*1), R11;MOVQ	R11, (DX)(R12*1);Ax3;LEAL	-16(R11), R11;Ch;MOVQ	(DX)(R11*1), AX;MOVQ	AX, (DX)(R13*1);Cn;MOVQ	(DX)(SI*1), AX;MOVQ	AX, (DX)(R15*1);BaR;AjH;Nx;BaT;MOVL	(DX)(DI*1), R15;Al1;AlZ;CMPL	R15, CX;JNE	b0;MOVQ	R9, 256(SP);MOVQ	R11, 248(SP);MOVQ	SI, 240(SP);Aix;Aiq;Lg;LEAL	(CX)(CX*1), R8;Bw;AhJ;Ako;Aff;Ba;Kl;Xf;Iw;Bi;Aa;Aj;Am;Aeb;Bl;Ba;Cv;Af7;Gh;Afa;Wa;Amw;MOVQ	256(SP), R9;Vt;MOVQ	248(SP), R11;Amz;Amy;Cq;MOVQ	240(SP), SI;b0:;MOVQ	·_consts+104(SB), R15;Ag4;AzL;LEAL	(AX)(CX*4), R15;Eg;MOVL	R10, (DX)(R15*1);MOVQ	(DX)(R9*1), R9;MOVL	188(SP), R10;AwO;MOVQ	(DX)(R11*1), R9;MOVL	192(SP), R11;AoE;AvL;MOVQ	264(SP), R9;MOVQ	SI, (DX)(R9*1);MOVL	(DX)(R10*1), SI;AvL;MOVL	(DX)(R9*1), R15;Agy;JCS	b1;Apk;Fb;JMP	b2;b1:;SHRQ	$56, SI;b2:;BaR;AjH;Nx;BaT;Atc;AlZ;AkE;JNE	b3;MOVL	R15, 100(SP);Zw;MOVL	SI, 128(SP);Lg;LEAL	(CX)(CX*1), R8;Bw;AhJ;Ako;Aff;Ba;Kl;Xf;Iw;Bi;Aa;Aj;Am;Aeb;Bl;Ba;Cv;Af7;Gh;Afa;Tn;Amw;MOVL	188(SP), R10;MOVL	192(SP), R11;Amz;Amy;MOVL	100(SP), R15;Cq;MOVL	128(SP), SI;b3:;MOVQ	·_consts+104(SB), R9;Ag4;MOVL	DI, (DX)(R9*1);LEAL	(AX)(CX*4), R9;Ck;ADDL	R15, SI;MOVL	SI, (DX)(R9*1);MOVL	132(SP), SI;Jf;MOVL	216(SP), R9;MOVWLZX	(DX)(R9*1), R15;CMPL	R15, SI;JHI	aw;Ab;Qc;Rp;Hi;b4:;MOVQ	·_consts+96(SB), R10;MOVL	(DX)(R10*1), DI;Auq;LEAL	40(DI), R10;MOVL	R10, 208(SP);MOVL	(DX)(R10*1), R11;Ei;JNE	b6;Ks;Al;Gx;Ar;Aa;Aj;Am;ApH;Bl;Ba;Cv;Gz;Bm;JNE	b5;Bi;Hi;Ar;Ey;Cq;JMP	bm;b5:;Bi;AeW;Hi;Ah5;Cq;Ey;Qc;Abu;b6:;LEAL	48(DI), R11;MOVL	R11, 204(SP);AyZ;LEAL	36(DI), R13;MOVL	R13, 156(SP);El;JNE	b7;Ar;Iq;JMP	bf;b7:;Abh;Ea;Gx;Aa;Aj;CALL ·Fn309(SB);Ab;Fv;MOVL	204(SP), DX;Abk;Dn;Eb;JNE	b8;Qc;Abu;AeW;Hi;Ah5;AtX;Jq;Ar;Iq;JMP	bf;b8:;AtZ;Ah0;Xs;JCC	b9;Qc;Abu;AeW;Hi;Ah5;AtX;Jq;Ar;Qx;JMP	bf;b9:;MOVQ	CX, 296(SP);MOVL	R8, 140(SP);MOVL	156(SP), R9;Kf;AeO;MOVL	R10, 136(SP);ArO;Qx;AeH;JMP	bb;ba:;ADDL	$24, R11;Adp;AbI;Aus;bb:;Dj;Cd;JGE	bc;MOVL	R13, 144(SP);MOVL	R12, 152(SP);MOVL	R11, 148(SP);Aa;Ag;Ae;Af;MOVQ	296(SP), CX;MOVL	204(SP), DX;AtZ;MOVL	140(SP), R8;MOVL	156(SP), R9;Amv;MOVL	148(SP), R11;MOVL	152(SP), R12;MOVL	144(SP), R13;Cb;Ab;bc:;Ani;Al9;AxS;AxG;AcP;Br;AlW;AaM;JLS	bd;Afo;JMP	be;bd:;Afo;AbG;be:;LEAL	1(DI), R12;CMPL	R8, R12;JNE	ba;Qc;Abu;AeW;Hi;Ah5;Jq;AbH;Qx;AtX;bf:;Adr;LEAL	(CX)(CX*2), R11;SHLL	$3, R11;ADDL	(DX)(R15*1), R11;Ani;MOVL	(DX)(R15*1), R13;Ap8;JNE	bg;LEAL	140(DI), R13;MOVL	(DX)(R13*1), AX;MOVL	AX, (DX)(R15*1);LEAL	1(AX), R15;MOVL	R15, (DX)(R13*1);AmV;Ab;bg:;AmE;Eg;MOVL	R13, (DX)(R15*1);LEAL	16(R11), R13;MOVWLZX	(DX)(R13*1), R13;MOVW	R13, (DX)(SI*1);LEAL	4(R11), SI;My;LEAL	56(DI), R13;MOVL	(DX)(R13*1), R13;Aqb;JLS	bh;LEAL	80(DI), R13;INCL	(DX)(R13*1);LEAL	52(DI), R13;AqU;Ao4;ADDL	(DX)(R13*1), SI;LEAL	4(SI), R13;Cn;Atf;MOVL	$-1, (DX)(R13*1);My;JMP	bi;bh:;LEAL	68(DI), R13;LEAL	64(DI), SI;Atf;My;bi:;MOVW	R15, (DX)(R8*1);LEAL	-28(R9), R8;AnF;El;JEQ	bk;NOTL	CX;Axk;LEAL	(CX)(CX*2), DI;Ao5;Cl;JEQ	bj;MOVQ	DX, 288(SP);MOVQ	BX, 232(SP);LEAL	24(R11), CX;Mj;Aa;Aj;Am;Bb;Hp;Ab;MOVQ	288(SP), DX;MOVQ	232(SP), BX;Hi;Ah5;bj:;DECL	(DX)(R10*1);JMP	bl;bk:;Ks;Al;ADDL	$52, DI;MOVL	156(SP), BX;Aa;Aj;Am;Bb;CALL ·Fn310(SB);Ab;Bz;AtZ;Fb;Dn;MOVL	204(SP), R8;AnF;Hi;bl:;Cy;bm:;Bw;JNE	as;Aa8

TEXT ·Fn161(SB), $120-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Af7;MOVQ	·_consts+104(SB), R8;Qb;MOVQ	·_consts+120(SB), R9;AhY;Amh;Acn;En;Qj;LEAL	(R8)(R8*1), R10;Cz;MOVL	$4096, R11;CMOVLNE	R10, R11;AuO;Agg;Ei;Dq;Cl;Fk;AbC;Ado;LEAL	-8(DI), R9;Ck;Ai9;MOVLQSX	R9, CX;Op;Ad0;MOVLQSX	R10, R12;MOVQ	R12, 96(SP);MOVLQSX	R11, R13;ADDQ	R12, R13;Ahe;AoH;Apa;MOVQ	R9, 88(SP);Ai2;ADDQ	R12, R9;AjB;Agn;SUBL	R10, DI;Am5;AaP;MOVL	$-1, R8;CMOVLCS	R8, R15;CMPL	R15, R10;Pb;CMOVLHI	R15, R10;AkD;CMOVLCS	R9, R8;CMPL	R8, $32768;So;ADDL	$65539, R8;SHRL	$16, R8;Xw;LEAL	65539(R10), R9;Agj;Sm;By;Ase;Asi;Ck;Tb;Tf;BSRQ	R8, R8;Aj7;NEGQ	R8;Aj0;Aay;By;AfS;Hs;Nw;Sd;BSRQ	R9, R8;Aj7;NEGQ	R8;Aj0;Aay;Hs;Th;SHLQ	CX, R8;AkC;Em;Ci;a1:;LEAL	-1(R10), R9;Ck;Tb;Tf;Xn;Uo;Ui;Dd;Fh;AfS;Ci;a2:;Xw;Um;Sb;Ck;AfS;Fj;Nw;Sd;By;Ase;Asi;BSRQ	R8, R8;Aj7;NEGQ	R8;Aj0;Aay;Hs;Th;SHLQ	CX, R8;CMPL	R15, R8;Em;a3:;AdP;Az;Al;MOVQ	R13, BX;Awx;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Ef;Wt;Ajq;Jt;Af3;Awq;Nb;Mt;Acj;Dd;Mw;AoK;Lq;Ij;Tp;In;a4:;Af8;AeL;Bc;Dk;a5:;Fz;LEAQ	(CX)(R12*1), R8;Er;a6:;Lh;Ea;Mj;Aa;Aj;Nq;Bl;Bq;Do;Hj;Jq;Dk;a7:;Lh;Ea;Gx;Aa;Aj;Xq;Bq;Do;Hj;Jq;Bc;a8:;BaS;MOVL	AX, (SI)(CX*1);Hh;Aby;Bi;Jc;Ad;a9:;AjH;Ari;MOVL	R9, (SI)(CX*1);LEAL	(DI)(R8*4), CX;Bv;MOVL	BX, (SI)(CX*1);Al;Ac;aa:;AcM;Bv;Akg;Tv;SHLQ	$5, DI;ORQ	DI, R10;MOVQ	R10, (SI)(CX*1);Bg;Be;Wm;Dk;ab:;Lg;Kl;Bi;AmC;Aol;Hb;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;AbZ;Zl;Ab0;Er;ac:;Dj;Cd;JGE	ad;Nf;Bi;Aa;Ag;Ae;Af;Ba;AdG;Ab0;Jk;Nb;Mf;Tp;Cb;ad:;Sv;Eh;Yx;Vh;Eg;Vk;Je;AaS;JHI	ac;Dm

TEXT ·Fn162(SB), $0-12
Ai;Ah;MOVL	$8712112, AX;Fn;Ac

TEXT ·Fn165(SB), $48-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Ks;Al;AsX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Of;AcY;Bc;Bp;a1:;Abf;Baf;Xj;a2:;Ov;AsT;Ry;Fn;Ac

TEXT ·Fn166(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Fi;Qb;Cz;Bs;Sw;Ck;MOVQ	(R9)(SI*1), DI;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a1:;Dh;Du;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a2:;Al;Ac

TEXT ·Fn168(SB), $160-20
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Be;Ab;a0:;Az;Al;AsX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Pj;Pz;Ms;Bp;a1:;Sx;MOVQ	$132, (SI)(R8*1);Ars;a2:;Gf;Ht;AhY;CMPL	R10, $36;De;Bc;Dm;a3:;MOVQ	R9, 136(SP);MOVL	BX, 108(SP);Ahr;Kl;Bi;MOVL	$1040, BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Fl;Pj;Pz;Hf;Cg;a4:;Sx;Bah;Ag6;a5:;Ht;MOVW	$36, (SI)(R9*1);MOVL	108(SP), R9;Kf;AyS;Ad;Alj;Agv;Cp;Gn;Ry;Ajk;Kq;JLS	aw;Ajj;Cr;AdE;AfK;Aav;Acr;JNE	av;Au7;MOVQ	R10, 128(SP);MOVL	R11, 124(SP);Mo;Bi;Ar;Cq;Kz;Lz;La;Ab;Ay;AfB;Zc;Dn;CMPL	CX, $36;Fk;Kx;LEAL	24(R9), R10;MOVL	R10, 120(SP);MOVL	100(SP), DX;Hf;Yh;a6:;Amn;Fo;a7:;MOVL	DX, 88(SP);Bw;Im;An7;Ac7;Dr;a8:;Abh;Ea;AsV;Aa;Aj;Nq;Bl;Bq;Do;Hj;Ajd;AyR;MOVQ	DX, DI;MOVL	$1024, R8;Ov;Ab;Zq;a9:;LEAL	2(DX), R9;AkD;AcD;Aum;LEAL	1024(R8), CX;Ais;MOVL	CX, (SI)(DI*1);Ks;Al;Dy;Aa;Aj;Nq;Bl;Bq;AkG;Iw;Nz;Cu;At5;Aa;Aj;Am;Bb;CALL ·Fn16(SB);Fu;MOVL	AX, 112(SP);Ab;Rd;AmP;Aa;Aj;Xq;Ab;Ay;Dn;Zq;MOVL	112(SP), CX;aa:;LEAL	(DX)(CX*1), DI;LEAL	2(DI), DI;Br;MOVB	$0, (SI)(DI*1);LEAL	(DX)(CX*1), DI;Arf;Br;MOVB	$36, (SI)(DI*1);MOVL	124(SP), DI;Xl;Cp;Ahq;Gk;Kg;Kq;Vf;Jo;Cr;Ql;Lw;Fg;Pn;Le;MOVL	CX, 80(SP);Bu;Ad;Ar;Kz;Bt;La;Ab;Ay;Lr;Be;Amp;MOVL	80(SP), AX;ab:;Dh;Nt;AmU;Mc;By;MOVQ	(SI)(R8*1), SI;MOVLQSX	SI, CX;Th;SHLL	CX, R8;LEAQ	-1(DI), R9;Ab2;SUBL	R8, BX;Ai1;Hm;Hd;Gt;LEAQ	(SI)(R8*1), CX;Bi;Aa;Aj;Am;Bb;Et;Ba;Gz;MOVL	64(SP), AX;ac:;Ry;Av;Ac;ad:;Fr;Aq;Ap;ae:;Ao;af:;Nm;Ac9;Hs;Amq;Rp;Kx;ag:;MOVL	R8, 96(SP);Aux;Dj;Cd;JGE	ah;AjC;Aul;Aa;Ag;Ae;Af;Zm;Ac9;Ajg;AfB;Abx;Kx;Amq;Cb;Ab;ah:;Bw;Px;Ar;Fw;ai:;Ks;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Gh;Bm;Qv;Jx;Bi;Ac9;Abx;Kx;Amq;Ec;AfB;aj:;Bw;Yl;AaI;Cp;Als;Af0;Aoi;AaT;JLS	au;Aog;Cr;An3;MOVQ	8(SI)(R11*1), SI;Qu;Aem;JNE	at;AdF;Kd;Cq;Kz;Ct;La;Bq;Do;Jn;Bm;Abb;An9;AsA;MOVB	R9B, 63(SP);Vt;Dp;JEQ	ak;MOVQ	128(SP), R11;MOVL	(R11)(SI*1), BX;Ri;ak:;Alt;Aov;Cu;AsV;Aa;Aj;Nq;Bl;Bq;Do;Jn;Ajd;AyR;An9;MOVBLZX	63(SP), R9;MOVQ	DX, R11;AsV;Afd;al:;Ae9;LEAL	2(R12), R13;CMPL	BX, R13;JHI	am;AiA;ADDL	$1024, BX;Aio;MOVL	BX, (SI)(R11*1);Alt;Aov;Cu;Aa;Aj;Nq;Bl;Bq;AkG;Iw;Ae4;Cu;Zr;Aa;Aj;Am;Bb;CALL ·Fn16(SB);Fu;MOVL	AX, 116(SP);Ab;Rd;MOVL	92(SP), BX;Aa;Aj;Xq;Ab;Ay;Lr;Jp;An9;MOVBLZX	63(SP), R9;MOVQ	128(SP), R11;Ae9;AtU;am:;AqJ;ArE;Eh;MOVB	$0, (SI)(R13*1);AqJ;LEAL	1(R13), R13;Eh;MOVB	R9B, (SI)(R13*1);MOVL	124(SP), R9;Si;Cp;Gn;AfT;Awg;Kq;JLS	as;Awd;Cr;AdE;Lw;Fg;Uv;JNE	ar;Aix;Bu;Cu;Ad;Ar;Kz;Bt;La;Ab;Ay;AfB;Ib;Hi;Nr;Ty;CMPL	R8, $36;Rj;AtR;Nm;AiS;Dw;an:;Cu;Ac9;Abx;Kx;Ey;AfB;ao:;Azy;CMPL	R10, $36;JEQ	aq;He;JEQ	ap;Aq8;By;Mn;Fz;Fa;Hc;Abi;Eq;SUBL	SI, DX;Gt;AdO;SHRQ	$5, R8;Ai1;LEAQ	(R8)(SI*1), CX;AbD;Aa;Aj;Am;Bb;Et;Ab;Ay;Dn;ap:;Be;Aoo;Bc;Amp;Dm;aq:;Ft;MOVL	R8, DX;Dw;ar:;Aq;Ap;as:;Ao;at:;Od;Aq;Ap;au:;Ao;av:;Ey;Aq;Ap;aw:;Ao;Cx

TEXT ·Fn169(SB), $80-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;Dh;Bs;Ds;Fp;AtC;Cj;a1:;Az;Al;MOVL	$1040, BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Fh;Pj;Pz;Bc;Ci;a2:;Sx;Bah;Xj;a3:;Rs;Iz;AyS;Hs;MOVL	$1024, R9;Sa;Hn;Iw;Ab;Fq;Bd;a4:;LEAL	1(SI), R10;Mt;JHI	a8;MOVL	BX, 68(SP);LEAL	1024(R9), SI;AnG;Ix;MOVL	SI, (R8)(DI*1);Az;Al;LEAL	1040(R9), BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Fm;Pj;Pz;Hr;Ms;Da;a5:;Sx;Hr;Kf;Ad1;Agd;AfZ;Ars;a6:;Auh;Ahr;Kl;Bi;Ae2;Ke;Aa;Aj;Am;Bb;CALL ·Fn14(SB);Fu;Ab;Bz;Ce;Ae1;Dh;Dq;Mc;By;MOVQ	(DX)(R8*1), DI;Fz;Vm;SHLL	CX, DX;Bh;Bf;SUBL	DX, BX;MOVLQSX	DX, DX;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Cv;Qn;Bi;Cq;Ki;a7:;Bd;Abq;Ajw;Cq;Fq;a8:;LEAL	(BX)(SI*1), CX;LEAL	(BX)(SI*1), SI;LEAL	1(SI), SI;Cn;MOVB	$0, (R8)(SI*1);Bv;MOVB	DIB, (R8)(CX*1);Al;Rn;Bn;Ac

TEXT ·Fn17(SB), $0-36
Ai;Ah;Ak;Pk;Aaw;Avw;Zi;LEAL	-16(DX), R8;MOVQ	DI, R9;ApG;Tz;Jl;MOVQ	$9223090561878065152, R11;Aqm;Ld;Ly;SETNE	R12B;AsE;Aqm;Cm;a0:;SETCS	DIB;AsC;a1:;Fh;Ly;Qv;Jx;Ci;a2:;Ao1;MOVBLZX	R11B, DI;a3:;ORL	DI, R12;El;Hz;AoI;SHRQ	$48, R9;ANDL	$32767, R9;CMPL	R9, $32767;Fl;Km;Xa;Fs;a4:;Dd;Em;MOVQ	$-9223090561878065153, R8;ANDQ	DI, R8;MOVQ	$4611123068473966592, DI;ORQ	R8, DI;LEAL	-16382(R9), R8;Ht;Xa;Fs;a5:;Bag;ANDQ	DI, R9;ORQ	CX, R9;Aca;Ez;Km;Xa;Fs;a6:;MOVQ	DI, R9;SHLQ	$16, DI;Xa;SHRQ	$48, CX;ORQ	CX, DI;Sf;Dq;BSRQ	DI, CX;MOVQ	$-1, DI;CMOVQEQ	DI, CX;Aj9;NEGQ	CX;Dk;a7:;MOVQ	R11, DI;SHLQ	$16, R11;BSRQ	R11, CX;AnO;ApR;Aj9;NEGQ	CX;ADDQ	$64, CX;MOVQ	DI, R11;a8:;Ag4;Zy;ANDL	$127, DI;CMPL	DI, $63;JGT	aa;Cl;En;AoI;Dm;a9:;Mr;MOVQ	CX, R13;Ng;MOVQ	R9, R15;Uj;Br;Ec;MOVQ	R11, DI;SHRQ	CX, R11;Ng;Qw;ORQ	R9, R11;AwH;AwD;MOVQ	DI, R11;MOVQ	R15, DI;Dm;aa:;Pi;Ng;Ab7;Ajv;AoI;AwD;Ij;ab:;By;MOVQ	R11, (R10)(R8*1);LEAL	-8(DX), R11;MOVQ	R9, (R10)(R11*1);Ban;Xa;ANDL	$127, CX;MOVQ	$281474976710655, R12;ANDQ	R9, R12;MOVQ	$-9223372036854775808, R9;ANDQ	R9, DI;LEAL	16382(R11), R9;Sb;CMPL	CX, $111;AcX;CMOVQCS	R12, CX;MOVL	$0, R11;CMOVQCS	R8, R11;ORQ	CX, DI;MOVQ	$4611123068473966592, R8;ORQ	R8, DI;Fs;ac:;AoI;Xa;Km;ad:;Gy;MOVL	R9, (R10)(CX*1);Vi;BaG;Ex;MOVQ	R11, (R10)(CX*1);Tt;Ac

TEXT ·Fn170(SB), $88-20
Ai;Ah;Ak;As;Bj;Dh;Bs;Ay;Fi;Qb;Cz;Ew;Eu;Eo;AdT;Ads;Km;Cj;a0:;Ar;Bp;a1:;Ar;a2:;Al;Fc;Av;Ac;a3:;Nr;Jc;a4:;Alu;Cd;Jv;Ja;Aa;Ag;Ae;Af;An;AfI;Oq;Es;Cb;Ab;a5:;LEAL	(R9)(R8*1), DX;Cw;AyH;He;Ed;Ke;Nr;CMPL	R9, $1023;JLE	a6;Km;Dw;a6:;Uy;Dq;Tx;MOVQ	BX, 64(SP);Dy;Hs;Ke;Aa;Aj;Am;Bb;Hp;Ab;MOVQ	64(SP), BX;Ll;a7:;Fj;Jc;Bp

TEXT ·Fn171(SB), $72-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Fi;Xc;MOVL	(SI)(R8*1), BX;Dh;Bs;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ab;Bz;Ce;Hk;MOVL	$0, (DX)(R8*1);An;Bd;Cq;a1:;Aef;Xy;Az;Al;LEAL	16(DI), BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Fh;Pj;Pz;Wr;Ms;Ci;a2:;Sx;Wr;Kf;Ad1;Agd;AfZ;Ars;a3:;Hk;MOVL	BX, (SI)(R8*1);Dh;Ef;MOVQ	DI, 48(SP);Bi;An;Ke;Aa;Aj;Am;Bb;Hp;Ba;AfG;a4:;Bi;Sa;a5:;Al;Ac

TEXT ·Fn172(SB), $0-12
Ai;Ah;MOVL	$22091968, AX;Fn;Ac

TEXT ·Fn174(SB), $0-12
Ai;Ah;Bc;Fn;Ac

TEXT ·Fn175(SB), $0-12
Ai;Ah;Ak;Ac

TEXT ·Fn176(SB), $0-20
Ai;Ah;Ak;As;Bc;Av;Ac

TEXT ·Fn177(SB), $0-20
Ai;Ah;Ak;As;Bo;Ac

TEXT ·Fn178(SB), $80-36
Ai;Ah;Ak;As;Bo;Jm;AdD;Gu;Aca;Ax;Eo;Kk;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;AfO;Ab;a0:;Tz;LEAL	(CX)(R8*1), R11;Ch;MOVBLZX	(R10)(R11*1), R11;CMPL	R11, $1;Bs;Ar;MOVQ	R9, R8;Dk;a1:;Zu;Azb;CMPL	R12, DI;Du;Ar;MOVQ	R9, R8;Dk;a2:;LEAL	8(BX), R12;ADDQ	R12, R10;AiY;Oj;Kj;Nk;CMPQ	R9, R10;Pw;Nj;Agh;MOVQ	(R10)(R9*1), R13;MOVQ	8(R10)(R9*1), DX;MOVQ	Ty0(SB), R9;CMPQ	R13, R9;Ss;MOVQ	R11, 64(SP);AiG;Bu;Ar;At;Bt;Au;Ab;Ay;Ad;Aep;Xl;Cp;Rd;Ii;Fe;Aa5;Ih;Cr;Pe;Kh;Hv;Gc;Rj;Aiu;Dc;At;Ct;Au;Ab;Fv;Rv;AtD;Ga;Wr;Og;De;Aor;Avr;Dw;a3:;Iu;LEAQ	(CX)(DI*1), R10;AiY;Ma;Eq;Ii;Aqp;Vf;Ih;Agh;MOVQ	(R10)(R8*1), R11;MOVQ	8(R10)(R8*1), DX;Fg;Acs;Le;Bu;Ad;Ar;At;Bt;Au;Ab;Ay;Hl;Ib;Gu;Avo;AgJ;Fm;Hh;Hg;Cp;Vj;Eq;Ii;Fe;Rg;Ih;Cr;Pe;Kh;Fg;Act;Ji;Bu;Ad;Ar;At;Bt;Au;Ab;Ay;Hl;Jj;Ga;Wr;Og;Fl;Avr;Dw;a4:;MOVL	l4+24(FP), CX;Da;a5:;MOVQ	R9, R8;Avr;a6:;Aie;Xl;Cp;LEAQ	-1(R8), DI;Gk;Kg;Kq;Pu;Jo;Cr;Ql;Lw;Qt;Pn;En;Ox;Dc;Ad;At;Ct;Au;Bq;Do;Av7;Cu;Is;a7:;Avl;AaF;MOVW	CX, (SI)(DX*1);Cy;a8:;Eq;Fc;AiX;Ac;a9:;Fr;Aq;Ap;aa:;Ao;ab:;Ev;Aq;Ap;ac:;Ao;ad:;Nn;Aq;Ap;ae:;Ao;af:;Ev;Aw;Aq;Ap;ag:;Ao;ah:;Jd;Kk;Aq;Ap;ai:;Ao;Cx

TEXT ·Fn179(SB), $104-28
Ai;Ah;Ak;As;Bo;Dn;Cd;Ax;Aa;Ag;Ae;Af;An;Bd;Cb;Ab;a0:;Ks;Al;Dy;Ec;MOVL	$34, DI;Fa;MOVL	$2, R8;Aa;Aj;Am;Bb;If;Ws;CALL ·Fn178(SB);AdC;Ba;AbX;Bm;Bs;Co;Ci;a1:;Oj;Ab2;Bi;Gg;Avn;MOVL	$39, DI;MOVL	$3, SI;MOVL	$4, R8;Aa;Aj;Am;Bb;If;Ws;CALL ·Fn178(SB);AdC;Ba;Gh;Bm;Fh;Cv;Bd;Br;AyG;Ur;Fl;Qk;ArW;MOVW	$0, (SI)(R8*1);Lp;Aas;LEAL	8(DI), R9;Adw;Da;a2:;Co;Aop;a3:;Ab2;Bn;Ac;a4:;Bc;Aop;Ci;a5:;Aja;Bi;Gx;Cy;Cq;ADJSP $-40;Uq;ADJSP $40;Ba;Cv;Gh;Qk;Oc;Abt;a6:;Dj;Cd;Vd;Aau;Bi;Aa;Ag;Ae;Af;Ba;Ub;Qk;Oc;Abt;Cb;a7:;Aml;Wj;Api;AaN;JGT	a8;Ml;ADDL	$-9, R11;Mv;AaN;En;In;a8:;Ap1;JLE	a4;Ap2;Ol;Ml;a9:;CMPL	R12, $32;Ji;aa:;Si;Cp;Alr;Aoy;MOVQ	48(DX), R10;Gw;Pw;MOVQ	40(DX), R10;Cr;MOVQ	(SI)(R10*1), AX;MOVQ	8(SI)(R10*1), SI;Fg;Uv;Em;Hy;ab:;El;Fl;ac:;AdN;Co;Bn;Ac;ad:;LEAL	8(DI), R9;Si;Cp;Tc;Ab2;MOVQ	48(DX), R9;Gc;Aa5;MOVQ	40(DX), R9;Cr;MOVQ	(SI)(R9*1), AX;BaF;Fg;Uv;Rj;Aja;Bi;Gx;Cy;Cq;ADJSP $-40;Uq;ADJSP $40;Ee;Ky;Oc;As8;Mq;CMPL	DI, $10;Io;Cq;Co;Ajz;Ci;ae:;Cq;Gl;Cj;af:;Aq;Ap;ag:;Ao;ah:;Aq;Ap;ai:;Ao;Cx

TEXT ·Fn18(SB), $64-20
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;AkY;Arv;Hx;So;AsL;a1:;CMPL	SI, $16;Yd;MOVL	$16, SI;a2:;LEAL	-1(SI), DI;Br;Ta;Te;Ds;Sj;Qy;Sc;Cl;Ed;Ar;Dk;a3:;LEAL	-29(DI), R9;Sb;CMPL	R9, $13;Xx;LEAL	-32(DI), SI;Aaz;Bbb;LEAL	(DI)(R9*4), DI;Br;AhL;Gy;Fa;SHLQ	CX, SI;Dp;Ez;Aw5;LEAL	(CX)(R9*4), CX;Bv;MOVL	(CX)(R8*1), DI;MOVWLZX	DI, R10;Dp;Ef;ADDL	DI, SI;MOVL	SI, (R8)(CX*1);Dr;a4:;Adv;Qs;Lh;Ea;Py;Aa;Aj;Akm;Bl;Bq;Qo;Qm;Bm;Fm;Cu;Ad;Ajw;Ar;Cq;Dk;a5:;MOVQ	·_consts+24(SB), BX;Tk;LEAL	(BX)(DI*4), BX;Dv;AfG;ADDL	AX, DI;MOVL	DI, (DX)(BX*1);Ad;Aby;Ajw;Cu;Cq;Dr;a6:;LEAL	(R10)(SI*1), CX;Ag3;Bv;As4;MOVL	CX, (R8)(DI*1);Adm;Dr;a7:;Lh;Ea;LEAL	65539(SI), BX;SHRL	$16, BX;Aa;Aj;Akm;Bl;Bq;MOVQ	32(CX), R8;Aod;Ad;AmX;Cu;Gy;a8:;Ix;a9:;Cl;Mv;LEAL	8(DI), CX;LEAL	16(DI), SI;Dv;AjT;AjP;MOVQ	BX, (R8)(CX*1);Al;AbP;Av;Ac;aa:;Of;MOVL	$48, (R8)(CX*1);Al;Bc;Av;Ac

TEXT ·Fn180(SB), $48-20
Ai;Ah;Ak;Mp;Ly;Ax;Eu;Df;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Ar5;Aps;MOVL	(DX), BX;Oi;Ea;Aa;Aj;CALL ·Fn25(SB);Bl;Av;Ac

TEXT ·Fn181(SB), $72-36
Ai;Ah;Ak;Pk;Avv;MOVLQSX l3+28(FP), SI;Bj;Bk;Ax;Eu;Df;Aju;Auu;MOVL	SI, l3+28(FP);Bg;Aa;Ag;Ae;Af;AjF;Ad;MOVL	l3+28(FP), SI;Avq;Be;Ab;a0:;Az;Al;Awj;MOVQ	80(AX), R9;MOVQ	32(DX), DX;Rr;Oz;Pi;Ex;Cb;Ev;At;CALL	DX;Au;MOVWLZX	AX, AX;AiX;Ac

TEXT ·Fn182(SB), $64-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Eu;Df;Eo;Ge;AbR;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;Az;Al;Awj;MOVQ	80(AX), R9;MOVQ	40(DX), DX;Rr;Oz;Ix;Ex;Cb;Ev;At;CALL	DX;Au;MOVWLZX	AX, AX;Bn;Ac

TEXT ·Fn183(SB), $72-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Qe;Ag2;Wu;Jl;Cl;JGE	a1;ADDQ	·_consts+16(SB), R9;MOVL	$28, (R9);AeG;Cj;a1:;Adz;Az;Al;Apf;Aa;Aj;Am;Bb;If;ApJ;Fu;Ba;AdI;AbX;Bm;Fh;Wa;LEAL	-4(CX), BX;MOVL	(R8)(BX*1), AX;Ci;a2:;Of;At9;Wa;AeF;a3:;Kw;Ov;Bi;Af4;a4:;Nh;Al;Fc;Bn;Ac

TEXT ·Fn184(SB), $136-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ds;Zj;Ave;Yp;AuL;Qi;LEAL	-4(R9), R11;MOVL	DI, (R8)(R11*1);LEAL	-8(R9), R11;MOVL	CX, (R8)(R11*1);LEAL	24(BX), R11;MOVL	R11, 116(SP);Al7;AiD;MOVL	R11, (R8)(R12*1);ArG;MOVL	R12, 112(SP);AhS;SUBL	R11, R12;Anl;ADDL	$-12, R9;AzZ;LEAL	56(BX), R9;MOVL	R9, 108(SP);MOVL	(R9)(R8*1), BX;Qe;MOVL	SI, 88(SP);Ag2;Jl;Az;Al;Apf;Gs;MOVL	$2, DI;Aa;Aj;Am;Bb;If;ApJ;Fu;Ba;AdI;Gh;Bm;Db;AmR;LEAL	-4(R9), R10;AhR;Bp;a1:;MOVQ	·_consts+16(SB), R9;MOVL	AX, (R8)(R9*1);AmR;AhA;a2:;MOVL	R9, 64(DX);Hr;AnH;ADDL	AX, R9;Aeh;De;Zn;AeJ;MOVL	108(SP), R13;Da;a3:;Pd;LEAL	40(CX), SI;MOVL	(SI)(R8*1), SI;MOVL	116(SP), R9;Avi;MOVL	112(SP), R9;Avi;Ar2;AeT;Ad5;ADDL	R9, SI;MOVL	SI, (R8)(CX*1);a4:;Zr;Afh;AdN;Bn;Ac;a5:;Avk;Adi;AbB;a6:;AuK;Dj;Cd;Vd;AuS;Ja;AiE;Af2;Bi;Aa;Ag;Ae;Af;Ba;AfA;Es;MOVL	76(SP), R10;Iv;Tp;MOVL	108(SP), R13;Cb;AnH;a7:;Dp;JLT	af;LEAL	4(R11), R15;Azt;Akw;On;AeM;Dr;a8:;AcX;a9:;MOVL	R13, SI;AsU;CMOVLHI	R15, R13;ADDL	R11, CX;Ix;SUBL	R13, R10;ADDL	R10, (R8)(DI*1);Aij;AgH;Pu;MOVL	$12, DI;Dm;aa:;MOVL	$4, DI;ab:;SETHI	R15B;AeE;ADDL	DI, R11;Ch;SUBL	R10, (R8)(R11*1);SUBL	R15, R12;MOVL	64(DX), R10;LEAL	-16(R10), R11;SUBL	R13, R9;MOVL	(R8)(SI*1), R13;AuQ;El;AcC;AjI;MOVL	$28, (R8)(DI*1);AlF;Gp;ac:;MOVL	CX, 104(SP);MOVL	R9, 100(SP);AuU;Aiz;Abi;MOVQ	R8, 168(DX);LEAL	-4(R10), SI;Bi;AiM;Adp;Aa;Aj;Am;Bb;If;ApJ;Fu;Ba;AdI;AbX;Bm;Ol;AjI;MOVL	AX, (R8)(DI*1);AnH;AtR;MOVL	108(SP), SI;Tq;Ae9;AlF;Kk;Abm;Gp;ad:;We;LEAL	-4(DI), R10;AhR;AnH;AtR;MOVL	108(SP), SI;Ae9;Kk;Abm;Wj;Adi;Tv;ae:;AuJ;Og;Fm;Ci;af:;MOVL	116(SP), CX;AlI;Pd;Ary;AvD;Bv;ORL	$32, (R8)(CX*1);AgG;Mb;Bc;Cj;ag:;LEAL	4(R11), CX;Atv;SUBL	CX, AX;Cj

TEXT ·Fn185(SB), $88-40
Ai;Ah;Ak;Pk;Avv;Bj;Bk;Ax;Df;Aju;Auu;Bg;Aa;Ag;Ae;Af;AjF;Ad;Avq;Be;Ab;a0:;Qe;Wp;Ag2;Jl;Az;Al;Jx;ADDL	$-8, SI;Aa;Aj;AoS;MOVL DI, 24(SP);MOVL SI, 28(SP);CALL ·Fn181(SB);AdC;Ba;AdI;AbX;Bm;Db;Zm;LEAL	-8(CX), BX;MOVQ	(R8)(BX*1), AX;Bp;a1:;Of;CMPL	AX, $76;MOVL	$70, BX;CMOVLEQ	BX, AX;At9;Zm;MOVQ	$-1, AX;a2:;Afh;Ab2;MOVQ AX, r0+32(FP);Ac

TEXT ·Fn186(SB), $88-40
Ai;Ah;Ak;Pk;Avv;Bj;Bk;Ax;Df;Aju;Auu;Bg;Aa;Ag;Ae;Af;AjF;Ad;Avq;Be;Ab;a0:;LEAL	56(BX), R8;ADDQ	32(AX), R8;MOVL	(R8), BX;Qe;Wp;Ag2;Jl;Az;Al;Jx;ADDL	$-8, SI;Aa;Aj;AoS;MOVL DI, 24(SP);MOVL SI, 28(SP);CALL ·Fn181(SB);AdC;Ba;AdI;AbX;Bm;Db;Zm;LEAL	-8(CX), BX;MOVQ	(R8)(BX*1), AX;Bp;a1:;Of;CMPL	AX, $76;MOVL	$70, BX;CMOVLEQ	BX, AX;At9;Zm;MOVQ	$-1, AX;a2:;Afh;Ab2;MOVQ AX, r0+32(FP);Ac

TEXT ·Fn187(SB), $0-20
Ai;Ah;Ak;Fv;LEAL	60(BX), DX;Abk;LEAL	-1(SI), DI;ORL	SI, DI;MOVL	DI, (CX)(DX*1);Kc;Abk;BTL	$3, SI;Ok;Ala;MOVQ	$0, (CX)(DX*1);LEAL	40(BX), DX;AeN;ArK;Auw;AkY;Auw;LEAL	44(BX), SI;AtE;Ad4;ADDL	SI, DX;MOVL	DX, (CX)(BX*1);Bc;Av;Ac;a0:;ORL	$32, SI;MOVL	SI, (CX)(DX*1);AeF;Av;Ac

TEXT ·Fn188(SB), $104-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;LEAL	16(DI), R9;Tj;Dp;Ed;LEAL	60(DI), R10;Ac3;LEAL	-1(R11), R12;AjN;MOVL	R12, (R8)(R10*1);Adi;Ac3;BTL	$3, R11;Mu;ArV;AnR;LEAL	40(DI), R10;AhR;LEAL	24(DI), R11;And;LEAL	20(DI), R11;And;LEAL	44(DI), R11;Al7;ADDL	R11, R10;MOVL	R10, (R8)(R9*1);Fo;Bp;a1:;ORL	$32, R11;MOVL	R11, (R8)(R10*1);Za;a2:;He;Hq;Tj;a3:;LEAL	20(DI), R9;MOVL	(R9)(R8*1), R11;SUBL	R11, R10;Akt;Aa2;Adw;LEAL	64(DI), R10;AeR;Dp;JLT	a5;Bw;Ef;AdR;Ob;LEAL	(CX)(BX*1), R10;Adl;Qx;Gp;a4:;Fo;Dm;a5:;Fo;Dm;a6:;LEAL	32(DI), R9;Jt;Ff;Bh;Bf;Cf;Gm;Pu;Ca;Fd;AnZ;Lv;AwX;Gc;En;Bu;Fi;Gx;Fp;Hs;Ke;At;Bt;Au;Bn;Ac;a7:;Ar;a8:;Bf;Fc;Bn;Ac;a9:;Ev;Aw;Aq;Ap;aa:;Ao;ab:;Bw;Nt;Ais;Adj;AdR;Aat;Ix;Ex;Mj;Aa;Aj;Am;Bb;Hp;Ab;Ae2;It;Ph;AdK;Abt;ac:;ADDL	CX, (R8)(R9*1);ADDL	DX, CX;Dk;ad:;AaV;ae:;Anl;Bh;Cc;JGE	af;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;AdK;Abt;Qf;Na;AmG;Bx;Ab;af:;AqJ;LEAL	-1(R13), R13;Eh;MOVBLZX	(R8)(R13*1), R13;CMPL	R13, $10;Pq;LEAL	(R12)(CX*1), R13;Aej;Le;Fo;Dm;ag:;LEAL	32(DI), R10;Up;Ff;Bh;Bf;Cf;LEAL	(R12)(CX*1), R10;Gm;AcE;Ca;Fd;AvR;Lv;AwX;AaT;Px;Ne;Bu;Ex;Gx;Adm;At;Bt;Au;Ee;Mq;Ll;CMPL	AX, R9;JCC	ah;Ov;Jr;Ki;Dk;ah:;MOVQ	32(SI), R10;Nc;MOVL	(R12)(R10*1), R11;MOVL	l0+8(FP), R13;LEAL	(R13)(R9*1), BX;Zk;NEGL	CX;Jr;AiJ;Vz;Ki;MOVQ	R10, R8;Dm;ai:;Nn;Aw;Aq;Ap;aj:;Ao;Cx

TEXT ·Fn189(SB), $112-28
Ai;Ah;Ak;As;Bo;Jm;Ga;Ul;Ax;Gl;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Uc;Ab;a0:;Wu;LEAL	16(SI), R10;Ay8;Zy;IMULL	CX, R12;Ei;Ed;LEAL	60(SI), R11;Aze;LEAL	-1(R13), R15;AjO;MOVL	R15, (R9)(R11*1);MOVL	SI, R11;Aze;BTL	$3, R13;Mu;LEAL	4(SI), R11;MOVQ	$0, (R9)(R11*1);LEAL	40(SI), R11;Atp;LEAL	24(SI), R13;AzV;LEAL	20(SI), R13;AzV;LEAL	44(SI), R13;Azp;ADDL	R13, R11;MOVL	R11, (R9)(R10*1);Fo;Bp;a1:;ORL	$32, R13;MOVL	R13, (R9)(R11*1);Za;a2:;He;Hq;Ay8;a3:;AuT;LEAL	20(SI), R10;MOVL	(R10)(R9*1), R13;SUBL	R13, R11;Uu;Aa2;Aiz;El;Em;LEAL	64(SI), R11;Azx;Ei;JLT	a4;AoG;Adq;LEAL	(R12)(BX*1), R11;Ang;AaD;Hy;a4:;Anm;Kn;Gp;a5:;Anm;Kn;Gp;a6:;LEAL	32(SI), R10;Agt;Aak;Ma;Eq;Ii;CMPQ	R8, R9;Pv;Ih;AaB;MOVQ	(R9)(R8*1), R10;BaC;AoP;Aql;Hz;Ai6;Ex;Adp;Rq;At;Uq;Au;Ee;Mq;An;Bd;Nc;Afc;Jr;Dk;a7:;Fo;a8:;CMPL	DX, R12;Mv;Bw;En;AuA;AdR;CALL ·gcasmH2(SB);MOVL	l1+12(FP), AX;Bm;Ov;Adb;AdK;Ab;a9:;Mw;Eq;MOVL	DX, AX;Fo;DIVL	CX;Bn;Ac;aa:;Eq;Bw;AhG;CMOVLNE	DI, AX;Bn;Ac;ab:;CALL	Tdiv(SB);ac:;Ek;Gl;Aq;Ap;ad:;Ao;ae:;El;Ya;MOVL	R12, 72(SP);AdR;Aft;AoG;Ex;Adp;AiM;Aa;Aj;Am;Bb;Hp;Ab;An;Abs;Vy;Bd;AdK;Ajq;Tq;AmJ;af:;ADDL	R12, (R9)(R10*1);LEAL	(SI)(R12*1), BX;AuD;Kc;Dk;ag:;DECL	R15;ah:;Afp;Ma;Ul;JGE	ai;Gl;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Ajq;Tq;Zn;Nc;Aig;Lm;Uc;Ab;ai:;Ax0;LEAL	-1(DX), DX;Cw;MOVBLZX	(R9)(DX*1), DX;CMPL	DX, $10;AcA;LEAL	(R15)(R12*1), DX;CMPL	DX, $1;Mb;Anm;Kn;Gp;aj:;LEAL	32(SI), R11;ADDQ	R11, R9;Aak;Ma;Eq;Ii;LEAL	(R15)(R12*1), R11;CMPQ	R8, R9;AcF;Ih;AaB;MOVQ	(R9)(R8*1), R13;BaC;AoP;CMPQ	R13, R8;Vg;Nf;Ai6;Ex;Tv;Rq;At;Uq;Au;Ee;Mq;Ll;CMPL	AX, R9;JCC	ak;An;Bd;Nc;Afc;Jr;Dk;ak:;MOVQ	32(SI), R11;Tq;MOVL	(R10)(R11*1), R13;Avm;LEAL	(R15)(R9*1), BX;Tp;AjM;Jr;An;Abs;Bd;AnC;AwD;Gp;al:;Jd;Gl;Aq;Ap;am:;Ao;Cx

TEXT ·Fn19(SB), $64-20
Ai;Ah;Ak;As;Uk;Ala;CMPL	BX, DX;Rf;Za;a0:;MOVLQSX	CX, CX;Py;SHLL	CX, BX;CMPL	DX, BX;Aa0;Kc;a1:;AqV;Cn;Alq;Alv;Akj;Aj8;NEGQ	SI;Eb;Fh;Hw;Dw;a2:;AqZ;Mr;Ds;Ap0;Ju;Aj1;Ao7;Acv;AjJ;Cw;Ahp;Aht;Agx;Ad7;Agb;Ad2;Xe;AqS;Cn;AtN;Ft;Py;SHLQ	CX, BX;Cl;De;SHLL	$16, BX;LEAL	(BX)(DI*1), CX;Ag3;Bv;As4;MOVL	CX, (R8)(SI*1);Dw;a3:;Aa;Aj;ApN;Bl;Aby;Axh;Aec;AcX;CMOVLEQ	CX, DI;Dw;a4:;Aq0;Xe;Aw7;Ag0;Cn;Amm;Ft;Vm;AjU;Dd;Kr;Aw5;LEAL	(CX)(DI*4), CX;Bv;MOVL	(CX)(R8*1), SI;MOVWLZX	SI, R9;Dd;En;MOVL	·_consts+32(SB), CX;MOVL	(CX)(R8*1), SI;Eb;Em;LEAL	65532(SI), BX;Dv;AlU;MOVL	BX, (R8)(CX*1);Da;a5:;Eu;Wg;Aaq;Py;Aa;Aj;ApN;Bl;AmX;SHLL	$16, SI;Bq;MOVQ	32(CX), R8;Aec;AcX;CMOVLEQ	CX, SI;Wv;Tk;a6:;Eb;Fx;Hw;a7:;Qh;Av;Ac;a8:;Aw5;LEAL	(CX)(DI*4), CX;Bv;ADDL	SI, DX;MOVL	DX, (R8)(CX*1);AbP;Av;Ac;a9:;ADDL	SI, DX;MOVL	DX, (R8)(CX*1);AbP;Av;Ac;aa:;LEAL	(DX)(R9*1), CX;Ag3;Bv;As4;MOVL	CX, (R8)(SI*1);Wo;Av;Ac

TEXT ·Fn190(SB), $0-20
Ai;Ah;Ak;As;Rn;Av;Ac

TEXT ·Fn191(SB), $0-20
Ai;Ah;Ak;As;Rn;Av;Ac

TEXT ·Fn192(SB), $48-20
Ai;Ah;Ak;Mp;Ly;Ax;Eu;Df;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Bz;Aw0;Abl;Cl;Db;AsY;a1:;CMPL	BX, $76;Aa3;Ms;a2:;MOVQ	·_consts+136(SB), SI;LEAL	(SI)(BX*2), BX;Dv;MOVWLZX	(DX)(BX*1), DX;Oi;Ea;LEAL	22104896(DX), AX;Av;Ac

TEXT ·Fn193(SB), $0-28
Ai;Ah;Ak;As;Bo;Uk;Dh;Ld;Co;Dk;a0:;Bz;CMPL	CX, $127;Pu;Aw0;Abl;Cl;Db;AsY;MOVL	$25065588, DI;a1:;Oz;My;Eb;Fk;CMPL	CX, $2047;Pr;CMPL	CX, $55296;Ju;Kw;ANDL	$-8192, CX;CMPL	CX, $57344;De;LEAL	-65536(SI), CX;CMPL	CX, $1048575;Aa3;Of;AlL;Dw;a2:;Gy;Akh;AoZ;LEAL	3(BX), DI;Vl;Kw;SHRL	$18, CX;ORL	$240, CX;Lo;AeB;Gy;Ao9;Akh;AoZ;AkX;Vl;SHRL	$12, CX;Xm;Ab5;Ux;AeA;AhI;Bn;Ac;a3:;Gy;a4:;Kw;Xm;Ab5;AkX;AeB;Gy;SHRL	$12, SI;ORL	$224, SI;Lo;Vl;SHRL	$6, CX;Xm;Ab5;Ux;AeA;AhH;Bn;Ac;a5:;Kw;Xm;Ab5;LEAL	1(BX), DI;AeB;Ao9;ORL	$192, SI;Ex;Alw;AeI;Bn;Ac;a6:;Kw;ANDL	$-128, CX;CMPL	CX, $57216;Lb;Of;AlL;a7:;AeF;a8:;Bn;Ac;a9:;Ex;Alw;Co;Bn;Ac;aa:;Dv;AeA;Co;Bn;Ac

TEXT ·Fn194(SB), $0-20
Ai;Ah;Ak;As;Uk;Dh;Mv;Bz;CMPL	CX, $127;On;Aw0;Abl;Cl;Ld;AsY;MOVL	$25065588, DI;a0:;Oz;My;Eb;Em;CMPL	CX, $2047;Aa4;CMPL	CX, $55296;Pp;Kw;ANDL	$-8192, CX;CMPL	CX, $57344;Du;LEAL	-65536(SI), CX;CMPL	CX, $1048575;So;Of;AlL;Dw;a1:;Gy;Akh;AoZ;LEAL	3(BX), DI;Vl;Kw;SHRL	$18, CX;ORL	$240, CX;Lo;AeB;Gy;Ao9;Akh;AoZ;AkX;Vl;SHRL	$12, CX;Xm;Ab5;Ux;AeA;AhI;Dr;a2:;Gy;a3:;Kw;Xm;Ab5;AkX;AeB;Gy;SHRL	$12, SI;ORL	$224, SI;Lo;Vl;SHRL	$6, CX;Xm;Ab5;Ux;AeA;AhH;Dr;a4:;Kw;Xm;Ab5;LEAL	1(BX), DI;AeB;Ao9;ORL	$192, SI;Ex;Alw;AeI;Dr;a5:;Kw;ANDL	$-128, CX;CMPL	CX, $57216;Ez;Ex;Alw;Co;Dr;a6:;Of;AlL;a7:;AeF;Dr;a8:;Dv;AeA;Co;a9:;Av;Ac;aa:;Bc;Av;Ac

TEXT ·Fn195(SB), $128-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Ge;Bg;Aa;Ag;Ae;Af;An;Bd;Be;Ab;a0:;Wu;Qe;AiU;LEAL	-288(SI), R10;AiA;Qi;LEAL	-4(SI), R10;AzM;LEAL	-16(SI), R10;Ai3;LEAL	-24(SI), R10;Ai3;LEAL	-32(SI), R10;Ai3;LEAL	-40(SI), R10;Ai3;LEAL	-48(SI), R10;Ai3;LEAL	-8(SI), R10;AzM;Az;Al;LEAL	-8(SI), DI;MOVL	DI, 108(SP);LEAL	-208(SI), DX;Aux;LEAL	-48(SI), R8;Au7;Ms;MOVL	DX, SI;Aa;Aj;Am;Bb;If;Ws;CALL Fn196(SB);AdC;Ba;AbX;Bm;JLT	a9;MOVQ	32(DX), R10;Ad;Zu;MOVQ	R11, 112(SP);Azb;AiH;AbG;ANDL	$-33, R12;MOVL	R12, (R10)(R11*1);LEAL	44(BX), R12;AuU;MOVL	(R12)(R10*1), R15;Pm;Du;LEAL	16(BX), R15;Azr;Pm;Bs;Bc;Da;a1:;Bc;Ci;a2:;MOVL	$80, (R10)(R12*1);LEAL	24(BX), R15;AsQ;LEAL	16(BX), R15;Bac;LEAL	40(BX), R15;MOVL	(R15)(R10*1), AX;AbH;Zs;MOVL	R13, (R10)(R15*1);Am3;a3:;LEAL	60(BX), R15;MOVL	(R15)(R10*1), CX;LEAL	-1(CX), SI;ORL	CX, SI;MOVL	SI, (R10)(R15*1);MOVL	(R11)(R10*1), R15;BTL	$3, R15;Ju;LEAL	4(BX), R15;Bac;LEAL	40(BX), R15;Azr;ArI;Az4;LEAL	20(BX), CX;Az4;MOVL	(R12)(R10*1), CX;Aeq;ADDL	CX, R15;MOVL	R15, (R10)(SI*1);Ar;Cg;a4:;ORL	$32, R15;MOVL	R15, (R10)(R11*1);AeG;a5:;Bw;Fk;AeG;Dw;a6:;MOVL	AX, 76(SP);Oj;Ab2;Bi;An;AeV;MOVL	104(SP), SI;Zf;Aa;Aj;Am;Bb;If;Ws;CALL Fn196(SB);AdC;Ba;MOVQ	32(DX), R10;AbX;Ad;MOVQ	112(SP), R11;Ae9;At4;Ov;AmL;a7:;Bm;Im;Ak2;AaI;Cp;Vj;MOVQ	R8, 168(DX);MOVQ	48(DX), R8;Fe;Rg;MOVQ	40(DX), R8;Cr;AnZ;Aan;AoP;Acu;Ji;Aue;MOVL	CX, 88(SP);Aja;Bi;Ar;Ix;Cq;ADJSP $-40;Uq;ADJSP $40;Ee;MOVQ	32(SI), R10;Gf;Ahi;LEAL	24(R8), R11;LEAL	20(R8), R12;ADDL	$16, R8;MOVQ	168(SI), R13;Wf;AsQ;MOVL	84(SP), R15;MOVL	R15, (R10)(R9*1);AlH;MOVL	(R12)(R10*1), R9;MOVQ	$0, (R10)(R8*1);Dd;AeG;Abw;Ako;Cq;MOVQ	112(SP), R11;MOVQ	R13, R9;At4;a8:;MOVL	(R10)(R11*1), BX;ANDL	$32, R13;ORL	BX, R13;MOVL	R13, (R10)(R11*1);TESTL	$32, BX;Ahz;CMOVLNE	BX, CX;Er;a9:;AeG;aa:;Ae3;MOVL	BX, 64(DX);Ab2;Fc;Bn;Ac;ab:;Ev;Gl;Aq;Ap;ac:;Ao;Cx

TEXT ·Fn198(SB), $112-28
Ai;Ah;Ak;As;Bo;Jm;AdD;Bj;Bk;Ax;Eo;Ge;AbR;Au8;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;Be;Ab;a0:;Zj;LEAL	-256(R9), R10;Awa;Qi;CMPL	SI, DI;Jh;TESTL	$73728, R8;Ed;Tx;Wi;SUBL	SI, DI;CMPL	DI, $256;MOVL	$256, SI;CMOVLCS	DI, SI;Eb;Db;CMPL	DI, $256;Bp;a1:;AwB;AbC;AfY;Pa;Wq;Aa;Aj;Am;Bb;Xp;Ae2;CMPL	CX, $256;Ab;Ww;Ad;Ix;Ll;Nb;Ajo;a2:;Ju;Ic;Aat;Da;a3:;Hu;Al;Ac;a4:;Ic;MOVBLZX	(R11)(SI*1), SI;BTL	$5, SI;Pp;Az;Al;Ec;Lo;Pa;Aa;Aj;Am;Bb;CALL ·Fn188(SB);Fu;Ba;Gi;Bi;Ll;Cq;Ci;a5:;Ix;a6:;Afj;Az;Bk;Vd;Af1;Bg;Aa;Ag;Ae;Af;Ad;Ph;Iu;Ll;Nb;AfN;Be;Ab;a7:;MOVBLZX	(R11)(SI*1), R8;BTL	$5, R8;Acx;Az;Al;MOVL	$256, CX;Lo;Pa;Aa;Aj;Am;Bb;CALL ·Fn188(SB);Fu;Ab;Awa;Bj;Ad;Ph;Iu;Ll;Nb;a8:;LEAL	-256(DI), CX;CMPL	CX, $255;Aa1;Ix;Cj

TEXT ·Fn199(SB), $72-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Qe;Adz;Ag2;Apf;Apt;Jl;MOVL	DI, (SI);Az;Al;Aa;Aj;Am;Bb;Ach;Fu;Or;Ee;Afl;Bn;Ac

TEXT ·Fn20(SB), $0-20
Ai;Ah;Ak;As;Bo;Uk;ArS;Fz;Fa;Hc;AgM;Ok;Aai;a0:;AqV;Cn;Alq;Alv;Ni;Akj;Aj8;NEGQ	SI;AqZ;Mr;Ap0;Mu;Aj1;Ao7;Acv;AjJ;Cw;Ahp;Aht;Agx;Ad7;Agb;Ad2;Xe;AqS;Cn;Vr;Ft;Ia;Qw;Axh;AqA;Aq1;Br;Avh;AjJ;LEAL	(SI)(DX*4), DX;Cw;AmY;Ac;a1:;Aq0;Xe;Aw7;Ag0;Cn;Vr;Ai0;Vm;AjU;LEAL	(DX)(BX*1), DX;AcL;Cw;AnD;Bbc;LEAL	(DX)(DI*4), DX;Cw;AmY;Ac

TEXT ·Fn201(SB), $120-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Df;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;AoK;Os;Qj;LEAL	-128(R8), R9;Ro;Hu;LEAL	-2(R8), R10;LEAL	-12(R8), R11;LEAL	-8(R8), R12;LEAL	-64(R8), R13;Ano;LEAL	-96(R8), R13;Ann;LEAL	-60(R8), R13;MOVL	R13, 84(SP);LEAL	-12(R8), R13;Au0;LEAL	-88(R8), R13;AiL;Xw;AbK;Az;Aow;Bw;SETNE	DL;CMOVLNE	BX, R10;Wi;AuG;AlC;SUBL	DX, CX;MOVL	CX, (SI)(R12*1);Kd;Ar;AsW;Aa;Aj;Am;Bb;Xp;Adb;Cw;AdG;Asm;Adh;AyO;Zq;AyV;Adg;Abv;Afq;Abs;Kv;Afq;AdL;Ab;Al;Ae1;Avn;Avs;Aa;Aj;Am;Bb;Ach;Fu;Or;Ee;Afl;Bn;Ac

TEXT ·Fn202(SB), $96-28
Ai;Ah;Ak;As;Bo;Bz;Awv;LEAL	68(BX), SI;Fb;Rr;Ab1;ADDL	$4, SI;AdA;MOVL	(SI)(DX*1), R9;LEAL	20(BX), R10;Wi;Ay5;AkZ;AiG;MOVL	(R12)(DX*1), R13;SUBL	R13, R11;Atj;AaS;CMOVLCS	R9, R11;Ei;Ew;Eu;Eo;Nf;Aae;AbH;Tv;Aa;Aj;Am;Bb;Hp;Ww;Ph;Ac8;Ll;Ax8;Az6;Ln;Azu;SUBL	R9, R10;Aiw;Ab;An;Cq;Ad;Afs;Bd;Ua;AeZ;Zz;Nb;a0:;Og;Am8;CMOVLHI	R9, R11;Ei;Bs;Adn;Aae;Tv;Aa;Aj;Am;Bb;Hp;Ww;Ph;Ac8;Jk;Ax8;Az6;Rm;SUBL	R9, (SI)(DX*1);Cq;Ad;Bd;Nb;AeZ;a1:;MOVL	R15, CX;Asj;Ahg;Gq;Auj;MOVL	CX, (DX)(R10*1);Qh;Bn;Ac

TEXT ·Fn203(SB), $120-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Df;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Be;Ab;a0:;Ds;AwK;Zj;Ja;Yp;Qi;Ape;Avi;Qe;LEAL	-128(SI), R9;Ro;Hu;LEAL	-2(SI), R10;LEAL	-12(SI), R11;LEAL	-8(SI), R12;LEAL	-64(SI), R13;Ano;LEAL	-96(SI), R13;Ann;LEAL	-60(SI), R13;MOVL	R13, 84(SP);LEAL	-12(SI), R13;Au0;LEAL	-88(SI), R13;AiL;DECL	SI;AiU;Az;Aow;Bw;SETNE	DL;CMOVLNE	BX, R10;Wi;And;AlC;SUBL	DX, CX;AzK;Kd;Ar;AsW;Aa;Aj;Am;Bb;Xp;Adb;Cw;AdG;Asm;Adh;AyO;Zq;AyV;Adg;Abv;Afq;Abs;Kv;Afq;AdL;Ab;Al;Ae1;Avn;Avs;Aa;Aj;Am;Bb;Ach;Fu;Or;Ee;Afl;Bn;Ac

TEXT ·Fn204(SB), $80-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ds;Xd;Km;Bp;a1:;Nr;a2:;Ja;Az;Bk;Jh;Bg;Aa;Ag;Ae;Af;An;Ad;Gj;Es;Be;Ab;a3:;Ax5;Cs;Asv;Dp;Db;Az;Al;Ke;Kw;Cy;Aa;Aj;Am;Bb;If;Aea;Fu;Or;CMPL	AX, DX;AhG;Za;CMOVLNE	DX, AX;Av;Ac

TEXT ·Fn205(SB), $64-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ds;Zj;Yp;Qi;LEAL	-1(R9), R10;MOVB	CL, (R8)(R10*1);LEAL	16(BX), R11;Ac5;El;Ed;LEAL	60(BX), R12;Azj;LEAL	-1(R13), R15;ORL	R15, R13;Az2;Zv;Azj;BTL	$3, R13;Mu;ArR;MOVQ	$0, (R8)(R12*1);LEAL	40(BX), R12;AhS;LEAL	24(BX), R13;AzY;LEAL	20(BX), R13;AzY;LEAL	44(BX), R13;Atu;ADDL	R13, R12;MOVL	R12, (R8)(R11*1);Fo;Bp;a1:;ORL	$32, R13;Az2;Za;a2:;He;Hq;Ac5;a3:;LEAL	20(BX), R11;Azd;CMPL	R12, R13;Ef;LEAL	64(BX), R12;MOVBLZX	CL, R15;AhS;Ap7;Ez;a4:;LEAL	32(BX), R11;Agu;Ff;Bh;Bf;Cf;Gm;Pu;Ca;Fd;MOVQ	(SI)(R8*1), R11;Kh;AwX;AaT;En;AiR;Mh;Bu;LEAL	-1(R9), CX;Ia;At;Bt;Au;Ee;Mq;CMPL	AX, $1;Em;Jr;AeY;Ki;AsJ;Dk;a5:;MOVQ	32(SI), CX;It;MOVBLZX	(CX)(DX*1), R15;Jr;AeY;Ki;Dk;a6:;LEAL	1(R13), DX;MOVL	DX, (R8)(R11*1);Anp;MOVB	CL, (R8)(DX*1);Dk;a7:;AsJ;a8:;Hu;Bf;Aad;Av;Ac;a9:;Nn;Aw;Aq;Ap;aa:;Ao;Cx

TEXT ·Fn206(SB), $48-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Eu;Df;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;MOVBLZX	BL, DI;LEAL	64(CX), R8;Qa;AaR;Bs;ArH;Zd;LEAL	16(CX), R10;Ac4;Aeh;Fh;a1:;Az;Al;Dy;Ec;Aa;Aj;Am;ApK;Bl;Av;Ac;a2:;LEAL	1(R9), CX;MOVL	CX, (SI)(R8*1);Fj;MOVB	BL, (SI)(CX*1);Al;Qh;Av;Ac

TEXT ·Fn207(SB), $80-20
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Qe;AnG;AjY;AdA;Nh;Az;Al;Ad4;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Pj;Pz;Kx;Bc;Bp;a1:;Sx;Kx;Kf;Ad1;Agd;AfZ;Xj;a2:;Dd;De;Bm;Ed;Ln;Iz;AbL;MOVQ	·_consts+144(SB), R9;MOVL	(SI)(R9*1), BX;MOVL	64(DX), R9;Ja;Yp;AuJ;Ape;Tw;Ahr;Kl;Bi;MOVL	$1782661, CX;Pc;Aa;Aj;Am;Bb;Ach;Fu;Or;Ee;Afl;Akl;Cj;a3:;Zk;Afh;Ry;Av;Ac;a4:;Cj

TEXT ·Fn208(SB), $104-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ae0;LEAL	-16(DI), SI;Fi;Fp;IMULQ	R9, R8;Ajz;SHRQ	$32, R8;Tz;Nh;Cz;Bs;Pj;MOVL	$48, (R10)(R8*1);Hf;Cj;a1:;Aup;Wp;AjB;Lh;Ea;Kk;Aa;Aj;Nq;Bl;Bq;Qo;Hj;Bm;Du;Aud;Aar;Kn;Oc;Dk;a2:;Bc;a3:;An;Ou;Wb;AmW;Aox;Jc;Ab;Ad;a4:;Dh;Em;Cz;Fm;Rr;IMULL	BX, CX;MOVL	CX, (R10)(R8*1);BaU;Ay7;Os;Qj;Abc;Hu;Apd;MOVL	SI, (R10)(R8*1);Az;Al;MOVL	$1782661, CX;Wq;Aa;Aj;Am;Bb;Ach;Fu;Or;Ee;Afl;Akl;Da;a5:;Afk;Al;Wm;Av;Ac;a6:;Da;a7:;LEAL	(SI)(AX*1), R9;Ck;Asl;Jf;a8:;Dj;Cd;JGE	a9;AiU;Cu;Aa;Ag;Ae;Af;Bq;Wz;Ae5;Oc;Cb;Aih;a9:;AgN;Hq;Ci

TEXT ·Fn209(SB), $128-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ae0;Am6;LEAL	-16(DI), SI;AdA;Ds;Nh;Bw;Dq;Dh;Fk;Aq7;Ck;MOVQ	(R8)(R9*1), R9;MOVLQSX	R9, R10;AbB;Awx;Iq;SHLL	CX, R12;MOVLQSX	R12, R10;Aww;MOVLQSX	R11, R13;ADDQ	R10, R13;Ahe;AoH;Apa;AoG;MOVLQSX	R9, DI;Ags;Aot;Un;SUBL	R12, BX;AmZ;AaP;AsK;CMOVLCS	R9, R15;AgI;AiJ;CMOVLHI	R15, R12;Acq;CMOVLCS	DI, R9;CMPL	R9, $32768;So;ADDL	$65539, R9;Agj;Sm;ADDL	$65539, R12;AjW;AaV;Ck;Tb;Tf;Dz;AcQ;AcR;Xn;Uo;Ui;Um;Sb;Ck;Pi;Fj;Nw;Sd;BSRQ	R12, R9;Uo;Ui;Um;Sb;Fj;Vo;Uj;CMPL	R9, R15;Em;Ci;a1:;AaV;Dz;AcQ;AcR;Aki;Aj6;NEGQ	R12;El;Fh;Pi;Ci;a2:;Sm;AjZ;AjM;Dz;Pi;Ng;Nw;Sd;Ck;Tb;Tf;Xn;Uo;Ui;Um;Sb;Fj;Vo;Uj;Aek;Em;a3:;Aos;Az;Al;MOVQ	R13, BX;Ajv;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Ef;Wt;An5;Jt;AwK;Aaj;Ajp;Mt;Akn;Dp;Nt;AwU;Mi;Ij;MOVL	l0+8(FP), R12;Fs;a4:;Pj;Pz;Rs;Cz;AhG;Dk;a5:;MOVLQSX	BX, R9;Agt;Dm;a6:;Az;Al;Dy;Aa;Aj;Nq;Bl;Bq;Do;Hj;AiW;He;AbE;Jq;Dk;a7:;Lh;Ea;Aa;Aj;Xq;Ab;Ay;Dn;An;Bw;Be;Ie;AhG;a8:;Lb;Bm;En;Nz;Am9;Tw;BaU;Qb;MOVL	64(DX), R9;MOVL	R9, 72(SP);Yp;AuJ;Ape;Am4;Lg;Kl;Bi;Iy;MOVL	$1782618, CX;Aa;Aj;Am;Bb;Ach;Fu;Ade;Ee;Afl;Akl;Er;a9:;Zm;Afh;AdN;Av;Ac;aa:;Er;ab:;Arb;Cs;Apz;Ml;SHLQ	$5, R12;ORQ	R12, DI;MOVQ	DI, (R8)(R10*1);Ei;Ki;Bg;Wo;Ba;AiF;Dk;ac:;Lg;Kl;Bi;Aid;Aom;Ajm;Aa;Aj;Am;Bb;Et;Ab;Ds;Bj;Wc;Ajm;MOVL	l1+12(FP), R11;An5;Dm;ad:;Dj;Cd;JGE	ae;Ado;Bi;Aa;Ag;Ae;Af;Ba;Av2;AvZ;Aaj;Mz;Zl;MOVL	l0+8(FP), R12;Cb;ae:;Sv;Eh;Yx;Vh;Eg;Vk;Je;Us;JHI	ad;In

TEXT ·Fn21(SB), $48-20
Ai;Ah;Ak;Bz;LEAL	-1(BX), SI;MOVQ	·_consts+32(SB), DI;Cn;Alq;Alv;Akj;Aj8;NEGQ	SI;ADDL	$-32, SI;Aaz;LEAL	(DI)(SI*4), DI;Br;As7;Gy;Py;SHLQ	CX, BX;Cz;Ld;Aa;Aj;ApN;Bl;Ov;SHLL	$16, CX;Aec;MOVL	$0, DX;CMOVLEQ	DX, CX;Fc;Av;Ac;a0:;SHLL	$16, BX;LEAL	(BX)(R8*1), CX;Ag3;Bv;Gq;Aff;Wm;Av;Ac

TEXT ·Fn211(SB), $104-20
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Df;Eo;Ge;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Abd;Ac3;AeT;Ei;Bs;Zv;LEAL	(R11)(R11*2), R13;SHLL	$3, R13;ADDL	(R8)(R12*1), R13;LEAL	-4(R13), R12;Dz;MOVL	(R12)(R8*1), R15;Aek;JCC	a6;a1:;Zy;AtB;AaO;Pr;Aip;Un;LEAL	4(CX), R15;LEAL	1(R11), CX;Ahk;Anb;Ath;MOVL	(R8)(R13*1), DX;MOVQ	(R8)(DI*1), DI;MOVQ	(R15)(R8*1), R15;AgB;Vb;Ja;Wi;AbF;MOVQ	R13, 88(SP);Aos;MOVQ	R15, 72(SP);LEAL	(BX)(BX*1), R11;Aku;CMOVLCS	R11, CX;CMPL	CX, $8;MOVL	$8, R11;CMOVLHI	CX, R11;Nf;AxN;SHLL	$3, CX;He;Fh;MOVQ	·_consts+152(SB), DX;Agq;Ff;Bh;Bf;Cf;Gm;Pu;Ca;Fd;MOVQ	(R8)(SI*1), DX;Aan;Qu;CMPQ	DX, BX;En;Mo;Dy;Cq;At;Lz;Au;Bq;Do;Jn;Ci;a2:;BaX;ADDQ	BX, R8;Ff;Bh;Bf;Cf;Gm;On;Ca;Fd;MOVQ	(R8)(SI*1), BX;Aan;MOVQ	Ty5(SB), R8;CMPQ	BX, R8;Hq;Mo;AbD;Cq;At;Lz;Au;Ee;Ky;Mq;Js;Dl;Qr;a3:;Ae1;Ll;MOVL	R9, (SI)(BX*1);Ot;MOVL	(SI)(BX*1), R11;LEAL	1(R11), R9;Qg;Vx;MOVQ	88(SP), R13;MOVQ	72(SP), R15;Hn;Afc;Dl;Cu;Ajm;Fj;Es;a4:;AzJ;MOVL	DX, (R8)(R13*1);AxN;LEAL	(DX)(CX*8), BX;LEAL	(DX)(CX*8), R10;LEAL	16(R10), R10;Cs;Az8;LEAL	(DX)(CX*8), R9;LEAL	20(R9), R9;Ck;AzZ;LEAL	(DX)(CX*8), CX;Ar9;Bv;MOVQ	DI, (R8)(CX*1);Ex;MOVQ	R15, (R8)(CX*1);a5:;Bf;Ac;a6:;Ec;Atv;AzK;LEAL	4(DI), CX;MOVQ	(CX)(R8*1), CX;LEAL	-16(R13), DX;Cw;MOVQ	CX, (R8)(DX*1);Bf;Ac;a7:;AfQ;Gl;Aq;Ap;a8:;Ao;a9:;Bi;Aq;Ap;aa:;Ao;Cx

TEXT ·Fn212(SB), $0-16
Ai;Ah;Ak;As;Ni;ArF;MOVL	(AX)(DX*1), SI;Ahc;MOVL	(DI)(AX*1), R8;Ra;Rf;Ie;AlT;Ra;AaX;MOVL	R8, (AX)(DX*1);LEAL	12(CX), DX;MOVQ	(AX)(DX*1), DX;Ahl;MOVQ	DX, (AX)(SI*1);Ci;a0:;CMPL	SI, $-1;De;Alm;SUBL	R8, SI;Apq;AnD;Oo;Sy;MOVL	(AX)(R10*1), R11;LEAL	20(CX), R12;MOVL	(AX)(R12*1), R12;AlT;Uu;Sn;LEAL	28(CX), R13;SUBL	R12, R11;ADDL	(AX)(R13*1), R11;Bp;a1:;LEAL	32(CX), R12;LEAL	24(CX), R13;MOVL	(AX)(R13*1), R13;Aah;SUBL	R13, R15;LEAL	28(CX), R13;MOVL	(AX)(R13*1), R11;AkC;AsU;CMOVLCS	R13, R15;ADDL	(AX)(R12*1), R15;Wl;a2:;By;SHLQ	$32, R8;Ch;ORQ	R8, R11;MOVQ	R11, (AX)(R10*1);As2;Ra;JLS	a3;MOVQ	$-1, (AX)(R10*1);AyK;a3:;AkT;Atb;MOVL	(DI)(AX*1), DI;Hx;Aa4;Ix;AlS;Hx;Xx;MOVL	DI, (AX)(DX*1);Ad3;AnS;Kc;AfR;Dw;a4:;All;SUBL	DI, SI;ADDL	(AX)(R8*1), SI;AnD;Aes;Dv;MOVL	(AX)(BX*1), R9;LEAL	20(CX), R10;MOVL	(AX)(R10*1), R10;MOVL	(DI)(AX*1), DI;Aeh;JCC	a5;Apl;SUBL	R10, R9;ADDL	(AX)(CX*1), R9;Da;a5:;LEAL	32(CX), R10;LEAL	24(CX), R11;MOVL	(AX)(R11*1), R11;Zy;SUBL	R11, R12;Apl;MOVL	(AX)(CX*1), R9;Il;AcX;CMOVLCS	CX, R12;ADDL	(AX)(R10*1), R12;Adp;a6:;Ec;SHLQ	$32, CX;Ke;ORQ	CX, DI;MOVQ	DI, (AX)(BX*1);MOVL	(AX)(R8*1), CX;CMPL	CX, SI;JHI	a8;a7:;Ac;a8:;MOVQ	$-1, (AX)(BX*1);AyK;Ac

TEXT ·Fn213(SB), $72-20
Ai;Ah;Ak;As;Bz;Ic;Fb;Eb;Ld;AlK;Cj;a0:;Agy;Sn;AlK;Cj;a1:;LEAL	44(SI), DI;Ahu;BTL	$6, DI;Ns;AlK;Cj;a2:;LEAL	36(SI), DI;Fy;Cl;De;AlK;Cj;a3:;ADDL	$48, SI;a4:;Bv;Gq;Bw;Fm;Abj;Dr;a5:;Xo;JCC	a6;Abj;Dr;a6:;LEAL	44(CX), DI;Ahu;BTL	$6, DI;Xz;Abj;Dr;a7:;LEAL	36(CX), DI;Fy;Cl;Im;Abj;Dr;a8:;ADDL	$48, CX;a9:;LEAL	24(SI), DI;LEAL	24(CX), R8;Kt;Fy;CMPL	R8, $25;AaY;AaR;Mw;In;aa:;AaR;Hz;Wq;Fp;MOVL	(DI)(DX*1), SI;MOVL	(R9)(DX*1), CX;ab:;Eu;AfW;Dn;Gp;ac:;Bc;Av;Ac;ad:;Jf;Po;Xw;ae:;Dj;Cd;JGE	af;Aft;Ts;Anx;Aa;Ag;Ae;Af;Vu;Qp;Vy;Aia;Cb;Ab;af:;Cz;Pq;Ix;Ahu;AbQ;Asw;SUBL	DI, R9;Dd;Ol;Hy;ag:;Km;ah:;Rx;Dd;AjQ;Gd;Av;Ac

TEXT ·Fn214(SB), $88-16
Ai;Ah;Ak;As;Bz;Kw;MOVBLZX	(DX)(SI*1), DI;Ga;AaK;Ok;Abl;LEAL	44(DI), R9;Alx;BTL	$6, R9;Va;Ak6;Atl;Dd;Bs;Eu;Df;AfY;Af5;Xk;Aiq;MOVL	(CX)(DX*1), R10;Ci;a0:;Ex;AbT;Eq;Ac;a1:;MOVQ	(DX)(SI*1), CX;Dv;MOVQ	CX, (DX)(BX*1);Eq;Ac;a2:;AiJ;a3:;AuI;AiR;Wh;Ma;Ul;AaZ;Gl;Aa;Ag;Ae;Af;Wa;Ww;Ad;Rv;Lj;AeY;Tl;Uc;Ab;a4:;LEAL	-8(DI), R11;Adx;Da;a5:;ADDL	$-8, R11;a6:;Ma;Ul;Vd;Avc;Nf;Gl;Aa;Ag;Ae;Af;Wa;Ww;Ad;Rv;Lj;Ah7;Tl;Mf;At2;Uc;Ab;a7:;Anh;AeQ;BTL	$0, R13;Acx;LEAL	44(R13), R15;Asr;BTL	$6, R15;Acy;a8:;Sm;Fm;Er;a9:;LEAL	4(R11), DI;Br;LEAL	36(R13), R11;MOVL	(DI)(DX*1), R10;MOVL	R13, (DX)(SI*1);MOVL	(DX)(R11*1), R9;Adx;Afo;aa:;El;Fh;AzP;Cm

TEXT ·Fn215(SB), $80-24
Ai;Ah;Ak;As;Bo;Jm;Bj;Ds;CMPL	DI, $65534;Sn;Ak0;AeT;Qz;Ok;Aev;LEAL	48(BX), R11;Al7;SUBL	R9, CX;LEAL	(R11)(CX*4), CX;Bv;Atv;Aj4;ADDL	(R8)(R10*1), CX;Fp;MOVWLZX	(R9)(R8*1), R9;Dd;Ef;Eu;Df;Ge;AbR;Xd;Ja;ADDL	$2, CX;Sg;Cg;a0:;ArY;Abd;AeR;IMULL	CX, R10;LEAL	(R10)(R10*1), CX;ADDL	(R8)(R9*1), CX;LEAL	(CX)(DI*2), CX;Bv;MOVWLZX	(CX)(R8*1), CX;Ci;a1:;Asd;MOVB	$0, (R8)(CX*1);LEAL	4(SI), CX;AlI;Ar;a2:;Rq;MOVL	CX, (R8)(BX*1);Al;Ac;a3:;ADDL	$52, BX;AlU;LEAL	(BX)(CX*8), DI;Br;Asu;LEAL	4(SI), R9;MOVL	DI, (R8)(R9*1);LEAL	(BX)(CX*8), DI;Arf;Br;Asu;LEAL	8(SI), R9;MOVB	DIB, (R8)(R9*1);LEAL	(BX)(CX*8), CX;Ar9;Bp;a4:;Ar;Ci;a5:;AuI;Ox;Az;Bk;Yb;Bg;Aa;Ag;Ae;Af;Is;Ad;Fq;Bd;Gj;Es;Tl;Be;Ab;a6:;LEAL	2(CX), R11;MOVWLZX	(R11)(R8*1), R11;Ei;Dq;Nf;LEAL	(R11)(R11*1), R12;MOVL	R12, 40(SP);Xi;Dr;a7:;Xk;a8:;Re;Mt;Fm;Cj;a9:;Az;Bk;AcB;AuW;Bg;Aa;Ag;Ae;Af;Is;Ad;Fq;Bd;Gj;Es;Tl;Mf;MOVL	40(SP), R12;Aib;Be;Ab;aa:;LEAL	(R13)(CX*1), R15;Ahf;Eg;MOVWLZX	(R15)(R8*1), R15;AaM;Mw;ADDL	$2, R13;Aqa;En;LEAL	(CX)(R11*2), CX;Md;Dk;ab:;Ix;MOVWLZX	(DI)(R8*1), CX;Ci

TEXT ·Fn216(SB), $72-28
Ai;Ah;Ak;As;Bo;Bz;Ic;My;Ga;CMPL	SI, $15;Ns;LEAL	88(BX), SI;Aj4;Aen;Agp;Xk;AjL;Bw;Bs;LEAL	144(BX), SI;AdW;Eb;Ew;Eu;Ge;AfW;IMULL	SI, CX;LEAL	140(BX), R9;AkJ;ADDL	(DX)(R9*1), R10;Are;ADDL	SI, CX;Ox;Cg;a0:;Ar;Ci;a1:;Ar;Ci;a2:;Ar;a3:;Eq;Fc;Bn;Ac;a4:;ADDL	$2, R10;Nr;Aap;a5:;LEAQ	-1(R8), BX;Cd;Yb;Adv;Aiy;Aa;Ag;Ae;Af;Is;Qp;Bd;AeX;Vv;Cb;Ab;a6:;Tu;AoW;Hx;AdY;Mx;Im;Eb;Dq;AkE;Ju;Hs;Aap;Ci;a7:;Hs;Aap;Ci;a8:;Hs;Aap;Ci

TEXT ·Fn218(SB), $88-28
Ai;Ah;Ak;As;Bo;Jm;Bj;Ds;Ab1;Eb;Im;CMPL	CX, $1804801;Em;Km;Cm;a0:;Nr;a1:;Az;Bk;Jg;Ro;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Ua;Mg;Be;Ab;a2:;Ax6;Cs;Asv;MOVQ	·_consts+168(SB), R11;ADDL	R9, R11;MOVBLZX	(R11)(R8*1), R11;Ut;Fl;Dp;De;Og;Om;Km;Dw;a3:;Km;Dw;a4:;Og;Aa2;a5:;Km;Dw;a6:;Ut;Vo;AhA;Acj;a7:;Dd;Lb;a8:;Nv;AeT;Abd;ADDL	(R8)(R10*1), R9;MOVWLZX	R9, R9;Dd;Mw;Avc;MOVL	$2, R10;Ij;Qx;Xi;Fs;a9:;MOVL	$65535, CX;aa:;Al;Fc;Bn;Ac;ab:;Ar;Er;ac:;ADDL	$3, R10;Apm;ADDL	$2, R13;ad:;AuW;AbF;Ne;Ob;Az;Bk;JGE	ae;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Ua;Ah7;Gr;Na;Vx;Aib;Be;Ab;ae:;MOVWLZX	R11, R15;CMPL	R15, $65534;JEQ	ar;LEAL	72(BX), R15;MOVL	(R15)(R8*1), R15;LEAL	(R10)(R15*1), AX;AxI;LEAL	-2(DI), DI;Br;Ahv;Nd;MOVBLZX	(R8)(AX*1), AX;ORL	AX, DI;AaK;JCS	af;Ab;Bd;Aa8;af:;AxI;LEAL	-1(DI), DI;Br;Ahv;CMPL	SI, DI;Pq;Ab;Bd;Aa8;ag:;LEAL	56(BX), DI;As8;ADDL	R12, DI;Br;Amc;Ik;JEQ	am;Wg;AaD;AbP;AnJ;Jw;ah:;INCL	R15;MOVL	l3+20(FP), AX;Ad;ai:;Az;Bk;JGE	aj;Anq;Ab;Bg;Aa;Ag;Ae;Af;An;AnJ;Tk;Ua;Ah7;Gr;Na;Vx;Aib;MOVL	64(SP), R15;Be;aj:;LEAL	(R15)(DI*1), AX;Nd;MOVBLZX	(AX)(R8*1), AX;LEAL	(R15)(CX*1), BX;Dv;MOVBLZX	(BX)(R8*1), BX;CMPL	BX, AX;Vg;Bm;JEQ	ak;Aqj;JHI	ah;Ms;JMP	ao;ak:;Ms;JMP	ao;al:;Aqj;JHI	an;Ad;Fq;am:;Bc;Yj;an:;CMPL	BX, AX;Py;AsJ;CMOVLHI	R15, BX;ao:;Fq;Rn;Ad;ap:;Bm;JEQ	aq;Ab;Bd;Aa8;aq:;AnI;ADDL	R15, DI;Br;Asu;Cl;JEQ	as;Ab;Anr;ar:;Je;MOVWLZX	R11, R15;Aek;JCS	ac;Dm;as:;ADDL	$76, BX;AlU;ADDL	R13, BX;Dv;MOVWLZX	(R8)(BX*1), CX;Ab;Er

TEXT ·Fn219(SB), $80-28
Ai;Ah;Ak;As;Bo;Bz;Ak2;AoW;Ga;Eb;Ew;Eu;Eo;Ge;AfX;Adz;LEAL	60(BX), R9;AeS;Avc;Op;Py;Ci;a0:;Ar;a1:;Eq;MOVWLZX	CX, AX;Bn;Ac;a2:;Wj;Qg;Mj;a3:;Mh;Ma;Ul;AaZ;MOVL	BX, 44(SP);Gl;Aa;Ag;Ae;Af;An;AbY;AmB;Zh;Bd;Ah7;Kb;Uc;Ab;a4:;LEAL	(R9)(BX*4), R11;Ch;Ac2;Aku;Mv;MOVL	R11, 48(SP);Qx;Da;a5:;Uz;Aap;a6:;LEAQ	-1(R8), BX;Cd;Vd;Ank;Aa;Ag;Ae;Af;An;AbY;Zh;Bd;Ah7;Kb;AmD;Aif;Cb;Ab;a7:;LEAL	(R12)(CX*1), R8;By;AyC;AqK;Eh;AyB;Aky;En;Cz;Im;Il;Aa1;Hf;In;a8:;Hf;In;a9:;Il;JHI	ab;Aap;aa:;Ms;Fs;ab:;Aky;Th;AlG;CMOVLHI	R12, R8;ac:;MOVQ	BX, R12;Iy;AwG;ad:;Ux;Acz;Akp;Io;LEAL	(DI)(R11*1), BX;Dv;Asq;Dh;Ya;ae:;LEAL	1(R10), BX;MOVWLZX	BX, R10;CMPL	SI, R10;AaW;Yh;af:;Gs;Cm;ag:;Ar;Cm;ah:;Ar;Cm

TEXT ·Fn22(SB), $0-12
Ai;Ah;Ak;Uk;Dh;Du;Ni;LEAL	-8(BX), DX;Cw;MOVQ	(AX)(DX*1), DX;Ai0;Fa;Hc;MOVLQSX	SI, DI;SHRQ	$5, DX;MOVLQSX	DX, DX;ADDQ	DI, DX;AaF;Pl;AgM;Ok;Aai;a0:;AqV;Cn;Alq;Alv;Akj;Aj8;NEGQ	SI;AqZ;Mr;Ap0;Mu;Aj1;Ao7;Acv;AjJ;Cw;Ahp;Aht;Agx;Ad7;Agb;Ad2;Xe;AqS;Cn;Vr;Ft;Ia;Qw;Axh;AqA;Aq1;Br;Avh;AjJ;LEAL	(SI)(DX*4), DX;Cw;AmY;Bp;a1:;Aq0;Xe;Aw7;Ag0;Cn;Vr;Ai0;Vm;AjU;LEAL	(DX)(BX*1), DX;AcL;Cw;AnD;Bbc;LEAL	(DX)(DI*4), DX;Cw;AmY;a2:;Ac

TEXT ·Fn220(SB), $120-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Aar;Bz;MOVQ	DX, 104(SP);Qe;Aft;AjY;MOVL	SI, 80(SP);Nh;LEAL	28(BX), SI;MOVL	$83, (DX)(SI*1);ArK;MOVL	$84, (DX)(SI*1);AkY;MOVL	$85, (DX)(SI*1);Aeq;MOVL	$86, (DX)(SI*1);AcO;MOVL	$87, (DX)(SI*1);Ahl;MOVL	$88, (DX)(SI*1);Ic;MOVQ	SI, 96(SP);AvA;ADDL	$32, BX;Aio;Ar;MOVL	$1124, DI;Aa;Aj;Am;Bb;Xp;AoQ;AdG;ADDQ	SI, DX;MOVLQSX	(DX), DX;Ub;Bh;Ab;Bf;Cf;CMPQ	SI, DX;Pv;Ca;SHLQ	$4, DX;MOVQ	(SI)(DX*1), DI;BaD;AjE;CMPQ	DI, BX;Hz;Bu;Ms;MOVL	$24, CX;At;Bt;Au;Ee;Ky;Gf;LEAL	68(R8), R9;LEAL	16(AX), R10;LEAL	8(AX), R11;Auf;LEAL	100(R8), R13;LEAL	40(R8), R15;MOVL	R15, CX;AmE;LEAL	-8(R15), DX;MOVL	80(SP), R15;Eg;LEAL	32(R8), BX;MOVQ	168(SI), SI;MOVL	AX, (DI)(R9*1);MOVQ	·_consts+176(SB), AX;MOVQ	(AX)(DI*1), AX;MOVQ	AX, (DI)(R10*1);MOVQ	·_consts+184(SB), R10;AvM;BaI;MOVQ	·_consts+192(SB), R10;AvM;MOVQ	R10, (DI)(R12*1);MOVL	$1, (DI)(R13*1);MOVL	(CX)(DI*1), R10;MOVL	R10, (DI)(DX*1);MOVQ	(BX)(DI*1), R10;MOVQ	R10, (DI)(R15*1);MOVL	(R15)(DI*1), R10;MOVL	(BX)(DI*1), R11;Ut;Bs;LEAL	124(R8), R10;MOVL	$0, (DI)(R10*1);LEAL	128(R8), R10;MOVB	$0, (DI)(R10*1);a1:;AhN;MOVL	DX, (DI)(CX*1);MOVQ	(R15)(DI*1), CX;Ade;Cw;Ajs;Azn;AhX;Bw;Du;Xb;MOVL	BX, 84(SP);Tx;Ais;AhN;AuA;Sg;Wo;Cg;a2:;LEAL	104(R8), AX;MOVL	CX, (DI)(AX*1);LEAL	(CX)(CX*2), AX;LEAL	(R9)(AX*8), CX;LEAL	-16(CX), CX;Bv;MOVQ	(CX)(DI*1), CX;LEAL	72(R8), DX;AhB;LEAL	(R9)(AX*8), AX;LEAL	-4(AX), AX;Nd;MOVL	(AX)(DI*1), AX;LEAL	36(R8), DX;Ajs;MOVL	AX, (DI)(BX*1);LEAL	108(R8), AX;MOVQ	$0, (DI)(AX*1);Co;a3:;AfM;AsM;LEAL	116(R8), CX;MOVL	AX, (DI)(CX*1);Vw;Bq;MOVL	AX, 64(CX);AdS;Ac;a4:;ADDL	$24, R9;a5:;Bh;Cc;Yb;Mi;Adw;Ab;Aw;Aa;Ag;Ae;Af;Ae2;Adb;AmP;Pf;Gf;Abt;Mz;Bx;Aic;a6:;LEAL	20(R9), R11;Ch;Al6;CMPL	R11, DX;Ps;LEAL	16(R9), R12;Dz;MOVL	(R12)(DI*1), R12;Uu;Acx;a7:;Re;Akt;Fl;Abz;Bp;a8:;CMPL	R12, DX;Acy;Wo;MOVQ	(AX)(DI*1), AX;LEAL	36(R8), CX;MOVQ	AX, (DI)(CX*1);MOVL	R12, (DI)(BX*1);Anm;a9:;LEAL	104(R8), AX;MOVL	R10, (DI)(AX*1);LEAL	72(R8), AX;MOVL	(DI)(AX*1), CX;Bw;Kr;Bc;Ci;aa:;LEAL	108(R8), CX;MOVL	(CX)(DI*1), BX;CMPL	DX, BX;JCS	ab;LEAL	112(R8), R9;AhX;ADDL	R9, BX;CMPL	DX, BX;JCC	ab;Bc;Ci;ab:;MOVL	$0, (DI)(AX*1);MOVQ	$0, (DI)(CX*1);Bc;Ci;ac:;MOVQ	DI, AX;Aq;Ap;ad:;Ao;Cx

TEXT ·Fn221(SB), $104-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Os;Abc;Hu;LEAL	-4(R8), R9;Am4;LEAL	96(BX), R9;Ah2;Dp;Bs;Aau;Afr;Adw;Awv;LEAL	132(BX), DX;Anb;At3;Auh;LEAL	-128(BX), R8;AbK;Jl;LEAL	-12(BX), R9;MOVL	DX, (SI)(R9*1);LEAL	-8(BX), DX;MOVL	$1023, (SI)(DX*1);Iy;Ar;AsW;Aa;Aj;Am;Bb;Xp;Rm;Cw;Ub;Asm;Or;Aq4;MOVL	$-1, (SI)(R8*1);LEAL	-96(DX), R8;MOVL	$82, (SI)(R8*1);LEAL	-60(DX), R8;LEAL	-12(DX), R9;AbM;LEAL	-88(DX), R8;Acv;MOVL	DX, (SI)(R8*1);MOVQ	80(SP), DX;Az;Ab;Al;Ae3;An;Bd;Aa;Aj;Am;Bb;Ach;Fu;Ab;Bz;Ce;Hh;Jl;Gf;ADDL	$92, R8;Abt;Agr;Aak;Bh;Ath;Bf;Aoh;AkF;JLS	a3;Ca;AaB;MOVQ	(SI)(R9*1), R8;Qq;AwY;Fe;Fh;Bu;Cy;Nz;Kz;Bt;La;Ee;MOVQ	168(SI), DX;Jr;To;a1:;Jl;Al;Ac;a2:;Fr;Aw;Aq;Ap;a3:;Ao;Cx

TEXT ·Fn222(SB), $0-20
Ai;Ah;Ak;Fv;AkS;AeN;ADDL	$100, BX;MOVL	(BX)(CX*1), CX;Aks;AjQ;Gd;Av;Ac

TEXT ·Fn223(SB), $0-20
Ai;Ah;Ak;Fv;AkS;AeN;LEAL	100(BX), SI;AtE;AgM;Om;Bc;Cm;a0:;Ak2;AtE;ADDL	$68, BX;LEAL	(DX)(DX*2), DX;SHLL	$3, DX;ADDL	(CX)(BX*1), DX;ADDL	$16, DX;Nx;CMPL	CX, SI;AjQ;Gd;a1:;Av;Ac

TEXT ·Fn224(SB), $128-20
Ai;Ah;Ak;Ga;Ul;Ax;Gl;Aa;Ag;Ae;Af;Ad;Uc;Ab;a0:;Wu;Ae0;LEAL	-32(DI), R10;Qi;LEAL	120(BX), R11;Ayj;LEAL	128(BX), R11;MOVBLZX	(R9)(R11*1), R12;El;Ed;Am5;Adl;Af3;LEAL	36(BX), R12;MOVL	R12, 92(SP);Azk;LEAL	-8(DI), R15;Ahg;LEAL	-12(DI), DX;LEAL	-4(DI), SI;LEAL	-16(DI), R10;LEAL	-24(DI), R12;ADDL	$-24, DI;Br;LEAL	32(BX), AX;As2;MOVL	R13, (R9)(R15*1);MOVL	(CX)(R9*1), R13;Aah;SUBL	R13, R8;MOVL	R8, (R9)(DX*1);MOVL	$0, (R9)(SI*1);AhD;MOVQ	(DX)(R9*1), R8;MOVQ	R8, (R9)(R12*1);MOVL	(DI)(R9*1), R8;MOVL	(AX)(R9*1), R12;CMPL	R12, R8;Bs;LEAL	124(BX), R8;AsS;MOVB	$0, (R9)(R11*1);a1:;MOVL	R15, 88(SP);Aue;ArN;Al4;MOVL	R10, (R9)(CX*1);MOVQ	(DI)(R9*1), R10;By;MOVQ	R10, (R9)(R8*1);LEAL	68(BX), R10;LEAL	100(BX), R12;AiH;Azk;Al4;Se;Du;MOVQ	R9, 104(SP);Afm;Mh;AiK;AhW;Aiq;MOVL	R15, DX;AaD;Ab0;Tu;Hy;a2:;AfM;Cj;a3:;LEAL	124(BX), CX;MOVL	(R9)(CX*1), CX;Afk;Eq;Fc;Av;Ac;a4:;LEAL	104(BX), R8;MOVL	R13, (R9)(R8*1);LEAL	(R13)(R13*2), R8;LEAL	(R10)(R8*8), R13;LEAL	-16(R13), R13;Eh;AvP;LEAL	72(BX), DX;MOVL	$0, (R9)(DX*1);LEAL	(R10)(R8*8), R8;LEAL	-4(R8), R8;By;MOVL	(R8)(R9*1), R8;MOVL	92(SP), R10;MOVQ	R13, (R9)(R10*1);MOVL	R8, (R9)(AX*1);LEAL	108(BX), R8;MOVQ	$0, (R9)(R8*1);Vm;a5:;Fi;AsS;LEAL	116(BX), R8;MOVL	DX, (R9)(R8*1);LEAL	124(BX), R8;AsS;Ayj;As2;LEAL	108(BX), R11;MOVL	R8, (R9)(R11*1);LEAL	80(BX), R11;ADDQ	R9, R11;AiZ;LEAL	76(BX), R13;Bao;Ae4;Zx;Oi;Azp;MOVQ	R10, (R9)(DX*1);MOVQ	m+0(FP), R9;MOVQ	CX, 168(R9);MOVQ	48(R9), R10;Aqk;Rh;MOVQ	40(R9), R10;AjS;MOVQ	(R10)(R11*1), CX;MOVQ	8(R10)(R11*1), DX;MOVQ	Ty7(SB), R10;CMPQ	CX, R10;Io;MOVQ	(DX), R10;Arl;Ev;AiM;Hs;At;CALL	R10;Au;AjG;Awc;Ad;Alh;LEAL	112(BX), R11;MOVQ	168(R8), R12;AzG;Atp;Ei;Dq;Ark;MOVL	(CX)(R9*1), DX;MOVL	80(SP), SI;AtP;Akv;Fk;AiA;Aul;LEAQ	-1(R12), CX;MOVQ	CX, 168(R8);Fr;Aa;Aj;CALL ·Fn229(SB);Ab;Fv;Dn;Dr;a6:;Fr;Tm;AwG;Ci;a7:;AhD;AmN;MOVL	(CX)(R9*1), CX;AkS;MOVL	CX, (R9)(DX*1);Fr;Tm;AwG;Ci;a8:;Nm;MOVQ	DX, CX;a9:;Dj;Cd;AcB;MOVQ	CX, 112(SP);Aa;Ag;Ae;Af;Av1;Cb;Ab;aa:;Adg;MOVL	(CX)(DX*1), SI;MOVL	88(SP), DI;CMPL	SI, DI;JCC	ad;Ou;As5;Wd;MOVL	(CX)(R9*1), R10;Acn;Nt;Ail;MOVL	(CX)(R8*1), R10;Dp;Mw;Ks;Al;Ad;Ar;Aa;Aj;Am;CALL Fn228(SB);Ab;Bz;Ou;AtF;Abv;AhV;Ty;Acq;Fx;Ad;Tm;MOVQ	DX, R9;MOVQ	R10, R8;Ci;ab:;Tm;Aoq;Aap;Ad;Ci;ac:;Tm;Aoq;Aap;Ad;Ci;ad:;Tm;Aoq;Aap;Ad;Ci;ae:;Cu;Nm;Aq;Ap;af:;Ao;ag:;ADDL	$24, R10;ah:;Ma;Ul;JGE	ai;Au2;Adk;Ab;Gl;Aa;Ag;Ae;Af;Wa;Zq;Ad;Vy;An5;Abr;Ae6;MOVL	80(SP), R12;Adc;MOVL	56(SP), R15;Uc;MOVL	84(SP), AX;ai:;LEAL	20(R10), DI;Br;MOVL	(DI)(R9*1), DI;AgD;AcE;LEAL	16(R10), DX;Cw;AhO;CMPL	DX, DI;JCS	ak;Zq;aj:;INCL	R15;AgH;Mb;Avj;MOVL	DX, R15;Ug;Cj;ak:;Acm;JCC	al;Zs;Oy;Aa7;al:;Cs;Bao;Zs;MOVQ	R10, (R9)(R13*1);MOVL	DX, (R9)(AX*1);am:;LEAL	104(BX), R10;MOVL	R15, (R9)(R10*1);Alh;MOVL	(R10)(R9*1), R15;Pm;Abb;Aac;Aik;Fo;Ug;Cg;an:;LEAL	108(BX), R15;MOVL	(R15)(R9*1), CX;Acm;JCS	ao;Arl;AtQ;ADDL	SI, CX;Acm;JCC	ao;Aac;Aik;Fo;Ug;Cg;ao:;AhD;MOVQ	$0, (R9)(R15*1);Aac;Aik;Fo;Ug;Cg

TEXT ·Fn225(SB), $0-12
Ai;Ah;Ak;Ni;Ark;MOVL	(CX)(AX*1), CX;LEAL	100(BX), DX;Ac1;Acm;Ew;Bw;Ew;ArM;As1;LEAL	68(BX), SI;Aen;SHLL	$3, CX;ADDL	(AX)(SI*1), CX;Ary;Vr;AgM;Bs;a0:;Ahg;MOVL	(CX)(AX*1), CX;LEAL	64(BX), DX;Aui;LEAL	32(BX), CX;AnS;Ar5;AfR;Ac;a1:;LEAL	-4(CX), DX;Cw;Ac1;ADDL	$-16, CX;Bv;MOVQ	(CX)(AX*1), CX;LEAL	60(BX), SI;MOVQ	CX, (AX)(SI*1);LEAL	56(BX), CX;Ana;Ac

TEXT ·Fn226(SB), $96-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ds;Qe;LEAL	-32(SI), R9;Hu;Alh;AeR;Dp;De;AdA;LEAL	96(BX), R10;Aiz;Ac3;Bw;Db;Ei;Du;Ow;AtC;LEAL	-16(SI), R10;Az8;LEAL	132(BX), R10;Adl;Um;AjY;MOVL	64(AX), R11;Ob;LEAL	-16(R11), R12;MOVL	R12, 64(AX);ADDL	$-4, R11;MOVL	SI, (R8)(R11*1);Az;Al;LEAL	92(BX), DX;MOVL	DX, 80(SP);CMPL	R9, $95;MOVL	$1803971, DI;MOVL	$1813916, DX;ApO;Pa;MOVL	$1024, CX;Aa;Aj;Am;Bb;If;CALL ·Fn201(SB);Fu;Ab;Bz;Ga;Es;Hu;Zp;Agr;Aak;Ma;Ae7;Ay4;Eq;Aoh;AkF;Ps;Ca;AaB;MOVQ	(R9)(SI*1), R8;Awm;AwY;Fe;Ez;Bu;Cy;Ae4;Kz;Bt;La;Ab;Bj;An;Ad;Wc;Bp;a1:;Ei;Du;Qg;AeR;Avg;And;LEAL	132(BX), R11;Afm;AaE;MOVL	64(AX), R12;Anl;LEAL	-16(R12), R13;MOVL	R13, 64(AX);ADDL	$-4, R12;MOVL	R9, (R8)(R12*1);Az;Al;LEAL	92(BX), DX;MOVL	DX, 80(SP);CMPL	R10, $95;MOVL	$1803953, DI;MOVL	$1813896, DX;ApO;Mj;MOVL	$1024, CX;AnC;Aa;Aj;Am;Bb;If;CALL ·Fn201(SB);Fu;Ab;Bz;Ga;Hr;Hu;Zp;Agr;Aak;Ma;Ae7;Ay4;Eq;Aoh;AkF;Pr;Ca;AaB;MOVQ	(R9)(SI*1), R8;Awm;AwY;Fe;Fl;Bu;Cy;Aii;Kz;Bt;La;Ab;Bj;An;Ad;Wc;a2:;Az;Al;Aa;Aj;Am;CALL Fn228(SB);Ba;Gi;Bi;Cq;Wc;a3:;Nh;Al;Ac;a4:;Fr;Aw;Aq;Ap;a5:;Ao;a6:;Fr;Aw;Aq;Ap;a7:;Ao;Cx

TEXT ·Fn227(SB), $80-16
Ai;Ah;Ak;As;Bz;Kw;Abl;ArN;AhV;Ty;Acq;Ew;LEAL	124(BX), DI;AsP;LEAL	128(BX), DI;AcS;a0:;LEAL	32(BX), DI;ADDL	$8, CX;Gq;ArY;MOVL	CX, (DX)(R9*1);MOVQ	(DX)(SI*1), CX;Oz;MOVQ	CX, (DX)(SI*1);LEAL	68(BX), CX;LEAL	100(BX), DI;Fy;Gq;Cl;Bs;Eu;Df;AfX;Qj;AbA;Wh;My;Ady;Km;AbB;Cj;a1:;LEAL	104(BX), SI;MOVL	DI, (DX)(SI*1);LEAL	(DI)(DI*2), SI;LEAL	(CX)(SI*8), DI;LEAL	-16(DI), DI;Br;MOVQ	(DX)(DI*1), DI;LEAL	72(BX), R9;MOVL	$0, (DX)(R9*1);LEAL	(CX)(SI*8), CX;Ag3;Bv;Nx;Ak4;Aws;Auk;LEAL	108(BX), CX;AbT;Cy;a2:;Ic;AhC;ADDL	$116, BX;MOVL	CX, (DX)(BX*1);Ue;Ac;a3:;ADDL	$24, CX;a4:;AgR;Agl;Jv;Adv;Zw;Nm;Aa;Ag;Ae;Af;Tn;AbY;Ad;Ir;Lj;Hh;AeX;At1;Aon;Ab;a5:;LEAL	20(CX), R12;Dz;AeP;CMPL	R12, SI;Yf;LEAL	16(CX), R13;Eh;AeQ;Aqa;Xz;a6:;Nr;Og;Ed;Mk;Cm;a7:;Aqb;Acx;Bv;MOVQ	(DX)(CX*1), CX;LEAL	36(BX), DI;MOVQ	CX, (DX)(DI*1);Az1;MOVL	R13, SI;a8:;Ark;Avb;LEAL	72(BX), CX;MOVL	(DX)(CX*1), DI;Cl;En;Ar;Bp;a9:;LEAL	108(BX), DI;MOVL	(DX)(DI*1), R8;AgN;JCS	aa;LEAL	112(BX), R9;AeS;ADDL	R9, R8;AgN;AaY;Ar;Bp;aa:;AsO;MOVQ	$0, (DX)(DI*1);Ar;Bp

TEXT ·Fn229(SB), $104-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ds;Zj;Yp;Qi;LEAL	112(BX), R10;MOVL	(R10)(R8*1), CX;LEAL	32(BX), R11;Ac5;LEAL	108(BX), R13;SUBL	(R8)(R13*1), R12;AgC;Lb;LEAL	72(BX), R15;LEAL	84(BX), DX;MOVL	(DX)(R8*1), DX;MOVL	(R15)(R8*1), DI;SUBL	R12, CX;CMPL	DX, $3;Sn;SHLL	$2, DX;ADDL	$22107172, DX;Bp;a1:;LEAL	88(BX), DX;a2:;Cw;Agq;Ff;Bh;Bf;Cf;Gm;Aa5;AdR;Ca;Fd;Aas;MOVQ	(R8)(SI*1), DX;Aan;AoP;CMPQ	DX, R8;Rj;AiR;Adk;Ado;Adq;Au2;Ox;Aja;LEAL	(R12)(DI*1), R9;Lo;Cq;Kd;At;Uq;Au;Ee;MOVQ	32(SI), R8;Kx;LEAL	116(R9), R10;Avg;MOVQ	168(SI), R12;MOVL	AX, (R8)(R10*1);Azd;AmE;CMPL	R15, $3;JLS	a3;Zz;Dw;a3:;Ap8;Ef;Zz;Dw;a4:;Adc;MOVL	(R13)(R8*1), CX;Aig;MOVL	CX, (R8)(R13*1);LEAL	80(R9), R13;ADDQ	R8, R13;MOVLQSX	(R13), R13;LEAL	76(R9), R15;LEAL	36(R9), AX;MOVQ	(R8)(AX*1), AX;Tm;LEAL	-8(DI), DX;DECQ	R12;MOVL	(R15)(R8*1), BX;MOVQ	AX, (R8)(DX*1);MOVQ	R12, 168(SI);Awi;CMPQ	R8, R13;Vf;Awf;SHLQ	$4, R13;MOVQ	(R13)(R8*1), AX;MOVQ	8(R13)(R8*1), DX;MOVQ	Ty7(SB), R8;CMPQ	AX, R8;Le;Wi;AwA;Ai6;ADDL	$-8, DI;ADDL	$112, R9;Jr;AnC;At;Uq;Au;AjG;Awc;MOVQ	168(R8), R10;Mf;MOVL	AX, (R9)(R11*1);Tp;MOVL	(R12)(R9*1), CX;Bw;Em;Jb;Da;a5:;MOVL	$0, (R9)(R11*1);Jb;LEAL	100(DI), SI;AtQ;LEAL	104(DI), R11;MOVL	SI, (R9)(R11*1);Bc;a6:;LEAQ	-1(R10), SI;MOVQ	SI, 168(R8);MOVQ	48(R8), SI;Awq;CMPQ	SI, R9;Rg;MOVQ	40(R8), SI;Ajn;Bat;Awm;MOVQ	Ty4(SB), BX;Rc;Ji;Bu;Iw;Fr;At;Bt;Au;Ee;MOVQ	32(SI), R8;MOVQ	168(SI), R12;Hr;MOVL	AX, (R8)(R9*1);AbZ;MOVL	(R10)(R8*1), R13;a7:;Ap8;Fx;MOVL	$1, (R8)(R9*1);a8:;Jr;AeY;MOVQ	R12, SI;Er;a9:;Ex;AlI;LEAL	116(BX), CX;MOVL	$1, (R8)(CX*1);aa:;Hu;Bf;Ac;ab:;Ek;Aq;Ap;ac:;Ao;ad:;Gl;Aq;Ap;ae:;Ao;af:;Bi;Gl;Aq;Ap;ag:;Ao;Cx

TEXT ·Fn23(SB), $136-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Bw;JEQ	ai;Dh;Ya;LEAL	-8(BX), DI;Br;An1;Aot;MOVLQSX	DI, R8;Fp;Ug;Op;Ad0;MOVLQSX	R10, R8;MOVLQSX	R9, R11;ADDQ	R8, R11;LEAL	4(R11), R12;MOVL	R12, 72(SP);SHRQ	$5, DI;MOVLQSX	DI, R15;ADDQ	R8, R15;Apn;Afp;Ex;SUBL	R10, BX;Uu;AsI;CMOVLCS	R13, R12;Aco;AuN;CMOVLHI	R12, R10;AgH;AbI;CMOVLCS	R15, R13;CMPL	R13, $32768;So;ADDL	$65539, R13;SHRL	$16, R13;DECL	R13;App;Ao8;Xv;Eh;LEAQ	(R13)(R13*1), R13;LEAQ	1(R13), R13;Cs;Yu;Yv;BSRQ	R13, R13;ADDQ	$-32, R13;NEGQ	R13;ADDL	$-32, R13;NEGL	R13;Eh;AbH;Nw;Sd;AaJ;AaG;Ab3;AaE;Aax;Gs;Op;AaC;Akw;Vc;Qf;Us;Pd;Lm;Ci;a1:;Xv;Cs;Yu;Yv;AaJ;AaG;Ab3;Dp;Fh;Qf;Us;Ci;a2:;DECL	R13;AaE;Aax;Cs;Gs;Nw;Sd;Aac;Yu;Yv;AaJ;AaG;Ab3;AaE;Aax;Gs;Op;AaC;CMPL	R15, R10;Vc;Qf;Us;Pd;Lm;a3:;Vb;AhA;a4:;CMPL	R10, R12;Aa1;AuV;a5:;AuT;Auh;LEAL	-1(R10), R11;Ch;Aey;Aez;Ad9;AaH;Ab4;Ei;Ez;Sg;Dm;a6:;Ajx;Xb;LEAL	-29(R11), R13;NEGL	R13;CMPL	R13, $13;AaY;LEAL	-32(R11), R10;Aax;Bbd;LEAL	(R11)(R13*4), R11;Ch;MOVL	(SI)(R11*1), BX;Cs;Gs;Iq;Agi;Dh;En;MOVQ	·_consts+24(SB), R10;LEAL	(R10)(R13*4), R10;Cs;Al5;MOVWLZX	R11, CX;Bw;Dq;ADDL	R11, R12;MOVL	R12, (SI)(R10*1);Pd;Abq;Nc;MOVL	R11, R10;Dm;a7:;AiK;AoB;Lh;Ea;Py;Aa;Aj;Akm;Bl;Bq;Qo;Hj;Bm;Fx;Cu;Pd;Pf;Aal;Aaj;Nc;Lm;Ud;Sg;Jc;Abq;Dm;a8:;MOVQ	·_consts+24(SB), DI;To;LEAL	(DI)(R8*4), DI;Br;Oc;ADDL	AX, R8;Anu;Pd;Pf;Aal;Aaj;Nc;Lm;Afd;Ud;Jc;Ab;Abq;Dm;a9:;LEAL	(BX)(R12*1), R10;LEAL	-4(R10), R10;Cs;Ac4;AuG;Pd;Nc;Qg;Abq;Dm;aa:;Lh;Ea;LEAL	65539(R10), BX;SHRL	$16, BX;Aa;Aj;Akm;Bl;Bq;Do;Aod;Pd;Abq;Pf;Aal;Aaj;Nc;Lm;Afd;Ab;ab:;Dp;Ol;AnN;Up;Acq;CMOVLCS	R9, DI;Cl;Nt;Af3;Wh;AoL;Sg;JMP	ao;ac:;Ap7;Ri;ad:;Of;AcY;Al;Bc;Av;Ac;ae:;AnL;Acf;Yi;af:;Az;Al;Arw;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Mb;Of;AcY;Bc;Hy;ag:;Abf;Gg;Dv;AjT;AjP;AfP;Xj;ah:;Ry;Av;Ac;ai:;Dh;AcA;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;aj:;Al;Bc;Av;Ac;ak:;AcM;Bv;MOVQ	88(SP), BX;ANDL	$31, BX;Ke;SHLQ	$5, DI;ORQ	DI, BX;AfP;Al;Wm;Av;Ac;al:;JCS	am;MOVL	R12, R15;am:;LEAL	-1(R15), DI;Br;Ta;Te;Sj;Qy;Sc;LEAL	-29(DI), R10;Aax;CMPL	R10, $13;JCS	an;LEAL	65539(R15), DI;AjV;Sl;Ba5;Br;Ta;Te;Sj;Qy;Sc;Sh;Mr;LEAL	(R10)(DI*4), R10;Cs;AtI;Ec;Vn;Ab7;SHLL	$16, R11;LEAL	(R11)(BX*1), R11;LEAL	-4(R11), R11;Ch;AuG;Ba5;LEAL	(R10)(DI*4), DI;Br;MOVL	BX, (SI)(DI*1);Yi;an:;Sh;Mr;Bbd;LEAL	(R11)(R10*4), R11;Ch;AtJ;Fz;Ia;Qw;AqA;Aq1;Br;Ane;Bbb;LEAL	(DI)(R10*4), DI;Br;MOVL	BX, (SI)(DI*1);Yi;ao:;Az;Bk;JGE	ap;Ne;Bg;Aa;Ag;Ae;Af;Pd;Abq;Ajc;Lj;Ab0;Aaj;Gr;Nc;Lm;Be;Ab;ap:;LEAL	(R10)(CX*1), R11;Ch;Asy;LEAL	(R10)(R8*1), R13;Eh;MOVB	R11B, (SI)(R13*1);Re;Aeg;JHI	ao;Ap7;Ri

TEXT ·Fn230(SB), $72-12
Ai;Ah;Ak;Ga;Ul;Ax;Gl;Aa;Ag;Ae;Af;Ad;Uc;Ab;a0:;Wu;Ae0;LEAL	-16(DI), R10;Qi;LEAL	120(BX), R10;MOVB	$0, (R9)(R10*1);Abd;MOVW	$0, (R9)(R10*1);LEAL	40(BX), R10;Al4;LEAL	52(BX), R11;MOVL	R10, (R9)(R11*1);LEAL	32(BX), R10;MOVQ	(R10)(R9*1), R11;LEAL	44(BX), R12;BaL;MOVQ	·_consts+200(SB), R11;MOVQ	(R11)(R9*1), R11;LEAL	56(BX), R12;BaL;MOVQ	·_consts+208(SB), R11;Atp;LEAL	64(BX), R12;AzU;LEAL	104(BX), R11;MOVL	(R11)(R9*1), R12;LEAL	100(BX), R13;MOVL	(R13)(R9*1), R15;AgI;Em;Am5;LEAL	112(BX), R12;MOVL	(R12)(R9*1), R15;Pm;Fh;MOVL	(R10)(R9*1), CX;LEAL	108(BX), R10;MOVL	CX, (R9)(R10*1);LEAL	80(BX), R10;ADDQ	R9, R10;AiY;LEAL	76(BX), R15;LEAL	36(BX), DX;MOVQ	(DX)(R9*1), DX;LEAL	-8(DI), SI;Ma;MOVL	(R15)(R9*1), R15;MOVQ	DX, (R9)(SI*1);Eq;Ii;Aqp;Ps;Ih;Agh;Bar;BaA;MOVQ	Ty7(SB), R8;Acu;Ez;Ob;AuY;AbF;Ai6;ADDL	$-8, DI;Arl;Aae;At;Uq;Au;AjG;Awc;Ad;Alh;MOVQ	168(R8), R11;AzG;Vx;MOVL	(R12)(R9*1), R12;El;Db;AhD;Vz;AhO;Zh;MOVL	DX, (R9)(SI*1);a1:;Fr;Tm;AwC;a2:;LEAL	116(BX), DX;AhO;He;Ed;LEAQ	-1(R8), CX;Ea;Aa;Aj;CALL ·Fn229(SB);Ab;Wu;Ga;Ad;Tm;a3:;ArM;Cw;AhO;He;Fm;Kc;AhO;CMPL	DX, $65279;Fl;Td;Al;Cy;Aa;Aj;Am;CALL ·Fn226(SB);Ba;Aof;Qn;Bi;Ad;Tm;a4:;LEAL	124(BX), CX;MOVL	$0, (R9)(CX*1);LEAL	128(BX), CX;MOVB	$1, (R9)(CX*1);a5:;Afk;Eq;Ac;a6:;Ev;Gl;Aq;Ap;a7:;Ao;Cx

TEXT ·Fn231(SB), $0-16
Ai;Ah;Ak;As;Ni;Ar5;Atb;Eb;Ed;Ar6;MOVL	(AX)(DI*1), R8;Cz;De;LEAL	104(BX), SI;Vr;LEAL	100(BX), R8;Ama;Ra;Ew;Eb;Ew;ArN;AlT;LEAL	68(BX), R9;AqU;SHLL	$3, SI;Apq;LEAL	16(SI), R9;MOVL	(R9)(AX*1), R9;Sk;Bs;a0:;LEAL	40(BX), SI;Vr;Avh;Ak2;AvE;MOVQ	SI, (AX)(DX*1);Bp;a1:;LEAL	-4(SI), DI;Br;AlS;AjY;Cn;AvE;LEAL	60(BX), R8;MOVQ	SI, (AX)(R8*1);MOVL	DI, (AX)(DX*1);a2:;Atb;a3:;LEAL	44(BX), DX;Ac1;CMPL	DX, SI;Aa4;LEAL	44(BX), DX;LEAL	56(BX), SI;Ar6;AlS;Alf;MOVL	DI, (AX)(R8*1);Cn;AvE;Cw;MOVQ	SI, (AX)(DX*1);a4:;Kc;As1;ADDL	$32, BX;Bv;MOVL	(AX)(CX*1), SI;CMPL	DX, $-1;Vm;MOVL	$5, DI;CMOVLEQ	DI, DX;ADDL	(AX)(BX*1), DX;AgM;JCC	a5;Ana;a5:;Ac

TEXT ·Fn232(SB), $0-20
Ai;Ah;Ak;Ex;Ace;AcZ;Av;Ac

TEXT ·Fn233(SB), $0-20
Ai;Ah;Ak;Fv;Kc;Ad4;MOVL	(CX)(BX*1), BX;MOVQ	(CX)(BX*1), BX;AeN;BTL	$0, BX;Ok;Ad4;MOVL	(BX)(CX*1), CX;Cm;a0:;SHRQ	$56, BX;MOVQ	BX, CX;a1:;LEAL	(CX)(DX*1), AX;Av;Ac

TEXT ·Fn234(SB), $0-16
Ai;Ah;Ak;As;Ni;Oy;As1;AaL;Ok;LEAL	12(DX), SI;LEAL	8(DX), DI;AaF;MOVL	(AX)(SI*1), SI;AlS;Ac1;Cm;a0:;LEAL	5(CX), R8;MOVBLZX	(R8)(AX*1), DI;Aet;LEAL	6(CX), R9;MOVBLZX	(R8)(AX*1), SI;MOVBLZX	(R9)(AX*1), DX;ANDL	$15, DI;a1:;LEAL	20(BX), R8;MOVL	CX, (AX)(R8*1);Ag7;MOVL	CX, (AX)(R8*1);Arm;MOVL	$0, (AX)(CX*1);Vi;MOVL	SI, (AX)(CX*1);Ak9;MOVL	DI, (AX)(CX*1);Ex;Ana;Ac

TEXT ·Fn237(SB), $120-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Ay;Ae0;LEAL	-32(DI), R8;Jl;ADDQ	·_consts+216(SB), SI;Cp;Tc;Kj;Nk;Gc;Pu;Nj;Cr;AbW;Qq;AjE;Rc;En;Wh;Qj;Bu;Py;MOVL	$1352, CX;At;Bt;Au;AmU;Ee;DECQ	168(SI);Iw;Jr;Aa;Aj;CALL ·Fn220(SB);Ab;Ay;Lr;To;LEAL	1200(R8), R9;MOVL	$0, (SI)(R9*1);LEAL	1192(R8), R10;Bae;MOVQ	·_consts+152(SB), R11;Agv;Cp;Gn;Gk;Kg;Kq;On;Jo;Cr;MOVQ	(SI)(DI*1), R11;Lw;Qu;Acs;Hq;Ave;AuM;Dc;MOVL	$64, BX;At;Ct;Au;Bq;Do;Jn;Abw;Afb;Ail;MOVL	$4, (SI)(R8*1);BaW;Hg;Cp;Gn;AfT;Awg;Kq;Yf;Awd;Cr;AdE;Lw;Qu;Uv;Fm;Bu;Cu;MOVL	$256, BX;At;Bt;Au;Bq;Do;Jn;Ot;LEAL	1172(BX), R8;AbU;LEAL	1164(BX), R8;MOVQ	$137438953472, R9;MOVQ	R9, (SI)(R8*1);LEAL	1160(BX), R8;Afb;LEAL	1180(BX), R8;Zb;Ahr;AdS;Acc;MOVL	BX, 84(SP);Cu;Aa;Aj;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn238(SB);Bl;Bq;Do;Wb;LEAL	1347(DI), R8;LEAL	1344(DI), R9;LEAL	1268(DI), R10;LEAL	1204(DI), R11;LEAL	1156(DI), R12;LEAL	1276(DI), R13;LEAL	1284(DI), R15;LEAL	1300(DI), DX;LEAL	1288(DI), BX;MOVL	BX, 92(SP);LEAL	1184(DI), BX;MOVL	BX, 88(SP);LEAL	1308(DI), BX;MOVL	BX, 80(SP);ADDL	$1316, DI;Am6;Lj;LEAL	-16(DI), BX;Aio;LEAL	-8(DI), BX;ADDL	$-24, DI;AbC;Iu;Br;MOVQ	168(CX), CX;Zb;MOVL	$0, (SI)(R9*1);Bae;MOVQ	$0, (SI)(R11*1);MOVL	AX, (SI)(R12*1);MOVQ	$0, (SI)(R13*1);MOVL	$0, (SI)(R15*1);Ai4;Ail;AbU;Abw;Zb;Abv;AbU;Oa;AbU;Kv;AbU;MOVQ	$0, (SI)(BX*1);MOVQ	$0, (SI)(DI*1);Ln;AbU;Ab;Os;Abc;Hu;AyY;Dp;Bs;Acg;Mu;AiC;INCL	(SI)(DX*1);a1:;It;LEAL	-24(DX), R10;Cs;Al5;Ei;Du;BTL	$0, R11;Ns;Ch;INCL	(SI)(R11*1);a2:;Xb;MOVQ	R10, 96(SP);Zl;LEAL	1248(R11), R12;Dz;Azl;Se;De;Tx;MOVQ	(R12)(SI*1), DX;LEAL	-8(R8), DI;MOVQ	DX, (SI)(DI*1);LEAQ	-1(CX), DX;Al;AcM;AmP;Aa;Aj;Am;Np;Ab;Ay;Mp;It;Pf;Ll;Ajp;Zl;a3:;LEAL	1256(R11), R8;MOVL	(R8)(SI*1), R12;El;Ef;MOVL	R8, 92(SP);LEAL	1256(R11), DX;Cw;MOVQ	(DX)(SI*1), DX;Ke;MOVQ	DX, (SI)(DI*1);LEAQ	-1(CX), DX;Al;AmP;Fj;Aa;Aj;Am;Np;Ba;Cv;MOVQ	168(DX), CX;Bi;It;Pf;Ail;Ajp;Zl;a4:;LEAL	1264(R11), BX;MOVL	$0, (SI)(BX*1);MOVQ	(SI)(DI*1), BX;LEAL	1248(R11), DI;MOVQ	BX, (SI)(DI*1);MOVQ	(SI)(R10*1), BX;MOVQ	BX, (SI)(R8*1);Tt;Ea;MOVL	R11, AX;Fn;Ac;a5:;Aq;Ap;a6:;Ao;a7:;Nn;Aq;Ap;a8:;Ao;a9:;Ek;Aq;Ap;aa:;Ao;Cx

TEXT ·Fn239(SB), $80-24
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Ge;AbR;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;Ds;Zj;Yp;Qi;Cn;MOVL	(SI)(R8*1), R11;Ei;Bs;BTL	$0, R11;Mu;Ch;INCL	(R8)(R11*1);a1:;Br;Ac0;Ei;Du;BTL	$0, R11;Ns;Ch;INCL	(R8)(R11*1);a2:;Adv;Af5;MOVQ	DI, 56(SP);LEAL	1248(BX), R11;Ch;Ac5;El;De;Aiy;MOVQ	(R11)(R8*1), SI;LEAL	-8(R9), DI;MOVQ	SI, (R8)(DI*1);Az;Al;Acc;LEAL	-8(R9), CX;Aa;Aj;Am;Np;Ab;Ds;Bj;An;Ad;Rv;Ha;AeX;Vv;a3:;LEAL	1256(BX), R11;Ac5;El;Ef;Adn;LEAL	1256(BX), SI;Cn;MOVQ	(R8)(SI*1), SI;Adm;MOVQ	SI, (R8)(DI*1);Az;Al;Acc;Gs;Aa;Aj;Am;Np;Ba;AdI;Gi;Bi;An;Ad;Ha;AeX;Lk;Cq;Rv;a4:;LEAL	1264(BX), R10;AzJ;MOVQ	(R8)(SI*1), CX;ADDL	$1248, BX;MOVQ	CX, (R8)(BX*1);MOVQ	(R8)(DI*1), CX;MOVQ	CX, (R8)(R11*1);Hu;Al;Ac

TEXT ·Fn24(SB), $72-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Df;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Dv;Kw;IMULQ	SI, BX;Gv;SHRQ	$32, SI;Eb;Fl;MOVQ	BX, 48(SP);Az;Al;Ad4;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Db;Of;AcY;AfG;Bc;Bp;a1:;Abf;AfG;Lp;SHLQ	$5, R8;ORQ	$4, R8;MOVQ	R8, (SI)(CX*1);Xj;a2:;Bm;De;AoN;Aub;Ar;Dw;a3:;Bc;Cg;a4:;Fv;ADDQ	·_consts+16(SB), CX;MOVL	$48, (CX);Al;Bc;Av;Ac;a5:;AdN;Av;Ac;a6:;LEAL	(CX)(AX*1), R8;By;AcT;Po;a7:;Dj;Cd;JGE	a8;AbA;Bi;Aa;Ag;Ae;Af;Ah6;Ba;Lt;AfG;Cb;MOVL	44(SP), AX;a8:;Ik;Ez;Cg

TEXT ·Fn240(SB), $96-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ds;LEAL	48(BX), R9;Tj;Dp;Bs;ADDL	$148, R10;INCL	(R8)(R10*1);a1:;Ro;Abd;Wi;Ac3;Ei;Du;Kc;AfY;LEAL	52(BX), R11;Ob;Ak3;Zw;Hw;Qx;In;a2:;AyP;Lo;Alj;Ac5;Aty;El;Fm;Rz;Ob;Dh;Ed;MOVQ	·_consts+152(SB), R12;Akd;Ff;Bh;Bf;Cf;Gm;Pu;Ca;Fd;Ai8;Lv;Qu;Aem;En;Dc;MOVL	$256, BX;At;Ct;Au;Bq;Do;Jn;Cj;a3:;MOVQ	·_consts+160(SB), R12;Akd;Ff;Bh;Bf;Cf;Gm;On;Ca;Fd;Ai8;Lv;Af6;Xu;Hq;Bu;MOVL	$256, CX;At;Bt;Au;Ee;Ky;Mq;Js;Dl;Qr;a4:;Or;MOVL	$8, (SI)(DX*1);Adb;MOVL	(SI)(DX*1), BX;Mg;AuC;Hn;Dl;Hb;Ain;Cu;Ex;Mj;Da;a5:;Ar;a6:;MOVL	BX, (R8)(DI*1);Ard;MOVL	DX, (R8)(R10*1);Xg;AkI;MOVL	(R8)(R9*1), DI;Cw;MOVL	DI, (R8)(DX*1);AkI;LEAL	4(DX), DX;Cw;AvB;AkI;LEAL	12(DX), DX;Cw;AvB;AkI;LEAL	20(DX), DX;Cw;AvB;LEAL	(CX)(BX*1), CX;LEAL	28(CX), CX;Bv;AlI;Bf;Ac;a7:;Od;Aw;Aq;Ap;a8:;Ao;a9:;Od;Aq;Ap;aa:;Ao;ab:;Lj;ADDL	$32, DI;Tn;Ad;Mg;Na;Ajw;MOVL	SI, R12;Ww;Uf;Nb;ac:;Anj;Wh;Bh;Cc;JGE	ad;Aas;Aw;Aa;Ag;Ae;Af;Tn;Ww;Lj;Oc;Na;Bx;Ab;ad:;Ame;MOVL	(R8)(R11*1), R8;Bh;Bf;LEAL	(DI)(DX*1), BX;Pc;Aa;Aj;Am;Bb;Aci;Ab;Bz;Ir;Jf;To;AhV;Ty;CMPL	R9, SI;JHI	ab;Ad;Mg;Ajw;Uf;Nb;Bp

TEXT ·Fn243(SB), $120-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;AmF;MOVL	CX, 80(SP);LEAL	-80(CX), R8;AbK;Jl;LEAL	1184(BX), R9;AhX;Dd;Bs;LEAL	1288(BX), R10;Al3;Dp;Bs;ADDL	$116, R9;AhX;Dd;Bs;Bh;Bf;Cf;MOVLQSX	R9, DI;Dt;JLS	al;Ca;Dg;MOVQ	(SI)(DI*1), R9;Lw;Hv;Gc;St;Dc;Pa;At;Ct;Au;Ab;Ej;Ce;AmN;Ad;Kv;a1:;LEAL	1288(BX), DX;AhB;LEAL	1304(BX), DX;Atc;Dd;Du;AuB;LEAL	1304(BX), DX;Cw;AnU;LEAL	-40(CX), R8;MOVQ	DX, (DI)(R8*1);Ip;Al;Acc;ADDL	$-40, CX;Aa;Aj;Am;Np;Ab;Ej;Ce;Adg;Avz;AmN;Ad;Kv;a2:;LEAL	1280(BX), DX;Avz;LEAL	1272(BX), DX;AhB;LEAL	-8(CX), DX;AhB;AqW;MOVQ	$0, (DI)(R9*1);LEAL	32(BX), R10;Ato;Ei;Ef;MOVL	(DI)(DX*1), DX;LEAL	-48(CX), R11;MOVL	DX, (DI)(R11*1);MOVQ	(R9)(DI*1), DX;LEAL	-56(CX), R9;MOVQ	DX, (DI)(R9*1);LEAL	-56(CX), DX;Cw;MOVL	(DI)(DX*1), R9;MOVL	(R10)(DI*1), R12;AaO;De;LEAL	124(BX), R9;AsN;LEAL	128(BX), R9;MOVB	$0, (DI)(R9*1);a3:;LEAL	32(BX), R9;MOVL	(DI)(R11*1), R11;LEAL	40(BX), R12;AzR;AnU;Ck;MOVQ	DX, (DI)(R9*1);LEAL	68(BX), DX;LEAL	100(BX), R11;Al6;AhN;Ei;Mv;Xb;Aiz;Auy;Ob;MOVL	(DI)(R9*1), R9;Tx;Qx;MOVL	DX, R13;Fs;a4:;LEAL	1156(BX), CX;MOVL	(CX)(DI*1), BX;Ash;Ea;Aa;Aj;CALL ·Fn240(SB);Ab;Fv;AmO;LEAL	-32(DX), SI;LEAL	-24(DX), DI;Aq4;LEAL	-72(DX), R9;LEAL	-72(DX), R10;Cs;Aji;AnP;MOVQ	$0, (CX)(DI*1);Avy;MOVQ	$0, (CX)(R9*1);Qe;LEAL	-16(SI), DI;Afk;MOVL	(R10)(CX*1), R8;Cz;Em;Akk;Xy;By;INCL	(CX)(R8*1);a5:;Aq4;By;MOVL	(R8)(CX*1), R9;Dd;Fk;BTL	$0, R9;Acw;Ck;INCL	(CX)(R9*1);a6:;Wp;MOVQ	R10, 96(SP);AdR;Ad;LEAL	1248(BX), R9;Ck;Azv;El;Dq;AbC;MOVQ	(R9)(CX*1), DX;LEAL	-8(SI), DI;Awu;Asf;Al;Acc;LEAL	-8(SI), CX;Aa;Aj;Am;Np;Ab;Fv;Aji;AmO;Ad;Ou;Nz;AdK;Ajp;a7:;LEAL	1256(BX), R9;Azv;El;Im;MOVL	R9, 84(SP);LEAL	1256(BX), DX;Cw;AvF;Oz;MOVQ	DX, (CX)(SI*1);Asf;Al;Acc;Ec;Aa;Aj;Am;Np;Ab;Fv;Aji;AmO;Ad;Ou;AdK;Zp;Ajp;a8:;LEAL	1264(BX), DI;MOVL	$0, (CX)(DI*1);MOVQ	(CX)(R10*1), DI;LEAL	1248(BX), R10;MOVQ	DI, (CX)(R10*1);MOVQ	(CX)(R8*1), DI;MOVQ	DI, (CX)(R9*1);Nh;LEAL	1204(BX), SI;AtD;Cl;Lb;MOVL	SI, 84(SP);LEAL	1204(BX), DX;Cw;AvF;Ae5;Wq;Awu;Asf;Al;Acc;Gy;Aa;Aj;Am;Np;Ba;Aoe;MOVQ	168(DX), R11;At6;AnP;Bi;AmO;Ad;a9:;LEAL	1350(BX), SI;MOVB	$0, (CX)(SI*1);LEAL	1296(BX), SI;MOVL	$0, (CX)(SI*1);LEAL	1348(BX), SI;MOVW	$0, (CX)(SI*1);LEAL	1332(BX), SI;AnP;LEAL	1324(BX), SI;AnP;ADDL	$1340, BX;MOVL	$0, (CX)(BX*1);Tt;Af0;Ac;aa:;LEAL	104(BX), R9;AzS;LEAL	(R11)(R11*2), R9;LEAL	(DX)(R9*8), R11;LEAL	-16(R11), R11;Ch;MOVQ	(DI)(R11*1), R11;LEAL	72(BX), R12;MOVL	$0, (DI)(R12*1);LEAL	(DX)(R9*8), DX;AcL;Cw;MOVL	(DI)(DX*1), DX;ArP;MOVQ	R11, (DI)(R9*1);AzN;LEAL	108(BX), DX;Avz;Vm;ab:;Ow;AsN;LEAL	116(BX), R9;MOVL	DX, (DI)(R9*1);Cj;ac:;ADDL	$24, DX;ad:;Bh;Cc;JGE	ae;AbF;AuA;Aw;Aa;Ag;Ae;Af;AmN;Adb;Ad;Pf;Kv;Ll;Tq;Na;Vx;Aib;Bx;Ab;ae:;LEAL	20(DX), R15;Eg;Azq;Aek;Rh;LEAL	16(DX), R8;By;Amd;AkC;JCS	ag;Kv;af:;Uz;CMPL	R11, R12;Hz;Anp;Er;ag:;AkD;JCS	ah;Cw;AnU;LEAL	36(BX), R11;MOVQ	DX, (DI)(R11*1);MOVL	R8, (DI)(R10*1);Ht;ah:;AkS;MOVL	R12, (DI)(DX*1);LEAL	72(BX), DX;As7;Cz;Px;Kv;Fo;Dm;ai:;LEAL	108(BX), R8;AhL;Mt;JCS	aj;LEAL	112(BX), R11;Al6;ADDL	R11, R10;Mt;JCC	aj;Kv;Fo;Dm;aj:;AhB;Afv;Kv;Fo;Dm;ak:;Ev;Aw;Aq;Ap;al:;Ao;Cx

TEXT ·Fn244(SB), $104-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ds;AcN;Tj;Dp;Db;Ex;Hm;Bp;a1:;MOVQ	·_consts+224(SB), DI;No;Di;Bh;Bf;Cf;Dt;Yg;Ca;Dg;AbV;Ep;Hv;Fe;Su;Adw;Dc;Pa;At;Ct;Au;Ab;Ds;Pd;LEAL	20(CX), SI;Lr;MOVL	$0, (R8)(SI*1);Ou;AvD;a2:;LEAL	24(CX), SI;MOVL	(SI)(R8*1), BX;Dh;De;Ba0;Jt;Ff;Gn;Gk;Kg;AgO;AcG;Jo;Fd;Afy;AfJ;AdU;Uw;Yl;Wp;Dc;At;Ct;Au;Ab;Ds;Pd;LEAL	32(CX), SI;Lr;MOVL	$0, (R8)(SI*1);Ou;AvD;a3:;LEAL	48(CX), DX;Ath;LEAL	36(CX), DX;Anb;LEAL	52(CX), SI;Wp;MOVL	(SI)(R8*1), SI;LEAQ	-1(DI), R8;Eq;Ft;Wq;Aa;Aj;Am;Bb;ApM;Ab;Bz;Ad;Abe;Ac8;Gu;Cz;Dq;AiU;Fi;Aas;Ar;Hw;Cg;a4:;Zk;ADDL	$32, CX;Oc;Aop;Wq;Ad;Ae5;a5:;Aiu;Air;Oj;Aca;Yb;Aar;Kk;Aa;Ag;Ae;Af;Zk;Wz;Oc;AfO;Ab;a6:;MOVL	(DX)(R8*1), SI;Oa;MOVL	(DX)(R8*1), DI;Asg;Al;LEAL	(CX)(SI*1), BX;Ae2;Aa;Aj;Am;Bb;Aci;Ab;Bz;MOVL	56(SP), SI;Jf;Kv;AhV;Dn;CMPL	R9, SI;Ye;Afs;Aop;Ad;a7:;AhC;Ak4;AtF;Cl;Im;Wp;Ahh;MOVL	(R8)(DX*1), R10;Dp;Vc;AbK;Ar;Hw;Fw;a8:;Ic;Abl;Cl;Lb;Aw4;Agq;Ff;Oj;Kj;Nk;Acu;Pv;Nj;Fd;Bas;BaB;MOVQ	Ty1(SB), R8;Aql;Hz;Aat;Dc;Gx;At;Ct;Au;Ab;Bz;Gu;Ad;Ph;a9:;Ahj;AsP;AvA;MOVQ	·_consts+224(SB), SI;Akb;Cp;LEAQ	-1(R9), DI;Gk;Kg;Kq;Nu;Jo;Cr;Ql;Lw;Hv;Fe;Kr;Dc;At;Ct;Au;Ac;aa:;Fr;Aw;Aq;Ap;ab:;Ao;ac:;Ek;Gl;Aq;Ap;ad:;Ao;ae:;ADDQ	·_consts+224(SB), DX;MOVLQSX	(DX), R8;Oj;Kj;Nk;Acu;Sp;Nj;Fd;Bas;BaB;MOVQ	Ty1(SB), R8;Aql;Mb;Dc;Gx;At;Ct;Au;Ab;Fv;Ce;af:;Ad;LEAL	44(BX), DI;MOVL	$0, (CX)(DI*1);Aii;MOVQ	$0, (CX)(DI*1);Jq;AoO;Dk;ag:;Ek;Gl;Aq;Ap;ah:;Ao;ai:;Mz;ADDL	$4, R10;Ad;Lp;Jq;Gy;Adm;Ou;aj:;Ox;Afj;Oj;Aca;JGE	ak;Aar;Kk;Aa;Ag;Ae;Af;Is;Wz;Ad;Ou;Iu;Kv;AfO;Ab;ak:;Ay2;ADDL	DI, R10;Cs;BaZ;ADDQ	DX, R11;AiZ;Oj;Al1;Kj;Nk;CMPQ	R9, R11;JLS	an;Nj;AjS;MOVQ	(R11)(R9*1), R12;MOVQ	8(R11)(R9*1), DX;MOVQ	Ty1(SB), R9;CMPQ	R12, R9;AcI;Dc;Pa;At;Ct;Au;Ab;Fv;Vy;Jf;Ae4;As6;Gu;Ra;JHI	ai;Wc;Cn;Amg;Dh;Vg;Oe;Dx;al:;Ou;Jq;Lo;Ad;Gp;am:;Od;Kk;Aq;Ap;an:;Ao;ao:;Ev;Ey;Aq;Ap;ap:;Ao;aq:;Fr;Aw;Aq;Ap;ar:;Ao;Cx

TEXT ·Fn245(SB), $88-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Vq;Dd;Bs;Xd;Abd;MOVL	(DI)(R10*1), R11;Ei;Fk;Mi;Ar;Fo;Dm;a1:;Oo;Vq;Dd;Fh;Jp;Hn;Ci;a2:;AoR;Ags;Di;Bh;Bf;Cf;Dt;Pr;Ca;Dg;Mm;Ep;Hv;Gw;Fl;Qj;Dc;Kd;At;Ct;Au;Bq;Do;Jb;ADDL	$20, DI;Av7;AhE;Iu;MOVQ	$0, (SI)(DI*1);a3:;AoD;Ac;a4:;Ek;Aw;Aq;Ap;a5:;Ao;a6:;ADDQ	·_consts+224(SB), DI;Di;Bh;Bf;Cf;Dt;Pt;Ca;Dg;Mm;Ep;Hv;Gw;Fx;Dc;Kd;At;Ct;Au;Ab;Fv;Ce;a7:;Ad;Yt;MOVL	$0, (CX)(R8*1);Gj;Avy;Pi;Cm;a8:;Ek;Aw;Aq;Ap;a9:;Ao;aa:;Mf;Aj2;Ad;Gj;Adi;Pi;Mk;Aai;Oe;ab:;Adj;Zw;Bh;Cc;AcC;Rz;Aw;Aa;Ag;Ae;Af;Tn;It;Ad;Hb;Gj;Mz;Bx;Ab;ac:;AhM;ADDL	CX, R9;Ck;BaZ;ADDQ	DI, R11;AiZ;Bh;MOVL	(DI)(R9*1), DI;Bf;Cf;CMPQ	SI, R11;Rh;Ca;AjS;MOVQ	(R11)(SI*1), R9;MOVQ	8(R11)(SI*1), SI;MOVQ	Ty1(SB), R11;CMPQ	R9, R11;Io;AdF;Gx;Cq;At;Ct;Au;Ab;Fv;Vy;Jf;Iu;As6;Gu;Ra;AcD;Rv;Amg;Dh;Le;Oe;Dw;ad:;Hn;Oe;Pi;Ow;Ad;Da;ae:;Ev;Aoz;Aq;Ap;af:;Ao;Cx

TEXT ·Fn246(SB), $48-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Lh;Ea;Aa;Aj;ApL;Bq;Qo;AbS;ADDL	$1184, SI;Jn;AhC;Rs;Cz;Bs;Iy;Al0;Apc;CMPL	BX, $-3;Sn;Bc;Bp;a1:;Anv;Co;a2:;AfT;Av;Ac

TEXT ·Fn247(SB), $128-20
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Df;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Os;AbK;AcK;Ro;Tz;Hu;LEAL	-12(R8), R11;Adn;Bp;a1:;Bd;Mg;AbD;a2:;Am0;Bh;Cc;Jh;Aww;Aw;Aa;Ag;Ae;Af;An;Ot;Bd;Kv;Mg;MOVQ	104(SP), R10;Lk;Bx;Ab;a3:;LEAL	148(BX), R12;MOVL	(R10)(R12*1), R13;DECL	R13;MOVL	R13, (R10)(R12*1);Ji;LEAL	144(BX), R12;MOVWLZX	(R10)(R12*1), R12;El;Ef;AbG;AaV;JEQ	am;SHLL	$4, R13;LEAL	(BX)(R13*1), DX;LEAL	-16(R8), R13;Ano;LEAL	-8(R8), R15;MOVL	R15, 88(SP);LEAL	-12(R8), R9;MOVL	R9, 84(SP);Ch;Af1;LEAL	-24(R8), BX;MOVL	BX, 80(SP);ADDL	$-24, R8;Anz;Fw;a4:;Fo;a5:;MOVL	DX, 76(SP);ArU;Azi;CMPL	R13, $49;JHI	a9;MOVL	CX, R15;Alk;Am7;Ay3;MOVL	(R10)(R15*1), R9;CMPL	DI, R13;JHI	a8;MOVL	R12, 88(SP);MOVQ	R15, 96(SP);ADDL	DI, DI;INCL	R13;CMPL	R13, DI;CMOVLCS	DI, R13;Ap9;MOVL	$8, DI;CMOVLHI	R13, DI;Aiu;Agf;Dd;Ez;Aw2;Agt;Aak;Bh;Bf;Cf;CMPQ	SI, R9;Sp;Ca;AaB;Bat;MOVQ	8(R9)(SI*1), SI;AwW;CMPQ	R10, R9;Mb;AdF;Gx;Cq;At;Ct;Au;Bq;Do;Jn;Dw;a6:;MOVQ	·_consts+160(SB), R11;ADDQ	R11, R10;AiY;Bh;Bf;Cf;CMPQ	SI, R10;Rh;Ca;Agh;MOVQ	(R10)(SI*1), R11;Bay;MOVQ	Ty5(SB), R10;CMPQ	R11, R10;Io;Aja;Kd;Ec;Cq;At;Uq;Au;Ee;Ky;Mq;Js;Dl;Qr;a7:;Ail;Mf;AzW;Abw;MOVL	(SI)(R8*1), R13;An;Abs;Ot;Lk;AiQ;MOVQ	96(SP), R15;MOVQ	SI, R10;Abz;Dl;Ab;Kv;a8:;MOVL	R9, (R10)(R15*1);LEAL	1(R13), R15;MOVL	R15, (R10)(R12*1);LEAL	(R9)(R13*4), R9;Ck;MOVL	BX, (R10)(R9*1);Er;a9:;MOVQ	·_consts+224(SB), R12;ADDQ	R12, R10;AiY;Bh;Bf;Cf;CMPQ	SI, R10;Pv;Ca;Agh;MOVQ	(R10)(SI*1), R12;Bay;MOVQ	Ty1(SB), R10;CMPQ	R12, R10;Hz;AdF;Cq;At;Ct;Au;Ab;Tz;Ce;An;Abs;Kv;Lk;aa:;He;Db;ab:;Jl;Bf;Ac;ac:;Od;Nm;Aq;Ap;ad:;Ao;ae:;Nn;Nm;Aq;Ap;af:;Ao;ag:;Ek;Kk;Aq;Ap;ah:;Ao;ai:;Wa;ADDL	$-16, CX;AmM;Bd;Zp;AfN;Zs;Aik;Aox;AiQ;Oy;An;Oa;aj:;Anj;Auz;Bh;Cc;JGE	ak;MOVQ	R10, 112(SP);Aw;Aa;Ag;Ae;Af;An;Or;AmM;Bd;Oa;Zp;MOVQ	112(SP), R10;AfN;Zs;Aik;Bx;Ab;ak:;AuD;Bam;AwE;LEAL	8(DX), R12;Bam;MOVQ	R12, (R10)(R15*1);MOVL	(R10)(R9*1), R12;El;JEQ	al;MOVQ	(R10)(R11*1), DX;MOVQ	DX, (R10)(BX*1);Ip;Al;Gx;Hs;Aa;Aj;Am;Np;Ab;Tz;Ce;An;Bd;Zs;al:;MOVL	(R10)(R13*1), BX;Ip;Al;Aa;Aj;Am;Bb;ApM;Ab;Bz;Ce;Qd;Xw;Px;An;Ot;Bd;Kv;Mg;Lk;Aox;am:;LEAL	16(BX), R12;Bap;LEAL	-16(R8), R13;AwE;AkZ;Bap;LEAL	-8(R8), R13;AwE;LEAL	-12(R8), R12;MOVL	(R10)(R12*1), R12;El;JEQ	an;Aab;MOVQ	(R10)(DX*1), DX;Rp;MOVQ	DX, (R10)(R8*1);Ip;Al;Gx;Fj;Aa;Aj;Am;Np;Ab;Tz;Ce;An;Ot;Bd;Kv;Mg;Lk;an:;LEAL	16(BX), R12;Dz;MOVL	(R10)(R12*1), DX;Cg

TEXT ·Fn248(SB), $80-20
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Zj;Yp;Qi;Zu;Ac5;El;Em;Lq;MOVQ	R11, 64(SP);LEAL	12(BX), R12;AhS;El;Bs;Ne;LEAL	12(BX), DX;Cw;MOVQ	(DX)(R8*1), DX;Arb;MOVQ	DX, (R8)(R10*1);Ip;Al;LEAL	-8(R9), CX;Gx;Aa;Aj;Am;Np;Ab;Ds;Ce;An;Ad;Bd;Jk;Gr;Aoj;a1:;ArG;AhS;El;Du;ArF;Cw;MOVQ	(R8)(DX*1), DX;Zz;MOVQ	DX, (R8)(R9*1);Ip;Al;Gx;Gs;Aa;Aj;Am;Np;Ab;Ds;Ce;An;Ad;Bd;Jk;Aoj;a2:;Abd;Ay7;Dh;Ef;Zv;AtB;El;De;MOVQ	·_consts+224(SB), R13;Apv;Ff;Bh;Bf;Cf;Gm;Pt;Ca;Fd;Afz;Lv;Qt;AaU;Fx;Mi;Dc;AiI;At;Ct;Au;Ab;Ds;Ce;Wa;MOVL	(CX)(R8*1), BX;An;Bd;Jk;Aoj;a3:;Sy;AyP;Qg;AnR;AoR;Up;Ff;Bh;Bf;Cf;Gm;Ps;Ca;Fd;Ai7;Lv;Hv;Gw;Ez;Dc;At;Ct;Au;Ab;Ds;Ce;An;Bd;Aoj;a4:;MOVL	(R8)(R11*1), BX;Ip;Al;Aa;Aj;Am;Bb;ApM;Ba;Gi;Bi;Jk;a5:;Hu;Bf;Ac;a6:;Ek;Aw;Aq;Ap;a7:;Ao;a8:;Jd;Aq;Ap;a9:;Ao;Cx

TEXT ·Fn25(SB), $56-20
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Az;Al;Awj;MOVQ	80(AX), SI;MOVQ	24(DX), DX;Ex;Cb;Jr;At;CALL	DX;Au;Bm;Bs;Bq;Qo;Hj;ADDQ	·_consts+16(SB), DX;MOVL	AX, (DX);Aao;AeF;Av;Ac;a1:;Bc;Av;Ac

TEXT ·Fn250(SB), $88-12
Ai;Ah;Ak;Ga;Ul;Ax;Gl;Aa;Ag;Ae;Af;Ad;Uc;Ab;a0:;Wu;LEAL	96(BX), R10;Al4;Dp;Bs;LEAL	92(BX), SI;Ma;AnN;AtQ;Eq;Ii;Aqp;Vf;Ih;Agh;Bar;BaA;MOVQ	Ty6(SB), R8;Acu;Le;Ai6;LEAL	132(BX), DI;Rq;Ar;Kz;Uq;La;Ab;Wu;Ga;Ad;a1:;LEAL	1292(BX), DX;Atm;Eb;Du;Auz;Td;Al;MOVL	$1814117, BX;MOVL	$15, CX;Ia;Aa;Aj;Am;Bb;If;Aea;Fu;Ab;Bz;Dn;Gf;ADDL	$132, R8;Es;Cj;a2:;Eq;Ac;a3:;INCL	R8;a4:;Any;Dj;Cd;Jv;AfY;Aa;Ag;Ae;Af;Ww;Ku;Es;Cb;Ab;a5:;Iz;Ayu;CMPL	R11, $34;Fk;CMPL	R11, $92;En;a6:;MOVQ	R10, 64(SP);Atk;LEAL	64(R11), R12;Ay0;CMPL	R12, $92;Dq;LEAL	20(R11), R12;Ate;LEAL	16(R11), R15;Atg;AaP;Dq;LEAL	1(R13), R11;MOVL	R11, (DX)(R12*1);AiN;MOVB	$92, (DX)(R11*1);Dk;a7:;Ks;Al;Mj;MOVL	$92, CX;Aa;Aj;Am;ApK;Bl;Ab;Bz;Dn;Ku;Es;MOVQ	64(SP), R10;a8:;Ayu;Er;a9:;Ei;Nt;aa:;MOVL	(DX)(R9*1), R10;LEAL	64(R10), R12;Ay0;MOVBQSX	R11B, R13;MOVBLZX	R13B, CX;CMPL	R12, CX;Mw;LEAL	20(R10), R12;Ate;LEAL	16(R10), R15;Atg;AaP;Mw;Arg;MOVL	R10, (DX)(R12*1);Aac;MOVB	R11B, (DX)(R10*1);Ci;ab:;Ks;Al;Pa;Aa;Aj;Am;ApK;Bl;Ab;Bz;Dn;Ku;Es;Ci;ac:;Atm;Ks;Al;MOVL	$1814454, BX;MOVL	$5, CX;Ia;Aa;Aj;Am;Bb;If;Aea;Fu;Ab;Ga;Bp;ad:;Ev;Gl;Aq;Ap;ae:;Ao;Cx

TEXT ·Fn251(SB), $72-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Bd;Be;Ab;a0:;Az;Al;MOVL	$1814248, BX;MOVL	$15, CX;Oz;Ia;Aa;Aj;Am;Bb;If;Aea;Fu;Ab;Rd;MOVL	$1814297, BX;MOVL	$22, CX;Ia;AnJ;Aa;Aj;Am;Bb;If;Aea;Fu;Ab;Rd;Ad;Ar;Qk;Kw;MOVL	l2+16(FP), R8;Aa;Aj;Am;Bb;If;Ws;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn274(SB);Ab;Rd;MOVL	$1814228, BX;Rk;Ia;AnJ;Aa;Aj;Am;Bb;If;Aea;Fu;Ac

TEXT ·Fn252(SB), $168-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Os;Abc;Hu;Qg;MOVQ	R10, 144(SP);Ato;ArR;Azh;Adr;SHLL	$4, R13;LEAL	(R11)(R13*1), CX;LEAL	-16(CX), CX;Bv;MOVL	(CX)(DI*1), DX;AuB;Ad8;He;Db;Tq;LEAL	16(R10), AX;MOVL	(AX)(DI*1), AX;LEAL	4(R10), BX;ADDL	(DI)(BX*1), AX;He;Bp;a1:;LEAL	(R11)(R13*1), R10;LEAL	-10(R10), R10;Cs;Ayw;LEAL	(R11)(R13*1), AX;LEAL	-9(AX), AX;Nd;MOVBLZX	(AX)(DI*1), AX;ADDL	R10, AX;He;Tq;a2:;MOVQ	DI, 152(SP);MOVL	R8, 96(SP);Ang;MOVL	R12, 132(SP);MOVL	AX, 112(SP);LEAL	(R11)(R13*1), DX;AcL;Cw;AhN;MOVL	DX, 92(SP);De;AiV;Jw;a3:;ADDL	$44, R10;Ayw;BTL	$6, R10;Ju;AiV;Jw;a4:;MOVQ	(CX)(DI*1), R10;Ck;MOVQ	R10, (DI)(R9*1);MOVBLZX	(R9)(DI*1), R10;AcM;Acg;Xy;Amf;LEAL	44(R10), BX;MOVBLZX	(BX)(DI*1), BX;BTL	$6, BX;Acw;a5:;Fp;MOVQ	$0, (DI)(R9*1);Hy;a6:;LEAL	36(R10), BX;MOVL	(BX)(DI*1), BX;Dh;Pq;MOVL	R15, 128(SP);MOVL	R13, 124(SP);MOVQ	R9, 136(SP);MOVL	CX, 108(SP);LEAL	-12(R8), AX;MOVL	AX, 120(SP);MOVL	(AX)(DI*1), DX;Dk;a7:;Zn;Amt;a8:;Aux;AmZ;Mi;Bh;Cc;JGE	a9;Ab;Aw;Aa;Ag;Ae;Af;MOVL	108(SP), CX;Ac9;Aid;Ajh;Abx;MOVQ	136(SP), R9;Mz;Ah4;Amt;MOVL	128(SP), R15;Bx;MOVL	120(SP), AX;a9:;LEAL	-8(R10), R11;Dm;aa:;ADDL	$-8, R11;Amt;ab:;Bh;Cc;AcC;Aug;Afm;Ab;Aw;Aa;Ag;Ae;Af;MOVL	108(SP), CX;Ac9;MOVL	100(SP), BX;Ajh;Abx;MOVQ	136(SP), R9;Mz;Ae6;Ah4;MOVL	128(SP), R15;Bx;MOVL	120(SP), AX;ac:;Anh;Azo;BTL	$0, R13;JCS	ad;LEAL	44(R13), R12;MOVBLZX	(R12)(DI*1), R12;BTL	$6, R12;JCS	ae;Ah4;ad:;DECL	BX;Kr;Aid;Dx;ae:;LEAL	4(R11), R10;Cs;LEAL	36(R13), R11;MOVL	(R10)(DI*1), DX;MOVL	R13, (DI)(R9*1);MOVL	(R11)(DI*1), BX;Ah4;Aac;af:;Dh;Hq;MOVL	DX, (DI)(AX*1);AtT;Adh;Zn;Amt;ag:;AvU;Id;MOVQ	R9, (DI)(R10*1);ah:;Sw;AvU;AiV;LEAL	12(R10), CX;MOVQ	R9, (DI)(CX*1);ai:;DECL	R15;Az3;AcA;LEAL	(R11)(R13*1), R9;LEAL	-32(R9), R9;Ri;aj:;Ab;Jl;Bf;Ac;ak:;ADDL	$-16, R9;Gv;al:;Ahs;Cd;JGE	am;Au3;Ro;Ab;Aa;Ag;Ae;Af;Adh;Ajh;Abx;Mg;AiV;Zn;Ah4;AmK;Cb;AtT;am:;AnC;MOVL	(SI)(DI*1), SI;Agy;JCS	an;LEAL	36(SI), R13;MOVL	R13, 120(SP);Azn;LEAL	24(R9), R13;Eh;Azo;LEAL	1(R13), AX;Ack;JHI	ao;AtT;an:;DECL	R15;Az3;St;Gv;Fw;ao:;Arh;ADDL	$8, R10;AuH;Al3;Aeh;JCC	ap;ADDL	R10, R10;Aw3;Apw;Di;LEAQ	-1(BX), R15;AjG;MOVQ	R15, 168(R8);MOVQ	48(R8), R15;Mt;CMOVLCS	R10, R9;CMPL	R9, $8;AlP;CMOVLHI	R9, R10;CMPQ	R15, DI;Yg;MOVQ	40(R8), R9;Dg;MOVQ	(R9)(DI*1), R15;MOVQ	8(R9)(DI*1), DI;AjE;CMPQ	R15, BX;Su;AnG;Ann;Zt;Aiy;MOVQ	(DI), SI;Gs;SHLL	$4, CX;Fr;Mj;Sa;At;Bt;Au;Ee;Ky;AfD;MOVL	116(SP), R8;AeY;AnA;MOVL	132(SP), R8;MOVL	(R8)(DI*1), R15;Ams;MOVL	(R9)(DI*1), CX;Adh;AmH;AiQ;MOVL	88(SP), R13;Ain;Vw;Abx;ap:;Av6;AzS;Arh;MOVL	R9, (DI)(R12*1);SHLL	$3, CX;SUBL	CX, SI;LEAL	(SI)(R13*8), CX;Ar9;Bv;AvG;SHLL	$4, R15;Ax1;LEAL	(R15)(R11*1), R10;LEAL	12(R10), R10;Cs;MOVL	112(SP), R12;ADDL	R12, DX;AzN;Ax0;Aho;Cw;MOVL	AX, (DI)(DX*1);Wo;MOVQ	CX, (DI)(AX*1);Gv;Fw;aq:;AdQ;Aq;Ap;ar:;Ao;Cx

TEXT ·Fn253(SB), $16-28
Ai;Ah;Ak;As;Bo;Jm;Bz;Lp;MOVBLZX	(DX)(R8*1), R9;MOVL	R9, 4(SP);Kf;ANDL	$1, R9;Dd;Ew;LEAL	1(DI), R11;Aly;LEAL	2(DI), R12;Cj;a0:;Ati;LEAL	36(R11), R12;AeP;El;Bs;MOVL	$68, R13;Bp;a1:;MOVL	$40, R13;a2:;ADDL	R11, R13;Eh;MOVWLZX	(R13)(DX*1), R13;El;De;LEAL	70(R11), R12;AiN;Cj;a3:;LEAL	42(R11), R12;AiN;a4:;Eo;MOVL	R9, 0(SP);MOVL	64(AX), R13;Dz;ADDL	$1184, BX;Vp;LEAL	88(BX), R15;Rn;AlZ;LEAL	-16(R13), R10;AoX;AhT;CMPL	AX, $14;Pr;LEAL	(CX)(CX*1), AX;AkH;LEAL	(AX)(R15*1), CX;LEAL	(AX)(R15*1), AX;ArQ;Nd;MOVWLZX	(DX)(AX*1), AX;LEAL	-4(R13), R9;MOVW	AX, (DX)(R9*1);Bv;Nx;Ara;MOVL	CX, (DX)(R9*1);LEAL	(R12)(R12*1), R9;LEAL	(R9)(R9*2), R9;LEAL	(R9)(R15*1), R12;LEAL	(R9)(R15*1), R9;LEAL	4(R9), R9;Ck;MOVWLZX	(DX)(R9*1), R9;LEAL	-12(R13), R15;MOVW	R9, (DX)(R15*1);AiJ;Atl;AiD;Az7;Da;a5:;LEAL	-4(R13), AX;MOVW	$0, (DX)(AX*1);LEAL	(R15)(CX*4), AX;LEAL	(R15)(CX*4), CX;LEAL	2(CX), CX;Bv;AoV;LEAL	-6(R13), R9;MOVW	CX, (DX)(R9*1);Abz;MOVWLZX	(DX)(R9*1), CX;Ara;MOVW	CX, (DX)(R9*1);LEAL	-12(R13), R9;MOVW	$0, (DX)(R9*1);LEAL	(R15)(R12*4), R9;Ck;Atl;AiD;Az7;a6:;Aga;CMPL	CX, $65535;Acz;LEAL	4(SI), CX;Gq;Bw;Mw;Gs;Nx;Ara;LEAL	-12(R13), R10;Cs;Bbs;LEAL	-4(R13), R12;Dz;AoX;XORL	(DX)(R9*1), CX;XORL	R12, R10;ORL	CX, R10;Dp;Ji;Arj;AjL;CMPL	R11, CX;Mb;MOVL	0(SP), CX;Bw;Hq;Atz;ADDL	$44, BX;Axc;SHRL	$10, BX;ANDL	$1, BX;Dk;a7:;MOVL	4(SP), BX;SHRL	$6, BX;ANDL	$1, BX;a8:;Dh;Ji;Atz;Bw;Lb;LEAL	2(DI), CX;Er;a9:;LEAL	42(BX), CX;aa:;Bv;AjL;Gg;AgB;Ji;Co;Jw;ab:;MOVL	(R8)(DX*1), CX;Xo;JCS	ac;Ad5;Gq;Fs;ac:;LEAL	7(DI), BX;MOVBLZX	(BX)(DX*1), CX;ad:;Bw;Ab6;Tg;Ei;SETEQ	BL;AlB;ORL	BX, CX;Bw;Io;Bc;Jw;ae:;LEAL	-6(R13), CX;AoV;Bw;Ya;Bc;Jw;af:;Asd;MOVBLZX	(CX)(DX*1), AX;Jw;ag:;Co;Jw;ah:;Bc;ai:;ANDL	$1, AX;Bn;Ac

TEXT ·Fn255(SB), $64-20
Ai;Ah;Ak;As;Bz;Ic;Xg;Agp;Kw;My;LEAL	152(SI), DI;Fy;Dn;Cl;Ew;Eu;Aaq;ADDL	$8, CX;Tr;Cm;a0:;Rx;Co;Av;Ac;a1:;Dj;Cd;Jg;AiT;Aa;Ag;Ae;Af;Rl;Wv;Ah8;Cb;Ab;a2:;LEAL	144(SI), DI;Bbo;Cl;Dq;LEAL	20(SI), DI;Fy;Cl;Dq;AaK;Pp;Arz;Kt;LEAL	4(DI), R9;ADDL	(DX)(R9*1), R8;Cj;a3:;LEAL	24(SI), R9;MOVWLZX	(R9)(DX*1), R9;LEAL	26(SI), R10;Cs;Ayt;LEAL	27(SI), R11;Aly;SHLL	$16, R10;ORL	R10, R9;ANDL	$16711680, R9;Agj;LEAL	(R9)(R11*1), R8;a4:;Cz;Ld;LEAL	156(SI), R8;Kt;MOVL	(CX)(DX*1), R9;Sk;Xx;AaK;Xy;LEAL	45(DI), R8;AyC;BTL	$1, R8;Xz;ADDL	$32, DI;Fy;Cl;Fk;Dw;a5:;BTL	$5, DI;Xz;a6:;Apk;Fb;Eb;Db;a7:;Rx;Bc;Av;Ac

TEXT ·Fn258(SB), $64-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Os;Abc;Hu;Br;MOVBLZX	(SI)(DI*1), R10;Acg;Ns;Azy;AtI;AaN;Db;MOVQ	(DI)(SI*1), CX;Dv;MOVQ	CX, (SI)(BX*1);Ci;a1:;Aaf;Adv;MOVQ	DI, 48(SP);AnV;Sw;Awt;Az;Al;AcM;Aa;Aj;Am;CALL ·Fn340(SB);Ab;Bz;Ce;AfG;AnT;Rl;Ie;MOVQ	DI, (DX)(R8*1);Ip;Al;Gg;Aa;Aj;Am;Np;Ba;Gi;Bi;Zg;Cq;Ci;a2:;MOVQ	(DI)(SI*1), CX;Dv;MOVQ	CX, (SI)(BX*1);a3:;Jl;Al;Ac

TEXT ·Fn26(SB), $64-20
Ai;Ah;Ak;Mp;Ly;Ax;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Dh;De;Zi;Adj;ADDL	$-16, DX;Tt;Oi;Ea;Jy;Aa;Aj;CALL ·Fn9(SB);Bl;Bq;AkG;Abp;ADDL	$-8, BX;Aby;AbS;Cu;MOVL	$2264400, CX;Aa;Aj;Am;Bb;If;CALL ·Fn10(SB);Is;LEAL	-8(CX), DX;Ee;ADDQ	32(SI), DX;MOVQ	(DX), DX;BTQ	$32, DX;Mu;Fo;Bp;a1:;SHLL	$2, DX;ADDL	$2264400, DX;a2:;AfD;MOVL	CX, 64(SI);MOVQ	BX, 168(SI);He;Ab6;Gd;Av;Ac;a3:;Ea;Bc;Av;Ac

TEXT ·Fn261(SB), $104-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;AgD;Db;MOVQ	DX, CX;Cj;a1:;Ay;Fi;Aas;Zd;Lq;Xg;Ts;Xh;AbC;LEAL	(DI)(R9*1), R11;Ahd;Ch;Azg;LEAL	(CX)(R9*1), R13;AuY;LEAL	(DI)(R9*1), R15;El;Du;LEAL	(CX)(R9*1), R8;LEAL	4(R8), R8;By;Aml;Dp;Fh;MOVL	R12, (SI)(R8*1);AyQ;a2:;MOVL	R15, 60(SP);Alf;MOVL	(R8)(SI*1), DI;Az;Al;Ak3;Aae;Aa;Aj;Am;Bb;Aci;Ab;Bz;Vy;Qd;AqQ;ArL;Ck;An0;Abr;AxJ;Ak1;Ch;AqO;Aha;Dz;AqG;ArA;Eh;AqP;Alo;Eg;AqH;Sz;Cn;Gr;Cs;Hh;By;Iy;Gf;Acd;Qk;Agc;Mp;AoE;AvO;AwP;AvQ;AwQ;AvN;AoJ;Aj3;Xh;Cl;De;Aar;MOVQ	CX, 72(SP);Afr;Ph;Vs;Ir;AgV;Ag1;Ahb;Aa;Aj;Am;Bb;Hp;Ab;MOVQ	72(SP), CX;Wz;To;a3:;Aqq;a4:;Ea;Ac

TEXT ·Fn265(SB), $0-20
Ai;Ah;Ak;As;Bo;Ni;Oy;Aph;Ld;Ar;Kn;Bp;a0:;Aee;Db;Cy;Fa;Bp;a1:;LEAL	72(DI), CX;LEAL	(DX)(DX*2), SI;ADDL	(AX)(CX*1), SI;LEAL	1(SI), CX;Cn;MOVBLZX	(CX)(AX*1), CX;MOVBLZX	(SI)(AX*1), SI;a2:;Lo;MOVBLZX	(DI)(AX*1), R8;Akk;Pp;MOVL	(AX)(DI*1), BX;ADDL	$40, BX;MOVW	DX, (AX)(BX*1);MOVL	(AX)(DI*1), DX;ADDL	$44, DX;MOVWLZX	(AX)(DX*1), BX;ANDL	$65533, BX;Aj4;ANDL	$254, CX;ORL	BX, CX;MOVW	CX, (AX)(DX*1);MOVL	(AX)(DI*1), CX;ADDL	$44, CX;MOVWLZX	(AX)(CX*1), DX;ANDL	$65534, DX;ORL	SI, DX;MOVW	DX, (AX)(CX*1);Ac;a3:;Ux;MOVB	DL, (AX)(BX*1);Xf;ANDL	$249, R8;ORL	CX, R8;LEAL	(R8)(SI*2), CX;MOVB	CL, (AX)(DI*1);Ac

TEXT ·Fn266(SB), $88-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Fi;Xd;Qa;Xg;Ts;Alg;MOVL	(R9)(SI*1), DI;Az;Al;LEAL	(CX)(R8*1), DX;Ak3;AbD;Aa;Aj;Am;Bb;Aci;Ab;Bz;AbS;ADDL	$4, SI;Qk;Agc;Apr;Xh;Ga;Cl;Bs;AfY;Xc;Aft;Rv;Vs;Ir;AgV;Ag1;Ahb;Aa;Aj;Am;Bb;Hp;Ab;Ww;Vy;Hk;a1:;Aqr;Eq;Ac

TEXT ·Fn267(SB), $0-20
Ai;Ah;Ak;As;Bo;Ni;ADDL	$1156, CX;AlR;Xh;ADDL	(AX)(CX*1), DI;Ec;AlR;LEAL	152(CX), DX;LEAL	28(DI), SI;Vr;Ac1;Xt;Ew;Ie;MOVWLZX	(AX)(R8*1), R8;Cz;Db;ArH;Ama;Cz;Db;a0:;ADDL	$500, DX;a1:;Fi;LEAL	156(CX), R9;ADDL	$8, DI;LEAL	100(DX), R10;Xt;CMOVLEQ	R10, DX;MOVL	DX, (AX)(R8*1);MOVL	(R9)(AX*1), DX;MOVL	(DI)(AX*1), R8;CMPL	R8, DX;Aa3;Auv;AbE;a2:;Aes;SUBL	R8, DX;Auv;LEAL	160(CX), DX;Ac1;Ahj;Auv;Xt;Ed;Cy;Cj;a3:;Bv;MOVWLZX	(AX)(CX*1), CX;Bw;AjQ;Tg;a4:;LEAL	13(BX), DX;MOVW	$0, (AX)(DX*1);LEAL	12(BX), DX;Asn;LEAL	15(BX), CX;MOVB	$0, (AX)(CX*1);Ac

TEXT ·Fn268(SB), $168-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Os;Adu;AcK;Hu;Qg;MOVQ	R10, 136(SP);Al5;Xg;MOVL	CX, 100(SP);Axx;LEAL	28(R12), R12;Dz;Ny;LEAL	(CX)(R11*1), R13;El;Bs;Zy;Hw;Da;a1:;Adw;Zy;Xh;LEAL	(R11)(DI*1), R15;LEAL	28(R15), R15;Eg;AhU;LEAL	(R11)(DI*1), R9;Pm;Du;Hw;Da;a2:;MOVL	DI, 96(SP);Eh;Al8;Adr;BbA;Ck;Ze;Ke;Axe;AaM;De;Hw;Da;a3:;Ahe;AhU;LEAL	4(R9), DI;Jj;AaM;Ef;Hw;Da;a4:;ADDL	$152, R13;Al8;ADDL	$152, R9;Ze;CMPL	R9, R13;Em;Hw;Da;a5:;LEAL	(CX)(R11*1), DI;Arq;Br;AnV;LEAL	-24(R8), R9;Awt;MOVL	96(SP), DI;LEAL	(R11)(DI*1), DI;Arq;Br;AnV;Zm;Fp;Awt;Az;Al;LEAL	-24(R8), BX;Aa;Aj;Am;CALL ·Fn213(SB);Bl;Ba;Cv;Gh;Amn;Zo;An8;Avp;Aby;Jc;Ab;Ad;a6:;Abc;Hu;Cl;Dq;Auq;Ami;SHLL	$5, R12;AuU;AxO;Eg;MOVQ	R15, 128(SP);MOVL	(SI)(R15*1), DI;LEAL	144(DI), R13;MOVWLZX	(SI)(R13*1), R13;LEAL	(CX)(R11*1), R15;Se;Im;MOVL	R9, 72(SP);Ob;Afp;LEAL	52(BX), R13;Ano;MOVL	R15, R12;MOVQ	R12, 120(SP);ADDL	$-8, R8;MOVL	R8, 88(SP);Kd;MOVQ	BX, 112(SP);MOVQ	AX, 152(SP);MOVL	$16, AX;AmU;Bc;Zt;Aoa;In;a7:;Jl;Al;Qh;Bn;Ac;a8:;Au5;Ah3;AbN;MOVWLZX	(R13)(SI*1), R13;Se;En;ADDL	$156, R9;Ze;LEAL	(CX)(R11*1), R11;Asc;Ch;Az9;a9:;AzC;Alg;AtP;Az;Al;LEAL	(R8)(R12*1), DX;Ak3;AbD;Aa;Aj;Am;Bb;Aci;Ab;Bz;AbS;ADDL	$4, SI;Bd;Agc;Apr;Xh;Ga;Cl;Mv;MOVQ	DX, 144(SP);AwK;MOVL	SI, 92(SP);Ajf;Vs;MOVL	96(SP), SI;AgV;Ag1;Ahb;Aa;Aj;Am;Bb;Hp;Ab;MOVQ	144(SP), DX;At8;AvZ;aa:;Aqr;Abu;Ajy;Zo;Dw;ab:;Zk;Ad5;Av0;Abw;An8;Av3;Zs;Lm;Air;Ke;Aft;Amn;Adf;Ud;MOVQ	R11, DX;Na;ac:;Az;Bk;JGE	ad;Aiu;AjC;Bg;Aa;Ag;Ae;Af;Av0;Ajg;Aie;Abw;Adf;Av3;Zs;Be;Ab;ad:;MOVL	(SI)(R13*1), R10;AzD;AmG;LEAL	(DI)(R12*1), R13;LEAL	(DI)(R12*1), R12;Aln;Dz;MOVQ	(SI)(R12*1), R12;MOVQ	R12, (SI)(R8*1);MOVL	R13, R8;MOVQ	(SI)(R8*1), R8;MOVQ	R8, (SI)(BX*1);Az;Al;Mj;Fj;Adm;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn337(SB);Ab;Bz;Vy;Jf;Aje;AhV;LEAL	144(R9), R10;Bbs;Aji;Oh;JHI	ab;Amn;Ad;Zo;An8;Ae9;Lm;Ud;MOVQ	R11, DX;Na;Dk

TEXT ·Fn27(SB), $0-20
Ai;Ah;Ak;Uk;AgA;Rf;CMPL	BX, $196606;AdX;Gd;Av;Ac;a0:;Bz;Ex;AjX;Ba6;Ad6;Ayq;SHLL	$5, BX;Ix;SHRL	$3, DI;Apz;ORL	DI, BX;Ad6;MOVBLZX	(BX)(DX*1), AX;ANDL	$7, CX;SHRL	CX, AX;ANDL	$1, AX;Av;Ac

TEXT ·Fn270(SB), $104-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Os;Ads;AcK;Hu;Qg;Ato;Xg;Axx;Dz;AnY;Ck;MOVQ	R12, (DI)(R9*1);AqI;Aln;Dz;AnY;LEAL	-24(R8), R13;MOVQ	R12, (DI)(R13*1);AqI;Aha;Dz;AnY;LEAL	-16(R8), R15;MOVQ	R12, (DI)(R15*1);AqI;LEAL	24(R12), R12;Dz;AnY;AcM;MOVQ	R12, (DI)(CX*1);ArR;MOVL	(R12)(DI*1), DX;LEAL	1(DX), R8;Ago;MOVL	BX, 76(SP);MOVL	(BX)(DI*1), BX;CMPL	BX, R8;Sn;LEAL	(BX)(BX*1), DX;BaX;ADDQ	BX, DI;Di;Bh;Bf;Cf;CMPL	R8, DX;CMOVLCS	DX, R8;CMPL	R8, $8;AiS;AlQ;CMOVLHI	R8, R9;Dt;Pr;Ca;Dg;Ql;AfK;AjE;Pn;Fl;MOVQ	R10, 88(SP);Awv;AuZ;Afp;Air;AiG;Tx;Mo;Fj;Xg;Mj;Cq;At;Lz;Au;Ee;Ky;Mq;Abt;Gr;AuE;Es;MOVL	(R9)(DI*1), DX;LEAL	1(DX), R10;Zk;Adx;MOVL	72(SP), R13;Lm;Ain;Jr;Ajn;Ki;Pb;MOVQ	88(SP), R10;a1:;MOVL	R8, (DI)(R12*1);MOVL	R11, (DI)(R10*1);SHLL	$5, DX;AxD;AvG;AxL;LEAL	24(R8), R8;By;MOVQ	CX, (DI)(R8*1);MOVQ	(DI)(R15*1), CX;AxL;ArB;By;MOVQ	CX, (DI)(R8*1);MOVQ	(DI)(R13*1), CX;LEAL	(R11)(DX*1), DX;Aho;Cw;Ajs;MOVQ	(DI)(R9*1), CX;Kc;Ajs;MOVL	(DI)(R12*1), CX;Oy;Xg;ADDL	(DI)(R10*1), CX;LEAL	-32(CX), BX;Dv;MOVL	(DI)(BX*1), BX;Dh;Du;ADDL	$148, BX;INCL	(DI)(BX*1);a2:;LEAL	-20(CX), BX;Dv;MOVL	(DI)(BX*1), BX;Dh;De;BTL	$0, BX;Pp;Kc;INCL	(DI)(DX*1);MOVL	(DI)(R12*1), DX;a3:;ADDL	$-28, CX;Bv;AsM;Is;Am2;Bf;LEAL	-1(DX), AX;Av;Ac;a4:;Fr;Aq;Ap;a5:;Ao;Cx

TEXT ·Fn271(SB), $128-32
Ai;Ah;Ak;As;Bo;Jm;AdD;Avx;Bj;Bk;Ax;Eo;Ge;AbR;Au8;MOVL	R9, l5+28(FP);Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;AdB;Be;Ab;a0:;MOVQ	32(AX), R12;MOVL	64(AX), R13;MOVL	R13, 116(SP);LEAL	-48(R13), R15;MOVL	R15, 64(AX);LEAL	-8(R13), R10;MOVL	$0, (R12)(R10*1);LEAL	-16(R13), R10;MOVQ	$0, (R12)(R10*1);Avj;MOVQ	(R12)(R10*1), R10;LEAL	-32(R13), R11;MOVQ	R10, (R12)(R11*1);ADDL	$8, SI;Amj;LEAL	-24(R13), R10;MOVL	SI, (R12)(R10*1);Au6;Afx;LEAL	-40(R13), SI;AsR;Az;Al;MOVQ	$0, 56(SP);Wn;LEAL	-32(R13), SI;Ht;Sg;Wj;Wl;Aa;Aj;Am;Bb;If;Ws;AnK;MOVL R10, 32(SP);MOVL R11, 36(SP);MOVL 56(SP), R12;MOVL R12, 40(SP);MOVL 60(SP), R12;MOVL R12, 44(SP);MOVL 64(SP), R12;MOVL R12, 48(SP);CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn256(SB);Ba;MOVQ	32(DX), R12;MOVL	l0+8(FP), R13;Eh;MOVBLZX	(R12)(R13*1), R15;MOVQ	168(DX), AX;BTL	$0, R15;Mu;MOVL	(R13)(R12*1), CX;ADDL	$44, CX;MOVWLZX	(R12)(CX*1), BX;ORL	$512, BX;MOVW	BX, (R12)(CX*1);Bp;a1:;ORL	$32, R15;MOVB	R15B, (R12)(R13*1);a2:;MOVL	116(SP), CX;Afh;MOVQ	AX, 168(DX);Ac

TEXT ·Fn272(SB), $88-20
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Zj;LEAL	-32(R9), R10;Qi;ADDQ	·_consts+152(SB), R8;Ff;Bh;Bf;Cf;Gm;On;Ca;Fd;Ai7;Lv;AdV;Gw;Hq;Ro;Dc;MOVL	$12, BX;Kz;Ct;La;Bq;Do;Jn;Sx;Zb;AmW;AbU;Ae1;LEAL	-4(BX), R8;Wr;AbM;Mc;Anz;Afb;Ahr;AdS;LEAL	-20(BX), SI;Mc;Cu;Rq;Pd;Qk;MOVL	$91, SI;AsK;Aa;Aj;Am;Bb;If;Ws;AnK;ApI;Ab;Fv;AbS;Cn;Qk;Xh;ADDL	(CX)(SI*1), DI;LEAL	4(DI), SI;Amg;Lr;Dh;Du;AiU;Fi;Atx;Cz;Bs;Ba0;ADDQ	CX, R9;Aak;Gn;Gk;Kg;CMPQ	DI, R9;Yf;Jo;AaB;AvT;Awl;Qt;Rc;Fm;Dc;Iy;Kz;Ct;La;Ab;Fv;Lr;Ae5;Amg;a1:;Yt;MOVL	$0, (CX)(R8*1);Fi;Avy;Aw4;Acf;Ff;Gn;Gk;Kg;AgO;Aa4;Jo;Fd;Afy;AfJ;AdU;Uw;Ed;Dc;Kz;Ct;La;Bq;Do;Jn;Cu;Js;Ae5;a2:;Abs;MOVL	(CX)(DX*1), DX;Auw;Ae2;Am2;Gk;Ac;a3:;Ev;Ey;Aq;Ap;a4:;Ao;a5:;Ek;Aq;Ap;a6:;Ao;a7:;Ek;Aw;Aq;Ap;a8:;Ao;Cx

TEXT ·Fn276(SB), $0-28
Ai;Ah;Ak;As;Bo;Jm;Bz;Aes;Fy;Ik;Va;Dv;Vp;LEAL	(BX)(CX*1), AX;SUBL	CX, DI;Cm;a0:;Hw;MOVL	$1814459, AX;a1:;Gy;Aun;Bn;Ac

TEXT ·Fn278(SB), $0-20
Ai;Ah;Ak;Fv;AkT;MOVBLZX	(DX)(CX*1), SI;Lo;ADDL	(CX)(DI*1), SI;MOVL	SI, (CX)(DI*1);Ahj;AlW;Hx;Om;Apj;MOVL	$0, (CX)(BX*1);MOVB	$0, (CX)(DX*1);Hx;Hy;a0:;Rr;Acf;MOVBQSX	(R8), R8;MOVBLZX	R8B, R9;Apj;Au9;Cz;JLT	a1;Hx;Py;Yh;a1:;Adi;SUBL	SI, DI;Ur;Fh;Oh;Ia;Dx;a2:;CMPL	R8, $-32;Vb;CMPL	R8, $-62;AaX;Oh;Ia;Dx;a3:;ANDL	$31, R8;Ant;Co;In;a4:;CMPL	R8, $-17;Pt;ADDL	$-240, R9;Au9;CMPL	R8, $-12;Pr;Oh;Ia;Dx;a5:;LEAL	1(SI), R8;MOVBLZX	(CX)(R8*1), R8;AiP;SHRL	$4, R8;MOVQ	·_consts+240(SB), R12;ADDL	R12, R8;Acf;MOVBQSX	(R8), R8;MOVLQSX	R9, R12;BTL	R12, R8;Acw;Oh;Ia;Dx;a6:;ANDL	$63, R11;SHLL	$6, R9;ORL	R11, R9;Au9;Aef;Hq;Oh;MOVL	$2, DI;Dx;a7:;LEAL	2(SI), R8;MOVBLZX	(R8)(CX*1), R8;XORL	$-128, R8;MOVBLZX	R8B, R11;Akx;On;Oh;MOVL	$2, DI;Dx;a8:;AhH;Dm;a9:;ANDL	$15, R8;Ant;MOVQ	·_consts+232(SB), R9;ADDL	R8, R9;MOVBLZX	(CX)(R9*1), R9;LEAL	1(SI), R11;MOVBLZX	(CX)(R11*1), R11;Ml;SHRL	$5, R11;MOVLQSX	R11, R11;BTL	R11, R9;JCS	aa;Oh;Ia;Dx;aa:;ANDL	$63, R12;Ht;MOVL	R12, R8;AeI;ab:;SHLL	$6, R9;Mx;ORL	R9, R8;Ant;Agz;Vc;ac:;AgZ;Br;MOVBLZX	(CX)(DI*1), DI;XORL	$-128, DI;Jx;CMPL	DI, $63;JHI	ad;SHLL	$6, R8;ORL	DI, R8;Ant;LEAL	1(AX), BX;Oh;Yh;ad:;Oh;Aby;Dx;ae:;Oh;af:;MOVL	$-1, (CX)(BX*1);Gx;ag:;MOVB	BL, (CX)(DX*1);ah:;Age;Gd;Av;Ac

TEXT ·Fn279(SB), $88-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;a1:;Az;Bk;Jg;Af5;Bg;Aa;Ag;Ae;Af;Ad;Rv;Be;Ab;a2:;Aep;Wh;MOVL	(SI)(DI*1), CX;Bw;Ed;Ar;Cj;a3:;Az;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Gh;Bm;Qv;Jx;Bi;Ec;Jc;Ad;Lj;a4:;Bw;Vg;Ac7;CMPL	R8, $59;JNE	bm;AdT;Ag7;Aag;AsA;Qg;MOVQ	R10, 56(SP);Axn;AbL;Alj;Anf;AtK;AaO;Aa1;AhE;AcT;JMP	b2;a5:;AbN;Ake;Ahy;AsF;AbJ;Se;JLT	a6;Vo;Yi;a6:;SUBL	R9, R12;AgF;Hq;Iq;Fw;a7:;CMPL	R13, $-32;JCC	a9;CMPL	R13, $-62;JCC	a8;Iq;Fw;a8:;ANDL	$31, R13;Afn;Cy;Hy;a9:;CMPL	R13, $-17;Vf;ADDL	$-240, R15;AbJ;CMPL	R13, $-12;Pu;Iq;Fw;aa:;LEAL	1(R9), R13;Yx;AbH;SHRL	$4, R13;Ba2;ADDL	BX, R13;Ake;Ahy;MOVLQSX	R15, BX;BTL	BX, R13;JCS	ab;Ad;Iq;Fw;ab:;Xm;SHLL	$6, R15;ORL	R15, CX;MOVL	CX, (SI)(DI*1);AgG;Hz;Ad;AeJ;Fw;ac:;LEAL	2(R9), R13;Yx;XORL	$-128, R13;AsF;CMPL	R15, $63;Pv;Ad;AeJ;Fw;ad:;Ad;Adr;Am3;AlO;Yh;ae:;Apy;Afn;Ba1;ADDL	R13, R15;AlA;LEAL	1(R9), CX;MOVBLZX	(SI)(CX*1), CX;AbA;SHRL	$5, CX;MOVLQSX	CX, CX;BTL	CX, R15;JCS	af;Iq;Fw;af:;MOVL	40(SP), R15;ApF;Rk;ag:;AjR;AeE;AjO;AbJ;AgC;AcA;Au4;ah:;ADDL	CX, R9;Ck;AsB;XORL	$-128, R9;Yy;AgL;JHI	ai;AjR;ORL	R13, R9;MOVL	R9, (SI)(DI*1);Are;Yi;ai:;Afi;aj:;AsH;AiJ;ak:;MOVB	R9B, (SI)(R8*1);JMP	b2;al:;Fi;AkU;AyJ;ADDL	(SI)(R8*1), R10;Aiw;Yt;Qb;AgJ;JHI	am;AhE;MOVB	$0, (SI)(R9*1);Cm;am:;Wj;ADDQ	SI, R11;MOVBQSX	(R11), R11;MOVBLZX	R11B, R12;Az0;Ei;JLT	an;Ia;JMP	b1;an:;SUBL	R10, R8;Akz;Yl;Th;Yk;ao:;CMPL	R11, $-32;JCC	aq;CMPL	R11, $-62;JCC	ap;Th;Yk;ap:;ApA;Ane;Cy;JMP	ay;aq:;CMPL	R11, $-17;JLS	av;ADDL	$-240, R12;Az0;CMPL	R11, $-12;Yg;Th;Yk;ar:;LEAL	1(R10), R11;Asy;Anh;SHRL	$4, R11;MOVQ	·_consts+240(SB), R15;ADDL	R15, R11;ADDQ	SI, R11;MOVBQSX	(R11), R11;MOVLQSX	R12, R15;BTL	R15, R11;JCS	as;Th;Yk;as:;ApE;SHLL	$6, R12;ORL	R12, R13;Afn;Xs;JNE	at;MOVL	$2, R8;Yk;at:;LEAL	2(R10), R11;Asy;XORL	$-128, R11;MOVBLZX	R11B, R12;CMPL	R12, $63;JLS	au;MOVL	$2, R8;Yk;au:;AlO;JMP	ax;av:;ANDL	$15, R11;Ane;MOVQ	·_consts+232(SB), R12;ADDL	R11, R12;MOVBLZX	(SI)(R12*1), R12;LEAL	1(R10), R13;Yx;Adr;SHRL	$5, R13;MOVLQSX	R13, R13;BTL	R13, R12;JCS	aw;Th;Yk;aw:;ApF;Anh;Ans;Rk;ax:;AjR;AeD;ORL	R13, R11;Ane;CMPL	CX, R8;JEQ	b0;ay:;LEAL	(R10)(CX*1), R8;By;Asz;XORL	$-128, R8;Mx;Ael;JHI	az;SHLL	$6, R11;ORL	R11, R8;MOVL	R8, (SI)(DI*1);Ag4;JMP	b1;az:;Ie;b0:;AsH;Pc;b1:;MOVB	DIB, (SI)(R9*1);Cm;b2:;Az;Bk;JGE	b3;Bg;Aa;Ag;Ae;Af;Ad;AfI;Lj;Qd;MOVQ	56(SP), R10;Ah9;Be;Ab;b3:;MOVL	(SI)(DI*1), R9;Dd;Bs;CMPL	R9, $10;Bs;AsA;Axn;AbL;AtK;AaO;JHI	b4;AhE;AcT;JMP	bl;b4:;AbN;Ake;Ahy;AsF;AbJ;Se;JLT	b5;AaO;Iq;JMP	bk;b5:;Ng;SUBL	R9, R12;AgF;JNE	b6;Qz;Iq;Aa9;b6:;CMPL	R13, $-32;JCC	b8;CMPL	R13, $-62;JCC	b7;Qz;Iq;Aa9;b7:;ANDL	$31, R13;Afn;Iq;JMP	bg;b8:;CMPL	R13, $-17;JLS	bd;ADDL	$-240, R15;AbJ;CMPL	R13, $-12;JLS	b9;Qz;Iq;Aa9;b9:;LEAL	1(R9), R13;Yx;MOVL	R13, 40(SP);SHRL	$4, R13;Ba2;ADDL	BX, R13;Ake;Ahy;MOVLQSX	R15, BX;BTL	BX, R13;JCS	ba;Qz;Ad;Iq;Aa9;ba:;MOVL	40(SP), R13;ApE;SHLL	$6, R15;ORL	R15, R13;Afn;AgG;JNE	bb;Qz;Ad;AeJ;Aa9;bb:;LEAL	2(R9), R15;AlA;XORL	$-128, R15;MOVBLZX	R15B, BX;CMPL	BX, $63;JLS	bc;Qz;Ad;AeJ;Aa9;bc:;MOVL	$3, BX;JMP	bf;bd:;Apy;Afn;Ba1;ADDL	R13, R15;AlA;LEAL	1(R9), BX;MOVBLZX	(SI)(BX*1), BX;MOVL	BX, 40(SP);SHRL	$5, BX;MOVLQSX	BX, BX;BTL	BX, R15;JCS	be;Qz;Ad;Iq;Aa9;be:;MOVL	40(SP), R15;ApF;MOVL	$2, BX;bf:;AjR;AeE;AjO;AbJ;CMPL	BX, R12;JEQ	bi;Zv;Au4;Ad;bg:;LEAL	(R9)(R12*1), R15;Eg;AlA;XORL	$-128, R15;AeE;CMPL	R15, $63;JHI	bh;AjR;AjO;AbJ;Uz;Qz;JMP	bk;bh:;Qz;Aa9;bi:;Qz;Ad;bj:;AsH;bk:;MOVB	R12B, (SI)(R8*1);bl:;JHI	b2;Cm;bm:;Al;Ac

TEXT ·Fn28(SB), $0-20
Ai;Ah;Ak;Uk;LEAL	-48(BX), DX;CMPL	DX, $10;Va;Co;Ci;a0:;AgA;So;CMPL	BX, $196606;AdX;Tg;Bp;a1:;Bz;Ex;AjX;Ba6;Ad6;Ayq;SHLL	$5, BX;Ix;SHRL	$3, DI;Apz;ORL	DI, BX;Ad6;MOVBLZX	(BX)(DX*1), DX;ANDL	$7, CX;SHRL	CX, DX;Ad8;Ft;a2:;Bw;Ab6;Gd;a3:;Av;Ac

TEXT ·Fn283(SB), $64-12
Ai;Ah;Ak;Mp;Ly;Ax;Lx;Aa;Ag;Ae;Af;Ad;Jp;Ab;a0:;Bz;a1:;Oi;Ly;Jg;Aaq;Lx;Aa;Ag;Ae;Af;Wv;Ad;Jp;Ab;a2:;Ic;Arv;MOVBLZX	(DX)(DI*1), R8;ADDL	(DX)(SI*1), R8;Anv;Ahl;My;AgN;JHI	a3;AcO;AhC;AcS;Fw;a3:;Ht;Agr;MOVBQSX	(R9), R9;MOVBLZX	R9B, R10;LEAL	12(BX), R11;AuF;Dd;JLT	a4;Fa;Jw;a4:;SUBL	R8, SI;Xt;Fm;Fa;Hy;a5:;CMPL	R9, $-32;Xx;CMPL	R9, $-62;JCC	a6;Fa;Hy;a6:;ApB;AnB;Iq;Dx;a7:;CMPL	R9, $-17;Rg;ADDL	$-240, R10;AuF;CMPL	R9, $-12;On;Fa;Hy;a8:;Ari;Alx;Adx;SHRL	$4, R9;MOVQ	·_consts+240(SB), R13;ADDL	R13, R9;Agr;MOVBQSX	(R9), R9;MOVLQSX	R10, R13;BTL	R13, R9;Acy;Fa;Hy;a9:;ANDL	$63, R12;SHLL	$6, R10;ORL	R12, R10;AuF;CMPL	SI, $2;Kr;MOVL	$2, SI;Hy;aa:;LEAL	2(R8), R9;Alx;XORL	$-128, R9;MOVBLZX	R9B, R12;CMPL	R12, $63;Nu;MOVL	$2, SI;Hy;ab:;MOVL	$3, R12;Gp;ac:;ANDL	$15, R9;AnB;MOVQ	·_consts+232(SB), R10;ADDL	R9, R10;Ayt;LEAL	1(R8), R12;MOVBLZX	(DX)(R12*1), R12;AbG;SHRL	$5, R12;MOVLQSX	R12, R12;BTL	R12, R10;JCS	ad;Fa;Hy;ad:;ApE;Kf;Au1;AeJ;ae:;SHLL	$6, R10;Yy;ORL	R10, R9;AnB;CMPL	R12, SI;Acz;af:;LEAL	(R8)(R12*1), SI;Cn;AeC;XORL	$-128, SI;Yz;Aqi;JHI	ag;SHLL	$6, R9;ORL	SI, R9;AnB;LEAL	1(R12), SI;Jw;ag:;MOVL	R12, SI;ah:;AyL;ai:;Vl;aj:;AcO;Abl;LEAL	-48(DI), R8;AaQ;JCC	ak;Ia;Ri;ak:;AbO;Oi;Ea;Gx;Aa;Aj;CALL ·Fn27(SB);Bl;Bq;Qo;Qm;Bm;Qv;Jx;Cu;Ad;Js;Abo;al:;Cl;Db;My;LEAL	-45(SI), DI;Aef;Mu;CMPL	SI, $95;Bs;Ea;Ac

TEXT ·Fn284(SB), $112-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ds;Yr;Tj;ArT;Aaa;MOVL	(R11)(R8*1), DI;Aeg;Pr;Wn;Zv;Ar8;MOVL	(R13)(R8*1), R15;MOVL	(R12)(R8*1), DX;Aqc;AaX;AwF;Adq;LEAL	(R15)(R15*1), R10;Aeg;CMOVLCS	R10, DI;CMPL	DI, $8;AlP;CMOVLHI	DI, R10;Ne;He;Db;MOVQ	·_consts+152(SB), DI;No;Di;Bh;Bf;Cf;Dt;AcE;Ca;Dg;AbV;Ep;AdV;Fe;Px;Dc;Pa;At;Ct;Au;Bq;Do;Hj;Bp;a1:;MOVQ	·_consts+160(SB), DI;No;Di;Bh;Bf;Cf;Dt;Sp;Ca;Dg;AbV;Aok;MOVQ	Ty5(SB), DI;AgQ;Mb;Mo;AbD;Gs;Cq;At;Lz;Au;Ee;Ky;AfD;Js;Dl;a2:;Es;Mf;AuO;Hr;Ah2;Add;MOVL	(SI)(R11*1), DI;An;AfL;Hn;Afc;Gv;Ab;Ad;a3:;MOVL	DX, (R8)(R12*1);SUBL	R10, DI;Cl;Ef;Af3;AdT;LEAL	(DX)(R10*1), BX;Ar;Aa;Aj;Am;Bb;Xp;Ab;An;Ad;AfI;Ab0;Hr;Add;a4:;MOVL	(R8)(R11*1), DI;MOVL	DI, (R8)(R9*1);a5:;MOVWLZX	DI, DX;He;Fk;Af3;Kc;Aar;Bv;MOVQ	CX, 80(SP);Hw;Dk;a6:;Bf;Ac;a7:;Gv;a8:;Ahs;Cd;JGE	a9;Wh;Aa;Ag;Ae;Af;Aol;Wz;Lj;Ab0;Add;Cb;Ab;a9:;MOVL	(R8)(DX*1), SI;ADDL	DI, SI;Cn;AyE;Atw;ADDL	DI, R10;Cs;Asv;Rb;JGT	aa;Dd;Nt;Ap4;JCC	ae;MOVQ	·_consts+248(SB), R9;Ax7;Ck;AtC;Dx;aa:;AgK;Ji;Ap4;JCC	ae;MOVQ	·_consts+264(SB), R12;LEAL	(R12)(R10*4), R10;Cs;Azs;Dx;ab:;CMPL	R9, $3;Le;Ap4;JCC	ae;MOVQ	·_consts+256(SB), R9;Ax7;Ck;Ac6;ac:;Zz;Dx;ad:;CMPL	R9, $4;Io;MOVL	$4, R9;Dx;ae:;Km;af:;MOVB	R9B, (R8)(SI*1);MOVWLZX	(R8)(R11*1), SI;Uy;MOVWLZX	DI, R9;CMPL	SI, R9;JHI	a7;Gv;Da;ag:;Fr;Ey;Aq;Ap;ah:;Ao;ai:;Fr;Aw;Aq;Ap;aj:;Ao;Cx

TEXT ·Fn288(SB), $144-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;AkU;Ave;Tj;Dp;Bs;Ne;LEAL	12(BX), R11;Al7;Zv;MOVQ	R12, 112(SP);Xi;Ri;a1:;Za;a2:;He;JGE	ab;Abd;AuM;AtA;AiE;Zy;Uy;Fk;Aip;AxO;LEAL	1(R15), R15;Ahk;MOVL	(R8)(DX*1), CX;MOVL	(R8)(R13*1), R9;ApZ;JCC	a5;Auq;MOVQ	R13, 112(SP);AuB;Aj4;CMPL	R15, CX;CMOVLCS	CX, R15;CMPL	R15, $8;AeM;CMOVLHI	R15, CX;Ais;Dd;Ed;Aw2;Jt;Ff;Bh;Bf;Cf;Gm;AcE;Ca;Fd;AnZ;Aan;MOVQ	Ty3(SB), R8;Acu;Px;Mo;Dy;Cq;Kz;Lz;La;Bq;Do;Jn;Cj;a3:;Aw3;ADDQ	R15, R8;Ff;Bh;Bf;Cf;Gm;Sp;Ca;Fd;MOVQ	(R8)(SI*1), R15;Aan;MOVQ	Ty5(SB), R8;CMPQ	R15, R8;Mb;Mo;Kd;Cq;Kz;Lz;La;Ee;Ky;Mq;Js;Dl;Qr;a4:;Adg;Abr;MOVL	R10, (SI)(DX*1);Zq;AtG;MOVQ	112(SP), R13;Hn;Abz;Dl;Cu;Abu;a5:;Af2;MOVQ	SI, 96(SP);MOVL	R9, (R8)(R13*1);LEAL	(R11)(R9*1), BX;Ar;Aa;Aj;Am;Bb;Xp;Zq;AfA;MOVL	(R8)(DX*1), SI;Bd;LEAL	(SI)(DI*1), SI;LEAL	1(SI), SI;MOVL	SI, (R8)(DX*1);Ab;An;Ad;Aim;AuC;Iv;Zy;MOVQ	96(SP), SI;a6:;El;Dq;AoK;MOVQ	R8, 128(SP);Kc;Ame;AxD;Adp;Aa;Aj;Am;Bb;Hp;Ab;Ad;AdG;Aje;Aim;At7;Iv;Avp;a7:;Lo;Amc;ADDL	(R8)(R10*1), DI;Sl;Br;MOVB	$0, (R8)(DI*1);Aep;Ac6;LEAL	1(R10), R13;LEAL	20(BX), R15;MOVL	(R8)(R15*1), CX;Aty;ApY;AaY;Aur;MOVL	R15, 84(SP);AkJ;CMPL	R13, R10;CMOVLCS	R10, R13;Ap9;AeM;CMOVLHI	R13, CX;Aiq;Id;SHLL	$3, R10;Dh;Fx;Aw1;Apv;Ff;Bh;Bf;Cf;Gm;Rh;Ca;Fd;Afz;Lv;Qu;AaU;Io;Dc;Pa;Kz;Ct;La;Bq;Do;Jn;Dr;a8:;BaY;Apv;Ff;Bh;Bf;Cf;Gm;Pv;Ca;Fd;Afz;Lv;Af6;AgP;Hz;Bu;Gs;Kz;Bt;La;Ee;Ky;Mq;Js;Dl;Qr;a9:;Adg;Es;MOVL	R9, (SI)(DX*1);Adh;AzA;LEAL	1(R13), R9;Iv;Avp;Hn;Iw;Aac;AbN;Dl;Cu;MOVL	88(SP), DI;Aiv;aa:;MOVL	R13, (R8)(R9*1);Lf;Bv;AzT;Lf;Md;Bv;MOVL	R12, (R8)(CX*1);MOVL	BX, (R8)(DI*1);MOVWLZX	(R8)(R9*1), DX;Acv;ab:;Bf;MOVWLZX	DX, AX;Bn;Ac;ac:;Jd;Aw;Aq;Ap;ad:;Ao;ae:;Jd;Aq;Ap;af:;Ao;ag:;AdQ;Gl;Aq;Ap;ah:;Ao;ai:;Ev;Gl;Aq;Ap;aj:;Ao;ak:;Aj2;al:;AiK;Afm;Bh;Cc;JGE	am;Af2;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;AfA;Aim;Gr;Ae6;Pg;Adc;Bx;Ab;am:;LEAL	4(R11), R15;Eg;Azt;Aqc;Abb;MOVL	(R8)(R12*1), BX;Aab;Bh;ADDL	(R8)(DX*1), BX;Bf;Aa;Aj;Am;Bb;CALL ·Fn15(SB);Fu;Ba;Cv;Qn;Bm;JEQ	ao;Bi;An;Ad;Bd;Aim;Gr;Ae6;Pg;Adc;MOVQ	SI, R15;Ki;MOVQ	R15, R8;an:;INCL	R13;Ap5;St;Cm;ao:;Bi;An;Ad;Bd;Aim;Adb;AwN;Hn;Uf;Bp

TEXT ·Fn289(SB), $72-12
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Vq;Dd;Bs;AoR;Ags;Di;Bh;Bf;Cf;Dt;Yf;Ca;Dg;Mm;Ep;Hv;Gw;Fm;Xc;Dc;Kd;At;Ct;Au;Ab;Ej;Ce;Ad;Hk;a1:;Nv;AsN;Afv;Oo;Vq;Dd;Du;AoR;Ags;Di;Bh;Bf;Cf;Dt;Aa4;Ca;Dg;Mm;Ep;Hv;Gw;Ed;Ads;Dc;Kd;At;Ct;Au;Bq;Awb;Qm;Cu;Ad;Oq;a2:;LEAL	20(BX), CX;AsM;Afv;Bf;Ac;a3:;Ek;Aw;Aq;Ap;a4:;Ao;a5:;Ek;Aw;Aq;Ap;a6:;Ao;Cx

TEXT ·Fn29(SB), $64-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Abh;Ea;MOVL	$16, BX;Aa;Aj;Nq;Bl;Bq;Hj;Bm;Bs;Aua;Qo;Aaq;Kn;Cj;a1:;Bc;a2:;Aao;Fn;Ac;a3:;AgZ;Br;AcS;Jf;a4:;Dj;Cd;Jv;AbO;Cu;Aa;Ag;Ae;Af;Bq;Wv;Abo;Cb;At0;a5:;CMPL	SI, $16;Ed;Bp

TEXT ·Fn290(SB), $0-20
Ai;Ah;Ak;Arj;Ace;AcZ;Av;Ac

TEXT ·Fn291(SB), $0-20
Ai;Ah;Ak;Aru;Ace;AcZ;Av;Ac

TEXT ·Fn292(SB), $0-20
Ai;Ah;Ak;Ahg;Ace;AcZ;Av;Ac

TEXT ·Fn293(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;AcO;Fb;Aga;AkL;By;Kt;AkK;Md;Bv;Gq;Oz;Afg;Ex;Gq;AgX;Bn;Ac

TEXT ·Fn294(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;Ak4;Fb;Aga;AkL;By;Kt;AkK;Md;Bv;Gq;Oz;Afg;ArI;Gq;AgX;Bn;Ac

TEXT ·Fn295(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;LEAL	96(BX), SI;AgS;Agp;Aex;Ad3;Gq;Br;Fb;Aff;Bw;Ew;LEAL	84(BX), CX;Gq;LEAL	(CX)(SI*8), AX;Bn;Ac;a0:;Bc;Bn;Ac

TEXT ·Fn296(SB), $0-20
Ai;Ah;Ak;As;Bz;ADDL	$96, BX;AgS;ADDL	(DX)(BX*1), CX;Ad5;MOVL	(DX)(CX*1), AX;Av;Ac

TEXT ·Fn297(SB), $64-20
Ai;Ah;Ak;As;Bz;Aaq;LEAL	60(BX), SI;LEAL	(CX)(CX*4), CX;Xf;Agp;AbA;Dn;LEAL	38(CX), SI;Cm;a0:;ADDL	$20, SI;a1:;Dj;Cd;Jg;AbO;Aa;Ag;Ae;Af;Ah6;Wv;Abo;Cb;Ab;a2:;Wq;Bbo;BTL	$3, DI;Ok;ADDL	$-6, SI;Cn;AdW;CMPL	SI, $65535;Ed;Ar;Dw;a3:;Aro;AoY;Ra;Xy;BTL	$1, DI;Ju;Ar;Dw;a4:;Ra;Em;Ar;Dw;a5:;BTL	$8, DI;Acw;Cy;Dw;a6:;Bv;AjL;Bw;AjQ;Tg;a7:;Rx;Fc;Av;Ac

TEXT ·Fn298(SB), $80-28
Ai;Ah;Ak;As;Bo;Bz;Aeq;Fb;Ga;Eb;Ew;Eu;Df;Eo;Ge;AfX;Ady;AcN;AeS;Sg;Bp;a0:;Eq;AeF;Bn;Ac;a1:;ADDL	$8, R9;a2:;Mh;Tx;Ma;Ul;Jh;Gl;Aa;Ag;Ae;Af;An;AbY;Ad;Ir;Bd;Ll;Kb;Uc;Ab;a3:;LEAL	4(R9), R11;Ch;Ti;Xr;Hz;Zu;Ti;Adx;ADDL	(DX)(R12*1), R11;Aku;Lb;Anf;Qx;Cg;a4:;Uz;a5:;Ma;Ul;Yb;AiG;Gl;Aa;Ag;Ae;Af;An;AbY;Ad;Ir;Bd;Ll;Kb;Ah9;AeZ;Uc;Ab;a6:;AqK;Eh;AyB;LEAL	(R12)(CX*1), R15;Eg;MOVBLZX	(R15)(DX*1), R15;AaP;Fx;Se;Dq;Il;Ye;Ij;Dm;a7:;Ij;Dm;a8:;Il;AcD;a9:;Ij;Dm;aa:;AaP;Vn;AlG;CMOVLHI	R12, R11;ab:;Ei;Ol;ac:;Re;CMPL	SI, R10;Db;Aa6;ad:;Eq;AiB;Bn;Ac

TEXT ·Fn299(SB), $88-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Ay;ADDQ	·_consts+152(SB), SI;Cp;Ahq;Gk;Kg;Kq;Nu;Jo;Cr;Ql;Lw;Qu;Pn;Kr;Dc;MOVL	$168, BX;At;Ct;Au;Zt;Bq;Do;AdT;Qm;Af5;Iw;MOVL	$76, DI;Cu;Ar;Aa;Aj;Am;Bb;Xp;Is;LEAL	140(CX), SI;Hb;Afw;LEAL	132(CX), SI;MOVQ	$-4294967296, R8;AoC;LEAL	124(CX), SI;Bab;LEAL	116(CX), SI;Afw;LEAL	108(CX), SI;AoC;LEAL	100(CX), SI;Bab;LEAL	92(CX), SI;Afw;LEAL	84(CX), SI;AoC;LEAL	76(CX), SI;MOVL	$4294967295, R8;AoC;LEAL	148(CX), SI;Afw;LEAL	156(CX), SI;Afw;LEAL	164(CX), SI;MOVL	$0, (DI)(SI*1);MOVQ	·_consts+152(SB), SI;Xl;Cp;Hl;Gn;Ab;Gk;Kg;Kq;Pt;Jo;Cr;Ql;Lw;Qu;Pn;Fx;Dc;MOVL	$192, BX;At;Ct;Au;Bq;Do;Lj;LEAL	24(DI), R8;LEAL	32(DI), R9;Ak5;LEAL	44(DI), R11;MOVQ	168(CX), R12;Afb;MOVL	$8, (SI)(R9*1);MOVL	(SI)(R11*1), R8;AtH;CMPL	R8, $7;JHI	a3;Mi;Nf;Dh;Db;BaW;Hg;Cp;LEAQ	-1(R12), R8;AoD;Awh;Fe;Ps;Awe;Cr;AvW;Kh;Qu;Uv;Ez;Bu;Cu;MOVL	$192, BX;At;Bt;Au;Bq;Do;Jn;Bp;a1:;MOVQ	·_consts+160(SB), R8;Hg;Cp;LEAQ	-1(R12), R8;AoD;Awh;Fe;Pr;Awe;Cr;AvW;Kh;Af6;CMPQ	AX, SI;Fl;Bu;Cu;MOVL	$192, CX;At;Bt;Au;Ee;Ky;Mq;Js;Dl;Qr;a2:;Vz;MOVL	$8, (SI)(DX*1);Mz;Iw;AfV;Lj;a3:;MOVL	BX, (SI)(R10*1);MOVQ	R12, 168(CX);Qh;Fn;Ac;a4:;Aw;Aq;Ap;a5:;Ao;a6:;Aq;Ap;a7:;Ao;a8:;Fr;Aq;Ap;a9:;Ao;aa:;Fr;Aq;Ap;ab:;Ao;Cx

TEXT ·Fn300(SB), $0-16
Ai;Ah;Ak;As;LEAL	76(BX), DX;Aps;MOVL	CX, (DX);Ac

TEXT ·Fn301(SB), $72-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Ge;Bg;Aa;Ag;Ae;Af;Ad;Bd;Be;Ab;a0:;Ay;AmF;AbA;LEAL	-32(CX), R8;Jl;LEAL	48(BX), R8;Zb;Ahh;Zb;LEAL	28(BX), R8;Zb;Arz;AvS;LEAL	-8(CX), R9;AwJ;Asa;AvS;AqW;AwJ;Br;AnV;AqY;MOVQ	DI, (SI)(R8*1);Az;Al;Agm;ADDL	$-24, CX;Aa;Aj;Am;CALL Fn302(SB);Ab;Bz;AbS;LEAL	56(SI), DI;Fy;Dn;Cl;Bs;AfW;Wh;LEAL	52(SI), CX;Gq;Xk;Lp;Ci;a1:;LEAL	164(SI), CX;MOVB	$1, (DX)(CX*1);LEAL	80(SI), CX;Aun;LEAL	140(SI), CX;AbT;LEAL	165(SI), CX;MOVW	$0, (DX)(CX*1);LEAL	84(SI), CX;AsO;LEAL	167(SI), CX;Asj;Gy;Qk;Aun;LEAL	148(SI), CX;AbT;LEAL	156(SI), CX;AbT;Ah6;Am2;Rx;Ac;a2:;Ad3;a3:;Dj;Cd;AaZ;Wg;Ts;Aa;Ag;Ae;Af;Vu;Qp;AbS;Tk;Oq;Cb;Ab;a4:;Fp;AyM;Sl;Fh;Pc;Cm

TEXT ·Fn303(SB), $0-28
Ai;Ah;Ak;As;Bo;Uk;Cl;Za;CMOVLNE	DI, DX;Aks;Om;Ay;LEAL	112(BX), DI;MOVL	DX, (SI)(DI*1);ADDL	$108, BX;MOVL	CX, (SI)(BX*1);Aks;a0:;SETLS	CL;Gd;Bn;Ac

TEXT ·Fn304(SB), $104-28
Ai;Ah;Ak;As;Bo;Jm;AdD;Bz;Xk;Gq;LEAL	56(BX), R9;AeS;AkE;Rf;LEAL	52(BX), R10;Aen;Xf;Axk;Cm;a0:;LEAL	64(BX), CX;a1:;Un;Fy;Og;AaW;Alg;AgU;Agf;ADDL	(DX)(R9*1), DI;Ci;a2:;Ar6;a3:;AbQ;Iz;LEAL	4(DI), R11;ArU;Dn;MOVB	$1, (DX)(R9*1);MOVB	$1, (DX)(R10*1);AeP;Ti;El;Ef;Eu;AbR;Au8;Aar;AjB;AdP;Anf;MOVL	R12, 40(SP);Bv;Ajt;Br;MOVQ	DI, 56(SP);Xi;AaD;Dr;a4:;Ar;a5:;Aku;Xx;a6:;Gy;Asj;a7:;Rx;Ac;a8:;Ab;Ha;Rt;MOVL	SI, R15;Fq;a9:;Dj;Cd;AcB;AuW;MOVL	R15, 52(SP);Aa;Ag;Ae;Af;Ajl;Wz;Fq;Ha;Rt;Ajn;AbZ;Ah9;MOVL	40(SP), R12;Aib;AmE;Cb;Ab;aa:;Aqd;JCC	an;IMUL3L	$28, R13, R8;ADDL	(DX)(CX*1), R8;LEAL	16(R8), SI;Fb;IMUL3L	$28, R15, AX;ADDL	(DX)(DI*1), AX;LEAL	16(AX), DI;Fy;Hx;JEQ	ai;By;Kt;Nd;As0;CMPL	AX, R8;JHI	af;JCS	ah;Cn;An2;Agy;JCS	ab;Apk;Fb;In;ab:;SHRQ	$56, SI;ac:;Br;AnT;ADDL	R8, SI;AaK;JCS	ad;ADDL	$16, DI;Fy;Gp;ad:;SHRQ	$56, DI;ae:;ADDL	AX, DI;Hx;JCC	ag;af:;Ayi;Ri;ag:;AcE;ah:;Asl;LEAL	1(R15), SI;Aa7;ai:;LEAL	24(R8), SI;Fb;LEAL	24(AX), DI;Fy;Hx;JEQ	ak;aj:;Ayi;Asl;ak:;INCL	R15;al:;INCL	R13;Au6;am:;Aqa;Acx;Ab;Gy;Fq;Cg;an:;Afs;Da

TEXT ·Fn305(SB), $0-20
Ai;Ah;Ak;As;Bz;Aeq;LEAL	20(BX), DI;Fy;Arx;Kt;Fb;AaR;Ok;AdY;Mx;Hx;SETEQ	R9B;Yy;TESTL	R9, R8;Ld;Bc;Dw;a0:;Yt;Kt;Fp;AeS;Sk;Ju;Arn;ArT;AhQ;Ti;Sk;Db;Ut;Ju;a1:;Hx;Du;Bc;Dw;a2:;Sk;De;Bc;Dw;a3:;Ut;Ef;Bc;Dw;a4:;LEAL	20(CX), DI;Fy;Hx;Aa1;Bc;Dw;a5:;Ic;Fb;Alk;Fy;Hx;Yf;Co;Dw;a6:;SETEQ	SIB;Agm;Vp;Ad3;AlD;Gq;Akr;Age;Tg;ANDL	CX, AX;a7:;Av;Ac

TEXT ·Fn306(SB), $0-20
Ai;Ah;Ak;As;Bz;Aeq;Fb;LEAL	16(CX), DI;Fy;Hx;Rf;Bc;Cg;a0:;Ic;Fb;Ix;Fy;Hx;Ns;Bs;Bc;Cg;a1:;Abe;Fb;Ahc;Fy;Hx;Aa3;Bc;Cg;a2:;AkY;Fb;LEAL	20(CX), DI;Fy;Hx;AaX;Bc;Cg;a3:;Ahl;Fb;Alk;Fy;Hx;Aa4;Co;Cg;a4:;SETEQ	SIB;Apj;Vp;Ad3;AlD;Gq;Akr;SETCC	CL;Tg;ANDL	CX, AX;a5:;Av;Ac

TEXT ·Fn307(SB), $136-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Ahh;Au7;Zd;Dd;Db;Az;Al;Ar;Aa;Aj;Am;ApH;Bl;Ba;Gh;Bm;De;Cv;Bi;An;Zf;Jc;Ad;a1:;LEAL	48(BX), R9;Avf;AhY;LEAL	36(BX), R11;AiE;Dp;Du;AzF;Aco;AcG;LEAL	52(BX), DI;Am7;Sq;a2:;Hw;Op;Cg;a3:;Bc;a4:;AdN;Av;Ac;a5:;Ml;MOVL	(SI)(R12*1), R13;LEAL	(DI)(DI*2), R15;AqL;Aaa;Ch;MOVL	(R11)(SI*1), AX;Aec;Ez;LEAL	140(BX), AX;MOVL	(AX)(SI*1), R9;Az9;LEAL	1(R9), R11;MOVL	R11, (SI)(AX*1);Wo;Hi;a6:;AiL;AbB;AzH;AqL;Ag9;Ch;MOVWLZX	(SI)(R11*1), R11;LEAL	4(CX), AX;MOVW	R11, (SI)(AX*1);AqL;Ahd;Ch;AtJ;LEAL	56(BX), AX;MOVL	AX, 88(SP);MOVL	(SI)(AX*1), R13;Acp;Ps;LEAL	80(BX), R13;INCL	(SI)(R13*1);LEAL	52(BX), R13;AgW;Agg;Axp;LEAL	4(R11), R13;Ch;MOVL	(R13)(SI*1), AX;MOVL	$-1, (SI)(R13*1);AtJ;AmV;Dk;a7:;LEAL	68(BX), R13;Ar7;Al8;Ka;a8:;LEAL	6(CX), AX;MOVW	R13, (SI)(AX*1);LEAL	8(CX), R13;MOVL	R11, (SI)(R13*1);Dp;Mv;Agc;ADDL	(SI)(R8*1), DI;AgU;Ao5;Cl;Lb;AwU;MOVQ	DX, 104(SP);Abs;LEAL	(DX)(R15*8), CX;LEAL	24(CX), CX;Ab;Ae1;Aa;Aj;Am;Bb;Hp;MOVQ	104(SP), DX;Av2;Zf;a9:;DECL	(SI)(R8*1);Ri;aa:;Aml;LEAL	-1(R10), R11;CMPL	DI, R11;AcA;AzD;LEAL	(R11)(R15*8), R13;AqC;LEAL	(R11)(R10*8), AX;LEAL	-24(AX), AX;LEAL	(R11)(R10*8), CX;LEAL	-8(CX), CX;Bv;MOVQ	(SI)(CX*1), CX;LEAL	(R11)(R15*8), R9;LEAL	16(R9), R9;Ck;MOVQ	CX, (SI)(R9*1);LEAL	(R11)(R10*8), R9;LEAL	-16(R9), R9;Ck;Ai9;LEAL	(R11)(R15*8), R10;Asb;Cs;AwR;Abz;Ai9;Aac;AwR;DECL	(SI)(R8*1);Alg;Cl;JEQ	ai;MOVL	(SI)(R12*1), R10;AqF;Ahd;Ch;Ka;AmQ;Ah1;Uu;Nu;AbN;AgW;Agg;Axp;In;ab:;Ar7;ac:;LEAL	-1(DI), R13;SHRL	$1, R13;LEAL	(R13)(R13*2), R13;LEAL	(R10)(R13*8), AX;ArQ;Nd;MOVL	(AX)(SI*1), AX;CMPL	AX, R12;JCC	ad;Adx;AkH;SHLL	$2, AX;Axo;Gp;ad:;LEAL	64(BX), AX;ae:;LEAL	(R10)(R15*8), R12;LEAL	18(R12), R12;Dz;Ny;ANDL	$4095, R12;LEAL	4(R11), CX;Li;AgC;Pw;LEAL	(R10)(R13*8), CX;LEAL	18(CX), CX;Bv;Li;ANDL	$4095, CX;LEAL	4(AX), BX;AlV;AgB;Sp;Ch;IMUL3L	$28, R12, R12;ADDL	(SI)(R11*1), R12;Wk;Ka;Auf;IMUL3L	$28, CX, AX;Axo;Auf;Ny;Uu;Mb;AqF;Ag9;Ch;MOVWLZX	(R11)(SI*1), R11;LEAL	(R10)(R13*8), R12;Aha;Dz;Bby;Uu;Ya;Pw;Hy;af:;AqF;Asc;Ch;Ka;AqE;Asb;Cs;Aza;CMPL	SI, R11;Pw;Hy;ag:;Pw;ah:;Az;Ab;Al;Ae3;Ec;Ke;Aa;Aj;Am;Bb;CALL ·Fn323(SB);Ba;Cv;Qn;Hi;Ajy;Zf;Yi;ai:;Az;Ab;Al;Ae3;Ec;Ke;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn324(SB);Ba;Cv;Qn;Hi;Ajy;Zf;Yi;aj:;Ait;ak:;Amk;MOVL	CX, (SI)(R9*1);al:;Co;Bg;Ba;Cj;am:;An;AmS;AbQ;Iv;Jc;Iz;Ad;Zf;an:;Az;Bk;JGE	ao;Mh;Bg;Aa;Ag;Ae;Af;AmS;Kb;Iv;Be;Ab;ao:;Az;Al;Mj;Gs;Aa;Aj;Am;Bb;CALL ·Fn323(SB);Ab;Bz;MOVL	96(SP), SI;Ac8;INCL	R8;Dn;Anv;Abm;Azw;Acn;JHI	am;An;Rp;AbQ;Iv;Ud;Jc;Ad;ap:;Ah2;Dp;JEQ	ar;Aml;CMPL	R10, $2;JCS	aq;AoL;Aiz;Ml;Ah1;AiH;LEAL	32(R12), R13;Nw;Ke;Km;AcH;aq:;Hw;Sg;Cg;ar:;Hw;Op;Cg;as:;ADDL	$24, R13;MOVL	96(SP), DI;Au5;Aah;Zf;at:;Az;Bk;JGE	au;Au2;Wn;Adq;Bg;Aa;Ag;Ae;Af;An;Ad;Ajc;Hr;Tq;Iv;MOVL	80(SP), R12;Aig;MOVL	56(SP), R15;Be;Ab;au:;Afo;Jj;LEAL	(R9)(R9*2), R8;LEAL	(R12)(R8*8), R8;Alp;By;Qa;AaR;JLS	av;Anr;JMP	aw;av:;Anr;MOVL	R9, R15;aw:;LEAL	1(DI), R8;Acn;JNE	as;Zf;Hi;Anr;Sg;Cg

TEXT ·Fn309(SB), $120-12
Ai;Ah;Ak;Fv;LEAL	48(BX), DX;Abk;LEAL	40(BX), DI;As6;Gu;Ra;Rf;Eu;Df;MOVQ	CX, 104(SP);Anb;Aup;Alf;Any;LEAL	36(BX), R10;AuI;Cm;a0:;Kj;Ac;a1:;Oj;Aca;Jg;Aft;Kk;Aa;Ag;Ae;Af;AvY;Rm;Ad;Vy;Wb;Ku;Tl;AfO;Ab;a2:;Eb;JEQ	ai;Ar7;MOVL	R11, 40(SP);AiD;MOVQ	R12, 96(SP);LEAL	56(BX), R13;Adq;Aah;MOVQ	R15, 88(SP);By;Aas;Cj;a3:;Ab;Rm;Ad;Wb;Oc;At1;Aig;MOVQ	88(SP), R15;Wx;Tu;Tl;a4:;Oj;Aca;Jv;Ady;Kk;Aa;Ag;Ae;Af;AvY;Ir;Oc;At1;MOVQ	96(SP), R12;Aig;MOVQ	88(SP), R15;AfO;a5:;AoF;MOVL	(R12)(CX*1), AX;LEAL	-1(SI), R10;SHRL	$1, R10;LEAL	(R10)(R10*2), BX;AqU;LEAL	(AX)(SI*8), DI;LEAL	4(DI), DI;Br;MOVL	(DI)(CX*1), DI;MOVL	(R13)(CX*1), DX;LEAL	(AX)(BX*8), R13;LEAL	(AX)(SI*8), R9;CMPL	DX, DI;Aa2;Tv;Dw;a6:;AgU;Agf;ADDL	(CX)(R15*1), DI;Am8;AmA;a7:;LEAL	(AX)(BX*8), R15;Ahf;Eg;Al9;CMPL	R15, DX;Acx;Zx;Dr;a8:;LEAL	(R15)(R15*2), DX;SHLL	$2, DX;ADDL	(CX)(R8*1), DX;Anc;MOVL	40(SP), DX;a9:;LEAL	(AX)(SI*8), R15;LEAL	18(R15), R15;Eg;Al9;ApD;LEAL	4(R11), R8;Atx;AkC;Sp;LEAL	(AX)(BX*8), R8;LEAL	18(R8), R8;By;Atx;ANDL	$4095, R8;LEAL	4(DI), DX;AeN;CMPL	DX, R8;Rg;Aab;Axq;ADDL	(CX)(DX*1), R11;Aab;AeN;Br;Aqt;ADDL	(CX)(DI*1), R8;Pc;MOVL	(DI)(CX*1), DI;Akv;Ji;Aqx;Ag8;Cw;MOVWLZX	(CX)(DX*1), DX;Aqv;AkW;Br;MOVWLZX	(CX)(DI*1), DI;Akv;Mv;JHI	ac;Fs;aa:;Aqx;Aho;Cw;MOVL	(CX)(DX*1), DX;Aqv;AcP;Br;AlW;Akv;JHI	ac;Gp;ab:;Aa5;ac:;Anp;MOVQ	(DX)(CX*1), DX;Ke;MOVQ	(DI)(CX*1), R8;Awu;Aqx;Aho;Aqv;AcP;Br;MOVQ	(CX)(DI*1), DI;Cw;MOVQ	(CX)(DX*1), R9;MOVQ	DI, (CX)(DX*1);LEAL	(AX)(BX*8), DX;Ag8;Cw;AvF;LEAL	(AX)(SI*8), SI;Aer;Cn;MOVQ	(CX)(SI*1), DI;MOVQ	DX, (CX)(SI*1);MOVL	(CX)(R12*1), DX;LEAL	(DX)(BX*8), SI;Cn;MOVQ	R8, (CX)(SI*1);LEAL	(DX)(BX*8), SI;Sz;Cn;MOVQ	R9, (CX)(SI*1);LEAL	(DX)(BX*8), DX;Ag8;Cw;MOVQ	DI, (CX)(DX*1);Dp;Ed;Dx;ad:;Ab;Rm;Ad;Wb;Ku;Tl;Wx;Jw;ae:;Ab;Rm;Ad;Wb;Ku;Tl;Wx;Jw;af:;Ab;Rm;Ad;Wb;Ku;Tl;Wx;Jw;ag:;Ab;Rm;Ad;Wb;Ku;Tl;Wx;Jw;ah:;Ab;Rm;Ad;Wb;Ku;Tl;Wx;ai:;Abk;Jf;MOVL	SI, (CX)(DX*1);MOVL	(DI)(CX*1), R11;CMPL	R11, SI;Aa0;Aa6

TEXT ·Fn310(SB), $144-20
Ai;Ah;Ak;As;Bo;Bz;Abe;Atn;LEAL	-1(R8), R9;Ty;Qz;Lb;Eu;MOVQ	DX, 128(SP);Ow;MOVQ	R9, 120(SP);Atk;Axt;LEAL	(R11)(R12*8), R13;AgY;LEAL	(R11)(R8*8), R15;LEAL	-24(R15), R15;LEAL	(R11)(R8*8), BX;LEAL	-8(BX), BX;Dv;MOVQ	(DX)(BX*1), BX;LEAL	(R11)(R12*8), AX;LEAL	16(AX), AX;Nd;MOVQ	BX, (DX)(AX*1);LEAL	(R11)(R8*8), R8;LEAL	-16(R8), R8;By;MOVQ	(DX)(R8*1), R8;LEAL	(R11)(R12*8), R11;Asc;Ch;BaO;Wl;MOVQ	(DX)(R8*1), R8;AiN;BaO;Atn;Xw;Anz;Anv;Bw;Im;MOVL	(R9)(DX*1), SI;LEAL	(SI)(R12*8), R11;Ahd;Ch;Ti;LEAL	4(DI), R13;Atf;Aqd;Rf;Qh;AgW;Agg;ADDL	(DX)(AX*1), R11;Cm;a0:;LEAL	12(DI), R11;a1:;AuZ;LEAL	-1(CX), AX;SHRL	$1, AX;AkH;LEAL	(SI)(AX*8), BX;Ak8;Dv;Vp;Aed;AaW;Aut;LEAL	(BX)(BX*2), BX;SHLL	$2, BX;ADDL	(DX)(R15*1), BX;Ci;a2:;LEAL	12(DI), BX;a3:;LEAL	(SI)(R12*8), R15;LEAL	18(R15), R15;Eg;AhT;ApD;LEAL	4(R11), R13;AeQ;AgH;On;LEAL	(SI)(AX*8), R13;LEAL	18(R13), R13;Eh;AeQ;ANDL	$4095, R13;Yq;Kt;CMPL	R8, R13;Yf;AiF;Axq;ADDL	(DX)(R8*1), R11;AiF;Kt;Zu;IMUL3L	$28, R13, R13;ADDL	(DX)(R11*1), R13;AiN;Ti;Aei;Fm;Aya;ArB;By;AoY;LEAL	(SI)(AX*8), R11;Ag9;Ch;Bbt;Aei;Ef;Aa2;Oa;Dk;a4:;Aya;Alp;By;Kt;LEAL	(SI)(AX*8), SI;Sz;Cn;Fb;AgN;Aa2;Oa;Dk;a5:;Ps;a6:;LEAL	12(DI), SI;Adz;Lp;Ajx;Br;Xb;Iv;JMP	az;a7:;Oa;a8:;LEAL	12(DI), SI;Ady;LEAL	4(DI), R11;AiE;Zy;MOVQ	R12, 112(SP);Aus;MOVQ	R13, 104(SP);LEAL	4(DI), R15;Afp;Qh;MOVQ	AX, 96(SP);Br;Aot;Dm;a9:;Afg;Ue;Ac;aa:;MOVL	(R9)(DX*1), R13;AqC;AxX;Br;MOVQ	(DI)(DX*1), AX;LEAL	(CX)(CX*2), R15;AxZ;Cn;An2;MOVQ	SI, (DX)(DI*1);AxZ;Sz;Cn;An2;AxX;AcP;Br;MOVQ	(DX)(DI*1), R12;MOVQ	SI, (DX)(DI*1);LEAL	(R13)(R10*8), SI;Aer;LEAL	(R13)(R15*8), DI;AkW;Br;AnT;Cn;MOVQ	(DX)(SI*1), R10;Aws;Atm;LEAL	(SI)(R15*8), DI;Br;MOVQ	AX, (DX)(DI*1);Ayb;LEAL	8(AX), AX;Nd;MOVQ	R12, (DX)(AX*1);Ayb;LEAL	16(AX), AX;Nd;MOVQ	R10, (DX)(AX*1);Rw;Ir;Nl;Pg;MOVQ	104(SP), R13;Lm;Ajr;ab:;LEAQ	-1(R10), BX;Cd;AcC;Zw;Ab;Aa;Ag;Ae;Af;Tn;Ajd;Ir;Nl;Oa;An6;Iv;Pg;MOVQ	104(SP), R13;Lm;Cb;Rw;ac:;MOVQ	BX, 80(SP);AkJ;Mh;ORL	$1, R10;Acn;JCS	ad;Id;Sq;ad:;Wi;MOVL	(R9)(DX*1), BX;LEAL	(R10)(R10*2), DI;LEAL	(BX)(DI*8), AX;ArQ;Nd;As0;Ac2;CMPL	R11, AX;JHI	ae;AbP;Dx;ae:;AkH;SHLL	$2, AX;ADDL	(DX)(R12*1), AX;AmX;MOVL	48(SP), AX;af:;Axt;Axs;Alb;Cs;AhQ;Us;JCS	ag;Afd;Hy;ag:;AqC;SHLL	$2, R10;ADDL	(DX)(R13*1), R10;AiB;Vv;ah:;LEAL	(BX)(DI*8), R11;LEAL	18(R11), R11;Ch;Ti;ANDL	$4095, R11;LEAL	4(SI), R13;AeQ;Acp;JHI	ai;Rw;Wy;Tu;Nl;Id;Iv;Pg;Sq;ai:;LEAL	(BX)(R12*8), R13;LEAL	18(R13), R13;Eh;AeQ;ANDL	$4095, R13;LEAL	4(AX), R10;AhQ;Ap5;JLS	al;Cn;IMUL3L	$28, R11, R10;ADDL	(DX)(SI*1), R10;Tu;Fb;Afd;IMUL3L	$28, R13, R11;ADDL	(DX)(R10*1), R11;MOVL	R11, R10;AhQ;Oh;St;LEAL	(BX)(DI*8), SI;Aer;Cn;AdW;Axs;LEAL	16(R10), R10;Cs;MOVWLZX	(DX)(R10*1), R10;Oh;AcA;JHI	al;Rw;Wy;Ir;Nl;Id;Iv;Pg;Sq;aj:;LEAL	(BX)(DI*8), SI;Sz;Cn;Fb;LEAL	(BX)(R12*8), BX;Ali;Dv;Al0;CMPL	BX, SI;JHI	al;Rw;Wy;Ir;Nl;Id;Iv;Pg;Sq;ak:;AcF;al:;Rw;Wy;Ir;Nl;Id;Iv;Pg;Zk;Sq;am:;Rw;Wy;Ir;Nl;Id;Iv;Pg;an:;LEAL	(R10)(R10*1), R13;ArE;Aky;JCC	ax;MOVL	(R9)(DX*1), R12;Lk;AgW;LEAL	(R12)(R11*8), R8;LEAL	52(R8), R8;By;Kt;Atg;CMPL	R15, R8;JHI	ao;Rr;Yj;ao:;AgY;SHLL	$2, R8;ADDL	(DX)(AX*1), R8;Afs;Qd;ap:;LEAL	(CX)(CX*2), AX;LEAL	(R12)(AX*8), BX;Ak8;Dv;Vp;Aed;JCS	aq;Iy;Aa8;aq:;LEAL	(BX)(BX*2), BX;SHLL	$2, BX;ADDL	(DX)(DI*1), BX;Fi;AmC;ar:;LEAL	(R12)(R11*8), R15;LEAL	66(R15), R15;Eg;AhT;ApD;ArX;Fy;AaM;JHI	as;Rw;Wy;Ir;Nl;Oa;Iv;Pg;Lm;JMP	ax;as:;LEAL	(R12)(AX*8), DI;ArC;Br;Fy;ApC;LEAL	4(R8), BX;Vp;CMPL	BX, DI;JLS	av;Rq;IMUL3L	$28, R15, SI;ADDL	(DX)(BX*1), SI;Rq;Vp;Afs;Aqs;Apr;Oz;Fb;CMPL	SI, BX;JNE	au;AxR;LEAL	64(BX), BX;Dv;Axc;AxQ;Aer;Cn;AdW;CMPL	SI, BX;JEQ	at;JHI	av;Rw;Wy;Ir;Nl;Oa;Iv;Pg;Lm;JMP	ax;at:;AxR;LEAL	56(BX), BX;Dv;Vp;AxQ;Sz;Cn;Fb;CMPL	SI, BX;JHI	av;Rw;Wy;Ir;Nl;Oa;Iv;Pg;Lm;JMP	ax;au:;JLS	aw;av:;Rw;Wy;Ir;Nl;Oa;Iv;Pg;Lm;AbH;JMP	ax;aw:;Rw;Wy;Ir;Nl;Oa;Iv;Pg;Lm;ax:;Akt;Kr;Ab;Rx;Ac;ay:;Zh;Pf;Aal;Iv;AdJ;Ng;az:;LEAQ	-1(R10), BX;Cd;JGE	b0;Tr;Ab;Aa;Ag;Ae;Af;Rl;Ajd;Zh;Pf;Aal;An6;Iv;Cb;b0:;MOVQ	BX, 80(SP);Azw;LEAL	-1(CX), R12;Axi;AxT;Aen;LEAL	(R10)(CX*8), R15;Ahf;Eg;AhT;MOVL	(DX)(R11*1), AX;LEAL	(R10)(R13*8), R11;LEAL	(R10)(CX*8), BX;ApS;JHI	b1;MOVL	SI, R15;JMP	b2;b1:;Ax2;SHLL	$2, R15;ADDL	(DX)(R8*1), R15;Au6;MOVL	60(SP), R15;b2:;LEAL	(R10)(R13*8), R8;LEAL	4(R8), R8;By;Kt;CMPL	R8, AX;JCS	b3;Aad;JMP	b4;b3:;AgY;SHLL	$2, R8;ADDL	(DX)(DI*1), R8;Aad;Aah;b4:;LEAL	(R10)(CX*8), R8;LEAL	18(R8), R8;By;Kt;ANDL	$4095, R8;ArX;Fy;Acl;JLS	b8;AqD;ArC;Br;Fy;ApC;LEAL	4(R15), AX;As0;Agz;JLS	b7;Cn;Aqt;ADDL	(DX)(SI*1), R8;Afs;Fb;Wl;Aqs;Aj3;Br;Fy;Hx;JNE	b6;AqB;Aer;Cn;AoW;AqD;AkW;Br;MOVWLZX	(DX)(DI*1), DI;Hx;JEQ	b5;JHI	b7;JMP	b8;b5:;AqB;Sz;Cn;My;AqD;AcP;Br;MOVL	(DX)(DI*1), DI;Hx;JHI	b7;JMP	b8;b6:;JLS	b8;b7:;MOVL	R11, SI;An2;Dv;MOVQ	(BX)(DX*1), DI;AoJ;LEAL	(R10)(R13*8), BX;Ali;Dv;MOVQ	(DX)(BX*1), BX;AqB;Sz;Cn;MOVQ	(DX)(SI*1), R8;MOVQ	BX, (DX)(SI*1);LEAL	(R10)(CX*8), CX;AkV;Bv;MOVQ	(DX)(CX*1), BX;LEAL	(R10)(R13*8), SI;Aer;Cn;AvL;MOVQ	SI, (DX)(CX*1);MOVL	(DX)(R9*1), CX;AxA;Cn;Aws;AxA;Sz;Cn;MOVQ	R8, (DX)(SI*1);Axz;AkV;Bv;MOVQ	BX, (DX)(CX*1);El;JNE	ay;b8:;MOVQ	80(SP), AX;Bq;MOVQ	AX, 168(CX);Ac

TEXT ·Fn311(SB), $0-16
Ai;Ah;Ak;As;Ni;ArS;Aex;Vr;IMUL3L	$28, SI, DI;ADDL	(AX)(DX*1), DI;LEAL	-28(DI), DX;Cw;Ac1;AbE;Ama;Akk;Ok;Apo;BbB;SHRL	$2, R8;ANDL	$1, R8;Cm;a0:;SHRL	$3, R8;ANDL	$1, R8;a1:;Cz;Du;Kn;Cg;a2:;CMPL	SI, $2;Ju;LEAL	-56(DI), SI;Cn;MOVL	(AX)(SI*1), SI;Vr;ADDL	$66, SI;MOVWLZX	(SI)(AX*1), SI;Eb;Ed;Kn;Cg;a3:;Ie;AlT;ADDL	$8, R8;Ama;LEAL	84(R8), R9;ADDL	$36, R8;BbB;LEAL	-8(DI), R10;Cs;MOVL	(R10)(AX*1), R10;IMULL	SI, R8;LEAL	(R8)(R8*1), SI;Apq;AqT;Cn;MOVWLZX	(AX)(SI*1), SI;Cg;a4:;Arx;MOVWLZX	(AX)(R8*1), SI;a5:;Ag7;MOVL	DX, (AX)(R8*1);Bv;AlR;ArF;Aui;Arm;MOVWLZX	SI, DX;Ana;LEAL	-16(DI), CX;Bv;AlR;Ahk;Aui;LEAL	-24(DI), CX;Bv;AnS;Kc;AfR;Ac

TEXT ·Fn312(SB), $80-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;LEAL	144(BX), R8;Vq;Ahm;Ava;Nr;AnA;LEAL	36(BX), R8;ArY;MOVL	(R9)(DI*1), R11;LEAL	1(R11), R12;LEAL	44(BX), R13;MOVL	(R13)(DI*1), R15;Aty;AgI;AaX;Adk;Afr;Ja;AuY;LEAL	(R15)(R15*1), R11;Uu;CMOVLCS	R11, R12;CMPL	R12, $8;MOVL	$8, R11;CMOVLHI	R12, R11;Adn;LEAL	(R11)(R11*2), R12;SHLL	$3, R12;Dh;Db;BaV;Apw;Di;Bh;Bf;Cf;Dt;Ps;Ca;Dg;AvK;Ep;Qu;CMPQ	R15, BX;Ez;Dc;AiI;At;Ct;Au;Bq;Do;Jn;Bp;a1:;Aw3;Apw;Di;Bh;Bf;Cf;Dt;Pr;Ca;Dg;AvK;Ep;Af6;Aqo;Fl;Bu;Ng;At;Bt;Au;Ee;Ky;Mq;Js;Dl;Qr;a2:;Vz;Oq;Afq;Or;MOVL	(SI)(DX*1), R12;LEAL	1(R12), R8;Aiv;Abr;Iw;Wk;Cu;An;AiQ;To;MOVQ	DI, R13;Hm;MOVQ	R13, SI;a3:;AuR;MOVL	BX, (DI)(R8*1);LEAL	(R11)(R11*2), DX;LEAL	(BX)(DX*8), R8;LEAL	16(CX), R9;AvU;LEAL	(BX)(DX*8), R11;Ag9;Ch;MOVQ	R9, (DI)(R11*1);MOVQ	(DI)(R10*1), R9;LEAL	(BX)(DX*8), DX;Aho;Cw;MOVQ	R9, (DI)(DX*1);Bv;AvG;MOVL	R8, DX;Ajs;Bf;Ac;a4:;AdQ;Aw;Aq;Ap;a5:;Ao;a6:;AdQ;Aq;Ap;a7:;Ao;Cx

TEXT ·Fn313(SB), $80-16
Ai;Ah;Ak;As;Bz;Aex;Fb;Lr;CMPL	SI, $2;JLT	a0;Aet;Kt;AbQ;ADDL	$-2, SI;Bs;Eu;Df;Eo;AfX;Aag;IMUL3L	$28, R9, R9;LEAL	(R9)(R8*1), R9;LEAL	-84(R9), R9;Id;MOVQ	R10, 56(SP);Cj;a0:;Aru;AbT;Vi;AbT;Ex;AbT;Gk;Ac;a1:;Kn;a2:;LEAL	4(R8), R9;AeS;LEAL	8(R8), R10;AhQ;LEAL	12(R8), R11;Ac2;Bv;Nx;ArG;Auj;Hs;Nx;Ag7;Auk;Arm;MOVL	SI, (DX)(CX*1);Vi;MOVL	R11, (DX)(CX*1);Ak9;AzP;Ex;Avb;Gk;Ac;a3:;ADDL	$-28, R9;a4:;Gn;Sf;Jv;AbO;Lq;Ey;Aa;Ag;Ae;Af;An;AbY;Ad;Abo;Qd;Jk;MOVQ	56(SP), R10;AdM;Ab;a5:;Avg;Ti;Ti;ADDL	$66, R11;Bbt;Ei;Fk;MOVL	(DX)(R10*1), R12;ADDL	$8, R12;AeP;LEAL	84(R12), R13;ADDL	$36, R12;AoX;LEAL	48(R9), R15;Eg;AhT;IMULL	R11, R12;LEAL	(R12)(R12*1), R11;ADDL	(DX)(R13*1), R11;LEAL	(R11)(R15*2), R11;Ch;Bbq;Ei;Kr;a6:;LEAL	28(R9), R11;Ml;AeP;AeP;BTL	$0, R12;Xz;ADDL	$44, R12;AoX;ANDL	$1, R12;Dk;a7:;Axi;ANDL	$1, R12;a8:;El;En;DECL	SI;Ed;Cm;a9:;AiF;Cm;aa:;LEAL	28(R9), R8;MOVL	R11, SI;Bp

TEXT ·Fn317(SB), $120-24
Ai;Ah;Ak;As;Bo;Jm;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Be;Ab;a0:;LEAL	19(CX), R8;ADDQ	32(AX), R8;MOVBLZX	(R8), R8;BTL	$6, R8;Acy;Az;Al;AlF;Aa;Aj;Am;Bb;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn354(SB);Fu;Ba;Cv;Gh;Bm;Bs;Aby;MOVQ	DI, 96(SP);LEAL	4(AX), R8;Adu;LEAL	8(AX), R9;Avd;MOVL	l3+20(FP), R10;Wj;AwB;LEAL	8(R10), R12;AuT;ADDL	$16, R10;Adl;Xi;AnI;Ci;a1:;MOVL	l1+12(FP), AX;ADDL	$18, AX;ORL	$16384, (SI)(AX*1);AdN;Ac;a2:;Ba;Qf;Ajo;Nc;AnI;AbN;Wd;a3:;AiK;Dj;Cd;AaZ;AoK;Bi;Aa;Ag;Ae;Af;Ba;AdG;MOVQ	96(SP), DI;Zo;Wd;Qf;Ajo;Nc;Adc;AnI;Cb;a4:;LEAL	(R13)(R15*1), AX;LEAL	6(AX), AX;Nd;BbF;CMPL	AX, $65535;Im;Amk;Ard;Ah3;Azz;CMPL	R9, DX;Xx;Aud;ADDL	R9, R9;CMPL	DX, R9;CMOVLCS	R9, DX;CMPL	DX, $8;AlQ;CMOVLHI	DX, R9;Ja;IMUL3L	$28, R9, CX;Pm;Fm;BaV;ADDQ	R15, SI;Cp;LEAQ	-1(BX), R15;AwZ;MOVQ	R15, 168(R13);MOVQ	48(R13), R15;Aqo;Pv;MOVQ	40(R13), R15;Cr;MOVQ	(SI)(R15*1), BX;MOVQ	8(SI)(R15*1), SI;MOVQ	Ty3(SB), R15;CMPQ	BX, R15;Hz;Mo;Jd;Dy;Cq;Kz;Lz;La;Bq;Do;Jn;Da;a5:;AoQ;Akb;Cp;Ks;AwZ;MOVQ	DX, 168(R13);MOVQ	48(R13), DX;CMPQ	DX, SI;Nu;MOVQ	40(R13), DX;Cr;MOVQ	(SI)(DX*1), BX;BaD;Af6;CMPQ	BX, SI;Kr;Bu;Jd;Aae;Kz;Bt;La;Ee;Ky;Mq;Js;Dl;Qr;a6:;Abv;Es;AbM;Zp;MOVL	(SI)(R9*1), DX;LEAL	1(DX), R10;Rp;Ajo;Nc;Adc;MOVL	AX, R15;Ft;Ey;Aih;MOVQ	96(SP), DI;AiC;Qf;a7:;MOVL	DX, (SI)(R8*1);AbJ;MOVQ	(SI)(R11*1), R9;Bav;AnX;AgS;LEAL	(CX)(R15*1), R12;AxB;Ak1;Ch;AzH;AxB;Ag9;Ch;MOVQ	R10, (SI)(R11*1);LEAL	(CX)(R15*1), R10;Asb;Cs;MOVQ	DX, (SI)(R10*1);AuV;AwR;LEAL	2(R13), R9;CMPL	R9, $6;Fh;Ab;Jc;Dr;a8:;Bi;Jc;a9:;Al;Ac;aa:;AfQ;Aw;Aq;Ap;ab:;Ao;ac:;AfQ;AwI;Aq;Ap;ad:;Ao;Cx

TEXT ·Fn318(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;LEAL	12(CX), SI;AdW;Ag5;AoY;Ra;Ez;Ary;AdW;Arz;AoY;Ra;Fm;Xk;Gq;LEAL	56(BX), SI;Fb;CMPL	SI, CX;Rf;Alf;Aen;Xf;ADDL	(DX)(R8*1), CX;Cm;a0:;LEAL	64(BX), CX;a1:;Un;Fy;Hx;AaW;ADDL	$52, BX;LEAL	(DI)(DI*2), SI;Ao4;ADDL	(DX)(BX*1), SI;Ci;a2:;LEAL	64(BX), SI;a3:;LEAL	4(CX), BX;Al0;ArX;Fy;Cl;AdZ;AsG;Dh;AdY;Mx;ANDL	R8, AX;Dh;Ef;Cl;Ef;Bv;Gq;Gq;Rq;Vp;As3;Acm;Age;Gd;a4:;Bn;Ac;a5:;Age;Gd;Bn;Ac;a6:;Age;Gd;Bn;Ac

TEXT ·Fn32(SB), $240-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ds;LEAL	20(BX), R9;MOVL	R9, 140(SP);MOVL	(R9)(R8*1), DI;Cl;Bs;MOVQ	R8, 200(SP);AjC;AkT;Atz;Ar;Aa;Aj;Am;Bb;Xp;MOVL	140(SP), DX;MOVQ	200(SP), SI;AhF;Ab;An;Ad;Ajg;MOVQ	200(SP), R8;Aiv;a1:;Sy;MOVL	R10, 136(SP);Ac3;Ei;Du;Fo;Ri;a2:;Ar;a3:;AkT;LEAL	1(CX), R11;AkZ;MOVL	(R8)(R12*1), R13;MOVL	(R8)(DX*1), R15;Acp;JCC	ac;MOVL	DX, 132(SP);MOVL	R12, 128(SP);ADDL	R13, R13;Ap6;Tv;CMOVLCS	R13, R11;CMPL	R11, $8;MOVL	$8, R13;ApP;MOVL	R13, 100(SP);Pm;Im;MOVL	R15, 84(SP);LEAL	-8(R15), R11;Ch;MOVQ	(R8)(R11*1), R11;MOVQ	R11, 152(SP);MOVLQSX	R11, CX;Op;Ad0;AiA;AnM;MOVQ	CX, 192(SP);MOVLQSX	R13, BX;ADDQ	CX, BX;Aes;SHRQ	$5, R11;MOVQ	R11, 184(SP);MOVLQSX	R11, R11;ADDQ	CX, R11;MOVQ	R11, 176(SP);ADDL	$4, R11;SUBL	R10, R15;MOVL	R15, 108(SP);CMPL	DI, BX;Za;ApO;Aeg;CMOVLHI	DI, R10;Adh;CMPL	DX, R11;CMOVLCS	R11, DX;CMPL	DX, $32768;Aa4;Aj1;Ao7;Acv;App;Ao8;Xv;Cw;Ahp;Aht;Cs;Yu;Yv;Agx;Ad7;Agb;Ad2;Xe;Cw;Pi;Ft;Vn;Ab7;BSRQ	R10, DX;Ad7;Agb;Ad2;Xe;Ft;Vm;AjU;CMPL	DX, R11;Dq;Cg;a4:;Xv;Cs;Yu;Yv;AaJ;AaG;Ab3;Dp;Em;Acv;AaE;Aax;Cs;Pi;Gs;Vn;Ab7;Cw;Ahp;Aht;Agx;Ad7;Agb;Ad2;Xe;Ft;Vm;AjU;CMPL	R11, DX;Dq;a5:;Ip;Al;MOVQ	152(SP), CX;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Fk;Wt;MOVQ	192(SP), R9;Jt;MOVQ	R8, 192(SP);Abm;MOVQ	184(SP), R10;Mt;Akn;Dp;Acz;MOVQ	SI, 224(SP);AuH;Ij;MOVL	84(SP), R12;Jw;a6:;Pj;Pz;Bi;Abn;MOVL	128(SP), R12;AeU;Hn;Fo;Gv;Yh;a7:;MOVLQSX	R15, DX;ADDQ	DI, DX;Dx;a8:;Air;Auo;Ip;Al;LEAL	16(R13), BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;En;Pj;Pz;Abm;Hf;Er;a9:;Sx;Abm;Kf;Ad1;Agd;AfZ;Ag6;aa:;MOVL	124(SP), AX;Zk;ab:;Amu;AbL;AtW;Tw;AiS;Ad;Abn;Amv;Ain;Aah;Ab;Hn;Dl;ac:;MOVL	R11, (R8)(R9*1);LEAL	(R15)(CX*1), R9;Ck;MOVB	$0, (R8)(R9*1);Azs;Dd;Le;Ar;Gp;ad:;Ame;Yr;AhW;Bh;Bf;AbD;AlF;Aa;Aj;Am;Bb;CALL ·Fn15(SB);Fu;Ba;Gi;Bm;AdY;AsG;Ov;Bi;ae:;Bf;Fc;Av;Ac;af:;LEAL	-8(DX), R10;Cs;MOVQ	152(SP), R11;ApA;Adr;SHLQ	$5, R15;ORQ	R15, R11;MOVQ	R11, (R8)(R10*1);ag:;AhW;AkQ;Au1;AiB;Hm;Ki;AbE;Ba;Dm;ah:;Lg;Kl;Bi;Amp;MOVQ	176(SP), CX;Ajh;Aa;Aj;Am;Bb;Et;Ab;Ds;Ce;Abn;MOVL	128(SP), R12;AeU;MOVQ	192(SP), DX;Dx;ai:;Dj;Cd;JGE	aj;Ob;Bi;Aa;Ag;Ae;Af;Ba;MOVQ	224(SP), SI;MOVQ	192(SP), R8;Abm;AtU;Na;MOVL	84(SP), R12;Cb;aj:;Sv;Eh;Ahw;Vh;Eg;Vk;Je;Us;JHI	ai;Hy;ak:;Mo;Dy;Ar;Cq;Kz;Lz;La;Ab;Ds;Ce;Vz;INCL	DX;An;Ad;Abn;Amv;al:;MOVL	DX, 56(SP);Bh;Cc;JGE	am;MOVQ	R8, 216(SP);Aw;Aa;Ag;Ae;Af;An;Vz;Ad;MOVQ	216(SP), R8;Abn;Amv;Bx;Ab;am:;AbB;MOVL	(R8)(R11*1), R12;El;JEQ	ax;CMPL	R12, $10;JEQ	ax;LEAL	4(BX), R13;MOVL	(R8)(R13*1), R13;ADDL	DX, R13;Eh;ADDQ	R8, R13;Ahy;CMPL	R12, R13;JNE	ax;MOVL	(R8)(R9*1), R13;MOVL	(R8)(R10*1), R15;AaP;JLS	ax;Arv;MOVL	DI, 132(SP);LEAL	24(BX), R15;MOVL	(R8)(R15*1), R10;LEAL	1(R13), BX;Amc;Ap5;JHI	aw;Aio;MOVL	R15, 128(SP);ADDL	R10, R10;CMPL	BX, R10;CMOVLCS	R10, BX;CMPL	BX, $8;AlP;CMOVLHI	BX, R10;Aix;Cl;JEQ	as;MOVQ	R11, 168(SP);Aur;LEAL	-8(DI), R12;Dz;MOVQ	(R8)(R12*1), R12;MOVQ	R12, 160(SP);MOVLQSX	R12, R13;Dy;AwH;Nw;SHLL	CX, R15;AiO;MOVLQSX	R15, R13;MOVQ	R13, 192(SP);AnM;Apu;ArS;SHRQ	$5, R12;MOVQ	R12, 184(SP);MOVLQSX	R12, R12;ADDQ	R13, R12;MOVQ	R12, 176(SP);Apm;Axj;MOVL	DI, 112(SP);Acm;MOVL	$-1, R11;CMOVLCS	R11, DX;CMPL	DX, R15;CMOVLHI	DX, R15;AmT;CMPL	R11, R12;CMOVLCS	R12, R11;CMPL	R11, $32768;JLS	an;ADDL	$65539, R11;SHRL	$16, R11;DECL	R11;LEAL	65539(R15), R12;AjW;AaV;Ch;Aey;Aez;Dz;AcQ;AcR;Ad9;AaH;Ab4;Acb;Uh;Ch;Jq;Mk;Nw;Sd;BSRQ	R12, R11;AaH;Ab4;Acb;Uh;Mk;Vn;Ab7;CMPL	R11, R15;JEQ	ar;Yj;an:;LEAL	-1(R15), R12;Dz;AcQ;AcR;Aki;Aj6;NEGQ	R12;El;Yl;Jq;Yj;ao:;DECL	R11;AjZ;AjM;Dz;Jq;Ng;Nw;Sd;Ch;Aey;Aez;Ad9;AaH;Ab4;Acb;Uh;Mk;Vn;Ab7;Aqd;JEQ	ar;ap:;Bh;Bf;Bg;MOVQ	160(SP), CX;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;JEQ	aq;Wt;MOVQ	192(SP), R9;Jt;MOVQ	R8, 192(SP);Amo;MOVQ	184(SP), R10;Mt;Akn;Dp;JEQ	b2;MOVQ	SI, 208(SP);MOVL	R10, 120(SP);Ij;AmQ;JMP	b3;aq:;AjI;AsZ;Bi;Abn;Vt;Hn;Gv;Hw;Gg;JMP	b1;ar:;MOVLQSX	DI, DI;Agw;Yk;as:;AiH;AiL;Ip;Al;LEAL	16(R10), BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;JNE	at;Pj;Pz;Amo;Hf;JMP	au;at:;Sx;Amo;Kf;Ad1;Agd;AfZ;Ag6;au:;AmL;MOVL	72(SP), CX;AmM;av:;Amu;AbL;AtW;Tw;Vz;Abn;AmV;Zv;Ab;Dy;An;Iz;Hn;Dl;Adm;aw:;MOVL	BX, (R8)(R9*1);ADDL	R13, DI;Br;MOVB	R12B, (R8)(DI*1);Alk;No;Di;Bh;Bf;Cf;Dt;JLS	az;Ca;Dg;Ql;AfK;Fg;Pn;JEQ	ak;JMP	ay;ax:;AhW;Ci;ay:;Fr;Aq;Ap;az:;Ao;b0:;LEAL	-8(DI), R11;Ch;MOVQ	160(SP), R12;ANDL	$31, R12;AuN;SHLQ	$5, R13;ORQ	R13, R12;MOVQ	R12, (R8)(R11*1);b1:;AhW;MOVQ	168(SP), R11;MOVL	(R8)(R11*1), R11;LEAL	1(CX), R12;Be;Zz;Fc;Ng;Mj;MOVQ	SI, R13;Ki;Lp;MOVQ	R13, DI;JMP	av;b2:;Lg;Kl;Bi;MOVL	112(SP), BX;MOVQ	176(SP), CX;MOVQ	160(SP), DI;Aa;Aj;Am;Bb;Et;Ab;Ds;Ce;Gg;Abn;Vt;MOVQ	192(SP), DI;Yk;b3:;Dj;Cd;JGE	b4;Aaa;Bi;Aa;Ag;Ae;Af;Ba;MOVQ	208(SP), SI;MOVQ	192(SP), R8;Amo;Amq;Add;AmQ;Cb;b4:;Sv;Eh;Ahw;Vh;Eg;Vk;Je;Us;JHI	b3;JMP	b2

TEXT ·Fn322(SB), $80-20
Ai;Ah;Ak;Fv;Ahk;Abk;Lr;Rr;DECL	SI;Bs;Xs;Ew;Eu;Ajt;Adj;AbO;Yr;Aqt;ADDL	(CX)(R9*1), R8;ADDL	$-84, R8;Ow;AwT;Rq;Cj;a0:;Py;Bp;a1:;Gk;Eb;Ab6;Gd;Av;Ac;a2:;MOVL	BX, (CX)(DX*1);Cm;a3:;ADDL	$-28, R8;a4:;Gn;Sf;Jv;AiT;Aag;Ey;Aa;Ag;Ae;Af;Ajl;It;AmB;Ah8;Qd;MOVQ	56(SP), R9;AdM;Ab;a5:;LEAL	28(R8), R10;Cs;AeO;AeO;Acg;Acw;ADDL	$44, R10;Bbr;Acg;Acy;SHRL	$2, R10;ANDL	$1, R10;Dw;a6:;BTL	$1, R10;Acy;SHRL	$3, R10;ANDL	$1, R10;a7:;Dp;Fx;Iz;AeO;AeO;ADDL	$66, R10;Bbr;Dp;Im;MOVL	(R9)(CX*1), R11;Aj2;MOVL	(R11)(CX*1), R11;LEAL	84(R11), R12;ADDL	$36, R11;MOVWLZX	(R11)(CX*1), R11;LEAL	48(R8), R13;Eh;MOVL	(R13)(CX*1), R13;IMULL	R10, R11;LEAL	(R11)(R11*1), R10;ADDL	(CX)(R12*1), R10;LEAL	(R10)(R13*2), R10;Cs;MOVWLZX	(CX)(R10*1), R10;Dp;En;a8:;DECL	SI;Xt;Ed;Ic;Py;Bp;a9:;Rr;Ic;Iy;Bp

TEXT ·Fn323(SB), $104-20
Ai;Ah;Ak;As;Bo;Bj;Bw;Ew;Eu;Ay;Aau;Ag5;Anx;Ow;AjB;ArV;Mh;Am8;AwA;Br;AfU;Bp;a0:;Al;Ac;a1:;Ab;Hl;Aia;Kb;AfH;Qp;Ng;a2:;Alu;Cd;Jh;Ts;Aa;Ag;Ae;Af;Vu;Ub;Hl;Aia;Ajn;Kb;AfH;Cb;a3:;MOVQ	BX, 56(SP);MOVL	(R9)(SI*1), DX;LEAL	-1(CX), R12;Axi;AxT;Aen;LEAL	(DX)(CX*8), R15;Ahf;Eg;AhU;MOVL	(R10)(SI*1), AX;LEAL	(DX)(R13*8), R10;LEAL	(DX)(CX*8), BX;ApS;Ye;Aah;Cg;a4:;Ax2;SHLL	$2, R15;ADDL	(SI)(R11*1), R15;Wl;MOVL	44(SP), R15;a5:;LEAL	(DX)(R13*8), R11;Ahd;Ch;Ka;CMPL	R11, AX;Acw;Aad;Dw;a6:;AgW;Agg;ADDL	(SI)(DI*1), R11;Aad;Ani;a7:;LEAL	(DX)(CX*8), R11;LEAL	18(R11), R11;Ch;Ka;ANDL	$4095, R11;LEAL	4(R8), DI;Jj;CMPL	DI, R11;Rh;LEAL	(DX)(R13*8), DI;ArC;Br;Jj;ApC;LEAL	4(R15), AX;MOVL	(AX)(SI*1), AX;Agz;Pu;By;IMUL3L	$28, R11, R11;ADDL	(SI)(R8*1), R11;AiF;Qa;Ans;Aqs;ADDL	(SI)(R11*1), DI;Br;Jj;Acl;En;LEAL	(DX)(CX*8), DI;AkW;Br;MOVWLZX	(SI)(DI*1), DI;AxF;ArB;By;BbI;AaR;Im;AcD;Dm;a8:;LEAL	(DX)(CX*8), DI;AcP;Br;Amh;AxF;Alp;By;Qb;AaR;AcD;In;a9:;Vf;aa:;Dv;MOVQ	(BX)(SI*1), DI;Pb;AvS;MOVQ	R8, (SI)(BX*1);AxE;Ali;Dv;MOVQ	(SI)(BX*1), BX;LEAL	(DX)(CX*8), R8;Alp;By;AvX;MOVQ	BX, (SI)(R8*1);AxE;Art;Dv;MOVQ	(SI)(BX*1), BX;LEAL	(DX)(CX*8), CX;AkV;Bv;MOVQ	(SI)(CX*1), DX;AfP;AtO;Axy;Dv;MOVQ	DI, (SI)(BX*1);Axy;Ali;Dv;MOVQ	R10, (SI)(BX*1);Axz;AkV;Bv;MOVQ	DX, (SI)(CX*1);El;Db;Fs;ab:;Ab;Qp;Aa6;ac:;Ab;Qp;Aa6;ad:;Ab;Qp;Aa6;ae:;Ab;Qp;Aa6;af:;Ab;Qp;Aa6

TEXT ·Fn326(SB), $0-20
Ai;Ah;Ak;As;Bz;Ad5;Gq;Dv;As3;Acm;AhG;AlO;CMOVLEQ	CX, AX;Av;Ac

TEXT ·Fn328(SB), $88-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Ae0;LEAL	-16(DI), R8;Jl;Aet;Amm;Dd;Bs;MOVL	DI, 40(SP);Qj;Fp;AjA;LEAL	-8(DI), R10;Ne;LEAL	-8(DI), CX;Ox;Ij;Qx;Ci;a1:;Zb;Afk;Al;Ac;a2:;AmD;Aj2;Is;Ad;AmA;Hh;Gr;MOVL	SI, R12;Ud;Af4;Lu;a3:;MOVL	R12, 44(SP);MOVL	R11, 48(SP);Az;Bk;AaZ;AdT;Bg;Aa;Ag;Ae;Af;Is;Ad;AfI;Lu;Gr;AmD;Be;Ab;a4:;AtP;ADDL	R11, DI;Br;An1;MOVQ	DI, (SI)(R10*1);Az;Al;Aa;Aj;Am;Np;Ab;Bz;Abo;Jf;Iu;As7;Gu;Ra;Yd;Lp;Ud;Af4;AmA;Cm

TEXT ·Fn329(SB), $104-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Yq;Vq;LEAL	4(CX), R10;Ava;Sy;Al3;Aew;MOVL	R10, (DI)(R11*1);Zu;Al6;Afi;AzR;Dp;Du;MOVQ	·_consts+216(SB), R13;Agw;Di;Bh;Bf;Cf;Dt;Pt;Ca;Dg;MOVQ	(SI)(DI*1), R13;Lw;AjE;AaU;Fx;Adt;Wn;Nf;AoB;Bu;Pa;AeM;At;Bt;Au;Ee;Ky;Aot;To;Ht;SHLL	$3, R8;AfD;AdJ;MOVL	AX, (DI)(R10*1);Cz;Bs;MOVQ	BX, 72(SP);Iw;Tn;Pc;Jr;Aa;Aj;Am;Bb;Hp;MOVQ	72(SP), BX;Ee;Nl;Hr;AdJ;a1:;Dd;De;Ar;Rm;Bc;Cg;a2:;Bf;Ac;a3:;Jr;Gv;Bp;a4:;ADDL	$8, CX;Wm;a5:;Dj;Cd;Yb;Lq;MOVL	AX, 48(SP);Aiq;Jr;Aa;Ag;Ae;Af;Wa;Rm;Ee;Nl;Jk;AdJ;Cb;MOVL	48(SP), AX;a6:;MOVL	(DI)(R10*1), R8;ADDL	CX, R8;By;Amd;Akk;Xz;By;INCL	(DI)(R8*1);Atc;a7:;LEAL	1(AX), R8;Sk;Ye;Ci;a8:;Jd;Aq;Ap;a9:;Ao;Cx

TEXT ·Fn33(SB), $80-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xc;Amb;Bw;Db;Ar;Bp;a1:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Hs;Hk;a2:;Bw;Lb;Ak0;Lq;Sy;Aiy;Cj;a3:;Ad;Jk;Vv;Hm;Ki;Hk;a4:;Bh;Cc;Jv;AfU;Aw;Aa;Ag;Ae;Af;Ad;Hl;Hk;Jk;Vv;Bx;Ab;a5:;Ac0;CMPL	R11, $10;Ya;Ko;Di;Bh;Bf;Cf;Dt;AcG;Ca;Dg;Baj;Ep;AdV;AaT;Yl;Dc;At;Ct;Au;Bq;Do;Jn;Bm;Fx;Qd;Hg;Cp;Gn;AfT;Awg;Kq;JLS	an;Awd;Cr;AdE;Lw;Fg;Uv;AcI;Bu;Cu;Ad;Cy;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;Ez;Ar;Dw;a6:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;a7:;Bw;Ed;Ad;Hm;Ki;Hk;Dr;a8:;Cu;Ad;Hk;Sa;Hm;Ud;a9:;AhM;CMPL	R9, $36;Rj;Nv;Ko;Di;Bh;Bf;Cf;Dt;JLS	al;Ca;Dg;AnW;Ep;Ho;Gc;St;Bu;Ar;At;Bt;Au;Ab;Ay;Lr;Ad;Yq;MOVW	$15, (SI)(R8*1);Oo;Hg;Cp;Gn;Gk;Kg;Kq;AcE;Jo;Cr;Ql;Lw;Hv;Fe;Px;Dc;At;Ct;Au;Ab;Fv;Lt;AtD;Ga;Cl;Kr;Fo;Dm;aa:;Td;Al;Jy;Ec;Aa;Aj;Am;Kp;Bl;Ba;Aoe;Qn;Bm;SETNE	SIB;Yz;Bi;Aai;Lt;ab:;He;Nt;Cy;Gp;ac:;Ad;LEAL	24(BX), DI;ADDQ	CX, DI;Di;Ma;Eq;Ii;AgQ;Sp;Ih;Dg;MOVQ	(DI)(R8*1), R9;Awk;MOVQ	Ty3(SB), DI;Uw;Mb;Dc;At;Ct;Au;Bq;Qm;Bm;Ol;Cu;Cy;Hn;Gp;ad:;Qo;MOVQ	56(SP), BX;As3;CMPL	DX, $34;SETEQ	DL;MOVBLZX	DL, AX;Hn;Afc;Cu;Ft;ae:;Eq;Fc;Av;Ac;af:;Bf;Bc;Av;Ac;ag:;Ev;Ey;Aq;Ap;ah:;Ao;ai:;Fr;Aw;Aq;Ap;aj:;Ao;ak:;Ev;Aw;Aq;Ap;al:;Ao;am:;Aq;Ap;an:;Ao;ao:;Nn;Aw;Aq;Ap;ap:;Ao;Cx

TEXT ·Fn330(SB), $128-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Az;Al;MOVL	$94, SI;Hf;Ht;Aa;Aj;Am;Bb;If;Ws;AnK;ApI;Ab;Bz;AiV;LEAL	4(R10), R11;Ti;MOVQ	168(AX), R12;Ei;Ef;Tu;Fb;ADDL	$12, SI;Ac8;Wr;Sk;De;MOVL	SI, 92(SP);AbK;An;Id;Aww;Ay5;Aaa;SHLL	$5, R8;Afr;SHLL	$5, R9;MOVL	R9, 88(SP);LEAL	(R9)(R11*1), BX;Ak8;Dv;MOVL	(BX)(DX*1), DI;Ax4;AuK;LEAL	(R9)(R11*1), SI;Cl;Bs;AqN;Ahf;Eg;MOVL	(R15)(DX*1), R13;Se;Db;AzL;MOVL	$0, (DX)(BX*1);a1:;MOVL	SI, 80(SP);LEAL	52(CX), R8;MOVL	(R8)(DX*1), DI;LEAQ	-1(R12), DX;Al;ADDL	$36, CX;Rq;Aa;Aj;Am;Bb;Aci;Ab;Bz;Wc;To;AqQ;ArL;Ck;An0;At7;AxJ;Ak1;Ch;AqO;Aha;Dz;AqG;ArA;Eh;AqP;Alo;Eg;AqH;Sz;Cn;MOVL	76(SP), R10;Cs;Abv;By;Iy;Rs;Acd;Ae4;Agc;Mp;AoE;AvO;AwP;AvQ;AwQ;AvN;AoJ;Aj3;Xh;Cl;Du;MOVQ	DX, 112(SP);MOVQ	CX, 96(SP);Adu;AdG;Vs;AmH;AgV;Ag1;Ahb;Aa;Aj;Am;Bb;Hp;Ab;AfM;MOVQ	112(SP), DX;Zo;a2:;Aqq;At8;Wr;MOVQ	CX, R12;a3:;MOVL	R9, (DX)(SI*1);a4:;MOVQ	R12, 168(AX);Ac

TEXT ·Fn331(SB), $0-20
Ai;Ah;Ak;As;Bz;Arw;Al0;Dh;Ew;ADDL	$20, CX;Ayr;Bw;Co;AlO;ApQ;Av;Ac;a0:;Bc;Av;Ac

TEXT ·Fn332(SB), $152-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Tz;Os;LEAL	-16(R8), R11;AuP;Afi;Azi;Aut;SHLL	$5, R15;ADDL	R15, R13;Eh;Ay6;LEAL	144(R13), SI;MOVWLZX	(SI)(R10*1), SI;Eb;Bs;MOVQ	R10, 128(SP);Afr;MOVL	R11, 100(SP);MOVQ	R12, 120(SP);MOVL	R15, 108(SP);ADDL	$20, R13;Cj;a1:;Vi;MOVL	$0, (R10)(CX*1);Ex;MOVQ	$0, (R10)(CX*1);a2:;Jl;Al;Ac;a3:;ADDL	$16, R13;a4:;Az;Bk;Jv;Wp;Ann;Bg;Aa;Ag;Ae;Af;An;Ad;Ou;Bd;To;MOVQ	128(SP), R10;MOVL	100(SP), R11;Av3;MOVL	88(SP), R13;MOVL	108(SP), R15;Be;Ab;a5:;Au1;MOVL	(R9)(R10*1), R9;Dd;Fk;BTL	$0, R9;Acw;ADDL	$40, R9;MOVWLZX	(R9)(R10*1), R9;CMPL	R9, $65535;Dq;a6:;DECL	SI;Ed;Cm;a7:;LEAL	-1(R8), R12;MOVB	$0, (R10)(R12*1);Az;Al;Xw;Mj;MOVL	$95, SI;Vo;Aa;Aj;Am;Bb;If;Ws;AnK;ApI;Ab;Bz;Nb;LEAL	-12(R10), R11;Ti;MOVQ	168(AX), R12;Ei;Fx;Ad;Pb;Aox;MOVQ	R12, DX;Cm;a8:;MOVL	100(SP), SI;Cn;Fb;LEAL	12(SI), R8;Kt;Wr;Sk;Mw;MOVL	SI, 84(SP);MOVL	R8, 80(SP);An6;Atk;AiE;SHLL	$5, R8;Adt;MOVL	108(SP), R15;LEAL	(R15)(R11*1), CX;Md;Bv;MOVL	(CX)(DX*1), BX;LEAL	(R8)(R11*1), DI;Am7;Ax1;Dh;Lb;Ax4;Alb;Cs;MOVL	(R10)(DX*1), SI;Eb;En;MOVL	BX, (DX)(R10*1);AsO;a9:;Avf;An;LEAL	52(CX), SI;AtF;LEAQ	-1(R12), DX;Al;ADDL	$36, CX;Kd;Aa;Aj;Am;Bb;Aci;Ab;Bz;Ae5;Ln;AqQ;ArL;Ck;An0;MOVL	108(SP), R10;LEAL	(SI)(R10*1), R11;Ak1;Ch;AqO;Aha;Dz;AqG;ArA;Eh;AqP;Alo;Eg;AqH;Sz;Cn;MOVL	92(SP), R10;Cs;Abx;By;Iy;Rs;Acd;Abu;Agc;Mp;AoE;AvO;AwP;AvQ;AwQ;AvN;AoJ;Aj3;Xh;Cl;Mv;MOVQ	DX, 136(SP);MOVQ	CX, 112(SP);MOVL	R8, 104(SP);Ajc;Vs;Wc;AgV;Ag1;Ahb;Aa;Aj;Am;Bb;Hp;Ab;Av1;Av4;AtS;aa:;Aqq;At6;Nb;MOVQ	CX, R12;ab:;Asd;Nx;Ad;Ahj;Aff;Gy;MOVQ	(DX)(CX*1), CX;Dv;MOVQ	CX, (DX)(BX*1);Pb;MOVQ	R12, DX;Bp

TEXT ·Fn333(SB), $0-20
Ai;Ah;Ak;As;Bz;Aex;My;Eb;Ef;Dv;MOVBLZX	(DX)(BX*1), SI;Eb;Ed;Xk;Nx;Nx;Xo;Va;Co;Bp;a0:;ADDL	$40, CX;AoV;CMPL	CX, $65535;Bs;Co;Bp;a1:;MOVB	$1, (DX)(BX*1);AhH;a2:;Av;Ac;a3:;Co;Av;Ac;a4:;Bc;Av;Ac

TEXT ·Fn334(SB), $0-20
Ai;Ah;Ak;As;Bz;Bv;Nx;ADDL	$144, CX;AoV;Bw;AeI;AcX;ApQ;Av;Ac

TEXT ·Fn335(SB), $120-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Arx;Amd;Yr;AhX;Sk;Mu;Xb;AbK;Fp;AoG;Amf;Mh;Wj;Zv;AwF;Azh;Au0;Ahe;Azq;Afp;AbH;MOVL	(DI)(CX*1), BX;Am0;LEAL	(R15)(R15*4), CX;MOVWLZX	(DI)(R11*1), R11;MOVW	R11, 50(SP);Aqy;LEAL	-8(CX), CX;AiS;AsK;Cj;a1:;Cy;a2:;Bf;Fc;Av;Ac;a3:;AdL;AfL;a4:;Bh;Cc;Jv;Aul;Ja;Aw;Aa;Ag;Ae;Af;Zm;AdL;Ot;Pf;Kv;Es;Kb;MOVWLZX	50(SP), R11;AfL;At4;Lm;Bx;Ab;a5:;Nr;Aek;Dq;Oy;AhN;CMPL	DX, R8;Xz;ArU;Dz;MOVWLZX	(DI)(R12*1), R12;ADDL	$-20, CX;CMPL	DX, R8;Fk;AdL;AfL;Cj;a6:;Uu;Ed;Ar;Bp;a7:;Arh;LEAL	8(R13), CX;MOVL	(CX)(DI*1), DX;CMPL	DX, R9;AaY;Aum;LEAL	(DX)(DX*1), R10;Mt;CMOVLCS	R10, R9;CMPL	R9, $8;AlP;CMOVLHI	R9, R10;Ne;LEAL	(R10)(R10*4), R9;SHLL	$2, R9;Dh;Fx;Aw1;Agw;Di;Bh;Bf;Cf;Dt;Vf;Ca;Dg;AvJ;Ep;Qu;AaU;Le;Dc;Kd;At;Ct;Au;Bq;Do;Jn;Dr;a8:;BaY;Agw;Di;Bh;Bf;Cf;Dt;Rg;Ca;Dg;AvJ;Ep;Af6;AgP;Ji;Bu;Fj;At;Bt;Au;Ee;Ky;Mq;Js;Dl;Qr;a9:;Adg;Ku;Afq;Wz;AzA;LEAL	4(R13), DX;MOVL	(SI)(DX*1), R9;AdL;MOVL	(SI)(DX*1), R10;LEAL	1(R9), DX;Kv;MOVWLZX	50(SP), R11;Iw;MOVL	R9, R15;Cu;Aiv;AfV;Hm;MOVQ	R12, SI;aa:;LEAL	4(R13), DX;MOVL	R9, (DI)(DX*1);Anp;MOVL	BX, (DI)(DX*1);LEAL	4(R10), DX;AnU;LEAL	(R15)(R15*4), R9;LEAL	(BX)(R9*4), R12;ADDL	$12, R10;Al3;LEAL	(BX)(R9*4), R13;LEAL	8(R13), R13;Eh;MOVL	R10, (DI)(R13*1);AuV;MOVQ	DX, (DI)(R10*1);Aqz;LEAL	18(DX), DX;Cw;MOVW	$0, (DI)(DX*1);Aqz;Ag8;Cw;MOVW	R11, (DI)(DX*1);Aqz;LEAL	12(DX), DX;Cw;MOVL	R8, (DI)(DX*1);Ar;Bp;ab:;Jd;Aw;Aq;Ap;ac:;Ao;ad:;Jd;Aq;Ap;ae:;Ao;Cx

TEXT ·Fn336(SB), $72-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Os;Abc;Hu;Qg;Ac4;Xg;Axv;LEAL	28(R11), R11;Ch;Ka;Axw;Ei;Bs;Ar;Fw;a1:;Xh;LEAL	(DI)(R10*1), R11;LEAL	28(R11), R11;Ch;Ka;LEAL	(DI)(R10*1), R13;Ei;Du;Ar;Fw;a2:;Wk;Ka;Ml;Bby;Eh;Al8;Adr;BbA;AgI;De;Ar;Fw;a3:;LEAL	4(R11), R12;Ny;Ahe;AhU;AgI;Ef;Ar;Fw;a4:;ADDL	$152, R11;Ka;LEAL	152(R13), R12;Ny;Uu;Em;Ar;Fw;a5:;Axv;LEAL	12(R11), R11;Ch;MOVQ	(SI)(R11*1), R11;LEAL	-8(R8), R12;MOVQ	R11, (SI)(R12*1);LEAL	(DI)(R10*1), R10;LEAL	12(R10), R10;Cs;Bau;Ck;BaK;LEAL	-8(R8), R10;Cs;Ay9;Dh;Ez;AlJ;Er;a6:;BTL	$0, BX;Xx;AlJ;Er;a7:;Aev;Ass;BTL	$6, R10;Acx;AlJ;Er;a8:;LEAL	36(BX), R10;Ac4;Dp;Lb;AlJ;Er;a9:;ADDL	$48, BX;aa:;MOVL	(R9)(SI*1), CX;Bw;Ji;Abj;Dx;ab:;Xo;JCC	ac;Abj;Dx;ac:;Ar2;Alz;BTL	$6, R9;JCS	ad;Abj;Dx;ad:;LEAL	36(CX), R9;Ze;Dd;Vc;Abj;Dx;ae:;ADDL	$48, CX;af:;Qj;Ak0;LEAL	24(CX), R10;MOVL	(R10)(SI*1), DI;Ze;CMPL	DI, $25;JCC	ag;Og;Px;Hy;ag:;Og;Px;Ow;Id;MOVL	(R9)(SI*1), BX;MOVL	(R10)(SI*1), CX;ah:;Az;Al;Aa;Aj;Am;Bb;CALL ·Fn408(SB);Fu;Ba;Gi;Bm;AdY;AsG;Hh;Ov;Bi;Cq;Fw;ai:;Ar;aj:;Jl;Al;Fc;Bn;Ac

TEXT ·Fn338(SB), $120-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Df;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Aet;Adu;MOVL	$0, (DI)(R8*1);Yr;Amf;Dp;Mv;Avd;Zu;Af1;Afi;AwF;LEAL	8(CX), R13;AiL;Bp;a1:;Ab;An;Avj;Gv;a2:;Ahs;Cd;Jh;Mi;Xb;Aa;Ag;Ae;Af;An;Pf;Zo;Wd;Mz;AfN;AfL;Aij;Cb;Ab;a3:;MOVL	(DI)(R11*1), SI;LEAL	(SI)(R10*8), R15;LEAL	-8(R15), R15;Eg;MOVL	(DI)(R15*1), R15;BTL	$0, R15;Ju;LEAL	44(R15), DX;MOVWLZX	(DI)(DX*1), DX;SHRL	$2, DX;Ad8;Cg;a4:;MOVL	R15, DX;SHRL	$3, DX;Ad8;a5:;He;Lb;LEAL	(SI)(R10*8), SI;LEAL	-4(SI), SI;Cn;Xv;Ata;AuE;AhL;LEAL	1(R10), DX;MOVL	(DI)(R13*1), CX;MOVL	(DI)(R12*1), AX;Aks;JCC	a8;Anq;AdA;AkJ;CMPL	DX, R10;CMOVLCS	R10, DX;CMPL	DX, $8;AeM;CMOVLHI	DX, CX;Zw;Id;SHLL	$3, R10;Bm;Ez;MOVQ	·_consts+152(SB), AX;ADDQ	AX, DI;Di;LEAQ	-1(BX), AX;MOVQ	m+0(FP), R11;MOVQ	AX, 168(R11);MOVQ	48(R11), AX;Acr;Pw;MOVQ	40(R11), AX;Dg;MOVQ	(DI)(AX*1), BX;MOVQ	8(DI)(AX*1), DI;AwW;CMPQ	BX, R9;Ss;MOVQ	(DI), CX;Nn;Pa;Sa;At;Ct;Au;Bq;Do;Hj;Dw;a6:;AoQ;ADDQ	DX, DI;Di;Ks;MOVQ	m+0(FP), R11;MOVQ	DX, 168(R11);MOVQ	48(R11), DX;CMPQ	DX, DI;Aa5;MOVQ	40(R11), DX;Dg;MOVQ	(DI)(DX*1), BX;MOVQ	8(DI)(DX*1), DX;MOVQ	Ty5(SB), DI;CMPQ	BX, DI;Rj;Bu;Iw;Gs;Nn;At;Bt;Au;Ee;Ky;AfD;Js;Dl;a7:;Oa;Ll;AbM;Zp;MOVL	(SI)(R9*1), DX;LEAL	1(DX), R11;Rp;Wd;AfL;Aij;MOVL	64(SP), R15;Hm;AuC;Wc;Aab;AfN;a8:;MOVL	DX, (DI)(R8*1);MOVL	AX, (DI)(R12*1);LEAL	(AX)(R10*8), CX;LEAL	(AX)(R10*8), R10;Alb;Cs;MOVL	SI, (DI)(R10*1);Kw;MOVL	R15, (DI)(SI*1);MOVL	(DI)(R9*1), SI;Eb;Db;Ab;An;Gv;Er;a9:;Gv;aa:;MOVL	(DI)(R8*1), DX;SHRL	$1, DX;He;Mw;Xb;Bv;MOVQ	CX, 96(SP);Xe;MOVL	DX, 72(SP);Km;Ms;Fs;ab:;Bf;Ac;ac:;Ago;ad:;Bh;Cc;JGE	ae;Lq;MOVL	BX, 48(SP);Aw;Aa;Ag;Ae;Af;AfM;Ade;AmC;Pf;Zo;Jk;Bx;Ab;ae:;AyX;Axr;As9;ADDL	R9, R12;AxH;AkO;Cs;AvM;Ch;MOVQ	(R11)(DI*1), R13;BaI;AyX;AxH;AkO;Cs;MOVQ	R13, (DI)(R10*1);Sm;CMPL	DX, R9;Hz;Dm;af:;AfQ;Ey;Aq;Ap;ag:;Ao;ah:;AfQ;Kk;Aq;Ap;ai:;Ao;Cx

TEXT ·Fn339(SB), $80-12
Ai;Ah;Ak;Fv;Ala;Abk;SHRL	$1, SI;Lr;Eb;Ew;Eu;Ajt;Adj;Fi;Xc;Aaz;Ady;Km;Ms;Bp;a0:;Gk;Ac;a1:;Ago;a2:;Gn;Sf;Jh;Adv;MOVL	BX, 40(SP);Ey;Aa;Ag;Ae;Af;Ajl;It;MOVL	40(SP), BX;Ir;Hk;AeX;AdM;Ab;a3:;Atw;Axr;Ch;MOVQ	(R11)(CX*1), R12;MOVL	(DX)(CX*1), R13;ADDL	R9, R13;AqE;AkO;Cs;MOVQ	(CX)(R10*1), R10;MOVQ	R10, (CX)(R11*1);Atw;AqE;AkO;Cs;MOVQ	R12, (CX)(R10*1);Sm;CMPL	SI, R9;Db;Aa6

TEXT ·Fn34(SB), $136-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Df;Eo;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Aes;Jj;Uy;Yt;Zd;Acq;Mu;MOVQ	DX, DI;Be;Er;a1:;Anz;ADDL	R9, R9;Qg;MOVQ	R10, 88(SP);Ay9;Og;CMOVLCS	R9, DI;CMPL	DI, $8;AlQ;CMOVLHI	DI, R9;Ja;IMULL	R9, CX;MOVL	CX, 72(SP);Dh;Dq;Bw;Fk;MOVL	BX, 68(SP);LEAL	-8(BX), DI;Br;An1;Aos;MOVLQSX	DI, R11;Afi;AoA;AeH;SHLL	CX, R13;Avu;MOVQ	R11, 112(SP);MOVLQSX	R12, R15;ADDQ	R11, R15;LEAL	4(R15), CX;SHRQ	$5, DI;Xb;MOVLQSX	DI, DI;Akc;MOVQ	DI, 96(SP);Un;SUBL	R13, BX;Afe;ApZ;AhA;CMOVLCS	R10, CX;ApY;Aac;CMOVLHI	CX, R13;CMPL	R10, DI;CMOVLCS	DI, R10;CMPL	R10, $32768;Aa3;LEAL	65539(R10), DI;AjV;Sl;LEAL	65539(R13), R10;Ao8;Xv;Br;Ta;Te;Cs;Yu;Yv;Sj;Qy;Sc;Sh;Mr;Ec;Ia;Qw;AaJ;AaG;Ab3;AaE;Aax;Gs;Op;AaC;CMPL	R10, DI;Em;Ci;a2:;LEAL	-1(R13), DI;Br;Ta;Te;Sj;Qy;Sc;Cl;De;Xv;Sh;Mr;Ec;Ia;Qw;Cs;Yu;Yv;AaJ;AaG;Ab3;AaE;Aax;Gs;Op;AaC;Aeg;Em;a3:;Az;Al;AwI;Aol;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Ef;Wt;Aam;Jt;Ajx;An5;Qf;Mt;Acj;Dd;Ol;AoL;Tx;Ij;Tp;Gp;a4:;Af8;AeL;Bc;Dm;a5:;AnL;ADDQ	R11, CX;In;a6:;Lh;Ea;Aa;Aj;Xq;Bq;Do;Hj;Jq;Bc;Dm;a7:;Az;Al;Arw;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Fx;Af8;AeL;Bc;Dr;a8:;Abf;Ae3;Dv;AjT;AjP;AfP;Xj;a9:;Zm;Abq;MOVL	BX, (SI)(CX*1);Aom;MOVL	AX, (SI)(CX*1);aa:;Ry;Ac;ab:;Aoo;Dr;ac:;LEAL	-8(CX), DI;Br;AdJ;Akg;Wk;Ao6;Axg;BaJ;Bg;Be;Fc;Dm;ad:;Lg;Kl;Bi;Abp;AfM;Ajm;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Oa;Es;AmJ;Av1;In;ae:;Dj;Cd;JGE	af;Ado;Bi;Aa;Ag;Ae;Af;Ba;Ajc;Aal;Ll;Qf;Zl;Tp;Cb;af:;Sv;Eh;Yx;Vh;Eg;Vk;Je;AaS;JHI	ae;Fs

TEXT ·Fn340(SB), $160-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Os;AcK;Hu;Fp;Amf;LEAL	36(R10), R11;MOVL	(R11)(DI*1), R12;SHLL	$3, R12;Aw1;Agw;Di;Bh;Bf;Cf;AbG;ADDL	$76, R12;Dt;Rh;Ca;Dg;AvK;Ep;AdV;Aqo;Io;Ads;AwS;AuM;MOVL	R11, 108(SP);MOVL	R13, 104(SP);AiH;Dc;AiI;At;Ct;Au;MOVL	AX, 76(SP);Bq;Do;AoM;Hj;MOVL	104(SP), DI;ADDL	$76, DI;Bs;MOVQ	BX, 112(SP);MOVL	108(SP), DX;AhP;SHLL	$3, DX;Ae8;SUBL	DX, SI;Iw;Abu;Cu;Gy;Aa;Aj;Am;Bb;Hp;AmL;Bq;Av0;Ajf;a1:;AeV;Jj;LEAL	(AX)(DI*8), R8;Adu;Cl;Du;Fo;At7;An7;Dm;a2:;AmR;LEAL	44(R9), R10;Asx;BTL	$6, R10;Pp;Lk;Dw;a3:;LEAL	52(R9), R10;AnX;Lk;LEAL	-24(R11), R12;MOVQ	R10, (SI)(R12*1);LEAL	60(R9), R10;AnX;LEAL	-16(R11), R13;MOVQ	R10, (SI)(R13*1);LEAL	68(R9), R10;AnX;LEAL	-8(R11), R15;MOVQ	R10, (SI)(R15*1);LEAL	72(R9), R10;MOVL	(R10)(SI*1), DX;CMPL	DX, $25;Xy;Aw2;Si;Cp;Tc;MOVQ	R9, 168(CX);MOVQ	48(CX), R9;Gc;Pt;MOVQ	40(CX), R9;Cr;MOVQ	(SI)(R9*1), BX;BaF;AwW;CMPQ	BX, R9;Fx;Aup;MOVL	R12, 108(SP);MOVL	R13, 100(SP);AiO;AiA;Mo;Cu;AbD;Cq;At;Lz;Au;Bq;Do;AmS;Jj;Av7;Cl;Ef;Aud;AjC;Af2;Zq;ADDL	$48, DX;AhP;Iw;Cu;Ft;Aa;Aj;Am;Bb;Hp;Aih;Bq;Ajg;AfA;a4:;Wb;Lk;MOVL	108(SP), R12;AeU;Wf;Afc;Gl;AmL;Zo;Da;a5:;LEAL	48(R9), DX;AhP;a6:;Aqw;LEAL	48(R9), R9;Ck;MOVL	DX, (SI)(R9*1);Bav;Aqw;LEAL	52(R9), R9;Ck;MOVQ	DX, (SI)(R9*1);MOVQ	(SI)(R13*1), DX;Aqw;LEAL	60(R9), R9;Ck;MOVQ	DX, (SI)(R9*1);MOVQ	(SI)(R15*1), DX;LEAL	(AX)(DI*8), AX;LEAL	68(AX), AX;Nd;MOVQ	DX, (SI)(AX*1);a7:;MOVL	l0+8(FP), AX;LEAL	4(AX), DX;AhF;Nd;MOVL	R8, (SI)(AX*1);Wm;MOVL	$1, (SI)(AX*1);MOVL	R11, 64(CX);Aao;Ac;a8:;AfQ;Kk;Aq;Ap;a9:;Ao;aa:;ADDL	$8, AX;ab:;Dj;Cd;AcC;Mi;MOVL	DX, 56(SP);MOVL	AX, 72(SP);Cu;Aa;Ag;Ae;Af;Bq;Vz;Ajf;An7;Zo;Mz;Cb;MOVL	72(SP), AX;ac:;Abz;Ze;BTL	$0, R9;JCS	ad;Ck;INCL	(SI)(R9*1);AyY;ad:;INCL	DX;LEAL	36(R10), R9;Ze;CMPL	R9, DX;AcD;Lk;Dw;ae:;AdQ;Aw;Aq;Ap;af:;Ao;Cx

TEXT ·Fn342(SB), $272-28
Ai;Ah;Ak;As;Bo;Jm;AdD;Gu;Aca;Ax;Ge;Kk;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;AfO;Ab;a0:;MOVL	64(AX), R10;LEAL	-96(R10), R11;MOVQ	32(AX), R12;AuP;Am3;Aph;Db;AaD;Ci;a1:;Aee;Fh;MOVL	$3, R15;Ci;a2:;LEAL	72(R8), R15;LEAL	(R13)(R13*2), CX;ADDL	(R12)(R15*1), CX;LEAL	1(CX), R15;MOVBLZX	(R12)(R15*1), R15;Bv;MOVBLZX	(CX)(R12*1), CX;ANDL	$101, CX;LEAL	(CX)(R15*2), R15;a3:;Adk;Ec;MOVQ	CX, 248(SP);LEAL	8(DI), DX;MOVL	DX, 140(SP);Atd;Un;MOVL	DI, 136(SP);AhK;Am6;Ao5;ADDL	$76, DI;SHLL	$3, DX;AlX;CMPL	DX, DI;Ju;Aii;Cg;a4:;AoQ;ADDQ	DX, R12;MOVLQSX	(R12), R12;Oj;Kj;Nk;CMPQ	R9, R12;JLS	c7;Nj;SHLQ	$4, R12;MOVQ	(R9)(R12*1), DX;MOVQ	8(R9)(R12*1), R9;MOVQ	Ty5(SB), R12;CMPQ	DX, R12;JNE	c6;Ado;Am7;AiO;MOVQ	(R9), SI;Dy;Ec;Af4;At;Bt;Au;Ee;MOVQ	32(SI), R12;AmS;SHRL	$3, DI;MOVQ	168(SI), R9;MOVL	140(SP), R8;MOVL	DI, (R12)(R8*1);MOVQ	248(SP), DI;MOVL	AX, (R12)(DI*1);MOVL	136(SP), DI;AhK;Ad;Abr;Zl;Afu;Wf;Ov;a5:;MOVQ	R9, 144(SP);LEAL	-4(R10), DX;MOVL	$1, (R12)(DX*1);LEAL	-72(R10), AX;MOVL	AX, 140(SP);Bad;LEAL	-16(R10), R9;MOVL	R9, 136(SP);MOVQ	$0, (R12)(R9*1);LEAL	-24(R10), R8;MOVL	R8, 132(SP);MOVQ	$0, (R12)(R8*1);LEAL	-32(R10), AX;MOVL	AX, 128(SP);Bad;LEAL	-40(R10), SI;MOVL	SI, 124(SP);Afx;LEAL	-64(R10), SI;MOVL	SI, 120(SP);Afx;LEAL	-56(R10), SI;MOVL	SI, 116(SP);AsR;LEAL	-88(R10), SI;MOVL	SI, 112(SP);Afx;LEAL	-48(R10), SI;MOVL	SI, 108(SP);MOVW	R13, (R12)(SI*1);AeE;LEAL	-52(R10), SI;LEAL	-44(R10), AX;LEAL	(CX)(DI*8), R8;Qj;By;AgT;LEAL	28(R9), R9;Ck;MOVQ	R9, 248(SP);AgT;LEAL	20(R9), R9;Ck;MOVQ	R9, 240(SP);AgT;LEAL	12(R9), R9;Ck;MOVQ	R9, 232(SP);AgT;LEAL	4(R9), R9;Ck;MOVQ	R9, 224(SP);AgT;LEAL	36(R9), R9;Ck;MOVQ	R9, 216(SP);LEAL	-50(R10), R9;ADDL	$-74, R10;Aix;AcJ;LEAL	40(R10), R10;Cs;MOVQ	R10, 208(SP);AcJ;LEAL	42(R10), R10;Cs;MOVQ	R10, 200(SP);AcJ;LEAL	44(R10), R10;Cs;MOVQ	R10, 192(SP);AcJ;LEAL	62(R10), R10;Cs;MOVQ	R10, 184(SP);AcJ;LEAL	54(R10), R10;Cs;MOVQ	R10, 176(SP);AcJ;LEAL	46(R10), R10;Cs;MOVQ	R10, 168(SP);AcJ;LEAL	66(R10), R10;Cs;LEAL	(CX)(DI*8), CX;LEAL	68(CX), CX;Bv;MOVQ	CX, 160(SP);Ak9;Dv;Ch;MOVQ	R11, 152(SP);CMPL	R13, $65533;AsU;MOVL	$24, R11;ApP;AjO;MOVW	R15, (R12)(SI*1);MOVL	DI, (R12)(AX*1);Atd;MOVL	DX, (R12)(R8*1);MOVL	136(SP), DX;Ai5;MOVQ	248(SP), DI;Aou;MOVL	132(SP), DX;Ai5;MOVQ	240(SP), DI;Aou;MOVL	128(SP), DX;Ai5;MOVQ	232(SP), DI;Aou;MOVL	124(SP), DX;Ai5;MOVQ	224(SP), DI;Aou;MOVL	(AX)(R12*1), DX;MOVQ	216(SP), DI;MOVL	DX, (R12)(DI*1);MOVW	$0, (R12)(R9*1);Ac9;Avs;Axa;AeV;MOVWLZX	(DI)(R12*1), DI;MOVQ	208(SP), R8;Bbh;MOVWLZX	(R9)(R12*1), DI;MOVQ	200(SP), R8;Bbh;BbG;MOVQ	192(SP), DI;MOVW	SI, (R12)(DI*1);MOVL	116(SP), SI;Amj;MOVQ	184(SP), DI;MOVL	SI, (R12)(DI*1);MOVL	120(SP), SI;Bax;MOVQ	176(SP), DI;BaP;MOVL	140(SP), SI;Bax;MOVQ	168(SP), DI;BaP;MOVWLZX	(DX)(R12*1), DX;MOVW	DX, (R12)(R10*1);MOVL	112(SP), DX;Ai5;MOVQ	160(SP), SI;MOVQ	DX, (R12)(SI*1);MOVL	$0, (R12)(CX*1);Wa;Am1;MOVQ	(BX)(R12*1), CX;Aob;MOVQ	CX, (R12)(DX*1);MOVL	(DX)(R12*1), CX;LEAL	48(CX), SI;Afx;LEAL	64(CX), SI;MOVW	$0, (R12)(SI*1);LEAL	32(CX), SI;AsR;LEAL	56(CX), SI;Afx;Ar3;MOVWLZX	(R12)(SI*1), DI;ANDL	$65087, DI;MOVW	DI, (R12)(SI*1);LEAL	66(CX), SI;BbG;Eb;Ez;MOVL	l4+24(FP), DI;Kn;Dw;a6:;MOVL	l4+24(FP), DI;LEAL	84(DI), R8;Ak6;Axf;IMULL	SI, R9;LEAL	(R9)(R9*1), SI;Axm;a7:;LEAL	36(CX), R8;Ats;Ht;SHLL	$3, R8;Id;SUBL	R8, CX;Dd;Mv;Acg;JCC	a8;Bc;Dr;a8:;Fc;a9:;MOVQ	R12, 256(SP);Aum;MOVL	SI, 88(SP);ADDL	$72, DI;MOVL	DI, 140(SP);Hf;Ij;Xi;Av6;Sr;aa:;Bc;Fo;MOVQ	144(SP), BX;ab:;LEAL	16(R10), SI;Amj;LEAL	4(R10), DI;AhK;LEAL	28(R10), R8;ADDL	SI, DI;SUBL	DI, AX;MOVL	AX, (R12)(R8*1);LEAL	40(R10), AX;Bbn;CMPL	AX, $65533;Rg;LEAL	20(R10), DI;AhK;LEAL	32(R10), R8;IMUL3L	$30, DI, DI;ADDL	DI, SI;Axm;ADDL	$500, SI;MOVL	SI, (R12)(R8*1);ac:;He;JEQ	aq;LEAL	(CX)(DX*8), SI;LEAL	-8(SI), SI;Cn;Bv;AlX;Ix;ANDL	$1, CX;Amj;Bw;Ol;Lp;AjV;LEAL	70(R10), R9;MOVW	DI, (R12)(R9*1);Pc;ANDL	$65280, R8;SHRL	$8, R8;LEAL	68(R10), R9;Bbm;Jw;ad:;LEAL	36(DI), R8;MOVL	(R12)(R8*1), R9;Dd;Vc;MOVL	$68, R9;Dx;ae:;MOVL	$40, R9;af:;ADDL	DI, R9;Ck;Axf;LEAL	68(R10), R11;MOVW	R9, (R12)(R11*1);Ats;Cz;Pq;MOVL	$70, R8;Hy;ag:;MOVL	$42, R8;ah:;ADDL	DI, R8;By;MOVWLZX	(R8)(R12*1), R8;LEAL	70(R10), R9;Bbm;LEAL	44(DI), R8;MOVBLZX	(R12)(R8*1), R8;BTL	$3, R8;JCC	ai;LEAL	44(R10), R8;Bbx;ORL	$8, R9;MOVW	R9, (R12)(R8*1);ai:;Rr;ANDL	$1, SI;Eb;Aba;LEAL	44(R8), R9;AyA;BTL	$4, R9;JCC	aj;LEAL	44(R10), R9;MOVWLZX	(R12)(R9*1), R11;ORL	$16, R11;MOVW	R11, (R12)(R9*1);aj:;CMPL	DX, $1;JEQ	aq;Ar4;Ayz;TESTL	$3, DX;Su;Bw;AcI;LEAL	40(DI), CX;Bbv;Ack;Su;LEAL	64(DI), AX;Bbn;Eb;St;LEAL	64(R8), CX;Bbv;Ack;JCC	ao;Ri;ak:;Bm;Vg;Co;Yj;al:;INCL	AX;Yj;am:;ANDL	$65280, DI;SHRL	$8, DI;Agz;Su;Eb;JEQ	an;Co;Yj;an:;LEAL	64(R8), AX;MOVWLZX	(R12)(AX*1), CX;ao:;LEAL	1(CX), AX;ap:;LEAL	64(R10), CX;MOVW	AX, (R12)(CX*1);aq:;Aih;Bq;MOVL	AX, 64(CX);Aao;Ac;ar:;He;SETEQ	R15B;AeE;ADDL	R15, R11;Aic;ADDL	$8, AX;Sa;Lo;Av6;Iz;Ie;At5;as:;Ang;Aag;Auc;LEAQ	-1(R9), BX;Cd;JGE	at;AuX;Adl;Ab;Aa;Ag;Ae;Af;Aob;Ae8;MOVL	140(SP), DI;Qd;Qf;Zn;MOVQ	256(SP), R12;MOVL	52(SP), R13;Cb;Aic;at:;MOVQ	BX, 144(SP);LEAL	6(AX), R9;Ck;LEAL	4(AX), R15;Eg;Ov;LEAL	20(R10), BX;MOVL	(BX)(R12*1), AX;Axf;MOVWLZX	(R15)(R12*1), R15;AlX;Bm;JNE	av;Xo;JCS	av;LEAL	45(CX), DX;Ayz;AaL;JCS	au;Aob;JMP	av;au:;Ar4;Bbw;ORL	$256, DI;Axa;Aob;MOVL	140(SP), DI;av:;Xo;JCC	ax;MOVBLZX	R9B, DX;Cz;JEQ	aw;MOVL	R15, 100(SP);SHRL	$8, R9;SHRL	$8, R15;ANDL	$15, R15;ADDL	R9, DX;Zf;MOVBLZX	R8B, DI;JMP	az;aw:;LEAL	4(R10), AX;AzO;LEAL	12(R10), AX;MOVBLZX	R15B, R8;MOVL	R8, (R12)(AX*1);LEAL	8(R10), R8;Aad;SHRL	$8, R15;ANDL	$15, R15;MOVL	R15, (R12)(R8*1);ANDL	$65280, R9;SHRL	$8, R9;Rp;AaD;JMP	b1;ax:;Ar2;AyA;BTL	$7, R9;JCC	ay;LEAL	44(R10), R9;MOVWLZX	(R12)(R9*1), DX;ORL	$128, DX;MOVW	DX, (R12)(R9*1);ay:;Arp;LEAL	8(CX), DX;Ahc;MOVL	(R9)(R12*1), R9;Atd;AhK;Cz;JEQ	b0;ArH;Ats;LEAL	16(CX), R11;Atr;LEAL	24(CX), SI;Azm;ADDL	R8, DX;ADDL	DI, R11;Cz;MOVL	$0, R8;CMOVLNE	R8, R9;Wl;Ke;MOVL	DX, R15;Aab;AbQ;Ae8;az:;LEAL	16(R10), R11;ADDL	(R12)(R11*1), DX;MOVL	DX, (R12)(R11*1);LEAL	24(R10), R11;Atr;ADDL	R9, DI;LEAL	(AX)(R15*1), R9;LEAL	4(R10), AX;Ck;Pm;MOVL	$0, R15;CMOVLNE	R15, R11;ADDL	R11, DI;Br;SHLQ	$32, DI;ORQ	R9, DI;MOVQ	DI, (R12)(BX*1);MOVL	(R12)(AX*1), BX;Wm;Zn;AbE;Kc;JMP	b2;b0:;LEAL	12(R10), AX;MOVL	R9, (R12)(AX*1);LEAL	8(R10), AX;AzO;LEAL	4(R10), DX;MOVL	DI, (R12)(DX*1);LEAL	24(CX), DX;LEAL	20(CX), AX;LEAL	16(CX), R9;MOVL	(R12)(DX*1), DX;Atq;Att;Rp;Aiv;Zx;Aby;Aad;Aut;b1:;LEAL	24(R10), DI;MOVL	R9, (R12)(DI*1);MOVL	R15, (R12)(BX*1);LEAL	16(R10), BX;MOVL	R8, (R12)(BX*1);b2:;ADDL	R8, DX;Xo;JCC	b6;LEAL	32(R10), BX;Ix;SHLL	$26, CX;SARL	$31, CX;ANDL	$610, CX;Axl;Am1;ANDL	$61440, AX;SHRL	$12, AX;LEAL	40(R10), R8;MOVWLZX	(R12)(R8*1), R8;ADDL	AX, DX;CMPL	R8, $65534;JCS	b4;Lp;ANDL	$10, DI;Aef;JEQ	b3;Pc;JMP	b4;b3:;ADDL	$100, CX;Am1;Pc;b4:;LEAL	56(R10), CX;MOVL	(R12)(CX*1), CX;CMPL	R13, DX;CMOVLCS	DX, R13;BTL	$3, DI;JCC	b5;AaD;JMP	bo;b5:;Zx;ANDL	$65280, DI;SHRL	$8, DI;AaD;JMP	bk;b6:;LEAL	28(CX), BX;LEAL	36(CX), DI;LEAL	40(CX), R8;Bbx;AyW;MOVL	(R12)(DI*1), R15;CMPL	R9, $65534;JEQ	bb;LEAL	45(CX), AX;MOVBLZX	(R12)(AX*1), AX;BTL	$1, AX;JCC	b7;MOVL	$610, AX;JMP	b8;b7:;LEAL	32(CX), AX;Atq;b8:;ArO;ADDL	(R12)(R11*1), AX;MOVL	AX, (R12)(R11*1);LEAL	40(R10), SI;Bbz;CMPL	SI, $65533;JLS	be;Ar3;MOVBLZX	(R12)(SI*1), SI;BTL	$2, SI;JCS	be;CMPL	R9, $65535;JNE	b9;Pm;JNE	b9;AaD;JMP	be;b9:;Agy;JCC	ba;LEAL	100(AX), SI;Baa;JMP	be;ba:;Pm;JEQ	be;LEAL	48(CX), SI;Azm;IMUL3L	$100, SI, SI;ADDL	AX, SI;Baa;JMP	be;bb:;LEAL	20(CX), R9;LEAL	16(CX), AX;LEAL	45(CX), R11;MOVBLZX	(R12)(R11*1), R11;Att;Atq;BTL	$1, R11;JCC	bc;MOVL	$610, R11;JMP	bd;bc:;LEAL	32(CX), R11;Atr;bd:;LEAL	32(R10), SI;IMUL3L	$-30, R9, R9;SUBL	AX, R9;ADDL	R11, R9;ADDL	(R12)(SI*1), R9;ADDL	$-500, R9;MOVL	R9, (R12)(SI*1);be:;MOVL	(R12)(DI*1), SI;ADDL	BX, DX;Eb;JNE	bf;Ms;JMP	bg;bf:;LEAL	60(CX), BX;AyW;bg:;LEAL	60(R10), SI;ADDL	BX, (R12)(SI*1);MOVL	(R12)(DI*1), BX;Dh;JNE	bh;Ms;JMP	bi;bh:;LEAL	56(CX), BX;MOVL	(R12)(BX*1), BX;bi:;LEAL	56(R10), SI;ADDL	(R12)(SI*1), BX;MOVL	BX, (R12)(SI*1);Ar3;Bbz;CMPL	R13, DX;CMOVLCS	DX, R13;BTL	$2, SI;JCC	bj;Oy;Zn;Wq;Ex;Ae8;JMP	bq;bj:;MOVWLZX	(R12)(R8*1), DI;Oy;Ae8;Zn;Ex;bk:;MOVWLZX	DI, BX;Dh;JNE	bl;AaL;JMP	bn;bl:;Eb;JNE	bm;AaL;JMP	bn;bm:;LEAL	(SI)(R11*2), BX;Dv;MOVWLZX	(BX)(R12*1), DI;Cl;JNE	bw;AaL;bn:;JCC	bp;Anc;bo:;BTL	$1, DI;JCC	br;LEAL	56(R10), DX;Po;MOVL	CX, (R12)(DX*1);Ale;Aqu;Ec;SHRL	$2, DI;ANDL	$1, DI;JMP	bu;bp:;LEAL	44(DX), DI;MOVWLZX	(R12)(DI*1), DI;bq:;AaK;JCS	bt;Anc;br:;Pm;JNE	bs;AaK;Zx;Ada;JMP	c1;bs:;Ale;MOVL	(R12)(CX*1), DX;LEAL	48(DI), BX;ADDL	(R12)(BX*1), DX;MOVL	DX, (R12)(CX*1);LEAL	52(DI), CX;AlX;Zx;Ada;JMP	bz;bt:;LEAL	56(R10), BX;Po;Am1;Ale;Aqu;LEAL	44(DX), CX;MOVWLZX	(R12)(CX*1), DI;SHRL	$1, DI;ANDL	$1, DI;Ft;bu:;Cl;JEQ	bv;Oy;Ada;Cy;JMP	bz;bv:;Xo;Oy;Ada;JMP	c1;bw:;LEAL	56(R10), DI;Po;MOVL	CX, (R12)(DI*1);Ale;Aqu;MOVWLZX	(BX)(R12*1), CX;Dy;Aph;JNE	bx;AaL;Ada;JMP	c1;bx:;Aee;JNE	by;Ada;Cy;JMP	bz;by:;LEAL	(BX)(BX*2), CX;Ada;Axl;Po;MOVBLZX	(R12)(CX*1), CX;Xo;JCC	c0;Cy;bz:;LEAL	52(R10), DI;ADDL	CX, (R12)(DI*1);AaL;JMP	c1;c0:;AaL;c1:;JCC	c2;SHRL	$3, DX;Ad8;JMP	c5;c2:;LEAL	44(DX), CX;MOVBLZX	(R12)(CX*1), DI;BTL	$6, DI;JCC	c3;LEAL	44(R10), DI;MOVWLZX	(R12)(DI*1), R8;ORL	$64, R8;MOVW	R8, (R12)(DI*1);c3:;ADDL	$40, DX;MOVWLZX	(R12)(DX*1), DX;CMPL	DX, $65535;JNE	c4;LEAL	42(R10), DX;MOVW	$-1, (R12)(DX*1);Ar4;Bbw;ORL	$24, DI;Axa;c4:;MOVWLZX	(R12)(CX*1), DX;SHRL	$2, DX;Ad8;c5:;Vu;Po;Ajh;MOVL	(DI)(R12*1), R8;LEAL	36(R8), R9;Att;AkE;JHI	ar;At5;Iz;MOVL	R13, AX;AiS;MOVQ	144(SP), BX;Dm;c6:;Bi;MOVQ	R12, BX;Aq;Ap;c7:;Ao;Cx

TEXT ·Fn345(SB), $64-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;AmF;LEAL	-32(CX), SI;Ej;Nh;Dh;Bs;Ts;LEAL	-8(CX), R8;Afv;LEAL	-16(CX), R8;Afv;AqY;Afv;Fi;MOVQ	(DI)(R8*1), R8;AbQ;MOVQ	R8, (DI)(R9*1);LEAL	-24(CX), BX;Afe;Az;Al;Gy;Aa;Aj;Am;Np;Ab;Rd;Abp;Aa;Aj;CALL ·Fn245(SB);Ab;Bz;AbS;LEAL	12(SI), DI;Aw4;Agq;Ff;MOVL	(DX)(DI*1), BX;Rd;Aoh;CMPQ	DX, R8;Pr;Jo;Fd;Afy;AfJ;AdU;Uw;Fl;Dc;At;Ct;Au;Ab;Fv;ADDQ	·_consts+224(SB), CX;MOVLQSX	(CX), CX;Rd;Cf;CMPQ	SI, CX;JLS	a3;Ca;SHLQ	$4, CX;MOVQ	(CX)(SI*1), DI;MOVQ	8(CX)(SI*1), DX;Qt;CMPQ	DI, BX;Fh;Dc;Ad;At;Ct;Au;Bq;Aod;Cu;Vu;a1:;Am2;Al;Ac;a2:;MOVQ	DI, AX;Aq;Ap;a3:;Ao;a4:;Ev;Ey;Aq;Ap;a5:;Ao;Cx

TEXT ·Fn346(SB), $176-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ds;Qe;Adz;LEAL	-48(SI), R9;Hu;AkU;Ac6;Dp;Bs;AwL;MOVL	R9, 132(SP);Arn;MOVL	R10, 128(SP);ArT;MOVL	R11, 124(SP);Ahn;MOVL	R12, 120(SP);LEAL	20(CX), R13;MOVL	R13, 116(SP);LEAL	32(CX), R15;MOVL	R15, 112(SP);LEAL	24(CX), DI;MOVL	DI, 108(SP);LEAL	28(CX), BX;MOVL	BX, 104(SP);Aex;MOVL	SI, 100(SP);LEAL	20(CX), R9;Avf;LEAL	32(CX), AX;MOVL	AX, 92(SP);LEAL	24(CX), AX;MOVL	AX, 88(SP);LEAL	28(CX), AX;Aue;Fc;MOVQ	AX, 152(SP);Arp;Avd;LEAL	28(CX), SI;Wp;MOVL	CX, R15;MOVQ	R15, 144(SP);LEAL	12(CX), R15;Au3;Apl;Ais;Ar;Ar;Ts;Ci;a1:;LEAL	-8(SI), R9;AvC;LEAL	-16(SI), R9;AvC;LEAL	-24(SI), R9;AvC;LEAL	-40(SI), R9;LEAL	-24(SI), R10;Wi;Az;LEAL	-32(SI), R11;LEAL	-40(SI), R12;LEAL	-32(SI), R13;MOVL	R13, 132(SP);Aip;MOVQ	R13, 152(SP);MOVQ	(R13)(R8*1), R13;MOVQ	R13, (R8)(R9*1);Al;Mj;Ix;Tu;Ng;Aa;Aj;Am;Bb;If;CALL Fn344(SB);Ab;Bz;Ga;AtW;An0;MOVQ	152(SP), R10;AwO;Td;Al;Ot;Aa;Aj;CALL ·Fn245(SB);Or;AjG;MOVL	DX, 64(R8);Ac;a2:;ADDL	$24, CX;MOVL	104(SP), BX;Ou;Amu;Av4;MOVL	R15, 48(SP);AmK;a3:;Az;Bk;AaZ;Zw;Ab;Bg;Aa;Ag;Ae;Af;Tn;AeV;Aoc;Wd;Amu;MOVL	124(SP), R11;MOVL	120(SP), R12;AtV;Be;Aoa;a4:;MOVQ	DX, 136(SP);AhR;Axu;LEAL	20(DX), DX;Cw;Atj;Azc;LEAL	(CX)(R10*1), SI;Aed;Pr;MOVL	(R8)(AX*1), BX;Aed;JCC	a9;MOVL	BX, (R8)(DX*1);MOVQ	(R9)(R8*1), DX;LEAL	(CX)(R10*1), R15;Alo;Eg;MOVQ	DX, (R8)(R15*1);Dr;a5:;CMPL	R15, $-1;Lb;SUBL	BX, R15;ADDL	(R8)(R12*1), R15;Az5;LEAL	(CX)(R10*1), BX;LEAL	12(BX), BX;Dv;LEAL	(CX)(R10*1), R9;LEAL	8(R9), R9;Ck;MOVL	(R8)(R9*1), AX;Atu;AlU;CMPL	R13, AX;JCC	a6;SUBL	R13, AX;Aij;ADDL	(R8)(R13*1), AX;Dw;a6:;MOVL	(DI)(R8*1), R13;Rn;SUBL	R13, AX;MOVL	104(SP), R13;Atu;CMPL	BX, AX;Mj;MOVL	$0, R11;CMOVLCS	R11, AX;MOVL	112(SP), R11;ADDL	(R8)(R11*1), AX;Zu;Iw;MOVL	R13, AX;Aij;a7:;Dv;SHLQ	$32, BX;Nd;ORQ	BX, AX;MOVQ	AX, (R8)(R9*1);MOVL	(R12)(R8*1), AX;ApS;JHI	a8;Aoa;Wd;AtV;Dr;a8:;MOVQ	$-1, (R8)(R9*1);AyN;Aoa;Wd;AtV;a9:;Axu;Ag8;Cw;Atj;Azc;Aed;Nu;Av5;MOVL	(R8)(R10*1), BX;Aed;JCS	aa;Ade;Dx;aa:;MOVL	BX, (R8)(DX*1);Ade;MOVQ	(DX)(R8*1), R15;Rq;MOVQ	R15, (R8)(BX*1);Dx;ab:;SUBL	BX, R15;AiM;AeU;ADDL	(R8)(R13*1), R15;Az5;LEAL	(CX)(R10*1), R10;Alb;Cs;Cn;MOVL	(R8)(SI*1), DI;Hi;AeT;AhR;Acq;JCC	ac;SUBL	R9, DI;Mg;ADDL	(R8)(R9*1), DI;Fs;ac:;Mh;AmR;MOVL	(R9)(R8*1), DI;SUBL	DI, R10;Zp;AeT;Vx;Aco;MOVL	$0, R12;CMOVLCS	R12, R10;MOVL	92(SP), R12;ADDL	(R8)(R12*1), R10;MOVL	120(SP), R12;Ke;Mg;ad:;Cs;SHLQ	$32, R10;Br;ORQ	R10, DI;MOVQ	DI, (R8)(SI*1);MOVL	(R13)(R8*1), R10;Akw;JHI	ae;Ade;AeV;Wd;Av5;Aip;Dx;ae:;MOVQ	$-1, (R8)(SI*1);AyN;Ade;AeV;Wd;Av5;Aip;af:;MOVL	48(SP), R15;INCL	R15;MOVL	132(SP), DX;MOVL	(DX)(R8*1), SI;Aqj;Yd;Ab;An;Ad;Zh;Av4;Cm

TEXT ·Fn347(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;Ic;Akb;MOVBQSX	(SI), SI;MOVBLZX	SIB, R8;Br;Anu;Eb;JLT	a0;Cy;Gp;a0:;Aee;Db;Cy;Fs;a1:;CMPL	SI, $-32;AaX;CMPL	SI, $-62;AaW;Cy;Fs;a2:;ANDL	$31, SI;AnE;Co;Dm;a3:;CMPL	SI, $-17;On;ADDL	$-240, R8;Anu;CMPL	SI, $-12;Aa4;Cy;Fs;a4:;Arc;AeC;AbQ;SHRL	$4, SI;MOVQ	·_consts+240(SB), R10;ADDL	R10, SI;Akb;MOVBQSX	(SI), SI;MOVLQSX	R8, R10;BTL	R10, SI;Xy;Cy;Fs;a5:;ANDL	$63, R9;SHLL	$6, R8;ORL	R9, R8;Anu;Akq;Ez;Rk;Fs;a6:;ArD;Yw;XORL	$-128, SI;MOVBLZX	SIB, R9;AgL;Ps;Rk;Fs;a7:;AhH;Er;a8:;ANDL	$15, SI;AnE;MOVQ	·_consts+232(SB), R8;ADDL	SI, R8;MOVBLZX	(DX)(R8*1), R8;LEAL	1(BX), R9;Alx;Kf;SHRL	$5, R9;Ai2;BTL	R9, R8;Acy;Cy;Fs;a9:;ANDL	$63, R10;Rr;Tu;AeI;aa:;SHLL	$6, R8;Yz;ORL	R8, SI;AnE;Ack;Ol;ab:;LEAL	(BX)(AX*1), CX;Bv;Ayr;XORL	$-128, CX;Tg;CMPL	CX, $63;Rg;Ov;Fs;ac:;SHLL	$6, SI;ORL	CX, SI;AnE;INCL	AX;Bn;Ac;ad:;MOVL	$-1, (DX)(DI*1);ae:;Fc;Bn;Ac

TEXT ·Fn348(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;Akq;Pp;Ic;AdW;Lp;AnF;CMPL	CX, $4;Va;Rk;Cg;a0:;Gy;ANDL	$64512, SI;CMPL	SI, $55296;Bs;Rk;Cg;a1:;ADDL	$2, BX;Axc;Ic;ANDL	$64512, BX;CMPL	BX, $56320;Du;Rk;Cg;a2:;SHLL	$10, CX;LEAL	(CX)(SI*1), BX;Ayc;Jz;Cj;a3:;Ahz;a4:;Oz;MOVL	BX, (DX)(SI*1);a5:;Fc;Bn;Ac

TEXT ·Fn349(SB), $0-28
Ai;Ah;Ak;As;Bo;Bz;Akq;Pp;Ic;AoW;Rr;SHLL	$8, SI;SHRL	$8, R8;ORL	R8, SI;MOVWLZX	SI, R8;Am9;MOVL	R8, (DX)(R9*1);CMPL	CX, $4;Va;Rk;Cg;a0:;ANDL	$64512, SI;CMPL	SI, $55296;Bs;Rk;Cg;a1:;LEAL	2(BX), CX;AjL;Dy;ANDL	$64512, CX;CMPL	CX, $56320;Du;Rk;Cg;a2:;SHLL	$10, R8;LEAL	(R8)(BX*1), BX;Ayc;Jz;Cj;a3:;Ahz;a4:;Oz;MOVL	BX, (DX)(SI*1);a5:;Fc;Bn;Ac

TEXT ·Fn35(SB), $104-20
Ai;Ah;Ak;As;Bz;Ic;AeC;Ie;LEAL	1(BX), R9;AkQ;LEAL	2(BX), R11;LEAL	2(CX), R12;Ar8;LEAL	3(CX), R15;Lr;AcU;MOVBLZX	(DX)(R9*1), SI;MOVB	SIB, (DX)(R10*1);MOVBLZX	(DX)(R11*1), SI;MOVB	SIB, (DX)(R12*1);MOVL	(R13)(DX*1), SI;MOVB	SIB, (DX)(R15*1);MOVL	(DX)(R13*1), SI;Eb;Ew;Eu;Eo;Aar;MOVL	R13, 68(SP);Abe;AnG;Hf;MOVL	$4, R9;Ms;Bp;a0:;Gk;AhI;Av;Ac;a1:;ADDL	$28, R8;Awy;a2:;Afe;Tx;Qj;LEAQ	-1(DI), R10;Agl;Jh;Nm;Aa;Ag;Ae;Af;An;Wz;Abp;AmH;Hh;Ll;AmI;Aon;Ab;a3:;AtG;LEAL	(R8)(R11*1), R12;Aln;Dz;Ay1;LEAL	(R9)(R15*1), R15;LEAL	7(R15), R15;LEAL	(R11)(R8*1), DI;CMPL	R15, $1023;Aa2;LEAL	(CX)(R9*1), R15;Br;Ays;Eg;MOVB	DIB, (DX)(R15*1);AqN;LEAL	1(R15), R15;Eg;Asr;AqR;Arf;Br;Ayn;AqN;LEAL	2(R15), R15;Eg;Asr;AqR;LEAL	2(DI), DI;Br;Ayn;Ay1;AqR;LEAL	3(DI), DI;Br;MOVL	R15, (DX)(DI*1);MOVL	(R12)(DX*1), DI;Cl;Fl;ADDL	$7, R9;Cg;a4:;AoB;AdP;LEAL	(R8)(R11*1), SI;LEAL	4(SI), SI;Cn;Vs;LEAL	(R9)(CX*1), BX;LEAL	7(BX), BX;Ft;Aa;Aj;Am;Bb;Hp;MOVQ	80(SP), DX;Ub;Vs;Ku;LEAL	(R8)(DX*1), R9;LEAL	7(R9), R9;Ab;An;Cq;Abp;AmH;Hh;AbZ;AmI;a5:;Ux;MOVL	(R13)(DX*1), R11;CMPL	R11, BX;Aa0;Ue;Wo;Av;Ac;a6:;Ue;Bc;Av;Ac

TEXT ·Fn351(SB), $136-28
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;Os;Abc;Hu;LEAL	1204(BX), R10;Ac4;Dp;Ef;Acg;Ns;LEAL	45(R10), R11;Ast;BTL	$1, R11;Sn;MOVL	$610, R10;Ci;a1:;ADDL	$32, R10;Ac4;Ci;a2:;SHLL	$26, R10;SARL	$31, R10;ANDL	$610, R10;a3:;Aeg;JCC	a6;a4:;LEAL	1156(BX), R10;Al5;Ml;Ny;Am3;Xg;MOVL	CX, 108(SP);LEAL	(CX)(R12*1), R15;Eg;AhU;LEAL	4(R15), BX;LEAL	156(R15), DI;Jj;LEAL	(CX)(R12*1), R12;Aln;Dz;MOVL	(R12)(SI*1), CX;AlV;Ik;Pr;MOVL	DI, (SI)(R12*1);a5:;LEAL	4(R11), DI;Jj;Cl;Im;Adt;Aix;Am0;Am6;LEAL	160(R15), R11;Ka;Ob;Ck;MOVQ	R9, 112(SP);LEAL	-12(R8), R12;MOVL	R12, 100(SP);LEAL	-8(R8), R15;AiO;LEAL	-3(R8), CX;MOVL	CX, 92(SP);LEAL	-1(R8), R11;MOVL	R11, 88(SP);Apd;Adu;Ij;Hf;Er;a6:;Cy;a7:;Jl;Al;Fc;Bn;Ac;a8:;Ar;Dw;a9:;ADDL	$32, R11;aa:;Anf;Aag;Az;Bk;JGE	ab;AoL;Bg;Aa;Ag;Ae;Af;Zr;Ot;Ajc;Aii;Qd;Aam;Vt;Ah9;MOVL	100(SP), R12;Afu;Wf;Be;Ab;ab:;Aky;JEQ	at;MOVL	(SI)(R10*1), AX;MOVL	(SI)(AX*1), AX;LEAL	(R11)(AX*1), CX;LEAL	28(CX), CX;Bv;AhZ;LEAL	(AX)(R11*1), R15;Bw;Nt;Ab;Zr;Wf;AcH;ac:;Eg;AtM;Apn;AtM;CMPL	R15, BX;JCC	ad;Ab;Zr;Wf;AcH;ad:;Aah;SHLL	$5, R8;LEAL	(R8)(AX*1), CX;Bv;AhZ;LEAL	152(CX), BX;LEAL	(R8)(AX*1), R13;LEAL	28(R13), R13;Eh;AtL;MOVL	(SI)(BX*1), BX;Aej;Vc;Id;MOVWLZX	(SI)(R10*1), R10;Dp;Rj;LEAL	20(CX), R10;AtI;Dp;Rj;Vt;ae:;ADDL	$500, BX;af:;MOVL	R8, 80(SP);LEAL	156(CX), R10;LEAL	(R8)(AX*1), AX;LEAL	8(AX), AX;Nd;LEAL	100(BX), R8;Aej;CMOVLEQ	R8, BX;MOVL	BX, (SI)(R9*1);AzC;MOVL	(SI)(AX*1), R10;Acn;Aa5;MOVL	R8, (SI)(AX*1);Iz;ag:;SUBL	R10, R8;MOVL	R8, (SI)(R12*1);LEAL	160(CX), R8;Qb;MOVL	96(SP), R10;Anw;Aej;Ss;Th;Jw;ah:;Ie;BbI;Cz;AdY;Mx;ai:;Zs;MOVW	$0, (SI)(R13*1);MOVL	84(SP), R13;MOVB	R8B, (SI)(R13*1);Abw;AcT;MOVBLZX	(SI)(R13*1), CX;Bw;AcA;Ab;Zr;Ot;Wl;Vt;Afu;Wf;AcH;aj:;AtO;MOVL	l2+16(FP), R8;CMPL	R8, CX;JCC	ak;Ab;Zr;Ot;Wl;Vt;Afu;Wf;AcH;ak:;JHI	al;MOVL	(SI)(R10*1), CX;Hh;CMPL	CX, R8;JGT	am;Ab;Zr;Ot;Wl;Vt;Afu;Wf;AcH;al:;MOVL	(SI)(R12*1), BX;Ux;SUBL	CX, R8;IMULL	R8, BX;CMPL	BX, $1800;JHI	av;Hh;am:;AtS;Amk;AwZ;MOVL	64(R13), BX;LEAL	-16(BX), AX;Zt;MOVL	AX, 64(R13);AhZ;Ae7;Axw;LEAL	28(R12), R12;Dz;Ah1;LEAL	(CX)(R10*1), AX;El;JEQ	an;Bc;Sr;an:;MOVL	108(SP), R12;LEAL	(CX)(R12*1), R9;LEAL	28(R9), R9;Ck;Ah3;ADDL	CX, R12;Dd;JEQ	ao;Aam;Bc;Sr;ao:;MOVL	CX, 72(SP);Abz;Ah3;Wo;BbF;Dz;Ah1;Ng;MOVWLZX	(SI)(CX*1), CX;Ack;JEQ	ap;Aam;Bc;Sr;ap:;LEAL	4(R9), AX;MOVL	(SI)(AX*1), AX;LEAL	4(R12), CX;AhZ;Ack;JEQ	aq;Aam;Bc;Sr;aq:;ADDL	$152, R9;Ah3;ADDL	$152, R12;Ah1;AaO;JEQ	ar;Aam;Bc;Sr;ar:;AmZ;Ae4;LEAL	(DI)(R10*1), R8;LEAL	12(R8), R8;By;MOVQ	(SI)(R8*1), R8;Aq7;AwJ;MOVL	108(SP), R8;LEAL	(DI)(R8*1), DI;Arq;Br;An1;Is;Ie;MOVQ	DI, (SI)(R8*1);Az;MOVQ	DX, 168(R13);ADDL	$-8, BX;Jd;Aa;Aj;Am;CALL ·Fn213(SB);Bl;Ba;Cv;Gz;Aid;AtS;Aam;Ah9;MOVQ	DX, R13;MOVL	48(SP), R15;Sa;Aii;as:;MOVL	BX, 64(R13);Bm;JNE	au;Jd;Zr;Ot;Wl;Vt;MOVL	100(SP), R12;Afu;Wf;at:;INCL	R8;Acl;En;Ln;Dk;au:;Jd;Ln;Da;av:;Ab;Ln;Da

TEXT ·Fn352(SB), $0-20
Ai;Ah;Ak;As;Bz;Akp;JGT	a0;Dh;Du;Akp;Fl;CMPL	CX, $5;Vb;MOVQ	·_consts+248(SB), BX;Aqy;Bv;MOVL	(CX)(DX*1), AX;Av;Ac;a0:;CMPL	BX, $2;Db;CMPL	CX, $5;Vb;MOVQ	·_consts+264(SB), BX;Aqy;Bv;MOVL	(CX)(DX*1), AX;Av;Ac;a1:;CMPL	BX, $3;Ed;CMPL	CX, $5;Vb;MOVQ	·_consts+256(SB), BX;LEAL	(BX)(CX*4), BX;Dv;MOVL	(BX)(DX*1), CX;a2:;Fc;Av;Ac;a3:;CMPL	BX, $4;Em;a4:;Bc;Av;Ac;a5:;AhI;Av;Ac

TEXT ·Fn355(SB), $0-12
Ai;Ah;MOVL	$22107280, AX;Fn;Ac

TEXT ·Fn357(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn359(SB), $0-12
Ai;Ah;Bc;Fn;Ac

TEXT ·Fn360(SB), $0-12
Ai;Ah;Ak;Ac

TEXT ·Fn361(SB), $0-20
Ai;Ah;Ak;As;Bc;Av;Ac

TEXT ·Fn362(SB), $0-20
Ai;Ah;Ak;As;Bo;Ac

TEXT ·Fn364(SB), $88-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xd;Nv;Ja;Bp;a1:;Bu;Cy;At;Bt;Au;Ab;Ej;Ce;Ad;Gj;Es;a2:;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;Ad;Hb;Gj;Es;Bx;Ab;a3:;MOVL	(DI)(R8*1), CX;Bw;Fl;Ar;Cg;a4:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Es;Hs;Gj;a5:;Bw;Ez;AhL;Ayg;CMPL	R11, $2;Xx;a6:;Ko;Di;Bh;Bf;Cf;Dt;JLS	at;Ca;Dg;Mm;Ep;Ho;Gw;Bs;Sr;a7:;CMPL	R10, $60;Fx;Nv;Ja;MOVL	$-4, CX;JMP	ao;a8:;Ap3;En;Nv;Ja;MOVL	$-3, CX;Dm;a9:;Bf;Bc;Av;Ac;aa:;Gj;Es;Ec;Hm;Gv;Ad;ab:;Zw;Bh;Cc;AcC;Rz;Aw;Aa;Ag;Ae;Af;Tn;Ad;Hb;Gj;Es;Bx;Ab;ac:;Ba3;Aj5;Aka;AlE;Ac0;Ut;En;Ko;Di;Bh;Bf;Cf;Dt;AcF;Ca;Dg;Mm;Ep;Ho;Gw;Vg;Bu;Ar;At;Bt;Au;Ab;Ay;Dn;Aie;Uy;Kr;Gp;ad:;Bu;Iy;Ar;At;Bt;Au;Ab;Ay;Dn;ae:;Dj;Cd;JGE	af;AdT;Aa;Ag;Ae;Af;AfI;Cb;Ab;af:;Hl;Ac7;AkP;AgK;JCS	ag;Cz;Pq;AaQ;Pq;Gf;LEAL	8(R8), R9;Si;Cp;Tc;Kj;Nk;Gc;JLS	ak;Nj;Cr;AbW;Qq;Fg;Rc;Ol;Fw;ag:;Jb;ArW;MOVW	$3, (SI)(R8*1);Ag5;Hg;Cp;Abi;Eq;Ii;Fe;Pw;Ih;Cr;Pe;Kh;Qt;Act;Ss;Dc;Gx;At;Ct;Au;Co;Av;Ac;ah:;Ev;Aq;Ap;ai:;Ao;aj:;Ek;Aq;Ap;ak:;Ao;al:;Ek;Aw;Aq;Ap;am:;Ao;an:;Gj;Es;Ec;Hm;Gv;Ad;ao:;Ox;Bh;Cc;JGE	ap;Rz;Aw;Aa;Ag;Ae;Af;Is;Ad;Hb;Gj;Es;Bx;Ab;ap:;Ba4;Aj5;Aka;AlE;Ac0;Ut;En;Ko;Di;Bh;Bf;Cf;Dt;Yg;Ca;Dg;Mm;Ep;Ho;Gw;Su;Bu;Ar;At;Bt;Au;Ab;Ay;Dn;Lj;Uy;Abb;Gp;aq:;Ek;Aw;Aq;Ap;ar:;Ao;as:;Ek;Aw;Aq;Ap;at:;Ao;Cx

TEXT ·Fn365(SB), $80-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xc;Amb;Bw;Db;Ar;Bp;a1:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Hs;Hk;a2:;Bw;De;Nv;Lq;JMP	av;a3:;AhM;AgL;Ef;Ar;Dr;a4:;Nv;Ko;Di;Bh;Bf;Cf;Dt;JLS	at;Ca;Dg;Mm;Ep;Ho;Gw;JNE	as;Lq;Bu;Ar;At;Bt;Au;Ab;Ay;Ha;Ib;Gu;Aqf;Im;Ael;Dq;Ad;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Yg;Ih;Cr;Pe;Kh;Hv;Gc;Su;Dc;At;Ct;Au;Ab;Fv;Ad;Abe;Lr;Aw9;Lt;Ah0;Cz;Fm;Fo;Da;a5:;Alt;Al;Jy;Hs;Aa;Aj;Am;Kp;Bl;Ba;Aoe;Gz;Bm;SETNE	SIB;Yz;Bi;Ad;Aai;Lt;a6:;He;St;Er;a7:;Ar;Oe;Dr;a8:;Ar;Oe;a9:;Bf;Fc;Av;Ac;aa:;As5;Ht;ADDL	$-41, R8;Xs;JGT	ab;Fj;ADDL	$-41, R9;Nt;Cz;JGT	ag;Dx;ab:;CMPL	R8, $3;Le;ac:;Ar;Dl;Dr;ad:;CMPL	R8, $4;Pq;CMPL	R8, $5;Io;Oq;Acf;Ff;Gn;Gk;Kg;AgO;Pw;Jo;Fd;Afy;AfJ;Aav;Uw;Ss;Bu;Ar;At;Bt;Au;Ee;MOVQ	32(SI), SI;Ha;Ata;ADDL	$-48, SI;CMPL	SI, $10;Ao3;AlD;Av;Ac;ae:;Fj;af:;CMPL	CX, $58;Mb;Ar;Dl;Dr;ag:;Cy;Dl;Dr;ah:;Ev;Ey;Aq;Ap;ai:;Ao;aj:;Ad;Qr;Js;Lt;ak:;Gn;Sf;JGE	al;Ajt;Ey;Aa;Ag;Ae;Af;Ajl;Ad;Lt;AdM;Ab;al:;Oq;LEAQ	(CX)(R8*1), R9;Aak;Gn;Gk;Kg;CMPQ	DI, R9;AcG;Jo;AaB;AvT;Awl;Aav;CMPQ	R10, DI;Yl;Bu;Ar;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;AcI;Ar;Sq;am:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;an:;Bw;Aba;Ad;Js;Qr;Lt;Er;ao:;Ek;Ey;Aq;Ap;ap:;Ao;aq:;Ev;Aw;Aq;Ap;ar:;Ao;as:;Ek;Aw;Aq;Ap;at:;Ao;au:;Ad;Jk;Hm;Ki;Hk;av:;Bh;Cc;JGE	aw;AfU;Aw;Aa;Ag;Ae;Af;Ad;Hl;Hk;Jk;Bx;Ab;aw:;Ko;Di;Bh;Bf;Cf;Dt;JLS	b0;Ca;Dg;Mm;Ep;Ho;Gw;JNE	az;Bu;Cy;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;JNE	ax;Ar;JMP	ay;ax:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;ay:;Bw;JNE	au;Ad;Hm;Ki;Hk;Ci;az:;Ek;Aw;Aq;Ap;b0:;Ao;Cx

TEXT ·Fn366(SB), $0-12
Ai;Ah;MOVL	$23511332, AX;Fn;Ac

TEXT ·Fn369(SB), $0-12
Ai;Ah;Bc;Fn;Ac

TEXT ·Fn37(SB), $96-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Yt;Amm;Dd;Bs;Adt;Yr;Wn;Sg;MOVL	$12, R11;Cg;a1:;Yq;Qb;Cz;Du;Sw;Ck;An4;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a2:;Dh;De;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a3:;Al;Ac;a4:;ADDL	$28, R11;a5:;Ne;Ob;Az;Bk;Yb;Aat;Bg;Aa;Ag;Ae;Af;Ad;Ph;Ln;Hr;Gr;Na;Be;Ab;a6:;MOVL	(SI)(R9*1), R12;AbF;Sv;LEAL	4(R13), R13;Eh;AzE;Pm;Dq;MOVQ	R13, 72(SP);LEAL	-8(R15), R8;By;Mn;Fz;Fa;Hc;Az;Al;SUBL	SI, R15;Ig;Dl;Hd;Gt;Me;Aae;Aa;Aj;Am;Bb;Et;Ab;Ay;It;Hh;LEAL	(R8)(DX*1), R9;LEAL	8(R9), R9;Ck;Ty;AfH;AyQ;MOVQ	$0, (SI)(R9*1);Ad;Ln;Hr;Na;AuD;Awz;Gr;a7:;Sv;LEAL	-8(R13), R13;Eh;AzE;Pm;Im;MOVQ	R13, 72(SP);LEAL	-8(R15), R8;By;Mn;Fz;Fa;Hc;Az;Al;SUBL	SI, R15;Ig;Dl;Hd;Gt;Me;Aae;Aa;Aj;Am;Bb;Et;Ab;Ay;It;Hh;LEAL	(R8)(DX*1), DX;AcL;Cw;Gu;AbZ;MOVL	$0, (SI)(R10*1);Ai4;Ad;Gr;AiP;Af4;Ln;Hr;a8:;Re;AzF;Aco;Ye;Cm

TEXT ·Fn370(SB), $0-12
Ai;Ah;Ak;Ac

TEXT ·Fn371(SB), $0-20
Ai;Ah;Ak;As;Bc;Av;Ac

TEXT ·Fn372(SB), $0-20
Ai;Ah;Ak;As;Bo;Ac

TEXT ·Fn374(SB), $88-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xd;Nv;Ja;Bp;a1:;Bu;Cy;At;Bt;Au;Ab;Ej;Ce;Ad;Gj;Es;a2:;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;Ad;Hb;Gj;Es;Bx;Ab;a3:;MOVL	(DI)(R8*1), CX;Bw;Fl;Ar;Cg;a4:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Es;Hs;Gj;a5:;Bw;Ez;AhL;Ayg;CMPL	R11, $2;Xx;a6:;Ko;Di;Bh;Bf;Cf;Dt;JLS	at;Ca;Dg;Mm;Ep;Ho;Gw;Bs;Sr;a7:;CMPL	R10, $60;Fx;Nv;Ja;MOVL	$-4, CX;JMP	ao;a8:;Ap3;En;Nv;Ja;MOVL	$-3, CX;Dm;a9:;Bf;Bc;Av;Ac;aa:;Gj;Es;Ec;Hm;Gv;Ad;ab:;Zw;Bh;Cc;AcC;Rz;Aw;Aa;Ag;Ae;Af;Tn;Ad;Hb;Gj;Es;Bx;Ab;ac:;Ba3;Aj5;Aka;AlE;Ac0;Ut;En;Ko;Di;Bh;Bf;Cf;Dt;AcF;Ca;Dg;Mm;Ep;Ho;Gw;Vg;Bu;Ar;At;Bt;Au;Ab;Ay;Dn;Aie;Uy;Kr;Gp;ad:;Bu;Iy;Ar;At;Bt;Au;Ab;Ay;Dn;ae:;Dj;Cd;JGE	af;AdT;Aa;Ag;Ae;Af;AfI;Cb;Ab;af:;Hl;Ac7;AkP;AgK;JCS	ag;Cz;Pq;AaQ;Pq;Gf;LEAL	8(R8), R9;Si;Cp;Tc;Kj;Nk;Gc;JLS	ak;Nj;Cr;AbW;Qq;Fg;Rc;Ol;Fw;ag:;Jb;ArW;MOVW	$3, (SI)(R8*1);Ag5;Hg;Cp;Abi;Eq;Ii;Fe;Pw;Ih;Cr;Pe;Kh;Qt;Act;Ss;Dc;Gx;At;Ct;Au;Co;Av;Ac;ah:;Ev;Aq;Ap;ai:;Ao;aj:;Ek;Aq;Ap;ak:;Ao;al:;Ek;Aw;Aq;Ap;am:;Ao;an:;Gj;Es;Ec;Hm;Gv;Ad;ao:;Ox;Bh;Cc;JGE	ap;Rz;Aw;Aa;Ag;Ae;Af;Is;Ad;Hb;Gj;Es;Bx;Ab;ap:;Ba4;Aj5;Aka;AlE;Ac0;Ut;En;Ko;Di;Bh;Bf;Cf;Dt;Yg;Ca;Dg;Mm;Ep;Ho;Gw;Su;Bu;Ar;At;Bt;Au;Ab;Ay;Dn;Lj;Uy;Abb;Gp;aq:;Ek;Aw;Aq;Ap;ar:;Ao;as:;Ek;Aw;Aq;Ap;at:;Ao;Cx

TEXT ·Fn375(SB), $80-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xc;Amb;Bw;Db;Ar;Bp;a1:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Hs;Hk;a2:;Bw;De;Nv;Lq;JMP	av;a3:;AhM;AgL;Ef;Ar;Dr;a4:;Nv;Ko;Di;Bh;Bf;Cf;Dt;JLS	at;Ca;Dg;Mm;Ep;Ho;Gw;JNE	as;Lq;Bu;Ar;At;Bt;Au;Ab;Ay;Ha;Ib;Gu;Aqf;Im;Ael;Dq;Ad;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Yg;Ih;Cr;Pe;Kh;Hv;Gc;Su;Dc;At;Ct;Au;Ab;Fv;Ad;Abe;Lr;Aw9;Lt;Ah0;Cz;Fm;Fo;Da;a5:;Alt;Al;Jy;Hs;Aa;Aj;Am;Kp;Bl;Ba;Aoe;Gz;Bm;SETNE	SIB;Yz;Bi;Ad;Aai;Lt;a6:;He;St;Er;a7:;Ar;Oe;Dr;a8:;Ar;Oe;a9:;Bf;Fc;Av;Ac;aa:;As5;Ht;ADDL	$-41, R8;Xs;JGT	ab;Fj;ADDL	$-41, R9;Nt;Cz;JGT	ag;Dx;ab:;CMPL	R8, $3;Le;ac:;Ar;Dl;Dr;ad:;CMPL	R8, $4;Pq;CMPL	R8, $5;Io;Oq;Acf;Ff;Gn;Gk;Kg;AgO;Pw;Jo;Fd;Afy;AfJ;Aav;Uw;Ss;Bu;Ar;At;Bt;Au;Ee;MOVQ	32(SI), SI;Ha;Ata;ADDL	$-48, SI;CMPL	SI, $10;Ao3;AlD;Av;Ac;ae:;Fj;af:;CMPL	CX, $58;Mb;Ar;Dl;Dr;ag:;Cy;Dl;Dr;ah:;Ev;Ey;Aq;Ap;ai:;Ao;aj:;Ad;Qr;Js;Lt;ak:;Gn;Sf;JGE	al;Ajt;Ey;Aa;Ag;Ae;Af;Ajl;Ad;Lt;AdM;Ab;al:;Oq;LEAQ	(CX)(R8*1), R9;Aak;Gn;Gk;Kg;CMPQ	DI, R9;AcG;Jo;AaB;AvT;Awl;Aav;CMPQ	R10, DI;Yl;Bu;Ar;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;AcI;Ar;Sq;am:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;an:;Bw;Aba;Ad;Js;Qr;Lt;Er;ao:;Ek;Ey;Aq;Ap;ap:;Ao;aq:;Ev;Aw;Aq;Ap;ar:;Ao;as:;Ek;Aw;Aq;Ap;at:;Ao;au:;Ad;Jk;Hm;Ki;Hk;av:;Bh;Cc;JGE	aw;AfU;Aw;Aa;Ag;Ae;Af;Ad;Hl;Hk;Jk;Bx;Ab;aw:;Ko;Di;Bh;Bf;Cf;Dt;JLS	b0;Ca;Dg;Mm;Ep;Ho;Gw;JNE	az;Bu;Cy;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;JNE	ax;Ar;JMP	ay;ax:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;ay:;Bw;JNE	au;Ad;Hm;Ki;Hk;Ci;az:;Ek;Aw;Aq;Ap;b0:;Ao;Cx

TEXT ·Fn376(SB), $0-12
Ai;Ah;MOVL	$24888804, AX;Fn;Ac

TEXT ·Fn377(SB), $88-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;ArJ;Adt;Yr;Wn;Arn;Mi;Alj;Nf;Bp;a1:;Bu;Ad;Ar;At;Bt;Au;Ab;Ej;Ce;Ad;Ln;Hr;Mz;Mf;Cy;a2:;Ox;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;Is;Ad;Hb;Ln;Hr;Mz;Mf;Bx;Ab;a3:;No;Di;Bh;Bf;Cf;Dt;Rh;Ca;Dg;AvI;Ep;AdV;Xu;Io;Dc;At;Ct;Au;Is;Aga;Ee;Ky;Mq;Bw;Fl;Hr;MOVW	$0, (DI)(R9*1);Mz;Ags;Di;Ma;AwM;Awi;AgQ;Pv;Awf;Dg;MOVQ	(DI)(R8*1), R11;Awk;Qt;Acs;Hz;MOVL	AX, 48(SP);Dc;Jr;Ad;At;Ct;Au;Ab;Mp;Ir;Eb;Fk;Ay;Aie;Xl;Cp;LEAQ	-1(CX), R8;Eq;Ii;Fe;Nu;Ih;Cr;Pe;Kh;Fg;Act;Bs;Er;a4:;Aee;Em;Jr;Fo;Ug;Dw;a5:;Ad;Yr;MOVW	$0, (DI)(R9*1);AcN;Ko;Di;Ma;AwM;Awi;AgQ;Pt;Awf;Dg;MOVQ	(DI)(R8*1), AX;Awk;AdU;Acr;Fx;Dc;Jr;At;Ct;Au;Bq;Qm;Cu;Js;a6:;Vm;a7:;Ea;MOVL	DX, AX;Av;Ac;a8:;Ey;Aq;Ap;a9:;Ao;aa:;Ev;Aq;Ap;ab:;Ao;ac:;Nn;Aq;Ap;ad:;Ao;ae:;Od;Aw;Aq;Ap;af:;Ao;Cx

TEXT ·Fn378(SB), $80-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Abh;Ea;MOVL	$56, BX;Aa;Aj;Nq;Bl;Bq;Hj;Bm;Bs;Auc;Qo;AfX;Kn;Cj;a1:;Bc;a2:;Zt;Ks;Aov;Iw;Hw;Cu;Ec;Aa;Aj;Am;Bb;CALL Fn379(SB);Vw;Fn;Ac;a3:;LEAL	(SI)(AX*1), R8;By;Ask;Jf;a4:;Dj;Cd;Jv;Adz;Cu;Aa;Ag;Ae;Af;Bq;AbY;Zh;Cb;Aic;a5:;CMPL	SI, $56;Ed;Bp

TEXT ·Fn38(SB), $0-12
Ai;Ah;MOVL	$2268400, AX;Fn;Ac

TEXT ·Fn380(SB), $64-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;ArJ;Zd;Dd;Bs;Ads;LEAL	-8(R9), R8;By;MOVQ	(R8)(SI*1), DI;Fz;Fa;Hc;Az;Al;SUBL	SI, R9;Ig;Dl;Hd;Gt;Me;Kd;Aa;Aj;Am;Bb;Et;Ab;Ay;Ad;ArM;Ga;AhF;It;Ai4;Ajy;a1:;Oo;Qa;Cz;Du;Sw;Ck;An4;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a2:;Dh;De;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a3:;Al;Ac

TEXT ·Fn382(SB), $56-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Eu;Df;Eo;Ge;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Az;Al;Aa;Aj;Am;Bb;CALL Fn379(SB);Ac

TEXT ·Fn384(SB), $80-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;Vq;CMPL	R9, $33;De;Kf;ANDL	$-33, R9;ADDL	$-65, R9;CMPL	R9, $26;Mu;Ap3;Bs;LEAL	-48(R10), R9;CMPL	R9, $9;Yd;a1:;Xc;Fo;Dk;a2:;Hm;Bx;Co;Cj;a3:;Ar0;MOVL	$33, (DI)(R8*1);ArZ;Axd;Nr;AoT;All;No;Di;Bh;Bf;Cf;Dt;Yf;Ca;Dg;AbV;Ep;Fg;Pn;Fm;Bu;Dy;Ar;At;Bt;Au;Ee;MOVQ	168(SI), DI;Co;a4:;MOVQ	DI, 168(SI);Av;Ac;a5:;Fr;Aq;Ap;a6:;Ao;a7:;An;Ad;AdO;Hm;Aab;Uf;Kf;a8:;Auy;Bh;Cc;JGE	a9;Mh;AfU;Aw;Aa;Ag;Ae;Af;An;MOVL	48(SP), DX;Ad;Hl;Hk;Kb;Bx;Ab;a9:;Ar1;AuE;LEAL	42(BX), R9;MOVWLZX	(DI)(R9*1), R10;Re;MOVW	R10, (DI)(R9*1);Alm;Ko;Di;Bh;Bf;Cf;Dt;Rh;Ca;Dg;AnW;Aok;Aav;Uw;Io;Mo;Dy;Ar;Cq;At;Lz;Au;Ab;Ay;Ha;Ib;Ht;Apx;Apg;Ty;AmD;Je;Aqe;AaY;An;Ad;AdO;Hm;Aab;Uf;Kf;Dk;aa:;Aqh;Ji;An;Ad;AdO;Hm;Aab;Uf;Kf;Dk;ab:;Aq2;AaQ;Xz;MOVWLZX	R11, DI;Cl;SETEQ	DIB;Jx;Hz;Bx;Qh;Awy;Cj;ac:;CMPL	R9, $33;Ol;Bx;Qh;Awy;Cj;ad:;An;Ad;Hm;Uf;Ci;ae:;Ev;Ey;Aq;Ap;af:;Ao;Cx

TEXT ·Fn385(SB), $56-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Eu;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;AlY;Ht;Apx;Apg;Aqe;Pp;Aqh;De;Aq2;AaQ;Pp;LEAL	-35(R9), R8;CMPL	R8, $29;Yd;Ai1;Oy;Ug;Op;Ad0;TESTL	$897587707, R10;Bs;Ft;Ci;a1:;Ft;a2:;CMPL	R9, $126;De;CMPL	R9, $95;Fl;a3:;Ar0;AnA;ArZ;Axd;Nr;AoT;All;No;Di;Bh;Bf;Cf;Dt;Yf;Ca;Dg;Ql;Lw;Fg;Pn;Fm;Bu;Dy;Ar;At;Bt;Au;Co;Av;Ac;a4:;Ip;Al;Aa;Aj;Am;CALL Fn406(SB);Bl;Av;Ac;a5:;Fr;Aq;Ap;a6:;Ao;Cx

TEXT ·Fn386(SB), $56-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Eu;Df;Eo;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;AlY;Ht;Apx;Apg;Aqe;Xy;Aqh;Em;Aq2;AaQ;Xy;LEAL	-33(R9), R8;CMPL	R8, $31;Yd;Ai1;Oy;Ug;Op;Ad0;TESTL	$-704614419, R10;Bs;Ft;Cg;a1:;Ft;a2:;LEAL	-91(R9), R8;CMPL	R8, $4;Ye;Ai1;Oy;Ug;Op;Ad0;TESTL	$21, R10;De;Ft;Cg;a3:;Ft;a4:;CMPL	R9, $126;Ez;a5:;Ar0;AnA;ArZ;Axd;Nr;AoT;All;No;Di;Bh;Bf;Cf;Dt;On;Ca;Dg;Ql;Lw;Fg;Pn;Hq;Bu;Dy;Ar;At;Bt;Au;Co;Av;Ac;a6:;Ip;Al;Aa;Aj;Am;CALL Fn406(SB);Bl;Av;Ac;a7:;Fr;Aq;Ap;a8:;Ao;Cx

TEXT ·Fn388(SB), $96-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Tj;LEAL	-32(R10), R11;AgE;SETEQ	R12B;AsE;CMPL	R11, $1114080;Ao1;AeD;AjN;El;Fk;CMPL	R10, $34;Fk;CMPL	R10, $92;Fk;AoF;Ne;Anj;Ald;Aaa;Bbu;Se;Bs;AiC;Ci;a1:;Ip;Al;Aa;Aj;Am;CALL ·Fn405(SB);Bl;Ba;Cv;Gz;Ln;BbD;Bm;Du;Gf;LEAL	38(R8), R10;AoU;Ahi;BbE;Ak7;AoU;Gg;AcN;Si;Cp;Gn;Ry;Ajk;Kq;Sp;Ajj;Cr;AdE;AfK;AdU;Acr;Mb;Adk;AdF;Bi;Cq;At;Ct;Au;Bq;Do;Nz;Jj;Gf;Ht;Apo;AfC;Am4;AtN;CMPL	DI, $45;MOVL	$9, DI;MOVL	$8, R8;CMOVLEQ	R8, DI;Cg;a2:;AfH;Azf;Bi;An;Vz;Ad;AiP;At2;Hn;AbN;Dl;Bd;Wx;a3:;LEAL	44(BX), R15;AzQ;Arg;Bbi;Ahm;Up;Ff;Bh;Bf;Cf;Gm;Rh;Ca;Fd;Afz;Aan;AwV;CMPQ	R13, R8;Io;Anq;Mi;Mo;Dy;Ar;Cq;At;Lz;Au;Ab;Ay;Hb;Ib;AcK;Dn;AkB;SETEQ	R10B;AcW;Aqg;Ao2;Yy;ORL	R9, R10;Dp;Kr;a4:;Jb;Aeu;Qb;Ak6;Tw;Rs;LEAL	12(R8), R10;AaI;Cp;Alr;Ue;AfF;Gw;On;AfE;Cr;AvV;Awn;Qt;Acs;Hq;Ro;Dc;Iy;At;Ct;Au;Bq;Do;Nz;Jj;Gf;By;AfC;Ait;Bd;a5:;AiW;AaF;MOVW	DI, (SI)(DX*1);Cu;At2;Uf;Gr;a6:;Bf;CMPL	R10, $92;Ab6;Gd;CMPL	R10, $34;Ab6;Tg;ANDL	CX, AX;ANDL	R12, AX;Bn;Ac;a7:;Nn;Aq;Ap;a8:;Ao;a9:;Nm;aa:;Dj;Cd;JGE	ab;Aat;Ads;Aa;Ag;Ae;Af;Ph;Hb;Oq;Cb;Ab;ab:;CMPL	R8, $34;Ef;CMPL	R8, $92;Ef;Hr;Tw;Ln;BbH;Re;Axb;Mz;AaI;Cp;Als;Af0;Aoi;AaT;Pv;Aog;Cr;An3;Awo;Fg;Aem;Hz;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Hb;Ib;AcK;Ty;AkB;SETEQ	R11B;AeD;Aqg;Ao2;Yy;ORL	R9, R11;Ei;En;Nm;Cj;ac:;Od;Aq;Ap;ad:;Ao;ae:;Jd;Gl;Aq;Ap;af:;Ao;ag:;Ey;Aq;Ap;ah:;Ao;Cx

TEXT ·Fn389(SB), $96-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Tj;LEAL	-32(R10), R11;CMPL	R10, $39;SETNE	R12B;AsE;AgE;SETEQ	R13B;MOVBLZX	R13B, R13;CMPL	R11, $1114080;Ao1;AeD;ORL	R13, R11;ANDL	R11, R12;El;Lb;AoF;Ank;Ald;Aaa;Bbu;Se;Fh;Ip;Al;Aa;Aj;Am;CALL ·Fn405(SB);Bl;Ba;Cv;Gz;Ln;BbD;Bm;Bs;Gf;LEAL	38(R8), R10;AoU;Ahi;BbE;Ak7;AoU;Gg;AcN;Si;Cp;Gn;Ry;Ajk;Kq;Sp;Ajj;Cr;AdE;AfK;AdU;Acr;Mb;Adk;AdF;Bi;Cq;At;Ct;Au;Bq;Do;Nz;Jj;Gf;Ht;Apo;AfC;Am4;AtN;CMPL	DI, $45;MOVL	$9, DI;MOVL	$8, R8;CMOVLEQ	R8, DI;Dk;a1:;AfH;Azf;Bi;An;Ad;AiP;Aif;Hn;AbN;Dl;Bd;Wx;a2:;LEAL	44(BX), R15;AzQ;Arg;Bbi;Ahm;Up;Ff;Bh;Bf;Cf;Gm;Rh;Ca;Fd;Afz;Lv;Ho;AgP;Io;Anq;Mi;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Hb;Ib;Dn;CMPL	R8, $39;Dq;AcK;AkB;SETEQ	R10B;AcW;Aqg;Ao2;Yy;ORL	R10, R9;Dd;Dq;Cj;a3:;Kk;a4:;Dj;Cd;Jv;Ads;Aat;Aa;Ag;Ae;Af;Ph;Hb;Oq;Cb;Ab;a5:;Hr;Tw;Ln;BbH;Re;Axb;Mz;AaI;Cp;Als;Af0;Aoi;AaT;Pv;Aog;Cr;An3;Awo;Fg;Aem;Hz;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Hb;Ib;Gu;CMPL	R8, $39;Fk;LEAL	-32(R8), R10;AkB;SETEQ	R11B;AeD;CMPL	R10, $1114080;Ao0;AcW;ORL	R11, R10;Dp;Ed;Kk;Dw;a6:;Kk;a7:;Jb;Aeu;Qb;Ak6;Tw;Rs;LEAL	12(R8), R10;AaI;Cp;Alr;Ue;AfF;Gw;Nu;AfE;Cr;AvV;Awn;Qt;Acs;Kr;Ro;Dc;Iy;At;Ct;Au;Bq;Do;Nz;Jj;Gf;By;AfC;Ait;Bd;a8:;AiW;AaF;MOVW	DI, (SI)(DX*1);Cu;Aif;Uf;a9:;Bf;MOVL	R12, AX;Bn;Ac;aa:;Nn;Aq;Ap;ab:;Ao;ac:;Od;Aq;Ap;ad:;Ao;ae:;Jd;Aw;Aq;Ap;af:;Ao;ag:;Ey;Aq;Ap;ah:;Ao;Cx

TEXT ·Fn390(SB), $88-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;Xd;Ar1;Ja;Alc;Ne;Aew;Adn;Bp;a1:;Bu;Dy;Ar;At;Bt;Au;Ab;Ej;Ce;An;Ad;Gj;Es;Gr;Lk;a2:;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;An;Ad;Hb;Gj;Es;Gr;Lk;Bx;Ab;a3:;As9;Ayf;CMPL	R13, $1048576;Ju;Aye;CMPL	R13, $254;Ju;Ayd;CMPL	R13, $7935;Ju;LEAL	-160(R12), R13;CMPL	R13, $55136;Ju;CMPL	R12, $133;Ef;LEAL	-33(R12), R13;CMPL	R13, $93;JHI	a7;a4:;AbG;ADDL	$-91, R12;Dq;AgF;Fm;AbI;Da;a5:;AgG;Dq;AbI;ADDL	$-123, R13;Dq;Aej;Fk;CMPL	R13, $2;Dq;CMPL	R12, $44;Dq;a6:;AuR;Bbp;Uz;Bbl;Akc;Di;Bh;Bf;Cf;Dt;Nu;Ca;Dg;AvI;Ep;Ho;Xu;Bs;Er;a7:;Ahh;AlY;ArP;MOVL	R8, (DI)(R9*1);Aro;No;Di;Bh;Bf;Cf;Dt;Pt;Ca;Dg;AbV;Ep;Hv;Fe;Fx;Ja;Bu;Dy;At;Bt;Au;Bq;Do;Jn;Rs;Acd;MOVW	$105, (SI)(R8*1);Hh;Qa;Kx;Ck;Tw;AfT;Ac;a8:;Fr;Aw;Aq;Ap;a9:;Ao;aa:;Od;Aw;Aq;Ap;ab:;Ao;Cx

TEXT ·Fn391(SB), $88-16
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;Xd;Ar1;Ja;Alc;Ne;Aew;Adn;Bp;a1:;Bu;Dy;Ar;At;Bt;Au;Ab;Ej;Ce;An;Ad;Gj;Es;Gr;Lk;a2:;Bh;Cc;Jh;Rz;Aw;Aa;Ag;Ae;Af;An;Ad;Hb;Gj;Es;Gr;Lk;Bx;Ab;a3:;As9;Ayf;CMPL	R13, $1048576;Ju;Aye;CMPL	R13, $254;Ju;Ayd;CMPL	R13, $7935;Ju;LEAL	-160(R12), R13;CMPL	R13, $55136;Ju;CMPL	R12, $133;Ef;LEAL	-33(R12), R13;CMPL	R13, $93;JHI	a7;a4:;AbG;ADDL	$-91, R12;Dq;AgF;Fm;AbI;Da;a5:;AgG;Dq;AbI;ADDL	$-123, R13;Dq;Aej;Fk;CMPL	R13, $2;Dq;CMPL	R12, $44;Dq;a6:;AuR;Bbp;Uz;Bbl;Akc;Di;Bh;Bf;Cf;Dt;Nu;Ca;Dg;AvI;Ep;Ho;Xu;Bs;Er;a7:;Ahh;AlY;ArP;MOVL	R8, (DI)(R9*1);Aro;No;Di;Bh;Bf;Cf;Dt;Pt;Ca;Dg;AbV;Ep;Hv;Fe;Fx;Ja;Bu;Dy;At;Bt;Au;Bq;Do;Jn;Rs;Acd;MOVW	$109, (SI)(R8*1);Hh;Qa;Kx;Ck;Tw;AfT;Ac;a8:;Fr;Aw;Aq;Ap;a9:;Ao;aa:;Od;Aw;Aq;Ap;ab:;Ao;Cx

TEXT ·Fn393(SB), $72-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Ac6;CMPL	R10, $42;Bs;Ar;AoO;Dk;a1:;Aev;MOVL	$42, (R8)(R10*1);Alc;BbC;Je;Bbk;Ahm;Up;Ff;Bh;Bf;Cf;Gm;Rg;Ca;Fd;Ai7;Lv;Ho;Gw;Ji;AwT;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Ha;Jj;LEAL	-65536(DI), R8;Gu;CMPL	R8, $1048576;Ns;LEAL	-65280(DI), R8;CMPL	R8, $254;Ns;LEAL	-57344(DI), R8;CMPL	R8, $7935;Ns;LEAL	-160(DI), R8;CMPL	R8, $55136;Ns;CMPL	DI, $133;Du;LEAL	-33(DI), R8;CMPL	R8, $93;Aa3;Ar;Dk;a2:;Lp;ADDL	$-91, DI;De;Ur;Dq;Aef;Fl;a3:;Ar;Dk;a4:;Pc;ADDL	$-123, R8;Em;Akz;Dq;Xs;Ez;a5:;Ar;Dk;a6:;CMPL	DI, $44;Hq;Ar;Dk;a7:;Jb;Aeu;Qa;Ak5;Anw;Gg;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Pu;Ih;Cr;Pe;Kh;Hv;Gc;En;Mh;Dc;At;Ct;Au;Bq;Do;Qk;Un;Gf;By;MOVQ	168(CX), R9;Avo;Bbj;Lj;Jj;Ait;Cu;Cy;a8:;Kj;Fc;Bn;Ac;a9:;Ev;Aw;Aq;Ap;aa:;Ao;ab:;Ek;Aw;Aq;Ap;ac:;Ao;Cx

TEXT ·Fn394(SB), $72-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Ac6;CMPL	R10, $38;Bs;Ar;AoO;Dk;a1:;Aev;MOVL	$38, (R8)(R10*1);Alc;BbC;Je;Bbk;Ahm;Up;Ff;Bh;Bf;Cf;Gm;Rg;Ca;Fd;Ai7;Lv;Ho;Gw;Ji;AwT;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Ha;Jj;LEAL	-65536(DI), R8;Gu;CMPL	R8, $1048576;Ns;LEAL	-65280(DI), R8;CMPL	R8, $254;Ns;LEAL	-57344(DI), R8;CMPL	R8, $7935;Ns;LEAL	-160(DI), R8;CMPL	R8, $55136;Ns;CMPL	DI, $133;Du;LEAL	-33(DI), R8;CMPL	R8, $93;Aa3;Ar;Dk;a2:;Lp;ADDL	$-91, DI;De;Ur;Dq;Aef;Fl;a3:;Ar;Dk;a4:;Pc;ADDL	$-123, R8;Em;Akz;Dq;Xs;Ez;a5:;Ar;Dk;a6:;CMPL	DI, $44;Hq;Ar;Dk;a7:;Jb;Aeu;Qa;Ak5;Anw;Gg;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Pu;Ih;Cr;Pe;Kh;Hv;Gc;En;Mh;Dc;At;Ct;Au;Bq;Do;Qk;Un;Gf;By;MOVQ	168(CX), R9;Avo;Bbj;Lj;Jj;Ait;Cu;Cy;a8:;Kj;Fc;Bn;Ac;a9:;Ev;Aw;Aq;Ap;aa:;Ao;ab:;Ek;Aw;Aq;Ap;ac:;Ao;Cx

TEXT ·Fn395(SB), $80-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Fp;Tj;CMPL	R10, $33;Fm;Aev;MOVL	$33, (R8)(R10*1);Ald;MOVWLZX	(R11)(R8*1), R12;Uz;MOVW	R12, (R8)(R11*1);Ahn;Akd;Ff;Bh;Bf;Cf;Gm;JLS	at;Ca;Fd;Afz;Lv;Ho;AgP;JNE	as;AjA;Mi;Nf;AbF;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Hl;Ib;Gu;CMPL	R8, $13;Aa0;MOVLQSX	R8, CX;Op;Ad0;TESTL	$9729, R10;Ed;a1:;CMPL	R8, $60;Fh;Hh;MOVL	$60, (SI)(R8*1);Gr;MOVWLZX	(R10)(SI*1), R11;Je;MOVW	R11, (SI)(R10*1);Lk;Agv;Cp;Oj;Kj;Nk;Gc;Yg;Nj;Cr;MOVQ	(SI)(R9*1), R12;Qq;Fg;Aem;Su;Bu;Gg;Ar;At;Bt;Au;Ab;Rd;Ad;An;Aa;Aj;Am;CALL ·Fn386(SB);Bl;Ee;AfD;CMPL	AX, $1;JEQ	ai;Bc;In;a2:;CMPL	R8, $32;Fl;a3:;Jb;Aeu;Qa;Ak5;Anw;Gg;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Aa5;Ih;Cr;Pe;Kh;Hv;Gc;Rj;Mi;Dc;At;Ct;Au;Bq;Do;Iu;Axe;Gf;Ht;AfC;MOVW	DI, (SI)(R9*1);Dm;a4:;Asg;Al;Ad;An;Aa;Aj;Am;CALL ·Fn384(SB);Bl;Ba;Gh;Bm;Dq;Lg;Kl;Bi;Ad;An;Aa;Aj;Am;CALL ·Fn385(SB);Bl;Ba;Gh;CMPL	AX, $1;Dq;Bi;Gv;a5:;Bf;Bc;Bn;Ac;a6:;Ey;a7:;Dj;Cd;JGE	a8;Bi;Aa;Ag;Ae;Af;Ba;Cb;a8:;Lg;Kl;Bi;Ad;An;Aa;Aj;Am;CALL ·Fn385(SB);Bl;Ba;Cv;Gz;Aec;Lb;MOVBLZX	AL, R8;Cz;Ez;Gf;Ahi;Ze;Ak7;AbL;Gg;AcN;Si;Cp;Gn;Ry;Ajk;Kq;Vf;Ajj;Cr;AdE;AfK;AdU;Acr;Le;AdF;Bi;Cq;At;Ct;Au;Bq;Do;Jn;Er;a9:;MOVQ	DX, CX;aa:;Avl;LEAL	36(DX), BX;MOVWLZX	(SI)(BX*1), BX;AbE;MOVW	BX, (SI)(R8*1);AbE;MOVQ	DI, R10;ab:;AiW;AaF;MOVL	l2+16(FP), BX;MOVW	BX, (SI)(DX*1);LEAL	38(R8), DX;MOVWLZX	(DX)(SI*1), DX;LEAL	2(R8), BX;MOVW	DX, (SI)(BX*1);Aor;Co;Nm;ac:;MOVQ	BX, 168(SI);Bn;Ac;ad:;Ey;Aq;Ap;ae:;Ao;af:;Ev;Aw;Aq;Ap;ag:;Ao;ah:;Aw;Ud;ai:;Dj;Cd;JGE	aj;Jr;Aa;Ag;Ae;Af;Ee;Cb;aj:;Ks;MOVQ	DX, 168(SI);Jr;Ad;An;Aa;Aj;Am;CALL ·Fn386(SB);Bl;Ba;Gi;Aec;JEQ	al;MOVBLZX	AL, DI;Cl;Ss;AdH;Gj;Amd;CMPL	R8, $62;JEQ	ak;Bc;Aw;Ud;In;ak:;Hh;MOVL	$62, (DI)(R8*1);Ku;MOVWLZX	(R8)(DI*1), R9;Nr;AoT;Oq;No;Di;Bh;Kl;MOVQ	48(DX), SI;Dt;AcG;MOVQ	40(DX), SI;Dg;AvH;Aok;Fg;Uv;Yl;Mo;Bi;Gg;Ar;Cq;At;Lz;Au;Ab;Ay;Lr;Gf;Ahi;Ze;Ak7;AbL;Gg;AcN;Si;Cp;Gn;Gk;Kg;Kq;JLS	an;Jo;Cr;MOVQ	(SI)(DI*1), R9;Lw;Hv;Gc;AcI;Mi;Dc;At;Ct;Au;Bq;Do;Iu;Axe;Gf;Ht;AfC;MOVW	DI, (SI)(R9*1);Dm;al:;Bc;Aw;Ud;In;am:;Ev;Aw;Aq;Ap;an:;Ao;ao:;Aq;Ap;ap:;Ao;aq:;Od;Aq;Ap;ar:;Ao;as:;Jd;Aw;Aq;Ap;at:;Ao;Cx

TEXT ·Fn398(SB), $192-20
Ai;Ah;Ak;As;Bo;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Bd;Be;Ab;a0:;Ay;ArJ;LEAL	28(BX), R9;AhY;LEAL	1(R10), R11;LEAL	32(BX), R12;Azl;MOVL	(R8)(SI*1), R15;Acp;AaY;MOVL	R8, 124(SP);MOVL	R9, 120(SP);Aaa;MOVL	R12, 116(SP);ADDL	R13, R13;Ap6;CMOVLCS	R13, R11;CMPL	R11, $8;MOVL	$8, R13;ApP;AuX;LEAL	(R13)(R13*1), R11;MOVL	R11, 84(SP);Pm;Fk;Ei;Em;MOVL	R15, 76(SP);LEAL	-8(R15), R10;Cs;Bau;MOVQ	R10, 136(SP);AnM;Ia;SHLL	CX, DI;Aur;Fz;MOVQ	CX, 160(SP);MOVLQSX	R11, BX;ADDQ	CX, BX;Yq;SHRQ	$5, R10;MOVQ	R10, 152(SP);AnN;ADDQ	CX, R10;MOVQ	R10, 144(SP);ADDL	$4, R10;SUBL	DI, R15;AiO;CMPL	R8, BX;AlG;CMOVLCS	R12, R8;AaR;CMOVLHI	R8, DI;Abw;AgJ;CMOVLCS	R10, R8;CMPL	R8, $32768;So;ADDL	$65539, R8;SHRL	$16, R8;Xw;ADDL	$65539, DI;AjV;Sl;By;Ase;Asi;Br;Ta;Te;BSRQ	R8, R8;Aj7;NEGQ	R8;Aj0;Aay;By;AfS;Hs;Iq;Agi;Sj;Qy;Sc;Sh;Mr;Ec;Ia;Qw;Il;Ef;Bp;a1:;Sl;Br;Ta;Te;Sj;Qy;Sc;Cl;Du;Xw;Sh;Mr;Br;AfS;Ec;Iq;Agi;Pc;Ta;Te;Sj;Qy;Sc;Sh;Mr;Ec;Ia;Qw;CMPL	R12, DI;Ef;a2:;Az;Al;MOVQ	136(SP), CX;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;De;Wt;MOVQ	160(SP), R9;Jt;AwL;MOVQ	152(SP), R9;Tq;Mt;Acj;Dd;JEQ	at;MOVQ	SI, 168(SP);AiR;Ij;Nc;JMP	au;a3:;AjI;AsZ;Bc;Aa8;a4:;MOVLQSX	R15, DI;LEAQ	(DI)(R10*1), R8;Sr;a5:;Lh;Ea;Aae;Aa;Aj;Xq;Ab;Ay;Dn;Be;Bc;Aa8;a6:;Ne;Az;Al;LEAL	(R13)(R13*1), BX;Art;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Hq;Pj;Pz;Hf;Dk;a7:;Sx;Zp;Ck;SHLQ	$5, R9;ORQ	$4, R9;MOVQ	R9, (SI)(R8*1);Ag6;a8:;Aih;Tn;a9:;MOVL	116(SP), R9;Vx;MOVL	R12, (SI)(R9*1);MOVL	124(SP), R9;Tw;Ad;Ams;Ain;Aah;Id;Sa;Ab;An;Bd;aa:;AuO;LEAL	(R15)(R10*2), R8;By;MOVW	DI, (SI)(R8*1);Aep;Ag7;Zd;LEAL	1(R9), R10;LEAL	20(BX), R11;Azg;MOVL	(DI)(SI*1), BX;Aco;JCC	al;Auo;MOVL	R8, 120(SP);MOVL	R11, 116(SP);ADDL	R12, R12;CMPL	R10, R12;AuN;CMOVLCS	R12, R10;CMPL	R10, $8;MOVL	$8, R12;CMOVLHI	R10, R12;MOVL	R12, 104(SP);LEAL	(R12)(R12*1), R10;AuL;Dh;Acz;Dp;Pq;Aio;Aq7;Ck;Ai9;AwS;MOVLQSX	R9, R13;AwH;Nw;SHLL	CX, R15;MOVLQSX	R15, R13;MOVQ	R13, 160(SP);AnM;Apu;Ahc;Apa;MOVQ	R9, 152(SP);Ai2;ADDQ	R13, R9;MOVQ	R9, 144(SP);Agn;SUBL	R15, BX;MOVL	BX, 92(SP);AgD;MOVL	$-1, R11;CMOVLCS	R11, DI;AaM;Ans;CMOVLHI	DI, R15;CMPL	R11, R9;CMOVLCS	R9, R11;CMPL	R11, $32768;Nu;LEAL	65539(R11), DI;AjV;Sl;LEAL	65539(R15), R9;Agj;Sm;Br;Ta;Te;Ck;Tb;Tf;Sj;Qy;Sc;Sh;Mr;Br;Xa;Ec;Nw;Sd;BSRQ	R9, DI;Qy;Sc;Sh;Mr;Ec;Ia;Qw;AaM;Ya;Fs;ab:;LEAL	-1(R15), DI;Br;Ta;Te;Sj;Qy;Sc;Cl;Hz;Xa;Fs;ac:;LEAL	-1(R11), R9;Sh;Mr;Br;Xa;Ec;Nw;Sd;Ke;Ta;Te;Sj;Qy;Sc;Sh;Mr;Ec;Ia;Qw;Aqc;Ya;ad:;Az;Al;Aoz;MOVQ	128(SP), CX;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Vc;Wt;MOVQ	160(SP), R9;Jt;AwL;MOVQ	152(SP), R9;Ae7;Mt;Acj;Dd;JEQ	ao;MOVQ	SI, 176(SP);MOVL	R9, 100(SP);Ij;AmJ;Yj;ae:;Af8;AeL;Bc;Aa7;af:;AnL;Apu;Sq;ag:;Lh;Ea;Aa;Aj;Xq;Bq;Do;Hj;Jq;Bc;Aa7;ah:;MOVL	R9, 108(SP);MOVL	R13, 112(SP);Az;Al;LEAL	(R12)(R12*1), BX;Art;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Px;Af8;AeL;Bc;Fw;ai:;Abf;AmM;Dv;AjT;AjP;AfP;Xj;aj:;MOVL	112(SP), CX;Amp;ak:;MOVL	116(SP), R8;MOVL	104(SP), R11;AzW;MOVL	124(SP), R8;Afb;Amr;Id;Ow;An;Iw;Bi;Sa;al:;Aiw;LEAL	(BX)(R9*2), BX;Dv;MOVW	CX, (SI)(BX*1);Al;Ac;am:;Amr;Amk;Are;Aoo;Dy;Fj;Yi;an:;LEAL	-8(CX), DI;Br;MOVQ	128(SP), R9;ApB;Cs;Ad1;ORQ	R10, R9;MOVQ	R9, (SI)(DI*1);Bg;Be;Fc;Aa7;ao:;Lg;Kl;Bi;MOVL	92(SP), BX;MOVQ	144(SP), CX;An7;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Amr;Ae7;MOVL	104(SP), R12;MOVQ	160(SP), CX;Sq;ap:;Dj;Cd;JGE	aq;Ob;Bi;Aa;Ag;Ae;Af;Ba;MOVQ	176(SP), SI;Aoc;Abm;Ae7;Na;AmJ;Cb;aq:;Sv;Eh;Ahw;Vh;Eg;Vk;Je;AaS;JHI	ap;JMP	ao;ar:;Ams;AtO;AkQ;AmW;AiB;Aoo;Dr;as:;LEAL	-8(R8), DI;Br;An8;Akg;Ch;Ao6;Axg;BaJ;Wm;Bg;Ba;Aa8;at:;Lg;Kl;Bi;MOVL	96(SP), BX;MOVQ	144(SP), CX;AfB;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ams;MOVL	84(SP), R11;MOVL	52(SP), R13;Aoc;Sr;au:;Dj;Cd;JGE	av;Ado;Bi;Aa;Ag;Ae;Af;Ba;MOVQ	168(SP), SI;Aoc;AeY;Tq;Zl;Nc;Cb;av:;Sv;Eh;Ahw;Vh;Eg;Vk;Je;AaS;JHI	au;AcH

TEXT ·Fn399(SB), $0-20
Ai;Ah;Ak;Aq5;ApV;Va;Co;Cg;a0:;Aq3;ApX;Sn;Co;Cg;a1:;AqX;ApW;AaW;Co;Cg;a2:;ApT;Ed;Co;Cg;a3:;AkM;CMPL	CX, $94;Vb;Co;Cg;a4:;Aq6;ApU;AdX;Gd;a5:;Av;Ac

TEXT ·Fn4(SB), $8-8
Ai;Ah;Ni;ADDQ	·_consts(SB), AX;CMPL	(AX), $0;Ew;Akl;Cm;a0:;MOVL	$1, (AX);Ac;a1:;Cm

TEXT ·Fn40(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn400(SB), $0-20
Ai;Ah;Ak;Aq6;ApU;Ok;Aq5;ApV;Ok;Aq3;ApX;Ok;AqX;ApW;Ok;ApT;Ew;AkM;CMPL	CX, $93;Rf;Bc;Da;a0:;Ex;ADDL	$-91, BX;Bs;Akp;Em;CMPL	BX, $2;Fh;a1:;Bc;Da;a2:;Oy;ADDL	$-123, CX;De;Aee;Em;Akq;Fl;a3:;Bc;Da;a4:;CMPL	DX, $44;Fm;Bc;Da;a5:;Co;a6:;Av;Ac

TEXT ·Fn401(SB), $0-20
Ai;Ah;Ak;Aq5;ApV;Va;Co;Cg;a0:;Aq3;ApX;Sn;Co;Cg;a1:;AqX;ApW;AaW;Co;Cg;a2:;ApT;Ed;Co;Cg;a3:;AkM;CMPL	CX, $94;Vb;Co;Cg;a4:;Aq6;ApU;AdX;Gd;a5:;Av;Ac

TEXT ·Fn402(SB), $0-20
Ai;Ah;Ak;LEAL	-33(BX), DX;CMPL	DX, $31;Om;Ai0;Co;SHLL	CX, AX;TESTL	$-503309705, AX;Fh;a0:;LEAL	-91(BX), DX;CMPL	DX, $5;Aa0;Ai0;Co;SHLL	CX, AX;TESTL	$37, AX;Fh;a1:;LEAL	-123(BX), CX;CMPL	CX, $3;AaX;a2:;Co;Av;Ac;a3:;Bc;Av;Ac

TEXT ·Fn405(SB), $80-20
Ai;Ah;Ak;As;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bx;Ab;a0:;Ej;Ie;Vq;LEAL	-45(R9), R10;AaN;So;Jp;Bc;Cg;a1:;Aev;Ava;Ald;MOVWLZX	(R11)(DI*1), R12;Uz;MOVW	R12, (DI)(R11*1);Ahn;ADDQ	R12, DI;Di;Bh;Bf;Cf;Dt;Pv;Ca;Dg;AvJ;Ep;Ho;AgP;Hz;Xd;AiR;Mi;Nf;AbF;Bu;Dy;Ar;At;Bt;Au;Ab;Ay;Hl;Ib;Gu;Vv;AgJ;Fl;Hh;Aiw;Mf;MOVWLZX	(R11)(SI*1), R12;Uz;MOVW	R12, (SI)(R11*1);Vx;ADDQ	R12, SI;Cp;Oj;Kj;Nk;Gc;Nu;Nj;Cr;MOVQ	(SI)(R9*1), R13;Qq;Fg;AaU;Kr;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Hl;Ib;Gu;Vv;AgJ;Fl;Hh;Aiw;Ku;MOVWLZX	(R8)(SI*1), R10;Re;Axb;Oq;Hg;Cp;Vj;Eq;Ii;Fe;Pt;Ih;Cr;Pe;Kh;Fg;Act;Fx;Bu;Gg;Ar;At;Bt;Au;Ab;Ay;Hl;Amh;Ga;CMPQ	DI, $32;Aa3;Ajz;Cj;a2:;MOVQ	$4294977025, R9;BTQ	DI, R9;AaX;Jp;Co;Ki;Cg;a3:;Ajz;a4:;Jb;Aeu;Qa;ADDL	$36, DI;MOVL	R8, (SI)(DI*1);Gg;Aep;Xl;Cp;LEAQ	-1(R9), DI;Gk;Kg;Kq;Ps;Jo;Cr;Ql;Lw;Hv;Fe;Ez;Dc;At;Ct;Au;Bq;Qm;Bc;a5:;AdS;Av;Ac;a6:;Fr;Aw;Aq;Ap;a7:;Ao;a8:;Ev;Aq;Ap;a9:;Ao;aa:;Jd;Aq;Ap;ab:;Ao;ac:;Jd;Aw;Aq;Ap;ad:;Ao;Cx

TEXT ·Fn407(SB), $64-20
Ai;Ah;Ak;Mp;Bz;Aaq;Kn;Cm;a0:;Jf;a1:;Oi;Ly;Jg;AbO;Lx;Aa;Ag;Ae;Af;Wv;Ad;Abo;Jp;Ab;a2:;LEAL	(SI)(BX*1), DI;Br;Ays;Cl;Ld;Ea;AbP;Av;Ac

TEXT ·Fn408(SB), $72-28
Ai;Ah;Ak;As;Bo;Bj;Ay;AoN;Cm;a0:;Ux;Po;Sl;a1:;Az;Bk;Jg;Afe;Ts;Wg;Bg;Aa;Ag;Ae;Af;Vu;Abp;Lt;Tk;Be;Ab;a2:;Cl;De;Ie;AcV;Ow;Alz;SUBL	R8, R9;Dd;Ew;Al;Wo;Bn;Ac;a3:;Al;Bc;Bn;Ac

TEXT ·Fn409(SB), $0-20
Ai;Ah;Ak;Bz;Qe;LEAL	-16(SI), DI;Afk;Fi;Ago;MOVQ	(BX)(DX*1), R9;MOVQ	(R8)(DX*1), R10;Aca;Ew;BSRQ	R9, CX;AnO;ApR;Aj9;NEGQ	CX;Cm;a0:;BSRQ	R10, CX;AnO;ApR;Aj9;NEGQ	CX;ADDQ	$64, CX;a1:;ADDL	$-15, CX;AbB;ANDL	$127, R11;Akx;JGT	a2;Ei;De;Uh;Uj;Ch;Afi;Mk;MOVQ	R10, R13;SHRQ	CX, R13;Ng;AaC;ORQ	R13, R9;Ci;a2:;AaC;MOVQ	R10, R9;Sg;a3:;Br;MOVQ	R10, (DX)(DI*1);LEAL	-8(SI), R10;AwO;AnT;MOVQ	DI, (DX)(R8*1);MOVQ	(R10)(DX*1), DI;MOVQ	DI, (DX)(BX*1);Nh;Gd;DECL	AX;NEGL	AX;Av;Ac

TEXT ·Fn410(SB), $144-48
Ai;Ah;AjK;Pk;Aaw;Af9;MOVLQSX l4+40(FP), R8;MOVLQSX l5+44(FP), R9;Ni;MOVQ	AX, 128(SP);MOVL	$4294967295, DX;ANDQ	DI, DX;Ajr;SHRQ	$32, BX;Awr;IMULQ	DX, BX;SHRQ	$32, DI;MOVQ	DI, 120(SP);AyU;ANDQ	R12, R10;AdP;MOVQ	R10, R13;IMULQ	DI, R10;ADDQ	BX, R10;MOVQ	R10, 48(SP);MOVQ	R10, R15;SHLQ	$32, R10;MOVQ	R10, 112(SP);IMULQ	DX, R13;ADDQ	R10, R13;Kf;MOVQ	R13, (AX)(R10*1);ANDQ	CX, R12;MOVQ	R12, 64(SP);MOVQ	R12, R10;IMULQ	DX, R12;MOVQ	R12, 104(SP);IMULQ	R11, DI;ADDQ	R12, DI;MOVQ	DI, 40(SP);AyU;ANDQ	SI, R12;MOVQ	R12, 56(SP);MOVQ	72(SP), AX;IMULQ	AX, R12;ADDQ	DI, R12;SHRQ	$32, R15;SHRQ	$32, CX;IMULQ	CX, DX;Aow;MOVQ	120(SP), DI;IMULQ	DI, R10;ADDQ	DX, R10;SHRQ	$32, SI;IMULQ	SI, AX;ADDQ	R10, AX;MOVQ	AX, 32(SP);Qp;IMULQ	R11, DX;ADDQ	AX, DX;MOVQ	DX, 24(SP);SHLQ	$32, DX;ADDL	$8, R9;IMULQ	SI, R11;AwB;IMULQ	CX, DI;Akc;MOVQ	DI, 16(SP);MOVQ	56(SP), R11;MOVQ	64(SP), AX;IMULQ	AX, R11;ADDQ	DI, R11;Ha;IMULQ	CX, DI;Aos;IMULQ	SI, AX;ADDQ	DI, AX;MOVQ	AX, 8(SP);SHLQ	$32, AX;MOVQ	24(SP), DI;SHRQ	$32, DI;MOVQ	DI, 120(SP);Pc;ADDL	$8, R8;MOVL	R8, 4(SP);IMULQ	CX, SI;MOVQ	8(SP), CX;SHRQ	$32, CX;MOVQ	48(SP), R8;CMPQ	BX, R8;SETHI	BL;AlB;SHLQ	$32, BX;ORQ	R15, BX;ADDQ	R12, BX;ADDQ	BX, DX;Aal;CMPQ	R8, R13;SETHI	R8B;Mx;Agq;MOVQ	128(SP), R13;MOVQ	R8, (R13)(R9*1);AvZ;MOVQ	40(SP), R9;CMPQ	R8, R9;SETHI	R8B;Mx;CMPQ	R12, R9;Ao2;Yy;Jt;Agu;ADDQ	R8, AX;Ajq;CMPQ	R9, R10;SETHI	R9B;Yy;MOVQ	32(SP), R15;CMPQ	R15, R10;Ao0;AcW;Agt;MOVQ	24(SP), R10;CMPQ	R10, R15;Ao0;AcW;Agt;SHLQ	$32, R9;Ajb;ORQ	R10, R9;ADDQ	AX, R9;CMPQ	BX, R12;Ao0;AcW;CMPQ	DX, BX;SETCS	DL;AlC;ADDQ	R10, DX;ADDQ	R9, DX;MOVQ	DX, (R13)(DI*1);MOVQ	88(SP), BX;MOVQ	16(SP), DI;CMPQ	BX, DI;SETHI	BL;AlB;Aqm;SETCS	DIB;Jx;ADDQ	DI, BX;ADDQ	SI, BX;CMPQ	R8, R11;Ao3;Yz;ADDQ	SI, BX;Ph;MOVQ	8(SP), DI;Dt;SETHI	SIB;Yz;SHLQ	$32, SI;ORQ	SI, CX;ADDQ	BX, CX;AkF;SETCS	DL;AlC;CMPQ	R9, AX;SETCS	BL;AlB;CMPQ	AX, R8;SETCS	AL;MOVBLZX	AL, AX;ADDQ	CX, AX;ADDQ	BX, AX;ADDQ	DX, AX;MOVL	4(SP), CX;MOVQ	AX, (R13)(CX*1);Ac

TEXT ·Fn412(SB), $112-48
Ai;Ah;Ak;Pk;Aaw;Af9;Aw8;Bj;Bk;Ax;Aju;MOVQ	DI, l2+24(FP);MOVQ	SI, l3+32(FP);MOVQ	R8, l4+40(FP);Bg;Aa;Ag;Ae;Af;AjF;MOVQ	l3+32(FP), SI;MOVQ	l2+24(FP), DI;MOVQ	l4+40(FP), R8;Be;Ab;a0:;At3;MOVL	BX, 96(SP);Apc;Aug;MOVL	BX, 64(AX);Az;Al;BTCQ	$63, R8;Aa;Aj;AoS;MOVQ DI, 24(SP);MOVQ SI, 32(SP);MOVQ R8, 40(SP);CALL Fn413(SB);Ba;Aof;Av8;AmT;Aq9;Baq;AeU;Eh;AvP;Avm;Aad;BaN;LEAL	8(R15), R13;BaM;AuQ;Aoy;Ac

TEXT ·Fn414(SB), $112-48
Ai;Ah;Ak;Pk;Aaw;Af9;Aw8;Bj;Bk;Ax;Aju;MOVQ	DI, l2+24(FP);MOVQ	SI, l3+32(FP);MOVQ	R8, l4+40(FP);Bg;Aa;Ag;Ae;Af;AjF;MOVQ	l3+32(FP), SI;MOVQ	l2+24(FP), DI;MOVQ	l4+40(FP), R8;Be;Ab;a0:;At3;MOVL	BX, 96(SP);Apc;Aug;MOVL	BX, 64(AX);Az;Al;Aa;Aj;AoS;MOVQ DI, 24(SP);MOVQ SI, 32(SP);MOVQ R8, 40(SP);CALL Fn413(SB);Ba;Aof;Av8;AmT;Aq9;Baq;AeU;Eh;AvP;Avm;Aad;BaN;LEAL	8(R15), R13;BaM;AuQ;Aoy;Ac

TEXT ·Fn415(SB), $0-44
Ai;Ah;AjK;Pk;Aaw;Af9;BTRQ	$63, CX;MOVQ	$9223090561878065152, DX;CMPQ	DX, CX;Ld;Cd;Ab6;Gd;Cm;a0:;AdX;Gd;a1:;BTRQ	$63, SI;CMPQ	DX, SI;Fh;Sf;Ab6;Tg;Ci;a2:;SETCS	DL;MOVBLZX	DL, CX;a3:;ORL	CX, AX;MOVL AX, r0+40(FP);Ac

TEXT ·Fn416(SB), $0-48
Ai;Ah;Ak;Pk;Aaw;Af9;Aw8;Uk;Sa;ApG;MOVQ	$9223090561878065152, R9;Uw;Ld;Ly;SETNE	R10B;AcW;Cm;a0:;Ao1;MOVBLZX	R11B, R10;a1:;Dp;Du;AlM;Dx;a2:;AwN;BTRQ	$63, R8;Acu;Ed;Cc;SETEQ	R9B;Yy;Cj;a3:;SETHI	R11B;MOVBLZX	R11B, R9;a4:;Dd;Fm;AlM;Dx;a5:;AoO;ORQ	CX, SI;ORQ	DI, R8;ORQ	R8, SI;Cc;Ez;AeK;Dx;a6:;TESTQ	R10, DX;AcB;CMPQ	R10, DX;Hq;CMPQ	R9, CX;Ao3;Yz;Dk;a7:;SETLT	DIB;MOVBLZX	DIB, SI;a8:;Eb;Io;XORQ	CX, R9;XORQ	DX, R10;ORQ	R9, R10;Agl;En;AeK;Dx;a9:;AlN;Dx;aa:;CMPQ	R10, DX;Ji;CMPQ	R9, CX;SETHI	SIB;Yz;In;ab:;SETGT	DIB;MOVBLZX	DIB, SI;ac:;Eb;Io;XORQ	CX, R9;XORQ	DX, R10;ORQ	R9, R10;Agl;Le;AeK;Dx;ad:;AlN;Dx;ae:;MOVL	$25053448, CX;af:;Ni;Bv;AnS;Kc;AfR;Ac

TEXT ·Fn417(SB), $0-44
Ai;Ah;AjK;Pk;Aaw;Af9;Zi;LEAL	-16(DX), R8;Aoq;BTRQ	$63, CX;Tz;Jl;MOVQ	$9223090561878065152, R8;CMPQ	R8, CX;Ld;Cd;SETNE	R11B;AeD;Cm;a0:;SETCS	R12B;MOVBLZX	R12B, R11;a1:;Ei;Du;AlM;Dx;a2:;AjD;BTRQ	$63, SI;Fe;Ed;Sf;AdY;Mx;Cj;a3:;SETHI	R12B;MOVBLZX	R12B, R8;a4:;Cz;Fm;AlM;Dx;a5:;AdO;ORQ	BX, DI;ORQ	CX, SI;ORQ	SI, DI;Sf;Ez;AeK;Dx;a6:;TESTQ	R11, R9;AcB;Aqn;Hq;Pn;AdX;Tg;Dk;a7:;SETLT	SIB;MOVBLZX	SIB, CX;a8:;Bw;Io;XORQ	BX, R8;XORQ	R9, R11;ORQ	R8, R11;TESTQ	R11, R11;En;AeK;Dx;a9:;AlN;Dx;aa:;Aqn;Ji;Pn;Age;Tg;In;ab:;SETGT	SIB;MOVBLZX	SIB, CX;ac:;Bw;Io;XORQ	BX, R8;XORQ	R9, R11;ORQ	R8, R11;TESTQ	R11, R11;Le;AeK;Dx;ad:;AlN;Dx;ae:;MOVL	$25053448, CX;af:;Bv;Bak;AkN;Dv;MOVQ	CX, (R10)(BX*1);LEAL	-4(DX), CX;MOVBLZX	(R10)(CX*1), CX;AkN;MOVL	(R10)(BX*1), BX;Tt;TESTL	$1, CX;Co;CMOVLNE	BX, AX;MOVL AX, r0+40(FP);Ac

TEXT ·Fn418(SB), $0-16
Ai;Ah;Ak;As;Zi;Aeo;Ej;Nh;Bw;Ew;Cn;Aq8;Fp;Id;Yu;Yv;Afw;AaJ;AaG;Ab3;XORL	$31, R10;LEAL	-112(R10), R11;Uh;Mk;Uj;MOVQ	R9, (DI)(R8*1);BTCQ	$48, R9;Pb;SHLQ	$48, R8;Jt;MOVQ	(DI)(SI*1), SI;Bai;Jt;Cm;a0:;Kn;Hf;a1:;Ex;MOVQ	SI, (DI)(CX*1);Vi;MOVQ	R8, (DI)(CX*1);Tt;Ac

TEXT ·Fn419(SB), $0-16
Ai;Ah;Ak;As;Zi;Aeo;Ej;Nh;Bw;Du;Ie;SARL	$31, CX;Fp;XORL	R8, CX;SUBL	R9, CX;Fp;Tb;Tf;Id;Xn;Uo;Ui;XORL	$31, R9;LEAL	-112(R9), R11;Ml;Uh;Akx;JGT	a0;Mk;Wk;AiD;AaC;Mk;SHRQ	CX, R12;Cz;Cm;a0:;Mk;AaC;Cz;MOVQ	R10, R12;MOVL	$0, R10;a1:;AcX;MOVQ	$-9223372036854775808, R8;CMOVQLT	R8, CX;Cn;MOVQ	R10, (DI)(SI*1);Aq8;MOVQ	R12, (DI)(R8*1);BTCQ	$48, R12;Rp;SHLQ	$48, R8;Akd;Bai;Jt;MOVQ	(DI)(SI*1), SI;ORQ	CX, R8;Ci;a2:;Kn;Hf;a3:;Ex;MOVQ	SI, (DI)(CX*1);Vi;MOVQ	R8, (DI)(CX*1);Tt;Ac

TEXT ·Fn42(SB), $0-12
Ai;Ah;MOVL	$2816324, AX;Fn;Ac

TEXT ·Fn420(SB), $0-28
Ai;Ah;AjK;Pk;Zi;Aeo;Ej;Nh;Ly;Ax;Ar;Cg;a0:;MOVQ	CX, R8;SHRQ	$48, R8;CMPL	R8, $16383;Sn;Ar;Cg;a1:;LEAL	-16415(R8), R9;CMPL	R9, $-32;AaW;AeG;Cg;a2:;Bag;ANDQ	R9, CX;ADDL	$-111, R8;Aay;Ht;ANDL	$127, R8;BTSQ	$48, CX;Ael;Ve;Cz;Ef;Aay;AfS;Fj;SHRQ	CX, BX;By;Hs;MOVQ	R10, R11;AaC;ORQ	R10, BX;Fj;SHRQ	CX, R11;AoA;Cj;a3:;Lx;Fj;SHRQ	CX, BX;Ar;a4:;Cn;MOVQ	BX, (DI)(SI*1);AkN;MOVQ	CX, (DI)(BX*1);Zc;a5:;Tt;Fc;Bn;Ac

TEXT ·Fn421(SB), $0-28
Ai;Ah;AjK;Pk;Zi;Aeo;Pi;SHRQ	$48, DI;AdO;ANDL	$32767, DI;Wu;Nh;CMPL	DI, $16383;Va;Ms;Cj;a0:;ADDL	$-16414, DI;CMPL	DI, $-32;JLS	a3;MOVQ	$281474976710655, DI;ANDQ	CX, DI;ADDL	$-111, R8;Aay;Iz;ANDL	$127, R8;BTSQ	$48, DI;Ael;JGT	a1;Cz;Du;Aay;Xa;Gs;SHRQ	CX, BX;By;Hs;AfV;Agi;ORQ	R12, BX;Gs;Apb;AoA;Bp;a1:;Lx;Gs;Apb;MOVQ	BX, CX;Ey;Hw;a2:;Cn;MOVQ	BX, (R9)(SI*1);AkN;MOVQ	DI, (R9)(BX*1);MOVL	(R9)(SI*1), BX;Ic;NEGL	BX;Ly;CMOVLGE	SI, BX;Cj;a3:;SARQ	$63, CX;XORL	$2147483647, CX;Dy;a4:;Tt;Rn;Bn;Ac

TEXT ·Fn422(SB), $0-24
Ai;Ah;Ak;MOVSD l1+16(FP), X0;Zi;Aeo;MOVQ	X0, DI;AdO;ApG;MOVQ	$-4503599627370496, R9;ADDQ	DI, R9;Tz;Nh;MOVQ	$9214364837600034815, R11;Aqn;Vb;MOVQ	$9218868437227405312, R9;Uw;JLS	a3;Sf;Ld;Qx;Ar;Cg;a0:;BSRQ	DI, R9;AnO;CMOVQEQ	R11, R9;ADDQ	$-63, R9;Ui;LEAL	49(R9), R11;Akx;JGT	a1;Ml;Uh;Ng;Ch;AfV;Qw;Mk;SHRQ	CX, R12;Bp;a1:;Mk;Qw;AfV;Hw;a2:;Gy;BaG;LEAL	-8(DX), SI;MOVQ	R12, (R10)(SI*1);LEAL	117(R9), SI;ANDL	$127, SI;ADDL	$-15361, SI;Aaz;BTCQ	$48, R12;Cn;SHLQ	$48, SI;Bak;ORQ	SI, R12;Cg;a3:;AfV;SHRQ	$4, R12;MOVQ	$9223090561878065152, SI;ORQ	SI, R12;SHLQ	$60, DI;Ajv;Cg;a4:;Ajv;SHRQ	$4, DI;MOVQ	$4323455642275676160, SI;LEAQ	(SI)(DI*1), R12;SHLQ	$60, CX;a5:;Ic;MOVQ	CX, (R10)(SI*1);Vi;MOVQ	$-9223372036854775808, BX;ANDQ	R8, BX;ORQ	R12, BX;MOVQ	BX, (R10)(CX*1);Tt;Ac

TEXT ·Fn423(SB), $0-36
Ai;Ah;Ak;Pk;Aaw;Avw;Uk;Aqi;JGT	a0;Eb;Bs;Aai;Aaz;Cw;MOVQ	CX, R8;Ft;SHRQ	CX, R8;Cn;Gy;MOVQ	DI, R9;Uj;ORQ	R8, R9;Ft;Apb;AoH;Cm;a0:;Gy;Apb;Ajv;Hw;a1:;Ni;Kc;AfR;Vi;MOVQ	DI, (AX)(CX*1);Ac

TEXT ·Fn424(SB), $0-36
Ai;Ah;Ak;Pk;Aaw;Avw;Uk;Aqi;JGT	a0;Eb;Bs;Aai;Aaz;Cw;MOVQ	CX, R8;Ft;Qw;Cn;Gy;Ajz;SHRQ	CX, R8;Ft;Uj;ORQ	R8, DI;AoH;Cm;a0:;Aai;Aor;Ft;SHLQ	CX, SI;Ar;Hm;a1:;Ni;Kc;AfR;Vi;MOVQ	DI, (AX)(CX*1);Ac

TEXT ·Fn44(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn48(SB), $64-20
Ai;Ah;Ak;As;Kc;Aps;MOVBLZX	(DX), DI;Agf;Cl;Ew;Wh;Ala;Dy;Ft;Aa;Aj;Am;Bb;Hp;Lj;a0:;Qh;Av;Ac

TEXT ·Fn49(SB), $56-20
Ai;Ah;Ak;As;Bo;Zx;SHRL	$2, DX;Ic;Apt;MOVB	DL, (SI);Cl;Ew;Agm;Aa;Aj;Am;Bb;Hp;a0:;Ac

TEXT ·Fn5(SB), $0-12
Ai;Ah;MOVL	$1048576, AX;Fn;Ac

TEXT ·Fn50(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Dh;Bs;Ay;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a1:;Al;Ac

TEXT ·Fn51(SB), $0-12
Ai;Ah;MOVL	$6101940, AX;Fn;Ac

TEXT ·Fn53(SB), $64-20
Ai;Ah;Ak;As;Bj;Ay;Qs;Hw;MOVL	$10, R8;Cm;a0:;Adm;Rp;a1:;Az;Bk;Jg;MOVL	DI, 40(SP);Anx;Bg;Aa;Ag;Ae;Af;An;Ad;Ru;AmA;Aia;Be;Ab;a2:;Ht;SHRL	$1, R8;LEAL	(R8)(DI*1), R10;Ym;Yn;Ys;Dz;Ch;Ka;Ny;CMPL	R11, CX;Ve;AgC;Lc;Cg;a3:;AgC;Lc;Adi;a4:;SUBL	R8, R9;Rb;Om;Da;a5:;Al;Co;Av;Ac;a6:;LEAL	(BX)(R10*8), DI;Br;Jj;AgD;Yc;LEAL	(BX)(R10*8), BX;Ak8;Dv;AlV;Al;AgB;AaA;Gd;Av;Ac;a7:;Al;Bc;Av;Ac

TEXT ·Fn55(SB), $0-12
Ai;Ah;Ak;Ac

TEXT ·Fn56(SB), $0-20
Ai;Ah;Ak;As;Bc;Av;Ac

TEXT ·Fn57(SB), $0-20
Ai;Ah;Ak;As;Bo;Ac

TEXT ·Fn59(SB), $0-12
Ai;Ah;MOVL	$6150920, AX;Fn;Ac

TEXT ·Fn61(SB), $0-12
Ai;Ah;MOVL	$6162044, AX;Fn;Ac

TEXT ·Fn63(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn65(SB), $0-12
Ai;Ah;MOVL	$6360960, AX;Fn;Ac

TEXT ·Fn67(SB), $72-20
Ai;Ah;Ak;Mp;AgA;Aa0;Bz;Ba7;Lo;AjX;Ba8;AqM;Asw;IMUL3L	$86, R9, R9;Ba9;ADDL	BX, R10;Ayx;Bba;AsC;AyT;IMULQ	R13, R12;SHRQ	$33, R12;AxU;Gx;Axj;Jx;Ag0;Cn;My;AxW;ADDL	R8, DI;Ahu;IMULL	DI, SI;SHRL	$11, SI;IMULQ	SI, R13;SHRQ	$34, R13;AxY;AgU;SUBL	DI, SI;Ao4;Ax9;ADDL	R11, SI;Fb;Ahx;SARL	$8, SI;Ur;Rf;Ahx;Cl;Bs;Eu;Afe;AfW;MOVBLZX	BL, R8;Aag;SHRL	$8, SI;Bp;a0:;Mr;ANDL	SI, DI;ADDL	DI, BX;a1:;Ea;Rn;Av;Ac;a2:;Oi;Ly;Jh;AiT;Wg;Lx;Aa;Ag;Ae;Af;Qp;Abp;Ah8;Tk;Qd;Jp;Ab;a3:;Am9;SHRL	$1, DI;AxC;Bbe;AxM;Ch;Aly;Aei;Fk;Ye;Tu;a4:;Aa1;SUBL	DI, R9;Ke;a5:;Cl;Fh;Cm;a6:;Bbf;AqT;Cn;Yw;Aw6;LEAL	(DI)(SI*4), SI;Cn;AhP;AsD;Xt;Ps;Ux;Cm;a7:;SARL	$8, DX;Aaz;ANDL	DX, SI;Ad6;Cm

TEXT ·Fn68(SB), $72-20
Ai;Ah;Ak;As;Bj;AgA;Yd;Df;Ay;MOVQ	·_consts+48(SB), DI;Fi;AjX;MOVQ	·_consts+56(SB), R9;Ax5;Ass;IMUL3L	$86, R10, R10;MOVQ	·_consts+64(SB), R11;ADDL	BX, R11;Ast;MOVQ	·_consts+72(SB), R12;MOVBLZX	R8B, R13;MOVL	$2863311531, R15;IMULQ	R15, R13;SHRQ	$33, R13;LEAL	(R13)(R13*2), BX;SUBL	BX, R8;Mx;LEAL	(DI)(R8*4), DI;Br;Amh;LEAL	(R13)(R10*1), R8;ADDL	R9, R8;AcV;IMULL	R8, DI;SHRL	$11, DI;IMULQ	DI, R15;SHRQ	$34, R15;LEAL	(R15)(R15*1), R8;AgY;SUBL	R8, DI;Agf;LEAL	(DI)(R11*4), DI;ADDL	R12, DI;Jj;MOVBLZX	DIB, R8;SARL	$8, DI;Akz;So;MOVBLZX	DIB, R8;Cz;Ew;Eu;Eo;AoN;Kx;MOVBLZX	R9B, R10;Mh;SHRL	$8, DI;Cj;a0:;Ad;Bp;a1:;XORL	CX, R8;Aay;ANDL	DI, R8;Pd;AgX;Av;Ac;a2:;Al;Rn;Av;Ac;a3:;Jc;a4:;Alu;Cd;Jv;Wg;Aag;Aa;Ag;Ae;Af;An;Lt;Tk;Qd;Kx;Kb;Cb;Ab;a5:;MOVL	R8, DX;SHRL	$1, R8;Ax3;MOVQ	·_consts+80(SB), R12;LEAL	(R12)(R11*2), R12;Dz;MOVBLZX	(R12)(SI*1), R12;Aco;Im;Aa2;Tv;a6:;JHI	a7;SUBL	R8, DX;AbE;a7:;Cz;Ed;Jc;Kd;Bp;a8:;MOVQ	·_consts+88(SB), DX;LEAL	(DX)(R11*2), DX;Cw;Ayv;Aw6;LEAL	(DI)(DX*4), DX;Cw;Vs;AsD;Xt;Pt;Rx;Bw;Cy;Za;CMOVLNE	DX, CX;LEAL	(CX)(R9*1), AX;Av;Ac;a9:;Rx;SARL	$8, DX;XORL	CX, SI;Aaz;ANDL	DX, SI;LEAL	(SI)(R9*1), AX;Av;Ac

TEXT ·Fn69(SB), $72-20
Ai;Ah;Ak;Mp;AgA;Aa0;Bz;Ba7;Lo;AjX;Ba8;AqM;Asw;IMUL3L	$86, R9, R9;Ba9;ADDL	BX, R10;Ayx;Bba;AsC;AyT;IMULQ	R13, R12;SHRQ	$33, R12;AxU;Gx;Axj;Jx;Ag0;Cn;My;AxW;ADDL	R8, DI;Ahu;IMULL	DI, SI;SHRL	$11, SI;IMULQ	SI, R13;SHRQ	$34, R13;AxY;AgU;SUBL	DI, SI;Ao4;Ax9;ADDL	R11, SI;Fb;Ahx;SARL	$8, SI;Ur;Rf;Ahx;Cl;Bs;Eu;Afe;AfW;MOVBLZX	BL, R8;Aag;SHRL	$8, SI;Bp;a0:;XORL	$1, DI;Mr;ANDL	SI, DI;ADDL	DI, BX;a1:;Ea;Rn;Av;Ac;a2:;Oi;Ly;Jh;AiT;Wg;Lx;Aa;Ag;Ae;Af;Qp;Abp;Ah8;Tk;Qd;Jp;Ab;a3:;Am9;SHRL	$1, DI;AxC;Bbe;AxM;Ch;Aly;Aei;Fk;Ye;Tu;a4:;Aa1;SUBL	DI, R9;Ke;a5:;Cl;Fh;Cm;a6:;Bbf;AqT;Cn;Yw;Aw6;LEAL	(DI)(SI*4), SI;Cn;AhP;AsD;Xt;Ps;DECL	BX;Cm;a7:;SARL	$8, DX;XORL	$1, SI;Aaz;ANDL	DX, SI;Ad6;Cm

TEXT ·Fn7(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn70(SB), $64-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Abh;Ea;MOVL	$12, BX;Aa;Aj;Nq;Bl;Bq;Hj;Bm;Bs;Aua;Qo;Aaq;Kn;Cj;a1:;Bc;a2:;Aao;Fn;Ac;a3:;AgZ;Br;AcS;Jf;a4:;Dj;Cd;Jv;AbO;Cu;Aa;Ag;Ae;Af;Bq;Wv;Abo;Cb;At0;a5:;CMPL	SI, $12;Ed;Bp

TEXT ·Fn72(SB), $56-12
Ai;Ah;Ak;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Yq;Zd;Sm;AbM;Fi;SHLL	$4, R9;ADDL	(SI)(R8*1), R9;Rp;Qb;CMPL	R8, $126;Db;LEAL	4(R9), R8;MOVL	(R8)(SI*1), BX;Dh;Bs;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Abg;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a1:;Al;Ac

TEXT ·Fn73(SB), $160-16
Ai;Ah;Ak;As;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Ahj;MOVL	DI, 84(SP);AhE;Fi;MOVQ	R8, 128(SP);AbU;Km;Bp;a1:;Mo;Bi;Ar;Cq;At;Lz;Au;Ab;Ay;Bj;An;Ad;We;Aje;Mg;a2:;Ro;Az;Bk;Jh;AoM;Bg;Aa;Ag;Ae;Af;An;Ad;Ajf;We;Aje;Mg;Be;Ab;a3:;Id;MOVQ	R10, 120(SP);Ami;LEAL	-48(R11), R12;CMPL	R12, $10;Vb;Vn;Cg;a4:;Lh;Ea;Mj;Aa;Aj;CALL ·Fn27(SB);Bl;Bq;Do;Aod;Bm;Qv;Jx;Cu;An;Ad;Aje;Mg;Ajb;Am8;We;a5:;Ei;Ez;Ami;CMPL	R11, $58;Fk;CMPL	R11, $45;Mb;a6:;LEAL	4(BX), R11;Ang;AtK;Anj;LEAL	1(R12), R13;Adq;Azz;AaP;JCC	af;ADDL	R15, R15;AgH;CMOVLCS	R15, R13;Ap9;MOVL	$8, R15;CMOVLHI	R13, R15;Au3;Dd;Nt;LEAL	-8(R9), R13;Eh;MOVQ	(SI)(R13*1), R13;MOVQ	R13, 88(SP);MOVLQSX	R13, R8;Ug;Iq;SHLL	CX, R12;Anl;MOVLQSX	R12, R8;Ajx;MOVLQSX	R15, CX;ADDQ	R8, CX;LEAL	4(CX), BX;SHRQ	$5, R13;MOVQ	R13, 104(SP);Avu;ADDQ	R8, R11;Af1;ADDL	$4, R11;SUBL	R12, R9;Adw;AgB;AsI;CMOVLCS	R13, BX;CMPL	BX, R12;CMOVLHI	BX, R12;Adc;Acp;CMOVLCS	R11, R13;CMPL	R13, $32768;Ps;LEAL	65539(R13), R11;SHRL	$16, R11;DECL	R11;ADDL	$65539, R12;AjW;AaV;Ch;Aey;Aez;Dz;AcQ;AcR;Ad9;AaH;Ab4;Acb;Uh;Ch;Lx;Mk;AeH;SHLQ	CX, R13;BSRQ	R12, R11;AaH;Ab4;Acb;Uh;Mk;Vn;Ab7;Ap6;Mw;Dr;a7:;LEAL	-1(R12), R11;Ch;Aey;Aez;Ad9;AaH;Ab4;Ei;Fx;Lx;Dr;a8:;LEAL	-1(R13), R12;Acb;Uh;Ch;Lx;Mk;AeH;SHLQ	CX, R13;Wk;Aey;Aez;Ad9;AaH;Ab4;Acb;Uh;Mk;Vn;Ab7;Acp;Mw;a9:;Az;Al;Aom;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gh;Bm;Mv;Wt;Aam;Jt;Ajx;Adf;MOVQ	104(SP), R10;Mt;Akn;Dp;JEQ	al;AjC;Mh;Ij;Tp;Aa7;aa:;AjI;AsZ;Bi;We;Ajb;AmK;Jc;Hf;Yi;ab:;Ai2;Jt;Fw;ac:;Az;Al;LEAL	16(R15), BX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Le;Pj;Pz;Adf;Hf;Gp;ad:;Sx;Adf;Kf;Ad1;Agd;AfZ;Ag6;ae:;Tq;AbL;Bi;Ajb;Sa;Ht;af:;Ro;AtH;Az;Al;Cy;Aa;Aj;Am;CALL ·Fn68(SB);Bl;Ba;Cv;Gz;Abv;Es;AbM;Qd;Mg;ADDL	R9, R8;By;MOVB	AL, (SI)(R8*1);Gg;Yt;Hg;Cp;Gn;Ry;Ajk;Kq;Pw;Ajj;Cr;AvH;Aok;Aav;Acr;Bs;Hy;ag:;AbM;Al;Ac;ah:;Ey;Aq;Ap;ai:;Ao;aj:;Sw;Ck;Ajo;ApA;MOVL	R15, R12;SHLQ	$5, R12;ORQ	R12, R11;MOVQ	R11, (SI)(R9*1);ak:;Au5;MOVQ	DX, DI;Be;Gp;al:;Lg;Kl;Bi;MOVL	76(SP), BX;AfM;Nl;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;We;Ajb;AmK;Aal;Fw;am:;Dj;Cd;JGE	an;Nf;Bi;Aa;Ag;Ae;Af;Ba;Ajg;Aal;Adf;Kb;Mf;Tp;Cb;an:;AqK;Eh;Yx;Vh;Eg;Vk;Je;Us;JHI	am;Ri

TEXT ·Fn75(SB), $104-20
Ai;Ah;Ak;As;Bj;Bk;Ax;Df;Bg;Aa;Ag;Ae;Af;An;Ad;Be;Ab;a0:;Ay;Yq;Qa;LEAL	2(CX), R9;CMPL	R8, $65535;MOVL	$65535, R10;CMOVLCS	R8, R10;MOVW	R10, (SI)(R9*1);Cz;Bs;Adl;Fi;Aas;AlQ;MOVL	$4, R11;Qx;Cj;a1:;Ms;MOVL	$4, DI;a2:;Bv;MOVW	BX, (SI)(CX*1);Al;Qh;Av;Ac;a3:;ADDL	$16, R9;Ml;MOVL	DX, R11;Jc;a4:;AuS;Wn;Alu;Cd;Jv;Afm;Aau;Aa;Ag;Ae;Af;An;Ub;Oc;Hr;Qf;Ae6;Tp;Cb;Ab;a5:;MOVL	(SI)(R8*1), DX;LEAL	(R9)(DX*1), R13;LEAL	-8(R13), R13;Eh;AtL;LEAL	(DX)(R9*1), R15;CMPL	R13, $126;Fk;LEAL	1(R11), DX;CMPL	DX, $1023;JHI	a8;ADDL	CX, R11;Ch;Aym;Dw;a6:;Au4;AtL;CMPL	R13, $255;MOVL	$255, DI;CMOVLCS	R13, DI;LEAL	(R11)(DI*1), R13;ArE;CMPL	R13, $1024;JCC	a8;Adq;LEAL	(R9)(DX*1), DX;AcL;Cw;Vs;AxK;By;MOVB	$126, (SI)(R8*1);AxK;LEAL	1(R8), R8;By;MOVB	DIB, (SI)(R8*1);Lg;Bf;LEAL	(R11)(CX*1), BX;LEAL	2(BX), BX;Ft;Aa;Aj;Am;Bb;CALL ·Fn14(SB);Fu;Ab;Ay;Dn;An;Oc;Hr;Qf;Tp;Or;a7:;AkR;Us;Ed;Anc;Jc;Pa;Bp;a8:;Jc;Tv;AiI;Bp

TEXT ·Fn77(SB), $104-12
Ai;Ah;Ak;Bj;Bk;Ax;Bg;Aa;Ag;Ae;Af;Ad;Be;Ab;a0:;Ay;Yq;Zd;Dd;Bs;Adt;Qg;MOVQ	R10, 80(SP);Ij;MOVL	$12, R12;Cg;a1:;Fi;Qb;Cz;Du;Sw;Ck;An4;Fz;Fa;Hc;Az;Al;Agk;Ig;Dl;Hd;Gt;Me;Iy;Aa;Aj;Am;Bb;Et;Ab;Ay;Bj;Ad;a2:;Dh;De;Mc;By;Mn;Fz;Fa;Hc;Az;Al;Pl;Ig;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ba;Gi;Bi;Cq;a3:;Al;Ac;a4:;ADDL	$16, R12;a5:;Nf;AiG;Az;Bk;Yb;Wn;Aau;Bg;Aa;Ag;Ae;Af;Ad;Ub;Ln;Hr;AdJ;Mf;AeZ;Be;Ab;a6:;AzB;AxV;LEAL	-12(R15), R15;Eg;AtM;CMPL	R15, $126;Hq;AxV;LEAL	-8(R15), R15;Eg;MOVL	(SI)(R15*1), CX;Bw;Dq;AuX;MOVQ	R15, 72(SP);LEAL	-8(CX), R8;By;Mn;MOVLQSX	DI, SI;Dy;Js;Th;SHLL	CX, R8;Az;Al;SUBL	R8, BX;MOVLQSX	R8, DX;Dl;Hd;Gt;Me;Aa;Aj;Am;Bb;Et;Ab;Ay;It;Hh;LEAL	(R8)(DX*1), DX;AcL;Cw;Gu;Ai4;Ww;AhF;Rm;Ay2;Ad;Mf;AiQ;Af4;Ln;Zz;AdJ;a7:;Je;AaS;Ye;Cm

TEXT ·Fn78(SB), $0-12
Ai;Ah;MOVL	$6374552, AX;Fn;Ac

TEXT ·Fn80(SB), $64-28
Ai;Ah;Ak;As;Bo;Bj;Ay;Qs;Hf;Cm;a0:;Pb;Fj;a1:;Az;Bk;Jg;Aaf;Tr;Bg;Aa;Ag;Ae;Af;Rl;Ad;Ru;Bd;Zg;Be;Ab;a2:;Fp;Ab8;Yo;Ym;Yn;Ys;Dz;Ch;Ka;Ny;Xr;Ve;Il;Lc;Cg;a3:;Il;Lc;Iz;a4:;Ab9;Rb;Om;Da;a5:;Al;Co;Bn;Ac;a6:;Lf;Bv;Li;Ik;Yc;Lf;Md;Bv;Li;Al;Ik;AaA;Gd;Bn;Ac;a7:;Al;Bc;Bn;Ac

TEXT ·Fn82(SB), $0-12
Ai;Ah;Bc;Fn;Ac

TEXT ·Fn83(SB), $0-12
Ai;Ah;Ak;Ac

TEXT ·Fn84(SB), $0-20
Ai;Ah;Ak;As;Bc;Av;Ac

TEXT ·Fn85(SB), $0-20
Ai;Ah;Ak;As;Bo;Ac

TEXT ·Fn87(SB), $104-28
Ai;Ah;Ak;As;Bo;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;An;Ad;Bd;Bx;Ab;a0:;Ds;Ow;AjA;Tj;Fo;Bp;a1:;Ec;Ad;Tv;It;Hn;Oe;Lu;a2:;Adj;Bh;Cc;Jh;Ab1;Ne;Aw;Aa;Ag;Ae;Af;An;It;Ad;Bd;Ua;Lu;Gr;Bx;Ab;a3:;Dp;Fl;Sg;Cg;a4:;Ip;Al;Jy;Gs;Aa;Aj;Am;Kp;Bl;Ba;AdI;Gi;Bm;Qv;Jx;Bi;An;It;Ad;Lu;Adi;Bd;a5:;Dp;Mw;Sy;Mi;Dw;a6:;An;It;Ad;Bd;Lu;Mz;AjD;Ki;AwC;a7:;Bh;Cc;JGE	a8;AdR;Aw;Aa;Ag;Ae;Af;An;It;Ad;Bd;AdK;Lu;Mz;Bx;Ab;a8:;Up;Ff;Bh;Bf;Cf;Gm;JLS	b4;Ca;Fd;AvR;Aan;AwV;CMPQ	R11, R8;JNE	b3;Mo;Cy;Cq;At;Lz;Au;Ab;Ay;Hl;Zc;Ga;Bw;En;Ar;Er;a9:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Hl;aa:;Bw;Ez;An;It;Ad;Bd;Lu;AwN;Hn;Uf;ab:;Ac6;CMPL	R10, $47;AcI;Sy;Up;Ff;Bh;Bf;Cf;Gm;JLS	b2;Ca;Fd;AvR;Aan;AwV;CMPQ	R11, R8;JNE	b1;Mi;Mo;Cy;Cq;At;Lz;Au;Ab;Ay;Hl;Ib;Dn;CMPL	R8, $47;JEQ	aw;CMPL	R8, $42;Vg;Is;Fs;ac:;Cy;ad:;Ox;Dj;Cd;JGE	ae;Aau;Aa;Ag;Ae;Af;Is;Ub;Hl;Cb;Ab;ae:;Hh;Hg;Cp;Tc;Kj;Nk;Gc;JLS	au;Nj;Cr;AbW;Qq;Fg;Rc;JNE	at;Bu;Ad;Cy;At;Bt;Au;Ab;Ay;Dn;Yh;af:;Kk;ag:;Dj;Cd;JGE	ah;Aat;Aa;Ag;Ae;Af;Ph;Cb;Ab;ah:;Hl;Ac7;CMPL	R8, $42;Px;Hh;Hg;Cp;Tc;Kj;Nk;Gc;JLS	as;Nj;Cr;AbW;Qq;Fg;Rc;JNE	ar;Bu;Ad;Cy;At;Bt;Au;Ab;Ay;Hl;Ib;Gu;CMPL	R8, $47;Rj;Fw;ai:;AkP;AgK;JCS	ac;Cz;JEQ	ao;AaQ;Nt;Is;Fs;aj:;Hh;Hg;Cp;Vj;Eq;Ii;Fe;JLS	aq;Ih;Cr;Pe;Kh;Fg;Act;JNE	ap;Bu;Ad;Cy;At;Bt;Au;Ab;Ay;Qk;Lp;Gu;MOVB	$1, (SI)(R8*1);Gj;Azu;MOVL	l2+16(FP), R11;Ei;JEQ	ak;Ec;Ad;Tv;It;Hn;Oe;Lu;Bp;ak:;CMPL	R10, $47;Bs;Sq;al:;Bc;Bn;Ac;am:;Bf;AeI;Bn;Ac;an:;Kj;Is;TESTL	$1, CX;Co;Rk;ApQ;Bn;Ac;ao:;An;Bd;Lu;It;Iz;Hn;Gv;Ad;Bp;ap:;Ev;Aq;Ap;aq:;Ao;ar:;Ek;Aq;Ap;as:;Ao;at:;Ek;Aq;Ap;au:;Ao;av:;Nm;aw:;Dj;Cd;JGE	ax;Aau;Aa;Ag;Ae;Af;Ub;Hl;Cb;Ab;ax:;Hh;Hg;Cp;Tc;Kj;Nk;Gc;JLS	b0;Nj;Cr;AbW;Qq;Fg;Rc;JNE	az;Bu;Ad;Cy;At;Bt;Au;Ab;Ay;Hl;Ib;AkP;Ty;AgK;JCS	ay;AaQ;JEQ	ay;Cz;JNE	av;ay:;An;AbB;MOVB	$1, (SI)(R11*1);Ad;Bd;Lu;It;AjD;Uf;Iz;AwC;Bp;az:;Ek;Aq;Ap;b0:;Ao;b1:;Nn;Gl;Aq;Ap;b2:;Ao;b3:;Nn;Gl;Aq;Ap;b4:;Ao;Cx

TEXT ·Fn89(SB), $80-20
Ai;Ah;Ak;Ce;Cc;Ax;Aw;Aa;Ag;Ae;Af;Ad;Bx;Ab;a0:;Ej;Fi;Xc;Amb;Bw;Db;Ar;Bp;a1:;Ip;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;AdH;Gi;Bm;AdZ;Mx;Bi;Ad;Hs;Hk;a2:;Bw;De;Nv;Lq;Dx;a3:;AhM;AgL;Hq;Nv;Ko;Di;Bh;Bf;Cf;Dt;Pv;Ca;Dg;Mm;Ep;Ho;Gw;Hz;Lq;Bu;Ar;At;Bt;Au;Ab;Ay;Ha;Ib;Gu;Ael;Fl;Bx;Bc;Cg;a4:;Ad;Oo;Hg;Cp;Vj;Eq;Ii;Fe;Nu;Ih;Cr;Pe;Kh;Hv;Gc;Kr;Dc;At;Ct;Au;Ab;Fv;Ad;Abe;Lr;Aw9;Lt;Ah0;Aqf;Ez;Oq;Acf;Ff;Gn;Gk;Kg;AgO;Pt;Jo;Fd;Afy;AfJ;Aav;Uw;Fx;Bu;Ar;At;Bt;Au;Ee;Ky;Hk;Amc;ADDL	$-48, DI;MOVQ	168(SI), R9;CMPL	DI, $10;SETCS	DIB;MOVBLZX	DIB, AX;a5:;MOVQ	R9, 168(SI);Av;Ac;a6:;Gk;Co;Av;Ac;a7:;Bf;Bc;Av;Ac;a8:;Ev;Ey;Aq;Ap;a9:;Ao;aa:;Ev;Aw;Aq;Ap;ab:;Ao;ac:;Ek;Aw;Aq;Ap;ad:;Ao;ae:;Ad;Jk;Hm;Ki;Hk;af:;Bh;Cc;JGE	ag;AfU;Aw;Aa;Ag;Ae;Af;Ad;Hl;Hk;Jk;Bx;Ab;ag:;Ko;Di;Bh;Bf;Cf;Dt;JLS	ak;Ca;Dg;Mm;Ep;Ho;Gw;Aba;Bu;Cy;At;Bt;Au;Ab;Ay;Ha;Zc;Ga;Bw;Ss;Ar;Jw;ah:;Td;Al;Jy;Aa;Aj;Am;Kp;Bl;Ba;Cv;Qn;Bm;Qv;Jx;Bi;Ec;Ha;ai:;Bw;Io;Ad;Hm;Ki;Hk;Ci;aj:;Ek;Aw;Aq;Ap;ak:;Ao;Cx

TEXT ·Fn9(SB), $64-20
Ai;Ah;Ak;Mp;Bz;Aaq;AsL;Cm;a0:;Agm;a1:;Oi;Ly;Jg;MOVL	BX, 44(SP);AiT;Lx;Aa;Ag;Ae;Af;Wv;AmB;Ah8;Jp;Ab;a2:;Lo;MOVL	(DX)(DI*1), DI;Jf;Cl;Ld;Ea;AbP;Av;Ac

TEXT ·Fn90(SB), $0-12
Ai;Ah;MOVL	$6753540, AX;Fn;Ac

TEXT ·Fn92(SB), $0-12
Ai;Ah;MOVL	$6756276, AX;Fn;Ac

TEXT ·Fn94(SB), $48-12
Ai;Ah;Dn;Cd;Ax;Aa;Ag;Ae;Af;Cb;Ab;a0:;Ks;Al;AsX;Jz;Aa;Aj;Am;Gb;Bl;Ba;Cv;Gz;Bm;Db;Of;AcY;Bc;Bp;a1:;Abf;Baf;Xj;a2:;Ov;AsT;Ry;Fn;Ac

TEXT ·Fn96(SB), $112-36
Ai;Ah;Ak;As;Bo;Jm;AdD;Avx;Ty;Agl;Ax;Nm;Aa;Ag;Ae;Af;An;Ad;Fq;Bd;Rt;AdB;Aon;Ab;a0:;Awa;Zv;AoB;MOVL	(R12)(R11*1), R13;Aqb;Db;Ar8;MOVL	R13, 68(SP);Fo;Sr;a1:;Fo;a2:;LEAL	12(BX), R13;ADDQ	R13, R11;AiZ;AgR;Ue;AfF;Aqk;JLS	aq;AfE;AjS;MOVQ	(R11)(R10*1), R13;Baz;MOVQ	Ty1(SB), R11;CMPQ	R13, R11;JNE	ap;Auz;MOVQ	(R10), CX;Awz;At;Ct;Au;Ab;Fv;Zh;Ahx;Rs;By;MOVBLZX	(R8)(CX*1), R9;Ty;Acq;De;Wr;Cj;a3:;Wr;MOVL	l5+28(FP), R11;AxP;Dz;Ayy;El;Ef;Fo;Dm;a4:;Avt;AxP;Dz;Ayy;AgF;Fx;Ad;AkZ;LEAQ	(R12)(CX*1), R13;MOVLQSX	(R13), R13;AgR;Ue;AfF;CMPQ	R10, R13;JLS	ao;AfE;SHLQ	$4, R13;MOVQ	(R13)(R10*1), R15;MOVQ	8(R13)(R10*1), DX;MOVQ	Ty3(SB), R10;CMPQ	R15, R10;Abb;Aiu;Ab1;AuS;Dc;At;Ct;Au;Bq;Do;Hj;Bm;Fm;Jb;Asa;Afr;Bc;Fs;a5:;Bc;a6:;Vz;CMPL	AX, DX;Hq;Cu;Ua;Js;Or;Avt;Ajr;Dm;a7:;MOVL	l2+16(FP), DX;ADDL	$14, DX;AyH;He;En;Cu;Ajr;a8:;Ue;Bc;AiX;Ac;a9:;MOVL	$14, AX;aa:;Avl;AaF;MOVW	AX, (SI)(DX*1);Aao;Co;AiX;Ac;ab:;MOVB	DL, (CX)(R8*1);Nm;Aor;Jp;MOVL	R11, AX;Er;ac:;To;Ey;Vw;Jb;ad:;Dj;Cd;JGE	ae;Zt;Aau;Cu;Aa;Ag;Ae;Af;Bq;Ub;Jb;To;Cb;Vw;ae:;Ajn;Ah2;MOVL	l3+20(FP), R11;Us;Ya;Gr;CMPL	AX, R10;Acz;Bc;Yh;af:;LEAL	1(AX), R10;AiB;Gr;ag:;Hg;Cp;LEAQ	-1(BX), R12;MOVQ	R12, 168(CX);MOVQ	48(CX), R12;Xu;AcF;MOVQ	40(CX), R12;Cr;Baw;BaE;Fg;AaU;Vg;Zt;Bu;Cu;Gx;Ar;At;Bt;Au;Ab;Ay;Nz;Xl;Cp;Rd;Ii;Fe;JLS	ak;Ih;Cr;Pe;Kh;Qu;Act;Aba;Dc;Ad;At;Ct;Au;Bq;Do;Jn;Bm;Nt;Jw;ah:;Cu;Ua;Js;Or;Avt;Ajr;Dm;ai:;Vw;Ey;Da;aj:;Ev;Aq;Ap;ak:;Ao;al:;Jd;Aq;Ap;am:;Ao;an:;AdQ;Nm;Aq;Ap;ao:;Ao;ap:;Jd;Aoz;Aq;Ap;aq:;Ao;ar:;An;Ad;Bd;Rt;Awp;AmI;AiC;AjD;Fq;MOVQ	R9, R10;AdB;as:;Auy;AgR;Agl;JGE	at;Af1;Nm;Aa;Ag;Ae;Af;An;MOVL	48(SP), DX;Ad;Fq;Bd;Rt;AdB;AfN;Awp;AmI;Aon;Ab;at:;ADDQ	R13, R11;AiZ;AgR;Ue;AfF;Aqk;JLS	av;AfE;AjS;MOVQ	(R11)(R10*1), R15;Baz;MOVQ	Ty0(SB), R11;CMPQ	R15, R11;JNE	au;MOVQ	(R10), SI;Ar;Awz;At;Bt;Au;Ab;Ay;Ajm;Ib;Gu;Vv;Re;MOVL	l3+20(FP), R11;CMPL	R8, R11;JEQ	ar;An;Ad;Bd;Rt;Awp;AjD;AiC;Fq;MOVQ	R9, R10;AdB;Bp;au:;AdQ;Aoz;Aq;Ap;av:;Ao;Cx

TEXT ·Fn97(SB), $0-20
Ai;Ah;Ak;AkM;CMPL	CX, $15;Mu;LEAL	-58(BX), CX;CMPL	CX, $39;Va;Bv;MOVQ	$541165879423, DX;BTQ	CX, DX;Mu;a0:;LEAL	-123(BX), CX;CMPL	CX, $4;AdX;Gd;Av;Ac;a1:;Co;Av;Ac

TEXT ·Fn98(SB), $0-20
Ai;Ah;Ak;As;Bz;Ic;AeC;Ix;Vl;Arc;Yw;Ag4;Vl;ArD;AeC;LEAL	2(CX), DI;Vl;ADDL	$3, BX;Asq;ADDL	$3, CX;MOVB	BL, (DX)(CX*1);AhI;Av;Ac

TEXT ·Fn99(SB), $0-20
Ai;Ah;Ak;As;Bo;Ni;Kc;MOVL	$0, (AX)(DX*1);Cl;Ew;Kw;MOVBLZX	(AX)(SI*1), SI;MOVB	SIB, (AX)(DX*1);Ard;MOVBLZX	(DX)(AX*1), DX;Arc;MOVB	DL, (AX)(SI*1);LEAL	2(CX), DX;MOVBLZX	(AX)(DX*1), DX;ArD;MOVB	DL, (AX)(SI*1);ADDL	$3, CX;Ayp;LEAL	3(BX), DX;Asn;a0:;Ac

// gcasmABI0Keep: asm references forcing ABI0 wrappers for the
// pure-Go fallback fns, so cross-chunk direct CALLs link.
TEXT ·gcasmABI0Keep(SB), NOSPLIT, $0-0
JMP ·Fn150(SB)

// Cross-chunk trampolines: local ABI0 entry points the fallback
// bodies' Go calls bind to; each tail-jumps to the remote fn's spelled
// symbol (no //go:linkname pull of an asm-referenced symbol).
TEXT ·Fn344(SB), NOSPLIT, $0-24
JMP Fn344(SB)

TEXT ·Fn143_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn143(SB), AX;MOVQ AX, ret+0(FP);Ac
