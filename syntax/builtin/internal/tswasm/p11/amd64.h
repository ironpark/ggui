#define Aa XORL	DX, DX
#define Aa0 MOVL	$42, BX
#define Aa1 MOVL	$43, BX
#define Aa2 MOVL	$44, BX
#define Aa3 MOVL	$45, BX
#define Aa4 MOVL	$46, BX
#define Aa5 MOVL	$73, BX
#define Aa6 MOVL	$87, BX
#define Aa7 MOVL	(CX)(DI*1), CX
#define Aa8 MOVL	(DX)(R11*1), R11
#define Aa9 MOVL	(DX)(R12*1), R12
#define AaA JCC	fd
#define AaB JCS	f5
#define AaC JEQ	a1
#define AaD JEQ	f5
#define AaE JMP	ay
#define AaF JMP	cs
#define AaG JMP	eb
#define AaH JNE	ac
#define AaI JNE	dc
#define AaJ JNE	hh
#define AaK LEAL	(AX)(R12*8), CX
#define AaL LEAL	(R13)(R12*8), R15
#define AaM LEAL	-48(DI), R8
#define AaN LEAL	-48(R9), R8
#define AaO LEAL	28(DI), R10
#define AaP LEAL	8(CX), R11
#define AaQ LEAQ	-1(R8), BX
#define AaR MOVBLZX	(SI)(R10*1), R11
#define AaS MOVBLZX	(SI)(R8*1), R10
#define AaT MOVBLZX	(SI)(R8*1), R8
#define AaU MOVBLZX	(SI)(R9*1), R9
#define AaV MOVBLZX	R9B, R9
#define AaW MOVL	$1804800, R10
#define AaX MOVL	$1804801, R10
#define AaY MOVL	$28, BX
#define AaZ MOVL	$36, BX
#define Aaa MOVL	R9, SI
#define Aab MOVQ	(SI)(R8*1), R9
#define Aac MOVQ	168(SI), R8
#define Aad MOVQ	32(AX), R9
#define Aae MOVQ	32(DX), R9
#define Aaf MOVQ	720(SP), DX
#define Aag MOVQ	768(SP), R11
#define Aah MOVQ	8(SI)(R11*1), DX
#define Aai MOVQ	8(SI)(R9*1), SI
#define Aaj MOVQ	DI, R8
#define Aak MOVQ	R15, AX
#define Aal MOVWLZX	(R10)(R13*1), R13
#define Aam ADDL	$-97, DI
#define Aan ADDQ	DX, DI
#define Aao ANDL	$1, R8
#define Aap ANDL	$1, R9
#define Aaq BTL	$0, R15
#define Aar CMPL	CX, R10
#define Aas CMPL	DI, $104
#define Aat CMPL	DI, $47
#define Aau CMPL	R13, R11
#define Aav CMPL	R8, $105
#define Aaw CMPL	R8, $110
#define Aax CMPL	R8, $92
#define Aay DECL	R11
#define Aaz INCL	R8
#define Ab MOVQ	m+0(FP), AX
#define Ab0 ADDL	$-32, R8
#define Ab1 ADDL	$-32, SI
#define Ab2 ADDL	$-65534, R11
#define Ab3 ADDL	$132, BX
#define Ab4 ADDQ	$-32, SI
#define Ab5 ADDQ	R11, R9
#define Ab6 ANDL	$1, CX
#define Ab7 ANDL	$1, DX
#define Ab8 ANDL	$3, R8
#define Ab9 BTL	$0, R12
#define AbA MOVL	R11, R13
#define AbB MOVL	R12, R9
#define AbC MOVL	R15, CX
#define AbD MOVL	R15, DI
#define AbE MOVL	R9, CX
#define AbF MOVL	l2+16(FP), R15
#define AbG MOVL AX, r0+16(FP)
#define AbH MOVQ	(R8)(R9*1), R12
#define AbI MOVQ	(R8), SI
#define AbJ MOVQ	168(CX), R9
#define AbK MOVQ	40(AX), CX
#define AbL MOVQ	432(SP), SI
#define AbM MOVQ	48(AX), CX
#define AbN MOVQ	640(SP), R8
#define AbO MOVQ	760(SP), DI
#define AbP MOVQ	768(SP), DX
#define AbQ MOVQ	8(R8)(SI*1), SI
#define AbR MOVQ	DX, 720(SP)
#define AbS MOVQ	SI, R10
#define AbT MOVQ	Ty0(SB), DI
#define AbU MOVQ	Ty0(SB), R9
#define AbV MOVQ	Ty3(SB), R9
#define AbW MOVW	$435, (DI)(R9*1)
#define AbX MOVWLZX	(R10)(R15*1), R15
#define AbY NEGL	SI
#define AbZ SETNE	DL
#define Aba MOVL	(R15)(DI*1), R15
#define Abb MOVL	(R8)(R13*1), R13
#define Abc MOVL	(SI)(CX*1), CX
#define Abd MOVL	(SI)(DI*1), R9
#define Abe MOVL	(SI)(R8*1), R9
#define Abf MOVL	100(SP), R8
#define Abg MOVL	128(SP), R9
#define Abh MOVL	168(SP), R8
#define Abi MOVL	208(SP), BX
#define Abj MOVL	212(SP), R13
#define Abk MOVL	216(SP), R12
#define Abl MOVL	232(SP), R15
#define Abm MOVL	252(SP), R8
#define Abn MOVL	260(SP), R11
#define Abo MOVL	480(SP), R8
#define Abp MOVL	504(SP), R15
#define Abq MOVL	600(SP), R8
#define Abr MOVL	652(SP), R9
#define Abs MOVL	72(SP), R9
#define Abt MOVL	AX, (SI)(DI*1)
#define Abu MOVL	CX, l1+12(FP)
#define Abv MOVL	DI, 348(SP)
#define Abw MOVL	DX, SI
#define Abx MOVL	R10, 64(AX)
#define Aby MOVL	R10, R11
#define Abz MOVL	R11, 80(SP)
#define Ac MOVQ	SI, AX
#define Ac0 MOVL	$49, BX
#define Ac1 MOVL	$50, BX
#define Ac2 MOVL	$51, BX
#define Ac3 MOVL	$52, BX
#define Ac4 MOVL	$59, BX
#define Ac5 MOVL	$6, BX
#define Ac6 MOVL	$60, BX
#define Ac7 MOVL	$7, BX
#define Ac8 MOVL	$71, BX
#define Ac9 MOVL	$74, BX
#define AcA JMP	cz
#define AcB JMP	d4
#define AcC JMP	dw
#define AcD JMP	e0
#define AcE JMP	ea
#define AcF JMP	hg
#define AcG JMP	kr
#define AcH JMP (DX)(CX*8)
#define AcI JMP a4
#define AcJ JMP a5
#define AcK JNE	ao
#define AcL JNE	ca
#define AcM JNE	cq
#define AcN JNE	fi
#define AcO JNE	fk
#define AcP LEAL	(AX)(R12*8), R8
#define AcQ LEAL	(R13)(R12*8), R8
#define AcR LEAL	24(BX), R9
#define AcS LEAL	8(R8), R9
#define AcT LEAQ	-1(BX), SI
#define AcU MOVBLZX	(R8)(R11*1), R11
#define AcV MOVL	$149, BX
#define AcW MOVL	$39, BX
#define AcX MOVL	$40, BX
#define AcY MOVL	$47, BX
#define AcZ MOVL	$48, BX
#define Aca CMPL	CX, $131071
#define Acb CMPL	CX, $196606
#define Acc CMPL	DI, $103
#define Acd CMPL	DI, $45
#define Ace CMPL	DI, $61
#define Acf CMPL	DX, CX
#define Acg CMPL	R8, $117
#define Ach CMPL	R8, $32
#define Aci CMPL	R8, $61
#define Acj CMPL	R8, $62
#define Ack CMPL	R9, $47
#define Acl CMPL	R9, $9
#define Acm CMPL	SI, $10
#define Acn CMPQ	DI, CX
#define Aco DECL	R9
#define Acp DECL	SI
#define Acq INCL	R11
#define Acr JEQ	pd
#define Acs JMP	ac
#define Act JMP	ah
#define Acu JMP	al
#define Acv JMP	bc
#define Acw JMP	bn
#define Acx JMP	c2
#define Acy JMP	c9
#define Acz JMP	ck
#define Ad MOVQ	BX, CX
#define Ad0 MOVQ	744(SP), DI
#define Ad1 MOVQ	8(DI)(CX*1), DX
#define Ad2 MOVQ	8(SI)(R8*1), DX
#define Ad3 MOVQ	DI, 168(CX)
#define Ad4 MOVQ	R10, (DX)(R11*1)
#define Ad5 MOVQ	R10, 424(SP)
#define Ad6 MOVQ	R10, SI
#define Ad7 MOVQ	R8, 168(DX)
#define Ad8 MOVQ	R9, 432(SP)
#define Ad9 MOVQ	R9, R8
#define AdA MOVL	540(SP), BX
#define AdB MOVL	56(SP), DX
#define AdC MOVL	60(SP), R8
#define AdD MOVL	640(SP), R11
#define AdE MOVL	652(SP), DX
#define AdF MOVL	668(SP), DX
#define AdG MOVL	68(SP), R11
#define AdH MOVL	84(SP), CX
#define AdI MOVL	96(SP), DI
#define AdJ MOVL	BX, BX
#define AdK MOVL	CX, R9
#define AdL MOVL	R11, R8
#define AdM MOVL	R12, BX
#define AdN MOVL	R15, BX
#define AdO MOVL	R9, R10
#define AdP MOVL	SI, 348(SP)
#define AdQ MOVQ	(DI)(CX*1), R8
#define AdR MOVQ	(R8)(R9*1), R10
#define AdS MOVQ	(R9)(R8*1), R10
#define AdT MOVQ	(SI)(R9*1), R10
#define AdU MOVQ	168(DX), SI
#define AdV MOVQ	168(SI), BX
#define AdW MOVQ	32(AX), R11
#define AdX MOVQ	32(DX), CX
#define AdY MOVQ	40(CX), DI
#define AdZ MOVQ	48(CX), DI
#define Ada MOVL	$83, BX
#define Adb MOVL	(DI)(R8*1), DI
#define Adc MOVL	(DX)(R12*1), R13
#define Add MOVL	(DX)(R9*1), R9
#define Ade MOVL	(DX)(SI*1), DX
#define Adf MOVL	(DX)(SI*1), SI
#define Adg MOVL	(R10)(R12*1), R12
#define Adh MOVL	(R10)(R8*1), R8
#define Adi MOVL	(R11)(AX*1), AX
#define Adj MOVL	(R11)(R12*1), R12
#define Adk MOVL	(R11)(SI*1), SI
#define Adl MOVL	(R8)(R11*1), R11
#define Adm MOVL	(SI)(R10*1), R11
#define Adn MOVL	104(SP), CX
#define Ado MOVL	160(SP), DX
#define Adp MOVL	212(SP), CX
#define Adq MOVL	220(SP), R15
#define Adr MOVL	248(SP), R10
#define Ads MOVL	316(SP), R13
#define Adt MOVL	344(SP), SI
#define Adu MOVL	440(SP), R10
#define Adv MOVL	504(SP), SI
#define Adw MOVL	508(SP), R13
#define Adx MOVL	516(SP), DI
#define Ady MOVL	520(SP), R13
#define Adz MOVL	532(SP), AX
#define Ae CALL	Tbnd(SB)
#define Ae0 LEAQ	1(SI), SI
#define Ae1 MOVBLZX	(R9)(R11*1), R11
#define Ae2 MOVL	$1, R11
#define Ae3 MOVL	$19, BX
#define Ae4 MOVL	$21, BX
#define Ae5 MOVL	$23, BX
#define Ae6 MOVL	$26, BX
#define Ae7 MOVL	$27, BX
#define Ae8 MOVL	$29, BX
#define Ae9 MOVL	$30, BX
#define AeA CALL Fn407(SB)
#define AeB CMPL	CX, $1
#define AeC CMPL	CX, $10
#define AeD CMPL	CX, DX
#define AeE CMPL	DI, $102
#define AeF CMPL	DI, $112
#define AeG CMPL	DI, $124
#define AeH CMPL	DI, $62
#define AeI CMPL	DI, $69
#define AeJ CMPL	DI, $96
#define AeK CMPL	DX, AX
#define AeL CMPL	R11, R12
#define AeM CMPL	R12, $1
#define AeN CMPL	R12, R13
#define AeO CMPL	R8, $111
#define AeP CMPL	R8, $3
#define AeQ CMPL	R8, $46
#define AeR CMPQ	R12, R8
#define AeS LEAL	-16(SI), R8
#define AeT LEAL	-48(BX), R8
#define AeU LEAL	-65(DI), R8
#define AeV LEAL	12(DI), R8
#define AeW LEAL	4(DI), R8
#define AeX LEAL	8(BX), SI
#define AeY LEAQ	(SI)(SI*1), SI
#define AeZ LEAQ	-1(R9), CX
#define Aea MOVQ	SI, 432(SP)
#define Aeb MOVQ	Ty3(SB), DI
#define Aec MOVQ	·_consts+16(SB), R13
#define Aed MOVQ	·_consts+24(SB), AX
#define Aee MOVQ AX, ret+0(FP)
#define Aef MOVWLZX	(R10)(R12*1), R12
#define Aeg MOVWLZX	(R8)(R10*1), R10
#define Aeh MOVWLZX	(R8)(R9*1), R9
#define Aei MOVWLZX	58(SP), R11
#define Aej MOVWLZX	CX, CX
#define Aek NEGQ	SI
#define Ael SETEQ	R9B
#define Aem SETGE	R8B
#define Aen SETNE	R8B
#define Aeo ADDL	$-4, SI
#define Aep ADDL	$-60, DI
#define Aeq ADDQ	32(AX), SI
#define Aer ADDQ	CX, SI
#define Aes ADDQ	DX, SI
#define Aet ADDQ	R10, SI
#define Aeu ANDL	$-8, R8
#define Aev ANDL	$3, R10
#define Aew ANDL	$7, CX
#define Aex BSRQ	SI, SI
#define Aey BTL	$0, BX
#define Aez BTL	$0, R8
#define Af CALL	Tsig(SB)
#define Af0 MOVL	R8, (SI)(R10*1)
#define Af1 MOVL	R8, SI
#define Af2 MOVL	R9, AX
#define Af3 MOVL	SI, R8
#define Af4 MOVL	SI, R9
#define Af5 MOVLQSX l2+16(FP), DI
#define Af6 MOVQ	(DX)(SI*1), SI
#define Af7 MOVQ	(R8)(DI*1), R9
#define Af8 MOVQ	(SI)(DI*1), AX
#define Af9 MOVQ	160(SP), SI
#define AfA MOVL	296(SP), R11
#define AfB MOVL	312(SP), CX
#define AfC MOVL	344(SP), DI
#define AfD MOVL	344(SP), R9
#define AfE MOVL	376(SP), BX
#define AfF MOVL	480(SP), CX
#define AfG MOVL	528(SP), R13
#define AfH MOVL	592(SP), SI
#define AfI MOVL	600(SP), R10
#define AfJ MOVL	604(SP), R12
#define AfK MOVL	620(SP), R15
#define AfL MOVL	64(SP), R9
#define AfM MOVL	640(SP), CX
#define AfN MOVL	644(SP), R9
#define AfO MOVL	664(SP), R13
#define AfP MOVL	76(SP), R9
#define AfQ MOVL	80(SP), R8
#define AfR MOVL	AX, R11
#define AfS MOVL	AX, R12
#define AfT MOVL	AX, R15
#define AfU MOVL	R10, R9
#define AfV MOVL	R11, R9
#define AfW MOVL	R12, AX
#define AfX MOVL	R12, DX
#define AfY MOVL	R12, R15
#define AfZ MOVL	R13, DI
#define Afa MOVL	$32, BX
#define Afb MOVL	$5, BX
#define Afc MOVL	$8, BX
#define Afd MOVL	$85, BX
#define Afe MOVL	$86, BX
#define Aff MOVL	$89, BX
#define Afg MOVL	$93, BX
#define Afh MOVL	$94, BX
#define Afi MOVL	(DX)(R8*1), R9
#define Afj MOVL	(SI)(DI*1), DI
#define Afk MOVL	(SI)(R10*1), R10
#define Afl MOVL	108(SP), R11
#define Afm MOVL	124(SP), CX
#define Afn MOVL	136(SP), R8
#define Afo MOVL	136(SP), R9
#define Afp MOVL	140(SP), R8
#define Afq MOVL	148(SP), R12
#define Afr MOVL	148(SP), R9
#define Afs MOVL	156(SP), DI
#define Aft MOVL	160(SP), R8
#define Afu MOVL	180(SP), DI
#define Afv MOVL	204(SP), R9
#define Afw MOVL	212(SP), R11
#define Afx MOVL	236(SP), AX
#define Afy MOVL	244(SP), R11
#define Afz MOVL	276(SP), R8
#define Ag MOVQ	Ty2(SB), CX
#define Ag0 CMPQ	R10, R8
#define Ag1 LEAL	(R8)(R9*1), R12
#define Ag2 LEAL	-16(R10), R11
#define Ag3 LEAL	-65(R8), DI
#define Ag4 LEAL	1184(BX), R10
#define Ag5 LEAL	28(DI), SI
#define Ag6 LEAL	4(R10), R13
#define Ag7 LEAL	8(BX), R10
#define Ag8 LEAL	8(CX), DI
#define Ag9 LEAL	8(R10), R11
#define AgA ADDL	$56, R10
#define AgB ADDL	R11, R11
#define AgC ADDQ	R11, SI
#define AgD ADDQ	R8, DI
#define AgE ANDL	$-2, R8
#define AgF ANDL	$1, AX
#define AgG ANDL	$1, R11
#define AgH ANDL	$1, R15
#define AgI CALL Fn250(SB)
#define AgJ CALL Fn259(SB)
#define AgK CALL Fn342(SB)
#define AgL CMPL	AX, R11
#define AgM CMPL	CX, R13
#define AgN CMPL	DI, $100
#define AgO CMPL	DI, $48
#define AgP CMPL	R11, $2
#define AgQ CMPL	R13, $1
#define AgR CMPL	R15, R13
#define AgS CMPL	R8, $31
#define AgT CMPL	R8, R9
#define AgU CMPL	R9, $4
#define AgV CMPL	R9, CX
#define AgW CMPL	R9, DI
#define AgX CMPL	R9, R10
#define AgY CMPL	R9, R11
#define AgZ CMPQ	CX, R8
#define Aga MOVQ	168(DX), DI
#define Agb MOVQ	32(AX), R10
#define Agc MOVQ	32(CX), DX
#define Agd MOVQ	432(SP), R9
#define Age MOVQ	728(SP), R8
#define Agf MOVQ	776(SP), R8
#define Agg MOVQ	8(R8)(DI*1), DX
#define Agh MOVQ	8(R9)(R8*1), DX
#define Agi MOVQ	SI, 160(SP)
#define Agj MOVQ	SI, 168(CX)
#define Agk MOVQ	·_consts+112(SB), DI
#define Agl MOVQ	·_consts+8(SB), R11
#define Agm MOVW	$1, (DI)(R9*1)
#define Agn MOVW	$81, (DI)(R9*1)
#define Ago MOVW	$86, (DI)(R9*1)
#define Agp MOVWLZX	(SI)(R15*1), R15
#define Agq MOVWLZX	58(SP), R13
#define Agr MOVWLZX	R11, R11
#define Ags SETCS	R8B
#define Agt SHRL	$1, R8
#define Agu SHRL	CX, R8
#define Agv ADDL	$-4, R10
#define Agw ADDL	$-4, R8
#define Agx ADDL	$-48, CX
#define Agy ADDL	$40, R8
#define Agz ADDL	$40, R9
#define Ah MOVQ AX, (SP)
#define Ah0 MOVL	136(SP), R10
#define Ah1 MOVL	164(SP), R13
#define Ah2 MOVL	212(SP), R12
#define Ah3 MOVL	216(SP), CX
#define Ah4 MOVL	232(SP), CX
#define Ah5 MOVL	232(SP), R12
#define Ah6 MOVL	232(SP), R13
#define Ah7 MOVL	236(SP), R8
#define Ah8 MOVL	244(SP), R9
#define Ah9 MOVL	252(SP), SI
#define AhA MOVL	$54, BX
#define AhB MOVL	$61, BX
#define AhC MOVL	$66, BX
#define AhD MOVL	$685, R8
#define AhE MOVL	$69, BX
#define AhF MOVL	$70, BX
#define AhG MOVL	$72, BX
#define AhH MOVL	$8, SI
#define AhI MOVL	$82, BX
#define AhJ MOVL	$84, BX
#define AhK MOVL	$88, BX
#define AhL MOVL	$90, BX
#define AhM MOVL	$91, BX
#define AhN MOVL	$92, BX
#define AhO MOVL	$96, BX
#define AhP MOVL	(DX)(R11*1), R12
#define AhQ MOVL	(DX)(R13*1), R13
#define AhR MOVL	(DX)(SI*1), DI
#define AhS MOVL	(R10)(R9*1), R15
#define AhT MOVL	(R11)(BX*1), BX
#define AhU MOVL	(R9)(SI*1), DI
#define AhV MOVL	(R9)(SI*1), R10
#define AhW MOVL	(SI)(DX*1), BX
#define AhX MOVL	(SI)(R8*1), BX
#define AhY MOVL	108(SP), SI
#define AhZ MOVL	128(SP), R8
#define Aha LEAQ	(CX)(DI*1), R8
#define Ahb LEAQ	-1(DI), DX
#define Ahc LEAQ	-1(R8), DI
#define Ahd MOVB	R10B, (SI)(R8*1)
#define Ahe MOVBLZX	(SI)(DI*1), DI
#define Ahf MOVBLZX	R10B, R10
#define Ahg MOVL	$10, BX
#define Ahh MOVL	$103, BX
#define Ahi MOVL	$104, BX
#define Ahj MOVL	$116, BX
#define Ahk MOVL	$119, BX
#define Ahl MOVL	$122, BX
#define Ahm MOVL	$123, BX
#define Ahn MOVL	$13, BX
#define Aho MOVL	$141, BX
#define Ahp MOVL	$147, BX
#define Ahq MOVL	$16, BX
#define Ahr MOVL	$22, BX
#define Ahs MOVL	$25, BX
#define Aht MOVL	$3, BX
#define Ahu MOVL	$33, AX
#define Ahv MOVL	$33, BX
#define Ahw MOVL	$34, BX
#define Ahx MOVL	$35, BX
#define Ahy MOVL	$4, BX
#define Ahz MOVL	$53, BX
#define Ai MOVQ	SI, CX
#define Ai0 MOVL	R13, AX
#define Ai1 MOVL	R13, R15
#define Ai2 MOVL	R8, (DX)(SI*1)
#define Ai3 MOVL	R8, AX
#define Ai4 MOVL	R9, 56(SP)
#define Ai5 MOVL	R9, 88(SP)
#define Ai6 MOVL	SI, 64(AX)
#define Ai7 MOVQ	(CX)(R8*1), BX
#define Ai8 MOVQ	(DI)(SI*1), AX
#define Ai9 MOVQ	(DI), SI
#define AiA MOVL	64(AX), R8
#define AiB MOVL	64(AX), R9
#define AiC MOVL	652(SP), AX
#define AiD MOVL	656(SP), R9
#define AiE MOVL	676(SP), R11
#define AiF MOVL	68(SP), R8
#define AiG MOVL	76(SP), DX
#define AiH MOVL	76(SP), R8
#define AiI MOVL	88(SP), R15
#define AiJ MOVL	92(SP), SI
#define AiK MOVL	96(SP), SI
#define AiL MOVL	AX, R10
#define AiM MOVL	AX, R9
#define AiN MOVL	BX, CX
#define AiO MOVL	BX, DI
#define AiP MOVL	CX, 56(SP)
#define AiQ MOVL	DI, (DX)(R8*1)
#define AiR MOVL	DI, (DX)(SI*1)
#define AiS MOVL	DI, SI
#define AiT MOVL	DX, 148(SP)
#define AiU MOVL	R10, (DX)(R8*1)
#define AiV MOVL	R10, DI
#define AiW MOVL	R10, R8
#define AiX MOVL	R11, DX
#define AiY MOVL	R11, R15
#define AiZ MOVL	R12, CX
#define Aia MOVL	288(SP), SI
#define Aib MOVL	300(SP), R13
#define Aic MOVL	316(SP), R9
#define Aid MOVL	324(SP), R9
#define Aie MOVL	340(SP), R12
#define Aif MOVL	360(SP), R12
#define Aig MOVL	364(SP), DX
#define Aih MOVL	400(SP), BX
#define Aii MOVL	472(SP), R15
#define Aij MOVL	496(SP), R12
#define Aik MOVL	500(SP), R11
#define Ail MOVL	536(SP), R9
#define Aim MOVL	544(SP), AX
#define Ain MOVL	544(SP), R11
#define Aio MOVL	552(SP), R15
#define Aip MOVL	56(SP), R9
#define Aiq MOVL	56(SP), SI
#define Air MOVL	572(SP), R9
#define Ais MOVL	584(SP), R8
#define Ait MOVL	584(SP), SI
#define Aiu MOVL	592(SP), R10
#define Aiv MOVL	596(SP), R9
#define Aiw MOVL	600(SP), R12
#define Aix MOVL	604(SP), DX
#define Aiy MOVL	612(SP), SI
#define Aiz MOVL	636(SP), R15
#define Aj CALL	CX
#define Aj0 CMPL	AX, $65535
#define Aj1 CMPL	AX, $92
#define Aj2 CMPL	AX, CX
#define Aj3 CMPL	AX, R13
#define Aj4 CMPL	AX, SI
#define Aj5 CMPL	CX, AX
#define Aj6 CMPL	CX, R9
#define Aj7 CMPL	DI, $107
#define Aj8 CMPL	DI, $121
#define Aj9 CMPL	DI, $192
#define AjA MOVWLZX	(SI)(AX*1), AX
#define AjB MOVWLZX	(SI)(R8*1), R8
#define AjC SETEQ	CL
#define AjD SETEQ	R11B
#define AjE SHLL	$5, R8
#define AjF SUBL	R8, R11
#define AjG ADDL	$-115, DI
#define AjH ADDL	$-36, DI
#define AjI ADDL	$-61, DI
#define AjJ ADDL	$-65534, R8
#define AjK ADDL	$8, DX
#define AjL ADDL	$8, R11
#define AjM ADDL	$8, R15
#define AjN ADDL	$8, R8
#define AjO ADDL	AX, AX
#define AjP ADDL	CX, R8
#define AjQ ADDQ	32(DX), CX
#define AjR ADDQ	CX, R9
#define AjS ADDQ	DX, R8
#define AjT ADDQ	R10, R9
#define AjU ADDQ	R9, R8
#define AjV ANDL	$1, R10
#define AjW ANDL	$31, R12
#define AjX BTL	$0, R10
#define AjY CALL Fn19(SB)
#define AjZ CALL Fn20(SB)
#define Aja MOVQ	(R10)(R15*1), R15
#define Ajb MOVQ	(R10)(SI*1), R11
#define Ajc MOVQ	(R8), CX
#define Ajd MOVQ	(SI)(DI*1), R8
#define Aje MOVQ	648(SP), BX
#define Ajf MOVQ	704(SP), CX
#define Ajg MOVQ	712(SP), R8
#define Ajh MOVQ	760(SP), R11
#define Aji MOVQ	8(CX)(R8*1), R8
#define Ajj MOVQ	8(DI)(SI*1), SI
#define Ajk MOVQ	8(R8)(DI*1), DI
#define Ajl MOVQ	8(R9)(SI*1), SI
#define Ajm MOVQ	896(SP), R10
#define Ajn MOVQ	DX, 168(CX)
#define Ajo MOVQ	R12, BX
#define Ajp MOVQ	R9, SI
#define Ajq MOVQ	SI, R11
#define Ajr MOVQ	Ty3(SB), SI
#define Ajs MOVQ	m+0(FP), R15
#define Ajt MOVW	$10, (DI)(R9*1)
#define Aju MOVW	$8, (DI)(R9*1)
#define Ajv MOVW	$83, (DI)(R9*1)
#define Ajw MOVWLZX	(R10)(DI*1), DI
#define Ajx MOVWLZX	(R10)(SI*1), SI
#define Ajy MOVWLZX	(R8)(DI*1), DI
#define Ajz MOVWLZX	(R8)(R12*1), R12
#define Ak MOVQ	BX, SI
#define Ak0 MOVBLZX	(DX)(R11*1), R11
#define Ak1 MOVBLZX	(R10)(R11*1), R11
#define Ak2 MOVBLZX	(R8)(R10*1), R10
#define Ak3 MOVL	$1, R10
#define Ak4 MOVL	$101, BX
#define Ak5 MOVL	$102, BX
#define Ak6 MOVL	$105, BX
#define Ak7 MOVL	$106, BX
#define Ak8 MOVL	$117, BX
#define Ak9 MOVL	$120, BX
#define AkA CMPQ	SI, R8
#define AkB DECQ	168(CX)
#define AkC LEAL	(DX)(R9*4), AX
#define AkD LEAL	(R10)(R12*4), R10
#define AkE LEAL	(R12)(R12*2), R12
#define AkF LEAL	-1(R8), R9
#define AkG LEAL	-16(R8), R9
#define AkH LEAL	-16(R9), R10
#define AkI LEAL	-192(R8), DI
#define AkJ LEAL	-9(CX), SI
#define AkK LEAL	1(R11), R8
#define AkL LEAL	1(R11), R9
#define AkM LEAL	12(BX), R8
#define AkN LEAL	1292(BX), R8
#define AkO LEAL	17(R8), R9
#define AkP LEAL	24(CX), CX
#define AkQ LEAL	28(DX), DX
#define AkR LEAL	4(CX), CX
#define AkS LEAL	4(R12), R12
#define AkT LEAL	52(R11), R9
#define AkU LEAL	8(DX), DI
#define AkV LEAL	8(R13), R8
#define AkW LEAL	8(R8), CX
#define AkX LEAQ	-1(BX), R12
#define AkY LEAQ	-1(CX), R9
#define AkZ MOVB	R8B, (SI)(R10*1)
#define Aka CMPL	DI, $25
#define Akb CMPL	DI, $33
#define Akc CMPL	R10, $39
#define Akd CMPL	R10, AX
#define Ake CMPL	R10, R9
#define Akf CMPL	R11, R15
#define Akg CMPL	R11, R8
#define Akh CMPL	R11, SI
#define Aki CMPL	R15, CX
#define Akj CMPL	R15, DX
#define Akk CMPL	R15, R12
#define Akl CMPL	R8, $102
#define Akm CMPL	R8, $13
#define Akn CMPL	R8, $4
#define Ako CMPL	R8, $99
#define Akp CMPL	R8, AX
#define Akq CMPL	R8, R11
#define Akr CMPL	R9, $5
#define Aks CMPL	R9, $7
#define Akt CMPL	SI, $39
#define Aku CMPL	SI, $5
#define Akv CMPL	SI, $95
#define Akw CMPQ	BX, R12
#define Akx CMPQ	CX, BX
#define Aky CMPQ	DI, BX
#define Akz CMPQ	DX, BX
#define Al MOVQ	(DX), CX
#define Al0 MOVL	(R15)(SI*1), R15
#define Al1 MOVL	(R9)(DI*1), R9
#define Al2 MOVL	(R9)(R10*1), R10
#define Al3 MOVL	104(SP), R11
#define Al4 MOVL	116(SP), SI
#define Al5 MOVL	132(SP), R9
#define Al6 MOVL	140(SP), R10
#define Al7 MOVL	144(SP), DI
#define Al8 MOVL	148(SP), R11
#define Al9 MOVL	148(SP), R8
#define AlA MOVL	$4, AX
#define AlB MOVL	$55, BX
#define AlC MOVL	$56, BX
#define AlD MOVL	$57, AX
#define AlE MOVL	$57, BX
#define AlF MOVL	$58, BX
#define AlG MOVL	$62, BX
#define AlH MOVL	$63, BX
#define AlI MOVL	$65, BX
#define AlJ MOVL	$67, BX
#define AlK MOVL	$68, BX
#define AlL MOVL	$75, BX
#define AlM MOVL	$76, BX
#define AlN MOVL	$95, BX
#define AlO MOVL	$97, BX
#define AlP MOVL	$98, BX
#define AlQ MOVL	(DI)(R8*1), R9
#define AlR MOVL	(DX)(CX*1), AX
#define AlS MOVL	(DX)(R11*1), BX
#define AlT MOVL	(DX)(R15*1), SI
#define AlU MOVL	(DX)(R9*1), R10
#define AlV MOVL	(DX)(SI*1), CX
#define AlW MOVL	(R10)(R8*1), R10
#define AlX MOVL	(R10)(R9*1), R11
#define AlY MOVL	(R11)(R8*1), R8
#define AlZ MOVL	(R11)(R9*1), R9
#define Ala MOVL	$121, BX
#define Alb MOVL	$128, BX
#define Alc MOVL	$131, BX
#define Ald MOVL	$133, BX
#define Ale MOVL	$134, BX
#define Alf MOVL	$139, BX
#define Alg MOVL	$14, CX
#define Alh MOVL	$143, BX
#define Ali MOVL	$145, BX
#define Alj MOVL	$153, BX
#define Alk MOVL	$154, BX
#define All MOVL	$156, BX
#define Alm MOVL	$157, BX
#define Aln MOVL	$158, BX
#define Alo MOVL	$159, BX
#define Alp MOVL	$16, CX
#define Alq MOVL	$160, BX
#define Alr MOVL	$161, BX
#define Als MOVL	$1781251, BX
#define Alt MOVL	$1793452, BX
#define Alu MOVL	$1804800, R8
#define Alv MOVL	$1804801, R8
#define Alw MOVL	$1814457, BX
#define Alx MOVL	$19, (SI)(CX*1)
#define Aly MOVL	$3, CX
#define Alz MOVL	$39, CX
#define Am JMP	hp
#define Am0 MOVL	R11, 64(AX)
#define Am1 MOVL	R11, R10
#define Am2 MOVL	R13, DX
#define Am3 MOVL	R13, R9
#define Am4 MOVL	R13, SI
#define Am5 MOVL	R15, DX
#define Am6 MOVL	R15, R8
#define Am7 MOVL	R15, R9
#define Am8 MOVL	R8, 60(SP)
#define Am9 MOVL	R8, 68(SP)
#define AmA MOVL	608(SP), CX
#define AmB MOVL	608(SP), R12
#define AmC MOVL	620(SP), R11
#define AmD MOVL	632(SP), R11
#define AmE MOVL	640(SP), DX
#define AmF MOVL	652(SP), BX
#define AmG MOVL	668(SP), CX
#define AmH MOVL	68(SP), R10
#define AmI MOVL	68(SP), R15
#define AmJ MOVL	72(SP), CX
#define AmK MOVL	76(SP), R11
#define AmL MOVL	80(SP), R10
#define AmM MOVL	80(SP), R9
#define AmN MOVL	80(SP), SI
#define AmO MOVL	88(SP), SI
#define AmP MOVL	BX, DX
#define AmQ MOVL	CX, (SI)(R10*1)
#define AmR MOVL	CX, 84(SP)
#define AmS MOVL	DI, 72(SP)
#define AmT MOVL	DI, R11
#define AmU MOVL	DI, R12
#define AmV MOVL	DI, R15
#define AmW MOVL	DX, AX
#define AmX MOVL	R10, SI
#define AmY MOVL	R11, 104(SP)
#define AmZ MOVL	R11, 144(SP)
#define Ama MOVL	184(SP), R13
#define Amb MOVL	188(SP), R11
#define Amc MOVL	200(SP), R8
#define Amd MOVL	224(SP), SI
#define Ame MOVL	240(SP), CX
#define Amf MOVL	260(SP), R13
#define Amg MOVL	304(SP), R11
#define Amh MOVL	308(SP), R9
#define Ami MOVL	312(SP), R13
#define Amj MOVL	312(SP), SI
#define Amk MOVL	320(SP), BX
#define Aml MOVL	348(SP), R9
#define Amm MOVL	356(SP), R15
#define Amn MOVL	360(SP), R13
#define Amo MOVL	384(SP), R15
#define Amp MOVL	476(SP), R8
#define Amq MOVL	492(SP), R9
#define Amr MOVL	500(SP), R12
#define Ams MOVL	508(SP), BX
#define Amt MOVL	516(SP), R15
#define Amu MOVL	524(SP), SI
#define Amv MOVL	560(SP), R9
#define Amw MOVL	576(SP), DI
#define Amx MOVL	580(SP), R8
#define Amy MOVL	60(SP), R12
#define Amz MOVL	604(SP), CX
#define An MOVL BX, 8(SP)
#define An0 MOVWLZX	(R8)(R13*1), R13
#define An1 MOVWLZX	BX, BX
#define An2 MOVWLZX	R8, R8
#define An3 SHLL	$2, BX
#define An4 SHLL	$2, DI
#define An5 SHLL	$3, DI
#define An6 SHLL	$5, DI
#define An7 SHLL	$5, R9
#define An8 SHLQ	CX, R12
#define An9 SHLQ	CX, SI
#define AnA MOVQ	784(SP), R9
#define AnB MOVQ	8(R10)(SI*1), DX
#define AnC MOVQ	8(R8)(R9*1), R8
#define AnD MOVQ	8(SI)(R8*1), SI
#define AnE MOVQ	88(SP), DI
#define AnF MOVQ	AX, DI
#define AnG MOVQ	DI, 168(R15)
#define AnH MOVQ	DX, (R10)(R9*1)
#define AnI MOVQ	DX, (R11)(SI*1)
#define AnJ MOVQ	DX, R10
#define AnK MOVQ	R12, 168(AX)
#define AnL MOVQ	R15, BX
#define AnM MOVQ	R15, CX
#define AnN MOVQ	R8, 640(SP)
#define AnO MOVQ	R8, CX
#define AnP MOVQ	SI, 168(DX)
#define AnQ MOVQ	SI, 424(SP)
#define AnR MOVQ	Ty3(SB), R8
#define AnS MOVQ	Ty4(SB), R8
#define AnT MOVW	$74, (DI)(R9*1)
#define AnU MOVW	AX, (DI)(R9*1)
#define AnV MOVWLZX	(DX)(R10*1), R10
#define AnW MOVWLZX	(DX)(R8*1), R8
#define AnX MOVWLZX	(R11)(R8*1), R8
#define AnY MOVWLZX	(R8)(AX*1), AX
#define AnZ MOVWLZX	(R8)(R11*1), R11
#define Ana MOVL	R8, DX
#define Anb MOVL	R9, (DX)(R8*1)
#define Anc MOVL	R9, (SI)(R8*1)
#define And MOVL	R9, 80(SP)
#define Ane MOVL	R9, 92(SP)
#define Anf MOVL	R9, BX
#define Ang MOVL	R9, R15
#define Anh MOVL	SI, 344(SP)
#define Ani MOVL	SI, DI
#define Anj MOVL	SI, R11
#define Ank MOVL	SI, R13
#define Anl MOVL	l0+8(FP), DX
#define Anm MOVL AX, r0+24(FP)
#define Ann MOVLQSX	R8, R8
#define Ano MOVQ	(DX)(R10*1), R10
#define Anp MOVQ	(R10)(R11*1), R11
#define Anq MOVQ	(R8)(SI*1), AX
#define Anr MOVQ	(R9)(DI*1), R10
#define Ans MOVQ	(SI)(R9*1), R8
#define Ant MOVQ	32(AX), R8
#define Anu MOVQ	344(SP), DX
#define Anv MOVQ	40(CX), SI
#define Anw MOVQ	40(R15), DI
#define Anx MOVQ	48(CX), SI
#define Any MOVQ	48(R15), DI
#define Anz MOVQ	584(SP), CX
#define Ao MOVQ	Ty1(SB), BX
#define Ao0 CMPL	R13, R10
#define Ao1 CMPL	R13, R9
#define Ao2 CMPL	R15, DI
#define Ao3 CMPL	R15, R8
#define Ao4 CMPL	R15, SI
#define Ao5 CMPL	R8, $100
#define Ao6 CMPL	R8, $112
#define Ao7 CMPL	R8, $121
#define Ao8 CMPL	R8, $23
#define Ao9 CMPL	R8, $34
#define AoA ANDL	$31, R10
#define AoB ANDL	R11, R13
#define AoC CALL Fn248(SB)
#define AoD CALL Fn327(SB)
#define AoE CALL Fn353(SB)
#define AoF CMOVLNE	R10, CX
#define AoG CMPL	BX, $123
#define AoH CMPL	CX, $32
#define AoI CMPL	DI, $119
#define AoJ CMPL	DI, $125
#define AoK CMPL	DI, $13
#define AoL CMPL	DI, $131071
#define AoM CMPL	DI, $196606
#define AoN CMPL	DI, $31
#define AoO CMPL	DI, $38
#define AoP CMPL	DX, R11
#define AoQ CMPL	DX, R13
#define AoR CMPL	R10, CX
#define AoS CMPL	R11, $92
#define AoT CMPL	R11, DI
#define AoU CMPL	R12, $10
#define AoV CMPL	R12, AX
#define AoW CMPL	R12, R8
#define AoX CMPL	R12, R9
#define AoY CMPL	R12, SI
#define AoZ CMPL	R13, DI
#define Aoa SHRL	$3, R9
#define Aob SHRL	$8, DI
#define Aoc SHRL	$8, R9
#define Aod TESTQ	DI, DI
#define Aoe ADDL	$-28, R11
#define Aof ADDL	$-4, R9
#define Aog ADDL	$-43, R8
#define Aoh ADDL	$-60, R8
#define Aoi ADDL	$-65534, R10
#define Aoj ADDL	$-65534, R9
#define Aok ADDL	$1160, BX
#define Aol ADDL	$12, R11
#define Aom ADDL	$36, CX
#define Aon ADDL	$4, R10
#define Aoo ADDL	$4, R13
#define Aop ADDL	$4, R15
#define Aoq ADDL	$40, R11
#define Aor ADDL	$60, CX
#define Aos ADDL	$60, R12
#define Aot ADDL	(R8)(DI*1), R12
#define Aou ADDL	(SI)(R11*1), R13
#define Aov ADDL	(SI)(R8*1), R12
#define Aow ADDL	R11, R9
#define Aox ADDQ	R15, SI
#define Aoy ANDL	$-2, DI
#define Aoz ANDL	$-8, DI
#define Ap MOVL	R8, BX
#define Ap0 LEAL	2(AX), AX
#define Ap1 LEAL	24(BX), SI
#define Ap2 LEAL	24(R8), R9
#define Ap3 LEAL	32(CX), CX
#define Ap4 LEAL	36(R12), R13
#define Ap5 LEAL	4(BX), R11
#define Ap6 LEAL	4(CX), DX
#define Ap7 LEAL	4(DI), R10
#define Ap8 LEAL	4(R10), R10
#define Ap9 LEAL	4(R10), R12
#define ApA LEAL	(R11)(R11*4), R11
#define ApB LEAL	(R13)(R13*2), R13
#define ApC LEAL	(R15)(R13*1), DX
#define ApD LEAL	(R8)(DX*8), R11
#define ApE LEAL	(R8)(R11*4), R8
#define ApF LEAL	(R9)(R8*1), R12
#define ApG LEAL	(R9)(R9*2), R9
#define ApH LEAL	(SI)(CX*8), R13
#define ApI LEAL	(SI)(SI*2), CX
#define ApJ LEAL	(SI)(SI*2), SI
#define ApK LEAL	-20(BX), AX
#define ApL LEAL	-24(SI), DX
#define ApM LEAL	-48(R10), R8
#define ApN LEAL	-8(SI), R15
#define ApO LEAL	1(DI), BX
#define ApP LEAL	1(DI), R8
#define ApQ LEAL	1(R10), R12
#define ApR LEAL	1(R11), R12
#define ApS LEAL	1(R9), DI
#define ApT LEAL	1(R9), R10
#define ApU LEAL	12(BX), SI
#define ApV LEAL	12(DI), R10
#define ApW LEAL	12(R11), R11
#define ApX LEAL	1292(BX), R9
#define ApY LEAL	16(CX), CX
#define ApZ LEAL	16(R15), R15
#define Apa CMPL	R8, $35
#define Apb CMPL	R8, $41
#define Apc CMPL	R8, $65535
#define Apd CMPL	R8, $80
#define Ape CMPL	R8, $96
#define Apf CMPL	R8, R13
#define Apg CMPL	R9, $34
#define Aph CMPL	R9, $38
#define Api CMPL	R9, $39
#define Apj CMPL	R9, $65535
#define Apk CMPL	R9, $96
#define Apl CMPL	SI, $62
#define Apm CMPL	SI, $92
#define Apn CMPL	SI, R12
#define Apo CMPQ	R12, DI
#define App DECL	(DX)(SI*1)
#define Apq IMUL3L	$28, R11, R11
#define Apr LEAL	(BX)(R8*8), R9
#define Aps LEAL	(CX)(DI*4), CX
#define Apt LEAL	(CX)(DX*1), DX
#define Apu LEAL	(DI)(AX*8), CX
#define Apv LEAL	(DI)(AX*8), R10
#define Apw LEAL	(DI)(DI*1), R10
#define Apx LEAL	(DI)(R13*1), AX
#define Apy LEAL	(DX)(DX*4), DX
#define Apz LEAL	(R11)(R11*2), R11
#define Aq ADJSP $-24
#define Aq0 MOVL	$140, BX
#define Aq1 MOVL	$144, BX
#define Aq2 MOVL	$146, BX
#define Aq3 MOVL	$148, BX
#define Aq4 MOVL	$15, CX
#define Aq5 MOVL	$150, BX
#define Aq6 MOVL	$151, BX
#define Aq7 MOVL	$164, BX
#define Aq8 MOVL	$17, BX
#define Aq9 MOVL	$18, BX
#define AqA MOVBLZX	R10B, R8
#define AqB MOVBLZX	R12B, R11
#define AqC MOVBLZX	R13B, R13
#define AqD MOVBLZX	R15B, R15
#define AqE MOVL	$-2, DI
#define AqF MOVL	$0, R10
#define AqG MOVL	$0, R12
#define AqH MOVL	$100, BX
#define AqI MOVL	$107, BX
#define AqJ MOVL	$109, BX
#define AqK MOVL	$11, BX
#define AqL MOVL	$110, BX
#define AqM MOVL	$112, BX
#define AqN MOVL	$113, BX
#define AqO MOVL	$114, BX
#define AqP MOVL	$12, AX
#define AqQ MOVL	$12, BX
#define AqR MOVL	$12, CX
#define AqS MOVL	$124, BX
#define AqT MOVL	$125, BX
#define AqU MOVL	$126, BX
#define AqV MOVL	$127, BX
#define AqW MOVL	$132, BX
#define AqX MOVL	$136, BX
#define AqY MOVL	$137, BX
#define AqZ MOVL	$138, BX
#define Aqa LEAL	4(R13), SI
#define Aqb LEAL	4(R9), R12
#define Aqc LEAL	40(R12), R11
#define Aqd LEAL	56(R10), R8
#define Aqe LEAL	6(R11), R11
#define Aqf LEAL	8(CX), R10
#define Aqg LEAL	8(DI), CX
#define Aqh LEAL	8(R10), R8
#define Aqi LEAL	8(R13), SI
#define Aqj LEAL	8(SI), SI
#define Aqk LEAL	84(R12), R9
#define Aql LEAL	96(BX), R9
#define Aqm LEAQ	(CX)(SI*1), R8
#define Aqn LEAQ	-1(R8), SI
#define Aqo LEAQ	-1(R9), R8
#define Aqp MOVB	R8B, (SI)(DI*1)
#define Aqq MOVB	R9B, (SI)(R10*1)
#define Aqr MOVBLZX	(R10)(DI*1), DI
#define Aqs MOVBLZX	(R10)(R12*1), R12
#define Aqt MOVBLZX	(R10)(R9*1), R9
#define Aqu MOVBLZX	(R8)(CX*1), CX
#define Aqv MOVBLZX	(R9)(SI*1), R10
#define Aqw MOVBLZX	(SI)(DI*1), R8
#define Aqx MOVBLZX	(SI)(R9*1), DI
#define Aqy MOVBLZX	(SI)(R9*1), R10
#define Aqz MOVBLZX	AL, AX
#define Ar ADJSP $24
#define Ar0 MOVL	136(SP), CX
#define Ar1 MOVL	140(SP), DI
#define Ar2 MOVL	140(SP), R11
#define Ar3 MOVL	144(SP), R11
#define Ar4 MOVL	152(SP), R9
#define Ar5 MOVL	168(SP), R10
#define Ar6 MOVL	176(SP), DX
#define Ar7 MOVL	180(SP), R9
#define Ar8 MOVL	224(SP), R8
#define Ar9 MOVL	236(SP), DX
#define ArA MOVL	$80, BX
#define ArB MOVL	$81, BX
#define ArC MOVL	$92, CX
#define ArD MOVL	(DX)(DI*1), DI
#define ArE MOVL	(DX)(R13*1), R15
#define ArF MOVL	(DX)(R9*1), R8
#define ArG MOVL	(DX)(SI*1), R11
#define ArH MOVL	(R10)(DX*1), BX
#define ArI MOVL	(R10)(R13*1), R15
#define ArJ MOVL	(R10)(SI*1), R10
#define ArK MOVL	(R11)(DI*1), DI
#define ArL MOVL	(R11)(DX*1), R9
#define ArM MOVL	(R11)(R13*1), R13
#define ArN MOVL	(R11)(R15*1), R8
#define ArO MOVL	(R8)(AX*1), AX
#define ArP MOVL	(R8)(R15*1), R15
#define ArQ MOVL	(R8)(SI*1), R8
#define ArR MOVL	(SI)(DX*1), DI
#define ArS MOVL	(SI)(R12*1), R12
#define ArT MOVL	(SI)(R12*1), R13
#define ArU MOVL	(SI)(R13*1), R13
#define ArV MOVL	(SI)(R8*1), CX
#define ArW MOVL	(SI)(R9*1), R11
#define ArX MOVL	112(SP), CX
#define ArY MOVL	120(SP), R9
#define ArZ MOVL	124(SP), R8
#define Ara MOVL	$1804800, R11
#define Arb MOVL	$1804801, R11
#define Arc MOVL	$19, CX
#define Ard MOVL	$2, (R11)(DX*1)
#define Are MOVL	$21, CX
#define Arf MOVL	$22, CX
#define Arg MOVL	$27, CX
#define Arh MOVL	$28, CX
#define Ari MOVL	$29, CX
#define Arj MOVL	$33, DI
#define Ark MOVL	$34, AX
#define Arl MOVL	$35, AX
#define Arm MOVL	$36, AX
#define Arn MOVL	$37, AX
#define Aro MOVL	$38, AX
#define Arp MOVL	$39, AX
#define Arq MOVL	$40, AX
#define Arr MOVL	$48, (SI)(R8*1)
#define Ars MOVL	$55, CX
#define Art MOVL	$56, CX
#define Aru MOVL	$57, CX
#define Arv MOVL	$610, CX
#define Arw MOVL	$65534, CX
#define Arx MOVL	$77, BX
#define Ary MOVL	$78, BX
#define Arz MOVL	$79, BX
#define As XORL	CX, CX
#define As0 MOVL	652(SP), SI
#define As1 MOVL	660(SP), CX
#define As2 MOVL	660(SP), R13
#define As3 MOVL	668(SP), R9
#define As4 MOVL	68(SP), CX
#define As5 MOVL	68(SP), R13
#define As6 MOVL	72(SP), SI
#define As7 MOVL	84(SP), R10
#define As8 MOVL	84(SP), SI
#define As9 MOVL	92(SP), CX
#define AsA MOVL	532(SP), R12
#define AsB MOVL	536(SP), R11
#define AsC MOVL	540(SP), R12
#define AsD MOVL	544(SP), CX
#define AsE MOVL	560(SP), R12
#define AsF MOVL	560(SP), R13
#define AsG MOVL	564(SP), R12
#define AsH MOVL	572(SP), R8
#define AsI MOVL	576(SP), SI
#define AsJ MOVL	584(SP), R9
#define AsK MOVL	588(SP), R11
#define AsL MOVL	588(SP), SI
#define AsM MOVL	592(SP), R12
#define AsN MOVL	596(SP), R10
#define AsO MOVL	60(SP), R9
#define AsP MOVL	600(SP), BX
#define AsQ MOVL	604(SP), R8
#define AsR MOVL	620(SP), AX
#define AsS MOVL	620(SP), DX
#define AsT MOVL	620(SP), SI
#define AsU MOVL	628(SP), R12
#define AsV MOVL	64(AX), DX
#define AsW MOVL	64(AX), R10
#define AsX MOVL	64(DX), R10
#define AsY MOVL	648(SP), R12
#define AsZ MOVL	652(SP), DI
#define Asa MOVL	248(SP), DX
#define Asb MOVL	248(SP), R15
#define Asc MOVL	256(SP), R8
#define Asd MOVL	260(SP), R15
#define Ase MOVL	260(SP), R9
#define Asf MOVL	264(SP), R10
#define Asg MOVL	280(SP), CX
#define Ash MOVL	292(SP), CX
#define Asi MOVL	292(SP), R10
#define Asj MOVL	296(SP), SI
#define Ask MOVL	320(SP), R9
#define Asl MOVL	324(SP), CX
#define Asm MOVL	324(SP), R12
#define Asn MOVL	324(SP), R13
#define Aso MOVL	328(SP), DX
#define Asp MOVL	328(SP), R11
#define Asq MOVL	336(SP), R8
#define Asr MOVL	340(SP), DX
#define Ass MOVL	340(SP), R9
#define Ast MOVL	344(SP), AX
#define Asu MOVL	372(SP), BX
#define Asv MOVL	472(SP), AX
#define Asw MOVL	480(SP), AX
#define Asx MOVL	488(SP), DX
#define Asy MOVL	512(SP), AX
#define Asz MOVL	528(SP), R10
#define At MOVLQSX	(DI), DI
#define At0 MOVL	R9, 596(SP)
#define At1 MOVL	R9, 612(SP)
#define At2 MOVL	R9, 644(SP)
#define At3 MOVL	SI, (R8)(R9*1)
#define At4 MOVL	SI, 340(SP)
#define At5 MOVL	SI, 584(SP)
#define At6 MOVL	SI, 592(SP)
#define At7 MOVL	l0+8(FP), CX
#define At8 MOVL	l1+12(FP), SI
#define At9 MOVL R9, 28(SP)
#define AtA MOVL	R11, (R10)(R9*1)
#define AtB MOVL	R11, 260(SP)
#define AtC MOVL	R11, 64(DX)
#define AtD MOVL	R11, SI
#define AtE MOVL	R12, 148(SP)
#define AtF MOVL	R12, 60(SP)
#define AtG MOVL	R12, SI
#define AtH MOVL	R13, 276(SP)
#define AtI MOVL	R13, 312(SP)
#define AtJ MOVL	R13, R12
#define AtK MOVL	R15, (R10)(R9*1)
#define AtL MOVL	R15, AX
#define AtM MOVL	R15, SI
#define AtN MOVL	R8, (DX)(R9*1)
#define AtO MOVL	R8, 124(SP)
#define AtP MOVL	R8, 148(SP)
#define AtQ MOVL	R8, 160(SP)
#define AtR MOVL	R8, 480(SP)
#define AtS MOVL	R8, 72(SP)
#define AtT MOVL	R8, R13
#define AtU MOVL	R8, R15
#define AtV MOVL	R9, (R10)(AX*1)
#define AtW MOVL	R9, (R8)(R10*1)
#define AtX MOVL	R9, 100(SP)
#define AtY MOVL	R9, 136(SP)
#define AtZ MOVL	R9, 152(SP)
#define Ata MOVL	92(SP), R12
#define Atb MOVL	92(SP), R8
#define Atc MOVL	96(SP), R11
#define Atd MOVL	96(SP), R8
#define Ate MOVL	AX, (R10)(R15*1)
#define Atf MOVL	AX, R13
#define Atg MOVL	BX, (SI)(DX*1)
#define Ath MOVL	BX, 508(SP)
#define Ati MOVL	BX, 604(SP)
#define Atj MOVL	BX, 64(SP)
#define Atk MOVL	BX, R11
#define Atl MOVL	CX, (SI)(R9*1)
#define Atm MOVL	CX, 608(SP)
#define Atn MOVL	CX, 640(SP)
#define Ato MOVL	CX, R13
#define Atp MOVL	DI, 192(SP)
#define Atq MOVL	DI, 264(SP)
#define Atr MOVL	DI, 68(SP)
#define Ats MOVL	DX, 640(SP)
#define Att MOVL	R10, (R8)(R11*1)
#define Atu MOVL	R10, (SI)(R12*1)
#define Atv MOVL	R10, 284(SP)
#define Atw MOVL	R10, 392(SP)
#define Atx MOVL	R10, 80(SP)
#define Aty MOVL	R10, AX
#define Atz MOVL	R10, R15
#define Au SHLQ	$4, DI
#define Au0 MOVWLZX	(R9)(CX*1), R9
#define Au1 MOVWLZX	(SI)(CX*1), CX
#define Au2 MOVWLZX	(SI)(DX*1), R8
#define Au3 MOVWLZX	(SI)(R11*1), R11
#define Au4 MOVWLZX	(SI)(R13*1), R13
#define Au5 MOVWLZX	56(SP), AX
#define Au6 MOVWLZX	R10, R10
#define Au7 MOVWLZX	R9, R9
#define Au8 SHLL	$2, R13
#define Au9 SHLL	$2, R15
#define AuA MOVQ	728(SP), BX
#define AuB MOVQ	8(R10)(R9*1), DX
#define AuC MOVQ	AX, R15
#define AuD MOVQ	CX, 432(SP)
#define AuE MOVQ	DX, (R10)(R8*1)
#define AuF MOVQ	DX, 152(SP)
#define AuG MOVQ	DX, 344(SP)
#define AuH MOVQ	R10, 792(SP)
#define AuI MOVQ	R9, 168(DX)
#define AuJ MOVQ	R9, 464(SP)
#define AuK MOVQ	SI, (DX)(DI*1)
#define AuL MOVQ	SI, (DX)(R8*1)
#define AuM MOVQ	Ty0(SB), R12
#define AuN MOVQ	Ty1(SB), R8
#define AuO MOVQ	Ty4(SB), DI
#define AuP MOVQ	m+0(FP), R12
#define AuQ MOVQ	·_consts(SB), R8
#define AuR MOVQ	·_consts+8(SB), R10
#define AuS MOVW	$13, (DI)(R9*1)
#define AuT MOVW	$14, (SI)(DX*1)
#define AuU MOVW	$2, (DI)(R9*1)
#define AuV MOVW	$436, (DI)(R9*1)
#define AuW MOVW	$87, (DI)(R9*1)
#define AuX MOVWLZX	(R11)(BX*1), BX
#define AuY MOVWLZX	(R8)(DX*1), DX
#define AuZ MOVWLZX	(R8)(R15*1), R15
#define Aua MOVLQSX	(R11), R11
#define Aub MOVLQSX	SI, SI
#define Auc MOVQ	$0, (R10)(AX*1)
#define Aud MOVQ	$0, (R10)(R15*1)
#define Aue MOVQ	$0, (SI)(BX*1)
#define Auf MOVQ	$0, (SI)(DX*1)
#define Aug MOVQ	(DI)(SI*1), R10
#define Auh MOVQ	(DI)(SI*1), R11
#define Aui MOVQ	(DI), CX
#define Auj MOVQ	(R10)(R9*1), R11
#define Auk MOVQ	(R8)(DI*1), R12
#define Aul MOVQ	(R9)(SI*1), R8
#define Aum MOVQ	168(DX), R10
#define Aun MOVQ	32(CX), DI
#define Auo MOVQ	32(DX), DI
#define Aup MOVQ	336(SP), R8
#define Auq MOVQ	40(AX), DX
#define Aur MOVQ	40(AX), R12
#define Aus MOVQ	408(SP), R15
#define Aut MOVQ	424(SP), R11
#define Auu MOVQ	432(SP), CX
#define Auv MOVQ	464(SP), R9
#define Auw MOVQ	48(AX), DX
#define Aux MOVQ	48(AX), R12
#define Auy MOVQ	584(SP), DI
#define Auz MOVQ	696(SP), DI
#define Av ADJSP $-32
#define Av0 MOVBLZX	(DX)(SI*1), R8
#define Av1 MOVBLZX	(R10)(BX*1), BX
#define Av2 MOVBLZX	(R10)(CX*1), CX
#define Av3 MOVBLZX	(R10)(DI*1), DX
#define Av4 MOVBLZX	(R10)(R9*1), R11
#define Av5 MOVBLZX	(R11)(CX*1), CX
#define Av6 MOVBLZX	(R11)(R12*1), R12
#define Av7 MOVBLZX	(R11)(SI*1), SI
#define Av8 MOVBLZX	(R13)(SI*1), R13
#define Av9 MOVBLZX	(R8)(DI*1), DI
#define AvA LEAL	(R11)(R11*2), CX
#define AvB LEAL	(R11)(R12*1), R10
#define AvC LEAL	(R11)(R12*1), R13
#define AvD LEAL	(R11)(R13*1), R11
#define AvE LEAL	(R11)(R8*1), R15
#define AvF LEAL	(R12)(R12*4), R12
#define AvG LEAL	(R13)(R11*1), DX
#define AvH LEAL	(R13)(R13*4), R13
#define AvI LEAL	(R15)(BX*1), CX
#define AvJ LEAL	(R15)(BX*1), R9
#define AvK LEAL	(R15)(R11*4), R11
#define AvL LEAL	(R15)(R13*1), R10
#define AvM LEAL	(R15)(R15*2), BX
#define AvN LEAL	(R8)(R13*1), R10
#define AvO LEAL	(R9)(R9*1), R11
#define AvP MOVB	$0, (R10)(AX*1)
#define AvQ MOVB	$0, (R10)(R12*1)
#define AvR MOVB	$1, (R10)(R11*1)
#define AvS MOVB	$39, (DX)(R10*1)
#define AvT MOVB	R13B, (SI)(R15*1)
#define AvU MOVB	R9B, (DX)(R8*1)
#define AvV MOVBLZX	(CX)(DI*1), DI
#define AvW MOVBLZX	(CX)(DI*1), R8
#define AvX MOVBLZX	(CX)(R8*1), R8
#define AvY MOVBLZX	(DI)(DX*1), DX
#define AvZ MOVBLZX	(DX)(R9*1), R9
#define Ava SHLL	CX, R10
#define Avb SHLQ	$4, R11
#define Avc SHRL	$3, R10
#define Avd SHRL	$3, R12
#define Ave SHRL	$8, R10
#define Avf SUBL	SI, R10
#define Avg ADDL	(R10)(DI*1), R12
#define Avh ADDL	(R10)(R11*1), R9
#define Avi ADDL	(R10)(R12*1), R15
#define Avj ADDL	(R10)(R9*1), CX
#define Avk ADDL	(R10)(R9*1), DX
#define Avl ADDL	(R10)(R9*1), R15
#define Avm ADDL	(R10)(SI*1), DX
#define Avn ADDL	(R11)(DI*1), CX
#define Avo ADDL	(R8)(DX*1), R11
#define Avp ADDL	(R9)(R11*1), R10
#define Avq IMUL3L	$28, R10, R10
#define Avr LEAL	(AX)(R13*1), AX
#define Avs LEAL	(CX)(CX*2), R15
#define Avt LEAL	(CX)(R13*1), SI
#define Avu LEAL	(DI)(AX*8), R15
#define Avv LEAL	(DI)(DI*1), R11
#define Avw LEAL	(DI)(R13*1), R11
#define Avx LEAL	(R10)(DI*1), R12
#define Avy LEAL	(R10)(R9*1), DI
#define Avz LEAL	(R11)(R10*1), R9
#define Aw ADJSP $32
#define Aw0 MOVL	R13, (DX)(R12*1)
#define Aw1 MOVL	R13, (DX)(SI*1)
#define Aw2 MOVL	R8, (SI)(R11*1)
#define Aw3 MOVL	R9, (R10)(R12*1)
#define Aw4 MOVL	R9, (R10)(R13*1)
#define Aw5 MOVL	R9, (SI)(R11*1)
#define Aw6 MOVL	SI, (DX)(R13*1)
#define Aw7 MOVQ	$0, (R10)(R13*1)
#define Aw8 MOVQ	(CX)(R11*1), DX
#define Aw9 MOVQ	(DX)(R13*1), DI
#define AwA MOVL	(R10)(R12*1), R11
#define AwB MOVL	(R10)(SI*1), BX
#define AwC MOVL	(R10)(SI*1), R9
#define AwD MOVL	(R11)(DX*1), R8
#define AwE MOVL	(R11)(R8*1), R11
#define AwF MOVL	(R11)(R9*1), BX
#define AwG MOVL	(R12)(R8*1), R13
#define AwH MOVL	(R8)(DX*1), R13
#define AwI MOVL	(R8)(R12*1), R12
#define AwJ MOVL	(R9)(BX*1), R10
#define AwK MOVL	(R9)(DX*1), R11
#define AwL MOVL	(R9)(R10*1), SI
#define AwM MOVL	(SI)(R12*1), BX
#define AwN MOVL	(SI)(R8*1), R10
#define AwO MOVL	(SI)(R9*1), R10
#define AwP MOVL	AX, (R10)(BX*1)
#define AwQ MOVL	AX, (R10)(R11*1)
#define AwR MOVL	AX, (R10)(R9*1)
#define AwS MOVL	CX, (R10)(R9*1)
#define AwT MOVL	R10, (SI)(R9*1)
#define AwU MOVL	R11, (DX)(R8*1)
#define AwV MOVL	R11, (R10)(CX*1)
#define AwW MOVL	R11, (R8)(R12*1)
#define AwX MOVL	R11, (SI)(R10*1)
#define AwY MOVL	R12, (DX)(R10*1)
#define AwZ MOVL	R12, (DX)(R8*1)
#define Awa MOVBLZX	(R8)(R12*1), R12
#define Awb MOVBLZX	(R9)(DI*1), DI
#define Awc MOVBLZX	(SI)(R10*1), R10
#define Awd MOVBLZX	(SI)(R11*1), R11
#define Awe MOVBLZX	(SI)(R9*1), R8
#define Awf MOVL	$-1, (R10)(SI*1)
#define Awg MOVL	$0, (DX)(R12*1)
#define Awh MOVL	$0, (R11)(DX*1)
#define Awi MOVL	$19, (SI)(DI*1)
#define Awj MOVL	(CX)(R15*1), SI
#define Awk MOVL	(DI)(R10*1), R11
#define Awl MOVL	(DX)(R10*1), BX
#define Awm MOVL	(DX)(R11*1), R13
#define Awn MOVL	(DX)(R11*1), R15
#define Awo MOVL	(DX)(R13*1), CX
#define Awp MOVL	(DX)(R13*1), SI
#define Awq MOVL	(DX)(R9*1), R11
#define Awr MOVL	(DX)(SI*1), R13
#define Aws MOVL	(R10)(AX*1), CX
#define Awt MOVL	(R10)(AX*1), R11
#define Awu MOVL	(R10)(BX*1), BX
#define Awv MOVL	(R10)(BX*1), CX
#define Aww MOVL	(R10)(BX*1), R11
#define Awx MOVL	(R10)(CX*1), R11
#define Awy MOVL	(R10)(DI*1), R11
#define Awz MOVL	(R10)(DX*1), R10
#define Ax MOVQ	DI, CX
#define Ax0 MOVWLZX	(R10)(SI*1), R10
#define Ax1 MOVWLZX	(R11)(AX*1), AX
#define Ax2 MOVWLZX	(R11)(CX*1), CX
#define Ax3 MOVWLZX	(R11)(SI*1), SI
#define Ax4 MOVWLZX	(R8)(CX*1), CX
#define Ax5 MOVWLZX	(SI)(AX*1), CX
#define Ax6 MOVWLZX	(SI)(DX*1), DX
#define Ax7 MOVWLZX	(SI)(R10*1), R10
#define Ax8 MOVWLZX	(SI)(R12*1), R12
#define Ax9 MOVWLZX	(SI)(R9*1), R10
#define AxA MOVQ	·_consts+96(SB), R15
#define AxB MOVQ	·_consts+96(SB), R8
#define AxC MOVW	$13, (SI)(DX*1)
#define AxD MOVW	$14, (CX)(SI*1)
#define AxE MOVW	$14, (SI)(CX*1)
#define AxF MOVW	$15, (DI)(R9*1)
#define AxG MOVW	$26, (DI)(R9*1)
#define AxH MOVW	$403, (DI)(R9*1)
#define AxI MOVW	$404, (DI)(R9*1)
#define AxJ MOVW	$413, (DI)(R9*1)
#define AxK MOVW	$416, (DI)(R9*1)
#define AxL MOVW	$419, (DI)(R9*1)
#define AxM MOVW	$438, (DI)(R9*1)
#define AxN MOVW	$440, (DI)(R9*1)
#define AxO MOVW	$62, (DI)(R9*1)
#define AxP MOVW	$63, (DI)(R9*1)
#define AxQ MOVW	$66, (DI)(R9*1)
#define AxR MOVW	$67, (DI)(R9*1)
#define AxS MOVW	$76, (DI)(R9*1)
#define AxT MOVW	$85, (DI)(R9*1)
#define AxU MOVW	R11, (SI)(R8*1)
#define AxV MOVW	R12, (DX)(R11*1)
#define AxW MOVWLZX	(DX)(R11*1), R12
#define AxX MOVWLZX	(DX)(R9*1), R9
#define AxY MOVWLZX	(R10)(R11*1), CX
#define AxZ MOVWLZX	(R10)(R11*1), R13
#define Axa MOVQ	(DX)(R13*1), R13
#define Axb MOVQ	(R10)(AX*1), AX
#define Axc MOVQ	(R10)(R9*1), R9
#define Axd MOVQ	(R11)(R12*1), R12
#define Axe MOVQ	(R11)(R15*1), DX
#define Axf MOVQ	(R8)(R9*1), R11
#define Axg MOVQ	(R9)(SI*1), R11
#define Axh MOVQ	8(BX)(DX*1), DX
#define Axi MOVQ	8(CX)(R11*1), R11
#define Axj MOVQ	8(SI)(DI*1), SI
#define Axk MOVQ	8(SI)(R9*1), DX
#define Axl MOVQ	DX, (R10)(SI*1)
#define Axm MOVQ	R10, (SI)(R8*1)
#define Axn MOVQ	R11, (R10)(AX*1)
#define Axo MOVQ	R12, (R11)(DI*1)
#define Axp MOVQ	R13, (DX)(R15*1)
#define Axq MOVQ	R15, (R10)(DX*1)
#define Axr MOVQ	R9, (DX)(R10*1)
#define Axs MOVQ	R9, (DX)(R13*1)
#define Axt MOVQ	R9, (R8)(R10*1)
#define Axu MOVQ	·_consts+112(SB), R11
#define Axv MOVQ	·_consts+112(SB), R8
#define Axw MOVQ	·_consts+120(SB), DI
#define Axx MOVQ	·_consts+120(SB), SI
#define Axy MOVQ	·_consts+96(SB), DI
#define Axz MOVQ	·_consts+96(SB), R12
#define Ay LEAQ	-1(BX), R9
#define Az MOVL	l0+8(FP), R8
#define Ba MOVL CX, 12(SP)
#define Bb JMP	f8
#define Bc CMPQ	AX, BX
#define Bd MOVL	76(SP), DI
#define Be ADDQ	R9, DI
#define Bf CALL Hp0(SB)
#define Bg MOVQ 16(SP), AX
#define Bh MOVQ BX, 8(SP)
#define Bi CMPQ	R9, DI
#define Bj JMP	es
#define Bk LEAL	4(R8), R9
#define Bl MOVQ	8(R9)(DI*1), DX
#define Bm LEAL	12(R8), R9
#define Bn MOVL	72(SP), DI
#define Bo MOVQ	(R9)(DI*1), AX
#define Bp MOVQ	40(SI), R9
#define Bq MOVQ	48(SI), R9
#define Br MOVQ	R9, 168(SI)
#define Bs MOVL	60(SP), SI
#define Bt JNE	h2
#define Bu MOVQ	168(AX), SI
#define Bv JMP	fb
#define Bw MOVL	$1, DI
#define Bx MOVQ	32(AX), CX
#define By MOVQ	DX, 168(AX)
#define Bz MOVL	64(SP), DI
#define Ca MOVL	56(SP), R8
#define Cb MOVL	52(SP), SI
#define Cc TESTL	AX, AX
#define Cd MOVL	$1, CX
#define Ce CALL	SI
#define Cf JNE	g7
#define Cg SHLQ	$4, SI
#define Ch JMP	da
#define Ci MOVL	68(SP), DI
#define Cj MOVLQSX	(SI), SI
#define Ck MOVL	$1, DX
#define Cl MOVL	l0+8(FP), BX
#define Cm MOVL	l1+12(FP), BX
#define Cn MOVL	l1+12(FP), CX
#define Co MOVQ	32(AX), SI
#define Cp MOVQ	DX, AX
#define Cq MOVQ	(DX), SI
#define Cr MOVQ	AX, BX
#define Cs TESTL	R8, R8
#define Ct TESTQ	BX, BX
#define Cu JMP	e7
#define Cv MOVL DI, 16(SP)
#define Cw MOVQ	168(AX), BX
#define Cx MOVQ	m+0(FP), DX
#define Cy JNE	eb
#define Cz DECQ	BX
#define Da MOVL	$1, SI
#define Db TESTL	R11, R11
#define Dc MOVLQSX 16(SP), AX
#define Dd MOVQ	424(SP), DI
#define De MOVQ	BX, R8
#define Df JMP	g9
#define Dg MOVQ	CX, AX
#define Dh TESTL	CX, CX
#define Di MOVQ	Ty0(SB), BX
#define Dj MOVL	R8, R8
#define Dk MOVQ	CX, DI
#define Dl MOVQ	R8, BX
#define Dm MOVQ	32(AX), DX
#define Dn JMP	ba
#define Do MOVQ	32(AX), DI
#define Dp MOVL	52(SP), DI
#define Dq TESTL	DI, DI
#define Dr DECQ	R8
#define Ds MOVQ	m+0(FP), CX
#define Dt MOVL	92(SP), R9
#define Du MOVQ	SI, BX
#define Dv MOVL	l2+16(FP), DI
#define Dw MOVQ	SI, R9
#define Dx MOVL	192(SP), R8
#define Dy MOVQ	40(AX), R8
#define Dz MOVQ	48(AX), R8
#define Ea MOVQ	R8, 168(AX)
#define Eb MOVQ	SI, DX
#define Ec TESTL	R10, R10
#define Ed JMP	lb
#define Ee LEAQ	-1(BX), DX
#define Ef TESTL	R9, R9
#define Eg MOVQ	SI, R8
#define Eh MOVQ	m+0(FP), SI
#define Ei MOVLQSX 24(SP), AX
#define Ej MOVQ	152(SP), DI
#define Ek MOVL SI, 20(SP)
#define El MOVQ	32(DX), SI
#define Em MOVL	124(SP), SI
#define En JMP	gw
#define Eo JMP	le
#define Ep MOVL	52(SP), CX
#define Eq TESTL	R13, R13
#define Er TESTL	SI, SI
#define Es CMPQ	DI, SI
#define Et MOVQ	168(AX), CX
#define Eu CMPL	DI, $101
#define Ev CMPL	R8, $10
#define Ew MOVL	(SI)(DI*1), CX
#define Ex MOVQ	168(DX), BX
#define Ey CALL Fn11(SB)
#define Ez CMPQ	R8, SI
#define Fa DECQ	SI
#define Fb MOVL	$2264400, BX
#define Fc MOVQ	DI, BX
#define Fd MOVQ	R10, AX
#define Fe MOVL	52(SP), DX
#define Ff MOVQ	R8, AX
#define Fg JMP	c3
#define Fh MOVL	$118, BX
#define Fi MOVQ	424(SP), SI
#define Fj MOVL	CX, BX
#define Fk MOVL	R9, R9
#define Fl MOVL	l0+8(FP), R12
#define Fm MOVQ	168(AX), R8
#define Fn MOVW	$11, (DI)(R9*1)
#define Fn11 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn11
#define Fn15 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn15
#define Fn18 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn18
#define Fn189 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn189
#define Fn19 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn19
#define Fn195 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn195
#define Fn20 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn20
#define Fn201 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn201
#define Fn205 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn205
#define Fn23 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn23
#define Fn241 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn241
#define Fn248 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn248
#define Fn250 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn250
#define Fn259 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn259
#define Fn267 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn267
#define Fn27 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn27
#define Fn31 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn31
#define Fn312 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn312
#define Fn315 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn315
#define Fn316 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn316
#define Fn317 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn317
#define Fn327 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn327
#define Fn336 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn336
#define Fn342 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn342
#define Fn353 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn353
#define Fn407 github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn407
#define Fo CMPL	DI, $59
#define Fp JMP	ld
#define Fq MOVL	(SI)(DI*1), R8
#define Fr MOVL	CX, CX
#define Fs ADDQ	R8, SI
#define Ft ANDL	$-33, DI
#define Fu MOVL	112(SP), R8
#define Fv MOVL	192(SP), DI
#define Fw MOVL	SI, SI
#define Fx MOVQ	R9, BX
#define Fy JEQ	dn
#define Fz MOVL	56(SP), DI
#define Ga TESTL	DX, DX
#define Gb MOVL	112(SP), DI
#define Gc MOVL	R8, R9
#define Gd MOVQ	R9, AX
#define Ge MOVQ	SI, 168(AX)
#define Gf DECQ	168(AX)
#define Gg JMP	ed
#define Gh LEAQ	-1(R8), DX
#define Gi MOVL	(R10)(R9*1), R9
#define Gj MOVL	R10, R10
#define Gk MOVQ	40(AX), SI
#define Gl MOVQ	48(AX), SI
#define Gm CMPL	R8, $6
#define Gn MOVL	56(SP), CX
#define Go MOVL	DI, CX
#define Gp MOVLQSX	(R9), R9
#define Gq MOVQ	40(AX), DI
#define Gr MOVQ	48(AX), DI
#define Gs SHLQ	$4, R9
#define Gt XORL	AX, AX
#define Gu ADDQ	R9, SI
#define Gv MOVL	DI, R8
#define Gw ADDL	$-65, DI
#define Gx CMPL	DI, $10
#define Gy CMPL	DI, $26
#define Gz MOVL	(R10)(R11*1), R11
#define Ha MOVL	180(SP), CX
#define Hb MOVL	R15, R15
#define Hc MOVQ	32(CX), SI
#define Hd MOVQ	8(DI)(SI*1), DX
#define He CMPQ	R10, BX
#define Hf JMP	h9
#define Hg MOVL	620(SP), R13
#define Hh MOVL	R13, R13
#define Hi MOVQ	168(AX), R9
#define Hj MOVQ	40(AX), R9
#define Hk MOVQ	48(AX), R9
#define Hl MOVQ	R9, 168(AX)
#define Hm CMPL	R10, $1
#define Hn CMPL	R11, $1
#define Ho JMP	h7
#define Hp MOVL	192(SP), R10
#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hq MOVL	64(SP), BX
#define Hr MOVQ	CX, SI
#define Hs MOVQ	R12, AX
#define Ht CMPL	DI, $116
#define Hu CMPL	R10, R11
#define Hv MOVQ	AX, R8
#define Hw MOVQ	R11, AX
#define Hx TESTQ	R8, R8
#define Hy XORL	R8, R8
#define Hz CMPL	DI, $1
#define Ia MOVL	DX, BX
#define Ib MOVL	l1+12(FP), R9
#define Ic MOVQ	424(SP), R10
#define Id MOVQ	AX, SI
#define Ie MOVQ	CX, 168(AX)
#define If TESTQ	SI, SI
#define Ig ADDL	$2, R8
#define Ih CMPL	R8, $1
#define Ii CMPQ	R9, SI
#define Ij JMP	ha
#define Ik MOVBLZX	(R9)(R10*1), R10
#define Il MOVBLZX	R8B, R8
#define Im MOVL	(R10)(DX*1), DX
#define In MOVL	140(SP), SI
#define Io MOVL	612(SP), R9
#define Ip MOVL	DX, DX
#define Iq MOVQ	AX, CX
#define Ir XORL	R9, R9
#define Is CMPL	R8, $5
#define It CMPL	R9, $10
#define Iu CMPQ	R8, R9
#define Iv LEAL	-48(R8), R9
#define Iw MOVBLZX	DIB, DI
#define Ix MOVL	144(SP), R8
#define Iy MOVL	R8, R11
#define Iz MOVWLZX	(R11)(DI*1), R11
#define Ja XORL	R11, R11
#define Jb CMPL	R10, $32
#define Jc CMPL	R8, $9
#define Jd CMPQ	R11, BX
#define Je JMP	c1
#define Jf LEAL	-9(R10), R8
#define Jg MOVL	112(SP), R10
#define Jh MOVL	R11, R11
#define Ji MOVL	R12, R12
#define Jj MOVQ	DI, SI
#define Jk MOVWLZX	(R8)(DI*1), R8
#define Jl ADDL	$-97, R8
#define Jm JMP	b2
#define Jn MOVL	548(SP), DX
#define Jo MOVL	72(SP), R8
#define Jp MOVL	AX, AX
#define Jq MOVL	DI, DI
#define Jr MOVL	DX, DI
#define Js MOVL	R11, AX
#define Jt MOVL	R8, 64(AX)
#define Ju MOVQ	R10, 168(AX)
#define Jv RET
#define Jw SETNE	DIB
#define Jx XORL	R10, R10
#define Jy ADDL	$4, CX
#define Jz CALL Fn189(SB)
#define Ka CMPL	DI, $105
#define Kb CMPL	DI, $114
#define Kc CMPL	R9, $6
#define Kd INCL	R9
#define Ke JMP	gb
#define Kf LEAL	-65(R8), R9
#define Kg LEAQ	-1(BX), R8
#define Kh MOVL	(R10)(R15*1), R15
#define Ki MOVL	140(SP), R9
#define Kj MOVL	308(SP), R15
#define Kk MOVL	AX, CX
#define Kl MOVL	R9, R11
#define Km MOVQ	40(AX), R10
#define Kn MOVQ	48(AX), R10
#define Ko MOVQ	DI, 168(AX)
#define Kp MOVQ	DX, CX
#define Kq SHLQ	$4, R8
#define Kr CMPL	DI, $97
#define Ks CMPL	R8, $2
#define Kt JMP	ky
#define Ku LEAQ	-1(BX), R10
#define Kv MOVBLZX	SIB, SI
#define Kw MOVL	64(SP), R8
#define Kx MOVL	R11, CX
#define Ky MOVL	l1+12(FP), DI
#define Kz MOVL	l1+12(FP), R10
#define La MOVQ	(DI)(SI*1), R8
#define Lb MOVQ	R8, SI
#define Lc TESTL	R12, R12
#define Ld XORL	DI, DI
#define Le XORL	SI, SI
#define Lf CALL	DI
#define Lg DECQ	DI
#define Lh MOVL	348(SP), SI
#define Li MOVL	R8, DI
#define Lj MOVL	l1+12(FP), DX
#define Lk MOVLQSX	(CX), CX
#define Ll MOVLQSX	(R8), R8
#define Lm MOVQ	168(DX), R8
#define Ln MOVQ	224(SP), DI
#define Lo MOVQ	BX, R9
#define Lp MOVQ	CX, DX
#define Lq SHLQ	$4, CX
#define Lr TESTL	BX, BX
#define Ls CMPL	DI, $110
#define Lt CMPL	R8, $101
#define Lu CMPQ	R8, DI
#define Lv CMPQ	R9, BX
#define Lw MOVL	(R10)(AX*1), AX
#define Lx MOVL	CX, DX
#define Ly MOVL	CX, R10
#define Lz MOVQ	(SI), DI
#define Ma MOVQ	BX, R10
#define Mb ANDL	$3, R9
#define Mc CALL Hp1(SB)
#define Md CMPL	R9, $1
#define Me JMP	cn
#define Mf MOVL	(R10)(R13*1), R13
#define Mg MOVL	100(SP), R9
#define Mh MOVL	112(SP), SI
#define Mi MOVL	444(SP), R10
#define Mj MOVL	536(SP), CX
#define Mk MOVL	60(SP), DX
#define Ml MOVL	96(SP), R10
#define Mm MOVL	DX, CX
#define Mn MOVL	R10, BX
#define Mo MOVL	R13, BX
#define Mp MOVL	SI, CX
#define Mq MOVL	l1+12(FP), R13
#define Mr MOVL	l2+16(FP), R12
#define Ms MOVQ	(R8)(SI*1), R9
#define Mt MOVQ	32(SI), DI
#define Mu SETNE	SIB
#define Mv TESTL	R15, R15
#define Mw ADDL	$4, R8
#define Mx CMPL	DI, $95
#define My CMPQ	R10, SI
#define Mz JMP	c5
#define Na JNE	ha
#define Nb MOVL	$1, R8
#define Nc MOVL	(DX)(R8*1), R8
#define Nd MOVL	(R10)(CX*1), CX
#define Ne MOVL	120(SP), DI
#define Nf MOVL	124(SP), R11
#define Ng MOVL	192(SP), SI
#define Nh MOVL	276(SP), R13
#define Ni MOVL	344(SP), R11
#define Nj MOVL	348(SP), DI
#define Nk MOVL	64(SP), SI
#define Nl MOVL	656(SP), R13
#define Nm MOVL	84(SP), R12
#define Nn MOVL	AX, DI
#define No MOVL	DI, BX
#define Np MOVL	l2+16(FP), R8
#define Nq MOVQ	(SI), CX
#define Nr MOVQ	168(AX), DI
#define Ns MOVQ	8(R8)(SI*1), DX
#define Nt MOVQ	AX, DX
#define Nu MOVQ	CX, R8
#define Nv MOVWLZX	(R10)(AX*1), AX
#define Nw XORL	BX, BX
#define Nx ADDL	$4, R9
#define Ny ANDL	$-33, R8
#define Nz CMPL	DI, $108
#define Oa CMPL	DI, $111
#define Ob CMPL	R8, $108
#define Oc CMPL	R8, R10
#define Od CMPQ	R9, R8
#define Oe JEQ	cq
#define Of JGE	a0
#define Og JMP	a2
#define Oh JMP	gc
#define Oi JNE	le
#define Oj LEAQ	-1(BX), CX
#define Ok MOVL	$1, AX
#define Ol MOVL	$24, BX
#define Om MOVL	(R11)(CX*1), CX
#define On MOVL	100(SP), DX
#define Oo MOVL	116(SP), R11
#define Op MOVL	132(SP), BX
#define Oq MOVL	140(SP), BX
#define Or MOVL	256(SP), SI
#define Os MOVL	600(SP), R15
#define Ot MOVL	608(SP), DI
#define Ou MOVL	l0+8(FP), R15
#define Ov MOVL	l1+12(FP), R8
#define Ow MOVLQSX l0+8(FP), BX
#define Ox MOVLQSX l1+12(FP), CX
#define Oy MOVQ	168(CX), DI
#define Oz MOVQ	424(SP), R8
#define Pa MOVQ	8(R9)(SI*1), DX
#define Pb MOVQ	R10, BX
#define Pc MOVQ m+0(FP), AX
#define Pd NO_LOCAL_POINTERS
#define Pe CMPL	R11, R9
#define Pf CMPL	R15, R10
#define Pg CMPQ	R12, BX
#define Ph CMPQ	R8, BX
#define Pi JMP	c0
#define Pj JNE	dm
#define Pk JNE	fd
#define Pl LEAQ	-1(SI), DX
#define Pm MOVBLZX	(R9)(SI*1), SI
#define Pn MOVBLZX	(SI)(R8*1), R9
#define Po MOVL	(R8)(DI*1), R8
#define Pp MOVL	(R8)(R9*1), R9
#define Pq MOVL	180(SP), BX
#define Pr MOVL	264(SP), DI
#define Ps MOVL	300(SP), SI
#define Pt MOVL	R11, R12
#define Pu MOVL	R9, R12
#define Pv MOVQ	168(AX), DX
#define Pw MOVQ	168(CX), BX
#define Px MOVQ	424(SP), R15
#define Py MOVQ	736(SP), R15
#define Pz ADDL	$-48, R8
#define Qa ADDQ	32(AX), CX
#define Qb CMPL	R8, $95
#define Qc CMPL	R8, $97
#define Qd CMPL	SI, $61
#define Qe JMP	an
#define Qf JMP	el
#define Qg JMP	gz
#define Qh JMP	pd
#define Qi JNE	ap
#define Qj LEAL	2(R9), R8
#define Qk LEAQ	-1(R10), DX
#define Ql MOVL	$-2, R8
#define Qm MOVL	$1, BX
#define Qn MOVL	(DX)(R10*1), R10
#define Qo MOVL	296(SP), AX
#define Qp MOVL	484(SP), R9
#define Qq MOVL	492(SP), DX
#define Qr MOVL	628(SP), R11
#define Qs MOVL	64(SP), DX
#define Qt MOVL	84(SP), R9
#define Qu MOVL	R10, CX
#define Qv MOVL	R8, R12
#define Qw MOVL R8, 24(SP)
#define Qx MOVQ	168(AX), R10
#define Qy MOVQ	168(CX), SI
#define Qz MOVQ	8(R8)(R9*1), DX
#define Ra MOVQ	DI, AX
#define Rb MOVQ	DX, R11
#define Rc MOVQ	R8, DX
#define Rd MOVQ	R8, R9
#define Re MOVWLZX	(R10)(DX*1), DX
#define Rf XCHGL	AX, AX
#define Rg XORL	R12, R12
#define Rh XORL	R15, R15
#define Ri ADDL	$-48, DI
#define Rj ADDL	$2, R9
#define Rk ADDL	$4, SI
#define Rl ADDQ	DI, SI
#define Rm BTL	$0, R9
#define Rn CMPL	DI, $117
#define Ro CMPL	DI, $99
#define Rp CMPL	R8, $39
#define Rq CMPL	R8, $47
#define Rr CMPQ	R10, R9
#define Rs CMPQ	SI, CX
#define Rt CMPQ	SI, DI
#define Ru JMP	ct
#define Rv JMP	do
#define Rw JMP	eg
#define Rx JMP	p3
#define Ry JNE	a1
#define Rz JNE	by
#define Sa JNE	pd
#define Sb MOVB	R9B, (SI)(R8*1)
#define Sc MOVL	$-2, R9
#define Sd MOVL	(R11)(DX*1), DX
#define Se MOVL	(R8)(R10*1), R10
#define Sf MOVL	124(SP), BX
#define Sg MOVL	268(SP), CX
#define Sh MOVL	272(SP), R15
#define Si MOVL	280(SP), R12
#define Sj MOVL	320(SP), DI
#define Sk MOVL	344(SP), R10
#define Sl MOVL	348(SP), R8
#define Sm MOVL	500(SP), AX
#define Sn MOVL	652(SP), R12
#define So MOVL	664(SP), CX
#define Sp MOVL	CX, SI
#define Sq MOVL	R11, BX
#define Sr MOVL	R12, R11
#define Ss MOVL	R8, CX
#define St MOVL	SI, BX
#define Su MOVL	SI, DX
#define Sv MOVL	l0+8(FP), DI
#define Sw MOVL	l0+8(FP), R11
#define Sx MOVQ	(R9)(SI*1), R10
#define Sy MOVQ	(SI)(CX*1), DI
#define Sz MOVQ	8(SI)(CX*1), DX
#define Ta MOVQ	Ty1(SB), SI
#define Tb MOVQ	Ty3(SB), BX
#define Tbnd ·gcasmTrapBounds
#define Tc XORL	R13, R13
#define Td ADDL	$4, DX
#define Te ADDQ	DI, R9
#define Tf CMPL	DI, $115
#define Tg CMPL	DI, $42
#define Th CMPL	DI, $46
#define Ti CMPL	DI, $92
#define Tj CMPL	R8, $114
#define Tk CMPL	R8, $116
#define Tl CMPL	R8, $192
#define Tm CMPL	R8, $26
#define Tn CMPL	R8, $45
#define To CMPL	SI, $1
#define Tp CMPQ	R11, SI
#define Tq CMPQ	SI, R9
#define Tr DECQ	R10
#define Ts INCL	R10
#define Tsig ·gcasmTrapIndirectSig
#define Tt JMP	cq
#define Tu JMP	de
#define Tv JMP	e6
#define Tw JMP	g4
#define Tx LEAQ	-1(BX), R11
#define Ty LEAQ	-1(R9), DX
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Tz MOVBLZX	CL, CX
#define Ua MOVBLZX	R11B, R11
#define Ub MOVL	$1, R12
#define Uc MOVL	$155, BX
#define Ud MOVL	$31, BX
#define Ue MOVL	148(SP), DI
#define Uf MOVL	272(SP), AX
#define Ug MOVL	308(SP), R11
#define Uh MOVL	332(SP), R15
#define Ui MOVL	344(SP), R8
#define Uj MOVL	380(SP), R8
#define Uk MOVL	400(SP), R13
#define Ul MOVL	508(SP), R15
#define Um MOVL	564(SP), CX
#define Un MOVL	632(SP), R12
#define Uo MOVL	64(SP), CX
#define Up MOVL	652(SP), R15
#define Uq MOVL	656(SP), R11
#define Ur MOVL	76(SP), AX
#define Us MOVL	96(SP), CX
#define Ut MOVL	CX, AX
#define Uu MOVL	CX, DI
#define Uv MOVL	R11, 344(SP)
#define Uw MOVL	R12, R8
#define Ux MOVL	R8, R10
#define Uy MOVL	R9, 64(AX)
#define Uz MOVL	R9, DX
#define Va MOVQ	(SI)(R10*1), R11
#define Vb MOVQ	160(SP), DI
#define Vc MOVQ	40(AX), R11
#define Vd MOVQ	48(AX), R11
#define Ve MOVQ	792(SP), R10
#define Vf MOVQ	8(SI)(R10*1), DX
#define Vg MOVQ	BX, AX
#define Vh MOVQ	DI, DX
#define Vi MOVQ	R11, 168(AX)
#define Vj MOVQ	R8, DI
#define Vk MOVQ	Ty0(SB), R8
#define Vl MOVQ	Ty0(SB), SI
#define Vm MOVWLZX	(R10)(R9*1), R9
#define Vn ADDL	$4, DI
#define Vo CALL Fn195(SB)
#define Vp CALL Fn201(SB)
#define Vq CALL Fn205(SB)
#define Vr CMPL	DI, $2
#define Vs CMPL	DI, $3
#define Vt CMPL	R8, $28
#define Vu CMPL	R8, $48
#define Vv DECL	R15
#define Vw DECQ	R9
#define Vx JMP	bo
#define Vy JMP	rl
#define Vz JNE	ee
#define Wa LEAL	-192(R10), R8
#define Wb LEAL	-65(R10), R8
#define Wc LEAL	-95(R10), R8
#define Wd MOVBLZX	DL, DX
#define We MOVL	$1024, CX
#define Wf MOVL	$64, BX
#define Wg MOVL	$8, CX
#define Wh MOVL	(CX)(SI*1), DI
#define Wi MOVL	(R10)(DI*1), DI
#define Wj MOVL	(SI)(DI*1), BX
#define Wk MOVL	116(SP), R9
#define Wl MOVL	168(SP), R13
#define Wm MOVL	276(SP), R12
#define Wn MOVL	336(SP), R13
#define Wo MOVL	500(SP), CX
#define Wp MOVL	604(SP), BX
#define Wq MOVL	616(SP), CX
#define Wr MOVL	620(SP), R9
#define Ws MOVL	68(SP), DX
#define Wt MOVL	AX, BX
#define Wu MOVL	CX, R12
#define Wv MOVL	R9, R8
#define Ww MOVQ	(R10)(DX*1), DX
#define Wx MOVQ	(SI)(R11*1), R12
#define Wy MOVQ	416(SP), DI
#define Wz MOVQ	424(SP), BX
#define Xa MOVQ	640(SP), SI
#define Xb MOVQ	768(SP), CX
#define Xc MOVQ	768(SP), R13
#define Xd MOVQ	8(SI)(DI*1), DX
#define Xe MOVQ	AX, R10
#define Xf MOVW	$417, (DI)(R9*1)
#define Xg MOVWLZX	(R10)(CX*1), CX
#define Xh MOVWLZX	(R10)(R11*1), R11
#define Xi MOVWLZX	(R10)(R8*1), R8
#define Xj SHLL	$2, CX
#define Xk TESTQ	R10, R10
#define Xl ADDQ	SI, CX
#define Xm CALL Fn23(SB)
#define Xn CALL Fn241(SB)
#define Xo CALL Fn27(SB)
#define Xp CMPL	AX, $1
#define Xq CMPL	DI, $34
#define Xr CMPL	DI, $4
#define Xs CMPL	DI, $41
#define Xt CMPL	DI, $6
#define Xu CMPL	R8, $115
#define Xv CMPL	R8, $42
#define Xw DECQ	DX
#define Xx JEQ	fd
#define Xy JEQ	g9
#define Xz JGE	a3
#define Ya JMP	d3
#define Yb JMP	d9
#define Yc JMP	f4
#define Yd JMP	gk
#define Ye JMP	k8
#define Yf LEAL	-48(R8), DI
#define Yg LEAL	-49(R10), R8
#define Yh LEAL	-9(R8), R9
#define Yi LEAL	8(BX), CX
#define Yj LEAQ	-1(BX), DI
#define Yk MOVL	$0, R9
#define Yl MOVL	$1, R9
#define Ym MOVL	$14, BX
#define Yn MOVL	$20, BX
#define Yo MOVL	$37, BX
#define Yp MOVL	$38, BX
#define Yq MOVL	$41, BX
#define Yr MOVL	$99, BX
#define Ys MOVL	(DX)(R10*1), R11
#define Yt MOVL	(R10)(SI*1), SI
#define Yu MOVL	(R8)(CX*1), CX
#define Yv MOVL	(R8)(DI*1), DI
#define Yw MOVL	(R9)(R10*1), R11
#define Yx MOVL	(SI)(R8*1), R8
#define Yy MOVL	108(SP), R8
#define Yz MOVL	144(SP), R10
#define Za MOVL	180(SP), R10
#define Zb MOVL	224(SP), AX
#define Zc MOVL	276(SP), R15
#define Zd MOVL	368(SP), DI
#define Ze MOVL	436(SP), R12
#define Zf MOVL	456(SP), R12
#define Zg MOVL	492(SP), R11
#define Zh MOVL	512(SP), R11
#define Zi MOVL	552(SP), R13
#define Zj MOVL	556(SP), R10
#define Zk MOVL	596(SP), R11
#define Zl MOVL	620(SP), R10
#define Zm MOVL	64(AX), SI
#define Zn MOVL	664(SP), R15
#define Zo MOVL	72(SP), R10
#define Zp MOVL	88(SP), DX
#define Zq MOVL	88(SP), R8
#define Zr MOVL	88(SP), R9
#define Zs MOVL	BX, R8
#define Zt MOVL	CX, R11
#define Zu MOVL	CX, R8
#define Zv MOVL	DI, R9
#define Zw MOVL	R11, DI
#define Zx MOVL	R12, DI
#define Zy MOVL	R13, CX
#define Zz MOVL	R9, DI

TEXT ·Fn116(SB), $216-28
Pd;Pc;Ow;Ox;Af5;Bu;If;Of;Du;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Id;Ab;a0:;Ant;AiB;AkH;Abx;LEAL	30(DI), R10;MOVBLZX	(R10)(R8*1), R11;Db;Ry;LEAL	31(DI), R11;AcU;Db;Ry;LEAL	32(DI), R11;AcU;Db;Ry;LEAL	33(DI), R11;AcU;Db;Ry;LEAL	34(DI), R11;AcU;Db;Ry;LEAL	35(DI), R11;AcU;Db;Ry;LEAL	36(DI), R11;AcU;Db;Ry;LEAL	37(DI), R11;AcU;Hn;JNE	b1;a1:;LEAL	15(BX), R11;Wu;AwG;MOVBLZX	(R11)(R8*1), R15;CMPL	R13, $9;JNE	a2;Tc;JMP	a3;a2:;LEAL	1(R15), R13;ANDL	$3, R13;a3:;MOVB	R13B, (R8)(R11*1);LEAL	8(CX), R13;ADDQ	R13, R8;Ll;Fa;Ge;Gl;AkA;JLS	gn;Gk;Kq;MOVQ	(R8)(SI*1), R15;Ns;Vl;CMPQ	R15, SI;JNE	gm;Ane;MOVL	R10, 148(SP);AmZ;MOVQ	R12, 152(SP);MOVL	R13, 140(SP);Cq;Fj;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $33;AcK;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gl;Km;Cg;Va;Vf;Di;Jd;JNE	gk;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $45;JEQ	ac;LEAL	-65(CX), R8;CMPL	R8, $25;JLS	a8;CMPL	CX, $91;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gj;Km;Cg;Va;Vf;Di;Jd;JNE	gi;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $67;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gh;Km;Cg;Va;Vf;Di;Jd;JNE	gg;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $68;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gf;Km;Cg;Va;Vf;Di;Jd;JNE	ge;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $65;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gd;Km;Cg;Va;Vf;Di;Jd;JNE	gc;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $84;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	gb;Km;Cg;Va;Vf;Di;Jd;JNE	ga;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $65;Qi;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	g9;Km;Cg;Va;Vf;Di;Jd;JNE	g8;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Ew;Cw;CMPL	CX, $91;Qi;Np;LEAL	35(R8), R9;AaU;Md;JEQ	a4;MOVL	$91, CX;JMP	at;a4:;Al7;Aqw;Aaz;Ab8;Aqp;Ar1;Rl;Cj;Yj;Ko;Gr;Es;JLS	g7;Gq;Cg;Ajd;Xd;Di;Ph;JNE	g6;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ky;Vn;Az;AkO;Qx;MOVW	$35, (SI)(DI*1);Aqx;Dq;JEQ	a5;Dt;Cd;Ad6;Jm;a5:;Ana;ArR;Bk;ArW;AoT;JEQ	a6;AkW;Abc;JMP	a7;a6:;AuF;LEAL	8(R8), DX;AiT;LEAQ	-1(R10), R8;Apw;Dq;Wg;AoF;Atl;AhW;Ea;Xj;Ah;An;Ba;Xm;Dc;Cx;El;Aum;Ue;Abt;Ej;Fq;Kk;Cp;Vh;Li;a7:;ApO;Atg;Aps;Fr;Alx;Dt;Cd;Ad6;Jm;a8:;Np;LEAL	34(R8), R9;AaU;Md;JNE	aq;Al7;Aqw;Aaz;Ab8;Aqp;Ar1;Rl;Cj;Yj;Ko;Gr;Es;JLS	g5;Gq;Cg;Ajd;Xd;Di;Ph;JNE	g4;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ky;Vn;Az;AkO;Qx;MOVW	$34, (SI)(DI*1);Aqx;Dq;JEQ	a9;Dt;Cd;Ad6;Jm;a9:;Ana;ArR;Bk;ArW;AoT;JEQ	aa;AkW;Abc;JMP	ab;aa:;AuF;Qk;AjN;AtP;Apw;Dq;Wg;AoF;Atl;AhX;By;Xj;Ah;An;Ba;Xm;Dc;Cx;El;Aum;Ue;Abt;Ej;Fq;Kk;Cp;Vh;Li;ab:;ApO;Atg;Aps;Fr;Alx;Dt;Cd;Ad6;Jm;ac:;Az;AkO;MOVL	R9, 148(SP);Aqy;Hm;JEQ	af;Kz;LEAL	12(R10), R11;AgC;Cj;Tx;Vi;Vd;Tp;JLS	g3;Vc;Cg;Wx;Aah;Ao;Pg;JNE	g2;Al;Mn;Av;Aj;Aw;Ab;Bx;MOVQ	152(SP), SI;Wh;Ix;MOVBLZX	(CX)(R8*1), R9;CMPL	DI, $9;JNE	ad;Ld;JMP	ae;ad:;ApS;ANDL	$3, DI;ae:;Cw;Az;Yz;Hr;AmU;Kl;Ej;Afr;JMP	ag;af:;Yz;AaR;ApR;ANDL	$3, R12;ag:;MOVB	R12B, (SI)(R10*1);MOVL	140(SP), R12;ADDQ	R12, SI;Cj;LEAQ	-1(BX), R13;MOVQ	R13, 168(AX);MOVQ	48(AX), R13;CMPQ	R13, SI;JLS	g1;MOVQ	40(AX), R13;Cg;MOVQ	(SI)(R13*1), R15;MOVQ	8(SI)(R13*1), DX;Di;CMPQ	R15, BX;JNE	g0;MOVL	R11, 96(SP);Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Fq;Hi;Tn;JEQ	ah;As;Ajp;Dt;Jm;ah:;Np;ADDL	$32, R8;AaT;Ih;JEQ	ai;As;Ajp;Dt;Jm;ai:;Ix;AaS;Ts;Aev;Ahd;Al6;Aet;Cj;Vw;Hl;Hk;Ii;JLS	fz;Hj;Cg;AdT;Axk;Di;He;JNE	fy;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Afj;Fm;AeH;JEQ	aj;Acd;JEQ	aj;Ue;MOVBLZX	(SI)(DI*1), R9;Ef;JNE	ak;Cm;LEAL	12(BX), R9;Gu;Cj;Dr;Ea;Dz;Ez;JLS	fx;Dy;Cg;Aab;Ad2;Ta;Ii;JNE	fw;Al;Av;Aj;Aw;Ab;Co;Fm;Ue;JMP	ak;aj:;MOVL	144(SP), DX;AdI;MOVB	DIB, (SI)(DX*1);Ue;ak:;Lj;Td;MOVW	$32, (SI)(DX*1);MOVBLZX	(SI)(DI*1), DX;Ga;JEQ	al;Dt;Cd;Lb;Jm;al:;Anl;Jr;Abd;LEAL	4(DX), R10;Adm;Pe;JEQ	am;LEAL	8(DX), CX;Abc;Qe;am:;MOVQ	DI, 152(SP);Ahc;AjK;AiT;LEAL	(R9)(R9*1), R8;Ef;Wg;CMOVLNE	R8, CX;AmQ;AhW;Ko;Xj;Ah;An;Ba;Xm;Dc;Cx;El;Lm;Ue;Abt;Ej;Abd;Kk;Cp;an:;LEAL	1(R9), DX;MOVL	DX, (SI)(DI*1);LEAL	(CX)(R9*4), CX;Fr;Alx;Dt;Cd;Lb;Jm;ao:;CMPL	CX, $63;JEQ	as;ap:;CMPL	CX, $47;JEQ	ar;Np;aq:;Aa;JMP	au;ar:;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	fv;Km;Cg;Va;Vf;Di;Jd;JNE	fu;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Ew;Np;Ck;JMP	au;as:;Np;LEAL	33(R8), R9;AaU;Md;JEQ	ax;MOVL	$63, CX;at:;Aa;au:;Aca;JLS	av;Acb;SETCS	R9B;AaV;JMP	aw;av:;Ly;Ave;Agl;ADDL	R11, R10;Awc;SHLL	$5, R10;Wu;Avd;AjW;ORL	R10, R12;AvB;MOVBLZX	(SI)(R10*1), R9;Aew;SHRL	CX, R9;Aap;aw:;Ef;JEQ	b5;MOVL	DX, 60(SP);As;JMP	b7;ax:;Al7;Aqw;Aaz;Ab8;Aqp;Ar1;Rl;Cj;Yj;Ko;Gr;Es;JLS	b4;Gq;Cg;Ajd;Xd;Di;Ph;JNE	b3;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ky;Vn;Az;AkO;Qx;MOVW	$33, (SI)(DI*1);Aqx;Dq;JEQ	ay;Dt;Cd;Ad6;Jm;ay:;Ana;ArR;Bk;ArW;AoT;JEQ	az;AkW;Abc;JMP	b0;az:;AuF;Qk;AjN;AtP;Apw;Dq;Wg;AoF;Atl;AhX;By;Xj;Ah;An;Ba;Xm;Dc;Cx;El;Aum;Ue;Abt;Ej;Fq;Kk;Cp;Vh;Li;b0:;ApO;Atg;Aps;Fr;Alx;Dt;Cd;Ad6;Jm;b1:;As;b2:;Uy;Ge;Ut;Anm;Jv;b3:;Ff;Ag;Af;b4:;Ae;b5:;Dt;As;Ak;Jm;b6:;Mk;Np;Gn;b7:;AiP;Cz;Ct;JGE	b8;Agi;Ah;Bh;Bf;Bg;Gn;Mk;Af9;Ej;Np;Cr;Ab;b8:;CMPL	CX, $9;JLS	b9;AqR;Dn;b9:;MOVL	(SI)(DI*1), DX;AcT;Ge;Ia;As;Ah;An;Ba;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn68(SB);Dc;Cx;El;MOVL	92(SP), DI;Ca;LEAL	(R8)(DI*1), R9;LEAL	-11(R9), R9;Fk;Ex;MOVB	AL, (SI)(R9*1);Aaz;Cp;Mk;Ej;Ss;Np;ba:;Abd;Yz;AaR;Acl;JNE	bb;Ir;Acv;bb:;AkL;Mb;bc:;Aqq;Ki;Gu;Cj;Tx;Vi;Vd;Tp;JLS	ft;Vc;Cg;Wx;MOVQ	8(SI)(R11*1), SI;Di;Pg;JNE	fs;AiP;Lz;Cm;As;Eb;Av;Lf;Aw;Ab;Co;Ej;Ew;Aca;JLS	bd;Acb;Ags;Il;JMP	be;bd:;AdK;Aoc;Ly;Avc;AoA;Agl;Aow;AaU;An7;ORL	R9, R10;Avz;MOVBLZX	(R9)(SI*1), R8;Aew;Agu;Aao;be:;Cw;Cs;JNE	b6;Ca;Ev;JLS	bf;Dt;As;Acx;bf:;Dt;LEAL	(R8)(R9*1), R8;LEAL	-11(R8), R8;Dj;MOVB	$0, (SI)(R8*1);Fq;LEAL	-9(R8), R10;CMPL	R10, $23;JHI	bg;MOVLQSX	R10, CX;Ak3;Ava;TESTL	$8388627, R10;JNE	bj;bg:;Rq;JEQ	bh;Acj;JEQ	bj;As;Acx;bh:;Ix;AaS;Ts;Aev;Ahd;Al6;Aet;Cj;Tx;Vi;Vd;Tp;JLS	fr;Vc;Cg;Wx;Aah;Di;Pg;JNE	fq;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Fq;Cw;Acj;JEQ	bi;Dt;As;Acx;bi:;Ix;Pn;Kd;Mb;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	fp;Km;Cg;Va;Vf;Di;Jd;JNE	fo;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Nt;AdC;Ok;JMP	bv;bj:;LEAL	-11(R9), DX;MOVL	DX, 136(SP);Np;LEAL	31(R8), R10;MOVL	R10, 132(SP);MOVL	$-12, CX;JMP	bl;bk:;Cp;MOVL	136(SP), DX;Ej;Np;Dt;Qu;MOVL	132(SP), R10;bl:;MOVL	CX, 120(SP);Cz;Ct;JGE	bm;Agi;Ah;Bh;Bf;Bg;MOVL	120(SP), CX;MOVL	136(SP), DX;Af9;Cr;Ab;bm:;MOVQ	·_consts+80(SB), R8;AjP;ArV;AcT;Ge;Ia;MOVL	$-1, DI;Ah;An;Ba;Cv;CALL Fn15(SB);Ei;Cx;El;Ex;Cc;JEQ	bn;AdC;Afr;JMP	bp;bn:;AdC;Cs;JNE	bo;Afr;Aqy;Hm;JNE	bp;JMP	bq;bo:;Al5;Aqy;Hm;JEQ	bw;Afr;bp:;MOVL	120(SP), R10;Aon;JNE	bk;JMP	bu;bq:;Ky;Vn;MOVW	$30, (SI)(DI*1);Sv;LEAL	17(DI), R8;AaT;Cs;JEQ	br;Cp;Dt;Cd;Ak;Jm;br:;Gv;Abe;Ap7;Adm;Pe;JEQ	bs;Aqg;Abc;JMP	bt;bs:;MOVQ	R8, 152(SP);Kg;ADDL	$8, DI;MOVL	DI, 148(SP);AvO;Ef;Wg;CMOVLNE	R11, CX;AmQ;Wj;Ad7;Xj;Cp;Ah;An;Ba;Xm;Dc;Cx;El;Ex;Ue;Abt;Ej;Abd;Aaj;Kk;bt:;ApS;MOVL	DI, (SI)(R8*1);LEAL	(CX)(R9*4), DI;Jq;Awi;Cp;Dt;Cd;Ak;Jm;bu:;Gt;bv:;MOVL	AX, 108(SP);Dt;LEAL	-11(R9), R10;MOVL	R10, 136(SP);MOVL	l2+16(FP), R11;LEAL	36(R11), R12;AtE;MOVL	$-248, CX;JMP	by;bw:;Ky;Vn;MOVW	$31, (SI)(DI*1);Cp;Dt;Cd;Ak;Jm;bx:;MOVL	108(SP), AX;AdC;Ah0;MOVL	l2+16(FP), R11;Afq;AbE;Dt;by:;MOVL	CX, 116(SP);Cz;Ct;JGE	bz;Agi;Cp;Ah;Bh;Bf;Bg;MOVL	116(SP), CX;Cx;Af9;Ah0;Cr;bz:;MOVQ	·_consts+88(SB), R8;AjP;ArV;AcT;AnP;Cp;Mn;MOVL	$-1, DI;Ah;An;Ba;Cv;CALL Fn15(SB);Ei;Cx;El;Ex;Cc;JEQ	c0;Al9;Je;c0:;Al9;Pn;Md;JEQ	c6;c1:;Wk;Nx;JNE	bx;Cp;Ej;Dt;MOVL	108(SP), CX;c2:;Np;ADDL	$37, R8;AaT;Ih;JNE	b5;Dh;JEQ	c3;Ix;Cd;Jx;Ru;c3:;Fq;LEAL	-48(R8), R10;CMPL	R10, $10;JCC	c4;Ck;Mz;c4:;Oj;Ie;Ap;Ah;An;Xo;Dc;Ds;Hc;Pw;Cc;AbZ;Wd;Dg;Ej;Dt;c5:;Fq;Ga;JNE	cb;Tn;JNE	ci;JMP	cb;c6:;Ky;Vn;MOVW	$36, (SI)(DI*1);Sv;LEAL	17(DI), R8;AaT;Cs;JEQ	c7;Cp;Dt;Cd;Ak;Jm;c7:;Gv;Abe;Ap7;Adm;Pe;JEQ	c8;Aqg;Abc;Acy;c8:;MOVQ	R8, 152(SP);Kg;ADDL	$8, DI;MOVL	DI, 148(SP);AvO;Ef;Wg;CMOVLNE	R11, CX;AmQ;Wj;Ad7;Xj;Cp;Ah;An;Ba;Xm;Dc;Cx;El;Ex;Ue;Abt;Ej;Abd;Aaj;Kk;c9:;ApS;MOVL	DI, (SI)(R8*1);LEAL	(CX)(R9*4), DI;Jq;Awi;Cp;Dt;Cd;Ak;Jm;ca:;Fx;Dt;cb:;Cz;Ct;JGE	cc;Agi;MOVL	R8, 112(SP);Ah;Bh;Bf;Bg;Af9;Ej;Fu;Dt;Cr;Ab;cc:;Yz;AaR;Jc;JNE	cd;Hy;JMP	ce;cd:;AkK;Ab8;ce:;AkZ;Afp;Fs;Cj;Tx;Vi;Vd;Tp;JLS	fn;Vc;Cg;Wx;Aah;Di;Pg;JNE	fm;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Wj;AeT;Hi;Ev;JCC	cf;Ck;JMP	cg;cf:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Ej;cg:;Fq;Ga;JEQ	ch;Fx;Dt;JMP	cb;ch:;Tn;JEQ	ca;Fx;Dt;ci:;MOVL	60(SP), R10;Ec;JNE	ck;As;Yb;cj:;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Fq;Dt;ck:;Cz;Ct;JGE	cl;MOVQ	SI, 200(SP);Am9;Ah;Bh;Bf;Bg;MOVQ	200(SP), SI;Ej;AiF;Dt;Cr;Ab;cl:;Ach;JEQ	cm;Jc;AcM;cm:;Yz;AaR;Jc;JNE	cn;Hy;JMP	co;cn:;AkK;Ab8;co:;AkZ;Afp;Fs;Cj;Tx;Vi;Vd;Tp;JLS	cp;Vc;Cg;Wx;Aah;Di;Pg;JEQ	cj;Hs;Ag;Af;cp:;Ae;cq:;Acj;JNE	b5;cr:;Ix;AaS;Ts;Aev;As;Ru;cs:;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Ix;Dt;AmL;Cd;ct:;Atx;Cz;Ct;JGE	cu;MOVQ	SI, 192(SP);MOVL	CX, 100(SP);Ah;Bh;Bf;Bg;MOVL	100(SP), CX;MOVQ	192(SP), SI;Ej;Ix;Dt;AmL;Cr;Ab;cu:;Dh;JEQ	d0;MOVL	(SI)(DI*1), R10;Aby;ADDL	$-9, R10;Hm;JGT	cv;Pt;ADDL	$-9, R11;JEQ	cx;Hm;JNE	cw;JMP	d1;cv:;CMPL	R10, $3;JLE	d5;CMPL	R10, $4;JEQ	d1;Pt;cw:;CMPL	R12, $32;JNE	b5;cx:;AaS;CMPL	R12, $9;JNE	cy;Jx;AcA;cy:;Ts;Aev;cz:;As;Ru;d0:;Ahd;Ar2;AgC;Cj;AkX;AnK;Aux;CMPQ	R12, SI;JLS	d7;Aur;Cg;MOVQ	(SI)(R12*1), R13;MOVQ	8(SI)(R12*1), DX;Di;CMPQ	R13, BX;JEQ	cs;JMP	d6;d1:;Lj;Td;MOVW	$37, (SI)(DX*1);Anl;LEAL	17(DX), DI;Ahe;Dq;JEQ	d2;Cd;Ak;Jm;d2:;Jr;Fq;LEAL	4(DX), R10;Adm;Akg;JEQ	d3;LEAL	8(DX), CX;Abc;AcB;d3:;MOVQ	DI, 152(SP);AjK;AiT;Yj;LEAL	(R8)(R8*1), R9;Cs;Wg;CMOVLNE	R9, CX;AmQ;AhW;Ko;Xj;Ah;An;Ba;Xm;Dc;Cx;El;Ex;Ue;Abt;Ej;Fq;Dt;Kk;Cp;d4:;LEAL	1(R8), DX;MOVL	DX, (SI)(DI*1);LEAL	(CX)(R8*4), DX;Ip;MOVL	$19, (SI)(DX*1);Cd;Ak;Jm;d5:;As;Ak;Jm;d6:;MOVQ	R13, AX;Ag;Af;d7:;Ae;d8:;Cq;Mn;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Dt;As;d9:;Cz;Ct;JGE	da;MOVQ	SI, 200(SP);MOVL	CX, 64(SP);Ah;Bh;Bf;Bg;Uo;MOVQ	200(SP), SI;Ej;Dt;Cr;Ab;da:;Fq;AgS;JLE	db;Ach;JEQ	df;Rq;JEQ	ew;Acj;AaI;JMP	cr;db:;Jc;JEQ	df;dc:;BTL	$0, CX;JCC	ey;CMPL	R8, $131071;JLS	dd;CMPL	R8, $196606;SETCS	R10B;Ahf;Tu;dd:;Ss;SHRL	$8, R8;Agl;ADDL	R11, R8;AaT;AjE;Wu;Avd;AjW;ORL	R8, R12;LEAL	(R11)(R12*1), R8;AaS;Zu;ANDL	$7, R8;Lx;Ss;SHRL	CX, R10;AjV;MOVL	DX, R8;de:;Ec;JNE	dj;Qb;JEQ	dj;CMPL	R8, $58;JEQ	dj;JMP	ex;df:;Yz;AaR;Jc;JNE	dg;Hy;JMP	dh;dg:;AkK;Ab8;dh:;AkZ;Afp;Fs;Cj;Tx;Vi;Vd;Tp;JLS	f0;Vc;Cg;Wx;Aah;Di;Pg;JNE	ez;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Dt;Cd;Yb;di:;Fx;Dt;dj:;Cz;Ct;JGE	dk;Agi;AtO;Ah;Bh;Bf;Bg;Af9;Ej;ArZ;Dt;Cr;Ab;dk:;Yz;AaR;Jc;JNE	dl;Hy;JMP	dm;dl:;AkK;Ab8;dm:;AkZ;Afp;Fs;Cj;Tx;Vi;Vd;Tp;JLS	fj;Vc;Cg;Wx;Aah;Di;Pg;AcN;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Wj;AeT;Hi;Ev;JCC	dn;Ck;Rv;dn:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Ej;do:;Fq;Ga;JEQ	dp;Fx;Dt;JMP	dj;dp:;LEAL	-45(R8), R10;CMPL	R10, $13;JHI	dq;MOVLQSX	R10, CX;Ak3;Ava;TESTL	$8195, R10;JEQ	dq;Fx;Dt;JMP	dj;dq:;Qb;JEQ	di;As;JMP	ds;dr:;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Hi;Ej;Fq;Cd;ds:;LEAQ	-1(R9), BX;Ct;JGE	dt;MOVQ	SI, 184(SP);AtS;MOVL	CX, 128(SP);Ah;Bh;Bf;Bg;MOVL	128(SP), CX;MOVQ	184(SP), SI;Ej;Jo;Cr;Ab;dt:;Jc;JEQ	du;Ach;JNE	dx;Jc;du:;Ix;Pn;JNE	dv;Ir;AcC;dv:;Kd;Mb;dw:;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	f2;Km;Cg;Va;Vf;Di;Jd;JEQ	dr;JMP	f1;dx:;Aci;JEQ	dy;Dt;Yb;dy:;Ix;Pn;Kd;Mb;dz:;Cz;Ct;JGE	e0;Agi;Ai5;Ah;Bh;Bf;Bg;Af9;Ej;Ix;Zr;Cr;Ab;e0:;Sb;Ki;Gu;Cj;Ku;Ju;Kn;My;JLS	fh;Km;Cg;Va;Vf;Di;Jd;JNE	fg;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Fq;Cw;Gc;Ab0;JEQ	e1;Ih;JEQ	e6;Ks;JEQ	e4;Acl;JNE	e3;e1:;Ix;AaS;Acl;JNE	e2;Ir;JMP	dz;e2:;LEAL	1(R10), R9;Mb;JMP	dz;e3:;Api;JNE	e6;e4:;Ix;AaS;Ts;Aev;Ahd;Al6;Aet;Cj;Tx;Vi;Vd;Tp;JLS	ff;Vc;Cg;Wx;Aah;Di;Pg;JNE	fe;AtY;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Fq;Cw;Afo;AgT;JNE	e5;Kz;JMP	et;e5:;Kz;LEAL	24(R10), R11;MOVL	R11, 148(SP);JMP	en;e6:;Kz;LEAL	24(R10), R11;MOVL	R11, 148(SP);As;JMP	e8;e7:;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Abd;Kz;Al8;Cd;e8:;AmR;Cz;Ct;JGE	e9;MOVQ	SI, 176(SP);MOVL	R9, 76(SP);Ah;Bh;Bf;Bg;AdH;MOVQ	176(SP), SI;Ej;AfP;Kz;Al8;Cr;Ab;e9:;Aph;JLE	ec;LEAL	-39(R9), R8;Ao8;JHI	ea;Ann;Lx;AnO;Ub;SHLL	CX, R12;TESTL	$14680065, R12;JEQ	eb;Qf;ea:;Lx;eb:;Apk;Vz;Qf;ec:;LEAL	-9(R9), R8;Ks;JCS	ek;Wv;ADDL	$-32, R9;JEQ	ej;Md;JEQ	ed;CMPL	R9, $2;JEQ	ej;Akm;JEQ	eh;Lx;JMP	ee;ed:;Lx;ee:;AgC;Cj;Kg;Ea;Dz;Ez;JLS	f7;Dy;Cg;Aab;AnD;Tb;Lv;JNE	f6;Nq;Mn;Eb;Av;Aj;Aw;Ds;Hc;Oy;Cc;JNE	ei;MOVQ	152(SP), R8;Abe;Yz;AaR;Acl;JNE	ef;Ir;Rw;ef:;AkL;Mb;eg:;Aqq;Ki;Gu;Cj;Lg;Ad3;AdZ;Es;JLS	f5;AdY;Cg;Af8;Xd;Di;Bc;JEQ	e7;Yc;eh:;Lx;Qf;ei:;Dg;MOVL	84(SP), DX;Kz;Fc;Ej;Qf;ej:;Lx;Qf;ek:;Lx;el:;Ga;JEQ	f3;Dt;As;Yb;em:;Kz;Al8;Fx;Afo;en:;Cz;Ct;JGE	eo;MOVQ	SI, 168(SP);MOVL	R8, 104(SP);Ah;Bh;Bf;Bg;MOVQ	168(SP), SI;Ej;MOVL	104(SP), R8;Afo;Kz;Al8;Cr;Ab;eo:;Qv;ADDL	$-10, R8;JEQ	es;AeP;JEQ	es;AgC;Cj;Kg;Ea;Dz;Ez;JLS	fd;Dy;Cg;MOVQ	(SI)(R8*1), R12;Ad2;Tb;Pg;JNE	fc;Al;Mn;Av;Aj;Aw;Ds;Hc;Oy;MOVQ	152(SP), R8;Abe;Cc;JNE	er;Yz;AaR;Acl;JNE	ep;Ir;JMP	eq;ep:;AkL;Mb;eq:;Aqq;Ki;Gu;Cj;Lg;Ad3;AdZ;Es;JLS	fb;AdY;Cg;Af8;Xd;Di;Bc;JNE	fa;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;Ej;Fq;Hi;Ah0;Oc;JNE	em;Qv;Fx;AfU;Kz;Bj;er:;Dg;Kz;Pu;Fc;Vj;Afo;es:;AoX;JNE	b5;et:;Ix;MOVBLZX	(SI)(R8*1), R11;Acl;JNE	eu;Ir;JMP	ev;eu:;AkL;Mb;ev:;Sb;Ki;Gu;Cj;Tx;Vi;Vd;Tp;JLS	f9;Vc;Cg;Wx;Aah;Di;Pg;JEQ	d8;Bb;ew:;Ix;AaS;Ts;Aev;Ahd;Al6;Aet;Cj;Tx;Vi;Vd;Tp;JLS	fl;Vc;Cg;Wx;Aah;Di;Pg;AcO;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Cw;Ej;Fq;Dt;Tt;ex:;As;Ak;Jm;ey:;As;Ak;Jm;ez:;Hs;Ag;Af;f0:;Ae;f1:;Hw;Ag;Af;f2:;Ae;f3:;Dt;As;Ak;Jm;f4:;Ag;Af;f5:;Ae;f6:;Gd;Ag;Af;f7:;Ae;f8:;Hs;Ag;Af;f9:;Ae;fa:;Ag;Af;fb:;Ae;fc:;Hs;Ag;Af;fd:;Ae;fe:;Hs;Ag;Af;ff:;Ae;fg:;Hw;Ag;Af;fh:;Ae;fi:;Hs;Ag;Af;fj:;Ae;fk:;Hs;Ag;Af;fl:;Ae;fm:;Hs;Ag;Af;fn:;Ae;fo:;Hw;Ag;Af;fp:;Ae;fq:;Hs;Ag;Af;fr:;Ae;fs:;Hs;Ag;Af;ft:;Ae;fu:;Hw;Ag;Af;fv:;Ae;fw:;Gd;Du;Ag;Af;fx:;Ae;fy:;Fd;Ag;Af;fz:;Ae;g0:;Aak;Ag;Af;g1:;Ae;g2:;Hs;Ag;Af;g3:;Ae;g4:;Ff;Ag;Af;g5:;Ae;g6:;Ff;Ag;Af;g7:;Ae;g8:;Hw;Ag;Af;g9:;Ae;ga:;Hw;Ag;Af;gb:;Ae;gc:;Hw;Ag;Af;gd:;Ae;ge:;Hw;Ag;Af;gf:;Ae;gg:;Hw;Ag;Af;gh:;Ae;gi:;Hw;Ag;Af;gj:;Ae;gk:;Hw;Ag;Af;gl:;Ae;gm:;Aak;Du;Ag;Af;gn:;Ae;Rf

TEXT ·Fn124(SB), $112-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Zs;MOVQ	R8, 88(SP);AcR;MOVL	R9, 84(SP);Ag7;Atx;Ap5;MOVL	R11, 76(SP);LEAL	12(BX), R12;MOVL	R12, 72(SP);LEAL	4(BX), R13;MOVL	R13, 68(SP);LEAL	12(BX), R15;MOVL	R15, 64(SP);Aa;Og;a1:;MOVL	BX, 52(SP);MOVL	SI, 60(SP);Ai9;Cl;Mm;Vh;Aq;Ce;Ar;Ab;Do;Bu;Cl;MOVQ	88(SP), R8;Qt;AmL;AmK;MOVL	72(SP), R12;As5;MOVL	64(SP), R15;Mk;Ep;a2:;MOVL	CX, 52(SP);MOVL	DX, 60(SP);Fa;If;Xz;MOVQ	DI, 96(SP);Du;Ah;Bh;Bf;Bg;Ep;Mk;Cl;MOVQ	96(SP), DI;MOVQ	88(SP), R8;Qt;AmL;AmK;MOVL	72(SP), R12;As5;MOVL	64(SP), R15;Id;Ab;a3:;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	gm;Gk;Gs;Aul;Ajl;AbV;Iu;JNE	gl;MOVL	DI, 56(SP);Nq;Eb;Aq;Aj;Ar;Ep;Aej;Ab;Bu;CMPQ	CX, $161;JHI	gb;Do;LEAQ ·Fn124_jt433(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4C63B3C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B39C4C3;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x422BD963;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDD4269C;JMP au;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x425754F8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDA8AB07;JMP av;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4787CD68;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB8783297;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x47934FDA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB86CB025;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37CECDF4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC831320B;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x558411CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAA7BEE31;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x558C51EF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAA73AE10;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5AB9DB51;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA54624AE;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5ADC037F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA523FC80;JMP b6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4B48F9E0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB4B7061F;JMP b8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x508A493B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAF75B6C4;JMP bb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x507EC6C9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAF813936;JMP bc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E0EDD50;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91F122AF;JMP bh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E1A4492;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91E5BB6D;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E1D684D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91E297B2;JMP bj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEBADB771;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1452488E;JMP bk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEBA547BC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x145AB843;JMP bl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE66107A0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x199EF85F;JMP bn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE64F8363;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x19B07C9C;JMP bp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE2852580;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1D7ADA7F;JMP br;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDD52831E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22AD7CE1;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDD43F4BB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x22BC0B44;JMP bu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDD66FD35;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x229902CA;JMP bv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD80800A5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x27F7FF5A;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD81C95EC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x27E36A13;JMP bx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD81FB9A7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x27E04658;JMP by;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD320941C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2CDF6BE3;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA0BDE3B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35F421C4;JMP c1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA14F7DC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35EB0823;JMP c2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA1D59F9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35E2A606;JMP c3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4C49AAD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B3B6552;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4BC242C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B43DBD3;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4DE5326;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B21ACD9;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF8EB0E1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40714F1E;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8785514;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0787AAEB;JMP ca;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF873091A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x078CF6E5;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFDB72FB9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0248D046;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFDAE1CE4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0251E31B;JMP ce;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFDA5B3FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x025A4C04;JMP cf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83C25D40;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C3DA2BF;JMP f4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03019036;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCFE6FC9;JMP cg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83C57A2F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C3A85D0;JMP f5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83C8971E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C3768E1;JMP f6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x030A06B7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCF5F948;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x02E6F0A5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFD190F5A;JMP ci;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06D69558;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF9296AA7;JMP cj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83CBB40D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C344BF2;JMP f7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06B9B771;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF946488E;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE537DFDD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1AC82022;JMP cm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE5401266;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1ABFED99;JMP cn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE51DDCA0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1AE2235F;JMP co;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEA70B704;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x158F48FB;JMP cp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEA7C09E2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1583F61D;JMP cq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEA5C0D59;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x15A3F2A6;JMP cr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEE435D87;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x11BCA278;JMP cs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEE37FD11;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x11C802EE;JMP ct;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEE34D956;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x11CB26A9;JMP cu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF33C67CA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0CC39835;JMP cv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF33F5525;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0CC0AADA;JMP cw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD1F129FC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2E0ED603;JMP cx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83CDE9E4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C32161B;JMP f8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD1E2CB2D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2E1D34D2;JMP cy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD1D76AB7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2E289548;JMP cz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5BEAD4D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A4152B2;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5B56418;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A4A9BE7;JMP d1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5AA03A2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A55FC5D;JMP d2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x799BE3AB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86641C54;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79A7661D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x865899E2;JMP d4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83D0D073;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C2F2F8C;JMP f9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83D3ED62;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C2C129D;JMP fa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x799EEC36;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x866113C9;JMP d5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7459E8B1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BA6174E;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7462F820;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8B9D07DF;JMP d7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x746B646F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8B949B90;JMP d8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83CDC6C8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C323937;JMP d9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83D70A51;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C28F5AE;JMP fb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83D0DCEB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C2F2314;JMP da;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83DF51D1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C20AE2E;JMP db;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7EE34E4E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x811CB1B1;JMP dc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7ED4E034;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x812B1FCB;JMP dd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7EC958A9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8136A756;JMP de;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CDC5A95;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7323A56A;JMP df;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83DA19A8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C25E657;JMP fc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CD0FA1F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x732F05E0;JMP dg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CF63F3C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7309C0C3;JMP di;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87A05FB3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x785FA04C;JMP dj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8791F34C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x786E0CB3;JMP dk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6D0A45E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x592F5BA1;JMP fd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87B50292;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x784AFD6D;JMP dl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x976E2768;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6891D897;JMP dm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9762AF28;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x689D50D7;JMP dn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9223CDB7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DDC3248;JMP do;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x922F2761;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DD0D89E;JMP dp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6CD8E3B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x593271C4;JMP fe;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6D6A110;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x59295EEF;JMP ff;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x922C03A6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DD3FC59;JMP dq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52B80030;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD47FFCF;JMP dr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52C36772;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD3C988D;JMP ds;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52BB2751;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD44D8AE;JMP dt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D76C386;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB2893C79;JMP du;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6D3951F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x592C6AE0;JMP fg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D7F333B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB280CCC4;JMP dv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D8A82B3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB2757D4C;JMP dw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6C521EC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x593ADE13;JMP fh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6C21295;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x593DED6A;JMP fi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86604C89;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x799FB376;JMP dx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6CA6A80;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5935957F;JMP fj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x866BD5C7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79942A38;JMP dy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6C8490D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5937B6F2;JMP fk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x868045AC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x797FBA53;JMP dz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BB00D64;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x744FF29B;JMP e0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BA4ACEE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x745B5311;JMP e1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BBE6F99;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x74419066;JMP e2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C425314;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83BDACEB;JMP e3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6E7654A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x59189AB5;JMP fl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C33DFE1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x83CC201E;JMP e4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x817E362C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E81C9D3;JMP e5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8172BA86;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E8D4579;JMP e6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA18C4AC5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E73B53A;JMP fm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x816760DC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E989F23;JMP e7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA18F60E8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E709F17;JMP fn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x73251C80;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CDAE37F;JMP e8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA18617B3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E79E84C;JMP fo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7316C47D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CE93B82;JMP e9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7339C62B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CC639D4;JMP ea;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1892A70;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E76D58F;JMP fp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1979DA3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E68625C;JMP fq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA19ABA92;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E65456D;JMP fr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA191A60A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E6E59F5;JMP fs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x76F2A69D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x890D5962;JMP eb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x76FDF2AF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x89020D50;JMP ec;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x76DDFCF2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8922030D;JMP ed;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x689FBC9D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x97604362;JMP ee;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x68AB01E3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9754FE1C;JMP ef;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DDDDC58;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x922223A7;JMP eg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA19196BF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E6E6940;JMP ft;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DD5736F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x922A8C90;JMP eh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA194B1FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E6B4E04;JMP fu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1A32A47;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E5CD5B8;JMP fv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DE401D2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x921BFE2D;JMP ei;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1A60F23;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E59F0DC;JMP fw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1A617A2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E59E85D;JMP fx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD499C47;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52B663B8;JMP ej;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9CA40D3B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x635BF2C4;JMP fy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD468624;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52B979DB;JMP ek;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9CA0FC31;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x635F03CE;JMP fz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD52B282;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52AD4D7D;JMP el;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9CA0ECE6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x635F1319;JMP g0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C9EB043;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x63614FBC;JMP g1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C9BA605;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x636459FA;JMP g2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB28DC2E6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D723D19;JMP em;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C988763;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6367789C;JMP g3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB28265D6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D7D9A29;JMP en;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB2771EDD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4D88E122;JMP eo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C988FE2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6367701D;JMP g4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9389FF7B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6C760084;JMP ep;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93986A2F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6C6795D0;JMP eq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C959D6E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x636A6291;JMP g5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C9288FE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x636D7701;JMP g6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x939B8DEA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6C647215;JMP er;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C90568D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x636FA972;JMP g8;a4:;Ca;CMPL	R8, $8202;JGT	ar;LEAL	-70(R8), R9;MOVLQSX	R9, R9;CMPQ	R9, $51;JHI	aq;LEAQ ·Fn124_jt478(SB), CX;JMP (CX)(R9*8);BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF6EB2DB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40914D24;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B1FA0AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4E05F55;JMP et;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4C9C17B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B363E84;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4C3B8E4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B3C471B;JMP a7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4D5313C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B2ACEC3;JMP a8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4CFF48D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B300B72;JMP a9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC4B30FDA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B4CF025;JMP aa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA0E1B14;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35F1E4EB;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA08B903;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35F746FC;JMP ac;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA02BC51;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35FD43AE;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC9FC9524;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36036ADB;JMP ae;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC9F73313;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3608CCEC;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCEF64953;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3109B6AC;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCEFBA498;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x31045B67;JMP ah;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF01D7AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30FE2855;JMP ai;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF07D60F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30F829F0;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF04CBD1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30FB342E;JMP ak;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCF0A0880;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x30F5F77F;JMP al;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC44FE90;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53BB016F;JMP am;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC4A5EEE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53B5A111;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC38DE17;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53C721E8;JMP ao;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC3EDC7C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53C12383;JMP ap;a5:;Ai;Aa;Qm;Bs;Bj;a6:;Ai;Aa;MOVL	$2, BX;Bs;Bj;a7:;Ai;Aa;Aht;Bs;Bj;a8:;Ai;Aa;Ahy;Bs;Bj;a9:;Ai;Aa;Afb;Bs;Bj;aa:;Ai;Aa;Ac5;Bs;Bj;ab:;Ai;Aa;Ac7;Bs;Bj;ac:;Ai;Aa;Afc;Bs;Bj;ad:;Ai;Aa;MOVL	$9, BX;Bs;Bj;ae:;Ai;Aa;Ahg;Bs;Bj;af:;Ai;Aa;AqK;Bs;Bj;ag:;Ai;Aa;AqQ;Bs;Bj;ah:;Ai;Aa;Ahn;Bs;Bj;ai:;Ai;Aa;Ym;Bs;Bj;aj:;Ai;Aa;MOVL	$15, BX;Bs;Bj;ak:;Ai;Aa;Ahq;Bs;Bj;al:;Ai;Aa;Aq8;Bs;Bj;am:;Ai;Aa;Aq9;Bs;Bj;an:;Ai;Aa;Ae3;Bs;Bj;ao:;Ai;Aa;Yn;Bs;Bj;ap:;Ai;Aa;Ae4;Bs;Bj;aq:;ADDL	$-9, R8;Ao8;JHI	g7;MOVLQSX	R8, CX;Nb;SHLL	CX, R8;TESTL	$8388639, R8;JEQ	eu;Ai;Ck;Nw;Bs;Bj;ar:;CMPL	R8, $8203;JNE	as;Ai;Ck;Nw;Bs;Bj;as:;CMPL	R8, $8288;JNE	at;Ai;Ck;Nw;Bs;Bj;at:;CMPL	R8, $65279;JNE	ev;Ai;Ck;Nw;Bs;Bj;au:;Ca;Qc;Cf;Ai;Aa;Ahr;Bs;Bj;av:;Ca;AeO;Cf;Ai;Aa;Ae5;Bs;Bj;aw:;Ca;Tj;Cf;Ai;Aa;Ol;Bs;Bj;ax:;AiF;MOVW	$50, (DI)(R8*1);AfL;Be;At;Fa;Ge;Gl;Rt;JLS	gk;Gk;Au;Aug;Hd;Ao;He;JNE	gj;Al;Cl;Aq;Aj;Ar;Ab;Et;Aiq;Akv;JNE	ga;Do;Aa;Ahs;Da;Bj;ay:;Ca;Gc;ADDL	$-115, R8;JNE	az;Ai;Aa;Ae7;Bs;Bj;az:;LEAL	-116(R9), R10;CMPL	R10, $2;JLS	ew;Akn;JNE	b0;Ai;Aa;AaY;Bs;Bj;b0:;CMPL	R9, $110;Cf;Ai;Aa;Ae6;Bs;Bj;b1:;Ca;Tj;Cf;Ai;Aa;Ae8;Bs;Bj;b2:;Ca;Gc;ADDL	$-108, R8;JNE	b3;Ai;Aa;Ud;Bs;Bj;b3:;LEAL	-109(R9), R10;Hm;JLS	ex;AeP;JNE	b4;Ai;Aa;Afa;Bs;Bj;b4:;CMPL	R9, $97;Cf;Ai;Aa;Ae9;Bs;Bj;b5:;Ca;Lt;Cf;Ai;Aa;Ahv;Bs;Bj;b6:;Ca;Ob;JEQ	b7;CMPL	R8, $120;Cf;Ai;Aa;Ahx;Bs;Bj;b7:;Ai;Aa;Ahw;Bs;Bj;b8:;Ca;Gc;ADDL	$-111, R8;JNE	b9;Ai;Aa;Yo;Bs;Bj;b9:;LEAL	-112(R9), R10;Hm;JLS	ey;AeP;JNE	ba;Ai;Aa;Yp;Bs;Bj;ba:;CMPL	R9, $105;Cf;Ai;Aa;AaZ;Bs;Bj;bb:;Ca;Ob;Cf;Ai;Aa;AcW;Bs;Bj;bc:;Ca;Gc;ADDL	$-109, R8;Ih;JGT	be;AdO;ADDL	$-109, R9;JNE	bd;Ai;Aa;Yq;Bs;Bj;bd:;Ih;JNE	bg;Ai;Aa;Aa0;Bs;Bj;be:;Is;JLE	ez;Gm;JNE	bf;Ai;Aa;Aa1;Bs;Bj;bf:;AdO;bg:;CMPL	R10, $102;Cf;Ai;Aa;AcX;Bs;Bj;bh:;Ca;Qc;Cf;Ai;Aa;Aa2;Bs;Bj;bi:;Ca;Qc;Cf;Ai;Aa;Aa3;Bs;Bj;bj:;Ca;AeO;Cf;Ai;Aa;Aa4;Bs;Bj;bk:;Ca;Tj;Cf;Ai;Aa;AcY;Bs;Bj;bl:;Ca;Qc;JEQ	bm;Tj;Cf;Ai;Aa;Ac0;Bs;Bj;bm:;Ai;Aa;AcZ;Bs;Bj;bn:;Ca;Jl;JNE	bo;Ai;Aa;Ac1;Bs;Bj;bo:;Akn;JNE	f0;Ai;Aa;Ac2;Bs;Bj;bp:;Ca;Tj;JEQ	bq;Ao7;Cf;Ai;Aa;Ahz;Bs;Bj;bq:;Ai;Aa;Ac3;Bs;Bj;br:;Ca;ADDL	$-104, R8;JNE	bs;Ai;Aa;AhA;Bs;Bj;bs:;Ih;JNE	f1;Ai;Aa;AlB;Bs;Bj;bt:;Ca;Aav;Cf;Ai;Aa;AlC;Bs;Bj;bu:;Ca;Ob;Cf;Ai;Aa;AlE;Bs;Bj;bv:;Ca;Aaw;Cf;Ai;Aa;AlF;Bs;Bj;bw:;Ca;Acg;Cf;Ai;Aa;Ac4;Bs;Bj;bx:;Ca;Akl;Cf;Ai;Aa;Ac6;Bs;Bj;by:;Ca;Ao5;Cf;Ai;Aa;AhB;Bs;Bj;bz:;AiH;MOVW	$10, (DI)(R8*1);Abs;Be;At;Fa;Ge;Gl;Rt;JLS	gi;Gk;Au;Aug;Hd;Ao;He;JNE	gh;Al;Cl;Aq;Aj;Ar;Ab;Bx;Bu;Fz;Tf;JEQ	c0;Aj8;JNE	f2;Dk;Aa;AlH;Ai;Da;Bj;c0:;Dk;Aa;AlG;Ai;Da;Bj;c1:;Ca;Qc;Cf;Ai;Aa;Wf;Bs;Bj;c2:;Ca;Lt;Cf;Ai;Aa;AlI;Bs;Bj;c3:;Ca;Xu;Cf;Ai;Aa;AhC;Bs;Bj;c4:;Ca;Qc;Cf;Ai;Aa;AlJ;Bs;Bj;c5:;Ca;Aaw;Cf;Ai;Aa;AlK;Bs;Bj;c6:;Ca;Akl;JEQ	c7;Ob;Cf;Ai;Aa;AhF;Bs;Bj;c7:;Ai;Aa;AhE;Bs;Bj;c8:;Ca;Aav;JEQ	c9;Xu;Cf;Ai;Aa;AhG;Bs;Bj;c9:;Ai;Aa;Ac8;Bs;Bj;ca:;Ca;ADDL	$-99, R8;JNE	cb;Ai;Aa;Aa5;Bs;Bj;cb:;Ks;JNE	f3;Ai;Aa;Ac9;Bs;Bj;cc:;Ca;Aaw;Cf;Ai;Aa;AlL;Bs;Bj;cd:;Ca;Tj;Cf;Ai;Aa;AlM;Bs;Bj;ce:;Ca;AeO;Cf;Ai;Aa;Arx;Bs;Bj;cf:;Ca;AeO;Cf;Ai;Aa;Ary;Bs;Bj;cg:;Ca;Ao6;Cf;Ai;Aa;Arz;Bs;Bj;ch:;Ca;CMPL	R8, $109;Cf;Ai;Aa;ArA;Bs;Bj;ci:;Ca;Tk;Cf;Ai;Aa;ArB;Bs;Bj;cj:;Ca;Aaw;JEQ	ck;Tk;Cf;Ai;Aa;Ada;Bs;Bj;ck:;Ai;Aa;AhI;Bs;Bj;cl:;Ca;Xu;Cf;Ai;Aa;AhJ;Bs;Bj;cm:;Ca;Aav;Cf;Ai;Aa;Afd;Bs;Bj;cn:;Ca;Aav;Cf;Ai;Aa;Afe;Bs;Bj;co:;Ca;Tk;Cf;Ai;Aa;Aa6;Bs;Bj;cp:;Ca;Ao7;Cf;Ai;Aa;AhK;Bs;Bj;cq:;Ca;Ao6;Cf;Ai;Aa;Aff;Bs;Bj;cr:;Ca;Aav;Cf;Ai;Aa;AhL;Bs;Bj;cs:;Ca;Tk;Cf;Ai;Aa;AhM;Bs;Bj;ct:;Ca;Lt;Cf;Ai;Aa;AhN;Bs;Bj;cu:;Ca;Xu;Cf;Ai;Aa;Afg;Bs;Bj;cv:;Ca;Lt;Cf;Ai;Aa;Afh;Bs;Bj;cw:;Ca;Lt;Cf;Ai;Aa;AlN;Bs;Bj;cx:;Ca;Acg;Cf;Ai;Aa;AhO;Bs;Bj;cy:;Ca;Lt;Cf;Ai;Aa;AlO;Bs;Bj;cz:;Ca;Aaw;Cf;Ai;Aa;AlP;Bs;Bj;d0:;Ca;Aav;Cf;Ai;Aa;Yr;Bs;Bj;d1:;Ca;Qc;Cf;Ai;Aa;AqH;Bs;Bj;d2:;Ca;Lt;Cf;MOVL	$101, CX;JMP	dh;d3:;Ca;Xu;Cf;Ai;Aa;Ak5;Bs;Bj;d4:;Ca;Tk;Cf;Ai;Aa;Ahh;Bs;Bj;d5:;Ca;Akl;Cf;Ai;Aa;Ahi;Bs;Bj;d6:;Ca;Lt;Cf;Ai;Aa;Ak6;Bs;Bj;d7:;Ca;Lt;Cf;Ai;Aa;Ak7;Bs;Bj;d8:;Ca;Ako;Cf;Ai;Aa;AqI;Bs;Bj;d9:;Ca;Qc;Cf;Ai;Aa;MOVL	$108, BX;Bs;Bj;da:;Ca;CMPL	R8, $109;Cf;MOVL	$109, CX;JMP	dh;db:;Ca;CMPL	R8, $98;Cf;Ai;Aa;AqL;Bs;Bj;dc:;Ca;AeO;Cf;MOVL	$111, CX;JMP	dh;dd:;Ca;CMPL	R8, $98;Cf;Ai;Aa;AqM;Bs;Bj;de:;Ca;Ako;Cf;Ai;Aa;AqN;Bs;Bj;df:;Ca;Ob;Cf;Ai;Aa;AqO;Bs;Bj;dg:;Ca;Xu;Cf;MOVL	$115, CX;dh:;Aa;Fj;Ai;Bs;Bj;di:;Ca;Aaw;Cf;Ai;Aa;Ahj;Bs;Bj;dj:;Ca;Xu;Cf;Ai;Aa;Ak8;Bs;Bj;dk:;Ca;Acg;Cf;Ai;Aa;Fh;Bs;Bj;dl:;Ca;Lt;Cf;Ai;Aa;Ahk;Bs;Bj;dm:;Ca;Ob;Cf;Ai;Aa;Ak9;Bs;Bj;dn:;Ca;CMPL	R8, $104;Cf;Ai;Aa;Ala;Bs;Bj;do:;Ca;Ob;Cf;Ai;Aa;Ahl;Bs;Bj;dp:;Ca;Lt;Cf;Ai;Aa;Ahm;Bs;Bj;dq:;Ca;Tk;Cf;Ai;Aa;AqS;Bs;Bj;dr:;Ca;Tj;Cf;Ai;Aa;AqT;Bs;Bj;ds:;Ca;Ako;Cf;Ai;Aa;AqU;Bs;Bj;dt:;Ca;Tk;Cf;Ai;Aa;AqV;Bs;Bj;du:;Ca;CMPL	R8, $107;Cf;Ai;Aa;Alb;Bs;Bj;dv:;Ca;Xu;Cf;Ai;Aa;MOVL	$129, BX;Bs;Bj;dw:;Ca;Aav;Cf;Ai;Aa;MOVL	$130, BX;Bs;Bj;dx:;Ca;Ao6;Cf;Ai;Aa;Alc;Bs;Bj;dy:;Ca;Ob;Cf;Ai;Aa;AqW;Bs;Bj;dz:;Ca;Qc;Cf;Ai;Aa;Ald;Bs;Bj;e0:;Ca;Tj;Cf;Ai;Aa;Ale;Bs;Bj;e1:;Ca;Ao5;Cf;Ai;Aa;MOVL	$135, BX;Bs;Bj;e2:;Ca;CMPL	R8, $104;Cf;Ai;Aa;AqX;Bs;Bj;e3:;Ca;AeO;Cf;Ai;Aa;AqY;Bs;Bj;e4:;Ca;Tk;Cf;Ai;Aa;AqZ;Bs;Bj;e5:;Ca;Lt;Cf;Ai;Aa;Alf;Bs;Bj;e6:;Ca;Tj;Cf;Ai;Aa;Aq0;Bs;Bj;e7:;Ca;Lt;Cf;Ai;Aa;Aho;Bs;Bj;e8:;Ca;Ao5;Cf;Ai;Aa;MOVL	$142, BX;Bs;Bj;e9:;Ca;Acg;Cf;Ai;Aa;Alh;Bs;Bj;ea:;Ca;Tk;Cf;Ai;Aa;Aq1;Bs;Bj;eb:;Ca;Aaw;Cf;Ai;Aa;Ali;Bs;Bj;ec:;Ca;Tk;Cf;Ai;Aa;Aq2;Bs;Bj;ed:;Ca;Ob;Cf;Ai;Aa;Ahp;Bs;Bj;ee:;Ca;Ob;Cf;Ai;Aa;Aq3;Bs;Bj;ef:;Ca;Tk;Cf;Ai;Aa;AcV;Bs;Bj;eg:;Ca;Qc;Cf;Ai;Aa;Aq5;Bs;Bj;eh:;Ca;Ako;Cf;Ai;Aa;Aq6;Bs;Bj;ei:;Ca;Aaw;Cf;Ai;Aa;MOVL	$152, BX;Bs;Bj;ej:;Ca;Tj;Cf;Ai;Aa;Alj;Bs;Bj;ek:;Ca;Acg;Cf;Ai;Aa;Alk;Bs;Bj;el:;Ca;Ao7;Cf;Ai;Aa;Uc;Bs;Bj;em:;Ca;Qc;Cf;Ai;Aa;All;Bs;Bj;en:;Ca;Lt;Cf;Ai;Aa;Alm;Bs;Bj;eo:;Ca;Lt;Cf;Ai;Aa;Aln;Bs;Bj;ep:;Ca;Ob;Cf;Ai;Aa;Alo;Bs;Bj;eq:;Ca;Qb;Cf;Ai;Aa;Alq;Bs;Bj;er:;Ca;Qb;Cf;Ai;Aa;Alr;Bs;es:;AfQ;AgD;At;AkY;Hl;Hk;Bi;JLS	gg;Hj;Au;MOVQ	(DI)(R9*1), R10;MOVQ	8(DI)(R9*1), DI;AbU;Rr;AaC;JMP	gf;et:;Ai;Mk;Oh;eu:;Ai;Mk;Oh;ev:;Ai;Mk;Oh;ew:;Ai;Mk;Oh;ex:;Ai;Mk;Oh;ey:;Ai;Mk;Oh;ez:;Ai;Mk;Oh;f0:;Ai;Mk;Oh;f1:;Ai;Mk;Oh;f2:;Ai;JMP	ga;f3:;Ai;Mk;Oh;f4:;Arf;Df;f5:;MOVL	$30, CX;Df;f6:;MOVL	$65, CX;Df;f7:;Aru;Df;f8:;Art;Df;f9:;MOVL	$37, CX;Df;fa:;MOVL	$17, CX;Df;fb:;Ari;Df;fc:;Ars;Df;fd:;MOVL	$32, CX;Df;fe:;MOVL	$98, CX;Df;ff:;MOVL	$96, CX;Df;fg:;Arg;Df;fh:;MOVL	$24, CX;Df;fi:;MOVL	$25, CX;Df;fj:;MOVL	$42, CX;Df;fk:;MOVL	$5, CX;Df;fl:;Arc;Df;fm:;MOVL	$43, CX;Df;fn:;MOVL	$36, CX;Df;fo:;MOVL	$97, CX;Df;fp:;Arh;Df;fq:;MOVL	$95, CX;Df;fr:;MOVL	$20, CX;Df;fs:;MOVL	$45, CX;Df;ft:;MOVL	$26, CX;Df;fu:;AqR;Df;fv:;MOVL	$18, CX;Df;fw:;MOVL	$31, CX;Df;fx:;MOVL	$87, CX;Df;fy:;Alg;Df;fz:;MOVL	$33, CX;Df;g0:;MOVL	$40, CX;Df;g1:;Aly;Df;g2:;MOVL	$73, CX;Df;g3:;Alp;Df;g4:;MOVL	$35, CX;Df;g5:;Are;Df;g6:;MOVL	$41, CX;Df;g7:;Ai;Mk;Oh;g8:;MOVL	$6, CX;g9:;Cl;LEAL	4(BX), R8;MOVW	CX, (DI)(R8*1);AkM;AgD;At;Fa;Ge;Gl;Rt;JLS	ge;Gk;Au;La;Hd;Ta;Ez;JNE	gd;Al;Aq;Aj;Ar;Ds;Qy;Dg;Ai;ga:;Ck;Oh;gb:;Ai;Aa;gc:;Ie;Ab7;AmW;AbG;Jv;gd:;Ff;Du;Ag;Af;ge:;Ae;gf:;Fd;Fx;Ag;Af;gg:;Ae;gh:;Fd;Ag;Af;gi:;Ae;gj:;Fd;Ag;Af;gk:;Ae;gl:;Ff;Fx;Ag;Af;gm:;Ae;Rf

TEXT ·Fn163(SB), $176-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;MOVL	BX, 104(SP);MOVL	DI, 52(SP);Lz;Ap;Mm;Eb;Aq;Lf;Ar;Ab;Do;Bu;Cl;Fe;Adn;a2:;MOVL	CX, 104(SP);MOVL	DX, 52(SP);Fa;If;Xz;MOVQ	DI, 160(SP);Du;Ah;Bh;Bf;Bg;Adn;Fe;Cl;Vb;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	ne;Gk;Gs;Ans;Aai;AbV;Iu;JNE	nd;MOVL	DI, 112(SP);Nq;Eb;Aq;Aj;Ar;Adn;Aej;Eh;AdV;CMPQ	CX, $119;JHI	h8;Mt;MOVQ	DI, 160(SP);LEAQ ·Fn163_jt354(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F83119D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA07CEE62;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F7A9E82;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA085617D;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FC1A427;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB03E5BD8;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FE0C064;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB01F3F9B;JMP a8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55112470;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAEEDB8F;JMP a9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x54F444D6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAB0BBB29;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46B8448A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB947BB75;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4BF41D70;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB40BE28F;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C08C202;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3F73DFD;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8B65ECC2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x749A133D;JMP al;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8B4B4D31;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x74B4B2CE;JMP am;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x90A73A6A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6F58C595;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x908A5251;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6F75ADAE;JMP aq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3DC8E8AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2371755;JMP ar;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3DBD84CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2427B31;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x47FDBAD5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB802452A;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x47F5774E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB80A88B1;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42B11DB5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBD4EE24A;JMP b0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42D02FC0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBD2FD03F;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A287C25;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5D783DA;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A36EBF2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5C9140D;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A455D72;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD5BAA28D;JMP b6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x266A751B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9958AE4;JMP b8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x34BA4AAB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCB45B554;JMP bb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F75EDAC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD08A1253;JMP be;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F6AA34D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0955CB2;JMP bf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F8CCD2E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD07332D1;JMP bg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65BE8487;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A417B78;JMP bh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65B614D2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A49EB2D;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6082958A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9F7D6A75;JMP bj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x60770DFF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9F88F200;JMP bk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x609A1B92;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9F65E46D;JMP bl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7648479C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x89B7B863;JMP bn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7A097AE0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x85F6851F;JMP bq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7A2BC1A4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x85D43E5B;JMP br;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7F5C2916;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x80A3D6E9;JMP bs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7F64A2FD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x809B5D02;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7F62570F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x809DA8F0;JMP bu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7F456D43;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x80BA92BC;JMP bv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x84A39DEB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7B5C6214;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x848F01D8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7B70FE27;JMP bx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72F22315;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D0DDCEA;JMP ff;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72F51C55;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D0AE3AA;JMP fg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x618D25F7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9E72DA08;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72F82846;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D07D7B9;JMP fh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x66D9B219;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x99264DE6;JMP c0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4E4EDFCB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB1B12034;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72D82D70;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D27D28F;JMP fl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5373EBE0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAC8C141F;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x643EBE56;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9BC141A9;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x782E1DF7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87D1E208;JMP fn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x782B0B3A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87D4F4C5;JMP fo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7827F517;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87D80AE8;JMP fp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x783C86F8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87C37907;JMP fq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78397B07;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87C684F8;JMP fr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78365080;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87C9AF7F;JMP fs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x59B00CBF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA64FF340;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78341AA9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87CBE556;JMP ft;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55EEF65E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAA1109A1;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4BB3EDBB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB44C1244;JMP ce;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D756BB7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x828A9448;JMP fw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D6F353F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8290CAC0;JMP fx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x412002DB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEDFFD24;JMP cg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D58C034;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2A73FCB;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D6A120D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8295EDF2;JMP fz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93FA986F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6C056790;JMP ck;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x89D12507;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x762EDAF8;JMP cn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7B6FC46E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x84903B91;JMP co;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x728118C6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D7EE739;JMP cs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB71C728C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x48E38D73;JMP cu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBAD0164F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x452FE9B0;JMP cv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E360D44;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x81C9F2BB;JMP cy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x873E9514;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78C16AEB;JMP cz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x969DCB33;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x696234CC;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FC0F960;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x603F069F;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x825A8E05;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DA571FA;JMP g6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A6B47B8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6594B847;JMP d5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55D83F11;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAA27C0EE;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x825FD699;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DA02966;JMP g8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2202BDB4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDDFD424B;JMP db;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82691902;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D96E6FD;JMP g9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x826602DF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D99FD20;JMP ga;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B0B3EB8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4F4C147;JMP dd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82747B2B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D8B84D4;JMP gc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8271686E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D8E9791;JMP gd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FA94342;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA056BCBD;JMP ge;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FAB7ACC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0548533;JMP gf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FAE97BB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0516844;JMP gg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FB1B4AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA04E4B55;JMP gh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F9D1897;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA062E768;JMP gi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x304C7D15;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCFB382EA;JMP df;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3A7C04F9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC583FB06;JMP dh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FA02EBA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA05FD145;JMP gj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3FD7154C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC028EAB3;JMP dj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x48C3A49A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB73C5B65;JMP dp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0A97F7D5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF568082A;JMP dq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06E83E9C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF917C163;JMP dr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x233FB755;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDCC048AA;JMP du;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1A5C7808;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE5A387F7;JMP dx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37EC970E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC81368F1;JMP e0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD3E82A2C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2C17D5D3;JMP e4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC97EB533;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36814ACC;JMP e5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE73D4E27;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x18C2B1D8;JMP e8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEC6CF8FC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x13930703;JMP eb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE212DC9B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1DED2364;JMP ef;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0FD2701;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F02D8FE;JMP eh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC18AF126;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E750ED9;JMP ej;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCC1CCB91;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x33E3346E;JMP ek;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB38BB533;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C744ACC;JMP el;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x64D905E1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B26FA1E;JMP gw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDC3B1E5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x423C4E1A;JMP ep;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x64D5F4D7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B2A0B28;JMP gy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA051715B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FAE8EA4;JMP es;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AF591BA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x650A6E45;JMP ev;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x01A23F68;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE5DC097;JMP ex;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF721F6D2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x08DE092D;JMP ez;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE90BE8F5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16F4170A;JMP f1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDE858D96;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x217A7269;JMP f3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x862721BF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79D8DE40;JMP f6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F1F75FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0E08A04;JMP h6;a4:;Cc;Rz;MOVL	$22089088, R8;Sc;Jg;JMP	n4;a5:;MOVL	$22089008, R8;Sc;Jg;JMP	mu;a6:;Fu;Ao9;JEQ	a7;Cs;Xx;Ac;Ax;Ak;Aa;MOVL	$2, BX;Dp;Bv;a7:;Ac;Ax;Ak;Aa;AhK;Dp;Bv;a8:;Fu;Rp;Pk;Ac;Fe;Ad;JMP	dg;a9:;Fu;Rp;JEQ	aa;Cs;Xx;Ac;Ad;Fe;JMP	dg;aa:;Ac;Ax;Ak;Aa;AhL;Dp;Bv;ab:;Fu;Rp;AaH;Ac;Fe;Ak;Ax;JMP	dk;ac:;Aax;JNE	ag;Ac;Fe;Ak;Ax;JMP	dm;ad:;Fu;Rp;JEQ	ae;Cs;Xx;Ac;Ax;Ak;Aa;Ac5;Dp;Bv;ae:;Ac;Ax;Ak;Aa;Ak7;Dp;Bv;af:;Fu;Rp;JEQ	ai;Aax;JEQ	ah;ag:;Cs;Xx;Ac;Fe;Ak;Ax;Rv;ah:;Ac;Fe;Ak;Ax;JMP	dm;ai:;Ac;Ax;Ak;Aa;Afg;Dp;Bv;aj:;Fu;Rp;JEQ	ak;Cs;Xx;Ac;Fe;Ad;JMP	di;ak:;Ac;Ax;Ak;Aa;AhM;Dp;Bv;al:;Fu;Xv;Pk;Ac;Fe;Ad;JMP	dc;am:;Fu;Xv;JEQ	ao;Rq;Qi;Ac;Ax;Ak;Aa;Aa2;Dp;Bv;an:;Fu;Xv;Qi;ao:;Ac;Ax;Ak;Aa;Ahg;Dp;Bv;ap:;Cs;Xx;Ac;Ad;Fe;JMP	dc;aq:;Fu;Tn;Pk;Ac;Ad;Fe;JMP	d7;ar:;Fu;Tn;Pk;Ac;Fe;Ad;JMP	d1;as:;Fu;Yh;CMPL	R9, $23;JHI	at;MOVLQSX	R9, CX;Yl;SHLL	CX, R9;TESTL	$8388639, R9;JNE	aw;at:;Gc;ADDL	$-45, R8;JNE	au;Ac;Ax;Ak;Aa;AqQ;Dp;Bv;au:;Ih;JEQ	fc;Ks;JNE	av;Ac;Ax;Ak;Aa;MOVL	$9, BX;Dp;Bv;av:;Apk;Pk;Ac;Ax;Ak;Aa;AqJ;Dp;Bv;aw:;Ac;Ax;Ak;Ck;Ym;Dp;Bv;ax:;Fu;Rq;JEQ	b5;JMP	fd;ay:;Fu;Rq;JNE	az;Ac;Fe;Ak;Ax;JMP	et;az:;CMPL	R8, $124;Pk;Ac;Ax;Ak;Aa;MOVL	$15, BX;Dp;Bv;b0:;Fu;Aci;JNE	b1;Ac;Fe;Ak;Ax;JMP	em;b1:;CMPL	R8, $126;Pk;Ac;Ax;Ak;Aa;AhC;Dp;Bv;b2:;Fu;Aci;Pk;Ac;Fe;Ak;Ax;JMP	cj;b3:;Fu;Acj;Pk;Ac;Fe;Ad;JMP	d1;b4:;Fu;CMPL	R8, $64;Pk;b5:;Ac;Fe;Ak;Ax;JMP	et;b6:;Fu;Ape;JEQ	b7;Cs;Xx;Ac;Fe;Ak;Ax;JMP	eq;b7:;Ac;Ax;Ak;Aa;Aff;Dp;Bv;b8:;Fu;Gc;Aog;JEQ	b9;Ks;JNE	ba;b9:;Ac;Ax;Ak;Aa;AaY;Dp;Bv;ba:;AaN;Ev;AaA;Ac;Fe;Ak;Ax;JMP	e9;bb:;Fu;Gc;Aog;JEQ	bc;Ks;JNE	bd;bc:;Ac;Ax;Ak;Aa;Ud;Dp;Bv;bd:;AaN;Ev;JCS	bm;JMP	fd;be:;Fu;AgE;Vu;Pk;Ac;Fe;Ak;Ax;JMP	dv;bf:;Fu;Aeu;Vu;Pk;Ac;Fe;Ak;Ax;JMP	dy;bg:;Fu;Pz;Ev;AaA;Ac;Ep;Ak;JMP	cf;bh:;Fu;Pz;Ev;AaA;Ac;Fe;Ax;JMP	ii;bi:;Fu;Pz;Ev;AaA;Ac;Fe;Ak;Ax;JMP	e9;bj:;Fu;Pz;Ev;AaA;Ac;Fe;Ax;JMP	ix;bk:;Fu;Pz;Ev;AaA;Ac;Fe;Ak;Ax;Gg;bl:;Fu;Pz;Ev;AaA;bm:;Ac;Ax;Ak;Aa;Ahi;Dp;Bv;bn:;Fu;Iv;It;JCC	bo;Ac;Ax;Ak;Aa;Yr;Dp;Bv;bo:;Kf;Kc;JCC	bp;Ac;Ax;Ak;Aa;Yr;Dp;Bv;bp:;Jl;Gm;JCC	fe;Ac;Ax;Ak;Aa;Yr;Dp;Bv;bq:;Cc;Rz;Ql;MOVL	$22089088, R9;Jg;JMP	mk;br:;Cc;Rz;MOVL	$22089248, R8;Sc;Jg;JMP	mb;bs:;Cc;Rz;Ql;MOVL	$22089376, R9;Jg;JMP	m2;bt:;Cc;Rz;Ql;MOVL	$22089504, R9;Jg;JMP	ls;bu:;Cc;Rz;MOVL	$22089616, R8;Sc;Jg;JMP	lj;bv:;Cc;Rz;MOVL	$22089712, R8;Sc;Jg;JMP	l9;bw:;Cc;Rz;MOVL	$22089840, R8;Sc;Jg;JMP	l0;bx:;Cc;Rz;Ql;MOVL	$22089904, R9;Jg;JMP	kp;by:;Ac;Ax;Ak;Aa;Yq;Dp;Bv;bz:;Az;Bk;MOVW	$3, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	kn;Bp;Au;Bo;Bl;Ao;Bc;JNE	km;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Er;JEQ	ha;Acm;JEQ	ha;Do;Ck;JMP	d7;c0:;Az;Bk;AxH;Bm;Be;At;Ay;Br;Bq;Bi;JLS	kl;Bp;Au;Bo;Bl;Ao;Bc;JNE	kk;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;Aep;Hz;JGT	c2;Gc;Aoh;JNE	c1;Aa;Ac9;Bw;Bv;c1:;Hz;JNE	c4;Aa;Ada;Bw;Bv;c2:;Vr;JNE	c3;Aa;Afe;Bw;Bv;c3:;Vs;JEQ	fj;Xr;JEQ	cp;Gc;c4:;CMPL	R9, $45;JEQ	c5;CMPL	R9, $94;JEQ	cp;JMP	fi;c5:;Aa;Ae3;Bw;Bv;c6:;Az;Bk;AxH;Bm;Be;At;Ay;Br;Bq;Bi;JLS	kj;Bp;Au;Bo;Bl;Ao;Bc;JNE	ki;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;AjI;JNE	c7;Aa;Ada;Bw;Bv;c7:;Hz;AcO;Aa;Afe;Bw;Bv;c8:;Az;Bk;AxI;Bm;Be;At;Ay;Br;Bq;Bi;JLS	kh;Bp;Au;Bo;Bl;Ao;Bc;JNE	kg;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Qd;Na;Do;Hr;Aa;Afd;Ax;Bw;Bv;c9:;Az;Bk;AxI;Bm;Be;At;Ay;Br;Bq;Bi;JLS	kf;Bp;Au;Bo;Bl;Ao;Bc;JNE	ke;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;AjI;AcL;Aa;Afd;Bw;Bv;ca:;Hz;JNE	fm;Aa;AhE;Bw;Bv;cb:;Az;Bk;MOVW	$411, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	kd;Bp;Au;Bo;Bl;Ao;Bc;JNE	kc;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Apl;Na;Do;Hr;Aa;AhB;Ax;Bw;Bv;cc:;Az;Bk;AxJ;Bm;Be;At;Ay;Br;Bq;Bi;JLS	kb;Bp;Au;Bo;Bl;Ao;Bc;JNE	ka;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Acd;JNE	cd;Aa;Aa6;Bw;Bv;cd:;AeG;JNE	fu;Aa;Aa6;Bw;Bv;ce:;Az;Bk;AxJ;Bm;Be;At;Ay;Br;Bq;Bi;JLS	k9;Bp;Au;Bo;Bl;Ao;Bc;JNE	k8;Al;Ac;Ap;Aq;Aj;Ar;ArX;Agx;Ab;Bu;AeC;JCC	fv;Do;Cd;cf:;Aa;Ac4;Zu;Ax;Li;Bv;cg:;Az;Bk;AxK;Bm;Be;At;Ay;Br;Bq;Bi;JLS	k7;Bp;Au;Bo;Bl;Ao;Bc;JNE	k6;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $58;Na;Do;Hr;Aa;Ac6;Ax;Bw;Bv;ch:;Az;Bk;AxK;Bm;Be;At;Ay;Br;Bq;Bi;JLS	k5;Bp;Au;Bo;Bl;Ao;Bc;JNE	k4;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;ADDL	$-58, DI;JNE	ci;Aa;Ac6;Bw;Bv;ci:;Vs;JNE	fy;Ck;cj:;Ahk;Jr;Aa;Bv;ck:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	k3;Bp;Au;Bo;Bl;Ao;Bc;JNE	k2;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;AoO;JNE	cl;Aa;Ae3;Bw;Bv;cl:;AeH;JNE	cm;Aa;Ae3;Bw;Bv;cm:;AeG;JNE	g0;Ck;JMP	d2;cn:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	k1;Bp;Au;Bo;Bl;Ao;Bc;JNE	k0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $42;Na;Do;Ck;JMP	d1;co:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jz;Bp;Au;Bo;Bl;Ao;Bc;JNE	jy;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;ADDL	$-35, DI;JEQ	cp;LEAL	-36(R8), R9;Md;JLS	g2;Vs;AcM;cp:;Aa;Wf;Bw;Bv;cq:;Tn;JNE	cr;MOVL	$73, DX;JMP	ih;cr:;CMPL	R8, $124;JNE	g1;Aa;Aa5;Bw;Bv;cs:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jx;Bp;Au;Bo;Bl;Ao;Bc;JNE	jw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Aep;JNE	ct;Aa;Aa5;Bw;Bv;ct:;Vr;JNE	g3;Ck;JMP	d2;cu:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jv;Bp;Au;Bo;Bl;Ao;Bc;JNE	ju;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Qd;Na;Do;Ck;JMP	d1;cv:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jt;Bp;Au;Bo;Bl;Ao;Bc;JNE	js;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;CMPL	DI, $35;JNE	cw;Ck;JMP	d2;cw:;Acd;JNE	cx;Ck;JMP	d2;cx:;AeH;JEQ	da;Tw;cy:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jr;Bp;Au;Bo;Bl;Ao;Bc;JNE	jq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Apl;Na;Do;Ck;JMP	d1;cz:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jp;Bp;Au;Bo;Bl;Ao;Bc;JNE	jo;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $64;Na;Do;MOVL	$64, DX;Qm;JMP	jn;d0:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jm;Bp;Au;Bo;Bl;Ao;Bc;JNE	jl;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $124;Na;Do;Ck;d1:;Hr;Ax;d2:;Wf;Jr;Aa;Bv;d3:;Az;Bk;Xf;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jk;Bp;Au;Bo;Bl;Ao;Bc;JNE	jj;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Ace;JNE	d4;Aa;Wf;Bw;Bv;d4:;AeG;JNE	g5;Aa;Wf;Bw;Bv;d5:;Az;Bk;AxL;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ji;Bp;Au;Bo;Bl;Ao;Bc;JNE	jh;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $45;Na;Do;Ck;JMP	d7;d6:;Az;Bk;AxL;Bm;Be;At;Ay;Br;Bq;Bi;JLS	jg;Bp;Au;Bo;Bl;Ao;Bc;JNE	jf;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Acd;JNE	d8;Ck;Dk;Ai;d7:;Hr;Aa1;Ax;Jr;Aa;Bv;d8:;AeG;JNE	d9;Aa;Ahn;Bw;Bv;d9:;AeH;Cf;da:;Aa;Ac8;Bw;Bv;db:;Az;Bk;MOVW	$421, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	je;Bp;Au;Bo;Bl;Ao;Bc;JNE	jd;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $42;Na;Do;Ck;dc:;Hr;AqK;Ax;Jr;Aa;Bv;dd:;Az;Bk;MOVW	$423, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	jc;Bp;Au;Bo;Bl;Ao;Bc;JNE	jb;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;ADDL	$-62, SI;JEQ	de;CMPL	SI, $2;JNE	gb;de:;Do;Hr;Aa;Wf;Ax;Bw;Bv;df:;Az;Bk;MOVW	$431, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	ja;Bp;Au;Bo;Bl;Ao;Bc;JNE	j9;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Akt;Na;Do;Ck;dg:;Hr;Ahy;Ax;Jr;Aa;Bv;dh:;Az;Bk;MOVW	$432, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	j8;Bp;Au;Bo;Bl;Ao;Bc;JNE	j7;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Akt;Na;Do;Ck;di:;Hr;Afc;Ax;Jr;Aa;Bv;dj:;Az;Bk;MOVW	$433, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	j6;Bp;Au;Bo;Bl;Ao;Bc;JNE	j5;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;CMPL	DI, $39;JNE	dl;Ck;dk:;AhN;Jr;Aa;Bv;dl:;Ti;JNE	dn;Ck;dm:;Ac7;Jr;Aa;Bv;dn:;Dq;JEQ	gk;Ck;do:;Afb;Jr;Aa;Bv;dp:;Az;Bk;MOVW	$434, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	j4;Bp;Au;Bo;Bl;Ao;Bc;JNE	j3;Al;Ac;Ap;Aq;Aj;Ar;ArX;Agx;Ab;Bu;AeC;JCC	gl;Do;Cd;JMP	j2;dq:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	j1;Bp;Au;Bo;Bl;Ao;Bc;JNE	j0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;MOVQ	CX, 160(SP);Cw;MOVL	$22089984, SI;AqE;Fu;JMP	iv;dr:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	it;Bp;Au;Bo;Bl;Ao;Bc;JNE	is;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Th;JEQ	dt;Eu;JEQ	e6;Mx;JNE	ds;Aa;Ae8;Bw;Bv;ds:;Ri;Gx;JCC	gm;Ck;JMP	ir;dt:;Aa;Ak6;Bw;Bv;du:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	iq;Bp;Au;Bo;Bl;Ao;Bc;JNE	ip;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	dw;Aoy;AgO;JNE	gn;Ck;dv:;AlO;Jr;Aa;Bv;dw:;Aa;Ol;Bw;Bv;dx:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	io;Bp;Au;Bo;Bl;Ao;Bc;JNE	in;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	dz;Aoz;AgO;JNE	go;Ck;dy:;AlP;Jr;Aa;Bv;dz:;Aa;Ahs;Bw;Bv;e0:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	im;Bp;Au;Bo;Bl;Ao;Bc;JNE	il;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	e3;AaM;Ev;JCC	e1;Aa;Yr;Bw;Bv;e1:;AeU;Gm;JCC	e2;Aa;Yr;Bw;Bv;e2:;Aam;Xt;JCC	gp;Aa;Yr;Bw;Bv;e3:;Aa;Afa;Bw;Bv;e4:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ik;Bp;Au;Bo;Bl;Ao;Bc;JNE	ij;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;MOVQ	CX, 160(SP);Cw;MOVL	$22090032, SI;AqE;Fu;JMP	ic;e5:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ia;Bp;Au;Bo;Bl;Ao;Bc;JNE	i9;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	e7;Eu;JEQ	e6;Ri;Gx;JCC	gq;Aa;Ak4;Bw;Bv;e6:;Aa;Ahr;Bw;Bv;e7:;Aa;Ae7;Bw;Bv;e8:;Az;Bk;AbW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i8;Bp;Au;Bo;Bl;Ao;Bc;JNE	i7;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	ea;Ri;Gx;JCC	gr;Ck;e9:;Ak5;Jr;Aa;Bv;ea:;Aa;AaY;Bw;Bv;eb:;Az;Bk;AuV;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i6;Bp;Au;Bo;Bl;Ao;Bc;JNE	i5;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	ee;Eu;JNE	ec;Aa;Ae5;Bw;Bv;ec:;Ri;Gx;JCC	gs;Ck;ed:;Ahh;Jr;Aa;Bv;ee:;Aa;Ae9;Bw;Bv;ef:;Az;Bk;AuV;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i4;Bp;Au;Bo;Bl;Ao;Bc;JNE	i3;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Mx;JEQ	eg;Ri;Gx;JCC	gt;Aa;Ahi;Bw;Bv;eg:;Aa;Ud;Bw;Bv;eh:;Az;Bk;AuV;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i2;Bp;Au;Bo;Bl;Ao;Bc;JNE	i1;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Eu;JEQ	ei;Ri;Gx;JCC	gu;Aa;Ahh;Bw;Bv;ei:;Aa;Ae5;Bw;Bv;ej:;Az;Bk;MOVW	$437, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	i0;Bp;Au;Bo;Bl;Ao;Bc;JNE	hz;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;Akt;Na;Do;Hr;Aa;Ac5;Ax;Bw;Bv;ek:;Az;Bk;AxM;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hy;Bp;Au;Bo;Bl;Ao;Bc;JNE	hx;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Mh;CMPL	SI, $33;Na;Co;JMP	eo;el:;Az;Bk;AxM;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hw;Bp;Au;Bo;Bl;Ao;Bc;JNE	hv;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Akb;JEQ	en;Ace;JNE	gv;Ck;em:;AhJ;Jr;Aa;Bv;en:;Lp;Ai;MOVQ	DX, SI;eo:;Aa;Aa6;Bw;Nu;Ai;Lb;Bv;ep:;Az;Bk;MOVW	$439, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	hu;Bp;Au;Bo;Bl;Ao;Bc;JNE	ht;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;AeJ;JEQ	er;Dq;JEQ	gx;Ck;eq:;Ae4;Jr;Aa;Bv;er:;Aa;Aff;Bw;Bv;es:;Az;Bk;AxN;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hs;Bp;Au;Bo;Bl;Ao;Bc;JNE	hr;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Acd;JEQ	eu;CMPL	DI, $64;JNE	gz;Ck;et:;Aa6;Jr;Aa;Bv;eu:;Aa;Yn;Bw;Bv;ev:;Az;Bk;AxN;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hq;Bp;Au;Bo;Bl;Ao;Bc;JNE	hp;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;CMPL	DI, $64;JEQ	ew;Aoy;AeH;JNE	h0;Aa;Wf;Bw;Bv;ew:;Aa;AhG;Bw;Bv;ex:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ho;Bp;Au;Bo;Bl;Ao;Bc;JNE	hn;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;AjH;AaD;Vr;JNE	ey;Aa;Aht;Bw;Bv;ey:;Yf;Gx;AaB;AkI;Aj9;AaB;Qb;AaD;Ny;Ag3;Aka;JLS	f5;JMP	h1;ez:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hm;Bp;Au;Bo;Bl;Ao;Bc;JNE	hl;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;AjH;AaD;Vs;JNE	f0;Aa;Ahy;Bw;Bv;f0:;Yf;Gx;AaB;AkI;Aj9;AaB;Qb;AaD;Ny;Ag3;Aka;JLS	f5;JMP	h2;f1:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hk;Bp;Au;Bo;Bl;Ao;Bc;JNE	hj;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;AjH;AaD;Vs;JNE	f2;Aa;Afb;Bw;Bv;f2:;Yf;Gx;AaB;AkI;Aj9;AaB;Qb;AaD;Ny;Ag3;Aka;JLS	f5;JMP	h3;f3:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hi;Bp;Au;Bo;Bl;Ao;Bc;AaJ;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;Gv;AjH;AaD;Vs;JNE	f4;Aa;Ac5;Bw;Bv;f4:;Yf;Gx;AaB;AkI;Aj9;AaB;Qb;AaD;Ny;Ag3;Aka;JHI	h4;f5:;Aa;Fh;Bw;Bv;f6:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hg;Bp;Au;Bo;Bl;Ao;Bc;JNE	hf;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Gb;CMPL	DI, $36;JNE	f7;Aa;Fh;Bw;Bv;f7:;AaM;Ev;JCC	f8;Aa;Fh;Bw;Bv;f8:;LEAL	-192(DI), R8;Tl;JCC	f9;Aa;Fh;Bw;Bv;f9:;Mx;JNE	fa;Aa;Fh;Bw;Bv;fa:;Ft;Gw;Gy;JCC	h5;Aa;Fh;Bw;fb:;Az;AcS;AjR;Gp;Fa;Ge;Gl;Tq;JLS	he;Gk;Gs;AdT;Aai;AbU;Rr;AaC;JMP	hd;fc:;Ac;Ep;Ak;Hf;fd:;Ac;Ep;Ak;Hf;fe:;Ac;Ep;Ak;Hf;ff:;Gt;Ho;fg:;MOVL	$2, AX;Ho;fh:;AlA;Ho;fi:;Cd;Hf;fj:;Cd;Hf;fk:;Cd;Hf;fl:;MOVL	$404, AX;Ho;fm:;Cd;Hf;fn:;MOVL	$405, AX;Ho;fo:;MOVL	$406, AX;Ho;fp:;MOVL	$407, AX;Ho;fq:;MOVL	$408, AX;Ho;fr:;MOVL	$409, AX;Ho;fs:;MOVL	$411, AX;Ho;ft:;MOVL	$412, AX;Ho;fu:;Cd;Hf;fv:;Ai;Ij;fw:;MOVL	$414, AX;Ho;fx:;MOVL	$415, AX;Ho;fy:;Cd;Hf;fz:;MOVL	$417, AX;Ho;g0:;Ai;Ij;g1:;Cd;Hf;g2:;Cd;Hf;g3:;Cd;Hf;g4:;Ai;Ij;g5:;Cd;Hf;g6:;MOVL	$418, AX;Ho;g7:;Ai;Ij;g8:;MOVL	$420, AX;Ho;g9:;MOVL	$422, AX;Ho;ga:;MOVL	$423, AX;Ho;gb:;Hr;Cd;Hf;gc:;MOVL	$424, AX;Ho;gd:;MOVL	$425, AX;Ho;ge:;MOVL	$426, AX;Ho;gf:;MOVL	$427, AX;Ho;gg:;MOVL	$428, AX;Ho;gh:;MOVL	$429, AX;Ho;gi:;MOVL	$430, AX;Ho;gj:;MOVL	$433, AX;Ho;gk:;Ai;Ij;gl:;Ai;Ij;gm:;Ai;Ij;gn:;Ai;Ij;go:;Ai;Ij;gp:;Cd;Hf;gq:;Cd;Hf;gr:;Ai;Ij;gs:;Ai;Ij;gt:;Ai;Ij;gu:;Ai;Ij;gv:;Ai;Ij;gw:;MOVL	$439, AX;Ho;gx:;Ai;Ij;gy:;MOVL	$440, AX;Ho;gz:;Ai;Ij;h0:;Cd;Hf;h1:;Ai;Ij;h2:;Ai;Ij;h3:;Ai;Ij;h4:;Ai;Ij;h5:;Cd;Hf;h6:;MOVL	$441, AX;h7:;Az;Bk;AnU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hc;Bp;Au;Bo;Bl;Ao;Bc;JNE	hb;Al;Ac;Ap;Aq;Aj;Ar;Ds;Qy;Dg;Ai;Ij;h8:;Ac;As;Ak;h9:;Ge;Ab6;Ut;AbG;Jv;ha:;Hr;Cd;Hf;hb:;Ag;Af;hc:;Ae;hd:;Fd;Fx;Ag;Af;he:;Ae;hf:;Ag;Af;hg:;Ae;hh:;Ag;Af;hi:;Ae;hj:;Ag;Af;hk:;Ae;hl:;Ag;Af;hm:;Ae;hn:;Ag;Af;ho:;Ae;hp:;Ag;Af;hq:;Ae;hr:;Ag;Af;hs:;Ae;ht:;Ag;Af;hu:;Ae;hv:;Ag;Af;hw:;Ae;hx:;Ag;Af;hy:;Ae;hz:;Ag;Af;i0:;Ae;i1:;Ag;Af;i2:;Ae;i3:;Ag;Af;i4:;Ae;i5:;Ag;Af;i6:;Ae;i7:;Ag;Af;i8:;Ae;i9:;Ag;Af;ia:;Ae;ib:;Rk;ic:;Cz;Ct;JGE	id;MOVL	SI, 96(SP);MOVL	DI, 92(SP);Ah;Bh;Bf;Bg;MOVQ	160(SP), CX;AiK;MOVL	92(SP), DI;Fu;Cr;Ab;id:;Af4;Au0;AgT;JEQ	if;ADDL	$2, DI;AoK;JLS	ib;LEAL	-48(R8), SI;Acm;JCC	ie;Ck;JMP	ii;ie:;Ad;Ij;if:;ADDL	$2, SI;Fw;MOVWLZX	(SI)(CX*1), SI;ig:;Su;Ak;ih:;Ia;Bw;Aa;Bv;ii:;Ak;Ak4;Jr;Aa;Bv;ij:;Ag;Af;ik:;Ae;il:;Ag;Af;im:;Ae;in:;Ag;Af;io:;Ae;ip:;Ag;Af;iq:;Ae;ir:;AhO;Jr;Aa;Bv;is:;Ag;Af;it:;Ae;iu:;Rk;iv:;Cz;Ct;JGE	iw;MOVL	SI, 116(SP);MOVL	DI, 84(SP);Ah;Bh;Bf;Bg;MOVQ	160(SP), CX;Al4;MOVL	84(SP), DI;Fu;Cr;Ab;iw:;Af4;Au0;AgT;JEQ	iz;ADDL	$2, DI;CMPL	DI, $15;JLS	iu;LEAL	-48(R8), SI;Acm;JCC	iy;Ck;ix:;Ak;JMP	ir;iy:;Ad;Ij;iz:;LEAL	2(SI), DI;Jq;MOVWLZX	(DI)(CX*1), SI;JMP	ig;j0:;Ag;Af;j1:;Ae;j2:;Aa;Afh;Zu;Ax;Li;Bv;j3:;Ag;Af;j4:;Ae;j5:;Ag;Af;j6:;Ae;j7:;Ag;Af;j8:;Ae;j9:;Ag;Af;ja:;Ae;jb:;Ag;Af;jc:;Ae;jd:;Ag;Af;je:;Ae;jf:;Ag;Af;jg:;Ae;jh:;Ag;Af;ji:;Ae;jj:;Ag;Af;jk:;Ae;jl:;Ag;Af;jm:;Ae;jn:;Hr;Ax;AiO;Ia;Aa;Bv;jo:;Ag;Af;jp:;Ae;jq:;Ag;Af;jr:;Ae;js:;Ag;Af;jt:;Ae;ju:;Ag;Af;jv:;Ae;jw:;Ag;Af;jx:;Ae;jy:;Ag;Af;jz:;Ae;k0:;Ag;Af;k1:;Ae;k2:;Ag;Af;k3:;Ae;k4:;Ag;Af;k5:;Ae;k6:;Ag;Af;k7:;Ae;k8:;Ag;Af;k9:;Ae;ka:;Ag;Af;kb:;Ae;kc:;Ag;Af;kd:;Ae;ke:;Ag;Af;kf:;Ae;kg:;Ag;Af;kh:;Ae;ki:;Ag;Af;kj:;Ae;kk:;Ag;Af;kl:;Ae;km:;Ag;Af;kn:;Ae;ko:;Nx;kp:;Cz;Ct;JGE	kq;MOVL	R9, 120(SP);MOVL	R8, 88(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;Zq;ArY;Jg;Cr;kq:;Kl;Iz;Hu;JEQ	kx;Ig;AgS;JLS	ko;Jf;Is;JCC	kr;Arq;Kt;kr:;Jb;JNE	ks;Arq;Kt;ks:;Yg;Jc;JCC	kt;Ac;Ax;Fe;JMP	ii;kt:;Wa;Tl;JCC	ku;Ac;Ax;Ak;Aa;Fh;Dp;Bv;ku:;Wb;Tm;JCC	kv;Ac;Ax;Ak;Aa;Fh;Dp;Bv;kv:;Wc;Vt;JCC	kw;Ac;Ax;Ak;Aa;Fh;Dp;Bv;kw:;Ac;Ep;Ak;Hf;kx:;Qj;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;ky:;Ax;Ak;Ck;Wt;Dp;Ab;Bv;kz:;Mw;l0:;Cz;Ct;JGE	l1;AtO;Ai4;Ac;Ah;Bh;Bf;Bg;Eh;Vb;ArZ;Aip;Jg;Cr;l1:;Iy;Iz;Hu;JEQ	l7;Rj;CMPL	R9, $29;JLS	kz;Jf;Is;JCC	l2;Arp;Kt;l2:;Jb;JNE	l3;Arp;Kt;l3:;Wa;Tl;JCC	l4;Ac;Ax;Ak;Aa;Fh;Dp;Bv;l4:;Wb;Tm;JCC	l5;Ac;Ax;Ak;Aa;Fh;Dp;Bv;l5:;Wc;Vt;JCC	l6;Ac;Ax;Ak;Aa;Fh;Dp;Bv;l6:;Ac;Ep;Ak;Hf;l7:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;l8:;Mw;l9:;Cz;Ct;JGE	la;MOVL	R8, 128(SP);MOVL	R9, 60(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;AhZ;AsO;Jg;Cr;la:;Iy;Iz;Hu;JEQ	lh;Rj;CMPL	R9, $59;JLS	l8;Jf;Is;JCC	lb;Aro;Kt;lb:;Jb;JNE	lc;Aro;Kt;lc:;Yg;Jc;JCC	ld;Ac;Fe;Ak;Ax;JMP	ir;ld:;Wa;Tl;JCC	le;Ac;Ax;Ak;Aa;Fh;Dp;Bv;le:;Wb;Tm;JCC	lf;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lf:;Wc;Vt;JCC	lg;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lg:;Ac;Ep;Ak;Hf;lh:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;li:;Mw;lj:;Cz;Ct;JGE	lk;MOVL	R8, 132(SP);MOVL	R9, 64(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;MOVL	132(SP), R8;AfL;Jg;Cr;lk:;Iy;Iz;Hu;JEQ	lq;Rj;CMPL	R9, $45;JLS	li;Jf;Is;JCC	ll;Arn;Kt;ll:;Jb;JNE	lm;Arn;Kt;lm:;Wa;Tl;JCC	ln;Ac;Ax;Ak;Aa;Fh;Dp;Bv;ln:;Wb;Tm;JCC	lo;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lo:;Wc;Vt;JCC	lp;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lp:;Ac;Ep;Ak;Hf;lq:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;lr:;Nx;ls:;Cz;Ct;JGE	lt;AtY;Am9;Ac;Ah;Bh;Bf;Bg;Eh;Vb;AiF;Afo;Jg;Cr;lt:;Kl;Iz;Hu;JEQ	m0;Ig;CMPL	R8, $51;JLS	lr;Jf;Is;JCC	lu;Arm;Kt;lu:;Jb;JNE	lv;Arm;Kt;lv:;ApM;Ev;JCC	lw;Ac;Ep;Ak;JMP	j2;lw:;Wa;Tl;JCC	lx;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lx:;Wb;Tm;JCC	ly;Ac;Ax;Ak;Aa;Fh;Dp;Bv;ly:;Wc;Vt;JCC	lz;Ac;Ax;Ak;Aa;Fh;Dp;Bv;lz:;Ac;Ep;Ak;Hf;m0:;Qj;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;m1:;Nx;m2:;Cz;Ct;JGE	m3;MOVL	R9, 140(SP);AtS;Ac;Ah;Bh;Bf;Bg;Eh;Vb;Jo;Ki;Jg;Cr;m3:;Kl;Iz;Hu;JEQ	m9;Ig;CMPL	R8, $59;JLS	m1;Jf;Is;JCC	m4;Arl;Kt;m4:;Jb;JNE	m5;Arl;Kt;m5:;Wa;Tl;JCC	m6;Ac;Ax;Ak;Aa;Fh;Dp;Bv;m6:;Wb;Tm;JCC	m7;Ac;Ax;Ak;Aa;Fh;Dp;Bv;m7:;Wc;Vt;JCC	m8;Ac;Ax;Ak;Aa;Fh;Dp;Bv;m8:;Ac;Ep;Ak;Hf;m9:;Qj;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;ma:;Mw;mb:;Cz;Ct;JGE	mc;MOVL	R8, 144(SP);MOVL	R9, 76(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;Ix;AfP;Jg;Cr;mc:;Iy;Iz;Hu;JEQ	mi;Rj;CMPL	R9, $57;JLS	ma;Jf;Is;JCC	md;Ark;Kt;md:;Jb;JNE	me;Ark;Kt;me:;Wa;Tl;JCC	mf;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mf:;Wb;Tm;JCC	mg;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mg:;Wc;Vt;JCC	mh;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mh:;Ac;Ep;Ak;Hf;mi:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;mj:;Nx;mk:;Cz;Ct;JGE	ml;MOVL	R9, 148(SP);MOVL	R8, 80(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;AfQ;Afr;Jg;Cr;ml:;Kl;Iz;Hu;JEQ	ms;Ig;CMPL	R8, $71;JLS	mj;Jf;Is;JCC	mm;Ahu;Kt;mm:;Jb;JNE	mn;Ahu;Kt;mn:;ApM;Ev;JCC	mo;Ac;Ep;Ak;JMP	j2;mo:;Wa;Tl;JCC	mp;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mp:;Wb;Tm;JCC	mq;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mq:;Wc;Vt;JCC	mr;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mr:;Ac;Ep;Ak;Hf;ms:;Qj;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;mt:;Mw;mu:;Cz;Ct;JGE	mv;MOVL	R8, 152(SP);MOVL	R9, 108(SP);Ac;Ah;Bh;Bf;Bg;Eh;Vb;MOVL	152(SP), R8;MOVL	108(SP), R9;Jg;Cr;mv:;Iy;Iz;Hu;JEQ	n2;Rj;CMPL	R9, $37;JLS	mt;Jf;Is;JCC	mw;Ok;Kt;mw:;Jb;JNE	mx;Ok;Kt;mx:;Yg;Jc;JCC	my;Ac;Fe;Ak;Ax;JMP	ir;my:;Wa;Tl;JCC	mz;Ac;Ax;Ak;Aa;Fh;Dp;Bv;mz:;Wb;Tm;JCC	n0;Ac;Ax;Ak;Aa;Fh;Dp;Bv;n0:;Wc;Vt;JCC	n1;Ac;Ax;Ak;Aa;Fh;Dp;Bv;n1:;Ac;Ep;Ak;Hf;n2:;Ig;Dj;MOVWLZX	(R8)(DI*1), DX;Ac;Ad;MOVL	52(SP), BX;JMP	jn;n3:;Mw;n4:;Cz;Ct;JGE	n5;MOVL	R8, 156(SP);AtX;Ac;Ah;Bh;Bf;Bg;Eh;Vb;MOVL	156(SP), R8;Mg;Jg;Cr;n5:;Iy;Iz;Hu;JEQ	nc;Rj;CMPL	R9, $71;JLS	n3;Jf;Is;JCC	n6;Ahu;Kt;n6:;Jb;JNE	n7;Ahu;Kt;n7:;ApM;Ev;JCC	n8;Ac;Ep;Ak;JMP	j2;n8:;Wa;Tl;JCC	n9;Ac;Ax;Ak;Aa;Fh;Dp;Bv;n9:;Wb;Tm;JCC	na;Ac;Ax;Ak;Aa;Fh;Dp;Bv;na:;Wc;Vt;JCC	nb;Ac;Ax;Ak;Aa;Fh;Dp;Bv;nb:;Ac;Ep;Ak;Hf;nc:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Dp;Bv;nd:;Ff;Fx;Ag;Af;ne:;Ae;Rf

TEXT ·Fn262(SB), $392-28
Pd;Pc;Ow;Ox;Af5;Fm;Hx;Of;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Hv;Ab;a0:;Aad;AsW;MOVL	R10, 120(SP);LEAL	-224(R10), R11;AmY;Am0;LEAL	24(BX), R12;MOVL	R12, 316(SP);LEAL	32(BX), R13;AtI;MOVL	(R13)(R9*1), R15;MOVL	(R12)(R9*1), DX;CMPL	R15, $31;JHI	a3;Ga;Ry;MOVQ	·_consts+112(SB), SI;Gu;Cj;Dr;Ea;Dz;Ez;JLS	dy;Dy;Cg;Ms;Ns;Ajr;Ii;JNE	dx;Al;MOVL	$768, BX;Av;Aj;Aw;Ds;Hc;Oy;Og;a1:;MOVQ	·_consts+96(SB), SI;Gu;Cj;Dr;Ea;Dz;Ez;JLS	dw;Dy;Cg;Ms;AbQ;AnS;Od;JNE	dv;Lz;Ia;MOVL	$768, CX;Eb;Av;Lf;Aw;Eh;Mt;Aac;Ai;Jj;Vj;a2:;MOVL	312(SP), R10;MOVL	$32, (SI)(R10*1);Cn;Cl;MOVL	120(SP), R10;Al3;MOVL	316(SP), R12;Ami;Dw;MOVL	AX, DX;Aaj;Ab;Dv;a3:;MOVL	DX, (R9)(R12*1);MOVQ	·_consts+104(SB), DX;MOVL	(DX)(R9*1), SI;Dq;JNE	a4;Ani;a4:;MOVL	DI, 140(SP);Gh;By;MOVL	$1814231, BX;Alp;AiS;Bw;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Gf;MOVL	$1814439, BX;Alg;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Gf;MOVL	$1814297, BX;Arf;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Az;LEAL	28(R8), R9;MOVL	R9, 308(SP);LEAL	4(R8), R10;Cw;MOVL	$0, (DX)(R9*1);MOVL	(R10)(DX*1), R11;Db;JNE	a5;Hy;JMP	as;a5:;MOVL	R10, 304(SP);Rg;JMP	a7;a6:;MOVL	R10, R12;MOVL	304(SP), R10;a7:;MOVL	R12, 64(SP);Cz;Ct;JGE	a8;MOVL	R11, 204(SP);AuG;Ah;Bh;Bf;Bg;Anu;Az;Amh;MOVL	204(SP), R11;MOVL	64(SP), R12;Cr;Ab;a8:;AtT;ArE;AiZ;SHLL	$5, R12;LEAL	(R12)(R15*1), SI;LEAL	28(SI), SI;Fw;AhR;LEAL	(R12)(R15*1), R10;Vr;JEQ	ar;MOVQ	R13, 336(SP);MOVL	R15, 116(SP);MOVL	R12, 200(SP);MOVL	R10, 76(SP);MOVQ	SI, 328(SP);Ne;LEAL	-64(DI), SI;MOVL	CX, (DX)(SI*1);ADDL	$-64, DI;Zm;MOVL	SI, 112(SP);AeS;Jt;Aeo;AiR;Ee;By;Oq;MOVL	$1814320, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Bu;Fu;Jt;AiH;Dj;MOVQ	R8, 320(SP);Nc;Ne;LEAL	-76(DI), R9;AtN;LEAL	-80(DI), R8;AfL;Anb;ADDL	$-80, DI;AiA;MOVL	R8, 108(SP);AkG;Uy;Agw;AiQ;Pl;By;Oq;MOVL	$1804733, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Bu;Yy;Jt;MOVQ	328(SP), R8;Nc;Ih;JNE	a9;Pl;By;MOVL	$1814203, BX;MOVL	$10, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Bu;a9:;Aup;Nc;MOVL	200(SP), R9;LEAL	(R8)(R9*1), R10;Gj;Qn;LEAL	156(R10), R11;Aa8;ApF;LEAL	8(R12), R12;Ji;MOVL	(R12)(DX*1), R13;Aau;JLS	aa;MOVL	R11, (DX)(R12*1);AbA;aa:;LEAL	152(R10), R12;LEAL	(R8)(R9*1), R8;LEAL	28(R8), R8;Dj;Nc;Aa9;Ih;JEQ	ab;AiW;AnW;Cs;AaH;LEAL	20(R10), R8;Nc;Cs;AaH;ab:;ADDL	$500, R12;ac:;Ne;LEAL	-88(DI), R8;AwZ;LEAL	-92(DI), R8;SUBL	R13, R11;AwU;LEAL	-96(DI), R8;AfL;Anb;ADDL	$-96, DI;AiA;MOVL	R8, 132(SP);AkG;Uy;Agw;AiQ;Pl;By;Oq;MOVL	$1775740, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Al4;Amc;LEAL	(R8)(SI*1), R9;LEAL	4(R9), R9;Fk;Qx;MOVL	132(SP), R11;Am0;AwK;Db;JEQ	ah;MOVQ	R9, 336(SP);Qk;By;MOVL	$1804964, BX;MOVL	$9, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Aup;Afi;LEAL	4(R9), R10;Qn;Cw;Ec;JNE	ad;Al4;Amc;Ma;Act;ad:;Ne;LEAL	-112(DI), SI;MOVL	SI, 300(SP);LEAL	-112(DI), R10;MOVL	R10, 216(SP);Alp;Ja;JMP	af;ae:;Ah4;ADDL	$20, CX;Ne;Dl;AfU;Anj;Ps;Aup;MOVL	216(SP), R10;af:;MOVL	R11, 224(SP);MOVL	CX, 232(SP);Cz;Ct;JGE	ag;MOVL	R9, 220(SP);MOVQ	DX, 376(SP);Ah;Bh;Bf;Bg;Ah4;MOVQ	376(SP), DX;Ps;MOVL	220(SP), R9;MOVL	216(SP), R10;Cr;Ab;ag:;Wv;Nc;AjP;Dj;AnW;Ai2;Zm;MOVL	SI, 128(SP);AeS;Jt;Aeo;MOVL	R10, (DX)(SI*1);Ee;By;Oq;MOVL	$1776000, CX;AiV;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Amd;INCL	SI;Fm;Abg;Uy;MOVQ	336(SP), R9;AlU;LEAL	4(R10), R11;Aa8;Akh;JHI	ae;Al4;MOVQ	R8, R10;Amc;ah:;LEAL	(R8)(SI*1), R8;LEAL	12(R8), R8;Dj;MOVL	(R8)(DX*1), R8;Cs;JEQ	an;LEAL	72(R8), R9;MOVL	R9, 300(SP);AwK;ADDL	$48, R8;CMPL	R11, $25;JCS	ai;Iy;AwD;ai:;AtQ;Qk;By;MOVL	$1804995, BX;MOVL	$24, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;MOVL	300(SP), R8;Afi;Cw;Ef;JNE	aj;Ma;Qe;aj:;Ne;LEAL	-128(DI), SI;MOVL	SI, 296(SP);LEAL	-128(DI), R9;MOVL	R9, 156(SP);As;Acu;ak:;Ne;MOVL	156(SP), R9;Dl;Mp;Asj;MOVL	300(SP), R8;al:;MOVL	CX, 228(SP);Cz;Ct;JGE	am;MOVQ	DX, 376(SP);Ah;Bh;Bf;Bg;MOVL	228(SP), CX;MOVQ	376(SP), DX;Asj;MOVL	156(SP), R9;Cr;Ab;am:;Aft;AjP;Dj;AjS;MOVBQSX	(R8), R8;Ai2;Zm;MOVL	SI, 124(SP);AeS;Jt;Aeo;MOVL	R9, (DX)(SI*1);Ee;By;Oq;MOVL	$1804780, CX;Zz;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;MOVL	228(SP), SI;INCL	SI;Fm;MOVL	124(SP), R9;Uy;MOVL	300(SP), R9;AlU;CMPL	R10, SI;JHI	ak;MOVQ	R8, R10;an:;Qk;By;MOVL	$1814353, BX;Aly;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;MOVL	308(SP), R8;Afi;ApT;MOVL	312(SP), R11;AhP;Cw;Ads;ArE;CMPL	R12, R10;JCC	aq;LEAL	(R12)(R12*1), SI;CMPL	R10, SI;CMOVLCS	SI, R10;CMPL	R10, $8;AhH;CMOVLHI	R10, SI;MOVL	SI, 196(SP);ApI;SHLL	$3, CX;Mv;AcK;Agk;Aan;At;Ay;Hl;Hk;Bi;JLS	du;Hj;Au;Anr;Bl;Tb;He;JNE	dt;Cq;Fj;Av;Ce;Aw;Ds;Hc;Pw;JMP	ap;ao:;Axy;Aan;At;Ay;Hl;Hk;Bi;JLS	ds;Hj;Au;Anr;Bl;MOVQ	Ty4(SB), BX;He;JNE	dr;Cq;AdN;Av;Ce;Aw;Eh;Mt;AdV;Ai;Jj;ap:;MOVL	312(SP), R8;MOVL	196(SP), R11;MOVL	R11, (SI)(R8*1);Ug;MOVL	(SI)(R11*1), R10;ApQ;AdL;Ads;Eb;AfU;AfT;MOVL	R12, R10;aq:;Ne;LEAL	-8(DI), R12;Awg;LEAL	-16(DI), CX;MOVQ	$0, (DX)(CX*1);ApG;MOVL	R9, 292(SP);LEAL	(R15)(R9*8), SI;Fw;LEAL	(R15)(R9*8), R11;LEAL	20(R11), R11;Jh;LEAL	(R15)(R9*8), AX;LEAL	12(AX), AX;Jp;ADDL	$-24, DI;MOVQ	$0, (DX)(DI*1);MOVQ	320(SP), R9;Add;MOVL	R9, (DX)(SI*1);AiU;MOVL	R15, (DX)(R13*1);MOVL	(R12)(DX*1), R9;MOVL	R9, (DX)(R11*1);MOVQ	(CX)(DX*1), R9;MOVQ	R9, (DX)(AX*1);MOVQ	(DI)(DX*1), R9;Asi;LEAL	(R15)(R10*8), R10;Ap8;Gj;Axr;MOVL	304(SP), R9;Awq;Ab;Uo;Az;Amh;ar:;LEAL	1(CX), R10;CMPL	R11, R10;JHI	a6;ArF;as:;Jx;Ja;Rg;Ads;Ne;JMP	au;at:;Ab;Amh;Ads;au:;Cz;Ct;JGE	av;MOVQ	DX, 368(SP);MOVL	R10, 188(SP);AtE;MOVL	R11, 152(SP);MOVL	R8, 192(SP);Ah;Bh;Bf;Bg;MOVQ	368(SP), DX;Ne;Dx;Amh;MOVL	188(SP), R10;MOVL	152(SP), R11;Afq;Ads;Cr;Ab;av:;Cs;JEQ	bc;Rh;AbE;Yl;JMP	ax;aw:;Ab;MOVL	308(SP), CX;Ai1;Ads;ax:;MOVL	R10, 72(SP);AtF;MOVL	R9, 180(SP);MOVL	R8, 184(SP);MOVL	R11, 68(SP);MOVL	R15, 176(SP);AuG;Cz;Ct;JGE	ay;Ah;Bh;Bf;Bg;Anu;Ne;MOVL	184(SP), R8;Ar7;Zo;AdG;Amy;Ads;MOVL	176(SP), R15;Cr;ay:;Awp;LEAL	(R15)(R15*2), CX;MOVL	CX, 292(SP);LEAL	(SI)(CX*8), AX;ApH;LEAL	4(R13), R13;Hh;Axa;LEAL	-48(DI), R15;MOVL	R15, 304(SP);Axp;ApH;LEAL	12(R13), R13;Hh;Axa;LEAL	-40(DI), R15;MOVL	R15, 300(SP);Axp;ApH;LEAL	20(R13), R13;Hh;AhQ;LEAL	-32(DI), SI;MOVL	SI, 296(SP);Aw1;Atf;AhQ;MOVL	R13, 88(SP);Db;JEQ	b2;Js;JMP	b0;az:;Aon;MOVL	300(SP), R15;b0:;Cz;Ct;JGE	b1;AmZ;MOVL	R10, 172(SP);Ab;Ah;Bh;Bf;Bg;Ash;Anu;Asj;Ne;MOVL	184(SP), R8;Ar7;MOVL	172(SP), R10;Ar3;Amy;MOVL	88(SP), R13;Cr;MOVL	68(SP), AX;b1:;Atz;MOVL	(DX)(R15*1), R15;AgR;JEQ	ba;Aay;JNE	az;Zo;AfR;MOVL	300(SP), R15;b2:;Eq;JEQ	bb;LEAL	-144(DI), SI;Aw1;ADDL	$-144, DI;Ab;Zm;MOVL	SI, 136(SP);AeS;Jt;Aeo;AiR;Ee;By;Oq;MOVL	$1804770, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;AmO;Af3;Hi;Ah0;Abx;AnW;Cs;JEQ	b7;LEAL	144(SI), R10;AnV;Hm;JNE	b5;LEAL	20(SI), R10;Qn;Ec;JEQ	b5;AjX;JCS	b3;ADDL	$44, R10;AnV;SHRL	$2, R10;AjV;JMP	b4;b3:;Avc;AjV;b4:;Ec;JNE	b6;b5:;Ne;LEAL	-160(DI), SI;Ai2;ADDL	$-160, DI;Zm;MOVL	SI, 100(SP);AeS;Jt;Aeo;AiR;Ty;By;Oq;MOVL	$1814003, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Bu;Abf;Jt;JMP	b8;b6:;Ty;By;MOVL	$1814137, BX;Ari;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Bu;JMP	b8;b7:;Ty;By;MOVL	$1814090, BX;MOVL	$9, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Bu;b8:;Zq;AcS;MOVL	(R9)(DX*1), R9;LEAL	12(R8), R10;Awz;LEAL	156(R8), R11;Aa8;LEAL	152(R8), R12;Aa9;ADDL	$160, R8;MOVL	(R8)(DX*1), R8;Ne;LEAL	-176(DI), R13;Hh;MOVL	R8, (DX)(R13*1);LEAL	-180(DI), R8;AwZ;LEAL	-184(DI), R8;AwU;LEAL	-188(DI), R8;AiU;LEAL	-192(DI), R8;Kd;Anb;ADDL	$-192, DI;AiA;MOVL	R8, 96(SP);AkG;Uy;Agw;AiQ;Pl;By;Oq;MOVL	$1814357, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;AmO;LEAL	144(SI), R8;Cw;MOVL	96(SP), R9;Uy;MOVWLZX	(DX)(R8*1), R9;Ef;JNE	b9;Amj;Aic;Ug;AiI;De;JMP	cd;b9:;MOVL	R8, 288(SP);As;JMP	bj;ba:;Zo;AfR;bb:;MOVL	176(SP), R13;INCL	R13;Apf;JHI	aw;Rm;JCC	at;JMP	bh;bc:;MOVL	R10, 208(SP);Ee;By;MOVL	$1814228, BX;MOVL	$2, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Pv;Abi;Lr;JNE	bd;Iq;JMP	be;bd:;Co;ADDQ	·_consts+120(SB), SI;Cj;LEAQ	-1(DX), DI;Ko;Gr;Es;JLS	bg;Gq;Cg;La;Hd;Ta;Ez;JNE	bf;Al;Av;Aj;Aw;Ds;MOVQ	168(CX), DX;be:;MOVL	120(SP), BX;MOVL	BX, 64(CX);Ajn;Ok;Anm;Jv;bf:;Ff;Du;Ag;Af;bg:;Ae;bh:;Ab;Acv;bi:;AtM;Dl;Qu;Uw;bj:;AiP;Cz;Ct;JGE	bk;AuG;Ah;Bh;Bf;Bg;Gn;Anu;AmO;Cr;Ab;bk:;SHLL	$4, CX;LEAL	(CX)(SI*1), R8;LEAL	16(R8), R8;LEAL	(CX)(SI*1), R9;LEAL	20(R9), R9;Fk;LEAL	(CX)(SI*1), R10;LEAL	28(R10), R10;Gj;MOVBLZX	(DX)(R10*1), R10;Atv;Dj;Nc;MOVL	R8, 164(SP);Ne;LEAL	-204(DI), R10;LEAL	-208(DI), R11;ADDL	$-208, DI;AkX;Add;And;MOVL	R8, (DX)(R10*1);MOVL	SI, (DX)(R11*1);Zm;MOVL	SI, 92(SP);AeS;Jt;Aeo;AiR;AnK;Oq;MOVL	$1804759, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Dm;Bu;Atb;Jt;MOVL	284(SP), R8;Aez;JCC	bl;Pl;By;MOVL	$1814214, BX;MOVL	$13, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Bu;bl:;AfQ;Cs;JEQ	c6;Gc;Aao;Cs;JNE	bm;LEAL	44(R9), R10;MOVWLZX	(DX)(R10*1), DX;SHRL	$2, DX;Ab7;Acw;bm:;Uz;SHRL	$3, DX;Ab7;bn:;MOVL	R8, 168(SP);Ga;JEQ	bo;Pl;By;MOVL	$1814187, BX;Aq4;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Bu;bo:;Pl;By;MOVL	$1814125, BX;MOVL	$7, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Cw;Abh;Cs;JNE	bs;AmN;LEAL	44(SI), R9;AxX;Mb;Md;JNE	br;Ki;LEAL	64(R9), R10;Qn;Akc;JEQ	bp;LEAL	20(R9), R10;Ys;LEAL	16(R9), R12;Aa9;CMPL	R12, R11;JEQ	bp;ApR;AwY;Am1;AvS;JMP	bq;bp:;Ee;By;Anf;Alz;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;AmN;Abh;Ki;bq:;LEAL	40(SI), R10;AnV;Je;br:;LEAL	40(SI), R9;AxX;JMP	bt;bs:;AmN;Af4;ANDL	$6, SI;CMPL	SI, $2;JEQ	by;Aaa;ANDL	$65280, SI;SHRL	$8, SI;Af4;AmN;bt:;Au7;AdO;Aoj;JNE	bu;AaW;JMP	bx;bu:;Md;JNE	bv;AaX;JMP	bx;bv:;Ib;LEAL	8(R9), R11;Aa8;Aqb;ADDL	(DX)(R12*1), R11;Hu;JCC	bw;LEAL	56(R9), R11;Aa8;LEAL	(R11)(R10*4), R10;Gj;Awz;JMP	bx;bw:;Jx;bx:;Ar2;LEAL	64(R11), R12;MOVL	R12, 280(SP);LEAL	20(R11), R13;AtH;LEAL	16(R11), R15;MOVL	R15, 272(SP);LEAL	64(R11), CX;MOVL	CX, 268(SP);LEAL	20(R11), DI;Atq;LEAL	16(R11), R9;MOVL	R9, 260(SP);LEAL	20(R11), SI;MOVL	SI, 256(SP);LEAL	16(R11), R8;MOVL	R8, 252(SP);JMP	df;by:;In;LEAL	64(SI), R10;Qn;Akc;JEQ	bz;LEAL	20(SI), R10;Ys;LEAL	16(SI), R12;Aa9;CMPL	R12, R11;JEQ	bz;ApR;AwY;Am1;AvS;Pi;bz:;Ee;By;St;Alz;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;In;Abh;AmM;c0:;AdO;ANDL	$65280, R10;Ave;Aaa;Ki;c1:;Au6;Aby;Aoi;JNE	c2;Ara;Mz;c2:;Hm;JNE	c3;Arb;Mz;c3:;Kz;LEAL	8(R10), R12;Aa9;Ag6;ADDL	(DX)(R13*1), R12;AeL;JCC	c4;LEAL	56(R10), R12;Aa9;LEAL	(R12)(R11*4), R11;Jh;Aa8;Mz;c4:;Ja;c5:;LEAL	64(R9), R12;MOVL	R12, 280(SP);LEAL	20(R9), R13;AtH;LEAL	16(R9), R15;MOVL	R15, 272(SP);LEAL	64(R9), CX;MOVL	CX, 268(SP);LEAL	20(R9), DI;Atq;LEAL	16(R9), R10;MOVL	R10, 260(SP);LEAL	20(R9), SI;MOVL	SI, 256(SP);LEAL	16(R9), R8;MOVL	R8, 252(SP);Tt;c6:;Pl;By;MOVL	$1803517, BX;MOVL	$9, CX;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Pv;c7:;Xw;By;MOVL	$1814435, BX;Aly;Bw;In;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Fm;Aic;MOVL	(DX)(R9*1), BX;MOVL	56(SP), R10;Ec;JEQ	cb;Ug;AhP;LEAL	1(R12), R13;MOVL	312(SP), R15;MOVL	(DX)(R15*1), CX;AgM;JCC	ca;LEAL	(CX)(CX*1), SI;CMPL	R13, SI;CMOVLCS	SI, R13;CMPL	R13, $8;AhH;CMOVLHI	R13, SI;MOVL	SI, 212(SP);ApI;SHLL	$3, CX;Lr;JNE	c8;Agk;Aan;At;Dr;Ea;Dz;Lu;JLS	co;Dy;Au;Auk;Agg;Tb;Pg;JNE	cn;Cq;Fj;Av;Ce;Aw;Ds;Hc;Oy;Acy;c8:;Axy;Aan;At;Dr;Ea;Dz;Lu;JLS	cm;Dy;Au;Auk;Agg;AuO;Apo;JNE	cl;Cq;Av;Ce;Aw;Eh;Mt;Aac;Ai;Jj;Vj;c9:;MOVL	312(SP), R9;MOVL	212(SP), R10;AwT;MOVL	308(SP), R10;MOVL	(SI)(R10*1), R13;LEAL	1(R13), R11;Aic;MOVL	56(SP), R10;MOVL	312(SP), R15;Eb;Wt;AtJ;AbA;Aaj;Dg;Ug;ca:;AkE;LEAL	(BX)(R12*8), CX;Fr;AtM;AiI;MOVL	R15, (DX)(CX*1);MOVL	R13, (DX)(R11*1);MOVL	BX, (DX)(R9*1);MOVL	296(SP), R13;Awo;LEAL	(BX)(R12*8), DI;LEAL	20(DI), DI;Jq;MOVL	CX, (DX)(DI*1);Zy;Aib;Aw9;LEAL	(BX)(R12*8), R13;LEAL	12(R13), R13;Hh;MOVQ	DI, (DX)(R13*1);MOVL	304(SP), R13;Aw9;LEAL	(BX)(R12*8), R12;AkS;Ji;MOVQ	DI, (DX)(R12*1);AhP;AkE;SHLL	$3, R12;ADDL	(DX)(R9*1), R12;ADDL	$-24, R12;JMP	cc;cb:;MOVL	292(SP), R11;LEAL	(BX)(R11*8), R12;MOVL	296(SP), CX;Amj;Ug;MOVL	304(SP), R13;AiI;cc:;Ji;Ah1;Aw0;Ts;MOVL	288(SP), R12;MOVWLZX	(DX)(R12*1), R13;Ao0;JHI	bi;cd:;AmH;ApQ;MOVL	60(SP), R13;CMPL	R13, R12;JCS	ce;AmJ;JMP	cg;ce:;MOVL	R12, 240(SP);LEAL	(R13)(R13*1), DI;CMPL	R12, DI;CMOVLCS	DI, R12;CMPL	R12, $8;Wg;CMOVLHI	R12, CX;MOVL	CX, 236(SP);Fj;An3;Bn;Dq;JNE	cf;Agk;Aan;At;Dr;Ea;Dz;Lu;JLS	ck;Dy;Au;Auk;Agg;Aeb;Apo;JNE	cj;Al;Av;Aj;Aw;Ds;Agc;MOVQ	168(CX), R8;Amj;Aic;AmH;Ug;MOVL	240(SP), R12;AiI;Kk;MOVL	236(SP), R13;Ab;JMP	cg;cf:;Axz;ADDQ	DX, R12;MOVLQSX	(R12), R12;Dr;Ea;Dz;CMPQ	R8, R12;JLS	ci;Dy;SHLQ	$4, R12;MOVQ	(R8)(R12*1), DX;MOVQ	8(R8)(R12*1), R8;MOVQ	Ty4(SB), R12;CMPQ	DX, R12;JNE	ch;AbI;AiN;Rc;No;Av;Ce;Aw;Eh;MOVQ	32(SI), DX;Aac;Amj;Aic;AmH;Ug;MOVL	240(SP), R12;AiI;Kk;MOVL	236(SP), R13;Ab;cg:;LEAL	(CX)(R10*4), BX;AdJ;MOVL	R15, (DX)(BX*1);Awn;Ne;Ly;Dl;Sr;Ir;Am6;AtJ;JMP	bb;ch:;Cp;Ajo;Ag;Af;ci:;Ae;cj:;Hs;Fc;Ag;Af;ck:;Ae;cl:;Hs;Fc;Ag;Af;cm:;Ae;cn:;Hs;Ag;Af;co:;Ae;cp:;Acq;Ab;Abm;Ki;MOVL	260(SP), R10;cq:;MOVL	R11, 244(SP);Cz;Ct;JGE	cr;MOVQ	DX, 360(SP);Ah;Bh;Bf;Bg;Sg;MOVQ	360(SP), DX;Or;Pr;Abm;MOVL	260(SP), R10;Afy;Si;Nh;Sh;Cr;cr:;AfV;MOVBLZX	(DX)(R9*1), AX;CMPL	AX, $33;JLE	cw;Aj1;JEQ	cs;CMPL	AX, $34;JNE	cx;cs:;MOVQ	R9, 336(SP);AlR;Aj1;JEQ	ct;MOVL	(DX)(DI*1), AX;Qn;Akd;JEQ	ct;LEAL	1(AX), R10;MOVL	R10, (DX)(DI*1);AiL;MOVB	$92, (DX)(R10*1);JMP	cu;ct:;Ee;Ab;By;Oq;ArC;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Abm;MOVQ	336(SP), R9;Afy;Si;Nh;Sh;cu:;AvZ;MOVBQSX	R9B, R10;Ahf;AlR;CMPL	AX, R10;JEQ	cv;MOVL	(DX)(SI*1), AX;Nc;Akp;JEQ	cv;LEAL	1(AX), R8;Ai2;MOVL	AX, R8;AvU;JMP	cp;cv:;Ee;Ab;By;Oq;Qu;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Afy;Si;Nh;Sh;JMP	cp;cw:;AiM;ADDL	$-9, AX;JEQ	d0;Xp;JEQ	cz;Ef;JEQ	d1;Af2;cx:;MOVL	(DX)(R12*1), R9;MOVBQSX	AL, R8;Il;CMPL	R9, R8;JEQ	cy;MOVL	(DX)(R13*1), R9;AlT;CMPL	SI, R9;JEQ	cy;LEAL	1(R9), SI;Aw6;Aaa;MOVB	AL, (DX)(SI*1);Or;JMP	cp;cy:;Ee;Ab;By;Oq;Ss;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Afy;Si;Nh;Sh;JMP	cp;cz:;Oj;Ab;Ie;Alt;Ah;An;AeA;Dc;Ds;AkB;Alt;Nn;In;Dg;Cd;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Cw;Sg;Or;Pr;Afy;Si;Nh;Sh;JMP	cp;d0:;Oj;Ab;Ie;Als;Ah;An;AeA;Dc;Ds;AkB;Als;Nn;In;Dg;Cd;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Cw;Sg;Or;Pr;Afy;Si;Nh;Sh;JMP	cp;d1:;In;LEAL	64(SI), R8;Nc;Rp;JEQ	d2;LEAL	20(SI), R8;Afi;LEAL	16(SI), R10;Qn;Ake;JNE	d3;d2:;Ee;Ab;By;St;Alz;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;AcB;d3:;ApT;AiU;Wv;MOVB	$39, (DX)(R8*1);Ab;d4:;In;LEAL	64(SI), R8;Nc;Ao9;JEQ	d5;LEAL	20(SI), R8;Afi;LEAL	16(SI), R10;Qn;Ake;JNE	d6;d5:;Ee;By;St;MOVL	$34, CX;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;MOVL	168(SP), SI;Er;In;JMP	d7;d6:;ApT;AiU;Wv;MOVB	$34, (DX)(R8*1);Abh;Cs;d7:;JEQ	d8;AfQ;SHLL	$26, R8;SARL	$31, R8;ANDL	$610, R8;JMP	db;d8:;AfQ;LEAL	45(R8), R9;AvZ;BTL	$1, R9;JCC	d9;MOVL	$610, R9;Ch;d9:;LEAL	32(R8), R9;Add;da:;LEAL	36(R8), R10;Qn;Ec;AaI;Wv;db:;As;JMP	dd;dc:;ADDL	$60, R8;Nc;Ss;Wv;dd:;ArY;ADDL	$-220, R9;MOVL	CX, (DX)(R9*1);MOVL	104(SP), DI;Zv;AtN;AiA;MOVL	R8, 84(SP);AkG;Uy;Agw;AiQ;Ee;By;St;MOVL	$1814014, CX;Ah;An;Ba;Cv;Vo;Ei;Ab;Pv;As8;Ai6;JMP	c7;de:;Ts;Ab;Abm;Ase;Ar2;df:;MOVL	R10, 248(SP);Cz;Ct;JGE	dg;MOVQ	DX, 352(SP);Ah;Bh;Bf;Bg;Sg;MOVQ	352(SP), DX;Or;Pr;Abm;Ase;Adr;Si;Nh;Sh;Cr;dg:;Aby;MOVBLZX	(DX)(R11*1), AX;CMPL	AX, $33;JLE	dl;Aj1;JEQ	dh;CMPL	AX, $34;Pj;dh:;MOVQ	R11, 336(SP);AlR;Aj1;JEQ	di;MOVL	(DX)(DI*1), AX;Add;CMPL	R9, AX;JEQ	di;LEAL	1(AX), R9;MOVL	R9, (DX)(DI*1);AiM;MOVB	$92, (DX)(R9*1);JMP	dj;di:;Ee;Ab;By;Oq;ArC;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Abm;Adr;MOVQ	336(SP), R11;Si;Nh;Sh;dj:;MOVBLZX	(DX)(R11*1), R9;MOVBQSX	R9B, R11;Ua;AlR;AgL;JEQ	dk;MOVL	(DX)(SI*1), AX;Nc;Akp;JEQ	dk;LEAL	1(AX), R8;Ai2;MOVL	AX, R8;AvU;Tu;dk:;Ee;Ab;By;Oq;Kx;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Adr;Si;Nh;Sh;Tu;dl:;AfR;ADDL	$-9, AX;JEQ	dp;Xp;JEQ	do;Db;JEQ	dq;Js;dm:;MOVL	(DX)(R12*1), R11;MOVBQSX	AL, R8;Il;Akg;Fy;MOVL	(DX)(R13*1), R11;AlT;CMPL	SI, R11;Fy;LEAL	1(R11), SI;Aw6;AtD;MOVB	AL, (DX)(SI*1);Or;Tu;dn:;Ee;Ab;By;Oq;Ss;Ah;An;Ba;Vq;Dc;Ab;Dm;Cw;Sg;Or;Pr;Adr;Si;Nh;Sh;Tu;do:;Oj;Ab;Ie;Alt;Ah;An;AeA;Dc;Ds;AkB;Alt;Nn;In;Dg;Cd;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Cw;Sg;Or;Pr;Adr;Si;Nh;Sh;Tu;dp:;Oj;Ab;Ie;Als;Ah;An;AeA;Dc;Ds;AkB;Als;Nn;In;Dg;Cd;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;Dm;Cw;Sg;Or;Pr;Adr;Si;Nh;Sh;Tu;dq:;Ab;AcB;dr:;Fd;Ag;Af;ds:;Ae;dt:;Fd;Ag;Af;du:;Ae;dv:;Gd;Dl;Ag;Af;dw:;Ae;dx:;Gd;Du;Ag;Af;dy:;Ae;Rf

TEXT ·Fn264(SB), $856-20
Pd;Pc;Ow;Ox;Af5;Qx;Xk;Of;Pb;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Xe;Ab;a0:;AdW;Zm;MOVL	SI, 180(SP);LEAL	-272(SI), R12;MOVL	R12, 304(SP);MOVL	R12, 64(AX);LEAL	1156(BX), R13;MOVL	(R13)(R11*1), R15;Am5;Sd;SHLL	$5, CX;LEAL	(CX)(DX*1), R9;Fk;AlZ;LEAL	8(R9), R12;LEAL	4(R9), R8;Aop;LEAL	156(R9), AX;Adi;MOVL	AX, 548(SP);LEAL	(CX)(DX*1), SI;Aqj;Fw;MOVL	(R11)(SI*1), BX;Adj;MOVL	(R8)(R11*1), R8;MOVL	(R15)(R11*1), R15;CMPL	BX, AX;JLS	a1;MOVL	AX, (R11)(SI*1);Wt;a1:;LEAL	(CX)(DX*1), SI;LEAL	4(SI), SI;Fw;LEAL	152(R9), AX;Apt;AkQ;Ip;Sd;Adk;Adi;CMPL	DX, $1;JEQ	a2;Uz;MOVWLZX	(R11)(DX*1), DX;Ga;JNE	a3;LEAL	20(R9), DX;Sd;Ga;JNE	a3;a2:;ADDL	$500, AX;a3:;MOVL	R13, 620(SP);MOVL	CX, 616(SP);MOVL	AX, 500(SP);MOVL	BX, 376(SP);Er;JNE	a4;Aa;Qe;a4:;MOVL	DI, DX;MOVBLZX	(R11)(DX*1), R9;Rm;JCS	a5;ArL;Agz;MOVWLZX	(R11)(R9*1), R9;Apj;JNE	a5;Aa;Qe;a5:;LEAL	4(SI), R9;AwF;Lr;JNE	a6;AfE;Aa;Qe;a6:;MOVL	R12, 216(SP);MOVL	R8, 380(SP);MOVL	R15, 508(SP);MOVL	SI, 504(SP);MOVQ	DX, 712(SP);At1;Cl;LEAL	1160(BX), DI;MOVL	DI, 372(SP);Ld;Cx;JMP	a8;a7:;Cl;Uu;Wq;a8:;MOVQ	R11, 720(SP);MOVL	DI, 368(SP);Tr;Xk;JGE	a9;Cp;Pb;Ah;Bh;Bf;Bg;Cx;Adv;Zd;Uj;Io;MOVQ	720(SP), R11;Abk;Hg;Ul;Xe;Sm;a9:;Mp;LEAL	(DI)(DI*4), BX;An3;ADDL	(R11)(CX*1), BX;LEAL	16(BX), CX;Ax2;Dh;JEQ	al;Atm;AiN;Om;CMPL	CX, R8;JEQ	al;ApU;ADDL	$4, BX;Adk;MOVL	SI, 332(SP);AhT;Mv;JEQ	ae;MOVL	CX, 336(SP);MOVL	BX, 212(SP);ArM;ArM;AmB;JMP	ab;aa:;ADDL	$32, R13;Cx;MOVL	212(SP), BX;ab:;Tr;Xk;JGE	ac;MOVL	R13, 364(SP);MOVL	R15, 328(SP);Cp;Pb;Ah;Bh;Bf;Bg;MOVL	336(SP), CX;MOVL	332(SP), SI;Zd;Uj;Io;MOVQ	720(SP), R11;AmB;MOVL	364(SP), R13;MOVL	328(SP), R15;Xe;Sm;ac:;Am2;Sd;Ia;AuX;CMPL	BX, R12;JNE	ad;Td;Sd;CMPL	DX, R8;JEQ	ak;ad:;Vv;JNE	aa;Cx;MOVL	212(SP), BX;Abk;Hg;ae:;ADDL	R8, AX;SUBL	CX, AX;IMUL3L	$100, SI, CX;ADDL	CX, AX;SUBL	BX, R12;IMUL3L	$30, R12, R12;MOVL	64(DX), BX;LEAL	-16(BX), SI;MOVL	SI, 64(DX);Ou;LEAL	1204(R15), CX;Om;ADDL	AX, R12;MOVL	R12, 496(SP);Dh;JEQ	ai;BTL	$0, CX;JCS	ag;LEAL	45(CX), AX;MOVBLZX	(R11)(AX*1), AX;BTL	$1, AX;JCC	af;Arv;Act;af:;LEAL	32(CX), AX;Adi;Kk;Act;ag:;SHLL	$26, CX;SARL	$31, CX;ANDL	$610, CX;ah:;CMPL	CX, R12;JLS	ep;ai:;MOVL	(R11)(R13*1), AX;Kk;Om;MOVL	616(SP), R12;LEAL	(CX)(R12*1), R8;Dj;AlY;Bk;LEAL	156(R8), DI;ArK;LEAL	(CX)(R12*1), CX;LEAL	8(CX), CX;Fr;MOVL	(R11)(CX*1), R12;AlZ;CMPL	R12, DI;JLS	aj;MOVL	DI, (R11)(CX*1);aj:;LEAL	4(AX), R12;Adj;Lc;JEQ	em;MOVL	BX, 208(SP);MOVL	SI, 108(SP);MOVL	R9, 204(SP);MOVL	R12, 360(SP);LEAL	160(R8), AX;Adi;MOVL	AX, 200(SP);LEAL	-4(BX), CX;MOVL	CX, 604(SP);Ani;MOVQ	DI, 704(SP);LEAL	-12(BX), R8;MOVL	R8, 600(SP);LEAL	-8(BX), AX;MOVL	AX, 596(SP);Rh;Gt;Ky;Gg;ak:;Cx;Adv;Abk;Hg;Ul;al:;LEAL	1(DI), CX;AwF;CMPL	BX, CX;JHI	a7;am:;Wq;AfE;Dv;Aa;an:;MOVL	(R11)(R13*1), R9;Aqb;Adj;CMPL	R12, R15;JLS	ax;MOVL	DX, 100(SP);Fl;LEAL	96(R12), SI;MOVL	SI, 612(SP);LEAL	1292(R12), R8;MOVL	R8, 604(SP);MOVL	180(SP), R13;LEAL	-176(R13), BX;MOVL	BX, 600(SP);ADDL	$-176, R13;MOVL	R13, 300(SP);LEAL	132(R12), CX;Atm;LEAL	1292(R12), AX;MOVL	AX, 596(SP);LEAL	1184(R12), AX;MOVL	AX, 592(SP);JMP	ap;ao:;MOVL	592(SP), AX;ap:;MOVL	R15, 96(SP);Tr;Xk;JGE	aq;MOVQ	R11, 840(SP);MOVL	R9, 392(SP);Ab;Pb;Ah;Bh;Bf;Bg;AmA;On;AsP;Aiy;Dv;AsQ;MOVL	392(SP), R9;MOVQ	840(SP), R11;Fl;Aib;MOVL	96(SP), R15;Xe;aq:;Af2;Adi;SHLL	$5, R15;LEAL	(R15)(AX*1), AX;LEAL	28(AX), AX;Jp;Adi;Cc;JNE	ar;MOVL	96(SP), AX;JMP	aw;ar:;MOVL	R15, 588(SP);MOVL	(R11)(SI*1), AX;Cc;JNE	as;MOVL	(R11)(R8*1), AX;Cc;JEQ	at;as:;MOVL	96(SP), DX;MOVL	DX, (R11)(BX*1);Ab;AsV;AiT;LEAL	-16(DX), R8;Jt;ADDL	$-4, DX;MOVL	R13, (R11)(DX*1);Qk;By;Fj;We;MOVL	$1775464, DI;Am4;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;Al9;Jt;Xw;By;Cl;Ah;An;AgI;Ab;AdW;Qx;AsS;ArL;MOVL	588(SP), R15;at:;MOVL	R9, 124(SP);Uz;MOVQ	DX, 712(SP);Sd;LEAL	52(R9), SI;MOVL	(R11)(SI*1), DI;LEAQ	-1(R10), SI;Ab;Ge;LEAL	(DX)(R15*1), BX;LEAL	36(R9), CX;Ah;An;Ba;Cv;AoC;Ab;Dm;Em;Rk;AdI;Gv;NOTL	R8;ADDL	(DX)(SI*1), R8;AjE;Cw;Cs;JEQ	au;MOVQ	DX, 832(SP);MOVQ	BX, 648(SP);At5;MOVQ	712(SP), SI;Ade;AsL;LEAL	(DX)(SI*1), BX;LEAL	(SI)(DX*1), CX;Ap3;Li;Ah;An;Ba;Cv;Mc;Ab;MOVQ	832(SP), DX;Aje;Ait;AdI;au:;App;Aiv;AlU;LEAL	-1(DI), R11;MOVL	620(SP), R12;Adc;Ec;JNE	av;AmA;Aiy;Dv;AsQ;Fl;Am3;Js;Rb;Ma;On;AsP;Aib;JMP	aw;av:;MOVL	R11, 296(SP);AfH;AlV;Ee;By;Mo;AiV;Ah;An;Ba;Cv;CALL ·Fn262(SB);Ei;Ab;Dm;MOVL	596(SP), SI;Ade;MOVL	DX, 144(SP);Gf;Alw;Ah;An;AeA;Dc;Cx;DECQ	168(DX);Alw;Cd;Nn;MOVL	144(SP), SI;Cp;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;AdW;Qx;AsS;ArL;AmA;On;AsP;Aiy;Dv;AsQ;Fl;Aib;Qo;aw:;LEAL	1(AX), R15;LEAL	4(R9), AX;Adi;CMPL	AX, R15;JHI	ao;Wq;AfE;Hg;AfS;Sm;ax:;AmV;MOVBLZX	(R11)(R15*1), SI;ANDL	$1, SI;Er;JNE	ay;ArN;Agy;AnX;JMP	az;ay:;ApP;MOVBLZX	(R11)(R8*1), R8;az:;MOVQ	R15, 712(SP);Cs;JEQ	ba;Ga;JEQ	b1;CMPL	R12, $7;JCC	b0;ArN;Er;JNE	b2;LEAL	44(R8), R12;Av6;BTL	$7, R12;JCC	b2;Uz;Sd;Apt;AkQ;Ip;Ard;Axe;Ha;LEAL	-184(CX), SI;AnI;Qk;Ab;By;Cl;Aok;ADDL	$-184, CX;Ah;An;Ba;Xn;Cx;AdU;JMP	bd;b0:;Uz;Sd;Apt;AkQ;Ip;Ard;Axe;Ha;LEAL	-256(CX), SI;AnI;Qk;Ab;By;Cl;Aok;ADDL	$-256, CX;Ah;An;Ba;Xn;Cx;AdU;JMP	bd;b1:;ArN;b2:;Aez;JCS	b3;LEAL	16(R8), R9;LEAL	4(R8), R12;Adj;LEAL	20(R8), DX;LEAL	8(R8), SI;Adk;ADDL	(R11)(DX*1), SI;ADDL	(R11)(R9*1), R12;JMP	b4;b3:;LEAL	5(DI), R9;MOVBLZX	(R11)(R9*1), SI;LEAL	6(DI), R9;MOVBLZX	(R11)(R9*1), R9;LEAL	7(DI), DX;MOVBLZX	(R11)(DX*1), DX;ANDL	$15, SI;LEAL	(R9)(DX*1), R12;b4:;MOVL	R8, 256(SP);LEAL	(AX)(R12*1), R9;IMUL3L	$30, SI, R12;Ab;AsV;LEAL	-16(DX), SI;Ai6;Ou;LEAL	1204(R15), BX;AhT;LEAL	(R9)(R12*1), DI;LEAL	100(DI), DI;MOVL	DI, 388(SP);ADDL	R12, R9;MOVL	R9, 608(SP);Lr;JEQ	b8;Aey;JCS	b6;LEAL	45(BX), R12;Av6;BTL	$1, R12;JCC	b5;MOVL	$610, BX;JMP	b7;b5:;LEAL	32(BX), R12;Adj;AdM;JMP	b7;b6:;SHLL	$26, BX;SARL	$31, BX;ANDL	$610, BX;b7:;CMPL	BX, DI;JLS	br;b8:;MOVL	(R11)(R13*1), R12;AdM;AhT;LEAL	(BX)(CX*1), R9;Fk;AlZ;LEAL	4(R9), DI;LEAL	156(R9), R13;ArM;LEAL	(BX)(CX*1), BX;LEAL	8(BX), BX;AdJ;MOVL	(R11)(BX*1), CX;ArK;AgM;JLS	b9;MOVL	R13, (R11)(BX*1);b9:;ADDL	$4, R12;Adj;Lc;JEQ	bo;MOVL	DX, 160(SP);MOVL	SI, 92(SP);MOVL	DI, 156(SP);MOVL	R12, 232(SP);ADDL	$160, R9;AlZ;AtZ;LEAL	-4(DX), R13;MOVL	R13, 612(SP);Mp;MOVQ	CX, 704(SP);LEAL	-12(DX), BX;Ati;LEAL	-8(DX), R9;MOVL	R9, 600(SP);Ir;Tc;Ov;AfK;JMP	bf;ba:;Cl;LEAL	96(BX), DX;Sd;Ga;JNE	bb;LEAL	1292(BX), DX;Sd;Ga;JEQ	bc;bb:;MOVQ	·_consts+128(SB), CX;Om;LEAL	140(BX), DX;MOVL	CX, (R11)(DX*1);MOVQ	·_consts+136(SB), CX;MOVQ	(R11)(CX*1), CX;LEAL	132(BX), DX;MOVQ	CX, (R11)(DX*1);LEAQ	-1(R10), CX;Ab;Ie;Ah;An;AgI;Ab;AdW;Qx;Cl;bc:;Afu;LEAL	-32(DI), DX;Awh;LEAL	-40(DI), DX;MOVQ	$0, (R11)(DX*1);LEAL	1184(BX), DX;AwD;Qk;Ab;By;LEAL	-8(DI), BX;ADDL	$-40, DI;MOVL	$65535, CX;Le;Ah;An;Ba;Cv;Ek;Qw;AgK;Ab;Dm;Hi;Afu;LEAL	-8(DI), R10;Ys;ADDL	$44, R11;AxW;ANDL	$65531, R12;AxV;AmC;AlS;Ano;LEAL	-264(DI), R11;Ad4;Ty;By;ADDL	$-264, DI;Cn;Le;Nb;Ah;An;Ba;Cv;Ek;Qw;AgJ;Ab;Dm;Hi;MOVQ	712(SP), R10;Ano;MOVL	304(SP), DI;AmT;Ad4;Ty;By;Cl;Cn;Ah;An;Ba;Cv;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn263(SB);Cx;AdU;bd:;MOVL	180(SP), AX;MOVL	AX, 64(DX);AnP;Jv;be:;ADDL	$32, R9;bf:;MOVL	R13, 528(SP);MOVL	R9, 324(SP);Tr;Xk;JGE	bg;MOVQ	R11, 824(SP);Pb;Ah;Bh;Bf;Bg;Ajf;Ado;Wp;AiJ;Afs;Ov;Aid;MOVQ	824(SP), R11;Ah5;AfG;AfK;Xe;Ab;bg:;Apf;JEQ	bn;MOVL	(R11)(R15*1), BX;AhT;LEAL	(BX)(R9*1), CX;LEAL	28(CX), CX;Fr;Om;ADDL	R9, BX;Dh;JEQ	bh;Ajf;Wp;Acw;bh:;AiN;Om;Jy;Om;CMPL	CX, DI;JCC	bi;Ajf;Wp;Acw;bi:;Qk;By;St;At7;AfZ;Ah;An;Ba;Cv;CALL Fn267(SB);Ab;Dm;Aiy;Av0;Cw;Cs;JEQ	bj;Ajf;AiJ;Afs;Ov;Aid;Ah5;AfG;AfK;Ma;Rb;Ado;Wp;Acw;bj:;MOVQ	704(SP), R8;Afi;MOVL	388(SP), R10;AgX;JLS	bk;AnO;AiJ;Afs;Ov;Aid;Ah5;AfG;AfK;Ma;Rb;Ado;Wp;Acw;bk:;JCS	bl;MOVL	600(SP), R9;Awq;MOVL	152(SP), R12;AeL;JGT	bm;AnO;AiJ;Afs;Ov;Aid;Ah5;AfG;AfK;Ma;Rb;Ado;Wp;Acw;bl:;MOVL	604(SP), R11;AhP;INCL	R12;MOVL	608(SP), R13;SUBL	R9, R13;LEAL	100(R13), R9;IMULL	R12, R9;CMPL	R9, $1800;JHI	bq;bm:;AsT;Ade;AcT;Ge;Ia;MOVL	528(SP), CX;Ky;Ah;An;Ba;Cv;CALL Fn336(SB);Ei;Cx;El;Ex;Cc;JNE	bp;Cp;Ajf;Ado;Afs;Ov;Aid;Ah5;AfG;AfK;Ma;Ajq;Wp;AiJ;bn:;INCL	R13;AeN;JNE	be;Asc;Ou;bo:;Wq;Hg;Nw;JMP	bs;bp:;Cp;Wq;Ado;Asc;Hg;Ou;Ma;Ajq;JMP	br;bq:;Wq;Asc;Hg;Ou;Ma;Rb;Ado;br:;Qm;bs:;MOVL	DX, 64(AX);Lr;JNE	bx;LEAL	1184(R15), R9;Qv;SHRL	$8, R8;MOVL	(R11)(R9*1), DX;Ab9;JCS	bt;LEAL	40(R12), BX;AuX;JMP	bu;bt:;MOVBLZX	R8B, BX;bu:;At1;An1;CMPL	BX, $65534;JCC	bw;LEAL	24(DX), SI;Adk;To;JHI	bv;LEAL	44(DX), DI;LEAL	48(DX), CX;Om;Acp;AbY;LEAL	(CX)(SI*4), CX;Fr;Om;ADDL	CX, CX;Avn;Sp;Ax3;Er;JEQ	e2;MOVL	SI, 608(SP);MOVL	R8, 580(SP);MOVL	DX, 76(SP);MOVL	BX, 320(SP);MOVQ	R11, 816(SP);ADDL	$2, CX;AfZ;Tc;JMP	e4;bv:;LEAL	40(DX), SI;LEAL	4(DX), DI;ArK;ADDL	DI, DI;ADDL	(R11)(SI*1), DI;LEAL	(DI)(BX*2), BX;AdJ;AuX;JMP	e1;bw:;Pq;LEAL	-32(BX), DX;MOVB	$0, (R11)(DX*1);LEAL	-36(BX), DX;Awh;Aa;JMP	by;bx:;MOVL	(R11)(R13*1), DX;Sd;LEAL	(DX)(CX*1), DX;AkQ;Ip;Ard;MOVQ	712(SP), DX;MOVQ	(R11)(DX*1), DX;Ha;LEAL	-248(CX), SI;AnI;Qk;By;LEAL	1160(R15), BX;ADDL	$-248, CX;Ah;An;Ba;Xn;Cx;AdU;JMP	bd;by:;LEAL	-40(BX), SI;MOVL	SI, 524(SP);Ani;MOVQ	DI, 704(SP);MOVL	DX, (R11)(DI*1);LEAL	-36(BX), DX;MOVL	DX, 604(SP);MOVL	(R11)(DX*1), CX;Dh;JEQ	c6;LEAL	-40(BX), DX;MOVL	(R11)(DX*1), R13;LEAL	(R13)(CX*8), SI;LEAL	-8(SI), SI;Fw;Av7;Er;JEQ	bz;Aix;Amu;Hg;JMP	c6;bz:;LEAL	(R13)(CX*8), R13;LEAL	-4(R13), R13;Hh;MOVBLZX	(R11)(R13*1), R13;AgQ;JEQ	c0;Aix;Amu;Hg;JMP	c6;c0:;Ajg;MOVQ	(R11)(R8*1), R12;LEAL	-192(BX), R13;MOVQ	R12, (R11)(R13*1);LEAL	-192(BX), R12;MOVL	64(AX), CX;LEAL	-16(CX), R13;MOVL	R13, 64(AX);Ji;MOVBLZX	(R11)(R12*1), SI;BTL	$0, SI;JCS	c2;MOVL	(R11)(R12*1), SI;Adk;To;JNE	c1;Axd;Axo;Fg;c1:;MOVL	DX, 600(SP);MOVL	CX, 132(SP);MOVL	R13, 72(SP);MOVQ	R12, 696(SP);MOVQ	(R11)(R12*1), DX;LEAL	-8(CX), SI;AnI;Qk;By;ADDL	$-8, CX;MOVL	524(SP), BX;Ah;An;Ba;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn340(SB);Ab;Dm;Bu;Auz;MOVQ	(DX)(DI*1), DI;AmJ;Zu;MOVQ	DI, (DX)(R8*1);Pl;By;Cl;Aok;Ah;An;Ba;Xn;Ab;AdW;Qx;MOVL	132(SP), CX;MOVL	600(SP), DX;Pq;MOVQ	704(SP), DI;Ajg;Io;Ou;Fg;c2:;Axd;Axo;c3:;MOVL	CX, 64(AX);MOVBLZX	(R11)(DX*1), R12;Ab9;JCS	c4;MOVL	(R11)(DX*1), R12;ADDL	$44, R12;MOVWLZX	(R11)(R12*1), R13;ORL	$4, R13;MOVW	R13, (R11)(R12*1);Mz;c4:;ORL	$8, R12;MOVB	R12B, (R11)(DX*1);c5:;MOVQ	(R11)(DX*1), R12;MOVQ	R12, (R11)(R8*1);MOVQ	R12, R13;SHRQ	$8, R12;Aix;Amu;MOVQ	R12, R8;MOVQ	R13, R12;Hg;c6:;LEAL	96(R15), CX;Om;Dh;JNE	c7;LEAL	1292(R15), CX;Om;Dh;JEQ	ce;c7:;Ab9;JCS	c8;LEAL	40(R12), R8;AnX;Acy;c8:;Il;c9:;An2;Qv;AjJ;AcL;Alu;JMP	cd;ca:;Ih;JNE	cb;Alv;JMP	cd;cb:;MOVL	(R11)(R9*1), R8;AkW;Om;LEAL	4(R8), DI;Avn;CMPL	R12, CX;JCC	cc;ADDL	$56, R8;AlY;LEAL	(R8)(R12*4), R8;Dj;AlY;JMP	cd;cc:;Hy;cd:;LEAL	-208(BX), DX;MOVL	R8, (R11)(DX*1);LEAL	-208(BX), SI;AsV;MOVL	DX, 128(SP);LEAL	-16(DX), R8;Jt;ADDL	$-4, DX;MOVL	SI, (R11)(DX*1);Qk;By;LEAL	132(R15), BX;We;MOVL	$1783503, DI;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;AhZ;Jt;Xw;By;Cl;Ah;An;AgI;Ab;AdW;Qx;Aix;Pq;Amu;MOVQ	704(SP), DI;Io;Hg;Ou;ce:;ADDQ	·_consts+112(SB), R11;MOVLQSX	(R11), R8;Tr;Ju;Kn;Ag0;JLS	e0;Km;Kq;MOVQ	(R10)(R8*1), R11;MOVQ	8(R10)(R8*1), R8;MOVQ	Ty3(SB), R10;CMPQ	R11, R10;JNE	dz;Ajc;Afc;Rc;Av;Aj;Aw;Ds;Hc;Oy;Ajg;MOVQ	(SI)(R8*1), R8;MOVQ	R8, 632(SP);AiM;MOVQ	R8, (SI)(R9*1);Pq;LEAL	-20(BX), R8;MOVL	AX, (SI)(R8*1);LEAL	-16(BX), R8;MOVQ	$4294967297, R9;MOVQ	R9, (SI)(R8*1);MOVL	612(SP), R8;Yx;LEAQ	-1(DI), SI;Agj;LEAL	-56(BX), SI;LEAL	-20(BX), DI;Dg;St;Arw;Le;Ah;An;Ba;Cv;Ek;Qw;AgK;Ab;Bx;Bu;MOVL	376(SP), DI;MOVL	548(SP), R8;CMPL	DI, R8;JEQ	cg;AsS;MOVL	(CX)(DX*1), DX;MOVL	180(SP), R8;LEAL	-72(R8), R10;MOVL	R10, 600(SP);MOVL	$1, (CX)(R10*1);LEAQ	-1(SI), R10;Ju;ADDL	$-72, R8;MOVL	R8, 608(SP);MOVL	524(SP), BX;Mm;Ky;MOVL	$89, SI;Yl;Ah;An;Ba;Cv;Ek;Qw;At9;AoD;Ab;Dm;Za;LEAL	-40(R10), R11;MOVL	R11, 596(SP);AfJ;Adc;Cw;Awn;MOVL	R15, 220(SP);AgQ;JLS	cf;LEAL	-1(R13), R9;LEAL	16(R15), R13;JMP	dl;cf:;LEAL	12(R15), R9;Add;Hg;Awo;Yb;cg:;Afu;LEAL	-56(DI), DX;MOVQ	(CX)(DX*1), DX;LEAL	-96(DI), R9;MOVQ	DX, (CX)(R9*1);Wr;MOVL	(CX)(R9*1), BX;LEAL	-224(DI), R9;MOVQ	DX, (CX)(R9*1);Pl;By;ADDL	$-224, DI;Cn;Le;Af3;Ah;An;Ba;Cv;Ek;Qw;AgJ;Ab;Dm;Cw;MOVQ	632(SP), R9;Rm;JCC	ct;ch:;MOVL	620(SP), CX;MOVL	(DX)(CX*1), SI;Rk;Adf;Er;JEQ	ci;AbR;MOVL	180(SP), SI;LEAL	-32(SI), DI;MOVL	DI, 612(SP);LEAL	-27(SI), R8;MOVL	R8, 600(SP);LEAL	-28(SI), R9;At0;LEAL	-25(SI), R10;MOVL	R10, 592(SP);Ja;MOVQ	704(SP), R12;JMP	cl;ci:;Cd;cj:;Sv;ADDL	$1350, DI;MOVB	CL, (DX)(DI*1);Nt;Ak;JMP	bd;ck:;Ab;Kx;Aje;Anj;MOVL	180(SP), SI;cl:;Cz;Ct;JGE	cm;MOVL	R11, 340(SP);Ah;Bh;Bf;Bg;MOVL	620(SP), CX;Aaf;MOVL	612(SP), DI;Abq;Aiv;Aiu;MOVL	340(SP), R11;MOVQ	704(SP), R12;Cr;cm:;MOVQ	BX, 648(SP);MOVL	(DX)(CX*1), R13;AiY;SHLL	$5, R11;ADDL	(DX)(R13*1), R11;AbA;AhQ;LEAL	152(R13), SI;LEAL	28(R11), AX;MOVL	(DX)(AX*1), AX;Adf;Xp;JEQ	cn;Mo;MOVWLZX	(DX)(BX*1), BX;Lr;JNE	co;LEAL	20(R13), BX;MOVL	(DX)(BX*1), BX;Lr;JNE	co;Aje;cn:;ADDL	$500, SI;co:;LEAL	156(R13), BX;AjL;LEAL	100(SI), CX;Xp;CMOVLEQ	CX, SI;MOVL	SI, (DX)(R12*1);MOVL	(DX)(BX*1), CX;AlS;CMPL	BX, CX;JLS	cp;MOVL	CX, (DX)(R11*1);Fj;cp:;SUBL	BX, CX;Wp;MOVL	CX, (DX)(BX*1);LEAL	160(R13), CX;MOVL	(DX)(CX*1), CX;MOVL	CX, (DX)(DI*1);Xp;AcM;Cd;JMP	cr;cq:;Zy;MOVWLZX	(DX)(CX*1), CX;Dh;AjC;Tz;cr:;MOVW	$0, (DX)(R8*1);MOVB	CL, (DX)(R9*1);MOVB	$0, (DX)(R10*1);MOVBLZX	(DX)(R9*1), CX;Dh;JEQ	cs;LEAL	1(R15), SI;AmC;Awm;Aoo;AhQ;CMPL	R13, SI;JHI	ck;Ab;Aje;JMP	cj;cs:;Ab;Aje;JMP	cj;ct:;MOVQ	712(SP), SI;AhR;ADDL	$44, DI;MOVBLZX	(DX)(DI*1), DI;BTL	$6, DI;JCC	ch;Af6;Ha;LEAL	-232(CX), DI;LEAL	-232(CX), R8;Dj;Wr;AlU;AuK;MOVBLZX	(DX)(R8*1), SI;LEAL	-104(CX), DI;BTL	$0, SI;JCS	cu;MOVL	(DX)(R8*1), SI;LEAL	44(SI), R11;Ak0;BTL	$6, R11;JCS	cv;cu:;AiS;MOVQ	$0, (DX)(SI*1);JMP	d6;cv:;LEAL	36(SI), R11;Aa8;Db;JEQ	d5;MOVL	R10, 196(SP);Atp;MOVQ	R8, 712(SP);MOVQ	DX, 808(SP);LEAL	-228(CX), R12;MOVL	R12, 612(SP);Adc;JMP	cx;cw:;Wr;cx:;AdP;Uv;MOVL	R13, 188(SP);Cz;Ct;JGE	cy;Ah;Bh;Bf;Bg;Ha;MOVQ	808(SP), DX;Lh;Fv;Ajg;Wr;MOVL	196(SP), R10;Ni;MOVL	612(SP), R12;MOVL	188(SP), R13;Cr;Ab;cy:;ApN;JMP	d0;cz:;ADDL	$-8, R15;Wr;d0:;Cz;Ct;JGE	d1;MOVL	R15, 384(SP);MOVL	R11, 184(SP);Ah;Bh;Bf;Bg;Ha;MOVQ	808(SP), DX;Lh;Fv;Ajg;MOVL	196(SP), R10;MOVL	184(SP), R11;MOVL	612(SP), R12;MOVL	188(SP), R13;Amo;Cr;Ab;d1:;Am7;Add;Rm;JCS	d2;LEAL	44(R9), CX;MOVBLZX	(DX)(CX*1), CX;BTL	$6, CX;JCS	d3;Ha;d2:;Aay;JNE	cz;Ni;AcB;d3:;LEAL	4(R15), SI;Fw;LEAL	36(R9), R15;Awr;Anb;MOVL	(DX)(R15*1), R11;Ha;Aaa;d4:;Db;JNE	cw;Aw0;Wr;d5:;MOVQ	(DX)(R8*1), SI;Jq;AuK;d6:;AmX;LEAL	-100(CX), DI;LEAL	-104(CX), R8;Nc;Adf;ArD;Cs;JEQ	d7;Aez;JCS	d7;Iy;INCL	(DX)(R11*1);d7:;MOVL	616(SP), R11;LEAL	(R11)(SI*1), R12;LEAL	12(R12), R12;Ji;Adc;Eq;JEQ	d8;MOVL	SI, 120(SP);MOVL	DI, 116(SP);MOVL	R8, 512(SP);MOVQ	R12, 712(SP);LEAL	52(R10), DI;ArD;LEAL	(R11)(SI*1), SI;LEAL	12(SI), SI;Fw;Af6;LEAL	-240(CX), R8;AuL;Ee;By;ADDL	$-240, CX;No;Ah;An;Ba;Xn;Ab;Dm;Cw;Ha;MOVL	120(SP), SI;MOVL	116(SP), DI;MOVL	512(SP), R8;Wr;MOVL	616(SP), R11;MOVQ	712(SP), R12;d8:;LEAL	(SI)(R11*1), SI;LEAL	16(SI), SI;Fw;AiR;MOVL	R8, (DX)(R12*1);JMP	ch;d9:;MOVL	l1+12(FP), R12;AoX;JEQ	dc;MOVL	R9, 516(SP);Zu;MOVQ	R8, 696(SP);MOVL	(DX)(R8*1), DI;MOVL	DI, 252(SP);An7;MOVL	R9, 248(SP);MOVL	616(SP), SI;LEAL	(DI)(SI*1), R12;AkS;Ji;Adc;LEAL	(R9)(DI*1), R8;Am9;LEAL	(DI)(SI*1), R11;Eq;JEQ	da;LEAL	(R9)(DI*1), R10;Ap8;Gj;MOVL	(DX)(R10*1), R15;Mv;JNE	da;MOVL	R13, (DX)(R10*1);Awg;da:;MOVL	R11, 88(SP);MOVL	CX, 140(SP);LEAL	52(CX), SI;AhR;Ee;By;Aom;Sq;Ah;An;Ba;Cv;AoC;Ab;Dm;Ah9;MOVL	248(SP), R8;LEAL	(R8)(SI*1), R9;LEAL	24(R9), R9;Fk;MOVQ	(R9)(DX*1), R9;MOVL	616(SP), R10;LEAL	(R10)(SI*1), R11;LEAL	24(R11), R11;Jh;LEAL	(R8)(SI*1), R12;LEAL	16(R12), R12;Ji;LEAL	(SI)(R10*1), R13;LEAL	16(R13), R13;Hh;LEAL	(R8)(SI*1), R15;LEAL	8(R15), R15;Hb;LEAL	(SI)(R10*1), SI;Aqj;Fw;AmH;Gj;Ap;Zq;Dj;Li;Afp;Mw;MOVL	R8, 592(SP);MOVL	516(SP), R8;NOTL	R8;Et;MOVQ	R9, (DX)(R11*1);MOVQ	(R12)(DX*1), R9;Axs;MOVQ	(R15)(DX*1), R9;MOVQ	R9, (DX)(SI*1);MOVQ	(DX)(R10*1), SI;AuK;AfH;ADDL	(DX)(SI*1), R8;AjE;Cs;JEQ	db;MOVQ	DX, 800(SP);MOVQ	CX, 688(SP);MOVQ	696(SP), SI;Ade;LEAL	(DX)(BX*1), SI;LEAL	(BX)(DX*1), CX;Ap3;St;Li;Ah;An;Ba;Cv;Mc;Ab;MOVQ	688(SP), CX;MOVQ	800(SP), DX;AfH;db:;App;Za;Zk;MOVL	l1+12(FP), R12;Hg;Adq;MOVQ	CX, BX;dc:;Am7;LEAL	4(R15), CX;MOVL	(DX)(CX*1), DI;ApP;AjM;MOVL	R15, 592(SP);AlT;MOVL	(DX)(R9*1), R15;CMPL	SI, R8;JCC	df;MOVQ	R9, 696(SP);MOVL	CX, 584(SP);ADDL	SI, SI;CMPL	R8, SI;CMOVLCS	SI, R8;CMPL	R8, $8;AhH;CMOVLHI	R8, SI;MOVL	SI, 352(SP);SHLL	$3, SI;Mv;JNE	dd;Axv;AjS;Ll;LEAQ	-1(BX), R15;MOVQ	R15, 168(AX);MOVQ	48(AX), R15;CMPQ	R15, R8;JLS	dj;MOVQ	40(AX), R15;Kq;MOVQ	(R15)(R8*1), DX;MOVQ	8(R15)(R8*1), R8;Tb;Akz;JNE	di;Ajc;St;Rc;Av;Aj;Aw;Ds;Hc;Oy;Tu;dd:;AxB;AjS;Ll;Ee;By;Auw;CMPQ	DX, R8;JLS	dh;Auq;Kq;MOVQ	(DX)(R8*1), BX;MOVQ	8(DX)(R8*1), DX;AnS;CMPQ	BX, R8;JNE	dg;MOVQ	(DX), DI;AdN;Mp;Av;Lf;Aw;Eh;Mt;Aac;Ai;Jj;Vj;de:;MOVL	592(SP), R9;MOVL	352(SP), R10;AwT;AsJ;MOVL	(SI)(R9*1), R8;LEAL	1(R8), R10;AbE;MOVQ	696(SP), R9;Zk;Eb;AfT;Fc;Ab;Li;AiW;Za;df:;MOVL	R8, (DX)(CX*1);MOVL	R15, (DX)(R9*1);LEAL	-56(R10), R9;At0;MOVQ	(DX)(R9*1), R9;LEAL	(R15)(DI*8), R10;Gj;Axr;MOVL	(DX)(R11*1), DI;Io;ArF;Ee;By;MOVL	608(SP), BX;Arw;Le;Ah;An;Ba;Cv;Ek;Qw;AgK;Ab;Dm;Hi;AfI;Ano;Zk;Ad4;Afu;LEAL	-96(DI), R11;Ad4;MOVQ	712(SP), R11;Ak0;MOVL	R11, 608(SP);AmC;AlS;LEAL	-216(DI), R11;Ad4;Ty;By;ADDL	$-216, DI;Cn;Le;Af3;Ah;An;Ba;Cv;Ek;Qw;AgJ;Ab;Dm;Cw;MOVL	608(SP), R9;Rm;JCS	ch;Ru;dg:;Vg;Dl;Ag;Af;dh:;Ae;di:;Cp;Ag;Af;dj:;Ae;dk:;ADDL	$16, R13;dl:;MOVL	R13, 164(SP);MOVL	R9, 244(SP);Cz;Ct;JGE	dm;MOVQ	DX, 792(SP);Ah;Bh;Bf;Bg;MOVQ	792(SP), DX;Ah8;Za;Zk;AfJ;Ah1;Adq;Cr;Ab;dm:;MOVL	64(AX), CX;LEAL	-16(CX), SI;Ai6;Aqa;AhR;Dq;JEQ	dq;MOVL	CX, 136(SP);At6;AfZ;MOVQ	DI, 696(SP);LEAL	-8(CX), R8;MOVL	R8, 584(SP);Fl;LEAL	1160(R12), R11;MOVL	R11, 588(SP);LEAL	-8(CX), R10;MOVL	R10, 576(SP);MOVQ	AX, 728(SP);Gt;MOVL	AX, 312(SP);Gt;MOVL	AX, 240(SP);MOVQ	728(SP), AX;Rv;dn:;AfB;ADDL	$8, CX;Auz;Ais;Ah8;MOVL	576(SP), R10;AsK;Fl;Ah1;Adq;MOVL	CX, 312(SP);MOVL	SI, 240(SP);Ar0;AfH;do:;Cz;Ct;JGE	dp;AbR;Ah;Bh;Bf;Bg;Aaf;Auz;Ais;MOVL	576(SP), R10;AsK;Cr;Ab;dp:;MOVL	(DX)(DI*1), SI;MOVL	312(SP), DI;ADDL	DI, SI;Fw;Af6;AuL;Ee;By;Sq;Qu;Ah;An;Ba;Xn;Ab;Dm;MOVL	240(SP), SI;INCL	SI;MOVL	592(SP), DI;MOVL	(DX)(DI*1), R8;Cw;CMPL	R8, SI;JHI	dn;Ar0;AiS;Ah8;Za;Zk;AfJ;Ah1;Adq;dq:;MOVL	$0, (DX)(SI*1);MOVL	CX, 64(AX);Zy;MOVL	(DX)(CX*1), SI;Er;JEQ	dr;Axw;Aan;At;Kg;Ea;Dz;Lu;JLS	dy;Dy;Au;MOVQ	(R8)(DI*1), DX;Ajk;Ao;Akz;JNE	dx;MOVQ	CX, 696(SP);Aui;St;Vh;Av;Aj;Aw;Ab;Dm;Cw;MOVQ	696(SP), CX;Ah8;Za;Zk;AfJ;Ah1;Adq;dr:;MOVQ	$0, (DX)(CX*1);LEAL	8(R13), CX;Fr;MOVL	$0, (DX)(CX*1);Aco;JNE	dk;Wr;MOVL	(DX)(R9*1), CX;LEAL	4(CX), R13;LEAL	12(R15), SI;AhR;ApP;AhQ;CMPL	R13, R8;JHI	ds;MOVL	R9, R13;Zv;Yb;ds:;At6;JMP	du;dt:;AtD;Za;Zk;AfJ;Adq;Dl;MOVL	R13, R8;du:;MOVL	CX, 112(SP);MOVL	R8, 308(SP);Cz;Ct;JGE	dv;AbR;Ah;Bh;Bf;Bg;ArX;Aaf;MOVL	308(SP), R8;Cr;Ab;dv:;Sp;MOVQ	SI, 696(SP);Adf;AjE;MOVL	R8, 236(SP);LEAL	52(CX), R9;MOVL	(DX)(R9*1), DI;Ee;By;LEAL	(R8)(SI*1), BX;Aom;Ah;An;Ba;Cv;AoC;Ab;Dm;Mh;Rk;MOVL	308(SP), DI;NOTL	DI;ADDL	(DX)(SI*1), DI;An6;Fm;Dq;JEQ	dw;MOVQ	DX, 784(SP);MOVQ	R8, 680(SP);At5;MOVQ	696(SP), SI;Ade;MOVL	236(SP), SI;LEAL	(DX)(SI*1), BX;LEAL	(SI)(DX*1), CX;Ap3;Ah;An;Ba;Cv;Mc;Ab;MOVQ	784(SP), DX;Ait;MOVQ	680(SP), R8;dw:;App;Wr;MOVL	(DX)(R9*1), CX;LEAL	4(CX), R10;MOVL	592(SP), R11;AhP;LEAL	1(R12), R13;Qn;CMPL	R10, R13;JHI	dt;Za;Zk;MOVL	R9, R13;Adq;AbB;Dl;AfJ;Yb;dx:;Cp;Ag;Af;dy:;Ae;dz:;Hw;Pb;Ag;Af;e0:;Ae;e1:;ADDL	$52, DX;Sd;LEAL	(DX)(BX*8), SI;Fw;Av7;Afu;LEAL	-36(DI), CX;MOVL	SI, (R11)(CX*1);LEAL	(DX)(BX*8), CX;LEAL	1(CX), CX;Fr;Av5;LEAL	-32(DI), SI;MOVB	CL, (R11)(SI*1);LEAL	(DX)(BX*8), DX;LEAL	8(DX), DX;No;JMP	by;e2:;Nw;JMP	e1;e3:;MOVL	620(SP), DI;e4:;MOVL	CX, 520(SP);MOVL	R13, 228(SP);Tr;Xk;JGE	e5;Pb;Ah;Bh;Bf;Bg;MOVL	520(SP), CX;AiG;Amk;MOVL	608(SP), SI;Amx;Io;MOVQ	816(SP), R11;MOVL	256(SP), R12;MOVL	228(SP), R13;Ou;Xe;Ab;e5:;LEAL	2(CX), DI;MOVWLZX	(R11)(DI*1), DI;Dq;JEQ	e6;MOVL	DI, 588(SP);LEAL	(DI)(DI*1), R9;MOVL	R9, 224(SP);Rh;JMP	e9;e6:;Jy;e7:;INCL	R13;CMPL	SI, R13;JNE	e3;Hg;JMP	e2;e8:;AtU;Amx;e9:;Tr;Xk;JGE	ea;MOVL	R15, 316(SP);Pb;Ah;Bh;Bf;Bg;MOVL	520(SP), CX;AiG;Amk;MOVL	608(SP), SI;MOVL	588(SP), DI;MOVL	224(SP), R9;MOVQ	816(SP), R11;MOVL	256(SP), R12;MOVL	228(SP), R13;MOVL	316(SP), R15;Xe;Ab;ea:;LEAL	(R15)(CX*1), R8;LEAL	4(R8), R8;Dj;AnX;CMPL	R8, BX;JEQ	eb;LEAL	2(R15), R8;AgT;JNE	e8;LEAL	(CX)(DI*2), CX;AkR;Amx;Io;Ou;Cu;eb:;Fr;MOVWLZX	(R11)(CX*1), BX;Amx;Io;Hg;Ou;JMP	e1;ec:;ADDL	$32, R15;ed:;MOVL	AX, 544(SP);MOVL	R15, 472(SP);Tr;Xk;JGE	ee;MOVQ	R11, 776(SP);Cp;Pb;Ah;Bh;Bf;Bg;Amz;Cx;Abi;AhY;Ky;Abq;Afv;MOVQ	776(SP), R11;Aif;Hg;Aii;Xe;Aim;ee:;CMPL	DI, AX;JEQ	el;MOVL	(R11)(R13*1), R8;AlY;LEAL	(R8)(R15*1), CX;LEAL	28(CX), CX;Fr;Om;ADDL	R15, R8;Dh;JEQ	ef;Amz;Abq;Qf;ef:;Ss;Om;Jy;Om;Aj6;JCC	eg;Amz;Abq;Qf;eg:;LEAQ	-1(R10), R8;Ad7;St;At7;Nn;Cp;Ah;An;Ba;Cv;CALL Fn267(SB);Ab;Dm;MOVL	604(SP), SI;Av0;Cw;Cs;JEQ	eh;Aim;Mp;AhY;Ky;Abq;Afv;Aif;Hg;Aii;Ma;Rb;Cx;Abi;Qf;eh:;MOVQ	704(SP), R10;Ys;Aij;AeL;JLS	ei;Aim;Mp;AhY;Ky;Abq;Afv;Aif;Hg;Aii;Ma;Rb;Cx;Abi;Qf;ei:;JCS	ej;Zk;Awm;MOVL	200(SP), R15;CMPL	R13, R15;JGT	ek;Aim;Mp;AhY;Ky;Abq;Afv;Aif;Hg;Aii;Ma;Rb;Cx;Abi;Qf;ej:;MOVL	600(SP), R13;ArE;INCL	R15;SUBL	R11, R12;IMULL	R12, R15;CMPL	R15, $1800;JHI	eo;ek:;AsT;Ade;AcT;Ge;Ia;AsD;Ky;Ah;An;Ba;Cv;CALL Fn336(SB);Ei;Cx;El;Ex;Cc;JNE	en;Aim;Amz;Ky;Abq;Afv;Aif;Hg;Aii;Ma;Ajq;Abi;AhY;el:;INCL	AX;AoV;JNE	ec;Ou;em:;Zd;Uj;Io;Gt;JMP	eq;en:;Zd;Uj;Io;Hg;Ou;Ma;Ajq;Abi;JMP	ep;eo:;Zd;Uj;Io;Hg;Ou;Ma;Rb;Nt;Abi;ep:;Ok;eq:;MOVL	BX, 64(DX);Cc;JNE	ev;MOVQ	712(SP), R12;MOVBLZX	(R11)(R12*1), AX;BTL	$0, AX;JCS	er;MOVL	(R11)(R12*1), AX;ADDL	$40, AX;Ax1;Kk;Hs;Bj;er:;Hs;Mr;LEAL	1(R12), CX;Av5;es:;LEAL	1184(R15), BX;Ati;MOVL	(R11)(BX*1), SI;LEAL	24(SI), BX;AhT;AmB;CMPL	BX, R12;JLS	et;LEAL	40(SI), BX;Rk;Adk;IMULL	R12, SI;ADDL	SI, SI;ADDL	(R11)(BX*1), SI;LEAL	(SI)(CX*2), CX;Yc;et:;LEAL	44(SI), AX;ADDL	$48, SI;Adk;SUBL	BX, R12;LEAL	(SI)(R12*4), R12;Ji;Adj;ADDL	R12, R12;ADDL	(R11)(AX*1), R12;AfW;Ax1;Cc;JNE	eu;Sm;Adv;Abk;Ul;Acu;eu:;MOVL	AX, 588(SP);MOVQ	R11, 768(SP);MOVL	CX, 468(SP);ADDL	$2, R12;AdN;Rh;JMP	ew;ev:;Sm;Ul;JMP	am;ew:;MOVL	R12, 540(SP);MOVL	R15, 356(SP);Tr;Xk;JGE	ex;Cp;Pb;Ah;Bh;Bf;Bg;MOVL	468(SP), CX;Cx;Cl;Zd;Uj;Io;Aag;AsC;Hg;Amm;Xe;MOVL	588(SP), AX;ex:;LEAL	2(R12), SI;Ax3;Er;JEQ	ey;MOVL	SI, 576(SP);LEAL	(SI)(SI*1), BX;MOVL	BX, 280(SP);Tc;JMP	f1;ey:;ADDL	$4, R12;ez:;INCL	R15;CMPL	AX, R15;JNE	ew;Sm;Adv;Abk;Ul;Acu;f0:;Uj;f1:;Tr;Xk;JGE	f2;MOVL	R13, 464(SP);Cp;Pb;Ah;Bh;Bf;Bg;MOVL	468(SP), CX;Cx;MOVL	280(SP), BX;AsI;Zd;Io;Aag;AsC;MOVL	464(SP), R13;Amm;Xe;MOVL	588(SP), AX;f2:;LEAL	(R13)(R12*1), R8;LEAL	4(R8), R8;Dj;AnX;CMPL	CX, R8;JEQ	f3;ADDL	$2, R13;CMPL	R13, BX;JNE	f0;LEAL	(R12)(SI*2), R12;AkS;Cl;Uj;Hg;JMP	ez;f3:;MOVQ	712(SP), AX;Uj;AmB;Hg;Ou;MOVL	540(SP), CX;f4:;Fr;Ax2;Dh;JNE	f5;Sm;Adv;Abk;Ul;Acu;f5:;MOVL	(R11)(R13*1), CX;Pq;LEAL	-40(BX), R12;MOVL	R12, 600(SP);Tr;LEAL	-20(BX), R13;LEAL	-40(BX), R8;MOVL	R8, 588(SP);LEAL	-16(BX), R15;MOVL	R15, 596(SP);MOVL	376(SP), R15;Ai0;MOVL	548(SP), R13;AgR;SETNE	R13B;AqC;Uh;LEAL	(R13)(R15*1), R9;MOVL	R9, 460(SP);MOVL	R9, (R11)(R12*1);MOVQ	R10, 168(DX);Wt;Ky;MOVL	$89, SI;Cp;Ah;An;Ba;Cv;Ek;Qw;At9;AoD;Ab;Dm;AsN;Ys;Cw;Db;JNE	f6;Sm;Adv;Zd;Uj;Io;Abk;Hg;Ul;Rb;Ma;Cx;Acu;f6:;MOVL	$-1, R12;Tc;Ha;Os;AmX;Zl;Ot;Bb;f7:;Ux;Ank;MOVL	596(SP), SI;f8:;AbR;MOVL	R13, 84(SP);MOVL	R12, 456(SP);MOVL	R11, 492(SP);Cz;Ct;JGE	f9;Ah;Bh;Bf;Bg;Ha;Aaf;Ot;Zl;Zg;Zf;MOVL	84(SP), R13;Os;Cr;Ab;f9:;LEAL	-20(CX), R8;Am3;SHLL	$4, R13;ADDL	(DX)(R8*1), R13;MOVL	R13, 80(SP);AkV;MOVQ	(DX)(R8*1), R8;LEAL	-32(CX), SI;MOVQ	R8, (DX)(SI*1);MOVL	R13, R8;MOVQ	(DX)(R8*1), R8;MOVQ	R8, (DX)(R15*1);LEAL	-28(CX), R8;MOVL	R8, 592(SP);Nc;AoW;JEQ	fb;At5;MOVL	R8, 536(SP);MOVL	(DX)(R10*1), SI;MOVL	SI, 416(SP);Fw;Awr;AjE;AvN;Gj;Qn;AnV;CMPL	R10, DI;JNE	fa;AsW;Ag2;Am0;MOVL	(DX)(SI*1), R12;ADDL	R8, R12;Ji;Aa9;LEAL	144(R12), R13;MOVWLZX	(DX)(R13*1), R13;LEAL	-56(CX), SI;Eq;JEQ	fw;MOVL	SI, 412(SP);MOVL	R10, 168(SP);AmY;ADDL	$20, R12;JMP	h3;fa:;AvN;LEAL	28(R10), R10;Gj;MOVL	$2, (DX)(R10*1);LEAL	-36(CX), R10;MOVL	(DX)(R10*1), R13;AlT;Eq;JEQ	fr;MOVL	SI, 444(SP);MOVL	R10, 592(SP);LEAL	-112(CX), R8;MOVL	R8, 584(SP);LEAL	-112(CX), DI;MOVL	DI, 576(SP);JMP	fp;fb:;LEAL	-36(CX), SI;Adf;MOVL	(DX)(R15*1), R8;Er;JEQ	ff;MOVL	R8, 452(SP);LEAL	-144(CX), R13;MOVL	R13, 592(SP);LEAL	-144(CX), DI;MOVL	DI, 576(SP);JMP	fd;fc:;MOVL	448(SP), R8;AjN;Ha;Amw;Qt;Zl;Zg;Zf;MOVL	592(SP), R13;Os;fd:;MOVL	R8, 448(SP);MOVL	SI, 276(SP);Cz;Ct;JGE	fe;AbR;Ah;Bh;Bf;Bg;Aaf;Amw;MOVL	448(SP), R8;MOVL	592(SP), R13;Cr;Ab;fe:;Af1;Af6;MOVQ	SI, (DX)(R13*1);Ee;By;Asu;Go;Ah;An;Ba;Xn;Ab;Dm;Cw;MOVL	276(SP), SI;Acp;JNE	fc;Ha;Ot;MOVL	452(SP), R8;Qt;Zl;Zg;Zf;MOVL	80(SP), R13;Os;ff:;Cs;JEQ	fg;Axx;Aes;Cj;Ee;By;Auw;CMPQ	DX, SI;JLS	fn;Auq;Cg;MOVQ	(DX)(SI*1), BX;MOVQ	8(DX)(SI*1), DX;Ta;CMPQ	BX, SI;JNE	fm;Al;Ap;Av;Aj;Aw;Ab;Dm;Cw;Ha;Ot;Qt;Zl;Zg;Zf;MOVL	80(SP), R13;Os;fg:;Aaa;NOTL	R9;LEAL	(R11)(R9*1), R8;SHLL	$4, R8;Cs;JEQ	fh;MOVQ	DX, 760(SP);MOVQ	BX, 672(SP);LEAL	16(R13), CX;Mo;Li;Ah;An;Ba;Cv;Mc;Ab;Ha;As8;Ot;Zl;Zg;Zf;Os;MOVQ	760(SP), DX;MOVQ	672(SP), BX;fh:;Aay;AiW;AsN;MOVL	R11, (DX)(R10*1);fi:;Akh;JHI	f7;CMPL	R12, $-1;JNE	fj;Sm;Adv;Zd;Uj;Io;Abk;Hg;Ul;Rb;Ma;Cx;Acu;fj:;MOVL	l0+8(FP), R9;LEAL	96(R9), R10;Qn;Ec;AcO;LEAL	1292(R9), R10;Qn;Ec;AcO;Sm;Wq;Dv;AtT;Ul;Rb;Ck;Ma;AfE;Qe;fk:;LEAL	-156(CX), R8;MOVL	460(SP), R10;AiU;LEAL	-160(CX), R8;AiQ;LEAL	-160(CX), SI;AiA;MOVL	R8, 172(SP);LEAL	-16(R8), R10;Abx;Agw;MOVL	SI, (DX)(R8*1);Ee;By;LEAL	132(R9), BX;We;MOVL	$1775635, DI;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;MOVL	172(SP), R8;Jt;Xw;By;Cl;Ah;An;AgI;Ab;Dm;Cl;AkN;MOVL	(DX)(R8*1), DI;Hi;Dq;JNE	fl;Sm;Wq;AfE;Dv;Hg;Ul;Rb;Ck;MOVQ	R9, R10;Qe;fl:;MOVL	R8, 612(SP);AsT;MOVL	(DX)(SI*1), BX;MOVL	604(SP), SI;AlV;Ty;By;Ah;An;Ba;Cv;CALL ·Fn262(SB);Ei;Ab;Dm;Aiy;Ade;MOVL	DX, 176(SP);Gf;Alw;Ah;An;AeA;Dc;Cx;DECQ	168(DX);Alw;Cd;Nn;MOVL	176(SP), SI;Cp;Ah;An;Ba;Cv;Ek;Jz;Ei;Ab;AdW;Qx;Sm;Wq;AfE;Dv;Hg;Ul;Ck;Qe;fm:;Vg;Du;Ag;Af;fn:;Ae;fo:;MOVL	440(SP), CX;ADDL	$8, CX;Amw;Ais;Qt;Aiu;Zg;Zf;Os;Ank;Sp;Ha;fp:;MOVL	SI, 440(SP);MOVL	R13, 272(SP);Cz;Ct;JGE	fq;AbR;Ah;Bh;Bf;Bg;Aaf;MOVL	440(SP), SI;Amw;Ais;Cr;Ab;fq:;Fw;Af6;AuL;Ee;By;Asu;Go;Ah;An;Ba;Xn;Ab;Dm;Cw;MOVL	272(SP), SI;Acp;JNE	fo;Ha;MOVL	444(SP), SI;Ot;Qt;Aiu;Zg;Zf;Os;fr:;MOVL	$0, (DX)(R10*1);Er;JEQ	fs;MOVQ	·_consts+120(SB), R8;AjS;Ll;Ku;Ju;Kn;Ag0;JLS	fv;Km;Kq;MOVQ	(R10)(R8*1), R13;MOVQ	8(R10)(R8*1), DX;Ao;CMPQ	R13, BX;JNE	fu;Al;St;Av;Aj;Aw;Ab;Dm;Cw;Ha;Ot;Qt;Zg;Zf;Os;fs:;AdO;NOTL	R9;LEAL	(R11)(R9*1), R13;SHLL	$4, R13;Eq;JNE	ft;AmX;Zl;JMP	fh;ft:;MOVQ	DX, 752(SP);MOVQ	BX, 664(SP);MOVL	80(SP), CX;LEAL	16(CX), DX;Fj;Mm;AfZ;Ah;An;Ba;Cv;Mc;Ab;Ha;As8;Ot;Zl;Zg;Zf;Os;MOVQ	752(SP), DX;MOVQ	664(SP), BX;JMP	fh;fu:;MOVQ	R13, AX;Ag;Af;fv:;Ae;fw:;LEAL	-48(CX), R8;MOVL	$0, (DX)(R8*1);Fw;MOVQ	$0, (DX)(SI*1);fx:;Abx;LEAL	-52(CX), SI;MOVL	(DX)(SI*1), R8;Cs;JEQ	gg;LEAL	-56(CX), R10;MOVL	R10, 572(SP);Ys;Pt;Aa9;Ab9;JCS	ga;Ap4;MOVL	(DX)(R13*1), DI;Dq;JNE	fy;Ot;JMP	ga;fy:;LEAL	-68(CX), R8;MOVL	$0, (DX)(R8*1);Axu;ADDQ	DX, R11;Aua;Ee;By;Auw;CMPQ	DX, R11;JLS	h1;Auq;Avb;MOVQ	(DX)(R11*1), BX;MOVQ	8(DX)(R11*1), DX;MOVQ	Ty3(SB), R11;CMPQ	BX, R11;JNE	h0;MOVL	SI, 568(SP);MOVL	R12, 408(SP);MOVL	R13, 564(SP);MOVL	DI, 404(SP);MOVL	R8, 560(SP);Al;No;SHLL	$3, BX;Av;Aj;Aw;Ds;Hc;Pq;LEAL	-72(BX), DI;MOVL	DI, 556(SP);LEAL	-64(BX), R8;MOVL	R8, 552(SP);AbJ;Abt;MOVL	404(SP), R10;MOVL	R10, (SI)(R8*1);MOVL	408(SP), R11;AsG;AsF;JMP	g0;fz:;LEAL	8(AX), R11;Ds;Pq;g0:;MOVL	R11, 428(SP);MOVL	R10, 264(SP);Vw;TESTQ	R9, R9;JGE	g1;MOVQ	SI, 744(SP);Dg;Fx;Ah;Bh;Bf;Bg;Ds;Pq;MOVQ	744(SP), SI;MOVL	556(SP), DI;MOVL	552(SP), R8;Asf;MOVL	428(SP), R11;AsG;AsF;MOVQ	AX, R9;g1:;MOVL	(SI)(R12*1), R15;SHLL	$3, R15;Js;SUBL	R15, R11;Jh;MOVQ	(SI)(R11*1), R11;BTL	$0, R11;JCS	g2;AiY;INCL	(SI)(R15*1);g2:;MOVL	(SI)(R13*1), R15;LEAL	1(R15), DX;AhX;Ew;CMPL	BX, DX;JCC	g5;MOVQ	R11, 640(SP);MOVL	R15, 260(SP);MOVL	DX, 400(SP);ADDL	BX, BX;CMPL	DX, BX;CMOVLCS	BX, DX;CMPL	DX, $8;Afc;CMOVLHI	DX, BX;MOVL	BX, 424(SP);AmP;SHLL	$3, DX;Dh;JNE	g3;MOVQ	·_consts+112(SB), CX;Aer;Cj;Vw;AuP;MOVQ	R9, 168(R12);MOVQ	48(R12), R9;Ii;JLS	gz;MOVQ	40(R12), R9;Cg;MOVQ	(R9)(SI*1), CX;Ajl;AbV;CMPQ	CX, R9;JNE	gy;Nq;Hs;Ia;Eb;Av;Aj;Aw;Ds;Hc;Oy;Tw;g3:;Axz;ADDQ	R12, SI;Cj;Vw;AuP;MOVQ	R9, 168(R12);MOVQ	48(R12), R9;Ii;JLS	gx;MOVQ	40(R12), R9;Cg;MOVQ	(R9)(SI*1), AX;Ajl;MOVQ	Ty4(SB), R9;CMPQ	AX, R9;JNE	gw;Lz;Hs;Fj;Mm;Eb;Av;Lf;Aw;Eh;Mt;Aac;Ai;Jj;Vj;g4:;MOVL	552(SP), R10;MOVL	424(SP), R11;AwX;MOVL	400(SP), DX;AiW;Asf;MOVQ	640(SP), R11;AsG;AsF;Asd;Kk;MOVQ	DI, R9;MOVL	428(SP), AX;MOVL	556(SP), DI;g5:;MOVL	DX, (SI)(R13*1);MOVL	CX, (SI)(DI*1);LEAL	(CX)(R15*8), R15;Hb;MOVQ	R11, (SI)(R15*1);DECL	R10;JNE	fz;Aix;MOVL	(SI)(DX*1), R8;Ty;Ab;By;Pq;LEAL	-80(BX), DX;LEAL	-72(BX), DI;Ia;Arw;Le;Ah;An;Ba;Cv;Ek;Qw;AgK;Ab;Dm;Ha;LEAL	-80(CX), R9;LEAL	-36(CX), R10;MOVL	R10, 564(SP);Awl;LEAL	1(BX), R11;MOVL	584(SP), R12;Adc;MOVQ	168(AX), R15;AtG;Aiw;MOVL	(DX)(R12*1), DI;MOVQ	(R9)(DX*1), R9;MOVQ	R9, 624(SP);Aau;JCC	g8;MOVL	BX, 420(SP);MOVL	R11, 488(SP);SHLL	$3, R11;Dq;JNE	g6;Agk;Aan;At;LEAQ	-1(R15), R13;MOVQ	R13, 168(AX);MOVQ	48(AX), R13;CMPQ	R13, DI;JLS	gv;MOVQ	40(AX), R13;Au;MOVQ	(R13)(DI*1), R15;MOVQ	8(R13)(DI*1), DX;Aeb;CMPQ	R15, DI;JNE	gu;Al;Sq;Av;Aj;Aw;Ds;Hc;Pw;JMP	g7;g6:;MOVQ	·_consts+96(SB), R13;ADDQ	DX, R13;MOVLQSX	(R13), R13;DECQ	R15;MOVQ	R15, 168(AX);MOVQ	48(AX), R15;CMPQ	R15, R13;JLS	gt;MOVQ	40(AX), R15;SHLQ	$4, R13;MOVQ	(R15)(R13*1), DX;MOVQ	8(R15)(R13*1), R13;MOVQ	Ty4(SB), R15;CMPQ	DX, R15;JNE	gs;MOVQ	(R13), SI;No;Kx;MOVQ	R13, DX;Av;Ce;Aw;Eh;Mt;AdV;Ai;Jj;g7:;Ais;MOVL	488(SP), R9;Anc;Ha;MOVQ	624(SP), R9;MOVL	564(SP), R10;Aiw;Eb;Nn;MOVQ	BX, R15;Ab;MOVL	420(SP), BX;Af1;g8:;Lr;Xy;SHLL	$3, BX;Lr;Xy;MOVQ	DX, 736(SP);MOVQ	R15, 656(SP);MOVL	DI, 532(SP);LEAL	8(DI), DX;Go;AiO;Ia;Ah;An;Ba;Cv;Mc;Ab;Ha;MOVQ	736(SP), DX;Ait;MOVL	532(SP), DI;MOVQ	624(SP), R9;MOVL	564(SP), R10;Aiw;MOVQ	656(SP), R15;g9:;Gv;MOVQ	R9, (DX)(R8*1);MOVL	DI, (DX)(R12*1);INCL	(DX)(R10*1);MOVL	568(SP), DI;ArD;AsH;MOVL	(DX)(R8*1), BX;Dq;JEQ	ge;Qt;Ux;Atk;Gv;AnL;Ot;AfY;ga:;MOVL	R11, 396(SP);LEAL	-120(CX), SI;MOVL	SI, 568(SP);LEAL	-120(CX), R12;MOVL	R12, 576(SP);AbA;Oh;gb:;MOVL	484(SP), R11;AjL;Ha;Qt;MOVL	572(SP), R10;MOVL	576(SP), R12;MOVL	396(SP), R13;Os;Du;Gv;MOVL	568(SP), SI;Ot;gc:;MOVL	R11, 484(SP);MOVL	R8, 292(SP);Cz;Ct;JGE	gd;AbR;Ah;Bh;Bf;Bg;Aaf;MOVL	568(SP), SI;MOVL	484(SP), R11;MOVL	576(SP), R12;Cr;Ab;gd:;Zw;MOVQ	(DX)(DI*1), DI;MOVQ	DI, (DX)(SI*1);Ee;By;Asu;AiZ;Ah;An;Ba;Xn;Ab;Dm;Bu;MOVL	292(SP), DI;DECL	DI;JNE	gb;Ha;AsH;Aiw;MOVL	396(SP), BX;MOVQ	SI, R15;Ait;ge:;Lr;JEQ	gf;Axw;Aan;At;LEAQ	-1(R15), R9;Hl;Hk;Bi;JLS	gr;Hj;Au;Anr;Bl;MOVQ	Ty1(SB), DI;CMPQ	R10, DI;JNE	gq;Al;Av;Aj;Aw;Ab;Dm;MOVQ	168(AX), R15;Ha;Ait;AsH;Aiw;gf:;LEAL	-48(CX), DI;MOVL	$0, (DX)(DI*1);MOVQ	$0, (DX)(R8*1);AnL;gg:;Ee;By;At7;ADDL	$1212, CX;MOVL	588(SP), BX;Ah;An;Ba;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn338(SB);Ab;Dm;Pq;LEAL	-36(BX), SI;Adf;Nr;Er;JNE	gi;AfI;Ys;Db;JEQ	gh;Axx;Aes;Cj;Lg;Ko;Gr;Es;JLS	gp;Gq;Cg;La;Hd;Ta;Ez;JNE	go;Al;Sq;Av;Aj;Aw;Ab;Dm;Nr;Pq;AfI;gh:;MOVL	584(SP), R11;MOVL	$0, (DX)(R11*1);MOVQ	$0, (DX)(R10*1);MOVL	592(SP), R11;MOVL	(DX)(R11*1), CX;JMP	gj;gi:;MOVL	604(SP), R9;ArF;Ahb;By;ADDL	$-72, BX;MOVL	$65535, CX;MOVL	588(SP), DI;Le;Ah;An;Ba;Cv;Ek;Qw;AgK;Ab;Dm;Hi;Afu;LEAL	-72(DI), R10;Ys;ADDL	$44, R11;AxW;ORL	$4, R12;AxV;Ano;LEAL	-88(DI), R11;Ad4;AmC;AlS;LEAL	-128(DI), R11;Ad4;Aiu;MOVL	(DX)(R10*1), CX;MOVL	CX, 288(SP);Ty;By;ADDL	$-128, DI;Le;MOVL	608(SP), R8;Ah;An;Ba;Cv;Ek;Qw;AgJ;Ab;Dm;Nr;Pq;AfI;MOVL	288(SP), CX;gj:;Sw;LEAL	1216(R11), R12;Adc;Eq;JEQ	gn;MOVL	R12, 592(SP);MOVL	CX, 480(SP);LEAL	1212(R11), R9;MOVL	R9, 584(SP);LEAL	-72(BX), R13;MOVL	R13, 572(SP);LEAL	-136(BX), R15;MOVL	R15, 568(SP);LEAL	-136(BX), SI;MOVL	SI, 576(SP);Hy;Hy;MOVL	R8, 284(SP);Hy;JMP	gl;gk:;Amp;AjN;AfF;AsI;AfI;Sw;AsM;MOVL	572(SP), R13;MOVL	568(SP), R15;MOVQ	BX, DI;MOVL	R9, 284(SP);Pq;AsJ;gl:;MOVL	R8, 476(SP);Lg;Aod;JGE	gm;AbR;Fc;Ah;Bh;Bf;Bg;AfF;Aaf;AsI;Amp;AsJ;MOVL	572(SP), R13;MOVL	568(SP), R15;AnF;Ab;gm:;Add;ADDL	R8, R9;Fk;MOVQ	(DX)(R9*1), R9;Axs;Zl;Awl;MOVQ	R9, (DX)(R15*1);Ahb;By;Ani;Le;MOVL	608(SP), R8;Ah;An;Ba;Cv;Ek;Qw;AgJ;Ab;Dm;MOVL	284(SP), R9;Kd;Aiu;Ys;Cw;Pe;JHI	gk;AfF;AfI;Sw;MOVQ	BX, DI;Pq;gn:;MOVL	596(SP), R13;Awp;MOVL	84(SP), R13;INCL	R13;MOVL	620(SP), R8;AsN;Os;Anj;Fc;Wu;Ha;Ot;Am4;JMP	fi;go:;Ff;Du;Ag;Af;gp:;Ae;gq:;Fd;Fc;Ag;Af;gr:;Ae;gs:;Cp;AnL;Ag;Af;gt:;Ae;gu:;Aak;Fc;Ag;Af;gv:;Ae;gw:;Fx;Ag;Af;gx:;Ae;gy:;Dg;Fx;Ag;Af;gz:;Ae;h0:;Vg;MOVQ	R11, BX;Ag;Af;h1:;Ae;h2:;ADDL	$16, R12;h3:;Cz;Ct;JGE	h4;MOVL	R12, 436(SP);MOVL	R13, 268(SP);Ah;Bh;Bf;Bg;Ha;Aaf;MOVL	412(SP), SI;Ot;Qt;Ar5;Al3;Ze;MOVL	268(SP), R13;Os;Cr;Ab;h4:;Uw;Nc;Cs;JEQ	h5;Aez;JCS	h5;Agy;AnW;Apc;JEQ	h6;h5:;DECL	R13;Bt;JMP	fw;h6:;LEAL	-1(R10), R12;MOVB	$0, (DX)(R12*1);Ee;By;LEAL	-1(R10), R8;Sq;MOVL	416(SP), CX;MOVL	536(SP), DI;MOVL	$95, SI;Yl;Ah;An;Ba;Cv;Ek;Qw;At9;AoD;Ab;Dm;Ar5;LEAL	-12(R10), R11;Aa8;Cw;Db;JNE	h7;Ha;MOVL	412(SP), SI;Ot;Qt;Os;JMP	fw;h7:;MOVL	104(SP), SI;Fw;Adf;MOVL	SI, 432(SP);ADDL	$12, SI;AlV;Ee;By;MOVL	416(SP), BX;MOVL	536(SP), DI;Ah;An;Ba;Cv;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn261(SB);Ab;Dm;MOVL	432(SP), SI;LEAL	8(SI), R8;Nc;Ha;LEAL	-48(CX), R9;Fw;MOVL	412(SP), R10;Gj;Cw;AtN;Af6;MOVQ	SI, (DX)(R10*1);Ot;Qt;Ar5;Os;JMP	fx

TEXT ·Fn281(SB), $672-20
Pd;Pc;Ow;Ox;Af5;Bu;If;Of;Du;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Id;Ab;a0:;Ant;AiB;MOVL	R9, 132(SP);LEAL	-112(R9), R10;Abx;LEAL	64(DI), R10;MOVL	R10, 556(SP);MOVL	$0, (R8)(R10*1);LEAL	52(DI), R11;MOVL	R11, 552(SP);MOVL	$0, (R8)(R11*1);LEAL	24(DI), R12;MOVL	R12, 76(SP);LEAL	36(DI), R13;AtI;LEAL	12(DI), R15;MOVL	R15, 308(SP);LEAL	-84(R9), DX;MOVL	DX, 304(SP);LEAL	-80(R9), R10;MOVL	R10, 300(SP);LEAL	-82(R9), DX;MOVL	DX, 296(SP);Jx;Jx;Atv;Jx;MOVL	R10, 288(SP);Og;a1:;Cn;MOVL	296(SP), DX;Cl;MOVL	R15, 284(SP);MOVL	R13, 288(SP);Ami;Kj;a2:;MOVL	R10, 292(SP);Fa;If;Xz;MOVQ	R8, 608(SP);Du;Ah;Bh;Bf;Bg;Cn;Cl;Dv;MOVQ	608(SP), R8;Al5;Asi;MOVL	552(SP), R11;MOVL	76(SP), R12;Kj;Id;Ab;a3:;LEAL	4(DI), DX;AwH;Eq;JEQ	ad;MOVL	DX, 548(SP);LEAL	12(DI), R13;MOVL	R13, 544(SP);LEAL	36(DI), BX;MOVL	BX, 540(SP);LEAL	16(DI), R9;MOVL	R9, 536(SP);MOVL	(R8)(R9*1), CX;MOVL	CX, 280(SP);LEAL	40(DI), R12;MOVL	R12, 532(SP);MOVL	(R8)(R12*1), R11;LEAL	(R11)(CX*1), AX;LEAL	44(DI), R10;MOVL	R10, 528(SP);Se;Abb;MOVL	(R8)(BX*1), DI;Akd;JCC	a8;MOVL	R13, 184(SP);MOVL	R11, 416(SP);MOVL	AX, 364(SP);SHLL	$2, AX;Dq;JNE	a4;Agk;AgD;At;Fa;MOVQ	m+0(FP), R8;MOVQ	SI, 168(R8);MOVQ	48(R8), SI;Rt;JLS	fp;MOVQ	40(R8), SI;Au;MOVQ	(SI)(DI*1), R15;Axj;Aeb;CMPQ	R15, DI;JNE	fo;Nq;Wt;Eb;Ff;Aq;Aj;Ar;Ds;Hc;Pw;JMP	a5;a4:;AxA;ADDQ	R15, R8;Ll;Fa;Ajs;MOVQ	SI, 168(R15);MOVQ	48(R15), SI;AkA;JLS	fn;MOVQ	40(R15), SI;Kq;MOVQ	(SI)(R8*1), DX;AnD;AnS;CMPQ	DX, R8;JNE	fm;MOVQ	(SI), R8;No;Kk;Eb;Aak;Aq;CALL	R8;Ar;Eh;Mt;AdV;Ai;Jj;a5:;MOVL	528(SP), R8;MOVL	364(SP), R9;Anc;MOVL	532(SP), R8;MOVL	(SI)(R8*1), DI;MOVL	416(SP), R10;CMPL	DI, R10;JHI	a6;Asg;Jn;Ail;Aby;Qv;Ama;Kj;Eg;Nn;Ak;AdA;JMP	a8;a6:;SUBL	R10, DI;An4;Dq;JNE	a7;Asg;Jn;Ail;Aby;Qv;Ama;Kj;Eg;Nn;Ak;AdA;JMP	a8;a7:;MOVQ	SI, 656(SP);MOVQ	BX, 560(SP);MOVL	AX, 448(SP);LEAL	(AX)(R9*4), BX;LEAL	(AX)(R10*4), DX;Dg;Mm;Ah;An;Ba;Cv;Mc;Asg;Jn;AdA;Ail;MOVL	416(SP), R11;AsA;Ama;Kj;MOVQ	656(SP), R8;MOVL	448(SP), DI;MOVQ	560(SP), SI;a8:;Dh;JNE	a9;Ly;JMP	ab;a9:;MOVQ	SI, 600(SP);MOVL	DI, 412(SP);MOVQ	R8, 648(SP);Ly;Xj;LEAL	(DI)(R11*4), R11;Eq;JNE	aa;Dh;JEQ	ab;Ab;Sq;Uu;As;Ah;An;Ba;Cv;CALL ·gcasmH2(SB);Jn;AdA;MOVQ	600(SP), SI;MOVL	412(SP), DI;MOVQ	648(SP), R8;Ail;MOVL	280(SP), R10;AsA;Kj;JMP	ab;aa:;Dh;JEQ	ab;Ab;Sq;Uu;Zy;Ah;An;Ba;Cv;Mc;Jn;AdA;MOVQ	600(SP), SI;MOVL	412(SP), DI;MOVQ	648(SP), R8;Ail;MOVL	280(SP), R10;AsA;Kj;ab:;MOVL	DI, (R8)(BX*1);MOVL	$0, (R8)(R9*1);ADDL	R10, (R8)(R12*1);MOVL	(R8)(DX*1), R10;Ec;AaH;Ib;Mr;Yb;ac:;Jx;Ja;Tc;AfW;Mr;AbE;Ib;JMP	ai;ad:;LEAL	28(DI), R13;Abb;Eq;JEQ	af;MOVL	(R8)(R11*1), R13;MOVL	288(SP), R15;AgR;JCC	af;AfY;MOVQ	(R8)(R15*1), BX;Go;MOVQ	(R8)(CX*1), DX;MOVQ	DX, (R8)(R15*1);MOVQ	BX, (R8)(CX*1);LEAL	32(DI), R15;MOVL	(R8)(R15*1), CX;LEAL	8(DI), DX;MOVL	(R8)(DX*1), BX;MOVL	BX, (R8)(R15*1);MOVL	CX, (R8)(DX*1);Ts;ae:;MOVL	284(SP), R15;INCL	R15;CMPL	R15, $256;Ry;JMP	ag;af:;Uy;Ge;Jv;ag:;LEAL	72(DI), CX;MOVB	$1, (R8)(CX*1);JMP	af;ah:;MOVL	(R8)(CX*1), R13;Aon;AdA;ai:;MOVL	R10, 444(SP);MOVL	R11, 68(SP);AnN;Fa;If;JGE	aj;MOVL	R13, 360(SP);Ab;Du;Ah;Bh;Bf;Bg;Mj;Jn;AbN;Ib;Mi;AdG;Mr;Amn;Kj;Id;Adz;aj:;Zx;MOVL	(R8)(DI*1), BX;LEAL	(BX)(R11*4), BX;AdJ;MOVL	(R8)(BX*1), BX;MOVL	BX, 96(SP);Eq;JEQ	ak;MOVQ	DI, 592(SP);LEAL	64(BX), AX;AnY;AbD;Yv;LEAL	(DI)(R13*4), R13;LEAL	-4(R13), R13;Hh;Abb;LEAL	64(R13), DI;Ajy;CMPL	DI, AX;JHI	es;Cc;JEQ	fb;MOVL	AX, 524(SP);MOVL	R13, 356(SP);SHLL	$3, AX;MOVL	AX, 208(SP);An5;MOVL	DI, 520(SP);Rh;JMP	f9;ak:;LEAL	64(BX), R13;An0;al:;Eq;JEQ	am;LEAL	(BX)(R13*8), R13;LEAL	-8(R13), R13;Qe;am:;MOVL	BX, R13;an:;LEAL	4(R9), DI;Yv;Dq;JEQ	d8;LEAL	2(R13), AX;Fk;AnY;Pp;AtZ;Hz;AcK;Ld;JMP	at;ao:;MOVL	AX, 520(SP);MOVL	R13, 404(SP);Rh;JMP	aq;ap:;Mr;AiV;Mi;aq:;MOVL	DI, 220(SP);Fa;If;JGE	ar;MOVL	R15, 216(SP);Ab;Du;Ah;Bh;Bf;Bg;Mj;Jn;MOVL	96(SP), BX;MOVL	220(SP), DI;AbN;Ar4;AdG;MOVL	404(SP), R13;MOVL	216(SP), R15;Id;MOVL	520(SP), AX;ar:;SHRL	$1, DI;LEAL	(DI)(R15*1), R12;IMUL3L	$28, R12, R10;ADDL	R9, R10;Gj;Aeg;Akd;JHI	as;AfY;as:;MOVL	220(SP), R10;SUBL	DI, R10;Hm;JHI	ap;Mi;Mr;AbD;Kj;at:;IMUL3L	$28, DI, DI;MOVL	DI, 520(SP);ADDL	R9, DI;Jq;Ajy;CMPL	DI, AX;JEQ	au;Adz;Ib;JMP	d8;au:;LEAL	6(R13), AX;LEAL	66(BX), DI;LEAL	4(R13), R15;Hh;An0;MOVW	R13, 58(SP);Fl;LEAL	156(R12), R10;MOVL	R10, 528(SP);Se;LEAL	24(R10), CX;Yu;AnY;Ajy;AuZ;AgM;JLS	av;LEAL	40(R10), DX;LEAL	4(R10), R11;Adl;IMULL	R13, R11;AgB;Avo;ADDL	$-2, R11;Aa;Aa;AiT;Aa;JMP	aw;av:;LEAL	44(R10), DX;LEAL	48(R10), R11;Adl;SUBL	CX, R13;LEAL	(R11)(R13*4), R13;Hh;Abb;LEAL	(R13)(R13*1), R11;Avo;AbA;An0;LEAL	2(R11), DX;MOVL	R13, 148(SP);Agq;aw:;MOVL	R10, 440(SP);MOVL	CX, 212(SP);MOVL	R15, 516(SP);Aos;MOVL	R12, 512(SP);LEAL	(DI)(DI*4), DI;An4;ADDL	(R8)(R12*1), DI;MOVL	DI, 276(SP);ANDL	$32767, AX;MOVL	AX, 272(SP);LEAL	2(BX), R12;MOVL	R12, 268(SP);LEAL	1(R15), R12;MOVL	R12, 380(SP);Afr;MOVL	$65535, R12;Rh;Ld;Nw;AaE;ax:;Uf;Adp;Adu;AbA;Eg;Jj;MOVL	496(SP), R11;Dt;Bn;Abp;Ams;Amr;Zp;ay:;AnN;Ane;AmS;MOVL	DX, 88(SP);Fa;If;JLT	az;AgM;JMP	b0;az:;MOVL	R15, 452(SP);Atj;AmY;AtF;Ab;Du;Ah;Bh;Bf;Bg;Adp;MOVWLZX	58(SP), DX;AeD;Zp;Hq;Bn;AbN;Dt;Adu;Al3;Amy;Agq;MOVL	452(SP), R15;Id;Uf;b0:;JHI	b2;LEAL	2(R11), R12;CMPL	DX, R12;JEQ	b1;Sr;AnZ;JMP	b7;b1:;MOVWLZX	R9, R12;Lc;JEQ	d6;LEAL	4(R11), R12;Ajz;LEAL	2(R11), R15;LEAL	6(R11), DX;LEAL	6(R11), BX;AuZ;AuY;LEAL	(R11)(R12*2), R11;Aqe;Aco;MOVL	DX, R12;JMP	b6;b2:;LEAL	4(R10), R15;ArP;MOVL	R15, 112(SP);JMP	b4;b3:;Uf;MOVL	SI, R12;Ak;b4:;LEAQ	-1(SI), BX;Ct;JGE	b5;AmZ;MOVL	R12, 140(SP);Ab;Ah;Bh;Bf;Bg;Adp;Zp;Bn;AbN;Dt;Adu;Ar3;MOVL	140(SP), R12;Agq;MOVL	112(SP), R15;Cr;Uf;b5:;LEAL	1(R12), SI;MOVWLZX	SI, R12;Akk;JLS	d7;ADDL	$2, R11;Js;AnY;Cc;JEQ	b3;AfX;AfT;MOVL	SI, R12;Ak;Sq;MOVL	88(SP), R11;b6:;LEAL	12(R10), AX;ArO;CMPL	AX, DX;JLS	ba;LEAL	52(R10), AX;ArO;LEAL	(AX)(R15*8), DX;Ip;MOVBLZX	(R8)(DX*1), DX;LEAL	(AX)(R15*8), DI;LEAL	8(DI), DI;MOVL	DX, R15;AiX;Sr;MOVL	BX, R12;Nw;b7:;MOVWLZX	R15, AX;Cc;JEQ	bb;Apv;LEAL	-8(R10), R10;Gj;Ak2;Ec;JEQ	b8;Uf;Adu;Js;Sr;AfS;Uf;AaE;b8:;Apv;LEAL	-4(R10), R10;Gj;Ak2;Ec;JEQ	b9;MOVL	516(SP), AX;Ath;Mo;JMP	bd;b9:;Apv;LEAL	-6(R10), R10;Gj;Aeg;MOVL	380(SP), AX;Ath;Mn;JMP	bd;ba:;AiX;Sr;MOVL	BX, R12;AdN;bb:;MOVWLZX	BX, R15;Mv;JNE	bc;Uf;Rh;Nw;Js;Sr;AfS;Uf;AaE;bc:;MOVL	380(SP), AX;Rh;Ath;bd:;MOVL	BX, 400(SP);MOVL	R15, 504(SP);AmS;MOVL	R11, 500(SP);Ane;MOVL	DX, 88(SP);MOVL	R12, 496(SP);MOVL	152(SP), R10;Ady;LEAL	(R13)(R10*1), CX;LEAL	20(CX), CX;Fr;MOVQ	CX, 592(SP);Yu;ANDL	$127, AX;MOVL	AX, 344(SP);Dh;JEQ	bf;LEAL	(R13)(R10*1), R10;LEAL	16(R10), R10;Gj;Se;AeB;JNE	be;MOVL	AX, 456(SP);Gt;MOVL	AX, 396(SP);MOVL	456(SP), AX;JMP	ep;be:;MOVL	CX, 340(SP);MOVL	R10, 136(SP);MOVWLZX	BX, R13;MOVL	R13, 172(SP);Ir;JMP	ei;bf:;MOVL	AX, 468(SP);Gt;MOVL	AX, 392(SP);MOVL	468(SP), AX;bg:;MOVL	392(SP), R10;AoR;JCS	bh;Uf;Adp;Adu;Agq;Sr;Ams;Amr;AaE;bh:;MOVWLZX	R11, CX;MOVL	CX, 232(SP);JMP	bj;bi:;Aty;AbC;Zp;Mo;Dt;Aik;Aij;Ady;Abp;Ux;Eg;Jj;Bn;bj:;AnN;MOVL	R10, 236(SP);Fa;If;JGE	bk;Ab;Du;Ah;Bh;Bf;Bg;Ah4;Zp;Aih;Bn;AbN;MOVL	236(SP), R10;Aik;Aij;Ady;Abp;Id;Ast;bk:;Ar4;LEAL	(R13)(R9*1), R9;LEAL	16(R9), R9;Fk;ADDL	R10, R10;LEAL	(R10)(R10*2), R10;ADDL	(R8)(R9*1), R10;AfU;Aeh;An1;CMPL	R9, BX;JNE	d5;LEAL	4(R10), R9;MOVBLZX	(R8)(R9*1), R9;MOVB	R9B, 53(SP);ANDL	$127, R9;CMPL	R9, AX;JNE	d4;LEAL	2(R10), R9;Aeh;Asz;MOVL	(R8)(R10*1), DX;Ef;JEQ	bl;LEAL	84(DX), DI;LEAL	36(DX), R12;Ajz;IMULL	R9, R12;ADDL	R12, R12;Aot;AbD;Amt;LEAL	(R12)(R15*2), R12;Ji;Ajz;Lc;JNE	bn;AmV;bl:;LEAL	72(DX), DI;LEAL	(CX)(CX*2), R12;Aot;Ji;Awa;AeM;JEQ	bm;AbD;Amt;Rg;Acw;bm:;LEAL	76(DX), DI;LEAL	(CX)(CX*1), R12;Aot;Zx;MOVWLZX	(R8)(DI*1), R12;AbD;Amt;bn:;MOVL	BX, 168(SP);MOVL	DX, 84(SP);MOVL	R12, 228(SP);MOVL	272(SP), R10;Ec;JNE	bq;LEAL	32(DX), DI;Yv;Dq;JEQ	bp;LEAL	64(DX), DI;Yv;LEAL	(DI)(R9*4), R10;LEAL	2(R10), R10;Gj;Aeg;LEAL	(DI)(R9*4), R9;Ec;JEQ	bo;LEAL	68(DX), DI;Yv;Fk;Aeh;LEAL	(DI)(R9*4), R9;SHLL	$2, R10;Gg;bo:;Jx;JMP	bq;bp:;Jx;bq:;MOVQ	SI, 584(SP);MOVL	R10, 372(SP);Op;ADDL	$-86, BX;MOVL	BX, 160(SP);Ab;Us;MOVL	$70, DI;Ah;An;Ba;Cv;Mc;Op;LEAL	-22(BX), DX;Xa;Au2;Apr;LEAL	-90(R9), R9;Cs;MOVL	296(SP), R10;Aby;CMOVLNE	R9, R10;AfU;Sk;MOVW	R10, (SI)(R9*1);JEQ	br;Apr;LEAL	-94(R9), R9;JMP	bs;br:;MOVL	160(SP), R9;bs:;Pu;Uk;MOVW	R13, (SI)(R12*1);MOVBLZX	53(SP), R12;MOVBQSX	R12B, R12;Lc;JGE	bv;Cs;JEQ	bt;LEAL	(BX)(R8*8), R12;LEAL	-88(R12), R12;JMP	bu;bt:;MOVL	300(SP), R12;bu:;Ji;MOVWLZX	(SI)(R12*1), R15;ORL	$32768, R15;MOVW	R15, (SI)(R12*1);bv:;MOVL	DX, 492(SP);Wm;AfY;Agp;CMPL	R15, $65535;JEQ	c8;Js;MOVL	228(SP), R11;Db;JNE	c2;MOVL	84(SP), R11;Aol;MOVL	(SI)(R11*1), R11;Abl;Akf;JLS	bw;Anz;JMP	e3;bw:;Cs;JEQ	bx;LEAL	(BX)(R8*8), R11;LEAL	-88(R11), R11;JMP	by;bx:;MOVL	300(SP), R11;by:;Jh;ADDQ	SI, R11;MOVWQSX	(R11), R11;Db;JLT	bz;CMPL	R8, $7;JCC	c1;LEAL	1(R8), R11;MOVW	R11, (SI)(DX*1);Apr;LEAL	-86(R9), R9;bz:;LEAL	4(R9), R8;MOVW	$0, (SI)(R8*1);Qj;Aik;AxU;Wv;Kx;Aei;AxU;MOVL	372(SP), R8;ANDL	$32767, R8;LEAL	6(R9), DI;MOVW	R8, (SI)(DI*1);Au2;Cs;JNE	c0;Auy;JMP	cf;c0:;MOVL	R8, 488(SP);MOVL	R9, 368(SP);AbD;Rh;Jx;MOVQ	584(SP), R13;Amg;JMP	e4;c1:;MOVL	l2+16(FP), R9;LEAL	72(R9), R11;MOVB	$1, (SI)(R11*1);Wo;Aei;Auy;Ya;c2:;Mv;JEQ	c3;Akf;AjD;Ua;Mz;c3:;LEAL	18(R12), R15;Agp;Aaq;JCS	c4;Ae2;Mz;c4:;MOVL	84(SP), R15;ADDL	$72, R15;AvA;ADDL	(SI)(R15*1), CX;LEAL	1(CX), R15;MOVBLZX	(SI)(R15*1), R11;c5:;LEAL	4(R12), R15;Agp;LEAL	2(R12), CX;Au1;Mv;SETEQ	DIB;Iw;MOVL	372(SP), R10;CMPL	R10, R15;SETEQ	R10B;Ahf;ORL	R10, DI;ANDL	DI, R11;Dh;JNE	c6;Sk;Js;Anz;AfA;Acy;c6:;Ml;LEAL	64(R10), R15;Agp;Mv;JNE	c7;Sk;Abl;Anz;JMP	e3;c7:;MOVL	R8, 484(SP);And;MOVL	R11, 156(SP);MOVL	CX, 488(SP);Zx;MOVL	268(SP), R12;MOVQ	584(SP), BX;AcD;c8:;Ok;Anz;c9:;Cs;JEQ	ce;MOVL	AX, 332(SP);JMP	cb;ca:;LEAL	(BX)(R9*8), R9;LEAL	-94(R9), R9;AnM;cb:;LEAQ	-1(CX), R15;TESTQ	R15, R15;JGE	cc;MOVL	R8, 128(SP);MOVL	R9, 124(SP);Ab;AnL;Ah;Bh;Bf;Bg;Qq;Op;Xa;AhZ;MOVL	124(SP), R9;Sk;AfA;Wm;Uk;AuC;MOVL	332(SP), AX;cc:;ADDL	$6, R9;ADDQ	SI, R9;MOVWQSX	(R9), R9;Ef;JGE	cd;DECL	R8;MOVW	R8, (SI)(DX*1);MOVWLZX	R8, R9;Ef;AcL;AnM;JMP	ce;cd:;AnM;ce:;Cc;JNE	cg;Js;Aei;Abl;Dk;Wo;cf:;Abh;Akq;JEQ	d3;Uw;Ir;JMP	cl;cg:;LEAL	-20(BX), R8;AtR;MOVL	512(SP), R9;MOVL	(SI)(R9*1), R15;MOVL	R15, 100(SP);MOVWLZX	(SI)(R8*1), AX;LEAL	12(R12), DI;MOVL	DI, 476(SP);JMP	ci;ch:;Sk;AfA;Uk;ci:;DECQ	CX;TESTQ	CX, CX;JGE	cj;MOVL	AX, 120(SP);Ab;MOVQ	CX, BX;Ah;Bh;Bf;Bg;Qq;Op;Xa;MOVL	476(SP), DI;Abo;MOVL	512(SP), R9;Wm;Uk;MOVL	100(SP), R15;Iq;MOVL	120(SP), AX;cj:;INCL	AX;MOVWLZX	AX, R11;ApA;LEAL	(R15)(R11*4), R10;LEAL	12(R10), R10;Gj;Ax7;AvK;CMPL	R10, $65535;JEQ	ck;MOVWLZX	(SI)(DI*1), R13;Ao0;JCS	ch;Uk;ck:;MOVW	AX, (SI)(R8*1);Qo;Uw;Yl;Dk;Pt;cl:;MOVL	R9, 116(SP);Zh;AbF;Zj;Zi;Us;Me;cm:;MOVW	R12, (SI)(AX*1);AvF;SHLL	$2, R12;ADDL	(SI)(R11*1), R12;Qo;Us;cn:;MOVL	R12, 436(SP);MOVQ	SI, 640(SP);Lg;Aod;JGE	co;Ab;Fc;Ah;Bh;Bf;Bg;Us;Qq;Op;Xa;Afz;Wk;Zj;Zh;Ze;Zi;AbF;AnF;co:;LEAL	18(R12), AX;AjA;BTL	$3, AX;JCS	cu;BTL	$4, AX;JCS	d0;ApK;AjA;LEAL	(AX)(AX*4), BX;An3;ADDL	(SI)(R11*1), BX;ADDL	$12, BX;MOVWLZX	(SI)(BX*1), BX;ADDL	$12, R8;AjB;CMPL	R8, BX;JNE	cr;Au2;Cs;AcM;MOVW	AX, 56(SP);LEAL	48(R15), R8;AtR;MOVL	(SI)(R13*1), BX;MOVL	BX, 420(SP);ArV;Lr;JEQ	dq;CMPL	BX, $1;JNE	cp;MOVW	AX, 54(SP);Gt;MOVL	AX, 192(SP);MOVWLZX	54(SP), AX;Rv;cp:;MOVL	CX, 424(SP);Jx;JMP	dl;cq:;Ahb;Ab;By;MOVL	308(SP), BX;AfB;MOVL	160(SP), DI;Ah;An;Ba;Cv;AoE;Ab;Co;Nr;Us;Qq;Op;Afz;Wk;Zj;Zh;Ze;Zi;AbF;JMP	d0;cr:;LEAL	60(R15), R8;AtR;MOVL	(SI)(R10*1), AX;AhX;Cc;JEQ	ct;LEAL	68(CX), R13;Au4;Xp;JNE	cs;MOVL	AX, 460(SP);Gt;MOVL	AX, 248(SP);MOVL	460(SP), AX;JMP	di;cs:;MOVL	BX, 432(SP);MOVL	AX, 428(SP);MOVL	R13, 488(SP);Jx;JMP	df;ct:;MOVL	AX, 464(SP);Gt;MOVL	AX, 328(SP);MOVL	464(SP), AX;JMP	cv;cu:;ApK;Ax5;INCL	CX;MOVW	CX, (SI)(AX*1);ADDL	$20, R12;Qo;Us;Me;cv:;LEAL	1(AX), R13;LEAL	68(R15), DX;MOVL	DX, 476(SP);MOVL	(SI)(DX*1), DX;AoQ;JCC	cy;MOVL	R13, 244(SP);LEAL	(AX)(AX*1), AX;Ap0;Lr;JNE	cw;MOVQ	·_consts+112(SB), DX;Aes;Cj;Lg;Ajs;AnG;Any;Es;JLS	dd;Anw;Cg;MOVQ	(DI)(SI*1), BX;Ajj;Aeb;CMPQ	BX, DI;AaI;Nq;Wt;Eb;Aak;Aq;Aj;Ar;Ds;Hc;Oy;JMP	cx;cw:;MOVQ	·_consts+96(SB), DX;Aes;Cj;Lg;Ajs;AnG;Any;Es;JLS	db;Anw;Cg;MOVQ	(DI)(SI*1), DX;Ajj;AuO;CMPQ	DX, DI;JNE	da;Lz;Kk;Eb;Aak;Aq;Lf;Ar;Eh;Mt;Aac;Ai;Jj;Vj;cx:;Amp;Ah8;Anc;MOVL	556(SP), R8;Abe;Us;Abo;Zj;Zh;Ze;AbF;Wt;Af2;Wk;cy:;MOVL	328(SP), R13;Aj3;JLS	cz;SUBL	R13, AX;AjO;Cc;JEQ	cz;MOVL	BX, 324(SP);MOVQ	SI, 632(SP);MOVQ	DI, 576(SP);LEAL	(BX)(R13*2), CX;LEAL	(BX)(R13*2), BX;LEAL	2(BX), BX;Nn;Ab;Ah;An;Ba;Cv;Mc;Us;MOVL	324(SP), BX;MOVQ	632(SP), SI;MOVQ	576(SP), DI;Abo;Wk;Zj;Zh;Ze;MOVL	328(SP), R13;AbF;cz:;LEAL	68(CX), AX;AjA;LEAL	(BX)(R13*2), R13;Hh;MOVW	AX, (SI)(R13*1);MOVL	BX, (SI)(R8*1);INCL	(SI)(R10*1);Qq;Op;Afz;Zi;d0:;Ef;JEQ	d2;ADDL	$14, R12;Ax8;CMPL	R12, $65535;JEQ	d1;ApK;Ax5;CMPL	CX, R12;JCS	cm;Qo;Wo;Sk;Aei;Qv;Uk;Abl;Ya;d1:;Qo;Wo;Sk;Aei;Qv;Uk;Abl;Ya;d2:;Qo;Wo;Sk;Aei;Qv;Uk;Abl;d3:;Ah7;Aaz;MOVQ	592(SP), R9;MOVL	(SI)(R9*1), DX;CMPL	DX, R8;JHI	bi;JMP	ax;d4:;Uf;Adp;Adu;Agq;Sr;Dt;Ams;Amr;AaE;d5:;Uf;Adp;Adu;Agq;Sr;Dt;Ams;Amr;AaE;d6:;Adz;Mj;Jn;Ib;Mi;AdG;Mr;Kj;JMP	d8;d7:;Adz;Mj;Jn;Ib;Mi;AdG;Mr;Kj;Ak;d8:;Acq;AwH;Aau;JHI	ah;d9:;AtL;MOVQ	(R8)(AX*1), CX;AfX;MOVQ	(R8)(DX*1), BX;MOVQ	BX, (R8)(AX*1);MOVQ	CX, (R8)(DX*1);LEAL	20(R12), AX;MOVL	(R8)(AX*1), CX;LEAL	8(R12), DX;MOVL	(R8)(DX*1), BX;MOVL	BX, (R8)(AX*1);MOVL	CX, (R8)(DX*1);Ab;Zx;Al5;MOVL	552(SP), R11;MOVL	76(SP), R12;Asi;MOVL	288(SP), R13;JMP	ae;da:;Cp;Fc;Ag;Af;db:;Ae;dc:;Vg;Fc;Ag;Af;dd:;Ae;de:;Qq;Ai3;Abo;df:;MOVL	AX, 252(SP);Lg;Aod;JGE	dg;MOVL	R10, 256(SP);Ab;Fc;Ah;Bh;Bf;Bg;Us;MOVL	432(SP), BX;Xa;Wk;MOVL	256(SP), R10;Zh;Ze;MOVL	488(SP), R13;AbF;AnF;MOVL	252(SP), AX;dg:;SHRL	$1, AX;LEAL	(AX)(R10*1), DX;LEAL	(BX)(DX*2), R8;Dj;AjB;Apf;JHI	dh;MOVL	DX, R10;dh:;Abm;SUBL	AX, R8;Ih;JHI	de;MOVL	428(SP), AX;Abo;MOVL	R10, 248(SP);di:;Adr;LEAL	(BX)(R10*2), DX;Ip;Ax6;AoQ;JNE	dj;Qq;Op;Afz;Zj;Zi;JMP	d0;dj:;SETCS	R13B;AqC;ADDL	R10, R13;Zj;MOVL	R13, 328(SP);JMP	cv;dk:;Qq;Mo;Zi;dl:;MOVL	BX, 196(SP);Lg;Aod;JGE	dm;MOVL	R10, 200(SP);Ab;Fc;Ah;Bh;Bf;Bg;MOVL	424(SP), CX;MOVL	196(SP), BX;Xa;Abo;Wk;MOVL	200(SP), R10;Zh;Ze;AbF;AnF;Au5;dm:;SHRL	$1, BX;LEAL	(BX)(R10*1), DX;LEAL	(CX)(DX*2), R13;Hh;Au4;CMPL	R13, AX;JHI	dn;MOVL	DX, R10;dn:;MOVL	196(SP), R13;SUBL	BX, R13;AgQ;JHI	dk;MOVL	420(SP), BX;Zi;MOVL	R10, 192(SP);do:;Hp;LEAL	(CX)(R10*2), DX;Ip;Ax6;AeK;JNE	dp;Us;Qq;Op;Afz;Zj;JMP	d0;dp:;SETCS	DL;Wd;ADDL	DX, R10;Mn;dq:;MOVL	BX, 320(SP);MOVL	420(SP), R10;LEAL	1(R10), DX;ADDL	$56, R15;MOVL	R15, 476(SP);MOVL	(SI)(R15*1), R15;Akj;JCC	dt;MOVL	DX, 188(SP);LEAL	(R10)(R10*1), R10;LEAL	2(R10), R10;Dh;JNE	dr;MOVQ	·_consts+112(SB), R15;Aox;Cj;Lg;Ajs;AnG;Any;Es;JLS	dy;Anw;Cg;MOVQ	(DI)(SI*1), CX;Ajj;Aeb;CMPQ	CX, DI;JNE	dx;Nq;Aak;Mn;Eb;Aq;Aj;Ar;Ds;Hc;Oy;JMP	ds;dr:;AxA;Aox;Cj;Lg;Ajs;AnG;Any;Es;JLS	dw;Anw;Cg;Auh;Ajj;AuO;CMPQ	R11, DI;JNE	dv;Lz;Aak;Fj;Qu;Eb;Aq;Lf;Ar;Eh;Mt;Aac;Ai;Jj;Vj;ds:;Amp;MOVL	188(SP), R9;Anc;MOVL	552(SP), R8;AhX;Abo;Wk;Zh;Ze;Zi;MOVL	BX, R10;Kk;Au5;Amk;dt:;CMPL	R10, BX;JLS	du;SUBL	BX, R10;ADDL	R10, R10;Ec;JEQ	du;MOVL	CX, 316(SP);MOVQ	SI, 624(SP);MOVQ	DI, 568(SP);LEAL	(CX)(BX*2), DX;LEAL	(CX)(BX*2), BX;LEAL	2(BX), BX;Ab;Mm;AiV;Ah;An;Ba;Cv;Mc;Au5;MOVL	316(SP), CX;Amk;MOVQ	624(SP), SI;MOVQ	568(SP), DI;Abo;Wk;Zh;Ze;Zi;du:;LEAL	(CX)(BX*2), DX;Ip;MOVW	AX, (SI)(DX*1);MOVL	CX, (SI)(R8*1);INCL	(SI)(R13*1);Us;Qq;Op;Afz;Zj;AbF;JMP	d0;dv:;Hw;Fc;Ag;Af;dw:;Ae;dx:;Dg;Fc;Ag;Af;dy:;Ae;dz:;ADDL	$8, R12;Qo;e0:;Cz;Ct;JGE	e1;MOVL	R15, 180(SP);MOVL	R12, 264(SP);Ab;Ah;Bh;Bf;Bg;MOVL	488(SP), CX;Qq;Xa;MOVL	276(SP), DI;MOVL	484(SP), R8;AmM;Ml;MOVL	156(SP), R11;MOVL	264(SP), R12;Uk;MOVL	180(SP), R15;Cr;e1:;AfW;AjA;Aj2;JEQ	e2;Vv;JNE	dz;Qo;Sk;AmU;Abl;Ad;Op;JMP	e3;e2:;Sk;AfA;AmU;MOVL	156(SP), AX;Ad;Op;Acy;e3:;AfR;Gt;Acy;e4:;MOVL	R10, 336(SP);MOVL	R15, 384(SP);DECQ	R13;TESTQ	R13, R13;JGE	e5;Ab;MOVQ	R13, BX;Ah;Bh;Bf;Bg;Wo;Qq;Op;Xa;MOVL	232(SP), DI;MOVL	488(SP), R8;MOVL	368(SP), R9;MOVL	336(SP), R10;Amg;Wm;Amo;MOVQ	AX, R13;Qo;e5:;Mv;JEQ	ea;LEAL	(BX)(R15*8), AX;LEAL	-84(AX), AX;Jp;AjA;MOVL	AX, 472(SP);Cu;e6:;AjL;Wo;e7:;DECQ	R13;TESTQ	R13, R13;JGE	e8;MOVL	R15, 176(SP);AtB;Ab;MOVQ	R13, BX;Ah;Bh;Bf;Bg;Qq;Op;Xa;MOVL	232(SP), DI;MOVL	488(SP), R8;MOVL	368(SP), R9;MOVL	336(SP), R10;Abn;Wm;MOVL	176(SP), R15;MOVQ	AX, R13;Asv;e8:;Kx;Au1;Aj5;JEQ	e9;Vv;JNE	e6;Qo;Wo;Amg;Amo;AcE;e9:;Ts;Qo;Wo;Amg;Amo;ea:;INCL	R15;CMPL	R8, R15;JNE	e4;MOVL	292(SP), R15;CMPL	R10, R15;JHI	eb;Sk;AmV;MOVQ	R13, CX;Uk;JMP	e3;eb:;LEAQ	-1(R13), DX;Ab;By;MOVL	76(SP), BX;AfB;MOVL	160(SP), DI;Ah;An;Ba;Cv;AoE;Ab;Co;Nr;Qo;Wo;Op;Sk;Aei;Wm;Uk;Abl;Ya;ec:;Nx;ed:;Fa;If;JGE	ee;MOVL	R10, 164(SP);MOVL	R9, 388(SP);Ab;Du;Ah;Bh;Bf;Bg;Ah4;MOVL	84(SP), DX;MOVL	168(SP), BX;AbN;MOVL	388(SP), R9;MOVL	164(SP), R10;Aik;MOVL	228(SP), R12;Ady;Amt;Id;Ast;ee:;LEAL	3(R9), DI;Jq;Av9;Dq;JNE	ef;LEAL	2(R9), DI;Jq;Av9;Ao2;JEQ	eg;ef:;Agv;JNE	ec;Jx;JMP	bq;eg:;Fk;MOVWLZX	(R8)(R9*1), R10;JMP	bq;eh:;Bn;Aij;AbE;MOVL	DX, R9;Zp;ei:;MOVL	CX, 240(SP);Fa;If;JGE	ej;MOVL	R9, 376(SP);Ab;Du;Ah;Bh;Bf;Bg;Ame;Aih;AbN;MOVL	376(SP), R9;Ah0;Aik;MOVL	172(SP), R13;Abp;Id;Ast;ej:;SHRL	$1, CX;LEAL	(CX)(R9*1), DX;LEAL	(DX)(DX*1), DI;LEAL	(DI)(DI*2), DI;Avx;Ji;Ajz;AeN;JCS	eo;JLS	ek;Uz;JMP	eo;ek:;Avx;AkS;Ji;Awa;MOVB	R12B, 53(SP);ANDL	$127, R12;AoV;JCS	eo;MOVBLZX	53(SP), R15;MOVBQSX	R15B, R15;Mv;JGE	el;Abp;Uz;JMP	eo;el:;AoV;JLS	em;Abp;Uz;JMP	eo;em:;LEAL	(DI)(R10*1), R12;LEAL	2(R12), R12;Ji;Ajz;Lc;JEQ	en;Abp;Uz;JMP	eo;en:;Abp;eo:;MOVL	240(SP), R9;SUBL	CX, R9;Md;JHI	eh;MOVL	340(SP), CX;Dt;Aij;MOVL	DX, 396(SP);ep:;MOVL	396(SP), R13;LEAL	(R13)(R13*1), DX;LEAL	(DX)(DX*2), DX;LEAL	(R10)(DX*1), DI;Jq;Ajy;An1;CMPL	DI, BX;JCS	er;JLS	eq;Zp;Aih;Bn;Ady;MOVL	396(SP), R10;Atw;JMP	bg;eq:;LEAL	(R10)(DX*1), R10;Ap8;Gj;Ak2;ANDL	$127, R10;Akd;JCS	er;Zp;Aih;Bn;Ady;MOVL	396(SP), R10;Atw;JMP	bg;er:;LEAL	1(R13), R10;Zp;Aih;Bn;Ady;Atw;JMP	bg;es:;LEAL	20(R12), R13;MOVL	R13, 528(SP);JMP	eu;et:;MOVL	352(SP), AX;ADDL	$4, AX;Kx;AfX;Mr;MOVL	R10, R13;Kj;Eg;Kl;AiL;Ib;Jj;eu:;MOVL	R11, 204(SP);MOVL	R10, 352(SP);LEAQ	-1(SI), BX;Ct;JGE	ev;MOVQ	R8, 616(SP);Ab;Ah;Bh;Bf;Bg;Mj;Jn;MOVQ	616(SP), R8;Ib;MOVL	352(SP), R10;MOVL	204(SP), R11;Mr;AfG;Kj;Cr;ev:;MOVQ	592(SP), SI;MOVL	(R8)(SI*1), AX;ADDL	R10, AX;Jp;MOVL	532(SP), R9;MOVL	(R8)(R9*1), DI;ArO;Dq;JNE	ew;Agk;AgD;At;Kg;AuP;MOVQ	R8, 168(R12);MOVQ	48(R12), R8;Lu;JLS	f7;MOVQ	40(R12), R8;Au;MOVQ	(R8)(DI*1), BX;Ajk;AnR;CMPQ	BX, R8;JNE	f6;MOVL	AX, 108(SP);Aui;Hs;AhF;Vh;Aq;Aj;Ar;Ds;MOVQ	32(CX), R8;Pw;AfT;MOVL	108(SP), AX;JMP	ex;ew:;LEAL	-1(DI), R12;MOVL	R12, (R8)(R9*1);AsC;MOVL	(R8)(R12*1), R15;LEAL	(R15)(DI*4), R15;LEAL	-4(R15), R15;Hb;ArP;ex:;MOVL	R15, 348(SP);AnN;MOVQ	BX, 584(SP);AdN;Kk;MOVL	$70, DI;Ab;Ah;An;Ba;Cv;Mc;MOVL	536(SP), DX;Xa;MOVL	(SI)(DX*1), R8;LEAL	1(R8), R9;Asz;Adm;MOVL	544(SP), R12;AwM;Pe;JCS	ey;Ds;MOVL	DX, R11;MOVL	BX, AX;Pu;Gc;Auy;JMP	f1;ey:;LEAL	(R11)(R11*1), DI;AgW;CMOVLCS	DI, R9;CMPL	R9, $8;Wg;CMOVLHI	R9, CX;MOVL	CX, 224(SP);Uu;An4;Lr;JNE	ez;Axv;Fs;Cj;MOVQ	584(SP), R8;Dr;Ab;Ea;Dz;Ez;JLS	f5;Dy;Cg;Ms;AbQ;Tb;Lv;JNE	f4;Nq;No;Eb;Aq;Aj;Ar;Ds;Hc;Oy;JMP	f0;ez:;AxB;Fs;Cj;MOVQ	584(SP), R8;Dr;Ab;Ea;Dz;Ez;JLS	f3;Dy;Cg;Ms;AbQ;AnS;Od;JNE	f2;MOVQ	(SI), R8;Go;Eb;Aq;CALL	R8;Ar;Eh;Mt;Aac;Ai;Jj;Vj;f0:;Asz;MOVL	224(SP), R11;AwX;AsB;MOVL	(SI)(R11*1), R9;LEAL	1(R9), R12;f1:;MOVL	544(SP), R8;MOVL	AX, (SI)(R8*1);MOVL	R12, (SI)(R11*1);LEAL	(AX)(R9*4), R9;Fk;MOVL	348(SP), R12;MOVL	R12, (SI)(R9*1);Afv;Kd;MOVL	548(SP), R12;ArT;Ao1;JHI	et;Ib;Mr;Kj;Eg;Jj;Yb;f2:;Gd;Dl;Ag;Af;f3:;Ae;f4:;Gd;Ag;Af;f5:;Ae;f6:;Vg;Dl;Ag;Af;f7:;Ae;f8:;Mj;Jn;Mi;Ang;Ib;f9:;Fa;If;JGE	fa;MOVL	R15, 408(SP);Ab;Du;Ah;Bh;Bf;Bg;Mj;Jn;MOVL	96(SP), BX;MOVL	520(SP), DI;AbN;Ib;Mi;AdG;Mr;MOVL	356(SP), R13;MOVL	408(SP), R15;Id;MOVL	208(SP), AX;fa:;Ao2;JEQ	fl;AvI;AkR;Fr;Ax4;ApC;LEAL	4(DX), DX;Ip;AuY;AvJ;AvL;Acf;JHI	fk;JCS	fj;AvI;LEAL	2(CX), CX;Fr;Ax4;ApC;LEAL	2(DX), DX;Ip;AuY;Acf;JHI	fi;JCS	fh;Fk;Aeh;Gj;Aeg;Ake;JHI	fg;JCS	ff;AvJ;LEAL	6(R9), R9;Fk;Aeh;ANDL	$32767, R9;AvL;LEAL	6(R10), R10;Gj;Aeg;ANDL	$32767, R10;Ake;JHI	fe;JCS	fd;LEAL	8(R15), R9;CMPL	AX, R9;JNE	f8;MOVL	524(SP), AX;Mj;Jn;Ib;Mi;Kj;fb:;LEAL	66(BX), DI;Ajy;ADDL	$66, R13;An0;AoZ;JLS	fc;Atf;Adz;Acu;fc:;JCS	es;Pl;Ab;By;AfB;AiO;AdN;Ah;An;Ba;Cv;AoE;Ab;Ant;Bu;Adz;Mj;Jn;Ib;Mi;AdG;Mr;Kj;JMP	d8;fd:;Mj;Jn;Ib;Mi;Kj;Bj;fe:;Mj;Jn;Ib;Mi;JMP	fl;ff:;Mj;Jn;Ib;Mi;Kj;Bj;fg:;Mj;Jn;Ib;Mi;JMP	fl;fh:;Mj;Jn;Ib;Mi;Kj;Bj;fi:;Mj;Jn;Ib;Mi;JMP	fl;fj:;Mj;Jn;Ib;Mi;Kj;Bj;fk:;Mj;Jn;Ib;Mi;fl:;MOVL	524(SP), AX;LEAL	(BX)(AX*8), R13;LEAL	-8(R13), R13;Adz;Kj;Qe;fm:;Cp;Dl;Ag;Af;fn:;Ae;fo:;Aak;Fc;Ag;Af;fp:;Ae;Rf

TEXT ·Fn30(SB), $488-28
Pd;Pc;Ow;Ox;Af5;Fm;Hx;Of;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Hv;Ab;a0:;Aad;LEAL	7(DI), R10;MOVBLZX	(R10)(R9*1), R10;Hm;JNE	af;AaO;Ik;Ec;JNE	af;Ly;Yw;Db;Ry;Jx;Acs;a1:;Ad5;Gh;By;Fb;Kx;Ah;An;Ba;Ey;Dc;Cx;El;Dd;Ew;Ex;Cc;JEQ	a2;Cp;Dv;Ly;De;Dw;Cn;Cl;Acs;a2:;LEAL	-38(CX), R8;CMPL	R8, $24;JHI	a4;Ann;Ut;AnO;Yl;SHLL	CX, R9;TESTL	$23068685, R9;JEQ	a3;Cn;Dv;AiL;De;Dw;Cp;Cl;Acs;a3:;Kk;a4:;Zu;ADDL	$-124, CX;JNE	a5;Cp;Cn;Dv;Ux;De;Dw;Cl;Acs;a5:;AeB;JNE	a6;Np;LEAL	21(R8), R9;AaU;Ef;JEQ	a7;Cp;Cn;Li;MOVL	$125, R10;De;Dw;Cl;Acs;a6:;CMPL	R8, $93;JNE	a8;Np;LEAL	22(R8), R9;MOVBLZX	(R9)(SI*1), R9;Ef;JEQ	a7;Cp;Cn;Li;MOVL	$93, R10;De;Dw;Cl;Acs;a7:;Cn;Jy;MOVW	$7, (SI)(CX*1);Je;a8:;Ib;LEAL	4(R9), R10;MOVW	$7, (SI)(R10*1);ADDL	$-92, R8;JNE	b8;LEAL	12(R9), R8;Fs;Cj;Kg;Ad7;MOVQ	48(DX), R8;Ez;JLS	w2;MOVQ	40(DX), R8;Cg;Anq;AbQ;Ao;Bc;JNE	w1;Nq;Cp;Anf;Eb;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	w0;Gk;Lq;Sy;Sz;Vl;Es;JNE	vz;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;Ao9;JNE	a9;Nt;Fx;Je;a9:;Rp;JNE	aa;Nt;Fx;Je;aa:;Aax;JNE	ab;Cd;Dn;ab:;Cm;LEAL	24(BX), R8;Fs;Cj;Aqo;Ea;Dz;Ez;JLS	vy;Dy;Cg;Ms;Ns;Ajr;Ii;JNE	vx;Al;Av;Aj;Aw;Ds;Pw;Cc;JNE	c0;MOVQ	32(CX), R9;Ic;Al2;Dg;Cn;Dv;De;Cl;ac:;Ec;JNE	ad;Le;JMP	ae;ad:;Gh;By;Fb;Qu;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Dv;ae:;Er;JEQ	af;LEAL	21(DI), R10;Ik;Hm;JNE	af;LEAL	13(DI), R10;Ik;Ec;JEQ	b7;af:;LEAL	17(DI), R10;Ik;Hm;JNE	ah;AaO;Ik;Ec;JNE	ah;Ly;Yw;CMPL	R11, $35;JNE	ah;LEAL	12(CX), SI;ADDQ	SI, R9;Gp;Dr;Ea;Dz;Iu;JLS	vw;Dy;Gs;Axf;Qz;AuN;CMPQ	R11, R8;JNE	vv;Ad5;AdP;Cq;Fj;Av;Ce;Aw;Ab;Bx;Cm;AeX;Xl;Lk;Gf;Gr;Acn;JLS	vu;Gq;Lq;AdQ;Ad1;AbT;Lu;JNE	vt;Anh;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Cw;Apa;JEQ	ag;Cn;Dv;Dw;De;Cl;Act;ag:;Ui;Fs;Cj;Kg;Ea;Dz;Ez;JLS	vs;Dy;Cg;Ms;Ns;Di;Lv;JNE	vr;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Afj;Cw;AoJ;JNE	b6;Cn;Dv;Dw;De;Cl;ah:;LEAL	18(DI), R10;Ik;Hm;JNE	ai;AaO;Ik;Ec;JNE	ai;Ly;Yw;Pt;ADDL	$-33, R11;JEQ	b5;Hn;JEQ	ai;AgP;JEQ	b5;CMPL	R12, $61;JEQ	b5;ai:;LEAL	6(DI), R10;Ik;Hm;JNE	al;Sp;AnQ;AhV;Ec;JNE	aj;Aa;JMP	ak;aj:;Gh;By;Fb;Qu;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Dv;Su;Fi;ak:;Ga;JNE	b4;LEAL	24(CX), R10;AjT;Gp;Dr;Ea;Dz;Iu;JLS	vq;Dy;Gs;AdR;Qz;AnR;Ag0;JNE	vp;Cq;Fj;Av;Ce;Aw;Ds;Hc;Pw;Cc;JNE	b3;Oz;Yx;CMPL	R8, $59;JEQ	b2;CMPL	R8, $38;JEQ	b1;Dg;Cn;Dv;Dw;De;Cl;al:;LEAL	2(DI), R10;Ik;Ec;JNE	am;LEAL	1(DI), R10;Ik;Hm;JNE	an;am:;Ag7;Al2;Ec;JEQ	an;Ap5;Avq;Avp;ADDL	$-27, R10;Gj;Ik;Ec;JNE	an;AaO;Ik;Ec;JEQ	b0;an:;Ap7;Ik;Hm;AcK;Ag7;Yw;Db;JEQ	ao;MOVL	R10, 348(SP);LEAL	4(BX), DX;IMUL3L	$28, R11, BX;ADDL	(R9)(DX*1), BX;MOVL	BX, 224(SP);Gh;By;ADDL	$-28, BX;Ah;An;Ba;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn32(SB);Dc;Cx;El;Ex;Cc;JNE	ax;Cp;Cn;Dv;Dw;De;Cl;ao:;LEAL	3(DI), R10;Ik;Hm;Qi;Ag7;Al2;Ec;JEQ	ap;Ap5;Avq;Avp;ADDL	$-27, R10;Gj;Ik;Hm;Qi;AaO;Ik;Ec;JEQ	aw;ap:;AiS;Pm;To;JNE	aq;Ag5;Pm;Er;JNE	aq;AeX;MOVL	(R9)(SI*1), SI;Er;JNE	at;aq:;LEAL	9(DI), SI;Pm;To;AcN;LEAL	13(DI), SI;Aqv;Ec;AcN;AdP;Ly;Ad5;Yw;Db;JNE	ar;Aa;JMP	as;ar:;Gh;By;Fb;Kx;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Dv;Ic;Su;Lh;as:;Ga;JEQ	eo;AaP;Uv;JMP	ek;at:;LEAL	4(BX), R10;IMUL3L	$28, SI, SI;Zt;MOVQ	R11, 424(SP);MOVL	(R9)(R11*1), R12;ADDL	(R9)(R10*1), SI;MOVL	SI, 300(SP);Lc;JNE	au;Aa;JMP	av;au:;Gh;By;Fb;AiZ;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Aut;Su;Ps;av:;Ga;JEQ	cu;Ag8;Abv;Tt;aw:;Gh;By;MOVL	$3, DI;MOVL	$4, SI;Ah;An;Ba;Cv;Ek;CALL Fn31(SB);Ei;Cx;Ex;Kk;Lo;Cp;Dn;ax:;Ar8;LEAL	-12(R8), R9;Fk;AhV;Ec;JEQ	ay;MOVQ	R9, 424(SP);LEAL	-8(R10), R8;Dj;MOVQ	(SI)(R8*1), DI;MOVLQSX	DI, CX;Da;SHLL	CX, SI;Kg;Ad7;Avf;Aub;Aaj;SHRQ	$5, R8;Ann;LEAQ	(R8)(SI*1), CX;Cp;Mn;Ah;An;Ba;Cv;AjZ;Ab;Co;MOVL	224(SP), DX;LEAL	-8(DX), R8;Dj;Cw;MOVQ	$0, (SI)(R8*1);Oz;MOVL	$0, (SI)(R8*1);Nt;Ar8;ay:;LEAL	-24(R8), R9;Fk;AwO;Ec;JEQ	az;MOVQ	R9, 424(SP);LEAL	-8(R10), R8;Dj;MOVQ	(SI)(R8*1), DI;MOVLQSX	DI, CX;Da;SHLL	CX, SI;Kg;Ad7;Avf;Aub;Aaj;SHRQ	$5, R8;Ann;LEAQ	(R8)(SI*1), CX;Cp;Mn;Ah;An;Ba;Cv;AjZ;Cx;El;Ar8;ADDL	$-20, R8;Dj;Ex;MOVQ	$0, (SI)(R8*1);Oz;MOVL	$0, (SI)(R8*1);az:;Cn;Jy;MOVW	$4, (SI)(CX*1);MOVL	348(SP), CX;DECL	(SI)(CX*1);Je;b0:;Gh;By;MOVL	$2, DI;Da;Ah;An;Ba;Cv;Ek;CALL Fn31(SB);Ei;Cx;Ex;Kk;Lo;Cp;Dn;b1:;Dg;Cn;Dw;De;JMP	b4;b2:;Dg;Cn;Dw;De;JMP	b4;b3:;Dg;Cn;Dw;De;b4:;Jy;MOVW	$6, (R9)(CX*1);Nt;Dl;Je;b5:;LEAL	4(CX), SI;Ag8;LEAQ	(R9)(DI*1), R11;Dr;CMPL	R12, $33;MOVL	$20, R13;MOVL	$19, R15;CMOVLEQ	R15, R13;CMPL	R12, $35;MOVL	$18, R12;CMOVLEQ	R12, R13;MOVW	R13, (R9)(SI*1);MOVLQSX	(R11), SI;Ea;Dz;Ez;JLS	co;Dy;Cg;Ms;Ns;Di;Lv;JNE	cn;Ad5;Abv;Cq;Fj;As;Av;Ce;Aw;Cm;ApU;Ab;Aeq;Cj;Gf;Gr;Es;JLS	cm;Gq;Cg;La;Hd;Ta;Ez;JNE	cl;Al;Av;Aj;Aw;Ab;Bx;Cw;Mz;b6:;Ky;AeW;MOVW	$17, (SI)(R8*1);Sl;Fs;Cj;Kg;Ea;Dz;Ez;JLS	c3;Dy;Cg;Ms;Ns;Ao;Lv;JNE	c2;Al;No;Av;Aj;Aw;Ds;MOVQ	168(CX), R8;Lp;Dl;Je;b7:;Jy;MOVW	$7, (R9)(CX*1);Nt;Dl;Je;b8:;Akn;JNE	b9;LEAL	12(R9), R8;Fs;Cj;Kg;Ad7;MOVQ	48(DX), R8;Ez;JLS	bz;MOVQ	40(DX), R8;Cg;Anq;AbQ;Ao;Bc;Rz;Nq;Cp;Anf;Eb;Av;Aj;Aw;Ab;Bx;Cm;AeX;Xl;Lk;Gf;Gr;Acn;JLS	bx;Gq;Lq;AdQ;Ad1;AbT;Lu;JNE	bw;AdP;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Cw;Ape;JEQ	bf;Ov;Ap2;MOVL	R9, 344(SP);Acv;b9:;Cp;Cd;Lo;ba:;Hl;Ab6;Ut;Anm;Jv;bb:;Ov;Fx;AfD;bc:;Cz;Ct;JGE	bd;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Ov;AfD;Cr;Ab;bd:;Gu;Cj;Ku;Ju;Kn;My;JLS	bv;Km;Cg;Ajb;AnB;Tb;Jd;JNE	bu;Al;Ap;Av;Aj;Aw;Ds;Hc;Oy;Cc;JNE	be;Sl;Fs;Cj;Lg;Ad3;AdZ;Es;JLS	bt;AdY;Cg;Ai8;Hd;Di;Bc;JNE	bs;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;Ape;JNE	bb;Fx;JMP	bf;be:;Dg;Fc;Dd;bf:;Ov;Ap2;Gu;Cj;Ku;Ju;Kn;My;JLS	br;Km;Cg;Ajb;AnB;Tb;Jd;JNE	bq;MOVL	R9, 344(SP);Al;Ap;Av;Aj;Aw;Ds;Qy;Cc;JEQ	bg;Dg;As;Dw;Dn;bg:;Aun;Oz;AlQ;Apk;JEQ	bh;Dg;JMP	bi;bh:;Aml;Be;At;Fa;Agj;Anx;Rt;JLS	bp;Anv;Au;Af8;Xd;Di;Bc;JNE	bo;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Do;Bu;Oz;AlQ;bi:;Ef;JNE	bj;Hy;JMP	bk;bj:;Pl;By;Fb;AbE;Ah;An;Ba;Ey;Dc;Cx;Auo;AdU;Cc;Aen;Il;Cp;bk:;Cs;JEQ	bl;Cd;Dw;Dn;bl:;Ui;AgD;At;Fa;Ge;Gl;Rt;JLS	bn;Gk;Au;Ajd;Xd;Tb;Ph;JNE	bm;Al;Cm;Av;Aj;Aw;Ds;AbJ;MOVL	AX, DX;Dg;Mm;Dn;bm:;Ff;Ag;Af;bn:;Ae;bo:;Ag;Af;bp:;Ae;bq:;Hw;Ag;Af;br:;Ae;bs:;Ag;Af;bt:;Ae;bu:;Hw;Ag;Af;bv:;Ae;bw:;Ff;Fc;Ag;Af;bx:;Ae;by:;Ag;Af;bz:;Ae;c0:;Dg;As;Lo;Dn;c1:;Cp;Cd;Lo;Dn;c2:;Gd;Ag;Af;c3:;Ae;c4:;Cq;Cm;As;Av;Ce;Aw;Ab;Bx;Cw;c5:;Cz;Ct;JGE	c6;AuD;Ah;Bh;Bf;Bg;Auu;Cr;Ab;c6:;Fi;Wh;Gv;ADDL	$-33, DI;JEQ	c7;Hz;JEQ	c8;Vr;JEQ	c7;Aci;JNE	c8;c7:;Nj;Aha;Ll;Ay;Hl;Hk;Od;JLS	ck;Hj;Kq;AdS;Agh;Di;He;JEQ	c4;JMP	cj;c8:;Cs;JNE	c9;Aa;JMP	ca;c9:;Ee;By;Fb;Ss;Ah;An;Ba;Ey;Dc;Cx;AdX;Ex;Cc;Mu;Kv;Cp;Su;Fi;ca:;Ga;JNE	cd;cb:;MOVL	(CX)(SI*1), DX;CMPL	DX, $125;SETEQ	DL;MOVBLZX	DL, CX;Lo;Dn;cc:;Dl;Ai;Jj;cd:;Cz;Ct;JGE	ce;AuD;Ah;Bh;Bf;Bg;Auu;Fi;Cr;Ab;ce:;Nj;Aha;Ll;Ay;Hl;Hk;Od;JLS	ci;Hj;Kq;AdS;Agh;Di;He;JNE	ch;Cq;Cm;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	cf;As;JMP	cg;cf:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;cg:;Dh;JNE	cc;Ai;Dl;Jj;JMP	cb;ch:;Fd;Ag;Af;ci:;Ae;cj:;Fd;Ag;Af;ck:;Ae;cl:;Ff;Du;Ag;Af;cm:;Ae;cn:;Gd;Ag;Af;co:;Ae;cp:;Cn;Nj;Aut;De;Dw;Ps;cq:;AaQ;Ct;JGE	cr;Ad8;Ah;Bh;Bf;Bg;Cn;Ps;Nj;Agd;Aut;Cr;Ab;cr:;LEAQ	(R9)(DI*1), R8;Ll;Ay;Hl;Hk;Od;JLS	ei;Hj;Kq;AdS;Agh;Di;He;JNE	eh;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	cs;As;Ru;cs:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;ct:;Dh;JNE	cp;Cn;MOVQ	DI, R11;Dw;De;Ps;cu:;LEAL	4(CX), R10;MOVW	$0, (R9)(R10*1);MOVL	(R9)(R11*1), R10;LEAL	-34(R10), R12;LEAL	-28(SI), R13;Hh;AfY;Lx;AbC;Sq;MOVQ	$288230376151711777, R11;SHRQ	CX, R11;CMPL	R12, $59;SETCS	R12B;MOVBLZX	R12B, R12;ANDL	R11, R12;MOVB	R12B, (R9)(R13*1);Akc;JEQ	cv;CMPL	R10, $34;JNE	cw;cv:;AkU;Be;At;Dr;Ea;Dz;Lu;JLS	eg;Dy;Au;Af7;Ajk;Vk;Od;JNE	ef;MOVL	R10, 220(SP);Ai9;Ia;As;Vh;Av;Ce;Aw;Ab;Aad;Fm;Fi;AhV;Lj;Du;Ps;MOVL	220(SP), CX;JMP	cx;cw:;As;cx:;MOVL	CX, 216(SP);LEAL	-24(SI), R11;MOVL	R11, 212(SP);Ec;JEQ	cy;LEAL	-16(SI), R12;AtE;LEAL	-20(SI), R13;AtH;Ld;JMP	dn;cy:;Ld;cz:;MOVL	DI, 280(SP);Am1;MOVQ	R10, 416(SP);LEAL	-20(SI), R12;Ji;MOVL	(R9)(R12*1), R13;LEAL	1(R13), R15;LEAL	-16(SI), R11;Jh;MOVQ	R11, 408(SP);MOVL	(R9)(R11*1), R11;Al2;Akf;JCC	d9;MOVQ	R12, 400(SP);MOVL	R15, 204(SP);AgB;CMPL	R15, R11;CMOVLCS	R11, R15;CMPL	R15, $8;MOVL	$8, R11;CMOVLHI	R15, R11;MOVL	R11, 72(SP);Ec;JEQ	d5;MOVL	R10, 292(SP);LEAL	-8(R10), R13;Hh;MOVQ	(R9)(R13*1), R13;MOVQ	R13, 352(SP);MOVLQSX	R13, R15;AnM;Da;SHLL	CX, SI;MOVLQSX	SI, R15;MOVQ	R15, 392(SP);MOVLQSX	R11, CX;ADDQ	R15, CX;Ap6;SHRQ	$5, R13;MOVQ	R13, 384(SP);MOVLQSX	R13, DI;ADDQ	R15, DI;MOVQ	DI, 376(SP);Vn;Avf;MOVL	R10, 156(SP);Acf;MOVL	$-1, R13;CMOVLCS	R13, DX;CMPL	DX, SI;Ank;CMOVLHI	DX, SI;AoZ;CMOVLCS	DI, R13;CMPL	R13, $32768;JLS	d0;ADDL	$65539, R13;SHRL	$16, R13;DECL	R13;ADDL	$65539, SI;SHRL	$16, SI;Acp;Hh;LEAQ	(R13)(R13*1), R13;LEAQ	1(R13), R13;Fw;AeY;Ae0;BSRQ	R13, R13;ADDQ	$-32, R13;NEGQ	R13;ADDL	$-32, R13;NEGL	R13;Hh;Lp;Zy;Zx;Ub;An8;Aex;Ab4;Aek;Ab1;AbY;Mp;Da;An9;Apn;JEQ	d4;JMP	d2;d0:;Acp;Fw;AeY;Ae0;Aex;Ab4;Aek;Er;JNE	d1;Lp;JMP	d2;d1:;DECL	R13;Ab1;AbY;Fw;Lp;Mp;Zx;Ub;An8;Am4;AeY;Ae0;Aex;Ab4;Aek;Ab1;AbY;Mp;Da;An9;AoY;JEQ	d4;d2:;Aqn;Ge;MOVQ	DX, BX;MOVQ	352(SP), CX;Ah;An;Ba;AjY;Dc;Cx;El;Ex;Cc;JEQ	d3;MOVLQSX	AX, R8;MOVQ	392(SP), R9;AjU;MOVQ	R8, 392(SP);Abs;MOVQ	384(SP), R10;AgX;CMOVLCS	R9, R10;Ec;JEQ	dj;MOVQ	SI, 472(SP);MOVL	R10, 164(SP);Ja;MOVL	292(SP), R12;JMP	dk;d3:;AuQ;Arr;Cp;MOVQ	400(SP), DI;MOVL	72(SP), R11;Dw;Le;De;Wz;JMP	di;d4:;MOVLQSX	R10, SI;Aox;JMP	dh;d5:;MOVL	R13, 168(SP);Gh;By;LEAL	16(R11), BX;MOVL	$4, CX;Ah;An;Ba;AjY;Dc;Cx;El;Aga;Cc;JNE	d6;AuQ;Arr;Abs;Hy;JMP	d7;d6:;LEAL	8(AX), R8;Abs;AdO;SHLQ	$5, R10;ORQ	$4, R10;Axm;LEAL	16(AX), R8;d7:;MOVL	204(SP), AX;MOVL	168(SP), CX;d8:;MOVQ	408(SP), R11;Aw5;MOVQ	416(SP), R11;Aw2;Lj;Wz;MOVQ	400(SP), R12;Dw;AfT;Ux;Ato;Aaj;Ab;Ah3;Ps;MOVL	280(SP), DI;d9:;MOVL	R15, (R9)(R12*1);ADDL	R13, R10;Gj;MOVB	$0, (R9)(R10*1);Dh;JEQ	da;AwJ;AoR;JEQ	db;da:;BTL	$0, DI;JCC	dd;Cd;Rd;Dn;db:;LEAL	8(DX), R10;AjT;Gp;Dr;Ea;Dz;Iu;JLS	dg;Dy;Gs;AdR;AnC;Di;He;JNE	df;AbI;Ia;As;Rc;Av;Ce;Aw;Ab;Bu;MOVL	280(SP), DI;BTL	$0, DI;JCS	dc;Aad;Eg;Ps;JMP	dd;dc:;Cd;Dw;Dn;dd:;LEAL	-20(SI), DX;Ip;MOVL	(R9)(DX*1), DI;Dq;JNE	de;Iq;Dl;Pi;de:;MOVQ	DX, 424(SP);Ad8;MOVQ	R8, 368(SP);MOVL	212(SP), DX;Ip;MOVL	(R9)(DX*1), BX;As;Ah;An;Ba;Cv;CALL ·gcasmH2(SB);MOVQ	424(SP), DX;AbL;MOVL	$0, (SI)(DX*1);Ab;As;MOVQ	368(SP), R9;Dn;df:;Fd;Ag;Af;dg:;Ae;dh:;LEAL	-8(SI), R10;Gj;MOVQ	352(SP), R12;AjW;AbA;SHLQ	$5, R13;ORQ	R13, R12;MOVQ	R12, (R9)(R10*1);di:;MOVL	(R9)(DI*1), CX;LEAL	1(CX), R10;Nt;Vj;Aty;Af3;Ajp;AfV;JMP	d8;dj:;AcT;AnP;Cp;MOVL	156(SP), BX;MOVQ	376(SP), CX;MOVQ	352(SP), DI;Ah;An;Ba;Cv;AjZ;Ab;Aad;Fm;Wz;MOVQ	400(SP), DI;MOVL	72(SP), R11;MOVQ	392(SP), SI;JMP	dh;dk:;Cz;Ct;JGE	dl;MOVL	R11, 256(SP);Cp;Ah;Bh;Bf;Bg;Cx;MOVQ	472(SP), SI;MOVQ	392(SP), R8;Abs;MOVL	164(SP), R10;MOVL	256(SP), R11;MOVL	292(SP), R12;Cr;dl:;AvC;Hh;Av8;AvE;Hb;AvT;Acq;Hu;JHI	dk;JMP	dj;dm:;Ah3;Lj;Fc;Afw;Afq;Nh;Ux;Bw;Ad9;Dw;Ps;dn:;Atq;Dr;Hx;JGE	do;AuJ;Atv;Dl;Ah;Bh;Bf;Bg;Ah3;Lj;Wz;Ps;Pr;Auv;MOVL	284(SP), R10;Afw;Afq;Nh;Hv;Ab;do:;Dh;JNE	dr;Ec;JNE	dp;Jx;JMP	dq;dp:;Gh;By;Fb;Qu;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Ah3;Lj;Wz;Pr;Afw;Afq;Nh;MOVL	SI, R10;Ps;dq:;Ec;JNE	cz;AwJ;JMP	ds;dr:;AoR;JEQ	cz;Atz;ADDL	$-10, R10;JEQ	cz;CMPL	R10, $3;JEQ	cz;MOVL	R15, R10;ds:;CMPL	R10, $92;JNE	dt;AkU;Be;At;Dr;Ea;Dz;Lu;JLS	ee;Dy;Au;Af7;Ajk;Vk;Od;JNE	ed;Ai9;Ia;As;Vh;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;Cs;JEQ	e4;Lj;Fc;Afw;Afq;Nh;Ux;Ad9;Dw;dt:;Zw;Ai1;MOVL	(R9)(R15*1), SI;LEAL	1(SI), R13;Ji;MOVL	(R9)(R12*1), R11;MOVL	(R9)(DI*1), CX;CMPL	R11, R13;JCC	e3;MOVQ	DI, 416(SP);MOVQ	R15, 408(SP);MOVL	R13, 208(SP);MOVQ	R12, 400(SP);AgB;Aau;CMOVLCS	R11, R13;CMPL	R13, $8;MOVL	$8, R11;CMOVLHI	R13, R11;MOVL	R11, 76(SP);Dh;JEQ	dz;MOVL	CX, 296(SP);LEAL	-8(CX), SI;Fw;MOVQ	(R9)(SI*1), SI;MOVQ	SI, 360(SP);MOVLQSX	SI, R10;Ato;MOVQ	R10, CX;Bw;SHLL	CX, DI;MOVL	DI, 316(SP);MOVLQSX	DI, R10;MOVQ	R10, 392(SP);MOVLQSX	R11, CX;ADDQ	R10, CX;Ap6;SHRQ	$5, SI;MOVQ	SI, 384(SP);Aub;Aet;MOVQ	SI, 376(SP);Rk;SUBL	DI, R13;MOVL	R13, 152(SP);Acf;MOVL	$-1, R12;CMOVLCS	R12, DX;CMPL	DX, DI;CMOVLHI	DX, DI;MOVL	316(SP), R12;AoY;CMOVLCS	SI, R12;CMPL	R12, $32768;JLS	du;LEAL	65539(R12), SI;SHRL	$16, SI;Acp;ADDL	$65539, DI;SHRL	$16, DI;DECL	DI;Fw;AeY;Ae0;Jq;LEAQ	(DI)(DI*1), DI;LEAQ	1(DI), DI;Aex;Ab4;Aek;Ab1;AbY;Fw;Lp;Mp;Ub;An8;BSRQ	DI, SI;Ab4;Aek;Ab1;AbY;Mp;Da;An9;Apn;JEQ	dy;AcC;du:;LEAL	-1(DI), SI;Fw;AeY;Ae0;Aex;Ab4;Aek;Er;JNE	dv;Lp;AcC;dv:;LEAL	-1(R12), DI;Ab1;AbY;Fw;Lp;Mp;Ub;An8;AiS;AeY;Ae0;Aex;Ab4;Aek;Ab1;AbY;Mp;Da;An9;AoY;JEQ	dy;dw:;Aqn;Ge;MOVQ	DX, BX;MOVQ	360(SP), CX;Ah;An;Ba;AjY;Dc;Cx;El;Ex;Cc;JEQ	dx;MOVLQSX	AX, R8;MOVQ	392(SP), R9;AjU;MOVQ	R8, 392(SP);AfP;MOVQ	384(SP), R10;AgX;CMOVLCS	R9, R10;Ec;JEQ	ea;MOVQ	SI, 456(SP);MOVL	R10, 172(SP);Ja;MOVL	296(SP), R12;AaG;dx:;MOVQ	·_consts(SB), DI;MOVL	$48, (SI)(DI*1);Cp;AmK;Aus;Dw;De;Le;Wz;JMP	e9;dy:;MOVLQSX	R13, SI;Aet;JMP	e8;dz:;MOVL	SI, 268(SP);MOVL	R10, 272(SP);Gh;By;LEAL	16(R11), BX;MOVL	$4, CX;Ah;An;Ba;AjY;Dc;Cx;El;Aga;Cc;JNE	e0;AuQ;Arr;AfP;Hy;JMP	e1;e0:;LEAL	8(AX), R8;AfP;AdO;SHLQ	$5, R10;ORQ	$4, R10;Axm;LEAL	16(AX), R8;e1:;MOVL	208(SP), AX;MOVL	272(SP), CX;MOVL	268(SP), BX;e2:;MOVQ	400(SP), R11;Aw5;MOVQ	416(SP), R11;Aw2;Lj;Aus;Dw;Atf;MOVL	BX, SI;Ly;Ab;Wz;Ss;Aaj;e3:;MOVL	R13, (R9)(R15*1);ADDL	CX, SI;Fw;MOVB	R10B, (R9)(SI*1);LEAL	8(DX), SI;Gu;Cj;Ahc;Ko;Gr;Es;JLS	e7;Gq;Cg;La;Ajj;AbT;Lu;JNE	e6;Lz;Ia;As;Eb;Av;Lf;Aw;Ab;Co;Dd;Fq;Hi;Cs;Pj;JMP	e5;e4:;Ad9;Dw;Ps;JMP	dd;e5:;Ah3;Lj;Fc;Afw;Ad9;Bw;Dw;Ps;AcA;e6:;Ff;Fc;Ag;Af;e7:;Ae;e8:;LEAL	-8(SI), DI;Jq;MOVQ	360(SP), R10;AoA;Pt;SHLQ	$5, R12;ORQ	R12, R10;MOVQ	R10, (R9)(DI*1);e9:;MOVL	(R9)(R15*1), R10;MOVL	(R9)(BX*1), CX;ApQ;Nt;AfW;Mn;Vj;Af3;Ajp;AfV;JMP	e2;ea:;AcT;AnP;Cp;MOVL	152(SP), BX;MOVQ	376(SP), CX;MOVQ	360(SP), DI;Ah;An;Ba;Cv;AjZ;Ab;Aad;Fm;Wz;AmK;Aus;MOVQ	392(SP), SI;JMP	e8;eb:;Cz;Ct;JGE	ec;AtB;Cp;Ah;Bh;Bf;Bg;Cx;MOVQ	456(SP), SI;MOVQ	392(SP), R8;AfP;MOVL	172(SP), R10;Abn;MOVL	296(SP), R12;Cr;ec:;AvC;Hh;Av8;AvE;Hb;AvT;Acq;Hu;JHI	eb;AcE;ed:;Gd;Dl;Ag;Af;ee:;Ae;ef:;Gd;Dl;Ag;Af;eg:;Ae;eh:;Fd;Ag;Af;ei:;Ae;ej:;Cn;Dv;Ic;Ni;De;Dw;Cl;Lh;ek:;Dr;Hx;JGE	el;Ad8;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Lh;Dv;Agd;Ic;Ni;Hv;Ab;el:;MOVL	(R9)(R10*1), R12;AoU;JEQ	ev;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	vo;Dy;Gs;AbH;Qz;Vk;AeR;JNE	vn;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	em;As;JMP	en;em:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;en:;Dh;JNE	ej;Cn;Dv;Ic;Dw;De;Cl;Lh;eo:;Yw;AoS;JNE	vc;LEAL	14(DI), R11;Ae1;Db;AaJ;LEAL	12(DI), R11;Ae1;Db;JNE	r5;AaP;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	vm;Dy;Gs;AbH;Qz;Vk;AeR;JNE	vl;Uv;Cq;Fj;Cd;Av;Ce;Aw;Cm;Ap1;Ab;Aeq;Cj;Gf;Gr;Es;JLS	vk;Gq;Cg;La;Hd;Ajr;Ez;JNE	vj;Al;Av;Aj;Aw;Ds;Qy;Cc;JNE	eu;Aun;Oz;AlQ;ADDL	$-10, R9;JEQ	ep;CMPL	R9, $3;JNE	et;AfD;Be;At;Fa;Agj;Anx;Rt;JLS	vi;Anv;Au;Af8;Xd;Di;Bc;JNE	vh;Cq;Dg;Cm;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;AeC;JNE	eq;Iq;Aaj;MOVQ	SI, DI;Ak;ep:;AfD;Be;At;Fa;Agj;Anx;Rt;JLS	vg;Anv;Au;Af8;Xd;Di;Bc;JNE	vf;Cq;Dg;Cm;Cd;Av;Ce;Aw;Ab;Co;Cw;Dd;Ew;eq:;Dh;JNE	er;As;Bj;er:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;es:;Dh;JEQ	vb;JMP	v7;et:;Dg;As;Dw;Dn;eu:;Dg;As;Dw;Dn;ev:;LEAL	25(DI), R11;Ae1;Db;JNE	f2;AaP;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	v6;Dy;Gs;AbH;Qz;Vk;AeR;JNE	v5;Uv;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	ew;As;JMP	ex;ew:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;ex:;Dh;JNE	ey;Cn;Dv;Ic;Dw;De;Cl;Lh;JMP	f2;ey:;Cz;Ct;JGE	ez;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Cr;Ab;ez:;Ui;Fs;Cj;Ay;Hl;Hk;Ii;JLS	v4;Hj;Cg;Sx;Pa;Di;He;JNE	v3;Cq;Cm;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	f0;As;JMP	f1;f0:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;f1:;Dh;JNE	ey;Cn;Dv;Ic;Dw;De;Cl;Lh;f2:;Yw;CMPL	R11, $45;JNE	fh;AaP;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	v2;Dy;Gs;AbH;Qz;Vk;AeR;JNE	v1;Uv;Cq;Fj;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Aca;JLS	f3;Acb;Ags;Il;Yc;f3:;AdK;Aoc;Ly;Avc;AoA;Agl;Aow;AaU;An7;ORL	R9, R10;Avz;Awe;Aew;Agu;Aao;f4:;AtQ;Cw;Cs;JEQ	fa;JMP	f6;f5:;Aft;f6:;Cz;Ct;JGE	f7;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Aft;Cr;Ab;f7:;AfD;Gu;Cj;Ku;Ju;Kn;My;JLS	v0;Km;Cg;Ajb;AnB;Di;Jd;JNE	uz;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Aca;JLS	f8;Acb;Ags;Il;JMP	f9;f8:;AdK;Aoc;AuR;ADDL	R10, R9;AaU;An7;Zt;SHRL	$3, R11;ANDL	$31, R11;ORL	R9, R11;LEAL	(R10)(R11*1), R9;Awe;Aew;Agu;Aao;f9:;Cw;Cs;JNE	f5;Aft;fa:;Ew;Dh;JNE	fb;Cs;MOVL	$0, CX;JMP	fc;fb:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Aft;Cs;Cp;Go;Dd;fc:;Xx;Dh;JNE	fq;fd:;Ew;Dh;JNE	fe;Ld;JMP	ff;fe:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;ff:;Dq;JNE	fg;Cn;Dv;Dw;De;Cl;JMP	fh;fg:;Dv;LEAL	14(DI), R8;AaT;Ih;JEQ	fp;Cn;Dw;De;Cl;fh:;LEAL	15(DI), SI;Pm;To;AcN;Ag5;Pm;Er;AcN;Gh;By;Fj;Ah;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn33(SB);Dc;Ds;Pw;Cc;JNE	fo;MOVQ	32(CX), R9;Dg;Cn;Dv;De;Cl;fi:;LEAL	8(DI), SI;Aqv;Ec;JNE	fj;LEAL	5(DI), R10;Ik;Ec;JNE	fj;LEAL	23(DI), R10;Ik;Hm;AcO;fj:;LEAL	11(DI), R10;Ik;Ec;AcO;AaO;Ik;Ec;JEQ	fn;fk:;LEAL	15(DI), SI;Pm;To;JNE	r5;Ag5;Pm;Er;JNE	r5;Sp;AnQ;AhV;Ec;JNE	fl;Aa;JMP	fm;fl:;Gh;By;Fb;Qu;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Dv;Su;Fi;fm:;Ga;JEQ	qz;LEAL	24(CX), R10;MOVL	R10, 348(SP);AaP;Uv;JMP	qu;fn:;AdP;Ly;Ad5;AaP;Uv;LEAL	8(CX), R12;MOVL	R12, 340(SP);LEAL	24(CX), R13;MOVL	R13, 336(SP);LEAL	13(DI), R15;MOVL	R15, 332(SP);LEAL	25(DI), DX;MOVL	DX, 328(SP);JMP	g1;fo:;Lp;Je;fp:;Lj;Td;AuT;Cd;Lo;Dn;fq:;Ov;Bm;Gu;Cj;Ku;Ju;Kn;My;JLS	fz;Km;Cg;Ajb;AnB;Ao;Jd;JNE	fy;MOVL	R9, 340(SP);Al;Ap;Av;Aj;Aw;Ab;Bx;Adt;Xl;Lk;Gf;Gl;Rs;JLS	fx;Gk;Lq;Sy;Sz;Di;Aky;JNE	fw;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Afj;Fm;AoJ;JNE	fr;Dv;ADDL	$21, DI;Ahe;Hz;JEQ	fs;fr:;Cn;Jy;MOVW	$9, (SI)(CX*1);Nt;Dl;Je;fs:;Nj;Ahe;Hz;JEQ	ft;Iq;Dl;Pi;ft:;MOVL	340(SP), DI;Rl;Cj;Ahc;Ko;Gr;Es;JLS	fv;Gq;Cg;La;Hd;Ao;Ph;JNE	fu;Al;Cm;Av;Aj;Aw;Cn;Jy;Cx;AjQ;Ex;MOVW	$13, (CX);Je;fu:;Ff;Ag;Af;fv:;Ae;fw:;Ra;Ag;Af;fx:;Ae;fy:;Hw;Ag;Af;fz:;Ae;g0:;Lz;Fj;Cd;Eb;Av;Lf;Aw;Ab;Aad;Fm;Cn;Aso;Cl;Lh;Dv;Ic;Ni;Aie;Wn;Uh;g1:;Dr;Hx;JGE	g2;MOVQ	R9, 472(SP);Dl;Ah;Bh;Bf;Bg;Cn;Aso;Cl;Dv;MOVQ	472(SP), R9;Ic;Ni;Aie;Wn;Uh;Hv;Ab;g2:;AwL;MOVL	SI, 288(SP);ADDL	$-9, SI;To;JGT	g5;MOVL	288(SP), R10;ADDL	$-9, R10;JNE	g3;Ic;JMP	g6;g3:;To;JNE	g4;MOVBLZX	(R9)(DX*1), SI;Er;JNE	gd;Aia;Ic;JMP	g8;g4:;Ic;JMP	g7;g5:;CMPL	SI, $3;JLE	gj;CMPL	SI, $4;Cf;g6:;Aia;JMP	g8;g7:;Aia;CMPL	SI, $32;JNE	g9;g8:;MOVBLZX	(R9)(R15*1), BX;Lr;JEQ	gc;JMP	ge;g9:;Apm;JNE	gk;LEAQ	(R9)(R12*1), SI;Cj;Dr;Ea;Dz;Ez;JLS	qs;Dy;Cg;Ms;AbQ;Vk;Od;JNE	qr;Lz;Fj;Cd;Eb;Av;Lf;Aw;MOVL	336(SP), SI;Ab;Aeq;Cj;Gf;Dz;Ez;JLS	qq;Dy;Cg;Ms;Ns;Tb;Lv;JNE	qp;Al;Cm;Av;Aj;Aw;Ds;Hc;Pw;Cc;JNE	gi;Dd;Fq;Akm;JEQ	ga;Dg;Ke;ga:;MOVL	340(SP), R8;Fs;Cj;Ay;MOVQ	R9, 168(CX);MOVQ	48(CX), R9;Ii;JLS	qo;MOVQ	40(CX), R9;Cg;MOVQ	(R9)(SI*1), AX;Pa;Di;Bc;JNE	qn;Cq;Dg;Cm;Cd;Av;Ce;Aw;Ab;Co;Cw;Dd;Fq;gb:;Ev;JNE	gf;Cn;Aso;Dv;Ic;Ni;Aie;Wn;Uh;De;Dw;gc:;LEAQ	(R9)(R11*1), SI;Cj;Dr;Ea;Dz;Ez;JLS	qm;Dy;Cg;Ms;AbQ;Di;Lv;JEQ	g0;JMP	ql;gd:;Aia;Ic;Yd;ge:;Cl;Yd;gf:;Aax;JNE	gh;Dv;LEAL	13(DI), R8;AaT;Cs;JEQ	gg;Cn;Dw;De;JMP	hi;gg:;Iq;Pi;gh:;Iq;Pi;gi:;Ky;AeV;Fs;Cj;Kg;MOVQ	R8, 168(CX);MOVQ	48(CX), R8;Ez;JLS	qk;MOVQ	40(CX), R8;Cg;Anq;Ns;Ao;Bc;JNE	qj;Cq;Dg;No;Av;Ce;Aw;Cn;Jy;Cx;AjQ;Ex;MOVW	$8, (CX);Je;gj:;Aia;gk:;LEAL	13(DI), R11;MOVBLZX	(R9)(R11*1), R12;Lc;JNE	gr;LEAL	-42(SI), R12;CMPL	R12, $22;JHI	gl;MOVLQSX	R12, R12;Lx;MOVQ	R12, CX;MOVL	$1, R13;SHLL	CX, R13;TESTL	$6291529, R13;JNE	gm;Mm;gl:;Akv;JNE	gr;Lx;gm:;LEAL	12(DX), SI;ADDQ	SI, R9;Gp;Dr;Ea;Dz;Iu;JLS	qi;Dy;Gs;AbH;AnC;MOVQ	Ty1(SB), R9;CMPQ	R12, R9;JNE	qh;Uv;At4;Ajc;Ia;Rc;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	qg;Gk;Lq;Sy;Sz;Vl;Es;JNE	qf;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Ew;LEAL	-35(CX), R8;Cw;CMPL	R8, $57;JCC	gn;Dj;MOVQ	$72057594113430533, R9;BTQ	R8, R9;JCS	h8;gn:;Np;LEAL	14(R8), R9;AaU;Md;JEQ	go;Li;Ic;Ni;Dw;Sp;De;Cn;Cl;JMP	gr;go:;Dh;JNE	gp;As;JMP	gq;gp:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Np;Go;Dd;gq:;Dh;JNE	h7;Ew;Li;Ic;Ni;Dw;Sp;De;Cn;Cl;gr:;LEAL	23(DI), R12;MOVBLZX	(R9)(R12*1), R12;AeM;JNE	gs;CMPL	SI, $60;JEQ	gx;gs:;LEAL	-48(SI), R12;CMPL	R12, $9;JLS	gv;CMPL	SI, $131071;JLS	gt;CMPL	SI, $196606;SETCS	SIB;Kv;JMP	gu;gt:;Ank;SHRL	$8, SI;Ai1;SHRL	$3, R13;ANDL	$31, R13;MOVQ	·_consts+8(SB), DX;ADDL	DX, SI;Pm;SHLL	$5, SI;ORL	SI, R13;ADDL	DX, R13;MOVBLZX	(R9)(R13*1), SI;ANDL	$7, R15;Lx;AbC;SHRL	CX, SI;ANDL	$1, SI;Mm;gu:;Er;JNE	gv;AwL;Akv;JNE	gw;gv:;AoU;SETCS	SIB;Kv;JMP	pe;gw:;CMPL	SI, $123;JEQ	hj;MOVBLZX	(R9)(R11*1), SI;Er;JNE	hi;LEAL	14(DI), SI;Pm;Er;AaJ;Iq;Dl;Pi;gx:;LEAL	8(CX), SI;LEAQ	(R9)(SI*1), DI;At;Dr;Ea;Dz;Lu;JLS	hg;Dy;Au;Af7;Agg;AbT;Bi;JNE	hf;AdP;Cq;Fj;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;CMPL	R8, $60;JEQ	gy;As;Dn;gy:;Sl;Fs;Cj;Vw;Hl;Hk;Ii;JLS	he;Hj;Cg;Sx;Pa;Di;He;JNE	hd;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Afj;LEAL	-60(DI), R8;Hi;Ks;JCC	gz;As;Dn;gz:;Acd;JEQ	h3;Anl;AkU;Fq;Aaz;LEAL	12(DX), R10;Adm;Akg;JCC	h2;Abv;MOVL	R10, 344(SP);LEAL	4(DX), R12;AgB;Ji;MOVQ	R12, 424(SP);AwM;Akq;CMOVLCS	R11, R8;CMPL	R8, $8;AhH;CMOVLHI	R8, SI;MOVL	SI, 188(SP);IMUL3L	$28, SI, CX;Lr;JNE	h0;Ty;By;Fj;Ah;An;CALL Fn18(SB);Dc;Ds;Agc;Qy;JMP	h1;h0:;Ty;By;Ah;An;Ba;Xm;Dc;Cx;El;Aga;Kp;Eb;Jj;h1:;MOVL	344(SP), BX;MOVL	188(SP), DI;MOVL	DI, (DX)(BX*1);Wz;MOVL	AX, (DX)(BX*1);Dg;Nj;Dw;MOVQ	DX, SI;Anl;h2:;Wj;LEAL	1(BX), R8;MOVL	R8, (SI)(DI*1);Td;IMUL3L	$28, BX, BX;ADDL	(SI)(DX*1), BX;LEAL	24(BX), DX;MOVL	$0, (SI)(DX*1);LEAL	16(BX), DX;Auf;LEAL	8(BX), DX;Auf;AmP;Auf;Lj;Td;MOVW	$23, (SI)(DX*1);Cd;Dn;h3:;Nj;Rl;Cj;LEAQ	-1(R9), DI;Ko;Gr;Es;JLS	hc;Gq;Cg;La;Hd;Di;Ph;JNE	hb;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Sv;LEAL	8(DI), R8;Abe;Kd;ApV;Adm;MOVQ	168(AX), R12;Pe;JCC	h6;MOVL	R8, 348(SP);MOVL	R10, 344(SP);LEAL	4(DI), DX;AgB;Ip;MOVQ	DX, 424(SP);AhW;AgY;CMOVLCS	R11, R9;CMPL	R9, $8;AhH;CMOVLHI	R9, SI;MOVL	SI, 192(SP);IMUL3L	$28, SI, CX;Lr;JNE	h4;LEAQ	-1(R12), DX;By;Fj;Ah;An;CALL Fn18(SB);Dc;Ds;Agc;Qy;JMP	h5;h4:;LEAQ	-1(R12), DX;By;Ah;An;Ba;Xm;Dc;Cx;El;Aga;Kp;Eb;Jj;h5:;MOVL	344(SP), BX;Fv;MOVL	DI, (DX)(BX*1);Wz;MOVL	AX, (DX)(BX*1);Dg;Sv;Sl;MOVQ	SI, R12;MOVQ	DX, SI;h6:;MOVL	(SI)(R8*1), DX;LEAL	1(DX), BX;MOVL	BX, (SI)(R8*1);LEAL	4(DI), BX;IMUL3L	$28, DX, DX;ADDL	(SI)(BX*1), DX;LEAL	3(DX), BX;Aue;Ia;MOVW	$0, (SI)(BX*1);LEAL	11(DX), BX;Aue;LEAL	19(DX), BX;Aue;LEAL	27(DX), BX;MOVB	$0, (SI)(BX*1);ADDL	$2, DX;MOVB	$1, (SI)(DX*1);Lj;Td;MOVW	$24, (SI)(DX*1);Cd;MOVQ	R12, R9;Dn;h7:;MOVL	340(SP), DI;Rl;Cj;Yj;Ko;Gr;Es;JLS	ha;Gq;Cg;La;Hd;Ao;Ph;JNE	h9;Al;Cm;Av;Aj;Aw;Cn;Jy;Cx;AjQ;Ex;MOVW	$14, (CX);Je;h8:;As;Lo;Dn;h9:;Ff;Ag;Af;ha:;Ae;hb:;Ff;Ag;Af;hc:;Ae;hd:;Fd;Ag;Af;he:;Ae;hf:;Gd;Fc;Ag;Af;hg:;Ae;hh:;LEAL	14(DI), SI;Pm;To;JNE	hi;Ag5;Pm;Er;JEQ	hp;hi:;LEAL	13(DI), SI;Pm;To;JEQ	ho;hj:;LEAL	16(DI), SI;Pm;To;JNE	hn;Ag5;Pm;Er;JNE	hm;Sp;AnQ;AhU;Dq;JNE	hk;Aa;JMP	hl;hk:;Gh;By;Fb;Go;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Su;Fi;hl:;Ga;JEQ	oh;Ag8;Abv;JMP	p7;hm:;As;Rd;Dn;hn:;As;Rd;Dn;ho:;Aa;Nw;JMP	ml;hp:;Sp;AnQ;AhU;Dq;JNE	hq;Aa;JMP	hr;hq:;Gh;By;Fb;Go;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Su;Fi;hr:;Ga;JEQ	hx;Ag8;Abv;JMP	ht;hs:;Cn;Cl;Nj;Dw;Fi;ht:;Dr;Hx;JGE	hu;Ad8;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Fi;Nj;Agd;Hv;Ab;hu:;Te;Gp;Dr;Ea;Dz;Iu;JLS	mj;Dy;Gs;AdR;Qz;Vk;Ag0;JNE	mi;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	hv;As;JMP	hw;hv:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;hw:;Dh;JNE	hs;Cn;Cl;Dw;Jj;hx:;AhU;LEAL	-33(DI), R10;CMPL	R10, $31;JHI	hy;MOVLQSX	R10, R10;Lx;MOVQ	R10, CX;Ae2;SHLL	CX, R11;TESTL	$-1073727743, R11;JNE	i2;JMP	hz;hy:;Lx;hz:;LEAL	-91(DI), R10;CMPL	R10, $2;JCS	i2;AoL;JLS	i0;AoM;SETCS	R10B;Ahf;JMP	i1;i0:;Go;Aob;Zt;SHRL	$3, R11;ANDL	$31, R11;MOVQ	·_consts+8(SB), R12;ADDL	R12, DI;Awb;An6;ORL	DI, R11;LEAL	(R12)(R11*1), DI;MOVBLZX	(R9)(DI*1), R10;Uu;ANDL	$7, DI;Zt;Go;SHRL	CX, R10;AjV;Zw;i1:;Ec;JEQ	ip;i2:;Ti;JNE	i8;AkU;Te;Gp;Dr;Ea;Dz;Iu;JLS	mh;Dy;Gs;AdR;AnC;AbU;Rr;JNE	mg;Abv;AbI;Ia;As;Rc;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	i3;As;JMP	i4;i3:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;i4:;Abd;Dh;JEQ	i6;ADDL	$-10, R9;JEQ	i5;CMPL	R9, $3;JNE	i7;i5:;As;Rd;Dn;i6:;Apg;JNE	io;i7:;Aml;Gu;Cj;Dr;Ea;Dz;Ez;JLS	mf;Dy;Cg;Ms;Ns;Di;Lv;JNE	me;Cq;Cm;As;Av;Ce;Aw;Ab;Aad;Fm;Fi;AhU;Lj;Cl;i8:;Xs;JNE	ib;AiO;Awb;Dq;JNE	ib;LEAL	12(DX), DI;Be;At;Dr;Ea;Dz;Lu;JLS	md;Dy;Au;Af7;Ajk;AuN;Od;JNE	mc;Aui;Ia;Vh;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	mb;Gk;Lq;Sy;Sz;Vl;Es;JNE	ma;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	i9;As;JMP	ia;i9:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;ia:;Dh;JNE	in;Lj;Cl;Dw;Jj;ib:;LEAL	12(DX), DI;Te;Gp;Dr;Ea;Dz;Iu;JLS	m9;Dy;Gs;AdR;AnC;MOVQ	Ty1(SB), R9;Rr;JNE	m8;Abv;Ajc;Ia;Rc;Av;Aj;Aw;Ab;Bx;Fi;Wh;AoL;JLS	ic;AoM;Ags;Il;JMP	id;ic:;Zv;Aob;AuR;ADDL	R10, DI;AvV;An6;Kl;Aoa;ANDL	$31, R9;ORL	DI, R9;Avy;AvW;Zw;ANDL	$7, R11;Lp;Kx;Agu;Aao;Kp;id:;Cw;Cs;SETEQ	R8B;Il;MOVL	R8, 136(SP);CMPL	DI, $91;JEQ	j0;Eu;JEQ	ie;Ky;LEAL	8(DI), R9;AjR;Gp;Ku;Ju;Kn;Rr;JLS	m7;Km;Gs;Auj;AuB;Di;Jd;JNE	m6;Cq;No;As;Av;Ce;Aw;Ab;Co;Cw;Dd;JMP	ih;ie:;Nj;LEAQ	(CX)(DI*1), R9;Gp;Ku;Ju;Kn;Rr;JLS	m5;Km;Gs;Auj;AuB;Ao;Jd;JNE	m4;Al;Cm;Av;Aj;Aw;Ab;Bx;Cm;AeX;Xl;Lk;Gf;Gr;Acn;JLS	m3;Gq;Lq;AdQ;Ad1;AbT;Lu;JNE	m2;Anh;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;CMPL	CX, $115;JNE	ii;Ui;Fs;Cj;Ay;Hl;Hk;Ii;JLS	m1;Hj;Cg;Sx;Pa;Di;He;JNE	m0;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;CMPL	CX, $97;JNE	ii;Ui;Fs;Cj;Ay;Hl;Hk;Ii;JLS	lz;Hj;Cg;Sx;Pa;Di;He;JNE	ly;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;CMPL	CX, $99;JNE	ii;Ui;Fs;Cj;Kg;Ea;Dz;Ez;JLS	lx;Dy;Cg;Ms;Ns;Di;Lv;JNE	lw;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	if;As;JMP	ig;if:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;ig:;Dh;JNE	im;ih:;Ew;ii:;CMPL	CX, $45;JEQ	ij;Uu;MOVQ	424(SP), CX;JMP	iv;ij:;Sl;Fs;Cj;Ay;Hl;Hk;Ii;JLS	lv;Hj;Cg;Sx;Pa;Ao;He;JNE	lu;Al;Cm;Av;Aj;Aw;Ab;Bx;Cm;AeX;Xl;Lk;Gf;Gr;Acn;JLS	lt;Gq;Lq;AdQ;Ad1;AbT;Lu;JNE	ls;Anh;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Wj;AeT;Hi;Ev;JCC	ik;Ck;JMP	il;ik:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Dd;il:;Ga;JEQ	iu;JMP	iq;im:;As;Lo;Dn;in:;As;Rd;Dn;io:;As;Rd;Dn;ip:;AmP;MOVB	$0, (R9)(DX*1);As;Rd;Dn;iq:;LEAQ	-1(R9), BX;Ct;JGE	ir;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Cr;Ab;ir:;Ui;Fs;Cj;Ay;Hl;Hk;Ii;JLS	lr;Hj;Cg;Sx;Pa;Di;He;JNE	lq;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Wj;AeT;Hi;Ev;JCC	is;Ck;JMP	it;is:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Dd;it:;Ga;JNE	iq;iu:;Fq;Apb;JEQ	jm;AeQ;JEQ	jl;Aax;JEQ	jk;Sl;Fs;Cj;Vw;Hl;Hk;Ii;JLS	lp;Hj;Cg;Sx;Pa;Ao;He;JNE	lo;Al;Cm;Av;Aj;Aw;Ab;Co;Cw;MOVQ	424(SP), CX;MOVL	(SI)(CX*1), DI;iv:;Xs;JEQ	iw;Afn;Ai;Fi;JMP	j0;iw:;Sv;Gv;AaT;Cs;JEQ	ix;Afn;MOVL	$41, DI;Ai;Fi;JMP	j0;ix:;Sl;Fs;Cj;Ay;Hl;Hk;Ii;JLS	ln;Hj;Cg;Sx;Pa;Ao;He;JNE	lm;Al;Cm;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	ll;Gk;Lq;Sy;Sz;Vl;Es;JNE	lk;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	iy;As;JMP	iz;iy:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;iz:;Dh;JNE	jj;Ew;Afn;Uu;Ai;Fi;j0:;Dq;JNE	j1;Aa;JMP	j2;j1:;Ee;By;Fb;Go;Ah;An;Ba;Ey;Dc;Cx;AdX;Ex;Cc;Mu;Kv;Cp;Afn;Su;Fi;j2:;Ga;JNE	ji;Wh;CMPL	DI, $36;JNE	j3;Nj;LEAQ	(CX)(DI*1), R9;Gp;Ku;Ju;Kn;Rr;JLS	lj;Km;Gs;Auj;AuB;Ao;Jd;JNE	li;Al;Cm;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	lh;Gk;Lq;Sy;Sz;Vl;Es;JNE	lg;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Wj;Fm;AoG;JEQ	jh;CMPL	BX, $40;JEQ	jh;AiO;Dl;Ai;Fi;Afn;j3:;AeG;JEQ	jg;LEAL	-48(DI), R9;It;JCC	j4;Ck;JMP	j5;j4:;Oj;Ie;No;Ah;An;Xo;Dc;Ds;Agc;Pw;Cc;Mu;Kv;Dg;Afn;Kp;Su;Fi;j5:;Ga;JEQ	j6;Lp;JMP	jd;j6:;Wh;AeH;JLE	j9;LEAL	-91(DI), R9;AgU;JHI	j7;MOVLQSX	R9, R9;Lp;MOVQ	R9, CX;Ak3;Ava;TESTL	$19, R10;JNE	jd;Kp;j7:;CMPL	DI, $63;JNE	j8;Lp;JMP	jd;j8:;As;Lo;Dn;j9:;Zv;ADDL	$-40, DI;JEQ	ja;Hz;JEQ	jf;Vr;JNE	jb;ja:;Lp;JMP	jd;jb:;Apg;JNE	jc;Lp;JMP	jd;jc:;Ack;JNE	je;Lp;jd:;Sv;Jq;MOVQ	DI, 416(SP);MOVBLZX	(DX)(DI*1), R9;Kz;Ag9;Uv;LEAL	8(R10), R12;MOVL	R12, 340(SP);LEAL	8(R10), R13;MOVL	R13, 336(SP);LEAL	8(R10), R15;MOVL	R15, 332(SP);As;As;AmR;As;JMP	ju;je:;As;Lo;Dn;jf:;As;Lo;Dn;jg:;Lh;Aer;Cj;Yj;Ko;Gr;Es;JLS	js;Gq;Cg;La;Hd;Ao;Ph;JNE	jr;Al;Cm;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	jq;Gk;Lq;Sy;Sz;Vl;Es;JNE	jp;Cq;As;Av;Ce;Aw;At8;Rk;Cx;ADDQ	32(DX), SI;Ex;MOVW	$14, (SI);Je;jh:;Cn;Jy;AxE;Nt;Dl;Je;ji:;Lh;Aer;Cj;Yj;Ko;Gr;Es;JLS	jo;Gq;Cg;La;Hd;Ao;Ph;JNE	jn;Al;Cm;Av;Aj;Aw;Cx;AdX;MOVL	l0+8(FP), SI;Fw;Ky;Vn;Ex;MOVB	$0, (CX)(SI*1);MOVW	$14, (CX)(DI*1);Je;jj:;Lj;Td;AuT;Ar0;Lo;Dn;jk:;As;Dn;jl:;As;Dn;jm:;As;Dn;jn:;Ff;Ag;Af;jo:;Ae;jp:;Ra;Du;Ag;Af;jq:;Ae;jr:;Ff;Ag;Af;js:;Ae;jt:;MOVL	CX, 236(SP);Al;Cm;Av;Aj;Aw;Ab;Dm;Cw;Fi;Wy;Kz;Ni;Aie;Wn;Uh;As9;Zr;Ah7;ju:;MOVL	CX, 92(SP);Ai5;MOVL	R8, 236(SP);Cz;Ct;JGE	jv;MOVQ	DX, 464(SP);Ah;Bh;Bf;Bg;As9;MOVQ	464(SP), DX;Fi;Wy;Ah7;Zr;Kz;Aie;Wn;Uh;Cr;Ab;jv:;ArG;MOVL	R11, 308(SP);CMPL	R11, $122;JLE	k2;ADDL	$-123, R11;JNE	jw;Nm;INCL	R12;MOVQ	AX, 440(SP);MOVL	$123, AX;MOVL	AX, 80(SP);MOVQ	440(SP), AX;Ye;jw:;Hn;JNE	k0;MOVL	348(SP), R11;ADDQ	R11, DX;MOVLQSX	(DX), DX;Cz;MOVQ	BX, 168(AX);MOVQ	48(AX), BX;CMPQ	BX, DX;JLS	lf;MOVQ	40(AX), BX;SHLQ	$4, DX;MOVQ	(BX)(DX*1), DI;Axh;Ao;Aky;Oi;Al;Mn;Av;Aj;Aw;MOVL	340(SP), CX;Ab;Qa;Lk;Gf;Gr;Acn;JLS	ld;Gq;Lq;AdQ;Ad1;Di;Ph;JNE	lc;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Nr;Zq;Cs;JEQ	jx;Dt;As7;JMP	jz;jx:;Dt;Ef;JEQ	jy;As7;JMP	jz;jy:;As7;Ec;JEQ	ks;jz:;MOVQ	424(SP), R13;MOVL	(SI)(R13*1), R11;Ah7;Kz;Wn;Uh;Abz;Zr;As9;Nm;Fc;Eb;Fi;Wy;Ye;k0:;AgP;JNE	k1;MOVL	84(SP), R11;Db;JEQ	kt;Aay;MOVQ	AX, 448(SP);MOVL	$125, AX;MOVL	AX, 80(SP);Pt;MOVQ	448(SP), AX;Ye;k1:;Ug;Abz;Nm;Ye;k2:;ADDL	$-40, R11;JNE	k3;Kd;MOVL	$40, R11;Abz;Nm;Ye;k3:;Hn;JNE	k4;Ef;JEQ	kt;Aco;MOVL	$41, R11;Abz;Nm;Ye;k4:;Ug;ADDL	$-91, R11;JNE	k5;INCL	CX;MOVL	$91, R11;Abz;Nm;Ye;k5:;Hn;JNE	k6;Ug;Abz;Nm;Ye;k6:;AgP;JNE	k7;Dh;JEQ	kt;DECL	CX;MOVL	$93, R11;Abz;Nm;Ye;k7:;Ug;Db;JEQ	kx;Abz;Nm;k8:;Ai5;MOVL	CX, 92(SP);MOVL	R12, 84(SP);MOVL	80(SP), R11;Db;JNE	k9;Ja;JMP	ka;k9:;Ee;By;Fb;Kx;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Ah7;Zr;Kz;Nm;Wn;Uh;Eb;AmT;Fi;Wy;ka:;AlV;CMPL	CX, $36;JNE	kh;MOVL	348(SP), R12;ADDQ	R12, DX;MOVLQSX	(DX), DX;Cz;MOVQ	BX, 168(AX);MOVQ	48(AX), BX;CMPQ	BX, DX;JLS	lb;MOVQ	40(AX), BX;SHLQ	$4, DX;MOVQ	(BX)(DX*1), CX;Axh;Ao;Akx;JNE	la;AmY;Al;Mn;Av;Aj;Aw;Ab;Bx;Fi;Wh;AoL;JLS	kb;AoM;Ags;Il;JMP	kc;kb:;Zv;Aob;AuR;ADDL	R10, DI;AvV;An6;Kl;Aoa;ANDL	$31, R9;ORL	DI, R9;Avy;AvW;Zw;ANDL	$7, R11;Lp;Kx;Agu;Aao;Kp;kc:;Cs;JEQ	kd;Ar9;JMP	kg;kd:;Th;JNE	ke;Ar9;JMP	kg;ke:;Ti;JNE	kf;Ar9;JMP	kg;kf:;Ck;kg:;AfC;Aha;Ll;Gf;Hk;Od;JLS	l9;Hj;Kq;AdS;MOVQ	8(R9)(R8*1), R8;Di;He;JNE	l8;MOVL	DX, 196(SP);AbI;Cm;As;Rc;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;CMPL	CX, $123;JEQ	kw;CMPL	CX, $40;JEQ	kw;Wy;Zr;Kz;Al3;Nm;Wn;Uh;Eb;Dl;Fi;MOVL	196(SP), R8;kh:;MOVL	R8, 312(SP);Db;JNE	kv;CMPL	CX, $92;JNE	kn;Agl;MOVBLZX	(DX)(R11*1), CX;SHLL	$5, CX;ORL	$11, CX;ADDL	CX, R11;Ak0;BTL	$4, R11;JCS	ki;ArG;CMPL	R11, $46;JEQ	ki;AoS;JEQ	ki;Nb;ki:;LEAQ	(DX)(R15*1), R11;Aua;Oj;Ie;AbM;CMPQ	CX, R11;JLS	l7;AbK;Avb;Aw8;Axi;Di;Akz;JNE	l6;MOVL	R8, 232(SP);MOVQ	(R11), SI;Mn;As;MOVQ	R11, DX;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	kj;As;JMP	kk;kj:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;kk:;Dh;JEQ	kl;Wy;Zr;Kz;Nm;Wn;Uh;Dl;Eb;MOVL	232(SP), R8;Fi;JMP	kq;kl:;Abd;Apg;JNE	km;Wy;Zr;Kz;Nm;Wn;Uh;Dl;Eb;MOVL	232(SP), R8;Fi;JMP	kq;km:;Ah4;AcG;kn:;CMPL	CX, $34;JEQ	ku;Aca;JLS	ko;Acb;SETCS	R11B;Ua;JMP	kp;ko:;MOVL	CX, 304(SP);Zt;SHRL	$8, R11;MOVQ	·_consts+8(SB), DI;ADDL	DI, R11;Ak0;SHLL	$5, R11;SHRL	$3, CX;ANDL	$31, CX;ORL	R11, CX;ADDL	CX, DI;MOVBLZX	(DX)(DI*1), R11;MOVL	304(SP), CX;Aew;SHRL	CX, R11;AgG;Wy;kp:;Db;JNE	kq;ArG;CMPL	R11, $46;JEQ	kq;AoS;JEQ	kq;Nb;kq:;LEAQ	(DX)(R13*1), R11;Aua;Oj;Ie;AbM;CMPQ	CX, R11;JLS	l5;AbK;Avb;Aw8;Axi;Di;Akz;JNE	l4;MOVL	R8, 228(SP);MOVQ	(R11), SI;Mn;As;MOVQ	R11, DX;Av;Ce;Aw;Ab;Co;Fm;Dd;MOVL	228(SP), CX;kr:;Aml;Gu;Cj;Dr;Ea;Dz;Ez;JLS	l3;Dy;Cg;MOVQ	(R8)(SI*1), R10;Ns;Ao;He;JEQ	jt;JMP	l2;ks:;Cn;Jy;AxE;Nt;Fc;Je;kt:;MOVB	$0, (DX)(DI*1);LEAL	4(R10), SI;MOVW	$14, (DX)(SI*1);Ss;Lo;Dn;ku:;Lh;Aes;Cj;Ay;Hl;Hk;Ii;JLS	l1;Hj;Cg;Axg;Pa;Ao;Jd;JNE	l0;Al;Mn;Av;Aj;Aw;Ab;Bx;At8;Rk;Hi;Wy;MOVB	$0, (CX)(DI*1);AxD;AfB;Dn;kv:;Lh;Aes;Cj;Ay;Hl;Hk;Ii;JLS	kz;Hj;Cg;Axg;Pa;Ao;Jd;JNE	ky;Al;Mn;Av;Aj;Aw;Ab;Bx;At8;Rk;Hi;Wy;MOVB	$0, (CX)(DI*1);AxD;AfB;Dn;kw:;MOVQ	416(SP), DX;MOVL	88(SP), BX;MOVB	BL, (SI)(DX*1);Lj;Td;AuT;MOVL	196(SP), CX;Rd;Dn;kx:;Iq;Pi;ky:;Hw;Ag;Af;kz:;Ae;l0:;Hw;Ag;Af;l1:;Ae;l2:;Fd;Ag;Af;l3:;Ae;l4:;Cp;Ag;Af;l5:;Ae;l6:;Cp;Ag;Af;l7:;Ae;l8:;Fd;Ag;Af;l9:;Ae;la:;Dg;Ag;Af;lb:;Ae;lc:;Ff;Ag;Af;ld:;Ae;le:;Ra;Ag;Af;lf:;Ae;lg:;Ra;Du;Ag;Af;lh:;Ae;li:;Hw;Ag;Af;lj:;Ae;lk:;Ra;Du;Ag;Af;ll:;Ae;lm:;Fd;Ag;Af;ln:;Ae;lo:;Fd;Ag;Af;lp:;Ae;lq:;Fd;Ag;Af;lr:;Ae;ls:;Ff;Fc;Ag;Af;lt:;Ae;lu:;Fd;Ag;Af;lv:;Ae;lw:;Gd;Ag;Af;lx:;Ae;ly:;Fd;Ag;Af;lz:;Ae;m0:;Fd;Ag;Af;m1:;Ae;m2:;Ff;Fc;Ag;Af;m3:;Ae;m4:;Hw;Ag;Af;m5:;Ae;m6:;Hw;Ag;Af;m7:;Ae;m8:;Fd;Fx;Ag;Af;m9:;Ae;ma:;Ra;Du;Ag;Af;mb:;Ae;mc:;Gd;Dl;Ag;Af;md:;Ae;me:;Gd;Ag;Af;mf:;Ae;mg:;Fd;Fx;Ag;Af;mh:;Ae;mi:;Fd;Dl;Ag;Af;mj:;Ae;mk:;MOVL	R8, 248(SP);Cq;Dg;As;Av;Ce;Aw;Ab;Aad;Fm;Cn;Asa;MOVL	184(SP), BX;ml:;MOVL	BX, 184(SP);MOVL	DX, 248(SP);Aqn;If;JGE	mm;AuJ;Du;Ah;Bh;Bf;Bg;Cn;Asa;MOVL	184(SP), BX;Auv;Id;Ab;mm:;Uu;MOVL	(R9)(DI*1), R8;Ux;ADDL	$-34, R8;JEQ	nj;MOVQ	DI, 424(SP);Ks;JNE	mp;LEAL	12(CX), R8;AjU;Ll;Fa;Ge;Gl;AkA;JLS	og;Gk;Kq;Aab;AnD;AuN;Od;JNE	of;Lz;Fj;Eb;Av;Lf;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	oe;Gk;Lq;Sy;Sz;Vl;Es;JNE	od;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Wj;LEAL	-39(BX), R8;Hi;Ks;JCS	nh;AoG;JEQ	nh;AeT;Ev;JCC	mn;Ck;JMP	mo;mn:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Dd;mo:;Ga;JNE	nh;Fq;Cn;Asa;Ux;Qm;Ajq;Ajp;MOVQ	R11, R9;mp:;CMPL	R10, $125;JEQ	ni;CMPL	R10, $40;Aen;Il;ORL	BX, R8;ORL	DX, R8;Aez;JCS	n8;LEAL	12(CX), R8;ADDQ	R8, R9;Gp;Fa;Ge;Gl;Tq;JLS	oc;Gk;Gs;AdT;Axk;Ao;He;JNE	ob;MOVL	R8, 348(SP);Cq;Fj;Av;Ce;Aw;Ab;Bx;Cm;AeX;Xl;Lk;Gf;Gr;Acn;JLS	oa;Gq;Lq;AdQ;Ad1;AbT;Lu;JNE	o9;Anh;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Cw;Apb;JNE	mq;As;JMP	n7;mq:;Ov;Ap2;MOVL	R9, 340(SP);As;Aa;JMP	ms;mr:;Ov;Fx;Ass;ms:;MOVL	CX, 240(SP);MOVL	DX, 180(SP);Cz;Ct;JGE	mt;Aea;Ah;Bh;Bf;Bg;Ame;MOVL	180(SP), DX;AbL;Dd;Ov;Ass;Cr;Ab;mt:;Gu;Cj;Ku;Ju;Kn;My;JLS	o8;Km;Cg;Ajb;MOVQ	8(R10)(SI*1), SI;Tb;Jd;JNE	o7;Nq;Ap;Eb;Av;Aj;Aw;Ds;Hc;Oy;Cc;JNE	n6;Oz;Abe;CMPL	R9, $36;JEQ	n2;Za;AjX;JCC	mu;Yl;JMP	mx;mu:;Ef;JNE	mv;Gt;JMP	mw;mv:;Ahb;Ajn;Dg;Fb;AbE;Ah;An;Ba;Ey;Dc;Cx;El;Aga;Cc;Aen;Il;Kp;Ai3;Oz;mw:;Cc;Ael;AaV;mx:;MOVL	R9, 120(SP);MOVL	240(SP), R10;AjX;JCC	my;Ak3;JMP	n1;my:;AwN;Ec;JNE	mz;Gt;JMP	n0;mz:;Ahb;Ajn;Dg;Fb;Qu;Ah;An;Ba;Ey;Dc;Cx;El;Aga;Cc;Aen;Il;Kp;ArY;Ai3;Oz;n0:;Cc;SETNE	R10B;Ahf;n1:;Ni;AgC;Cj;Lg;Ad3;AdZ;Es;JLS	o6;AdY;Cg;Ai8;Hd;Di;Bc;JNE	o5;MOVL	R10, 116(SP);Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;Nr;MOVL	116(SP), CX;MOVQ	DI, R9;MOVL	120(SP), DX;Dd;JMP	n5;n2:;Aml;Gu;Cj;Lg;Ad3;AdZ;Es;JLS	o4;AdY;Cg;Ai8;Hd;Ao;Bc;JNE	o3;Cq;Dg;Cm;Av;Ce;Aw;Ab;Bx;Adt;Xl;Lk;Gf;Gr;Acn;JLS	o2;Gq;Lq;AdQ;Ad1;Di;Ph;JNE	o1;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Wj;LEAL	-39(BX), R8;Hi;Ks;JCS	nm;AoG;JEQ	nm;AeT;Ev;JCC	n3;Ck;JMP	n4;n3:;AeZ;Ie;Ah;An;Xo;Dc;Ds;Hc;AbJ;Cc;AbZ;Wd;Dg;Dd;n4:;Ga;JNE	nm;Ame;Ck;n5:;Fq;Apb;JNE	mr;Fx;JMP	n7;n6:;Dg;Fc;Ame;Dd;n7:;Sl;Fs;Cj;Ay;Hl;Hk;Ii;JLS	o0;Hj;Cg;Sx;Pa;Ao;He;JNE	nz;MOVL	CX, 176(SP);Al;Cm;Av;Aj;Aw;Ab;Bx;Fi;Wh;Fm;Xs;JNE	nq;AfC;ADDQ	CX, DI;At;Dr;Ea;Dz;Lu;JLS	ny;Dy;Au;Af7;Agg;Di;Lv;JNE	nx;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Nj;Rl;Cj;Gf;Gr;Es;JLS	nw;Gq;Cg;La;Hd;Ao;Ph;JNE	nv;Al;Cm;Av;Aj;Aw;Ab;Bx;Fi;Wh;Fm;AoJ;JEQ	np;MOVL	DI, R10;Lb;Qm;Ar6;MOVQ	CX, R9;Cn;Dd;n8:;Akc;JEQ	no;LEAL	24(CX), R8;AjU;Ll;Fa;Ge;Gl;AkA;JLS	nu;Gk;Kq;Aab;AnD;AnR;Od;JNE	nt;MOVL	BX, 108(SP);MOVL	DX, 112(SP);Lz;Fj;Eb;Av;Lf;Aw;Ds;Qy;Cc;JNE	nn;Aun;Yy;Aez;JCC	n9;Oz;Yl;JMP	nc;n9:;Oz;AlQ;Ef;JNE	na;Gt;JMP	nb;na:;Pl;Ajn;Dg;Fb;AbE;Ah;An;Ba;Ey;Dc;Cx;Auo;AdU;Cc;Aen;Il;Kp;Ai3;Oz;nb:;Cc;Ael;AaV;nc:;MOVL	R9, 184(SP);Jg;AjX;JCC	nd;Nb;JMP	ng;nd:;MOVL	(DI)(R8*1), R8;Cs;JNE	ne;Hy;JMP	nf;ne:;Pl;Ajn;Dg;Fb;Ss;Ah;An;Ba;Ey;Dc;Cx;Auo;AdU;Cc;Aen;Il;Kp;MOVL	184(SP), R9;nf:;Cs;Aen;Il;ng:;Cm;Ag7;ADDQ	R10, DI;At;Fa;Agj;Anx;Rt;JLS	ns;Anv;Au;Af8;Xd;Vl;CMPQ	AX, SI;JEQ	mk;JMP	nr;nh:;Lj;Td;AxC;MOVL	184(SP), CX;Dn;ni:;LEAL	12(CX), DI;Be;At;Fa;Ge;Gl;Rt;JLS	nl;Gk;Au;Ajd;Axj;MOVQ	Ty1(SB), DI;Lu;JNE	nk;MOVL	BX, 244(SP);Lz;Fj;Eb;Av;Lf;Aw;Cn;Jy;Ab;Qa;Hi;MOVW	$13, (CX);MOVL	248(SP), CX;MOVL	244(SP), SI;ORL	SI, CX;Dn;nj:;As;Dw;Dn;nk:;Ff;Fc;Ag;Af;nl:;Ae;nm:;Lj;Td;AxC;Ha;Dn;nn:;Du;Pi;no:;Iq;Du;Pi;np:;As;Rd;Dn;nq:;As;Rd;Dn;nr:;Du;Ag;Af;ns:;Ae;nt:;Gd;Dl;Ag;Af;nu:;Ae;nv:;Ff;Ag;Af;nw:;Ae;nx:;Gd;Ag;Af;ny:;Ae;nz:;Fd;Ag;Af;o0:;Ae;o1:;Ff;Ag;Af;o2:;Ae;o3:;Ag;Af;o4:;Ae;o5:;Ag;Af;o6:;Ae;o7:;Hw;Ag;Af;o8:;Ae;o9:;Ff;Fc;Ag;Af;oa:;Ae;ob:;Fd;Ag;Af;oc:;Ae;od:;Ra;Du;Ag;Af;oe:;Ae;of:;Gd;Dl;Ag;Af;og:;Ae;oh:;AhU;CMPL	DI, $123;JEQ	oi;As;Rd;Dn;oi:;Ag8;Te;Gp;Dr;Ea;Dz;Iu;JLS	p5;Dy;Gs;AdR;Qz;Di;He;JNE	p4;Abv;Cq;Fj;As;Av;Ce;Aw;Cm;ApU;Ab;Aeq;Cj;Gf;Gr;Es;JLS	p3;Gq;Cg;La;Hd;Ta;Ez;JNE	p2;Al;Av;Aj;Aw;Ab;Bx;Fi;Wh;AaM;Cw;Jc;JLS	oy;oj:;Th;JEQ	ok;As;Lo;Dn;ok:;Nj;Aha;Ll;Ay;Hl;Hk;Od;JLS	ow;Hj;Kq;AdS;Agh;Di;He;JNE	ov;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;AeQ;JEQ	ol;As;Dn;ol:;Sl;Fs;Cj;Vw;Hl;Hk;Ii;JLS	ou;Hj;Cg;Sx;Pa;Di;He;JNE	ot;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Iv;Cw;Acl;JLS	op;om:;CMPL	R8, $125;JEQ	on;As;Lo;Dn;on:;Cn;Jy;MOVW	$16, (SI)(CX*1);Nt;Je;oo:;Pb;op:;Cz;Ct;JGE	oq;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Cr;Ab;oq:;Sl;Fs;Cj;Ay;Hl;Hk;Ii;JLS	os;Hj;Cg;Sx;Pa;Di;He;JNE	or;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Iv;Qx;It;JCS	oo;Pb;JMP	om;or:;Fd;Ag;Af;os:;Ae;ot:;Fd;Ag;Af;ou:;Ae;ov:;Fd;Ag;Af;ow:;Ae;ox:;Pb;Ai;Jj;oy:;Cz;Ct;JGE	oz;AuD;Ah;Bh;Bf;Bg;Auu;Fi;Cr;Ab;oz:;Nj;Aha;Ll;Ay;Hl;Hk;Od;JLS	p1;Hj;Kq;AdS;Agh;Di;He;JNE	p0;Cq;Cm;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Iv;Qx;It;JCS	ox;Li;Pb;Ai;Fi;JMP	oj;p0:;Fd;Ag;Af;p1:;Ae;p2:;Ff;Du;Ag;Af;p3:;Ae;p4:;Fd;Ag;Af;p5:;Ae;p6:;Cn;Nj;Dw;Fi;p7:;AaQ;Ct;JGE	p8;Ad8;Ah;Bh;Bf;Bg;Cn;Fi;Nj;Agd;Cr;Ab;p8:;LEAQ	(R9)(DI*1), R8;Ll;Ay;Hl;Hk;Od;JLS	pc;Hj;Kq;AdS;Agh;Di;He;JNE	pb;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;Dh;JNE	p9;As;JMP	pa;p9:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;pa:;Dh;JNE	p6;Cn;Dw;Jj;JMP	oh;pb:;Fd;Ag;Af;pc:;Ae;pd:;Cn;Dv;Ic;Ad9;Dw;Le;pe:;MOVL	SI, 252(SP);AaQ;Ct;JGE	pf;AuJ;Ah;Bh;Bf;Bg;Cn;Ah9;Dv;Auv;Ic;Cr;Ab;pf:;LEAL	8(CX), R8;MOVL	R8, 344(SP);JMP	ph;pg:;Cn;Dv;Ui;Ic;Fx;Dw;Ah9;ph:;Cz;Ct;JGE	pi;Ad8;Ah;Bh;Bf;Bg;Cn;Ah9;Dv;Ui;Agd;Ic;Cr;Ab;pi:;ADDQ	R8, R9;Gp;Tx;Vi;Vd;CMPQ	R11, R9;JLS	qe;Vc;Gs;MOVQ	(R11)(R9*1), R12;MOVQ	8(R11)(R9*1), DX;Di;Pg;JNE	qd;Cq;Fj;As;Av;Ce;Aw;Ab;Co;Dd;Ew;LEAL	-48(CX), R8;Hi;Ev;JCS	pg;Aca;JLS	pj;Acb;Ags;Il;JMP	pk;pj:;Ly;Ave;Agl;ADDL	R11, R10;Awc;SHLL	$5, R10;Wu;Avd;AjW;ORL	R10, R12;AvB;MOVBLZX	(SI)(R10*1), R8;Ly;ANDL	$7, R10;Lx;Qu;Agu;Aao;Mm;pk:;Cs;JEQ	pl;Cn;Dv;Ic;Ad9;Dw;Le;JMP	pe;pl:;CMPL	CX, $95;Acr;Abm;Cs;JNE	pm;MOVL	l2+16(FP), R10;JMP	pp;pm:;MOVL	l2+16(FP), R10;LEAL	5(R10), R11;Awd;Hn;JNE	pp;Zt;ADDL	$-60, CX;JEQ	pn;CMPL	CX, $2;JNE	po;pn:;Cn;Jy;MOVW	$5, (SI)(CX*1);Nt;Fx;Je;po:;Kx;pp:;MOVL	348(SP), R11;Awd;Hn;JEQ	pq;As;Dn;pq:;Zt;ADDL	$-43, CX;JNE	ps;Cm;AkM;Fs;Cj;Aqo;Ea;Dz;Ez;JLS	qc;Dy;Cg;Ms;Ns;Ta;Ii;JNE	qb;Al;Av;Aj;Aw;Ab;Bx;Adt;Xl;Lk;Gf;Gl;Rs;JLS	qa;Gk;Lq;Sy;Sz;Di;Aky;JNE	q9;Cq;Cm;As;Av;Ce;Aw;Eh;Mt;Oz;MOVL	(DI)(R8*1), R8;MOVQ	168(SI), R9;ADDL	$-58, R8;JEQ	pr;AeP;JEQ	pr;MOVL	l2+16(FP), CX;ADDL	$21, CX;MOVBLZX	(DI)(CX*1), CX;AeB;JEQ	pr;Ac;As;Dn;pr:;Cn;Jy;MOVW	$8, (DI)(CX*1);Eb;Fx;Je;ps:;LEAL	-44(R11), R12;CMPL	R12, $2;JLS	px;CMPL	CX, $4;JNE	pt;As;Dn;pt:;Pt;ADDL	$-58, R11;JNE	pv;LEAL	21(R10), DI;Ahe;Dq;JEQ	pu;As;Dn;pu:;LEAL	26(R10), DI;MOVBLZX	(DI)(SI*1), DI;Dq;JEQ	q2;As;Dn;pv:;LEAL	-59(R12), R13;AgQ;JHI	pw;Sr;JMP	px;pw:;CMPL	R11, $3;JEQ	q2;CMPL	R12, $91;JEQ	q2;Sr;px:;XORL	$1, R8;CMPL	R11, $35;SETEQ	R12B;MOVBLZX	R12B, R12;TESTL	R8, R12;JNE	q2;AdL;ADDL	$-63, R11;JNE	q0;Cm;AkM;Fs;Cj;Aqo;Ea;Dz;Ez;JLS	q8;Dy;Cg;Ms;Ns;Ta;Ii;JNE	q7;Al;Av;Aj;Aw;Ab;Bx;Adt;Xl;Lk;Gf;Gl;Rs;JLS	q6;Gk;Lq;Sy;Sz;Di;Aky;JNE	q5;Cq;Cm;As;Av;Ce;Aw;Eh;Mt;Ov;Mw;MOVQ	168(SI), R9;MOVW	$8, (DI)(R8*1);Oz;MOVL	(DI)(R8*1), CX;Aca;JLS	py;Acb;SETCS	CL;Tz;JMP	pz;py:;Lx;SHRL	$8, DX;Fj;SHRL	$3, BX;ANDL	$31, BX;MOVQ	·_consts+8(SB), R8;ADDL	R8, DX;AvY;SHLL	$5, DX;ORL	DX, BX;LEAL	(R8)(BX*1), DX;AvY;Aew;SHRL	CX, DX;Ab7;Mm;pz:;Dh;AbZ;MOVBLZX	DL, CX;Ac;Dn;q0:;Hn;JEQ	q2;CMPL	R8, $37;JEQ	q2;Tn;JEQ	q1;As;Dn;q1:;LEAL	21(R10), DI;Ahe;Hz;JEQ	q2;As;Dn;q2:;Cm;LEAL	12(BX), DI;Rl;Cj;LEAQ	-1(R9), DI;Ko;Gr;Es;JLS	q4;Gq;Cg;La;Hd;Ta;Ez;JNE	q3;Al;Av;Aj;Aw;Cn;Jy;Cx;AjQ;Ex;MOVW	$8, (CX);Je;q3:;Ff;Du;Ag;Af;q4:;Ae;q5:;Ra;Ag;Af;q6:;Ae;q7:;Gd;Du;Ag;Af;q8:;Ae;q9:;Ra;Ag;Af;qa:;Ae;qb:;Gd;Du;Ag;Af;qc:;Ae;qd:;Hs;Ag;Af;qe:;Ae;qf:;Ra;Du;Ag;Af;qg:;Ae;qh:;Hs;Fx;Ag;Af;qi:;Ae;qj:;Ag;Af;qk:;Ae;ql:;Gd;Ag;Af;qm:;Ae;qn:;Ag;Af;qo:;Ae;qp:;Gd;Ag;Af;qq:;Ae;qr:;Gd;Dl;Ag;Af;qs:;Ae;qt:;Cn;Dv;MOVL	348(SP), R10;Ni;De;Dw;Cl;Fi;qu:;Dr;Hx;JGE	qv;MOVQ	R9, 472(SP);Dl;Ah;Bh;Bf;Bg;Cn;Cl;Fi;Dv;MOVQ	472(SP), R9;MOVL	348(SP), R10;Ni;Hv;Ab;qv:;MOVL	(R9)(SI*1), R12;AoU;JEQ	r5;AjT;Gp;Dr;Ea;Dz;Iu;JLS	uy;Dy;Gs;AbH;Qz;AnR;AeR;JNE	ux;Cq;Fj;Av;Ce;Aw;Ds;Hc;Pw;Cc;JNE	qy;AfC;Rl;Cj;Kg;MOVQ	R8, 168(CX);MOVQ	48(CX), R8;Ez;JLS	uw;MOVQ	40(CX), R8;Cg;Anq;Ns;Di;Bc;JNE	uv;Cq;Dg;Cm;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	qw;As;JMP	qx;qw:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;qx:;Dh;JNE	qt;Cn;Dv;Dw;De;Cl;Fi;JMP	qz;qy:;Dg;Cn;Dv;Dw;De;Cl;Fi;qz:;AhV;CMPL	R10, $36;JNE	r5;Aqf;AjT;Gp;Dr;Ea;Dz;Iu;JLS	uu;Dy;Gs;AdR;Qz;Vk;Ag0;JNE	ut;Cq;Fj;As;Av;Ce;Aw;Ab;Co;Nr;Cm;LEAL	4(BX), R8;MOVW	$15, (SI)(R8*1);AkM;Fs;Cj;Lg;Ko;Gr;Es;JLS	us;Gq;Cg;La;Hd;Ta;Ez;JNE	ur;Al;Av;Aj;Aw;Ab;Bx;Fi;Wh;Fm;Dq;JNE	r0;Aa;JMP	r1;r0:;Gh;By;Fb;Go;Ah;An;Ba;Ey;Dc;Cx;AdX;Lm;Cc;Mu;Kv;Cp;Su;Fi;r1:;Ga;JEQ	r2;Cd;Rd;Dn;r2:;Cm;LEAL	24(BX), DI;ADDQ	CX, DI;At;Dr;Ea;Dz;Lu;JLS	uq;Dy;Au;Af7;Agg;Aeb;Bi;JNE	up;Al;Av;Aj;Aw;Ds;Pw;Cc;JNE	r4;Hc;Dd;Afj;Xq;JEQ	r3;Dg;Cn;Dv;Dw;De;Cl;JMP	r5;r3:;Dg;Cd;Lo;Dn;r4:;Dg;Cd;Lo;Dn;r5:;LEAL	10(DI), SI;AdP;Aqv;Ec;JEQ	r6;AaO;Ik;Ec;AaJ;JMP	r8;r6:;LEAL	11(DI), R10;Ik;Ec;JNE	r7;ApV;Ik;Hm;AaJ;r7:;AaO;Ik;Ec;AaJ;ApV;Ik;Hm;JNE	rg;r8:;Ly;Ad5;Yw;Db;JNE	r9;Aa;JMP	ra;r9:;Gh;By;Fb;Kx;Ah;An;Ba;Ey;Dc;Cx;Aae;Lm;Cc;Mu;Kv;Cp;Cn;Cl;Dv;Ic;Su;Lh;ra:;Ga;JEQ	rg;AaP;Uv;JMP	rc;rb:;Cn;Dv;Ic;Ni;De;Dw;Cl;Lh;rc:;Dr;Hx;JGE	rd;Ad8;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Lh;Dv;Agd;Ic;Ni;Hv;Ab;rd:;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	uo;Dy;Gs;AbH;Qz;Vk;AeR;JNE	un;Cq;Fj;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	re;As;JMP	rf;re:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;rf:;Dh;JNE	rb;Cn;Dv;Dw;De;Cl;Lh;rg:;Ly;Yw;ADDL	$-34, R11;JEQ	hh;Ad5;AgP;JNE	ri;LEAL	11(DI), R11;Ae1;Hn;JNE	rj;LEAL	12(CX), R11;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	um;Dy;Gs;Axf;Qz;Ao;Jd;JNE	ul;Cq;Fj;Av;Ce;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	uk;Gk;Lq;Sy;Sz;Vl;Es;JNE	uj;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Fq;Hi;CMPL	R8, $40;JEQ	rh;Cn;Dv;Ic;Ad9;Dw;Lh;JMP	rj;rh:;As;Dn;ri:;CMPL	R11, $5;JNE	rj;LEAL	11(DI), R11;Ae1;Db;JNE	rj;LEAL	12(DI), R11;Ae1;Db;JEQ	hh;rj:;LEAL	12(CX), R11;Ab5;Gp;Dr;Ea;Dz;Iu;JLS	ui;Dy;Gs;AbH;Qz;Ao;Pg;JNE	uh;Uv;Cq;Fj;Av;Ce;Aw;Ab;Bx;Cw;Le;Ld;Hy;Ir;Jx;Ja;Rg;Mq;Px;Vy;rk:;Mq;MOVQ	DI, R15;Dl;Nf;Mg;Ml;Sj;Asm;Ai;Ca;Nk;rl:;MOVL	R11, 124(SP);MOVL	R10, 96(SP);AtX;MOVL	R8, 56(SP);Cz;Ct;JGE	rm;MOVQ	CX, 464(SP);Atr;MOVL	SI, 64(SP);AtF;Ah;Bh;Bf;Bg;MOVQ	464(SP), CX;Nk;Ci;Mg;Ml;Nf;Amy;Mq;Px;Cr;Ab;rm:;XORL	$1, SI;LEAL	8(R13), DX;MOVL	DX, 340(SP);AkV;MOVL	R8, 336(SP);JMP	ro;rn:;Lz;Mo;As;Eb;Av;Lf;Aw;Ab;Bx;Cw;Sj;XORL	$1, DI;Asr;Asq;Mg;Ml;Nf;Mq;Px;Ub;Da;ro:;MOVL	R12, 324(SP);MOVL	SI, 140(SP);Cz;Ct;JGE	rp;MOVQ	CX, 456(SP);MOVL	DI, 144(SP);Ah;Bh;Bf;Bg;MOVQ	456(SP), CX;Asr;In;Al7;Asq;Mg;Ml;Nf;Mq;Px;Cr;Ab;rp:;MOVL	(CX)(R15*1), R12;BTL	$0, DI;JCC	rr;CMPL	R12, $39;JEQ	rq;Bw;JMP	rs;rq:;LEAQ	(CX)(DX*1), DI;At;AkX;AnK;Aux;Apo;JLS	ug;Aur;Au;MOVQ	(R12)(DI*1), CX;MOVQ	8(R12)(DI*1), DI;Di;Akx;JNE	uf;Ai9;Mo;As;Vh;Av;Ce;Aw;Ab;Co;AfC;Rl;Cj;Gf;Dz;Ez;JLS	ue;Dy;Cg;Ms;Ns;Ao;Lv;JNE	ud;Al;Cm;Av;Aj;Aw;Ab;Bx;Cw;Fi;MOVL	(CX)(SI*1), R12;Asr;In;Asq;Mg;Ml;Nf;Mq;Px;Ld;JMP	rs;rr:;Ld;rs:;MOVL	DI, 320(SP);CMPL	R12, $39;JNE	rt;LEAQ	(CX)(R8*1), SI;Cj;AkX;AnK;Aux;CMPQ	R12, SI;JLS	uc;Aur;Cg;MOVQ	(R12)(SI*1), CX;MOVQ	8(R12)(SI*1), SI;Di;Akx;JEQ	rn;JMP	ub;rt:;CMPL	R12, $90;JLE	rz;Uw;ADDL	$-91, R12;JNE	ru;Kd;JMP	s2;ru:;AeM;JNE	rv;Ck;JMP	s3;rv:;CMPL	R12, $2;JNE	rw;Ef;JEQ	sm;Aco;JMP	s2;rw:;Qv;ADDL	$-123, R8;JNE	rx;ADDL	SI, R11;Uw;JMP	s2;rx:;Ks;JNE	ry;Db;JEQ	sm;Aay;Uw;JMP	s2;ry:;Uw;JMP	s2;rz:;AtG;ADDL	$-40, R12;JNE	s0;Ts;Aa;JMP	s4;s0:;AeM;JNE	s1;Ec;JEQ	sm;DECL	R10;Aa;JMP	s4;s1:;Er;JEQ	ta;Af3;s2:;Aa;s3:;Af1;s4:;MOVL	R10, 96(SP);MOVL	R11, 124(SP);MOVL	DX, 64(SP);AtX;Sl;MOVBLZX	(CX)(R8*1), R12;AeM;JEQ	t2;Mr;LEAL	11(R12), R8;AvX;Ih;JEQ	ss;LEAL	12(R12), R8;AvX;Ih;JEQ	s5;Ca;Abw;Asm;Vy;s5:;CMPL	SI, $36;JEQ	sj;Apm;JEQ	sh;Dq;JNE	s9;Er;JNE	s6;Le;JMP	s7;s6:;Ee;By;Fb;Mp;Ah;An;Ba;Ey;Dc;Cx;AdX;Ex;Cc;Mu;Kv;Cp;Qs;Sj;Mg;Ml;Nf;Mr;Mq;Px;s7:;Er;JEQ	s8;Ec;JEQ	sp;s8:;Awj;s9:;LEAL	-48(SI), R8;Ev;JCC	sa;Da;JMP	sb;sa:;Oj;Ie;St;Ah;An;Xo;Dc;Ds;Agc;Pw;Cc;Mu;Kv;Dg;Sj;Mg;Ml;Nf;Mr;Mq;Px;Kp;Qs;sb:;Er;JEQ	sc;Aiq;JMP	sg;sc:;Awj;CMPL	SI, $36;JNE	sd;Aiq;JMP	sg;sd:;CMPL	SI, $45;JNE	se;Aiq;JMP	sg;se:;Akv;JNE	sf;Aiq;JMP	sg;sf:;Da;sg:;AkV;ADDQ	CX, R8;Ll;Oj;Ie;AbM;AgZ;JLS	ua;AbK;Kq;Ai7;Aji;AuM;Akw;JNE	u9;MOVL	SI, 200(SP);AbI;Mo;As;Rc;Av;Ce;Aw;Ab;Co;Nr;Asl;MOVL	200(SP), DX;JMP	t9;sh:;Aqi;Aqm;Ll;Oj;Ie;AbM;AgZ;JLS	u6;AbK;Kq;Ai7;Aji;AuM;Akw;JNE	u5;At4;AbI;Mo;As;Rc;Av;Ce;Aw;Cm;Ap1;Ab;Aeq;Cj;Gf;Gr;Es;JLS	u4;Gq;Cg;La;Hd;Ajr;Ez;JNE	u3;Al;Av;Aj;Aw;Ds;Hc;Oy;Cc;JEQ	si;Dg;Mq;Px;Nb;Fc;Nf;Mg;Ml;Sj;Asm;Ai;Nk;Vy;si:;MOVL	340(SP), R8;Fs;Cj;Lg;Ad3;AdZ;Es;JLS	u2;AdY;Cg;Ai8;Hd;Di;Bc;JNE	u1;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;Nr;Asl;Ck;JMP	t9;sj:;Adt;Aqm;Ll;Oj;Ie;AbM;AgZ;JLS	u0;AbK;Kq;Ai7;Aji;MOVQ	Ty1(SB), R12;Akw;JNE	tz;Ajc;Mo;Rc;Av;Aj;Aw;Cm;Yi;Ab;Qa;Lk;Gf;Gl;Rs;JLS	ty;Gk;Lq;Sy;Sz;Vl;Es;JNE	tx;Cq;As;Av;Ce;Aw;Ab;Co;Dd;Ew;Fm;CMPL	CX, $40;JEQ	sr;Dh;JNE	sk;As;JMP	sl;sk:;Gh;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Lm;Cc;Jw;Iw;Cp;Go;Dd;sl:;Dh;JEQ	rk;JMP	sq;sm:;MOVL	l2+16(FP), DX;LEAL	11(DX), SI;MOVBLZX	(CX)(SI*1), SI;Er;JEQ	sn;MOVL	$11, DX;JMP	so;sn:;ADDL	$12, DX;MOVBLZX	(CX)(DX*1), DX;Ga;MOVL	$10, DX;MOVL	$12, SI;CMOVLNE	SI, DX;so:;Aqa;MOVW	DX, (CX)(SI*1);MOVL	348(SP), DX;MOVBLZX	(CX)(DX*1), CX;XORL	$1, CX;MOVL	324(SP), DX;ORL	DX, CX;Lo;Dn;sp:;Adt;Aer;Cj;Yj;Ko;Gr;Es;JLS	u8;Gq;Cg;La;Hd;Ao;Ph;JNE	u7;Al;Mo;Av;Aj;Aw;Cn;Jy;Ab;Qa;Hi;MOVW	$12, (CX);Gn;Dn;sq:;Cm;LEAL	4(BX), DI;MOVW	$12, (SI)(DI*1);AfC;Rl;Cj;Ahc;Ko;Gr;Es;JLS	tw;Gq;Cg;La;Hd;Ta;Ez;JNE	tv;Al;Av;Aj;Aw;Cx;Ex;Je;sr:;As;Rd;Dn;ss:;Apm;JNE	sw;Aqi;Aqm;Ll;Oj;Ie;AbM;AgZ;JLS	tu;AbK;Kq;Ai7;Aji;AuM;Akw;JNE	tt;At4;AbI;Mo;As;Rc;Av;Ce;Aw;Cm;Ap1;Ab;Aeq;Cj;Gf;Gr;Es;JLS	ts;Gq;Cg;La;Hd;Ajr;Ez;JNE	tr;Al;Av;Aj;Aw;Ds;Hc;Oy;Cc;JEQ	st;Dg;Mq;Px;Ca;Fc;Nf;Mg;Ml;Sj;Ub;Ai;Nk;Vy;st:;Oz;Abe;Ack;JNE	su;Dg;Mq;MOVQ	R8, R15;Ca;Fc;Nf;Mg;Ml;Sj;Ub;Ai;Nk;Vy;su:;CMPL	R9, $91;JNE	sv;Dg;Mq;MOVQ	R8, R15;Ca;Fc;Nf;Mg;Ml;Sj;Ub;Ai;Nk;Vy;sv:;Ass;Gu;Cj;Lg;Ad3;AdZ;Es;JLS	tq;AdY;Cg;Ai8;Hd;Di;Bc;JNE	tp;Cq;Dg;Cm;As;Av;Ce;Aw;Ab;Co;AfC;Rl;Cj;Gf;Dz;Ez;JLS	to;Dy;Cg;Ms;Ns;Ao;Lv;JNE	tn;Al;Cm;Av;Aj;Aw;Ab;Co;Nr;Cd;AdB;JMP	t9;sw:;CMPL	SI, $47;JEQ	t1;Dq;JEQ	sx;Aqi;Aer;Cj;Kg;Ea;Dz;Ez;JLS	tm;Dy;Cg;MOVQ	(R8)(SI*1), CX;AbQ;Di;Akx;JNE	tl;Lz;Mo;As;Eb;Av;Lf;Aw;Ab;Co;Nr;JMP	t0;sx:;Er;JNE	sy;Le;JMP	sz;sy:;Ee;By;Fb;Mp;Ah;An;Ba;Ey;Dc;Cx;AdX;Ex;Cc;Mu;Kv;Cp;Qs;Sj;Mg;Ml;Nf;Mr;Mq;Px;sz:;AkV;ADDQ	CX, R8;Ll;Oj;Ie;AbM;AgZ;JLS	tk;AbK;Kq;Ai7;Aji;AbT;CMPQ	BX, DI;JNE	tj;MOVL	SI, 128(SP);AbI;Mo;As;Rc;Av;Ce;Aw;Ab;Co;Nr;AhZ;Cs;JEQ	t0;Mq;Px;Ca;Fc;Nf;Mg;Ml;Ld;Ub;Ai;Nk;Vy;t0:;Ui;Fs;Cj;Lg;Ko;Gr;Es;JLS	ti;Gq;Cg;MOVQ	(DI)(SI*1), R9;Hd;Ao;Lv;JNE	th;Al;Cm;Av;Aj;Aw;Ab;Co;Nr;Cd;AdB;JMP	t9;t1:;Adt;Aer;Cj;Yj;Ko;Gr;Es;JLS	tg;Gq;Cg;La;Hd;Ao;Ph;JNE	tf;Al;Mo;Av;Aj;Aw;Cn;Jy;Ab;Qa;Hi;MOVW	$11, (CX);Asl;Dn;t2:;Dq;JEQ	t3;Da;JMP	t6;t3:;Er;JNE	t4;Le;JMP	t5;t4:;Ee;By;Fb;Mp;Ah;An;Ba;Ey;Dc;Cx;AdX;Ex;Cc;Mu;Kv;Cp;Qs;Sj;Sl;Mg;Ml;Nf;Mq;Px;t5:;Er;SETEQ	SIB;Kv;t6:;LEAL	8(R13), R12;ADDQ	CX, R12;MOVLQSX	(R12), R12;Oj;Ie;AbM;CMPQ	CX, R12;JLS	te;AbK;SHLQ	$4, R12;MOVQ	(CX)(R12*1), BX;MOVQ	8(CX)(R12*1), R12;Vk;CMPQ	BX, R8;JNE	td;MOVL	SI, 132(SP);MOVQ	(R12), SI;Mo;As;MOVQ	R12, DX;Av;Ce;Aw;Ab;Co;Nr;MOVL	132(SP), R8;Cs;JNE	t7;Atd;Cs;JNE	t8;Mq;Px;Ca;Fc;Nf;Mg;Jx;Sj;Ub;Ai;Nk;Vy;t7:;Atd;t8:;AfD;Gu;Cj;Lg;Ko;Gr;Es;JLS	tc;Gq;Cg;Aug;Hd;Ao;He;JNE	tb;Al;Cm;Av;Aj;Aw;Ab;Co;Nr;Cd;AdB;t9:;Mq;Px;MOVL	DX, R8;Fc;Nf;Mg;Ml;Sj;Wu;Ai;Nk;Vy;ta:;Iq;Pi;tb:;Fd;Ag;Af;tc:;Ae;td:;Vg;Dl;Ag;Af;te:;Ae;tf:;Ff;Ag;Af;tg:;Ae;th:;Gd;Ag;Af;ti:;Ae;tj:;Vg;Fc;Ag;Af;tk:;Ae;tl:;Dg;Ag;Af;tm:;Ae;tn:;Gd;Ag;Af;to:;Ae;tp:;Ag;Af;tq:;Ae;tr:;Ff;Du;Ag;Af;ts:;Ae;tt:;Vg;Ajo;Ag;Af;tu:;Ae;tv:;Ff;Du;Ag;Af;tw:;Ae;tx:;Ra;Du;Ag;Af;ty:;Ae;tz:;Vg;Ajo;Ag;Af;u0:;Ae;u1:;Ag;Af;u2:;Ae;u3:;Ff;Du;Ag;Af;u4:;Ae;u5:;Vg;Ajo;Ag;Af;u6:;Ae;u7:;Ff;Ag;Af;u8:;Ae;u9:;Vg;Ajo;Ag;Af;ua:;Ae;ub:;Dg;Ag;Af;uc:;Ae;ud:;Gd;Ag;Af;ue:;Ae;uf:;Dg;Ag;Af;ug:;Ae;uh:;Hs;Ag;Af;ui:;Ae;uj:;Ra;Du;Ag;Af;uk:;Ae;ul:;Hw;Ag;Af;um:;Ae;un:;Hs;Dl;Ag;Af;uo:;Ae;up:;Gd;Fc;Ag;Af;uq:;Ae;ur:;Ff;Du;Ag;Af;us:;Ae;ut:;Fd;Dl;Ag;Af;uu:;Ae;uv:;Ag;Af;uw:;Ae;ux:;Hs;Dl;Ag;Af;uy:;Ae;uz:;Hw;Ag;Af;v0:;Ae;v1:;Hs;Dl;Ag;Af;v2:;Ae;v3:;Fd;Ag;Af;v4:;Ae;v5:;Hs;Dl;Ag;Af;v6:;Ae;v7:;Cz;Ct;JGE	v8;Aea;Ah;Bh;Bf;Bg;AbL;Dd;Cr;Ab;v8:;Ui;Fs;Cj;Ay;Hl;Hk;Ii;JLS	ve;Hj;Cg;Sx;Pa;Di;He;JNE	vd;Cq;Cm;Cd;Av;Ce;Aw;Ab;Co;Dd;Ew;Cw;Dh;JNE	v9;As;JMP	va;v9:;Ee;By;Fb;Ah;An;Ba;Ey;Dc;Cx;El;Ex;Cc;Jw;Iw;Cp;Go;Dd;va:;Dh;JNE	v7;vb:;MOVL	(SI)(DI*1), R11;Cn;Dv;Ic;De;Dw;Cl;Lh;vc:;CMPL	R11, $10;JNE	f2;JMP	ev;vd:;Fd;Ag;Af;ve:;Ae;vf:;Ag;Af;vg:;Ae;vh:;Ag;Af;vi:;Ae;vj:;Ff;Du;Ag;Af;vk:;Ae;vl:;Hs;Dl;Ag;Af;vm:;Ae;vn:;Hs;Dl;Ag;Af;vo:;Ae;vp:;Fd;Dl;Ag;Af;vq:;Ae;vr:;Gd;Ag;Af;vs:;Ae;vt:;Ff;Fc;Ag;Af;vu:;Ae;vv:;Hw;Dl;Ag;Af;vw:;Ae;vx:;Gd;Du;Ag;Af;vy:;Ae;vz:;Ra;Du;Ag;Af;w0:;Ae;w1:;Ag;Af;w2:;Ae;Rf

TEXT ·Fn302(SB), $72-16
Pd;Pc;Ow;Ox;Bu;If;Of;MOVL	BX, l0+8(FP);Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;LEAL	8(BX), R8;MOVL	$0, (DI)(R8*1);LEAL	20(CX), R9;Al1;MOVL	BX, R10;MOVL	R9, (DI)(R10*1);LEAL	12(CX), R9;Al1;LEAL	16(BX), R10;MOVW	R9, (DI)(R10*1);LEAL	4(BX), R9;LEAL	12(BX), R10;Awk;MOVL	(R9)(DI*1), BX;Db;JNE	a3;Am8;Ai4;MOVL	R10, 52(SP);Lr;Ry;Axu;ADDQ	R11, DI;At;Fa;Ge;Gl;Rt;JLS	a8;Gk;Au;Auh;Hd;Tb;Jd;JNE	a7;Al;MOVL	$224, BX;Aq;Aj;Ar;Ds;Hc;Oy;Og;a1:;MOVQ	·_consts+96(SB), R11;ADDQ	R11, DI;At;Fa;Ge;Gl;Rt;JLS	a6;Gk;Au;Auh;Hd;MOVQ	Ty4(SB), SI;Tp;JNE	a5;Cq;MOVL	$224, CX;Aq;Ce;Ar;Eh;Mt;Aac;Ai;Jj;Vj;a2:;Fe;MOVL	$8, (SI)(DX*1);Mk;AhW;MOVL	DX, R8;Aip;AmP;Wt;Dg;Cn;MOVQ	DI, R10;MOVQ	SI, DI;Ad6;JMP	a4;a3:;Aa;a4:;LEAL	1(DX), R10;MOVL	R10, (DI)(R8*1);MOVL	BX, (DI)(R9*1);Zu;MOVQ	(DI)(R8*1), R8;IMUL3L	$28, DX, DX;LEAL	(DX)(BX*1), R9;Aqf;MOVL	(DI)(R10*1), R10;LEAL	(DX)(BX*1), R11;ApW;Jh;MOVL	R10, (DI)(R11*1);LEAL	(DX)(BX*1), R10;LEAL	24(R10), R10;Gj;MOVL	$0, (DI)(R10*1);ADDL	$16, CX;MOVL	(DI)(CX*1), CX;Fk;MOVL	CX, (DI)(R9*1);LEAL	(DX)(BX*1), CX;ApY;Fr;MOVQ	$0, (DI)(CX*1);LEAL	(DX)(BX*1), CX;AkR;Fr;MOVQ	R8, (DI)(CX*1);Ge;Jv;a5:;Hw;Du;Ag;Af;a6:;Ae;a7:;Hw;Ag;Af;a8:;Ae;Rf

TEXT ·Fn308(SB), $912-20
Pd;Pc;Ow;Ox;Fm;Hx;Of;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Hv;Ab;a0:;Zm;MOVL	SI, 124(SP);LEAL	-256(SI), R9;MOVL	R9, 364(SP);Agb;Uy;LEAL	64(BX), R11;AtB;LEAL	116(BX), R12;MOVL	R12, 212(SP);LEAL	92(BX), R13;MOVL	R13, 168(SP);LEAL	4(BX), R15;MOVL	R15, 276(SP);Uz;Ir;Og;a1:;MOVL	676(SP), AX;MOVB	$1, (SI)(AX*1);Cp;Cn;Aig;Abn;Ah2;Wl;Zc;De;AbS;Air;Cl;Em;a2:;AuH;MOVL	R9, 572(SP);Dr;Hx;Xz;Dl;Ah;Bh;Bf;Bg;Cn;Cl;Em;Air;Ve;Abn;Ah2;Wl;Zc;Hv;Ab;a3:;LEAL	166(BX), DI;MOVL	DI, 676(SP);Av3;CMPL	DX, $1;JNE	a8;LEAL	28(BX), CX;Awx;Db;JEQ	a8;MOVL	CX, 672(SP);MOVL	DX, 668(SP);LEAL	24(BX), DI;LEAL	56(BX), R12;LEAL	(R11)(R11*2), R13;SHLL	$3, R13;ADDL	(R10)(DI*1), R13;Adg;MOVL	R12, 120(SP);ADDL	$-20, R13;Aay;LEAL	52(BX), DI;MOVL	DI, 664(SP);LEAL	80(BX), R15;MOVL	R15, 660(SP);JMP	a5;a4:;ADDL	$-24, R13;Em;a5:;Dr;Hx;JGE	a6;MOVL	R11, 420(SP);MOVL	R13, 424(SP);Dl;Ah;Bh;Bf;Bg;MOVL	672(SP), CX;AdF;Cl;MOVL	664(SP), DI;Air;Ve;MOVL	420(SP), R11;MOVL	120(SP), R12;MOVL	424(SP), R13;MOVL	660(SP), R15;Hv;Ab;a6:;AwV;Am4;Yt;Apn;JCC	a7;ApJ;SHLL	$2, SI;ADDL	(R10)(DI*1), SI;Rk;Awf;INCL	(R10)(R15*1);a7:;Aay;CMPL	R11, $-1;JNE	a4;Em;Wl;Zc;a8:;LEAL	160(BX), CX;Awx;Acq;LEAL	148(BX), DI;CMPL	R11, $100;AqG;CMOVLEQ	R12, R11;AwV;MOVL	(R10)(DI*1), CX;Dh;JEQ	af;LEAL	4(CX), DI;Wi;Dq;JEQ	af;LEAL	8(BX), DI;LEAL	12(BX), R13;Mf;IMUL3L	$28, R13, R12;Avg;LEAL	-28(R12), DI;Jq;Wi;MOVL	DI, AX;Lw;BTL	$0, AX;JCS	a9;ADDL	$44, AX;Nv;SHRL	$2, AX;AgF;JMP	aa;a9:;SHRL	$3, AX;AgF;aa:;MOVQ	R8, 688(SP);Cc;JEQ	ab;Tc;JMP	ae;ab:;CMPL	R13, $2;JCS	ad;LEAL	-56(R12), R13;Hh;Mf;Mf;ADDL	$66, R13;Aal;Eq;AaH;Tc;JMP	ae;ac:;MOVL	R11, 416(SP);AtL;Lw;ADDL	$8, AX;Lw;LEAL	84(AX), R8;ADDL	$36, AX;Nv;LEAL	-8(R12), R11;Jh;Gz;IMULL	R13, AX;LEAL	(AX)(AX*1), R13;ADDL	(R10)(R8*1), R13;LEAL	(R13)(R11*2), R8;Dj;Xi;MOVL	416(SP), R11;AtT;JMP	ae;ad:;LEAL	20(BX), R13;Aal;ae:;LEAL	-48(SI), AX;LEAL	-32(SI), R8;MOVL	DI, (R10)(R8*1);Am6;Adh;LEAL	-28(SI), DI;MOVL	R8, (R10)(DI*1);LEAL	-36(SI), R8;MOVL	R13, (R10)(R8*1);LEAL	-16(R12), R8;Dj;Adh;LEAL	-40(SI), R13;MOVL	R8, (R10)(R13*1);LEAL	-24(R12), R8;Dj;MOVQ	(R10)(R8*1), R8;AfS;MOVQ	R8, (R10)(R12*1);LEAL	-48(SI), R8;Adh;LEAL	156(BX), R12;MOVL	R8, (R10)(R12*1);Ab;MOVQ	688(SP), R8;Rg;Wl;af:;ORL	R9, DX;BTL	$0, DX;JCS	b1;Dh;JEQ	ag;Db;JNE	ag;LEAL	4(CX), R9;Gi;Ef;JEQ	ag;Ahc;Ko;Gr;MOVLQSX	R9, R8;CMPQ	DI, R8;JLS	li;Gq;Kq;MOVQ	(DI)(R8*1), R9;MOVQ	8(DI)(R8*1), DX;Aeb;Bi;JNE	lh;Al;ADDL	$152, BX;Aq;Aj;Ar;Ds;Pw;Cc;JNE	b0;MOVQ	32(CX), R10;Dg;Em;Rg;Wl;Zc;De;Cl;ag:;LEAL	165(BX), R9;MOVL	R9, 672(SP);Av4;Hn;JEQ	ao;LEAL	8(BX), R11;LEAL	12(BX), CX;MOVL	(R10)(CX*1), DX;IMUL3L	$28, DX, DI;ADDL	(R10)(R11*1), DI;LEAL	-28(DI), R9;Fk;Gi;Af2;Lw;BTL	$0, AX;JCS	ah;ADDL	$44, AX;Nv;SHRL	$2, AX;AgF;JMP	ai;ah:;SHRL	$3, AX;AgF;ai:;Cc;JEQ	aj;Gt;JMP	am;aj:;CMPL	DX, $2;JCS	al;LEAL	-56(DI), AX;Jp;Lw;Lw;ADDL	$66, AX;Nv;Cc;JNE	ak;Gt;JMP	am;ak:;Am5;Im;AjK;Im;LEAL	84(DX), R13;ADDL	$36, DX;Re;LEAL	-8(DI), BX;AdJ;Awu;IMULL	DX, AX;AjO;ADDL	(R10)(R13*1), AX;LEAL	(AX)(BX*2), R13;Hh;Aal;Ai0;JMP	am;al:;LEAL	20(BX), AX;Nv;am:;MOVL	R11, 676(SP);MOVL	CX, 664(SP);MOVQ	R10, 896(SP);LEAL	-72(SI), DX;LEAL	-56(SI), R13;MOVL	R13, 660(SP);Aw4;Am7;MOVQ	R9, 784(SP);AhS;LEAL	-52(SI), BX;MOVL	BX, 656(SP);MOVL	R15, (R10)(BX*1);LEAL	-60(SI), R15;MOVL	R15, 652(SP);Ate;LEAL	-16(DI), AX;Jp;Lw;LEAL	-64(SI), BX;MOVL	BX, 648(SP);AwP;LEAL	-24(DI), AX;Jp;Axb;Ip;MOVQ	AX, (R10)(DX*1);MOVL	(R10)(CX*1), AX;LEAL	-96(SI), DX;CMPL	AX, $2;JGE	an;LEAL	-80(SI), AX;Auc;LEAL	-88(SI), AX;Auc;AmW;Auc;JMP	bu;an:;MOVL	AX, 412(SP);MOVL	(R10)(R11*1), DI;ADDL	$-2, AX;JEQ	br;MOVL	DX, 72(SP);MOVL	DI, 408(SP);MOVL	412(SP), R11;Apq;LEAL	(R11)(DI*1), R11;LEAL	-84(R11), R11;JMP	bl;ao:;LEAL	164(BX), DX;MOVL	DX, 664(SP);MOVBLZX	(R10)(DX*1), DI;Hz;JNE	aq;LEAL	28(BX), DI;Awy;Db;JEQ	ap;MOVL	DI, 660(SP);AiN;MOVQ	CX, 784(SP);LEAL	24(BX), R13;MOVL	R13, 656(SP);LEAL	84(BX), SI;MOVL	SI, 652(SP);LEAL	84(BX), R12;MOVL	R12, 648(SP);LEAL	56(BX), R9;At2;LEAL	52(BX), DX;Ats;LEAL	80(BX), R15;MOVL	R15, 636(SP);Ld;Nw;Gt;Acv;ap:;As;Ja;Dn;aq:;As;ar:;MOVL	CX, 572(SP);Gh;By;AdN;MOVL	$93, CX;Ah;An;Ba;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn321(SB);Dc;Cx;El;Ex;DECL	AX;JNE	at;MOVL	664(SP), R8;Pn;Md;JEQ	as;Az;JMP	av;as:;MOVB	$0, (SI)(R8*1);Az;LEAL	84(R8), R9;DECL	(SI)(R9*1);JMP	av;at:;Xp;JNE	aw;MOVL	664(SP), R8;Pn;Ef;JEQ	au;Az;JMP	av;au:;MOVB	$1, (SI)(R8*1);Az;LEAL	84(R8), R9;INCL	(SI)(R9*1);av:;MOVL	672(SP), AX;MOVB	$0, (SI)(AX*1);Cp;Cn;Aig;Abn;Ah2;Wl;Zc;De;AbS;Air;Cl;Em;Og;aw:;Az;Bm;AwO;Aby;DECL	R10;JEQ	az;AgP;JEQ	ax;MOVQ	SI, 888(SP);MOVL	R9, 672(SP);MOVL	R10, 268(SP);LEAL	8(R8), R12;Apq;ADDL	(SI)(R12*1), R11;ADDL	$-84, R11;Wm;MOVL	R12, R13;MOVQ	R13, 784(SP);Aty;JMP	b3;ax:;Ok;ay:;MOVL	AX, (SI)(R9*1);az:;Ec;AaC;LEAL	84(R8), AX;DECL	(SI)(AX*1);Cp;Cn;Aig;Abn;Ah2;Wl;Zc;De;AbS;Air;Cl;Em;Og;b0:;Dg;Em;Ir;De;b1:;Ai6;Ea;Aap;Af2;AbG;Jv;b2:;Aoe;b3:;Cz;Ct;JGE	b4;MOVL	R11, 504(SP);MOVL	R10, 264(SP);Cp;Ah;Bh;Bf;Bg;Cx;MOVQ	888(SP), SI;Az;MOVL	672(SP), R9;Asf;MOVL	504(SP), R11;Wm;MOVQ	784(SP), R13;Cr;MOVL	268(SP), AX;b4:;LEAL	28(R11), R15;Hb;Al0;Al0;Aaq;JCS	b5;ADDL	$44, R15;Agp;Aaq;JCS	b9;SHRL	$2, R15;AgH;JMP	b6;b5:;BTL	$1, R15;JCS	b9;SHRL	$3, R15;AgH;b6:;Mv;JNE	b7;AiY;Al0;Al0;ADDL	$66, R15;Agp;Mv;JEQ	b7;MOVL	(SI)(R13*1), CX;ADDL	$8, CX;Abc;LEAL	84(CX), DI;Aom;Au1;LEAL	48(R11), R12;Ji;MOVL	(R12)(SI*1), R12;IMULL	CX, R15;ADDL	R15, R15;ADDL	(SI)(DI*1), R15;LEAL	(R15)(R12*2), R12;Ji;Ax8;Lc;JNE	b8;Wm;b7:;DECL	R10;Hm;JNE	b2;AiL;Ok;AaE;b8:;Wm;b9:;Qu;AiL;Ut;AaE;ba:;MOVL	CX, (R10)(DI*1);Kx;JMP	ar;bb:;ADDL	$24, AX;MOVQ	784(SP), CX;Nl;Anj;As0;bc:;MOVL	AX, 496(SP);MOVL	DI, 548(SP);MOVL	R11, 256(SP);Dr;Hx;JGE	bd;MOVQ	R10, 880(SP);MOVL	BX, 500(SP);Ab;Dl;Ah;Bh;Bf;Bg;MOVQ	784(SP), CX;AmE;MOVL	500(SP), BX;As0;MOVL	548(SP), DI;AfN;MOVQ	880(SP), R10;AsY;Nl;Aiz;Hv;MOVL	496(SP), AX;bd:;Nd;Aor;Mf;LEAL	(AX)(R13*1), R11;LEAL	14(R11), R11;Jh;Xh;ApA;SHLL	$2, R11;ADDL	(R10)(CX*1), R11;Aol;Xh;LEAL	(R13)(AX*1), CX;CMPL	R11, $65535;JEQ	bf;LEAL	(AX)(R13*1), SI;LEAL	12(SI), SI;Fw;Ajx;ADDL	R11, SI;AwA;Akh;JCC	bg;LEAL	(R13)(AX*1), SI;LEAL	4(SI), SI;Fw;Yt;AlX;Akh;JLS	be;ApJ;SHLL	$2, SI;ADDL	(R10)(DX*1), SI;Rk;Awf;INCL	(R10)(R15*1);be:;INCL	DI;JMP	bj;bf:;MOVL	(R10)(SI*1), R11;LEAL	(AX)(R13*1), R15;LEAL	12(R15), R15;Hb;AbX;Akf;JCS	bi;Db;JEQ	bi;Aiz;bg:;Dq;JEQ	bh;IMUL3L	$-24, DI, SI;ADDL	R13, SI;LEAL	(SI)(AX*1), R11;LEAL	(R13)(AX*1), R15;ApZ;Hb;Aja;LEAL	(SI)(AX*1), DX;LEAL	16(DX), DX;Ip;Axq;LEAL	(R13)(AX*1), DX;LEAL	8(DX), DX;Ip;Ww;LEAL	(SI)(AX*1), SI;Aqj;Fw;Axl;Lx;Ww;AtD;Axl;AmE;Aiz;JMP	bj;bh:;Ld;JMP	bj;bi:;Gh;Ab;By;Cl;Ah;An;Ba;CALL Fn312(SB);Ab;Agb;Fm;MOVL	548(SP), DI;INCL	DI;MOVL	496(SP), AX;AmE;AfN;AsY;Aiz;Qm;bj:;Or;Acp;JNE	bb;MOVL	660(SP), AX;Aws;SUBL	DI, CX;MOVL	664(SP), DX;Em;Nn;MOVL	672(SP), R9;Rg;Wl;Zc;Atk;Ab;Cl;Dn;bk:;Aoe;So;Up;bl:;Dr;Hx;JGE	bm;MOVL	R11, 568(SP);MOVL	AX, 216(SP);Ab;Dl;Ah;Bh;Bf;Bg;MOVL	72(SP), DX;MOVL	648(SP), BX;Em;MOVL	408(SP), DI;AnA;Ajm;MOVL	568(SP), R11;Rg;As2;Up;Hv;MOVL	216(SP), AX;bm:;Kx;Nd;Nd;ADDL	$66, CX;Xg;Dh;JEQ	bn;AhS;AjM;Kh;LEAL	84(R15), R12;ADDL	$36, R15;AbX;LEAL	48(R11), R13;Hh;Mf;IMULL	R15, CX;LEAL	(CX)(CX*1), R15;Avi;LEAL	(R15)(R13*2), R12;Ji;Aef;Lc;JNE	bs;Rg;As2;bn:;LEAL	28(R11), CX;MOVL	CX, R15;Kh;Kh;Aaq;JCS	bo;ADDL	$44, R15;AbX;AgH;JMP	bp;bo:;SHRL	$1, R15;AgH;bp:;Mv;JNE	bq;DECL	AX;JNE	bk;So;AiE;Up;JMP	br;bq:;AiE;Up;Uu;So;br:;Gt;JMP	bt;bs:;LEAL	28(R11), DI;As2;AfW;bt:;LEAL	4(DI), R11;Gz;Aqg;Nd;LEAL	12(DI), R15;Kh;Gi;LEAL	-76(SI), R12;Aw3;Zv;Gi;LEAL	-80(SI), R12;Aw3;LEAL	-84(SI), R9;AwR;LEAL	-88(SI), R9;AtK;LEAL	-92(SI), R9;AwS;MOVL	DX, R9;AtA;So;AnA;AiE;Rg;Up;bu:;LEAL	-80(SI), AX;Lw;MOVL	AX, 492(SP);Cc;JEQ	c6;LEAL	-88(SI), DX;Im;LEAL	-116(SI), DI;MOVL	DX, (R10)(DI*1);LEAL	-92(SI), R9;Gi;LEAL	-120(SI), R11;MOVL	R9, (R10)(R11*1);AfR;Anp;BTL	$0, R11;JCC	bv;LEAL	-112(SI), AX;AtV;LEAL	-96(SI), R9;Gi;LEAL	-104(SI), AX;AtV;SHRQ	$56, R11;LEAL	-108(SI), AX;ADDL	R11, DX;MOVL	DX, (R10)(AX*1);JMP	bw;bv:;LEAL	-96(SI), AX;Lw;LEAL	-104(SI), CX;MOVL	AX, (R10)(CX*1);LEAL	20(R11), CX;Nd;LEAL	-112(SI), R15;ADDL	CX, R9;MOVL	R9, (R10)(R15*1);LEAL	24(R11), R15;LEAL	-108(SI), R9;ADDL	$16, R11;Dh;CMOVLNE	R12, DX;ADDL	(R10)(R15*1), DX;MOVL	DX, (R10)(R9*1);Gz;So;Up;AiM;bw:;MOVQ	R8, 776(SP);LEAL	-100(SI), AX;Aow;AtV;LEAL	-104(SI), R9;Awt;AtL;Ou;LEAL	108(R15), DX;Im;Gi;AoP;JCS	bx;SETEQ	DL;Wd;Pe;AjC;Tz;TESTL	DX, CX;JNE	bx;Ja;Mz;bx:;LEAL	-112(SI), DX;Im;Abh;Ss;Nd;AeD;JCS	c2;LEAL	-108(SI), AX;LEAL	96(R15), R8;Lw;Adh;AeD;Rz;Akp;JCC	by;AiC;Abh;Acx;by:;Pe;JEQ	bz;AiC;Agf;Ja;Mz;bz:;AeD;JEQ	c0;AiC;Agf;Ja;Mz;c0:;Akp;JEQ	c1;AiC;Agf;Ja;Mz;c1:;AiC;Abh;c2:;LEAL	112(R15), R11;Gz;Pe;JHI	c3;Agf;Ja;Mz;c3:;LEAL	-120(SI), R9;Fk;Gi;LEAL	100(R15), R11;Gz;Pe;JLS	c4;Agf;Ae2;Mz;c4:;Ael;Awy;LEAL	104(R15), CX;AaV;Nd;CMPL	CX, R11;SETHI	R11B;Ua;ANDL	R9, R11;Agf;c5:;So;AfT;AiX;AiE;JMP	c7;c6:;Ck;c7:;MOVL	(R10)(BX*1), DI;LEAL	-140(SI), BX;MOVL	DI, (R10)(BX*1);LEAL	-68(SI), AX;Lw;LEAL	-144(SI), R9;AwR;MOVL	(R10)(R13*1), R9;Axc;MOVQ	R9, 680(SP);Aap;MOVL	R9, 484(SP);Ef;JEQ	c8;LEAL	-136(SI), R13;MOVL	AX, (R10)(R13*1);LEAL	-72(SI), R13;Mf;LEAL	-128(SI), AX;MOVL	R13, (R10)(AX*1);MOVQ	680(SP), R11;SHRQ	$56, R11;LEAL	-132(SI), AX;ADDL	R11, DI;MOVL	DI, (R10)(AX*1);Acy;c8:;LEAL	-72(SI), R13;Mf;LEAL	-128(SI), R11;MOVL	R13, (R10)(R11*1);MOVQ	680(SP), R9;LEAL	20(R9), CX;Nd;LEAL	-136(SI), R11;ADDL	CX, AX;AwQ;LEAL	24(R9), AX;LEAL	-132(SI), R11;ADDL	$16, R9;Dh;CMOVLNE	R12, DI;ADDL	(R10)(AX*1), DI;MOVL	DI, (R10)(R11*1);AlX;So;Qp;c9:;MOVL	DX, 488(SP);LEAL	-124(SI), AX;ADDL	R13, R11;MOVL	R11, (R10)(AX*1);Ga;AcL;Fl;Ja;Acz;ca:;LEAL	-128(SI), R11;MOVL	(R10)(AX*1), R13;Fl;LEAL	108(R12), DI;Wi;Gz;CMPL	DI, R13;JCS	cc;SETEQ	DIB;Iw;Aau;SETEQ	DL;Wd;TESTL	DI, DX;JNE	cb;Ja;Acz;cb:;Asx;cc:;LEAL	-136(SI), DI;Wi;MOVL	168(SP), R9;Fk;Gi;AgW;JCS	ch;LEAL	-132(SI), DX;LEAL	96(R12), CX;Im;Nd;AgW;JNE	cd;AeD;JCC	cd;So;Asx;JMP	ch;cd:;Aau;JEQ	ce;So;Qp;Ja;Acz;ce:;AgW;JEQ	cf;So;Qp;Ja;Acz;cf:;AeD;JEQ	cg;So;Qp;Ja;Acz;cg:;So;Asx;ch:;LEAL	112(R12), R9;Gi;AgY;JHI	ci;Qp;Ja;Acz;ci:;LEAL	-144(SI), R9;Fk;Gi;LEAL	100(R12), R11;Gz;Pe;JLS	cj;Qp;Ae2;Acz;cj:;Ael;Aww;LEAL	104(R12), R13;AaV;Mf;Aau;SETHI	R11B;Ua;ANDL	R9, R11;Qp;ck:;MOVL	R11, 480(SP);LEAL	-128(SI), R13;Lw;LEAL	132(R12), DX;Im;LEAL	-144(SI), DI;Mf;AeK;JCS	cl;AjC;Tz;Aj3;AjD;Ua;TESTL	CX, R11;JNE	cl;As;Ru;cl:;LEAL	-136(SI), CX;Nd;Afw;AfV;Gi;AgV;JCS	cq;ADDL	$-132, SI;LEAL	120(R12), R15;Yt;Kh;AgV;JNE	cm;Ao4;JCC	cm;Em;Up;Tt;cm:;Aj3;JEQ	cn;Em;Qp;Up;As;Ru;cn:;AgV;JEQ	co;Em;Qp;Up;As;Ru;co:;Ao4;JEQ	cp;Em;Qp;Up;As;Ru;cp:;Em;Up;cq:;LEAL	136(R12), R9;Gi;CMPL	R9, R13;JHI	cr;Qp;As;Ru;cr:;Zv;Gi;LEAL	124(R12), CX;Nd;Aj6;JLS	cs;Qp;Cd;Ru;cs:;Ael;Awv;LEAL	128(R12), SI;AaV;Yt;CMPL	SI, CX;SETHI	CL;Tz;ANDL	R9, CX;Em;Qp;ct:;AoQ;JLS	cu;Abj;Gt;AcA;cu:;AmT;Gz;Abj;Am2;Im;AoP;JCS	cw;JEQ	cv;Gt;AcA;cv:;Aww;LEAL	120(R12), DX;Im;AoP;JLS	cw;Gt;AcA;cw:;LEAL	136(R12), R11;Gz;CMPL	R11, AX;JCC	cx;Gt;AcA;cx:;LEAL	-136(SI), R11;Gz;LEAL	124(R12), AX;Lw;AgL;JLS	cy;Ok;AcA;cy:;AjD;LEAL	-132(SI), AX;Lw;LEAL	128(R12), DX;Ua;Im;AeK;SETCC	AL;Aqz;ANDL	R11, AX;cz:;Cc;JNE	d0;Gt;JMP	fx;d0:;LEAL	164(R12), R11;Ak1;Hn;JEQ	d1;Gt;JMP	fx;d1:;MOVWLZX	(R10)(R15*1), R11;Db;JEQ	d2;MOVQ	680(SP), R15;Js;Ya;d2:;Ef;JNE	d4;MOVQ	680(SP), R15;LEAL	40(R15), AX;Nv;d3:;Aj0;JNE	d5;Db;Am2;Nl;MOVL	$65535, AX;JMP	d6;d4:;MOVQ	680(SP), AX;AuC;ANDL	$65280, R15;SHRL	$8, R15;Am5;AuC;AmW;d5:;Am2;Nl;MOVL	(R10)(R13*1), BX;ADDL	$8, BX;Awu;ADDL	$76, BX;MOVWLZX	AX, AX;AjO;ADDL	(R10)(BX*1), AX;Jp;Nv;Db;d6:;JNE	d8;Ef;JNE	d7;LEAL	44(R15), R11;Xh;SHRL	$1, R11;AgG;Ef;JMP	db;d7:;MOVQ	R15, R11;SHRL	$2, R11;AgG;Ef;JMP	db;d8:;Sq;Ab2;JNE	d9;Ef;MOVL	$0, R11;JMP	db;d9:;Hn;JNE	da;Ef;Ae2;JMP	db;da:;Mf;ADDL	$8, R13;Mf;ADDL	$72, R13;LEAL	(BX)(BX*2), BX;ADDL	(R10)(R13*1), BX;LEAL	1(BX), R13;MOVBLZX	(R10)(R13*1), R13;Eq;SETNE	R13B;MOVBLZX	R13B, R11;Ef;db:;AaI;LEAL	44(R15), R9;Vm;SHRL	$9, R9;Aap;JMP	dd;dc:;SHRL	$5, R15;AgH;Am7;dd:;MOVL	CX, 564(SP);MOVL	AX, 224(SP);MOVL	R11, 544(SP);MOVL	R9, 404(SP);LEAL	-168(SI), R13;Aw7;LEAL	-176(SI), R13;Aw7;LEAL	-180(SI), R13;MOVL	R13, 656(SP);MOVL	$8, (R10)(R13*1);LEAL	-150(SI), R15;LEAL	-145(SI), BX;LEAL	-146(SI), DI;LEAL	-147(SI), DX;LEAL	-180(SI), R9;AdJ;MOVQ	BX, 768(SP);MOVB	$0, (R10)(BX*1);Jq;MOVB	$0, (R10)(DI*1);Fk;Hb;MOVQ	R15, 760(SP);Ip;MOVQ	DX, 752(SP);MOVL	(R10)(R9*1), BX;MOVL	$0, (R10)(R9*1);MOVW	$0, (R10)(R15*1);MOVB	$0, (R10)(DX*1);Zn;MOVL	(R10)(R15*1), DX;MOVL	DX, 220(SP);DECL	DX;JNE	de;Amq;Ef;JMP	f7;de:;MOVQ	DI, 744(SP);MOVQ	R9, 736(SP);MOVL	BX, 116(SP);MOVQ	784(SP), R11;Gz;AjL;MOVL	676(SP), R13;Mf;MOVL	R13, 232(SP);Gz;MOVL	R11, 560(SP);MOVL	220(SP), R12;Ir;JMP	dg;df:;Zb;Um;Sq;Em;Kl;Am5;AbB;MOVL	528(SP), R12;Zn;dg:;MOVL	DX, 528(SP);Dr;Hx;JGE	dh;MOVL	R12, 668(SP);Ai4;Ab;Dl;Ah;Bh;Bf;Bg;MOVL	528(SP), DX;MOVL	116(SP), BX;Ad0;Aip;Ajm;MOVL	560(SP), R11;MOVL	668(SP), R12;Ah6;Zn;Hv;dh:;MOVQ	R8, 728(SP);IMUL3L	$28, DX, CX;IMUL3L	$28, R12, AX;Avr;LEAL	-56(AX), AX;Jp;Lw;MOVL	(R10)(AX*1), DX;ADDL	$66, DX;Re;Avt;Ga;JEQ	di;LEAL	84(R11), BX;LEAL	36(R11), R8;Xi;IMULL	R8, DX;LEAL	(DX)(DX*1), R8;ADDL	(R10)(BX*1), R8;Ana;Age;JMP	dj;di:;Aa;dj:;Fw;Yt;AwB;Aey;JCS	dk;LEAL	44(BX), R8;Xi;SHRL	$2, R8;Aao;JMP	dl;dk:;MOVL	BX, 448(SP);SHRL	$3, BX;ANDL	$1, BX;Zs;MOVL	448(SP), BX;dl:;Cs;JEQ	dm;Aey;Rv;dm:;Ga;JNE	dn;Aey;Rv;dn:;LEAL	(CX)(R13*1), R8;LEAL	20(R8), R8;Dj;Adh;LEAL	(DX)(R8*2), R8;Dj;Xi;Cs;JNE	dq;Aey;do:;JCS	dp;ADDL	$40, BX;MOVWLZX	(R10)(BX*1), R8;JMP	dq;dp:;ANDL	$65280, BX;SHRL	$8, BX;Zs;dq:;MOVWLZX	R8, BX;MOVL	BX, 228(SP);ADDL	$-65534, BX;JNE	dr;Sf;Oo;Py;Pu;AcC;dr:;CMPL	BX, $1;JNE	ds;MOVL	(R10)(R15*1), R8;CMPL	R8, R12;JNE	f5;Sf;Oo;Py;Pu;AcC;ds:;LEAL	72(R11), BX;MOVL	228(SP), R11;Apz;Kh;ADDL	(R10)(BX*1), R11;Akk;JEQ	dt;Pt;Aqs;Ab9;JCS	f6;dt:;ADDL	$2, R11;Ak1;BTL	$0, R11;JCS	du;Sf;Oo;Py;Pu;AcC;du:;Oo;AgY;JCS	dv;Sf;Py;Pu;AcC;dv:;LEAL	1(R9), R12;Py;MOVL	R12, (R10)(R15*1);Sf;LEAL	(BX)(R9*2), R9;LEAL	-176(R9), R9;Fk;MOVW	R8, (R10)(R9*1);dw:;MOVL	CX, 668(SP);MOVL	R12, 632(SP);MOVBLZX	(R10)(DI*1), R8;Cs;JEQ	dx;Age;JMP	en;dx:;MOVL	(R10)(AX*1), R8;ADDL	$36, R8;AwC;Adh;Rm;JCS	dy;ADDL	$44, R9;Vm;SHRL	$2, R9;Aap;JMP	dz;dy:;Aoa;Aap;dz:;LEAL	(R13)(CX*1), R15;ApZ;Hb;Kh;LEAL	1(R15), R11;Akq;JHI	e0;Oo;Py;Age;JMP	en;e0:;MOVL	R15, 436(SP);MOVQ	SI, 720(SP);MOVQ	AX, 712(SP);MOVL	DX, 452(SP);LEAL	(CX)(R13*1), R11;LEAL	20(R11), R11;Jh;SHLL	$3, R15;MOVL	436(SP), R13;NOTL	R13;AjM;ADDL	R8, R13;Uw;AsE;LEAL	72(R12), BX;MOVL	BX, 652(SP);Ef;Ael;AaV;Avh;Iy;Age;JMP	e2;e1:;Lc;AjC;Tz;ADDL	CX, R9;AjM;AmG;AmD;AsE;e2:;Dr;Hx;JGE	e3;MOVL	R15, 432(SP);MOVL	R9, 428(SP);MOVL	R13, 184(SP);Ab;Dl;Ah;Bh;Bf;Bg;MOVL	452(SP), DX;AmF;MOVQ	720(SP), SI;Ad0;MOVL	428(SP), R9;Ajm;AsE;Ama;MOVL	432(SP), R15;Hv;MOVQ	712(SP), AX;e3:;Aws;LEAL	36(CX), R11;Gz;SHLL	$3, R11;SUBL	R11, CX;LEAL	(CX)(R15*1), R11;Jh;Gz;Kx;AgG;Db;JNE	e4;LEAL	44(CX), R12;Aef;SHRL	$2, R12;ANDL	$1, R12;JMP	e5;e4:;MOVL	CX, 628(SP);SHRL	$3, CX;Ab6;Wu;MOVL	628(SP), CX;e5:;Lc;JEQ	e6;Db;JMP	e8;e6:;Ga;JNE	e7;Db;JMP	e8;e7:;LEAL	(DX)(R9*2), R12;Ji;Aef;Lc;JNE	ea;Db;e8:;JNE	e9;LEAL	40(CX), R12;Aef;AcE;e9:;Wu;ANDL	$65280, R12;SHRL	$8, R12;ea:;MOVWLZX	R12, R12;MOVL	R12, 180(SP);ADDL	$-65534, R12;Cy;Db;JMP	ec;eb:;AeM;JEQ	el;MOVL	180(SP), R12;AkE;ADDL	(R10)(BX*1), R12;AdM;Av1;Aey;JCS	ef;Db;AmF;ec:;JNE	ei;LEAL	36(CX), R11;Gz;Db;JNE	ed;Aag;Rw;ed:;LEAL	48(CX), R11;Gz;Db;Vz;Aag;Rw;ee:;Aag;AvR;LEAL	52(CX), R12;Adg;Lc;JEQ	eg;JMP	em;ef:;INCL	R12;Aqs;Dl;MOVQ	768(SP), R8;MOVB	$1, (R10)(R8*1);Ab9;JCS	ek;Db;JNE	eh;De;Aag;AmF;eg:;LEAL	44(CX), R12;Aef;SHRL	$2, R12;ANDL	$1, R12;JMP	ej;eh:;De;AmF;ei:;SHRL	$3, CX;Ab6;Aag;Wu;ej:;DECL	R13;JNE	e1;AmG;Sf;Oo;Un;Ah6;Py;JMP	en;ek:;De;Aag;JMP	em;el:;MOVQ	768(SP), R9;MOVB	$1, (R10)(R9*1);MOVQ	R9, R11;em:;MOVB	$1, (R10)(DI*1);AmG;Sf;Oo;Un;Ah6;Py;en:;AwC;Rm;JCS	eo;ADDL	$44, R9;Vm;SHRL	$2, R9;Aap;JMP	ep;eo:;Aoa;Aap;ep:;Ef;JEQ	eq;Amv;Yc;eq:;Amv;LEAL	32(R9), DX;Im;Ga;JEQ	f4;LEAL	68(R9), DX;Im;LEAL	64(R9), SI;Yt;Lw;ADDL	$66, AX;Nv;LEAL	(SI)(AX*4), R15;Hb;AbX;LEAL	(DX)(R15*4), R15;LEAL	(SI)(AX*4), AX;Ap0;Jp;Nv;Ajh;MOVWLZX	(R10)(R11*1), SI;LEAL	(R15)(AX*4), DX;MOVL	DX, 176(SP);Er;JNE	ey;Cc;JNE	er;Oo;Py;Yc;er:;MOVL	R15, 316(SP);MOVL	AX, 628(SP);Avt;LEAL	20(SI), SI;Fw;MOVQ	SI, 720(SP);JMP	et;es:;Ad0;et:;Dr;Hx;JGE	eu;MOVL	R15, 444(SP);Ab;Dl;Ah;Bh;Bf;Bg;AmG;Ar6;Sf;MOVQ	720(SP), SI;Amv;Ajm;Ajh;Un;Ah6;MOVL	444(SP), R15;Hv;MOVL	628(SP), AX;eu:;LEAL	3(R15), DI;Jq;Aqr;Dq;JNE	ev;LEAL	2(R15), DI;Jq;Aqr;AwB;CMPL	BX, DI;JEQ	ew;Sf;ev:;Aop;CMPL	DX, R15;JHI	es;Ad0;Oo;Py;Yc;ew:;Hb;AbX;MOVW	R15, (R10)(R11*1);Mv;JNE	ex;Sf;Ad0;Oo;Py;Yc;ex:;Sf;Ad0;AtM;MOVL	316(SP), R15;ey:;Cc;JNE	ez;Oo;Py;Yc;ez:;MOVL	SI, 172(SP);LEAL	(CX)(R13*1), AX;LEAL	20(AX), AX;Jp;MOVQ	AX, 720(SP);f0:;Dr;Hx;JGE	f1;MOVL	R15, 524(SP);Ab;Dl;Ah;Bh;Bf;Bg;Ar6;Sf;MOVL	172(SP), SI;Ad0;Amv;Ajm;Ajh;Un;Ah6;MOVL	524(SP), R15;Hv;MOVQ	720(SP), AX;f1:;AbC;Xg;CMPL	SI, CX;JNE	f2;LEAL	2(R15), CX;Fr;Av2;Awt;CMPL	R11, CX;JCS	f3;Ajh;f2:;Aop;CMPL	DX, R15;JHI	f0;Oo;Py;Yc;f3:;MOVQ	752(SP), R11;AvR;Oo;Py;f4:;MOVL	528(SP), R15;Vv;JNE	df;JMP	lg;f5:;Amq;Ef;Zb;Um;Em;Ain;Fl;Nl;Age;JMP	f7;f6:;Amq;Ef;Zb;Um;Em;Ain;Fl;Nl;Zn;Age;f7:;JEQ	fb;LEAL	-84(SI), DX;Im;MOVWLZX	DX, BX;Lr;JNE	f8;Fk;Gi;Rm;JCS	f9;Agz;MOVWLZX	(R10)(R9*1), DX;f8:;MOVWLZX	DX, R9;Apj;JNE	fa;Yl;JMP	fc;f9:;ANDL	$65280, R9;Aoc;Uz;fa:;LEAL	-76(SI), R9;Gi;ADDL	$8, R9;Gi;ADDL	$76, R9;MOVWLZX	DX, DX;ADDL	DX, DX;Avk;MOVL	DX, R9;Vm;Apj;Ael;AaV;JMP	fc;fb:;Ir;fc:;MOVL	R9, 520(SP);AfX;MOVQ	DX, 768(SP);ArH;LEAL	160(BX), DI;Ajw;Aj0;JEQ	fe;Dq;Xx;MOVL	(R10)(R13*1), DI;MOVL	DI, 652(SP);LEAL	-150(SI), R11;MOVL	488(SP), R15;XORL	$1, R15;ORL	R9, R15;MOVL	R15, 668(SP);Xh;MOVL	R11, 632(SP);Aqk;At2;LEAL	88(R12), DX;Ats;Tc;Rg;AfF;JMP	l8;fd:;Ld;fe:;LEAL	76(BX), R11;Gz;MOVL	R11, 200(SP);SUBL	DI, R11;Db;JEQ	fv;LEAL	60(BX), R15;LEAL	72(BX), DX;Kh;Im;Hn;JEQ	fj;MOVL	R15, 400(SP);MOVL	DX, 396(SP);MOVQ	R10, 872(SP);MOVL	BX, 540(SP);JMP	fg;ff:;MOVL	R13, R11;Uu;Um;Nl;fg:;MOVL	R11, 300(SP);Dr;Hx;JGE	fh;MOVL	DI, 304(SP);Ab;Dl;Ah;Bh;Bf;Bg;MOVL	396(SP), DX;AdA;Em;MOVL	304(SP), DI;MOVL	520(SP), R9;MOVQ	872(SP), R10;MOVL	300(SP), R11;Fl;MOVL	400(SP), R15;Hv;Zb;fh:;SHRL	$1, R11;LEAL	(R11)(DI*1), CX;LEAL	(CX)(CX*1), R13;ApB;ADDL	DX, R13;Hh;Aal;AvH;LEAL	(R15)(R13*4), R13;Hh;Aal;Aj3;JHI	fi;Go;fi:;Aib;SUBL	R11, R13;AgQ;JHI	ff;Nl;Uu;fj:;Avv;Apz;LEAL	(DX)(R11*1), CX;Fr;Xg;LEAL	(CX)(CX*4), CX;LEAL	(R15)(CX*4), CX;Fr;Xg;Aj2;JLS	fl;INCL	DI;MOVL	200(SP), R13;AoZ;JHI	fk;Nl;JMP	fl;fk:;LEAL	(DX)(R11*1), R11;Aqe;Jh;Xh;ApA;AvK;Jh;AxY;Nl;fl:;Aj2;JEQ	fm;Um;AbP;Zn;JMP	fv;fm:;Avv;AvA;LEAL	84(R12), R13;Mf;MOVL	R13, 112(SP);ADDL	DX, CX;Lx;Re;Apy;LEAL	(R15)(DX*4), AX;LEAL	12(AX), AX;Jp;Nv;ADDL	$-150, SI;MOVL	488(SP), R13;XORL	$1, R13;ORL	R13, R9;MOVL	R9, 668(SP);LEAL	(R15)(DX*4), R13;MOVWLZX	(R10)(SI*1), R15;MOVL	R15, 632(SP);Apz;Aqe;LEAL	88(R12), DX;MOVL	DX, 652(SP);MOVL	112(SP), R12;SUBL	AX, R12;MOVL	R12, 628(SP);Asw;Amd;JMP	fo;fn:;ADDL	$6, R11;AfZ;MOVL	R12, R13;AsU;fo:;MOVL	CX, 292(SP);Atp;MOVL	R11, 296(SP);Dr;Hx;JGE	fp;MOVQ	R10, 864(SP);MOVL	BX, 440(SP);MOVL	R13, 196(SP);Ab;Dl;Ah;Bh;Bf;Bg;Ash;AdE;MOVL	440(SP), BX;Amd;Fv;As3;MOVQ	864(SP), R10;AfA;AsU;MOVL	196(SP), R13;MOVL	632(SP), R15;Hv;Asw;fp:;Jy;Av2;AeB;JEQ	fq;Rm;JCS	ft;JMP	fr;fq:;Cc;JEQ	ft;fr:;Aoo;Aal;Eq;JEQ	fs;CMPL	R13, R15;JNE	ft;fs:;MOVL	(R10)(DX*1), R13;CMPL	R13, R12;JCS	ft;Gh;Ab;By;Cl;Ash;Ah;An;Ba;CALL Fn315(SB);Ab;Agb;Fm;AbP;ArH;Asw;AdE;Amd;Fv;As3;AfA;AsU;MOVL	632(SP), R15;ft:;LEAL	1(DI), R13;LEAL	76(BX), CX;Nd;AgM;JEQ	fu;LEAL	72(BX), CX;Nd;ADDL	R11, CX;LEAL	60(BX), DI;Wu;Aef;AvF;SHLL	$2, R12;Avg;Zx;Ajw;CMPL	SI, DI;JEQ	fn;MOVL	SI, AX;Um;AbP;Em;Fl;Nl;Zn;JMP	fv;fu:;MOVL	SI, AX;Um;AbP;Em;Fl;Nl;Zn;fv:;LEAL	28(R12), R9;AlX;Db;JEQ	fw;MOVL	R9, 656(SP);Aj0;AjD;LEAL	-147(SI), BX;LEAL	-146(SI), DI;LEAL	-145(SI), R15;LEAL	-150(SI), CX;Ua;MOVL	R11, 108(SP);Av1;MOVL	BX, 668(SP);Mf;MOVL	R13, 188(SP);Aqr;MOVL	DI, 632(SP);MOVBLZX	(R10)(R15*1), R15;MOVL	R15, 628(SP);Xg;MOVL	CX, 624(SP);Rh;Tc;AsD;MOVL	404(SP), BX;JMP	gh;fw:;Abj;Gt;fx:;Dh;JEQ	g3;MOVL	AX, 620(SP);MOVL	480(SP), R9;Ef;JEQ	fy;Aqk;Gi;LEAL	88(R12), R11;Gz;Pe;JHI	fz;fy:;MOVQ	R10, 856(SP);LEAL	28(R12), R9;Gi;Ef;JEQ	g8;LEAL	24(R12), R11;Gz;AfY;Kh;ADDL	$60, R15;Kh;MOVL	R15, 80(SP);Aol;LEAL	84(R12), CX;MOVL	CX, 660(SP);JMP	g5;fz:;LEAQ	-1(R8), CX;Ab;Ie;MOVL	276(SP), BX;Ah;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn319(SB);Dc;Ds;Agc;Qy;DECL	AX;JNE	g0;Cl;Gt;JMP	g1;g0:;Xp;JNE	g2;Cl;LEAL	84(BX), R8;INCL	(DX)(R8*1);Ok;g1:;LEAL	164(BX), DI;MOVB	AL, (DX)(DI*1);Dg;Cn;Abn;Ah2;Wl;Zc;Eg;AnJ;Wr;Aig;Em;Og;g2:;AsR;Fl;Abj;AnJ;Eg;Em;g3:;MOVL	672(SP), CX;MOVB	$1, (R10)(CX*1);Cn;Aig;AdM;Abn;AtJ;Wl;Zc;AiM;Ab;Og;g4:;ADDL	$24, R11;De;g5:;AaQ;Ct;JGE	g6;MOVL	R11, 368(SP);MOVL	R9, 140(SP);Ab;Ah;Bh;Bf;Bg;As1;Em;Ki;MOVQ	856(SP), R10;MOVL	368(SP), R11;Fl;Abj;MOVL	80(SP), R15;Cr;AsR;g6:;LEAL	2(R11), R8;Dj;Xi;LEAL	(R8)(R8*4), R8;LEAL	(R15)(R8*4), R8;LEAL	12(R8), R8;Dj;Xi;Apc;JEQ	g7;AiX;Re;MOVL	(R10)(CX*1), DI;ADDL	DX, R8;CMPL	DI, R8;JCS	ga;g7:;Aco;JNE	g4;De;g8:;Aqk;Gi;LEAL	88(R12), R11;Gz;Pe;JLS	g3;LEAL	164(R12), R9;Aqt;Ef;JNE	g3;MOVL	664(SP), R9;Gi;IMUL3L	$28, R9, R9;AiE;Avh;ADDL	$-28, R9;Fk;Gi;Gi;Rm;JCS	fz;LEAL	44(R9), R11;Ak1;TESTL	$3, R11;JNE	fz;LEAL	36(R9), R11;Gz;Db;JEQ	fz;Sr;Gz;LEAL	148(R11), R15;Kh;Mv;JEQ	g3;CMPL	R15, $1;JNE	g9;Agz;ADDL	$144, R11;Vm;Gz;As;JMP	gf;g9:;Agz;ADDL	$144, R11;Vm;MOVL	R9, 668(SP);Gz;AmZ;Zy;Tc;Oh;ga:;De;JMP	fz;gb:;AtU;De;gc:;AaQ;Ct;JGE	gd;MOVL	R15, 240(SP);MOVL	R13, 272(SP);Ab;Ah;Bh;Bf;Bg;Adp;Em;As3;MOVQ	856(SP), R10;Ar3;Fl;MOVL	272(SP), R13;MOVL	240(SP), R15;Cr;AsR;gd:;Am6;SHRL	$1, R15;ApC;LEAL	(R11)(DX*2), DI;Jq;Ajw;CMPL	DI, R9;JHI	ge;MOVL	DX, R13;ge:;SUBL	R15, R8;Ih;JHI	gb;Zy;De;Abj;gf:;LEAL	(R11)(CX*2), R11;Jh;Xh;AgY;JNE	g3;JMP	fz;gg:;AsD;AbP;MOVL	404(SP), BX;MOVL	632(SP), DI;Afl;Ang;AiD;gh:;AuH;MOVL	R15, 68(SP);MOVL	R13, 536(SP);Dr;Hx;JGE	gi;Ab;Dl;Ah;Bh;Bf;Bg;AbP;Em;Ve;Fl;MOVL	536(SP), R13;AmI;Hv;Zb;gi:;Im;ADDL	$60, DX;Im;LEAL	24(R12), DI;MOVL	DI, 652(SP);Wi;AvM;MOVL	BX, 616(SP);LEAL	(DI)(BX*8), CX;MOVL	CX, 576(SP);LEAL	(DI)(BX*8), R9;LEAL	18(R9), R9;Fk;AlX;MOVL	R11, 288(SP);ANDL	$-8193, R11;MOVL	R11, 284(SP);AtA;LEAL	-184(SI), R9;At2;AwS;LEAL	(DI)(BX*8), R9;LEAL	14(R9), R9;Fk;Vm;LEAL	(R9)(R9*4), R9;LEAL	(DX)(R9*4), CX;LEAL	12(CX), CX;Fr;Xg;LEAL	(DI)(BX*8), R11;ApW;Jh;Xh;LEAL	84(R12), BX;ADDL	CX, R11;Awv;LEAL	(DX)(R9*4), BX;CMPL	CX, R11;JNE	gq;MOVL	BX, 148(SP);Atk;MOVQ	R11, 760(SP);AxY;Dh;JEQ	gk;LEAL	(DX)(R9*4), BX;LEAL	18(BX), BX;AdJ;MOVWLZX	(R10)(BX*1), BX;Aj2;JEQ	gj;As;JMP	go;gj:;BTL	$9, BX;SETCC	CL;Tz;MOVL	404(SP), R11;Db;SETNE	R11B;Ua;ORL	CX, R11;Kx;JMP	go;gk:;LEAL	(DX)(R9*4), CX;LEAL	18(CX), CX;Fr;Xg;MOVL	CX, 612(SP);ANDL	$512, CX;SHRL	$9, CX;Atn;Afl;ORL	R11, CX;Ain;ORL	R11, CX;BTL	$0, CX;JCS	gl;MOVL	612(SP), CX;XORL	$1, CX;MOVL	612(SP), BX;JMP	go;gl:;AbC;MOVL	640(SP), R15;Mv;JEQ	gm;MOVL	404(SP), R15;JMP	gn;gm:;Aj0;SETNE	R15B;AqD;gn:;MOVL	612(SP), BX;AbC;go:;At1;MOVL	DX, 100(SP);MOVL	DI, 96(SP);MOVL	BX, 532(SP);AkC;Ap0;Jp;Nv;AmD;XORL	$1, R11;BTL	$2, BX;SETCC	R15B;AqD;ORL	R15, R11;ANDL	CX, R11;Cc;SETEQ	R15B;AqD;ANDL	R11, R15;Cc;JNE	gp;Amb;JMP	jc;gp:;Kx;Amb;Db;JEQ	jc;Atm;MOVL	AX, 604(SP);LEAL	-176(SI), R15;JMP	j9;gq:;Cd;gr:;LEAL	(R15)(CX*1), R9;Uq;MOVL	(R10)(R11*1), R15;CMPL	R15, R9;JHI	gg;CMPL	R15, $2;JCS	hg;MOVQ	R10, 848(SP);MOVL	R13, 600(SP);MOVL	$-1, R9;Js;Ae2;Zy;Tc;AdE;MOVL	260(SP), BX;JMP	gt;gs:;ADDL	$24, R13;Aco;MOVL	656(SP), AX;MOVL	600(SP), CX;AdE;MOVL	260(SP), BX;gt:;MOVL	R11, 328(SP);MOVL	R9, 320(SP);MOVL	R13, 324(SP);Dr;Hx;JGE	gu;MOVL	R15, 164(SP);Ab;Dl;Ah;Bh;Bf;Bg;AdE;Em;Ask;MOVQ	848(SP), R10;Asp;Fl;Asn;MOVL	164(SP), R15;Hv;gu:;MOVL	(R10)(DX*1), DI;LEAL	(R11)(R11*2), AX;Apu;LEAL	12(CX), CX;Fr;Xg;LEAL	(DI)(AX*8), DX;LEAL	-12(DX), DX;Ip;Re;LEAL	(DI)(AX*8), BX;Acf;JNE	h1;Apu;ApY;Fr;Xg;LEAL	(DI)(AX*8), DX;LEAL	-8(DX), DX;Ip;Re;Acf;JEQ	gv;SETHI	CL;Tz;JMP	h2;gv:;Apu;AkR;Fr;Nd;LEAL	56(R12), DX;Im;Acf;JLS	gw;LEAL	52(R12), R9;LEAL	(CX)(CX*2), CX;Xj;Avj;JMP	gx;gw:;MOVL	260(SP), CX;gx:;LEAL	(DI)(AX*8), R9;LEAL	-20(R9), R9;Fk;Gi;CMPL	R9, DX;JCC	gy;LEAL	52(R12), DX;ApG;SHLL	$2, R9;ADDL	(R10)(DX*1), R9;Qg;gy:;Ase;gz:;Ap6;Im;Aqb;Adg;Lc;SETNE	R13B;AqC;Ga;AjD;Ua;AoB;Ga;JEQ	h0;Lc;JEQ	h0;Zt;Gz;Gz;Fk;Gi;Gi;AgY;SETHI	R9B;MOVBLZX	R9B, R13;h0:;Ask;Asp;Fl;Zy;Asn;JMP	h2;h1:;SETHI	CL;Tz;h2:;Dh;JEQ	hf;Avu;ApZ;Hb;Aja;LEAL	-8(SI), CX;MOVL	CX, 660(SP);MOVQ	R15, (R10)(CX*1);Avu;LEAL	8(R15), R15;Hb;Aja;LEAL	-16(SI), AX;MOVL	AX, 648(SP);MOVQ	R15, (R10)(AX*1);MOVL	BX, R15;Aja;ApL;Ats;Axq;LEAL	-12(SI), R15;MOVL	R15, 636(SP);LEAL	-20(SI), BX;MOVL	BX, 596(SP);LEAL	56(R12), SI;At6;LEAL	52(R12), R11;MOVL	R11, 588(SP);ADDL	$52, R12;MOVL	R12, 584(SP);Sn;JMP	h4;h3:;ADDL	$-24, R13;MOVL	648(SP), AX;AmE;Zw;AsK;h4:;Dr;Hx;JGE	h5;MOVL	DI, 156(SP);MOVL	R13, 388(SP);MOVL	R9, 160(SP);Ab;Dl;Ah;Bh;Bf;Bg;As1;MOVL	596(SP), BX;AfH;Afs;MOVL	160(SP), R9;MOVQ	848(SP), R10;Sn;MOVL	388(SP), R13;Aiz;Hv;h5:;LEAL	(DI)(R13*1), DX;Apx;LEAL	16(AX), AX;Jp;Axb;Avw;LEAL	40(R11), R11;Jh;MOVQ	AX, (R10)(R11*1);Avw;LEAL	8(R11), R11;Jh;Anp;Apx;LEAL	32(AX), AX;Jp;Axn;MOVL	DX, R11;Anp;Apx;LEAL	24(AX), AX;Jp;Axn;AwA;Kd;JEQ	he;MOVWLZX	(R10)(R15*1), AX;AvG;LEAL	-12(DX), DX;Ip;Re;AeK;JNE	hc;MOVWLZX	(R10)(CX*1), AX;AvG;LEAL	-8(DX), DX;Ip;Re;AeK;JEQ	h6;SETHI	AL;Aqz;JMP	hd;h6:;MOVL	(R10)(BX*1), AX;MOVL	(R10)(SI*1), DX;AeK;JLS	h7;LEAL	(AX)(AX*2), AX;SHLL	$2, AX;AbD;MOVL	588(SP), R15;ADDL	(R10)(R15*1), AX;JMP	h8;h7:;AbD;MOVL	260(SP), AX;h8:;LEAL	(R13)(R11*1), R15;LEAL	-20(R15), R15;Hb;Kh;Akj;JCC	h9;LEAL	(R15)(R15*2), R15;Au9;AfX;MOVL	584(SP), R12;Avi;Ij;h9:;AfX;Asd;ha:;LEAL	4(AX), R12;Adg;LEAL	4(R15), SI;Yt;Er;SETNE	BL;MOVBLZX	BL, BX;Lc;AjC;Tz;ANDL	CX, BX;Lc;JEQ	hb;Er;JEQ	hb;AfS;Adg;Adg;Hb;Kh;Kh;Akk;SETHI	R12B;MOVBLZX	R12B, BX;hb:;As1;AfH;MOVL	DX, R12;AmV;MOVL	BX, AX;MOVL	596(SP), BX;JMP	hd;hc:;SETHI	AL;Aqz;hd:;Cc;JNE	h3;he:;LEAL	(R11)(R13*1), R9;MOVQ	(R10)(CX*1), AX;LEAL	(R11)(R13*1), CX;ApY;Fr;MOVQ	AX, (R10)(CX*1);AsY;MOVQ	(R10)(R12*1), R12;AvD;LEAL	8(R11), R11;Jh;MOVQ	R12, (R10)(R11*1);AdD;Anp;Fk;MOVQ	R11, (R10)(R9*1);AiD;AhS;Em;Ask;Asp;Fl;Asn;hf:;Acq;CMPL	R15, R11;JHI	gs;Uq;MOVL	600(SP), R13;hg:;Mv;AaJ;Um;Ai0;Abj;JMP	fx;hh:;Ir;AfW;Sn;Xb;JMP	hj;hi:;MOVL	l0+8(FP), AX;Af4;AtU;Em;De;hj:;AuH;MOVL	R9, 128(SP);MOVL	R13, 508(SP);AaQ;Ct;JGE	hk;MOVL	R15, 460(SP);Ab;Ah;Bh;Bf;Bg;Xb;Abg;Ve;Uq;Sn;Adw;MOVL	460(SP), R15;Cr;hk:;MOVL	(R10)(R12*1), R8;LEAL	(R9)(R9*2), DX;LEAL	(R8)(DX*8), DI;LEAL	19(DI), DI;Jq;MOVBLZX	(R10)(DI*1), SI;LEAL	(R8)(DX*8), AX;BTL	$6, SI;JCC	hm;Aaa;NOTL	R9;ADDL	R15, R9;LEAL	(R9)(R9*2), DI;An5;Dq;JEQ	hl;MOVQ	BX, 704(SP);LEAL	(R8)(DX*8), CX;AkP;Wt;Ab;Ah;An;Ba;Cv;Mc;Xb;MOVQ	704(SP), BX;MOVL	128(SP), SI;Ve;Uq;Sn;Adw;hl:;MOVL	(R10)(R11*1), R8;DECL	R8;MOVL	R8, (R10)(R11*1);JMP	hr;hm:;MOVL	DX, 668(SP);MOVL	R8, 88(SP);MOVL	AX, 236(SP);LEAL	1(R9), SI;Ao4;JLS	ho;LEAL	(R8)(DX*8), AX;LEAL	36(AX), AX;Jp;Nv;ApD;ApW;Jh;MOVQ	R11, 784(SP);Xh;LEAL	(R8)(DX*8), R12;LEAL	24(R12), R12;CMPL	R11, AX;JNE	hn;MOVQ	DI, 760(SP);Sw;Ai0;Amf;JMP	ht;hn:;Afx;Uq;Sn;ho:;MOVL	(R10)(CX*1), SI;ADDL	$60, SI;LEAL	(R8)(DX*8), DX;LEAL	14(DX), DX;Ip;Re;Apy;SHLL	$2, DX;Avm;ADDL	$12, DX;Re;CMPL	DX, $65535;JNE	hq;Av3;BTL	$5, DX;JCS	hq;Ee;Eh;MOVQ	DX, 168(SI);Cl;Kk;Ac;Ah;An;Ba;CALL Fn312(SB);Cx;El;MOVQ	SI, 792(SP);MOVL	656(SP), DI;Afj;MOVL	DI, 76(SP);AsZ;MOVL	(SI)(DI*1), SI;Afx;Nn;SUBL	SI, DI;MOVQ	168(DX), DX;MOVQ	DX, 728(SP);MOVL	DI, AX;Ol;MOVL AX, (SP);MOVL BX, 4(SP);CALL ·gcasmH3(SB);MOVLQSX 8(SP), AX;NOTL	AX;AiG;ADDL	AX, DX;LEAL	(DX)(DX*2), DI;An5;Dq;JEQ	hp;AdF;AmO;LEAL	(SI)(DX*8), CX;AkP;Ab;MOVL	236(SP), BX;Ah;An;Ba;Cv;Mc;hp:;MOVL	656(SP), R8;Ve;MOVL	(R10)(R8*1), R15;Vv;MOVL	R15, (R10)(R8*1);Abg;Aco;Xb;Iy;Sn;MOVL	$1, R13;AuA;hq:;Kd;Aaa;Am6;hr:;CMPL	R8, SI;JHI	hi;Um;Em;Fl;De;Ai0;Abj;JMP	fx;hs:;ADDL	$24, AX;Xb;Am3;AtG;Amf;AfS;MOVL	508(SP), AX;ht:;MOVL	R12, 84(SP);MOVL	R15, 248(SP);MOVL	R9, 384(SP);MOVL	SI, 252(SP);Cz;Ct;JGE	hu;Ab;Ah;Bh;Bf;Bg;Xb;AdF;AbO;Zq;Ve;Sw;Nm;Amf;Asb;Cr;MOVL	508(SP), AX;hu:;LEAL	16(R12), R9;Vm;LEAL	(R8)(DX*8), SI;LEAL	16(SI), SI;Fw;Ajx;CMPL	SI, R9;JNE	il;LEAL	(R8)(DX*8), R9;LEAL	4(R9), R9;Fk;MOVQ	R9, 752(SP);MOVL	(R10)(R9*1), SI;LEAL	56(R11), R9;MOVL	R9, 660(SP);MOVL	(R10)(R9*1), AX;Aj4;JLS	hv;AkT;ApI;Xj;Avj;Ato;hv:;LEAL	4(R12), R9;MOVL	R9, 648(SP);MOVL	(R10)(R9*1), CX;Aj5;JCS	hw;MOVL	AX, 580(SP);MOVL	260(SP), AX;MOVL	AX, 244(SP);MOVL	580(SP), AX;JMP	hx;hw:;AkT;Avs;Au9;Avl;MOVL	R15, 244(SP);Asb;hx:;LEAL	4(R13), R9;Gi;Ef;JNE	hy;Aj4;JMP	i2;hy:;MOVL	244(SP), R15;LEAL	4(R15), DI;Wi;Dq;JNE	hz;Aj4;AbO;JMP	i2;hz:;Hh;IMUL3L	$28, R9, R9;ADDL	(R10)(R13*1), R9;LEAL	-28(R9), R13;Hh;Hb;Kh;ADDL	$-12, R9;Fk;Gi;Axc;Mf;Kh;Rm;JCS	i0;ADDL	$16, R9;Gi;JMP	i1;i0:;SHRQ	$56, R9;i1:;ADDL	R13, R9;CMPL	R15, R9;JCC	ik;Aj4;AbO;i2:;JLS	i3;AkT;LEAL	(SI)(SI*2), R13;Au8;ADDL	(R10)(R9*1), R13;Aj5;JMP	i4;i3:;Aj5;Amf;i4:;JCC	i5;AkT;Avs;Au9;Avl;JMP	i6;i5:;Asd;i6:;Afm;LEAL	-24(CX), R9;LEAL	-184(CX), AX;MOVL	AX, 376(SP);Aaa;MOVQ	SI, 744(SP);MOVB	$1, (R10)(SI*1);Jp;MOVB	$1, (R10)(AX*1);LEAL	4(R15), R11;Aqa;Yt;Gz;Er;JEQ	i7;MOVL	R9, 380(SP);MOVQ	AX, 736(SP);MOVL	R11, 136(SP);MOVL	SI, 132(SP);Hh;MOVQ	R13, 720(SP);Hb;MOVQ	R15, 712(SP);Ir;Hy;MOVQ	744(SP), R12;JMP	it;i7:;Gt;i8:;AgL;JCC	ia;i9:;Fk;MOVB	$0, (R10)(R9*1);ia:;MOVQ	BX, 728(SP);LEAL	-24(CX), R9;Aqt;Md;JNE	ic;LEAL	18(R12), R9;ApD;LEAL	14(R11), R11;Jh;Xh;LEAL	14(R12), R13;Aal;AhS;Aau;JNE	ib;BTL	$12, R15;JCS	if;MOVBLZX	(R10)(DI*1), R11;BTL	$4, R11;JCC	if;ib:;ORL	$8192, R15;AtK;ic:;AfN;Av4;Hn;JNE	ie;ApD;LEAL	18(R11), R11;Jh;LEAL	(R8)(DX*8), R13;LEAL	14(R13), R13;Hh;Aal;LEAL	14(R12), R15;AbX;MOVL	(R10)(R11*1), AX;AgR;JNE	id;BTL	$12, AX;JCS	im;ADDL	$19, R12;Aqs;BTL	$4, R12;JCC	im;id:;ORL	$8192, AX;AwQ;ie:;AiD;Sw;MOVL	252(SP), R13;JMP	ij;if:;MOVL	648(SP), R9;Gi;MOVL	660(SP), R11;Gz;Pe;JHI	ig;Sw;JMP	ih;ig:;Sw;LEAL	52(R11), R12;ApG;SHLL	$2, R9;ADDL	(R10)(R12*1), R9;Nx;MOVL	$-1, (R10)(R9*1);LEAL	80(R11), R9;INCL	(R10)(R9*1);ih:;AiD;MOVL	(R10)(R9*1), R12;MOVL	384(SP), R13;SUBL	R13, R12;AkE;SHLL	$3, R12;ADDL	$-48, R12;JEQ	ii;AdE;Im;Ah9;ApJ;LEAL	(DX)(SI*8), BX;LEAL	(R13)(R13*2), SI;LEAL	(DX)(SI*8), CX;LEAL	48(CX), CX;Ab;Zx;Ah;An;Ba;Cv;Mc;Afm;AdF;AuA;AbO;Zq;AiD;Ve;Sw;MOVL	384(SP), R13;ii:;DECL	(R10)(R9*1);ij:;LEAL	1(R13), R12;AhS;Akk;JLS	ir;LEAL	(R13)(R13*2), AX;SHLL	$3, AX;Abr;ADDL	(R10)(R9*1), AX;LEAL	36(AX), SI;Ajx;AnA;Vm;CMPL	R9, SI;JEQ	hs;JMP	iq;ik:;Afx;Xb;AbO;Abg;Uq;Sn;Adw;Asb;JMP	ho;il:;Afx;Abg;Uq;Sn;Adw;JMP	ho;im:;MOVQ	752(SP), R8;Adh;MOVL	660(SP), R11;Gz;Akg;JHI	in;Sw;JMP	io;in:;Sw;LEAL	52(R11), R12;LEAL	(R8)(R8*2), R8;SHLL	$2, R8;ADDL	(R10)(R12*1), R8;Mw;MOVL	$-1, (R10)(R8*1);LEAL	80(R11), R8;INCL	(R10)(R8*1);io:;AhZ;Qv;NOTL	R8;Nl;ADDL	(R10)(R13*1), R8;LEAL	(R8)(R8*2), DI;An5;Dq;JEQ	ip;As0;Yt;LEAL	(SI)(DX*8), BX;LEAL	(SI)(DX*8), CX;AkP;Ab;Ah;An;Ba;Cv;Mc;Afm;AuA;AfN;Ve;Sw;MOVL	128(SP), R12;Nl;ip:;ArI;Vv;MOVL	R15, (R10)(R13*1);LEAL	-1(R12), R8;Xb;MOVL	R13, R11;Sn;Gc;Adw;JMP	hq;iq:;Afx;Xb;Abg;Uq;Sn;Adw;JMP	ho;ir:;Afx;Xb;Abg;Uq;Sn;Adw;JMP	ho;is:;Afm;AdF;AbO;MOVQ	712(SP), R15;it:;Cz;Ct;JGE	iu;MOVL	R8, 456(SP);MOVL	R9, 372(SP);Ab;Ah;Bh;Bf;Bg;Afm;AdF;MOVL	132(SP), SI;AbO;MOVL	456(SP), R8;MOVL	372(SP), R9;Ve;MOVL	136(SP), R11;MOVQ	744(SP), R12;MOVQ	720(SP), R13;MOVQ	712(SP), R15;Cr;MOVQ	736(SP), AX;iu:;Akq;JCC	j7;IMUL3L	$28, R9, DI;ADDL	(R10)(R13*1), DI;LEAL	16(DI), DX;Im;IMUL3L	$28, R8, CX;ADDL	(R10)(R15*1), CX;LEAL	16(CX), R15;Kh;Akj;JEQ	j2;Jq;Wi;Fr;Nd;CMPL	CX, DI;JHI	iz;JCS	j1;Ip;Ww;BTL	$0, DX;JCS	iv;ADDL	$16, DX;Im;JMP	iw;iv:;SHRQ	$56, DX;iw:;Hb;Aja;ADDL	DI, DX;Aaq;JCS	ix;ADDL	$16, R15;Kh;JMP	iy;ix:;SHRQ	$56, R15;iy:;ADDL	CX, R15;Akj;JCC	j0;iz:;AvP;JMP	j5;j0:;JLS	j3;j1:;AvQ;Aaz;JMP	j6;j2:;LEAL	24(DI), R15;Kh;ADDL	$24, CX;Nd;CMPL	CX, R15;JEQ	j4;j3:;AvP;AvQ;j4:;Aaz;j5:;Kd;j6:;CMPL	R9, SI;JCS	is;Afm;AdF;AbO;MOVL	380(SP), R9;Nm;Ai3;Zq;JMP	i8;j7:;Zq;Nm;MOVL	376(SP), R9;JMP	i9;j8:;ADDL	$2, R15;MOVL	536(SP), R13;j9:;Dr;Hx;JGE	ja;MOVL	R15, 280(SP);MOVL	R11, 208(SP);Ab;Dl;Ah;Bh;Bf;Bg;AmA;On;MOVL	532(SP), BX;Em;AdI;Io;Ve;MOVL	208(SP), R11;Fl;MOVL	280(SP), R15;Hv;MOVL	604(SP), AX;ja:;MOVL	R15, R13;Aal;CMPL	R13, AX;JEQ	jb;Aay;JNE	j8;Amb;Rh;JMP	jc;jb:;Amb;MOVL	CX, R15;jc:;Ain;NOTL	R11;MOVL	288(SP), R13;SHRL	$16, R13;AkC;LEAL	4(AX), AX;Jp;Nv;BTL	$1, BX;SETCC	CL;Tz;ORL	CX, R11;ORL	R11, R13;MOVL	288(SP), R11;BTL	$12, R11;SETCC	R11B;Ua;AoB;Qr;AoB;Cc;JEQ	jd;Kx;MOVL	668(SP), R11;ANDL	R13, R11;MOVL	624(SP), R12;CMPL	AX, R12;SETEQ	AL;CMOVLEQ	R11, R13;MOVBLZX	AL, R11;ANDL	R11, R15;Zt;Fl;jd:;AkC;LEAL	16(AX), AX;Jp;Nv;Cc;JNE	je;Aaq;JCS	jn;JMP	jj;je:;MOVL	R15, 356(SP);MOVL	R13, 360(SP);Aag;MOVL	(R10)(R11*1), CX;ADDL	$120, CX;AjO;ADDL	(R10)(CX*1), AX;LEAL	-72(SI), CX;Atn;LEAL	-208(SI), DX;MOVL	DX, 636(SP);LEAL	-200(SI), R9;At0;LEAL	-192(SI), R12;MOVL	R12, 592(SP);LEAL	-24(SI), R11;MOVL	R11, 608(SP);LEAL	-208(SI), BX;Ati;ADDL	$-8, SI;MOVL	SI, 588(SP);JMP	jg;jf:;MOVL	352(SP), CX;ADDL	$2, CX;AdI;Aiv;MOVL	608(SP), R11;AsM;Amn;Amm;De;AnJ;Ut;AfM;MOVL	636(SP), DX;Wp;jg:;MOVL	AX, 352(SP);Dr;Hx;JGE	jh;MOVQ	R10, 840(SP);Ab;Dl;Ah;Bh;Bf;Bg;AfM;MOVL	636(SP), DX;Wp;AsL;Aiv;MOVQ	840(SP), R10;MOVL	608(SP), R11;AsM;Amn;Amm;Hv;MOVL	352(SP), AX;jh:;Nn;Ajw;Dq;JEQ	ji;MOVQ	(R10)(CX*1), SI;MOVQ	SI, (R10)(DX*1);MOVL	648(SP), DX;Ww;AnH;MOVL	660(SP), DX;Ww;MOVQ	DX, (R10)(R12*1);Gh;Ab;By;AiN;Sq;Ah;An;Ba;Cv;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn236(SB);Ab;Dm;AsL;MOVL	(DX)(SI*1), R8;Cw;Cs;JEQ	jf;Em;AdI;Qr;Fl;Amn;AnJ;De;JMP	jj;ji:;Aaq;JCS	jm;Em;AdI;Qr;Fl;jj:;BTL	$0, R13;JCS	jl;MOVL	616(SP), R9;LEAL	(DI)(R9*8), R13;LEAL	4(R13), R13;Hh;Mf;LEAL	56(R12), R15;Kh;AgR;JHI	jk;Ld;JMP	k7;jk:;LEAL	52(R12), R15;ApB;Au8;ADDL	(R10)(R15*1), R13;Aoo;MOVL	$-1, (R10)(R13*1);LEAL	80(R12), R13;INCL	(R10)(R13*1);Ld;JMP	k7;jl:;MOVL	536(SP), AX;Ld;JMP	ks;jm:;On;MOVL	532(SP), BX;Em;Io;Qr;Fl;jn:;BTL	$0, R13;JCS	jo;MOVL	284(SP), AX;MOVL	576(SP), CX;Ld;JMP	jq;jo:;BTL	$6, BX;JCS	jp;MOVQ	R10, 832(SP);Xc;ArI;ADDL	$60, R15;Kh;MOVL	R15, 92(SP);LEAL	(R15)(R9*4), AX;MOVL	AX, 348(SP);LEAL	(R15)(R9*4), CX;LEAL	38(CX), CX;JMP	kz;jp:;Gh;Ab;By;LEAL	-184(SI), CX;AdM;Ah;An;Ba;CALL Fn316(SB);Dc;Cx;MOVQ	32(DX), R10;MOVL	644(SP), SI;MOVL	(R10)(SI*1), CX;LEAL	18(CX), DI;Lm;Awk;Cc;Jw;Iw;On;Em;Io;Fl;Js;Qr;jq:;MOVL	CX, 104(SP);MOVL	DI, 516(SP);BTL	$15, AX;JCS	jr;AfO;JMP	k5;jr:;MOVQ	R10, 824(SP);AfO;ArI;LEAL	-24(SI), BX;CMPL	R15, $2;JGE	js;ApN;Aud;LEAL	-16(SI), R15;Aud;MOVL	BX, R15;Aud;JMP	k3;js:;MOVL	R15, 344(SP);MOVL	676(SP), R13;Mf;ADDL	$-2, R15;JEQ	k0;Atj;MOVL	R13, 340(SP);MOVL	AX, 512(SP);Ni;Apq;AvD;LEAL	-84(R11), R11;MOVQ	784(SP), R12;JMP	ju;jt:;Aoe;On;Adx;ju:;Dr;Hx;JGE	jv;MOVL	R11, 556(SP);MOVL	R15, 152(SP);Ab;Dl;Ah;Bh;Bf;Bg;Adn;On;Hq;Em;Io;MOVQ	824(SP), R10;MOVL	556(SP), R11;MOVQ	784(SP), R12;MOVL	340(SP), R13;MOVL	152(SP), R15;Hv;Asy;jv:;Zw;Wi;Wi;ADDL	$66, DI;Ajw;Dq;JEQ	jw;MOVL	(R10)(R12*1), DX;AjK;Im;LEAL	84(DX), R9;ADDL	$36, DX;Re;LEAL	48(R11), AX;Jp;Lw;IMULL	DX, DI;LEAL	(DI)(DI*1), DX;Avk;LEAL	(DX)(AX*2), R9;Fk;Vm;Ef;JNE	k1;Asy;Io;jw:;LEAL	28(R11), DI;MOVL	DI, DX;Im;Im;BTL	$0, DX;JCS	jx;ADDL	$44, DX;Re;Ab7;JMP	jy;jx:;SHRL	$1, DX;Ab7;jy:;Ga;JNE	jz;Vv;JNE	jt;On;Adx;Qr;Fl;JMP	k0;jz:;On;Qr;Fl;MOVL	DI, R13;Adx;k0:;Rh;JMP	k2;k1:;LEAL	28(R11), R13;Asy;Ang;k2:;LEAL	4(R13), R11;Gz;LEAL	8(R13), R12;Adg;LEAL	12(R13), DI;Wi;AnA;Gi;LEAL	-4(SI), DX;MOVL	R9, (R10)(DX*1);Am3;Gi;LEAL	-8(SI), R13;Aw4;LEAL	-12(SI), R9;AtK;LEAL	-16(SI), R9;MOVL	DI, (R10)(R9*1);LEAL	-20(SI), R9;MOVL	R12, (R10)(R9*1);MOVL	BX, R9;AtA;On;Adx;Io;Qr;Fl;AfO;k3:;ApN;MOVL	(R10)(R15*1), BX;Lr;JEQ	k4;MOVL	R15, 640(SP);LEAL	18(CX), BX;ANDL	$-32769, AX;AwP;AkC;LEAL	-20(AX), AX;JMP	kv;k4:;LEAL	18(CX), R15;ORL	$16384, AX;Ate;k5:;LEAL	(DX)(R9*4), R15;LEAL	6(R15), R15;Hb;AbX;CMPL	R15, $65535;JEQ	k6;MOVL	660(SP), DX;Ww;LEAL	-240(SI), R9;AnH;MOVL	648(SP), DX;Ww;LEAL	-248(SI), R9;AnH;LEAL	-72(SI), DX;Ww;MOVL	364(SP), SI;Af4;AnH;Gh;Ab;By;AdM;Ue;Ah;An;Ba;Cv;Ek;CALL Fn317(SB);Ab;Agb;Fm;Adn;On;Em;Adx;Io;Qr;Fl;AfO;k6:;LEAL	18(CX), R15;MOVL	(R10)(R15*1), AX;BTL	$14, AX;JCC	k9;MOVL	616(SP), R9;k7:;As5;Ai1;NOTL	R13;Js;Uq;ADDL	(R10)(R11*1), R13;ApB;SHLL	$3, R13;Eq;JEQ	k8;MOVQ	R8, 696(SP);MOVQ	R10, 816(SP);MOVL	DI, 332(SP);AdE;Im;LEAL	(DX)(R9*8), BX;LEAL	(DX)(R9*8), CX;AkP;Ab;AfZ;Ah;An;Ba;Cv;Mc;MOVL	628(SP), AX;Em;MOVL	332(SP), DI;MOVQ	696(SP), R8;MOVQ	816(SP), R10;Uq;Fl;AmI;k8:;DECL	(R10)(R11*1);Vv;Ib;Xc;AsB;JMP	kt;k9:;ADDL	$14, CX;MOVWLZX	(R10)(CX*1), BX;INCL	BX;MOVW	BX, (R10)(CX*1);Xc;MOVL	(R10)(R13*1), CX;Aor;An1;LEAL	(BX)(BX*4), BX;An3;Ajh;Xh;ADDL	(R10)(CX*1), BX;Db;JNE	ka;LEAL	(DX)(R9*4), R9;LEAL	18(R9), R9;Fk;Vm;Rm;JCS	ka;LEAL	18(BX), R9;Aqt;BTL	$1, R9;JCS	kb;ka:;ANDL	$-20481, AX;JMP	kc;kb:;ORL	$4096, AX;kc:;ANDL	$-65537, AX;Ate;Ib;Ef;JNE	kd;AsB;JMP	ke;kd:;LEAL	18(BX), R11;Ak1;SHRL	$7, R11;MOVL	536(SP), R15;ORL	R15, R11;ke:;AmI;CMPL	R15, $-1;JNE	kf;MOVL	$-1, R15;JMP	kt;kf:;MOVL	R11, 336(SP);LEAL	1(R15), AX;LEAL	-24(SI), CX;Atn;ApL;MOVL	DX, 616(SP);Anf;Abr;Un;JMP	kh;kg:;MOVL	616(SP), DX;Cm;Em;AiY;MOVL	336(SP), R11;kh:;MOVL	AX, 472(SP);MOVL	DI, 464(SP);Dr;Hx;JGE	ki;MOVQ	R10, 808(SP);MOVL	R15, 468(SP);Ab;Dl;Ah;Bh;Bf;Bg;AfM;MOVL	464(SP), DI;Abr;MOVQ	808(SP), R10;Un;Xc;MOVL	468(SP), R15;Hv;Asv;ki:;AvM;SHLL	$3, BX;ADDL	(R10)(R9*1), BX;MOVL	BX, (R10)(CX*1);MOVL	(R10)(R13*1), SI;ADDL	$60, SI;ADDL	$14, BX;MOVWLZX	(R10)(BX*1), DX;LEAL	(DX)(DX*4), R11;SHLL	$2, R11;ADDL	(R10)(SI*1), R11;LEAL	14(R11), SI;MOVL	SI, 636(SP);Ajx;CMPL	SI, $65535;JEQ	kr;MOVL	R11, 60(SP);ADDL	$18, R11;AxZ;BTL	$4, R13;JCS	kq;BTL	$3, R13;JCC	kj;INCL	DX;MOVW	DX, (R10)(BX*1);AxZ;Vv;kj:;MOVL	R11, 596(SP);MOVL	R15, 552(SP);BTL	$10, R13;JCC	kk;BTL	$2, R13;JCC	kk;Ab9;JCC	kk;Xc;AcG;kk:;Gh;Ab;By;Cl;Wq;Ah;An;Ba;CALL Fn316(SB);Dc;Cx;El;Ex;Cc;JNE	kl;AfM;Abr;Un;Xc;Asv;Aio;De;AbS;MOVL	464(SP), DI;AcG;kl:;MOVL	636(SP), R8;MOVWLZX	(SI)(R8*1), R9;LEAL	14(AX), R10;MOVW	R9, (SI)(R10*1);Aiv;Ax9;BTL	$3, R10;JCC	km;LEAL	18(AX), R11;ORL	$4096, (SI)(R11*1);Ax9;km:;MOVL	464(SP), R9;Kd;MOVL	472(SP), R11;Acq;BTL	$10, R10;JCS	kn;AfM;Un;Xc;Js;Aio;De;AbS;Zz;Abr;AcG;kn:;BTL	$1, R10;JCC	kp;MOVQ	768(SP), R8;AwN;ADDL	$60, R10;MOVL	640(SP), R12;ArT;ADDL	$14, R13;MOVWLZX	(R13)(SI*1), R13;AvH;Au8;ADDL	(SI)(R10*1), R13;LEAL	-8(R13), R10;Gj;Ax7;MOVL	60(SP), R13;ADDL	$12, R13;Au4;Ao0;JHI	ko;AiZ;Un;MOVQ	R8, R13;Js;Aio;De;AbS;Zz;Abr;AcG;ko:;LEAL	18(AX), R13;ORL	$4096, (SI)(R13*1);AiZ;Un;MOVQ	R8, R13;Js;Aio;De;AbS;Zz;Abr;AcG;kp:;LEAL	18(AX), R12;ArT;Af2;MOVQ	768(SP), R9;MOVL	(SI)(R9*1), CX;Aor;MOVWLZX	(SI)(R8*1), DI;LEAL	(DI)(DI*4), DI;An4;ADDL	(SI)(CX*1), DI;LEAL	12(DI), CX;MOVWLZX	(CX)(SI*1), CX;MOVQ	R9, DI;AsO;ADDL	$12, R9;MOVWLZX	(SI)(R9*1), R9;ANDL	$-65537, R13;AgV;Yk;Kx;MOVL	$65536, R11;CMOVLEQ	R11, R9;ORL	R9, R13;MOVL	R13, (SI)(R12*1);Abr;Un;MOVQ	DI, R13;Aio;De;AbS;Nn;Ut;AfM;AcG;kq:;MOVW	SI, (R10)(BX*1);Vv;Xc;kr:;LEAL	1(R15), R11;AgL;JHI	kg;Em;Qr;Fl;MOVL	336(SP), AX;ks:;Ib;Xc;AfR;AmI;kt:;LEAL	1(DI), CX;Zb;AbA;JMP	gr;ku:;ADDL	$-20, AX;De;kv:;AaQ;Ct;JGE	kw;MOVL	AX, 476(SP);Ab;Ah;Bh;Bf;Bg;Adn;On;Em;Adx;Io;MOVQ	824(SP), R10;Qr;Fl;AfO;MOVL	640(SP), R15;Cr;MOVL	476(SP), AX;kw:;LEAL	18(AX), R8;Dj;MOVBLZX	(R10)(R8*1), R8;TESTL	$24, R8;JNE	ku;LEAL	12(AX), R8;Dj;Xi;Cs;JNE	ku;LEAL	6(AX), R8;Dj;Xi;Apc;JNE	kx;De;JMP	k5;kx:;MOVQ	(R10)(R15*1), DX;LEAL	-216(SI), R8;AuE;LEAL	-16(SI), DX;Ww;LEAL	-224(SI), R8;AuE;ApL;Ww;LEAL	-232(SI), R8;AuE;Ee;MOVQ	m+0(FP), R8;MOVQ	DX, 168(R8);ADDL	$-232, SI;AdM;Nn;Ff;Ah;An;Ba;Cv;Ek;CALL Fn317(SB);Ab;Agb;Fm;Adn;On;Em;Adx;Io;Qr;Fl;AfO;JMP	k5;ky:;ADDL	$20, CX;De;kz:;AaQ;Ct;JGE	l0;MOVL	CX, 392(SP);Ab;Ah;Bh;Bf;Bg;MOVL	392(SP), CX;On;Em;Io;MOVQ	832(SP), R10;Qr;Fl;Xc;MOVL	92(SP), R15;Cr;MOVL	348(SP), AX;l0:;Zu;Xi;BTL	$3, R8;JCS	ky;ADDL	$-6, CX;Fr;Xg;CMPL	CX, $65535;JNE	l1;Hy;JMP	l5;l1:;LEAL	(R15)(R9*4), R15;LEAL	12(R15), R15;Hb;AbX;Aki;JCS	l3;BTL	$1, R8;JCS	l2;Hy;JMP	l5;l2:;Aki;JEQ	l3;Hy;JMP	l5;l3:;BTL	$8, R8;JCS	l4;Nb;JMP	l5;l4:;MOVL	AX, R8;Xi;Cs;SETEQ	R8B;Il;l5:;Cs;JNE	l6;MOVL	284(SP), AX;MOVL	576(SP), CX;De;Ld;JMP	jq;l6:;De;JMP	jp;l7:;ADDL	$6, R13;Zb;AiX;Em;AmD;Pu;AfN;l8:;AtI;MOVL	R12, 204(SP);Dr;Hx;JGE	l9;MOVQ	R10, 800(SP);MOVL	BX, 52(SP);Ab;Dl;Ah;Bh;Bf;Bg;AfF;MOVL	52(SP), BX;AsZ;AfN;MOVQ	800(SP), R10;AmD;MOVL	204(SP), R12;Ami;MOVL	668(SP), R15;Hv;l9:;LEAL	60(BX), SI;LEAL	72(BX), AX;Lw;LEAL	(AX)(R13*1), DX;MOVL	DX, 308(SP);Ip;Re;Apy;SHLL	$2, DX;Avm;LEAL	12(DX), SI;Avr;LEAL	4(AX), AX;Jp;MOVBLZX	(R10)(AX*1), AX;Ajx;Gi;Xp;JEQ	la;Aaq;JCC	lb;Js;AdD;JMP	lf;la:;Dh;JEQ	le;lb:;LEAL	4(DX), AX;Nv;Cc;JEQ	lc;AgL;JEQ	lc;Js;AdD;JMP	lf;lc:;LEAL	2(DX), AX;Nv;Cc;JEQ	ld;Dq;JNE	ld;Js;AdD;JMP	lf;ld:;Js;AdD;MOVL	(R10)(R11*1), DX;SUBL	SI, R9;CMPL	DX, R9;JCS	lf;Gh;Ab;By;Cl;MOVL	308(SP), CX;Ah;An;Ba;CALL Fn315(SB);Ab;Agb;Fm;AbP;ArH;MOVL	632(SP), AX;AfF;AsZ;AdD;MOVL	204(SP), R12;Ami;MOVL	668(SP), R15;JMP	lf;le:;Js;AdD;lf:;LEAL	1(R12), R9;LEAL	160(BX), R12;Aef;AoX;JHI	l7;Zb;Um;AbP;Em;MOVL	520(SP), R9;Nl;Zn;Zx;Fl;JMP	fe;lg:;Amq;Ef;Zb;Um;MOVL	BX, SI;Ain;Fl;Nl;Zn;JMP	f7;lh:;Gd;Fc;Ag;Af;li:;Ae;Rf

TEXT ·Fn350(SB), $144-28
Pd;Pc;Ow;Ox;Af5;Pv;TESTQ	DX, DX;Of;Abu;MOVL	DI, l2+16(FP);MOVQ	DX, BX;Ah;Bh;Bf;Bg;Cn;Cl;Dv;Nt;Ab;a0:;Ant;Zm;LEAL	-128(SI), R9;Uy;Ly;MOVL	(R10)(R8*1), R11;Db;Oe;AmU;AwG;Eq;Ry;As;AaG;a1:;Ai1;ANDL	$1, R13;Eq;JNE	a3;LEAL	45(R15), CX;Aqu;BTL	$1, CX;JCC	a2;Arv;JMP	a4;a2:;LEAL	32(R15), CX;Yu;JMP	a4;a3:;AbC;SHLL	$26, CX;SARL	$31, CX;ANDL	$610, CX;a4:;MOVL	SI, 96(SP);MOVL	R11, 92(SP);MOVQ	R12, 128(SP);MOVL	R15, 116(SP);Zw;AgG;Aob;SHRL	$8, R15;Db;JEQ	a7;Ata;ANDL	$32, R12;Lc;JEQ	a5;CMPL	CX, $609;JLS	a6;Lc;a5:;Yk;MOVL	$610, R12;CMOVLNE	R12, R9;Eq;JMP	ap;a6:;Ata;JMP	a9;a7:;MOVQ	R10, 120(SP);Ata;LEAL	45(R12), R10;Ak2;BTL	$1, R10;JCC	a8;CMPL	CX, $610;JCS	a9;Eq;MOVQ	120(SP), R10;MOVL	$610, R9;JMP	ap;a8:;LEAL	32(R12), R10;Se;Aar;JCC	ao;a9:;LEAL	96(BX), R10;Se;Ec;JEQ	aa;Eq;JMP	ab;aa:;LEAL	1292(BX), R10;Se;Ec;Oe;Eq;ab:;AaH;MOVL	116(SP), R10;ADDL	$40, R10;Aeg;JMP	ad;ac:;MOVBLZX	R15B, R10;ad:;LEAL	1184(BX), R13;Au6;Abb;Atz;Aoi;JNE	ae;Db;AaW;Act;ae:;Hm;JNE	af;Db;AaX;Act;af:;LEAL	8(R13), R10;LEAL	4(R13), CX;Yu;ADDL	(R8)(R10*1), CX;Aki;JCC	ag;LEAL	56(R13), R10;Se;LEAL	(R10)(R15*4), R10;Gj;AlW;Db;Act;ag:;Db;AqF;ah:;JNE	ai;Aqc;AnZ;JMP	aj;ai:;MOVBLZX	DIB, R11;aj:;Agr;Pt;Ab2;JNE	ak;Ara;Qe;ak:;Hn;JNE	al;Arb;Qe;al:;LEAL	8(R13), R11;LEAL	4(R13), R15;ArP;ADDL	(R8)(R11*1), R15;CMPL	R12, R15;JCC	am;LEAL	56(R13), R11;Adl;LEAL	(R11)(R12*4), R11;Jh;AwE;Qe;am:;Ja;an:;LEAL	-124(SI), R12;AwW;Kl;Att;AsW;Atx;Ag2;Am0;Agv;AtW;Xw;By;Ab3;We;MOVL	$1783325, DI;Aaa;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;AfQ;Jt;Cd;AcE;ao:;Eq;AfU;MOVQ	120(SP), R10;ap:;JEQ	ar;MOVL	116(SP), R12;BTL	$5, R12;JCS	aq;Db;Yk;Acv;aq:;CMPL	R9, $609;JLS	au;Db;Yk;Acv;ar:;MOVL	116(SP), R12;LEAL	45(R12), CX;Aqu;BTL	$1, CX;JCC	as;Arv;JMP	at;as:;LEAL	32(R12), CX;Yu;at:;Aj6;JLS	ba;au:;Aql;Pp;Ef;JEQ	av;Db;JMP	ax;av:;ApX;Pp;Ef;JNE	aw;As;AaG;aw:;Db;ax:;JNE	ay;Dt;Agz;Aeh;JMP	az;ay:;MOVBLZX	DIB, R9;az:;Ag4;Au7;Se;Kl;Aoj;JNE	b0;Eq;MOVL	$1804800, R9;JMP	b3;b0:;Md;JNE	b1;Eq;MOVL	$1804801, R9;JMP	b3;b1:;LEAL	8(R10), R9;LEAL	4(R10), CX;Yu;ADDL	(R8)(R9*1), CX;CMPL	R11, CX;JCC	b2;LEAL	56(R10), R9;Pp;LEAL	(R9)(R11*4), R9;Fk;MOVL	(R9)(R8*1), R9;Eq;JMP	b3;b2:;Eq;Yk;b3:;JNE	b4;Aqc;AnZ;JMP	b5;b4:;MOVBLZX	R15B, R11;b5:;Agr;Pt;Ab2;JNE	b6;AaW;JMP	b9;b6:;Hn;JNE	b7;AaX;JMP	b9;b7:;Ag9;Ag6;Abb;ADDL	(R8)(R11*1), R13;AeN;JCC	b8;AgA;Se;AkD;Gj;AlW;JMP	b9;b8:;Jx;b9:;LEAL	-108(SI), R11;Att;LEAL	-112(SI), R10;AtW;ADDL	$-112, SI;AiB;Ai5;AkH;Abx;Aof;At3;Xw;By;Ab3;We;MOVL	$1783325, DI;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;Zq;Jt;JMP	dl;ba:;LEAL	36(R12), R9;Pp;Ef;JEQ	bb;LEAL	60(R12), R9;Pp;Db;Acv;bb:;Db;Yk;bc:;MOVL	DI, 112(SP);JEQ	bd;Ef;JGT	bg;Eq;MOVL	$0, CX;Acx;bd:;Qu;MOVL	92(SP), R10;LEAL	36(R10), DI;Yv;Dq;JEQ	bf;LEAL	60(R10), DI;Yv;AgW;JGT	be;Eq;MOVQ	CX, R10;Go;Gb;Acx;be:;Gb;JMP	bg;bf:;Ef;JLE	c1;Gb;bg:;Aql;Pp;Ef;JEQ	bh;Eq;JMP	bi;bh:;ApX;Pp;Ef;Oe;Eq;bi:;JNE	bj;LEAL	40(R12), R9;Aeh;JMP	bk;bj:;MOVBLZX	R15B, R9;bk:;Ag4;Au7;Se;Ang;Aoj;JNE	bl;Eq;MOVL	$1804800, R9;Vx;bl:;Md;JNE	bm;Eq;MOVL	$1804801, R9;Vx;bm:;LEAL	8(R10), R9;LEAL	4(R10), CX;Yu;ADDL	(R8)(R9*1), CX;Aki;JCC	bn;LEAL	56(R10), R9;Pp;LEAL	(R9)(R15*4), R9;Fk;MOVL	(R9)(R8*1), R9;Eq;Vx;bn:;Eq;Yk;bo:;JEQ	bp;Db;AqG;JMP	br;bp:;Ap4;Abb;Eq;JNE	bq;Db;AqG;JMP	br;bq:;Aos;AwI;Db;br:;JNE	bs;MOVL	92(SP), R13;LEAL	40(R13), R15;AuZ;JMP	bt;bs:;MOVBLZX	DIB, R15;MOVL	92(SP), R13;bt:;MOVWLZX	R15, R15;AbC;ADDL	$-65534, R15;JNE	bu;Db;AaW;JMP	bx;bu:;CMPL	R15, $1;JNE	bv;Db;AaX;JMP	bx;bv:;LEAL	8(R10), R15;LEAL	4(R10), DI;Yv;ADDL	(R8)(R15*1), DI;CMPL	CX, DI;JCC	bw;AgA;Se;LEAL	(R10)(CX*4), R10;Gj;AlW;Db;JMP	bx;bw:;Db;AqF;bx:;JEQ	by;Ja;Pi;by:;LEAL	36(R13), R11;Adl;Db;JNE	bz;Ja;Pi;bz:;LEAL	60(R13), R11;Adl;c0:;LEAL	-84(SI), R13;MOVL	R11, (R8)(R13*1);LEAL	-88(SI), R11;Att;LEAL	-92(SI), R10;MOVL	R12, (R8)(R10*1);LEAL	-96(SI), R10;AtW;ADDL	$-96, SI;AiB;MOVL	R9, 84(SP);AkH;Abx;Aof;At3;Xw;By;Ab3;We;MOVL	$1803992, DI;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;MOVL	84(SP), R8;Jt;Cd;AcE;c1:;Eq;Gb;MOVQ	CX, R10;MOVL	$0, CX;c2:;JEQ	c3;Ir;Mz;c3:;LEAL	36(R12), R9;Pp;Ef;JNE	c4;Ir;Mz;c4:;LEAL	60(R12), R9;Pp;c5:;AgV;JLT	dn;MOVL	R13, 108(SP);MOVL	R15, 104(SP);MOVL	R11, 100(SP);Db;JNE	c7;Dt;LEAL	45(R9), CX;Aqu;BTL	$1, CX;JCC	c6;Cd;AaG;c6:;LEAL	32(R9), CX;Yu;Dh;JEQ	c8;Cd;AaG;c7:;Dt;BTL	$5, R9;JCS	dm;c8:;MOVQ	(R10)(R8*1), R9;LEAL	-8(SI), R10;Axt;MOVQ	128(SP), R9;MOVQ	(R9)(R8*1), R9;LEAL	-16(SI), R10;Axt;Xw;By;LEAL	-8(SI), DX;LEAL	-16(SI), CX;LEAL	1160(BX), DI;Ia;Ah;An;Ba;Cv;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn343(SB);Ei;Cx;El;Cl;LEAL	96(BX), R8;MOVQ	168(DX), R9;Yx;INCL	AX;JNE	co;Cs;JEQ	c9;Abf;Cs;JMP	cb;c9:;AkN;Yx;Cs;AcL;Cp;AiK;MOVQ	R9, DX;JMP	dp;ca:;Abf;Cs;cb:;JNE	cc;Atb;Agy;AjB;JMP	cd;cc:;Jg;AqA;cd:;Ag4;An2;Afk;Iy;AjJ;JNE	ce;Yy;Cs;Alu;JMP	ch;ce:;Ih;JNE	cf;Yy;Cs;Alv;JMP	ch;cf:;Aqh;Ap9;ArS;Aov;AeL;JCC	cg;Aqd;Yx;ApE;Dj;ArQ;Afl;Db;JMP	ch;cg:;Afl;Db;MOVL	$0, R8;ch:;JNE	ci;Oo;Aoq;Au3;JMP	cj;ci:;MOVL	104(SP), R12;AqB;cj:;Agr;Pt;Ab2;JNE	ck;AaW;Me;ck:;Hn;JNE	cl;AaX;Me;cl:;Ag9;Ag6;ArU;Aou;AeN;JCC	cm;AgA;Afk;AkD;Gj;ArJ;Me;cm:;Jx;cn:;Atc;LEAL	-44(R11), R12;Atu;LEAL	-48(R11), R10;Af0;LEAL	-48(R11), R8;AsX;MOVL	R10, 64(SP);Ag2;AtC;Agv;Af0;Vw;AuI;Ab3;Cp;We;MOVL	$1783372, DI;Af1;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;Kw;Jt;JMP	dl;co:;CMPL	AX, $2;JNE	d5;Cs;JEQ	cp;Yy;Cs;AaF;cp:;AkN;Yx;Cs;JNE	cr;Cp;AiK;MOVQ	R9, DX;cq:;Cd;AaG;cr:;Yy;Cs;cs:;JNE	ct;MOVL	116(SP), R8;Agy;AjB;JMP	cu;ct:;MOVL	104(SP), R10;AqA;cu:;Ag4;An2;Afk;Iy;AjJ;JNE	cv;Abf;Cs;Alu;JMP	cy;cv:;Ih;JNE	cw;Abf;Cs;Alv;JMP	cy;cw:;Aqh;Ap9;ArS;Aov;AeL;JCC	cx;Aqd;Yx;ApE;Dj;ArQ;MOVL	100(SP), R11;Db;JMP	cy;cx:;MOVL	100(SP), R11;Db;MOVL	$0, R8;cy:;JNE	cz;MOVL	92(SP), R11;Aoq;Au3;JMP	d0;cz:;MOVL	112(SP), R12;AqB;d0:;Agr;Pt;Ab2;JNE	d1;AaW;AcB;d1:;Hn;JNE	d2;AaX;AcB;d2:;Ag9;Ag6;ArU;Aou;AeN;JCC	d3;AgA;Afk;AkD;Gj;ArJ;AcB;d3:;Jx;d4:;Atc;LEAL	-28(R11), R12;Atu;LEAL	-32(R11), R10;Af0;LEAL	-32(R11), R8;AsX;MOVL	R10, 76(SP);Ag2;AtC;Agv;Af0;Vw;AuI;Ab3;Cp;We;MOVL	$1783372, DI;Af1;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;AiH;Jt;Cd;AcE;d5:;Cs;JEQ	d6;Abf;Cs;JMP	d8;d6:;AkN;Yx;Cs;JNE	d7;Cp;AiK;MOVQ	R9, DX;JMP	dp;d7:;Abf;Cs;d8:;JNE	d9;Atb;Agy;AjB;Ch;d9:;Jg;AqA;da:;Ag4;An2;Afk;Iy;AjJ;JNE	db;Yy;Cs;Alu;Tu;db:;Ih;AaI;Yy;Cs;Alv;Tu;dc:;Aqh;Ap9;ArS;Aov;AeL;JCC	dd;Aqd;Yx;ApE;Dj;ArQ;Afl;Db;Tu;dd:;Afl;Db;MOVL	$0, R8;de:;JNE	df;Oo;Aoq;Au3;JMP	dg;df:;MOVL	104(SP), R12;AqB;dg:;Agr;Pt;Ab2;JNE	dh;AaW;JMP	dk;dh:;Hn;JNE	di;AaX;JMP	dk;di:;Ag9;Ag6;ArU;Aou;AeN;JCC	dj;AgA;Afk;AkD;Gj;ArJ;JMP	dk;dj:;Jx;dk:;Atc;LEAL	-60(R11), R12;Atu;LEAL	-64(R11), R10;Af0;LEAL	-64(R11), R8;AsX;MOVL	R10, 72(SP);Ag2;AtC;Agv;Af0;Vw;AuI;Ab3;Cp;We;MOVL	$1783413, DI;Af1;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;Jo;Jt;dl:;As;AcE;dm:;Cd;AaG;dn:;Aql;Pp;Ef;JEQ	do;Db;JMP	dr;do:;ApX;Pp;Ef;JNE	dq;dp:;As;AaG;dq:;Db;dr:;JNE	ds;Dt;LEAL	40(R9), R10;Aeg;JMP	dt;ds:;MOVBLZX	DIB, R10;Dt;dt:;LEAL	1184(BX), CX;Au6;Yu;AiV;Aoi;JNE	du;Db;AaW;JMP	dx;du:;Hm;JNE	dv;Db;AaX;JMP	dx;dv:;Aqf;LEAL	4(CX), BX;MOVL	(R8)(BX*1), BX;ADDL	(R8)(R10*1), BX;CMPL	DI, BX;JCC	dw;LEAL	56(CX), R10;Se;LEAL	(R10)(DI*4), R10;Gj;AlW;Db;Cl;JMP	dx;dw:;Db;Cl;AqF;dx:;JEQ	dy;Eq;Yk;AcD;dy:;LEAL	36(R9), R11;Adl;Db;JNE	dz;Eq;Yk;AcD;dz:;ADDL	$60, R9;Pp;Eq;e0:;JNE	e1;Aqc;AnZ;JMP	e2;e1:;MOVBLZX	R15B, R11;e2:;Agr;AiY;Ab2;JNE	e3;Eq;Ara;Tv;e3:;Hn;JNE	e4;Eq;Arb;Tv;e4:;AaP;LEAL	4(CX), DI;Yv;ADDL	(R8)(R11*1), DI;Ao2;JCC	e5;LEAL	56(CX), R11;Adl;LEAL	(R11)(R15*4), R11;Jh;AwE;Eq;Tv;e5:;Eq;MOVL	$0, R11;e6:;JEQ	e7;Rg;JMP	e9;e7:;Ap4;Abb;Eq;JNE	e8;Rg;JMP	e9;e8:;Aos;AwI;e9:;LEAL	-68(SI), R13;MOVL	R12, (R8)(R13*1);LEAL	-72(SI), R12;AwW;LEAL	-76(SI), R11;MOVL	R9, (R8)(R11*1);LEAL	-80(SI), R9;MOVL	R10, (R8)(R9*1);ADDL	$-80, SI;AiB;MOVL	R9, 68(SP);AkH;Abx;Aof;At3;Xw;By;Ab3;We;MOVL	$1803992, DI;Ah;An;Ba;Cv;Ek;Vp;Ei;Ab;Pv;AiF;Jt;As;ea:;MOVL	CX, 60(SP);LEAQ	-1(DX), CX;Ie;Cl;Ah;An;AgI;Ds;MOVQ	168(CX), DX;Dg;AiK;MOVL	60(SP), CX;eb:;Ai6;By;Ut;Anm;Jv

TEXT ·Fn62(SB), $240-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;MOVL	BX, 84(SP);MOVL	SI, 52(SP);Ai9;Ap;Mm;Vh;Aq;Ce;Ar;Ab;Do;Bu;Cl;Fe;AdH;a2:;AmR;MOVL	DX, 52(SP);Fa;If;Xz;MOVQ	DI, 224(SP);Du;Ah;Bh;Bf;Bg;AdH;Fe;Cl;Ln;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	so;Gk;Gs;Ans;Aai;AbV;Iu;JNE	sn;Atp;Nq;Eb;Aq;Aj;Ar;AdH;Aej;Eh;AdV;CMPQ	CX, $164;JHI	lc;Mt;MOVQ	DI, 224(SP);LEAQ ·Fn62_jt360(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDA54F21D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x25AB0DE2;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC1C3E43E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E3C1BC1;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC1BE9691;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E41696E;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCAE3F57C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x351C0A83;JMP ae;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCAEA2DA7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3515D258;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC708E610;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x38F719EF;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC702EB11;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x38FD14EE;JMP ah;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC6FFD6A1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3900295E;JMP ai;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFBEB3630;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0414C9CF;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFBDFF0EA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x04200F15;JMP ak;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFBFFDE28;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x040021D7;JMP al;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8126D99;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x07ED9266;JMP ap;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA633FC7B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x59CC0384;JMP aq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA62EA9B5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x59D1564A;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAB8FDC1C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x547023E3;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAF4598D3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x50BA672C;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB4787D7A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4B878285;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93050EE7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6CFAF118;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x96C021CA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x693FDE35;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x96CC518E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6933AE71;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C07713D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x63F88EC2;JMP b6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA0FE12AF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5F01ED50;JMP bc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x837730F9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C88CF06;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8365B6EE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7C9A4911;JMP bk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE3234267;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1CDCBD98;JMP bm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEBE9A3CD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x14165C32;JMP br;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEBE36323;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x141C9CDC;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE8277D8C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x17D88273;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA4CEA63;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35B3159C;JMP c1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA58703B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35A78FC4;JMP c3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD8A84C97;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2757B368;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD8AB56D5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2754A92A;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD88E51D9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2771AE26;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD360F658;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2C9F09A7;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD3534175;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2CACBE8A;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x09B2AA3A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF64D55C5;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x09A72462;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF658DB9D;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0476AF58;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFB8950A7;JMP cf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEFF6202B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1009DFD4;JMP ci;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF3DA45D2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0C25BA2D;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE57E37FF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1A81C800;JMP co;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEABD459E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1542BA61;JMP cr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03482584;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCB7DA7B;JMP cu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x089AD3BA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF7652C45;JMP cx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8FEA648;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x070159B7;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16E260AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE91D9F55;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1BCCD258;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE4332DA7;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3FDC7B4B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC02384B4;JMP d9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3BFB3F99;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC404C066;JMP dc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36C89EEA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC9376115;JMP df;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x318FA261;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE705D9E;JMP di;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x54A611D6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAB59EE29;JMP dl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F64D1C6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB09B2E39;JMP do;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x451E8077;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBAE17F88;JMP dr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67CFBF55;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x983040AA;JMP du;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62E7794C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D1886B3;JMP dx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62D91717;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D26E8E8;JMP dy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62D6C976;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D293689;JMP dz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4CB27CCA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB34D8335;JMP e1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F6E22F4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE091DD0B;JMP ic;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x51E91901;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAE16E6FE;JMP e3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F704CE6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE08FB319;JMP id;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F73776D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE08C8892;JMP ie;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F767FF8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE0898007;JMP if;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5724354A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA8DBCAB5;JMP e4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x60443C56;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FBBC3A9;JMP e5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F4E1DEC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE0B1E213;JMP ih;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x410172E0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEFE8D1F;JMP ii;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40FE6389;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF019C76;JMP ij;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4106C90C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEF936F3;JMP ik;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6574E0F4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A8B1F0B;JMP e7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x41048C69;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEFB7396;JMP il;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40F61936;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF09E6C9;JMP im;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40FB4A00;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF04B5FF;JMP in;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40F86A3D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF0795C2;JMP io;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6FBB35A9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9044CA56;JMP e8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40E9F70A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF1608F5;JMP ip;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x40E7BDCD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBF184232;JMP iq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D2EE427;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2D11BD8;JMP ir;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D31CAB6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2CE3549;JMP is;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x750E0428;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8AF1FBD7;JMP e9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB363A8B9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C9C5746;JMP eb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D2BC738;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2D438C7;JMP iu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D3A3A6B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2C5C594;JMP iv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D3D508E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2C2AF71;JMP iw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D340759;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2CBF8A6;JMP ix;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D3716B0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2C8E94F;JMP iy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D1738BD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2E8C742;JMP iz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D1A33B0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2E5CC4F;JMP j0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37EA8DF4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC815720B;JMP j1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37E483AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC81B7C55;JMP j2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37E16D87;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC81E9278;JMP j3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37DE5098;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC821AF67;JMP j4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37DC108F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC823EF70;JMP j5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37D8F3A0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC8270C5F;JMP j6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37D5E449;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC82A1BB6;JMP j7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x38015C78;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC7FEA387;JMP j8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37FE53ED;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC801AC12;JMP j9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBC133835;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x43ECC7CA;JMP ec;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x32A5760B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCD5A89F4;JMP ja;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB71C91AA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x48E36E55;JMP ed;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC151606F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3EAE9F90;JMP ef;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x32AB8055;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCD547FAA;JMP jc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCBE335C1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x341CCA3E;JMP eg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8B19B17D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x74E64E82;JMP ei;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3299F399;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCD660C66;JMP je;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3430A101;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCBCF5EFE;JMP ej;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x329D02F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCD62FD0F;JMP jf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x380BAB54;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC7F454AB;JMP ek;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x32A01FDF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCD5FE020;JMP jg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F318242;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0CE7DBD;JMP el;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x24BFCB75;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDB40348A;JMP en;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1B974050;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE468BFAF;JMP eq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5AF3BA58;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA50C45A7;JMP er;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06DA27BA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF925D845;JMP jl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0B76FF49;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF48900B6;JMP ew;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06D71197;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF928EE68;JMP jm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x068058BE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF97FA741;JMP ex;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06E0246C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF91FDB93;JMP jn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFD77CD88;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x02883277;JMP ey;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06DD3711;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF922C8EE;JMP jo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF82B33CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x07D4CC31;JMP ez;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06E57066;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF91A8F99;JMP jp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x06E333C3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF91CCC3C;JMP jq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEF1C7586;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x10E38A79;JMP f0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x37879B25;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC87864DA;JMP f2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91CD8C04;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E3273FB;JMP f5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9C13F36A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x63EC0C95;JMP f7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0195CE21;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE6A31DE;JMP jv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7E503AAA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x81AFC555;JMP fa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x874D3AEF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78B2C510;JMP fc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x018A6A45;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE7595BA;JMP jy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x018D8068;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE727F97;JMP jz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x01843733;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE7BC8CC;JMP k0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB8715CF0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x478EA30F;JMP fe;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x018749F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE78B60F;JMP k1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDC429BC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x423BD643;JMP ff;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6F94BDAA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x906B4255;JMP fh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79C677FF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86398800;JMP fm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5C05E4AD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA3FA1B52;JMP fq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65290DC1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9AD6F23E;JMP fu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5D354ECD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA2CAB132;JMP fz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x209CB547;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDF634AB8;JMP kc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x596E0041;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA691FFBE;JMP g1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F2482B8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0DB7D47;JMP g4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x44C97F3F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBB3680C0;JMP g7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x85930F68;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7A6CF097;JMP gc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE1675A14;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1E98A5EB;JMP gl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x177421A3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE88BDE5C;JMP kw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x17742D88;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE88BD277;JMP kx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD88404B0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x277BFB4F;JMP gn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF4EAC6B6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0B153949;JMP go;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEBDF3B74;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1420C48B;JMP gp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB58239CD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A7DC632;JMP gq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCB77696B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x34889694;JMP gu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD499BFCB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B664034;JMP gz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC6449C8E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x39BB6371;JMP h6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA8A606EF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5759F910;JMP h9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3CC1E2B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C33E1D4;JMP hc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDF59193;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x420A6E6C;JMP hf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC7099D88;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x38F66277;JMP hj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1CB88208;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE3477DF7;JMP l8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1CB87623;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE34789DC;JMP l9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1CB56519;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE34A9AE6;JMP la;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD189D36D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2E762C92;JMP ho;a4:;Cc;JNE	e0;MOVL	$6347440, R8;Sc;Hp;JMP	s9;a5:;Ql;MOVL	$6353056, R9;Hp;JMP	ru;a6:;Dx;AgS;JLE	a9;Gc;Ab0;JEQ	ac;Ih;JEQ	ad;Ks;JNE	a7;Ac;Ad;Aa;Aq3;Cb;Am;a7:;Ack;JNE	a8;Ac;Ad;Aa;Alh;Cb;Am;a8:;CMPL	R9, $92;JNE	ad;Ac;Ad;Aa;Yn;Cb;Am;a9:;Jc;JGT	aa;Cs;JEQ	hq;Jc;JEQ	ac;JMP	ad;aa:;Ev;JNE	ab;Ac;Ad;Ck;Ahq;Cb;Am;ab:;Akm;JGT	ad;ac:;Ac;Ak;Ax;Fe;JMP	gi;ad:;Ac;Ax;Ak;Fe;Yd;ae:;Ql;MOVL	$6353152, R9;Hp;JMP	rf;af:;Ql;MOVL	$6353248, R9;Hp;JMP	r9;ag:;MOVL	$6353328, R8;Sc;Hp;JMP	r3;ah:;MOVL	$6353408, R8;Sc;Hp;JMP	qx;ai:;Dx;Rp;Sa;Ac;Ad;Aa;MOVL	$162, BX;Cb;Am;aj:;Dx;Xv;JEQ	ao;Rq;Sa;Ac;Fe;Ak;Ax;JMP	ev;ak:;Dx;Xv;JEQ	am;Rq;JNE	an;Ac;Ad;Aa;MOVL	$163, BX;Cb;Am;al:;Dx;Xv;JNE	an;am:;Ac;Ad;Aa;MOVL	$9, BX;Cb;Am;an:;Cs;Acr;ao:;Ac;Ad;Aa;Ahg;Cb;Am;ap:;Dx;Tn;Sa;Ac;Ad;Aa;AhI;Cb;Am;aq:;Dx;AeQ;JEQ	ar;Pz;Ev;JCS	ca;Qh;ar:;Ac;Ad;Aa;Ym;Cb;Am;as:;Dx;AeQ;JEQ	av;Aav;JNE	at;Ac;Fe;Ak;Ax;AcF;at:;Qb;JNE	au;Ac;Ad;Aa;Ahx;Cb;Am;au:;Gc;Ny;CMPL	R8, $69;JEQ	bx;AaN;Ev;JCS	cc;Qh;av:;Ac;Ad;Aa;Alq;Cb;Am;aw:;Dx;AeQ;Sa;Ac;Ad;Aa;Aa5;Cb;Am;ax:;Dx;AeQ;JEQ	bn;Qb;JNE	ay;Ac;Fe;Ak;Ax;JMP	h1;ay:;Iv;It;JCC	az;Ac;Ad;Aa;Uc;Cb;Am;az:;Kf;Kc;JCC	b0;Ac;Ad;Aa;Uc;Cb;Am;b0:;Jl;Gm;JCC	hr;Ac;Ad;Aa;Uc;Cb;Am;b1:;Dx;Yh;Akr;JCS	b2;Ach;JEQ	b2;Rq;Sa;Ac;Ad;Aa;Afc;Cb;Am;b2:;Ac;Ad;Ck;Ahq;Cb;Am;b3:;Dx;Aci;Sa;Ac;Ad;Aa;Ahm;Cb;Am;b4:;Dx;Aci;Sa;Ac;Ad;Aa;Ada;Cb;Am;b5:;Dx;Aci;Sa;Ac;Ad;Aa;Ahl;Cb;Am;b6:;Dx;Gc;ADDL	$-117, R8;JNE	b7;Ac;Ad;Aa;Aa3;Cb;Am;b7:;LEAL	-118(R9), R10;Hm;JLS	b9;AeP;JNE	b8;Ac;Ad;Aa;Yq;Cb;Am;b8:;CMPL	R9, $85;JEQ	bb;b9:;AaN;Ev;JCS	ba;Ef;Acr;Ac;Ad;Aa;AcV;Cb;Am;ba:;Ac;Ad;Aa;Aq6;Cb;Am;bb:;Ac;Ad;Aa;Ahz;Cb;Am;bc:;Dx;Gc;ADDL	$-117, R8;JEQ	bh;LEAL	-118(R9), R10;Hm;JLS	bd;AeP;JEQ	bg;CMPL	R9, $85;JEQ	bf;bd:;Wv;ANDL	$-8, R9;CMPL	R9, $48;JEQ	be;Ir;MOVL	$11, R10;JMP	qs;be:;Ac;Ad;Aa;Afa;Cb;Am;bf:;Ac;Ad;Aa;AhA;Cb;Am;bg:;Ac;Ad;Aa;Aa0;Cb;Am;bh:;Ac;Ad;Aa;Aa4;Cb;Am;bi:;Dx;Aax;JEQ	bj;Cs;Acr;Rp;JNE	qq;Qh;bj:;Ac;Ad;Aa;Ae4;Cb;Am;bk:;Dx;Qb;JEQ	bl;AgE;Vu;JEQ	c2;Qh;bl:;Ac;Ad;Aa;AaY;Cb;Am;bm:;Dx;Qb;JNE	bo;bn:;Ac;Ad;Aa;AcX;Cb;Am;bo:;Gc;Ny;Apd;JEQ	bx;AaN;Ev;JCC	bp;Ac;Ad;Aa;Ol;Cb;Am;bp:;LEAL	-65(R9), R8;Gm;JCC	bq;Ac;Ad;Aa;Ol;Cb;Am;bq:;LEAL	-97(R9), R8;Gm;JCC	hs;Ac;Ad;Aa;Ol;Cb;Am;br:;Dx;Qb;JEQ	bs;Aeu;Vu;JEQ	c6;Qh;bs:;Ac;Ad;Aa;Ud;Cb;Am;bt:;Dx;Gc;Aog;JEQ	bu;Ks;JNE	bv;bu:;Ac;Ad;Aa;AaZ;Cb;Am;bv:;AaN;Ev;JCS	ce;Qh;bw:;Dx;Gc;Ny;Apd;Rz;bx:;Ac;Ad;Aa;Ae6;Cb;Am;by:;AaN;Ev;JCC	bz;Ac;Ad;Aa;Ol;Cb;Am;bz:;LEAL	-65(R9), R8;Gm;JCC	c0;Ac;Ad;Aa;Ol;Cb;Am;c0:;LEAL	-97(R9), R8;Gm;JCC	ht;Ac;Ad;Aa;Ol;Cb;Am;c1:;Dx;AgE;Vu;Sa;c2:;Ac;Ad;Aa;All;Cb;Am;c3:;Dx;Gc;AgE;CMPL	R8, $56;JEQ	cc;ANDL	$-8, R9;CMPL	R9, $48;Sa;Ac;Ad;Aa;Alj;Cb;Am;c4:;Dx;Aeu;Vu;JEQ	qq;Qh;c5:;Dx;Aeu;Vu;Sa;c6:;Ac;Ad;Aa;Alm;Cb;Am;c7:;Dx;Aeu;Vu;Sa;Ac;Ad;Aa;Ae9;Cb;Am;c8:;Dx;Pz;Ev;JCS	qg;Qh;c9:;Dx;Pz;Ev;JCC	pd;ca:;Ac;Ad;Aa;Aln;Cb;Am;cb:;Dx;Pz;Ev;JCC	pd;cc:;Ac;Ad;Aa;Ahn;Cb;Am;cd:;Dx;Pz;Ev;JCC	pd;ce:;Ac;Ad;Aa;Alo;Cb;Am;cf:;Dx;Iv;It;JCC	cg;Ac;Ad;Aa;Ac7;Cb;Am;cg:;Kf;Kc;JCC	ch;Ac;Ad;Aa;Ac7;Cb;Am;ch:;Jl;Gm;JCC	hu;Ac;Ad;Aa;Ac7;Cb;Am;ci:;Dx;Iv;It;JCC	cj;Ac;Ad;Aa;AcV;Cb;Am;cj:;Kf;Kc;JCC	ck;Ac;Ad;Aa;AcV;Cb;Am;ck:;Jl;Gm;JCC	hv;Ac;Ad;Aa;AcV;Cb;Am;cl:;Dx;Iv;It;JCC	cm;Ac;Ad;Aa;Uc;Cb;Am;cm:;Kf;Kc;JCC	cn;Ac;Ad;Aa;Uc;Cb;Am;cn:;Jl;Gm;JCC	hw;Ac;Ad;Aa;Uc;Cb;Am;co:;Dx;Iv;It;JCC	cp;Ac;Ad;Aa;Ol;Cb;Am;cp:;Kf;Kc;JCC	cq;Ac;Ad;Aa;Ol;Cb;Am;cq:;Jl;Gm;JCC	hx;Ac;Ad;Aa;Ol;Cb;Am;cr:;Dx;Iv;It;JCC	cs;Ac;Ad;Aa;Yp;Cb;Am;cs:;Kf;Kc;JCC	ct;Ac;Ad;Aa;Yp;Cb;Am;ct:;Jl;Gm;JCC	hy;Ac;Ad;Aa;Yp;Cb;Am;cu:;Dx;Iv;It;JCC	cv;Ac;Ad;Aa;Yo;Cb;Am;cv:;Kf;Kc;JCC	cw;Ac;Ad;Aa;Yo;Cb;Am;cw:;Jl;Gm;JCC	hz;Ac;Ad;Aa;Yo;Cb;Am;cx:;Dx;Iv;It;JCC	cy;Ac;Ad;Aa;Yq;Cb;Am;cy:;Kf;Kc;JCC	cz;Ac;Ad;Aa;Yq;Cb;Am;cz:;Jl;Gm;JCC	i0;Ac;Ad;Aa;Yq;Cb;Am;d0:;Dx;Iv;It;JCC	d1;Ac;Ad;Aa;Aa0;Cb;Am;d1:;Kf;Kc;JCC	d2;Ac;Ad;Aa;Aa0;Cb;Am;d2:;Jl;Gm;JCC	i1;Ac;Ad;Aa;Aa0;Cb;Am;d3:;Dx;Iv;It;JCC	d4;Ac;Ad;Aa;Aa1;Cb;Am;d4:;Kf;Kc;JCC	d5;Ac;Ad;Aa;Aa1;Cb;Am;d5:;Jl;Gm;JCC	i2;Ac;Ad;Aa;Aa1;Cb;Am;d6:;Dx;Iv;It;JCC	d7;Ac;Ad;Aa;Aa2;Cb;Am;d7:;Kf;Kc;JCC	d8;Ac;Ad;Aa;Aa2;Cb;Am;d8:;Jl;Gm;JCC	i3;Ac;Ad;Aa;Aa2;Cb;Am;d9:;Dx;Iv;It;JCC	da;Ac;Ad;Aa;Aa3;Cb;Am;da:;Kf;Kc;JCC	db;Ac;Ad;Aa;Aa3;Cb;Am;db:;Jl;Gm;JCC	i4;Ac;Ad;Aa;Aa3;Cb;Am;dc:;Dx;Iv;It;JCC	dd;Ac;Ad;Aa;Aa4;Cb;Am;dd:;Kf;Kc;JCC	de;Ac;Ad;Aa;Aa4;Cb;Am;de:;Jl;Gm;JCC	i5;Ac;Ad;Aa;Aa4;Cb;Am;df:;Dx;Iv;It;JCC	dg;Ac;Ad;Aa;AcY;Cb;Am;dg:;Kf;Kc;JCC	dh;Ac;Ad;Aa;AcY;Cb;Am;dh:;Jl;Gm;JCC	i6;Ac;Ad;Aa;AcY;Cb;Am;di:;Dx;Iv;It;JCC	dj;Ac;Ad;Aa;AcZ;Cb;Am;dj:;Kf;Kc;JCC	dk;Ac;Ad;Aa;AcZ;Cb;Am;dk:;Jl;Gm;JCC	i7;Ac;Ad;Aa;AcZ;Cb;Am;dl:;Dx;Iv;It;JCC	dm;Ac;Ad;Aa;Ac0;Cb;Am;dm:;Kf;Kc;JCC	dn;Ac;Ad;Aa;Ac0;Cb;Am;dn:;Jl;Gm;JCC	i8;Ac;Ad;Aa;Ac0;Cb;Am;do:;Dx;Iv;It;JCC	dp;Ac;Ad;Aa;Ac1;Cb;Am;dp:;Kf;Kc;JCC	dq;Ac;Ad;Aa;Ac1;Cb;Am;dq:;Jl;Gm;JCC	i9;Ac;Ad;Aa;Ac1;Cb;Am;dr:;Dx;Iv;It;JCC	ds;Ac;Ad;Aa;Ac2;Cb;Am;ds:;Kf;Kc;JCC	dt;Ac;Ad;Aa;Ac2;Cb;Am;dt:;Jl;Gm;JCC	ia;Ac;Ad;Aa;Ac2;Cb;Am;du:;Dx;Iv;It;JCC	dv;Ac;Ad;Aa;Ac3;Cb;Am;dv:;Kf;Kc;JCC	dw;Ac;Ad;Aa;Ac3;Cb;Am;dw:;Jl;Gm;JCC	ib;Ac;Ad;Aa;Ac3;Cb;Am;dx:;Cc;JNE	e0;MOVL	$6353600, R8;Sc;Hp;JMP	qb;dy:;Cc;JNE	e0;Ql;MOVL	$6353712, R9;Hp;JMP	pv;dz:;Cc;JNE	e0;Ql;MOVL	$6353824, R9;Hp;JMP	pf;e0:;Ac;Ad;Aa;Ac4;Cb;Am;e1:;Cc;JNE	e2;Ql;MOVL	$6353936, R9;Hp;JMP	ox;e2:;Ac;Ad;Aa;Ac4;Cb;Am;e3:;Az;Bk;AuU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ov;Bp;Au;Bo;Bl;Ao;Bc;JNE	ou;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Acm;Oi;Do;Aa;Ac6;Da;Am;e4:;Az;Bk;MOVW	$7, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	ot;Bp;Au;Bo;Bl;Ao;Bc;JNE	os;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;CMPL	SI, $46;Oi;Do;Aa;Ym;Da;Am;e5:;Az;Bk;MOVW	$7, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	or;Bp;Au;Bo;Bl;Ao;Bc;JNE	oq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JEQ	e6;Ri;Gx;JCS	hm;JMP	ig;e6:;Dk;Ai;Aa;Ym;Da;Am;e7:;Az;Bk;AuS;Bm;Be;At;Ay;Br;Bq;Bi;JLS	op;Bp;Au;Bo;Bl;Ao;Bc;JNE	oo;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Ahl;Da;Am;e8:;Az;Bk;MOVW	$20, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	on;Bp;Au;Bo;Bl;Ao;Bc;JNE	om;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Afe;Da;Am;e9:;Az;Bk;AxG;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ol;Bp;Au;Bo;Bl;Ao;Bc;JNE	ok;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Ace;JEQ	ea;AeG;JNE	it;Dk;Ai;Aa;Ald;Da;Am;ea:;Dk;Ai;Aa;AlN;Da;Am;eb:;Az;Bk;AxG;Bm;Be;At;Ay;Br;Bq;Bi;JLS	oj;Bp;Au;Bo;Bl;Ao;Bc;JNE	oi;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;CMPL	SI, $124;Oi;Do;Aa;Ald;Da;Am;ec:;Az;Bk;MOVW	$44, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	oh;Bp;Au;Bo;Bl;Ao;Bc;JNE	og;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Ada;Da;Am;ed:;Az;Bk;AxO;Bm;Be;At;Ay;Br;Bq;Bi;JLS	of;Bp;Au;Bo;Bl;Ao;Bc;JNE	oe;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;CMPL	DI, $43;JEQ	ee;Ace;JNE	jb;Dk;Ai;Aa;Afg;Da;Am;ee:;Dk;Ai;Aa;AhJ;Da;Am;ef:;Az;Bk;AxO;Bm;Be;At;Ay;Br;Bq;Bi;JLS	od;Bp;Au;Bo;Bl;Ao;Bc;JNE	oc;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Afg;Da;Am;eg:;Az;Bk;AxP;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ob;Bp;Au;Bo;Bl;Ao;Bc;JNE	oa;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Acd;JEQ	eh;Ace;JNE	jd;Dk;Ai;Aa;Afh;Da;Am;eh:;Dk;Ai;Aa;Afd;Da;Am;ei:;Az;Bk;AxP;Bm;Be;At;Ay;Br;Bq;Bi;JLS	o9;Bp;Au;Bo;Bl;Ao;Bc;JNE	o8;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Afh;Da;Am;ej:;Az;Bk;MOVW	$64, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	o7;Bp;Au;Bo;Bl;Ao;Bc;JNE	o6;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Ahm;Da;Am;ek:;Az;Bk;MOVW	$65, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	o5;Bp;Au;Bo;Bl;Ao;Bc;JNE	o4;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;AhO;Da;Am;el:;Az;Bk;AxQ;Bm;Be;At;Ay;Br;Bq;Bi;JLS	o3;Bp;Au;Bo;Bl;Ao;Bc;JNE	o2;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AoO;JEQ	eo;CMPL	DI, $94;JNE	em;Dk;Ai;Aa;Ala;Da;Am;em:;Ace;JNE	jh;Dk;Ai;Aa;AhM;Da;Am;en:;Az;Bk;AxQ;Bm;Be;At;Ay;Br;Bq;Bi;JLS	o1;Bp;Au;Bo;Bl;Ao;Bc;JNE	o0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AoO;JNE	ep;eo:;Dk;Ai;Aa;AqW;Da;Am;ep:;CMPL	DI, $94;JNE	ji;Dk;Ai;Aa;Ak9;Da;Am;eq:;Az;Bk;AxR;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nz;Bp;Au;Bo;Bl;Ao;Bc;JNE	ny;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Tg;JEQ	es;Aat;JNE	jj;Ck;JMP	ev;er:;Az;Bk;AxR;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nx;Bp;Au;Bo;Bl;Ao;Bc;JNE	nw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Tg;JNE	et;es:;Dk;Ai;Aa;Ahg;Da;Am;et:;Ace;JNE	eu;Dk;Ai;Aa;Aa6;Da;Am;eu:;Aat;JNE	jk;Ck;ev:;Dk;Ai;Aq7;Abw;Aa;Am;ew:;Az;Bk;MOVW	$68, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	nv;Bp;Au;Bo;Bl;Ao;Bc;JNE	nu;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;AhK;Da;Am;ex:;Az;Bk;MOVW	$69, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	nt;Bp;Au;Bo;Bl;Ao;Bc;JNE	ns;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;Aff;Da;Am;ey:;Az;Bk;MOVW	$70, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	nr;Bp;Au;Bo;Bl;Ao;Bc;JNE	nq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;AhL;Da;Am;ez:;Az;Bk;MOVW	$71, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	np;Bp;Au;Bo;Bl;Ao;Bc;JNE	no;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Qd;Oi;Do;Aa;AhN;Da;Am;f0:;Az;Bk;AnT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nn;Bp;Au;Bo;Bl;Ao;Bc;JNE	nm;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Gv;Aep;JNE	f1;Dk;Ai;Aa;Ak8;Da;Am;f1:;Hz;JEQ	f9;Tn;JEQ	f4;JMP	jr;f2:;Az;Bk;AnT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nl;Bp;Au;Bo;Bl;Ao;Bc;JNE	nk;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Gv;Aep;JNE	f3;Dk;Ai;Aa;Ahj;Da;Am;f3:;Hz;JEQ	f9;Tn;JNE	js;f4:;Dk;Ai;Aa;AhI;Da;Am;f5:;Az;Bk;AnT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nj;Bp;Au;Bo;Bl;Ao;Bc;JNE	ni;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Aep;JNE	f6;Dk;Ai;Aa;Ak8;Da;Am;f6:;Hz;JEQ	f9;JMP	jt;f7:;Az;Bk;AnT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nh;Bp;Au;Bo;Bl;Ao;Bc;JNE	ng;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Aep;JNE	f8;Dk;Ai;Aa;Ahj;Da;Am;f8:;Hz;JNE	ju;f9:;Dk;Ai;Aa;Alb;Da;Am;fa:;Az;Bk;AxS;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nf;Bp;Au;Bo;Bl;Ao;Bc;JNE	ne;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AjI;JNE	fb;Dk;Ai;Aa;Alc;Da;Am;fb:;Hz;JNE	jw;Dk;Ai;Aa;Ahk;Da;Am;fc:;Az;Bk;AxS;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nd;Bp;Au;Bo;Bl;Ao;Bc;JNE	nc;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AjI;Pk;Dk;Ai;Aa;Alc;Da;Am;fd:;Hz;JNE	jx;Dk;Ai;Aa;Fh;Da;Am;fe:;Az;Bk;Agm;Bm;Be;At;Ay;Br;Bq;Bi;JLS	nb;Bp;Au;Bo;Bl;Ao;Bc;JNE	na;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;MOVQ	CX, 224(SP);Cw;Le;MOVL	$800, DI;Dx;JMP	n1;ff:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mz;Bp;Au;Bo;Bl;Ao;Bc;JNE	my;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Gx;JEQ	fg;Dq;JEQ	k3;AeJ;AcN;JMP	k2;fg:;Dk;Ai;JMP	g0;fh:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mx;Bp;Au;Bo;Bl;Ao;Bc;JNE	mw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JLE	fk;Aat;JNE	fj;fi:;Dk;Ai;Aa;AqX;Da;Am;fj:;AeJ;JNE	fn;JMP	k4;fk:;Tg;JEQ	fl;Dq;JNE	fn;JMP	k5;fl:;Dk;Ai;Aa;Alf;Da;Am;fm:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mv;Bp;Au;Bo;Bl;Ao;Bc;JNE	mu;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JLE	fp;Aat;JNE	fo;fn:;Dk;Ai;Aa;Aho;Da;Am;fo:;AeJ;JNE	ft;JMP	k6;fp:;Tg;JEQ	fr;Dq;JNE	ft;JMP	k7;fq:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mt;Bp;Au;Bo;Bl;Ao;Bc;JNE	ms;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Tg;JNE	fs;fr:;Dk;Ai;Aa;AqZ;Da;Am;fs:;Dq;JEQ	k9;AeJ;JEQ	k8;ft:;Dk;Ai;Aa;Alf;Da;Am;fu:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mr;Bp;Au;Bo;Bl;Ao;Bc;JNE	mq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AoN;JLE	fw;CMPL	DI, $32;JEQ	fx;Aat;JEQ	fv;AeJ;JNE	fy;JMP	ka;fv:;Dk;Ai;Aa;AqY;Da;Am;fw:;Dq;JEQ	kb;ADDL	$-9, DI;Xr;JHI	fy;fx:;Dk;Ai;Aa;Aq0;Da;Am;fy:;Dk;Ai;Aa;Aho;Da;Am;fz:;Az;Bk;Agn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mp;Bp;Au;Bo;Bl;Ao;Bc;JNE	mo;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Er;JEQ	le;CMPL	SI, $96;JEQ	le;Do;g0:;Aa;Aho;Da;Am;g1:;Az;Bk;Ajv;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mn;Bp;Au;Bo;Bl;Ao;Bc;JNE	mm;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Xs;JLE	g3;Tg;JNE	g2;Dk;Ai;Aa;Ali;Da;Am;g2:;Ti;JEQ	kd;Ck;Yd;g3:;Dq;JEQ	kg;Gx;JEQ	kf;Xq;JEQ	ke;Ck;Yd;g4:;Az;Bk;Ajv;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ml;Bp;Au;Bo;Bl;Ao;Bc;JNE	mk;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Xs;JLE	g6;Tg;JEQ	g8;Aat;JNE	g5;Ck;Yd;g5:;Ti;JNE	gb;JMP	kh;g6:;Dq;JEQ	kk;Gx;JEQ	kj;Xq;JNE	gb;JMP	ki;g7:;Az;Bk;Ajv;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mj;Bp;Au;Bo;Bl;Ao;Bc;JNE	mi;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Xs;JLE	ga;Tg;JNE	g9;g8:;Dk;Ai;Aa;Aq1;Da;Am;g9:;Ti;JNE	gb;JMP	kl;ga:;Dq;JEQ	ko;Gx;JEQ	kn;Xq;JEQ	km;gb:;Dk;Ai;Aa;Ali;Da;Am;gc:;Az;Bk;Ajv;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mh;Bp;Au;Bo;Bl;Ao;Bc;JNE	mg;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;AoN;JLE	gg;Gv;ADDL	$-32, DI;JNE	gd;Ck;JMP	gi;gd:;Hz;JNE	ge;Ck;Yd;ge:;Vr;JEQ	kq;Rq;JNE	gf;Dk;Ai;Aa;Alh;Da;Am;gf:;Aax;JEQ	kp;Ck;Yd;gg:;AoK;JLS	gh;Ck;Yd;gh:;MOVLQSX	DI, DI;Lp;Ax;Nb;SHLL	CX, R8;TESTL	$14848, R8;JEQ	gj;Kp;Ck;gi:;Dk;Ai;Aq2;Abw;Aa;Am;gj:;TESTL	$1025, R8;JNE	kr;Kp;Ck;gk:;Dk;Ai;Ahp;Abw;Aa;Am;gl:;Az;Bk;Ajv;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mf;Bp;Au;Bo;Bl;Ao;Bc;JNE	me;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Akb;JLE	gm;Xq;JEQ	kt;Ti;JEQ	ks;Dk;Ai;Aa;Ahp;Da;Am;gm:;Dq;JEQ	kv;Gx;JEQ	ku;Dk;Ai;Aa;Ahp;Da;Am;gn:;Az;Bk;AxT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	md;Bp;Au;Bo;Bl;Ao;Bc;JNE	mc;Al;Ac;Ap;Aq;Aj;Ar;MOVL	192(SP), CX;Agx;Ab;Bu;AeC;JCC	ky;Do;Ai;Aa;AcV;Da;Am;go:;Az;Bk;AxT;Bm;Be;At;Ay;Br;Bq;Bi;JLS	mb;Bp;Au;Bo;Bl;Ao;Bc;JNE	ma;Al;Ac;Ap;Aq;Aj;Ar;MOVL	192(SP), CX;Agx;Ab;Bu;AeC;JCC	kz;Do;Ai;Aa;Aq5;Da;Am;gp:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	m9;Bp;Au;Bo;Bl;Ao;Bc;JNE	m8;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;MOVQ	CX, 224(SP);Cw;MOVL	$-2, SI;MOVL	$6360432, DI;Dx;JMP	m4;gq:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	m2;Bp;Au;Bo;Bl;Ao;Bc;JNE	m1;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JEQ	gv;Ka;JNE	gr;Ck;AcF;gr:;Mx;JEQ	gt;Gv;Ft;AeI;JEQ	hk;Li;AgE;CMPL	R8, $56;JEQ	gs;Aoz;AgO;JEQ	m0;JMP	l0;gs:;Dk;Ai;Aa;Ahn;Da;Am;gt:;Dk;Ai;Aa;Ae8;Da;Am;gu:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lz;Bp;Au;Bo;Bl;Ao;Bc;JNE	ly;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JNE	gw;gv:;Dk;Ai;Aa;Alq;Da;Am;gw:;Ka;JNE	gx;Ck;AcF;gx:;Mx;JEQ	gy;Gv;Ft;AeI;JEQ	hk;Yf;Gx;JCC	l1;Ck;JMP	lx;gy:;Dk;Ai;Aa;Ahv;Da;Am;gz:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lw;Bp;Au;Bo;Bl;Ao;Bc;JNE	lv;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Th;JEQ	h5;Ka;JNE	h0;Ck;AcF;h0:;Mx;Bt;Ck;h1:;Dk;Ai;AcW;Abw;Aa;Am;h2:;Gv;Ft;CMPL	DI, $80;JEQ	hk;Yf;Gx;JCC	h3;Dk;Ai;Aa;Uc;Da;Am;h3:;Ag3;Xt;JCC	h4;Dk;Ai;Aa;Uc;Da;Am;h4:;LEAL	-97(R8), DI;Xt;JCC	l2;Dk;Ai;Aa;Uc;Da;Am;h5:;Dk;Ai;Aa;Ae7;Da;Am;h6:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lu;Bp;Au;Bo;Bl;Ao;Bc;JNE	lt;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Mx;JEQ	h8;Ka;JNE	h7;Ck;AcF;h7:;Aoy;AgO;JNE	l3;Dk;Ai;Aa;All;Da;Am;h8:;Dk;Ai;Aa;AaY;Da;Am;h9:;Az;Bk;Ago;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ls;Bp;Au;Bo;Bl;Ao;Bc;JNE	lr;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Mx;JEQ	hb;Ka;Na;Ck;AcF;ha:;Aoz;AgO;JNE	l4;Dk;Ai;Aa;Alm;Da;Am;hb:;Dk;Ai;Aa;Ud;Da;Am;hc:;Az;Bk;AuW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lq;Bp;Au;Bo;Bl;Ao;Bc;JNE	lp;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Mx;JEQ	he;Ka;JNE	hd;Ck;AcF;hd:;Gv;Ft;AeI;JEQ	hk;Yf;Gx;JCS	hm;JMP	l5;he:;Dk;Ai;Aa;Ahw;Da;Am;hf:;Az;Bk;AuW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lo;Bp;Au;Bo;Bl;Ao;Bc;JNE	ln;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Mx;JEQ	hi;Ka;AaJ;Ck;hg:;Dk;Ai;Alr;Abw;Aa;Am;hh:;Ri;Gx;JCC	l6;Dk;Ai;Aa;Alo;Da;Am;hi:;Dk;Ai;Aa;AaZ;Da;Am;hj:;Az;Bk;AuW;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lm;Bp;Au;Bo;Bl;Ao;Bc;JNE	ll;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Fv;Ka;JEQ	hn;Gv;Ft;AeI;JNE	hl;hk:;Dk;Ai;Aa;Ae6;Da;Am;hl:;Yf;Gx;JCC	l7;hm:;Dk;Ai;Aa;Aln;Da;Am;hn:;Dk;Ai;Aa;Alr;Da;Am;ho:;Az;Bk;MOVW	$94, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	li;Bp;Au;Bo;Bl;Ao;Bc;JNE	lh;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Ng;Er;JEQ	le;Acm;JEQ	le;Do;Aa;Aq7;Da;hp:;Az;AcS;Be;At;AkY;Hl;Hk;Bi;JLS	lg;Hj;Au;Anr;MOVQ	8(R9)(DI*1), DI;AbU;Rr;AaC;JMP	lf;hq:;Ac;Ak;Ep;Fp;hr:;Ac;Ak;Ep;Fp;hs:;Ac;Ak;Ep;Fp;ht:;Ac;Ak;Ep;Fp;hu:;Ac;Ak;Ep;Fp;hv:;Ac;Ak;Ep;Fp;hw:;Ac;Ak;Ep;Fp;hx:;Ac;Ak;Ep;Fp;hy:;Ac;Ak;Ep;Fp;hz:;Ac;Ak;Ep;Fp;i0:;Ac;Ak;Ep;Fp;i1:;Ac;Ak;Ep;Fp;i2:;Ac;Ak;Ep;Fp;i3:;Ac;Ak;Ep;Fp;i4:;Ac;Ak;Ep;Fp;i5:;Ac;Ak;Ep;Fp;i6:;Ac;Ak;Ep;Fp;i7:;Ac;Ak;Ep;Fp;i8:;Ac;Ak;Ep;Fp;i9:;Ac;Ak;Ep;Fp;ia:;Ac;Ak;Ep;Fp;ib:;Ac;Ak;Ep;Fp;ic:;Gt;Ed;id:;MOVL	$3, AX;Ed;ie:;AlA;Ed;if:;MOVL	$7, AX;Ed;ig:;Ai;Eo;ih:;MOVL	$9, AX;Ed;ii:;MOVL	$10, AX;Ed;ij:;AqP;Ed;ik:;MOVL	$13, AX;Ed;il:;MOVL	$16, AX;Ed;im:;MOVL	$17, AX;Ed;in:;MOVL	$18, AX;Ed;io:;MOVL	$20, AX;Ed;ip:;MOVL	$22, AX;Ed;iq:;MOVL	$23, AX;Ed;ir:;MOVL	$24, AX;Ed;is:;MOVL	$26, AX;Ed;it:;Ai;Eo;iu:;MOVL	$29, AX;Ed;iv:;MOVL	$30, AX;Ed;iw:;MOVL	$31, AX;Ed;ix:;MOVL	$32, AX;Ed;iy:;Ahu;Ed;iz:;Ark;Ed;j0:;Arl;Ed;j1:;Arm;Ed;j2:;Arn;Ed;j3:;Aro;Ed;j4:;Arp;Ed;j5:;Arq;Ed;j6:;MOVL	$41, AX;Ed;j7:;MOVL	$42, AX;Ed;j8:;MOVL	$43, AX;Ed;j9:;MOVL	$44, AX;Ed;ja:;MOVL	$62, AX;Ed;jb:;Ai;Eo;jc:;MOVL	$63, AX;Ed;jd:;Ai;Eo;je:;MOVL	$64, AX;Ed;jf:;MOVL	$65, AX;Ed;jg:;MOVL	$66, AX;Ed;jh:;Ai;Eo;ji:;Ai;Eo;jj:;Ai;Eo;jk:;Ai;Eo;jl:;MOVL	$68, AX;Ed;jm:;MOVL	$69, AX;Ed;jn:;MOVL	$70, AX;Ed;jo:;MOVL	$71, AX;Ed;jp:;MOVL	$72, AX;Ed;jq:;MOVL	$73, AX;Ed;jr:;Ai;Eo;js:;Ai;Eo;jt:;Cd;Fp;ju:;Cd;Fp;jv:;MOVL	$75, AX;Ed;jw:;Cd;Fp;jx:;Cd;Fp;jy:;MOVL	$77, AX;Ed;jz:;MOVL	$78, AX;Ed;k0:;MOVL	$79, AX;Ed;k1:;MOVL	$80, AX;Ed;k2:;Ai;Eo;k3:;Ai;Eo;k4:;Ai;Eo;k5:;Ai;Eo;k6:;Ai;Eo;k7:;Ai;Eo;k8:;Ai;Eo;k9:;Ai;Eo;ka:;Cd;Fp;kb:;Cd;Fp;kc:;MOVL	$82, AX;Ed;kd:;Ai;Eo;ke:;Ai;Eo;kf:;Ai;Eo;kg:;Ai;Eo;kh:;Ai;Eo;ki:;Ai;Eo;kj:;Ai;Eo;kk:;Ai;Eo;kl:;Ai;Eo;km:;Ai;Eo;kn:;Ai;Eo;ko:;Ai;Eo;kp:;Ai;Eo;kq:;Cd;Fp;kr:;Ai;Eo;ks:;Cd;Fp;kt:;Ai;Eo;ku:;Cd;Fp;kv:;Ai;Eo;kw:;MOVL	$84, AX;Ed;kx:;MOVL	$85, AX;Ed;ky:;Ai;Eo;kz:;Ai;Eo;l0:;Ai;Eo;l1:;Ai;Eo;l2:;Cd;Fp;l3:;Ai;Eo;l4:;Ai;Eo;l5:;Ai;Eo;l6:;Ai;Eo;l7:;Ai;Eo;l8:;MOVL	$88, AX;Ed;l9:;MOVL	$89, AX;Ed;la:;MOVL	$94, AX;lb:;Az;Bk;AnU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	lk;Bp;Au;Bo;Bl;Ao;Bc;JNE	lj;Al;Ac;Ap;Aq;Aj;Ar;Ds;Qy;Dg;Ai;Eo;lc:;Ac;Ak;As;ld:;Ge;Ab6;Ut;AbG;Jv;le:;Hr;Cd;Fp;lf:;Fd;Fx;Ag;Af;lg:;Ae;lh:;Ag;Af;li:;Ae;lj:;Ag;Af;lk:;Ae;ll:;Ag;Af;lm:;Ae;ln:;Ag;Af;lo:;Ae;lp:;Ag;Af;lq:;Ae;lr:;Ag;Af;ls:;Ae;lt:;Ag;Af;lu:;Ae;lv:;Ag;Af;lw:;Ae;lx:;Dk;Ai;Alk;Abw;Aa;Am;ly:;Ag;Af;lz:;Ae;m0:;Dk;Ai;Aa;Alj;Da;Am;m1:;Ag;Af;m2:;Ae;m3:;Vn;m4:;Cz;Ct;JGE	m5;MOVL	DI, 196(SP);MOVL	SI, 68(SP);Ah;Bh;Bf;Bg;MOVQ	224(SP), CX;MOVL	68(SP), SI;MOVL	196(SP), DI;Dx;Cr;Ab;m5:;Zv;Au0;AgT;JEQ	m7;ADDL	$2, SI;CMPL	SI, $23;JLS	m3;Aeu;Vu;JNE	m6;Ak;JMP	m0;m6:;Ad;Eo;m7:;LEAL	2(DI), R8;Dj;MOVWLZX	(R8)(CX*1), R8;Dk;Ad;Aa;Ap;Da;Am;m8:;Ag;Af;m9:;Ae;ma:;Ag;Af;mb:;Ae;mc:;Ag;Af;md:;Ae;me:;Ag;Af;mf:;Ae;mg:;Ag;Af;mh:;Ae;mi:;Ag;Af;mj:;Ae;mk:;Ag;Af;ml:;Ae;mm:;Ag;Af;mn:;Ae;mo:;Ag;Af;mp:;Ae;mq:;Ag;Af;mr:;Ae;ms:;Ag;Af;mt:;Ae;mu:;Ag;Af;mv:;Ae;mw:;Ag;Af;mx:;Ae;my:;Ag;Af;mz:;Ae;n0:;Zz;AmX;n1:;Cz;Ct;JGE	n2;MOVL	DI, 176(SP);MOVL	SI, 188(SP);Ah;Bh;Bf;Bg;MOVQ	224(SP), CX;MOVL	188(SP), SI;MOVL	176(SP), DI;Dx;Cr;Ab;n2:;Zv;SHRL	$1, DI;LEAL	(DI)(SI*1), R10;MOVQ	·_consts+32(SB), R11;LEAL	(R11)(R10*8), R12;Ji;MOVQ	·_consts+40(SB), R13;LEAL	(R13)(R10*8), R15;Hb;MOVL	(R15)(CX*1), R15;MOVL	(R12)(CX*1), R12;Ao3;JGT	n3;AoW;JLT	n4;JMP	n5;n3:;AoW;JLT	n4;MOVL	SI, R10;n4:;SUBL	DI, R9;Md;JHI	n0;JMP	n6;n5:;Ck;JMP	n9;n6:;LEAL	(R13)(R10*8), SI;Fw;MOVL	(SI)(CX*1), SI;CMPL	SI, R8;JGT	n8;LEAL	(R11)(R10*8), SI;Fw;MOVL	(SI)(CX*1), SI;CMPL	SI, R8;JLT	n7;Ck;JMP	n9;n7:;Ad;Eo;n8:;Ak;Cd;Fp;n9:;Dk;Ad;Ale;Abw;Aa;Am;na:;Ag;Af;nb:;Ae;nc:;Ag;Af;nd:;Ae;ne:;Ag;Af;nf:;Ae;ng:;Ag;Af;nh:;Ae;ni:;Ag;Af;nj:;Ae;nk:;Ag;Af;nl:;Ae;nm:;Ag;Af;nn:;Ae;no:;Ag;Af;np:;Ae;nq:;Ag;Af;nr:;Ae;ns:;Ag;Af;nt:;Ae;nu:;Ag;Af;nv:;Ae;nw:;Ag;Af;nx:;Ae;ny:;Ag;Af;nz:;Ae;o0:;Ag;Af;o1:;Ae;o2:;Ag;Af;o3:;Ae;o4:;Ag;Af;o5:;Ae;o6:;Ag;Af;o7:;Ae;o8:;Ag;Af;o9:;Ae;oa:;Ag;Af;ob:;Ae;oc:;Ag;Af;od:;Ae;oe:;Ag;Af;of:;Ae;og:;Ag;Af;oh:;Ae;oi:;Ag;Af;oj:;Ae;ok:;Ag;Af;ol:;Ae;om:;Ag;Af;on:;Ae;oo:;Ag;Af;op:;Ae;oq:;Ag;Af;or:;Ae;os:;Ag;Af;ot:;Ae;ou:;Ag;Af;ov:;Ae;ow:;Nx;ox:;Cz;Ct;JGE	oy;MOVL	R9, 172(SP);AtS;Ac;Ah;Bh;Bf;Bg;Eh;Ln;Jo;MOVL	172(SP), R9;Hp;Cr;oy:;Kl;Iz;Hu;JEQ	p2;Ig;CMPL	R8, $43;JLS	ow;Jf;Is;JCS	p1;Jb;JEQ	p0;Yg;Jc;JCS	oz;Hy;MOVL	$685, R9;JMP	p5;oz:;Ac;Ax;Ak;Fe;JMP	lx;p0:;MOVL	$58, AX;Rx;p1:;MOVL	$58, AX;Rx;p2:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;p3:;Ad;Ck;Wt;Cb;Ab;Am;p4:;AfV;Uw;p5:;Cz;Ct;JGE	p6;MOVL	R9, 128(SP);AtO;Ac;Ah;Bh;Bf;Bg;Eh;Ln;ArZ;Abg;Hp;Cr;p6:;Kl;SHRL	$1, R9;ApF;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	p7;Pf;JLT	p8;JMP	p9;p7:;Pf;JLT	p8;Qv;p8:;SUBL	R9, R11;Hn;JHI	p4;JMP	pa;p9:;Nb;JMP	pc;pa:;AcP;Dj;Po;Oc;JGT	pb;AcQ;Dj;Po;Oc;Aem;Il;JMP	pc;pb:;Hy;pc:;Cs;Acr;Ac;Fe;Ax;JMP	n9;pd:;Ac;Ak;Ep;Fp;pe:;Nx;pf:;Cz;Ct;JGE	pg;MOVL	R9, 168(SP);MOVL	R8, 64(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Kw;MOVL	168(SP), R9;Hp;Cr;pg:;Kl;Iz;Hu;JEQ	pk;Ig;CMPL	R8, $53;JLS	pe;Jf;Is;JCS	pj;Jb;JEQ	pi;Yg;Jc;JCS	ph;AhD;Ir;JMP	pm;ph:;Ac;Ax;Ak;Fe;JMP	lx;pi:;AlD;Rx;pj:;AlD;Rx;pk:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;pl:;AdL;AbB;pm:;Cz;Ct;JGE	pn;MOVL	R8, 120(SP);MOVL	R9, 116(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;MOVL	120(SP), R8;Wk;Hp;Cr;pn:;Iy;Agt;Ag1;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	po;Pf;JLT	pp;JMP	pq;po:;Pf;JLT	pp;Pu;pp:;AjF;Hn;JHI	pl;JMP	pr;pq:;Nb;JMP	pt;pr:;AcP;Dj;Po;Oc;JGT	ps;AcQ;Dj;Po;Oc;Aem;Il;JMP	pt;ps:;Hy;pt:;Cs;Acr;Ac;Fe;Ax;JMP	n9;pu:;Nx;pv:;Cz;Ct;JGE	pw;MOVL	R9, 164(SP);Am8;Ac;Ah;Bh;Bf;Bg;Eh;Ln;AdC;MOVL	164(SP), R9;Hp;Cr;pw:;Kl;Iz;Hu;JEQ	pz;Ig;CMPL	R8, $49;JLS	pu;Jf;Is;JCS	py;Jb;JEQ	px;Hy;MOVL	$685, R9;JMP	q1;px:;MOVL	$56, AX;Rx;py:;MOVL	$56, AX;Rx;pz:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;q0:;AfV;Uw;q1:;Cz;Ct;JGE	q2;MOVL	R9, 112(SP);MOVL	R8, 108(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Yy;MOVL	112(SP), R9;Hp;Cr;q2:;Kl;SHRL	$1, R9;ApF;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	q3;Pf;JLT	q4;JMP	q5;q3:;Pf;JLT	q4;Qv;q4:;SUBL	R9, R11;Hn;JHI	q0;JMP	q6;q5:;Nb;JMP	q8;q6:;AcP;Dj;Po;Oc;JGT	q7;AcQ;Dj;Po;Oc;Aem;Il;JMP	q8;q7:;Hy;q8:;Cs;Acr;q9:;Ac;Ad;Aa;Ale;Cb;Am;qa:;Mw;qb:;Cz;Ct;JGE	qc;AtQ;Ai4;Ac;Ah;Bh;Bf;Bg;Eh;Ln;Aft;Aip;Hp;Cr;qc:;Iy;Iz;Hu;JEQ	qf;Rj;Ack;JLS	qa;Jf;Is;JCS	qe;Jb;JEQ	qd;Yg;Jc;JCS	qg;AhD;Ir;JMP	qi;qd:;MOVL	$55, AX;Rx;qe:;MOVL	$55, AX;Rx;qf:;Ig;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;qg:;Ac;Ad;Aa;Alk;Cb;Am;qh:;AdL;AbB;qi:;Cz;Ct;JGE	qj;MOVL	R8, 104(SP);MOVL	R9, 132(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;MOVL	104(SP), R8;Al5;Hp;Cr;qj:;Iy;Agt;Ag1;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	qk;Pf;JLT	ql;JMP	qm;qk:;Pf;JLT	ql;Pu;ql:;AjF;Hn;JHI	qh;JMP	qn;qm:;Nb;JMP	qp;qn:;AcP;Dj;Po;Oc;JGT	qo;AcQ;Dj;Po;Oc;Aem;Il;JMP	qp;qo:;Hy;qp:;Cs;JNE	q9;Qh;qq:;Ac;Ad;Aa;Ac7;Cb;Am;qr:;Am1;AbB;qs:;Cz;Ct;JGE	qt;MOVL	R10, 184(SP);MOVL	R9, 180(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Dx;Ar7;MOVL	184(SP), R10;Cr;qt:;Aby;SHRL	$1, R10;LEAL	(R10)(R9*1), R12;MOVQ	·_consts+48(SB), R13;AaL;Hb;MOVQ	·_consts+56(SB), AX;AaK;Fr;Aa7;Aba;CMPL	CX, R8;JGT	qu;Ao3;JLT	qv;JMP	qq;qu:;Ao3;JLT	qv;Pu;qv:;SUBL	R10, R11;Hn;JHI	qr;LEAL	(AX)(R12*8), R9;Fk;Al1;CMPL	R9, R8;JGT	pd;LEAL	(R13)(R12*8), R9;Fk;Al1;CMPL	R9, R8;JGE	qq;Qh;qw:;Mw;qx:;Cz;Ct;JGE	qy;MOVL	R8, 200(SP);Ai5;Ac;Ah;Bh;Bf;Bg;Eh;Ln;Amc;Zr;Hp;Cr;qy:;Iy;Iz;Hu;JEQ	r1;Rj;CMPL	R9, $41;JLS	qw;Jf;Is;JCC	qz;Ac;Ad;Ck;Ac5;Cb;Am;qz:;Jb;JNE	r0;Ac;Ad;Ck;Ac5;Cb;Am;r0:;Ac;Ak;Ep;Fp;r1:;Ig;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;r2:;Mw;r3:;Cz;Ct;JGE	r4;MOVL	R8, 204(SP);Ane;Ac;Ah;Bh;Bf;Bg;Eh;Ln;MOVL	204(SP), R8;Dt;Hp;Cr;r4:;Iy;Iz;Hu;JEQ	r7;Rj;CMPL	R9, $33;JLS	r2;Jf;Is;JCC	r5;Ac;Ad;Ck;Afb;Cb;Am;r5:;Jb;JNE	r6;Ac;Ad;Ck;Afb;Cb;Am;r6:;Ac;Ak;Ep;Fp;r7:;Ig;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;r8:;Nx;r9:;Cz;Ct;JGE	ra;MOVL	R9, 208(SP);MOVL	R8, 96(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Atd;MOVL	208(SP), R9;Hp;Cr;ra:;Kl;Iz;Hu;JEQ	rd;Ig;Apa;JLS	r8;Jf;Is;JCC	rb;Ac;Ad;Ck;Ahy;Cb;Am;rb:;Jb;JNE	rc;Ac;Ad;Ck;Ahy;Cb;Am;rc:;Ac;Ak;Ep;Fp;rd:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;re:;Nx;rf:;Cz;Ct;JGE	rg;MOVL	R9, 212(SP);MOVL	R8, 100(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Abf;MOVL	212(SP), R9;Hp;Cr;rg:;Kl;Iz;Hu;JEQ	rj;Ig;CMPL	R8, $43;JLS	re;Jf;Is;JCS	ri;Jb;JEQ	rh;AhD;Ir;Vy;rh:;Ac;Ad;Ck;Aht;Cb;Am;ri:;Ac;Ad;Ck;Aht;Cb;Am;rj:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;rk:;AdL;AbB;rl:;Cz;Ct;JGE	rm;MOVL	R8, 140(SP);AtY;Ac;Ah;Bh;Bf;Bg;Eh;Ln;Afp;Afo;Hp;Cr;rm:;Iy;Agt;Ag1;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	rn;Pf;JLT	ro;JMP	rp;rn:;Pf;JLT	ro;Pu;ro:;AjF;Hn;JHI	rk;JMP	rq;rp:;Nb;JMP	rs;rq:;AcP;Dj;Po;Oc;JGT	rr;AcQ;Dj;Po;Oc;Aem;Il;JMP	rs;rr:;Hy;rs:;Cs;JNE	q9;Qh;rt:;Nx;ru:;Cz;Ct;JGE	rv;MOVL	R9, 216(SP);MOVL	R8, 76(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;AiH;MOVL	216(SP), R9;Hp;Cr;rv:;Kl;Iz;Hu;JEQ	ry;Ig;Rp;JLS	rt;Jf;Is;JCS	rx;Jb;JEQ	rw;AhD;Ir;JMP	s0;rw:;Ok;Rx;rx:;Ok;Rx;ry:;Qj;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;rz:;AdL;AbB;s0:;Cz;Ct;JGE	s1;AtP;MOVL	R9, 144(SP);Ac;Ah;Bh;Bf;Bg;Eh;Ln;Al9;MOVL	144(SP), R9;Hp;Cr;s1:;Iy;Agt;Ag1;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	s2;Pf;JLT	s3;JMP	s4;s2:;Pf;JLT	s3;Pu;s3:;AjF;Hn;JHI	rz;JMP	s5;s4:;Nb;JMP	s7;s5:;AcP;Dj;Po;Oc;JGT	s6;AcQ;Dj;Po;Oc;Aem;Il;JMP	s7;s6:;Hy;s7:;Cs;JNE	q9;Qh;s8:;Mw;s9:;Cz;Ct;JGE	sa;MOVL	R8, 220(SP);And;Ac;Ah;Bh;Bf;Bg;Eh;Ln;MOVL	220(SP), R8;AmM;Hp;Cr;sa:;Iy;Iz;Hu;JEQ	sd;Rj;CMPL	R9, $55;JLS	s8;Jf;Is;JCS	sc;Jb;JEQ	sb;Yg;Jc;JCS	qg;AhD;Ir;JMP	sf;sb:;AlD;Rx;sc:;AlD;Rx;sd:;Ig;Dj;Jk;Ac;Ad;Aa;Ap;Cb;Am;se:;AdL;AbB;sf:;Cz;Ct;JGE	sg;MOVL	R8, 156(SP);AtZ;Ac;Ah;Bh;Bf;Bg;Eh;Ln;MOVL	156(SP), R8;Ar4;Hp;Cr;sg:;Iy;Agt;Ag1;Aec;AaL;Hb;Aed;AaK;Fr;Aa7;Aba;Aar;JGT	sh;Pf;JLT	si;JMP	sj;sh:;Pf;JLT	si;Pu;si:;AjF;Hn;JHI	se;JMP	sk;sj:;Nb;JMP	sm;sk:;AcP;Dj;Po;Oc;JGT	sl;AcQ;Dj;Po;Oc;Aem;Il;JMP	sm;sl:;Hy;sm:;Cs;JNE	q9;Qh;sn:;Ff;Fx;Ag;Af;so:;Ae;Rf

TEXT ·Fn64(SB), $88-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;MOVL	BX, 56(SP);Atr;Lz;Ap;Mm;Eb;Aq;Lf;Ar;Ab;Do;Bu;Cl;Ws;Gn;a2:;AiP;MOVL	DX, 68(SP);Fa;If;Xz;MOVQ	DI, 72(SP);Du;Ah;Bh;Bf;Bg;Gn;Ws;Cl;MOVQ	72(SP), DI;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	ev;Gk;Gs;Aul;Ajl;AbV;Iu;JNE	eu;MOVL	DI, 64(SP);Nq;Eb;Aq;Aj;Ar;Gn;Aej;Ab;Cw;CMPQ	CX, $128;JHI	ef;Co;MOVQ	SI, 72(SP);LEAQ ·Fn64_jt310(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD720D234;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x28DF2DCB;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E2C7902;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1D386FD;JMP db;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD71AAB07;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x28E554F8;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD73DB6E7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x28C24918;JMP a6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC7A48981;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x385B767E;JMP a9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC7A16260;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x385E9D9F;JMP aa;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCCA3A4DA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x335C5B25;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBE9E436D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4161BC92;JMP ae;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEA759A8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4158A657;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC276FCB9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3D890346;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC2570030;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3DA8FFCF;JMP ak;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB41AFFE4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4BE5001B;JMP am;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB42F6FC9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4BD09036;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB94B6E22;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46B491DD;JMP ap;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x08F8A076;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF7075F89;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03C83238;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFC37CDC7;JMP au;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03B9A73B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFC4658C4;JMP av;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03DCAC4F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFC2353B0;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x121E13C5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEDE1EC3A;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1214FD8A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEDEB0275;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1218097B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEDE7F684;JMP az;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0CDC1565;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF323EA9A;JMP b0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0CE852C1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF317AD3E;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0CE5326C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF31ACD93;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF4542D0C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0BABD2F3;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF44BF71D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0BB408E2;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E1DFF03;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1E200FC;JMP dg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF096339A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0F69CC65;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE80C5E2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x017F3A1D;JMP b6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE83D1D3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x017C2E2C;JMP b7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFE925604;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x016DA9FB;JMP b8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF9932D13;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x066CD2EC;JMP ba;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF9902122;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x066FDEDD;JMP bb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF981B821;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x067E47DE;JMP bc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE10B6D82;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1EF4927D;JMP bd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE1025747;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1EFDA8B8;JMP be;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE0F9DD60;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1F06229F;JMP bf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDBCF72A0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x24308D5F;JMP bg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDBC102D3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x243EFD2C;JMP bh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDBB5BA27;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x244A45D8;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA2B2A89C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5D4D5763;JMP bj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA2A44667;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5D5BB998;JMP bk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA2AC8322;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5D537CDD;JMP bl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7F3E8AC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x580C1753;JMP bm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7E869A0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5817965F;JMP bn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7DF5A31;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5820A5CE;JMP bo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xACD916DF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5326E920;JMP bq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB22090CD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4DDF6F32;JMP bs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB2237090;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4DDC8F6F;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5E11D971;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA1EE268E;JMP dj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB2342732;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4DCBD8CD;JMP bv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F156D6A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x70EA9295;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F20B616;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x70DF49E9;JMP bx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F2925CB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x70D6DA34;JMP by;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x944E3DC5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6BB1C23A;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x945CAA2C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6BA355D3;JMP c0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FD07561;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB02F8A9E;JMP dk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FD384B8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB02C7B47;JMP dl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FD68311;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0297CEE;JMP dm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x946B242B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B94DBD4;JMP c1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x99929AC4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x666D653B;JMP c2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x998F84A1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x66707B5E;JMP c3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x99AF812A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x66507ED5;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D68576A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6297A895;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D76CA9D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62893562;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D53AA59;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62AC55A6;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCAAB69E7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35549618;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FD99934;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB02666CB;JMP dn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCA9CCDEC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x35633213;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FC4F9BB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB03B0644;JMP do;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FCB1F35;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB034E0CA;JMP dp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCAA5446D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x355ABB92;JMP ca;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE7AFA47;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x318505B8;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE6F966B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x31906994;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE6726B6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3198D949;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FCD5BD8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB032A427;JMP dq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x95884D71;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A77B28E;JMP ce;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x958B3ACC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A74C533;JMP cf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FE7FECF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0180130;JMP dr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FEA380C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB015C7F3;JMP ds;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9582ED13;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6A7D12EC;JMP cg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91B584F2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E4A7B0D;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5514A632;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAEB59CD;JMP dt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x551262C3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAED9D3C;JMP du;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91B34183;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E4CBE7C;JMP ci;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91BBB138;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E444EC7;JMP cj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91D02EB5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6E2FD14A;JMP ck;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CC803ED;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7337FC12;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CBCA011;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x73435FEE;JMP cm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CB42990;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x734BD66F;JMP cn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x550F78CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAF08731;JMP dv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x550C6B2A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAF394D5;JMP dw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x550C5BDF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAF3A420;JMP dx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5509586D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAF6A792;JMP dy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x878F25FA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7870DA05;JMP co;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8780B2C7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x787F4D38;JMP cp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55062DE6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAF9D219;JMP dz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8786B7F8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x78794807;JMP cq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5503F2F6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAFC0D09;JMP e0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x824ABB63;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DB5449C;JMP cr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x824DD852;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DB227AD;JMP cs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x822DE295;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DD21D6A;JMP ct;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55040241;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAFBFDBE;JMP e1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D037109;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82FC8EF6;JMP cu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7CF5123A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x830AEDC5;JMP cv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D18174E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82E7E8B1;JMP cw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x792AA50C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86D55AF3;JMP cx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79391173;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86C6EE8C;JMP cy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7933E928;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x86CC16D7;JMP cz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x73E96BC8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8C169437;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5500E39F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAFF1C60;JMP e2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x73F4EAD4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8C0B152B;JMP d1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x73FE0475;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8C01FB8A;JMP d2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x552C644D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAD39BB2;JMP e3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x552C519C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAD3AE63;JMP e4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55294AC4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAD6B53B;JMP e5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x45A3DC8B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA5C2374;JMP e6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDDDA889;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42225776;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x45A6F7C7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA590838;JMP e7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDE0CC44;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x421F33BB;JMP d4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDD8635B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42279CA4;JMP d5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x45A6EA2F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA5915D0;JMP e8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x459E7F93;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA61806C;JMP e9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBDC3E791;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x423C186E;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB89342F3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x476CBD0C;JMP d7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB89F804F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x47607FB0;JMP d8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x45A19ACF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA5E6530;JMP ea;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB884E0BE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x477B1F41;JMP d9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x459B6B23;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA6494DC;JMP ec;a4:;AqE;MOVL	$6360496, R8;AfL;JMP	ep;a5:;Bz;Kb;Cy;Ad;Aa;Ahq;Ci;Ch;a6:;Bz;Kr;JEQ	a8;Oa;JNE	a7;Ad;Aa;Ae3;Ci;Ch;a7:;Aas;Cy;Ad;Aa;Aq9;Ci;Ch;a8:;Ad;Aa;Aq8;Ci;Ch;a9:;Bz;Eu;Cy;Ad;Aa;Yn;Ci;Ch;aa:;Bz;Nz;Cy;Ad;Aa;Ae4;Ci;Ch;ab:;Bz;Kr;JEQ	ad;Rn;AaH;Ad;Aa;Ol;Ci;Ch;ac:;Oa;Cy;Ad;Aa;Ae5;Ci;Ch;ad:;Ad;Aa;Ahr;Ci;Ch;ae:;Bz;Oa;Cy;Ad;Aa;Ahs;Ci;Ch;af:;Bz;Gv;ADDL	$-102, DI;CMPL	DI, $7;JGT	ah;ADDL	$-102, R8;JNE	ag;Ad;Aa;Ae6;Ci;Ch;ag:;CMPL	DI, $7;AaI;Ad;Aa;Ae7;Ci;Ch;ah:;CMPL	DI, $8;JNE	ai;Ad;Aa;AaY;Ci;Ch;ai:;CMPL	DI, $9;AaI;Ad;Aa;Ae8;Ci;Ch;aj:;Bz;Kr;Cy;Ad;Aa;Ae9;Ci;Ch;ak:;Bz;ADDL	$-101, DI;JNE	al;Ad;Aa;Ud;Ci;Ch;al:;Xr;JNE	dd;Ad;Aa;Afa;Ci;Ch;am:;Bz;Kr;Cy;Ad;Aa;Ahv;Ci;Ch;an:;Bz;Aam;AcK;Ad;Aa;Ahw;Ci;Ch;ao:;Xr;JNE	de;Ad;Aa;Ahx;Ci;Ch;ap:;Bz;Gv;ADDL	$-116, DI;JNE	aq;Ad;Aa;Yo;Ci;Ch;aq:;LEAL	-117(R8), R9;Md;JLS	df;Vs;JNE	ar;Ad;Aa;Yp;Ci;Ch;ar:;Lt;Cy;Ad;Aa;AaZ;Ci;Ch;as:;Bz;Kb;JEQ	at;Aj8;Cy;Ad;Aa;AcX;Ci;Ch;at:;Ad;Aa;AcW;Ci;Ch;au:;Bz;Kr;Cy;Ad;Aa;Yq;Ci;Ch;av:;Bz;Eu;Cy;Ad;Aa;Aa0;Ci;Ch;aw:;Bz;Tf;Cy;Ad;Aa;Aa1;Ci;Ch;ax:;Bz;Kr;Cy;Ad;Aa;Aa2;Ci;Ch;ay:;Bz;Ls;Cy;Ad;Aa;Aa3;Ci;Ch;az:;Bz;AeE;Cy;Ad;Aa;Aa4;Ci;Ch;b0:;Bz;Tf;Cy;Ad;Aa;AcY;Ci;Ch;b1:;Bz;Nz;Cy;Ad;Aa;AcZ;Ci;Ch;b2:;Bz;Kb;Cy;Ad;Aa;Ac0;Ci;Ch;b3:;Bz;Ls;Cy;Ad;Aa;Ac1;Ci;Ch;b4:;Sv;AeW;MOVW	$50, (SI)(R8*1);AeV;Fs;Cj;Kg;Ea;Dz;Ez;JLS	en;Dy;Cg;Aab;Ad2;Ao;Lv;JNE	em;Al;No;Aq;Aj;Ar;Ab;Et;Nk;CMPL	SI, $116;Vz;Co;Aa;Ac2;Bw;Ch;b5:;Bz;AeF;Cy;Ad;Aa;Ac3;Ci;Ch;b6:;Bz;Ht;Cy;Ad;Aa;Ahz;Ci;Ch;b7:;Bz;Ht;Cy;Ad;Aa;AhA;Ci;Ch;b8:;Bz;Aj7;JEQ	b9;AeF;Cy;Ad;Aa;AlC;Ci;Ch;b9:;Ad;Aa;AlB;Ci;Ch;ba:;Bz;AoI;Cy;Ad;Aa;AlE;Ci;Ch;bb:;Bz;Nz;Cy;Ad;Aa;AlF;Ci;Ch;bc:;Bz;Ro;Cy;Ad;Aa;Ac4;Ci;Ch;bd:;Bz;Ls;Cy;Ad;Aa;Ac6;Ci;Ch;be:;Bz;Ht;Cy;Ad;Aa;AhB;Ci;Ch;bf:;Bz;Nz;Cy;Ad;Aa;AlG;Ci;Ch;bg:;Bz;Kb;Cy;Ad;Aa;AlH;Ci;Ch;bh:;Bz;Ka;Cy;Ad;Aa;Wf;Ci;Ch;bi:;Bz;Rn;Cy;Ad;Aa;AlI;Ci;Ch;bj:;Bz;AeF;Cy;Ad;Aa;AhC;Ci;Ch;bk:;Bz;Kb;Cy;Ad;Aa;AlJ;Ci;Ch;bl:;Bz;Kr;Cy;Ad;Aa;AlK;Ci;Ch;bm:;Bz;Eu;Cy;Ad;Aa;AhE;Ci;Ch;bn:;Bz;Ls;Cy;Ad;Aa;AhF;Ci;Ch;bo:;Bz;AjG;JNE	bp;Ad;Aa;Ac8;Ci;Ch;bp:;Hz;JNE	dh;Ad;Aa;AhG;Ci;Ch;bq:;Bz;Aam;JNE	br;Ad;Aa;Aa5;Ci;Ch;br:;Xr;JNE	di;Ad;Aa;Ac9;Ci;Ch;bs:;Bz;Eu;Cy;Ad;Aa;AlL;Ci;Ch;bt:;Bz;Nz;JEQ	bu;Tf;Cy;Ad;Aa;Arx;Ci;Ch;bu:;Ad;Aa;AlM;Ci;Ch;bv:;Bz;Ro;Cy;Ad;Aa;Ary;Ci;Ch;bw:;Bz;Oa;Cy;Ad;Aa;Arz;Ci;Ch;bx:;Bz;Oa;Cy;Ad;Aa;ArA;Ci;Ch;by:;Bz;Eu;Cy;Ad;Aa;ArB;Ci;Ch;bz:;Bz;Kr;Cy;Ad;Aa;AhI;Ci;Ch;c0:;Bz;Eu;Cy;Ad;Aa;Ada;Ci;Ch;c1:;Bz;Aj7;Cy;Ad;Aa;AhJ;Ci;Ch;c2:;Bz;Acc;Cy;Ad;Aa;Afd;Ci;Ch;c3:;Bz;Rn;Cy;Ad;Aa;Afe;Ci;Ch;c4:;Bz;Eu;Cy;Ad;Aa;Aa6;Ci;Ch;c5:;Bz;Rn;Cy;Ad;Aa;AhK;Ci;Ch;c6:;Bz;Ht;Cy;Ad;Aa;Aff;Ci;Ch;c7:;Bz;Eu;Cy;Ad;Aa;AhL;Ci;Ch;c8:;Bz;Eu;Cy;Ad;Aa;AhM;Ci;Ch;c9:;Bz;Aj7;Cy;Ad;Aa;AhN;Ci;Ch;ca:;Bz;Ht;Cy;Ad;Aa;Afg;Ci;Ch;cb:;Bz;Ka;Cy;Ad;Aa;Afh;Ci;Ch;cc:;Bz;Rn;Cy;Ad;Aa;AlN;Ci;Ch;cd:;Bz;Kb;Cy;Ad;Aa;AhO;Ci;Ch;ce:;Bz;Ht;Cy;Ad;Aa;AlO;Ci;Ch;cf:;Bz;Eu;Cy;Ad;Aa;AlP;Ci;Ch;cg:;Bz;Kb;Cy;Ad;Aa;Yr;Ci;Ch;ch:;Bz;Kb;Cy;Ad;Aa;AqH;Ci;Ch;ci:;Bz;Kr;Cy;Ad;Aa;Ak4;Ci;Ch;cj:;Bz;Eu;Cy;Ad;Aa;Ak5;Ci;Ch;ck:;Bz;Kb;Cy;Ad;Aa;Ahh;Ci;Ch;cl:;Bz;Ro;Cy;Ad;Aa;Ahi;Ci;Ch;cm:;Bz;Ro;Cy;Ad;Aa;Ak6;Ci;Ch;cn:;Bz;Ro;Cy;Ad;Aa;Ak7;Ci;Ch;co:;Bz;Ls;Cy;Ad;Aa;AqI;Ci;Ch;cp:;Bz;Nz;Cy;MOVL	$108, CX;Qf;cq:;Bz;Aas;Cy;Ad;Aa;AqJ;Ci;Ch;cr:;Bz;Ht;Cy;Ad;Aa;AqL;Ci;Ch;cs:;Bz;AeE;Cy;Ad;Aa;MOVL	$111, BX;Ci;Ch;ct:;Bz;Acc;Cy;Ad;Aa;AqM;Ci;Ch;cu:;Bz;Ls;Cy;Ad;Aa;AqN;Ci;Ch;cv:;Bz;Ht;Cy;Ad;Aa;AqO;Ci;Ch;cw:;Bz;Ht;Cy;Ad;Aa;MOVL	$115, BX;Ci;Ch;cx:;Bz;Aas;Cy;Ad;Aa;Ahj;Ci;Ch;cy:;Bz;Rn;Cy;MOVL	$117, CX;Qf;cz:;Bz;Ht;Cy;Ad;Aa;Fh;Ci;Ch;d0:;Bz;Kb;Cy;Ad;Aa;Ahk;Ci;Ch;d1:;Bz;Kr;Cy;Ad;Aa;Ak9;Ci;Ch;d2:;Bz;Eu;Cy;Ad;Aa;Ala;Ci;Ch;d3:;Bz;Eu;Cy;Ad;Aa;Ahl;Ci;Ch;d4:;Bz;Oa;Cy;Ad;Aa;Ahm;Ci;Ch;d5:;Bz;Ro;Cy;Ad;Aa;AqS;Ci;Ch;d6:;Bz;Rn;Cy;Ad;Aa;AqT;Ci;Ch;d7:;Bz;Eu;Cy;Ad;Aa;AqU;Ci;Ch;d8:;Bz;Acc;Cy;Ad;Aa;AqV;Ci;Ch;d9:;Bz;Aas;Cy;Ad;Aa;Alb;Ci;da:;Az;AcS;Gu;Cj;AkY;Hl;Hk;Ii;JLS	ek;Hj;Cg;AdT;Aai;AbU;Rr;AaC;JMP	ej;db:;Wg;Gg;dc:;Ws;Ad;Rw;dd:;Ws;Ad;Rw;de:;Ws;Ad;Rw;df:;Ws;Ad;Rw;dg:;MOVL	$52, CX;Gg;dh:;Ws;Ad;Rw;di:;Ws;Ad;Rw;dj:;MOVL	$54, CX;Gg;dk:;Arg;Gg;dl:;MOVL	$60, CX;Gg;dm:;MOVL	$90, CX;Gg;dn:;Alg;Gg;do:;Aru;Gg;dp:;Arh;Gg;dq:;MOVL	$53, CX;Gg;dr:;Aq4;Gg;ds:;MOVL	$48, CX;Gg;dt:;MOVL	$93, CX;Gg;du:;MOVL	$61, CX;Gg;dv:;MOVL	$91, CX;Gg;dw:;Arc;Gg;dx:;MOVL	$46, CX;Gg;dy:;MOVL	$11, CX;Gg;dz:;MOVL	$51, CX;Gg;e0:;ArC;Gg;e1:;Ars;Gg;e2:;MOVL	$6, CX;Gg;e3:;MOVL	$49, CX;Gg;e4:;MOVL	$59, CX;Gg;e5:;Are;Gg;e6:;Art;Gg;e7:;MOVL	$58, CX;Gg;e8:;MOVL	$5, CX;Gg;e9:;MOVL	$47, CX;Gg;ea:;MOVL	$25, CX;Gg;eb:;Ws;Ad;Rw;ec:;MOVL	$45, CX;ed:;Sv;AeW;MOVW	CX, (SI)(R8*1);AeV;Fs;Cj;Kg;Ea;Dz;Ez;JLS	ei;Dy;Cg;Aab;Ad2;Ao;Lv;JNE	eh;Al;No;Aq;Aj;Ar;Ds;Qy;Dg;Ai;ee:;Ck;Rw;ef:;Aa;Ad;eg:;Ie;Ab7;AmW;AbG;Jv;eh:;Gd;Ag;Af;ei:;Ae;ej:;Fd;Fx;Ag;Af;ek:;Ae;el:;Aa;Ci;Zu;Ad;Ap;Ch;em:;Gd;Ag;Af;en:;Ae;eo:;Mw;ep:;Cz;Ct;JGE	eq;Am8;MOVL	DI, 52(SP);Ah;Bh;Bf;Bg;MOVQ	72(SP), SI;Dp;AdC;AfL;Cr;Ab;eq:;Ux;Ax0;AgX;JEQ	et;ADDL	$2, DI;CMPL	DI, $27;JLS	eo;LEAL	-9(R9), DI;CMPL	DI, $5;JCC	er;Ad;Ck;Nw;Ci;Ch;er:;CMPL	R9, $32;JNE	es;Ad;Ck;Nw;Ci;Ch;es:;Ws;Ad;Rw;et:;LEAL	2(R8), DI;Jq;MOVWLZX	(DI)(SI*1), CX;Qf;eu:;Ff;Fx;Ag;Af;ev:;Ae;Rf

TEXT ·Fn66(SB), $96-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;MOVL	BX, 68(SP);MOVL	DI, 56(SP);Lz;Ap;Mm;Eb;Aq;Lf;Ar;Ab;Do;Bu;Cl;AdB;As4;a2:;MOVL	CX, 68(SP);MOVL	DX, 56(SP);Fa;If;Xz;MOVQ	DI, 72(SP);Du;Ah;Bh;Bf;Bg;As4;AdB;Cl;MOVQ	72(SP), DI;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	jd;Gk;Gs;Ans;Aai;AbV;Iu;JNE	jc;MOVL	DI, 64(SP);Nq;Eb;Aq;Aj;Ar;As4;Aej;Eh;AdV;CMPQ	CX, $76;JHI	ga;Mt;LEAQ ·Fn66_jt302(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1D5FFA58;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE2A005A7;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1D74981E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE28B67E1;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFF9F5CD4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0060A32B;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0F133938;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF0ECC6C7;JMP ag;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0A1F7789;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF5E08876;JMP ai;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF189482B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0E76B7D4;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0E7C7F4E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF18380B1;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x125A71E3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEDA58E1C;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x124C1314;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEDB3ECEB;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x17480080;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE8B7FF7F;JMP az;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1761FCF1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE89E030E;JMP b0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1C958B84;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE36A747B;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1CA70742;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE358F8BD;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFB04563F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x04FBA9C0;JMP b4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFEC03BD6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x013FC429;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x042187BA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFBDE7845;JMP ba;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0932003B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF6CDFFC4;JMP bd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3A56479E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC5A9B861;JMP bg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x984D93C8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67B26C37;JMP ei;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9850B26A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67AF4D95;JMP ej;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE228C85B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1DD737A4;JMP bp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xECCB3E38;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1334C1C7;JMP bs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x983F25AE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67C0DA51;JMP em;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9842386B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67BDC794;JMP en;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCEF60654;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3109F9AB;JMP bu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D97FE77;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62680188;JMP ep;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D94D3F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x626B2C0F;JMP eq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D91C499;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x626E3B66;JMP er;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDE78601D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x21879FE2;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC0DFFBDD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3F200422;JMP c0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D8354CC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x627CAB33;JMP ew;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF496A39F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0B695C60;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF99B100B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0664EFF4;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEF527481;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x10AD8B7E;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x07CEE2E7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8311D18;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFEC33C75;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x013CC38A;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCDBE25B3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3241DA4C;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4595A883;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBA6A577C;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3B6C3002;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC493CFFD;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x591B705E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA6E48FA1;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4AD6EF5F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB52910A0;JMP cp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x19C456B4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE63BA94B;JMP ct;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52A56C9C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD5A9363;JMP cv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5BC7C662;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA438399D;JMP cw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65FFD778;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A002887;JMP cx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B2D39C5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x94D2C63A;JMP cy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x745B1297;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BA4ED68;JMP cz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2A7E7A74;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD581858B;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F63300F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x709CCFF0;JMP d1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x986EDD4D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x679122B2;JMP d2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x931E3F8C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6CE1C073;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9DBE865E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x624179A1;JMP d4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xABC911C9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5436EE36;JMP d5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB6465387;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x49B9AC78;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x38CB1512;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC734EAED;JMP d7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3E04119B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC1FBEE64;JMP d8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x337AADB1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCC85524E;JMP d9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x256FEBE6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDA901419;JMP da;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1B0A6690;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE4F5996F;JMP db;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x11E74E7A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEE18B185;JMP dc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x15AE8023;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEA517FDC;JMP dd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x84D06414;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7B2F9BEB;JMP de;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7FA2E697;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x805D1968;JMP df;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x76808CD1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x897F732E;JMP dg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6C4896EB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x93B76914;JMP dh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x671B196E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x98E4E691;JMP di;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5DED409C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA212BF63;JMP dj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x96FC07F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6903F80F;JMP dk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA007B52E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5FF84AD1;JMP dl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82303EF4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DCFC10B;JMP dm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2FAC51B3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD053AE4C;JMP g0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8CB5A756;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x734A58A9;JMP dq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6EECB39A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x91134C65;JMP dt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2FB27DF9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD04D8206;JMP g3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x74171275;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8BE8ED8A;JMP dv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC96669B7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36999648;JMP dz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCEA54975;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x315AB68A;JMP e1;a4:;Cc;JNE	bh;MOVQ	DI, 80(SP);MOVL	$6367328, R8;Sc;MOVL	64(SP), R10;JMP	j7;a5:;Kw;Cs;JEQ	e8;AkF;Aks;JLS	aa;Yh;AgU;JLS	a6;Gc;Ab0;JNE	a7;a6:;Ac;Ax;Ak;Ck;Qm;Fz;Cu;a7:;Ih;JNE	a8;Wv;JMP	aa;a8:;Ks;JNE	a9;Ac;Ax;Ak;Aa;Aa5;Fz;Cu;a9:;Api;JEQ	ak;Wv;aa:;ADDL	$-63, R8;CMPL	R8, $-3;JCC	ee;Ac;AdB;Ad;Fg;ab:;Kw;Cs;JEQ	e9;AkF;Aks;JHI	ac;Ac;De;Gn;AcD;ac:;Yh;AgU;JLS	ad;Ab0;JNE	ae;ad:;Ac;Ax;Ak;Aa;Ac9;Fz;Cu;ae:;Ks;JNE	af;Ac;Ax;Ak;Aa;Aa5;Fz;Cu;af:;Ac;De;Gn;AcD;ag:;Kw;Apa;JEQ	ah;Ny;ADDL	$-65, R8;Tm;JCC	ee;Ac;Ax;Ak;Aa;AhE;Fz;Cu;ah:;Ac;Ax;Ak;Aa;AqQ;Fz;Cu;ai:;Kw;Cs;JEQ	ea;AkF;Aks;JHI	aj;Ac;De;Gn;JMP	du;aj:;Yh;AgU;JLS	am;Ach;JEQ	am;Rp;JNE	al;ak:;Ac;Ax;Ak;Aa;AhF;Fz;Cu;al:;Ac;De;Gn;JMP	du;am:;Ac;Ax;Ak;Aa;Ac8;Fz;Cu;an:;Kw;CMPL	R8, $38;JLE	ar;Gc;ADDL	$-61, R8;AcK;Ac;Ax;Ak;Aa;Ae7;Fz;Cu;ao:;Ih;Qi;Ac;Ax;Ak;Aa;Ahr;Fz;Cu;ap:;Ack;JEQ	aq;Api;JNE	av;JMP	ee;aq:;Ac;Ax;Ak;Aa;Ac5;Fz;Cu;ar:;Cs;JEQ	ec;AkF;Aks;JHI	as;Gc;JMP	av;as:;Yh;AgU;JLS	at;Gc;Ab0;JNE	au;at:;Ac;Ax;Ak;Ck;Afb;Fz;Cu;au:;Ks;JEQ	eb;av:;LEAL	-63(R9), R8;CMPL	R8, $-3;JCC	ee;Ac;AdB;Ad;JMP	bz;aw:;Kw;Acj;Vz;Ac;Ax;Ak;Aa;Ahs;Fz;Cu;ax:;Kw;Ny;CMPL	R8, $67;Vz;Ac;Ax;Ak;Aa;AqK;Fz;Cu;ay:;Kw;Ny;CMPL	R8, $69;Vz;Ac;Ax;Ak;Aa;Ae5;Fz;Cu;az:;Kw;Ny;CMPL	R8, $79;Vz;Ac;Ax;Ak;Aa;Ac7;Fz;Cu;b0:;Kw;Ny;Apd;Vz;Ac;Ax;Ak;Aa;Afc;Fz;Cu;b1:;Kw;Ny;CMPL	R8, $84;Vz;Ac;Ax;Ak;Aa;Ahn;Fz;Cu;b2:;Kw;Gc;Ny;CMPL	R8, $88;JEQ	b3;AaN;Ev;JCC	ee;Ac;Ax;Ak;Aa;Ahx;Fz;Cu;b3:;Ac;Ax;Ak;Aa;Ahq;Fz;Cu;b4:;Kw;Ny;CMPL	R8, $89;Vz;Ac;Ax;Ak;Aa;Ahg;Fz;Cu;b5:;Kw;Yh;Akr;JCC	b6;Ac;Ax;Ak;Aa;Ym;Fz;Cu;b6:;CMPL	R8, $37;JLE	b8;Gc;Aoh;JEQ	ed;Ih;JNE	b7;Ac;De;Gn;Tv;b7:;Ks;JEQ	ed;Aph;JEQ	ee;Ac;De;Gn;Tv;b8:;Ach;JNE	b9;Ac;Ax;Ak;Aa;Ym;Fz;Cu;b9:;Cs;JEQ	ee;Ac;De;Gn;Tv;ba:;Kw;Yh;Akr;JCC	bb;Ac;Ax;Ak;Aa;Yn;Fz;Cu;bb:;Ach;JNE	bc;Ac;Ax;Ak;Aa;Yn;Fz;Cu;bc:;Cs;JEQ	ee;Acj;JEQ	ee;Ac;De;Gn;JMP	bt;bd:;Kw;Iv;It;JCC	be;Ac;Ax;Ak;Aa;AcX;Fz;Cu;be:;Kf;Kc;JCC	bf;Ac;Ax;Ak;Aa;AcX;Fz;Cu;bf:;Jl;Gm;JCC	ef;Ac;Ax;Ak;Aa;AcX;Fz;Cu;bg:;Cc;JEQ	bi;bh:;Ac;Ax;Ak;Aa;Aq9;Fz;Cu;bi:;Kw;AgS;JLE	bm;Gc;Aoh;JNE	bj;Ac;Ax;Ak;Aa;Ol;Fz;Cu;bj:;Ih;JNE	bk;Ac;De;Gn;Tv;bk:;Ks;JEQ	eg;CMPL	R9, $32;JEQ	bn;Aph;JEQ	bl;Ac;De;Gn;Tv;bl:;Ac;Ax;Ak;Aa;Aht;Fz;Cu;bm:;Cs;JEQ	eh;ADDL	$-9, R8;Akn;JHI	bo;bn:;Ac;Ax;Ak;Ck;Aq8;Fz;Cu;bo:;Ac;De;Gn;Tv;bp:;Az;Bk;AuU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	j5;Bp;Au;Bo;Bl;Ao;Bc;JNE	j4;Al;Ac;Ap;Aq;Aj;Ar;Uo;AkJ;Ab;Do;Fm;Aku;JCC	bq;Ax;Lb;Aa;Yn;Bw;Cu;bq:;AoH;JNE	br;Ax;Lb;Aa;Yn;Bw;Cu;br:;Dh;Xy;CMPL	CX, $62;Xy;Cd;JMP	bt;bs:;Az;Bk;AuU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	j3;Bp;Au;Bo;Bl;Ao;Bc;JNE	j2;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;Er;JEQ	el;Apl;JEQ	ek;Do;Nu;Cd;bt:;Lb;Aa;Ae4;AdK;Ax;Zz;Cu;bu:;Az;Bk;MOVW	$5, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	j1;Bp;Au;Bo;Bl;Ao;Bc;JNE	j0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Akb;JEQ	bv;Aat;JNE	eo;Aa;Ae6;Bw;Cu;bv:;Aa;Ae3;Bw;Cu;bw:;Az;Bk;MOVW	$9, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	iz;Bp;Au;Bo;Bl;Ao;Bc;JNE	iy;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;CMPL	SI, $48;JCC	bx;Fw;MOVQ	$141308719021569, DI;BTQ	SI, DI;JCC	by;Bj;bx:;ADDL	$-63, SI;CMPL	SI, $-3;JCC	et;by:;Do;Ck;bz:;Hr;AaY;Ax;Jr;Aa;Cu;c0:;Az;Bk;Ajt;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ix;Bp;Au;Bo;Bl;Ao;Bc;JNE	iw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;CMPL	SI, $40;JCC	c1;Fw;MOVQ	$571230666241, DI;BTQ	SI, DI;JCC	c2;JMP	eu;c1:;ADDL	$-63, SI;CMPL	SI, $-3;JCC	ev;c2:;Do;Ck;c3:;Hr;Ae8;Ax;Jr;Aa;Cu;c4:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	iv;Bp;Au;Bo;Bl;Ao;Bc;JNE	iu;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;CMPL	SI, $59;JNE	ex;Co;Rv;c5:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	it;Bp;Au;Bo;Bl;Ao;Bc;JNE	is;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ri;Gx;JCS	cu;JMP	ey;c6:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ir;Bp;Au;Bo;Bl;Ao;Bc;JNE	iq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ri;Gx;JCC	ez;Aa;Afa;Bw;Cu;c7:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ip;Bp;Au;Bo;Bl;Ao;Bc;JNE	io;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ri;Gx;JCC	f0;Aa;Ahv;Bw;Cu;c8:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	in;Bp;Au;Bo;Bl;Ao;Bc;JNE	im;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ri;Gx;JCC	f1;Aa;Ahw;Bw;Cu;c9:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	il;Bp;Au;Bo;Bl;Ao;Bc;JNE	ik;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;AcL;Eb;Hr;Kp;Rv;ca:;AaM;Ev;JCC	cb;Aa;Ud;Bw;Cu;cb:;AeU;Gm;JCC	cc;Aa;Ud;Bw;Cu;cc:;Aam;Xt;JCC	f2;Aa;Ud;Bw;Cu;cd:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ij;Bp;Au;Bo;Bl;Ao;Bc;JNE	ii;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;JNE	ce;Eb;Hr;Kp;Rv;ce:;AaM;Ev;JCC	cf;Aa;AaZ;Bw;Cu;cf:;AeU;Gm;JCC	cg;Aa;AaZ;Bw;Cu;cg:;Aam;Xt;JCC	f3;Aa;AaZ;Bw;Cu;ch:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ih;Bp;Au;Bo;Bl;Ao;Bc;JNE	ig;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;JNE	ci;Eb;Hr;Kp;Rv;ci:;AaM;Ev;JCC	cj;Aa;Yo;Bw;Cu;cj:;AeU;Gm;JCC	ck;Aa;Yo;Bw;Cu;ck:;Aam;Xt;JCC	f4;Aa;Yo;Bw;Cu;cl:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	if;Bp;Au;Bo;Bl;Ao;Bc;JNE	ie;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;JNE	cm;Eb;Hr;Kp;Rv;cm:;AaM;Ev;JCC	cn;Aa;Yp;Bw;Cu;cn:;AeU;Gm;JCC	co;Aa;Yp;Bw;Cu;co:;Aam;Xt;JCC	f5;Aa;Yp;Bw;Cu;cp:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	id;Bp;Au;Bo;Bl;Ao;Bc;JNE	ic;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;AcM;Eb;Hr;Kp;Rv;cq:;AaM;Ev;JCC	cr;Aa;AcW;Bw;Cu;cr:;AeU;Gm;JCC	cs;Aa;AcW;Bw;Cu;cs:;Aam;Xt;JCC	f6;Aa;AcW;Bw;Cu;ct:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ib;Bp;Au;Bo;Bl;Ao;Bc;JNE	ia;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	f7;cu:;Aa;Ud;Bw;Cu;cv:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i9;Bp;Au;Bo;Bl;Ao;Bc;JNE	i8;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	f8;Aa;Yq;Bw;Cu;cw:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i7;Bp;Au;Bo;Bl;Ao;Bc;JNE	i6;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	f9;Aa;Aa0;Bw;Cu;cx:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i5;Bp;Au;Bo;Bl;Ao;Bc;JNE	i4;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fa;Aa;Aa1;Bw;Cu;cy:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i3;Bp;Au;Bo;Bl;Ao;Bc;JNE	i2;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fb;Aa;Aa2;Bw;Cu;cz:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	i1;Bp;Au;Bo;Bl;Ao;Bc;JNE	i0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fc;Aa;Aa3;Bw;Cu;d0:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hz;Bp;Au;Bo;Bl;Ao;Bc;JNE	hy;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;AaA;Aa;Aa4;Bw;Cu;d1:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hx;Bp;Au;Bo;Bl;Ao;Bc;JNE	hw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fe;Aa;AcY;Bw;Cu;d2:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hv;Bp;Au;Bo;Bl;Ao;Bc;JNE	hu;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	ff;Aa;AcZ;Bw;Cu;d3:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	ht;Bp;Au;Bo;Bl;Ao;Bc;JNE	hs;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fg;Aa;Ac0;Bw;Cu;d4:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hr;Bp;Au;Bo;Bl;Ao;Bc;JNE	hq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fh;Aa;Ac1;Bw;Cu;d5:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hp;Bp;Au;Bo;Bl;Ao;Bc;JNE	ho;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fi;Aa;Ac2;Bw;Cu;d6:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hn;Bp;Au;Bo;Bl;Ao;Bc;JNE	hm;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fj;Aa;Ac3;Bw;Cu;d7:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hl;Bp;Au;Bo;Bl;Ao;Bc;JNE	hk;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fk;Aa;Ahz;Bw;Cu;d8:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hj;Bp;Au;Bo;Bl;Ao;Bc;JNE	hi;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fl;Aa;AhA;Bw;Cu;d9:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hh;Bp;Au;Bo;Bl;Ao;Bc;JNE	hg;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fm;Aa;AlB;Bw;Cu;da:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hf;Bp;Au;Bo;Bl;Ao;Bc;JNE	he;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fn;Aa;AlC;Bw;Cu;db:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hd;Bp;Au;Bo;Bl;Ao;Bc;JNE	hc;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fo;Aa;AlE;Bw;Cu;dc:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	hb;Bp;Au;Bo;Bl;Ao;Bc;Na;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fp;Aa;AlF;Bw;Cu;dd:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	h9;Bp;Au;Bo;Bl;Ao;Bc;JNE	h8;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fq;Aa;Ac4;Bw;Cu;de:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	h7;Bp;Au;Bo;Bl;Ao;Bc;JNE	h6;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fr;Aa;Ac6;Bw;Cu;df:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	h5;Bp;Au;Bo;Bl;Ao;Bc;JNE	h4;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fs;Aa;AhB;Bw;Cu;dg:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	h3;Bp;Au;Bo;Bl;Ao;Bc;Bt;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	ft;Aa;AlG;Bw;Cu;dh:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	h1;Bp;Au;Bo;Bl;Ao;Bc;JNE	h0;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fu;Aa;AlH;Bw;Cu;di:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gz;Bp;Au;Bo;Bl;Ao;Bc;JNE	gy;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fv;Aa;Wf;Bw;Cu;dj:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gx;Bp;Au;Bo;Bl;Ao;Bc;JNE	gw;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fw;Aa;AlI;Bw;Cu;dk:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gv;Bp;Au;Bo;Bl;Ao;Bc;JNE	gu;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fx;Aa;AhC;Bw;Cu;dl:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gt;Bp;Au;Bo;Bl;Ao;Bc;JNE	gs;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;Fy;Ft;Gw;Gy;JCC	fy;Aa;AlJ;Bw;Cu;dm:;Az;Bk;Fn;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gr;Bp;Au;Bo;Bl;Ao;Bc;JNE	gq;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bz;Fo;JNE	dp;dn:;Eb;Hr;Kp;do:;Aa;Ae9;Bw;Nu;Ai;Lb;Cu;dp:;Ft;Gw;Gy;JCC	fz;Aa;AlK;Bw;Cu;dq:;Az;Bk;AuS;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gp;Bp;Au;Bo;Bl;Ao;Bc;JNE	go;Al;Ac;Ap;Aq;Aj;Ar;Uo;AkJ;Ab;Do;Fm;Aku;JCC	dr;Ax;Lb;Aa;Ac8;Bw;Cu;dr:;AoH;JNE	ds;Ax;Lb;Aa;Ac8;Bw;Cu;ds:;Dh;Xy;CMPL	CX, $39;Xy;Cd;JMP	du;dt:;Az;Bk;AuS;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gn;Bp;Au;Bo;Bl;Ao;Bc;JNE	gm;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;Er;JEQ	g2;Akt;JEQ	g1;Do;Nu;Cd;du:;Lb;Aa;AhG;AdK;Ax;Zz;Cu;dv:;Az;Bk;AxF;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gj;Bp;Au;Bo;Bl;Ao;Bc;JNE	gi;Al;Ac;Ap;Aq;Aj;Ar;Uo;AkJ;Ab;Do;Fm;Aku;JCC	dw;Ax;Lb;Aa;Ac9;Bw;Cu;dw:;Sp;ADDL	$-32, CX;JNE	dx;Ax;Lb;Aa;Ac9;Bw;Cu;dx:;AeB;JNE	dy;Cd;AcD;dy:;CMPL	CX, $2;JEQ	g5;Er;Xy;Cd;AcD;dz:;Az;Bk;AxF;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gh;Bp;Au;Bo;Bl;Ao;Bc;JNE	gg;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;Nk;Er;JEQ	g7;CMPL	SI, $34;JEQ	g6;Do;Nu;Cd;e0:;Lb;Aa;AlL;AdK;Ax;Zz;Cu;e1:;Az;Bk;MOVW	$16, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	gf;Bp;Au;Bo;Bl;Ao;Bc;JNE	ge;Al;Ac;Ap;Aq;Aj;Ar;Uo;AkJ;Ab;Do;Fm;Aku;JCC	e2;Ax;Lb;Aa;Ym;Bw;Cu;e2:;CMPL	CX, $37;JLE	e4;Sp;ADDL	$-60, CX;JEQ	g8;AeB;JNE	e3;Cd;Tv;e3:;CMPL	CX, $2;JEQ	g8;CMPL	SI, $38;Xy;Cd;Tv;e4:;AoH;JNE	e5;Ax;Lb;Aa;Ym;Bw;Cu;e5:;Dh;Xy;Cd;e6:;Lb;Aa;AlM;AdK;Ax;Zz;e7:;Az;AcS;AjR;Gp;Fa;Ge;Gl;Tq;JLS	gd;Gk;Gs;AdT;Aai;AbU;Rr;AaC;Oh;e8:;Ac;Gn;De;Ke;e9:;Ac;Gn;De;Ke;ea:;Ac;Gn;De;Ke;eb:;Ac;Gn;De;Ke;ec:;Ac;Gn;De;Ke;ed:;Ac;Gn;De;Ke;ee:;Ac;Gn;De;Ke;ef:;Ac;Gn;De;Ke;eg:;Ac;Gn;De;Ke;eh:;Ac;Gn;De;Ke;ei:;Gt;Tw;ej:;Ok;Tw;ek:;Nu;Df;el:;Nu;Df;em:;MOVL	$3, AX;Tw;en:;AlA;Tw;eo:;Eg;Df;ep:;MOVL	$6, AX;Tw;eq:;MOVL	$7, AX;Tw;er:;MOVL	$8, AX;Tw;es:;Nu;Df;et:;Nu;Df;eu:;Nu;Df;ev:;Nu;Df;ew:;MOVL	$11, AX;Tw;ex:;Nu;Df;ey:;Eg;Df;ez:;Eg;Df;f0:;Eg;Df;f1:;Eg;Df;f2:;Cd;Eg;Ke;f3:;Cd;Eg;Ke;f4:;Cd;Eg;Ke;f5:;Cd;Eg;Ke;f6:;Cd;Eg;Ke;f7:;Eg;Df;f8:;Eg;Df;f9:;Eg;Df;fa:;Eg;Df;fb:;Eg;Df;fc:;Eg;Df;fd:;Eg;Df;fe:;Eg;Df;ff:;Eg;Df;fg:;Eg;Df;fh:;Eg;Df;fi:;Eg;Df;fj:;Eg;Df;fk:;Eg;Df;fl:;Eg;Df;fm:;Eg;Df;fn:;Eg;Df;fo:;Eg;Df;fp:;Eg;Df;fq:;Cd;Eg;Ke;fr:;Eg;Df;fs:;Eg;Df;ft:;Eg;Df;fu:;Eg;Df;fv:;Eg;Df;fw:;Eg;Df;fx:;Eg;Df;fy:;Eg;Df;fz:;Eg;Df;g0:;AqP;Tw;g1:;Nu;Df;g2:;Nu;Df;g3:;MOVL	$14, AX;g4:;Az;Bk;AnU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	gl;Bp;Au;Bo;Bl;Ao;Bc;JNE	gk;Al;Ac;Ap;Aq;Aj;Ar;Ds;Qy;Dg;Eg;Df;g5:;Cd;Ke;g6:;Nu;Df;g7:;Nu;Df;g8:;Cd;Ke;g9:;Cd;Ke;ga:;Ac;As;De;gb:;Ea;Ab6;Ut;AbG;Jv;gc:;Fd;Fx;Ag;Af;gd:;Ae;ge:;Ag;Af;gf:;Ae;gg:;Ag;Af;gh:;Ae;gi:;Ag;Af;gj:;Ae;gk:;Ag;Af;gl:;Ae;gm:;Ag;Af;gn:;Ae;go:;Ag;Af;gp:;Ae;gq:;Ag;Af;gr:;Ae;gs:;Ag;Af;gt:;Ae;gu:;Ag;Af;gv:;Ae;gw:;Ag;Af;gx:;Ae;gy:;Ag;Af;gz:;Ae;h0:;Ag;Af;h1:;Ae;h2:;Ag;Af;h3:;Ae;h4:;Ag;Af;h5:;Ae;h6:;Ag;Af;h7:;Ae;h8:;Ag;Af;h9:;Ae;ha:;Ag;Af;hb:;Ae;hc:;Ag;Af;hd:;Ae;he:;Ag;Af;hf:;Ae;hg:;Ag;Af;hh:;Ae;hi:;Ag;Af;hj:;Ae;hk:;Ag;Af;hl:;Ae;hm:;Ag;Af;hn:;Ae;ho:;Ag;Af;hp:;Ae;hq:;Ag;Af;hr:;Ae;hs:;Ag;Af;ht:;Ae;hu:;Ag;Af;hv:;Ae;hw:;Ag;Af;hx:;Ae;hy:;Ag;Af;hz:;Ae;i0:;Ag;Af;i1:;Ae;i2:;Ag;Af;i3:;Ae;i4:;Ag;Af;i5:;Ae;i6:;Ag;Af;i7:;Ae;i8:;Ag;Af;i9:;Ae;ia:;Ag;Af;ib:;Ae;ic:;Ag;Af;id:;Ae;ie:;Ag;Af;if:;Ae;ig:;Ag;Af;ih:;Ae;ii:;Ag;Af;ij:;Ae;ik:;Ag;Af;il:;Ae;im:;Ag;Af;in:;Ae;io:;Ag;Af;ip:;Ae;iq:;Ag;Af;ir:;Ae;is:;Ag;Af;it:;Ae;iu:;Ag;Af;iv:;Ae;iw:;Ag;Af;ix:;Ae;iy:;Ag;Af;iz:;Ae;j0:;Ag;Af;j1:;Ae;j2:;Ag;Af;j3:;Ae;j4:;Ag;Af;j5:;Ae;j6:;Mw;j7:;Cz;Ct;JGE	j8;MOVL	R8, 52(SP);MOVL	R9, 60(SP);Ac;Ah;Bh;Bf;Bg;Eh;MOVQ	80(SP), DI;MOVL	52(SP), R8;AsO;MOVL	64(SP), R10;Cr;j8:;Iy;Iz;Hu;JEQ	jb;Rj;CMPL	R9, $15;JLS	j6;Jf;Is;JCC	j9;Ac;Ax;Ak;Ck;Nw;Fz;Cu;j9:;Jb;JNE	ja;Ac;Ax;Ak;Ck;Nw;Fz;Cu;ja:;Ac;Gn;De;Ke;jb:;Ig;Dj;Jk;Ac;Ax;Ak;Aa;Ap;Fz;Cu;jc:;Ff;Fx;Ag;Af;jd:;Ae;Rf

TEXT ·Fn81(SB), $96-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;MOVL	BX, 56(SP);MOVL	DI, 76(SP);Lz;Ap;Mm;Eb;Aq;Lf;Ar;Ab;Do;Bu;Cl;AiG;Gn;a2:;AiP;MOVL	DX, 76(SP);Fa;If;Xz;MOVQ	DI, 80(SP);Du;Ah;Bh;Bf;Bg;Gn;AiG;Cl;MOVQ	80(SP), DI;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	hk;Gk;Gs;Aul;Ajl;AbV;Iu;JNE	hj;AmS;Nq;Eb;Aq;Aj;Ar;Gn;Aej;Ab;Cw;CMPQ	CX, $199;JHI	gy;Co;MOVQ	SI, 80(SP);LEAQ ·Fn81_jt310(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7EC29BD1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x813D642E;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7ED426DA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x812BD925;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x663D1064;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x99C2EF9B;JMP a7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x664B7CCB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x99B48334;JMP a8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6278C397;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D873C68;JMP ab;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x706C94E2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F936B1D;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x707E1253;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8F81EDAC;JMP af;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52F422F9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD0BDD06;JMP am;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52EAFF26;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD1500D9;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4DAFF8F4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB250070B;JMP aq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4DA17B8F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB25E8470;JMP ar;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFBB35AF1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x044CA50E;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFB9679A4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0469865B;JMP au;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x00EF4D54;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFF10B2AB;JMP av;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x00E6E46B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFF191B94;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x05F17651;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFA0E89AE;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE80D99F3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x17F2660C;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE81F2862;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x17E0D79D;JMP b7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xED4CB011;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x12B34FEE;JMP b9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xED6694B8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x12996B47;JMP bb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF290F8AC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0D6F0753;JMP bc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF67A7998;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x09858667;JMP bd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF64FE1B5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x09B01E4A;JMP be;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x23ACCB41;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDC5334BE;JMP bf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x23C0803C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDC3F7FC3;JMP bh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x277352FE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD88CAD01;JMP bi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x276ADFE3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD895201C;JMP bj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1BFE33E3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE401CC1C;JMP fh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x61F94380;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9E06BC7F;JMP bm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x621F6C4F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9DE093B0;JMP bn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5CB812BB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA347ED44;JMP bp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5CDB17CF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA324E830;JMP bq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B1C7F45;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x94E380BA;JMP br;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B13690A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x94EC96F5;JMP bs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6B1674FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x94E98B04;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65DA80E5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A257F1A;JMP bu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16D6F55D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE9290AA2;JMP fj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65E6BE41;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A1941BE;JMP bv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x65E39DEC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A1C6213;JMP bw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x497FECF0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB680130F;JMP bx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x498B50CC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB674AF33;JMP by;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4994A0CD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB66B5F32;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x577F3315;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA880CCEA;JMP c0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16C87EC4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE937813B;JMP fl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x57823BA0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA87DC45F;JMP c1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5790C337;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA86F3CC8;JMP c2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5296F73E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD6908C1;JMP c3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5294B3CF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD6B4C30;JMP c4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52864E34;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD79B1CB;JMP c5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x52832A79;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAD7CD586;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3A09E84D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC5F617B2;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x39F848E0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC607B71F;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x34BF6E53;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCB4091AC;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x34B425A7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCB4BDA58;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DBFE10A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x92401EF5;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DB16A71;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x924E958E;JMP ce;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6DAF3134;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9250CECB;JMP cf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72A506BE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D5AF941;JMP cg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72B085CA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D4F7A35;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x72B368F3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8D4C970C;JMP ci;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x64A5D197;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B5A2E68;JMP cj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x64AEE7D2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B51182D;JMP ck;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x64B74689;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9B48B976;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69EACE50;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x961531AF;JMP cm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69E1BEE1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x961E411E;JMP cn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69F02116;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x960FDEE9;JMP co;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x69D027F3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x962FD80C;JMP cp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8277EE3F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D8811C0;JMP cr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x825E282E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7DA1D7D1;JMP cs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x864AB358;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79B54CA7;JMP ct;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8636FE5D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79C901A2;JMP cu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x862DCCF2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x79D2330D;JMP cv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x77EF5D09;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x8810A2F6;JMP cw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x77E0E670;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x881F198F;JMP cx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7800DF93;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x87FF206C;JMP cy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16BD1AE8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE942E517;JMP fo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D2B511F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82D4AEE0;JMP cz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D222680;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82DDD97F;JMP d0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x16BF55D8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE940AA27;JMP fp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x7D4546C4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x82BAB93B;JMP d1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46DCBD92;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB923426D;JMP d2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2644BEF8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9BB4107;JMP fq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46CE46F9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB931B906;JMP d3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2641AFA1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9BE505E;JMP fr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46CB343C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB934CBC3;JMP d4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C1DF6D6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3E20929;JMP d5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x264AD374;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9B52C8B;JMP fs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C295AB2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3D6A54D;JMP d6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4C2C743B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3D38BC4;JMP d7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEB05272;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x414FAD8D;JMP d8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEB35E63;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x414CA19C;JMP d9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBEC1E294;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x413E1D6B;JMP da;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB9C8F381;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46370C7E;JMP db;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB9C5D32C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x463A2CD3;JMP dc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2647BD51;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9B842AE;JMP ft;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB9B770F7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x46488F08;JMP dd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB9B449D6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x464BB629;JMP de;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5F01686;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A0FE979;JMP df;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x26394A1E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9C6B5E1;JMP fu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5FB7A62;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A04859D;JMP dg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5DB813F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A247EC0;JMP dh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0B74991;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F48B66E;JMP di;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0BF7F80;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F40807F;JMP dj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB09A47FB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F65B804;JMP dk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD2560CA4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2DA9F35B;JMP dl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD2424A11;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2DBDB5EE;JMP dm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x263E9618;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9C169E7;JMP fv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD239263E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2DC6D9C1;JMP dn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE810782;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x317EF87D;JMP do;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE896639;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x317699C6;JMP dp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xCE666125;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x31999EDA;JMP dq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC9369CD3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36C9632C;JMP dr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC92D8D64;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36D2729B;JMP ds;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC9252115;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x36DADEEA;JMP dt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x263C5975;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9C3A68A;JMP fw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC3F4A53F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3C0B5AC0;JMP du;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC3E92633;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3C16D9CC;JMP dv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC3F272CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3C0D8D31;JMP dw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x98295DBA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67D6A245;JMP dx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x265B75B2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9A48A4D;JMP fx;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x982C69AB;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67D39654;JMP dy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x983AD2AC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x67C52D53;JMP dz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x92E4F689;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6D1B0976;JMP e0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x26593C75;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD9A6C38A;JMP fy;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2100655F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEFF9AA0;JMP fz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x92E20C94;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6D1DF36B;JMP e1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x92D373FF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6D2C8C00;JMP e2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x92FEEC2E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6D0113D1;JMP e3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3FDC66D5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC023992A;JMP e4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3FE7CAB1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC018354E;JMP e5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2103824E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEFC7DB1;JMP g0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x3FC27130;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xC03D8ECF;JMP e6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x20FA3C7F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDF05C380;JMP g1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x45154EFA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBAEAB105;JMP e7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4523BEC7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBADC4138;JMP e8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4503B140;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBAFC4EBF;JMP e9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x20FD52A2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDF02AD5D;JMP g2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A5978FF;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5A68700;JMP ea;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x210BC5D5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEF43A2A;JMP g3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A5738F6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5A8C709;JMP eb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x210ED1C6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEF12E39;JMP g4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2105BEF1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEFA410E;JMP g5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2108CE48;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEF731B7;JMP g6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x21173E15;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEE8C1EA;JMP g7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x211A3908;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xDEE5C6F7;JMP g8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F5B9D18;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0A462E7;JMP g9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4A48CFF5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB5B7300A;JMP ec;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F44D1C5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0BB2E3A;JMP ed;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F535CC2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0ACA33D;JMP ee;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4F5EC09E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0A13F61;JMP ef;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x531CE9A4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xACE3165B;JMP eg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x530F2A8F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xACF0D570;JMP eh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F566C4E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0A993B1;JMP ga;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x53179DAA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xACE86255;JMP ei;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x585EE804;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7A117FB;JMP ej;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x58538428;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7AC7BD7;JMP ek;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x584A3E59;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA7B5C1A6;JMP el;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5DA33AD1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA25CC52E;JMP em;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5DA02814;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA25FD7EB;JMP en;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F53562B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0ACA9D4;JMP gb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5DA94BE7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA256B418;JMP eo;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62E76BA2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D18945D;JMP ep;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F671C24;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD098E3DB;JMP gc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62EA852B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D157AD4;JMP eq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62E218DC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D1DE723;JMP er;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F64DC1B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD09B23E4;JMP gd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F61C445;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD09E3BBA;JMP ge;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F61B860;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD09E479F;JMP gf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x62CDA591;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9D325A6E;JMP es;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x18F95E8D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE706A172;JMP et;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1904A739;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE6FB58C6;JMP eu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F5EA3F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0A15C0F;JMP gg;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F44E811;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0BB17EE;JMP gh;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x190D1388;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE6F2EC77;JMP ev;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1E322B82;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE1CDD47D;JMP ew;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1E409B4F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE1BF64B0;JMP ex;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F44D560;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0BB2A9F;JMP gi;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1E4F11E8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE1B0EE17;JMP ey;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F41C0F0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0BE3F0F;JMP gj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B88FD61;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD477029E;JMP gk;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B8C11D1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD473EE2E;JMP gl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B8C1384;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD473EC7B;JMP gm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B8F248E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD470DB71;JMP gn;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x08726F56;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF78D90A9;JMP ez;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0880DF23;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF77F20DC;JMP f0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x088F55BC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF770AA43;JMP f1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B920CD0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD46DF32F;JMP go;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B921C1B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD46DE3E4;JMP gp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B944B26;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD46BB4D9;JMP gq;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0336820C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCC97DF3;JMP f2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x033FC10F;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCC03EF0;JMP f3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x03481747;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xFCB7E8B8;JMP f4;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B9762FC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4689D03;JMP gr;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B9A819E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4657E61;JMP gs;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B9A86B7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4657948;JMP gt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x13013704;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xECFEC8FB;JMP f5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x130444A8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xECFBBB57;JMP f6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1312B628;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xECED49D7;JMP f7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B9D945B;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD4626BA4;JMP gu;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2B721713;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD48DE8EC;JMP gv;a4:;MOVL	$6752480, DI;Ql;Abs;Ij;a5:;Bn;AjG;JNE	a6;Ad;Aa;Yn;Bd;Bb;a6:;Xr;JNE	f9;Ad;Aa;Ae4;Bd;Bb;a7:;Bn;Kb;Bt;Ad;Aa;Ahr;Bd;Bb;a8:;Bn;Gv;ADDL	$-108, DI;JNE	a9;Ad;Aa;Ol;Bd;Bb;a9:;LEAL	-109(R8), R9;Md;JLS	fa;Vs;JNE	aa;Ad;Aa;Ahs;Bd;Bb;aa:;Qc;Bt;Ad;Aa;Ae5;Bd;Bb;ab:;Bn;Eu;JEQ	ac;Oa;Bt;Ad;Aa;Ae7;Bd;Bb;ac:;Ad;Aa;Ae6;Bd;Bb;ad:;Bn;Nz;JEQ	ae;CMPL	DI, $120;Bt;Ad;Aa;Ae8;Bd;Bb;ae:;Ad;Aa;AaY;Bd;Bb;af:;Bn;Gv;ADDL	$-111, DI;Vr;JGT	ah;Gc;ADDL	$-111, R8;JNE	ag;Ad;Aa;Afa;Bd;Bb;ag:;Dq;JLE	ak;Bv;ah:;Vs;JNE	ai;Ad;Aa;Ahv;Bd;Bb;ai:;CMPL	DI, $5;JLE	fb;Xt;JNE	aj;Ad;Aa;Ahw;Bd;Bb;aj:;Gc;ak:;CMPL	R9, $97;JEQ	al;CMPL	R9, $105;Bt;Ad;Aa;Ud;Bd;Bb;al:;Ad;Aa;Ae9;Bd;Bb;am:;Bn;Eu;Bt;Ad;Aa;Ahx;Bd;Bb;an:;Bn;Gv;ADDL	$-109, DI;AcK;Ad;Aa;Yo;Bd;Bb;ao:;Hz;Qi;Ad;Aa;Yp;Bd;Bb;ap:;Akl;Bt;Ad;Aa;AaZ;Bd;Bb;aq:;Bn;Eu;Bt;Ad;Aa;AcW;Bd;Bb;ar:;Bn;Eu;Bt;Ad;Aa;AcX;Bd;Bb;as:;Bn;Eu;JEQ	at;Rn;Bt;Ad;Aa;Aa0;Bd;Bb;at:;Ad;Aa;Yq;Bd;Bb;au:;Bn;AeE;Bt;Ad;Aa;Aa1;Bd;Bb;av:;Bn;Eu;Bt;Ad;Aa;Aa2;Bd;Bb;aw:;Bn;Gv;ADDL	$-116, DI;Hz;JGT	ay;Gc;ADDL	$-116, R8;JNE	ax;Ad;Aa;Aa4;Bd;Bb;ax:;Hz;JNE	b0;Ad;Aa;AcY;Bd;Bb;ay:;Vr;JEQ	fc;Vs;JNE	az;Ad;Aa;AcZ;Bd;Bb;az:;Gc;b0:;CMPL	R9, $101;Bt;Ad;Aa;Aa3;Bd;Bb;b1:;Bn;CMPL	DI, $113;JLE	b3;Kb;JNE	b2;Ad;Aa;Ac2;Bd;Bb;b2:;Aj8;Bt;Ad;Aa;Ac3;Bd;Bb;b3:;Kr;JEQ	b4;Aas;Bt;Ad;Aa;Ac1;Bd;Bb;b4:;Ad;Aa;Ac0;Bd;Bb;b5:;Bn;Ls;JEQ	b6;Tf;Bt;Ad;Aa;AhA;Bd;Bb;b6:;Ad;Aa;Ahz;Bd;Bb;b7:;Bn;Kr;JEQ	b8;Oa;Bt;Ad;Aa;AlC;Bd;Bb;b8:;Ad;Aa;AlB;Bd;Bb;b9:;Bn;ADDL	$-104, DI;JNE	ba;Ad;Aa;AlE;Bd;Bb;ba:;Hz;Pk;Ad;Aa;AlF;Bd;Bb;bb:;Bn;Ka;Bt;Ad;Aa;Ac4;Bd;Bb;bc:;Sv;AeW;MOVW	$6, (SI)(R8*1);AeV;Fs;Cj;Kg;Ea;Dz;Ez;JLS	h8;Dy;Cg;Aab;Ad2;Ao;Lv;JNE	h7;Al;No;Aq;Aj;Ar;Ab;Et;As6;CMPL	SI, $121;JNE	fe;Co;Aa;Ac6;Bw;Bb;bd:;Bn;Kr;Bt;Ad;Aa;AhB;Bd;Bb;be:;Bn;Eu;Bt;Ad;Aa;AlG;Bd;Bb;bf:;Bn;AjG;JNE	bg;Ad;Aa;AlH;Bd;Bb;bg:;Hz;JNE	ff;Ad;Aa;Wf;Bd;Bb;bh:;Bn;Kr;Bt;Ad;Aa;AlI;Bd;Bb;bi:;Bn;Ls;Bt;Ad;Aa;AhC;Bd;Bb;bj:;Bn;Gv;ADDL	$-98, DI;JNE	bk;Ad;Aa;AlJ;Bd;Bb;bk:;LEAL	-99(R8), R9;CMPL	R9, $2;JLS	fg;Xr;JNE	bl;Ad;Aa;AlK;Bd;Bb;bl:;Ob;Bt;Ad;Aa;AhE;Bd;Bb;bm:;Bn;Tf;Bt;Ad;Aa;AhF;Bd;Bb;bn:;Bn;ADDL	$-112, DI;JNE	bo;Ad;Aa;Ac8;Bd;Bb;bo:;Xr;AcN;Ad;Aa;AhG;Bd;Bb;bp:;Bn;Nz;Bt;Ad;Aa;Aa5;Bd;Bb;bq:;Bn;Ls;Bt;Ad;Aa;Ac9;Bd;Bb;br:;Bn;Kb;Bt;Ad;Aa;AlL;Bd;Bb;bs:;Bn;Oa;Bt;Ad;Aa;AlM;Bd;Bb;bt:;Bn;Ls;Bt;Ad;Aa;Arx;Bd;Bb;bu:;Bn;Ht;Bt;Ad;Aa;Ary;Bd;Bb;bv:;Bn;AeF;Bt;Ad;Aa;Arz;Bd;Bb;bw:;Sv;AeW;MOVW	$26, (SI)(R8*1);AeV;Fs;Cj;Kg;Ea;Dz;Ez;JLS	h6;Dy;Cg;Aab;Ad2;Ao;Lv;JNE	h5;Al;No;Aq;Aj;Ar;Ab;Et;As6;CMPL	SI, $115;AcO;Co;Aa;ArA;Bw;Bb;bx:;Bn;Ht;Bt;Ad;Aa;ArB;Bd;Bb;by:;Bn;Ht;Bt;Ad;Aa;AhI;Bd;Bb;bz:;Bn;AoI;Bt;Ad;Aa;Ada;Bd;Bb;c0:;Bn;Nz;Bt;Ad;Aa;AhJ;Bd;Bb;c1:;Bn;Ht;Bt;Ad;Aa;Afd;Bd;Bb;c2:;Bn;Ht;Bt;Ad;Aa;Afe;Bd;Bb;c3:;Bn;Kr;Bt;Ad;Aa;Aa6;Bd;Bb;c4:;Bn;AeF;Bt;Ad;Aa;AhK;Bd;Bb;c5:;Bn;Ka;Bt;Ad;Aa;Aff;Bd;Bb;c6:;Bn;Kb;Bt;Ad;Aa;AhL;Bd;Bb;c7:;Bn;Ka;JEQ	c8;Kb;Bt;Ad;Aa;AhN;Bd;Bb;c8:;Ad;Aa;AhM;Bd;Bb;c9:;Bn;ADDL	$-117, DI;AcL;Ad;Aa;Afg;Bd;Bb;ca:;Xr;JNE	fm;Ad;Aa;Afh;Bd;Bb;cb:;Bn;AeF;Bt;Ad;Aa;AlN;Bd;Bb;cc:;Bn;AgN;Bt;Ad;Aa;AhO;Bd;Bb;cd:;Bn;Ka;Bt;Ad;Aa;AlO;Bd;Bb;ce:;Bn;Kb;Bt;Ad;Aa;AlP;Bd;Bb;cf:;Bn;Ka;Bt;Ad;Aa;Yr;Bd;Bb;cg:;Bn;Ka;Bt;Ad;Aa;AqH;Bd;Bb;ch:;Bn;Ht;Bt;Ad;Aa;Ak4;Bd;Bb;ci:;Bn;Eu;Bt;Ad;Aa;Ak5;Bd;Bb;cj:;Bn;Ls;Bt;Ad;Aa;Ahh;Bd;Bb;ck:;Bn;Ka;Bt;Ad;Aa;Ahi;Bd;Bb;cl:;Bn;Kr;Bt;Ad;Aa;Ak6;Bd;Bb;cm:;Bn;Eu;Bt;Ad;Aa;Ak7;Bd;Bb;cn:;Bn;Ro;Bt;Ad;Aa;AqI;Bd;Bb;co:;Bn;Tf;Bt;Ad;Aa;MOVL	$108, BX;Bd;Bb;cp:;Bn;AjG;AcM;Ad;Aa;AqJ;Bd;Bb;cq:;Hz;JNE	fn;Ad;Aa;AqL;Bd;Bb;cr:;Bn;Rn;Bt;Ad;Aa;MOVL	$111, BX;Bd;Bb;cs:;Bn;Kr;Bt;Ad;Aa;AqM;Bd;Bb;ct:;Bn;Eu;Bt;Ad;Aa;AqN;Bd;Bb;cu:;Bn;Eu;Bt;Ad;Aa;AqO;Bd;Bb;cv:;Bn;Oa;Bt;Ad;Aa;MOVL	$115, BX;Bd;Bb;cw:;Bn;Eu;Bt;Ad;Aa;Ahj;Bd;Bb;cx:;Bn;Tf;Bt;Ad;Aa;Ak8;Bd;Bb;cy:;Bn;Kr;Bt;Ad;Aa;Fh;Bd;Bb;cz:;Bn;CMPL	DI, $109;Bt;Ad;Aa;Ahk;Bd;Bb;d0:;Bn;Ro;Bt;Ad;Aa;Ak9;Bd;Bb;d1:;Bn;Oa;Bt;Ad;Aa;Ala;Bd;Bb;d2:;Bn;Ht;Bt;Ad;Aa;Ahl;Bd;Bb;d3:;Bn;Kr;Bt;Ad;Aa;Ahm;Bd;Bb;d4:;Bn;Nz;Bt;Ad;Aa;AqS;Bd;Bb;d5:;Bn;Rn;Bt;Ad;Aa;AqT;Bd;Bb;d6:;Bn;Ht;Bt;Ad;Aa;AqU;Bd;Bb;d7:;Bn;Eu;Bt;Ad;Aa;AqV;Bd;Bb;d8:;Bn;Ht;Bt;Ad;Aa;Alb;Bd;Bb;d9:;Bn;Acc;Bt;Ad;Aa;MOVL	$129, BX;Bd;Bb;da:;Bn;Tf;Bt;Ad;Aa;MOVL	$130, BX;Bd;Bb;db:;Bn;Oa;Bt;Ad;Aa;Alc;Bd;Bb;dc:;Bn;Eu;Bt;Ad;Aa;AqW;Bd;Bb;dd:;Bn;Eu;Bt;Ad;Aa;Ald;Bd;Bb;de:;Bn;Eu;Bt;Ad;Aa;Ale;Bd;Bb;df:;Bn;Ls;Bt;Ad;Aa;MOVL	$135, BX;Bd;Bb;dg:;Bn;AgN;Bt;Ad;Aa;AqX;Bd;Bb;dh:;Bn;Nz;Bt;Ad;Aa;AqY;Bd;Bb;di:;Bn;Aas;Bt;Ad;Aa;AqZ;Bd;Bb;dj:;Bn;Nz;Bt;Ad;Aa;Alf;Bd;Bb;dk:;Bn;Ro;Bt;Ad;Aa;Aq0;Bd;Bb;dl:;Bn;Ht;Bt;Ad;Aa;Aho;Bd;Bb;dm:;Bn;Aj7;Bt;Ad;Aa;MOVL	$142, BX;Bd;Bb;dn:;Bn;Aas;Bt;Ad;Aa;Alh;Bd;Bb;do:;Bn;Tf;Bt;Ad;Aa;Aq1;Bd;Bb;dp:;Bn;Ht;Bt;Ad;Aa;Ali;Bd;Bb;dq:;Bn;Ka;Bt;Ad;Aa;Aq2;Bd;Bb;dr:;Bn;Acc;Bt;Ad;Aa;Ahp;Bd;Bb;ds:;Bn;Rn;Bt;Ad;Aa;Aq3;Bd;Bb;dt:;Bn;Ht;Bt;Ad;Aa;AcV;Bd;Bb;du:;Bn;Kb;Bt;Ad;Aa;Aq5;Bd;Bb;dv:;Bn;Ls;Bt;Ad;Aa;Aq6;Bd;Bb;dw:;Bn;Eu;Bt;Ad;Aa;MOVL	$152, BX;Bd;Bb;dx:;Bn;Nz;Bt;Ad;Aa;Alj;Bd;Bb;dy:;Bn;Ht;Bt;Ad;Aa;Alk;Bd;Bb;dz:;Bn;Kb;Bt;Ad;Aa;Uc;Bd;Bb;e0:;Bn;Kr;Bt;Ad;Aa;All;Bd;Bb;e1:;Bn;Kb;Bt;Ad;Aa;Alm;Bd;Bb;e2:;Bn;Ka;Bt;Ad;Aa;Aln;Bd;Bb;e3:;Bn;Kb;Bt;Ad;Aa;Alo;Bd;Bb;e4:;Bn;Ro;Bt;Ad;Aa;Alq;Bd;Bb;e5:;Bn;Eu;Bt;Ad;Aa;Alr;Bd;Bb;e6:;Bn;AoI;Bt;Ad;Aa;MOVL	$162, BX;Bd;Bb;e7:;Bn;Oa;Bt;Ad;Aa;MOVL	$163, BX;Bd;Bb;e8:;Bn;AeE;Bt;Ad;Aa;Aq7;Bd;Bb;e9:;Bn;Acc;Bt;Ad;Aa;MOVL	$165, BX;Bd;Bb;ea:;Bn;Eu;Bt;Ad;Aa;MOVL	$166, BX;Bd;Bb;eb:;Bn;AgN;Bt;Ad;Aa;MOVL	$167, BX;Bd;Bb;ec:;Bn;Ls;Bt;Ad;Aa;MOVL	$168, BX;Bd;Bb;ed:;Bn;Acc;Bt;Ad;Aa;MOVL	$169, BX;Bd;Bb;ee:;Bn;Nz;Bt;Ad;Aa;MOVL	$170, BX;Bd;Bb;ef:;Bn;Eu;Bt;Ad;Aa;MOVL	$171, BX;Bd;Bb;eg:;Bn;Ht;Bt;Ad;Aa;MOVL	$172, BX;Bd;Bb;eh:;Bn;AgN;Bt;Ad;Aa;MOVL	$173, BX;Bd;Bb;ei:;Bn;Nz;Bt;Ad;Aa;MOVL	$174, BX;Bd;Bb;ej:;Bn;Ka;Bt;Ad;Aa;MOVL	$175, BX;Bd;Bb;ek:;Bn;Ht;Bt;Ad;Aa;MOVL	$176, BX;Bd;Bb;el:;Bn;Ls;Bt;Ad;Aa;MOVL	$177, BX;Bd;Bb;em:;Bn;Ls;Bt;Ad;Aa;MOVL	$178, BX;Bd;Bb;en:;Bn;Ro;Bt;Ad;Aa;MOVL	$179, BX;Bd;Bb;eo:;Bn;Aas;Bt;Ad;Aa;MOVL	$180, BX;Bd;Bb;ep:;Bn;Ht;Bt;Ad;Aa;MOVL	$181, BX;Bd;Bb;eq:;Bn;AeE;Bt;Ad;Aa;MOVL	$182, BX;Bd;Bb;er:;Bn;Ka;Bt;Ad;Aa;MOVL	$183, BX;Bd;Bb;es:;Bn;Rn;Bt;Ad;Aa;MOVL	$184, BX;Bd;Bb;et:;Bn;Eu;Bt;Ad;Aa;MOVL	$185, BX;Bd;Bb;eu:;Bn;Ht;Bt;Ad;Aa;MOVL	$186, BX;Bd;Bb;ev:;Bn;Tf;Bt;Ad;Aa;MOVL	$187, BX;Bd;Bb;ew:;Bn;Aj8;Bt;Ad;Aa;MOVL	$188, BX;Bd;Bb;ex:;Bn;Oa;Bt;Ad;Aa;MOVL	$189, BX;Bd;Bb;ey:;Bn;Ro;Bt;Ad;Aa;MOVL	$190, BX;Bd;Bb;ez:;Bn;Ls;Bt;Ad;Aa;MOVL	$191, BX;Bd;Bb;f0:;Bn;Eu;Bt;Ad;Aa;MOVL	$192, BX;Bd;Bb;f1:;Bn;Kb;Bt;Ad;Aa;MOVL	$193, BX;Bd;Bb;f2:;Bn;Ls;Bt;Ad;Aa;MOVL	$194, BX;Bd;Bb;f3:;Bn;Eu;Bt;Ad;Aa;MOVL	$195, BX;Bd;Bb;f4:;Bn;Eu;Bt;Ad;Aa;MOVL	$196, BX;Bd;Bb;f5:;Bn;Oa;Bt;Ad;Aa;MOVL	$197, BX;Bd;Bb;f6:;Bn;AgN;Bt;Ad;Aa;MOVL	$198, BX;Bd;Bb;f7:;Bn;AeE;Bt;Ad;Aa;MOVL	$199, BX;Bd;f8:;Az;AcS;Gu;Cj;AkY;Hl;Hk;Ii;JLS	h4;Hj;Cg;AdT;Aai;AbU;Rr;AaC;JMP	h3;f9:;Iq;Ak;Ur;Qg;fa:;Iq;Ak;Ur;Qg;fb:;Iq;Ak;Ur;Qg;fc:;Iq;Ak;Ur;Qg;fd:;Iq;Ak;Ur;Qg;fe:;Hr;Iq;JMP	gx;ff:;Iq;Ak;Ur;Qg;fg:;Iq;Ak;Ur;Qg;fh:;Arh;En;fi:;Iq;Ak;Ur;Qg;fj:;MOVL	$20, CX;En;fk:;Hr;Iq;JMP	gx;fl:;MOVL	$18, CX;En;fm:;Iq;Ak;Ur;Qg;fn:;Iq;Ak;Ur;Qg;fo:;Arf;En;fp:;MOVL	$127, CX;En;fq:;Alg;En;fr:;MOVL	$60, CX;En;fs:;MOVL	$128, CX;En;ft:;Ari;En;fu:;MOVL	$13, CX;En;fv:;MOVL	$36, CX;En;fw:;Arc;En;fx:;MOVL	$11, CX;En;fy:;MOVL	$117, CX;En;fz:;MOVL	$122, CX;En;g0:;MOVL	$118, CX;En;g1:;MOVL	$120, CX;En;g2:;MOVL	$101, CX;En;g3:;AqR;En;g4:;Art;En;g5:;MOVL	$17, CX;En;g6:;MOVL	$30, CX;En;g7:;MOVL	$37, CX;En;g8:;MOVL	$54, CX;En;g9:;Aq4;En;ga:;MOVL	$121, CX;En;gb:;MOVL	$119, CX;En;gc:;MOVL	$34, CX;En;gd:;Alp;En;ge:;Arg;En;gf:;Alz;En;gg:;MOVL	$102, CX;En;gh:;Aly;En;gi:;MOVL	$10, CX;En;gj:;MOVL	$33, CX;En;gk:;MOVL	$125, CX;En;gl:;Are;En;gm:;MOVL	$116, CX;En;gn:;MOVL	$100, CX;En;go:;MOVL	$5, CX;En;gp:;Ars;En;gq:;MOVL	$38, CX;En;gr:;MOVL	$31, CX;En;gs:;MOVL	$32, CX;En;gt:;Aru;En;gu:;MOVL	$123, CX;En;gv:;MOVL	$97, CX;gw:;Sv;AeW;MOVW	CX, (SI)(R8*1);AeV;Fs;Cj;Kg;Ea;Dz;Ez;JLS	h1;Dy;Cg;Aab;Ad2;Ao;Lv;JNE	h0;Al;No;Aq;Aj;Ar;Ds;Qy;gx:;Ok;Qg;gy:;Iq;Ak;Gt;gz:;Agj;AgF;AbG;Jv;h0:;Gd;Ag;Af;h1:;Ae;h2:;Iq;Ak;Ur;Qg;h3:;Fd;Fx;Ag;Af;h4:;Ae;h5:;Gd;Ag;Af;h6:;Ae;h7:;Gd;Ag;Af;h8:;Ae;h9:;Vn;ha:;Cz;Ct;JGE	hb;Atr;MOVL	R8, 52(SP);Ah;Bh;Bf;Bg;MOVQ	80(SP), SI;Ci;MOVL	52(SP), R8;Abs;Cr;Ab;hb:;MOVL	DI, R10;Ax0;AgX;JEQ	hc;Ig;CMPL	R8, $36;JCS	h9;Ld;MOVL	$10, R8;JMP	he;hc:;LEAL	2(DI), R8;Dj;MOVWLZX	(R8)(SI*1), R8;Ad;Aa;Ap;Bd;Bb;hd:;AiW;Zw;he:;Cz;Ct;JGE	hf;MOVL	R8, 64(SP);MOVL	DI, 60(SP);Ah;Bh;Bf;Bg;MOVQ	80(SP), SI;MOVL	60(SP), DI;Kw;Abs;Cr;Ab;hf:;Ux;Agt;LEAL	(R8)(DI*1), R11;MOVQ	·_consts+64(SB), R12;LEAL	(R12)(R11*8), R13;Hh;MOVQ	·_consts+72(SB), R15;LEAL	(R15)(R11*8), CX;Fr;MOVL	(CX)(SI*1), CX;MOVL	(R13)(SI*1), R13;Aj6;JGT	hg;Ao1;JLT	hh;JMP	hi;hg:;Ao1;JLT	hh;AmT;hh:;SUBL	R8, R10;Hm;JHI	hd;LEAL	(R15)(R11*8), DI;Jq;MOVL	(DI)(SI*1), DI;CMPL	DI, R9;JGT	h2;LEAL	(R12)(R11*8), DI;Jq;MOVL	(DI)(SI*1), DI;CMPL	DI, R9;JLT	h2;hi:;Ad;Ck;Nw;Bd;Bb;hj:;Ff;Fx;Ag;Af;hk:;Ae;Rf

TEXT ·Fn91(SB), $104-20
Pd;Pc;Ow;Ox;Bu;If;Of;Abu;Du;Ah;Bh;Bf;Bg;Cn;Cl;Id;Ab;a0:;Do;Aa;Og;a1:;Atj;MOVL	DI, 84(SP);Lz;Ap;Mm;Eb;Aq;Lf;Ar;Ab;Do;Bu;Cl;AdH;Qs;a2:;MOVL	DX, 64(SP);AmR;Fa;If;Xz;MOVQ	DI, 88(SP);Du;Ah;Bh;Bf;Bg;AdH;Qs;Cl;AnE;Id;Ab;a3:;Zs;AcR;Te;Gp;Fa;Adb;Ge;Gl;Tq;JLS	dx;Gk;Gs;Ans;Aai;AbV;Iu;JNE	dw;AmS;Nq;Eb;Aq;Aj;Ar;AdH;Aej;Eh;AdV;CMPQ	CX, $43;JHI	cr;Mt;MOVQ	DI, 88(SP);LEAQ ·Fn91_jt307(SB), DX;AcH;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF2A13401;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0D5ECBFE;AcI;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF2AFA3CE;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x0D505C31;AcJ;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1058B997;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEFA74668;JMP ad;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x07565C5A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8A9A3A5;JMP ah;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x074ACFB6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xF8B53049;JMP ai;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD107A005;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2EF85FFA;JMP aj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD0F92CD2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x2F06D32D;JMP an;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD6574763;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x29A8B89C;JMP ap;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A6B1086;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6594EF79;JMP ar;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9A7388BA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x658C7745;JMP as;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9529CEC3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6AD6313C;JMP at;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x95355B67;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6ACAA498;JMP au;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9540A413;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6ABF5BEC;JMP av;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4FCCAA8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B033557;JMP aw;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA5083C1C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5AF7C3E3;JMP ax;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FB572B6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x604A8D49;JMP ay;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FA9508A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6056AF75;JMP az;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FCC559E;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x6033AA61;JMP b0;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAE02373C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x51FDC8C3;JMP b1;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xADFC3724;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5203C8DB;JMP b2;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA8C95430;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5736ABCF;JMP b3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x607BDB23;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9F8424DC;JMP c6;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x605BEC32;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FA413CD;JMP c7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x605BE3B3;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FA41C4C;JMP c8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x605F0C87;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x9FA0F378;JMP c9;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B2F431C;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4D0BCE3;JMP ca;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B2F5267;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4D0AD98;JMP cb;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B2C33C5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4D3CC3A;JMP cc;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B2944B7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4D6BB48;JMP cd;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA8C1235A;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x573EDCA5;JMP b5;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB3046039;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4CFB9FC6;JMP b7;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBD8CF322;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42730CDD;JMP ba;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xD71C50AC;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x28E3AF53;JMP bf;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xE50A17AD;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1AF5E852;JMP bp;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B1DB660;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4E2499F;JMP ch;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xEF9ECE75;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x1061318A;JMP br;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xAAEBC279;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x55143D86;JMP bt;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB0449110;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4FBB6EEF;JMP bv;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x4BAD011D;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xB452FEE2;JMP bz;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B1AAF88;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4E55077;JMP cj;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B461F38;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4B9E0C7;JMP ck;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B430AC8;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4BCF537;JMP cl;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x5B430249;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xA4BCFDB6;JMP cm;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0x42A9C6FA;BYTE $0x0F; BYTE $0x1F; BYTE $0x80; LONG $0xBD563905;JMP c1;a4:;Cc;JNE	b4;MOVL	$6756112, R8;Sc;Zo;JMP	dt;a5:;Jo;AgS;JLE	a8;Gc;Ab0;JEQ	ab;Ih;JEQ	ac;Ks;JNE	a6;Ac;Ak;Ax;Aa;Hq;MOVL	$28, DI;Fg;a6:;Ack;JNE	a7;Ac;Ak;Ax;Qs;JMP	bj;a7:;CMPL	R9, $92;AaH;Ac;Ak;Ax;Aa;Hq;MOVL	$18, DI;Fg;a8:;Jc;JGT	a9;Cs;JEQ	c4;Jc;JEQ	ab;Acs;a9:;Ev;JNE	aa;Ac;Ak;Ax;Ck;Hq;MOVL	$2, DI;Fg;aa:;Akm;JGT	ac;ab:;Ac;Ak;Ax;Qs;JMP	bm;ac:;Ac;Ak;Ax;Qs;Vx;ad:;Jo;Yh;Akr;JCS	ae;Gc;Ab0;JNE	af;ae:;Ac;Ak;Ax;Ck;Hq;MOVL	$2, DI;Fg;af:;Ih;JEQ	c5;Ks;JNE	ag;Ac;Ak;Ax;Aa;Hq;MOVL	$28, DI;Fg;ag:;Ack;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$3, DI;Fg;ah:;Jo;Xv;JEQ	am;Rq;Pj;Ac;Ad;Qs;Acx;ai:;Jo;Xv;JEQ	ak;Rq;JNE	al;Ac;Ak;Ax;Aa;Hq;MOVL	$42, DI;Fg;aj:;Jo;Xv;JNE	al;ak:;Ac;Ak;Ax;Aa;Hq;MOVL	$4, DI;Fg;al:;Cs;JEQ	dm;am:;Ac;Ak;Ax;Aa;Hq;MOVL	$5, DI;Fg;an:;Jo;Tn;JEQ	ao;Pz;Ev;JCC	dm;Ac;Ak;Uo;Pi;ao:;Ac;Ak;Ax;Aa;Hq;MOVL	$19, DI;Fg;ap:;Jo;Vu;JEQ	aq;ADDL	$-49, R8;Jc;JCC	dm;Ac;Ak;Ax;Qs;Ya;aq:;Ac;Ak;Ax;Aa;Hq;MOVL	$35, DI;Fg;ar:;Jo;Qc;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$11, DI;Fg;as:;Jo;Lt;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$39, DI;Fg;at:;Jo;Lt;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$40, DI;Fg;au:;Jo;Ob;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$15, DI;Fg;av:;Jo;Ob;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$41, DI;Fg;aw:;Jo;Ob;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$12, DI;Fg;ax:;Jo;Tj;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$16, DI;Fg;ay:;Jo;Xu;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$10, DI;Fg;az:;Jo;Acg;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$9, DI;Fg;b0:;Jo;Acg;Pj;Ac;Ak;Ax;Aa;Hq;MOVL	$13, DI;Fg;b1:;Ql;MOVL	$6756176, R9;Zo;JMP	dp;b2:;Jo;Pz;Ev;JCC	dm;Ac;Ak;Uo;Pi;b3:;Cc;JNE	b4;Ql;MOVL	$6756224, R9;Zo;JMP	dj;b4:;Ac;Ak;Ax;Aa;Hq;MOVL	$21, DI;Fg;b5:;Az;Bk;Aju;Bm;Be;At;Ay;Br;Bq;Bi;JLS	dh;Bp;Au;Bo;Bl;Ao;Bc;JNE	dg;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Xs;JLE	b6;Tg;JEQ	be;Ti;Oe;Ck;Vx;b6:;Dq;Oe;Gx;Oe;Xq;Oe;Ck;Vx;b7:;Az;Bk;Aju;Bm;Be;At;Ay;Br;Bq;Bi;JLS	df;Bp;Au;Bo;Bl;Ao;Bc;JNE	de;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Xs;JLE	b9;Tg;JEQ	bb;Aat;JNE	b8;Ck;Vx;b8:;Ti;JNE	be;Tt;b9:;Dq;Oe;Gx;Oe;Xq;JNE	be;Tt;ba:;Az;Bk;Aju;Bm;Be;At;Ay;Br;Bq;Bi;JLS	dd;Bp;Au;Bo;Bl;Ao;Bc;AaI;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Xs;JLE	bd;Tg;JNE	bc;bb:;Aa;Qm;MOVL	$30, DI;Fg;bc:;Ti;JNE	be;Tt;bd:;Dq;Oe;Gx;Oe;Xq;Oe;be:;Aa;Qm;MOVL	$31, DI;Fg;bf:;Az;Bk;Aju;Bm;Be;At;Ay;Br;Bq;Bi;JLS	db;Bp;Au;Bo;Bl;Ao;Bc;JNE	da;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;AoN;JLE	bk;Gv;ADDL	$-32, DI;JNE	bg;Ck;JMP	bm;bg:;Hz;JNE	bh;Ck;Vx;bh:;Vr;JEQ	ce;Rq;JEQ	bi;Aax;Oe;Ck;Vx;bi:;Ck;bj:;Ia;MOVL	$29, DI;Aa;Fg;bk:;AoK;JLS	bl;Ck;Vx;bl:;MOVLQSX	DI, DI;Lp;Ax;Nb;SHLL	CX, R8;TESTL	$14848, R8;JEQ	bn;Kp;Ck;bm:;Ia;MOVL	$32, DI;Aa;Fg;bn:;TESTL	$1025, R8;AcM;Kp;Ck;bo:;Ia;Arj;Aa;Fg;bp:;Az;Bk;Aju;Bm;Be;At;Ay;Br;Bq;Bi;JLS	d9;Bp;Au;Bo;Bl;Ao;Bc;JNE	d8;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Akb;JLE	bq;Xq;Oe;Ti;JEQ	cf;Aa;Qm;Arj;Fg;bq:;Dq;Oe;Gx;JEQ	cg;Aa;Qm;Arj;Fg;br:;Az;Bk;Ajt;Bm;Be;At;Ay;Br;Bq;Bi;JLS	d7;Bp;Au;Bo;Bl;Ao;Bc;JNE	d6;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Th;JEQ	bs;Ft;AeI;JEQ	by;Tt;bs:;Eg;Dk;JMP	bw;bt:;Az;Bk;Ajt;Bm;Be;At;Ay;Br;Bq;Bi;JLS	d5;Bp;Au;Bo;Bl;Ao;Bc;JNE	d4;Al;Ac;Ap;Aq;Aj;Ar;Ab;Bx;Bu;Bn;Th;JNE	bu;Eg;Dk;JMP	bw;bu:;Gv;Ft;AeI;JEQ	by;Yf;Gx;JCC	cq;Ck;Ya;bv:;Az;Bk;Ajt;Bm;Be;At;Ay;Br;Bq;Bi;JLS	d2;Bp;Au;Bo;Bl;Ao;Bc;JNE	d1;Al;Ac;Ap;Aq;Aj;Ar;AmJ;Sp;ANDL	$-33, CX;Ab;Do;Fm;CMPL	CX, $69;JEQ	bx;ADDL	$-48, SI;Acm;JCC	ci;bw:;Lb;Ax;Aa;Qm;MOVL	$37, DI;Fg;bx:;Lb;Ax;by:;Aa;Qm;MOVL	$6, DI;Fg;bz:;Az;Bk;Ajt;Bm;Be;At;Ay;Br;Bq;Bi;JLS	d0;Bp;Au;Bo;Bl;Ao;Bc;JNE	cz;Al;Ac;Ap;Aq;Aj;Ar;AmJ;Agx;Ab;Bu;AeC;JCC	cq;Do;Cd;c0:;Aa;Fj;Ax;MOVL	$38, DI;Fg;c1:;Az;Bk;MOVW	$14, (DI)(R9*1);Bm;Be;At;Ay;Br;Bq;Bi;JLS	cw;Bp;Au;Bo;Bl;Ao;Bc;JNE	cv;Al;Ac;Ap;Aq;Aj;Ar;Ab;Et;As6;Er;JEQ	cp;Acm;JEQ	co;Do;Ck;c2:;Hr;Ax;Ia;MOVL	$43, DI;Aa;c3:;Az;AcS;AjR;Gp;Fa;Ge;Gl;Tq;JLS	cu;Gk;Gs;AdT;Aai;AbU;Rr;AaC;Ru;c4:;Ac;Uo;Ak;AaF;c5:;Ac;Uo;Ak;AaF;c6:;Gt;Me;c7:;Ok;Me;c8:;MOVL	$2, AX;Me;c9:;MOVL	$3, AX;Me;ca:;AlA;Me;cb:;MOVL	$5, AX;Me;cc:;MOVL	$6, AX;Me;cd:;MOVL	$7, AX;Me;ce:;Cd;AaF;cf:;Cd;AaF;cg:;Cd;AaF;ch:;MOVL	$9, AX;Me;ci:;Lb;Tt;cj:;MOVL	$11, AX;Me;ck:;AqP;Me;cl:;MOVL	$13, AX;Me;cm:;MOVL	$14, AX;cn:;Az;Bk;AnU;Bm;Be;At;Ay;Br;Bq;Bi;JLS	cy;Bp;Au;Bo;Bl;Ao;Bc;JNE	cx;Al;Ac;Ap;Aq;Aj;Ar;Ds;Qy;Dg;Tt;co:;Hr;Tt;cp:;Hr;cq:;Cd;AaF;cr:;Ac;As;Ak;cs:;Ge;Ab6;Ut;AbG;Jv;ct:;Fd;Fx;Ag;Af;cu:;Ae;cv:;Ag;Af;cw:;Ae;cx:;Ag;Af;cy:;Ae;cz:;Ag;Af;d0:;Ae;d1:;Ag;Af;d2:;Ae;d3:;Ia;MOVL	$36, DI;Aa;Fg;d4:;Ag;Af;d5:;Ae;d6:;Ag;Af;d7:;Ae;d8:;Ag;Af;d9:;Ae;da:;Ag;Af;db:;Ae;dc:;Ag;Af;dd:;Ae;de:;Ag;Af;df:;Ae;dg:;Ag;Af;dh:;Ae;di:;Nx;dj:;Cz;Ct;JGE	dk;Am9;MOVL	R9, 52(SP);Ac;Ah;Bh;Bf;Bg;Eh;AnE;AiF;MOVL	52(SP), R9;Zo;Cr;dk:;Kl;Iz;Hu;JEQ	dl;Ig;Ao8;JLS	di;Jf;Is;JCS	dn;Jb;Fy;Yg;Jc;JCC	dm;Ac;Ak;Ax;Qs;Ya;dl:;Qj;Dj;Jk;Ac;Ak;Ax;Aa;Hq;Li;Fg;dm:;Ac;Uo;Ak;AaF;dn:;Ac;Ak;Ax;Ck;Hq;MOVL	$20, DI;Fg;do:;Nx;dp:;Cz;Ct;JGE	dq;MOVL	R8, 76(SP);Ai4;Ac;Ah;Bh;Bf;Bg;Eh;AnE;AiH;Aip;Zo;Cr;dq:;Kl;Iz;Hu;JEQ	dr;Ig;CMPL	R8, $15;JLS	do;JMP	dm;dr:;Qj;Dj;Jk;Ac;Ak;Ax;Aa;Hq;Li;Fg;ds:;Mw;dt:;Cz;Ct;JGE	du;And;Am8;Ac;Ah;Bh;Bf;Bg;Eh;AnE;AdC;AmM;Zo;Cr;du:;Iy;Iz;Hu;JEQ	dv;Rj;CMPL	R9, $25;JLS	ds;Jf;Is;JCS	dn;Jb;Fy;Yg;Jc;JCC	dm;Ac;Ak;Ax;Qs;Ya;dv:;Ig;Dj;Jk;Ac;Ak;Ax;Aa;Hq;Li;Fg;dw:;Ff;Fx;Ag;Af;dx:;Ae;Rf

TEXT ·Fn124_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn124(SB), AX;Aee;Jv
TEXT ·Fn163_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn163(SB), AX;Aee;Jv
TEXT ·Fn62_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn62(SB), AX;Aee;Jv
TEXT ·Fn64_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn64(SB), AX;Aee;Jv
TEXT ·Fn66_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn66(SB), AX;Aee;Jv
TEXT ·Fn81_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn81(SB), AX;Aee;Jv
TEXT ·Fn91_jtpc(SB), NOSPLIT, $0-8
LEAQ ·Fn91(SB), AX;Aee;Jv
