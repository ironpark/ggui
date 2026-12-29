#define Aa MOVQ	m+0(FP), AX
#define Aa0 MOVL	CX, R13
#define Aa1 MOVL	DI, (R11)(CX*1)
#define Aa2 MOVL	DI, 76(SP)
#define Aa3 MOVL	R10, 64(AX)
#define Aa4 MOVL	R10, DX
#define Aa5 MOVL	R10, R15
#define Aa6 MOVL	R11, R12
#define Aa7 MOVL	R8, AX
#define Aa8 MOVL	l0+8(FP), CX
#define Aa9 MOVLQSX	DI, CX
#define AaA LEAL	8(CX), R10
#define AaB LEAQ	-1(R8), DI
#define AaC MOVL	(DX)(CX*1), CX
#define AaD MOVL	(DX)(R8*1), R8
#define AaE MOVL	(R10)(DX*1), R10
#define AaF MOVL	100(SP), R8
#define AaG MOVL	108(SP), CX
#define AaH MOVL	120(SP), R12
#define AaI MOVL	128(SP), CX
#define AaJ MOVL	132(SP), DI
#define AaK MOVL	132(SP), R12
#define AaL MOVL	132(SP), SI
#define AaM MOVL	148(SP), SI
#define AaN MOVL	160(SP), AX
#define AaO MOVL	168(SP), R13
#define AaP MOVL	168(SP), R8
#define AaQ MOVL	184(SP), R8
#define AaR MOVL	188(SP), R11
#define AaS MOVL	204(SP), R13
#define AaT MOVL	244(SP), R11
#define AaU MOVL	68(SP), R10
#define AaV MOVL	72(SP), SI
#define AaW MOVL	84(SP), DI
#define AaX MOVL	88(SP), R11
#define AaY MOVL	92(SP), DI
#define AaZ MOVL	AX, R8
#define Aaa SHLQ	CX, R15
#define Aab ADDQ	$-32, R8
#define Aac ADDQ	R10, R8
#define Aad ADJSP $-40
#define Aae ADJSP $40
#define Aaf ANDL	$1, CX
#define Aag BTL	$0, R8
#define Aah CALL Fn278(SB)
#define Aai CMOVLHI	R10, R9
#define Aaj CMPL	CX, $1
#define Aak CMPL	R8, $45
#define Aal CMPL	R9, $9
#define Aam CMPQ	R13, SI
#define Aan INCL	DI
#define Aao JEQ	a5
#define Aap JEQ	aq
#define Aaq JEQ	av
#define Aar JEQ	be
#define Aas JMP	bc
#define Aat JMP	bf
#define Aau JMP	bj
#define Aav JMP	cl
#define Aaw JNE	bd
#define Aax JNE	be
#define Aay JNE	bm
#define Aaz LEAL	4(SI), DI
#define Ab MOVQ AX, (SP)
#define Ab0 MOVL	108(SP), R12
#define Ab1 MOVL	124(SP), R13
#define Ab2 MOVL	124(SP), R8
#define Ab3 MOVL	124(SP), R9
#define Ab4 MOVL	140(SP), R8
#define Ab5 MOVL	144(SP), R8
#define Ab6 MOVL	164(SP), SI
#define Ab7 MOVL	168(SP), DI
#define Ab8 MOVL	172(SP), R10
#define Ab9 MOVL	172(SP), R13
#define AbA JEQ	b6
#define AbB JEQ	b9
#define AbC JEQ	bc
#define AbD JEQ	bs
#define AbE JMP	b7
#define AbF JMP	c5
#define AbG JMP	d8
#define AbH JNE	au
#define AbI JNE	bg
#define AbJ JNE	bi
#define AbK JNE	bn
#define AbL JNE	c8
#define AbM LEAL	12(CX), DI
#define AbN LEAL	4(CX), DI
#define AbO LEAL	8(CX), R9
#define AbP LEAQ	(R8)(R8*1), R8
#define AbQ LEAQ	-1(BX), R13
#define AbR LEAQ	1(R8), R8
#define AbS MOVBLZX	(SI)(DX*1), DX
#define AbT MOVBLZX	(SI)(R9*1), R9
#define AbU MOVBLZX	AL, AX
#define AbV MOVBLZX	CL, CX
#define AbW MOVL	$8, CX
#define AbX MOVL	(DX)(R11*1), R11
#define AbY MOVL	(R11)(DX*1), R11
#define AbZ MOVL	(R9)(DX*1), R9
#define Aba MOVQ	(SI)(R8*1), R9
#define Abb MOVQ	128(SP), R10
#define Abc MOVQ	200(SP), R8
#define Abd MOVQ	232(SP), DI
#define Abe MOVQ	8(SI)(R11*1), DX
#define Abf MOVQ	96(SP), R13
#define Abg MOVQ	AX, R12
#define Abh MOVQ	BX, R10
#define Abi MOVQ	R9, SI
#define Abj MOVQ	SI, 88(SP)
#define Abk MOVQ	Ty5(SB), R8
#define Abl MOVQ	m+0(FP), R9
#define Abm SHRQ	$5, R8
#define Abn ANDL	$1, R10
#define Abo ANDL	$1, SI
#define Abp CALL Hp2(SB)
#define Abq CMPL	R12, $9
#define Abr CMPL	R15, DI
#define Abs CMPL	R9, R8
#define Abt CMPL	SI, $1
#define Abu DECQ	R12
#define Abv JCS	a1
#define Abw JEQ	a3
#define Abx JEQ	a8
#define Aby JEQ	ad
#define Abz JEQ	an
#define Ac CALL	Tbnd(SB)
#define Ac0 BTL	$0, BX
#define Ac1 BTL	$0, R11
#define Ac2 CMPL	DI, $10
#define Ac3 CMPL	R10, $2
#define Ac4 CMPL	R10, $9
#define Ac5 CMPL	R12, R11
#define Ac6 CMPL	R13, DI
#define Ac7 CMPL	R15, R12
#define Ac8 CMPL	R9, $8
#define Ac9 CMPQ	AX, SI
#define AcA MOVL	R9, (SI)(R8*1)
#define AcB MOVL	R9, R11
#define AcC MOVL	l2+16(FP), R13
#define AcD MOVQ	(R9)(R8*1), R10
#define AcE MOVQ	(SI)(R11*1), R12
#define AcF MOVQ	104(SP), R8
#define AcG MOVQ	216(SP), R12
#define AcH MOVQ	432(SP), DX
#define AcI MOVQ	BX, DX
#define AcJ MOVQ	CX, R12
#define AcK MOVQ	R15, BX
#define AcL MOVQ	R8, 168(CX)
#define AcM MOVQ	Ty0(SB), R8
#define AcN MOVQ	Ty1(SB), DI
#define AcO MOVQ	·_consts+48(SB), R9
#define AcP MOVWLZX	(R9)(CX*1), CX
#define AcQ SHLL	$3, R11
#define AcR SHLL	$4, R10
#define AcS SHLQ	$5, R9
#define AcT TESTQ	R12, R12
#define AcU ADDL	$-32, DI
#define AcV ADDQ	$-32, DI
#define AcW ANDL	$1, AX
#define AcX ANDL	$1, R12
#define AcY ANDL	$1, R8
#define AcZ ANDL	$3, R12
#define Aca MOVL	172(SP), R9
#define Acb MOVL	176(SP), DI
#define Acc MOVL	204(SP), R8
#define Acd MOVL	352(SP), R11
#define Ace MOVL	356(SP), R10
#define Acf MOVL	48(SP), R12
#define Acg MOVL	52(SP), DI
#define Ach MOVL	60(SP), R12
#define Aci MOVL	68(SP), DX
#define Acj MOVL	80(SP), SI
#define Ack MOVL	84(SP), R13
#define Acl MOVL	88(SP), BX
#define Acm MOVL	88(SP), R12
#define Acn MOVL	92(SP), DX
#define Aco MOVL	96(SP), DI
#define Acp MOVL	AX, R13
#define Acq MOVL	BX, R9
#define Acr MOVL	CX, R11
#define Acs MOVL	R10, DI
#define Act MOVL	R11, 76(SP)
#define Acu MOVL	R11, SI
#define Acv MOVL	R12, BX
#define Acw MOVL	R12, DI
#define Acx MOVL	R13, 64(SP)
#define Acy MOVL	R8, R12
#define Acz MOVL	R8, R15
#define Ad CALL	Tsig(SB)
#define Ad0 MOVL	DI, R13
#define Ad1 MOVL	DI, l2+16(FP)
#define Ad2 MOVL	DX, 68(SP)
#define Ad3 MOVL	R10, (SI)(R9*1)
#define Ad4 MOVL	R10, R8
#define Ad5 MOVL	R11, 64(AX)
#define Ad6 MOVL	R11, 64(SP)
#define Ad7 MOVL	R11, 72(SP)
#define Ad8 MOVL	R11, R8
#define Ad9 MOVL	R8, 68(SP)
#define AdA LEAL	8(BX), SI
#define AdB LEAQ	-1(BX), DI
#define AdC MOVBLZX	(DX)(SI*1), DX
#define AdD MOVBLZX	(R8)(R11*1), R11
#define AdE MOVBLZX	DL, DX
#define AdF MOVL	$1, R13
#define AdG MOVL	$8, R10
#define AdH MOVL	(CX)(SI*1), DI
#define AdI MOVL	(DX)(DI*1), DI
#define AdJ MOVL	(DX)(R15*1), R15
#define AdK MOVL	(R8)(DX*1), R8
#define AdL MOVL	(R9)(R11*1), R11
#define AdM MOVL	(R9)(R15*1), R15
#define AdN MOVL	(SI)(CX*1), R8
#define AdO MOVL	(SI)(R8*1), R8
#define AdP MOVL	132(SP), R10
#define AdQ MOVL	180(SP), R8
#define AdR MOVL	184(SP), DX
#define AdS MOVL	192(SP), R9
#define AdT MOVL	308(SP), DX
#define AdU MOVL	52(SP), DX
#define AdV MOVL	56(SP), R8
#define AdW MOVL	64(SP), R9
#define AdX MOVL	96(SP), R8
#define AdY MOVL	AX, R11
#define AdZ MOVL	AX, R15
#define Ada CMPQ	R13, R8
#define Adb INCL	R8
#define Adc JEQ	a4
#define Add JEQ	at
#define Ade JEQ	aw
#define Adf JEQ	az
#define Adg JEQ	b1
#define Adh JLS	ae
#define Adi JLS	an
#define Adj JMP	be
#define Adk JMP	bu
#define Adl JMP	c2
#define Adm JMP	c3
#define Adn JMP	d1
#define Ado JNE	b0
#define Adp JNE	b7
#define Adq JNE	ba
#define Adr JNE	bf
#define Ads JNE	bk
#define Adt JNE	bl
#define Adu JNE	bq
#define Adv JNE	bv
#define Adw JNE	bw
#define Adx JNE	bz
#define Ady LEAL	16(BX), BX
#define Adz LEAL	8(AX), R8
#define Ae MOVQ	Ty3(SB), CX
#define Ae0 JEQ	b8
#define Ae1 JLS	ag
#define Ae2 JLS	ap
#define Ae3 JLS	bb
#define Ae4 JMP	bo
#define Ae5 JMP	bq
#define Ae6 JMP	bt
#define Ae7 JMP	ck
#define Ae8 JMP	cp
#define Ae9 JNE	bo
#define AeA MOVQ	·_consts+64(SB), R10
#define AeB NEGQ	DI
#define AeC SHLL	$3, DI
#define AeD ADDL	$4, DI
#define AeE ADDL	$4, R9
#define AeF ADDL	$8, CX
#define AeG ADDL	R10, R8
#define AeH ADDQ	CX, R8
#define AeI ADDQ	CX, SI
#define AeJ ADDQ	R12, SI
#define AeK BSRQ	R8, R8
#define AeL BTL	$0, R12
#define AeM BTL	$0, R15
#define AeN CMPL	R11, $2
#define AeO CMPL	R11, R9
#define AeP CMPL	R13, R11
#define AeQ CMPL	R8, $126
#define AeR CMPL	R8, $47
#define AeS CMPL	R8, $9
#define AeT CMPL	R9, $3
#define AeU CMPQ	R10, DI
#define AeV DECL	R11
#define AeW DECL	R8
#define AeX JCS	a6
#define AeY JEQ	au
#define AeZ JEQ	b7
#define Aea MOVL	R8, 76(SP)
#define Aeb MOVL	R8, 88(SP)
#define Aec MOVL	R8, R13
#define Aed MOVL	R9, 64(AX)
#define Aee MOVL	SI, DX
#define Aef MOVL	l2+16(FP), R15
#define Aeg MOVL	l4+24(FP), BX
#define Aeh MOVQ	(R9)(SI*1), SI
#define Aei MOVQ	(SI)(R8*1), R10
#define Aej MOVQ	184(SP), SI
#define Aek MOVQ	208(SP), R9
#define Ael MOVQ	216(SP), DX
#define Aem MOVQ	224(SP), SI
#define Aen MOVQ	40(AX), R15
#define Aeo MOVQ	48(AX), R15
#define Aep MOVQ	72(SP), SI
#define Aeq MOVQ	8(R8)(SI*1), SI
#define Aer MOVQ	96(SP), R9
#define Aes MOVQ	96(SP), SI
#define Aet MOVQ	DX, R9
#define Aeu MOVQ	R12, 168(AX)
#define Aev MOVQ	R15, 168(AX)
#define Aew MOVQ	R9, R8
#define Aex MOVQ	SI, 168(R9)
#define Aey MOVQ	SI, 72(SP)
#define Aez MOVQ	Ty1(SB), R8
#define Af ADJSP $-24
#define Af0 MOVL	R13, R15
#define Af1 MOVL	R13, R9
#define Af2 MOVL	R15, R10
#define Af3 MOVL	R8, 60(SP)
#define Af4 MOVL	R8, R10
#define Af5 MOVL	R9, 68(SP)
#define Af6 MOVL	R9, SI
#define Af7 MOVL	l1+12(FP), R10
#define Af8 MOVL	l4+24(FP), SI
#define Af9 MOVQ	(R8), CX
#define AfA MOVL	164(SP), R10
#define AfB MOVL	172(SP), R12
#define AfC MOVL	180(SP), R9
#define AfD MOVL	196(SP), R11
#define AfE MOVL	196(SP), R8
#define AfF MOVL	196(SP), R9
#define AfG MOVL	48(SP), DI
#define AfH MOVL	48(SP), R13
#define AfI MOVL	60(SP), SI
#define AfJ MOVL	64(AX), R10
#define AfK MOVL	68(SP), R12
#define AfL MOVL	72(SP), BX
#define AfM MOVL	72(SP), DI
#define AfN MOVL	72(SP), R8
#define AfO MOVL	80(SP), R13
#define AfP MOVL	84(SP), CX
#define AfQ MOVL	88(SP), DI
#define AfR MOVL	92(SP), R11
#define AfS MOVL	96(SP), R10
#define AfT MOVL	DI, R10
#define AfU MOVL	DI, R12
#define AfV MOVL	DX, R8
#define AfW MOVL	R10, 68(SP)
#define AfX MOVL	R10, 92(SP)
#define AfY MOVL	R12, R9
#define AfZ MOVL	R13, R10
#define Afa JNE	bp
#define Afb JNE	bu
#define Afc JNE	c4
#define Afd JNE	ce
#define Afe JNE	ci
#define Aff LEAL	16(AX), R8
#define Afg MOVBLZX	(CX)(SI*1), SI
#define Afh MOVBLZX	(R9)(R8*1), R9
#define Afi MOVBLZX	R11B, R11
#define Afj MOVL	$2, AX
#define Afk MOVL	(DI)(DX*1), DI
#define Afl MOVL	(DX)(R10*1), R10
#define Afm MOVL	(DX)(R13*1), R13
#define Afn MOVL	(R8)(DX*1), R9
#define Afo MOVL	(R9)(R10*1), R10
#define Afp MOVL	(SI)(CX*1), CX
#define Afq MOVL	(SI)(R12*1), R12
#define Afr MOVL	104(SP), DX
#define Afs MOVL	104(SP), R8
#define Aft MOVL	108(SP), DX
#define Afu MOVL	112(SP), R9
#define Afv MOVL	128(SP), DI
#define Afw MOVL	128(SP), R10
#define Afx MOVL	128(SP), R8
#define Afy MOVL	140(SP), R10
#define Afz MOVL	164(SP), DI
#define Ag ADJSP $24
#define Ag0 JMP	cz
#define Ag1 JNE	b2
#define Ag2 JNE	bb
#define Ag3 JNE	bc
#define Ag4 JNE	bh
#define Ag5 JNE	br
#define Ag6 JNE	bs
#define Ag7 JNE	bx
#define Ag8 JNE	c2
#define Ag9 JNE	cg
#define AgA ANDL	$1, R11
#define AgB ANDL	$3, R10
#define AgC ANDL	$31, R11
#define AgD BTL	$0, DI
#define AgE CMPL	CX, $131071
#define AgF CMPL	CX, $196606
#define AgG CMPL	CX, $96
#define AgH CMPL	DI, $1
#define AgI CMPL	R11, R8
#define AgJ CMPL	R15, $1
#define AgK CMPL	R8, $95
#define AgL CMPL	R9, $2
#define AgM DECL	R12
#define AgN DECQ	R10
#define AgO INCL	R13
#define AgP JCS	ab
#define AgQ JEQ	ax
#define AgR JEQ	ba
#define AgS JEQ	bb
#define AgT JEQ	bh
#define AgU JGE	aa
#define AgV JLS	ao
#define AgW JLS	aq
#define AgX JMP	br
#define AgY JMP	cd
#define AgZ JMP	ch
#define Aga MOVQ	(SI), R8
#define Agb MOVQ	104(SP), R15
#define Agc MOVQ	200(SP), DX
#define Agd MOVQ	224(SP), CX
#define Age MOVQ	264(SP), DI
#define Agf MOVQ	40(R9), SI
#define Agg MOVQ	400(SP), AX
#define Agh MOVQ	48(R9), SI
#define Agi MOVQ	64(SP), SI
#define Agj MOVQ	72(SP), R10
#define Agk MOVQ	8(R8)(DI*1), DX
#define Agl MOVQ	8(SI)(R10*1), DX
#define Agm MOVQ	96(SP), R10
#define Agn MOVQ	CX, R11
#define Ago MOVQ	DI, 168(CX)
#define Agp MOVQ	DI, AX
#define Agq MOVQ	R10, SI
#define Agr MOVQ	R11, BX
#define Ags MOVQ	R8, R9
#define Agt ORQ	$4, R9
#define Agu SETEQ	R10B
#define Agv SHLQ	CX, DI
#define Agw SHLQ	CX, DX
#define Agx XORL	BX, BX
#define Agy ADDQ	DI, R8
#define Agz ADDQ	R11, SI
#define Ah MOVL BX, 8(SP)
#define Ah0 MOVL	84(SP), R12
#define Ah1 MOVL	AX, 64(SP)
#define Ah2 MOVL	AX, SI
#define Ah3 MOVL	BX, DI
#define Ah4 MOVL	BX, R10
#define Ah5 MOVL	CX, 56(SP)
#define Ah6 MOVL	CX, 92(SP)
#define Ah7 MOVL	CX, l1+12(FP)
#define Ah8 MOVL	DI, SI
#define Ah9 MOVL	DX, 60(SP)
#define AhA MOVL	116(SP), R10
#define AhB MOVL	120(SP), DX
#define AhC MOVL	124(SP), R10
#define AhD MOVL	124(SP), R12
#define AhE MOVL	132(SP), R13
#define AhF MOVL	148(SP), DX
#define AhG MOVL	148(SP), R15
#define AhH MOVL	152(SP), R8
#define AhI MOVL	156(SP), R11
#define AhJ MOVL	164(SP), R11
#define AhK MOVL	168(SP), R12
#define AhL MOVL	176(SP), R10
#define AhM MOVL	184(SP), SI
#define AhN MOVL	188(SP), R10
#define AhO MOVL	188(SP), R12
#define AhP MOVL	228(SP), R10
#define AhQ MOVL	52(SP), R12
#define AhR MOVL	64(SP), CX
#define AhS MOVL	64(SP), R12
#define AhT MOVL	64(SP), SI
#define AhU MOVL	68(SP), DI
#define AhV MOVL	72(SP), DX
#define AhW MOVL	76(SP), R13
#define AhX MOVL	80(SP), DX
#define AhY MOVL	80(SP), R11
#define AhZ MOVL	80(SP), R15
#define Aha JNE	ck
#define Ahb LEAL	-48(R8), R9
#define Ahc LEAL	1(DI), R9
#define Ahd LEAL	1(R9), R10
#define Ahe LEAL	8(BX), CX
#define Ahf LEAQ	(DI)(DI*1), DI
#define Ahg LEAQ	1(DI), DI
#define Ahh MOVB	R9B, (SI)(R8*1)
#define Ahi MOVBLZX	(R8)(R9*1), R9
#define Ahj MOVBLZX	(R8)(SI*1), R8
#define Ahk MOVBLZX	(R9)(R12*1), R12
#define Ahl MOVBLZX	(SI)(R11*1), R11
#define Ahm MOVBLZX	(SI)(R11*1), R12
#define Ahn MOVBLZX	(SI)(R13*1), R13
#define Aho MOVBLZX	(SI)(R9*1), R10
#define Ahp MOVBLZX	R15B, R15
#define Ahq MOVL	$0, (DI)(R9*1)
#define Ahr MOVL	$0, R9
#define Ahs MOVL	(R8)(R9*1), R10
#define Aht MOVL	(R8)(SI*1), R8
#define Ahu MOVL	(R9)(DI*1), DI
#define Ahv MOVL	(SI)(DI*1), R12
#define Ahw MOVL	(SI)(R13*1), R15
#define Ahx MOVL	100(SP), DX
#define Ahy MOVL	108(SP), R9
#define Ahz MOVL	112(SP), R8
#define Ai XORL	CX, CX
#define Ai0 ADDL	$-32, R10
#define Ai1 ADDL	$-48, R8
#define Ai2 ADDL	$8, R8
#define Ai3 ADDQ	$-32, DX
#define Ai4 ADDQ	CX, R9
#define Ai5 ADDQ	R11, R9
#define Ai6 ANDL	$1, R15
#define Ai7 ANDL	$3, R13
#define Ai8 ANDL	$31, R9
#define Ai9 BSRQ	DI, DI
#define AiA MOVQ	208(SP), SI
#define AiB MOVQ	224(SP), DI
#define AiC MOVQ	232(SP), R12
#define AiD MOVQ	232(SP), SI
#define AiE MOVQ	40(AX), R12
#define AiF MOVQ	40(AX), R13
#define AiG MOVQ	48(AX), R12
#define AiH MOVQ	48(AX), R13
#define AiI MOVQ	88(SP), R8
#define AiJ MOVQ	R10, DX
#define AiK MOVQ	R13, 168(AX)
#define AiL MOVQ	R8, 168(SI)
#define AiM MOVQ	Ty5(SB), BX
#define AiN MOVQ	Ty5(SB), R9
#define AiO MOVQ	·_consts+56(SB), R9
#define AiP NEGL	DX
#define AiQ NEGQ	DX
#define AiR NEGQ	R10
#define AiS SETEQ	DIB
#define AiT SETEQ	R8B
#define AiU SHLQ	CX, R10
#define AiV SHLQ	CX, R8
#define AiW SHLQ	CX, R9
#define AiX SHRL	$16, R9
#define AiY TESTQ	DI, DI
#define AiZ ADDL	$-32, DX
#define Aia MOVL	R10, 80(SP)
#define Aib MOVL	R10, 84(SP)
#define Aic MOVL	R11, 48(SP)
#define Aid MOVL	R11, 56(SP)
#define Aie MOVL	R11, 68(SP)
#define Aif MOVL	R11, 84(SP)
#define Aig MOVL	R11, AX
#define Aih MOVL	R11, R10
#define Aii MOVL	R12, 80(SP)
#define Aij MOVL	R12, SI
#define Aik MOVL	R13, BX
#define Ail MOVL	R9, 116(SP)
#define Aim MOVL	R9, R12
#define Ain MOVL	R9, R15
#define Aio MOVL	SI, 60(SP)
#define Aip MOVQ	$0, (DI)(R8*1)
#define Aiq MOVQ	(DI)(SI*1), R9
#define Air MOVQ	(R8)(DI*1), R9
#define Ais MOVQ	(R8), SI
#define Ait MOVQ	(SI)(DI*1), R9
#define Aiu MOVQ	(SI)(R8*1), R13
#define Aiv MOVQ	112(SP), R8
#define Aiw MOVQ	168(AX), R12
#define Aix MOVQ	168(CX), DX
#define Aiy MOVQ	168(SP), SI
#define Aiz MOVQ	200(SP), R10
#define Aj CALL Hp0(SB)
#define Aj0 MOVL	$48, (SI)(CX*1)
#define Aj1 MOVL	(BX)(DX*1), BX
#define Aj2 MOVL	(DI)(R10*1), R10
#define Aj3 MOVL	(DI)(SI*1), CX
#define Aj4 MOVL	(DI)(SI*1), SI
#define Aj5 MOVL	(DX)(R12*1), R12
#define Aj6 MOVL	(R8)(R9*1), R9
#define Aj7 MOVL	(R8)(SI*1), R9
#define Aj8 MOVL	(R9)(AX*1), AX
#define Aj9 MOVL	(R9)(R13*1), R13
#define AjA JHI	ae
#define AjB JLS	aj
#define AjC JLS	ak
#define AjD JLS	al
#define AjE JLS	aw
#define AjF JLS	ay
#define AjG JLS	b2
#define AjH JLS	bd
#define AjI JLS	bg
#define AjJ JLS	cj
#define AjK JMP	cc
#define AjL JMP	eg
#define AjM JNE	by
#define AjN JNE	c7
#define AjO JNE	ca
#define AjP JNE	cq
#define AjQ LEAL	-1(R9), CX
#define AjR LEAL	-48(CX), DX
#define AjS LEAL	1(R11), R12
#define AjT LEAL	12(BX), R9
#define AjU LEAL	16(BX), CX
#define AjV LEAL	4(R11), R11
#define AjW LEAL	8(CX), DI
#define AjX LEAQ	-1(R10), R9
#define AjY MOVL	$0, R10
#define AjZ MOVL	$3, AX
#define Aja CALL Fn189(SB)
#define Ajb CMPL	DI, R9
#define Ajc CMPL	DX, $10
#define Ajd CMPL	R10, $3
#define Aje CMPL	R13, R12
#define Ajf CMPL	R8, $4
#define Ajg CMPL	R8, $42
#define Ajh CMPL	R8, $43
#define Aji CMPL	R9, $10
#define Ajj CMPQ	DI, R9
#define Ajk CMPQ	R10, R9
#define Ajl CMPQ	R12, R8
#define Ajm DECL	DX
#define Ajn JCC	aa
#define Ajo JCC	cs
#define Ajp JCS	ac
#define Ajq JCS	ah
#define Ajr JEQ	bq
#define Ajs JEQ	bu
#define Ajt JEQ	bv
#define Aju JEQ	bw
#define Ajv JEQ	by
#define Ajw JEQ	bz
#define Ajx JEQ	cc
#define Ajy JGE	a5
#define Ajz JGE	bj
#define Ak MOVQ 16(SP), AX
#define Ak0 MOVL	R8, (SI)(R11*1)
#define Ak1 MOVL	R9, 76(SP)
#define Ak2 MOVL	R9, 92(SP)
#define Ak3 MOVL	SI, (DX)(CX*1)
#define Ak4 MOVL	SI, (R9)(R8*1)
#define Ak5 MOVL	SI, 68(SP)
#define Ak6 MOVL	SI, 72(SP)
#define Ak7 MOVL	SI, AX
#define Ak8 MOVL R9, 28(SP)
#define Ak9 MOVLQSX	(R11), R11
#define AkA MOVL	52(SP), SI
#define AkB MOVL	64(AX), R8
#define AkC MOVL	72(SP), R12
#define AkD MOVL	92(SP), R15
#define AkE MOVL	92(SP), SI
#define AkF MOVL	AX, 88(SP)
#define AkG MOVL	BX, R11
#define AkH MOVL	CX, R15
#define AkI MOVL	DI, (SI)(DX*1)
#define AkJ MOVL	DI, 60(SP)
#define AkK MOVL	DI, 80(SP)
#define AkL MOVL	DX, 64(SP)
#define AkM MOVL	DX, AX
#define AkN MOVL	DX, DI
#define AkO MOVL	DX, R11
#define AkP MOVL	R10, 60(SP)
#define AkQ MOVL	R11, 52(SP)
#define AkR MOVL	R11, 60(SP)
#define AkS MOVL	R11, 80(SP)
#define AkT MOVL	R11, R13
#define AkU MOVL	R11, R9
#define AkV MOVL	R12, 60(SP)
#define AkW MOVL	R13, 108(SP)
#define AkX MOVL	R13, 68(SP)
#define AkY MOVL	R13, DX
#define AkZ MOVL	R15, DI
#define Aka MOVL	(SI)(R11*1), R11
#define Akb MOVL	100(SP), AX
#define Akc MOVL	100(SP), CX
#define Akd MOVL	104(SP), AX
#define Ake MOVL	104(SP), R10
#define Akf MOVL	108(SP), DI
#define Akg MOVL	108(SP), R11
#define Akh MOVL	116(SP), AX
#define Aki MOVL	116(SP), DI
#define Akj MOVL	124(SP), DX
#define Akk MOVL	136(SP), R8
#define Akl MOVL	148(SP), R9
#define Akm MOVL	156(SP), CX
#define Akn MOVL	160(SP), R8
#define Ako MOVL	164(SP), R15
#define Akp MOVL	188(SP), CX
#define Akq MOVL	192(SP), DI
#define Akr MOVL	212(SP), R9
#define Aks MOVL	296(SP), CX
#define Akt MOVL	300(SP), AX
#define Aku MOVL	336(SP), DI
#define Akv MOVL	336(SP), DX
#define Akw MOVL	340(SP), SI
#define Akx MOVL	48(SP), R11
#define Aky MOVL	48(SP), R9
#define Akz MOVL	52(SP), R11
#define Al MOVQ BX, 8(SP)
#define Al0 SHLQ	$4, R11
#define Al1 SHLQ	$4, R13
#define Al2 SHLQ	CX, R13
#define Al3 SHRL	$8, R8
#define Al4 SHRL	CX, R8
#define Al5 SHRQ	$5, SI
#define Al6 TESTQ	CX, CX
#define Al7 ADDL	$-4, SI
#define Al8 ADDL	$-9, R9
#define Al9 ADDL	$1160, BX
#define AlA MOVQ	CX, (DX)(R8*1)
#define AlB MOVQ	DI, 168(DX)
#define AlC MOVQ	DI, R10
#define AlD MOVQ	DI, R12
#define AlE MOVQ	DX, R8
#define AlF MOVQ	R12, DX
#define AlG MOVQ	R15, 168(CX)
#define AlH MOVQ	R8, 112(SP)
#define AlI MOVQ	R8, 192(SP)
#define AlJ MOVQ	R9, (SI)(R8*1)
#define AlK MOVQ	SI, R13
#define AlL MOVQ	Ty2(SB), DI
#define AlM MOVQ	·_consts(SB), R10
#define AlN MOVQ	·_consts+48(SB), R15
#define AlO MOVQ	·_consts+56(SB), DX
#define AlP MOVQ	·_consts+56(SB), R10
#define AlQ MOVQ	·_consts+56(SB), R15
#define AlR MOVQ	·_consts+8(SB), CX
#define AlS MOVW	R10, (SI)(R9*1)
#define AlT MOVWLZX	(R9)(R8*1), R8
#define AlU MOVWLZX	(R9)(SI*1), R10
#define AlV SETNE	R8B
#define AlW SHLL	$2, CX
#define AlX SHLL	$3, SI
#define AlY SHLL	$5, R8
#define AlZ SHLL	CX, R8
#define Ala MOVLQSX	(R13), R13
#define Alb MOVLQSX	R8, DX
#define Alc MOVQ	(DI)(SI*1), AX
#define Ald MOVQ	(DI), SI
#define Ale MOVQ	(R8)(SI*1), R13
#define Alf MOVQ	(R9)(DI*1), R10
#define Alg MOVQ	(SI)(R10*1), R10
#define Alh MOVQ	152(SP), DX
#define Ali MOVQ	160(SP), DI
#define Alj MOVQ	176(SP), CX
#define Alk MOVQ	192(SP), CX
#define All MOVQ	216(SP), R13
#define Alm MOVQ	232(SP), R8
#define Aln MOVQ	256(SP), R8
#define Alo MOVQ	32(DX), DI
#define Alp MOVQ	32(DX), R8
#define Alq MOVQ	344(SP), R9
#define Alr MOVQ	384(SP), R13
#define Als MOVQ	40(CX), R15
#define Alt MOVQ	40(CX), R8
#define Alu MOVQ	448(SP), SI
#define Alv MOVQ	48(CX), R15
#define Alw MOVQ	48(CX), R8
#define Alx MOVQ	8(R9)(R8*1), DX
#define Aly MOVQ	80(SP), BX
#define Alz MOVQ	BX, R12
#define Am MOVL CX, 12(SP)
#define Am0 LEAQ	(SI)(DX*1), CX
#define Am1 LEAQ	-1(R12), DX
#define Am2 LEAQ	1(R10), R10
#define Am3 MOVB	CL, (SI)(R8*1)
#define Am4 MOVB	SIB, (CX)(DX*1)
#define Am5 MOVBLZX	(CX)(DX*1), DX
#define Am6 MOVBLZX	(CX)(DX*1), SI
#define Am7 MOVBLZX	(CX)(R9*1), R9
#define Am8 MOVBLZX	(R10)(R8*1), R10
#define Am9 MOVBLZX	(R9)(SI*1), SI
#define AmA CMPL	R12, CX
#define AmB CMPL	R13, R9
#define AmC CMPL	R15, R13
#define AmD CMPL	R8, $2
#define AmE CMPL	R8, R11
#define AmF CMPL	R9, DI
#define AmG CMPL	R9, R12
#define AmH CMPQ	BX, R9
#define AmI CMPQ	CX, BX
#define AmJ CMPQ	R11, R10
#define AmK CMPQ	R13, R12
#define AmL LEAL	-8(DI), SI
#define AmM LEAL	1(R11), R9
#define AmN LEAL	12(BX), R10
#define AmO LEAL	12(R8), R9
#define AmP LEAL	15(R8), R9
#define AmQ LEAL	16(BX), R12
#define AmR LEAL	4(BX), R9
#define AmS LEAL	4(CX), R8
#define AmT LEAL	4(CX), R9
#define AmU LEAL	4(DI), DI
#define AmV LEAL	4(DI), DX
#define AmW LEAL	4(R9), R9
#define AmX LEAL	8(SI), R8
#define AmY LEAQ	(CX)(DI*1), R8
#define AmZ LEAQ	(R10)(R10*1), R10
#define Ama ADDL	$2, CX
#define Amb ADDL	$4, R11
#define Amc ADDL	$8, SI
#define Amd ADDL	R11, R11
#define Ame ADDQ	$-32, R10
#define Amf ADDQ	R11, CX
#define Amg ADDQ	R11, R8
#define Amh ADDQ	R13, R9
#define Ami ANDL	$1, DI
#define Amj ANDL	$1, R9
#define Amk ANDL	$7, CX
#define Aml CALL Fn23(SB)
#define Amm CMPL	AX, DI
#define Amn CMPL	AX, R11
#define Amo CMPL	CX, $2
#define Amp CMPL	CX, $63
#define Amq CMPL	DI, $9
#define Amr CMPL	DI, R11
#define Ams CMPL	R10, DI
#define Amt CMPL	R10, R11
#define Amu CMPL	R10, R8
#define Amv CMPL	R11, CX
#define Amw CMPL	R11, DX
#define Amx CMPL	R11, R10
#define Amy CMPL	R11, R12
#define Amz CMPL	R12, $8
#define An MOVL	l0+8(FP), BX
#define An0 MOVL	156(SP), SI
#define An1 MOVL	160(SP), DX
#define An2 MOVL	164(SP), BX
#define An3 MOVL	172(SP), R11
#define An4 MOVL	172(SP), R8
#define An5 MOVL	180(SP), SI
#define An6 MOVL	184(SP), DI
#define An7 MOVL	184(SP), R10
#define An8 MOVL	184(SP), R15
#define An9 MOVL	196(SP), DX
#define AnA MOVL	(SI)(R10*1), R11
#define AnB MOVL	(SI)(R12*1), R9
#define AnC MOVL	(SI)(R9*1), R10
#define AnD MOVL	(SI)(R9*1), R9
#define AnE MOVL	(SI)(R9*1), SI
#define AnF MOVL	100(SP), R9
#define AnG MOVL	104(SP), R13
#define AnH MOVL	104(SP), R9
#define AnI MOVL	116(SP), R12
#define AnJ MOVL	116(SP), R13
#define AnK MOVL	120(SP), DI
#define AnL MOVL	120(SP), R8
#define AnM MOVL	124(SP), CX
#define AnN MOVL	132(SP), CX
#define AnO MOVL	136(SP), AX
#define AnP MOVL	136(SP), R11
#define AnQ MOVL	140(SP), R11
#define AnR MOVL	140(SP), R15
#define AnS MOVL	144(SP), CX
#define AnT MOVL	148(SP), DI
#define AnU MOVL	152(SP), R10
#define AnV MOVL	152(SP), R13
#define AnW MOVL	156(SP), R12
#define AnX MOVL	156(SP), R13
#define AnY MOVL	156(SP), R15
#define AnZ MOVL	156(SP), R9
#define Ana MOVBLZX	(SI)(R10*1), R11
#define Anb MOVBLZX	R8B, DX
#define Anc MOVL	$0, (DX)(R8*1)
#define And MOVL	$0, R15
#define Ane MOVL	$2, CX
#define Anf MOVL	$2, DX
#define Ang MOVL	$255, CX
#define Anh MOVL	$48, (SI)(DI*1)
#define Ani MOVL	$8, DI
#define Anj MOVL	$8, R11
#define Ank MOVL	(CX)(R11*1), CX
#define Anl MOVL	(DI)(R11*1), R11
#define Anm MOVL	(DX)(CX*1), SI
#define Ann MOVL	(R10)(DX*1), R11
#define Ano MOVL	(R12)(R9*1), R12
#define Anp MOVL	(R8)(AX*1), AX
#define Anq MOVL	(R8)(BX*1), BX
#define Anr MOVL	(R8)(CX*1), CX
#define Ans MOVL	(R8)(R13*1), R13
#define Ant MOVL	(R9)(R12*1), R12
#define Anu MOVL	(R9)(SI*1), R10
#define Anv MOVL	(SI)(BX*1), BX
#define Anw MOVL	(SI)(CX*1), DI
#define Anx MOVL	(SI)(DI*1), R9
#define Any MOVL	(SI)(DX*1), BX
#define Anz MOVL	(SI)(DX*1), R9
#define Ao MOVL	l1+12(FP), CX
#define Ao0 MOVL	R12, 96(SP)
#define Ao1 MOVL	R13, 84(SP)
#define Ao2 MOVL	R13, AX
#define Ao3 MOVL	R13, R11
#define Ao4 MOVL	R13, R12
#define Ao5 MOVL	R13, R8
#define Ao6 MOVL	R13, SI
#define Ao7 MOVL	R15, (R8)(DX*1)
#define Ao8 MOVL	R15, 100(SP)
#define Ao9 MOVL	R15, SI
#define AoA MOVL	AX, (SI)(R8*1)
#define AoB MOVL	AX, 104(SP)
#define AoC MOVL	AX, 160(SP)
#define AoD MOVL	AX, R9
#define AoE MOVL	BX, (SI)(DX*1)
#define AoF MOVL	BX, R12
#define AoG MOVL	BX, R8
#define AoH MOVL	CX, 84(SP)
#define AoI MOVL	DI, 152(SP)
#define AoJ MOVL	DI, AX
#define AoK MOVL	DX, 92(SP)
#define AoL MOVL	DX, R12
#define AoM MOVL	DX, R13
#define AoN MOVL	R10, (R9)(R8*1)
#define AoO MOVL	R10, 100(SP)
#define AoP MOVL	R10, 112(SP)
#define AoQ MOVL	R10, 120(SP)
#define AoR MOVL	R10, 176(SP)
#define AoS MOVL	R10, 52(SP)
#define AoT MOVL	R10, 56(SP)
#define AoU MOVL	R10, 88(SP)
#define AoV MOVL	R11, 152(SP)
#define AoW MOVL	R12, (DX)(SI*1)
#define AoX MOVL	R12, 132(SP)
#define AoY MOVL	R12, 88(SP)
#define AoZ MOVL	R12, 92(SP)
#define Aoa MOVL	200(SP), DI
#define Aob MOVL	200(SP), R13
#define Aoc MOVL	224(SP), R8
#define Aod MOVL	232(SP), DI
#define Aoe MOVL	248(SP), AX
#define Aof MOVL	256(SP), CX
#define Aog MOVL	260(SP), R9
#define Aoh MOVL	308(SP), R13
#define Aoi MOVL	328(SP), R10
#define Aoj MOVL	344(SP), R12
#define Aok MOVL	348(SP), DI
#define Aol MOVL	56(SP), BX
#define Aom MOVL	56(SP), R11
#define Aon MOVL	60(SP), AX
#define Aoo MOVL	64(AX), R9
#define Aop MOVL	64(SP), R10
#define Aoq MOVL	64(SP), R13
#define Aor MOVL	76(SP), CX
#define Aos MOVL	76(SP), DX
#define Aot MOVL	76(SP), R12
#define Aou MOVL	76(SP), SI
#define Aov MOVL	88(SP), AX
#define Aow MOVL	88(SP), DX
#define Aox MOVL	88(SP), R13
#define Aoy MOVL	88(SP), R9
#define Aoz MOVL	96(SP), SI
#define Ap CALL	SI
#define Ap0 MOVQ	DX, DI
#define Ap1 MOVQ	R9, 96(SP)
#define Ap2 MOVQ	R9, DI
#define Ap3 MOVQ	SI, (R9)(R8*1)
#define Ap4 MOVQ	SI, 208(SP)
#define Ap5 MOVQ	SI, 80(SP)
#define Ap6 MOVQ	l4+40(FP), R8
#define Ap7 MOVQ	m+0(FP), DI
#define Ap8 MOVQ	m+0(FP), R10
#define Ap9 MOVQ	·_consts+48(SB), R10
#define ApA MOVQ	192(SP), R8
#define ApB MOVQ	200(SP), CX
#define ApC MOVQ	200(SP), R11
#define ApD MOVQ	216(SP), BX
#define ApE MOVQ	216(SP), R8
#define ApF MOVQ	248(SP), SI
#define ApG MOVQ	264(SP), R11
#define ApH MOVQ	32(CX), DI
#define ApI MOVQ	32(CX), R8
#define ApJ MOVQ	40(CX), DI
#define ApK MOVQ	40(CX), SI
#define ApL MOVQ	40(SI), R8
#define ApM MOVQ	416(SP), DX
#define ApN MOVQ	440(SP), R11
#define ApO MOVQ	448(SP), R9
#define ApP MOVQ	48(CX), DI
#define ApQ MOVQ	48(CX), SI
#define ApR MOVQ	48(SI), R8
#define ApS MOVQ	64(SP), R8
#define ApT MOVQ	8(DI)(R9*1), DI
#define ApU MOVQ	8(R15)(SI*1), SI
#define ApV MOVQ	8(R9)(DI*1), DX
#define ApW MOVQ	8(SI)(DI*1), SI
#define ApX MOVQ	80(SP), R8
#define ApY MOVQ	CX, 104(SP)
#define ApZ MOVQ	DX, 416(SP)
#define Apa MOVL	R8, (SI)(R9*1)
#define Apb MOVL	R8, 52(SP)
#define Apc MOVL	R8, 84(SP)
#define Apd MOVL	R9, (SI)(DI*1)
#define Ape MOVL	R9, 56(SP)
#define Apf MOVL	R9, 60(SP)
#define Apg MOVL	R9, 72(SP)
#define Aph MOVL	R9, 96(SP)
#define Api MOVL	SI, (R9)(DI*1)
#define Apj MOVL	SI, 64(AX)
#define Apk MOVL	SI, R11
#define Apl MOVL	SI, R9
#define Apm MOVL	l2+16(FP), DX
#define Apn MOVL	l2+16(FP), R8
#define Apo MOVL	l4+24(FP), R8
#define App MOVL	l5+28(FP), SI
#define Apq MOVLQSX	(CX), CX
#define Apr MOVLQSX	(R10), R10
#define Aps MOVLQSX	DI, DX
#define Apt MOVLQSX l4+24(FP), R8
#define Apu MOVQ	$0, (CX)(SI*1)
#define Apv MOVQ	(SI)(DI*1), AX
#define Apw MOVQ	(SI)(R8*1), R12
#define Apx MOVQ	104(SP), CX
#define Apy MOVQ	144(SP), R8
#define Apz MOVQ	192(SP), DI
#define Aq SHLQ	$4, SI
#define Aq0 CMPL	DX, R15
#define Aq1 CMPL	R10, R9
#define Aq2 CMPL	R10, SI
#define Aq3 CMPL	R11, AX
#define Aq4 CMPL	R12, $2
#define Aq5 CMPL	R12, $3
#define Aq6 CMPL	R12, $32
#define Aq7 CMPL	R12, DI
#define Aq8 CMPL	R12, R10
#define Aq9 CMPL	R12, R9
#define AqA ADDL	$4, R8
#define AqB ADDL	$4, SI
#define AqC ADDL	$65539, R9
#define AqD ADDL	$8, AX
#define AqE ADDL	R10, R9
#define AqF ADDL	R9, R8
#define AqG ADDQ	DX, R8
#define AqH ADDQ	DX, R9
#define AqI ADDQ	R15, DI
#define AqJ ADDQ	SI, AX
#define AqK ANDL	$1, BX
#define AqL ANDL	$1, DX
#define AqM ANDL	$15, R15
#define AqN ANDL	$3, R8
#define AqO BSRQ	DX, DX
#define AqP BTL	$0, AX
#define AqQ CALL Fn424(SB)
#define AqR CALL ·Fn259(SB)
#define AqS CMOVLCS	R10, R9
#define AqT CMPL	CX, $110
#define AqU CMPL	CX, R13
#define AqV CMPL	DI, BX
#define AqW CMPL	DI, CX
#define AqX CMPL	DI, DX
#define AqY CMPL	DX, $32
#define AqZ CMPL	DX, $9
#define Aqa MOVQ	·_consts+8(SB), DI
#define Aqb MOVQ AX, ret+0(FP)
#define Aqc MOVW	R12, (R8)(R11*1)
#define Aqd MOVWLZX	(DX)(R11*1), R11
#define Aqe MOVWLZX	(DX)(R12*1), R12
#define Aqf MOVWLZX	(R9)(DX*1), DX
#define Aqg MOVWLZX	(R9)(SI*1), SI
#define Aqh NEGL	R10
#define Aqi NEGL	R11
#define Aqj NEGL	SI
#define Aqk ORL	R9, R11
#define Aql SETEQ	SIB
#define Aqm SETHI	R12B
#define Aqn SETNE	SIB
#define Aqo SHLL	$3, CX
#define Aqp SHLL	$3, R12
#define Aqq SHLL	$3, R8
#define Aqr SHLL	CX, R9
#define Aqs SHLQ	$4, R10
#define Aqt SHLQ	$5, R10
#define Aqu SHLQ	CX, R11
#define Aqv SHRL	$8, DI
#define Aqw SHRL	$8, R15
#define Aqx SUBL	R8, SI
#define Aqy SUBL	SI, BX
#define Aqz ADDL	$-10, R8
#define Ar MOVQ	(DX), SI
#define Ar0 MOVL	$1, BX
#define Ar1 MOVL	$1, R12
#define Ar2 MOVL	$2, R9
#define Ar3 MOVL	$22107124, R8
#define Ar4 MOVL	$4, AX
#define Ar5 MOVL	$8, R8
#define Ar6 MOVL	(DI)(R12*1), R12
#define Ar7 MOVL	(DI)(R13*1), R13
#define Ar8 MOVL	(DI)(R15*1), R15
#define Ar9 MOVL	(DI)(R9*1), R8
#define ArA LEAL	8(BX), DI
#define ArB LEAL	8(CX), CX
#define ArC LEAL	8(CX), R12
#define ArD LEAL	8(DI), DI
#define ArE LEAL	8(R8), DX
#define ArF LEAL	8(R9), R9
#define ArG LEAQ	(DX)(DX*1), DX
#define ArH LEAQ	(R8)(DX*1), CX
#define ArI LEAQ	(R8)(SI*1), CX
#define ArJ LEAQ	-1(BX), AX
#define ArK LEAQ	-1(DX), CX
#define ArL LEAQ	-1(SI), BX
#define ArM LEAQ	1(DX), DX
#define ArN MOVBLZX	(R10)(R8*1), R11
#define ArO MOVBLZX	(R11)(R8*1), R11
#define ArP MOVBLZX	(R12)(DX*1), R12
#define ArQ MOVBLZX	(R8)(AX*1), AX
#define ArR MOVBLZX	(R8)(DI*1), DI
#define ArS MOVBLZX	(R8)(DX*1), DX
#define ArT MOVBLZX	(R9)(R10*1), R10
#define ArU MOVBLZX	(R9)(R8*1), R10
#define ArV MOVBLZX	R10B, R11
#define ArW MOVL	$-1, AX
#define ArX MOVL	$-1, DI
#define ArY MOVL	$0, R13
#define ArZ MOVL	$0, R8
#define Ara CMPL	R13, $8
#define Arb CMPL	R15, $3
#define Arc CMPL	R15, R9
#define Ard CMPL	R8, SI
#define Are CMPL	R9, $6
#define Arf CMPL	SI, $32
#define Arg CMPL	SI, $8
#define Arh CMPL	SI, R8
#define Ari CMPQ	BX, R15
#define Arj CMPQ	DI, R8
#define Ark DECQ	R15
#define Arl INCL	(R9)(CX*1)
#define Arm INCL	R15
#define Arn LEAL	(R8)(R11*8), DI
#define Aro LEAL	-8(R8), CX
#define Arp LEAL	-8(SI), R8
#define Arq LEAL	1(R12), R13
#define Arr LEAL	1(R8), R9
#define Ars LEAL	15(BX), R10
#define Art LEAL	24(DI), R8
#define Aru LEAL	4(BX), R10
#define Arv LEAL	4(BX), R8
#define Arw LEAL	4(CX), DX
#define Arx LEAL	40(DI), R8
#define Ary LEAL	44(BX), R10
#define Arz LEAL	48(R13), CX
#define As MOVQ	32(AX), SI
#define As0 MOVL	48(SP), BX
#define As1 MOVL	48(SP), CX
#define As2 MOVL	48(SP), R8
#define As3 MOVL	52(SP), R9
#define As4 MOVL	56(SP), AX
#define As5 MOVL	56(SP), R13
#define As6 MOVL	64(AX), SI
#define As7 MOVL	76(SP), R15
#define As8 MOVL	84(SP), R15
#define As9 MOVL	88(SP), SI
#define AsA MOVL	128(SP), R12
#define AsB MOVL	132(SP), BX
#define AsC MOVL	136(SP), CX
#define AsD MOVL	140(SP), R13
#define AsE MOVL	152(SP), DI
#define AsF MOVL	156(SP), DI
#define AsG MOVL	156(SP), DX
#define AsH MOVL	156(SP), R10
#define AsI MOVL	164(SP), R9
#define AsJ MOVL	168(SP), R10
#define AsK MOVL	168(SP), R11
#define AsL MOVL	176(SP), CX
#define AsM MOVL	176(SP), R8
#define AsN MOVL	180(SP), R12
#define AsO MOVL	196(SP), CX
#define AsP MOVL	204(SP), R10
#define AsQ MOVL	224(SP), R10
#define AsR MOVL	260(SP), R10
#define AsS MOVL	292(SP), SI
#define AsT MOVL	324(SP), R11
#define AsU MOVL	328(SP), AX
#define AsV MOVL	328(SP), R12
#define AsW MOVL	344(SP), R11
#define AsX MOVL	348(SP), R10
#define AsY MOVL	356(SP), R13
#define AsZ MOVL	356(SP), R15
#define Asa MOVL	(DX)(CX*1), DX
#define Asb MOVL	(DX)(CX*1), R9
#define Asc MOVL	(DX)(R9*1), R10
#define Asd MOVL	(R10)(R8*1), R10
#define Ase MOVL	(R12)(DX*1), R12
#define Asf MOVL	(R13)(DX*1), R13
#define Asg MOVL	(R8)(R10*1), R10
#define Ash MOVL	(R9)(DI*1), R10
#define Asi MOVL	(R9)(R8*1), R10
#define Asj MOVL	(SI)(CX*1), BX
#define Ask MOVL	(SI)(DX*1), CX
#define Asl MOVL	(SI)(R10*1), R10
#define Asm MOVL	(SI)(R13*1), R13
#define Asn MOVL	(SI)(R8*1), DI
#define Aso MOVL	(SI)(R8*1), R11
#define Asp MOVL	(SI)(R8*1), SI
#define Asq MOVL	100(SP), DI
#define Asr MOVL	100(SP), R11
#define Ass MOVL	104(SP), BX
#define Ast MOVL	116(SP), DX
#define Asu MOVL	116(SP), R11
#define Asv MOVL	120(SP), AX
#define Asw MOVL	120(SP), R10
#define Asx MOVL	120(SP), R11
#define Asy MOVL	120(SP), R15
#define Asz MOVL	128(SP), AX
#define At MOVLQSX	(SI), SI
#define At0 MOVL	SI, 96(SP)
#define At1 MOVL	SI, R15
#define At2 MOVL	l1+12(FP), R11
#define At3 MOVL	l1+12(FP), R12
#define At4 MOVL	l3+20(FP), R8
#define At5 MOVL SI, 32(SP)
#define At6 MOVLQSX	DX, DX
#define At7 MOVLQSX	R12, R12
#define At8 MOVLQSX	R9, CX
#define At9 MOVLQSX	SI, DX
#define AtA MOVL	R11, 160(SP)
#define AtB MOVL	R11, 88(SP)
#define AtC MOVL	R11, 92(SP)
#define AtD MOVL	R12, (SI)(R11*1)
#define AtE MOVL	R12, 52(SP)
#define AtF MOVL	R12, 84(SP)
#define AtG MOVL	R12, AX
#define AtH MOVL	R13, 104(SP)
#define AtI MOVL	R13, 172(SP)
#define AtJ MOVL	R13, 88(SP)
#define AtK MOVL	R15, 56(SP)
#define AtL MOVL	R15, 84(SP)
#define AtM MOVL	R15, R12
#define AtN MOVL	R8, (DX)(SI*1)
#define AtO MOVL	R8, 124(SP)
#define AtP MOVL	R8, 148(SP)
#define AtQ MOVL	R9, 100(SP)
#define AtR MOVL	R9, 112(SP)
#define AtS MOVL	R9, 120(SP)
#define AtT MOVL	R9, 124(SP)
#define AtU MOVL	R9, 128(SP)
#define AtV MOVL	R9, 140(SP)
#define AtW MOVL	R9, 176(SP)
#define AtX MOVL	R9, 180(SP)
#define AtY MOVL	R9, R13
#define AtZ MOVL	SI, 92(SP)
#define Ata MOVL	96(SP), AX
#define Atb MOVL	AX, 60(SP)
#define Atc MOVL	AX, 72(SP)
#define Atd MOVL	AX, R12
#define Ate MOVL	BX, (SI)(R8*1)
#define Atf MOVL	BX, AX
#define Atg MOVL	BX, DX
#define Ath MOVL	CX, 128(SP)
#define Ati MOVL	CX, 64(AX)
#define Atj MOVL	CX, 68(SP)
#define Atk MOVL	DI, (R8)(R10*1)
#define Atl MOVL	DI, (R8)(R9*1)
#define Atm MOVL	DI, (SI)(R8*1)
#define Atn MOVL	DI, 132(SP)
#define Ato MOVL	DI, 64(AX)
#define Atp MOVL	DI, 72(SP)
#define Atq MOVL	DI, R15
#define Atr MOVL	DX, 108(SP)
#define Ats MOVL	DX, 64(AX)
#define Att MOVL	DX, 96(SP)
#define Atu MOVL	DX, R10
#define Atv MOVL	R10, 172(SP)
#define Atw MOVL	R10, 200(SP)
#define Atx MOVL	R10, 228(SP)
#define Aty MOVL	R10, 72(SP)
#define Atz MOVL	R11, (SI)(R10*1)
#define Au MOVQ	DX, AX
#define Au0 MOVQ	SI, 168(SP)
#define Au1 MOVQ	SI, 224(SP)
#define Au2 MOVQ	SI, 232(SP)
#define Au3 MOVQ	Ty0(SB), R9
#define Au4 MOVQ	Ty2(SB), R8
#define Au5 MOVQ	m+0(FP), R12
#define Au6 MOVQ	·_consts+48(SB), DI
#define Au7 MOVQ	·_consts+64(SB), R9
#define Au8 MOVQ CX, 16(SP)
#define Au9 MOVQ DI, 24(SP)
#define AuA MOVQ	360(SP), R12
#define AuB MOVQ	40(DX), DI
#define AuC MOVQ	40(DX), R12
#define AuD MOVQ	400(SP), R10
#define AuE MOVQ	48(DX), DI
#define AuF MOVQ	48(DX), R12
#define AuG MOVQ	72(SP), DI
#define AuH MOVQ	8(R12)(R8*1), DX
#define AuI MOVQ	8(SI)(R12*1), DX
#define AuJ MOVQ	AX, R10
#define AuK MOVQ	BX, 168(CX)
#define AuL MOVQ	CX, 112(SP)
#define AuM MOVQ	CX, 192(SP)
#define AuN MOVQ	CX, DI
#define AuO MOVQ	DI, 96(SP)
#define AuP MOVQ	R10, (DX)(R11*1)
#define AuQ MOVQ	R10, CX
#define AuR MOVQ	R12, 168(DX)
#define AuS MOVQ	R12, CX
#define AuT MOVQ	R15, CX
#define AuU MOVQ	R8, 168(DX)
#define AuV MOVQ	R8, 184(SP)
#define AuW MOVQ	R8, 256(SP)
#define AuX MOVQ	R9, 168(DX)
#define AuY MOVQ	SI, (R9)(DI*1)
#define AuZ MOVQ	SI, 112(SP)
#define Aua MOVQ	$0, (DX)(CX*1)
#define Aub MOVQ	(CX)(DX*1), CX
#define Auc MOVQ	(DI)(R11*1), CX
#define Aud MOVQ	(DI), CX
#define Aue MOVQ	(R8)(DI*1), AX
#define Auf MOVQ	(R8)(R15*1), R15
#define Aug MOVQ	(R8)(SI*1), R15
#define Auh MOVQ	(R9), SI
#define Aui MOVQ	(SI)(R8*1), AX
#define Auj MOVQ	(SI)(R8*1), DI
#define Auk MOVQ	112(SP), CX
#define Aul MOVQ	112(SP), SI
#define Aum MOVQ	144(SP), SI
#define Aun MOVQ	152(SP), R8
#define Auo MOVQ	168(CX), R8
#define Aup MOVQ	168(SP), R12
#define Auq MOVQ	184(SP), DI
#define Aur MOVQ	192(SP), R15
#define Aus MOVQ	208(SP), R10
#define Aut MOVQ	208(SP), R8
#define Auu MOVQ	216(SP), DI
#define Auv MOVQ	216(SP), R11
#define Auw MOVQ	216(SP), R9
#define Aux MOVQ	232(SP), R9
#define Auy MOVQ	240(SP), CX
#define Auz MOVQ	256(SP), R9
#define Av MOVQ	CX, AX
#define Av0 ANDL	$-8, SI
#define Av1 ANDL	$31, R10
#define Av2 ANDL	$65280, DI
#define Av3 ANDL	$65280, R13
#define Av4 ANDL	R9, R10
#define Av5 BSRQ	R10, R10
#define Av6 CALL Fn15(SB)
#define Av7 CALL Fn168(SB)
#define Av8 CALL Fn195(SB)
#define Av9 CALL Fn205(SB)
#define AvA ADDL	$4, R10
#define AvB ADDL	$65539, DI
#define AvC ADDL	$66, R9
#define AvD ADDL	$7, SI
#define AvE ADDL	$8, BX
#define AvF ADDL	$8, R13
#define AvG ADDL	AX, R12
#define AvH ADDL	DI, CX
#define AvI ADDL	R10, CX
#define AvJ ADDL	R10, R10
#define AvK ADDL	R13, R11
#define AvL ADDL	R9, DI
#define AvM ADDL	SI, BX
#define AvN ADDL	SI, CX
#define AvO ADDL	SI, DX
#define AvP ADDQ	$-63, SI
#define AvQ ADDQ	32(SI), CX
#define AvR ADDQ	CX, BX
#define AvS ADDQ	CX, DX
#define AvT ADDQ	R10, R9
#define AvU ADDQ	R13, R8
#define AvV ADDQ	R13, SI
#define AvW ADDQ	R15, R8
#define AvX ADDQ	R15, SI
#define AvY ADDQ	SI, R11
#define AvZ ANDL	$-8, DI
#define Ava MOVWLZX	(DX)(R10*1), R10
#define Avb MOVWLZX	(DX)(R15*1), R15
#define Avc MOVWLZX	(R10)(R8*1), R10
#define Avd MOVWLZX	(R11)(R8*1), R11
#define Ave MOVWLZX	(R9)(DI*1), DI
#define Avf MOVWLZX	(R9)(R8*1), R9
#define Avg SETCS	DL
#define Avh SETCS	R8B
#define Avi SETEQ	R9B
#define Avj SETHI	SIB
#define Avk SHLL	$3, AX
#define Avl SHLL	$3, R13
#define Avm SHLL	$4, R12
#define Avn SHLQ	$32, CX
#define Avo SHLQ	$32, DI
#define Avp SHLQ	$32, SI
#define Avq SHLQ	$5, R8
#define Avr SHRL	$16, R8
#define Avs SHRL	$3, R9
#define Avt SUBL	R10, R9
#define Avu TESTQ	R15, R15
#define Avv ADDL	$-32, R12
#define Avw ADDL	$-4, R8
#define Avx ADDL	$-9, R10
#define Avy ADDL	$-9, R8
#define Avz ADDL	$4, BX
#define Aw MOVL	l1+12(FP), BX
#define Aw0 CMPL	R9, $4
#define Aw1 CMPL	R9, $5
#define Aw2 CMPL	R9, R15
#define Aw3 CMPL	R9, SI
#define Aw4 CMPL	SI, $9
#define Aw5 CMPL	SI, CX
#define Aw6 CMPL	SI, DI
#define Aw7 CMPL	SI, R13
#define Aw8 CMPQ	BX, R8
#define Aw9 CMPQ	BX, SI
#define AwA CMPL	DX, $6
#define AwB CMPL	DX, $8
#define AwC CMPL	DX, $96
#define AwD CMPL	DX, BX
#define AwE CMPL	DX, CX
#define AwF CMPL	DX, DI
#define AwG CMPL	DX, R11
#define AwH CMPL	R10, $124
#define AwI CMPL	R10, $32
#define AwJ CMPL	R10, AX
#define AwK CMPL	R10, BX
#define AwL CMPL	R10, R15
#define AwM CMPL	R11, $63
#define AwN CMPL	R11, $9
#define AwO CMPL	R11, DI
#define AwP CMPL	R11, SI
#define AwQ CMPL	R12, $47
#define AwR CMPL	R13, DX
#define AwS CMPL	R13, R8
#define AwT CMPL	R15, $2
#define AwU CMPL	R15, $8
#define AwV CMPL	R15, $9
#define AwW CMPL	R15, R10
#define AwX CMPL	R8, $63
#define AwY CMPL	R8, R15
#define AwZ CMPL	R9, $126
#define Awa CALL Fn248(SB)
#define Awb CALL Fn27(SB)
#define Awc CALL Fn342(SB)
#define Awd CALL ·Fn106(SB)
#define Awe CALL ·Fn327(SB)
#define Awf CALL ·Fn403(SB)
#define Awg CMOVLCS	R11, R12
#define Awh CMOVLCS	R11, R13
#define Awi CMOVLCS	R8, R9
#define Awj CMOVLCS	R9, R10
#define Awk CMOVLHI	R9, R12
#define Awl CMPL	AX, $8
#define Awm CMPL	AX, R10
#define Awn CMPL	AX, R15
#define Awo CMPL	CX, $10
#define Awp CMPL	CX, $46
#define Awq CMPL	CX, $69
#define Awr CMPL	CX, $97
#define Aws CMPL	CX, R11
#define Awt CMPL	CX, R15
#define Awu CMPL	CX, R8
#define Awv CMPL	DI, $123
#define Aww CMPL	DI, $3
#define Awx CMPL	DI, R12
#define Awy CMPL	DX, $2
#define Awz CMPL	DX, $4
#define Ax MOVQ	SI, BX
#define Ax0 LEAL	8(DX), CX
#define Ax1 LEAL	8(R10), R10
#define Ax2 LEAL	8(R11), R12
#define Ax3 LEAL	8(R8), SI
#define Ax4 LEAL	8(R9), R10
#define Ax5 LEAQ	(R11)(R11*1), R11
#define Ax6 LEAQ	(R12)(R12*1), R12
#define Ax7 LEAQ	-1(R12), R10
#define Ax8 LEAQ	-1(R12), R8
#define Ax9 LEAQ	-1(R9), DX
#define AxA LEAL	1(R13), R12
#define AxB LEAL	1(R9), R11
#define AxC LEAL	1(R9), R13
#define AxD LEAL	12(BX), R13
#define AxE LEAL	12(CX), R9
#define AxF LEAL	12(DI), R9
#define AxG LEAL	15(BX), R12
#define AxH LEAL	16(AX), BX
#define AxI LEAL	16(AX), CX
#define AxJ LEAL	16(DI), DI
#define AxK LEAL	2(DI), DX
#define AxL LEAL	24(CX), DI
#define AxM LEAL	3(DI), DX
#define AxN LEAL	32(CX), CX
#define AxO LEAL	4(CX), CX
#define AxP LEAL	4(DI), R10
#define AxQ LEAL	4(R15), R15
#define AxR LEAL	4(R8), R9
#define AxS LEAL	40(R8), R9
#define AxT LEAL	44(CX), R8
#define AxU LEAL	6(DI), DX
#define AxV LEAL	8(AX), CX
#define AxW LEAL	8(BX), R11
#define AxX LEAL	8(BX), R8
#define AxY LEAL	8(CX), SI
#define AxZ LEAL	8(DI), R8
#define Axa CMPQ	DX, R8
#define Axb CMPQ	DX, R9
#define Axc CMPQ	R12, DI
#define Axd CMPQ	R12, R13
#define Axe CMPQ	R15, R13
#define Axf CMPQ	SI, R9
#define Axg LEAL	(AX)(R11*1), R12
#define Axh LEAL	(DX)(R13*8), CX
#define Axi LEAL	(R11)(CX*1), R8
#define Axj LEAL	(R11)(R9*8), R12
#define Axk LEAL	(R12)(R12*1), R9
#define Axl LEAL	(R13)(R13*1), R10
#define Axm LEAL	(R15)(R10*1), R9
#define Axn LEAL	(R8)(R8*1), R9
#define Axo LEAL	-16(R8), R9
#define Axp LEAL	-40(R10), SI
#define Axq LEAL	-48(DX), CX
#define Axr LEAL	-48(R10), SI
#define Axs LEAL	-56(R8), DX
#define Axt LEAL	-8(BX), R9
#define Axu LEAL	-8(CX), SI
#define Axv LEAL	-8(R12), R12
#define Axw LEAL	-8(R8), R9
#define Axx LEAL	1(CX), R10
#define Axy LEAL	1(R10), R8
#define Axz LEAL	1(R10), R9
#define Ay MOVQ	m+0(FP), DX
#define Ay0 MOVL	(R8)(DX*1), DX
#define Ay1 MOVL	(R8)(R10*1), R11
#define Ay2 MOVL	(R8)(R11*1), R11
#define Ay3 MOVL	(R8)(R12*1), R12
#define Ay4 MOVL	(R8)(R15*1), R15
#define Ay5 MOVL	(R9)(BX*1), BX
#define Ay6 MOVL	(R9)(DX*1), R10
#define Ay7 MOVL	(R9)(R10*1), SI
#define Ay8 MOVL	(R9)(R12*1), SI
#define Ay9 MOVL	(R9)(SI*1), R9
#define AyA MOVBLZX	DIB, DX
#define AyB MOVBLZX	R12B, R13
#define AyC MOVBLZX	R13B, R13
#define AyD MOVBQSX	(R13), R13
#define AyE MOVL	$0, (CX)(R8*1)
#define AyF MOVL	$0, (CX)(SI*1)
#define AyG MOVL	$0, (R9)(R10*1)
#define AyH MOVL	$0, (R9)(R12*1)
#define AyI MOVL	$0, (SI)(R8*1)
#define AyJ MOVL	$0, AX
#define AyK MOVL	$0, R11
#define AyL MOVL	$0, R12
#define AyM MOVL	$0, SI
#define AyN MOVL	$1, (BX)(DX*1)
#define AyO MOVL	$3, CX
#define AyP MOVL	$4, DI
#define AyQ MOVL	$40, CX
#define AyR MOVL	(CX)(DX*1), CX
#define AyS MOVL	(DI)(R10*1), R11
#define AyT MOVL	(DX)(BX*1), BX
#define AyU MOVL	(DX)(SI*1), DI
#define AyV MOVL	(R10)(SI*1), R11
#define AyW MOVL	(R11)(DI*1), R12
#define AyX MOVL	(R12)(R8*1), R13
#define AyY MOVL	(R13)(AX*1), AX
#define AyZ MOVL	(R8)(DI*1), R10
#define Aya LEAQ	1(R11), R11
#define Ayb LEAQ	1(R12), R12
#define Ayc MOVB	$0, (DX)(R8*1)
#define Ayd MOVB	$0, (R8)(R10*1)
#define Aye MOVB	R10B, (SI)(R9*1)
#define Ayf MOVB	R12B, (DI)(R10*1)
#define Ayg MOVB	R12B, (SI)(R11*1)
#define Ayh MOVB	R12B, (SI)(R9*1)
#define Ayi MOVB	R8B, (SI)(DI*1)
#define Ayj MOVBLZX	(CX)(R10*1), R10
#define Ayk MOVBLZX	(DI)(CX*1), CX
#define Ayl MOVBLZX	(DI)(SI*1), R8
#define Aym MOVBLZX	(DX)(R12*1), R12
#define Ayn MOVBLZX	(R11)(DX*1), R11
#define Ayo MOVBLZX	(R13)(DX*1), R13
#define Ayp MOVBLZX	(R9)(AX*1), AX
#define Ayq MOVBLZX	(R9)(CX*1), CX
#define Ayr MOVBLZX	(R9)(DI*1), DI
#define Ays MOVBLZX	(R9)(SI*1), R9
#define Ayt MOVBLZX	(SI)(CX*1), CX
#define Ayu MOVBLZX	(SI)(R12*1), R13
#define Ayv MOVBLZX	(SI)(R15*1), R15
#define Ayw MOVBLZX	(SI)(R8*1), R10
#define Ayx MOVBLZX	(SI)(R9*1), DI
#define Ayy MOVBLZX	(SI)(R9*1), R8
#define Ayz MOVBLZX	BL, BX
#define Az TESTQ	BX, BX
#define Az0 MOVL	404(SP), BX
#define Az1 MOVL	48(SP), DX
#define Az2 MOVL	48(SP), SI
#define Az3 MOVL	52(SP), R13
#define Az4 MOVL	56(SP), DI
#define Az5 MOVL	60(SP), BX
#define Az6 MOVL	60(SP), CX
#define Az7 MOVL	64(AX), DI
#define Az8 MOVL	64(AX), DX
#define Az9 MOVL	68(SP), SI
#define AzA MOVL	148(SP), CX
#define AzB MOVL	152(SP), R9
#define AzC MOVL	160(SP), CX
#define AzD MOVL	164(SP), R8
#define AzE MOVL	168(SP), R9
#define AzF MOVL	172(SP), CX
#define AzG MOVL	180(SP), CX
#define AzH MOVL	188(SP), R13
#define AzI MOVL	196(SP), R12
#define AzJ MOVL	200(SP), R8
#define AzK MOVL	220(SP), R9
#define AzL MOVL	224(SP), DI
#define AzM MOVL	228(SP), SI
#define AzN MOVL	264(SP), R8
#define AzO MOVL	280(SP), R8
#define AzP MOVL	300(SP), R9
#define AzQ MOVL	304(SP), R10
#define AzR MOVL	308(SP), SI
#define AzS MOVL	312(SP), CX
#define AzT MOVL	316(SP), R15
#define AzU MOVL	328(SP), SI
#define AzV MOVL	332(SP), DI
#define AzW MOVL	332(SP), R13
#define AzX MOVL	348(SP), R15
#define AzY MOVL	352(SP), R8
#define AzZ MOVL	396(SP), AX
#define Aza MOVL	(SI)(AX*1), AX
#define Azb MOVL	(SI)(DI*1), R10
#define Azc MOVL	(SI)(DX*1), DI
#define Azd MOVL	(SI)(R10*1), DX
#define Aze MOVL	(SI)(R10*1), R13
#define Azf MOVL	(SI)(R11*1), R12
#define Azg MOVL	(SI)(R15*1), R15
#define Azh MOVL	(SI)(R8*1), R12
#define Azi MOVL	(SI)(R9*1), CX
#define Azj MOVL	100(SP), R12
#define Azk MOVL	100(SP), R15
#define Azl MOVL	104(SP), DI
#define Azm MOVL	104(SP), R11
#define Azn MOVL	104(SP), SI
#define Azo MOVL	112(SP), BX
#define Azp MOVL	112(SP), R12
#define Azq MOVL	112(SP), SI
#define Azr MOVL	116(SP), R8
#define Azs MOVL	120(SP), R13
#define Azt MOVL	124(SP), AX
#define Azu MOVL	124(SP), BX
#define Azv MOVL	132(SP), R8
#define Azw MOVL	136(SP), DX
#define Azx MOVL	136(SP), R12
#define Azy MOVL	140(SP), BX
#define Azz MOVL	144(SP), DX
#define Ba MOVQ	AX, BX
#define Ba0 MOVL	R12, 64(SP)
#define Ba1 MOVL	R12, 76(SP)
#define Ba2 MOVL	R12, DX
#define Ba3 MOVL	R12, R10
#define Ba4 MOVL	R13, (R8)(R12*1)
#define Ba5 MOVL	R13, 120(SP)
#define Ba6 MOVL	R13, 124(SP)
#define Ba7 MOVL	R13, 168(SP)
#define Ba8 MOVL	R13, 56(SP)
#define Ba9 MOVL	R13, 76(SP)
#define BaA MOVL	DX, 120(SP)
#define BaB MOVL	DX, 56(SP)
#define BaC MOVL	DX, 72(SP)
#define BaD MOVL	DX, R15
#define BaE MOVL	DX, R9
#define BaF MOVL	R10, (DX)(SI*1)
#define BaG MOVL	R10, (R8)(R15*1)
#define BaH MOVL	R10, (SI)(R8*1)
#define BaI MOVL	R10, 104(SP)
#define BaJ MOVL	R10, 108(SP)
#define BaK MOVL	R10, 124(SP)
#define BaL MOVL	R10, 132(SP)
#define BaM MOVL	R10, 140(SP)
#define BaN MOVL	R10, 180(SP)
#define BaO MOVL	R10, 76(SP)
#define BaP MOVL	R11, 104(SP)
#define BaQ MOVL	R11, 112(SP)
#define BaR MOVL	R11, 116(SP)
#define BaS MOVL	R11, 124(SP)
#define BaT MOVL	R11, 128(SP)
#define BaU MOVL	R11, 136(SP)
#define BaV MOVL	R11, 164(SP)
#define BaW MOVL	R11, 168(SP)
#define BaX MOVL	R11, R15
#define BaY MOVL	R12, 120(SP)
#define BaZ MOVL	R12, 180(SP)
#define Baa MOVL	72(SP), AX
#define Bab MOVL	76(SP), BX
#define Bac MOVL	84(SP), DX
#define Bad MOVL	96(SP), R11
#define Bae MOVL	AX, (R8)(R9*1)
#define Baf MOVL	AX, (SI)(CX*1)
#define Bag MOVL	AX, (SI)(DI*1)
#define Bah MOVL	AX, 100(SP)
#define Bai MOVL	AX, 112(SP)
#define Baj MOVL	AX, 120(SP)
#define Bak MOVL	AX, 128(SP)
#define Bal MOVL	AX, 136(SP)
#define Bam MOVL	AX, 148(SP)
#define Ban MOVL	AX, 156(SP)
#define Bao MOVL	AX, 56(SP)
#define Bap MOVL	AX, 68(SP)
#define Baq MOVL	AX, 96(SP)
#define Bar MOVL	BX, 64(SP)
#define Bas MOVL	BX, R15
#define Bat MOVL	BX, l0+8(FP)
#define Bau MOVL	CX, (R9)(SI*1)
#define Bav MOVL	CX, (SI)(R9*1)
#define Baw MOVL	CX, 80(SP)
#define Bax MOVL	DI, 116(SP)
#define Bay MOVL	DI, 92(SP)
#define Baz MOVL	DX, (R9)(R10*1)
#define Bb TESTL	AX, AX
#define Bb0 MOVQ	(R9)(CX*1), CX
#define Bb1 MOVQ	(SI)(DX*1), DI
#define Bb2 MOVQ	(SI)(R10*1), AX
#define Bb3 MOVQ	(SI)(R12*1), R12
#define Bb4 MOVQ	(SI)(R12*1), R13
#define Bb5 MOVQ	(SI)(R9*1), DI
#define Bb6 MOVQ	112(SP), DI
#define Bb7 MOVQ	112(SP), R13
#define Bb8 MOVQ	120(SP), R11
#define Bb9 MOVQ	136(SP), AX
#define BbA MOVL	SI, 180(SP)
#define BbB MOVL	SI, 52(SP)
#define BbC MOVL	SI, 80(SP)
#define BbD MOVL	SI, R10
#define BbE MOVL	SI, R13
#define BbF MOVLQSX	(R12), R12
#define BbG MOVLQSX	DI, DI
#define BbH MOVLQSX	R10, CX
#define BbI MOVLQSX	R10, R10
#define BbJ MOVLQSX	R11, CX
#define BbK MOVLQSX	R11, R11
#define BbL MOVLQSX	R12, CX
#define BbM MOVLQSX	R15, CX
#define BbN MOVLQSX	R15, R15
#define BbO MOVQ	$0, (DI)(R13*1)
#define BbP MOVQ	$0, (DX)(BX*1)
#define BbQ MOVQ	(DI)(SI*1), DI
#define BbR MOVQ	(DI)(SI*1), R15
#define BbS MOVQ	(DI), R8
#define BbT MOVQ	(DX)(SI*1), DI
#define BbU MOVQ	(DX)(SI*1), SI
#define BbV MOVQ	(R10)(DX*1), R10
#define BbW MOVQ	(R10)(R9*1), R11
#define BbX MOVQ	(R12)(R8*1), R13
#define BbY MOVQ	(R12), SI
#define BbZ MOVQ	(R8)(SI*1), R10
#define Bba MOVL	R13, 92(SP)
#define Bbb MOVL	R13, DI
#define Bbc MOVL	R15, (R9)(R10*1)
#define Bbd MOVL	R15, 184(SP)
#define Bbe MOVL	R15, 88(SP)
#define Bbf MOVL	R15, 92(SP)
#define Bbg MOVL	R15, DX
#define Bbh MOVL	R15, R11
#define Bbi MOVL	R8, (R9)(DI*1)
#define Bbj MOVL	R8, (R9)(R12*1)
#define Bbk MOVL	R8, (SI)(R10*1)
#define Bbl MOVL	R8, 112(SP)
#define Bbm MOVL	R8, 144(SP)
#define Bbn MOVL	R8, 160(SP)
#define Bbo MOVL	R8, 72(SP)
#define Bbp MOVL	R8, DX
#define Bbq MOVL	R9, (R8)(R11*1)
#define Bbr MOVL	R9, (SI)(DX*1)
#define Bbs MOVL	R9, 132(SP)
#define Bbt MOVL	R9, 156(SP)
#define Bbu MOVL	R9, 64(SP)
#define Bbv MOVL	R9, 80(SP)
#define Bbw MOVL	R9, 84(SP)
#define Bbx MOVL	R9, DX
#define Bby MOVL	SI, (R11)(CX*1)
#define Bbz MOVL	SI, 140(SP)
#define Bc MOVQ	m+0(FP), CX
#define Bc0 MOVQ	DX, 216(SP)
#define Bc1 MOVQ	R10, 168(CX)
#define Bc2 MOVQ	R10, 96(SP)
#define Bc3 MOVQ	R11, 168(CX)
#define Bc4 MOVQ	R11, R12
#define Bc5 MOVQ	R11, R8
#define Bc6 MOVQ	R11, R9
#define Bc7 MOVQ	R12, 168(CX)
#define Bc8 MOVQ	R13, 384(SP)
#define Bc9 MOVQ	R13, BX
#define BcA MOVQ	40(DX), SI
#define BcB MOVQ	408(SP), R9
#define BcC MOVQ	416(SP), BX
#define BcD MOVQ	448(SP), DX
#define BcE MOVQ	48(CX), R10
#define BcF MOVQ	48(CX), R11
#define BcG MOVQ	48(CX), R12
#define BcH MOVQ	48(DX), R9
#define BcI MOVQ	48(DX), SI
#define BcJ MOVQ	8(R10)(R9*1), DX
#define BcK MOVQ	8(R11)(SI*1), DX
#define BcL MOVQ	8(R13)(R12*1), R12
#define BcM MOVQ	8(R8)(R11*1), DX
#define BcN MOVQ	8(R8)(R9*1), DX
#define BcO MOVQ	8(R9)(SI*1), SI
#define BcP MOVQ	80(SP), SI
#define BcQ MOVQ	96(SP), R12
#define BcR MOVQ	AX, 168(CX)
#define BcS MOVQ	AX, DI
#define BcT MOVQ	BX, CX
#define BcU MOVQ	CX, 168(DX)
#define BcV MOVQ	CX, 208(SP)
#define BcW MOVQ	CX, BX
#define BcX MOVQ	CX, R10
#define BcY MOVQ	DI, 240(SP)
#define BcZ MOVQ	DX, 152(SP)
#define Bca MOVQ	136(SP), R8
#define Bcb MOVQ	136(SP), R9
#define Bcc MOVQ	144(SP), DX
#define Bcd MOVQ	144(SP), R12
#define Bce MOVQ	152(SP), SI
#define Bcf MOVQ	160(SP), DX
#define Bcg MOVQ	160(SP), R8
#define Bch MOVQ	168(AX), R11
#define Bci MOVQ	168(DX), R9
#define Bcj MOVQ	168(SP), R13
#define Bck MOVQ	176(SP), SI
#define Bcl MOVQ	192(SP), R10
#define Bcm MOVQ	200(SP), BX
#define Bcn MOVQ	200(SP), R9
#define Bco MOVQ	208(SP), DX
#define Bcp MOVQ	232(SP), CX
#define Bcq MOVQ	240(SP), DX
#define Bcr MOVQ	248(SP), R9
#define Bcs MOVQ	296(SP), R12
#define Bct MOVQ	32(SI), R9
#define Bcu MOVQ	376(SP), DI
#define Bcv MOVQ	384(SP), DI
#define Bcw MOVQ	40(CX), R10
#define Bcx MOVQ	40(CX), R11
#define Bcy MOVQ	40(CX), R12
#define Bcz MOVQ	40(DX), R9
#define Bd MOVQ	168(AX), BX
#define Bd0 SHLL	$5, R9
#define Bd1 SHLL	$6, AX
#define Bd2 SHLL	$6, R13
#define Bd3 SHLL	CX, R12
#define Bd4 SHLQ	$4, R12
#define Bd5 SHRL	$16, DI
#define Bd6 SHRL	$16, R10
#define Bd7 SHRL	$16, R11
#define Bd8 SHRL	$16, R12
#define Bd9 SHRL	$2, R12
#define BdA MOVW	$0, (SI)(R9*1)
#define BdB MOVW	$4, (SI)(CX*1)
#define BdC MOVW	R10, (SI)(R8*1)
#define BdD MOVWLZX	(AX)(R8*1), AX
#define BdE MOVWLZX	(DX)(R9*1), R9
#define BdF MOVWLZX	(DX)(SI*1), DX
#define BdG MOVWLZX	(DX)(SI*1), SI
#define BdH MOVWLZX	(R10)(DX*1), R10
#define BdI MOVWLZX	(R15)(R8*1), R15
#define BdJ MOVWLZX	(R15)(SI*1), R15
#define BdK MOVWLZX	(R9)(DX*1), R9
#define BdL MOVWLZX	(R9)(R10*1), R10
#define BdM MOVWLZX	(R9)(R13*1), R13
#define BdN MOVWLZX	(R9)(R8*1), R10
#define BdO MOVWLZX	(SI)(R12*1), R12
#define BdP ORL	DI, SI
#define BdQ ORQ	$4, R8
#define BdR ORQ	AX, R8
#define BdS ORQ	R12, R11
#define BdT ORQ	SI, R12
#define BdU SETEQ	R12B
#define BdV SETEQ	R13B
#define BdW SETNE	R9B
#define BdX SHLL	$2, R11
#define BdY SHLL	$5, CX
#define BdZ SHLL	$5, DI
#define Bda MOVQ	R13, CX
#define Bdb MOVQ	R13, DX
#define Bdc MOVQ	R13, SI
#define Bdd MOVQ	R15, (R8)(R13*1)
#define Bde MOVQ	R15, (SI)(DI*1)
#define Bdf MOVQ	R15, R12
#define Bdg MOVQ	R8, 104(SP)
#define Bdh MOVQ	R8, 208(SP)
#define Bdi MOVQ	R8, 216(SP)
#define Bdj MOVQ	R8, 88(SP)
#define Bdk MOVQ	R8, R15
#define Bdl MOVQ	R9, 104(SP)
#define Bdm MOVQ	R9, CX
#define Bdn MOVQ	R9, R10
#define Bdo MOVQ	SI, (DX)(R8*1)
#define Bdp MOVQ	SI, 120(SP)
#define Bdq MOVQ	SI, 144(SP)
#define Bdr MOVQ	SI, 152(SP)
#define Bds MOVQ	SI, 216(SP)
#define Bdt MOVQ	SI, 248(SP)
#define Bdu MOVQ	SI, 256(SP)
#define Bdv MOVQ	Ty1(SB), R15
#define Bdw MOVQ	m+0(FP), R15
#define Bdx MOVQ	·_consts+48(SB), R13
#define Bdy MOVQ	·_consts+64(SB), DI
#define Bdz MOVQ	·_consts+64(SB), SI
#define Be DECQ	BX
#define Be0 ANDL	$3, R15
#define Be1 ANDL	$31, DI
#define Be2 ANDL	$31, R12
#define Be3 ANDL	$63, R12
#define Be4 ANDL	$65280, R11
#define Be5 BSRQ	R12, R12
#define Be6 CALL Fn211(SB)
#define Be7 CALL Fn250(SB)
#define Be8 CALL Fn26(SB)
#define Be9 CALL Fn28(SB)
#define BeA ADDL	(DX)(R11*1), R10
#define BeB ADDL	(R9)(DI*1), SI
#define BeC ADDL	AX, R13
#define BeD ADDL	R10, SI
#define BeE ADDL	R11, R15
#define BeF ADDL	R11, SI
#define BeG ADDL	R12, R11
#define BeH ADDL	R13, AX
#define BeI ADDL	R13, R12
#define BeJ ADDL	R13, R13
#define BeK ADDL	R15, R15
#define BeL ADDQ	$-32, R12
#define BeM ADDQ	CX, R10
#define BeN ADDQ	CX, R13
#define BeO ADDQ	DX, R10
#define BeP ADDQ	R11, DI
#define BeQ ADDQ	R12, R9
#define BeR ADDQ	R8, R13
#define BeS ADDQ	SI, R15
#define BeT ANDL	$-33, CX
#define BeU ANDL	$127, DX
#define BeV ANDL	$15, AX
#define BeW ANDL	$15, DI
#define BeX ANDL	$251, R12
#define BeY ANDL	$251, SI
#define BeZ ANDL	$3, R11
#define Bea SHRL	$3, AX
#define Beb SHRL	$3, R10
#define Bec SHRL	$3, R11
#define Bed SHRL	$3, R12
#define Bee SHRL	$8, R13
#define Bef SHRL	$8, R9
#define Beg SUBL	R12, R11
#define Beh TESTQ	R10, R10
#define Bei TESTQ	R13, R13
#define Bej ADDL	$-10, DI
#define Bek ADDL	$-10, R15
#define Bel ADDL	$-123, DX
#define Bem ADDL	$-123, R11
#define Ben ADDL	$-8, DI
#define Beo ADDL	$-9, R15
#define Bep ADDL	$-91, R9
#define Beq ADDL	$-92, DI
#define Ber ADDL	$12, R10
#define Bes ADDL	$24, BX
#define Bet ADDL	$24, SI
#define Beu ADDL	$4, R15
#define Bev ADDL	$44, SI
#define Bew ADDL	$48, DI
#define Bex ADDL	$48, SI
#define Bey ADDL	$65539, R10
#define Bez ADDL	$8, R15
#define Bf MOVQ	Ty1(SB), BX
#define Bf0 CMPL	R8, $2520
#define Bf1 CMPL	R8, $58
#define Bf2 CMPL	R8, $59
#define Bf3 CMPL	R8, $61
#define Bf4 CMPL	R8, R10
#define Bf5 CMPL	R8, R13
#define Bf6 CMPL	R9, $34
#define Bf7 CMPL	R9, $92
#define Bf8 CMPL	R9, $95
#define Bf9 CMPL	SI, $10
#define BfA CMPL	R10, $32768
#define BfB CMPL	R10, $34
#define BfC CMPL	R10, $4
#define BfD CMPL	R10, $8
#define BfE CMPL	R10, R12
#define BfF CMPL	R10, R13
#define BfG CMPL	R11, $-1
#define BfH CMPL	R11, $10
#define BfI CMPL	R11, $32
#define BfJ CMPL	R11, $35
#define BfK CMPL	R11, $5
#define BfL CMPL	R12, $124
#define BfM CMPL	R12, $42
#define BfN CMPL	R12, R13
#define BfO CMPL	R12, R15
#define BfP CMPL	R13, $2
#define BfQ CMPL	R13, $32768
#define BfR CMPL	R13, AX
#define BfS CMPL	R13, CX
#define BfT CMPL	R13, R10
#define BfU CMPL	R13, SI
#define BfV CMPL	R15, $32
#define BfW CMPL	R15, DX
#define BfX CMPL	R15, R11
#define BfY CMPL	R15, SI
#define BfZ CMPL	R8, $110
#define Bfa CALL Fn288(SB)
#define Bfb CALL Fn32(SB)
#define Bfc CALL Fn407(SB)
#define Bfd CALL Fn73(SB)
#define Bfe CALL ·Fn337(SB)
#define Bff CMOVLCS	DI, SI
#define Bfg CMOVLCS	R10, AX
#define Bfh CMOVLCS	R13, R12
#define Bfi CMOVLCS	R15, R10
#define Bfj CMOVLHI	R12, R11
#define Bfk CMOVLHI	R9, R10
#define Bfl CMOVLHI	R9, R8
#define Bfm CMOVLHI	SI, DI
#define Bfn CMOVLNE	R10, CX
#define Bfo CMPL	AX, $-1
#define Bfp CMPL	AX, $63
#define Bfq CMPL	AX, R13
#define Bfr CMPL	BX, R11
#define Bfs CMPL	CX, $108
#define Bft CMPL	CX, $117
#define Bfu CMPL	CX, $76
#define Bfv CMPL	CX, $78
#define Bfw CMPL	DI, $32768
#define Bfx CMPL	DI, $34
#define Bfy CMPL	DI, $36
#define Bfz CMPL	DI, R15
#define Bg MOVQ	DX, 168(AX)
#define Bg0 LEAL	-93(SI), R9
#define Bg1 LEAL	-97(R8), R9
#define Bg2 LEAL	1(DI), DI
#define Bg3 LEAL	1(DI), R12
#define Bg4 LEAL	1(DX), CX
#define Bg5 LEAL	1(R11), R13
#define Bg6 LEAL	1(R12), R8
#define Bg7 LEAL	1(R12), R9
#define Bg8 LEAL	1(R13), R11
#define Bg9 LEAL	1(R13), R15
#define BgA LEAL	(R11)(R13*1), R15
#define BgB LEAL	(R12)(DI*1), R10
#define BgC LEAL	(R13)(R9*1), DI
#define BgD LEAL	(R15)(R12*8), SI
#define BgE LEAL	(R15)(R15*1), R11
#define BgF LEAL	(R8)(R9*8), BX
#define BgG LEAL	(R9)(R9*2), R9
#define BgH LEAL	(SI)(SI*2), CX
#define BgI LEAL	-16(DI), R8
#define BgJ LEAL	-16(R9), R10
#define BgK LEAL	-24(SI), R8
#define BgL LEAL	-32(DI), CX
#define BgM LEAL	-32(R10), AX
#define BgN LEAL	-33(DX), SI
#define BgO LEAL	-4(DX), DX
#define BgP LEAL	-45(R9), R10
#define BgQ LEAL	-48(R10), CX
#define BgR LEAL	-48(R8), R10
#define BgS LEAL	-48(R9), SI
#define BgT LEAL	-52(R8), R13
#define BgU LEAL	-58(DX), SI
#define BgV LEAL	-60(R8), BX
#define BgW LEAL	-65(R8), R9
#define BgX LEAL	-8(R10), CX
#define BgY LEAL	-8(R8), R10
#define BgZ LEAL	-8(R9), R10
#define Bga CMPL	SI, $15
#define Bgb CMPL	SI, $39
#define Bgc CMPL	SI, $63
#define Bgd CMPQ	BX, R11
#define Bge CMPQ	R10, R11
#define Bgf CMPQ	R11, R9
#define Bgg CMPQ	R13, R10
#define Bgh CMPQ	R13, R9
#define Bgi CMPQ	R8, R11
#define Bgj DECL	(DX)(SI*1)
#define Bgk DECQ	168(CX)
#define Bgl IMUL3L	$28, R9, CX
#define Bgm INCL	(R9)(R8*1)
#define Bgn INCL	(R9)(SI*1)
#define Bgo LEAL	(AX)(R12*1), DX
#define Bgp LEAL	(AX)(R8*1), BX
#define Bgq LEAL	(DI)(DI*1), R10
#define Bgr LEAL	(DI)(R12*1), DI
#define Bgs LEAL	(DX)(SI*1), BX
#define Bgt LEAL	(R10)(DX*1), R8
#define Bgu LEAL	(R10)(R11*1), R9
#define Bgv LEAL	(R10)(R12*8), DI
#define Bgw LEAL	(R10)(R9*1), R8
#define Bgx LEAL	(R11)(DX*1), R13
#define Bgy LEAL	(R11)(DX*8), SI
#define Bgz LEAL	(R11)(R11*1), R8
#define Bh MOVL DI, 16(SP)
#define Bh0 LEAL	8(DI), R12
#define Bh1 LEAL	8(DI), R9
#define Bh2 LEAL	8(R13), R10
#define Bh3 LEAL	8(R9), R13
#define Bh4 LEAL	8(SI), SI
#define Bh5 LEAL	9(R8), DX
#define Bh6 LEAL	9(R8), SI
#define Bh7 LEAQ	(DX)(SI*1), CX
#define Bh8 LEAQ	(R11)(SI*1), R8
#define Bh9 LEAQ	-1(DI), DX
#define BhA LEAL	36(R8), R10
#define BhB LEAL	36(R8), R11
#define BhC LEAL	36(R9), R10
#define BhD LEAL	4(DX), R8
#define BhE LEAL	4(R12), AX
#define BhF LEAL	4(R8), R8
#define BhG LEAL	42(BX), R11
#define BhH LEAL	42(R9), R11
#define BhI LEAL	44(CX), DI
#define BhJ LEAL	44(R11), SI
#define BhK LEAL	44(R12), AX
#define BhL LEAL	44(R12), CX
#define BhM LEAL	44(R13), AX
#define BhN LEAL	44(R13), DI
#define BhO LEAL	44(R9), R10
#define BhP LEAL	48(R13), DI
#define BhQ LEAL	5(DI), DX
#define BhR LEAL	52(BX), DX
#define BhS LEAL	56(R12), R10
#define BhT LEAL	56(R13), DI
#define BhU LEAL	64(R12), DX
#define BhV LEAL	7(R10), R10
#define BhW LEAL	8(BX), R10
#define BhX LEAL	8(BX), R9
#define BhY LEAL	8(CX), R13
#define BhZ LEAL	8(DI), R10
#define Bha LEAL	1(R9), BX
#define Bhb LEAL	1(SI), R8
#define Bhc LEAL	12(BX), R8
#define Bhd LEAL	12(CX), CX
#define Bhe LEAL	12(CX), R10
#define Bhf LEAL	12(DI), R8
#define Bhg LEAL	12(R10), R10
#define Bhh LEAL	15(BX), R11
#define Bhi LEAL	15(R10), R11
#define Bhj LEAL	16(BX), R9
#define Bhk LEAL	16(CX), BX
#define Bhl LEAL	16(DI), BX
#define Bhm LEAL	16(R13), R13
#define Bhn LEAL	16(R15), R15
#define Bho LEAL	16(R8), R8
#define Bhp LEAL	20(DI), R11
#define Bhq LEAL	20(R11), R10
#define Bhr LEAL	20(R12), R12
#define Bhs LEAL	20(SI), R8
#define Bht LEAL	24(CX), CX
#define Bhu LEAL	3(DI), R8
#define Bhv LEAL	32(BX), R12
#define Bhw LEAL	36(BX), R12
#define Bhx LEAL	36(CX), R8
#define Bhy LEAL	36(DI), R9
#define Bhz LEAL	36(R10), R11
#define Bi MOVL	$1, CX
#define Bi0 MOVL	(DX)(AX*1), AX
#define Bi1 MOVL	(DX)(DI*1), R13
#define Bi2 MOVL	(DX)(R9*1), DX
#define Bi3 MOVL	(DX)(SI*1), DX
#define Bi4 MOVL	(DX)(SI*1), R8
#define Bi5 MOVL	(R10)(R8*1), R11
#define Bi6 MOVL	(R10)(R9*1), R10
#define Bi7 MOVL	(R10)(R9*1), R11
#define Bi8 MOVL	(R10)(SI*1), R10
#define Bi9 MOVL	(R11)(R8*1), R11
#define BiA MOVBQSX	(DI), DI
#define BiB MOVBQSX	(R8), R8
#define BiC MOVL	$-1, CX
#define BiD MOVL	$-1, DX
#define BiE MOVL	$-1, R13
#define BiF MOVL	$-8, CX
#define BiG MOVL	$0, (SI)(DX*1)
#define BiH MOVL	$126, R8
#define BiI MOVL	$16, CX
#define BiJ MOVL	$17, CX
#define BiK MOVL	$22107124, R12
#define BiL MOVL	$40, AX
#define BiM MOVL	$8, R12
#define BiN MOVL	$8, R13
#define BiO MOVL	$8, R15
#define BiP MOVL	(AX)(DX*1), AX
#define BiQ MOVL	(AX)(R8*1), AX
#define BiR MOVL	(AX)(R9*1), AX
#define BiS MOVL	(CX)(DX*1), BX
#define BiT MOVL	(CX)(DX*1), SI
#define BiU MOVL	(CX)(R8*1), CX
#define BiV MOVL	(CX)(SI*1), DX
#define BiW MOVL	(CX)(SI*1), SI
#define BiX MOVL	(DI)(DX*1), DX
#define BiY MOVL	(DI)(DX*1), R8
#define BiZ MOVL	(DI)(SI*1), DI
#define Bia LEAQ	-1(R9), DI
#define Bib LEAQ	-1(R9), R8
#define Bic LEAQ	-1(SI), CX
#define Bid MOVB	$0, (DX)(DI*1)
#define Bie MOVB	$0, (SI)(DX*1)
#define Bif MOVB	DIB, (R8)(R9*1)
#define Big MOVB	DL, (CX)(R9*1)
#define Bih MOVB	R11B, (SI)(R10*1)
#define Bii MOVB	R9B, (SI)(R10*1)
#define Bij MOVBLZX	(CX)(DX*1), CX
#define Bik MOVBLZX	(DI)(R8*1), DI
#define Bil MOVBLZX	(DX)(R13*1), R13
#define Bim MOVBLZX	(DX)(R9*1), R9
#define Bin MOVBLZX	(R10)(DX*1), R10
#define Bio MOVBLZX	(R8)(R12*1), R11
#define Bip MOVBLZX	(R8)(R12*1), R12
#define Biq MOVBLZX	(R8)(R9*1), R10
#define Bir MOVBLZX	(R8)(SI*1), R9
#define Bis MOVBLZX	(R9)(DX*1), DX
#define Bit MOVBLZX	(SI)(AX*1), AX
#define Biu MOVBLZX	(SI)(DI*1), R8
#define Biv MOVBLZX	(SI)(DX*1), SI
#define Biw MOVBLZX	(SI)(R9*1), R12
#define Bix MOVBLZX	DIB, R11
#define Biy MOVBLZX	R11B, DI
#define Biz MOVBLZX	R8B, R9
#define Bj DECQ	SI
#define Bj0 MOVL	228(SP), R12
#define Bj1 MOVL	236(SP), R15
#define Bj2 MOVL	252(SP), CX
#define Bj3 MOVL	256(SP), AX
#define Bj4 MOVL	300(SP), R15
#define Bj5 MOVL	304(SP), R8
#define Bj6 MOVL	304(SP), SI
#define Bj7 MOVL	320(SP), R13
#define Bj8 MOVL	324(SP), R12
#define Bj9 MOVL	332(SP), R10
#define BjA MOVL	128(SP), BX
#define BjB MOVL	128(SP), DX
#define BjC MOVL	128(SP), SI
#define BjD MOVL	136(SP), DI
#define BjE MOVL	144(SP), BX
#define BjF MOVL	144(SP), R10
#define BjG MOVL	144(SP), R11
#define BjH MOVL	144(SP), R12
#define BjI MOVL	144(SP), R9
#define BjJ MOVL	148(SP), R12
#define BjK MOVL	156(SP), R8
#define BjL MOVL	160(SP), R12
#define BjM MOVL	160(SP), R13
#define BjN MOVL	168(SP), AX
#define BjO MOVL	168(SP), BX
#define BjP MOVL	168(SP), SI
#define BjQ MOVL	172(SP), DI
#define BjR MOVL	176(SP), AX
#define BjS MOVL	176(SP), R11
#define BjT MOVL	180(SP), R10
#define BjU MOVL	180(SP), R13
#define BjV MOVL	184(SP), CX
#define BjW MOVL	184(SP), R11
#define BjX MOVL	192(SP), DX
#define BjY MOVL	196(SP), R10
#define BjZ MOVL	196(SP), SI
#define Bja MOVL	(R11)(R8*1), R12
#define Bjb MOVL	(R12)(R8*1), R12
#define Bjc MOVL	(R13)(CX*1), CX
#define Bjd MOVL	(R13)(DI*1), R15
#define Bje MOVL	(R13)(R8*1), R15
#define Bjf MOVL	(R13)(R9*1), R13
#define Bjg MOVL	(R13)(SI*1), SI
#define Bjh MOVL	(R15)(R9*1), R15
#define Bji MOVL	(R8)(R11*1), R12
#define Bjj MOVL	(R8)(R13*1), R15
#define Bjk MOVL	(R8)(SI*1), BX
#define Bjl MOVL	(R8)(SI*1), SI
#define Bjm MOVL	(R9)(AX*1), DX
#define Bjn MOVL	(R9)(CX*1), R10
#define Bjo MOVL	(R9)(DI*1), DX
#define Bjp MOVL	(R9)(DI*1), R9
#define Bjq MOVL	(R9)(R8*1), R9
#define Bjr MOVL	(SI)(CX*1), R10
#define Bjs MOVL	(SI)(DI*1), R11
#define Bjt MOVL	(SI)(DI*1), SI
#define Bju MOVL	(SI)(DX*1), R8
#define Bjv MOVL	(SI)(R12*1), R13
#define Bjw MOVL	(SI)(R8*1), BX
#define Bjx MOVL	(SI)(R8*1), CX
#define Bjy MOVL	(SI)(R9*1), R12
#define Bjz MOVL	108(SP), BX
#define Bk MOVL	l2+16(FP), DI
#define Bk0 MOVL	DI, 176(SP)
#define Bk1 MOVL	DI, 336(SP)
#define Bk2 MOVL	DI, 68(SP)
#define Bk3 MOVL	DI, 84(SP)
#define Bk4 MOVL	DI, 88(SP)
#define Bk5 MOVL	DX, (DI)(R9*1)
#define Bk6 MOVL	DX, (R9)(CX*1)
#define Bk7 MOVL	DX, 136(SP)
#define Bk8 MOVL	DX, 140(SP)
#define Bk9 MOVL	DX, 48(SP)
#define BkA MOVL	AX, 76(SP)
#define BkB MOVL	AX, 84(SP)
#define BkC MOVL	BX, (SI)(R9*1)
#define BkD MOVL	BX, 52(SP)
#define BkE MOVL	CX, (R9)(R10*1)
#define BkF MOVL	CX, (SI)(R10*1)
#define BkG MOVL	CX, 100(SP)
#define BkH MOVL	CX, 108(SP)
#define BkI MOVL	CX, 116(SP)
#define BkJ MOVL	CX, 124(SP)
#define BkK MOVL	CX, 136(SP)
#define BkL MOVL	CX, 144(SP)
#define BkM MOVL	CX, 48(SP)
#define BkN MOVL	CX, 72(SP)
#define BkO MOVL	CX, 76(SP)
#define BkP MOVL	CX, 96(SP)
#define BkQ MOVL	DI, (DX)(R10*1)
#define BkR MOVL	DI, (R9)(R8*1)
#define BkS MOVL	DI, (R9)(SI*1)
#define BkT MOVL	DI, (SI)(R9*1)
#define BkU MOVL	DI, 100(SP)
#define BkV MOVL	DI, 108(SP)
#define BkW MOVL	DI, 136(SP)
#define BkX MOVL	DI, 140(SP)
#define BkY MOVL	DI, 164(SP)
#define BkZ MOVL	DI, 168(SP)
#define Bka MOVL	336(SP), R12
#define Bkb MOVL	340(SP), R12
#define Bkc MOVL	344(SP), DI
#define Bkd MOVL	412(SP), CX
#define Bke MOVL	416(SP), CX
#define Bkf MOVL	420(SP), CX
#define Bkg MOVL	424(SP), CX
#define Bkh MOVL	52(SP), AX
#define Bki MOVL	52(SP), BX
#define Bkj MOVL	56(SP), R12
#define Bkk MOVL	60(SP), R15
#define Bkl MOVL	64(AX), R15
#define Bkm MOVL	72(SP), CX
#define Bkn MOVL	72(SP), R15
#define Bko MOVL	88(SP), R15
#define Bkp MOVL	92(SP), R13
#define Bkq MOVL	96(SP), BX
#define Bkr MOVL	96(SP), CX
#define Bks MOVL	96(SP), R15
#define Bkt MOVL	96(SP), R9
#define Bku MOVL	AX, (R8)(R12*1)
#define Bkv MOVL	AX, 108(SP)
#define Bkw MOVL	AX, 116(SP)
#define Bkx MOVL	AX, 168(SP)
#define Bky MOVL	AX, 344(SP)
#define Bkz MOVL	AX, 52(SP)
#define Bl XORL	AX, AX
#define Bl0 MOVL	R8, 348(SP)
#define Bl1 MOVL	R8, 64(SP)
#define Bl2 MOVL	R8, 92(SP)
#define Bl3 MOVL	R9, (DX)(SI*1)
#define Bl4 MOVL	R9, (R8)(R10*1)
#define Bl5 MOVL	R9, (SI)(R10*1)
#define Bl6 MOVL	R9, 136(SP)
#define Bl7 MOVL	R9, 164(SP)
#define Bl8 MOVL	R9, 172(SP)
#define Bl9 MOVL	R9, 52(SP)
#define BlA MOVL	R12, 168(SP)
#define BlB MOVL	R12, 188(SP)
#define BlC MOVL	R12, 324(SP)
#define BlD MOVL	R12, R8
#define BlE MOVL	R13, (SI)(R12*1)
#define BlF MOVL	R13, (SI)(R8*1)
#define BlG MOVL	R13, 116(SP)
#define BlH MOVL	R13, 136(SP)
#define BlI MOVL	R13, 144(SP)
#define BlJ MOVL	R13, 200(SP)
#define BlK MOVL	R13, 48(SP)
#define BlL MOVL	R13, 80(SP)
#define BlM MOVL	R15, 120(SP)
#define BlN MOVL	R15, 140(SP)
#define BlO MOVL	R15, 156(SP)
#define BlP MOVL	R15, 172(SP)
#define BlQ MOVL	R15, 192(SP)
#define BlR MOVL	R15, 52(SP)
#define BlS MOVL	R15, 96(SP)
#define BlT MOVL	R15, R13
#define BlU MOVL	R8, (R9)(CX*1)
#define BlV MOVL	R8, 100(SP)
#define BlW MOVL	R8, 104(SP)
#define BlX MOVL	R8, 184(SP)
#define BlY MOVL	R8, 188(SP)
#define BlZ MOVL	R8, 300(SP)
#define Bla MOVL	DX, 52(SP)
#define Blb MOVL	DX, 76(SP)
#define Blc MOVL	DX, 80(SP)
#define Bld MOVL	R10, (DX)(R9*1)
#define Ble MOVL	R10, (R9)(DX*1)
#define Blf MOVL	R10, (R9)(R12*1)
#define Blg MOVL	R10, (SI)(DI*1)
#define Blh MOVL	R10, 116(SP)
#define Bli MOVL	R10, 128(SP)
#define Blj MOVL	R11, (DX)(R10*1)
#define Blk MOVL	R11, (R9)(R10*1)
#define Bll MOVL	R11, (SI)(R8*1)
#define Blm MOVL	R11, 100(SP)
#define Bln MOVL	R11, 132(SP)
#define Blo MOVL	R11, 156(SP)
#define Blp MOVL	R11, 172(SP)
#define Blq MOVL	R11, 96(SP)
#define Blr MOVL	R11, DX
#define Bls MOVL	R12, (SI)(DI*1)
#define Blt MOVL	R12, 112(SP)
#define Blu MOVL	R12, 124(SP)
#define Blv MOVL	R12, 128(SP)
#define Blw MOVL	R12, 136(SP)
#define Blx MOVL	R12, 140(SP)
#define Bly MOVL	R12, 148(SP)
#define Blz MOVL	R12, 160(SP)
#define Bm CALL	CX
#define Bm0 MOVQ	136(SP), R12
#define Bm1 MOVQ	144(SP), R9
#define Bm2 MOVQ	152(SP), BX
#define Bm3 MOVQ	152(SP), R15
#define Bm4 MOVQ	160(SP), CX
#define Bm5 MOVQ	160(SP), SI
#define Bm6 MOVQ	168(CX), R9
#define Bm7 MOVQ	168(SI), DI
#define Bm8 MOVQ	176(SP), R10
#define Bm9 MOVQ	184(SP), BX
#define BmA MOVQ	(R10)(R11*1), R12
#define BmB MOVQ	(R11)(SI*1), AX
#define BmC MOVQ	(R12)(DI*1), R13
#define BmD MOVQ	(R13)(R12*1), R15
#define BmE MOVQ	(R13)(SI*1), R15
#define BmF MOVQ	(R15)(R13*1), CX
#define BmG MOVQ	(R15)(SI*1), BX
#define BmH MOVQ	(R8)(DX*1), DX
#define BmI MOVQ	(R8)(R10*1), R10
#define BmJ MOVQ	(R8)(R12*1), R12
#define BmK MOVQ	(R8)(R9*1), R10
#define BmL MOVQ	(R8)(SI*1), R11
#define BmM MOVQ	(R8), DI
#define BmN MOVQ	(R9)(AX*1), SI
#define BmO MOVQ	(R9)(DX*1), DX
#define BmP MOVQ	(R9)(R11*1), R11
#define BmQ MOVQ	(R9)(R8*1), R8
#define BmR MOVQ	(SI)(DI*1), DI
#define BmS MOVQ	(SI)(R10*1), R11
#define BmT MOVQ	(SI)(R11*1), R11
#define BmU MOVQ	(SI)(R15*1), DX
#define BmV MOVQ	(SI)(R8*1), BX
#define BmW MOVQ	(SI)(R8*1), R11
#define BmX MOVQ	(SI)(R8*1), R8
#define BmY MOVQ	(SI)(R9*1), R11
#define BmZ MOVQ	120(SP), SI
#define Bma MOVL	SI, (R9)(AX*1)
#define Bmb MOVL	SI, (R9)(R12*1)
#define Bmc MOVL	SI, 108(SP)
#define Bmd MOVL	SI, 112(SP)
#define Bme MOVL	SI, 164(SP)
#define Bmf MOVL	SI, 232(SP)
#define Bmg MOVL	SI, 48(SP)
#define Bmh MOVL	SI, 64(SP)
#define Bmi MOVL	SI, 76(SP)
#define Bmj MOVL	SI, R12
#define Bmk MOVL	SI, l3+20(FP)
#define Bml MOVL	l0+8(FP), R12
#define Bmm MOVL	l3+20(FP), DI
#define Bmn MOVLQSX	DI, BX
#define Bmo MOVLQSX	DX, CX
#define Bmp MOVLQSX l5+28(FP), R9
#define Bmq MOVQ	$0, (R8)(SI*1)
#define Bmr MOVQ	$0, (R9)(R13*1)
#define Bms MOVQ	$0, (R9)(SI*1)
#define Bmt MOVQ	$541165879423, R9
#define Bmu MOVQ	$9223090561878065152, R13
#define Bmv MOVQ	(CX)(DX*1), DX
#define Bmw MOVQ	(DI)(R8*1), R8
#define Bmx MOVQ	(DI)(SI*1), R11
#define Bmy MOVQ	(DX)(R15*1), R15
#define Bmz MOVQ	(DX)(SI*1), DX
#define Bn RET
#define Bn0 MOVQ	DI, 224(SP)
#define Bn1 MOVQ	DI, 264(SP)
#define Bn2 MOVQ	DX, (R8)(R9*1)
#define Bn3 MOVQ	DX, 136(SP)
#define Bn4 MOVQ	DX, 192(SP)
#define Bn5 MOVQ	DX, 200(SP)
#define Bn6 MOVQ	DX, 208(SP)
#define Bn7 MOVQ	DX, 96(SP)
#define Bn8 MOVQ	R10, (R8)(R15*1)
#define Bn9 MOVQ	R10, R8
#define BnA MOVQ	408(SP), DI
#define BnB MOVQ	416(SP), R9
#define BnC MOVQ	424(SP), R13
#define BnD MOVQ	432(SP), AX
#define BnE MOVQ	48(R12), SI
#define BnF MOVQ	64(SP), DX
#define BnG MOVQ	72(SP), R8
#define BnH MOVQ	8(R10)(R11*1), DX
#define BnI MOVQ	8(R12)(DI*1), DI
#define BnJ MOVQ	8(R13)(SI*1), DX
#define BnK MOVQ	8(R15)(R13*1), R13
#define BnL MOVQ	8(R8)(DI*1), DI
#define BnM MOVQ	8(R8)(R9*1), R8
#define BnN MOVQ	8(R9)(R11*1), R9
#define BnO MOVQ	8(SI)(R15*1), SI
#define BnP MOVQ	80(SP), CX
#define BnQ MOVQ	88(SP), R10
#define BnR MOVQ	88(SP), R13
#define BnS MOVQ	AX, 224(SP)
#define BnT MOVQ	AX, 336(SP)
#define BnU MOVQ	BX, 216(SP)
#define BnV MOVQ	BX, 416(SP)
#define BnW MOVQ	CX, (R9)(R15*1)
#define BnX MOVQ	CX, 224(SP)
#define BnY MOVQ	CX, R15
#define BnZ MOVQ	DI, (SI)(R9*1)
#define Bna MOVQ	184(SP), CX
#define Bnb MOVQ	184(SP), R10
#define Bnc MOVQ	184(SP), R9
#define Bnd MOVQ	192(SP), DX
#define Bne MOVQ	200(SP), DI
#define Bnf MOVQ	224(SP), R8
#define Bng MOVQ	240(SP), SI
#define Bnh MOVQ	256(SP), SI
#define Bni MOVQ	272(SP), DX
#define Bnj MOVQ	272(SP), R10
#define Bnk MOVQ	272(SP), R11
#define Bnl MOVQ	272(SP), R15
#define Bnm MOVQ	272(SP), R8
#define Bnn MOVQ	280(SP), BX
#define Bno MOVQ	280(SP), SI
#define Bnp MOVQ	288(SP), DX
#define Bnq MOVQ	296(SP), R8
#define Bnr MOVQ	312(SP), DI
#define Bns MOVQ	32(AX), R10
#define Bnt MOVQ	32(AX), R11
#define Bnu MOVQ	32(DX), R9
#define Bnv MOVQ	32(SI), R8
#define Bnw MOVQ	344(SP), R11
#define Bnx MOVQ	376(SP), R12
#define Bny MOVQ	40(R12), SI
#define Bnz MOVQ	400(SP), R8
#define Bo MOVLQSX 16(SP), AX
#define Bo0 MOVWLZX	(SI)(R8*1), R10
#define Bo1 MOVWLZX	50(SP), R11
#define Bo2 MOVWLZX	DI, DI
#define Bo3 MOVWLZX	R11, R11
#define Bo4 SHLL	$4, R11
#define Bo5 SHLL	$4, R13
#define Bo6 SHLL	$6, R11
#define Bo7 SHLL	CX, R11
#define Bo8 SHLQ	$5, R11
#define Bo9 SHRL	$2, R10
#define BoA MOVQ	l3+32(FP), SI
#define BoB MOVQ	m+0(FP), R13
#define BoC MOVQ	·_consts+16(SB), R8
#define BoD MOVQ	·_consts+32(SB), R8
#define BoE MOVQ	·_consts+48(SB), AX
#define BoF MOVQ	·_consts+48(SB), R11
#define BoG MOVQ	·_consts+48(SB), R8
#define BoH MOVQ	·_consts+56(SB), AX
#define BoI MOVQ	·_consts+64(SB), R8
#define BoJ MOVW	$0, (SI)(R8*1)
#define BoK MOVW	$1, (SI)(DI*1)
#define BoL MOVW	$4, (CX)
#define BoM MOVW	CX, (R9)(DX*1)
#define BoN MOVW	R10, (DI)(R9*1)
#define BoO MOVWLZX	(CX)(R8*1), CX
#define BoP MOVWLZX	(DI)(AX*1), AX
#define BoQ MOVWLZX	(DI)(R9*1), R10
#define BoR MOVWLZX	(DX)(AX*1), AX
#define BoS MOVWLZX	(R11)(R8*1), R12
#define BoT MOVWLZX	(R12)(R8*1), R12
#define BoU MOVWLZX	(R8)(DI*1), DI
#define BoV MOVWLZX	(R8)(R11*1), R12
#define BoW MOVWLZX	(R9)(BX*1), BX
#define BoX MOVWLZX	(R9)(CX*1), DX
#define BoY MOVWLZX	(R9)(R12*1), R12
#define BoZ MOVWLZX	(R9)(R15*1), R15
#define Boa MOVQ	R10, R9
#define Bob MOVQ	R11, 200(SP)
#define Boc MOVQ	R11, CX
#define Bod MOVQ	R11, DX
#define Boe MOVQ	R11, R10
#define Bof MOVQ	R12, 96(SP)
#define Bog MOVQ	R13, R9
#define Boh MOVQ	R15, (DX)(R13*1)
#define Boi MOVQ	R15, 176(SP)
#define Boj MOVQ	R8, 144(SP)
#define Bok MOVQ	R8, 200(SP)
#define Bol MOVQ	R9, (SI)(R10*1)
#define Bom MOVQ	R9, 144(SP)
#define Bon MOVQ	R9, 168(CX)
#define Boo MOVQ	R9, 408(SP)
#define Bop MOVQ	R9, 448(SP)
#define Boq MOVQ	R9, R11
#define Bor MOVQ	SI, 160(SP)
#define Bos MOVQ	SI, 168(R12)
#define Bot MOVQ	SI, 176(SP)
#define Bou MOVQ	SI, 184(SP)
#define Bov MOVQ	SI, 448(SP)
#define Bow MOVQ	SI, R12
#define Box MOVQ	SI, R15
#define Boy MOVQ	Ty0(SB), DI
#define Boz MOVQ	Ty0(SB), R13
#define Bp TESTL	R9, R9
#define Bp0 LEAL	(R13)(BX*1), SI
#define Bp1 LEAL	(R13)(DI*1), R15
#define Bp2 LEAL	(R13)(DX*1), R15
#define Bp3 LEAL	(R13)(R10*1), R9
#define Bp4 LEAL	(R13)(R12*1), DX
#define Bp5 LEAL	(R15)(R11*1), R9
#define Bp6 LEAL	(R15)(R12*8), R11
#define Bp7 LEAL	(R15)(R13*8), R9
#define Bp8 LEAL	(R15)(R15*1), BX
#define Bp9 LEAL	(R15)(R15*2), DI
#define BpA LEAL	(CX)(R11*8), CX
#define BpB LEAL	(CX)(R12*8), R13
#define BpC LEAL	(DI)(CX*1), R13
#define BpD LEAL	(DI)(R12*1), R11
#define BpE LEAL	(DI)(R8*8), R13
#define BpF LEAL	(DI)(R9*8), R15
#define BpG LEAL	(DX)(R13*8), R10
#define BpH LEAL	(DX)(R13*8), R15
#define BpI LEAL	(R10)(BX*1), R10
#define BpJ LEAL	(R10)(R11*1), CX
#define BpK LEAL	(R10)(R11*1), R12
#define BpL LEAL	(R10)(R13*1), R9
#define BpM LEAL	(R10)(R13*8), BX
#define BpN LEAL	(R10)(R9*1), DI
#define BpO LEAL	(R10)(R9*1), R9
#define BpP LEAL	(R11)(DI*1), AX
#define BpQ LEAL	(R11)(DI*1), R11
#define BpR LEAL	(R11)(R11*1), BX
#define BpS LEAL	(R11)(R11*2), R11
#define BpT LEAL	(R11)(R11*4), R11
#define BpU LEAL	(R11)(R13*1), R11
#define BpV LEAL	(R11)(R9*8), R9
#define BpW LEAL	(R12)(DI*1), AX
#define BpX LEAL	(R12)(R12*1), BX
#define BpY LEAL	(R12)(R12*1), DI
#define BpZ LEAL	(R12)(R12*2), R12
#define Bpa SHRL	$2, R11
#define Bpb SHRL	$4, R12
#define Bpc SHRL	$8, R10
#define Bpd SHRL	$8, R11
#define Bpe SHRQ	$32, CX
#define Bpf SHRQ	$32, R11
#define Bpg SHRQ	$32, R15
#define Bph SHRQ	$5, R15
#define Bpi SHRQ	CX, R15
#define Bpj SUBL	R10, R15
#define Bpk SUBL	R12, DI
#define Bpl SUBL	R12, R13
#define Bpm SUBL	R15, R13
#define Bpn SUBL	R9, R11
#define Bpo TESTQ	R9, R9
#define Bpp XORL	$-128, DI
#define Bpq XORL	$-128, R11
#define Bpr ADDL	(DI)(R12*1), R13
#define Bps ADDL	(DX)(R11*1), R12
#define Bpt ADDL	(DX)(R12*1), R10
#define Bpu ADDL	(DX)(R13*1), R9
#define Bpv ADDL	(DX)(R9*1), R10
#define Bpw ADDL	(DX)(R9*1), R12
#define Bpx ADDL	(R9)(R10*1), DX
#define Bpy LEAL	(AX)(R8*1), R12
#define Bpz LEAL	(BX)(AX*8), R15
#define Bq MOVQ	R8, BX
#define Bq0 MOVBLZX	(R9)(SI*1), R8
#define Bq1 MOVBLZX	(SI)(DI*1), R9
#define Bq2 MOVBLZX	(SI)(R10*1), R10
#define Bq3 MOVBLZX	(SI)(R15*1), AX
#define Bq4 MOVL	$-1, (DX)(SI*1)
#define Bq5 MOVL	$-1, (R8)(CX*1)
#define Bq6 MOVL	$-1, (R8)(DX*1)
#define Bq7 MOVL	$-1, (R8)(R10*1)
#define Bq8 MOVL	$-1, (R8)(R12*1)
#define Bq9 MOVL	$-1, (SI)(R8*1)
#define BqA MOVB	R8B, (SI)(R9*1)
#define BqB MOVB	R9B, (SI)(DI*1)
#define BqC MOVBLZX	(CX)(R8*1), CX
#define BqD MOVBLZX	(DI)(R10*1), R12
#define BqE MOVBLZX	(DI)(R12*1), R12
#define BqF MOVBLZX	(DI)(R9*1), R9
#define BqG MOVBLZX	(DX)(BX*1), BX
#define BqH MOVBLZX	(DX)(DI*1), DI
#define BqI MOVBLZX	(DX)(DI*1), R8
#define BqJ MOVBLZX	(DX)(R10*1), R10
#define BqK MOVBLZX	(DX)(R11*1), R11
#define BqL MOVBLZX	(DX)(R8*1), R8
#define BqM MOVBLZX	(DX)(SI*1), AX
#define BqN MOVBLZX	(R10)(SI*1), R11
#define BqO MOVBLZX	(R13)(R8*1), R8
#define BqP MOVBLZX	(R13)(SI*1), SI
#define BqQ MOVBLZX	(R15)(DX*1), R15
#define BqR MOVBLZX	(R8)(BX*1), BX
#define BqS MOVBLZX	(R8)(DI*1), R9
#define BqT MOVBLZX	(R8)(R10*1), DX
#define BqU MOVBLZX	(R8)(R10*1), R10
#define BqV MOVBLZX	(R8)(R11*1), DI
#define BqW MOVBLZX	(R8)(R11*1), R9
#define BqX MOVBLZX	(R8)(R13*1), R13
#define BqY MOVBLZX	(R9)(BX*1), BX
#define BqZ MOVBLZX	(R9)(DX*1), R9
#define Bqa LEAL	(R15)(R9*8), CX
#define Bqb LEAL	(R8)(R11*8), AX
#define Bqc LEAL	(R8)(R11*8), BX
#define Bqd LEAL	(R8)(R11*8), R11
#define Bqe LEAL	(R8)(R11*8), R12
#define Bqf LEAL	(R8)(R11*8), R13
#define Bqg LEAL	(R8)(R15*8), R10
#define Bqh LEAL	(R9)(R10*1), R11
#define Bqi LEAL	(R9)(R13*2), R9
#define Bqj LEAL	6371920(R11), R11
#define Bqk LEAL	6371920(R9), R10
#define Bql LEAQ	(CX)(DI*1), R11
#define Bqm LEAQ	(CX)(R10*1), R11
#define Bqn LEAQ	(CX)(R9*1), R10
#define Bqo LEAQ	(CX)(R9*1), R13
#define Bqp LEAQ	(R8)(R10*1), SI
#define Bqq LEAQ	(SI)(R9*1), R12
#define Bqr MOVB	AL, (SI)(R15*1)
#define Bqs MOVB	DIB, (SI)(BX*1)
#define Bqt MOVB	DIB, (SI)(R9*1)
#define Bqu MOVB	R10B, (R9)(R8*1)
#define Bqv MOVB	R10B, (SI)(R8*1)
#define Bqw MOVB	R12B, (R8)(R10*1)
#define Bqx MOVB	R13B, (SI)(R10*1)
#define Bqy MOVB	R13B, (SI)(R12*1)
#define Bqz MOVB	R8B, (DX)(DI*1)
#define Br MOVL	CX, BX
#define Br0 MOVL	(SI)(R10*1), SI
#define Br1 MOVL	(SI)(R12*1), DI
#define Br2 MOVL	(SI)(R8*1), R15
#define Br3 MOVL	(SI)(R9*1), R13
#define Br4 MOVL	AX, (R9)(R10*1)
#define Br5 MOVL	AX, (R9)(R12*1)
#define Br6 MOVL	BX, (R8)(R12*1)
#define Br7 MOVL	BX, (SI)(R10*1)
#define Br8 MOVL	CX, (R8)(R10*1)
#define Br9 MOVL	CX, (R8)(R12*1)
#define BrA MOVL	(R10)(DI*1), R11
#define BrB MOVL	(R10)(DX*1), R12
#define BrC MOVL	(R11)(R9*1), R12
#define BrD MOVL	(R12)(R9*1), R13
#define BrE MOVL	(R13)(CX*1), R8
#define BrF MOVL	(R13)(DX*1), BX
#define BrG MOVL	(R13)(DX*1), DX
#define BrH MOVL	(R13)(R10*1), R13
#define BrI MOVL	(R13)(R11*1), R11
#define BrJ MOVL	(R13)(R8*1), DI
#define BrK MOVL	(R13)(SI*1), R15
#define BrL MOVL	(R15)(DX*1), R15
#define BrM MOVL	(R8)(DI*1), R11
#define BrN MOVL	(R8)(DI*1), R13
#define BrO MOVL	(R8)(R10*1), CX
#define BrP MOVL	(R8)(R11*1), AX
#define BrQ MOVL	(R8)(R12*1), AX
#define BrR MOVL	(R8)(R15*1), R11
#define BrS MOVL	(R9)(DI*1), R15
#define BrT MOVL	(R9)(R10*1), R11
#define BrU MOVL	(R9)(R13*1), DI
#define BrV MOVL	(R9)(R8*1), R11
#define BrW MOVL	(R9)(SI*1), R11
#define BrX MOVL	(SI)(DI*1), R13
#define BrY MOVL	(SI)(DX*1), R11
#define BrZ MOVL	(SI)(R10*1), R15
#define Bra MOVL	$0, (R8)(R10*1)
#define Brb MOVL	$4294967295, DX
#define Brc MOVL	$48, (SI)(BX*1)
#define Brd MOVL	$65, (SI)(R8*1)
#define Bre MOVL	(AX)(R9*1), R11
#define Brf MOVL	(CX)(R10*1), R11
#define Brg MOVL	(CX)(R8*1), R11
#define Brh MOVL	(DI)(R10*1), AX
#define Bri MOVL	(DI)(R10*1), R9
#define Brj MOVL	(DI)(R11*1), R12
#define Brk MOVL	(DI)(R13*1), AX
#define Brl MOVL	(DI)(R13*1), R15
#define Brm MOVL	(DI)(R8*1), R13
#define Brn MOVL	(DI)(R9*1), R10
#define Bro MOVL	(DX)(R10*1), R11
#define Brp MOVL	(DX)(R10*1), R12
#define Brq MOVL	(DX)(R10*1), R13
#define Brr MOVL	(DX)(R10*1), R9
#define Brs MOVL	(DX)(R11*1), DX
#define Brt MOVL	(DX)(R11*1), R9
#define Bru MOVL	(DX)(R11*1), SI
#define Brv MOVL	(DX)(R13*1), R15
#define Brw MOVL	(DX)(R13*1), SI
#define Brx MOVL	(DX)(R15*1), AX
#define Bry MOVL	(DX)(R8*1), R12
#define Brz MOVL	(R10)(DI*1), R10
#define Bs MOVQ	SI, 168(AX)
#define Bs0 MOVQ	(R8)(SI*1), R12
#define Bs1 MOVQ	(R9)(R11*1), R8
#define Bs2 MOVQ	(R9)(R12*1), R12
#define Bs3 MOVQ	(R9)(R8*1), R11
#define Bs4 MOVQ	(R9)(R8*1), R12
#define Bs5 MOVQ	(R9)(R8*1), R13
#define Bs6 MOVQ	(R9)(SI*1), R11
#define Bs7 MOVQ	(SI)(R10*1), DI
#define Bs8 MOVQ	(SI)(R15*1), R15
#define Bs9 MOVQ	(SI)(R8*1), R15
#define BsA MOVL	R9, (DI)(R11*1)
#define BsB MOVL	R9, (DI)(R12*1)
#define BsC MOVL	SI, (DI)(R10*1)
#define BsD MOVL	SI, (R8)(R10*1)
#define BsE MOVL	SI, (R9)(R13*1)
#define BsF MOVLQSX l6+32(FP), R10
#define BsG MOVQ	$-9223372036854775808, AX
#define BsH MOVQ	$281474976710655, R13
#define BsI MOVQ	$281474976710655, R15
#define BsJ MOVQ	$281474976710656, R13
#define BsK MOVQ	$9223090561878065152, R8
#define BsL MOVQ	(DI)(R9*1), R10
#define BsM MOVQ	(DI)(SI*1), R12
#define BsN MOVQ	(DX)(R10*1), R10
#define BsO MOVQ	(R11)(DI*1), R12
#define BsP MOVQ	(R12)(R8*1), AX
#define BsQ MOVQ	(R12)(SI*1), R13
#define BsR MOVQ	(R12)(SI*1), R15
#define BsS MOVQ	(R13)(CX*1), R11
#define BsT MOVQ	(R13)(DX*1), AX
#define BsU MOVQ	(R13)(R9*1), R13
#define BsV MOVQ	(R15)(R10*1), DX
#define BsW MOVQ	(R15)(SI*1), AX
#define BsX MOVQ	(R15)(SI*1), DX
#define BsY MOVQ	(R8)(R10*1), AX
#define BsZ MOVQ	(R8)(R11*1), R12
#define Bsa MOVL	DI, (R8)(R12*1)
#define Bsb MOVL	DX, (R11)(SI*1)
#define Bsc MOVL	DX, (R8)(R10*1)
#define Bsd MOVL	DX, (SI)(R10*1)
#define Bse MOVL	R10, (R9)(AX*1)
#define Bsf MOVL	R10, (SI)(R11*1)
#define Bsg MOVL	R11, (DX)(R8*1)
#define Bsh MOVL	R11, (DX)(SI*1)
#define Bsi MOVL	R11, (R8)(R10*1)
#define Bsj MOVL	R11, (R8)(R9*1)
#define Bsk MOVL	R11, (R8)(SI*1)
#define Bsl MOVL	R11, (SI)(DI*1)
#define Bsm MOVL	R12, (DI)(R10*1)
#define Bsn MOVL	R12, (DI)(R9*1)
#define Bso MOVL	R12, (R8)(R10*1)
#define Bsp MOVL	R12, (R9)(DX*1)
#define Bsq MOVL	R12, (SI)(R8*1)
#define Bsr MOVL	R13, (DX)(SI*1)
#define Bss MOVL	R13, (R8)(R10*1)
#define Bst MOVL	R13, (R8)(R9*1)
#define Bsu MOVL	R13, (SI)(DI*1)
#define Bsv MOVL	R15, (R9)(AX*1)
#define Bsw MOVL	R15, (R9)(BX*1)
#define Bsx MOVL	R15, (SI)(AX*1)
#define Bsy MOVL	R15, (SI)(R13*1)
#define Bsz MOVL	R8, (DX)(R11*1)
#define Bt MOVQ	R10, AX
#define Bt0 MOVWLZX	(CX)(SI*1), CX
#define Bt1 MOVWLZX	(DI)(R9*1), R9
#define Bt2 MOVWLZX	(DX)(DI*1), DI
#define Bt3 MOVWLZX	(DX)(R13*1), R13
#define Bt4 MOVWLZX	(R11)(DX*1), R11
#define Bt5 MOVWLZX	(R12)(DX*1), R12
#define Bt6 MOVWLZX	(R13)(DX*1), DX
#define Bt7 MOVWLZX	(R13)(DX*1), R13
#define Bt8 MOVWLZX	(R13)(R11*1), R11
#define Bt9 MOVWLZX	(R8)(BX*1), BX
#define BtA MOVQ	R12, (R8)(R13*1)
#define BtB MOVQ	R13, (R9)(R15*1)
#define BtC MOVQ	R15, (R12)(DI*1)
#define BtD MOVQ	R15, (R8)(R11*1)
#define BtE MOVQ	R8, (DI)(R10*1)
#define BtF MOVQ	R8, (R12)(R10*1)
#define BtG MOVQ	R9, (DI)(R11*1)
#define BtH MOVQ	SI, (R12)(AX*1)
#define BtI MOVQ	·_consts+48(SB), DX
#define BtJ MOVQ	·_consts+56(SB), BX
#define BtK MOVQ	·_consts+56(SB), DI
#define BtL MOVQ	·_consts+56(SB), R11
#define BtM MOVQ	·_consts+56(SB), R12
#define BtN MOVQ	·_consts+56(SB), R13
#define BtO MOVQ	·_consts+72(SB), AX
#define BtP MOVQ	·_consts+72(SB), R13
#define BtQ MOVQ	·_consts+8(SB), BX
#define BtR MOVQ	·_consts+80(SB), AX
#define BtS MOVQ	·_consts+80(SB), R13
#define BtT MOVW	$-1, (R9)(CX*1)
#define BtU MOVW	$0, (R13)(R8*1)
#define BtV MOVW	DX, (R9)(R10*1)
#define BtW MOVW	DX, (SI)(R15*1)
#define BtX MOVW	R12, (R9)(R15*1)
#define BtY MOVWLZX	(BX)(SI*1), BX
#define BtZ MOVWLZX	(CX)(DI*1), R9
#define Bta MOVQ	8(DI)(CX*1), DX
#define Btb MOVQ	8(DI)(R8*1), DX
#define Btc MOVQ	8(DI)(R9*1), DX
#define Btd MOVQ	8(DX)(SI*1), DX
#define Bte MOVQ	8(R11)(DI*1), DX
#define Btf MOVQ	8(R11)(R10*1), R10
#define Btg MOVQ	8(R12)(SI*1), DX
#define Bth MOVQ	8(R12)(SI*1), SI
#define Bti MOVQ	8(R15)(R10*1), R10
#define Btj MOVQ	8(R15)(SI*1), DX
#define Btk MOVQ	8(R8)(AX*1), R8
#define Btl MOVQ	8(R8)(R10*1), DX
#define Btm MOVQ	8(R8)(R10*1), R8
#define Btn MOVQ	8(R9)(DX*1), DX
#define Bto MOVQ	8(SI)(R13*1), SI
#define Btp MOVQ	8(SI)(R9*1), SI
#define Btq MOVQ	CX, (R9)(R11*1)
#define Btr MOVQ	DX, (R9)(R10*1)
#define Bts MOVQ	DX, (R9)(R13*1)
#define Btt MOVQ	R10, (DX)(R12*1)
#define Btu MOVQ	R10, (SI)(CX*1)
#define Btv MOVQ	R10, (SI)(R8*1)
#define Btw MOVQ	R10, (SI)(R9*1)
#define Btx MOVQ	R11, (SI)(R10*1)
#define Bty MOVQ	R12, (DX)(R13*1)
#define Btz MOVQ	R12, (R13)(CX*1)
#define Bu TESTL	R8, R8
#define Bua MOVWLZX	(R8)(R11*1), R11
#define Bub MOVWLZX	(R9)(AX*1), AX
#define Buc MOVWLZX	(R9)(CX*1), R8
#define Bud MOVWLZX	(R9)(DI*1), R8
#define Bue MOVWLZX	(R9)(DI*1), SI
#define Buf MOVWLZX	(R9)(R10*1), DI
#define Bug MOVWLZX	(R9)(R11*1), R11
#define Buh MOVWLZX	(R9)(R8*1), SI
#define Bui MOVWLZX	(R9)(SI*1), CX
#define Buj MOVWLZX	(R9)(SI*1), R8
#define Buk MOVWLZX	(SI)(DI*1), DI
#define Bul MOVWLZX	(SI)(DX*1), SI
#define Bum MOVWLZX	(SI)(R13*1), R13
#define Bv MOVQ	32(CX), SI
#define Bw MOVQ	SI, DX
#define Bx MOVQ	(DX), CX
#define By MOVQ	40(AX), SI
#define Bz MOVQ	48(AX), SI
#define Ca SHLQ	$4, R8
#define Cb LEAQ	-1(BX), DX
#define Cc MOVLQSX	(R8), R8
#define Cd MOVQ	32(DX), SI
#define Ce MOVL	R9, R9
#define Cf TESTL	CX, CX
#define Cg JMP	a3
#define Ch ADJSP $-32
#define Ci ADJSP $32
#define Cj MOVL	DI, CX
#define Ck TESTL	DI, DI
#define Cl MOVL	$1, AX
#define Cm MOVL	R8, R8
#define Cn MOVQ	DI, SI
#define Co CMPQ	R9, SI
#define Cp MOVQ	32(AX), DX
#define Cq MOVQ	SI, CX
#define Cr MOVL	DI, DI
#define Cs MOVQ	R9, 168(AX)
#define Ct SHLQ	$4, DI
#define Cu TESTL	R10, R10
#define Cv TESTL	DX, DX
#define Cw MOVL	(SI)(DI*1), R8
#define Cx MOVL AX, r0+24(FP)
#define Cy MOVLQSX	(DI), DI
#define Cz MOVQ	40(AX), R9
#define Da MOVQ	48(AX), R9
#define Db MOVQ	32(AX), CX
#define Dc TESTL	R11, R11
#define Dd TESTL	SI, SI
#define De XORL	DX, DX
#define Df MOVL	DX, CX
#define Dg MOVQ m+0(FP), AX
#define Dh NO_LOCAL_POINTERS
#define Di ADDQ	R8, SI
#define Dj JMP	a8
#define Dk MOVLQSX l0+8(FP), BX
#define Dl MOVQ	168(AX), SI
#define Dm MOVQ	DI, BX
#define Dn MOVQ	R9, BX
#define Do MOVQ	m+0(FP), SI
#define Dp CMPQ	R10, BX
#define Dq MOVL	76(SP), R8
#define Dr MOVQ	R9, AX
#define Ds TESTL	R15, R15
#define Dt MOVL	R10, R10
#define Du CALL	DI
#define Dv DECQ	DX
#define Dw JGE	a0
#define Dx MOVL	CX, CX
#define Dy MOVL	R8, CX
#define Dz MOVQ	168(AX), R9
#define Ea MOVQ	AX, DX
#define Eb MOVQ	AX, SI
#define Ec CMPQ	SI, R8
#define Ed MOVL	l0+8(FP), R8
#define Ee MOVLQSX l1+12(FP), CX
#define Ef MOVQ	R8, AX
#define Eg MOVL	DX, DX
#define Eh MOVL	R12, R12
#define Ei MOVQ	168(DX), BX
#define Ej MOVQ	R8, 168(AX)
#define Ek MOVL	R13, R13
#define El TESTL	R12, R12
#define Em TESTQ	SI, SI
#define En MOVQ	168(AX), R8
#define Eo MOVQ	40(AX), DI
#define Ep MOVQ	48(AX), DI
#define Eq MOVL	SI, SI
#define Er MOVQ	8(DI)(SI*1), DX
#define Es CMPQ	DI, SI
#define Et MOVL	R15, R15
#define Eu MOVL	R11, R11
#define Ev MOVQ	BX, SI
#define Ew LEAQ	-1(BX), R9
#define Ex MOVQ	80(SP), DI
#define Ey JMP	d0
#define Ez MOVQ	DI, 168(AX)
#define Fa CMPQ	R8, SI
#define Fb CMPQ	SI, DI
#define Fc JMP	an
#define Fd MOVL	l3+20(FP), SI
#define Fe MOVLQSX 24(SP), AX
#define Ff MOVQ	168(CX), BX
#define Fg MOVQ	32(SI), DI
#define Fh MOVQ	Ty2(SB), BX
#define Fi XORL	R11, R11
#define Fj MOVL	R8, BX
#define Fk ADDQ	R9, SI
#define Fl MOVLQSX l2+16(FP), DI
#define Fm MOVL	128(SP), R9
#define Fn MOVL	l1+12(FP), DI
#define Fn11 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn11
#define Fn15 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn15
#define Fn168 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn168
#define Fn189 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn189
#define Fn19 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn19
#define Fn195 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn195
#define Fn20 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn20
#define Fn201 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn201
#define Fn205 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn205
#define Fn211 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn211
#define Fn215 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn215
#define Fn22 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn22
#define Fn23 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn23
#define Fn248 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn248
#define Fn250 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn250
#define Fn26 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn26
#define Fn261 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn261
#define Fn266 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn266
#define Fn27 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn27
#define Fn278 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn278
#define Fn28 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn28
#define Fn288 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn288
#define Fn289 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn289
#define Fn32 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn32
#define Fn336 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn336
#define Fn338 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn338
#define Fn342 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn342
#define Fn350 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn350
#define Fn407 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn407
#define Fn424 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn424
#define Fn73 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn73
#define Fn87 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn87
#define Fn96 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn96
#define Fo MOVQ	40(AX), R8
#define Fp MOVQ	48(AX), R8
#define Fq MOVQ	R11, AX
#define Fr TESTL	R13, R13
#define Fs MOVL	DI, BX
#define Ft MOVQ	(SI), DI
#define Fu MOVQ	168(CX), DI
#define Fv DECQ	R8
#define Fw JMP	a2
#define Fx MOVQ	R8, DI
#define Fy MOVQ	Ty0(SB), BX
#define Fz MOVL	BX, BX
#define Ga MOVL	SI, CX
#define Gb MOVQ	AX, CX
#define Gc CMPQ	R10, SI
#define Gd JMP	ac
#define Ge MOVL	$1, DX
#define Gf MOVL	R9, CX
#define Gg MOVQ	R13, AX
#define Gh BTL	$0, CX
#define Gi MOVBLZX	DIB, DI
#define Gj MOVQ	DX, BX
#define Gk MOVQ	R12, AX
#define Gl MOVQ	SI, 168(DX)
#define Gm TESTL	BX, BX
#define Gn XCHGL	AX, AX
#define Gp DECQ	DI
#define Gq MOVQ	SI, R8
#define Gr XORL	R15, R15
#define Gs XORL	R8, R8
#define Gt JMP	aq
#define Gu MOVL	R9, BX
#define Gv MOVQ	R10, 168(AX)
#define Gw ADDL	$4, CX
#define Gx CMPQ	AX, BX
#define Gy LEAQ	-1(BX), SI
#define Gz MOVL	CX, R8
#define Ha MOVLQSX	(R9), R9
#define Hb MOVQ	168(SI), R8
#define Hc MOVQ	64(SP), DI
#define Hd SHLQ	$4, R9
#define He MOVL	AX, AX
#define Hf MOVQ	168(AX), DI
#define Hg MOVQ	32(AX), DI
#define Hh JMP	a5
#define Hi JMP	ba
#define Hj MOVL	$1, R9
#define Hk MOVQ	DX, 168(CX)
#define Hl MOVQ	Ty2(SB), SI
#define Hm CALL Fn20(SB)
#define Hn JMP	a4
#define Ho MOVL	92(SP), R10
#define Hp MOVL	AX, CX
#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp2 ·gcasmH2
#define Hq MOVL	R10, CX
#define Hr MOVL	l0+8(FP), R10
#define Hs MOVQ	8(R9)(SI*1), DX
#define Ht XORL	DI, DI
#define Hu ADDQ	DI, SI
#define Hv CALL Fn11(SB)
#define Hw JMP	af
#define Hx JNE	a1
#define Hy MOVL	$2264400, BX
#define Hz MOVL	CX, AX
#define Ia MOVQ	(R9)(SI*1), R10
#define Ib MOVQ	8(SI)(R8*1), DX
#define Ic SETNE	DIB
#define Id XORL	R9, R9
#define Ie ADDQ	R9, R8
#define If JMP	aa
#define Ig JMP	ay
#define Ih MOVL	60(SP), R8
#define Ii XORL	R10, R10
#define Ij CALL Fn19(SB)
#define Ik INCL	R10
#define Il MOVL	(DI)(SI*1), R8
#define Im MOVL	R9, R10
#define In MOVL	SI, BX
#define Io MOVQ	R15, AX
#define Ip DECQ	168(AX)
#define Iq JMP	a7
#define Ir MOVL	l0+8(FP), DI
#define Is MOVL SI, 20(SP)
#define It MOVQ	BX, R8
#define Iu MOVQ	SI, AX
#define Iv MOVQ	Ty1(SB), SI
#define Iw XORL	R12, R12
#define Ix XORL	SI, SI
#define Iy CMPQ	R11, BX
#define Iz MOVL	80(SP), R9
#define Ja MOVQ	32(AX), R8
#define Jb MOVQ	40(AX), R10
#define Jc MOVQ	48(AX), R10
#define Jd TESTQ	DX, DX
#define Je CALL Hp1(SB)
#define Jf CMPL	R9, R10
#define Jg INCL	R11
#define Jh JMP	a9
#define Ji JMP	b8
#define Jj LEAQ	-1(BX), R8
#define Jk MOVL	76(SP), R9
#define Jl MOVQ	(DI)(SI*1), R8
#define Jm MOVQ	96(SP), DI
#define Jn ADDQ	R10, SI
#define Jo BTL	$0, R9
#define Jp JMP	ah
#define Jq JMP	b0
#define Jr MOVL	116(SP), R9
#define Js MOVL	R11, CX
#define Jt MOVQ	168(AX), DX
#define Ju MOVQ	8(R8)(SI*1), DX
#define Jv MOVQ	CX, 168(AX)
#define Jw BTL	$0, R10
#define Jx BTL	$0, SI
#define Jy CMPL	R9, $1
#define Jz CMPQ	R8, BX
#define Ka DECQ	R9
#define Kb JMP	ap
#define Kc JNE	ab
#define Kd MOVL	$1, DI
#define Ke MOVL	100(SP), SI
#define Kf MOVL	200(SP), R10
#define Kg MOVL	68(SP), R11
#define Kh MOVL	80(SP), R10
#define Ki MOVL	84(SP), R8
#define Kj MOVL	R10, BX
#define Kk MOVL	l1+12(FP), R9
#define Kl MOVQ	32(AX), R9
#define Km MOVQ	8(SI)(DI*1), DX
#define Kn MOVQ	88(SP), SI
#define Ko MOVQ	DI, DX
#define Kp MOVQ	DI, R8
#define Kq MOVQ	SI, DI
#define Kr ADDQ	R10, DI
#define Ks CMPQ	R11, SI
#define Kt CMPQ	R9, BX
#define Ku INCL	R12
#define Kv JMP	ad
#define Kw JMP	ai
#define Kx JMP	am
#define Ky JMP	az
#define Kz JMP	b2
#define La JNE	a2
#define Lb JNE	a4
#define Lc MOVL	140(SP), R9
#define Ld MOVL	144(SP), DI
#define Le MOVL	92(SP), R8
#define Lf MOVL	R11, BX
#define Lg MOVL	R8, R9
#define Lh MOVL	l2+16(FP), CX
#define Li MOVQ	BX, 168(AX)
#define Lj JEQ	a1
#define Lk JMP	b4
#define Ll JNE	a8
#define Lm JNE	ag
#define Ln JNE	cs
#define Lo MOVL	(R9)(SI*1), SI
#define Lp MOVL	(SI)(DI*1), DI
#define Lq MOVL	60(SP), DI
#define Lr MOVL	68(SP), CX
#define Lt MOVL	96(SP), DX
#define Lu MOVL	CX, R9
#define Lv MOVL	R8, DI
#define Lw MOVL	l1+12(FP), DX
#define Lx MOVQ	168(DX), R8
#define Ly MOVQ	168(DX), SI
#define Lz MOVQ	DX, CX
#define Ma MOVQ	R10, BX
#define Mb INCL	R9
#define Mc JMP	b3
#define Md JMP	bk
#define Me LEAQ	-1(BX), R11
#define Mf MOVL	204(SP), CX
#define Mg MOVL	52(SP), R10
#define Mh MOVL	68(SP), BX
#define Mi MOVL	72(SP), R11
#define Mj MOVL	76(SP), R10
#define Mk MOVL	84(SP), R11
#define Ml MOVL	CX, DX
#define Mm MOVL	DI, R8
#define Mn MOVQ	BX, AX
#define Mo MOVQ	CX, SI
#define Mp MOVQ	R8, DX
#define Mq MOVQ	R8, SI
#define Mr XORL	R13, R13
#define Ms CMPL	DX, $1
#define Mt CMPQ	R12, BX
#define Mu JEQ	aa
#define Mv JEQ	ao
#define Mw JMP	ao
#define Mx JMP	ax
#define My JMP	bn
#define Mz LEAQ	-1(BX), R10
#define Na MOVL	64(SP), R8
#define Nb MOVL	76(SP), R11
#define Nc MOVL	84(SP), R9
#define Nd MOVL	AX, DX
#define Ne MOVL	CX, DI
#define Nf MOVL	l0+8(FP), R9
#define Ng MOVL	l1+12(FP), SI
#define Nh MOVQ	8(SI)(R8*1), SI
#define Ni MOVQ	SI, R9
#define Nj JMP	ae
#define Nk JMP	b9
#define Nl JNE	ad
#define Nm JNE	at
#define Nn MOVBLZX	SIB, SI
#define No MOVL	$1, R15
#define Np MOVL	140(SP), CX
#define Nq MOVL	152(SP), R11
#define Nr MOVL	64(SP), DX
#define Ns MOVL	76(SP), DI
#define Nt MOVL	80(SP), R12
#define Nu MOVL	96(SP), R12
#define Nv MOVL	AX, BX
#define Nw MOVL	R11, DI
#define Nx MOVL	R12, CX
#define Ny MOVQ	8(SI)(R9*1), DX
#define Nz MOVQ	DX, SI
#define Oa NEGL	R9
#define Ob TESTQ	R8, R8
#define Oc CMPL	R11, $1
#define Od CMPQ	R13, BX
#define Oe JEQ	b3
#define Of JMP	ag
#define Og JMP	ak
#define Oh JMP	bi
#define Oi JMP	bl
#define Oj JMP	cs
#define Ok JNE	ar
#define Ol JNE	av
#define Om MOVL	(SI)(DI*1), CX
#define On MOVL	108(SP), R10
#define Oo MOVL	68(SP), R13
#define Op MOVL	80(SP), R8
#define Oq MOVL	AX, DI
#define Or MOVL	R10, R12
#define Os MOVL	l1+12(FP), R8
#define Ot MOVQ	104(SP), SI
#define Ou MOVQ	136(SP), DI
#define Ov MOVQ	168(AX), R10
#define Ow CMPL	R10, $1
#define Ox CMPQ	R15, SI
#define Oy JEQ	as
#define Oz JMP	a1
#define Pa JMP	a6
#define Pb JMP	as
#define Pc JNE	a3
#define Pd JNE	af
#define Pe JNE	am
#define Pf LEAQ	-1(SI), DX
#define Pg MOVBLZX	(SI)(R8*1), R8
#define Ph MOVL	$1, R11
#define Pi MOVL	60(SP), R10
#define Pj MOVL	92(SP), CX
#define Pk MOVL	DI, DX
#define Pl MOVL	DI, R11
#define Pm MOVQ	(SI), CX
#define Pn MOVQ	168(CX), SI
#define Po MOVQ	168(SI), BX
#define Pp MOVQ	256(SP), R12
#define Pq MOVQ	BX, DI
#define Pr MOVQ	CX, DX
#define Ps CMPL	R8, $1
#define Pt CMPQ	R9, R8
#define Pu JEQ	b5
#define Pv JMP	cj
#define Pw JNE	ah
#define Px LEAQ	(R9)(R9*1), R9
#define Py LEAQ	-1(BX), CX
#define Pz LEAQ	-1(R8), DX
#define Qa LEAQ	1(R9), R9
#define Qb MOVBLZX	(SI)(DI*1), DI
#define Qc MOVL	$1, R8
#define Qd MOVL	$4, CX
#define Qe MOVL	(DX)(R9*1), R9
#define Qf MOVL	(SI)(R8*1), R9
#define Qg MOVL	112(SP), R11
#define Qh MOVL	136(SP), R10
#define Qi MOVL	148(SP), R10
#define Qj MOVL	60(SP), R9
#define Qk MOVL	68(SP), R9
#define Ql MOVL	84(SP), R10
#define Qm MOVL	92(SP), R9
#define Qn MOVL	BX, CX
#define Qo MOVL	l1+12(FP), R13
#define Qp MOVL	l2+16(FP), R9
#define Qq MOVQ	40(AX), R11
#define Qr MOVQ	48(AX), R11
#define Qs MOVQ	AX, R8
#define Qt MOVQ	R11, 168(AX)
#define Qu MOVQ	R12, BX
#define Qv NEGQ	R9
#define Qw ADDL	$4, DX
#define Qx ADDQ	R9, DI
#define Qy CMPL	R9, R11
#define Qz CMPQ	R8, DI
#define Ra DECL	R9
#define Rb JEQ	a9
#define Rc JEQ	af
#define Rd JEQ	ah
#define Re JEQ	aj
#define Rf JMP	ab
#define Rg JMP	al
#define Rh JMP	au
#define Ri JMP	av
#define Rj JMP	b1
#define Rk JNE	a7
#define Rl JNE	ac
#define Rm JNE	aj
#define Rn JNE	b3
#define Ro JNE	b4
#define Rp JNE	b9
#define Rq LEAQ	-1(BX), R12
#define Rr MOVBLZX	R10B, R10
#define Rs MOVBLZX	R8B, R8
#define Rt MOVL	(DX)(SI*1), SI
#define Ru MOVL	(R11)(CX*1), SI
#define Rv MOVL	120(SP), SI
#define Rw MOVL	140(SP), SI
#define Rx MOVL	176(SP), R9
#define Ry MOVL	192(SP), R15
#define Rz MOVL	56(SP), DX
#define Sa MOVL	56(SP), R15
#define Sb MOVL	64(SP), R11
#define Sc MOVL	72(SP), R9
#define Sd MOVL	DX, BX
#define Se MOVL	DX, SI
#define Sf MOVL	R12, R15
#define Sg MOVL	SI, R8
#define Sh MOVL AX, r0+16(FP)
#define Si MOVL R8, 24(SP)
#define Sj MOVQ	(SI)(R9*1), R10
#define Sk MOVQ	CX, (R11)(BX*1)
#define Sl NEGL	R8
#define Sm ADDL	$-32, R9
#define Sn ADDQ	$-32, R9
#define So ADDQ	R8, DI
#define Sp ANDL	$3, R9
#define Sq BTL	$0, R13
#define Sr CALL Fn22(SB)
#define Ss CALL ·Fn241(SB)
#define St CMPL	R12, $1
#define Su CMPQ	R12, SI
#define Sv DECL	DI
#define Sw JEQ	a6
#define Sx JEQ	am
#define Sy JEQ	b4
#define Sz JMP	aw
#define Ta JMP	bb
#define Tb JMP	bz
#define Tbnd ·gcasmTrapBounds
#define Tc JMP	c0
#define Td JNE	ak
#define Te JNE	al
#define Tf JNE	an
#define Tg JNE	ap
#define Th JNE	aq
#define Ti JNE	aw
#define Tj JNE	az
#define Tk MOVBLZX	(SI)(R8*1), R9
#define Tl MOVL	$1, SI
#define Tm MOVL	$48, (SI)(R8*1)
#define Tn MOVL	(R9)(CX*1), CX
#define To MOVL	(R9)(R8*1), R8
#define Tp MOVL	132(SP), R9
#define Tq MOVL	156(SP), BX
#define Tr MOVL	180(SP), DI
#define Ts MOVL	60(SP), R11
#define Tsig ·gcasmTrapIndirectSig
#define Tt MOVL	64(SP), AX
#define Tu MOVL	68(SP), R8
#define Tv MOVL	80(SP), CX
#define Tw MOVL	84(SP), SI
#define Tx MOVL	88(SP), R8
#define Ty MOVL	CX, SI
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Tz MOVL	R10, R11
#define Ua MOVL	R10, R9
#define Ub MOVL	R15, AX
#define Uc MOVL	R15, BX
#define Ud MOVL	l0+8(FP), DX
#define Ue MOVL	l0+8(FP), R11
#define Uf MOVQ	120(SP), R12
#define Ug MOVQ	168(DX), DI
#define Uh MOVQ	8(R10)(SI*1), DX
#define Ui MOVQ	96(SP), R8
#define Uj MOVQ	·_consts+8(SB), R8
#define Uk BTL	$0, DX
#define Ul CMPL	R8, $3
#define Um CMPQ	R10, R8
#define Un JEQ	ae
#define Uo JEQ	ak
#define Up JEQ	ar
#define Uq JMP	aj
#define Ur JMP	ar
#define Us JMP	b6
#define Ut JMP	bw
#define Uu JNE	aa
#define Uv JNE	ao
#define Uw MOVL	(R8)(DI*1), R9
#define Ux MOVL	108(SP), R13
#define Uy MOVL	112(SP), R10
#define Uz MOVL	120(SP), R9
#define Va MOVL	124(SP), DI
#define Vb MOVL	128(SP), R11
#define Vc MOVL	128(SP), R15
#define Vd MOVL	140(SP), DI
#define Ve MOVL	148(SP), R8
#define Vf MOVL	52(SP), R8
#define Vg MOVL	56(SP), R9
#define Vh MOVL	60(SP), DX
#define Vi MOVL	80(SP), DI
#define Vj MOVL	92(SP), R12
#define Vk MOVL	DI, R9
#define Vl MOVL	R10, AX
#define Vm MOVL	R10, R13
#define Vn MOVL	R12, R13
#define Vo MOVL	R13, CX
#define Vp MOVL	R8, 64(AX)
#define Vq MOVL	R8, R11
#define Vr MOVL	R8, SI
#define Vs MOVL	R9, DI
#define Vt MOVL	R9, R8
#define Vu MOVL	SI, DI
#define Vv MOVLQSX	R8, R8
#define Vw MOVLQSX	SI, SI
#define Vx MOVQ	$0, (R9)(CX*1)
#define Vy MOVQ	(DX), DI
#define Vz MOVQ	(R8)(SI*1), R9
#define Wa MOVQ	104(SP), DI
#define Wb MOVQ	184(SP), R8
#define Wc MOVQ	192(SP), R9
#define Wd MOVQ	m+0(FP), R8
#define We ADDQ	R12, R8
#define Wf BSRQ	R9, R9
#define Wg CALL	R8
#define Wh CMPL	R13, $1
#define Wi CMPQ	R15, BX
#define Wj DECL	R10
#define Wk INCL	DX
#define Wl JEQ	ab
#define Wm JMP	b5
#define Wn JMP	bd
#define Wo JMP	bg
#define Wp JNE	a5
#define Wq JNE	a6
#define Wr JNE	ae
#define Ws JNE	ai
#define Wt JNE	as
#define Wu JNE	ax
#define Wv JNE	b1
#define Ww LEAL	(R11)(R12*1), R13
#define Wx LEAL	(R11)(R8*1), R15
#define Wy LEAQ	-1(BX), R15
#define Wz MOVB	R13B, (SI)(R15*1)
#define Xa MOVBLZX	(R13)(SI*1), R13
#define Xb MOVBLZX	R12B, R12
#define Xc MOVL	$1, R10
#define Xd MOVL	(R9)(DX*1), DX
#define Xe MOVL	116(SP), CX
#define Xf MOVL	124(SP), R11
#define Xg MOVL	132(SP), R11
#define Xh MOVL	136(SP), R9
#define Xi MOVL	56(SP), CX
#define Xj MOVL	72(SP), R10
#define Xk MOVL	88(SP), R10
#define Xl MOVL	AX, R10
#define Xm MOVL	BX, (DX)(CX*1)
#define Xn MOVL	CX, R10
#define Xo MOVL	CX, R12
#define Xp MOVL	R12, R11
#define Xq MOVL	l0+8(FP), SI
#define Xr MOVL	l5+28(FP), R13
#define Xs MOVLQSX	AX, R8
#define Xt MOVQ	(DI)(SI*1), R10
#define Xu MOVQ	(R10)(SI*1), R11
#define Xv MOVQ	160(SP), R9
#define Xw MOVQ	176(SP), R11
#define Xx MOVQ	216(SP), SI
#define Xy MOVQ	32(CX), DX
#define Xz MOVQ	88(SP), DI
#define Ya MOVQ	CX, R13
#define Yb MOVQ	R9, DX
#define Yc MOVQ	Ty0(SB), SI
#define Yd ADDL	$-32, R8
#define Ye CMPL	R8, $10
#define Yf CMPQ	DX, BX
#define Yg CMPQ	R8, R9
#define Yh CMPQ	R9, DI
#define Yi INCL	CX
#define Yj INCL	SI
#define Yk JEQ	a2
#define Yl JEQ	a7
#define Ym JEQ	ac
#define Yn JEQ	ag
#define Yo JEQ	ai
#define Yp JEQ	al
#define Yq JEQ	ap
#define Yr JEQ	b0
#define Ys JEQ	b2
#define Yt JMP	at
#define Yu JMP	bp
#define Yv JNE	a9
#define Yw JNE	ay
#define Yx JNE	b5
#define Yy JNE	b6
#define Yz LEAL	8(CX), R11
#define Za MOVBLZX	(SI)(R12*1), R12
#define Zb MOVBLZX	R9B, R9
#define Zc MOVL	(SI)(DX*1), DX
#define Zd MOVL	(SI)(DX*1), SI
#define Ze MOVL	100(SP), BX
#define Zf MOVL	100(SP), R10
#define Zg MOVL	160(SP), R11
#define Zh MOVL	160(SP), R9
#define Zi MOVL	56(SP), R10
#define Zj MOVL	BX, SI
#define Zk MOVL	R15, CX
#define Zl MOVL	R9, AX
#define Zm MOVL	l2+16(FP), R10
#define Zn MOVLQSX l3+20(FP), SI
#define Zo MOVQ	(SI)(DI*1), R8
#define Zp MOVQ	104(SP), R9
#define Zq MOVQ	144(SP), DI
#define Zr MOVQ	8(DI)(SI*1), SI
#define Zs MOVQ	8(R9)(R8*1), R8
#define Zt MOVQ	DI, R9
#define Zu MOVQ	SI, 104(SP)
#define Zv MOVQ	SI, 168(CX)
#define Zw MOVQ	Ty5(SB), SI
#define Zx NEGL	DI
#define Zy NEGQ	R8
#define Zz SHLL	CX, SI

TEXT ·Fn105(SB), $248-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Aoo;AtU;LEAL	-48(R9), R10;Aa3;AkG;Bob;Bja;CMPL	R12, $254;Abv;Bdh;BaO;Iw;JMP	e0;a1:;LEAL	41(DI), R10;Am8;Ow;Yl;LEAL	38(DI), R10;Am8;Ow;Sw;LEAL	24(CX), R10;Aac;Cc;Bj;Bs;Bz;Ec;JLS	dz;By;Ca;Apw;Ib;Yc;Su;JNE	dy;MOVL	DI, 96(SP);BaN;Ar;Br;Ch;Ap;Ci;Bc;Bv;Ff;Bb;Pc;Ed;AmO;AtW;Aho;Jw;JCS	a2;Fn;AfT;MOVQ	R10, 192(SP);LEAL	15(R8), R11;Blp;Bh0;BlA;LEAL	14(R8), R13;MOVL	R13, 164(SP);Ae6;a2:;Aiz;AnA;MOVBLZX	R11B, R12;LEAL	13(R8), R13;MOVBLZX	(SI)(R13*1), R15;Ac7;JCC	ai;AtI;LEAL	8(R8), AX;Bkx;De;AkZ;Gd;a3:;Lt;ADDL	$42, DX;AdC;Ms;Aao;Agc;Azc;Ck;Mu;Os;AqA;MOVW	$2, (SI)(R8*1);Ed;ADDL	$17, R8;Pg;Bu;Adc;Av;Fm;Ev;Bi;Dj;a4:;Sv;AkI;Av;Fm;Ev;Bi;Dj;a5:;Lw;Qw;MOVW	$42, (SI)(DX*1);Av;Fm;Ev;Bi;Dj;a6:;Gw;MOVW	$38, (R8)(CX*1);LEAL	12(BX), CX;MOVBLZX	(R8)(CX*1), DX;ORL	$16, DX;MOVB	DL, (R8)(CX*1);Jh;a7:;Gw;MOVW	$40, (R8)(CX*1);Bi;a8:;Aed;Bs;Hz;Cx;Bn;a9:;Bi;Dj;aa:;Av;Fm;Ev;Ai;Dj;ab:;BjN;Lz;Rx;Bq;Ge;Acs;Xp;Ao4;Ed;Aiz;Ab9;ac:;BaC;Be;Az;JGE	ad;BkX;MOVL	R11, 144(SP);Au2;MOVL	R15, 64(SP);Bly;Av;Ab;Al;Aj;Ak;Bc;AhV;AiD;Vd;Ed;Rx;Aiz;BjG;BjJ;Ab9;MOVL	64(SP), R15;Ba;BjN;ad:;AgM;Ac7;Wr;Biw;BTL	$4, R12;JCS	al;ae:;MOVL	(SI)(AX*1), DX;LEAL	(DX)(R15*4), DX;Eg;Azc;Cb;Hk;Av;Fj;Ao;Ab;Ah;Am;Bh;Awd;Fe;Ay;Cd;Lx;Bb;Rc;Aca;Aho;Ik;Aye;ApC;Azf;AyB;MOVBLZX	R10B, R15;AmC;AgP;Og;af:;Acb;Bq1;BTL	$1, R9;Ajq;Sc;Bp;Lm;Lz;Vk;Aiz;Ab9;Bq;Ed;Kw;ag:;Aca;ApC;Og;ah:;ANDL	$254, R9;BqB;Sc;Bp;Rm;Lz;Vk;Aiz;Ab9;Bq;Ed;ai:;Ayx;Kx;aj:;Aca;ApC;ak:;Aka;Ayx;Lz;Rx;Bq;Mw;al:;Cv;Uv;ANDL	$239, R12;Ayh;Acw;am:;BTL	$1, DI;JCS	aq;Lw;Qw;MOVW	$2, (SI)(DX*1);Azd;Ajm;Bsd;MOVBLZX	(SI)(R13*1), R8;CMPL	R8, DX;Abz;Av;Fm;Ev;Bi;Dj;an:;ANDL	$252, DI;Bqt;Av;Fm;Ev;Bi;Dj;ao:;AyA;Amw;Tg;MOVBLZX	(SI)(R9*1), DX;ANDL	$254, DX;MOVB	DL, (SI)(R9*1);ap:;Lw;Qw;MOVW	$3, (SI)(DX*1);Av;Fm;Ev;Jh;aq:;Aco;Pl;MOVBLZX	(R11)(SI*1), R12;El;Ok;Bg3;Za;El;Ok;LEAL	46(DI), R12;Za;St;Uu;ar:;MOVQ	R11, 192(SP);At3;Vn;MOVQ	R13, 184(SP);Ahw;Bek;Wt;LEAL	15(R8), R15;Bq3;INCL	AX;ANDL	$3, AX;Bqr;Yt;as:;Arb;Ti;LEAL	15(R8), R15;Bq3;INCL	AX;ANDL	$3, AX;Bqr;LEAL	8(R12), AX;ADDQ	AX, SI;At;ArJ;BcR;MOVQ	48(CX), AX;Ac9;JLS	br;MOVQ	40(CX), AX;Aq;MOVQ	(AX)(SI*1), DX;MOVQ	8(AX)(SI*1), SI;Bf;Yf;Adu;BlP;Ft;Av;Acv;Ai;Bw;Ch;Du;Ci;Aa;As;Auq;Cw;Dz;Ye;AbH;An4;Ayw;Ik;AgB;Bqv;Gb;Aco;Ed;Aiz;MOVQ	192(SP), R11;At3;MOVQ	184(SP), R13;Dn;Rx;at:;LEAL	8(R12), R15;AvX;At;Wy;AlG;Alv;Ox;JLS	bp;Als;Aq;BsW;Btj;Bf;Gx;Ae9;Ar;Av;Acv;Ai;Ch;Ap;Ci;Aa;As;Dz;Auq;au:;Ed;LEAL	14(R8), R10;MOVW	$0, (SI)(R10*1);BjS;Ahm;BTL	$4, R12;JCS	ax;Nu;Arq;Ahn;Fr;Ol;LEAL	46(R12), R13;Ahn;Wh;Wu;av:;Aw;AxD;AvV;At;Ka;Cs;Da;Co;JLS	bn;Cz;Aq;MOVQ	(R9)(SI*1), R13;Hs;Hl;Aam;Aay;Atv;Bx;Ch;Bm;Ci;Aa;Db;Bd;Xq;LEAL	15(SI), DI;BkZ;Os;LEAL	8(R8), R9;Bl7;Jq;aw:;Av;Fm;Ev;Ai;Dj;ax:;Alk;Ayt;Aaj;JEQ	ay;Abi;Ai;Fm;Dj;ay:;LEAL	13(R8), CX;MOVB	$0, (SI)(CX*1);Ao;Gw;MOVW	$0, (SI)(CX*1);MOVBLZX	(SI)(R11*1), CX;Agc;Zc;ANDL	$252, CX;Cv;SETNE	DL;AdE;ORL	DX, CX;MOVB	CL, (SI)(R11*1);Abi;Fm;Jh;az:;Blz;AkS;Ar;Fj;Ai;Ch;Ap;Ci;Aa;Db;MOVL	172(SP), SI;MOVBLZX	(CX)(SI*1), DI;Akn;Avw;Sl;Iz;Aal;Hj;CMOVLEQ	R8, R9;AvL;Bd;MOVB	DIB, (CX)(SI*1);Xq;Ab7;Os;AsI;b0:;Be;Az;JGE	b1;BnX;Ab;Al;Aj;Ak;Agd;Xq;Ab7;Os;AsI;Ba;Aa;b1:;Bnb;Brf;BfI;Ys;AwN;Yx;b2:;MOVBLZX	(CX)(DI*1), R12;AwN;Rn;Mr;Lk;b3:;Arq;Ai7;b4:;MOVB	R13B, (CX)(DI*1);Bqo;Ala;Wy;Aev;Aeo;Axe;JLS	bl;Aen;Al1;BmF;MOVQ	8(R15)(R13*1), DX;Bf;AmI;Adf;Md;b5:;LEAL	17(SI), R9;MOVB	$1, (CX)(R9*1);LEAL	13(SI), R9;MOVL	R9, 168(SP);MOVBLZX	(CX)(R9*1), R10;MOVB	R10B, 63(SP);MOVB	$0, (CX)(R9*1);ApC;MOVL	(CX)(R11*1), R12;AyB;Fr;Yy;De;Ht;Ji;b6:;LEAL	8(SI), DX;MOVL	DX, 164(SP);MOVL	(CX)(DX*1), DX;MOVL	(CX)(DX*1), DI;Cb;Bg;In;Dy;Ab;Ah;Am;Bh;Awd;Fe;Ay;Cd;Ei;Abc;Qf;AsJ;Ana;Bb;AeZ;Baj;Oh;b7:;Biy;Os;MOVBLZX	63(SP), R10;ApC;Cq;Aim;Nd;Aa;Xq;AzE;b8:;BjU;BeN;Ala;Wy;Aev;Aeo;Axe;AjI;Aen;Al1;BmF;BnK;Fy;AmI;Adr;MOVL	DI, 112(SP);AoX;Bk7;MOVQ	(R13), CX;Fj;Bdb;Ch;Bm;Ci;Bc;Pn;Bb;AbB;Xy;Hi;b9:;Pf;Hk;Av;An;Ao;MOVL	$7197328, DI;Ab;Ah;Am;Bh;CALL ·Fn105(SB);Fe;Ay;Cd;Lx;Bb;AgS;Lz;Bw;Mq;ba:;BjO;MOVBLZX	63(SP), DI;MOVB	DIB, (DX)(BX*1);MOVL	176(SP), BX;Gq;Nz;Pr;Aa8;Wn;bb:;Aa8;LEAL	15(CX), BX;MOVB	$0, (SI)(BX*1);BjO;MOVW	$0, (SI)(BX*1);MOVL	176(SP), BX;MOVBLZX	(SI)(BX*1), DI;ANDL	$-2, DI;Xh;ORL	R9, DI;Bqs;Bkt;ADDL	$46, R9;AbT;Jy;AbC;Ao;Gw;MOVW	$1, (SI)(CX*1);ORL	$2, DI;Bqs;Au;Fm;Mq;Jh;bc:;AaJ;Afu;Ajb;Aar;bd:;BjQ;MOVW	$0, (SI)(DI*1);Au;AkG;Ags;Gz;Mx;be:;Ao;Gw;MOVW	$46, (SI)(CX*1);Au;Fm;Mq;Jh;bf:;Av;Ae;Ad;bg:;Ac;bh:;Asv;Bq;Xp;Ua;Abc;AsJ;bi:;Be;Az;Ajz;MOVL	R9, 152(SP);Bds;BaR;Au;Ab;Al;Aj;Ak;Ay;Xx;Abc;AzB;AsJ;Asu;Ba;Asv;bj:;Jg;Bih;MOVBLZX	R11B, R12;MOVBLZX	R9B, R13;Aje;JLS	b7;AzD;AdO;LEAL	(R8)(R12*4), R8;Cm;Asn;Gy;Gl;Au;An;Ao;Ab;Ah;Am;Bh;Awd;Fe;Ay;Cd;Lx;Bcn;AnC;AsK;Ahm;Bb;Ag4;Asv;Xp;Ua;Bq;Abc;AsJ;AbE;bk:;Av;Ae;Ad;bl:;Ac;bm:;Gg;Ax;Ae;Ad;bn:;Ac;bo:;Ae;Ad;bp:;Ac;bq:;Au;Ae;Ad;br:;Ac;bs:;Bbf;AoC;Ar;Av;Fs;Ai;Ch;Ap;Ci;Bc;Bv;MOVL	164(SP), R13;MOVBLZX	(SI)(R13*1), DI;Akn;Avw;Sl;Qm;Aal;Hj;CMOVLEQ	R8, R9;AvL;Ff;MOVB	DIB, (SI)(R13*1);Fn;Ed;Rx;Bcl;An3;AhK;bt:;Be;Az;JGE	bu;Au2;Av;Ab;Al;Aj;Ak;Bc;AiD;Fn;Ed;Rx;Bcl;An3;AhK;MOVL	164(SP), R13;Ba;bu:;BrZ;BfV;Ajt;AwV;AjM;bv:;MOVBLZX	(SI)(R11*1), AX;AwV;Adw;De;JMP	bx;bw:;LEAL	1(AX), DX;ANDL	$3, DX;bx:;MOVB	DL, (SI)(R11*1);AeJ;At;Cb;Hk;MOVQ	48(CX), DX;CMPQ	DX, SI;JLS	cw;MOVQ	40(CX), DX;Aq;MOVQ	(DX)(SI*1), BX;Btd;Iv;Aw9;AbD;JMP	cv;by:;Bad;LEAL	5(R11), R12;Za;St;Ajw;Ub;Adl;bz:;LEAL	39(R11), R12;Za;El;JEQ	c0;Ub;Adl;c0:;LEAL	14(R8), R12;Ayu;CMPL	R13, $4;JCC	c1;Ub;Adl;c1:;Ub;Bek;JEQ	c2;Arb;JNE	cr;c2:;CMPL	AX, $94;JGT	cj;LEAL	-35(AX), R12;At7;CMPQ	R12, $27;JHI	cf;LEAQ ·Fn105_jt4075(SB), DX;JMP (DX)(R12*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8FC82D38;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7037D2C7;JMP c3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBBD65E90;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4429A16F;JMP ck;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x94EA2690;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B15D96F;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8584BBAC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7A7B4453;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x857EC0AD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7A813F52;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8AC2E3E6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x753D1C19;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x71EDA5F4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8E125A0B;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x71FE4D4B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8E01B2B4;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7734F3B4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x88CB0C4B;JMP ce;c3:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn112(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;c4:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL ·Fn109(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;c5:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL ·Fn114(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;c6:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL ·Fn115(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;c7:;LEAL	14(R8), R9;Biw;Aq5;JHI	cb;LEAL	18(R11), R12;Za;El;AbL;LEAL	19(R11), R12;Za;El;AbL;LEAL	23(R11), R12;Za;El;AbL;LEAL	24(R11), R12;Za;St;AjO;c8:;LEAL	15(R8), R12;Ayu;AgO;Ai7;Bqy;LEAL	8(DI), R13;AvV;At;Wy;AlG;Alv;Ox;JLS	dx;Als;Aq;BsW;Btj;Bf;Gx;JNE	dw;AtX;MOVL	R12, 176(SP);AtI;Ar;Av;Fs;Ai;Ch;Ap;Ci;Aa;As;Apz;Cw;Ahb;Bd;Aal;JLS	c9;Id;Abh;Ph;Ey;c9:;Bi;JMP	cy;ca:;Av;Fm;Ev;Ai;Dj;cb:;Av;Fm;Ev;Ai;Dj;cc:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn116(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;cd:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn113(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;ce:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn111(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;cf:;Xl;ADDL	$-10, AX;JEQ	cg;CMPL	AX, $3;Afe;cg:;LEAL	27(R11), R12;Za;St;JEQ	ch;Vl;Ae7;ch:;AmV;MOVW	$27, (SI)(DX*1);Av;Fm;Ev;Bi;Dj;ci:;Vl;Ae7;cj:;Xl;ADDL	$-95, AX;JEQ	cq;CMPL	AX, $1;JEQ	cp;CMPL	R10, $126;JEQ	co;Vl;ck:;ADDL	$-10, AX;JEQ	cl;CMPL	AX, $3;JNE	cm;cl:;Aiz;Gt;cm:;LEAL	45(R11), R10;Bq2;Ow;JEQ	cn;Aiz;Gt;cn:;Cb;Hk;Av;Fj;Cj;Ab;Ah;Am;CALL ·Fn117(SB);Bo;Ay;Ly;Fm;Hp;Au;Dj;co:;Cb;Hk;Av;Fj;MOVL	$126, CX;Acu;Ab;Ah;Am;Bh;Is;CALL ·Fn108(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;cp:;Cb;Hk;Av;Fj;MOVL	$96, CX;Acu;Ab;Ah;Am;Bh;Is;CALL ·Fn108(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;cq:;Cb;Hk;Av;Fj;Cj;Nw;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn110(SB);Fe;Ay;Ly;Fm;Hp;Au;Dj;cr:;AmV;MOVW	$5, (SI)(DX*1);LEAL	17(R8), DX;AbS;Cv;JNE	cu;Agc;Azc;AxR;AnC;Ams;JEQ	cs;Ai2;AdO;JMP	ct;cs:;BaZ;ArE;MOVL	DX, 176(SP);Jj;Bgq;Ck;Ani;CMOVLNE	R10, DI;BkT;Any;AcL;SHLL	$2, DI;Av;Cj;Ab;Ah;Am;Aml;Bo;Ay;Cd;Ei;Acb;Bag;Bne;Cw;Lz;Ko;AsN;Lv;AaZ;ct:;Ahc;Bbr;LEAL	(R8)(DI*4), DX;Eg;MOVL	$1, (SI)(DX*1);Ayu;cu:;LEAL	-4(R13), DX;MOVB	DL, (SI)(R12*1);Av;Fm;Ev;Jh;cv:;Mn;Ax;Ae;Ad;cw:;Ac;cx:;Ma;Js;cy:;BkH;Be;Az;JGE	cz;Ap4;Ab;Al;Aj;Ak;AaG;AiA;Apz;Ba;Aa;cz:;AsM;Tk;Mb;Sp;Ahh;Aca;Fk;At;Mz;Gv;Jc;Gc;JLS	dv;Jb;Aq;Xu;Uh;Bf;Iy;JNE	du;Ar;Aw;Ai;Ch;Ap;Ci;Aa;As;Apz;Cw;Ahb;Ov;Akg;Jg;Aji;JCS	cx;AwN;JHI	d3;Oc;SETHI	R9B;Zb;d0:;CMPL	R8, $41;JEQ	d1;CMPL	R8, $46;JNE	d2;d1:;MOVL	176(SP), R12;Ayu;AgO;Ai7;Bqy;Ab9;AvV;At;AgN;Gv;Jc;Gc;JLS	dt;Jb;Aq;MOVQ	(R10)(SI*1), R15;Uh;Bf;Wi;JNE	ds;Apc;BaP;AtQ;Ar;Aw;Ai;Ch;Ap;Ci;Aa;As;Bd;Ai;JMP	d5;d2:;Gb;Ma;If;d3:;Gb;Ma;If;d4:;MOVL	R10, 160(SP);Bbt;Ar;Aw;Ai;Ch;Ap;Ci;An0;Al7;Aqj;MOVL	160(SP), DI;Amq;Kd;CMOVLEQ	SI, DI;Aa;As;Bd;Tu;LEAL	(R8)(DI*1), CX;d5:;Atj;Be;Az;JGE	d6;Au1;Ab;Al;Aj;Ak;Lr;Aem;Ba;Aa;d6:;Apz;Cw;Lg;Avy;Ps;JGT	d7;Im;Al8;JEQ	d9;Ps;JNE	d8;JMP	dc;d7:;Ul;JLE	dd;Ajf;JEQ	dc;Im;d8:;AwI;JNE	dd;d9:;AsM;Tk;Ac4;JNE	da;Fi;JMP	db;da:;AxB;BeZ;db:;MOVB	R11B, (SI)(R8*1);An3;Agz;At;Rq;Aeu;AiG;Su;JLS	dr;AiE;Aq;BsQ;Btg;Bf;Od;JEQ	d4;JMP	dq;dc:;Bi;JMP	de;dd:;Ahx;Cv;JEQ	di;de:;Ud;LEAL	13(DX), DI;Qb;Abc;Qf;AmF;JNE	df;MOVL	$23, DI;JMP	dg;df:;MOVL	$18, DI;dg:;JNE	dh;MOVL	$24, R9;JMP	dj;dh:;MOVL	$19, R9;JMP	dj;di:;Ud;Abc;MOVL	$19, R9;MOVL	$18, DI;dj:;MOVBLZX	CL, R10;Cu;JNE	dk;Fm;Ev;Ai;Dj;dk:;Mk;CMPL	R11, $46;JEQ	dl;Vk;dl:;Aco;AvL;Cr;Qb;AgH;JEQ	dm;Fm;Ev;Ai;Dj;dm:;Fn;AeD;MOVW	R9, (SI)(DI*1);LEAL	-1(CX), DI;LEAL	17(DX), R9;MOVL	180(SP), R11;Ahm;CMPL	R10, $5;ArY;Atq;CMOVLCS	R13, DI;MOVB	DIB, (SI)(R11*1);Ayx;Ck;JEQ	dn;Fm;Ev;Jh;dn:;CMPL	R10, $5;CMOVLCS	R15, R13;Asn;LEAL	4(DX), R9;AnC;Ams;JEQ	do;Ax0;Afp;JMP	dp;do:;Blz;Ba6;Jj;ADDL	$8, DX;MOVL	DX, 180(SP);Bgq;Ck;AbW;Bfn;Bav;Any;Ej;AlW;Ab;Ah;Am;Aml;Bo;Ay;Cd;Ei;Tr;Bag;Bne;Cw;BjL;Ab1;Hp;Au;Lg;Kp;Vs;dp:;LEAL	1(DI), DX;MOVL	DX, (SI)(R8*1);LEAL	(CX)(DI*4), CX;Dx;Bp4;AdE;Azl;LEAL	(DX)(DI*1), DX;LEAL	2(DX), DX;MOVL	DX, (SI)(CX*1);Fm;Ev;Jh;dq:;Gg;Ae;Ad;dr:;Ac;ds:;Io;Ae;Ad;dt:;Ac;du:;Fq;Ae;Ad;dv:;Ac;dw:;Ae;Ad;dx:;Ac;dy:;Gk;Ax;Ae;Ad;dz:;Ac;e0:;Bj;Em;JGE	e1;AoY;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Aut;Fm;Mj;ApC;Acm;Eb;Aa;e1:;LEAL	(R12)(DI*1), R13;Ek;MOVBLZX	(R13)(R8*1), R13;Wh;JEQ	e2;Gr;JMP	e4;e2:;CMPL	R12, $37;JLS	e3;No;JMP	e4;e3:;Vn;Ml;Vo;MOVL	$3087040463, R15;Bpi;Df;e4:;Ai6;LEAL	(R12)(R9*1), R13;LEAL	-48(R13), R13;Ek;MOVB	R15B, (R8)(R13*1);Ku;AwQ;JNE	e0;Acs;Oz

TEXT ·Fn106(SB), $112-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;LEAL	-2(DI), R8;Kl;CMPL	R8, $16;JCC	a1;LEAL	14(BX), R8;ArU;Bix;Amt;JCC	aw;Apc;AkQ;Xn;MOVQ	R10, 88(SP);AxG;Aii;BhY;Ba9;Ig;a1:;Ck;La;Ne;MOVQ	DI, 88(SP);LEAL	15(BX), R8;Apc;AaA;Aia;LEAL	14(BX), R11;Act;Jp;a2:;AgH;Pc;LEAL	14(BX), DI;MOVBLZX	(R9)(DI*1), R8;Ul;JHI	a6;Bk3;Gz;Bdj;Ars;Aia;Yz;Act;Dj;a3:;LEAL	-18(DI), CX;Amo;JCC	a4;Bi;Hh;a4:;Ai;a5:;Bs;Hz;Cx;Bn;a6:;Dx;Tn;ADDL	$-10, CX;Adc;CMPL	CX, $3;Adc;LEAL	-4(R8), CX;MOVB	CL, (R9)(DI*1);Bs;Cl;Cx;Bn;a7:;Ao;AiI;Nb;Ni;Agq;Kh;a8:;ArL;Az;JGE	a9;Ap1;Ab;Al;Aj;Ak;Ao;AaW;AiI;Aer;Kh;Nb;Ba;Aa;a9:;MOVL	(R9)(R8*1), SI;Arf;Mu;Aw4;Nl;aa:;MOVBLZX	(R9)(R10*1), R12;Aw4;Kc;Mr;Gd;ab:;Arq;Ai7;ac:;MOVB	R13B, (R9)(R10*1);Ai5;Ha;AbQ;AiK;AiH;Bgh;JLS	af;AiF;Hd;MOVQ	(R9)(R13*1), R15;MOVQ	8(R9)(R13*1), DX;Bf;Wi;Wr;MOVL	R12, 72(SP);Aio;Ar;Br;Ai;Af;Ap;Ag;Aa;As;AaW;Ayl;Sc;ADDL	$-4, R9;Oa;Pi;Ac4;Xc;CMOVLEQ	R9, R10;AeG;Biz;Ov;Ayi;Aw0;JCS	a7;Ao;Ni;Agq;Pa;ad:;Ev;Hn;ae:;Io;Ae;Ad;af:;Ac;ag:;Ba0;MOVL	R13, 72(SP);Ar;Br;Ai;Af;Ap;Ag;Aa;Kl;Nb;MOVBLZX	(R11)(R9*1), SI;AfM;ADDL	$-4, DI;Zx;Na;AeS;Qc;CMOVLEQ	DI, R8;ADDL	R8, SI;Hf;MOVB	SIB, (R9)(R11*1);Ao;An;Ki;Kh;Cn;Xz;ah:;Bj;Em;JGE	ai;Ap1;Ax;Ab;Al;Aj;Ak;Ao;An;Xz;Ki;Aer;Kh;Nb;Eb;Aa;ai:;MOVL	(R9)(DI*1), R12;Abq;Re;Aq6;Pe;Abq;aj:;MOVBLZX	(R9)(R8*1), R13;Td;Gr;Rg;ak:;Bg9;Be0;al:;MOVB	R15B, (R9)(R8*1);AvT;Ha;Bj;Bs;Bz;Axf;JLS	av;By;Hd;MOVQ	(R9)(SI*1), R15;Hs;Iv;Ox;Yn;Rh;am:;CMPL	R12, $62;Lb;LEAL	15(BX), R8;ArU;Ik;AgB;Bqu;AaA;AvT;Ha;Bj;Bs;Bz;Axf;JLS	at;By;Hd;Bs6;Hs;Iv;Ks;Wt;Apc;Aia;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Ir;ADDL	$14, DI;En;MOVB	$0, (SI)(DI*1);MOVQ	88(SP), R9;Ay9;CMPL	R9, $32;Abz;Aal;Abz;Bi;Mq;Hh;an:;Ql;BqN;Aal;Uv;Iw;Kb;ao:;AjS;AcZ;ap:;MOVB	R12B, (SI)(R10*1);Kh;Jn;At;Fv;Ej;Fp;Fa;JLS	ar;Fo;Aq;Aei;Ib;Bf;Dp;Th;Bk3;Ape;Ad7;Ar;Aw;Ai;Af;Ap;Ag;Do;Fg;Hb;Nc;MOVBLZX	(R9)(DI*1), R10;Mi;ADDL	$-3, R11;Aqi;Bkj;Abq;AyL;CMOVLEQ	R11, R12;ADDL	R12, R10;MOVB	R10B, (DI)(R9*1);AiL;Cl;Cx;Bn;aq:;Bt;Ae;Ad;ar:;Ac;as:;Fq;Ax;Ae;Ad;at:;Ac;au:;Io;Ax;Ae;Ad;av:;Ac;aw:;SUBL	DI, R10;Bqu;Bs;Cl;Cx;Bn;ax:;Ao;Bk;Ki;Nt;AhW;Ni;Agq;BnQ;ay:;ArL;Az;JGE	az;Ap1;Ab;Al;Aj;Ak;Ao;Bk;Ki;Aer;BnQ;Akz;Nt;AhW;Ba;Aa;az:;Ay7;At1;ADDL	$-9, SI;Abt;JGT	b0;Bbg;Beo;Ys;Abt;Wv;Us;b0:;CMPL	SI, $3;JLE	b7;CMPL	SI, $4;AbA;Bbg;b1:;AqY;Yx;b2:;MOVBLZX	(R9)(R12*1), SI;AqZ;Rn;Gr;Lk;b3:;LEAL	1(SI), R15;Be0;b4:;MOVB	R15B, (R9)(R12*1);Amh;Ha;Wy;Aev;Aeo;CMPQ	R15, R9;JLS	b9;Aen;Hd;MOVQ	(R9)(R15*1), BX;MOVQ	8(R9)(R15*1), R9;Bdv;Ari;JNE	b8;Ak6;Ad2;Auh;Br;Ai;Yb;Af;Ap;Ag;Aa;As;AaW;Ayl;Sc;ADDL	$-4, R9;Oa;AaU;Ac4;Xc;CMOVLEQ	R9, R10;AeG;Biz;Ov;Ayi;Akz;Qy;JCS	ax;Ni;Agq;Af4;Mm;Bk;Sz;b5:;Ev;Hn;b6:;MOVB	$0, (R9)(R8*1);Li;Cl;Cx;Bn;b7:;Ev;Hn;b8:;Mn;AcK;Ae;Ad;b9:;Ac;Gn

TEXT ·Fn108(SB), $104-28
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;AgG;Lj;LEAL	26(SI), R10;ArT;Cu;La;LEAL	29(SI), R10;ArT;Ow;Yk;Hn;a1:;LEAL	25(SI), R10;ArT;Cu;La;LEAL	28(SI), R10;ArT;Cu;Adc;a2:;AfT;MOVQ	R10, 72(SP);Bi7;Amv;Abw;De;Dj;a3:;Bhh;Aie;Bh0;Ba0;De;Pa;a4:;Ej;Bl;Cx;Bn;a5:;Hq;Bk;Agj;Kg;AhS;It;Bbx;Ni;An;Fd;a6:;Bk9;Fv;Ob;JGE	a7;MOVQ	R9, 80(SP);Bq;Ab;Al;Aj;Ak;Ao;Az1;An;Fd;Bk;MOVQ	80(SP), R9;Agj;Kg;AhS;Qs;Aa;a7:;MOVBLZX	(R9)(R11*1), R13;AgO;Ai7;MOVB	R13B, (R9)(R11*1);BeQ;Ha;Fv;Ej;Fp;Yg;JLS	bl;Fo;Hd;Bs5;Zs;MOVQ	Ty1(SB), R9;Bgh;Ads;Ais;Fs;Ai;Mp;Af;Ap;Ag;Aa;As;AuG;Cw;Bd;Aky;Mb;Af7;Bf4;Aao;Hq;Bk;Agj;Bbx;It;An;Ni;Fd;a8:;Bla;LEAL	17(BX), R11;Aie;MOVBLZX	(R11)(R9*1), R12;El;Rb;AgG;If;a9:;LEAL	12(DI), R12;BeQ;Ha;Fv;Ej;Fp;Yg;JLS	bj;Fo;Hd;Bs4;Zs;MOVQ	Ty2(SB), R9;CMPQ	R12, R9;AbJ;Af9;Fs;Mp;Af;Bm;Ag;Aa;Kl;En;Ao;AgG;AdU;An;Fd;Bk;Agj;Kg;aa:;Wl;LEAL	29(SI), R12;Ahk;St;Ym;Ky;ab:;LEAL	28(SI), R12;Ahk;El;Rc;ac:;LEAL	14(BX), R12;Ahk;Aq5;AjA;AmQ;MOVBLZX	(R9)(R12*1), R13;MOVBLZX	DL, R15;CMPL	R13, R15;JHI	ad;Ba0;LEAL	15(BX), R13;MOVL	R13, 60(SP);LEAL	8(DI), R15;AtK;Rj;ad:;AgG;Ig;ae:;AgG;Ig;af:;ADDL	$25, SI;Am9;Abt;Lb;MOVBLZX	DL, SI;CMPL	SI, $3;JCS	a4;LEAL	24(DI), SI;Bmh;AxG;AkV;LEAL	8(DI), R13;Ba8;Jp;ag:;Ar;Av;MOVL	l2+16(FP), BX;Ai;Af;Ap;Ag;Aa;Kl;En;Ao;AdU;An;AhT;Bk;Agj;Kg;Ach;As5;ah:;Fv;Ob;JGE	ai;MOVQ	R9, 88(SP);Bq;Ab;Al;Aj;Ak;Ao;AdU;An;AhT;Bk;MOVQ	88(SP), R9;Agj;Kg;Ach;As5;Qs;Aa;ai:;MOVL	(R9)(R10*1), R15;Bek;Mv;Arb;Abz;ADDQ	SI, R9;Ha;Fv;Ej;Fp;Yg;JLS	ax;Fo;Hd;MOVQ	(R9)(R8*1), R15;Zs;Au3;CMPQ	R15, R9;Ti;Af9;Fs;Mp;Af;Bm;Ag;Bc;Bv;Fu;Bb;Pe;BnG;Qf;CMPL	R9, $96;Yp;Pi;Ana;Aal;Rm;Id;Og;aj:;AmM;Sp;ak:;Bii;Vg;Fk;At;Gp;Ago;ApP;Es;JLS	av;ApJ;Aq;Apv;Km;Bf;Gx;Yn;Rh;al:;Av;Kp;Hn;am:;Lw;AwC;Av;AdU;An;Kg;Ni;Kp;Bk;Kb;an:;AgG;Kb;ao:;AgG;ap:;MOVL	$26, SI;MOVL	$25, R10;CMOVLEQ	R10, SI;AeD;MOVW	SI, (R9)(DI*1);MOVBLZX	(R9)(R11*1), SI;Dd;Wt;Zj;MOVL	(R9)(SI*1), DI;Aru;BrT;AwO;Aap;Ahe;Tn;Ur;aq:;Aey;Pz;AdA;Ak5;LEAL	(DI)(DI*1), R8;Ck;AbW;CMOVLNE	R8, CX;BkE;MOVL	(R9)(SI*1), BX;Bg;AlW;Ab;Ah;Am;Aml;Bo;Ay;Bnu;Lx;Az9;MOVL	AX, (R9)(SI*1);Aep;MOVL	(R9)(SI*1), DI;An;Hp;Au;AdU;ar:;LEAL	1(DI), R10;MOVL	R10, (R9)(SI*1);LEAL	(CX)(DI*4), CX;Dx;MOVL	$18, (R9)(CX*1);as:;LEAL	14(BX), CX;MOVB	$0, (R9)(CX*1);AjU;MOVB	DL, (R9)(CX*1);at:;Ej;Cl;Cx;Bn;au:;Ae;Ad;av:;Ac;aw:;Io;Dn;Ae;Ad;ax:;Ac;ay:;Rc;az:;ADDL	$26, SI;Am9;Abt;Lb;MOVBLZX	DL, SI;CMPL	SI, $2;JLS	a4;AgG;Kb;b0:;Ais;Fs;Ai;Mp;Af;Ap;Ag;Aa;Kl;En;Ao;AdU;An;Fd;Bk;Agj;Kg;AhS;MOVL	60(SP), R13;Sa;b1:;Fv;Ob;JGE	b2;MOVQ	R9, 80(SP);Bq;Ab;Al;Aj;Ak;Ao;AdU;Fd;Bk;MOVQ	80(SP), R9;Agj;Kg;AhS;MOVL	60(SP), R13;Sa;Qs;Aa;b2:;MOVL	(R9)(R10*1), BX;CMPL	BX, $32;Oe;CMPL	BX, $9;Yy;b3:;MOVBLZX	(R9)(R13*1), DX;CMPL	BX, $9;Ro;De;Wm;b4:;Wk;ANDL	$3, DX;b5:;MOVB	DL, (R9)(R13*1);ADDQ	R15, R9;Ha;Fv;Ej;Fp;Yg;JLS	bh;Fo;Hd;MOVQ	(R9)(R8*1), DX;Zs;Bf;Yf;Yr;Wo;b6:;LEAL	24(DI), R13;Amh;Ha;Fv;Ej;Fp;Yg;JLS	bf;Fo;Hd;Bs5;Zs;Fy;Od;Aax;Af9;Fs;Mp;Af;Bm;Ag;Bc;Bv;Ff;Bb;Rp;AuG;Cw;Aqz;Adp;Lw;AwC;Ta;b7:;Ul;JNE	b8;Lw;AwC;Ta;b8:;At3;CMPL	R12, $96;Av;Nx;AdU;Bk;Agj;Kg;It;Ni;An;Fd;Ig;b9:;AhU;Qb;Ck;AgR;Lw;AwC;Ta;ba:;Bk;Bhf;Di;At;Jj;AcL;Alw;Fa;AjH;Alt;Aq;Aui;Ib;Fh;Gx;Ag3;Ar;Av;Fs;Af;Ap;Ag;Bc;Bv;Ff;Fn;CMPL	DI, $96;bb:;Nr;Bie;MOVL	$29, DX;MOVL	$28, DI;CMOVLEQ	DI, DX;Bk;AeD;MOVW	DX, (SI)(DI*1);Av;It;Yt;bc:;Ae;Ad;bd:;Ac;be:;Gg;Ae;Ad;bf:;Ac;bg:;Au;Ae;Ad;bh:;Ac;bi:;Gk;Dn;Ae;Ad;bj:;Ac;bk:;Gg;Dn;Ae;Ad;bl:;Ac;Gn

TEXT ·Fn109(SB), $136-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	14(DI), R9;ArU;Cu;Hx;LEAL	17(DI), R10;BqU;Cu;Hx;LEAL	22(DI), R10;Am8;Ow;Wp;a1:;Ars;Acr;Bja;MOVBLZX	(R10)(R8*1), R13;Abq;La;Iw;Cg;a2:;AxA;AcZ;a3:;Bqw;ArC;We;Cc;Bj;Bs;Bz;Ec;JLS	bj;By;Ca;Ale;Ju;Iv;Aam;AbJ;Ak2;AoU;MOVQ	R11, 96(SP);AtF;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Ir;LEAL	17(DI), R8;MOVL	R8, 80(SP);Bir;Bd;Bp;Lb;Kk;LEAL	12(R9), R10;Jn;At;Mz;Gv;Jc;Gc;JLS	bh;Jb;Aq;BmS;Agl;Fh;Iy;AbI;Bx;Gu;Af;Bm;Ag;Aa;As;Bd;Ir;Op;a4:;Ai;Iq;a5:;Bs;Bl;Cx;Bn;a6:;Ba1;Ad7;Ft;Aw;Dy;Bw;Af;Du;Ag;AaV;Al7;Aqj;Ns;Amq;Cl;CMOVLEQ	SI, AX;Do;Fg;Po;AdV;LEAL	(R8)(AX*1), CX;Iu;Op;Cn;Ir;a7:;Ah5;Be;Az;JGE	a8;Zu;Ab;Al;Aj;Ak;Xi;Ot;Ir;Op;Ba;Aa;a8:;Ge;If;a9:;Acx;Ft;Aw;Ai;Bw;Af;Du;Ag;Aa;As;Bd;Xi;Ir;Op;Nr;aa:;AkL;Be;Az;JGE	ac;Bdp;Ab;Al;Aj;Ak;Xi;Nr;BmZ;Ir;Op;Ba;Aa;Gd;ab:;Ft;Aw;Nx;Bw;Af;Du;Ag;Aa;As;Bd;Xi;Nr;Ir;Op;ac:;Be;Az;JGE	ad;AuZ;Ab;Al;Aj;Ak;Xi;Nr;Aul;Ir;Op;Ba;Aa;ad:;Aer;AnC;Tz;Avx;Ow;JGT	ae;Aa6;ADDL	$-9, R11;Yn;Ow;Pd;Kb;ae:;Ajd;JLE	ar;BfC;Yq;Aa6;af:;Aq6;Pw;ag:;Xk;Ana;Bg5;Ai7;Ms;Mv;Mk;LEAQ	(SI)(R11*1), R15;Be;Abq;AyL;CMOVLEQ	R12, R13;Bqx;MOVLQSX	(R15), SI;Li;AiH;Aam;JLS	bf;AiF;Aq;MOVQ	(SI)(R13*1), R15;Bto;Bf;Wi;Wl;Adj;ah:;BfM;Ok;Ms;Yo;Zm;Kx;ai:;MOVBLZX	CL, R10;Cu;Rm;Zm;Kx;aj:;Zm;LEAL	17(R10), R11;Ahl;Oc;Pe;MOVBLZX	(SI)(R8*1), R11;Oc;Sx;At2;LEAL	12(R11), R12;AeJ;At;Rq;Aeu;AiG;Su;Ae3;AiE;Aq;Bb4;AuI;Fh;Od;Adq;Bx;Lf;Af;Bm;Ag;Aa;Db;Aes;Anw;Tx;MOVBLZX	(R8)(CX*1), R9;Amq;Td;Ht;Rg;ak:;LEAL	1(R9), DI;ANDL	$3, DI;al:;Bd;Op;Ni;Zm;AaX;Mo;AfU;MOVL	$2, R13;Xi;Ir;Fc;am:;AaX;Ahm;Ku;LEAL	1(DX), R13;AcZ;an:;Ayg;Ah0;AeJ;At;Wy;Aev;Aeo;Ox;JLS	b9;Aen;Aq;BmU;BnO;Bf;Yf;Rb;Ji;ao:;As8;LEAQ	(SI)(R15*1), DX;Be;Abq;ArZ;CMOVLEQ	R8, R13;Bqx;MOVLQSX	(DX), SI;Li;AiH;Aam;AjH;AiF;Aq;MOVQ	(SI)(R13*1), DX;Bto;Bf;Yf;Sw;Aas;ap:;Ms;Aap;Ii;Id;Ph;Pb;aq:;Vk;LEAL	13(DI), R10;Bq2;AnD;Jf;Avi;Zb;Ge;Xc;Bi;Ph;Pb;ar:;Ms;Agu;Rr;Id;Fi;as:;Vj;Za;St;Nm;CMPL	DX, $3;JCS	at;Dc;Add;LEAL	14(DI), R11;Ahm;Aq5;JLS	b1;at:;MOVBLZX	CL, R11;Cv;BdU;Xb;Dc;BdV;AyC;ORL	R13, R12;Bp;AbH;AcC;ADDL	$17, R13;Ahn;NOTL	R13;ORL	R12, R13;Sq;JCC	av;Ev;Hh;au:;AcC;ADDL	$22, R13;Ahn;NOTL	R13;ORL	R12, R13;Sq;JCC	av;Ev;Hh;av:;Bl9;Cu;Ade;Ayw;Cu;Ti;Af7;LEAL	12(R10), R12;AeJ;At;Rq;Aeu;AiG;Su;JLS	b7;AiE;Aq;Bb4;AuI;Fh;Od;Yy;Act;MOVL	CX, 60(SP);Bx;Kj;Af;Bm;Ag;Aa;As;Bd;Az6;Ir;Op;As3;Nb;aw:;LEAL	14(DI), DX;LEAL	-1(CX), R10;MOVBLZX	(SI)(DX*1), R12;BfK;ArY;Aa5;CMOVLCS	R13, R10;MOVB	R10B, (SI)(DX*1);MOVBLZX	(SI)(R8*1), DX;Cv;AgQ;Bp;Jq;ax:;BfK;CMOVLCS	R15, R13;Pk;Bju;AxP;AyV;AgI;JEQ	ay;LEAL	8(DI), CX;Afp;Ky;ay:;Bn7;Ba1;AkX;LEAL	8(DI), DX;AoK;AdB;Axn;Bu;AbW;CMOVLNE	R9, CX;BkF;Any;Ez;AlW;Ab;Ah;Am;Aml;Bo;Ay;Cd;Ei;AaY;Bag;Jm;Il;As3;Aot;Oo;Hp;Au;Ko;az:;LEAL	1(R8), DI;AkI;LEAL	(CX)(R8*4), CX;Dx;Bp4;AdE;ADDL	$2, DX;MOVL	DX, (SI)(CX*1);Bp;b0:;BiJ;MOVL	$22, DX;CMOVLNE	DX, CX;Lw;Qw;MOVW	CX, (SI)(DX*1);Mc;b1:;Fn;LEAL	4(DI), R9;MOVW	$14, (SI)(R9*1);Pg;Bu;Ag1;Bhf;Di;At;Jj;Ej;Fp;Fa;JLS	b5;Fo;Aq;Aba;Ib;Fh;Kt;Ro;AtC;Bx;Fs;Af;Bm;Ag;Bc;Bv;Ff;Av;AfR;b2:;MOVB	$0, (SI)(R11*1);b3:;Li;Cl;Cx;Bn;b4:;Dr;Ae;Ad;b5:;Ac;b6:;Gg;Ae;Ad;b7:;Ac;b8:;Au;Ae;Ad;b9:;Ac;ba:;Gg;Ae;Ad;bb:;Ac;bc:;Au;Ae;Ad;bd:;Ac;be:;Io;Ae;Ad;bf:;Ac;bg:;Fq;Ae;Ad;bh:;Ac;bi:;Gg;Ax;Ae;Ad;bj:;Ac;Gn

TEXT ·Fn114(SB), $144-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	14(BX), R9;ArU;Ajd;JHI	a9;LEAL	16(DI), R10;ArN;Dc;Hx;LEAL	21(DI), R11;AdD;Dc;Hx;LEAL	44(DI), R11;AdD;Oc;Ll;a1:;Bhh;Xo;AyX;MOVBLZX	(R11)(R8*1), R15;CMPL	R13, $9;La;Mr;Cg;a2:;LEAL	1(R15), R13;Ai7;a3:;MOVB	R13B, (R8)(R11*1);BhY;AvU;Cc;Bj;Bs;Bz;Ec;JLS	cr;By;Ca;Bs9;Ib;Iv;Ox;AjP;Ak2;AoU;Aif;Bof;BlL;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Bk;LEAL	44(DI), R8;Pg;Bd;Bu;Lb;Ui;Hh;a4:;Ui;Qf;CMPL	R9, $43;Sw;a5:;Ai;AbF;a6:;AaW;Bq1;Mb;Sp;BqB;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	c3;Jb;Aq;Xu;Uh;Bf;Iy;Ag8;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Jm;Cw;Bd;Ajh;Rk;Ki;Tk;Mb;Sp;Rf;a7:;Ai;If;a8:;Ai;Ax;If;a9:;Ai;Ax;aa:;Li;Hz;Cx;Bn;ab:;Be;Az;JGE	ac;Bl9;Zu;Ab;Al;Aj;Ak;Ot;Jm;Ki;As3;Ba;Aa;ac:;Ahh;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	c1;Jb;Aq;Xu;Uh;Bf;Iy;JNE	c0;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Jm;Cw;Bd;Lg;Avy;Ps;JGT	ad;Im;Al8;Rc;Ps;Wr;Uq;ad:;Ul;JLE	ah;Ajf;Re;Im;ae:;AwI;Pw;af:;Ki;Tk;Ac4;Lm;Id;Rf;ag:;Mb;Sp;Rf;ah:;Li;Bl;Cx;Bn;ai:;ApI;Av;Jm;Ax;Mq;aj:;Be;Az;JGE	ak;MOVQ	SI, 128(SP);Ab;Al;Aj;Ak;MOVQ	128(SP), SI;Jm;Ba;Aa;ak:;Cw;CMPL	R8, $13;Sx;Nc;Aho;AeS;Te;Gs;Fc;al:;Axy;AqN;Fc;am:;Ki;Tk;Mb;Sp;Ahh;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	bz;Jb;Aq;Xu;Uh;Bf;Iy;AjM;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Jm;Cw;Bd;Ye;Uv;Nc;Ayy;Adb;AqN;an:;BqA;Op;Di;At;Mz;Gv;Jc;Gc;JLS	bx;Jb;Aq;Xu;Uh;Bf;Iy;Adw;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Jm;Cw;ao:;Ajh;Ag1;AyO;Gt;ap:;Gf;aq:;BkM;Be;Az;JGE	ar;Zu;Ab;Al;Aj;Ak;As1;Ot;Jm;Ba;Aa;ar:;Ki;Tk;Mb;Sp;Ahh;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	bv;Jb;Aq;Xu;Uh;Bf;Iy;Afb;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Jm;Cw;Bd;Aky;Im;Ra;Ajh;Yq;Wj;Ag1;Yt;as:;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Jm;Cw;at:;Be;Az;JGE	au;Bdp;Af3;Ab;Al;Aj;Ak;BmZ;Jm;Ih;Ba;Aa;au:;Lg;Avy;Ps;JGT	av;Im;Al8;AgQ;Ps;Ti;Ta;av:;Ul;JLE	b1;Ajf;AgR;Im;aw:;AwI;Ado;ax:;Ki;Tk;Ac4;Yw;Id;Ky;ay:;Mb;Sp;az:;Ahh;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	bt;Jb;Aq;Xu;Uh;Bf;Iy;Oy;JMP	bs;b0:;Ad4;Kz;b1:;Vt;b2:;Kk;LEAL	24(R9), R10;AfX;Lk;b3:;Ar;Av;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Jm;Cw;Kk;Ho;b4:;Be;Az;JGE	b5;AuZ;Ad9;Ab;Al;Aj;Ak;Aul;Jm;Tu;Kk;Ho;Ba;Aa;b5:;Aqz;AbB;Ul;AbB;Jn;At;Jj;Ej;Fp;Fa;JLS	bl;Fo;Aq;BmL;Ju;Fy;Iy;Ads;Bx;Gu;Af;Bm;Ag;Bc;Bv;Fu;Bb;JNE	b8;Ui;Qf;Ql;Ana;Aal;Yy;Id;AbE;b6:;AmM;Sp;b7:;Bii;Iz;Fk;At;Gp;Ago;ApP;Es;JLS	bj;ApJ;Aq;Alc;Er;Bf;Gx;Oe;Oh;b8:;Av;Kk;Dm;Jm;b9:;LEAL	24(R9), R8;Di;At;Jj;Ej;Fp;Fa;JLS	bh;Fo;Aq;BbZ;Ju;Fy;Dp;AbI;Bx;Gu;Af;Bm;Ag;Bc;Pn;Bb;Yo;Aat;ba:;Ki;Tk;Mb;Sp;Ahh;Iz;Fk;At;Mz;Gv;Jc;Gc;JLS	br;Jb;Aq;Xu;Uh;Bf;Iy;Adu;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Jm;Lp;En;Ac2;Ag3;Bq;bb:;AaW;Biu;Adb;AqN;Ayi;Vi;Hu;At;AdB;Ez;Ep;Es;JLS	bp;Eo;Aq;Jl;Er;Bf;Jz;Ae9;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;En;bc:;Ir;ADDL	$17, DI;Qb;Ck;JEQ	bd;Gb;Adj;bd:;Aw;LEAL	12(BX), DI;Hu;At;AaB;Ez;Ep;Es;JLS	bn;Eo;Aq;Jl;Er;Hl;Fa;Aay;Bx;Af;Bm;Ag;Bc;Bv;Auo;be:;Lw;Qw;MOVW	$44, (SI)(DX*1);AcL;Cl;Cx;Bn;bf:;Av;Ax;Jp;bg:;Bt;Ae;Ad;bh:;Ac;bi:;Ae;Ad;bj:;Ac;bk:;Fq;Ae;Ad;bl:;Ac;bm:;Ef;Ax;Ae;Ad;bn:;Ac;bo:;Ef;Ae;Ad;bp:;Ac;bq:;Fq;Ae;Ad;br:;Ac;bs:;Fq;Ae;Ad;bt:;Ac;bu:;Fq;Ae;Ad;bv:;Ac;bw:;Fq;Ae;Ad;bx:;Ac;by:;Fq;Ae;Ad;bz:;Ac;c0:;Fq;Ae;Ad;c1:;Ac;c2:;Fq;Ae;Ad;c3:;Ac;c4:;Act;Aty;Ar;Aw;Ai;Af;Ap;Ag;AaV;Al7;Aqj;Ns;Amq;Kd;CMOVLEQ	SI, DI;Aa;As;Bd;AdV;LEAL	(R8)(DI*1), CX;Bk;Ui;c5:;Ah5;Be;Az;JGE	c6;Zu;Ab;Al;Aj;Ak;Xi;Ot;Bk;Ui;Ba;Aa;c6:;Qf;Im;Al8;Jy;JGT	c7;Tz;Avx;JEQ	c9;Jy;AbL;AjK;c7:;AeT;JLE	cf;Aw0;Ajx;Tz;c8:;BfI;JNE	cf;c9:;Nc;Aho;AwN;AjO;Iw;JMP	cb;ca:;LEAL	1(R10), R12;AcZ;cb:;Ayh;Nt;AeJ;At;AbQ;AiK;AiH;Aam;JLS	cp;AiF;Aq;BmE;BnJ;Bf;Wi;JEQ	c4;JMP	co;cc:;Ud;AfV;LEAL	13(DX), R9;AbT;AdO;CMPL	R8, R9;JEQ	cd;AfQ;Qb;Ck;Rd;BiI;JMP	ce;cd:;ADDL	$21, DI;Qb;Ck;Rd;MOVL	$21, CX;ce:;Fn;AeD;MOVW	CX, (SI)(DI*1);Ht;JMP	ci;cf:;MOVBLZX	CL, DX;Cv;Ag9;Ai;If;cg:;AfQ;Qb;Ck;JNE	ch;Ai;If;ch:;Fn;AeD;MOVW	$16, (SI)(DI*1);LEAL	-1(CX), DI;CMPL	DX, $5;JCC	cj;Ud;ci:;Le;Tk;ADDL	DI, R9;Ht;Ae7;cj:;Acn;MOVBLZX	(SI)(DX*1), R9;AfV;Ud;ck:;MOVB	DIB, (SI)(R8*1);LEAL	17(DX), DI;Qb;Ck;JEQ	cl;Bi;If;cl:;AkN;Cw;LEAL	4(DX), R10;AnA;AgI;JEQ	cm;Ax0;Afp;JMP	cn;cm:;AuO;Bbu;ADDL	$8, DX;AoK;AdB;Axn;Bu;AbW;CMOVLNE	R9, CX;BkF;Any;Ez;AlW;Ab;Ah;Am;Aml;Bo;Ay;Cd;Ei;AaY;Bag;Jm;Cw;AdW;Hp;Au;cn:;LEAL	1(R8), DX;MOVL	DX, (SI)(DI*1);LEAL	(CX)(R8*4), DX;Eg;MOVBLZX	R9B, DI;ADDL	$2, DI;AkI;Bi;If;co:;Io;Ae;Ad;cp:;Ac;cq:;Io;Ax;Ae;Ad;cr:;Ac;Gn

TEXT ·Fn115(SB), $200-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	14(BX), R9;ArU;Ajd;JHI	a3;LEAL	15(DI), R10;ArN;Dc;Hx;Bhp;AdD;Dc;Hx;LEAL	13(DI), R11;AdD;Dc;Hx;LEAL	14(DI), R11;AdD;Dc;Hx;LEAL	43(DI), R11;AdD;Oc;Pc;a1:;AtV;MOVL	R10, 136(SP);LEAL	17(BX), R11;Bln;MOVBLZX	(R11)(R8*1), R12;El;La;LEAL	12(CX), R12;We;Cc;Bj;Bs;Bz;Ec;JLS	d5;By;Ca;Apw;Ib;Hl;Su;JNE	d4;Ar;Br;Af;Ap;Ag;Aa;Ja;Dl;Ao;An;Bk;Lc;Qh;Xg;a2:;De;Iw;Mr;Pa;a3:;Ai;a4:;Bs;Hz;Cx;Bn;a5:;BaK;Ft;Br;Js;Bw;Af;Du;Ag;MOVL	124(SP), SI;Al7;Aqj;AfM;Amq;Cl;CMOVLEQ	SI, AX;Do;Bnv;Bm7;Vg;LEAL	(AX)(R9*1), DX;Iu;Ao;An;Lc;Qh;Xg;Cn;AsA;AdF;Bk;a6:;BaB;Bj;Em;JGE	a7;MOVQ	R8, 152(SP);AkW;Blt;Ax;Ab;Al;Aj;Ak;Ao;Rz;An;Bk;Aun;Lc;Qh;Xg;Azp;Ux;Eb;Aa;a7:;Af0;Jh;a8:;Ft;Br;Zk;Bw;Af;Du;Ag;Aa;Ja;Dl;Ao;Rz;An;Bk;Lc;Qh;Xg;AhW;AsA;No;a9:;Blv;Ba9;BlR;Bj;Em;AgU;AuV;Ax;Ab;Al;Aj;Ak;Ao;Rz;An;Bk;Wb;Qh;Xg;AsA;AhW;Eb;Aa;aa:;Lu;Bom;MOVL	(R8)(R9*1), R15;MOVL	R15, 72(SP);Beo;AgJ;JGT	ac;Xj;Avx;Kc;Bkn;Nj;ab:;AgJ;Yn;Qh;Kv;ac:;Arb;JLE	at;CMPL	R15, $4;Sx;ad:;Bkn;BfV;Pw;ae:;LEAL	15(BX), R9;Biq;LEAL	1(R10), DI;ANDL	$3, DI;Wh;Rc;AaA;ADDQ	R8, R10;Bj;AwV;And;CMOVLEQ	R15, DI;Bif;MOVLQSX	(R10), DI;Bs;Bz;Fb;JLS	d3;By;Ct;Zo;ApW;AcN;Qz;Abx;JMP	d2;af:;BhY;BeR;Bj;AwV;AyK;CMOVLEQ	R11, DI;Bif;MOVLQSX	(R13), DI;Bs;Bz;Fb;JLS	d1;By;Ct;Zo;ApW;AcN;Qz;Aao;Ey;ag:;Qh;Kx;ah:;CMPL	R15, $45;Nm;Wh;Td;MOVBLZX	DL, R12;El;Uo;MOVBLZX	(R8)(R11*1), R12;St;Uo;LEAL	12(CX), R12;We;Cc;Bj;Bs;Bz;Ec;JLS	cz;By;Ca;Apw;Nh;Au4;Ajl;JNE	cy;Ft;Br;Bw;Af;Du;Ag;Aa;Db;Xq;LEAL	15(SI), DI;Apy;MOVL	(CX)(R8*1), R8;MOVBLZX	(CX)(DI*1), DI;AeS;Ws;Ht;Uq;ai:;Aan;ANDL	$3, DI;aj:;Dz;Rz;In;Qh;Xg;MOVQ	CX, R8;Abi;MOVL	$2, R12;Ao;Vk;Bk;Rg;ak:;LEAL	15(BX), R9;Ahi;Mb;AxA;Sp;al:;LEAL	15(BX), R13;MOVB	R9B, (R8)(R13*1);AbO;Ie;Cc;Bj;Bs;Bz;Ec;JLS	cx;By;Ca;Aba;Nh;Aez;Pt;JNE	cw;Ba1;Ft;Br;Ai;Bw;Af;Du;Ag;Aa;Ja;Dl;Ao;Rz;An;Bk;Lc;Qh;Xg;AhW;AhQ;Sf;Jh;am:;Wh;Abz;Gr;Mw;an:;Bas;LEAL	13(BX), DX;ArS;Ay4;BfW;SETEQ	R15B;Ahp;Ge;ao:;BfP;SETHI	R9B;Zb;Fr;Agu;Rr;ORL	R12, R10;Jw;JCC	ap;Qh;Aph;Xc;AoO;Qh;Rh;ap:;MOVBLZX	DL, R10;LEAL	13(DI), R12;Bip;Cu;SETNE	R10B;Rr;St;Aap;Iw;Ar1;Ba0;Iw;Ri;aq:;AoF;ADDL	$13, BX;BqR;Ay3;CMPL	R12, BX;Up;An;Iw;Ar0;Bar;An;Ri;ar:;AmT;MOVW	$13, (R8)(R9*1);BqW;Bp;Oy;Ge;Iw;AbE;as:;Iw;Ge;Wm;at:;Gr;Gr;BlS;Gr;Ao8;Gr;au:;MOVBLZX	DL, BX;Fr;BdW;Zb;Gm;SETNE	BL;Ayz;ANDL	BX, R9;An;Im;Bkt;Ze;Bar;An;av:;Ad2;LEAL	14(DI), DX;ArS;Ms;Ti;Bp;Ro;aw:;Ds;Wu;Xh;Ahi;Av4;Jw;JCS	ay;Nr;Hj;Ji;ax:;LEAL	20(DI), R9;Ahi;Av4;Jw;JCS	ay;Nr;Hj;Ji;ay:;MOVL	R15, 48(SP);Wh;Tj;BqV;Ck;Tj;AbM;So;Cy;Bj;Bs;Bz;Fb;JLS	cv;By;Ct;Zo;Km;Hl;Fa;JNE	cu;Ar;Br;Af;Ap;Ag;Aa;Ja;Dl;Ao;An;Xg;MOVL	48(SP), R15;az:;Aci;LEAL	-1(DX), DI;AdE;Lc;Biq;CMPL	DX, $5;AyL;Ad0;CMOVLCS	R12, DI;Bif;BqV;Ck;Yr;Ds;Mc;b0:;CMPL	DX, $5;Bfh;Atg;MOVL	(R8)(DX*1), DI;AmR;BrV;AwO;Adg;AvE;Anq;Kz;b1:;MOVQ	DX, 144(SP);Bli;AoZ;LEAL	8(BX), DX;Bk8;Bj;Bgq;Ck;AbW;Bfn;MOVL	CX, (R8)(R9*1);MOVL	(R8)(DX*1), BX;Bs;AlW;Ab;Ah;Am;Aml;Bo;Ay;Alp;Ly;Vd;MOVL	AX, (R8)(DI*1);Zq;Uw;Ao;Afw;Vj;MOVL	48(SP), R15;Nv;Au;Ko;Vs;b2:;Ahc;MOVL	R9, (R8)(DX*1);LEAL	(BX)(DI*4), DX;Eg;LEAL	(R12)(R10*1), BX;Ayz;ADDL	$2, BX;MOVL	BX, (R8)(DX*1);Ds;b3:;MOVL	$15, DX;MOVL	$20, BX;CMOVLNE	BX, DX;Gw;MOVW	DX, (R8)(CX*1);Bs;Cl;Cx;Bn;b4:;AmT;MOVW	$14, (R8)(R9*1);BqW;Bp;Yy;Nr;b5:;AxE;Ie;Cc;Bj;Bs;Bz;Ec;JLS	ct;By;Ca;Aba;Nh;Fh;Kt;Ln;MOVL	DX, 84(SP);AoY;Ft;Br;Bw;Af;Du;Ag;Aa;Ja;Dl;Ao;Bk;Xg;AhW;Bac;Acm;AbE;b6:;Nr;b7:;Lc;MOVB	$0, (R8)(R9*1);An;Id;b8:;Cv;AbB;CMPL	R13, $3;Rp;AeL;JCS	b9;ADDL	$43, DI;ArR;AgH;Rp;Ail;Ta;b9:;Bp;Pc;Bi;Hn;ba:;ApI;Av;Ao;An;Jr;Xg;bb:;Bj;Em;JGE	bc;MOVQ	R8, 176(SP);Ax;Ab;Al;Aj;Ak;Ao;An;MOVQ	176(SP), R8;Jr;Xg;Eb;Aa;bc:;Zq;AyZ;CMPL	R10, $13;Aar;AxG;Bip;Ac4;Aaw;Ii;Aat;bd:;LEAL	1(R12), R10;AgB;Aat;be:;Ars;MOVBLZX	(R8)(R10*1), R12;Ku;AcZ;Bqw;ArC;We;Cc;Bj;Bs;Bz;Ec;JLS	cr;By;Ca;Apw;Ib;Iv;Su;AjP;BaM;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Zq;Cw;Bd;Ye;AbI;Ab4;Ayw;Ik;AgB;Ao;Jr;Xg;Gq;Ev;An;bf:;AxG;MOVB	R10B, (R8)(R12*1);AaA;Aac;Cc;Bj;Bs;Bz;Ec;JLS	cp;By;Ca;Aei;Ib;Iv;Gc;JNE	co;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Bd;Zq;Cw;bg:;Aak;Afb;Ed;AmP;AtV;Af7;LEAL	8(R10), R11;BaU;AyO;Oh;bh:;Ed;Af7;AnP;Gf;Lc;bi:;Baw;Be;Az;Ajz;Bdr;Ab;Al;Aj;Ak;Tv;Bce;Zq;Ed;Lc;Af7;AnP;Ba;Aa;bj:;Biw;Ku;AcZ;Ayh;Agz;At;Rq;Aeu;AiG;Su;JLS	cn;AiE;Aq;BsQ;Btg;Bf;Od;JNE	cm;Ar;Kj;Ai;Af;Ap;Ag;Aa;As;Zq;Cw;Bd;Iz;Im;Ra;Aak;AgT;Wj;Afb;Oi;bk:;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Zq;Cw;bl:;Be;Az;JGE	bm;Au0;Af3;Ab;Al;Aj;Ak;Aiy;Zq;Ih;Ba;Aa;bm:;Lg;Avy;Ps;JGT	bn;Im;Al8;JEQ	bp;Ps;Ae9;Adm;bn:;Ul;JLE	bt;Ajf;JEQ	c2;Im;bo:;AwI;Ag6;bp:;Ab4;Tk;Ac4;Adu;Id;AgX;bq:;Mb;Sp;br:;Ahh;Xh;Fk;At;Mz;Gv;Jc;Gc;JLS	cl;Jb;Aq;Xu;Uh;Bf;Iy;JEQ	bk;Ae7;bs:;Ad4;Adk;bt:;Vt;bu:;Kk;LEAL	24(R9), R10;BaM;Ue;LEAL	15(R11), R12;Blw;Bh3;Ba5;Ut;bv:;Ar;Av;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Zq;Cw;Kk;Afy;Ue;Azx;Azs;bw:;Be;Az;JGE	bx;Bor;BlW;Ab;Al;Aj;Ak;Bm5;Zq;Afs;Kk;Afy;Ue;Azx;Azs;Ba;Aa;bx:;Aqz;JEQ	c1;Ul;JEQ	c1;Jn;At;Jj;Ej;Fp;Fa;JLS	cd;Fo;Aq;Aug;Ju;Fy;Wi;JNE	cc;Bx;Gu;Af;Bm;Ag;Bc;Bv;Fu;Bb;JNE	c0;Apy;Qf;Qh;Ana;Aal;AjM;Id;Tb;by:;AmM;Sp;bz:;Bii;Uz;Fk;At;Gp;Ago;ApP;Es;JLS	cb;ApJ;Aq;Alc;Er;Bf;Gx;Ajt;JMP	ca;c0:;Av;Kk;Ue;Dm;Zq;c1:;LEAL	24(R9), R8;Di;At;Jj;Ej;Fp;Fa;JLS	c9;Fo;Aq;BbZ;Ju;Fy;Dp;AbL;Bx;Gu;Af;Bm;Ag;Bc;Pn;Bb;AgR;JMP	c7;c2:;Ab4;Tk;Mb;Sp;Ahh;Xh;Fk;At;Mz;Gv;Jc;Gc;AjJ;Jb;Aq;Xu;Uh;Bf;Iy;Afe;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Zq;Lp;En;Ac2;Afc;Bq;c3:;Vd;Biu;Adb;AqN;Ayi;BjD;Hu;At;AdB;Ez;Ep;Es;JLS	ch;Eo;Aq;Jl;Er;Bf;Jz;Ag9;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;En;c4:;AaJ;Qb;Ck;JEQ	c5;Gb;JMP	c6;c5:;Aw;LEAL	12(BX), DI;Hu;At;AaB;Ez;Ep;Es;JLS	cf;Eo;Aq;Jl;Er;Hl;Fa;Afd;Bx;Af;Bm;Ag;Bc;Bv;Auo;c6:;Lw;Qw;MOVW	$43, (SI)(DX*1);AcL;Cl;Cx;Bn;c7:;Av;Jr;Nk;c8:;Bt;Ae;Ad;c9:;Ac;ca:;Ae;Ad;cb:;Ac;cc:;Io;Ae;Ad;cd:;Ac;ce:;Ef;Ax;Ae;Ad;cf:;Ac;cg:;Ef;Ae;Ad;ch:;Ac;ci:;Fq;Ae;Ad;cj:;Ac;ck:;Fq;Ae;Ad;cl:;Ac;cm:;Gg;Ae;Ad;cn:;Ac;co:;Bt;Ax;Ae;Ad;cp:;Ac;cq:;Gk;Ax;Ae;Ad;cr:;Ac;cs:;Dr;Ae;Ad;ct:;Ac;cu:;Ef;Ax;Ae;Ad;cv:;Ac;cw:;Dr;Bq;Ae;Ad;cx:;Ac;cy:;Gk;Bq;Ae;Ad;cz:;Ac;d0:;Ef;Dm;Ae;Ad;d1:;Ac;d2:;Ef;Dm;Ae;Ad;d3:;Ac;d4:;Gk;Ax;Ae;Ad;d5:;Ac;Gn

TEXT ·Fn117(SB), $192-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Hg;LEAL	17(BX), R8;AtO;BqS;Bp;Hx;AxE;Qx;Cy;Bj;Bs;Bz;Fb;JLS	cl;By;Ct;Aiq;Er;Hl;Co;Aha;Ar;Br;Ch;Ap;Ci;Aa;Hg;Dl;Ao;An;Ab2;a1:;Lu;MOVQ	R9, 136(SP);Ash;AkP;AwH;La;Bhh;MOVBLZX	(DI)(R11*1), R12;Ku;AcZ;MOVB	R12B, (DI)(R11*1);Yz;BeP;Cy;Bj;Bs;Bz;Fb;AjJ;By;Ct;Bmx;Er;Iv;Ks;Afe;Ar;Br;Ai;Ch;Ap;Ci;Aa;Hg;Dl;Ao;An;Ab2;Bcb;Pi;a2:;De;Fi;Hn;a3:;Ao;An;Ab2;Zt;Acn;Fi;Kq;Agq;Pi;a4:;AtB;AoK;Bj;Em;Ajy;MOVQ	DI, 144(SP);Ax;Ab;Al;Aj;Ak;Ao;Acn;An;Zq;Ab2;Bcb;Pi;AaX;Eb;Aa;a5:;MOVL	(DI)(R9*1), R12;ADDL	$-10, R12;Yo;Aq5;Yo;LEAL	24(CX), R12;ADDQ	R12, DI;Cy;Bj;Bs;Bz;Fb;JLS	ch;By;Ct;BsM;Zr;Boy;Axc;Ag9;Ft;Br;Bw;Ch;Du;Ci;Bc;Bv;Fu;Bb;Pw;Bca;Qf;Bf7;Yv;Nf;LEAL	15(R9), R10;Ana;Jg;BeZ;Bih;Aw;AxW;Agz;At;Gp;Ago;ApP;Es;JLS	cf;ApJ;Aq;Apv;Km;Iv;Ac9;Afd;AoQ;Ar;Av;Ai;Ch;Ap;Ci;Aa;As;Ou;Cw;LEAL	-33(R8), R9;Zb;Ov;CMPL	R9, $15;AeX;Biz;LEAL	-58(R9), R11;CMPL	R11, $7;AeX;Bep;Are;AeX;LEAL	-123(R8), R9;Zb;AeT;JHI	a3;a6:;Uz;AbT;AeS;Rk;Gs;Dj;a7:;LEAL	1(R9), R8;AqN;a8:;Gb;Lg;MOVQ	R10, DI;Bl;Acn;Bca;Hr;Of;a9:;Aal;Uu;Aov;Gd;aa:;CMPL	R9, $32;Kc;Aov;Gd;ab:;CMPL	R9, $124;Rc;Bl;ac:;Hr;Bhi;Ahl;Aal;Nl;Id;Nj;ad:;AmM;Sp;ae:;Acn;Of;af:;Hr;Bhi;MOVBLZX	(SI)(R11*1), R9;Mb;Acn;Wk;Sp;Cl;ag:;Bhi;MOVB	R9B, (SI)(R11*1);Aw;BhX;Fk;At;Gp;Ago;ApP;Es;JLS	cd;ApJ;Aq;Ait;ApW;AcN;Yh;JNE	cc;AkF;AoK;Ft;Av;Ai;Bw;Ch;Du;Ci;Aa;Hg;Dl;Ao;An;Ab2;Bcb;Pi;Acn;AaX;Hn;ah:;Av;Ao;Acn;An;Ab2;Bcb;Pi;AaX;Bow;Cn;MOVQ	R12, DI;ai:;Cv;Rm;AwH;Agu;Rr;TESTL	R10, R11;Sx;aj:;Brn;ADDL	$-10, R10;Uo;Ajd;Pe;Ars;BqD;Ku;AcZ;Ayf;AaA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	cb;By;Ct;Xt;Zr;AcN;AeU;AjO;Ft;Br;Ai;Bw;Ch;Du;Ci;Aa;As;Ou;Cw;Bd;Ye;Te;Ao;Acn;Ab2;Zt;AaX;Kq;Ev;An;ak:;Ars;BqD;Ku;AcZ;Ayf;AaA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	c9;By;Ct;Xt;Zr;AcN;AeU;AbL;Ft;Br;Ai;Bw;Ch;Du;Ci;Aa;As;Bd;Ou;al:;Ed;LEAL	14(R8), R9;AtS;BdA;LEAL	15(R8), R10;Blh;Ao;Yz;BaQ;Mw;am:;Bs;Bl;Sh;Bn;an:;AtF;AkW;Ft;Br;Ai;Bw;Ch;Du;Ci;Aa;As;Uz;Ayx;MOVL	108(SP), R8;Avw;Sl;Ql;Ac4;Xc;CMOVLEQ	R8, R10;ADDL	R10, DI;Bd;Bqt;Ao;Ou;Ed;AhA;Qg;ao:;Be;Az;JGE	ap;Bot;Ab;Al;Aj;Ak;Ao;Bck;Ou;Ed;Uz;AhA;Qg;Ba;Aa;ap:;Ahv;Aq6;Aap;Abq;Nm;aq:;MOVBLZX	(SI)(R10*1), R13;Abq;Ok;Gr;Pb;ar:;Bg9;Be0;as:;MOVB	R15B, (SI)(R10*1);Agz;At;Wy;Aev;Aeo;Ox;JLS	av;Aen;Aq;BmU;BnO;Bf;Yf;Abz;Rh;at:;Ab3;MOVB	$1, (SI)(R9*1);Lg;Aho;Cu;Adf;MOVQ	R9, 128(SP);ArE;MOVL	DX, 124(SP);Ii;Fi;Mx;au:;Au;Ae;Ad;av:;Ac;aw:;Mi;Amb;Au;Ao;Akj;Ou;Ed;MOVQ	128(SP), R9;ax:;BaI;Ad7;Be;Az;JGE	ay;Bdq;Ab;Al;Aj;Ak;Ao;Akj;Aum;Ed;Mi;Ba;Aa;ay:;Zc;ADDL	R11, DX;Eg;Azc;Cb;Bg;Fj;Ab;Ah;Am;Bh;Awd;Fe;Ay;Ei;Bb;Yr;Cd;MOVQ	128(SP), R8;Tk;Ake;Ik;ArV;Qy;JHI	aw;Ou;Ahv;Au;Ao;Ed;az:;BfL;BdW;Zb;Ii;Fi;Kz;b0:;Au;Ev;Kx;b1:;Ar;Br;Ai;Ch;Ap;Ci;Aa;As;Bd;Ao;Ou;Ed;Zf;Tz;Hj;b2:;AkS;AoO;Be;Az;JGE	b3;Au0;Af5;Ab;Al;Aj;Ak;Ao;Aiy;Ou;Ed;Qk;Zf;AhY;Ba;Aa;b3:;Bp;Sy;AmP;AtT;AaA;AoQ;AbE;b4:;AmP;MOVBLZX	(SI)(R9*1), R11;Jg;BeZ;MOVB	R11B, (SI)(R9*1);AbO;Fk;At;Ew;Cs;Da;Co;JLS	b5;Cz;Aq;BmY;Ny;Bf;Iy;Adg;Fq;Ae;Ad;b5:;Ac;b6:;Ar;Br;Ai;Ch;Ap;Ci;Aa;As;Bd;Ao;Ou;Ed;Ab3;Asw;AhY;b7:;Be;Az;JGE	b8;Bor;Ab;Al;Aj;Ak;Ao;Bm5;Ou;Ed;Ab3;Asw;AhY;Ba;Aa;b8:;Ahv;CMPL	R12, $31;JLE	b9;CMPL	R12, $44;JGT	bd;Aq6;AgR;Wo;b9:;Abq;AbI;ba:;MOVBLZX	(SI)(R9*1), R13;Abq;Ag2;Iw;Aas;bb:;AxA;AcZ;bc:;Ayh;Jn;At;Rq;Aeu;AiG;Su;JLS	bx;AiE;Aq;Bb4;AuI;Bf;Od;AbA;Ut;bd:;CMPL	R12, $45;Ajw;CMPL	R12, $58;Aar;BfL;AbI;AmM;Ae5;be:;AmP;Aho;Ik;AgB;Aye;AbO;Fk;At;Ew;Cs;Da;Co;JLS	c7;Cz;Aq;Sj;Ny;Bf;Dp;JNE	c6;Ar;Br;Ai;Ch;Ap;Ci;Aa;As;Ou;Cw;Bd;Aak;Adr;Ao;Ed;AhY;Tb;bf:;Ev;Kx;bg:;Ge;Oh;bh:;Ft;Br;Ai;Bw;Ch;Du;Ci;Aa;As;Bd;Ao;Ou;Ed;Nb;Nr;bi:;AkL;Act;Be;Az;Ajz;Bdr;Ab;Al;Aj;Ak;Ao;Nr;Bce;Ou;Ed;Nb;Ba;Aa;bj:;Anx;Im;Al8;Jy;JGT	bk;Or;Avx;JEQ	bm;Jy;Adt;AgX;bk:;AeT;JLE	bt;Aw0;JEQ	br;Or;bl:;Aq6;Afa;bm:;AmP;Aho;Abq;AbK;Ii;Ae4;bn:;Ik;AgB;bo:;Aye;AbO;Fk;At;Ew;Cs;Da;Co;JLS	bv;Cz;Aq;Sj;Btp;Bf;Dp;AgT;Adk;bp:;BfL;JNE	bt;LEAL	(R11)(DX*1), R9;bq:;Im;Id;Kz;br:;Aow;NOTL	DX;AqL;AaY;ADDL	DI, DX;Amw;AbD;Ev;Kx;bs:;Gw;MOVW	$45, (SI)(CX*1);Li;Cl;Sh;Bn;bt:;Ev;Kx;bu:;Bt;Ae;Ad;bv:;Ac;bw:;Gg;Ae;Ad;bx:;Ac;by:;Ao;Ed;AhY;bz:;Be;Az;JGE	c0;Bdq;Ab;Al;Aj;Ak;Ao;Aum;Ou;Ed;AhY;Ba;Aa;c0:;AmP;Aho;Ik;AgB;Aye;AaA;Jn;At;Rq;Aeu;AiG;Su;JLS	c5;AiE;Aq;Bb4;AuI;Bf;Od;Afc;AtT;AoQ;Ar;Br;Ai;Ch;Ap;Ci;Aa;As;Ou;Cw;Bd;Aak;Ajv;Iz;Mb;Bf1;JEQ	c1;Ao;Ed;AcB;De;Oh;c1:;Ab2;Ayw;Ik;AgB;Bqv;AnL;Di;At;Jj;Ej;Fp;Fa;JLS	c3;Fo;Aq;Aei;Ib;Bf;Dp;Ag8;Aph;Ar;Aw;Ai;Ch;Ap;Ci;Aa;As;Bd;Ao;Ou;Ed;Bad;De;Oh;c2:;Bt;Ae;Ad;c3:;Ac;c4:;Gg;Ae;Ad;c5:;Ac;c6:;Bt;Ae;Ad;c7:;Ac;c8:;Bt;Dm;Ae;Ad;c9:;Ac;ca:;Bt;Dm;Ae;Ad;cb:;Ac;cc:;Dr;Dm;Ae;Ad;cd:;Ac;ce:;Ax;Ae;Ad;cf:;Ac;cg:;Gk;Dm;Ae;Ad;ch:;Ac;ci:;Fq;Ax;Ae;Ad;cj:;Ac;ck:;Dr;Ax;Ae;Ad;cl:;Ac;Gn

TEXT ·Fn125(SB), $288-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	4(DI), R9;Afh;Jy;Lj;Ii;Fw;a1:;LEAL	1(DI), R10;BqU;a2:;LEAL	10(DI), R11;ArO;Dc;Abw;Ph;Hh;a3:;LEAL	8(DI), R11;ArO;Dc;Adc;Ph;Hh;a4:;LEAL	9(DI), R11;ArO;a5:;LEAL	5(DI), R12;MOVBLZX	(R12)(R8*1), R12;St;Yv;AmQ;Ay3;El;Rb;Aa0;Bjj;CMPL	R15, $123;Wq;Jw;JCS	a9;Iq;a6:;CMPL	R15, $125;SETNE	R15B;Ahp;ORL	R10, R15;AeM;JCS	a9;a7:;LEAL	12(BX), R15;Ay4;LEAL	(R12)(R15*1), R12;LEAL	-1(R12), R12;Eh;Bip;BTL	$4, R12;JCC	a9;AbM;Agy;Cc;Bj;Bs;Bz;Ec;JLS	g1;By;Ca;Aba;Ib;Fh;Kt;JNE	g0;MOVQ	R13, 232(SP);MOVL	DI, 180(SP);Ar;Br;Af;Ap;Ag;Aa;Db;Aw;AdA;LEAQ	(CX)(SI*1), DI;Cy;Alm;BiU;Ip;Da;Yh;JLS	fz;Cz;Ct;Alf;ApV;AcN;AeU;JNE	fy;MOVL	SI, 176(SP);MOVL	CX, 172(SP);Ar;Ai;Af;Ap;Ag;Aa;As;Abd;Lp;En;Aca;CMPL	R9, $123;Avi;Zb;Awv;Agu;Rr;TESTL	R10, R9;Ll;CMPL	DI, $125;Ic;Gi;ORL	R9, DI;Ck;Abx;Eb;Bl;Pv;a8:;Acb;Hu;At;AaB;Ez;Ep;Es;JLS	fx;Eo;Aq;Jl;Er;Bf;Jz;JNE	fw;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Tr;Hu;At;Ip;Ep;Es;JLS	fv;Eo;Aq;Jl;Er;Fh;Jz;JNE	fu;Bx;Aw;Af;Bm;Ag;Ao;Gw;Do;AvQ;Hb;MOVW	$5, (CX);Cl;Pv;a9:;Aty;AoV;Bp;AbA;Bhj;MOVL	(R8)(R9*1), R12;El;BdV;AyC;ORL	R10, R13;Sq;JCS	b6;AxD;Ans;LEAL	(R12)(R13*1), R12;LEAL	-1(R12), R12;Eh;MOVBLZX	(R8)(R12*1), R13;Sq;AgP;BTL	$1, R13;Ajn;MOVL	$34, R13;Gd;aa:;SHLL	$29, R13;SARL	$31, R13;ANDL	$96, R13;Gd;ab:;MOVL	$39, R13;ac:;AtX;MOVQ	R12, 232(SP);AkX;De;Nj;ad:;Ao;An;Bk;AfC;Xj;Nq;AiC;Oo;Lt;Box;Mq;MOVQ	R15, R8;ae:;Att;Bj;Em;JGE	af;MOVQ	R8, 240(SP);Ax;Ab;Al;Aj;Ak;Ao;Lt;An;Bk;MOVQ	240(SP), R8;AfC;Xj;AiC;Oo;Eb;Aa;af:;AkH;MOVQ	R15, 224(SP);BrR;CMPL	R11, $92;Ok;Bio;BTL	$3, R11;JCC	an;Yz;Amg;Cc;Bj;Bs;Bz;Ec;JLS	ft;By;Ca;Aei;Nh;Aez;Um;JNE	fs;MOVL	R11, 176(SP);Ft;Br;Ai;Bw;Af;Du;Ag;Aa;As;Abd;Biu;Aag;Ajq;BTL	$1, R8;JCC	ag;MOVL	$34, R8;Kw;ag:;SHLL	$29, R8;SARL	$31, R8;ANDL	$96, R8;Kw;ah:;MOVL	$39, R8;ai:;MOVQ	224(SP), R9;AnC;Bch;CMPL	R10, $92;Re;Bf4;Td;aj:;AsM;Di;At;LEAQ	-1(R11), R10;Gv;Jc;Gc;JLS	fr;Jb;Aq;Xu;Uh;Bf;Iy;JNE	fq;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Bch;AiB;Azb;Abd;MOVQ	224(SP), R9;ak:;ADDL	$-10, R10;Sx;Ajd;Yp;Ao;An;Bk;AfC;Xj;AiC;Oo;Lt;Gq;MOVQ	R11, SI;Nq;Nj;al:;AsM;Di;At;LEAQ	-1(R11), R10;Gv;Jc;Gc;JLS	fp;Jb;Aq;Xu;Uh;Bf;Iy;JNE	fo;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;AiB;Lp;En;Ac2;Nl;Abd;MOVQ	R8, R11;am:;AsM;Di;At;LEAQ	-1(R11), R8;Ej;Fp;Fa;JLS	fn;Fo;Aq;Vz;Ju;Bf;Kt;JNE	fm;Ar;Aw;Ai;Af;Ap;Ag;Aa;Ja;Dl;Ao;An;Bk;AfC;Xj;Nq;AiC;Oo;Lt;Nj;an:;Bhe;Aac;Cc;Bj;Bs;Bz;Ec;JLS	fl;By;Ca;Aei;Nh;Au4;Um;JNE	fk;BaW;Ft;Br;Bw;Af;Du;Ag;Aa;Db;Dl;Ab7;BTL	$6, DI;JCC	aq;Aw;ArA;AmY;Cc;Bj;Bs;Bz;Ec;JLS	fj;By;Ca;Aba;Ib;Iv;Co;JNE	fi;Bk0;Ar;Ai;Af;Ap;Ag;Aa;As;AiB;Lp;En;CMPL	DI, $78;Mv;CMPL	DI, $117;Mv;CMPL	DI, $85;Tg;ao:;Acb;Hu;At;AaB;Ez;Ep;Es;JLS	fh;Eo;Aq;Jl;Er;Bf;Jz;JNE	fg;Ar;Aw;Ai;Af;Ap;Ag;Aa;Ja;Dl;Ao;An;Bk;AfC;Xj;AiC;Oo;Mx;ap:;Ao;Gw;BdB;Eb;Ata;Pv;aq:;Aw;Avz;MOVW	$4, (CX)(BX*1);Gq;Eb;Ata;Pv;ar:;Ad6;Bem;Add;Oc;Wt;Sb;Sz;as:;AeN;Ol;at:;Bio;BTL	$4, R11;JCS	au;Sb;Sz;au:;AbM;So;Cy;Bj;Bs;Bz;Fb;JLS	ff;By;Ct;Zo;ApW;Fh;Jz;JNE	fe;Ft;Br;Bw;Af;Du;Ag;Ao;Gw;Do;AvQ;Hb;BoL;Ata;Pv;av:;Sb;Dc;Pu;aw:;AeP;JEQ	ay;NOTL	DX;BfH;SETNE	R11B;Afi;ORL	R11, DX;Uk;JCS	ax;Bio;BTL	$5, R11;JCC	d9;ax:;Yz;Amg;Cc;Bj;Bs;Bz;Ec;JLS	fd;By;Ca;BmW;Ib;Iv;Ks;JNE	fc;Ar;Br;Ai;Af;Ap;Ag;Aa;Ja;Dl;Ao;An;Bk;AfC;Xj;Nq;AiC;Oo;Ge;Nj;ay:;MOVBLZX	(R8)(R12*1), DI;BTL	$5, DI;JCS	b1;Uk;JCC	az;MOVL	$4, DX;Jq;az:;AjW;So;Cy;Bj;Bs;Bz;Fb;JLS	fb;By;Ct;Zo;Km;Iv;Fa;JNE	fa;Ar;Br;Ai;Af;Ap;Ag;Aa;Ja;Xq;Bet;Hf;MOVB	$0, (R8)(SI*1);An5;DECL	(R8)(SI*1);Ao;MOVL	$6, DX;Cn;b0:;AbN;MOVW	DX, (R8)(DI*1);AbM;So;Cy;Bj;Bs;Bz;Fb;JLS	f9;By;Ct;Zo;Km;Fh;Jz;JNE	f8;Ar;Br;Af;Ap;Ag;Bc;Auo;Mo;Cl;Pv;b1:;AbM;Agy;Cc;Bj;Bs;Bz;Ec;JLS	f7;By;Ca;Aei;Nh;Au4;Um;JNE	f6;Bk0;Ft;Br;Bw;Af;Du;Ag;Aa;Db;Aw;AdA;ADDQ	SI, CX;Apq;Ip;Ep;CMPQ	DI, CX;JLS	f5;Eo;SHLQ	$4, CX;MOVQ	(DI)(CX*1), R8;Bta;AcN;Qz;JNE	f4;MOVL	SI, 172(SP);Ar;Ai;Af;Ap;Ag;Aa;As;AiB;Cw;Dz;AaU;Bf4;Ys;Acb;Hu;At;Bia;Ez;Ep;Es;JLS	f3;Eo;Aq;Jl;Er;Fh;Jz;JNE	f2;Bx;Aw;Af;Bm;Ag;Ao;Gw;Do;AvQ;Hb;BoL;Cl;Pv;b2:;An4;Di;At;Ka;Cs;Da;Co;JLS	f1;Cz;Aq;Bs6;Hs;Bf;Iy;JNE	f0;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;AiB;Lp;En;Qk;Ajb;Oe;Acb;Hu;At;AaB;Ez;Ep;Es;JLS	ez;Eo;Aq;Jl;Er;Fh;Jz;JNE	ey;Bx;Aw;Af;Bm;Ag;Ao;Gw;Do;AvQ;Hb;BoL;Cl;Pv;b3:;Aco;AgD;JCS	b4;BjQ;Hu;At;AaB;Ez;Ep;Es;JLS	ex;Eo;Aq;Jl;Er;Bf;Jz;JNE	ew;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Acb;Hu;At;Ip;Ep;Es;JLS	ev;Eo;Aq;Jl;Er;Fh;Jz;JNE	eu;Bx;Aw;Af;Bm;Ag;Bc;Bv;Fn;AeD;Ed;ADDL	$24, R8;Bm6;MOVW	$6, (SI)(DI*1);MOVB	$0, (SI)(R8*1);Tr;DECL	(SI)(DI*1);Mo;Cl;Aew;Pv;b4:;Ao;Gw;BdB;Eb;Cl;Pv;b5:;Nq;b6:;AxE;Ie;Cc;Bj;Bs;Bz;Ec;JLS	et;By;Ca;Apw;Ib;Hl;Su;JNE	es;AtX;Ar;Br;Af;Ap;Ag;Aa;Db;Bd;BiD;Ix;Ji;b7:;Dm;Vh;Cq;Tl;b8:;Ah9;Be;Az;JGE	b9;MOVQ	CX, 272(SP);MOVL	SI, 136(SP);Ab;Al;Aj;Ak;MOVQ	272(SP), CX;Vh;MOVL	136(SP), SI;Ba;Aa;b9:;Fn;Mm;MOVQ	R8, 232(SP);Bh1;AtW;BhZ;Atv;LEAL	24(DI), R11;BaV;Iw;Ta;ba:;BbC;AoZ;MOVQ	(R13), SI;Fs;Bi;Bdb;Af;Ap;Ag;Aa;Db;Bd;Vh;Fn;Alm;Rx;Ab8;AhJ;Vj;Acj;bb:;AoZ;BbC;Be;Az;JGE	bc;MOVQ	CX, 264(SP);Ab;Al;Aj;Ak;MOVQ	264(SP), CX;Vh;Acj;Fn;Alm;Rx;Ab8;AhJ;Vj;Ba;Aa;bc:;MOVL	(CX)(R8*1), R13;Af0;ADDL	$-9, R13;Wh;JGT	bf;MOVL	R15, 168(SP);Beo;Aaw;ADDL	$8, R12;Md;bd:;Wh;Aax;Tl;Iw;Md;be:;MOVL	168(SP), R15;Wo;bf:;BfP;Ajs;CMPL	R13, $4;JGT	bg;Iw;Md;bg:;BlT;ADDL	$-32, R15;Ag4;Ku;Md;bh:;LEAL	-33(R13), R11;Oc;JLS	bt;Arb;JEQ	bl;CMPL	R13, $92;Ag5;Bqm;Ak9;AbQ;AiK;AiH;CMPQ	R13, R11;JLS	er;AiF;Al0;MOVQ	(R13)(R11*1), R15;MOVQ	8(R13)(R11*1), R11;Bf;Wi;JNE	eq;MOVQ	(R11), SI;Fs;Bi;Bod;Af;Ap;Ag;Aa;As;Abd;Cw;Dz;CMPL	R8, $13;AbJ;An4;Di;At;Ka;Cs;Da;Co;JLS	ep;Cz;Aq;Ia;Hs;Bf;Dp;JNE	eo;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Dz;Abd;Cw;bi:;Ye;JNE	bj;Vh;Fn;Alm;Ab8;AhJ;Dn;Cq;Acj;Vj;Rx;Md;bj:;AzD;Di;At;Ka;Cs;Da;Co;JLS	en;Cz;Aq;Ia;Hs;Fy;Dp;JNE	em;Bx;Aw;Af;Bm;Ag;Bc;Pn;Bb;Ajr;ApH;Av;Vh;Alm;Rx;Ab8;AhJ;Ax;MOVQ	DI, CX;Acj;Vj;Fn;bk:;Bqo;Ala;Wy;Aev;Aeo;Axe;JLS	el;Aen;Al1;BmF;BnK;Bf;AmI;AgR;JMP	ek;bl:;Qp;Ahd;Ayj;Cu;Aay;LEAL	2(R9), R10;Ayj;Cu;Aay;Im;Ayj;Cu;Aay;LEAL	11(R9), R10;Ayj;Ow;Adv;bm:;Jx;JCC	bs;MOVWLZX	R12, SI;BhZ;AoR;CMPL	DX, $-1;CMOVLEQ	SI, DX;Ah9;MOVL	$35, SI;Ae4;bn:;Alm;Aso;Vh;Qp;AhL;Dm;Cq;Fn;Acu;bo:;MOVL	SI, 148(SP);Be;Az;JGE	bp;MOVQ	CX, 240(SP);Ab;Al;Aj;Ak;Auy;Vh;AaM;Fn;Alm;Qp;AhL;Ba;Aa;bp:;Bqm;Ak9;Rq;Aeu;AiG;CMPQ	R12, R11;JLS	ej;AiE;Al0;MOVQ	(R12)(R11*1), R13;MOVQ	8(R12)(R11*1), R11;Bf;Od;JNE	ei;MOVQ	(R11), SI;Fs;Bi;Bod;Af;Ap;Ag;Aa;As;Hf;Ve;Bu;AeZ;Ye;AbK;AbE;bq:;Av;JMP	d9;br:;Qp;JMP	bv;bs:;Ev;JMP	d9;bt:;Qp;JMP	bv;bu:;Qp;bv:;LEAL	24(DI), R10;BeM;Apr;Me;Qt;Qr;AmJ;JLS	eh;Qq;Aqs;MOVQ	(R11)(R10*1), R13;Btf;Fy;Od;JNE	eg;MOVQ	(R10), CX;Fs;AiJ;Af;Bm;Ag;Tv;ORL	AX, CX;Do;Fg;Po;Gh;JCS	bw;Bw;Ix;Ed;Ts;Aef;JMP	c6;bw:;Ed;AxR;Ash;Cu;Ag7;Bw;Ix;Ts;Aef;AbF;bx:;AtW;Vq;AyW;LEAL	(R12)(R10*2), R13;LEAL	-2(R13), R13;Ek;Aef;LEAL	1(R15), CX;Ayk;MOVWLZX	(DI)(R13*1), R13;Bb;Aig;AfR;Bw;AyM;CMOVLNE	SI, R11;Aaj;AjM;MOVWLZX	R11, CX;BfS;JCS	ca;by:;LEAL	2(R15), R12;BqE;El;Ajw;Bo3;AeP;JHI	c2;Ts;AbF;bz:;AtM;BqE;El;JEQ	c0;Ts;AbF;c0:;AoT;AiC;MOVL	(DI)(R12*1), AX;ADDL	$-34, AX;LEAL	3(R15), CX;Ayk;MOVL	CX, 168(SP);AoD;Gf;MOVQ	$4611686018427387937, R10;SHRQ	CX, R10;Bfp;SETCS	R9B;Zb;Av4;AzE;Av4;AzB;ORL	R10, R9;Jo;JCC	c1;Ts;AbF;c1:;MOVWLZX	R11, R9;AmB;JLS	c4;Rx;Zi;c2:;LEAL	24(R8), R11;MOVBLZX	(DI)(R11*1), R11;Dc;JEQ	c3;Ts;AbF;c3:;Ts;CMPL	R11, R13;JGE	c5;Ao;Gw;MOVW	$2, (DI)(CX*1);LEAL	-1(R10), CX;MOVL	CX, (DI)(R9*1);Nz;Cl;It;Pv;c4:;Ts;c5:;MOVL	R15, R9;BqF;NOTL	R9;Xj;ORL	R9, R10;Jw;JCC	c9;c6:;BfG;AbL;LEAL	3(R15), R9;BqF;Jy;AjN;Kk;Ax4;AoR;Bl;Ae8;c7:;Nz;Bl;It;Pv;c8:;Nz;Bl;It;Pv;c9:;Ao;Gw;MOVW	$0, (DI)(CX*1);Nz;Cl;It;Pv;ca:;LEAL	1(R10), SI;Ai2;BrN;BfU;JCC	ci;MOVQ	AX, 232(SP);MOVL	R8, 180(SP);AkQ;Axl;CMPL	SI, R10;CMOVLCS	R10, SI;Arg;AdG;CMOVLHI	SI, R10;MOVL	R10, 144(SP);LEAL	(R10)(R10*1), SI;Dd;JEQ	cg;El;JEQ	cf;AoY;Bmi;LEAL	-8(R12), R13;Ek;MOVQ	(DI)(R13*1), R13;MOVQ	R13, 192(SP);MOVLQSX	R13, CX;No;SHLL	CX, R15;BbM;MOVQ	CX, 216(SP);MOVLQSX	SI, R11;ADDQ	CX, R11;LEAL	4(R11), R9;SHRQ	$5, R13;MOVQ	R13, 208(SP);MOVLQSX	R13, R13;BeN;MOVQ	R13, 200(SP);ADDL	$4, R13;SUBL	R15, R12;AoX;Qy;MOVL	$-1, R8;Awi;Aw2;MOVL	R15, R8;CMOVLHI	R9, R15;Bf5;CMOVLCS	R13, R8;CMPL	R8, $32768;JLS	cb;ADDL	$65539, R8;Avr;AeW;LEAL	65539(R15), R9;AiX;Ra;Cm;AbP;AbR;Ce;Px;Qa;AeK;Aab;Zy;Yd;Sl;Cm;Ya;Dy;No;Aaa;BSRQ	R9, R8;Aab;Zy;Yd;Sl;Dy;Qc;AiV;AwY;JEQ	ce;AjK;cb:;LEAL	-1(R15), R9;Ce;Px;Qa;Wf;Sn;Qv;Bp;Ajx;AeW;Sm;Oa;Ce;Ya;Gf;No;Aaa;Cm;AbP;AbR;AeK;Aab;Zy;Yd;Sl;Dy;Qc;AiV;CMPL	R15, R8;JEQ	ce;cc:;Gy;Gl;Au;Agr;Alk;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;JEQ	cd;Xs;Auw;Ie;Bdi;Aek;Mj;Jf;Aai;Bp;JEQ	cl;Bdu;AtU;Fi;Acm;JMP	cm;cd:;AlR;Aj0;Bl;AgZ;ce:;BbL;LEAQ	(CX)(R13*1), R8;Ae7;cf:;Py;BcU;Au;In;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn18(SB);Bo;Bc;Bv;Ff;Pr;AgZ;cg:;Py;BcU;Au;Acv;Ab;Ah;Sr;Bc;Bv;Ff;Pr;Bl;ch:;AzG;Ab5;MOVL	R8, (SI)(CX*1);Bcp;Baf;AsL;Bjr;Axy;Lu;Akz;Kq;Atd;Vr;ci:;LEAL	(R12)(R10*2), CX;Dx;MOVW	R11, (DI)(CX*1);MOVL	SI, (DI)(R9*1);Ao;Gw;MOVW	$1, (DI)(CX*1);Nz;Cl;It;cj:;AiL;AcW;Cx;Bn;ck:;Aro;Dx;Wc;Ai8;Apk;Bo8;ORQ	R11, R9;MOVQ	R9, (DI)(CX*1);Cn;Aa7;AgZ;cl:;Gy;Gl;Au;AsB;ApB;Apz;Ab;Ah;Am;Bh;Hm;Ay;Alo;Ei;MOVQ	232(SP), AX;Aou;BjF;ApE;Ae7;cm:;Be;Az;JGE	cn;AtA;Au;Ab;Al;Aj;Ak;Ay;Bnh;ApE;Fm;Mj;Zg;Acm;Ba;cn:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	cm;Aav;co:;Bkv;BbS;Au;Gu;Ga;Ko;Af;Wg;Ag;Ay;Alo;Ei;Ix;Ed;Kk;AhL;MOVL	108(SP), AX;cp:;Bkv;Be;Az;JGE	cq;MOVQ	DI, 256(SP);Au;Ab;Al;Aj;Ak;Ay;Ix;MOVQ	256(SP), DI;Ed;Kk;AhL;Ba;MOVL	108(SP), AX;cq:;MOVQ	232(SP), R11;Brj;CMPL	R12, $81;JLE	cw;Vn;ADDL	$-82, R12;St;JGT	cr;ADDL	$-82, R13;JEQ	cs;AbG;cr:;Aq4;JEQ	cz;Aq5;JEQ	d0;Ao4;ADDL	$-114, R13;Wh;JGT	cu;Sf;ADDL	$-114, R12;JNE	ct;cs:;ORL	$8, AX;Ey;ct:;Wh;JNE	cv;AbG;cu:;BfP;JEQ	cz;CMPL	R13, $3;JEQ	d0;Sf;cv:;ADDL	$-96, R15;JEQ	d1;AwT;JEQ	cx;CMPL	R15, $6;JEQ	cz;AbG;cw:;Vn;ADDL	$-66, R12;JNE	cy;cx:;ORL	$64, AX;Ey;cy:;LEAL	-67(R13), R15;AwT;JLS	d8;CMPL	R12, $4;JNE	d2;cz:;ORL	$16, AX;d0:;Kr;Cy;Rq;AuR;AuF;Axc;JLS	eb;AuC;Ct;BmC;BnI;Bf;Od;JEQ	co;JMP	ea;d1:;Ax4;Kr;Cy;Mz;MOVQ	R10, 168(DX);MOVQ	48(DX), R10;AeU;JLS	ef;MOVQ	40(DX), R10;Ct;MOVQ	(R10)(DI*1), R11;MOVQ	8(R10)(DI*1), DI;Bf;Iy;JNE	ee;BbS;Au;Gu;Ga;Ko;Af;Wg;Ag;Aa;As;Tr;Hu;At;Ip;Ep;Es;JLS	ed;Eo;Aq;Jl;Er;Fh;Jz;JNE	ec;Bx;Aw;Af;Bm;Ag;Aa;Hg;Bd;AaG;ORL	$4, CX;Ea;Ed;Kk;Hz;AbG;d2:;CMPL	R13, $34;JNE	d5;Ax4;Kr;Cy;Rq;AuR;AuF;Axc;JLS	e9;AuC;Ct;BmC;BnI;Bf;Od;JNE	e8;AoR;BbS;Au;Gu;Ga;Ko;Af;Wg;Ag;Aa;As;Tr;Hu;At;Ip;Fp;Fa;JLS	e7;Fo;Aq;Vz;Ju;Fh;Kt;JNE	e6;Bx;Aw;Af;Bm;Ag;Aa;Db;AiD;AdH;En;Ahy;ORL	$2, R9;Bfx;JEQ	d3;Ea;Zl;AuN;Bq;Ed;Kk;AbG;d3:;Acb;Bql;Ak9;Fv;Ej;Fp;Bgi;JLS	e5;Fo;Al0;BsZ;BcM;Bf;Mt;JNE	e4;Ail;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Abd;Lp;En;Bfx;JEQ	d4;Ea;Kk;Akh;Kq;Bq;Ed;AbG;d4:;Acb;Hu;At;AaB;Ez;Ep;Es;JLS	e3;Eo;Aq;Jl;Er;Bf;Jz;JNE	e2;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Tr;Hu;At;Ip;Ep;Es;JLS	e1;Eo;Aq;Jl;Er;Fh;Jz;JNE	e0;Bx;Aw;Af;Bm;Ag;Aa;Hg;Bd;AaG;ORL	$34, CX;Ea;Ed;Kk;Hz;AbG;d5:;CMPL	R13, $39;JNE	d8;Ax4;Kr;Cy;Rq;AuR;AuF;Axc;JLS	dz;AuC;Ct;BmC;BnI;Bf;Od;JNE	dy;AoR;BbS;Au;Gu;Ga;Ko;Af;Wg;Ag;Aa;As;Tr;Hu;At;Ip;Fp;Fa;JLS	dx;Fo;Aq;Vz;Ju;Fh;Kt;JNE	dw;Bx;Aw;Af;Bm;Ag;Aa;Db;AiD;AdH;En;Ahy;ORL	$1, R9;CMPL	DI, $39;JEQ	d6;Ea;Zl;AuN;Bq;Ed;Kk;AbG;d6:;Acb;Bql;Ak9;Fv;Ej;Fp;Bgi;JLS	dv;Fo;Al0;BsZ;BcM;Bf;Mt;JNE	du;AtV;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Abd;Lp;En;CMPL	DI, $39;JEQ	d7;Ea;Kk;MOVL	140(SP), AX;Kq;Bq;Ed;AbG;d7:;Acb;Hu;At;AaB;Ez;Ep;Es;JLS	dt;Eo;Aq;Jl;Er;Bf;Jz;JNE	ds;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Tr;Hu;At;Ip;Ep;Es;JLS	dr;Eo;Aq;Jl;Er;Fh;Jz;JNE	dq;Bx;Aw;Af;Bm;Ag;Aa;Db;En;Ahy;ORL	$33, R9;Ea;Zl;AuN;Bq;Ed;Kk;d8:;TESTL	$7, AX;JNE	da;Au;Ev;d9:;Gq;Eb;Bl;Pv;da:;LEAL	12(R8), SI;LEAL	16(R8), R10;AyS;AjS;LEAL	20(R8), R13;Brl;Aj3;Ac7;JCC	dk;BbA;AoR;MOVL	R12, 48(SP);AtI;AoB;BeK;BfO;CMOVLCS	R15, R12;Amz;BiO;CMOVLHI	R12, R15;Ao8;Cf;JEQ	dg;AoH;LEAL	-8(CX), R11;Eu;MOVQ	(DI)(R11*1), R11;MOVQ	R11, 184(SP);MOVLQSX	R11, R12;AuS;Hj;Aqr;MOVLQSX	R9, R12;MOVQ	R12, 216(SP);BbM;ADDQ	R12, CX;AmS;SHRQ	$5, R11;MOVQ	R11, 208(SP);BbK;ADDQ	R12, R11;Bob;Amb;Tw;SUBL	R9, SI;Bmd;CMPL	R8, CX;BiE;CMOVLCS	R13, R8;CMPL	R8, R9;AtY;CMOVLHI	R8, R9;AeP;Awh;BfQ;JLS	db;LEAL	65539(R13), R8;Avr;AeW;AqC;AiX;Ra;Cm;AbP;AbR;Ce;Px;Qa;AeK;Aab;Zy;Yd;Sl;Cm;Agn;Dy;AdF;Al2;BSRQ	R9, R8;Aab;Zy;Yd;Sl;Dy;Qc;AiV;Bf5;JEQ	df;JMP	dd;db:;LEAL	-1(R9), R8;Cm;AbP;AbR;AeK;Aab;Zy;Bu;JNE	dc;Agn;JMP	dd;dc:;LEAL	-1(R13), R9;Yd;Sl;Cm;Agn;Dy;AdF;Al2;Vt;AbP;AbR;AeK;Aab;Zy;Yd;Sl;Dy;Qc;AiV;AwS;JEQ	df;dd:;Gy;Gl;Au;Agr;Bna;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;JEQ	de;Xs;Auw;Ie;Bdi;AnF;Aus;Jf;Awj;Cu;JEQ	dn;Bdt;AoQ;Fi;Ah0;JMP	do;de:;AlR;Aj0;Akd;AhL;Azk;Kq;Gs;JMP	dm;df:;MOVLQSX	SI, CX;LEAQ	(CX)(R12*1), R8;JMP	dl;dg:;BaS;Gy;Gl;LEAL	16(R15), BX;Au;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;JNE	dh;AlR;Aj0;Ze;Ai;JMP	di;dh:;AxV;Ze;AoG;Avq;BdQ;MOVQ	R8, (SI)(CX*1);AxI;di:;Azt;As2;dj:;Aca;BkC;AfC;Bav;Kk;AhL;Acy;AdY;Dm;Akd;Ed;Kq;dk:;Bsm;ADDL	R11, CX;Dx;MOVB	AL, (DI)(CX*1);SHRL	$4, AX;AcW;LEAL	24(R8), CX;MOVB	AL, (DI)(CX*1);LEAL	4(R9), CX;MOVW	$3, (DI)(CX*1);Nz;Cl;It;Pv;dl:;Aro;Dx;Bnc;Ai8;Bbh;Bo8;ORQ	R11, R9;MOVQ	R9, (DI)(CX*1);dm:;Bri;AxB;Cn;Dy;Zl;Ad8;Pq;Uc;JMP	dj;dn:;Gy;Gl;Au;Azo;ApB;Auq;Ab;Ah;Am;Bh;Hm;Ay;Alo;Ei;Akd;AhL;Azk;ApE;JMP	dl;do:;Be;Az;JGE	dp;Blo;Au;Ab;Al;Aj;Ak;Ay;ApF;ApE;AnF;Asw;AhI;Ah0;Ba;dp:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Amt;JHI	do;JMP	dn;dq:;Ef;Ae;Ad;dr:;Ac;ds:;Ef;Ae;Ad;dt:;Ac;du:;Gk;Ae;Ad;dv:;Ac;dw:;Dr;Ae;Ad;dx:;Ac;dy:;Gg;Ae;Ad;dz:;Ac;e0:;Ef;Ae;Ad;e1:;Ac;e2:;Ef;Ae;Ad;e3:;Ac;e4:;Gk;Ae;Ad;e5:;Ac;e6:;Dr;Ae;Ad;e7:;Ac;e8:;Gg;Ae;Ad;e9:;Ac;ea:;Gg;Ae;Ad;eb:;Ac;ec:;Ef;Ae;Ad;ed:;Ac;ee:;Fq;Ae;Ad;ef:;Ac;eg:;Gg;Ae;Ad;eh:;Ac;ei:;Gg;Ae;Ad;ej:;Ac;ek:;Av;Ae;Ad;el:;Ac;em:;Bt;Ae;Ad;en:;Ac;eo:;Bt;Ae;Ad;ep:;Ac;eq:;Io;Ae;Ad;er:;Ac;es:;Gk;Ax;Ae;Ad;et:;Ac;eu:;Ef;Ae;Ad;ev:;Ac;ew:;Ef;Ae;Ad;ex:;Ac;ey:;Ef;Ae;Ad;ez:;Ac;f0:;Fq;Ae;Ad;f1:;Ac;f2:;Ef;Ae;Ad;f3:;Ac;f4:;Ef;Dm;Ae;Ad;f5:;Ac;f6:;Bt;Bq;Ae;Ad;f7:;Ac;f8:;Ef;Ae;Ad;f9:;Ac;fa:;Ef;Ax;Ae;Ad;fb:;Ac;fc:;Fq;Ax;Ae;Ad;fd:;Ac;fe:;Ef;Ae;Ad;ff:;Ac;fg:;Ef;Ae;Ad;fh:;Ac;fi:;Dr;Ax;Ae;Ad;fj:;Ac;fk:;Bt;Bq;Ae;Ad;fl:;Ac;fm:;Dr;Ae;Ad;fn:;Ac;fo:;Fq;Ae;Ad;fp:;Ac;fq:;Fq;Ae;Ad;fr:;Ac;fs:;Bt;Bq;Ae;Ad;ft:;Ac;fu:;Ef;Ae;Ad;fv:;Ac;fw:;Ef;Ae;Ad;fx:;Ac;fy:;Bt;Dm;Ae;Ad;fz:;Ac;g0:;Dr;Ae;Ad;g1:;Ac;Gn

TEXT ·Fn127(SB), $240-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As;Bhc;MOVL	R8, 140(SP);Aj7;Bp;Lj;LEAL	-8(R9), R8;Cm;Auj;Aa9;Tl;Zz;Dv;Bg;SUBL	SI, R9;At9;Cn;Al5;Vw;Am0;Gu;Ab;Ah;Am;Bh;Hm;Aa;As;Ud;LEAL	20(DX), R8;Dz;AyI;Ab4;MOVQ	$0, (SI)(R8*1);Ao;Sd;Bk;Yb;a1:;Acq;MOVQ	R9, 200(SP);Anu;Cu;La;BhW;LEAL	4(BX), R11;Asl;MOVL	(SI)(R11*1), SI;Cg;a2:;LEAL	-8(R10), R8;Cm;Auj;Aa9;Tl;Zz;Dv;Bg;SUBL	SI, R10;At9;Cn;Al5;Vw;Am0;Kj;Ab;Ah;Am;Bh;Hm;Aa;Cp;Xq;AmX;Dz;Anc;Abc;Anc;Ii;Ix;Yb;a3:;MOVL	SI, 56(SP);LEAL	(R10)(R10*1), DI;Yj;BbB;Dv;Bg;Aw6;Bff;Arg;MOVL	$8, DX;CMOVLHI	SI, DX;BaA;LEAL	(DX)(DX*1), BX;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Lb;Uj;Tm;AnL;Id;Hh;a4:;AnL;Axn;LEAL	8(AX), R10;Ce;AcS;Agt;Bol;LEAL	16(AX), R9;a5:;Hr;LEAL	8(R10), R11;Ak0;Abc;AcA;LEAL	4(R10), R12;Az3;BlE;As5;Bqi;Ce;BdA;Qp;Bp;Un;BaU;AoX;Ao;Aa0;Xa;LEAL	24(R10), R15;BeS;LEAL	1(CX), AX;Fr;SETNE	(R15);MOVBLZX	(AX)(SI*1), DI;Ck;Wq;Afj;Jp;a6:;MOVL	DI, 128(SP);LEAL	20(R10), R13;Ahw;Ab4;MOVL	(SI)(R8*1), AX;Abr;JCC	ag;Ba6;Bb;Ym;MOVL	AX, 92(SP);LEAL	-8(AX), R15;Et;Bs8;MOVQ	R15, 160(SP);MOVLQSX	R15, R11;Boc;Ar1;Bd3;MOVLQSX	R12, R11;MOVQ	R11, 192(SP);Aa9;Amf;AmT;Bph;MOVQ	R15, 184(SP);BbN;ADDQ	R11, R15;Boi;Beu;SUBL	R12, AX;AoB;CMPL	R9, CX;MOVL	$-1, R10;AqS;AmG;Ba3;Awk;AwL;Bfi;BfA;JLS	a7;LEAL	65539(R10), R9;AiX;Ra;LEAL	65539(R12), R10;Bd6;Wj;Ce;Px;Qa;Dt;AmZ;Am2;Wf;Sn;Qv;Sm;Oa;Ce;AcJ;Gf;No;Aaa;BSRQ	R10, R9;Sn;Qv;Sm;Oa;Gf;Hj;AiW;Aw2;Wl;Jh;a7:;LEAL	-1(R12), R9;Ce;Px;Qa;Wf;Sn;Qv;Bp;Ll;AcJ;Jh;a8:;Wj;Sm;Oa;Ce;AcJ;Gf;No;Aaa;Ua;Px;Qa;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;Arc;Wl;a9:;Gy;Gl;Au;Qu;Bm4;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Mu;Xs;Wc;Ie;AlI;Fm;Bnb;Jf;Awj;Cu;Ys;Ap4;Blh;Fi;Vj;Mc;aa:;Uj;Tm;Afv;Ab4;Ab1;Id;Rj;ab:;MOVLQSX	AX, R9;Ai5;Jq;ac:;Gy;Gl;Bhl;Au;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Nl;Uj;Tm;Fm;Agx;Hw;ad:;Adz;Fm;Im;Aqt;ORQ	$4, R10;Btv;AxH;Hw;ae:;MOVQ	BX, 168(DX);Bn;af:;Ab2;AcA;Ab4;Ate;Ao;Hr;Atf;Dm;Vs;ag:;Ap4;MOVQ	BX, 144(SP);LEAL	16(R10), R8;Atm;Ama;Nv;Au;Ab;Ah;Am;Bh;Je;BjB;LEAL	2(DX), SI;Ao;Ay;Afv;Abc;Qp;AnP;AaK;Ak7;AiA;MOVQ	144(SP), BX;ah:;LEAL	1(AX), R10;Jf;Adh;MOVL	(SI)(R12*1), R10;MOVL	(SI)(R11*1), R13;Uq;ai:;ADDL	$2, DI;AnP;Xl;aj:;Aty;Aa2;Be;Az;JGE	ak;AkX;Au1;Au;Ab;Al;Aj;Ak;Ao;Ay;Aem;Ns;Abc;Qp;Xj;AaK;Oo;Ba;ak:;LEAL	(CX)(DI*1), R15;LEAL	2(R15), R15;Et;LEAL	1(R10), AX;MOVWLZX	(SI)(R15*1), R15;Aso;BfR;JCC	au;MOVW	R15, 50(SP);BkB;BeJ;Bfq;CMOVLCS	R13, AX;Awl;BiN;CMOVLHI	AX, R13;Acx;LEAL	(R13)(R13*1), AX;Baq;Dc;Aap;Bb;Yq;AtB;LEAL	-8(R11), R10;Dt;Alg;MOVQ	R10, 152(SP);BbH;Hj;Aqr;AtQ;At8;AuM;MOVLQSX	AX, DX;AvS;MOVQ	DX, 176(SP);LEAL	4(DX), DI;SHRQ	$5, R10;MOVQ	R10, 184(SP);BbI;BeM;MOVQ	R10, 168(SP);AvA;Bpn;MOVL	R11, 108(SP);AqX;BiD;CMOVLCS	DX, DI;Ajb;CMOVLHI	DI, R9;Asq;CMPL	DI, R10;CMOVLCS	R10, DI;Bfw;AjD;AvB;Bd5;Sv;AqC;AiX;Ra;Cr;Ahf;Ahg;Ce;Px;Qa;Ai9;AcV;AeB;AcU;Zx;Cr;BcX;Cj;Ge;Agw;BSRQ	R9, DI;AcV;AeB;AcU;Zx;Cj;Kd;Agv;AqX;Sx;Fc;al:;Ra;Ce;Px;Qa;Wf;Sn;Qv;Bp;Abz;Sv;Sm;Oa;Ce;BcX;Gf;Ge;Agw;Cr;Ahf;Ahg;Ai9;AcV;AeB;AcU;Zx;Cj;Kd;Agv;AwF;Tf;am:;MOVLQSX	R11, DX;ADDQ	R10, DX;Mx;an:;Cb;Aa;Bg;MOVQ	176(SP), BX;MOVQ	152(SP), CX;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Uv;Aqa;Anh;Bl;Ri;ao:;Xs;Wc;Ie;AlI;Bnc;AfS;Jf;Aai;Bp;Ade;Bds;AtR;Fi;Acm;Ig;ap:;Py;BcU;Au;Lf;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Ri;aq:;Gy;Gl;LEAL	(R13)(R13*1), BX;Ady;Au;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Ok;BtQ;Brc;Agx;Pb;ar:;LEAL	8(AX), BX;AdX;Cm;Avq;BdQ;MOVQ	R8, (SI)(BX*1);AxH;as:;Baa;AfP;at:;Akk;Aoq;BlF;Bcn;BkC;Aew;Qp;AaK;MOVWLZX	50(SP), R15;AkG;Xl;Dm;Ns;Hz;Ao;au:;MOVL	AX, (SI)(R12*1);LEAL	(R11)(R10*2), R10;Dt;MOVW	R15, (SI)(R10*1);LEAL	5(DI), R10;Jf;JHI	ai;Nj;av:;Azv;Bjx;LEAL	1(CX), R9;Pq;Nv;Hz;Gf;Yt;aw:;Gy;Gl;Au;Bjz;MOVQ	168(SP), CX;MOVQ	152(SP), DI;Ab;Ah;Am;Bh;Hm;Aa;As;Bd;Ata;Abc;AaK;Aoq;MOVWLZX	50(SP), R15;Bnd;ax:;LEAL	-8(DX), DI;Cr;MOVQ	152(SP), R9;Ai8;Xl;Aqt;ORQ	R10, R9;MOVQ	R9, (SI)(DI*1);AkM;Ay;Ri;ay:;Be;Az;JGE	az;AkR;Au;Ab;Al;Aj;Ak;Ay;Xx;ApA;Afu;AfS;Ts;Acm;Ba;az:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	ay;Sz;b0:;BgZ;Dt;MOVQ	160(SP), R11;AgC;AfU;SHLQ	$5, R12;BdS;Btx;b1:;Pq;Gu;Fm;Hw;b2:;Gy;Gl;Au;Ass;Alj;Ali;Ab;Ah;Am;Bh;Hm;Ay;Cd;Ei;Afv;Ab4;Ab1;Wc;Jq;b3:;Be;Az;JGE	b4;AkS;Au;Ab;Al;Aj;Ak;Ay;AiA;ApA;Fm;AhA;AhY;Vj;Ba;b4:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Amt;JHI	b3;Kz

TEXT ·Fn138(SB), $120-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	10(DI), R9;Afh;Bp;Tf;LEAL	7(DI), R9;BhZ;ArN;Afh;Dc;Uu;Jo;JCS	aa;LEAL	6(DI), R9;Ahi;Jy;Rb;Vk;Afh;Jy;Hx;LEAL	5(DI), R9;Ahi;Bp;Hx;Pf;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn139(SB);Bo;Bc;Ff;Bb;Ll;ApI;Av;Ao;Bk;Ev;An;a1:;Ahc;Afh;Jy;La;Lu;Aj6;Bf6;Yl;a2:;LEAL	9(DI), R9;Afh;Bp;Wp;Lu;Ap1;Ahs;Cu;Pc;De;Hn;a3:;Pf;Bg;Hy;Hq;Ab;Ah;Am;Hv;Bo;Ay;Alp;Ly;Bb;Ic;Gi;Au;Ao;An;Aer;Pk;Bk;a4:;Cv;JEQ	c0;AaA;AfX;Pv;a5:;AbN;MOVW	$9, (R8)(DI*1);AxL;Agy;Cc;Bj;Bs;Bz;Ec;JLS	bz;By;Ca;Aba;Ib;Fy;Kt;AjM;Bay;Ar;Br;Af;Ap;Ag;Bc;Ff;Bb;Sw;Cl;Mw;a6:;Bv;Fn;Mm;MOVQ	R8, 96(SP);Bh1;MOVL	R9, 88(SP);AgX;a7:;AjW;So;Cy;Bj;Bs;Bz;Fb;JLS	bp;By;Ct;Zo;Km;Bf;Jz;Ae9;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hf;Aw;Arv;MOVW	$1, (SI)(R8*1);Bhc;Di;At;Gp;Ez;Ep;Es;JLS	bn;Eo;Aq;Jl;Er;Hl;Fa;Aay;Bx;Af;Bm;Ag;Cl;Cx;Bn;a8:;Mo;Pq;Kb;a9:;Lu;Aj6;SHLL	$24, R9;Gd;aa:;Xo;Ay3;NOTL	R11;Aqk;SHLL	$24, R12;Ac1;AgP;AfY;Gd;ab:;CMPL	R12, $553648128;Sx;AfY;ac:;ADDL	$6, DI;Yz;LEAQ	(R8)(R11*1), R12;BbF;Bj;ArR;Bs;Bz;CMPQ	SI, R12;JLS	bl;By;Bd4;MOVQ	(SI)(R12*1), R8;AuI;Bf;Jz;Ads;AfX;AtB;Bk3;Apf;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hf;Ki;Ps;Aby;Ih;Nj;ad:;Ih;CMPL	R8, $704643072;Wr;Aw;AjT;Fk;At;Gp;Ez;Ep;Es;JLS	bj;Eo;Aq;Aiq;Er;Hl;Co;AbJ;Bx;Af;Bm;Ag;Aa;Db;Aw;Zj;BiW;Hf;CMPL	SI, $42;Td;Ih;Mo;ae:;Qm;AbT;Jy;Rc;Gb;Bl;Dm;Mw;af:;SARL	$24, R8;AeR;Yo;Ajg;Yn;Aw;Ane;Uq;ag:;Aw;AoG;AdO;AeR;Rd;Bi;Uq;ah:;Ez;Bl;Cx;Bn;ai:;Aw;Ai;aj:;LEAL	24(BX), R8;Di;At;Gp;Ez;Ep;Es;JLS	bh;Eo;Aq;Aiq;Er;Yc;Co;AbI;Bl2;Ah5;Bx;Af;Bm;Ag;Bc;Bv;Ff;Bb;Yx;Fn;Mm;MOVQ	R8, 96(SP);AxF;Bbv;LEAL	12(DI), R10;BaO;LEAL	12(DI), R11;Ad7;Cl;Rz;Yt;ak:;CMPL	SI, $47;Te;Gb;Bl;Dm;Mw;al:;LEAL	4(BX), DX;MOVW	$6, (CX)(DX*1);Eb;Kb;am:;AbN;MOVW	$7, (R8)(DI*1);AjW;So;Cy;Bj;Bs;Bz;Fb;JLS	ar;By;Ct;Zo;Km;Bf;Jz;Th;Ar;Br;Ai;Af;Ap;Ag;Do;Bm7;Kb;an:;Gb;Bl;Ax;ao:;AuK;Cx;Bn;ap:;MOVQ	DI, 168(SI);Cl;Cx;Bn;aq:;Ef;Ae;Ad;ar:;Ac;as:;Ui;Iz;Mj;Mi;Dm;Tt;Aci;Fn;at:;Ah1;Be;Az;JGE	au;Ad2;Zu;Av;Ab;Al;Aj;Ak;Bc;Aci;Ot;Fn;Ui;Iz;Mj;Mi;Ba;Tt;au:;MOVBLZX	(SI)(R8*1), R12;AtF;Ms;Wu;AwQ;Ol;DECL	AX;Anf;Rj;av:;BfM;Ade;Anf;Rj;aw:;Agz;At;AbQ;MOVQ	R13, 168(CX);MOVQ	48(CX), R13;Aam;JLS	bf;MOVQ	40(CX), R13;Aq;BmE;BnJ;Fh;Wi;Aax;Ar;Av;Fs;Af;Ap;Ag;Aa;Db;Dl;AaW;Ky;ax:;Awy;Ado;Jn;At;AbQ;MOVQ	R13, 168(CX);MOVQ	48(CX), R13;Aam;AjH;MOVQ	40(CX), R13;Aq;BmE;BnJ;Fh;Wi;Ag3;Ar;Av;Fs;Af;Ap;Ag;Aa;Db;Dl;AaW;CMPL	DI, $47;Yw;Fn;Ui;Iz;Mj;Mi;Ah0;Ax;Mo;Tt;De;Bc;Rj;ay:;CMPL	DI, $42;Adf;Fn;Ui;Iz;Mj;Mi;Ah0;Ax;Mo;Tt;Anf;Bc;Rj;az:;Fn;Ui;Iz;Mj;Mi;Ah0;Ax;Mo;Tt;Ge;Bc;Rj;b0:;BfM;BdV;AyC;BeH;Anf;b1:;Aox;AvV;At;Wy;AlG;Alv;Ox;Ae3;Als;Aq;BmG;ApU;Bdv;Ari;Adq;Ad2;Ah1;Aga;Av;Fs;Ai;Bw;Af;Wg;Ag;Aa;As;Hf;Ki;AeR;Ys;Na;Mc;b2:;Na;Bu;Oe;Iz;Fk;At;Gp;Ez;Ep;Es;JLS	b9;Eo;Aq;Xt;Er;Fh;Dp;JNE	b8;Bx;Aw;Af;Bm;Ag;Aa;As;Hf;Na;b3:;Qm;Fk;At;Gp;Ez;Ep;Es;JLS	b7;Eo;Aq;Xt;Er;Fy;Dp;Yy;Bx;Aw;Af;Bm;Ag;Bc;Bv;Fu;Bb;Ro;Na;Bu;Wt;Dm;Wm;b4:;Dm;b5:;Lw;Qw;MOVW	$8, (SI)(DX*1);Mo;Pq;Kb;b6:;Bt;Ae;Ad;b7:;Ac;b8:;Bt;Ae;Ad;b9:;Ac;ba:;Mn;AcK;Ae;Ad;bb:;Ac;bc:;Io;Ae;Ad;bd:;Ac;be:;Io;Ae;Ad;bf:;Ac;bg:;Dr;Ax;Ae;Ad;bh:;Ac;bi:;Dr;Ax;Ae;Ad;bj:;Ac;bk:;Ef;Ae;Ad;bl:;Ac;bm:;Ef;Ax;Ae;Ad;bn:;Ac;bo:;Ef;Ae;Ad;bp:;Ac;bq:;MOVQ	32(CX), R10;Fn;Ui;Aoy;Ax;Agq;br:;Be;Az;JGE	bs;Zu;Av;Ab;Al;Aj;Ak;Bc;Ot;Fn;Ui;Aoy;Ba;bs:;LEAQ	(SI)(R9*1), R10;Apr;Me;Asp;Bc3;BcF;AmJ;JLS	bx;Bcx;Aqs;MOVQ	(R11)(R10*1), AX;MOVQ	8(R11)(R10*1), DX;Bf;Gx;Adw;BbC;Ar;Av;Fs;Ai;Af;Ap;Ag;Aa;Dl;Vi;Ac2;JEQ	bt;Hg;Le;So;Cy;Bj;Bs;Bz;Fb;JLS	bv;By;Ct;Ait;Km;Fy;Kt;Afb;Bx;Aw;Af;Bm;Ag;Bc;Pn;Bb;Ajr;Cl;Ax;Mw;bt:;Gb;Cl;Ax;Mw;bu:;Dr;Ae;Ad;bv:;Ac;bw:;Ae;Ad;bx:;Ac;by:;Dr;Ae;Ad;bz:;Ac;c0:;LEAL	2(DI), R10;Am8;Ow;JEQ	c1;Ml;Adm;c1:;Ahs;ADDL	$-98, R10;CMPL	R10, $16;JLS	c2;Ml;Adm;c2:;BbI;Ml;AuQ;Ph;Bo7;TESTL	$65539, R11;JNE	c9;c3:;LEAL	3(DI), R10;Am8;Ow;JEQ	c8;AxP;Am8;Ow;Afc;Ahs;BfB;JEQ	c7;c4:;LEAL	5(DI), CX;MOVBLZX	(R8)(CX*1), CX;Aaj;JEQ	c5;Gb;Bl;Ax;Mw;c5:;MOVL	(R8)(R9*1), CX;ADDL	$-48, CX;CMPL	CX, $9;JLS	c6;Gb;Bl;Ax;Mw;c6:;Bic;Jv;Sd;Ab;Ah;CALL ·Fn142(SB);Bo;Bc;Ff;Mw;c7:;LEAL	8(DX), DI;Agy;Cc;Bj;Bs;Bz;Ec;JLS	ch;By;Ca;Aba;Nh;Aez;Pt;Ag9;Bay;Ft;Sd;Ai;Bw;Af;Du;Ag;Aa;As;Ir;Cr;Ayl;Bd;Bu;JEQ	ca;AuO;Ai;AjK;c8:;Bj;Bs;Df;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn141(SB);Bo;Cx;Bn;c9:;Bj;Bs;Df;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn140(SB);Bo;Cx;Bn;ca:;Ao;Gw;BdB;Eb;Pq;Kb;cb:;Ma;Cj;Fx;cc:;MOVL	CX, 52(SP);Be;Az;JGE	cd;Zu;Ab;Al;Aj;Ak;MOVL	52(SP), CX;Ot;Jm;Ba;Aa;cd:;Le;Di;At;Ew;Cs;Da;Co;JLS	cf;Cz;Aq;Ia;Hs;Bf;Dp;Afd;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Acg;Aan;Ui;Tk;Ov;AmF;JHI	cb;Ma;JMP	ca;ce:;Bt;Ae;Ad;cf:;Ac;cg:;Dr;Bq;Ae;Ad;ch:;Ac;ci:;Ao;An;Bk;Aer;Ho;Bw;Mq;AlE;cj:;Bj;Em;JGE	ck;Bdg;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;AcF;Aer;Ho;Eb;Aa;ck:;Aac;Cc;Bj;Bs;Bz;Ec;JLS	co;By;Ca;BmW;Ib;Iv;Ks;JNE	cn;Ar;Br;Bi;Af;Ap;Ag;Aa;As;Jm;Om;En;Cf;JNE	cl;Ai;JMP	cm;cl:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Jm;cm:;Cf;Afe;Ao;An;Zt;Bk;Mp;Gq;Nz;Tc;cn:;Fq;Ax;Ae;Ad;co:;Ac;Gn

TEXT ·Fn142(SB), $88-20
Dh;Dg;Dk;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;An;Eb;Aa;a0:;Hg;Arv;MOVW	$5, (DI)(R8*1);AxX;So;Cy;Bj;Bs;Bz;Fb;JLS	bm;By;Ct;Aiq;Er;Iv;Co;Adt;Af3;Ar;Ai;Af;Ap;Ag;Aa;As;An;Ah3;MOVQ	DI, 64(SP);Il;Dz;AgK;Yk;BgR;Ac4;JHI	a5;Fw;a1:;An;a2:;Bib;Ob;JGE	a3;Aey;Bq;Ab;Al;Aj;Ak;An;Aep;Hc;Qs;Aa;a3:;Qj;Fk;At;Fv;Ej;Fp;Fa;JLS	bk;Fo;Aq;Aei;Ib;Iv;Gc;JNE	bj;Ar;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;AgK;Lb;An;Fw;a4:;BgR;CMPL	R10, $10;Abv;An;a5:;Apb;CMPL	R8, $46;Uu;Pi;Jn;At;Ka;Cs;Da;Co;JLS	bi;Cz;Aq;BmY;Ny;Iv;Ks;Ag4;Ar;Ai;Af;Ap;Ag;Aa;As;Hc;Aj3;AgE;JLS	a6;AgF;Avh;Rs;Iq;a6:;Lu;Bef;Xn;Beb;Av1;MOVQ	·_consts(SB), R11;ADDL	R11, R9;Ays;Bd0;ORL	R9, R10;LEAL	(R11)(R10*1), R9;Bq0;Lu;ANDL	$7, R9;Ml;Gf;Al4;AcY;Df;a7:;Bd;Bu;Yv;Awp;Abx;CMPL	CX, $95;AbC;LEAL	-48(CX), R8;AeS;JLS	bc;Vf;MOVQ	BX, R9;An;If;a8:;Ai;Og;a9:;Ai;Og;aa:;AmN;Jn;At;Ka;Cs;Da;Co;JLS	ba;Cz;Aq;BmY;Ny;Hl;Ks;Rp;AoT;Bx;Af;Bm;Ag;Aa;Db;Agi;Anw;Mm;ORL	$32, DI;Dz;CMPL	DI, $101;Lm;Lq;AmY;Cc;Ka;Cs;Da;Pt;JLS	b8;Cz;Ca;BmK;BcN;Bf;Dp;Adp;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;Af4;ADDL	$-43, R8;Wl;AmD;Rl;ab:;Ih;Di;At;Ka;Cs;Da;Co;JLS	b6;Cz;Aq;Sj;Ny;Bf;Dp;Yx;Ar;An;Ai;Af;Ap;Ag;Aa;As;Dz;Hc;Il;Kv;ac:;Ad4;ad:;AgK;Un;Ai1;AeS;JHI	af;ae:;Ih;Di;At;Ka;Cs;Da;Co;JLS	b4;Cz;Aq;Sj;Ny;Bf;Dp;Rn;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;AgK;JEQ	ay;Ai1;AeS;AjF;Rh;af:;Cs;Cl;Sh;Bn;ag:;Acg;CMPL	DI, $46;Rd;Bl;Sh;Bn;ah:;Lv;ADDL	$-102, R8;Re;LEAL	-103(DI), R10;Ow;JHI	ai;Bi;Dn;Og;ai:;Ul;Re;CMPL	DI, $117;Re;Bi;Dn;Og;aj:;Lq;AmY;Cc;Ka;Cs;Da;Pt;JLS	at;Cz;Ca;BmK;BcN;Bf;Dp;Wt;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Ai1;Bd;AeS;JLS	am;Bi;ak:;Li;Hz;Sh;Bn;al:;Dn;am:;Be;Az;JGE	an;Aey;Ab;Al;Aj;Ak;Aep;Hc;Ba;Aa;an:;Ih;Di;At;Ew;Cs;Da;Co;JLS	ar;Cz;Aq;Sj;Ny;Bf;Dp;Th;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Ai1;Dz;Ye;JCS	al;Az4;Hu;At;Bia;Ez;Ep;Es;Ae2;Eo;Aq;Zo;Km;Fh;Jz;Uv;Bx;An;Af;Bm;Ag;Aa;Bd;Bi;Og;ao:;Ef;Ae;Ad;ap:;Ac;aq:;Bt;Ae;Ad;ar:;Ac;as:;Bt;Ae;Ad;at:;Ac;au:;AdV;Di;At;Ew;Cs;Da;Co;AjE;Cz;Aq;Sj;Ny;Fh;Dp;Ol;Bx;An;Af;Bm;Ag;Aa;Db;Dz;Agi;AdN;Jp;av:;Bt;Ae;Ad;aw:;Ac;ax:;Dn;ay:;Be;Az;JGE	az;Aey;Ab;Al;Aj;Ak;Aep;Hc;Ba;Aa;az:;Ih;Di;At;Ew;Cs;Da;Co;AjG;Cz;Aq;Sj;Ny;Bf;Dp;Wv;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;AgK;Ado;Dn;Ig;b0:;Ai1;Ye;JCS	ax;Dn;Rh;b1:;Bt;Ae;Ad;b2:;Ac;b3:;Bt;Ae;Ad;b4:;Ac;b5:;Bt;Ae;Ad;b6:;Ac;b7:;Bt;Ae;Ad;b8:;Ac;b9:;Fq;Ax;Ae;Ad;ba:;Ac;bb:;Dn;bc:;Be;Az;JGE	bd;Aey;Ab;Al;Aj;Ak;Aep;Hc;Ba;Aa;bd:;Ih;Di;At;Ew;Cs;Da;Co;AjI;Cz;Aq;Sj;Ny;Bf;Dp;Adr;Ar;An;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;AgK;Aax;Dn;Aas;be:;Ai1;Ye;JCS	bb;An;Vf;If;bf:;Bt;Ae;Ad;bg:;Ac;bh:;Fq;Ax;Ae;Ad;bi:;Ac;bj:;Bt;Ax;Ae;Ad;bk:;Ac;bl:;Dr;Ax;Ae;Ad;bm:;Ac;Gn

TEXT ·Fn167(SB), $128-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ad1;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Vk;Afh;Jy;Hx;Acq;Ahs;Cu;Rb;a1:;Ahc;Afh;Jy;La;Acq;Ahs;Cu;Wq;a2:;ADDL	$2, DI;Bik;AgH;Wp;AbM;Agy;Cc;Bj;Bs;Bz;Ec;JLS	bs;By;Ca;Aba;Ju;Hl;Co;Ag5;Bay;Ar;Br;Ch;Ap;Ci;Aa;Db;Aw;Zj;Zu;AdH;En;Ck;Pc;De;Hn;a3:;Pz;Bg;Hy;Cj;Ab;Ah;Am;Hv;Bo;Ay;MOVQ	32(DX), CX;Lx;Bb;Aqn;Nn;Au;Aw;Aee;Ot;a4:;Cv;Yr;ArA;Bk4;Oi;a5:;Ai;Of;a6:;Bdl;Ne;AuO;AyZ;Cu;Rk;De;Dj;a7:;Pf;Bg;Hy;Hq;Ab;Ah;Am;Hv;Bo;Ay;Alp;Ly;Bb;Ic;Gi;Au;Ao;Zp;Pk;Jm;a8:;Cv;Mv;AaA;AfX;Rh;a9:;Bdl;Ne;AuO;AyZ;Cu;Uu;De;Rf;aa:;Pf;Bg;Hy;Hq;Ab;Ah;Am;Hv;Bo;Ay;Alp;Ly;Bb;Ic;Gi;Au;Ao;Zp;Pk;Jm;ab:;Cv;Ym;AaA;AfX;Kw;ac:;Pf;Bg;Br;Ab;Ah;Av7;Bo;Bb;Un;Ay;Cd;AcF;Bjw;Bci;Gm;Aby;Ah1;LEAL	-8(BX), R8;Cm;Auj;Aa9;Tl;Zz;Bib;AuU;Aqy;Vw;Kp;Abm;Vv;ArI;Au;Ab;Ah;Am;Bh;Hm;Ay;Cd;Bci;Tt;AcF;ad:;Ao;Gw;MOVW	$0, (SI)(CX*1);AoA;Hw;ae:;Bl;Cx;Bn;af:;Au;Bi;Abi;ag:;Bs;Hz;Cx;Bn;ah:;Ao;Zp;Ho;Bw;Mq;AlE;ai:;ArL;Az;JGE	aj;AlH;Ab;Al;Aj;Ak;Ao;Jm;Aiv;Zp;Ho;Ba;Aa;aj:;Bqp;At;Jj;Ej;Fp;Fa;Adi;Fo;Aq;BmL;Ib;Bf;Iy;Pe;Ar;Br;Bi;Ch;Ap;Ci;Aa;As;Jm;Om;En;Cf;Td;Ai;Rg;ak:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Jm;al:;Cf;Pw;Ao;Mq;Gd;am:;Fq;Ae;Ad;an:;Ac;ao:;Pf;Bg;Br;Ab;Ah;Av7;Bo;Bc;Aix;Bb;Tg;Av;Ai;Nz;Of;ap:;Atc;Bv;AcF;Asp;Ak5;Dv;Hk;Nv;ArX;Av;Ga;Ab;Ah;Am;Bh;Av6;Fe;Ay;Cd;Lx;Bb;Aap;Bl;Pb;aq:;Mh;Gm;Up;Axt;Ce;Bb5;Aa9;Tl;Zz;Fv;AuU;Aqy;Vw;Kp;Abm;Vv;ArI;Au;Ab;Ah;Am;Bh;Hm;Aa;As;En;Ea;ar:;Kk;AeE;MOVW	$1, (SI)(R9*1);Zp;MOVL	$0, (SI)(R9*1);Cl;as:;Atb;AfL;Axt;Ce;Bb5;Aa9;Tl;Zz;Fv;AuU;Aqy;Vw;Kp;Abm;Vv;ArI;Au;Ab;Ah;Am;Bh;Hm;Ay;Ly;Gl;Aon;Cx;Bn;at:;Ao;Zp;Ho;Bw;Mq;AlE;au:;ArL;Az;JGE	av;AlH;Ab;Al;Aj;Ak;Ao;Jm;Aiv;Zp;Ho;Ba;Aa;av:;Bqp;At;Jj;Ej;Fp;Fa;JLS	az;Fo;Aq;BmL;Ib;Bf;Iy;Yw;Ar;Br;Bi;Ch;Ap;Ci;Aa;As;Jm;Om;En;Cf;Ti;Ai;Mx;aw:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Jm;ax:;Cf;Nm;Ao;Mq;Mw;ay:;Fq;Ae;Ad;az:;Ac;b0:;LEAQ	-1(R8), CX;Jv;Ab;Ah;Av7;Bo;Bc;Aix;Bb;Wv;Av;Ai;Nz;Of;b1:;MOVL	AX, 80(SP);Bv;Ed;Cm;Bjw;Gm;Oe;Dv;Hk;ArX;Nd;Av;Df;Ab;Ah;Am;Bh;Av6;Fe;Ay;Ly;Bb;Ag1;Au;Ai;Of;b2:;Alo;MOVL	80(SP), AX;Lz;Bw;Cn;b3:;Aw;LEAL	24(BX), DI;Hu;At;LEAQ	-1(DX), R8;AcL;Alw;Fa;JLS	bj;Alt;Aq;Vz;Ib;Yc;Co;AbJ;Bk4;Ar;Av;Ch;Ap;Ci;Bc;Ff;Bb;Ro;Lw;LEAL	8(DX), SI;MOVL	SI, 84(SP);AbE;b4:;Xy;b5:;Acj;Arp;Cm;MOVQ	(DX)(R8*1), DI;Aps;Av;Lz;Qc;AlZ;Cb;Bg;Aqx;Alb;Kp;Abm;Vv;ArH;In;Ab;Ah;Am;Bh;Hm;Ay;Ly;Gl;Bl;Cx;Bn;b6:;Lw;Ax;Tw;b7:;Be;Az;JGE	b8;Av;Ab;Al;Aj;Ak;Bc;Lw;Ba;b8:;Gy;Zv;Av;Sd;Ab;Ah;Av7;Bo;Bc;Aix;Bb;Rp;Bv;AaW;Hu;At;LEAQ	-1(DX), R8;AcL;Alw;Fa;JLS	bh;Alt;Aq;MOVQ	(R8)(SI*1), AX;Ib;Bf;Gx;AbI;Ar;Av;Aw;Ai;Ch;Ap;Ci;Aa;As;Hf;Hi;b9:;BkA;Dv;Hk;Nv;ArX;Av;Tv;Ab;Ah;Am;Bh;Av6;Fe;Ay;Cd;Lx;Bb;AgS;Bab;Axt;Ce;Bb5;Aa9;Tl;Zz;Fv;AuU;Aqy;Vw;Kp;Abm;Vv;ArI;Au;Ab;Ah;Am;Bh;Hm;Aa;As;Hf;ba:;Tx;Di;At;Gp;Ez;Ep;Es;JLS	bf;Eo;Aq;Aiq;Km;Fy;Kt;Aax;Bx;Aw;Ch;Bm;Ci;Bc;Pn;Bb;AbA;Xy;Ax;Wm;bb:;MOVL	80(SP), BX;Axt;Ce;Bb5;Aa9;Tl;Zz;Fv;AuU;Aqy;Vw;Kp;Abm;Vv;ArI;Au;Ab;Ah;Am;Bh;Hm;Bab;LEAL	-8(BX), DX;Eg;Aa;ADDQ	32(AX), DX;Vy;Ip;Aa9;Ge;SHLL	CX, DX;SUBL	DX, BX;At6;Cn;Al5;Vw;Am0;Ab;Ah;Am;Bh;Hm;Aa;Cp;AkE;ADDQ	SI, DX;MOVLQSX	(DX), DX;Ip;Bz;CMPQ	SI, DX;AjH;By;SHLQ	$4, DX;Bb1;Btd;Fh;CMPQ	DI, BX;Ag3;Bx;Aw;Ch;Bm;Ci;Ao;Gw;Ay;ADDQ	32(DX), CX;Bci;MOVW	$2, (CX);Hw;bc:;Agp;Ae;Ad;bd:;Ac;be:;Dr;Ae;Ad;bf:;Ac;bg:;Ae;Ad;bh:;Ac;bi:;Dr;Ax;Ae;Ad;bj:;Ac;bk:;Aw;AfQ;Cq;Ot;bl:;Fv;Ob;JGE	bm;AuL;Bq;Ab;Al;Aj;Ak;Auk;Aw;Ot;AfQ;Qs;Aa;bm:;LEAQ	(CX)(DI*1), R9;Ha;Fv;Ej;Fp;Yg;JLS	bq;Fo;Hd;BmK;Alx;Aez;Um;Afa;Ar;Bi;Ch;Ap;Ci;Aa;As;Wa;Om;En;Cf;AbK;Ai;Ae4;bn:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Wa;bo:;Cf;Ads;Aw;Jq;bp:;Bt;Bq;Ae;Ad;bq:;Ac;br:;Dr;Ax;Ae;Ad;bs:;Ac;Gn

TEXT ·Fn197(SB), $128-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Ah7;Ad1;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;AkB;Axo;LEAL	-9(CX), R10;BbI;Bnt;Aed;CMPQ	R10, $17;JHI	an;LEAQ ·Fn197_jt108(SB), CX;JMP (CX)(R10*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C262EFB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83D9D104;JMP a1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C34B692;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83CB496D;JMP a2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C401A6E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83BFE591;JMP a3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6CBB8ACE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93447531;JMP a4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6CC6E2C5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93391D3A;JMP a5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6CA19376;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x935E6C89;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x71F9B9D4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8E06462B;JMP a7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72082488;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8DF7DB77;JMP a8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x71FFB686;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8E004979;JMP a9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8A848DD5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x757B722A;JMP aa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8A8FEFFE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x75701001;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8A8DBBDA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x75724425;JMP ac;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8FC8D30A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x70372CF5;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8FBD6196;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x70429E69;JMP ae;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8FB20D05;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x704DF2FA;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x817399B6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E8C6649;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x816529E9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E9AD616;JMP ah;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFA208811;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x05DF77EE;JMP am;a1:;Cj;Ru;Aaz;Aa1;Ga;Ank;Fz;MOVL	CX, (R11)(BX*1);Fc;a2:;Cj;Ru;Aaz;Aa1;Ga;Amf;Apq;Fz;Sk;Fc;a3:;Cj;Ru;Aaz;Aa1;Ga;Ank;Fz;Sk;Fc;a4:;Cj;Ru;AvD;Vu;Av0;Amc;Bby;AvZ;Auc;Fz;Sk;Fc;a5:;Cj;Ru;Aaz;Aa1;Ga;Amf;Apq;Fz;Sk;Fc;a6:;Cj;Ru;Aaz;Aa1;Ga;Ank;Fz;Sk;Fc;a7:;Cj;Ru;Aaz;Aa1;Ga;Amf;MOVWQSX	(CX), CX;Fz;Sk;Fc;a8:;Cj;Ru;Aaz;Aa1;Ga;MOVWLZX	(R11)(CX*1), CX;Fz;Sk;Fc;a9:;Cj;Ru;Aaz;Aa1;Ga;Amf;MOVBQSX	(CX), CX;Fz;Sk;Fc;aa:;Cj;Ru;Aaz;Aa1;Ga;MOVBLZX	(R11)(CX*1), CX;Fz;Sk;Fc;ab:;Cj;Ru;AvD;Vu;Av0;Amc;Bby;AvZ;Auc;Fz;Sk;Fc;ac:;Cj;Ru;Aaz;Aa1;Ga;Ank;Fz;Sk;Fc;ad:;Cj;Ru;AvD;Vu;Av0;Amc;Bby;AvZ;Auc;Fz;Sk;Fc;ae:;Cj;Ru;AvD;Vu;Av0;Amc;Bby;AvZ;Auc;Fz;Sk;Fc;af:;Cj;Ru;Aaz;Aa1;Ga;Amf;Apq;Fz;Sk;Fc;ag:;Cj;Ru;Aaz;Aa1;Ga;Ank;Fz;Sk;Fc;ah:;AfT;MOVL	(R11)(R10*1), R12;ADDL	$7, R12;Vn;ANDL	$-8, R12;ADDL	$8, R12;MOVL	R12, (R11)(R10*1);ANDL	$-8, R13;MOVSD	(R11)(R13*1), X0;AfJ;LEAL	-16(R10), R12;MOVL	R12, 64(AX);MOVQ	X0, CX;Ya;BTRQ	$63, R13;MOVQ	$-4503599627370496, R15;ADDQ	R13, R15;Aij;MOVQ	$9214364837600034815, R12;CMPQ	R12, R15;JCC	ak;MOVQ	$9218868437227405312, R12;Axd;AjB;Bei;Ws;Ix;Iw;Rg;ai:;Aeb;Bbv;Aib;AuL;Dv;LEAL	-8(R10), R8;Bl2;Sg;Bdg;Bg;BSRQ	R13, DX;MOVQ	$-1, R8;CMOVQEQ	R8, DX;ADDQ	$-63, DX;AiQ;Bn7;ADDL	$49, DX;In;Bda;Ht;Se;Ab;Ah;Au8;Au9;At5;AqQ;Ay;MOVQ	32(DX), R11;Le;MOVQ	(R8)(R11*1), R8;Aer;ADDL	$117, R9;ANDL	$127, R9;ADDL	$-15361, R9;Oa;BTCQ	$48, R8;Ce;SHLQ	$48, R9;MOVQ	168(DX), R10;MOVQ	104(SP), R12;MOVQ	(R12)(R11*1), R12;ORQ	R9, R8;Au;Auk;An;Iz;Mq;AiJ;Tx;Ql;Rg;aj:;Bdc;SHRQ	$4, SI;MOVQ	$9223090561878065152, DI;ORQ	DI, SI;SHLQ	$60, R13;MOVQ	R13, R12;Rg;ak:;MOVQ	R13, R12;SHRQ	$4, R13;MOVQ	$4323455642275676160, DI;LEAQ	(DI)(R13*1), SI;SHLQ	$60, R12;al:;LEAL	-8(R8), DI;MOVQ	$-9223372036854775808, R13;ANDQ	CX, R13;ORQ	SI, R13;Ahe;Af6;MOVQ	R12, (R11)(SI*1);MOVQ	R13, (R11)(DI*1);Aa3;MOVQ	(R11)(DI*1), DI;MOVQ	DI, (R11)(CX*1);MOVQ	(R11)(SI*1), CX;Fz;Sk;Fc;am:;Cj;Ru;ADDL	$15, SI;Vu;ANDL	$-16, SI;LEAL	16(SI), R9;MOVL	R9, (R11)(CX*1);ANDL	$-16, DI;Auc;Ah3;MOVQ	CX, (R11)(DI*1);LEAL	8(SI), CX;MOVQ	(CX)(R11*1), CX;AvE;Sk;an:;Vp;Bg;Bn

TEXT ·Fn210(SB), $112-28
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Apo;Ea;Aa;a0:;Kl;AfJ;LEAL	-144(R10), R11;Ad5;LEAL	-8(R10), R12;AyH;LEAL	-16(R10), R13;Bmr;AkH;ORL	SI, CX;Cf;Lj;Aib;AkS;AoZ;AtJ;Ds;SETNE	CL;AbV;Dd;AlV;Rs;Fi;Fi;Aie;Fi;Act;Fi;Ad6;Cg;a1:;Aa3;Bg;Bn;a2:;Aa;An;MOVL	l1+12(FP), R15;Ak5;Act;Acx;Fd;Aox;Vq;Gz;Nx;Vj;a3:;Ad7;Dv;Jd;JGE	a4;Ap1;Apb;Ah5;Gj;Ab;Al;Aj;Ak;Xi;An;Bk;Vf;Aer;Ql;Mi;Vj;Aox;Ea;a4:;MOVL	64(SP), R15;LEAL	(R15)(R15*2), AX;Aou;Abo;Bpz;Dd;Wq;Gh;JCC	a5;Et;MOVQ	(R9)(R15*1), R15;LEAL	-28(R10), CX;MOVQ	R15, (R9)(CX*1);Bpz;Bhn;Et;AdM;BgM;Bsv;Iq;a5:;LEAL	-24(R10), AX;MOVL	$-1, (R9)(AX*1);BgM;MOVQ	$-1, (R9)(AX*1);MOVL	$-1, R15;Iq;a6:;LEAL	(BX)(AX*8), CX;ArB;Dx;Bb0;LEAL	-28(R10), R15;BnW;LEAL	(BX)(AX*8), AX;LEAL	20(AX), AX;He;MOVL	(R9)(AX*1), R15;BgM;Bsv;a7:;Ao2;Oo;LEAL	(R13)(R13*2), CX;AgA;LEAL	(DI)(CX*8), BX;Dc;Yv;Aag;JCC	a8;AoG;BmQ;LEAL	-44(R10), BX;MOVQ	R8, (R9)(BX*1);LEAL	(DI)(CX*8), R8;Bho;Cm;To;BgQ;BlU;If;a8:;LEAL	-40(R10), CX;MOVL	$-1, (R9)(CX*1);BgQ;MOVQ	$-1, (R9)(CX*1);MOVL	$-1, R8;If;a9:;LEAL	(DI)(CX*8), BX;LEAL	8(BX), BX;Fz;MOVQ	(R9)(BX*1), BX;LEAL	-44(R10), R8;MOVQ	BX, (R9)(R8*1);LEAL	(DI)(CX*8), CX;LEAL	20(CX), CX;Dx;MOVL	(R9)(CX*1), R8;BgQ;BlU;aa:;Bmg;AwY;AjA;AkR;Ga;AaV;Lf;Nb;XORL	R11, SI;AwY;Ajp;Jx;JCC	ab;Ay8;LEAL	-56(R10), R8;Ak4;BmN;LEAL	-64(R10), R8;Ap3;Axr;Aeh;LEAL	-80(R10), R8;Ap3;Axp;Lo;LEAL	-72(R10), R8;Ak4;Dv;Aa;Bg;LEAL	-64(R10), CX;LEAL	-80(R10), DI;Aeg;Ab;Ah;Am;Bh;Be6;Aa;Kl;Jt;Aov;As1;Az5;Bk;Ql;Nb;Vj;Oo;ab:;Axp;Lo;Bmb;Axr;Aeh;MOVQ	SI, (R9)(AX*1);XORL	$1, R11;Bp0;AfN;XORL	$1, R8;Of;ac:;Jx;JCC	ad;Ay8;LEAL	-88(R10), R8;Ak4;BmN;LEAL	-96(R10), R8;Ap3;Axr;Aeh;LEAL	-112(R10), R8;Ap3;Axp;Lo;LEAL	-104(R10), R8;Ak4;Dv;Aa;Bg;LEAL	-96(R10), CX;LEAL	-112(R10), DI;Aeg;Ab;Ah;Am;Bh;Be6;Aa;Kl;Jt;Aov;Az5;Bk;Ql;Nb;Vj;Oo;ad:;Axp;Lo;Bmb;Axr;Aeh;MOVQ	SI, (R9)(AX*1);Bp0;AfN;XORL	$1, R8;Aoq;Jp;ae:;AwP;Rc;Ay8;LEAL	-120(R10), R8;Ak4;BmN;LEAL	-128(R10), R8;Ap3;LEAL	-32(R10), SI;Aeh;Vi;Mm;Ap3;LEAL	-24(R10), SI;Lo;LEAL	-136(R10), R8;Ak4;Dv;Aa;Bg;LEAL	-128(R10), CX;Aeg;Ab;Ah;Am;Bh;Be6;Aa;Kl;Jt;Aov;Az2;Bk;Ql;Vj;Oo;af:;LEAL	-24(R10), R8;To;Bbj;LEAL	-32(R10), R8;BmQ;MOVQ	R8, (R9)(AX*1);Nb;XORL	$1, R11;Ga;Ao6;AfN;ag:;Aoq;ADDL	CX, R13;ah:;MOVL	l3+20(FP), R15;BfY;SETHI	CL;AbV;At3;BfN;Aqm;Xb;JLS	ai;Aa;An;MOVL	l1+12(FP), R15;Ak5;Act;Acx;Fd;Aox;Vq;Gz;Nx;Vj;Cg;ai:;BfY;JHI	a2;Aa;Oz

TEXT ·Fn228(SB), $120-16
Dh;Dg;Dk;Ee;En;Ob;Dw;Bq;Ab;Al;Aj;Ak;Ao;An;Qs;Aa;a0:;Kl;Az7;Atp;LEAL	-16(DI), R10;Aa3;LEAL	116(BX), R10;Aib;Bi7;Dc;Aao;AoF;Ano;CMPL	R12, $10;Abw;LEAL	32(BX), R13;Aj9;CMPL	R12, $65279;Hx;Fr;Yk;a1:;LEAL	128(BX), R12;Ahk;St;La;LEAL	124(BX), R12;INCL	(R9)(R12*1);a2:;LEAL	40(BX), R12;ADDL	R11, (R9)(R12*1);Hn;a3:;LEAL	128(BX), R12;MOVB	$1, (R9)(R12*1);LEAL	40(BX), R12;AyH;LEAL	124(BX), R12;AyH;Bhw;INCL	(R9)(R12*1);Bhv;BrD;a4:;AvK;Bhv;MOVL	R11, (R9)(R12*1);Pa;a5:;Bhv;MOVL	(R9)(R12*1), R11;a6:;Bdl;Bhw;AtE;LEAL	32(BX), R13;Ba8;LEAL	68(BX), R15;LEAL	104(BX), DX;Blc;MOVL	(DX)(R9*1), SI;LEAL	(SI)(SI*2), DI;AeC;ADDL	(R9)(R15*1), DI;LEAL	100(BX), R15;MOVL	R15, 76(SP);Eh;Bof;AfZ;MOVQ	R10, 88(SP);Dj;a7:;LEAL	40(DI), AX;He;Bre;ADDL	$24, DI;AoJ;MOVQ	(AX)(R9*1), AX;MOVQ	AX, (R9)(R12*1);Blk;Aa;a8:;Ad6;Fv;Ob;JGE	a9;Aio;Bk2;Bq;Ab;Al;Aj;Ak;Ao;AhX;An;AfI;AhU;Zp;BnQ;Sb;BcQ;As5;As7;Qs;a9:;LEAL	20(DI), AX;He;BiR;Aq3;Ajn;LEAL	16(DI), R11;Eu;MOVL	(R11)(R9*1), R11;Aq3;Rl;Sb;aa:;MOVL	(R15)(R9*1), AX;CMPL	SI, AX;JCC	ab;Yj;MOVL	SI, (R9)(DX*1);ab:;CMPL	SI, AX;JCS	a7;Ht;Kv;ac:;Sb;ad:;Cf;Un;LEAL	40(BX), R10;Bi6;LEAL	52(BX), R12;Blf;AfZ;MOVQ	(R10)(R9*1), R10;LEAL	44(BX), R12;MOVQ	R10, (R9)(R12*1);ae:;Ck;Pd;LEAL	72(BX), AX;MOVL	$0, (R9)(AX*1);LEAL	108(BX), AX;MOVQ	$0, (R9)(AX*1);MOVL	84(SP), AX;MOVL	$1, (R9)(AX*1);Atf;MOVL	$0, (R9)(AX*1);Bc;Kw;af:;LEAL	108(BX), R10;MOVL	(R10)(R9*1), R12;Amy;JCS	ag;LEAL	112(BX), R13;Bjf;BeI;Amy;JCC	ag;MOVQ	R8, R12;Wd;Jp;ag:;Blk;LEAL	80(BX), R10;ADDQ	R9, R10;Apr;LEAL	76(BX), R12;Az3;Ek;BsU;AfM;LEAL	-8(DI), R15;Fv;Ano;BtB;Aa;Ej;Fp;CMPQ	R8, R10;AjC;Fo;Aqs;MOVQ	(R8)(R10*1), R9;Btm;MOVQ	Ty4(SB), R10;CMPQ	R9, R10;Rm;MOVQ	(R8), R9;Ben;LEAL	112(BX), SI;Acv;Js;Mp;Af;CALL	R9;Ag;Wd;MOVQ	32(R8), R9;An;LEAL	72(BX), R10;LEAL	112(BX), R11;MOVQ	168(R8), R12;Br4;AdL;Dc;Pw;AyG;LEAL	100(BX), CX;MOVL	(CX)(R9*1), CX;AhX;MOVL	CX, (R9)(DX*1);ah:;LEAQ	-1(R12), CX;MOVQ	CX, 168(R8);Ef;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn229(SB);Bc;Auo;ai:;Baa;MOVL	AX, 64(CX);AcL;Bn;aj:;Dr;Ma;Ae;Ad;ak:;Ac;Gn

TEXT ·Fn235(SB), $224-24
Dh;Dg;Dk;Ee;Fl;Zn;Cp;LEAL	16(CX), R8;AaD;AdK;Dz;Aag;JCS	a2;MOVQ	AX, m+0(FP);Ad1;Bmk;Dd;JEQ	a0;MOVL	$48, R10;Oz;a0:;MOVL	$52, R10;a1:;Bat;Bn6;BaI;LEAL	20(BX), R11;MOVL	R11, 188(SP);AmQ;MOVL	R12, 184(SP);AxD;MOVL	R13, 180(SP);LEAL	8(BX), R15;MOVL	R15, 176(SP);Aru;Atv;Zj;MOVQ	SI, 200(SP);LEAL	20(CX), BX;Hz;AbN;AeF;AbY;Aj5;Asf;AdJ;AaE;Rt;Aj1;MOVL	BX, 48(SP);BiP;Afk;AyR;Bal;MOVL	l2+16(FP), AX;Bak;AnO;Hn;a2:;Ahe;Aua;AjU;Aua;Qn;Aua;Cs;Bn;a3:;As0;Ad8;MOVL	SI, 128(SP);AnU;AhG;AtY;BjL;AkG;Zk;Acs;Ah2;Wc;a4:;BbC;Aib;Bbe;Bba;Ao0;Blm;Ka;Bpo;Ajy;Atj;Atp;BkA;Af3;Aa;Dn;Ab;Al;Aj;Ak;Lr;Bco;As0;AfM;Ih;Ql;Asr;Nu;Bkp;Bko;MOVQ	AX, R9;MOVL	76(SP), AX;a5:;LEAL	36(R8), SI;Zd;Dd;Sy;LEAL	66(R8), R10;BdH;Cu;Sw;LEAL	8(BX), R15;AdJ;LEAL	84(R15), R13;ADDL	$36, R15;Avb;IMULL	R10, R15;LEAL	(R15)(R15*1), R10;ADDL	(DX)(R13*1), R10;Iq;a6:;Ii;a7:;Bmc;BaK;AlX;SUBL	SI, R8;MOVL	R8, 168(SP);AdA;Bme;Gr;Mr;Iw;Jh;a8:;As0;AaP;Asr;Aim;Vl;AhC;Wc;a9:;Ka;Bpo;AgU;Bax;Baj;MOVL	CX, 112(SP);AtE;MOVL	R13, 44(SP);AtK;Aa;Dn;Ab;Al;Aj;Ak;MOVL	112(SP), CX;Bco;Ab6;Aki;AaP;AhC;AhQ;MOVL	44(SP), R13;Sa;MOVQ	AX, R9;Asv;aa:;MOVQ	R9, 192(SP);LEAL	(R8)(R15*8), R11;AtA;Lf;Aj1;Bar;AqK;Gm;Kc;Sb;LEAL	44(R11), R9;BdE;SHRL	$2, R9;Amj;Gd;ab:;Sb;Bec;AgA;AkU;Sb;ac:;Bp;Aby;Id;Of;ad:;Cu;Un;LEAL	(R10)(R13*2), R9;Ce;BdK;Hw;ae:;Id;af:;AgO;ag:;MOVL	R13, 156(SP);Ds;Re;Gm;Pw;LEAL	12(R11), R10;LEAL	8(R11), R13;LEAL	4(R11), SI;AaE;Asf;Zd;Kw;ah:;Bqg;LEAL	5(R10), R10;Dt;Bin;LEAL	(R8)(R15*8), R13;LEAL	4(R13), R13;Ek;LEAL	(R8)(R15*8), SI;LEAL	6(SI), SI;Eq;Ayo;Biv;ANDL	$15, R10;MOVL	AX, 132(SP);Ao2;Vm;Xl;MOVL	132(SP), AX;ai:;ADDL	SI, AX;ADDL	R13, DI;Fr;AyM;CMOVLNE	SI, CX;AvI;Gm;Ab6;AhC;AnX;Og;aj:;Gm;ak:;AoI;MOVL	CX, 148(SP);Pe;MOVL	AX, 144(SP);Bhq;AaE;LEAL	24(R11), R8;LEAL	16(R11), R13;Asf;Arm;BeC;LEAL	(R10)(DI*1), AX;Cu;AjY;Bfn;ADDL	(DX)(R8*1), CX;At4;Bu;Te;Oq;AfZ;MOVL	144(SP), AX;AnX;Mw;al:;BhJ;BdG;Abo;Apk;Oq;AfZ;MOVL	144(SP), AX;Ab6;AnX;Fc;am:;Bqg;BhV;Dt;Bin;Arm;AvI;ADDL	AX, R10;At4;Bu;Mv;SHRL	$1, R11;AgA;an:;Aqk;Dc;Ol;Gm;Mx;ao:;AtV;ADDL	$-65534, R9;Tg;Gm;Lc;Mx;ap:;Jy;Th;Lc;Ri;aq:;Lc;Bp;AbH;Gm;Ok;BhJ;BdG;Jx;JCC	ay;SHRL	$1, SI;Abo;Pb;ar:;BTL	$1, R11;JCC	az;Bpa;AgA;Acu;Sb;as:;Dd;Nm;Gm;Ab6;Mx;at:;Ab6;Ri;au:;Rt;ADDL	$72, SI;LEAL	(R9)(R9*2), R8;ADDL	(DX)(SI*1), R8;LEAL	1(R8), SI;Biv;Jx;JCC	aw;Ab6;At4;av:;BjA;CMPL	R12, BX;Pu;Bg7;Kz;aw:;Gm;Ab6;At4;ax:;Tj;Sb;ay:;LEAL	36(R11), SI;Rt;Dd;Ado;Ab6;az:;Bl;Rj;b0:;BjC;SUBL	R12, SI;Afs;ADDL	R11, R8;Cm;AdK;Ard;JHI	b3;Ab6;Aa7;At4;b1:;LEAL	(R12)(AX*1), R9;BjA;b2:;Akg;BfX;Ll;Us;b3:;Gm;Abw;AbE;b4:;Aa;An;Fw;b5:;AzF;MOVL	152(SP), BX;Xm;AsL;MOVL	148(SP), BX;Xm;AzG;MOVL	R9, (DX)(CX*1);BjV;MOVL	160(SP), BX;Xm;Akp;As0;Xm;ApB;MOVL	AX, (DX)(CX*1);MOVQ	192(SP), AX;Bc;BcR;Bn;b6:;Akp;Ke;Ak3;BjV;Aoz;Ak3;AzG;AkE;Ak3;AsL;As9;Ak3;AzF;Tw;Ak3;ApB;Acj;Ak3;Aa;An;Wc;Fw;b7:;Aa;An;Wc;Fw

TEXT ·Fn236(SB), $464-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As6;LEAL	-96(SI), R8;Kl;Vp;Ck;Lj;LEAL	16(CX), R10;Bi7;AdL;Ac1;Abv;Bbz;AtP;MOVL	R10, 428(SP);LEAL	-4(SI), R12;MOVL	R12, 424(SP);LEAL	-8(SI), R13;MOVL	R13, 420(SP);LEAL	-12(SI), R15;MOVL	R15, 416(SP);LEAL	-16(SI), R10;MOVL	R10, 412(SP);LEAL	-20(SI), R8;MOVL	R8, 408(SP);ADDL	$-24, SI;MOVL	SI, 404(SP);Ano;Bjf;Bjh;Bi6;MOVL	(R8)(R9*1), R8;AnE;Hn;a1:;AjU;Vx;Ahe;Vx;Qn;Vx;a2:;Apj;Bg;Bn;a3:;Aa;Ao;An;Bk;AcH;ApO;Apk;AfE;Aa5;MOVL	396(SP), R13;Aij;Kf;MOVL	400(SP), R12;a4:;MOVL	SI, 192(SP);MOVL	R8, 196(SP);Atw;MOVL	R15, 204(SP);MOVL	R13, 208(SP);MOVL	R12, 212(SP);Ad6;Bop;Dv;Jd;Ajy;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;AfE;ApO;Kf;Sb;MOVL	212(SP), R12;MOVL	208(SP), R13;MOVL	204(SP), R15;Ea;Aa;a5:;LEAL	36(R11), SI;Lo;Dd;AeZ;LEAL	48(R11), R8;To;Bu;AbA;LEAL	20(CX), R8;To;MOVL	R8, 400(SP);Ai2;To;LEAL	32(R8), R10;Afo;Cu;Pu;LEAL	64(R8), R10;Afo;LEAL	66(R11), R12;BoY;LEAL	(R10)(R12*4), R13;LEAL	2(R13), R13;Ek;BdM;LEAL	(R10)(R12*4), R10;Fr;Pu;MOVL	SI, 316(SP);Apb;MOVL	R13, 396(SP);MOVL	R12, 392(SP);LEAL	68(R8), R15;AdM;Dt;BdL;LEAL	(R15)(R10*4), R10;MOVL	R10, 188(SP);Af0;SHLL	$2, R13;Iq;a6:;AvA;Ao;a7:;MOVL	R13, 312(SP);MOVL	R10, 328(SP);Dv;Jd;JGE	a8;Gj;Ab;Al;Aj;Ak;An;MOVL	316(SP), SI;Bk;Vf;ApO;Aoi;Sb;MOVL	392(SP), R12;MOVL	312(SP), R13;MOVL	396(SP), R15;Ea;Aa;a8:;Hq;AcP;AqW;JLS	a9;ADDL	$-4, R13;Wq;Ji;a9:;Hq;AhN;LEAL	(R10)(R15*4), R10;MOVL	R10, 396(SP);Gr;Rf;aa:;ADDL	$-4, R15;MOVL	328(SP), CX;MOVL	316(SP), SI;ab:;Dv;Jd;JGE	ac;MOVL	R15, 308(SP);Gj;Ab;Al;Aj;Ak;An;Bk;Vf;ApO;MOVL	396(SP), R10;Sb;MOVL	392(SP), R12;MOVL	312(SP), R13;MOVL	308(SP), R15;Ea;Aa;ac:;LEAL	(R15)(R10*1), CX;LEAL	-4(CX), CX;Dx;AcP;LEAL	(R15)(R10*1), SI;AqW;JCC	ad;LEAL	(R15)(R13*1), SI;CMPL	SI, $4;Uu;Nk;ad:;El;Un;LEAL	84(R8), R10;ADDL	$36, R8;AlT;IMULL	R8, R12;LEAL	(R12)(R12*1), R8;ADDL	(R9)(R10*1), R8;Hw;ae:;Gs;af:;Dc;AgR;MOVL	SI, 304(SP);BlZ;Js;MOVL	316(SP), R11;AcQ;Aa6;At2;AkT;MOVQ	R13, 440(SP);LEAL	4(R11), R15;ADDL	$8, R11;MOVL	R11, 388(SP);SUBL	R12, CX;MOVL	CX, 256(SP);MOVL	(R9)(R13*1), R12;AdM;MOVL	(R9)(R11*1), R13;Fi;Ht;MOVL	192(SP), SI;AfE;Kf;MOVL	204(SP), BX;MOVL	208(SP), AX;MOVL	328(SP), DI;MOVL	DI, 48(SP);Ht;MOVL	212(SP), DI;MOVL	DI, 296(SP);Ht;Jp;ag:;Aof;Aet;AcH;Aic;Acp;MOVL	380(SP), R11;AfE;Kj;AzZ;MOVL	400(SP), R10;MOVL	R10, 296(SP);Aij;MOVL	376(SP), R12;Kf;ah:;Bop;Dv;Jd;JGE	ai;MOVL	DI, 184(SP);MOVL	R13, 260(SP);MOVL	R11, 264(SP);MOVL	R15, 268(SP);MOVL	R12, 272(SP);MOVL	SI, 276(SP);MOVL	R8, 280(SP);MOVL	R10, 284(SP);MOVL	BX, 288(SP);MOVL	AX, 292(SP);Aa;Gj;Ab;Al;Aj;Ak;Aof;MOVL	288(SP), BX;MOVL	276(SP), SI;An6;AzO;ApO;MOVL	284(SP), R10;MOVL	264(SP), R11;MOVL	272(SP), R12;MOVL	260(SP), R13;MOVL	268(SP), R15;Ea;MOVL	292(SP), AX;ai:;MOVL	AX, 348(SP);MOVL	296(SP), AX;MOVL	AX, 252(SP);MOVL	348(SP), AX;Og;aj:;Jg;Aof;Ags;AcH;Acp;AfE;Kj;AzZ;MOVL	400(SP), R10;MOVL	R10, 252(SP);Kf;AtG;Bmj;Ah2;AzZ;ak:;Dv;Jd;JGE	al;Atn;BlH;MOVL	R11, 180(SP);MOVL	R15, 224(SP);MOVL	R12, 228(SP);Bmf;MOVL	R8, 236(SP);MOVL	R10, 240(SP);MOVL	BX, 244(SP);MOVL	AX, 248(SP);Aa;Gj;Ab;Al;Aj;Ak;Aof;MOVL	244(SP), BX;MOVL	232(SP), SI;AaJ;MOVL	236(SP), R8;MOVL	240(SP), R10;MOVL	180(SP), R11;Bj0;MOVL	136(SP), R13;MOVL	224(SP), R15;Ea;Aoe;al:;BpA;Aky;ADDL	$2, R9;MOVL	R9, 384(SP);MOVL	252(SP), R9;Fc;am:;MOVL	256(SP), BX;LEAL	(BX)(R11*8), R9;AeF;AcH;Vq;Acp;AfE;Kj;Zl;MOVL	400(SP), R9;Kf;BlD;Bmj;Vr;AfE;an:;MOVL	CX, 396(SP);Dv;Jd;JGE	ao;MOVL	R12, 176(SP);BlP;Ba7;MOVL	DI, 324(SP);Bmc;Bbl;Blh;MOVL	BX, 120(SP);MOVL	AX, 124(SP);AtU;AkR;Aa;Gj;Ab;Al;Aj;Ak;MOVL	396(SP), CX;MOVL	120(SP), BX;MOVL	108(SP), SI;MOVL	324(SP), DI;Ahz;Fm;AhA;Ts;MOVL	176(SP), R12;AaO;MOVL	172(SP), R15;Ea;Azt;ao:;MOVQ	DX, 432(SP);MOVL	316(SP), DX;Amw;JEQ	bk;Ty;MOVQ	448(SP), R8;Bjl;Jx;JCS	ap;LEAL	44(SI), R9;MOVWLZX	(R8)(R9*1), R9;SHRL	$2, R9;Amj;Gt;ap:;Apl;Avs;Amj;aq:;Bp;Up;AzP;Ii;Rh;ar:;AzP;Bp;Oy;LEAL	(R9)(DI*2), R10;Dt;MOVWLZX	(R8)(R10*1), R10;Yt;as:;Ii;at:;Aan;au:;Dc;AgQ;Jx;JCS	av;LEAL	12(SI), AX;LEAL	8(SI), BX;LEAL	4(SI), R9;Anp;Anq;Aj6;Sz;av:;LEAL	5(CX), AX;He;MOVBLZX	(R8)(AX*1), BX;LEAL	4(CX), AX;He;LEAL	6(CX), R9;Ce;ArQ;Ahi;ANDL	$15, BX;aw:;ADDL	BX, R15;ADDL	R9, R12;Gm;Ahr;CMOVLNE	R9, R13;BeC;Jx;AzP;Ig;ax:;Jx;ay:;Ak5;MOVL	R15, 196(SP);BlJ;JCS	az;LEAL	20(SI), AX;Anp;LEAL	24(SI), BX;LEAL	16(SI), R9;Aj6;Bev;MOVWLZX	(R8)(SI*1), SI;SHRL	$2, SI;ADDL	R12, R9;LEAL	(R15)(AX*1), DX;Abo;Bb;Vl;AjY;CMOVLNE	R10, R13;ADDL	(R8)(BX*1), R13;Xl;In;Ao2;BaD;Af6;MOVL	316(SP), DX;AzP;Aob;Jq;az:;LEAL	7(CX), AX;He;ArQ;In;SHRL	$3, BX;LEAL	(R12)(AX*1), SI;AqK;BeH;b0:;Gm;Rm;MOVL	384(SP), R9;Ahi;LEAL	-1(DI), BX;LEAL	1(R11), R8;CMPL	R9, BX;JHI	am;MOVL	R8, 380(SP);MOVL	SI, 376(SP);MOVL	424(SP), R9;MOVL	400(SP), R11;BcD;MOVL	R11, (DX)(R9*1);MOVL	416(SP), R9;Bld;MOVL	412(SP), R9;MOVL	R13, (DX)(R9*1);MOVL	408(SP), SI;AfE;AtN;MOVL	404(SP), SI;AoW;MOVL	420(SP), R8;MOVL	CX, (DX)(R8*1);Akx;LEAL	3(R11), BX;BqG;Amb;CMPL	BX, $1;AgT;In;Az9;Jx;JCS	b2;LEAL	44(SI), BX;BqG;Ac0;JCS	be;Cu;Aaw;LEAL	36(SI), BX;AyT;Gm;Wv;Az0;Mc;b1:;Bex;Rt;Dd;Ag2;Az0;Mc;b2:;ANDL	$2, SI;ORL	R10, SI;Dd;AbI;b3:;Bj6;AwP;Lm;Aat;b4:;MOVQ	(DX)(R8*1), R11;MOVL	428(SP), R15;MOVQ	R11, (DX)(R15*1);MOVQ	(DX)(R9*1), AX;MOVL	388(SP), R15;MOVQ	AX, (DX)(R15*1);MOVQ	(DX)(SI*1), R15;MOVQ	440(SP), SI;MOVQ	R15, (DX)(SI*1);Acu;Rt;Jx;JCC	a3;Aau;b5:;AjU;Vx;Ahe;Vx;Qn;Vx;Rw;Fw;b6:;Rw;Oz;b7:;Rw;Oz;b8:;AjU;Vx;Ahe;Vx;Qn;Vx;Rw;Fw;b9:;AjU;Vx;Ahe;Vx;Qn;Vx;Rw;Fw;ba:;AjU;Vx;Ahe;Vx;Qn;Vx;Rw;Fw;bb:;MOVQ	(DX)(R8*1), CX;Rw;LEAL	-56(SI), DI;MOVQ	CX, (DX)(DI*1);MOVQ	(DX)(R9*1), CX;LEAL	-64(SI), R8;AlA;MOVL	404(SP), CX;MOVQ	(DX)(CX*1), CX;LEAL	-72(SI), R9;MOVQ	CX, (DX)(R9*1);MOVL	(DX)(DI*1), CX;AaC;Gh;JCS	bc;LEAL	-72(SI), DI;Nf;LEAL	20(R9), R10;MOVL	R10, 428(SP);LEAL	16(R9), R11;MOVL	R11, 424(SP);LEAL	12(R9), R12;MOVL	R12, 420(SP);Bh3;MOVL	R13, 416(SP);LEAL	4(R9), R15;MOVL	R15, 412(SP);Zl;MOVQ	AX, 440(SP);LEAL	-52(SI), BX;Cr;ADDL	$-68, SI;Afl;AbX;Aj5;Afm;AdJ;Bi0;AyT;MOVL	BX, 164(SP);AdI;Rt;AaD;Id;Ae4;bc:;BnD;Oi;bd:;Az0;Wo;be:;Az0;Wo;bf:;Aa8;Bhk;BbP;LEAL	8(CX), BX;BbP;Dx;Aua;Aa;Rw;AcH;Fw;bg:;MOVQ	(DX)(R8*1), CX;Ir;LEAL	16(DI), R8;AlA;MOVQ	(DX)(R9*1), CX;AxZ;AlA;MOVQ	(DX)(BX*1), CX;Fs;MOVQ	CX, (DX)(BX*1);Aa;Rw;AcH;Fw;bh:;Uc;MOVL	304(SP), R15;CMPL	R11, R15;Sy;MOVL	R11, 372(SP);MOVL	R12, 368(SP);MOVL	AX, 364(SP);MOVL	BX, 392(SP);MOVL	R10, 360(SP);MOVL	DI, 356(SP);BbU;AzA;Xn;MOVQ	SI, (DX)(R10*1);MOVQ	(DX)(R9*1), SI;Azy;LEAL	-88(BX), R9;MOVQ	SI, (DX)(R9*1);MOVQ	(DX)(R8*1), SI;LEAL	-80(BX), R8;Bdo;AcH;Dv;Aa;Bg;ADDL	$-48, BX;Bk;Ab;Ah;Am;Bh;CALL ·Fn236(SB);Aa;Cp;Azy;LEAL	-32(BX), SI;Bju;Dz;Bu;AbJ;Aof;MOVL	372(SP), SI;Bmg;MOVL	356(SP), DI;MOVL	364(SP), R13;MOVL	380(SP), R11;MOVL	392(SP), R15;MOVL	376(SP), R12;AfE;Kf;MOVL	360(SP), BX;AzZ;MOVL	400(SP), SI;MOVL	SI, 296(SP);MOVL	368(SP), SI;Bdm;Aet;Pr;Aof;Jp;bi:;MOVQ	(SI)(DX*1), CX;Ir;LEAL	16(DI), R8;AlA;LEAL	-40(BX), CX;Aub;AxZ;AlA;LEAL	-48(BX), CX;Aub;Cr;MOVQ	CX, (DX)(DI*1);Zj;Yb;Fw;bj:;Aa;An;Rw;Aet;AcH;Oz;bk:;Bkg;MOVQ	448(SP), DI;MOVL	R9, (DI)(CX*1);Bkf;MOVL	AX, (DI)(CX*1);Bke;MOVL	BX, (DI)(CX*1);Bkd;MOVL	R10, (DI)(CX*1);MOVL	408(SP), CX;MOVL	R8, (DI)(CX*1);MOVL	404(SP), CX;MOVL	SI, (DI)(CX*1);Aa;An;Zt;AcH;Hi;bl:;Aa8;LEAL	8(CX), BX;BbP;Bhk;BbP;Dx;Aua;bm:;Ea;Aa;Fw;bn:;An2;Xi;MOVL	380(SP), R15;Aec;Atd;MOVL	396(SP), R11;Ah4;Ao9;MOVL	376(SP), DI;AoJ;bo:;MOVL	R9, 160(SP);BkB;Bbe;Bba;Ao0;Blm;BaI;MOVQ	432(SP), R15;Ark;Avu;JGE	bp;Bbm;Bmi;AkK;MOVL	CX, 340(SP);Aa;AcK;Ab;Al;Aj;Ak;MOVL	340(SP), CX;BcD;An2;Aou;Vi;Ab5;Zh;Ake;Asr;Nu;Bkp;MOVQ	AX, R15;bp:;LEAL	36(CX), AX;Bi0;Bb;Ajx;LEAL	66(CX), R13;Bt3;Fr;Ajr;LEAL	8(BX), R12;Aj5;LEAL	84(R12), R11;ADDL	$36, R12;Aqe;IMULL	R12, R13;LEAL	(R13)(R13*1), R12;Bps;Vn;Nu;AgX;bq:;Mr;br:;Atc;MOVL	R13, 156(SP);Avk;SUBL	AX, CX;MOVL	CX, 400(SP);AtG;Iw;Fi;Ii;Ae6;bs:;Ata;MOVQ	432(SP), R15;Ao5;Ah4;An2;AnX;bt:;Ark;Avu;JGE	bu;MOVL	R10, 332(SP);MOVL	SI, 220(SP);AoI;MOVL	R8, 216(SP);MOVL	R11, 320(SP);MOVL	R12, 336(SP);Aa;AcK;Ab;Al;Aj;Ak;MOVL	400(SP), CX;BcD;MOVL	220(SP), SI;AsE;MOVL	216(SP), R8;Zh;Bj9;MOVL	320(SP), R11;Bka;AnX;MOVQ	AX, R15;bu:;MOVQ	R15, 432(SP);LEAL	(CX)(R12*8), AX;MOVL	AX, 396(SP);Nv;AyT;MOVL	BX, 56(SP);AqK;Gm;Adv;Sa;LEAL	44(R15), AX;BoR;SHRL	$2, AX;AcW;Ut;bv:;Sa;SHRL	$3, R15;Ai6;Ub;Sa;bw:;Bb;JEQ	bx;Bl;Tc;bx:;Fr;Ajv;LEAL	(R13)(R11*2), AX;He;BoR;Tb;by:;Bl;bz:;Jg;c0:;MOVL	R11, 392(SP);El;JEQ	c3;Gm;JNE	c1;LEAL	12(R15), R13;LEAL	8(R15), R11;LEAL	4(R15), R9;Afm;AbX;Qe;Adl;c1:;BpB;LEAL	5(R13), R13;Ek;Bil;LEAL	(CX)(R12*8), R11;AjV;Eu;LEAL	(CX)(R12*8), R9;LEAL	6(R9), R9;Ce;BqK;Bim;ANDL	$15, R13;Bky;Aig;Ao3;Acp;MOVL	344(SP), AX;c2:;AvL;BeF;Dc;Ahr;CMOVLNE	R9, R8;ADDL	R13, R8;Gm;Zh;MOVL	392(SP), R11;AnX;JMP	c4;c3:;Gm;c4:;MOVL	SI, 380(SP);MOVL	DI, 376(SP);JNE	c5;MOVL	R8, 352(SP);LEAL	20(R15), R13;Afm;LEAL	24(R15), CX;LEAL	16(R15), R11;AbX;ADDL	$44, R15;Avb;Ku;ADDL	DI, R11;LEAL	(R13)(SI*1), DI;Ai6;Fr;ArY;CMOVLNE	R13, R8;ADDL	(DX)(CX*1), R8;MOVL	400(SP), CX;Aec;Ah8;Nw;AzY;MOVL	392(SP), R11;JMP	c6;c5:;BpB;LEAL	7(R13), R13;Ek;Bil;SHRL	$1, R15;Ku;ADDL	R13, DI;ADDL	R8, R13;Ai6;c6:;ORL	AX, R15;Ds;AjO;Gm;AjN;Aol;LEAL	36(BX), R15;AdJ;Ds;AbL;c7:;Gr;JMP	c9;c8:;Avt;LEAL	48(BX), R15;Et;AdJ;Arc;JHI	bn;Zh;c9:;LEAL	(R15)(R10*1), BX;JMP	cb;ca:;Aq1;JEQ	ce;LEAL	1(R10), BX;cb:;AfN;CMPL	R12, R8;Ag6;AgY;cc:;Rw;Io;Oi;cd:;MOVL	428(SP), CX;Ass;Xm;Bkg;Ze;Xm;Bkf;Bkq;Xm;Bke;MOVL	92(SP), BX;Xm;Bkd;Acl;Xm;MOVQ	440(SP), CX;MOVL	84(SP), BX;Xm;Rw;BnD;Oi;ce:;Bkd;MOVL	380(SP), BX;Xm;Bke;MOVL	R8, (DX)(CX*1);Bkf;MOVL	AX, (DX)(CX*1);Bkg;MOVL	396(SP), BX;Xm;MOVL	428(SP), CX;An2;Xm;MOVQ	440(SP), CX;MOVL	376(SP), BX;Xm;Rw;BnD;JMP	bm

TEXT ·Fn238(SB), $88-20
Dh;Dg;Dk;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;An;Eb;Aa;a0:;Hg;ADDQ	·_consts+40(SB), DI;Cy;Bj;Bs;Bz;Fb;JLS	at;By;Ct;Jl;Er;Zw;Fa;Wt;Ar;Ar0;MOVL	$56, CX;Af;Ap;Ag;Bkz;Do;Fg;MOVQ	DI, 72(SP);Bm7;MOVQ	DI, 64(SP);Nv;Ai;MOVL	$48, DI;Iu;Ab;Ah;Am;Bh;Abp;Aep;ADDQ	·_consts+48(SB), SI;At;Hc;Gp;Aa;Ez;Ep;Es;JLS	ar;Eo;Aq;Zo;Km;Fy;Jz;Th;Bx;MOVL	$128, BX;Af;Bm;Ag;Bc;Bv;Acg;Mm;Bh1;LEAL	12(DI), R10;Bhp;MOVQ	168(CX), R12;AoA;MOVL	$4, (SI)(R9*1);MOVL	(R11)(SI*1), R8;MOVL	(R10)(SI*1), BX;Ul;JHI	a3;AkP;Aid;Gm;Hx;BoG;Di;At;Ax8;AcL;Alw;Fa;Ae2;Alt;Aq;Aui;Ib;Fy;Gx;Uv;Ar;Av;MOVL	$64, BX;Af;Ap;Ag;Bc;Bv;Fu;Fw;a1:;MOVQ	·_consts+56(SB), R8;Di;At;Ax8;AcL;Alw;Fa;Adi;Alt;Aq;Aui;Ib;Zw;Ac9;Pe;Ar;Av;MOVL	$64, CX;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a2:;AdV;MOVL	$4, (SI)(R8*1);Pi;Nv;AlD;Acg;a3:;Br7;Art;LEAL	32(DI), R9;Anu;Bjk;Ajd;JHI	a6;Af3;Ape;Gm;Lb;Ap9;Jn;At;Ax7;Bc1;BcE;Gc;AjD;Bcw;Aq;Bb2;Agl;Fy;Gx;Td;Ar;Av;MOVL	$96, BX;Af;Ap;Ag;Bc;Bv;Fu;Hh;a4:;AlP;Jn;At;Ax7;Bc1;BcE;Gc;AjB;Bcw;Aq;Bb2;Agl;Zw;Ac9;Ws;Ar;Av;MOVL	$96, CX;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a5:;AdV;MOVL	$4, (SI)(R8*1);Ih;Nv;AlD;Acg;a6:;Ate;LEAL	36(DI), R8;LEAL	44(DI), R9;Anu;Bjk;CMPL	R10, $49;JHI	a9;Af3;Ape;Gm;Rk;Ap9;Jn;At;Ax7;Bc1;BcE;Gc;JLS	ah;Bcw;Aq;Bb2;Agl;Fy;Gx;Lm;Ar;Av;MOVL	$200, BX;Af;Ap;Ag;Bc;Bv;Fu;Dj;a7:;AlP;Jn;At;Ax7;Bc1;BcE;Gc;JLS	af;Bcw;Aq;Bb2;Agl;Zw;Ac9;Wr;Ar;Av;MOVL	$200, CX;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a8:;AdV;MOVL	$50, (SI)(R8*1);Ih;Nv;AlD;Acg;a9:;LEAL	52(DI), R9;Hr;Ad3;Ate;Arx;Aj7;Bp;Uu;BoG;Di;At;Ax8;AcL;Alw;Fa;JLS	ad;Alt;Aq;Aui;Ib;Fy;Gx;Rl;Ar;Av;MOVL	$164, BX;Af;Ap;Ag;Bc;Bv;MOVQ	168(CX), R12;Rf;aa:;LEAL	-1(R9), DX;MOVL	DX, (SI)(R8*1);LEAL	(BX)(R9*4), DX;BgO;Eg;MOVL	(SI)(DX*1), AX;ab:;Aey;MOVL	AX, 48(SP);MOVQ	R12, 64(SP);Nd;MOVW	$1, (SI)(DX*1);LEAL	2(AX), BX;Av;Ai;MOVL	$146, DI;Ab;Ah;Am;Bh;Abp;Az1;LEAL	4(DX), SI;BnG;Bmq;LEAL	12(DX), SI;MOVL	$0, (R8)(SI*1);LEAL	152(DX), SI;Bmq;LEAL	160(DX), SI;MOVL	$0, (R8)(SI*1);LEAL	148(DX), SI;MOVL	$1, (R8)(SI*1);Bki;LEAL	48(BX), SI;MOVL	DX, (R8)(SI*1);BnF;Dv;Aa;Bg;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn240(SB);Bkh;Sh;Bn;ac:;Ae;Ad;ad:;Ac;ae:;Ax;Ae;Ad;af:;Ac;ag:;Ae;Ad;ah:;Ac;ai:;Ax;Ae;Ad;aj:;Ac;ak:;Ae;Ad;al:;Ac;am:;Ax;Ae;Ad;an:;Ac;ao:;Ae;Ad;ap:;Ac;aq:;Ef;Ae;Ad;ar:;Ac;as:;Ef;Ax;Ae;Ad;at:;Ac;Gn

TEXT ·Fn241(SB), $136-16
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ah7;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Hg;Gz;BqS;Jo;JCS	a5;Bhj;Ak2;Ahq;MOVL	(DI)(R8*1), R10;BrA;LEAL	-1(R11), R12;Bsm;Oc;Lb;AmN;MOVL	(R9)(DI*1), R11;AjS;LEAL	20(BX), R13;Bjd;MOVL	(R10)(DI*1), CX;Ac7;JCC	a3;Bdg;AoU;Ao1;BgE;Ac5;Awg;Amz;Anj;Bfj;AkR;AcQ;Cf;Hx;AlN;AqI;Cy;Bj;Bs;Bz;Fb;JLS	b4;By;Ct;BbR;Er;Yc;Ox;Rn;Bx;Lf;Af;Bm;Ag;Bc;Bv;Ff;Fw;a1:;AlQ;AqI;Cy;Bj;Bs;Bz;Fb;AjG;By;Ct;BbR;Er;Zw;Ox;Wv;Ar;Br;Js;Af;Ap;Ag;Do;Fg;Po;Cq;Cn;a2:;Ki;Qj;AcA;Le;Azh;Bg7;AcF;Xk;Kq;Hp;Xp;Ev;Aa;An;Aim;Qm;a3:;Bsn;MOVL	CX, (DI)(R10*1);Bmw;LEAL	(CX)(R11*8), R10;Dt;BtE;a4:;Ar9;Bu;Wq;a5:;Bs;Bn;a6:;Bj;Em;JGE	a7;MOVQ	DI, 112(SP);Aea;Ax;Ab;Al;Aj;Ak;An;Bb6;Dq;Qm;Eb;Aa;a7:;LEAL	-1(R8), R10;MOVL	R10, (DI)(R9*1);AmN;AyS;LEAL	(R11)(R8*8), R8;LEAL	-8(R8), R8;Cm;MOVL	(DI)(R8*1), R8;BhB;Brj;El;Nl;Bl1;LEAL	44(R8), R10;MOVBLZX	(DI)(R10*1), R10;BTL	$6, R10;JCC	a8;LEAL	72(R8), R10;Aj2;CMPL	R10, $25;JCS	a8;LEAL	48(R8), R10;MOVQ	·_consts+64(SB), R11;ADDQ	DI, R11;Ak9;Bj;MOVL	(DI)(R10*1), DI;Bs;Bz;CMPQ	SI, R11;JLS	b0;By;Al0;MOVQ	(R11)(SI*1), R10;BcK;Hl;Gc;Tj;Bx;Fs;Af;Bm;Ag;Aa;Hg;Dl;An;Na;Qm;a8:;BhW;BrA;Dc;Ym;LEAL	4(BX), R12;MOVL	(R12)(DI*1), R13;Bg9;BfV;JHI	ac;Qn;MOVL	(DI)(CX*1), DX;CMPL	R11, R15;JCC	ab;AoU;AtF;ApY;Amd;BfX;CMOVLCS	R11, R15;AwU;Anj;CMOVLHI	R15, R11;Aic;AcQ;Cv;Yv;AlN;AqI;Cy;Bj;Bs;Bz;Fb;AjF;By;Ct;BbR;Er;Yc;Ox;Wu;Bx;Lf;Af;Bm;Ag;Bc;Bv;Fu;If;a9:;AlQ;AqI;Cy;Bj;Bs;Bz;Fb;AjE;By;Ct;BbR;Zr;MOVQ	Ty5(SB), DI;CMPQ	R15, DI;Ol;Ft;Sd;Js;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;aa:;Tx;Aky;AcA;Ki;Br2;LEAL	1(R15), R9;Apx;An;Acy;Nd;BlT;Aa;Na;Ain;Qm;AlC;Kq;Agq;ab:;MOVL	R15, (DI)(R12*1);MOVL	DX, (DI)(CX*1);BpG;LEAL	(DX)(R13*8), R11;AjV;Eu;MOVL	$0, (DI)(R11*1);Dt;MOVL	R8, (DI)(R10*1);Kx;ac:;AeA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	au;By;Ct;Xt;Er;Hl;Gc;Nm;Bx;Fj;Af;Bm;Ag;Aa;Hg;Dl;An;Qm;Kx;ad:;AoU;Aif;Aqp;Aec;SUBL	R12, R8;LEAL	20(BX), R12;Aii;TESTL	$1, R13;ArY;Acz;CMOVLNE	R13, R8;Bbo;Mr;Hw;ae:;Bez;af:;AkX;AtK;Bj;Em;JGE	ag;MOVQ	DI, 120(SP);Ax;Ab;Al;Aj;Ak;An;MOVQ	120(SP), DI;AfN;Qm;Xk;Mk;Nt;Oo;Sa;Eb;Aa;ag:;Zk;MOVQ	(DI)(CX*1), CX;Gh;JCS	al;Ml;MOVL	(DI)(DX*1), BX;LEAL	-1(BX), R8;MOVL	R8, (DI)(DX*1);CMPL	BX, $1;Rd;An;AfN;Rg;ah:;Ar9;LEAL	1(R8), DX;MOVL	(DI)(R12*1), BX;Brh;CMPL	BX, DX;JCC	ak;MOVQ	CX, 96(SP);LEAL	(BX)(BX*1), R8;CMPL	DX, R8;CMOVLCS	R8, DX;AwB;MOVL	$8, BX;CMOVLHI	DX, BX;BkD;AoG;Aqq;Bb;Ws;BoE;ADDQ	AX, DI;Cy;Bj;Aa;Bs;Bz;Fb;JLS	as;By;Ct;MOVQ	(DI)(SI*1), DX;Zr;Boy;CMPQ	DX, DI;Ok;Pm;Fj;Bw;Af;Bm;Ag;Bc;Bv;Fu;Uq;ai:;AlO;ADDQ	DX, DI;Cy;Bj;Bdw;MOVQ	SI, 168(R15);MOVQ	48(R15), SI;Fb;AgW;MOVQ	40(R15), SI;Ct;MOVQ	(DI)(SI*1), DX;Zr;MOVQ	Ty5(SB), DI;CMPQ	DX, DI;Tg;Ft;Nv;Dy;Bw;Io;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;aj:;Iz;Mg;Ad3;Ho;Azd;LEAL	1(DX), R11;MOVQ	96(SP), CX;Ua;Xk;Nt;Oo;Sa;AfV;Blr;Mk;Dm;Kq;Ev;ak:;Bk5;MOVL	AX, (DI)(R10*1);LEAL	(AX)(R8*8), R8;Cm;MOVQ	CX, (DI)(R8*1);Aa;An;AfN;al:;AgO;MOVL	(DI)(R11*1), CX;AqU;AjA;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AgV;By;Ct;Xt;Er;Hl;Gc;Tf;Bx;Fj;Af;Bm;Ag;Aa;Hg;Dl;An;Qm;am:;Ar9;Bu;Wq;Hh;an:;Bt;Ax;Ae;Ad;ao:;Ac;ap:;Au;Dm;Ae;Ad;aq:;Ac;ar:;Au;Dm;Ae;Ad;as:;Ac;at:;Bt;Ax;Ae;Ad;au:;Ac;av:;Io;Dm;Ae;Ad;aw:;Ac;ax:;Io;Ax;Ae;Ad;ay:;Ac;az:;Bt;Ax;Ae;Ad;b0:;Ac;b1:;Io;Ax;Ae;Ad;b2:;Ac;b3:;Io;Ax;Ae;Ad;b4:;Ac;Gn

TEXT ·Fn242(SB), $88-12
Dh;Dg;Dk;MOVQ	168(AX), CX;Al6;Dw;BcW;Ab;Al;Aj;Ak;An;Gb;Aa;a0:;Az8;LEAL	-48(DX), SI;Apj;Gm;Ym;Bk9;DECQ	CX;Jv;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn243(SB);Aa;Db;Jt;Xq;LEAL	1184(SI), DI;MOVL	$0, (CX)(DI*1);ADDL	$1156, SI;Asj;ArK;Jv;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn244(SB);Aa;Db;An;LEAL	1192(BX), DX;Anm;Hf;Dd;Lj;BoI;AeH;Cc;Gp;Ez;Ep;Arj;JLS	as;Eo;Ca;Air;BnL;Au4;Pt;Ok;Ah9;Aud;In;Ko;Af;Bm;Ag;Aa;Db;An;LEAL	1200(BX), SI;Hf;AyF;AfI;Apu;a1:;LEAL	1312(BX), SI;AdN;Bu;Yk;Au7;Ai4;Ha;Gp;Ez;Ep;Ajj;AgW;Eo;Hd;Alf;ApV;AlL;AeU;Tg;Aio;Bx;Fj;Af;Bm;Ag;Aa;Db;An;LEAL	1320(BX), SI;Hf;AyF;AfI;Apu;a2:;LEAL	1304(BX), SI;AdN;Bu;Abw;Aio;LEAL	1304(BX), DX;Eg;Bmv;Az2;BgK;MOVQ	DX, (CX)(R8*1);Bh9;Bg;Al9;LEAL	-24(SI), CX;Ab;Ah;Am;Ss;Aa;Db;Hf;Vh;MOVQ	$0, (CX)(DX*1);An;a3:;LEAL	68(BX), SI;BoI;AeH;Cc;Gp;MOVL	(SI)(CX*1), SI;Ez;Ep;Arj;AgV;Eo;Ca;Air;Agk;AlL;Yh;Tf;Bx;In;Af;Bm;Ag;Aa;Db;Az2;LEAL	-16(SI), DI;Arp;LEAL	-32(SI), R9;LEAL	-40(SI), R10;LEAL	-40(SI), R11;Eu;Aiw;MOVQ	$0, (CX)(DI*1);MOVQ	$0, (CX)(R8*1);MOVQ	$0, (CX)(R9*1);MOVQ	$0, (CX)(R10*1);Az7;BgI;Vp;MOVL	(R11)(CX*1), R9;Bp;Adc;Jo;JCS	a4;Bbx;INCL	(CX)(DX*1);a4:;LEAL	-32(SI), DX;Eg;Asb;Bp;Aao;Jo;JCS	a5;Ce;INCL	(CX)(R9*1);a5:;MOVL	DI, 56(SP);MOVQ	R11, 72(SP);MOVQ	DX, 64(SP);An;LEAL	1248(BX), R9;Ce;Bjn;Cu;Sw;Apb;MOVQ	(R9)(CX*1), DX;AmL;MOVQ	DX, (CX)(SI*1);Am1;Bg;Al9;LEAL	-8(DI), CX;Ab;Ah;Am;Ss;Aa;Db;Aiw;BnF;An;Az2;Az4;Vf;MOVQ	72(SP), R11;a6:;LEAL	1256(BX), R9;Bjn;Cu;Yl;Apf;LEAL	1256(BX), DX;Eg;Bmv;Vr;MOVQ	DX, (CX)(SI*1);Am1;Bg;Al9;Dy;Ab;Ah;Am;Ss;Aa;Db;Aiw;BnF;An;Az4;Qj;MOVQ	72(SP), R11;a7:;LEAL	1264(BX), SI;AyF;MOVQ	(CX)(R11*1), SI;LEAL	1248(BX), R8;MOVQ	SI, (CX)(R8*1);Bmv;MOVQ	DX, (CX)(R9*1);Ato;LEAQ	-1(R12), CX;Jv;Al9;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn245(SB);Aa;Db;An;LEAL	1268(BX), DX;Anm;Hf;Dd;Abx;BoI;AeH;Cc;Gp;Ez;Ep;Arj;JLS	am;Eo;Ca;Air;BnL;Au4;Pt;Te;Ah9;Aud;In;Ko;Af;Bm;Ag;Aa;Db;Hf;Vh;An;a8:;LEAL	1276(BX), SI;AyF;MOVQ	$0, (CX)(DX*1);LEAL	1212(BX), SI;AdN;Bu;Rb;Au7;Ai4;Ha;Gp;Ez;Ep;Ajj;AjC;Eo;Hd;Alf;ApV;AlL;AeU;Rm;Aio;Bx;Fj;Af;Bm;Ag;Aa;Db;Hf;An;AfI;a9:;LEAL	1220(BX), R8;AyE;Apu;LEAL	1224(BX), SI;AdN;Bu;Mu;Au7;Ai4;Ha;Gp;Ez;Ep;Ajj;JLS	ai;Eo;Hd;Alf;ApV;AlL;AeU;Pw;Aio;Bx;Fj;Af;Bm;Ag;Aa;Db;Hf;An;AfI;aa:;LEAL	1232(BX), R8;AyE;Apu;LEAL	1236(BX), SI;AdN;Bu;Wl;Au7;Ai4;Ha;Gp;Ez;Ep;Ajj;Ae1;Eo;Hd;Alf;ApV;AlL;AeU;Pd;Aio;Bx;Fj;Af;Bm;Ag;Aa;Db;Hf;An;AfI;ab:;LEAL	1244(BX), R8;AyE;Apu;Bdz;AeI;At;Gp;Ez;Ep;Es;Adh;Eo;Aq;Zo;Km;Hl;Fa;Nl;Bx;Af;Bm;Ag;Bc;Pn;Av;Az1;Cq;ac:;Ats;Jv;Bn;ad:;Ef;Ax;Ae;Ad;ae:;Ac;af:;Bt;Dm;Ae;Ad;ag:;Ac;ah:;Bt;Dm;Ae;Ad;ai:;Ac;aj:;Bt;Dm;Ae;Ad;ak:;Ac;al:;Dr;Bq;Ae;Ad;am:;Ac;an:;Dr;Dm;Ae;Ad;ao:;Ac;ap:;Bt;Dm;Ae;Ad;aq:;Ac;ar:;Dr;Bq;Ae;Ad;as:;Ac;Gn

TEXT ·Fn254(SB), $256-20
Dh;Dg;Dk;Ee;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Ea;Aa;a0:;Bns;MOVL	64(AX), R11;MOVL	R11, 144(SP);LEAL	-64(R11), R12;Blt;MOVL	R12, 64(AX);ADDL	$-12, R11;AkS;LEAL	1156(BX), R12;MOVL	R12, 204(SP);MOVL	(R12)(R10*1), R10;MOVL	R10, 164(SP);Dv;Bg;Lf;Ne;MOVL	$94, SI;Gs;Lg;Hq;Ab;Ah;Am;Bh;Is;Si;Ak8;Awe;Aa;Cp;Ld;LEAL	-8(DI), R10;Atw;Ann;Bd;Dc;Lj;Acj;Eq;Zd;Jj;ADDL	$12, SI;MOVL	SI, 196(SP);Ask;Ej;An2;Fn;Ab;Ah;Am;Bh;CALL Fn261(SB);Aa;Cp;Bd;BjZ;Os;AtN;Ld;Kf;a1:;Brr;Bp;Yk;MOVL	R9, 160(SP);Ai;Ix;Hh;a2:;SETNE	CL;AbV;a3:;Ato;Li;Hz;Sh;Bn;a4:;Ld;Zh;Qu;Ai;Ix;a5:;MOVL	SI, 88(SP);Be;Az;JGE	a6;Ah6;Bc0;Ab;Al;Aj;Ak;Pj;Ael;As9;Ld;Kf;Ba;Aa;a6:;LEAL	-12(DI), R11;Bmj;SHLL	$4, SI;ADDL	(DX)(R11*1), SI;LEAL	4(SI), R11;AaS;Brv;LEAL	12(SI), R8;AaD;Aea;AlY;ADDL	(DX)(R15*1), R8;Acz;AdJ;Eq;Rt;Ak6;Sg;MOVQ	(DX)(R8*1), R8;LEAL	-24(DI), R9;MOVL	R9, 196(SP);AbX;Avb;MOVQ	R8, (DX)(R9*1);Aag;JCS	a7;ADDL	$36, R8;AaD;Bu;Yl;Blo;Ai;Ur;a7:;MOVL	CX, 192(SP);AeN;AgP;AmX;AeV;BgL;MOVL	CX, 188(SP);LEAL	-48(DI), R10;MOVL	R10, 184(SP);LEAL	-48(DI), R12;BaZ;MOVWLZX	R15, R15;MOVL	R15, 176(SP);Jh;a8:;AaP;Ai2;Akp;AaV;Ld;AsN;AaS;MOVL	176(SP), R15;Dn;Tz;AfF;An7;a9:;BaT;MOVL	R8, 168(SP);Be;Az;AgU;MOVQ	DX, 240(SP);Ab;Al;Aj;Ak;Akp;Bcq;AaP;An7;AsN;AaS;MOVL	176(SP), R15;Ba;Aa;aa:;Lg;MOVQ	(DX)(R9*1), R9;MOVQ	R9, (DX)(CX*1);MOVL	(DX)(R13*1), R11;MOVQ	R9, (DX)(R10*1);Cb;Bg;Lf;Aor;Acw;Ix;MOVL	R15, R8;Ab;Ah;Am;Bh;Is;Si;AqR;Aa;Cp;Dz;Afw;Wj;Ll;Ld;Dn;AfF;ab:;MOVQ	(DX)(R9*1), SI;LEAL	-56(DI), R8;Bdo;Cb;Bg;An;Al9;LEAL	-56(DI), CX;Ab;Ah;Am;Ss;Aa;Cp;ADDQ	·_consts+64(SB), DX;MOVLQSX	(DX), DX;Ip;Bz;CMPQ	SI, DX;Ae2;By;SHLQ	$4, DX;Bb1;MOVQ	8(SI)(DX*1), DX;Fh;CMPQ	DI, BX;Uv;Bx;AfL;Ch;Bm;Ci;Aa;Db;An;LEAL	96(BX), SI;MOVL	(SI)(CX*1), SI;Hf;Dd;Rl;LEAL	1292(BX), DX;Asa;Cv;Uo;ac:;An9;MOVBLZX	(DX)(CX*1), R8;Aag;JCS	ad;Asa;ADDL	$40, DX;MOVWLZX	(DX)(CX*1), DX;Ab5;Nj;ad:;Ab5;LEAL	-23(R8), R9;MOVBLZX	(R9)(CX*1), DX;ae:;BaE;ADDL	$-65534, DX;Pd;MOVL	$1804800, DX;Kw;af:;Ms;Lm;MOVL	$1804801, DX;Kw;ag:;LEAL	1184(BX), DX;Asa;LEAL	8(DX), R10;MOVL	(R10)(CX*1), R10;LEAL	4(DX), R11;ADDL	(CX)(R11*1), R10;Jf;JCC	ah;ADDL	$56, DX;Asa;LEAL	(DX)(R9*4), DX;Eg;Asa;Kw;ah:;De;ai:;Azq;Sg;MOVL	DX, (CX)(R8*1);Az8;BaA;LEAL	-16(DX), R8;Vp;ADDL	$-4, DX;MOVL	SI, (CX)(DX*1);Bh9;Bg;ADDL	$132, BX;MOVL	$1024, CX;MOVL	$1783731, DI;Ab;Ah;Am;Bh;Is;CALL Fn201(SB);Fe;Aa;Jt;AnL;Vp;Dv;Bg;An;Ab;Ah;Be7;Aa;Cp;An;LEAL	1292(BX), R8;MOVL	(R8)(DX*1), DI;Dz;Ck;Re;MOVL	R8, 196(SP);MOVL	204(SP), SI;Zd;LEAL	1184(BX), R8;MOVL	(R8)(DX*1), CX;Ax9;Bg;In;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn262(SB);Fe;Aa;Cp;BjZ;Zc;MOVL	DX, 116(SP);Ip;MOVL	$1814457, BX;Ab;Ah;Bfc;Bo;Ay;DECQ	168(DX);MOVL	$1814457, BX;Bi;Oq;MOVL	116(SP), SI;Au;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Dz;An;aj:;Lz;Ap2;ak:;Aow;Wk;Kf;Brf;Amw;AjD;Zh;Dm;Se;Ld;Pr;MOVL	192(SP), CX;Hh;al:;BjX;Uk;JCC	an;MOVL	204(SP), DX;AyR;BkJ;Bh9;Bg;MOVL	80(SP), BX;Fn;MOVL	$94, SI;Gs;Lg;Ab;Ah;Am;Bh;Is;Si;Ak8;Awe;Aa;Cp;Kf;Ann;Aiw;Dc;Sx;Acj;Eq;Zd;ADDL	$12, SI;MOVL	SI, 196(SP);Ask;Am1;Bg;Azu;Fn;Ab;Ah;Am;Bh;CALL Fn261(SB);Aa;Cp;Aiw;BjZ;Os;AtN;Kf;am:;Brr;Bp;Lb;AzC;Cf;Ld;Qu;Fw;an:;Dm;Bi;Ld;Cg;ao:;Agp;Ae;Ad;ap:;Ac;aq:;Lr;AeF;AaV;Ld;Kf;AhI;Acm;AaS;Vt;Ry;AfF;ar:;MOVL	R8, 152(SP);Atj;MOVQ	DX, 240(SP);Be;Az;JGE	as;AtL;Ab;Al;Aj;Ak;Lr;Bcq;AaV;Ld;AhH;AfF;AhI;AaS;As8;Ba;Aa;as:;Asc;LEAL	36(R10), R12;Aj5;Aqp;SUBL	R12, R10;ADDL	CX, R10;Dt;BsN;MOVQ	R10, 208(SP);LEAL	-32(DI), R12;Btt;Jw;JCC	au;BTL	$3, R10;JCS	at;ANDL	$65280, R10;Bpc;MOVQ	AX, 232(SP);Bl;Bam;MOVQ	232(SP), AX;Ri;at:;Jw;BnS;AyJ;Baq;MOVQ	224(SP), AX;Us;au:;LEAL	36(R10), SI;Rt;LEAL	40(R10), R11;Aqd;Dd;Aqn;Nn;CMPL	R11, $65535;Pu;LEAL	44(R10), R9;Bim;BTL	$2, R9;JCS	b4;Aih;MOVL	SI, 148(SP);av:;Ue;LEAL	1184(R11), SI;MOVL	64(AX), R11;LEAL	-16(R11), R9;Rt;Aed;CMPL	R10, $65533;JHI	b3;BlB;MOVL	R11, 140(SP);LEAL	12(SI), R9;Qe;MOVWLZX	R15, R15;Jf;JHI	ay;LEAL	24(SI), R9;Qe;Aw2;JHI	ax;LEAL	44(SI), CX;Bex;Rt;SUBL	R9, R15;LEAL	(SI)(R15*4), R9;Ce;Qe;ADDL	R9, R9;ADDL	(DX)(CX*1), R9;Ain;Avb;Ds;Ade;BlQ;BaJ;ADDL	$2, R9;Nx;Iw;Nk;aw:;Aek;Jo;Lr;Bdn;Ahr;Ji;ax:;LEAL	40(SI), R9;AqB;Rt;IMULL	R15, SI;LEAL	(SI)(SI*1), R15;ADDL	(DX)(R9*1), R15;LEAL	(R15)(R10*2), R9;Ce;BdE;Aus;Jw;Ji;ay:;MOVL	R15, 104(SP);Cb;Bg;LEAL	-12(R11), DX;In;Zk;Acs;Se;Ab;Ah;Am;Bh;Is;CALL Fn215(SB);Aa;Cp;Ab4;Axw;AbZ;Ov;Bp;Tj;MOVQ	208(SP), R11;Ac1;Lr;Ld;AhO;AaS;Ahr;Ma;Boe;Vq;AhH;Ji;az:;LEAL	-12(R8), R11;AbY;Axj;Axv;Eh;ArP;El;Yr;MOVQ	208(SP), R11;Ac1;Lr;Ld;AhO;AaS;Ahr;Ma;Boe;Vq;AhH;Ji;b0:;Axj;LEAL	-6(R12), R12;Eh;BpV;LEAL	-4(R9), R9;Ce;BqZ;MOVWLZX	(R12)(DX*1), R11;Jo;JCC	b1;Aek;Jo;Azm;Kz;b1:;Aek;Jo;b2:;Lr;Ld;AhO;AaS;Ma;Bdn;AkU;Vq;AhH;Ji;b3:;Aek;Jo;Bdn;Ahr;Ji;b4:;Jw;AfF;AhI;At0;AaV;Us;b5:;Jw;AhI;And;At0;AaV;b6:;JCS	b7;Dt;INCL	(DX)(R10*1);b7:;BlQ;MOVL	(DX)(R13*1), R9;MOVQ	(DX)(R12*1), R10;LEAL	-40(DI), R11;AuP;Cb;Bg;ADDL	$-40, DI;MOVWLZX	R15, R8;Gu;Aor;Aoz;Ab;Ah;Am;Bh;Is;Si;AqR;Aa;Cp;Bd;AzB;Ra;Th;AaV;Ld;AfF;Kf;AhI;Acm;AaS;Bkr;Ry;Iq;b8:;Ad5;MOVWLZX	R9, R15;AaV;AfF;AhI;AaM;At0;AaV;Us;b9:;Blw;AtQ;Be;Az;JGE	ba;Ab;Al;Aj;Ak;Akp;Bcq;Ld;AhH;AnF;On;AnQ;Azx;AaS;Ry;Ba;Aa;ba:;LEAL	2(R9), SI;BdG;Dd;AgS;BbA;LEAL	(SI)(SI*1), R8;MOVL	R8, 132(SP);Mr;Adj;bb:;AeE;bc:;Ku;Ac7;Rp;Aus;Jw;Xo;Ahr;Lr;Ji;bd:;Ld;be:;Be;Az;JGE	bf;AtI;Ab;Al;Aj;Ak;Akp;Bcq;An5;Azv;AnF;On;AnQ;Azx;Ab9;Ry;Ba;Aa;bf:;BgC;AmU;Cr;Bt2;Ams;JEQ	bg;ADDL	$2, R13;AwS;Aaw;LEAL	(R9)(SI*2), R9;AmW;Ld;AhH;AaS;Aas;bg:;Ain;MOVWLZX	(DX)(R15*1), R9;Aus;Jw;Ld;AhH;Xo;AaS;Lr;Ji

TEXT ·Fn257(SB), $160-24
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Bmk;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;AfJ;LEAL	-32(R10), R11;Ad5;LEAL	4(SI), R11;BrC;El;Lj;BbE;Sf;Avm;ADDL	(R9)(R13*1), R12;LEAL	-16(R12), R13;Ek;ADDL	$-12, R12;Eh;Aj9;Ano;Fw;a1:;Sf;Mr;Iw;a2:;Sq;JCS	a4;Aia;LEAL	36(R13), DX;Bi2;Cv;Abw;BaS;LEAL	96(BX), DX;BaA;LEAL	1292(BX), CX;BkI;LEAL	1184(BX), AX;Bai;LEAL	-16(R10), AX;Bkv;LEAL	-16(R10), AX;AkF;LEAL	132(BX), AX;AoB;Ak7;MOVQ	AX, 136(SP);Amc;MOVL	SI, 132(SP);Ii;Jh;a3:;De;Hh;a4:;Aa3;Ej;Bn;a5:;Uk;JCC	a4;a6:;AtF;Acx;Ml;Bn3;BmO;LEAL	-24(R10), SI;MOVQ	DX, (R9)(SI*1);Pz;Bg;Al9;LEAL	-24(R10), CX;Ab;Ah;Am;Ss;Ay;Cd;Fn;AeD;Lx;Nc;Apd;Ou;AdW;Apd;Jo;JCC	a7;Au;Kh;Hn;a7:;Gf;INCL	(SI)(CX*1);Au;Kh;Hn;a8:;An;Sf;Or;Xc;a9:;Fv;Ob;AgU;Ao8;AfX;Ao0;AkX;Bom;Aa;Bq;Ab;Al;Aj;Ak;Xe;AhB;AaL;Bk;Bm1;Ho;Xf;Nu;Oo;Azk;Qs;Bb9;aa:;LEAL	42(R13), BX;BoW;AqV;Mv;Ay6;Cu;Kc;Bjn;Cu;Yo;ab:;Sq;Ajp;LEAL	40(R13), R10;BdL;Kv;ac:;Av3;Bee;AfZ;ad:;MOVWLZX	R10, R10;Or;ADDL	$-65534, R10;Wr;MOVL	$1804800, R12;Jp;ae:;Ow;Pd;MOVL	$1804801, R12;Jp;af:;Uy;MOVL	(R9)(R10*1), R13;LEAL	8(R13), R15;AdM;LEAL	4(R13), BX;ADDL	(R9)(BX*1), R15;BfO;JCC	ag;ADDL	$56, R13;Aj9;LEAL	(R13)(R12*4), R12;Eh;Ant;Jp;ag:;Iw;ah:;Aft;Bsp;Aa;Az8;Blb;LEAL	-16(DX), R10;Aa3;ADDL	$-4, DX;As9;MOVL	SI, (R9)(DX*1);Pz;Bg;Ass;MOVL	$1024, CX;MOVL	$1783303, DI;Ab;Ah;Am;Bh;Is;CALL Fn201(SB);Fe;Aa;Jt;Dq;Vp;Dv;Bg;An;Ab;Ah;Be7;Aa;Kl;En;Akj;MOVL	(DX)(R9*1), R15;Bb9;Xe;AhB;AaL;Bk;Xf;ai:;MOVL	(R9)(AX*1), BX;Af2;SHLL	$4, R15;LEAL	(R15)(BX*1), R12;LEAL	-16(R12), R12;Eh;Ano;AeL;JCS	ak;LEAL	36(R12), R13;MOVL	R13, 128(SP);Bjf;Fr;Uo;LEAL	(R15)(BX*1), R15;LEAL	-4(R15), R15;Et;LEAL	1(R10), CX;AnE;Bjh;Aw5;JCC	aj;ADDL	SI, SI;AlP;AvT;Ha;Fv;Ap8;MOVQ	R8, 168(R10);MOVQ	48(R10), R8;CMPL	CX, SI;CMOVLCS	SI, CX;CMPL	CX, $8;MOVL	$8, SI;CMOVLHI	CX, SI;Yg;AgW;MOVQ	40(R10), R8;Hd;MOVQ	(R8)(R9*1), R13;BnM;AiN;Bgh;Tg;AkV;MOVL	R15, 72(SP);MOVL	SI, 56(SP);BmM;Ga;SHLL	$4, CX;Bt;Mp;Ch;Du;Ci;Do;Bct;Hb;AaJ;Zi;MOVL	R10, (R9)(DI*1);AhC;MOVL	(R10)(R9*1), CX;Vb;MOVL	(R11)(R9*1), R13;LEAL	1(CX), R11;AhB;Bk;Ach;Bkn;Nv;Xn;Bb9;Js;Xf;aj:;MOVL	CX, (R9)(R11*1);MOVL	BX, (R9)(AX*1);Avl;SUBL	R13, R12;Eh;Bs2;AcR;LEAL	(R10)(BX*1), R13;LEAL	(R10)(BX*1), CX;Bhd;Dx;MOVL	R15, (R9)(CX*1);BpI;Ax1;Dt;AyG;AfZ;MOVQ	R12, (R9)(R10*1);MOVL	(R9)(R11*1), R15;Xe;AaL;Af2;ak:;Cu;Yp;Or;AcR;ADDL	(R9)(AX*1), R10;LEAL	-16(R10), R13;Ek;ADDL	$-12, R10;Dt;Aj9;Afo;Kx;al:;Or;Mr;Ii;am:;Sq;JCS	an;LEAL	36(R13), R15;AdM;Ds;Ll;Aa;Ao;An;Ge;Or;Kh;Hh;an:;Aa;Ao;An;Or;Kh;Pa;ao:;Aa;Ao;An;Aa4;Kh;Hh;ap:;Gg;Dn;Ae;Ad;aq:;Ac;Gn

TEXT ·Fn259(SB), $112-28
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Dz;Bpo;Dw;Bat;Ah7;Ad1;Dn;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Apo;MOVQ	AX, R9;Aa;a0:;Bns;AkG;BdY;ADDL	(R10)(R11*1), CX;Ah5;Acr;MOVQ	R11, 88(SP);AfU;LEAL	40(BX), R13;MOVL	(R13)(R10*1), R15;MOVL	(R11)(R10*1), DX;Ah9;MOVQ	(R12)(R10*1), R12;MOVQ	R12, 80(SP);Ds;Hx;Au6;Kr;Cy;Ka;Cs;Da;Yh;JLS	ai;Cz;Ct;Alf;MOVQ	8(R9)(DI*1), DI;Fy;Dp;Pw;Aud;MOVL	$164, BX;Ko;Af;Bm;Ag;Bc;MOVQ	32(CX), R10;Bm6;Apo;Nv;Av;Fw;a1:;LEAL	-1(R15), DI;MOVL	DI, (R10)(R13*1);LEAL	36(BX), R13;BrH;LEAL	(R13)(R15*4), R13;LEAL	-4(R13), R13;Ek;MOVL	(R13)(R10*1), BX;a2:;MOVQ	R9, 72(SP);Bar;Bc2;Atg;MOVW	R8, (R10)(DX*1);ADDL	$2, BX;Ai;MOVL	$146, DI;Ab;Ah;Am;Bh;Abp;Nr;LEAL	152(DX), SI;Ui;Bmq;LEAL	148(DX), R9;MOVL	$1, (R8)(R9*1);LEAL	160(DX), R9;MOVL	$0, (R8)(R9*1);Pi;Cu;Pc;LEAL	12(DX), AX;MOVL	$0, (R8)(AX*1);LEAL	4(DX), AX;MOVQ	$0, (R8)(AX*1);MOVQ	80(SP), AX;Bb;Lm;Ix;Hn;a3:;LEAL	31(DX), AX;MOVB	$0, (R8)(AX*1);LEAL	29(DX), AX;MOVW	$0, (R8)(AX*1);LEAL	28(DX), AX;MOVL	l3+20(FP), CX;MOVB	CL, (R8)(AX*1);LEAL	20(DX), AX;BnP;MOVQ	CX, (R8)(AX*1);LEAL	16(DX), AX;MOVL	R10, (R8)(AX*1);LEAL	144(DX), AX;MOVW	$1, (R8)(AX*1);LEAL	4(R10), AX;MOVQ	(R8)(AX*1), AX;LEAL	4(DX), BX;MOVQ	AX, (R8)(BX*1);LEAL	12(R10), AX;Anp;LEAL	12(DX), DI;MOVL	AX, (R8)(DI*1);LEAL	160(R10), AX;Anp;Bae;LEAL	152(R10), R11;Ay2;Bsk;LEAL	156(R10), SI;Bjl;LEAL	156(DX), R10;BsD;Cf;Wp;a4:;As4;AqD;MOVL	SI, (R8)(AX*1);Of;a5:;LEAL	152(DX), R12;Gh;JCC	a6;Eh;Ya;SHLL	$26, CX;SARL	$31, CX;ANDL	$610, CX;ADDL	R11, CX;Br9;Bda;SHRQ	$56, R13;Agn;SHRQ	$40, CX;Bc4;Bpf;MOVQ	R12, R15;SHRQ	$48, R12;Xb;ANDL	$15, CX;Afi;BeI;Jh;a6:;Af5;Bkz;LEAL	45(CX), R13;BqX;BTL	$1, R13;JCC	a7;MOVL	$610, R13;Dj;a7:;LEAL	32(CX), R13;Ans;a8:;Sf;AvK;MOVL	R11, (R8)(R15*1);LEAL	12(CX), R15;BrR;LEAL	20(CX), R15;Ay4;LEAL	16(CX), R12;LEAL	4(CX), R13;Ans;AbO;Aj6;LEAL	24(CX), AX;Anp;ADDL	R15, R9;ADDL	(R8)(R12*1), R13;Ds;And;CMOVLNE	R15, R11;BnY;Gf;Ao4;Qk;Acp;Bkh;a9:;ADDL	R12, (R8)(BX*1);MOVL	(R8)(DI*1), BX;LEAL	8(DX), DI;MOVL	(R8)(DI*1), R12;AvK;ADDL	CX, R12;Eh;Cf;MOVL	$0, CX;CMOVLNE	CX, BX;LEAL	(R11)(BX*1), CX;Dx;Avn;ORQ	R12, CX;MOVQ	CX, (R8)(DI*1);AeM;Ajn;SHRL	$1, R15;Ai6;LEAL	(R15)(SI*1), CX;Br8;Kv;aa:;LEAL	36(R15), CX;Anr;Cf;Kc;Agx;Gd;ab:;LEAL	56(R15), BX;Anq;ac:;LEAL	44(R15), DI;BoU;LEAL	40(R15), R11;Bua;AvM;Ami;ADDL	DI, BX;CMPL	R11, $65534;Aql;Nn;AvM;MOVL	BX, (R8)(R10*1);Cf;Wr;ad:;Ai;Hw;ae:;LEAL	60(R15), CX;Anr;af:;ADDL	CX, AX;Bae;ag:;MOVQ	88(SP), AX;MOVL	DX, (R8)(AX*1);MOVQ	72(SP), AX;Bc;BcR;Bn;ah:;Bt;Ae;Ad;ai:;Ac;Gn

TEXT ·Fn260(SB), $464-44
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Bmp;BsF;MOVLQSX l7+36(FP), R11;Jt;Jd;Dw;Bmk;Gj;Ab;Al;Aj;Ak;Ao;An;Fd;Ea;Aa;a0:;Bns;AkB;MOVL	R8, 132(SP);LEAL	-144(R8), R11;BaT;Ad5;LEAL	-40(R8), R11;MOVL	R11, 364(SP);Dv;LEAL	-28(R8), R12;ADDL	$-40, R8;MOVL	R8, 360(SP);LEAL	1156(BX), R13;MOVL	R13, 356(SP);BrH;LEAL	4(R13), R15;MOVL	(R10)(R15*1), R15;MOVL	R15, 280(SP);MOVL	SI, (R10)(R11*1);Bg;Acv;Ne;Apl;Vo;MOVL	$89, SI;Ab;Ah;Am;Bh;Is;Si;Ak8;Awe;Aa;Cp;Ace;Ann;LEAL	4(R11), R12;Aj5;Bd;El;Lj;ApZ;MOVL	R12, 276(SP);Acu;Zd;ADDL	$28, SI;Gs;Nx;JMP	cn;a1:;MOVL	$10, CX;a2:;AaL;BgK;Afn;Bp;Abw;MOVL	R8, 352(SP);MOVL	CX, 176(SP);Ue;LEAL	1160(R11), R12;AoY;LEAL	1212(R11), R13;Ao1;Ht;Gr;Hh;a3:;Apj;Li;MOVL	280(SP), CX;AmA;ArW;CMOVLHI	CX, AX;MOVL AX, r0+40(FP);Bn;a4:;AsL;AzY;Acm;Ack;Vu;Ain;AaL;Ua;Ace;a5:;AtR;MOVL	R15, 104(SP);BkV;Be;Az;JGE	a6;ApZ;Ab;Al;Aj;Ak;AsL;ApM;AaL;Akf;Ace;Ack;MOVL	104(SP), R15;Ba;Aa;a6:;LEAL	-28(SI), R8;Bl0;Bry;SHLL	$4, DI;LEAL	(DI)(R12*1), R8;LEAL	(DI)(R12*1), R9;AmW;Ce;Cm;BpD;LEAL	12(R11), R11;Eu;AbX;AkS;SUBL	R15, R11;BaR;Qe;AaD;Aws;JCS	a8;Bgr;ArD;Cr;AdI;LEAL	-32(SI), R10;BkQ;ADDL	$-36, SI;Bl3;MOVL	364(SP), SI;AtN;Cb;Bg;MOVL	360(SP), BX;Vo;Ab;Ah;Am;CALL Fn338(SB);Aa;Cp;Xq;ADDL	$1184, SI;MOVL	SI, 344(SP);Bju;Ip;AsB;ADDL	$-48, BX;MOVL	BX, 340(SP);Lh;MOVL	360(SP), DI;App;Ab;Ah;Am;Bh;Is;Si;Awc;Aft;LEAL	1(DX), SI;Aa;Hg;Bd;Ahz;Ard;JHI	a7;AhZ;Ko;Acy;Ahy;Wn;a7:;Apl;SHLL	$4, SI;AsX;ADDL	(DI)(R10*1), SI;LEAL	12(SI), R11;Anl;Nt;Amy;AgQ;Sf;Ko;Acy;Ahy;Wn;a8:;MOVL	R12, 172(SP);MOVL	R9, 268(SP);BlZ;MOVL	(DX)(R10*1), CX;BkG;Ty;MOVQ	SI, 408(SP);Rt;SHLL	$5, R11;BaW;LEAL	52(CX), R8;MOVL	(DX)(R8*1), DI;Cb;Bg;LEAL	(SI)(R11*1), BX;ADDL	$36, CX;Ab;Ah;Am;Bh;Awa;Aa;Cp;Ke;AqB;Aki;NOTL	DI;ADDL	(DX)(SI*1), DI;BdZ;Bd;Ck;Rb;MOVQ	DX, 448(SP);MOVQ	BX, 368(SP);MOVL	SI, 348(SP);MOVQ	408(SP), SI;Zc;BjP;Bgs;LEAL	(SI)(DX*1), CX;AxN;Ab;Ah;Am;Bh;Je;Aa;BcD;MOVQ	368(SP), BX;MOVL	348(SP), SI;a9:;Bgj;MOVL	268(SP), SI;Dd;Aby;AnN;LEAL	-136(CX), DI;MOVL	DI, 348(SP);LEAL	-136(CX), R10;MOVL	R10, 340(SP);MOVL	300(SP), R8;Rf;aa:;AzN;Ai2;AnN;Aok;MOVL	340(SP), R10;ab:;Bme;MOVL	R8, 264(SP);Be;Az;JGE	ac;ApZ;Ab;Al;Aj;Ak;ApM;Aok;AzN;MOVL	340(SP), R10;Ba;Aa;ac:;Vr;BbU;MOVQ	SI, (DX)(DI*1);Cb;Bg;Acl;Hq;Ab;Ah;Am;Ss;Aa;Cp;Bd;Ab6;DECL	SI;Uu;ad:;MOVL	300(SP), SI;Dd;Un;Bdy;ADDQ	DX, DI;Cy;Jj;Ej;Fp;Qz;JLS	av;Fo;Ct;MOVQ	(DI)(R8*1), R9;Btb;Fh;Kt;AbH;Bx;In;Ch;Bm;Ci;Aa;Cp;Bd;ae:;MOVL	108(SP), SI;Bhb;AnH;Mb;Uy;Amu;JHI	af;Ue;Gt;af:;MOVL	R9, 260(SP);Ue;AfB;AfO;Jp;ag:;Sg;Ao9;ah:;MOVL	SI, 228(SP);Aea;Be;Az;JGE	ai;MOVQ	DX, 440(SP);Ab;Al;Aj;Ak;MOVQ	440(SP), DX;AzM;Dq;Aog;Uy;Ue;AfB;AfO;Ba;Aa;ai:;MOVQ	BX, 400(SP);LEAL	96(R11), R15;AdJ;Ds;Rm;LEAL	1292(R11), R15;AdJ;Ds;Uo;aj:;LEAL	132(R11), BX;MOVL	$1782179, CX;MOVL	$39, DI;Ab;Ah;Am;Bh;Je;MOVQ	400(SP), DX;Dv;Aa;Bg;An;Ab;Ah;Be7;Aa;Cp;Bd;AzM;Dq;Aog;Uy;Ue;AfB;AfO;ak:;Acz;SHLL	$4, R8;LEAL	(R8)(R12*1), CX;Bhd;Dx;AyR;LEAL	(R8)(R12*1), DI;AqU;Th;Ah8;LEAL	(R8)(R12*1), R8;BhF;Cm;AdK;Rt;Bu;Mv;MOVL	SI, 256(SP);AaI;Ne;MOVQ	DI, 408(SP);Kx;al:;Bj2;AeF;Aog;Uy;Ue;AfB;AfO;As7;Ax;Ty;Mm;AaI;BnA;am:;MOVL	R8, 224(SP);MOVL	SI, 252(SP);Be;Az;JGE	an;ApZ;Ab;Al;Aj;Ak;AaI;ApM;MOVL	252(SP), SI;BnA;Ba;Aa;an:;Eq;BbU;MOVQ	SI, (DX)(DI*1);Cb;Bg;Acl;Ab;Ah;Am;Ss;Aa;Cp;Dl;AzL;Sv;Te;Aog;Uy;Ue;AfB;AfO;As7;Ax;MOVL	256(SP), SI;ao:;Dd;Yq;Bdy;ADDQ	DX, DI;Cy;Jj;Ej;Fp;Qz;JLS	at;Fo;Ct;MOVQ	(DI)(R8*1), CX;Btb;Fh;AmI;Wt;Bx;In;Ch;Bm;Ci;Aa;Cp;Bd;Aog;Uy;Ue;AfB;AfO;As7;ap:;LEAL	1(R15), SI;Aq2;Lm;Ur;aq:;Yj;Aq2;JHI	a4;MOVL	356(SP), CX;AaC;Gw;MOVL	(DX)(CX*1), R12;AaL;Cg;ar:;Ao9;Gt;as:;Av;Ae;Ad;at:;Ac;au:;Dr;Ae;Ad;av:;Ac;aw:;AtM;Ap0;Af1;MOVL	R10, SI;AsX;ax:;MOVL	R9, 292(SP);Be;Az;JGE	ay;MOVL	SI, 296(SP);MOVQ	DI, 416(SP);Ab;Al;Aj;Ak;MOVL	296(SP), SI;MOVQ	416(SP), DI;Ba;Aa;ay:;Aee;BiX;MOVL	DX, 288(SP);LEAL	4(SI), R8;MOVL	(DI)(R8*1), R8;MOVL	R8, 248(SP);Amc;Aj4;Tp;LEAL	-52(R9), R10;BsC;LEAL	-60(R9), SI;MOVL	SI, 336(SP);Mz;LEAL	-60(R9), BX;MOVL	BX, 332(SP);Aa8;LEAL	1224(CX), R11;LEAL	-48(R9), R12;MOVL	R12, 328(SP);LEAL	-16(R9), R12;BlC;LEAL	1236(CX), R12;MOVL	R12, 320(SP);ADDL	$-56, R9;MOVL	R9, 316(SP);MOVL	R8, (DI)(R9*1);MOVL	DX, (DI)(SI*1);Gv;Js;Ab;Ah;Am;CALL Fn338(SB);Aa;Cp;AzU;Bb1;Ed;LEAL	1244(R8), R9;Ov;AsT;MOVQ	DI, (DX)(R11*1);MOVL	316(SP), DI;Afk;MOVL	(R9)(DX*1), R12;Bj7;BrF;MOVL	336(SP), R15;MOVL	(R15)(DX*1), CX;Aq7;JCC	b1;MOVL	CX, 156(SP);Atp;MOVL	R9, 336(SP);AeC;MOVL	DI, 244(SP);Gm;Tj;AlN;ADDQ	DX, R15;MOVLQSX	(R15), R15;AgN;Gv;Jc;CMPQ	R10, R15;JLS	cl;Jb;SHLQ	$4, R15;BsV;Bti;Fy;Yf;Aha;MOVQ	(R10), CX;Fs;AiJ;Ch;Bm;Ci;Bc;Bv;Fu;Jq;az:;AlQ;ADDQ	DX, R15;MOVLQSX	(R15), R15;AgN;Gv;Jc;CMPQ	R10, R15;AjJ;Jb;SHLQ	$4, R15;BsV;Bti;MOVQ	Ty5(SB), R15;CMPQ	DX, R15;Afe;MOVQ	(R10), SI;Cj;AiJ;Ch;Ap;Ci;Do;Fg;Hb;Cq;Cn;Fx;b0:;MOVL	336(SP), R9;Mi;MOVL	R11, (SI)(R9*1);Akm;Ed;Bj7;Bw;MOVL	244(SP), R9;Nv;AlC;Aa;AzU;Nw;AsT;Kz;b1:;Vk;SHLL	$3, R9;b2:;LEAL	1240(R8), R12;MOVL	DI, (DX)(R12*1);Bp;Oe;ApZ;MOVQ	R10, 400(SP);MOVL	BX, 240(SP);Vs;Ab;Ah;Am;Bh;Je;Aa;ApM;MOVL	240(SP), BX;AzU;Ed;AuD;AsT;Bj7;b3:;MOVL	BX, (DX)(R13*1);MOVBLZX	(DX)(R11*1), R9;Jo;JCS	b4;Brt;ADDL	$40, R9;MOVWLZX	(DX)(R9*1), CX;AsB;Wm;b4:;AsB;LEAL	-15(BX), R9;MOVBLZX	(R9)(DX*1), CX;b5:;MOVL	344(SP), R9;Bi2;AjX;Cs;ADDL	$-8, BX;LEAL	1236(R8), DI;Ix;AfV;Ab;Ah;Am;Bh;Is;Si;Awc;Aa;Cp;Dz;MOVL	324(SP), R10;BbV;AnN;LEAL	-88(CX), R11;AuP;LEAL	-8(CX), R10;BbV;LEAL	-96(CX), R11;AuP;Ax9;Bg;LEAL	-88(CX), DX;LEAL	-96(CX), DI;An;Df;Ab;Ah;Am;Bh;CALL Fn350(SB);Fe;Ay;Bnu;Ei;Bb;Yy;Aa8;LEAL	1228(CX), R10;AyG;MOVL	248(SP), R10;Cu;JEQ	ce;AaL;LEAL	-104(SI), DI;Bk1;LEAL	-104(SI), R11;MOVL	R11, 332(SP);MOVL	288(SP), AX;AjK;b6:;MOVL	64(DX), CX;LEAL	-16(CX), SI;MOVL	SI, 64(DX);Xq;LEAL	1216(SI), DI;Bk1;Ar9;Bu;AgR;MOVL	CX, 160(SP);Ki;Af4;MOVQ	R10, 408(SP);LEAL	-8(CX), R11;MOVL	R11, 324(SP);LEAL	-8(CX), R12;MOVL	R12, 312(SP);Bl;Mr;Ji;b7:;MOVL	212(SP), R15;Bez;AzC;Ki;MOVQ	408(SP), R10;AsT;MOVL	312(SP), R12;Dn;Aet;Ub;BbE;Ay;Xq;b8:;MOVL	R13, 220(SP);MOVL	AX, 212(SP);Be;Az;JGE	b9;MOVQ	R9, 416(SP);Au;Ab;Al;Aj;Ak;Ay;BnB;MOVQ	408(SP), R10;AsT;MOVL	312(SP), R12;Ba;MOVL	212(SP), AX;b9:;Ay7;ADDL	AX, SI;Eq;Aeh;MOVQ	SI, (R9)(R11*1);Gy;Gl;Au;Acl;Nx;Ab;Ah;Am;Ss;Aa;Cp;MOVL	220(SP), SI;Yj;Aku;BiY;Dz;Ard;JHI	b7;AzC;Dn;Aet;Ea;ba:;MOVL	$0, (R9)(DI*1);MOVL	CX, 64(DX);AzU;Aeh;AnN;LEAL	-72(CX), DI;AuY;LEAL	-112(CX), DI;AuY;Gy;Gl;ADDL	$-112, CX;Au;Acl;Ab;Ah;Am;Ss;Aa;Cp;Dl;Ir;LEAL	1224(DI), R8;Afn;LEAL	1212(DI), R10;Ann;Bsg;MOVL	R9, (DX)(R10*1);MOVL	336(SP), R8;MOVQ	(R8)(DX*1), R9;ADDL	$1228, DI;MOVQ	(DI)(DX*1), R10;MOVQ	R10, (DX)(R8*1);MOVQ	R9, (DX)(DI*1);Bkc;BiY;Pf;Bg;MOVL	340(SP), BX;Lh;AzV;App;Ab;Ah;Am;Bh;Is;Si;Awc;Aa;Cp;Bd;bb:;MOVL	292(SP), R9;Ahd;Acd;MOVL	(DX)(R11*1), R12;Aq8;JLS	bc;Vm;AcR;AzX;ADDL	(DX)(R15*1), R10;LEAL	12(R10), CX;AaC;AhZ;Awt;Ade;Wn;bc:;AhZ;bd:;Ak2;Ao0;Ace;Brq;Afm;Xe;Ty;SHLL	$5, SI;MOVL	SI, 340(SP);ADDL	SI, R13;Ek;Afm;Az7;BgI;AsW;AbX;Bt3;Vp;Vt;Qp;CMPL	R9, $65533;JHI	bj;MOVL	R13, 308(SP);MOVL	DI, 120(SP);LEAL	12(R11), SI;Zd;CMPL	SI, R9;JHI	bg;LEAL	24(R11), SI;Zd;Aw7;JHI	bf;LEAL	44(R11), R8;ADDL	$48, R11;AbY;SUBL	SI, R13;LEAL	(R11)(R13*4), R11;Eu;AbX;Amd;ADDL	(DX)(R8*1), R11;AkT;Bt7;Fr;Aar;MOVL	R13, 332(SP);MOVQ	DX, 432(SP);ADDL	$2, R11;Ao9;Gr;Adm;be:;Akw;Le;Aoh;Fi;Md;bf:;LEAL	40(R11), SI;Amb;AbX;IMULL	R13, R11;Amd;ADDL	(DX)(SI*1), R11;LEAL	(R11)(R9*2), R11;Eu;Bt4;Akw;Md;bg:;Cb;Bg;LEAL	-12(DI), SI;Lf;Vo;Vs;Ab;Ah;Am;Bh;Is;CALL Fn215(SB);Aa;Cp;AnL;Axw;AbZ;Ov;Bp;Ag4;Xe;Akw;Lv;Le;Qp;Nu;Aoh;AhZ;Fi;Ma;Ace;Md;bh:;LEAL	-12(R8), R11;AbY;Axj;Axv;Eh;ArP;El;JEQ	bi;Xe;Akw;Lv;Le;Qp;Nu;Aoh;AhZ;Fi;Ma;Ace;Md;bi:;Axj;LEAL	-6(R12), R12;Eh;Bt5;BpV;LEAL	-4(R9), R9;Ce;BqZ;TESTL	$1, R9;MOVL	308(SP), R9;CMOVLNE	R9, R12;Xe;Akw;Lv;Le;Qp;Aoh;AhZ;Xp;Ma;Ace;Nu;Md;bj:;Fi;bk:;Ato;Bo3;MOVL	l7+36(FP), R9;Bp;JEQ	bl;AeP;Adt;Tp;BgS;Rt;Bev;MOVWLZX	(DX)(SI*1), DI;ORL	$4, DI;MOVW	DI, (DX)(SI*1);bl:;Tp;BgS;AyU;MOVL	l6+32(FP), R15;Ds;Aay;St;JHI	bm;MOVL	280(SP), R15;AwT;JCS	bn;bm:;LEAL	44(DI), R13;MOVWLZX	(DX)(R13*1), R15;ORL	$24, R15;MOVW	R15, (DX)(R13*1);MOVL	$65535, R13;bn:;MOVL	R11, 200(SP);LEAL	60(DI), R12;MOVL	l4+24(FP), R15;ADDL	R15, (DX)(R12*1);LEAL	42(DI), R12;MOVW	R13, (DX)(R12*1);MOVQ	(DX)(SI*1), R12;LEAL	-80(R9), R13;Bty;Afl;LEAL	-120(R9), R13;Bty;Cb;Bg;LEAL	-120(R9), DI;Kj;Ix;Ad8;Ab;Ah;Am;Bh;Is;Si;AqR;Aa;Cp;Nf;LEAL	1216(R9), R10;Ann;Bd;Dc;JEQ	br;MOVL	R10, 348(SP);LEAL	1212(R9), R11;MOVL	R11, 344(SP);AaJ;LEAL	-128(DI), R12;MOVL	R12, 336(SP);LEAL	-128(DI), R13;MOVL	R13, 332(SP);Ai;Ix;Yu;bo:;AsO;AeF;AaJ;AsW;Bka;AzW;Af6;Nf;bp:;MOVL	SI, 152(SP);MOVL	CX, 196(SP);Be;Az;JGE	bq;ApZ;Ab;Al;Aj;Ak;AsO;ApM;AsW;Bka;AzW;Ba;Aa;bq:;MOVL	356(SP), R9;Qe;MOVL	(DX)(R11*1), R10;ADDL	CX, R10;Dt;BsN;Btt;Cb;Bg;Gu;Xe;Bbb;Ix;AzJ;Ab;Ah;Am;Bh;Is;Si;AqR;Aa;Cp;AzB;Mb;AsX;Ann;Bd;AeO;JHI	bo;Nf;br:;Azn;Op;Arh;Ag6;AcB;AfS;AkE;AnH;Gt;bs:;Gs;Af7;Aki;bt:;Bl1;Be;Az;JGE	bu;MOVQ	DX, 424(SP);Ab;Al;Aj;Ak;MOVQ	424(SP), DX;Azn;Aki;Na;Nf;Af7;Ba;Aa;bu:;Amu;JEQ	c1;MOVL	356(SP), SI;Bi3;MOVL	DX, 284(SP);As6;MOVL	SI, 124(SP);ADDL	$-16, SI;MOVL	SI, 304(SP);Apj;Gy;Bs;Sd;Dy;Ab;Ah;Am;Bh;CALL Fn336(SB);Fe;Ay;Cd;Ei;Bb;JEQ	c0;Bam;MOVL	284(SP), R8;Lg;Ay9;Aop;Tz;SHLL	$5, R10;Bkb;LEAL	(R9)(R12*1), R13;Ek;Ahw;LEAL	144(R15), CX;Bt0;BpN;Cf;Ajv;MOVL	R9, 144(SP);MOVL	R10, 332(SP);MOVL	DI, 192(SP);MOVQ	R13, 408(SP);LEAL	52(R8), CX;MOVL	CX, 348(SP);AfU;MOVQ	R12, 392(SP);Xf;ADDL	$-8, R11;MOVL	R11, 344(SP);Bj5;Aa7;MOVQ	AX, 384(SP);MOVQ	AX, 376(SP);MOVL	$16, AX;MOVL	AX, 188(SP);Bl;Bal;MOVQ	376(SP), AX;Ut;bv:;Akp;ADDL	$16, CX;MOVQ	384(SP), AX;Akq;Bj5;Bj9;MOVQ	392(SP), R12;MOVQ	408(SP), R13;Agr;MOVL	CX, 188(SP);Ain;MOVL	SI, 136(SP);MOVL	348(SP), CX;BjI;AsW;Nz;Ay;bw:;Be;Az;JGE	bx;BlN;MOVQ	SI, 416(SP);Au;Ab;Al;Aj;Ak;MOVL	348(SP), CX;Ay;MOVQ	416(SP), SI;Bj5;AsW;MOVQ	392(SP), R12;AnR;Ba;MOVQ	384(SP), AX;bx:;Anw;AnB;AhN;LEAL	(R15)(R10*1), R12;LEAL	(R15)(R10*1), R10;Ax1;Dt;Alg;MOVQ	R10, (SI)(R11*1);Ba3;Alg;MOVQ	R10, (SI)(AX*1);Gy;Gl;Au;Gu;Dy;Ab;Ah;Am;Bh;Bfe;Aa;Cp;MOVL	136(SP), SI;Yj;MOVQ	408(SP), R8;Afn;LEAL	144(R9), R10;BdH;Bch;Aq2;JHI	bv;MOVL	148(SP), AX;Akq;MOVL	284(SP), R8;BjI;Bj9;Bkb;Nz;Agr;Ay;Sb;by:;Cr;Lp;Ad0;Bum;Fr;Adx;ADDL	$156, DI;BiZ;BpO;ArF;Ce;BkT;bz:;Gy;Gl;Au;Fj;Xe;Ab;Ah;Am;CALL Fn266(SB);Aa;As;Bd;AhF;Cv;Ea;c0:;Ab2;MOVL	R8, 64(DX);Ag8;Au;Aki;Na;Nf;Af7;Bw;Azn;c1:;Adb;CMPL	DI, R8;JNE	bt;AcB;AfS;AkE;AnH;Gt;c2:;AnH;Mb;Au;Ue;AfS;Bw;AkE;Gt;c3:;MOVL	R15, 236(SP);Aie;Be;Az;JGE	c4;Ab;Al;Aj;Ak;Xe;AcH;Acj;AnK;Qp;Ace;Kg;Nu;AzW;Bj1;Ba;Aa;c4:;LEAL	2(R11), R8;MOVWLZX	(R8)(DX*1), R8;Bu;JEQ	c5;MOVL	R8, 312(SP);LEAL	(R8)(R8*1), SI;Bmf;Ii;JMP	c8;c5:;Amb;c6:;Arm;CMPL	R13, R15;JNE	c3;Akw;Le;Aoh;AhZ;Fi;Md;c7:;Xe;c8:;Be;Az;JGE	c9;MOVL	R10, 204(SP);Ab;Al;Aj;Ak;AcH;MOVL	232(SP), SI;AnK;MOVL	312(SP), R8;Qp;AsP;Kg;Nu;AzW;Bj1;Ba;Aa;c9:;BpJ;AxO;Dx;MOVWLZX	(CX)(DX*1), CX;CMPL	R9, CX;JEQ	ca;ADDL	$2, R10;Aq2;AjN;LEAL	(R11)(R8*2), R11;AjV;Xe;Acj;Ace;JMP	c6;ca:;Js;MOVWLZX	(CX)(DX*1), R11;Xe;Akw;Le;Ace;Aoh;AhZ;Md;cb:;MOVL	208(SP), R8;Ai2;Aa8;Aku;MOVL	332(SP), R11;Aa7;Aet;BbD;Ay;AaL;cc:;MOVL	R10, 216(SP);MOVL	AX, 208(SP);Be;Az;JGE	cd;MOVQ	R9, 416(SP);Au;Ab;Al;Aj;Ak;Ay;Aku;BnB;MOVL	332(SP), R11;Ba;MOVL	208(SP), AX;cd:;Ah2;Aeh;AuY;Gy;Gl;Au;Acl;Js;Ab;Ah;Am;Ss;Aa;Cp;Bd;MOVL	216(SP), SI;DECL	SI;JNE	cb;Aa8;Aet;Ea;ce:;MOVL	288(SP), R10;Cu;JNE	cf;Au;Yb;Ta;cf:;Bdz;Fk;At;AdB;AlB;AuE;Es;JLS	ch;AuB;Aq;Apv;ApW;Fh;Gx;Ag9;Pm;Au;Kj;Bw;Ch;Bm;Ci;Aa;Cp;Bd;Ta;cg:;Ae;Ad;ch:;Ac;ci:;Au;AcK;Ae;Ad;cj:;Ac;ck:;Au;Ae;Ad;cl:;Ac;cm:;ADDL	$32, SI;Ad8;cn:;Be;Az;JGE	co;BaZ;BlX;MOVL	SI, 272(SP);Ab;Al;Aj;Ak;MOVL	276(SP), CX;ApM;MOVL	272(SP), SI;AaQ;Ace;AsN;Ba;Aa;co:;Apl;AbZ;AgL;Avi;Zb;LEAL	(R9)(R8*1), R11;AgM;JNE	cm;LEAL	(R9)(R8*1), SI;LEAL	10(SI), SI;Xo;Ga;Fw

TEXT ·Fn263(SB), $240-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Ad1;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;Kl;AfJ;BaM;LEAL	-96(R10), R11;BaU;Ad5;Pl;MOVQ	(R11)(R9*1), R11;LEAL	-56(R10), R12;Dv;LEAL	-56(R10), DI;LEAL	1156(BX), R10;BaN;MOVL	(R10)(R9*1), BX;MOVQ	R11, (R9)(R12*1);Bg;Ix;Qc;Ab;Ah;Am;Bh;Is;Si;AqR;Aa;Cp;AfC;MOVL	(R9)(DX*1), CX;Ip;Azy;ADDL	$-12, BX;Fn;MOVL	$90, SI;Gs;Lg;Ab;Ah;Am;Bh;Is;Si;Ak8;Awe;Aa;Cp;Np;LEAL	-8(CX), R9;Ay6;Bd;Cu;Lj;AtW;Hr;LEAL	1204(R10), R11;AtC;LEAL	1160(R10), R12;AoY;Mr;Hn;a1:;An5;Rt;MOVL	SI, 132(SP);LEAL	-12(CX), R8;AaD;ADDL	$12, R8;AdK;AtP;Apl;MOVQ	R9, 208(SP);Qe;AlY;Bbm;LEAL	52(SI), R10;MOVL	(R10)(DX*1), DI;Cb;Bg;LEAL	(R8)(R9*1), BX;LEAL	36(SI), CX;Ab;Ah;Am;Bh;Awa;Aa;Cp;AaL;AqB;AnT;NOTL	DI;ADDL	(DX)(SI*1), DI;BdZ;En;Ck;Yk;Bc0;AuV;MOVL	SI, 176(SP);AiA;Zc;MOVL	144(SP), SI;Bgs;LEAL	(SI)(DX*1), CX;AxN;Ab;Ah;Am;Bh;Je;Aa;Ael;MOVL	176(SP), SI;Wb;a2:;Bgj;AzG;AaC;Aw;SHLL	$5, BX;ADDL	(DX)(CX*1), BX;LEAL	28(BX), CX;MOVL	$2, (DX)(CX*1);Np;Ati;Ej;Bn;a3:;Vn;Acm;a4:;Ao1;Bc0;Be;Az;Ajy;Ab;Al;Aj;Ak;Np;Ael;Rx;Hr;AfR;Ack;Ba;Aa;a5:;LEAL	-12(CX), R15;Ao6;Bo5;ADDL	(DX)(R15*1), R13;Af0;Bmy;LEAL	-24(CX), DI;MOVQ	R15, (DX)(DI*1);AvF;Afm;LEAL	-16(CX), R15;MOVL	R13, (DX)(R15*1);LEAL	-32(CX), R13;AtI;MOVQ	$0, (DX)(R13*1);LEAL	-20(CX), R8;Bry;El;Wq;Ht;Kb;a6:;BkZ;MOVL	R15, 164(SP);Bbn;Blv;Aqp;Bi1;BlL;ADDL	$-8, R12;Fm;Oa;ADDL	$-40, CX;MOVL	CX, 156(SP);Dj;a7:;ADDL	$-8, R12;Akn;a8:;AtS;Blu;Be;Az;JGE	a9;Ab;Al;Aj;Ak;Akm;Ael;Tw;Ab7;Uz;Hr;AfR;AhD;AfO;Ako;Ba;Aa;a9:;LEAL	(R13)(R12*1), R8;Cm;MOVQ	(DX)(R8*1), R8;MOVQ	R8, (DX)(CX*1);Aag;JCS	aa;LEAL	44(R8), DI;BqH;BTL	$2, DI;JCC	ac;Ab7;Rf;aa:;BTL	$3, R8;JCC	af;ab:;Mb;Rk;Nj;ac:;LEAL	36(R8), DI;AdI;MOVL	DI, 104(SP);AeC;SUBL	DI, R8;Azl;Ck;Aby;Aea;Ad0;Ig;ad:;Ab7;Afv;Bax;BlV;Kd;Bk2;Gs;Ab7;Of;ae:;Np;Rx;Ab9;Ht;Kb;af:;Gs;Afx;MOVL	R8, 116(SP);BnS;Bl;Bah;Cl;Bap;Gs;MOVQ	224(SP), AX;ag:;Bbl;Asu;LEAL	(R8)(R11*1), SI;LEAL	-1(SI), SI;At0;AdJ;BfY;JCC	aj;AlX;Fr;Pw;Bdx;ADDQ	DX, R13;Ala;Cb;Bg;MOVQ	48(AX), DX;CMPQ	DX, R13;AjE;MOVQ	40(AX), DX;Al1;MOVQ	(R13)(DX*1), BX;MOVQ	8(R13)(DX*1), DX;Boz;CMPQ	BX, R13;Ol;Bx;In;Ch;Bm;Ci;Bc;Bv;Fu;Kw;ah:;AlP;BeO;Apr;Cb;Bg;MOVQ	48(AX), DX;CMPQ	DX, R10;JLS	au;MOVQ	40(AX), DX;Aqs;MOVQ	(R10)(DX*1), BX;MOVQ	8(R10)(DX*1), DX;MOVQ	Ty5(SB), R10;CMPQ	BX, R10;Nm;Vy;Aik;Ga;Ch;Du;Ci;Do;Fg;Hb;Cq;Cn;Fx;ai:;AsI;AfS;Ad3;Akm;Ahz;Uz;Hr;Asu;AhD;Bw;Acp;Dm;Aa;Aoz;Ab7;aj:;MOVQ	BX, 184(SP);AkW;Bc0;Ain;Oa;AeO;AjC;Bp5;SHLL	$3, R9;Bp;Uo;SUBL	R15, R8;LEAL	(R13)(R8*8), BX;LEAL	-8(BX), BX;LEAL	(R12)(R13*1), CX;ArB;Vs;Ab;Ah;Am;Bh;Je;Aa;Akm;Ael;Bm9;Aoz;Ab7;Ahz;Hr;AhD;Ux;ak:;Qk;Bp;Pe;Aqq;LEAL	(R13)(R12*1), R9;Asr;Dc;Te;Bu;Sx;Gu;Ai;Lv;Ab;Ah;Am;Bh;Abp;Aa;Akm;Ael;Bm9;Aoz;Ab7;Hr;Ux;Kx;al:;Bu;Sx;Gu;Js;Lv;Ab;Ah;Am;Bh;Je;Aa;Akm;Ael;Bm9;Aoz;Ab7;Hr;Ux;am:;MOVL	R13, (DX)(DI*1);Zh;MOVL	SI, (DX)(R9*1);MOVBLZX	(DX)(CX*1), R9;Jo;JCS	an;Asb;LEAL	40(R9), R11;Aqd;Vd;Mw;an:;Vd;LEAL	-39(DI), R12;Asb;MOVBLZX	(DX)(R12*1), R11;ao:;AvC;MOVWLZX	(DX)(R9*1), SI;LEAL	1184(R10), R9;MOVL	(DX)(R9*1), R8;Cb;Bg;LEAL	-48(DI), BX;ADDL	$-24, DI;Js;Ab;Ah;Am;Bh;Is;Si;Awc;Aa;Cp;Dz;Np;LEAL	-48(CX), R10;BbV;MOVQ	R10, 192(SP);An3;AuP;AsH;BbV;LEAL	-64(CX), R11;AuP;Ax9;Bg;ADDL	$-64, CX;Acl;Ab;Ah;Am;Ss;Aa;Cp;Bd;Np;Tw;Rx;Hr;AfR;Ab9;Apz;ap:;LEAL	1296(R10), R12;INCL	(DX)(R12*1);LEAL	1204(R10), R12;Ase;El;Up;MOVQ	DI, 200(SP);Acu;Ap4;BbU;LEAL	-72(CX), R8;Bdo;MOVQ	(DX)(R13*1), SI;LEAL	-80(CX), R8;Bdo;Cb;Bg;LEAL	-72(CX), DX;LEAL	-80(CX), DI;Kj;Df;Ab;Ah;Am;Bh;CALL Fn350(SB);Fe;Ay;Cd;Lx;Bb;Th;BjQ;BbQ;Np;LEAL	-88(CX), R9;BnZ;LEAQ	-1(R8), SI;Gl;ADDL	$-88, CX;Au;Acl;Ab;Ah;Am;Ss;Aa;Cp;Dl;Np;Rx;Hr;AfR;Ax;Tw;Pb;aq:;MOVQ	208(SP), DI;BbQ;AsC;Lu;BnZ;LEAQ	-1(R8), SI;Gl;Au;Acl;Ab;Ah;Am;Ss;Aa;Cp;Bd;Np;Tw;Bne;Rx;Hr;AfR;ar:;Aa6;MOVQ	DI, (DX)(R12*1);as:;LEAL	1(SI), R12;MOVL	(DX)(R9*1), R13;Aje;JHI	a3;Oz;at:;Mn;Ma;Ae;Ad;au:;Ac;av:;Mn;Bc9;Ae;Ad;aw:;Ac;ax:;Ai2;Tw;ay:;Be;Az;JGE	az;AoI;Bbo;Ab;Al;Aj;Ak;Akm;Ael;AsE;AfN;Uz;Hr;AfR;AhD;AnG;Ako;Ba;Aa;az:;Vr;Rt;Jx;JCS	b0;Eq;INCL	(DX)(SI*1);b0:;Sv;Wu;Zg;MOVL	(DX)(R11*1), DI;AsK;Bru;Ao5;Bax;BbE;Aou;MOVL	SI, 100(SP);Ix;Ak5;Nw;Of

TEXT ·Fn269(SB), $400-28
Dh;Dg;Dk;Ee;Fl;Aiw;AcT;Dw;Qu;Ab;Al;Aj;Ak;Ao;An;Bk;Abg;Aa;a0:;MOVQ	32(AX), R13;Bkl;LEAL	-16(R15), DX;Ats;LEAL	1156(BX), DX;Brw;LEAL	4(SI), R8;MOVL	(R8)(R13*1), R8;Awu;JCC	a1;MOVL	R15, 148(SP);MOVL	DX, 308(SP);MOVL	R8, 248(SP);Ahc;AtR;Af2;Gr;Fi;Hn;a1:;Ai;a2:;MOVL	R15, 64(AX);Aeu;Aaf;Hz;Cx;Bn;a3:;AaT;Jg;Pk;Bk;Afu;Qi;Ao5;AkH;Hp;AlK;Aij;Aa;Alz;An;a4:;Bbf;MOVL	R8, 180(SP);MOVL	R11, 244(SP);MOVL	CX, 140(SP);Abu;AcT;Ajy;MOVQ	R13, 360(SP);MOVL	SI, 184(SP);Qu;Ab;Al;Aj;Ak;Np;AdT;An;AhM;Bk;AdQ;Afu;Qi;AaT;MOVQ	360(SP), R13;Abg;Aa;a5:;MOVL	248(SP), R15;Awt;JLS	af;Ao9;Iq;a6:;Au;AdT;Bk;AdQ;Afu;Qi;AaT;Sf;AlK;MOVL	248(SP), SI;Alz;An;a7:;MOVL	R15, 268(SP);Abu;AcT;JGE	a8;Bc8;Qu;Ab;Al;Aj;Ak;Np;AdT;Alr;MOVL	268(SP), R15;Abg;Aa;a8:;BrF;MOVL	BX, 264(SP);Az8;MOVL	DX, 144(SP);ADDL	$-16, DX;Atr;Ats;Am1;Bg;Ne;Zk;Ab;Ah;Am;Bh;CALL Fn336(SB);Fe;Ay;Cd;Ei;Bb;Un;MOVL	AX, 176(SP);AzN;Lg;Ay9;MOVL	268(SP), R10;Tz;SHLL	$5, R10;Np;Xo;SHLL	$5, R12;ADDL	R9, R12;Eh;Bjv;LEAL	144(R13), R15;BdJ;BpN;Ds;Ym;Bl8;MOVL	R10, 304(SP);MOVL	DI, 240(SP);MOVQ	R12, 352(SP);LEAL	52(R8), R15;MOVL	R15, 300(SP);Pl;MOVQ	R11, 344(SP);Ab5;ADDL	$-8, R8;MOVL	R8, 296(SP);Ahy;Zl;BnT;MOVQ	AX, 320(SP);MOVL	$16, AX;MOVL	AX, 236(SP);Bl;MOVL	AX, 164(SP);MOVQ	320(SP), AX;If;a9:;MOVL	236(SP), CX;ADDL	$16, CX;MOVQ	336(SP), AX;MOVL	240(SP), DI;MOVL	296(SP), R8;AzQ;MOVQ	352(SP), R12;Bj4;Agr;MOVL	CX, 236(SP);AtY;Bme;Np;Ahy;Bnw;Nz;Ay;aa:;Be;Az;JGE	ab;Ba7;MOVQ	SI, 384(SP);Au;Ab;Al;Aj;Ak;Ay;MOVQ	384(SP), SI;MOVL	296(SP), R8;Ahy;Bnw;AaO;Bj4;Ba;MOVQ	336(SP), AX;ab:;MOVL	(SI)(R15*1), DI;MOVL	(SI)(R11*1), R10;MOVL	236(SP), R11;LEAL	(R13)(R11*1), R12;LEAL	(R13)(R11*1), R11;LEAL	8(R11), R11;Eu;BmT;MOVQ	R11, (SI)(R8*1);BlD;BmX;MOVQ	R8, (SI)(AX*1);Gy;Gl;Au;Kj;Gf;Ab;Ah;Am;Bh;Bfe;Aa;Cp;Ab6;Yj;MOVQ	352(SP), R8;Afn;LEAL	144(R9), R10;BdH;Bch;Aq2;JHI	a9;BjR;Np;MOVL	240(SP), DI;AzN;Aca;AzQ;Nz;Agr;Ay;MOVL	268(SP), R11;ac:;Cr;Lp;AfU;BdO;El;Nl;ADDL	$156, DI;BiZ;BpO;ArF;Ce;BkT;ad:;Gy;Gl;Au;Fj;Ab;Ah;Am;CALL Fn266(SB);Aa;As;Bd;MOVL	176(SP), DX;Cv;Ea;ae:;BjH;MOVL	R12, 64(DX);Ws;MOVL	268(SP), R12;Ku;Np;CMPL	CX, R12;Wq;MOVL	308(SP), R15;MOVL	(SI)(R15*1), AX;Bbg;Bk;AdQ;Afu;Qi;AaT;MOVL	248(SP), R15;AlK;Alz;Ah2;An;af:;LEAL	1196(BX), AX;MOVL	AX, 300(SP);MOVL	$0, (R13)(AX*1);Ck;Lm;LEAL	1184(BX), AX;AyY;ADDL	$12, AX;MOVL	(AX)(R13*1), AX;Kd;AoD;Akt;ag:;MOVWLZX	R9, R9;Ajb;Ajq;Ub;Aef;Ds;Lk;ah:;MOVL	R9, 212(SP);Eq;Bjg;BdY;MOVL	CX, 304(SP);ADDL	CX, SI;Eq;Bjg;MOVWLZX	(R13)(SI*1), SI;MOVL	SI, 292(SP);Gr;Rg;ai:;MOVL	140(SP), AX;Pj;aj:;MOVL	308(SP), DI;Ahv;LEAL	4(R12), R13;Asm;Bfq;JCS	a3;Au;AhG;Alz;Fw;ak:;AdQ;Ne;MOVL	304(SP), CX;al:;MOVL	R15, 228(SP);MOVL	DI, 232(SP);Bc8;Abu;AcT;JGE	am;Aa;Qu;Ab;Al;Aj;Ak;AdT;An;AsS;Aod;Akr;Qi;AaT;Alr;MOVL	228(SP), R15;Abg;Akt;am:;LEAL	1184(BX), CX;MOVWLZX	DI, R8;Bjc;CMPL	R8, $65534;JCC	ao;LEAL	24(CX), DX;BrG;CMPL	DX, SI;Adi;LEAL	40(CX), DX;LEAL	4(CX), R11;BrI;IMULL	SI, R11;Amd;ADDL	(R13)(DX*1), R11;LEAL	(R11)(R8*2), DX;Eg;Bt6;JMP	bv;an:;LEAL	44(CX), R11;LEAL	48(CX), AX;AyY;SUBL	DX, SI;LEAL	(AX)(SI*4), AX;He;AyY;ADDL	AX, AX;ADDL	(R13)(R11*1), AX;Nd;Bt6;Cv;Ajs;MOVL	DX, 288(SP);BkJ;MOVL	R8, 224(SP);ADDL	$2, AX;Ao9;Gr;Ae5;ao:;LEAL	-4(R10), CX;MOVB	$0, (R13)(CX*1);BgX;MOVL	$0, (R13)(CX*1);Ai;ap:;LEAL	-12(R10), R8;Cm;MOVL	CX, (R13)(R8*1);BgX;BrE;Bu;Ade;MOVL	CX, 296(SP);De;Ur;aq:;AsS;Akr;AaT;ar:;BlV;BlM;MOVL	DX, 196(SP);Bc8;Abu;AcT;JGE	as;Aa;Qu;Ab;Al;Aj;Ak;Aks;An9;An;Aod;AaF;Qi;Alr;Asy;Abg;Akt;as:;LEAL	-12(R10), R11;BrI;Bgy;LEAL	(R11)(DX*8), R9;AmW;Ce;Amh;Eq;BqP;MOVWQSX	(R9), R9;Dd;AeY;Abt;Nm;Bgy;LEAL	1(SI), SI;Eq;BqP;Dd;Aaq;MOVL	R9, 288(SP);MOVL	SI, 284(SP);LEAL	(R11)(DX*8), DI;LEAL	6(DI), DI;Cr;LEAL	(R11)(DX*8), R11;LEAL	2(R11), R11;Eu;LEAL	1192(BX), R8;MOVL	R8, 280(SP);MOVL	(R13)(AX*1), R10;MOVWLZX	(R13)(DI*1), DI;MOVW	DI, 90(SP);Bt8;MOVW	R11, 88(SP);MOVL	(R13)(R8*1), DX;Cu;AgT;MOVL	DX, 260(SP);MOVL	R10, 256(SP);Adj;at:;CMPL	SI, $3;Ol;au:;TESTL	$257, R9;Aql;Nn;ORL	SI, R15;av:;Wk;CMPL	R8, DX;JHI	aq;AdT;AsS;Akr;AaT;aw:;LEAL	1(DI), CX;MOVWLZX	CX, DI;Ajb;JCS	ak;MOVL	(R13)(AX*1), CX;Cf;Wu;ArW;Rj;ax:;MOVL	R15, 276(SP);LEAL	1192(BX), CX;MOVL	CX, 296(SP);MOVL	$12, SI;Ht;Ky;ay:;MOVL	188(SP), SI;ADDL	$16, SI;Ub;Aks;AdT;Qi;AaT;MOVL	276(SP), R15;Bbb;MOVQ	R12, R13;Alz;An;az:;MOVL	DI, 216(SP);MOVL	SI, 188(SP);Abu;AcT;JGE	b0;Bc8;Aa;Qu;Ab;Al;Aj;Ak;Aks;An;MOVL	188(SP), SI;Alr;Abg;b0:;MOVL	(R13)(CX*1), DX;LEAL	(SI)(DX*1), R15;LEAL	(SI)(DX*1), AX;LEAL	-8(AX), AX;He;MOVWLZX	(R13)(AX*1), DI;LEAL	(SI)(DX*1), AX;LEAL	-12(AX), AX;He;AyY;LEAL	(SI)(DX*1), DX;BgO;Eg;MOVL	(R13)(DX*1), R8;Bbg;MOVWLZX	(R13)(DX*1), R9;Am1;Au5;MOVQ	DX, 168(R12);Np;Ah2;Xc;Fi;Gk;Ab;Ah;Am;Bh;Is;Si;Ak8;MOVL R10, 32(SP);MOVL R11, 36(SP);CALL ·Fn260(SB);MOVLQSX 40(SP), AX;Ay;MOVQ	32(DX), R12;MOVL	216(SP), R13;AgO;Bj4;MOVL	(R15)(R12*1), CX;Ei;AqU;JHI	ay;AdT;Qi;AaT;MOVL	276(SP), R15;MOVQ	R12, R13;Alz;An;b1:;AeM;JCC	b2;Aoe;Np;AdQ;Aef;Tl;AbE;b2:;Bfo;Rn;Aef;Ds;Aoe;Np;AdQ;Lk;b3:;BfK;JLS	b9;Aef;Ds;Aoe;Np;AdQ;b4:;AbA;BrG;MOVL	DX, 128(SP);Se;MOVQ	SI, 352(SP);Bjg;BdY;MOVL	CX, 152(SP);LEAL	52(DX), R8;BrJ;Ax8;Aa;Ej;LEAL	(SI)(CX*1), BX;LEAL	36(DX), CX;Ab;Ah;Am;Bh;Awa;Aa;Cp;BjC;AqB;Vd;Mm;NOTL	R8;ADDL	(DX)(SI*1), R8;AlY;Dz;Bu;Pu;MOVQ	DX, 376(SP);MOVQ	R9, 312(SP);MOVL	SI, 300(SP);MOVQ	352(SP), SI;Zc;MOVL	152(SP), SI;Bgs;LEAL	(DX)(SI*1), CX;AxN;Lv;Ab;Ah;Am;Bh;Je;Aa;MOVQ	376(SP), DX;MOVL	300(SP), SI;Vd;MOVQ	312(SP), R9;b5:;Bgj;Aoe;Cj;An;AdQ;Qi;AaT;Aef;MOVQ	R9, R12;MOVQ	DX, R13;AdT;b6:;AkE;b7:;Fn;AqW;Ae0;LEAL	1(CX), R8;b8:;Ay;Aa7;Qu;Ga;Bdc;Uq;b9:;MOVL	(R13)(DX*1), CX;AnR;Awn;AbC;Baq;Ty;MOVQ	SI, 352(SP);MOVL	(R13)(SI*1), R8;Bbn;SHLL	$5, AX;Ban;AzQ;LEAL	(R8)(R10*1), DI;AmU;Cr;MOVL	(R13)(DI*1), SI;Bgp;MOVL	BX, 116(SP);LEAL	(R8)(R10*1), R11;Dd;AgR;LEAL	(AX)(R8*1), DX;LEAL	4(DX), DX;Eg;MOVL	(R13)(DX*1), R15;Ds;Adq;MOVL	SI, (R13)(DX*1);MOVL	$0, (R13)(DI*1);ba:;BkK;Bln;LEAL	52(CX), DX;MOVL	(R13)(DX*1), DI;Am1;Aa;Bg;ADDL	$36, CX;Lf;Ab;Ah;Am;Bh;Awa;Aa;Cp;MOVL	160(SP), SI;BjK;LEAL	(R8)(SI*1), R9;LEAL	24(R9), R9;Ce;MOVQ	(R9)(DX*1), R9;AzQ;LEAL	(SI)(R10*1), R11;LEAL	24(R11), R11;Eu;LEAL	(R8)(SI*1), R12;LEAL	16(R12), R12;Eh;LEAL	(SI)(R10*1), R13;Bhm;Ek;LEAL	(R8)(SI*1), R15;LEAL	8(R15), R15;Et;LEAL	(SI)(R10*1), SI;Bh4;Eq;AhA;Dt;Dy;Azv;Cm;Fj;Akk;AqA;Aco;NOTL	DI;MOVQ	168(AX), AX;MOVQ	R9, (DX)(R11*1);MOVQ	(R12)(DX*1), R9;MOVQ	R9, (DX)(R13*1);MOVQ	(R15)(DX*1), R9;MOVQ	R9, (DX)(SI*1);MOVQ	(R10)(DX*1), SI;MOVQ	SI, (DX)(BX*1);ADDL	(DX)(R8*1), DI;BdZ;Ck;AgS;MOVQ	DX, 368(SP);MOVQ	AX, 328(SP);BlZ;MOVQ	352(SP), SI;Zc;LEAL	(DX)(CX*1), BX;LEAL	(DX)(CX*1), CX;AxN;Aa;Ab;Ah;Am;Bh;Je;MOVQ	328(SP), AX;MOVQ	368(SP), DX;MOVL	300(SP), R8;bb:;DECL	(DX)(R8*1);An;Qi;AaT;AnR;Abg;MOVQ	DX, R13;AdT;bc:;Ay;Bdc;Ub;Qu;Pj;Uq;bd:;ADDL	$16, DX;Aks;be:;Abu;AcT;JGE	bf;Atw;MOVL	DX, 252(SP);Aa;Qu;Ab;Al;Aj;Ak;MOVL	252(SP), DX;An;MOVL	284(SP), SI;MOVWLZX	90(SP), DI;AzO;MOVL	288(SP), R9;Kf;MOVWLZX	88(SP), R11;Alr;Asy;Abg;Akt;bf:;LEAL	4(DX), CX;Dx;MOVWLZX	(R13)(CX*1), CX;Aws;AbI;Df;Bjc;CMPL	CX, SI;JEQ	bl;bg:;Wj;Aaw;Aks;MOVL	260(SP), DX;MOVL	256(SP), R10;bh:;LEAL	1(R10), R15;ADDL	$1200, BX;MOVL	BX, 272(SP);MOVL	(R13)(BX*1), BX;CMPL	BX, R15;JCC	bk;LEAL	(BX)(BX*1), R10;AwW;CMOVLCS	R10, R15;AwU;MOVL	$8, BX;CMOVLHI	R15, BX;MOVL	BX, 192(SP);Ah4;AcR;Cv;AbJ;AlN;ADDQ	R15, R13;Ala;Abu;Bdw;MOVQ	R12, 168(R15);MOVQ	48(R15), R12;Axd;JLS	bp;MOVQ	40(R15), R12;Al1;MOVQ	(R13)(R12*1), DX;BcL;Boz;CMPQ	DX, R13;Ae9;MOVQ	(R12), CX;Io;Kj;AlF;ADJSP $-48;Bm;ADJSP $48;Bc;Bv;Ff;Aau;bi:;AlQ;ADDQ	R15, R13;Ala;Abu;Bdw;MOVQ	R12, 168(R15);MOVQ	48(R15), R12;Axd;JLS	bn;MOVQ	40(R15), R12;Al1;MOVQ	(R13)(R12*1), CX;BcL;MOVQ	Ty5(SB), R13;CMPQ	CX, R13;Aay;BbY;Io;Sd;Hq;AlF;ADJSP $-48;Ap;ADJSP $48;Do;Fg;Po;Cq;Cn;bj:;MOVL	272(SP), DX;Akq;AkI;MOVL	300(SP), DX;MOVL	(SI)(DX*1), R15;LEAL	1(R15), DI;Aks;AzO;MOVL	288(SP), R9;MOVWLZX	88(SP), R11;AlK;Nd;Af2;Alz;Akt;MOVL	284(SP), SI;Atq;MOVWLZX	90(SP), DI;bk:;MOVL	R15, (R13)(AX*1);MOVL	DX, (R13)(R8*1);AcR;LEAL	(DX)(R10*1), BX;Bgt;LEAL	14(R8), R8;Cm;BtU;Bgt;LEAL	8(R8), R8;Cm;MOVL	R9, (R13)(R8*1);Bgt;LEAL	6(R8), R8;Cm;BtU;Fz;MOVL	SI, (R13)(BX*1);LEAL	(R10)(DX*1), BX;LEAL	12(BX), BX;Fz;MOVW	DI, (R13)(BX*1);LEAL	(R10)(DX*1), DX;LEAL	4(DX), DX;Eg;MOVW	R11, (R13)(DX*1);BrE;An9;An;Aod;Qi;Asy;Ri;bl:;Aks;An9;Aod;Qi;AaF;Ri;bm:;Av;Bc9;Ae;Ad;bn:;Ac;bo:;Au;Bc9;Ae;Ad;bp:;Ac;bq:;MOVL	R15, 208(SP);AoB;Abu;AcT;JGE	br;Aa;Qu;Ab;Al;Aj;Ak;AnM;MOVL	288(SP), DX;An;AzM;Aod;Aoc;Akr;Qi;Alr;MOVL	208(SP), R15;Abg;Akd;br:;LEAL	2(AX), R11;Bt8;Dc;AbD;MOVL	R11, 284(SP);BpR;MOVL	BX, 204(SP);Gr;JMP	bx;bs:;ADDL	$4, AX;bt:;Arm;Aq0;Adu;At1;bu:;Akt;AsS;De;bv:;ADDL	$52, CX;Bjc;LEAL	(CX)(DX*8), R8;Cm;BqO;LEAL	-8(R10), R11;MOVL	R8, (R13)(R11*1);LEAL	(CX)(DX*8), R8;LEAL	1(R8), R8;Cm;BqO;LEAL	-4(R10), R11;MOVB	R8B, (R13)(R11*1);LEAL	(CX)(DX*8), CX;ArB;AdT;AaT;Kb;bw:;Akr;bx:;Abu;AcT;JGE	by;MOVL	R15, 220(SP);Aa;Qu;Ab;Al;Aj;Ak;AnM;MOVL	288(SP), DX;MOVL	204(SP), BX;AzM;Aod;Aoc;Qi;MOVL	284(SP), R11;Alr;MOVL	220(SP), R15;Abg;Akd;by:;LEAL	(R15)(AX*1), R9;AmW;Ce;MOVWLZX	(R13)(R9*1), R9;Abs;Ajw;ADDL	$2, R15;CMPL	R15, BX;Adw;LEAL	(AX)(R11*2), AX;LEAL	4(AX), AX;An;Akr;MOVL	208(SP), R15;Ae6;bz:;He;MOVWLZX	(R13)(AX*1), DX;Akt;An;AsS;Akr;MOVL	228(SP), R15;JMP	bv

TEXT ·Fn273(SB), $248-24
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Bat;Ah7;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;AfJ;LEAL	-48(R10), R11;Ad5;LEAL	4(SI), R12;MOVL	BX, R13;BsU;LEAL	-8(R10), R15;MOVL	(R12)(R9*1), DX;BtB;Cf;Lj;AkP;Aid;MOVL	R12, 196(SP);Att;BlQ;LEAL	40(R13), BX;BoW;MOVL	BX, 188(SP);Apk;MOVQ	R11, 224(SP);LEAL	8(SI), DI;MOVL	DI, 184(SP);ADDL	$-4, R10;BaN;Cg;a1:;Aa3;Ej;Bn;a2:;Aa;Lt;Vo;AlK;Fd;a3:;Ah6;Fv;Ob;JGE	a4;MOVQ	R9, 232(SP);MOVL	R13, 148(SP);Bq;Ab;Al;Aj;Ak;Pj;Lt;MOVL	188(SP), BX;Fd;An6;Aux;BjT;MOVQ	224(SP), R11;AzI;MOVL	148(SP), R13;Ry;Qs;a4:;Ao2;Aj8;CMPL	AX, $1;JHI	af;LEAL	36(R13), AX;Aj8;CMPL	AX, $2;JCS	af;Avk;SUBL	AX, R13;Ek;MOVQ	(R9)(R13*1), AX;AqP;JCS	af;LEAL	36(AX), SI;MOVL	(R9)(SI*1), DX;Awy;JCS	ae;Hp;Tn;Aaj;JHI	ad;LEAL	40(AX), CX;AcP;CMPL	CX, BX;Rl;SHLL	$3, DX;Gb;SUBL	DX, AX;He;MOVQ	(R9)(AX*1), AX;AqP;AgP;LEAL	36(AX), DX;Xd;Awy;JCS	aa;Nd;Xd;Ms;JHI	a9;LEAL	40(AX), DX;Aqf;AwD;Ll;MOVQ	AX, (R9)(R13*1);Lo;LEAL	-8(AX), R13;AlX;Pr;SUBL	SI, CX;Ty;Ek;MOVQ	(R9)(R13*1), CX;MOVQ	CX, (R9)(SI*1);Bts;Ay8;LEAL	1(SI), R13;MOVL	(R9)(DI*1), CX;MOVL	(R9)(R11*1), DX;AqU;JCC	a7;MOVQ	AX, 208(SP);LEAL	(CX)(CX*1), SI;BfU;CMOVLCS	SI, R13;Ara;AbW;CMOVLHI	R13, CX;MOVL	CX, 120(SP);Ty;AlX;Cv;Wp;Bdx;Amh;Ha;Fv;BoB;MOVQ	R8, 168(R13);MOVQ	48(R13), R8;Yg;JLS	gy;MOVQ	40(R13), R8;Hd;MOVQ	(R8)(R9*1), DX;BnM;Au3;Axb;JNE	gx;Af9;Gg;In;Mp;Af;Bm;Ag;Bc;Bv;Ff;Pa;a5:;BtN;Amh;Ha;Fv;BoB;MOVQ	R8, 168(R13);MOVQ	48(R13), R8;Yg;JLS	gw;MOVQ	40(R13), R8;Hd;MOVQ	(R8)(R9*1), BX;BnM;AiN;AmH;JNE	gv;BmM;Gg;Sd;Ga;Mp;Af;Du;Ag;Do;Fg;Po;Cq;Cn;a6:;An6;Asw;Blg;BjY;Aze;Bg8;BjT;AzI;Ry;Ni;Nd;Ao6;It;MOVQ	208(SP), AX;MOVL	188(SP), BX;AkT;MOVQ	224(SP), R11;a7:;MOVL	R13, (R9)(R12*1);MOVL	DX, (R9)(R11*1);MOVQ	(R9)(R15*1), R13;LEAL	(DX)(SI*8), SI;Eq;MOVQ	R13, (R9)(SI*1);Eb;SHRQ	$32, AX;Br4;MOVL	SI, (R9)(R15*1);Bkp;DECL	R13;La;Lt;Fd;Hw;a8:;Lt;Fd;Hw;a9:;Lt;Fd;Hw;aa:;Lt;Fd;Hw;ab:;Lt;Fd;Hw;ac:;Lt;Fd;Hw;ad:;Lt;Fd;Hw;ae:;Lt;Fd;af:;MOVL	(R9)(R12*1), CX;CMPL	CX, DX;Ae1;MOVQ	R9, 232(SP);Lq;Zm;Kw;ag:;Aa;Pi;Oz;ah:;Bbp;Xo;It;Ga;Fd;ai:;LEAQ	-1(R8), BX;Az;JGE	aj;BkG;Aa;Ab;Al;Aj;Ak;Akc;Lt;Fd;Lq;Aux;Zm;AzI;Ry;Ba;aj:;LEAL	-1(CX), R8;Bbj;Sg;To;LEAL	(R8)(CX*8), CX;LEAL	-8(CX), CX;Dx;Bb0;BnW;Bhx;To;Aqq;SUBL	R8, CX;Dx;Bb0;BgI;MOVQ	CX, (R9)(R8*1);ADDL	$-8, CX;Dx;Bb0;LEAL	-24(DI), R11;Btq;LEAL	-32(DI), R11;Btq;BgL;Dx;MOVL	(R9)(CX*1), R11;LEAL	48(R11), R13;Bmr;LEAL	64(R11), R13;MOVW	$0, (R9)(R13*1);LEAL	32(R11), R13;MOVL	$0, (R9)(R13*1);LEAL	56(R11), R13;Bmr;LEAL	44(R11), R13;MOVWLZX	(R9)(R13*1), AX;ANDL	$65087, AX;MOVW	AX, (R9)(R13*1);LEAL	66(R11), R13;BdM;Fr;Td;Bl;Rg;ak:;LEAL	84(R10), AX;LEAL	36(R10), SI;Aqg;IMULL	SI, R13;LEAL	(R13)(R13*1), SI;ADDL	(R9)(AX*1), SI;Ak7;Fd;al:;AkQ;LEAL	36(R11), R13;Aj9;MOVL	R13, 72(SP);Avl;SUBL	R13, R11;MOVL	72(SP), R13;Fr;Mv;Az3;Sq;JCC	am;MOVL	AX, 176(SP);Bl;Bap;BjR;Fc;am:;Aie;an:;BlX;BnX;BaQ;Bkw;LEAL	72(R10), SI;BbA;De;Iw;Gr;AaU;JMP	fh;ao:;Bkh;Ai;Mr;ap:;LEAL	16(AX), SI;Lo;LEAL	4(AX), DX;Xd;LEAL	28(AX), R12;AvO;SUBL	DX, CX;MOVL	CX, (R9)(R12*1);LEAL	40(AX), CX;AcP;CMPL	CX, $65533;AgW;LEAL	20(AX), DX;Xd;LEAL	32(AX), R12;IMUL3L	$30, DX, DX;AvO;ADDL	(R9)(R12*1), DX;ADDL	$500, DX;MOVL	DX, (R9)(R12*1);aq:;Fr;AbB;MOVQ	BX, 200(SP);LEAL	(R11)(R13*8), DX;LEAL	-8(DX), DX;Eg;Acu;Lo;Apk;Abo;Xd;Dd;Up;Aa6;Bd7;LEAL	70(AX), R15;MOVW	R11, (R9)(R15*1);Xp;ANDL	$65280, R12;SHRL	$8, R12;LEAL	68(AX), R15;BtX;Mx;ar:;LEAL	36(R11), R12;MOVL	(R9)(R12*1), R15;Ds;Oy;MOVL	$68, R15;Yt;as:;MOVL	$40, R15;at:;BeE;Et;BoZ;LEAL	68(AX), BX;MOVW	R15, (R9)(BX*1);Ant;El;AeY;MOVL	$70, BX;Ri;au:;MOVL	$42, BX;av:;LEAL	(BX)(R11*1), R12;Eh;BoY;LEAL	70(AX), R15;BtX;LEAL	44(R11), R12;Ahk;BTL	$3, R12;JCS	aw;Bcm;Mx;aw:;LEAL	44(AX), R12;MOVWLZX	(R9)(R12*1), R15;ORL	$8, R15;MOVW	R15, (R9)(R12*1);Bcm;ax:;AoL;AqL;Cv;Yw;LEAL	44(R12), R15;MOVBLZX	(R9)(R15*1), R15;BTL	$4, R15;JCC	ay;LEAL	44(AX), R15;MOVWLZX	(R9)(R15*1), BX;ORL	$16, BX;MOVW	BX, (R9)(R15*1);Bcm;ay:;Wh;Tj;Ry;Nk;az:;LEAL	44(AX), R13;MOVBLZX	(R9)(R13*1), R13;TESTL	$3, R13;Yr;Ry;Nk;b0:;Dd;Ro;LEAL	40(R11), SI;Aqg;Aw5;Adg;Ry;Nk;b1:;LEAL	64(R11), CX;AcP;Cv;Ag1;BhU;Aqf;AwE;JCC	b7;Mc;b2:;Cf;Rn;Bi;Ji;b3:;Yi;Ji;b4:;Be4;Bpd;Aws;Pu;Ry;Nk;b5:;Cv;AbA;Bi;Ji;b6:;LEAL	64(R12), CX;BoX;b7:;Bg4;b8:;LEAL	64(AX), DX;BoM;Ry;b9:;MOVQ	(R9)(R8*1), CX;LEAL	-40(DI), DX;MOVQ	CX, (R9)(DX*1);LEAL	-40(DI), CX;Dx;MOVL	(R9)(CX*1), DX;LEAL	48(DX), SI;Bms;LEAL	64(DX), SI;MOVW	$0, (R9)(SI*1);LEAL	32(DX), SI;MOVL	$0, (R9)(SI*1);LEAL	56(DX), SI;Bms;LEAL	44(DX), SI;Buj;ANDL	$65087, R8;MOVW	R8, (R9)(SI*1);LEAL	66(DX), SI;Aqg;Dd;Adq;Ix;Ta;ba:;LEAL	84(R10), R8;Bhz;Bug;IMULL	R11, SI;ADDL	SI, SI;ADDL	(R9)(R8*1), SI;bb:;LEAL	36(DX), R8;To;Vq;Aqq;AoL;SUBL	R8, DX;Dc;Aar;AeL;JCC	bc;Bl;Wn;bc:;AkM;bd:;BnX;Bk7;Bbz;LEAL	72(R10), R8;BlX;Fi;Mr;Ht;JMP	e2;be:;Bl;Ai;bf:;LEAL	16(R12), SI;Lo;LEAL	4(R12), R8;To;LEAL	28(R12), R11;ADDL	SI, R8;SUBL	R8, AX;MOVL	AX, (R9)(R11*1);LEAL	40(R12), R8;AlT;CMPL	R8, $65533;AjI;LEAL	20(R12), R11;AdL;LEAL	32(R12), R13;IMUL3L	$30, R11, R11;BeF;ADDL	(R9)(R13*1), SI;ADDL	$500, SI;BsE;bg:;Cf;Ajt;LEAL	(DX)(CX*8), SI;LEAL	-8(SI), SI;Eq;Eg;Xd;AkO;AqL;Lo;Cv;AgT;AkT;Bd7;LEAL	70(R12), AX;MOVW	R11, (R9)(AX*1);Ao3;Av3;Bee;LEAL	68(R12), AX;MOVW	R13, (R9)(AX*1);My;bh:;LEAL	36(R11), R13;MOVL	(R9)(R13*1), AX;Bb;JEQ	bi;MOVL	$68, AX;Aau;bi:;BiL;bj:;ADDL	R11, AX;He;Bub;LEAL	68(R12), DI;MOVW	AX, (R9)(DI*1);BrU;Ck;JEQ	bk;MOVL	$70, AX;Oi;bk:;MOVL	$42, AX;bl:;LEAL	(AX)(R11*1), DI;Cr;Ave;LEAL	70(R12), R13;MOVW	DI, (R9)(R13*1);LEAL	44(R11), DI;Ayr;BTL	$3, DI;JCS	bm;Lq;My;bm:;LEAL	44(R12), DI;MOVWLZX	(R9)(DI*1), R13;ORL	$8, R13;MOVW	R13, (R9)(DI*1);Lq;bn:;BbE;Abo;Dd;Ae9;BhM;Ayp;BTL	$4, AX;JCC	bo;BhK;MOVWLZX	(R9)(AX*1), DI;ORL	$16, DI;MOVW	DI, (R9)(AX*1);Lq;bo:;Aaj;Ajt;BhL;Ayq;TESTL	$3, CX;Adv;Cv;Ag5;LEAL	40(R11), CX;AcP;Awu;Adv;LEAL	64(R11), CX;AcP;Dd;Afa;LEAL	64(R13), DX;Aqf;AwE;JCC	bt;Ae5;bp:;Cf;Adu;Bi;Adk;bq:;Yi;Adk;br:;Be4;Bpd;AmE;Adv;Dd;AbD;Bi;Adk;bs:;LEAL	64(R13), CX;BoX;bt:;Bg4;bu:;BhU;BoM;bv:;MOVQ	(R9)(R15*1), CX;Rz;Se;MOVQ	CX, (R9)(SI*1);MOVL	(R9)(SI*1), CX;LEAL	48(CX), R8;MOVQ	$0, (R9)(R8*1);LEAL	64(CX), R8;MOVW	$0, (R9)(R8*1);LEAL	32(CX), R8;MOVL	$0, (R9)(R8*1);LEAL	56(CX), R8;MOVQ	$0, (R9)(R8*1);AxT;MOVWLZX	(R9)(R8*1), R11;ANDL	$65087, R11;MOVW	R11, (R9)(R8*1);LEAL	66(CX), R8;AlT;Bu;Adw;Gs;JMP	bx;bw:;LEAL	84(R10), R11;LEAL	36(R10), R12;BoY;IMULL	R12, R8;ADDL	R8, R8;ADDL	(R9)(R11*1), R8;bx:;LEAL	36(CX), R11;AdL;Aa6;AcQ;Aa0;SUBL	R11, CX;El;JEQ	c0;Sq;JCC	by;Bl;Tb;by:;Hz;bz:;Au1;AoH;Aeb;LEAL	72(R10), R11;MOVL	R11, 184(SP);Iw;De;Ii;JMP	cn;c0:;Bl;Ix;c1:;LEAL	16(R13), R8;To;LEAL	4(R13), R11;AdL;LEAL	28(R13), R12;ADDL	R8, R11;SUBL	R11, AX;Br5;LEAL	40(R13), R11;Bug;CMPL	R11, $65533;JLS	c2;LEAL	20(R13), R12;Ant;LEAL	32(R13), AX;IMUL3L	$30, R12, R12;ADDL	R12, R8;ADDL	(R9)(AX*1), R8;ADDL	$500, R8;MOVL	R8, (R9)(AX*1);c2:;Dd;JEQ	cl;LEAL	(CX)(SI*8), R8;LEAL	-8(R8), R8;Cm;Dx;Tn;Xo;Aaf;To;Cf;JEQ	c3;AtG;Bd8;LEAL	70(R13), DX;MOVW	R12, (R9)(DX*1);Nd;ANDL	$65280, AX;SHRL	$8, AX;LEAL	68(R13), R12;MOVW	AX, (R9)(R12*1);JMP	c9;c3:;LEAL	36(R12), AX;Bjm;Cv;JEQ	c4;MOVL	$68, DX;AbF;c4:;MOVL	$40, DX;c5:;ADDL	R12, DX;Eg;Aqf;LEAL	68(R13), R10;BtV;Bjm;Cv;JEQ	c6;MOVL	$70, AX;JMP	c7;c6:;MOVL	$42, AX;c7:;Bgo;Eg;Aqf;LEAL	70(R13), R10;BtV;LEAL	44(R12), DX;Bis;BTL	$3, DX;JCS	c8;Ba2;Zm;JMP	c9;c8:;LEAL	44(R13), DX;MOVWLZX	(R9)(DX*1), R10;ORL	$8, R10;MOVW	R10, (R9)(DX*1);Ba2;Zm;c9:;Acy;AcY;Bu;AjO;BhK;Ayp;BTL	$4, AX;JCC	ca;BhM;MOVWLZX	(R9)(AX*1), R10;ORL	$16, R10;MOVW	R10, (R9)(AX*1);Zm;ca:;Abt;JNE	cb;Rz;Aav;cb:;LEAL	44(R13), SI;Am9;TESTL	$3, SI;Ajx;Rz;Aav;cc:;Cf;Ag9;LEAL	40(DX), CX;AcP;Aws;JEQ	cd;Rz;Aav;cd:;LEAL	64(DX), CX;AcP;Bu;Afd;BhU;Aqf;AwE;JCC	cj;JMP	cf;ce:;Cf;JNE	cf;Bi;Ae7;cf:;Yi;Ae7;cg:;ANDL	$65280, DX;SHRL	$8, DX;Amw;JEQ	ch;Rz;Aav;ch:;Bu;JEQ	ci;Bi;Ae7;ci:;LEAL	64(R12), CX;BoX;cj:;Bg4;ck:;LEAL	64(R13), DX;BoM;Rz;cl:;AsO;MOVL	(R9)(CX*1), SI;AdX;Arh;JHI	ah;Aa;AfT;It;Oz;cm:;Gm;SETEQ	AL;AbU;AvG;MOVL	156(SP), AX;AqD;Cn;Lq;BjW;Ry;ApD;Vm;Xn;AfP;cn:;Ban;BaK;Aii;Be;Az;JGE	co;Acx;MOVL	DX, 152(SP);Aa;Ab;Al;Aj;Ak;MOVL	152(SP), DX;Aem;Tx;Aux;AhC;BjW;Nt;Aoq;Ba;MOVL	156(SP), AX;co:;BnU;LEAL	6(AX), DI;Cr;LEAL	4(AX), R15;Et;Hp;LEAL	20(R13), BX;MOVL	(R9)(BX*1), AX;Ave;BoZ;Tn;Bb;AjP;Gh;JCS	cq;LEAL	45(CX), SI;Am9;Jx;JCS	cp;Aem;JMP	cq;cp:;LEAL	44(R13), SI;MOVWLZX	(R9)(SI*1), R11;ORL	$256, R11;MOVW	R11, (R9)(SI*1);Aem;BjW;cq:;Gh;Ajo;MOVBLZX	DIB, SI;Cu;JEQ	cr;MOVL	R15, 188(SP);Aqv;Aqw;AqM;ADDL	DI, SI;AhN;ArV;JMP	cu;cr:;LEAL	4(R13), AX;Bma;LEAL	12(R13), AX;MOVBLZX	R15B, R10;Bse;Bh2;Ub;Aqw;AqM;Bbc;Av2;Aqv;AfT;Gr;JMP	cw;cs:;BhI;Ayr;BTL	$7, DI;JCC	ct;BhN;Bue;ORL	$128, SI;MOVW	SI, (R9)(DI*1);ct:;AbM;AxY;LEAL	4(CX), R11;Ahu;Lo;AdL;Cu;JEQ	cv;LEAL	20(CX), R10;Afo;LEAL	16(CX), R12;Ant;LEAL	24(CX), R8;To;BeD;ADDL	R11, R12;Cu;AjY;CMOVLNE	R10, DI;Af2;At1;Aij;Pl;Lv;Tx;cu:;LEAL	16(R13), R12;ADDL	(R9)(R12*1), SI;Bmb;LEAL	24(R13), R12;Ant;ADDL	R11, DI;LEAL	(AX)(R15*1), R11;LEAL	4(R13), AX;Eu;Ds;And;CMOVLNE	R15, R12;ADDL	R12, DI;Cr;Avo;ORQ	DI, R11;MOVQ	R11, (R9)(BX*1);MOVL	(R9)(AX*1), BX;Vl;Nt;Vu;Zj;JMP	cx;cv:;LEAL	12(R13), AX;MOVL	DI, (R9)(AX*1);LEAL	8(R13), AX;Bma;LEAL	4(R13), SI;MOVL	R11, (R9)(SI*1);LEAL	24(CX), SI;LEAL	20(CX), AX;LEAL	16(CX), DI;Lo;Aj8;Ahu;BbD;Acu;AdY;Ub;BaX;cw:;LEAL	24(R13), R11;MOVL	R10, (R9)(R11*1);Bsw;LEAL	16(R13), BX;MOVL	DI, (R9)(BX*1);cx:;LEAL	(DI)(SI*1), BX;Gh;JCC	d1;LEAL	32(R13), SI;Ne;SHLL	$26, CX;SARL	$31, CX;ANDL	$610, CX;ADDL	(R9)(SI*1), CX;Bau;ANDL	$61440, AX;SHRL	$12, AX;LEAL	40(R13), R10;BdL;ADDL	AX, BX;CMPL	R10, $65534;JCS	cz;AfT;ANDL	$10, DI;CMPL	DI, $2;JEQ	cy;Acs;Ag0;cy:;ADDL	$100, CX;Bau;Acs;cz:;LEAL	56(R13), CX;Tn;AwD;CMOVLCS	BX, DX;BTL	$3, DI;JCC	d0;Gr;JMP	dj;d0:;Fs;Av2;Aqv;Gr;JMP	df;d1:;LEAL	28(CX), SI;LEAL	36(CX), DI;LEAL	40(CX), R10;MOVWLZX	(R9)(R10*1), R11;Lo;BrS;CMPL	R11, $65534;JEQ	d6;LEAL	45(CX), AX;Ayp;BTL	$1, AX;JCC	d2;MOVL	$610, AX;JMP	d3;d2:;LEAL	32(CX), AX;Aj8;d3:;LEAL	32(R13), R12;ADDL	(R9)(R12*1), AX;Br5;LEAL	40(R13), R8;AlT;CMPL	R8, $65533;JLS	d9;AxT;MOVBLZX	(R9)(R8*1), R8;BTL	$2, R8;JCS	d9;CMPL	R11, $65535;JNE	d4;Ds;JNE	d4;Gr;JMP	d9;d4:;Aag;JCC	d5;LEAL	100(AX), R8;Bbj;JMP	d9;d5:;Ds;JEQ	d9;LEAL	48(CX), R8;To;IMUL3L	$100, R8, R8;ADDL	AX, R8;Bbj;JMP	d9;d6:;LEAL	20(CX), R11;LEAL	16(CX), AX;LEAL	45(CX), R12;Ahk;AdL;Aj8;BTL	$1, R12;JCC	d7;MOVL	$610, R12;AbG;d7:;LEAL	32(CX), R12;Ant;d8:;LEAL	32(R13), R8;IMUL3L	$-30, R11, R11;SUBL	AX, R11;BeG;ADDL	(R9)(R8*1), R11;ADDL	$-500, R11;MOVL	R11, (R9)(R8*1);d9:;MOVL	(R9)(DI*1), R8;AvM;Bu;JNE	da;Ix;JMP	db;da:;LEAL	60(CX), SI;Lo;db:;LEAL	60(R13), R8;ADDL	SI, (R9)(R8*1);MOVL	(R9)(DI*1), SI;Dd;JNE	dc;Ix;JMP	dd;dc:;LEAL	56(CX), SI;Lo;dd:;BhT;BeB;Api;BhI;Ave;AwD;CMOVLCS	BX, DX;BTL	$2, DI;JCC	de;Br;Tx;Nt;Ga;JMP	dl;de:;Buf;Br;Tx;Nt;Ga;df:;MOVWLZX	DI, SI;Dd;JNE	dg;Ac0;JMP	di;dg:;Bu;JNE	dh;Ac0;JMP	di;dh:;LEAL	(R8)(R12*2), SI;Eq;MOVWLZX	(R9)(SI*1), DI;Ck;JNE	dr;Ac0;di:;JCC	dk;Ah3;dj:;BTL	$1, DI;JCC	dm;LEAL	56(R13), BX;Yi;MOVL	CX, (R9)(BX*1);Arz;Arl;Cj;SHRL	$2, DI;Ami;JMP	dp;dk:;Ary;Buf;dl:;AgD;JCS	do;Ah3;dm:;Ds;JNE	dn;AgD;Fs;AhM;JMP	dw;dn:;Arz;MOVL	(R9)(CX*1), BX;LEAL	48(DI), SI;ADDL	(R9)(SI*1), BX;MOVL	BX, (R9)(CX*1);LEAL	52(DI), CX;Tn;Fs;AhM;JMP	du;do:;LEAL	56(R13), SI;Yi;Bau;Arz;Arl;LEAL	44(BX), CX;MOVWLZX	(R9)(CX*1), DI;SHRL	$1, DI;Ami;Qn;dp:;Ck;JEQ	dq;Br;AhM;Bi;JMP	du;dq:;Gh;Br;AhM;JMP	dw;dr:;BhT;Yi;MOVL	CX, (R9)(DI*1);Arz;Arl;Bui;Ty;ADDL	$-65534, CX;JNE	ds;Ac0;AhM;JMP	dw;ds:;Aaj;JNE	dt;AhM;Bi;JMP	du;dt:;BgH;AhM;ADDL	(R9)(SI*1), CX;Yi;Ayq;Gh;JCC	dv;Bi;du:;LEAL	52(R13), DI;ADDL	CX, (R9)(DI*1);Ac0;JMP	dw;dv:;Ac0;dw:;JCC	dx;SHRL	$3, BX;AqK;JMP	e0;dx:;LEAL	44(BX), CX;MOVBLZX	(R9)(CX*1), DI;BTL	$6, DI;JCC	dy;BhN;MOVWLZX	(R9)(DI*1), R10;ORL	$64, R10;MOVW	R10, (R9)(DI*1);dy:;ADDL	$40, BX;BoW;CMPL	BX, $65535;JNE	dz;LEAL	42(R13), BX;MOVW	$-1, (R9)(BX*1);LEAL	44(R13), BX;MOVWLZX	(R9)(BX*1), DI;ORL	$24, DI;MOVW	DI, (R9)(BX*1);dz:;MOVWLZX	(R9)(CX*1), BX;SHRL	$2, BX;AqK;e0:;AnM;Yi;AiB;Ash;Bhz;AdL;Amv;JHI	cm;AfP;Lq;Ry;Vm;AkM;Acu;ApD;Rz;Zm;JMP	c1;e1:;Cf;SETEQ	AL;AbU;ADDL	AX, DI;MOVL	164(SP), AX;AqD;AuQ;Zm;Ry;ApD;AoM;Azw;e2:;MOVL	AX, 164(SP);MOVL	R13, 128(SP);Atn;Be;Az;JGE	e3;Ba1;AtA;Aa;Ab;Al;Aj;Ak;Agd;Rw;AaJ;AaQ;Aux;Zg;Aot;MOVL	128(SP), R13;Ba;MOVL	164(SP), AX;e3:;BnU;LEAL	6(AX), R10;Dt;LEAL	4(AX), R15;Et;Nd;LEAL	20(R12), BX;MOVL	(R9)(BX*1), AX;BdL;BoZ;Xd;Bb;JNE	e5;Uk;JCS	e5;LEAL	45(DX), CX;Ayq;Gh;JCS	e4;Agd;JMP	e5;e4:;BhL;Buc;ORL	$256, R8;MOVW	R8, (R9)(CX*1);Agd;AaQ;e5:;Uk;JCC	e7;MOVBLZX	R10B, CX;Fr;JEQ	e6;MOVL	R15, 188(SP);Bpc;Aqw;AqM;AvI;AzH;MOVBLZX	R13B, R8;JMP	e9;e6:;BhE;MOVL	CX, (R9)(AX*1);LEAL	12(R12), AX;MOVBLZX	R15B, R13;MOVL	R13, (R9)(AX*1);LEAL	8(R12), R13;Ub;Aqw;AqM;MOVL	R15, (R9)(R13*1);ANDL	$65280, R10;Bpc;Vm;Gr;JMP	eb;e7:;LEAL	44(DX), R10;ArT;BTL	$7, R10;JCC	e8;LEAL	44(R12), R10;MOVWLZX	(R9)(R10*1), CX;ORL	$128, CX;MOVW	CX, (R9)(R10*1);e8:;LEAL	12(DX), R10;Ax0;BhD;Afo;Tn;To;Fr;JEQ	ea;LEAL	20(DX), R13;Aj9;LEAL	16(DX), DI;Ahu;LEAL	24(DX), SI;Lo;ADDL	R13, CX;ADDL	R8, DI;Fr;ArY;CMOVLNE	R13, R10;BlT;AkH;Cj;Ad4;BbD;Rw;e9:;LEAL	16(R12), DI;ADDL	(R9)(DI*1), CX;MOVL	CX, (R9)(DI*1);LEAL	24(R12), DI;Ahu;AeG;LEAL	(AX)(R15*1), R10;BhE;Dt;Ds;And;CMOVLNE	R15, DI;ADDL	R8, DI;Cr;Avo;ORQ	DI, R10;MOVQ	R10, (R9)(BX*1);MOVL	(R9)(AX*1), DI;Ao2;Xn;Cj;AaJ;JMP	ec;ea:;LEAL	12(R12), AX;Bse;LEAL	8(R12), AX;MOVL	CX, (R9)(AX*1);LEAL	4(R12), CX;BlU;LEAL	24(DX), CX;LEAL	20(DX), AX;LEAL	16(DX), R10;Tn;Aj8;Afo;Aa0;Dy;AaZ;Ub;Acz;eb:;LEAL	24(R12), R8;MOVL	R13, (R9)(R8*1);Bsw;LEAL	16(R12), R8;AoN;ec:;AvI;Uk;JCC	eg;AfV;SHLL	$26, DX;SARL	$31, DX;ANDL	$610, DX;LEAL	32(R12), R10;Bpx;Baz;ANDL	$61440, AX;SHRL	$12, AX;LEAL	40(R12), R13;BdM;ADDL	AX, CX;CMPL	R13, $65534;JCS	ee;Aec;ANDL	$10, R8;AmD;JEQ	ed;Ao5;JMP	ee;ed:;ADDL	$100, DX;Baz;Ao5;ee:;LEAL	56(R12), DX;Xd;Amv;CMOVLCS	CX, R11;BTL	$3, R8;JCC	ef;Bl;JMP	ey;ef:;Dy;ANDL	$65280, R8;Al3;Bl;JMP	eu;eg:;LEAL	28(DX), R8;LEAL	36(DX), R10;LEAL	40(DX), R13;MOVWLZX	(R9)(R13*1), R15;To;MOVL	(R9)(R10*1), AX;CMPL	R15, $65534;JEQ	el;LEAL	45(DX), BX;BqY;BTL	$1, BX;JCC	eh;MOVL	$610, BX;JMP	ei;eh:;LEAL	32(DX), BX;Ay5;ei:;LEAL	32(R12), DI;ADDL	(R9)(DI*1), BX;MOVL	BX, (R9)(DI*1);LEAL	40(R12), SI;Aqg;CMPL	SI, $65533;JLS	eo;LEAL	44(DX), SI;Am9;BTL	$2, SI;JCS	eo;CMPL	R15, $65535;JNE	ej;Bb;JNE	ej;Bl;JMP	eo;ej:;Jx;JCC	ek;LEAL	100(BX), SI;Api;JMP	eo;ek:;Bb;JEQ	eo;LEAL	48(DX), SI;Lo;IMUL3L	$100, SI, SI;ADDL	BX, SI;Api;JMP	eo;el:;LEAL	20(DX), R15;LEAL	16(DX), BX;LEAL	45(DX), DI;Ayr;AdM;Ay5;BTL	$1, DI;JCC	em;MOVL	$610, DI;JMP	en;em:;LEAL	32(DX), DI;Ahu;en:;LEAL	32(R12), SI;IMUL3L	$-30, R15, R15;SUBL	BX, R15;ADDL	R15, DI;ADDL	(R9)(SI*1), DI;ADDL	$-500, DI;BkS;eo:;Ay7;ADDL	R8, CX;Dd;JNE	ep;Ix;JMP	eq;ep:;LEAL	60(DX), SI;Lo;eq:;LEAL	60(R12), DI;ADDL	SI, (R9)(DI*1);Ay7;Dd;JNE	er;Ix;JMP	es;er:;LEAL	56(DX), SI;Lo;es:;LEAL	56(R12), DI;BeB;Api;LEAL	44(DX), DI;Ave;Amv;CMOVLCS	CX, R11;BTL	$2, DI;JCC	et;Df;Mm;Aee;Rw;AaJ;JMP	f0;et:;MOVWLZX	(R9)(R13*1), R8;Df;AaJ;Aee;Rw;eu:;MOVWLZX	R8, R8;Bu;JNE	ev;Gh;JMP	ex;ev:;Dd;JNE	ew;Gh;JMP	ex;ew:;LEAL	(SI)(DI*2), R8;Cm;BdN;Cu;JNE	f6;Gh;ex:;JCC	ez;Gz;ey:;BTL	$1, R8;JCC	f1;LEAL	56(R12), CX;Wk;Bk6;LEAL	48(R12), CX;Arl;Dy;SHRL	$2, R8;AcY;JMP	f4;ez:;AxT;AlT;f0:;Aag;JCS	f3;Gz;f1:;Bb;JNE	f2;Aag;Dy;AaQ;JMP	fb;f2:;LEAL	48(R12), CX;MOVL	(R9)(CX*1), DX;LEAL	48(R8), R10;Bpx;Bk6;LEAL	52(R8), CX;Tn;Hz;Dy;AaQ;JMP	f9;f3:;BhS;Wk;Baz;LEAL	48(R12), DX;INCL	(R9)(DX*1);LEAL	44(CX), DX;MOVWLZX	(R9)(DX*1), R8;SHRL	$1, R8;AcY;f4:;Bu;JEQ	f5;AaQ;Cl;JMP	f9;f5:;Gh;AaQ;JMP	fb;f6:;BhS;Wk;Baz;LEAL	48(R12), DX;INCL	(R9)(DX*1);MOVWLZX	(R9)(R8*1), DX;AfV;ADDL	$-65534, DX;JNE	f7;Gh;AaQ;JMP	fb;f7:;Ms;JNE	f8;AaQ;Cl;JMP	f9;f8:;LEAL	(R8)(R8*2), DX;AaQ;ADDL	(R9)(R8*1), DX;Wk;Bis;Uk;JCC	fa;Cl;f9:;LEAL	52(R12), DX;ADDL	AX, (R9)(DX*1);Gh;JMP	fb;fa:;Gh;fb:;JCC	fc;SHRL	$3, CX;Aaf;JMP	ff;fc:;LEAL	44(CX), DX;MOVBLZX	(R9)(DX*1), R10;BTL	$6, R10;JCC	fd;LEAL	44(R12), R10;MOVWLZX	(R9)(R10*1), R13;ORL	$64, R13;MOVW	R13, (R9)(R10*1);fd:;ADDL	$40, CX;AcP;CMPL	CX, $65535;JNE	fe;LEAL	42(R12), CX;BtT;BhL;MOVWLZX	(R9)(CX*1), R10;ORL	$24, R10;MOVW	R10, (R9)(CX*1);fe:;MOVWLZX	(R9)(DX*1), CX;SHRL	$2, CX;Aaf;ff:;BjB;Wk;MOVQ	224(SP), R10;MOVL	(R9)(R10*1), R12;LEAL	36(R12), R13;Aj9;AwR;JHI	e1;Azw;Lq;Zm;Ry;Aig;Vo;ApD;Aat;fg:;Cf;SETEQ	CL;AbV;ADDL	CX, DX;AzF;AeF;Lq;AaQ;Qg;ApD;Vm;At1;Xn;Agd;An5;fh:;Atv;MOVL	R15, 144(SP);Atr;Be;Az;JGE	fi;AtH;BlA;Aa;Ab;Al;Aj;Ak;Agd;Aft;An5;Aux;Ab8;AhK;AnG;MOVL	144(SP), R15;Ba;Akh;fi:;BnU;LEAL	6(R10), DI;Cr;LEAL	4(R10), R8;Cm;Tz;LEAL	20(R13), BX;MOVL	(R9)(BX*1), R10;Ave;AlT;AdL;Cu;JNE	fk;Ac1;JCS	fk;LEAL	45(R11), CX;Ayq;Gh;JCS	fj;Agd;JMP	fk;fj:;LEAL	44(R13), CX;MOVWLZX	(R9)(CX*1), SI;ORL	$256, SI;MOVW	SI, (R9)(CX*1);Agd;An5;fk:;Ac1;JCC	fm;MOVBLZX	DIB, CX;Ds;JEQ	fl;BlY;Aqv;Al3;ANDL	$15, R8;AvH;MOVL	188(SP), R15;MOVBLZX	R15B, SI;JMP	fo;fl:;LEAL	4(R13), R10;BkE;LEAL	12(R13), R10;MOVBLZX	R8B, R15;Bbc;Bh2;Acz;Al3;ANDL	$15, R8;MOVL	R8, (R9)(R10*1);Av2;Aqv;Mm;Ii;JMP	fq;fm:;LEAL	44(R11), DI;Ayr;BTL	$7, DI;JCC	fn;BhN;MOVWLZX	(R9)(DI*1), CX;ORL	$128, CX;MOVW	CX, (R9)(DI*1);fn:;LEAL	12(R11), DI;LEAL	8(R11), CX;LEAL	4(R11), SI;Ahu;Tn;Lo;Ds;JEQ	fp;LEAL	20(R11), R15;AdM;LEAL	16(R11), DX;Xd;LEAL	24(R11), AX;Aj8;ADDL	R15, CX;AvO;Ds;And;CMOVLNE	R15, DI;Acz;Gz;Df;Ah8;Oq;Akh;fo:;LEAL	16(R13), DX;ADDL	(R9)(DX*1), CX;MOVL	CX, (R9)(DX*1);LEAL	24(R13), DX;Xd;ADDL	DI, SI;LEAL	(R10)(R8*1), DI;LEAL	4(R13), R10;Cr;Bu;ArZ;CMOVLNE	R8, DX;AvO;Eg;SHLQ	$32, DX;ORQ	DX, DI;MOVQ	DI, (R9)(BX*1);MOVL	(R9)(R10*1), DX;Ne;Df;Aft;JMP	fr;fp:;LEAL	12(R13), R10;MOVL	DI, (R9)(R10*1);Bh2;BkE;LEAL	4(R13), CX;MOVL	SI, (R9)(CX*1);LEAL	24(R11), CX;Bhq;LEAL	16(R11), DI;Tn;Afo;Ahu;Acz;Gz;Ga;fq:;LEAL	24(R13), SI;MOVL	R8, (R9)(SI*1);MOVL	R10, (R9)(BX*1);LEAL	16(R13), SI;BkS;fr:;AvH;Ac1;JCC	fv;Acu;SHLL	$26, R11;SARL	$31, R11;ANDL	$610, R11;LEAL	32(R13), DI;ADDL	(R9)(DI*1), R11;MOVL	R11, (R9)(DI*1);ANDL	$61440, R15;SHRL	$12, R15;LEAL	40(R13), R8;AlT;ADDL	R15, CX;CMPL	R8, $65534;JCS	ft;Sg;ANDL	$10, SI;CMPL	SI, $2;JEQ	fs;Vr;JMP	ft;fs:;LEAL	100(R11), SI;Api;Vr;ft:;BhT;Ahu;AmA;CMOVLCS	CX, R12;BTL	$3, SI;JCC	fu;Gr;JMP	gd;fu:;Ga;ANDL	$65280, SI;SHRL	$8, SI;Gr;JMP	g9;fv:;LEAL	28(R11), SI;LEAL	36(R11), DI;LEAL	40(R11), R8;BdN;Lo;BrS;CMPL	R10, $65534;JEQ	g0;LEAL	45(R11), BX;BqY;BTL	$1, BX;JCC	fw;MOVL	$610, BX;JMP	fx;fw:;LEAL	32(R11), BX;Ay5;fx:;LEAL	32(R13), DX;ADDL	(R9)(DX*1), BX;MOVL	BX, (R9)(DX*1);LEAL	40(R13), AX;Bub;CMPL	AX, $65533;JLS	g3;LEAL	44(R11), AX;Ayp;BTL	$2, AX;JCS	g3;CMPL	R10, $65535;JNE	fy;Ds;JNE	fy;Gr;JMP	g3;fy:;AqP;JCC	fz;LEAL	100(BX), R10;Ble;JMP	g3;fz:;Ds;JEQ	g3;LEAL	48(R11), R10;Afo;IMUL3L	$100, R10, R10;ADDL	BX, R10;Ble;JMP	g3;g0:;Bhq;LEAL	16(R11), BX;LEAL	45(R11), DX;Bis;Afo;Ay5;BTL	$1, DX;JCC	g1;MOVL	$610, DX;JMP	g2;g1:;LEAL	32(R11), DX;Xd;g2:;LEAL	32(R13), AX;IMUL3L	$-30, R10, R10;SUBL	BX, R10;ADDL	R10, DX;ADDL	(R9)(AX*1), DX;ADDL	$-500, DX;MOVL	DX, (R9)(AX*1);g3:;Bjo;AvN;Cv;JNE	g4;De;JMP	g5;g4:;LEAL	60(R11), DX;Xd;g5:;LEAL	60(R13), SI;ADDL	DX, (R9)(SI*1);Bjo;Cv;JNE	g6;De;JMP	g7;g6:;LEAL	56(R11), DX;Xd;g7:;LEAL	56(R13), SI;ADDL	(R9)(SI*1), DX;MOVL	DX, (R9)(SI*1);BhJ;Aqg;AmA;CMOVLCS	CX, R12;BTL	$2, SI;JCC	g8;Akh;Js;AkN;Aft;JMP	gf;g8:;Buh;Akh;Js;AkN;Aft;g9:;MOVWLZX	SI, SI;Dd;JNE	ga;Gh;JMP	gc;ga:;Bb;JNE	gb;Gh;JMP	gc;gb:;LEAL	(AX)(DX*2), SI;Eq;Buj;Bu;JNE	gl;Gh;gc:;JCC	ge;Ty;gd:;BTL	$1, SI;JCC	gg;LEAL	56(R13), CX;Aan;MOVL	DI, (R9)(CX*1);Arz;Arl;Ga;SHRL	$2, SI;Abo;JMP	gj;ge:;AxT;Buh;gf:;Jx;JCS	gi;Ty;gg:;Ds;JNE	gh;Jx;Ga;Tr;JMP	gq;gh:;LEAL	48(SI), CX;BhP;MOVL	(R9)(DI*1), R8;ADDL	(R9)(CX*1), R8;Bbi;LEAL	52(SI), CX;Tn;Tr;Br;Ga;JMP	go;gi:;LEAL	56(R13), R8;Aan;BkR;BhP;INCL	(R9)(DI*1);BhI;Bue;SHRL	$1, SI;Abo;gj:;Dd;JEQ	gk;Tr;Ar0;JMP	go;gk:;Gh;Tr;JMP	gq;gl:;LEAL	56(R13), R8;Aan;BkR;BhP;INCL	(R9)(DI*1);Aqg;Vu;ADDL	$-65534, SI;JNE	gm;Gh;Tr;JMP	gq;gm:;Abt;JNE	gn;Tr;Ar0;JMP	go;gn:;LEAL	(DI)(DI*2), SI;Tr;BeB;Yj;Am9;Jx;JCC	gp;Ar0;go:;LEAL	52(R13), SI;ADDL	BX, (R9)(SI*1);Gh;JMP	gq;gp:;Gh;gq:;JCC	gr;SHRL	$3, CX;Aaf;JMP	gu;gr:;LEAL	44(CX), SI;Bq0;BTL	$6, R8;JCC	gs;LEAL	44(R13), R8;BdN;ORL	$64, R10;MOVW	R10, (R9)(R8*1);gs:;ADDL	$40, CX;AcP;CMPL	CX, $65535;JNE	gt;LEAL	42(R13), CX;BtT;LEAL	44(R13), CX;Buc;ORL	$24, R8;MOVW	R8, (R9)(CX*1);gt:;Bui;SHRL	$2, CX;Aaf;gu:;MOVL	144(SP), SI;Yj;Bnf;Asi;Bhz;AdL;AwP;JHI	fg;Lq;AaQ;Ry;Vl;Nx;AkT;ApD;Zm;Qg;Kb;gv:;Mn;Dn;Ae;Ad;gw:;Ac;gx:;Au;Dn;Ae;Ad;gy:;Ac;Gn

TEXT ·Fn274(SB), $216-28
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Apo;Ea;Aa;a0:;Kl;AfJ;LEAL	-96(R10), R11;AkS;Ad5;AoF;MOVQ	R12, 184(SP);BrD;Sq;Abv;LEAL	16(R13), R15;AdM;LEAL	4(R13), R11;ADDL	$40, R13;BdM;ADDL	(R9)(R11*1), R15;Fw;a1:;LEAL	6(BX), R15;MOVBLZX	(R15)(R9*1), R15;LEAL	7(BX), R11;MOVBLZX	(R11)(R9*1), R11;Av3;BeE;Bee;a2:;BaJ;MOVL	R15, 116(SP);MOVL	R13, 112(SP);LEAL	-16(R10), SI;MOVL	BX, (R9)(SI*1);LEAL	-16(R10), DI;As6;MOVL	SI, 104(SP);LEAL	-16(SI), R10;Aa3;Al7;BkS;Dv;Bg;Fj;MOVL	$1814100, CX;Ab;Ah;Am;Bh;Av8;Fe;Aa;Cp;Bd;Azn;Apj;Fd;Dd;Pc;Azq;a3:;MOVWLZX	SI, R8;Lg;ADDL	$-65534, R8;Lb;MOVL	$1804800, R9;Iq;a4:;Ps;Wp;MOVL	$1804801, R9;Iq;a5:;Apn;LEAL	8(R8), R10;AaE;LEAL	4(R8), R11;BeA;Jf;JCC	a6;LEAL	56(R8), R10;AaE;LEAL	(R10)(R9*4), R9;Ce;AbZ;Iq;a6:;Id;a7:;Af8;LEAL	64(SI), R10;MOVL	R10, 164(SP);LEAL	20(SI), R11;AtA;LEAL	16(SI), R12;MOVL	R12, 156(SP);LEAL	64(SI), R13;MOVL	R13, 152(SP);LEAL	20(SI), R15;MOVL	R15, 148(SP);LEAL	16(SI), CX;BkL;LEAL	20(SI), DI;BkX;LEAL	16(SI), R8;MOVL	R8, 136(SP);Jh;a8:;Mb;Aa;AnS;Af8;Akk;a9:;Af5;Be;Az;AgU;Bn4;Ab;Al;Aj;Ak;AnS;Bnd;Vd;Akk;Qk;AfA;Zg;AnW;AnV;AhG;Ba;aa:;Af6;BqM;CMPL	AX, $33;JLE	af;CMPL	AX, $92;Wl;CMPL	AX, $34;Lm;ab:;Bot;MOVL	(DX)(R13*1), AX;CMPL	AX, $92;Ym;Brx;AaC;CMPL	CX, AX;Ym;LEAL	1(AX), CX;MOVL	CX, (DX)(R15*1);He;MOVB	$92, (DX)(AX*1);Kv;ac:;Cb;Aa;Bg;Aeg;MOVL	$92, CX;Ab;Ah;Am;Av9;Bo;Aa;Cp;Bd;Bck;Vd;Akk;Qk;AfA;Zg;AnW;AnV;AhG;ad:;BqM;MOVBQSX	AL, CX;AbV;Brw;Aw5;Un;MOVL	(DX)(DI*1), SI;AaD;Ard;Un;Bhb;MOVL	R8, (DX)(DI*1);Sg;MOVB	AL, (DX)(R8*1);Dj;ae:;Cb;Aa;Bg;Aeg;Ab;Ah;Am;Av9;Bo;Aa;Cp;Bd;Vd;Qk;AfA;Zg;AnW;AnV;AhG;Dj;af:;Ah2;ADDL	$-9, AX;Re;CMPL	AX, $1;Yo;Dd;Uo;Ak7;ag:;MOVL	(DX)(R10*1), SI;MOVBQSX	AL, R8;Rs;Arh;Rd;Bru;MOVL	(DX)(R12*1), DI;CMPL	DI, SI;Rd;Bhb;Bsz;Sg;MOVB	AL, (DX)(R8*1);Vd;Dj;ah:;Cb;Aa;Bg;Aeg;Dy;Ab;Ah;Am;Av9;Bo;Aa;Cp;Bd;Vd;Qk;AfA;Zg;AnW;AnV;AhG;Dj;ai:;Py;Aa;Jv;MOVL	$1793452, BX;Ab;Ah;Bfc;Bo;Bc;Bgk;MOVL	$1793452, BX;Oq;Af8;Av;Bi;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Bd;Vd;Qk;AfA;Zg;AnW;AnV;AhG;Dj;aj:;Py;Aa;Jv;MOVL	$1781251, BX;Ab;Ah;Bfc;Bo;Bc;Bgk;MOVL	$1781251, BX;Oq;Af8;Av;Bi;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Bd;Vd;Qk;AfA;Zg;AnW;AnV;AhG;Dj;ak:;Af8;LEAL	64(SI), R8;AaD;CMPL	R8, $34;Yp;Bhs;MOVL	(DX)(R8*1), R9;LEAL	16(SI), R10;Afl;Aq1;Pe;al:;Cb;Aa;Bg;In;MOVL	$34, CX;Ab;Ah;Am;Av9;Bo;Aa;Cp;Bd;Fc;am:;Ahd;MOVL	R10, (DX)(R8*1);Vt;MOVB	$34, (DX)(R8*1);Aa;an:;Wb;MOVL	(DX)(R8*1), R9;Jo;JCS	ao;BhC;Afl;Cu;Tg;ao:;Cb;Bg;MOVL	$1776012, BX;BiJ;Kd;Af8;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Bd;Wb;Afn;ap:;Jo;JCS	aq;BhO;Ava;Bo9;Abn;Ur;aq:;Im;Beb;Abn;ar:;Cu;Oy;Cb;Bg;MOVL	$1774940, BX;BiI;Kd;Af8;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Bd;Wb;Afn;as:;Jo;JCS	at;BhO;Ava;SHRL	$5, R10;Abn;Rh;at:;Im;SHRL	$4, R10;Abn;au:;Cu;Aaq;Cb;Bg;MOVL	$1806165, BX;MOVL	$25, CX;Kd;Af8;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Bd;Wb;Afn;av:;Akf;AmL;Bl3;Jo;JCC	aw;AmL;ORL	$2, SI;Jo;Mx;aw:;LEAL	42(R9), SI;Jo;ax:;Eq;Bul;JCC	ay;Hr;LEAL	5(R10), R11;Ayn;Aim;SHLL	$26, R9;SARL	$31, R9;Bpb;ANDL	$610, R9;SHRL	$4, R11;AcX;Ai;Mr;Gr;Mc;ay:;BhO;BdH;BTL	$9, R10;JCC	az;MOVL	$610, R11;Jq;az:;LEAL	32(R9), R11;AbY;b0:;LEAL	36(R9), R12;Ase;El;Adg;LEAL	56(R9), R12;Ase;Kz;b1:;Iw;b2:;LEAL	28(R9), R13;ADDL	$64, R9;Aa5;SHRL	$5, R10;Aqw;Asf;BdK;Abn;Ai6;Gf;AkU;Ao3;Vn;Or;b3:;LEAL	-32(DI), R8;Cm;Bsg;LEAL	-36(DI), R8;Cm;MOVL	CX, (DX)(R8*1);LEAL	-40(DI), R8;Cm;MOVL	R13, (DX)(R8*1);LEAL	-44(DI), R8;Cm;MOVL	R15, (DX)(R8*1);LEAL	-48(DI), R8;Cm;MOVL	R12, (DX)(R8*1);LEAL	-52(DI), R8;MOVL	R9, (DX)(R8*1);LEAL	-56(DI), R8;MOVL	SI, (DX)(R8*1);LEAL	-60(DI), SI;Azr;Kk;AqF;AtN;LEAL	-64(DI), SI;Bl3;ADDL	$-64, DI;As6;AtZ;LEAL	-16(SI), R8;Vp;Al7;MOVL	DI, (DX)(SI*1);Cb;Bg;Aeg;MOVL	$1775824, CX;Ab;Ah;Am;Bh;Av8;Fe;Aa;Cp;Dl;Le;Vp;Wb;Afn;Jo;JCS	b4;LEAL	40(R9), R10;Ava;CMPL	R10, $65535;Ro;BhC;Afl;Cu;Ro;ADDL	$48, R9;AbZ;Bp;Sy;Akf;LEAL	-80(DI), R8;MOVL	R9, (DX)(R8*1);ADDL	$-80, DI;AkB;Aeb;Axo;Aed;Avw;MOVL	DI, (DX)(R8*1);Pf;Bg;Aeg;MOVL	$1813939, CX;Ab;Ah;Am;Bh;Av8;Fe;Aa;Dl;Aow;Ats;Wb;b4:;Pf;Bg;MOVL	$1814353, BX;AyO;Kd;Af8;Ab;Ah;Am;Bh;Is;Aja;Fe;Aa;Cp;Wb;Afn;Bd;Jo;JCS	b5;BhC;Afl;Cu;Pu;AoO;AvC;BdK;Bk;LEAL	36(DI), R11;Bt4;IMULL	R11, R9;LEAL	84(DI), R11;BaV;Ab0;LEAL	-88(R12), R13;MOVL	R13, 160(SP);LEAL	-92(R12), R15;BlO;Nx;Nt;Aij;Bot;MOVQ	AX, 200(SP);Bl;MOVL	AX, 124(SP);Bl;Baj;MOVL	l1+12(FP), AX;Bak;MOVQ	200(SP), AX;AbE;b5:;AaG;Ati;Li;Bn;b6:;BjC;AvN;AvE;Bck;Bk;Wb;AhJ;Nt;BjM;AnY;MOVL	BX, 124(SP);AoQ;Ath;AaG;Zf;Dn;Tp;b7:;Be;Az;JGE	b8;Ak1;Bn4;Ab;Al;Aj;Ak;Bnd;Bck;Bk;Wb;Jk;Zf;AhJ;Nt;BjM;AnY;Ba;Aa;b8:;MOVBLZX	(DX)(R8*1), CX;Gh;JCC	b9;Ai;Hi;b9:;MOVL	(DX)(R8*1), CX;Bhx;AaD;Aqq;SUBL	R8, CX;ba:;BkP;AhC;LEAL	(CX)(R10*1), R8;Dy;MOVL	(DX)(CX*1), R10;Jw;JCS	bb;ADDL	$44, R10;Ava;Bo9;Abn;Aas;bb:;Beb;Abn;bc:;MOVQ	CX, 168(SP);Cu;JEQ	bd;De;Aat;bd:;Bp;Aax;De;Aat;be:;LEAL	(R9)(R9*1), R10;BeA;Dt;MOVWLZX	(DX)(R10*1), DX;Mb;bf:;Bbo;Bbs;Ew;Cs;Fj;AaI;Se;Apo;Ab;Ah;Am;Bh;Is;Si;CALL ·Fn274(SB);Aa;Cp;Dz;MOVL	160(SP), R10;Asx;Blj;AsH;Mi;Blj;Bm8;Ue;Blj;AfJ;Aib;LEAL	-16(R10), R11;Ad5;ADDL	$-4, R10;Vi;BkQ;Ax9;Bg;Aeg;MOVL	$1814264, CX;Ab;Ah;Am;Bh;Av8;Fe;Aa;Cp;Dz;Ql;Aa3;MOVQ	168(SP), R10;AaE;Jw;JCS	bg;LEAL	16(R10), CX;AaC;LEAL	4(R10), BX;ADDL	(DX)(BX*1), CX;Azu;JMP	bh;bg:;Azu;AfS;LEAL	(R10)(BX*1), R11;LEAL	6(R11), R11;Eu;Ayn;BpI;BhV;Dt;Bin;BpJ;bh:;Asw;Ik;Asr;Amx;Yy;Dn;Wm

TEXT ·Fn282(SB), $96-12
Dh;Dg;Dk;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;An;Eb;Aa;a0:;Gm;Hx;Gb;Gd;a1:;Hg;LEAL	60(BX), R8;Uw;Bp;Yk;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AjG;By;Ct;Xt;Er;Hl;Gc;Wv;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a2:;LEAL	68(BX), R9;Ahq;Aip;LEAL	72(BX), R8;Uw;Bp;Abw;AeA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	b0;By;Ct;Xt;Er;Hl;Gc;Tj;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a3:;LEAL	80(BX), R9;Ahq;Aip;LEAL	84(BX), R8;Uw;Bp;Adc;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AjF;By;Ct;Xt;Er;Hl;Gc;Wu;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a4:;LEAL	92(BX), R9;Ahq;Aip;LEAL	96(BX), R8;Uw;Bp;Aao;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AjE;By;Ct;Xt;Er;Hl;Gc;Ol;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a5:;LEAL	104(BX), R9;Ahq;Aip;LEAL	108(BX), R8;Uw;Bp;Sw;AeA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	au;By;Ct;Xt;Er;Hl;Gc;Nm;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a6:;LEAL	116(BX), R9;Ahq;Aip;LEAL	132(BX), R8;Uw;Bp;Yl;AeA;Kr;Cy;Bj;Bs;Bz;Fb;JLS	as;By;Ct;Xt;Er;Hl;Gc;Ok;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a7:;LEAL	140(BX), R9;Ahq;Aip;LEAL	120(BX), R8;Uw;Bp;Abx;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AgW;By;Ct;Xt;Er;Hl;Gc;Tg;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a8:;LEAL	128(BX), R9;Ahq;Aip;LEAL	144(BX), R8;Uw;Bp;Rb;AeA;Kr;Cy;Bj;Bs;Bz;Fb;AgV;By;Ct;Xt;Er;Hl;Gc;Tf;Ad9;Bx;Gu;Af;Bm;Ag;Aa;Hg;Dl;An;Tu;a9:;LEAL	152(BX), CX;MOVL	$0, (DI)(CX*1);Aip;Bic;Jv;Ab;Ah;CALL Fn289(SB);Aa;Ip;An;Bes;Ab;Ah;CALL Fn289(SB);Aa;Db;An;BhR;Anm;Hf;Dd;Mu;Ad2;LEAL	48(BX), R8;Bl1;Id;AdG;Kw;aa:;LEAL	48(BX), SI;MOVL	(CX)(SI*1), R8;Bu;Wl;Au7;Ai4;Ha;Gp;Ez;Ep;Ajj;Ae1;Eo;Hd;Alf;ApV;AlL;AeU;Pd;Ak5;Bx;Fj;Af;Bm;Ag;Aa;Db;Hf;An;Az9;ab:;LEAL	56(BX), R8;AyE;Apu;Bdz;AeI;At;Gp;Ez;Ep;Es;Adh;Eo;Aq;Zo;Km;Hl;Fa;Nl;Bx;Af;Bm;Ag;Bc;Pn;ac:;Zv;Bn;ad:;Ef;Ax;Ae;Ad;ae:;Ac;af:;Bt;Dm;Ae;Ad;ag:;Ac;ah:;Ber;ai:;MOVL	R9, 48(SP);AoT;Gp;AiY;JGE	aj;BbB;MOVQ	CX, 80(SP);Dm;Ab;Al;Aj;Ak;BnP;Aci;An;AkA;Na;Aky;Zi;BcS;Aa;aj:;Brg;BpK;Axv;Eh;MOVL	(CX)(R12*1), R13;Fr;Uo;Bdz;AeI;At;Gp;Ez;Ep;Es;JLS	am;Eo;Aq;MOVQ	(SI)(DI*1), R15;ApW;AlL;CMPQ	R15, DI;Te;AkR;MOVQ	R12, 72(SP);Pm;Aik;Bw;Af;Bm;Ag;Aa;Db;Hf;Az9;AdN;Aee;An;Aky;Zi;Ts;MOVQ	72(SP), R12;Vr;Na;ak:;MOVL	$0, (CX)(R12*1);LEAL	(R10)(R11*1), R11;LEAL	-4(R11), R11;Eu;MOVQ	$0, (CX)(R11*1);Mb;CMPL	SI, R9;JHI	ah;If;al:;Io;Dm;Ae;Ad;am:;Ac;an:;Bt;Ax;Ae;Ad;ao:;Ac;ap:;Bt;Ax;Ae;Ad;aq:;Ac;ar:;Bt;Ax;Ae;Ad;as:;Ac;at:;Bt;Ax;Ae;Ad;au:;Ac;av:;Bt;Ax;Ae;Ad;aw:;Ac;ax:;Bt;Ax;Ae;Ad;ay:;Ac;az:;Bt;Ax;Ae;Ad;b0:;Ac;b1:;Bt;Ax;Ae;Ad;b2:;Ac;Gn

TEXT ·Fn285(SB), $328-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ah7;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Ja;AxE;Ahs;BfB;Ws;LEAL	16(CX), R10;ArN;Xo;AyX;BlG;BgA;MOVL	R15, (R8)(R12*1);AeF;MOVL	CX, 204(SP);MOVL	(CX)(R8*1), DX;Aq0;JHI	a1;MOVL	$0, (R8)(R9*1);Ayd;Jp;a1:;AkZ;So;BiA;MOVBLZX	DIB, AX;Bae;Ck;JLT	a2;Ph;Of;a2:;SUBL	R15, DX;Ms;Pc;Ge;Hw;a3:;CMPL	DI, $-32;JCC	a5;CMPL	DI, $-62;JCC	a4;Ge;Hw;a4:;Be1;Atl;Cl;Kv;a5:;CMPL	DI, $-17;JLS	aa;ADDL	$-240, AX;Bae;CMPL	DI, $-12;JLS	a6;Ge;Hw;a6:;LEAL	(R11)(R13*1), DI;Bg2;Cr;ArR;MOVL	DI, 200(SP);SHRL	$4, DI;MOVQ	·_consts+80(SB), CX;AvH;ADDQ	R8, CX;MOVBQSX	(CX), CX;MOVLQSX	AX, DI;BTL	DI, CX;JCS	a7;Mf;Ge;Hw;a7:;Cq;MOVL	200(SP), SI;ANDL	$63, SI;Bd1;ORL	AX, SI;MOVL	SI, (R8)(R9*1);Awy;Ll;Mo;Anf;Mf;Hw;a8:;BpU;LEAL	2(R11), R11;Eu;ArO;Bpq;MOVBLZX	R11B, AX;Bfp;JLS	a9;Mo;Anf;Mf;Hw;a9:;Vu;AjZ;Mo;Mf;Gd;aa:;BeW;Atl;BtO;ADDL	DI, AX;ArQ;BpU;LEAL	1(R11), R11;Eu;AdD;MOVL	R11, 200(SP);SHRL	$5, R11;BbK;BTL	R11, AX;AgP;Ge;Hw;ab:;MOVL	200(SP), R11;ANDL	$63, R11;Afj;ac:;SHLL	$6, DI;Afi;ORL	DI, R11;Bsj;CMPL	AX, DX;Rc;Nw;ad:;LEAL	(R15)(AX*1), R11;Eu;ArO;Bpq;Afi;AwM;AjA;SHLL	$6, DI;ORL	R11, DI;Atl;LEAL	1(AX), R11;Of;ae:;Nd;af:;MOVL	$-1, (R8)(R9*1);AkO;ag:;MOVB	R11B, (R8)(R10*1);ah:;MOVL	R9, 196(SP);MOVL	R10, 192(SP);MOVQ	R12, 256(SP);LEAL	136(BX), R11;MOVL	R11, 188(SP);MOVL	$0, (R8)(R11*1);MOVL	(R12)(R8*1), R15;LEAL	132(BX), DX;MOVL	DX, 184(SP);LEAL	140(BX), DI;MOVL	DI, 180(SP);LEAL	140(BX), R13;MOVL	R13, 176(SP);LEAL	140(BX), AX;MOVL	AX, 172(SP);LEAL	140(BX), R13;Ba7;LEAL	140(BX), DI;BkY;LEAL	132(BX), AX;AoC;ADDL	$140, BX;MOVL	BX, 156(SP);MOVL	AX, 152(SP);Bl;Bai;MOVL	152(SP), AX;Rg;ai:;Bi;aj:;Bs;Hz;Sh;Bn;ak:;Mf;Afz;AaO;AtR;AfF;al:;Bbf;Bj;Em;JGE	am;MOVQ	R8, 264(SP);Aa;Ax;Ab;Al;Aj;Ak;Mf;AdR;Tq;Afz;MOVQ	264(SP), R8;AfF;AaR;Pp;AaO;AkD;Eb;AaN;am:;Aj6;Uy;Jw;JCS	au;Bf7;Nm;MOVL	(R8)(R12*1), R9;Im;SUBL	R15, R9;Bbv;MOVL	(R8)(R11*1), DI;LEAL	(R9)(DI*1), R13;Anq;MOVL	(R8)(AX*1), DX;CMPL	BX, R13;JCC	aq;Atw;MOVL	DI, 148(SP);BlI;Cv;Tf;BtI;AqG;Cc;Bj;Au5;Bos;BnE;Ec;JLS	dm;Bny;Ca;BmV;Nh;AcM;Aw8;JNE	dl;Pm;Gk;Aik;Bw;Af;Bm;Ag;Bc;Bv;Fu;Mw;an:;BtJ;ADDQ	BX, R8;Cc;Bj;Au5;Bos;BnE;Ec;JLS	dk;Bny;Ca;MOVQ	(SI)(R8*1), CX;Nh;Abk;CMPQ	CX, R8;JNE	dj;Ft;Gk;Sd;Vo;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;ao:;BjK;BjI;AcA;AhN;AnA;BjJ;Amy;JHI	ap;Mf;Iz;Kf;AaR;AkD;Gq;Nd;Cn;AaN;Acw;Pp;Gt;ap:;MOVQ	SI, 312(SP);BkA;MOVQ	DI, 208(SP);Beg;LEAL	(AX)(R9*1), BX;Bgo;Av;Df;Nw;Ab;Ah;Am;Bh;Je;AaN;Mf;AnT;Iz;Kf;AaR;Pp;AkD;MOVQ	312(SP), R8;Aos;AiA;aq:;AwW;Oy;Bk8;MOVQ	R8, 304(SP);Bdt;LEAL	(DX)(DI*1), BX;Ds;Ok;Bp;Oy;Aa;Ai;Vs;Ab;Ah;Am;Bh;Abp;AaN;Mf;MOVL	140(SP), DX;ApF;MOVQ	304(SP), R8;Iz;AaR;Pp;Pb;ar:;Bp;Oy;Aa;Zk;Vs;Ab;Ah;Am;Bh;Je;AaN;Mf;MOVL	140(SP), DX;ApF;MOVQ	304(SP), R8;Iz;AaR;Pp;as:;MOVL	DX, (R8)(AX*1);ADDL	R9, (R8)(R11*1);MOVL	(R8)(R12*1), R15;Arm;AdR;Tq;AaO;Hj;Md;at:;Aji;JEQ	ca;Bf6;JEQ	c3;Id;Md;au:;Af5;MOVL	(R8)(R11*1), R10;MOVL	(R8)(DX*1), R15;ADDL	$-110, R9;AeT;JGT	b0;Oo;ADDL	$-110, R13;Yw;Axz;BrN;AmB;JCC	ax;Axl;Jf;AqS;Ac8;AdG;Bfk;BaL;Ds;Ol;AcO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	de;Agf;Ca;Aiu;Nh;AcM;Ada;JNE	dd;Pm;Dr;Kj;Bw;Af;Bm;Ag;Bc;Bv;Fu;Sz;av:;AiO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	dc;Agf;Ca;Aiu;Nh;Abk;Ada;JNE	db;Ft;Dr;Uc;Hq;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;aw:;AhJ;AaK;AtD;AhO;AnB;AxC;Mf;AdR;Tq;Xp;Pp;Gq;AdZ;Im;Cn;AaN;Afz;Af1;ax:;Bbq;Ao7;Axm;Ce;MOVB	$10, (R8)(R9*1);Aau;ay:;Bp;JLE	az;AaO;Aas;az:;AaO;Ji;b0:;Aw0;Ro;Axz;MOVL	(R8)(R13*1), DI;Ajb;JCC	b3;ADDL	DI, DI;AmF;CMOVLCS	DI, R9;Ac8;Ani;CMOVLHI	R9, DI;MOVL	DI, 128(SP);Ds;Wv;AcO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	da;Agf;Ca;Aei;Nh;AcM;Um;JNE	d9;Pm;Dr;Fs;Bw;Af;Bm;Ag;Bc;Bv;Fu;Kz;b1:;AiO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	d8;Agf;Ca;Aei;Nh;Abk;Um;JNE	d7;Aga;Dr;Uc;Cj;Bw;Af;Wg;Ag;Do;Fg;Hb;Cq;Cn;Fx;b2:;AsK;AsA;AtD;AhO;AnB;AxC;Mf;AdR;Tq;Xp;Pp;Gq;AdZ;Im;Cn;AaN;Af1;AaO;b3:;Bbq;Ao7;Axm;Ce;MOVB	$13, (R8)(R9*1);Afz;Aau;b4:;Aw1;AbC;Are;JNE	b8;Axz;Ab9;Ans;AmB;JCC	b7;Axl;Jf;AqS;Ac8;AdG;Bfk;BaK;Ds;Yx;AcO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	d6;Agf;Ca;Aiu;Nh;AcM;Ada;JNE	d5;Pm;Dr;Kj;Bw;Af;Bm;Ag;Bc;Bv;Fu;Us;b5:;AiO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	d4;Agf;Ca;Aiu;Nh;Abk;Ada;JNE	d3;Ft;Dr;Uc;Hq;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;b6:;An3;AhD;AtD;AhO;AnB;AxC;Mf;AdR;Tq;Xp;Pp;Gq;AdZ;Im;Cn;AaN;Afz;Af1;b7:;Bbq;Ao7;Axm;Ce;MOVB	$9, (R8)(R9*1);Aau;b8:;Qk;CMPL	R9, $48;Ag3;Axz;MOVL	176(SP), R13;Ans;AmB;JCC	bb;Axl;Jf;AqS;Ac8;AdG;Bfk;AoQ;Ds;Rp;AcO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	d2;Agf;Ca;Aiu;Nh;AcM;Ada;JNE	d1;Pm;Dr;Kj;Bw;Af;Bm;Ag;Bc;Bv;Fu;Hi;b9:;AiO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	d0;Agf;Ca;Aiu;Nh;Abk;Ada;JNE	cz;Ft;Dr;Uc;Hq;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;ba:;BjS;AaH;AtD;AhO;AnB;AxC;Mf;AdR;Tq;Xp;Pp;Gq;AdZ;Im;Cn;AaN;Afz;Af1;bb:;Bbq;Ao7;Axm;Ce;MOVB	$0, (R8)(R9*1);Aau;bc:;MOVL	R10, 96(SP);AdS;MOVBLZX	(R8)(R9*1), DI;MOVL	DI, 200(SP);LEAL	(DI)(R10*1), R13;BjT;Asg;BrQ;BfF;JCC	bg;AoB;Acx;Ds;Aaw;Ap9;Aac;Cc;Bj;Ap8;MOVQ	SI, 168(R10);MOVQ	48(R10), SI;Ec;JLS	cy;MOVQ	40(R10), SI;Ca;Bs9;Nh;AcM;CMPQ	R15, R8;JNE	cx;Pm;Bt;Aik;Bw;Af;Bm;Ag;Bc;Bv;Fu;Adj;bd:;AlP;Aac;Cc;Bj;Ap8;MOVQ	SI, 168(R10);MOVQ	48(R10), SI;Ec;JLS	cw;MOVQ	40(R10), SI;Ca;BmV;Nh;Abk;Aw8;JNE	cv;Ft;Bt;Uc;Vo;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;be:;AdQ;AdW;AcA;AhN;AnA;Nu;Amy;JHI	bf;Mf;AdR;Tq;AdS;Tz;Pp;Gq;AdZ;Cn;Akd;Aoa;Wo;bf:;MOVQ	SI, 280(SP);AkF;Bn0;Beg;LEAL	(AX)(R9*1), BX;Bgo;Av;Df;Nw;Ab;Ah;Am;Bh;Je;Akd;Mf;AdR;Tq;Aoa;AdS;AaR;Pp;MOVQ	280(SP), R8;Bko;Aem;bg:;Ck;JEQ	bi;MOVL	R15, 60(SP);MOVQ	R8, 272(SP);Bds;AfS;ADDL	R15, R10;Bb;Ag4;Aa;Kj;Ai;Ab;Ah;Am;Bh;Abp;Mf;AdR;Tq;Xx;Aoa;Bnm;AdS;AaR;Pp;Bkk;Oh;bh:;Kj;Hp;Aa;Ab;Ah;Am;Bh;Je;Mf;AdR;Tq;Xx;Aoa;Bnm;AdS;AaR;Pp;Bkk;bi:;Ao7;ADDL	DI, (R8)(R11*1);AaN;Afz;bj:;AdS;MOVBLZX	(R8)(R9*1), R15;ADDL	(R8)(R12*1), R15;AaO;Id;bk:;MOVL	192(SP), R10;MOVBLZX	(R8)(R10*1), DI;ADDL	(R8)(R12*1), DI;Bsa;Anr;CMPL	CX, DI;JHI	bl;Vo;MOVL	196(SP), R13;MOVL	$0, (R8)(R13*1);Ayd;Adl;bl:;Ad0;BeR;AyD;MOVBLZX	R13B, AX;AzI;Bku;Fr;JLT	bm;CMPL	CX, DI;Aig;AdF;JMP	c1;bm:;BkH;SUBL	DI, CX;Aaj;AbK;Ux;Ac6;Bi;Tc;bn:;CMPL	R13, $-32;JCC	bp;CMPL	R13, $-62;JCC	bo;Ux;Ac6;Bi;Tc;bo:;ANDL	$31, R13;Ba4;Cl;JMP	bx;bp:;CMPL	R13, $-17;JLS	bu;ADDL	$-240, AX;Bku;CMPL	R13, $-12;JLS	bq;Ux;Ac6;Bi;Tc;bq:;LEAL	1(DI), R13;BqX;BlJ;SHRL	$4, R13;MOVQ	·_consts+80(SB), BX;ADDL	BX, R13;BeR;AyD;MOVLQSX	AX, BX;BTL	BX, R13;JCS	br;Ux;Ac6;Tq;Bi;Tc;br:;Aob;ANDL	$63, R13;Bd1;ORL	AX, R13;Ba4;Amo;Ag6;Ux;Ac6;Tq;Ane;Tc;bs:;LEAL	2(DI), AX;ArQ;XORL	$-128, AX;MOVBLZX	AL, BX;CMPL	BX, $63;JLS	bt;Ux;Ac6;Tq;Ane;Tc;bt:;MOVL	$3, BX;Ut;bu:;ANDL	$15, R13;Ba4;BtO;BeH;ArQ;LEAL	1(DI), BX;BqR;MOVL	BX, 200(SP);SHRL	$5, BX;MOVLQSX	BX, BX;BTL	BX, AX;JCS	bv;Ux;Ac6;Tq;Bi;Tc;bv:;MOVL	200(SP), AX;ANDL	$63, AX;MOVL	$2, BX;bw:;Bd2;AbU;ORL	R13, AX;Bku;CMPL	BX, CX;Ajw;Acp;Atf;Tq;bx:;LEAL	(DI)(AX*1), CX;Dx;BqC;XORL	$-128, CX;AbV;Amp;JHI	by;Bd2;ORL	CX, R13;Ba4;LEAL	1(AX), R13;Aig;Akg;AwO;JMP	c1;by:;Ux;Ac6;Hp;Tc;bz:;Ux;Ac6;Tq;c0:;Bq8;Aig;Aa0;c1:;MOVB	R13B, (R8)(R10*1);AaN;MOVL	168(SP), CX;AaR;Pp;MOVL	196(SP), R13;c2:;JHI	ak;JMP	cb;c3:;Nf;LEAL	132(R9), R10;MOVL	R10, 184(SP);MOVL	(R8)(R12*1), DI;Ad0;Bpm;Ao1;BrP;LEAL	(R13)(AX*1), BX;ADDL	$140, R9;AtX;MOVL	(R8)(R9*1), DX;MOVL	(R8)(R10*1), R9;AwD;JCC	c7;BkU;Bao;BkD;Bp;Afc;AcO;Ie;Cc;Bj;Abl;Aex;Agh;Ec;JLS	di;Agf;Ca;MOVQ	(SI)(R8*1), DX;Nh;AcM;Axa;JNE	dh;Pm;Dr;Bw;Af;Bm;Ag;Bc;Bv;Fu;AbF;c4:;AlO;AqG;Cc;Bj;Au5;Bos;BnE;Ec;JLS	dg;Bny;Ca;MOVQ	(SI)(R8*1), CX;Nh;Abk;CMPQ	CX, R8;JNE	df;Ft;Gk;Qn;Bw;Gu;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;c5:;MOVL	180(SP), DX;Vf;MOVL	R8, (SI)(DX*1);MOVL	188(SP), DX;Anz;Zi;Jf;JHI	c6;Mf;AkO;Pp;Ack;AkD;Gq;AoD;Cn;Vl;Asq;An7;JMP	c7;c6:;MOVQ	SI, 296(SP);Atc;BcY;Avt;Bgp;LEAL	(AX)(R10*1), DX;Av;Df;Vs;Ab;Ah;Am;Bh;Je;As4;Mf;Asq;An7;AaR;Pp;Ack;AkD;Bnq;Sc;Bng;c7:;Abr;JEQ	c9;Bl6;MOVQ	R8, 288(SP);Au2;LEAL	(R9)(AX*1), BX;Ds;AbL;Fr;JEQ	c9;Aa;Ai;Bbb;Ab;Ah;Am;Bh;Abp;Mf;AiD;MOVQ	288(SP), R8;Xh;An7;AaR;Pp;Ack;JMP	c9;c8:;Fr;JEQ	c9;Aa;Zk;Bbb;Ab;Ah;Am;Bh;Je;Mf;AiD;MOVQ	288(SP), R8;Xh;An7;AaR;Pp;Ack;c9:;Bl4;ADDL	R13, (R8)(R11*1);BjX;Bl;AgY;ca:;BjX;MOVB	$0, (R8)(DX*1);AjK;cb:;Ayd;Mf;Aa4;cc:;MOVL	116(SP), BX;Br6;Cl;cd:;MOVBLZX	(R8)(DX*1), BX;ADDL	(R8)(R12*1), BX;Br6;Anr;CMPL	CX, BX;JHI	ce;AsO;MOVL	$0, (R8)(CX*1);MOVB	$0, (R8)(DX*1);JMP	cu;ce:;Ah3;So;BiA;MOVBLZX	DIB, R9;BjY;Bl4;Ck;JLT	cf;Bi;JMP	ct;cf:;SUBL	BX, CX;Aaj;Ag9;Bi;Oj;cg:;CMPL	DI, $-32;JCC	ci;CMPL	DI, $-62;JCC	ch;Bi;Oj;ch:;Be1;Atk;Hj;JMP	cq;ci:;CMPL	DI, $-17;JLS	cn;ADDL	$-240, R9;Bl4;CMPL	DI, $-12;AjJ;Bi;Oj;cj:;LEAL	1(BX), DI;ArR;Pl;SHRL	$4, DI;MOVQ	·_consts+80(SB), R12;ADDL	R12, DI;So;BiA;MOVLQSX	R9, R12;BTL	R12, DI;JCS	ck;Bi;Oj;ck:;ANDL	$63, R11;SHLL	$6, R9;Aqk;Bsi;Amo;JNE	cl;Ane;Oj;cl:;LEAL	2(BX), DI;ArR;Bpp;MOVBLZX	DIB, R9;CMPL	R9, $63;JLS	cm;Ane;Oj;cm:;MOVL	$3, R9;Ae8;cn:;BeW;Atk;MOVQ	·_consts+72(SB), R9;ADDL	DI, R9;Ahi;LEAL	1(BX), R11;AdD;Aa6;SHRL	$5, R11;BbK;BTL	R11, R9;JCS	co;Bi;Oj;co:;Be3;Pl;Acw;Ar2;cp:;Bo6;Gi;ORL	R11, DI;Atk;CMPL	R9, CX;JEQ	cs;cq:;LEAL	(BX)(R9*1), CX;Dx;BqC;XORL	$-128, CX;AbV;Amp;JHI	cr;SHLL	$6, DI;ORL	CX, DI;Atk;LEAL	1(R9), CX;JMP	ct;cr:;Gf;cs:;Bq7;ct:;MOVB	CL, (R8)(DX*1);cu:;Hp;Aa;Uq;cv:;Mn;Bq;Ae;Ad;cw:;Ac;cx:;Io;Bq;Ae;Ad;cy:;Ac;cz:;Gg;Bq;Ae;Ad;d0:;Ac;d1:;Gg;Bq;Ae;Ad;d2:;Ac;d3:;Gg;Bq;Ae;Ad;d4:;Ac;d5:;Gg;Bq;Ae;Ad;d6:;Ac;d7:;Bt;Bq;Ae;Ad;d8:;Ac;d9:;Bt;Bq;Ae;Ad;da:;Ac;db:;Gg;Bq;Ae;Ad;dc:;Ac;dd:;Gg;Bq;Ae;Ad;de:;Ac;df:;Av;Bq;Ae;Ad;dg:;Ac;dh:;Au;Bq;Ae;Ad;di:;Ac;dj:;Av;Bq;Ae;Ad;dk:;Ac;dl:;Mn;Bq;Ae;Ad;dm:;Ac;Gn

TEXT ·Fn286(SB), $224-20
Dh;Dg;Dk;Ee;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Ea;Aa;a0:;As;AbM;MOVL	DI, 148(SP);Il;Ahb;Aji;JCC	a1;Qc;Fw;a1:;ArK;Jv;Fj;Ab;Ah;Awb;Bo;Bc;Bv;Aix;Bb;Ic;Gi;Av;Ao;An;Mm;AnT;a2:;Bu;Pc;Cw;AgK;Abw;Aak;Lb;a3:;Gz;MOVQ	R8, 160(SP);Asp;MOVL	SI, 100(SP);Pa;a4:;Bg;Cl;Sh;Bn;a5:;Av;Ao;An;Ke;Lv;Bcg;a6:;Dv;Jd;JGE	a7;Gj;Ab;Al;Aj;Ak;Ao;Ea;Aa;a7:;Dv;Bg;Br;Ab;Ah;Aah;Bo;Aa;Db;AhF;BiS;Ip;Ab;Ah;Be9;Bo;Bc;Aix;Bb;Abx;Av;Ao;An;Ke;AnT;Bcg;Pa;a8:;Bv;Ve;Qf;BgP;Ac3;JCC	a9;Av;Ao;An;Ke;Lv;Bcg;Pa;a9:;Bf8;Aao;CMPL	R9, $63;Mu;CMPL	R9, $33;Ti;aa:;Kk;LEAL	16(R9), R10;MOVL	R10, 144(SP);BqN;MOVQ	160(SP), R12;ADDL	(SI)(R12*1), R11;MOVL	R11, (SI)(R12*1);Bh3;MOVL	R13, 140(SP);BrK;BfX;JHI	ab;AyI;MOVB	$0, (SI)(R10*1);Pb;ab:;Aig;AqJ;MOVBQSX	(AX), AX;MOVBLZX	AL, BX;Ate;Bb;JLT	ac;Ph;Ur;ac:;SUBL	R11, R15;AgJ;Nl;No;Gt;ad:;CMPL	AX, $-32;JCC	af;CMPL	AX, $-62;JCC	ae;No;Gt;ae:;ANDL	$31, AX;AoA;Kd;Fc;af:;CMPL	AX, $-17;AjC;ADDL	$-240, BX;Ate;CMPL	AX, $-12;Ae1;No;Gt;ag:;LEAL	1(R11), AX;Bit;Oq;SHRL	$4, AX;BtS;BeC;ADDQ	SI, R13;AyD;MOVLQSX	BX, AX;BTL	AX, R13;Ajq;AsD;No;Gt;ah:;ANDL	$63, DI;SHLL	$6, BX;ORL	BX, DI;Atm;AwT;Ws;AsD;MOVL	$2, R15;Gt;ai:;LEAL	2(R11), R13;Ahn;XORL	$-128, R13;MOVBLZX	R13B, AX;Bfp;AjB;AsD;MOVL	$2, R15;Gt;aj:;Gu;AoJ;Af1;MOVL	$3, DI;AsD;Kx;ak:;BeV;AoA;MOVQ	·_consts+72(SB), BX;ADDL	AX, BX;MOVBLZX	(BX)(SI*1), BX;LEAL	1(R11), DI;Qb;BkW;SHRL	$5, DI;BbG;BTL	DI, BX;JCS	al;No;Gt;al:;Gu;Xh;ANDL	$63, R9;MOVL	$2, DI;am:;Bd1;Zb;ORL	AX, R9;AcA;Bfz;Yq;Zl;Acq;an:;ADDL	DI, R11;Eu;MOVBLZX	(R11)(SI*1), R11;Bpq;Afi;AwM;JHI	ao;Bd1;ORL	R11, AX;AoA;LEAL	1(DI), R11;Ur;ao:;Atq;Gt;ap:;Acq;aq:;Bq9;Bbh;ar:;Bih;as:;An;Bes;MOVL	BX, 112(SP);Br1;Dv;Hk;Ahx;SUBL	DX, DI;Av;Df;Ab;Ah;Am;Bh;Bfa;Fe;Ay;Cd;Ed;LEAL	84(R8), R9;Bbs;LEAL	88(R8), R10;Bli;AyV;AjS;LEAL	92(R8), R13;Ba6;BrK;Ei;MOVL	(R9)(SI*1), CX;Ac7;JCC	av;Bap;LEAL	(R15)(R15*1), DI;Aq7;CMOVLCS	DI, R12;Amz;Ani;CMOVLHI	R12, DI;BkV;AeC;Cf;Nm;MOVQ	·_consts+48(SB), R12;AeJ;At;Rq;AuR;AuF;Su;JLS	ex;AuC;Aq;BsR;Bth;Fy;Wi;JNE	ew;Pm;Au;Fs;Bw;Ch;Bm;Ci;Bc;Bv;Ff;Rh;at:;BtM;AeJ;At;Rq;AuR;AuF;Su;JLS	ev;AuC;Aq;BsR;Bth;AiM;Wi;JNE	eu;Aga;Au;Br;Cj;Bw;Ch;Wg;Ci;Do;Fg;Po;Cq;Cn;au:;Akj;Akf;AkI;Afv;Ahv;Bg6;Pr;Tp;AfT;Ab1;Hp;Xp;MOVL	68(SP), AX;Acy;Ed;av:;MOVL	R12, (SI)(R10*1);Bav;LEAL	(CX)(R11*8), DI;Cr;MOVL	$2, (SI)(DI*1);BpA;AxO;Dx;Baf;Ig;aw:;Av;Hn;ax:;Ed;Tp;Afw;Ab1;Ax;Nz;Pr;ay:;Be;Az;JGE	az;Au0;Au;Ab;Al;Aj;Ak;Ay;Aiy;Ba;az:;AzA;Afp;Gy;Gl;Au;Br;Ab;Ah;Be8;Bo;Bc;Ff;Bb;Ado;Xy;AaM;AyU;CMPL	DI, $59;Yx;Cb;Hk;Av;Aw;Ab;Ah;Aah;Bo;Aa;Db;Bd;Kz;b0:;Cb;Hk;Av;Aw;Ab;Ah;Aah;Bo;Ay;Cd;Ei;Ed;Tp;Afw;Ab1;Ig;b1:;Av;Ax;Lz;b2:;Be;Az;JGE	b3;MOVQ	CX, 176(SP);Ab;Al;Aj;Ak;Alj;Ba;Aa;b3:;AhF;BiT;Dd;JEQ	et;Bf9;JEQ	es;Py;Jv;Aw;Ab;Ah;Aah;Bo;Bc;Xy;Pn;Bb;Wv;Mx;b4:;Gj;Bw;Ah8;b5:;Be;Az;JGE	b6;Bn6;Av;Ab;Al;Aj;Ak;Bc;Bco;AaM;Ba;b6:;AyU;Bfx;Ajt;CMPL	DI, $64;Ag5;Ld;BqI;Xv;ADDL	(DX)(R9*1), R8;MOVL	R8, (DX)(R9*1);Afy;Bro;AgI;JHI	b7;MOVL	$0, (DX)(SI*1);Bid;My;b7:;Acy;ADDQ	DX, R12;MOVBQSX	(R12), R12;AyB;Bsr;El;JLT	b8;Qc;JMP	bm;b8:;SUBL	R8, R11;Oc;Rp;Ph;Oi;b9:;CMPL	R12, $-32;JCC	bb;CMPL	R12, $-62;JCC	ba;Ph;Oi;ba:;Be2;AoW;Cl;Aau;bb:;CMPL	R12, $-17;AjI;ADDL	$-240, R13;Bsr;CMPL	R12, $-12;JLS	bc;Ph;Oi;bc:;LEAL	1(R8), R12;Aym;Sf;Bpb;BtR;AvG;ADDQ	DX, R12;MOVBQSX	(R12), R12;MOVLQSX	R13, AX;BTL	AX, R12;JCS	bd;Ph;Oi;bd:;ANDL	$63, R15;Bd2;ORL	R13, R15;MOVL	R15, (DX)(SI*1);AeN;Aax;MOVL	$2, R11;Oi;be:;LEAL	2(R8), R12;Aym;XORL	$-128, R12;AyB;CMPL	R13, $63;JLS	bf;MOVL	$2, R11;Oi;bf:;AjZ;Oh;bg:;ANDL	$15, R12;AoW;BtP;ADDL	R12, R13;Bil;LEAL	1(R8), R15;MOVBLZX	(DX)(R15*1), R15;Ub;SHRL	$5, R15;BbN;BTL	R15, R13;JCS	bh;Ph;Oi;bh:;ANDL	$63, AX;Sf;Atd;Afj;bi:;SHLL	$6, R15;Xb;ORL	R15, R12;AoW;Amn;JEQ	bl;bj:;ADDL	AX, R8;Cm;BqL;XORL	$-128, R8;Rs;AwX;JHI	bk;SHLL	$6, R12;ORL	R8, R12;AoW;LEAL	1(AX), R8;JMP	bm;bk:;AdY;bl:;Bq4;Ad8;bm:;Bqz;bn:;Bi4;LEAL	-48(R8), R11;BfH;JCC	bo;Cl;Yu;bo:;Cb;Hk;Av;Fj;Ab;Ah;Awb;Bo;Bc;Xy;Ff;Bb;Aqn;Nn;Ld;Xv;Afy;Ak7;AaM;bp:;Bb;Adu;Bi4;AgK;Ajr;Aak;AbL;bq:;Bi2;BaA;JMP	ds;br:;CMPL	DI, $41;JEQ	ca;LEAL	-48(DI), R8;Ye;JCC	bs;Cl;Ae6;bs:;Cb;Hk;Av;Fs;Ab;Ah;Awb;Bo;Bc;Xy;Ff;Bb;Aqn;Nn;Ak7;AaM;bt:;Bb;Afb;AyU;CMPL	DI, $95;Ajs;CMPL	DI, $45;JNE	c9;bu:;Ali;MOVL	(DX)(DI*1), DX;AkL;JMP	dg;bv:;Cb;Hk;Av;An;Ao;Ab;Ah;Am;CALL ·Fn285(SB);Bo;Ay;Ly;Bb;JNE	cr;Alp;Nf;LEAL	132(R9), R10;MOVL	(R10)(R8*1), CX;ADDL	$136, R9;MOVL	(R9)(R8*1), DI;Bj;Gl;Au;Azo;Ab;Ah;Am;Bh;Bfa;Fe;Ay;Cd;Afx;Qf;Ahd;Xf;Azf;Ei;AhE;Ahw;Aq8;JCC	by;Atb;BpY;Ams;CMOVLCS	DI, R10;BfD;AbW;CMOVLHI	R10, CX;Baw;Ne;AeC;Ds;Adw;AcO;Fk;At;Ew;AuX;BcH;Co;JLS	cx;Bcz;Aq;Ia;BcO;Fy;Dp;JNE	cw;Pm;Au;Fs;Bw;Ch;Bm;Ci;Bc;Bv;Ff;JMP	bx;bw:;AiO;Fk;At;Ew;AuX;BcH;Co;JLS	cv;Bcz;Aq;Ia;BcO;AiM;Dp;JNE	cu;Aga;Au;Uc;Cj;Bw;Ch;Wg;Ci;Do;Fg;Po;Cq;Cn;bx:;Akj;Vi;AkI;Afv;Azb;Axy;Pr;Xf;AhE;AdZ;Ua;Aon;Af4;Mm;by:;BaH;Bsy;Bqa;bz:;Ne;MOVL	$2, (SI)(DI*1);c0:;Gw;Baf;Adl;c1:;Afx;Xf;AhE;Ax;Nz;Pr;c2:;Be;Az;JGE	c3;Au0;Au;Ab;Al;Aj;Ak;Ay;Aiy;Ba;c3:;AzA;Afp;Gy;Gl;Au;Br;Ab;Ah;Be8;Bo;Bc;Aix;Bb;Afc;Bv;AnT;Cw;Bf2;Ro;Dv;Hk;Av;Aw;Ab;Ah;Aah;Bo;Aa;Db;Bd;JMP	c6;c4:;Dv;Hk;Av;Aw;Ab;Ah;Aah;Bo;Ay;Cd;Ei;Afx;Xf;AhE;Adl;c5:;Av;Ax;Lz;c6:;Be;Az;JGE	c7;MOVQ	CX, 200(SP);Ab;Al;Aj;Ak;ApB;Ba;Aa;c7:;AhF;BiT;Dd;JEQ	ct;Bf9;JEQ	cs;Py;Jv;Aw;Ab;Ah;Aah;Bo;Bc;Xy;Pn;Bb;JNE	c5;JMP	c1;c8:;Av;AcI;Hn;c9:;Av;AcI;Hn;ca:;Ld;BqI;Xv;ADDL	(DX)(R9*1), R8;MOVL	R8, (DX)(R9*1);Lc;Qe;Abs;JHI	cb;MOVL	$0, (DX)(SI*1);Bid;Ag0;cb:;Af4;BeO;MOVBQSX	(R10), R10;ArV;Bsh;Cu;JLT	cc;Qc;JMP	cq;cc:;SUBL	R8, R9;Jy;JNE	cd;Hj;Ae8;cd:;CMPL	R10, $-32;JCC	cf;CMPL	R10, $-62;JCC	ce;Hj;Ae8;ce:;Av1;BaF;Cl;JMP	cn;cf:;CMPL	R10, $-17;JLS	ck;ADDL	$-240, R11;Bsh;CMPL	R10, $-12;JLS	cg;Hj;Ae8;cg:;LEAL	1(R8), R10;BqJ;Or;SHRL	$4, R10;BtS;ADDL	R13, R10;BeO;MOVBQSX	(R10), R10;MOVLQSX	R11, R13;BTL	R13, R10;JCS	ch;Hj;Ae8;ch:;Be3;Bo6;ORL	R11, R12;AoW;AgL;Afe;Ar2;Ae8;ci:;LEAL	2(R8), R10;BqJ;XORL	$-128, R10;ArV;AwM;AjJ;Ar2;Ae8;cj:;AjZ;JMP	cm;ck:;ANDL	$15, R10;BaF;MOVQ	·_consts+72(SB), R11;ADDL	R10, R11;BqK;LEAL	1(R8), R12;Aym;Vn;SHRL	$5, R12;At7;BTL	R12, R11;JCS	cl;Hj;Ae8;cl:;ANDL	$63, R13;Or;AfZ;Afj;cm:;SHLL	$6, R12;Rr;ORL	R12, R10;BaF;CMPL	AX, R9;JEQ	cp;cn:;ADDL	AX, R8;Cm;BqL;XORL	$-128, R8;Rs;AwX;JHI	co;SHLL	$6, R10;ORL	R8, R10;BaF;LEAL	1(AX), R8;JMP	cq;co:;AoD;cp:;Bq4;Vt;cq:;Bqz;Ag0;cr:;Au;Bw;Hn;cs:;Ea;Afx;Xf;AhE;Mo;Adl;ct:;Ea;Afx;Xf;AhE;Mo;Adl;cu:;Bt;Ae;Ad;cv:;Ac;cw:;Bt;Ae;Ad;cx:;Ac;cy:;Ax;AaM;cz:;Be;Az;JGE	d0;MOVQ	DX, 168(SP);Av;Ab;Al;Aj;Ak;Bc;MOVQ	168(SP), DX;AaM;Ba;d0:;Bi3;Gy;Zv;Av;Sd;Ab;Ah;Be8;Bo;Bc;Aix;Bb;JNE	d1;Bv;AnT;Cw;Bf2;JNE	d5;Dv;Hk;Av;Aw;Ab;Ah;Aah;Bo;Aa;Db;Bd;JMP	d3;d1:;Dv;Hk;Av;Aw;Ab;Ah;Aah;Bo;Bc;Xy;Ff;AaM;Ag0;d2:;Av;Ax;Lz;d3:;Be;Az;JGE	d4;AuM;Ab;Al;Aj;Ak;Alk;Ba;Aa;d4:;AhF;BiT;Dd;JEQ	de;Bf9;JEQ	dd;Py;Jv;Aw;Ab;Ah;Aah;Bo;Bc;Xy;Pn;Bb;JNE	d2;JMP	cy;d5:;Afv;Cw;Arr;AhC;AnA;AaK;MOVL	(SI)(R12*1), BX;AeO;JCC	d8;Bgz;Abs;Awi;Ac8;Ar5;Bfl;MOVL	R8, 96(SP);Aqq;Gm;JNE	d6;BoF;Agz;At;LEAQ	-1(DX), R11;Bc3;BcF;Ks;JLS	dc;Bcx;Aq;BmB;BcK;Fy;Gx;JNE	db;Ar;Av;Fj;Ch;Ap;Ci;Bc;Bv;Fu;JMP	d7;d6:;BtL;Agz;At;LEAQ	-1(DX), R11;Bc3;BcF;Ks;JLS	da;Bcx;Aq;BmB;BcK;Zw;Ac9;JNE	d9;Ar;Av;Dy;Ch;Ap;Ci;Do;Fg;Hb;Cq;Cn;Fx;d7:;AhC;Bad;Atz;Afw;MOVL	(SI)(R10*1), R9;AxB;AaK;Nv;Vt;Ko;Acs;AkU;d8:;Apd;MOVL	BX, (SI)(R12*1);LEAL	(BX)(R8*8), BX;Fz;MOVQ	$0, (SI)(BX*1);Hk;Bl;Sh;Bn;d9:;Ax;Ae;Ad;da:;Ac;db:;Ae;Ad;dc:;Ac;dd:;Se;Pr;Gb;Ag0;de:;Se;Pr;Gb;Ag0;df:;Vr;Ali;Gj;Nr;dg:;Be;Az;JGE	dh;Av;Ab;Al;Aj;Ak;Bc;Ba;dh:;Cb;Hk;Av;Aw;Ab;Ah;Aah;Bo;Aa;Db;AhF;BiS;Ip;Ab;Ah;Be9;Bo;Bc;Aix;Bb;JEQ	di;AaM;Ali;Gj;Nr;JMP	dg;di:;Bv;Ve;Qf;BgP;Ac3;JCC	dj;Vr;Ali;Gj;Nr;JMP	dg;dj:;Bf8;JEQ	df;Bcg;Asn;Dv;Hk;Nr;SUBL	DX, DI;Av;Azo;Df;Ab;Ah;Am;Bh;Bfa;Fe;Ay;Cd;Afx;Qf;Ahd;Xf;Azf;Ei;AhE;Ahw;Aq8;JCC	dm;Bao;BpY;Ams;CMOVLCS	DI, R10;BfD;AbW;CMOVLHI	R10, CX;MOVL	CX, 104(SP);Ne;AeC;Ds;JNE	dk;AcO;Fk;At;Ew;AuX;BcH;Co;JLS	dq;Bcz;Aq;Ia;BcO;Fy;Dp;JNE	dp;Pm;Au;Fs;Bw;Ch;Bm;Ci;Bc;Bv;Ff;JMP	dl;dk:;AiO;Fk;At;Ew;AuX;BcH;Co;JLS	do;Bcz;Aq;Ia;BcO;AiM;Dp;JNE	dn;Aga;Au;Uc;Cj;Bw;Ch;Wg;Ci;Do;Fg;Po;Cq;Cn;dl:;Akj;Azl;AkI;Afv;Azb;Axy;Pr;Xf;AhE;AdZ;Ua;As4;Af4;Mm;dm:;BaH;Bsy;Bqa;Tb;dn:;Bt;Ae;Ad;do:;Ac;dp:;Bt;Ae;Ad;dq:;Ac;dr:;AhB;Vr;Ld;Xv;Afy;ds:;Be;Az;JGE	dt;Av;Ab;Al;Aj;Ak;Bc;Ba;dt:;Cb;Hk;Av;Aw;Ab;Ah;Aah;Bo;Aa;Db;AhF;BiS;Ip;Ab;Ah;Be9;Bo;Bc;Ff;Bb;JEQ	du;AhB;AaM;Ld;Xv;Afy;JMP	ds;du:;Bv;Ve;Qf;BgP;Ac3;JCC	dv;AhB;Vr;Ld;Xv;Afy;JMP	ds;dv:;Bf8;JEQ	dr;Xv;MOVL	(SI)(R9*1), DI;Hr;LEAL	16(R10), R11;MOVL	(R11)(SI*1), R11;AaH;Bpk;Dc;JEQ	dw;Aa2;Ad7;LEAL	12(R10), R13;MOVL	(R13)(SI*1), R13;Aa5;MOVQ	R15, 152(SP);Vl;Ii;JMP	eo;dw:;ArW;dx:;Bfo;JEQ	e1;Afv;Bjs;AjS;Ab1;Ahw;AdP;Azd;Ac7;JCC	e0;AkF;BgE;Ac5;Awg;Amz;Anj;Bfj;Aif;AcQ;Cv;JNE	dy;AlN;AvX;At;Wy;AlG;Alv;Ox;JLS	em;Als;Aq;BsX;ApU;Fy;Yf;JNE	el;Ft;Av;Lf;Bw;Ch;Du;Ci;Bc;Bv;Ff;JMP	dz;dy:;AlQ;AvX;At;Wy;AlG;Alv;Ox;JLS	ek;Als;Aq;BmG;ApU;MOVQ	Ty5(SB), R15;Ari;JNE	ej;Ft;Av;Sd;Js;Bw;Ch;Du;Ci;Do;Fg;Po;Cq;Cn;dz:;Va;Ki;MOVL	R8, (SI)(DI*1);Afx;Azh;Bg7;Lv;Ve;AdP;Ab1;Nd;Xp;Aov;Aim;Xv;e0:;Bls;Bsd;LEAL	(DX)(R11*8), R12;Sf;MOVL	$1, (SI)(R15*1);Pr;Mm;Ao3;Vm;Nx;Tc;e1:;Azz;Bie;MOVL	R12, (SI)(R9*1);MOVBLZX	(SI)(DX*1), DI;LEAL	(DI)(R12*1), R10;Ad3;Lc;AnD;Jf;JHI	e2;AyI;Bie;JMP	ei;e2:;Tz;AvY;MOVBQSX	(R11), R11;MOVBLZX	R11B, R13;BlF;Dc;JLT	e3;Kd;JMP	eh;e3:;Avt;Jy;JNE	e4;Hj;AjL;e4:;CMPL	R11, $-32;JCC	e6;CMPL	R11, $-62;JCC	e5;Hj;AjL;e5:;AgC;Bll;Cl;JMP	ee;e6:;CMPL	R11, $-17;JLS	eb;ADDL	$-240, R13;BlF;CMPL	R11, $-12;JLS	e7;Hj;AjL;e7:;BpD;LEAL	1(R11), R11;Eu;Ahl;BaX;SHRL	$4, R11;BtR;ADDL	AX, R11;AvY;MOVBQSX	(R11), R11;MOVLQSX	R13, AX;BTL	AX, R11;JCS	e8;Hj;AjL;e8:;ANDL	$63, R15;Bd2;ORL	R13, R15;MOVL	R15, (SI)(R8*1);AgL;JNE	e9;Ar2;AjL;e9:;Bgr;LEAL	2(DI), DI;Cr;Qb;Bpp;Bix;AwM;JLS	ea;Ar2;AjL;ea:;AjZ;JMP	ed;eb:;ANDL	$15, R11;Bll;BtP;ADDL	R11, R13;Ahn;Bgr;Bg2;Cr;Qb;AfU;SHRL	$5, DI;BbG;BTL	DI, R13;JCS	ec;Hj;AjL;ec:;Be3;BaX;Acw;Afj;ed:;SHLL	$6, R15;Gi;ORL	R15, DI;Atm;CMPL	AX, R9;JEQ	eg;Pl;ee:;LEAL	(R10)(AX*1), DI;Cr;Qb;Bpp;Gi;CMPL	DI, $63;JHI	ef;Bo6;ORL	DI, R11;Bll;LEAL	1(AX), DI;JMP	eh;ef:;AoD;eg:;Bq9;Vs;eh:;MOVB	DIB, (SI)(DX*1);ei:;AuK;Ar4;Sh;Bn;ej:;Mn;AcK;Ae;Ad;ek:;Ac;el:;Au;Ae;Ad;em:;Ac;en:;AvF;eo:;AfX;BlG;Be;Az;JGE	ep;Bou;Av;Ab;Al;Aj;Ak;Bc;Aej;Ns;Ve;Xv;Ho;Mi;AaH;AnJ;Bm3;Ba;MOVL	l0+8(FP), AX;ep:;LEAL	4(R13), DX;Eg;Zc;AwF;JNE	eq;MOVL	(SI)(R15*1), DX;Ao5;Ew;ADDL	(SI)(R8*1), DX;Bon;Av;Sd;Nx;Ab;Ah;Am;Bh;Av6;Fe;Ay;Cd;Ei;Bb;JEQ	er;MOVL	l0+8(FP), AX;Lz;Ns;Ve;Xv;Ho;Mi;AaH;AnJ;Bm3;eq:;Ik;Amx;JNE	en;Xl;JMP	dw;er:;Lz;Ve;Xv;Hr;AaH;MOVL	92(SP), AX;JMP	dx;es:;Ea;Ed;Tp;Afw;Ab1;Mo;Ig;et:;Ea;Ed;Tp;Afw;Ab1;Mo;Ig;eu:;Io;Ae;Ad;ev:;Ac;ew:;Io;Ae;Ad;ex:;Ac;Gn

TEXT ·Fn287(SB), $168-24
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Ah7;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;LEAL	60(BX), R10;LEAL	(CX)(CX*4), R11;BdX;LEAL	120(BX), R12;MOVL	R12, 108(SP);LEAL	124(BX), R13;AtH;MOVL	(R13)(R9*1), R15;BlS;ADDL	(R9)(R10*1), R11;MOVL	(R12)(R9*1), R10;Ds;Lj;MOVQ	R9, 128(SP);Aid;Aia;Vo;Mr;Aa4;De;Ad2;De;Bla;De;Blb;Aa4;Og;a1:;ADDL	$16, R11;MOVW	R15, (R9)(R11*1);LEAL	(R15)(SI*1), R11;LEAL	128(BX), CX;BkG;MOVL	(CX)(R9*1), DX;AwG;JCC	a6;Ad6;BpR;Cu;La;Ap9;AvT;Ha;Fv;Ej;Fp;Yg;JLS	ai;Fo;Hd;AcD;Alx;AcM;Um;Pw;Bx;Af;Bm;Ag;Bc;Bv;Fu;Cg;a2:;AlO;AqH;Ha;Fv;Ej;Fp;Yg;Ae1;Fo;Hd;MOVQ	(R9)(R8*1), DX;Zs;AiN;Axb;Pd;Ais;Qn;Mp;Kj;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a3:;AaF;AdW;AcA;Ake;AnA;Nu;Amy;JHI	a4;Dy;Vm;Sf;Ni;Xl;Kp;Aa;Fd;Bk;Ab0;Pa;a4:;Beg;Amd;Dc;Wp;Dy;Vm;Sf;Ni;Xl;Kp;Aa;Fd;Bk;Ab0;Pa;a5:;Bdr;MOVQ	DI, 112(SP);AkF;LEAL	(AX)(R9*2), BX;LEAL	(AX)(R12*2), DX;Av;Df;Nw;Ab;Ah;Am;Bh;Je;Aa;Akc;Fd;Bk;Ab0;AnG;Bks;MOVQ	152(SP), R9;Xk;Aiv;a6:;LEAL	(SI)(SI*1), R11;Dc;Yl;MOVQ	R8, 120(SP);AfX;Bom;LEAL	(R10)(R15*2), BX;Cj;Nw;Ab;Ah;Am;Bh;Je;Aa;Akc;Fd;MOVQ	120(SP), R8;Bm1;Ho;Ab0;AnG;a7:;Blf;BrU;LEAL	(DI)(SI*1), R11;MOVL	R11, (R9)(R13*1);LEAL	(DI)(SI*1), SI;LEAL	1(SI), SI;MOVL	(R9)(CX*1), DI;CMPL	DI, SI;Ajn;ADDL	DI, DI;Aw6;Bff;Arg;Ani;Bfm;AkJ;LEAL	(DI)(DI*1), BX;Cu;Ll;MOVQ	·_consts+48(SB), SI;Fk;At;Fv;Ej;Fp;Fa;Adh;Fo;Aq;Aba;Ib;Yc;Co;Nl;Bx;Af;Bm;Ag;Bc;Bv;Fu;Jh;a8:;MOVQ	·_consts+56(SB), SI;Fk;At;Fv;Ej;Fp;Fa;JLS	ac;Fo;Aq;Aba;Ib;Zw;Co;Kc;Ar;Qn;Kj;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a9:;Ahx;Az5;AoE;Afr;BrY;LEAL	1(R11), BX;Ab0;AoM;Ni;Zj;Xl;Kp;Av;aa:;BsE;Blf;LEAL	(R10)(R11*2), CX;Dx;MOVW	$0, (R9)(CX*1);Ej;Bn;ab:;Dr;Ax;Ae;Ad;ac:;Ac;ad:;Dr;Ax;Ae;Ad;ae:;Ac;af:;Au;Dn;Ae;Ad;ag:;Ac;ah:;Bt;Bq;Ae;Ad;ai:;Ac;aj:;ADDL	$2, R10;AkX;BkO;MOVL	104(SP), CX;Ack;ak:;Fv;Ob;JGE	al;Ao1;Aty;Bq;Ab;Al;Aj;Ak;AhX;An;Fd;Bk;MOVQ	128(SP), R9;Xj;Aom;Ab0;Ack;Bks;Qs;Aa;al:;Hq;MOVWLZX	(CX)(R9*1), CX;Cf;Yq;Aw7;AgV;LEAL	(DI)(R13*2), R12;Eh;MOVWLZX	(R12)(R9*1), R12;AmA;SETNE	R12B;Xb;Js;Akz;ORL	R11, R12;AeL;JCC	am;Fi;Fc;am:;Bg8;an:;Oo;Aif;AtE;Aor;Aom;Ab0;Gt;ao:;Oo;Ai;AoH;AdF;MOVL	R13, 52(SP);Aor;Oo;Gt;ap:;Aw7;Up;Oo;LEAL	1(R13), CX;MOVQ	AX, 136(SP);Bl;BkB;Bl;Bkz;Bb9;aq:;AgO;AmC;Rm;Atu;AnG;Oz;ar:;LEAL	16(R11), CX;Aos;MOVW	DX, (R9)(CX*1);Ej;Bn

TEXT ·Fn3(SB), $0-8
Dh;Dg;Bn

TEXT ·Fn31(SB), $120-28
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Bat;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;Aru;AxW;Act;BrC;IMUL3L	$28, R12, R12;ADDL	(R9)(R10*1), R12;AkV;LEAL	-27(R12), R10;AoS;LEAL	-26(R12), R13;BlK;LEAL	-28(R12), R15;AtK;De;Fw;a1:;Ao;Bk;Mg;Nb;Ach;AfH;Sa;Ni;Ge;Fd;a2:;AkL;LEAQ	-1(R8), BX;Az;JGE	a3;Ap1;Ab;Al;Aj;Ak;Ao;Nr;Fd;Bk;Aer;Mg;Ach;AfH;Sa;Ba;Aa;a3:;Gz;Bdj;BrV;BfJ;JLE	ac;CMPL	R11, $36;Kc;Bbh;MOVBLZX	(R9)(R11*1), R11;Dc;Yw;Cv;Abx;LEAL	12(CX), R11;Ai5;Ha;Me;Qt;Qr;Bgf;JLS	bu;Qq;Hd;MOVQ	(R11)(R9*1), DX;BnN;Fh;Yf;JNE	bt;Auh;Br;Yb;Af;Ap;Ag;Aa;Db;Dl;Acg;Mm;MOVB	$1, (CX)(R8*1);Aw;Arv;Qp;MOVW	R9, (CX)(R8*1);AxX;ADDQ	R8, CX;Apq;Bj;Bs;Bz;CMPQ	SI, CX;JLS	bs;By;SHLQ	$4, CX;MOVQ	(SI)(CX*1), R8;MOVQ	8(CX)(SI*1), DX;Iv;Fa;Ag5;Ar;Ai;Af;Ap;Ag;Aa;As;Xz;Om;AgE;JLS	a4;AgF;SETCS	DIB;Gi;Hh;a4:;Gz;Al3;Lu;Avs;Ai8;AlM;AeG;Ahj;AlY;ORL	R9, R8;AeG;MOVBLZX	(R8)(SI*1), DI;Gz;ANDL	$7, R8;Ml;Dy;SHRL	CX, DI;Ami;Df;a5:;En;Ck;Rk;CMPL	CX, $40;Sw;CMPL	CX, $123;Hx;Gb;Cl;Mq;Jq;a6:;Gb;Cl;Mq;Jq;a7:;Gb;Cl;Mq;Jq;a8:;CMPL	DI, $2;Rb;Gb;Bl;Ev;Jq;a9:;LEAL	16(CX), SI;Fk;At;AdB;Ez;Ep;Es;JLS	bq;Eo;Aq;Jl;Km;Fy;Jz;Afa;Ar;Br;Af;Ap;Ag;Bc;Pn;Bb;Mu;Bl;Jq;aa:;Xy;Bki;Fz;MOVB	$1, (DX)(BX*1);Aw;Avz;MOVW	$2, (DX)(BX*1);Zv;Cl;Cx;Bn;ab:;CMPL	R11, $92;Lm;LEAL	8(CX), R8;Ie;Cc;Ew;Cs;Da;Pt;JLS	bo;Cz;Ca;Bs3;BcN;Bf;Iy;AbK;Ar;Br;Ai;Af;Ap;Ag;Aa;Kl;Bd;Ao;Fd;Bk;Mg;Ach;AfH;Sa;Ig;ac:;BfH;Pd;Yz;Ai5;Ha;Be;Li;MOVQ	48(AX), BX;AmH;JLS	bm;MOVQ	40(AX), BX;Hd;MOVQ	(BX)(R9*1), R12;MOVQ	8(R9)(BX*1), R9;Bf;Mt;Adt;Ad7;Auh;NOTL	DX;AqL;Br;Df;Yb;Af;Ap;Ag;Aa;As;AfG;Mm;Pg;Bd;Ps;Aax;AiI;Bjx;Cf;Nl;Ai;Nj;ad:;Cb;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;AiI;Cj;AfG;ae:;Cf;Aar;Hi;af:;Dc;Uo;ag:;LEAL	16(CX), R11;Ai5;Ha;Me;Qt;Qr;Bgf;JLS	b8;Qq;Hd;MOVQ	(R11)(R9*1), BX;BnN;MOVQ	Ty0(SB), R11;Bgd;Adp;Auh;Br;Yb;Af;Ap;Ag;Bc;Bv;Ff;Bb;Rd;Av;Ao;Bk;Mg;Ach;AfH;Sa;Ni;Fd;Ig;ah:;Xz;Cw;Bu;Ws;Bl;Uq;ai:;Cb;Hk;Av;Hy;Dy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Lz;AoJ;Xz;aj:;Bb;Aaq;Os;LEAL	8(R8), R9;Apg;Aop;XORL	$1, R10;AfW;Ur;ak:;AxL;Qx;Cy;Jj;Ej;Fp;Qz;Ae2;Fo;Ct;Air;MOVQ	8(DI)(R8*1), DI;Fy;Kt;Uv;Ald;Br;Ko;Af;Ap;Ag;Bc;Pn;MOVL	64(SP), DI;TESTL	DI, AX;Sx;Xy;Vf;Cm;Ayc;AdV;Cm;Ayc;As2;Cm;Ayc;Ih;LEAL	-20(R8), R9;Ce;MOVL	(R9)(DX*1), DI;Ck;Yp;Bn7;Ap5;MOVQ	R9, 88(SP);LEAL	-24(R8), SI;Eq;Any;Av;Ai;Ab;Ah;Am;Bh;Abp;MOVQ	88(SP), DX;Aes;BiG;Bc;Bw;BcP;al:;Aw;Avz;Bmm;MOVW	DI, (DX)(BX*1);Fc;am:;Bl;Cx;Bn;an:;Zv;Cl;Cx;Bn;ao:;Dr;Ae;Ad;ap:;Ac;aq:;Gb;Sc;AaU;Bq;Os;ar:;Be;Az;JGE	as;Zu;Av;Ab;Al;Aj;Ak;Bc;Ot;Xz;Os;Sc;AaU;Ba;as:;Fk;At;Me;Bc3;BcF;Ks;JLS	b6;Bcx;Aq;BmB;Abe;Bf;Gx;Yx;Ar;Av;Fj;Hq;Af;Ap;Ag;Aa;As;Xz;Om;En;Cf;Nm;Ai;Rh;at:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Xz;au:;Cf;Th;Gb;Bq;av:;Bmm;AgH;AgQ;Lw;LEAL	4(DX), DI;Apn;MOVW	R8, (SI)(DI*1);Gy;Zv;Av;Aol;Df;Ab;Ah;Am;Bfb;Bo;Ay;Ly;Bb;Ti;Alo;Au;Ao;Mg;Ach;AfH;Sa;Ax;Zt;Fd;Bk;Ig;aw:;Lz;Fc;ax:;Os;AxR;MOVW	$1, (SI)(R9*1);AmO;Fk;At;Ew;Bon;MOVQ	48(CX), R9;Co;JLS	b4;MOVQ	40(CX), R9;Aq;MOVQ	(R9)(SI*1), AX;Ny;Fh;Gx;Rn;Ar;Av;Fj;Af;Ap;Ag;Aa;Ip;Aol;Ao;Ab;Ah;Am;Bfb;Bo;Bc;Pn;Bb;Tj;ApH;Av;Ao;Mg;Ach;AfH;Sa;Ax;Zt;Fd;Bk;ay:;LEAL	8(CX), R8;Ie;Cc;Ew;Cs;Da;Pt;AjG;Cz;Ca;Bs3;BcN;Bf;Iy;Wv;Ar;Br;Ai;Af;Ap;Ag;Aa;Kl;En;Ao;Fd;Bk;Mg;Nb;Ach;AfH;Sa;Ge;Fw;az:;Cl;b0:;Zv;Cx;Bn;b1:;Fq;Ae;Ad;b2:;Ac;b3:;Ae;Ad;b4:;Ac;b5:;Ae;Ad;b6:;Ac;b7:;Mn;Agr;Ae;Ad;b8:;Ac;b9:;AfG;Bq;AiI;ba:;Be;Az;JGE	bb;Zu;Ab;Al;Aj;Ak;Ot;AfG;AiI;Ba;Aa;bb:;Sc;Fk;At;Mz;Gv;Jc;Gc;JLS	bk;Jb;Aq;Xu;Agl;Bf;Iy;JNE	bj;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Xz;Om;En;Cf;Ag3;Ai;Wn;bc:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Xz;bd:;Cf;Rp;AfG;Bq;be:;Vf;Lg;AbT;Af7;LEAL	4(R10), R11;LEAL	12(R10), R12;ADDQ	SI, R12;AbQ;Bp;MOVL	l3+20(FP), R9;Aef;CMOVLNE	R15, R9;MOVW	R9, (SI)(R11*1);MOVLQSX	(R12), SI;AiK;Da;Co;JLS	bi;Cz;Aq;MOVQ	(R9)(SI*1), R12;Ny;Fh;Mt;Ag4;Ad7;Bx;Kj;Af;Bm;Ag;Aa;Ip;Aol;Ao;Ab;Ah;Am;Bfb;Bo;Bc;Bv;Fu;Bb;Adr;Av;Ao;Mg;Nb;Ach;AfH;Sa;Kp;Ni;Ge;Fd;Bk;Fw;bf:;AhV;MOVWLZX	(SI)(DX*1), DX;Awz;JEQ	bg;Cl;Cn;Jq;bg:;Aos;DECL	(SI)(DX*1);Cl;Cn;Jq;bh:;Gk;Ae;Ad;bi:;Ac;bj:;Fq;Ae;Ad;bk:;Ac;bl:;Gk;Ae;Ad;bm:;Ac;bn:;Fq;Ae;Ad;bo:;Ac;bp:;Ef;Ae;Ad;bq:;Ac;br:;Ef;Ax;Ae;Ad;bs:;Ac;bt:;Au;Ae;Ad;bu:;Ac;Gn

TEXT ·Fn314(SB), $216-36
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Bmp;BsF;Cp;Cr;Eq;Dt;Dx;Cm;AxW;Aiw;Bid;MOVB	$0, (DX)(SI*1);Brq;MOVL	$0, (DX)(R10*1);MOVW	$0, (DX)(CX*1);Ayc;MOVL	(R11)(DX*1), R15;MOVL	R15, 108(SP);DECL	R15;JEQ	a0;MOVQ	AX, m+0(FP);MOVL	R9, l5+28(FP);Bn5;MOVQ	DI, 192(SP);Bou;BlL;MOVQ	R10, 176(SP);MOVQ	CX, 168(SP);MOVQ	R8, 160(SP);Bln;Arv;Fz;AyT;AvE;AdK;BlW;Aj1;MOVL	BX, 72(SP);Ht;AaG;Fw;a0:;Aeu;Bn;a1:;Aa;Af1;Xg;Aa0;Aa5;AlD;Va;Xi;Bm8;a2:;AtK;Abu;AcT;JGE	a3;Aa2;Ath;Qu;Ab;Al;Aj;Ak;AaI;Agc;AfL;Aej;Ns;Afs;Xg;AfO;Sa;Abg;a3:;MOVQ	R12, 136(SP);IMUL3L	$28, R15, AX;IMUL3L	$28, CX, R15;LEAL	(R15)(R8*1), R15;LEAL	-56(R15), R15;Et;BrL;MOVL	(R15)(DX*1), R9;AvC;BdE;LEAL	(AX)(R8*1), R10;Bp;Adc;LEAL	84(BX), R13;Bhw;Aqe;IMULL	R9, R12;Axk;Bpu;Bm0;Hh;a4:;Id;a5:;Dt;AaE;MOVL	(R10)(DX*1), R13;Sq;AeX;LEAL	44(R13), R12;Aqe;Bd9;AcX;Iq;a6:;Acx;SHRL	$3, R13;ANDL	$1, R13;Ao4;Aoq;a7:;El;Abx;Sq;If;a8:;Bp;Yv;Sq;If;a9:;Bpy;Bhr;Eh;Aj5;LEAL	(R9)(R12*2), R12;Eh;Aqe;El;Rl;Sq;aa:;AgP;ADDL	$40, R13;MOVWLZX	(DX)(R13*1), R12;Gd;ab:;Av3;Bee;Ao4;ac:;Af5;MOVWLZX	R12, R13;MOVL	R13, 100(SP);ADDL	$-65534, R13;Nl;Tv;Xw;Xr;Vk;Kw;ad:;Wh;Wr;MOVL	(R11)(DX*1), R12;AmA;Adu;Tv;Xw;Xr;Vk;Kw;ae:;LEAL	72(BX), R13;AnF;BgG;AbY;Bpu;Amv;Rc;Gf;MOVBLZX	(DX)(CX*1), CX;Gh;JCS	br;af:;LEAL	2(R9), CX;Bij;Gh;JCS	ag;Tv;Xw;Xr;Vk;Kw;ag:;Tv;AqW;Ajq;Xw;Xr;Vk;Kw;ah:;Ahc;Xw;MOVL	R9, (DX)(R11*1);Xr;LEAL	(R13)(DI*2), DI;Cr;MOVW	R12, (DX)(DI*1);ai:;Bak;AtT;MOVBLZX	(DX)(SI*1), DI;Ck;Re;Ou;Nk;aj:;MOVL	(R15)(DX*1), DI;ADDL	$36, DI;BrB;AdI;AeL;JCS	ak;ADDL	$44, R12;Aqe;Bd9;AcX;Rg;ak:;Bed;AcX;al:;LEAL	(AX)(R8*1), R13;Bhm;Ek;Afm;Bg8;Amr;JHI	am;Xw;Xr;Ou;Nk;am:;MOVQ	R10, 152(SP);MOVQ	R15, 144(SP);BlK;LEAL	(AX)(R8*1), R11;LEAL	20(R11), R11;Eu;Avl;As1;NOTL	CX;AvF;AvH;LEAL	72(BX), DI;MOVL	DI, 120(SP);El;BdU;Xb;Bps;AkG;MOVQ	136(SP), BX;Tu;Mw;an:;Dc;SETEQ	AL;AbU;AvG;AvF;Asz;Ab3;Mi;ao:;Be;Az;JGE	ap;MOVL	R12, 40(SP);BkP;MOVL	R13, 44(SP);Aa;Ab;Al;Aj;Ak;Bkr;Agc;Aej;AnK;Tu;MOVQ	152(SP), R10;Mi;MOVL	40(SP), R12;MOVL	44(SP), R13;MOVQ	144(SP), R15;Ba;ap:;Brx;LEAL	36(AX), R9;Qe;SHLL	$3, R9;SUBL	R9, AX;LEAL	(AX)(R13*1), R9;Ce;Qe;Zl;Amj;Bp;Th;LEAL	44(AX), R11;Aqd;Bpa;AgA;Ur;aq:;Bkw;Bea;AcW;AdY;Akh;ar:;Dc;Oy;Bp;Rh;as:;Bu;Nm;Bp;Rh;at:;LEAL	(R8)(R12*2), R11;Eu;Aqd;Dc;Ti;Bp;au:;Ol;LEAL	40(AX), R11;Aqd;Sz;av:;AdY;Be4;Bpd;aw:;Bo3;AtC;ADDL	$-65534, R11;Wu;Bp;Ig;ax:;Oc;AeZ;AfR;BpS;ADDL	(DX)(DI*1), R11;Nw;BqH;AgD;JCS	b1;Bp;AnK;ay:;Ro;LEAL	36(AX), R9;Qe;Bp;Tj;Wc;Kz;az:;LEAL	48(AX), R9;AbZ;Bp;Ado;Wc;Kz;b0:;Wc;MOVB	$1, (DX)(R9*1);LEAL	52(AX), R11;AbY;Dc;Ys;Ji;b1:;LEAL	1(R11), DI;MOVBLZX	(DI)(DX*1), DI;MOVQ	192(SP), R11;MOVB	$1, (DX)(R11*1);AgD;JCS	b6;Bp;Rn;AnK;Bc6;b2:;LEAL	44(AX), R11;Aqd;Bpa;AgA;Wm;b3:;AnK;b4:;Bea;AcW;Wc;AdY;b5:;DECL	CX;Tf;Asz;Tv;Afs;Ab3;Xw;Xr;Pq;AfL;Nk;b6:;Bc6;Ji;b7:;Alk;MOVB	$1, (DX)(CX*1);MOVQ	CX, R9;b8:;MOVB	$1, (DX)(SI*1);Asz;Tv;Afs;Ab3;Xw;Xr;Pq;AfL;b9:;AaE;Jw;JCS	ba;ADDL	$44, R10;Ava;Bo9;Abn;Ta;ba:;Beb;Abn;bb:;Cu;Afa;LEAL	32(BX), R10;AaE;Cu;JEQ	bp;LEAL	68(BX), R10;AaE;LEAL	64(BX), R12;Ase;BrL;ADDL	$66, R15;Avb;LEAL	(R12)(R15*4), R13;Ek;Bt7;LEAL	(R10)(R13*4), R10;LEAL	(R12)(R15*4), R12;LEAL	2(R12), R12;Eh;Bt5;Bcj;MOVWLZX	(R13)(DX*1), R15;LEAL	(R10)(R12*4), R11;AtB;Ds;JNE	bj;El;Ag3;Xw;Xr;Yu;bc:;MOVL	R12, 116(SP);AoP;LEAL	(AX)(R8*1), R15;LEAL	20(R15), R15;Et;MOVQ	R15, 152(SP);Adj;bd:;Xn;Tv;be:;Gp;AiY;JGE	bf;AkP;Aa;Dm;Ab;Al;Aj;Ak;Agc;AfL;Aej;Afs;Ab3;Pi;AaX;AnI;Bcj;Bm3;BcS;Asz;bf:;LEAL	3(R10), CX;Dx;Bij;Cf;AbI;LEAL	2(R10), CX;Dx;Bij;MOVL	(DX)(R15*1), SI;Aw5;AgT;Aej;bg:;LEAL	4(R10), CX;Amv;JHI	bd;Tv;Xw;Xr;Yu;bh:;Hq;MOVWLZX	(DX)(CX*1), CX;MOVW	CX, (DX)(R13*1);Cf;AbJ;Tv;Aej;Xw;Xr;Yu;bi:;Aej;Uy;AkH;Tv;bj:;El;Ads;Xw;Xr;Yu;bk:;AtL;Bpy;Bhr;Eh;MOVQ	R12, 152(SP);bl:;Gp;AiY;JGE	bm;AoS;Aa;Dm;Ab;Al;Aj;Ak;Tv;Agc;AfL;Aej;Afs;Ab3;Mg;AaX;MOVQ	152(SP), R12;Bcj;As8;BcS;bm:;Vl;BoR;CMPL	R15, AX;AbK;LEAL	2(R10), AX;He;MOVBLZX	(DX)(AX*1), AX;MOVL	(DX)(R12*1), R13;BfR;JCS	bo;Bcj;bn:;AvA;Amx;JHI	bl;Xw;Xr;Yu;bo:;MOVQ	160(SP), R10;MOVB	$1, (DX)(R10*1);Xw;Xr;bp:;Zi;Wj;Hx;JMP	bs;bq:;Aa;Bm0;JMP	a0;br:;Aa;Bm0;JMP	a0;bs:;Aa;AlD;JMP	a0

TEXT ·Fn315(SB), $128-16
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Ja;LEAL	84(BX), R9;Bjq;Ah4;Asd;ADDL	$60, R10;Acr;Avd;MOVW	R11, 50(SP);LEAL	(R11)(R11*4), R12;SHLL	$2, R12;ADDL	(R8)(R10*1), R12;LEAL	12(R12), R10;Avc;AoO;LEAL	24(BX), R12;Ao0;LEAL	28(BX), R13;Bba;Bje;Avt;Bbu;MOVL	(R12)(R8*1), DX;Ds;Lj;AlH;BaC;AtL;Bp9;LEAL	(DX)(DI*8), DI;LEAL	-12(DI), DI;LEAL	2(CX), R13;AtJ;Kv;a1:;Ht;a2:;Ama;LEAL	1(R15), R13;ADDL	$32, BX;MOVL	BX, 88(SP);MOVL	(BX)(R8*1), BX;BoO;MOVW	CX, 48(SP);CMPL	BX, R13;JCC	a5;Ba8;Aa2;LEAL	(R15)(R15*2), BX;SHLL	$3, BX;Bes;Cv;Pc;AlN;AvW;Cc;Bj;Bs;Bz;Ec;JLS	ab;By;Ca;Aug;Ju;Yc;Ox;Uu;Bx;Af;Bm;Ag;Bc;Bv;Fu;Hn;a3:;AlQ;AvW;Cc;Bj;Bs;Bz;Ec;JLS	a9;By;Ca;Aug;Aeq;Abk;CMPQ	R15, R8;Ll;Ft;Qn;Sd;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;a4:;Aoy;Zi;Ad3;Qm;MOVL	(SI)(R9*1), R15;MOVWLZX	48(SP), CX;AdW;Zf;Bo1;Nu;Nd;Gq;Cn;Aa;Ns;a5:;LEAL	(DI)(DI*2), R13;Ow;MOVL	$4096, R10;Ax;MOVL	$36864, SI;CMOVLEQ	SI, R10;Abr;JLS	a6;SUBL	DI, R15;Bp9;AeC;Ck;Sw;MOVL	R13, 100(SP);Ad2;AoS;AlH;MOVQ	BX, 104(SP);Axh;LEAL	(DX)(R13*8), BX;LEAL	24(BX), BX;Ab;Ah;Am;Bh;Je;Aa;MOVWLZX	48(SP), CX;Aci;MOVQ	104(SP), BX;Aiv;AdW;Mg;Bo1;Nu;MOVL	100(SP), R13;a6:;LEAL	(DX)(R13*8), DI;BpH;LEAL	22(R15), R15;Et;MOVW	$0, (R8)(R15*1);BpH;LEAL	18(R15), R15;Et;BaG;BpG;LEAL	16(R10), R10;Dt;MOVW	CX, (R8)(R10*1);Axh;LEAL	14(CX), CX;Dx;MOVW	R11, (R8)(CX*1);Axh;Bhd;Dx;MOVW	R9, (R8)(CX*1);Axh;ArB;Dx;Bq5;Cj;MOVQ	$-1, (R8)(CX*1);MOVL	DX, (R8)(R12*1);Pj;INCL	(R8)(CX*1);a7:;Li;Bn;a8:;Io;Bq;Ae;Ad;a9:;Ac;aa:;Io;Ax;Ae;Ad;ab:;Ac;ac:;ADDL	$-24, DI;Nu;ad:;Bj;Em;JGE	ae;MOVL	R15, 60(SP);AkK;Ax;Ab;Al;Aj;Ak;Ao;AhV;An;Vi;Aiv;AdW;Zf;Bo1;Aox;Bkk;Eb;Aa;ae:;AfU;BoT;Aq9;JCS	aj;Lm;LEAL	4(DI), R12;Eh;BoT;MOVWLZX	(R13)(R8*1), R10;BfE;Pd;AxK;Eg;MOVWLZX	(DX)(R8*1), DX;AwG;Yo;BfE;AhV;af:;JCC	ah;Zf;ag:;DECL	R15;Rl;Nu;As8;Ht;Fw;ah:;Zf;Uq;ai:;Ax;Iq;aj:;Nu;AkZ;As8;Fw

TEXT ·Fn316(SB), $216-20
Dh;Dg;Dk;Ee;Jt;Jd;Dw;Ah7;Gj;Ab;Al;Aj;Ak;Ao;An;Ea;Aa;a0:;Bn3;Cp;MOVQ	DX, 184(SP);As6;MOVL	SI, 104(SP);LEAL	-32(SI), DI;Ato;LEAL	24(BX), DI;Atn;Afk;AkJ;Dx;MOVQ	CX, 176(SP);MOVL	(CX)(DX*1), AX;Bah;Hp;Aub;BgK;MOVL	R8, 128(SP);AlA;AxI;Aub;Arp;AtO;AlA;AxV;Aub;ADDL	$-16, SI;MOVL	SI, 120(SP);MOVQ	CX, (DX)(SI*1);Hp;SUBL	DI, CX;BkO;Hz;MOVL	$24, BX;MOVL AX, (SP);MOVL BX, 4(SP);CALL ·gcasmH3(SB);MOVLQSX 8(SP), AX;Bao;Akc;Gw;MOVQ	184(SP), DX;Anm;Azl;LEAL	-20(DI), R8;MOVL	$-1, (DX)(R8*1);CMPL	SI, $-1;Hx;Ay;Tp;Hr;Wb;Lq;MOVQ	136(SP), SI;Rf;a1:;BkI;MOVQ	136(SP), DX;Dv;Do;MOVQ	DX, 168(SI);LEAL	-24(DI), CX;An;Oq;Iu;Ab;Ah;Am;Bh;CALL ·Fn354(SB);Fe;Ay;Ly;Bb;Yn;Alp;Jr;Aj6;Hr;LEAL	56(R10), R11;Bi9;AeO;JLS	a2;LEAL	52(R10), R11;BgG;SHLL	$2, R9;ADDL	(R8)(R11*1), R9;Cg;a2:;LEAL	64(R10), R9;a3:;AcB;Atd;MOVQ	R12, 168(SP);AeE;Bjq;Bbw;LEAL	4(AX), R13;BlG;Bje;LEAL	(R9)(R15*1), CX;AqD;MOVL	(AX)(R8*1), BX;Bi9;MOVL	(R12)(R8*1), DI;CMPL	BX, CX;JCC	a8;MOVL	R11, 108(SP);Bbf;BkN;Bai;IMUL3L	$28, CX, BX;MOVL	BX, 68(SP);Ck;Lb;Au6;So;Cy;Bj;Gl;BcI;Fb;Ae2;BcA;Ct;Jl;Zr;Boy;Qz;Uv;Pm;Au;Bw;Ch;Bm;Ci;Bc;Bv;Fu;Hh;a4:;AlP;Aac;Cc;Bj;Gl;BcI;Ec;Adi;BcA;Ca;BbZ;Aeq;Abk;Um;Pe;Aga;Au;Qn;Bw;Fs;Ch;Wg;Ci;Do;Fg;Hb;Cq;Cn;Fx;a5:;Ahz;Sc;AcA;Azr;Qf;Ho;Jf;JHI	a6;Pr;Nc;Akg;Aup;Aec;Aa5;Gq;Cn;Hr;Oq;Dj;a6:;Avt;IMUL3L	$28, R9, R9;Bp;Rk;Pr;Nc;Akg;Aup;Aec;Aa5;Gq;Cn;Hr;Oq;Dj;a7:;MOVQ	SI, 200(SP);Baq;MOVQ	DI, 160(SP);Aci;LEAL	(AX)(DX*1), BX;IMUL3L	$28, R10, DX;ADDL	AX, DX;Av;Df;Vs;Ab;Ah;Am;Bh;Je;Ay;Nc;Hr;Akg;Aup;AnJ;AkD;Abc;Aco;Bm5;a8:;Bp;Mu;Bk4;AlI;Bdr;IMUL3L	$28, R15, R15;IMUL3L	$28, R9, AX;LEAL	(DI)(R15*1), BX;Dc;Yv;Bb;Mu;Ai;Oq;Au;Ab;Ah;Am;Bh;Abp;Ay;Bce;AfQ;ApA;Nc;Hr;Aup;AnJ;If;a9:;Bb;Mu;Js;Oq;Au;Ab;Ah;Am;Bh;Je;Ay;Bce;AfQ;ApA;Nc;Hr;Aup;AnJ;aa:;Bsa;ADDL	R9, (R8)(R13*1);Tp;MOVL	(R8)(R9*1), DI;ab:;LEAL	28(R10), R11;BaR;Bja;Arq;ADDL	$32, R10;MOVL	(R10)(R8*1), R15;AmC;JCC	ae;Acx;AoP;LEAL	(R12)(R12*2), CX;Aqo;ADDL	$24, CX;Ck;Rl;Au6;So;Cy;Bj;Gl;BcI;Fb;AjD;BcA;Ct;Alc;Zr;Fy;Gx;Td;Ft;Au;Br;Bw;Ch;Du;Ci;Bc;Bv;Fu;Kv;ac:;BtM;We;Cc;Bj;Gl;BcI;Ec;AjB;BcA;Ca;MOVQ	(R8)(SI*1), AX;Aeq;AiM;Gx;Ws;Aga;Au;Fs;Bw;Ch;Wg;Ci;Do;Fg;Hb;Cq;Cn;Fx;ad:;MOVL	112(SP), DX;AdW;Bbr;Ast;MOVL	(SI)(DX*1), R12;Pr;Tp;Asu;Gq;Cn;Oq;ae:;Zi;LEAL	1(R10), R13;BfN;JLS	af;SUBL	R10, R12;BpZ;Aqp;ADDL	$-24, R12;Rc;AkK;AuV;Bdq;Aou;LEAL	(DI)(SI*1), BX;LEAL	48(BX), BX;LEAL	(DI)(SI*1), CX;Bht;Au;Acw;Ab;Ah;Am;Bh;Je;Ay;Aum;Vi;Wb;Tp;Zi;Asu;af:;Aor;LEAL	(DI)(CX*1), BX;AhD;BmJ;BpC;LEAL	40(R13), R13;Ek;BtA;AaH;BmJ;BpC;LEAL	32(R13), R13;Ek;BtA;AsA;BmJ;LEAL	(DI)(CX*1), CX;Bht;Dx;MOVQ	R12, (R8)(CX*1);Atl;Alj;MOVL	BX, (R8)(CX*1);INCL	(R8)(R11*1);LEAL	(R10)(R10*2), AX;Avk;ADDL	(R8)(R9*1), AX;ADDL	$24, AX;Jp;ag:;Bl;ah:;MOVL	104(SP), CX;MOVL	CX, 64(DX);Gl;Sh;Bn;ai:;Ae;Ad;aj:;Ac;ak:;Ae;Ad;al:;Ac;am:;Bt;Bq;Ae;Ad;an:;Ac;ao:;Ef;Dm;Ae;Ad;ap:;Ac;Gn

TEXT ·Fn319(SB), $240-20
Dh;Dg;Dk;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;An;Eb;Aa;a0:;Au0;Hg;AkB;LEAL	-80(R8), R9;Aed;AmR;Bl7;Ash;AxW;AtA;AyW;AtE;IMUL3L	$28, R12, R13;LEAL	(R10)(R13*1), R15;LEAL	-28(R15), R15;Et;MOVL	(R15)(DI*1), R15;MOVL	(R15)(DI*1), CX;Gh;AeX;LEAL	36(CX), DX;BiX;Cv;Sw;Atg;BiX;LEAL	8(DX), R9;LEAL	66(CX), R11;MOVWLZX	(R11)(DI*1), R11;Bjp;Dc;Lj;LEAL	84(R9), BX;LEAL	36(R9), SI;MOVWLZX	(DI)(SI*1), SI;IMULL	SI, R11;LEAL	(R11)(R11*1), SI;ADDL	(DI)(BX*1), SI;Apk;Aiy;Fw;a1:;Fi;a2:;LEAL	(R10)(R13*1), BX;LEAL	-4(BX), BX;Fz;MOVL	(BX)(DI*1), BX;St;Abw;ADDL	$44, CX;MOVWLZX	(DI)(CX*1), CX;Gh;JCC	a4;a3:;INCL	BX;Hh;a4:;BTL	$2, CX;JCS	a5;LEAL	(R10)(R13*1), CX;LEAL	-56(CX), CX;Dx;MOVL	(CX)(DI*1), CX;MOVL	(CX)(DI*1), CX;ADDL	$66, CX;MOVWLZX	(CX)(DI*1), CX;Cf;Aao;LEAL	84(R9), R12;ADDL	$36, R9;Bt1;LEAL	(R10)(R13*1), SI;LEAL	-8(SI), SI;Eq;Bjt;IMULL	R9, CX;LEAL	(CX)(CX*1), R9;ADDL	(DI)(R12*1), R9;LEAL	(R9)(SI*2), SI;Eq;MOVWLZX	(SI)(DI*1), SI;Dd;Aqn;Nn;AvM;Aiy;AhQ;a5:;LEAL	-64(R8), R9;Bk5;LEAL	-36(R8), R9;MOVL	R11, (DI)(R9*1);LEAL	-40(R8), R9;MOVL	BX, (DI)(R9*1);Ahb;MOVQ	$0, (DI)(R9*1);MOVQ	(R15)(DI*1), R9;LEAL	-72(R8), R11;BtG;BpL;LEAL	-24(R9), R9;Ce;MOVQ	(R9)(DI*1), R9;LEAL	-60(R8), R11;BtG;BpL;LEAL	-16(R9), R9;Ce;Bjp;LEAL	-52(R8), R11;BsA;An;Zg;Iq;a6:;LEAL	-72(R8), R13;BbO;LEAL	-60(R8), R13;BbO;BgT;BbO;LEAL	-44(R8), R13;BbO;LEAL	-36(R8), R13;MOVL	$0, (DI)(R13*1);MOVL	BX, R13;Ar7;LEAL	-64(R8), R15;MOVL	R13, (DI)(R15*1);a7:;AoT;LEAL	-72(R8), R13;Ek;MOVQ	R13, 216(SP);Bjd;LEAL	-32(R8), CX;LEAL	-1(R8), DX;Aoo;Ds;Ll;Id;Gt;a8:;LEAL	-48(R8), R11;Blo;Anl;LEAL	36(R15), R10;Aj2;Amt;Yv;Zi;Zg;Id;Gt;a9:;BgV;MOVL	BX, 152(SP);MOVQ	(DI)(BX*1), R12;LEAL	-52(R8), AX;Bam;MOVL	(DI)(AX*1), SI;LEAL	-44(R8), R13;MOVQ	(DI)(R13*1), AX;LEAL	-12(R8), BX;MOVQ	AX, (DI)(BX*1);LEAL	-20(R8), AX;MOVL	SI, (DI)(AX*1);LEAL	-28(R8), AX;MOVQ	R12, (DI)(AX*1);LEAL	-16(R8), AX;MOVL	R11, (DI)(AX*1);AeM;Ajn;Gr;Rf;aa:;SHLL	$3, R10;Bpj;ab:;BgJ;LEAL	(R15)(R11*8), AX;Br;MOVL	AX, (DI)(BX*1);ADDL	$-8, R9;MOVL	SI, (DI)(R9*1);MOVL	R10, SI;MOVQ	R12, (DI)(SI*1);Ah2;Anx;Jo;Ajp;ADDL	$44, R9;Bt1;Amj;Kv;ac:;SHRL	$1, R9;Amj;ad:;Atu;MOVB	R9B, (DI)(R10*1);Ahv;AeL;JCS	ae;BhK;BoP;SHRL	$2, AX;AcW;Hw;ae:;AtG;Bea;AcW;af:;Bb;Pw;LEAL	-36(R8), R12;Ar6;Brk;El;Yn;LEAL	(R12)(AX*2), R12;Eh;MOVWLZX	(DI)(R12*1), R12;ORL	R12, R9;Bp;SETNE	R12B;Ayf;MOVBLZX	R12B, R9;ag:;LEAL	1(AX), R10;MOVL	R10, (DI)(R13*1);Ahv;ah:;AeL;JCC	ai;Ii;Og;ai:;LEAL	36(R12), R10;Brz;Cu;Rm;Ii;Og;aj:;BhS;Brz;ak:;LEAL	-40(R8), R12;ADDL	(DI)(R12*1), R10;AqE;BsB;Bjt;Jx;JCS	al;Akl;MOVL	(DI)(R9*1), R9;LEAL	20(SI), R10;Aj2;LEAL	16(SI), R11;Anl;LEAL	-56(R8), R12;Ar6;Bet;Aj4;BgT;ADDL	R10, R12;MOVL	152(SP), R15;ADDL	(DI)(R15*1), R11;LEAL	-56(R8), AX;Cu;AjY;CMOVLNE	R10, R9;Kx;al:;AnU;Brh;LEAL	(R15)(R11*8), R15;LEAL	7(R15), R15;Et;MOVBLZX	(R15)(DI*1), SI;LEAL	-56(R8), R15;Kj;Qi;Bri;MOVL	(DI)(R15*1), R12;BgT;LEAL	(SI)(AX*1), R11;LEAL	-56(R8), AX;Ii;Bas;am:;MOVL	R11, (DI)(R15*1);LEAL	-56(R8), R15;ADDL	R9, SI;Eq;Avp;AfY;ORQ	SI, R9;MOVQ	R9, (DI)(R15*1);An0;MOVL	(DI)(SI*1), R9;LEAL	1(R9), R15;MOVL	R15, (DI)(SI*1);Xx;MOVL	(SI)(DI*1), BX;LEAL	36(BX), SI;Aj4;CMPL	SI, R15;JHI	an;Aa;An;Aiy;Zi;Zg;AhQ;All;Hj;Gt;an:;AlX;Aqy;LEAL	(BX)(R9*8), SI;Bh4;Eq;MOVQ	(DI)(SI*1), SI;Jx;JCS	ao;LEAL	12(SI), R9;LEAL	8(SI), R15;AqB;MOVL	(DI)(R9*1), R9;Ar8;Aj4;Kb;ao:;Box;SHRQ	$40, R15;Ax;SHRQ	$48, SI;SHRQ	$32, BX;AqM;Nn;MOVBLZX	BL, R9;ap:;BgV;Fz;BeF;MOVL	SI, (DI)(BX*1);Ao6;Aj4;AdY;ADDL	R15, R12;Eh;Ds;CMOVLNE	R10, SI;ADDL	R9, SI;Eq;Avp;BdT;MOVQ	R12, (DI)(R11*1);Aa;An;Aiy;Zi;Zg;AhQ;All;Hj;aq:;Bp;Up;Bn0;Ad9;LEAL	-60(R8), R9;LEAL	-1(R8), R15;BlO;LEAL	-32(R8), R11;AoV;BgR;MOVL	R10, 148(SP);BgV;MOVL	BX, 144(SP);LEAL	-52(R8), R12;Blx;LEAL	-44(R8), R12;Blw;LEAL	-12(R8), R12;AoX;LEAL	-20(R8), R12;Blv;LEAL	-28(R8), R12;Blu;LEAL	-16(R8), R12;BaY;Dx;BcV;Eg;Bn5;LEAL	-36(R8), DX;MOVL	DX, 116(SP);LEAL	-40(R8), DX;MOVL	DX, 112(SP);Axs;Atr;LEAL	-52(R8), DX;AkL;Axs;Ah9;Axs;MOVL	DX, 104(SP);Ce;MOVQ	R9, 192(SP);LEAL	-56(R8), R9;AtQ;LEAL	-52(R8), DX;Att;Axs;AoK;Lc;Akk;MOVL	132(SP), DX;AaI;Rh;ar:;Ai;as:;Vp;Bs;Hz;Sh;Bn;at:;Aa;AnY;au:;Bj;Em;JGE	av;Ax;Ab;Al;Aj;Ak;AaI;MOVL	132(SP), DX;BjE;AiB;Akk;Lc;Qi;Nq;AaH;All;AnY;Eb;Aa;av:;MOVBLZX	(R15)(DI*1), R15;AgJ;JEQ	bm;MOVL	(DI)(R11*1), R15;Ar8;AeM;JCS	ax;LEAL	36(R15), R11;Anl;Dc;Ti;Nq;Mx;aw:;LEAL	48(R15), R11;MOVL	(R11)(DI*1), R11;Dc;Ag4;Nq;ax:;Bjd;MOVL	64(AX), AX;Ds;Yw;Bl;Wo;ay:;Aj2;LEAL	36(R15), R13;Ar7;BfT;Tj;Qi;All;Bl;Wo;az:;Bou;MOVQ	(DI)(BX*1), R11;MOVL	(DI)(R9*1), SI;MOVQ	(DI)(R8*1), BX;MOVQ	BX, (DI)(DX*1);MOVL	SI, (DI)(CX*1);Gu;Ab3;MOVQ	R11, (DI)(R9*1);MOVL	R10, (DI)(R12*1);AeM;JCC	b0;Gr;Rj;b0:;Avl;SUBL	R13, R15;b1:;LEAL	-16(AX), R13;LEAL	(R15)(R10*8), R12;Aek;Bsn;ADDL	$-8, AX;MOVL	SI, (DI)(AX*1);Ao6;MOVQ	R11, (DI)(SI*1);Aij;Bjs;Ac1;JCS	b2;ADDL	$44, R11;MOVWLZX	(DI)(R11*1), R11;AgA;Mc;b2:;SHRL	$1, R11;AgA;b3:;MOVQ	200(SP), R12;MOVB	R11B, (DI)(R12*1);BrX;Sq;JCS	b4;BhM;BoP;SHRL	$2, AX;AcW;Wm;b4:;Ao2;Bea;AcW;b5:;Bb;Adp;AnJ;Brk;Brm;Bb;AbA;LEAL	(AX)(R13*2), AX;He;BoP;ORL	AX, R11;Dc;SETNE	AL;MOVB	AL, (DI)(R12*1);MOVBLZX	AL, R11;b6:;LEAL	1(R13), AX;MOVL	AX, (DI)(R8*1);BrX;b7:;Sq;JCC	b8;Mr;Hi;b8:;LEAL	36(R13), AX;MOVL	(AX)(DI*1), AX;Bb;Rp;Mr;Hi;b9:;ADDL	$56, R13;MOVL	(R13)(DI*1), R13;ba:;Gk;Azp;Bpr;AvK;MOVL	R11, (DI)(R12*1);Bjt;Jx;JCS	bb;MOVL	(DI)(BX*1), R10;LEAL	20(SI), R11;Anl;LEAL	16(SI), R13;Ar7;Azk;Ar8;Bet;Aj4;BeE;BjH;Bpr;Dc;AyK;CMOVLNE	R11, R10;Xp;AtM;AkD;Bbe;Bks;AtL;At1;Ao6;Vm;Af2;Aas;bb:;BjG;MOVL	(DI)(R11*1), SI;LEAL	(R15)(R10*8), R10;BhV;Dt;MOVBLZX	(R10)(DI*1), R10;MOVL	(DI)(BX*1), R13;Ab0;Ar6;BeD;MOVQ	AX, 176(SP);Aon;AkF;Baw;AhR;AoH;bc:;MOVL	SI, (DI)(R11*1);ADDL	R13, R10;Dt;SHLQ	$32, R10;Vn;ORQ	R10, R13;Ake;MOVQ	R13, (DI)(R10*1);MOVL	148(SP), R13;MOVL	(DI)(R13*1), R10;LEAL	1(R10), R15;MOVL	R15, (DI)(R13*1);Auw;MOVL	(R9)(DI*1), AX;LEAL	36(AX), CX;MOVL	(DI)(CX*1), CX;Awt;JHI	bd;AaI;Lf;Aej;Lc;AfZ;Nq;AaH;All;Cl;Wo;bd:;Aqo;SUBL	CX, AX;LEAL	(AX)(R10*8), R10;Ax1;Dt;MOVQ	(DI)(R10*1), R10;Jw;JCS	be;LEAL	12(R10), R15;LEAL	8(R10), AX;AvA;Ar8;MOVL	(DI)(AX*1), AX;Aj2;Aat;be:;Bt;SHRQ	$40, AX;AuQ;SHRQ	$48, R10;Bpe;BeV;Rr;MOVBLZX	CL, R15;bf:;BeD;Bcl;BsC;Tw;Eq;Aj4;Xk;Dt;AvG;Eh;Bb;Aa7;ArZ;CMOVLNE	R8, SI;ADDL	R15, SI;Eq;Avp;BdT;MOVQ	R12, (DI)(R10*1);AaI;Lf;Aej;AaZ;Lc;AfZ;Nq;AaH;All;Cl;bg:;Bb;Nm;Aa;Tu;Ai;Pb;bh:;Vf;Arr;Hr;Ber;AyS;AeO;JCS	bi;Gb;An1;Gu;Lg;As4;Kq;Aem;Oi;bi:;MOVL	R10, 156(SP);Bgz;Abs;Awi;Ac8;Ar5;Bfl;Bbo;IMUL3L	$28, R8, CX;Aol;Gm;JNE	bj;AcO;Qx;Cy;Bj;Bs;Bz;Fb;JLS	bz;By;Ct;Ait;Km;Fy;Kt;AjM;Ar;Br;Af;Ap;Ag;Bc;Bv;Fu;Md;bj:;AiO;Qx;Cy;Bj;Bs;Bz;Fb;JLS	bx;By;Ct;Ait;Km;Zw;Co;Adw;Ar;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;bk:;AsG;AfL;AoE;An1;Anz;Bha;bl:;AoE;MOVL	164(SP), DX;MOVL	AX, (SI)(DX*1);IMUL3L	$28, R9, DX;ADDL	AX, DX;Cl;AgX;bm:;Vf;Arr;Hr;Ber;AyS;AeO;JCS	bn;Gb;An1;Gu;As4;Lg;Kq;Aem;Ae5;bn:;MOVL	R10, 156(SP);Bgz;Abs;Awi;Ac8;Ar5;Bfl;Aea;IMUL3L	$28, R8, CX;Aol;Gm;Ae9;AcO;Qx;Cy;Bj;Bs;Bz;Fb;JLS	bv;By;Ct;Ait;Km;Fy;Kt;Afb;Ar;Br;Af;Ap;Ag;Bc;Bv;Fu;Yu;bo:;AiO;Qx;Cy;Bj;Bs;Bz;Fb;JLS	bt;By;Ct;Ait;Km;Zw;Co;Ag6;Ar;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;bp:;AsG;Bab;AoE;An1;Anz;Bha;bq:;AoE;An2;MOVL	AX, (SI)(BX*1);IMUL3L	$28, R9, BX;LEAL	(BX)(AX*1), DX;Afj;br:;Tu;LEAL	-8(R8), BX;Anv;LEAL	24(DX), R9;BkC;LEAL	-16(R8), BX;MOVQ	(SI)(BX*1), BX;LEAL	16(DX), R9;MOVQ	BX, (SI)(R9*1);LEAL	-24(R8), BX;MOVQ	(BX)(SI*1), BX;LEAL	8(DX), R9;MOVQ	BX, (SI)(R9*1);LEAL	-32(R8), BX;MOVQ	(SI)(BX*1), BX;Eg;MOVQ	BX, (SI)(DX*1);Cn;Nd;Av;Df;Pb;bs:;Dr;Ax;Ae;Ad;bt:;Ac;bu:;Dr;Ae;Ad;bv:;Ac;bw:;Dr;Ax;Ae;Ad;bx:;Ac;by:;Dr;Ae;Ad;bz:;Ac;Gn

TEXT ·Fn320(SB), $32-28
Dh;Dg;Dk;Ee;Fl;Cp;Zj;Bi4;Aoo;Bu;JNE	a0;Bl;Kw;a0:;LEAL	24(BX), R10;Bro;LEAL	36(R8), R12;Aj5;Ac5;Hx;Bl;Kw;a1:;MOVQ	SI, 16(SP);MOVL	R10, 12(SP);AxD;MOVL	R13, 8(SP);MOVQ	(DX)(R13*1), R15;LEAL	20(BX), AX;MOVL	AX, 4(SP);MOVL	(DX)(AX*1), SI;LEAL	28(BX), R10;MOVQ	(R10)(DX*1), AX;LEAL	20(CX), R13;MOVQ	AX, (DX)(R13*1);LEAL	12(CX), R13;MOVL	SI, (DX)(R13*1);LEAL	4(CX), R13;Boh;LEAL	16(CX), R13;MOVL	R11, (DX)(R13*1);Aag;JCC	a2;Gs;Cg;a2:;Aqp;SUBL	R12, R8;a3:;LEAL	-16(R9), R12;Bqf;Dx;MOVL	R13, (DX)(CX*1);LEAL	-8(R9), CX;Ak3;Nx;MOVQ	R15, (DX)(CX*1);Vo;Anm;Jx;JCS	a4;Bev;BdG;Abo;Hh;a4:;SHRL	$1, SI;Abo;a5:;Cr;MOVB	SIB, (DX)(DI*1);Asb;Jo;AeX;LEAL	44(R9), R12;Aqe;Bd9;AcX;Iq;a6:;Aim;Bed;AcX;a7:;El;Yv;LEAL	36(BX), R9;Qe;BrB;Bp;Abx;LEAL	(R9)(R12*2), R9;Ce;BdE;ORL	SI, R9;Bp;BdW;MOVB	R9B, (DX)(DI*1);MOVBLZX	R9B, SI;a8:;LEAL	1(R12), DI;BkQ;Asb;a9:;Jo;Ajn;Ht;Gd;aa:;LEAL	36(R9), DI;AdI;Ck;Kc;Ht;Gd;ab:;LEAL	56(R9), DI;Afk;ac:;LEAL	32(BX), R9;ADDL	(DX)(R9*1), DI;ADDL	DI, SI;MOVL	SI, (DX)(R9*1);AaC;Gh;JCS	ad;MOVL	4(SP), SI;Zd;LEAL	20(CX), DI;Afk;LEAL	16(CX), R8;AdK;Bhj;Qe;ADDL	$24, CX;AaC;LEAL	20(BX), R10;ADDL	DI, R9;MOVL	8(SP), R11;ADDL	(DX)(R11*1), R8;AmQ;Ck;MOVL	$0, DI;CMOVLNE	DI, SI;Nj;ad:;MOVL	8(SP), DI;Bi1;Bqd;LEAL	7(R11), R11;Eu;MOVBLZX	(DX)(R11*1), CX;LEAL	16(BX), R11;MOVL	4(SP), R15;MOVL	(R15)(DX*1), SI;Brt;LEAL	20(BX), R10;LEAL	(CX)(R13*1), R8;AmQ;Pl;Ht;ae:;Bsz;LEAL	16(BX), R11;AvN;Dx;Avn;Af6;ORQ	SI, CX;MOVQ	CX, (DX)(R11*1);MOVL	12(SP), CX;Anm;LEAL	1(SI), R11;MOVL	R11, (DX)(CX*1);MOVQ	16(SP), CX;AaC;LEAL	36(CX), R13;Afm;AeP;JLS	ah;Avl;SUBL	R13, CX;LEAL	(CX)(SI*8), CX;ArB;Dx;MOVQ	(DX)(CX*1), CX;Gh;JCS	af;LEAL	12(CX), SI;Yz;Gw;Rt;AbY;AyR;Of;af:;Agn;SHRQ	$40, R11;Ya;SHRQ	$48, CX;SHRQ	$32, R13;ANDL	$15, R11;AbV;MOVBLZX	R13B, SI;ag:;ADDL	$12, BX;Fz;ADDL	R8, CX;MOVL	CX, (DX)(BX*1);Hq;AaC;Acv;LEAL	(R11)(R9*1), R8;Cm;Dc;CMOVLNE	DI, CX;AvN;Dx;Avn;ORQ	R8, CX;MOVQ	CX, (DX)(BX*1);ah:;Cl;ai:;Cx;Bn

TEXT ·Fn321(SB), $160-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Ja;Az7;LEAL	-80(DI), R9;Aed;BhX;Asi;Ac3;Abv;Aa2;Ail;Aty;LEAL	-28(DI), R11;AkR;LEAL	-60(DI), R12;MOVL	R12, 56(SP);Aa4;Hn;a1:;MOVL	R10, (R8)(R9*1);Ai;a2:;Ato;Bs;Hz;Sh;Bn;a3:;Iu;Ao;AhV;Ns;Ts;Bkj;Ev;An;a4:;Bj;Em;Ajy;MOVQ	R8, 136(SP);AoS;Ax;Ab;Al;Aj;Ak;Ao;An;Ns;Bca;Jr;Mg;Ts;Bkj;Eb;Aa;a5:;LEAL	-1(R10), R13;Bst;LEAL	4(BX), R13;MOVL	R13, 112(SP);IMUL3L	$28, R10, R10;ADDL	(R8)(R13*1), R10;LEAL	-28(R10), R15;Et;Auf;LEAL	-32(DI), R13;AkW;Bdd;LEAL	-20(R10), R15;Auf;LEAL	-24(DI), R13;AtH;Bdd;LEAL	-12(R10), R15;Auf;LEAL	-16(DI), R13;Bdd;LEAL	-4(R10), R15;Ay4;LEAL	-8(DI), DX;MOVL	DX, 100(SP);Ao7;ADDL	$-56, R10;Dt;Asg;MOVL	(R8)(R10*1), R15;AeM;JCS	a9;LEAL	36(R15), DX;Ay0;Cv;Abx;Atg;ADDL	$66, R15;MOVWLZX	(R8)(R15*1), R15;Ay0;Ds;Sw;LEAL	8(DX), BX;Anq;LEAL	84(BX), R9;ADDL	$36, BX;Bt9;IMULL	R15, BX;LEAL	(BX)(BX*1), R15;ADDL	(R8)(R9*1), R15;Jr;Iq;a6:;Gr;a7:;LEAL	-36(DI), BX;MOVL	R15, (R8)(BX*1);LEAL	-64(DI), R15;MOVL	DX, (R8)(R15*1);BmI;LEAL	-72(DI), R15;Bn8;Ahx;An;If;a8:;Ahx;a9:;LEAL	-72(DI), R10;MOVQ	$0, (R8)(R10*1);LEAL	-36(DI), R10;Bra;Ah4;Asg;LEAL	-64(DI), R15;BaG;aa:;Aih;BmI;Sf;Bn8;LEAL	-20(DI), R10;Asg;LEAL	-52(DI), R15;BaG;MOVL	(R8)(R13*1), R10;LEAL	-48(DI), R15;BaG;LEAL	-12(DI), R10;BmI;LEAL	-44(DI), R15;Bn8;LEAL	-73(DI), R10;Ayd;Bj;Bs;Bz;MOVLQSX	CX, R8;Ec;JLS	b6;MOVL	R13, 96(SP);By;Bdk;Ca;Ale;Aeq;MOVQ	Ty6(SB), R12;AmK;Yx;AfX;MOVQ	R15, 128(SP);MOVQ	R8, 120(SP);Aga;LEAL	-72(DI), BX;MOVL	BX, 88(SP);BgL;AoH;ADDL	$-73, DI;AkK;Bw;Af;Wg;Ag;Aa;As;Le;Bir;Ov;Jy;Wl;Jr;AkC;Gd;ab:;Jr;BrW;Jg;AkC;Ac5;JHI	ai;ac:;LEAQ	-1(R10), SI;Bs;Bz;Abb;CMPQ	SI, R10;JLS	b4;By;Bb8;MOVQ	(R11)(SI*1), R13;BcK;MOVQ	Ty6(SB), BX;Od;Rn;Ar;Acl;AfP;Vi;Af;Ap;Ag;Do;Bnv;Po;Bb;Rd;Nj;ad:;Dn;ae:;Be;Az;JGE	af;Boj;Iu;Ab;Al;Aj;Ak;Do;Apy;Ba;af:;Qm;Biq;Ow;Mv;On;Ay1;Ay2;Ac1;JCS	ag;LEAL	36(R11), R12;Ay3;El;Yn;ADDL	$48, R11;Ay2;Dc;Td;ag:;Jj;AiL;ApR;MOVQ	128(SP), R11;Bgi;AjG;ApL;Uf;BsP;AuH;MOVQ	Ty6(SB), BX;Gx;Wv;MOVQ	(DX), R8;Iu;Acl;AfP;Vi;Af;Wg;Ag;Do;Bnv;MOVQ	168(SI), R9;Bb;Nl;Dn;ah:;Jr;Ahs;Ac3;JCC	a3;Uq;ai:;Ns;Gq;Agq;Ba3;Oz;aj:;Iu;Ns;Xj;Ev;Oz;ak:;Aki;Uw;AxB;Bml;ADDL	$12, R12;MOVL	(R8)(R12*1), R13;MOVL	112(SP), R15;MOVL	(R8)(R15*1), AX;AeP;JCC	an;AoZ;LEAL	(R13)(R13*1), R9;AeO;CMOVLCS	R9, R11;CMPL	R11, $8;MOVL	$8, R9;CMOVLHI	R11, R9;Bbu;Bgl;Bb;Te;BoF;Amg;Cc;Me;MOVQ	R11, 168(SI);MOVQ	48(SI), R11;CMPQ	R11, R8;JLS	b0;MOVQ	40(SI), R11;Ca;MOVQ	(R8)(R11*1), AX;BcM;Fy;Gx;Tj;Vy;Iu;Br;Af;Du;Ag;Bc;Bv;Fu;Kx;al:;BtL;Amg;Cc;Me;MOVQ	R11, 168(SI);MOVQ	48(SI), R11;CMPQ	R11, R8;AjF;MOVQ	40(SI), R11;Ca;MOVQ	(R8)(R11*1), R13;BcM;AiM;Od;Wu;Vy;Nv;Iu;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;am:;Acn;Aop;MOVL	R10, (SI)(DX*1);Ast;BrY;LEAL	1(R11), R10;MOVL	112(SP), R15;Gq;AkU;Dm;Mo;AkN;Tz;On;an:;MOVL	R11, (R8)(DI*1);MOVL	AX, (R8)(R15*1);Bgl;ADDL	AX, CX;Cl;Pb;ao:;Aki;Uw;Ahd;Ue;ADDL	$12, R11;Bji;MOVL	112(SP), R13;Bjj;Aq8;JCC	ar;AtC;Axk;Aq1;Awj;BfD;MOVL	$8, R9;Aai;Af5;Bgl;Ds;Tg;Ap9;Aac;Cc;Mz;MOVQ	R10, 168(SI);MOVQ	48(SI), R10;Um;AjE;MOVQ	40(SI), R10;Ca;BsY;Btl;Fy;Gx;Ol;Vy;Iu;Br;Af;Du;Ag;Bc;Bv;Fu;Gt;ap:;AlP;Aac;Cc;Mz;MOVQ	R10, 168(SI);MOVQ	48(SI), R10;Um;JLS	au;MOVQ	40(SI), R10;Ca;BsY;Btl;AiM;Gx;Nm;Vy;Iu;Uc;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;aq:;Acn;Kg;MOVL	R11, (SI)(DX*1);Ast;MOVL	(SI)(DX*1), R10;LEAL	1(R10), R11;MOVL	112(SP), R13;Gq;AdZ;Ua;Dm;Mo;AkN;Aih;ar:;MOVL	R10, (R8)(DI*1);MOVL	R15, (R8)(R13*1);IMUL3L	$28, R9, DX;LEAL	(DX)(R15*1), CX;On;Afj;as:;Ahx;Ay0;LEAL	24(CX), R9;MOVL	DX, (R8)(R9*1);Lt;BmH;LEAL	16(CX), R9;Bn2;Afr;BmH;AbO;Bn2;MOVQ	(R8)(R10*1), DX;Lu;Bn2;Ns;Hp;Iu;Ev;Fw;at:;Ae;Ad;au:;Ac;av:;Ae;Ad;aw:;Ac;ax:;Gg;Ae;Ad;ay:;Ac;az:;Ae;Ad;b0:;Ac;b1:;Ae;Ad;b2:;Ac;b3:;Gg;Ae;Ad;b4:;Ac;b5:;Gg;Qu;Ae;Ad;b6:;Ac;Gn

TEXT ·Fn324(SB), $152-20
Dh;Dg;Dk;Ee;Fl;Cp;Bn3;LEAL	4(BX), SI;En;AxF;Apf;Zd;BbB;Ah4;MOVQ	R10, 128(SP);LEAL	4(DI), R11;Aie;AfU;MOVQ	R12, 120(SP);Ad0;MOVQ	R13, 112(SP);Bas;MOVQ	R15, 104(SP);LEAL	4(DI), AX;Ah1;Ad0;MOVQ	R13, 96(SP);Cr;MOVQ	DI, 88(SP);Fz;MOVQ	BX, 80(SP);Bb6;Oz;a0:;MOVL	(DX)(BX*1), DI;LEAL	(R8)(R8*2), R8;BpE;Ek;BsT;LEAL	(CX)(CX*2), R9;BpF;Et;MOVQ	(R15)(DX*1), R15;Boh;BpE;LEAL	8(R13), R13;BpF;LEAL	8(R15), R15;Et;Bmy;Ek;MOVQ	(DX)(R13*1), R12;Boh;LEAL	(DI)(R8*8), R8;Bho;Cm;MOVQ	(DX)(R8*1), R13;LEAL	(DI)(R9*8), DI;AxJ;Cr;MOVQ	(DX)(DI*1), DI;MOVQ	DI, (DX)(R8*1);MOVL	(DX)(BX*1), DI;LEAL	(DI)(R9*8), R8;Cm;MOVQ	AX, (DX)(R8*1);LEAL	(DI)(R9*8), AX;LEAL	8(AX), AX;He;MOVQ	R12, (DX)(AX*1);LEAL	(DI)(R9*8), AX;LEAL	16(AX), AX;He;MOVQ	R13, (DX)(AX*1);Tt;Bb6;Qj;Uf;Abf;Agb;BnG;a1:;Fv;Ob;JGE	a2;BkM;Aa;Bq;Ab;Al;Aj;Ak;As1;MOVQ	136(SP), DX;Aly;AkA;Bb6;Qj;Abb;Kg;Uf;Abf;Agb;Qs;Tt;a2:;MOVQ	R8, 72(SP);LEAL	(CX)(CX*1), R8;MOVL	R8, 44(SP);ORL	$1, R8;Arh;JHI	a3;Gz;Kv;a3:;MOVL	R8, 56(SP);Afl;LEAL	(R8)(R8*2), R13;LEAL	(R10)(R13*8), R8;BhF;Cm;AdK;AbX;AgI;JHI	a4;Vt;Hh;a4:;LEAL	(R8)(R8*2), R8;SHLL	$2, R8;ADDL	(DX)(R12*1), R8;Lg;Ih;a5:;LEAL	(CX)(CX*2), R12;LEAL	(R10)(R12*8), BX;LEAL	4(BX), BX;Fz;Aj1;Bfr;AeX;Fj;Iq;a6:;LEAL	(BX)(BX*2), BX;SHLL	$2, BX;ADDL	(DX)(DI*1), BX;AoG;Az5;a7:;LEAL	(R10)(R13*8), R11;LEAL	18(R11), R11;Eu;AbY;ANDL	$4095, R11;LEAL	4(R9), DI;Afk;Amr;JHI	a8;Aly;Gz;Qj;Abb;Kg;Uf;Abf;Kv;a8:;Bgv;LEAL	18(DI), DI;Cr;Afk;ANDL	$4095, DI;LEAL	4(R8), BX;Aj1;CMPL	BX, DI;JLS	ab;Gu;IMUL3L	$28, R11, R9;ADDL	(DX)(BX*1), R9;Gu;Aj1;Cm;IMUL3L	$28, DI, DI;ADDL	(DX)(R8*1), DI;Cr;Afk;AqV;Uu;BpM;Ady;Fz;MOVWLZX	(BX)(DX*1), BX;Bgv;AxJ;Cr;Bt2;AqV;Rb;JHI	ab;Aly;Gz;Qj;Abb;Kg;Uf;Abf;Kv;a9:;BpM;LEAL	8(BX), BX;Fz;Aj1;Bgv;ArD;Cr;AdI;AqV;JHI	ab;Aly;Gz;Qj;Abb;Kg;Uf;Abf;Kv;aa:;JLS	ac;ab:;Aly;Gz;Qj;Abb;Kg;Uf;Abf;Xi;Kv;ac:;Aly;Gz;Qj;Abb;Kg;Uf;Abf;ad:;LEAL	(R8)(R8*1), DI;LEAL	2(DI), DI;Aw6;Adi;AdJ;MOVL	44(SP), R12;BpZ;Bp6;LEAL	52(R11), R11;Eu;AbY;Bi0;Amn;AjA;AcB;Hw;ae:;BpS;BdX;ADDL	(DX)(R13*1), R11;AkU;Ts;af:;LEAL	(CX)(CX*2), R13;LEAL	(R15)(R13*8), R10;LEAL	4(R10), R10;Dt;AaE;AwJ;JCS	ag;Aih;Jp;ag:;LEAL	(R10)(R10*2), R10;SHLL	$2, R10;MOVQ	88(SP), R11;BeA;ah:;Bp6;LEAL	66(R11), R11;Eu;AbY;ANDL	$4095, R11;LEAL	4(R9), AX;BiP;Amn;JHI	ai;Tt;Qj;Abb;Kg;Uf;Abf;Agb;Fc;ai:;LEAL	(R15)(R13*8), AX;LEAL	18(AX), AX;He;BiP;ANDL	$4095, AX;LEAL	4(R10), SI;Zd;CMPL	SI, AX;AjD;Af6;IMUL3L	$28, R11, R9;ADDL	(DX)(SI*1), R9;Af6;Zd;Ua;IMUL3L	$28, AX, R10;Bpv;Ua;AbZ;Aw3;Td;BgD;LEAL	64(SI), SI;Eq;Bul;Bp7;LEAL	16(R9), R9;Ce;BdK;Aw3;Re;JHI	al;Tt;AkA;Qj;Abb;Kg;Uf;Abf;Agb;Fc;aj:;BgD;LEAL	56(SI), SI;Eq;Zd;Bp7;ArF;Ce;AbZ;Aw3;JHI	al;Tt;AkA;Qj;Abb;Kg;Uf;Abf;Agb;Fc;ak:;JLS	am;al:;Tt;AkA;Qj;Abb;Kg;Uf;Abf;Agb;Cj;Fc;am:;Tt;AkA;Qj;Abb;Kg;Uf;Abf;Agb;an:;Awu;JNE	a0;MOVQ	72(SP), AX;Bc;BcR;Bn

TEXT ·Fn327(SB), $464-32
Dh;Dg;Dk;Ee;Fl;Zn;Apt;Bmp;Ov;Beh;Dw;Ad1;Ma;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Apo;MOVL	l5+28(FP), R9;AuJ;Aa;a0:;Bnt;MOVL	64(AX), R12;MOVL	R12, 164(SP);LEAL	-48(R12), R13;BlI;MOVL	R13, 64(AX);LEAL	28(CX), R15;MOVL	R15, 356(SP);MOVL	$0, (R11)(R15*1);LEAL	16(CX), DX;MOVL	DX, 352(SP);MOVL	$0, (R11)(DX*1);Ml;MOVQ	DX, 400(SP);Brs;LEAL	-2(R12), R13;MOVL	R13, 348(SP);MOVB	$0, (R11)(R13*1);ADDL	$-4, R12;MOVL	R12, 344(SP);MOVW	$0, (R11)(R12*1);BdZ;MOVL	DI, 340(SP);ADDL	DI, DX;Eg;Brs;MOVL	DX, 160(SP);Bp;JLT	a2;ANDL	$536870911, R9;CMPL	R9, $536870903;Hx;Id;Af5;Id;MOVL	R9, 268(SP);Id;MOVL	R9, 264(SP);Cg;a1:;AcO;Ai5;Ha;AgN;Gv;Jc;Ajk;JLS	cr;Jb;Hd;MOVQ	(R9)(R10*1), R11;MOVQ	8(R9)(R10*1), R9;MOVQ	Ty0(SB), R10;AmJ;AjP;MOVL	l5+28(FP), BX;ADDL	$9, BX;MOVL	BX, 208(SP);MOVQ	(R9), CX;Zj;AlX;In;Yb;Af;Bm;Ag;Bc;MOVQ	32(CX), R11;MOVQ	168(CX), R10;MOVL	356(SP), SI;MOVL	(SI)(R11*1), DI;MOVL	208(SP), R8;ANDL	$536870911, R8;Ao;An1;Fd;Aoj;MOVL	348(SP), R13;AsZ;Bk2;MOVL	AX, 268(SP);MOVL	R8, 264(SP);Aa;Cg;a2:;MOVQ	AX, 416(SP);Bl;Bap;Bl;MOVL	AX, 268(SP);Bl;MOVL	AX, 264(SP);MOVQ	416(SP), AX;a3:;AxL;Bk1;Qk;Bha;ADDL	$32, CX;MOVL	CX, 332(SP);Ank;MOVL	(DI)(R11*1), R8;CMPL	CX, BX;JCC	a6;LEAL	(CX)(CX*1), R9;CMPL	BX, R9;CMOVLCS	R9, BX;CMPL	BX, $8;MOVL	$8, R9;CMOVLHI	BX, R9;MOVL	R9, 260(SP);LEAL	(R9)(R9*2), CX;Aqo;Bu;Lb;BoG;Amg;Cc;AgN;Gv;Jc;Um;JLS	cp;Jb;Ca;MOVQ	(R8)(R10*1), R11;Btm;Fy;Iy;JNE	co;Ais;Br;Mp;Af;Ap;Ag;Bc;Bv;Ff;Hh;a4:;BtJ;ADDQ	BX, R11;Ak9;AgN;Gv;Jc;Bge;JLS	cn;Jb;Al0;MOVQ	(R11)(R10*1), BX;Btf;MOVQ	Ty5(SB), R11;Bgd;JNE	cm;MOVQ	(R10), SI;Fj;AiJ;Af;Ap;Ag;Do;Fg;Po;Cq;Cn;a5:;AzV;Aog;Apd;MOVL	356(SP), R9;Bjy;Arq;An1;Aku;Ain;MOVQ	SI, R11;AaZ;AfY;Abh;Av;Aoj;Aik;MOVL	348(SP), R13;a6:;MOVL	BX, (R11)(R15*1);BgG;LEAL	(R8)(R9*8), CX;BgF;LEAL	20(BX), BX;Fz;MOVB	$1, (R11)(BX*1);MOVL	R8, (R11)(DI*1);BgF;Ady;Fz;MOVL	$0, (R11)(BX*1);BgF;LEAL	12(BX), BX;Fz;MOVL	264(SP), SI;MOVL	SI, (R11)(BX*1);LEAL	(R8)(R9*8), SI;Bh4;Eq;MOVL	$0, (R11)(SI*1);MOVBLZX	(R11)(R13*1), SI;LEAL	(R8)(R9*8), R13;LEAL	23(R13), R13;Ek;MOVB	SIB, (R11)(R13*1);MOVWLZX	(R11)(R12*1), SI;LEAL	(R8)(R9*8), R12;LEAL	21(R12), R12;Eh;MOVW	SI, (R11)(R12*1);LEAL	(R8)(R9*8), SI;LEAL	4(SI), SI;Eq;MOVL	268(SP), R8;MOVL	R8, (R11)(SI*1);Ty;Bsb;MOVL	(R11)(R15*1), SI;Dd;Yl;Ai;Jh;a7:;Ao;LEAL	20(CX), DX;MOVL	(R11)(DX*1), DX;An;AdA;Bsb;ADDL	$12, CX;MOVQ	(R11)(CX*1), CX;Atg;MOVQ	CX, (R11)(DX*1);MOVL	164(SP), CX;Ati;Gv;Bn;a8:;Ef;Aku;Abh;Ai;Boq;a9:;Bmh;Ah6;LEAQ	-1(R10), BX;Az;AgU;MOVQ	R11, 408(SP);Ab;Al;Aj;Ak;Pj;AhT;Aku;MOVQ	408(SP), R11;AsZ;Ba;Aa;aa:;MOVL	(R11)(DI*1), R8;LEAL	(CX)(CX*2), R9;LEAL	(R8)(R9*8), R10;Or;AbQ;Bmm;Bmn;MOVL	(R11)(R12*1), R11;AiK;AiG;Mt;JLS	cl;AiE;SHLQ	$4, BX;MOVQ	(BX)(R12*1), R13;MOVQ	8(BX)(R12*1), R12;AiM;Od;Aha;MOVL	R8, 128(SP);Blm;MOVL	R9, 328(SP);BbY;Aeg;Hq;AlF;Af;Ap;Ag;Do;Fg;Po;AaZ;ANDL	$2, AX;MOVL	AX, 256(SP);Aag;JCC	ac;Bb;Kc;Agg;Acd;Qo;Zt;Jq;ab:;MOVL	328(SP), R8;Fm;LEAL	(R9)(R8*8), R10;Bhg;Dt;LEAL	(R9)(R8*8), R11;LEAL	8(R11), R11;Eu;LEAL	(R9)(R8*8), R12;LEAL	4(R12), R12;Eh;Aj2;Anl;Ar6;AaF;AkT;Sf;AcB;Or;Aoi;Hw;ac:;AaF;LEAL	144(R8), R9;MOVWLZX	(R9)(DI*1), R9;Bb;Wr;Bp;Aby;Agg;Vr;Acd;Qo;Zt;Ig;ad:;Agg;Acd;Qo;Zt;Jq;ae:;Aoi;Vb;LEAL	(R11)(R10*8), R12;LEAL	12(R12), R12;Eh;LEAL	(R11)(R10*8), R13;LEAL	8(R13), R13;Ek;LEAL	(R11)(R10*8), R15;AxQ;Et;Ar6;Ar7;Ar8;Bp;Lm;af:;Bi;AgY;ag:;El;Pw;Ai;Iw;AgY;ah:;MOVQ	·_consts+40(SB), R9;Qx;Cy;Ew;MOVQ	R9, 168(SI);MOVQ	48(SI), R9;Yh;AjJ;MOVQ	40(SI), R9;Ct;MOVQ	(DI)(R9*1), CX;Btc;AiM;AmI;Afe;Aii;AtJ;MOVL	R15, 252(SP);Vy;Iu;Acv;AbW;Af;Du;Ag;Atb;AfQ;Ah8;AlX;Wd;MOVQ	32(R8), R9;Boo;MOVQ	168(R8), BX;Dd;Yo;MOVQ	BX, 360(SP);Nv;Bj2;Vu;Ef;Ab;Ah;Am;Bh;Je;Aon;MOVQ	360(SP), BX;AfQ;Wd;BcB;ai:;Ck;Re;Cj;Nd;JMP	ca;aj:;Ai;AhX;Ix;ak:;Boo;MOVL	CX, 228(SP);MOVL	AX, 204(SP);MOVL	DX, 236(SP);Bmf;MOVL	352(SP), R10;MOVL	(R9)(R10*1), DI;MOVL	DI, 48(SP);Pl;Bo4;Bg3;MOVL	R12, 200(SP);ADDL	$-4, R11;Qo;LEAL	12(R13), R15;MOVL	R15, 348(SP);AuD;Ke;Kx;al:;ADDL	$-16, R11;MOVL	204(SP), AX;MOVL	228(SP), CX;AoL;MOVL	236(SP), DX;am:;MOVL	R11, 196(SP);BlC;Be;Az;JGE	an;Ef;Ab;Al;Aj;Ak;MOVL	228(SP), CX;MOVL	236(SP), DX;Ke;AfG;Wd;BcB;AuD;AfD;Bj8;Qo;AzX;Ba;MOVL	204(SP), AX;an:;St;Up;MOVL	(R9)(R15*1), CX;LEAL	(CX)(R11*1), AX;He;BiR;MOVL	AX, 216(SP);SHLL	$5, AX;ADDL	(R9)(R10*1), AX;He;BiR;LEAL	-1(R12), DX;CMPL	AX, SI;Te;LEAL	20(R13), AX;MOVL	(R9)(AX*1), R10;AzJ;Amu;JCC	ao;BtK;Qx;Cy;Ew;Ap8;MOVQ	R9, 168(R10);MOVQ	48(R10), R9;Yh;JLS	c8;MOVQ	40(R10), R9;Ct;MOVQ	(DI)(R9*1), BX;ApT;AiN;AmH;AjN;MOVL	DX, 320(SP);Bky;Ald;SHLL	$4, R8;Bt;Br;Dy;Ko;Af;Ap;Ag;Do;Bct;Po;Bkc;AzJ;Bbi;MOVL	352(SP), DI;Ar9;MOVL	320(SP), DX;Ke;AfD;Bj8;Qo;AzX;Lv;Hp;ao:;AqX;Ae2;Bpk;Aan;SHLL	$4, DI;Ck;Yq;MOVQ	BX, 392(SP);MOVL	CX, 272(SP);Bop;LEAL	(R11)(CX*1), BX;LEAL	20(BX), BX;LEAL	(R11)(CX*1), CX;AxO;Aa;Ab;Ah;Am;Bh;Je;MOVL	272(SP), CX;MOVQ	392(SP), BX;Ke;ApO;AfD;Qo;AzX;ap:;Axi;Bho;Cm;MOVL	216(SP), R10;AoN;Axi;LEAL	12(R8), R8;Cm;MOVL	236(SP), R10;AoN;Axi;LEAL	8(R8), R8;Cm;MOVL	232(SP), R10;AoN;Axi;BhF;Cm;AsP;AoN;MOVL	CX, (R9)(R15*1);AzY;Bgm;AhP;Cu;Aap;Agg;Vq;Ky;aq:;Agg;Vq;Ig;ar:;BrT;Bkb;LEAL	(R12)(R11*1), R15;Bhn;Et;LEAL	(R12)(R11*1), DI;LEAL	12(DI), DI;Cr;LEAL	(R12)(R11*1), R12;LEAL	8(R12), R12;Eh;LEAL	4(R13), CX;MOVL	(CX)(R9*1), AX;LEAL	1(AX), DX;LEAL	8(R13), R8;Bl0;MOVL	(R8)(R9*1), R8;Bjh;MOVL	(DI)(R9*1), DI;Ano;CMPL	R8, DX;JCC	as;ADDL	R8, R8;BoH;ADDQ	AX, R9;Ha;ArJ;BoB;MOVQ	AX, 168(R13);MOVQ	48(R13), AX;CMPL	DX, R8;CMOVLCS	R8, DX;AwB;Ar5;CMOVLHI	DX, R8;CMPQ	AX, R9;JLS	c6;MOVQ	40(R13), AX;Hd;MOVQ	(R9)(AX*1), DX;MOVQ	8(R9)(AX*1), R9;Zw;CMPQ	DX, SI;JNE	c5;MOVL	R15, 124(SP);Atp;BaY;MOVL	CX, 344(SP);MOVL	R8, 192(SP);Auh;Dy;BdY;Gg;Lf;Yb;Af;Ap;Ag;Do;Bct;Po;Aok;MOVL	192(SP), R8;Bbi;Bkc;MOVL	(DI)(R9*1), DX;LEAL	1(DX), R8;Cj;Ke;AfM;AuD;AaH;Qo;MOVL	124(SP), R15;AdY;AkM;Bbp;as:;Bk6;Blk;SHLL	$5, AX;LEAL	(AX)(R11*1), R8;LEAL	(AX)(R11*1), DX;LEAL	8(DX), DX;Eg;Bsp;Axg;LEAL	28(R12), R12;Eh;AyH;Axg;Bhr;Eh;MOVQ	$0, (R9)(R12*1);Axg;LEAL	16(R12), R12;Eh;MOVL	R15, (R9)(R12*1);Axg;LEAL	12(R12), R12;Eh;MOVL	DI, (R9)(R12*1);LEAL	(AX)(R11*1), R11;AjV;Eu;MOVL	$0, (R9)(R11*1);Cm;Ak4;Dd;Add;LEAL	148(SI), R8;Bgm;at:;Ck;AeY;AgD;JCS	au;Mm;Bgm;au:;LEAL	12(R13), R8;Acd;MOVL	(R9)(R11*1), R12;LEAL	1(R12), R15;LEAL	20(R13), AX;Bjm;Tn;MOVL	(R9)(R8*1), DI;Aq0;JCC	ax;BkI;Bl0;Bky;LEAL	(DX)(DX*1), R12;Ac7;CMOVLCS	R12, R15;AwU;BiM;CMOVLHI	R15, R12;BlB;Avm;Ck;Ol;Au6;Qx;Cy;Ew;Ap8;MOVQ	R9, 168(R10);MOVQ	48(R10), R9;Yh;JLS	c4;MOVQ	40(R10), R9;Ct;MOVQ	(DI)(R9*1), BX;ApT;Au3;AmH;JNE	c3;Aud;Bt;Acv;Ko;Af;Bm;Ag;Bc;Bv;Ff;Sz;av:;AlO;AqH;Ha;Cb;Ap8;MOVQ	DX, 168(R10);MOVQ	48(R10), DX;Axb;JLS	c2;MOVQ	40(R10), DX;Hd;MOVQ	(R9)(DX*1), BX;Btn;AiN;AmH;JNE	c1;Ar;Bt;Fs;Nx;Af;Ap;Ag;Do;Fg;Po;Cq;Cn;aw:;MOVL	344(SP), R8;AhN;BaH;AzY;Br2;LEAL	1(R15), R10;Xe;MOVL	348(SP), R8;Acd;Qo;Ni;Oq;AtM;Ke;Aa5;AuD;ax:;MOVL	R15, (R9)(R11*1);BkR;Avm;LEAL	(R12)(DI*1), R8;LEAL	(R12)(DI*1), R15;AxQ;Et;Bt;MOVL	232(SP), R10;MOVL	R10, (R9)(R15*1);BgB;Ax1;Dt;Bj1;Bbc;BgB;Bhg;Dt;LEAL	-1(CX), R12;MOVL	R12, (R9)(R10*1);Cm;AsP;AoN;MOVL	228(SP), R8;Bu;Tj;ay:;LEAL	144(SI), DI;Bud;Bu;Ajs;MOVL	DI, 348(SP);LEAL	44(SI), R10;LEAL	28(SI), R12;MOVL	R12, 344(SP);LEAL	24(SI), R15;MOVL	R15, 316(SP);LEAL	20(SI), CX;MOVL	CX, 312(SP);ADDL	$16, SI;MOVL	SI, 308(SP);AhJ;LEAL	-32(R11), AX;MOVL	AX, 304(SP);LEAL	-24(R11), DX;MOVL	DX, 300(SP);LEAL	-16(R11), R13;MOVL	R13, 296(SP);ADDL	$-40, R11;MOVL	R11, 292(SP);BjG;Eu;MOVQ	R11, 384(SP);Fi;AsY;Akv;AsU;Wn;az:;MOVL	256(SP), SI;Dd;Yr;Wd;AsV;Us;b0:;LEAL	52(R13), SI;Wd;MOVL	64(R8), CX;LEAL	-16(CX), R10;AsV;Vc;LEAL	(R15)(R12*8), DX;LEAL	8(DX), DX;Eg;AnE;MOVL	R10, 64(R8);Ay6;LEAL	(R15)(R12*8), DI;AmU;Cu;Sy;Bmd;BkH;MOVQ	DX, 384(SP);Cr;MOVQ	DI, 376(SP);LEAL	-8(CX), R10;MOVL	R10, 348(SP);LEAL	-8(CX), AX;MOVL	AX, 324(SP);MOVL	AX, 276(SP);Bl;MOVL	AX, 184(SP);Bl;Ban;MOVL	276(SP), AX;Kz;b1:;BjV;AeF;MOVL	324(SP), AX;Bcu;Wd;AsX;Acd;AsV;Qo;Vc;Dn;Aet;MOVL	CX, 184(SP);MOVL	SI, 156(SP);AaG;MOVQ	384(SP), DX;Azq;b2:;Be;Az;JGE	b3;Boo;Ef;Ab;Al;Aj;Ak;Azq;Bcu;Wd;BcB;AsX;Ba;MOVL	324(SP), AX;b3:;Bjo;An6;ADDL	DI, DX;Eg;BmO;Btr;Cb;MOVQ	DX, 168(R8);In;Hp;Ef;Ab;Ah;Am;Ss;Aa;Cp;An0;Yj;Bcv;BiY;Dz;Ard;JHI	b1;Agg;AaG;Wd;Acd;AsV;Qo;Vc;Dn;Aet;Ko;b4:;MOVL	$0, (R9)(DX*1);MOVL	CX, 64(R8);BgD;LEAL	4(SI), SI;Eq;Anu;Cu;Pu;Bdy;Qx;Cy;Ew;MOVQ	R9, 168(R8);MOVQ	48(R8), R9;Yh;Ae3;MOVQ	40(R8), R9;Ct;MOVQ	(DI)(R9*1), CX;Btc;Fh;AmI;Adq;MOVQ	SI, 384(SP);Bx;Ef;Kj;Af;Bm;Ag;Aa;Kl;Bd;Agg;MOVQ	384(SP), SI;Wd;Acd;AsV;Qo;Vc;b5:;LEAL	(R15)(R12*8), R10;Bhg;Dt;AyG;Bms;b6:;AkE;BbD;NOTL	SI;AsZ;ADDL	(R9)(R15*1), SI;LEAL	(SI)(SI*2), DI;AeC;Ck;AeZ;MOVQ	R9, 440(SP);MOVQ	BX, 368(SP);Akv;Xd;LEAL	(DX)(R12*8), BX;LEAL	(DX)(R12*8), CX;Bht;Ef;Ab;Ah;Am;Bh;Je;Agg;MOVQ	368(SP), BX;Wd;MOVQ	440(SP), R9;Ho;Acd;Qo;AsZ;b7:;DECL	(R9)(R15*1);AhT;DECL	SI;b8:;CMPL	SI, R10;JLS	b9;Ef;Aku;Hq;Boq;Abh;Jh;b9:;MOVL	(R9)(R15*1), SI;Dd;Ll;Ef;Boq;Abh;Iq;ba:;Av;Ae;Ad;bb:;Ac;bc:;ADDL	$16, R10;bd:;Aib;Be;Az;JGE	be;MOVQ	R9, 432(SP);AtP;AoV;Aa;Ab;Al;Aj;Ak;AzS;Akv;AzR;Aok;Ve;MOVQ	432(SP), R9;Ql;Nq;Aoj;AsY;AzT;Ba;AsU;be:;Jg;AoV;AmE;JEQ	bg;MOVL	(R9)(R13*1), R8;AwX;JHI	bt;LEAL	-4(R10), SI;Eq;BgX;Dx;LEAL	-12(R10), R15;Et;Or;Ay6;LEAL	(R10)(AX*8), R11;Eu;BmP;LEAL	(R10)(AX*8), DI;ArD;Cr;LEAL	(R10)(AX*8), AX;LEAL	16(AX), AX;He;Lo;Bbz;Tn;BkK;AdM;MOVL	R15, 132(SP);Ahk;BlC;Bj6;MOVQ	R11, (R9)(SI*1);MOVQ	(R9)(DI*1), DI;MOVL	300(SP), R11;MOVQ	DI, (R9)(R11*1);MOVQ	(R9)(AX*1), DI;MOVL	296(SP), R12;MOVQ	DI, (R9)(R12*1);AzV;MOVL	(R9)(DI*1), AX;CMPL	AX, R8;JHI	bf;ADDL	AX, AX;Adb;MOVQ	·_consts+56(SB), CX;Ai4;Ha;Py;Bdw;MOVQ	CX, 168(R15);MOVQ	48(R15), CX;CMPL	R8, AX;CMOVLCS	AX, R8;CMPL	R8, $8;MOVL	$8, SI;CMOVLHI	R8, SI;CMPQ	CX, R9;JLS	c0;MOVQ	40(R15), R8;Hd;MOVQ	(R9)(R8*1), CX;Zs;AiN;CMPQ	CX, R9;Adx;BbA;BmM;BgH;Aqo;Io;Kj;Mp;Af;Du;Ag;Do;Bct;Po;AzV;AdQ;Bbi;MOVL	356(SP), R8;Ahs;Akv;Bj6;MOVL	300(SP), R11;MOVL	296(SP), R12;Aec;Ad4;Xl;bf:;Ble;LEAL	1(R8), DI;MOVL	DI, (R9)(R13*1);LEAL	(R8)(R8*2), DI;LEAL	(R10)(DI*8), R8;Bs2;LEAL	(R10)(DI*8), R15;Bhn;Et;MOVQ	R12, (R9)(R15*1);BmP;LEAL	(R10)(DI*8), DI;ArD;Cr;MOVQ	R11, (R9)(DI*1);Aeh;Lv;AuY;MOVL	(R9)(R13*1), SI;BgH;Aqo;ADDL	(R9)(DX*1), CX;MOVL	CX, 176(SP);LEAL	-20(CX), DX;LEAL	-12(CX), SI;AnE;MOVL	292(SP), DI;Api;Se;Aeh;Bcv;AuY;Gy;Aa;Bs;BjE;Df;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn329(SB);Aa;Kl;Bd;MOVL	176(SP), DX;ADDL	$-24, DX;Aok;Ql;Nq;AsY;AsC;AfV;AaL;Bj8;AnR;Akv;JMP	bh;bg:;MOVL	(R9)(DX*1), R8;Ahk;AdM;Tn;Lo;LEAL	(R8)(AX*8), R8;bh:;Aa7;Bma;Cf;AbJ;LEAL	16(R8), SI;Bgn;App;JMP	bs;bi:;App;Dd;Ajz;Gh;JCC	bp;My;bj:;LEAL	4(R8), AX;Ax3;MOVL	(SI)(R9*1), DX;LEAL	1(DX), R13;LEAL	12(R8), R10;MOVL	R10, 288(SP);Bi6;Bre;BfF;JCC	bm;BlW;BkP;MOVL	AX, 284(SP);MOVL	SI, 280(SP);BlA;BlP;AvJ;BfT;CMOVLCS	R10, R13;Ara;AdG;CMOVLHI	R13, R10;MOVL	R10, 212(SP);SHLL	$3, R10;Dc;Ads;BoF;Ai5;Ha;Me;Ap7;MOVQ	R11, 168(DI);MOVQ	48(DI), R11;Bgf;JLS	by;MOVQ	40(DI), R11;Hd;MOVQ	(R9)(R11*1), BX;BnN;MOVQ	Ty0(SB), R11;Bgd;Ag7;MOVQ	(R9), CX;Agp;Kj;Yb;Af;Bm;Ag;Bc;Bv;Fu;Oi;bk:;AlO;AqH;Ha;Cb;Ap7;MOVQ	DX, 168(DI);MOVQ	48(DI), DX;Axb;JLS	bw;MOVQ	40(DI), DX;Hd;MOVQ	(R9)(DX*1), BX;Btn;AiN;AmH;Adv;Ar;Agp;Lf;Hq;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;bl:;MOVL	288(SP), R8;MOVL	212(SP), R10;BaH;AzO;MOVL	(SI)(R8*1), R13;LEAL	1(R13), R10;Bkr;AhK;MOVL	172(SP), R15;Ni;AdY;AkY;Dm;MOVL	284(SP), AX;Vr;Aok;Afs;Vm;bm:;MOVL	R13, (R9)(SI*1);MOVL	R11, (R9)(AX*1);Bgy;LEAL	(R11)(DX*8), R10;LEAL	4(R10), R10;Dt;Bbc;Eq;Bau;Gh;JCC	bo;Akv;App;Ql;Nq;AsY;bn:;SHRL	$3, CX;Aaf;Ae5;bo:;Ty;Bgn;Akv;App;Ql;Nq;AsY;bp:;LEAL	44(CX), R15;MOVWLZX	(R15)(R9*1), CX;SHRL	$2, CX;Aaf;bq:;Cf;JEQ	br;AsU;AzS;AzR;Aoj;AzT;Ae6;br:;LEAL	16(R8), R15;INCL	(R9)(R15*1);AeL;JCC	bs;AsU;AzS;AzR;Aoj;AzT;Ae6;bs:;ADDL	$20, R8;MOVB	$0, (R9)(R8*1);AsU;AzS;AzR;Aoj;AzT;bt:;Bud;AmE;JHI	bc;Agg;Acd;Qo;bu:;Ho;Ik;Wd;AsZ;AhT;Ji;bv:;Mn;Dn;Ae;Ad;bw:;Ac;bx:;Mn;Agr;Ae;Ad;by:;Ac;bz:;Av;Dn;Ae;Ad;c0:;Ac;c1:;Mn;Dn;Ae;Ad;c2:;Ac;c3:;Mn;Dn;Ae;Ad;c4:;Ac;c5:;Au;Ax;Ae;Ad;c6:;Ac;c7:;Mn;Dn;Ae;Ad;c8:;Ac;c9:;AqD;ca:;Be;Az;JGE	cb;MOVL	DI, 224(SP);MOVL	AX, 248(SP);Ef;Ab;Al;Aj;Ak;MOVL	88(SP), CX;Vh;AzL;Wd;BcB;Ba;Aoe;cb:;Ah2;AnE;Jx;JCS	cc;Eq;Bgn;cc:;Sv;JNE	c9;Bj3;Mq;AaF;Aoi;Vb;Aa0;Ap2;BaD;Ai;Nt;cd:;Af1;SHRL	$1, R13;Fr;JEQ	ch;MOVL	R9, 324(SP);MOVQ	DI, 424(SP);MOVL	R15, 76(SP);MOVL	CX, 240(SP);MOVL	R12, 244(SP);LEAL	(R15)(R9*8), DX;LEAL	-8(DX), DX;JMP	cf;ce:;ADDL	$-8, DX;Bez;Bj3;AaF;Aoi;Vb;cf:;Be;Az;JGE	cg;MOVL	R13, 220(SP);BaB;BlR;Iu;Ab;Al;Aj;Ak;MOVL	240(SP), CX;Rz;Do;MOVQ	424(SP), DI;MOVL	324(SP), R9;MOVL	244(SP), R12;MOVL	220(SP), R13;MOVL	52(SP), R15;Ba;cg:;Atu;MOVQ	(DI)(R10*1), R11;Ub;MOVQ	(DI)(AX*1), R8;MOVQ	R11, (DI)(AX*1);BtE;DECL	R13;Afd;Bj3;AaF;Aoi;Vb;As7;ch:;Gq;Ub;Ba2;Af6;Zt;Og;ci:;Av;Ae;Ad;cj:;Ac;ck:;Gg;Ae;Ad;cl:;Ac;cm:;Mn;Agr;Ae;Ad;cn:;Ac;co:;Fq;Ae;Ad;cp:;Ac;cq:;Fq;Ma;Ae;Ad;cr:;Ac;Gn

TEXT ·Fn337(SB), $272-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As;AkB;Ahb;Aed;Xn;AyV;Bfr;Lj;LEAL	144(BX), R12;MOVWLZX	(R12)(SI*1), R13;Fr;Yk;Apc;Apg;MOVQ	R10, 248(SP);Act;BlB;MOVL	R13, 184(SP);LEAL	4(CX), R15;MOVL	R15, 112(SP);AbN;BiZ;AkK;LEAL	11(CX), R9;LEAL	10(CX), R10;Av2;Nt;Bed;LEAL	-16(R8), CX;LEAL	-24(R8), AX;Ays;AtX;MOVBLZX	(R10)(SI*1), R10;AoR;LEAL	20(BX), R9;LEAL	-8(R8), BX;MOVL	BX, 172(SP);Kh;Abn;MOVL	R10, 64(SP);Aqv;BkZ;Kh;LEAL	40(R10), DI;BkY;LEAL	4(R10), DI;MOVL	DI, 160(SP);LEAL	16(R10), DI;MOVL	DI, 156(SP);LEAL	36(R10), DI;AoI;AcX;Ao0;LEAL	44(R10), R12;Bly;LEAL	-16(R8), R12;MOVL	R12, 144(SP);AtM;MOVQ	R12, 240(SP);LEAL	-24(R8), R12;Blx;Dx;MOVQ	CX, 232(SP);He;BnS;LEAL	45(R10), AX;Bal;LEAL	32(R10), CX;MOVL	CX, 132(SP);Aa6;MOVQ	R12, 216(SP);LEAL	4(R11), R15;MOVL	R15, 128(SP);LEAL	152(R11), DI;MOVL	DI, 124(SP);Na;Kv;a1:;Vp;Bg;Bn;a2:;Dc;Abw;LEAL	148(R11), DI;INCL	(SI)(DI*1);a3:;LEAL	1(R13), DI;MOVW	DI, (SI)(R12*1);LEAL	160(R11), DI;LEAL	156(R11), R9;Bo5;Yz;BmT;LEAL	(R13)(BX*1), R12;LEAL	24(R12), R12;Eh;LEAL	(R13)(BX*1), R13;Bhm;Ek;Gw;Lp;AnD;MOVQ	R11, (SI)(R12*1);Alg;MOVQ	R10, (SI)(R13*1);Bjr;Cu;Mu;Jw;JCS	a4;Tz;INCL	(SI)(R11*1);MOVBLZX	(SI)(CX*1), R10;a4:;Jw;JCC	a5;SHRL	$1, R10;Abn;Ai;Jh;a5:;Afp;LEAL	36(CX), R10;Asl;Cu;Wq;Fi;Iq;a6:;LEAL	56(CX), R11;Aka;a7:;LEAL	44(CX), R12;BdO;LEAL	40(CX), R13;Bum;AcX;BeG;CMPL	R13, $65534;BdU;Xb;BeG;Cu;Ll;Aih;Ai;Jh;a8:;ADDL	$60, CX;Afp;Aih;a9:;AqE;ADDL	CX, DI;aa:;LEAL	156(BX), CX;Bjr;Aq1;JCC	ab;MOVL	R9, (SI)(CX*1);ab:;LEAL	160(BX), CX;Asj;CMPL	BX, DI;JGE	a1;MOVL	DI, (SI)(CX*1);Oz;ac:;ADDL	$16, R9;AnN;ad:;AkW;Af5;Dv;Jd;JGE	ae;Bdu;Aa;Gj;Ab;Al;Aj;Ak;MOVL	172(SP), BX;Bnh;Va;Na;Qk;Kh;Nb;AcG;Ux;Vc;Ea;AnO;ae:;Gf;BcV;MOVQ	(SI)(CX*1), CX;MOVQ	CX, (SI)(BX*1);CMPL	CX, R10;Aju;Cf;Ajw;Cu;Ajw;AuM;Aaf;Cf;Pd;Aur;LEAL	40(R15), DI;Buk;Of;af:;Aur;ANDL	$65280, R15;Aqw;AkZ;Aur;ag:;Bu;Rd;Baj;BjN;AoB;Asv;Kw;ah:;MOVL	164(SP), R12;BdO;MOVL	R12, 104(SP);ai:;Bo2;MOVL	104(SP), R12;MOVWLZX	R12, R12;Aq7;Re;Va;AcG;Vc;Tb;aj:;Cf;Pe;LEAL	45(R15), R12;Za;BTL	$1, R12;JCC	ak;Bu;Fc;ak:;LEAL	32(R15), R12;Afq;El;Te;AaK;Pb;al:;Bu;Fc;am:;BTL	$5, R15;JCC	au;Bu;an:;Th;MOVBLZX	(SI)(AX*1), R12;BTL	$1, R12;JCC	ao;AuT;Va;AcG;Vc;Ut;ao:;AaK;Br1;Ck;Yq;AuT;Va;AcG;Vc;Ut;ap:;Cf;Ur;aq:;BTL	$5, R10;JCS	at;Cf;AaK;ar:;Ol;as:;LEAL	4(R15), DI;Lp;Bu;Sz;at:;AuT;Va;AcG;Vc;Ut;au:;AaK;av:;SHRQ	$48, R15;Ahp;Bu;AkZ;Aur;aw:;AgQ;Bkw;BjR;Bah;Akh;Ig;ax:;BjL;Afq;MOVL	R12, 100(SP);ay:;Azj;Aq7;Adf;Va;AcG;Vc;Tb;az:;Cf;Ado;LEAL	16(R15), R12;Afq;Bu;Rj;b0:;Bdf;SHRQ	$56, R12;Bu;b1:;Ys;Tr;Mc;b2:;AhI;Aka;Nw;Nb;b3:;Awx;Sy;Va;AcG;Vc;Tb;b4:;Cf;Pu;Bu;AyL;Us;b5:;LEAL	36(R15), R12;Afq;Bu;b6:;AeZ;Ht;Ji;b7:;Nq;Aka;Nw;Nb;b8:;Awx;AbB;Va;AcG;Vc;Tb;b9:;Cf;Adq;LEAL	44(R15), R12;BdO;Bd9;AcX;Bu;Ta;ba:;Bdf;Bed;AcX;Bu;bb:;AbC;Dy;Ve;Aco;Wn;bc:;Dy;Ve;MOVWLZX	(SI)(R8*1), DI;SHRL	$2, DI;Ami;bd:;Awx;Aar;Va;Gz;AcG;Vc;Tb;be:;BjH;MOVQ	R15, (SI)(R12*1);Acw;MOVQ	240(SP), R12;Bb3;Ab4;MOVQ	R12, (SI)(R8*1);AiC;Afq;El;Adr;BiK;Md;bf:;AeL;JCC	bg;BiK;Md;bg:;LEAL	44(R12), R8;Pg;BTL	$6, R8;JCS	bh;BiK;Md;bh:;LEAL	36(R12), R8;AdO;Bu;JEQ	bi;Ar3;Aau;bi:;LEAL	48(R12), R8;bj:;Acy;bk:;Bnf;AdO;Bu;Adt;Ar3;Yu;bl:;Aag;JCC	bm;Ar3;Yu;bm:;LEAL	44(R8), DI;Qb;BTL	$6, DI;JCS	bn;Ar3;Yu;bn:;LEAL	36(R8), DI;Lp;Ck;JEQ	bo;Ar3;Yu;bo:;ADDL	$48, R8;bp:;LEAL	24(R12), DI;LEAL	24(R8), AX;Aza;Lp;CMPL	AX, $25;JCC	bq;Amm;Ag5;Ae6;bq:;Amm;AbD;br:;Gs;Adk;bs:;Acw;Cm;Ahv;AdO;bt:;Dv;Do;MOVQ	DX, 168(SI);Acv;Dy;Oq;Iu;Ab;Ah;Am;Bh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn408(SB);Fe;Ay;Cd;Ei;Bb;AiT;Rs;AhR;Qk;Kh;Nb;Ux;Aur;AcI;MOVL	172(SP), BX;bu:;Bu;Adv;AnO;Va;Gz;AcG;Vc;Tb;bv:;AuT;Va;Na;AcG;Vc;bw:;LEAL	-4(R9), AX;He;MOVQ	AX, 200(SP);Aza;Amn;JEQ	c2;Hp;Bt0;MOVWLZX	(R12)(SI*1), R8;CMPL	R8, CX;JEQ	bx;AnO;Na;Tb;bx:;LEAL	4(AX), R8;Aht;MOVL	(R15)(SI*1), CX;Awu;Ajv;AnO;Na;Tb;by:;LEAL	152(AX), R8;Aht;MOVL	(DI)(SI*1), AX;CMPL	AX, R8;JEQ	c1;AnO;Na;bz:;DECL	R13;Rl;MOVL	184(SP), AX;Awl;JNE	c0;Aa;Ki;Oz;c0:;Ao;An;Ki;MOVQ	248(SP), R10;AhO;Acp;Aa;Fw;c1:;LEAL	144(R11), R8;MOVWLZX	(R8)(SI*1), R9;Bp;JEQ	ce;BlY;LEAL	16(R11), R9;AfP;LEAL	-32(CX), R12;MOVL	R12, 172(SP);LEAL	-40(CX), R13;Ba7;LEAL	-40(CX), R15;Bbd;Bl;Aav;c2:;Jw;JCC	c3;Ht;AbF;c3:;LEAL	36(R10), DI;Lp;Ck;Afc;Ht;AbF;c4:;LEAL	60(R10), DI;Lp;c5:;Gh;JCC	c6;Gs;JMP	c8;c6:;Bhx;AdO;Bu;AjN;Gs;JMP	c8;c7:;LEAL	60(CX), R8;Aht;c8:;CMPL	R8, DI;JLT	c9;Aa;Ki;Oz;c9:;Jw;JCS	ca;Acs;INCL	(SI)(DI*1);MOVQ	248(SP), DI;Bjs;ca:;AtC;MOVQ	208(SP), DI;BmR;Bkm;Gz;MOVQ	DI, (SI)(R8*1);Dv;Aa;Bg;MOVL	l2+16(FP), BX;Ab;Ah;Am;Ss;Ay;Cd;MOVL	112(SP), DI;Cr;BbQ;Le;ADDL	$160, R8;Bci;Aus;MOVQ	DI, (SI)(R10*1);Aht;AgD;JCC	cb;Bl;AgY;cb:;LEAL	36(DI), AX;MOVL	(AX)(SI*1), AX;Bb;JNE	cc;Bl;AgY;cc:;LEAL	60(DI), AX;MOVL	(AX)(SI*1), AX;cd:;Aa8;ADDL	$160, CX;Bgp;MOVL	BX, (SI)(CX*1);Au;Ki;Yb;Oz;ce:;LEAL	160(R11), AX;Aza;Cu;JEQ	ci;Jw;JCC	cf;Ai;AgZ;cf:;LEAL	36(R10), CX;Afp;Cf;Ag9;Ai;AgZ;cg:;LEAL	60(R10), CX;Afp;ch:;ADDL	CX, AX;ci:;Aa8;ADDL	$160, CX;Asj;CMPL	BX, AX;JLT	cj;Aa;Ki;Oz;cj:;Baf;Aa;Ki;Oz;ck:;Qj;ADDL	$16, R9;AfP;Nb;AfB;AaO;An8;Ak7;Nz;AiJ;Kh;cl:;AkF;Apf;LEAQ	-1(DX), BX;Az;JGE	cm;Bdu;Aa;Ab;Al;Aj;Ak;Bnh;Qj;AfB;AaO;An8;Ba;cm:;Agc;Zc;LEAL	8(R9), R8;BmX;MOVQ	R8, (SI)(R12*1);Vt;BmX;MOVQ	R8, (SI)(R13*1);Gy;Aa;Bs;Sd;Zk;Bk;Ab;Ah;Am;Bh;Bfe;Aa;Cp;As9;Yj;MOVL	188(SP), R8;MOVWLZX	(R8)(DX*1), R9;Ov;Aw3;JHI	ck;Nb;Nz;AiJ;Kh;JMP	ce

TEXT ·Fn343(SB), $152-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ad1;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;AxF;Bbw;LEAL	16(DI), R10;Aia;Bi5;AjS;ADDL	$20, DI;Aa2;Brm;MOVL	(R9)(R8*1), R15;Aje;JCC	a3;LEAL	(R13)(R13*1), R11;Ac5;Awg;Amz;Anj;Bfj;Aid;AcQ;Ds;Hx;Bdx;AvU;Cc;Bj;Bs;Bz;Ec;JLS	be;By;Ca;Ale;Ju;Yc;Aam;Aaw;Bx;Lf;Af;Bm;Ag;Bc;Bv;Ff;Fw;a1:;BtN;AvU;Cc;Bj;Bs;Bz;Ec;JLS	bc;By;Ca;Ale;Ju;Zw;Aam;Ag2;Ar;Uc;Js;Af;Ap;Ag;Do;Fg;Po;Cq;Cn;a2:;Ns;Vg;Apd;Iz;Bjy;LEAL	1(R12), R10;Ao;Nc;Gq;AdZ;Xp;Ev;Aa;An;Or;Kh;a3:;Bso;MOVL	R15, (R8)(R9*1);AoF;MOVQ	R12, 120(SP);MOVQ	(R8)(R12*1), R13;LEAL	(R15)(R11*8), R11;Eu;MOVQ	R13, (R8)(R11*1);Ay1;Bg5;MOVL	(R8)(DI*1), R15;MOVL	(R8)(R9*1), BX;AmC;JCC	a6;BgE;AeP;Awh;Ara;Anj;CMOVLHI	R13, R11;AkQ;AcQ;Gm;Lb;AlN;AvW;Cc;Bj;Bs;Bz;Ec;JLS	ba;By;Ca;Aug;Ju;Fy;Wi;Rp;Bx;Lf;Af;Bm;Ag;Bc;Bv;Ff;Hh;a4:;AlQ;AvW;Cc;Bj;Bs;Bz;Ec;JLS	b8;By;Ca;Aug;Ju;Zw;Ox;Adp;Ar;Js;Af;Ap;Ag;Do;Fg;Po;Cq;Cn;a5:;Ns;As3;Apd;Iz;Br3;LEAL	1(R13), R10;Ao;Nc;Uf;Gq;Ao3;Ev;Vm;Nv;Aa;Kh;a6:;Bss;MOVL	BX, (R8)(R9*1);Aa0;MOVQ	(R8)(R13*1), R15;LEAL	(BX)(R11*8), R11;Eu;BtD;Ay1;Dc;Yl;MOVQ	R13, 112(SP);Jh;a7:;Bs;Bl;Cx;Bn;a8:;Aa;Ns;Uf;Ev;Acr;a9:;ArL;Az;AgU;MOVQ	R8, 128(SP);Aic;Ab;Al;Aj;Ak;Ns;MOVQ	128(SP), R8;Nc;Kh;Akx;Uf;Bb7;Ba;Aa;aa:;LEAL	-1(R11), SI;BsD;MOVL	(R8)(R9*1), SI;LEAL	(SI)(R11*8), R15;LEAL	-8(R15), R15;Et;Auf;LEAL	-2(R11), CX;Br8;Bdd;LEAL	(SI)(R11*8), SI;LEAL	-16(SI), SI;Eq;MOVQ	(R8)(SI*1), SI;MOVQ	SI, (R8)(R12*1);MOVQ	SI, R11;Abo;Bod;SHRQ	$8, R11;Dd;Kc;LEAL	40(DX), DI;BoU;Gd;ab:;Biy;ac:;MOVQ	R15, 96(SP);Ai6;Ds;Nl;BcQ;LEAL	40(R12), AX;MOVWLZX	(R8)(AX*1), AX;Bo2;Amm;JHI	at;Dd;Nj;ad:;BcQ;ANDL	$65280, R12;SHRL	$8, R12;Bo2;Awx;JCS	aw;Dd;AtG;BcQ;ae:;Pd;LEAL	40(DX), DI;BoU;Amm;JCS	av;LEAL	36(DX), DI;MOVL	(R8)(DI*1), DI;Ds;Of;af:;Biy;Amm;JCS	av;Ds;MOVL	$0, DI;ag:;Rd;Dd;AyK;Kw;ah:;LEAL	36(R12), R11;Ay2;Amr;JCS	au;Dd;ai:;Wt;LEAL	36(DX), SI;Bjl;AwP;JCS	av;Dd;Oy;Vu;AeC;Ben;Bb8;Aot;Og;aj:;Ben;Bb8;Bb7;ak:;Bmh;AkJ;Be;Az;JGE	al;MOVQ	R8, 136(SP);Aa;Ab;Al;Aj;Ak;AhT;Lq;Bca;Nc;Kh;Bb8;Aot;Bb7;Ba;al:;Bjj;LEAL	36(R15), AX;Anp;Avk;SUBL	AX, R15;ADDL	DI, R15;Et;BrP;LEAL	36(AX), CX;Anr;Aqo;SUBL	CX, AX;ADDL	DI, AX;He;BrO;LEAL	1(CX), DX;MOVL	(R8)(R12*1), R11;Auf;MOVQ	R15, 104(SP);MOVQ	(R8)(AX*1), AX;MOVL	(R8)(R9*1), R13;Amw;JCC	ao;MOVQ	AX, 88(SP);Amd;AwG;CMOVLCS	R11, DX;AwB;AbW;CMOVLHI	DX, CX;BkN;Acr;AcQ;Fr;Pe;Bdx;AvU;Cc;AbQ;Ap7;MOVQ	R13, 168(DI);MOVQ	48(DI), R13;Ada;JLS	b6;MOVQ	40(DI), R13;Ca;MOVQ	(R8)(R13*1), BX;MOVQ	8(R8)(R13*1), R8;Boz;CMPQ	BX, R13;Yx;Af9;Agp;Lf;Mp;Af;Bm;Ag;Bc;Bv;Fu;Fc;am:;AlO;AqG;Cc;Cb;Ap7;MOVQ	DX, 168(DI);MOVQ	48(DI), DX;Axa;JLS	b4;MOVQ	40(DI), DX;Ca;MOVQ	(R8)(DX*1), BX;MOVQ	8(R8)(DX*1), DX;Abk;Aw8;Rn;Ar;Agp;Aik;Js;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;an:;Jk;Xj;Ad3;Kh;Azd;LEAL	1(DX), R11;Nc;Aot;Agb;Gq;Acp;Df;Dm;MOVQ	88(SP), AX;AhT;Lq;Blr;ao:;Bsc;Bst;LEAL	(R13)(CX*8), R11;Eu;MOVQ	AX, (R8)(R11*1);Ay1;Bg5;BrQ;MOVL	(R8)(R9*1), CX;Bfq;JCC	ar;LEAL	(AX)(AX*1), R11;AeP;Awh;Ara;Anj;CMOVLHI	R13, R11;Aie;AcQ;Cf;Tg;BoE;ADDQ	AX, R8;Cc;ArJ;Ap7;MOVQ	AX, 168(DI);MOVQ	48(DI), AX;CMPQ	AX, R8;AjG;MOVQ	40(DI), AX;Ca;MOVQ	(R8)(AX*1), DX;Btk;Fy;Yf;Wv;Af9;Agp;Lf;Mp;Af;Bm;Ag;Bc;Bv;Fu;Gt;ap:;BoH;ADDQ	AX, R8;Cc;ArJ;Ap7;MOVQ	AX, 168(DI);MOVQ	48(DI), AX;CMPQ	AX, R8;JLS	b0;MOVQ	40(DI), AX;Ca;MOVQ	(R8)(AX*1), BX;Btk;Zw;Aw9;Tj;Ais;Agp;Br;Js;Mp;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;aq:;Jk;AaU;Ad3;Kh;Aze;AxA;Nc;Agb;Gq;Hp;Ao3;Dm;AhT;Lq;Vn;Aot;ar:;Bss;MOVL	CX, (R8)(R9*1);LEAL	(CX)(R11*8), R11;Eu;BtD;DECL	SI;Rm;BrO;Bb7;as:;Cf;Ll;Ig;at:;Aa;Sz;au:;Aa;Sz;av:;Aa;Bi;Mx;aw:;BiC;ax:;Bra;Li;Hz;Cx;Bn;ay:;Aa;Ev;Iq;az:;Mn;Ax;Ae;Ad;b0:;Ac;b1:;Au;Ae;Ad;b2:;Ac;b3:;Mn;Bq;Ae;Ad;b4:;Ac;b5:;Mn;Bc9;Ae;Ad;b6:;Ac;b7:;Io;Ax;Ae;Ad;b8:;Ac;b9:;Io;Ae;Ad;ba:;Ac;bb:;Gg;Ax;Ae;Ad;bc:;Ac;bd:;Gg;Ax;Ae;Ad;be:;Ac;Gn

TEXT ·Fn344(SB), $464-24
Dh;Dg;Dk;Ee;Fl;Zn;En;Ob;Dw;Bq;Ab;Al;Aj;Ak;Ao;An;Fd;Bk;Qs;Aa;a0:;Kl;AfJ;LEAL	-16(R10), R11;Ad5;ADDQ	·_consts+48(SB), R9;Ha;Fv;Ej;Fp;Yg;JLS	c8;Fo;Hd;Bs4;Alx;AcM;Ajl;AjN;AoP;BaR;Bx;MOVL	$320, BX;Af;Bm;Ag;Ah1;Bc;Bv;Bk;Mm;Aht;MOVL	R8, 108(SP);AxF;MOVQ	(R9)(SI*1), R9;AxP;Bi8;Bhp;MOVQ	(R11)(SI*1), R11;Bh0;MOVL	(R12)(SI*1), R12;ADDL	$28, DI;BbQ;LEAL	32(AX), R13;LEAL	28(AX), R15;LEAL	20(AX), DX;AxH;Adz;MOVL	R8, 260(SP);LEAL	4(AX), R8;He;MOVQ	168(CX), CX;MOVQ	DI, (SI)(R13*1);MOVL	R12, (SI)(R15*1);MOVQ	R11, (SI)(DX*1);MOVL	R10, (SI)(BX*1);MOVL	260(SP), DI;MOVQ	R9, (SI)(DI*1);Akf;Atm;Fn;MOVL	DI, (SI)(AX*1);Na;Hj;AdG;Fw;a1:;Fn;BcT;a2:;MOVL	R10, 224(SP);Bov;Af3;LEAQ	-1(CX), BX;Az;JGE	a3;Bl8;Aa;Ab;Al;Aj;Ak;Alu;Fn;Ih;Aca;AsQ;Ba;a3:;LEAL	(R9)(R9*4), R11;Bqe;LEAL	-40(R12), R12;Eh;Afq;Vn;MOVQ	R13, 440(SP);Ahw;AeM;JCS	a4;LEAL	45(R15), AX;Bit;LEAL	8(R15), CX;LEAL	4(R15), DX;ADDL	$5, R12;LEAL	20(R15), DI;LEAL	16(R15), R13;AcW;XORL	$1, AX;MOVQ	(SI)(CX*1), CX;Zc;Za;BmR;Asm;AbU;Hh;a4:;BhE;MOVBLZX	(SI)(AX*1), CX;LEAL	5(R12), AX;Bit;MOVL	AX, 256(SP);LEAL	7(R12), DX;AbS;ADDL	$6, R12;Avn;BeV;AkN;Za;ORQ	AX, CX;Avo;AoM;Cl;Ba2;MOVL	256(SP), R12;a5:;MOVL	R13, 208(SP);Ban;Bqb;LEAL	-36(AX), AX;He;Aza;ADDL	DX, R13;AeM;AeX;LEAL	28(R15), R12;Afq;Iq;a6:;ANDL	$240, R12;Bpb;a7:;LEAL	(R12)(R13*1), R15;Ra;Awn;JHI	bw;MOVL	R9, 220(SP);MOVL	R13, 204(SP);MOVL	R12, 192(SP);MOVQ	BX, 280(SP);Bqe;Axv;Eh;Bqf;LEAL	-12(R13), R13;Ek;Bqc;LEAL	-16(BX), BX;Fz;LEAL	(R8)(R11*8), R9;LEAL	-20(R9), R9;Ce;LEAL	(R8)(R11*8), R10;LEAL	-32(R10), R10;Dt;Bqd;LEAL	-24(R11), R11;Eu;Aka;Bb3;Asm;Anv;AnD;Alg;Aq3;Ll;BfR;Ll;Awn;Ll;AzK;AsQ;Bnn;Ut;a8:;Bah;MOVQ	R12, 376(SP);Ba8;MOVL	BX, 84(SP);Ak2;MOVQ	R10, 296(SP);Blq;BnY;Bpe;SHRQ	$32, R12;MOVQ	R12, 432(SP);AwG;JCC	af;MOVQ	DI, 368(SP);SHRQ	$32, DI;CMPL	DX, AX;JHI	ad;MOVQ	DI, 424(SP);AsP;Awm;JCS	a9;AiT;Aq3;SETEQ	AL;Rs;AbU;TESTL	R8, AX;Ym;Akb;a9:;SUBL	DX, R13;SUBL	CX, R12;MOVQ	376(SP), R8;SUBL	R15, R8;MOVL	56(SP), SI;Aw7;AyM;CMOVLCS	SI, R13;Ba5;MOVQ	432(SP), R13;Aje;CMOVLCS	SI, R12;Bcu;Abr;Bfh;CMPL	DI, R8;CMOVLCS	SI, R8;Amx;JCS	aa;Ai;Ii;Rf;aa:;MOVQ	368(SP), R13;LEAQ	(R15)(R13*1), DI;Bn1;SUBL	R9, DI;SUBL	R11, R10;Fr;CMOVLNE	SI, CX;BnC;ADDL	CX, R13;Vo;SUBL	BX, R13;BfS;CMOVLHI	SI, R13;ApG;Qy;CMOVLCS	CX, R13;Ek;SHLQ	$32, R13;Amr;Bfm;Cr;ORQ	DI, R13;Bcu;Bda;MOVQ	432(SP), R13;ab:;MOVQ	CX, 352(SP);Bpe;MOVQ	352(SP), R9;AqF;Cm;Asx;ADDL	R11, R10;Bp;CMOVLNE	SI, R12;LEAL	(R12)(CX*1), R9;Ce;SHLQ	$32, R9;ORQ	R8, R9;Alu;AoM;Or;Ap2;Jp;ac:;Akb;MOVQ	368(SP), DI;Ih;Ii;Bnx;AuT;Of;ad:;SUBL	DX, R11;Nu;Ac5;AjY;CMOVLCS	R10, R11;MOVL	208(SP), R12;Ac5;AjA;MOVQ	376(SP), R15;Iw;Ht;Jp;ae:;SUBL	CX, BX;Gf;SUBL	R15, R9;SUBL	R11, R12;Mk;CMPL	R11, BX;CMOVLCS	R10, BX;CMPL	R15, CX;CMOVLCS	R11, BX;MOVQ	DI, R15;SUBL	BX, DI;Abr;CMOVLCS	R10, DI;CMPL	CX, R9;AqS;MOVQ	368(SP), R11;Bpn;MOVQ	368(SP), R8;CMPL	R8, R9;CMOVLHI	R15, DI;Cr;Avo;AmE;CMOVLCS	R10, R11;Ad8;ORQ	R8, DI;MOVQ	376(SP), R15;Jp;af:;MOVQ	CX, 424(SP);MOVQ	R15, 416(SP);SUBL	BX, CX;SUBL	R9, R15;SUBL	R11, R13;ADDL	R13, DX;BnC;BfS;AjY;CMOVLCS	R10, CX;ADDL	R12, CX;MOVQ	416(SP), R12;Aq9;CMOVLHI	R13, CX;Dx;Avn;BfO;CMOVLCS	R10, R15;Bnx;LEAL	(R15)(R12*1), R13;Ek;ORQ	R13, CX;ag:;BnY;AoM;MOVL	208(SP), R12;ah:;MOVL	R13, 232(SP);MOVQ	R15, 272(SP);MOVL	R12, 228(SP);MOVQ	DI, 384(SP);ApN;MOVQ	(SI)(R11*1), R9;AhA;Dt;Bol;Abl;MOVL	64(R9), DX;LEAL	-16(DX), BX;MOVL	BX, 216(SP);MOVL	BX, 64(R9);MOVBLZX	(SI)(R10*1), BX;Ahz;Aro;Ac0;JCS	aj;MOVL	(SI)(R10*1), BX;Anv;CMPL	BX, $1;Ws;Alg;Dx;Btu;Bnn;Og;ai:;MOVQ	R10, 408(SP);MOVL	DX, 104(SP);Bs7;LEAL	-8(DX), R8;MOVQ	DI, (SI)(R8*1);Bno;Bj;Aex;ADDL	$-8, DX;Dr;Br;Df;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn340(SB);Aa;Cp;Dl;BnA;MOVQ	(DI)(DX*1), DI;MOVL	216(SP), CX;Gz;MOVQ	DI, (DX)(R8*1);Pf;Bg;MOVL	l3+20(FP), BX;Ab;Ah;Am;Ss;Aa;As;Bd;Akb;Afr;Bcv;Ahz;Abl;ApN;Bj0;MOVL	232(SP), R13;Bnl;Og;aj:;Alg;Dx;Btu;Bnn;ak:;MOVL	DX, 64(R9);BgY;MOVBLZX	(SI)(R10*1), CX;Gh;JCS	al;MOVL	(SI)(R10*1), CX;LEAL	20(CX), DX;MOVQ	DI, (SI)(DX*1);LEAL	16(CX), DI;Bls;AjW;Bde;AbN;Bsu;Yt;al:;MOVL	R10, 260(SP);Yb;AdS;CMPL	R9, $15;JHI	ap;CMPL	R13, $254;JHI	ap;MOVQ	$1095216660479, R11;CMPQ	R15, R11;JHI	ap;MOVL	$4294967280, R10;TESTQ	R15, R10;Sx;AsR;Kb;am:;CMPL	R12, $254;Adi;AsR;Kb;an:;CMPQ	DI, R11;AgV;AsR;Kb;ao:;MOVL	$4294967295, R10;TESTQ	DI, R10;Oy;AsR;ap:;MOVL	l3+20(FP), R11;LEAL	4(R11), AX;MOVL	(AX)(SI*1), DX;Cv;Aap;LEAL	-1(DX), R10;MOVL	R10, (SI)(AX*1);Aih;Bi8;LEAL	(R10)(DX*8), R10;LEAL	-8(R10), R10;Dt;Bi8;Ur;aq:;BoE;ADDQ	AX, SI;At;ArJ;MOVQ	m+0(FP), R11;MOVQ	AX, 168(R11);MOVQ	48(R11), AX;Ac9;JLS	c6;MOVQ	40(R11), AX;Aq;MOVQ	(SI)(AX*1), BX;MOVQ	8(SI)(AX*1), SI;MOVQ	Ty0(SB), R10;CMPQ	BX, R10;JNE	c5;MOVL	CX, 252(SP);Pm;Fq;MOVL	$76, BX;Bw;Af;Bm;Ag;Bc;Bv;Ff;Bj2;Bcv;Ahz;AdS;MOVL	l3+20(FP), R11;Bj0;MOVL	232(SP), R13;Bnl;Xl;ar:;LEAL	32(R10), AX;MOVQ	$0, (SI)(AX*1);LEAL	28(R10), AX;MOVL	R9, (SI)(AX*1);LEAL	20(R10), R9;BnZ;LEAL	16(R10), DI;Bls;LEAL	8(R10), DI;Bde;LEAL	4(R10), DI;Bsu;Acs;MOVL	$1, (SI)(DI*1);LEAL	-7(R8), DI;Qb;LEAL	40(R10), R9;MOVW	DI, (SI)(R9*1);LEAL	-6(R8), DI;Buk;LEAL	42(R10), R9;MOVW	DI, (SI)(R9*1);LEAL	44(R10), DI;MOVWLZX	(DI)(SI*1), R9;Xo;ANDL	$96, CX;SHLL	$4, CX;SHRL	$1, R12;ANDL	$7, R12;ORL	CX, R12;ANDL	$63616, R9;ORL	R12, R9;MOVW	R9, (SI)(DI*1);MOVL	260(SP), DI;Blg;Akb;Abl;ApN;Hq;AfT;Yt;as:;LEAL	-2(R8), DI;MOVB	R13B, (SI)(DI*1);LEAL	-1(R8), DI;MOVB	R12B, (SI)(DI*1);MOVQ	R15, DI;Bpg;LEAL	-4(R8), R9;MOVB	R15B, (SI)(R9*1);BeW;LEAL	-3(R8), R12;MOVBLZX	(R12)(SI*1), R13;ANDL	$240, R13;ORL	R13, DI;MOVB	DIB, (SI)(R12*1);Aet;AsR;ApN;Bnl;at:;Gh;JCS	au;MOVL	(SI)(R10*1), DI;ADDL	$44, DI;MOVWLZX	(SI)(DI*1), R12;ORL	$32, R12;MOVW	R12, (SI)(DI*1);Ri;au:;ORL	$16, CX;MOVB	CL, (SI)(R10*1);av:;Bs7;MOVQ	DI, (SI)(R11*1);AgD;JCC	aw;AzK;AsQ;Ih;Ut;aw:;ADDL	$36, DI;Lp;Ck;Wu;AzK;AsQ;Ih;Ut;ax:;Atn;Aco;CMPL	DI, AX;SETEQ	DL;MOVQ	296(SP), R15;Bpg;MOVQ	R15, 424(SP);AdE;Bla;AzK;Bnx;As5;Gr;Ht;Gs;De;AsQ;Az6;Ky;ay:;ADDL	R11, R9;AqF;Alq;ADDL	R9, CX;Cm;SHLQ	$32, R8;Dx;ORQ	CX, R8;MOVL	152(SP), CX;AeF;ApN;BaE;Ne;Aee;Alu;Tv;Qn;AcK;AkH;Tv;az:;MOVQ	R12, 360(SP);Apg;BaO;Baw;BlJ;MOVL	DX, 148(SP);MOVQ	R8, 344(SP);AoI;Bov;Be;Az;JGE	b0;Bbe;Aa;Ab;Al;Aj;Ak;Alu;AsE;MOVQ	344(SP), R8;Sc;Mj;ApN;AuA;Aob;Bko;Ba;Akb;b0:;BnV;Aka;LEAL	36(R11), DX;Zc;SHLL	$3, DX;SUBL	DX, R11;LEAL	(R11)(DI*1), DX;MOVL	DX, 212(SP);LEAL	(R11)(DI*1), CX;LEAL	5(CX), CX;Dx;Eg;Zc;Ad2;AqL;Ayt;MOVL	CX, 256(SP);Cv;Wv;Kg;LEAL	12(R11), DI;Lp;LEAL	20(R11), BX;Anv;LEAL	16(R11), R9;LEAL	4(R11), R10;Asl;Ax2;Afq;LEAL	24(R11), R13;Asm;ADDL	BX, R12;ADDL	(SI)(R9*1), R10;Gm;Ahr;CMOVLNE	R9, DI;Kj;Nx;Af1;Pl;AsE;Mj;AuA;Aob;Kz;b1:;LEAL	(R11)(DI*1), BX;LEAL	6(BX), BX;Fz;MOVBLZX	(SI)(BX*1), BX;LEAL	(R11)(DI*1), R9;LEAL	7(R9), R9;Ce;AbT;BpQ;AjV;Eu;Ahl;ANDL	$15, CX;ADDL	R9, BX;b2:;MOVL	BX, 140(SP);AtU;ADDL	R15, BX;Cv;Rn;AhU;ADDL	$28, DI;Lp;Lk;b3:;MOVL	256(SP), R9;ANDL	$240, R9;SHRL	$4, R9;Vs;Fm;b4:;ADDL	BX, DI;SHRQ	$32, R8;Amm;JHI	bp;BaS;Aco;Abr;JLS	b6;Alq;Bnk;Qy;SETHI	R11B;Afi;AsH;ORL	R10, R11;Oc;Pu;Aa4;Ho;Mk;Aas;b5:;Cv;Hi;b6:;Akl;Bp;Adp;AsG;Alq;Ho;Mk;Aas;b7:;Abr;Ae0;AsG;Alq;Ho;Mk;Aas;b8:;AnQ;Dc;Rp;AsG;Alq;Ho;Mk;Aas;b9:;Bnw;MOVQ	272(SP), R9;AeO;SETHI	R9B;Zb;AsH;ORL	R10, R9;Bp;AgS;Cv;Bc6;ba:;Afb;Kg;ADDL	$45, R11;Ahl;Ac1;JCC	bt;Mk;Aa4;MOVQ	432(SP), R10;Amx;AbD;Ho;Jf;JLS	bc;AgX;bb:;Aa4;Bc6;Ho;Mk;bc:;MOVQ	R8, 400(SP);CMPL	R15, AX;JCS	bd;Abr;MOVL	AX, 244(SP);AyJ;Bkx;AyJ;MOVQ	AX, 288(SP);MOVL	244(SP), AX;Adj;bd:;MOVQ	424(SP), SI;Aqx;Bcs;SUBL	R9, R12;SUBL	R15, AX;BnC;BfU;AjY;CMOVLCS	R10, SI;Bnq;Abs;CMOVLCS	R13, SI;Eq;Avp;CMPL	R8, R12;CMOVLCS	R10, R12;Eh;ORQ	R12, SI;Abr;Bnz;Ho;AuA;Aob;Bkx;MOVQ	SI, 288(SP);Akb;Alu;be:;JCS	bf;MOVL	AX, 240(SP);Bl;Bal;Bl;BnT;MOVL	240(SP), AX;Wo;bf:;SUBL	R8, R11;SUBL	R9, R10;SUBL	R15, DI;Tw;CMPL	SI, R11;ArZ;CMOVLCS	R8, R11;Vj;AmG;CMOVLCS	SI, R11;Eu;SHLQ	$32, R11;Aq8;CMOVLCS	R8, R10;Dt;ORQ	R10, R11;Alu;Bnz;Ba3;AuA;BkW;MOVQ	R11, 336(SP);Aco;Mk;bg:;AmC;JCC	bh;SHRQ	$32, R12;MOVQ	R12, 392(SP);SUBL	R8, R12;MOVQ	360(SP), R10;SUBL	R9, R10;Bpm;MOVQ	392(SP), R15;Ac7;AyK;Awg;MOVQ	360(SP), DI;AmF;CMOVLCS	R15, R12;Eh;SHLQ	$32, R12;CMPL	DI, R10;CMOVLCS	R11, R10;Dt;ORQ	R10, R12;Aco;Ho;Mk;Af0;MOVQ	R12, 328(SP);AuA;Aob;Oh;bh:;Gr;Gr;MOVQ	R15, 328(SP);Gr;bi:;CMPL	AX, BX;JCS	bk;Agu;Rr;Akz;TESTL	R10, R11;JEQ	bj;Acp;Qh;Bcs;MOVQ	336(SP), R10;MOVQ	R10, 320(SP);MOVQ	328(SP), R10;MOVQ	R10, 312(SP);Qh;Oi;bj:;AsJ;Aa5;MOVQ	288(SP), R10;MOVQ	R10, 320(SP);MOVQ	R10, 312(SP);Af2;Oi;bk:;Acp;Qh;Bcs;MOVQ	336(SP), R12;MOVQ	R12, 320(SP);MOVQ	328(SP), R12;MOVQ	R12, 312(SP);Bcs;bl:;MOVL	BX, 248(SP);Mi;LEAL	1(R11), DX;Ns;AqX;JCS	bm;MOVL	AX, 236(SP);MOVL	80(SP), AX;AoC;Ae4;bm:;MOVL	DX, 196(SP);MOVL	R13, 180(SP);MOVQ	R12, 304(SP);MOVL	R10, 188(SP);Bbd;BkL;ADDL	DI, DI;AwF;CMOVLCS	DI, DX;AwB;Ani;CMOVLHI	DX, DI;BkY;LEAL	(DI)(DI*4), DX;SHLL	$3, DX;Iz;Bp;AbK;AcO;Fk;At;BnB;Ka;Wd;MOVQ	R9, 168(R8);MOVQ	48(R8), R9;Co;JLS	c4;MOVQ	40(R8), R9;Aq;MOVQ	(SI)(R9*1), AX;Btp;Au3;CMPQ	AX, R9;JNE	c3;Pm;Ef;Sd;Bw;Af;Bm;Ag;Bc;Bv;Ff;AnS;An9;Alq;AhN;Mi;MOVQ	304(SP), R12;BjU;An8;AoC;Afz;BnV;Ae4;bn:;BoH;ADDQ	AX, SI;At;MOVQ	416(SP), R8;Fv;Au5;MOVQ	R8, 168(R12);MOVQ	48(R12), R8;Fa;JLS	c2;MOVQ	40(R12), R8;Aq;BmV;Nh;Abk;Aw8;JNE	c1;Ft;Gk;Gu;Df;Bw;Af;Du;Ag;Do;Fg;Po;AnS;An9;Alq;AhN;Mi;MOVQ	304(SP), R12;BjU;An8;AoC;Cn;Afz;BnV;bo:;Bk0;BpT;Akn;Bqb;Bqc;LEAL	32(BX), BX;Fz;Bnr;MOVQ	DI, (SI)(BX*1);Arn;LEAL	28(DI), DI;Cr;MOVL	R15, (SI)(DI*1);Arn;LEAL	20(DI), DI;Cr;MOVQ	320(SP), R15;Bde;Arn;AxJ;Cr;Blg;Arn;ArD;Cr;MOVQ	288(SP), R15;Bde;Arn;AmU;Cr;AsK;Bsl;Oq;MOVL	212(SP), R11;Bsl;Akb;MOVL	248(SP), BX;Bnz;Fm;Xf;AhL;MOVL	160(SP), DI;MOVQ	416(SP), R15;Ae5;bp:;AhV;Vi;MOVQ	416(SP), R15;bq:;Bov;AkK;AaM;Yj;Cf;MOVL	$0, DI;CMOVLNE	DI, R8;AaJ;CMPL	DI, SI;Yw;JMP	bv;br:;Sc;Mj;BcC;Op;Ut;bs:;Sc;Mj;BcC;Op;Ut;bt:;Sc;Mj;BcC;Op;Ut;bu:;Sc;Mj;BcC;Op;Ut;bv:;BaE;Op;AcK;Alu;bw:;Bp;Hx;Bu;Ag7;Bc;JMP	by;bx:;Bdy;Hu;At;AdB;Aa;Ez;Ep;Es;JLS	c0;Eo;Aq;Ait;Km;Fh;Kt;Adx;Bx;Fj;Af;Bm;Ag;Bc;Bv;Ff;by:;MOVL	l1+12(FP), AX;He;MOVQ	(SI)(AX*1), AX;Ud;Eg;MOVQ	AX, (SI)(DX*1);MOVL	112(SP), AX;MOVL	AX, 64(CX);AuK;Bn;bz:;Dr;Ae;Ad;c0:;Ac;c1:;Mn;Bq;Ae;Ad;c2:;Ac;c3:;Dn;Ae;Ad;c4:;Ac;c5:;Mn;Ma;Ae;Ad;c6:;Ac;c7:;Gk;Bq;Ae;Ad;c8:;Ac;Gn

TEXT ·Fn353(SB), $160-20
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;AmR;Ail;Asi;Cu;Yk;Boj;LEAL	64(DI), R11;AoF;Avd;Bjb;Ow;Hx;De;Jq;a1:;MOVL	R12, 48(SP);BaQ;Mr;Uq;a2:;De;a3:;AoK;LEAL	4(CX), R10;Bi5;Dc;Lb;Ap9;Aac;Cc;Bj;Bs;Bz;Ec;JLS	ah;By;Ca;BbZ;Aeq;AcM;Um;Lm;Pm;MOVL	$70, BX;Bw;Af;Bm;Ag;Bc;ApI;Pn;Bk;Xl;Av;Hh;a4:;LEAL	-1(R11), R12;Bso;Xn;Asd;LEAL	(R10)(R11*4), R10;LEAL	-4(R10), R10;Dt;Asd;a5:;AoT;Boj;Bdp;Kj;Cj;MOVL	$70, DI;Ab;Ah;Am;Bh;Je;Ud;Se;MOVQ	SI, 136(SP);Azr;Bm1;MOVL	(R9)(R8*1), CX;LEAL	1(CX), BX;ADDL	$8, DX;Asc;BrW;AwK;AeX;Bbp;Lu;Aig;MOVQ	120(SP), DI;Aum;Bc;Jh;a6:;BkD;Atr;Qn;AlW;Dc;Rk;Au6;Qx;Cy;MOVQ	120(SP), R9;Ka;Aa;Cs;Da;Yh;JLS	af;Cz;Ct;BsL;ApT;Au3;Ajk;Wr;Ald;Br;Ko;Af;Ap;Ag;Bc;Bv;Fu;Dj;a7:;BtK;Qx;Cy;MOVQ	120(SP), R9;Ka;Aa;Cs;Da;Yh;JLS	ad;Cz;Ct;BsL;ApT;AiN;Ajk;Rl;Ald;Lf;Ko;Af;Ap;Ag;Do;Fg;Hb;Cq;Cn;Fx;a8:;Aft;As3;Bbr;Ast;Anz;a9:;Le;Abs;JLS	aa;SUBL	R8, R9;SHLL	$2, R9;Bp;Mu;MOVQ	DI, 128(SP);Atc;Bdq;LEAL	(AX)(R8*4), DX;LEAL	(AX)(R8*4), BX;LEAL	4(BX), BX;Av;Df;Vs;Ab;Ah;Am;Bh;Je;Baa;Bc;Ast;Aum;MOVQ	128(SP), DI;Le;aa:;LEAL	(AX)(R8*4), BX;Fz;AdV;MOVL	R8, (SI)(BX*1);MOVQ	136(SP), BX;MOVL	AX, (SI)(BX*1);INCL	(SI)(DX*1);ab:;Ago;Bn;ac:;Bt;Dn;Ae;Ad;ad:;Ac;ae:;Bt;Dn;Ae;Ad;af:;Ac;ag:;Bt;Bq;Ae;Ad;ah:;Ac;ai:;An;Jr;Af2;AoM;aj:;Ao1;AfW;Bj;Em;JGE	ak;Ax;Ab;Al;Aj;Ak;Ao;Bk;Apy;AaU;Qg;Acf;Ack;Eb;Aa;ak:;Aa5;SHRL	$1, R10;LEAL	(R13)(R10*1), DX;LEAL	(R12)(DX*4), R9;Ce;Bjq;LEAL	64(R9), BX;MOVWLZX	(BX)(R8*1), BX;Bfr;JCC	al;AkY;Ky;al:;Gm;Yq;BaJ;Att;Bbu;AcQ;BaP;SHLL	$3, BX;MOVL	BX, 100(SP);Iw;Fc;am:;Aa;Ao;Lt;Or;On;an:;Bj;Em;JGE	ao;Aii;Ax;Ab;Al;Aj;Ak;Ao;Lt;Ze;Bk;Apy;AdW;On;Azm;Nt;Ack;MOVL	68(SP), R15;Eb;Aa;ao:;Ac5;JEQ	ay;LEAL	(R12)(R9*1), CX;AxO;Dx;BoO;BpW;LEAL	4(AX), AX;He;BdD;LEAL	(R12)(R9*1), DX;BgB;CMPL	AX, CX;JHI	ax;JCS	aw;LEAL	(R12)(R9*1), AX;LEAL	2(AX), AX;He;BdD;LEAL	(R12)(DI*1), CX;LEAL	2(CX), CX;Dx;BoO;CMPL	CX, AX;JHI	av;JCS	au;AkM;BdD;Dt;Avc;AwJ;JHI	at;JCS	as;LEAL	(R12)(R9*1), R10;LEAL	6(R10), R10;Dt;Avc;ANDL	$32767, R10;BpW;LEAL	6(AX), AX;He;BdD;ANDL	$32767, AX;Awm;JHI	ar;JCS	aq;LEAL	8(R12), R10;CMPL	BX, R10;Pe;Aa;Ao;Lt;On;Qg;Acf;ap:;AvC;Avf;LEAL	66(DI), BX;Bt9;CMPL	BX, R9;JHI	az;JCC	az;AkY;Ky;aq:;Aa;Ao;On;Qg;Acf;AkY;Ky;ar:;Aa;Ao;Lt;On;Qg;Acf;Ky;as:;Aa;Ao;On;Qg;Acf;AkY;Ky;at:;Aa;Ao;Lt;On;Qg;Acf;Ky;au:;Aa;Ao;On;Qg;Acf;AkY;Ky;av:;Aa;Ao;Lt;On;Qg;Acf;Ky;aw:;Aa;Ao;On;Qg;Acf;AkY;Ky;ax:;Aa;Ao;Lt;On;Qg;Acf;Ky;ay:;Qg;Acf;az:;Bpj;AgJ;JHI	ai;An;Jr;b0:;LEAL	(R12)(DX*4), R10;Dt;Asd;LEAL	64(R10), R12;BoT;Ac5;JCS	a3;El;Adg;MOVL	DX, 88(SP);AkP;AcQ;BaQ;Aqp;MOVL	R12, 104(SP);Mr;Lk;b1:;ADDL	$66, R10;Avc;LEAL	66(DI), R11;Bua;Amx;JHI	b2;JCS	a3;Gb;Kq;Rf;b2:;Wk;Cg;b3:;Aa;An;AtY;Jr;b4:;Bj;Em;JGE	b5;Ba9;Ax;Ab;Al;Aj;Ak;Ao;Aow;An;Bk;Apy;Jr;Pi;Qg;MOVL	104(SP), R12;AhW;Eb;Aa;b5:;AeP;Ys;LEAL	(R13)(R10*1), R15;AxQ;Et;BdI;LEAL	(R13)(DI*1), R9;AmW;Ce;Avf;LEAL	(R13)(R10*1), BX;LEAL	(R13)(DI*1), AX;Aw2;JHI	bd;JCS	bc;Bp3;LEAL	2(R9), R9;Ce;Avf;Bp1;LEAL	2(R15), R15;Et;BdI;Arc;JHI	bb;JCS	ba;Acq;Avf;AdZ;BdI;Arc;JHI	b9;JCS	b8;Bp3;LEAL	6(R9), R9;Ce;Avf;ANDL	$32767, R9;Bp1;LEAL	6(R15), R15;Et;BdI;ANDL	$32767, R15;Arc;JHI	b7;JCS	b6;LEAL	8(R13), R9;Aq9;Rn;Aa;An;Jr;Rj;b6:;Aa;An;Jr;Cg;b7:;Aa;An;Jr;Kz;b8:;Aa;An;Jr;Cg;b9:;Aa;An;Jr;Kz;ba:;Aa;An;Jr;Cg;bb:;Aa;An;Jr;Kz;bc:;Aa;An;Jr;Cg;bd:;Aa;An;Jr;Kz

TEXT ·Fn354(SB), $184-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ah7;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Aoo;BgJ;Aa3;LEAL	4(CX), R10;Bi5;BfG;La;MOVQ	R8, 168(SP);Bbv;BaL;LEAL	56(BX), R11;BaT;LEAL	80(BX), R12;AyX;MOVL	(R11)(R8*1), R15;Fr;Ae0;Ds;Lj;BlR;Blu;AtJ;LEAL	52(BX), CX;Anr;AoH;Arw;Ht;Us;a1:;Ai;Hh;a2:;BhR;MOVL	(R8)(DX*1), CX;a3:;LEAL	(R11)(R11*2), DX;LEAL	(CX)(DX*4), CX;a4:;Aed;Bs;Hz;Cx;Bn;a5:;LEAL	76(BX), R12;Bjb;AmA;JHI	a6;Bq7;Hw;a6:;LEAL	52(BX), DI;LEAL	60(BX), R12;AyX;MOVL	(DI)(R8*1), BX;AqU;JCS	a9;BkN;MOVL	DI, 124(SP);BaY;BeJ;LEAL	1(CX), R15;AmC;CMOVLCS	R13, R15;AwU;BiN;CMOVLHI	R15, R13;BlK;LEAL	(R13)(R13*2), R15;SHLL	$2, R15;Gm;Rk;BtI;AqG;Cc;Bj;Bs;Bz;Ec;Adh;By;Ca;MOVQ	(R8)(SI*1), DX;Aeq;Fy;Yf;Nl;Pm;Uc;Bw;Af;Bm;Ag;Bc;Bv;Fu;Dj;a7:;AlO;AqG;Cc;Bj;Bs;Bz;Ec;JLS	ac;By;Ca;MOVQ	(R8)(SI*1), DX;Aeq;Abk;Axa;Kc;Ft;Zk;Bw;Af;Du;Ag;Do;Fg;Hb;Cq;Cn;Fx;a8:;AhB;Aky;Bbr;BjB;Anz;AdP;AkO;Gq;Nv;Cn;Av;AhV;Va;Gf;Iz;If;a9:;Ml;aa:;MOVL	BX, (R8)(DI*1);LEAL	1(CX), DI;MOVL	DI, (R8)(R11*1);LEAL	(CX)(CX*2), DI;LEAL	(BX)(DI*4), R12;LEAL	(BX)(DI*4), DI;AmU;Cr;MOVQ	$0, (R8)(DI*1);Acw;MOVL	$0, (R8)(DI*1);Bsc;AkO;Qn;Cg;ab:;Au;Bq;Ae;Ad;ac:;Ac;ad:;Au;Ae;Ad;ae:;Ac;af:;LEAL	167(BX), CX;MOVB	$1, (R8)(CX*1);LEAL	-4(R9), CX;LEAL	-8(R9), DX;LEAL	-12(R9), R12;Dx;Bq5;Eg;Bq6;Eh;Bq8;LEAL	28(BX), R13;Bje;Ds;Yn;MOVQ	CX, 160(SP);BcZ;MOVQ	R12, 144(SP);Ba6;LEAL	24(BX), R15;BlM;LEAL	64(BX), CX;Ah6;LEAL	52(BX), R12;MOVL	R12, 116(SP);LEAL	108(BX), R10;AoP;LEAL	92(BX), DX;Atr;LEAL	96(BX), DI;MOVL	DI, 104(SP);Acq;MOVQ	R9, 136(SP);ADDL	$108, BX;MOVL	BX, 100(SP);Id;Ht;Rg;ag:;Ai;ah:;Gh;JCS	ai;Ai;Hn;ai:;LEAL	-4(R9), CX;BiU;AqW;Rm;Ai;Hn;aj:;LEAL	24(BX), DX;LEAL	(CX)(CX*2), DI;AeC;ADDL	(R8)(DX*1), DI;AmV;MOVL	(DX)(R8*1), R11;Bsi;Bq6;LEAL	18(DI), DX;ORL	$16384, (R8)(DX*1);BhR;MOVL	(R10)(R8*1), BX;LEAL	(BX)(BX*2), CX;AlW;ADDL	(R8)(DX*1), CX;Arw;MOVL	$0, (R8)(DX*1);Hn;ak:;Aa;AkN;Aft;al:;Bj;Em;JGE	am;Af5;Aa2;Ax;Ab;Al;Aj;Ak;Pj;Ze;Ns;MOVQ	168(SP), R8;Qk;Uy;Vb;AnI;Ab1;Asy;Eb;am:;LEAL	(DI)(DI*2), AX;Avk;ADDL	(R8)(R15*1), AX;LEAL	18(AX), DX;Att;MOVL	(DX)(R8*1), DX;BTL	$14, DX;JCS	b4;Ah1;ADDL	$4, AX;BiQ;Bi9;Aq3;Adi;LEAL	(AX)(AX*2), R11;BdX;ADDL	(R8)(R12*1), R11;Js;an:;AkO;ANDL	$4095, DX;LEAL	4(CX), AX;BiQ;CMPL	AX, DX;JHI	ao;Pj;Vb;Lk;ao:;Dx;IMUL3L	$28, DX, DX;ADDL	(R8)(CX*1), DX;Ax0;LEAL	4(DX), AX;AoL;ADDL	$16, DX;Ay0;BmH;BiU;BiQ;Bjb;Uk;JCS	aq;LEAL	16(DX), R10;Asd;ADDL	R12, R10;Anq;CMPL	BX, R10;JCS	ap;AaG;Afr;Mc;ap:;LEAL	24(DX), BX;ADDL	$20, DX;MOVL	(DX)(R8*1), DX;MOVL	(BX)(R8*1), BX;Cv;Oy;ADDL	DX, AX;Yt;aq:;SHRQ	$56, DX;LEAL	(DX)(R12*1), BX;Asg;AwK;JCS	ar;AaG;Afr;Mc;ar:;Gj;as:;ADDL	CX, BX;at:;AaG;MOVL	(CX)(R8*1), DX;CMPL	AX, DX;JCC	au;Afr;Mc;au:;Aaq;Afr;Sz;av:;Afr;MOVL	(DX)(R8*1), R10;AwK;JCC	b3;aw:;Jo;JCS	ax;Bcc;Bm2;Aop;Jq;ax:;Bm2;MOVL	(BX)(R8*1), R10;BfE;AjF;Bcc;Aop;Jq;ay:;Adf;Bcc;Xv;Kz;az:;Aop;LEAL	16(R10), R11;Avd;Bcc;MOVL	(DX)(R8*1), AX;Amn;JHI	b0;Xv;Kz;b0:;MOVQ	136(SP), R11;MOVL	(R11)(R8*1), AX;ADDL	$60, AX;LEAL	14(R10), R11;Avd;BpT;BdX;ADDL	(R8)(AX*1), R11;ADDL	$18, R11;Avd;BTL	$7, R11;JCC	b1;Pj;Ze;Uy;Vb;AnI;Lk;b1:;Xv;Atl;MOVL	R12, (R8)(BX*1);ADDL	$16, R10;Avc;MOVL	R10, (R8)(DX*1);b2:;Pj;Ze;Uy;Vb;AnI;Hj;Lk;b3:;LEAL	1(R11), BX;ANDL	$4095, BX;ANDL	$-20480, R11;ORL	BX, R11;Bkq;MOVL	R11, (R8)(BX*1);Sv;Pj;Ze;Uy;Vb;AnI;b4:;LEAL	1(DI), DX;BrJ;AqX;JHI	ak;Aa;An;Bk;AdP;Gf;Iz;Jp;b5:;ADDL	$12, DX;AfP;Vb;b6:;Bj;Em;JGE	b7;AkJ;BaB;Ax;Ab;Al;Aj;Ak;Rz;An;Lq;MOVQ	168(SP), R8;Iz;AdP;AhD;Aox;MOVL	52(SP), R15;Eb;Aa;b7:;Df;Brg;BfG;AbB;Aan;Abr;Yx;Bk;Vb;b8:;Zk;Hh;b9:;MOVL	$0, (R8)(CX*1);Atk;LEAL	-1(R13), CX;Br9;CMPL	DI, $-1;Adq;Bk;Vb;Hw;ba:;Pl;AfP;Cg

TEXT ·Fn36(SB), $248-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Ad1;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As;Ck;Lj;Gz;Ahj;Acq;BqA;LEAL	1(CX), R8;Ahj;LEAL	1(BX), R9;ADDQ	SI, R9;LEAL	2(CX), R10;LEAL	2(BX), R11;AvY;LEAL	3(CX), R12;Bu;SETNE	(R9);MOVBLZX	(R10)(SI*1), R8;Bu;SETNE	(R11);MOVBLZX	(R12)(SI*1), R8;Bu;Yk;AtP;Id;MOVL	$4, R10;Fi;Dj;a1:;AxX;Aj7;Bp;Yk;Ap4;Bbm;Aru;BaM;MOVL	$4, R11;Iw;Hn;a2:;Bg;Bn;a3:;ADDL	$28, R11;AoL;AcI;a4:;MOVL	R12, 100(SP);Aic;LEAQ	-1(DX), BX;Az;Ajy;MOVL	R9, 104(SP);Ab;Al;Aj;Ak;AiA;Ab5;AnH;Afy;Akx;Azj;Ba;Aa;a5:;MOVL	(R10)(SI*1), DX;Bgx;LEAL	-2(R13), R13;Ek;MOVB	$0, (SI)(R13*1);Bgx;LEAL	-4(R13), R13;Ek;MOVW	$0, (SI)(R13*1);Bgx;LEAL	4(R13), R13;Ek;MOVL	(R13)(SI*1), DI;ADDL	R11, DX;Ck;Sw;MOVQ	R13, 200(SP);MOVQ	BX, 152(SP);Eg;MOVL	(DX)(SI*1), BX;Ai;Ab;Ah;Am;Bh;Abp;Agc;AiA;BiG;Azz;MOVL	(DX)(SI*1), R9;Aa;Bm2;AfV;Afy;Akx;Azj;a6:;LEAL	1(R12), DX;CMPL	R9, DX;JHI	a3;AcI;Fw;a7:;AhD;Ku;Aa;Ao;Ah4;Vq;AfY;An;Ve;a8:;BaT;BaL;AtT;Dv;Jd;JGE	a9;Ap4;Gj;Ab;Al;Aj;Ak;Ao;An;AiA;Ve;Ab3;AdP;Vb;Ea;Aa;a9:;LEAL	8(BX), R12;Bjv;CMPL	R9, R13;JCS	ai;LEAL	4(BX), R15;LEAL	1(R13), DI;ADDL	$12, BX;MOVL	BX, 144(SP);Anv;MOVL	(SI)(R15*1), R9;CMPL	BX, DI;JCC	b1;Blx;MOVL	R15, 136(SP);MOVL	DI, 64(SP);ADDL	BX, BX;AqV;CMOVLCS	BX, DI;CMPL	DI, $8;Ar5;CMOVLHI	DI, R8;MOVL	R8, 120(SP);IMUL3L	$28, R8, DI;Aa2;Bp;Rc;Ck;Un;Apg;LEAL	-8(R9), R13;Ek;MOVQ	(SI)(R13*1), R13;MOVQ	R13, 168(SP);MOVLQSX	R13, BX;BcT;Ph;Bo7;Aif;BbJ;AuM;Bmn;AvR;Aru;SHRQ	$5, R13;MOVQ	R13, 184(SP);MOVLQSX	R13, R13;BeN;MOVQ	R13, 176(SP);ADDL	$4, R13;SUBL	R11, R9;Aph;AwK;MOVL	$-1, R15;Bfi;Amt;CMOVLHI	R10, R11;Ql;BfF;CMOVLCS	R13, R10;BfA;JLS	aa;Bey;Bd6;Wj;ADDL	$65539, R11;Bd7;AeV;Dt;AmZ;Am2;Eu;Ax5;Aya;Av5;Ame;AiR;Ai0;Aqh;Dt;Ya;Hq;No;Aaa;BSRQ	R11, R10;Ame;AiR;Ai0;Aqh;Hq;Xc;AiU;AwL;Wl;Gd;aa:;AeV;Eu;Ax5;Aya;BSRQ	R11, R11;ADDQ	$-32, R11;NEGQ	R11;Dc;Ym;Wj;ADDL	$-32, R11;Aqi;Eu;Ya;Js;No;Aaa;Dt;AmZ;Am2;Av5;Ame;AiR;Ai0;Aqh;Hq;Xc;AiU;AwW;Rl;ab:;MOVLQSX	R9, R9;Amh;Lk;ac:;Dv;Bg;MOVQ	168(SP), CX;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Nl;Uj;Tm;Bl;Kz;ad:;Xs;Wc;Ie;AlI;Bnc;Mj;Jf;Aai;Bp;Oe;Au2;Ail;Fi;AkC;Wm;ae:;ArK;Jv;Gu;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Kz;af:;MOVL	R13, 60(SP);Dv;Bg;Bhl;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Lm;Uj;Tm;Gs;Jp;ag:;Adz;Jk;Ce;AcS;Agt;AlJ;Aff;ah:;Tt;Az6;Jq;ai:;LEAL	4(BX), R12;Afq;ADDL	R11, R12;aj:;LEAL	(CX)(R10*1), R13;Ek;Ahn;Sf;BeS;LEAL	(R10)(CX*1), DI;Bg2;Cr;LEAL	1(R12), AX;AqJ;LEAL	(R10)(CX*1), BX;LEAL	2(BX), BX;Fz;LEAL	2(R12), R9;ADDQ	SI, R9;LEAL	(R10)(CX*1), CX;LEAL	3(CX), CX;Dx;LEAL	8(R12), R8;Bbm;LEAL	12(R12), R11;Fr;SETNE	(R15);MOVBLZX	(SI)(DI*1), R13;Fr;SETNE	(AX);MOVBLZX	(SI)(BX*1), R13;Fr;SETNE	(R9);Anw;Atm;MOVL	(SI)(R11*1), R9;AmF;JCC	ar;Bay;MOVL	R11, 140(SP);AoY;LEAL	4(R12), R9;Bl6;Br3;Fr;Mv;AkX;LEAL	-8(R13), R15;Et;Bs8;MOVQ	R15, 160(SP);BbM;Ar1;Bd3;Aii;BbL;AuM;Bmn;AvR;LEAL	4(BX), AX;Bph;MOVQ	R15, 184(SP);BbN;ADDQ	CX, R15;Boi;Beu;Bpl;AkW;CMPL	AX, BX;MOVL	$-1, R10;Bfg;CMPL	AX, R12;CMOVLHI	AX, R12;Kh;AwL;Bfi;BfA;AjC;Bey;Bd6;Wj;ADDL	$65539, R12;Bd8;AgM;Dt;AmZ;Am2;Eh;Ax6;Ayb;Av5;Ame;AiR;Ai0;Aqh;Dt;Av;Hq;No;Aaa;BSRQ	R12, R10;Ame;AiR;Ai0;Aqh;Hq;Xc;AiU;AwL;Yp;Kx;ak:;AgM;Eh;Ax6;Ayb;Be5;BeL;NEGQ	R12;El;Sx;Wj;Avv;NEGL	R12;Eh;Av;Nx;No;Aaa;Dt;AmZ;Am2;Av5;Ame;AiR;Ai0;Aqh;Hq;Xc;AiU;AwW;Pe;al:;MOVLQSX	R13, R10;ADDQ	AX, R10;Sz;am:;Dv;Aa;Bg;Bm4;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Tf;Uj;Tm;AaY;Ab5;Xh;AnQ;Ii;AcI;Mx;an:;Xs;Wc;Ie;AlI;Qm;Bnb;Jf;Awj;Cu;Aaq;Au1;AoP;Fi;AfK;Ig;ao:;Dv;Aa;Bg;Bhl;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Tg;Uj;Tm;Qm;Gs;Gt;ap:;Adz;Qm;Im;Aqt;ORQ	$4, R10;Btv;Aff;aq:;Zl;Rh;ar:;Ck;Wt;LEAL	7(R10), BX;Yt;as:;Bds;BcZ;LEAL	4(R12), DX;Any;Lw;LEAL	(R10)(DX*1), CX;LEAL	7(CX), CX;Aa;Ab;Ah;Am;Bh;Je;Azz;Xx;Zc;Azv;LEAL	(R8)(DX*1), BX;LEAL	7(BX), BX;Alh;at:;Afx;ADDL	$28, R8;Akl;IMUL3L	$28, R9, R10;Amu;Rk;Aa;Fw;au:;AnQ;MOVL	AX, (SI)(R11*1);AnP;Ak0;Ab5;AdP;Acm;Ko;Vs;Ur;av:;Gy;Gl;Au;Bjz;Alj;Ali;Ab;Ah;Am;Bh;Hm;Aa;As;Jt;AaY;Ab5;Xh;AnQ;Bcl;aw:;LEAL	-8(R10), R12;Eh;MOVQ	160(SP), R13;ANDL	$31, R13;Atq;SHLQ	$5, R15;ORQ	R15, R13;MOVQ	R13, (SI)(R12*1);ax:;Azh;AoJ;Ad4;Ap0;AfY;Ay;Rh;ay:;Be;Az;JGE	az;AkQ;Au;Ab;Al;Aj;Ak;Ay;Aem;ApA;Qm;Uy;Akz;AfK;Ba;az:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Amt;JHI	ay;Ri;b0:;BjF;Asx;Atz;Qh;Bbk;Vb;MOVL	140(SP), R12;Aa5;Lg;Aa0;Ko;Ao;Ve;AdP;Oq;Aa;b1:;MOVL	DI, (SI)(R12*1);IMUL3L	$28, R13, R13;LEAL	(R13)(R9*1), BX;BgC;LEAL	24(DI), DI;Cr;MOVL	$0, (SI)(DI*1);BgC;AxJ;Cr;MOVQ	$0, (SI)(DI*1);LEAL	(R13)(R9*1), R9;ArF;Ce;MOVQ	$0, (SI)(R9*1);Acq;MOVQ	$0, (SI)(R9*1);AnB;IMUL3L	$28, R9, R12;ADDL	(SI)(R15*1), R12;ADDL	$-28, R12;Uq;b2:;Lc;Azi;Axx;AaZ;Vl;Pq;Jq;b3:;Gy;Gl;Au;Bkq;Alj;MOVQ	168(SP), DI;Ab;Ah;Am;Bh;Hm;Aa;As;Jt;Ns;AnL;MOVL	140(SP), R12;Wc;b4:;BgZ;Dt;MOVQ	168(SP), R11;AgC;Ad0;SHLQ	$5, R13;ORQ	R13, R11;Btx;Gj;Zl;Ay;Kz;b5:;Be;Az;JGE	b6;Aid;Au;Ab;Al;Aj;Ak;Ay;AiD;ApA;Jr;Mj;Aom;AkC;Ba;b6:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	b5;Mc

TEXT ·Fn363(SB), $128-28
Dh;Dg;Dk;Ee;Fl;Bd;Az;Dw;Ab;Al;Aj;Ak;Ao;Bk;Ba;Aa;a0:;As;LEAL	1(DI), R8;Ahj;Ps;Lj;LEAL	7(DI), R8;Ahj;Ps;Tg;Gz;MOVQ	R8, 80(SP);AbO;Ak1;De;Ii;Kw;a1:;Cr;Qb;Ck;La;AbN;BoK;De;Hh;a2:;Ai;a3:;Li;Aaf;Hz;Cx;Bn;a4:;Ao;Bq;Ge;a5:;AkL;Be;Az;JGE	a6;Abj;Ab;Al;Aj;Ak;Ao;Nr;Kn;Ba;Aa;a6:;AbM;Hu;At;AdB;Ez;Ep;Es;Ae1;Eo;Aq;Jl;Zr;Fh;Jz;Pd;Ft;Br;Bw;Af;Du;Ag;Aa;Db;Aw;Zj;AdH;En;Bfy;Rk;ArA;ADDQ	CX, DI;Cy;Fv;Ej;Fp;Qz;Adh;Fo;Ct;Air;Agk;AcN;Yh;Nl;Ap5;Ar;Ai;Af;Ap;Ag;Aa;As;Ex;Lp;En;Awv;Lb;AhR;Bq;Cg;a7:;Ah8;Beq;Mu;Bg0;AgL;JLS	a8;CMPL	DI, $4;Mu;Dd;Rb;a8:;AdA;AeI;At;AaB;Ez;Ep;Es;JLS	ac;Eo;Aq;Jl;Er;Iv;Fa;Kc;Ar;Ai;Af;Ap;Ag;Aa;As;Bd;Ao;Ge;Hh;a9:;Bq;Fw;aa:;AhR;Bq;Cg;ab:;Ef;Ax;Ae;Ad;ac:;Ac;ad:;Dr;Dm;Ae;Ad;ae:;Ac;af:;Ef;Ae;Ad;ag:;Ac;ah:;Ak6;Aic;BbY;Br;Ai;AlF;Af;Ap;Ag;Aa;As;Bd;AfM;Ac2;AiS;AyA;AfG;Ck;Ic;MOVBLZX	DIB, R10;Acg;ANDL	DI, R10;ORL	R10, DX;Atu;XORL	$1, DX;Lq;ORL	DI, DX;Ao;Bk;ApX;Jk;ai:;Ah9;AoS;Be;Az;JGE	aj;Abj;Ab;Al;Aj;Ak;Ao;Vh;Kn;Bk;ApX;Jk;Mg;Ba;Aa;aj:;Aso;CMPL	R11, $122;JLE	ak;Aa6;Bem;Mv;AeN;Te;Mw;ak:;Aa6;ADDL	$-60, R11;Mv;Oc;Yp;AeN;Mv;El;Mv;CMPL	R12, $38;Mv;al:;El;Pe;Fi;Fc;am:;Cb;Bg;Hy;Nx;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Ao;Vh;ApX;Jk;Mg;Pl;Bk;an:;Bqq;BbF;AbQ;Asp;AiK;AiH;AmK;JLS	dl;AiF;Bd4;BmD;BcL;Bf;Wi;Rd;JMP	dk;ao:;AmS;MOVW	$7, (SI)(R8*1);Uk;JCS	aw;ap:;Mm;Pg;Bu;Th;AxZ;Pg;Ps;Ok;aq:;AmS;BoJ;LEAL	12(CX), R8;Di;At;Jj;Ej;Fp;Fa;JLS	dj;Fo;Aq;Vz;Ju;Fh;Kt;JNE	di;Ar;Br;Af;Ap;Ag;Aa;Db;Bd;Ng;Vu;MOVQ	DI, 80(SP);AmX;Aea;Ky;ar:;AxK;AbS;Ms;AgQ;AxM;AdC;Ms;Oy;Ai;Cg;as:;AmV;AbS;Cv;Add;Ai;Cg;at:;BhQ;AdC;Cv;AeY;Ai;Cg;au:;AxU;AdC;Cv;Aaq;Ai;Cg;av:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn364(SB);Bo;Bc;Ff;Nd;Av;Df;Cg;aw:;Bi;Cg;ax:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn365(SB);Bo;Bc;Ff;Nd;Av;Df;Cg;ay:;Ex;Dq;Cq;Ng;az:;Be;Az;JGE	b0;AuL;Ab;Al;Aj;Ak;Auk;Ng;Ex;Dq;Ba;Aa;b0:;MOVL	(CX)(DI*1), R9;Bp;Oe;CMPL	R9, $125;Ys;Cb;Bg;Hy;Gf;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ug;Bb;Adg;Dq;LEAQ	(SI)(R8*1), R9;Ha;Gp;MOVQ	80(SP), R10;Br0;AlB;AuE;Ajj;JLS	dh;AuB;Hd;MOVQ	(DI)(R9*1), AX;ApT;Bf;Gx;JNE	dg;Ak6;Ald;Au;Aw;Bi;Ko;Af;Ap;Ag;Aa;As;Bd;AfM;Ac2;Yw;Ai;Oh;b1:;Au;Lh;De;Kp;Agx;Ex;Hi;b2:;AmX;Aea;Wm;b3:;Bi;Cg;b4:;Bq;Cq;Ng;Dq;b5:;Be;Az;JGE	b6;MOVQ	CX, 88(SP);Ab;Al;Aj;Ak;MOVQ	88(SP), CX;Ng;Ex;Dq;Ba;Aa;b6:;LEAQ	(CX)(R8*1), R9;Ha;Mz;Gv;Jc;Ajk;AjI;Jb;Hd;BbW;BcJ;Bf;Iy;Adr;Vy;In;Bi;Af;Du;Ag;Aa;As;Ex;Om;En;Cf;Adp;Ai;Ji;b7:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Ex;b8:;Cf;Ro;Om;CMPL	CX, $58;AbB;Bq;Mc;b9:;Lh;Arw;AbS;Agx;ba:;Uk;JCS	be;Ac0;JCC	bb;Df;Bq;Cg;bb:;Ama;Ayt;Aaj;AbC;Ai;Bq;Cg;bc:;Om;Amp;JEQ	bd;Ai;Bq;Cg;bd:;Ao;Bq;Mx;be:;Df;Bq;Cg;bf:;Fq;Ae;Ad;bg:;Ac;bh:;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Bd;Lr;bi:;Atj;Be;Az;Ajz;Zu;Ab;Al;Aj;Ak;Lr;Ot;Ba;Aa;bj:;Ex;Cw;Bu;Ads;De;Oi;bk:;Cb;Bg;Hy;Dy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Lr;Pk;Ex;bl:;Cv;JEQ	br;My;bm:;Lr;Bq;bn:;Be;Az;JGE	bo;Abj;Ab;Al;Aj;Ak;Lr;Kn;Ex;Ba;Aa;bo:;Dq;Di;At;Ew;Cs;Da;Co;JLS	df;Cz;Aq;Ia;Hs;Bf;Dp;JNE	de;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Om;En;Cf;Afa;Ai;Ae5;bp:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Ex;bq:;Cf;Aay;Lr;Bq;br:;Cw;CMPL	R8, $90;JGT	c9;ADDL	$-33, R8;Vv;CMPQ	R8, $30;JHI	b3;LEAQ ·Fn363_jt2651(SB), DX;JMP (DX)(R8*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x48DF8374;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB7207C8B;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC8FB8D8F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37047270;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3056E6FD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCFA91902;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x304B6125;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCFB49EDA;JMP ca;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3EB8384B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC147C7B4;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3AEBA12B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC5145ED4;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF3B31AE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30C4CE51;JMP bs;bs:;Dq;Di;At;Ew;Cs;Da;Co;JLS	d7;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d6;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Bd;Ajg;JEQ	bx;AeR;Ajs;JMP	c7;bt:;Dn;bu:;Be;Az;JGE	bv;Abj;Ab;Al;Aj;Ak;Kn;Ex;Ba;Aa;bv:;Dq;Di;At;Ew;Cs;Da;Co;JLS	cy;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cx;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Bu;Aju;Ye;JNE	bt;bw:;Dn;Bi;Oh;bx:;Be;Az;JGE	by;Abj;Ab;Al;Aj;Ak;Kn;Ex;Ba;Aa;by:;Dq;Di;At;Ew;Cs;Da;Co;JLS	d5;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d4;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Bd;Tc;bz:;Dn;c0:;Be;Az;JGE	c1;MOVQ	SI, 96(SP);Ab;Al;Aj;Ak;Aes;Ba;Aa;c1:;Ex;Cw;Ajg;Ag8;Dq;Di;At;Ew;Cs;Da;Co;JLS	d3;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d2;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;AeR;Adx;Adm;c2:;Bu;Ag7;Ag0;c3:;Dq;Di;At;Ka;Cs;Da;Co;JLS	d1;Cz;Aq;Ia;Hs;Bf;Dp;AgT;Ey;c4:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	dd;Fo;Aq;Vz;Ju;Bf;Kt;JNE	dc;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Bf3;AlV;Anb;Lh;Aew;Mh;Hi;c5:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	db;Fo;Aq;Vz;Ju;Bf;Kt;JNE	da;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Ajh;AiT;Anb;Lh;Aew;Mh;Hi;c6:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	d9;Fo;Aq;Vz;Ju;Bf;Kt;JNE	d8;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Aak;AiT;Anb;Lh;Aew;Mh;Hi;c7:;Lh;De;It;Mh;Hi;c8:;Lh;De;It;Mh;Hi;c9:;Lg;ADDL	$-91, R8;AmD;JGT	cb;Bep;Rn;ca:;Apm;BhD;Pg;Bu;Oe;Df;De;It;Mh;Hi;cb:;Ul;Ajx;Ajf;Oe;CMPL	R8, $5;JNE	cd;cc:;Lh;De;It;Mh;Hi;cd:;Vt;ADDL	$-123, R9;Afd;Apm;LEAL	8(DX), R8;Pg;Bu;Oe;Df;De;It;Mh;Hi;ce:;Jy;JNE	cf;Lh;De;It;Mh;Hi;cf:;CMPL	R8, $105;Rn;Dq;Di;At;Ew;Cs;Da;Co;JLS	cw;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cv;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;BfZ;JNE	cj;Dq;Di;At;Ka;Cs;Da;Co;JLS	cu;Cz;Aq;Ia;Hs;Bf;Dp;JNE	ct;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Om;AgE;JLS	cg;AgF;Avh;Rs;AgZ;cg:;Lu;Bef;AlM;AqE;AbT;Bd0;Acr;Bec;AgC;Aqk;Bgu;Ayy;Amk;Al4;AcY;ch:;Bd;Bu;JEQ	ci;BiF;Aav;ci:;Lh;De;It;Mh;Hi;cj:;Bi;Dn;Cg;ck:;Dm;Dy;Ex;cl:;Ah5;Be;Az;JGE	cm;Abj;Ab;Al;Aj;Ak;Xi;Kn;Ex;Ba;Aa;cm:;BoD;ADDL	CX, R8;ADDQ	SI, R8;BiB;Anx;Abs;AjP;Dq;Di;At;Ew;Cs;Da;Co;JLS	cs;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cr;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Hf;AdV;Adb;Aha;MOVQ	80(SP), DX;Ask;AgE;JLS	cn;AgF;SETCS	CL;AbV;JMP	co;cn:;Gz;Al3;Lu;Avs;Ai8;AlM;AeG;Pg;AlY;ORL	R8, R9;Bgw;Pg;Amk;Al4;AcY;Dy;co:;Cf;JEQ	cp;Bi;Dm;Cg;cp:;Lh;Kp;Mh;Ap0;De;Hi;cq:;Bi;Cg;cr:;Bt;Ae;Ad;cs:;Ac;ct:;Bt;Ae;Ad;cu:;Ac;cv:;Bt;Ae;Ad;cw:;Ac;cx:;Bt;Ae;Ad;cy:;Ac;cz:;Lr;Oh;d0:;Bt;Ae;Ad;d1:;Ac;d2:;Bt;Ae;Ad;d3:;Ac;d4:;Bt;Ae;Ad;d5:;Ac;d6:;Bt;Ae;Ad;d7:;Ac;d8:;Dr;Ae;Ad;d9:;Ac;da:;Dr;Ae;Ad;db:;Ac;dc:;Dr;Ae;Ad;dd:;Ac;de:;Bt;Ae;Ad;df:;Ac;dg:;Ae;Ad;dh:;Ac;di:;Dr;Ae;Ad;dj:;Ac;dk:;Io;Ae;Ad;dl:;Ac;Gn

TEXT ·Fn373(SB), $128-28
Dh;Dg;Dk;Ee;Fl;Bd;Az;Dw;Ab;Al;Aj;Ak;Ao;Bk;Ba;Aa;a0:;As;LEAL	1(DI), R8;Ahj;Ps;Lj;LEAL	7(DI), R8;Ahj;Ps;Tg;Gz;MOVQ	R8, 80(SP);AbO;Ak1;De;Ii;Kw;a1:;Cr;Qb;Ck;La;AbN;BoK;De;Hh;a2:;Ai;a3:;Li;Aaf;Hz;Cx;Bn;a4:;Ao;Bq;Ge;a5:;AkL;Be;Az;JGE	a6;Abj;Ab;Al;Aj;Ak;Ao;Nr;Kn;Ba;Aa;a6:;AbM;Hu;At;AdB;Ez;Ep;Es;Ae1;Eo;Aq;Jl;Zr;Fh;Jz;Pd;Ft;Br;Bw;Af;Du;Ag;Aa;Db;Aw;Zj;AdH;En;Bfy;Rk;ArA;ADDQ	CX, DI;Cy;Fv;Ej;Fp;Qz;Adh;Fo;Ct;Air;Agk;AcN;Yh;Nl;Ap5;Ar;Ai;Af;Ap;Ag;Aa;As;Ex;Lp;En;Awv;Lb;AhR;Bq;Cg;a7:;Ah8;Beq;Mu;Bg0;AgL;JLS	a8;CMPL	DI, $4;Mu;Dd;Rb;a8:;AdA;AeI;At;AaB;Ez;Ep;Es;JLS	ac;Eo;Aq;Jl;Er;Iv;Fa;Kc;Ar;Ai;Af;Ap;Ag;Aa;As;Bd;Ao;Ge;Hh;a9:;Bq;Fw;aa:;AhR;Bq;Cg;ab:;Ef;Ax;Ae;Ad;ac:;Ac;ad:;Dr;Dm;Ae;Ad;ae:;Ac;af:;Ef;Ae;Ad;ag:;Ac;ah:;Ak6;Aic;BbY;Br;Ai;AlF;Af;Ap;Ag;Aa;As;Bd;AfM;Ac2;AiS;AyA;AfG;Ck;Ic;MOVBLZX	DIB, R10;Acg;ANDL	DI, R10;ORL	R10, DX;Atu;XORL	$1, DX;Lq;ORL	DI, DX;Ao;Bk;ApX;Jk;ai:;Ah9;AoS;Be;Az;JGE	aj;Abj;Ab;Al;Aj;Ak;Ao;Vh;Kn;Bk;ApX;Jk;Mg;Ba;Aa;aj:;Aso;CMPL	R11, $122;JLE	ak;Aa6;Bem;Mv;AeN;Te;Mw;ak:;Aa6;ADDL	$-60, R11;Mv;Oc;Yp;AeN;Mv;El;Mv;CMPL	R12, $38;Mv;al:;El;Pe;Fi;Fc;am:;Cb;Bg;Hy;Nx;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Ao;Vh;ApX;Jk;Mg;Pl;Bk;an:;Bqq;BbF;AbQ;Asp;AiK;AiH;AmK;JLS	dl;AiF;Bd4;BmD;BcL;Bf;Wi;Rd;JMP	dk;ao:;AmS;MOVW	$7, (SI)(R8*1);Uk;JCS	aw;ap:;Mm;Pg;Bu;Th;AxZ;Pg;Ps;Ok;aq:;AmS;BoJ;LEAL	12(CX), R8;Di;At;Jj;Ej;Fp;Fa;JLS	dj;Fo;Aq;Vz;Ju;Fh;Kt;JNE	di;Ar;Br;Af;Ap;Ag;Aa;Db;Bd;Ng;Vu;MOVQ	DI, 80(SP);AmX;Aea;Ky;ar:;AxK;AbS;Ms;AgQ;AxM;AdC;Ms;Oy;Ai;Cg;as:;AmV;AbS;Cv;Add;Ai;Cg;at:;BhQ;AdC;Cv;AeY;Ai;Cg;au:;AxU;AdC;Cv;Aaq;Ai;Cg;av:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn374(SB);Bo;Bc;Ff;Nd;Av;Df;Cg;aw:;Bi;Cg;ax:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn375(SB);Bo;Bc;Ff;Nd;Av;Df;Cg;ay:;Ex;Dq;Cq;Ng;az:;Be;Az;JGE	b0;AuL;Ab;Al;Aj;Ak;Auk;Ng;Ex;Dq;Ba;Aa;b0:;MOVL	(CX)(DI*1), R9;Bp;Oe;CMPL	R9, $125;Ys;Cb;Bg;Hy;Gf;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ug;Bb;Adg;Dq;LEAQ	(SI)(R8*1), R9;Ha;Gp;MOVQ	80(SP), R10;Br0;AlB;AuE;Ajj;JLS	dh;AuB;Hd;MOVQ	(DI)(R9*1), AX;ApT;Bf;Gx;JNE	dg;Ak6;Ald;Au;Aw;Bi;Ko;Af;Ap;Ag;Aa;As;Bd;AfM;Ac2;Yw;Ai;Oh;b1:;Au;Lh;De;Kp;Agx;Ex;Hi;b2:;AmX;Aea;Wm;b3:;Bi;Cg;b4:;Bq;Cq;Ng;Dq;b5:;Be;Az;JGE	b6;MOVQ	CX, 88(SP);Ab;Al;Aj;Ak;MOVQ	88(SP), CX;Ng;Ex;Dq;Ba;Aa;b6:;LEAQ	(CX)(R8*1), R9;Ha;Mz;Gv;Jc;Ajk;AjI;Jb;Hd;BbW;BcJ;Bf;Iy;Adr;Vy;In;Bi;Af;Du;Ag;Aa;As;Ex;Om;En;Cf;Adp;Ai;Ji;b7:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Ex;b8:;Cf;Ro;Om;CMPL	CX, $58;AbB;Bq;Mc;b9:;Lh;Arw;AbS;Agx;ba:;Uk;JCS	be;Ac0;JCC	bb;Df;Bq;Cg;bb:;Ama;Ayt;Aaj;AbC;Ai;Bq;Cg;bc:;Om;Amp;JEQ	bd;Ai;Bq;Cg;bd:;Ao;Bq;Mx;be:;Df;Bq;Cg;bf:;Fq;Ae;Ad;bg:;Ac;bh:;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Bd;Lr;bi:;Atj;Be;Az;Ajz;Zu;Ab;Al;Aj;Ak;Lr;Ot;Ba;Aa;bj:;Ex;Cw;Bu;Ads;De;Oi;bk:;Cb;Bg;Hy;Dy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Lr;Pk;Ex;bl:;Cv;JEQ	br;My;bm:;Lr;Bq;bn:;Be;Az;JGE	bo;Abj;Ab;Al;Aj;Ak;Lr;Kn;Ex;Ba;Aa;bo:;Dq;Di;At;Ew;Cs;Da;Co;JLS	df;Cz;Aq;Ia;Hs;Bf;Dp;JNE	de;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Om;En;Cf;Afa;Ai;Ae5;bp:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Ex;bq:;Cf;Aay;Lr;Bq;br:;Cw;CMPL	R8, $90;JGT	c9;ADDL	$-33, R8;Vv;CMPQ	R8, $30;JHI	b3;LEAQ ·Fn373_jt2651(SB), DX;JMP (DX)(R8*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6F4474E5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x90BB8B1A;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2064E50A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDF9B1AF5;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3A56BBD0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC5A9442F;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3A6241A8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC59DBE57;JMP ca;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79BC5492;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8643AB6D;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7F123C9A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x80EDC365;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E880C03;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA177F3FC;JMP bs;bs:;Dq;Di;At;Ew;Cs;Da;Co;JLS	d7;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d6;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Bd;Ajg;JEQ	bx;AeR;Ajs;JMP	c7;bt:;Dn;bu:;Be;Az;JGE	bv;Abj;Ab;Al;Aj;Ak;Kn;Ex;Ba;Aa;bv:;Dq;Di;At;Ew;Cs;Da;Co;JLS	cy;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cx;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Bu;Aju;Ye;JNE	bt;bw:;Dn;Bi;Oh;bx:;Be;Az;JGE	by;Abj;Ab;Al;Aj;Ak;Kn;Ex;Ba;Aa;by:;Dq;Di;At;Ew;Cs;Da;Co;JLS	d5;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d4;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Bd;Tc;bz:;Dn;c0:;Be;Az;JGE	c1;MOVQ	SI, 96(SP);Ab;Al;Aj;Ak;Aes;Ba;Aa;c1:;Ex;Cw;Ajg;Ag8;Dq;Di;At;Ew;Cs;Da;Co;JLS	d3;Cz;Aq;Ia;Hs;Bf;Dp;JNE	d2;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;AeR;Adx;Adm;c2:;Bu;Ag7;Ag0;c3:;Dq;Di;At;Ka;Cs;Da;Co;JLS	d1;Cz;Aq;Ia;Hs;Bf;Dp;AgT;Ey;c4:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	dd;Fo;Aq;Vz;Ju;Bf;Kt;JNE	dc;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Bf3;AlV;Anb;Lh;Aew;Mh;Hi;c5:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	db;Fo;Aq;Vz;Ju;Bf;Kt;JNE	da;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Ajh;AiT;Anb;Lh;Aew;Mh;Hi;c6:;Dq;Di;At;Jj;Ej;Fp;Fa;JLS	d9;Fo;Aq;Vz;Ju;Bf;Kt;JNE	d8;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;Aak;AiT;Anb;Lh;Aew;Mh;Hi;c7:;Lh;De;It;Mh;Hi;c8:;Lh;De;It;Mh;Hi;c9:;Lg;ADDL	$-91, R8;AmD;JGT	cb;Bep;Rn;ca:;Apm;BhD;Pg;Bu;Oe;Df;De;It;Mh;Hi;cb:;Ul;Ajx;Ajf;Oe;CMPL	R8, $5;JNE	cd;cc:;Lh;De;It;Mh;Hi;cd:;Vt;ADDL	$-123, R9;Afd;Apm;LEAL	8(DX), R8;Pg;Bu;Oe;Df;De;It;Mh;Hi;ce:;Jy;JNE	cf;Lh;De;It;Mh;Hi;cf:;CMPL	R8, $105;Rn;Dq;Di;At;Ew;Cs;Da;Co;JLS	cw;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cv;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Cw;Dz;BfZ;JNE	cj;Dq;Di;At;Ka;Cs;Da;Co;JLS	cu;Cz;Aq;Ia;Hs;Bf;Dp;JNE	ct;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Ex;Om;AgE;JLS	cg;AgF;Avh;Rs;AgZ;cg:;Lu;Bef;AlM;AqE;AbT;Bd0;Acr;Bec;AgC;Aqk;Bgu;Ayy;Amk;Al4;AcY;ch:;Bd;Bu;JEQ	ci;BiF;Aav;ci:;Lh;De;It;Mh;Hi;cj:;Bi;Dn;Cg;ck:;Dm;Dy;Ex;cl:;Ah5;Be;Az;JGE	cm;Abj;Ab;Al;Aj;Ak;Xi;Kn;Ex;Ba;Aa;cm:;BoD;ADDL	CX, R8;ADDQ	SI, R8;BiB;Anx;Abs;AjP;Dq;Di;At;Ew;Cs;Da;Co;JLS	cs;Cz;Aq;Ia;Hs;Bf;Dp;JNE	cr;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Hf;AdV;Adb;Aha;MOVQ	80(SP), DX;Ask;AgE;JLS	cn;AgF;SETCS	CL;AbV;JMP	co;cn:;Gz;Al3;Lu;Avs;Ai8;AlM;AeG;Pg;AlY;ORL	R8, R9;Bgw;Pg;Amk;Al4;AcY;Dy;co:;Cf;JEQ	cp;Bi;Dm;Cg;cp:;Lh;Kp;Mh;Ap0;De;Hi;cq:;Bi;Cg;cr:;Bt;Ae;Ad;cs:;Ac;ct:;Bt;Ae;Ad;cu:;Ac;cv:;Bt;Ae;Ad;cw:;Ac;cx:;Bt;Ae;Ad;cy:;Ac;cz:;Lr;Oh;d0:;Bt;Ae;Ad;d1:;Ac;d2:;Bt;Ae;Ad;d3:;Ac;d4:;Bt;Ae;Ad;d5:;Ac;d6:;Bt;Ae;Ad;d7:;Ac;d8:;Dr;Ae;Ad;d9:;Ac;da:;Dr;Ae;Ad;db:;Ac;dc:;Dr;Ae;Ad;dd:;Ac;de:;Bt;Ae;Ad;df:;Ac;dg:;Ae;Ad;dh:;Ac;di:;Dr;Ae;Ad;dj:;Ac;dk:;Io;Ae;Ad;dl:;Ac;Gn

TEXT ·Fn379(SB), $264-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As;AxX;MOVL	R8, 172(SP);BoJ;Acq;MOVQ	R9, 224(SP);MOVQ	$-4294967296, R10;Btw;AmN;MOVL	R10, 168(SP);AyV;Dc;Hx;LEAL	20(BX), R11;AmQ;Aka;MOVL	(SI)(R12*1), SI;Fw;a1:;LEAL	-8(R11), R8;Cm;Auj;Aa9;Tl;Zz;Dv;Bg;SUBL	SI, R11;At9;Cn;Al5;Vw;Am0;Lf;Ab;Ah;Am;Bh;Hm;Aa;Cp;Xq;Bhs;Dz;Anc;AaP;Anc;Fi;Ix;Yb;a2:;BbB;LEAL	(R11)(R11*1), DI;Yj;Bmg;Dv;Bg;Aw6;Bff;Arg;MOVL	$8, DX;CMOVLHI	SI, DX;MOVL	DX, 144(SP);LEAL	(DX)(DX*1), BX;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Pc;Uj;Tm;Ab5;Id;Hn;a3:;Ab5;Axn;LEAL	8(AX), R10;Ce;AcS;Agt;Bol;LEAL	16(AX), R9;a4:;Hr;LEAL	20(R10), R11;BaV;Ak0;AaP;AcA;LEAL	16(R10), R12;Blz;AfH;BlE;Az3;Bqi;Ce;MOVW	$114, (SI)(R9*1);LEAL	24(R10), R9;Bbt;MOVL	(R9)(SI*1), BX;Gm;Wp;LEAL	32(R10), R13;LEAL	28(R10), R15;Asm;MOVL	(SI)(R15*1), SI;Pa;a5:;LEAL	-8(BX), R8;Cm;MOVQ	(SI)(R8*1), SI;MOVLQSX	SI, CX;Qc;AlZ;LEAQ	-1(DI), R9;AuX;SUBL	R8, BX;Vv;Kq;Al5;Vw;LEAQ	(SI)(R8*1), CX;Au;Ab;Ah;Am;Bh;Hm;Aa;Cp;Xq;LEAL	32(SI), R8;Hf;Anc;BjK;Anc;Ea;Mr;Ix;a6:;Bbz;LEAL	(R13)(R13*1), R8;Yj;Ak6;Gp;AlB;Arh;CMOVLCS	R8, SI;Arg;Ani;Bfm;BkW;LEAL	(DI)(DI*1), BX;Ady;Au;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Rk;Aqa;Anh;BjD;Gs;Dj;a7:;BjD;LEAL	(DI)(DI*1), R8;LEAL	8(AX), R9;Cm;Avq;BdQ;MOVQ	R8, (SI)(R9*1);Aff;a8:;Nf;LEAL	32(R9), R10;MOVL	DI, (SI)(R10*1);AsF;MOVL	R8, (SI)(DI*1);LEAL	28(R9), R11;AkC;AtD;AsD;LEAL	(R8)(R13*2), R8;Cm;MOVW	$-1, (SI)(R8*1);Apn;Bu;Rb;Qo;Af0;BdJ;Au;MOVQ	224(SP), DX;MOVW	R15, (SI)(DX*1);LEAL	2(R13), DX;BdF;LEAL	2(R9), R15;BtW;LEAL	4(R13), DX;BdF;LEAL	4(R9), R15;BtW;LEAL	6(R13), DX;BdF;ADDL	$6, R9;MOVW	DX, (SI)(R9*1);LEAL	8(R13), DX;BdF;Aca;MOVW	DX, (SI)(R9*1);CMPL	R8, $11;JCS	aa;Atv;AoV;De;Zh;Ako;Dy;AaP;Gd;a9:;Au;aa:;Li;Bn;ab:;Qw;Aa;Zk;Ako;Acy;AaP;ac:;AoX;Ad2;Be;Az;JGE	ad;Au2;Ab;Al;Aj;Ak;Aci;AiD;AsF;AaP;Zh;Ab8;Nq;AaK;Qo;Ako;Ba;ad:;MOVL	(SI)(R9*1), AX;LEAL	1(AX), CX;Azg;AdO;CMPL	R15, CX;JCC	an;BkO;BeK;Awt;CMOVLCS	R15, CX;CMPL	CX, $8;BiO;CMOVLHI	CX, R15;MOVL	R15, 124(SP);LEAL	(R15)(R15*1), CX;Ah6;Bu;Uo;Cf;Re;Apc;LEAL	-8(R8), R12;Eh;Bb3;MOVQ	R12, 184(SP);MOVLQSX	R12, AX;Gb;Kd;SHLL	CX, DI;BkU;MOVLQSX	DI, AX;MOVQ	AX, 216(SP);Ho;BbH;ADDQ	AX, CX;Arw;SHRQ	$5, R12;MOVQ	R12, 208(SP);At7;ADDQ	AX, R12;MOVQ	R12, 200(SP);ADDL	$4, R12;SUBL	DI, R8;MOVL	R8, 108(SP);AwE;BiE;CMOVLCS	R13, DX;AwF;CMOVLHI	DX, DI;Ahx;CMPL	DX, R12;CMOVLCS	R12, DX;CMPL	DX, $32768;Adh;ADDL	$65539, DX;SHRL	$16, DX;Ajm;AvB;Bd5;Sv;Eg;ArG;ArM;Cr;Ahf;Ahg;AqO;Ai3;AiQ;AiZ;AiP;Eg;AcJ;Df;AdF;Al2;BSRQ	DI, DX;Ai3;AiQ;AiZ;AiP;Df;Ge;Agw;CMPL	DX, R13;Rc;Jp;ae:;Sv;Cr;Ahf;Ahg;Ai9;AcV;AeB;Ck;Yn;Ajm;AcU;Zx;Cr;AcJ;Cj;AdF;Al2;Eg;ArG;ArM;AqO;Ai3;AiQ;AiZ;AiP;Df;Ge;Agw;AwR;Pw;af:;Alb;ADDQ	AX, DX;Us;ag:;AcJ;ah:;Cb;Aa;Bg;Qu;Bna;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Ws;Aqa;Anh;Bl;Lk;ai:;Xs;Auw;Ie;Bdi;Aek;Ho;Jf;Aai;Bp;Pu;Bdt;AtS;Fi;Ah0;AbE;aj:;Py;Aa;Jv;Fj;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Lk;ak:;Bak;Cb;Aa;Bg;Bp8;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Te;Uj;Tm;Gs;Kx;al:;Adz;Qm;Ce;AcS;Agt;AlJ;Aff;am:;Asz;AnN;Bab;Mc;an:;Bav;Bp2;LEAL	10(R15), R15;Et;BdJ;LEAL	(R8)(AX*2), R8;Cm;MOVW	R15, (SI)(R8*1);Bg6;BrZ;MOVL	(SI)(DI*1), AX;CMPL	R15, R8;JCC	ax;BeK;AwY;Dy;CMOVLCS	R15, R8;CMPL	R8, $8;BiO;CMOVLHI	R8, R15;MOVL	R15, 116(SP);LEAL	(R15)(R15*1), R8;Aeb;Bb;Add;Bu;Oy;MOVL	AX, 80(SP);LEAL	-8(AX), R12;Eh;Bb3;MOVQ	R12, 176(SP);BbL;Hj;Aqr;Aph;At8;MOVQ	CX, 216(SP);Alb;AvS;Bn5;LEAL	4(DX), R13;SHRQ	$5, R12;MOVQ	R12, 208(SP);At7;ADDQ	CX, R12;MOVQ	R12, 192(SP);ADDL	$4, R12;SUBL	R9, AX;Bai;AwR;BiD;CMOVLCS	DX, R13;AmB;CMOVLHI	R13, R9;MOVL	96(SP), R13;Aje;CMOVLCS	R12, R13;BfQ;AgV;LEAL	65539(R13), R12;Bd8;AgM;AqC;AiX;Ra;Eh;Ax6;Ayb;Ce;Px;Qa;Be5;BeL;NEGQ	R12;Avv;NEGL	R12;Eh;Ya;Nx;Ge;Agw;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;CMPL	R9, DX;Yq;Gt;ao:;Ra;Ce;Px;Qa;Wf;Sn;Qv;Bp;Aap;LEAL	-1(R13), R12;Sm;Oa;Ce;Ya;Gf;Ge;Agw;AfY;Px;Qa;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;CMPL	DX, R9;Th;ap:;MOVLQSX	AX, DX;ADDQ	R13, DX;Jq;aq:;Cb;Aa;Bg;Bcm;Alj;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Ok;Aqa;Anh;Bl;Ig;ar:;Xs;Auw;Ie;Bdi;Aek;Xk;Jf;Aai;Bp;Adf;MOVQ	SI, 240(SP);MOVL	R9, 104(SP);Fi;Nt;Rj;as:;Py;Ay;BcU;Nv;Au;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Ig;at:;AkV;MOVL	CX, 148(SP);Cb;Aa;Bg;Bp8;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;AbH;BtQ;Brc;Agx;Ri;au:;LEAL	8(AX), BX;Tx;Cm;Avq;BdQ;MOVQ	R8, (SI)(BX*1);AxH;av:;Aon;AzA;aw:;Aca;AhA;Ad3;AsH;Br7;Aci;Zh;Ab8;Nq;Qo;Gz;Atd;Atf;Dm;AsF;ax:;Ak0;Bp2;LEAL	12(R15), R15;Et;BdJ;LEAL	(AX)(R12*2), R12;Eh;MOVW	R15, (SI)(R12*1);LEAL	14(DX), R12;Aef;Ac7;JHI	ab;Aa;If;ay:;AhH;Bjx;LEAL	1(CX), R9;Pq;Nv;Hz;Gf;Sz;az:;Gy;Gl;Au;Azo;Alk;MOVQ	176(SP), DI;Ab;Ah;Am;Bh;Hm;Aa;As;Bd;AsF;Tx;Ab8;Nq;MOVL	116(SP), R15;Ael;b0:;LEAL	-8(DX), R9;Ce;MOVQ	176(SP), R12;Be2;Cm;Avq;ORQ	R8, R12;MOVQ	R12, (SI)(R9*1);AkM;Ay;Ig;b1:;Be;Az;JGE	b2;Aid;Au;Ab;Al;Aj;Ak;Ay;Bng;ApE;AnH;Xk;Aom;Nt;Ba;b2:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	b1;Ky;b3:;Ako;Ab3;MOVL	R9, (SI)(R15*1);MOVL	168(SP), R15;MOVL	R8, (SI)(R15*1);Aci;Zh;Ab8;Nq;Qo;Xo;Qn;Dm;AsF;Fc;b4:;Zh;AnC;Nq;MOVL	(SI)(R11*1), CX;LEAL	1(R10), R12;AaZ;Vl;Pq;Acv;Mc;b5:;Gy;Gl;Au;Bjz;ApB;Auq;Ab;Ah;Am;Bh;Hm;Aa;As;Bd;Zh;Ho;Nq;MOVL	124(SP), R15;Ael;b6:;LEAL	-8(DX), DI;Cr;Wb;ANDL	$31, R8;Dt;Aqt;ORQ	R10, R8;MOVQ	R8, (SI)(DI*1);AkM;Ay;Lk;b7:;Be;Az;JGE	b8;Ad6;Au;Ab;Al;Aj;Ak;Ay;ApF;ApE;Uz;Ho;Sb;Ah0;Ba;b8:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	b7;Wm

TEXT ·Fn387(SB), $120-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Hg;Gz;Uw;LEAL	-65536(R9), R10;CMPL	R10, $1048576;Abv;LEAL	-65280(R9), R10;CMPL	R10, $254;Abv;LEAL	-57344(R9), R10;CMPL	R10, $7935;Abv;LEAL	-160(R9), R10;CMPL	R10, $55136;Abv;CMPL	R9, $133;Lj;LEAL	-33(R9), R10;CMPL	R10, $93;JHI	a5;a1:;Bdj;LEAL	42(BX), R10;Aib;MOVWLZX	(R10)(DI*1), R11;Dc;La;Pf;Bg;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn405(SB);Bo;Ay;Cd;Ug;Bb;Pc;AiI;Aj7;Ql;MOVWLZX	(R10)(SI*1), R11;Au;Ao;An;AlD;Kq;MOVQ	R12, SI;a2:;LEAL	44(BX), R12;BsB;AmM;MOVW	R9, (DI)(R10*1);AbO;Qx;Cy;Bj;Bs;Bz;Fb;AjF;By;Ct;Bmx;Er;Iv;Ks;Wu;Aii;Ak1;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hf;Ed;AxS;Anu;BhB;Bsf;Aw;AmN;Jn;At;Gp;Ez;Ep;Es;AjE;Eo;Aq;MOVQ	(SI)(DI*1), R12;Km;Hl;Su;Ol;Apg;Aie;MOVL	R10, 64(SP);Bx;Af;Bm;Ag;Aa;Db;Bd;Kn;Anw;Jh;a3:;Aa8;Bhk;MOVL	(BX)(SI*1), R8;Ps;Lb;Bl;Pa;a4:;AeW;MOVL	R8, (SI)(BX*1);LEAL	36(CX), BX;BtY;Gz;MOVW	BX, (SI)(R8*1);LEAL	28(CX), BX;DECL	(SI)(BX*1);MOVL	$110, AX;Iq;a5:;Ea;Bl;Kq;a6:;AlB;Sh;Bn;a7:;Aw;Avz;MOVW	AX, (SI)(BX*1);LEAL	38(CX), BX;BtY;Ama;MOVW	BX, (SI)(CX*1);Cl;Pa;a8:;Dn;Lv;Cq;Kn;a9:;Be;Az;AgU;MOVQ	CX, 96(SP);AkJ;Ab;Al;Aj;Ak;MOVQ	96(SP), CX;Kn;Lq;Ba;Aa;aa:;LEAL	-65536(DI), R8;CMPL	R8, $1048576;Ajp;LEAL	-65280(DI), R8;CMPL	R8, $254;Ajp;LEAL	-57344(DI), R8;CMPL	R8, $7935;Ajp;LEAL	-160(DI), R8;CMPL	R8, $55136;Ajp;CMPL	DI, $133;Ym;LEAL	-33(DI), R8;CMPL	R8, $93;JHI	aj;Gd;ab:;Ma;Lv;Cq;Kn;ac:;Be;Az;JGE	ad;MOVL	DI, 56(SP);ApY;Ab;Al;Aj;Ak;Apx;Kn;Az4;Ba;Aa;ad:;Op;MOVL	DI, (CX)(R8*1);AaW;BtZ;Mb;MOVW	R9, (CX)(DI*1);Jk;Bqn;Apr;Me;Qt;Qr;AmJ;JLS	au;Qq;Aqs;BmA;BnH;Bf;Mt;Nm;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Xz;Il;LEAL	-65536(R8), R9;Ov;CMPL	R9, $1048576;JCC	ae;Ma;Lv;Cq;Kn;Gd;ae:;LEAL	-65280(R8), R9;CMPL	R9, $254;JCC	af;Ma;Lv;Cq;Kn;Gd;af:;LEAL	-57344(R8), R9;CMPL	R9, $7935;JCC	ag;Ma;Lv;Cq;Kn;Gd;ag:;LEAL	-160(R8), R9;CMPL	R9, $55136;JCC	ah;Ma;Lv;Cq;Kn;Gd;ah:;CMPL	R8, $133;Ws;Ma;Lv;Cq;Kn;Gd;ai:;LEAL	-33(R8), R9;CMPL	R9, $94;AgP;AfN;Aj7;Kg;MOVL	R9, (SI)(R11*1);AdW;Fk;At;AgN;Gv;Jc;Gc;JLS	as;Jb;Aq;MOVQ	(SI)(R10*1), R12;Agl;Fh;Mt;Ok;Bx;Aw;Af;Bm;Ag;Aa;Db;Bd;Kn;Anw;aj:;CMPL	DI, $32;Yp;Amq;Yp;Mw;ak:;Dn;Lv;Cq;Kn;al:;Be;Az;JGE	am;MOVL	DI, 52(SP);ApY;Ab;Al;Aj;Ak;Apx;Kn;Acg;Ba;Aa;am:;Op;MOVL	DI, (CX)(R8*1);AaW;BtZ;Mb;MOVW	R9, (CX)(DI*1);Jk;Bqn;Apr;Me;Qt;Qr;AmJ;AgW;Qq;Aqs;BmA;BnH;Bf;Mt;Tg;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Xz;Il;Dz;AeS;Tf;Dn;Lv;Cq;Kn;Rg;an:;CMPL	R8, $32;Uo;Dj;ao:;Tu;MOVWLZX	(CX)(R8*1), R8;Nf;Im;MOVW	R8, (CX)(R10*1);Ea;Mo;MOVL	$24, AX;Pq;Gf;Iq;ap:;Gk;Ae;Ad;aq:;Ac;ar:;Gk;Ae;Ad;as:;Ac;at:;Gk;Ae;Ad;au:;Ac;av:;Gk;Ax;Ae;Ad;aw:;Ac;ax:;Fq;Ax;Ae;Ad;ay:;Ac;Gn

TEXT ·Fn392(SB), $88-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Hg;Gz;Uw;Ary;MOVL	R9, (DI)(R10*1);LEAL	42(BX), R9;MOVWLZX	(R9)(DI*1), R11;Jg;MOVW	R11, (DI)(R9*1);Yz;BeP;Cy;Bj;Bs;Bz;Fb;JLS	b3;By;Ct;BsM;Er;Iv;Su;Ag1;MOVQ	R8, 64(SP);AkP;Ape;AkQ;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $84;Pc;Ih;MOVL	$84, (SI)(R8*1);Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;JLS	b1;Qq;Aq;AcE;Abe;Bf;Mt;Ado;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $65;Kc;Ih;Brd;Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;JLS	az;Qq;Aq;AcE;Abe;Bf;Mt;Yw;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $71;Kc;Ih;MOVL	$71, (SI)(R8*1);Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;JLS	ax;Qq;Aq;AcE;Abe;Bf;Mt;Ti;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;LEAL	-9(R8), R9;Bd;CMPL	R9, $23;JHI	a1;At8;Hj;Aqr;TESTL	$8388627, R9;La;a1:;Bu;Kc;a2:;Ir;Arx;Aht;Bhy;Apa;Os;AmO;Fk;At;Ew;Cs;Da;Co;JLS	av;Cz;Aq;Sj;Ny;Fh;Dp;AbH;Bx;Fj;Af;Bm;Ag;Bc;Bv;Fu;AjZ;Pa;a3:;CMPL	R8, $89;Kc;Ih;MOVL	$89, (SI)(R8*1);Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;JLS	at;Qq;Aq;AcE;Abe;Bf;Mt;Wt;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $65;Kc;Ih;Brd;Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;JLS	ar;Qq;Aq;AcE;Abe;Bf;Mt;Th;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $77;Kc;Ih;MOVL	$77, (SI)(R8*1);Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;Ae2;Qq;Aq;AcE;Abe;Bf;Mt;Uv;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Bd;CMPL	R8, $76;Kc;Ih;MOVL	$76, (SI)(R8*1);Vg;AlU;Ik;AlS;Mg;Jn;At;Me;Qt;Qr;Ks;Adi;Qq;Aq;AcE;Abe;Bf;Mt;Pe;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;LEAL	-9(R8), R9;Bd;CMPL	R9, $23;JHI	a4;At8;Hj;Aqr;TESTL	$8388627, R9;Wp;a4:;Bu;Kc;a5:;Ir;Arx;Aht;Bhy;Apa;Os;AmO;Fk;At;Ew;Cs;Da;Co;JLS	a9;Cz;Aq;Sj;Ny;Fh;Dp;Ll;Bx;Fj;Af;Bm;Ag;Bc;Bv;Fu;Cl;a6:;Lw;Qw;MOVW	AX, (SI)(DX*1);Ud;LEAL	36(DX), BX;Anv;Eg;AoE;Cl;a7:;Ago;Sh;Bn;a8:;Bt;Ae;Ad;a9:;Ac;aa:;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Hc;Il;ab:;Be;Az;JGE	ac;MOVL	R8, 48(SP);Aey;Ab;Al;Aj;Ak;Aep;Hc;As2;Ba;Aa;ac:;Vg;MOVWLZX	(SI)(R9*1), R10;LEAL	-65536(R8), R11;MOVWQSX	R10, R12;CMPL	R11, $1048576;JCS	ad;LEAL	-65280(R8), R11;CMPL	R11, $254;JCS	ad;LEAL	-57344(R8), R11;CMPL	R11, $7935;JCS	ad;LEAL	-160(R8), R11;CMPL	R11, $55136;JCS	ad;CMPL	R8, $133;Aby;LEAL	-33(R8), R11;CMPL	R11, $93;AjA;ad:;Pi;Bbk;Bg6;MOVW	R8, (SI)(R9*1);Vf;Di;At;Me;Qt;Qr;Ks;AjD;Qq;Aq;AcE;Abe;Bf;Mt;Mu;Og;ae:;Aq4;JGE	af;Gb;Bl;Pq;Iq;af:;LEAL	-9(R8), DI;CMPL	DI, $23;JHI	ag;Aa9;Kd;SHLL	CX, DI;TESTL	$8388627, DI;Pw;ag:;Bu;Rd;Gb;Bl;Pq;Iq;ah:;Ir;LEAL	38(DI), R8;BdC;Arx;MOVWLZX	(SI)(R8*1), R8;Bhy;MOVW	R8, (SI)(R9*1);Os;AmO;Fk;At;Ew;Cs;Da;Co;AjB;Cz;Aq;Sj;Ny;Fh;Dp;Ws;Bx;Fj;Af;Bm;Ag;Bc;Bv;Fu;MOVL	$6, AX;Pa;ai:;Bt;Ae;Ad;aj:;Ac;ak:;Gk;Ae;Ad;al:;Ac;am:;Gk;Ae;Ad;an:;Ac;ao:;Gk;Ae;Ad;ap:;Ac;aq:;Gk;Ae;Ad;ar:;Ac;as:;Gk;Ae;Ad;at:;Ac;au:;Bt;Ae;Ad;av:;Ac;aw:;Gk;Ae;Ad;ax:;Ac;ay:;Gk;Ae;Ad;az:;Ac;b0:;Gk;Ae;Ad;b1:;Ac;b2:;Gk;Ax;Ae;Ad;b3:;Ac;Gn

TEXT ·Fn396(SB), $96-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Lu;MOVQ	R9, 72(SP);Asi;CMPL	R10, $91;JLE	a3;LEAL	-92(R10), R11;CMPL	R11, $28;JHI	ag;MOVLQSX	R11, R12;Ml;AuS;AdF;SHLL	CX, R13;TESTL	$88344169, R13;La;CMPL	R11, $25;Hx;Ary;MOVL	$117, (R8)(R10*1);BhG;BoS;Ku;Aqc;LEAL	8(DX), R12;We;Cc;Bj;Bs;Bz;Ec;JLS	b5;By;Ca;Ale;Aeq;Aez;Ada;Ro;AfW;Ad6;AkV;Ft;Sd;Ai;Bw;Af;Du;Ag;Aa;As;Bd;Ai;Ky;a1:;CMPL	R11, $28;Lm;Ary;MOVL	$120, (R8)(R10*1);BhG;BoS;Ku;Aqc;LEAL	8(DX), R12;We;Cc;Bj;Bs;Bz;Ec;JLS	ax;By;Ca;Ale;Aeq;Aez;Ada;Ti;AfW;Ad6;AkV;Ft;Sd;Ai;Bw;Af;Du;Ag;Aa;As;Bd;Bi;Ur;a2:;Df;Tz;If;a3:;CMPL	R10, $75;JLE	a6;Tz;ADDL	$-76, R10;Ac3;JLE	a4;BfC;Mu;Ac4;Lm;Ary;MOVL	$85, (R8)(R10*1);BhG;BoS;Ku;Aqc;ArC;We;Cc;Bj;Bs;Bz;Ec;Ae2;By;Ca;Ale;Ju;Iv;Aam;Uv;AfW;Ad6;AkV;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Bd;Ai;Kw;a4:;AkU;ADDL	$-76, R11;Wp;AcB;If;a5:;Ac3;Lm;AcB;If;a6:;Ua;Ai0;Yl;Ow;Yn;Ac3;Ll;a7:;AcB;If;a8:;LEAL	-47(R9), R10;Ac3;JCC	a9;AcB;If;a9:;Aal;Lm;AcB;aa:;LEAL	44(BX), R9;Bsj;LEAL	42(BX), R9;BdN;Ik;MOVW	R10, (R8)(R9*1);AbO;Ie;Cc;Bj;Bs;Bz;Ec;JLS	af;By;Ca;Vz;Ju;Iv;Co;Wr;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hf;ab:;Ed;AxS;Ay9;BhA;Bl5;Aw;AjT;Fk;At;Gp;Ez;Ep;Es;JLS	ad;Eo;Aq;Ait;Km;Hl;Co;Rl;AfW;Bx;Af;Bm;Ag;Bc;Bv;Fu;Os;AqA;Qp;MOVW	R9, (SI)(R8*1);Tu;Aht;Nf;Ce;Apa;Ago;Cl;Cx;Bn;ac:;Dr;Ax;Ae;Ad;ad:;Ac;ae:;Dr;Ax;Ae;Ad;af:;Ac;ag:;Bs;Bl;Cx;Bn;ah:;LEAL	1(SI), CX;Dn;Mq;ai:;Ah5;Be;Az;JGE	aj;Ap5;Ab;Al;Aj;Ak;Xi;BcP;Ba;Aa;aj:;AuG;Cw;Ahb;Aji;JCS	ak;Bg1;Are;JCS	ak;BgW;Aw1;JHI	al;ak:;Qk;Apa;Na;Bo0;Ik;BdC;Pi;Jn;At;Me;Qt;Qr;Ks;Adi;Qq;Aq;AcE;Abe;Bf;Mt;Pe;Ar;Aw;Ai;Af;Ap;Ag;MOVL	56(SP), SI;MOVWLZX	SI, DI;Aa;Ja;Dz;CMPL	DI, $7;Ajq;Mq;Ap2;Rf;al:;Ev;Of;am:;Gk;Ae;Ad;an:;Ac;ao:;Gg;Ax;Ae;Ad;ap:;Ac;aq:;Dm;Ai;ar:;BkM;Be;Az;JGE	as;Ap5;Ab;Al;Aj;Ak;As1;BcP;Ba;Aa;as:;AuG;Cw;Ahb;Aji;JCS	at;Bg1;Are;JCS	at;BgW;Aw1;JHI	al;at:;Qk;Apa;Na;Bo0;Ik;BdC;Pi;Jn;At;Me;Qt;Qr;Ks;JLS	av;Qq;Aq;AcE;Abe;Bf;Mt;AbH;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hf;As2;Bu;Th;Rf;au:;Gk;Ae;Ad;av:;Ac;aw:;Gg;Bq;Ae;Ad;ax:;Ac;ay:;LEAL	1(SI), CX;Dn;Mq;az:;MOVL	CX, 52(SP);Be;Az;JGE	b0;Ap5;Ab;Al;Aj;Ak;MOVL	52(SP), CX;BcP;Ba;Aa;b0:;AuG;Cw;Ahb;Aji;JCS	b1;Bg1;Are;JCS	b1;BgW;Aw1;JHI	al;b1:;Qk;Apa;Na;Bo0;Ik;BdC;Pi;Jn;At;Me;Qt;Qr;Ks;JLS	b3;Qq;Aq;AcE;Abe;Bf;Mt;Ag1;Ar;Aw;Ai;Af;Ap;Ag;AkA;MOVWLZX	SI, DI;Aa;Ja;Dz;Aww;JCS	ay;Mq;Ap2;Rf;b2:;Gk;Ae;Ad;b3:;Ac;b4:;Gg;Bq;Ae;Ad;b5:;Ac;Gn

TEXT ·Fn397(SB), $264-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Lu;Asi;AwH;Lj;CMPL	R10, $62;Uu;a1:;LEAL	44(BX), R11;MOVL	R10, (R8)(R11*1);LEAL	42(BX), R10;MOVWLZX	(R10)(R8*1), R12;Ku;MOVW	R12, (R8)(R10*1);ArC;We;Cc;Bj;Bs;Bz;Ec;JLS	c8;By;Ca;Aiu;Ib;Iv;Aam;AjN;MOVQ	R9, 216(SP);Blp;MOVL	R10, 168(SP);MOVL	R12, 164(SP);Ar;Br;Ai;Af;Ap;Ag;Aa;As;Ir;Art;Bbn;LEAL	28(DI), R9;Bbt;Anu;AvJ;ADDL	(SI)(R8*1), R10;ADDL	$-2, R10;Dt;Auv;Azf;LEAL	-49(R12), R13;MOVQ	168(AX), R15;MOVWLZX	(R10)(SI*1), R10;MOVL	R10, 152(SP);Ara;JLS	a4;Vn;ADDL	$-43, R12;Yk;Aq4;Pc;a2:;AfB;BlE;AaO;MOVWLZX	(SI)(R13*1), CX;Yi;MOVW	CX, (SI)(R13*1);AzD;Di;At;Ark;Aev;Aeo;Ox;JLS	c6;Aen;Aq;BsX;ApU;Bf;Yf;JNE	c5;Ft;Aw;Ai;Bw;Af;Du;Ag;Aa;As;Auu;Cw;LEAL	-49(R8), R9;Ov;Ac8;JLS	a6;Ir;AnZ;Auv;Aec;BiC;MOVQ	R10, R15;Akn;AnU;Dj;a3:;BiC;Dj;a4:;An4;Bsq;AhK;MOVWLZX	(SI)(R12*1), DX;Wk;MOVW	DX, (SI)(R12*1);AsI;Fk;At;Ark;Aev;Aeo;Ox;JLS	c4;Aen;Aq;BmG;ApU;Bdv;Ari;JNE	c3;BlH;Ft;Aw;Ai;Bw;Af;Du;Ag;Aa;As;Auu;Cw;Dz;Af4;ADDL	$-43, R8;Aao;AmD;Rk;a5:;Ad4;Bdn;Xh;a6:;An3;Ak0;AaP;MOVWLZX	(SI)(R8*1), R12;Ku;MOVW	R12, (SI)(R8*1);MOVL	164(SP), R12;AeJ;At;AgN;Gv;Jc;Gc;JLS	c2;Jb;Aq;MOVQ	(R10)(SI*1), R13;Uh;Bf;Od;JNE	c1;Ak2;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Dz;Auu;Cw;Ir;AnU;Auv;Aec;Pj;MOVQ	R9, R15;Akn;AnZ;Dj;a7:;Ir;Akn;Auv;Vm;AsC;MOVQ	R9, R15;AnZ;AnU;a8:;LEAL	-9(R13), R12;CMPL	R12, $23;JHI	a9;At7;Ml;AuS;Fj;Qc;AlZ;TESTL	$8388627, R8;Rl;Df;AoG;a9:;Fr;Wl;MOVQ	R15, SI;aa:;Bs;Bl;Cx;Bn;ab:;Ml;Fj;ac:;Arx;Azh;LEAL	36(DI), R13;MOVL	R12, (SI)(R13*1);At3;LEAL	12(R12), CX;AeI;At;Ark;Aev;Aeo;Ox;JLS	c0;Aen;Aq;MOVQ	(R15)(SI*1), CX;ApU;MOVQ	Ty2(SB), R15;CMPQ	CX, R15;Adx;AtP;BlI;Bk8;Pm;Acv;Bw;Af;Bm;Ag;Np;MOVWLZX	CX, SI;Aa;Hg;Bd;CMPL	SI, $65535;AbB;MOVL	152(SP), DX;ADDL	CX, DX;ad:;An0;Il;Arr;Hr;LEAL	32(R10), R11;AyW;BjM;Brl;Aq9;JCC	an;Blp;BaB;ADDL	R12, R12;AmG;Gf;CMOVLCS	R12, R9;Ac8;BiM;Awk;BaY;Axk;Ak1;Ds;Re;Bp;Yo;MOVL	R15, 68(SP);LEAL	-8(R15), R8;Cm;Bmw;AuV;MOVLQSX	R8, CX;Xc;SHLL	CX, R10;Aia;BbH;BcV;MOVLQSX	R9, DX;AvS;LEAL	4(DX), R13;Abm;Bok;Vv;AeH;AlI;AqA;Bpj;Ao8;AwR;MOVL	$-1, R11;Awh;BfT;CMOVLHI	R13, R10;AfO;AwS;CMOVLCS	R8, R13;BfQ;Adh;LEAL	65539(R13), R8;Avr;AeW;Bey;Bd6;Wj;Cm;AbP;AbR;Dt;AmZ;Am2;AeK;Aab;Zy;Yd;Sl;Cm;Ya;Dy;Ph;Aqu;BSRQ	R10, R8;Aab;Zy;Yd;Sl;Dy;Qc;AiV;AmE;Rd;Hw;ae:;LEAL	-1(R10), R8;Cm;AbP;AbR;AeK;Aab;Zy;Bu;Rc;LEAL	-1(R13), R10;Yd;Sl;Cm;Ya;Dy;Ph;Aqu;Ad4;AbP;AbR;AeK;Aab;Zy;Yd;Sl;Dy;Qc;AiV;AgI;Rd;af:;Gy;Bs;Gj;Bna;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Yn;Xs;Aek;Ie;Bdh;Bcn;Mj;Jf;Aai;Bp;Pu;Au1;Ail;Fi;AfK;Us;ag:;Aqa;Anh;Bl;Mc;ah:;MOVLQSX	R15, DX;LEAQ	(DX)(R13*1), R8;Lk;ai:;Py;Jv;Uc;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Mc;aj:;AtO;MOVL	CX, 152(SP);Cb;Bg;BpX;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Td;Uj;Tm;Gs;Rg;ak:;Adz;Jk;Ce;AcS;Agt;AlJ;Aff;al:;Azt;MOVL	152(SP), CX;am:;Ab8;Asx;Atz;MOVL	160(SP), R10;Bbk;Rz;Hr;Lu;Acz;AaZ;Dm;Aa;Kq;An0;an:;MOVL	R9, (DI)(SI*1);LEAL	(R15)(R8*2), SI;Eq;MOVW	DX, (DI)(SI*1);LEAL	12(R10), DX;LEAL	16(R10), SI;Cw;Arr;LEAL	20(R10), R11;AyW;Bi1;Aq9;JCC	ax;MOVL	DX, 172(SP);MOVL	SI, 168(SP);BaV;ADDL	R12, R12;AmG;Ain;CMOVLCS	R12, R9;Ac8;BiM;Awk;MOVL	R12, 108(SP);Axk;Apg;Fr;Add;Bp;Oy;Acx;LEAL	-8(R13), R8;Cm;Bmw;MOVQ	R8, 176(SP);MOVLQSX	R8, CX;No;SHLL	CX, R15;BbM;BcV;MOVLQSX	R9, R10;BeM;LEAL	4(R10), DX;Abm;Bok;Vv;AeH;AlI;AqA;Bpm;AtH;CMPL	DX, R10;MOVL	$-1, R11;CMOVLCS	R11, DX;Aq0;Bbh;CMOVLHI	DX, R15;AgI;CMOVLCS	R8, R11;CMPL	R11, $32768;AgV;LEAL	65539(R11), DX;SHRL	$16, DX;Ajm;LEAL	65539(R15), R8;Avr;AeW;Eg;ArG;ArM;Cm;AbP;AbR;AqO;Ai3;AiQ;AiZ;AiP;Eg;Agn;Df;No;Aaa;BSRQ	R8, DX;Ai3;AiQ;AiZ;AiP;Df;Ge;Agw;Aq0;Up;Kb;ao:;LEAL	-1(R15), DX;Eg;ArG;ArM;AqO;Ai3;AiQ;Cv;Yq;LEAL	-1(R11), R8;AiZ;AiP;Eg;Agn;Df;No;Aaa;Bbp;ArG;ArM;AqO;Ai3;AiQ;AiZ;AiP;Df;Ge;Agw;BfW;Up;ap:;Cb;Bg;Ma;Alj;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Aap;Xs;Aek;Ie;Bdh;Bcn;Xj;Jf;Aai;Bp;Yr;Bdt;Aph;Fi;AhS;Rj;aq:;AlR;Aj0;Bl;Ig;ar:;MOVLQSX	R13, CX;LEAQ	(CX)(R11*1), R8;Ky;as:;Py;Jv;Aik;Ab;Ah;Sr;Bc;Bv;Ff;Pr;Bl;Ig;at:;Bbl;MOVL	R15, 152(SP);Cb;Bg;BpX;Ady;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;AbH;AlR;Aj0;Ai;Ri;au:;AxV;AfL;Fz;SHLQ	$5, BX;ORQ	$4, BX;MOVQ	BX, (SI)(CX*1);AxI;av:;MOVL	112(SP), AX;MOVL	152(SP), BX;aw:;AfA;Akg;Atz;Ab8;BkF;Hr;Aa0;AaZ;Acq;Dm;Au;Kq;BjP;ax:;LEAL	(R13)(R8*2), CX;Dx;MOVW	$115, (DI)(CX*1);MOVL	R9, (DI)(SI*1);Ao;Gw;Apm;MOVW	DX, (DI)(CX*1);AnS;MOVL	(DI)(CX*1), CX;Aa4;MOVL	CX, (DI)(DX*1);Li;Cl;Cx;Bn;ay:;AaP;Qf;Ahd;Hp;Zl;Pq;Kj;Sz;az:;Aro;Dx;Bm8;Av1;Ce;AcS;ORQ	R9, R10;MOVQ	R10, (DI)(CX*1);Ea;Cn;Aa7;Ig;b0:;Gy;Gl;Au;Ass;Alk;MOVQ	176(SP), DI;Ab;Ah;Am;Bh;Hm;Aa;Hg;Bd;BjP;Sc;Ab0;Aut;Ky;b1:;Be;Az;JGE	b2;Aic;Au;Ab;Al;Aj;Ak;Ay;ApF;Aut;Bkt;Xj;Akx;AhS;Ba;b2:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	b1;Jq;b3:;AnZ;Azi;Axx;AaZ;Hz;Pq;Hq;Kx;b4:;BgY;Dt;MOVQ	184(SP), R11;AgC;Ce;AcS;ORQ	R9, R11;MOVQ	R11, (DI)(R10*1);Ea;Cn;Aa7;Mc;b5:;Gy;Gl;Au;Ze;Alk;Auq;Ab;Ah;Am;Bh;Hm;Aa;Hg;Bd;An0;Jk;AaH;Aut;Lk;b6:;Be;Az;JGE	b7;AkQ;Au;Ab;Al;Aj;Ak;Ay;Aem;Aut;Jr;Mj;Akz;AfK;Ba;b7:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	b6;Wm;b8:;Ar;Aw;Ai;Af;Ap;Ag;Aa;Hg;Bd;b9:;Be;Az;JGE	ba;BcY;Ab;Al;Aj;Ak;MOVQ	240(SP), DI;Ba;Aa;ba:;Xx;Il;Lg;Yd;AgS;LEAL	-33(R9), R10;Ow;AjH;Ul;JEQ	bt;Aal;Aaw;bb:;An4;MOVL	R9, (DI)(R8*1);AzE;BoQ;Ik;BoN;AfA;Kr;Cy;Me;Qt;Qr;CMPQ	R11, DI;JLS	bc;Qq;Ct;BsO;Bte;Bf;Mt;Ae0;Gk;Ae;Ad;bc:;Ac;bd:;Vt;ADDL	$-10, R9;Aar;AeT;Adr;be:;Akl;BoQ;Ik;BoN;Ai;Wo;bf:;Akl;Bi;bg:;AnU;Fi;AhK;Oh;bh:;Ad8;Acr;Ai;bi:;AkP;Aif;Aeb;Be;Az;Ajz;MOVQ	DI, 232(SP);Ath;Ab;Al;Aj;Ak;AaI;Xx;Abd;Tx;Akl;Pi;Mk;AhK;Ba;Aa;bj:;Cf;JEQ	bp;Il;Vq;Aqz;JEQ	bk;LEAL	-11(R11), R13;Wh;JLS	bo;Ul;Adt;bk:;LEAQ	(DI)(R12*1), R8;MOVWQSX	(R8), R8;MOVWQSX	R10, R13;Bf5;JLE	bm;MOVWLZX	(DI)(R9*1), R13;AgO;MOVW	R13, (DI)(R9*1);LEAL	-1(R8), R10;Ai;JMP	bh;bl:;BfI;AbK;MOVWLZX	(DI)(R12*1), R11;Jg;Js;MOVL	$32, R11;JMP	bh;bm:;Aa4;Kv;bn:;Dc;Ae9;Aa4;Kv;bo:;LEAQ	(DI)(R12*1), SI;MOVWQSX	(SI), SI;DECL	SI;MOVWQSX	R10, DX;CMPL	DX, SI;CMOVLLT	SI, DX;Kv;bp:;Ab9;MOVL	R8, (DI)(R13*1);MOVW	R11, (DI)(R12*1);Ako;AqI;Cy;Py;Jv;MOVQ	48(AX), CX;CMPQ	CX, DI;JLS	br;MOVQ	40(AX), CX;Ct;MOVQ	(CX)(DI*1), DX;MOVQ	8(CX)(DI*1), DI;Bf;Yf;Adu;Ald;Aw;Ai;Ko;Af;Ap;Ag;Aa;Hg;Bd;Xx;Akl;AhK;Pi;Mk;Tx;Bi;Oh;bq:;Au;Ae;Ad;br:;Ac;bs:;Kq;Xx;bt:;Be;Az;JGE	bu;Bbs;BcY;Ab;Al;Aj;Ak;Xx;MOVQ	240(SP), DI;Tp;Ba;Aa;bu:;An4;MOVL	R9, (DI)(R8*1);AzE;BoQ;Ik;BoN;AfA;Kr;Cy;Me;Qt;Qr;CMPQ	R11, DI;JLS	by;Qq;Ct;BsO;Bte;Bf;Mt;Ag7;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Auu;Cw;Bd;Lg;Aqz;Aju;LEAL	-11(R9), R10;Ow;JHI	bv;Kq;Xx;Ae6;bv:;Ul;Aju;Bp;Ag6;Kq;Xx;Wn;bw:;Kq;Xx;Wn;bx:;Gk;Ae;Ad;by:;Ac;bz:;Av;AcK;Ae;Ad;c0:;Ac;c1:;Gg;Ae;Ad;c2:;Ac;c3:;Mn;AcK;Ae;Ad;c4:;Ac;c5:;Au;Ae;Ad;c6:;Ac;c7:;Gg;Ax;Ae;Ad;c8:;Ac;Gn

TEXT ·Fn403(SB), $8-28
Dh;Dg;Dk;Ee;Fl;LEAL	1(BX), DX;At6;MOVQ	32(AX), BX;CMPQ	DX, $44;JHI	cz;LEAQ ·Fn403_jt42(SB), AX;JMP (AX)(DX*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC1683F7F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E97C080;JMP cs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53C735F6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC38CA09;JMP a0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D2E77B7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82D18848;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x77D28C31;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x882D73CE;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x77DDFDA5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8822025A;JMP al;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F4AB170;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0B54E8F;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F456210;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0BA9DEF;JMP ao;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F593907;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0A6C6F8;JMP ap;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B805540;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA47FAABF;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B91EA7B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA46E1584;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B95076A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA46AF895;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69D3570A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x962CA8F5;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69E1BCA5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x961E435A;JMP az;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69E4D2C8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x961B2D37;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69BF86DF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x96407920;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x648C0797;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B73F868;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x648F153B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B70EAC4;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6489CE5A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B7631A5;JMP b7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AE6C5CF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65193A30;JMP b9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AE0C76A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x651F3895;JMP bb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9ADA9971;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6525668E;JMP bc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AD5485E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x652AB7A1;JMP be;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AD2323B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x652DCDC4;JMP bf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x95A1C3FD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A5E3C02;JMP bh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x95A7C92E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A5836D1;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9596418B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A69BE74;JMP bj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x959F7EDB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A608124;JMP bl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x95BC5290;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A43AD6F;JMP bn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA2E9F32;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35D160CD;JMP bp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA31A970;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35CE568F;JMP bq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA2343D5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35DCBC2A;JMP bs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA402522;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35BFDADD;JMP bu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF679D6E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30986291;JMP bx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF623D10;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x309DC2EF;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF5909F2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30A6F60D;JMP c1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4C077EA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B3F8815;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4B80835;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B47F7CA;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4BA3E0C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B45C1F3;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD49B1E69;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B64E196;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9F0E7DB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x260F1824;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB6F130D3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x490ECF2C;JMP cg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB6CE24F3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4931DB0C;JMP ci;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBC359138;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x43CA6EC7;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBC328547;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x43CD7AB8;JMP cn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC16E77AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E918855;JMP cr;a0:;CMPL	CX, $83;JLE	a5;CMPL	CX, $109;JLE	a3;AqT;Hx;Bl;MOVL	$29, CX;Ey;a1:;CMPL	CX, $116;La;Bl;MOVL	$26, CX;Ey;a2:;CMPL	CX, $126;Pd;Wo;a3:;CMPL	CX, $84;Lb;Bl;MOVL	$13, CX;Ey;a4:;CMPL	CX, $102;Pd;Bl;BiJ;Ey;a5:;Ml;ADDL	$-43, CX;Amo;JGT	a7;Se;ADDL	$-43, DX;Sw;Aaj;Rb;Amo;Rl;a6:;Bl;Bi;Ey;a7:;CMPL	CX, $3;Ll;Bl;MOVL	$6, CX;Ey;a8:;CMPL	CX, $4;Uu;Se;a9:;Ga;Hw;aa:;CMPL	CX, $5;Kc;MOVL	$37, AX;Adm;ab:;Se;ac:;CMPL	SI, $70;Nl;Bl;Ane;Ey;ad:;CMPL	SI, $78;Wr;Bl;BiI;Ey;ae:;Ga;af:;LEAL	-49(CX), DX;AqZ;Ajo;Jp;ag:;Awp;Yo;AjR;Ajc;Ajo;ah:;MOVL	$38, AX;Adm;ai:;Bl;MOVL	$7, CX;Ey;aj:;CMPL	CX, $65;Uo;Awr;Ln;Hi;ak:;Bl;MOVL	$9, CX;Ey;al:;Ml;ORL	$32, CX;Awr;Sx;Df;Oj;am:;Bl;MOVL	$12, CX;Ey;an:;Awq;Ln;Wn;ao:;CMPL	CX, $70;Ln;JMP	bm;ap:;CMPL	CX, $104;JLE	aq;CMPL	CX, $105;Aaq;AqT;Ok;Bl;MOVL	$18, CX;Ey;aq:;CMPL	CX, $73;Add;Bfv;Ok;Bl;AyO;Ey;ar:;AjR;Ajc;Ajo;AjK;as:;CMPL	CX, $73;AbH;at:;Bl;MOVL	$11, CX;Ey;au:;CMPL	CX, $105;Aaq;AjR;Ajc;JCS	cc;Oj;av:;Bl;MOVL	$24, CX;Ey;aw:;Bfu;JEQ	bg;Oj;ax:;Bfu;Ln;Bl;MOVL	$14, CX;Ey;ay:;Bfu;Ln;Bl;AbW;Ey;az:;Bfv;Yr;AqT;Ln;Md;b0:;Bl;MOVL	$5, CX;Ey;b1:;Bfv;JEQ	bm;Oj;b2:;CMPL	CX, $82;Oe;CMPL	CX, $114;Ln;Ae4;b3:;Bl;MOVL	$15, CX;Ey;b4:;CMPL	CX, $83;Ln;Us;b5:;CMPL	CX, $85;Ln;b6:;Bl;Qd;Ey;b7:;CMPL	CX, $85;Ae0;Bft;Ln;Ae6;b8:;Bl;MOVL	$10, CX;Ey;b9:;Awr;Ln;ba:;Bl;MOVL	$22, CX;Ey;bb:;Awr;Ln;Bl;MOVL	$25, CX;Ey;bc:;CMPL	CX, $101;Ln;bd:;AjZ;MOVL	$36, CX;Ey;be:;CMPL	CX, $102;JEQ	bm;Oj;bf:;Bfs;Ln;bg:;Afj;MOVL	$35, CX;Ey;bh:;Bfs;Ln;Bl;MOVL	$27, CX;Ey;bi:;Bfs;Ln;Bl;MOVL	$21, CX;Ey;bj:;AqT;Ln;bk:;Bl;MOVL	$20, CX;Ey;bl:;AqT;Ln;bm:;Ar4;MOVL	$41, CX;Ey;bn:;CMPL	CX, $114;Ln;bo:;Bl;MOVL	$28, CX;Ey;bp:;CMPL	CX, $115;Ln;AgX;bq:;Bft;Ln;br:;Bl;MOVL	$19, CX;Ey;bs:;Bft;Ln;bt:;Bl;MOVL	$23, CX;Ey;bu:;Ml;ADDL	$-43, CX;Ajt;Amo;Adw;bv:;Bl;MOVL	$32, CX;Ey;bw:;Axq;Awo;JCS	c0;Df;Oj;bx:;Ml;ANDL	$-8, CX;CMPL	CX, $48;Ajv;Df;Oj;by:;MOVL	$39, AX;Adm;bz:;AjR;Ajc;Ajo;c0:;Ar4;MOVL	$43, CX;Ey;c1:;AjR;Ajc;JCC	c2;BiL;Adm;c2:;LEAL	-65(CX), DX;AwA;JCC	c4;BiL;c3:;Hp;Cl;Ey;c4:;LEAL	-97(CX), DX;AwA;Ajo;Cl;AyQ;Ey;c5:;CALL ·gcasmH4(SB);JMP	d2;c6:;Afj;JMP	cm;c7:;AjZ;JMP	cm;c8:;Pk;AyN;Awp;Ajx;CMPL	CX, $120;JNE	c9;Bl;MOVL	$33, CX;Ey;c9:;CMPL	CX, $111;JEQ	ca;Ml;BeT;Awq;JEQ	co;Axq;Awo;JCS	ce;Df;Oj;ca:;Bl;MOVL	$31, CX;Ey;cb:;Pk;AyN;Awp;JNE	cd;cc:;Ar4;MOVL	$42, CX;Ey;cd:;Ml;BeT;Awq;JEQ	co;Axq;Awo;JCC	cf;ce:;MOVL	$38, CX;Adn;cf:;Df;Oj;cg:;Pk;AyN;Ml;ANDL	$-8, CX;CMPL	CX, $48;JEQ	ch;Df;Oj;ch:;MOVL	$39, CX;Adn;ci:;Pk;AyN;AjR;Ajc;JCC	cj;AyQ;Adn;cj:;LEAL	-65(CX), DX;AwA;JCC	ck;AyQ;Adn;ck:;LEAL	-97(CX), DX;AwA;Ajo;AyQ;Adn;cl:;Ar4;cm:;Pk;MOVL	AX, (BX)(DX*1);Oj;cn:;Pk;MOVL	$4, (BX)(DX*1);Ml;BeT;Awq;JNE	cp;co:;Bl;MOVL	$30, CX;Ey;cp:;Axq;Awo;JCS	cq;Df;Oj;cq:;MOVL	$42, CX;Adn;cr:;Pk;MOVL	$4, (BX)(DX*1);AjR;Ajc;JCS	cy;cs:;Ml;ADDL	$-10, CX;JEQ	cu;LEAL	-11(DX), SI;Abt;JHI	ct;Bl;Ang;Ey;ct:;CMPL	CX, $3;JNE	cv;cu:;Ang;Adn;cv:;Cv;JNE	cw;Ang;Adn;cw:;AqY;JNE	cx;Ang;Adn;cx:;Bl;Ang;Ey;cy:;MOVL	$43, CX;Adn;cz:;Bl;Ang;d0:;Pk;MOVL	AX, (BX)(DX*1);d1:;MOVBQSX	CL, AX;Cx;Bn;d2:;JMP	d2

TEXT ·Fn404(SB), $128-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ad1;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;LEAL	44(BX), R9;Bj;BbG;To;Bs;Bz;Fb;JLS	b0;By;AlC;Ct;Bmx;Er;Yc;Ks;Tj;Bbw;MOVQ	R10, 104(SP);AuO;Bx;Fj;Ch;Bm;Ci;Bc;Bv;Fn;Mm;Bjk;Bgk;ApQ;Zp;Axf;AjF;ApK;Agm;Xu;Uh;Yc;Ks;Wu;Bao;Bdj;MOVL	BX, 72(SP);Ar;Av;Ch;Ap;Ci;Bc;Ff;AaV;Arf;AqP;JCC	a1;Arf;Fw;a1:;Arf;Yk;Aw4;Pc;Arf;a2:;AiS;Gi;ApI;Nf;LEAL	52(R9), R10;AfW;Aw4;Aql;Nn;BdP;Rz;Pa;a3:;Bl;a4:;AuK;MOVBQSX	AL, AX;Cx;Bn;a5:;Ar;Av;Ch;Ap;Ci;Aa;Db;Tw;BiW;Ir;Bew;Aa2;ADDQ	DI, CX;MOVBQSX	(CX), BX;Ip;Ga;AhU;Ab;Ah;Am;Bh;Awf;Fe;Bc;ApI;Ff;Aou;MOVB	AL, (R8)(SI*1);Nf;AaU;Cl;AfI;Nr;a6:;Ah1;Be;Az;JGE	a7;AlH;Aio;Blc;Av;Ab;Al;Aj;Ak;Bc;AhX;AfI;Aiv;Nf;AaU;Ba;Tt;a7:;AqP;JCS	a8;Xz;Jh;a8:;Xz;BrM;BfJ;Rb;CMPL	R11, $58;Rl;a9:;Uk;Ajn;BrM;BfJ;Uu;Tw;MOVL	$35, (R8)(SI*1);BhH;BoV;Ku;Aqc;At2;Ax2;We;Cc;Rq;Bc7;BcG;Ajl;AjE;Bcy;Ca;BbX;AuH;Bf;Od;Ol;Ar;Av;Lf;Ai;Ch;Ap;Ci;Aa;As;Hf;Ed;AxS;AnD;BhA;Bl5;Aw;AjT;Fk;At;Gp;Ez;Ep;Es;JLS	au;Eo;Aq;Aiq;Er;Hl;Co;Nm;Bx;Ch;Bm;Ci;Aa;Db;Tw;BiW;Ir;Bew;Aa2;ADDQ	DI, CX;MOVBQSX	(CX), BX;Ip;Ga;AhU;Ab;Ah;Am;Bh;Awf;Fe;Bc;Bv;Fu;Dq;MOVB	AL, (SI)(R8*1);Kv;aa:;Jx;JCC	ab;MOVL	(R8)(DI*1), SI;Mk;MOVL	SI, (R8)(R11*1);LEAL	42(R9), SI;MOVWLZX	(R8)(SI*1), R12;Ku;MOVW	R12, (R8)(SI*1);Ng;LEAL	8(SI), R12;We;Cc;Rq;Bc7;BcG;Ajl;JLS	as;Bcy;Ca;BbX;AuH;Bf;Od;Ok;Vy;Av;In;Ai;Ch;Du;Ci;Aa;As;AaW;Om;Ir;Bew;Aa2;Hu;MOVBQSX	(SI), BX;Ip;AhU;Ab;Ah;Am;Bh;Awf;Fe;Do;Fg;Hb;Jk;MOVB	AL, (DI)(R9*1);Cq;Cn;Fx;Kv;ab:;MOVL	(R8)(DI*1), SI;CMPL	SI, $58;Pd;Tw;MOVL	$58, (R8)(SI*1);BhH;BoV;Ku;Aqc;At2;Ax2;We;Cc;Rq;Bc7;BcG;Ajl;AgW;Bcy;Ca;BbX;AuH;Bf;Od;Tg;Ar;Av;Lf;Ai;Ch;Ap;Ci;Aa;As;Hf;Gb;Kv;ac:;Tw;Bsk;BhH;BoV;Ku;Aqc;At2;Ax2;We;Cc;Rq;Bc7;BcG;Ajl;AgV;Bcy;Ca;BbX;AuH;Bf;Od;Tf;Ar;Av;Lf;Ai;Ch;Ap;Ci;Aa;As;Hf;Ed;AxS;AnD;BhA;Bl5;Aw;AjT;Fk;At;Gp;Ez;Ep;Es;JLS	am;Eo;Aq;Aiq;Er;Hl;Co;Te;Bx;Ch;Bm;Ci;Aa;Db;Xq;Bex;Bmi;AeI;MOVBQSX	(SI), BX;Tw;MOVL	(CX)(SI*1), CX;Ip;AhU;Ab;Ah;Am;Bh;Awf;Fe;Bc;Bv;Fu;Dq;MOVB	AL, (SI)(R8*1);ad:;AiI;Bjw;LEAQ	-1(DI), SI;Zv;ApQ;CMPL	BX, $32;AiS;Gi;CMPL	BX, $9;Avi;Zb;ORL	DI, R9;Wa;Fb;AjC;ApK;Agm;MOVQ	(R10)(SI*1), AX;Uh;Yc;Ac9;Rm;Apf;Ar;Av;Ch;Ap;Ci;Bc;Bv;AaW;Cw;Bm6;Bf1;Un;AaU;Dn;Gq;AfI;Nr;Nf;Pa;ae:;Bb;Yn;Ed;LEAL	40(R8), R10;Asl;BhB;Bsf;Aw;AmN;Jn;At;Ka;Bon;MOVQ	48(CX), R9;Co;JLS	ai;MOVQ	40(CX), R9;Aq;MOVQ	(R9)(SI*1), AX;Hs;Hl;Ac9;Aao;Jp;af:;Cl;Hn;ag:;MOVL	$255, AX;Dn;Hn;ah:;Ax;Ae;Ad;ai:;Ac;aj:;Ax;Ae;Ad;ak:;Ac;al:;Dr;Ax;Ae;Ad;am:;Ac;an:;Gg;Ae;Ad;ao:;Ac;ap:;Gg;Ae;Ad;aq:;Ac;ar:;Gg;Ae;Ad;as:;Ac;at:;Dr;Ax;Ae;Ad;au:;Ac;av:;Gg;Ae;Ad;aw:;Ac;ax:;Fq;Ax;Ae;Ad;ay:;Ac;az:;Fq;Ax;Ae;Ad;b0:;Ac;Gn

TEXT ·Fn411(SB), $368-48
Dh;Dg;Dk;MOVQ l1+16(FP), CX;MOVQ l2+24(FP), DI;MOVQ l3+32(FP), SI;MOVQ l4+40(FP), R8;Jt;Jd;Dw;MOVQ	CX, l1+16(FP);Gj;Ab;Al;Aj;Ak;MOVQ	l1+16(FP), CX;An;BoA;MOVQ	l2+24(FP), DI;Ap6;Ea;Aa;a0:;Kl;AfJ;AoO;LEAL	-128(R10), R11;BaP;Ad5;MOVQ	$281474976710655, R12;ANDQ	R8, R12;LEAL	-40(R10), R13;MOVL	R13, 148(SP);MOVQ	R12, (R9)(R13*1);LEAL	-48(R10), R15;MOVL	R15, 144(SP);MOVQ	SI, (R9)(R15*1);LEAL	-56(R10), R11;BsI;ANDQ	DI, R15;MOVQ	R15, (R9)(R11*1);LEAL	-64(R10), R15;BnW;XORQ	DI, R8;MOVQ	l4+40(FP), R13;SHRQ	$48, R13;SHRQ	$48, DI;ANDL	$32767, DI;Bax;ADDL	$-32767, DI;MOVQ	$-9223372036854775808, R10;ANDQ	R10, R8;MOVQ	R8, 152(SP);ANDL	$32767, R13;Ba5;CMPL	DI, $-32766;Abv;LEAL	-32767(R13), DI;CMPL	DI, $-32766;Abv;Ai;Of;a1:;BlN;MOVQ	l2+24(FP), R10;MOVQ	R10, DI;BTRQ	$63, R10;Bmu;Bgg;La;Al6;SETEQ	R15B;Ahp;Cg;a2:;SETHI	R15B;Ahp;a3:;Ds;Oe;MOVQ	R12, 288(SP);MOVQ	l4+40(FP), R15;MOVQ	R15, DI;BTRQ	$63, R15;CMPQ	R13, R15;Lb;Em;BdU;Xb;Hh;a4:;Aqm;Xb;a5:;El;Ys;XORQ	R10, R13;ORQ	CX, R13;Bei;Adf;MOVQ	$9223090561878065152, R12;XORQ	R15, R12;BdT;AcT;Rk;ORQ	CX, R10;Beh;Wq;MOVQ	$9223231299366420480, DI;Ai;Lk;a6:;MOVQ	$9223090561878065152, SI;ORQ	SI, R8;Fx;Ai;Lk;a7:;ORQ	R10, CX;Al6;Adg;Bdf;ORQ	SI, R15;Avu;Ll;Fx;Ai;Lk;a8:;BaU;BsJ;Bgg;JLS	ab;MOVQ	R12, 344(SP);Zf;LEAL	-64(R10), R13;Bkl;BlS;LEAL	-16(R15), CX;Ati;Ek;MOVQ	R13, 336(SP);MOVQ	(R9)(R11*1), DI;MOVQ	(R13)(R9*1), R9;AiY;Rb;BSRQ	DI, BX;MOVQ	$-1, R8;CMOVQEQ	R8, BX;LEAQ	-63(BX), R8;Zy;If;a9:;BSRQ	R9, BX;MOVQ	$-1, R10;CMOVQEQ	R10, BX;LEAQ	-63(BX), R10;AiR;ADDQ	$64, R10;Bn9;aa:;MOVL	CX, 88(SP);LEAL	-15(R8), SI;Bmd;Dv;Bg;Aee;BeU;Br;Bdm;Se;Ab;Ah;Au8;Au9;At5;AqQ;Aa;Kl;Aow;Eg;BmO;AdX;BgY;Qg;Afi;AeV;Aiw;MOVQ	336(SP), R13;Bts;MOVQ	(R9)(R10*1), DX;Qh;Btr;Vp;Aqi;An;BoA;Aun;BsJ;Js;AlF;Tz;MOVQ	344(SP), R12;Gd;ab:;Ai;ac:;AmK;JHI	ad;Azs;AnR;MOVQ	288(SP), R12;Of;ad:;Ath;Zf;LEAL	-48(R10), R12;MOVL	64(AX), R13;Bba;LEAL	-16(R13), R15;MOVL	R15, 64(AX);Eh;MOVQ	R12, 336(SP);Ve;MOVQ	(R9)(R8*1), DI;MOVQ	(R9)(R12*1), R9;AiY;Un;BSRQ	DI, BX;MOVQ	$-1, R10;CMOVQEQ	R10, BX;LEAQ	-63(BX), R10;AiR;Hw;ae:;BSRQ	R9, BX;MOVQ	$-1, R11;CMOVQEQ	R11, BX;LEAQ	-63(BX), R11;NEGQ	R11;ADDQ	$64, R11;Boe;af:;AtL;LEAL	-15(R10), SI;Bmc;Dv;Bg;Aee;BeU;Uc;Bdm;Se;Ab;Ah;Au8;Au9;At5;AqQ;Ay;Bnu;Ki;Cm;BmQ;Ho;LEAL	-8(R10), R11;Ab0;Xb;AaI;SUBL	R12, CX;MOVQ	168(DX), R12;MOVQ	336(SP), R13;MOVQ	R8, (R9)(R13*1);Bs1;MOVL	148(SP), R11;MOVQ	R8, (R9)(R11*1);MOVL	R10, 64(DX);Bs1;BjF;MOVQ	(R9)(R10*1), SI;Yi;AnP;Azs;AnR;AlF;MOVQ	R8, R12;ag:;MOVQ	R9, 352(SP);BkJ;MOVQ	DX, 160(SP);MOVQ	(R9)(R15*1), DI;Bn0;BmP;BTSQ	$48, R11;Box;SHLQ	$15, SI;SHLQ	$15, R12;SHRQ	$49, R15;ORQ	R12, R15;BTSQ	$63, R15;Azj;LEAL	-32(R12), AX;LEAL	-16(R12), R10;MOVL	$4294967295, BX;ANDQ	SI, BX;SHRQ	$32, DI;MOVQ	DI, 328(SP);IMULQ	BX, DI;MOVQ	DI, 216(SP);SHRQ	$32, SI;MOVQ	SI, 320(SP);Brb;Bnf;ANDQ	DX, R8;MOVQ	R8, 312(SP);IMULQ	SI, R8;Agy;MOVQ	R8, 280(SP);SHLQ	$32, R8;Bdh;Bnr;IMULQ	BX, DI;So;MOVQ	DI, 200(SP);Dt;MOVQ	DI, (R9)(R10*1);ANDQ	R11, DX;MOVQ	DX, 304(SP);MOVQ	DX, R10;IMULQ	BX, DX;Bn4;MOVQ	328(SP), R9;IMULQ	R9, SI;ADDQ	DX, SI;MOVQ	SI, 272(SP);Brb;ANDQ	R15, DX;MOVQ	DX, 296(SP);Bnr;IMULQ	DI, DX;ADDQ	SI, DX;Bno;SHRQ	$32, SI;Bpf;IMULQ	R11, BX;MOVQ	BX, 184(SP);MOVQ	320(SP), R8;IMULQ	R8, R10;ADDQ	BX, R10;Bpg;IMULQ	R15, DI;Kr;Bn1;MOVQ	296(SP), BX;IMULQ	R9, BX;ADDQ	DI, BX;MOVQ	BX, 256(SP);SHLQ	$32, BX;LEAL	-8(R12), CX;IMULQ	R15, R9;MOVQ	R9, 176(SP);IMULQ	R11, R8;Ie;MOVQ	R8, 248(SP);MOVQ	296(SP), R9;MOVQ	304(SP), DI;IMULQ	DI, R9;ADDQ	R8, R9;Bnq;IMULQ	R11, R8;MOVQ	R8, 240(SP);IMULQ	R15, DI;So;MOVQ	DI, 168(SP);Avo;Aln;SHRQ	$32, R8;He;BnT;LEAL	-24(R12), AX;Bam;IMULQ	R11, R15;MOVQ	168(SP), R11;Bpf;MOVQ	R11, 328(SP);Avv;MOVL	R12, 144(SP);AnI;BeI;AoX;All;MOVQ	280(SP), R12;AmK;Aqm;Xb;SHLQ	$32, R12;BdT;LEAQ	(DX)(R12*1), SI;ADDQ	SI, BX;MOVQ	208(SP), R12;MOVQ	200(SP), R13;Axd;Aqm;Xb;ADDQ	BX, R12;MOVQ	352(SP), R13;Btz;MOVQ	192(SP), R12;MOVQ	272(SP), AX;CMPQ	R12, AX;Aqm;Xb;CMPQ	DX, AX;SETCS	AL;AbU;ADDQ	R12, AX;ADDQ	R9, AX;ADDQ	AX, DI;MOVQ	184(SP), R12;CMPQ	R12, R10;Aqm;Xb;ApG;AmJ;SETCS	R10B;Rr;ADDQ	R12, R10;Pp;CMPQ	R12, R11;SETCS	R11B;Afi;ADDQ	R11, R10;SHLQ	$32, R10;ORQ	R8, R10;LEAQ	(R10)(DI*1), R8;CMPQ	SI, DX;Avg;AdE;Aw9;SETCS	BL;Ayz;ADDQ	BX, DX;ADDQ	R8, DX;MOVQ	336(SP), BX;MOVQ	DX, (R13)(BX*1);MOVQ	176(SP), BX;ApF;Aw9;SETHI	BL;Ayz;Co;SETCS	SIB;Nn;ADDQ	SI, BX;ADDQ	R15, BX;CMPQ	AX, R9;SETCS	SIB;Nn;ADDQ	SI, BX;Bng;MOVQ	168(SP), R9;Axf;Avj;Nn;Avp;MOVQ	328(SP), R9;ORQ	SI, R9;ADDQ	R9, BX;Axa;Avg;AdE;Qz;SETCS	SIB;Nn;CMPQ	DI, AX;SETCS	AL;AbU;ADDQ	BX, AX;AqJ;ADDQ	DX, AX;AhF;MOVQ	AX, (R13)(DX*1);BsT;Azz;MOVQ	(DX)(R13*1), DX;BTQ	$48, AX;Ajq;Ze;LEAL	-16(BX), SI;MOVQ	(R13)(SI*1), DI;LEAQ	(DI)(DI*1), R8;MOVQ	R8, (R13)(SI*1);MOVQ	(R13)(CX*1), SI;LEAQ	(SI)(SI*1), R8;SHRQ	$63, DI;ORQ	DI, R8;MOVQ	R8, (R13)(CX*1);ADDQ	AX, AX;Ap0;SHRQ	$63, DX;ADDQ	DI, DI;SHRQ	$63, SI;ORQ	DX, AX;ORQ	SI, DI;AaL;Ab2;LEAL	(R8)(SI*1), SI;LEAL	-16383(SI), SI;Kw;ah:;AsB;Va;LEAL	(DI)(BX*1), SI;LEAL	-16382(SI), SI;Ze;Ap0;ai:;CMPL	SI, $32766;JGT	ay;Dd;JGT	au;LEAL	-1(SI), DX;Se;AiP;CMPL	DX, $127;AjB;Aa;An;Bcf;Bog;Aun;Rj;aj:;Sg;ANDL	$127, SI;Bgc;JGT	al;Dd;Td;Zt;AuJ;Kx;ak:;Apl;Aqj;Xn;Dy;MOVQ	AX, R11;Aqu;Eq;Ga;AlD;SHRQ	CX, R12;Dy;Cn;SHLQ	CX, SI;BdS;Hq;AuJ;Fq;Bow;Af6;Zt;MOVQ	R12, DI;Kx;al:;Lu;Dy;AlC;Agv;Gf;Boa;AuJ;Agp;Ht;am:;LEAL	-96(BX), R11;Eu;MOVQ	DI, (R13)(R11*1);LEAL	-88(BX), DI;MOVQ	AX, (R13)(DI*1);LEAL	-16(BX), AX;MOVQ	(R13)(AX*1), AX;BsS;CMPL	DX, $63;JGT	ao;Cv;Tf;Gb;Bc4;Kb;an:;Df;MOVQ	CX, 232(SP);Abg;SHRQ	CX, R12;Acz;Zk;MOVQ	R11, R15;Aqu;BdS;Bcp;Bdf;Bpi;Gb;Fq;MOVQ	R15, R11;Kb;ao:;Df;Bc4;SHRQ	CX, R11;Gb;Fq;Fi;ap:;LEAL	-112(BX), R15;Et;MOVQ	AX, (R13)(R15*1);LEAL	-104(BX), AX;MOVQ	R11, (R13)(AX*1);CMPL	DX, $63;JGT	aq;Cv;Up;Eg;Agn;Df;SHRQ	CX, R9;Acz;Zk;MOVQ	R10, R15;AiU;ORQ	R9, R10;Df;Bpi;Boc;Boa;MOVQ	R15, R10;Ur;aq:;Eg;MOVQ	CX, R9;Df;SHRQ	CX, R10;Bdm;Boa;Ii;ar:;Afr;Eg;MOVQ	R9, (R13)(DX*1);LEAL	-120(BX), R9;MOVQ	R10, (R13)(R9*1);Bgc;JGT	as;Dd;Add;Aqj;BcX;Dy;SHLQ	CX, R12;Eq;Ga;MOVQ	R10, R11;SHRQ	CX, R11;Dy;AiU;BdS;AuQ;Bc4;Yt;as:;Mo;Dy;SHLQ	CX, SI;Ai;Bow;at:;LEAL	-80(BX), SI;Eq;MOVQ	CX, (R13)(SI*1);LEAL	-72(BX), CX;Btz;LEAL	-112(BX), SI;LEAL	-96(BX), R8;MOVQ	(R8)(R13*1), R8;LEAL	-80(BX), R10;MOVQ	(R13)(CX*1), CX;MOVQ	(R13)(DI*1), R11;ORQ	(R13)(SI*1), R8;ORQ	(R13)(R10*1), CX;MOVQ	(R9)(R13*1), SI;MOVQ	(DX)(R13*1), DI;ORQ	(R13)(AX*1), R11;Al6;SETNE	AL;AbU;BdR;Ri;au:;LEAL	-16(BX), DX;MOVQ	$281474976710655, R9;ANDQ	AX, R9;Eq;SHLQ	$48, SI;BsS;MOVQ	(R13)(DX*1), R8;ORQ	R9, SI;av:;BsG;CMPQ	R11, AX;Ti;Ob;SETNE	AL;AbU;Mx;aw:;SETHI	CL;MOVBLZX	CL, AX;ax:;BTCQ	$63, R11;ORQ	R8, R11;He;ADDQ	DI, AX;TESTQ	R11, R11;Agu;Rr;ANDQ	AX, R10;LEAQ	(AX)(R10*1), CX;CMPQ	DI, AX;SETHI	AL;AbU;AqJ;CMPQ	R10, CX;Avj;Nn;LEAQ	(AX)(SI*1), R8;MOVQ	152(SP), AX;BdR;Aa;An;Bog;Fx;Bcf;Lk;ay:;BsK;MOVQ	152(SP), AX;BdR;Aa;An;Bcf;Bog;Rj;az:;ORQ	SI, R15;Avu;Ado;MOVQ	$9223231299366420480, R8;Rj;b0:;MOVQ	$9223090561878065152, CX;ORQ	CX, R8;b1:;Fx;Ai;Lk;b2:;BTSQ	$47, DI;Cq;Lk;b3:;BTSQ	$47, DI;b4:;AdA;MOVQ	DI, (R9)(SI*1);Fz;MOVQ	CX, (R9)(BX*1);Akc;Ati;Bg;Bn

TEXT ·Fn413(SB), $216-48
Dh;Dg;Dk;MOVQ l1+16(FP), CX;MOVQ l2+24(FP), DI;MOVQ l3+32(FP), SI;MOVQ l4+40(FP), R8;Jt;Jd;Dw;MOVQ	CX, l1+16(FP);MOVQ	SI, l3+32(FP);Gj;Ab;Al;Aj;Ak;MOVQ	l1+16(FP), CX;An;BoA;MOVQ	l2+24(FP), DI;Ap6;Ea;Aa;a0:;Aoo;LEAL	-96(R9), R10;BaJ;MOVQ	DI, R11;BTRQ	$63, DI;MOVQ	32(AX), R12;Aa3;Al6;BdV;AyC;AiY;Hx;Af0;Fw;a1:;MOVQ	$-9223090561878065152, R15;LEAQ	(R15)(DI*1), R10;CMPQ	R15, R10;SETHI	R10B;Rr;Af0;Vm;On;a2:;BTRQ	$63, R8;Fr;Wq;MOVQ	$-9223090561878065152, R13;LEAQ	(R13)(R8*1), R10;Bgg;Pc;Em;Agu;Rr;Hn;a3:;SETHI	R13B;MOVBLZX	R13B, R10;a4:;Cu;Wp;On;Ya;Bdk;Rf;a5:;On;a6:;Bmu;CMPQ	R13, DI;Yl;SETHI	R15B;Ahp;a7:;Ds;Ae0;Ada;Ll;Em;SETEQ	R15B;Ahp;Jh;a8:;SETHI	R15B;Ahp;a9:;Ds;AeZ;XORQ	DI, R13;ORQ	CX, R13;Bei;AbA;Bmu;XORQ	R8, R13;ORQ	SI, R13;Bei;Uu;Gb;Ap6;Nk;aa:;Ya;ORQ	DI, CX;Al6;Sy;Bdk;ORQ	SI, R8;Ob;Kc;Gb;Bdc;Bc5;Nk;ab:;CMPQ	DI, R15;Rl;CMPQ	SI, R13;SETHI	R8B;Rs;Kv;ac:;SETCS	R15B;MOVBLZX	R15B, R8;ad:;AtS;LEAL	-16(R9), R15;BlN;LEAL	-32(R9), CX;BkK;LEAL	-8(R9), DI;Atn;LEAL	-24(R9), R10;Bli;Bu;Gq;CMOVQNE	R13, SI;MOVQ	SI, (R12)(R15*1);CMOVQNE	R8, R13;MOVQ	R13, (R12)(CX*1);Ap6;MOVQ	R8, R13;CMOVQNE	R11, R8;CMOVQNE	R13, R11;MOVQ	R11, 144(SP);BsI;ANDQ	R8, R15;BtC;BsH;ANDQ	R11, R13;MOVQ	R13, (R12)(R10*1);MOVQ	R11, R13;SHRQ	$48, R11;ANDL	$32767, R11;Dc;Lm;MOVQ	SI, 192(SP);AuV;Boi;LEAL	-32(R9), R11;MOVL	64(AX), BX;MOVL	BX, 104(SP);LEAL	-16(BX), R13;MOVL	R13, 64(AX);Eu;Bob;MOVQ	(R10)(R12*1), CX;MOVQ	(R11)(R12*1), R12;Al6;Un;BSRQ	CX, SI;MOVQ	$-1, R15;CMOVQEQ	R15, SI;AvP;NEGQ	SI;Hw;ae:;BSRQ	R12, SI;MOVQ	$-1, R15;CMOVQEQ	R15, SI;AvP;NEGQ	SI;ADDQ	$64, SI;af:;AtJ;ADDL	$-15, SI;MOVL	SI, 116(SP);Dv;Bg;Aee;BeU;Aik;AuN;Se;AuS;Ab;Ah;Au8;Au9;At5;AqQ;Aa;MOVQ	32(AX), R12;Aow;Eg;MOVQ	(DX)(R12*1), DX;Afs;Axw;AhA;ArV;AeV;Ov;MOVQ	200(SP), R13;MOVQ	DX, (R12)(R13*1);MOVQ	(R9)(R12*1), DX;Fm;MOVQ	DX, (R12)(R9*1);Vp;Aqi;AsC;An;MOVQ	192(SP), SI;AaJ;Wb;Uz;MOVQ	144(SP), R13;MOVQ	176(SP), R15;AiJ;Afw;ag:;SHRQ	$48, R8;ANDL	$32767, R8;Bu;Rm;Blq;LEAL	-16(R9), R8;Bkl;Ao8;LEAL	-16(R15), SI;Apj;Cm;Bok;MOVQ	(R12)(DI*1), BX;MOVQ	(R12)(R8*1), R12;Az;Rd;BSRQ	BX, R9;MOVQ	$-1, R13;CMOVQEQ	R13, R9;ADDQ	$-63, R9;Qv;Kw;ah:;BSRQ	R12, R9;MOVQ	$-1, R13;CMOVQEQ	R13, R9;ADDQ	$-63, R9;Qv;ADDQ	$64, R9;ai:;MOVL	SI, 84(SP);LEAL	-15(R9), R8;Bbl;Dv;Bg;ANDL	$127, R8;AuS;Pq;In;Vr;Ab;Ah;Au8;Au9;At5;AqQ;Ay;MOVQ	32(DX), R12;Ki;Cm;MOVQ	(R8)(R12*1), R8;AnF;BgZ;Qg;Afi;AeV;MOVQ	168(DX), R13;MOVQ	200(SP), R15;MOVQ	R8, (R12)(R15*1);MOVQ	(R10)(R12*1), R8;AdP;BtF;MOVL	R9, 64(DX);MOVQ	(R10)(R12*1), R15;Ab4;MOVQ	(R8)(R12*1), SI;Aqi;Au;AsC;An;Uz;Afw;Ad8;Bdb;Bad;MOVQ	144(SP), R13;aj:;SHLQ	$3, R15;Kq;SHRQ	$61, SI;ORQ	R15, SI;MOVQ	(R12)(R10*1), R10;MOVQ	(R12)(CX*1), R15;BTSQ	$51, SI;SHLQ	$3, DI;AmE;Up;Js;SUBL	R8, CX;CMPL	CX, $127;JHI	aq;Bor;MOVQ	DI, 152(SP);Gz;Sl;AtO;ANDL	$127, R8;AwX;JGT	al;Bu;Td;Kp;Kx;ak:;Ah6;Sl;AnM;SHLQ	CX, SI;Cm;Dy;Kp;SHRQ	CX, DI;AnM;AiV;ORQ	DI, SI;Pj;Fx;Aun;Kx;al:;Gz;AnM;Agv;Dy;Aun;Cn;Ht;am:;LEAL	-48(R9), AX;He;MOVQ	DI, (R12)(AX*1);LEAL	-40(R9), AX;BtH;Amp;JGT	ao;Cf;Tf;Fx;Bm4;Kb;an:;MOVQ	DX, 168(SP);Dx;SHRQ	CX, R8;Zj;Azu;Fz;Ne;Qn;Bcf;Gj;Agw;ORQ	DX, R8;MOVQ	DI, CX;SHRQ	CX, BX;MOVQ	168(SP), DX;Fx;BcT;In;Kb;ao:;Dx;Ali;SHRQ	CX, DI;Ai;ap:;LEAL	-64(R9), R8;Cm;MOVQ	DI, (R12)(R8*1);LEAL	-56(R9), R8;MOVQ	CX, (R12)(R8*1);LEAL	-64(R9), CX;BgS;MOVQ	(SI)(R12*1), SI;ORQ	(R12)(AX*1), SI;BsP;Em;AlV;MOVBLZX	R8B, DI;ORQ	(R12)(CX*1), DI;Eb;Aa;Ur;aq:;Ix;Kd;ar:;SHLQ	$3, R10;MOVQ	R15, R8;SHRQ	$61, R15;ORQ	R10, R15;MOVQ	l4+40(FP), R10;Gb;MOVQ	l2+24(FP), AX;XORQ	AX, R10;BTSQ	$51, R15;BsG;ANDQ	R13, AX;Beh;JLT	as;LEAQ	(DI)(R8*8), R8;AvX;Arj;SETHI	R10B;Rr;Jn;BTQ	$52, SI;JCC	au;SHRQ	$1, R8;MOVQ	SI, R10;SHLQ	$63, R10;ORQ	R10, R8;Ami;ORQ	DI, R8;SHRQ	$1, SI;Jg;Rh;as:;SHLQ	$3, R8;AlC;XORQ	R8, DI;AlK;XORQ	R15, SI;ORQ	DI, SI;Em;Nm;Ix;Gs;Nk;at:;SUBQ	R13, R15;Mq;SUBQ	R10, R8;Gc;Avj;Nn;SUBQ	SI, R15;MOVQ	$2251799813685247, SI;CMPQ	SI, R15;JCC	av;MOVQ	R15, SI;au:;CMPL	R11, $32766;JLE	b0;BsK;BdR;Ix;Nk;av:;Avu;Ade;BSRQ	R15, SI;MOVQ	$-1, DI;CMOVQEQ	DI, SI;AvP;NEGQ	SI;Mx;aw:;BSRQ	R8, SI;MOVQ	$-1, DI;CMOVQEQ	DI, SI;AvP;NEGQ	SI;ADDQ	$64, SI;ax:;Kq;ADDL	$-12, SI;Bgc;JGT	ay;AlC;ADDL	$-12, DI;Adf;LEAL	-12(R10), DI;Zx;Eq;Ya;Ga;Aaa;Cr;Cj;Fx;SHRQ	CX, R8;Ga;Agv;ORQ	R8, R15;Bda;Kp;Ky;ay:;Eq;BcX;Ga;AiV;AuQ;AlC;Bdk;Gs;az:;LEAL	-80(R9), DI;Cr;MOVQ	R8, (R12)(DI*1);LEAL	-72(R9), DI;BtC;LEAL	-80(R9), R13;SUBL	R10, R11;MOVQ	(R12)(DI*1), SI;MOVQ	(R13)(R12*1), R8;ADDL	$12, R11;b0:;Dc;JLE	b1;Fx;SHRQ	$3, R8;MOVQ	SI, R10;SHLQ	$61, SI;ORQ	R8, SI;ANDL	$7, DI;SHRQ	$3, R10;BsH;ANDQ	R10, R13;Aih;SHLQ	$48, R10;ORQ	R10, R13;ORQ	R13, AX;CMPQ	DI, $4;SETHI	DIB;Agu;Gi;ADDQ	SI, DI;Rr;ANDQ	DI, R10;LEAQ	(DI)(R10*1), R11;Fb;Avj;Nn;AqJ;Bge;Avj;Nn;LEAQ	(SI)(AX*1), R8;MOVQ	R11, SI;Nk;b1:;LEAL	-4(R11), DI;AfT;Zx;CMPL	DI, $63;JGT	b2;Ck;Oe;Cr;Agn;Cj;SHRQ	CX, R8;Dt;Hq;AlK;Al2;ORQ	R13, R8;Cj;SHRQ	CX, SI;Boc;Mc;b2:;Cr;MOVQ	CX, R8;Cj;SHRQ	CX, SI;MOVQ	R8, CX;Gq;Ix;b3:;LEAL	-88(R9), DI;On;Dt;BtF;MOVQ	SI, (R12)(DI*1);MOVQ	(R12)(R10*1), DI;ORQ	AX, SI;Gq;Cn;Nk;b4:;ORQ	SI, R8;Ob;Yx;ANDQ	R13, SI;Ap6;ANDQ	R11, R8;Gb;Nk;b5:;Gb;Ap6;Nk;b6:;XORQ	CX, SI;MOVQ	l4+40(FP), DI;XORQ	R11, DI;BTCQ	$63, DI;ORQ	SI, DI;AiY;MOVQ	$9223231299366420480, SI;CMOVQEQ	SI, R11;AyM;CMOVQEQ	SI, CX;Mo;Bc5;Gb;Nk;b7:;MOVQ	l4+40(FP), R11;BTSQ	$47, R11;Gb;Bc5;Nk;b8:;BTSQ	$47, R11;Mo;Bc5;Gb;b9:;Atf;BtH;LEAL	8(BX), AX;MOVQ	R8, (R12)(AX*1);MOVL	R9, 64(CX);Hk;Bn

TEXT ·Fn47(SB), $128-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ad1;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Ahc;Cr;Bik;Afh;AgH;La;Jo;JCS	ao;AbN;MOVW	$0, (R8)(DI*1);Ah3;MOVQ	DI, 104(SP);MOVBLZX	(DI)(R8*1), R9;Bp;Lj;AmR;Bl9;Xn;Bc2;Yz;Act;Bbx;Agx;Lk;a1:;LEAL	24(CX), R9;Ak1;Xn;Bc2;Yz;Ad7;Gt;a2:;Jo;JCC	ao;AbN;MOVW	$1, (R8)(DI*1);AxL;Agy;Cc;Bj;Bs;Bz;Ec;Adi;By;Ca;Vz;Ju;Yc;Co;Pe;Aa2;Ar;Br;Af;Ap;Ag;Bc;Bv;Ff;Bb;Pc;Fn;Mm;Bdg;Nf;Im;Bc2;LEAL	8(DI), R11;Ad7;LEAL	12(DI), R12;MOVL	R12, 68(SP);Ad0;MOVQ	R13, 88(SP);ArW;Iq;a3:;Fn;Bhf;Di;At;Jj;AcL;Alw;Fa;JLS	a5;Alt;Aq;Aui;Ib;Fh;Gx;Lb;Ar;Av;Fs;Af;Ap;Ag;Cl;Cx;Bn;a4:;Ae;Ad;a5:;Ac;a6:;AcF;Nf;Agm;Mi;AfK;BnR;Dm;Tt;Fn;a7:;Be;Az;JGE	a8;AuZ;Atb;Av;Ab;Al;Aj;Ak;Bc;Aul;Fn;AcF;Nf;Agm;Mi;AfK;BnR;Ba;Aon;a8:;Bb;JGE	a9;Bfo;Wr;Ahw;Gd;a9:;MOVBLZX	(SI)(R10*1), R15;MOVL	(SI)(R8*1), DX;Awn;Wl;LEAL	(R9)(AX*4), R15;AxQ;Et;Azg;BfW;Mu;BaD;Gd;aa:;INCL	AX;Nj;ab:;CMPL	DX, $34;Rc;BaD;ac:;CMPL	R15, $41;Aby;ArW;Nj;ad:;AeJ;At;Wy;AlG;Alv;Ox;AjD;Als;Aq;MOVQ	(SI)(R15*1), AX;MOVQ	8(SI)(R15*1), DX;Fh;Gx;Td;Ar;Av;Fs;Af;Ap;Ag;Aa;As;Bd;Gb;Fn;AcF;Nf;Agm;Mi;AfK;BnR;Bl;ae:;Agz;At;Wy;AlG;Alv;Ox;AjB;Als;Aq;BmU;BnO;Bf;Yf;Ws;Ah1;Aga;Av;Fs;Ai;Bw;Af;Wg;Ag;Aa;As;Ns;Hu;At;Ip;Fp;Fa;JLS	ah;Fo;Aq;Aba;Ib;Fy;Kt;Lm;Bx;Aw;Af;Bm;Ag;Bc;Bv;Fu;Bb;Sw;Dm;Cg;af:;AuK;Cl;Cx;Bn;ag:;Dr;Ae;Ad;ah:;Ac;ai:;Au;Ae;Ad;aj:;Ac;ak:;Ae;Ad;al:;Ac;am:;Dr;Ax;Ae;Ad;an:;Ac;ao:;Bs;Bl;Cx;Bn;ap:;Ao;An;Agm;Mi;Gq;Abi;Jk;aq:;Bj;Em;JGE	ar;AlH;Ax;Ab;Al;Aj;Ak;Ao;An;Wa;Aiv;Jk;Agm;Mi;Eb;Aa;ar:;Ie;Cc;Bj;Bs;Bz;Ec;AjG;By;Ca;Bs0;Ju;Yc;Su;Wv;Ar;Br;Af;Ap;Ag;Bc;Pn;Bb;Wu;ApH;Ui;Uw;Bf7;Ade;Bp;Wt;Bl;Yt;as:;Pf;Hk;Av;Hy;Gf;Ab;Ah;Am;Hv;Bo;Ay;Alo;Ly;Bb;AlV;Rs;Lz;Aa7;Ui;at:;Bb;Ol;MOVL	(DI)(R8*1), R9;MOVQ	104(SP), R10;MOVBLZX	(DI)(R10*1), R11;CMPL	R9, $40;AeY;AjS;Ayf;Bml;LEAL	(R12)(R11*4), R11;AjV;Eu;BsA;Sc;Qx;Cy;Bj;Zv;ApQ;Fb;JLS	b0;ApK;Ct;Alc;Er;Bf;Gx;Tj;Ar;Av;Aw;Ai;Af;Ap;Ag;Aa;As;Wa;Ayl;Dz;CMPL	R8, $15;Ae2;Ig;au:;Zv;Dc;SETNE	CL;MOVBLZX	CL, AX;Cx;Bn;av:;Av;Ni;Ig;aw:;Av;Ni;Ig;ax:;Av;Ni;ay:;Cs;Bl;Cx;Bn;az:;Ae;Ad;b0:;Ac;b1:;Gk;Ax;Ae;Ad;b2:;Ac;b3:;Vg;AeE;Ao;AdU;Nb;Gq;Fs;Wa;Agq;Agm;b4:;MOVL	BX, 48(SP);Ape;Bj;Em;JGE	b5;AlH;Ax;Ab;Al;Aj;Ak;Ao;AdU;As0;Wa;Aiv;Vg;Agm;Nb;Eb;Aa;b5:;MOVL	(R8)(R10*1), R12;AtY;Ans;Aje;Uv;Amg;Cc;Bj;Bs;Bz;Ec;JLS	b7;By;Ca;Bs0;Aeq;Aez;Ajl;Yy;Ft;Br;Ai;Bw;Af;Du;Ag;Aa;As;AfG;Aan;AcF;Bir;Ov;AmF;JHI	b3;MOVQ	R10, 80(SP);MOVB	$0, (SI)(R8*1);Bki;Ai;MOVL	$64, DI;Ab;Ah;Am;Bh;Abp;Bc;Aly;Hw;b6:;Gk;Bq;Ae;Ad;b7:;Ac;Gn

TEXT ·Fn58(SB), $96-28
Dh;Dg;Dk;Ee;Fl;Bd;Az;Dw;Ab;Al;Aj;Ak;Ao;Bk;Ba;Aa;a0:;As;LEAL	2(DI), R8;Ahj;Bu;Wp;Gz;MOVQ	R8, 64(SP);Aj7;Bp;Hx;De;Fw;a1:;Cb;Bg;Hy;Gf;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Ao;ApS;Pk;Bk;a2:;Cv;Rc;Vk;AbT;Jy;Pd;AmT;BdA;AbO;Fk;At;Mz;Gv;Jc;Gc;JLS	c3;Jb;Aq;BmS;Agl;Bf;Iy;Ag8;Apf;Ar;Br;Bi;Af;Ap;Ag;Aa;As;Hc;Aj3;Bd;Cf;Pc;Ai;Hn;a3:;Cb;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Cj;Hc;a4:;Cf;Wl;Iq;a5:;Li;Bl;Cx;Bn;a6:;Bq;a7:;Be;Az;JGE	a8;Aey;Ab;Al;Aj;Ak;Aep;Hc;Ba;Aa;a8:;Ih;Di;At;Ew;Cs;Da;Co;JLS	c1;Cz;Aq;Sj;Ny;Bf;Dp;JNE	c0;Ar;Aw;Bi;Af;Ap;Ag;Aa;As;Hc;Aj3;En;Cf;Yv;Ai;If;a9:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Hc;aa:;Cf;Wq;Bq;ab:;Os;AmO;Fk;At;Ew;Cs;Da;Co;JLS	bz;Cz;Aq;Sj;Ny;Fh;Dp;AjM;Bx;Fj;Af;Bm;Ag;Aa;Db;Agi;Asj;LEAL	-35(BX), DI;En;CMPL	DI, $57;JCC	ac;Cr;MOVQ	$72057594037931137, R9;BTQ	DI, R9;JCS	am;ac:;LEAL	-48(BX), DI;Ac2;JCC	ad;Ge;Nj;ad:;LEAQ	-1(R8), CX;Jv;Ab;Ah;Awb;Bo;Bc;Xy;Auo;Bb;Aqn;Nn;Av;Lz;Aee;Agi;ae:;Cv;Uv;AdH;CMPL	DI, $58;Yo;Bk;Mo;Bq;Ao;ApS;af:;Aan;MOVBLZX	(DI)(SI*1), DI;AgH;Wp;Asn;Ck;Lm;Ht;Jp;ag:;Cb;Bg;Hy;Cj;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Ao;ApS;ah:;Ck;Ys;AjW;AkJ;JMP	bs;ai:;Lq;LEAQ	(CX)(DI*1), R9;Ha;Fv;Ej;Fp;Yg;JLS	b1;Fo;Hd;AcD;Alx;Bf;Dp;Ado;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Aj3;Bd;Cf;Rm;Ai;Og;aj:;Cb;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Cj;Hc;ak:;Cf;Yp;Ai;Fc;al:;Os;LEAL	24(R8), R9;Ape;Gt;am:;Bi;Bq;an:;Li;Hz;Cx;Bn;ao:;Ej;Cl;Cx;Bn;ap:;Ar;Av;Aw;Ai;Af;Ap;Ag;Aa;As;Bd;Hc;Os;Vg;aq:;Be;Az;JGE	ar;Aey;Ab;Al;Aj;Ak;Aep;Hc;Os;Vg;Ba;Aa;ar:;Azb;CMPL	R10, $59;Aaq;CMPL	R10, $125;AeY;Fk;At;Mz;Gv;Jc;Gc;JLS	az;Jb;Aq;BmS;Agl;Fy;Iy;Yw;Bx;Fj;Af;Bm;Ag;Bc;Pn;Bb;Nm;ApH;ApS;Uw;CMPL	R9, $123;Oy;Qj;Qx;Cy;Bj;Zv;ApQ;Fb;JLS	ax;ApK;Ct;Alc;Er;Bf;Gx;Yq;Sz;as:;Av;Gq;Mw;at:;Av;Ai;Ax;Fc;au:;Ai;Fc;av:;Ai;Fc;aw:;Ae;Ad;ax:;Ac;ay:;Fq;Ae;Ad;az:;Ac;b0:;Bt;Ae;Ad;b1:;Ac;b2:;Asn;CMPL	DI, $58;Oe;Ai;Fc;b3:;AjW;Hu;At;Ew;Cs;Da;Co;JLS	bq;Cz;Aq;Sj;Ny;Bf;Dp;Afa;AkJ;Ar;Br;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;Bf1;Ro;Ai;Dn;Fc;b4:;Aw;Bhc;Di;At;Bib;Ej;Fp;Fa;JLS	bo;Fo;Aq;Aba;Ib;Hl;Co;AbK;Bx;Af;Bm;Ag;Aa;Db;Aw;LEAL	4(BX), SI;Hf;MOVW	$1, (CX)(SI*1);Agi;AdN;De;Us;b5:;Ar;Aw;Ai;Af;Ap;Ag;Aa;Db;Agi;AdN;Hf;AeR;BdW;MOVBLZX	R9B, DX;Aw;b6:;Bk9;Gp;AiY;JGE	b7;MOVQ	CX, 80(SP);Apb;Dm;Ab;Al;Aj;Ak;BnP;Az1;Aw;Agi;Vf;BcS;Aa;b7:;Bf2;AbC;CMPL	R8, $125;AbC;LEAL	24(BX), R8;AeH;Cc;Gp;Ez;Ep;Arj;JLS	bm;Eo;Ca;Air;BnL;AcM;Pt;Adt;Aud;Ko;Af;Bm;Ag;Bc;Bv;Fu;Bb;Ag2;Ih;Di;At;Gp;Ago;ApP;Es;JLS	bk;ApJ;Aq;Apv;Km;Bf;Gx;JNE	bj;Ar;Av;Aw;Ai;Af;Ap;Ag;Aa;As;Hc;Il;Dz;CMPL	R8, $123;SETNE	R10B;Rr;Akx;ORL	R11, R10;Jw;JCC	ba;AeR;SETNE	R10B;Rr;ORL	R11, R10;Jw;JCC	b9;Ajg;Agu;Rr;TESTL	R11, R10;JNE	b8;Aw;Ap2;Blr;Cq;Agi;Us;b8:;Ih;Di;At;Ka;Cs;Da;Co;JLS	bi;Cz;Aq;Sj;Ny;Bf;Dp;Pu;JMP	bh;b9:;Ih;Di;At;Ka;Cs;Da;Co;AjI;Cz;Aq;Sj;Ny;Bf;Dp;Adr;Ar;Aw;Ai;Af;Ap;Ag;Aa;Db;Agi;AdN;Hf;Ajg;Avi;MOVBLZX	R9B, DX;Aw;Us;ba:;Bi;Dn;Fc;bb:;Av;Aw;Cq;bc:;LEAL	24(BX), SI;AeI;At;Gp;Ez;Ep;Es;JLS	be;Eo;Aq;Zo;Km;Yc;Fa;Aaw;Bx;Af;Bm;Ag;Cx;Bn;bd:;Ef;Ax;Ae;Ad;be:;Ac;bf:;Bt;Ae;Ad;bg:;Ac;bh:;Bt;Ae;Ad;bi:;Ac;bj:;Ae;Ad;bk:;Ac;bl:;Dr;Bq;Ae;Ad;bm:;Ac;bn:;Dr;Ax;Ae;Ad;bo:;Ac;bp:;Bt;Ae;Ad;bq:;Ac;br:;Ao;Lq;Bq;ApS;bs:;Be;Az;JGE	bt;Aey;Ab;Al;Aj;Ak;Ao;Aep;Lq;ApS;Ba;Aa;bt:;Hu;At;Ew;Cs;Da;Co;JLS	bx;Cz;Aq;Sj;Ny;Bf;Dp;Adw;Ar;Br;Bi;Af;Ap;Ag;Aa;As;Hc;Aj3;En;Cf;Afb;Ai;JMP	bv;bu:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Hc;bv:;Cf;Ag5;Ao;Bq;Kp;Kz;bw:;Bt;Ae;Ad;bx:;Ac;by:;Bt;Ae;Ad;bz:;Ac;c0:;Bt;Ae;Ad;c1:;Ac;c2:;Fq;Ae;Ad;c3:;Ac;Gn

TEXT ·Fn71(SB), $304-28
Dh;Dg;Dk;Ee;Fl;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Eb;Aa;a0:;Ja;Aoo;AtS;BgJ;Aa3;LEAL	7(DI), R10;ArN;Oc;Hx;Pl;AdD;Dc;Hx;LEAL	3(DI), R11;AdD;Dc;Adc;a1:;Atx;Acr;MOVQ	R11, 264(SP);Bji;El;La;De;Cg;a2:;Pf;Bg;Hy;Nx;Ab;Ah;Am;Hv;Bo;Ay;Alp;Ly;Bb;Ic;Gi;Au;Ao;An;Uz;AhP;ApG;Pk;Bk;a3:;Cv;Add;ArC;MOVL	R12, 224(SP);Kb;a4:;LEAL	4(BX), DI;AyZ;Cu;Abz;Bhe;Aac;Cc;Bj;Bs;Bz;Ec;JLS	am;By;Ca;BmW;Ib;Hl;Ks;Te;MOVL	DI, 228(SP);MOVL	R10, 224(SP);Ar;Br;Af;Ap;Ag;Aa;Db;Ng;Vu;MOVL	(CX)(DI*1), BX;En;Gm;Yl;Ud;Eg;MOVL	228(SP), R9;MOVL	(CX)(R9*1), R9;SHLL	$4, R9;ADDL	(CX)(DX*1), R9;LEAL	-16(R9), DX;Eg;MOVL	(CX)(DX*1), DX;CMPL	DX, $99;Wp;MOVL	$1804787, DX;Pa;a5:;MOVL	$1804834, DX;a6:;Bn1;Bk7;MOVL	$7, R9;AdG;CMOVLEQ	R10, R9;Bbs;LEAL	8(SI), R10;Atx;LEAL	8(SI), R11;MOVL	R11, 220(SP);Iw;If;a7:;LEAL	4(SI), DX;MOVW	$7, (CX)(DX*1);Bi;a8:;AhB;Ats;Ej;Hz;Cx;Bn;a9:;Tp;AhP;MOVL	220(SP), R11;Gq;AoL;Fs;Azw;Ng;Age;aa:;MOVL	R12, 212(SP);Fv;Ob;JGE	ab;MOVL	BX, 128(SP);MOVQ	CX, 272(SP);Bq;Ab;Al;Aj;Ak;MOVQ	272(SP), CX;Azw;BjA;MOVL	212(SP), R12;Qs;Aa;ab:;ADDL	R12, DX;Eg;AvS;MOVBQSX	(DX), DX;MOVL	DX, 216(SP);Pz;Bg;Bi;Ab;Ah;Am;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn68(SB);Bo;Ay;Cd;Ug;MOVL	216(SP), R8;CMPL	AX, R8;Ym;MOVL	220(SP), R8;Di;At;Gp;AlB;AuE;Es;AjC;AuB;Aq;Alc;Zr;Bf;Gx;Rm;Ft;Au;Aw;Ai;Bw;Af;Du;Ag;Aa;As;AzL;Hu;At;Ip;Fp;Fa;JLS	ai;Fo;Aq;Vz;Ju;Fh;Kt;Pw;Bx;Aw;Af;Bm;Ag;Aa;Db;Dl;De;Kv;ac:;MOVL	212(SP), R8;Adb;Tp;Abs;Un;AhP;Jn;At;Gp;AlB;AuE;Es;Ae1;AuB;Aq;Alc;Zr;Bf;Gx;Pd;AtO;Ft;Au;Aw;Ai;Bw;Af;Du;Ag;Aa;Db;Dl;Akj;ad:;MOVQ	264(SP), BX;MOVL	(CX)(BX*1), DI;Ck;Yv;Gq;Ng;Iq;ae:;Au;Cq;Kp;Ng;Iq;af:;Ae;Ad;ag:;Ac;ah:;Dr;Ae;Ad;ai:;Ac;aj:;Ae;Ad;ak:;Ac;al:;Fq;Ax;Ae;Ad;am:;Ac;an:;Gq;Ai;Dj;ao:;Ao;An;Bk;Uz;AhP;ApG;MOVL	224(SP), R12;Bw;Mq;AlE;ap:;Bj;Em;JGE	aq;MOVQ	R8, 272(SP);Ax;Ab;Al;Aj;Ak;Ao;An;Bk;Bnm;Uz;AhP;ApG;MOVL	224(SP), R12;Eb;Aa;aq:;We;Cc;Bj;Bs;Bz;Ec;JLS	dw;By;Ca;Aiu;Ib;Iv;Aam;JNE	dv;Ar;Br;Bi;Af;Ap;Ag;Aa;As;Age;Om;En;Cf;Ok;Ai;Pb;ar:;Pz;Bg;Hy;Ab;Ah;Am;Hv;Bo;Ay;Cd;Lx;Bb;Ic;Gi;Au;Cj;Age;as:;Cf;Uv;Ao;An;Bk;Uz;AhP;ApG;Mp;Gq;Nz;at:;Bji;El;Ae0;AwQ;Sy;CMPL	R12, $60;Adf;Pk;ArS;Cv;Ade;BqT;Cv;Tf;Pf;Bg;LEAL	-12(R9), BX;Ab;Ah;Am;Bfd;Aa;Cp;Rv;LEAL	-12(SI), DI;Arp;AaD;MOVL	R8, 80(SP);Bd;AdI;Bu;AeY;MOVQ	DX, 272(SP);BkV;LEAL	-4(SI), R9;AbZ;AtR;Ii;JMP	cx;au:;Ck;Ol;Bu;JMP	cv;av:;AmL;Eq;Bmz;Bmo;Tl;Zz;Jj;Ej;SUBL	SI, DI;Vw;AlE;SHRQ	$5, DX;At6;Bh7;Fs;Fx;Ab;Ah;Am;Bh;Hm;Ay;Ei;Acj;Dd;Au;Rv;JMP	cv;aw:;AxM;ArS;Cv;Wu;Gq;Ai;Dj;ax:;BqT;Cv;JEQ	ay;Gq;Ai;Dj;ay:;Pf;Bg;LEAL	-12(R9), BX;Ab;Ah;Am;Bfd;Aa;Cp;Rv;LEAL	-12(SI), DI;Arp;AaD;Aeb;Bd;AdI;Bu;Ajv;MOVQ	DX, 288(SP);BkU;Id;Adl;az:;Bhe;Aac;Cc;Bj;Bs;Bz;Ec;JLS	bx;By;Ca;Apw;Ib;Hl;Su;Adw;Atx;Ar;Br;Af;Ap;Ag;Aa;Db;Aw;AdA;ADDQ	SI, CX;Apq;Ip;Ep;CMPQ	DI, CX;JLS	bv;Eo;SHLQ	$4, CX;MOVQ	(DI)(CX*1), R8;Bta;AcN;Qz;Afb;MOVL	SI, 224(SP);Ar;Ai;Af;Ap;Ag;Aa;As;Age;Cw;Dz;CMPL	R8, $33;Adg;Apm;ADDL	$6, DX;AbS;Ms;Yr;Aew;Ai;Dj;b0:;Ao;An;Abi;Nk;b1:;Aoc;Di;At;Ka;Cs;Da;Co;JLS	bt;Cz;Aq;Ia;Hs;Bf;Dp;Ag6;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Age;Cw;Dz;Aak;Ys;Aew;Ai;Dj;b2:;Aoc;Di;At;Ka;Cs;Da;Co;JLS	br;Cz;Aq;Ia;Hs;Bf;Dp;Adu;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Age;Cw;Bd;Aak;Rn;Ai;Aat;b3:;It;Ai;Dj;b4:;ADDL	$5, DI;Bik;AgH;Tf;AjW;Agy;Cc;Bj;Bs;Bz;Ec;AjH;By;Ca;Aei;Ib;Iv;Gc;Ag3;MOVL	DI, 228(SP);Ar;Br;Ai;Af;Ap;Ag;Aa;As;Age;Lp;En;CMPL	DI, $62;Pu;Ai;Dj;b5:;MOVL	228(SP), DI;Hu;At;AaB;Ez;Ep;Es;Ae3;Eo;Aq;Jl;Er;Bf;Jz;Adq;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Ir;LEAL	4(DI), R8;Qf;Ov;Bp;Yy;Bn9;Bi;Dj;b6:;AjQ;MOVL	CX, (SI)(R8*1);Pk;SHLL	$4, CX;ADDL	(SI)(DX*1), CX;Ml;Bi3;CMPL	DX, $126;Adp;Gw;Asj;Gm;AeZ;LEAQ	-1(R10), CX;Jv;Ab;Ah;Sr;Bc;Bv;MOVQ	168(CX), R10;Av;b7:;Lw;Qw;MOVW	$5, (SI)(DX*1);Bn9;Bi;Dj;b8:;AxU;ArS;Ms;Tf;b9:;Pf;Bg;Ab;Ah;Am;CALL ·Fn74(SB);Bo;Ay;Lx;Hp;Au;Dj;ba:;Ef;Ae;Ad;bb:;Ac;bc:;Bt;Ax;Ae;Ad;bd:;Ac;be:;Pj;Yi;Dn;bf:;Ah6;Be;Az;JGE	bg;MOVQ	SI, 272(SP);Ab;Al;Aj;Ak;Pj;MOVQ	272(SP), SI;Age;Ba;Aa;bg:;Aoc;Di;At;Ew;Cs;Da;Co;JLS	bp;Cz;Aq;Ia;Hs;Bf;Dp;Ae9;Ar;Aw;Ai;Af;Ap;Ag;Aa;As;Age;Cw;Dz;Aak;Aar;CMPL	R8, $62;AbJ;Le;AmD;JCC	bh;Dn;Ai;Aat;bh:;Aw;LEAL	4(BX), DI;MOVW	$8, (SI)(DI*1);AzL;Hu;At;Bia;Ez;Ep;Es;JLS	bn;Eo;Aq;Jl;Er;Iv;Fa;Aay;Ar;Ai;Af;Ap;Ag;Aa;As;MOVL	228(SP), DI;Hu;At;Ip;Ep;Es;JLS	bl;Eo;Aq;Jl;Er;Fh;Jz;Ads;Bx;Aw;Af;Bm;Ag;Aa;En;Bi;Dj;bi:;Bu;JEQ	bj;Dn;Ai;Aat;bj:;Abi;Uz;Fc;bk:;Ef;Ae;Ad;bl:;Ac;bm:;Ef;Ax;Ae;Ad;bn:;Ac;bo:;Bt;Ae;Ad;bp:;Ac;bq:;Bt;Ae;Ad;br:;Ac;bs:;Bt;Ae;Ad;bt:;Ac;bu:;Ef;Dm;Ae;Ad;bv:;Ac;bw:;Gk;Ax;Ae;Ad;bx:;Ac;by:;Ck;Adx;Bu;Tc;bz:;AmL;Eq;Bmz;Bmo;Tl;Zz;Jj;Ej;SUBL	SI, DI;Vw;AlE;SHRQ	$5, DX;At6;Bh7;Fs;Fx;Ab;Ah;Am;Bh;Hm;Ay;Ei;As9;Dd;Au;Rv;c0:;SETNE	DL;MOVBLZX	DL, CX;It;Dj;c1:;Ne;Lg;Ad8;c2:;Bbw;Be;Az;JGE	c3;Ab;Al;Aj;Ak;Bnp;Rv;Asq;Tx;Nc;Ba;Aa;c3:;Ii;AbF;c4:;Ik;c5:;Be;Az;JGE	c6;AfW;Ab;Al;Aj;Ak;Bnp;Rv;Asq;Tx;Nc;AaU;Ba;Aa;c6:;Bqh;Bqj;Eu;Ayn;Dc;Afc;Amu;JEQ	c7;Cj;Vq;AgY;c7:;Bqk;Cj;Vq;JMP	c9;c8:;Aan;Ik;AeW;c9:;Be;Az;JGE	ca;MOVL	DI, 208(SP);MOVL	R10, 204(SP);MOVL	R8, 200(SP);Ab;Al;Aj;Ak;Akc;Bnp;Rv;MOVL	208(SP), DI;AzJ;Nc;AsP;AaX;Ba;Aa;ca:;Bu;JEQ	cb;Or;ArP;Ad0;Ayo;Bpl;Fr;JEQ	c8;AjK;cb:;Mr;cc:;Fr;JEQ	ce;cd:;LEAL	20(R9), R8;Bf0;JNE	c1;BiH;JMP	cg;ce:;BoC;AqF;AdK;CMPL	R9, $2500;JEQ	cg;Cf;JEQ	cf;MOVL	R8, 116(SP);Axu;Eq;BbT;Aps;Ty;Lz;Qc;AlZ;Cb;Bg;Aqx;Alb;Kp;Abm;Vv;ArH;In;Ab;Ah;Am;Bh;Hm;Aa;Cp;Bd;Rv;Azr;AaX;cf:;Ai;Ht;AgZ;cg:;Nw;ch:;Nf;LEAL	4(R9), R10;Brp;El;JEQ	ck;Ce;Avm;Bpw;LEAL	-16(R12), R13;Ek;Afm;AwS;JNE	cj;MOVL	CX, 172(SP);Apb;AeQ;JNE	cn;LEAL	-8(R12), R13;Ek;Asf;Ac6;Afe;MOVQ	DX, 280(SP);Atx;MOVQ	R9, 264(SP);ADDL	$-12, R12;Eh;Ase;Aa0;JMP	cq;ci:;AyP;Aav;cj:;AyP;Aav;ck:;AyP;cl:;Kk;AeE;MOVW	DI, (DX)(R9*1);AeQ;JEQ	cm;Dc;Tc;cm:;Ad8;Ne;JMP	by;cn:;Brp;AgM;MOVL	R12, (DX)(R10*1);Avm;Bpw;AfY;AbZ;AwZ;JNE	co;LEAL	4(R12), R9;Qe;Bp;JEQ	co;Py;Jv;Gu;Ab;Ah;Sr;Aa;Cp;Bd;AzF;Rv;Vf;AaX;co:;MOVL	$3, DI;Aav;cp:;Ku;Yi;Sv;Rv;cq:;Be;Az;JGE	cr;Bly;BkL;BkX;Ab;Al;Aj;Ak;AnS;MOVQ	280(SP), DX;Rv;Vd;Vf;MOVQ	264(SP), R9;AhP;AaX;BjJ;Ab9;Ba;Aa;cr:;Ck;JEQ	cs;AkH;BqQ;Aij;Biv;SUBL	R15, SI;Dd;JEQ	cp;Ga;Rv;JMP	ct;cs:;Ai;ct:;Cf;JEQ	cu;Vo;AyP;Aav;cu:;Vo;JMP	cn;cv:;SETNE	DL;MOVBLZX	DL, CX;It;Dj;cw:;Ne;Af4;BlD;cx:;BaO;Be;Az;JGE	cy;Ab;Al;Aj;Ak;Bni;Rv;Akf;Op;Afu;Mj;Ba;Aa;cy:;Fi;Ey;cz:;Jg;d0:;Be;Az;JGE	d1;Ad6;Ab;Al;Aj;Ak;Bni;Rv;Akf;Op;Afu;Mj;Sb;Ba;Aa;d1:;BpK;LEAL	6371920(R12), R12;Eh;ArP;El;JNE	cz;AgI;JEQ	d2;Cj;Acy;AbG;d2:;LEAL	6371920(R10), R11;Cj;Acy;JMP	d4;d3:;Aan;Jg;AeW;d4:;Be;Az;JGE	d5;MOVL	DI, 196(SP);MOVL	R11, 192(SP);BlY;Ab;Al;Aj;Ak;AaG;Bni;Rv;MOVL	196(SP), DI;MOVL	188(SP), R8;Afu;Mj;MOVL	192(SP), R11;Nt;Ba;Aa;d5:;Bu;JEQ	d6;AkT;Ayo;Atq;BqQ;SUBL	R13, R15;Ds;JEQ	d3;JMP	d7;d6:;Gr;d7:;Ds;JEQ	d9;d8:;LEAL	20(R10), R8;Bf0;JNE	cw;BiH;JMP	db;d9:;BoC;AeG;AdK;CMPL	R10, $2500;JEQ	db;Cf;JEQ	da;MOVL	R8, 164(SP);Axu;Eq;BbT;Aps;Ty;Lz;Qc;AlZ;Cb;Bg;Aqx;Alb;Kp;Abm;Vv;ArH;In;Ab;Ah;Am;Bh;Hm;Aa;Cp;Bd;Rv;AzD;Nt;da:;Ai;Ht;Id;JMP	dc;db:;Acw;dc:;Hr;Tz;MOVQ	R11, 264(SP);LEAL	4(R10), R13;Brv;LEAL	1(R15), AX;ADDL	$8, R10;Atx;AaE;AbX;AwJ;JCC	dn;MOVL	R13, 224(SP);Atc;Af3;MOVL	CX, 160(SP);AoI;Bbt;AvJ;Awm;Bfg;Awl;AdG;CMOVLHI	AX, R10;BaN;Vl;AcR;BaI;Dc;JEQ	dj;Cu;JEQ	di;Blq;LEAL	-8(R11), R15;Et;Bmy;MOVQ	R15, 232(SP);MOVLQSX	R15, SI;Cq;Ar1;Bd3;MOVLQSX	R12, SI;Bdu;BbH;ADDQ	SI, CX;AmS;Bph;MOVQ	R15, 248(SP);BbN;BeS;MOVQ	R15, 240(SP);Beu;Beg;BaW;CMPL	R8, CX;ArX;CMOVLCS	DI, R8;CMPL	R8, R12;Acw;CMOVLHI	R8, R12;Bfz;CMOVLCS	R15, DI;Bfw;JLS	dd;AvB;Bd5;Sv;LEAL	65539(R12), R8;Avr;AeW;Cr;Ahf;Ahg;Cm;AbP;AbR;Ai9;AcV;AeB;AcU;Zx;Cr;AcJ;Cj;No;Aaa;BSRQ	R8, DI;AcV;AeB;AcU;Zx;Cj;Kd;Agv;Bfz;JEQ	dh;JMP	df;dd:;LEAL	-1(R12), R8;Cm;AbP;AbR;AeK;Aab;Zy;Bu;JNE	de;AcJ;JMP	df;de:;Sv;Yd;Sl;Cm;AcJ;Dy;No;Aaa;Cr;Ahf;Ahg;Ai9;AcV;AeB;AcU;Zx;Cj;Kd;Agv;Abr;JEQ	dh;df:;Cb;Aa;Bg;Qu;Bcp;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;JEQ	dg;Xs;Auz;Ie;AuW;Bcr;Ake;Jf;Aai;Bp;JEQ	ds;MOVQ	SI, 288(SP);AtW;Fi;Nu;JMP	dt;dg:;AlR;Aj0;Bl;JMP	dq;dh:;BbJ;LEAQ	(CX)(SI*1), R8;JMP	dr;di:;Py;Aa;Jv;Lf;Ab;Ah;Sr;Bc;Bv;Ff;Pr;Bl;JMP	dq;dj:;Bbd;Cb;Aa;Bg;LEAL	16(R10), BX;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;JNE	dk;AlR;Aj0;Ai;JMP	dl;dk:;AxV;Ass;Fz;SHLQ	$5, BX;ORQ	$4, BX;MOVQ	BX, (SI)(CX*1);AxI;dl:;Baa;MOVL	184(SP), BX;dm:;MOVL	228(SP), R8;AfC;AcA;MOVQ	264(SP), R8;MOVL	CX, (SI)(R8*1);Ih;AnZ;Nt;MOVL	224(SP), R13;Bw;Acr;Bas;Dm;AzC;Rv;AsE;dn:;MOVL	AX, (DX)(R13*1);SHLL	$4, R15;LEAL	(R15)(R11*1), R10;LEAL	(R15)(R11*1), R13;LEAL	12(R13), R13;Ek;MOVL	R9, (DX)(R13*1);Bp5;ArF;Ce;MOVL	DI, (DX)(R9*1);LEAL	(R15)(R11*1), DI;AmU;Cr;MOVL	CX, (DX)(DI*1);Hq;MOVL	R8, (DX)(CX*1);CMPL	R8, $106;JNE	do;Ao;Gw;MOVW	$2, (DX)(CX*1);El;Aa;JMP	cv;do:;CMPL	R8, $99;JEQ	dp;Ao;Gw;MOVW	$0, (DX)(CX*1);El;Aa;JMP	cv;dp:;Ao;Gw;MOVW	$1, (DX)(CX*1);El;Aa;JMP	cv;dq:;Aoc;Qf;Ahd;Hp;Vl;Pq;Gu;JMP	dm;dr:;Aro;Dx;Abd;Be1;Dt;Aqt;ORQ	R10, DI;MOVQ	DI, (DX)(CX*1);Nz;Aa7;Ay;JMP	dq;ds:;Gy;Gl;Au;BjO;Auy;Abd;Ab;Ah;Am;Bh;Hm;Ay;Cd;Ei;MOVL	180(SP), AX;AnZ;Ake;MOVL	224(SP), R13;Aln;Bw;JMP	dr;dt:;Be;Az;JGE	du;Aid;Au;Ab;Al;Aj;Ak;Ay;MOVQ	288(SP), SI;Aln;Rx;Ake;Aom;Nu;Ba;du:;Ww;Ek;Ahn;Wx;Et;Wz;Jg;Qy;JHI	dt;JMP	ds;dv:;Gg;Ax;Ae;Ad;dw:;Ac;Gn

TEXT ·Fn74(SB), $168-20
Dh;Dg;Dk;Ee;Dl;Em;Dw;Ax;Ab;Al;Aj;Ak;Ao;An;Eb;Aa;a0:;Hg;AkB;BlV;Axo;Aed;AmR;AtV;Ash;Cu;La;Xn;Aj2;CMPL	R10, $47;Lj;Ii;De;Dj;a1:;Ii;Cg;a2:;AkG;Or;AcR;ADDL	(DI)(R11*1), R10;Aa0;Ar7;Aa5;ADDL	$-16, R10;CMPL	R13, $47;Lb;a3:;Yz;BeP;Cy;Bj;Bs;Bz;Fb;JLS	c5;By;Ct;MOVQ	(SI)(DI*1), R11;Km;Iv;Ks;Afc;AoP;Ar;Br;Ai;Af;Ap;Ag;Aa;Dl;Ao;AaF;Uy;Ge;Dj;a4:;ADDL	$-16, R15;Yl;Aa4;MOVL	(DX)(DI*1), DX;CMPL	DX, $22;JLS	a5;De;Dj;a5:;LEAL	-1(R12), DX;Bk5;SHLL	$4, DX;ADDL	(DI)(R11*1), DX;BaE;Bjp;AwZ;Wq;Qw;MOVL	(DI)(DX*1), BX;Gm;Sw;Bic;Jv;Ab;Ah;Sr;Bc;ApH;Pn;Av;Ao;AaF;a6:;Gw;MOVW	$6, (DI)(CX*1);Bi;Gd;a7:;Ii;De;a8:;Aib;BaC;Pf;Bg;LEAL	-12(R8), BX;Ab;Ah;Am;Bfd;Aa;Cp;Ke;LEAL	-8(SI), DI;Afk;AkK;Bd;Ck;Yv;Os;LEAL	24(R8), R9;AqH;Ha;Mz;Gv;Jc;Ajk;JLS	c3;Jb;Hd;BbW;BcJ;Fy;Iy;Ag8;Bx;Fj;Af;Bm;Ag;Bc;Bv;Ff;Bb;Mu;Av;Vi;Bw;Ke;a9:;BcZ;LEAL	-12(SI), R8;AaD;Aeb;Id;Nj;aa:;Ahx;LEAL	-12(DX), R8;AdO;Bu;Kc;Av;AfV;Ev;Ai;Gd;ab:;LEAL	-8(R8), DX;Eg;Bb1;Aps;Av;Lz;Tl;Zz;Cb;Bg;SUBL	SI, R8;At9;Cn;Al5;Vw;Am0;Fj;Ab;Ah;Am;Bh;Hm;Ay;Ei;Au;AaF;Ev;Ai;ac:;Vp;Bs;Hz;Sh;Bn;ad:;Nw;Lg;Gz;ae:;Ak1;Be;Az;JGE	af;Ab;Al;Aj;Ak;Alh;Ke;Vi;Tx;Jk;Ba;Aa;af:;Ii;Jp;ag:;Ik;ah:;Be;Az;JGE	ai;AfW;Ab;Al;Aj;Ak;Alh;Ke;Vi;Tx;Jk;AaU;Ba;Aa;ai:;Bqh;Bqj;Eu;Ayn;Dc;Lm;Ams;Re;Dy;Pl;Kb;aj:;Bqk;Dy;Pl;Rg;ak:;Adb;Ik;Sv;al:;Be;Az;JGE	am;Af3;AoT;MOVL	DI, 52(SP);Ab;Al;Aj;Ak;MOVL	88(SP), CX;Alh;Ke;Acg;Ih;Jk;Zi;AhY;Ba;Aa;am:;Ck;Abz;Or;ArP;Aec;Ayo;Bpl;Fr;Uo;Mw;an:;Mr;ao:;Fr;Aap;ap:;LEAL	20(R9), R8;Bf0;Nl;BiH;Pb;aq:;BoC;AqF;AdK;CMPL	R9, $2500;Oy;Cf;Ok;Ai;Fi;Pb;ar:;MOVL	R8, 48(SP);Axu;Eq;BbT;Aps;Ty;Lz;Qc;AlZ;Cb;Bg;Aqx;Alb;Kp;Abm;Vv;ArH;In;Ab;Ah;Am;Bh;Hm;Aa;Cp;Bd;Ke;As2;Ai;Fi;as:;MOVL	R8, 96(SP);Ah6;BcZ;Sc;Bp;Adp;Nc;Bp;AgS;Ce;Qe;CMPL	R9, $83;JLE	az;Im;ADDL	$-84, R9;AgL;JLE	ay;AeT;Nm;MOVL	R10, 136(SP);MOVL	$-104, R9;Tc;at:;CMPL	R9, $7;JLE	bb;LEAL	-92(R10), R9;AgL;JHI	au;LEAL	-92(R8), R9;AeT;JCC	bz;Lk;au:;Ua;ADDL	$-117, R10;Ade;LEAL	-118(R9), R11;AeN;Ae3;BfC;Ol;CMPL	R8, $121;Sy;AeQ;Aax;Jq;av:;CMPL	R9, $113;Ag2;aw:;Af4;ADDL	$-117, R8;Sy;LEAL	-118(R10), R11;AeN;JHI	ax;Ad4;Im;Tb;ax:;Ajf;Sy;CMPL	R10, $113;Sy;Ad4;Im;Tb;ay:;ADDL	$-84, R10;Ag2;CMPL	R8, $84;Sy;AeQ;Yr;Adj;az:;CMPL	R9, $49;JLE	b1;Im;ADDL	$-63, R9;AbD;LEAL	-64(R10), R11;Oc;Ae3;AeT;AbD;CMPL	R10, $50;Oe;CMPL	R10, $73;Ag2;CMPL	R8, $73;Sy;AeQ;Aax;b0:;Cf;Aaw;Adj;b1:;Im;ADDL	$-40, R9;Ag1;CMPL	R8, $5;Aar;Adk;b2:;LEAL	-41(R10), R11;Oc;Ae3;AeT;Yy;b3:;Ajh;Sy;CMPL	R8, $50;Adx;b4:;Np;MOVL	(DX)(CX*1), DI;Sv;MOVL	DI, (DX)(CX*1);Aa8;Dx;SHLL	$4, DI;ADDL	(DX)(CX*1), DI;Cj;AaC;CMPL	CX, $126;Yx;LEAL	4(DI), CX;AaC;Cf;Pu;Cb;Bg;Br;Ab;Ah;Sr;Bc;Xy;Ff;Av;Ke;b5:;Fn;AeD;MOVW	$6, (DX)(DI*1);Sg;Ev;Bi;Gd;b6:;BfB;AbD;Ta;b7:;Lc;Asc;Cu;AgS;Bml;Eh;MOVQ	R12, 144(SP);Vm;AcR;Bpt;LEAL	-16(R10), R15;AkZ;AdI;CMPL	DI, R8;Ae0;Ne;My;b8:;AeQ;Adq;LEAL	-8(R10), DI;Cr;AdI;Amr;AbB;Ne;My;b9:;BlH;MOVL	R15, 108(SP);ADDL	$-12, R10;Dt;Afl;Ne;Wo;ba:;Sg;Ev;Ai;Gd;bb:;AeQ;AbC;Sg;Ev;Ai;Gd;bc:;Cf;Aaw;Sg;Ev;Ai;Gd;bd:;Cf;Aar;Axu;Eq;BbT;Aps;Ty;Lz;Qc;AlZ;Cb;Bg;Aqx;Alb;Kp;Abm;Vv;ArH;In;Ab;Ah;Am;Bh;Hm;Ay;Ei;Au;Ke;be:;Sg;Ev;Ai;Gd;bf:;Ik;Yi;AeV;Lc;Bcd;bg:;Be;Az;JGE	bh;BaL;Ath;BaS;Ab;Al;Aj;Ak;AaI;Alh;Ke;AaY;AdX;Lc;AdP;Xf;Bcd;MOVL	136(SP), R13;MOVL	108(SP), R15;Ba;Aa;bh:;Dc;JEQ	bi;Xo;Aym;Ua;Bim;SUBL	R12, R9;Bp;JEQ	bf;Bcd;Gf;Lc;Aau;bi:;Ai;bj:;Cf;AbK;Ai;bk:;Ck;Adt;Sg;Ev;Gd;bl:;MOVL	CX, 64(SP);AmL;Eq;Bmz;Bmo;Tl;Zz;Jj;Ej;SUBL	SI, DI;Vw;AlE;SHRQ	$5, DX;At6;Bh7;Fs;Fx;Ab;Ah;Am;Bh;Hm;Aa;Dl;AaF;AhR;Gd;bm:;ADDL	$-16, R15;bn:;Be;Az;JGE	bo;AtH;BlM;Ab;Al;Aj;Ak;Alh;Ke;AaY;AdX;Lc;Bcd;AnG;Asy;Ba;Aa;bo:;Af2;Afl;Amu;JEQ	bp;DECL	R13;Aay;Cj;Ta;bp:;Asc;Wj;Bld;AcR;Bpt;Ua;Qe;AwZ;Adu;LEAL	4(R10), R9;Qe;Bp;Ajr;Py;Jv;Gu;Ab;Ah;Sr;Aa;Cp;Bd;Ke;AaY;AdX;bq:;Kk;AeE;MOVW	$6, (DX)(R9*1);AeQ;Ag5;Bi;Md;br:;Sg;Ev;Bi;Gd;bs:;Fn;LEAL	24(DI), R9;AqH;Ha;Mz;Gv;Jc;Ajk;JLS	by;Jb;Hd;BbW;BcJ;Fy;Iy;Ag7;Bx;Fs;Af;Bm;Ag;Bc;Bv;Fu;Bb;JEQ	bt;Av;Pj;AdX;Bw;Dm;Ke;Adk;bt:;Av;Pj;AdX;Dm;Bw;Ke;Ta;bu:;Lc;Asc;Wj;Bld;Nf;Ce;AcR;Bpv;Ua;AbZ;AwZ;Adv;LEAL	4(R10), R9;Qe;Bp;Ajt;Py;Jv;Gu;Ab;Ah;Sr;Aa;Cp;Bd;Pj;Ke;AdX;bv:;Kk;AeE;MOVW	$6, (DX)(R9*1);AeQ;Aju;Sg;Ev;Bi;Gd;bw:;Ne;Bi;Md;bx:;Fq;Ae;Ad;by:;Ac;bz:;Ua;ADDL	$-63, R10;AbD;LEAL	-64(R9), R11;Oc;Ae3;Ajd;AbD;Bf6;Ag2;JMP	bs;c0:;Be;Az;JGE	c1;Ail;Ab;Al;Aj;Ak;Pj;Alh;Ke;AdX;Jr;Qh;Ba;Aa;c1:;MOVQ	·_consts+24(SB), R11;ADDL	R9, R11;AbX;AgI;Ajs;AeE;JNE	c0;Tb;c2:;Fq;Ae;Ad;c3:;Ac;c4:;Fq;Ax;Ae;Ad;c5:;Ac;Gn

TEXT ·Fn76(SB), $360-20
Dh;Dg;Dk;Ee;Fl;Jt;Jd;Dw;Gj;Ab;Al;Aj;Ak;Ao;An;Bk;Ea;Aa;a0:;As;Arv;MOVL	R8, 204(SP);Aj7;Bp;Aao;Ah4;MOVQ	R10, 272(SP);MOVL	$12, R11;Iw;Fw;a1:;ADDL	$16, R11;a2:;Blt;BaW;Dv;Jd;JGE	a3;Bl8;MOVQ	SI, 280(SP);Gj;Ab;Al;Aj;Ak;Ao;An;Bno;Bk;Acc;Aca;Bnj;AsK;Azp;Ea;Aa;a3:;Aze;BgA;LEAL	-12(R15), R15;Et;Azg;CMPL	R15, $126;Lb;BgA;LEAL	-8(R15), R15;Et;MOVQ	R15, 264(SP);Azg;Ds;Adc;AkW;LEAL	-8(R15), R8;Cm;Auj;Aa9;Tl;Zz;Dv;Bg;SUBL	SI, R15;At9;Cn;Al5;Vw;Am0;Uc;Ab;Ah;Am;Bh;Hm;Aa;As;Aft;AaP;LEAL	(R8)(DX*1), DX;BgO;Eg;Bd;MOVQ	$0, (SI)(DX*1);MOVQ	264(SP), DX;BiG;MOVL	204(SP), DX;Anz;Ao;Bk;Bnj;Vq;Azp;AcI;An;Acc;a4:;Ku;AmG;JHI	a1;a5:;AyI;Ck;Aby;Lu;BhW;Atw;LEAL	2(CX), R11;MOVWLZX	(R11)(SI*1), R11;MOVL	R11, 196(SP);MOVL	(R10)(SI*1), R12;MOVWLZX	(R9)(SI*1), R9;MOVL	R9, 192(SP);Ac5;JCC	af;AoF;MOVQ	R12, 272(SP);Bjv;BaX;Bo4;Aif;Fr;Wl;Acx;LEAL	-8(R13), DI;Cr;BmR;MOVQ	DI, 232(SP);MOVLQSX	DI, R8;MOVQ	R8, CX;Hj;Aqr;Aph;MOVLQSX	R9, R8;AuW;BbJ;ADDQ	R8, CX;LEAL	4(CX), BX;SHRQ	$5, DI;MOVQ	DI, 248(SP);BbG;So;BcY;AeD;SUBL	R9, R13;MOVL	R13, 140(SP);CMPL	BX, CX;MOVL	$-1, R12;CMOVLCS	R12, BX;CMPL	BX, R9;CMOVLHI	BX, R9;Nu;Aq7;CMOVLCS	DI, R12;CMPL	R12, $32768;JLS	a6;ADDL	$65539, R12;Bd8;AgM;AqC;AiX;Ra;Eh;Ax6;Ayb;Ce;Px;Qa;Be5;BeL;NEGQ	R12;Avv;NEGL	R12;Eh;BcW;Nx;Acs;Xc;AiU;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;Jf;Yl;Jh;a6:;Ra;Ce;Px;Qa;Wf;Sn;Qv;Bp;Abx;AgM;Sm;Oa;Ce;BcW;Gf;Acs;Xc;AiU;AfY;Px;Qa;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;Aq1;Yv;a7:;MOVLQSX	R13, R9;Ie;Ae4;a8:;BcW;a9:;Dv;Bg;Bcp;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Uu;Uj;Tm;Au;Aoa;MOVL	196(SP), R15;AcI;Gs;Yu;aa:;Xs;Auz;Ie;AuW;Bcr;Ql;Jf;Aai;Bp;JEQ	bn;MOVQ	SI, 344(SP);Bl7;Fi;AhS;Ae5;ab:;Dv;Bg;LEAL	16(R11), BX;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Rl;Uj;Tm;Gs;Nj;ac:;Adz;Nc;Ce;AcS;Agt;AlJ;Aff;Nj;ad:;Bg;Bn;ae:;MOVL	200(SP), R9;BjY;Ad3;Bnk;Ak0;Au;Ao;Acc;AdS;Kf;AfD;AcI;An;af:;Dc;Aby;Bp;Yr;MOVL	$4, R12;Vs;Jp;ag:;Aa;Akq;Kf;AfD;ah:;Bl6;AtE;Dv;Jd;JGE	ai;MOVQ	SI, 336(SP);Gj;Ab;Al;Aj;Ak;Ao;An;MOVQ	336(SP), SI;Akq;Acc;Xh;Kf;AfD;AhQ;Ea;Aa;ai:;LEAL	(CX)(R12*1), R13;Ek;ADDQ	SI, R13;AyD;MOVL	R13, 188(SP);CMPL	R13, $126;Uv;LEAL	(R12)(CX*1), R15;LEAL	1(R15), R15;Et;Ayv;Bbd;Ds;Rm;MOVQ	AX, 296(SP);AyJ;AoC;MOVQ	296(SP), AX;Kx;aj:;Dv;Bg;LEAL	16(R15), BX;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Td;Uj;Tm;An6;Ck;ArZ;Rg;ak:;Adz;An6;Vk;AcS;Agt;AlJ;Aff;Ck;al:;Au;Ao;Akq;Xh;Kf;AfD;AhQ;AzH;An8;Bbn;AcI;An;Acc;am:;Abz;Bn6;MOVQ	SI, 328(SP);LEAL	(CX)(R12*1), CX;LEAL	2(CX), CX;MOVL	160(SP), BX;AkZ;Ab;Ah;Am;Bh;Je;Aa;Ao;Bco;An;MOVQ	328(SP), SI;Akq;Acc;Xh;Kf;AfD;AhQ;AzH;An8;an:;LEAL	(R15)(R12*1), R12;LEAL	2(R12), R12;MOVQ	AX, 288(SP);AaN;MOVL	AX, 132(SP);Kb;ao:;Ku;Gr;Gr;MOVL	R15, 132(SP);Gr;ap:;Ah3;MOVQ	DI, 272(SP);Aso;LEAL	1(R11), AX;Asl;Lp;AwJ;JCC	az;Atb;BaZ;BlO;AvJ;Awm;Bfg;Awl;AdG;CMOVLHI	AX, R10;MOVL	R10, 148(SP);Vl;AcR;Aia;Ck;Aaq;Cu;AeY;Atp;LEAL	-8(DI), R11;Eu;BmT;MOVQ	R11, 224(SP);MOVLQSX	R11, BX;BcT;Ar1;Bd3;AoZ;BbL;MOVQ	CX, 256(SP);MOVLQSX	R10, BX;AvR;AmR;SHRQ	$5, R11;MOVQ	R11, 248(SP);BbK;ADDQ	CX, R11;MOVQ	R11, 240(SP);Amb;Bpk;MOVL	DI, 144(SP);CMPL	R9, BX;BiE;CMOVLCS	R13, R9;AmG;Awk;Qm;Qy;CMOVLCS	R11, R9;CMPL	R9, $32768;AgW;AqC;AiX;Ra;LEAL	65539(R12), R11;Bd7;AeV;Ce;Px;Qa;Eu;Ax5;Aya;Wf;Sn;Qv;Sm;Oa;Ce;AcJ;Gf;AdF;Al2;BSRQ	R11, R9;Sn;Qv;Sm;Oa;Gf;Hj;AiW;CMPL	R9, R13;Up;Pb;aq:;LEAL	-1(R12), R11;Eu;Ax5;Aya;BSRQ	R11, R11;ADDQ	$-32, R11;NEGQ	R11;Dc;Oy;Ra;ADDL	$-32, R11;Aqi;Eu;AcJ;Js;AdF;Al2;Ce;Px;Qa;Wf;Sn;Qv;Sm;Oa;Gf;Hj;AiW;AmB;Wt;ar:;MOVLQSX	DI, R9;BeQ;Md;as:;Dv;Aa;Bg;Agd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Nm;Uj;Tm;Bl;Oh;at:;Xs;Auz;Ie;AuW;Bcr;Kh;Jf;Aai;Bp;JEQ	bj;MOVQ	SI, 320(SP);AtU;Fi;AkC;Oi;au:;ArK;Aa;Jv;Fs;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Oh;av:;AoV;Dv;Aa;Bg;LEAL	16(R10), BX;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Ti;Uj;Tm;Gs;Mx;aw:;Adz;Iz;Ce;AcS;Agt;AlJ;Aff;ax:;MOVL	152(SP), AX;Az6;ay:;MOVL	200(SP), R9;Qi;Ad3;Bnj;Bbk;Xh;AsN;AzH;AnY;Lv;AdY;AcI;An;Acc;Hz;Ao;az:;AoA;Bo4;LEAL	(R11)(DI*1), R10;BpP;LEAL	12(AX), AX;He;Bsx;BpP;LEAL	8(AX), AX;He;Bsx;BpQ;AjV;Eu;MOVL	132(SP), R15;MOVL	R15, (SI)(R11*1);Dt;MOVL	R13, (SI)(R10*1);Ra;Lm;Aa;AdS;Kf;AfD;b0:;AeO;JLS	ad;Bpn;b1:;BaP;Dv;Jd;JGE	b2;MOVQ	SI, 312(SP);Gj;Ab;Al;Aj;Ak;An;MOVQ	312(SP), SI;Acc;Kf;Azm;Ea;Aa;b2:;Ah3;Qf;LEAL	1(R9), R12;Aze;MOVL	(SI)(DI*1), R15;Aje;JCC	bc;MOVQ	DI, 272(SP);BeJ;BfN;Nx;Bfh;Amz;BiN;CMOVLHI	R12, R13;Ba5;Ao4;Bo5;Ba9;Ds;Ae0;Fr;AeZ;MOVL	R15, 68(SP);LEAL	-8(R15), R9;Ce;MOVQ	(SI)(R9*1), R9;MOVQ	R9, 216(SP);At8;Ph;Bo7;AtB;BbJ;MOVQ	CX, 256(SP);MOVLQSX	R13, BX;AvR;LEAL	4(BX), AX;SHRQ	$5, R9;MOVQ	R9, 248(SP);MOVLQSX	R9, R9;Ai4;MOVQ	R9, 240(SP);AeE;SUBL	R11, R15;Ao8;CMPL	AX, BX;ArX;CMOVLCS	DI, AX;Amn;CMOVLHI	AX, R11;AfQ;Ajb;CMOVLCS	R9, DI;Bfw;JLS	b3;AvB;Bd5;Sv;LEAL	65539(R11), R9;AiX;Ra;Cr;Ahf;Ahg;Ce;Px;Qa;Ai9;AcV;AeB;AcU;Zx;Cr;Av;Cj;Ph;Aqu;BSRQ	R9, DI;AcV;AeB;AcU;Zx;Cj;Kd;Agv;Amr;Sy;Wm;b3:;LEAL	-1(R11), R9;Ce;Px;Qa;Wf;Sn;Qv;Bp;Pu;Sv;Sm;Oa;Ce;Av;Gf;Ph;Aqu;Cr;Ahf;Ahg;Ai9;AcV;AeB;AcU;Zx;Cj;Kd;Agv;AwO;Yx;b4:;MOVLQSX	R15, DI;ADDQ	AX, DI;Aat;b5:;Dv;Aa;Bg;MOVQ	216(SP), CX;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ei;Bb;Yy;Aqa;Anh;Bl;Wn;b6:;Xs;Auz;Ie;AuW;Bcr;Mj;Jf;Aai;Bp;Aar;MOVQ	SI, 304(SP);Ail;Fi;AfK;Wo;b7:;ArK;Jv;Uc;Ab;Ah;Sr;Aa;As;Bd;Ea;Bl;Wn;b8:;AtT;MOVL	CX, 196(SP);Dv;Bg;LEAL	16(R13), BX;Qd;Ab;Ah;Am;Ij;Bo;Ay;Cd;Ug;Bb;Rp;Uj;Tm;Gs;Hi;b9:;Adz;Jk;Ce;AcS;Agt;AlJ;Aff;ba:;Azt;AsO;bb:;Kf;Asx;Atz;Bnk;Ak0;An;Azm;Acz;Xo;AoD;Ko;Aa;Acc;bc:;Bsq;SHLL	$4, R9;LEAL	(R9)(R15*1), DI;LEAL	(R9)(R15*1), R12;LEAL	8(R12), R12;Eh;MOVQ	$0, (SI)(R12*1);LEAL	(R9)(R15*1), R9;AmW;Ce;MOVL	$0, (SI)(R9*1);Cr;MOVL	$127, (SI)(DI*1);AeV;Wv;Kv;bd:;MOVL	204(SP), R9;Azi;Axx;AaZ;Hz;Pq;Hq;Ta;be:;Gy;Gl;Au;Ze;Auy;Auu;Ab;Ah;Am;Bh;Hm;Aa;As;Jt;Acc;Kf;AaH;AhW;MOVQ	256(SP), DI;bf:;LEAL	-8(DI), R9;Ce;Auv;AgC;Ek;SHLQ	$5, R13;ORQ	R13, R11;MOVQ	R11, (SI)(R9*1);AoJ;Gj;Ay;Wn;bg:;Be;Az;JGE	bh;MOVL	R11, 176(SP);Au;Ab;Al;Aj;Ak;Ay;MOVQ	304(SP), SI;Aln;Jr;Mj;BjS;AfK;Ba;bh:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	bg;Adj;bi:;MOVL	204(SP), R9;Azi;Axx;AaZ;Hz;Hq;Ig;bj:;Gy;Gl;Au;BjE;Auy;AiB;Ab;Ah;Am;Bh;Hm;Aa;As;Jt;MOVL	148(SP), AX;Acc;Kh;AnY;Auz;bk:;LEAL	-8(R9), R11;Eu;MOVQ	224(SP), R12;Be2;Dt;Aqt;ORQ	R10, R12;MOVQ	R12, (SI)(R11*1);Gj;Zl;Ay;Oh;bl:;Be;Az;JGE	bm;Aic;Au;Ab;Al;Aj;Ak;Ay;MOVQ	320(SP), SI;Aln;Fm;Kh;Akx;AkC;Ba;bm:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	bl;Aau;bn:;Gy;Gl;Au;Azy;Auy;Abd;Ab;Ah;Am;Bh;Hm;Aa;As;Jt;Aoa;Mk;MOVL	196(SP), R15;Aln;bo:;Axw;Ce;MOVQ	232(SP), R10;Av1;Eu;Bo8;ORQ	R11, R10;Btw;bp:;Gj;Ea;Nj;bq:;Be;Az;JGE	br;Aid;Au;Ab;Al;Aj;Ak;Ay;MOVQ	344(SP), SI;Aln;AsI;Ql;Aom;AhS;Ba;br:;Ww;Ek;Xa;Wx;Et;Wz;Jg;Qy;JHI	bq;My

TEXT ·Fn86(SB), $136-28
Dh;Dg;Dk;Ee;Fl;Bd;Az;Dw;Ab;Al;Aj;Ak;Ao;Bk;Ba;Aa;a0:;As;AkB;Aea;Axo;Aed;Ahc;Ays;Jy;Lj;LEAL	7(DI), R9;Ays;Jy;Pw;Lu;Bdl;AaA;AoO;De;Fi;JMP	cn;a1:;Cr;Qb;Ck;La;AbN;BoK;De;Hh;a2:;Ai;a3:;Vp;Li;Aaf;Hz;Cx;Bn;a4:;Ao;Bq;Ge;Dq;a5:;BaC;Be;Az;JGE	a6;AuZ;Ab;Al;Aj;Ak;Ao;AhV;Aul;Dq;Ba;Aa;a6:;AbM;Hu;At;AdB;Ez;Ep;Es;Ae1;Eo;Aq;Aiq;Zr;Fh;Kt;Pd;Ft;Br;Bw;Ch;Du;Ci;Aa;Db;Aw;Zj;AdH;En;Bfy;Rk;ArA;ADDQ	CX, DI;Cy;Fv;Ej;Fp;Qz;Adh;Fo;Ct;Air;Agk;AcN;Yh;Nl;Zu;Ar;Ai;Ch;Ap;Ci;Aa;As;Wa;Lp;En;Awv;Lb;Bq;Bkm;Dq;Cg;a7:;Ah8;Beq;Mu;Bg0;AgL;JLS	a8;CMPL	DI, $4;Mu;Dd;Rb;a8:;AdA;AeI;At;AaB;Ez;Ep;Es;JLS	ac;Eo;Aq;Jl;Er;Iv;Fa;Kc;Ar;Ai;Ch;Ap;Ci;Aa;As;Bd;Ao;Dq;Ge;Hh;a9:;Bq;Ai;Dq;Cg;aa:;Bq;Bkm;Dq;Cg;ab:;Ef;Ax;Ae;Ad;ac:;Ac;ad:;Dr;Dm;Ae;Ad;ae:;Ac;af:;Dr;Ae;Ad;ag:;Ac;ah:;Vk;AbT;Jy;Sx;AxK;AbS;Ms;JEQ	br;AxM;AdC;Ms;Yo;Ai;Cg;ai:;AmV;AbS;Cv;Re;Ai;Cg;aj:;BhQ;AdC;Cv;Uo;Ai;Cg;ak:;AxU;AdC;Cv;Yp;Ai;Cg;al:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p5·Fn88(SB);Bo;Bc;Ff;Dq;Nd;Av;Df;Cg;am:;AmT;BdA;LEAL	-1(R8), R9;MOVB	$0, (SI)(R9*1);AxP;LEAL	12(CX), R11;AvY;Ak9;Rq;MOVBLZX	(SI)(R10*1), SI;Aeu;Jc;Bge;JLS	cl;Jb;Al0;BmA;BnH;Fh;Mt;Aha;AtQ;At0;Ar;Br;Ch;Ap;Ci;Aa;Db;Bd;Ng;Vu;MOVQ	DI, 104(SP);Bhs;Bl2;Jk;LEAL	-1(R9), R10;AoU;LEAL	8(SI), R11;Aif;Mw;an:;Ar;Av;Aw;Bi;Ch;Ap;Ci;Aa;Db;Bd;Ng;Wa;Le;Jk;Xk;Mk;ao:;Be;Az;JGE	ap;AuL;Ab;Al;Aj;Ak;Auk;Ng;Wa;Le;Jk;Xk;Mk;Ba;Aa;ap:;MOVL	(CX)(DI*1), R12;AwQ;Aap;El;Wt;Ig;aq:;Cb;Bg;In;Hq;Ht;Ab;Ah;Am;Bh;CALL Fn87(SB);Fe;Ay;Cd;Lx;Bb;JEQ	bm;Wa;Anx;CMPL	AX, $2;Up;Au;Xk;Mk;Aim;Bq;Cq;Ng;Le;Jk;Pb;ar:;AfS;Jw;JCC	at;Au;Xk;Mk;Aim;Bq;Cq;Ng;Le;Jk;as:;CMPL	R12, $125;Ol;Ky;at:;CMPL	R9, $44;AbH;Au;Jk;Xk;Mk;Bq;Cq;Ng;Le;Ri;au:;CMPL	R9, $61;Adt;Au;Jk;Xk;Mk;Bq;Cq;Ng;Le;av:;LEAQ	(R8)(CX*1), R12;BbF;AbQ;AiK;AiH;AmK;AjJ;AiF;Bd4;BmD;MOVQ	8(R13)(R12*1), DX;Fy;Wi;Afe;Bx;In;Ch;Bm;Ci;Bc;Pn;Bb;Ads;ApH;AcF;MOVL	(DI)(R8*1), R9;LEAL	-8232(R9), R10;Ac3;JCS	b1;Aji;Adg;Bp;Ti;Bl;Mx;aw:;Pf;Hk;Av;Hy;Gf;Ab;Ah;Am;Hv;Bo;Ay;Alo;Ly;Bb;AlV;Rs;Lz;Aa7;AcF;ax:;Bb;Yr;Nc;Qx;Cy;Bj;Zv;ApQ;Fb;JLS	ch;ApK;Ct;Apv;Km;Bf;Gx;Abz;JMP	cg;ay:;Vt;Bi;Cg;az:;Vt;Bi;Cg;b0:;Av;Ni;Mq;Gs;My;b1:;Aw;BhX;Qx;Cy;Bj;Zv;ApQ;Fb;JLS	cf;ApK;Ct;Apv;Km;Iv;Ac9;Afd;Ak2;Ar;Av;Bi;Ch;Ap;Ci;Aa;Ip;Aor;DECL	CX;Aw;Kd;Ab;Ah;Am;Bh;CALL Fn87(SB);Fe;Do;Fg;Hb;Bb;JEQ	bj;Zp;Brn;CMPL	R10, $90;JGT	b8;ADDL	$-33, R10;BbI;CMPQ	R10, $30;JHI	b7;LEAQ ·Fn86_jt2011(SB), AX;JMP (AX)(R10*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03C864E4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFC379B1B;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1C3C5B16;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE3C3A4E9;JMP b7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1C429341;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE3BD6CBE;JMP b6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0912B97C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF6ED4683;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0E3D31D4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF1C2CE2B;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x187833AB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE787CC54;JMP b5;b2:;Ho;Kr;Cy;Fv;AiL;ApR;Qz;JLS	cd;ApL;Ct;Aue;Agk;Bf;Gx;JNE	cc;Vy;Iu;Aw;Bi;Ch;Du;Ci;Aa;Hg;Ot;Il;Dz;Bf3;AlV;Rs;My;b3:;Ho;Kr;Cy;Fv;AiL;ApR;Qz;JLS	cb;ApL;Ct;Aue;Agk;Bf;Gx;AjO;Vy;Iu;Aw;Bi;Ch;Du;Ci;Aa;Hg;Ot;Il;Dz;Ajh;AiT;Rs;My;b4:;Ho;Kr;Cy;Fv;AiL;ApR;Qz;JLS	c9;ApL;Ct;Aue;Agk;Bf;Gx;AbL;Vy;Iu;Aw;Bi;Ch;Du;Ci;Aa;Hg;Ot;Il;Dz;Aak;AiT;Rs;My;b5:;Ho;Kr;Cy;Fv;AiL;ApR;Qz;JLS	c7;ApL;Ct;Aue;Agk;Bf;Gx;JNE	c6;Vy;Iu;Aw;Bi;Ch;Du;Ci;Aa;Hg;Ot;Il;Ai1;Dz;Ye;Avh;Rs;My;b6:;Iu;Abi;Ags;Gs;My;b7:;Iu;Bq;Bi;Dq;Cg;b8:;CMPL	R10, $95;JLE	bg;CMPL	R10, $96;Rp;Iu;Abi;Ags;Gs;My;b9:;CMPL	R10, $105;Aax;Ho;Kr;Cy;Fv;AiL;ApR;Qz;JLS	c5;ApL;Ct;Aue;Agk;Bf;Gx;Afc;Vy;Iu;Aw;Bi;Ch;Du;Ci;Aa;As;Wa;Cw;Dz;BfZ;Aaw;Le;Di;At;Ka;Cs;Da;Co;JLS	c3;Cz;Aq;Ia;Hs;Bf;Dp;Ag8;Ar;Aw;Bi;Ch;Ap;Ci;Aa;As;Wa;Om;AgE;JLS	ba;AgF;Avh;Rs;Ta;ba:;Lu;Bef;AlM;AqE;AbT;Bd0;Acr;Bec;AgC;Aqk;Bgu;Ayy;Amk;Al4;AcY;bb:;Bd;Bu;AbC;BiF;Adk;bc:;Gs;MOVQ	BX, R9;Cq;Cn;AuN;My;bd:;Dq;Dn;Bi;Cg;be:;AwH;Adr;Iu;Abi;Ags;Gs;My;bf:;Iu;Bq;Bi;Dq;Cg;bg:;CMPL	R10, $91;Ag4;Iu;Abi;Ags;Gs;My;bh:;CMPL	R10, $94;AbJ;Iu;Abi;Ags;Gs;My;bi:;Iu;Bq;Bi;Dq;Cg;bj:;Iu;Ot;Ags;Gs;My;bk:;Av;Dq;Ax;Bi;Cg;bl:;Au;Bq;Bi;Dq;Cg;bm:;Au;Ags;Kq;Ot;Gs;bn:;Bu;Ag6;Akc;Ayk;Gh;JCC	bo;Dn;Dy;Dq;Cg;bo:;Lh;Ama;Ayk;Aaj;JEQ	bp;Dq;Dn;Ai;Cg;bp:;Aj3;Amp;Ajr;Dq;Dn;Ai;Cg;bq:;Ao;Dn;br:;Cb;Bg;Br;Ab;Ah;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn89(SB);Bo;Bc;Ff;Dq;Nd;Av;Df;Cg;bs:;Dn;Dy;Dq;Cg;bt:;Dm;Dy;Wa;bu:;MOVL	CX, 64(SP);Be;Az;JGE	bv;AuZ;Ab;Al;Aj;Ak;AhR;Aul;Wa;Ba;Aa;bv:;BoD;ADDL	CX, R8;ADDQ	SI, R8;BiB;Anx;Abs;Adx;Le;Di;At;Ew;Cs;Da;Co;JLS	c1;Cz;Aq;Ia;Hs;Bf;Dp;JNE	c0;Ar;Aw;Bi;Ch;Ap;Ci;Aa;As;Hf;Na;Adb;JNE	bt;MOVQ	104(SP), DX;Ask;AgE;JLS	bw;AgF;SETCS	CL;AbV;JMP	bx;bw:;Gz;Al3;Lu;Avs;Ai8;AlM;AeG;Pg;AlY;ORL	R8, R9;Bgw;Pg;Amk;Al4;AcY;Dy;bx:;Cf;Ajv;Dq;Dm;Bi;Cg;by:;Gs;Zt;Kq;Nz;My;bz:;Dq;Bi;Cg;c0:;Bt;Ae;Ad;c1:;Ac;c2:;Bt;Ae;Ad;c3:;Ac;c4:;Ae;Ad;c5:;Ac;c6:;Ae;Ad;c7:;Ac;c8:;Ae;Ad;c9:;Ac;ca:;Ae;Ad;cb:;Ac;cc:;Ae;Ad;cd:;Ac;ce:;Ax;Ae;Ad;cf:;Ac;cg:;Ae;Ad;ch:;Ac;ci:;Io;Ae;Ad;cj:;Ac;ck:;Gk;Ae;Ad;cl:;Ac;cm:;AtZ;Aii;MOVQ	(R13), SI;Br;Ai;Bdb;Ch;Ap;Ci;Aa;As;Bd;AaY;Ac2;AiS;AyA;Vi;Ck;Ic;Bix;Lq;ANDL	DI, R11;ORL	R11, DX;AkO;XORL	$1, DX;AhU;ORL	DI, DX;Ao;Bk;Dq;Zp;Zf;cn:;Ad2;AkR;Be;Az;JGE	co;Bdp;Ab;Al;Aj;Ak;Ao;Aci;BmZ;Bk;Dq;Zp;Zf;Ts;Ba;Aa;co:;Bjy;CMPL	R12, $122;JLE	cp;Vn;ADDL	$-123, R12;JEQ	ct;Aq4;AjP;JMP	ct;cp:;Vn;ADDL	$-60, R12;JEQ	ct;St;JEQ	cq;Aq4;JEQ	ct;Fr;JEQ	ct;CMPL	R13, $38;JEQ	ct;cq:;Fr;JNE	cr;Iw;Oj;cr:;Cb;Bg;Hy;Vo;Ab;Ah;Am;Hv;Bo;Ay;Cd;Ei;Bb;Ic;Gi;Au;Ao;Aci;Dq;Zp;Zf;Ts;AfU;Bk;cs:;LEAQ	(SI)(R10*1), R13;Ala;Wy;AnE;Aev;Aeo;Axe;JLS	cv;Aen;Al1;MOVQ	(R15)(R13*1), BX;BnK;Bdv;Ari;JEQ	cm;JMP	cu;ct:;AmT;MOVW	$7, (SI)(R9*1);Uk;JCC	ah;Bi;Cg;cu:;Mn;AcK;Ae;Ad;cv:;Ac;Gn

TEXT ·Fn95(SB), $120-28
Dh;Dg;Dk;Ee;Fl;Ov;Beh;Dw;Ma;Ab;Al;Aj;Ak;Ao;An;Bk;AuJ;Aa;a0:;Bnt;Bg3;MOVBLZX	(R12)(R11*1), R12;St;Yq;Xo;Bof;MOVL	(R12)(R11*1), R13;CMPL	R13, $94;JLE	ag;Af0;ADDL	$-95, R13;Rk;AxY;Bh8;Cc;AjX;Cs;Da;Pt;JLS	cv;Cz;Ca;AcD;Alx;Aez;Um;JNE	cu;AtZ;Ar;Br;Ai;Aad;Ap;Aae;Aa;As;Ir;Bhu;Tk;Ov;Bp;Hx;AcC;Hn;a1:;Pl;Ahm;BTL	$2, R12;JCS	a2;AcC;Cg;a2:;AcC;LEAL	5(R13), R15;Ayv;AgJ;Sw;a3:;LEAL	7(R13), R11;Ahl;Oc;Aao;a4:;Aw;AjT;Fk;At;AjX;Cs;Da;Co;JLS	ct;Cz;Aq;Ia;Hs;Hl;Gc;Ln;Aeb;Bx;Aad;Bm;Aae;Aa;Db;Bd;Ge;JMP	c8;a5:;Ao;Gw;MOVW	$7, (SI)(CX*1);AjQ;Am3;Gv;Cl;Cx;Bn;a6:;Ao;Gw;MOVW	$5, (SI)(CX*1);BeX;Ayg;AjQ;Am3;Gv;Cl;Cx;Bn;a7:;Wh;Rc;CMPL	R15, $126;Wr;AxY;Bh8;Cc;AjX;Cs;Da;Pt;JLS	c6;Cz;Ca;AcD;Alx;Aez;Um;JNE	c5;AtZ;Ar;Br;Ai;Aad;Ap;Aae;Aa;As;Ir;Bhu;Tk;Ov;Bp;Ll;AcC;Rf;a8:;Pl;Ahm;BTL	$2, R12;JCS	a9;AcC;If;a9:;AcC;LEAL	10(R13), R15;Ayv;AgJ;Aby;aa:;LEAL	11(R13), R11;Ahl;Oc;Ym;ab:;Aw;AjT;Fk;At;AjX;Cs;Da;Co;JLS	c4;Cz;Aq;Ia;Hs;Hl;Gc;JNE	c3;Aeb;Bx;Aad;Bm;Aae;Aa;Db;Bd;Ge;Aau;ac:;Ao;Gw;MOVW	$11, (SI)(CX*1);AjQ;Am3;Gv;Cl;Cx;Bn;ad:;Ao;Gw;MOVW	$10, (SI)(CX*1);BeX;Ayg;AjQ;Am3;Gv;Cl;Cx;Bn;ae:;Ai;Gt;af:;LEAQ	-1(R10), DX;Bg;LEAL	1(BX), DX;Br;Df;MOVL	$96, SI;MOVL	$2, R8;MOVL	$3, R9;Ab;Ah;Am;Bh;Is;Si;Ak8;CALL Fn96(SB);MOVLQSX 32(SP), AX;Cx;Bn;ag:;CMPL	R13, $36;Mv;CMPL	R13, $42;Tf;AxY;Bh8;Cc;AjX;Cs;Da;Pt;JLS	bh;Cz;Ca;AcD;Alx;Aez;Um;AbI;AtZ;Ar;Br;Ai;Aad;Ap;Aae;Aa;As;Ir;Bhu;Tk;Ov;Bp;Pw;AcC;Og;ah:;Pl;Ahm;BTL	$2, R12;JCS	ai;AcC;Uq;ai:;AcC;LEAL	4(R13), R15;Ayv;AgJ;Sx;aj:;LEAL	6(R13), R11;Ahl;Oc;Yp;ak:;Aw;AjT;Fk;At;AjX;Cs;Da;Co;JLS	bf;Cz;Aq;Ia;Hs;Hl;Gc;Aax;Aeb;Bx;Aad;Bm;Aae;Aa;Db;Bd;Ge;Pb;al:;Ao;Gw;MOVW	$6, (SI)(CX*1);AjQ;Am3;Gv;Cl;Cx;Bn;am:;Ao;Gw;BdB;BeX;Ayg;AjQ;Am3;Gv;Cl;Cx;Bn;an:;Ai;Gt;ao:;LEAQ	-1(R10), DX;Bg;LEAL	2(BX), DX;Br;Df;MOVL	$36, SI;MOVL	$12, R8;MOVL	$13, R9;Ab;Ah;Am;Bh;Is;Si;Ak8;CALL Fn96(SB);MOVLQSX 32(SP), AX;Cx;Bn;ap:;Gw;MOVW	$0, (R11)(CX*1);Gv;Cl;Cx;Bn;aq:;Gv;Hz;Cx;Bn;ar:;Ais;Aw;Ai;Mp;Aad;Ap;Aae;Aa;Db;Bd;Bac;Wk;as:;MOVL	DX, 84(SP);Be;Az;JGE	at;ApY;Ab;Al;Aj;Ak;Apx;Bac;Ba;Aa;at:;Aes;AdH;CMPL	DI, $42;AbH;AaY;AmY;Cc;Ew;Cs;Da;Pt;AjH;Cz;Ca;AcD;Zs;Bf;Dp;Up;Aas;au:;Bej;Aaq;Aww;Ti;av:;Kd;Mx;aw:;Fn;Art;AeH;Cc;Ew;Cs;Da;Pt;Ae3;Cz;Ca;AcD;Zs;Fy;Dp;Adq;Af9;Fs;Mp;Aad;Bm;Aae;Bc;Bv;Ff;Bac;Oq;Av;Cq;Aes;ax:;Apn;AxR;Am7;Bp;Yw;LEAL	6(R8), R9;Am7;Jy;Rp;ay:;Ajm;Aoy;Big;BiV;Ck;Adf;Kd;Jq;az:;AqY;Aql;Nn;AqZ;AiS;Gi;ORL	SI, DI;b0:;BgN;Bga;JCS	b2;BgU;Bgb;JCC	b1;Eq;Bmt;BTQ	SI, R9;JCS	b2;b1:;Bel;Awz;Avg;AdE;Mc;b2:;Ge;b3:;LEAL	6(R8), SI;Afg;Abt;Ro;Ax3;Afg;Dd;Ro;Bh6;Afg;NOTL	SI;ORL	DX, SI;BdP;Jx;JCS	b7;b4:;Ck;Pu;Ai;Abh;Gt;b5:;Cv;AbA;Bh5;Am5;Cv;Yy;ArE;Am5;Ms;AbA;Ai;Abh;Gt;b6:;Lw;Qw;MOVW	$4, (CX)(DX*1);Ud;Eg;Am6;ORL	$4, SI;Am4;Ji;b7:;Lw;Qw;MOVW	$6, (CX)(DX*1);Ud;Eg;Am6;BeY;Am4;Li;Cl;Cx;Bn;b8:;Bi;Abh;Gt;b9:;Li;Bl;Cx;Bn;ba:;Bt;Ae;Ad;bb:;Ac;bc:;Bt;Ae;Ad;bd:;Ac;be:;Bt;Ax;Ae;Ad;bf:;Ac;bg:;Bt;Bq;Ae;Ad;bh:;Ac;bi:;Ais;Aw;Ai;Mp;Aad;Ap;Aae;Aa;Db;Bd;Aos;Wk;bj:;Blb;Be;Az;JGE	bk;ApY;Ab;Al;Aj;Ak;Apx;Aos;Ba;Aa;bk:;Aes;AdH;CMPL	DI, $126;Adt;AaY;AmY;Cc;Ew;Cs;Da;Pt;JLS	c2;Cz;Ca;AcD;Zs;Bf;Dp;JEQ	bi;JMP	c1;bl:;Bej;JEQ	bm;Aww;AbK;bm:;Kd;Ae4;bn:;Fn;Art;AeH;Cc;Ew;Cs;Da;Pt;JLS	c0;Cz;Ca;AcD;Zs;Fy;Dp;Adx;Af9;Fs;Mp;Aad;Bm;Aae;Bc;Bv;Ff;Aos;Oq;Av;Cq;Aes;bo:;Apn;LEAL	10(R8), R9;Am7;Bp;Afa;LEAL	11(R8), R9;Am7;Jy;Rp;bp:;Ajm;Aoy;Big;BiV;Ck;Ajr;Kd;AgX;bq:;AqY;Aql;Nn;AqZ;AiS;Gi;ORL	SI, DI;br:;BgN;Bga;JCS	bt;BgU;Bgb;JCC	bs;Eq;Bmt;BTQ	SI, R9;JCS	bt;bs:;Bel;Awz;Avg;AdE;Adk;bt:;Ge;bu:;LEAL	11(R8), SI;Afg;Abt;Adv;Ax3;Afg;Dd;Adv;Bh6;Afg;NOTL	SI;ORL	DX, SI;BdP;Jx;JCS	by;bv:;Ck;Aju;Ai;Abh;Gt;bw:;Cv;JEQ	bx;Bh5;Am5;Cv;Ag7;ArE;Am5;Ms;JEQ	bx;Ai;Abh;Gt;bx:;Lw;Qw;MOVW	$10, (CX)(DX*1);Ud;Eg;Am6;ORL	$4, SI;Am4;Ji;by:;Lw;Qw;MOVW	$11, (CX)(DX*1);Ud;Eg;Am6;BeY;Am4;Li;Cl;Cx;Bn;bz:;Bt;Ae;Ad;c0:;Ac;c1:;Bt;Ae;Ad;c2:;Ac;c3:;Bt;Ax;Ae;Ad;c4:;Ac;c5:;Bt;Bq;Ae;Ad;c6:;Ac;c7:;Ais;Aw;Ai;Mp;Aad;Ap;Aae;Aa;Db;Bd;AhX;Wk;c8:;Blc;Be;Az;JGE	c9;ApY;Ab;Al;Aj;Ak;Apx;AhX;Ba;Aa;c9:;Aes;AdH;CMPL	DI, $95;AjO;AaY;AmY;Cc;Ew;Cs;Da;Pt;JLS	cr;Cz;Ca;AcD;Zs;Bf;Dp;JEQ	c7;JMP	cq;ca:;Bej;JEQ	cb;Aww;JNE	cc;cb:;Kd;AgY;cc:;Fn;Art;AeH;Cc;Ew;Cs;Da;Pt;JLS	cp;Cz;Ca;AcD;Zs;Fy;Dp;JNE	co;Af9;Fs;Mp;Aad;Bm;Aae;Bc;Bv;Ff;AhX;Oq;Av;Cq;Aes;cd:;Apn;LEAL	5(R8), R9;Am7;Bp;Afd;LEAL	7(R8), R9;Am7;Jy;Rp;ce:;Ajm;Aoy;Big;BiV;Ck;JEQ	cf;Kd;JMP	cg;cf:;AqY;Aql;Nn;AqZ;AiS;Gi;ORL	SI, DI;cg:;BgN;Bga;JCS	ci;BgU;Bgb;JCC	ch;Eq;Bmt;BTQ	SI, R9;JCS	ci;ch:;Bel;Awz;Avg;AdE;Pv;ci:;Ge;cj:;LEAL	7(R8), SI;Afg;Abt;Aha;Ax3;Afg;Dd;Aha;Bh6;Afg;NOTL	SI;ORL	DX, SI;BdP;Jx;JCS	cn;ck:;Ck;JEQ	cl;Ai;Abh;Gt;cl:;Cv;JEQ	cm;Bh5;Am5;Cv;JNE	cm;ArE;Am5;Ms;JEQ	cm;Ai;Abh;Gt;cm:;Lw;Qw;MOVW	$5, (CX)(DX*1);Ud;Eg;Am6;ORL	$4, SI;Am4;Ji;cn:;Lw;Qw;MOVW	$7, (CX)(DX*1);Ud;Eg;Am6;BeY;Am4;Li;Cl;Cx;Bn;co:;Bt;Ae;Ad;cp:;Ac;cq:;Bt;Ae;Ad;cr:;Ac;cs:;Bt;Ax;Ae;Ad;ct:;Ac;cu:;Bt;Bq;Ae;Ad;cv:;Ac;Gn

// gcasmABI0Keep: asm references forcing ABI0 wrappers for the
// pure-Go fallback fns, so cross-chunk direct CALLs link.
TEXT ·gcasmABI0Keep(SB), NOSPLIT, $0-0
JMP ·Fn256(SB)

TEXT ·Fn105_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn105(SB), AX;Aqb;Bn
TEXT ·Fn197_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn197(SB), AX;Aqb;Bn
TEXT ·Fn363_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn363(SB), AX;Aqb;Bn
TEXT ·Fn373_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn373(SB), AX;Aqb;Bn
TEXT ·Fn403_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn403(SB), AX;Aqb;Bn
TEXT ·Fn86_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn86(SB), AX;Aqb;Bn
