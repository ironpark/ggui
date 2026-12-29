#define Aa MOVD	m+0(FP), R0
#define Aa0 ADD	R4, R5, R2
#define Aa1 ADD	R6<<4, R3, R3
#define Aa2 ADD	R6<<4, R4, R4
#define Aa3 AND	$3, R5, R5
#define Aa4 AND	$3, R9, R9
#define Aa5 BEQ	af
#define Aa6 BEQ	am
#define Aa7 BEQ	b2
#define Aa8 BEQ	bb
#define Aa9 BHS	ah
#define AaA MOVW	144(RSP), R7
#define AaB MOVW	64(R0), R6
#define AaC MOVW	76(RSP), R11
#define AaD MOVW	76(RSP), R4
#define AaE MOVW	80(RSP), R15
#define AaF MOVW	80(RSP), R5
#define AaG MOVW	80(RSP), R7
#define AaH MOVW	96(RSP), R11
#define AaI MOVW	96(RSP), R6
#define AaJ MOVW	R3, R5
#define AaK MOVW	R6, (R4)(R7)
#define AaL MOVW	R7, 84(RSP)
#define AaM MOVW R5, 32(RSP)
#define AaN MOVWU	R1, R7
#define AaO SUB	$1, R11, R5
#define AaP SUB	$1, R6, R3
#define AaQ SUB	$1, R6, R4
#define AaR ADD	$1, R12, R12
#define AaS ADD	$1, R6, R6
#define AaT ADD	$1, R8, R9
#define AaU ADD	$1, R9, R10
#define AaV ADD	$4, R2, R3
#define AaW ADD	$8, R2, R3
#define AaX ADD	$8, R2, R6
#define AaY ADD	$8, R2, R7
#define AaZ ADD	$8, R2, R9
#define Aaa MOVD	$1, R24
#define Aab MOVD	120(RSP), R8
#define Aac MOVD	120(RSP), R9
#define Aad MOVD	144(RSP), R5
#define Aae MOVD	184(RSP), R7
#define Aaf MOVD	208(RSP), R6
#define Aag MOVD	224(RSP), R11
#define Aah MOVD	224(RSP), R17
#define Aai MOVD	280(RSP), R7
#define Aaj MOVD	80(RSP), R8
#define Aak MOVD	R0, R8
#define Aal MOVD	R15, R2
#define Aam MOVD	R16, R1
#define Aan MOVD	R21, R0
#define Aao MOVD	R3, 120(RSP)
#define Aap MOVD	R4, R9
#define Aaq MOVD	R6, 128(RSP)
#define Aar MOVD	·_consts+64(SB), R7
#define Aas MOVW	(R3)(R7), R7
#define Aat MOVW	(R4)(R7), R7
#define Aau MOVW	(R5)(R9), R10
#define Aav MOVW	(R5)(R9), R5
#define Aaw MOVW	(R5)(R9), R9
#define Aax MOVW	(R6)(R13), R13
#define Aay MOVW	(R6)(R9), R9
#define Aaz MOVW	144(RSP), R3
#define Ab CALL	Tbnd(SB)
#define Ab0 MOVD	R3, 128(RSP)
#define Ab1 MOVD	R4, R8
#define Ab2 MOVD	R5, R7
#define Ab3 MOVD	R6, 104(RSP)
#define Ab4 MOVD	R8, R10
#define Ab5 MOVD	R8, R2
#define Ab6 MOVD	R9, R2
#define Ab7 MOVD	ZR, R21
#define Ab8 MOVD	m+0(FP), R7
#define Ab9 MOVH	R8, (R3)(R7)
#define AbA JMP	bz
#define AbB JMP	c2
#define AbC JMP	ce
#define AbD JMP	cq
#define AbE JMP	ct
#define AbF LDP	(R5), (R0, R26)
#define AbG LDP	40(R0), (R4, R9)
#define AbH MOVBU	(R2)(R5), R5
#define AbI MOVD	$1, R9
#define AbJ MOVD	$65087, R15
#define AbK MOVD	$8, R7
#define AbL MOVD	120(RSP), R6
#define AbM MOVD	152(RSP), R15
#define AbN MOVD	160(RSP), R9
#define AbO MOVD	168(RSP), R5
#define AbP MOVD	176(RSP), R12
#define AbQ MOVD	192(RSP), R4
#define AbR MOVD	208(RSP), R14
#define AbS MOVD	232(RSP), R14
#define AbT MOVD	248(RSP), R6
#define AbU MOVD	256(RSP), R8
#define AbV MOVD	480(RSP), R10
#define AbW MOVD	88(RSP), R6
#define AbX MOVD	96(RSP), R4
#define AbY MOVD	R17, R1
#define AbZ MOVD	R22, R1
#define Aba BHS	aj
#define Abb BHS	ar
#define Abc BHS	aw
#define Abd BLO	a1
#define Abe BNE	a7
#define Abf BNE	a8
#define Abg BNE	ae
#define Abh BNE	aq
#define Abi BNE	ar
#define Abj BNE	as
#define Abk BNE	av
#define Abl BNE	aw
#define Abm BNE	b1
#define Abn BNE	bp
#define Abo CMP	R8, R4
#define Abp CMPW	$1, R2
#define Abq CMPW	$2, R7
#define Abr CMPW	$3, R5
#define Abs CMPW	$47, R5
#define Abt CMPW	$9, R6
#define Abu CMPW	R14, R15
#define Abv CSEL	HI, R8, R7, R7
#define Abw CSET	LO, R5
#define Abx JMP	bc
#define Aby JMP	bm
#define Abz JMP	bo
#define Ac CALL	Tsig(SB)
#define Ac0 CMPW	R12, R15
#define Ac1 CMPW	R7, R9
#define Ac2 CMPW	R9, R11
#define Ac3 CSET	EQ, R4
#define Ac4 JMP	bi
#define Ac5 LDP	40(R3), (R4, R21)
#define Ac6 LSR	$5, R3, R6
#define Ac7 MOVBU	(R3)(R8), R9
#define Ac8 MOVBU	(R5)(R3), R3
#define Ac9 MOVD	$-1, R21
#define AcA AND	$31, R4, R4
#define AcB BEQ	a5
#define AcC BEQ	ab
#define AcD BEQ	ah
#define AcE BEQ	an
#define AcF BEQ	aq
#define AcG BEQ	ar
#define AcH BHS	al
#define AcI BHS	at
#define AcJ BHS	au
#define AcK BHS	ax
#define AcL BHS	b2
#define AcM BHS	bw
#define AcN BNE	aa
#define AcO BNE	ay
#define AcP BNE	b7
#define AcQ BNE	bn
#define AcR BNE	br
#define AcS CBZW	R6, b3
#define AcT CMP	R10, R3
#define AcU CMP	R21, R5
#define AcV CMP	R9, R4
#define AcW CMPW	$10, R4
#define AcX CMPW	$42, R5
#define AcY CMPW	$45, R5
#define AcZ CMPW	$95, R5
#define Aca MOVHU	(R5)(R12), R12
#define Acb MOVW	(R2)(R4), R5
#define Acc MOVW	(R3)(R8), R8
#define Acd MOVW	(R4)(R13), R13
#define Ace MOVW	(R6)(R11), R11
#define Acf MOVW	(R6)(R21), R21
#define Acg MOVW	(R6)(R3), R3
#define Ach MOVW	(R6)(R4), R4
#define Aci MOVW	100(RSP), R6
#define Acj MOVW	104(RSP), R21
#define Ack MOVW	112(RSP), R5
#define Acl MOVW	264(RSP), R19
#define Acm MOVW	64(RSP), R10
#define Acn MOVW	68(RSP), R5
#define Aco MOVW	76(RSP), R5
#define Acp MOVW	80(RSP), R6
#define Acq MOVW	84(RSP), R1
#define Acr MOVW	84(RSP), R6
#define Acs MOVW	88(RSP), R13
#define Act MOVW	R4, R4
#define Acu MOVW	l0+8(FP), R10
#define Acv MOVWU	R4, R5
#define Acw ADD	$1, R23, R21
#define Acx ADD	$4, R5, R5
#define Acy ADD	R11, R11, R11
#define Acz ADD	R6, R8, R6
#define Ad MOVD	Ty3(SB), R2
#define Ad0 MOVW	(R6)(R14), R14
#define Ad1 MOVW	(R6)(R5), R5
#define Ad2 MOVW	100(RSP), R8
#define Ad3 MOVW	104(RSP), R9
#define Ad4 MOVW	108(RSP), R2
#define Ad5 MOVW	108(RSP), R7
#define Ad6 MOVW	108(RSP), R8
#define Ad7 MOVW	116(RSP), R11
#define Ad8 MOVW	116(RSP), R8
#define Ad9 MOVW	128(RSP), R4
#define AdA MOVD	R1, R10
#define AdB MOVD	R1, R7
#define AdC MOVD	R10, R12
#define AdD MOVD	R17, R0
#define AdE MOVD	R19, R1
#define AdF MOVD	R21, R1
#define AdG MOVD	R22, R0
#define AdH MOVD	R3, 112(RSP)
#define AdI MOVD	R4, 120(RSP)
#define AdJ MOVD	R7, R12
#define AdK MOVD	R7, R5
#define AdL MOVD	R8, R3
#define AdM MOVD	R9, 168(R0)
#define AdN MOVD	Ty5(SB), R5
#define AdO MOVD	ZR, (R4)(R5)
#define AdP MOVD	ZR, R19
#define AdQ MOVD	ZR, R20
#define AdR MOVD	m+0(FP), R1
#define AdS MOVD	·_consts+64(SB), R6
#define AdT MOVHU	(R6)(R19), R19
#define AdU MOVW	(R3)(R6), R6
#define AdV MOVW	(R4)(R6), R6
#define AdW MOVW	(R4)(R7), R8
#define AdX MOVW	(R5)(R21), R5
#define AdY MOVW	(R5)(R4), R4
#define AdZ MOVW	(R5)(R6), R6
#define Ada MOVD	$1, R10
#define Adb MOVD	$1, R26
#define Adc MOVD	$65534, R23
#define Add MOVD	104(RSP), R9
#define Ade MOVD	136(RSP), R7
#define Adf MOVD	144(RSP), R11
#define Adg MOVD	144(RSP), R9
#define Adh MOVD	160(RSP), R6
#define Adi MOVD	168(RSP), R3
#define Adj MOVD	168(RSP), R8
#define Adk MOVD	176(RSP), R2
#define Adl MOVD	176(RSP), R7
#define Adm MOVD	200(RSP), R3
#define Adn MOVD	200(RSP), R7
#define Ado MOVD	200(RSP), R9
#define Adp MOVD	224(RSP), R6
#define Adq MOVD	232(RSP), R6
#define Adr MOVD	232(RSP), R8
#define Ads MOVD	240(RSP), R4
#define Adt MOVD	256(RSP), R7
#define Adu MOVD	264(RSP), R5
#define Adv MOVD	264(RSP), R8
#define Adw MOVD	272(RSP), R10
#define Adx MOVD	352(RSP), R24
#define Ady MOVD	408(RSP), R8
#define Adz MOVD	496(RSP), R7
#define Ae MOVD	R3, R0
#define Ae0 BLS	ba
#define Ae1 BNE	a5
#define Ae2 BNE	ac
#define Ae3 BNE	ah
#define Ae4 BNE	aj
#define Ae5 BNE	al
#define Ae6 BNE	an
#define Ae7 BNE	ba
#define Ae8 BNE	bb
#define Ae9 BNE	bd
#define AeA ADD	$15, R1, R7
#define AeB ADD	$4, R2, R6
#define AeC ADD	$4, R4, R4
#define AeD ADD	$4, R7, R7
#define AeE ADD	$8, R2, R5
#define AeF AND	$1, R6, R5
#define AeG AND	$3, R7, R7
#define AeH BEQ	ac
#define AeI BEQ	ad
#define AeJ BEQ	ae
#define AeK BEQ	ap
#define AeL BEQ	aw
#define AeM BEQ	br
#define AeN BEQ	bt
#define AeO BHI	ab
#define AeP BHS	ay
#define AeQ BHS	b0
#define AeR BHS	b6
#define AeS BHS	bc
#define AeT BHS	bf
#define AeU BHS	bi
#define AeV BHS	bm
#define AeW BHS	bq
#define AeX BHS	bs
#define AeY BHS	by
#define AeZ BLO	ac
#define Aea MOVW	148(RSP), R8
#define Aeb MOVW	152(RSP), R9
#define Aec MOVW	168(RSP), R12
#define Aed MOVW	84(RSP), R0
#define Aee MOVW	84(RSP), R9
#define Aef MOVW	88(RSP), R3
#define Aeg MOVW	88(RSP), R7
#define Aeh MOVW	92(RSP), R8
#define Aei MOVW	R2, l1+12(FP)
#define Aej MOVW	R3, R4
#define Aek MOVW	R3, l2+16(FP)
#define Ael MOVW	R7, (R3)(R5)
#define Aem MOVW	R8, 84(RSP)
#define Aen MOVW	R8, 88(RSP)
#define Aeo MOVW	l0+8(FP), R3
#define Aep MOVW	l1+12(FP), R7
#define Aeq MOVWU	R1, R3
#define Aer SUB	$1, R1, R2
#define Aes SUB	$1, R11, R11
#define Aet SUB	$1, R3, R2
#define Aeu SUB	$48, R5, R5
#define Aev TBZ	$63, R5, a0
#define Aew ADD	$1, R10, R11
#define Aex ADD	$1, R7, R8
#define Aey ADD	$12, R1, R5
#define Aez ADD	$12, R2, R3
#define Af MOVD R0, 8(RSP)
#define Af0 MOVD	192(RSP), R10
#define Af1 MOVD	192(RSP), R8
#define Af2 MOVD	240(RSP), R9
#define Af3 MOVD	288(RSP), R4
#define Af4 MOVD	32(R2), R5
#define Af5 MOVD	32(R3), R5
#define Af6 MOVD	344(RSP), R16
#define Af7 MOVD	344(RSP), R5
#define Af8 MOVD	384(RSP), R10
#define Af9 MOVD	416(RSP), R7
#define AfA MOVBU	(R3)(R4), R4
#define AfB MOVBU	(R3)(R4), R5
#define AfC MOVBU	(R4)(R3), R3
#define AfD MOVBU	71(RSP), R6
#define AfE MOVD	$1, R16
#define AfF MOVD	$1, R21
#define AfG MOVD	$131071, R6
#define AfH MOVD	$196606, R6
#define AfI MOVD	$2, R0
#define AfJ MOVD	$2, R9
#define AfK MOVD	$3, R0
#define AfL MOVD	$48, R2
#define AfM MOVD	$8, R9
#define AfN MOVD	$92, R19
#define AfO MOVD	(R3)(R4), R3
#define AfP MOVD	(R5)(R8), R8
#define AfQ MOVD	128(RSP), R5
#define AfR MOVD	144(RSP), R3
#define AfS MOVD	144(RSP), R7
#define AfT MOVD	152(RSP), R6
#define AfU MOVD	160(RSP), R14
#define AfV MOVD	160(RSP), R3
#define AfW MOVD	168(RSP), R13
#define AfX MOVD	168(RSP), R7
#define AfY MOVD	176(RSP), R10
#define AfZ MOVD	184(RSP), R11
#define Afa BNE	bf
#define Afb BNE	bl
#define Afc BNE	bv
#define Afd BNE	c2
#define Afe BNE	c3
#define Aff CALL Fn189(SB)
#define Afg CBNZW	R8, a1
#define Afh CMP	R11, R5
#define Afi CMP	R8, R5
#define Afj CMPW	$1, R1
#define Afk CMPW	$2, R10
#define Afl CMPW	$2, R9
#define Afm CMPW	$3, R6
#define Afn CMPW	$3, R8
#define Afo CMPW	$8, R6
#define Afp CMPW	R10, R11
#define Afq CMPW	R24, R25
#define Afr CMPW	R6, R3
#define Afs CSET	EQ, R10
#define Aft CSET	EQ, R7
#define Afu CSET	NE, R12
#define Afv JMP	co
#define Afw LDP	(R7), (R7, R26)
#define Afx LDP	40(R0), (R4, R11)
#define Afy LSR	R7, R6, R6
#define Afz MOVB	R1, (R3)(R5)
#define Ag MOVW	l0+8(FP), R1
#define Ag0 MOVW	R9, (R6)(R8)
#define Ag1 MOVWU	R1, R10
#define Ag2 MOVWU	R1, R8
#define Ag3 MOVWU	R3, R1
#define Ag4 MOVWU	R5, R6
#define Ag5 MOVWU	R9, R10
#define Ag6 STPW (R5, R6), 32(RSP)
#define Ag7 SUB	$1, R13, R13
#define Ag8 SUB	$1, R5, R3
#define Ag9 SUB	R7, R6, R6
#define AgA MOVW	(R4)(R5), R5
#define AgB MOVW	(R4)(R8), R4
#define AgC MOVW	(R5)(R11), R5
#define AgD MOVW	(R5)(R2), R2
#define AgE MOVW	(R5)(R3), R5
#define AgF MOVW	(R5)(R6), R5
#define AgG MOVW	(R6)(R16), R16
#define AgH MOVW	(R6)(R8), R9
#define AgI MOVW	(R7)(R4), R4
#define AgJ MOVW	100(RSP), R1
#define AgK MOVW	100(RSP), R4
#define AgL MOVW	108(RSP), R30
#define AgM MOVW	120(RSP), R7
#define AgN MOVW	132(RSP), R5
#define AgO MOVW	168(RSP), R1
#define AgP MOVW	188(RSP), R9
#define AgQ MOVW	64(R0), R8
#define AgR MOVW	64(RSP), R4
#define AgS MOVW	68(RSP), R4
#define AgT MOVW	72(RSP), R9
#define AgU MOVW	88(RSP), R15
#define AgV MOVW	96(RSP), R7
#define AgW MOVW	96(RSP), R9
#define AgX MOVW	R0, 80(RSP)
#define AgY MOVW	R5, 64(R0)
#define AgZ MOVW	R8, (R5)(R6)
#define Aga MOVD	R1, 168(R0)
#define Agb MOVD	R11, R13
#define Agc MOVD	R11, R4
#define Agd MOVD	R2, R9
#define Age MOVD	R24, R1
#define Agf MOVD	R3, 144(RSP)
#define Agg MOVD	R5, R10
#define Agh MOVD	R6, 120(RSP)
#define Agi MOVD	R6, R11
#define Agj MOVD	R6, R9
#define Agk MOVD	R7, 128(RSP)
#define Agl MOVD	R8, 168(R0)
#define Agm MOVD	ZR, (R7)(R1)
#define Agn MOVD	·_consts+48(SB), R7
#define Ago MOVD	·_consts+8(SB), R1
#define Agp MOVH	R4, (R2)(R1)
#define Agq MOVHU	(R3)(R7), R8
#define Agr MOVHU	(R4)(R12), R12
#define Ags MOVHU	(R6)(R10), R10
#define Agt MOVHU	(R6)(R16), R16
#define Agu MOVW	(R2)(R3), R3
#define Agv MOVW	(R3)(R9), R3
#define Agw MOVW	(R4)(R17), R17
#define Agx MOVW	(R4)(R2), R2
#define Agy MOVW	(R4)(R3), R3
#define Agz MOVW	(R4)(R5), R3
#define Ah CALL	(R3)
#define Ah0 MOVBU	(R6)(R10), R10
#define Ah1 MOVBU	(R6)(R7), R7
#define Ah2 MOVBU	R9, R10
#define Ah3 MOVD	$1, R15
#define Ah4 MOVD	$2, R2
#define Ah5 MOVD	$255, R1
#define Ah6 MOVD	$610, R22
#define Ah7 MOVD	$64, R19
#define Ah8 MOVD	$64, R21
#define Ah9 MOVD	$64, R26
#define AhA CMPW	$0, R12
#define AhB CMPW	$0, R2
#define AhC CMPW	$0, R5
#define AhD CMPW	$0, R6
#define AhE CMPW	$0, R8
#define AhF CMPW	$124, R7
#define AhG CMPW	$2, R6
#define AhH CMPW	$8, R3
#define AhI CMPW	$9, R8
#define AhJ CMPW	$9, R9
#define AhK CMPW	R12, R13
#define AhL CMPW	R8, R11
#define AhM CMPW	R9, R10
#define AhN CSET	EQ, R5
#define AhO JMP (R27)
#define AhP LDP	40(R0), (R6, R10)
#define AhQ LDP	40(R3), (R5, R7)
#define AhR LSL	R15, R21, R15
#define AhS MOVB	R4, (R2)(R1)
#define AhT MOVBU	(R2)(R1), R1
#define AhU MOVBU	(R2)(R1), R4
#define AhV MOVBU	(R3)(R9), R10
#define AhW MOVBU	(R3)(R9), R9
#define AhX MOVBU	(R5)(R6), R7
#define AhY MOVBU	(R5)(R7), R8
#define AhZ MOVBU	(R5)(R9), R9
#define Aha UBFIZ	$6, R7, $31, R8
#define Ahb ADD	$1, R2, R2
#define Ahc ADD	$1, R21, R21
#define Ahd ADD	$1, R4, R4
#define Ahe ADD	$1, R6, R7
#define Ahf ADD	$1, R9, R1
#define Ahg ADD	$12, R1, R7
#define Ahh ADD	$24, R1, R5
#define Ahi ADD	$32, R13, R13
#define Ahj ADD	$32, R15, R15
#define Ahk ADD	$32, R17, R17
#define Ahl ADD	$32, R23, R23
#define Ahm ADD	$8, R1, R3
#define Ahn ADD	$8, R2, R8
#define Aho ADD	$8, R4, R4
#define Ahp ADD	R21, R24, R21
#define Ahq ADD	R5<<4, R7, R5
#define Ahr ADD	R8<<4, R7, R7
#define Ahs AND	$3, R6, R6
#define Aht AND	$7, R5, R7
#define Ahu CALL Fn23(SB)
#define Ahv CLZW	R13, R13
#define Ahw CLZW	R15, R15
#define Ahx CLZW	R17, R17
#define Ahy CLZW	R23, R23
#define Ahz CMP	R12, R3
#define Ai MOVD	(R26), R3
#define Ai0 MOVD	R7, 96(RSP)
#define Ai1 MOVD	R7, R8
#define Ai2 MOVD	ZR, (R2)(R3)
#define Ai3 MOVD	ZR, R16
#define Ai4 MOVD	m+0(FP), R5
#define Ai5 MOVD	·_consts+48(SB), R21
#define Ai6 MOVD	·_consts+56(SB), R7
#define Ai7 MOVD	·_consts+56(SB), R9
#define Ai8 MOVD R0, ret+0(FP)
#define Ai9 MOVHU	(R5)(R8), R8
#define AiA MOVD	328(RSP), R14
#define AiB MOVD	344(RSP), R9
#define AiC MOVD	432(RSP), R30
#define AiD MOVD	440(RSP), R6
#define AiE MOVD	88(RSP), R4
#define AiF MOVD	96(RSP), R10
#define AiG MOVD	R0, R10
#define AiH MOVD	R1, R11
#define AiI MOVD	R1, R8
#define AiJ MOVD	R11, 168(R0)
#define AiK MOVD	R12, R1
#define AiL MOVD	R12, R3
#define AiM MOVD	R13, R7
#define AiN MOVD	R15, R1
#define AiO MOVD	R17, R19
#define AiP MOVD	R2, R15
#define AiQ MOVD	R20, R21
#define AiR MOVD	R3, 104(RSP)
#define AiS MOVD	R3, 168(R4)
#define AiT MOVD	R4, 240(RSP)
#define AiU MOVD	R4, 96(RSP)
#define AiV MOVD	R5, 112(RSP)
#define AiW MOVD	R5, 136(RSP)
#define AiX MOVD	R7, 112(RSP)
#define AiY MOVD	R7, 120(RSP)
#define AiZ MOVD	R7, 168(R4)
#define Aia MOVD	$8, R13
#define Aib MOVD	$8, R22
#define Aic MOVD	(R4)(R6), R6
#define Aid MOVD	(R9)(R2), R2
#define Aie MOVD	104(RSP), R7
#define Aif MOVD	112(RSP), R3
#define Aig MOVD	144(RSP), R10
#define Aih MOVD	152(RSP), R7
#define Aii MOVD	168(R0), R10
#define Aij MOVD	168(R2), R6
#define Aik MOVD	168(R3), R1
#define Ail MOVD	176(RSP), R3
#define Aim MOVD	184(RSP), R19
#define Ain MOVD	184(RSP), R2
#define Aio MOVD	192(RSP), R15
#define Aip MOVD	192(RSP), R2
#define Aiq MOVD	200(RSP), R5
#define Air MOVD	208(RSP), R4
#define Ais MOVD	216(RSP), R6
#define Ait MOVD	224(RSP), R13
#define Aiu MOVD	224(RSP), R4
#define Aiv MOVD	240(RSP), R10
#define Aiw MOVD	248(RSP), R9
#define Aix MOVD	264(RSP), R7
#define Aiy MOVD	280(RSP), R9
#define Aiz MOVD	288(RSP), R5
#define Aj CALL Hp0(SB)
#define Aj0 MOVW	R1, 92(RSP)
#define Aj1 MOVW	R21, (R5)(R8)
#define Aj2 MOVW	R4, 100(RSP)
#define Aj3 MOVW	R5, (R3)(R1)
#define Aj4 MOVW	R5, (R4)(R1)
#define Aj5 MOVW	R5, 80(RSP)
#define Aj6 MOVW	R6, (R3)(R7)
#define Aj7 MOVW	R6, (R4)(R5)
#define Aj8 MOVW	R7, (R4)(R5)
#define Aj9 MOVW	R7, 76(RSP)
#define AjA MOVW	136(RSP), R7
#define AjB MOVW	140(RSP), R1
#define AjC MOVW	140(RSP), R8
#define AjD MOVW	144(RSP), R11
#define AjE MOVW	160(RSP), R4
#define AjF MOVW	164(RSP), R13
#define AjG MOVW	164(RSP), R16
#define AjH MOVW	168(RSP), R7
#define AjI MOVW	176(RSP), R11
#define AjJ MOVW	180(RSP), R8
#define AjK MOVW	188(RSP), R17
#define AjL MOVW	232(RSP), R15
#define AjM MOVW	252(RSP), R3
#define AjN MOVW	336(RSP), R23
#define AjO MOVW	64(R0), R7
#define AjP MOVW	68(RSP), R21
#define AjQ MOVW	72(RSP), R8
#define AjR MOVW	76(RSP), R1
#define AjS MOVW	80(RSP), R13
#define AjT MOVW	84(RSP), R3
#define AjU MOVW	84(RSP), R5
#define AjV MOVW	88(RSP), R10
#define AjW MOVW	88(RSP), R12
#define AjX MOVW	88(RSP), R5
#define AjY MOVW	88(RSP), R6
#define AjZ MOVW	92(RSP), R11
#define Aja MOVW	(R2)(R4), R4
#define Ajb MOVW	(R3)(R10), R3
#define Ajc MOVW	(R3)(R5), R4
#define Ajd MOVW	(R4)(R10), R10
#define Aje MOVW	(R4)(R19), R19
#define Ajf MOVW	(R4)(R9), R4
#define Ajg MOVW	(R5)(R10), R11
#define Ajh MOVW	(R5)(R10), R5
#define Aji MOVW	(R5)(R3), R7
#define Ajj MOVW	(R6)(R20), R20
#define Ajk MOVW	(R6)(R7), R9
#define Ajl MOVW	(R6)(R9), R6
#define Ajm MOVW	(R7)(R12), R12
#define Ajn MOVW	(R7)(R21), R21
#define Ajo MOVW	(R7)(R24), R24
#define Ajp MOVW	(R7)(R3), R3
#define Ajq MOVW	100(RSP), R5
#define Ajr MOVW	108(RSP), R21
#define Ajs MOVW	112(RSP), R21
#define Ajt MOVW	112(RSP), R4
#define Aju MOVW	124(RSP), R9
#define Ajv MOVW	128(RSP), R0
#define Ajw MOVW	128(RSP), R14
#define Ajx MOVW	128(RSP), R7
#define Ajy MOVW	132(RSP), R16
#define Ajz MOVW	132(RSP), R8
#define Ak MOVD 24(RSP), R0
#define Ak0 CBZW	R3, aa
#define Ak1 CMP	R12, R5
#define Ak2 CMP	R13, R6
#define Ak3 CMP	R8, R7
#define Ak4 CMPW	$10, R6
#define Ak5 CMPW	$10, R7
#define Ak6 CMPW	$110, R2
#define Ak7 CMPW	$123, R4
#define Ak8 CMPW	$2, R8
#define Ak9 CMPW	$3, R9
#define AkA ADD	$1, R8, R6
#define AkB ADD	$12, R2, R5
#define AkC ADD	$16, R0, R1
#define AkD ADD	$16, R1, R10
#define AkE ADD	$2, R2, R2
#define AkF ADD	$4, R1, R6
#define AkG ADD	$4, R2, R1
#define AkH ADD	$4, R22, R23
#define AkI ADD	$4, R8, R8
#define AkJ ADD	$6, R3, R3
#define AkK ADD	$8, R1, R1
#define AkL ADD	$8, R1, R10
#define AkM ADD	$8, R1, R5
#define AkN ADD	$8, R1, R8
#define AkO ADD	$8, R8, R9
#define AkP ADD	R10, R10, R10
#define AkQ ADD	R22, R22, R22
#define AkR ADD	R6, R9, R11
#define AkS ADD	R7, R9, R7
#define AkT ADD	R9, R4, R4
#define AkU AND	$31, R11, R11
#define AkV AND	$31, R13, R13
#define AkW CALL Fn424(SB)
#define AkX CALL ·Fn259(SB)
#define AkY CBNZW	R0, a3
#define AkZ CBNZW	R8, a8
#define Aka MOVW	R8, (R4)(R5)
#define Akb MOVW	R9, 64(R0)
#define Akc MOVW	R9, 72(RSP)
#define Akd MOVW	R9, 76(RSP)
#define Ake MOVW	ZR, (R2)(R5)
#define Akf MOVW	l0+8(FP), R21
#define Akg MOVW	l2+16(FP), R12
#define Akh MOVW l4+24(FP), R5
#define Aki MOVWU	R2, R3
#define Akj MOVWU	R2, R7
#define Akk SUB	$1, R15, R15
#define Akl SUB	$1, R17, R17
#define Akm SUB	$1, R2, R2
#define Akn SUB	$1, R23, R23
#define Ako SUB	$1, R3, R1
#define Akp SUB	$1, R7, R1
#define Akq SUB	$1, R8, R4
#define Akr SUB	$1, R9, R6
#define Aks SUB	$16, R6, R7
#define Akt SUB	$48, R6, R7
#define Aku SUB	R15, R19, R15
#define Akv SUB	R17, R21, R17
#define Akw SUB	R23, R26, R23
#define Akx TBZ	$63, R6, a0
#define Aky ADD	$1, R25, R25
#define Akz ADD	$1, R7, R9
#define Al STP (R0, R1), 8(RSP)
#define Al0 MOVD	192(RSP), R13
#define Al1 MOVD	192(RSP), R6
#define Al2 MOVD	192(RSP), R7
#define Al3 MOVD	200(RSP), R12
#define Al4 MOVD	200(RSP), R19
#define Al5 MOVD	200(RSP), R6
#define Al6 MOVD	208(RSP), R2
#define Al7 MOVD	208(RSP), R23
#define Al8 MOVD	216(RSP), R5
#define Al9 MOVD	216(RSP), R8
#define AlA LSL	R4, R5, R4
#define AlB MOVB	R7, (R3)(R5)
#define AlC MOVB	ZR, (R5)(R7)
#define AlD MOVBU	(R3)(R10), R10
#define AlE MOVBU	(R3)(R5), R5
#define AlF MOVBU	(R3)(R6), R7
#define AlG MOVBU	(R3)(R7), R8
#define AlH MOVBU	(R5)(R14), R14
#define AlI MOVD	$-1, R23
#define AlJ MOVD	$-1, R3
#define AlK MOVD	$1, R14
#define AlL MOVD	$10, R22
#define AlM MOVD	$4, R0
#define AlN MOVD	$65533, R3
#define AlO MOVD	$8, R10
#define AlP MOVD	$8, R19
#define AlQ MOVD	(R4)(R5), R5
#define AlR MOVD	(R7)(R4), R4
#define AlS MOVD	104(RSP), R8
#define AlT MOVD	112(RSP), R10
#define AlU MOVD	112(RSP), R11
#define AlV MOVD	120(RSP), R10
#define AlW MOVD	128(RSP), R8
#define AlX MOVD	136(RSP), R4
#define AlY MOVD	160(RSP), R5
#define AlZ MOVD	176(RSP), R14
#define Ala CMPW	$32, R1
#define Alb CMPW	$32, R5
#define Alc CMPW	$34, R7
#define Ald CMPW	$4, R1
#define Ale CMPW	$4, R8
#define Alf CMPW	$43, R5
#define Alg CMPW	$8, R11
#define Alh CMPW	$8, R8
#define Ali CMPW	$9, R1
#define Alj CMPW	$95, R6
#define Alk CMPW	$96, R5
#define All CMPW	R11, R12
#define Alm CMPW	R12, R2
#define Aln CMPW	R13, R12
#define Alo CMPW	R13, R20
#define Alp CMPW	R19, R20
#define Alq CMPW	R4, R6
#define Alr CMPW	R5, R4
#define Als CMPW	R6, R11
#define Alt CMPW	R9, R8
#define Alu CSET	NE, R4
#define Alv LDP	40(R0), (R3, R5)
#define Alw LDP	40(R0), (R3, R9)
#define Alx LDP	40(R0), (R4, R12)
#define Aly LDP	40(R0), (R5, R8)
#define Alz LDP	40(R2), (R4, R9)
#define Am MOVW	l1+12(FP), R1
#define Am0 MOVH	R2, (R5)(R1)
#define Am1 MOVHU	(R4)(R8), R8
#define Am2 MOVHU	(R5)(R10), R10
#define Am3 MOVHU	(R5)(R15), R15
#define Am4 MOVHU	(R5)(R19), R19
#define Am5 MOVHU	(R5)(R20), R20
#define Am6 MOVHU	78(RSP), R8
#define Am7 MOVW	(R3)(R10), R11
#define Am8 MOVW	(R3)(R13), R13
#define Am9 MOVW	(R3)(R14), R14
#define AmA MOVD	R5, 168(R7)
#define AmB MOVD	R5, 176(RSP)
#define AmC MOVD	R5, 96(RSP)
#define AmD MOVD	R6, 112(RSP)
#define AmE MOVD	R6, 144(RSP)
#define AmF MOVD	R6, 168(R4)
#define AmG MOVD	R6, 224(RSP)
#define AmH MOVD	R6, 248(RSP)
#define AmI MOVD	R6, 264(RSP)
#define AmJ MOVD	R6, 272(RSP)
#define AmK MOVD	R6, R8
#define AmL MOVD	R7, 168(R2)
#define AmM MOVD	R7, R9
#define AmN MOVD	R8, 112(RSP)
#define AmO MOVD	R8, 120(RSP)
#define AmP MOVD	R8, R0
#define AmQ MOVD	R8, R5
#define AmR MOVD	R9, 112(RSP)
#define AmS MOVD	R9, R10
#define AmT MOVD	R9, R3
#define AmU MOVD	R9, R5
#define AmV MOVD	Ty2(SB), R3
#define AmW MOVD	Ty5(SB), R3
#define AmX MOVD	·_consts+48(SB), R9
#define AmY MOVD	·_consts+56(SB), R21
#define AmZ MOVD	·_consts+64(SB), R3
#define Ama MOVD	232(RSP), R12
#define Amb MOVD	240(RSP), R7
#define Amc MOVD	264(RSP), R4
#define Amd MOVD	272(RSP), R4
#define Ame MOVD	272(RSP), R6
#define Amf MOVD	280(RSP), R4
#define Amg MOVD	296(RSP), R7
#define Amh MOVD	352(RSP), R23
#define Ami MOVD	360(RSP), R22
#define Amj MOVD	368(RSP), R21
#define Amk MOVD	448(RSP), R6
#define Aml MOVD	472(RSP), R25
#define Amm MOVD	R0, R24
#define Amn MOVD	R10, 208(RSP)
#define Amo MOVD	R10, 256(RSP)
#define Amp MOVD	R10, R9
#define Amq MOVD	R11, R2
#define Amr MOVD	R14, R1
#define Ams MOVD	R16, R0
#define Amt MOVD	R3, 160(RSP)
#define Amu MOVD	R3, 192(RSP)
#define Amv MOVD	R3, R10
#define Amw MOVD	R4, 224(RSP)
#define Amx MOVD	R4, R11
#define Amy MOVD	R5, 144(RSP)
#define Amz MOVD	R5, 152(RSP)
#define An STPW (R1, R2), 16(RSP)
#define An0 MOVW	R5, 76(RSP)
#define An1 MOVW	R5, 92(RSP)
#define An2 MOVW	R5, R4
#define An3 MOVW	R7, (R4)(R8)
#define An4 MOVW	R7, (R4)(R9)
#define An5 MOVW	R8, (R3)(R7)
#define An6 MOVW	R8, (R5)(R7)
#define An7 MOVW	R9, (R4)(R5)
#define An8 MOVW	R9, 80(RSP)
#define An9 MOVW	R9, 84(RSP)
#define AnA MOVW	152(RSP), R7
#define AnB MOVW	164(RSP), R12
#define AnC MOVW	168(RSP), R10
#define AnD MOVW	228(RSP), R0
#define AnE MOVW	256(RSP), R1
#define AnF MOVW	260(RSP), R6
#define AnG MOVW	264(RSP), R2
#define AnH MOVW	272(RSP), R7
#define AnI MOVW	308(RSP), R9
#define AnJ MOVW	64(R0), R5
#define AnK MOVW	72(RSP), R14
#define AnL MOVW	76(RSP), R6
#define AnM MOVW	80(RSP), R11
#define AnN MOVW	80(RSP), R12
#define AnO MOVW	84(RSP), R13
#define AnP MOVW	88(RSP), R4
#define AnQ MOVW	92(RSP), R3
#define AnR MOVW	96(RSP), R10
#define AnS MOVW	96(RSP), R14
#define AnT MOVW	96(RSP), R15
#define AnU MOVW	96(RSP), R8
#define AnV MOVW	R0, 84(RSP)
#define AnW MOVW	R11, 80(RSP)
#define AnX MOVW	R23, (R5)(R6)
#define AnY MOVW	R24, (R5)(R12)
#define AnZ MOVW	R4, 64(R0)
#define Ana MOVW	(R3)(R2), R2
#define Anb MOVW	(R3)(R5), R7
#define Anc MOVW	(R4)(R1), R1
#define And MOVW	(R4)(R21), R21
#define Ane MOVW	(R5)(R3), R6
#define Anf MOVW	(R5)(R4), R7
#define Ang MOVW	(R5)(R8), R5
#define Anh MOVW	(R6)(R19), R25
#define Ani MOVW	(R6)(R22), R22
#define Anj MOVW	(R6)(R30), R30
#define Ank MOVW	(R7)(R16), R16
#define Anl MOVW	(R7)(R22), R22
#define Anm MOVW	104(RSP), R7
#define Ann MOVW	108(RSP), R0
#define Ano MOVW	112(RSP), R10
#define Anp MOVW	112(RSP), R7
#define Anq MOVW	112(RSP), R8
#define Anr MOVW	116(RSP), R16
#define Ans MOVW	116(RSP), R4
#define Ant MOVW	116(RSP), R9
#define Anu MOVW	120(RSP), R11
#define Anv MOVW	136(RSP), R5
#define Anw MOVW	136(RSP), R6
#define Anx MOVW	136(RSP), R8
#define Any MOVW	140(RSP), R7
#define Anz MOVW	144(RSP), R4
#define Ao MOVWU	R6, R6
#define Ao0 ADD	$8, R1, R7
#define Ao1 ADD	$8, R1, R9
#define Ao2 ADD	$8, R2, R4
#define Ao3 ADD	R10, R9, R5
#define Ao4 ADD	R10, R9, R9
#define Ao5 ADD	R13, R14, R14
#define Ao6 ADD	R19<<1, R19, R19
#define Ao7 ADD	R23, R24, R21
#define Ao8 ADD	R3<<4, R11, R3
#define Ao9 ADD	R5, R6, R2
#define AoA ADD	$15, R1, R5
#define AoB ADD	$16, R1, R9
#define AoC ADD	$16, R2, R3
#define AoD ADD	$24, R1, R7
#define AoE ADD	$24, R2, R3
#define AoF ADD	$24, R5, R6
#define AoG ADD	$32, R1, R2
#define AoH ADD	$32, R16, R16
#define AoI ADD	$32, R20, R20
#define AoJ ADD	$32, R5, R5
#define AoK ADD	$32, R7, R7
#define AoL ADD	$32, R9, R9
#define AoM ADD	$36, R19, R20
#define AoN ADD	$4, R1, R5
#define AoO ADD	$4, R1, R7
#define AoP ADD	$4, R14, R15
#define AoQ ADD	$4, R17, R19
#define AoR ADD	$4, R2, R5
#define AoS ADD	$4, R20, R21
#define AoT ADD	$4, R6, R6
#define AoU ADD	$40, R4, R5
#define AoV ADD	$40, R5, R6
#define AoW ADD	$44, R1, R7
#define AoX ADD	$44, R24, R19
#define AoY ADD	$48, R5, R7
#define AoZ ADD	$7, R3, R3
#define Aoa MOVW	R9, 88(RSP)
#define Aob MOVW	ZR, (R5)(R6)
#define Aoc MOVW	l2+16(FP), R4
#define Aod MOVW	l5+28(FP), R13
#define Aoe MOVW R4, 40(RSP)
#define Aof MOVWU	R1, R5
#define Aog MOVWU	R1, R6
#define Aoh MOVWU	R2, R5
#define Aoi MOVWU	R3, R8
#define Aoj MOVWU	R7, R8
#define Aok STP (R2, R3), 24(RSP)
#define Aol SUB	$1, R1, R8
#define Aom SUB	$1, R10, R10
#define Aon SUB	$1, R6, R2
#define Aoo SUB	$10, R5, R5
#define Aop SUB	$8, R7, R8
#define Aoq SUB	$9, R5, R6
#define Aor ADD	$1, R13, R13
#define Aos ADD	$1, R13, R14
#define Aot ADD	$1, R24, R24
#define Aou ADD	$1, R3, R6
#define Aov ADD	$1, R6, R8
#define Aow ADD	$1, R9, R5
#define Aox ADD	$1, R9, R6
#define Aoy ADD	$12, R1, R10
#define Aoz ADD	$12, R2, R6
#define Ap LDP	(R3), (R3, R26)
#define Ap0 CMPW	$6, R1
#define Ap1 CMPW	$6, R7
#define Ap2 CMPW	$63, R5
#define Ap3 CMPW	$78, R2
#define Ap4 CMPW	$8, R21
#define Ap5 CMPW	R10, R16
#define Ap6 CMPW	R12, R17
#define Ap7 CMPW	R12, R4
#define Ap8 CMPW	R13, R14
#define Ap9 CMPW	R13, R15
#define ApA CBNZW	R7, b3
#define ApB CBZW	R10, ao
#define ApC CLZW	R16, R16
#define ApD CLZW	R20, R20
#define ApE CLZW	R5, R5
#define ApF CLZW	R7, R7
#define ApG CLZW	R9, R9
#define ApH CMP	$0, R2
#define ApI CMP	$0, R4
#define ApJ CMP	R1, R6
#define ApK CMP	R11, R6
#define ApL CMP	R9, R6
#define ApM CMP	R9, R7
#define ApN CMPW	$0, R10
#define ApO CMPW	$0, R11
#define ApP CMPW	$0, R4
#define ApQ CMPW	$0, R7
#define ApR CMPW	$0, R9
#define ApS CMPW	$1, R26
#define ApT CMPW	$15, R5
#define ApU CMPW	$2, R1
#define ApV CMPW	$2, R11
#define ApW CMPW	$32, R4
#define ApX CMPW	$32, R6
#define ApY CMPW	$4, R6
#define ApZ CMPW	$46, R5
#define Apa ADD	R5<<4, R9, R5
#define Apb ADD	R6>>8, R8, R6
#define Apc ADD	R7, R1, R7
#define Apd ADD	R7<<4, R3, R3
#define Ape ADD	R8, R9, R8
#define Apf AND	$-8, R3, R4
#define Apg AND	$127, R5, R4
#define Aph AND	$3, R11, R11
#define Api AND	$3, R8, R8
#define Apj AND	$4294967288, R3, R2
#define Apk CALL Fn15(SB)
#define Apl CALL Fn168(SB)
#define Apm CALL Fn195(SB)
#define Apn CALL Fn205(SB)
#define Apo CALL Fn248(SB)
#define App CALL Fn27(SB)
#define Apq CALL Fn342(SB)
#define Apr CALL ·Fn106(SB)
#define Aps CALL ·Fn327(SB)
#define Apt CALL ·Fn403(SB)
#define Apu CBNZW	R0, ag
#define Apv CBNZW	R0, b4
#define Apw CBNZW	R2, bc
#define Apx CBNZW	R3, a2
#define Apy CBNZW	R5, ck
#define Apz CBNZW	R6, a1
#define Aq MOVW	l1+12(FP), R2
#define Aq0 MOVD	$6371920, R7
#define Aq1 MOVD	$64, R23
#define Aq2 MOVD	$65534, R22
#define Aq3 MOVD	$8, R4
#define Aq4 MOVD	$8, R5
#define Aq5 MOVD	(R3)(R6), R6
#define Aq6 MOVD	(R5)(R12), R12
#define Aq7 MOVD	(R5)(R3), R3
#define Aq8 MOVD	(R5)(R6), R3
#define Aq9 MOVD	(R6)(R3), R3
#define AqA LSL	$5, R6, R3
#define AqB LSL	R17, R24, R17
#define AqC LSL	R23, R17, R23
#define AqD LSL	R5, R6, R5
#define AqE MOVB	R1, (R3)(R8)
#define AqF MOVB	R5, (R3)(R4)
#define AqG MOVB	R5, (R4)(R11)
#define AqH MOVBU	(R3)(R13), R13
#define AqI MOVBU	(R3)(R5), R7
#define AqJ MOVBU	(R3)(R5), R8
#define AqK MOVBU	(R3)(R6), R8
#define AqL MOVBU	(R4)(R7), R7
#define AqM MOVBU	(R4)(R9), R9
#define AqN MOVBU	R6, R6
#define AqO MOVBU	R9, R9
#define AqP MOVD	$-1, R1
#define AqQ MOVD	$-1, R24
#define AqR MOVD	$1, R23
#define AqS MOVD	$2, R11
#define AqT MOVD	$2, R5
#define AqU MOVD	$22107124, R21
#define AqV MOVD	$4, R3
#define AqW MOVD	$4, R4
#define AqX MOVD	$4, R5
#define AqY MOVD	$40, R1
#define AqZ MOVD	$55136, R13
#define Aqa CMPW	R17, R2
#define Aqb CMPW	R20, R22
#define Aqc CMPW	R22, R23
#define Aqd CMPW	R30, R25
#define Aqe CMPW	R4, R19
#define Aqf CMPW	R4, R7
#define Aqg CMPW	R5, R10
#define Aqh CMPW	R6, R7
#define Aqi CMPW	R7, R8
#define Aqj CMPW	R8, R3
#define Aqk CMPW	R9, R17
#define Aql CSEL	EQ, R6, R7, R6
#define Aqm CSEL	HI, R21, R22, R2
#define Aqn CSEL	LO, R7, R8, R8
#define Aqo CSEL	NE, R6, R7, R6
#define Aqp CSINC	HI, R22, R23, R21
#define Aqq LDP	(R6), (R6, R26)
#define Aqr LDP	40(R0), (R3, R6)
#define Aqs LDP	40(R0), (R4, R8)
#define Aqt LDP	40(R0), (R5, R13)
#define Aqu LDP	40(R0), (R6, R8)
#define Aqv LDP	40(R2), (R4, R6)
#define Aqw LDP	40(R2), (R5, R6)
#define Aqx LDP	40(R2), (R7, R8)
#define Aqy LDP	40(R4), (R7, R8)
#define Aqz LSL	$2, R6, R2
#define Ar MOVD	ZR, R2
#define Ar0 MOVD	R10, R3
#define Ar1 MOVD	R10, R7
#define Ar2 MOVD	R11, R3
#define Ar3 MOVD	R13, R2
#define Ar4 MOVD	R14, R19
#define Ar5 MOVD	R14, R5
#define Ar6 MOVD	R15, R17
#define Ar7 MOVD	R16, 216(RSP)
#define Ar8 MOVD	R16, R20
#define Ar9 MOVD	R2, 112(RSP)
#define ArA MOVD	256(RSP), R10
#define ArB MOVD	256(RSP), R2
#define ArC MOVD	256(RSP), R5
#define ArD MOVD	272(RSP), R7
#define ArE MOVD	272(RSP), R8
#define ArF MOVD	304(RSP), R3
#define ArG MOVD	32(R0), R8
#define ArH MOVD	32(R7), R3
#define ArI MOVD	336(RSP), R5
#define ArJ MOVD	352(RSP), R11
#define ArK MOVD	368(RSP), R4
#define ArL MOVD	376(RSP), R20
#define ArM MOVD	384(RSP), R19
#define ArN MOVD	392(RSP), R10
#define ArO MOVD	416(RSP), R8
#define ArP MOVD	424(RSP), R23
#define ArQ MOVD	432(RSP), R21
#define ArR MOVD	432(RSP), R7
#define ArS MOVD	456(RSP), R2
#define ArT MOVD	480(RSP), R4
#define ArU MOVD	80(RSP), R5
#define ArV MOVD	R1, R3
#define ArW MOVD	R10, 168(R0)
#define ArX MOVD	R10, 384(RSP)
#define ArY MOVD	R10, 96(RSP)
#define ArZ MOVD	R10, R14
#define Ara MOVD	(R7)(R3), R3
#define Arb MOVD	104(RSP), R2
#define Arc MOVD	128(RSP), R2
#define Ard MOVD	128(RSP), R9
#define Are MOVD	136(RSP), R10
#define Arf MOVD	136(RSP), R12
#define Arg MOVD	144(RSP), R16
#define Arh MOVD	160(RSP), R4
#define Ari MOVD	160(RSP), R8
#define Arj MOVD	168(R0), R2
#define Ark MOVD	168(R3), R6
#define Arl MOVD	168(R7), R6
#define Arm MOVD	168(RSP), R11
#define Arn MOVD	168(RSP), R30
#define Aro MOVD	184(RSP), R14
#define Arp MOVD	184(RSP), R4
#define Arq MOVD	200(RSP), R11
#define Arr MOVD	200(RSP), R8
#define Ars MOVD	208(RSP), R11
#define Art MOVD	216(RSP), R16
#define Aru MOVD	216(RSP), R4
#define Arv MOVD	232(RSP), R4
#define Arw MOVD	232(RSP), R5
#define Arx MOVD	232(RSP), R7
#define Ary MOVD	240(RSP), R8
#define Arz MOVD	248(RSP), R23
#define As MOVWU	R5, R5
#define As0 MOVHU	(R6)(R13), R13
#define As1 MOVHU	(R6)(R19), R25
#define As2 MOVHU	(R6)(R2), R2
#define As3 MOVHU	(R6)(R22), R22
#define As4 MOVW	(R10)(R22), R22
#define As5 MOVW	(R2)(R5), R6
#define As6 MOVW	(R2)(R6), R7
#define As7 MOVW	(R3)(R1), R1
#define As8 MOVW	(R3)(R10), R10
#define As9 MOVW	(R3)(R11), R11
#define AsA MOVD	R6, 88(RSP)
#define AsB MOVD	R7, 256(RSP)
#define AsC MOVD	R7, 432(RSP)
#define AsD MOVD	R7, 88(RSP)
#define AsE MOVD	R8, (R5)(R12)
#define AsF MOVD	R8, 208(RSP)
#define AsG MOVD	R8, 288(RSP)
#define AsH MOVD	R8, 88(RSP)
#define AsI MOVD	R8, R12
#define AsJ MOVD	R8, R6
#define AsK MOVD	R8, R9
#define AsL MOVD	R9, R11
#define AsM MOVD	ZR, (R4)(R10)
#define AsN MOVD	ZR, (R6)(R10)
#define AsO MOVD	ZR, R24
#define AsP MOVD	l2+24(FP), R3
#define AsQ MOVD	l4+40(FP), R5
#define AsR MOVD	m+0(FP), R6
#define AsS MOVD	·_consts(SB), R8
#define AsT MOVD	·_consts+48(SB), R17
#define AsU MOVD	·_consts+48(SB), R3
#define AsV MOVD	·_consts+56(SB), R12
#define AsW MOVH	R19, (R6)(R20)
#define AsX MOVH	R25, (R6)(R19)
#define AsY MOVH	R6, (R3)(R4)
#define AsZ MOVHU	(R4)(R9), R9
#define Asa MOVD	R2, 128(RSP)
#define Asb MOVD	R2, 176(RSP)
#define Asc MOVD	R24, R0
#define Asd MOVD	R26, R21
#define Ase MOVD	R26, R22
#define Asf MOVD	R3, 176(RSP)
#define Asg MOVD	R3, R8
#define Ash MOVD	R30, R20
#define Asi MOVD	R4, (R7)(R9)
#define Asj MOVD	R4, 128(RSP)
#define Ask MOVD	R4, 144(RSP)
#define Asl MOVD	R4, 248(RSP)
#define Asm MOVD	R4, 280(RSP)
#define Asn MOVD	R4, R13
#define Aso MOVD	R4, R15
#define Asp MOVD	R5, 120(RSP)
#define Asq MOVD	R5, 216(RSP)
#define Asr MOVD	R5, 224(RSP)
#define Ass MOVD	R5, 232(RSP)
#define Ast MOVD	R5, 344(RSP)
#define Asu MOVD	R5, 88(RSP)
#define Asv MOVD	R5, R11
#define Asw MOVD	R6, (R7)(R8)
#define Asx MOVD	R6, 200(RSP)
#define Asy MOVD	R6, 208(RSP)
#define Asz MOVD	R6, 240(RSP)
#define At MOVD	R2, R0
#define At0 MOVW	124(RSP), R12
#define At1 MOVW	124(RSP), R6
#define At2 MOVW	128(RSP), R1
#define At3 MOVW	128(RSP), R11
#define At4 MOVW	128(RSP), R3
#define At5 MOVW	128(RSP), R5
#define At6 MOVW	132(RSP), R1
#define At7 MOVW	132(RSP), R13
#define At8 MOVW	132(RSP), R17
#define At9 MOVW	132(RSP), R4
#define AtA MOVW	(R6)(R25), R25
#define AtB MOVW	(R6)(R25), R26
#define AtC MOVW	(R6)(R26), R26
#define AtD MOVW	(R6)(R8), R11
#define AtE MOVW	(R7)(R11), R11
#define AtF MOVW	(R7)(R14), R14
#define AtG MOVW	(R9)(R2), R2
#define AtH MOVW	100(RSP), R2
#define AtI MOVW	100(RSP), R22
#define AtJ MOVW	104(RSP), R1
#define AtK MOVW	104(RSP), R2
#define AtL MOVW	104(RSP), R24
#define AtM MOVW	104(RSP), R5
#define AtN MOVW	108(RSP), R14
#define AtO MOVW	112(RSP), R3
#define AtP MOVW	112(RSP), R6
#define AtQ MOVW	112(RSP), R9
#define AtR MOVW	116(RSP), R0
#define AtS MOVW	116(RSP), R2
#define AtT MOVW	116(RSP), R5
#define AtU MOVW	120(RSP), R10
#define AtV MOVW	120(RSP), R14
#define AtW MOVW	120(RSP), R19
#define AtX MOVW	120(RSP), R5
#define AtY MOVW	120(RSP), R6
#define AtZ MOVW	124(RSP), R1
#define Ata MOVW	(R3)(R12), R3
#define Atb MOVW	(R3)(R15), R15
#define Atc MOVW	(R3)(R2), R5
#define Atd MOVW	(R3)(R4), R6
#define Ate MOVW	(R3)(R5), R1
#define Atf MOVW	(R3)(R7), R23
#define Atg MOVW	(R3)(R9), R10
#define Ath MOVW	(R4)(R10), R11
#define Ati MOVW	(R4)(R11), R11
#define Atj MOVW	(R4)(R12), R12
#define Atk MOVW	(R4)(R14), R14
#define Atl MOVW	(R4)(R16), R16
#define Atm MOVW	(R4)(R20), R20
#define Atn MOVW	(R4)(R24), R24
#define Ato MOVW	(R4)(R26), R26
#define Atp MOVW	(R4)(R3), R4
#define Atq MOVW	(R4)(R3), R5
#define Atr MOVW	(R5)(R1), R1
#define Ats MOVW	(R5)(R10), R10
#define Att MOVW	(R5)(R11), R12
#define Atu MOVW	(R5)(R17), R17
#define Atv MOVW	(R5)(R9), R21
#define Atw MOVW	(R6)(R10), R10
#define Atx MOVW	(R6)(R13), R6
#define Aty MOVW	(R6)(R15), R15
#define Atz MOVW	(R6)(R19), R19
#define Au SUB	$1, R4, R4
#define Au0 MOVW	R24, (R6)(R21)
#define Au1 MOVW	R25, (R6)(R19)
#define Au2 MOVW	R4, (R7)(R9)
#define Au3 MOVW	R4, 76(RSP)
#define Au4 MOVW	R4, 96(RSP)
#define Au5 MOVW	R5, (R3)(R6)
#define Au6 MOVW	R5, 136(RSP)
#define Au7 MOVW	R5, 72(RSP)
#define Au8 MOVW	R6, (R4)(R9)
#define Au9 MOVW	R6, 100(RSP)
#define AuA MOVW	96(RSP), R23
#define AuB MOVW	96(RSP), R5
#define AuC MOVW	R0, 108(RSP)
#define AuD MOVW	R0, 72(RSP)
#define AuE MOVW	R1, (R5)(R10)
#define AuF MOVW	R1, 100(RSP)
#define AuG MOVW	R1, 80(RSP)
#define AuH MOVW	R1, l0+8(FP)
#define AuI MOVW	R10, 104(RSP)
#define AuJ MOVW	R10, 64(R0)
#define AuK MOVW	R11, (R4)(R5)
#define AuL MOVW	R11, 104(RSP)
#define AuM MOVW	R11, 120(RSP)
#define AuN MOVW	R11, 84(RSP)
#define AuO MOVW	R11, 92(RSP)
#define AuP MOVW	R12, 104(RSP)
#define AuQ MOVW	R12, 108(RSP)
#define AuR MOVW	R12, 80(RSP)
#define AuS MOVW	R13, 84(RSP)
#define AuT MOVW	R14, 72(RSP)
#define AuU MOVW	R14, 88(RSP)
#define AuV MOVW	R2, 120(RSP)
#define AuW MOVW	R2, 92(RSP)
#define AuX MOVW	R2, 96(RSP)
#define AuY MOVW	R20, 116(RSP)
#define AuZ MOVW	R21, 112(RSP)
#define Aua MOVW	136(RSP), R20
#define Aub MOVW	144(RSP), R2
#define Auc MOVW	172(RSP), R8
#define Aud MOVW	176(RSP), R1
#define Aue MOVW	180(RSP), R7
#define Auf MOVW	204(RSP), R2
#define Aug MOVW	212(RSP), R6
#define Auh MOVW	264(RSP), R8
#define Aui MOVW	272(RSP), R9
#define Auj MOVW	316(RSP), R6
#define Auk MOVW	408(RSP), R17
#define Aul MOVW	64(R0), R4
#define Aum MOVW	64(RSP), R5
#define Aun MOVW	68(RSP), R6
#define Auo MOVW	68(RSP), R7
#define Aup MOVW	72(RSP), R0
#define Auq MOVW	80(RSP), R4
#define Aur MOVW	88(RSP), R17
#define Aus MOVW	88(RSP), R9
#define Aut MOVW	92(RSP), R10
#define Auu MOVW	92(RSP), R16
#define Auv MOVW	92(RSP), R22
#define Auw MOVW	92(RSP), R6
#define Aux MOVW	92(RSP), R9
#define Auy MOVW	96(RSP), R13
#define Auz MOVW	96(RSP), R2
#define Av MOVD	R4, R1
#define Av0 ADD	$1, R11, R12
#define Av1 ADD	$1, R12, R13
#define Av2 ADD	$1, R16, R16
#define Av3 ADD	$1, R17, R19
#define Av4 ADD	$1, R19, R19
#define Av5 ADD	$1, R4, R1
#define Av6 ADD	$1, R5, R6
#define Av7 ADD	$1, R7, R5
#define Av8 ADD	$1160, R7, R1
#define Av9 ADD	$12, R1, R11
#define AvA MOVWU	R8, R9
#define AvB ORR	R4, R5, R4
#define AvC ORR	R5, R4, R5
#define AvD ORR	R6<<5, R7, R6
#define AvE SUB	$1, R11, R7
#define AvF SUB	$1, R16, R16
#define AvG SUB	$1, R20, R20
#define AvH SUB	$1, R4, R2
#define AvI SUB	$1, R5, R2
#define AvJ SUB	$1, R8, R1
#define AvK SUB	$1, R9, R7
#define AvL SUB	$48, R8, R19
#define AvM SUB	$8, R2, R4
#define AvN SUB	$8, R6, R7
#define AvO SUB	R20, R23, R20
#define AvP SUB	R4, R3, R3
#define AvQ SUB	R5, R7, R1
#define AvR TBNZ	$0, R7, aw
#define AvS TBZ	$63, R1, a0
#define AvT TBZ	$63, R1, aj
#define AvU TBZ	$63, R1, c1
#define AvV TBZ	$63, R4, b0
#define AvW UBFX	$3, R5, $5, R8
#define AvX ADD	$1, R1, R1
#define AvY ADD	$1, R1, R8
#define AvZ ADD	$1, R10, R1
#define Ava MOVW	R6, 92(RSP)
#define Avb MOVW	R7, (R5)(R3)
#define Avc MOVW	R7, 92(RSP)
#define Avd MOVW	R8, (R6)(R9)
#define Ave MOVW	R8, 100(RSP)
#define Avf MOVW	R8, 112(RSP)
#define Avg MOVW	R8, 144(RSP)
#define Avh MOVW	R9, (R3)(R6)
#define Avi MOVW	R9, (R5)(R7)
#define Avj MOVW	R9, 152(RSP)
#define Avk MOVW	R9, 68(RSP)
#define Avl MOVW	R9, 92(RSP)
#define Avm MOVW	R9, 96(RSP)
#define Avn MOVW	ZR, (R4)(R5)
#define Avo MOVW	ZR, (R6)(R10)
#define Avp MOVW	l0+8(FP), R2
#define Avq MOVW	l1+12(FP), R8
#define Avr MOVW	l1+12(FP), R9
#define Avs MOVW	l2+16(FP), R8
#define Avt MOVWU	(R9)(R2), R2
#define Avu MOVWU	R14, R15
#define Avv MOVWU	R2, R10
#define Avw MOVWU	R2, R12
#define Avx MOVWU	R2, R9
#define Avy MOVWU	R3, R6
#define Avz MOVWU	R5, R7
#define Aw MOVWU	R7, R7
#define Aw0 ADD	$8, R6, R5
#define Aw1 ADD	$8, R6, R8
#define Aw2 ADD	$8, R7, R8
#define Aw3 ADD	$9, R6, R1
#define Aw4 ADD	$9, R6, R5
#define Aw5 ADD	R0, R6, R6
#define Aw6 ADD	R0, R7, R7
#define Aw7 ADD	R0, R8, R0
#define Aw8 ADD	R10<<4, R11, R10
#define Aw9 ADD	R10>>4, R11, R10
#define AwA ADD	$4, R10, R13
#define AwB ADD	$4, R13, R13
#define AwC ADD	$4, R16, R17
#define AwD ADD	$4, R19, R20
#define AwE ADD	$4, R2, R7
#define AwF ADD	$4, R21, R22
#define AwG ADD	$4, R25, R26
#define AwH ADD	$4, R3, R6
#define AwI ADD	$4, R3, R7
#define AwJ ADD	$4, R8, R11
#define AwK ADD	$42, R1, R8
#define AwL ADD	$44, R10, R19
#define AwM ADD	$44, R2, R10
#define AwN ADD	$44, R24, R12
#define AwO ADD	$48, R5, R5
#define AwP ADD	$52, R4, R6
#define AwQ ADD	$8, R0, R1
#define AwR ADD	$8, R10, R10
#define AwS ADD	$8, R11, R11
#define AwT ADD	$8, R17, R17
#define AwU ADD	$8, R2, R10
#define AwV ADD	$8, R2, R11
#define AwW ADD	$8, R2, R13
#define AwX ADD	$8, R5, R4
#define AwY ADD	$8, R5, R6
#define AwZ ADD	$8, R6, R1
#define Awa ADD	$12, R1, R4
#define Awb ADD	$12, R2, R7
#define Awc ADD	$12, R8, R11
#define Awd ADD	$12, R9, R10
#define Awe ADD	$124, R1, R10
#define Awf ADD	$14, R1, R5
#define Awg ADD	$14, R1, R6
#define Awh ADD	$15, R1, R11
#define Awi ADD	$15, R1, R6
#define Awj ADD	$15, R1, R8
#define Awk ADD	$16, R1, R6
#define Awl ADD	$16, R2, R8
#define Awm ADD	$16, R24, R12
#define Awn ADD	$16, R8, R9
#define Awo ADD	$160, R1, R1
#define Awp ADD	$2, R3, R5
#define Awq ADD	$20, R1, R12
#define Awr ADD	$20, R1, R9
#define Aws ADD	$3, R4, R5
#define Awt ADD	$32, R1, R10
#define Awu ADD	$32, R8, R8
#define Awv ADD	$36, R4, R2
#define Aww ADD	$36, R4, R6
#define Awx ADD	$36, R5, R7
#define Awy ADD	$36, R5, R8
#define Awz ADD	$36, R8, R9
#define Ax MOVWU	R8, R8
#define Ax0 CALL Fn26(SB)
#define Ax1 CALL Fn28(SB)
#define Ax2 CALL Fn288(SB)
#define Ax3 CALL Fn32(SB)
#define Ax4 CALL Fn407(SB)
#define Ax5 CALL Fn73(SB)
#define Ax6 CALL ·Fn337(SB)
#define Ax7 CBNZW	R0, ap
#define Ax8 CBNZW	R0, as
#define Ax9 CBNZW	R0, b6
#define AxA ADD	R5, R6, R5
#define AxB ADD	R5<<4, R3, R3
#define AxC ADD	R6, R0, R1
#define AxD ADD	R6, R7, R6
#define AxE ADD	R6>>8, R7, R6
#define AxF ADD	R7, R8, R7
#define AxG ADD	R7<<5, R4, R1
#define AxH ADD	R8, R8, R6
#define AxI ADD	R8, R9, R9
#define AxJ ADD	R8<<1, R8, R8
#define AxK ADD	R8<<4, R5, R5
#define AxL ADD	R9<<4, R10, R10
#define AxM AND	$-33, R2, R1
#define AxN AND	$1, R2, R0
#define AxO AND	$15, R8, R8
#define AxP AND	$3, R12, R12
#define AxQ AND	$3, R4, R4
#define AxR AND	$31, R15, R15
#define AxS AND	$31, R16, R16
#define AxT AND	$63, R10, R9
#define AxU AND	$63, R8, R8
#define AxV AND	R1, R9, R1
#define AxW AND	R5, R4, R4
#define AxX AND	R6, R5, R5
#define AxY CALL Fn211(SB)
#define AxZ CALL Fn250(SB)
#define Axa ADD	R11, R9, R9
#define Axb ADD	R13, R1, R1
#define Axc ADD	R13, R17, R17
#define Axd ADD	R13, R9, R9
#define Axe ADD	R14, R14, R14
#define Axf ADD	R15, R15, R15
#define Axg ADD	R15, R16, R16
#define Axh ADD	R15, R20, R20
#define Axi ADD	R16, R22, R16
#define Axj ADD	R17, R13, R13
#define Axk ADD	R17, R17, R17
#define Axl ADD	R17, R19, R17
#define Axm ADD	R17<<1, R17, R17
#define Axn ADD	R19, R15, R15
#define Axo ADD	R20<<1, R20, R20
#define Axp ADD	R21, R17, R17
#define Axq ADD	R21, R22, R21
#define Axr ADD	R22, R19, R19
#define Axs ADD	R22, R21, R21
#define Axt ADD	R25, R25, R25
#define Axu ADD	R26, R23, R23
#define Axv ADD	R2<<4, R3, R3
#define Axw ADD	R3, R8, R3
#define Axx ADD	R4, R3, R3
#define Axy ADD	R4, R6, R2
#define Axz ADD	R4<<4, R6, R4
#define Ay MOVD	32(R0), R3
#define Ay0 CMPW	R1, R22
#define Ay1 CMPW	R10, R12
#define Ay2 CMPW	R10, R17
#define Ay3 CMPW	R11, R0
#define Ay4 CMPW	R11, R10
#define Ay5 CMPW	R11, R15
#define Ay6 CMPW	R12, R20
#define Ay7 CMPW	R13, R11
#define Ay8 CMPW	R13, R17
#define Ay9 CMPW	R13, R23
#define AyA CMPW	$133, R5
#define AyB CMPW	$2, R12
#define AyC CMPW	$2, R30
#define AyD CMPW	$2520, R5
#define AyE CMPW	$3, R10
#define AyF CMPW	$3, R11
#define AyG CMPW	$32, R15
#define AyH CMPW	$32, R17
#define AyI CMPW	$32, R23
#define AyJ CMPW	$32768, R13
#define AyK CMPW	$36, R4
#define AyL CMPW	$39, R5
#define AyM CMPW	$42, R10
#define AyN CMPW	$46, R2
#define AyO CMPW	$47, R10
#define AyP CMPW	$58, R5
#define AyQ CMPW	$59, R6
#define AyR CMPW	$63, R10
#define AyS CMPW	$63, R2
#define AyT CMPW	$63, R6
#define AyU CMPW	$69, R1
#define AyV CMPW	$76, R2
#define AyW CMPW	$8, R10
#define AyX CMPW	$8, R17
#define AyY CMPW	$9, R10
#define AyZ CMPW	$97, R2
#define Aya CBNZW	R1, a4
#define Ayb CBNZW	R1, a7
#define Ayc CBNZW	R2, ar
#define Ayd CBNZW	R2, bj
#define Aye CBNZW	R5, aj
#define Ayf CBNZW	R6, c6
#define Ayg CBNZW	R7, a2
#define Ayh CBNZW	R7, bi
#define Ayi CBNZW	R7, ce
#define Ayj CBNZW	R8, a2
#define Ayk CBZW	R10, a1
#define Ayl CBZW	R12, an
#define Aym CBZW	R16, ao
#define Ayn CMNW	$12, R8
#define Ayo CMNW	$17, R8
#define Ayp CMNW	$32, R8
#define Ayq CMNW	$62, R8
#define Ayr CMPW	$0, R19
#define Ays CMPW	$1, R12
#define Ayt CMPW	$1, R15
#define Ayu CMPW	$10, R3
#define Ayv CMPW	$108, R2
#define Ayw CMPW	$110, R5
#define Ayx CMPW	$117, R2
#define Ayy CMPW	$126, R12
#define Ayz CMPW	$126, R8
#define Az MOVWU	R10, R10
#define Az0 LSL	R7, R8, R7
#define Az1 LSR	$5, R2, R19
#define Az2 LSR	R11, R10, R10
#define Az3 LSR	R11, R9, R9
#define Az4 LSR	R5, R7, R5
#define Az5 MOVB	(R3)(R7), R7
#define Az6 MOVB	(R4)(R10), R10
#define Az7 MOVB	R1, (R2)(R7)
#define Az8 MOVB	R16, (R4)(R17)
#define Az9 MOVB	R22, (R5)(R21)
#define AzA CSET	LO, R10
#define AzB CSET	LO, R19
#define AzC CSET	NE, R16
#define AzD EOR	$-128, R9, R9
#define AzE LDP	(R4), (R4, R5)
#define AzF LDP	40(R0), (R12, R13)
#define AzG LDP	40(R0), (R3, R8)
#define AzH LDP	40(R0), (R5, R12)
#define AzI LDP	40(R0), (R5, R9)
#define AzJ LDP	40(R0), (R6, R11)
#define AzK LDP	40(R0), (R9, R10)
#define AzL LDP	40(R2), (R3, R6)
#define AzM LDP	40(R2), (R3, R7)
#define AzN LDP	40(R2), (R3, R9)
#define AzO LDP	40(R2), (R4, R11)
#define AzP LDP	40(R2), (R4, R7)
#define AzQ LDP	40(R2), (R4, R8)
#define AzR LDP	40(R3), (R5, R8)
#define AzS LDP	40(R3), (R5, R9)
#define AzT LDP	40(R7), (R5, R6)
#define AzU LSL	$3, R3, R2
#define AzV LSL	$3, R8, R2
#define AzW LSL	$3, R8, R8
#define AzX LSL	R13, R17, R13
#define AzY LSL	R5, R7, R5
#define AzZ LSL	R5, R8, R5
#define Aza CMPW	R14, R10
#define Azb CMPW	R14, R19
#define Azc CMPW	R15, R16
#define Azd CMPW	R16, R23
#define Aze CMPW	R16, R25
#define Azf CMPW	R17, R19
#define Azg CMPW	R19, R21
#define Azh CMPW	R2, R10
#define Azi CMPW	R22, R21
#define Azj CMPW	R25, R26
#define Azk CMPW	R5, R22
#define Azl CMPW	R5, R23
#define Azm CMPW	R7, R15
#define Azn CMPW	R7, R17
#define Azo CMPW	R7, R21
#define Azp CMPW	R8, R20
#define Azq CMPW	R9, R15
#define Azr CSEL	EQ, R3, ZR, R3
#define Azs CSEL	HI, R11, R13, R11
#define Azt CSEL	HI, R3, R4, R3
#define Azu CSEL	HI, R8, R10, R8
#define Azv CSEL	LO, R21, R15, R15
#define Azw CSEL	LO, R23, R17, R17
#define Azx CSEL	LO, R25, R23, R23
#define Azy CSEL	LO, R4, R19, R4
#define Azz CSET	EQ, R24
#define Ba MOVD	m+0(FP), R2
#define Ba0 MOVD	(R9)(R6), R6
#define Ba1 MOVD	128(RSP), R20
#define Ba2 MOVD	136(RSP), R15
#define Ba3 MOVD	136(RSP), R25
#define Ba4 MOVD	136(RSP), R8
#define Ba5 MOVD	136(RSP), R9
#define Ba6 MOVD	144(RSP), R13
#define Ba7 MOVD	144(RSP), R14
#define Ba8 MOVD	144(RSP), R8
#define Ba9 MOVD	152(RSP), R10
#define BaA MOVD	$-8, R1
#define BaB MOVD	$10, R26
#define BaC MOVD	$100, R25
#define BaD MOVD	$126, R5
#define BaE MOVD	$22107124, R23
#define BaF MOVD	$251, R1
#define BaG MOVD	$251, R5
#define BaH MOVD	$32766, R21
#define BaI MOVD	$541165879423, R7
#define BaJ MOVD	$610, R12
#define BaK MOVD	$610, R25
#define BaL MOVD	$65533, R17
#define BaM MOVD	$65534, R30
#define BaN MOVD	$65539, R19
#define BaO MOVD	$65539, R21
#define BaP MOVD	$65539, R26
#define BaQ MOVD	$7935, R12
#define BaR MOVD	$8, R14
#define BaS MOVD	(R26), R5
#define BaT MOVD	(R5)(R7), R3
#define BaU MOVD	(R5)(R8), R3
#define BaV MOVD	(R6)(R2), R2
#define BaW MOVD	(R6)(R8), R8
#define BaX MOVD	(R7)(R11), R4
#define BaY MOVD	(R7)(R12), R12
#define BaZ MOVD	(R7)(R6), R6
#define Baa MOVB	R5, (R3)(R6)
#define Bab MOVB	R6, (R3)(R5)
#define Bac MOVB	R6, (R3)(R7)
#define Bad MOVB	R9, (R3)(R7)
#define Bae MOVB	ZR, (R4)(R5)
#define Baf MOVB	ZR, (R4)(R7)
#define Bag MOVBU	(R3)(R12), R12
#define Bah MOVBU	(R3)(R4), R7
#define Bai MOVBU	(R3)(R7), R7
#define Baj MOVBU	(R4)(R10), R10
#define Bak MOVBU	(R4)(R11), R11
#define Bal MOVBU	(R4)(R12), R12
#define Bam MOVBU	(R4)(R5), R6
#define Ban MOVBU	(R5)(R10), R10
#define Bao MOVBU	(R5)(R12), R12
#define Bap MOVBU	(R5)(R15), R15
#define Baq MOVBU	(R5)(R24), R24
#define Bar MOVBU	(R6)(R11), R11
#define Bas MOVBU	(R6)(R12), R12
#define Bat MOVBU	(R6)(R16), R16
#define Bau MOVBU	(R6)(R9), R9
#define Bav MOVBU	R10, R11
#define Baw MOVBU	R5, R6
#define Bax MOVBU	R8, R9
#define Bay MOVD	$-1, R0
#define Baz MOVD	$-1, R7
#define Bb MOVD	R4, 168(R0)
#define Bb0 MOVD	R10, R6
#define Bb1 MOVD	R11, 200(RSP)
#define Bb2 MOVD	R11, 208(RSP)
#define Bb3 MOVD	R11, 472(RSP)
#define Bb4 MOVD	R11, R7
#define Bb5 MOVD	R12, 104(RSP)
#define Bb6 MOVD	R12, 168(R0)
#define Bb7 MOVD	R12, 200(RSP)
#define Bb8 MOVD	R12, 216(RSP)
#define Bb9 MOVD	R12, 464(RSP)
#define BbA MOVD	336(RSP), R13
#define BbB MOVD	336(RSP), R20
#define BbC MOVD	360(RSP), R9
#define BbD MOVD	376(RSP), R12
#define BbE MOVD	392(RSP), R16
#define BbF MOVD	400(RSP), R15
#define BbG MOVD	400(RSP), R5
#define BbH MOVD	408(RSP), R12
#define BbI MOVD	416(RSP), R2
#define BbJ MOVD	432(RSP), R5
#define BbK MOVD	440(RSP), R11
#define BbL MOVD	448(RSP), R11
#define BbM MOVD	472(RSP), R6
#define BbN MOVD	72(RSP), R4
#define BbO MOVD	80(RSP), R3
#define BbP MOVD	80(RSP), R6
#define BbQ MOVD	88(RSP), R10
#define BbR MOVD	88(RSP), R3
#define BbS MOVD	R0, R13
#define BbT MOVD	R0, R16
#define BbU MOVD	R1, R13
#define BbV MOVD	R10, 168(RSP)
#define BbW MOVD	R10, 176(RSP)
#define BbX MOVD	R10, 216(RSP)
#define BbY MOVD	R10, 272(RSP)
#define BbZ MOVD	R10, R0
#define Bba MOVD	152(RSP), R13
#define Bbb MOVD	168(R4), R11
#define Bbc MOVD	168(R4), R7
#define Bbd MOVD	176(RSP), R11
#define Bbe MOVD	200(RSP), R13
#define Bbf MOVD	208(RSP), R13
#define Bbg MOVD	208(RSP), R19
#define Bbh MOVD	216(RSP), R10
#define Bbi MOVD	224(RSP), R10
#define Bbj MOVD	224(RSP), R2
#define Bbk MOVD	224(RSP), R20
#define Bbl MOVD	240(RSP), R12
#define Bbm MOVD	248(RSP), R13
#define Bbn MOVD	248(RSP), R8
#define Bbo MOVD	256(RSP), R6
#define Bbp MOVD	272(RSP), R2
#define Bbq MOVD	272(RSP), R9
#define Bbr MOVD	280(RSP), R5
#define Bbs MOVD	296(RSP), R17
#define Bbt MOVD	296(RSP), R4
#define Bbu MOVD	296(RSP), R5
#define Bbv MOVD	296(RSP), R8
#define Bbw MOVD	32(R0), R9
#define Bbx MOVD	32(R4), R6
#define Bby MOVD	320(RSP), R3
#define Bbz MOVD	336(RSP), R10
#define Bc MOVD	m+0(FP), R3
#define Bc0 MOVD	R4, 184(RSP)
#define Bc1 MOVD	R4, 192(RSP)
#define Bc2 MOVD	R4, 208(RSP)
#define Bc3 MOVD	R4, 256(RSP)
#define Bc4 MOVD	R4, 480(RSP)
#define Bc5 MOVD	R4, R12
#define Bc6 MOVD	R4, R19
#define Bc7 MOVD	R4, R30
#define Bc8 MOVD	R5, (R4)(R7)
#define Bc9 MOVD	R5, 160(RSP)
#define BcA MOVD	R2, 208(RSP)
#define BcB MOVD	R2, R11
#define BcC MOVD	R20, R12
#define BcD MOVD	R20, R13
#define BcE MOVD	R21, 264(RSP)
#define BcF MOVD	R21, 272(RSP)
#define BcG MOVD	R21, R26
#define BcH MOVD	R21, R3
#define BcI MOVD	R21, R30
#define BcJ MOVD	R22, R16
#define BcK MOVD	R22, R3
#define BcL MOVD	R23, R2
#define BcM MOVD	R23, R30
#define BcN MOVD	R24, 192(RSP)
#define BcO MOVD	R25, 184(RSP)
#define BcP MOVD	R3, (R5)(R8)
#define BcQ MOVD	R3, (R6)(R10)
#define BcR MOVD	R3, 168(R6)
#define BcS MOVD	R3, 168(RSP)
#define BcT MOVD	R3, 272(RSP)
#define BcU MOVD	R3, 88(RSP)
#define BcV MOVD	R4, (R7)(R10)
#define BcW MOVD	R4, 112(RSP)
#define BcX MOVD	R4, 136(RSP)
#define BcY MOVD	R4, 160(RSP)
#define BcZ MOVD	R4, 168(RSP)
#define Bca MOVD	R12, R0
#define Bcb MOVD	R12, R11
#define Bcc MOVD	R12, R16
#define Bcd MOVD	R12, R2
#define Bce MOVD	R13, 192(RSP)
#define Bcf MOVD	R13, 456(RSP)
#define Bcg MOVD	R13, R3
#define Bch MOVD	R14, 160(RSP)
#define Bci MOVD	R14, 208(RSP)
#define Bcj MOVD	R14, 448(RSP)
#define Bck MOVD	R14, R0
#define Bcl MOVD	R14, R13
#define Bcm MOVD	R15, 152(RSP)
#define Bcn MOVD	R16, 144(RSP)
#define Bco MOVD	R16, R17
#define Bcp MOVD	R16, R2
#define Bcq MOVD	R19, 200(RSP)
#define Bcr MOVD	R19, R0
#define Bcs MOVD	R19, R10
#define Bct MOVD	R19, R2
#define Bcu MOVD	R19, R30
#define Bcv MOVD	R19, R5
#define Bcw MOVD	R19, R8
#define Bcx MOVD	R2, (R6)(R5)
#define Bcy MOVD	R2, (R9)(R4)
#define Bcz MOVD	R2, 168(R3)
#define Bd MOVD	R5, R1
#define Bd0 MOVD	·_consts+56(SB), R17
#define Bd1 MOVD	·_consts+56(SB), R22
#define Bd2 MOVD	·_consts+64(SB), R5
#define Bd3 MOVD	·_consts+72(SB), R9
#define Bd4 MOVD	·_consts+80(SB), R11
#define Bd5 MOVD (R0)(R27<<3), R27
#define Bd6 MOVD (R2)(R27<<3), R27
#define Bd7 MOVH	R12, (R4)(R13)
#define Bd8 MOVH	R15, (R6)(R16)
#define Bd9 MOVH	R16, (R6)(R19)
#define BdA MOVD	R8, 128(RSP)
#define BdB MOVD	R8, 232(RSP)
#define BdC MOVD	R8, 264(RSP)
#define BdD MOVD	R8, 280(RSP)
#define BdE MOVD	R8, R16
#define BdF MOVD	R9, 104(RSP)
#define BdG MOVD	R9, 120(RSP)
#define BdH MOVD	R9, 136(RSP)
#define BdI MOVD	R9, 160(RSP)
#define BdJ MOVD	R9, 200(RSP)
#define BdK MOVD	R9, 216(RSP)
#define BdL MOVD	R9, 280(RSP)
#define BdM MOVD	R9, 80(RSP)
#define BdN MOVD	Ty5(SB), R7
#define BdO MOVD	ZR, (R2)(R4)
#define BdP MOVD	ZR, (R6)(R5)
#define BdQ MOVD	ZR, R25
#define BdR MOVD	l3+32(FP), R4
#define BdS MOVD	·_consts(SB), R7
#define BdT MOVD	·_consts+16(SB), R5
#define BdU MOVD	·_consts+32(SB), R7
#define BdV MOVD	·_consts+48(SB), R11
#define BdW MOVD	·_consts+48(SB), R12
#define BdX MOVD	·_consts+48(SB), R5
#define BdY MOVD	·_consts+48(SB), R8
#define BdZ MOVD	·_consts+56(SB), R15
#define Bda MOVD	R5, 168(R1)
#define Bdb MOVD	R5, 192(RSP)
#define Bdc MOVD	R5, 200(RSP)
#define Bdd MOVD	R5, 288(RSP)
#define Bde MOVD	R5, R13
#define Bdf MOVD	R5, R14
#define Bdg MOVD	R5, R20
#define Bdh MOVD	R5, R26
#define Bdi MOVD	R6, (R3)(R7)
#define Bdj MOVD	R6, (R4)(R1)
#define Bdk MOVD	R6, (R4)(R7)
#define Bdl MOVD	R6, 136(RSP)
#define Bdm MOVD	R6, 168(R2)
#define Bdn MOVD	R6, 168(RSP)
#define Bdo MOVD	R6, 184(RSP)
#define Bdp MOVD	R6, 192(RSP)
#define Bdq MOVD	R6, 232(RSP)
#define Bdr MOVD	R6, 80(RSP)
#define Bds MOVD	R6, 96(RSP)
#define Bdt MOVD	R6, R17
#define Bdu MOVD	R6, R23
#define Bdv MOVD	R7, 136(RSP)
#define Bdw MOVD	R7, 160(RSP)
#define Bdx MOVD	R7, 224(RSP)
#define Bdy MOVD	R7, R21
#define Bdz MOVD	R8, 104(RSP)
#define Be MOVWU	R9, R9
#define Be0 MOVW	(R4)(R6), R1
#define Be1 MOVW	(R4)(R6), R9
#define Be2 MOVW	(R4)(R7), R17
#define Be3 MOVW	(R4)(R7), R9
#define Be4 MOVW	(R4)(R9), R10
#define Be5 MOVW	(R5)(R11), R11
#define Be6 MOVW	(R5)(R12), R1
#define Be7 MOVW	(R5)(R12), R13
#define Be8 MOVW	(R5)(R12), R5
#define Be9 MOVW	(R5)(R14), R14
#define BeA MOVHU	74(RSP), R7
#define BeB MOVHU	R12, R12
#define BeC MOVHU	R14, R5
#define BeD MOVW	(R10)(R12), R13
#define BeE MOVW	(R10)(R23), R23
#define BeF MOVW	(R2)(R10), R11
#define BeG MOVW	(R2)(R4), R2
#define BeH MOVW	(R2)(R4), R8
#define BeI MOVW	(R2)(R5), R5
#define BeJ MOVW	(R2)(R7), R7
#define BeK MOVW	(R3)(R11), R3
#define BeL MOVW	(R3)(R26), R26
#define BeM MOVW	(R3)(R4), R1
#define BeN MOVW	(R3)(R7), R10
#define BeO MOVW	(R3)(R8), R9
#define BeP MOVW	(R3)(R9), R7
#define BeQ MOVW	(R3)(R9), R9
#define BeR MOVW	(R4)(R0), R0
#define BeS MOVW	(R4)(R12), R4
#define BeT MOVW	(R4)(R13), R3
#define BeU MOVW	(R4)(R15), R15
#define BeV MOVW	(R4)(R15), R16
#define BeW MOVW	(R4)(R17), R4
#define BeX MOVW	(R4)(R2), R6
#define BeY MOVW	(R4)(R5), R1
#define BeZ MOVW	(R4)(R5), R8
#define Bea MOVH	R5, (R3)(R1)
#define Beb MOVH	R5, (R3)(R4)
#define Bec MOVH	R6, (R2)(R5)
#define Bed MOVH	R6, (R4)(R5)
#define Bee MOVH	R6, (R5)(R3)
#define Bef MOVH	R7, (R3)(R5)
#define Beg MOVH	R7, (R3)(R6)
#define Beh MOVH	R8, (R3)(R6)
#define Bei MOVH	R9, (R5)(R7)
#define Bej MOVH	R9, (R5)(R8)
#define Bek MOVH	ZR, (R4)(R6)
#define Bel MOVHU	(R3)(R6), R8
#define Bem MOVHU	(R4)(R15), R15
#define Ben MOVHU	(R4)(R6), R8
#define Beo MOVHU	(R5)(R22), R22
#define Bep MOVHU	(R5)(R7), R7
#define Beq MOVHU	(R5)(R8), R9
#define Ber MOVHU	(R5)(R9), R9
#define Bes MOVHU	(R6)(R20), R20
#define Bet MOVHU	(R6)(R21), R21
#define Beu MOVHU	(R6)(R26), R26
#define Bev MOVHU	(R6)(R9), R9
#define Bew MOVHU	(R7)(R26), R26
#define Bex MOVHU	(R7)(R5), R5
#define Bey MOVHU	(R8)(R17), R17
#define Bez MOVHU	70(RSP), R6
#define Bf MOVD	R4, R0
#define Bf0 MOVW	136(RSP), R16
#define Bf1 MOVW	136(RSP), R3
#define Bf2 MOVW	140(RSP), R0
#define Bf3 MOVW	140(RSP), R16
#define Bf4 MOVW	140(RSP), R2
#define Bf5 MOVW	144(RSP), R26
#define Bf6 MOVW	144(RSP), R8
#define Bf7 MOVW	148(RSP), R0
#define Bf8 MOVW	152(RSP), R1
#define Bf9 MOVW	152(RSP), R25
#define BfA MOVW	(R7)(R6), R6
#define BfB MOVW	(R8)(R12), R12
#define BfC MOVW	(R8)(R24), R24
#define BfD MOVW	(R8)(R4), R5
#define BfE MOVW	100(RSP), R0
#define BfF MOVW	104(RSP), R0
#define BfG MOVW	108(RSP), R12
#define BfH MOVW	108(RSP), R17
#define BfI MOVW	108(RSP), R20
#define BfJ MOVW	108(RSP), R26
#define BfK MOVW	112(RSP), R1
#define BfL MOVW	112(RSP), R11
#define BfM MOVW	112(RSP), R19
#define BfN MOVW	112(RSP), R2
#define BfO MOVW	116(RSP), R1
#define BfP MOVW	116(RSP), R13
#define BfQ MOVW	116(RSP), R17
#define BfR MOVW	120(RSP), R12
#define BfS MOVW	120(RSP), R15
#define BfT MOVW	120(RSP), R3
#define BfU MOVW	124(RSP), R0
#define BfV MOVW	124(RSP), R19
#define BfW MOVW	124(RSP), R7
#define BfX MOVW	128(RSP), R22
#define BfY MOVW	128(RSP), R8
#define BfZ MOVW	132(RSP), R7
#define Bfa MOVW	(R5)(R14), R5
#define Bfb MOVW	(R5)(R15), R15
#define Bfc MOVW	(R5)(R19), R19
#define Bfd MOVW	(R5)(R3), R1
#define Bfe MOVW	(R5)(R30), R30
#define Bff MOVW	(R5)(R4), R1
#define Bfg MOVW	(R5)(R9), R12
#define Bfh MOVW	(R6)(R1), R1
#define Bfi MOVW	(R6)(R10), R12
#define Bfj MOVW	(R6)(R10), R6
#define Bfk MOVW	(R6)(R12), R6
#define Bfl MOVW	(R6)(R15), R16
#define Bfm MOVW	(R6)(R2), R2
#define Bfn MOVW	(R6)(R21), R24
#define Bfo MOVW	(R6)(R22), R26
#define Bfp MOVW	(R6)(R22), R7
#define Bfq MOVW	(R6)(R22), R8
#define Bfr MOVW	(R6)(R24), R24
#define Bfs MOVW	(R6)(R9), R2
#define Bft MOVW	(R7)(R10), R4
#define Bfu MOVW	(R7)(R13), R13
#define Bfv MOVW	(R7)(R15), R15
#define Bfw MOVW	(R7)(R19), R19
#define Bfx MOVW	(R7)(R20), R20
#define Bfy MOVW	(R7)(R23), R23
#define Bfz MOVW	(R7)(R26), R26
#define Bg MOVW	l2+16(FP), R3
#define Bg0 MOVW	R0, 100(RSP)
#define Bg1 MOVW	R0, 128(RSP)
#define Bg2 MOVW	R0, 68(RSP)
#define Bg3 MOVW	R0, 88(RSP)
#define Bg4 MOVW	R1, (R4)(R2)
#define Bg5 MOVW	R1, (R5)(R6)
#define Bg6 MOVW	R1, 104(RSP)
#define Bg7 MOVW	R1, 72(RSP)
#define Bg8 MOVW	R1, 76(RSP)
#define Bg9 MOVW	R10, (R4)(R5)
#define BgA MOVW	288(RSP), R11
#define BgB MOVW	292(RSP), R17
#define BgC MOVW	296(RSP), R1
#define BgD MOVW	316(RSP), R15
#define BgE MOVW	412(RSP), R16
#define BgF MOVW	68(RSP), R0
#define BgG MOVW	68(RSP), R1
#define BgH MOVW	68(RSP), R10
#define BgI MOVW	68(RSP), R24
#define BgJ MOVW	68(RSP), R3
#define BgK MOVW	72(RSP), R10
#define BgL MOVW	72(RSP), R19
#define BgM MOVW	72(RSP), R25
#define BgN MOVW	76(RSP), R24
#define BgO MOVW	76(RSP), R3
#define BgP MOVW	80(RSP), R10
#define BgQ MOVW	80(RSP), R3
#define BgR MOVW	84(RSP), R30
#define BgS MOVW	88(RSP), R14
#define BgT MOVW	92(RSP), R12
#define BgU MOVW	92(RSP), R14
#define BgV MOVW	96(RSP), R0
#define BgW MOVW	96(RSP), R4
#define BgX MOVW	R0, (R4)(R5)
#define BgY MOVW	R0, (R4)(R6)
#define BgZ MOVW	R0, (R6)(R5)
#define Bga MOVW	156(RSP), R0
#define Bgb MOVW	156(RSP), R22
#define Bgc MOVW	160(RSP), R2
#define Bgd MOVW	160(RSP), R6
#define Bge MOVW	164(RSP), R6
#define Bgf MOVW	168(RSP), R6
#define Bgg MOVW	172(RSP), R24
#define Bgh MOVW	176(RSP), R0
#define Bgi MOVW	176(RSP), R24
#define Bgj MOVW	188(RSP), R5
#define Bgk MOVW	188(RSP), R8
#define Bgl MOVW	192(RSP), R14
#define Bgm MOVW	192(RSP), R3
#define Bgn MOVW	196(RSP), R1
#define Bgo MOVW	196(RSP), R7
#define Bgp MOVW	200(RSP), R22
#define Bgq MOVW	208(RSP), R22
#define Bgr MOVW	212(RSP), R21
#define Bgs MOVW	216(RSP), R20
#define Bgt MOVW	220(RSP), R19
#define Bgu MOVW	220(RSP), R9
#define Bgv MOVW	224(RSP), R17
#define Bgw MOVW	228(RSP), R16
#define Bgx MOVW	232(RSP), R0
#define Bgy MOVW	232(RSP), R5
#define Bgz MOVW	284(RSP), R1
#define Bh MOVD	R3, 168(R0)
#define Bh0 MOVW	R6, 104(RSP)
#define Bh1 MOVW	R6, 124(RSP)
#define Bh2 MOVW	R6, 80(RSP)
#define Bh3 MOVW	R6, 96(RSP)
#define Bh4 MOVW	R7, (R3)(R8)
#define Bh5 MOVW	R7, (R6)(R25)
#define Bh6 MOVW	R7, 124(RSP)
#define Bh7 MOVW	R7, 140(RSP)
#define Bh8 MOVW	R7, 168(RSP)
#define Bh9 MOVW	R8, (R4)(R6)
#define BhA MOVW	R16, 140(RSP)
#define BhB MOVW	R16, R17
#define BhC MOVW	R17, 108(RSP)
#define BhD MOVW	R19, R20
#define BhE MOVW	R2, (R4)(R7)
#define BhF MOVW	R2, 140(RSP)
#define BhG MOVW	R2, 160(RSP)
#define BhH MOVW	R21, (R6)(R16)
#define BhI MOVW	R21, 104(RSP)
#define BhJ MOVW	R21, 124(RSP)
#define BhK MOVW	R24, R25
#define BhL MOVW	R3, (R4)(R5)
#define BhM MOVW	R3, (R4)(R6)
#define BhN MOVW	R3, (R6)(R7)
#define BhO MOVW	R3, (R6)(R9)
#define BhP MOVW	R3, 108(RSP)
#define BhQ MOVW	R3, 80(RSP)
#define BhR MOVW	R3, 92(RSP)
#define BhS MOVW	R4, (R6)(R7)
#define BhT MOVW	R4, (R7)(R10)
#define BhU MOVW	R4, 112(RSP)
#define BhV MOVW	R4, 160(RSP)
#define BhW MOVW	R4, l3+20(FP)
#define BhX MOVW	R5, (R3)(R7)
#define BhY MOVW	R5, 112(RSP)
#define BhZ MOVW	R6, (R4)(R2)
#define Bha MOVW	R10, (R5)(R9)
#define Bhb MOVW	R10, 100(RSP)
#define Bhc MOVW	R10, 108(RSP)
#define Bhd MOVW	R10, 112(RSP)
#define Bhe MOVW	R10, 116(RSP)
#define Bhf MOVW	R10, 132(RSP)
#define Bhg MOVW	R10, 72(RSP)
#define Bhh MOVW	R10, 76(RSP)
#define Bhi MOVW	R10, 96(RSP)
#define Bhj MOVW	R11, (R4)(R10)
#define Bhk MOVW	R11, R11
#define Bhl MOVW	R11, R13
#define Bhm MOVW	R12, (R4)(R5)
#define Bhn MOVW	R12, (R6)(R10)
#define Bho MOVW	R12, (R6)(R19)
#define Bhp MOVW	R12, (R6)(R25)
#define Bhq MOVW	R12, 116(RSP)
#define Bhr MOVW	R13, (R3)(R8)
#define Bhs MOVW	R13, (R5)(R6)
#define Bht MOVW	R13, 116(RSP)
#define Bhu MOVW	R13, 132(RSP)
#define Bhv MOVW	R14, (R6)(R13)
#define Bhw MOVW	R14, 96(RSP)
#define Bhx MOVW	R15, 100(RSP)
#define Bhy MOVW	R16, 100(RSP)
#define Bhz MOVW	R16, 124(RSP)
#define Bi MOVD	R0, R1
#define Bi0 SUB	$1, R9, R3
#define Bi1 SUB	$1, R9, R4
#define Bi2 SUB	$1, R9, R5
#define Bi3 SUB	$12, R10, R10
#define Bi4 SUB	$12, R4, R5
#define Bi5 SUB	$12, R6, R1
#define Bi6 SUB	$123, R1, R1
#define Bi7 SUB	$16, R10, R11
#define Bi8 SUB	$16, R11, R12
#define Bi9 SUB	$16, R5, R6
#define BiA MOVWU	R2, R13
#define BiB MOVWU	R4, R0
#define BiC MOVWU	R4, R10
#define BiD MOVWU	R4, R7
#define BiE MOVWU	R4, R8
#define BiF MOVWU	R8, R5
#define BiG MOVWU	R9, R2
#define BiH MOVWU R6, R27
#define BiI ORN	R5, R1, R5
#define BiJ ORR	$4, R4, R4
#define BiK ORR	$4, R6, R6
#define BiL ORR	$9223090561878065152, R15, R15
#define BiM ORR	R6<<5, R8, R6
#define BiN ORR	R8<<6, R9, R8
#define BiO ORR	R9<<6, R8, R8
#define BiP SUB	$1, R1, R10
#define BiQ SUB	$1, R1, R12
#define BiR SUB	$1, R1, R15
#define BiS SUB	$1, R1, R9
#define BiT SUB	$1, R11, R6
#define BiU SUB	$1, R12, R12
#define BiV SUB	$1, R3, R4
#define BiW SUB	$1, R3, R5
#define BiX SUB	$1, R7, R5
#define BiY SUB	$1, R8, R3
#define BiZ SUB	$1, R8, R7
#define Bia MOVW	R8, (R4)(R7)
#define Bib MOVW	R8, (R5)(R12)
#define Bic MOVW	R8, 116(RSP)
#define Bid MOVW	R8, 128(RSP)
#define Bie MOVW	R8, 132(RSP)
#define Bif MOVW	R8, 140(RSP)
#define Big MOVW	R8, 148(RSP)
#define Bih MOVW	R8, 172(RSP)
#define Bii MOVW	R8, 72(RSP)
#define Bij MOVW	R9, (R6)(R4)
#define Bik MOVW	R9, 100(RSP)
#define Bil MOVW	R9, 104(RSP)
#define Bim MOVW	R9, 108(RSP)
#define Bin MOVW	R9, R11
#define Bio MOVW	ZR, (R5)(R4)
#define Bip MOVW	l2+16(FP), R1
#define Biq MOVW	l4+24(FP), R4
#define Bir MOVW l5+28(FP), R6
#define Bis MOVWU	R1, R15
#define Bit MOVWU	R1, R4
#define Biu MOVWU	R1, R9
#define Biv MOVWU	R10, R12
#define Biw MOVWU	R10, R13
#define Bix MOVWU	R11, R13
#define Biy MOVWU	R11, R16
#define Biz MOVWU	R12, R13
#define Bj MOVWU	R1, R1
#define Bj0 CSINC	HI, R11, R7, R11
#define Bj1 CSINC	HI, R11, R8, R8
#define Bj2 CSINC	HI, R11, R9, R6
#define Bj3 CSINC	HI, R15, R13, R13
#define Bj4 CSINC	HI, R3, R5, R3
#define Bj5 CSINC	HI, R3, R7, R3
#define Bj6 CSINC	HI, R9, R6, R6
#define Bj7 LDP	(R10), (R10, R26)
#define Bj8 LDP	40(R0), (R10, R11)
#define Bj9 LDP	40(R0), (R11, R12)
#define BjA TBZ	$63, R4, b6
#define BjB TBZ	$63, R7, a0
#define BjC UBFIZ	$5, R7, $32, R8
#define BjD UBFIZ	$9, R7, $28, R8
#define BjE UBFX	$16, R13, $16, R13
#define BjF UBFX	$16, R15, $16, R15
#define BjG UBFX	$16, R17, $16, R17
#define BjH UBFX	$16, R23, $16, R23
#define BjI UBFX	$2, R22, $1, R22
#define BjJ UBFX	$3, R5, $5, R7
#define BjK UBFX	$5, R10, $3, R11
#define BjL ADD	R10<<1, R13, R10
#define BjM ADD	R10<<3, R14, R13
#define BjN ADD	R13<<3, R16, R13
#define BjO ADD	R21<<1, R21, R21
#define BjP ADD	R22<<1, R22, R22
#define BjQ AND	$61440, R23, R23
#define BjR CSEL	HI, R11, R12, R11
#define BjS CSEL	HI, R13, R14, R13
#define BjT CSEL	HI, R16, R19, R16
#define BjU CSEL	HS, R10, ZR, R10
#define BjV CSEL	HS, R14, ZR, R14
#define BjW CSEL	HS, R24, ZR, R24
#define BjX CSEL	HS, R30, ZR, R25
#define BjY CSEL	LO, R25, R20, R20
#define BjZ CSINC	HI, R10, R8, R8
#define Bja SUB	$16, R7, R8
#define Bjb SUB	$240, R9, R9
#define Bjc SUB	$32, R8, R19
#define Bjd SUB	$33, R1, R5
#define Bje SUB	$4, R6, R6
#define Bjf SUB	$4, R7, R7
#define Bjg SUB	$45, R6, R7
#define Bjh SUB	$48, R8, R12
#define Bji SUB	$58, R1, R5
#define Bjj SUB	$65, R6, R7
#define Bjk SUB	$8, R1, R7
#define Bjl SUB	$8, R12, R13
#define Bjm SUB	$8, R13, R13
#define Bjn SUB	$8, R9, R10
#define Bjo SUB	$92, R4, R3
#define Bjp SUB	$93, R4, R6
#define Bjq SUB	$96, R8, R9
#define Bjr SUB	$97, R6, R7
#define Bjs SUB	R10, R11, R10
#define Bjt SUB	R25<<4, R25, R25
#define Bju SUB	R7, R6, R7
#define Bjv TBZ	$63, R1, a6
#define Bjw TBZ	$63, R1, ad
#define Bjx TBZ	$63, R1, al
#define Bjy TBZ	$63, R1, b2
#define Bjz TBZ	$63, R4, ae
#define Bk MOVWU	R12, R12
#define Bk0 MOVHU	(R4)(R10), R10
#define Bk1 MOVHU	(R4)(R16), R16
#define Bk2 MOVHU	(R4)(R17), R17
#define Bk3 MOVHU	(R4)(R19), R19
#define Bk4 MOVHU	(R5)(R11), R11
#define Bk5 MOVHU	(R5)(R13), R13
#define Bk6 MOVHU	(R5)(R16), R16
#define Bk7 MOVHU	(R6)(R10), R11
#define Bk8 MOVHU	(R6)(R10), R13
#define Bk9 MOVHU	(R6)(R11), R11
#define BkA MOVBU	(R10)(R22), R22
#define BkB MOVBU	(R10)(R25), R25
#define BkC MOVBU	(R3)(R11), R12
#define BkD MOVBU	(R3)(R15), R15
#define BkE MOVBU	(R4)(R13), R13
#define BkF MOVBU	(R5)(R13), R13
#define BkG MOVBU	(R5)(R19), R19
#define BkH MOVBU	(R5)(R23), R23
#define BkI MOVBU	(R6)(R13), R13
#define BkJ MOVBU	(R6)(R15), R15
#define BkK MOVBU	(R6)(R19), R19
#define BkL MOVBU	(R6)(R22), R22
#define BkM MOVBU	(R6)(R30), R30
#define BkN MOVBU	(R7)(R21), R21
#define BkO MOVBU	(R7)(R22), R22
#define BkP MOVBU	(R7)(R23), R23
#define BkQ MOVBU	(R8)(R12), R12
#define BkR MOVD	$281474976710656, R5
#define BkS MOVD	$9223090561878065152, R10
#define BkT MOVD	$9223231299366420480, R15
#define BkU MOVD	·_consts+56(SB), R11
#define BkV MOVD	·_consts+56(SB), R3
#define BkW MOVD	·_consts+56(SB), R5
#define BkX MOVD	·_consts+56(SB), R8
#define BkY MOVD	·_consts+64(SB), R8
#define BkZ MOVHU	(R10)(R23), R23
#define Bka LDP	40(R0), (R11, R13)
#define Bkb LDP	40(R0), (R3, R10)
#define Bkc LDP	40(R0), (R3, R11)
#define Bkd LDP	40(R0), (R3, R12)
#define Bke LDP	40(R0), (R4, R14)
#define Bkf LDP	40(R0), (R5, R11)
#define Bkg LDP	40(R0), (R6, R12)
#define Bkh LDP	40(R0), (R7, R24)
#define Bki LDP	40(R0), (R7, R9)
#define Bkj LDP	40(R0), (R8, R12)
#define Bkk LDP	40(R0), (R8, R9)
#define Bkl LDP	40(R2), (R3, R10)
#define Bkm LDP	40(R2), (R3, R12)
#define Bkn LDP	40(R2), (R3, R4)
#define Bko LDP	40(R2), (R3, R8)
#define Bkp LDP	40(R2), (R4, R12)
#define Bkq LDP	40(R3), (R4, R17)
#define Bkr LDP	40(R3), (R4, R22)
#define Bks LDP	40(R3), (R4, R25)
#define Bkt LDP	40(R3), (R5, R17)
#define Bku LDP	40(R3), (R5, R22)
#define Bkv LDP	40(R4), (R5, R6)
#define Bkw LDP	40(R4), (R5, R9)
#define Bkx LDP	40(R4), (R7, R9)
#define Bky LDP	40(R4), (R8, R10)
#define Bkz LDP	40(R4), (R9, R10)
#define Bl MOVD	R2, R1
#define BlA SUB	R12<<2, R13, R12
#define BlB SUB	R23<<2, R22, R22
#define BlC SUB	R25<<2, R22, R22
#define BlD UBFIZ	$1, R25, $16, R25
#define BlE UBFIZ	$5, R22, $12, R22
#define BlF UBFIZ	$5, R24, $12, R22
#define BlG UBFX	$16, R16, $16, R16
#define BlH UBFX	$16, R20, $16, R20
#define BlI UBFX	$16, R5, $16, R5
#define BlJ UBFX	$16, R7, $16, R7
#define BlK UBFX	$16, R9, $16, R9
#define BlL UBFX	$2, R12, $1, R12
#define BlM UBFX	$2, R21, $1, R21
#define BlN UBFX	$4, R11, $59, R4
#define BlO UBFX	$8, R11, $8, R12
#define BlP UBFX	$8, R14, $8, R10
#define BlQ UBFX	$8, R22, $24, R22
#define BlR UBFX	$8, R24, $8, R19
#define BlS UBFX	$8, R30, $4, R26
#define BlT UBFX	$8, R30, $4, R30
#define Bla MOVHU	(R6)(R12), R12
#define Blb MOVHU	(R6)(R14), R14
#define Blc MOVHU	(R6)(R15), R15
#define Bld MOVHU	(R6)(R15), R16
#define Ble MOVHU	(R6)(R16), R19
#define Blf MOVHU	(R6)(R19), R20
#define Blg MOVHU	(R6)(R22), R30
#define Blh MOVHU	(R6)(R23), R19
#define Bli MOVHU	(R6)(R23), R23
#define Blj MOVHU	(R6)(R23), R25
#define Blk MOVHU	(R7)(R14), R14
#define Bll MOVHU	(R7)(R17), R17
#define Blm MOVHU	(R7)(R22), R22
#define Bln MOVHU	(R7)(R25), R25
#define Blo MOVHU	(R8)(R12), R12
#define Blp MOVHU	(R8)(R19), R19
#define Blq MOVHU	(R8)(R21), R21
#define Blr MOVHU	(R8)(R22), R22
#define Bls MOVHU	(R8)(R26), R26
#define Blt MOVW	(R10)(R13), R13
#define Blu MOVW	(R10)(R14), R14
#define Blv MOVW	(R10)(R17), R17
#define Blw MOVW	(R10)(R20), R21
#define Blx MOVW	R20, (R10)(R21)
#define Bly ORR	R16<<5, R15, R15
#define Blz ORR	R23<<6, R24, R23
#define Bm MOVWU	R4, R4
#define Bn MOVD	168(R0), R4
#define Bo MOVD	R6, R1
#define Bp MOVW R3, 24(RSP)
#define Bq MOVW 24(RSP), R0
#define Br MOVD	32(R3), R4
#define Bs MOVWU	R3, R3
#define Bt RET	(R30)
#define Bu MOVD	ZR, R0
#define Bv MOVD	R4, R3
#define Bw CALL	(R2)
#define Bx MOVD	168(R0), R6
#define By MOVD	168(R3), R5
#define Bz MOVD	(R26), R2
#define Ca MOVWU	R11, R11
#define Cb MOVWU	R13, R13
#define Cc MOVD	R5, R4
#define Cd MOVWU	R2, R2
#define Ce SUB	$1, R5, R5
#define Cf CMP	R1, R3
#define Cg MOVWU	R19, R19
#define Ch SUB	$1, R3, R3
#define Ci MOVD	$1, R2
#define Cj MOVD	Ty1(SB), R1
#define Ck ADD	R3<<4, R4, R3
#define Cl MOVD	R6, 168(R0)
#define Cm MOVD	ZR, R1
#define Cn MOVD	32(R2), R3
#define Co SUB	$1, R6, R6
#define Cp JMP	a3
#define Cq MOVD	R3, R2
#define Cr MOVD	32(R0), R4
#define Cs MOVD	R0, R4
#define Ct CMP	R4, R3
#define Cu MOVD	R5, 168(R0)
#define Cv MOVWU	R14, R14
#define Cw MOVWU	R15, R15
#define Cx LDP	(R4), (R4, R26)
#define Cy MOVD	168(R2), R4
#define Cz MOVD	$1, R0
#define Da MOVWU	R16, R16
#define Db MOVD	168(R0), R5
#define Dc MOVW	(R3)(R4), R5
#define Dd JMP	a8
#define De MOVD	R3, R1
#define Df MOVD	ZR, R6
#define Dg MOVW R0, r0+24(FP)
#define Dh MOVW R1, 16(RSP)
#define Di CMP	R6, R3
#define Dj MOVD m+0(FP), R0
#define Dk MOVW	l3+20(FP), R4
#define Dl NO_LOCAL_POINTERS
#define Dm MOVW l0+8(FP), R1
#define Dn CMP	R5, R3
#define Do MOVW	(R3)(R5), R3
#define Dp MOVWU	R21, R21
#define Dq MOVD	32(R0), R2
#define Dr MOVD	m+0(FP), R4
#define Ds MOVD	R0, R3
#define Dt MOVWU	R22, R22
#define Du MOVD	32(R0), R5
#define Dv MOVD	104(RSP), R5
#define Dw MOVW l1+12(FP), R2
#define Dx MOVD	168(R0), R3
#define Dy MOVWU	R20, R20
#define Dz SUB	$1, R4, R3
#define Ea ADD	R5<<4, R4, R4
#define Eb MOVD	R4, R5
#define Ec ADD	R3<<4, R6, R3
#define Ed CMP	R7, R3
#define Ee MOVD	R5, R0
#define Ef MOVWU	R17, R17
#define Eg MOVD	112(RSP), R5
#define Eh MOVD	$1, R1
#define Ei MOVD	R3, 168(R2)
#define Ej MOVW	(R3)(R6), R3
#define Ek CMP	R5, R4
#define El JMP	cr
#define Em MOVW 32(RSP), R0
#define En MOVD	R6, R4
#define Eo JMP	ac
#define Ep MOVW l2+16(FP), R3
#define Eq MOVD	R3, R5
#define Er ADD	R4<<4, R3, R3
#define Es LDP	(R5), (R5, R26)
#define Et MOVD	R0, R2
#define Eu MOVD	R0, R6
#define Ev MOVD	R1, R5
#define Ew JMP	a2
#define Ex LDP	40(R0), (R4, R5)
#define Ey MOVD	R3, R4
#define Ez CMPW	$0, R0
#define Fa HINT	$0
#define Fb JMP	an
#define Fc MOVD	R4, 168(R3)
#define Fd MOVD	ZR, R8
#define Fe MOVWU	R26, R26
#define Ff LDP	40(R0), (R6, R7)
#define Fg MOVD	104(RSP), R6
#define Fh MOVD	168(R0), R7
#define Fi MOVD	R1, R0
#define Fj MOVD	Ty1(SB), R4
#define Fk MOVWU	R23, R23
#define Fl JMP	a5
#define Fm LDP	(R3), (R0, R26)
#define Fn MOVD	R0, R5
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
#define Fo MOVD	R7, 168(R0)
#define Fp MOVW	l0+8(FP), R5
#define Fq MOVWU	R24, R24
#define Fr MOVD	Ty0(SB), R1
#define Fs MOVD	Ty1(SB), R5
#define Ft MOVW	152(RSP), R6
#define Fu SUB	$1, R1, R1
#define Fv ADD	$4, R1, R1
#define Fw MOVD	96(RSP), R5
#define Fx SUB	$1, R5, R4
#define Fy CALL Fn20(SB)
#define Fz MOVBU	(R3)(R6), R6
#define Ga CALL	(R4)
#define Gb CALL Fn11(SB)
#define Gc JMP	a4
#define Gd MOVD	$2264400, R1
#define Ge MOVD	168(R2), R3
#define Gf MOVD	R4, 168(R2)
#define Gg MOVD	R4, R2
#define Gh MOVD	R7, R1
#define Gi MOVW	136(RSP), R4
#define Gj MOVW	l1+12(FP), R4
#define Gk MOVD	R5, R3
#define Gl MOVW	R7, (R4)(R6)
#define Gm MOVW	l0+8(FP), R8
#define Gn BNE	cj
#define Gp CALL Fn19(SB)
#define Gq CMP	R1, R0
#define Gr MOVBU	(R4)(R5), R5
#define Gs MOVD	(R26), R4
#define Gt MOVW	92(RSP), R1
#define Gu MOVW	92(RSP), R5
#define Gv MOVW	l0+8(FP), R4
#define Gw CSET	NE, R6
#define Gx MOVD	144(RSP), R4
#define Gy MOVD	R6, R3
#define Gz MOVD	Ty2(SB), R1
#define Ha MOVD	ZR, R9
#define Hb MOVW	(R4)(R5), R6
#define Hc MOVW	l2+16(FP), R2
#define Hd MOVWU	R3, R2
#define He STPW (R3, R4), 24(RSP)
#define Hf ADD	R3<<4, R5, R3
#define Hg CMP	R8, R3
#define Hh JMP	ap
#define Hi JMP	b9
#define Hj MOVD	$1, R6
#define Hk MOVD	R2, 168(R0)
#define Hl MOVD	Ty2(SB), R4
#define Hm MOVD	ZR, R10
#define Hn MOVW	84(RSP), R7
#define Ho MOVWU	R25, R25
#define Hp ADD	$1, R8, R8
#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp2 ·gcasmH2
#define Hq CALL Hp1(SB)
#define Hr CMP	R7, R4
#define Hs JMP	aq
#define Ht MOVD	104(RSP), R4
#define Hu MOVW	76(RSP), R8
#define Hv ADD	R4<<4, R5, R4
#define Hw CMP	R6, R5
#define Hx CMPW	$1, R6
#define Hy JMP	ao
#define Hz JMP	b0
#define Ia MOVD	$1, R5
#define Ib MOVD	$1, R8
#define Ic MOVD	32(R0), R6
#define Id MOVD	ZR, R5
#define Ie MOVW	92(RSP), R2
#define If JMP	a7
#define Ig JMP	a9
#define Ih JMP	aj
#define Ii JMP	ay
#define Ij MOVD	112(RSP), R4
#define Ik MOVD	112(RSP), R7
#define Il MOVD	232(RSP), R9
#define Im MOVD	R3, R6
#define In MOVD	R6, R7
#define Io MOVD	R9, R1
#define Ip JMP	ad
#define Iq JMP	af
#define Ir JMP	ai
#define Is JMP	b3
#define It LDP	40(R0), (R4, R6)
#define Iu MOVD	32(R2), R4
#define Iv MOVD	456(RSP), R13
#define Iw MOVD	96(RSP), R3
#define Ix MOVD	R1, R4
#define Iy MOVD	R2, R3
#define Iz MOVD	ZR, R3
#define Ja MOVW	l2+16(FP), R7
#define Jb MOVWU	R30, R30
#define Jc SUB	$1, R6, R5
#define Jd SUB	$1, R7, R7
#define Je TBZ	$63, R4, a0
#define Jf CMP	R3, R0
#define Jg CMP	R6, R4
#define Jh LDP	40(R0), (R3, R7)
#define Ji MOVD	$48, R7
#define Jj MOVD	120(RSP), R4
#define Jk MOVD	R5, 168(R3)
#define Jl MOVD	R7, R0
#define Jm MOVD	·_consts+8(SB), R6
#define Jn MOVW	(R4)(R7), R4
#define Jo MOVW	l1+12(FP), R5
#define Jp JMP	aa
#define Jq JMP	al
#define Jr JMP	am
#define Js JMP	at
#define Jt MOVD	$1, R3
#define Ju MOVD	192(RSP), R5
#define Jv MOVD	32(R4), R5
#define Jw MOVD	R5, R6
#define Jx MOVD	R7, R2
#define Jy MOVD	R7, R6
#define Jz MOVD	Ty1(SB), R6
#define Ka MOVW	(R3)(R5), R2
#define Kb SUB	$1, R9, R9
#define Kc JMP	ag
#define Kd JMP	ah
#define Ke JMP	au
#define Kf JMP	bj
#define Kg LDP	(R4), (R0, R26)
#define Kh LDP	40(R0), (R4, R7)
#define Ki MOVD	168(R0), R1
#define Kj MOVD	240(RSP), R6
#define Kk MOVD	R4, R6
#define Kl MOVW	104(RSP), R6
#define Km MOVW	108(RSP), R9
#define Kn MOVW	160(RSP), R11
#define Ko ADD	$1, R7, R7
#define Kp CMPW	$1, R7
#define Kq CMPW	R21, R22
#define Kr JMP	as
#define Ks JMP	bu
#define Kt JMP	cg
#define Ku LDP	40(R0), (R5, R6)
#define Kv MOVD	$1, R7
#define Kw MOVD	$4, R2
#define Kx MOVW	(R3)(R5), R6
#define Ky MOVW	(R5)(R3), R3
#define Kz MOVW	132(RSP), R10
#define La MOVW	l0+8(FP), R7
#define Lb CMP	R1, R4
#define Lc CMP	R1, R5
#define Ld JMP	ae
#define Le JMP	aw
#define Lf JMP	b7
#define Lg JMP	bh
#define Lh MOVD	128(RSP), R6
#define Li MOVD	280(RSP), R8
#define Lj MOVD	R5, 168(R2)
#define Lk MOVD	ZR, R14
#define Ll MOVD	ZR, R4
#define Lm MOVW	148(RSP), R7
#define Ln SUB	$1, R1, R3
#define Lo ADD	R3<<4, R7, R3
#define Lp ADD	R6<<4, R5, R5
#define Lq CMP	R10, R5
#define Lr CMP	R9, R3
#define Lt CMPW	R8, R7
#define Lu JMP	ax
#define Lv JMP	b5
#define Lw JMP	b8
#define Lx JMP	bn
#define Ly MOVD	120(RSP), R3
#define Lz MOVD	144(RSP), R6
#define Ma MOVD	216(RSP), R7
#define Mb MOVD	288(RSP), R11
#define Mc MOVD	R5, R2
#define Md MOVW	124(RSP), R15
#define Me MOVW	76(RSP), R7
#define Mf MOVW	92(RSP), R7
#define Mg SUB	$1, R6, R1
#define Mh BNE	ab
#define Mi BNE	am
#define Mj CMPW	$1, R5
#define Mk JMP	a6
#define Ml JMP	b1
#define Mm JMP	b4
#define Mn MOVD	112(RSP), R6
#define Mo MOVD	296(RSP), R9
#define Mp MOVD	R0, R9
#define Mq MOVD	R3, R7
#define Mr MOVD	R6, R5
#define Ms MOVW	156(RSP), R8
#define Mt MOVW	l0+8(FP), R9
#define Mu MOVW	l1+12(FP), R10
#define Mv ADD	$1, R9, R9
#define Mw BNE	b3
#define Mx CMPW	$1, R9
#define My JMP	ak
#define Mz JMP	av
#define Na JMP	bk
#define Nb MOVD	120(RSP), R5
#define Nc MOVD	152(RSP), R5
#define Nd MOVD	152(RSP), R8
#define Ne MOVD	168(R0), R8
#define Nf MOVD	168(R4), R6
#define Ng MOVD	216(RSP), R20
#define Nh MOVD	304(RSP), R7
#define Ni MOVD	312(RSP), R6
#define Nj MOVD	464(RSP), R7
#define Nk MOVD	R2, (R9)(R1)
#define Nl MOVD	R5, R8
#define Nm MOVD	R7, R3
#define Nn MOVD	Ty2(SB), R6
#define No MOVD	ZR, R15
#define Np MOVW	(R3)(R4), R3
#define Nq MOVW	(R3)(R5), R5
#define Nr MOVW	(R3)(R7), R3
#define Ns MOVW	(R9)(R2), R3
#define Nt MOVW	R7, (R3)(R6)
#define Nu MOVW	l2+16(FP), R0
#define Nv MOVW R0, r0+16(FP)
#define Nw SUB	$1, R5, R1
#define Nx ADD	$1, R10, R10
#define Ny CALL Fn22(SB)
#define Nz CALL ·Fn241(SB)
#define Oa CMP	R7, R6
#define Ob CMPW	R16, R7
#define Oc JMP	b6
#define Od MOVD	160(RSP), R7
#define Oe MOVD	256(RSP), R9
#define Of MOVD	288(RSP), R8
#define Og MOVD	32(R0), R7
#define Oh MOVD	R5, 104(RSP)
#define Oi MOVD	Ty0(SB), R4
#define Oj MOVD	ZR, R13
#define Ok MOVW	(R3)(R4), R4
#define Ol MOVW	(R3)(R8), R3
#define Om MOVW	(R4)(R5), R4
#define On MOVW	(R5)(R8), R9
#define Oo MOVW	104(RSP), R11
#define Op MOVW	116(RSP), R12
#define Oq MOVW	128(RSP), R2
#define Or MOVW	152(RSP), R2
#define Os MOVW	R4, (R9)(R2)
#define Ot MOVWU	R2, R6
#define Ou SUB	$1, R1, R6
#define Ov ADD	$1, R5, R5
#define Ow ADD	$4, R2, R2
#define Ox ADD	R7, R6, R6
#define Oy BEQ	ao
#define Oz BNE	a4
#define Pa BNE	af
#define Pb CMPW	R6, R5
#define Pc JMP	bd
#define Pd MOVD	$1, R13
#define Pe MOVD	112(RSP), R8
#define Pf MOVD	128(RSP), R3
#define Pg MOVD	128(RSP), R7
#define Ph MOVD	168(R4), R5
#define Pi MOVD	184(RSP), R6
#define Pj MOVD	216(RSP), R12
#define Pk MOVD	224(RSP), R5
#define Pl MOVD	352(RSP), R12
#define Pm MOVD	R0, R7
#define Pn MOVD	R2, R4
#define Po MOVD	R7, R4
#define Pp MOVD	R8, R1
#define Pq MOVW	(R2)(R6), R6
#define Pr MOVW	(R4)(R6), R4
#define Ps MOVW	124(RSP), R8
#define Pt MOVW	172(RSP), R6
#define Pu MOVW	72(RSP), R1
#define Pv MOVW	96(RSP), R1
#define Pw MOVW	R5, R5
#define Px MOVW	R6, 64(R0)
#define Py MOVW	R6, R6
#define Pz MOVW	l0+8(FP), R6
#define Qa MOVW	l1+12(FP), R6
#define Qb MOVW	l4+24(FP), R5
#define Qc MOVWU	R0, R0
#define Qd ADD	$12, R1, R6
#define Qe ADD	$8, R0, R6
#define Qf CMP	R4, R0
#define Qg JMP	a1
#define Qh JMP	az
#define Qi JMP	bb
#define Qj JMP	br
#define Qk JMP	by
#define Ql MOVBU	(R5)(R7), R7
#define Qm MOVBU	(R5)(R8), R8
#define Qn MOVD	136(RSP), R5
#define Qo MOVD	168(R2), R5
#define Qp MOVD	168(RSP), R6
#define Qq MOVD	184(RSP), R3
#define Qr MOVD	192(RSP), R3
#define Qs MOVD	224(RSP), R7
#define Qt MOVD	248(RSP), R4
#define Qu MOVD	472(RSP), R11
#define Qv MOVD	R10, R1
#define Qw MOVD	R10, R2
#define Qx MOVD	R4, R7
#define Qy MOVD	Ty2(SB), R5
#define Qz MOVD	ZR, (R7)(R2)
#define Ra MOVD	ZR, R12
#define Rb MOVD	ZR, R26
#define Rc MOVD	ZR, R7
#define Rd MOVW	(R5)(R6), R7
#define Re MOVW	(R6)(R12), R12
#define Rf MOVW	(R6)(R7), R7
#define Rg MOVW	100(RSP), R10
#define Rh MOVW	124(RSP), R17
#define Ri MOVW	180(RSP), R14
#define Rj MOVW	268(RSP), R5
#define Rk MOVW	80(RSP), R1
#define Rl MOVW	80(RSP), R9
#define Rm MOVW	84(RSP), R11
#define Rn MOVW	88(RSP), R8
#define Ro MOVW	R0, R6
#define Rp MOVW	R6, (R3)(R5)
#define Rq MOVW	ZR, (R4)(R6)
#define Rr SUB	$1, R7, R6
#define Rs ADD	$8, R1, R4
#define Rt BEQ	b3
#define Ru BNE	ad
#define Rv BNE	bh
#define Rw CMP	R7, R5
#define Rx CMPW	$1, R11
#define Ry CMPW	$9, R5
#define Rz CMPW	R8, R10
#define Sa CSET	NE, R5
#define Sb JMP	ab
#define Sc JMP	ar
#define Sd JMP	be
#define Se JMP	bg
#define Sf LDP	40(R0), (R7, R8)
#define Sg MOVBU	(R3)(R11), R11
#define Sh MOVBU	(R5)(R6), R6
#define Si MOVD	$4, R6
#define Sj MOVD	120(RSP), R7
#define Sk MOVD	136(RSP), R3
#define Sl MOVD	136(RSP), R6
#define Sm MOVD	208(RSP), R7
#define Sn MOVD	208(RSP), R8
#define So MOVD	224(RSP), R19
#define Sp MOVD	232(RSP), R17
#define Sq MOVD	240(RSP), R16
#define Sr MOVD	248(RSP), R15
#define Ss MOVD	256(RSP), R14
#define St MOVD	264(RSP), R13
#define Su MOVD	272(RSP), R12
#define Sv MOVD	296(RSP), R6
#define Sw MOVD	80(RSP), R4
#define Sx MOVD	88(RSP), R5
#define Sy MOVD	88(RSP), R7
#define Sz MOVD	R1, R6
#define Ta MOVD	R11, R1
#define Tb MOVD	R6, R0
#define Tbnd ·gcasmTrapBounds
#define Tc MOVD	R6, R2
#define Td MOVD	R8, (R4)(R6)
#define Te MOVD	R9, R6
#define Tf MOVD	ZR, R17
#define Tg MOVW	(R4)(R6), R7
#define Th MOVW	(R4)(R8), R8
#define Ti MOVW	(R5)(R12), R12
#define Tj MOVW	(R5)(R7), R7
#define Tk MOVW	100(RSP), R7
#define Tl MOVW	120(RSP), R2
#define Tm MOVW	152(RSP), R5
#define Tn MOVW	68(RSP), R9
#define To MOVW	76(RSP), R9
#define Tp MOVW	80(RSP), R0
#define Tq MOVW	84(RSP), R8
#define Tr MOVW	R7, 64(R0)
#define Ts MOVW	l1+12(FP), R3
#define Tsig ·gcasmTrapIndirectSig
#define Tt MOVW	l4+24(FP), R1
#define Tu MOVW	l5+28(FP), R6
#define Tv MOVW l3+20(FP), R4
#define Tw ORR	$4, R8, R8
#define Tx SUB	$1, R1, R5
#define Ty SUB	$1, R8, R8
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Tz ADD	$1, R8, R5
#define Ua ADD	$16, R0, R6
#define Ub ADD	$4, R3, R4
#define Uc ADD	$8, R1, R2
#define Ud AND	$31, R5, R5
#define Ue BEQ	a1
#define Uf BHS	cj
#define Ug BNE	ag
#define Uh BNE	ao
#define Ui BNE	b5
#define Uj CALL Fn278(SB)
#define Uk CMPW	$1, R8
#define Ul CMPW	$10, R1
#define Um CMPW	R5, R7
#define Un JMP	bf
#define Uo JMP	bv
#define Up JMP	cs
#define Uq LDP	40(R0), (R4, R10)
#define Ur MOVD	$-1, R25
#define Us MOVD	$1, R11
#define Ut MOVD	160(RSP), R12
#define Uu MOVD	168(R2), R1
#define Uv MOVD	240(RSP), R13
#define Uw MOVD	240(RSP), R5
#define Ux MOVD	256(RSP), R4
#define Uy MOVD	464(RSP), R12
#define Uz MOVD	96(RSP), R7
#define Va MOVD	R3, 96(RSP)
#define Vb MOVD	R5, 168(R4)
#define Vc MOVD	R5, R9
#define Vd MOVD	R7, R10
#define Ve MOVD	R8, R4
#define Vf MOVD	Ty0(SB), R5
#define Vg MOVD	Ty5(SB), R4
#define Vh MOVW	(R2)(R3), R4
#define Vi MOVW	(R2)(R3), R5
#define Vj MOVW	(R3)(R7), R8
#define Vk MOVW	(R4)(R6), R8
#define Vl MOVW	(R4)(R8), R9
#define Vm MOVW	(R5)(R7), R5
#define Vn MOVW	(R5)(R7), R8
#define Vo MOVW	100(RSP), R15
#define Vp MOVW	100(RSP), R9
#define Vq MOVW	112(RSP), R12
#define Vr MOVW	156(RSP), R7
#define Vs MOVW	72(RSP), R11
#define Vt MOVW	R8, 64(R0)
#define Vu MOVW	R8, 76(RSP)
#define Vv MOVW	l2+16(FP), R10
#define Vw MOVW	l2+16(FP), R6
#define Vx MOVW	l2+16(FP), R9
#define Vy MOVW	l3+20(FP), R30
#define Vz SUB	$1, R1, R4
#define Wa BEQ	aa
#define Wb BEQ	ai
#define Wc BHS	ae
#define Wd BHS	ap
#define We BNE	a1
#define Wf BNE	a2
#define Wg BNE	ai
#define Wh BNE	ax
#define Wi BNE	b9
#define Wj CALL Hp2(SB)
#define Wk CMP	R11, R3
#define Wl CMPW	$1, R10
#define Wm CMPW	$10, R5
#define Wn CMPW	$126, R5
#define Wo CMPW	$3, R7
#define Wp CMPW	$9, R4
#define Wq CMPW	$9, R7
#define Wr JMP	b2
#define Ws JMP	cj
#define Wt JMP	cn
#define Wu LDP	40(R0), (R6, R9)
#define Wv MOVBU	(R3)(R5), R6
#define Ww MOVBU	(R3)(R8), R8
#define Wx MOVD	$1, R12
#define Wy MOVD	$1, R25
#define Wz MOVD	$1, R4
#define Xa MOVD	104(RSP), R3
#define Xb MOVD	112(RSP), R2
#define Xc MOVD	128(RSP), R4
#define Xd MOVD	152(RSP), R9
#define Xe MOVD	168(R0), R9
#define Xf MOVD	168(R3), R4
#define Xg MOVD	208(RSP), R10
#define Xh MOVD	216(RSP), R9
#define Xi MOVD	224(RSP), R8
#define Xj MOVD	264(RSP), R6
#define Xk MOVD	272(RSP), R3
#define Xl MOVD	448(RSP), R14
#define Xm MOVD	96(RSP), R6
#define Xn MOVD	R0, R11
#define Xo MOVD	R2, R5
#define Xp MOVD	R3, 136(RSP)
#define Xq MOVD	R4, R10
#define Xr MOVD	R9, R0
#define Xs MOVD	Ty0(SB), R6
#define Xt MOVD	Ty1(SB), R3
#define Xu MOVD	Ty5(SB), R1
#define Xv MOVD	ZR, R11
#define Xw MOVH	R2, (R3)(R1)
#define Xx MOVW	(R2)(R4), R1
#define Xy MOVW	(R3)(R6), R7
#define Xz MOVW	(R4)(R9), R9
#define Ya MOVW	(R5)(R8), R8
#define Yb MOVW	(R6)(R8), R8
#define Yc MOVW	104(RSP), R10
#define Yd MOVW	116(RSP), R20
#define Ye MOVW	116(RSP), R7
#define Yf MOVW	128(RSP), R6
#define Yg MOVW	72(RSP), R5
#define Yh MOVW	84(RSP), R4
#define Yi MOVW	88(RSP), R2
#define Yj MOVW	R2, (R4)(R1)
#define Yk MOVWU	124(RSP), R2
#define Yl MOVWU	R2, R8
#define Ym SUB	$1, R1, R7
#define Yn SUB	$1, R4, R1
#define Yo SUB	$48, R2, R1
#define Yp TBZ	$63, R3, a0
#define Yq ADD	$1, R11, R11
#define Yr ADD	$16, R1, R2
#define Ys ADD	$8, R1, R6
#define Yt ADD	R5<<4, R6, R5
#define Yu ADD	R6, R8, R10
#define Yv ADD	R9, R8, R5
#define Yw AND	$3, R10, R10
#define Yx BEQ	al
#define Yy BHS	ag
#define Yz BHS	an
#define Za BNE	a9
#define Zb BNE	ak
#define Zc BNE	ap
#define Zd BNE	at
#define Ze BNE	au
#define Zf BNE	az
#define Zg BNE	be
#define Zh BNE	bz
#define Zi CMP	R9, R5
#define Zj CMPW	$1, R3
#define Zk CMPW	$5, R7
#define Zl CMPW	$96, R2
#define Zm CMPW	R16, R17
#define Zn CMPW	R5, R8
#define Zo JMP	ba
#define Zp JMP	bx
#define Zq JMP	c0
#define Zr JMP	d6
#define Zs JMP	ee
#define Zt LDP	40(R0), (R5, R7)
#define Zu LSR	$5, R3, R5
#define Zv MOVB	R5, (R4)(R10)
#define Zw MOVBU	(R2)(R7), R7
#define Zx MOVBU	(R4)(R6), R6
#define Zy MOVD	$-1, R2
#define Zz MOVD	$1, R17

TEXT ·Fn105(SB), $288-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AaB;MOVW	R6, 152(RSP);Akt;Tr;Ag2;MOVD	R8, 240(RSP);On;CMPW	$254, R9;Abd;MOVD	R5, 248(RSP);AaL;Ha;JMP	dw;a1:;ADD	$41, R3, R7;Aw;Ql;Kp;BEQ	a7;ADD	$38, R3, R7;Aw;Ql;Kp;BEQ	a6;ADD	$24, R2, R7;Aw;Vm;Au;Bb;AbG;Zi;BHS	dv;Ea;Cx;Vf;Ek;BNE	du;BhP;MOVD	R7, 232(RSP);Ai;Bl;Ah;Ba;Cn;Cy;AkY;Ag;Aey;As;Asr;Wv;TBNZ	$0, R6, a2;Awi;Aep;Aw2;ADD	$14, R1, R9;MOVWU	R7, R10;BbX;Ao;Asy;Ax;MOVD	R8, 200(RSP);Be;MOVD	R9, 192(RSP);Ks;a2:;Kj;Xy;MOVBU	R7, R8;ADD	$13, R1, R9;Be;AhV;Rz;BHS	ai;BdK;ADD	$8, R1, R11;Ca;Bb2;Bu;AdC;Eo;a3:;MOVW	108(RSP), R1;ADD	$42, R1, R1;Bj;MOVBU	(R3)(R1), R1;Afj;AcB;MOVD	240(RSP), R1;MOVW	(R3)(R1), R5;CBZW	R5, aa;Qa;AoT;Ao;MOVD	$2, R7;Beg;Pz;ADD	$17, R6, R6;Ao;Fz;CBZW	R6, a4;At;Ft;Eh;Dd;a4:;Ce;Aj3;At;Ft;Eh;Dd;a5:;Am;Fv;Bj;MOVD	$42, R5;Bea;At;Ft;Eh;Dd;a6:;Ow;Cd;MOVD	$38, R3;MOVH	R3, (R5)(R2);ADD	$12, R1, R1;Bj;MOVBU	(R5)(R1), R2;ORR	$16, R2, R2;MOVB	R2, (R5)(R1);Ig;a7:;AkG;Bj;MOVD	$40, R2;Am0;Eh;a8:;Px;Bb;Fi;Dg;Bt;a9:;Eh;Dd;aa:;At;Ft;Cm;Dd;ab:;Ag;Gg;AmM;En;Gk;Cz;Ar1;Pk;Kj;MOVD	R12, R10;AsI;MOVD	R11, R8;Ars;ac:;AgX;Au;TBZ	$63, R4, ad;MOVW	R12, 164(RSP);Bh8;BcT;Bhg;Bih;At;Av;Al;Aj;Ak;Ag;Ba;Xk;Pk;Kj;AjH;Auc;Xh;BgK;Ars;AnB;Cs;Tp;ad:;Ty;Rz;Abg;AqJ;TBNZ	$4, R8, al;ae:;MOVW	(R3)(R11), R5;ADD	R10<<2, R5, R5;As;Do;Au;Gf;At;Aq;Af;An;Bp;Apr;Em;Dr;Jv;Nf;CBZW	R0, af;Ma;AhY;Hp;MOVB	R8, (R5)(R7);Af2;Aau;Bav;MOVBU	R8, R12;All;BLO	ab;My;af:;MOVD	224(RSP), R3;MOVBU	(R5)(R3), R7;Ai1;TBNZ	$1, R8, ah;Tp;Apu;Ag;Gg;Xh;Gk;En;Pk;Kj;Ir;ag:;Ma;Af2;My;ah:;AND	$254, R7, R7;MOVB	R7, (R5)(R3);Tp;CBNZW	R0, aj;Ag;Gg;Xh;Gk;En;Pk;Kj;ai:;AqI;Jr;aj:;Ma;Af2;ak:;MOVBU	(R5)(R7), R12;MOVW	(R5)(R9), R7;Gg;Gk;En;Pk;Hy;al:;CBNZW	R0, ao;MOVD	$239, R10;AND	R10, R8, R7;AlB;am:;TBNZ	$1, R7, aq;Am;Fv;Bj;MOVD	$2, R8;MOVH	R8, (R3)(R1);MOVW	(R3)(R6), R1;Fu;MOVW	R1, (R3)(R6);MOVBU	(R3)(R9), R6;CMPW	R1, R6;AcE;At;Ft;Eh;Dd;an:;AND	$252, R7, R7;AlB;At;Ft;Eh;Dd;ao:;MOVBU	R12, R1;CMPW	R1, R7;Zc;MOVBU	(R3)(R5), R1;AND	$254, R1, R1;Afz;ap:;Am;Fv;Bj;MOVD	$3, R5;Bea;At;Ft;Ig;aq:;Ad5;Aoj;Ac7;CBNZW	R9, ar;Akz;Be;AhW;CBNZW	R9, ar;ADD	$46, R7, R9;Be;AhW;Mx;AcN;ar:;MOVD	R8, 216(RSP);Avr;Ag5;Amn;Am7;SUB	$10, R11, R11;CBNZW	R11, as;Awh;Ca;BkC;AaR;AxP;MOVB	R12, (R3)(R11);Js;as:;AyF;Abl;Awh;Ca;BkC;AaR;AxP;MOVB	R12, (R3)(R11);ADD	$8, R9, R12;Bk;Ata;Au;Gf;Bkp;Ahz;AeX;Ck;Fm;Xt;Jf;AcR;Bb1;Ai;At;Io;Ar;Ah;Aa;Ay;Air;Dc;Bx;Wm;Ze;Aiq;AqI;Ko;AeG;AlB;Ag;Et;Pk;Ad5;Al9;Avr;Xq;En;Kj;at:;ADD	$8, R9, R11;Ca;BeK;Au;Gf;AzO;Wk;AeW;Ck;Fm;Xt;Jf;Abn;Ai;At;Io;Ar;Ah;Aa;Ay;Bx;Air;au:;Fp;ADD	$14, R5, R7;Aw;MOVH	ZR, (R3)(R7);Xi;Ac7;TBNZ	$4, R9, ax;Km;AaU;Az;AlD;CBNZW	R10, av;ADD	$46, R9, R10;Az;AlD;Wl;Wh;av:;Am;Aoy;Az;Ajb;Co;Cl;AhP;AcT;BHS	bo;Ec;Ap;Nn;Di;AcQ;MOVD	R7, 200(RSP);Bz;Bw;Ag;ADD	$15, R1, R2;Ts;ADD	$8, R3, R4;Aa;Du;Bx;Cd;MOVD	R2, 192(RSP);Bm;Bc0;Hz;aw:;At;Ft;Cm;Dd;ax:;MOVD	216(RSP), R1;MOVBU	(R3)(R1), R1;Afj;BEQ	ay;En;Cm;Ft;Dd;ay:;ADD	$13, R5, R1;Bj;MOVB	ZR, (R3)(R1);Am;Fv;Bj;MOVH	ZR, (R3)(R1);MOVBU	(R3)(R8), R1;MOVD	240(RSP), R2;Ana;AND	$252, R1, R1;AhB;CSET	NE, R2;ORR	R2, R1, R1;AqE;En;Ft;Ig;az:;Aen;MOVW	R9, 144(RSP);Gs;De;Ar;Ga;Aa;Du;Adm;MOVBU	(R5)(R3), R4;Si;AaA;Ag9;Aeg;Wq;Kv;Aql;ADD	R6, R4, R4;Bx;MOVB	R4, (R5)(R3);Ag;Aip;Ts;Arp;b0:;Co;TBZ	$63, R6, b1;MOVD	R5, 264(RSP);Bo;Al;Aj;Ak;Ag;Aip;Ts;Arp;Adu;Eu;Aa;b1:;Sm;Vn;CMPW	$32, R8;Aa7;AhI;Ui;b2:;MOVBU	(R5)(R2), R9;AhI;Mw;Hm;Mm;b3:;AaU;Yw;b4:;MOVB	R10, (R5)(R2);MOVW	(R5)(R4), R5;Co;Cl;AhP;Lq;AeV;Yt;Es;Jz;Hw;BEQ	az;JMP	bl;b5:;ADD	$17, R1, R4;Bm;Kv;MOVB	R7, (R5)(R4);ADD	$13, R1, R4;Bm;Bc2;MOVBU	(R5)(R4), R7;MOVB	R7, 71(RSP);MOVB	ZR, (R5)(R4);Ary;On;Ah2;CBNZW	R10, b6;Ar;Hm;Lw;b6:;Rs;Bm;Bc1;AdY;Bm;AdY;Jc;Cu;Cq;Bv;Af;An;Bp;Apr;Em;Dr;Jv;Aaf;AhX;MOVD	168(R4), R8;Af2;Aau;CBZW	R0, b7;MOVW	R0, 140(RSP);Ac4;b7:;MOVBU	R7, R3;Ag;En;MOVBU	71(RSP), R7;AsJ;Amp;Et;Amv;Aa;Ts;Ary;b8:;MOVD	232(RSP), R11;AgC;Co;Cl;AzJ;Afh;BHS	bg;Yt;Es;Xs;Hw;Afa;Bhf;MOVW	R9, 156(RSP);BhG;Bz;De;Bw;Ba;Ge;CBZW	R0, b9;MOVD	32(R2), R1;Zo;b9:;BiV;Gf;At;Ag;Aq;MOVD	$7197328, R3;Af;An;Bp;CALL ·Fn105(SB);Em;Dr;Jv;Nf;CBZW	R0, bb;Gg;Bd;Gy;ba:;Air;MOVBU	71(RSP), R7;MOVB	R7, (R1)(R4);Pn;Ev;Im;Ag;Bbj;Pc;bb:;Ag;ADD	$15, R1, R2;Cd;MOVB	ZR, (R5)(R2);Al6;MOVH	ZR, (R5)(R2);Bbj;MOVBU	(R5)(R2), R3;AND	$254, R3, R3;MOVW	160(RSP), R7;ORR	R7, R3, R3;MOVB	R3, (R5)(R2);Ad5;ADD	$46, R7, R7;Aw;Ql;Kp;BEQ	bc;Am;Fv;Bj;Kv;MOVH	R7, (R5)(R1);ORR	$2, R3, R1;MOVB	R1, (R5)(R2);Bf;En;Ft;Ig;bc:;MOVW	156(RSP), R3;BfZ;CMPW	R7, R3;BEQ	be;bd:;Adn;MOVH	ZR, (R5)(R7);Bf;MOVD	R2, R8;Gk;Ev;Lu;be:;Am;Fv;Bj;MOVD	$46, R2;Am0;Bf;En;Ft;Ig;bf:;Ee;Bo;Ad;Ac;bg:;Ab;bh:;Bf2;bi:;AvJ;TBZ	$63, R1, bj;MOVW	R10, 176(RSP);MOVD	R5, 256(RSP);MOVW	R7, 136(RSP);Bf;Al;Aj;Ak;Dr;ArC;Aaf;AjA;Af2;MOVW	176(RSP), R10;Bi;Bf2;bj:;Ko;MOVB	R7, (R5)(R6);MOVBU	R7, R8;Bav;AhL;BLS	bk;Al1;AdZ;ADD	R8<<2, R6, R6;Ao;MOVW	(R5)(R6), R3;Tx;Vb;Bf;Ag;Aq;Af;An;Bp;Apr;Em;Dr;Jv;Aaf;AhX;MOVD	168(R4), R8;Af2;Aau;CBNZW	R0, bh;Bf2;Lf;bk:;AiI;Lf;bl:;Ee;Bo;Ad;Ac;bm:;Ab;bn:;Ae;Bo;Ad;Ac;bo:;Ab;bp:;De;Ad;Ac;bq:;Ab;br:;De;Ad;Ac;bs:;Ab;bt:;AuP;MOVW	R4, 128(RSP);Ai;At;Gh;Ar;Ah;Ba;Cn;MOVD	192(RSP), R9;MOVBU	(R3)(R9), R4;AqX;Yf;SUB	R6, R5, R5;Kl;Abt;Hj;CSEL	EQ, R5, R6, R5;ADD	R5, R4, R4;Qo;MOVB	R4, (R3)(R9);Ag;Aaf;Aep;Arr;Bbh;Cc;Pk;bu:;SUB	$1, R4, R11;TBZ	$63, R11, bv;BcT;At;Ta;Al;Aj;Ak;Ag;Ba;Xk;Pk;Aaf;Aep;Arr;MOVD	192(RSP), R9;Bbh;Xn;bv:;MOVW	(R3)(R10), R12;CMPW	$32, R12;BEQ	bw;CMPW	$9, R12;Zh;bw:;MOVBU	(R3)(R6), R4;CMPW	$9, R12;BNE	bx;Oj;Qk;bx:;ADD	$1, R4, R13;AND	$3, R13, R13;by:;MOVB	R13, (R3)(R6);Ol;Aes;MOVD	R11, 168(R2);LDP	40(R2), (R11, R13);CMP	R13, R3;BHS	cs;Ao8;Fm;Xt;Jf;AeN;El;bz:;MOVW	108(RSP), R4;ADD	$5, R4, R6;Ao;Fz;Hx;BNE	c0;ADD	$39, R4, R6;Ao;Fz;CBNZW	R6, c0;Awg;Ao;AqK;Ale;BLO	c0;SUB	$10, R12, R9;CBZW	R9, c0;Ak9;BNE	cn;c0:;CMPW	$94, R12;BGT	cf;SUB	$35, R12, R6;Py;CMP	$27, R6;BHI	cd;MOVD $·Fn105_jt3460(SB), R0;BiH;Bd5;AhO;WORD $0xD29D9E7B;WORD $0xF2A004FB;WORD $0xF2C4755B;JMP c1;WORD $0xD281293B;WORD $0xF2A673BB;WORD $0xF2C0B01B;JMP cg;WORD $0xD281A9FB;WORD $0xF2A0AD5B;WORD $0xF2CAD55B;JMP c2;WORD $0xD28769BB;WORD $0xF2A0A9BB;WORD $0xF2CC555B;JMP c3;WORD $0xD28D2ABB;WORD $0xF2BEB3FB;WORD $0xF2DAB53B;JMP c4;WORD $0xD299DE1B;WORD $0xF2BEB5BB;WORD $0xF2D9B53B;JMP c5;WORD $0xD28D4C9B;WORD $0xF2B93B3B;WORD $0xF2DDD53B;JMP ca;WORD $0xD29F0C7B;WORD $0xF2A7BA9B;WORD $0xF2CA701B;JMP cb;WORD $0xD291EA3B;WORD $0xF2A7BCDB;WORD $0xF2DBF01B;JMP cc;c1:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn112(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;c2:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL ·Fn109(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;c3:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL ·Fn114(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;c4:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL ·Fn115(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;c5:;Awf;As;Wv;Afm;BHI	c9;ADD	$18, R4, R6;Ao;Fz;Ayf;ADD	$19, R4, R6;Ao;Fz;Ayf;ADD	$23, R4, R6;Ao;Fz;Ayf;ADD	$24, R4, R6;Ao;Fz;Hx;BNE	c8;c6:;Awi;Ao;AqK;Hp;Api;MOVB	R8, (R3)(R6);Aw2;Ax;Ol;SUB	$1, R11, R9;MOVD	R9, 168(R2);LDP	40(R2), (R9, R11);Wk;BHS	dt;ADD	R3<<4, R9, R3;Fm;Xt;Jf;BNE	ds;Ass;AmG;AsF;Ai;At;Gh;Ar;Ah;Aa;Ay;Aru;Dc;SUB	$48, R5, R6;Fh;Abt;BLS	c7;Ib;Df;JMP	cw;c7:;Eh;JMP	cu;c8:;At;Ft;Agc;Cm;Dd;c9:;At;Ft;Agc;Cm;Dd;ca:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn116(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;cb:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn113(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;cc:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn111(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;cd:;SUB	$10, R12, R6;CBZW	R6, ce;Afm;BNE	cg;ce:;ADD	$27, R4, R6;Ao;Fz;Hx;BNE	cg;ADD	$4, R7, R5;As;MOVD	$27, R7;Bef;At;Ft;Agc;Eh;Dd;cf:;SUB	$95, R12, R6;CBZW	R6, cm;Hx;BEQ	cl;Ayy;BEQ	ck;cg:;SUB	$10, R12, R6;CBZW	R6, ch;Afm;BNE	ci;ch:;Kj;Agc;Hs;ci:;ADD	$45, R4, R6;Ao;Fz;Hx;BEQ	cj;Kj;Agc;Hs;cj:;SUB	$1, R11, R3;Ei;At;Jx;Af;An;CALL ·Fn117(SB);Bq;Bc;Xf;Ft;Bi;Ae;Dd;ck:;AaO;Lj;At;MOVD	$126, R2;Nm;Af;An;He;CALL ·Fn108(SB);Em;Ai4;MOVD	168(R5), R4;Ft;Bi;Ee;Dd;cl:;AaO;Lj;At;MOVD	$96, R2;Nm;Af;An;He;CALL ·Fn108(SB);Em;Ai4;MOVD	168(R5), R4;Ft;Bi;Ee;Dd;cm:;AaO;Lj;At;Jx;Bv;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn110(SB);Em;Dr;Ph;Ft;Bi;Bf;Cc;Dd;cn:;ADD	$4, R7, R4;Bm;MOVD	$5, R5;Beb;ADD	$17, R1, R4;Bm;AfA;CBNZW	R4, cq;Ads;Dc;AoO;Aw;Vj;Zn;BEQ	co;AkK;Bj;As7;JMP	cp;co:;Bdq;Rs;BiT;Bm;Amw;ADD	R5, R5, R8;AhC;Aq4;CSEL	NE, R8, R5, R5;BhX;BeM;Bdm;LSL	$2, R5, R3;At;Cq;Af;An;Ahu;Bq;Bc;Br;MOVD	168(R3), R11;Pk;BgX;Uw;Hb;Cq;Bv;Bi;Cc;Mr;Adq;cp:;ADD	$1, R5, R7;MOVW	R7, (R3)(R4);ADD	R5<<2, R1, R1;Bj;Wz;MOVW	R4, (R3)(R1);AqK;cq:;SUB	$4, R8, R1;MOVB	R1, (R3)(R6);At;Ft;Agc;Ig;cr:;De;Ad;Ac;cs:;Ab;ct:;Pp;cu:;MOVW	R1, 124(RSP);BiX;TBZ	$63, R5, cv;MOVD	R3, 248(RSP);Bd;Al;Aj;Ak;AtZ;MOVD	248(RSP), R3;Aru;Fn;Aa;cv:;Adp;AlF;Ko;AeG;MOVB	R7, (R3)(R6);Sm;Nr;Ce;Cu;Aly;Hg;BHS	dr;Hf;Ap;Fs;Dn;BNE	dq;Ai;Am;Ar;Ah;Aa;Ay;Aru;Dc;SUB	$48, R5, R6;Fh;Ps;Hp;Ak4;BLO	ct;AhI;BHI	cz;Uk;CSET	HI, R6;cw:;CMPW	$41, R5;BEQ	cx;ApZ;BNE	cy;cx:;MOVD	224(RSP), R9;AhV;Nx;Yw;MOVB	R10, (R3)(R9);Xg;Ajb;Jd;Fo;LDP	40(R0), (R7, R11);Wk;BHS	dp;Lo;Ap;Cj;Cf;BNE	do;MOVW	R5, 96(RSP);MOVW	R8, 120(RSP);MOVW	R6, 116(RSP);Ai;Am;Ar;Ah;Aa;Ay;Bn;Cm;JMP	d1;cy:;Et;Po;Jp;cz:;Et;Po;Jp;d0:;Ava;Avf;Ai;Am;Ar;Ah;AqV;Ajt;AvP;MOVW	92(RSP), R4;Wp;Wz;CSEL	EQ, R3, R4, R3;Aa;Cr;Db;AnL;ADD	R3, R6, R1;Bv;Cc;d1:;Bg8;Au;TBZ	$63, R4, d2;MOVD	R3, 264(RSP);Av;Al;Aj;Ak;AjR;MOVD	264(RSP), R3;Cs;Aa;d2:;Al8;Kx;SUB	$9, R6, R7;Kp;BGT	d3;CBZW	R7, d5;BNE	d4;JMP	d8;d3:;Wo;BLE	d9;CMPW	$4, R7;BEQ	d8;d4:;ApX;BNE	d9;d5:;Qs;AlG;Abt;BNE	d6;Ha;JMP	d7;d6:;AaT;Aa4;d7:;Bad;MOVD	208(RSP), R9;Agv;Au;Bb;Uq;AcT;BHS	dn;Ck;Ap;Fj;Ct;BEQ	d0;JMP	dm;d8:;Eh;JMP	da;d9:;AtS;CBZW	R2, de;da:;Uw;Kx;La;ADD	$13, R7, R8;Ax;Ww;CMPW	R6, R8;BNE	db;MOVD	$23, R2;JMP	dc;db:;MOVD	$18, R2;dc:;BNE	dd;MOVD	$24, R6;JMP	df;dd:;MOVD	$19, R6;JMP	df;de:;Uw;La;MOVD	$19, R6;MOVD	$18, R2;df:;MOVBU	R1, R8;CBNZW	R8, dg;Ft;Cm;Dd;dg:;AgW;CMPW	$46, R9;BEQ	dh;MOVD	R2, R6;dh:;Km;ADD	R9, R6, R9;Be;AhW;Mx;BEQ	di;Ft;Cm;Dd;di:;Avr;ADD	$4, R9, R9;Be;MOVH	R6, (R3)(R9);Ou;ADD	$17, R7, R9;Be;MOVD	232(RSP), R10;MOVBU	(R3)(R10), R11;CMPW	$5, R8;CSEL	HS, R6, ZR, R12;MOVB	R12, (R3)(R10);AhW;CBZW	R9, dj;Ft;Ig;dj:;MOVW	(R3)(R5), R9;ADD	$4, R7, R10;Az;MOVW	(R3)(R10), R12;CMPW	R9, R12;BEQ	dk;ADD	$8, R7, R1;Bj;As7;CMPW	$5, R8;JMP	dl;dk:;MOVW	R8, 180(RSP);MOVB	R11, 71(RSP);MOVW	R6, 148(RSP);Au;ADD	$8, R7, R5;As;Ass;ADD	R9, R9, R6;ApR;AbK;Aqo;MOVW	R6, (R3)(R10);Ate;Bb;Aqz;Af;An;Ahu;Bq;Bc;Br;By;Adq;BgY;Kj;Be1;Aue;Zk;MOVBU	71(RSP), R11;Bi;Ae;Bv;Cc;Mr;MOVW	148(RSP), R6;dl:;CSEL	LO, R6, ZR, R2;ADD	$1, R9, R7;Ael;ADD	R9<<2, R1, R1;Bj;ADD	R11, R2, R2;MOVBU	R2, R2;AtX;ADD	R5, R2, R2;AkE;MOVW	R2, (R3)(R1);Ft;Ig;dm:;Ae;Av;Ad;Ac;dn:;Ab;do:;Ae;Ad;Ac;dp:;Ab;dq:;Ae;Bd;Ad;Ac;dr:;Ab;ds:;De;Ad;Ac;dt:;Ab;du:;Bf;Bd;Ad;Ac;dv:;Ab;dw:;Au;TBZ	$63, R4, dx;Bik;Av;Al;Aj;Ak;Ag;Aq;Bg;MOVD	248(RSP), R5;Ft;Hn;Ary;Vp;Cs;Aa;dx:;ADD	R3, R9, R10;Az;Ban;Wl;BEQ	dy;Hm;JMP	e0;dy:;CMPW	$37, R9;BLS	dz;Ada;JMP	e0;dz:;Ag5;MOVD	$3087040463, R11;LSR	R10, R11, R10;e0:;AND	$1, R10, R10;AkR;SUB	$48, R11, R11;Ca;MOVB	R10, (R5)(R11);Mv;CMPW	$47, R9;BNE	dw;Nm;Qg

TEXT ·Fn106(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;SUB	$2, R3, R5;Ic;CMPW	$16, R5;BHS	a1;Awf;As;MOVBU	(R6)(R5), R7;MOVBU	R3, R8;Aqi;BLS	aw;AiW;Aem;AeA;AaZ;Avv;MOVD	R10, 128(RSP);Aw;AiY;Be;AmR;Ii;a1:;Apx;ADD	$15, R1, R3;AeE;ADD	$14, R1, R7;Yl;MOVD	R8, 136(RSP);Bs;Ab0;As;Asp;Aw;AiX;Kd;a2:;Zj;BNE	a3;ADD	$14, R1, R3;Bs;MOVBU	(R6)(R3), R5;Abr;BHI	a6;Xp;AoA;AaY;Yl;BdA;As;Asp;Aw;AiX;Dd;a3:;SUB	$18, R3, R1;ApU;BHS	a4;Eh;Fl;a4:;Cm;a5:;Bb;Fi;Dg;Bt;a6:;MOVWU	R2, R1;Bfh;SUB	$10, R1, R1;CBZW	R1, a4;CMPW	$3, R1;BEQ	a4;SUB	$4, R5, R1;MOVB	R1, (R6)(R3);Bb;Cz;Dg;Bt;a7:;Aq;Nb;Ik;Ve;Im;Sk;AlW;a8:;Yn;TBZ	$63, R1, a9;AmE;Al;Aj;Ak;Aq;Sk;Nb;Lz;Ik;AlW;Bi;Aa;a9:;MOVW	(R6)(R8), R4;ApW;Wa;Wp;Ru;aa:;MOVBU	(R6)(R5), R9;Wp;Mh;Hm;Eo;ab:;AaU;Yw;ac:;MOVB	R10, (R6)(R5);MOVW	(R6)(R7), R6;BiP;ArW;Bj8;ApK;BHS	af;ADD	R6<<4, R10, R6;Aqq;Cj;ApJ;Abg;Aj2;Aoa;Ai;Bl;Ar;Ah;Aa;Ay;AlX;AfB;Si;Aeg;Ag9;Tk;Wq;Kv;Aql;AxA;Baw;Ne;AqF;ApY;BLO	a7;Aq;Im;Bv;Ve;Mk;ad:;Ix;Gc;ae:;Tb;Ad;Ac;af:;Ab;ag:;Bil;Bhc;Ai;Bl;Ar;Ah;Aa;Ic;Ik;MOVBU	(R6)(R7), R3;AqW;MOVW	108(RSP), R5;SUB	R5, R4, R4;AtM;Ry;Ia;CSEL	EQ, R4, R5, R4;ADD	R3, R4, R3;Bn;MOVB	R3, (R6)(R7);Ag;Aq;Pf;Nb;Ba4;ah:;Au;TBZ	$63, R4, ai;AmE;Av;Al;Aj;Ak;Ag;Aq;Pf;Nb;Lz;Ik;Ba4;Cs;Aa;ai:;AgH;AhJ;BEQ	aj;CMPW	$32, R9;Mi;AhJ;aj:;MOVBU	(R6)(R3), R10;Zb;Xv;Jq;ak:;Aew;Aph;al:;MOVB	R11, (R6)(R3);MOVW	(R6)(R5), R6;Au;Bb;Afx;ApK;BHS	av;Aa2;Cx;Jz;Jg;BEQ	ag;Ke;am:;CMPW	$62, R9;Oz;ADD	$15, R1, R3;Bs;MOVBU	(R6)(R3), R5;Ov;Aa3;MOVB	R5, (R6)(R3);AeE;As;MOVW	(R6)(R5), R6;Au;Bb;Kh;Oa;AcI;Aa2;Cx;Jz;Jg;Abj;Ab0;Asp;Ai;Bl;Ar;Ah;Aa;Ay;Gv;ADD	$14, R4, R4;Bm;Db;MOVB	ZR, (R3)(R4);Sl;AdU;ApX;AcE;Abt;AcE;Eh;Cc;Fl;an:;Pg;AlG;Abt;Uh;Ha;Hh;ao:;AaT;Aa4;ap:;Bad;Sj;Nr;Ce;Cu;Zt;Ed;Abb;Hf;Ap;Cj;Cf;Abh;BcX;Ava;Vu;Ai;Am;Ar;Ah;Bc;Br;By;Sl;MOVBU	(R4)(R6), R7;MOVD	$3, R8;To;SUB	R9, R8, R8;Aux;AhJ;CSEL	EQ, R8, ZR, R8;AxF;MOVB	R7, (R4)(R6);Jk;Cz;Dg;Bt;aq:;Ae;Ad;Ac;ar:;Ab;as:;Bf;Bo;Ad;Ac;at:;Ab;au:;Bf;Bo;Ad;Ac;av:;Ab;aw:;SUB	R3, R7, R1;MOVB	R1, (R6)(R5);Bb;Cz;Dg;Bt;ax:;Aq;Eb;Sj;MOVD	112(RSP), R9;MOVD	128(RSP), R10;Ve;Im;Bg;Tq;ay:;Yn;TBZ	$63, R1, az;AmE;Al;Aj;Ak;Aq;Bg;Qn;Lz;Sj;Tq;MOVD	112(RSP), R9;MOVD	128(RSP), R10;Bi;Aa;az:;MOVW	(R6)(R10), R4;SUB	$9, R4, R11;Rx;BGT	b0;CBZW	R11, b2;Abm;Oc;b0:;AyF;BLE	b7;CMPW	$4, R11;BEQ	b6;b1:;ApW;Ui;b2:;MOVBU	(R6)(R7), R11;Wp;Mw;Ra;Mm;b3:;Av0;AxP;b4:;MOVB	R12, (R6)(R7);Ajl;BiQ;Bb6;AzF;Ak2;BHS	b9;ADD	R6<<4, R12, R6;Aqq;Cj;ApJ;BNE	b8;Au4;AnW;Ai;Bl;Ar;Ah;Aa;Ay;AlX;AfB;Si;AaG;Ag9;AgV;Wq;Kv;Aql;AxA;Baw;Ne;AqF;Aee;CMPW	R9, R6;BLO	ax;Ab2;Im;Bg;Eb;Ve;Le;b5:;Ix;Gc;b6:;MOVB	ZR, (R6)(R5);Aga;Cz;Dg;Bt;b7:;Ix;Gc;b8:;Tb;Ad;Ac;b9:;Ab;Fa

TEXT ·Fn108(SB), $144-28
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;Zl;Ue;ADD	$26, R4, R7;Aw;Ah1;Ayg;ADD	$29, R4, R7;Aw;Ah1;Kp;BEQ	a2;Gc;a1:;ADD	$25, R4, R7;Aw;Ah1;Ayg;ADD	$28, R4, R7;Aw;Ah1;CBZW	R7, a4;a2:;MOVWU	R3, R7;AiX;MOVW	(R6)(R7), R8;CMPW	R8, R2;BEQ	a3;Zl;Fd;Dd;a3:;Awj;ADD	$8, R3, R9;Ax;Bdz;Be;MOVD	R9, 96(RSP);Hm;Mk;a4:;Cu;Bu;Dg;Bt;a5:;Ag;Ab5;Dk;AlS;MOVD	96(RSP), R9;Mr;Vd;Im;Bg;Ik;a6:;Bhg;Ce;TBZ	$63, R5, a7;Agh;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;AbL;Ik;AlS;MOVD	96(RSP), R9;BgK;Fn;Aa;a7:;MOVBU	(R6)(R8), R11;Yq;Aph;MOVB	R11, (R6)(R8);Ajl;Ce;Cu;Bkf;ApK;BHS	bh;Lp;Es;Jz;Hw;BNE	bg;Gs;De;Ar;Ga;Aa;Ay;Ij;Dc;Bx;MOVW	72(RSP), R7;Ko;Avq;Zn;AcB;CMPW	$96, R8;Ag;Ab5;Dk;Ai1;Mr;Ik;Im;Bg;a8:;Vu;ADD	$17, R1, R9;Be;BdF;MOVBU	(R6)(R9), R10;CBNZW	R10, a9;ADD	$12, R3, R10;Az;Bfj;Ce;Cu;LDP	40(R0), (R5, R10);CMP	R10, R6;AeT;Lp;Es;Nn;Hw;Zg;Bz;De;Bw;Aa;Ic;Db;Aq;Zl;Ag;Bg;Dk;Ik;Hu;Add;a9:;Wa;ADD	$29, R4, R10;Az;Ah0;Wl;AcC;Lu;aa:;ADD	$28, R4, R10;Az;Ah0;CBZW	R10, ae;ab:;ADD	$14, R1, R10;Az;Ah0;AyE;BHI	ad;AkD;Az;MOVBU	(R6)(R10), R11;MOVBU	R8, R12;All;AeZ;ArY;Awh;ADD	$8, R3, R12;Ca;MOVD	R11, 88(RSP);Bk;MOVD	R12, 80(RSP);Qh;ac:;Zl;Le;ad:;Zl;Le;ae:;ADD	$25, R4, R4;Bm;MOVBU	(R6)(R4), R4;CMPW	$1, R4;Oz;MOVBU	R8, R4;CMPW	$3, R4;BLO	a4;ADD	$24, R3, R4;ADD	$15, R1, R10;ADD	$8, R3, R11;Bm;AiU;Az;MOVD	R10, 88(RSP);Ca;MOVD	R11, 80(RSP);Zl;Kc;af:;Ai;At;Bip;Ar;Ah;Aa;Ic;Db;Aq;Zl;Ag;Bg;AbX;Ik;Hu;Add;BbQ;MOVD	80(RSP), R11;ag:;Ce;TBZ	$63, R5, ah;Aaq;Bd;Al;Aj;Ak;Aq;Zl;Ag;Bg;AbX;Lh;Ik;Hu;Add;BbQ;MOVD	80(RSP), R11;Fn;Aa;ah:;MOVW	(R6)(R7), R12;SUB	$10, R12, R12;Ayl;CMPW	$3, R12;Aa6;MOVW	(R6)(R4), R6;Ce;Cu;AzH;CMP	R12, R6;BHS	av;Lp;Es;Xs;Hw;Ze;Bz;De;Bw;Ba;Cn;Cy;Jo;Alk;CBNZW	R0, al;Mn;Xy;CMPW	$96, R7;BEQ	ak;MOVD	88(RSP), R8;Ac7;Wq;Wg;Rc;Ih;ai:;ADD	$1, R9, R7;AeG;aj:;MOVB	R7, (R3)(R8);MOVD	80(RSP), R7;Nr;Au;Gf;Alz;Lr;AcI;Ck;Fm;Cj;Gq;Aa5;Kr;ak:;At;Eb;Gc;al:;At;Ag;Hu;Add;Im;Eb;Bg;Fb;am:;Zl;an:;MOVD	$25, R4;MOVD	$26, R7;CSEL	EQ, R4, R7, R4;ADD	$4, R3, R3;Bs;MOVH	R4, (R6)(R3);MOVBU	(R6)(R9), R3;CBNZW	R3, aq;Aeq;MOVW	(R6)(R3), R4;AoO;Aw;Ajk;CMPW	R4, R9;Oy;Uc;Cd;Bfm;Hh;ao:;AdH;Ag8;AkM;As;Oh;ADD	R4, R4, R8;ApP;Aq3;CSEL	NE, R8, R4, R4;BhS;MOVW	(R6)(R5), R1;Bh;LSL	$2, R4, R2;Af;An;Ahu;Bq;Bc;MOVD	32(R3), R6;By;Ht;MOVW	R0, (R6)(R4);Ij;MOVW	(R6)(R4), R7;Ag;Hu;Et;Ae;Bv;Po;ap:;ADD	$1, R4, R7;MOVW	R7, (R6)(R3);ADD	R4<<2, R2, R2;Cd;MOVD	$18, R3;MOVW	R3, (R6)(R2);aq:;ADD	$14, R1, R2;Cd;MOVB	ZR, (R6)(R2);ADD	$16, R1, R1;Bj;MOVB	R8, (R6)(R1);ar:;Cu;Cz;Dg;Bt;as:;Ad;Ac;at:;Ab;au:;Ee;Bo;Ad;Ac;av:;Ab;aw:;AeJ;ax:;ADD	$26, R4, R4;Bm;MOVBU	(R6)(R4), R4;CMPW	$1, R4;Oz;MOVBU	R8, R4;CMPW	$2, R4;BLS	a4;Zl;Fb;ay:;Gs;De;Ar;Ga;Aa;Ic;Db;Ag;Aq;Bg;Dk;Ik;Hu;Add;AiF;MOVD	88(RSP), R11;MOVD	80(RSP), R12;az:;Ce;TBZ	$63, R5, b0;Agh;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;AbL;Ik;Hu;Add;AiF;MOVD	88(RSP), R11;MOVD	80(RSP), R12;Fn;Aa;b0:;MOVW	(R6)(R7), R13;CMPW	$32, R13;BEQ	b1;CMPW	$9, R13;BNE	b4;b1:;MOVBU	(R6)(R11), R14;CMPW	$9, R13;BNE	b2;Oj;Is;b2:;ADD	$1, R14, R13;AND	$3, R13, R13;b3:;MOVB	R13, (R6)(R11);Bfk;Ce;Cu;Aqt;Ak2;BHS	bd;Lp;Es;Jz;Hw;BEQ	ay;Abx;b4:;ADD	$24, R3, R11;Ca;MOVW	(R6)(R11), R6;Ce;Cu;Bkf;ApK;BHS	bb;Lp;Es;Xs;Hw;Ae7;Bz;De;Bw;Ba;Cn;Cy;Jo;Alk;Ax9;Mn;Xy;SUB	$10, R7, R7;CBZW	R7, b7;Wo;Ui;Alk;Lf;b5:;Alk;At;Ag;Mc;In;Hu;Add;Eb;Im;Bg;Dk;Le;b6:;Fg;Fz;CBNZW	R6, b7;Bip;Qd;Ao;Ej;Au;Gf;Aqv;Di;BHS	b9;Ck;Fm;AmV;Jf;BNE	b8;Ai;At;Ah;Ba;Cn;Cy;Jo;Alk;b7:;MOVD	96(RSP), R1;MOVB	ZR, (R3)(R1);MOVD	$28, R1;MOVD	$29, R6;CSEL	EQ, R1, R6, R1;Vw;AoT;Ao;MOVH	R1, (R3)(R6);At;Eb;Sc;b8:;De;Ad;Ac;b9:;Ab;ba:;Ee;Bo;Ad;Ac;bb:;Ab;bc:;Ee;Bo;Ad;Ac;bd:;Ab;be:;Ee;Bo;Ad;Ac;bf:;Ab;bg:;Ee;Bo;Ad;Ac;bh:;Ab;Fa

TEXT ·Fn109(SB), $176-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;ADD	$14, R3, R6;Ao;AhX;CBNZW	R7, a1;ADD	$17, R3, R7;Aw;Ql;CBNZW	R7, a1;ADD	$22, R3, R7;Aw;Ql;Kp;Ae1;a1:;AeA;Aw;Yl;On;MOVBU	(R5)(R7), R10;AhJ;Wf;Ha;Cp;a2:;ADD	$1, R10, R9;Aa4;a3:;MOVB	R9, (R5)(R7);AaZ;Be;Aav;Au;Bb;Uq;Lq;AeU;Ea;Cx;Fs;Ek;Rv;Bdl;Agk;AmO;AmR;Ai;Bl;Ar;Ah;Aa;Ay;Gv;ADD	$17, R4, R5;As;Oh;Wv;Fh;CBNZW	R6, a4;Am;Qd;Ao;Ej;Rr;Cl;Ff;Ed;BHS	bg;Ec;Ap;Nn;Di;Afa;Bz;Bw;Aa;Ay;Fh;Gv;Dv;a4:;Cm;If;a5:;Bb;Bu;Dg;Bt;a6:;Aen;Bhg;Ai;Am;Ar;Ah;AqV;MOVW	72(RSP), R4;AvP;AnP;Wp;Cz;CSEL	EQ, R3, R0, R3;Dr;Jv;Bbc;Acp;ADD	R3, R6, R1;Bf;Gv;Gk;Dv;a7:;AuG;Rr;TBZ	$63, R6, a8;Agf;Bo;Al;Aj;Ak;Rk;AfR;Gv;Dv;Eu;Aa;a8:;Ci;Jp;a9:;AuO;Ai;Am;Ar;Ah;Aa;Ay;Bx;Rk;Gv;Dv;Ie;aa:;AuW;Co;TBZ	$63, R6, ac;Amt;Bo;Al;Aj;Ak;Rk;Ie;AfV;Gv;Dv;Eu;Aa;Eo;ab:;Ai;Am;Ar;Ah;Aa;Ay;Bx;Rk;Ie;Gv;Dv;ac:;Co;TBZ	$63, R6, ad;MOVD	R3, 152(RSP);Bo;Al;Aj;Ak;Rk;Ie;MOVD	152(RSP), R3;Gv;Dv;Eu;Aa;ad:;Sj;Vj;SUB	$9, R8, R9;Mx;BGT	ae;CBZW	R9, ag;Pa;Hh;ae:;Ak9;BLE	ar;CMPW	$4, R9;AeK;af:;CMPW	$32, R8;Ae3;ag:;Ard;AhV;Aew;Aph;Abp;Oy;Co;AhI;CSEL	NE, R11, ZR, R8;MOVB	R8, (R3)(R9);Pe;Ol;Cl;AhP;AcT;BHS	be;Ec;Ap;Jz;Di;AcC;Pc;ah:;CMPW	$42, R8;Abi;Abp;Wb;Avs;Jr;ai:;TSTW	$255, R1;Ae4;Avs;Jr;aj:;Avs;ADD	$17, R8, R9;Be;AhW;Mx;Mi;MOVBU	(R3)(R5), R9;Mx;Aa6;Avr;Awd;Az;Ajb;Co;Cl;AhP;AcT;BHS	ba;Ec;Ap;Nn;Di;Wi;Bz;Io;Bw;Aa;Dq;Ly;Vh;AfQ;MOVBU	(R2)(R5), R6;Wp;Zb;Ll;Jq;ak:;ADD	$1, R6, R4;AxQ;al:;Bx;Rk;Dv;Mq;Avs;Ard;Iy;Xq;AqS;Gv;Fb;am:;Ard;AhV;Nx;ADD	$1, R2, R11;Yw;an:;MOVB	R10, (R3)(R9);AlT;Ajb;Co;Cl;Bkg;Ahz;BHS	b8;Ec;Ap;Jz;Di;BEQ	a9;Lf;ao:;Co;AhI;CSEL	NE, R11, ZR, R11;MOVB	R11, (R3)(R9);AlU;BeK;Cl;Bkg;Ahz;AeS;Ec;Ap;Jz;Di;BEQ	a6;Qi;ap:;Abp;AcF;Rc;Fd;AbI;Kr;aq:;BiD;Aas;ADD	$13, R4, R8;Ax;Ww;Aqi;Aft;Eh;Ci;Ib;AbI;Kr;ar:;Abp;Aft;Ai1;Ha;Rc;as:;Are;AlD;Wl;Zd;CMPW	$3, R2;BLO	at;CBZW	R9, at;ADD	$14, R4, R9;Be;AhV;AyE;BLS	b0;at:;MOVBU	R1, R9;AhB;Afs;ApR;CSET	EQ, R11;ORR	R11, R10, R10;CBNZW	R7, au;MOVW	l2+16(FP), R11;ADD	$17, R11, R11;Ca;Sg;ORN	R11, R10, R10;TBZ	$0, R10, av;En;Fl;au:;MOVW	l2+16(FP), R11;ADD	$22, R11, R11;Ca;Sg;ORN	R11, R10, R10;TBZ	$0, R10, av;En;Fl;av:;Bik;Aj9;CBZW	R8, aw;AqJ;CBNZW	R8, aw;Avq;ADD	$12, R8, R10;Az;Ajb;Co;Cl;AhP;AcT;AeR;Ec;Ap;Nn;Di;Ui;MOVW	R1, 84(RSP);Bz;Pp;Bw;Aa;Ay;Bx;Acq;Gv;Dv;Me;Vp;aw:;ADD	$14, R4, R8;Ax;BiP;MOVBU	(R3)(R8), R11;CMPW	$5, R9;CSEL	HS, R10, ZR, R12;MOVB	R12, (R3)(R8);AlE;CBNZW	R5, az;Acv;MOVW	(R3)(R5), R8;ADD	$4, R4, R12;Bk;MOVW	(R3)(R12), R13;CMPW	R8, R13;BEQ	ax;ADD	$8, R4, R1;Bj;As7;CMPW	$5, R9;Ii;ax:;MOVB	R11, 71(RSP);Bhi;AiW;Aho;Bm;Asj;Jc;AxH;AhE;AbK;Aqo;MOVW	R6, (R3)(R12);BeM;Cu;Aqz;Af;An;Ahu;Bq;Bc;Br;Ark;AfQ;BgX;Qn;BeZ;Tk;Zk;Me;AnR;MOVBU	71(RSP), R11;Bi;Ae;Bv;ay:;CSEL	LO, R10, ZR, R2;ADD	$1, R8, R4;MOVW	R4, (R3)(R5);ADD	R8<<2, R1, R1;Bj;ADD	R11, R2, R2;MOVBU	R2, R2;AkE;MOVW	R2, (R3)(R1);az:;Am;Fv;Bj;ApQ;MOVD	$22, R2;MOVD	$17, R4;CSEL	NE, R2, R4, R2;Xw;Wr;b0:;Am;ADD	$4, R1, R4;Bm;MOVD	$14, R7;MOVH	R7, (R3)(R4);MOVBU	(R3)(R5), R4;CBNZW	R4, b1;Awa;Bm;Np;AaQ;Bb;Ex;Dn;BHS	b4;Ck;Ap;Hl;Ct;Mw;BdH;Bz;Bw;Ba;Cn;Aij;At;Ba5;b1:;MOVB	ZR, (R3)(R9);b2:;Cl;Cz;Dg;Bt;b3:;Ae;Av;Ad;Ac;b4:;Ab;b5:;Ae;Bo;Ad;Ac;b6:;Ab;b7:;Ae;Bo;Ad;Ac;b8:;Ab;b9:;Ae;Bo;Ad;Ac;ba:;Ab;bb:;Ae;Bo;Ad;Ac;bc:;Ab;bd:;Ae;Bo;Ad;Ac;be:;Ab;bf:;Ae;Bo;Ad;Ac;bg:;Ab;bh:;Bf;Bd;Ad;Ac;bi:;Ab;Fa

TEXT ·Fn114(SB), $176-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Awg;Ao;AhX;Wo;BHI	a9;ADD	$16, R3, R7;Aw;AhY;Afg;ADD	$21, R3, R8;Ax;Qm;Afg;ADD	$44, R3, R8;Ax;Qm;Uk;Abf;a1:;Awj;Ax;Avx;Aau;MOVBU	(R5)(R8), R11;AyY;Wf;Hm;Cp;a2:;ADD	$1, R11, R10;Yw;a3:;MOVB	R10, (R5)(R8);AwU;Az;Ajh;Au;Bb;Afx;Afh;BHS	cu;Ea;Cx;Fs;Ek;BNE	ct;Aaq;AiY;AmN;BdF;ArY;Ai;Bl;Ar;Ah;Aa;Ay;Aoc;ADD	$44, R4, R5;As;AlE;Bx;CBNZW	R5, a4;Dv;Fl;a4:;Dv;Anb;CMPW	$43, R7;BEQ	a6;a5:;Cm;JMP	c6;a6:;Ij;Bah;Ko;AeG;MOVB	R7, (R3)(R4);Uz;Nr;Co;Cl;Aqu;Hg;BHS	c4;Ec;Ap;Cj;Cf;Afe;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;Alf;Abe;Eg;AqI;Ko;AeG;Eo;a7:;Cm;Jp;a8:;Cm;Kk;Jp;a9:;Cm;Kk;aa:;Cl;Fi;Dg;Bt;ab:;Jy;Ab2;Eg;ac:;Mg;Bjw;MOVW	R7, 68(RSP);Xp;Al;Aj;Ak;Sk;Ht;Eg;Auo;Bi;Aa;ad:;AlB;Xm;Ej;Ym;Fo;Sf;Hg;BHS	c2;Lo;Ap;Cj;Cf;BNE	c1;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Aoq;Fh;Hx;BGT	ae;CBZW	R6, ag;Pa;My;ae:;Afm;BLE	ai;ApY;BEQ	ak;af:;Alb;Wg;ag:;Mn;AqK;Ry;Ae3;Id;Sb;ah:;Tz;Aa3;Sb;ai:;Fo;Bu;Dg;Bt;aj:;Af4;At;Ht;Mq;Gk;ak:;Akp;Bjx;Amt;Al;Aj;Ak;AfV;Ht;Bi;Aa;al:;Dc;CMPW	$13, R5;AcE;Mn;AlF;Ry;Mi;Id;Hy;am:;Av7;Aa3;Hy;an:;Eg;Wv;AaS;Ahs;Bab;Xm;Ej;Ym;Fo;Sf;Hg;BHS	c0;Lo;Ap;Cj;Cf;Zh;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;Wm;Zc;Ik;AlG;Hp;AND	$3, R8, R5;Bo;Jy;ao:;Baa;Fw;Do;Ym;Fo;Sf;Hg;AeY;Lo;Ap;Cj;Cf;BNE	bx;Ai;Am;Ar;Ah;Aa;Ay;Bx;Ht;Dc;ap:;Alf;Mw;MOVD	$3, R1;Sc;aq:;Gh;ar:;MOVW	R1, 64(RSP);Jc;TBZ	$63, R5, as;Xp;Bd;Al;Aj;Ak;MOVW	64(RSP), R1;Sk;Ht;Fn;Aa;as:;Mn;AlF;Ko;AeG;MOVB	R7, (R3)(R6);Uz;Nr;Ce;Cu;Aly;Hg;AcM;Hf;Ap;Fs;Dn;Afc;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;MOVW	64(RSP), R7;Jd;Alf;AcF;ApA;Ke;at:;Ai;Am;Ar;Ah;Aa;Ay;Bx;Ht;Dc;au:;Mg;TBZ	$63, R1, av;MOVD	R3, 152(RSP);Aj5;Al;Aj;Ak;MOVD	152(RSP), R3;Ht;AaF;Bi;Aa;av:;Aoq;Hx;BGT	aw;CBZW	R6, ay;Wh;Abx;aw:;Afm;BLE	b2;ApY;Aa8;ax:;Alb;Abm;ay:;Mn;AlF;Ry;Zf;Id;Hz;az:;Av7;Aa3;b0:;Baa;Fw;Do;Ym;Fo;Sf;Hg;BHS	bu;Lo;Ap;Cj;Cf;BEQ	at;JMP	bt;b1:;Sz;Is;b2:;Sz;b3:;Am;AoD;Aw;Agk;Lv;b4:;Ai;At;Am;Ar;Ah;Aa;Ay;Bx;Ht;Dc;Am;Pg;b5:;Co;TBZ	$63, R6, b6;Agf;An1;Bo;Al;Aj;Ak;Am;AfR;Ht;Gu;Pg;Eu;Aa;b6:;Aoo;CBZW	R5, ba;Abr;BEQ	ba;Nr;Jc;Cu;Ku;Di;AeV;Hf;Ap;Vf;Dn;Afb;Bz;Bw;Ba;Cn;Cy;CBNZW	R0, b9;Dv;Kx;Ik;AlG;Abt;AcP;Df;Lw;b7:;AkA;Ahs;b8:;Bac;Xm;Ej;Au;Gf;AzQ;Hg;BHS	bk;Ck;Fm;Cj;Gq;BEQ	b4;Kf;b9:;At;Am;Kk;Ht;ba:;Ahh;As;Do;Jc;Cu;Ku;Di;AeU;Hf;Ap;Vf;Dn;Rv;Bz;Bw;Ba;Ge;CBZW	R0, aj;Se;bb:;Eg;Wv;AaS;Ahs;Bab;Xm;Ej;Ym;Fo;Sf;Hg;AeX;Lo;Ap;Cj;Cf;AcR;Ai;Am;Ar;Ah;Aa;Ay;Ht;Ok;Db;AcW;Ae9;Bd;bc:;Ij;AfB;Ov;Aa3;AqF;AbX;Np;Vz;Bb;Ex;Dn;AeW;Ck;Ap;Cj;Cf;Abn;Ai;Am;Ar;Ah;Aa;Ay;Db;bd:;Gv;ADD	$17, R4, R4;Bm;AfA;CBZW	R4, be;Et;Un;be:;Am;Awa;Bm;Np;Fx;Bb;Ex;Dn;BHS	bo;Ck;Ap;Hl;Ct;AcQ;Bz;Bw;Ba;Cn;Qo;bf:;Am;Fv;Bj;MOVD	$44, R4;MOVH	R4, (R3)(R1);Lj;Cz;Dg;Bt;bg:;At;Mq;Ir;bh:;Ae;Bd;Ad;Ac;bi:;Ab;bj:;Ad;Ac;bk:;Ab;bl:;Ae;Bd;Ad;Ac;bm:;Ab;bn:;Ae;Av;Ad;Ac;bo:;Ab;bp:;Ae;Ad;Ac;bq:;Ab;br:;Ae;Ad;Ac;bs:;Ab;bt:;Ae;Ad;Ac;bu:;Ab;bv:;Ae;Bd;Ad;Ac;bw:;Ab;bx:;Ae;Ad;Ac;by:;Ab;bz:;Ae;Ad;Ac;c0:;Ab;c1:;Ae;Ad;Ac;c2:;Ab;c3:;Ae;Ad;Ac;c4:;Ab;c5:;MOVW	R7, 72(RSP);Aoa;Ai;Am;Ar;Ah;AqV;AnP;AvP;MOVW	72(RSP), R4;Wp;Wz;CSEL	EQ, R3, R4, R3;Aa;Cr;Bx;Aco;ADD	R3, R5, R1;Dv;Bv;Aoc;c6:;Bg8;Co;TBZ	$63, R6, c7;Xp;Bo;Al;Aj;Ak;AjR;Sk;Aoc;Dv;Eu;Aa;c7:;Anb;SUB	$9, R7, R8;Uk;BGT	c8;CBZW	R8, ca;BNE	c9;JMP	cd;c8:;Afn;BLE	ci;Ale;BEQ	cd;c9:;CMPW	$32, R7;BNE	ci;ca:;Pe;Ac7;Wq;BNE	cb;Hm;JMP	cc;cb:;AaU;Yw;cc:;MOVB	R10, (R3)(R8);AiF;Ajb;Co;Cl;AzJ;Wk;BHS	cs;Ec;Ap;Jz;Di;BEQ	c5;El;cd:;Fp;Avz;Aas;ADD	$13, R5, R8;Ax;Ww;Aqi;BEQ	cf;Jj;AfA;CBNZW	R4, ce;In;Ir;ce:;MOVD	$16, R1;JMP	ch;cf:;ADD	$21, R4, R4;Bm;AfA;CBNZW	R4, cg;In;Ir;cg:;MOVD	$21, R1;ch:;Gj;AeC;Bm;MOVH	R1, (R3)(R4);Cm;JMP	cl;ci:;MOVBU	R1, R4;CBNZW	R4, cj;Cm;Jp;cj:;Nb;AlE;Apy;Cm;Jp;ck:;Jo;Acx;As;MOVD	$16, R7;Bef;Tx;CMPW	$5, R4;BHS	cm;Bd;Fp;cl:;Xc;Bah;Apc;Cm;Wt;cm:;Xc;Bah;Bd;Fp;cn:;MOVB	R1, (R3)(R4);ADD	$17, R5, R4;Bm;AfA;CBZW	R4, co;Eh;Jp;co:;MOVWU	R5, R4;MOVW	(R3)(R4), R8;ADD	$4, R5, R9;Be;Atg;Rz;BEQ	cp;ADD	$8, R5, R1;Bj;As7;AbD;cp:;Asj;AaL;AwX;Bm;AdI;Jc;AxH;AhE;AbK;Aqo;MOVW	R6, (R3)(R9);BeM;Cu;Aqz;Af;An;Ahu;Bq;Bc;Br;Ark;Nb;BgX;AfQ;BeZ;Hn;Bi;Ae;Bv;Cc;cq:;ADD	$1, R8, R2;MOVW	R2, (R3)(R4);ADD	R8<<2, R1, R2;Cd;MOVBU	R7, R4;ADD	$2, R4, R4;MOVW	R4, (R3)(R2);Eh;Jp;cr:;Ae;Bo;Ad;Ac;cs:;Ab;ct:;Bf;Bd;Ad;Ac;cu:;Ab;Fa

TEXT ·Fn115(SB), $224-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Awg;Ao;AhX;Wo;BHI	a3;ADD	$15, R3, R7;Aw;AhY;Afg;ADD	$20, R3, R8;Ax;Qm;Afg;ADD	$13, R3, R8;Ax;Qm;Afg;ADD	$14, R3, R8;Ax;Qm;Afg;ADD	$43, R3, R8;Ax;Qm;Uk;BNE	a3;a1:;Bdn;Bdw;ADD	$17, R1, R8;Ax;MOVD	R8, 152(RSP);MOVBU	(R5)(R8), R9;CBNZW	R9, a2;ADD	$12, R2, R9;Be;Aav;Au;Bb;AbG;Zi;BHS	d1;Ea;Cx;Qy;Ek;BNE	d0;Ai;Bl;Ah;Aa;Du;Bn;Ag;Aq;Bg;Qp;Od;Nd;a2:;Ha;Hm;Xv;Mk;a3:;Cm;a4:;Bb;Fi;Dg;Bt;a5:;AuU;Bht;Ai;Bl;Ar;Ah;AqV;Ans;AvP;AnP;Wp;Cz;CSEL	EQ, R3, R0, R3;Dr;Jv;Nf;Me;ADD	R7, R3, R9;Bf;Ag;Aq;Bg;Od;Nd;En;Kz;Us;Qp;a6:;Akd;Au;TBZ	$63, R4, a7;AmB;AuM;MOVW	R10, 124(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;MOVD	176(RSP), R5;Qp;Od;Nd;To;MOVW	124(RSP), R10;Anu;Cs;Aa;a7:;MOVD	R11, R12;Ig;a8:;Ai;Bl;Ar;Ah;Aa;Du;Bn;Ag;Aq;Bg;Qp;Od;Nd;To;AjZ;Kz;Wx;a9:;Bhf;AuO;MOVW	R12, 72(RSP);Au;TBZ	$63, R4, aa;MOVD	R5, 208(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;MOVD	208(RSP), R5;Qp;Od;Nd;To;Kz;AjZ;MOVW	72(RSP), R12;Cs;Aa;aa:;BiA;MOVD	R13, 144(RSP);MOVW	(R5)(R13), R14;SUB	$9, R14, R15;Ayt;BGT	ab;CBZW	R15, ad;Ae2;My;ab:;CMPW	$3, R15;BLE	ar;CMPW	$4, R15;BEQ	ak;ac:;CMPW	$32, R14;Pa;ad:;ADD	$15, R1, R12;Bk;MOVBU	(R5)(R12), R13;ADD	$1, R13, R15;AND	$3, R15, R15;Rx;AeJ;AwW;Cb;Au;CMPW	$9, R14;CSEL	NE, R15, ZR, R14;MOVB	R14, (R5)(R12);MOVW	(R5)(R13), R5;Bb;Alx;Ak1;BHS	cz;Ea;Cx;Fs;Ek;BEQ	a8;JMP	cy;ae:;AwV;Ca;Au;CMPW	$9, R14;CSEL	NE, R15, ZR, R15;MOVB	R15, (R5)(R12);AgC;Bb;Afx;Afh;BHS	cx;Ea;Cx;Fs;Ek;AcB;JMP	cw;af:;CMPW	$45, R14;Abi;Rx;Wg;TSTW	$255, R9;Wb;MOVBU	(R5)(R8), R10;Wl;Wb;ADD	$12, R2, R10;Az;Ajh;Au;Bb;Uq;Lq;BHS	cv;Ea;Cx;Qy;Ek;BNE	cu;Ai;Bl;Ah;Aa;Dq;Aeo;ADD	$15, R3, R4;Bm;Aad;BeI;MOVBU	(R2)(R4), R4;Ry;Ug;Ll;Kd;ag:;Ahd;AxQ;ah:;Bx;De;Bg;Od;Nd;To;MOVW	72(RSP), R12;Xo;Xq;En;AqS;Aq;Qp;Ih;ai:;ADD	$15, R1, R10;Az;Ban;Nx;Yq;Yw;aj:;ADD	$15, R1, R13;Cb;MOVB	R10, (R5)(R13);AwU;Az;Ajh;Au;Bb;Uq;Lq;BHS	ct;Ea;Cx;Fs;Ek;BNE	cs;AuO;Ai;Bl;Ar;Ah;Aa;Du;Bn;Ag;Aq;Bg;Qp;Od;Nd;To;AjZ;BgK;AdC;Ig;ak:;Rx;Yx;Ra;Jr;al:;MOVWU	R1, R12;Ti;ADD	$13, R1, R14;Cv;AlH;CMPW	R12, R14;CSET	EQ, R12;AbI;am:;ApV;CSET	HI, R14;ApO;CSET	EQ, R15;ORR	R10, R15, R15;TBZ	$0, R15, an;Ah3;Kr;an:;Ah2;ADD	$13, R3, R15;Cw;Bap;ApN;CSET	NE, R10;Ayt;Oy;No;AfE;Js;ao:;Bis;Bfb;ADD	$13, R1, R16;Da;MOVBU	(R5)(R16), R16;Azc;AeK;No;AfE;Js;ap:;AwE;Aw;MOVD	$13, R9;Bei;MOVBU	(R5)(R8), R7;CBZW	R7, aq;AfE;No;Is;aq:;No;AfE;Wr;ar:;Ra;Lk;No;as:;MOVBU	R9, R16;ApO;CSET	NE, R17;CMPW	$0, R16;AzC;AND	R16, R17, R16;MOVD	R16, R10;MOVD	R15, R16;MOVW	132(RSP), R15;at:;ADD	$14, R3, R17;Ef;MOVBU	(R5)(R17), R17;CMPW	$1, R17;Ze;CBNZW	R14, b1;au:;CBNZW	R12, av;Ql;AND	R7, R10, R7;AvR;Hj;Mm;av:;ADD	$20, R3, R7;Aw;Ql;AND	R7, R10, R7;AvR;Hj;Mm;aw:;MOVW	R12, 68(RSP);Rx;Wh;MOVBU	(R5)(R8), R3;CBNZW	R3, ax;Aez;Bs;Ky;Au;Bb;Ex;Dn;BHS	cr;Ck;Ap;Hl;Ct;BNE	cq;An9;Ai;Bl;Ah;Aa;Du;Bn;Ag;Aq;Qp;Nd;Aee;MOVW	68(RSP), R12;ax:;Bi0;MOVBU	R9, R7;MOVBU	(R5)(R6), R9;Zk;CSEL	HS, R3, ZR, R10;MOVB	R10, (R5)(R6);MOVBU	(R5)(R8), R6;CBNZW	R6, b0;Aog;MOVW	(R5)(R6), R8;ADD	$4, R1, R10;Az;Ajg;AhL;BEQ	ay;AkK;Bj;Atr;Zk;Qh;ay:;MOVB	R9, 67(RSP);BhP;MOVW	R7, 132(RSP);Bdn;Ahm;Au;Bs;Amt;AxH;AhE;AbK;Aqo;MOVW	R6, (R5)(R10);Bfd;Bb;Aqz;Af;An;Ahu;Bq;Bc;Af5;Xf;Adh;MOVW	R0, (R5)(R6);Qp;MOVW	(R5)(R6), R8;BfZ;Zk;Aq;MOVBU	67(RSP), R9;MOVW	68(RSP), R12;Bi;Ae;MOVW	108(RSP), R3;az:;CSEL	LO, R3, ZR, R3;ADD	$1, R8, R7;MOVW	R7, (R5)(R6);ADD	R8<<2, R1, R1;Bj;ADD	R9, R3, R3;MOVBU	R3, R3;ADD	$2, R3, R3;MOVW	R3, (R5)(R1);b0:;AkG;Bj;AhA;MOVD	$20, R2;MOVD	$15, R3;CSEL	NE, R2, R3, R2;Am0;Bb;Cz;Dg;Bt;b1:;AwE;Aw;MOVD	$14, R9;Bei;MOVBU	(R5)(R8), R7;ApA;b2:;Awb;Aw;Vm;Au;Bb;Kh;Rw;BHS	cp;Ea;Cx;Qy;Ek;BNE	co;Bhy;MOVW	R15, 104(RSP);Ai;Bl;Ah;Aa;Du;Bn;Ag;Aq;Bg;Qp;Nd;AjZ;Ba6;MOVW	100(RSP), R16;MOVW	104(RSP), R15;b3:;MOVB	ZR, (R5)(R6);Df;b4:;CBZW	R16, b5;AyF;Ui;TBNZ	$0, R15, b5;ADD	$43, R3, R3;Bs;Ac8;Zj;Ui;MOVW	R6, 128(RSP);Lf;b5:;CBNZW	R6, a3;Eh;Gc;b6:;Af4;At;Ag;Aq;Yf;Nd;Ba6;Ey;b7:;Dz;TBZ	$63, R3, b8;Bdc;De;Al;Aj;Ak;Ag;Aq;Aiq;Yf;Nd;Ba6;Ds;Aa;b8:;MOVW	(R5)(R13), R4;CMPW	$13, R4;BEQ	ba;AeA;Aw;Ql;Wp;Wi;Ll;Qi;b9:;ADD	$1, R7, R4;AxQ;Qi;ba:;ADD	$15, R1, R4;Bm;MOVBU	(R5)(R4), R7;Ko;AeG;MOVB	R7, (R5)(R4);AaY;Aw;Vm;Ch;Bh;Jh;Rw;BHS	cn;AxB;Ap;Fs;Dn;BNE	cm;BcZ;Ai;Bl;Ar;Ah;Aa;Ay;Gx;Dc;Bx;Wm;BNE	bc;AbO;AlE;Ov;Aa3;Ag;Aq;Nd;Asn;Cc;Eq;Gy;Yf;bb:;AeA;Aw;MOVB	R4, (R5)(R7);Ao2;Bm;AdY;Ch;Bh;Alv;Ek;BHS	cl;Er;Ap;Fj;Ct;BNE	ck;Ai;Bl;Ar;Ah;Aa;Ay;Bx;Gx;Dc;bc:;AcY;BNE	bq;Fp;ADD	$15, R5, R7;Am;AkN;Aw;MOVD	R7, 168(RSP);Ax;MOVD	R8, 160(RSP);MOVD	$3, R2;Sd;bd:;Am;Fp;Ari;Jx;AfX;be:;AuX;Co;TBZ	$63, R6, bf;Asf;Bo;Al;Aj;Ak;Am;Auz;Ail;Gx;Fp;AfX;Ari;Eu;Aa;bf:;MOVBU	(R3)(R7), R9;Mv;Aa4;Bad;Ol;Co;Cl;Wu;Lr;Uf;Ec;Ap;Jz;Di;BNE	ci;Ai;Ar;Ah;Aa;Ay;Gx;Dc;Bx;AgV;Jd;AcY;BEQ	bd;CBNZW	R7, bq;Lg;bg:;Ai;Am;Ar;Ah;Aa;Ay;Bx;Gx;Dc;bh:;Mg;TBZ	$63, R1, bi;Amu;Aj5;Al;Aj;Ak;Qr;Gx;AaF;Bi;Aa;bi:;Aoq;Hx;BGT	bj;CBZW	R6, bl;BNE	bk;AbA;bj:;Afm;BLE	bp;ApY;BEQ	by;bk:;Alb;BNE	bo;bl:;Qp;AlF;Ry;BNE	bm;Id;Lx;bm:;Av7;Aa3;bn:;Baa;AlY;Do;Ym;Fo;Sf;Hg;BHS	ch;Lo;Ap;Cj;Cf;BEQ	bg;Kt;bo:;Sz;JMP	bq;bp:;Sz;bq:;Am;AoD;Gm;ADD	$15, R8, R9;AkL;Aw;MOVD	R7, 168(RSP);Be;BdI;Az;MOVD	R10, 136(RSP);JMP	bs;br:;Ai;At;Am;Ar;Ah;Aa;Ay;Bx;Gx;Dc;Am;AfX;Gm;AbN;Are;bs:;Co;TBZ	$63, R6, bt;MOVD	R3, 184(RSP);BhY;Bo;Al;Aj;Ak;Am;Qq;Gx;Ack;AfX;Gm;AbN;Are;Eu;Aa;bt:;Aoo;CBZW	R5, bx;Abr;BEQ	bx;Nr;Jc;Cu;Ku;Di;BHS	c9;Hf;Ap;Vf;Dn;BNE	c8;Bz;Bw;Ba;Cn;Cy;CBNZW	R0, bw;Aad;Kx;Od;AlG;Abt;BNE	bu;Df;Uo;bu:;AkA;Ahs;bv:;Bac;Sl;Ej;Au;Gf;AzQ;Hg;BHS	c7;Ck;Fm;Cj;Gq;AeM;JMP	c6;bw:;At;Am;Gm;Kk;Gx;bx:;Ahh;As;Do;Jc;Cu;Ku;Di;BHS	c5;Hf;Ap;Vf;Dn;BNE	c4;Bz;Bw;Ba;Ge;CBZW	R0, b6;JMP	c3;by:;AbO;Wv;AaS;Ahs;Bab;Adh;Ej;Ym;Fo;Sf;Hg;BHS	cf;Lo;Ap;Cj;Cf;BNE	ce;Ai;Am;Ar;Ah;Aa;Ay;Gx;Ok;Db;AcW;BNE	c0;Bd;bz:;MOVD	168(RSP), R4;AfB;Ov;Aa3;AqF;Arh;Np;Vz;Bb;Ex;Dn;BHS	cd;Ck;Ap;Cj;Cf;BNE	cc;Ai;Am;Ar;Ah;Aa;Ay;Db;c0:;MOVD	152(RSP), R4;AfA;CBZW	R4, c1;Et;AbB;c1:;Am;Awa;Bm;Np;Fx;Bb;Ex;Dn;BHS	cb;Ck;Ap;Hl;Ct;BNE	ca;Bz;Bw;Ba;Cn;Qo;c2:;Am;Fv;Bj;MOVD	$43, R4;MOVH	R4, (R3)(R1);Lj;Cz;Dg;Bt;c3:;At;Yf;Ey;Lv;c4:;Ae;Bd;Ad;Ac;c5:;Ab;c6:;Ad;Ac;c7:;Ab;c8:;Ae;Bd;Ad;Ac;c9:;Ab;ca:;Ae;Av;Ad;Ac;cb:;Ab;cc:;Ae;Ad;Ac;cd:;Ab;ce:;Ae;Ad;Ac;cf:;Ab;cg:;Ae;Ad;Ac;ch:;Ab;ci:;Ae;Bo;Ad;Ac;cj:;Ab;ck:;Ae;Av;Ad;Ac;cl:;Ab;cm:;Ae;Bd;Ad;Ac;cn:;Ab;co:;Bf;Bd;Ad;Ac;cp:;Ab;cq:;Ae;Av;Ad;Ac;cr:;Ab;cs:;Bf;Bd;Ad;Ac;ct:;Ab;cu:;Bf;Bd;Ad;Ac;cv:;Ab;cw:;Bf;Bd;Ad;Ac;cx:;Ab;cy:;Bf;Bd;Ad;Ac;cz:;Ab;d0:;Bf;Bd;Ad;Ac;d1:;Ab;Fa

TEXT ·Fn117(SB), $208-20
Dl;Dj;Dm;Dw;Dx;Yp;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;ADD	$17, R1, R5;As;Amz;Bam;Apz;Aoz;Ao;Pr;Ch;Bh;Aqr;Jg;BHS	cm;Er;Ap;Hl;Ct;BNE	cl;Ai;Bl;Ah;Aa;Cr;Dx;Ag;Aq;Nc;a1:;Ot;AmE;Tg;MOVW	R7, 68(RSP);AhF;Wf;Awj;Ax;MOVBU	(R4)(R8), R9;Mv;Aa4;MOVB	R9, (R4)(R8);Ahn;Ax;AgB;Ch;Bh;AzG;Abo;BHS	ck;Er;Ap;Fj;Ct;Gn;Ai;Bl;Ar;Ah;Aa;Cr;Dx;Acn;CMPW	$124, R5;Ag;Aq;Nc;Lz;Auo;a2:;Fd;Ha;Gc;a3:;BgH;CMPW	$124, R10;Ag;Aq;Nc;Kk;Ad2;Ha;Ey;Nm;Ar1;a4:;Avm;Ave;Ch;TBZ	$63, R3, a5;BcY;De;Al;Aj;Ak;MOVW	68(RSP), R2;CMPW	$124, R2;Ag;Aq;Arh;Nc;Lz;Auo;Ad2;AgW;Ds;Aa;a5:;MOVW	(R4)(R6), R10;SUB	$10, R10, R10;CBZW	R10, aj;AyE;Wb;ADD	$24, R2, R10;Az;MOVW	(R4)(R10), R4;Ch;Bh;Bkb;CMP	R10, R4;BHS	ci;Er;Ap;Oi;Ct;BNE	ch;Ai;Bl;Ah;Ba;Cn;Cy;Acn;CMPW	$124, R5;CBNZW	R0, ah;Lz;Xy;CMPW	$92, R7;Za;La;ADD	$15, R7, R8;Ax;Ac7;Mv;Aa4;MOVB	R9, (R3)(R8);Am;Ao1;Be;Agv;Au;Gf;Alz;Lr;BHS	cg;Ck;Fm;Xt;Jf;BNE	cf;MOVD	R8, 136(RSP);Ai;At;Ar;Ah;Aa;Ay;Gx;Dc;SUB	$33, R5, R6;AqN;Fh;CMPW	$15, R6;BLO	a6;Baw;SUB	$58, R6, R8;CMPW	$7, R8;BLO	a6;SUB	$91, R6, R6;CMPW	$6, R6;BLO	a6;SUB	$123, R5, R6;AqN;Afm;BHI	a3;a6:;Sl;Fz;Ry;Abe;Id;Dd;a7:;ADD	$1, R6, R5;Aa3;a8:;Et;Kk;Vc;Po;Bu;Ad2;Acn;La;Kc;a9:;Wq;AcN;BgV;Eo;aa:;CMPW	$32, R7;Mh;Wq;BgV;Eo;ab:;AhF;Aa5;Wq;Bu;ac:;La;ADD	$15, R7, R8;Ax;Ww;Ru;Fd;Ld;ad:;Hp;Api;ae:;AsK;Ad2;Kc;af:;La;ADD	$15, R7, R9;Be;AhW;Mv;Rg;ADD	$1, R10, R8;Aa4;Cz;ag:;ADD	$15, R7, R10;Az;MOVB	R9, (R3)(R10);Am;Ao1;Be;Agv;Au;Gf;Alz;Lr;BHS	ce;Ck;Ap;Fj;Ct;BNE	cd;MOVW	R0, 96(RSP);Ave;Ai;At;Ar;Ah;Aa;Cr;Dx;Auo;AhF;Ag;Aq;Nc;Lz;Ad2;AgW;Gc;ah:;At;Ag;Aq;Nc;Lz;Ad2;AgW;Mq;Bv;Po;Ih;ai:;AhF;aj:;CBNZW	R8, ak;Aft;TSTW	R9, R7;AcE;ak:;Tg;SUB	$10, R7, R7;CBZW	R7, al;Wo;Ae6;AeA;Aw;MOVBU	(R4)(R7), R10;Nx;Yw;MOVB	R10, (R4)(R7);AaY;Aw;Jn;Ch;Bh;Jh;Hr;BHS	cc;Er;Ap;Fj;Ct;BNE	cb;Ai;Bl;Ar;Ah;Aa;Ay;Gx;Dc;Bx;Wm;Mi;Ag;Aq;Nc;Ad2;AgW;Ey;Gy;Lz;al:;AeA;Aw;MOVBU	(R4)(R7), R10;Nx;Yw;MOVB	R10, (R4)(R7);AaY;Aw;Jn;Ch;Bh;Jh;Hr;BHS	ca;Er;Ap;Fj;Ct;BNE	c9;Ai;Bl;Ar;Ah;Aa;Ay;Bx;Gx;am:;Ag;Awf;As;AiW;MOVH	ZR, (R3)(R5);AeA;Aq;Ahn;Aw;Agk;Ax;AmO;Hh;an:;Bh;Bu;Nv;Bt;ao:;Avl;Bhe;Ai;Bl;Ar;Ah;Aa;Ay;Qn;MOVBU	(R3)(R5), R4;Si;Ye;Ag9;Mf;Wq;Kv;Aql;ADD	R4, R6, R4;Bx;MOVB	R4, (R3)(R5);Ag;Aq;Gx;Pg;Aab;ap:;Co;TBZ	$63, R6, aq;Amu;Bo;Al;Aj;Ak;Ag;Aq;Qr;Gx;Qn;Pg;Aab;Eu;Aa;aq:;MOVW	(R3)(R4), R9;CMPW	$32, R9;AcG;AhJ;Ze;ar:;MOVBU	(R3)(R7), R10;AhJ;Abj;Xv;Js;as:;Aew;Aph;at:;MOVB	R11, (R3)(R7);Ol;Co;Cl;AzJ;Wk;Abc;Ec;Ap;Jz;Di;Oy;Mz;au:;Nc;Kv;AlB;Aof;AqI;CBZW	R7, b0;Amz;Ao0;Aw;Bdv;Fd;Ha;Ii;av:;Ae;Bo;Ad;Ac;aw:;Ab;ax:;BgP;ADD	$4, R10, R10;Bf;Ag;Aq;Gx;Ade;Gy;MOVD	R9, R8;Amp;Jw;Nc;ay:;Avf;An8;Co;TBZ	$63, R6, az;Amt;Bo;Al;Aj;Ak;Ag;Aq;AfV;Ade;Rl;Eu;Aa;az:;MOVW	(R3)(R7), R4;AkT;Bm;Np;AaQ;Bb;Af;An;Bp;Apr;Em;Dr;Ph;CBZW	R0, b1;Bbx;Aih;MOVBU	(R6)(R7), R8;AtQ;Mv;Ah2;Rz;BLO	ax;AfS;Ajk;Bf;Ag;Aq;Po;Gy;Jw;b0:;CMPW	$124, R9;Sa;Pm;Bu;Fd;Is;b1:;Bf;Gk;Fb;b2:;Ai;Jl;Bl;Ar;Ah;Ab8;ArH;Arl;Ag;Aq;Gx;Ann;Aak;Ia;b3:;Aen;AuC;Co;TBZ	$63, R6, b4;MOVD	R3, 184(RSP);An0;Jl;Bo;Al;Aj;Ak;Ag;Aq;Qq;Gx;Aco;Ab8;Rn;Eu;Ann;b4:;CBZW	R5, b5;AoA;AaZ;As;Amz;Be;BdH;Lw;b5:;AoA;As;AqJ;Hp;Api;MOVB	R8, (R3)(R5);AeE;As;Do;Jc;AmA;AzT;Di;AeR;Hf;Ap;Fs;Dn;Aa7;Ae;Bd;Ad;Ac;b6:;Ab;b7:;Ai;Jl;Bl;Ar;Ah;Ab8;ArH;Arl;Ag;Aq;Gx;Nc;Rn;Ba5;b8:;Co;TBZ	$63, R6, b9;Asf;Jl;Bo;Al;Aj;Ak;Ag;Aq;Ail;Gx;Nc;Ab8;Rn;Ba5;Eu;b9:;MOVW	(R3)(R4), R10;CMPW	$31, R10;BLE	ba;CMPW	$44, R10;BGT	be;CMPW	$32, R10;Aa8;Lg;ba:;AyY;Rv;bb:;MOVBU	(R3)(R5), R11;AyY;BNE	bc;Hm;Pc;bc:;ADD	$1, R11, R10;Yw;bd:;MOVB	R10, (R3)(R5);Agv;Co;MOVD	R6, 168(R7);LDP	40(R7), (R6, R10);AcT;AeY;Ec;Fm;Xt;Jf;BEQ	b7;Zp;be:;CMPW	$45, R10;BEQ	c0;CMPW	$58, R10;BEQ	bf;CMPW	$124, R10;Rv;Tz;Qj;bf:;AoA;As;MOVBU	(R3)(R5), R9;Mv;Aa4;MOVB	R9, (R3)(R5);AeE;As;Do;Jc;AmA;AzT;Di;BHS	c8;Hf;Fm;Xt;Jf;BNE	c7;Ai;Jl;Bl;Ar;Ah;Aa;Ay;Gx;Dc;Bx;AcY;BNE	bg;Ag;Aq;Pm;Rn;Zq;bg:;Gy;Fb;bh:;Cz;Kf;bi:;Ai;Jl;Bl;Ar;Ah;Ab8;ArH;Arl;Ag;Aq;Gx;Tq;Aup;bj:;AuD;Aem;Jc;TBZ	$63, R5, bk;BcS;Jl;Bd;Al;Aj;Ak;Ag;Aq;Adi;Gx;Ab8;Tq;Fn;Aup;bk:;Atd;SUB	$9, R6, R9;Mx;BGT	bl;CBZW	R9, bn;BNE	bm;JMP	bs;bl:;Ak9;BLE	bu;CMPW	$4, R9;BEQ	bs;bm:;ApX;BNE	bq;bn:;ADD	$15, R1, R9;Be;AhV;Abt;BNE	bo;Df;JMP	bp;bo:;ADD	$1, R10, R6;Ahs;bp:;MOVB	R6, (R3)(R9);AaX;Ao;Ej;Ce;AmA;AzT;Di;AcM;Hf;Ap;Fs;Dn;BEQ	bi;Uo;bq:;CMPW	$124, R6;BNE	bu;ADD	R0, R8, R6;Tb;Jw;Fn;br:;Ee;Id;Is;bs:;Pv;MVN	R1, R1;AND	$1, R1, R1;AgK;ADD	R4, R1, R1;CMPW	R1, R8;AeN;Jl;Gk;Fb;bt:;AkG;Bj;MOVD	$45, R2;Xw;AmA;Cz;Nv;Bt;bu:;Jl;Gk;Fb;bv:;Ae;Bd;Ad;Ac;bw:;Ab;bx:;De;Ad;Ac;by:;Ab;bz:;Ag;Aq;Pm;Rn;c0:;Jc;TBZ	$63, R5, c1;Amt;Jl;Bd;Al;Aj;Ak;Ag;Aq;AfV;Gx;Ab8;Rn;Fn;c1:;Awi;Ao;MOVBU	(R3)(R6), R9;Mv;Aa4;MOVB	R9, (R3)(R6);AaZ;Be;Agv;Ce;AmA;LDP	40(R7), (R5, R10);AcT;BHS	c6;Hf;Fm;Xt;Jf;BNE	c5;MOVD	R6, 152(RSP);BdH;Ai;Jl;Bl;Ar;Ah;Aa;Ay;Gx;Dc;Bx;AcY;BEQ	bz;Aeg;Ko;AyP;BEQ	c2;Ag;Aq;Ai1;Bu;Ab8;Kf;c2:;Nc;AqJ;Hp;Api;MOVB	R8, (R3)(R5);Qn;Do;Jc;Cu;Ku;Di;BHS	c4;Hf;Ap;Cj;Cf;Afe;MOVW	R7, 104(RSP);Ai;Am;Ar;Ah;Ab8;ArH;Arl;Ag;Aq;Gx;MOVW	104(RSP), R8;Bu;Kf;c3:;Ae;Ad;Ac;c4:;Ab;c5:;De;Ad;Ac;c6:;Ab;c7:;De;Ad;Ac;c8:;Ab;c9:;Ae;Av;Ad;Ac;ca:;Ab;cb:;Ae;Av;Ad;Ac;cc:;Ab;cd:;Ae;Av;Ad;Ac;ce:;Ab;cf:;De;Ad;Ac;cg:;Ab;ch:;Ae;Av;Ad;Ac;ci:;Ab;cj:;Ae;Av;Ad;Ac;ck:;Ab;cl:;Ae;Av;Ad;Ac;cm:;Ab;Fa

TEXT ·Fn125(SB), $320-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AwH;Ao;Sh;Hx;Ue;Rc;Ew;a1:;ADD	$1, R3, R7;Aw;Ql;a2:;ADD	$10, R3, R8;Ax;Qm;CBZW	R8, a3;Ib;Fl;a3:;ADD	$8, R3, R8;Ax;Qm;CBZW	R8, a4;Ib;Fl;a4:;ADD	$9, R3, R8;Ax;Qm;a5:;ADD	$5, R3, R9;Be;AhZ;Mx;Za;AoB;Be;Aaw;CBZW	R9, a9;Avv;Ajg;CMPW	$123, R11;BNE	a6;TBNZ	$0, R7, a9;If;a6:;CMPW	$125, R11;CSET	NE, R11;ORR	R11, R7, R11;TBNZ	$0, R11, a9;a7:;Av9;Ca;Be5;Axa;Kb;Be;AhZ;TBZ	$4, R9, a9;Aez;Bs;AgE;Au;Bb;It;Hw;BHS	fz;Ea;Cx;Gz;Lb;BNE	fy;MOVD	R10, 264(RSP);MOVD	R3, 256(RSP);Ai;Bl;Ah;Aa;Dq;Dx;Am;Rs;Bm;Acb;Ch;Xj;MOVW	(R2)(R6), R2;Bh;Jh;Rw;BHS	fx;AxB;Ap;Fs;Dn;BNE	fw;BhF;Asl;Ai;Ar;Ah;Aa;Ay;Amc;Ok;Db;MOVW	140(RSP), R6;CMPW	$123, R6;CSET	EQ, R6;Ak7;Aft;TSTW	R6, R7;Abf;CMPW	$125, R4;Alu;ORR	R4, R6, R4;CBZW	R4, a8;Et;Bu;Kt;a8:;Qt;Np;Fx;Bb;Ex;Dn;BHS	fv;Ck;Ap;Cj;Cf;BNE	fu;Ai;Am;Ar;Ah;Aa;Ay;Bn;ArC;Do;Au;Bb;Ex;Dn;BHS	ft;Ck;Ap;Gz;Cf;BNE	fs;Bz;Am;Bw;Ba;Cn;Gj;AeC;Bm;Qo;MOVD	$5, R6;AsY;Cz;Kt;a9:;Avc;MOVW	R8, 180(RSP);AcS;Awk;Ao;MOVW	(R5)(R6), R9;ApR;Afs;ORR	R10, R7, R10;TBNZ	$0, R10, b3;Aoy;Az;Ats;Ao4;Kb;Be;MOVBU	(R5)(R9), R10;TBNZ	$0, R10, ab;TBZ	$1, R10, aa;MOVD	$34, R10;Eo;aa:;SBFX	$2, R10, $1, R10;AND	$96, R10, R10;Eo;ab:;MOVD	$39, R10;ac:;AmI;MOVD	R9, 256(RSP);MOVW	R10, 88(RSP);Xv;Ld;ad:;Ag;Aq;Xj;Mf;AjJ;Oe;AjV;Ad7;Cc;Eq;Bg;ae:;MOVW	R11, 116(RSP);Au;TBZ	$63, R4, af;MOVD	R5, 272(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;MOVD	272(RSP), R5;Xj;Mf;AjJ;Oe;AjV;Ad7;Cs;Aa;af:;Avw;MOVD	R12, 248(RSP);Be7;CMPW	$92, R13;Abi;MOVBU	(R5)(R9), R13;TBZ	$3, R13, an;AwW;Cb;MOVW	(R5)(R13), R5;Au;Bb;Bke;CMP	R14, R5;BHS	fr;Ea;Cx;Fs;Ek;BNE	fq;MOVD	R13, 240(RSP);Ai;Bl;Ar;Ah;Aa;Ay;Ux;AfB;TBNZ	$0, R5, ah;TBZ	$1, R5, ag;MOVD	$34, R5;Ir;ag:;SBFX	$2, R5, $1, R5;AND	$96, R5, R5;Ir;ah:;MOVD	$39, R5;ai:;AbT;Xy;Ne;CMPW	$92, R7;BEQ	aj;CMPW	R7, R5;Zb;aj:;Uw;Do;BiZ;Fo;Sf;Hg;BHS	fp;Lo;Ap;Cj;Cf;BNE	fo;Ai;Am;Ar;Ah;Aa;Ay;Ne;Qt;MOVW	(R3)(R4), R7;Ux;AbT;ak:;SUB	$10, R7, R5;CBZW	R5, am;Abr;Yx;Ag;Aq;Xj;Mf;Aap;AjV;Ad7;Ve;Eq;Bg;AjJ;Ld;al:;Uw;Do;BiZ;Fo;Sf;Hg;BHS	fn;Lo;Ap;Cj;Cf;BNE	fm;Ai;Am;Ar;Ah;Aa;Ay;Qt;Ok;Db;AcW;Ru;Ux;Nl;am:;Uw;Do;SUB	$1, R8, R5;Cu;Ku;Di;BHS	fl;Hf;Ap;Cj;Cf;BNE	fk;Ai;Am;Ar;Ah;Aa;Du;Bn;Ag;Aq;Bg;Xj;Mf;AjJ;Oe;AjV;Ad7;Ld;an:;ADD	$12, R2, R14;Cv;Bfa;Au;Bb;Bke;CMP	R14, R5;BHS	fj;Ea;Cx;Qy;Ek;BNE	fi;MOVW	R13, 164(RSP);Ai;Bl;Ah;Aa;Dq;Dx;MOVW	164(RSP), R1;TBZ	$6, R1, aq;Am;Rs;Bm;Acb;Ch;Bh;Aqr;Hw;BHS	fh;AxB;Ap;Fs;Dn;BNE	fg;AiT;Ai;Ar;Ah;Aa;Ay;Qt;Ok;Db;CMPW	$78, R4;Oy;CMPW	$117, R4;Oy;CMPW	$85, R4;Zc;ao:;Ads;Np;Fx;Bb;Ex;Dn;BHS	ff;Ck;Ap;Cj;Cf;BNE	fe;Ai;Am;Ar;Ah;Aa;Du;Bn;Ag;Aq;Bg;Xj;Mf;AjJ;Oe;AjV;Mz;ap:;Am;Fv;Bj;Kw;Xw;Et;AtR;Kt;aq:;Am;Fv;Bj;AqW;Agp;Et;AtR;Eq;Kt;ar:;SUB	$123, R13, R14;CBZW	R14, as;CMPW	$1, R14;BEQ	au;CMPW	$2, R14;Zd;as:;MOVBU	(R5)(R9), R14;TBZ	$4, R14, au;Aez;Bs;Ky;Au;Bb;Ex;Dn;BHS	fd;Ck;Ap;Gz;Cf;BNE	fc;Ai;Bl;Ah;Ba;Cn;Gj;AeC;Bm;Qo;Si;AsY;AtR;Kt;at:;CBZW	R13, b3;au:;CMPW	R13, R10;AeL;CMPW	$10, R13;Afu;ORN	R11, R12, R11;TBNZ	$0, R11, av;MOVBU	(R5)(R9), R11;TBZ	$5, R11, d7;av:;AwV;Ca;AgC;Au;Bb;Afx;Afh;BHS	fb;Ea;Cx;Fs;Ek;BNE	fa;Ai;Bl;Ar;Ah;Aa;Du;Bn;Ag;Aq;Bg;Xj;Mf;AjJ;Oe;AjV;Us;Ld;aw:;MOVBU	(R5)(R9), R3;TBNZ	$5, R3, az;TBZ	$0, R11, ax;MOVD	$4, R1;Ii;ax:;AaW;Bs;Ky;Au;Bb;Ex;Dn;BHS	f9;Ck;Ap;Fj;Ct;BNE	f8;Ai;Bl;Ar;Ah;Aa;Du;Aeo;ADD	$24, R3, R3;Bs;Bn;MOVB	ZR, (R5)(R3);MOVD	264(RSP), R3;Ane;Co;MOVW	R6, (R5)(R3);Aq;MOVD	$6, R1;ay:;AaV;Bs;MOVH	R1, (R5)(R3);Aez;Bs;Ky;Au;Bb;Ex;Dn;BHS	f7;Ck;Ap;Gz;Cf;BNE	f6;Ai;Bl;Ah;Ba;Qo;Cz;Kt;az:;Aez;Bs;AgE;Au;Bb;Kh;Rw;BHS	f5;Ea;Cx;Qy;Ek;BNE	f4;MOVD	R3, 256(RSP);Ai;Bl;Ah;Aa;Dq;Dx;Am;Rs;Bm;BeG;Ch;Bh;Alv;CMP	R5, R2;BHS	f3;Axv;Ap;Fs;Dn;BNE	f2;AiT;Ai;Ar;Ah;Aa;Ay;Qt;Dc;Bx;Aeg;Um;BEQ	b0;Ux;Np;AaQ;Bb;Ex;Dn;BHS	f1;Ck;Ap;Gz;Cf;BNE	f0;Bz;Am;Bw;Ba;Cn;Gj;AeC;Bm;Qo;Si;AsY;Cz;Kt;b0:;Uw;Do;Co;Cl;Aqu;Hg;BHS	ez;Ec;Ap;Cj;Cf;BNE	ey;Ai;Am;Ar;Ah;Aa;Ay;Qt;Ok;Db;AjY;Alq;BEQ	b1;Ux;Np;Fx;Bb;Ex;Dn;BHS	ex;Ck;Ap;Gz;Cf;BNE	ew;Bz;Am;Bw;Ba;Cn;Gj;AeC;Bm;Qo;Si;AsY;Cz;Kt;b1:;BfO;TBNZ	$0, R1, b2;Ads;Np;Fx;Bb;Ex;Dn;BHS	ev;Ck;Ap;Cj;Cf;BNE	eu;Ai;Am;Ar;Ah;Aa;Ay;Bn;ArC;Do;Au;Bb;Ex;Dn;BHS	et;Ck;Ap;Gz;Cf;BNE	es;Bz;Am;Bw;Ba;Cn;Gj;AeC;Bm;Fp;ADD	$24, R5, R5;As;Aij;MOVD	$6, R7;MOVH	R7, (R3)(R4);MOVB	ZR, (R3)(R5);Amc;Dc;Ce;MOVW	R5, (R3)(R4);Cz;Mr;Kt;b2:;Am;Fv;Bj;Kw;Xw;Et;Cz;Kt;b3:;Aoz;Ao;AgF;Au;Bb;AbG;Zi;BHS	er;Ea;Cx;Qy;Ek;BNE	eq;AmI;Ai;Bl;Ah;Aa;Dq;Dx;AqP;Ll;Lv;b4:;Acq;Cq;Bv;Wz;b5:;MOVW	R1, 84(RSP);Ch;TBZ	$63, R3, b6;MOVD	R2, 304(RSP);BhV;De;Al;Aj;Ak;Acq;MOVD	304(RSP), R2;AjE;Ds;Aa;b6:;Jo;AwY;ADD	$8, R5, R7;ADD	$24, R5, R8;MOVWU	R5, R9;MOVD	R9, 256(RSP);Ao;AmH;Aw;MOVD	R7, 240(RSP);Ax;BdB;Hm;Lw;b7:;Aj2;Bhd;Ai;Bd;Ci;Ah;Aa;Dq;Dx;Acq;Jo;AbT;Amb;Adr;Oe;Ano;AgK;b8:;Bhd;Aj2;Ch;TBZ	$63, R3, b9;MOVD	R2, 296(RSP);De;Al;Aj;Ak;Acq;MOVD	296(RSP), R2;AgK;Jo;AbT;Amb;Adr;Oe;Ano;Ds;Aa;b9:;MOVW	(R2)(R9), R11;SUB	$9, R11, R12;Ays;BGT	bb;CBNZW	R12, ba;AwR;Se;ba:;BNE	bc;Wz;Hm;Se;bb:;AyB;BEQ	bq;CMPW	$4, R12;BGT	bc;Hm;Se;bc:;SUB	$32, R11, R12;CBNZW	R12, bd;Nx;Se;bd:;SUB	$33, R11, R13;CMPW	$1, R13;BLS	bp;CMPW	$3, R12;BEQ	bh;CMPW	$92, R11;AcQ;MOVW	(R2)(R7), R11;Ch;Bh;Bkd;CMP	R12, R11;BHS	ep;ADD	R11<<4, R3, R3;Ap;MOVD	Ty1(SB), R11;Wk;BNE	eo;Ai;Bd;Ci;Ah;Aa;Ay;Ux;Dc;Bx;CMPW	$13, R5;Zg;Uw;Do;Co;Cl;Ff;Ed;BHS	en;Ec;Ap;Cj;Cf;BNE	em;Ai;Am;Ci;Ah;Aa;Ay;Bx;Ux;Dc;be:;Wm;Afa;Acq;Jo;Amb;Adr;Aap;Cq;AgK;Ano;Gy;AbT;Se;bf:;Arw;Do;Co;Cl;Ff;Ed;BHS	el;Ec;Ap;Fr;Cf;BNE	ek;Bz;Am;Bw;Ba;Ge;CBZW	R0, bm;Af4;At;Acq;AbT;Amb;Adr;Oe;Mc;AgK;Ano;Jo;bg:;MOVW	(R2)(R6), R11;Ch;Bh;Bkd;CMP	R12, R11;BHS	ej;ADD	R11<<4, R3, R3;Ap;MOVD	Ty1(SB), R11;Wk;BEQ	b7;JMP	ei;bh:;Vw;Ahe;Aw;Zw;Ayh;ADD	$2, R6, R7;Aw;Zw;Ayh;MOVWU	R6, R7;Zw;Ayh;ADD	$11, R6, R7;Aw;Zw;Kp;AcR;bi:;TBZ	$0, R4, bo;AwX;MOVHU	R10, R7;Bm;Asl;CMNW	$1, R1;CSEL	EQ, R7, R1, R7;AaL;MOVD	$35, R1;Na;bj:;Oe;MOVW	(R3)(R9), R1;Jo;Vw;Hn;Cq;Bv;Qt;bk:;MOVW	R1, 176(RSP);Ch;TBZ	$63, R3, bl;MOVD	R2, 272(RSP);De;Al;Aj;Ak;Aud;Bbp;Qt;Jo;Vw;Hn;Oe;Ds;Aa;bl:;BeH;Ch;Bh;Bkb;CMP	R10, R8;BHS	eh;ADD	R8<<4, R3, R3;Ap;MOVD	Ty1(SB), R8;Hg;BNE	eg;Ai;Bd;Ci;Ah;Aa;Ay;Bn;Aud;CBZW	R1, b4;Ul;BNE	bj;Mm;bm:;At;Ey;JMP	d7;bn:;Vw;Qj;bo:;Ey;JMP	d7;bp:;Vw;Qj;bq:;Vw;br:;ADD	$24, R5, R7;Aw;BeJ;Ch;Bh;AzG;Ak3;BHS	ef;Apd;Ap;MOVD	Ty0(SB), R7;Ed;BNE	ee;Bz;Bd;Bw;Ba;Cn;Cy;Ajq;ORR	R5, R0, R5;TBNZ	$0, R5, bs;Fp;AbU;Vv;Rm;JMP	c3;bs:;Fp;ADD	$4, R5, R6;Ao;Xy;CBNZW	R7, bt;AbU;Vv;Rm;AbB;bt:;MOVWU	R5, R8;MOVW	(R3)(R8), R1;ADD	R7<<1, R1, R9;SUB	$2, R9, R9;Be;MOVHU	(R3)(R9), R9;Vv;Aew;Ca;Sg;Ez;Vq;CSEL	EQ, R12, ZR, R12;Rx;BNE	bu;MOVHU	R12, R11;Ac2;BHI	c7;bu:;ADD	$2, R10, R8;Ax;Ww;CBZW	R8, bw;MOVHU	R12, R8;Alt;BLO	bv;AbU;Rm;AbB;bv:;AbU;AbA;bw:;MOVWU	R10, R8;Ww;CBZW	R8, bx;AbU;Rm;AbB;bx:;AbU;MOVW	(R3)(R8), R11;SUB	$34, R11, R11;ADD	$3, R10, R13;Cb;AqH;MOVWU	R11, R14;MOVD	$4611686018427387937, R15;LSR	R14, R15, R14;CMPW	$63, R11;CSET	LO, R11;AND	R11, R14, R11;AND	R13, R11, R11;MOVW	180(RSP), R13;ORR	R11, R13, R11;TBZ	$0, R11, by;Rm;AbB;by:;MOVHU	R12, R11;Ac2;BHS	c1;bz:;ADD	$24, R5, R11;Ca;Sg;CBZW	R11, c0;Rm;AbB;c0:;Rm;Ac2;BGE	c2;Am;Fv;Bj;MOVD	$2, R8;MOVH	R8, (R3)(R1);Akp;MOVW	R1, (R3)(R6);Cz;Eb;Kt;c1:;Rm;c2:;MOVWU	R10, R6;Fz;Mf;ORN	R6, R7, R6;TBZ	$0, R6, c6;c3:;CMNW	$1, R11;BNE	c5;ADD	$3, R10, R6;Ao;Fz;Hx;BNE	c4;Am;Ys;Ao;AmH;Bu;Wt;c4:;Bu;Eb;Kt;c5:;Bu;Eb;Kt;c6:;Am;Fv;Bj;MOVH	ZR, (R3)(R1);Cz;Eb;Kt;c7:;Akz;ADD	$8, R5, R5;As;MOVW	(R3)(R5), R10;AhM;BHS	cf;AmI;MOVD	R8, 256(RSP);MOVD	R5, 248(RSP);AuR;AkP;AhM;CSINC	HI, R10, R7, R7;CMPW	$8, R7;AfM;CSEL	HI, R7, R9, R7;MOVW	R7, 172(RSP);ADD	R7, R7, R9;CBZW	R9, cd;CBZW	R1, cc;MOVW	R1, 108(RSP);Avm;SUB	$8, R1, R10;Az;MOVD	(R3)(R10), R10;MOVW	R10, R11;AkU;Pd;LSL	R11, R13, R11;Bhl;MOVD	R13, 224(RSP);SBFIZ	$1, R7, $31, R14;Ao5;AoP;LSR	$5, R10, R16;Ar7;BhB;Axc;MOVD	R17, 208(RSP);AoQ;SUB	R11, R1, R20;MOVW	R20, 156(RSP);Abu;Ac9;Azv;Ay5;CSEL	HI, R15, R11, R15;CMPW	R19, R11;CSEL	LO, R19, R11, R11;CMPW	$32768, R11;BLS	c8;BaN;ADD	R19, R11, R11;UBFX	$16, R11, $16, R11;Aes;Axn;BjF;Akk;CLZW	R11, R11;ADD	$32, R11, R11;Ah7;SUB	R11, R19, R11;Ca;AfF;LSL	R11, R21, R11;Ahw;Ahj;Aku;Cw;AhR;Ay5;BEQ	cb;JMP	c9;c8:;Akk;Ahw;Ahj;AyG;BEQ	c9;Aes;Ah7;Aku;Cw;AfF;AhR;CLZW	R11, R11;ADD	$32, R11, R11;SUB	R11, R19, R11;Ca;LSL	R11, R21, R11;Ay5;BEQ	cb;c9:;MOVD	R10, 200(RSP);Dz;Ei;At;Amr;Qw;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, ca;Ro;Qs;Ox;AmG;Ma;AnU;Lt;Abv;CBZW	R7, ci;MOVD	R4, 288(RSP);MOVW	R7, 152(RSP);Fd;Km;JMP	ck;ca:;Ago;AfL;Yj;Bu;AbC;cb:;MOVW	R20, R1;Axb;JMP	ch;cc:;Dz;Ei;At;Io;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn18(SB);Bq;Ba;Iu;Qo;Iy;AbC;cd:;Dz;Ei;At;Af;Dh;Ny;Ba;Iu;Qo;Iy;Bu;ce:;MOVD	248(RSP), R2;Pt;BhZ;ArB;MOVW	R0, (R4)(R2);MOVD	264(RSP), R2;MOVW	(R4)(R2), R7;Akz;MOVD	R2, R6;AnN;Bi;Cq;Bv;Cc;cf:;ADD	R7<<1, R1, R1;Bj;MOVH	R12, (R3)(R1);Avh;Am;Fv;Bj;Hj;MOVH	R6, (R3)(R1);Cz;Eb;cg:;Lj;AND	$1, R0, R0;Dg;Bt;ch:;SUB	$8, R1, R9;Be;AND	$31, R10, R10;UBFIZ	$1, R7, $31, R11;ORR	R11<<5, R10, R10;MOVD	R10, (R3)(R9);Fi;Eb;Ey;Iy;AbC;ci:;Fx;Fc;Ae;MOVW	156(RSP), R1;Al6;Adm;Af;An;Bp;Fy;Ba;Cn;Cy;MOVD	248(RSP), R5;Xj;MOVW	172(RSP), R7;AbU;MOVD	200(RSP), R10;AnN;MOVD	224(RSP), R1;JMP	ch;cj:;Nl;Ev;ck:;Nw;TBZ	$63, R1, cl;MOVW	R8, 188(RSP);Ae;Al;Aj;Ak;Bc;Af3;Adp;AnA;Bgk;Km;Bi;cl:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	cj;Ev;JMP	ci;cm:;Bg1;Ai;At;Ar;Ah;Ba;Cn;Cy;Am;Fp;AbT;AbU;Ajv;cn:;Bg1;Au;TBZ	$63, R4, co;MOVD	R3, 288(RSP);At;Av;Al;Aj;Ak;Am;Ba;MOVD	288(RSP), R3;Fp;AbT;AbU;Cs;Ajv;co:;MOVW	(R3)(R8), R7;CMPW	$81, R7;BLE	cu;SUB	$82, R7, R9;Mx;BGT	cp;CBZW	R9, cq;Zr;cp:;Afl;BEQ	cx;Ak9;BEQ	cy;SUB	$114, R7, R9;Mx;BGT	cs;CBNZW	R9, cr;cq:;ORR	$8, R0, R0;JMP	cy;cr:;BNE	ct;Zr;cs:;Afl;BEQ	cx;Ak9;BEQ	cy;ct:;SUB	$96, R7, R7;CBZW	R7, cz;Abq;BEQ	cv;Ap1;BEQ	cx;Zr;cu:;SUB	$66, R7, R9;CBNZW	R9, cw;cv:;ORR	$64, R0, R0;JMP	cy;cw:;SUB	$67, R7, R10;Afk;BLS	d6;CMPW	$4, R9;BNE	d0;cx:;ORR	$16, R0, R0;cy:;Ej;Au;Gf;AzP;Ed;BHS	e9;Ck;Ap;Fj;Ct;BEQ	cm;JMP	e8;cz:;Ys;Ao;Ej;Au;Gf;Aqv;Di;BHS	ed;Ck;Ap;Fj;Ct;BNE	ec;Ai;At;Ar;Ah;Aa;Ay;Bn;Adu;Do;Au;Bb;Ex;Dn;BHS	eb;Ck;Ap;Gz;Cf;BNE	ea;Bz;Am;Bw;Aa;Ay;Bn;Oq;ORR	$4, R2, R2;Am;Fp;At;Ba;Zr;d0:;Alc;BNE	d3;Ys;Ao;Ej;Au;Gf;AzP;Ed;BHS	e7;Ck;Ap;Fj;Ct;BNE	e6;AmH;Ai;At;Ar;Ah;Aa;Ay;Bn;Adu;Do;Au;Bb;It;Di;BHS	e5;Ck;Ap;Gz;Cf;BNE	e4;Bz;Am;Bw;Aa;Dq;MOVD	256(RSP), R3;Vh;Db;Yf;ORR	$2, R6, R7;CMPW	$34, R4;BEQ	d1;Am;Jl;Iy;Cc;Ba;Fp;Zr;d1:;Qt;BeH;Ce;Cu;AzI;CMP	R9, R8;BHS	e3;AxK;Es;Cj;Lc;BNE	e2;MOVW	R7, 136(RSP);Ai;Am;Ar;Ah;Aa;Ay;Ux;Ok;Db;CMPW	$34, R4;BEQ	d2;Am;Et;MOVW	136(RSP), R0;Cc;Fp;Zr;d2:;Qt;Np;Fx;Bb;Ex;Dn;BHS	e1;Ck;Ap;Cj;Cf;BNE	e0;Ai;Am;Ar;Ah;Aa;Ay;Bn;Adu;Do;Au;Bb;Ex;Dn;BHS	dz;Ck;Ap;Gz;Cf;BNE	dy;Bz;Am;Bw;Aa;Ay;Bn;Oq;MOVD	$34, R5;ORR	R5, R2, R2;Am;Fp;At;Ba;Zr;d3:;CMPW	$39, R7;BNE	d6;Ys;Ao;Ej;Au;Gf;AzP;Ed;BHS	dx;Ck;Ap;Fj;Ct;BNE	dw;AmH;Ai;At;Ar;Ah;Aa;Ay;Bn;Adu;Do;Au;Bb;It;Di;BHS	dv;Ck;Ap;Gz;Cf;BNE	du;Bz;Am;Bw;Aa;Dq;MOVD	256(RSP), R3;Vh;Db;Yf;ORR	$1, R6, R7;CMPW	$39, R4;BEQ	d4;Am;Jl;Iy;Cc;Ba;Fp;Zr;d4:;Qt;BeH;Ce;Cu;AzI;CMP	R9, R8;BHS	dt;AxK;Es;Cj;Lc;BNE	ds;Bh8;Ai;Am;Ar;Ah;Aa;Ay;Ux;Ok;Db;CMPW	$39, R4;BEQ	d5;Am;Et;MOVW	168(RSP), R0;Cc;Fp;Zr;d5:;Qt;Np;Fx;Bb;Ex;Dn;BHS	dr;Ck;Ap;Cj;Cf;BNE	dq;Ai;Am;Ar;Ah;Aa;Ay;Bn;Adu;Do;Au;Bb;Ex;Dn;BHS	dp;Ck;Ap;Gz;Cf;BNE	do;Bz;Am;Bw;Aa;Dq;Db;At4;MOVD	$33, R4;ORR	R4, R3, R7;Am;Jl;Iy;Cc;Ba;Fp;d6:;TSTW	$7, R0;BNE	d8;At;d7:;Et;Bu;Eb;Kt;d8:;ADD	$12, R5, R6;Ao;ADD	$16, R5, R7;Aw;Vj;AaT;ADD	$20, R5, R10;Az;Am7;MOVW	(R3)(R6), R12;Ac2;BHS	dh;AmI;AsB;MOVD	R10, 248(RSP);MOVW	R0, 124(RSP);Acy;Ac2;CSINC	HI, R11, R8, R11;Alg;Aia;Azs;AuM;CBZW	R12, dd;AuP;SUB	$8, R12, R8;Ax;MOVD	(R3)(R8), R8;MOVW	R8, R9;AND	$31, R9, R9;Pd;LSL	R9, R13, R9;MOVW	R9, R13;MOVD	R13, 224(RSP);MOVW	R11, R14;Ao5;AoP;LSR	$5, R8, R16;Ar7;BhB;Axc;MOVD	R17, 208(RSP);AoQ;SUB	R9, R12, R20;MOVW	R20, 132(RSP);Abu;Ac9;Azv;Azq;CSEL	HI, R15, R9, R15;CMPW	R19, R9;CSEL	LO, R19, R9, R9;CMPW	$32768, R9;BLS	d9;BaN;ADD	R19, R9, R9;BlK;Kb;Axn;BjF;Akk;ApG;AoL;Ah7;SUB	R9, R19, R9;Be;AfF;LSL	R9, R21, R9;Ahw;Ahj;Aku;Cw;AhR;Azq;BEQ	dc;JMP	da;d9:;Akk;Ahw;Ahj;AyG;BEQ	da;Kb;Ah7;Aku;Cw;AfF;AhR;ApG;AoL;SUB	R9, R19, R9;Be;LSL	R9, R21, R9;Azq;BEQ	dc;da:;MOVD	R8, 192(RSP);Dz;Ei;At;Amr;Ab5;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, db;Ro;Qs;Ox;AmG;AgM;Al9;Lt;Aqn;CBZW	R8, dk;Asm;Avg;Ha;Yc;JMP	dm;db:;Ago;AfL;Yj;BfU;Am;Cq;Xj;Adt;MOVD	248(RSP), R10;Anu;Bv;Cc;Ha;Fp;JMP	dj;dc:;MOVW	R20, R9;Axd;JMP	di;dd:;Big;Akd;Dz;Ei;ADD	$16, R11, R1;At;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, de;Ago;AfL;Yj;Tl;Cm;JMP	df;de:;AwQ;Bj;Tl;UBFIZ	$5, R2, $32, R6;BiK;Bdj;AkC;df:;Bf7;AnL;dg:;MOVD	248(RSP), R7;BhE;MOVD	264(RSP), R2;Bg4;Cq;Adt;Bv;Agj;MOVD	R1, R12;Aak;Cc;BfU;Am;Fp;dh:;MOVW	R9, (R3)(R7);ADD	R8, R12, R6;Ao;MOVB	R0, (R3)(R6);UBFX	$4, R0, $1, R6;ADD	$24, R5, R7;Aw;Bac;Fv;Bj;MOVD	$3, R6;MOVH	R6, (R3)(R1);Cz;Eb;Kt;di:;SUB	$8, R9, R12;Bk;AND	$31, R8, R8;Bix;ORR	R13<<5, R8, R8;MOVD	R8, (R3)(R12);dj:;Vj;ADD	$1, R8, R12;Io;AmP;MOVD	R12, R6;Eb;Ey;Iy;Amq;JMP	dg;dk:;Fx;Fc;Ae;At6;Al6;Qr;Af;An;Bp;Fy;Ba;Cn;Cy;BfU;Am;Fp;Xj;Adt;Af1;MOVD	248(RSP), R10;Anu;MOVD	224(RSP), R9;JMP	di;dl:;Vc;Ev;dm:;Nw;TBZ	$63, R1, dn;MOVW	R9, 184(RSP);Ae;Al;Aj;Ak;Bc;Amf;Adp;AgM;Bf6;MOVW	184(RSP), R9;Yc;Bi;dn:;Ao3;As;Gr;AkR;Ca;AqG;Aow;Zn;BHI	dl;Ev;JMP	dk;do:;Ae;Ad;Ac;dp:;Ab;dq:;Ae;Ad;Ac;dr:;Ab;ds:;Ee;Ad;Ac;dt:;Ab;du:;Ae;Ad;Ac;dv:;Ab;dw:;Ae;Av;Ad;Ac;dx:;Ab;dy:;Ae;Ad;Ac;dz:;Ab;e0:;Ae;Ad;Ac;e1:;Ab;e2:;Ee;Ad;Ac;e3:;Ab;e4:;Ae;Ad;Ac;e5:;Ab;e6:;Ae;Av;Ad;Ac;e7:;Ab;e8:;Ae;Av;Ad;Ac;e9:;Ab;ea:;Ae;Ad;Ac;eb:;Ab;ec:;Ae;Av;Ad;Ac;ed:;Ab;ee:;Ae;Gh;Ad;Ac;ef:;Ab;eg:;Ae;Pp;Ad;Ac;eh:;Ab;ei:;Ae;Ta;Ad;Ac;ej:;Ab;ek:;Ae;Ad;Ac;el:;Ab;em:;Ae;Ad;Ac;en:;Ab;eo:;Ae;Ta;Ad;Ac;ep:;Ab;eq:;Bf;Bd;Ad;Ac;er:;Ab;es:;Ae;Ad;Ac;et:;Ab;eu:;Ae;Ad;Ac;ev:;Ab;ew:;Ae;Ad;Ac;ex:;Ab;ey:;Ae;Ad;Ac;ez:;Ab;f0:;Ae;Ad;Ac;f1:;Ab;f2:;Ae;Bd;Ad;Ac;f3:;Ab;f4:;Bf;Bd;Ad;Ac;f5:;Ab;f6:;Ae;Ad;Ac;f7:;Ab;f8:;Ae;Av;Ad;Ac;f9:;Ab;fa:;Bf;Bd;Ad;Ac;fb:;Ab;fc:;Ae;Ad;Ac;fd:;Ab;fe:;Ae;Ad;Ac;ff:;Ab;fg:;Ae;Bd;Ad;Ac;fh:;Ab;fi:;Bf;Bd;Ad;Ac;fj:;Ab;fk:;Ae;Ad;Ac;fl:;Ab;fm:;Ae;Ad;Ac;fn:;Ab;fo:;Ae;Ad;Ac;fp:;Ab;fq:;Bf;Bd;Ad;Ac;fr:;Ab;fs:;Ae;Ad;Ac;ft:;Ab;fu:;Ae;Ad;Ac;fv:;Ab;fw:;Ae;Bd;Ad;Ac;fx:;Ab;fy:;Bf;Ad;Ac;fz:;Ab;Fa

TEXT ·Fn127(SB), $272-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Qd;Ao;Bdq;Rd;CBZW	R7, a1;SUB	$8, R7, R6;Ao;Aq8;AaJ;Ud;Hj;AqD;Au;Bb;AvQ;An2;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Du;Gv;ADD	$20, R4, R6;Ao;Fh;Aob;Adq;MOVD	ZR, (R5)(R6);Av;Aq;Bg;Po;a1:;AaN;Bdx;Vn;Ayj;AkN;Ax;ADD	$4, R1, R9;Be;Ya;Aav;Cp;a2:;SUB	$8, R8, R6;Ao;Aq8;AaJ;Ud;Hj;AqD;Au;Bb;SUB	R5, R8, R1;An2;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Cr;Fp;AwY;Ao;Fh;Rq;Adp;Rq;Id;Fd;Po;a3:;MOVW	R5, 84(RSP);ADD	R8, R8, R3;Av6;Bh2;Au;Bb;Afr;Bj4;AhH;Aq3;Azt;MOVW	R3, 148(RSP);ADD	R3, R3, R3;ADD	$16, R3, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, a4;Jm;Ji;Gl;Lm;Df;Fl;a4:;Qe;Ao;Lm;Aha;Tw;Td;Ua;a5:;Gm;AkO;Be;An4;Qs;AaK;ADD	$4, R8, R10;Az;AnM;Bhj;Rm;ADD	R11<<1, R6, R6;Ao;Bek;Nu;CBZW	R0, ad;BdK;Amn;Qa;MOVWU	R6, R11;Bak;ADD	$24, R8, R12;Bk;ADD	$1, R6, R13;Cb;ApO;CSET	NE, R11;MOVB	R11, (R4)(R12);MOVBU	(R4)(R13), R11;CBNZW	R11, a6;MOVD	$2, R1;Kc;a6:;MOVW	R11, 128(RSP);ADD	$20, R8, R12;Bk;MOVW	(R4)(R12), R13;AbS;MOVW	(R4)(R14), R1;Ay7;BLS	af;Bb7;CBZW	R1, ab;MOVW	R1, 120(RSP);SUB	$8, R1, R13;Cb;MOVD	(R4)(R13), R2;MOVW	R2, R13;AkV;Ah3;LSL	R13, R15, R13;MOVW	R13, R15;MOVD	R15, 192(RSP);MOVW	R11, R16;Axg;AwC;Az1;MOVD	R19, 184(RSP);BhD;Axh;MOVD	R20, 176(RSP);AoS;SUB	R13, R1, R22;MOVW	R22, 132(RSP);Zm;AlI;Azw;Ay8;CSEL	HI, R17, R13, R17;CMPW	R21, R13;CSEL	LO, R21, R13, R13;AyJ;BLS	a7;BaO;ADD	R21, R13, R13;BjE;Ag7;Axp;BjG;Akl;Ahv;Ahi;Ah8;SUB	R13, R21, R13;Cb;AqR;LSL	R13, R23, R13;Ahx;Ahk;Akv;Ef;LSL	R17, R23, R17;Ay8;Wa;Dd;a7:;Akl;Ahx;Ahk;AyH;BEQ	a8;Ag7;Ah8;Akv;Ef;AqR;LSL	R17, R23, R17;Ahv;Ahi;SUB	R13, R21, R13;Cb;LSL	R13, R23, R13;Ay8;Wa;a8:;MOVD	R2, 168(RSP);Fx;Fc;Ae;Aam;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, a9;Ro;Al2;Ox;Bdp;Ajx;MOVD	184(RSP), R8;Lt;Aqn;CBZW	R8, b2;AiT;Avg;Ha;AtU;Mm;a9:;Jm;Ji;Gl;Nu;Qa;Qs;Gm;Xh;Xg;At3;Al3;AbS;Cm;Ml;aa:;MOVW	R22, R13;ADD	R15, R13, R1;Hz;ab:;Fx;Fc;ADD	$16, R11, R1;Ae;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ac;Jm;Ji;Gl;Ajx;Cm;Ld;ac:;Qe;Ao;Ajx;BjC;Tw;Td;AkC;Ld;ad:;Jk;Bt;ae:;Al5;Gl;Adq;MOVW	R1, (R4)(R6);Qa;Gm;MOVD	R7, R11;af:;AiT;Amz;ADD	$16, R8, R5;As;AuK;ADD	$2, R6, R2;Ae;Ar2;Af;An;Bp;Hq;Ad9;ADD	$2, R4, R5;Nu;Bc;Qa;Qs;Xh;Xg;Amx;Bd;Ads;Nc;ag:;AvY;CMPW	R8, R0;BLS	ad;MOVW	(R4)(R10), R8;MOVW	(R4)(R9), R12;Ir;ah:;ADD	$2, R11, R11;Ev;MOVD	R13, R8;ai:;Ave;AuL;Nw;AvT;MOVW	R12, 96(RSP);Bc3;Ae;Al;Aj;Ak;Bc;Ux;Qa;Qs;Ad2;Xh;Xg;Oo;MOVW	96(RSP), R12;Bi;Nu;aj:;ADD	R11, R6, R5;ADD	$2, R5, R5;As;ADD	$1, R8, R13;MOVHU	(R4)(R5), R5;MOVW	(R4)(R7), R14;Aln;AcI;MOVH	R5, 78(RSP);ADD	R12, R12, R12;Aln;CSINC	HI, R12, R8, R12;CMPW	$8, R12;MOVD	$8, R15;CSEL	HI, R12, R15, R12;MOVW	R12, 92(RSP);ADD	R12, R12, R16;CBZW	R14, ap;Aym;MOVW	R14, 116(RSP);Bhz;SUB	$8, R14, R8;Ax;MOVD	(R4)(R8), R2;MOVW	R2, R8;AND	$31, R8, R8;Pd;LSL	R8, R13, R8;MOVW	R8, R17;MOVD	R17, 192(RSP);SBFIZ	$1, R12, $31, R19;ADD	R17, R19, R19;AwD;LSR	$5, R2, R21;MOVD	R21, 184(RSP);MOVW	R21, R22;ADD	R17, R22, R22;MOVD	R22, 176(RSP);AkH;SUB	R8, R14, R24;MOVW	R24, 136(RSP);Alp;Ur;BjY;Azp;CSEL	HI, R20, R8, R20;CMPW	R23, R8;CSEL	LO, R23, R8, R8;CMPW	$32768, R8;BLS	ak;MOVD	$65539, R23;ADD	R23, R8, R8;UBFX	$16, R8, $16, R8;Ty;ADD	R23, R20, R20;BlH;AvG;CLZW	R8, R8;Awu;Aq1;SUB	R8, R23, R8;Ax;Adb;LSL	R8, R26, R8;ApD;AoI;AvO;Dy;LSL	R20, R26, R20;Azp;Yx;Jr;ak:;AvG;ApD;AoI;CMPW	$32, R20;Aa6;Ty;Aq1;AvO;Dy;Adb;LSL	R20, R26, R20;CLZW	R8, R8;Awu;SUB	R8, R23, R8;Ax;LSL	R8, R26, R8;Azp;Mi;al:;MOVW	R24, R8;ADD	R17, R8, R8;Le;am:;MOVD	R2, 160(RSP);Vz;Fc;Ae;AdE;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, an;Jm;Ji;Gl;Bu;Ke;an:;Ro;Al2;Ox;Bdp;Aae;Ps;Lt;Abv;CBZW	R7, av;Asl;Bh7;Fd;Ant;Ii;ao:;Aer;Bcz;Ae;Amr;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Ke;ap:;MOVW	R13, 112(RSP);Vz;Fc;ADD	$16, R16, R1;Ae;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, aq;Jm;Ji;Gl;Mf;Df;Sc;aq:;Qe;Ao;Mf;Aha;Tw;Td;Ua;ar:;BfE;BfK;as:;Xh;An4;Bbi;MOVW	R6, (R4)(R10);Ar1;Xg;Oo;BbU;MOVD	R6, R14;Aak;Bd;BgT;Nu;MOVHU	78(RSP), R5;Qa;at:;MOVW	R13, (R4)(R10);ADD	R8<<1, R14, R8;Ax;MOVH	R5, (R4)(R8);ADD	$5, R11, R5;CMPW	R5, R0;BHI	ah;Ev;Ip;au:;Sn;Vl;Ahf;Mf;Eu;Xr;Kr;av:;Fx;Fc;Ae;MOVW	136(RSP), R1;Adk;AfV;Af;An;Bp;Fy;Aa;Cr;Ki;Nu;MOVD	160(RSP), R2;Bc;MOVHU	78(RSP), R5;Qa;Qs;Xh;Xg;Oo;BgT;Pd;MOVD	$8, R15;Ur;Adb;Af1;aw:;SUB	$8, R8, R14;Cv;AND	$31, R2, R16;UBFIZ	$1, R12, $31, R17;ORR	R17<<5, R16, R16;MOVD	R16, (R4)(R14);Ev;AmP;Ke;ax:;Nl;Ev;ay:;Nw;TBZ	$63, R1, az;Aen;Ae;Al;Aj;Ak;Bc;Qt;Al1;Any;Rn;Ant;Bi;az:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	ax;Ev;Mz;b0:;SUB	$8, R1, R13;Cb;AND	$31, R2, R15;Biy;Bly;MOVD	R15, (R4)(R13);b1:;Bb4;Ld;b2:;Fx;Fc;Ae;At6;Adk;Adi;Af;An;Bp;Fy;Bc;Br;By;Nu;MOVD	168(RSP), R2;Qa;Qs;Gm;Xh;Xg;At3;Al3;AbS;MOVD	192(RSP), R1;Hz;b3:;Vc;Ev;b4:;Nw;TBZ	$63, R1, b5;Bim;Ae;Al;Aj;Ak;Bc;Ads;Al1;Ajx;Bf6;Km;AtU;Bi;b5:;Ao3;As;Gr;AkR;Ca;AqG;Aow;Zn;BHI	b3;Ev;Wr

TEXT ·Fn138(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;ADD	$10, R3, R6;Ao;Sh;CBNZW	R6, an;ADD	$7, R3, R6;Ao;Sh;ADD	$8, R3, R7;Aw;AhY;CBNZW	R8, aa;TBNZ	$0, R6, aa;ADD	$6, R3, R6;Ao;Sh;Hx;BEQ	a9;Avy;Sh;Hx;We;ADD	$5, R3, R6;Ao;Sh;Apz;Dz;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn139(SB);Bq;Ba;Ge;CBNZW	R0, a8;Af4;At;Ag;Aq;Ey;Bg;a1:;Aou;Ao;Sh;Hx;Wf;Ot;AdZ;CMPW	$34, R6;BEQ	a7;a2:;ADD	$9, R3, R6;Ao;Sh;CBNZW	R6, a5;Ot;Bdl;Rd;CBNZW	R7, a3;Rc;Gc;a3:;Dz;Bh;Gd;Jx;Af;An;Gb;Bq;Bc;Af5;Xf;Ez;Gw;Ae;Ag;Aq;Bg;In;Sl;a4:;CBZW	R7, bz;AaY;Aw;Agk;Kt;a5:;AaV;Bs;MOVD	$9, R6;Bee;AoE;Bs;AgE;Au;Bb;It;Hw;AeY;Ea;Cx;Fr;Lb;BNE	bx;Xp;Ai;Bl;Ah;Ba;Ge;CBZW	R0, a6;Cz;Hy;a6:;Am;Rs;Af4;Aog;Aaq;Bm;AdI;JMP	bq;a7:;AaW;Bs;Ky;Au;Bb;Ex;Dn;BHS	bo;Ck;Ap;Cj;Cf;AcQ;Ai;Bl;Ar;Ah;Aa;Ay;Bn;Am;AoN;As;Hj;MOVH	R6, (R3)(R5);Aey;As;Do;Au;Bb;Ex;Dn;AeV;Ck;Ap;Hl;Ct;Afb;Bz;Bw;Cz;Dg;Bt;a8:;Ey;Iy;Hh;a9:;Ot;AdZ;LSL	$24, R6, R6;Eo;aa:;Avx;Aaw;LSL	$24, R9, R9;ORN	R8, R6, R6;TBNZ	$0, R6, ab;Te;Eo;ab:;MOVD	$553648128, R6;CMPW	R6, R9;Aa6;Te;ac:;AkJ;Bs;Ahn;Ax;On;Au;Ac8;Bb;Ex;CMP	R5, R9;BHS	bk;ADD	R9<<4, R4, R4;Cx;Cj;Lb;BNE	bj;Bdv;BdA;MOVW	R6, 72(RSP);MOVW	R3, 84(RSP);Ai;Bl;Ar;Ah;Aa;Ay;Bn;AjU;Mj;AeI;Yg;Ld;ad:;Yg;MOVD	$704643072, R6;Pb;Abg;Am;Qd;Ao;Ej;Au;Bb;It;Di;AeU;Ck;Ap;Hl;Ct;Rv;Bz;Bw;Aa;Dq;Am;Aeq;Agu;Bn;CMPW	$42, R3;Zb;Yg;Iy;ae:;Sl;Fz;Hx;Aa5;Et;Bu;Bv;Hy;af:;SBFX	$24, R5, $8, R5;Abs;Wb;AcX;BEQ	ag;Am;Ah4;Ih;ag:;Am;Aof;Nq;Abs;AcD;Ci;Ih;ah:;Bb;Bu;Dg;Bt;ai:;Am;Ar;aj:;Ahh;As;Do;Au;Bb;It;Di;BHS	bg;Ck;Ap;Oi;Ct;Afa;AiW;MOVW	R2, 68(RSP);Bz;Bw;Ba;Cn;Cy;Apv;Am;Aey;Qd;Ahg;Ag2;AmO;As;AiV;Ao;Ab3;Aw;Ai0;Cz;Tn;Js;ak:;CMPW	$47, R3;Ae5;Et;Bu;Bv;Hy;al:;Fv;Bj;MOVD	$6, R3;MOVH	R3, (R2)(R1);Ds;Hh;am:;AaV;Bs;MOVD	$7, R6;Bee;AaW;Bs;Ky;Au;Bb;Ex;Dn;Abb;Ck;Ap;Cj;Cf;Abh;Ai;Bl;Ar;Ah;Bc;Xf;Hh;an:;Et;Bu;Bv;ao:;Ei;Dg;Bt;ap:;Fc;Cz;Dg;Bt;aq:;Ae;Ad;Ac;ar:;Ab;as:;Am;Eg;Fg;Uz;Aab;Aux;at:;AgX;Au;TBZ	$63, R4, au;Avl;Agf;At;Av;Al;Aj;Ak;Am;Ba;AfR;Eg;Fg;Uz;Aab;Aux;Cs;Tp;au:;MOVBU	(R3)(R8), R10;Bhh;Mx;Wh;AyO;Abk;SUB	$1, R0, R0;AfJ;Ml;av:;AyM;AeL;AfJ;Ml;aw:;Nr;Au;Gf;Alz;Lr;BHS	be;Ck;Ap;Hl;Ct;Ae9;Ai;At;Ah;Aa;Dq;Dx;AaD;Qh;ax:;Afl;BNE	b0;Ej;Au;Gf;Alz;Lr;AeS;Ck;Ap;Hl;Ct;Ae8;Ai;At;Ah;Aa;Dq;Dx;AaD;CMPW	$47, R4;AcO;Am;Eg;Fg;Uz;Aab;Xq;Ey;Iy;Tp;Ha;Ba;Ml;ay:;CMPW	$42, R4;BEQ	az;Am;Eg;Fg;Uz;Aab;Xq;Ey;Iy;Tp;AfJ;Ba;Ml;az:;Am;Eg;Fg;Uz;Aab;Xq;Ey;Iy;Tp;AbI;Ba;Ml;b0:;AyM;CSET	EQ, R9;ADD	R0, R9, R0;AfJ;b1:;MOVD	128(RSP), R11;BeK;Au;Gf;Bkp;Ahz;BHS	ba;Ck;Ap;Fj;Ct;Wi;Avl;AgX;Ai;At;Ar;Ah;Aa;Ay;Bn;Aco;Abs;Aa7;Rk;Is;b2:;Rk;CBZW	R1, b3;Eg;Do;Au;Bb;It;Di;BHS	b8;Ck;Ap;Hl;Ct;AcP;Bz;Am;Bw;Aa;Ay;Bn;Rk;b3:;Qn;Do;Au;Bb;It;Di;AeR;Ck;Ap;Oi;Ct;Ui;Bz;Am;Bw;Ba;Cn;Cy;Apv;Tp;Ax8;b4:;Am;Fv;Bj;Aq4;Bea;Iy;Hh;b5:;Ae;Av;Ad;Ac;b6:;Ab;b7:;Ae;Av;Ad;Ac;b8:;Ab;b9:;Ae;Av;Ad;Ac;ba:;Ab;bb:;Ae;Av;Ad;Ac;bc:;Ab;bd:;Ae;Av;Ad;Ac;be:;Ab;bf:;Ae;Av;Ad;Ac;bg:;Ab;bh:;Ae;Av;Ad;Ac;bi:;Ab;bj:;Bf;Ad;Ac;bk:;Ab;bl:;Ae;Av;Ad;Ac;bm:;Ab;bn:;Ae;Ad;Ac;bo:;Ab;bp:;Af4;Am;Jj;Lh;bq:;Ch;TBZ	$63, R3, br;Amy;At;De;Al;Aj;Ak;Am;Ba;Jj;Aad;Lh;Ds;br:;Anf;Ch;AgF;Ei;Bko;Ak3;AcM;Apd;Fm;Xt;Jf;Afc;MOVW	R5, 88(RSP);Ai;At;Ar;Ah;Aa;Dx;AnP;AcW;BEQ	bs;Cr;Qn;Om;Ch;Bh;Aqr;Jg;BHS	bu;Er;Ap;Fr;Cf;BNE	bt;Bz;Am;Bw;Ba;Ge;CBZW	R0, bp;Cz;Hy;bs:;Et;Cz;Hy;bt:;Ae;Ad;Ac;bu:;Ab;bv:;De;Ad;Ac;bw:;Ab;bx:;Bf;Ad;Ac;by:;Ab;bz:;ADD	$2, R3, R7;Aw;Ql;Kp;BNE	c0;Rd;SUB	$98, R7, R7;CMPW	$16, R7;BHI	c0;MOVW	R7, R7;Ib;Az0;MOVD	$65539, R8;TSTW	R8, R7;BNE	c6;c0:;ADD	$3, R3, R7;Aw;Ql;Kp;BEQ	c5;AwI;Aw;Ql;Kp;BNE	c1;Rd;Alc;BEQ	c4;c1:;ADD	$5, R3, R3;Bs;Ac8;Zj;BEQ	c2;Et;Bu;Bv;Hy;c2:;MOVW	(R5)(R6), R3;SUB	$48, R3, R3;CMPW	$9, R3;BLS	c3;Et;Bu;Bv;Hy;c3:;Dz;Bh;Bl;Af;Dh;CALL ·Fn142(SB);Bq;Ba;Ge;Hy;c4:;AaW;Bs;AgE;Au;Bb;It;Hw;BHS	ce;Ea;Cx;Fs;Ek;BNE	cd;Xp;Ai;Bl;Ar;Ah;Aa;Ay;Gv;Bm;AfB;Bx;CBZW	R5, c7;Asj;Cm;JMP	c9;c5:;Dz;Bh;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn141(SB);Bq;Dg;Bt;c6:;Dz;Bh;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn140(SB);Bq;Dg;Bt;c7:;Am;Fv;Bj;Kw;Xw;Ds;En;Hh;c8:;Jy;Av;Cc;c9:;MOVW	R1, 64(RSP);Jc;TBZ	$63, R5, ca;Agf;Bd;Al;Aj;Ak;MOVW	64(RSP), R1;AfR;Xc;Fn;Aa;ca:;Sl;Ej;Ce;Cu;Zt;Ed;BHS	cc;Hf;Ap;Fs;Dn;BNE	cb;Ai;Am;Ar;Ah;Aa;Ay;AgR;Ahd;AfQ;Wv;Fh;Alq;BHI	c8;Jy;JMP	c7;cb:;Ae;Bd;Ad;Ac;cc:;Ab;cd:;Bf;Bd;Ad;Ac;ce:;Ab;cf:;Ag;Aq;Jw;Pg;Eq;Bg;cg:;Au;TBZ	$63, R4, ch;Amy;Av;Al;Aj;Ak;Ag;Aq;Bg;Aad;Sl;Pg;Cs;Aa;ch:;Vm;Au;Bb;Aqs;Afi;BHS	cl;Ea;Cx;Fs;Ek;BNE	ck;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Qn;Ka;CBNZW	R2, ci;Df;Ws;ci:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Qn;cj:;CBNZW	R6, cf;Ag;Aq;Jw;Eq;Bg;AbA;ck:;Bf;Bd;Ad;Ac;cl:;Ab;Fa

TEXT ·Fn142(SB), $112-20
Dl;Dj;Dm;Dx;Yp;De;Al;Aj;Ak;Ag;Ds;Aa;a0:;Cr;AoN;As;MOVD	$5, R6;Bed;AkM;As;Om;Ch;Bh;Aqr;Jg;AeU;Er;Ap;Fj;Ct;Rv;Asu;Ai;Ar;Ah;Aa;Ay;Ag;Bit;MOVD	R4, 80(RSP);Dc;Bx;AcZ;BEQ	a2;SUB	$48, R5, R7;Wq;BHI	a5;Ew;a1:;Ag;a2:;Jc;TBZ	$63, R5, a3;Va;Bd;Al;Aj;Ak;Ag;Iw;Sw;Fn;Aa;a3:;AbW;Ej;Ce;Cu;Zt;Ed;BHS	bg;Hf;Ap;Fs;Dn;Afa;Ai;Ar;Ah;Aa;Ay;Sw;Dc;Bx;AcZ;Oz;Ag;Ew;a4:;SUB	$48, R5, R7;Ak5;Abd;Ag;a5:;MOVW	R5, 68(RSP);ApZ;AcN;Sy;Nr;Co;Cl;Aqu;Hg;BHS	be;Ec;Ap;Jz;Di;Ae9;Ai;Ar;Ah;Aa;Ay;Sw;Dc;AfG;Pb;BLS	a6;AfH;Pb;CSET	LO, R6;If;a6:;Avz;AvW;MOVD	·_consts(SB), R9;ADD	R7>>8, R9, R7;Aw;Bai;ORR	R7<<5, R8, R7;ADD	R9, R7, R7;Aw;Bai;Aw;AND	$7, R5, R8;LSR	R8, R7, R7;AND	$1, R7, R6;a7:;Fh;CBNZW	R6, a9;ApZ;BEQ	a8;AcZ;BEQ	b8;Aeu;Ry;BLS	b8;Ag;Acn;Jy;Jp;a8:;Cm;Ih;a9:;Cm;Ih;aa:;Ahg;Aw;Nr;Co;Cl;Aqu;Hg;AeR;Ec;Ap;Nn;Di;Ui;MOVD	R7, 72(RSP);Bz;Bw;Aa;Dq;BbO;Vh;ORR	$32, R4, R5;Bx;CMPW	$101, R5;Pa;AiE;Acb;Co;Cl;Ff;Rw;BHS	b4;Yt;Es;Cj;Lc;Mw;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Bx;SUB	$43, R5, R7;CBZW	R7, ab;Abq;Ae2;ab:;Sx;Do;Co;Cl;Ff;Ed;AcL;Ec;Ap;Cj;Cf;Abm;Ai;Ag;Ar;Ah;Aa;Ay;Bx;Sw;Dc;ac:;AcZ;AeI;Aeu;Ry;BHI	ae;ad:;Sx;Do;Co;Cl;Ff;Ed;AeQ;Ec;Ap;Cj;Cf;Zf;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Bx;AcZ;BEQ	av;Aeu;Ry;BLS	av;Kr;ae:;Cl;Cz;Nv;Bt;af:;Acn;ApZ;BEQ	ag;Bu;Nv;Bt;ag:;SUB	$102, R4, R5;CBZW	R5, ai;SUB	$103, R4, R7;Kp;BHI	ah;Eh;In;Ih;ah:;Abr;Wb;CMPW	$117, R4;Wb;Eh;In;Ih;ai:;AiE;Acb;Co;Cl;Ff;Rw;Abb;Yt;Es;Cj;Lc;Abh;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Aeu;Bx;Ry;BLS	ak;Eh;In;aj:;Fo;Fi;Nv;Bt;ak:;Mg;Bjx;Va;Al;Aj;Ak;Iw;Sw;Bi;Aa;al:;Sx;Do;Ou;Cl;Ff;Ed;Wd;Ec;Ap;Cj;Cf;Uh;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Aeu;Bx;Wm;BLO	ak;BbN;Np;AaQ;Bb;Ex;Dn;Yz;Ck;Ap;Gz;Cf;Mi;Bz;Ag;Bw;Aa;Fh;Eh;Ih;am:;Ae;Ad;Ac;an:;Ab;ao:;Ae;Ad;Ac;ap:;Ab;aq:;Ee;Ad;Ac;ar:;Ab;as:;MOVD	72(RSP), R5;Do;Co;Cl;Ff;Ed;AcJ;Ec;Ap;Gz;Cf;Zd;Bz;Ag;Bw;Aa;Dq;Bx;BbO;Vh;Kc;at:;Ae;Ad;Ac;au:;Ab;av:;Mg;TBZ	$63, R1, aw;Va;Al;Aj;Ak;Iw;Sw;Bi;Aa;aw:;Sx;Do;Ou;Cl;Ff;Ed;AeP;Ec;Ap;Cj;Cf;Wh;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Bx;AcZ;BEQ	av;Aeu;Wm;BLO	av;Kr;ax:;Ae;Ad;Ac;ay:;Ab;az:;Ae;Ad;Ac;b0:;Ab;b1:;Ae;Ad;Ac;b2:;Ab;b3:;Ee;Ad;Ac;b4:;Ab;b5:;Ae;Bo;Ad;Ac;b6:;Ab;b7:;In;b8:;Akp;TBZ	$63, R1, b9;Va;Al;Aj;Ak;Iw;Sw;Bi;Aa;b9:;Sx;Do;Ou;Cl;Ff;Ed;AeS;Ec;Ap;Cj;Cf;Ae8;Ai;Ag;Ar;Ah;Aa;Ay;Sw;Dc;Bx;AcZ;Ae7;In;Lw;ba:;Aeu;Wm;BLO	b7;Ag;Acn;Jp;bb:;Ae;Ad;Ac;bc:;Ab;bd:;Ae;Bo;Ad;Ac;be:;Ab;bf:;Ae;Bd;Ad;Ac;bg:;Ab;bh:;Ae;Av;Ad;Ac;bi:;Ab;Fa

TEXT ·Fn167(SB), $128-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aek;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Avy;Sh;Hx;We;Aog;Rd;CBZW	R7, a9;a1:;Aou;Ao;Sh;Hx;Wf;Aog;Rd;CBNZW	R7, a6;a2:;ADD	$2, R3, R3;Bs;Ac8;Zj;Ae1;Aez;Bs;AgE;Au;Bb;It;Hw;AeX;Ea;Cx;Qy;Ek;AcR;AiR;Ai;Bl;Ah;Aa;Dq;Am;Aeq;Va;Bn;Vi;CBNZW	R5, a3;Id;Gc;a3:;Dz;Bh;Gd;Mc;Af;An;Gb;Bq;Bc;MOVD	32(R3), R2;Xf;Ez;Sa;Ae;Am;Iw;a4:;CBZW	R5, b0;AkM;As;Asu;JMP	bl;a5:;Cm;Kc;a6:;Ab3;Aki;Va;Aji;CBNZW	R7, a7;Cm;Dd;a7:;Dz;Bh;Gd;Jx;Af;An;Gb;Bq;Bc;Af5;Xf;Ez;Gw;Ae;Aq;Iw;Bo;Fg;a8:;CBZW	R1, ao;AaY;Aw;AsD;Ke;a9:;Ab3;Aki;Va;Aji;CBNZW	R7, aa;Cm;Sb;aa:;Dz;Bh;Gd;Jx;Af;An;Gb;Bq;Bc;Af5;Xf;Ez;Gw;Ae;Aq;Iw;Bo;Fg;ab:;CBZW	R1, ac;AaY;Aw;AsD;Ir;ac:;Dz;Bh;Bl;Af;Dh;Apl;Bq;CBZW	R0, ae;Dr;Jv;Nf;Aie;Vn;CBZW	R8, ad;Bg2;SUB	$8, R8, R7;Aw;BaT;AaJ;Ud;Kv;AzY;Co;AmF;SUB	R5, R8, R1;Pw;Ac6;Py;Ao9;Bf;Af;An;Bp;Fy;Dr;Jv;Nf;BgF;Aie;ad:;Am;Fv;Bj;MOVH	ZR, (R5)(R1);MOVW	R0, (R5)(R7);Iq;ae:;Bu;Dg;Bt;af:;Bf;Eh;En;ag:;Bb;Fi;Dg;Bt;ah:;Aq;Fg;Sy;Eq;Iw;ai:;Yn;AvT;AiV;Al;Aj;Ak;Aq;Iw;Eg;Fg;Sy;Bi;Aa;aj:;MOVW	(R5)(R7), R4;Tx;Cu;Aly;Abo;Yz;Hv;Cx;Cj;Lb;Mi;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, ak;Df;Jq;ak:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;al:;CBNZW	R6, ah;Aq;Eo;am:;Bf;Ad;Ac;an:;Ab;ao:;Dz;Bh;Bl;Af;Dh;Apl;Bq;Ba;Ge;Ax7;At;Cm;Ey;Kc;ap:;MOVW	R0, 76(RSP);Iu;Dv;Om;MOVW	R4, 72(RSP);BiW;Lj;Bi;AlJ;At;Gg;Af;An;Bp;Apk;Em;Dr;Jv;Nf;CBZW	R0, aq;Bu;Kr;aq:;Aup;CBZW	R0, ar;SUB	$8, R0, R7;Aw;BaT;AaJ;Ud;Kv;AzY;Co;AmF;SUB	R5, R0, R1;Pw;Ac6;Py;Ao9;Bf;Af;An;Bp;Fy;Aa;Du;Bx;Cs;ar:;Aep;AeD;Aw;Ib;MOVH	R8, (R5)(R7);Aie;MOVW	ZR, (R5)(R7);Cz;as:;MOVW	R0, 64(RSP);Me;Aop;Ax;BaU;AaJ;Ud;Ib;AzZ;Co;AmF;AvQ;Pw;Ac6;Py;Ao9;Bf;Af;An;Bp;Fy;Dr;Ph;Vb;MOVW	64(RSP), R0;Dg;Bt;at:;Aq;Fg;Sy;Eq;Iw;au:;Yn;TBZ	$63, R1, av;AiV;Al;Aj;Ak;Aq;Iw;Eg;Fg;Sy;Bi;Aa;av:;MOVW	(R5)(R7), R4;Tx;Cu;Aly;Abo;BHS	az;Hv;Cx;Cj;Lb;AcO;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, aw;Df;Lu;aw:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;ax:;CBNZW	R6, at;Aq;Hy;ay:;Bf;Ad;Ac;az:;Ab;b0:;AvH;Hk;Af;Dh;Apl;Bq;Ba;Ge;CBNZW	R0, b1;At;Cm;Ey;Kc;b1:;AnV;Iu;Fp;As;BeY;CBZW	R1, b3;BiV;Gf;AlJ;Cs;At;Gg;Af;An;Bp;Apk;Em;Dr;Ph;CBNZW	R0, b2;Bf;Cm;Cc;Kc;b2:;Bbx;Aed;Gg;Gk;En;b3:;Am;Ahh;As;Om;Ch;Ei;AzL;Jg;BHS	bj;Er;Ap;Oi;Ct;BNE	bi;AmC;Ai;At;Ah;Ba;Ge;Apv;Am;Rs;Bm;MOVD	R4, 88(RSP);Lf;b4:;Iu;b5:;AjU;SUB	$8, R5, R6;Ao;MOVD	(R4)(R6), R4;MOVW	R4, R6;AND	$31, R6, R6;Kv;LSL	R6, R7, R6;SUB	$1, R3, R7;AmL;SUB	R6, R5, R1;MOVW	R6, R5;LSR	$5, R4, R6;Py;AxA;At;Mc;Bv;Af;An;Bp;Fy;Dr;Ph;Vb;Bu;Dg;Bt;b6:;Am;AiE;b7:;Ch;TBZ	$63, R3, b8;At;De;Al;Aj;Ak;Am;Ba;Ds;b8:;Ch;Ei;At;Af;Dh;Apl;Bq;Ba;Ge;CBNZW	R0, b9;Iu;Sx;Om;Ch;Ei;AzL;Jg;BHS	bh;Er;Fm;Cj;Gq;BNE	bg;Ai;At;Am;Ar;Ah;Aa;Ay;Bn;Zo;b9:;AgX;BiV;Gf;Bi;AlJ;At;MOVW	84(RSP), R2;Af;An;Bp;Apk;Em;Dr;Jv;Nf;CBZW	R0, bb;AaG;Aop;Ax;BaU;AaJ;Ud;Ib;AzZ;Co;AmF;AvQ;Pw;Ac6;Py;ADD	R6, R5, R2;Bf;Af;An;Bp;Fy;Aa;Ay;Bn;ba:;Fw;Do;Au;Bb;It;Di;AeT;Ck;Ap;Fr;Cf;Zg;Bz;Am;Bw;Ba;Ge;CBZW	R0, b6;Iu;Lv;bb:;Hn;Aop;Ax;BaU;AaJ;Ud;Ib;AzZ;Co;AmF;AvQ;Pw;Ac6;Py;ADD	R6, R5, R2;Bf;Af;An;Bp;Fy;Aa;Cr;Db;Acp;AvN;Aw;MOVD	(R4)(R7), R3;Aej;AcA;Kv;LSL	R4, R7, R4;Ce;Cu;SUB	R4, R6, R1;Act;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Cr;Db;Fg;Pr;Ce;Cu;Ku;Jg;BHS	bd;ADD	R4<<4, R5, R3;Ap;Gz;Cf;BNE	bc;Bz;Am;Bw;Dr;MOVD	32(R4), R2;Ts;ADD	$4, R3, R3;Bs;Nf;AqT;MOVH	R5, (R2)(R3);Iq;bc:;Ae;Ad;Ac;bd:;Ab;be:;Ae;Ad;Ac;bf:;Ab;bg:;Ad;Ac;bh:;Ab;bi:;Ae;Av;Ad;Ac;bj:;Ab;bk:;Am;Sx;Cq;Iw;bl:;Au;TBZ	$63, R4, bm;Ar9;Av;Al;Aj;Ak;Am;Xb;Iw;Sx;Cs;Aa;bm:;As5;Au;Bb;Kh;Oa;AeW;Aa2;Cx;Jz;Jg;Abn;Ai;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, bn;Df;Abz;bn:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;bo:;CBNZW	R6, bk;Am;Hz;bp:;Bf;Bo;Ad;Ac;bq:;Ab;br:;Bf;Bd;Ad;Ac;bs:;Ab;Fa

TEXT ·Fn197(SB), $160-20
Dl;Dj;Dm;Dw;Ep;Db;Aev;Aei;Aek;Bd;Al;Aj;Ak;Ag;Aq;Bg;Fn;Aa;a0:;AaB;Aks;SUB	$9, R2, R8;MOVW	R8, R8;Bbw;Tr;CMP	$17, R8;BHI	an;MOVD $·Fn197_jt108(SB), R2;MOVWU R8, R27;Bd6;AhO;WORD $0xD29332FB;WORD $0xF2AF85DB;WORD $0xF2C9079B;JMP a1;WORD $0xD29851FB;WORD $0xF2AF875B;WORD $0xF2C7879B;JMP a2;WORD $0xD281995B;WORD $0xF2AF87BB;WORD $0xF2C9079B;JMP a3;WORD $0xD296633B;WORD $0xF2AD981B;WORD $0xF2D7679B;JMP a4;WORD $0xD2871E3B;WORD $0xF2AD999B;WORD $0xF2C9E79B;JMP a5;WORD $0xD2973A9B;WORD $0xF2AE3F3B;WORD $0xF2CF479B;JMP a6;WORD $0xD283EDFB;WORD $0xF2AE411B;WORD $0xF2CE479B;JMP a7;WORD $0xD29F54FB;WORD $0xF2AE3CBB;WORD $0xF2DEC79B;JMP a8;WORD $0xD288051B;WORD $0xF2B14FFB;WORD $0xF2D7A79B;JMP a9;WORD $0xD280C43B;WORD $0xF2B1527B;WORD $0xF2C8A79B;JMP aa;WORD $0xD29A783B;WORD $0xF2B14E1B;WORD $0xF2D8279B;JMP ab;WORD $0xD29C829B;WORD $0xF2B1F97B;WORD $0xF2DD879B;JMP ac;WORD $0xD290E09B;WORD $0xF2B1F81B;WORD $0xF2CE079B;JMP ad;WORD $0xD2958B7B;WORD $0xF2B02E1B;WORD $0xF2CE679B;JMP ae;WORD $0xD28D3E5B;WORD $0xF2B02CFB;WORD $0xF2DCE79B;JMP af;WORD $0xD28B1C7B;WORD $0xF2B030FB;WORD $0xF2CC679B;JMP ag;WORD $0xD29F935B;WORD $0xF2B0A6FB;WORD $0xF2C3C79B;JMP ah;WORD $0xD297325B;WORD $0xF2BE99BB;WORD $0xF2DD18DB;JMP am;a1:;Hd;Ns;Ub;Os;Hd;AtG;Bj;MOVW	R2, (R9)(R1);Fb;a2:;Hd;Ns;Ub;Os;Hd;AtG;Bj;Nk;Fb;a3:;Hd;Ns;Ub;Os;Hd;Avt;Bj;Nk;Fb;a4:;Hd;Ns;AoZ;Apf;Aho;Os;Apj;Aid;Bj;Nk;Fb;a5:;Hd;Ns;Ub;Os;Hd;AtG;Bj;Nk;Fb;a6:;Hd;Ns;Ub;Os;Hd;Avt;Bj;Nk;Fb;a7:;Hd;Ns;Ub;Os;Hd;MOVH	(R9)(R2), R2;Bj;Nk;Fb;a8:;Hd;Ns;Ub;Os;Hd;MOVHU	(R9)(R2), R2;Bj;Nk;Fb;a9:;Hd;Ns;Ub;Os;Hd;MOVB	(R9)(R2), R2;Bj;Nk;Fb;aa:;Hd;Ns;Ub;Os;Hd;MOVBU	(R9)(R2), R2;Bj;Nk;Fb;ab:;Hd;Ns;AoZ;Apf;Aho;Os;Apj;Aid;Bj;Nk;Fb;ac:;Hd;Ns;Ub;Os;Hd;Avt;Bj;Nk;Fb;ad:;Hd;Ns;AoZ;Apf;Aho;Os;Apj;Aid;Bj;Nk;Fb;ae:;Hd;Ns;AoZ;Apf;Aho;Os;Apj;Aid;Bj;Nk;Fb;af:;Hd;Ns;Ub;Os;Hd;AtG;Bj;Nk;Fb;ag:;Hd;Ns;Ub;Os;Hd;Avt;Bj;Nk;Fb;ah:;Aoi;MOVW	(R9)(R8), R10;ADD	$7, R10, R10;AND	$-8, R10, R11;AwS;MOVW	R11, (R9)(R8);AND	$4294967288, R10, R8;FMOVD	(R9)(R8), F0;AgQ;SUB	$16, R8, R10;AuJ;FMOVD	F0, R11;AND	$9223372036854775807, R11, R2;MOVD	$4503599627370496, R12;SUB	R12, R2, R12;MOVD	$9214364837600034815, R13;CMP	R13, R12;BLS	ak;MOVD	$9218868437227405312, R12;CMP	R12, R2;Aba;CBNZ	R2, ai;Ar;Iz;Jq;ai:;MOVW	R6, 116(RSP);MOVW	R7, 108(RSP);Avf;MOVD	R11, 144(RSP);Ce;SUB	$8, R8, R6;Ao;Bdl;MOVWU	R10, R6;Aaq;CLZ	R2, R6;ADD	$49, R6, R4;ADD	$117, R6, R6;AND	$127, R6, R6;MOVD	$15361, R7;SUB	R6, R7, R6;Ao;Agh;Cu;Qv;Iz;Af;Dh;Aok;Aoe;AkW;Ai4;MOVD	32(R5), R9;Sl;Ba0;EOR	$281474976710656, R6, R6;MOVD	168(R5), R7;AlW;MOVD	(R9)(R8), R8;AlV;ORR	R10<<48, R6, R6;Ee;Ag;Adf;Tc;AdL;AdK;MOVW	116(RSP), R6;Ad5;Anq;Jq;aj:;BlN;ORR	$9223090561878065152, R4, R4;LSL	$60, R2, R3;Gg;Jq;ak:;BlN;MOVD	$4323455642275676160, R10;ADD	R10, R4, R4;LSL	$60, R2, R3;Gg;al:;SUB	$8, R6, R4;Bm;AND	$-9223372036854775808, R11, R10;ORR	R2, R10, R2;AkL;Az;Aw;MOVD	R3, (R9)(R7);Bcy;Vt;MOVD	(R9)(R4), R2;MOVD	R2, (R9)(R10);MOVD	(R9)(R7), R2;Bj;Nk;Fb;am:;Hd;Ns;ADD	$15, R3, R3;AND	$-16, R3, R4;ADD	$16, R4, R7;MOVW	R7, (R9)(R2);AND	$4294967280, R3, R2;Aid;Aeq;MOVD	R2, (R9)(R3);ADD	$8, R4, R2;Cd;Aid;AkK;Bj;Nk;an:;Px;Cu;Bt

TEXT ·Fn210(SB), $144-28
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bx;Akx;Bo;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Eu;Aa;a0:;Og;AgQ;SUB	$144, R8, R9;Akb;SUB	$8, R8, R10;Az;MOVW	ZR, (R7)(R10);SUB	$16, R8, R11;Ca;MOVD	ZR, (R7)(R11);ORR	R4, R2, R12;CBZW	R12, a1;MOVW	R8, 108(RSP);Bil;MOVD	R10, 120(RSP);MOVD	R11, 112(RSP);AhB;Afu;ApP;CSET	NE, R13;Lk;No;Ai3;Tf;Cp;a1:;Vt;Cl;Bt;a2:;Ar4;MOVD	R13, R14;MOVD	R19, R13;Ar8;Bcc;BcC;a3:;Bhw;MOVW	R16, 92(RSP);Bhx;MOVW	R17, 88(RSP);Co;TBZ	$63, R6, a4;Agk;MOVW	R13, 76(RSP);AuR;Bo;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Pg;Ad6;Ad3;AlV;AlU;AnN;MOVW	76(RSP), R13;AnS;Vo;Auu;Aur;Eu;Aa;a4:;LSL	$3, R17, R19;Ao6;ADD	R19, R1, R19;TBNZ	$0, R15, a6;TBZ	$0, R12, a5;MOVWU	R19, R12;BaY;SUB	$28, R8, R20;Dy;MOVD	R12, (R7)(R20);ADD	$16, R19, R12;Bk;Ajm;Bjc;Cg;MOVW	R12, (R7)(R19);If;a5:;SUB	$24, R8, R19;Cg;MOVD	$-1, R20;MOVW	R20, (R7)(R19);Bjc;Cg;Ac9;MOVD	R21, (R7)(R19);MOVD	$-1, R12;If;a6:;ADD	$8, R19, R20;Dy;MOVD	(R7)(R20), R20;SUB	$28, R8, R21;Dp;MOVD	R20, (R7)(R21);ADD	$20, R19, R19;Cg;MOVW	(R7)(R19), R12;Bjc;Cg;MOVW	R12, (R7)(R19);a7:;LSL	$3, R16, R19;Ao6;ADD	R19, R3, R19;TBNZ	$0, R14, a9;TBZ	$0, R13, a8;MOVWU	R19, R13;MOVD	(R7)(R13), R13;SUB	$44, R8, R20;Dy;MOVD	R13, (R7)(R20);ADD	$16, R19, R13;Cb;Bfu;AvL;Cg;MOVW	R13, (R7)(R19);Jp;a8:;SUB	$40, R8, R19;Cg;MOVD	$-1, R20;MOVW	R20, (R7)(R19);AvL;Cg;Ac9;MOVD	R21, (R7)(R19);MOVD	$-1, R13;Jp;a9:;ADD	$8, R19, R20;Dy;MOVD	(R7)(R20), R20;SUB	$44, R8, R21;Dp;MOVD	R20, (R7)(R21);ADD	$20, R19, R19;Cg;MOVW	(R7)(R19), R13;AvL;Cg;MOVW	R13, (R7)(R19);aa:;AND	$1, R15, R19;MOVW	R19, 72(RSP);AND	$1, R14, R20;AhK;BHI	ae;MOVW	R20, 84(RSP);EOR	R15, R14, R12;AeZ;TBZ	$0, R12, ab;Bft;SUB	$56, R8, R9;Be;Au2;BaX;SUB	$64, R8, R9;Be;Asi;SUB	$48, R8, R4;Bm;AlR;SUB	$80, R8, R9;Be;Asi;SUB	$40, R8, R4;Bm;AgI;SUB	$72, R8, R9;Be;Au2;AaQ;Bb;SUB	$64, R8, R2;SUB	$80, R8, R3;Bd;Af;An;Bp;AxY;Aa;Og;Bx;Ag;Aq;Bg;Dk;Qb;Ad6;Ad3;AlV;AlU;AnS;Vo;Auu;Aur;BgL;MOVW	84(RSP), R20;ab:;SUB	$40, R8, R12;Bk;Ajm;MOVW	R12, (R7)(R10);Bjh;Bk;BaY;MOVD	R12, (R7)(R11);EOR	$1, R15, R12;ADD	R20, R16, R16;EOR	$1, R14, R14;Kc;ac:;TBZ	$0, R12, ad;Bft;SUB	$88, R8, R9;Be;Au2;BaX;Bjq;Be;Asi;SUB	$48, R8, R4;Bm;AlR;SUB	$112, R8, R9;Be;Asi;SUB	$40, R8, R4;Bm;AgI;SUB	$104, R8, R9;Be;Au2;AaQ;Bb;SUB	$96, R8, R2;SUB	$112, R8, R3;Bd;Af;An;Bp;AxY;Aa;Og;Bx;Ag;Aq;Bg;Dk;Qb;Ad6;Ad3;AlV;AlU;AnS;Vo;Auu;Aur;MOVW	84(RSP), R20;ad:;SUB	$40, R8, R12;Bk;Ajm;MOVW	R12, (R7)(R10);Bjh;Bk;BaY;MOVD	R12, (R7)(R11);ADD	R20, R16, R12;EOR	$1, R14, R13;Kd;ae:;Alp;Aa5;Bft;SUB	$120, R8, R10;Az;BhT;BaX;SUB	$128, R8, R10;Az;BcV;SUB	$32, R8, R4;Bm;AlR;Ag5;BcV;SUB	$24, R8, R4;Bm;AgI;SUB	$136, R8, R10;Az;BhT;AaQ;Bb;SUB	$128, R8, R2;Bd;AmT;Af;An;Bp;AxY;Aa;Og;Bx;Ag;Aq;Bg;Dk;Qb;Ad6;Ad3;AlV;AlU;AnS;Vo;Auu;Aur;BgL;af:;SUB	$24, R8, R13;Cb;Bfu;MOVW	R13, (R7)(R10);SUB	$32, R8, R13;Cb;MOVD	(R7)(R13), R13;MOVD	R13, (R7)(R11);EOR	$1, R15, R12;ag:;ADD	R19, R17, R17;Bcl;MOVD	R12, R15;MOVD	R16, R12;ah:;Ap7;CSET	HI, R14;Aqa;CSET	HI, R16;BLS	ai;Ar4;MOVD	R13, R14;MOVD	R19, R13;Ar8;Bcc;BcC;Cp;ai:;Ap7;BHI	a2;Qg

TEXT ·Fn228(SB), $144-16
Dl;Dj;Dm;Dw;Db;Aev;Bd;Al;Aj;Ak;Ag;Aq;Fn;Aa;a0:;Ic;AjO;Bja;Vt;ADD	$116, R1, R8;Ax;AgH;CBZW	R9, a5;Ag1;Atw;CMPW	$10, R10;BEQ	a3;ADD	$32, R1, R11;Ca;Ace;MOVD	$65279, R12;CMPW	R12, R10;We;CBZW	R11, a2;a1:;ADD	$128, R1, R10;Az;Ah0;Wl;Wf;Awe;Az;Bfi;AaR;Bhn;a2:;ADD	$40, R1, R10;Az;Bfi;ADD	R9, R12, R12;Bhn;Gc;a3:;ADD	$128, R1, R10;Az;Wx;MOVB	R12, (R6)(R10);ADD	$40, R1, R10;Az;Avo;Awe;Az;Avo;ADD	$36, R1, R10;Az;Bfi;AaR;Bhn;Awt;Az;MOVW	(R6)(R10), R11;a4:;ADD	R9, R11, R9;Awt;Az;MOVW	R9, (R6)(R10);Mk;a5:;Awt;Az;MOVW	(R6)(R10), R9;a6:;Aaq;AaL;AmO;ADD	$36, R1, R10;MOVW	R10, 64(RSP);ADD	$32, R1, R11;MOVW	R11, 68(RSP);ADD	$68, R1, R12;Bk;Re;ADD	$104, R1, R13;Cb;MOVD	R13, 112(RSP);MOVW	(R6)(R13), R14;LSL	$3, R14, R15;ADD	R15<<1, R15, R15;ADD	$100, R1, R16;ADD	R12, R15, R12;MOVWU	R16, R15;MOVD	R15, 104(RSP);MOVWU	R10, R16;MOVD	R16, 96(RSP);MOVWU	R11, R17;MOVD	R17, 88(RSP);Dd;a7:;ADD	$40, R12, R19;Cg;MOVW	(R6)(R19), R9;ADD	$24, R12, R12;MOVWU	R12, R19;MOVD	(R6)(R19), R19;MOVD	R19, (R6)(R16);MOVW	R9, (R6)(R17);a8:;Ce;TBZ	$63, R5, a9;AuT;Akd;AuR;Bd;Al;Aj;Ak;Ag;Aq;Lh;Hn;Aab;To;Acm;MOVW	68(RSP), R11;AnN;MOVD	112(RSP), R13;AnK;MOVD	104(RSP), R15;MOVD	96(RSP), R16;MOVD	88(RSP), R17;Fn;Aa;a9:;ADD	$20, R12, R19;Cg;Atz;CMPW	R19, R9;BHS	aa;ADD	$16, R12, R20;Dy;Ajj;Alp;Ae2;aa:;MOVW	(R6)(R15), R19;CMPW	R19, R14;BHS	ab;ADD	$1, R14, R14;Bhv;ab:;CMPW	R19, R14;BLO	a7;Ra;ac:;CBZW	R2, ad;ADD	$40, R1, R14;Cv;Ad0;ADD	$52, R1, R15;Cw;MOVW	R14, (R6)(R15);Ca;MOVD	(R6)(R11), R11;ADD	$44, R1, R14;Cv;MOVD	R11, (R6)(R14);ad:;CBNZW	R12, ae;ADD	$72, R1, R2;Cd;MOVW	ZR, (R6)(R2);ADD	$108, R1, R2;Cd;MOVD	ZR, (R6)(R2);Ci;MOVW	R2, (R6)(R8);Bj;MOVW	ZR, (R6)(R1);Ir;ae:;ADD	$108, R1, R8;Ax;AtD;CMPW	R11, R9;BLO	af;ADD	$112, R1, R12;Bk;Re;ADD	R11, R12, R11;CMPW	R11, R9;BLO	ah;af:;Ag0;ADD	$80, R1, R8;Ax;Yb;ADD	$76, R1, R11;Ca;Az;MOVD	(R6)(R10), R10;SUB	$8, R7, R12;Bk;Ce;Ace;MOVD	R10, (R6)(R12);Cu;Ku;CMP	R6, R8;BHS	ak;AxK;Es;MOVD	Ty4(SB), R6;Hw;Ae4;BaS;SUB	$8, R7, R3;ADD	$112, R1, R4;Ta;Ab6;CALL	(R5);Ai4;MOVD	32(R5), R6;Ag;ADD	$72, R1, R7;Aw;ADD	$112, R1, R8;Ax;MOVD	168(R5), R9;MOVW	R0, (R6)(R7);Yb;CBZW	R8, ag;Ee;AmU;Kd;ag:;MOVW	ZR, (R6)(R7);ADD	$100, R1, R2;Cd;Bfm;Aif;MOVW	R2, (R6)(R3);Ee;AmU;ah:;AvI;Hk;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn229(SB);Ba;Qo;At;Hn;ai:;Tr;Cu;Bt;aj:;Ee;Bo;Ad;Ac;ak:;Ab;Fa

TEXT ·Fn235(SB), $240-24
Dl;Dj;Dm;Dw;Ep;Tv;Du;ADD	$16, R2, R6;Ao;AdZ;Ao;Fh;AdZ;TBNZ	$0, R6, a2;CBZW	R4, a0;MOVD	$48, R8;Qg;a0:;MOVD	$52, R8;a1:;MOVD	R0, m+0(FP);AuH;BhW;Asr;MOVW	R8, 124(RSP);Awr;Be;BdK;AkD;Az;Amn;Av9;Ca;Bb1;ADD	$8, R1, R12;Bk;MOVD	R12, 192(RSP);ADD	$4, R1, R13;Cb;MOVD	R13, 184(RSP);MOVWU	R1, R14;MOVD	R14, 176(RSP);ADD	$20, R2, R15;Cw;MOVWU	R2, R16;ADD	$4, R2, R17;Ef;ADD	$8, R2, R2;Cd;MOVW	(R5)(R9), R19;MOVW	(R5)(R10), R20;MOVW	(R5)(R11), R21;MOVW	(R5)(R12), R22;MOVW	(R5)(R13), R23;MOVW	(R5)(R14), R24;Bfb;MOVW	R15, 72(RSP);MOVW	(R5)(R16), R16;Atu;AgD;Gc;a2:;Uc;Cd;MOVD	ZR, (R5)(R2);Yr;Cd;MOVD	ZR, (R5)(R2);Bj;MOVD	ZR, (R5)(R1);Fo;Bt;a3:;Aa;Ps;MOVD	R22, R6;Bv;MOVW	160(RSP), R23;MOVD	R2, R22;AiQ;MOVD	R1, R20;MOVD	R15, R19;MOVD	R23, R17;MOVD	R16, R24;Ag;Dk;a4:;MOVW	R3, 148(RSP);MOVW	R24, 100(RSP);MOVW	R23, 104(RSP);MOVW	R22, 108(RSP);AuZ;AuY;MOVW	R19, 120(RSP);Jd;TBZ	$63, R7, a5;MOVW	R2, 88(RSP);MOVW	R17, 92(RSP);MOVW	R16, 96(RSP);MOVW	R6, 84(RSP);Gh;Al;Aj;Ak;Ag;Yi;MOVW	148(RSP), R3;Dk;Pk;Acr;Ps;Xh;Xg;Arq;MOVD	192(RSP), R12;MOVD	184(RSP), R13;AlZ;MOVW	72(RSP), R15;MOVW	96(RSP), R16;MOVW	92(RSP), R17;AtW;Yd;Ajs;MOVW	108(RSP), R22;MOVW	104(RSP), R23;MOVW	100(RSP), R24;Pm;Aa;a5:;ADD	$36, R6, R25;Ho;MOVW	(R5)(R25), R25;CBZW	R25, a2;ADD	$66, R6, R26;Fe;MOVHU	(R5)(R26), R26;CBZW	R26, a6;ADD	$8, R15, R30;Jb;Bfe;ADD	$84, R30, R1;Bj;Atr;ADD	$36, R30, R30;Jb;MOVHU	(R5)(R30), R30;MULW	R26, R30, R26;ADD	R26<<1, R1, R26;Ag;If;a6:;Rb;a7:;MOVW	R25, 128(RSP);MOVW	R26, 144(RSP);ADD	$8, R15, R30;SUB	R25<<3, R6, R6;MOVW	R6, 164(RSP);Jb;MOVD	R30, 168(RSP);AsO;MOVW	ZR, 80(RSP);MOVW	ZR, 68(RSP);Ig;a8:;Ag;Yd;MOVW	108(RSP), R22;Arn;MOVD	R2, R24;MOVW	R23, 80(RSP);MOVD	R19, R16;Et;MOVW	R21, 68(RSP);Aa;AtW;Ajs;MOVW	104(RSP), R23;a9:;Jd;TBZ	$63, R7, aa;MOVW	R17, 136(RSP);BhA;MOVW	R2, 132(RSP);MOVW	R24, 76(RSP);Gh;Al;Aj;Ak;MOVW	132(RSP), R2;MOVW	148(RSP), R3;Dk;Pk;Bge;Ps;Xh;Xg;Arq;MOVD	192(RSP), R12;MOVD	184(RSP), R13;AlZ;MOVW	72(RSP), R15;Bf3;MOVW	136(RSP), R17;AtW;Yd;Ajs;BgN;MOVW	128(RSP), R25;Bf5;Arn;Pm;Aa;aa:;MOVW	80(RSP), R23;ADD	R23<<3, R6, R1;MOVWU	R1, R22;MOVW	(R5)(R22), R22;TBNZ	$0, R22, ab;ADD	$44, R22, R21;Dp;MOVHU	(R5)(R21), R21;BlM;Eo;ab:;UBFX	$3, R22, $1, R21;ac:;CBZW	R21, ad;AdQ;AjP;Kc;ad:;CBZW	R26, ae;AjP;ADD	R21<<1, R26, R20;Dy;Am5;Iq;ae:;AjP;AdQ;af:;Ahc;ag:;CBZW	R23, aj;TBNZ	$0, R22, ah;ADD	$12, R22, R19;Cg;ADD	$8, R22, R0;Qc;ADD	$4, R22, R14;Cv;Bfc;MOVW	(R5)(R0), R0;Be9;Ir;ah:;ADD	$5, R1, R19;Cg;BkG;ADD	$4, R1, R0;Qc;MOVBU	(R5)(R0), R0;ADD	$6, R1, R14;Cv;AlH;AND	$15, R19, R19;MOVW	R0, 152(RSP);Bcr;MOVW	152(RSP), R19;ai:;ADD	R16, R14, R16;ADD	R17, R0, R17;Ez;CSEL	EQ, R2, ZR, R14;ADD	R19, R14, R2;Aa;AlZ;AtW;aj:;MOVW	R17, 160(RSP);TBNZ	$0, R22, al;MOVW	R16, 156(RSP);ADD	$20, R22, R19;Cg;Bfc;ADD	$24, R22, R0;Qc;MOVW	(R5)(R0), R0;ADD	$16, R22, R14;Cv;Be9;ADD	$1, R23, R23;ADD	R16, R14, R14;ADD	R17, R19, R16;Ayr;CSEL	EQ, R2, ZR, R19;ADD	R19, R0, R19;CBNZW	R4, ak;Bco;Bcr;MOVW	156(RSP), R16;Ar4;AlZ;Fb;ak:;ADD	$44, R22, R0;Qc;MOVHU	(R5)(R0), R0;AND	$1, R0, R0;MOVD	R0, R30;Bcr;Bco;Ar4;AlZ;MOVW	156(RSP), R16;Jr;al:;ADD	$7, R1, R19;Cg;BkG;ADD	$1, R23, R23;ADD	R19, R2, R0;ADD	R16, R19, R19;CBZW	R4, an;UBFX	$1, R22, $1, R30;am:;ORR	R20, R30, R30;CBZW	R30, aw;Ke;an:;MOVD	$65534, R4;SUB	R4, R20, R4;CBNZW	R4, ao;Dk;Le;ao:;CMPW	$1, R4;Zc;Dk;Ke;ap:;CBNZW	R20, at;TBNZ	$0, R22, aq;ADD	$44, R22, R4;Bm;MOVHU	(R5)(R4), R4;TBZ	$0, R4, ay;UBFX	$1, R4, $1, R4;Sc;aq:;TBZ	$1, R22, az;UBFX	$2, R22, $1, R4;ar:;CBNZW	R4, as;Dk;Le;as:;Dk;Ke;at:;MOVW	(R5)(R30), R4;ADD	$72, R4, R4;Bm;AdY;ADD	R20<<1, R20, R30;ADD	R4, R30, R4;Ahd;Bm;MOVBU	(R5)(R4), R4;TBZ	$0, R4, av;Dk;au:;CMPW	R3, R24;BEQ	b4;ADD	$1, R24, R2;Wr;av:;Dk;aw:;TBZ	$0, R22, ax;Arn;Qh;ax:;Arn;ay:;ADD	$36, R22, R4;Bm;AdY;CBNZW	R4, b0;az:;Cm;Ml;b0:;SUB	R24, R3, R4;ADD	R22, R8, R8;Ax;Ya;CMPW	R4, R8;BHI	b3;Pp;Ps;b1:;ADD	R1, R24, R2;Dk;b2:;CMPW	R25, R23;Abf;Lv;b3:;TBZ	$0, R22, a3;Oc;b4:;MOVW	160(RSP), R0;MOVW	R0, (R5)(R13);MOVW	R2, (R5)(R12);MOVW	R20, (R5)(R11);AuE;MOVW	R15, (R5)(R9);MOVW	R16, (R5)(R14);Aa;Fo;Bt;b5:;Tl;MOVW	R2, (R5)(R9);AtS;MOVW	R2, (R5)(R10);BfN;MOVW	R2, (R5)(R11);Ad4;MOVW	R2, (R5)(R12);AtK;MOVW	R2, (R5)(R13);AtH;MOVW	R2, (R5)(R14);Aa;Ag;Ew;b6:;Aa;Ag;Ew

TEXT ·Fn236(SB), $512-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;AnJ;SUB	$96, R5, R6;Og;Px;CBZW	R3, a1;Awl;Ax;MOVW	(R7)(R8), R9;Be;MOVW	(R7)(R9), R9;TBNZ	$0, R9, a1;MOVW	R5, 152(RSP);MOVW	R6, 160(RSP);MOVD	R8, 488(RSP);SUB	$4, R5, R10;Az;MOVD	R10, 480(RSP);SUB	$8, R5, R11;Ca;Bb3;SUB	$12, R5, R12;Bk;Bb9;SUB	$16, R5, R13;Cb;Bcf;SUB	$20, R5, R14;Cv;Bcj;SUB	$24, R5, R15;Cw;MOVD	R15, 440(RSP);MOVW	(R7)(R10), R16;MOVW	(R7)(R11), R17;MOVW	(R7)(R12), R19;MOVW	(R7)(R13), R20;MOVW	(R7)(R14), R21;MOVW	(R7)(R15), R22;Gc;a1:;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;a2:;AgY;Bb;Bt;a3:;Ag;Aq;Bg;MOVD	R25, R15;Agj;AiQ;Ash;AiO;Auk;BcJ;Ase;Bgd;a4:;MOVW	R22, 208(RSP);MOVW	R21, 212(RSP);MOVW	R20, 216(RSP);MOVW	R19, 220(RSP);MOVW	R17, 224(RSP);MOVW	R16, 228(RSP);An8;MOVD	R7, 496(RSP);Au;TBZ	$63, R4, a5;Av;Al;Aj;Ak;Ag;Aq;Bg;Tm;Bgd;Adz;MOVD	488(RSP), R8;Rl;AbV;Qu;Uy;Iv;Xl;MOVD	440(RSP), R15;Bgw;Bgv;Bgt;Bgs;Bgr;Bgq;Cs;Aa;a5:;ADD	$36, R9, R23;Fk;Bfy;CBZW	R23, a1;ADD	$48, R9, R24;Fq;Ajo;CBZW	R24, a1;ADD	$20, R2, R24;Fq;Ajo;ADD	$8, R24, R25;Ho;MOVW	(R7)(R25), R25;ADD	$32, R25, R26;Fe;Bfz;CBZW	R26, b3;ADD	$64, R25, R26;Fe;Bfz;ADD	$66, R9, R30;Jb;MOVHU	(R7)(R30), R30;ADD	R30<<2, R26, R26;ADD	$2, R26, R8;Ax;MOVHU	(R7)(R8), R8;AsJ;AcS;MOVW	R23, 336(RSP);MOVW	R24, 412(RSP);MOVW	R25, 72(RSP);MOVW	R30, 332(RSP);MOVW	R6, 204(RSP);ADD	$68, R25, R24;Fq;Ajo;Fe;Bew;ADD	R26<<2, R24, R24;MOVW	R24, 200(RSP);UBFIZ	$2, R8, $16, R8;MOVD	R24, R26;If;a6:;ADD	$4, R24, R24;MOVD	440(RSP), R15;a7:;MOVW	R8, 328(RSP);MOVW	R24, 348(RSP);Au;TBZ	$63, R4, a8;Av;Al;Aj;Ak;Ag;Aq;Bg;Tm;MOVW	204(RSP), R6;Adz;MOVW	328(RSP), R8;Rl;AbV;Qu;Uy;Iv;Xl;Bgw;Bgv;Bgt;Bgs;Bgr;Bgq;AjN;MOVW	348(RSP), R24;BgM;MOVW	200(RSP), R26;MOVW	332(RSP), R30;Cs;Aa;a8:;MOVWU	R24, R15;MOVHU	(R7)(R15), R15;CMPW	R15, R3;BLS	a9;SUB	$4, R8, R8;CBNZW	R8, a6;Mm;a9:;ADD	R6<<2, R26, R6;MOVW	R6, 408(RSP);No;Sb;aa:;SUB	$4, R15, R15;ab:;Au;TBZ	$63, R4, ac;MOVW	R15, 324(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;Tm;MOVW	408(RSP), R6;Adz;MOVW	328(RSP), R8;Rl;AbV;Qu;Uy;Iv;Xl;MOVW	324(RSP), R15;Bgw;Bgv;Bgt;Bgs;Bgr;Bgq;AjN;MOVW	348(RSP), R24;BgM;MOVW	332(RSP), R30;Cs;Aa;ac:;ADD	R6, R15, R26;MOVW	R26, 320(RSP);SUB	$4, R26, R26;Fe;Bew;CMPW	R26, R3;BHS	ad;ADD	R8, R15, R26;CMPW	$4, R26;AcN;Lv;ad:;CBZW	R30, ae;ADD	$84, R25, R6;Ao;BfA;ADD	$36, R25, R8;Ax;MOVHU	(R7)(R8), R8;MULW	R30, R8, R8;ADD	R8<<1, R6, R6;Iq;ae:;Df;af:;CBZW	R9, b6;MOVW	R6, 316(RSP);Yl;MOVD	R8, 432(RSP);ADD	$4, R2, R15;Cw;ADD	$8, R2, R25;Ho;MOVD	R25, 424(RSP);SUB	R23<<3, R9, R9;MOVW	R9, 272(RSP);MOVW	(R7)(R8), R26;Bfv;MOVW	(R7)(R25), R30;Fd;MOVW	ZR, 280(RSP);Kd;ag:;Ag;Bg;MOVD	424(RSP), R25;MOVW	R2, 280(RSP);BcJ;Ase;Aq;BcG;AiQ;Ash;Bcu;AiO;Auk;ah:;MOVW	R24, 68(RSP);MOVD	R7, 496(RSP);Au;TBZ	$63, R4, ai;MOVW	R8, 196(RSP);MOVW	R30, 276(RSP);MOVW	R15, 284(RSP);MOVW	R26, 288(RSP);MOVW	R22, 292(RSP);MOVW	R21, 296(RSP);MOVW	R20, 300(RSP);MOVW	R19, 304(RSP);MOVW	R17, 308(RSP);MOVW	R16, 312(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;Tm;Auj;Adz;MOVW	196(RSP), R8;Aui;AbV;Qu;Uy;Iv;Xl;MOVW	284(RSP), R15;MOVW	312(RSP), R16;MOVW	308(RSP), R17;MOVW	304(RSP), R19;MOVW	300(RSP), R20;MOVW	296(RSP), R21;MOVW	292(RSP), R22;AjN;BgI;MOVW	288(RSP), R26;MOVW	276(RSP), R30;Cs;Aa;ai:;MOVW	280(RSP), R25;My;aj:;Aky;Aq;Bg;BgE;Ase;BcG;AiQ;Ash;Bcu;AiO;Auk;ak:;Au;TBZ	$63, R4, al;Avg;MOVW	R30, 148(RSP);MOVW	R25, 192(RSP);MOVW	R15, 240(RSP);MOVW	R26, 244(RSP);MOVW	R22, 248(RSP);MOVW	R21, 252(RSP);MOVW	R20, 256(RSP);MOVW	R19, 260(RSP);MOVW	R17, 264(RSP);MOVW	R16, 268(RSP);Av;Al;Aj;Ak;Ag;Tm;Auj;Adz;Bf6;Aui;AbV;Qu;Uy;Iv;Xl;MOVW	240(RSP), R15;MOVW	268(RSP), R16;MOVW	264(RSP), R17;MOVW	260(RSP), R19;MOVW	256(RSP), R20;MOVW	252(RSP), R21;MOVW	248(RSP), R22;AjN;BgI;MOVW	192(RSP), R25;MOVW	244(RSP), R26;MOVW	148(RSP), R30;Cs;Aa;al:;ADD	$2, R24, R2;ADD	R25<<3, R9, R3;Cd;MOVD	R2, 416(RSP);Fb;am:;ADD	R25<<3, R9, R1;ADD	$8, R3, R3;MOVD	R2, R25;BgE;Ase;BbI;BcG;AiQ;Ash;Bcu;AiO;MOVD	R1, R17;Ag;an:;MOVW	R3, 408(RSP);Au;TBZ	$63, R4, ao;MOVW	R26, 188(RSP);MOVW	R15, 184(RSP);MOVW	R30, 180(RSP);MOVW	R8, 344(RSP);MOVW	R22, 120(RSP);BhJ;MOVW	R20, 128(RSP);MOVW	R19, 132(RSP);MOVW	R17, 136(RSP);BhA;MOVW	R25, 76(RSP);Av;Al;Aj;Ak;Ag;BbI;MOVW	408(RSP), R3;Tm;Auj;Adz;MOVW	344(RSP), R8;Aui;AbV;Qu;Uy;Iv;Xl;MOVW	184(RSP), R15;Bf3;MOVW	136(RSP), R17;MOVW	132(RSP), R19;MOVW	128(RSP), R20;MOVW	124(RSP), R21;MOVW	120(RSP), R22;AjN;BgI;MOVW	76(RSP), R25;MOVW	188(RSP), R26;MOVW	180(RSP), R30;Cs;Aa;ao:;CMPW	R23, R25;BEQ	bd;MOVWU	R3, R16;Ank;TBNZ	$0, R16, ap;ADD	$44, R16, R17;Ef;Bll;UBFX	$2, R17, $1, R17;Hs;ap:;UBFX	$3, R16, $1, R17;aq:;CBZW	R17, ar;Tf;Ke;ar:;CBZW	R6, as;ADD	R8<<1, R6, R17;Ef;Bll;Js;as:;Tf;at:;Hp;au:;CBZW	R25, ax;TBNZ	$0, R16, av;ADD	$12, R16, R19;Cg;ADD	$8, R16, R20;Dy;ADD	$4, R16, R21;Dp;Bfw;Bfx;Ajn;Le;av:;ADD	$5, R3, R22;Dt;BkO;ADD	$4, R3, R19;Cg;MOVBU	(R7)(R19), R19;ADD	$6, R3, R20;Dy;MOVBU	(R7)(R20), R21;AND	$15, R22, R20;aw:;ADD	R15, R20, R15;ADD	R21, R26, R26;CMPW	$0, R20;CSEL	EQ, R30, ZR, R20;ADD	R19, R20, R30;ax:;TBNZ	$0, R16, ay;ADD	$20, R16, R19;Cg;Bfw;ADD	$24, R16, R20;Dy;Bfx;ADD	$16, R16, R21;Dp;Ajn;ADD	$44, R16, R22;Dt;Blm;ADD	R21, R26, R21;ADD	R19, R15, R1;BjI;Ayr;CSEL	EQ, R30, ZR, R19;ADD	R20, R19, R19;MOVD	R15, R20;MOVD	R1, R15;Ag;Qh;ay:;ADD	$7, R3, R20;Dy;MOVBU	(R7)(R20), R20;ADD	R26, R20, R21;UBFX	$3, R16, $1, R22;ADD	R20, R30, R19;MOVD	R15, R20;az:;CBNZW	R22, aj;MOVBU	(R7)(R2), R22;AvJ;ADD	$1, R25, R2;Ay0;BHI	am;MOVW	412(RSP), R22;MOVW	R22, (R7)(R10);MOVW	R17, (R7)(R12);MOVW	R30, (R7)(R13);MOVW	R20, (R7)(R14);MOVD	440(RSP), R25;MOVW	R26, (R7)(R25);MOVW	R3, (R7)(R11);ADD	$3, R24, R1;Bj;MOVBU	(R7)(R1), R1;ADD	$4, R24, R24;Afj;BEQ	ba;TBNZ	$0, R16, b0;ADD	$44, R16, R1;Bj;MOVBU	(R7)(R1), R1;TBNZ	$0, R1, b9;CBNZW	R17, b9;ADD	$36, R16, R1;Bj;MOVW	(R7)(R1), R1;CBZW	R1, b1;ADD	$48, R16, R16;Da;Ank;CBZW	R16, b1;Lf;b0:;AND	$2, R16, R16;ORR	R17, R16, R16;CBNZW	R16, b9;b1:;MOVW	320(RSP), R16;CMPW	R16, R24;Ug;Lw;b2:;MOVD	(R7)(R11), R6;MOVD	488(RSP), R8;Asw;MOVD	(R7)(R13), R9;MOVD	424(RSP), R15;MOVD	R9, (R7)(R15);MOVD	(R7)(R25), R9;MOVD	432(RSP), R15;MOVD	R9, (R7)(R15);Ao;BfA;TBZ	$0, R6, a3;Abx;b3:;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;Ew;b4:;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;Ew;b5:;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;Ew;b6:;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;Ew;b7:;MOVD	(R7)(R11), R2;SUB	$56, R5, R3;Bs;MOVD	R2, (R7)(R3);MOVD	(R7)(R13), R2;SUB	$64, R5, R6;Ao;MOVD	R2, (R7)(R6);MOVD	(R7)(R25), R2;SUB	$72, R5, R8;Ax;MOVD	R2, (R7)(R8);MOVW	(R7)(R3), R2;Cd;MOVW	(R7)(R2), R2;TBNZ	$0, R2, be;SUB	$72, R5, R3;Gm;ADD	$20, R8, R9;Be;MOVD	R9, 488(RSP);ADD	$16, R8, R10;Az;MOVD	R10, 480(RSP);Awc;Ca;Bb3;ADD	$8, R8, R12;Bk;Bb9;ADD	$4, R8, R13;Cb;Bcf;MOVWU	R8, R14;Bcj;SUB	$52, R5, R15;Cw;Bs;SUB	$68, R5, R16;Da;MOVW	(R7)(R9), R17;MOVW	(R7)(R10), R19;MOVW	(R7)(R11), R20;MOVW	(R7)(R12), R21;MOVW	(R7)(R13), R22;MOVW	(R7)(R14), R23;Bfv;MOVW	R15, 176(RSP);Ajp;Ank;BfA;AsO;Se;b8:;Ag;Yr;Cd;Qz;Uc;Cd;Qz;Bj;Agm;Ew;b9:;MOVD	(R7)(R11), R1;Avp;AoC;Bs;MOVD	R1, (R7)(R3);MOVD	(R7)(R13), R1;AaW;Bs;MOVD	R1, (R7)(R3);MOVD	(R7)(R25), R1;Cd;MOVD	R1, (R7)(R2);Ew;ba:;MOVW	320(RSP), R16;CMPW	R16, R24;Aa7;MOVW	R2, 404(RSP);MOVW	R24, 400(RSP);MOVW	R20, 396(RSP);MOVW	R26, 392(RSP);MOVW	R30, 388(RSP);MOVW	R19, 384(RSP);MOVW	R15, 380(RSP);MOVW	R21, 376(RSP);MOVW	R17, 372(RSP);MOVW	R8, 368(RSP);MOVD	(R7)(R25), R6;Bgc;Yl;Asw;MOVD	(R7)(R13), R6;SUB	$88, R5, R8;Ax;Asw;MOVD	(R7)(R11), R6;SUB	$80, R5, R8;Ax;Asw;Au;Bb;SUB	$48, R5, R1;Bg;Af;An;Bp;CALL ·Fn236(SB);Aa;Cr;Tm;SUB	$32, R5, R6;Ao;Fh;Vk;CBNZW	R8, bb;Ag;Aq;Bg;Auj;Aui;AbV;Qu;Uy;Iv;Xl;AjN;MOVD	424(RSP), R25;MOVW	400(RSP), R24;MOVW	368(RSP), R8;MOVW	384(RSP), R30;MOVW	404(RSP), R15;MOVW	R15, 280(RSP);MOVW	380(RSP), R15;MOVW	376(RSP), R26;MOVW	396(RSP), R21;MOVW	388(RSP), R20;MOVW	372(RSP), R19;Auk;BgE;MOVW	392(RSP), R22;Gh;Qx;Ix;Ag;Kd;bb:;MOVD	(R4)(R6), R1;Avp;AoC;Bs;MOVD	R1, (R4)(R3);SUB	$40, R5, R1;Bj;MOVD	(R4)(R1), R1;AaW;Bs;MOVD	R1, (R4)(R3);SUB	$48, R5, R1;Bj;MOVD	(R4)(R1), R1;Cd;MOVD	R1, (R4)(R2);Po;Ew;bc:;Ag;Qg;bd:;MOVW	R16, (R7)(R10);MOVW	R17, (R7)(R11);MOVW	R19, (R7)(R12);MOVW	R20, (R7)(R13);MOVW	R21, (R7)(R14);MOVD	440(RSP), R2;MOVW	R22, (R7)(R2);Oc;be:;Ag;Uc;Cd;Qz;Yr;Cd;Qz;Bj;Agm;Ew;bf:;Xl;Ix;Et;MOVD	R3, R23;MOVW	408(RSP), R22;MOVD	R6, R21;Bdg;MOVD	R8, R19;Ar6;BcJ;Aa;Tm;Gm;bg:;MOVW	R24, 172(RSP);MOVW	R23, 96(RSP);MOVW	R22, 100(RSP);BhI;MOVW	R20, 108(RSP);MOVW	R19, 112(RSP);MOVW	R17, 116(RSP);Yn;TBZ	$63, R1, bh;MOVW	R6, 156(RSP);MOVW	R16, 88(RSP);BhR;MOVW	R2, 360(RSP);Al;Aj;Ak;MOVW	360(RSP), R2;AnQ;Tm;MOVW	156(RSP), R6;Adz;Gm;MOVD	488(RSP), R9;AbV;Qu;Uy;Iv;Xl;MOVW	176(RSP), R15;MOVW	88(RSP), R16;BfQ;BfM;BfI;Acj;AtI;AuA;Bgg;Bi;Aa;bh:;ADD	$36, R2, R4;Bm;AgI;CBZW	R4, c3;ADD	$66, R2, R25;Ho;Bln;CBZW	R25, bi;ADD	$8, R15, R26;Fe;Bfz;ADD	$84, R26, R30;Jb;MOVW	(R7)(R30), R30;ADD	$36, R26, R26;Fe;Bew;MULW	R25, R26, R25;ADD	R25<<1, R30, R25;Kf;bi:;BdQ;bj:;MOVW	R4, 84(RSP);MOVW	R25, 168(RSP);SUB	R4<<3, R2, R2;MOVW	R2, 412(RSP);Rb;MOVD	ZR, R30;MOVW	ZR, 352(RSP);JMP	bl;bk:;Aa;Tm;Gm;Acj;MOVD	R23, R6;MOVW	R3, 352(RSP);BcK;AtI;AuA;bl:;Fu;TBZ	$63, R1, bm;MOVW	R16, 236(RSP);MOVW	R3, 164(RSP);MOVW	R6, 232(RSP);MOVW	R30, 340(RSP);MOVW	R26, 356(RSP);Al;Aj;Ak;MOVW	412(RSP), R2;MOVW	164(RSP), R3;Yh;Tm;MOVW	232(RSP), R6;Adz;MOVD	488(RSP), R9;AbV;Qu;Uy;Iv;Xl;MOVW	176(RSP), R15;MOVW	236(RSP), R16;BfQ;BfM;BfI;Acj;AtI;AuA;Bgg;MOVW	168(RSP), R25;MOVW	356(RSP), R26;MOVW	340(RSP), R30;Bi;bm:;ADD	R26<<3, R2, R8;MOVWU	R8, R0;MOVW	(R7)(R0), R0;TBNZ	$0, R0, bn;ADD	$44, R0, R5;As;Bex;UBFX	$2, R5, $1, R5;Abz;bn:;UBFX	$3, R0, $1, R5;bo:;CBZW	R5, bp;Id;JMP	bs;bp:;CBZW	R25, bq;ADD	R30<<1, R25, R5;As;Bex;Qj;bq:;Id;br:;ADD	$1, R30, R30;bs:;CBZW	R26, bv;TBNZ	$0, R0, bt;ADD	$12, R0, R23;Fk;ADD	$8, R0, R22;Dt;ADD	$4, R0, R21;Dp;Bfy;Anl;Ajn;Ks;bt:;ADD	$5, R8, R23;Fk;BkP;ADD	$4, R8, R22;Dt;BkO;ADD	$6, R8, R21;Dp;BkN;AND	$15, R23, R23;MOVW	R0, 364(RSP);AdG;MOVD	R23, R22;MOVD	R0, R23;MOVW	364(RSP), R0;bu:;ADD	R3, R21, R3;Axi;CMPW	$0, R22;CSEL	EQ, R6, ZR, R21;ADD	R23, R21, R6;Acj;AtI;AuA;bv:;MOVW	R16, 408(RSP);TBNZ	$0, R0, bw;ADD	$20, R0, R23;Fk;Bfy;ADD	$24, R0, R22;Dt;Anl;ADD	$16, R0, R21;Dp;Ajn;ADD	$44, R0, R20;Dy;MOVHU	(R7)(R20), R20;ADD	$1, R26, R26;ADD	R21, R3, R21;ADD	R23, R16, R19;AND	$1, R20, R20;CMPW	$0, R23;CSEL	EQ, R6, ZR, R23;ADD	R22, R23, R22;MOVD	R22, R23;MOVD	R19, R16;MOVD	R21, R22;BfM;AiQ;BfI;Zp;bw:;ADD	$7, R8, R23;Fk;BkP;ADD	$1, R26, R26;ADD	R3, R23, R22;ADD	R23, R6, R23;UBFX	$1, R0, $1, R21;bx:;ORR	R21, R5, R21;CBNZW	R21, c1;TBNZ	$0, R0, by;ADD	$36, R0, R21;Dp;Ajn;CBNZW	R21, bz;by:;Bu;Zq;bz:;MOVW	352(RSP), R21;SUB	R21, R24, R24;ADD	$48, R0, R14;Cv;AtF;CMPW	R24, R14;BHI	bf;Bgg;Bck;Xl;c0:;MOVW	352(RSP), R3;ADD	R3, R0, R3;AbB;c1:;MOVW	352(RSP), R21;CMPW	R24, R21;BEQ	c5;ADD	$1, R21, R3;c2:;CMPW	R4, R26;BNE	bk;JMP	c4;c3:;Ix;Sd;c4:;MOVW	R17, (R7)(R9);MOVW	R19, (R7)(R10);MOVW	R20, (R7)(R11);AtK;MOVW	R2, (R7)(R12);AtH;MOVW	R2, (R7)(R13);Auz;MOVW	R2, (R7)(R14);Aa;Tm;Ix;Sd;c5:;MOVW	408(RSP), R2;MOVW	R2, (R7)(R13);MOVW	R6, (R7)(R12);MOVW	R5, (R7)(R11);MOVW	R8, (R7)(R10);MOVW	R15, (R7)(R9);MOVW	R3, (R7)(R14);Aa;Tm;Ix;Ew

TEXT ·Fn238(SB), $112-20
Dl;Dj;Dm;Dx;Yp;De;Al;Aj;Ak;Ag;Ds;Aa;a0:;Cr;MOVD	·_consts+40(SB), R5;Om;Ch;Bh;Alv;Ek;AcI;Er;Ap;Vg;Ct;Abj;Ai;Eh;MOVD	$56, R2;Ah;Bg2;Bc;Br;AiU;Xf;MOVD	R4, 72(RSP);Bi;Ar;Ae;MOVD	$48, R3;Af;An;Bp;Wj;AsU;AbX;Agy;BbN;Au;Aa;Bb;Ex;Dn;Abb;Ck;Ap;Fr;Cf;Abh;Bz;MOVD	$128, R1;Bw;Ba;Cn;AgS;Acv;ADD	$8, R4, R6;Ao;ADD	$12, R4, R7;Aw;ADD	$20, R4, R8;Ax;MOVD	168(R2), R9;MOVW	R0, (R3)(R5);AqX;Au5;MOVW	(R3)(R8), R5;MOVW	(R3)(R7), R1;Abr;BHI	a3;AsD;MOVD	R8, 80(RSP);CBNZW	R1, a1;BdX;Do;Bi2;Lj;Aqw;Di;Wd;Hf;Fm;Fr;Gq;Uh;Ai;At;MOVD	$64, R1;Ah;Ba;Cn;Cy;Ew;a1:;BkW;Do;Bi2;Lj;Aqw;Di;Yz;Hf;Fm;AmW;Jf;Mi;Ai;At;MOVD	$64, R2;Ah;Bc;Br;By;Cq;Bv;Cc;a2:;ArU;Si;Rp;Sy;Bi;Aap;AgS;a3:;MOVW	R1, (R3)(R7);ADD	$24, R4, R5;As;ADD	$32, R4, R6;Ao;Xy;Ate;Wo;BHI	a6;Asu;Bdr;Aya;Agn;Nr;AvK;AmL;Aqx;Hg;AcH;Lo;Fm;Fr;Gq;Zb;Ai;At;MOVD	$96, R1;Ah;Ba;Cn;Cy;Fl;a4:;Ai6;Nr;AvK;AmL;Aqx;Hg;Aba;Lo;Fm;AmW;Jf;Wg;Ai;At;MOVD	$96, R2;Ah;Bc;Br;By;Cq;Bv;Cc;a5:;ArU;Si;Rp;Sx;Bi;Aap;AgS;a6:;MOVW	R1, (R3)(R5);ADD	$36, R4, R5;As;ADD	$44, R4, R6;Ao;Xy;Ate;CMPW	$49, R7;BHI	a9;Asu;Bdr;Ayb;Agn;Nr;AvK;AmL;Aqx;Hg;Aa9;Lo;Fm;Fr;Gq;Ug;Ai;At;MOVD	$200, R1;Ah;Ba;Cn;Cy;Dd;a7:;Ai6;Nr;AvK;AmL;Aqx;Hg;BHS	af;Lo;Fm;AmW;Jf;Abg;Ai;At;MOVD	$200, R2;Ah;Bc;Br;By;Cq;Bv;Cc;a8:;ArU;MOVD	$50, R6;Rp;Sx;Bi;Aap;AgS;a9:;AwP;Ao;La;Nt;MOVW	R1, (R3)(R5);AoU;As;Kx;CBNZW	R6, aa;BdX;Do;Bi2;Lj;Aqw;Di;BHS	ad;Hf;Fm;Fr;Gq;Ae2;Ai;At;MOVD	$164, R1;Ah;Ba;Cn;MOVD	168(R2), R9;Sb;aa:;Co;Rp;ADD	R6<<2, R1, R5;As;MOVW	(R3)(R5), R0;ab:;Va;MOVW	R0, 64(RSP);MOVD	R9, 72(RSP);MOVWU	R0, R4;Ia;Beb;ADD	$2, R0, R1;At;Ar;MOVD	$146, R3;Af;An;Bp;Wj;AgR;ADD	$4, R4, R5;As;Xm;BdP;ADD	$12, R4, R5;As;MOVW	ZR, (R6)(R5);ADD	$152, R4, R5;As;BdP;ADD	$160, R4, R5;As;MOVW	ZR, (R6)(R5);ADD	$148, R4, R5;As;Kv;MOVW	R7, (R6)(R5);BgG;ADD	$48, R1, R5;As;MOVW	R4, (R6)(R5);BbN;Au;Aa;Bb;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn240(SB);BgF;Nv;Bt;ac:;Ad;Ac;ad:;Ab;ae:;De;Ad;Ac;af:;Ab;ag:;Ad;Ac;ah:;Ab;ai:;De;Ad;Ac;aj:;Ab;ak:;Ad;Ac;al:;Ab;am:;De;Ad;Ac;an:;Ab;ao:;Ad;Ac;ap:;Ab;aq:;Ae;Ad;Ac;ar:;Ab;as:;Ae;Av;Ad;Ac;at:;Ab;Fa

TEXT ·Fn241(SB), $160-16
Dl;Dj;Dm;Dw;Dx;Yp;Aei;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;Aoh;Bam;TBNZ	$0, R6, a5;Awk;Ao;Aaq;Rq;MOVW	(R4)(R5), R7;Aw;AdW;SUB	$1, R8, R9;MOVW	R9, (R4)(R7);Uk;Oz;Ahg;Aw;Vk;AaT;ADD	$20, R1, R10;Az;Ath;MOVW	(R4)(R7), R12;Ac2;BHS	a3;Asp;AiX;MOVD	R10, 104(RSP);Acy;Ac2;Bj1;Alh;AfM;CSEL	HI, R8, R9, R8;Vu;AzV;CBNZW	R12, a1;AmX;Ajf;Ch;Bh;Alw;AcV;BHS	b3;Er;Ap;Oi;Ct;BNE	b2;Ai;Bl;Ah;Ba;Cn;Cy;Ew;a1:;Ai7;Ajf;Ch;Bh;Alw;AcV;BHS	b1;Er;Ap;Vg;Ct;BNE	b0;Ai;AiK;Ah;Bc;Br;By;Cq;Bv;Cc;a2:;Dv;AnL;Rp;AfQ;MOVW	(R3)(R5), R8;AaT;Ag;Nb;Lh;Ik;MOVD	R0, R12;At;Xq;Ey;Ar0;a3:;MOVW	R9, (R4)(R6);MOVW	R12, (R4)(R7);AlQ;ADD	R8<<3, R12, R7;Aw;Bc8;a4:;MOVW	(R4)(R6), R5;CBNZW	R5, a6;a5:;Bh;Bt;a6:;Ch;TBZ	$63, R3, a7;BcX;An1;De;Al;Aj;Ak;Ag;AlX;Gu;Lh;Ds;Aa;a7:;Ce;MOVW	R5, (R4)(R6);Ahg;Aw;AdW;ADD	R5<<3, R8, R5;As;AgA;Aj5;Awy;Ax;Vl;CBNZW	R9, ad;ADD	$44, R5, R7;Aw;AqL;TBZ	$6, R7, a8;ADD	$72, R5, R7;Aw;Aat;CMPW	$25, R7;BLO	a8;AoY;Aw;BkY;Th;Ch;Jn;Bh;Jh;CMP	R7, R8;BHS	az;ADD	R8<<4, R3, R3;Ap;MOVD	Ty2(SB), R7;Ed;AcO;Bz;Av;Bw;Aa;Cr;Dx;Ag;AaF;Lh;a8:;Ao0;Aw;AdW;CBZW	R8, ac;ADD	$4, R1, R9;Be;Be4;Aew;CMPW	$32, R11;BHI	ac;MOVWU	R1, R12;MOVW	(R4)(R12), R13;CMPW	R11, R8;BHS	ab;AiY;AmR;Bb5;ADD	R8, R8, R8;CMPW	R11, R8;CSINC	HI, R8, R10, R8;Alh;AlO;Azu;MOVW	R8, 64(RSP);AzV;CBNZW	R13, a9;BdV;MOVW	(R4)(R11), R4;Ch;Bh;Bkc;CMP	R11, R4;AcK;Er;Ap;Oi;Ct;Abl;Ai;Bl;Ah;Ba;Cn;Cy;Jp;a9:;BkU;MOVW	(R4)(R11), R4;Ch;Bh;Bkc;CMP	R11, R4;BHS	av;Er;Ap;Vg;Ct;Ze;Ai;MOVD	R13, R1;Ah;Bc;Br;By;Cq;Bv;Cc;aa:;Nb;MOVW	64(RSP), R6;Rp;Eg;MOVW	(R3)(R5), R10;Aew;Ag;Lh;Vc;MOVD	104(RSP), R12;BbS;At;AaF;Qx;Ey;Nm;ab:;MOVW	R11, (R4)(R9);MOVW	R13, (R4)(R12);ADD	R10<<3, R13, R7;ADD	$4, R7, R8;Ax;MOVW	ZR, (R4)(R8);Aw;MOVW	R5, (R4)(R7);Jq;ac:;Aar;Jn;Ch;Bh;Jh;Hr;AcI;Er;Ap;Hl;Ct;Abj;Bz;Bd;Bw;Aa;Cr;Dx;Ag;Lh;Jq;ad:;AiY;AmN;ADD	$20, R1, R10;SUB	R9<<3, R5, R9;Aoa;Az;MOVD	R10, 104(RSP);Xv;Ab6;Iq;ae:;ADD	$8, R9, R9;af:;AuN;Akc;Ch;TBZ	$63, R3, ag;Ask;De;Al;Aj;Ak;Ag;Yi;Gx;AaF;Lh;Sj;Pe;AgT;MOVD	104(RSP), R10;Rm;Ds;Aa;ag:;MOVWU	R9, R12;MOVD	(R4)(R12), R12;TBNZ	$0, R12, ak;Biz;MOVW	(R4)(R13), R14;SUB	$1, R14, R15;MOVW	R15, (R4)(R13);CMPW	$1, R14;Zb;MOVW	(R4)(R6), R13;Aos;MOVW	(R4)(R10), R15;MOVW	(R4)(R7), R16;Abu;Aba;MOVD	R12, 96(RSP);Axf;Abu;Bj3;CMPW	$8, R13;BaR;BjS;MOVW	R13, 68(RSP);LSL	$3, R13, R15;CBNZW	R16, ah;MOVD	·_consts+48(SB), R16;MOVW	(R4)(R16), R4;Ch;Bh;LDP	40(R0), (R3, R16);CMP	R16, R4;Abb;Er;Ap;Oi;Ct;Abh;Bz;AiN;Bw;Ba;Cn;Cy;Ir;ah:;Bd0;BeW;Ch;Bh;LDP	40(R0), (R3, R17);CMP	R17, R4;Wd;Er;Ap;Vg;Ct;Uh;Ai;Aam;Aal;Ah;Bc;Br;By;Cq;Bv;Cc;ai:;Dv;Aun;Rp;Lh;MOVW	(R3)(R6), R13;Aos;Ag;Yi;AaF;Sj;Pe;AgT;MOVD	104(RSP), R10;Rm;MOVD	96(RSP), R12;BbT;Aa;Aso;Ey;MOVD	R15, R3;aj:;MOVW	R14, (R4)(R6);MOVW	R16, (R4)(R7);BjN;Cb;MOVD	R12, (R4)(R13);ak:;Yq;MOVW	(R4)(R8), R12;All;BHI	ae;Aar;Jn;Ch;Bh;Jh;Hr;Yz;Er;Ap;Hl;Ct;Mi;AND	$1, R5, R3;Gs;CMPW	$0, R3;CSEL	EQ, R2, ZR, R1;Ga;Aa;Cr;Dx;Ag;Lh;al:;MOVW	(R4)(R6), R5;CBNZW	R5, a6;Fl;am:;Ae;Av;Ad;Ac;an:;Ab;ao:;Ae;Av;Ad;Ac;ap:;AdD;Ab;aq:;Ae;Av;Ad;Ac;ar:;Ams;Ab;as:;Ae;Av;Ad;Ac;at:;Ab;au:;Ae;Av;Ad;Ac;av:;Ab;aw:;Ae;Av;Ad;Ac;ax:;Ab;ay:;Ae;Gh;Ad;Ac;az:;Ab;b0:;Ae;Av;Ad;Ac;b1:;Ab;b2:;Ae;Av;Ad;Ac;b3:;Ab;Fa

TEXT ·Fn242(SB), $112-12
Dl;Dj;Dm;Arj;TBZ	$63, R2, a0;Bl;Al;Aj;Ak;Ag;Et;Aa;a0:;MOVW	64(R0), R3;SUB	$48, R3, R4;AnZ;CBZW	R1, ac;MOVW	R3, 68(RSP);Akm;Hk;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn243(SB);Aa;Dq;Dx;Gv;ADD	$1184, R4, R5;As;Ake;ADD	$1156, R4, R4;Bm;Xx;Aet;Hk;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn244(SB);Aa;Dq;Aeo;ADD	$1192, R3, R4;Bm;Db;Xx;CBZW	R1, a1;AdS;Pq;Ce;Cu;Zt;Oa;BHS	as;Lp;Es;Nn;Hw;Abi;AiU;Bz;Bw;Aa;Dq;Aeo;ADD	$1200, R3, R4;Bm;Db;MOVW	ZR, (R2)(R4);AbX;BdO;a1:;ADD	$1312, R3, R4;Bm;Xx;CBZW	R1, a2;AdS;Pq;Ce;Cu;Zt;Oa;BHS	aq;Lp;Es;Nn;Hw;Zc;AiU;Bz;Bw;Aa;Dq;Aeo;ADD	$1320, R3, R4;Bm;Db;MOVW	ZR, (R2)(R4);AbX;BdO;a2:;ADD	$1304, R3, R4;Bm;MOVW	(R2)(R4), R6;CBZW	R6, a3;AiU;ADD	$1304, R3, R4;Bm;MOVD	(R2)(R4), R4;Aun;SUB	$24, R6, R7;Aw;MOVD	R4, (R2)(R7);Fx;Bb;ADD	$1160, R3, R1;SUB	$24, R6, R2;Af;An;Nz;Aa;Dq;Db;Iw;Ai2;Aeo;a3:;ADD	$68, R3, R4;Bm;AdS;Pq;Ce;Xx;Cu;Ex;CMP	R5, R6;BHS	ao;Aa2;Cx;Qy;Ek;Ae6;Bz;Bw;Aa;Dq;BgJ;SUB	$16, R3, R4;Bm;SUB	$8, R3, R5;As;SUB	$32, R3, R6;Ao;SUB	$40, R3, R7;Aw;SUB	$40, R3, R8;Ax;Xe;BdO;MOVD	ZR, (R2)(R5);MOVD	ZR, (R2)(R6);MOVD	ZR, (R2)(R7);Aul;SUB	$16, R4, R5;AgY;MOVW	(R2)(R8), R6;CBZW	R6, a4;TBNZ	$0, R6, a4;Ao;As6;Ko;MOVW	R7, (R2)(R6);a4:;SUB	$32, R3, R6;Ao;As6;CBZW	R7, a5;TBNZ	$0, R7, a5;Aw;MOVW	(R2)(R7), R10;Nx;MOVW	R10, (R2)(R7);a5:;Au3;MOVD	R8, 96(RSP);AsA;La;ADD	$1248, R7, R10;Az;BeF;CBZW	R11, a6;Au7;MOVD	(R2)(R10), R3;SUB	$8, R4, R5;As;MOVD	R3, (R2)(R5);Bi0;Bh;Av8;SUB	$8, R4, R2;Af;An;Nz;Aa;Dq;Xe;BgJ;AaD;Yg;AbW;La;MOVD	96(RSP), R8;a6:;ADD	$1256, R7, R10;Az;BeF;CBZW	R11, a7;MOVD	R10, 80(RSP);ADD	$1256, R7, R3;Bs;MOVD	(R2)(R3), R3;MOVWU	R5, R4;MOVD	R3, (R2)(R4);Bi0;Bh;Av8;Mc;Af;An;Nz;Aa;Dq;Xe;AaD;AbW;La;MOVD	96(RSP), R8;MOVD	80(RSP), R10;a7:;ADD	$1264, R7, R3;Bs;MOVW	ZR, (R2)(R3);MOVD	(R2)(R8), R3;ADD	$1248, R7, R5;As;MOVD	R3, (R2)(R5);MOVD	(R2)(R6), R3;MOVD	R3, (R2)(R10);AnZ;SUB	$1, R9, R2;Hk;Av8;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn245(SB);Aa;Dq;Ag;ADD	$1268, R1, R3;Bs;Bn;Vi;CBZW	R5, a8;AdS;Pq;Au;Bb;Kh;Oa;BHS	am;Aa2;Cx;Nn;Jg;Ae5;Va;Bz;Bd;Bw;Aa;Dq;Bn;Ag;Iw;a8:;ADD	$1276, R1, R5;As;Ake;Ai2;ADD	$1212, R1, R3;Bs;Vi;CBZW	R5, a9;AdS;Pq;Au;Bb;Kh;Oa;BHS	ak;Aa2;Cx;Nn;Jg;Ae4;Va;Bz;Bd;Bw;Aa;Dq;Bn;Ag;Iw;a9:;ADD	$1220, R1, R5;As;Ake;Ai2;ADD	$1224, R1, R3;Bs;Vi;CBZW	R5, aa;AdS;Pq;Au;Bb;Kh;Oa;BHS	ai;Aa2;Cx;Nn;Jg;Ae3;Va;Bz;Bd;Bw;Aa;Dq;Bn;Ag;Iw;aa:;ADD	$1232, R1, R5;As;Ake;Ai2;ADD	$1236, R1, R3;Bs;Vi;CBZW	R5, ab;AdS;Pq;Au;Bb;Kh;Oa;Yy;Aa2;Cx;Nn;Jg;Pa;Va;Bz;Bd;Bw;Aa;Dq;Bn;Ag;Iw;ab:;ADD	$1244, R1, R5;As;Ake;Ai2;AmZ;Agu;Au;Bb;Ex;Dn;Wc;Ck;Ap;Hl;Ct;Ru;Bz;Bw;Ba;Ge;At;Cq;BgJ;ac:;MOVW	R3, 64(R0);Hk;Bt;ad:;Ae;Av;Ad;Ac;ae:;Ab;af:;Bf;Bo;Ad;Ac;ag:;Ab;ah:;Bf;Bo;Ad;Ac;ai:;Ab;aj:;Bf;Bo;Ad;Ac;ak:;Ab;al:;Bf;Bo;Ad;Ac;am:;Ab;an:;Bf;Bd;Ad;Ac;ao:;Ab;ap:;Ee;Bo;Ad;Ac;aq:;Ab;ar:;Ee;Bo;Ad;Ac;as:;Ab;Fa

TEXT ·Fn254(SB), $272-20
Dl;Dj;Dm;Dw;Fh;BjB;Gh;Al;Aj;Ak;Ag;Aq;Pm;Aa;a0:;ArG;MOVW	64(R0), R9;MOVW	R9, 156(RSP);SUB	$64, R9, R10;Bhe;AuJ;SUB	$12, R9, R9;An9;ADD	$1156, R1, R10;Az;MOVD	R10, 240(RSP);MOVW	(R8)(R10), R8;MOVW	R8, 176(RSP);Jd;Fo;Io;Iy;MOVD	$94, R4;Id;Df;Ab5;Af;An;He;Ag6;Aps;Aa;Og;Ms;SUB	$8, R8, R9;Be;MOVD	R9, 232(RSP);Aii;MOVW	(R7)(R9), R11;CBZW	R11, a1;Yh;Bm;AgI;SUB	$1, R10, R5;ADD	$12, R4, R4;Bm;Amw;MOVW	(R7)(R4), R2;Cu;Aud;Ts;Af;An;Bp;CALL Fn261(SB);Aa;Og;Aii;Aiu;Jo;MOVW	R5, (R7)(R4);Ms;Il;a1:;MOVW	(R7)(R9), R6;CBZW	R6, a2;MOVW	R6, 172(RSP);Cm;Ar;Fl;a2:;AhD;CSET	NE, R1;a3:;Vt;ArW;Fi;Nv;Bt;a4:;Pt;Ab4;Cm;Ar;Ms;a5:;AuW;Aom;TBZ	$63, R10, a6;MOVW	R1, 96(RSP);MOVD	R7, 248(RSP);Qv;Al;Aj;Ak;Pv;Ie;Pt;MOVD	248(RSP), R7;Ms;Il;AiG;Aa;a6:;SUB	$12, R8, R11;Ca;AtE;ADD	R2<<4, R11, R11;ADD	$4, R11, R12;Bk;Uv;MOVW	(R7)(R13), R14;Cv;AtF;ADD	$12, R11, R15;Cw;Bfv;MOVW	R15, 80(RSP);ADD	R15<<5, R14, R14;Cv;AtF;Cv;Blk;Ca;AtE;MOVW	R11, 76(RSP);Biy;SUB	$24, R8, R17;Ef;MOVD	R17, 224(RSP);Ajm;MOVD	(R7)(R16), R16;MOVD	R16, (R7)(R17);TBNZ	$0, R16, a7;ADD	$36, R16, R16;Da;Ank;CBZW	R16, a7;MOVW	R12, 168(RSP);Cm;Sc;a7:;MOVW	R1, 196(RSP);AyB;BLO	ab;SUB	$32, R8, R16;AvL;ADD	$8, R11, R20;BiU;Da;Ar7;Cg;MOVD	R19, 208(RSP);SUB	$48, R8, R3;MOVW	R3, 192(RSP);BeC;MOVW	R5, 188(RSP);Ig;a8:;Ri;ADD	$8, R14, R20;Bgn;Ie;Bgm;Bgj;Il;AaC;Uv;AaE;Art;Aah;Bbg;Vd;In;AsI;Pt;Ms;a9:;MOVW	R12, 132(RSP);MOVW	R20, 180(RSP);Aom;TBZ	$63, R10, aa;AsB;Qv;Al;Aj;Ak;Bgm;Bgj;Adt;Uv;AaE;Art;Bbg;MOVW	180(RSP), R20;AiG;Aa;aa:;MOVWU	R20, R6;BaZ;MOVD	R6, (R7)(R16);MOVW	(R7)(R13), R1;MOVD	R6, (R7)(R19);SUB	$1, R10, R6;Cl;Aal;Ll;Af;An;He;AaM;AkX;Aa;Ic;Fh;Ajz;Ty;AkZ;Ms;Aah;Vd;In;ab:;MOVD	(R7)(R17), R3;SUB	$56, R8, R4;Bm;MOVD	R3, (R7)(R4);SUB	$1, R10, R3;Bh;Aeo;ADD	$1160, R3, R1;SUB	$56, R8, R2;Af;An;Nz;Aa;Ay;Bn;Bd2;Do;Au;Bb;Ex;Dn;Wd;Ck;Ap;Gz;Cf;Uh;Bz;AjR;Bw;Aa;Dq;Aeo;ADD	$96, R3, R4;Bm;Db;Aja;CBNZW	R4, ac;ADD	$1292, R3, R7;Aw;BeJ;CBZW	R7, ak;ac:;Adp;MOVBU	(R2)(R6), R7;TBNZ	$0, R7, ad;Pq;ADD	$40, R6, R6;Ao;MOVHU	(R2)(R6), R6;Vr;Ld;ad:;Vr;SUB	$23, R7, R8;Ax;MOVBU	(R2)(R8), R6;ae:;MOVD	$65534, R8;SUB	R8, R6, R8;CBNZW	R8, af;MOVD	$1804800, R6;Ir;af:;Uk;Ug;MOVD	$1804801, R6;Ir;ag:;ADD	$1184, R3, R8;Ax;MOVW	(R2)(R8), R8;AkO;Be;MOVW	(R2)(R9), R9;ADD	$4, R8, R10;Az;MOVW	(R2)(R10), R10;Ao4;CMPW	R9, R6;Aa9;ADD	$56, R8, R8;Ax;MOVW	(R2)(R8), R8;ADD	R6<<2, R8, R6;Ao;Pq;Ir;ah:;Df;ai:;Ans;BiD;MOVW	R6, (R2)(R7);AaB;Bh1;Aks;Tr;Bje;Ao;MOVW	R4, (R2)(R6);Ce;Cu;ADD	$132, R3, R1;MOVD	$1024, R2;MOVD	$1783731, R3;Af;An;He;CALL Fn201(SB);Em;Aa;Db;At1;Px;Ce;Cu;Ag;Af;Dh;AxZ;Aa;Du;Pz;ADD	$1292, R6, R7;Aw;Ne;MOVW	(R5)(R7), R3;CBZW	R3, aj;Bdx;Ads;Bff;ADD	$1184, R6, R4;Bm;MOVW	(R5)(R4), R2;Akq;Bb;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p11·Fn262(SB);Em;Aa;Cr;Db;Adp;Pr;MOVW	R4, 120(RSP);Fx;Bb;MOVD	$1814457, R1;Af;Dh;Ax4;Bq;Dr;Ph;Ce;Vb;MOVD	$1814457, R1;Ci;Ds;Bf;MOVW	120(RSP), R4;Af;An;He;Aff;Em;Aa;Du;Ne;Pz;aj:;Gy;Mc;AmQ;ak:;Mf;Ko;Adr;MOVW	(R2)(R8), R9;Ac1;BLS	al;Pt;Ms;Il;Agg;Bgn;Po;MOVD	R2, R7;Gg;Fl;al:;Bgn;TBZ	$0, R1, an;Amb;MOVW	(R2)(R7), R2;MOVW	R2, 128(RSP);SUB	$1, R5, R7;Fo;Acq;Ts;MOVD	$94, R4;Id;Df;Af;An;He;Ag6;Aps;Aa;Og;Ne;Il;MOVW	(R7)(R9), R10;CBZW	R10, am;Yh;Bm;AgI;ADD	$12, R4, R4;Bm;Amw;MOVW	(R7)(R4), R2;Akq;Bb;At2;Ts;Af;An;Bp;CALL Fn261(SB);Aa;Og;Ne;Aiu;Jo;MOVW	R5, (R7)(R4);Il;am:;MOVW	(R7)(R9), R6;CBNZW	R6, a4;Pt;Ab4;Ms;Ew;an:;Ms;Agg;Eh;Cp;ao:;Ae;Ad;Ac;ap:;Ab;aq:;BgL;ADD	$8, R19, R1;Ie;Il;AaC;Aec;Uv;AaE;Aah;Vd;In;BdE;MOVW	196(RSP), R14;Pt;Ms;ar:;MOVW	R16, 164(RSP);Bg7;AsB;Aom;TBZ	$63, R10, as;AuU;Qv;Al;Aj;Ak;Pu;Ie;Pt;Adt;Ms;Il;AaC;Aec;Uv;BgS;AaE;AjG;Aah;AiG;Aa;as:;MOVW	(R7)(R17), R19;AoM;Dy;Bfx;SUB	R20<<3, R19, R19;ADD	R1, R19, R19;Cg;SUB	$32, R8, R20;Dy;MOVD	(R7)(R19), R19;MOVD	R19, (R7)(R20);TBZ	$0, R19, au;TBNZ	$3, R19, at;UBFX	$8, R19, $8, R3;Ll;Mz;at:;Ll;Mm;au:;ADD	$36, R19, R21;Dp;Ajn;ADD	$40, R19, R22;Dt;MOVHU	(R7)(R22), R3;CMPW	$0, R21;Alu;MOVD	$65535, R21;CMPW	R21, R3;Rt;ADD	$44, R19, R21;Dp;BkN;TBNZ	$2, R21, b4;av:;Akf;ADD	$1184, R21, R22;Dt;MOVW	64(R0), R23;SUB	$16, R23, R24;Anl;MOVW	R24, 64(R0);MOVD	$65533, R24;CMPW	R24, R3;BHI	b2;Bcq;MOVD	R20, 216(RSP);MOVW	R23, 152(RSP);BhV;ADD	$12, R22, R24;Fq;Ajo;MOVHU	R14, R14;CMPW	R24, R3;BLO	ay;ADD	$24, R22, R24;Fq;Ajo;CMPW	R24, R14;BLO	ax;ADD	$44, R22, R25;Ho;MOVW	(R7)(R25), R25;ADD	$48, R22, R22;Dt;Anl;SUB	R24, R14, R14;ADD	R14<<2, R22, R14;Cv;AtF;ADD	R14<<1, R25, R14;MOVWU	R14, R22;Blm;CBZW	R22, aw;MOVW	R3, 112(RSP);MOVW	R22, 148(RSP);ADD	$2, R14, R14;AsO;Lf;aw:;Lk;Oc;ax:;ADD	$40, R22, R24;Fq;Ajo;ADD	$4, R22, R22;Dt;Anl;MULW	R14, R22, R14;ADD	R14<<1, R24, R14;ADD	R3<<1, R14, R14;Cv;Blk;Oc;ay:;MOVW	R14, 108(RSP);SUB	$1, R10, R5;Cu;SUB	$12, R23, R4;AbZ;MOVD	R14, R2;Af;An;He;CALL Fn215(SB);Aa;Du;Ft;AvN;Aw;Ne;Tj;CBNZW	R7, az;Pu;Ie;AjE;Il;AaC;Aec;Uv;AaE;AjG;Aah;Al4;Ng;Akf;Bdu;Lk;Ab4;Ab2;Pt;Ms;Oc;az:;SUB	$12, R6, R9;Be;Aaw;ADD	R7<<3, R9, R7;SUB	$8, R7, R9;Be;AhZ;CBZW	R9, b0;Pu;Ie;AjE;Il;AaC;Aec;Uv;AaE;AjG;Aah;Al4;Ng;Akf;Bdu;Lk;Ab4;Ab2;Pt;Ms;Oc;b0:;SUB	$6, R7, R9;Be;Bjf;Aw;Ber;Ql;TBZ	$0, R7, b1;Km;Ml;b1:;Pu;Ie;AjE;AaC;Aec;Uv;AaE;AjG;Aah;Al4;Ng;Akf;Bdu;MOVD	R9, R14;Ab4;Ab2;Pt;Ms;Il;Oc;b2:;Lk;Oc;b3:;Lk;b4:;TBNZ	$0, R19, b5;Cg;MOVW	(R7)(R19), R21;Ahc;MOVW	R21, (R7)(R19);b5:;MOVW	R14, 196(RSP);Aj2;MOVW	(R7)(R13), R1;MOVD	(R7)(R20), R6;SUB	$40, R8, R9;Be;MOVD	R6, (R7)(R9);SUB	$1, R10, R6;Cl;SUB	$40, R8, R3;BeC;Aal;Af;An;He;AaM;AkX;Aa;Ic;Fh;MOVW	164(RSP), R8;Ty;CBNZW	R8, aq;Ie;Ms;Il;AaC;Aec;Uv;AaE;Aah;AgJ;Vd;In;MOVW	196(RSP), R14;Pt;If;b6:;MOVW	R23, 64(R0);MOVHU	R14, R14;Mm;b7:;MOVW	R24, 144(RSP);MOVW	R14, 104(RSP);Aom;TBZ	$63, R10, b8;Qv;Al;Aj;Ak;Pu;Ie;AtO;AjE;Pt;Adt;Ms;Il;AaC;Aec;Uv;MOVW	104(RSP), R14;AaE;AjG;Aah;Al4;Ng;Akf;MOVW	148(RSP), R22;MOVW	152(RSP), R23;MOVW	144(RSP), R24;AiG;Aa;b8:;ADD	$2, R14, R25;Ho;Bln;MOVD	R25, R26;CBZW	R26, b9;MOVW	R26, 140(RSP);BlD;MOVW	R25, 136(RSP);MOVD	ZR, R30;Qi;b9:;ADD	$4, R14, R14;ba:;Aot;CMPW	R24, R22;AcP;Lk;Oc;bb:;Aom;TBZ	$63, R10, bc;MOVW	R30, 184(RSP);Qv;Al;Aj;Ak;Pu;Ie;AtO;AjE;Pt;Adt;Ms;Il;AaC;Aec;Uv;MOVW	104(RSP), R14;AaE;AjG;Aah;Al4;Ng;Akf;MOVW	148(RSP), R22;MOVW	152(RSP), R23;MOVW	144(RSP), R24;MOVW	136(RSP), R25;MOVW	140(RSP), R26;MOVW	184(RSP), R30;AiG;Aa;bc:;ADD	R14, R30, R5;Acx;As;Bex;CMPW	R5, R3;BEQ	bd;ADD	$2, R30, R30;Aqd;Ae8;ADD	R26<<1, R14, R25;ADD	$4, R25, R14;Zo;bd:;MOVWU	R14, R22;MOVHU	(R7)(R22), R14;Oc

TEXT ·Fn257(SB), $208-24
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;BhW;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;AjO;SUB	$32, R7, R8;Vt;ADD	$4, R4, R8;Ax;AgH;CBZW	R9, a1;BiC;Atw;AxL;Bi7;Ca;Bi3;Az;Ace;Atw;Ew;a1:;Xv;Hm;a2:;TBNZ	$0, R11, a4;MOVW	R7, 100(RSP);ADD	$36, R11, R12;Bk;Re;CBZW	R12, a3;MOVD	R8, 168(RSP);ADD	$96, R1, R12;ADD	$1292, R1, R13;ADD	$1184, R1, R14;SUB	$16, R7, R15;ADD	$8, R4, R16;Bk;MOVD	R12, 160(RSP);Cb;MOVD	R13, 152(RSP);Cv;MOVD	R14, 144(RSP);Cw;MOVD	R15, 136(RSP);SUB	$16, R7, R17;BhC;ADD	$132, R1, R19;MOVW	R19, 124(RSP);MOVWU	R4, R20;MOVD	R20, 128(RSP);Da;MOVD	R16, 184(RSP);Ab7;Ig;a3:;Iz;Fl;a4:;Tr;Cu;Bt;a5:;TBZ	$0, R3, a4;a6:;AuI;AuN;Aki;BcS;Aq9;SUB	$24, R7, R4;Bm;MOVD	R3, (R6)(R4);Ag8;Bh;ADD	$1160, R1, R1;SUB	$24, R7, R2;Af;An;Nz;Bc;Br;Jo;Acx;As;Ark;Anm;Aj8;AbO;Hn;Aj8;TBZ	$0, R7, a7;Ae;Tk;Mr;Gc;a7:;MOVWU	R7, R1;MOVW	(R4)(R1), R2;Ahb;Yj;Ae;Tk;Mr;Gc;a8:;AfF;a9:;Ce;TBZ	$63, R5, aa;MOVW	R9, 120(RSP);AuZ;Bhe;MOVW	R11, 88(RSP);Bdp;Bd;Al;Aj;Ak;Ag;Aq;Bg;Al1;Tk;Adj;MOVW	120(RSP), R9;MOVW	116(RSP), R10;MOVW	88(RSP), R11;Ut;Bba;Ba7;Ba2;MOVD	184(RSP), R16;BfH;BfV;Ba1;Ajs;Fn;Aa;aa:;ADD	$42, R11, R22;Dt;As3;CMPW	R22, R3;AcE;MOVW	(R6)(R12), R10;CBNZW	R10, ab;MOVW	(R6)(R13), R10;CBZW	R10, ai;ab:;TBNZ	$0, R11, ac;ADD	$40, R11, R9;Be;Bev;Ip;ac:;UBFX	$8, R11, $8, R9;ad:;MOVHU	R9, R9;MOVD	$65534, R10;SUB	R10, R9, R11;CBNZW	R11, ae;MOVD	$1804800, R9;Kd;ae:;Rx;Pa;MOVD	$1804801, R9;Kd;af:;MOVW	(R6)(R14), R11;ADD	$8, R11, R21;Dp;Acf;ADD	$4, R11, R22;Dt;Ani;Axq;CMPW	R21, R9;Yy;ADD	$56, R11, R11;Ca;Ace;ADD	R9<<2, R11, R9;Be;Aay;Kd;ag:;Ha;ah:;MOVW	R9, (R6)(R15);AjO;MOVW	R7, 96(RSP);Bja;Vt;Bjf;Aw;MOVW	R17, (R6)(R7);Ce;Cu;AdE;MOVD	$1024, R2;MOVD	$1783303, R3;MOVD	R17, R4;Af;An;He;CALL Fn201(SB);Em;Aa;Db;AaI;Px;Ce;Cu;Ag;Af;Dh;AxZ;Aa;Ic;Db;AfX;Ajk;Ag;Aq;Bg;Tk;Adj;Ut;Bba;Ba7;Ba2;MOVD	184(RSP), R16;BfH;BfV;Ba1;ai:;MOVW	(R6)(R20), R10;ADD	R9<<4, R10, R11;SUB	$16, R11, R21;Dp;Acf;TBNZ	$0, R21, ak;ADD	$36, R21, R22;Dt;MOVW	(R6)(R22), R23;CBZW	R23, ak;SUB	$4, R11, R11;Ca;ADD	$1, R9, R24;MOVW	(R6)(R16), R25;Ace;Afq;Aba;ADD	R25, R25, R4;MOVD	·_consts+56(SB), R23;MOVW	(R6)(R23), R6;Ce;Cu;LDP	40(R0), (R5, R23);CMPW	R24, R4;CSINC	HI, R4, R9, R4;CMPW	$8, R4;AfM;CSEL	HI, R4, R9, R4;CMP	R23, R6;Wd;Lp;Es;MOVD	Ty5(SB), R6;Hw;Uh;MOVW	R21, 80(RSP);MOVD	R22, 176(RSP);AuO;Au3;Ai;LSL	$4, R4, R2;Qv;Ah;Bc;MOVD	32(R3), R6;By;Arp;Me;MOVW	R7, (R6)(R4);AfX;Ajk;MOVD	176(RSP), R8;MOVW	(R6)(R8), R23;ADD	$1, R9, R24;Ag;Aq;Bg;Tk;Adj;AjZ;Ut;Bba;Ba7;Ba2;MOVD	R4, R16;BfH;BfV;Ba1;MOVW	80(RSP), R21;AiG;Aa;aj:;MOVW	R24, (R6)(R8);MOVW	R10, (R6)(R20);SUB	R23<<3, R21, R21;Dp;MOVD	(R6)(R21), R21;AxL;ADD	$12, R10, R22;Dt;MOVW	R11, (R6)(R22);ADD	$8, R10, R11;Ca;MOVW	ZR, (R6)(R11);Az;MOVD	R21, (R6)(R10);AgH;ak:;CBZW	R9, al;MOVW	(R6)(R20), R10;AxL;Bi7;Ca;Bi3;Az;Ace;Atw;Jr;al:;Xv;Hm;am:;TBNZ	$0, R11, a6;ADD	$36, R11, R21;Dp;Acf;CBNZW	R21, a8;Jt;Fl;an:;BcH;Fl;ao:;Ee;Bo;Ad;Ac;ap:;MOVD	R23, R0;Ab;Fa

TEXT ·Fn259(SB), $128-28
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bx;Akx;AuH;Aei;Aek;Bo;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Eu;Aa;a0:;Og;Ag2;MOVW	(R7)(R8), R8;ADD	R2<<5, R8, R8;Vu;AvA;BdF;MOVWU	R3, R10;ADD	$40, R1, R11;Ca;MOVW	(R7)(R9), R12;AuR;MOVD	(R7)(R10), R10;ArY;MOVW	(R7)(R11), R13;CBNZW	R13, a1;AsU;Ajp;Co;Cl;Ff;Ed;BHS	ai;Ec;Ap;Fr;Cf;Ae3;Bz;MOVD	$164, R1;Bw;Ba;MOVD	32(R2), R7;Aij;Qb;Xn;At;Ew;a1:;Ag7;MOVW	R13, (R7)(R11);ADD	$36, R1, R11;Ca;AtE;ADD	R13<<2, R11, R11;Ca;AtE;a2:;AsA;AuN;AiX;MOVWU	R11, R4;MOVH	R5, (R7)(R4);ADD	$2, R11, R1;Ar;MOVD	$146, R3;Af;An;Bp;Wj;Yh;ADD	$152, R4, R5;As;Mn;BdP;ADD	$148, R4, R7;Aw;Ib;MOVW	R8, (R6)(R7);ADD	$160, R4, R7;Aw;MOVW	ZR, (R6)(R7);Tp;AkY;ADD	$12, R4, R0;Qc;MOVW	ZR, (R6)(R0);ADD	$4, R4, R0;Qc;MOVD	ZR, (R6)(R0);MOVD	96(RSP), R0;Apu;Bu;Gc;a3:;ADD	$31, R4, R1;Bj;MOVB	ZR, (R6)(R1);ADD	$29, R4, R1;Bj;MOVH	ZR, (R6)(R1);ADD	$28, R4, R1;Bj;MOVW	l3+20(FP), R2;MOVB	R2, (R6)(R1);ADD	$20, R4, R1;Bj;MOVD	96(RSP), R2;MOVD	R2, (R6)(R1);ADD	$16, R4, R1;Bj;MOVW	R0, (R6)(R1);ADD	$144, R4, R1;Bj;Jt;MOVH	R3, (R6)(R1);ADD	$4, R0, R1;Bj;MOVD	(R6)(R1), R1;ADD	$4, R4, R3;Bs;MOVD	R1, (R6)(R3);ADD	$12, R0, R1;Bj;Bfh;ADD	$12, R4, R8;Ax;MOVW	R1, (R6)(R8);ADD	$160, R0, R1;Bj;Bfh;MOVW	R1, (R6)(R7);ADD	$152, R0, R9;Be;Aay;MOVW	R9, (R6)(R5);ADD	$156, R0, R0;Qc;MOVW	(R6)(R0), R0;ADD	$156, R4, R5;As;BgZ;CBNZW	R2, a5;a4:;AjR;AkK;Bj;MOVW	R0, (R6)(R1);Kc;a5:;ADD	$152, R4, R10;TBZ	$0, R2, a6;Az;SBFX	$5, R2, $1, R11;BaJ;AND	R12, R11, R11;ADD	R9, R11, R9;MOVW	R9, (R6)(R10);UBFX	$48, R2, $8, R9;LSR	$56, R2, R10;UBFX	$40, R2, $4, R11;UBFX	$32, R2, $8, R12;ADD	R2>>56, R9, R9;Ig;a6:;ADD	$45, R2, R11;Ca;Bar;TBZ	$1, R11, a7;MOVD	$610, R11;Dd;a7:;ADD	$32, R2, R11;Ca;Ace;a8:;Biw;ADD	R9, R11, R14;Bhv;ADD	$12, R2, R13;Cb;Aax;ADD	$20, R2, R14;Cv;Ad0;ADD	$16, R2, R15;Cw;Aty;ADD	$4, R2, R16;Da;AgG;ADD	$8, R2, R17;Ef;MOVW	(R6)(R17), R17;ADD	$24, R2, R19;Cg;MOVW	(R6)(R19), R10;ADD	R14, R17, R11;ADD	R15, R16, R9;CMPW	$0, R14;CSEL	EQ, R13, ZR, R12;a9:;MOVW	(R6)(R3), R13;Axd;MOVW	R9, (R6)(R3);MOVW	(R6)(R8), R3;ADD	$8, R4, R8;Ax;AgH;ADD	R10, R12, R10;Axa;Be;ApO;Azr;ADD	R3, R10, R3;Bs;ORR	R3<<32, R9, R3;MOVD	R3, (R6)(R8);TBZ	$0, R2, aa;UBFX	$1, R2, $1, R2;ADD	R0, R2, R0;BgZ;Ip;aa:;ADD	$36, R2, R3;Bs;Acg;CBNZW	R3, ab;Fd;Eo;ab:;ADD	$56, R2, R8;Ax;Yb;ac:;ADD	$44, R2, R9;Be;Bev;ADD	$40, R2, R10;Az;Ags;Aw7;AND	$1, R9, R8;Aw7;MOVD	$65534, R8;Rz;CSET	EQ, R8;Aw7;BgZ;CBNZW	R3, ae;ad:;Bu;Iq;ae:;ADD	$60, R2, R0;Qc;MOVW	(R6)(R0), R0;af:;ADD	R1, R0, R0;MOVW	R0, (R6)(R7);ag:;MOVD	104(RSP), R0;MOVW	R4, (R6)(R0);MOVD	88(RSP), R0;AdR;MOVD	R0, 168(R1);Bt;ah:;Ae;Ad;Ac;ai:;Ab;Fa

TEXT ·Fn260(SB), $480-44
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bir;MOVW l6+32(FP), R7;MOVW l7+36(FP), R8;Xe;TBZ	$63, R9, a0;BhW;Io;Al;Aj;Ak;Ag;Aq;Dk;Mp;Aa;a0:;Og;AgQ;Avg;SUB	$144, R8, R10;MOVW	R10, 140(RSP);AuJ;SUB	$40, R8, R10;Az;MOVD	R10, 424(RSP);Kb;SUB	$28, R8, R11;SUB	$40, R8, R5;MOVW	R5, 332(RSP);ADD	$1156, R1, R8;Ax;MOVD	R8, 416(RSP);MOVW	(R7)(R8), R8;ADD	$4, R8, R12;Bk;Ajm;MOVW	R12, 292(RSP);BhT;AdM;Ta;Iy;Kk;Ab5;MOVD	$89, R4;Af;An;He;Ag6;Aps;Aa;Og;ArO;MOVW	(R7)(R8), R9;ADD	$4, R9, R10;Az;MOVD	168(R0), R11;MOVW	(R7)(R10), R10;Ayk;AsC;MOVW	R10, 288(RSP);MOVWU	R9, R4;AgI;ADD	$28, R4, R4;Id;Qv;AbE;a1:;MOVD	$10, R1;a2:;Anz;SUB	$24, R4, R5;As;MOVW	(R7)(R5), R6;CBZW	R6, a3;MOVD	R5, 408(RSP);MOVW	R1, 180(RSP);Mt;ADD	$1160, R9, R10;Bhi;ADD	$1212, R9, R2;AuW;Iz;Ra;Fl;a3:;AnZ;AiJ;MOVW	292(RSP), R1;CMPW	R1, R10;Zy;CSEL	HI, R1, R2, R0;MOVW R0, r0+40(FP);Bt;a4:;Ie;ArO;AnR;AiH;Te;Gk;AdJ;Qx;MOVW	180(RSP), R1;Anz;MOVD	408(RSP), R5;Mt;a5:;Bh1;Bhq;MOVW	R3, 120(RSP);Aes;TBZ	$63, R11, a6;AsC;Ta;Al;Aj;Ak;MOVW	180(RSP), R1;Ie;BfT;Anz;MOVD	408(RSP), R5;At1;ArR;ArO;Mt;AnR;Op;Xn;Aa;a6:;SUB	$28, R4, R13;Cb;MOVW	(R7)(R13), R14;ADD	R3<<4, R14, R15;ADD	$4, R15, R16;Da;MOVWU	R15, R17;ADD	$12, R15, R19;Cg;Bfw;MOVW	R19, 88(RSP);SUB	R12, R19, R20;MOVW	R20, 128(RSP);Ank;MOVW	(R7)(R17), R17;CMPW	R20, R1;BLO	a8;MOVD	R13, 400(RSP);ADD	$8, R15, R3;Bs;Ajp;SUB	$32, R4, R5;As;MOVW	R3, (R7)(R5);SUB	$36, R4, R3;Bs;MOVW	R16, (R7)(R3);MOVD	424(RSP), R3;MOVW	R17, (R7)(R3);SUB	$1, R11, R3;Bh;MOVW	332(RSP), R1;Af;An;CALL Fn338(SB);Aa;Ay;Bn;Fp;ADD	$1184, R5, R5;As;MOVD	R5, 392(RSP);Nq;Dz;Bh;Aaz;SUB	$48, R3, R1;MOVW	R1, 328(RSP);Hc;MOVW	332(RSP), R3;MOVW	l5+28(FP), R4;Af;An;He;AaM;Apq;BfT;ADD	$1, R3, R4;Aa;Du;Bx;BfW;Aqf;BHI	a7;Ady;Acs;Gk;En;AmM;AtY;Pc;a7:;MOVD	400(RSP), R8;On;ADD	R4<<4, R9, R9;Awd;Az;Ats;MOVW	88(RSP), R11;Ay4;BEQ	ax;Ady;Agb;Gk;En;AmM;AtY;Pc;a8:;MOVW	R14, 176(RSP);MOVW	R16, 280(RSP);MOVW	R17, 312(RSP);MOVW	(R7)(R8), R4;BhU;Acv;MOVD	R5, 400(RSP);MOVW	(R7)(R5), R5;AwP;Ao;MOVW	(R7)(R6), R3;BiT;Cl;ADD	R20<<5, R5, R1;Awv;Af;An;Bp;Apo;Aa;Cr;Ack;Acx;As;Hb;Ajx;MVN	R7, R8;Acz;Ne;AqA;CBZW	R3, a9;MOVD	R4, 464(RSP);MOVD	R8, 336(RSP);MOVD	R5, 392(RSP);BbG;Om;AxG;AoG;Af;An;Bp;Hq;Aa;MOVD	464(RSP), R4;MOVD	392(RSP), R5;MOVD	336(RSP), R8;a9:;Hb;Co;Aj7;MOVW	280(RSP), R1;CBZW	R1, ad;Aaz;SUB	$136, R3, R5;As;MOVD	R5, 400(RSP);SUB	$136, R3, R2;MOVW	R2, 328(RSP);MOVW	312(RSP), R6;Sb;aa:;MOVW	276(RSP), R7;ADD	$8, R7, R6;MOVW	328(RSP), R2;Ab1;Ey;Bd;Aaz;BbG;ab:;MOVW	R1, 172(RSP);MOVW	R6, 276(RSP);BiZ;TBZ	$63, R7, ac;MOVD	R4, 432(RSP);Gh;Al;Aj;Ak;MOVW	328(RSP), R2;MOVD	432(RSP), R4;BbG;MOVW	276(RSP), R6;Pm;Aa;ac:;MOVWU	R6, R3;MOVD	(R4)(R3), R3;MOVD	R3, (R4)(R5);SUB	$1, R7, R3;Bh;Pv;Af;An;Nz;Aa;Ay;Bn;MOVW	172(RSP), R5;Ce;CBNZW	R5, aa;Ab1;Ey;ad:;MOVW	312(RSP), R1;CBZW	R1, ae;AmZ;Agy;Akq;Bb;Ex;Dn;BHS	av;Ck;Ap;Hl;Ct;Ze;Bz;Bw;Aa;Cr;Ne;ae:;AtX;Av6;Ye;Ko;Aju;CMPW	R6, R9;BHI	af;Acu;Pp;Hs;af:;MOVW	R7, 272(RSP);Acu;AjI;AjW;Kd;ag:;Jw;AiI;AjU;ah:;MOVW	R5, 232(RSP);MOVW	R6, 84(RSP);AvJ;TBZ	$63, R1, ai;MOVD	R4, 456(RSP);Al;Aj;Ak;MOVD	456(RSP), R4;Bgy;Acr;AnH;Aju;Acu;AjI;AjW;Bi;Aa;ai:;MOVD	R1, 384(RSP);ADD	$96, R10, R8;Ax;Th;CBNZW	R8, aj;ADD	$1292, R10, R8;Ax;Th;CBZW	R8, ak;aj:;ADD	$132, R10, R1;MOVD	$1782179, R2;MOVD	$39, R3;Af;An;Bp;Hq;MOVD	384(RSP), R4;Au;Aa;Bb;Ag;Af;Dh;AxZ;Aa;Cr;Ki;Bgy;Acr;AnH;Aju;Acu;AjI;AjW;ak:;ADD	R6<<4, R11, R8;ADD	$12, R8, R13;Cb;Acd;AhK;Abh;BiF;AkI;Ax;AgA;Th;CBZW	R8, ao;MOVW	R5, 268(RSP);Bf4;Aki;MOVD	R3, 400(RSP);Bde;Jr;al:;MOVW	264(RSP), R14;ADD	$8, R14, R14;Bf4;Acr;AnH;Aju;Acu;AjI;AjW;MOVW	268(RSP), R13;Av;Ey;Nl;MOVD	400(RSP), R3;Ar5;am:;MOVW	R8, 228(RSP);MOVW	R5, 264(RSP);Fu;TBZ	$63, R1, an;MOVD	R4, 432(RSP);Al;Aj;Ak;Bf4;MOVD	400(RSP), R3;MOVD	432(RSP), R4;MOVW	264(RSP), R5;Bi;Aa;an:;As;AlQ;MOVD	R5, (R4)(R3);Ln;Bh;Pv;Af;An;Nz;Aa;Ay;Bn;MOVW	228(RSP), R5;Ce;CBNZW	R5, al;Rj;Acr;AnH;Aju;Acu;AjI;AjW;Av;Ey;ao:;CBZW	R5, ap;AmZ;Agy;Vz;Bb;Aqs;Hg;AcI;Ck;Ap;Gz;Cf;Abj;Bz;Bd;Bw;Aa;Cr;Ki;Acr;AnH;Aju;Acu;AjI;AjW;ap:;ADD	$1, R6, R5;CMPW	R5, R9;Ug;Sc;aq:;Ov;CMPW	R5, R9;BHI	a4;BbI;Agx;Ow;Cd;MOVW	(R4)(R2), R10;Anz;AiH;Cp;ar:;Mr;Hs;as:;Ae;Ad;Ac;at:;Ab;au:;Ae;Av;Ad;Ac;av:;Ab;aw:;MOVD	R10, R8;Kk;Eq;Po;MOVD	R11, R9;MOVD	R13, R11;ax:;MOVW	R4, 304(RSP);Mg;TBZ	$63, R1, ay;MOVW	R9, 308(RSP);MOVD	R5, 432(RSP);Al;Aj;Ak;BbJ;AnI;Bi;Aa;ay:;MOVWU	R9, R3;Ky;MOVW	R3, 300(RSP);ADD	$4, R9, R4;Bm;AdY;MOVW	R4, 260(RSP);ADD	$8, R9, R6;Ao;AdZ;AaA;SUB	$52, R7, R8;Ax;MOVW	R6, (R5)(R8);SUB	$60, R7, R6;Ao;MOVD	R6, 376(RSP);Aol;SUB	$60, R7, R1;MOVW	R1, 324(RSP);Mt;ADD	$1224, R9, R2;SUB	$48, R7, R10;Az;MOVD	R10, 368(RSP);SUB	$16, R7, R10;Az;MOVD	R10, 360(RSP);ADD	$1236, R9, R9;Be;MOVD	R9, 352(RSP);SUB	$56, R7, R7;Aw;MOVD	R7, 344(RSP);MOVW	R4, (R5)(R7);MOVW	R3, (R5)(R6);Agl;Af;An;CALL Fn338(SB);Aa;Ay;ArK;MOVD	(R3)(R4), R5;Pz;ADD	$1244, R6, R7;Aw;Ne;BbC;MOVD	R5, (R3)(R9);Af7;Nq;BeN;ArJ;MOVW	(R3)(R11), R1;BbD;MOVW	(R3)(R12), R2;Aqg;BHS	b1;MOVW	R2, 164(RSP);Aj5;MOVD	R7, 376(RSP);LSL	$3, R5, R10;MOVW	R10, 256(RSP);CBNZW	R1, az;BdW;Ata;Ty;Agl;Bkj;Ahz;BHS	cr;ADD	R3<<4, R8, R3;Ap;Fr;Cf;BNE	cq;Bz;Qv;Bw;Ba;Cn;Cy;Hz;az:;AsV;Ata;Ty;Agl;Bkj;Ahz;BHS	cp;ADD	R3<<4, R8, R3;Ap;MOVD	Ty5(SB), R8;Hg;BNE	co;Ai;Qw;Ah;Bc;Br;By;Cq;Bv;Cc;b0:;MOVD	376(RSP), R6;AaG;Nt;MOVW	164(RSP), R2;AdK;Pz;BbC;ArJ;MOVW	256(RSP), R10;Bi;Ab1;Aa;ArK;Wr;b1:;LSL	$3, R5, R10;b2:;ADD	$1240, R6, R7;Aw;BhX;CBZW	R10, b3;MOVD	R3, 432(RSP);MOVD	R8, 384(RSP);MOVW	R1, 252(RSP);Ar0;Af;An;Bp;Hq;Aa;MOVW	252(RSP), R1;MOVD	432(RSP), R3;ArK;Pz;MOVD	384(RSP), R8;BbC;ArJ;b3:;MOVW	R1, (R3)(R11);MOVBU	(R3)(R9), R7;TBNZ	$0, R7, b4;BeP;ADD	$40, R7, R7;Aw;MOVHU	(R3)(R7), R2;AaA;Lv;b4:;AaA;SUB	$15, R7, R10;Az;MOVBU	(R3)(R10), R2;b5:;MOVD	392(RSP), R9;MOVW	(R3)(R9), R5;Ty;Agl;SUB	$8, R7, R1;ADD	$1236, R6, R3;Ll;Af;An;He;AaM;Apq;Aa;Ic;Fh;MOVD	360(RSP), R8;BaW;MOVW	144(RSP), R9;SUB	$88, R9, R10;Az;MOVD	R8, (R6)(R10);SUB	$8, R9, R8;Ax;BaW;SUB	$96, R9, R10;Az;MOVD	R8, (R6)(R10);Rr;Cl;SUB	$88, R9, R2;SUB	$96, R9, R3;Ag;Af;An;Bp;CALL Fn350(SB);Em;AsR;MOVD	32(R6), R7;MOVD	168(R6), R8;Ax9;Mt;ADD	$1228, R9, R10;Az;MOVW	ZR, (R7)(R10);MOVW	260(RSP), R0;CBZW	R0, ck;MOVW	144(RSP), R5;SUB	$104, R5, R10;Az;MOVD	R10, 376(RSP);SUB	$104, R5, R2;MOVW	R2, 324(RSP);MOVW	300(RSP), R1;JMP	ci;b6:;MOVW	64(R6), R3;SUB	$16, R3, R4;MOVW	R4, 64(R6);Gv;ADD	$1216, R4, R5;As;MOVD	R5, 376(RSP);MOVW	(R7)(R5), R9;CBZW	R9, ba;MOVW	R3, 168(RSP);SUB	$8, R3, R9;Aut;MOVWU	R10, R11;MOVD	R11, 360(RSP);Be;MOVD	R9, 352(RSP);SUB	$8, R3, R2;MOVW	R2, 320(RSP);Bu;Cm;Lw;b7:;MOVW	216(RSP), R12;ADD	$8, R12, R12;MOVW	320(RSP), R2;Eu;MOVD	352(RSP), R9;Aut;MOVD	360(RSP), R11;Ai1;Mq;Bca;Av;MOVW	168(RSP), R3;Gv;b8:;MOVW	R1, 224(RSP);MOVW	R0, 216(RSP);Ty;TBZ	$63, R8, b9;AsC;Tb;Pp;Al;Aj;Ak;MOVW	320(RSP), R2;AsR;ArR;MOVD	352(RSP), R9;MOVD	360(RSP), R11;Aak;MOVW	216(RSP), R0;b9:;MOVW	(R7)(R11), R3;ADD	R0, R3, R3;Bs;Ara;MOVD	R3, (R7)(R9);BiY;BcR;Tb;Pv;Af;An;Nz;Aa;Ay;MOVW	224(RSP), R4;Ahd;MOVD	376(RSP), R5;Kx;Fh;Alq;BHI	b7;Eu;Ai1;Mq;MOVW	168(RSP), R3;ba:;MOVW	ZR, (R7)(R5);MOVW	R3, 64(R6);MOVD	368(RSP), R3;Ara;Anz;SUB	$72, R4, R5;As;MOVD	R3, (R7)(R5);SUB	$112, R4, R5;As;MOVD	R3, (R7)(R5);BiY;BcR;SUB	$112, R4, R2;Tb;Pv;Af;An;Nz;Aa;Ay;Bn;Fp;ADD	$1224, R5, R6;Ao;Xy;ADD	$1212, R5, R8;Ax;BeO;Avh;Bh4;MOVD	376(RSP), R6;MOVD	(R3)(R6), R7;ADD	$1228, R5, R5;As;MOVD	(R3)(R5), R8;MOVD	R8, (R3)(R6);MOVD	R7, (R3)(R5);MOVD	392(RSP), R5;Nq;Dz;Bh;MOVW	328(RSP), R1;Hc;MOVW	324(RSP), R3;MOVW	l5+28(FP), R4;Af;An;He;AaM;Apq;Aa;Ay;Bn;bb:;MOVW	304(RSP), R6;Ahe;Ady;BeO;Ac1;BLS	bc;MOVD	400(RSP), R10;Am7;ADD	R7<<4, R11, R11;ADD	$12, R11, R12;Bk;MOVW	(R3)(R12), R12;Acs;Aln;AeL;Pc;bc:;Acs;bd:;Au9;Bim;Af9;BeN;Az;As8;Oq;ADD	R2<<5, R10, R10;Az;As8;Az;MOVHU	(R3)(R10), R10;MOVW	64(R0), R11;Bi8;MOVD	392(RSP), R14;MOVW	(R3)(R14), R1;MOVW	R12, 64(R0);Akg;MOVD	$65533, R14;CMPW	R14, R12;BHI	bj;AuI;MOVW	R11, 132(RSP);ADD	$12, R1, R14;Cv;Am9;CMPW	R14, R12;BLO	bg;ADD	$24, R1, R14;Cv;Am9;Aza;BLO	bf;ADD	$44, R1, R15;Cw;Atb;ADD	$48, R1, R16;Da;MOVW	(R3)(R16), R16;SUB	R14, R10, R14;ADD	R14<<2, R16, R14;Cv;Am9;ADD	R14<<1, R15, R14;Avu;MOVHU	(R3)(R15), R15;CBZW	R15, be;MOVD	R3, 448(RSP);MOVW	R15, 248(RSP);ADD	$2, R14, R14;Ai3;JMP	c9;be:;Lk;Na;bf:;ADD	$40, R1, R14;Cv;Am9;ADD	$4, R1, R15;Cw;Atb;MULW	R10, R15, R15;ADD	R15<<1, R14, R14;ADD	R12<<1, R14, R14;Cv;MOVHU	(R3)(R14), R14;Na;bg:;SUB	$1, R4, R5;Cu;SUB	$12, R11, R4;Qw;AiL;Af;An;He;CALL Fn215(SB);Aa;Du;MOVW	132(RSP), R6;AvN;Aw;Ne;Tj;CBNZW	R7, bh;Oq;Af9;Km;Yc;Agi;Akg;Acs;Lk;Ve;Gk;Aci;Ady;Na;bh:;SUB	$12, R6, R9;Be;Aaw;ADD	R7<<3, R9, R7;SUB	$8, R7, R9;Be;AhZ;CBZW	R9, bi;Oq;Af9;Km;Yc;Agi;Akg;Acs;Lk;Ve;Gk;Aci;Ady;Na;bi:;SUB	$6, R7, R9;Be;Ber;Bjf;Aw;Ql;AND	$1, R7, R7;ApQ;Anm;CSEL	NE, R7, R9, R9;Oq;Af9;Yc;Agi;Akg;Acs;MOVD	R9, R14;Ve;Gk;Aci;Ady;Km;Na;bj:;Lk;bk:;MOVW	R11, 64(R0);BeC;MOVW	l7+36(FP), R1;CBNZW	R1, bl;AjD;Lx;bl:;CMPW	R10, R5;BEQ	bm;AjD;Lx;bm:;AjD;SUB	$48, R11, R14;Cv;Am9;ADD	$44, R14, R14;Cv;MOVHU	(R3)(R14), R15;ORR	$4, R15, R15;MOVH	R15, (R3)(R14);bn:;SUB	$48, R11, R14;Cv;MOVW	(R3)(R14), R15;MOVW	l6+32(FP), R16;CBZW	R16, bo;BgB;JMP	bq;bo:;Mx;BLS	bp;BgB;JMP	bq;bp:;BgB;CMPW	$2, R17;BLO	br;bq:;ADD	$44, R15, R19;Cg;MOVHU	(R3)(R19), R20;ORR	$24, R20, R20;MOVH	R20, (R3)(R19);MOVD	$65535, R10;br:;MOVW	R5, 204(RSP);ADD	$60, R15, R6;Ao;MOVW	(R3)(R6), R8;MOVW	l4+24(FP), R9;Ape;MOVW	R8, (R3)(R6);ADD	$42, R15, R6;Ao;MOVH	R10, (R3)(R6);MOVD	(R3)(R14), R6;SUB	$80, R11, R8;Ax;MOVD	R6, (R3)(R8);MOVW	(R3)(R7), R1;SUB	$120, R11, R7;Aw;Bdi;SUB	$1, R4, R6;Cl;SUB	$120, R11, R3;Ll;Af;An;He;AaM;AkX;Aa;Ic;La;ADD	$1216, R7, R8;Ax;Xe;MOVW	(R6)(R8), R10;CBZW	R10, bv;MOVD	R8, 400(RSP);ADD	$1212, R7, R10;AjD;SUB	$128, R11, R12;Az;MOVD	R10, 392(RSP);Bk;MOVD	R12, 376(RSP);SUB	$128, R11, R3;MOVW	R3, 328(RSP);Cm;Ar;JMP	bt;bs:;MOVW	200(RSP), R13;ADD	$8, R13, R1;MOVW	328(RSP), R3;AjD;BbD;Amp;Jx;La;ArN;bt:;BhG;MOVW	R1, 200(RSP);Kb;TBZ	$63, R9, bu;MOVD	R6, 432(RSP);Io;Al;Aj;Ak;MOVW	200(RSP), R1;MOVW	328(RSP), R3;MOVD	432(RSP), R6;ArN;BbD;Mp;Aa;bu:;Af9;Rf;MOVW	(R6)(R10), R8;ADD	R1, R8, R8;Ax;BaW;MOVD	R8, (R6)(R12);Akr;Cl;Gh;Oq;Ll;MOVW	204(RSP), R5;Af;An;He;AaM;AkX;Aa;Ic;MOVW	160(RSP), R7;Ko;MOVD	400(RSP), R8;AgH;Aii;Ac1;BHI	bs;La;Amp;bv:;Ans;AjX;Alr;BNE	bw;Vd;Ajq;Io;Qx;En;Km;Hs;bw:;Ar;Jo;At4;Qk;bx:;MOVD	R1, R9;Ab5;by:;MOVW	R2, 72(RSP);SUB	$1, R9, R1;TBZ	$63, R1, bz;MOVD	R6, 440(RSP);Al;Aj;Ak;MOVW	72(RSP), R2;At4;Ans;Jo;AiD;La;Bi;Aa;bz:;CMPW	R2, R5;BEQ	c6;MOVD	416(RSP), R4;Ach;MOVW	R4, 296(RSP);AnJ;Au6;SUB	$16, R5, R5;MOVW	R5, 316(RSP);AgY;Tx;Cu;Av;Af;An;Bp;CALL Fn336(SB);Em;Dr;Jv;Nf;CBZW	R0, c5;MOVW	R0, 156(RSP);BgC;AaN;Tj;Oq;ADD	R2<<5, R7, R8;Ax;On;ADD	$144, R9, R10;Az;Am2;Vs;ADD	R11<<5, R7, R7;CBZW	R10, c3;MOVW	R7, 196(RSP);MOVD	R8, 400(RSP);ADD	$52, R1, R10;MOVW	136(RSP), R12;Bjl;Az;MOVD	R10, 392(RSP);MOVWU	R7, R14;MOVD	R14, 376(RSP);Cb;MOVD	R13, 368(RSP);BgD;MOVWU	R15, R16;MOVD	R16, 360(RSP);MOVD	$16, R3;Tf;JMP	c1;c0:;MOVW	192(RSP), R19;ADD	$16, R19, R3;Bga;BgC;Oq;AmK;ArN;Vs;MOVW	136(RSP), R12;MOVD	368(RSP), R13;MOVD	376(RSP), R14;BgD;MOVD	360(RSP), R16;Te;AmM;MOVD	R5, R17;Bgo;Eb;Dr;c1:;MOVW	R17, 148(RSP);MOVW	R3, 192(RSP);Co;TBZ	$63, R6, c2;Avj;MOVD	R5, 432(RSP);Bf;Bo;Al;Aj;Ak;Bgm;Dr;BbJ;Aeb;ArN;MOVD	368(RSP), R13;MOVD	376(RSP), R14;BgD;MOVD	360(RSP), R16;Eu;c2:;MOVW	(R5)(R10), R7;MOVW	(R5)(R14), R1;ADD	R3, R9, R8;AkO;Be;MOVD	(R5)(R9), R9;MOVD	R9, (R5)(R13);Ax;AfP;MOVD	R8, (R5)(R16);Jc;Vb;Bf;Aal;Nm;Af;An;Bp;Ax6;Aa;Cr;MOVW	148(RSP), R5;Ov;MOVD	400(RSP), R6;Tg;ADD	$144, R7, R8;Ax;Am1;Xe;Zn;BHI	c0;Bga;BgC;Oq;Bgo;Vs;Eb;Te;Dr;c3:;MOVWU	R7, R3;Ky;Aoi;Ai9;CBNZW	R8, c4;ADD	$156, R3, R3;Bs;Ky;ADD	$8, R7, R7;Aw;MOVW	R3, (R5)(R7);c4:;AaP;AiS;Bf;Af;An;CALL Fn266(SB);Aa;Du;Bx;Bga;Dr;c5:;AjA;MOVW	R7, 64(R4);CBNZW	R0, c7;Bf;MOVW	72(RSP), R2;At4;Ans;La;Bo;Jw;Jo;c6:;ADD	$1, R2, R8;Aqj;BNE	bx;Vd;Km;Ajq;Qx;En;Hs;c7:;Ad8;ADD	$1, R8, R7;Bf;Acu;Km;Bo;Cc;Ajq;Hs;c8:;Ix;c9:;MOVW	R16, 244(RSP);MOVW	R14, 76(RSP);Yn;TBZ	$63, R1, ca;Al;Aj;Ak;Oq;MOVD	448(RSP), R3;Aci;Af9;Ady;Km;Yc;MOVW	132(RSP), R11;Akg;Acs;MOVW	76(RSP), R14;MOVW	248(RSP), R15;MOVW	244(RSP), R16;Bi;Aa;ca:;ADD	$2, R14, R17;Ef;MOVHU	(R3)(R17), R17;AiO;CBZW	R19, cb;MOVW	R19, 240(RSP);UBFIZ	$1, R17, $16, R17;MOVW	R17, 236(RSP);Ll;AbC;cb:;ADD	$4, R14, R14;cc:;Av2;CMPW	R16, R15;BNE	c8;Lk;Ix;Na;cd:;MOVD	R20, R4;ce:;Fu;TBZ	$63, R1, cf;MOVW	R4, 208(RSP);Al;Aj;Ak;Oq;MOVD	448(RSP), R3;MOVW	208(RSP), R4;Aci;Af9;Ady;Km;Yc;MOVW	132(RSP), R11;Akg;Acs;MOVW	76(RSP), R14;MOVW	248(RSP), R15;MOVW	244(RSP), R16;MOVW	236(RSP), R17;MOVW	240(RSP), R19;Bi;Aa;cf:;ADD	R14, R4, R20;ADD	$4, R20, R20;Dy;MOVHU	(R3)(R20), R20;CMPW	R20, R12;BEQ	cg;ADD	$2, R4, R20;CMPW	R20, R17;BNE	cd;ADD	R19<<1, R14, R17;ADD	$4, R17, R14;JMP	cc;cg:;Avu;MOVHU	(R3)(R15), R14;Ix;Na;ch:;MOVW	212(RSP), R11;ADD	$8, R11, R1;MOVW	324(RSP), R2;Eu;Mt;MOVD	376(RSP), R10;Ab1;Mq;Ee;MOVW	144(RSP), R5;ci:;MOVW	R0, 220(RSP);MOVW	R1, 212(RSP);BiY;TBZ	$63, R3, cj;AsC;Tb;De;Al;Aj;Ak;MOVW	212(RSP), R1;MOVW	324(RSP), R2;AsR;ArR;MOVD	376(RSP), R10;Ds;cj:;Bit;AlR;BcV;Ch;BcR;Tb;Pv;Af;An;Nz;Aa;Ay;Bn;MOVW	220(RSP), R5;Ce;CBNZW	R5, ch;Eu;Mt;Ab1;Mq;ck:;MOVW	300(RSP), R0;CBNZW	R0, cl;Tb;Nm;Ve;Qi;cl:;AmZ;Ajp;Akq;MOVD	R4, 168(R6);LDP	40(R6), (R4, R5);Dn;BHS	cn;Ck;Ap;Gz;Cf;BNE	cm;Bz;Bi;Tb;Bw;Aa;Ay;Bn;Qi;cm:;Ae;Ad;Ac;cn:;Ab;co:;Ae;Pp;Ad;Ac;cp:;Ab;cq:;Ae;Ad;Ac;cr:;Ab;cs:;ADD	$32, R4, R4;Agi;AmS;ct:;BiT;TBZ	$63, R6, cu;MOVW	R10, 184(RSP);MOVW	R5, 188(RSP);MOVW	R4, 284(RSP);Bo;Al;Aj;Ak;MOVW	288(RSP), R1;MOVW	284(RSP), R4;Bgj;ArR;ArO;MOVW	184(RSP), R10;Eu;Aa;cu:;MOVWU	R4, R9;MOVW	(R7)(R9), R9;Afl;CSET	EQ, R9;ADD	R5, R9, R5;SUB	$1, R10, R9;CBNZW	R9, cs;ADD	$10, R5, R4;AdA;Agi;Av;Ew

TEXT ·Fn263(SB), $256-20
Dl;Dj;Dm;Dw;Ep;Bx;Akx;Aek;Bo;Al;Aj;Ak;Ag;Aq;Bg;Eu;Aa;a0:;Og;AgQ;Big;Bjq;MOVW	R9, 144(RSP);Akb;MOVWU	R3, R9;MOVD	(R7)(R9), R9;SUB	$56, R8, R10;Az;Co;SUB	$56, R8, R3;ADD	$1156, R1, R8;Ax;BdB;MOVW	(R7)(R8), R1;MOVD	R9, (R7)(R10);Cl;Ll;Ia;Af;An;He;AaM;AkX;Aa;Ic;Fh;Adr;MOVW	(R6)(R8), R2;Rr;Cl;MOVW	148(RSP), R6;Bi5;Ts;MOVD	$90, R4;Id;Df;Af;An;He;Ag6;Aps;Aa;Ic;Lm;Aop;Ax;Xe;MOVW	(R6)(R8), R10;Ayk;MOVD	R8, 224(RSP);Ag;ADD	$1204, R1, R10;Bhb;ADD	$1160, R1, R11;MOVW	R11, 96(RSP);Ar;Gc;a1:;Arv;Ach;MOVW	R4, 140(RSP);SUB	$12, R7, R5;As;Ad1;ADD	$12, R5, R5;As;Ad1;MOVW	R5, 152(RSP);BiD;Bdx;Rf;ADD	$52, R4, R8;Ax;MOVW	(R6)(R8), R3;Akr;Cl;ADD	R5<<5, R7, R1;Awv;Af;An;Bp;Apo;Aa;Cr;MOVW	140(RSP), R5;Acx;As;Hb;AnA;MVN	R7, R8;Acz;Ne;AqA;CBZW	R3, a2;AiT;MOVD	R8, 160(RSP);Asq;Pk;Om;AxG;AoG;Af;An;Bp;Hq;Aa;Ads;Al8;Ari;a2:;BeY;Fu;MOVW	R1, (R4)(R5);MOVD	232(RSP), R1;Anc;Bj;Anc;Aq;ADD	R2<<5, R1, R1;ADD	$28, R1, R1;Bj;Ah4;Yj;MOVW	148(RSP), R1;MOVW	R1, 64(R0);Agl;Bt;a3:;Bcd;a4:;AuW;Asz;Kb;TBZ	$63, R9, a5;Io;Al;Aj;Ak;Ag;Ie;Kj;Lm;Xi;Rg;AaH;Mp;Aa;a5:;SUB	$12, R7, R12;Bk;Re;ADD	R2<<4, R12, R12;Biz;MOVD	(R6)(R13), R13;SUB	$24, R7, R14;Cv;MOVD	R13, (R6)(R14);ADD	$8, R12, R12;Bk;Re;SUB	$16, R7, R13;Cb;MOVW	R12, (R6)(R13);SUB	$32, R7, R12;Bk;Bb8;MOVD	ZR, (R6)(R12);SUB	$20, R7, R15;Cw;Bfl;CBNZW	R16, a6;Iz;Hh;a6:;Bci;MOVD	R13, 200(RSP);MOVD	R15, 192(RSP);MOVW	R16, 136(RSP);LSL	$3, R16, R17;SUB	$40, R7, R19;MOVW	(R6)(R14), R20;MOVW	R20, 88(RSP);SUB	$8, R17, R17;Ab7;SUB	R16, R21, R22;Cg;MOVD	R19, 184(RSP);Dd;a7:;SUB	$8, R17, R17;a8:;MOVW	R22, 128(RSP);MOVW	R17, 132(RSP);Kb;TBZ	$63, R9, a9;Io;Al;Aj;Ak;Ag;Ie;Kj;Lm;Xi;Rg;AaH;Pj;Bbe;AbR;Aio;Bf0;At8;Aim;MOVW	88(RSP), R20;Ab7;BfX;Mp;Aa;a9:;ADD	R17, R20, R23;Fk;MOVD	(R6)(R23), R23;MOVD	R23, (R6)(R19);TBNZ	$0, R23, aa;ADD	$44, R23, R24;Fq;MOVBU	(R6)(R24), R24;TBNZ	$2, R24, ab;Eo;aa:;TBZ	$3, R23, af;ab:;ADD	$1, R22, R22;CBNZW	R22, a7;Ld;ac:;ADD	$36, R23, R24;Fq;Bfr;SUB	R24<<3, R23, R23;CBZW	R24, ad;MOVW	R24, 112(RSP);MOVW	R23, 84(RSP);MOVD	R24, R3;MOVD	R23, R4;Ii;ad:;Jt;Kc;ae:;Iz;Hh;af:;MOVD	ZR, R23;Jt;ag:;MOVW	R21, 120(RSP);MOVW	R23, 108(RSP);MOVW	R3, 76(RSP);ADD	R16, R21, R24;SUB	$1, R24, R24;MOVW	R24, 104(RSP);MOVW	(R6)(R13), R25;Afq;Aba;Bhz;LSL	$3, R24, R4;CBNZW	R20, ah;BdX;Ad1;Akr;Cl;Wu;Zi;Abc;Yt;Es;Xs;Hw;Abk;Bz;Av;Bw;Ba;Cn;Cy;Ir;ah:;BkW;Ad1;Akr;Cl;Wu;Zi;AcJ;Yt;Es;MOVD	Ty5(SB), R6;Hw;Zd;Ai;MOVD	R20, R1;Gg;Ah;Bc;Br;By;Cq;Bv;Cc;ai:;Adn;MOVW	104(RSP), R8;An5;Ag;Ie;Lm;Xi;Rg;AaH;Pj;AbR;Aio;MOVW	124(RSP), R16;At8;Aim;MOVW	120(RSP), R21;BfX;MOVW	108(RSP), R23;AtL;Im;MOVD	R0, R20;Aap;Aa;BgO;aj:;BdI;AuY;Asz;Oj;SUB	R22, R13, R25;CMPW	R25, R16;BLS	ak;Axi;LSL	$3, R16, R16;CBZW	R16, ak;SUB	R22, R21, R4;ADD	R4<<3, R20, R4;SUB	$8, R4, R1;ADD	R20, R17, R4;ADD	$8, R4, R2;MOVD	R16, R3;Af;An;Bp;Hq;Aa;Ag;Ie;BgO;Kj;Lm;Xi;AbN;Rg;AaH;Pj;Oj;AbR;Aio;At8;Aim;Yd;MOVW	120(RSP), R21;MOVW	108(RSP), R23;AtL;ak:;CBNZW	R3, am;LSL	$3, R21, R3;ADD	R20, R17, R16;CBNZW	R23, al;CBZW	R3, am;Aam;Ar;Af;An;Bp;Wj;Aa;Ag;Ie;Kj;Lm;Xi;AbN;Rg;AaH;Pj;Oj;AbR;Aio;Aim;Yd;AtL;Jr;al:;CBZW	R3, am;Aam;BcL;Af;An;Bp;Hq;Aa;Ag;Ie;Kj;Lm;Xi;AbN;Rg;AaH;Pj;Oj;AbR;Aio;Aim;Yd;AtL;am:;MOVW	R20, (R6)(R14);MOVW	R24, (R6)(R15);MOVBU	(R6)(R19), R14;TBNZ	$0, R14, an;MOVW	(R6)(R19), R14;ADD	$40, R14, R15;Cw;Blc;Hy;an:;SUB	$39, R7, R16;Da;MOVBU	(R6)(R16), R15;MOVW	(R6)(R19), R14;ao:;ADD	$66, R14, R8;Ax;MOVHU	(R6)(R8), R4;ADD	$1184, R1, R8;Ax;MOVW	(R6)(R8), R5;Akr;Cl;SUB	$48, R7, R1;SUB	$24, R7, R3;Aal;Af;An;He;AaM;Apq;Aa;Ic;Fh;Aea;SUB	$48, R8, R9;Be;MOVD	(R6)(R9), R9;MOVD	R9, 168(RSP);Bbh;MOVD	R9, (R6)(R10);MOVD	184(RSP), R9;MOVD	(R6)(R9), R9;SUB	$64, R8, R10;Az;MOVD	R9, (R6)(R10);Rr;Cl;SUB	$64, R8, R2;Pv;Af;An;Nz;Aa;Ic;Xe;Ag;Ie;Lm;Xi;Rg;AaH;Pj;Adi;ap:;ADD	$1296, R1, R13;Cb;MOVW	(R6)(R13), R14;ADD	$1, R14, R14;Bhv;ADD	$1204, R1, R13;Cb;Aax;CBZW	R13, ar;Asf;MOVWU	R10, R4;Bc2;MOVD	(R6)(R4), R4;SUB	$72, R7, R5;As;MOVD	R4, (R6)(R5);MOVD	(R6)(R12), R4;SUB	$80, R7, R5;As;MOVD	R4, (R6)(R5);Bi1;Bb;SUB	$72, R7, R2;SUB	$80, R7, R3;Af;An;Bp;CALL Fn350(SB);Em;Dr;Jv;Nf;CBNZW	R0, aq;MOVD	216(RSP), R3;Aq7;Lm;SUB	$88, R7, R8;Ax;BcP;AaP;AiS;SUB	$88, R7, R2;Bf;Pv;Af;An;Nz;Aa;Ay;Bn;Ag;Ie;Lm;Xi;Rg;AaH;Im;Aap;Kr;aq:;MOVD	208(RSP), R3;Aq7;Aub;Akj;MOVD	R3, (R5)(R7);AaP;AiS;Bf;Pv;Af;An;Nz;Aa;Ic;Xe;Ag;Ie;Ail;Lm;Xi;Rg;AaH;ar:;Biv;MOVD	R3, (R6)(R12);as:;ADD	$1, R2, R12;MOVW	(R6)(R8), R13;AhK;BHI	a3;Qg;at:;Ee;Bo;Ad;Ac;au:;Ab;av:;Ee;Bo;Ad;Ac;aw:;Ab;ax:;ADD	$8, R23, R23;MOVD	R16, R24;ay:;Kb;TBZ	$63, R9, az;MOVW	R24, 156(RSP);MOVW	R23, 80(RSP);Io;Al;Aj;Ak;Ag;Ie;AtO;Yh;Kj;Lm;Xi;Rg;AaH;Pj;Bbe;AbR;Aio;At8;Aim;Ab7;BfX;MOVW	80(RSP), R23;MOVW	156(RSP), R24;Mp;Aa;az:;MOVWU	R23, R16;AgG;TBNZ	$0, R16, b0;Da;MOVW	(R6)(R16), R20;ADD	$1, R20, R20;MOVW	R20, (R6)(R16);b0:;SUB	$1, R24, R16;CBNZW	R16, ax;Bfl;MOVW	(R6)(R14), R20;MOVD	R3, R21;MOVD	R4, R23;Iz;Kc

TEXT ·Fn269(SB), $400-28
Dl;Dj;Dm;Dw;Ep;Xe;TBZ	$63, R9, a0;Io;Al;Aj;Ak;Ag;Aq;Bg;Mp;Aa;a0:;MOVD	32(R0), R10;MOVW	64(R0), R11;Bi8;MOVW	R12, 64(R0);ADD	$1156, R1, R12;Bk;BeD;ADD	$4, R13, R14;Cv;Blu;CMPW	R14, R2;BHS	a1;MOVW	R11, 160(RSP);MOVD	R12, 352(RSP);MOVW	R14, 268(RSP);ADD	$1, R3, R15;MOVW	R15, 124(RSP);Fd;Pn;Ar5;Df;Gc;a1:;Cm;a2:;MOVW	R11, 64(R0);AdM;AND	$1, R1, R0;Dg;Bt;a3:;MOVW	264(RSP), R16;ADD	$1, R16, R8;Bg;Gj;Kn;Pl;Md;Et;ArZ;MOVD	R9, R13;Aa;Agj;Agg;Sz;Ag;Rj;a4:;Bh0;MOVW	R14, 180(RSP);MOVW	R8, 264(RSP);MOVW	R2, 152(RSP);Kb;TBZ	$63, R9, a5;MOVD	R10, 360(RSP);MOVW	R13, 184(RSP);Io;Al;Aj;Ak;Ag;Or;Bg;Gj;Rj;Kl;Auh;MOVD	360(RSP), R10;Kn;Pl;MOVW	184(RSP), R13;Ri;Md;Mp;Aa;a5:;CMPW	R5, R2;BLS	af;Ab2;If;a6:;Bf;Ag;Bg;Gj;MOVW	268(RSP), R7;Auh;Kn;Pl;Ri;Md;Agg;AmU;Agj;Kl;a7:;MOVW	R5, 288(RSP);Kb;TBZ	$63, R9, a8;ArX;Io;Al;Aj;Ak;Or;MOVW	288(RSP), R5;Af8;Pl;Mp;Aa;a8:;MOVW	(R10)(R12), R1;MOVW	R1, 284(RSP);Aul;MOVW	R4, 156(RSP);SUB	$16, R4, R4;MOVW	R4, 120(RSP);AnZ;Bi1;Bb;Iy;Mc;Af;An;Bp;CALL Fn336(SB);Em;Dr;Jv;Nf;CBZW	R0, ae;MOVW	R0, 176(RSP);Bgz;AaN;Tj;Or;ADD	R2<<5, R7, R8;Ax;On;ADD	$144, R9, R10;Az;Am2;BgA;ADD	R11<<5, R7, R7;CBZW	R10, ac;MOVW	R7, 260(RSP);MOVD	R8, 344(RSP);ADD	$52, R1, R10;MOVW	156(RSP), R12;Bjl;Az;MOVD	R10, 336(RSP);MOVWU	R7, R14;MOVD	R14, 328(RSP);Cb;MOVD	R13, 320(RSP);BfS;MOVWU	R15, R16;MOVD	R16, 312(RSP);MOVD	$16, R3;Tf;Jp;a9:;MOVW	256(RSP), R19;ADD	$16, R19, R3;Bgh;Bgz;Or;AmK;Bbz;BgA;MOVW	156(RSP), R12;MOVD	320(RSP), R13;AiA;BfS;MOVD	312(RSP), R16;Te;AmM;MOVD	R5, R17;MOVW	260(RSP), R7;Eb;Dr;aa:;MOVW	R17, 168(RSP);MOVW	R3, 256(RSP);Co;TBZ	$63, R6, ab;MOVW	R9, 172(RSP);MOVD	R5, 384(RSP);Bf;Bo;Al;Aj;Ak;MOVW	256(RSP), R3;Dr;MOVD	384(RSP), R5;MOVW	172(RSP), R9;Bbz;MOVD	320(RSP), R13;AiA;BfS;MOVD	312(RSP), R16;Eu;ab:;MOVW	(R5)(R10), R7;MOVW	(R5)(R14), R1;ADD	R3, R9, R8;AkO;Be;MOVD	(R5)(R9), R9;MOVD	R9, (R5)(R13);Ax;AfP;MOVD	R8, (R5)(R16);Jc;Vb;Bf;Aal;Nm;Af;An;Bp;Ax6;Aa;Cr;MOVW	168(RSP), R5;Ov;MOVD	344(RSP), R6;Tg;ADD	$144, R7, R8;Ax;Am1;Xe;Zn;BHI	a9;Bgh;Bgz;Or;MOVW	260(RSP), R7;BgA;Eb;Te;Dr;ac:;MOVWU	R7, R3;Ky;Aoi;Ai9;CBNZW	R8, ad;ADD	$156, R3, R3;Bs;Ky;ADD	$8, R7, R7;Aw;MOVW	R3, (R5)(R7);ad:;AaP;AiS;Bf;Af;An;CALL Fn266(SB);Aa;Du;Bx;Bgh;Dr;ae:;MOVW	156(RSP), R9;MOVW	R9, 64(R4);CBNZW	R0, ai;MOVW	288(RSP), R9;Mv;Or;CMPW	R9, R2;BNE	a6;ArJ;MOVW	(R5)(R11), R13;Bf;Ag;Bg;Gj;Auh;Kn;Pl;Ri;Md;Agg;Agj;Rj;Kl;af:;ADD	$1196, R1, R16;Da;MOVW	ZR, (R10)(R16);CBZW	R3, ag;Mq;Ar6;Kd;ag:;ADD	$1184, R1, R17;Ef;Blv;ADD	$12, R17, R17;Ef;Blv;Mq;Jt;MOVD	R17, R15;Rh;ah:;MOVHU	R15, R15;CMPW	R15, R3;BHS	b3;MOVD	R16, 344(RSP);MOVW	R15, 232(RSP);Cb;Blt;ADD	R2<<5, R13, R13;Cb;Blt;Cb;MOVHU	(R10)(R13), R13;MOVW	R13, 164(RSP);MOVD	R8, R19;Fd;Jq;ai:;MOVW	152(RSP), R0;AtJ;aj:;MOVD	352(RSP), R3;MOVW	(R5)(R3), R9;ADD	$4, R9, R10;Az;Ats;CMPW	R10, R0;BLO	a3;Bf;Kn;Agj;Ew;ak:;MOVD	R20, R3;al:;MOVW	R8, 248(RSP);MOVW	R3, 252(RSP);ArX;Kb;TBZ	$63, R9, am;Io;Al;Aj;Ak;Ag;Or;AjM;Gj;Rj;Kl;Ja;MOVW	248(RSP), R8;Af8;Kn;Pl;AjF;Ri;AjL;Af6;Rh;Acl;Mp;Aa;am:;ADD	$1184, R1, R20;Dy;MOVHU	R3, R21;MOVW	(R10)(R20), R20;Aq2;Azi;BHS	ao;ADD	$24, R20, R22;Dt;As4;CMPW	R22, R13;Yz;ADD	$40, R20, R22;Dt;As4;ADD	$4, R20, R23;Fk;BeE;MULW	R13, R23, R23;ADD	R23<<1, R22, R22;ADD	R21<<1, R22, R21;Dp;MOVHU	(R10)(R21), R21;Ks;an:;ADD	$44, R20, R23;Fk;BeE;ADD	$48, R20, R24;Fq;MOVW	(R10)(R24), R24;SUB	R22, R13, R22;ADD	R22<<2, R24, R22;Dt;As4;ADD	R22<<1, R23, R22;MOVWU	R22, R23;BkZ;CBZW	R23, bt;MOVW	R20, 136(RSP);MOVW	R21, 244(RSP);MOVW	R23, 228(RSP);ADD	$2, R22, R22;MOVD	R8, R24;Fd;JMP	bp;ao:;SUB	$4, R11, R20;Dy;MOVB	ZR, (R10)(R20);SUB	$8, R11, R20;Dy;MOVW	ZR, (R10)(R20);AdQ;ap:;SUB	$12, R11, R21;Dp;Blx;SUB	$8, R11, R20;Dy;Blw;CBZW	R21, av;MOVD	R20, 336(RSP);MOVD	ZR, R22;aq:;AuZ;Bie;MOVW	R22, 200(RSP);ArX;Kb;TBZ	$63, R9, ar;Io;Al;Aj;Ak;Ag;Or;AjM;Gj;Rj;Kl;Ja;Ajz;Af8;Kn;Pl;AjF;Ri;AjL;Af6;Rh;Acl;BbB;Ajs;Bgp;Mp;Aa;ar:;SUB	$12, R11, R23;Fk;BeE;ADD	R22<<3, R23, R23;ADD	$4, R23, R24;Fq;MOVH	(R10)(R24), R24;MOVWU	R23, R25;BkB;CBZW	R25, at;CMPW	$1, R25;Abj;ADD	$1, R23, R25;Ho;BkB;CBZW	R25, au;MOVW	R24, 212(RSP);MOVW	R25, 196(RSP);ADD	$6, R23, R30;Jb;ADD	$2, R23, R23;Fk;ADD	$1192, R1, R26;Fe;MOVD	R26, 328(RSP);MOVHU	(R10)(R30), R30;MOVH	R30, 102(RSP);BkZ;MOVH	R23, 100(RSP);MOVW	(R10)(R26), R17;MOVW	(R10)(R16), R5;CBZW	R5, bf;MOVW	R17, 280(RSP);MOVW	R5, 276(RSP);MOVD	R23, R6;MOVW	R6, 208(RSP);Abx;as:;CMPW	$3, R25;Ze;at:;MOVD	$257, R23;TSTW	R23, R24;CSET	EQ, R23;ORR	R8, R23, R8;au:;ADD	$1, R22, R22;Azi;BHI	aq;av:;ADD	$1, R3, R20;MOVHU	R20, R21;CMPW	R15, R21;BLO	ak;MOVW	(R10)(R16), R13;CBNZW	R13, aw;AlJ;Hz;aw:;MOVW	R8, 292(RSP);ADD	$1192, R1, R13;Cb;MOVD	R13, 336(RSP);MOVD	$12, R3;No;Ii;ax:;MOVW	188(RSP), R20;ADD	$16, R20, R3;Xr;Ag;Or;Gj;Rj;Kl;Ja;MOVW	292(RSP), R8;Pl;BbA;Af6;Rh;Acl;MOVD	R14, R9;MOVD	R11, R15;Kn;Ri;ay:;MOVW	R15, 236(RSP);MOVW	R3, 188(RSP);Kb;TBZ	$63, R9, az;ArX;Io;Al;Aj;Ak;Ag;Or;MOVW	188(RSP), R3;Af8;BbA;Mp;Aa;az:;MOVW	(R10)(R13), R11;ADD	R3, R11, R11;SUB	$8, R11, R12;Bk;MOVHU	(R10)(R12), R3;SUB	$12, R11, R12;Bk;MOVW	(R10)(R12), R4;SUB	$4, R11, R12;Bk;MOVW	(R10)(R12), R5;Ca;MOVHU	(R10)(R11), R6;Kb;AdM;Kv;Fd;Af;An;He;Ag6;STPW (R7, R8), 40(RSP);CALL ·Fn260(SB);MOVW 48(RSP), R0;MOVD	m+0(FP), R9;MOVD	32(R9), R10;MOVW	236(RSP), R11;Yq;MOVD	344(RSP), R12;BeD;MOVD	168(R9), R14;CMPW	R11, R13;BHI	ax;Ag;Or;Gj;Rj;Kl;Ja;MOVW	292(RSP), R8;Kn;Pl;Rh;Acl;MOVD	R14, R9;Ds;Aa;Ri;b0:;TBZ	$0, R8, b1;Bcw;Hj;Lv;b1:;CMNW	$1, R3;BNE	b2;Bcw;Is;b2:;CMPW	$5, R19;BLS	b7;Bcw;b3:;CBZW	R7, b5;MOVW	(R10)(R12), R4;MOVW	R4, 140(RSP);Acv;Ast;MOVW	(R10)(R5), R5;AwP;Ao;MOVW	(R10)(R6), R3;Akr;Cl;ADD	R2<<5, R5, R1;Awv;Af;An;Bp;Apo;Aa;Cr;MOVW	140(RSP), R5;Acx;As;Hb;AnA;MVN	R7, R8;Acz;Ne;AqA;CBZW	R3, b4;MOVD	R4, 376(RSP);MOVD	R8, 296(RSP);MOVD	R5, 336(RSP);Af7;Om;AxG;AoG;Af;An;Bp;Hq;Aa;MOVD	376(RSP), R4;ArI;AnA;Bbv;b4:;Agz;Ch;BhL;Ag;Jx;Rj;Kl;Ja;Kn;Pl;Ri;Rh;AsK;Xq;Gj;Auh;b5:;CMPW	R2, R4;BEQ	b6;ADD	$1, R2, R14;b6:;Cs;MOVD	R10, R5;Bck;Bo;Te;Ih;b7:;BeD;CMPW	R2, R3;BEQ	ba;BhP;MOVWU	R13, R8;MOVD	R8, 344(RSP);MOVW	(R10)(R8), R14;ADD	R2<<5, R14, R15;ADD	$4, R15, R16;Da;ADD	R3<<5, R14, R14;MOVW	R14, 128(RSP);MOVW	(R10)(R16), R20;CBZW	R20, b8;ADD	$4, R14, R21;Dp;MOVW	(R10)(R21), R22;CBNZW	R22, b8;Blx;MOVW	ZR, (R10)(R16);b8:;MOVW	R13, 148(RSP);MOVW	R15, 144(RSP);ADD	$52, R13, R4;Bm;MOVW	(R10)(R4), R3;Bi1;Bb;ADD	$36, R13, R2;AiN;Af;An;Bp;Apo;Aa;Cr;At5;AoF;Ao;Aic;AaA;ADD	$24, R7, R8;Ax;ADD	$16, R5, R9;Be;ADD	$16, R7, R10;Az;ADD	$8, R5, R11;Ca;ADD	$8, R7, R12;Bk;As;Aw;MOVW	148(RSP), R13;AwB;Cb;AtN;MVN	R14, R15;MOVD	168(R0), R16;MOVD	R6, (R4)(R8);MOVD	(R4)(R9), R6;MOVD	R6, (R4)(R10);MOVD	(R4)(R11), R6;MOVD	R6, (R4)(R12);AlQ;Bc8;MOVW	(R4)(R13), R5;ADD	R5, R15, R5;LSL	$5, R5, R3;CBZW	R3, b9;MOVD	R4, 368(RSP);MOVD	R16, 304(RSP);MOVD	R13, 336(RSP);Af7;Om;ADD	R14<<5, R4, R1;AoG;Af;An;Bp;Hq;Aa;ArK;BbA;MOVD	304(RSP), R16;b9:;BeT;Ch;MOVW	R3, (R4)(R13);Ag;Or;Rj;Kl;Ja;Kn;Pl;Rh;Acl;MOVD	R16, R9;Xq;Gj;ba:;Cs;MOVD	R10, R5;At;Te;AtJ;Ih;bb:;ADD	$16, R17, R17;Ar5;Ri;bc:;Kb;TBZ	$63, R9, bd;MOVW	R5, 204(RSP);MOVW	R17, 272(RSP);Io;Al;Aj;Ak;Ag;Or;AjM;Gj;MOVW	204(RSP), R5;MOVW	208(RSP), R6;Ja;Ajz;Af8;Kn;Pl;AjF;AjL;Af6;MOVW	272(RSP), R17;Acl;BbB;Ajs;Bgp;MOVHU	100(RSP), R23;MOVW	212(RSP), R24;MOVW	196(RSP), R25;MOVD	328(RSP), R26;MOVHU	102(RSP), R30;Mp;Aa;bd:;ADD	$4, R17, R14;Cv;MOVHU	(R10)(R14), R14;CMPW	R6, R14;Zg;MOVWU	R17, R14;Blu;CMPW	R14, R25;BEQ	bj;be:;SUB	$1, R5, R14;CBNZW	R14, bb;MOVW	276(RSP), R5;MOVW	280(RSP), R17;bf:;ADD	$1, R5, R21;ADD	$1200, R1, R6;Ao;MOVW	(R10)(R6), R14;CMPW	R21, R14;AeU;MOVD	R6, 320(RSP);Axe;CMPW	R21, R14;CSINC	HI, R14, R5, R5;CMPW	$8, R5;BaR;CSEL	HI, R5, R14, R5;MOVW	R5, 192(RSP);LSL	$4, R5, R21;CBNZW	R17, bg;AsT;MOVW	(R10)(R17), R10;Kb;AdM;LDP	40(R0), (R9, R17);CMP	R17, R10;BHS	bn;ADD	R10<<4, R9, R9;LDP	(R9), (R9, R10);MOVD	Ty0(SB), R17;CMP	R17, R9;BNE	bm;MOVD	(R10), R2;AdF;MOVD	R10, R26;Bw;Ba;Cn;Cy;Lg;bg:;Ai6;MOVW	(R10)(R7), R7;Kb;AdM;AzK;CMP	R10, R7;BHS	bl;ADD	R7<<4, R9, R7;LDP	(R7), (R7, R9);MOVD	Ty5(SB), R10;CMP	R10, R7;BNE	bk;MOVD	(R9), R3;AbY;MOVD	R21, R2;MOVD	R9, R26;Ah;Bc;Br;By;Cq;Bv;Cc;bh:;MOVD	320(RSP), R11;MOVW	192(RSP), R12;MOVW	R12, (R3)(R11);MOVD	344(RSP), R11;MOVW	(R3)(R11), R5;ADD	$1, R5, R21;Ag;Or;Ja;Ajz;Kn;Pl;AjF;AjL;Af6;Acl;BbB;Bgp;MOVHU	100(RSP), R23;MOVW	212(RSP), R24;MOVW	196(RSP), R25;MOVD	328(RSP), R26;MOVHU	102(RSP), R30;Amv;MOVD	R0, R17;Aap;Aa;AjM;Gj;bi:;MOVW	R21, (R10)(R16);MOVW	R17, (R10)(R26);ADD	R5<<4, R17, R5;ADD	$14, R5, R6;Ao;MOVH	ZR, (R10)(R6);AwY;Ao;MOVW	R24, (R10)(R6);ADD	$6, R5, R24;Fq;MOVH	ZR, (R10)(R24);MOVWU	R5, R24;MOVW	R25, (R10)(R24);ADD	$12, R5, R24;Fq;MOVH	R30, (R10)(R24);ADD	$4, R5, R24;Fq;MOVH	R23, (R10)(R24);Blw;Rj;Kl;Ri;Rh;Ke;bj:;Rj;Kl;Ri;Rh;Ke;bk:;Jl;Qv;Ad;Ac;bl:;Ab;bm:;Xr;AbY;Ad;Ac;bn:;AdD;Ab;bo:;MOVD	R25, R8;bp:;MOVW	R8, 224(RSP);MOVW	R22, 116(RSP);Kb;TBZ	$63, R9, bq;Io;Al;Aj;Ak;Ag;Or;AjM;Gj;Rj;Kl;Ja;MOVW	224(RSP), R8;Af8;Kn;Pl;AjF;Ri;AjL;Af6;Rh;Acl;Aua;MOVW	244(RSP), R21;MOVW	116(RSP), R22;MOVW	228(RSP), R23;MOVW	248(RSP), R24;Mp;Aa;bq:;ADD	$2, R22, R25;Ho;MOVHU	(R10)(R25), R25;MOVD	R25, R30;CBZW	R30, br;MOVW	R30, 220(RSP);BlD;MOVW	R25, 216(RSP);MOVD	R8, R26;Fd;JMP	bw;br:;ADD	$4, R22, R22;bs:;ADD	$1, R8, R25;CMPW	R25, R23;BNE	bo;MOVD	R24, R8;bt:;Ab7;bu:;ADD	$52, R20, R22;Dt;As4;ADD	R21<<3, R22, R21;MOVWU	R21, R22;BkA;SUB	$8, R11, R23;Fk;MOVW	R22, (R10)(R23);ADD	$1, R21, R22;Dt;BkA;SUB	$4, R11, R23;Fk;MOVB	R22, (R10)(R23);ADD	$8, R21, R20;Hh;bv:;MOVD	R17, R8;Rh;bw:;Kb;TBZ	$63, R9, bx;MOVW	R8, 240(RSP);Io;Al;Aj;Ak;Ag;Or;AjM;Gj;Rj;Kl;Ja;MOVW	240(RSP), R8;Af8;Kn;Pl;AjF;Ri;AjL;Af6;Acl;Aua;MOVW	244(RSP), R21;MOVW	116(RSP), R22;MOVW	228(RSP), R23;MOVW	248(RSP), R24;MOVW	216(RSP), R25;MOVW	224(RSP), R26;MOVW	220(RSP), R30;Mp;Aa;bx:;ADD	R22, R8, R17;ADD	$4, R17, R17;Ef;MOVHU	(R10)(R17), R17;CMPW	R21, R17;BEQ	by;ADD	$2, R8, R17;CMPW	R17, R25;Afc;ADD	R30<<1, R22, R25;ADD	$4, R25, R22;MOVD	R26, R8;Rh;JMP	bs;by:;Dt;MOVHU	(R10)(R22), R21;MOVD	R24, R8;Rh;Ks

TEXT ·Fn273(SB), $256-24
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;AuH;Aei;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;AjO;SUB	$48, R7, R8;Vt;ADD	$4, R4, R9;Be;Ag1;MOVD	(R6)(R10), R10;SUB	$8, R7, R11;Ca;MOVW	(R6)(R9), R12;MOVD	R10, (R6)(R11);CBZW	R2, a1;AaL;Vu;MOVD	R9, 232(RSP);MOVW	R12, 112(RSP);MOVD	R11, 224(RSP);ADD	$40, R10, R13;Cb;As0;ADD	$8, R4, R14;SUB	$4, R7, R15;MOVW	R13, 80(RSP);MOVWU	R4, R16;Ar7;Cv;Bci;Cw;MOVD	R15, 200(RSP);Cp;a1:;Tr;Cu;Bt;a2:;Bcs;Mc;Ev;a3:;MOVW	R2, 108(RSP);Nw;TBZ	$63, R1, a4;Asz;MOVW	R10, 164(RSP);Al;Aj;Ak;Ad4;Bg;Dk;Kj;Hn;Hu;Il;MOVW	164(RSP), R10;Aag;Vq;AjS;AbR;MOVD	200(RSP), R15;Art;Bi;Aa;a4:;MOVWU	R10, R5;Ad1;Mj;BHI	a8;ADD	$36, R10, R5;As;Ad1;CMPW	$2, R5;BLO	a8;SUB	R5<<3, R10, R5;As;MOVD	(R6)(R5), R10;TBNZ	$0, R10, a8;ADD	$36, R10, R17;Ef;MOVW	(R6)(R17), R19;CMPW	$2, R19;BLO	a8;MOVWU	R10, R20;Ajj;CMPW	$1, R20;BHI	a8;ADD	$40, R10, R20;Dy;Bes;Alo;Abf;SUB	R19<<3, R10, R19;Cg;MOVD	(R6)(R19), R19;TBNZ	$0, R19, a8;AoM;Dy;Ajj;CMPW	$2, R20;BLO	a8;MOVWU	R19, R20;Ajj;CMPW	$1, R20;BHI	a8;ADD	$40, R19, R20;Dy;Bes;Alo;Abf;MOVD	R19, (R6)(R5);MOVW	(R6)(R17), R5;SUB	$8, R19, R17;SUB	R5<<3, R10, R5;As;Ef;MOVD	(R6)(R17), R20;MOVD	R20, (R6)(R5);MOVD	R10, (R6)(R17);MOVW	(R6)(R9), R5;ADD	$1, R5, R10;MOVW	(R6)(R14), R17;MOVW	(R6)(R16), R20;Ay2;BHS	a7;MOVD	R19, 192(RSP);Axk;Ay2;CSINC	HI, R17, R5, R5;CMPW	$8, R5;AlO;CSEL	HI, R5, R10, R5;Au6;LSL	$3, R5, R17;CBNZW	R20, a5;MOVD	·_consts+48(SB), R20;MOVW	(R6)(R20), R6;SUB	$1, R1, R20;MOVD	R20, 168(R0);LDP	40(R0), (R20, R21);CMP	R21, R6;BHS	fw;ADD	R6<<4, R20, R6;Aqq;Fr;ApJ;BNE	fv;Bz;AbY;Bw;Ba;Cn;Cy;Mk;a5:;AmY;MOVW	(R6)(R21), R6;SUB	$1, R1, R21;MOVD	R21, 168(R0);LDP	40(R0), (R21, R22);CMP	R22, R6;BHS	fu;ADD	R6<<4, R21, R6;Aqq;Xu;ApJ;BNE	ft;Ai;MOVD	R20, R1;MOVD	R17, R2;Ah;Bc;Br;By;Cq;Bv;Cc;a6:;Sm;Anx;An5;Adr;MOVW	(R3)(R8), R5;ADD	$1, R5, R10;Ad4;Hn;Hu;Il;Aag;Vq;AjS;AbR;MOVD	200(RSP), R15;Art;MOVD	192(RSP), R19;Im;MOVD	R0, R20;Av;Aa;Bg;Dk;a7:;MOVW	R10, (R6)(R9);MOVW	R20, (R6)(R16);MOVD	(R6)(R11), R10;ADD	R5<<3, R20, R5;As;MOVD	R10, (R6)(R5);LSR	$32, R19, R5;MOVW	R5, (R6)(R15);MOVW	R19, (R6)(R11);SUB	$1, R2, R5;CBNZW	R5, a2;a8:;Bfs;Alm;BLS	a9;Asz;Jp;a9:;Ev;Qg;aa:;Fu;TBZ	$63, R1, ab;MOVW	R2, 116(RSP);Al;Aj;Ak;AtS;Bg;Dk;Kj;Hn;Hu;Il;Aag;Vq;Bi;Aa;ab:;Akm;MOVW	R2, (R6)(R9);Acv;Ad1;ADD	R2<<3, R5, R2;Cd;BaV;MOVD	R2, (R6)(R11);ADD	$36, R2, R5;As;Ad1;SUB	R5<<3, R2, R2;Cd;BaV;SUB	$16, R7, R5;As;Bcx;SUB	$8, R2, R2;Cd;BaV;SUB	$24, R7, R10;Az;MOVD	R2, (R6)(R10);SUB	$32, R7, R10;Az;MOVD	R2, (R6)(R10);SUB	$32, R7, R2;Cd;MOVW	(R6)(R2), R10;ADD	$48, R10, R13;Cb;MOVD	ZR, (R6)(R13);ADD	$64, R10, R13;Cb;MOVH	ZR, (R6)(R13);ADD	$32, R10, R13;Cb;MOVW	ZR, (R6)(R13);ADD	$56, R10, R13;Cb;MOVD	ZR, (R6)(R13);ADD	$44, R10, R13;Cb;MOVHU	(R6)(R13), R14;AbJ;AND	R15, R14, R14;MOVH	R14, (R6)(R13);ADD	$66, R10, R13;Cb;As0;CBNZW	R13, ac;Oj;Ip;ac:;ADD	$84, R3, R14;Cv;Ad0;ADD	$36, R3, R16;Da;Agt;MULW	R13, R16, R13;ADD	R13<<1, R14, R13;ad:;ADD	$36, R10, R14;Cv;Ad0;SUB	R14<<3, R10, R16;CBZW	R14, ag;TBZ	$0, R10, ae;Lk;Iq;ae:;MOVD	R16, R14;af:;Asq;BcA;MOVW	R16, 128(RSP);Bhu;ADD	$72, R3, R17;Ef;MOVD	R17, 200(RSP);AdP;AdQ;Ab7;JMP	el;ag:;Ar;Oj;ah:;ADD	$16, R10, R14;Cv;Ad0;ADD	$4, R10, R17;Ef;MOVW	(R6)(R17), R17;ADD	$28, R10, R19;Cg;ADD	R17, R14, R17;SUB	R17, R2, R2;MOVW	R2, (R6)(R19);ADD	$40, R10, R2;Cd;As2;BaL;Aqa;BLS	ai;ADD	$20, R10, R19;Cg;Atz;ADD	$32, R10, R20;Dy;MOVW	(R6)(R20), R21;LSL	$5, R19, R22;SUB	R19<<1, R22, R19;ADD	R14, R19, R14;ADD	R21, R14, R14;ADD	$500, R14, R14;MOVW	R14, (R6)(R20);ai:;CBZW	R13, aw;ADD	R13<<3, R16, R14;SUB	$8, R14, R14;Cv;Da;Ad0;AgG;TBZ	$0, R16, aj;UBFX	$16, R16, $16, R19;ADD	$70, R10, R20;Dy;AsW;UBFX	$8, R16, $8, R19;ADD	$68, R10, R20;Dy;AsW;Hy;aj:;ADD	$36, R16, R19;Cg;MOVW	(R6)(R19), R20;CBZW	R20, ak;MOVD	$68, R20;Jq;ak:;MOVD	$40, R20;al:;ADD	R16, R20, R20;Dy;Bes;ADD	$68, R10, R21;Dp;MOVH	R20, (R6)(R21);Atz;CBZW	R19, am;MOVD	$70, R19;Fb;am:;MOVD	$42, R19;an:;ADD	R16, R19, R19;Cg;AdT;ADD	$70, R10, R20;Dy;AsW;ADD	$44, R16, R19;Cg;BkK;TBZ	$3, R19, ao;AwL;Cg;Blf;ORR	$8, R20, R20;MOVH	R20, (R6)(R19);ao:;TBNZ	$0, R14, ap;ADD	$44, R14, R19;Cg;BkK;TBZ	$4, R19, ap;AwL;Cg;Blf;ORR	$16, R20, R20;MOVH	R20, (R6)(R19);ap:;CMPW	$1, R13;AeL;ADD	$44, R10, R13;Cb;BkI;TSTW	$3, R13;Abl;TBNZ	$0, R16, as;ADD	$40, R16, R13;Cb;As0;CMPW	R2, R13;Abl;ADD	$64, R16, R2;Cd;As2;TBNZ	$0, R14, aq;ADD	$64, R14, R13;Cb;As0;CMPW	R2, R13;AcJ;Sc;aq:;Ayc;Ci;Mz;ar:;Ahb;Mz;as:;UBFX	$8, R16, $8, R13;CMPW	R13, R2;Abl;TBZ	$0, R14, at;Ci;Mz;at:;ADD	$64, R14, R2;Cd;MOVHU	(R6)(R2), R13;au:;ADD	$1, R13, R2;av:;ADD	$64, R10, R10;Az;MOVH	R2, (R6)(R10);aw:;MOVD	(R6)(R5), R2;SUB	$40, R7, R5;As;Bcx;SUB	$40, R7, R2;Cd;MOVW	(R6)(R2), R5;ADD	$48, R5, R10;Az;AsN;ADD	$64, R5, R10;Az;MOVH	ZR, (R6)(R10);ADD	$32, R5, R10;Az;Avo;ADD	$56, R5, R10;Az;AsN;ADD	$44, R5, R10;Az;Bk8;AND	R15, R13, R13;MOVH	R13, (R6)(R10);ADD	$66, R5, R10;Az;Ags;CBNZW	R10, ax;Hm;Ii;ax:;ADD	$84, R3, R13;Cb;Aax;ADD	$36, R3, R14;Cv;Blb;MULW	R10, R14, R10;BjL;ay:;ADD	$36, R5, R13;Cb;Aax;SUB	R13<<3, R5, R14;CBZW	R13, b1;TBZ	$0, R5, az;Oj;Hz;az:;Bcl;b0:;MOVD	R2, 216(RSP);MOVW	R14, 152(RSP);MOVW	R10, 156(RSP);ADD	$72, R3, R16;Da;MOVD	R16, 208(RSP);AdP;AdQ;Ab7;JMP	dc;b1:;Ar;Hm;b2:;ADD	$16, R5, R13;Cb;Aax;ADD	$4, R5, R16;Da;AgG;ADD	$28, R5, R19;Cg;ADD	R16, R13, R16;SUB	R16, R2, R2;MOVW	R2, (R6)(R19);ADD	$40, R5, R2;Cd;As2;Aqa;BLS	b3;ADD	$20, R5, R16;Da;AgG;ADD	$32, R5, R19;Cg;MOVW	(R6)(R19), R20;LSL	$5, R16, R21;SUB	R16<<1, R21, R16;ADD	R13, R16, R13;ADD	R20, R13, R13;ADD	$500, R13, R13;MOVW	R13, (R6)(R19);b3:;CBZW	R10, bh;BjM;Bjm;Cb;Cv;Aax;Ad0;TBZ	$0, R14, b4;UBFX	$16, R14, $16, R16;ADD	$70, R5, R19;Cg;Bd9;UBFX	$8, R14, $8, R16;ADD	$68, R5, R19;Cg;Bd9;Hi;b4:;ADD	$36, R14, R16;Da;MOVW	(R6)(R16), R19;CBZW	R19, b5;MOVD	$68, R19;Oc;b5:;MOVD	$40, R19;b6:;ADD	R14, R19, R19;Cg;AdT;ADD	$68, R5, R20;Dy;AsW;AgG;CBZW	R16, b7;MOVD	$70, R16;Lw;b7:;MOVD	$42, R16;b8:;ADD	R14, R16, R16;Da;Agt;ADD	$70, R5, R19;Cg;Bd9;ADD	$44, R14, R16;Da;Bat;TBZ	$3, R16, b9;ADD	$44, R5, R16;Da;Ble;ORR	$8, R19, R19;MOVH	R19, (R6)(R16);b9:;TBNZ	$0, R13, ba;ADD	$44, R13, R16;Da;Bat;TBZ	$4, R16, ba;ADD	$44, R5, R16;Da;Ble;ORR	$16, R19, R19;MOVH	R19, (R6)(R16);ba:;Wl;BEQ	bh;ADD	$44, R5, R10;Az;Ah0;TSTW	$3, R10;Rv;TBNZ	$0, R14, bd;ADD	$40, R14, R10;Az;Ags;Azh;Rv;ADD	$64, R14, R2;Cd;As2;TBNZ	$0, R13, bb;ADD	$64, R13, R10;Az;Ags;Azh;AeT;Abx;bb:;Apw;Ci;Se;bc:;Ahb;Se;bd:;BlP;CMPW	R10, R2;Rv;TBZ	$0, R13, be;Ci;Se;be:;ADD	$64, R13, R2;Cd;MOVHU	(R6)(R2), R10;bf:;ADD	$1, R10, R2;bg:;ADD	$64, R5, R5;As;MOVH	R2, (R6)(R5);bh:;MOVD	(R6)(R11), R2;BiF;Bcx;MOVW	(R6)(R5), R2;ADD	$48, R2, R10;Az;AsN;ADD	$64, R2, R10;Az;MOVH	ZR, (R6)(R10);ADD	$32, R2, R10;Az;Avo;ADD	$56, R2, R10;Az;AsN;AwM;Az;Bk8;AND	R15, R13, R13;MOVH	R13, (R6)(R10);ADD	$66, R2, R10;Az;Ags;CBNZW	R10, bi;Hm;Kf;bi:;ADD	$84, R3, R13;Cb;Aax;ADD	$36, R3, R14;Cv;Blb;MULW	R10, R14, R10;BjL;bj:;ADD	$36, R2, R13;Cb;Aax;SUB	R13<<3, R2, R14;CBZW	R13, bm;TBZ	$0, R2, bk;Oj;JMP	bl;bk:;Bcl;bl:;Asq;MOVW	R14, 100(RSP);AuI;ADD	$72, R3, R15;Cw;MOVD	R15, 208(RSP);Ai3;AdP;AdQ;JMP	c4;bm:;Id;Hm;bn:;ADD	$16, R2, R13;Cb;Aax;ADD	$4, R2, R15;Cw;Aty;ADD	$28, R2, R16;Da;ADD	R15, R13, R15;SUB	R15, R5, R5;MOVW	R5, (R6)(R16);ADD	$40, R2, R5;As;MOVHU	(R6)(R5), R5;CMPW	R17, R5;BLS	bo;ADD	$20, R2, R15;Cw;Aty;ADD	$32, R2, R16;Da;MOVW	(R6)(R16), R17;LSL	$5, R15, R19;SUB	R15<<1, R19, R15;ADD	R13, R15, R13;Axj;ADD	$500, R13, R13;MOVW	R13, (R6)(R16);bo:;CBZW	R10, c2;BjM;Bjm;Cb;Cv;Aax;Ad0;TBZ	$0, R14, bp;UBFX	$16, R14, $16, R15;ADD	$70, R2, R16;Da;Bd8;UBFX	$8, R14, $8, R15;ADD	$68, R2, R16;Da;Bd8;Ks;bp:;ADD	$36, R14, R15;Cw;Bfl;CBZW	R16, bq;MOVD	$68, R16;Qj;bq:;MOVD	$40, R16;br:;ADD	R14, R16, R16;Da;Agt;ADD	$68, R2, R17;Ef;MOVH	R16, (R6)(R17);Aty;CBZW	R15, bs;MOVD	$70, R15;JMP	bt;bs:;MOVD	$42, R15;bt:;ADD	R14, R15, R15;Cw;Blc;ADD	$70, R2, R16;Da;Bd8;ADD	$44, R14, R15;Cw;BkJ;TBZ	$3, R15, bu;ADD	$44, R2, R15;Cw;Bld;ORR	$8, R16, R16;MOVH	R16, (R6)(R15);bu:;TBNZ	$0, R13, bv;ADD	$44, R13, R15;Cw;BkJ;TBZ	$4, R15, bv;ADD	$44, R2, R15;Cw;Bld;ORR	$16, R16, R16;MOVH	R16, (R6)(R15);bv:;Wl;BEQ	c2;AwM;Az;Ah0;TSTW	$3, R10;Afd;TBNZ	$0, R14, by;ADD	$40, R14, R10;Az;Ags;Aqg;Afd;ADD	$64, R14, R5;As;MOVHU	(R6)(R5), R5;TBNZ	$0, R13, bw;ADD	$64, R13, R10;Az;Ags;Aqg;BHS	c0;Zp;bw:;CBNZW	R5, bx;Ia;JMP	c1;bx:;Ov;JMP	c1;by:;BlP;CMPW	R10, R5;Afd;TBZ	$0, R13, bz;Ia;JMP	c1;bz:;ADD	$64, R13, R5;As;MOVHU	(R6)(R5), R10;c0:;ADD	$1, R10, R5;c1:;ADD	$64, R2, R2;Cd;MOVH	R5, (R6)(R2);c2:;Bfs;Alm;BHI	aa;Ev;Qg;c3:;AhB;CSET	EQ, R21;ADD	R20, R21, R20;ADD	$8, R13, R13;Bct;MOVD	R16, R19;BdE;Hu;c4:;Fu;TBZ	$63, R1, c5;MOVW	R13, 172(RSP);MOVW	R2, 88(RSP);MOVW	R19, 140(RSP);MOVW	R16, 168(RSP);MOVW	R20, 96(RSP);Al;Aj;Ak;Yi;Bg;Dk;Al8;Kj;Hn;Hu;Il;Yc;Aag;Vq;MOVW	172(RSP), R13;MOVW	100(RSP), R14;MOVD	208(RSP), R15;MOVW	168(RSP), R16;BaL;MOVW	140(RSP), R19;MOVW	96(RSP), R20;Bi;Aa;c5:;ADD	$6, R13, R21;Dp;ADD	$4, R13, R22;Dt;MOVWU	R13, R23;ADD	$20, R2, R24;Fq;Bet;As3;MOVW	(R6)(R23), R23;MOVW	(R6)(R24), R25;CBNZW	R25, c6;TBNZ	$0, R23, c6;ADD	$45, R23, R26;Fe;MOVBU	(R6)(R26), R26;TBZ	$0, R26, c6;ADD	$44, R2, R26;Fe;MOVHU	(R6)(R26), R30;ORR	$256, R30, R30;MOVH	R30, (R6)(R26);c6:;TBZ	$0, R23, c8;MOVD	R22, R26;MOVBU	R21, R30;CBZW	R19, c7;MOVWU	R21, R8;UBFX	$8, R21, $24, R21;UBFX	$8, R26, $4, R26;ADD	R8>>8, R30, R8;MOVBU	R22, R30;JMP	ca;c7:;ADD	$4, R2, R25;Ho;MOVW	R30, (R6)(R25);ADD	$12, R2, R25;Ho;MOVBU	R22, R8;MOVW	R8, (R6)(R25);Ahn;Ax;UBFX	$8, R26, $4, R25;MOVW	R25, (R6)(R8);UBFX	$8, R21, $8, R8;MOVD	R8, R26;Asd;BdQ;JMP	cc;c8:;ADD	$44, R23, R21;Dp;MOVBU	(R6)(R21), R21;TBZ	$7, R21, c9;ADD	$44, R2, R21;Dp;MOVHU	(R6)(R21), R26;ORR	$128, R26, R26;MOVH	R26, (R6)(R21);c9:;ADD	$12, R23, R21;Dp;ADD	$8, R23, R26;Fe;ADD	$4, R23, R30;Jb;Acf;AtC;Anj;CBZW	R19, cb;ADD	$20, R23, R8;Ax;Yb;ADD	$16, R23, R3;Bs;Acg;ADD	$24, R23, R7;Aw;Rf;ADD	R26, R8, R26;ADD	R30, R3, R3;AhE;CSEL	EQ, R21, ZR, R30;Asg;Bdy;ca:;AoC;Bs;MOVW	(R6)(R3), R7;AxF;MOVW	R7, (R6)(R3);AoE;Bs;Acg;ADD	R21, R30, R8;ADD	R25, R26, R21;ADD	$4, R2, R25;Ho;Dp;CMPW	$0, R26;Azr;ADD	R8, R3, R3;Bs;ORR	R3<<32, R21, R3;MOVD	R3, (R6)(R24);MOVW	(R6)(R25), R3;MOVD	R7, R26;MOVD	R3, R30;Bg;Hn;JMP	cd;cb:;ADD	$12, R2, R25;Ho;MOVW	R21, (R6)(R25);ADD	$8, R2, R21;Dp;MOVW	R26, (R6)(R21);ADD	$4, R2, R21;Dp;MOVW	R30, (R6)(R21);ADD	$24, R23, R21;Dp;ADD	$20, R23, R25;Ho;ADD	$16, R23, R26;Fe;Acf;AtA;AtC;cc:;ADD	$24, R2, R8;Ax;MOVW	R21, (R6)(R8);MOVW	R25, (R6)(R24);Awl;Ax;MOVW	R26, (R6)(R8);cd:;ADD	R30, R26, R8;TBZ	$0, R23, cg;ADD	$32, R2, R21;SBFX	$5, R23, $1, R24;BaK;AND	R25, R24, R24;Dp;MOVW	(R6)(R21), R26;ADD	R26, R24, R24;Au0;AND	$61440, R22, R22;ADD	$40, R2, R26;Fe;Beu;ADD	R22>>12, R8, R8;Aq2;CMPW	R22, R26;BLO	ce;BaB;AND	R26, R23, R30;AyC;BNE	ce;ADD	$100, R24, R24;Au0;ce:;ADD	$56, R2, R21;Dp;Acf;CMPW	R8, R16;CSEL	LO, R8, R16, R8;TBZ	$3, R23, cf;Rb;JMP	cx;cf:;UBFX	$8, R23, $8, R16;Rb;JMP	cv;cg:;ADD	$28, R23, R21;Dp;ADD	$36, R23, R22;Dt;ADD	$40, R23, R24;Fq;MOVHU	(R6)(R24), R25;Acf;Bfo;BaM;Aqd;BEQ	cm;ADD	$45, R23, R3;Bs;MOVBU	(R6)(R3), R3;TBZ	$1, R3, ch;MOVD	$610, R3;JMP	ci;ch:;ADD	$32, R23, R3;Bs;Acg;ci:;ADD	$32, R2, R7;Aw;MOVW	(R6)(R7), R11;ADD	R11, R3, R3;BhN;ADD	$40, R2, R11;Ca;Bk9;CMPW	R17, R11;BLS	cp;ADD	$44, R23, R11;Ca;Bar;TBNZ	$2, R11, cp;MOVD	$65535, R4;CMPW	R4, R25;Gn;CBNZW	R26, cj;Dk;Rb;JMP	cp;cj:;TBZ	$0, R11, ck;ADD	$100, R3, R3;BhN;Dk;JMP	cp;ck:;CBNZW	R26, cl;Dk;JMP	cp;cl:;ADD	$48, R23, R11;Ca;Ace;BaC;MADDW	R11, R3, R25, R3;BhN;Dk;JMP	cp;cm:;ADD	$20, R23, R25;Ho;ADD	$16, R23, R3;Bs;ADD	$45, R23, R7;Aw;AtA;Acg;Ah1;TBZ	$1, R7, cn;MOVD	$610, R7;Afv;cn:;ADD	$32, R23, R7;Aw;Rf;co:;ADD	$32, R2, R11;Ca;MOVW	(R6)(R11), R4;Axt;Bjt;SUB	R3, R25, R3;ADD	R3, R7, R3;Axx;SUB	$500, R3, R3;MOVW	R3, (R6)(R11);Dk;cp:;ADD	R21, R8, R3;Bfp;CBNZW	R7, cq;Rc;El;cq:;ADD	$60, R23, R7;Aw;Rf;cr:;ADD	$60, R2, R8;Ax;AtD;ADD	R11, R7, R7;MOVW	R7, (R6)(R8);Bfp;CBNZW	R7, cs;Rc;AbE;cs:;ADD	$56, R23, R7;Aw;Rf;ct:;ADD	$56, R2, R8;Ax;AtD;ADD	R11, R7, R7;MOVW	R7, (R6)(R8);ADD	$44, R23, R8;Ax;MOVHU	(R6)(R8), R8;CMPW	R3, R16;CSEL	LO, R3, R16, R3;TBZ	$2, R8, cu;Aag;Aq2;BaK;BdE;Bdy;Hn;Asg;Bg;JMP	cz;cu:;MOVHU	(R6)(R24), R16;Aag;Aq2;BaK;Asg;Bdy;Bg;Hn;cv:;TSTW	$65535, R16;BEQ	cw;CBZW	R10, cw;ADD	R20<<1, R10, R16;Da;MOVHU	(R6)(R16), R24;CBNZW	R24, d3;cw:;TBZ	$0, R23, cy;cx:;TBZ	$1, R23, d0;ADD	$56, R2, R16;Da;Ahc;BhH;ADD	$48, R2, R16;Da;MOVW	(R6)(R16), R21;Ahc;BhH;UBFX	$2, R23, $1, R16;JMP	d2;cy:;ADD	$44, R23, R16;Da;Agt;cz:;TBNZ	$0, R16, d1;d0:;CBZW	R26, d6;ADD	$48, R2, R16;ADD	$48, R23, R21;Dp;Acf;Da;MOVW	(R6)(R16), R24;Ahp;BhH;ADD	$52, R23, R16;Da;AgG;JMP	d5;d1:;ADD	$56, R2, R24;Fq;Ahc;MOVW	R21, (R6)(R24);ADD	$48, R2, R21;Dp;Bfn;Aot;Au0;ADD	$44, R23, R21;Dp;Bet;UBFX	$1, R21, $1, R16;d2:;CBZW	R16, d6;AfE;JMP	d5;d3:;ADD	$56, R2, R24;Fq;Ahc;MOVW	R21, (R6)(R24);ADD	$48, R2, R21;Dp;Bfn;Aot;Au0;Agt;MOVD	R16, R21;MOVD	$65534, R24;SUB	R24, R21, R26;CBZW	R26, d6;ApS;BNE	d4;AfE;JMP	d5;d4:;MOVW	(R6)(R15), R26;UBFIZ	$1, R16, $16, R16;ADD	R16, R21, R16;ADD	R16, R26, R16;Av2;Da;Bat;TBZ	$0, R16, d6;AfE;d5:;ADD	$52, R2, R21;Dp;Bfn;ADD	R16, R24, R16;MOVW	R16, (R6)(R21);d6:;TBZ	$0, R23, d7;UBFX	$3, R23, $1, R2;JMP	da;d7:;ADD	$44, R23, R16;Da;MOVBU	(R6)(R16), R21;TBZ	$6, R21, d8;ADD	$44, R2, R21;Dp;MOVHU	(R6)(R21), R24;ORR	$64, R24, R24;MOVH	R24, (R6)(R21);d8:;ADD	$40, R23, R21;Dp;Bet;MOVD	$65535, R23;CMPW	R23, R21;BNE	d9;ADD	$42, R2, R21;Dp;AqQ;MOVH	R24, (R6)(R21);ADD	$44, R2, R2;Cd;MOVHU	(R6)(R2), R21;ORR	$24, R21, R21;MOVH	R21, (R6)(R2);d9:;Agt;UBFX	$2, R16, $1, R2;da:;ADD	$1, R19, R16;MOVW	(R6)(R5), R19;ADD	$36, R19, R21;Dp;Acf;CMPW	R16, R21;BHI	c3;Bct;AmQ;MOVD	R21, R10;Hu;Lx;db:;AhC;Azz;Ahp;ADD	$8, R13, R13;Bcv;Bc6;MOVD	R7, R20;Dk;Hn;dc:;Fu;TBZ	$63, R1, dd;MOVW	R13, 180(RSP);An1;MOVW	R20, 144(RSP);MOVW	R19, 176(RSP);MOVW	R21, 148(RSP);Al;Aj;Ak;MOVD	216(RSP), R2;Bg;Dk;Gu;Kj;Hn;Hu;Il;MOVW	156(RSP), R10;Aag;Vq;MOVW	180(RSP), R13;MOVW	152(RSP), R14;AbJ;MOVD	208(RSP), R16;BaL;MOVW	176(RSP), R19;MOVW	144(RSP), R20;MOVW	148(RSP), R21;Bi;Aa;dd:;ADD	$6, R13, R22;Dt;ADD	$4, R13, R23;Fk;MOVWU	R13, R24;ADD	$20, R5, R25;Ho;As3;Bli;Bfr;AtB;CBNZW	R26, de;TBNZ	$0, R24, de;ADD	$45, R24, R30;Jb;BkM;TBZ	$0, R30, de;ADD	$44, R5, R30;Jb;MOVHU	(R6)(R30), R7;ORR	$256, R7, R7;MOVH	R7, (R6)(R30);Hn;de:;TBZ	$0, R24, dg;BcM;MOVBU	R22, R7;CBZW	R20, df;MOVWU	R22, R4;BlQ;BlT;ADD	R4>>8, R7, R4;MOVBU	R23, R7;JMP	di;df:;ADD	$4, R5, R26;Fe;MOVW	R7, (R6)(R26);ADD	$12, R5, R26;Fe;MOVBU	R23, R4;MOVW	R4, (R6)(R26);AwX;Bm;BlS;MOVW	R26, (R6)(R4);UBFX	$8, R22, $8, R4;Bc7;MOVD	R30, R22;Rb;JMP	dk;dg:;ADD	$44, R24, R22;Dt;BkL;TBZ	$7, R22, dh;ADD	$44, R5, R22;Dt;Blg;ORR	$128, R30, R30;MOVH	R30, (R6)(R22);dh:;ADD	$12, R24, R22;Dt;ADD	$8, R24, R30;Jb;ADD	$4, R24, R7;Aw;Ani;Anj;Rf;CBZW	R20, dj;ADD	$20, R24, R4;Bm;Ach;Awm;Bk;Re;ADD	$24, R24, R9;Be;Aay;ADD	R30, R4, R30;ADD	R7, R12, R12;ApP;CSEL	EQ, R22, ZR, R7;MOVD	R12, R4;MOVD	R9, R22;di:;ADD	$16, R5, R12;Bk;MOVW	(R6)(R12), R9;AkT;MOVW	R4, (R6)(R12);ADD	$24, R5, R9;Be;Aay;ADD	R22, R7, R7;ADD	R26, R30, R12;ADD	$4, R5, R22;Dt;Bk;CMPW	$0, R30;CSEL	EQ, R9, ZR, R9;AkS;Aw;ORR	R7<<32, R12, R7;MOVD	R7, (R6)(R25);Bfp;Il;Vq;Bc7;JMP	dl;dj:;ADD	$12, R5, R26;Fe;MOVW	R22, (R6)(R26);ADD	$8, R5, R22;Dt;MOVW	R30, (R6)(R22);ADD	$4, R5, R22;Dt;MOVW	R7, (R6)(R22);ADD	$24, R24, R22;Dt;ADD	$20, R24, R26;Fe;ADD	$16, R24, R30;Jb;Ani;AtC;Anj;dk:;ADD	$24, R5, R4;Bm;MOVW	R22, (R6)(R4);MOVW	R26, (R6)(R25);ADD	$16, R5, R4;Bm;MOVW	R30, (R6)(R4);dl:;ADD	R7, R30, R4;TBZ	$0, R24, do;SBFX	$5, R24, $1, R7;Ah6;AND	R22, R7, R7;ADD	$32, R5, R25;Ho;AtB;ADD	R26, R7, R7;Bh5;BjQ;ADD	$40, R5, R26;Fe;Beu;ADD	R23>>12, R4, R4;Adc;CMPW	R23, R26;BLO	dm;BaB;AND	R26, R24, R30;AyC;BNE	dm;ADD	$100, R7, R7;Bh5;dm:;ADD	$56, R5, R7;Aw;Rf;Aqe;Azy;TBZ	$3, R24, dn;Rb;JMP	e6;dn:;BlR;Rb;JMP	e4;do:;ADD	$28, R24, R7;Aw;ADD	$36, R24, R22;Dt;ADD	$40, R24, R23;Fk;Blj;Rf;Bfo;BaM;Aqd;BEQ	du;ADD	$45, R24, R12;Bk;Bas;TBZ	$1, R12, dp;BaJ;JMP	dq;dp:;ADD	$32, R24, R12;Bk;Re;dq:;ADD	$32, R5, R9;Be;MOVW	(R6)(R9), R3;ADD	R3, R12, R3;BhO;ADD	$40, R5, R12;Bk;Bla;CMPW	R17, R12;BLS	dx;AwN;Bk;Bas;TBNZ	$2, R12, dx;MOVD	$65535, R15;CMPW	R15, R25;BNE	dr;CBNZW	R26, dr;Rb;JMP	dy;dr:;TBZ	$0, R12, ds;ADD	$100, R3, R3;BhO;AbJ;JMP	dx;ds:;CBNZW	R26, dt;AbJ;JMP	dx;dt:;ADD	$48, R24, R12;Bk;Re;BaC;MADDW	R12, R3, R25, R3;BhO;AbJ;JMP	dx;du:;ADD	$20, R24, R25;Ho;Awm;Bk;ADD	$45, R24, R9;Be;AtA;Re;Bau;TBZ	$1, R9, dv;MOVD	$610, R9;JMP	dw;dv:;ADD	$32, R24, R9;Be;Aay;dw:;ADD	$32, R5, R3;Bs;MOVW	(R6)(R3), R15;Axt;Bjt;SUB	R12, R25, R12;ADD	R12, R9, R9;ADD	R15, R9, R9;SUB	$500, R9, R9;MOVW	R9, (R6)(R3);AbJ;dx:;MOVD	$65535, R15;dy:;ADD	R7, R4, R3;MOVW	(R6)(R22), R4;CBNZW	R4, dz;Ll;JMP	e0;dz:;ADD	$60, R24, R4;Bm;Ach;e0:;ADD	$60, R5, R7;Aw;Ajk;AkT;BhS;MOVW	(R6)(R22), R4;CBNZW	R4, e1;Ll;JMP	e2;e1:;ADD	$56, R24, R4;Bm;Ach;e2:;ADD	$56, R5, R7;Aw;Ajk;AkT;BhS;ADD	$44, R24, R7;Aw;MOVHU	(R6)(R7), R7;CMPW	R3, R19;CSEL	LO, R3, R19, R3;TBZ	$2, R7, e3;Il;Vq;AbJ;Ah6;Adc;MOVD	R7, R19;Qx;Ey;Bg;JMP	e8;e3:;Blh;Il;Vq;AbJ;Ah6;Adc;Qx;Ey;Bg;e4:;TSTW	$65535, R19;BEQ	e5;CBZW	R10, e5;ADD	R21<<1, R10, R19;Cg;As1;CBNZW	R25, ec;e5:;TBZ	$0, R24, e7;e6:;TBZ	$1, R24, e9;ADD	$56, R5, R19;Cg;Ko;MOVW	R7, (R6)(R19);AoY;Aw;MOVW	(R6)(R7), R19;Av4;MOVW	R19, (R6)(R7);UBFX	$2, R24, $1, R7;JMP	eb;e7:;AoX;Cg;AdT;e8:;TBNZ	$0, R19, ea;e9:;CBZW	R26, ef;AoY;ADD	$48, R24, R19;Cg;Atz;Aw;MOVW	(R6)(R7), R25;ADD	R19, R25, R19;MOVW	R19, (R6)(R7);ADD	$52, R24, R7;Aw;Rf;Zs;ea:;ADD	$56, R5, R19;Cg;ADD	$1, R7, R25;Au1;ADD	$48, R5, R19;Cg;Anh;Aky;Au1;AoX;Cg;AdT;UBFX	$1, R19, $1, R7;eb:;CBZW	R7, ef;Kv;Zs;ec:;ADD	$56, R5, R25;Ho;Ko;Bh5;AoY;Aw;MOVW	(R6)(R7), R25;Aky;MOVW	R25, (R6)(R7);MOVHU	(R6)(R19), R7;MOVD	R7, R19;MOVD	$65534, R25;SUB	R25, R19, R26;CBZW	R26, ef;ApS;BNE	ed;Kv;Zs;ed:;MOVW	(R6)(R16), R26;UBFIZ	$1, R7, $16, R7;ADD	R7, R19, R7;ADD	R7, R26, R7;Ko;Aw;Ah1;TBZ	$0, R7, ef;Kv;ee:;ADD	$52, R5, R19;Cg;Anh;ADD	R7, R25, R7;MOVW	R7, (R6)(R19);ef:;TBZ	$0, R24, eg;UBFX	$3, R24, $1, R5;JMP	ej;eg:;ADD	$44, R24, R7;Aw;MOVBU	(R6)(R7), R19;TBZ	$6, R19, eh;ADD	$44, R5, R19;Cg;As1;ORR	$64, R25, R25;AsX;eh:;ADD	$40, R24, R19;Cg;AdT;MOVD	$65535, R24;CMPW	R24, R19;BNE	ei;ADD	$42, R5, R19;Cg;Ur;AsX;ADD	$44, R5, R5;As;MOVHU	(R6)(R5), R19;ORR	$24, R19, R19;MOVH	R19, (R6)(R5);ei:;MOVHU	(R6)(R7), R7;UBFX	$2, R7, $1, R5;ej:;ADD	$1, R20, R7;MOVW	(R6)(R2), R19;AoM;Dy;Ajj;CMPW	R7, R20;BHI	db;Hn;Bcv;Gg;MOVD	R20, R10;Dk;Wr;ek:;ApN;Azz;Ahp;ADD	$8, R14, R14;Bcs;Bc6;MOVD	R12, R20;Dk;Vq;el:;Fu;TBZ	$63, R1, em;MOVW	R14, 188(RSP);MOVW	R10, 120(RSP);MOVW	R20, 160(RSP);MOVW	R19, 184(RSP);BhJ;Al;Aj;Ak;Al6;Bg;Dk;Al8;Kj;Hn;Hu;Il;AtU;Aag;Vq;At7;MOVW	188(RSP), R14;AbJ;MOVW	128(RSP), R16;MOVD	200(RSP), R17;MOVW	184(RSP), R19;MOVW	160(RSP), R20;MOVW	124(RSP), R21;Bi;Aa;em:;ADD	$6, R14, R22;Dt;ADD	$4, R14, R23;Fk;MOVWU	R14, R24;ADD	$20, R10, R25;Ho;As3;Bli;Bfr;AtB;CBNZW	R26, en;TBNZ	$0, R24, en;ADD	$45, R24, R30;Jb;BkM;TBZ	$0, R30, en;ADD	$44, R10, R30;Jb;MOVHU	(R6)(R30), R4;ORR	$256, R4, R4;MOVH	R4, (R6)(R30);Dk;en:;TBZ	$0, R24, ep;BcM;MOVBU	R22, R4;CBZW	R20, eo;MOVWU	R22, R12;BlQ;BlT;ADD	R12>>8, R4, R4;MOVBU	R23, R12;JMP	er;eo:;ADD	$4, R10, R26;Fe;MOVW	R4, (R6)(R26);ADD	$12, R10, R26;Fe;MOVBU	R23, R12;MOVW	R12, (R6)(R26);ADD	$8, R10, R12;Bk;BlS;MOVW	R26, (R6)(R12);UBFX	$8, R22, $8, R12;MOVD	R12, R30;MOVD	R30, R22;Rb;JMP	et;ep:;ADD	$44, R24, R22;Dt;BkL;TBZ	$7, R22, eq;ADD	$44, R10, R22;Dt;Blg;ORR	$128, R30, R30;MOVH	R30, (R6)(R22);eq:;ADD	$12, R24, R22;Dt;ADD	$8, R24, R30;Jb;ADD	$4, R24, R4;Bm;Ani;Anj;Ach;CBZW	R20, es;ADD	$20, R24, R12;Bk;Re;ADD	$16, R24, R9;Be;Aay;ADD	$24, R24, R8;Ax;Yb;ADD	R30, R12, R30;ADD	R4, R9, R4;AhA;CSEL	EQ, R22, ZR, R12;MOVD	R8, R22;er:;ADD	$16, R10, R9;Be;MOVW	(R6)(R9), R8;ADD	R8, R4, R4;MOVW	R4, (R6)(R9);ADD	$24, R10, R8;Ax;Yb;ADD	R22, R12, R9;ADD	R26, R30, R12;ADD	$4, R10, R22;Dt;Bk;CMPW	$0, R30;CSEL	EQ, R8, ZR, R8;ADD	R9, R8, R8;Ax;ORR	R8<<32, R12, R8;MOVD	R8, (R6)(R25);Bfq;Il;Bc7;Ve;Hu;JMP	eu;es:;ADD	$12, R10, R26;Fe;MOVW	R22, (R6)(R26);ADD	$8, R10, R22;Dt;MOVW	R30, (R6)(R22);ADD	$4, R10, R22;Dt;MOVW	R4, (R6)(R22);ADD	$24, R24, R22;Dt;ADD	$20, R24, R26;Fe;ADD	$16, R24, R30;Jb;Ani;AtC;Anj;et:;ADD	$24, R10, R12;Bk;MOVW	R22, (R6)(R12);MOVW	R26, (R6)(R25);ADD	$16, R10, R12;Bk;MOVW	R30, (R6)(R12);eu:;ADD	R4, R30, R4;TBZ	$0, R24, ex;SBFX	$5, R24, $1, R12;Ah6;AND	R22, R12, R12;ADD	$32, R10, R25;Ho;AtB;ADD	R26, R12, R12;Bhp;BjQ;ADD	$40, R10, R26;Fe;Beu;ADD	R23>>12, R4, R4;Adc;CMPW	R23, R26;BLO	ev;BaB;AND	R26, R24, R30;AyC;BNE	ev;ADD	$100, R12, R12;Bhp;ev:;ADD	$56, R10, R12;Bk;Re;Aqe;Azy;TBZ	$3, R24, ew;Rb;JMP	ff;ew:;BlR;Rb;JMP	fd;ex:;ADD	$28, R24, R12;Bk;ADD	$36, R24, R22;Dt;ADD	$40, R24, R23;Fk;Blj;Re;Bfo;BaM;Aqd;BEQ	f3;ADD	$45, R24, R9;Be;Bau;TBZ	$1, R9, ey;MOVD	$610, R9;JMP	ez;ey:;ADD	$32, R24, R9;Be;Aay;ez:;ADD	$32, R10, R8;Ax;AtD;Axa;Ag0;ADD	$40, R10, R11;Ca;Bk9;AlN;CMPW	R3, R11;BLS	f6;ADD	$44, R24, R11;Ca;Bar;TBNZ	$2, R11, f6;MOVD	$65535, R3;CMPW	R3, R25;BNE	f0;CBNZW	R26, f0;Rb;JMP	f7;f0:;TBZ	$0, R11, f1;ADD	$100, R9, R9;Ag0;AlN;JMP	f6;f1:;CBNZW	R26, f2;AlN;JMP	f6;f2:;ADD	$48, R24, R11;Ca;Ace;BaC;MADDW	R11, R9, R25, R9;Ag0;AlN;JMP	f6;f3:;ADD	$20, R24, R25;Ho;ADD	$16, R24, R9;Be;ADD	$45, R24, R8;Ax;AtA;Aay;MOVBU	(R6)(R8), R8;TBZ	$1, R8, f4;MOVD	$610, R8;JMP	f5;f4:;ADD	$32, R24, R8;Ax;Yb;f5:;ADD	$32, R10, R11;Ca;MOVW	(R6)(R11), R3;Axt;Bjt;SUB	R9, R25, R9;ADD	R9, R8, R8;Axw;SUB	$500, R3, R3;MOVW	R3, (R6)(R11);AlN;f6:;MOVD	$65535, R3;f7:;ADD	R12, R4, R4;Bfq;CBNZW	R8, f8;Fd;JMP	f9;f8:;ADD	$60, R24, R8;Ax;Yb;f9:;ADD	$60, R10, R9;Be;MOVW	(R6)(R9), R11;ADD	R11, R8, R8;Avd;Bfq;CBNZW	R8, fa;Fd;JMP	fb;fa:;ADD	$56, R24, R8;Ax;Yb;fb:;ADD	$56, R10, R9;Be;MOVW	(R6)(R9), R11;ADD	R11, R8, R8;Avd;ADD	$44, R24, R9;Be;Bev;Aqe;Azy;TBZ	$2, R9, fc;Bg;Aag;Ah6;Adc;MOVD	R9, R19;AsI;Hu;Il;JMP	fh;fc:;Blh;Bg;Il;Aag;Ah6;Adc;AsI;Hu;fd:;TSTW	$65535, R19;BEQ	fe;CBZW	R13, fe;ADD	R21<<1, R13, R19;Cg;As1;CBNZW	R25, fl;fe:;TBZ	$0, R24, fg;ff:;TBZ	$1, R24, fi;ADD	$56, R10, R19;Cg;AaR;Bho;ADD	$48, R10, R12;Bk;MOVW	(R6)(R12), R19;Av4;MOVW	R19, (R6)(R12);UBFX	$2, R24, $1, R12;JMP	fk;fg:;AoX;Cg;AdT;fh:;TBNZ	$0, R19, fj;fi:;CBZW	R26, fo;ADD	$48, R24, R12;Bk;Re;ADD	$48, R10, R19;Cg;Anh;ADD	R12, R25, R12;Bho;ADD	$52, R24, R12;Bk;Re;JMP	fn;fj:;ADD	$56, R10, R19;Cg;ADD	$1, R12, R25;Au1;ADD	$48, R10, R19;Cg;Anh;Aky;Au1;AoX;Cg;AdT;UBFX	$1, R19, $1, R12;fk:;CBZW	R12, fo;Wx;JMP	fn;fl:;ADD	$56, R10, R25;Ho;AaR;Bhp;ADD	$48, R10, R12;Bk;MOVW	(R6)(R12), R25;Aky;MOVW	R25, (R6)(R12);MOVHU	(R6)(R19), R12;MOVD	R12, R19;MOVD	$65534, R25;SUB	R25, R19, R26;CBZW	R26, fo;ApS;BNE	fm;Wx;JMP	fn;fm:;MOVW	(R6)(R17), R26;UBFIZ	$1, R12, $16, R12;ADD	R12, R19, R12;ADD	R12, R26, R12;AaR;Bk;Bas;TBZ	$0, R12, fo;Wx;fn:;ADD	$52, R10, R19;Cg;Anh;ADD	R12, R25, R12;Bho;fo:;TBZ	$0, R24, fp;UBFX	$3, R24, $1, R10;JMP	fs;fp:;AwN;Bk;MOVBU	(R6)(R12), R19;TBZ	$6, R19, fq;AwL;Cg;As1;ORR	$64, R25, R25;AsX;fq:;ADD	$40, R24, R19;Cg;AdT;MOVD	$65535, R24;CMPW	R24, R19;BNE	fr;ADD	$42, R10, R19;Cg;Ur;AsX;ADD	$44, R10, R10;Az;MOVHU	(R6)(R10), R19;ORR	$24, R19, R19;MOVH	R19, (R6)(R10);fr:;Bla;UBFX	$2, R12, $1, R10;fs:;ADD	$1, R20, R12;MOVW	(R6)(R2), R19;AoM;Dy;Ajj;Ay6;BHI	ek;Vq;Bcs;Gg;BcD;Dk;Kd;ft:;Tb;Ad;Ac;fu:;AdG;Ab;fv:;Tb;Ad;Ac;fw:;Aan;Ab;Fa

TEXT ·Fn274(SB), $240-28
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bx;Akx;Bo;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Eu;Aa;a0:;Og;AgQ;Bjq;Avl;Akb;Ag1;BbX;MOVW	(R7)(R10), R11;TBNZ	$0, R11, a1;ADD	$16, R11, R12;Bk;Ajm;ADD	$4, R11, R13;Cb;Bfu;ADD	$40, R11, R11;Ca;MOVHU	(R7)(R11), R11;ADD	R12, R13, R12;Ew;a1:;ADD	$6, R1, R13;Cb;MOVBU	(R7)(R13), R13;ADD	$7, R1, R14;Cv;MOVBU	(R7)(R14), R14;ADD	R13, R14, R12;UBFX	$8, R11, $8, R11;a2:;Bic;MOVW	R12, 124(RSP);AuM;SUB	$16, R8, R4;Bm;MOVW	R1, (R7)(R4);SUB	$16, R8, R3;Aul;BhU;SUB	$16, R4, R8;Vt;SUB	$4, R4, R4;Bm;MOVW	R3, (R7)(R4);AaQ;Bb;Bd;MOVD	$1814100, R2;Af;An;Bp;Apm;Em;Aa;Cr;Db;AtP;Px;MOVW	l3+20(FP), R1;CBNZW	R1, a3;MOVW	120(RSP), R1;a3:;MOVHU	R1, R6;MOVD	$65534, R7;Bju;CBNZW	R7, a4;Ja;MOVD	$1804800, R6;If;a4:;Kp;Ae1;Ja;MOVD	$1804801, R6;If;a5:;Ja;Aw2;Ax;Th;ADD	$4, R7, R9;Be;Xz;Ape;CMPW	R8, R6;BHS	a6;ADD	$56, R7, R8;Ax;Th;ADD	R6<<2, R8, R6;Ao;AdV;If;a6:;Df;a7:;Tt;ADD	$64, R1, R8;Awr;AkD;ADD	$64, R1, R11;Awq;ADD	$16, R1, R13;ADD	$20, R1, R14;ADD	$16, R1, R15;Ax;AsF;Be;BdJ;Az;MOVD	R10, 192(RSP);Ca;MOVD	R11, 184(RSP);Bk;MOVD	R12, 176(RSP);Cb;MOVD	R13, 168(RSP);Cv;Bch;Cw;Bcm;Ig;a8:;AaS;a9:;Bh2;Ce;TBZ	$63, R5, aa;Amw;Bd;Al;Aj;Ak;Tt;Aiu;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;Fn;Aa;aa:;MOVWU	R6, R16;MOVBU	(R4)(R16), R17;AiO;CMPW	$33, R19;BLE	af;CMPW	$92, R19;AcC;CMPW	$34, R19;Ug;ab:;Bcn;MOVW	(R4)(R11), R17;CMPW	$92, R17;AeH;MOVW	(R4)(R12), R17;MOVW	(R4)(R13), R19;Azf;AeH;Av3;MOVW	R19, (R4)(R12);Ef;AfN;MOVB	R19, (R4)(R17);Ip;ac:;Ag8;Bh;MOVD	$92, R2;Af;An;Apn;Bq;Aa;Cr;Db;Tt;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;Arg;AfN;ad:;MOVB	(R4)(R16), R16;Bco;MOVBU	R17, R2;MOVW	(R4)(R11), R17;Aqa;AeJ;MOVW	(R4)(R14), R17;MOVW	(R4)(R15), R20;CMPW	R17, R20;AeJ;ADD	$1, R17, R20;MOVW	R20, (R4)(R14);Ef;Az8;Dd;ae:;Ag8;Bh;Af;An;Apn;Bq;Aa;Cr;Db;Tt;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;AfN;Dd;af:;SUB	$9, R19, R16;CBZW	R16, aj;CMPW	$1, R16;Wb;CBZW	R19, ak;ag:;MOVW	(R4)(R8), R16;MOVB	R17, R19;MOVBU	R19, R2;CMPW	R16, R2;AcD;MOVW	(R4)(R9), R16;MOVW	(R4)(R10), R19;CMPW	R16, R19;AcD;ADD	$1, R16, R19;MOVW	R19, (R4)(R9);Da;MOVB	R17, (R4)(R16);AfN;Dd;ah:;Ag8;Bh;Af;An;Apn;Bq;Aa;Cr;Db;Tt;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;AfN;Dd;ai:;AvI;Hk;MOVD	$1793452, R1;Af;Dh;Ax4;Bq;Ba;Ge;Ch;Ei;MOVD	$1793452, R1;Ds;Biq;At;Ci;Af;An;He;Aff;Em;Aa;Cr;Db;Tt;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;AfN;Dd;aj:;AvI;Hk;MOVD	$1781251, R1;Af;Dh;Ax4;Bq;Ba;Ge;Ch;Ei;MOVD	$1781251, R1;Ds;Biq;At;Ci;Af;An;He;Aff;Em;Aa;Cr;Db;Tt;Acp;Ja;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;AfN;Dd;ak:;ADD	$64, R1, R6;Ao;AdV;CMPW	$34, R6;Yx;ADD	$20, R1, R6;Ao;Vk;AoB;Be;Xz;CMPW	R8, R9;Mi;al:;Ag8;Bh;MOVD	$34, R2;Af;An;Apn;Bq;Aa;Cr;Db;Tt;Ja;Fb;am:;AaT;MOVW	R9, (R4)(R6);MOVWU	R8, R6;MOVD	$34, R8;MOVB	R8, (R4)(R6);an:;Ais;Vk;TBNZ	$0, R8, ao;Awz;Be;Xz;CBNZW	R9, ap;ao:;Ce;Cu;MOVD	$17, R2;Jt;Ix;MOVD	$1776012, R1;Af;An;He;Aff;Em;Aa;Cr;Db;Ais;Vk;Tt;Ja;ap:;TBNZ	$0, R8, aq;ADD	$44, R8, R9;Be;AsZ;UBFX	$2, R9, $1, R9;Sc;aq:;UBFX	$3, R8, $1, R9;ar:;CBZW	R9, as;Ce;Cu;MOVD	$16, R2;Jt;Ix;MOVD	$1774940, R1;Af;An;He;Aff;Em;Aa;Cr;Db;Ais;Vk;Tt;Ja;as:;TBNZ	$0, R8, at;ADD	$44, R8, R9;Be;AsZ;UBFX	$5, R9, $1, R9;Ke;at:;UBFX	$4, R8, $1, R9;au:;CBZW	R9, av;Ce;Cu;MOVD	$25, R2;Jt;Ix;MOVD	$1806165, R1;Af;An;He;Aff;Em;Aa;Cr;Db;Ais;Vk;Tt;Ja;av:;Ant;Bjn;Az;MOVW	R8, (R4)(R10);TBZ	$0, R8, aw;Bjn;ORR	$2, R10, R10;Lu;aw:;ADD	$42, R8, R10;ax:;Az;Bk0;TBZ	$0, R8, ay;MOVW	l0+8(FP), R11;ADD	$5, R11, R12;Bk;Bal;SBFX	$5, R8, $1, R13;MOVD	$610, R14;AND	R14, R13, R13;UBFX	$4, R12, $4, R12;UBFX	$4, R8, $1, R8;No;Ar;Iz;Is;ay:;ADD	$44, R8, R11;Ca;MOVHU	(R4)(R11), R11;TBZ	$9, R11, az;BaJ;Hz;az:;ADD	$32, R8, R12;Bk;Atj;b0:;ADD	$36, R8, R13;Cb;Acd;CBZW	R13, b1;ADD	$56, R8, R13;Cb;Acd;Wr;b1:;Oj;b2:;ADD	$28, R8, R14;Cv;ADD	$64, R8, R15;Cw;Bem;Atk;UBFX	$5, R11, $1, R8;UBFX	$8, R11, $1, R11;Ar3;Ar2;MOVD	R12, R13;MOVD	R14, R12;b3:;SUB	$32, R9, R6;Ao;MOVW	R12, (R4)(R6);SUB	$36, R9, R6;Ao;MOVW	R15, (R4)(R6);SUB	$40, R9, R6;Ao;MOVW	R2, (R4)(R6);SUB	$44, R9, R6;Ao;BhM;SUB	$48, R9, R6;Ao;Bh9;SUB	$52, R9, R6;Ao;MOVW	R13, (R4)(R6);SUB	$56, R9, R6;Ao;MOVW	R10, (R4)(R6);SUB	$60, R9, R6;Ao;Aep;Ps;ADD	R8, R7, R8;Bh9;SUB	$64, R9, R6;Ao;Gl;SUB	$64, R9, R3;AaB;Bh0;Aks;Tr;Bje;Ao;BhM;Fx;Bb;MOVD	$1775824, R2;Af;An;Bp;Apm;Em;Aa;Cr;Db;Kl;Px;Ais;Tg;TBNZ	$0, R7, b4;ADD	$40, R7, R8;Ax;Am1;MOVD	$65535, R9;Alt;BNE	b4;ADD	$36, R7, R8;Ax;Th;CBNZW	R8, b4;ADD	$48, R7, R7;Aw;Aat;CBZW	R7, b4;MOVW	116(RSP), R6;SUB	$80, R6, R8;Ax;An3;SUB	$80, R6, R3;AaB;Au9;Aks;Tr;Bje;Ao;BhM;Fx;Bb;Tt;MOVD	$1813939, R2;Af;An;Bp;Apm;Em;Aa;Db;AgK;AnZ;Ais;b4:;Ce;Cu;MOVD	$1814353, R1;MOVD	$3, R2;Jt;Biq;Af;An;He;Aff;Em;Aa;Du;Bx;Ma;Vn;TBNZ	$0, R8, b5;Awz;Be;Aaw;CBZW	R9, b5;Bim;ADD	$66, R8, R8;Ax;Ai9;Bg;ADD	$36, R3, R10;Az;Am2;ADD	$84, R3, R11;Op;SUB	$88, R12, R13;SUB	$92, R12, R14;MULW	R10, R8, R8;MOVWU	R11, R10;Amn;MOVWU	R13, R11;Bb1;MOVWU	R14, R13;Bce;BgU;Avu;MOVD	R15, 184(RSP);Cm;Aq;Ll;Lf;b5:;BfO;MOVW	R1, 64(R0);Cl;Bt;b6:;Bf0;ADD	R16, R2, R2;Ajy;ADD	$8, R16, R4;Bg;Xg;Arq;Op;Al0;BgU;MOVD	184(RSP), R15;Mr;Pp;Jy;AjC;Ma;b7:;MOVW	R1, 128(RSP);MOVW	R2, 136(RSP);MOVW	R4, 132(RSP);Co;TBZ	$63, R6, b8;Aen;Asr;Bo;Al;Aj;Ak;At2;MOVW	136(RSP), R2;Bg;At9;Pk;Ma;Rn;Km;Xg;Arq;Op;Al0;BgU;MOVD	184(RSP), R15;Eu;Aa;b8:;MOVBU	(R5)(R7), R16;TBZ	$0, R16, b9;Ai3;Zo;b9:;MOVW	(R5)(R7), R16;ADD	$36, R16, R17;Ef;Atu;SUB	R17<<3, R16, R16;ba:;ADD	R4, R16, R16;MOVWU	R16, R17;MOVW	(R5)(R17), R19;TBNZ	$0, R19, bb;ADD	$44, R19, R19;Cg;Am4;UBFX	$2, R19, $1, R19;Abx;bb:;UBFX	$3, R19, $1, R19;bc:;MOVD	R17, 176(RSP);CBZW	R19, bd;AdP;Un;bd:;CBNZW	R8, be;AdP;Un;be:;MOVW	(R5)(R10), R19;ADD	R8<<1, R19, R19;Cg;Am4;Hp;bf:;MOVW	R16, 84(RSP);Bif;Co;Cl;Aam;MOVD	R19, R4;Qb;Af;An;He;AaM;CALL ·Fn274(SB);Aa;Ic;Fh;Arr;MOVW	128(RSP), R9;Ag0;Af1;Aee;Ag0;MOVD	184(RSP), R8;Mt;Ag0;AgQ;MOVW	R8, 96(RSP);SUB	$16, R8, R9;Akb;SUB	$4, R8, R8;Ax;AnQ;MOVW	R3, (R6)(R8);Rr;Cl;Tt;MOVD	$1814264, R2;Af;An;Bp;Apm;Em;Aa;Ic;Fh;AnU;Vt;MOVD	176(RSP), R8;Yb;TBNZ	$0, R8, bg;ADD	$16, R8, R2;Cd;Bfm;AkI;Ax;Yb;ADD	R2, R8, R2;Lg;bg:;Tq;ADD	$6, R8, R9;Be;Bau;ADD	$7, R8, R8;Ax;MOVBU	(R6)(R8), R8;ADD	R9, R8, R2;bh:;BfY;Hp;Km;CMPW	R8, R9;BNE	b6;Jy;Lv

TEXT ·Fn282(SB), $128-12
Dl;Dj;Dm;Dx;Yp;De;Al;Aj;Ak;Ag;Ds;Aa;a0:;CBNZW	R1, a1;Et;Eo;a1:;Cr;ADD	$60, R1, R5;As;Hb;CBZW	R6, a2;Aar;Jn;Ch;Bh;Jh;Hr;AcL;Er;Ap;Hl;Ct;Abm;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a2:;ADD	$68, R1, R6;Ao;Rq;AdO;ADD	$72, R1, R5;As;Hb;CBZW	R6, a3;Aar;Jn;Ch;Bh;Jh;Hr;AeQ;Er;Ap;Hl;Ct;Zf;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a3:;ADD	$80, R1, R6;Ao;Rq;AdO;ADD	$84, R1, R5;As;Hb;CBZW	R6, a4;Aar;Jn;Ch;Bh;Jh;Hr;AeP;Er;Ap;Hl;Ct;Wh;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a4:;ADD	$92, R1, R6;Ao;Rq;AdO;ADD	$96, R1, R5;As;Hb;CBZW	R6, a5;Aar;Jn;Ch;Bh;Jh;Hr;Abc;Er;Ap;Hl;Ct;Abk;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a5:;ADD	$104, R1, R6;Ao;Rq;AdO;ADD	$108, R1, R5;As;Hb;CBZW	R6, a6;Aar;Jn;Ch;Bh;Jh;Hr;AcJ;Er;Ap;Hl;Ct;Zd;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a6:;ADD	$116, R1, R6;Ao;Rq;AdO;ADD	$132, R1, R5;As;Hb;CBZW	R6, a7;Aar;Jn;Ch;Bh;Jh;Hr;BHS	as;Er;Ap;Hl;Ct;Abi;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a7:;ADD	$140, R1, R6;Ao;Rq;AdO;ADD	$120, R1, R5;As;Hb;CBZW	R6, a8;Aar;Jn;Ch;Bh;Jh;Hr;BHS	aq;Er;Ap;Hl;Ct;Zc;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a8:;ADD	$128, R1, R6;Ao;Rq;AdO;ADD	$144, R1, R5;As;Hb;CBZW	R6, a9;Aar;Jn;Ch;Bh;Jh;Hr;BHS	ao;Er;Ap;Hl;Ct;Ae6;Oh;Bz;Bo;Bw;Aa;Cr;Dx;Ag;Dv;a9:;ADD	$152, R1, R2;Cd;MOVW	ZR, (R4)(R2);AdO;Aet;Hk;Af;Dh;CALL Fn289(SB);Aa;Arj;Akm;Hk;Avp;ADD	$24, R2, R1;Af;Dh;CALL Fn289(SB);Aa;Dq;Ag;ADD	$52, R1, R3;Bs;Bn;Vi;CBZW	R5, aa;AiR;ADD	$48, R1, R6;Ao;Bds;Rc;MOVD	$8, R8;Ir;aa:;ADD	$48, R1, R3;Bs;Vi;CBZW	R5, ab;AdS;Pq;Au;Bb;Kh;Oa;Yy;Aa2;Cx;Nn;Jg;Pa;AiR;Bz;Bd;Bw;Aa;Dq;Bn;Ag;Xa;ab:;ADD	$56, R1, R5;As;Ake;Ai2;AmZ;Agu;Au;Bb;Ex;Dn;Wc;Ck;Ap;Hl;Ct;Ru;Bz;Bw;Ba;Ge;ac:;Ei;Bt;ad:;Ae;Av;Ad;Ac;ae:;Ab;af:;Bf;Bo;Ad;Ac;ag:;Ab;ah:;ADD	$12, R8, R8;ai:;Aj9;Aem;Au;TBZ	$63, R4, aj;Aj5;Ar9;Av;Al;Aj;Ak;Ag;Xb;Xa;AaF;Xm;Me;Tq;Cs;Aa;aj:;MOVW	(R2)(R6), R9;ADD	R9, R8, R9;Bjn;Az;BeF;CBZW	R11, ak;Bd2;BeI;Au;Bb;Alx;Ak1;BHS	am;Ea;Cx;Qy;Ek;Ae5;Akc;MOVD	R10, 88(RSP);Bz;Ta;Bw;Aa;Dq;Bn;Xa;Vi;Ag;Xm;Me;Tq;AgT;BbQ;ak:;MOVW	ZR, (R2)(R10);SUB	$4, R9, R9;Be;MOVD	ZR, (R2)(R9);Ko;CMPW	R7, R5;BHI	ah;Jp;al:;Bf;Bd;Ad;Ac;am:;Ab;an:;Ae;Av;Ad;Ac;ao:;Ab;ap:;Ae;Av;Ad;Ac;aq:;Ab;ar:;Ae;Av;Ad;Ac;as:;Ab;at:;Ae;Av;Ad;Ac;au:;Ab;av:;Ae;Av;Ad;Ac;aw:;Ab;ax:;Ae;Av;Ad;Ac;ay:;Ab;az:;Ae;Av;Ad;Ac;b0:;Ab;b1:;Ae;Av;Ad;Ac;b2:;Ab;Fa

TEXT ·Fn285(SB), $384-20
Dl;Dj;Dm;Dw;Bn;Je;Aei;Av;Al;Aj;Ak;Ag;Aq;Cs;Aa;a0:;Du;Aoz;Ao;Rd;Alc;Wg;ADD	$16, R2, R7;Aw;AhY;Avx;Aau;ADD	R10, R8, R8;MOVW	R8, (R5)(R9);AwV;Ca;Att;CMPW	R8, R12;BHI	a1;Aob;AlC;Kd;a1:;MOVWU	R8, R13;MOVB	(R5)(R13), R13;MOVBU	R13, R14;MOVW	R14, (R5)(R6);TBNZ	$31, R13, a2;Ib;Kc;a2:;SUB	R8, R12, R12;Ays;BNE	a3;Wx;Iq;a3:;CMNW	$32, R13;BHS	a5;CMNW	$62, R13;BHS	a4;Wx;Iq;a4:;AND	$31, R13, R12;MOVW	R12, (R5)(R6);Ci;Ip;a5:;CMNW	$17, R13;BLS	aa;SUB	$240, R14, R14;MOVW	R14, (R5)(R6);CMNW	$12, R13;BLS	a6;Wx;Iq;a6:;ADD	$1, R8, R13;Cb;BkF;MOVD	R13, R15;Cw;MOVD	·_consts+80(SB), R16;ADD	R15>>4, R16, R15;Cw;MOVB	(R5)(R15), R15;Cw;MOVW	R14, R16;AxS;LSR	R16, R15, R15;TBNZ	$0, R15, a7;Wx;Iq;a7:;AND	$63, R13, R13;ORR	R14<<6, R13, R13;Bhs;AyB;Abf;MOVD	$2, R12;Iq;a8:;ADD	$2, R8, R14;Cv;AlH;EOR	$-128, R14, R14;MOVBU	R14, R15;CMPW	$63, R15;BLS	a9;MOVD	$2, R12;Iq;a9:;MOVD	$3, R2;Eo;aa:;AND	$15, R13, R13;Bhs;MOVD	·_consts+72(SB), R14;Ao5;Cv;AlH;ADD	$1, R8, R15;Cw;Bap;Cv;UBFX	$5, R15, $3, R16;MOVW	R16, R16;LSR	R16, R14, R14;TBNZ	$0, R14, ab;Wx;Iq;ab:;AND	$63, R15, R14;Ah4;ac:;MOVBU	R14, R14;ORR	R13<<6, R14, R13;Bhs;Alm;Aa5;MOVD	R13, R12;ad:;ADD	R2, R8, R8;Ax;Qm;EOR	$-128, R8, R8;MOVBU	R8, R8;CMPW	$63, R8;BHI	ae;ORR	R12<<6, R8, R8;AgZ;ADD	$1, R2, R8;Kc;ae:;MOVD	R2, R12;af:;MOVD	$-1, R8;AgZ;MOVD	R12, R8;ag:;MOVB	R8, (R5)(R7);ah:;MOVD	R6, 312(RSP);Bhf;MOVD	R7, 304(RSP);MOVD	R9, 296(RSP);MOVD	R11, 288(RSP);ADD	$136, R1, R8;Ax;BdD;MOVW	ZR, (R5)(R8);ADD	$132, R1, R12;ADD	$140, R1, R13;ADD	$140, R1, R14;ADD	$140, R1, R15;ADD	$140, R1, R16;ADD	$140, R1, R17;ADD	$132, R1, R19;ADD	$140, R1, R20;MOVW	(R5)(R9), R2;Bk;MOVD	R12, 272(RSP);Cb;MOVD	R13, 264(RSP);Cv;MOVD	R14, 256(RSP);Cw;MOVD	R15, 248(RSP);Da;MOVD	R16, 240(RSP);Ef;MOVD	R17, 232(RSP);Cg;MOVD	R19, 224(RSP);Dy;MOVD	R20, 216(RSP);Ds;Bu;My;ai:;Eh;aj:;Bb;Fi;Nv;Bt;ak:;MOVW	R2, 108(RSP);Au;TBZ	$63, R4, al;Bg1;MOVD	R5, 320(RSP);Ae;Av;Al;Aj;Ak;Ag;Ad4;Bc;MOVD	320(RSP), R5;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Cs;Ajv;al:;MOVW	(R5)(R6), R21;TBNZ	$0, R0, at;CMPW	$92, R21;Abj;Atv;SUB	R2, R21, R22;MOVW	R22, 92(RSP);MOVW	(R5)(R8), R23;ADD	R23, R22, R24;MOVW	(R5)(R20), R25;MOVW	(R5)(R19), R30;Afq;Wd;MOVW	R21, 116(RSP);MOVW	R23, 164(RSP);MOVW	R24, 160(RSP);CBNZW	R30, am;MOVD	·_consts+48(SB), R25;MOVW	(R5)(R25), R5;Au;Fc;Bks;CMP	R25, R5;BHS	dk;Ea;Kg;Oi;Qf;BNE	dj;Bz;Ae;Age;Bw;Ba;Cn;Cy;Fb;am:;MOVD	·_consts+56(SB), R25;MOVW	(R5)(R25), R5;Au;Fc;Bks;CMP	R25, R5;BHS	di;Ea;Kg;Vg;Qf;BNE	dh;Gs;Ae;MOVD	R30, R1;MOVD	R24, R2;Ga;Bc;Br;By;Cq;Bv;Cc;an:;Al8;Bgd;Rp;Aai;Vj;MOVW	164(RSP), R9;Alt;BHI	ao;Ag;Ad4;Ni;Nh;Li;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Bdg;MOVW	116(RSP), R21;Auv;MOVD	R9, R23;Eq;MOVD	R0, R30;Bc;Mo;Hh;ao:;MOVD	R3, 368(RSP);Bg3;BcZ;SUB	R9, R8, R3;AxC;ADD	R9, R0, R4;At;Gg;Af;An;Bp;Hq;Ag;Ad4;Bc;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;MOVW	116(RSP), R21;Auv;MOVW	164(RSP), R23;MOVD	368(RSP), R5;MOVW	88(RSP), R30;MOVD	168(RSP), R4;ap:;CMPW	R21, R2;AcG;MOVW	R30, 156(RSP);MOVD	R5, 360(RSP);Bc2;ADD	R23, R30, R21;CBNZW	R2, aq;CBZW	R22, ar;Ae;AdF;Ar;BcK;Af;An;Bp;Wj;Ag;Bc;Air;MOVD	360(RSP), R5;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Auv;MOVW	156(RSP), R30;Sc;aq:;CBZW	R22, ar;Ae;AdF;BcK;Af;An;Bp;Hq;Ag;Bc;Air;MOVD	360(RSP), R5;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Auv;MOVW	156(RSP), R30;ar:;MOVW	R30, (R5)(R19);MOVW	(R5)(R8), R21;Axs;Aj1;Atv;ADD	$1, R21, R2;Cz;Ac4;as:;CMPW	$10, R21;BEQ	c8;CMPW	$34, R21;BEQ	c1;Bu;Ac4;at:;SUB	$110, R21, R22;MOVW	(R5)(R8), R23;MOVW	(R5)(R12), R24;CMPW	$3, R22;BGT	ay;CBNZW	R22, ax;Acw;MOVW	(R5)(R17), R22;Kq;Abc;AkQ;Kq;Aqp;Ap4;Aib;Aqm;MOVW	R2, 148(RSP);CBNZW	R24, au;Ai5;AdX;Au;Fc;Ac5;AcU;BHS	dc;Ea;Kg;Oi;Qf;BNE	db;Gs;Ae;Bl;Ga;Ba;Cn;Cy;Mz;au:;AmY;AdX;Au;Fc;Ac5;AcU;BHS	da;Ea;Kg;Vg;Qf;BNE	d9;Gs;Ae;Age;Ga;Bc;Br;By;Cq;Bv;Cc;av:;Adq;Lm;Nt;Aai;Atf;Acw;Ag;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Eq;Amm;Iy;aw:;Aj1;AnY;Ao7;Dp;AlL;Az9;Lg;ax:;CMPW	$0, R22;BGT	ba;Oc;ay:;CMPW	$4, R22;BNE	b2;Acw;MOVW	(R5)(R16), R22;Kq;BHS	b1;AkQ;Kq;Aqp;Ap4;Aib;Aqm;MOVW	R2, 144(RSP);CBNZW	R24, az;Ai5;AdX;Au;Fc;Ac5;AcU;BHS	d8;Ea;Kg;Oi;Qf;BNE	d7;Gs;Ae;Bl;Ga;Ba;Cn;Cy;Hz;az:;AmY;AdX;Au;Fc;Ac5;AcU;BHS	d6;Ea;Kg;Vg;Qf;BNE	d5;Gs;Ae;Age;Ga;Bc;Br;By;Cq;Bv;Cc;b0:;Kj;AaA;Nt;Aai;Atf;Acw;Ag;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Eq;Amm;Iy;b1:;Aj1;AnY;Ao7;Dp;MOVD	$13, R22;Az9;AlL;Lg;b2:;CMPW	$5, R22;BEQ	ba;CMPW	$6, R22;BNE	b6;Acw;MOVW	(R5)(R15), R22;Kq;BHS	b5;AkQ;Kq;Aqp;Ap4;Aib;Aqm;BhF;CBNZW	R24, b3;Ai5;AdX;Au;Fc;Ac5;AcU;BHS	d4;Ea;Kg;Oi;Qf;BNE	d3;Gs;Ae;Bl;Ga;Ba;Cn;Cy;Mm;b3:;AmY;AdX;Au;Fc;Ac5;AcU;BHS	d2;Ea;Kg;Vg;Qf;BNE	d1;Gs;Ae;Age;Ga;Bc;Br;By;Cq;Bv;Cc;b4:;AbT;Any;Nt;Aai;Atf;Acw;Ag;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Eq;Amm;Iy;b5:;Aj1;AnY;Ao7;Dp;MOVD	$9, R22;Az9;AlL;Lg;b6:;CMPW	$48, R21;Ae7;Acw;MOVW	(R5)(R14), R22;Kq;BHS	b9;AkQ;Kq;Aqp;Ap4;Aib;Aqm;MOVW	R2, 136(RSP);CBNZW	R24, b7;Ai5;AdX;Au;Fc;Ac5;AcU;BHS	d0;Ea;Kg;Oi;Qf;BNE	cz;Gs;Ae;Bl;Ga;Ba;Cn;Cy;Lw;b7:;AmY;AdX;Au;Fc;Ac5;AcU;BHS	cy;Ea;Kg;Vg;Qf;BNE	cx;Gs;Ae;Age;Ga;Bc;Br;By;Cq;Bv;Cc;b8:;Bbo;AjA;Nt;Aai;Atf;Acw;Ag;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Eq;Amm;Iy;b9:;Aj1;AnY;Ao7;Dp;MOVB	ZR, (R5)(R21);AlL;Lg;ba:;MOVBU	(R5)(R7), R21;BhI;ADD	R23, R21, R2;MOVW	(R5)(R13), R22;MOVW	(R5)(R9), R25;CMPW	R2, R22;BHS	be;MOVW	R23, 112(RSP);MOVW	R25, 124(RSP);MOVW	R2, 80(RSP);CBNZW	R24, bb;MOVD	·_consts+48(SB), R22;MOVW	(R5)(R22), R5;Au;Fc;Bkr;CMP	R22, R5;BHS	cw;Ea;Kg;Oi;Qf;BNE	cv;Gs;Ae;Bl;Ga;Ba;Cn;Cy;Abx;bb:;Bd1;MOVW	(R5)(R22), R5;Au;Fc;Bkr;CMP	R22, R5;BHS	cu;Ea;Kg;Vg;Qf;BNE	ct;Gs;Ae;Age;Ga;Bc;Br;By;Cq;Bv;Cc;bc:;Adu;Acp;Rp;Aai;Vj;AtQ;Alt;BHI	bd;Ag;Ni;Nh;Li;Mo;Kz;Mb;Su;Bde;Ss;Sr;Sq;Sp;So;Ng;Acj;MOVW	112(RSP), R23;MOVW	124(RSP), R25;Eq;Amm;Iy;Sd;bd:;MOVD	R3, 336(RSP);Bg0;Bc0;SUB	R9, R8, R3;AxC;ADD	R9, R0, R4;At;Gg;Af;An;Bp;Hq;Ag;Bc;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Acj;MOVW	112(RSP), R23;MOVW	124(RSP), R25;ArI;MOVW	100(RSP), R24;Arp;be:;CBZW	R21, bg;MOVW	R24, 76(RSP);MOVD	R5, 328(RSP);MOVD	R4, 176(RSP);ADD	R23, R24, R22;CBNZW	R25, bf;Ae;AbZ;Ar;BcH;Af;An;Bp;Wj;Ag;Bc;MOVD	176(RSP), R4;MOVD	328(RSP), R5;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Acj;BgN;Se;bf:;Ae;AbZ;MOVD	R25, R2;BcH;Af;An;Bp;Hq;Ag;Bc;MOVD	176(RSP), R4;MOVD	328(RSP), R5;Ni;Nh;Li;Mo;Kz;Mb;Su;St;Ss;Sr;Sq;Sp;So;Ng;Acj;BgN;bg:;AnY;MOVW	(R5)(R8), R22;Axq;Aj1;AlL;bh:;Atv;MOVBU	(R5)(R7), R23;ADD	R21, R23, R2;Bu;bi:;Atv;MOVBU	(R5)(R7), R22;Axq;MOVW	R21, (R5)(R9);MOVW	(R5)(R11), R22;Kq;BHI	bj;Aob;AlC;Zq;bj:;MOVWU	R21, R23;MOVB	(R5)(R23), R23;MOVBU	R23, R24;MOVW	R24, (R5)(R6);TBNZ	$31, R23, bk;AqR;AbA;bk:;SUB	R21, R22, R25;CMPW	$1, R25;Afb;Kq;Wy;Qk;bl:;CMNW	$32, R23;BHS	bn;CMNW	$62, R23;AeV;Kq;Wy;Qk;bm:;AND	$31, R23, R23;AnX;Adb;Uo;bn:;CMNW	$17, R23;BLS	bs;SUB	$240, R24, R24;MOVW	R24, (R5)(R6);CMNW	$12, R23;BLS	bo;Kq;Wy;Qk;bo:;ADD	$1, R21, R23;Fk;BkH;BcM;Jb;MOVD	·_consts+80(SB), R26;ADD	R30>>4, R26, R30;Jb;MOVB	(R5)(R30), R30;Jb;MOVW	R24, R26;AND	$31, R26, R26;LSR	R26, R30, R30;Kq;TBNZ	$0, R30, bp;Wy;Qk;bp:;AND	$63, R23, R23;ORR	R24<<6, R23, R23;AnX;CMPW	$2, R25;BNE	bq;Kq;MOVD	$2, R25;Qk;bq:;ADD	$2, R21, R24;Fq;Baq;EOR	$-128, R24, R24;MOVBU	R24, R30;CMPW	$63, R30;BLS	br;Kq;MOVD	$2, R25;Qk;br:;MOVD	$3, R26;Ks;bs:;AND	$15, R23, R23;AnX;MOVD	·_consts+72(SB), R24;ADD	R23, R24, R24;Fq;Baq;ADD	$1, R21, R30;Jb;MOVBU	(R5)(R30), R30;Fq;UBFX	$5, R30, $3, R26;MOVW	R26, R26;LSR	R26, R24, R24;Kq;TBNZ	$0, R24, bt;Wy;Qk;bt:;AND	$63, R30, R24;MOVD	$2, R26;bu:;MOVBU	R24, R24;Blz;AnX;Azj;BEQ	bx;bv:;ADD	R26, R21, R24;Fq;Baq;EOR	$-128, R24, R24;MOVBU	R24, R24;CMPW	$63, R24;BHI	bw;Blz;AnX;ADD	$1, R26, R23;Kq;AbA;bw:;Kq;MOVD	R26, R25;Qk;bx:;Kq;by:;Ac9;MOVW	R21, (R5)(R6);MOVD	R25, R23;bz:;MOVB	R23, (R5)(R7);c0:;BHI	ak;JMP	c9;c1:;ADD	$132, R1, R10;Az;BbY;Bfg;SUB	R2, R12, R13;MOVW	R13, 96(RSP);MOVW	(R5)(R8), R14;ADD	R14, R13, R15;ADD	$140, R1, R16;Da;MOVW	(R5)(R16), R17;MOVW	(R5)(R10), R1;CMPW	R15, R17;BHS	c5;MOVW	R12, 120(RSP);AuT;MOVW	R15, 68(RSP);MOVD	R16, 264(RSP);CBNZW	R1, c2;AsT;MOVW	(R5)(R17), R5;Au;Fc;Bkq;CMP	R17, R5;BHS	dg;Ea;Kg;Fr;Gq;BNE	df;Bz;Ae;AiN;Bw;Ba;Cn;Cy;JMP	c3;c2:;Bd0;MOVW	(R5)(R17), R5;Au;Fc;Bkq;CMP	R17, R5;BHS	de;Ea;Kg;Vg;Qf;BNE	dd;Gs;Ae;Aal;Ga;Bc;Br;By;Cq;Bv;Cc;c3:;Adu;Aun;Rp;Bbr;Anb;AjQ;Lt;BHI	c4;Ad4;Ni;Nh;Mo;Adw;Mb;BfR;Auy;MOVD	R8, R14;Eq;Bi;Bc;Li;JMP	c5;c4:;MOVD	R3, 352(RSP);AnV;MOVD	R4, 200(RSP);SUB	R8, R7, R3;AxC;ADD	R8, R0, R4;At;Gg;Af;An;Bp;Hq;Ad4;Bc;Ni;Nh;Li;Mo;Adw;Mb;BfR;Auy;AnK;MOVD	352(RSP), R5;Acq;MOVD	200(RSP), R4;c5:;Alm;BEQ	c7;MOVW	R1, 152(RSP);Ast;Bc1;ADD	R14, R1, R12;CBNZW	R2, c6;CBZW	R13, c7;Ae;AiK;Ar;Bcg;Af;An;Bp;Wj;Bf8;Bc;AbQ;Af7;Ni;Nh;Li;Mo;Adw;Mb;Auy;JMP	c7;c6:;CBZW	R13, c7;Ae;AiK;Bcg;Af;An;Bp;Hq;Bf8;Bc;AbQ;Af7;Ni;Nh;Li;Mo;Adw;Mb;Auy;c7:;AuE;MOVW	(R5)(R8), R1;Axb;MOVW	R1, (R5)(R8);Bu;JMP	cb;c8:;AlC;JMP	ca;c9:;AlC;ca:;Bha;Cz;cb:;MOVW	(R5)(R9), R1;MOVBU	(R5)(R7), R2;ADD	R1, R2, R1;MOVW	R1, (R5)(R9);MOVW	(R5)(R11), R2;CMPW	R1, R2;BHI	cc;Aob;AlC;Up;cc:;Ag2;MOVB	(R5)(R8), R8;Bax;MOVW	R9, (R5)(R6);TBNZ	$31, R8, cd;Eh;El;cd:;SUB	R1, R2, R2;Abp;BNE	ce;Ci;AbD;ce:;Ayp;BHS	cg;Ayq;BHS	cf;Ci;AbD;cf:;AND	$31, R8, R2;MOVW	R2, (R5)(R6);Ada;Afv;cg:;Ayo;BLS	cl;Bjb;MOVW	R9, (R5)(R6);Ayn;BLS	ch;Ci;AbD;ch:;AvY;Ax;Qm;Ab4;Az;Bd4;Aw9;Az;MOVB	(R5)(R10), R10;Az;Bin;AkU;Az2;TBNZ	$0, R10, ci;Ci;AbD;ci:;AxU;BiO;AgZ;CMPW	$2, R2;Gn;Ah4;AbD;cj:;ADD	$2, R1, R9;Be;AhZ;AzD;Ah2;AyR;BLS	ck;Ah4;AbD;ck:;MOVD	$3, R10;Wt;cl:;AxO;AgZ;Bd3;AxI;Be;AhZ;ADD	$1, R1, R10;Az;Ban;Be;BjK;Bhk;Az3;TBNZ	$0, R9, cm;Ci;AbD;cm:;AxT;MOVD	$2, R10;cn:;AqO;BiN;AgZ;Azh;BEQ	cq;Ab5;co:;ADD	R10, R1, R1;Bj;MOVBU	(R5)(R1), R1;EOR	$-128, R1, R1;MOVBU	R1, R1;CMPW	$63, R1;BHI	cp;ORR	R2<<6, R1, R1;Bg5;AvZ;El;cp:;Qw;cq:;AqP;Bg5;Bl;cr:;MOVB	R1, (R5)(R7);cs:;Bi;Ae;Ih;ct:;Av;Ad;Ac;cu:;AdG;Ab;cv:;Av;Ad;Ac;cw:;AdG;Ab;cx:;Av;Ad;Ac;cy:;Aan;Ab;cz:;Av;Ad;Ac;d0:;Aan;Ab;d1:;Av;Ad;Ac;d2:;Aan;Ab;d3:;Av;Ad;Ac;d4:;Aan;Ab;d5:;Av;Ad;Ac;d6:;Aan;Ab;d7:;Av;Ad;Ac;d8:;Aan;Ab;d9:;Av;Ad;Ac;da:;Aan;Ab;db:;Av;Ad;Ac;dc:;Aan;Ab;dd:;Av;Ad;Ac;de:;AdD;Ab;df:;Ad;Ac;dg:;AdD;Ab;dh:;Av;Ad;Ac;di:;MOVD	R25, R0;Ab;dj:;Av;Ad;Ac;dk:;MOVD	R25, R0;Ab;Fa

TEXT ·Fn286(SB), $256-20
Dl;Dj;Dm;Dw;Dx;Yp;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;AkB;As;Bdb;Hb;Akt;Ak5;BHS	a1;Hj;Ew;a1:;Aet;Hk;Bo;Af;Dh;App;Bq;Ba;Iu;Ge;Ez;Sa;At;Ag;Aq;Jw;Ju;a2:;CBNZW	R6, a3;Hb;Alj;BEQ	a3;CMPW	$45, R6;Oz;a3:;Ot;Bdo;Pr;BhU;Mk;a4:;Bh;Cz;Nv;Bt;a5:;At;Ag;Aq;Ajt;Pi;a6:;Ch;TBZ	$63, R3, a7;De;Al;Aj;Ak;Aq;Ds;Aa;a7:;Ch;Bh;Bl;Af;Dh;Uj;Bq;Aa;Dq;Dx;AbQ;Xx;Aet;Hk;Af;Dh;Ax1;Bq;Ba;Ge;CBZW	R0, a8;At;Ag;Aq;Ajt;Ju;Pi;Mk;a8:;Iu;Ju;Hb;Bjg;Abq;BHS	a9;At;Ag;Aq;Ajt;Pi;Mk;a9:;Alj;AcB;AyT;Wa;CMPW	$33, R6;Abk;aa:;Pi;Tg;Avq;Awn;Be;MOVD	R9, 176(RSP);MOVBU	(R4)(R9), R10;ADD	R7, R10, R7;Gl;ADD	$8, R8, R10;Az;BbV;Ath;CMPW	R7, R11;AeO;Avn;MOVB	ZR, (R4)(R9);Sc;ab:;MOVWU	R7, R12;MOVB	(R4)(R12), R12;MOVBU	R12, R13;MOVW	R13, (R4)(R5);TBNZ	$31, R12, ac;Kv;Hs;ac:;SUB	R7, R11, R11;Rx;Ru;Us;Hh;ad:;CMNW	$32, R12;BHS	af;CMNW	$62, R12;Wc;Us;Hh;ae:;AND	$31, R12, R11;AuK;Cz;Fb;af:;CMNW	$17, R12;BLS	ak;SUB	$240, R13, R13;MOVW	R13, (R4)(R5);CMNW	$12, R12;BLS	ag;Us;Hh;ag:;ADD	$1, R7, R12;Bk;Bal;MOVD	R12, R14;Cv;MOVD	·_consts+80(SB), R15;ADD	R14>>4, R15, R14;Cv;MOVB	(R4)(R14), R14;Cv;MOVW	R13, R15;AxR;LSR	R15, R14, R14;TBNZ	$0, R14, ah;Us;Hh;ah:;AND	$63, R12, R12;ORR	R13<<6, R12, R12;Bhm;ApV;Wg;AqS;Hh;ai:;ADD	$2, R7, R13;Cb;BkE;EOR	$-128, R13, R13;MOVBU	R13, R14;CMPW	$63, R14;BLS	aj;AqS;Hh;aj:;AfK;Jr;ak:;AND	$15, R12, R12;Bhm;MOVD	·_consts+72(SB), R13;ADD	R12, R13, R13;Cb;BkE;ADD	$1, R7, R14;Cv;MOVBU	(R4)(R14), R14;Cb;UBFX	$5, R14, $3, R15;MOVW	R15, R15;LSR	R15, R13, R13;TBNZ	$0, R13, al;Us;Hh;al:;AND	$63, R14, R13;AfI;am:;MOVBU	R13, R13;ORR	R12<<6, R13, R12;Bhm;Ay3;AeK;Bcb;an:;Aw6;Aw;AqL;EOR	$-128, R7, R7;MOVBU	R7, R7;CMPW	$63, R7;BHI	ao;ORR	R11<<6, R7, R7;Aj8;ADD	$1, R0, R7;Hs;ao:;Xn;ap:;Baz;Aj8;Bb4;aq:;MOVB	R7, (R4)(R9);ar:;Fp;ADD	$24, R5, R1;MOVW	R1, 124(RSP);Pr;BiW;Lj;Ack;SUB	R5, R4, R3;At;Mc;Af;An;Bp;Ax2;Em;Dr;Jv;Pz;ADD	$84, R6, R7;Aw;Bdw;ADD	$88, R6, R8;Ax;MOVD	R8, 152(RSP);On;AaU;ADD	$92, R6, R11;Ca;MOVD	R11, 144(RSP);Att;MOVD	168(R4), R13;MOVW	(R5)(R7), R1;Ay1;AcJ;AgX;ADD	R12, R12, R3;CMPW	R10, R3;CSINC	HI, R3, R9, R3;AhH;AfM;CSEL	HI, R3, R9, R3;MOVW	R3, 120(RSP);AzU;CBNZW	R1, as;AmX;Aav;SUB	$1, R13, R9;MOVD	R9, 168(R4);Bkz;Lq;BHS	ev;Apa;Es;Fr;Lc;BNE	eu;Ai;Bf;Bl;Ah;Ba;Cn;Cy;Js;as:;Ai7;Aav;SUB	$1, R13, R9;MOVD	R9, 168(R4);Bkz;Lq;BHS	et;Apa;Es;MOVD	Ty5(SB), R9;Zi;BNE	es;Ai;Bf;Ah;Bc;Br;By;Cq;Bv;Cc;at:;Lz;AgM;Nt;Aih;MOVW	(R3)(R7), R9;AaU;Pz;Od;Nd;Adf;Eq;Bi;Asn;Tp;Pn;au:;MOVW	R10, (R5)(R8);MOVW	R1, (R5)(R7);ADD	R9<<3, R1, R2;Aki;AfJ;MOVW	R9, (R5)(R3);Ow;Cd;MOVW	R0, (R5)(R2);Lu;av:;At;Gc;aw:;Pz;Od;Nd;Adf;Asn;Eq;Pn;ax:;SUB	$1, R13, R1;TBZ	$63, R1, ay;Bdc;Bf;Al;Aj;Ak;Dr;Aiq;Bi;ay:;Aip;AgD;Ln;AiS;Bf;Bl;Af;Dh;Ax0;Bq;Ba;Ge;CBNZW	R0, az;Iu;Ju;Hb;AyQ;Mw;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Aa;Dq;Dx;Ml;az:;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Dr;Jv;MOVD	168(R4), R13;Pz;Od;Nd;Adf;Lu;b0:;At;Cq;Bv;b1:;Ako;Bjy;BcA;Al;Aj;Ak;Al6;Bi;Aa;b2:;Qr;Vh;CBZW	R4, er;AcW;BEQ	eq;Aer;Hk;Am;Af;Dh;Uj;Bq;Ba;Cn;Cy;CBNZW	R0, b0;Le;b3:;Ako;TBZ	$63, R1, b4;AiT;At;Al;Aj;Ak;Ba;Ads;Ju;Bi;b4:;Agz;CMPW	$34, R3;AeN;CMPW	$64, R3;Abn;Qq;MOVW	(R4)(R3), R6;Adl;MOVBU	(R4)(R7), R8;Acz;MOVW	R6, (R4)(R3);Adj;Vl;CMPW	R6, R9;BHI	b5;Avn;Baf;JMP	bl;b5:;MOVWU	R6, R10;Az6;Bav;AuK;TBNZ	$31, R10, b6;Hj;Na;b6:;SUB	R6, R9, R9;Mx;AcP;AbI;Kf;b7:;CMNW	$32, R10;BHS	b9;CMNW	$62, R10;BHS	b8;AbI;Kf;b8:;AND	$31, R10, R9;An7;Cz;Lg;b9:;CMNW	$17, R10;BLS	be;SUB	$240, R11, R11;AuK;CMNW	$12, R10;Ae0;AbI;Kf;ba:;ADD	$1, R6, R10;Az;Baj;AdC;Bk;MOVD	·_consts+80(SB), R13;ADD	R12>>4, R13, R12;Bk;MOVB	(R4)(R12), R12;Bk;Bhl;AkV;LSR	R13, R12, R12;TBNZ	$0, R12, bb;AbI;Kf;bb:;AND	$63, R10, R10;ORR	R11<<6, R10, R10;Bg9;Afl;BNE	bc;AfJ;Kf;bc:;ADD	$2, R6, R11;Ca;Bak;EOR	$-128, R11, R11;MOVBU	R11, R12;CMPW	$63, R12;BLS	bd;AfJ;Kf;bd:;AfK;Se;be:;AND	$15, R10, R10;Bg9;MOVD	·_consts+72(SB), R11;ADD	R10, R11, R11;Ca;Bak;ADD	$1, R6, R12;Bk;Bal;Ca;UBFX	$5, R12, $3, R13;MOVW	R13, R13;LSR	R13, R11, R11;TBNZ	$0, R11, bf;AbI;Kf;bf:;AND	$63, R12, R11;AfI;bg:;MOVBU	R11, R11;ORR	R10<<6, R11, R10;Bg9;CMPW	R9, R0;BEQ	bj;Amp;bh:;Aw5;Ao;Zx;EOR	$-128, R6, R6;AqN;AyT;BHI	bi;ORR	R9<<6, R6, R6;Aj7;ADD	$1, R0, R6;Na;bi:;Mp;bj:;MOVD	$-1, R6;Aj7;Te;bk:;MOVB	R6, (R4)(R7);bl:;Hb;SUB	$48, R6, R9;CMPW	$10, R9;AeV;Cz;Lx;bm:;Ln;Ei;At;Bo;Af;Dh;App;Bq;Ba;Iu;Uu;Ez;CSET	NE, R3;Ju;Adl;Adj;Ae;Qq;bn:;CBNZW	R0, bo;Hb;Alj;BEQ	bo;CMPW	$45, R6;BNE	c6;bo:;Atp;MOVW	R4, 132(RSP);JMP	dq;bp:;CMPW	$41, R3;BEQ	c8;SUB	$48, R3, R6;Ak4;AeW;Jt;Qj;bq:;Vz;Gf;At;De;Af;Dh;App;Bq;Ba;Iu;Uu;Ez;CSET	NE, R3;Ju;br:;CBNZW	R3, bs;Agz;CMPW	$95, R3;BEQ	bs;CMPW	$45, R3;BNE	c7;bs:;Qq;Atp;Au3;JMP	de;bt:;Ln;Ei;At;Ag;Aq;Af;An;CALL ·Fn285(SB);Bq;Bc;Xf;CBNZW	R0, cp;Af5;Pz;ADD	$132, R6, R7;Aw;MOVW	(R5)(R7), R2;ADD	$136, R6, R6;Ao;AgF;Au;Fc;Ae;AtZ;Gk;Af;An;Bp;Ax2;Em;Dr;Jv;AfT;Rd;Aex;Adg;Aau;Bbb;Ut;Be6;Rz;AcM;AuD;ADD	R10, R10, R3;Aqj;Bj5;AhH;AbK;CSEL	HI, R3, R7, R3;BhR;AzU;CBNZW	R1, bu;Agn;Vm;AvE;AiZ;Aqy;Afi;BHS	cv;Ahq;Es;Fr;Lc;BNE	cu;Ai;Bf;Bl;Ah;Ba;Cn;Cy;Uo;bu:;Ai6;Vm;AvE;AiZ;Aqy;Afi;BHS	ct;Ahq;Es;BdN;Rw;BNE	cs;Ai;Bf;Ah;Bc;Br;By;Cq;Bv;Cc;bv:;Lz;Aux;Avh;Xd;BeP;Aex;Te;Adg;Ut;Eq;Bi;Amx;Aup;Pn;bw:;AgZ;MOVW	R1, (R5)(R12);ADD	R7<<3, R1, R2;bx:;Aki;MOVD	$2, R7;Avb;by:;Ow;Cd;MOVW	R0, (R5)(R2);Zq;bz:;AfT;Adg;Ut;Amx;Eq;Pn;c0:;SUB	$1, R11, R1;AvU;Bdc;Bf;Al;Aj;Ak;Dr;Aiq;Bi;c1:;Aip;AgD;Ln;AiS;Bf;Bl;Af;Dh;Ax0;Bq;Ba;Ge;CBNZW	R0, c2;Iu;Ju;Hb;AyQ;Mw;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Aa;Dq;Dx;JMP	c4;c2:;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Dr;Jv;Bbb;AfT;Adg;Ut;Zq;c3:;At;Cq;Bv;c4:;Ako;TBZ	$63, R1, c5;MOVD	R2, 232(RSP);Al;Aj;Ak;MOVD	232(RSP), R2;Bi;Aa;c5:;Qr;Vh;CBZW	R4, cr;AcW;BEQ	cq;Aer;Hk;Am;Af;Dh;Uj;Bq;Ba;Cn;Cy;CBNZW	R0, c3;AbA;c6:;At;ArV;Gc;c7:;At;ArV;Gc;c8:;Qq;MOVW	(R4)(R3), R6;Adl;MOVBU	(R4)(R7), R8;Acz;MOVW	R6, (R4)(R3);Adi;Agy;Afr;BHI	c9;Avn;Baf;JMP	cx;c9:;MOVWU	R6, R8;MOVB	(R4)(R8), R8;Bax;An7;TBNZ	$31, R8, ca;Jt;Afv;ca:;SUB	R6, R3, R3;Zj;BNE	cb;Jt;Wt;cb:;Ayp;BHS	cd;Ayq;BHS	cc;Jt;Wt;cc:;AND	$31, R8, R3;BhL;Cz;JMP	cl;cd:;Ayo;BLS	ci;Bjb;An7;Ayn;BLS	ce;Jt;Wt;ce:;Aov;Ax;MOVBU	(R4)(R8), R8;Ab4;Az;Bd4;Aw9;Az;Az6;Az;Bin;AkU;Az2;TBNZ	$0, R10, cf;Jt;Wt;cf:;AxU;BiO;Aka;CMPW	$2, R3;BNE	cg;MOVD	$2, R3;Wt;cg:;ADD	$2, R6, R9;Be;AqM;AzD;Ah2;AyR;BLS	ch;MOVD	$2, R3;Wt;ch:;AfK;JMP	ck;ci:;AxO;Aka;Bd3;AxI;Be;AqM;ADD	$1, R6, R10;Az;Baj;Be;BjK;Bhk;Az3;TBNZ	$0, R9, cj;Jt;Wt;cj:;AxT;AfI;ck:;AqO;BiN;Aka;CMPW	R3, R0;BEQ	cn;AdL;cl:;Aw5;Ao;Zx;EOR	$-128, R6, R6;AqN;AyT;BHI	cm;ORR	R3<<6, R6, R3;BhL;ADD	$1, R0, R3;Afv;cm:;Ds;cn:;MOVD	$-1, R6;Aj7;co:;MOVB	R3, (R4)(R7);JMP	cx;cp:;Ae;Bv;Gc;cq:;Cs;AfT;Adg;Ut;AiH;Xo;Zq;cr:;Cs;AfT;Adg;Ut;AiH;Xo;Zq;cs:;Ee;Gh;Ad;Ac;ct:;Ab;cu:;Ee;Ad;Ac;cv:;Ab;cw:;Ju;Av;Ey;cx:;Fu;TBZ	$63, R1, cy;MOVD	R4, 200(RSP);At;Al;Aj;Ak;Ba;MOVD	200(RSP), R4;Ju;Bi;cy:;Agz;Vz;Gf;At;De;Af;Dh;Ax0;Bq;Ba;Ge;CBNZW	R0, cz;Iu;Ju;Hb;AyQ;BNE	d3;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Aa;Dq;Dx;JMP	d1;cz:;Ch;Ei;At;Am;Af;Dh;Uj;Bq;Ba;Iu;Uu;Ju;JMP	cx;d0:;At;Cq;Bv;d1:;Ako;TBZ	$63, R1, d2;MOVD	R2, 224(RSP);Al;Aj;Ak;Bbj;Bi;Aa;d2:;Qr;Vh;CBZW	R4, dc;AcW;BEQ	db;Aer;Hk;Am;Af;Dh;Uj;Bq;Ba;Cn;Cy;CBNZW	R0, d0;JMP	cw;d3:;Nc;Hb;Ahe;Ba8;Vl;MOVD	160(RSP), R10;MOVW	(R4)(R10), R1;Ac1;BHS	d6;ADD	R9, R9, R9;Ac1;Bj6;Afo;AbK;CSEL	HI, R6, R7, R6;MOVW	R6, 108(RSP);LSL	$3, R6, R7;CBNZW	R1, d4;AmX;Ajf;Ch;Ei;AzN;AcV;BHS	da;Er;Fm;Fr;Gq;BNE	d9;Ai;At;Gh;Ah;Ba;Cn;Cy;JMP	d5;d4:;Ai7;Ajf;Ch;Ei;AzN;AcV;BHS	d8;Er;Fm;AmW;Jf;BNE	d7;Ai;At;Jx;Ah;Bc;Br;By;Cq;Bv;Cc;d5:;Aad;Ad6;MOVW	R8, (R3)(R5);Nc;Kx;Ahe;MOVD	160(RSP), R10;Bi;Ab1;Ey;AdL;d6:;Aj8;MOVW	R1, (R4)(R10);ADD	R6<<3, R1, R1;Bj;MOVD	ZR, (R4)(R1);Ei;Bu;Nv;Bt;d7:;De;Ad;Ac;d8:;Ab;d9:;Ad;Ac;da:;Ab;db:;Eq;Pn;Et;JMP	cx;dc:;Eq;Pn;Et;JMP	cx;dd:;AaD;De;Qq;de:;Fu;TBZ	$63, R1, df;At;Al;Aj;Ak;Ba;Bi;df:;Ln;Ei;At;Am;Af;Dh;Uj;Bq;Aa;Dq;Dx;AbQ;Xx;Aet;Hk;Af;Dh;Ax1;Bq;Ba;Ge;CBZW	R0, dg;AaD;Ju;De;Qq;JMP	de;dg:;Iu;Ju;Hb;Bjg;Abq;BHS	dh;AaD;De;Qq;JMP	de;dh:;Alj;BEQ	dd;MOVD	184(RSP), R5;Om;BiW;Lj;Aco;SUB	R5, R4, R3;At;AtZ;Mc;Af;An;Bp;Ax2;Em;Dr;Jv;AfT;Rd;Aex;Adg;Aau;Bbb;Ut;Be6;Rz;BHS	dk;Bg2;ADD	R10, R10, R3;Aqj;Bj5;AhH;AbK;CSEL	HI, R3, R7, R3;MOVW	R3, 116(RSP);AzU;CBNZW	R1, di;Agn;Vm;AvE;AiZ;Aqy;Afi;BHS	do;Ahq;Es;Fr;Lc;BNE	dn;Ai;Bf;Bl;Ah;Ba;Cn;Cy;JMP	dj;di:;Ai6;Vm;AvE;AiZ;Aqy;Afi;BHS	dm;Ahq;Es;BdN;Rw;BNE	dl;Ai;Bf;Ah;Bc;Br;By;Cq;Bv;Cc;dj:;Lz;Ant;Avh;Xd;BeP;Aex;Te;Adg;Ut;Eq;Bi;Amx;BgF;Pn;dk:;AgZ;MOVW	R1, (R5)(R12);ADD	R7<<3, R1, R2;Zp;dl:;Ee;Gh;Ad;Ac;dm:;Ab;dn:;Ee;Ad;Ac;do:;Ab;dp:;At9;Adl;Adj;De;Qq;dq:;Fu;TBZ	$63, R1, dr;At;Al;Aj;Ak;Ba;Bi;dr:;Ln;Ei;At;Am;Af;Dh;Uj;Bq;Aa;Dq;Dx;AbQ;Xx;Aet;Hk;Af;Dh;Ax1;Bq;Ba;Ge;CBZW	R0, ds;At9;Ju;Adl;Adj;De;Qq;JMP	dq;ds:;Iu;Ju;Hb;Bjg;Abq;BHS	dt;At9;Adl;Adj;De;Qq;JMP	dq;dt:;Alj;BEQ	dp;Pi;Tg;Gm;Awn;Be;Kz;SUB	R10, R7, R7;Xz;CBZW	R9, du;MOVW	R7, 88(RSP);An9;Awc;Ca;Ati;MOVWU	R8, R12;MOVD	R12, 136(RSP);Oj;JMP	em;du:;Bay;dv:;CMNW	$1, R0;BEQ	dz;Aih;Be3;AaU;Adf;MOVW	(R4)(R11), R12;MOVD	160(RSP), R13;MOVW	(R4)(R13), R1;Ay1;BHS	dy;Bg0;ADD	R12, R12, R12;Ay1;CSINC	HI, R12, R9, R9;CMPW	$8, R9;AlO;CSEL	HI, R9, R10, R9;Avm;LSL	$3, R9, R10;CBNZW	R1, dw;BdW;BeS;Ch;Ei;Bkm;CMP	R12, R4;BHS	ek;Er;Ap;Fr;Cf;BNE	ej;Ai;At;Qv;Ah;Ba;Cn;Cy;JMP	dx;dw:;AsV;BeS;Ch;Ei;Bkm;CMP	R12, R4;BHS	ei;Er;Ap;Vg;Ct;BNE	eh;Ai;At;Qw;Ah;Bc;Br;By;Cq;Bv;Cc;dx:;Aad;AaI;Rp;AfT;MOVW	(R3)(R6), R9;AaU;Ju;Pi;Aih;Gm;Adf;MOVD	160(RSP), R13;Bi;BfE;Bc5;Ey;AiL;dy:;MOVW	R10, (R4)(R7);MOVW	R1, (R4)(R13);ADD	R9<<3, R1, R10;MOVWU	R10, R14;Ah3;MOVW	R15, (R4)(R14);Jy;MOVD	R11, R9;MOVD	R13, R12;Eb;Qw;MOVD	R3, R11;Dr;Qk;dz:;MOVD	176(RSP), R1;MOVB	ZR, (R4)(R1);MOVW	R10, (R4)(R6);MOVBU	(R4)(R1), R7;ADD	R10, R7, R7;Gl;Qp;AdV;CMPW	R7, R6;BHI	e0;Avn;MOVB	ZR, (R4)(R1);JMP	eg;e0:;Aoj;MOVB	(R4)(R8), R8;Bax;An7;TBNZ	$31, R8, e1;Ia;JMP	ef;e1:;Ag9;Hx;BNE	e2;Hj;Zs;e2:;Ayp;BHS	e4;Ayq;BHS	e3;Hj;Zs;e3:;AND	$31, R8, R6;Aj7;Cz;JMP	ec;e4:;Ayo;BLS	e9;Bjb;An7;Ayn;BLS	e5;Hj;Zs;e5:;Aex;Ax;MOVBU	(R4)(R8), R8;Ab4;Az;Bd4;Aw9;Az;Az6;Az;Bin;AkU;Az2;TBNZ	$0, R10, e6;Hj;Zs;e6:;AxU;BiO;Aka;AhG;BNE	e7;MOVD	$2, R6;Zs;e7:;ADD	$2, R7, R9;Be;AqM;AzD;Ah2;AyR;BLS	e8;MOVD	$2, R6;Zs;e8:;AfK;JMP	eb;e9:;AxO;Aka;Bd3;AxI;Be;AqM;ADD	$1, R7, R10;Az;Baj;Be;BjK;Bhk;Az3;TBNZ	$0, R9, ea;Hj;Zs;ea:;AxT;AfI;eb:;AqO;BiN;Aka;CMPW	R6, R0;BEQ	ee;AsJ;ec:;Aw6;Aw;AqL;EOR	$-128, R7, R7;MOVBU	R7, R7;CMPW	$63, R7;BHI	ed;ORR	R6<<6, R7, R6;Aj7;ADD	$1, R0, R5;JMP	ef;ed:;Eu;ee:;Baz;Aj8;Mr;ef:;MOVB	R5, (R4)(R1);eg:;Ei;AlM;Nv;Bt;eh:;Ae;Av;Ad;Ac;ei:;Ab;ej:;Ae;Ad;Ac;ek:;Ab;el:;AwS;ArV;em:;MOVW	R13, 104(RSP);MOVW	R11, 128(RSP);Ako;TBZ	$63, R1, en;MOVD	R4, 216(RSP);At;Al;Aj;Ak;Ba;Aru;Ju;Pi;Aeg;Gm;Aee;Kz;At3;Arf;MOVW	104(RSP), R13;Bi;en:;ADD	$4, R11, R14;Cv;Atk;CMPW	R7, R14;BNE	eo;MOVW	(R4)(R12), R5;MOVWU	R11, R6;Pr;Ou;Bdm;ADD	R5, R4, R1;At;Qw;Nm;Af;An;Bp;Apk;Em;Dr;Jv;Nf;CBZW	R0, ep;Gg;Aeg;Gm;Aee;Kz;At3;Arf;MOVW	104(RSP), R13;Bo;Cc;Ju;Pi;eo:;Aor;CMPW	R13, R9;BNE	el;ArV;JMP	du;ep:;Gg;Gm;Kz;BfF;Cc;Gy;Ju;Pi;JMP	dv;eq:;Cs;Pz;Od;Nd;Adf;BbU;Xo;Lu;er:;Cs;Pz;Od;Nd;Adf;BbU;Xo;Lu;es:;Ee;Io;Ad;Ac;et:;Ab;eu:;Ee;Ad;Ac;ev:;Ab;Fa

TEXT ·Fn287(SB), $192-24
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;Aei;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;ADD	$60, R1, R7;Aw;Rf;LSL	$2, R2, R8;ADD	R8<<2, R8, R8;ADD	$120, R1, R9;Be;MOVD	R9, 152(RSP);Awe;Az;MOVD	R10, 144(RSP);AxF;MOVW	(R6)(R9), R8;MOVW	(R6)(R10), R11;MOVW	R11, 116(RSP);CBZW	R11, a1;MOVD	R6, 160(RSP);Aj9;Ave;Ra;Ab5;Oj;Lk;No;My;a1:;ADD	$16, R7, R7;Aw;MOVH	R11, (R6)(R7);ADD	R4, R11, R7;ADD	$128, R1, R12;Bk;MOVD	R12, 136(RSP);MOVW	(R6)(R12), R13;CMPW	R7, R13;BHS	a6;AaL;ADD	R7, R7, R2;Ayj;BdY;MOVW	(R6)(R8), R6;Ce;Cu;Aly;CMP	R8, R6;BHS	ai;Lp;Es;Fr;Lc;Ae3;Ai;Bl;Ah;Ba;Cn;Cy;Cp;a2:;MOVD	·_consts+56(SB), R13;Atx;Ce;Cu;Aqt;Ak2;Yy;Lp;Es;Xu;Lc;Pa;Ai;Pp;Ah;Bc;Br;By;Cq;Bv;Cc;a3:;Qn;Acr;Rp;AfS;Vj;Ant;Alt;BHI	a4;Vd;AsL;MOVD	R5, R12;Im;Aak;Eb;At;Bg;Dk;Xd;Mk;a4:;SUB	R9, R8, R8;ADD	R8, R8, R8;CBNZW	R8, a5;Vd;AsL;MOVD	R5, R12;Im;Aak;Eb;At;Bg;Dk;Xd;Mk;a5:;Asf;AdI;AuC;ADD	R6<<1, R0, R1;ADD	R9<<1, R0, R4;At;Gg;AdL;Af;An;Bp;Hq;Aa;Bg;Dk;Xd;Aig;Ad7;Arf;MOVD	176(RSP), R6;Ad6;Nb;a6:;ADD	R4, R4, R7;CBZW	R7, a7;MOVD	R5, 128(RSP);Avf;Bdn;ADD	R11<<1, R8, R1;Cq;Nm;Af;An;Bp;Hq;Aa;Dk;AfQ;Qp;Anq;Xd;Aig;Arf;a7:;Avd;MOVW	(R6)(R10), R3;Axx;MOVW	R3, (R6)(R10);ADD	$1, R3, R4;MOVW	(R6)(R12), R7;Aqf;BHS	aa;ADD	R7, R7, R7;Aqf;CSINC	HI, R7, R3, R3;AhH;Aq3;Azt;BhQ;ADD	R3, R3, R2;AkZ;MOVD	·_consts+48(SB), R4;Ach;Ce;Cu;Ku;Jg;Wc;Hv;Cx;Fr;Lb;Ru;Ai;Bl;Ah;Ba;Cn;Cy;Ig;a8:;MOVD	·_consts+56(SB), R4;Ach;Ce;Cu;Ku;Jg;BHS	ac;Hv;Cx;Xu;Lb;Mh;Ai;Pp;Ah;Bc;Br;By;Cq;Bv;Cc;a9:;MOVD	136(RSP), R1;AaG;MOVW	R7, (R3)(R1);MOVD	144(RSP), R1;MOVW	(R3)(R1), R7;Akz;AdA;Im;Aak;Nm;Eb;At;MOVD	R9, R4;Xd;aa:;MOVW	R4, (R6)(R10);Avd;ADD	R3<<1, R8, R1;Bj;MOVH	ZR, (R6)(R1);Cu;Bt;ab:;Bf;Ad;Ac;ac:;Ab;ad:;Bf;Ad;Ac;ae:;Ab;af:;Ee;Ad;Ac;ag:;Ab;ah:;Ee;Ad;Ac;ai:;Ab;aj:;ADD	$2, R8, R8;ak:;Ce;TBZ	$63, R5, al;MOVW	R15, 96(RSP);AuT;MOVW	R13, 88(RSP);AuP;MOVW	R8, 92(RSP);Bd;Al;Aj;Ak;Ag;AtH;Bg;Dk;Adh;Me;Aeh;Xd;Aig;Ad7;MOVW	104(RSP), R12;Acs;AnK;AnT;Fn;Aa;al:;MOVWU	R8, R16;Agt;Aym;Ap7;BLS	an;ADD	R12<<1, R3, R17;Ef;MOVHU	(R6)(R17), R17;Zm;AzC;ORR	R14, R16, R14;TBZ	$0, R14, am;Ra;Hh;am:;AaR;Hh;an:;Ra;AlK;Hh;ao:;Ap7;AcF;ADD	$1, R13, R15;Ra;Lk;ap:;Aor;Ay7;Ae4;MOVD	R2, R8;Qg;aq:;ADD	$16, R7, R1;Bj;MOVH	R15, (R6)(R1);Cu;Bt

TEXT ·Fn3(SB), $16-8
Dl;Dj;Bt

TEXT ·Fn31(SB), $144-28
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;AuH;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;AoO;Aw;Rf;AkN;Ax;AmN;AgH;LSL	$5, R9, R10;SUB	R9<<2, R10, R9;AkS;Aj9;SUB	$27, R7, R9;Avk;SUB	$26, R7, R10;MOVW	R10, 64(RSP);SUB	$28, R7, R11;MOVW	R11, 72(RSP);Cm;Ew;a1:;Aq;Dk;Me;Pe;Tn;Acm;Vs;Mr;Im;Eh;Bg;a2:;AuG;Ce;TBZ	$63, R5, a3;Agh;Bd;Al;Aj;Ak;Rk;Aq;Bg;Dk;AbL;Me;Pe;Tn;Acm;Vs;Fn;Aa;a3:;Avw;Bb5;MOVW	(R6)(R12), R13;CMPW	$35, R13;BLE	ac;CMPW	$36, R13;Mh;Bix;BkI;CBNZW	R13, ay;CBZW	R1, a8;ADD	$12, R2, R13;Cb;Atx;Ce;Cu;Aqt;Ak2;BHS	bu;Lp;Es;Gz;Lc;BNE	bt;Ai;Bl;Ah;Aa;Dq;Dx;AgS;Acv;Hj;MOVB	R6, (R2)(R5);Am;AoN;As;Vw;Bec;AkM;As;MOVW	(R2)(R5), R2;Ch;Bh;Alv;CMP	R5, R2;AeX;Axv;Ap;Fs;Dn;AcR;Ai;Ar;Ah;Aa;Ay;Ht;Ok;MOVD	$131071, R5;Alr;BLS	a4;MOVD	$196606, R5;Alr;Abw;Fl;a4:;MOVWU	R4, R6;UBFX	$3, R4, $5, R7;AsS;Apb;Ao;Fz;AvD;ADD	R8, R6, R6;Ao;Fz;Ao;AND	$7, R4, R7;Afy;AeF;a5:;Bx;CBNZW	R5, a7;CMPW	$40, R4;BEQ	a6;Ak7;We;Et;Cz;Gy;Hz;a6:;Et;Cz;Gy;Hz;a7:;Et;Cz;Gy;Hz;a8:;CMPW	$2, R3;BEQ	a9;Et;Bu;Gk;Hz;a9:;AoC;Bs;Acg;Fx;Bb;Ex;Dn;AeW;Ck;Ap;Fr;Cf;Abn;Ai;Bl;Ah;Ba;Ge;CBZW	R0, aa;Bu;Hz;aa:;MOVD	32(R2), R1;AgS;Bm;Ia;MOVB	R5, (R1)(R4);Gj;AeC;Bm;AqT;MOVH	R5, (R1)(R4);Ei;Cz;Dg;Bt;ab:;CMPW	$92, R13;Ug;ADD	$8, R2, R12;Bk;Bfk;Ce;Cu;AzH;CMP	R12, R6;BHS	bo;Lp;Es;Cj;Lc;AcQ;Ai;Bl;Ar;Ah;Aa;Ic;Db;Aq;Bg;Dk;Me;Pe;Tn;Acm;Vs;Ii;ac:;CMPW	$10, R13;Pa;AwW;Cb;Atx;Ce;Cu;LDP	40(R0), (R5, R14);CMP	R14, R6;AeV;Lp;Es;Jz;Hw;Afb;MOVD	R13, 96(RSP);Ai;MVN	R1, R4;AND	$1, R4, R4;Bl;Gg;Ah;Aa;Ay;AgR;Acv;AlE;Bx;Mj;Zg;Dv;Ka;CBNZW	R2, ad;Cm;Ld;ad:;AaP;Bh;Gd;Af;An;Gb;Bq;Bc;Br;Ark;Ez;Sa;Ae;Bv;Bd;AgR;Dv;ae:;CBZW	R1, be;Zo;af:;CBZW	R13, ak;ag:;ADD	$16, R2, R13;Cb;Atx;Ce;Cu;Aqt;Ak2;BHS	b8;Lp;Es;Xs;Hw;AcP;Ai;Bl;Ah;Ba;Cn;Cy;CBZW	R0, ah;At;Aq;Me;Pe;Tn;Acm;Vs;Eb;Im;Bg;Dk;Ii;ah:;Dv;Kx;CBNZW	R6, ai;Df;Ih;ai:;Dz;Ei;At;Gd;Tc;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Cq;Bv;Cc;Dv;aj:;CBZW	R6, av;Am;Ys;Ao;Bds;AaG;EOR	$1, R7, R7;AaL;Sc;ak:;AoE;Bs;Acg;Ce;Cu;Ku;Di;Wd;Hf;Ap;Vf;Dn;Uh;Ai;Bl;Ah;Ba;Ge;Auq;TSTW	R0, R4;Aa6;Iu;Acn;As;Bae;Yg;As;Bae;Aum;As;Bae;Aco;SUB	$20, R5, R6;Ao;Tg;CBZW	R7, al;AdI;BcU;AmD;SUB	$24, R5, R5;As;BeY;At;Ar;Nm;Af;An;Bp;Wj;Ij;Nb;Bio;Ba;BbR;Cc;al:;Am;Fv;Bj;MOVW	l3+20(FP), R5;MOVH	R5, (R4)(R1);Fb;am:;Bu;Dg;Bt;an:;Ei;Cz;Dg;Bt;ao:;Ae;Bd;Ad;Ac;ap:;Ab;aq:;Am;Et;Xm;Hn;ar:;Au;TBZ	$63, R4, as;Ab0;At;Av;Al;Aj;Ak;Am;Ba;Pf;Dv;Xm;Hn;Cs;as:;Ej;Au;Gf;AzQ;Hg;AeR;Ck;Fm;Xt;Jf;Ui;Ai;At;Jx;Ah;Aa;Ay;Bn;Dv;Ka;CBNZW	R2, at;Df;Ke;at:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Dv;au:;CBNZW	R6, aq;Et;av:;MOVW	l3+20(FP), R5;Mj;BEQ	ax;Jo;ADD	$4, R5, R6;Ao;Ja;Beg;Dz;Ei;At;Pu;Mc;Af;An;Ax3;Bq;Bc;Xf;CBNZW	R0, aw;Af5;Ae;Aq;Bg;Me;Pe;Tn;Acm;Vs;Jw;Eb;Dk;Ii;aw:;Cq;Bv;Fb;ax:;Am;AkF;Ao;Kv;Beg;Qd;Ao;Ej;Au;Gf;Aqv;Di;BHS	b4;Ck;Fm;AmV;Jf;Mw;Ai;At;Ah;Aa;Arj;Akm;Hk;Pu;Aq;Af;An;Ax3;Bq;Ba;Ge;CBNZW	R0, az;Iu;At;Aq;Me;Pe;Tn;Acm;Vs;Eq;Kk;Bg;Dk;ay:;ADD	$8, R2, R12;Bk;Bfk;Ce;Cu;AzH;CMP	R12, R6;AcL;Lp;Es;Cj;Lc;Abm;Ai;Bl;Ar;Ah;Aa;Ic;Db;Aq;Bg;Dk;Me;Pe;Tn;Acm;Vs;Eh;Ew;az:;Cz;b0:;Ei;Dg;Bt;b1:;Ee;Ad;Ac;b2:;Ab;b3:;De;Ad;Ac;b4:;Ab;b5:;De;Ad;Ac;b6:;Ab;b7:;Ee;Bo;Ad;Ac;b8:;Ab;b9:;Kk;AgR;ba:;Mg;TBZ	$63, R1, bb;Ab0;Al;Aj;Ak;Pf;AgR;Dv;Bi;Aa;bb:;Xm;Ej;Ym;Fo;Sf;Hg;BHS	bk;Lo;Ap;Cj;Cf;BNE	bj;Ai;Am;Ar;Ah;Aa;Ay;Bn;Dv;Ka;Apw;Df;Pc;bc:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Dv;bd:;CBNZW	R6, b9;Kk;AgR;be:;Acn;Avz;Bai;Am;ADD	$4, R1, R8;Ax;ADD	$12, R1, R9;Be;Co;ApQ;Ja;MOVW	l3+20(FP), R10;CSEL	NE, R7, R10, R11;MOVH	R11, (R3)(R8);Agv;Cl;Wu;Lr;AeU;Ec;Ap;Nn;Di;Rv;Bdz;Bz;Bw;Aa;Arj;Akm;Hk;Pu;Aq;Af;An;Ax3;Bq;Ba;Cn;Cy;CBNZW	R0, bf;At;Aq;Me;Pe;Tn;Acm;Vs;Eb;Im;Eh;Bg;Dk;Ew;bf:;MOVD	104(RSP), R1;MOVHU	(R3)(R1), R1;Ald;BEQ	bg;Cz;Bv;Hz;bg:;MOVD	112(RSP), R1;MOVW	(R3)(R1), R5;Ce;Aj3;Cz;Bv;Hz;bh:;Ae;Bo;Ad;Ac;bi:;Ab;bj:;Ae;Ad;Ac;bk:;Ab;bl:;Ee;Bo;Ad;Ac;bm:;Ab;bn:;Ee;Ad;Ac;bo:;Ab;bp:;Ae;Ad;Ac;bq:;Ab;br:;Ae;Bd;Ad;Ac;bs:;Ab;bt:;Ee;Ad;Ac;bu:;Ab;Fa

TEXT ·Fn314(SB), $224-36
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bir;MOVW l6+32(FP), R7;ArG;Bs;Bm;Aw;Cd;As;Ao1;Be;Aii;MOVB	ZR, (R8)(R3);MOVB	ZR, (R8)(R4);MOVW	(R8)(R7), R11;MOVW	ZR, (R8)(R7);MOVH	ZR, (R8)(R2);MOVB	ZR, (R8)(R5);MOVW	(R8)(R9), R12;SUB	$1, R12, R13;CBZW	R13, a0;MOVD	R0, m+0(FP);MOVW	R6, l5+28(FP);AsF;MOVD	R3, 200(RSP);Bc1;AuL;MOVD	R7, 184(RSP);Asb;MOVD	R5, 168(RSP);BdI;ADD	$4, R1, R14;Cv;Bis;MOVW	(R8)(R15), R15;ADD	$8, R15, R15;Cw;MOVW	(R8)(R14), R14;MOVW	R14, 120(RSP);MOVW	(R8)(R15), R15;MOVW	R15, 96(RSP);Ai3;Ew;a0:;ArW;Bt;a1:;MOVD	R10, R13;AdA;AnN;a2:;MOVW	R13, 80(RSP);SUB	$1, R10, R1;TBZ	$63, R1, a3;Bhy;MOVW	R12, 132(RSP);Al;Aj;Ak;Adk;Adm;AbQ;AbO;Tu;Aae;Sn;AbN;Oo;MOVW	132(RSP), R12;AjS;AtV;AnT;MOVW	100(RSP), R16;Bi;Aa;a3:;LSL	$5, R13, R10;SUB	R13<<2, R10, R10;LSL	$5, R12, R17;SUB	R12<<2, R17, R17;ADD	R14, R17, R17;SUB	$56, R17, R17;Ef;MOVW	(R8)(R17), R17;Ef;MOVW	(R8)(R17), R19;ADD	$66, R19, R19;Cg;Blp;ADD	R14, R10, R10;CBZW	R19, a4;ADD	$84, R15, R20;Dy;MOVW	(R8)(R20), R20;ADD	$36, R15, R21;Dp;Blq;MULW	R19, R21, R19;ADD	R19<<1, R20, R19;Fl;a4:;AdP;a5:;MOVWU	R10, R20;MOVW	(R8)(R20), R20;Dy;MOVW	(R8)(R20), R21;TBNZ	$0, R21, a6;ADD	$44, R21, R22;Dt;Blr;BjI;If;a6:;UBFX	$3, R21, $1, R22;a7:;CBNZW	R22, a8;CBZW	R19, a8;ADD	$20, R10, R22;Dt;MOVW	(R8)(R22), R22;ADD	R22<<1, R19, R22;Dt;Blr;CBNZW	R22, aa;a8:;TBNZ	$0, R21, a9;ADD	$40, R21, R21;Dp;MOVHU	(R8)(R21), R22;Jp;a9:;UBFX	$8, R21, $8, R22;aa:;MOVHU	R22, R21;Adc;SUB	R23, R21, R24;CBZW	R24, ad;CMPW	$1, R24;Mh;MOVW	(R8)(R9), R21;CMPW	R21, R12;AeI;Qi;ab:;ADD	$72, R15, R24;Fq;BfC;UBFIZ	$1, R22, $16, R25;ADD	R25, R21, R21;MOVW	(R8)(R9), R25;Ahp;CMPW	R25, R12;AeH;MOVWU	R21, R12;BkQ;TBNZ	$0, R12, bc;ac:;ADD	$2, R21, R12;Bk;BkQ;TBZ	$0, R12, ad;CMPW	R11, R16;BHS	ad;ADD	$1, R16, R12;MOVW	R12, (R8)(R7);ADD	R16<<1, R6, R21;Dp;MOVH	R22, (R8)(R21);Bcc;ad:;MOVW	R10, 92(RSP);MOVW	R16, 132(RSP);MOVBU	(R8)(R4), R12;CBNZW	R12, ay;MOVW	(R8)(R17), R12;ADD	$36, R12, R12;Bk;BfB;MOVW	(R8)(R20), R21;TBNZ	$0, R21, ae;ADD	$44, R21, R21;Dp;Blq;BlM;Iq;ae:;UBFX	$3, R21, $1, R21;af:;ADD	$16, R10, R22;Dt;MOVW	(R8)(R22), R22;ADD	$1, R22, R24;CMPW	R24, R12;BLS	ay;MOVD	R17, 152(RSP);MOVD	R20, 144(RSP);MOVW	R19, 88(RSP);ADD	$20, R10, R24;Fq;BfC;LSL	$3, R22, R25;MVN	R22, R22;ADD	$72, R15, R26;ADD	$8, R25, R25;ADD	R12, R22, R12;MOVWU	R26, R22;MOVD	R22, 136(RSP);CMPW	$0, R21;CSET	EQ, R21;Ahp;Kd;ag:;CMPW	$0, R24;Azz;Ahp;ADD	$8, R25, R25;Tu;ah:;Fu;TBZ	$63, R1, ai;MOVW	R21, 68(RSP);Bhq;MOVW	R25, 72(RSP);Al;Aj;Ak;Adk;Adm;AbQ;AbO;Tu;Aae;Sn;AbN;Aut;Oo;Op;AjS;AtV;AnT;Ajy;MOVD	152(RSP), R17;MOVW	88(RSP), R19;MOVD	144(RSP), R20;AjP;MOVD	136(RSP), R22;Adc;BgM;Bi;Aa;ai:;MOVW	(R8)(R17), R24;ADD	$36, R24, R26;Fe;MOVW	(R8)(R26), R26;SUB	R26<<3, R24, R24;ADD	R25, R24, R24;Fq;BfC;TBNZ	$0, R24, aj;ADD	$44, R24, R26;Fe;Bls;UBFX	$2, R26, $1, R26;My;aj:;UBFX	$3, R24, $1, R26;ak:;CBNZW	R26, al;CBZW	R19, al;ADD	R21<<1, R19, R26;Fe;Bls;CBNZW	R26, an;al:;TBNZ	$0, R24, am;ADD	$40, R24, R30;Jb;MOVHU	(R8)(R30), R26;Fb;am:;UBFX	$8, R24, $8, R26;an:;MOVHU	R26, R30;SUB	R23, R30, R6;CBZW	R6, ao;Hx;AeL;MOVW	(R8)(R22), R6;UBFIZ	$1, R26, $16, R26;ADD	R26, R30, R26;ADD	R6, R26, R6;MOVWU	R6, R26;MOVBU	(R8)(R26), R26;TBNZ	$0, R26, ar;ao:;TBNZ	$0, R24, at;ADD	$36, R24, R6;Ao;MOVW	(R8)(R6), R6;CBNZW	R6, ap;Hj;Kr;ap:;ADD	$48, R24, R6;Ao;MOVW	(R8)(R6), R6;CBNZW	R6, aq;Hj;Kr;aq:;Hj;MOVB	R6, (R8)(R3);ADD	$52, R24, R26;Fe;MOVW	(R8)(R26), R26;CBZW	R26, as;Lu;ar:;AaS;Ao;MOVBU	(R8)(R6), R6;Adb;MOVB	R26, (R8)(R3);TBNZ	$0, R6, av;TBNZ	$0, R24, at;Hj;as:;ADD	$44, R24, R24;Fq;MOVHU	(R8)(R24), R24;UBFX	$2, R24, $1, R24;Ke;at:;UBFX	$3, R24, $1, R24;Hj;au:;BiU;CBNZW	R12, ag;Tu;Ii;av:;Hj;Lu;aw:;Hj;MOVB	R6, (R8)(R3);ax:;MOVB	R6, (R8)(R4);Tu;ay:;MOVW	(R8)(R20), R12;TBNZ	$0, R12, az;ADD	$44, R12, R12;Bk;Blo;BlL;Hz;az:;UBFX	$3, R12, $1, R12;b0:;CBNZW	R12, ba;ADD	$32, R15, R12;Bk;BfB;CBZW	R12, ba;ADD	$68, R15, R12;Bk;BfB;ADD	$64, R15, R19;Cg;MOVW	(R8)(R19), R19;MOVW	(R8)(R17), R17;ADD	$66, R17, R17;Ef;Bey;ADD	R17<<2, R19, R17;MOVWU	R17, R19;Blp;ADD	R19<<2, R12, R12;ADD	$2, R17, R17;Ef;Bey;MOVHU	(R8)(R2), R19;ADD	R17<<2, R12, R20;MOVW	R20, 112(RSP);CBNZW	R19, b5;CBZW	R17, ba;MOVW	R12, 128(RSP);MOVW	R17, 124(RSP);ADD	$20, R10, R19;Cg;MOVD	R19, 152(RSP);MOVD	R12, R21;b1:;Fu;Bjy;MOVW	R12, 84(RSP);Al;Aj;Ak;Adk;Adm;AbQ;AbO;Tu;Aae;Sn;AbN;Aut;Oo;MOVW	84(RSP), R12;AjS;AtV;AnT;Ajy;Rh;MOVD	152(RSP), R19;MOVW	112(RSP), R20;MOVW	128(RSP), R21;Bi;Aa;b2:;ADD	$3, R12, R22;Dt;MOVBU	(R8)(R22), R22;CBNZW	R22, b3;MOVW	(R8)(R19), R22;ADD	$2, R12, R23;Fk;MOVBU	(R8)(R23), R23;Aqc;BEQ	b4;b3:;ADD	$4, R12, R12;Ay6;BHI	b1;Zo;b4:;Bk;Blo;MOVH	R12, (R8)(R2);CBZW	R12, ba;MOVD	R12, R19;MOVD	R21, R12;b5:;CBZW	R17, ba;MOVW	R19, 108(RSP);ADD	$20, R10, R10;Az;MOVD	R10, 152(RSP);b6:;Fu;TBZ	$63, R1, b7;MOVW	R12, 76(RSP);Al;Aj;Ak;Adk;Adm;AbQ;AbO;Tu;Aae;Sn;AbN;Ba9;Oo;MOVW	76(RSP), R12;AjS;AtV;AnT;Ajy;MOVW	108(RSP), R19;MOVW	112(RSP), R20;Bi;Aa;b7:;MOVWU	R12, R17;Bey;Azf;BNE	b8;MOVW	(R8)(R10), R17;ADD	$2, R12, R21;Dp;MOVBU	(R8)(R21), R21;CMPW	R17, R21;BHI	b9;b8:;ADD	$4, R12, R12;Ay6;BHI	b6;Zo;b9:;Ada;MOVB	R10, (R8)(R5);ba:;SUB	$1, R13, R10;CBNZW	R10, a1;Pc;bb:;AdA;JMP	a0;bc:;AdA;JMP	a0;bd:;AdA;JMP	a0

TEXT ·Fn315(SB), $176-16
Dl;Dj;Dm;Dw;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Cs;Aa;a0:;Du;ADD	$84, R1, R6;Ao;AdZ;AaN;Tj;ADD	$60, R7, R7;Aw;Tj;Yl;Ai9;MOVH	R8, 78(RSP);UBFIZ	$2, R8, $16, R9;ADD	R9<<2, R9, R9;AkS;ADD	$12, R7, R7;Aw;Bep;AaL;ADD	$24, R1, R9;Be;MOVD	R9, 152(RSP);ADD	$28, R1, R10;Az;MOVD	R10, 144(RSP);Ag9;Bh3;MOVW	(R5)(R9), R11;MOVW	(R5)(R10), R12;CBZW	R12, a1;Bc9;MOVW	R11, 108(RSP);MOVW	R12, 120(RSP);LSL	$3, R12, R13;ADD	R13<<1, R13, R13;ADD	R11, R13, R13;ADD	$2, R2, R14;MOVD	R8, R15;Bhx;SUB	$12, R13, R13;Cv;MOVD	R14, 136(RSP);AiL;Ip;a1:;Iz;a2:;ADD	$2, R2, R13;Cb;ADD	$1, R12, R14;ADD	$32, R1, R15;Cw;MOVW	(R5)(R15), R16;Bk5;MOVH	R13, 76(RSP);CMPW	R14, R16;BHS	a5;AuU;MOVD	R15, 136(RSP);MOVW	R3, 112(RSP);LSL	$3, R12, R12;ADD	R12<<1, R12, R12;ADD	$24, R12, R2;CBNZW	R11, a3;BdV;AgC;Au;Bb;Afx;Afh;BHS	ab;Ea;Cx;Fr;Lb;AcN;Ai;Bl;Ah;Ba;Cn;Cy;Gc;a3:;AsV;Be8;Au;Bb;Alx;Ak1;BHS	a9;Ea;Cx;Xu;Lb;Abf;Ai;Ta;Ah;Bc;Br;By;Cq;Bv;Cc;a4:;Sl;Aeg;Nt;Lz;MOVW	(R3)(R6), R12;AaI;Hn;Am6;Xd;Aig;MOVHU	76(RSP), R13;Eq;Xn;At;AtO;a5:;LSL	$3, R3, R14;ADD	R14<<1, R14, R14;Kp;MOVD	$36864, R7;MOVD	$4096, R15;CSEL	EQ, R7, R15, R7;CMPW	R3, R12;BLS	a6;SUB	R3, R12, R12;LSL	$3, R12, R12;ADD	R12<<1, R12, R3;CBZW	R3, a6;MOVW	R14, 124(RSP);AuL;MOVW	R7, 80(RSP);Bc9;Asj;ADD	R14, R11, R2;ADD	$24, R2, R1;Af;An;Bp;Hq;Aa;Xc;AlY;AaI;AaG;Am6;Xd;Aig;Oo;MOVHU	76(RSP), R13;MOVW	124(RSP), R14;a6:;ADD	R14, R11, R1;ADD	$22, R1, R2;Cd;MOVH	ZR, (R5)(R2);ADD	$18, R1, R2;Cd;MOVW	R7, (R5)(R2);Yr;Cd;MOVH	R13, (R5)(R2);ADD	$14, R1, R2;Cd;MOVH	R8, (R5)(R2);ADD	$12, R1, R2;Cd;MOVH	R6, (R5)(R2);Uc;Cd;AlJ;MOVW	R3, (R5)(R2);Bj;Zy;MOVD	R2, (R5)(R1);MOVW	R11, (R5)(R9);MOVW	(R5)(R10), R1;AvX;AuE;a7:;Bb;Bt;a8:;Bf;Ad;Ac;a9:;Ab;aa:;Bf;Ad;Ac;ab:;Ab;ac:;SUB	$24, R13, R13;ad:;Au;Bjz;MOVW	R12, 92(RSP);Bht;Av;Al;Aj;Ak;Ag;Aq;BfT;AlY;AaI;Hn;Am6;Xd;Aig;MOVW	108(RSP), R11;BgT;BfP;MOVD	136(RSP), R14;Vo;Cs;Aa;ae:;MOVWU	R13, R16;Bk6;CMPW	R6, R16;BLO	ah;Ug;ADD	$4, R13, R16;Da;Bk6;MOVHU	(R5)(R14), R17;Zm;Pa;ADD	$2, R13, R19;Cg;Am4;CMPW	R15, R19;BEQ	a7;Zm;af:;Aa9;ag:;BiU;CBNZW	R12, ac;MOVD	R3, R12;Iz;Ew;ah:;AiL;BfR;Ew

TEXT ·Fn316(SB), $256-20
Dl;Dj;Dm;Dw;Dx;Yp;Aei;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Ab0;Ay;MOVD	R3, 224(RSP);Aul;MOVW	R4, 116(RSP);SUB	$32, R4, R5;AgY;Ahh;As;Asq;Nq;An0;Cd;BcA;Ana;MOVW	R2, 112(RSP);Ot;Aq5;SUB	$24, R4, R7;Aw;MOVD	R7, 200(RSP);Bdi;ADD	$16, R2, R6;Ao;Aq5;SUB	$8, R4, R7;Aw;MOVD	R7, 192(RSP);Bdi;AaX;Ao;Aq5;SUB	$16, R4, R4;Bm;Bc0;MOVD	R6, (R3)(R4);SUB	R5, R2, R0;Bg3;MOVD	$24, R1;CBZW R1, gcasmdivs228;CMNW $1, R1;BEQ gcasmdivs228;SDIVW R1, R0, R0;B gcasmdivd228;gcasmdivs228:;STPW (R0, R1), 8(RSP);CALL ·gcasmH3(SB);MOVW 16(RSP), R0;gcasmdivd228:;AuD;BfN;Ow;Cd;MOVD	224(RSP), R3;MOVW	(R3)(R2), R4;AtT;SUB	$20, R5, R6;Ao;Baz;Nt;CMNW	$1, R4;We;Dr;Ma;Gm;Im;AjR;AfQ;Sb;a1:;Asb;Xc;Au;AsR;MOVD	R4, 168(R6);SUB	$24, R5, R2;Ag;Ds;Tb;Af;An;Bp;CALL ·Fn354(SB);Em;Dr;Ph;CBZW	R0, ag;Bbx;Adl;Rf;Gm;ADD	$56, R8, R9;Be;Aay;Ac1;BLS	a2;ADD	$52, R8, R9;Be;Aay;LSL	$2, R7, R7;ADD	R7<<1, R7, R7;ADD	R9, R7, R7;Cp;a2:;ADD	$64, R8, R7;a3:;MOVWU	R7, R9;MOVWU	R0, R10;BbW;AeD;Aw;Rf;MOVW	R7, 96(RSP);ADD	$4, R0, R11;Ca;MOVD	R11, 168(RSP);MOVW	(R6)(R11), R12;ADD	R7, R12, R13;ADD	$8, R0, R14;Cv;MOVW	(R6)(R14), R15;Bfs;MOVW	(R6)(R10), R1;Ap9;BHS	a8;AuV;AuP;AuS;Bch;LSL	$5, R13, R3;SUB	R13<<2, R3, R3;MOVW	R3, 124(RSP);Aya;AmX;Ajl;Ce;Vb;Bkw;ApL;Wd;Lp;AbF;Fr;Gq;Uh;Bz;Bf;De;Bw;Ba;Cn;Cy;Fl;a4:;Ai7;Ajl;Ce;Vb;Bkw;ApL;Yz;Lp;AbF;AdN;CMP	R5, R0;Mi;BaS;Bf;Cq;CALL	(R5);Bc;Br;By;Cq;Bv;Cc;a5:;AlY;Acr;Rp;AbO;Kx;Anm;CMPW	R7, R6;BHI	a6;Tl;Gm;AfY;Asv;AdJ;Im;Bi;Eb;Dr;AgV;Dd;a6:;Ag9;LSL	$5, R6, R8;SUB	R6<<2, R8, R6;CBNZW	R6, a7;Tl;Gm;AfY;Asv;AdJ;Im;Bi;Eb;Dr;AgV;Dd;a7:;MOVD	R3, 240(RSP);AuC;MOVD	R4, 152(RSP);MOVW	124(RSP), R4;ADD	R4, R0, R1;LSL	$5, R7, R4;SUB	R7<<2, R4, R4;ADD	R4, R0, R4;At;Gg;Gy;Af;An;Bp;Hq;Tl;Dr;AgV;Gm;AfY;Arm;MOVW	104(RSP), R12;Kj;MOVW	108(RSP), R1;Nc;a8:;CBZW	R7, aa;AuF;Bdq;Amy;LSL	$5, R7, R9;LSL	$5, R12, R13;BlA;SUB	R7<<2, R9, R3;ADD	R12, R1, R9;CBNZW	R2, a9;Ak0;Bf;Io;Ar;Af;An;Bp;Wj;AgJ;Dr;Aad;Adq;AgV;Gm;AfY;Arm;Jp;a9:;Ak0;Bf;Io;Af;An;Bp;Hq;AgJ;Dr;Aad;Adq;AgV;Gm;AfY;Arm;aa:;MOVW	R1, (R6)(R10);MOVW	(R6)(R11), R9;AkS;MOVW	R7, (R6)(R11);Ma;MOVW	(R6)(R7), R1;ab:;ADD	$28, R8, R9;Be;MOVD	R9, 176(RSP);MOVW	(R6)(R9), R10;Aew;Awu;Ax;MOVW	(R6)(R8), R12;All;Wc;AnW;MOVD	R8, 168(RSP);LSL	$3, R10, R3;ADD	R3<<1, R3, R3;ADD	$24, R3, R2;CBNZW	R1, ac;AsU;Acg;Ce;Vb;Bkv;Di;AcH;Hf;Fm;Fr;Gq;Zb;Ai;Bf;Bl;Ah;Ba;Cn;Cy;Ip;ac:;BkV;Acg;Ce;Vb;Bkv;Di;Aba;Hf;Fm;AmW;Jf;Wg;Ai;Bf;Ah;Bc;Br;By;Cq;Bv;Cc;ad:;AfX;MOVW	80(RSP), R8;An5;Adl;BeN;Ma;MOVD	176(RSP), R9;Im;Bi;Eb;Pn;ae:;AjQ;ADD	$1, R8, R11;Ay4;BLS	af;SUB	R8, R10, R10;LSL	$3, R10, R10;ADD	R10<<1, R10, R10;SUB	$24, R10, R3;CBZW	R3, af;Aj0;AmG;AiW;AjX;ADD	R5, R1, R5;ADD	$48, R5, R1;ADD	$24, R5, R2;Bf;Af;An;Bp;Hq;Gt;Dr;Qn;Adp;Ma;AjQ;MOVD	176(RSP), R9;af:;Yi;ADD	R2, R1, R2;Qr;Aq9;ADD	$40, R2, R10;Az;BcQ;Qq;Aq9;ADD	$32, R2, R10;Az;BcQ;Adm;Aq9;ADD	$24, R2, R10;Az;BcQ;MOVW	R1, (R6)(R7);MOVD	208(RSP), R1;MOVW	R2, (R6)(R1);MOVW	(R6)(R9), R1;AvX;MOVW	R1, (R6)(R9);MOVW	(R6)(R7), R1;AzV;ADD	R2<<1, R2, R2;ADD	R2, R1, R1;ADD	$24, R1, R0;Kd;ag:;Bu;ah:;BfO;MOVW	R1, 64(R4);Vb;Nv;Bt;ai:;De;Ad;Ac;aj:;Ab;ak:;Ad;Ac;al:;Ab;am:;Bd;Ad;Ac;an:;Ab;ao:;Ad;Ac;ap:;Ab;Fa

TEXT ·Fn319(SB), $304-20
Dl;Dj;Dm;Dx;Yp;De;Al;Aj;Ak;Ag;Ds;Aa;a0:;Cr;AnJ;SUB	$80, R5, R6;Px;AkF;Ao;Tg;AkN;Ax;Vl;LSL	$5, R9, R10;SUB	R9<<2, R10, R10;ADD	R7, R10, R10;SUB	$28, R10, R11;Ca;Ati;Ca;MOVW	(R4)(R11), R12;TBNZ	$0, R12, a6;ADD	$36, R12, R13;Cb;Acd;CBZW	R13, a6;MOVWU	R1, R13;Acd;ADD	$8, R13, R14;Cv;ADD	$66, R12, R15;Cw;Bem;Atk;CBZW	R15, a1;ADD	$84, R14, R16;Da;Atl;ADD	$36, R14, R17;Ef;Bk2;MULW	R17, R15, R15;ADD	R15<<1, R16, R15;Ew;a1:;No;a2:;SUB	$4, R10, R16;Da;Atl;Mx;BEQ	a3;ADD	$44, R12, R12;Bk;Agr;TBZ	$0, R12, a4;a3:;Av2;Fl;a4:;TBNZ	$2, R12, a5;SUB	$56, R10, R12;Bk;Atj;Bk;Atj;ADD	$66, R12, R12;Bk;Agr;CBZW	R12, a5;ADD	$84, R14, R17;Ef;Agw;ADD	$36, R14, R14;Cv;MOVHU	(R4)(R14), R14;SUB	$8, R10, R19;Cg;Aje;MULW	R14, R12, R12;ADD	R12<<1, R17, R12;ADD	R19<<1, R12, R12;Bk;Agr;AhA;Afu;ADD	R12, R16, R16;a5:;SUB	$64, R5, R12;Bk;MOVW	R13, (R4)(R12);SUB	$36, R5, R12;Bk;MOVW	R15, (R4)(R12);SUB	$40, R5, R12;Bk;MOVW	R16, (R4)(R12);SUB	$48, R5, R12;Bk;MOVD	ZR, (R4)(R12);MOVD	(R4)(R11), R11;SUB	$72, R5, R12;Bk;MOVD	R11, (R4)(R12);SUB	$24, R10, R11;Ca;MOVD	(R4)(R11), R11;SUB	$60, R5, R12;Bk;MOVD	R11, (R4)(R12);SUB	$16, R10, R10;Az;Ajd;SUB	$52, R5, R11;Ca;MOVW	R10, (R4)(R11);If;a6:;SUB	$72, R5, R10;Az;AsM;SUB	$60, R5, R10;Az;AsM;SUB	$52, R5, R10;Az;AsM;SUB	$44, R5, R10;Az;AsM;SUB	$36, R5, R10;Az;MOVW	ZR, (R4)(R10);Ag1;Ajd;SUB	$64, R5, R11;Ca;MOVW	R10, (R4)(R11);a7:;SUB	$72, R5, R10;Az;SUB	$32, R5, R11;SUB	$1, R5, R12;MOVW	64(R0), R13;MOVW	(R4)(R10), R14;CBNZW	R14, a8;Ar;Hs;a8:;SUB	$48, R5, R15;Cw;BeV;ADD	$36, R14, R17;Ef;Agw;Zm;Za;Ar;Hs;a9:;SUB	$60, R5, R19;Cg;MOVD	(R4)(R19), R20;SUB	$52, R5, R21;Dp;MOVW	(R4)(R21), R22;SUB	$44, R5, R23;Fk;MOVD	(R4)(R23), R24;SUB	$12, R5, R25;Ho;MOVD	R24, (R4)(R25);SUB	$20, R5, R24;Fq;MOVW	R22, (R4)(R24);SUB	$28, R5, R24;Fq;MOVD	R20, (R4)(R24);SUB	$16, R5, R24;Fq;MOVW	R16, (R4)(R24);TBZ	$0, R14, aa;Lk;Sb;aa:;SUB	R17<<3, R14, R14;ab:;SUB	$16, R13, R17;ADD	R16<<3, R14, R14;Biy;MOVW	R14, (R4)(R16);Bjm;Cb;MOVW	R22, (R4)(R13);MOVWU	R17, R13;MOVD	R20, (R4)(R13);MOVWU	R14, R13;MOVW	(R4)(R13), R16;TBNZ	$0, R16, ac;ADD	$44, R16, R16;Da;Bk1;AND	$1, R16, R16;Ip;ac:;UBFX	$1, R16, $1, R16;ad:;MOVWU	R12, R17;Az8;MOVW	(R4)(R13), R20;TBNZ	$0, R20, ae;ADD	$44, R20, R22;Dt;MOVHU	(R4)(R22), R22;BjI;Iq;ae:;UBFX	$3, R20, $1, R22;af:;CBNZW	R22, ah;SUB	$36, R5, R20;Dy;MOVW	(R4)(R23), R22;Atm;CBZW	R20, ag;ADD	R22<<1, R20, R20;Dy;MOVHU	(R4)(R20), R20;ORR	R20, R16, R20;CMPW	$0, R20;AzC;Az8;ag:;ADD	$1, R22, R17;MOVW	R17, (R4)(R23);MOVW	(R4)(R13), R20;ah:;TBZ	$0, R20, ai;Tf;My;ai:;ADD	$36, R20, R17;Ef;Agw;CBNZW	R17, aj;Tf;My;aj:;ADD	$56, R20, R17;Ef;Agw;ak:;SUB	$40, R5, R20;Dy;MOVW	(R4)(R20), R22;ADD	R22, R17, R17;ADD	R16, R17, R16;MOVW	R16, (R4)(R20);Acd;TBNZ	$0, R13, al;MOVW	(R4)(R21), R14;ADD	$20, R13, R16;Da;Atl;MOVW	(R4)(R19), R17;ADD	$16, R13, R20;Dy;Atm;SUB	$56, R5, R21;Dp;And;ADD	$24, R13, R13;Cb;Acd;SUB	$52, R5, R22;ADD	R21, R16, R21;ADD	R17, R20, R17;SUB	$56, R5, R20;CMPW	$0, R16;CSEL	EQ, R14, ZR, R14;Jr;al:;MOVW	(R4)(R19), R16;ADD	$7, R14, R23;Fk;MOVBU	(R4)(R23), R13;SUB	$56, R5, R23;Fk;MOVW	(R4)(R21), R14;MOVW	(R4)(R23), R21;SUB	$52, R5, R22;ADD	R16, R13, R17;SUB	$56, R5, R20;am:;MOVW	R17, (R4)(R19);SUB	$56, R5, R16;Da;ADD	R13, R14, R13;Cb;MOVWU	R21, R14;ORR	R13<<32, R14, R13;MOVD	R13, (R4)(R16);MOVW	(R4)(R15), R13;Aor;MOVW	R13, (R4)(R15);MOVW	(R4)(R10), R14;ADD	$36, R14, R15;Cw;BeU;Ap9;BHI	an;Ci;Hs;an:;SUB	R15<<3, R14, R14;ADD	R13<<3, R14, R13;Cb;MOVD	(R4)(R13), R13;TBNZ	$0, R13, ao;ADD	$12, R13, R14;Cv;ADD	$8, R13, R15;Cw;AwB;Cb;Atk;BeU;Acd;Hh;ao:;UBFX	$40, R13, $4, R15;UBFX	$48, R13, $8, R16;UBFX	$32, R13, $8, R14;MOVD	R16, R13;ap:;SUB	$60, R5, R16;Da;Axj;MOVW	R13, (R4)(R16);MOVWU	R22, R13;Acd;MOVWU	R20, R16;ADD	R15, R21, R17;Ef;CMPW	$0, R15;CSEL	EQ, R13, ZR, R13;ADD	R14, R13, R13;Cb;ORR	R13<<32, R17, R13;MOVD	R13, (R4)(R16);Ci;aq:;CBZW	R2, ar;Asm;An1;AmJ;MOVW	R7, 80(RSP);BdC;Akd;Amo;SUB	$1, R5, R13;SUB	$32, R5, R14;SUB	$48, R5, R15;SUB	$60, R5, R16;SUB	$52, R5, R17;SUB	$44, R5, R19;SUB	$12, R5, R20;SUB	$20, R5, R21;SUB	$28, R5, R22;SUB	$16, R5, R23;SUB	$36, R5, R24;SUB	$40, R5, R25;SUB	$56, R5, R30;SUB	$56, R5, R2;SUB	$60, R5, R26;SUB	$56, R5, R6;Cb;MOVD	R13, 248(RSP);Cv;MOVD	R14, 240(RSP);Cw;MOVD	R15, 232(RSP);Da;MOVD	R16, 224(RSP);Ef;MOVD	R17, 216(RSP);Cg;MOVD	R19, 208(RSP);Dy;MOVD	R20, 200(RSP);Dp;MOVD	R21, 192(RSP);Dt;MOVD	R22, 184(RSP);Fk;MOVD	R23, 176(RSP);Ca;MOVD	R11, 168(RSP);Bk;MOVD	R12, 160(RSP);Fq;MOVD	R24, 152(RSP);Ho;MOVD	R25, 144(RSP);Jb;MOVD	R30, 136(RSP);SUB	$52, R5, R30;MOVW	R30, 88(RSP);SUB	$56, R5, R30;MOVW	R30, 84(RSP);Cd;Asa;Fe;MOVD	R26, 120(RSP);Ao;AmD;SUB	$52, R5, R26;MOVW	R26, 108(RSP);SUB	$56, R5, R2;MOVW	R2, 104(RSP);Ke;ar:;Cm;as:;AgY;Bh;Fi;Nv;Bt;at:;AtK;BfJ;au:;Ch;TBZ	$63, R3, av;De;Al;Aj;Ak;Ag;Amf;Gu;Mn;AaG;Adv;To;ArA;Arm;Ut;Bbm;MOVD	240(RSP), R14;MOVD	232(RSP), R15;MOVD	224(RSP), R16;MOVD	216(RSP), R17;Bbg;MOVD	200(RSP), R20;MOVD	192(RSP), R21;MOVD	184(RSP), R22;MOVD	176(RSP), R23;MOVD	152(RSP), R24;MOVD	144(RSP), R25;BfJ;BgR;Ds;Aa;av:;MOVBU	(R4)(R13), R2;Abp;BEQ	bk;MOVW	(R4)(R14), R2;Cd;Agx;TBNZ	$0, R2, aw;ADD	$36, R2, R26;Fe;Ato;CBZW	R26, aw;ADD	$48, R2, R2;Cd;Agx;CBNZW	R2, bg;aw:;MOVW	64(R0), R2;MOVW	(R4)(R10), R26;CBNZW	R26, ax;Ar;Un;ax:;MOVW	(R4)(R15), R8;ADD	$36, R26, R7;Aw;Aat;Lt;AcO;AaG;Adv;Ar;Un;ay:;MOVD	(R4)(R16), R1;MOVW	(R4)(R17), R9;MOVD	(R4)(R19), R5;MOVD	R5, (R4)(R20);MOVW	R9, (R4)(R21);MOVD	R1, (R4)(R22);MOVW	R8, (R4)(R23);TBZ	$0, R26, az;Id;Hz;az:;SUB	R7<<3, R26, R5;b0:;SUB	$16, R2, R7;ADD	R8<<3, R5, R5;MOVW	R5, (R4)(R11);SUB	$8, R2, R8;Ax;MOVW	R9, (R4)(R8);Aw;MOVD	R1, (R4)(R7);Avz;AdW;TBNZ	$0, R8, b1;ADD	$44, R8, R8;Ax;Am1;AND	$1, R8, R8;Wr;b1:;UBFX	$1, R8, $1, R8;b2:;MOVB	R8, (R4)(R12);Be3;TBNZ	$0, R9, b3;ADD	$44, R9, R1;Bj;MOVHU	(R4)(R1), R1;UBFX	$2, R1, $1, R1;Mm;b3:;UBFX	$3, R9, $1, R1;b4:;CBNZW	R1, b6;MOVW	(R4)(R19), R9;MOVW	(R4)(R24), R1;CBZW	R1, b5;ADD	R9<<1, R1, R1;Bj;MOVHU	(R4)(R1), R1;ORR	R1, R8, R1;CMPW	$0, R1;CSET	NE, R8;MOVB	R8, (R4)(R12);b5:;Ahf;MOVW	R1, (R4)(R19);Be3;b6:;TBZ	$0, R9, b7;Ha;Hi;b7:;ADD	$36, R9, R1;Bj;Anc;CBNZW	R1, b8;Ha;Hi;b8:;ADD	$56, R9, R9;Be;Xz;b9:;MOVW	(R4)(R25), R1;ADD	R1, R9, R9;Ape;MOVW	R8, (R4)(R25);Aat;TBNZ	$0, R7, ba;MOVW	(R4)(R17), R5;ADD	$20, R7, R8;Ax;Th;MOVW	(R4)(R16), R9;ADD	$16, R7, R1;Bj;Anc;MOVW	(R4)(R6), R2;ADD	$24, R7, R7;Aw;Aat;ADD	R2, R8, R2;ADD	R9, R1, R9;AhE;CSEL	EQ, R5, ZR, R5;Bo;Sl;MOVW	104(RSP), R30;BfJ;Qi;ba:;MOVW	(R4)(R16), R8;ADD	$7, R5, R1;Bj;MOVBU	(R4)(R1), R7;MOVW	(R4)(R17), R5;Bo;Sl;MOVW	(R4)(R6), R2;ADD	R8, R7, R9;MOVW	88(RSP), R26;bb:;MOVW	R9, (R4)(R16);ADD	R7, R5, R5;As;Akj;ORR	R5<<32, R7, R5;Pg;Bc8;MOVW	(R4)(R15), R5;Ov;MOVW	R5, (R4)(R15);MOVW	(R4)(R10), R7;ADD	$36, R7, R8;Ax;Th;Zn;BHI	bc;Ag;Gu;Mn;AaG;Adv;To;BgR;Ci;Un;bc:;SUB	R8<<3, R7, R7;ADD	R5<<3, R7, R5;As;AlQ;TBNZ	$0, R5, bd;ADD	$12, R5, R7;Aw;ADD	$8, R5, R8;Ax;Acx;As;Aat;Th;AgA;Sd;bd:;UBFX	$40, R5, $4, R8;UBFX	$48, R5, $8, R7;UBFX	$32, R5, $8, R5;MOVD	R0, 288(RSP);Ee;AdK;Pm;MOVD	288(RSP), R0;be:;ADD	R9, R5, R5;Aac;MOVW	R5, (R4)(R9);MOVWU	R26, R5;AgA;Jb;ADD	R8, R2, R2;Cd;AhE;CSEL	EQ, R5, ZR, R5;ADD	R7, R5, R5;As;ORR	R5<<32, R2, R5;MOVD	R5, (R4)(R30);Ag;Gu;Mn;AaG;Adv;To;BgR;Ci;bf:;CBNZW	R2, at;Cm;Kr;bg:;Aox;Aoy;Az;Ath;Als;BHS	bj;Amo;Acy;Als;Bj2;Afo;AfM;CSEL	HI, R6, R9, R6;Bh3;LSL	$5, R6, R9;SUB	R6<<2, R9, R2;CBNZW	R7, bh;Agn;Jn;Ch;Bh;Jh;Hr;AcM;Er;Ap;Fr;Cf;Afc;Ai;Bl;Ah;Ba;Cn;Cy;Ac4;bh:;Ai7;Ajf;Ch;Bh;Alw;AcV;BHS	bu;Er;Ap;Xu;Cf;BNE	bt;Ai;Gh;Ah;Bc;Br;By;Cq;Bv;Cc;bi:;MOVD	256(RSP), R1;AuB;Aj3;MOVD	264(RSP), R1;MOVW	(R3)(R1), R9;Aox;Gu;AiI;Pm;At;Xq;Ey;Ar0;bj:;MOVW	R6, (R4)(R8);MOVD	272(RSP), R1;MOVW	R7, (R4)(R1);LSL	$5, R9, R1;SUB	R9<<2, R1, R1;ADD	R7, R1, R1;Ci;Abz;bk:;Aox;Aoy;Az;Ath;Als;BHS	bn;Amo;Acy;Als;Bj2;Afo;AfM;CSEL	HI, R6, R9, R6;Au9;LSL	$5, R6, R9;SUB	R6<<2, R9, R2;CBNZW	R7, bl;Agn;Jn;Ch;Bh;Jh;Hr;AeX;Er;Ap;Fr;Cf;AcR;Ai;Bl;Ah;Ba;Cn;Cy;Aby;bl:;Ai7;Ajf;Ch;Bh;Alw;AcV;AeW;Er;Ap;Xu;Cf;Abn;Ai;Gh;Ah;Bc;Br;By;Cq;Bv;Cc;bm:;MOVD	256(RSP), R1;Ajq;Aj3;MOVD	264(RSP), R1;MOVW	(R3)(R1), R9;Aox;Gu;AiI;Pm;At;Xq;Ey;Ar0;bn:;MOVW	R6, (R4)(R8);Bbp;MOVW	R7, (R4)(R2);LSL	$5, R9, R2;SUB	R9<<2, R2, R2;ADD	R7, R2, R1;Ah4;bo:;SUB	$8, R5, R6;Ao;AdV;AoD;Aw;AaK;Bi9;Ao;Aic;ADD	$16, R1, R7;Aw;Bdk;SUB	$24, R5, R6;Ao;Aic;Ao0;Aw;Bdk;SUB	$32, R5, R6;Ao;Aic;AaN;Bdk;Bl;Kr;bp:;Ae;Ad;Ac;bq:;Ab;br:;Ae;Ad;Ac;bs:;Ab;bt:;Ae;Ad;Ac;bu:;Ab;bv:;Ae;Ad;Ac;bw:;Ab;Fa

TEXT ·Fn320(SB), $16-28
Dl;Dj;Dm;Dw;Ep;Cr;Aof;AaB;MOVW	(R4)(R5), R7;CBNZW	R7, a0;Bu;Ir;a0:;ADD	$24, R1, R8;Ax;Vl;ADD	$36, R7, R10;Az;Ajd;AhM;We;Bu;Ir;a1:;Av9;Ca;MOVD	(R4)(R11), R12;ADD	$20, R1, R13;Cb;MOVW	(R4)(R13), R14;ADD	$28, R1, R15;Cw;MOVD	(R4)(R15), R16;ADD	$20, R2, R17;Ef;MOVD	R16, (R4)(R17);ADD	$12, R2, R16;Da;MOVW	R14, (R4)(R16);ADD	$4, R2, R16;Da;MOVD	R12, (R4)(R16);ADD	$16, R2, R16;Da;MOVW	R9, (R4)(R16);TBZ	$0, R7, a2;Rc;Cp;a2:;SUB	R10<<3, R7, R7;a3:;SUB	$16, R6, R10;ADD	R9<<3, R7, R7;Cd;MOVW	R7, (R4)(R2);SUB	$8, R6, R2;Cd;MOVW	R14, (R4)(R2);MOVWU	R10, R2;MOVD	R12, (R4)(R2);MOVWU	R7, R2;BeX;TBNZ	$0, R6, a4;ADD	$44, R6, R6;Ao;MOVHU	(R4)(R6), R6;AND	$1, R6, R6;Fl;a4:;UBFX	$1, R6, $1, R6;a5:;Bs;MOVB	R6, (R4)(R3);MOVW	(R4)(R2), R9;TBNZ	$0, R9, a6;ADD	$44, R9, R10;Az;Bk0;UBFX	$2, R10, $1, R10;If;a6:;UBFX	$3, R9, $1, R10;a7:;CBNZW	R10, a9;ADD	$36, R1, R9;Be;MOVW	(R4)(R15), R10;Xz;CBZW	R9, a8;ADD	R10<<1, R9, R9;Be;AsZ;ORR	R6, R9, R9;ApR;Gw;MOVB	R6, (R4)(R3);a8:;ADD	$1, R10, R3;MOVW	R3, (R4)(R15);MOVW	(R4)(R2), R9;a9:;TBZ	$0, R9, aa;Iz;Eo;aa:;ADD	$36, R9, R3;Bs;Agy;CBNZW	R3, ab;Iz;Eo;ab:;ADD	$56, R9, R3;Bs;Agy;ac:;ADD	$32, R1, R9;Be;Be4;ADD	R10, R3, R3;ADD	R6, R3, R3;MOVW	R3, (R4)(R9);Agx;TBNZ	$0, R2, ad;BeT;ADD	$20, R2, R6;Ao;AdV;MOVW	(R4)(R11), R7;ADD	$16, R2, R9;Be;Xz;AkD;Az;Ajd;ADD	$24, R2, R2;Cd;Agx;Awq;ADD	R10, R6, R10;AkS;AoB;AhD;Azr;Ld;ad:;MOVW	(R4)(R11), R6;ADD	$7, R7, R14;Cv;MOVBU	(R4)(R14), R2;ADD	$16, R1, R14;Cv;BeT;MOVW	(R4)(R14), R10;Awq;ADD	R2, R6, R7;AoB;ae:;MOVW	R7, (R4)(R11);Awk;Ao;ADD	R2, R3, R2;Cd;MOVWU	R10, R3;ORR	R2<<32, R3, R2;MOVD	R2, (R4)(R6);MOVW	(R4)(R8), R2;Ahb;MOVW	R2, (R4)(R8);Agz;ADD	$36, R3, R5;As;AgA;CMPW	R2, R5;BLS	ah;SUB	R5<<3, R3, R3;ADD	R2<<3, R3, R2;Cd;MOVD	(R4)(R2), R2;TBNZ	$0, R2, af;Aez;Bs;AeE;As;Ow;Cd;Agy;AgA;Agx;Kc;af:;UBFX	$40, R2, $4, R5;UBFX	$48, R2, $8, R6;UBFX	$32, R2, $8, R3;Tc;ag:;ADD	$12, R1, R1;Bj;ADD	R7, R2, R2;Yj;MOVWU	R12, R1;Anc;BiG;ADD	R10, R5, R6;Ao;AhC;CSEL	EQ, R1, ZR, R1;ADD	R3, R1, R1;Bj;ORR	R1<<32, R6, R1;MOVD	R1, (R4)(R2);ah:;Cz;ai:;Dg;Bt

TEXT ·Fn321(SB), $192-20
Dl;Dj;Dm;Dw;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Cs;Aa;a0:;Du;AaB;SUB	$80, R6, R7;Tr;Ao0;Aw;Vn;Ak8;Abd;MOVW	R6, 88(RSP);Bdw;Aem;SUB	$28, R6, R9;Akc;SUB	$60, R6, R10;MOVW	R10, 68(RSP);AdL;Gc;a1:;An6;Cm;a2:;Px;Bb;Fi;Nv;Bt;a3:;Bf;Ag;Aq;AjT;AgT;BgH;En;AjY;a4:;Au;TBZ	$63, R4, a5;MOVD	R5, 168(RSP);MOVW	R8, 64(RSP);Av;Al;Aj;Ak;Ag;Aq;AjT;AbO;AjY;Od;MOVW	64(RSP), R8;AgT;BgH;Cs;Aa;a5:;SUB	$1, R8, R11;MOVW	R11, (R5)(R7);ADD	$4, R1, R11;Ca;Att;LSL	$5, R8, R13;SUB	R8<<2, R13, R8;ADD	R12, R8, R8;SUB	$28, R8, R12;Bk;Aq6;SUB	$32, R6, R13;Cb;MOVD	R12, (R5)(R13);SUB	$20, R8, R12;Bk;Aq6;SUB	$24, R6, R14;Cv;MOVD	R12, (R5)(R14);SUB	$12, R8, R12;Bk;Aq6;SUB	$16, R6, R15;Cw;MOVD	R12, (R5)(R15);SUB	$4, R8, R12;Bk;Ti;SUB	$8, R6, R16;Da;MOVW	R12, (R5)(R16);SUB	$56, R8, R8;Ax;Ya;Ax;MOVW	(R5)(R8), R12;TBNZ	$0, R12, a8;ADD	$36, R12, R17;Ef;Atu;CBZW	R17, a8;MOVWU	R1, R17;ADD	$66, R12, R12;Bk;Aca;Atu;CBZW	R12, a6;ADD	$8, R17, R19;Cg;Bfc;ADD	$84, R19, R20;Dy;MOVW	(R5)(R20), R20;ADD	$36, R19, R19;Cg;Am4;MULW	R12, R19, R12;ADD	R12<<1, R20, R12;If;a6:;Ra;a7:;SUB	$36, R6, R19;Cg;MOVW	R12, (R5)(R19);SUB	$64, R6, R12;Bk;MOVW	R17, (R5)(R12);AfP;SUB	$72, R6, R12;Bk;AsE;Ig;a8:;SUB	$72, R6, R8;Ax;MOVD	ZR, (R5)(R8);SUB	$36, R6, R8;Ax;MOVW	ZR, (R5)(R8);Ag2;Ya;SUB	$64, R6, R12;Bk;Bib;a9:;MOVWU	R9, R8;AfP;Biv;AsE;SUB	$20, R6, R8;Ax;Ya;SUB	$52, R6, R12;Bk;Bib;MOVW	(R5)(R15), R8;SUB	$48, R6, R12;Bk;Bib;SUB	$12, R6, R8;Ax;AfP;SUB	$44, R6, R12;Bk;AsE;SUB	$73, R6, R8;Ax;MOVB	ZR, (R5)(R8);Au;Bb;Ex;MOVW	R2, R12;CMP	R5, R12;BHS	b4;ADD	R12<<4, R4, R4;Cx;MOVD	Ty6(SB), R5;Ek;Mw;MOVD	R11, 152(RSP);MOVD	R13, 144(RSP);MOVD	R14, 136(RSP);MOVD	R15, 128(RSP);MOVD	R16, 120(RSP);AmN;Bb5;Gs;SUB	$72, R6, R1;AuF;SUB	$32, R6, R2;AuX;SUB	$73, R6, R3;BhR;Ga;Aa;Cr;Eg;Bam;Fh;Hx;Wa;Adh;Aee;Sb;aa:;Adh;Vk;Hp;Aee;CMPW	R8, R9;BHI	ag;ab:;SUB	$1, R7, R4;Bb;Kh;AlS;CMP	R7, R8;AcL;ADD	R8<<4, R4, R4;Cx;MOVD	Ty6(SB), R1;Lb;Abm;Gs;AgJ;Auz;AnQ;Ga;Dr;Jv;Nf;CBZW	R0, af;ac:;Mg;Bjw;AmB;Bf;Al;Aj;Ak;Dr;MOVD	176(RSP), R5;Bi;ad:;Mn;AhX;Kp;Aa6;AfS;Vn;Ax;Ya;TBNZ	$0, R8, ae;Awz;Be;Aaw;CBZW	R9, ae;ADD	$48, R8, R8;Ax;Ya;CBNZW	R8, ai;ae:;Tx;Vb;LDP	40(R4), (R5, R8);Add;CMP	R8, R9;AeQ;ADD	R9<<4, R5, R5;AbF;MOVD	Ty6(SB), R1;Gq;Zf;BaS;Bf;AgJ;Auz;AnQ;CALL	(R5);Dr;Jv;Nf;CBNZW	R0, ac;af:;Od;Vn;Ak8;BHS	a3;Kd;ag:;MOVD	R9, R8;Eb;Po;In;AjY;Qg;ah:;Bf;Tq;En;AjY;Qg;ai:;AfV;Ane;Aov;Mt;ADD	$12, R9, R9;Be;Aau;MOVD	152(RSP), R11;Att;Rz;AcH;AmR;AkP;Rz;CSINC	HI, R10, R6, R6;Afo;MOVD	$8, R8;CSEL	HI, R6, R8, R6;MOVW	R6, 76(RSP);LSL	$5, R6, R8;SUB	R6<<2, R8, R2;CBNZW	R12, aj;BdY;Ang;Aol;MOVD	R8, 168(R4);Bky;Lq;AeP;ADD	R5<<4, R8, R5;AbF;Fr;Gq;Wh;Ai;Bf;Bl;Ah;Ba;Cn;Cy;My;aj:;BkX;Ang;Aol;MOVD	R8, 168(R4);Bky;Lq;Abc;ADD	R5<<4, R8, R5;AbF;Xu;Gq;Abk;Ai;Bf;AiK;Ah;Bc;Br;By;Cq;Bv;Cc;ak:;Ik;To;MOVW	R9, (R3)(R7);Od;MOVW	(R3)(R7), R6;Aov;MOVD	152(RSP), R11;Eq;MOVD	R0, R12;Av;Nm;Pn;AfS;al:;MOVW	R8, (R5)(R3);MOVW	R12, (R5)(R11);LSL	$5, R6, R2;SUB	R6<<2, R2, R2;ADD	R12, R2, R2;Cz;Hs;am:;AfV;Ane;Ahe;Gm;ADD	$12, R8, R8;Ax;On;Ba9;Ajg;Ac1;Wd;AmN;ADD	R9, R9, R9;Ac1;Bj6;Afo;AbK;CSEL	HI, R6, R7, R6;Bh2;LSL	$5, R6, R7;SUB	R6<<2, R7, R2;CBNZW	R11, an;Agn;Vm;Ym;AiZ;Bkx;Zi;AcJ;Ahq;AbF;Fr;Gq;Zd;Ai;Bf;Bl;Ah;Ba;Cn;Cy;Hy;an:;Ai6;Vm;Ym;AiZ;Bkx;Zi;BHS	as;Ahq;AbF;Xu;Gq;Abi;Ai;Bf;Ta;Ah;Bc;Br;By;Cq;Bv;Cc;ao:;Pe;Rl;MOVW	R9, (R3)(R8);Ari;MOVW	(R3)(R8), R6;Ahe;Ba9;Eq;Xn;Av;AdL;Pn;ap:;Avb;MOVW	R11, (R5)(R10);AqA;SUB	R6<<2, R3, R3;ADD	R11, R3, R2;AfS;AfI;aq:;Ly;Ky;ADD	$24, R2, R8;Ax;MOVW	R3, (R5)(R8);Pf;Aq7;Awl;Ax;BcP;Sk;Aq7;Ahn;Ax;BcP;BaT;Cd;MOVD	R3, (R5)(R2);AjY;Et;Bf;Ix;Bl;Ew;ar:;Ad;Ac;as:;Ab;at:;Ad;Ac;au:;Ab;av:;Ad;Ac;aw:;Ab;ax:;Ad;Ac;ay:;Ab;az:;Ad;Ac;b0:;Ab;b1:;Bf;Ad;Ac;b2:;Ab;b3:;Bf;Bd;Ad;Ac;b4:;Ab;Fa

TEXT ·Fn324(SB), $160-20
Dl;Dj;Dm;Dw;Ep;Cr;Ask;AoN;As;AwH;AwI;Ne;ADD	$12, R3, R9;Avk;AgA;MOVW	R5, 64(RSP);Ag1;MOVD	R10, 136(RSP);Ao;Aaq;MOVWU	R3, R11;MOVD	R11, 120(RSP);MOVWU	R3, R12;MOVD	R12, 112(RSP);MOVWU	R1, R13;MOVD	R13, 104(RSP);Aw;Ai0;MOVWU	R3, R14;MOVD	R14, 88(RSP);Bs;MOVD	R3, 80(RSP);Bis;MOVD	R15, 72(RSP);Qg;a0:;BeV;LSL	$3, R9, R17;Axm;ADD	R16, R17, R17;MOVWU	R17, R19;MOVD	(R4)(R19), R21;LSL	$3, R2, R22;BjP;Axi;MOVWU	R16, R23;MOVD	(R4)(R23), R23;MOVD	R23, (R4)(R19);ADD	$8, R17, R19;ADD	$8, R16, R23;Fk;MOVD	(R4)(R23), R23;Cg;MOVD	(R4)(R19), R24;MOVD	R23, (R4)(R19);ADD	$16, R17, R17;Ef;MOVD	(R4)(R17), R19;ADD	$16, R16, R16;Da;MOVD	(R4)(R16), R16;MOVD	R16, (R4)(R17);BeV;ADD	R22, R16, R16;MOVWU	R16, R17;MOVD	R21, (R4)(R17);ADD	$8, R16, R17;Ef;MOVD	R24, (R4)(R17);ADD	$16, R16, R16;Da;MOVD	R19, (R4)(R16);MOVD	R20, R9;AiI;a1:;AvJ;TBZ	$63, R1, a2;MOVW	R2, 60(RSP);Al;Aj;Ak;MOVW	60(RSP), R2;BbO;Gx;Aum;Lh;Uz;Tn;Are;MOVD	120(RSP), R11;MOVD	112(RSP), R12;MOVD	104(RSP), R13;MOVD	88(RSP), R14;MOVD	72(RSP), R15;Bi;Aa;a2:;ADD	R2, R2, R8;ORR	$1, R8, R16;CMPW	R16, R5;BHI	a3;Agd;AjP;Ip;a3:;MOVW	(R4)(R10), R17;LSL	$3, R2, R19;Ao6;LSL	$3, R16, R20;Axo;ADD	R17, R20, R20;AoS;Dp;And;MOVW	(R4)(R6), R22;Axl;Kq;BHI	a4;MOVD	R9, R19;Fl;a4:;MOVW	(R4)(R11), R19;LSL	$2, R21, R21;BjO;ADD	R19, R21, R19;MOVD	R19, R9;MOVW	68(RSP), R19;a5:;ADD	$4, R17, R21;Dp;And;Azi;BLO	a6;MOVD	R19, R21;If;a6:;MOVW	(R4)(R12), R22;LSL	$2, R21, R21;BjO;Axs;MOVD	R21, R19;AjP;a7:;ADD	$18, R20, R22;Dt;MOVW	(R4)(R22), R22;AND	$4095, R22, R23;ADD	$4, R9, R24;Fq;Atn;CMPW	R23, R24;BHI	a8;Agd;Ip;a8:;ADD	$18, R17, R24;Fq;Atn;AND	$4095, R24, R25;ADD	$4, R19, R26;Fe;Ato;Azj;BLS	ab;Be;Xz;BlE;BlB;ADD	R22, R9, R9;Be;Xz;Cg;Aje;BlF;BlC;Axr;Cg;Aje;CMPW	R9, R19;AcN;ADD	$16, R20, R9;Be;AsZ;ADD	$16, R17, R19;Cg;Bk3;CMPW	R9, R19;BEQ	a9;AeO;Agd;Ip;a9:;ADD	$8, R20, R9;Be;Xz;AwT;Ef;Agw;Aqk;AeO;Agd;Ip;aa:;BLS	ac;ab:;Agd;Bcp;Ip;ac:;Agd;ad:;ADD	$2, R8, R16;CMPW	R16, R5;BHI	ae;MOVD	R21, R20;Jr;ae:;MOVW	(R4)(R13), R17;LSL	$3, R2, R19;Ao6;AzW;AxJ;ADD	R17, R8, R8;ADD	$52, R8, R20;Dy;Atm;MOVW	(R4)(R7), R22;Axl;Aqb;BHI	af;MOVD	R21, R19;Kc;af:;MOVW	(R4)(R14), R19;LSL	$2, R20, R20;Axo;ADD	R19, R20, R19;MOVD	R19, R21;MOVW	68(RSP), R19;ag:;ADD	$4, R17, R20;Dy;Atm;CMPW	R22, R20;BLO	ah;MOVD	R19, R20;Ir;ah:;MOVW	(R4)(R3), R22;LSL	$2, R20, R20;Axo;ADD	R22, R20, R20;MOVD	R20, R19;MOVW	68(RSP), R20;ai:;ADD	$66, R8, R22;Dt;MOVW	(R4)(R22), R22;AND	$4095, R22, R23;ADD	$4, R21, R24;Fq;Atn;CMPW	R23, R24;BLS	am;ADD	$18, R17, R24;Fq;Atn;AND	$4095, R24, R25;ADD	$4, R19, R26;Fe;Ato;Azj;BLS	al;Dp;And;BlE;BlB;Axs;Dp;And;Cg;Aje;BlF;BlC;Axr;Cg;Aje;CMPW	R21, R19;Zb;ADD	$64, R8, R19;Cg;Bk3;ADD	$16, R17, R21;Dp;MOVHU	(R4)(R21), R21;Azg;BEQ	aj;BLS	am;Jq;aj:;ADD	$56, R8, R8;Ax;Th;AwT;Ef;Agw;CMPW	R8, R17;BHI	al;Jr;ak:;BLS	am;al:;Bcp;am:;CMPW	R9, R2;BNE	a0;Aga;Bt

TEXT ·Fn327(SB), $528-32
Dl;Dj;Dm;Dw;Ep;Tv;Akh;Bir;Fh;BjB;Gh;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Tu;Pm;Aa;a0:;ArG;MOVW	64(R0), R9;MOVW	R9, 188(RSP);SUB	$48, R9, R10;MOVW	R10, 168(RSP);AuJ;ADD	$28, R2, R11;Ca;Bb3;MOVW	ZR, (R8)(R11);ADD	$16, R2, R12;Bk;Bb9;MOVW	ZR, (R8)(R12);BiA;Bcf;MOVW	(R8)(R13), R14;SUB	$2, R9, R15;Cw;MOVD	R15, 448(RSP);MOVB	ZR, (R8)(R15);SUB	$4, R9, R16;Da;MOVD	R16, 440(RSP);MOVH	ZR, (R8)(R16);ADD	R3<<5, R14, R14;Cv;MOVW	(R8)(R14), R14;MOVW	R14, 184(RSP);TBNZ	$31, R6, a2;AND	$536870911, R6, R17;MOVD	$536870903, R19;CMPW	R19, R17;We;Tf;AdP;AdQ;Cp;a1:;AsT;MOVW	(R8)(R17), R8;Jd;Fo;LDP	40(R0), (R7, R17);CMP	R17, R8;BHS	cs;Ahr;Afw;MOVD	Ty0(SB), R8;Ak3;BNE	cr;ADD	$9, R6, R2;MOVW	R2, 236(RSP);Ai;LSL	$3, R2, R1;Ah;Ba;MOVD	32(R2), R8;MOVD	168(R2), R7;MOVD	472(RSP), R3;MOVW	(R8)(R3), R4;MOVW	236(RSP), R5;AND	$536870911, R5, R5;Ag;Aq;Bg;Tu;AgP;AnC;Qu;Uy;Iv;MOVW	184(RSP), R14;MOVD	448(RSP), R15;MOVD	440(RSP), R16;MOVD	R4, R17;MOVD	R0, R19;Bdg;Aa;Dk;Qb;Cp;a2:;Tf;AdP;AdQ;a3:;ADD	$24, R2, R21;Dp;MOVD	R21, 432(RSP);ADD	$1, R17, R22;ADD	$32, R2, R23;Fk;MOVD	R23, 424(RSP);MOVW	(R8)(R23), R24;MOVW	(R8)(R21), R25;CMPW	R22, R24;BHS	a6;MOVW	R19, 292(RSP);MOVW	R20, 288(RSP);ADD	R24, R24, R24;CMPW	R22, R24;CSINC	HI, R24, R17, R17;AyX;Aib;CSEL	HI, R17, R22, R17;MOVW	R17, 284(RSP);LSL	$3, R17, R22;BjP;CBNZW	R25, a4;MOVD	·_consts+48(SB), R24;MOVW	(R8)(R24), R8;Jd;Fo;Bkh;CMP	R24, R8;BHS	cq;Ahr;Afw;MOVD	Ty0(SB), R8;Ak3;BNE	cp;Bz;AbZ;Bw;Ba;Cn;Cy;Fl;a4:;MOVD	·_consts+56(SB), R24;MOVW	(R8)(R24), R8;Jd;Fo;Bkh;CMP	R24, R8;BHS	co;Ahr;Afw;MOVD	Ty5(SB), R8;Ak3;BNE	cn;Ai;MOVD	R25, R1;MOVD	R22, R2;Ah;Bc;Br;By;Cq;Bv;Cc;a5:;MOVD	424(RSP), R5;MOVW	284(RSP), R6;Rp;BbM;MOVW	(R3)(R6), R17;ADD	$1, R17, R22;Ag;Aq;Qb;Tu;AgP;AnC;Qu;Uy;Iv;MOVW	184(RSP), R14;MOVD	448(RSP), R15;MOVD	440(RSP), R16;MOVW	292(RSP), R19;MOVW	288(RSP), R20;ArQ;ArP;Asg;MOVD	R0, R25;Qx;Aa;Bg;Dk;a6:;MOVW	R22, (R8)(R11);LSL	$3, R17, R17;Axm;ADD	R25, R17, R17;ADD	$20, R17, R22;Dt;Aaa;MOVB	R24, (R8)(R22);MOVW	R25, (R8)(R21);ADD	$16, R17, R22;Dt;MOVW	ZR, (R8)(R22);ADD	$12, R17, R22;Dt;MOVW	R20, (R8)(R22);ADD	$8, R17, R20;Dy;MOVW	ZR, (R8)(R20);MOVBU	(R8)(R15), R15;ADD	$23, R17, R20;Dy;MOVB	R15, (R8)(R20);MOVHU	(R8)(R16), R15;ADD	$21, R17, R16;Da;MOVH	R15, (R8)(R16);ADD	$4, R17, R15;Cw;MOVW	R19, (R8)(R15);MOVWU	R17, R15;MOVW	R14, (R8)(R15);MOVW	(R8)(R11), R14;CBZW	R14, a7;No;Ig;a7:;ADD	$20, R2, R3;Bs;MOVW	(R8)(R3), R3;Rs;Bm;MOVW	R3, (R8)(R4);ADD	$12, R2, R2;Cd;MOVD	(R8)(R2), R2;Bj;MOVD	R2, (R8)(R1);Akb;Fo;Bt;a8:;Ae;Ag;Qw;AmT;Tu;AgP;AnC;Qu;AdJ;ArQ;ArP;Ab2;No;MOVD	R8, R14;Ab1;Dk;Qb;a9:;AuU;MOVW	R15, 116(RSP);Jd;TBZ	$63, R7, aa;MOVD	R8, 480(RSP);Gh;Al;Aj;Ak;Ag;Aq;Bg;Dk;Qb;Tu;MOVD	480(RSP), R8;AgP;AnC;Qu;Uy;Iv;BgS;MOVW	116(RSP), R15;ArQ;ArP;Pm;Aa;aa:;MOVW	(R8)(R21), R16;LSL	$3, R15, R17;Axm;ADD	R16, R17, R16;MOVWU	R16, R19;Jd;MOVW	R4, R20;MOVW	(R8)(R19), R8;Fo;LDP	40(R0), (R7, R19);CMP	R19, R20;BHS	cm;ADD	R20<<4, R7, R7;Afw;MOVD	Ty5(SB), R19;CMP	R19, R7;BNE	cl;Bhz;Bid;MOVW	R17, 308(RSP);Ai;Bd;Bcp;Ah;MOVW	R0, 232(RSP);Bc;Br;By;TBZ	$0, R0, ac;TBNZ	$1, R0, ab;Nj;Vx;Mu;Iv;Ml;ab:;At1;ADD	$12, R6, R7;Aw;Aw1;Ax;ADD	$4, R6, R9;Be;Aat;Th;Xz;Yf;Gh;AmS;AsK;Ps;Iq;ac:;Yf;ADD	$144, R6, R7;Aw;MOVHU	(R4)(R7), R7;TBNZ	$1, R0, ae;CBZW	R7, ad;Nj;Vx;Mu;Iv;MOVD	R6, R14;Ii;ad:;Nj;Vx;Mu;Iv;Ml;ae:;Ps;ADD	$12, R8, R9;Be;ADD	$8, R8, R10;Az;AwJ;Ca;MOVW	(R4)(R9), R1;MOVW	(R4)(R10), R9;MOVW	(R4)(R11), R10;CBNZW	R7, ag;af:;Ci;AbC;ag:;CBNZW	R1, ah;Ar;Cm;AbC;ah:;MOVD	·_consts+40(SB), R7;Jn;Ce;Jk;AhQ;Hr;BHS	ck;Hv;Cx;AdN;Ek;Gn;Bg6;MOVW	R9, 112(RSP);MOVW	R10, 280(RSP);Gs;Ae;MOVD	$8, R2;Ga;AnV;Bc;Br;Bc4;By;AtP;LSL	$3, R6, R7;CBZW	R7, ai;MOVD	R5, 312(RSP);Bi;MOVW	280(RSP), R2;Ae;Nm;Af;An;Bp;Hq;Aed;Bc;ArT;MOVD	312(RSP), R5;AtP;ai:;CBZW	R6, aj;Bo;Et;JMP	cb;aj:;Cm;AtK;Df;ak:;Bc4;MOVW	R1, 256(RSP);MOVW	R0, 228(RSP);MOVW	R2, 264(RSP);MOVW	R6, 260(RSP);Nj;AdW;Bii;LSL	$4, R8, R9;Mu;ADD	$12, R10, R11;ADD	$1, R8, R12;MOVW	R12, 224(RSP);SUB	$4, R9, R9;Ca;MOVD	R11, 448(RSP);Iv;Ajw;MOVD	R12, R15;Jr;al:;SUB	$16, R9, R9;BcC;am:;MOVW	R9, 220(RSP);MOVW	R12, 304(RSP);Ce;TBZ	$63, R5, an;Ae;Bd;Al;Aj;Ak;AnE;AnG;Bc;ArT;AnF;Nj;AjQ;Bgu;Mu;BbL;MOVW	304(RSP), R12;Iv;Ajw;MOVW	224(RSP), R15;Fn;AnD;an:;Ays;AcG;MOVW	(R4)(R11), R16;MOVW	(R4)(R13), R17;ADD	R9, R16, R19;Cg;Aje;ADD	R19<<5, R17, R17;Ef;Agw;SUB	$1, R12, R20;CMPW	R14, R17;Ae5;MOVW	R19, 244(RSP);ADD	$20, R10, R17;Ef;MOVW	(R4)(R17), R21;CMPW	R15, R21;BHS	ao;BkX;AgB;Ce;Jk;AzR;Abo;BHS	c9;Hv;Cx;AdN;Ek;BNE	c8;MOVW	R20, 300(RSP);MOVD	R17, 440(RSP);Gs;LSL	$4, R15, R2;Ae;Aam;Ga;Bc;Br;By;AiD;MOVW	224(RSP), R7;Gl;MOVD	464(RSP), R6;Vk;AnE;AnG;AnF;Nj;Bgu;Mu;BbL;MOVW	304(RSP), R12;Iv;Ajw;MOVW	244(RSP), R19;MOVW	300(RSP), R20;BbT;AnD;ao:;CMPW	R20, R8;BLS	ap;SUB	R12, R8, R8;Hp;LSL	$4, R8, R8;CBZW	R8, ap;MOVD	R5, 416(RSP);MOVW	R16, 296(RSP);MOVD	R4, 512(RSP);ADD	R16, R9, R4;ADD	$20, R4, R1;ADD	$4, R4, R2;Ae;AdL;Af;An;Bp;Hq;AnD;AnE;AnG;Bc;MOVD	512(RSP), R4;MOVD	416(RSP), R5;AnF;Nj;Bgu;Mu;BbL;Iv;Ajw;MOVW	296(RSP), R16;MOVW	244(RSP), R19;ap:;ADD	R16, R9, R8;Awn;Be;MOVW	R19, (R4)(R9);ADD	$12, R8, R9;Be;MOVW	R2, (R4)(R9);AkO;Be;Au8;ADD	$4, R8, R6;Ao;BgY;MOVW	R16, (R4)(R11);MOVW	(R4)(R7), R6;AaS;AaK;CBZW	R1, aq;Vx;Hz;aq:;Vx;Ii;ar:;MOVW	(R4)(R13), R8;Vx;ADD	R9<<5, R8, R11;ADD	$16, R11, R12;Bk;ADD	$12, R11, R15;Cw;AwS;Ca;ADD	$4, R10, R16;Da;MOVW	(R4)(R16), R17;Av3;ADD	$8, R10, R20;Dy;MOVW	(R4)(R20), R21;Atj;BeU;Ati;Azg;BHS	as;ADD	R21, R21, R21;Bd1;MOVW	(R4)(R22), R4;Ce;Jk;Bku;Azg;CSINC	HI, R21, R17, R17;AyX;AlP;CSEL	HI, R17, R19, R17;CMP	R22, R4;BHS	c7;Hv;Cx;AdN;Ek;BNE	c6;MOVW	R12, 152(RSP);MOVW	R15, 92(RSP);MOVW	R11, 148(RSP);MOVD	R16, 448(RSP);MOVD	R20, 440(RSP);MOVW	R17, 216(RSP);Gs;LSL	$5, R17, R2;Ae;Pp;Ga;Bc;Br;By;AiD;MOVW	216(RSP), R7;Gl;Amk;MOVW	(R4)(R6), R17;Av3;AnE;AnG;Nj;Vx;Mu;MOVW	148(RSP), R11;MOVW	152(RSP), R12;Iv;Ajw;MOVW	92(RSP), R15;MOVD	R6, R16;Aak;AnD;AnF;as:;MOVW	R19, (R4)(R16);MOVW	R8, (R4)(R13);ADD	R17<<5, R8, R8;ADD	$8, R8, R17;Ef;MOVW	R11, (R4)(R17);ADD	$28, R8, R11;Ca;MOVW	ZR, (R4)(R11);ADD	$20, R8, R11;Ca;MOVD	ZR, (R4)(R11);ADD	$16, R8, R11;Ca;MOVW	R12, (R4)(R11);Awc;Ca;MOVW	R15, (R4)(R11);AwJ;Ca;MOVW	ZR, (R4)(R11);Ax;MOVW	R14, (R4)(R8);CBZW	R14, at;ADD	$148, R14, R8;Ax;MOVW	(R4)(R8), R11;Yq;MOVW	R11, (R4)(R8);at:;CBZW	R15, au;TBNZ	$0, R15, au;MOVWU	R15, R8;MOVW	(R4)(R8), R11;Yq;MOVW	R11, (R4)(R8);au:;ADD	$12, R10, R8;Ax;MOVW	(R4)(R7), R11;Av0;ADD	$20, R10, R15;Cw;MOVW	(R4)(R15), R17;Atl;MOVW	(R4)(R8), R19;Ap6;AcK;MOVW	R16, 144(RSP);MOVD	R8, 448(RSP);MOVD	R15, 440(RSP);Axk;Ap6;CSINC	HI, R17, R11, R11;Alg;MOVD	$8, R12;BjR;MOVW	R11, 212(RSP);LSL	$4, R11, R12;CBNZW	R19, av;AsT;BeW;Ce;Jk;Bkt;CMP	R17, R4;BHS	c5;Hv;Cx;Vf;Ek;BNE	c4;Bz;Ae;AiK;Bw;Ba;Cn;Cy;Le;av:;Bd0;BeW;Ce;Jk;Bkt;CMP	R17, R4;BHS	c3;Hv;Cx;AdN;Ek;Afd;Gs;Ae;AdE;Bcd;Ga;Bc;Br;By;Cq;Bv;Cc;aw:;AiD;MOVW	212(RSP), R7;Nt;MOVD	464(RSP), R6;MOVW	(R3)(R6), R11;Av0;AnE;AnG;AnF;Nj;MOVD	448(RSP), R8;Vx;Mu;Iv;Ajw;MOVW	144(RSP), R16;MOVD	R0, R19;Eb;AnD;Ey;Bc;ax:;MOVW	R12, (R4)(R7);MOVW	R19, (R4)(R8);ADD	R11<<4, R19, R8;AwJ;Ca;MOVW	R6, (R4)(R11);ADD	$8, R8, R6;Ao;MOVW	R2, (R4)(R6);ADD	$12, R8, R6;Ao;SUB	$1, R16, R11;MOVW	R11, (R4)(R6);MOVWU	R8, R6;BgY;CBNZW	R1, b0;ay:;ADD	$144, R14, R6;Ao;Ben;CBNZW	R8, az;Xr;AgO;Ar3;Aod;AjK;Aml;AiC;Uo;az:;MOVD	R6, 448(RSP);ADD	$28, R14, R11;ADD	$24, R14, R12;ADD	$20, R14, R15;ADD	$16, R14, R16;AjK;SUB	$32, R17, R19;SUB	$24, R17, R20;SUB	$16, R17, R21;SUB	$40, R17, R22;ADD	$44, R14, R14;Ca;MOVD	R11, 440(RSP);Bk;MOVD	R12, 408(RSP);Cw;MOVD	R15, 400(RSP);Da;MOVD	R16, 392(RSP);Cg;MOVD	R19, 384(RSP);Dy;MOVD	R20, 376(RSP);Dp;MOVD	R21, 368(RSP);Dt;MOVD	R22, 360(RSP);AgO;MOVWU	R1, R23;MOVD	R23, 352(RSP);AsO;Aml;AiC;Xr;AnI;Ar3;Aod;Sd;b0:;Bgx;TBNZ	$1, R0, b7;b1:;ADD	$52, R10, R6;Ao;MOVW	64(R3), R8;SUB	$16, R8, R11;At0;ADD	$8, R12, R14;Cv;Be0;MOVW	R11, 64(R3);MOVW	(R4)(R14), R6;CBZW	R6, b5;MOVW	R1, 140(RSP);MOVW	R8, 136(RSP);Bcj;ADD	$4, R12, R6;SUB	$8, R8, R11;Ao;MOVD	R6, 440(RSP);Ca;MOVD	R11, 408(RSP);SUB	$8, R8, R2;MOVW	R2, 304(RSP);Bu;No;Is;b2:;MOVW	208(RSP), R16;ADD	$8, R16, R16;AjB;MOVW	304(RSP), R2;AiD;Anx;Vx;Mu;MOVD	408(RSP), R11;At0;Iv;Bdf;AdK;Ams;Aso;Nj;Ey;Bc;b3:;MOVW	R15, 180(RSP);MOVW	R0, 208(RSP);Ce;TBZ	$63, R5, b4;Bc4;Ae;Bd;Al;Aj;Ak;AjB;MOVW	304(RSP), R2;Bc;ArT;AiD;MOVD	408(RSP), R11;Fn;MOVW	208(RSP), R0;b4:;AdV;Aw5;Ao;Aic;MOVD	R6, (R4)(R11);Fx;Fc;Ae;Af;An;Nz;Aa;Ay;MOVW	180(RSP), R4;Ahd;MOVD	448(RSP), R5;Kx;Fh;Alq;BHI	b2;Anx;Vx;Mu;At0;Iv;Bdf;Ey;AdK;Ds;Nj;b5:;MOVW	ZR, (R4)(R14);MOVW	R8, 64(R3);ADD	$4, R12, R6;Ao;Be0;CBZW	R1, b6;BkY;AgB;Ce;Jk;AzR;Abo;AeS;Hv;Kg;Hl;Qf;Ae8;MOVD	R6, 448(RSP);Bz;Ae;Bw;Aa;Cr;Db;Ds;Amk;Nj;Vx;Mu;At0;Iv;b6:;ADD	$12, R12, R8;Ax;MOVW	ZR, (R4)(R8);MOVD	ZR, (R4)(R6);b7:;BbM;Vk;Ad7;MVN	R11, R12;ADD	R8, R12, R8;AzW;AxJ;CBZW	R8, b8;MOVD	R4, 504(RSP);Ast;BbJ;Om;MOVW	308(RSP), R5;ADD	R5, R4, R1;ADD	$24, R1, R2;Ae;AdL;Af;An;Bp;Hq;Bc;MOVD	504(RSP), R4;Af7;BbM;Nj;Vx;Mu;Ad7;Iv;b8:;Vk;Ty;Bh9;Rn;SUB	$1, R8, R14;b9:;CMPW	R11, R14;Ae0;Ae;Ag;Qw;AmT;Tu;AgP;AnC;AdJ;ArQ;ArP;Ab2;MOVD	R11, R15;Ab1;Dk;Qb;Qu;Ig;ba:;Vk;AkZ;Ae;Ag;Qw;AgP;Ab1;Ab2;If;bb:;Av;Ad;Ac;bc:;Ab;bd:;ADD	$16, R14, R14;be:;MOVW	R14, 108(RSP);Ce;TBZ	$63, R5, bf;MOVD	R4, 496(RSP);Bih;MOVW	R24, 176(RSP);Ae;Bd;Al;Aj;Ak;AgO;ArS;Bc;MOVD	496(RSP), R4;Amk;Nj;Auc;AnI;Mu;BbK;BbH;Aod;AtN;BbF;BbE;AjK;ArM;ArL;Amj;Ami;Amh;Bgi;Aml;AiC;Fn;Nu;bf:;Aot;MOVW	R24, 176(RSP);CMPW	R24, R8;BEQ	bh;MOVW	(R4)(R25), R8;CMPW	$63, R8;BHI	bu;SUB	$4, R14, R26;Fe;SUB	$8, R14, R0;Qc;SUB	$12, R14, R2;Cd;MOVWU	R14, R7;MOVW	(R4)(R30), R17;ADD	R17, R9, R10;MOVWU	R10, R9;MOVD	(R4)(R9), R9;ADD	$8, R10, R16;Da;ADD	$16, R10, R10;Az;Ato;MOVW	R26, 164(RSP);BeR;MOVW	R0, 160(RSP);Agx;MOVW	R2, 156(RSP);AqL;MOVB	R7, 71(RSP);MOVD	R9, (R4)(R19);MOVD	(R4)(R16), R9;MOVD	R9, (R4)(R20);MOVD	(R4)(R10), R9;MOVD	R9, (R4)(R21);MOVD	424(RSP), R9;Be4;Rz;BHI	bg;AkP;ADD	$1, R8, R16;BdZ;MOVW	(R4)(R15), R4;Ce;Jk;LDP	40(R3), (R5, R15);CMPW	R16, R10;BjZ;Alh;AlO;Azu;CMP	R15, R4;BHS	c1;Hv;AzE;MOVD	Ty5(SB), R15;CMP	R15, R4;BNE	c0;MOVW	R8, 204(RSP);MOVD	(R5), R4;LSL	$3, R8, R6;ADD	R6<<1, R6, R2;Ae;AbY;Bdh;Ga;Bc;Br;By;MOVD	424(RSP), R6;MOVW	204(RSP), R7;Gl;MOVD	472(RSP), R7;AdW;AgO;ArM;ArL;Amj;Ami;Amh;MOVD	R7, R25;AiC;MOVD	R0, R17;bg:;MOVW	R17, (R4)(R30);AkA;MOVW	R6, (R4)(R25);LSL	$3, R8, R6;ADD	R6<<1, R6, R6;ADD	R17, R6, R6;MOVD	(R4)(R21), R7;ADD	$16, R6, R8;Ax;MOVD	R7, (R4)(R8);MOVD	(R4)(R20), R7;Aw1;Ax;MOVD	R7, (R4)(R8);MOVD	(R4)(R19), R7;Ao;MOVD	R7, (R4)(R6);MOVW	(R4)(R30), R6;MOVW	(R4)(R25), R7;LSL	$3, R7, R7;ADD	R7<<1, R7, R7;Ox;MOVW	R6, 200(RSP);SUB	$20, R6, R2;SUB	$12, R6, R6;Ao;AdV;MOVW	R6, (R4)(R22);Ot;Aic;MOVD	R6, (R4)(R23);Fx;Fc;Ae;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn329(SB);MOVBU	71(RSP), R3;Aa;Cr;Db;MOVW	200(RSP), R6;SUB	$24, R6, R6;AgO;AnI;Mu;BbK;BbH;Aod;AtN;BbF;BbE;ArM;ArL;Amj;Ami;Amh;Bgi;Aml;AiC;AmK;Vr;Bgc;MOVD	R3, R26;MOVW	164(RSP), R0;Bc;Amk;Ac4;bh:;MOVW	(R4)(R30), R8;MOVBU	(R4)(R11), R26;MOVW	(R4)(R12), R0;MOVW	(R4)(R15), R2;MOVW	(R4)(R16), R7;Ape;bi:;MOVWU	R8, R17;MOVW	R7, (R4)(R17);Ayd;ADD	$16, R8, R7;Aw;Be2;ADD	$1, R17, R17;MOVW	R17, (R4)(R7);JMP	bt;bj:;TBZ	$31, R13, bk;TBZ	$0, R2, bq;Abz;bk:;ADD	$4, R8, R7;Aw;ADD	$8, R8, R17;Ef;MOVW	(R4)(R17), R10;AvZ;ADD	$12, R8, R23;Fk;MOVW	(R4)(R23), R22;MOVW	(R4)(R7), R21;Ay0;BHS	bn;Bie;AuV;MOVD	R7, 336(RSP);MOVD	R17, 328(RSP);MOVD	R23, 320(RSP);MOVW	R26, 192(RSP);MOVW	R0, 196(RSP);AkQ;Ay0;CSINC	HI, R22, R10, R10;AyW;Aib;CSEL	HI, R10, R22, R10;MOVW	R10, 240(RSP);LSL	$3, R10, R1;CBNZW	R21, bl;Ai5;MOVW	(R4)(R21), R4;Ce;Jk;LDP	40(R3), (R5, R21);CMP	R21, R4;BHS	bz;Hv;AzE;MOVD	Ty0(SB), R21;CMP	R21, R4;BNE	by;MOVD	(R5), R2;Ae;Bdh;Bw;Ba;Cn;Cy;Aby;bl:;Bd1;MOVW	(R4)(R22), R4;Ce;Jk;Bku;CMP	R22, R4;BHS	bx;Hv;AzE;MOVD	Ty5(SB), R22;CMP	R22, R4;BNE	bw;MOVD	(R5), R4;Ae;MOVD	R1, R2;Bdh;AdF;Ga;Bc;Br;By;Cq;Bv;Cc;bm:;MOVD	320(RSP), R6;MOVW	240(RSP), R7;Nt;MOVD	328(RSP), R6;MOVW	(R3)(R6), R10;AvZ;Tl;MOVD	336(RSP), R7;Ajz;AnI;BbK;BbH;Aod;AtN;BbF;BbE;Bdt;ArM;ArL;Bgi;Aml;MOVW	192(RSP), R26;AiC;MOVD	R0, R21;Eb;MOVW	196(RSP), R0;Amk;Ey;Bc;bn:;MOVW	R1, (R4)(R17);MOVW	R21, (R4)(R7);ADD	R10<<3, R21, R7;ADD	$4, R7, R10;Az;MOVW	R0, (R4)(R10);Aw;BhE;TBZ	$0, R2, bp;AgO;Mu;Amj;Ami;Amh;bo:;UBFX	$3, R2, $1, R7;Qj;bp:;Akj;MOVW	(R4)(R7), R10;Nx;MOVW	R10, (R4)(R7);AgO;Mu;Amj;Ami;Amh;bq:;ADD	$44, R2, R17;Ef;Bk2;UBFX	$2, R17, $1, R7;br:;CBZW	R7, bs;Nu;ArS;Nj;AjK;Ks;bs:;ADD	$16, R8, R7;Aw;Be2;ADD	$1, R17, R17;MOVW	R17, (R4)(R7);TBZ	$0, R26, bt;Nu;ArS;Nj;AjK;Ks;bt:;ADD	$20, R8, R7;Aw;Baf;Nu;ArS;Nj;AjK;bu:;Ben;CMPW	R24, R8;BHI	bd;bv:;Ad8;ADD	$1, R8, R11;MOVD	R25, R6;Mp;MOVD	R2, R13;BgS;Hi;bw:;Bf;AbZ;Ad;Ac;bx:;AdG;Ab;by:;Bf;AdF;Ad;Ac;bz:;Aan;Ab;c0:;Bf;AiN;Ad;Ac;c1:;Ab;c2:;Bf;Bd;Ad;Ac;c3:;AdD;Ab;c4:;Bf;Bd;Ad;Ac;c5:;AdD;Ab;c6:;Bf;Bd;Ad;Ac;c7:;AdG;Ab;c8:;Bf;Bd;Ad;Ac;c9:;Ab;ca:;ADD	$8, R0, R0;cb:;Ce;TBZ	$63, R5, cc;MOVW	R6, 252(RSP);MOVW	R0, 276(RSP);Ae;Bd;Al;Aj;Ak;BfK;MOVW	84(RSP), R2;Bc;ArT;MOVW	252(RSP), R6;Fn;MOVW	276(RSP), R0;cc:;MOVWU	R0, R7;Aat;TBNZ	$0, R7, cd;Aw;AdW;Hp;Bia;cd:;Co;CBNZW	R6, ca;Bgx;Yf;Ps;MOVD	R1, R9;MOVD	R2, R10;Ar;AtJ;ce:;UBFX	$1, R9, $31, R7;CBZW	R7, ci;Avm;MOVD	R4, 488(RSP);Bhb;MOVW	R2, 268(RSP);MOVW	R1, 272(RSP);ADD	R9<<3, R10, R11;SUB	$8, R11, R11;AdC;Kt;cf:;SUB	$8, R11, R11;AwR;cg:;Ce;TBZ	$63, R5, ch;MOVW	R7, 248(RSP);AnW;Bhh;Ae;Bd;Al;Aj;Ak;MOVW	272(RSP), R1;MOVW	268(RSP), R2;Bc;MOVD	488(RSP), R4;Yf;MOVW	248(RSP), R7;Ps;AgW;MOVW	76(RSP), R10;AnM;MOVW	100(RSP), R12;Fn;Bgx;ch:;Bix;MOVD	(R4)(R13), R14;MOVWU	R10, R15;MOVD	(R4)(R15), R16;MOVD	R14, (R4)(R15);MOVD	R16, (R4)(R13);Jd;CBNZW	R7, cf;MOVD	R12, R10;ci:;BbZ;Te;AdB;Bl;Jx;My;cj:;Bf;Bd;Ad;Ac;ck:;Ab;cl:;Jl;AdE;Ad;Ac;cm:;MOVD	R20, R0;AdE;Ab;cn:;Jl;Pp;Ad;Ac;co:;Asc;Ab;cp:;Jl;Pp;Ad;Ac;cq:;Asc;Ab;cr:;Jl;Pp;Ad;Ac;cs:;AdD;Ab;Fa

TEXT ·Fn337(SB), $304-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AaB;Akt;Tr;Yl;On;CMPW	R9, R1;Ue;ADD	$144, R1, R10;Az;MOVHU	(R5)(R10), R11;CBZW	R11, a2;Bh3;Aj9;BdD;An8;BbY;MOVW	R11, 68(RSP);ADD	$4, R2, R12;Bhq;ADD	$4, R2, R13;Cb;MOVW	(R5)(R13), R13;AuS;ADD	$11, R2, R14;Cv;AlH;ADD	$10, R2, R15;Cw;Bap;SUB	$8, R6, R16;ADD	$40, R13, R17;ADD	$4, R13, R19;ADD	$16, R13, R20;ADD	$36, R13, R21;ADD	$44, R13, R22;SUB	$16, R6, R23;SUB	$24, R6, R24;SUB	$16, R6, R25;SUB	$24, R6, R26;ADD	$45, R13, R30;ADD	$32, R13, R3;ADD	$4, R9, R7;ADD	$152, R9, R8;MOVW	R14, 92(RSP);MOVW	R15, 88(RSP);ADD	$20, R1, R14;Da;MOVD	R16, 264(RSP);UBFX	$8, R13, $8, R2;MOVW	R2, 124(RSP);Ef;MOVD	R17, 256(RSP);Cg;MOVD	R19, 248(RSP);Dy;MOVD	R20, 240(RSP);Dp;MOVD	R21, 232(RSP);UBFX	$3, R13, $1, R21;MOVW	R21, 108(RSP);Dt;MOVD	R22, 224(RSP);Fk;MOVD	R23, 216(RSP);MOVWU	R12, R23;MOVD	R23, 208(RSP);Fq;MOVD	R24, 200(RSP);Ho;MOVD	R25, 192(RSP);Fe;MOVD	R26, 184(RSP);Jb;MOVD	R30, 176(RSP);Bs;BcS;MOVWU	R9, R26;MOVD	R26, 160(RSP);Aw;MOVD	R7, 152(RSP);Ax;MOVD	R8, 144(RSP);Ip;a1:;Px;Bb;Bt;a2:;CBZW	R9, a3;ADD	$148, R9, R3;Bs;Aji;Ko;Avb;a3:;ADD	$1, R11, R3;MOVH	R3, (R5)(R10);ADD	$160, R9, R3;Bs;ADD	$156, R9, R7;Aw;ADD	R11<<4, R1, R9;AwU;Az;MOVD	(R5)(R10), R10;ADD	$24, R9, R11;Ca;ADD	$16, R9, R9;Be;Ow;Cd;Ky;Tj;MOVD	R10, (R5)(R11);AfP;MOVD	R8, (R5)(R9);MOVW	(R5)(R2), R8;CBZW	R8, aa;TBNZ	$0, R8, a4;AvA;Aau;Nx;Bha;MOVBU	(R5)(R2), R8;a4:;TBZ	$0, R8, a5;UBFX	$1, R8, $1, R2;Fd;Ig;a5:;AgD;ADD	$36, R2, R8;Ax;Ya;CBNZW	R8, a6;Ha;If;a6:;ADD	$56, R2, R9;Be;Aaw;a7:;AwM;Az;Am2;ADD	$40, R2, R11;Ca;Bk4;AND	$1, R10, R10;Ao4;MOVD	$65534, R10;Afp;Afs;Ao4;AkZ;Ab6;Fd;Ig;a8:;ADD	$60, R2, R2;Cd;AgD;MOVD	R2, R8;Ab6;a9:;ADD	R7, R2, R7;Axw;aa:;ADD	$156, R1, R2;Cd;MOVW	(R5)(R2), R8;Lt;BLS	ab;MOVW	R7, (R5)(R2);ab:;Awo;Bj;MOVW	(R5)(R1), R2;CMPW	R2, R3;BLE	a1;MOVW	R3, (R5)(R1);Qg;ac:;ADD	$16, R14, R14;MOVD	200(RSP), R24;MOVD	192(RSP), R25;ad:;MOVW	R11, 112(RSP);AuT;Au;Bjz;Bdd;Av;Al;Aj;Ak;Ag;Yk;Adi;Aiz;AaI;Aih;Ba8;Rl;Adw;BfL;Op;AnO;AnK;AgU;MOVD	264(RSP), R16;MOVD	256(RSP), R17;MOVD	248(RSP), R19;MOVD	240(RSP), R20;Ajr;MOVD	224(RSP), R22;Al7;MOVD	160(RSP), R26;MOVD	176(RSP), R30;Cs;Aa;ae:;MOVWU	R14, R25;MOVD	R25, 136(RSP);MOVD	(R5)(R25), R24;MOVD	R24, (R5)(R16);CMPW	R24, R13;AeM;CBZW	R24, bu;CBZW	R13, bu;TBNZ	$0, R24, af;ADD	$40, R24, R12;Bk;Aca;Kc;af:;UBFX	$8, R24, $8, R12;ag:;TBNZ	$0, R13, ah;MOVHU	(R5)(R17), R25;MOVD	R25, R2;Ba3;ah:;BeB;MOVHU	R2, R2;Alm;Wb;Yk;Op;Ks;ai:;TBNZ	$0, R24, aj;ADD	$45, R24, R12;Bk;Bao;TBNZ	$1, R12, ak;ADD	$32, R24, R12;Bk;Ti;CBZW	R12, ao;My;aj:;TBZ	$5, R24, aq;ak:;TBNZ	$0, R13, am;MOVBU	(R5)(R30), R12;TBZ	$1, R12, al;Yk;Op;Qj;al:;MOVW	(R5)(R3), R12;Ayl;Yk;Op;Qj;am:;TBNZ	$5, R13, ap;an:;TBNZ	$0, R24, aq;ao:;ADD	$4, R24, R12;Bk;Ti;Sc;ap:;Yk;Op;Qj;aq:;UBFX	$48, R24, $8, R12;ar:;TBZ	$0, R13, as;Aal;Js;as:;MOVW	(R5)(R19), R2;AiP;Yi;at:;Ac0;BEQ	au;Yk;Op;AgU;Ks;au:;TBNZ	$0, R24, av;Awm;Bk;Ti;Le;av:;LSR	$56, R24, R12;aw:;TBZ	$0, R13, ax;MOVW	92(RSP), R15;Ii;ax:;MOVW	(R5)(R20), R15;ay:;Ac0;BEQ	az;Yk;Op;AgU;Ks;az:;TBZ	$0, R24, b0;Ra;Ml;b0:;ADD	$36, R24, R12;Bk;Ti;b1:;TBZ	$0, R13, b2;No;Is;b2:;MOVD	232(RSP), R15;MOVW	(R5)(R15), R25;MOVD	R25, R15;Ba3;b3:;Ac0;BEQ	b4;Yk;Op;AgU;Ks;b4:;TBNZ	$0, R24, b5;AwN;Bk;Aca;BlL;Oc;b5:;UBFX	$3, R24, $1, R12;b6:;TBZ	$0, R13, b7;MOVD	R21, R15;Lw;b7:;MOVHU	(R5)(R22), R15;UBFX	$2, R15, $1, R15;MOVD	R15, R21;MOVW	108(RSP), R15;b8:;CMPW	R12, R21;BEQ	b9;Yk;Op;AgU;Ajr;Ks;b9:;Pj;MOVD	R24, (R5)(R12);MOVD	(R5)(R23), R21;MOVD	200(RSP), R23;MOVD	R21, (R5)(R23);MOVD	192(RSP), R21;MOVW	(R5)(R21), R21;CBNZW	R21, ba;AqU;Sd;ba:;TBZ	$0, R21, bb;AqU;Sd;bb:;ADD	$44, R21, R23;Fk;BkH;TBNZ	$6, R23, bc;AqU;Sd;bc:;ADD	$36, R21, R23;Fk;MOVW	(R5)(R23), R23;CBZW	R23, bd;AqU;Sd;bd:;ADD	$48, R21, R21;be:;MOVD	184(RSP), R23;MOVW	(R5)(R23), R23;CBNZW	R23, bf;BaE;Na;bf:;TBZ	$0, R23, bg;BaE;Na;bg:;ADD	$44, R23, R12;Bk;Bao;TBNZ	$6, R12, bh;BaE;Na;bh:;ADD	$36, R23, R12;Bk;Ti;CBZW	R12, bi;MOVD	$22107124, R12;Kf;bi:;ADD	$48, R23, R12;bj:;MOVD	R12, R23;bk:;MOVD	R24, 128(RSP);ADD	$24, R21, R12;Bk;ADD	$24, R23, R15;Cw;Bfb;Ti;CMPW	$25, R15;BHS	bl;Ac0;BNE	bm;Abz;bl:;Ac0;BEQ	bn;bm:;Ra;JMP	bp;bn:;MOVWU	R21, R12;MOVWU	R23, R21;Ti;MOVW	(R5)(R21), R23;MOVD	R12, R21;bo:;Au;Bb;AdF;BcL;MOVD	R15, R3;Af;An;Bp;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn408(SB);Em;Dr;Jv;Nf;Ez;Aft;Bf;Ag;Yi;Adi;Ba8;Rl;Adw;BfL;AnO;AnK;MOVD	264(RSP), R16;MOVD	256(RSP), R17;MOVD	248(RSP), R19;MOVD	240(RSP), R20;MOVD	224(RSP), R22;MOVD	128(RSP), R24;Ba3;MOVD	160(RSP), R26;MOVD	176(RSP), R30;En;AdJ;AaI;Aih;bp:;CBNZW	R12, bq;Yk;Op;AgU;Ajr;Al7;Ks;bq:;Yk;Op;AgU;br:;SUB	$4, R14, R23;Fk;MOVW	(R5)(R23), R21;CMPW	R9, R21;BEQ	bw;MOVWU	R21, R24;MOVHU	(R5)(R24), R24;MOVHU	(R5)(R26), R25;Afq;BEQ	bs;Ajr;Al7;Ks;bs:;ADD	$4, R21, R24;Fq;MOVW	(R5)(R24), R24;MOVW	(R5)(R7), R25;Afq;AeN;Ajr;Al7;Ks;bt:;ADD	$152, R21, R21;Dp;MOVW	(R5)(R21), R21;MOVW	(R5)(R8), R24;CMPW	R21, R24;BEQ	bv;Ajr;Al7;bu:;Aes;CBNZW	R11, ac;MOVW	68(RSP), R2;CMPW	$8, R2;Ue;Li;BcB;Aq;Ew;bv:;ADD	$144, R9, R7;Aw;MOVHU	(R5)(R7), R8;CBZW	R8, c7;MOVD	R23, 280(RSP);MOVD	R7, 272(RSP);SUB	$32, R6, R8;SUB	$40, R6, R10;ADD	$16, R9, R11;Ax;BdC;Az;Amo;SUB	$40, R6, R2;AuV;Iz;JMP	cd;bw:;TBZ	$0, R13, bx;Iz;AbA;bx:;ADD	$36, R13, R3;Bs;Ky;CBNZW	R3, by;Iz;AbA;by:;ADD	$60, R13, R3;Bs;Ky;bz:;TBZ	$0, R24, c0;Rc;AbB;c0:;ADD	$36, R24, R7;Aw;Tj;CBNZW	R7, c1;Rc;AbB;c1:;ADD	$60, R24, R7;Aw;Tj;c2:;CMPW	R3, R7;BGE	a1;TBNZ	$0, R13, c3;MOVWU	R13, R3;Aji;Ko;Avb;MOVD	280(RSP), R3;MOVW	(R5)(R3), R9;c3:;Bil;MOVD	(R5)(R25), R3;MOVW	76(RSP), R2;Ot;MOVD	R3, (R5)(R6);Dz;Bh;Bip;Af;An;Nz;Bc;Br;AtT;As;Kl;ADD	$160, R6, R6;Ao;MOVD	168(R3), R7;AlQ;Ba4;MOVD	R5, (R4)(R8);AdV;TBZ	$0, R5, c4;Bu;JMP	c6;c4:;ADD	$36, R5, R0;Qc;BeR;CBNZW	R0, c5;Bu;JMP	c6;c5:;ADD	$60, R5, R0;Qc;BeR;c6:;Ag;Awo;Bj;ADD	R6, R0, R2;Yj;Ae;AaI;Po;Qg;c7:;ADD	$160, R9, R2;Cd;AgD;CBZW	R13, cb;TBZ	$0, R13, c8;Iz;JMP	ca;c8:;ADD	$36, R13, R3;Bs;Ky;CBNZW	R3, c9;Iz;JMP	ca;c9:;ADD	$60, R13, R3;Bs;Ky;ca:;ADD	R2, R3, R2;cb:;Awo;Bj;MOVW	(R5)(R1), R3;CMPW	R3, R2;BLE	a1;MOVW	R2, (R5)(R1);Qg;cc:;MOVW	64(RSP), R12;ADD	$16, R12, R11;Ag;Tl;AaI;ArD;Rl;ArA;AnO;MOVD	280(RSP), R23;Gk;Eb;Ve;Adv;cd:;MOVW	R3, 100(RSP);MOVW	R11, 64(RSP);Au;TBZ	$63, R4, ce;Bdd;Av;Al;Aj;Ak;Tl;Aiz;Adv;ArA;MOVW	64(RSP), R11;MOVD	280(RSP), R23;Cs;Aa;ce:;MOVW	(R5)(R23), R1;ADD	$8, R11, R6;Ao;MOVD	(R5)(R6), R6;MOVD	R6, (R5)(R8);MOVWU	R11, R6;MOVD	(R5)(R6), R6;MOVD	R6, (R5)(R10);Au;Bb;Bg;Af;An;Bp;Ax6;Aa;Cr;Ajq;Ov;Ame;MOVHU	(R4)(R6), R7;Ne;Um;BHI	cc;Ag;AaI;Rl;AnO;Eb;Ve;JMP	c7

TEXT ·Fn343(SB), $176-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aek;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;ADD	$12, R3, R6;Ao;AmE;ADD	$16, R3, R7;Aw;Bdv;Vn;AaT;ADD	$20, R3, R3;Bs;Ab0;MOVW	(R5)(R3), R10;MOVW	(R5)(R6), R11;AhM;BHS	a3;AkP;AhM;BjZ;Alh;AfM;CSEL	HI, R8, R9, R8;Vu;LSL	$3, R8, R9;CBNZW	R11, a1;MOVD	·_consts+48(SB), R10;Ajh;Au;Bb;Uq;Lq;AeS;Ea;Cx;Vf;Ek;Ae8;Bz;Io;Bw;Ba;Cn;Cy;Ew;a1:;MOVD	·_consts+56(SB), R10;Ajh;Au;Bb;Uq;Lq;BHS	ba;Ea;Cx;AdN;Ek;Wi;Ai;Ta;Ab6;Ah;Bc;Br;By;Cq;Bv;Cc;a2:;Lh;Me;Nt;Ade;Vj;AaT;Ag;Aq;Lz;Eq;Xn;Aa;Pf;a3:;Avi;MOVW	R11, (R5)(R6);Biu;BdG;MOVD	(R5)(R9), R10;ADD	R8<<3, R11, R8;Ax;MOVD	R10, (R5)(R8);Vn;ADD	$1, R8, R10;MOVW	(R5)(R3), R11;MOVW	(R5)(R6), R1;Afp;BHS	a6;Acy;Afp;Bj1;Alh;AlO;Azu;Bii;LSL	$3, R8, R10;Aya;BdV;AgC;Au;Bb;Afx;Afh;BHS	b8;Ea;Cx;Fr;Lb;AcP;Bz;Qv;Bw;Ba;Cn;Cy;Fl;a4:;BkU;AgC;Au;Bb;Afx;Afh;AeR;Ea;Cx;AdN;Ek;Ui;Ai;Qw;Ah;Bc;Br;By;Cq;Bv;Cc;a5:;Lh;MOVW	72(RSP), R7;Nt;Ade;Vj;ADD	$1, R8, R10;Aq;Lz;Aac;Eq;Bi;Aa;Pf;a6:;MOVW	R10, (R5)(R7);Bg5;Avv;MOVD	(R5)(R10), R11;ADD	R8<<3, R1, R8;Ax;MOVD	R11, (R5)(R8);Vn;CBZW	R8, a7;MOVD	R10, 112(RSP);Ig;a7:;Bb;Bu;Dg;Bt;a8:;Ix;a9:;Yn;TBZ	$63, R1, aa;Amz;MOVW	R8, 68(RSP);Al;Aj;Ak;Pf;Nc;Lz;Ade;MOVW	68(RSP), R8;Aac;AlT;Bi;Aa;aa:;Akq;MOVW	R4, (R5)(R7);MOVW	(R5)(R6), R11;ADD	R4<<3, R11, R4;Bm;MOVD	(R5)(R4), R4;SUB	$2, R8, R8;An6;MOVD	R4, (R5)(R10);ADD	R8<<3, R11, R11;Ca;MOVD	(R5)(R11), R11;MOVD	R11, (R5)(R9);TBNZ	$0, R11, ab;ADD	$40, R11, R12;Bk;Aca;Eo;ab:;BlO;ac:;TBNZ	$0, R4, ad;ADD	$40, R4, R13;Cb;Bk5;BeB;Aln;Wc;Ke;ad:;UBFX	$8, R4, $8, R13;BeB;Aln;BLO	au;ae:;TBNZ	$0, R11, af;ADD	$40, R11, R12;Bk;Aca;AhK;BLO	at;ADD	$36, R11, R12;Bk;Ti;Kc;af:;BlO;AhK;BLO	at;Ra;ag:;TBZ	$0, R4, ah;Ll;Ir;ah:;ADD	$36, R4, R4;Bm;AdY;CMPW	R4, R12;BLO	au;ai:;TBNZ	$0, R11, as;ADD	$36, R11, R11;Ca;Be5;CMPW	R11, R4;BLO	at;CBZW	R11, as;LSL	$3, R11, R4;SUB	$8, R4, R4;My;aj:;SUB	$8, R4, R4;MOVD	R8, R11;ak:;AuN;MOVW	R4, 80(RSP);Fu;Bjx;Bc9;Al;Aj;Ak;Pf;Auq;AlY;Lz;Ade;Aac;AlT;Rm;Bi;Aa;al:;MOVW	(R5)(R10), R8;ADD	$36, R8, R12;Bk;Ti;SUB	R12<<3, R8, R8;ADD	R8, R4, R8;Ax;Bfg;ADD	$36, R12, R13;Cb;MOVW	(R5)(R13), R13;SUB	R13<<3, R12, R12;ADD	R12, R4, R12;Bk;MOVW	(R5)(R7), R13;Aos;MOVW	(R5)(R3), R15;AfP;Bdz;Aq6;MOVW	(R5)(R6), R16;Abu;BHS	ao;MOVD	R12, 96(RSP);Axf;Abu;Bj3;CMPW	$8, R13;BaR;BjS;MOVW	R13, 92(RSP);LSL	$3, R13, R2;CBNZW	R16, am;MOVD	·_consts+48(SB), R15;MOVW	(R5)(R15), R5;BiR;MOVD	R15, 168(R0);LDP	40(R0), (R15, R16);CMP	R16, R5;BHS	b4;ADD	R5<<4, R15, R5;Es;Fr;Lc;Mw;Ai;Bl;Ah;Ba;Cn;Cy;Fb;am:;BdZ;MOVW	(R5)(R15), R5;BiR;MOVD	R15, 168(R0);LDP	40(R0), (R15, R17);CMP	R17, R5;AcL;ADD	R5<<4, R15, R5;Es;Xu;Lc;Abm;Ai;Aam;Ah;Bc;Br;By;Cq;Bv;Cc;an:;Lh;Mf;Nt;Ade;MOVW	(R3)(R7), R13;Aos;Lz;AlS;Aac;AlT;Rm;MOVD	96(RSP), R12;Eq;BbT;Av;At;Pf;Auq;ao:;MOVW	R14, (R5)(R7);MOVW	R16, (R5)(R6);BjN;Cb;MOVD	R12, (R5)(R13);MOVW	(R5)(R7), R12;Av1;MOVW	(R5)(R3), R14;MOVW	(R5)(R6), R15;Ap8;Abb;Axe;Ap8;CSINC	HI, R14, R12, R12;CMPW	$8, R12;Aia;CSEL	HI, R12, R13, R12;MOVW	R12, 88(RSP);LSL	$3, R12, R2;CBNZW	R15, ap;MOVD	·_consts+48(SB), R14;Bfa;SUB	$1, R1, R14;MOVD	R14, 168(R0);LDP	40(R0), (R14, R15);CMP	R15, R5;AeQ;ADD	R5<<4, R14, R5;Es;Fr;Lc;Zf;Ai;Bl;Ah;Ba;Cn;Cy;Hs;ap:;MOVD	·_consts+56(SB), R14;Bfa;SUB	$1, R1, R14;MOVD	R14, 168(R0);LDP	40(R0), (R14, R16);CMP	R16, R5;AeP;ADD	R5<<4, R14, R5;Es;Xu;Lc;Wh;Ai;AiN;Ah;Bc;Br;By;Cq;Bv;Cc;aq:;Lh;Aeg;Nt;Ade;MOVW	(R3)(R7), R12;Av1;Lz;AlS;Aac;AlT;Rm;Eq;MOVD	R0, R15;Av;At;Pf;Auq;ar:;MOVW	R13, (R5)(R7);MOVW	R15, (R5)(R6);ADD	R12<<3, R15, R12;Bk;AsE;SUB	$1, R11, R8;CBNZW	R8, aj;Vn;as:;AkZ;Le;at:;Ci;Mz;au:;Zy;av:;MOVW	ZR, (R5)(R7);Aga;At;Dg;Bt;aw:;Ix;If;ax:;Ee;Ad;Ac;ay:;Ams;Ab;az:;Ee;Ad;Ac;b0:;Ab;b1:;Ee;Ad;Ac;b2:;AdD;Ab;b3:;Ee;Ad;Ac;b4:;Ams;Ab;b5:;Bf;Bd;Ad;Ac;b6:;Ab;b7:;Bf;Ad;Ac;b8:;Ab;b9:;Bf;Bd;Ad;Ac;ba:;Ab;bb:;Bf;Bd;Ad;Ac;bc:;Ab;Fa

TEXT ·Fn344(SB), $384-24
Dl;Dj;Dm;Dw;Ep;Tv;Db;Aev;Bd;Al;Aj;Ak;Ag;Aq;Bg;Dk;Fn;Aa;a0:;Ic;AjO;Bja;Vt;AmX;Ajl;Ce;Cu;AzI;ApL;BHS	c6;Lp;Es;Xs;Hw;BNE	c5;Bh6;Bid;Bz;MOVD	$320, R1;Bw;Ba;Cn;Aoc;Acv;Nq;ADD	$12, R4, R6;Ao;Aq5;ADD	$4, R4, R7;Aw;Aas;ADD	$20, R4, R8;Ax;MOVD	(R3)(R8), R8;ADD	$8, R4, R9;Be;BeQ;ADD	$28, R4, R4;Bm;MOVD	(R3)(R4), R4;ADD	$32, R0, R10;Az;ADD	$28, R0, R11;Ca;ADD	$20, R0, R12;Bk;ADD	$16, R0, R13;Cb;ADD	$8, R0, R14;Cv;ADD	$4, R0, R15;Cw;MOVWU	R0, R16;MOVD	168(R2), R17;MOVD	R4, (R3)(R10);MOVW	R9, (R3)(R11);MOVD	R8, (R3)(R12);MOVW	R7, (R3)(R13);MOVD	R6, (R3)(R14);MOVW	R5, (R3)(R15);Gj;MOVW	R4, (R3)(R16);Ia;MOVD	$8, R6;Ew;a1:;MOVD	R1, R17;a2:;MOVW	R6, 212(RSP);AnV;SUB	$1, R17, R1;TBZ	$63, R1, a3;MOVD	R3, 360(RSP);MOVW	R5, 168(RSP);At;Al;Aj;Ak;Ba;MOVD	360(RSP), R3;Gj;MOVW	168(RSP), R5;Aug;Bi;Aed;a3:;LSL	$3, R5, R7;ADD	R7<<2, R7, R7;Aw6;SUB	$40, R7, R8;Ax;Acc;AvA;Atg;TBNZ	$0, R10, a4;ADD	$45, R10, R11;Ca;Sg;ADD	$8, R10, R12;Bk;AwA;Cb;ADD	$5, R8, R8;Ax;Ww;ADD	$20, R10, R14;Cv;ADD	$16, R10, R15;Cw;MOVD	(R3)(R12), R12;Am8;MOVD	(R3)(R14), R14;Atb;TSTW	$1, R11;CSET	EQ, R11;Fl;a4:;ADD	$4, R8, R16;Da;MOVBU	(R3)(R16), R16;ADD	$5, R8, R17;Ef;MOVBU	(R3)(R17), R17;ADD	$7, R8, R19;Cg;MOVBU	(R3)(R19), R15;ADD	$6, R8, R19;Cg;MOVBU	(R3)(R19), R13;AND	$15, R17, R19;MOVD	R17, R8;ORR	R16<<32, R19, R12;UBFIZ	$32, R15, $32, R14;Us;a5:;SUB	$36, R7, R16;Da;MOVW	(R3)(R16), R16;ADD	R15, R13, R17;TBNZ	$0, R10, a6;ADD	$28, R10, R8;Ax;Acc;If;a6:;UBFX	$4, R8, $4, R8;a7:;ADD	R17, R8, R10;Ce;Ap5;BLS	a8;Pd;Md;Vy;Uo;a8:;SUB	$8, R7, R19;Cg;SUB	$12, R7, R20;Dy;SUB	$16, R7, R21;Dp;SUB	$20, R7, R22;Dt;SUB	$32, R7, R23;Fk;SUB	$24, R7, R7;Aw;Aas;MOVD	(R3)(R19), R19;MOVW	(R3)(R20), R20;MOVW	(R3)(R21), R21;MOVW	(R3)(R22), R22;MOVD	(R3)(R23), R23;Ob;Za;CMPW	R16, R20;Za;Ap5;Za;Pd;Md;Vy;Uo;a9:;MOVW	R22, 108(RSP);LSR	$32, R12, R10;LSR	$32, R19, R24;MOVD	R24, 352(RSP);CMPW	R7, R13;Yy;CMPW	R16, R13;BHI	ae;CMPW	R17, R16;BLO	aa;CSET	EQ, R25;Ob;CSET	EQ, R30;TSTW	R30, R25;AeI;aa:;SUB	R12>>32, R24, R15;SUB	R13, R20, R25;SUB	R12, R19, R30;CMPW	R24, R15;CSEL	LS, R15, ZR, R15;CMPW	R19, R12;CSEL	LO, R24, R15, R15;CMPW	R17, R7;BLO	ab;Hm;Tf;Eo;ab:;ADD	R14, R12, R26;SUB	R22, R26, R24;SUB	R7, R17, R17;CMPW	$0, R14;CSEL	EQ, R10, ZR, R10;ADD	R14>>32, R10, R10;SUB	R21, R10, R14;Aza;BjV;CMPW	R26, R22;CSEL	LO, R10, R14, R10;Az;CMPW	R26, R24;CSEL	LS, R24, ZR, R14;Cv;ORR	R10<<32, R14, R10;Adx;ac:;CMPW	R25, R20;CSEL	HS, R25, ZR, R25;ADD	R25, R17, R17;CMPW	R30, R19;BjX;ADD	R25, R10, R25;Ho;ApN;CSEL	EQ, R15, ZR, R30;ADD	R10>>32, R30, R10;Az;ORR	R10<<32, R25, R14;Ob;Ir;ad:;Ob;Kd;ae:;SUB	R13, R7, R10;CMPW	R10, R7;BjU;CMPW	R10, R15;BHI	af;Ob;MOVD	R19, R12;BcD;Tf;Lk;Ir;af:;LSR	$32, R14, R17;SUB	R12>>32, R21, R25;SUB	R12, R22, R30;SUB	R10, R15, R15;CMPW	R25, R21;CSEL	HS, R25, ZR, R10;CMPW	R22, R12;CSEL	LO, R21, R10, R10;SUB	R10, R17, R10;Ay2;BjU;CMPW	R30, R22;BjX;SUB	R25, R14, R30;CMPW	R25, R14;CSEL	HI, R17, R10, R10;Az;CMPW	R30, R14;CSEL	HS, R30, ZR, R17;Ef;ORR	R10<<32, R17, R14;Ob;MOVD	R19, R12;BcD;Ar6;Ir;ag:;SUB	R21, R10, R17;SUB	R22, R12, R25;SUB	R7, R20, R30;ADD	R13, R30, R13;CMPW	R17, R10;CSEL	HS, R17, ZR, R17;ADD	R19>>32, R17, R17;CMPW	R22, R12;CSEL	HI, R10, R17, R10;Az;CMPW	R25, R12;CSEL	HS, R25, ZR, R17;Axl;Ef;ORR	R10<<32, R17, R12;Ob;ah:;Ar6;ai:;MOVW	R5, 208(RSP);MOVD	R9, 344(RSP);MOVW	R16, 116(RSP);MOVW	R8, 188(RSP);MOVD	R19, 312(RSP);MOVW	R20, 80(RSP);MOVW	R21, 100(RSP);MOVD	R23, 248(RSP);MOVW	R7, 112(RSP);MOVW	R11, 160(RSP);MOVW	R13, 220(RSP);MOVD	R12, 232(RSP);MOVW	R17, 216(RSP);MOVD	R14, 320(RSP);MOVD	(R3)(R9), R10;MOVW	128(RSP), R15;MOVWU	R15, R25;MOVD	R10, (R3)(R25);MOVW	64(R2), R10;SUB	$16, R10, R30;MOVW	R30, 64(R2);MOVBU	(R3)(R25), R26;Md;SUB	$8, R15, R22;TBNZ	$0, R26, ak;MOVW	(R3)(R25), R26;Fe;BeL;ApS;Ae4;MOVD	(R3)(R25), R25;Dt;MOVD	R25, (R3)(R22);Ob;Jq;aj:;MOVD	R25, 336(RSP);MOVW	R10, 120(RSP);MOVW	R30, 204(RSP);MOVD	(R3)(R25), R4;SUB	$8, R10, R5;As;MOVD	R4, (R3)(R5);Ln;Ei;SUB	$8, R10, R3;At;AbZ;Cq;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn340(SB);Aa;Ay;Bn;ArI;MOVD	(R3)(R5), R5;Auf;Ot;MOVD	R5, (R3)(R6);Dz;Bh;MOVW	l3+20(FP), R1;Af;An;Nz;Aa;Ay;Ki;Ajt;AtT;Alr;Aed;Ba;Gj;MOVW	208(RSP), R5;Aug;Anp;Bgk;AiB;AtU;Kn;Ama;MOVW	220(RSP), R13;MOVD	320(RSP), R14;Md;Anr;MOVW	216(RSP), R17;MOVD	312(RSP), R19;MOVW	80(RSP), R20;MOVW	100(RSP), R21;Arz;Adx;Jq;ak:;MOVD	(R3)(R25), R25;Dt;MOVD	R25, (R3)(R22);al:;MOVW	R10, 64(R2);SUB	$8, R15, R10;Az;MOVBU	(R3)(R10), R22;MOVD	R22, R25;TBNZ	$0, R25, am;MOVW	(R3)(R10), R25;ADD	$20, R25, R8;Ax;MOVD	R14, (R3)(R8);ADD	$16, R25, R8;Ax;MOVW	R17, (R3)(R8);ADD	$8, R25, R8;Ax;MOVD	R12, (R3)(R8);ADD	$4, R25, R8;Ax;Bhr;Pd;Vy;MOVD	R25, R21;Lu;am:;CMPW	$15, R8;BLS	an;Ob;Js;an:;CMPW	$254, R13;BLS	ao;Ob;Js;ao:;MOVD	$1095216660479, R30;CMP	R30, R12;BLS	ap;Ob;Js;ap:;TST	$4294967280, R12;AcF;Ob;Js;aq:;CMPW	$254, R17;BLS	ar;Ob;Js;ar:;CMP	R30, R14;BLS	as;Ob;Js;as:;TST	$4294967295, R14;AeL;Ob;at:;Vy;ADD	$4, R30, R26;Fe;MOVW	(R3)(R26), R21;CBZW	R21, au;SUB	$1, R21, R21;MOVW	R21, (R3)(R26);MOVWU	R30, R26;BeL;ADD	R21<<3, R26, R21;Dp;MOVW	(R3)(R21), R21;Mz;au:;Ai5;MOVW	(R3)(R21), R3;SUB	$1, R1, R21;MOVD	R21, 168(R2);LDP	40(R2), (R21, R1);Cf;BHS	c4;ADD	R3<<4, R21, R3;Ap;Fr;Cf;Afe;MOVD	R10, 336(RSP);MOVB	R22, 79(RSP);MOVW	R25, 184(RSP);Ai;At;MOVD	$76, R1;Ah;Ba;Cn;Uu;Ajt;AtT;Alr;Gj;MOVW	208(RSP), R5;Aug;Anp;Bgk;AiB;Bbz;Kn;Ama;MOVW	220(RSP), R13;MOVD	320(RSP), R14;Md;Anr;MOVW	216(RSP), R17;MOVD	312(RSP), R19;MOVW	80(RSP), R20;MOVBU	79(RSP), R22;Arz;Adx;MOVW	184(RSP), R25;Vy;MOVD	R0, R21;Aed;av:;ADD	$32, R21, R26;Fe;MOVD	ZR, (R3)(R26);ADD	$28, R21, R26;Fe;MOVW	R8, (R3)(R26);ADD	$20, R21, R8;Ax;MOVD	R14, (R3)(R8);ADD	$16, R21, R8;Ax;MOVW	R17, (R3)(R8);ADD	$8, R21, R8;Ax;MOVD	R12, (R3)(R8);ADD	$4, R21, R8;Ax;Bhr;MOVWU	R21, R8;Pd;Bhr;SUB	$7, R15, R8;Ax;Ww;ADD	$40, R21, R14;Cv;MOVH	R8, (R3)(R14);SUB	$6, R15, R8;Ax;MOVHU	(R3)(R8), R8;ADD	$42, R21, R14;Cv;MOVH	R8, (R3)(R14);ADD	$44, R21, R8;AND	$96, R22, R14;UBFX	$1, R25, $3, R17;ORR	R14<<4, R17, R14;Ax;MOVHU	(R3)(R8), R17;MOVD	$63616, R22;AND	R22, R17, R17;ORR	R14, R17, R14;MOVH	R14, (R3)(R8);MOVW	R21, (R3)(R10);Lu;aw:;SUB	$2, R15, R8;Ax;MOVB	R13, (R3)(R8);SUB	$1, R15, R8;Ax;MOVB	R17, (R3)(R8);LSR	$32, R12, R8;SUB	$4, R15, R13;Cb;MOVB	R8, (R3)(R13);AND	$15, R12, R8;SUB	$3, R15, R13;Cb;MOVBU	(R3)(R13), R14;AND	$240, R14, R14;ORR	R14, R8, R8;MOVB	R8, (R3)(R13);Ob;Pd;Vy;MOVD	R25, R21;ax:;TBNZ	$0, R21, ay;MOVW	(R3)(R10), R8;ADD	$44, R8, R8;Ax;MOVHU	(R3)(R8), R14;ORR	$32, R14, R14;MOVH	R14, (R3)(R8);Qh;ay:;ORR	$16, R21, R8;MOVB	R8, (R3)(R10);az:;MOVD	(R3)(R10), R8;MOVD	R8, (R3)(R9);TBNZ	$0, R8, bv;ADD	$36, R8, R8;Ax;Acc;CBZW	R8, bv;Bif;Afs;MOVB	R10, 78(RSP);LSR	$32, R23, R14;MOVD	R14, 328(RSP);Tf;Ab7;MOVD	ZR, R22;BdQ;Ml;b0:;LSR	$32, R17, R21;ADD	R4, R13, R4;ADD	R2, R17, R13;Cb;AhB;CSEL	EQ, R21, ZR, R2;ADD	R2, R4, R2;Cd;ORR	R2<<32, R13, R17;ADD	$8, R22, R22;Ba;Gj;Pd;Vy;MOVD	R10, R21;MOVD	R15, R25;MOVBU	78(RSP), R10;Md;b1:;MOVW	R5, 88(RSP);MOVW	R25, 152(RSP);MOVD	R17, 296(RSP);MOVW	R22, 156(RSP);Fu;Bjy;MOVD	R19, 304(RSP);Ava;MOVW	R0, 96(RSP);MOVW	R20, 196(RSP);BhI;MOVD	R3, 368(RSP);At;Al;Aj;Ak;Ba;MOVD	368(RSP), R3;Gj;AjX;Auw;Anp;AjC;AiB;MOVBU	78(RSP), R10;Kn;Ama;AiA;Md;Anr;Bbs;MOVD	304(RSP), R19;MOVW	196(RSP), R20;Acj;Bgb;Arz;Adx;Bf9;Bi;BgV;b2:;MOVW	(R3)(R9), R26;ADD	$36, R26, R13;Cb;Am8;SUB	R13<<3, R26, R13;ADD	R22, R13, R13;MOVW	R13, 200(RSP);ADD	$5, R13, R26;Fe;MOVWU	R13, R30;MOVBU	(R3)(R26), R26;MOVW	(R3)(R30), R30;TBNZ	$0, R30, b3;ADD	$12, R30, R15;Cw;Atb;ADD	$20, R30, R4;Bm;Ok;ADD	$16, R30, R13;Cb;Am8;ADD	$4, R30, R2;Cd;Ana;ADD	$8, R30, R10;Az;As8;ADD	$24, R30, R9;Be;BeQ;ADD	R4, R10, R10;ADD	R13, R2, R13;ApP;CSEL	EQ, R15, ZR, R4;MOVD	R13, R15;Qw;Asn;MOVD	R9, R4;AiB;Mm;b3:;ADD	$6, R13, R15;Cw;BkD;ADD	$7, R13, R4;Bm;AfA;AwB;Cb;AqH;AND	$15, R26, R2;ADD	R4, R15, R15;b4:;ADD	R15, R21, R10;TBNZ	$0, R30, b5;ADD	$28, R30, R26;Fe;BeL;Oc;b5:;UBFX	$4, R26, $4, R26;b6:;ADD	R10, R26, R26;CMPW	R26, R16;BHI	bp;Azo;BLS	b7;Ap6;CSET	HI, R15;ORR	R15, R11, R15;Ayt;Aa8;Vo;AgL;Pc;b7:;CBNZW	R25, b8;Vo;AgL;Pc;b8:;BEQ	b9;Vo;AgL;Pc;b9:;CBNZW	R15, ba;Vo;AgL;Pc;ba:;Ap6;CSET	HI, R15;ORR	R15, R11, R15;CBZW	R15, bc;bb:;TBNZ	$0, R30, bt;ADD	$45, R30, R15;Cw;BkD;TBZ	$0, R15, bs;Vo;CMPW	R24, R15;AeM;AgL;CMPW	R30, R17;BLS	bd;JMP	bq;bc:;Vo;AgL;bd:;CMPW	R16, R21;BLO	be;Azo;Rb;MOVD	ZR, 240(RSP);Un;be:;SUB	R17>>32, R14, R26;SUB	R17, R23, R24;SUB	R21, R16, R11;CMPW	R14, R26;CSEL	LS, R26, ZR, R26;CMPW	R23, R17;CSEL	LO, R14, R26, R26;Fe;CMPW	R24, R23;BjW;Fq;ORR	R26<<32, R24, R24;Azo;MOVD	R11, R26;MOVD	R24, 240(RSP);Kn;Adx;bf:;BLO	bg;MOVW	ZR, 144(RSP);MOVD	ZR, 288(RSP);Lg;bg:;SUB	R17>>32, R15, R14;SUB	R17, R30, R24;SUB	R21, R7, R11;Abu;BjV;CMPW	R30, R17;CSEL	LO, R15, R14, R14;Cv;CMPW	R24, R30;BjW;Fq;ORR	R14<<32, R24, R14;Adx;MOVW	R11, 144(RSP);MOVD	R14, 288(RSP);Kn;AiA;bh:;CMPW	R20, R21;AeU;LSR	$32, R19, R30;SUB	R17>>32, R30, R14;SUB	R17, R19, R15;SUB	R21, R20, R21;CMPW	R30, R14;CSEL	LS, R14, ZR, R14;CMPW	R19, R17;CSEL	LO, R30, R14, R14;Cv;CMPW	R15, R19;CSEL	HS, R15, ZR, R15;Cw;ORR	R14<<32, R15, R14;Vo;AgL;MOVD	R14, 280(RSP);AiA;Kf;bi:;Ab7;MOVD	ZR, 280(RSP);bj:;Ap5;BLO	bl;CSET	EQ, R30;MOVBU	78(RSP), R14;TSTW	R14, R30;BEQ	bk;Ar8;BcI;MOVD	R23, R19;MOVD	288(RSP), R21;BcF;MOVD	280(RSP), R21;BcE;Asd;Bf5;Aby;bk:;Asd;BcI;MOVD	240(RSP), R21;BcF;BcE;MOVD	R30, R21;Aby;bl:;Ar8;BcI;MOVD	R23, R19;MOVD	288(RSP), R21;BcF;MOVD	280(RSP), R21;BcE;Asd;Bf5;bm:;ADD	$1, R5, R14;CMPW	R14, R6;BHS	bo;MOVW	R10, 228(RSP);MOVW	R14, 192(RSP);MOVW	R21, 224(RSP);MOVW	R20, 172(RSP);MOVD	R19, 256(RSP);MOVW	R26, 180(RSP);MOVW	R30, 176(RSP);MOVW	R4, 136(RSP);Bhu;MOVW	R2, 148(RSP);ADD	R6, R6, R6;CMPW	R14, R6;CSINC	HI, R6, R5, R6;Afo;MOVD	$8, R23;CSEL	HI, R6, R23, R6;MOVW	R6, 164(RSP);LSL	$3, R6, R23;ADD	R23<<2, R23, R23;CBNZW	R0, bn;MOVD	·_consts+48(SB), R0;MOVW	(R3)(R0), R3;SUB	$1, R1, R0;MOVD	m+0(FP), R15;MOVD	R0, 168(R15);LDP	40(R15), (R0, R1);Cf;BHS	c2;ADD	R3<<4, R0, R3;LDP	(R3), (R0, R3);Fr;Gq;BNE	c1;MOVD	(R3), R2;MOVD	R15, R0;MOVD	R23, R1;MOVD	R3, R26;Bw;Ba;Cn;Uu;MOVW	148(RSP), R2;Gi;AjX;Anp;AjC;AiB;MOVW	228(RSP), R10;Kn;Ama;At7;Bgl;Anr;Bbs;MOVD	256(RSP), R19;MOVW	172(RSP), R20;MOVW	224(RSP), R21;Bgb;Adx;Bf9;MOVW	180(RSP), R26;MOVW	176(RSP), R30;Bge;Abz;bn:;BdZ;MOVW	(R3)(R15), R3;BiR;MOVD	m+0(FP), R24;MOVD	R15, 168(R24);LDP	40(R24), (R15, R1);Cf;BHS	c0;ADD	R3<<4, R15, R3;LDP	(R3), (R3, R15);Xu;Cf;Zh;MOVD	(R15), R3;Bi;BcL;MOVD	R15, R26;Asc;Ah;Bc;Br;Aik;MOVW	148(RSP), R2;AjX;Anp;AjC;AiB;MOVW	228(RSP), R10;Kn;Ama;At7;Bgl;Anr;Bbs;MOVD	256(RSP), R19;MOVW	172(RSP), R20;MOVW	224(RSP), R21;Bgb;Adx;Bf9;MOVW	180(RSP), R26;MOVW	176(RSP), R30;Bv;Bge;Gi;bo:;LSL	$3, R5, R5;ADD	R5<<2, R5, R5;ADD	R0, R5, R5;ADD	$32, R5, R23;Fk;MOVD	264(RSP), R15;MOVD	R15, (R3)(R23);ADD	$28, R5, R15;Cw;MOVW	R30, (R3)(R15);ADD	$20, R5, R15;Cw;MOVD	272(RSP), R23;MOVD	R23, (R3)(R15);ADD	$16, R5, R15;Cw;MOVW	R26, (R3)(R15);ADD	$8, R5, R15;Cw;MOVD	240(RSP), R23;MOVD	R23, (R3)(R15);ADD	$4, R5, R15;Cw;MOVW	R21, (R3)(R15);MOVWU	R5, R15;MOVW	200(RSP), R21;MOVW	R21, (R3)(R15);Arz;Ar5;AiA;bp:;ADD	$1, R25, R15;CMPW	R15, R8;BNE	b0;Ks;bq:;Ba;Gj;Pd;Md;Vy;Uo;br:;Ba;Gj;Pd;Md;Vy;Uo;bs:;Ba;Gj;Pd;Md;Vy;Uo;bt:;Ba;Gj;Pd;Md;Vy;Uo;bu:;Ba;Gj;Pd;Md;Vy;bv:;CBNZW	R5, a1;CBZW	R0, bw;Bd2;Do;Tx;Lj;Aqw;Di;AeY;Hf;Ap;Gz;Cf;BNE	bx;Ai;Bi;At;Ah;Ba;Cn;Uu;Gj;Md;bw:;BiB;MOVD	(R3)(R0), R0;Gv;Bm;MOVD	R0, (R3)(R4);MOVW	R15, 64(R2);MOVD	R1, 168(R2);Bt;bx:;Ae;Ad;Ac;by:;Ab;bz:;Ae;Ad;Ac;c0:;Ab;c1:;Ad;Ac;c2:;Ab;c3:;Ae;Ad;Ac;c4:;Ab;c5:;Ee;Bo;Ad;Ac;c6:;Ab;Fa

TEXT ·Fn353(SB), $208-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AkF;Ao;Bdo;Rd;CBZW	R7, a2;Bdb;ADD	$64, R3, R8;Ax;Ai9;Biu;Ab4;Aaw;Kp;We;Oj;Ke;a1:;MOVH	R8, 78(RSP);Bhc;An8;Xv;Ih;a2:;Rc;a3:;MOVW	R7, 128(RSP);ADD	$4, R2, R8;Ax;On;CBNZW	R9, a4;BdY;Ang;Au;Bb;Aqs;Afi;Aa9;Ea;Cx;Vf;Ek;Ug;Bz;MOVD	$70, R1;Bw;Ba;Af4;Cy;Bg;Aak;At;Fl;a4:;Kb;MOVW	R9, (R5)(R8);Yl;Ya;ADD	R9<<2, R8, R8;Ax;Ya;a5:;Aen;Bdb;Ask;Pp;Cq;MOVD	$70, R3;Af;An;Bp;Hq;Gv;Acv;AmB;Pi;Al2;MOVW	(R7)(R6), R8;AaT;Aho;Bm;MOVW	(R7)(R4), R10;MOVW	(R7)(R5), R1;AhM;BLO	a6;Ba;Fi;Gx;Nm;Ig;a6:;An9;BcZ;LSL	$2, R9, R2;Ayb;AsU;Ajp;AfS;Jd;Aa;Fo;Sf;Hg;BHS	af;Lo;Ap;Fr;Cf;Abg;Ai;Bl;Ah;Ba;Cn;Cy;Dd;a7:;BkV;Ajp;AfS;Jd;Aa;Fo;Sf;Hg;BHS	ad;Lo;Ap;BdN;Ed;Ae2;Ai;Ah;Bc;Br;By;Cq;Bv;Cc;a8:;Qp;Hn;Nt;Pi;MOVW	(R3)(R6), R8;a9:;At5;Zn;BLS	aa;SUB	R5, R8, R7;LSL	$2, R7, R7;CBZW	R7, aa;BcY;MOVW	R0, 104(RSP);Amu;ADD	R5<<2, R0, R4;ADD	$4, R4, R1;At;Gg;Nm;Af;An;Bp;Hq;BfF;Ba;Qr;Arh;At5;Pi;aa:;ADD	R5<<2, R0, R1;Bj;AjX;Aj3;MOVD	176(RSP), R1;MOVW	R0, (R3)(R1);MOVW	(R3)(R6), R0;ADD	$1, R0, R0;MOVW	R0, (R3)(R6);ab:;Gf;Bt;ac:;Ae;Gh;Ad;Ac;ad:;Ab;ae:;Ae;Ad;Ac;af:;Ab;ag:;Bf;Bd;Ad;Ac;ah:;Ab;ai:;MOVD	R13, R11;aj:;AuM;MOVW	R7, 100(RSP);Au;TBZ	$63, R4, ak;Av;Al;Aj;Ak;Ag;Aq;Bg;Ju;Pi;Tk;Am6;Rl;MOVW	108(RSP), R10;Anu;Cs;Aa;ak:;MOVWU	R7, R12;ADD	R12>>1, R11, R13;ADD	R13<<2, R9, R14;Cv;Be9;ADD	$64, R14, R15;Cw;Am3;MOVD	R15, R16;Ap5;AcH;Agb;Js;al:;Aym;Bhu;Bhw;MOVD	R12, 152(RSP);UBFIZ	$3, R8, $16, R16;BhA;UBFIZ	$3, R15, $16, R15;MOVW	R15, 136(RSP);Tf;am:;Au;TBZ	$63, R4, an;MOVW	R17, 116(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;Ju;Pi;Tk;Am6;Rl;MOVW	108(RSP), R10;Anu;MOVD	152(RSP), R12;At7;AnS;MOVW	136(RSP), R15;Bf3;BfQ;Cs;Aa;an:;Zm;BEQ	at;ADD	R14, R17, R19;AwD;Dy;Am5;ADD	R3, R17, R21;AwF;Dt;Beo;Aqb;BHI	at;BLO	as;ADD	$2, R19, R20;Dy;Am5;ADD	$2, R21, R22;Dt;Beo;Aqb;BHI	at;BLO	ar;MOVWU	R19, R20;Am5;MOVWU	R21, R22;Beo;Aqb;BHI	at;BLO	aq;ADD	$6, R19, R19;Cg;Am4;AND	$32767, R19, R19;ADD	$6, R21, R20;Dy;Am5;AND	$32767, R20, R20;Alp;BHI	at;BLO	ap;AwT;CMPW	R17, R15;Mi;ao:;ADD	$66, R14, R14;Cv;MOVHU	(R5)(R14), R14;ADD	$66, R3, R15;Cw;Am3;Abu;BHI	at;AcI;Agb;Js;ap:;Agb;Js;aq:;Agb;Js;ar:;Agb;Js;as:;Agb;at:;SUB	R12>>1, R7, R7;Kp;BHI	ai;au:;ADD	R13<<2, R9, R7;Aw;Tj;ADD	$64, R7, R9;Be;Ber;AsL;Afp;BLO	av;CBZW	R11, aw;MOVW	R13, 124(RSP);Avc;UBFIZ	$3, R8, $16, R8;Bif;UBFIZ	$3, R9, $16, R9;MOVW	R9, 136(RSP);Hm;Qh;av:;AiM;Cp;aw:;ADD	$66, R7, R7;Aw;Bep;ADD	$66, R3, R8;Ax;Ai9;Aqi;BHI	ay;BLO	ax;Et;Sb;ax:;AiM;Cp;ay:;ADD	$1, R13, R7;Cp;az:;Au;AvV;Bhd;Av;Al;Aj;Ak;Ag;Aq;Bg;Ju;Pi;Mf;AjC;MOVW	136(RSP), R9;Ano;MOVW	124(RSP), R13;Cs;Aa;b0:;Rz;BEQ	ay;ADD	R7, R10, R11;ADD	$4, R11, R12;Bk;Aca;ADD	R3, R10, R14;AoP;Cw;Am3;Ac0;BHI	ay;BLO	b4;ADD	$2, R11, R12;Bk;Aca;ADD	$2, R14, R15;Cw;Am3;Ac0;BHI	ay;BLO	b3;MOVWU	R11, R12;Aca;Avu;Am3;Ac0;BHI	ay;BLO	b2;ADD	$6, R11, R11;Ca;Bk4;AND	$32767, R11, R11;ADD	$6, R14, R12;Bk;Aca;AND	$32767, R12, R12;All;BHI	ay;BLO	b1;AwR;CMPW	R10, R9;Zf;Le;b1:;AiM;Cp;b2:;AiM;Cp;b3:;AiM;Cp;b4:;AiM;Cp

TEXT ·Fn354(SB), $240-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aei;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AaB;Aks;Tr;AwE;Aw;Vn;CMNW	$1, R8;Wf;Asr;Bh0;MOVD	R7, 216(RSP);ADD	$56, R1, R8;Ax;AsF;ADD	$80, R1, R9;Be;MOVW	(R5)(R8), R10;MOVW	(R5)(R9), R11;CBZW	R11, b2;Ayk;MOVW	R10, 80(RSP);BdJ;MOVW	R11, 112(RSP);ADD	$52, R1, R12;Bk;Ti;AuQ;ADD	$4, R12, R13;Et;Bu;Hz;a1:;Ar;Fl;a2:;ADD	$52, R1, R1;Bj;MOVW	(R5)(R1), R12;a3:;LSL	$2, R8, R1;ADD	R1<<1, R1, R1;ADD	R12, R1, R1;a4:;Px;Bb;Fi;Dg;Bt;a5:;ADD	$76, R1, R9;Be;Aaw;CMPW	R9, R2;BLO	a6;Zy;MOVW	R2, (R5)(R7);Iq;a6:;ADD	$52, R1, R3;Bs;ADD	$60, R1, R9;Be;Aau;Bfd;CMPW	R10, R2;BLO	a9;AuX;MOVD	R3, 200(RSP);MOVD	R9, 192(RSP);AkP;ADD	$1, R2, R11;Ay4;CSINC	HI, R10, R2, R10;AyW;MOVD	$8, R11;CSEL	HI, R10, R11, R10;Bhh;LSL	$2, R10, R11;ADD	R11<<1, R11, R11;Ayb;BdW;Be8;Au;Bb;Alx;Ak1;Wc;Ea;Cx;Fr;Lb;Ru;Bz;Ta;Bw;Ba;Cn;Cy;Dd;a7:;AsV;Be8;Au;Bb;Alx;Ak1;BHS	ac;Ea;Cx;AdN;Ek;Mh;Ai;Amq;Ah;Bc;Br;By;Cq;Bv;Cc;a8:;Al1;Me;Nt;Aaf;Xy;AmK;AgW;Eq;Bi;At;Adm;Kl;Jx;Ma;Jp;a9:;Agd;aa:;MOVW	R1, (R5)(R3);ADD	$1, R2, R3;MOVW	R3, (R5)(R8);LSL	$2, R2, R2;ADD	R2<<1, R2, R2;ADD	R1, R2, R2;AaV;Bs;MOVD	ZR, (R5)(R3);Cd;MOVW	ZR, (R5)(R2);Avi;MOVD	R1, R12;MOVD	R9, R8;Cp;ab:;Bf;Bd;Ad;Ac;ac:;Ab;ad:;Bf;Ad;Ac;ae:;Ab;af:;ADD	$167, R1, R9;Be;Ada;MOVB	R10, (R5)(R9);SUB	$4, R6, R9;SUB	$8, R6, R10;SUB	$12, R6, R11;Be;MOVW	R2, (R5)(R9);Az;MOVW	R2, (R5)(R10);Ca;MOVW	R2, (R5)(R11);ADD	$28, R1, R12;Bk;Be7;CBZW	R13, ag;BdJ;MOVD	R10, 192(RSP);MOVD	R11, 184(RSP);MOVD	R12, 176(RSP);ADD	$24, R1, R13;ADD	$52, R1, R14;ADD	$108, R1, R15;ADD	$92, R1, R16;ADD	$96, R1, R17;ADD	$108, R1, R19;Cb;MOVD	R13, 168(RSP);ADD	$64, R1, R20;AuY;Cv;Bch;Cw;Bcm;Da;Bcn;Ef;MOVD	R17, 136(RSP);MOVWU	R1, R21;MOVD	R21, 128(RSP);Cg;MOVD	R19, 120(RSP);MOVD	R0, R22;Bu;MOVD	ZR, R23;Jq;ag:;Fd;ah:;TBNZ	$0, R8, ai;Cm;Gc;ai:;SUB	$4, R6, R8;Ax;Ya;Aqj;Ae4;Cm;Gc;aj:;ADD	$24, R1, R3;Bs;Ky;AzW;AxJ;Axw;ADD	$4, R3, R8;Ax;On;Avi;MOVW	R2, (R5)(R8);ADD	$18, R3, R2;Cd;MOVW	(R5)(R2), R3;ORR	$16384, R3, R3;MOVW	R3, (R5)(R2);ADD	$52, R1, R2;Cd;AgD;MOVW	(R5)(R7), R3;LSL	$2, R3, R3;ADD	R3<<1, R3, R3;ADD	R3, R2, R1;ADD	$4, R1, R2;Cd;MOVW	ZR, (R5)(R2);Gc;ak:;Asc;al:;Au;TBZ	$63, R4, am;MOVW	R23, 92(RSP);Bg0;AdG;Av;Al;Aj;Ak;Ag;Zy;Bg;Pk;Kl;Ma;Sn;Ado;Af0;AfZ;AbP;AfW;AfU;AbM;Arg;MOVD	136(RSP), R17;MOVD	120(RSP), R19;Yd;MOVD	128(RSP), R21;MOVD	m+0(FP), R22;MOVW	92(RSP), R23;Cs;BfE;am:;MOVW	(R5)(R13), R24;LSL	$3, R0, R25;ADD	R25<<1, R25, R25;ADD	R25, R24, R24;ADD	$18, R24, R25;Ho;MOVW	(R5)(R25), R26;TBNZ	$14, R26, ay;ADD	$4, R24, R30;Jb;Bfe;MOVW	(R5)(R8), R2;CMPW	R30, R2;BHI	an;MOVD	R20, R2;Hy;an:;MOVW	(R5)(R14), R2;LSL	$2, R30, R30;ADD	R30<<1, R30, R30;ADD	R30, R2, R2;MOVD	R2, R20;AtS;ao:;AND	$4095, R26, R30;ADD	$4, R20, R7;Aw;Tj;CMPW	R30, R7;BHI	ap;Zy;Ma;Yd;Ii;ap:;MOVWU	R20, R7;Tj;UBFIZ	$5, R26, $12, R20;SUB	R30<<2, R20, R20;ADD	R7, R20, R7;ADD	$8, R7, R20;Dy;ADD	$4, R7, R30;Jb;MOVWU	R7, R1;ADD	$16, R7, R7;Aw;Tj;Aw;MOVW	(R5)(R20), R20;Bfe;Atr;MOVD	(R5)(R7), R7;TBNZ	$0, R7, aq;ADD	$16, R7, R3;Bs;Ky;MOVW	(R5)(R19), R6;ADD	R1, R3, R3;CMPW	R3, R6;AcK;ADD	$24, R7, R3;Bs;ADD	$20, R7, R6;Ao;Ky;AdZ;CBZW	R6, ar;ADD	R30, R6, R30;Kr;aq:;MOVW	(R5)(R15), R3;ADD	R7>>56, R1, R6;Afr;AcK;LSR	$56, R7, R3;ar:;ADD	R20, R3, R3;as:;MOVW	(R5)(R16), R6;CMPW	R6, R30;BLO	ax;Zd;MOVW	(R5)(R17), R6;Afr;BLS	ax;at:;TBZ	$0, R23, au;MOVW	(R5)(R10), R3;CMPW	R1, R3;BHI	au;Abl;MOVW	(R5)(R11), R3;ADD	$16, R24, R6;Ao;MOVHU	(R5)(R6), R6;CMPW	R3, R6;Abc;au:;MOVW	(R5)(R21), R3;ADD	$60, R3, R3;Bs;Ky;ADD	$14, R24, R6;Ao;MOVHU	(R5)(R6), R6;UBFIZ	$2, R6, $16, R6;ADD	R6<<2, R6, R6;ADD	R3, R6, R3;ADD	$18, R3, R3;Bs;MOVHU	(R5)(R3), R3;TBZ	$7, R3, av;Ag;Zy;Bg;Kl;Ma;Yd;Ii;av:;MOVW	R0, (R5)(R9);AuE;ADD	$16, R24, R3;Bs;MOVHU	(R5)(R3), R3;MOVW	R3, (R5)(R11);aw:;Ag;Zy;Bg;Kl;Ma;Yd;AqR;Ii;ax:;ADD	$1, R26, R3;AND	$4095, R3, R3;MOVD	$-20480, R6;AND	R6, R26, R7;ORR	R3, R7, R3;MOVW	R3, (R5)(R25);SUB	$1, R0, R0;Ag;Zy;Bg;Kl;Ma;Yd;ay:;ADD	$1, R0, R24;MOVW	(R5)(R12), R25;Afq;BHI	ak;AdG;MOVD	R23, R8;Kd;az:;ADD	$12, R13, R13;Bck;b0:;Au;TBZ	$63, R4, b1;Bg3;AuS;At;Av;Al;Aj;Ak;Ag;Ba;Bg;Pk;Kl;Ma;Sn;Ado;BgP;BfL;BfG;AnO;Cs;MOVW	88(RSP), R0;b1:;MOVWU	R13, R14;MOVW	(R5)(R14), R15;CMNW	$1, R15;Rt;ADD	$1, R0, R14;Aza;Zf;At;b2:;Qw;Fl;b3:;MOVW	ZR, (R5)(R14);MOVW	R0, (R5)(R7);SUB	$1, R11, R10;Bha;CMNW	$1, R0;BNE	b4;At;Zy;Iq;b4:;Aak;At;Cp

TEXT ·Fn36(SB), $272-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aek;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;CBZW	R3, a1;Ot;Sh;AaN;MOVB	R6, (R5)(R7);ADD	$1, R2, R6;Ao;Sh;ADD	$1, R1, R7;Aw;ADD	$2, R2, R8;Ax;ADD	$2, R1, R9;Be;ADD	$3, R2, R10;Az;AhD;Gw;MOVB	R6, (R5)(R7);MOVBU	(R5)(R8), R6;AhD;Gw;MOVB	R6, (R5)(R9);MOVBU	(R5)(R10), R6;In;CBZW	R7, a2;MOVB	R6, 71(RSP);MOVW	R7, 116(RSP);Fd;MOVD	$4, R9;Iz;Dd;a1:;Ys;Ao;Rd;CBZW	R7, a2;Ass;AmG;ADD	$4, R1, R8;Ax;MOVD	R8, 216(RSP);Ar;MOVD	$4, R9;Gc;a2:;Bb;Bt;a3:;ADD	$28, R9, R9;Gg;Ix;a4:;AuV;Akc;Yn;TBZ	$63, R1, a5;Bh6;Al;Aj;Ak;Tl;Arw;Adp;BfW;Al9;AgT;Bi;Aa;a5:;MOVW	(R5)(R8), R4;AkT;SUB	$2, R4, R10;Az;MOVB	ZR, (R5)(R10);SUB	$4, R4, R10;Az;MOVH	ZR, (R5)(R10);ADD	$4, R4, R10;Az;MOVW	(R5)(R10), R3;CBZW	R3, a6;Amn;MOVD	R1, 160(RSP);Bm;Bff;Ar;Af;An;Bp;Wj;Air;Arw;Bio;Aiu;Anf;Aa;MOVD	160(RSP), R1;Tl;Kk;Al9;AgT;a6:;ADD	$1, R2, R4;Aqf;BHI	a3;Ix;Ew;a7:;ADD	$1, R3, R3;a8:;Big;Avj;MOVW	R3, 144(RSP);Au;TBZ	$63, R4, a9;Ass;Av;Al;Aj;Ak;Ag;Aq;Aaz;Arw;AfD;Ye;Aea;Aeb;Cs;Aa;a9:;AkL;Az;Ajg;CMPW	R11, R3;BLO	ai;ADD	$4, R1, R12;Bk;ADD	$1, R11, R13;ADD	$12, R1, R14;Cv;MOVW	(R5)(R14), R15;MOVW	(R5)(R12), R16;Ap9;AcL;MOVD	R10, 224(RSP);Bb8;Bci;Axf;Ap9;CSINC	HI, R15, R11, R15;CMPW	$8, R15;MOVD	$8, R17;CSEL	HI, R15, R17, R15;MOVW	R15, 140(RSP);LSL	$5, R15, R19;SUB	R15<<2, R19, R19;MOVW	R19, 156(RSP);CBZW	R16, af;CBZW	R19, ae;Bhy;SUB	$8, R16, R11;Ca;MOVD	(R5)(R11), R11;Bhl;AkV;MOVD	$1, R20;LSL	R13, R20, R13;MOVW	R13, R21;MOVD	R21, 200(RSP);MOVW	R19, R22;ADD	R21, R22, R22;AkH;LSR	$5, R11, R24;BcN;BhK;ADD	R25, R21, R25;BcO;AwG;SUB	R13, R16, R30;MOVW	R30, 112(RSP);Aqc;Ur;Azx;Ay9;CSEL	HI, R23, R13, R23;CMPW	R26, R13;CSEL	LO, R26, R13, R13;AyJ;BLS	aa;BaP;ADD	R26, R13, R13;BjE;Ag7;Axu;BjH;Akn;Ahv;Ahi;Ah9;SUB	R13, R26, R13;Cb;Zz;AzX;Ahy;Ahl;Akw;Fk;AqC;Ay9;AcC;Eo;aa:;Akn;Ahy;Ahl;AyI;AeH;Ag7;Ah9;Akw;Fk;Zz;AqC;Ahv;Ahi;SUB	R13, R26, R13;Cb;AzX;Ay9;Ae2;ab:;MOVW	R30, R13;ADD	R21, R13, R13;Lv;ac:;MOVD	R11, 176(RSP);Dz;Bh;AbZ;Amq;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ad;Jm;Ji;Gl;Bu;Is;ad:;Ro;Adn;Ox;Asx;Vr;Af1;Lt;Aqn;CBZW	R8, b4;Bc3;MOVW	R8, 136(RSP);Ha;Rg;Lf;ae:;AvH;Hk;Aam;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Is;af:;MOVW	R11, 88(RSP);MOVW	R13, 92(RSP);Dz;Bh;ADD	$16, R19, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;Apu;Jm;Ji;Gl;Df;Kd;ag:;Qe;Ao;Vr;UBFIZ	$5, R7, $32, R7;ORR	$4, R7, R7;MOVD	R7, (R4)(R6);Ua;ah:;MOVW	92(RSP), R0;MOVW	88(RSP), R1;Ml;ai:;ADD	$4, R1, R10;Az;Ats;ADD	R10, R8, R10;aj:;ADD	R9, R2, R11;MOVWU	R11, R12;Bao;Biw;ADD	$1, R11, R14;Cv;ADD	$1, R10, R15;Cw;ADD	$2, R11, R16;Da;ADD	$2, R10, R17;Ef;ADD	$3, R11, R19;Cg;ADD	$8, R10, R20;Dy;MOVD	R20, 224(RSP);ADD	$12, R10, R21;Dp;AhA;Afu;MOVB	R12, (R5)(R13);MOVBU	(R5)(R14), R12;AhA;Afu;MOVB	R12, (R5)(R15);MOVBU	(R5)(R16), R12;AhA;Afu;MOVB	R12, (R5)(R17);MOVW	(R5)(R19), R12;MOVW	R12, (R5)(R20);MOVW	(R5)(R21), R13;AhK;Abb;AnW;AuQ;MOVD	R21, 216(RSP);AuI;AwA;Cb;MOVD	R13, 208(RSP);MOVW	(R5)(R13), R14;CBZW	R14, ao;Bhw;SUB	$8, R14, R15;Cw;MOVD	(R5)(R15), R15;MOVW	R15, R16;AxS;Zz;LSL	R16, R17, R16;MOVW	R16, R19;Bcq;MOVD	R12, R22;ADD	R19, R22, R22;AkH;LSR	$5, R15, R24;BcN;BhK;ADD	R25, R19, R25;BcO;AwG;SUB	R16, R14, R30;MOVW	R30, 128(RSP);Aqc;Ur;Azx;Azd;CSEL	HI, R23, R16, R23;CMPW	R26, R16;CSEL	LO, R26, R16, R16;CMPW	$32768, R16;BLS	ak;BaP;ADD	R26, R16, R16;BlG;AvF;Axu;BjH;Akn;ApC;AoH;Ah9;SUB	R16, R26, R16;Da;AlK;LSL	R16, R14, R16;Ahy;Ahl;Akw;Fk;LSL	R23, R14, R23;Azd;Yx;Jr;ak:;Akn;Ahy;Ahl;AyI;Aa6;AvF;Ah9;Akw;Fk;AlK;LSL	R23, R14, R23;ApC;AoH;SUB	R16, R26, R16;Da;LSL	R16, R14, R16;Azd;Mi;al:;MOVW	R30, R16;ADD	R19, R16, R16;Le;am:;MOVD	R15, 168(RSP);Dz;Bh;AbZ;Aal;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, an;Jm;Ji;Gl;Ae;Ag;Aq;Aaz;AfD;Ye;Aea;Aeb;Yc;AnM;BfG;Bbf;AlK;Zz;Bbk;MOVD	216(RSP), R21;Ur;Ai3;MOVD	R5, R15;Eb;MOVD	R15, R4;Lu;an:;Ro;Adn;Ox;Asx;Ad5;Af1;Lt;Aqn;CBZW	R8, av;Asl;Bie;Ha;AnR;Qh;ao:;Dz;Bh;ADD	$16, R12, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;Ax7;Jm;Ji;Gl;Ad5;Df;Hs;ap:;Qe;Ao;Ad5;BjC;Tw;Td;Ua;aq:;Jl;Ke;ar:;CBNZW	R12, as;ADD	$7, R9, R9;Js;as:;MOVD	R5, 240(RSP);BcY;ADD	$4, R10, R4;Bm;Bff;ADD	$7, R11, R2;AiL;Af;An;Bp;Hq;Aiu;Uw;AdY;Ft;ADD	R4, R6, R4;ADD	$7, R4, R9;Aa;Ag;Aq;Aaz;Arh;AfD;Ye;Aea;at:;ADD	$28, R8, R8;UBFIZ	$5, R6, $8, R10;SUB	R7<<2, R10, R10;Rz;Abe;Ew;au:;MOVD	216(RSP), R13;MOVW	R0, (R4)(R13);Bbf;MOVW	R6, (R4)(R13);Ae;Ag;Aq;Aaz;AfD;Aea;Aeb;Yc;AnM;Bbk;AdJ;Ye;Bde;Eb;MOVD	R13, R4;Sc;av:;Fx;Fc;Ae;At2;Ain;Adi;Af;An;Bp;Fy;Aa;Du;Bn;Ag;Aq;Aaz;AfD;Ye;Aea;Aeb;Yc;AnM;BfG;Bbf;AlK;MOVD	168(RSP), R15;Zz;Bbk;MOVD	216(RSP), R21;Ur;MOVD	200(RSP), R16;aw:;SUB	$8, R16, R19;Cg;AxR;MOVWU	R12, R22;ORR	R22<<5, R15, R15;MOVD	R15, (R5)(R19);ax:;MOVW	(R5)(R20), R15;Bca;Bc;MOVD	R16, R6;MOVD	R15, R7;Bc6;Cc;Bcv;Ke;ay:;Vc;Ev;az:;Nw;TBZ	$63, R1, b0;Akd;Ae;Al;Aj;Ak;Bc;Qt;Al5;Ad5;Ajz;To;AnR;Bi;b0:;Ao3;As;Gr;AkR;Ca;AqG;Aow;Zn;BHI	ay;Ev;Mz;b1:;Sm;AjC;Bia;Ma;AaK;Aq;Aaz;Aea;Aeb;Bbi;AdJ;AiH;BbS;MOVD	R6, R16;Aa;Ag;AfD;Ye;Bdf;Eb;MOVD	R14, R4;b2:;MOVW	R13, (R5)(R10);LSL	$5, R11, R13;SUB	R11<<2, R13, R11;ADD	R16, R11, R11;ADD	$24, R11, R13;Cb;MOVW	ZR, (R5)(R13);ADD	$16, R11, R13;Cb;MOVD	ZR, (R5)(R13);ADD	$8, R11, R13;Cb;MOVD	ZR, (R5)(R13);Ca;MOVD	ZR, (R5)(R11);MOVW	(R5)(R12), R11;MOVW	(R5)(R10), R12;LSL	$5, R12, R13;BlA;ADD	R11, R12, R11;SUB	$28, R11, R10;Ih;b3:;Qs;MOVW	(R4)(R7), R1;AvY;Eu;AmP;Ml;b4:;Fx;Fc;Ae;BfK;Ain;Ail;Af;An;Bp;Fy;Aa;Du;Bn;Ag;Aq;Aaz;AfD;Ye;Aea;Aeb;Bbi;Bbd;Pj;AbR;MOVW	140(RSP), R15;Zz;MOVW	156(RSP), R19;MOVD	$1, R20;Ur;Bbe;b5:;SUB	$8, R13, R16;Da;AkU;Cg;ORR	R19<<5, R11, R11;MOVD	R11, (R5)(R16);Ds;MOVD	R13, R0;Amx;Cc;MOVD	R11, R5;Is;b6:;Vc;Ev;b7:;Nw;TBZ	$63, R1, b8;An9;Ae;Al;Aj;Ak;Bc;Ux;Al5;Vr;Anx;Aee;Rg;Bi;b8:;Ao3;As;Gr;AkR;Ca;AqG;Aow;Zn;BHI	b6;Ev;Mm

TEXT ·Fn363(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Ki;AvS;Al;Aj;Ak;Aq;Bg;Bi;Aa;a0:;Cr;ADD	$1, R3, R5;As;Gr;Mj;Ue;ADD	$7, R3, R5;As;Gr;Mj;Zc;AeE;Ot;AmD;As;Oh;Rc;Fd;Ir;a1:;Bs;AfC;Apx;AaV;Bs;Ia;MOVH	R5, (R4)(R3);Iz;Fl;a2:;Ar;a3:;Aga;AxN;Dg;Bt;a4:;Aq;Bd;Ey;Jt;a5:;MOVW	R3, 88(RSP);Fu;Bjv;AdI;Al;Aj;Ak;Aq;Aef;Jj;Bi;Aa;a6:;AkB;As;Om;Tx;Cu;Ku;Jg;Yy;Hv;Cx;Gz;Lb;Pa;Ai;Bl;Ah;Aa;Dq;Am;Aeq;Vh;Db;AyK;Abe;Rs;Bm;Aja;Ce;Cu;Ku;Jg;Wc;Hv;Cx;Fs;Ek;Ru;AdH;Ai;Ar;Ah;Aa;Ay;Ij;Ok;Db;Ak7;Oz;Yi;Bd;Cp;a7:;Bjo;Ak0;Bjp;AhG;BLS	a8;CMPW	$4, R3;Wa;CBZW	R4, a9;a8:;Ahm;Bs;Agu;Fx;Bb;Ex;Dn;BHS	ac;Ck;Ap;Fj;Ct;Mh;Ai;Ar;Ah;Aa;Cr;Ki;Aq;Jt;Fl;a9:;Bd;Ew;aa:;Yi;Bd;Cp;ab:;Ae;Av;Ad;Ac;ac:;Ab;ad:;Bf;Bd;Ad;Ac;ae:;Ab;af:;Bf;Ad;Ac;ag:;Ab;ah:;Aj2;Akc;Ai;Bl;Ar;Ah;Aa;Cr;Ki;MOVW	100(RSP), R3;Ayu;CSET	EQ, R3;Yg;AhC;Sa;AnL;AxX;ORR	R3, R5, R8;EOR	$1, R8, R3;AjU;ORR	R5, R3, R7;Aq;Bg;Dv;Mn;ai:;AaL;Vu;Fu;AvT;AdI;Al;Aj;Ak;Aq;Bg;Jj;Dv;Mn;Hn;Hu;Bi;Aa;aj:;Be1;CMPW	$122, R9;BLE	ak;SUB	$123, R9, R10;ApB;Afk;Ae5;Hy;ak:;SUB	$60, R9, R10;ApB;Wl;Yx;Afk;Oy;CBZW	R9, ao;CMPW	$38, R9;Oy;al:;CBNZW	R9, am;Ha;Fb;am:;Ln;Bh;Gd;Ab6;Af;An;Gb;Bq;Bc;Br;Aik;Ez;Sa;Ae;Aq;Bg;Mn;Hn;Hu;Vc;Dv;an:;MOVW	(R4)(R5), R10;SUB	$1, R1, R11;Pr;AiJ;Bj9;CMP	R12, R10;BHS	dl;Aw8;Bj7;Cj;CMP	R1, R10;AcD;JMP	dk;ao:;AoR;As;MOVD	$7, R6;Bed;AvR;ap:;MOVWU	R3, R5;Gr;CBNZW	R5, aq;ADD	$8, R3, R5;As;Gr;Mj;Abi;aq:;AoR;As;MOVH	ZR, (R4)(R5);AkB;As;Om;Tx;Cu;Ku;Jg;BHS	dj;Hv;Cx;Gz;Lb;BNE	di;Ai;Bl;Ah;Am;Uc;Aa;Ay;Bn;Aof;AiV;Cd;MOVD	R2, 104(RSP);Qh;ar:;Awp;As;Gr;Mj;BEQ	ax;ADD	$3, R3, R5;As;Gr;Mj;BEQ	as;Ar;Cp;as:;ADD	$4, R3, R5;As;Gr;CBZW	R5, at;Ar;Cp;at:;ADD	$5, R3, R5;As;Gr;CBZW	R5, au;Ar;Cp;au:;AkJ;Bs;AfC;CBZW	R3, av;Ar;Cp;av:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn364(SB);Bq;Ba;Uu;Ds;At;Cq;Cp;aw:;Ci;Cp;ax:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn365(SB);Bq;Ba;Uu;Ds;At;Cq;Cp;ay:;Am;Arb;Eg;az:;Au;AvV;Agf;Av;Al;Aj;Ak;Am;Arb;AfR;Eg;Cs;Aa;b0:;Kx;AcS;CMPW	$125, R6;Aa7;Dz;Bh;Gd;Tc;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;CBZW	R6, b1;Fg;Tg;Ce;Pe;AgB;Jk;AzS;ApM;BHS	dh;ADD	R7<<4, R5, R5;AbF;Cj;Gq;BNE	dg;Au4;Gs;Ae;Am;Ci;Ga;Aa;Ay;Bn;AuB;Wm;AcO;Cm;Lg;b1:;Ae;Hc;Df;Bv;Cm;Cc;Eg;Hi;b2:;Ys;Ao;Ab3;Lv;b3:;Ci;Av;Cp;b4:;Am;Fg;b5:;Au;BjA;Aao;Av;Al;Aj;Ak;Am;Ly;Eg;Fg;Cs;Aa;b6:;Ej;Au;Bb;Kh;Ed;AeT;Ck;Ap;Fj;Ct;Zg;Ai;Ci;Ah;Aa;Ay;Bn;Eg;Ka;CBNZW	R2, b7;Df;Lw;b7:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Eg;b8:;CBNZW	R6, b4;Ka;CMPW	$58, R2;Mw;Hc;AeB;Ao;Fz;Cm;b9:;TBNZ	$0, R6, bd;TBZ	$0, R1, ba;Tc;Av;Cp;ba:;AkE;Cd;MOVBU	(R3)(R2), R2;Abp;Aa8;Ar;Av;Cp;bb:;Ka;AyS;BEQ	bc;Ar;Av;Cp;bc:;Aq;Av;Lu;bd:;Tc;Av;Cp;be:;Ae;Av;Ad;Ac;bf:;Ab;bg:;Ai;Am;Ci;Ah;Aa;Ay;Bn;Gt;bh:;Aj0;Au;TBZ	$63, R4, bi;Xp;Av;Al;Aj;Ak;Gt;Sk;Cs;Aa;bi:;Eg;Ka;Ayd;Df;Na;bj:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Gt;Bv;Cc;Eg;bk:;CBZW	R6, bq;Aby;bl:;Gt;bm:;Au;TBZ	$63, R4, bn;Aao;Av;Al;Aj;Ak;Gt;Ly;Eg;Cs;Aa;bn:;Fg;Ej;Au;Bb;Kh;Ed;BHS	df;Ck;Ap;Fj;Ct;BNE	de;Ai;Am;Ci;Ah;Aa;Ay;Bn;Eg;Ka;CBNZW	R2, bo;Df;JMP	bp;bo:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Eg;bp:;CBNZW	R6, bl;Gt;bq:;Kx;CMPW	$90, R6;BGT	c9;SUB	$33, R6, R6;Py;CMP	$30, R6;BHI	b3;MOVD $·Fn363_jt2484(SB), R2;BiH;Bd6;AhO;WORD $0xD287CC3B;WORD $0xF2BD2DBB;WORD $0xF2D6F0DB;JMP c4;WORD $0xD28C74BB;WORD $0xF2AE83DB;WORD $0xF2CD52DB;JMP b3;WORD $0xD286579B;WORD $0xF2BF97FB;WORD $0xF2DAF0DB;JMP c8;WORD $0xD29B3E5B;WORD $0xF2BF1E9B;WORD $0xF2D610DB;JMP ca;WORD $0xD2812C7B;WORD $0xF2BC0DBB;WORD $0xF2CC30DB;JMP c5;WORD $0xD29E7B5B;WORD $0xF2BB65DB;WORD $0xF2C850DB;JMP c6;WORD $0xD2899EFB;WORD $0xF2A1E67B;WORD $0xF2C34FDB;JMP br;br:;Fg;Ej;Au;Bb;Kh;Ed;BHS	d7;Ck;Ap;Fj;Ct;BNE	d6;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;AcX;BEQ	bx;Abs;AeN;JMP	c7;bs:;Kk;Cc;bt:;Mg;TBZ	$63, R1, bu;Aao;Al;Aj;Ak;Ly;Ij;Bi;Aa;bu:;Dv;Do;Ou;Cl;Ff;Ed;BHS	cy;Ec;Ap;Cj;Cf;BNE	cx;Ai;Am;Ci;Ah;Aa;Ay;Bn;Eg;Kx;CBZW	R6, bv;Ak4;BNE	bs;bv:;Eh;Lg;bw:;Sz;bx:;Mg;TBZ	$63, R1, by;Aao;Al;Aj;Ak;Ly;Ij;Bi;Aa;by:;Dv;Do;Ou;Cl;Ff;Ed;BHS	d5;Ec;Ap;Cj;Cf;BNE	d4;Ai;Am;Ci;Ah;Aa;Ay;Bn;Zq;bz:;En;c0:;Yn;AvU;Ab0;Al;Aj;Ak;Pf;Bi;Aa;c1:;Ij;Dc;AcX;Afd;Dv;Do;Ou;Cl;Ff;Ed;BHS	d3;Ec;Ap;Cj;Cf;BNE	d2;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;Abs;Zh;JMP	c3;c2:;CBNZW	R5, bw;JMP	cz;c3:;Dv;Do;Co;Cl;Ff;Ed;BHS	d1;Ec;Ap;Cj;Cf;BEQ	bg;JMP	d0;c4:;Fg;Ej;Au;Bb;It;Di;BHS	dd;Ck;Ap;Fj;Ct;BNE	dc;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$61, R4;Alu;Hc;Gt;Qx;En;Jy;Hi;c5:;Fg;Ej;Au;Bb;It;Di;BHS	db;Ck;Ap;Fj;Ct;BNE	da;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$43, R4;Ac3;Hc;Gt;Qx;En;Jy;Hi;c6:;Fg;Ej;Au;Bb;It;Di;BHS	d9;Ck;Ap;Fj;Ct;BNE	d8;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$45, R4;Ac3;Hc;Gt;Qx;En;Jy;Hi;c7:;Hc;Eb;En;Df;Gt;Hi;c8:;Hc;Df;Hi;c9:;SUB	$91, R6, R7;Abq;BGT	cb;ApA;ca:;Hc;AeB;Ao;Fz;AcS;Df;Hi;cb:;Wo;BEQ	cc;CMPW	$4, R7;Rt;Zk;BNE	cd;cc:;Hc;Df;Hi;cd:;SUB	$123, R6, R7;Ayi;Hc;AaX;Ao;Fz;AcS;Df;Hi;ce:;Kp;BNE	cf;Hc;Df;Hi;cf:;CMPW	$105, R6;Mw;Fg;Ej;Au;Bb;Kh;Ed;BHS	cw;Ck;Ap;Fj;Ct;BNE	cv;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;Ayw;Gn;Dv;Do;Co;Cl;Ff;Ed;BHS	cu;Ec;Ap;Cj;Cf;BNE	ct;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;AfG;Pb;BLS	cg;AfH;Pb;Abw;JMP	ch;cg:;Ag4;BdS;AxE;Ao;Fz;AvW;BiM;AxD;Ao;Fz;Ao;Aht;Afy;AeF;ch:;Bx;CBZW	R5, ci;BaA;JMP	cl;ci:;Hc;Eb;En;Df;Gt;Hi;cj:;Ci;Bo;Cp;ck:;Kk;Bd;Ij;cl:;AuG;Jc;TBZ	$63, R5, cm;Aao;Bd;Al;Aj;Ak;Rk;Ly;Ij;Fn;Aa;cm:;Atd;BdU;Apc;Aw;Az5;Aqh;BNE	cq;Fg;Ej;Ce;Cu;Zt;Ed;BHS	cs;Hf;Ap;Fs;Dn;BNE	cr;Ai;Am;Ci;Ah;Aa;Ay;Bn;AaF;Ov;Apy;Xb;Atc;AfG;Pb;BLS	cn;AfH;Pb;Abw;Afv;cn:;Ag4;BjJ;AsS;Apb;Ao;Fz;AvD;Acz;Ao;Fz;Ao;Aht;Afy;AeF;co:;CBZW	R5, cp;Ci;Av;Cp;cp:;Xo;Df;Gt;Hc;Hi;cq:;Ci;Bd;Cp;cr:;Ae;Bd;Ad;Ac;cs:;Ab;ct:;Ae;Ad;Ac;cu:;Ab;cv:;Ae;Av;Ad;Ac;cw:;Ab;cx:;Ae;Ad;Ac;cy:;Ab;cz:;Ix;Gt;Lg;d0:;Ae;Ad;Ac;d1:;Ab;d2:;Ae;Ad;Ac;d3:;Ab;d4:;Ae;Ad;Ac;d5:;Ab;d6:;Ae;Av;Ad;Ac;d7:;Ab;d8:;Ae;Av;Ad;Ac;d9:;Ab;da:;Ae;Av;Ad;Ac;db:;Ab;dc:;Ae;Av;Ad;Ac;dd:;Ab;de:;Ae;Av;Ad;Ac;df:;Ab;dg:;Ad;Ac;dh:;Ab;di:;Bf;Ad;Ac;dj:;Ab;dk:;BbZ;Ad;Ac;dl:;Ab;Fa

TEXT ·Fn373(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Ki;AvS;Al;Aj;Ak;Aq;Bg;Bi;Aa;a0:;Cr;ADD	$1, R3, R5;As;Gr;Mj;Ue;ADD	$7, R3, R5;As;Gr;Mj;Zc;AeE;Ot;AmD;As;Oh;Rc;Fd;Ir;a1:;Bs;AfC;Apx;AaV;Bs;Ia;MOVH	R5, (R4)(R3);Iz;Fl;a2:;Ar;a3:;Aga;AxN;Dg;Bt;a4:;Aq;Bd;Ey;Jt;a5:;MOVW	R3, 88(RSP);Fu;Bjv;AdI;Al;Aj;Ak;Aq;Aef;Jj;Bi;Aa;a6:;AkB;As;Om;Tx;Cu;Ku;Jg;Yy;Hv;Cx;Gz;Lb;Pa;Ai;Bl;Ah;Aa;Dq;Am;Aeq;Vh;Db;AyK;Abe;Rs;Bm;Aja;Ce;Cu;Ku;Jg;Wc;Hv;Cx;Fs;Ek;Ru;AdH;Ai;Ar;Ah;Aa;Ay;Ij;Ok;Db;Ak7;Oz;Yi;Bd;Cp;a7:;Bjo;Ak0;Bjp;AhG;BLS	a8;CMPW	$4, R3;Wa;CBZW	R4, a9;a8:;Ahm;Bs;Agu;Fx;Bb;Ex;Dn;BHS	ac;Ck;Ap;Fj;Ct;Mh;Ai;Ar;Ah;Aa;Cr;Ki;Aq;Jt;Fl;a9:;Bd;Ew;aa:;Yi;Bd;Cp;ab:;Ae;Av;Ad;Ac;ac:;Ab;ad:;Bf;Bd;Ad;Ac;ae:;Ab;af:;Bf;Ad;Ac;ag:;Ab;ah:;Aj2;Akc;Ai;Bl;Ar;Ah;Aa;Cr;Ki;MOVW	100(RSP), R3;Ayu;CSET	EQ, R3;Yg;AhC;Sa;AnL;AxX;ORR	R3, R5, R8;EOR	$1, R8, R3;AjU;ORR	R5, R3, R7;Aq;Bg;Dv;Mn;ai:;AaL;Vu;Fu;AvT;AdI;Al;Aj;Ak;Aq;Bg;Jj;Dv;Mn;Hn;Hu;Bi;Aa;aj:;Be1;CMPW	$122, R9;BLE	ak;SUB	$123, R9, R10;ApB;Afk;Ae5;Hy;ak:;SUB	$60, R9, R10;ApB;Wl;Yx;Afk;Oy;CBZW	R9, ao;CMPW	$38, R9;Oy;al:;CBNZW	R9, am;Ha;Fb;am:;Ln;Bh;Gd;Ab6;Af;An;Gb;Bq;Bc;Br;Aik;Ez;Sa;Ae;Aq;Bg;Mn;Hn;Hu;Vc;Dv;an:;MOVW	(R4)(R5), R10;SUB	$1, R1, R11;Pr;AiJ;Bj9;CMP	R12, R10;BHS	dl;Aw8;Bj7;Cj;CMP	R1, R10;AcD;JMP	dk;ao:;AoR;As;MOVD	$7, R6;Bed;AvR;ap:;MOVWU	R3, R5;Gr;CBNZW	R5, aq;ADD	$8, R3, R5;As;Gr;Mj;Abi;aq:;AoR;As;MOVH	ZR, (R4)(R5);AkB;As;Om;Tx;Cu;Ku;Jg;BHS	dj;Hv;Cx;Gz;Lb;BNE	di;Ai;Bl;Ah;Am;Uc;Aa;Ay;Bn;Aof;AiV;Cd;MOVD	R2, 104(RSP);Qh;ar:;Awp;As;Gr;Mj;BEQ	ax;ADD	$3, R3, R5;As;Gr;Mj;BEQ	as;Ar;Cp;as:;ADD	$4, R3, R5;As;Gr;CBZW	R5, at;Ar;Cp;at:;ADD	$5, R3, R5;As;Gr;CBZW	R5, au;Ar;Cp;au:;AkJ;Bs;AfC;CBZW	R3, av;Ar;Cp;av:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn374(SB);Bq;Ba;Uu;Ds;At;Cq;Cp;aw:;Ci;Cp;ax:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn375(SB);Bq;Ba;Uu;Ds;At;Cq;Cp;ay:;Am;Arb;Eg;az:;Au;AvV;Agf;Av;Al;Aj;Ak;Am;Arb;AfR;Eg;Cs;Aa;b0:;Kx;AcS;CMPW	$125, R6;Aa7;Dz;Bh;Gd;Tc;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;CBZW	R6, b1;Fg;Tg;Ce;Pe;AgB;Jk;AzS;ApM;BHS	dh;ADD	R7<<4, R5, R5;AbF;Cj;Gq;BNE	dg;Au4;Gs;Ae;Am;Ci;Ga;Aa;Ay;Bn;AuB;Wm;AcO;Cm;Lg;b1:;Ae;Hc;Df;Bv;Cm;Cc;Eg;Hi;b2:;Ys;Ao;Ab3;Lv;b3:;Ci;Av;Cp;b4:;Am;Fg;b5:;Au;BjA;Aao;Av;Al;Aj;Ak;Am;Ly;Eg;Fg;Cs;Aa;b6:;Ej;Au;Bb;Kh;Ed;AeT;Ck;Ap;Fj;Ct;Zg;Ai;Ci;Ah;Aa;Ay;Bn;Eg;Ka;CBNZW	R2, b7;Df;Lw;b7:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Eg;b8:;CBNZW	R6, b4;Ka;CMPW	$58, R2;Mw;Hc;AeB;Ao;Fz;Cm;b9:;TBNZ	$0, R6, bd;TBZ	$0, R1, ba;Tc;Av;Cp;ba:;AkE;Cd;MOVBU	(R3)(R2), R2;Abp;Aa8;Ar;Av;Cp;bb:;Ka;AyS;BEQ	bc;Ar;Av;Cp;bc:;Aq;Av;Lu;bd:;Tc;Av;Cp;be:;Ae;Av;Ad;Ac;bf:;Ab;bg:;Ai;Am;Ci;Ah;Aa;Ay;Bn;Gt;bh:;Aj0;Au;TBZ	$63, R4, bi;Xp;Av;Al;Aj;Ak;Gt;Sk;Cs;Aa;bi:;Eg;Ka;Ayd;Df;Na;bj:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Gt;Bv;Cc;Eg;bk:;CBZW	R6, bq;Aby;bl:;Gt;bm:;Au;TBZ	$63, R4, bn;Aao;Av;Al;Aj;Ak;Gt;Ly;Eg;Cs;Aa;bn:;Fg;Ej;Au;Bb;Kh;Ed;BHS	df;Ck;Ap;Fj;Ct;BNE	de;Ai;Am;Ci;Ah;Aa;Ay;Bn;Eg;Ka;CBNZW	R2, bo;Df;JMP	bp;bo:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Eg;bp:;CBNZW	R6, bl;Gt;bq:;Kx;CMPW	$90, R6;BGT	c9;SUB	$33, R6, R6;Py;CMP	$30, R6;BHI	b3;MOVD $·Fn373_jt2484(SB), R2;BiH;Bd6;AhO;WORD $0xD28CF51B;WORD $0xF2A55E3B;WORD $0xF2C319DB;JMP c4;WORD $0xD2914D1B;WORD $0xF2B0BFDB;WORD $0xF2C8BBBB;JMP b3;WORD $0xD28A1C3B;WORD $0xF2A7F75B;WORD $0xF2D919DB;JMP c8;WORD $0xD29FFDFB;WORD $0xF2A871FB;WORD $0xF2CCF9DB;JMP ca;WORD $0xD29812DB;WORD $0xF2A6B21B;WORD $0xF2CDD9DB;JMP c5;WORD $0xD289E67B;WORD $0xF2A74FDB;WORD $0xF2D2B9DB;JMP c6;WORD $0xD292A55B;WORD $0xF2A5B5DB;WORD $0xF2C3BAFB;JMP br;br:;Fg;Ej;Au;Bb;Kh;Ed;BHS	d7;Ck;Ap;Fj;Ct;BNE	d6;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;AcX;BEQ	bx;Abs;AeN;JMP	c7;bs:;Kk;Cc;bt:;Mg;TBZ	$63, R1, bu;Aao;Al;Aj;Ak;Ly;Ij;Bi;Aa;bu:;Dv;Do;Ou;Cl;Ff;Ed;BHS	cy;Ec;Ap;Cj;Cf;BNE	cx;Ai;Am;Ci;Ah;Aa;Ay;Bn;Eg;Kx;CBZW	R6, bv;Ak4;BNE	bs;bv:;Eh;Lg;bw:;Sz;bx:;Mg;TBZ	$63, R1, by;Aao;Al;Aj;Ak;Ly;Ij;Bi;Aa;by:;Dv;Do;Ou;Cl;Ff;Ed;BHS	d5;Ec;Ap;Cj;Cf;BNE	d4;Ai;Am;Ci;Ah;Aa;Ay;Bn;Zq;bz:;En;c0:;Yn;AvU;Ab0;Al;Aj;Ak;Pf;Bi;Aa;c1:;Ij;Dc;AcX;Afd;Dv;Do;Ou;Cl;Ff;Ed;BHS	d3;Ec;Ap;Cj;Cf;BNE	d2;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;Abs;Zh;JMP	c3;c2:;CBNZW	R5, bw;JMP	cz;c3:;Dv;Do;Co;Cl;Ff;Ed;BHS	d1;Ec;Ap;Cj;Cf;BEQ	bg;JMP	d0;c4:;Fg;Ej;Au;Bb;It;Di;BHS	dd;Ck;Ap;Fj;Ct;BNE	dc;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$61, R4;Alu;Hc;Gt;Qx;En;Jy;Hi;c5:;Fg;Ej;Au;Bb;It;Di;BHS	db;Ck;Ap;Fj;Ct;BNE	da;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$43, R4;Ac3;Hc;Gt;Qx;En;Jy;Hi;c6:;Fg;Ej;Au;Bb;It;Di;BHS	d9;Ck;Ap;Fj;Ct;BNE	d8;Ai;Am;Ci;Ah;Aa;Ay;Eg;Ajc;Bx;CMPW	$45, R4;Ac3;Hc;Gt;Qx;En;Jy;Hi;c7:;Hc;Eb;En;Df;Gt;Hi;c8:;Hc;Df;Hi;c9:;SUB	$91, R6, R7;Abq;BGT	cb;ApA;ca:;Hc;AeB;Ao;Fz;AcS;Df;Hi;cb:;Wo;BEQ	cc;CMPW	$4, R7;Rt;Zk;BNE	cd;cc:;Hc;Df;Hi;cd:;SUB	$123, R6, R7;Ayi;Hc;AaX;Ao;Fz;AcS;Df;Hi;ce:;Kp;BNE	cf;Hc;Df;Hi;cf:;CMPW	$105, R6;Mw;Fg;Ej;Au;Bb;Kh;Ed;BHS	cw;Ck;Ap;Fj;Ct;BNE	cv;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;Bx;Ayw;Gn;Dv;Do;Co;Cl;Ff;Ed;BHS	cu;Ec;Ap;Cj;Cf;BNE	ct;Ai;Am;Ci;Ah;Aa;Ay;Ij;Dc;AfG;Pb;BLS	cg;AfH;Pb;Abw;JMP	ch;cg:;Ag4;BdS;AxE;Ao;Fz;AvW;BiM;AxD;Ao;Fz;Ao;Aht;Afy;AeF;ch:;Bx;CBZW	R5, ci;BaA;JMP	cl;ci:;Hc;Eb;En;Df;Gt;Hi;cj:;Ci;Bo;Cp;ck:;Kk;Bd;Ij;cl:;AuG;Jc;TBZ	$63, R5, cm;Aao;Bd;Al;Aj;Ak;Rk;Ly;Ij;Fn;Aa;cm:;Atd;BdU;Apc;Aw;Az5;Aqh;BNE	cq;Fg;Ej;Ce;Cu;Zt;Ed;BHS	cs;Hf;Ap;Fs;Dn;BNE	cr;Ai;Am;Ci;Ah;Aa;Ay;Bn;AaF;Ov;Apy;Xb;Atc;AfG;Pb;BLS	cn;AfH;Pb;Abw;Afv;cn:;Ag4;BjJ;AsS;Apb;Ao;Fz;AvD;Acz;Ao;Fz;Ao;Aht;Afy;AeF;co:;CBZW	R5, cp;Ci;Av;Cp;cp:;Xo;Df;Gt;Hc;Hi;cq:;Ci;Bd;Cp;cr:;Ae;Bd;Ad;Ac;cs:;Ab;ct:;Ae;Ad;Ac;cu:;Ab;cv:;Ae;Av;Ad;Ac;cw:;Ab;cx:;Ae;Ad;Ac;cy:;Ab;cz:;Ix;Gt;Lg;d0:;Ae;Ad;Ac;d1:;Ab;d2:;Ae;Ad;Ac;d3:;Ab;d4:;Ae;Ad;Ac;d5:;Ab;d6:;Ae;Av;Ad;Ac;d7:;Ab;d8:;Ae;Av;Ad;Ac;d9:;Ab;da:;Ae;Av;Ad;Ac;db:;Ab;dc:;Ae;Av;Ad;Ac;dd:;Ab;de:;Ae;Av;Ad;Ac;df:;Ab;dg:;Ad;Ac;dh:;Ab;di:;Bf;Ad;Ac;dj:;Ab;dk:;BbZ;Ad;Ac;dl:;Ab;Fa

TEXT ·Fn379(SB), $288-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Ys;Ao;AmH;MOVH	ZR, (R5)(R6);AaN;MOVD	R7, 240(RSP);MOVD	$-4294967296, R8;MOVD	R8, (R5)(R7);ADD	$12, R1, R8;Ax;BdB;On;CBNZW	R9, a1;Awr;Be;AkD;Az;Aaw;Ajh;Ew;a1:;SUB	$8, R9, R6;Ao;Aq8;AaJ;Ud;Hj;AqD;Au;Bb;SUB	R5, R9, R1;An2;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Cr;Fp;ADD	$20, R5, R6;Ao;Fh;Rq;Adq;Rq;Id;Ha;Po;a2:;Au7;ADD	R9, R9, R3;Av6;MOVW	R6, 68(RSP);Au;Bb;Afr;Bj4;AhH;Aq3;Azt;MOVW	R3, 164(RSP);ADD	R3, R3, R3;ADD	$16, R3, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;AkY;Jm;Ji;Gl;MOVW	164(RSP), R7;Df;Gc;a3:;Qe;Ao;MOVW	164(RSP), R7;Aha;Tw;Td;Ua;a4:;Gm;ADD	$20, R8, R9;Be;MOVD	R9, 224(RSP);An4;Arx;AaK;ADD	$16, R8, R10;Az;BbX;MOVW	68(RSP), R11;Bhj;Vs;ADD	R11<<1, R6, R6;Ao;MOVD	$114, R11;MOVH	R11, (R4)(R6);ADD	$24, R8, R6;Ao;Asy;MOVW	(R4)(R6), R11;CBNZW	R11, a5;ADD	$32, R8, R11;Ca;ADD	$28, R8, R12;Bk;Ati;BeS;Mk;a5:;SUB	$8, R11, R6;Ao;MOVD	(R4)(R6), R4;MOVW	R4, R6;AND	$31, R6, R6;Kv;LSL	R6, R7, R6;Ce;Jk;SUB	R6, R11, R1;MOVW	R6, R5;LSR	$5, R4, R6;Py;Ao9;Ae;Bv;Af;An;Bp;Fy;Aa;Cr;Fp;ADD	$32, R5, R6;Ao;Fh;Rq;Aaf;Rq;Ds;Ll;Xv;AdK;a6:;BhV;ADD	R11, R11, R6;ADD	$1, R4, R7;Avc;Ce;Jk;CMPW	R7, R6;CSINC	HI, R6, R4, R4;CMPW	$8, R4;Aq4;CSEL	HI, R4, R5, R4;MOVW	R4, 156(RSP);ADD	R4, R4, R4;ADD	$16, R4, R1;Ae;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, a7;Jm;Ji;Gl;Vr;Df;Dd;a7:;Qe;Ao;Vr;Aha;Tw;Td;Ua;a8:;Gm;ADD	$32, R8, R9;Be;An4;Sm;AaK;ADD	$28, R8, R10;Az;AjZ;Bhj;MOVW	160(RSP), R12;ADD	R12<<1, R6, R6;Ao;MOVD	$-1, R12;MOVH	R12, (R4)(R6);Nu;CBZW	R0, a9;Qa;MOVWU	R6, R12;Agr;Uv;Bd7;ADD	$2, R6, R12;Bk;Agr;ADD	$2, R8, R13;Cb;Bd7;ADD	$4, R6, R12;Bk;Agr;ADD	$4, R8, R13;Cb;Bd7;ADD	$6, R6, R12;Bk;Agr;ADD	$6, R8, R8;Ax;MOVH	R12, (R4)(R8);Aw1;Ax;Am1;MOVD	248(RSP), R12;MOVH	R8, (R4)(R12);CMPW	$11, R0;BLO	a9;MOVD	R9, 248(RSP);MOVD	R10, 240(RSP);Fd;Pj;Ait;AbS;Sb;a9:;Jk;Bt;aa:;AkI;Asv;Ev;ab:;MOVW	R11, 152(RSP);Aen;Nw;TBZ	$63, R1, ac;Bc3;Ae;Al;Aj;Ak;Bc;Ux;Qa;Sm;Rn;Aiw;Aiv;MOVW	152(RSP), R11;Pj;Ait;AbS;Bi;Nu;ac:;MOVW	(R4)(R12), R5;ADD	$1, R5, R15;MOVW	(R4)(R13), R16;MOVW	(R4)(R14), R17;Azc;AcH;ADD	R16, R16, R16;Azc;CSINC	HI, R16, R5, R16;CMPW	$8, R16;AlP;BjT;MOVW	R16, 144(RSP);ADD	R16, R16, R20;CBZW	R17, ai;CBZW	R20, ah;BhC;AuY;SUB	$8, R17, R5;As;MOVD	(R4)(R5), R2;MOVW	R2, R5;Ud;Us;LSL	R5, R11, R5;MOVW	R5, R15;MOVD	R15, 200(RSP);SBFIZ	$1, R16, $31, R21;ADD	R15, R21, R21;AwF;LSR	$5, R2, R23;MOVD	R23, 192(RSP);MOVW	R23, R24;ADD	R15, R24, R24;MOVD	R24, 184(RSP);ADD	$4, R24, R25;SUB	R5, R17, R26;MOVW	R26, 128(RSP);Kq;MOVD	$-1, R30;CSEL	LO, R30, R22, R22;Azk;CSEL	HI, R22, R5, R22;CMPW	R25, R5;CSEL	LO, R25, R5, R5;CMPW	$32768, R5;BLS	ad;MOVD	$65539, R25;ADD	R25, R5, R5;BlI;Ce;ADD	R25, R22, R22;UBFX	$16, R22, $16, R22;SUB	$1, R22, R22;ApE;AoJ;MOVD	$64, R25;SUB	R5, R25, R5;As;Aaa;LSL	R5, R24, R5;CLZW	R22, R22;ADD	$32, R22, R22;SUB	R22, R25, R22;Dt;LSL	R22, R24, R22;Azk;AeJ;Iq;ad:;SUB	$1, R22, R22;CLZW	R22, R22;ADD	$32, R22, R22;CMPW	$32, R22;Aa5;Ce;MOVD	$64, R25;SUB	R22, R25, R22;Dt;Aaa;LSL	R22, R24, R22;ApE;AoJ;SUB	R5, R25, R5;As;LSL	R5, R24, R5;Azk;Pa;ae:;MOVW	R26, R5;ADD	R15, R5, R5;Lv;af:;Asb;Vz;Fc;Ae;AdF;Af;An;Gp;Bq;Bc;Br;By;Apu;Jm;Ji;Gl;Bu;Is;ag:;Ro;Adn;Ox;Asx;Al2;Ad8;Lt;Abv;CBZW	R7, b4;MOVD	R4, 272(RSP);Bh7;Fd;Km;Lf;ah:;Aer;Bcz;Ae;AbY;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Is;ai:;MOVW	R5, 148(RSP);Bhx;Vz;Fc;ADD	$16, R20, R1;Ae;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, aj;Jm;Ji;Gl;AaA;Df;My;aj:;Qe;Ao;AaA;Aha;Tw;Td;Ua;ak:;Bf7;Bf8;AtH;Wr;al:;MOVW	R15, (R4)(R12);ADD	R8, R6, R15;ADD	$10, R15, R16;Da;Bk1;ADD	R5<<1, R17, R5;As;MOVH	R16, (R4)(R5);ADD	$1, R11, R5;MOVW	(R4)(R9), R16;Be2;CMPW	R5, R16;BHS	av;MOVW	R15, 124(RSP);ADD	R16, R16, R16;CMPW	R5, R16;CSINC	HI, R16, R11, R16;CMPW	$8, R16;AlP;BjT;MOVW	R16, 136(RSP);ADD	R16, R16, R20;CBZW	R17, ar;CBZW	R20, aq;MOVW	R17, 104(RSP);MOVW	R20, 112(RSP);SUB	$8, R17, R5;As;MOVD	(R4)(R5), R2;MOVW	R2, R5;Ud;Us;LSL	R5, R11, R5;MOVW	R5, R21;MOVD	R21, 200(RSP);SBFIZ	$1, R16, $31, R22;ADD	R21, R22, R22;AkH;LSR	$5, R2, R24;BcN;BhK;ADD	R21, R25, R25;BcO;AwG;SUB	R5, R17, R30;MOVW	R30, 132(RSP);Aqc;Ur;Azx;Azl;CSEL	HI, R23, R5, R23;CMPW	R26, R5;CSEL	LO, R26, R5, R5;CMPW	$32768, R5;BLS	am;BaP;ADD	R26, R5, R5;BlI;Ce;Axu;BjH;Akn;ApE;AoJ;Ah9;SUB	R5, R26, R5;As;Zz;LSL	R5, R17, R5;Ahy;Ahl;Akw;Fk;AqC;Azl;AcE;Hy;am:;Akn;Ahy;Ahl;AyI;Oy;Ce;Ah9;Akw;Fk;Zz;AqC;ApE;AoJ;SUB	R5, R26, R5;As;LSL	R5, R17, R5;Azl;Uh;an:;MOVW	R30, R5;ADD	R21, R5, R5;Ii;ao:;MOVD	R2, 168(RSP);Vz;Fc;Ae;AbZ;Af;An;Gp;Bq;Bc;Br;By;Ax7;Jm;Ji;Gl;Bu;Le;ap:;Ro;Adn;Ox;Asx;Al2;Anq;Lt;Abv;CBZW	R7, ax;MOVD	R4, 264(RSP);MOVW	R7, 120(RSP);Fd;Ad3;Hz;aq:;Aer;Bcz;Ae;AbY;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Le;ar:;AnW;MOVW	R5, 96(RSP);Vz;Fc;ADD	$16, R20, R1;Ae;Kw;Af;An;Gp;Bq;Bc;Br;By;Ax8;Jm;Ji;Gl;AjA;Df;Js;as:;Qe;Ao;AjA;Aha;Tw;Td;Ua;at:;Tp;Pv;au:;Bbn;An3;Sm;AaK;Rn;Aiw;Aiv;Pj;Ait;AbS;Md;Xn;Bdt;Nu;Qa;Mc;Ev;Bl;av:;MOVW	R5, (R4)(R10);ADD	$12, R15, R15;Cw;Bem;ADD	R11<<1, R17, R11;Ca;MOVH	R15, (R4)(R11);ADD	$14, R8, R11;Ay3;BHI	aa;Ev;Ig;aw:;Ary;Vl;Ahf;AjA;Eu;Xr;Ke;ax:;Fx;Fc;Ae;At6;Ain;Adi;Af;An;Bp;Fy;Aa;Cr;Ki;Nu;MOVD	168(RSP), R2;Bc;Qa;Sm;Rn;Aiw;Aiv;Us;Pj;Ait;AbS;Md;Bf0;Zz;AlP;Ur;Aiq;ay:;SUB	$8, R5, R20;Dy;AND	$31, R2, R21;UBFIZ	$1, R16, $31, R22;ORR	R22<<5, R21, R21;MOVD	R21, (R4)(R20);Ee;Ev;Le;az:;Nl;Ev;b0:;Nw;TBZ	$63, R1, b1;Vu;Ae;Al;Aj;Ak;Bc;Amc;Al5;AgM;Hu;Ad3;Bi;b1:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	az;Ev;Lu;b2:;Ait;MOVW	R7, (R4)(R13);AbS;MOVW	R6, (R4)(R14);Sm;Rn;Aiw;Aiv;Pj;AiP;AiH;Bdt;Bd;Qa;Fn;Nu;Jq;b3:;Al9;Vl;Aiv;MOVW	(R4)(R10), R1;ADD	$1, R9, R2;AaA;Eu;Xr;Wr;b4:;Fx;Fc;Ae;At2;Ain;Ail;Af;An;Bp;Fy;Aa;Cr;Ki;Nu;Adk;Bc;Qa;Sm;Rn;Aiw;Aiv;Us;Pj;Ait;AbS;MOVW	144(RSP), R16;AlP;Aaa;MOVD	$-1, R30;Aiq;b5:;SUB	$8, R5, R15;Cw;AND	$31, R2, R17;UBFIZ	$1, R16, $31, R20;ORR	R20<<5, R17, R17;MOVD	R17, (R4)(R15);Ee;Ev;Is;b6:;Nl;Ev;b7:;Nw;TBZ	$63, R1, b8;Aem;Ae;Al;Aj;Ak;Bc;Amd;Al5;Any;Tq;Km;Bi;b8:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	b6;Ev;Mm

TEXT ·Fn387(SB), $160-20
Dl;Dj;Dm;Dw;Dx;Yp;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;Aoh;Hb;SUB	$65536, R6, R7;CMPW	$1048576, R7;Abd;MOVD	$65280, R7;Bju;CMPW	$254, R7;Abd;SUB	$57344, R6, R7;MOVD	$7935, R8;Lt;Abd;SUB	$160, R6, R7;MOVD	$55136, R8;Lt;Abd;CMPW	$133, R6;Ue;SUB	$33, R6, R7;CMPW	$93, R7;BHI	a5;a1:;MOVD	R5, 128(RSP);ADD	$42, R1, R7;Aw;AiY;MOVHU	(R4)(R7), R8;Ayj;Ch;Bh;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn405(SB);Bq;Bc;Br;By;AkY;Sj;MOVHU	(R4)(R7), R8;Ard;MOVW	(R4)(R9), R6;Ae;Ag;Aq;Gk;AmU;a2:;ADD	$44, R1, R9;Be;Au8;AkA;MOVH	R6, (R4)(R7);AaX;Ao;Pr;Ch;Bh;AzG;Abo;AeP;Er;Ap;Fj;Ct;Wh;AmR;Ab3;Ai;Bl;Ar;Ah;Aa;Ay;Bn;Fp;AoV;Ao;Xy;Awy;Ax;Bh4;Am;Ahg;Aw;Nr;Au;Bb;AbG;Lr;Abc;Ck;Ap;Hl;Ct;Abk;Bds;AsH;MOVD	R7, 80(RSP);Bz;Bw;Aa;Dq;Dx;Xc;Acb;Ig;a3:;Ag;Yr;Cd;BeX;Hx;Oz;Bu;Mk;a4:;Co;BhZ;ADD	$36, R1, R2;Cd;MOVHU	(R4)(R2), R2;Aog;MOVH	R2, (R4)(R6);ADD	$28, R1, R2;Cd;BeX;Co;BhZ;MOVD	$110, R0;If;a5:;Eq;Ds;Bu;a6:;Jk;Nv;Bt;a7:;Aq;Ow;Cd;MOVH	R0, (R4)(R2);ADD	$38, R1, R2;Cd;MOVHU	(R4)(R2), R2;ADD	$2, R1, R1;Bj;MOVH	R2, (R4)(R1);Cz;Mk;a8:;Cq;Gy;a9:;Ako;TBZ	$63, R1, aa;MOVD	R2, 136(RSP);An0;Al;Aj;Ak;MOVD	136(RSP), R2;Xc;Aco;Bi;Aa;aa:;SUB	$65536, R5, R3;CMPW	$1048576, R3;AeZ;MOVD	$65280, R3;SUB	R3, R5, R3;CMPW	$254, R3;AeZ;SUB	$57344, R5, R3;MOVD	$7935, R6;Afr;AeZ;SUB	$160, R5, R3;MOVD	$55136, R6;Afr;AeZ;AyA;AeH;SUB	$33, R5, R3;CMPW	$93, R3;BLS	ac;Bv;Ih;ab:;Gh;Cq;ac:;Fu;Bjw;Au7;MOVD	R2, 144(RSP);Al;Aj;Ak;MOVD	144(RSP), R2;Xc;Yg;Bi;Aa;ad:;Aif;MOVW	R5, (R2)(R3);Nb;MOVHU	(R2)(R5), R6;AaS;Bec;Fg;As6;Aol;Agl;Bkk;ApM;AcJ;ADD	R7<<4, R8, R7;Afw;Cj;CMP	R1, R7;Zd;Ai;Am;Ar;Ah;Aa;Ay;Xc;Dc;SUB	$65536, R5, R6;Fh;CMPW	$1048576, R6;Wc;Gh;Cq;Eo;ae:;MOVD	$65280, R6;SUB	R6, R5, R6;CMPW	$254, R6;BHS	af;Gh;Cq;Eo;af:;SUB	$57344, R5, R6;MOVD	$7935, R8;CMPW	R8, R6;Yy;Gh;Cq;Eo;ag:;SUB	$160, R5, R6;MOVD	$55136, R8;CMPW	R8, R6;Aa9;Gh;Cq;Eo;ah:;AyA;Wg;Gh;Cq;Eo;ai:;SUB	$33, R5, R6;CMPW	$94, R6;BLO	ab;Fw;Kx;MOVD	88(RSP), R8;MOVW	R6, (R3)(R8);BbP;Ej;Jd;Fo;Bki;Lr;BHS	as;Lo;Ap;Gz;Cf;Abi;Bz;Am;Bw;Aa;Dq;Ki;Pf;Vi;aj:;Alb;Yx;Ry;Yx;Hy;ak:;Bo;Cq;Bv;al:;Fu;TBZ	$63, R1, am;MOVW	R5, 68(RSP);MOVD	R2, 144(RSP);Al;Aj;Ak;MOVD	144(RSP), R2;Pf;Acn;Bi;Aa;am:;Ij;MOVW	R5, (R2)(R4);Nb;MOVHU	(R2)(R5), R6;AaS;Bec;Fg;As6;Aol;Agl;Bkk;ApM;BHS	aq;ADD	R7<<4, R8, R7;Afw;Cj;CMP	R1, R7;Zc;Ai;Am;Ar;Ah;Aa;Ay;Xc;Dc;Bx;Ry;Ae6;Bo;Cq;Bv;Jq;an:;Alb;BEQ	ak;Dd;ao:;AbW;MOVHU	(R2)(R6), R6;La;Aoj;MOVH	R6, (R2)(R8);Ds;Pn;MOVD	$24, R0;Ev;Gh;If;ap:;Jl;Ad;Ac;aq:;Ab;ar:;Ae;Ad;Ac;as:;Ab;at:;Jl;Ad;Ac;au:;Ab;av:;Ae;Av;Ad;Ac;aw:;Ab;ax:;Ae;Av;Ad;Ac;ay:;Ab;Fa

TEXT ·Fn392(SB), $128-20
Dl;Dj;Dm;Dw;Dx;Yp;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;Aoh;Hb;AoW;Aw;AaK;ADD	$42, R1, R6;Ao;Ben;Hp;MOVH	R8, (R4)(R6);Ahn;Ax;AgB;Ch;Bh;Alw;AcV;BHS	be;Er;Ap;Fj;Ct;Ae9;Oh;Ai0;AsA;MOVD	R8, 80(RSP);Ai;Bl;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$84, R5;BNE	a6;Fw;MOVD	$84, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;AeS;Ec;Ap;Cj;Cf;Ae8;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$65, R5;Ue;Ib;In;Ih;a1:;Fw;MOVD	$65, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;BHS	ba;Ec;Ap;Cj;Cf;Wi;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$71, R5;BEQ	a2;Ib;In;Ih;a2:;Fw;MOVD	$71, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;BHS	b8;Ec;Ap;Cj;Cf;AcP;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Aoq;Fh;CMPW	$23, R6;BLS	a3;Ib;Gc;a3:;Py;Ib;LSL	R6, R8, R6;MOVD	$8388627, R9;TSTW	R9, R6;Ae1;a4:;Aye;a5:;Gv;AoU;As;Nq;Aww;Ao;Au5;Am;Aey;As;Do;BiX;Cu;Ku;Di;AeR;Hf;Ap;Qy;Dn;Ui;Bz;Bw;Ba;Cn;Cy;AfK;Ld;a6:;CMPW	$89, R5;BEQ	a7;Ib;In;Ih;a7:;Fw;MOVD	$89, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;BHS	b4;Ec;Ap;Cj;Cf;Mw;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$65, R5;BEQ	a8;Ib;In;Ih;a8:;Fw;MOVD	$65, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;AcL;Ec;Ap;Cj;Cf;Abm;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$77, R5;BEQ	a9;Ib;In;Ih;a9:;Fw;MOVD	$77, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;AeQ;Ec;Ap;Cj;Cf;Zf;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Bx;CMPW	$76, R5;Wa;Ib;In;Ih;aa:;Fw;MOVD	$76, R7;Ael;Sy;Agq;Hp;Ab9;Aaj;Ol;Co;Cl;Wu;Lr;AeP;Ec;Ap;Cj;Cf;Wh;Ai;Am;Ar;Ah;Aa;Ay;Ht;Dc;Aoq;Fh;CMPW	$23, R6;BLS	ab;Ib;Eo;ab:;Py;Ib;LSL	R6, R8, R6;MOVD	$8388627, R9;TSTW	R9, R6;Ru;ac:;Aye;ad:;Gv;AoU;As;Nq;Aww;Ao;Au5;Am;Aey;As;Do;BiX;Cu;Ku;Di;Aa9;Hf;Ap;Qy;Dn;Ug;Bz;Bw;Ba;Cn;Cy;Cz;ae:;Am;Fv;Bj;MOVH	R0, (R3)(R1);Ag;ADD	$36, R1, R5;As;Nq;Bj;Aj3;Cz;af:;Gf;Nv;Bt;ag:;Ae;Bd;Ad;Ac;ah:;Ab;ai:;Ai;Am;Ar;Ah;Aa;Ay;Fh;Ht;Dc;Ib;aj:;Akp;TBZ	$63, R1, ak;An0;AdH;Al;Aj;Ak;Aif;Ht;Aco;Ib;Bi;Aa;ak:;AbW;MOVH	(R3)(R6), R7;SUB	$65536, R5, R9;Vd;CMPW	$1048576, R9;AcH;MOVD	$65280, R9;BaQ;AqZ;Hy;al:;MOVD	$65280, R9;SUB	R9, R5, R11;CMPW	$254, R11;BHS	am;BaQ;AqZ;Hy;am:;SUB	$57344, R5, R11;BaQ;CMPW	R12, R11;Yz;AqZ;Hy;an:;SUB	$160, R5, R11;AqZ;Ay7;BLO	ao;AyA;Oy;SUB	$33, R5, R11;CMPW	$93, R11;BHI	ap;ao:;Uz;BhX;ADD	$1, R10, R5;MOVH	R5, (R3)(R6);ArU;Do;BiP;ArW;Bj8;Wk;Abc;ADD	R3<<4, R10, R3;Ap;Cj;Cf;Wb;Mz;ap:;Afk;BGE	aq;Et;Bu;Ix;Iq;aq:;SUB	$9, R5, R4;CMPW	$23, R4;BHI	ar;Act;LSL	R4, R8, R4;MOVD	$8388627, R6;TSTW	R6, R4;Abj;ar:;CBZW	R5, as;Et;Bu;Ix;Iq;as:;Gv;ADD	$38, R4, R5;As;Bef;AoU;As;MOVHU	(R3)(R5), R5;Aww;Ao;MOVH	R5, (R3)(R6);Jo;ADD	$12, R5, R6;Ao;Ej;Ou;Cl;Ff;Ed;AcJ;Ec;Ap;Gz;Cf;Zd;Bz;Bd;Bw;Ba;Cn;Cy;MOVD	$6, R0;Ld;at:;Ae;Ad;Ac;au:;Ab;av:;Ae;Ad;Ac;aw:;Ab;ax:;Ae;Ad;Ac;ay:;Ab;az:;Ae;Ad;Ac;b0:;Ab;b1:;Ae;Ad;Ac;b2:;Ab;b3:;Ae;Ad;Ac;b4:;Ab;b5:;Ae;Bd;Ad;Ac;b6:;Ab;b7:;Ae;Ad;Ac;b8:;Ab;b9:;Ae;Ad;Ac;ba:;Ab;bb:;Ae;Ad;Ac;bc:;Ab;bd:;Ae;Av;Ad;Ac;be:;Ab;Fa

TEXT ·Fn396(SB), $128-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Ot;Ab3;Rd;CMPW	$91, R7;BLE	a2;SUB	$92, R7, R8;CMPW	$28, R8;AeO;MOVW	R8, R9;Ada;LSL	R9, R10, R9;MOVD	$88344169, R10;TSTW	R10, R9;Ae1;CMPW	$25, R8;We;AoW;Aw;MOVD	$117, R8;An6;AwK;Ax;Beq;Mv;Bej;AaZ;Be;Aav;Au;Bb;Uq;Lq;BHS	az;Ea;Cx;Fs;Ek;AcO;Ai0;AsH;BdM;Ai;Bl;Ar;Ah;Aa;Ay;Bn;Cm;Js;a1:;CMPW	$28, R8;Mh;AoW;Aw;MOVD	$120, R8;An6;AwK;Ax;Beq;Mv;Bej;AaZ;Be;Aav;Au;Bb;Uq;Lq;Abb;Ea;Cx;Fs;Ek;Abh;Ai0;AsH;BdM;Ai;Bl;Ar;Ah;Aa;Ay;Bn;Eh;Jq;a2:;CMPW	$75, R7;BLE	a4;SUB	$76, R7, R8;Ak8;BLE	a3;Ale;AcB;AhI;Mh;AoW;Aw;MOVD	$85, R8;An6;AwK;Ax;Beq;Mv;Bej;AaZ;Be;Aav;Au;Bb;Uq;Lq;Aba;Ea;Cx;Fs;Ek;Wg;Ai0;AsH;BdM;Ai;Bl;Ar;Ah;Aa;Ay;Bn;Cm;Ip;a3:;CBZW	R8, a5;AcB;Sb;a4:;SUB	$32, R7, R6;CBZW	R6, a5;Hx;AcC;AhG;AcB;SUB	$47, R7, R6;AhG;BLO	a5;Wq;Mh;a5:;ADD	$44, R1, R6;Ao;MOVW	R7, (R5)(R6);ADD	$42, R1, R6;Ao;MOVHU	(R5)(R6), R7;Ko;MOVH	R7, (R5)(R6);AaX;Ao;AgF;Au;Bb;It;Hw;BHS	aa;Ea;Cx;Fs;Ek;Za;Ai;Bl;Ar;Ah;Aa;Ay;Bn;a6:;Fp;AoV;Ao;AdU;Awx;Aw;Aj6;Am;Qd;Ao;Ej;Au;Bb;It;Di;BHS	a8;Ck;Ap;Hl;Ct;Abe;MOVD	R7, 104(RSP);Bz;Bw;Ba;Cn;Cy;Jo;Acx;As;Vw;MOVH	R6, (R3)(R5);Dv;Nq;Pz;Ao;Au5;Gf;Cz;Dg;Bt;a7:;Ae;Av;Ad;Ac;a8:;Ab;a9:;Bf;Bd;Ad;Ac;aa:;Ab;ab:;Bb;Bu;Dg;Bt;ac:;ADD	$1, R3, R1;En;Gk;ad:;Bg8;Au;Bjz;AdH;Av;Al;Aj;Ak;AjR;Aif;Cs;Aa;ae:;Dv;Kx;Akt;Ak5;BLO	af;Bjr;Ap1;BLO	af;Bjj;Zk;AeO;af:;Uz;Aj6;AbW;Bel;Hp;Beh;Aaj;Ol;Au;Bb;AbG;Lr;Aa9;Ck;Ap;Fj;Ct;Ug;Ai;Am;Ar;Ah;BgO;MOVHU	R3, R4;Aa;Du;Bx;CMPW	$7, R4;AeZ;Gk;En;Mk;ag:;Ae;Av;Ad;Ac;ah:;Ab;ai:;Bf;Bd;Ad;Ac;aj:;Ab;ak:;Cm;al:;MOVW	R1, 68(RSP);Au;TBZ	$63, R4, am;AdH;Av;Al;Aj;Ak;BgG;Aif;Cs;Aa;am:;Dv;Kx;Akt;Ak5;BLO	an;Bjr;Ap1;BLO	an;Bjj;Zk;AeO;an:;Uz;Aj6;AbW;Bel;Hp;Beh;Aaj;Ol;Au;Bb;AbG;Lr;Wd;Ck;Ap;Fj;Ct;Uh;Ai;Am;Ar;Ah;Aa;Ay;Bn;BgG;CBNZW	R1, ak;Mk;ao:;Ae;Av;Ad;Ac;ap:;Ab;aq:;Bf;Bd;Ad;Ac;ar:;Ab;as:;ADD	$1, R3, R1;En;Gk;at:;Bg7;Au;TBZ	$63, R4, au;AdH;Av;Al;Aj;Ak;Pu;Aif;Cs;Aa;au:;Dv;Kx;Akt;Ak5;BLO	av;Bjr;Ap1;BLO	av;Bjj;Zk;AeO;av:;Uz;Aj6;AbW;Bel;Hp;Beh;Aaj;Ol;Au;Bb;AbG;Lr;AcK;Ck;Ap;Fj;Ct;Abl;Ai;Am;Ar;Ah;MOVW	72(RSP), R3;MOVHU	R3, R4;Aa;Du;Bx;CMPW	$3, R4;BLO	as;Gk;En;Mk;aw:;Ae;Av;Ad;Ac;ax:;Ab;ay:;Bf;Bd;Ad;Ac;az:;Ab;Fa

TEXT ·Fn397(SB), $320-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Ot;Rd;AhF;Ue;CMPW	$62, R7;AcN;a1:;ADD	$44, R1, R8;Ax;MOVW	R7, (R5)(R8);ADD	$42, R1, R7;Aw;MOVHU	(R5)(R7), R9;Mv;Bei;AaZ;Be;Aav;Au;Bb;Uq;Lq;BHS	ca;Ea;Cx;Fs;Ek;BNE	c9;AmJ;BdC;AsB;MOVD	R9, 248(RSP);Ai;Bl;Ar;Ah;Aa;Ay;Gv;ADD	$24, R4, R5;As;MOVD	R5, 240(RSP);Kx;ADD	$28, R4, R7;Aw;MOVD	R7, 232(RSP);Vj;ADD	R8<<1, R6, R6;SUB	$2, R6, R6;Ao;ArE;BeO;SUB	$49, R9, R10;MOVD	168(R0), R11;MOVHU	(R3)(R6), R6;MOVH	R6, 70(RSP);AyW;BLS	a4;SUB	$43, R9, R10;CBZW	R10, a2;Afk;BNE	a3;a2:;MOVD	264(RSP), R10;MOVW	R9, (R3)(R10);Oe;MOVHU	(R3)(R9), R12;AaR;MOVH	R12, (R3)(R9);MOVD	248(RSP), R12;Ata;Aes;AiJ;Bka;CMP	R13, R3;BHS	c8;Ao8;Ap;Cj;Cf;BNE	c7;Ai;Am;Ar;Ah;Aa;Ay;Amd;Dc;SUB	$49, R5, R6;Fh;Afo;BLS	a6;Gv;Bez;ArE;Vc;AqP;MOVD	R7, R11;Uw;Arx;Dd;a3:;AqP;Dd;a4:;MOVD	264(RSP), R12;MOVW	R9, (R3)(R12);Oe;MOVHU	(R3)(R9), R13;Aor;MOVH	R13, (R3)(R9);Bbm;MOVW	(R3)(R13), R3;Aes;AiJ;LDP	40(R0), (R11, R14);CMP	R14, R3;BHS	c6;Ao8;Ap;Cj;Cf;BNE	c5;MOVW	R10, 172(RSP);Ai;Am;Ar;Ah;Aa;Ay;Amd;Dc;Bx;SUB	$43, R5, R7;CBZW	R7, a5;Abq;Abe;a5:;In;Pt;a6:;Adv;MOVW	R5, (R3)(R8);ArC;MOVHU	(R3)(R5), R9;Mv;MOVH	R9, (R3)(R5);Aiw;Agv;Jd;Fo;LDP	40(R0), (R7, R10);AcT;BHS	c4;Lo;Ap;Cj;Cf;Afe;Bh1;Ai;Am;Ar;Ah;Aa;Ay;Bx;Amd;Dc;Gv;Arx;ArE;Vc;AtZ;Agi;Uw;Bez;Dd;a7:;Gv;Arx;ArE;Vc;MOVW	172(RSP), R1;Agi;Uw;Bez;a8:;SUB	$9, R9, R10;CMPW	$23, R10;BHI	a9;MOVW	R10, R10;Wx;LSL	R10, R12, R10;MOVD	$8388627, R12;TSTW	R12, R10;Mh;a9:;CBZW	R9, ab;Agc;aa:;Bb;Bu;Dg;Bt;ab:;ADD	$40, R4, R9;Be;Atg;ADD	$36, R4, R12;Bk;MOVW	R10, (R3)(R12);Mu;ADD	$12, R10, R13;Cb;MOVW	(R3)(R13), R3;Aes;AiJ;Bka;CMP	R13, R3;BHS	c2;Ao8;Ap;MOVD	Ty2(SB), R11;Wk;BNE	c1;MOVD	R9, 224(RSP);Bb8;Aj0;Bz;Qv;Bw;Ie;MOVHU	R2, R3;MOVHU	70(RSP), R4;Aa;Du;Bx;MOVD	$65535, R7;CMPW	R7, R3;Ae2;MOVW	R4, 128(RSP);Qi;ac:;ADD	R2, R4, R3;ad:;Arv;Anf;Aex;Mt;ADD	$32, R9, R10;Az;Ajg;Bbl;Be6;AhL;Yz;BbY;BhQ;Acy;AhL;Bj0;Alg;Aia;Azs;MOVW	R11, 156(RSP);ADD	R11, R11, R14;CBZW	R1, aj;CBZW	R14, ai;Bg6;MOVW	R14, 112(RSP);Bjk;Aw;MOVD	(R5)(R7), R2;MOVW	R2, R7;AND	$31, R7, R7;Ib;Az0;MOVW	R7, R15;MOVD	R15, 208(RSP);SBFIZ	$1, R11, $31, R16;Axg;AwC;Az1;Bcq;BhD;Axh;MOVD	R20, 192(RSP);AoS;SUB	R7, R1, R22;MOVW	R22, 136(RSP);Zm;AlI;Azw;Azn;CSEL	HI, R17, R7, R17;CMPW	R21, R7;CSEL	LO, R21, R7, R7;CMPW	$32768, R7;BLS	ae;BaO;ADD	R21, R7, R7;BlJ;Jd;Axp;BjG;Akl;ApF;AoK;Ah8;SUB	R7, R21, R7;Aw;Aaa;LSL	R7, R24, R7;Ahx;Ahk;Akv;Ef;AqB;Azn;AcD;Iq;ae:;Akl;Ahx;Ahk;AyH;Aa5;Jd;Ah8;Akv;Ef;Aaa;AqB;ApF;AoK;SUB	R7, R21, R7;Aw;LSL	R7, R24, R7;Azn;AcD;af:;MOVD	R2, 184(RSP);AaP;Bh;Aam;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, ag;Ro;Sm;Ox;Asy;Adn;Anq;Lt;Abv;CBZW	R7, b6;Asm;MOVW	R7, 152(RSP);Fd;Ad3;Lw;ag:;Jm;Ji;Gl;Bu;Mm;ah:;MOVW	R22, R7;ADD	R15, R7, R7;Lv;ai:;Aon;Hk;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Mm;aj:;MOVW	R7, 160(RSP);Aen;AaP;Bh;ADD	$16, R14, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ak;Jm;Ji;Gl;Vr;Df;Jq;ak:;Qe;Ao;Vr;Aha;Tw;Td;Ua;al:;MOVW	160(RSP), R0;MOVW	88(RSP), R1;am:;Bbq;An4;Af2;Au8;BgQ;Mt;AiI;Bo;Pm;Jw;Aa;Eb;Arv;an:;MOVW	R8, (R5)(R4);ADD	R7<<1, R1, R4;Bm;MOVH	R3, (R5)(R4);ADD	$12, R9, R3;Bs;ADD	$16, R9, R4;Bm;Anf;Aex;ADD	$20, R9, R10;Az;Ajg;Bfd;AhL;AcK;BcT;MOVD	R4, 264(RSP);Amo;Acy;AhL;Bj0;Alg;MOVD	$8, R12;BjR;MOVW	R11, 144(RSP);ADD	R11, R11, R12;CBZW	R1, at;CBZW	R12, as;AuF;AuQ;Bjk;Aw;MOVD	(R5)(R7), R2;MOVW	R2, R7;AND	$31, R7, R7;Ib;Az0;MOVW	R7, R13;MOVD	R13, 208(RSP);SBFIZ	$1, R11, $31, R14;Ao5;AoP;LSR	$5, R2, R16;MOVD	R16, 200(RSP);BhB;Axc;MOVD	R17, 192(RSP);AoQ;SUB	R7, R1, R20;MOVW	R20, 140(RSP);Abu;Ac9;Azv;Azm;CSEL	HI, R15, R7, R15;CMPW	R19, R7;CSEL	LO, R19, R7, R7;CMPW	$32768, R7;BLS	ao;BaN;ADD	R19, R7, R7;BlJ;Jd;Axn;BjF;Akk;ApF;AoK;Ah7;SUB	R7, R19, R7;Aw;AfF;LSL	R7, R21, R7;Ahw;Ahj;Aku;Cw;AhR;Azm;AcG;Hh;ao:;Akk;Ahw;Ahj;AyG;AeK;Jd;Ah7;Aku;Cw;AfF;AhR;ApF;AoK;SUB	R7, R19, R7;Aw;LSL	R7, R21, R7;Azm;AcG;ap:;Asb;AaP;Bh;Amr;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, aq;Ro;Sm;Ox;Asy;Adn;Ad6;Lt;Abv;CBZW	R7, b0;MOVD	R4, 304(RSP);MOVW	R7, 132(RSP);Fd;Vp;Wr;aq:;Ago;AfL;Yj;Bu;Ii;ar:;MOVW	R20, R1;Axb;Qh;as:;Aon;Hk;Af;Dh;Ny;Ba;Iu;Qo;Iy;Bu;Ii;at:;MOVW	R7, 148(RSP);Aem;AaP;Bh;ADD	$16, R12, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, au;Ago;AfL;Yj;Aub;Cm;Mz;au:;AwQ;Bj;Aub;UBFIZ	$6, R2, $31, R6;BiK;Bdj;AkC;av:;Bf7;Acr;aw:;Oe;MOVW	R2, (R4)(R9);Bbp;Bg4;Mt;Pm;AmK;Jw;Ae;Eb;Amc;ax:;ADD	R7<<1, R1, R1;Bj;MOVD	$115, R2;Am0;MOVW	R8, (R5)(R4);Am;Fv;Bj;Hc;Am0;MOVD	216(RSP), R1;Atr;BiG;MOVW	R1, (R5)(R2);Cl;Cz;Dg;Bt;ay:;Aix;AdW;AkA;Aub;Bi;AmP;Le;az:;Bjk;Aw;AND	$31, R2, R2;UBFIZ	$1, R11, $31, R12;ORR	R12<<5, R2, R2;MOVD	R2, (R5)(R7);Ds;Cc;Fi;Mr;Ii;b0:;Fx;Fc;Ae;AjB;Aip;Ail;Af;An;Bp;Fy;Aa;Du;Bx;Adk;Xk;Amc;Ib;Mt;ArA;AjD;MOVD	208(RSP), R1;Qh;b1:;Nl;Ev;b2:;Nw;TBZ	$63, R1, b3;Bii;Ae;Al;Aj;Ak;Bc;MOVD	304(RSP), R4;Aaf;BfZ;AjQ;Vp;Bi;b3:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	b1;Ev;Hz;b4:;Adr;Vl;Ahf;Vr;Eu;Xr;Jr;b5:;SUB	$8, R7, R14;Cv;AND	$31, R2, R15;UBFIZ	$1, R11, $31, R16;Bly;MOVD	R15, (R5)(R14);Ds;Cc;Jl;Mr;Mm;b6:;Fx;Fc;Ae;MOVW	136(RSP), R1;Aip;Qq;Af;An;Bp;Fy;Aa;Du;Bx;Ain;BgQ;Arv;Ib;Mt;Adw;MOVW	156(RSP), R11;Bbl;Aia;AlI;Aaa;Sm;Lv;b7:;Nl;Ev;b8:;Nw;TBZ	$63, R1, b9;Vu;Ae;Al;Aj;Ak;Bc;Amf;Aaf;AnA;Hu;Ad3;Bi;b9:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	b7;Ev;Oc;ba:;Ai;Am;Ar;Ah;Aa;Du;Bx;Ad9;bb:;Mg;TBZ	$63, R1, bc;MOVD	R5, 296(RSP);Al;Aj;Ak;Ad9;Bbu;Bi;Aa;bc:;Xk;Ane;SUB	$32, R6, R7;CBZW	R7, bd;SUB	$33, R6, R8;Uk;BLS	bf;Wo;BEQ	bv;Abt;Afa;bd:;Aix;MOVW	R6, (R5)(R7);Bbo;MOVHU	(R5)(R6), R8;Hp;MOVH	R8, (R5)(R6);Bbn;Ang;BiS;AdM;AzK;Lq;BHS	be;Apa;Es;Cj;Lc;BEQ	ba;Ee;Ad;Ac;be:;Ab;bf:;SUB	$10, R6, R7;CBZW	R7, bg;Wo;Rv;bg:;Qs;MOVHU	(R5)(R7), R8;Hp;MOVH	R8, (R5)(R7);Ar;Ac4;bh:;Qs;Ci;bi:;Fd;Oe;Na;bj:;Ar;bk:;Au4;Bic;MOVW	R6, 120(RSP);Fu;TBZ	$63, R1, bl;Bdd;MOVW	R2, 164(RSP);Al;Aj;Ak;MOVW	164(RSP), R2;Xk;BgW;Aiz;AtY;Qs;Ad8;Oe;Bi;Aa;bl:;CBZW	R2, br;Ane;SUB	$10, R6, R8;CBZW	R8, bm;SUB	$11, R6, R10;Wl;BLS	bq;Afn;AcQ;bm:;MOVH	(R5)(R9), R8;MOVH	R4, R10;Rz;BGE	bo;MOVHU	(R5)(R7), R10;Nx;MOVH	R10, (R5)(R7);Akq;Fd;Kf;bn:;ApX;Abn;MOVHU	(R5)(R9), R8;Hp;MOVD	$32, R6;Kf;bo:;Sz;Bv;Ip;bp:;CBNZW	R6, bq;Sz;Bv;Ip;bq:;MOVH	(R5)(R9), R7;Jd;MOVH	R4, R4;CMPW	R7, R4;CSEL	LT, R7, R4, R3;Sz;Ip;br:;MOVD	264(RSP), R10;MOVW	R6, (R5)(R10);MOVH	R8, (R5)(R9);MOVD	248(RSP), R11;AgC;BiQ;Bb6;AzF;CMP	R13, R5;BHS	bt;ADD	R5<<4, R12, R5;Es;Cj;Lc;BNE	bs;Ai;Am;Ar;Ah;Aa;Du;Ki;Xk;Qs;Oe;BgW;Ad8;AtY;Ci;Na;bs:;Ee;Ad;Ac;bt:;Ab;bu:;Ad9;Bo;Jw;Eq;Xk;bv:;Fu;TBZ	$63, R1, bw;MOVW	R6, 168(RSP);MOVD	R5, 296(RSP);Al;Aj;Ak;Xk;Ad9;Bbu;Bgf;Bi;Aa;bw:;Aix;MOVW	R6, (R5)(R7);Bbo;MOVHU	(R5)(R6), R8;Hp;MOVH	R8, (R5)(R6);Bbn;Ang;BiS;AdM;AzK;Lq;BHS	c0;Apa;Es;Cj;Lc;Zh;Ai;Am;Ar;Ah;Aa;Ay;Amd;Dc;Bx;SUB	$10, R5, R7;CBZW	R7, by;SUB	$11, R5, R8;Uk;BHI	bx;Ad9;Bo;Jw;Eq;Xk;Uo;bx:;Wo;BEQ	by;CBNZW	R5, bu;Ad9;Bo;Jw;Eq;Xk;Un;by:;Ad9;Bo;Jw;Eq;Xk;Un;bz:;Ee;Ad;Ac;c0:;Ab;c1:;Ae;Ta;Ad;Ac;c2:;Ab;c3:;Ae;Ad;Ac;c4:;Ab;c5:;Ae;Ad;Ac;c6:;Ab;c7:;Ae;Ad;Ac;c8:;Ab;c9:;Bf;Bd;Ad;Ac;ca:;Ab;Fa

TEXT ·Fn403(SB), $16-28
Dl;Dj;Dm;Dw;Ep;AvX;MOVW	R1, R1;Cr;CMP	$44, R1;BHI	cq;MOVD $·Fn403_jt44(SB), R0;MOVWU R1, R27;Bd5;AhO;WORD $0xD29068BB;WORD $0xF2B1B09B;WORD $0xF2DD70FB;JMP cj;WORD $0xD287EDBB;WORD $0xF2B1787B;WORD $0xF2C7C1BB;JMP a0;WORD $0xD29EBE7B;WORD $0xF2AC7C5B;WORD $0xF2DD609B;JMP ac;WORD $0xD29052FB;WORD $0xF2AC7DDB;WORD $0xF2D0609B;JMP af;WORD $0xD294609B;WORD $0xF2AC7EFB;WORD $0xF2DF609B;JMP ah;WORD $0xD286C8BB;WORD $0xF2B0DE3B;WORD $0xF2D3809B;JMP ai;WORD $0xD28811FB;WORD $0xF2B0DEFB;WORD $0xF2D2009B;JMP aj;WORD $0xD284741B;WORD $0xF2B0DE9B;WORD $0xF2C1009B;JMP ak;WORD $0xD29FA03B;WORD $0xF2B035FB;WORD $0xF2DE209B;JMP an;WORD $0xD285819B;WORD $0xF2B0365B;WORD $0xF2DDA09B;JMP ar;WORD $0xD2985F5B;WORD $0xF2B0387B;WORD $0xF2CF209B;JMP as;WORD $0xD29560FB;WORD $0xF2AF989B;WORD $0xF2D9C09B;JMP at;WORD $0xD28A2EBB;WORD $0xF2AF97FB;WORD $0xF2C8409B;JMP au;WORD $0xD286FA9B;WORD $0xF2AF96DB;WORD $0xF2D9C09B;JMP aw;WORD $0xD2850FBB;WORD $0xF2AF967B;WORD $0xF2C9C09B;JMP ax;WORD $0xD2963F9B;WORD $0xF2AF955B;WORD $0xF2C7409B;JMP az;WORD $0xD28A9A9B;WORD $0xF2AEF01B;WORD $0xF2D3609B;JMP b0;WORD $0xD28D96DB;WORD $0xF2AEF0DB;WORD $0xF2D2E09B;JMP b2;WORD $0xD289515B;WORD $0xF2AEEF5B;WORD $0xF2D4E09B;JMP b4;WORD $0xD293569B;WORD $0xF2AEED3B;WORD $0xF2D4609B;JMP b6;WORD $0xD294613B;WORD $0xF2B3469B;WORD $0xF2D6009B;JMP b7;WORD $0xD29AC37B;WORD $0xF2B3475B;WORD $0xF2D7809B;JMP b9;WORD $0xD297259B;WORD $0xF2B346FB;WORD $0xF2C6809B;JMP ba;WORD $0xD283315B;WORD $0xF2B347BB;WORD $0xF2D8809B;JMP bc;WORD $0xD281EE1B;WORD $0xF2B3487B;WORD $0xF2D5809B;JMP bd;WORD $0xD28929DB;WORD $0xF2B3493B;WORD $0xF2D7809B;JMP be;WORD $0xD2915DBB;WORD $0xF2B2A9FB;WORD $0xF2D3A09B;JMP bg;WORD $0xD28551FB;WORD $0xF2B2A95B;WORD $0xF2C1A09B;JMP bi;WORD $0xD29FC93B;WORD $0xF2B2A87B;WORD $0xF2C0A09B;JMP bk;WORD $0xD2989E9B;WORD $0xF2B2A77B;WORD $0xF2C2A09B;JMP bl;WORD $0xD2923C5B;WORD $0xF2B2A6BB;WORD $0xF2C1209B;JMP bn;WORD $0xD29D8EDB;WORD $0xF2B39D3B;WORD $0xF2CC10FB;JMP bp;WORD $0xD28AE3DB;WORD $0xF2B39EBB;WORD $0xF2DC90FB;JMP bs;WORD $0xD287E79B;WORD $0xF2B39DFB;WORD $0xF2DD10FB;JMP bt;WORD $0xD297973B;WORD $0xF2B3A07B;WORD $0xF2DB90FB;JMP bv;WORD $0xD28558FB;WORD $0xF2B4451B;WORD $0xF2D2F0FB;JMP bz;WORD $0xD280E19B;WORD $0xF2B444BB;WORD $0xF2C170FB;JMP c0;WORD $0xD28072BB;WORD $0xF2B448BB;WORD $0xF2D1F0FB;JMP c1;WORD $0xD28225BB;WORD $0xF2B448BB;WORD $0xF2D2F0FB;JMP c2;WORD $0xD28962BB;WORD $0xF2B2575B;WORD $0xF2C1D0FB;JMP c5;WORD $0xD286327B;WORD $0xF2B2FEDB;WORD $0xF2C630FB;JMP c9;WORD $0xD283D7DB;WORD $0xF2B2FDBB;WORD $0xF2D830FB;JMP ca;WORD $0xD284E4DB;WORD $0xF2B1335B;WORD $0xF2C790FB;JMP cd;WORD $0xD29A8C1B;WORD $0xF2B1329B;WORD $0xF2D690FB;JMP cf;WORD $0xD283B55B;WORD $0xF2B1AEDB;WORD $0xF2DE70FB;JMP ci;a0:;CMPW	$83, R2;BLE	a5;CMPW	$109, R2;BLE	a3;Ak6;We;Bu;MOVD	$29, R1;El;a1:;CMPW	$116, R2;Wf;Bu;MOVD	$26, R1;El;a2:;CMPW	$126, R2;Mh;Qi;a3:;CMPW	$84, R2;Oz;Bu;MOVD	$13, R1;El;a4:;CMPW	$102, R2;Mh;Bu;MOVD	$17, R1;El;a5:;SUB	$43, R2, R1;ApU;BGT	a7;CBZW	R1, a6;Afj;AcC;ApU;Za;a6:;Bu;Eh;El;a7:;CMPW	$3, R1;Abf;Bu;MOVD	$6, R1;El;a8:;Ald;AcC;CMPW	$5, R1;Za;MOVD	$37, R0;Zp;a9:;CMPW	$70, R2;AcN;Bu;MOVD	$2, R1;El;aa:;Ap3;Mh;Bu;MOVD	$16, R1;El;ab:;SUB	$49, R2, R1;Ali;Uf;Ip;ac:;AyN;AeJ;Yo;Ul;Uf;ad:;MOVD	$38, R0;Zp;ae:;Bu;MOVD	$7, R1;El;af:;CMPW	$65, R2;BEQ	ag;AyZ;Gn;Lv;ag:;Bu;MOVD	$9, R1;El;ah:;ORR	$32, R2, R1;CMPW	$97, R1;Gn;Bu;MOVD	$12, R1;El;ai:;CMPW	$69, R2;Gn;Lw;aj:;CMPW	$70, R2;Gn;Lg;ak:;CMPW	$104, R2;BLE	al;CMPW	$105, R2;AcF;Ak6;Mi;Bu;MOVD	$18, R1;El;al:;CMPW	$73, R2;Oy;Ap3;Mi;Bu;MOVD	$3, R1;El;am:;Yo;Ul;Uf;JMP	c6;an:;CMPW	$73, R2;Zc;ao:;Bu;MOVD	$11, R1;El;ap:;CMPW	$105, R2;AcF;Yo;Ul;BLO	c6;Ws;aq:;Bu;MOVD	$24, R1;El;ar:;AyV;Aa8;Ws;as:;AyV;Gn;Bu;MOVD	$14, R1;El;at:;AyV;Gn;Bu;MOVD	$8, R1;El;au:;Ap3;BEQ	av;Ak6;Gn;Un;av:;Bu;MOVD	$5, R1;El;aw:;Ap3;BEQ	bh;Ws;ax:;CMPW	$82, R2;BEQ	ay;CMPW	$114, R2;Gn;Kf;ay:;Bu;MOVD	$15, R1;El;az:;CMPW	$83, R2;Gn;Ml;b0:;CMPW	$85, R2;Gn;b1:;Bu;MOVD	$4, R1;El;b2:;CMPW	$85, R2;Rt;Ayx;Gn;Abz;b3:;Bu;MOVD	$10, R1;El;b4:;AyZ;Gn;b5:;Bu;MOVD	$22, R1;El;b6:;AyZ;Gn;Bu;MOVD	$25, R1;El;b7:;CMPW	$101, R2;Gn;b8:;AfK;MOVD	$36, R1;El;b9:;CMPW	$102, R2;BEQ	bh;Ws;ba:;Ayv;Gn;bb:;AfI;MOVD	$35, R1;El;bc:;Ayv;Gn;Bu;MOVD	$27, R1;El;bd:;Ayv;Gn;Bu;MOVD	$21, R1;El;be:;Ak6;Gn;bf:;Bu;MOVD	$20, R1;El;bg:;Ak6;Gn;bh:;AlM;MOVD	$41, R1;El;bi:;CMPW	$114, R2;Gn;bj:;Bu;MOVD	$28, R1;El;bk:;CMPW	$115, R2;Gn;Aby;bl:;Ayx;Gn;bm:;Bu;MOVD	$19, R1;El;bn:;Ayx;Gn;bo:;Bu;MOVD	$23, R1;El;bp:;SUB	$43, R2, R1;CBZW	R1, bq;ApU;AcR;bq:;Bu;MOVD	$32, R1;El;br:;Yo;Ul;Uf;Ks;bs:;AND	$-8, R2, R1;CMPW	$48, R1;Gn;MOVD	$39, R0;Zp;bt:;Yo;Ul;Uf;bu:;AlM;MOVD	$43, R1;El;bv:;Yo;Ul;AcM;MOVD	$40, R0;Zp;bw:;SUB	$65, R2, R1;Ap0;AeY;MOVD	$40, R0;bx:;Bi;Cz;El;by:;SUB	$97, R2, R1;Ap0;Uf;Cz;AqY;El;bz:;CALL ·gcasmH4(SB);AbE;c0:;AfI;AbC;c1:;AfK;AbC;c2:;Ag3;Ia;Aj4;AyN;BEQ	c6;CMPW	$120, R2;Afe;Bu;MOVD	$33, R1;El;c3:;CMPW	$111, R2;BEQ	c4;AxM;AyU;BEQ	cg;Yo;Ul;Uf;JMP	c8;c4:;Bu;MOVD	$31, R1;El;c5:;Ag3;Ia;Aj4;AyN;BNE	c7;c6:;AlM;MOVD	$42, R1;El;c7:;AxM;AyU;BEQ	cg;Yo;Ul;Uf;c8:;MOVD	$38, R1;Up;c9:;Ag3;Ia;Aj4;AND	$-8, R2, R1;CMPW	$48, R1;Gn;MOVD	$39, R1;Up;ca:;Ag3;Ia;Aj4;Yo;Ul;BHS	cb;AqY;Up;cb:;SUB	$65, R2, R1;Ap0;BHS	cc;AqY;Up;cc:;SUB	$97, R2, R1;Ap0;Uf;AqY;Up;cd:;AlM;ce:;Ag3;MOVW	R0, (R4)(R1);Ws;cf:;Ag3;AqX;Aj4;AxM;AyU;BNE	ch;cg:;Bu;MOVD	$30, R1;El;ch:;Yo;Ul;Uf;MOVD	$42, R1;Up;ci:;Ag3;AqX;Aj4;Yo;Ul;BLO	cp;cj:;SUB	$10, R2, R1;CBZW	R1, cl;SUB	$11, R2, R5;Mj;BHI	ck;Bu;Ah5;El;ck:;CMPW	$3, R1;BNE	cm;cl:;Ah5;Up;cm:;CBNZW	R2, cn;Ah5;Up;cn:;CMPW	$32, R2;BNE	co;Ah5;Up;co:;Bu;Ah5;El;cp:;MOVD	$43, R1;Up;cq:;Bu;Ah5;cr:;Hd;MOVW	R0, (R4)(R2);cs:;MOVB	R1, R0;Dg;Bt;ct:;AbE

TEXT ·Fn404(SB), $144-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aek;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;ADD	$44, R1, R6;Ao;Au;MOVW	R3, R3;AgF;Bb;Kh;Ed;BHS	az;ADD	R3<<4, R4, R4;Cx;MOVD	Ty0(SB), R7;Hr;AcO;Agh;AdH;Bz;Bd;Bw;Ba;Cn;Cy;Jo;Ag4;Au;MOVW	(R3)(R6), R1;Gf;Bkn;Ik;CMP	R4, R7;AcK;Apd;Ap;Oi;Ct;Abl;AuD;Ab3;MOVW	R1, 88(RSP);Ai;Ala;At;Ah;Ba;Ge;AnP;ApW;TBNZ	$0, R0, a1;Ue;Wp;Wf;ApW;a1:;AhN;MOVD	32(R2), R6;La;ADD	$52, R7, R8;Aem;Wp;Ac3;ORR	R5, R4, R4;Pu;Fl;a2:;Bu;a3:;Ei;MOVB	R0, R0;Dg;Bt;a4:;Ai;At;Ah;Aa;Dq;Dx;Jj;Aja;Ch;Fp;AwO;As;AmC;MOVB	(R2)(R5), R1;Bh;Gg;AjT;Af;An;Bp;Apt;Em;Ba;MOVD	32(R2), R6;Ge;AbX;MOVB	R0, (R6)(R4);La;Tq;Cz;AaD;Rk;a5:;AgX;Ch;TBZ	$63, R3, a6;Aaq;Au3;Aj0;At;De;Al;Aj;Ak;Gt;Ba;AaD;Lh;La;Tq;Ds;Tp;a6:;TBNZ	$0, R0, a7;Dv;Dd;a7:;Dv;MOVW	(R6)(R5), R9;CMPW	$35, R9;BEQ	a8;CMPW	$58, R9;Mh;a8:;TBZ	$0, R1, a9;MOVW	(R6)(R5), R9;CMPW	$35, R9;Za;Jj;MOVD	$35, R9;Bij;ADD	$42, R7, R10;Az;Bk7;Yq;MOVH	R11, (R6)(R10);Am;AkL;Az;Bfj;Ch;Ei;Bkl;CMP	R10, R6;BHS	av;Aa1;Ap;Jz;Di;Ze;Ai;At;Ar;Ah;Aa;Ay;Bn;Fp;AoV;Ao;AdU;Awx;Aw;Aj6;Am;Qd;Ao;Ej;Au;Bb;It;Di;AcI;Ck;Ap;Hl;Ct;Abj;Bz;Bw;Aa;Dq;Dx;Jj;Aja;Ch;Fp;AwO;As;AmC;MOVB	(R2)(R5), R1;Bh;Gg;AjT;Af;An;Bp;Apt;Em;Ba;Cn;Cy;Fw;MOVB	R0, (R3)(R5);Eo;a9:;TBZ	$0, R4, aa;MOVW	(R6)(R5), R4;Aac;MOVW	R4, (R6)(R9);ADD	$42, R7, R4;Bm;MOVHU	(R6)(R4), R10;Nx;MOVH	R10, (R6)(R4);Am;Rs;Bm;Ach;Ch;Ei;AzL;Jg;Abb;Er;Ap;Fj;Ct;Abh;Ai;At;Ar;Ah;Aa;Ay;Bn;Nb;Ka;Au;Fp;AwO;As;AmC;MOVB	(R3)(R5), R1;Bb;AjT;Af;An;Bp;Apt;Em;Bc;Br;By;Xm;MOVB	R0, (R4)(R6);Cq;Bv;Cc;Eo;aa:;MOVW	(R6)(R5), R4;CMPW	$58, R4;Abg;Jj;MOVD	$58, R9;Bij;ADD	$42, R7, R10;Az;Bk7;Yq;MOVH	R11, (R6)(R10);Am;AkL;Az;Bfj;Ch;Ei;Bkl;CMP	R10, R6;Wd;Aa1;Ap;Jz;Di;Uh;Ai;At;Ar;Ah;Aa;Ay;Bn;Et;Eo;ab:;Jj;Bij;ADD	$42, R7, R9;Be;MOVHU	(R6)(R9), R10;Nx;MOVH	R10, (R6)(R9);Am;Ao1;Be;Ajl;Ch;Ei;AzN;ApL;Yz;Aa1;Ap;Jz;Di;Mi;Ai;At;Ar;Ah;Aa;Ay;Bn;Fp;AoV;Ao;AdU;Awx;Aw;Aj6;Am;Qd;Ao;Ej;Au;Bb;It;Di;AcH;Ck;Ap;Hl;Ct;Zb;Bz;Bw;Aa;Dq;Dx;Gv;ADD	$48, R4, R4;Bm;AiU;MOVB	(R2)(R4), R1;Jj;BeG;Ch;Bh;AjT;Af;An;Bp;Apt;Em;Ba;Cn;Cy;Fw;MOVB	R0, (R3)(R5);ac:;Dv;Ate;Dz;Ei;Bkn;Ala;CSET	EQ, R6;Ali;Aft;ORR	R6, R7, R6;Ik;CMP	R4, R7;Aba;Apd;Fm;MOVD	Ty0(SB), R3;Jf;Wg;MOVW	R6, 76(RSP);Ai;At;Ah;Ba;Cn;Jj;Dc;Aij;AyP;AeI;La;Tq;AaD;Rk;Eq;Gy;Jw;Fl;ad:;CBZW	R0, af;Fp;ADD	$40, R5, R7;Aw;Aas;Awy;Ax;Bh4;Am;Ahg;Aw;Nr;Co;Bdm;LDP	40(R2), (R6, R7);Ed;Aa9;Ec;Fm;AmV;Jf;BEQ	a4;Kc;ae:;Cz;Cp;af:;MOVD	$255, R0;Gy;Cp;ag:;De;Ad;Ac;ah:;Ab;ai:;De;Ad;Ac;aj:;Ab;ak:;Ae;Av;Ad;Ac;al:;Ab;am:;Ae;Bo;Ad;Ac;an:;Ab;ao:;Ae;Bo;Ad;Ac;ap:;Ab;aq:;Ae;Av;Ad;Ac;ar:;Ab;as:;Ae;Av;Ad;Ac;at:;Ab;au:;Ae;Bo;Ad;Ac;av:;Ab;aw:;Ae;Av;Ad;Ac;ax:;Ab;ay:;Bf;Gh;Ad;Ac;az:;Ab;Fa

TEXT ·Fn411(SB), $224-48
Dl;Dj;Dm;MOVD l1+16(FP), R2;MOVD l2+24(FP), R3;MOVD l3+32(FP), R4;MOVD l4+40(FP), R5;Bx;Akx;MOVD	R2, l1+16(FP);MOVD	R3, l2+24(FP);MOVD	R5, l4+40(FP);Bo;Al;Aj;Ak;Ag;MOVD	l1+16(FP), R2;AsP;BdR;AsQ;Eu;Aa;a0:;Og;AgQ;SUB	$128, R8, R9;MOVW	R9, 120(RSP);Akb;AND	$281474976710655, R5, R10;SUB	$40, R8, R11;Ca;MOVD	R10, (R7)(R11);Bjh;Bk;MOVD	R4, (R7)(R12);SUB	$56, R8, R13;Cb;AND	$281474976710655, R3, R14;MOVD	R14, (R7)(R13);SUB	$64, R8, R14;Cv;MOVD	R2, (R7)(R14);EOR	R3, R5, R15;UBFX	$48, R3, $15, R16;MOVD	$32767, R17;SUB	R17, R16, R19;AND	$-9223372036854775808, R15, R15;UBFX	$48, R5, $15, R20;BaH;CMNW	R21, R19;Abd;SUB	R17, R20, R17;CMNW	R21, R17;Abd;Ar;Iq;a1:;AND	$9223372036854775807, R3, R17;MOVD	$9223090561878065152, R19;CMP	R19, R17;Wf;ApH;CSET	EQ, R22;Cp;a2:;CSET	LO, R22;a3:;CBZW	R22, b2;AND	$9223372036854775807, R5, R22;CMP	R19, R22;Oz;ApI;CSET	EQ, R19;Fl;a4:;AzB;a5:;CBZW	R19, b1;EOR	$9223090561878065152, R17, R5;ORR	R5, R2, R5;CBZ	R5, ay;EOR	$9223090561878065152, R22, R5;AvC;CBNZ	R5, a7;ORR	R2, R17, R2;CBNZ	R2, a6;BkT;Ar;Is;a6:;BiL;Ar;Is;a7:;ORR	R2, R17, R5;CBZ	R5, b0;ORR	R4, R22, R5;CBNZ	R5, a8;Ar;Is;a8:;Bic;Bb2;Bb7;Bce;MOVD	R14, 184(RSP);Bcm;MOVW	R20, 136(RSP);MOVW	R16, 132(RSP);BkR;CMP	R5, R17;BHS	ab;BbV;MOVD	R22, 144(RSP);SUB	$64, R8, R5;MOVW	64(R0), R17;MOVW	R17, 112(RSP);SUB	$16, R17, R19;MOVW	R19, 64(R0);As;AmB;MOVD	(R7)(R5), R2;MOVD	(R7)(R13), R3;CBZ	R3, a9;CLZ	R3, R7;Jp;a9:;CLZ	R2, R21;ADD	$64, R21, R7;aa:;MOVW	R19, 104(RSP);SUB	$15, R7, R5;MOVW	R5, 128(RSP);Co;Cl;Apg;AdE;Af;Dh;Aok;Aoe;AkW;Aa;Og;AtM;As;MOVD	(R7)(R5), R5;AtP;SUB	$8, R6, R8;Ax;MOVW	128(RSP), R9;AqO;Aii;Bbd;MOVD	R5, (R7)(R11);MOVD	(R7)(R8), R5;Af1;MOVD	R5, (R7)(R8);Px;Ia;SUB	R9, R5, R6;Ag;BdR;BkR;Ad8;MOVW	120(RSP), R9;Ars;Al3;Al0;Aro;AbM;Ajy;Aua;BaH;MOVD	144(RSP), R22;Tc;Bb0;MOVD	168(RSP), R10;Eo;ab:;Ar;ac:;CMP	R5, R22;BHS	af;BhF;SUB	$48, R8, R5;MOVW	64(R0), R10;Bhc;SUB	$16, R10, R17;MOVW	R17, 64(R0);As;AmB;MOVD	(R7)(R5), R19;MOVD	(R7)(R11), R3;CBZ	R3, ad;CLZ	R3, R7;Ld;ad:;CLZ	R19, R21;ADD	$64, R21, R7;ae:;MOVW	R17, 100(RSP);SUB	$15, R7, R5;MOVW	R5, 124(RSP);Co;Cl;Apg;AbY;Bct;Af;Dh;Aok;Aoe;AkW;Ai4;MOVD	32(R5), R7;Aci;Ao;BaZ;Ad6;SUB	$8, R8, R9;Be;MOVW	124(RSP), R10;MOVBU	R10, R10;MOVW	140(RSP), R11;Bjs;MOVD	168(R5), R11;AbP;MOVD	R6, (R7)(R12);MOVD	(R7)(R9), R6;MOVD	208(RSP), R9;MOVD	R6, (R7)(R9);MOVW	R8, 64(R5);MOVD	(R7)(R9), R6;Arr;MOVD	(R7)(R8), R4;ADD	$1, R10, R8;Al0;Aro;AbM;Ajy;Aua;BaH;Ab5;MOVD	R6, R10;MOVD	R11, R6;Ad8;af:;MOVD	R6, 160(RSP);MOVD	(R7)(R14), R3;MOVD	(R7)(R13), R5;ORR	$281474976710656, R5, R5;EXTR	$49, R4, R10, R10;ORR	$-9223372036854775808, R10, R10;SUB	$32, R8, R11;SUB	$16, R8, R12;UBFIZ	$15, R4, $17, R13;LSR	$32, R3, R14;MUL	R13, R14, R17;UBFX	$17, R4, $32, R4;Bs;MADD	R3, R17, R4, R19;LSL	$32, R19, R22;MADD	R3, R22, R13, R22;Bk;MOVD	R22, (R7)(R12);MOVWU	R5, R12;MUL	R12, R13, R23;MADD	R4, R23, R14, R24;MOVWU	R10, R25;MADD	R25, R24, R3, R26;LSR	$32, R5, R5;MUL	R13, R5, R13;MADD	R12, R13, R4, R30;LSR	$32, R10, R10;MADD	R10, R30, R3, R3;MADD	R25, R3, R14, R9;SUB	$8, R8, R0;Qc;MUL	R14, R10, R14;MADD	R5, R14, R4, R4;MADD	R25, R4, R12, R1;MUL	R25, R5, R25;MADD	R10, R25, R12, R12;Ca;SUB	$24, R8, R6;Ao;ADD	R20, R16, R16;SUB	$32, R8, R20;Dy;ADD	R16, R2, R2;CMP	R17, R19;CSET	LO, R16;Da;EXTR	$32, R19, R16, R16;ADD	R16, R26, R16;ADD	R9<<32, R16, R17;CMP	R19<<32, R22;AzB;Cg;ADD	R19, R17, R19;MOVD	R19, (R7)(R0);CMP	R23, R24;AzB;Cg;CMP	R24, R26;CSET	LO, R22;Dt;ADD	R19, R22, R19;ADD	R1, R19, R19;ADD	R12<<32, R19, R22;CMP	R13, R30;CSET	LO, R13;Cb;CMP	R30, R3;CSET	LO, R23;Fk;ADD	R13, R23, R13;CMP	R3, R9;CSET	LO, R3;Bs;ADD	R13, R3, R3;EXTR	$32, R9, R3, R3;ADD	R22, R3, R3;CMP	R16, R26;CSET	HI, R9;Be;CMP	R16, R17;CSET	LO, R13;Cb;Axd;ADD	R9, R3, R9;MOVD	R9, (R7)(R11);CMP	R14, R4;CSET	LO, R11;Ca;CMP	R4, R1;CSET	LO, R4;Bm;ADD	R11, R4, R4;MADD	R10, R4, R5, R4;CMP	R19, R1;CSET	HI, R1;Bj;ADD	R1, R4, R1;CMP	R3, R22;CSET	HI, R4;Bm;CMP	R3, R9;CSET	LO, R3;Bs;CMP	R19, R22;Abw;As;CMP	R25, R12;CSET	LO, R9;Be;EXTR	$32, R12, R9, R9;ADD	R9, R1, R1;ADD	R5, R1, R1;ADD	R4, R1, R1;ADD	R1, R3, R1;MOVD	R1, (R7)(R6);MOVD	(R7)(R20), R1;MOVD	(R7)(R6), R3;TBNZ	$48, R3, ag;SUB	$16, R8, R4;Bm;MOVD	(R7)(R4), R5;ADD	R5, R5, R6;MOVD	R6, (R7)(R4);MOVD	(R7)(R0), R4;EXTR	$63, R5, R4, R5;MOVD	R5, (R7)(R0);EXTR	$63, R1, R3, R3;EXTR	$63, R4, R1, R1;MOVD	$16383, R4;SUB	R4, R2, R2;Kd;ag:;MOVD	$16382, R4;SUB	R4, R2, R2;ah:;CMPW	R21, R2;BGT	ax;AhB;BGT	at;Wz;SUB	R2, R4, R4;CMPW	$127, R4;BLS	ai;Aa;Ag;Adh;Hz;ai:;Akm;AND	$127, R2, R5;Ap2;BGT	ak;Aye;Sz;MOVD	R3, R9;Jq;aj:;Df;SUB	R5, R6, R9;AND	$127, R2, R10;LSL	R10, R3, R11;Be;LSR	R9, R1, R9;LSL	R10, R1, R10;ORR	R9, R11, R9;Sz;Qv;AsL;MOVD	R3, R9;Ar2;Jq;ak:;AND	$127, R2, R6;LSL	R6, R1, R6;MOVD	R3, R9;Gy;Sz;Cm;al:;SUB	$96, R8, R10;Az;MOVD	R1, (R7)(R10);SUB	$88, R8, R1;Bj;MOVD	R3, (R7)(R1);SUB	$16, R8, R3;Bs;Ara;MOVD	(R7)(R0), R0;CMPW	$63, R4;BGT	an;CBNZW	R4, am;Amv;Xn;Hy;am:;BiC;LSR	R10, R3, R11;Avw;LSL	R12, R0, R12;ORR	R11, R12, R11;LSR	R10, R0, R10;AdC;Amv;Ar2;Xn;Bca;Hy;an:;BiC;LSR	R10, R0, R10;Xn;Bu;AdC;Amv;AiL;ao:;SUB	$112, R8, R12;Bk;MOVD	R3, (R7)(R12);SUB	$104, R8, R3;Bs;MOVD	R0, (R7)(R3);BGT	ap;Ap2;CBZW	R4, aq;BiB;LSR	R0, R6, R4;Ot;LSL	R6, R9, R6;ORR	R4, R6, R4;LSR	R0, R9, R0;Kk;Mp;Hs;ap:;BiB;LSR	R0, R9, R0;Ap2;Eu;Ha;aq:;MOVW	120(RSP), R0;Qc;MOVD	R6, (R7)(R0);SUB	$120, R8, R4;Bm;MOVD	R9, (R7)(R4);BGT	ar;CBZW	R5, as;Df;SUB	R5, R6, R5;AND	$127, R2, R2;LSL	R2, R11, R6;As;LSR	R5, R10, R5;LSL	R2, R10, R2;ORR	R5, R6, R5;MOVD	R2, R10;Asv;Kr;ar:;AND	$127, R2, R2;LSL	R2, R10, R2;Hm;BcB;as:;SUB	$80, R8, R2;Cd;MOVD	R10, (R7)(R2);SUB	$72, R8, R2;Cd;MOVD	R11, (R7)(R2);SUB	$112, R8, R5;As;MOVD	(R7)(R5), R5;SUB	$96, R8, R6;Ao;BaZ;SUB	$80, R8, R9;Be;MOVD	(R7)(R9), R9;MOVD	(R7)(R2), R2;Ara;MOVD	(R7)(R1), R10;ORR	R5, R6, R5;ORR	R9, R2, R2;AlR;MOVD	(R7)(R0), R1;ORR	R3, R10, R0;ApH;CSET	NE, R2;Cd;ORR	R2, R5, R2;Ke;at:;SUB	$16, R8, R5;As;AND	$281474976710655, R3, R3;Ot;MOVD	(R7)(R0), R0;MOVD	(R7)(R5), R2;ORR	R6<<48, R3, R4;au:;MOVD	$-9223372036854775808, R3;Jf;Abk;ApH;CSET	NE, R3;Le;av:;CSET	HI, R3;aw:;EOR	$-9223372036854775808, R0, R0;ORR	R2, R0, R0;Bs;ADD	R3, R1, R3;CMP	$0, R0;CSET	EQ, R0;Qc;AND	R3, R0, R0;ADD	R3, R0, R2;CMP	R3, R1;CSET	HI, R1;Bj;ADD	R1, R4, R1;CMP	R2, R0;CSET	HI, R0;Qc;ADD	R0, R1, R0;ORR	R15, R0, R15;Aa;Ag;Adh;Is;ax:;BiL;Aa;Ag;Adh;Hz;ay:;ORR	R4, R22, R2;CBNZ	R2, az;BkT;Hz;az:;BiL;b0:;Ar;Is;b1:;ORR	$140737488355328, R5, R15;Gg;Is;b2:;ORR	$140737488355328, R3, R15;b3:;Ahm;Bs;MOVD	R15, (R7)(R3);Bj;MOVD	R2, (R7)(R1);Vt;Cl;Bt

TEXT ·Fn413(SB), $224-48
Dl;Dj;Dm;MOVD l1+16(FP), R2;MOVD l2+24(FP), R3;MOVD l3+32(FP), R4;MOVD l4+40(FP), R5;Bx;Akx;MOVD	R2, l1+16(FP);MOVD	R4, l3+32(FP);Bo;Al;Aj;Ak;Ag;MOVD	l1+16(FP), R2;AsP;BdR;AsQ;Eu;Aa;a0:;AjO;SUB	$96, R7, R8;Bbw;Vt;ApH;Afs;AND	$9223372036854775807, R3, R11;CBNZ	R11, a1;AdC;Ew;a1:;MOVD	$9223090561878065152, R12;SUB	R12, R11, R13;CMN	R12, R13;CSET	LO, R12;MOVD	R12, R13;AdC;MOVD	R13, R10;a2:;AND	$9223372036854775807, R5, R13;CBNZW	R10, a5;BkS;SUB	R10, R13, R14;CMN	R10, R14;BNE	a3;ApI;Afs;Gc;a3:;AzA;a4:;CBZW	R10, aa;a5:;BkS;CMP	R10, R11;BEQ	a6;CSET	LO, R12;a6:;CBZW	R12, b6;CMP	R10, R13;Abe;ApI;Afs;Dd;a7:;AzA;a8:;CBZW	R10, b5;EOR	$9223090561878065152, R11, R10;ORR	R10, R2, R10;CBZ	R10, b4;EOR	$9223090561878065152, R13, R10;ORR	R10, R4, R10;CBNZ	R10, a9;Gg;Gk;Lf;a9:;ORR	R2, R11, R10;CBZ	R10, b2;ORR	R4, R13, R10;CBZ	R10, b7;aa:;CMP	R13, R11;Mh;CMP	R2, R4;CSET	HI, R10;Eo;ab:;AzA;ac:;Bh7;Bid;SUB	$16, R7, R11;Ca;Bb2;SUB	$32, R7, R12;Bk;Bb7;SUB	$8, R7, R13;Cb;Bce;SUB	$24, R7, R14;Cv;MOVD	R14, 184(RSP);ApN;CSEL	NE, R2, R4, R10;MOVD	R10, (R9)(R11);CSEL	NE, R4, R2, R15;MOVD	R15, (R9)(R12);CSEL	NE, R3, R5, R15;CSEL	NE, R5, R3, R16;Bcn;AND	$281474976710655, R15, R17;MOVD	R17, (R9)(R13);AND	$281474976710655, R16, R19;MOVD	R19, (R9)(R14);UBFX	$48, R16, $15, R19;CBNZW	R19, af;BbV;MOVD	R15, 160(RSP);MOVD	R17, 152(RSP);SUB	$32, R7, R19;MOVW	64(R0), R20;MOVW	R20, 124(RSP);SUB	$16, R20, R21;MOVW	R21, 64(R0);Cg;MOVD	R19, 176(RSP);MOVD	(R9)(R19), R2;MOVD	(R9)(R14), R9;CBZ	R9, ad;CLZ	R9, R22;Ld;ad:;CLZ	R2, R23;ADD	$64, R23, R22;ae:;AuZ;SUB	$15, R22, R5;Au6;Co;Cl;Apg;AdF;AmT;Af;Dh;Aok;Aoe;AkW;Aa;Bbw;Ack;As;MOVD	(R9)(R5), R5;At1;AvN;Aw;Anx;MOVBU	R8, R8;Aii;Bbd;MOVD	R5, (R9)(R11);MOVD	(R9)(R7), R5;Aae;MOVD	R5, (R9)(R7);Px;Ia;SUB	R8, R5, R19;Ag;AsP;AsQ;Any;BfY;Ars;Al3;Al0;Aro;MOVD	160(RSP), R15;Arg;MOVD	152(RSP), R17;Bb0;MOVD	168(RSP), R10;af:;UBFX	$48, R15, $15, R15;CBNZW	R15, ai;MOVW	R19, 116(RSP);SUB	$16, R7, R10;MOVW	64(R0), R15;MOVW	R15, 120(RSP);SUB	$16, R15, R17;MOVW	R17, 64(R0);Az;BbW;MOVD	(R9)(R10), R2;MOVD	(R9)(R13), R9;CBZ	R9, ag;CLZ	R9, R20;Kd;ag:;CLZ	R2, R21;ADD	$64, R21, R20;ah:;BhC;SUB	$15, R20, R5;MOVW	R5, 132(RSP);Co;Cl;Apg;AbY;AmT;Af;Dh;Aok;Aoe;AkW;Ai4;MOVD	32(R5), R9;MOVW	108(RSP), R6;Ao;Ba0;AgM;Aop;Ax;Kz;MOVBU	R10, R10;MOVD	168(R5), R11;AbP;MOVD	R6, (R9)(R12);MOVD	(R9)(R8), R6;Af1;MOVD	R6, (R9)(R8);MOVW	R7, 64(R5);MOVD	(R9)(R8), R17;Aaf;Ba0;Kv;SUB	R10, R7, R15;Ee;Ag;AsP;AsQ;Any;BfY;Al3;Aro;Arg;MOVW	116(RSP), R19;MOVD	R6, R10;MOVD	R11, R6;ai:;EXTR	$61, R10, R17, R2;MOVD	(R9)(R14), R4;MOVD	(R9)(R12), R11;ORR	$2251799813685248, R2, R2;LSL	$3, R10, R10;CMPW	R19, R15;AeK;SUB	R15, R19, R12;CMPW	$127, R12;BHI	ao;SUB	R19, R15, R13;AND	$127, R13, R14;CMPW	$63, R14;BGT	ak;CBNZW	R14, aj;ArZ;AiP;Jq;aj:;No;SUB	R14, R15, R14;AND	$127, R13, R15;LSL	R15, R2, R17;Cv;LSR	R14, R10, R14;LSL	R15, R10, R15;ORR	R14, R17, R14;MOVD	R14, R17;ArZ;MOVD	R15, R10;AiP;MOVD	R17, R2;Jq;ak:;AND	$127, R13, R14;LSL	R14, R10, R14;AiP;MOVD	R14, R2;ArZ;Hm;al:;SUB	$48, R7, R17;Ef;MOVD	R10, (R9)(R17);SUB	$40, R7, R10;Az;MOVD	R2, (R9)(R10);CMPW	$63, R12;BGT	am;Ayl;MOVWU	R12, R2;LSR	R2, R14, R12;Cb;LSL	R13, R15, R13;ORR	R13, R12, R12;LSR	R2, R15, R2;MOVD	R12, R14;AiP;Fb;am:;MOVWU	R12, R2;LSR	R2, R15, R2;MOVD	R2, R14;No;an:;SUB	$64, R7, R12;Bk;MOVD	R14, (R9)(R12);SUB	$56, R7, R12;SUB	$64, R7, R13;Cb;SUB	$48, R7, R14;Cv;Bk;MOVD	R15, (R9)(R12);MOVD	(R9)(R13), R13;MOVD	(R9)(R14), R14;MOVD	(R9)(R10), R15;ORR	R15, R14, R14;MOVD	(R9)(R12), R2;CMP	$0, R14;Afu;Bk;ORR	R13, R12, R10;Hh;ao:;Ar;Ada;ap:;EXTR	$61, R11, R4, R4;ORR	$2251799813685248, R4, R4;AND	$-9223372036854775808, R16, R12;EOR	R3, R5, R3;TBNZ	$63, R3, aq;ADD	R11<<3, R10, R3;ADD	R2, R4, R2;CMP	R3, R10;CSET	HI, R4;Bm;ADD	R4, R2, R2;TBZ	$52, R2, as;EXTR	$1, R3, R2, R4;AND	$1, R10, R5;ORR	R4, R5, R3;LSR	$1, R2, R2;Av4;Kr;aq:;EOR	R11<<3, R10, R3;EOR	R4, R2, R5;ORR	R5, R3, R3;CBNZ	R3, ar;Ar;Iz;Lf;ar:;LSL	$3, R11, R3;SUB	R10, R3, R3;CMP	R11<<3, R10;CSET	HI, R5;As;ADD	R2, R5, R2;SUB	R2, R4, R2;MOVD	$2251799813685247, R4;CMP	R4, R2;BLS	at;as:;MOVD	$32766, R4;Aqe;BLE	ay;ORR	$9223090561878065152, R12, R3;Ar;Lf;at:;CBZ	R2, au;CLZ	R2, R4;Mz;au:;CLZ	R3, R5;ADD	$64, R5, R4;av:;Bi4;Ap2;BGT	aw;CBZW	R5, ax;MOVD	$12, R10;SUB	R4, R10, R10;As;LSL	R5, R2, R11;Az;LSR	R10, R3, R10;LSL	R5, R3, R3;ORR	R10, R11, R2;Lu;aw:;As;LSL	R5, R3, R2;Iz;ax:;SUB	$80, R7, R5;As;MOVD	R3, (R9)(R5);SUB	$72, R7, R5;As;MOVD	R2, (R9)(R5);SUB	$80, R7, R10;Az;SUB	R4, R19, R4;MOVD	(R9)(R5), R2;MOVD	(R9)(R10), R3;ADD	$12, R4, R19;ay:;Ayr;BLE	az;EXTR	$3, R3, R2, R4;AND	$7, R3, R3;UBFX	$3, R2, $48, R5;MOVWU	R19, R8;ORR	R8<<48, R5, R5;ORR	R12, R5, R5;CMP	$4, R3;CSET	HI, R3;CSET	EQ, R8;Bs;ADD	R3, R4, R3;Ax;AND	R8, R3, R8;ADD	R8, R3, R2;CMP	R3, R4;CSET	HI, R3;Bs;ADD	R3, R5, R3;CMP	R2, R8;CSET	HI, R4;Bm;Axx;Lf;az:;AqW;SUB	R19, R4, R4;CMPW	$63, R4;BGT	b0;CBZW	R4, b1;SUB	$4, R19, R5;Bm;LSR	R4, R3, R10;As;LSL	R5, R2, R5;ORR	R5, R10, R3;LSR	R4, R2, R2;Ml;b0:;Bm;LSR	R4, R2, R3;Ar;b1:;SUB	$88, R7, R4;Bm;BiF;MOVD	R3, (R9)(R5);Bcy;MOVD	(R9)(R5), R3;ORR	R12, R2, R4;Cq;Bv;Lf;b2:;ORR	R4, R13, R8;CBNZ	R8, b3;AND	R2, R4, R2;AND	R3, R5, R3;Lf;b3:;Gg;Gk;Lf;b4:;EOR	R2, R4, R4;EOR	R3, R5, R5;EOR	$-9223372036854775808, R5, R5;AvB;ApI;MOVD	$9223231299366420480, R4;CSEL	EQ, R4, R3, R3;CSEL	NE, R2, ZR, R2;Lf;b5:;ORR	$140737488355328, R5, R3;Gg;Lf;b6:;ORR	$140737488355328, R3, R3;b7:;Bit;Bcy;AkK;Bj;MOVD	R3, (R9)(R1);Tr;Cl;Bt

TEXT ·Fn47(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Aek;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;Aou;Ao;Bs;Ac8;Sh;Zj;Wf;TBNZ	$0, R6, ao;AaV;Bs;MOVH	ZR, (R5)(R3);Aeq;Xp;MOVBU	(R5)(R3), R6;CBZW	R6, a1;AaX;AoO;MOVW	R7, 72(RSP);Yl;BdA;Ao;Agh;Gh;Ha;Mm;a1:;ADD	$24, R2, R6;AaY;Ao;Aaq;Yl;AmO;Aw;AiX;Hs;a2:;TBZ	$0, R6, ao;AaV;Bs;Hj;Bee;AoE;Bs;AgE;Au;Bb;It;Hw;Yz;Ea;Cx;Vf;Ek;Mi;Xp;Ai;Bl;Ah;Ba;Cn;Cy;AkY;Am;AkM;Qd;AaN;Agk;Gm;AvA;BdG;As;AiV;Ao;Ab3;Ag1;ArY;Bay;If;a3:;Am;Aey;As;Do;Au;Gf;LDP	40(R2), (R4, R5);Dn;BHS	a5;Ck;Fm;AmV;Jf;Oz;Ai;At;Ah;Cz;Dg;Bt;a4:;De;Ad;Ac;a5:;Ab;a6:;Am;Eg;Fg;Pg;Gm;Aac;AiF;Aed;a7:;Au;TBZ	$63, R4, a8;Agf;AgX;At;Av;Al;Aj;Ak;Am;Ba;AfR;Eg;Fg;Pg;Gm;Aac;AiF;Cs;Tp;a8:;TBZ	$31, R0, a9;CMNW	$1, R0;Abg;Am7;Eo;a9:;MOVBU	(R3)(R9), R11;MOVW	(R3)(R7), R12;Ay3;AcC;ADD	R0<<2, R8, R11;ADD	$4, R11, R11;Ca;As9;CMPW	R12, R11;Wa;Bcb;Eo;aa:;ADD	$1, R0, R11;MOVD	R11, R0;Ld;ab:;CMPW	$34, R12;Aa5;Bcb;ac:;CMPW	$41, R11;AeI;Bay;Ld;ad:;Ej;Au;Gf;AzO;Wk;AcH;Ck;Fm;AmV;Jf;Zb;Ai;At;Ah;Aa;Ay;Bn;Am;Et;Eg;Fg;Pg;Gm;Aac;AiF;Bu;ae:;Do;Au;Gf;AzO;Wk;Aba;Ck;Ap;Fj;Ct;Wg;AnV;Ai;At;Ar;Ah;Aa;Ay;Bn;Qn;Do;Au;Bb;It;Di;Aa9;Ck;Ap;Fr;Cf;Ug;Bz;Am;Bw;Ba;Cn;Cy;CBZW	R0, a6;Cp;af:;Gf;Cz;Dg;Bt;ag:;Ae;Ad;Ac;ah:;Ab;ai:;Ae;Av;Ad;Ac;aj:;Ab;ak:;De;Ad;Ac;al:;Ab;am:;Bf;Bd;Ad;Ac;an:;Ab;ao:;Bb;Bu;Dg;Bt;ap:;Ag;Aq;Ik;Aab;En;Eq;Sk;Lh;aq:;Au;TBZ	$63, R4, ar;Amy;Av;Al;Aj;Ak;Ag;Aq;Sk;Aad;Lh;Ik;Aab;Cs;Aa;ar:;AgF;Au;Bb;AbG;Zi;AcL;Ea;Cx;Vf;Ek;Abm;Ai;Bl;Ah;Ba;Ge;CBNZW	R0, ax;Iu;Nb;Hb;CMPW	$92, R6;AeL;CBNZW	R6, as;Df;Js;as:;Ch;Ei;At;Gd;Tc;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Cq;Gk;Nb;at:;CBNZW	R6, av;Sl;MOVBU	(R4)(R6), R7;BeZ;CMPW	$40, R8;BEQ	au;Akz;MOVB	R9, (R4)(R6);Mt;ADD	R7<<2, R9, R7;AeD;Aw;Bia;Ik;Jn;Ch;Ei;Bko;Abo;AeQ;Er;Fm;Cj;Gq;Zf;Ai;At;Am;Ar;Ah;Aa;Ay;AlX;AfB;Bx;ApT;BLS	ap;Ii;au:;Ei;ApQ;CSET	NE, R0;Dg;Bt;av:;At;Im;Ii;aw:;At;Im;Ii;ax:;At;Im;ay:;Cl;Bu;Dg;Bt;az:;Ad;Ac;b0:;Ab;b1:;Bf;Bd;Ad;Ac;b2:;Ab;b3:;MOVW	76(RSP), R10;ADD	$4, R10, R10;Pu;Aq;AbL;AlW;Eq;Aap;Sk;Po;Ar1;b4:;Avk;Aj9;Au;TBZ	$63, R4, b5;Amy;Av;Al;Aj;Ak;Pu;Aq;Sk;Aad;AbL;Me;AlW;Tn;Cs;Aa;b5:;MOVW	(R5)(R8), R10;MOVWU	R7, R11;Be5;Afp;Uh;AgF;Au;Bb;Uq;Lq;BHS	b7;Ea;Cx;Fs;Ek;BNE	b6;Ai;Bl;Ar;Ah;Aa;Ay;AgS;Ahd;Qn;Wv;Fh;Alq;BHI	b3;AsD;MOVB	ZR, (R3)(R5);Pu;Ar;MOVD	$64, R3;Af;An;Bp;Wj;Ba;AiE;Iq;b6:;Bf;Bd;Ad;Ac;b7:;Ab;Fa

TEXT ·Fn58(SB), $128-28
Dl;Dj;Dm;Dw;Ep;Ki;AvS;Al;Aj;Ak;Aq;Bg;Bi;Aa;a0:;Cr;Awp;As;Gr;CBNZW	R5, a5;Aoh;AmC;Hb;Apz;Df;Ew;a1:;Ln;Bh;Gd;Tc;Af;An;Gb;Bq;Bc;Br;Aik;Ez;Sa;Ae;Aq;Bg;Jw;Fw;a2:;CBZW	R6, ae;Avy;Zx;Hx;Abg;AeB;Ao;Bek;AaX;Ao;Pr;Ym;Fo;Sf;Abo;BHS	c2;ADD	R4<<4, R7, R4;Cx;Cj;Lb;BNE	c1;AsA;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, a3;Df;Gc;a3:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;a4:;CBZW	R6, aa;Mk;a5:;Aga;Bu;Dg;Bt;a6:;Yn;TBZ	$63, R1, a7;AiR;Al;Aj;Ak;Xa;Fw;Bi;Aa;a7:;AiE;Np;Ou;Cl;Ff;Ed;BHS	c0;Ec;Ap;Cj;Cf;Zh;Ai;Am;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, a8;Df;Ig;a8:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;a9:;CBNZW	R6, a6;aa:;Am;Qd;Ao;Ej;Au;Bb;It;Di;AeY;Ck;Ap;Hl;Ct;BNE	bx;Bz;Bw;Aa;Dq;Iw;MOVW	(R2)(R3), R1;SUB	$35, R1, R4;Db;CMPW	$57, R4;BHS	ab;Bm;MOVD	$72057594037931137, R6;LSR	R4, R6, R4;TBNZ	$0, R4, al;ab:;SUB	$48, R1, R4;AcW;BHS	ac;Wz;Ip;ac:;AvI;Hk;Af;Dh;App;Bq;Ba;Cn;Qo;Ez;Alu;At;Cq;Iw;ad:;CBNZW	R4, an;Vh;CMPW	$58, R4;AcD;Bg;Pn;Bd;Aq;Fw;ae:;ADD	$1, R3, R3;Bs;AfC;Zj;Ae1;Agz;CBNZW	R3, af;Iz;Kc;af:;Vz;Bb;Gd;Cq;Af;An;Gb;Bq;Bc;Br;Aik;Ez;Sa;Ae;Aq;Gk;Fw;ag:;CBZW	R3, b1;AaW;Bs;BcU;Qj;ah:;AiE;MOVW	(R2)(R4), R6;Ce;Cu;Zt;Oa;AeQ;Lp;Es;Cj;Lc;Zf;Ai;Am;Ar;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, ai;Df;Ih;ai:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;aj:;CBZW	R6, ak;Cm;Jr;ak:;Am;ADD	$24, R1, R6;Ao;Bdr;Hh;al:;Eh;Cc;am:;Bb;Fi;Dg;Bt;an:;Cu;Cz;Dg;Bt;ao:;Ai;At;Am;Ar;Ah;Aa;Ay;Bn;Am;Fw;BbP;ap:;Au;TBZ	$63, R4, aq;AiR;Av;Al;Aj;Ak;Am;Xa;Fw;BbP;Cs;Aa;aq:;Anb;CMPW	$59, R7;BEQ	au;CMPW	$125, R7;BEQ	at;Ej;Au;Bb;Kh;Ed;AeP;Ck;Ap;Oi;Ct;Wh;Bz;Bw;Ba;Ge;Ax8;Iu;Fw;Hb;CMPW	$123, R6;AcG;AbW;Pr;Ch;Ei;AzM;Hr;Abc;Er;Fm;Cj;Gq;Oy;Mz;ar:;At;Eq;Fb;as:;At;Cm;Ey;Jr;at:;Cm;Jr;au:;Cm;Jr;av:;Ad;Ac;aw:;Ab;ax:;Ae;Av;Ad;Ac;ay:;Ab;az:;Ee;Ad;Ac;b0:;Ab;b1:;Agz;CMPW	$58, R3;Aa7;Ix;Cm;Jr;b2:;AaW;Bs;Atp;Ou;Cl;Ff;Hr;BHS	bp;Axz;Cx;Cj;Lb;BNE	bo;BcU;Ai;Bl;Ar;Ah;Aa;Ay;AbX;Dc;Bx;AyP;Mw;Cm;En;Jr;b3:;Am;Aey;As;Do;Jc;Cu;Ku;Di;BHS	bn;Hf;Ap;Qy;Dn;BNE	bm;Bz;Bw;Aa;Dq;Am;ADD	$4, R1, R3;Bs;Bn;Ia;MOVH	R5, (R2)(R3);Iw;Vi;Df;Lv;b4:;Ai;Am;Ar;Ah;Aa;Dq;Iw;Vi;Bn;Abs;Gw;Am;b5:;MOVW	R6, 72(RSP);Au;BjA;Ar9;An0;Av;Al;Aj;Ak;Am;Xb;Iw;Aco;MOVW	72(RSP), R6;Cs;Aa;b6:;CMPW	$59, R5;Aa8;CMPW	$125, R5;Aa8;Ahh;As;BeI;Au;Bb;Kh;Rw;BHS	bl;Ea;Cx;Vf;Ek;BNE	bk;Bz;Bw;Ba;Cn;Cy;CBNZW	R0, ba;Sx;Do;Au;Gf;Aqv;Di;BHS	bj;Ck;Fm;Cj;Gq;BNE	bi;Ai;At;Am;Ar;Ah;Aa;Ay;AbX;Dc;Bx;CMPW	$123, R5;CSET	NE, R7;AjQ;ORR	R7, R8, R7;TBZ	$0, R7, b9;Abs;CSET	NE, R7;ORR	R7, R8, R7;TBZ	$0, R7, b8;AcX;Aft;TSTW	R8, R7;AcP;Am;En;AsJ;Cq;Iw;Lv;b7:;Sx;Do;Co;Cl;Ff;Ed;BHS	bh;Ec;Ap;Cj;Cf;BEQ	b4;Se;b8:;Sx;Do;Co;Cl;Ff;Ed;AeT;Ec;Ap;Cj;Cf;Zg;Ai;Am;Ar;Ah;Aa;Dq;Iw;Vi;Bn;AcX;CSET	EQ, R6;Am;Lv;b9:;Eh;En;Jr;ba:;At;Am;Cq;bb:;ADD	$24, R1, R3;Bs;Agu;Au;Bb;Ex;Dn;BHS	bd;Ck;Ap;Oi;Ct;BNE	bc;Bz;Bw;Dg;Bt;bc:;Ae;Av;Ad;Ac;bd:;Ab;be:;Ae;Ad;Ac;bf:;Ab;bg:;Ae;Ad;Ac;bh:;Ab;bi:;Ad;Ac;bj:;Ab;bk:;Bf;Bd;Ad;Ac;bl:;Ab;bm:;Ae;Bd;Ad;Ac;bn:;Ab;bo:;Bf;Ad;Ac;bp:;Ab;bq:;Aq;Av;Ey;BbR;br:;Fu;TBZ	$63, R1, bs;MOVD	R4, 104(RSP);Al;Aj;Ak;Aq;BbR;Ht;Fw;Bi;Aa;bs:;Atp;Ou;Cl;Ff;Hr;AcM;Axz;Cx;Cj;Lb;Afc;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Fw;Ka;CBNZW	R2, bt;Df;Ks;bt:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Fw;bu:;CBNZW	R6, bq;Aq;Av;Ey;Ml;bv:;Bf;Ad;Ac;bw:;Ab;bx:;Ae;Av;Ad;Ac;by:;Ab;bz:;Ae;Ad;Ac;c0:;Ab;c1:;Bf;Ad;Ac;c2:;Ab;Fa

TEXT ·Fn71(SB), $336-28
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AaB;MOVW	R6, 136(RSP);Aks;Tr;ADD	$7, R3, R7;Aw;AhY;Uk;We;Aoi;Qm;Afg;ADD	$3, R3, R8;Ax;Qm;CBZW	R8, a4;a1:;MOVD	R7, 296(RSP);Yl;AsG;On;CBNZW	R9, a2;Ha;Cp;a2:;Dz;Bh;Gd;Ab6;Af;An;Gb;Bq;Bc;Af5;Xf;Ez;Gw;Ae;Ag;Aq;Bg;Amg;Of;Agj;Anw;a3:;CBZW	R9, at;AaZ;Be;BdL;Hh;a4:;ADD	$4, R1, R3;Bs;Aji;CBZW	R7, an;Awb;Aw;Vm;Au;Bb;Aqs;Afi;BHS	am;Ea;Cx;Qy;Ek;Ae5;MOVD	R3, 296(RSP);MOVD	R7, 288(RSP);Ai;Bl;Ah;Aa;Dq;Ts;MOVWU	R3, R4;Db;Xx;CBZW	R1, a7;Pz;Ao;Pq;Amg;BeJ;ADD	R7<<4, R6, R6;SUB	$16, R6, R6;Ao;Pq;CMPW	$99, R6;Ae1;MOVD	$1804787, R6;Mk;a5:;MOVD	$1804834, R6;a6:;MOVD	R4, 296(RSP);MOVW	R6, 152(RSP);AbK;MOVD	$7, R8;CSEL	EQ, R7, R8, R7;MOVW	R7, 148(RSP);ADD	$8, R3, R8;ADD	$8, R3, R9;Ax;BdD;Be;MOVD	R9, 272(RSP);Hm;Jp;a7:;ADD	$4, R3, R1;Bj;MOVD	$7, R3;MOVH	R3, (R2)(R1);Eh;a8:;MOVW	136(RSP), R2;MOVW	R2, 64(R0);Cu;Fi;Dg;Bt;a9:;Ft;Lm;Li;Bbq;AdA;Bd;Eq;Ts;aa:;MOVW	R10, 236(RSP);Ce;TBZ	$63, R5, ab;MOVW	R1, 144(RSP);MOVD	R2, 304(RSP);Bd;Al;Aj;Ak;MOVW	144(RSP), R1;MOVD	304(RSP), R2;Ft;MOVW	236(RSP), R10;Fn;Aa;ab:;ADD	R10, R6, R3;Bs;MOVB	(R2)(R3), R3;MOVW	R3, 132(RSP);Ag8;Bh;Ci;Af;An;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn68(SB);Bq;Bc;Br;By;MOVW	132(RSP), R6;CMPW	R6, R0;AeH;Ame;Pr;Ce;Jk;AhQ;Hr;BHS	ak;Hv;Kg;Cj;Gq;Ae4;Gs;Ae;Am;Ar;Ga;Aa;Ay;Bn;Aiz;Do;Au;Bb;It;Di;BHS	ai;Ck;Ap;Gz;Cf;Ae3;Bz;Am;Bw;Aa;Dq;Dx;Cm;Ip;ac:;MOVW	236(RSP), R6;AaS;Lm;Aqh;AeJ;Li;AgB;Ce;Jk;AzS;AcV;Yy;Hv;Kg;Cj;Gq;Pa;MOVW	R6, 140(RSP);Gs;Ae;Am;Ar;Ga;Aa;Dq;Dx;AjB;ad:;Bbt;Acb;CBNZW	R5, a9;Eq;Ts;If;ae:;Ae;Ts;Gg;If;af:;Ad;Ac;ag:;Ab;ah:;Ae;Ad;Ac;ai:;Ab;aj:;Ad;Ac;ak:;Ab;al:;Bf;Bd;Ad;Ac;am:;Ab;an:;Eb;Cm;Dd;ao:;Ag;Aq;Anw;Amg;Nl;Aiy;Eq;Bg;ap:;Au;TBZ	$63, R4, aq;MOVD	R5, 304(RSP);Av;Al;Aj;Ak;Ag;Aq;Bg;MOVD	304(RSP), R5;Anw;Amg;Of;Aiy;Cs;Aa;aq:;Aav;Au;Bb;Uq;Lq;BHS	du;Ea;Cx;Fs;Ek;BNE	dt;Ai;Bl;Ci;Ah;Aa;Ay;Bn;Aiz;Ka;Ayc;Df;Kr;ar:;Dz;Bh;Gd;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Ae;Bv;Cc;Aiz;as:;CBNZW	R6, ao;Ag;Aq;Anw;Amg;Nl;Eq;Bg;at:;On;CBZW	R9, b7;CMPW	$47, R9;Rt;CMPW	$60, R9;BEQ	ay;Aoi;Qm;CBZW	R8, av;MOVBU	(R5)(R7), R3;CBNZW	R3, an;Dz;Bh;Bi5;Af;An;Ax5;Aa;Ay;Gi;Bi4;As;SUB	$8, R4, R6;Ao;Fh;Nq;AdU;Ava;CBZW	R6, au;MOVD	R3, 304(RSP);MOVW	R5, 120(RSP);SUB	$4, R4, R8;Ax;Acc;MOVW	R8, 124(RSP);Ha;JMP	cv;au:;CBZW	R5, ct;SUB	$8, R5, R4;Bm;AfO;Aej;AcA;Hj;LSL	R4, R6, R4;Rr;Cl;SUB	R4, R5, R1;Act;Zu;Pw;Aa0;Af;An;Bp;Fy;Dr;Bbc;Bf;Gi;Auw;AbE;av:;ADD	$3, R3, R3;Bs;Ac8;CBNZW	R3, aw;Eb;Cm;Dd;aw:;MOVBU	(R5)(R7), R3;CBZW	R3, ax;Eb;Cm;Dd;ax:;Dz;Bh;Bi5;Af;An;Ax5;Aa;Ay;Gi;Bi4;As;SUB	$8, R4, R6;Ao;Fh;Nq;AdU;Au9;CBZW	R6, bx;MOVD	R3, 320(RSP);BhY;Fd;Zq;ay:;Awb;Aw;Vm;Au;Bb;AbG;Zi;AcM;Ea;Cx;Qy;Ek;Afc;MOVD	R7, 296(RSP);Ai;Bl;Ah;Aa;Dq;Dx;Am;Rs;Bm;BeG;Ch;Bh;Alv;CMP	R5, R2;BHS	bu;Axv;Ap;Fs;Dn;BNE	bt;Asm;Ai;Ar;Ah;Aa;Ay;Af3;Dc;Bx;CMPW	$33, R5;BEQ	b0;Aoc;ADD	$6, R4, R4;Bm;MOVBU	(R3)(R4), R3;Zj;BEQ	az;Mr;Cm;Dd;az:;Ag;Aq;En;Lw;b0:;Bbr;Do;Co;Cl;Ff;Ed;AeX;Ec;Ap;Cj;Cf;AcR;Ai;Am;Ar;Ah;Aa;Ay;Af3;Dc;Bx;AcY;BEQ	b1;Mr;Cm;Dd;b1:;Bbr;Do;Co;Cl;Ff;Ed;AeW;Ec;Ap;Cj;Cf;Abn;Ai;Am;Ar;Ah;Aa;Ay;Af3;Dc;Bx;AcY;BNE	b2;Cm;Sd;b2:;Mr;Cm;Dd;b3:;ADD	$5, R3, R3;Bs;Ac8;Zj;Ae6;AaW;Bs;AgE;Au;Bb;Kh;Rw;AeS;Ea;Cx;Fs;Ek;Ae8;MOVD	R3, 296(RSP);Ai;Bl;Ar;Ah;Aa;Ay;Af3;Ok;Db;CMPW	$62, R4;BEQ	b4;Cm;Dd;b4:;Bbt;Np;Fx;Bb;Ex;Dn;BHS	ba;Ck;Ap;Cj;Cf;Wi;Ai;Am;Ar;Ah;Aa;Ay;Gv;ADD	$4, R4, R5;As;Bx;Anb;CBNZW	R7, b5;Mr;Eh;Dd;b5:;SUB	$1, R7, R2;MOVW	R2, (R3)(R5);Bm;Ok;ADD	R2<<4, R4, R2;MOVWU	R2, R4;Ok;CMPW	$126, R4;BNE	b6;Ow;Cd;MOVW	(R3)(R2), R1;CBZW	R1, b6;Aon;Hk;Af;Dh;Ny;Ba;Cn;Aij;At;b6:;Aq;Ow;Cd;MOVD	$5, R4;MOVH	R4, (R3)(R2);Mr;Eh;Dd;b7:;AkJ;Bs;Ac8;Zj;Ae6;b8:;Dz;Bh;Af;An;CALL ·Fn74(SB);Bq;Bc;By;Bi;Ae;Dd;b9:;Ae;Ad;Ac;ba:;Ab;bb:;Bf;Bd;Ad;Ac;bc:;Ab;bd:;AtM;ADD	$1, R5, R1;be:;Bg6;Jc;TBZ	$63, R5, bf;MOVD	R3, 304(RSP);Bd;Al;Aj;Ak;AtJ;ArF;Af3;Fn;Aa;bf:;MOVD	280(RSP), R6;Ej;Ce;Cu;Zt;Ed;BHS	bo;Hf;Ap;Fs;Dn;AcQ;Ai;Am;Ar;Ah;Aa;Ay;Af3;Dc;Bx;AcY;BEQ	bd;CMPW	$62, R5;Rv;AtM;CMPW	$2, R5;BHS	bg;Cm;Sd;bg:;Am;ADD	$4, R1, R4;Bm;Aq4;Beb;Amf;Np;AaQ;Bb;Ex;Dn;AeV;Ck;Ap;Fj;Ct;Afb;Ai;Ar;Ah;Aa;Ay;Bn;Bbu;Do;Au;Bb;Ex;Dn;BHS	bk;Ck;Ap;Gz;Cf;BNE	bj;Bz;Am;Bw;Aa;Db;Eh;Dd;bh:;CBZW	R5, bi;Cm;Sd;bi:;En;Anw;Fb;bj:;Ae;Ad;Ac;bk:;Ab;bl:;Ae;Av;Ad;Ac;bm:;Ab;bn:;Ae;Bd;Ad;Ac;bo:;Ab;bp:;Ae;Ad;Ac;bq:;Ab;br:;Ae;Ad;Ac;bs:;Ab;bt:;Ae;Bd;Ad;Ac;bu:;Ab;bv:;Bf;Bd;Ad;Ac;bw:;Ab;bx:;CBZW	R5, by;SUB	$8, R5, R4;Bm;AfO;Aej;AcA;Hj;LSL	R4, R6, R4;Rr;Cl;SUB	R4, R5, R1;Act;Zu;Pw;Aa0;Af;An;Bp;Fy;Dr;Bbc;Bf;Gi;Aci;by:;AhD;CSET	NE, R1;AdK;Dd;bz:;Jy;AdB;Nl;Xo;c0:;MOVW	R8, 96(RSP);Akp;AvU;Al;Aj;Ak;Bby;Gi;Ack;Aci;AnU;Bi;Aa;c1:;Aq0;ADD	R7, R8, R9;MOVW	R9, 188(RSP);Hm;JMP	c3;c2:;Nx;c3:;Fu;TBZ	$63, R1, c4;MOVW	R10, 80(RSP);Al;Aj;Ak;Bby;Gi;Ack;Aci;Aq0;AnU;AgP;BgP;Bi;Aa;c4:;ADD	R10, R8, R11;ADD	R7, R11, R11;Ca;Sg;CBNZW	R11, c2;CMPW	R6, R10;BEQ	c5;Mc;In;JMP	cb;c5:;Mc;In;JMP	c7;c6:;Ov;Mv;Co;c7:;Fu;TBZ	$63, R1, c8;MOVW	R5, 232(RSP);MOVW	R9, 228(RSP);MOVW	R6, 224(RSP);Al;Aj;Ak;BfN;Bby;Gi;Bgy;MOVW	224(RSP), R6;Tk;AnU;MOVW	228(RSP), R9;Bi;Aa;c8:;CBZW	R6, c9;Ag5;AlD;MOVWU	R5, R11;Sg;Bjs;CBZW	R10, c6;JMP	ca;c9:;Hm;ca:;CBZW	R10, cc;cb:;ADD	$20, R8, R5;AyD;Zh;BaD;AbC;cc:;BdT;ADD	R5, R8, R5;As;Nq;CMPW	$2500, R8;BEQ	ce;CBZW	R2, cd;MOVW	R5, 128(RSP);AvM;Bm;AfO;Aej;AcA;Ia;AlA;Tx;Cu;SUB	R4, R2, R1;Act;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Ay;Ki;Gi;At5;Tk;cd:;Ar;Df;JMP	cf;ce:;Jy;cf:;Gm;ADD	$4, R8, R9;Be;Atg;CBZW	R10, ci;Ax;MOVW	(R3)(R8), R11;Aw8;Bi7;Ca;As9;CMPW	R11, R5;BNE	ch;MOVW	R2, 196(RSP);MOVW	R5, 64(RSP);Wn;BNE	cl;SUB	$8, R10, R11;Ca;As9;CMPW	R11, R6;BNE	cg;MOVD	R3, 312(RSP);MOVD	R9, 296(RSP);AsG;Bi3;Az;As8;BcB;Afv;cg:;Si;Ws;ch:;Si;Ws;ci:;Si;cj:;Avq;AkI;Ax;MOVH	R6, (R3)(R8);Wn;BEQ	ck;Jy;AdB;Qk;ck:;Jy;Xo;AdB;Zp;cl:;MOVW	(R3)(R9), R6;Co;MOVW	R6, (R3)(R9);Acc;ADD	R6<<4, R8, R6;MOVWU	R6, R8;Acc;Ayz;BNE	cm;AoT;Ao;AdU;CBZW	R6, cm;Aer;Hk;Bo;Af;Dh;Ny;Aa;Ay;Ki;MOVW	196(RSP), R2;Gi;Aum;Tk;cm:;MOVD	$3, R6;Ws;cn:;Nx;Ahb;Co;co:;Fu;TBZ	$63, R1, cp;MOVW	R10, 164(RSP);BhG;MOVW	R6, 156(RSP);Al;Aj;Ak;Bgc;MOVD	312(RSP), R3;Gi;Aum;MOVW	156(RSP), R6;Tk;Of;Mo;MOVW	164(RSP), R10;MOVW	196(RSP), R11;Bi;Aa;cp:;CBZW	R6, cq;Avw;Bag;Biw;AqH;SUB	R12, R13, R12;CBZW	R12, cn;El;cq:;Ra;cr:;CBZW	R12, cs;Amq;Si;Ws;cs:;Amq;JMP	cl;ct:;AhD;CSET	NE, R1;AdK;Dd;cu:;Jy;AdB;Vc;Xo;cv:;Aoa;Akp;TBZ	$63, R1, cw;Al;Aj;Ak;ArF;Gi;AtX;Auw;Ps;Aus;Bi;Aa;cw:;Aq0;ADD	R7, R9, R10;MOVW	R10, 184(RSP);Xv;JMP	cy;cx:;Yq;cy:;Fu;TBZ	$63, R1, cz;MOVW	R11, 76(RSP);Al;Aj;Ak;ArF;Gi;AtX;Auw;Aq0;Ps;Aus;MOVW	184(RSP), R10;AaC;Bi;Aa;cz:;ADD	R11, R9, R12;ADD	R7, R12, R12;Bk;Bag;CBNZW	R12, cx;Als;BEQ	d0;Mc;In;Zr;d0:;Mc;In;JMP	d2;d1:;Ov;Nx;Co;d2:;Fu;TBZ	$63, R1, d3;MOVW	R5, 220(RSP);MOVW	R10, 216(RSP);MOVW	R6, 212(RSP);Al;Aj;Ak;Tl;ArF;Gi;MOVW	220(RSP), R5;Aug;Mf;Ps;Aus;MOVW	216(RSP), R10;Bi;Aa;d3:;CBZW	R6, d4;MOVWU	R10, R11;Sg;MOVWU	R5, R12;Bag;SUB	R11, R12, R11;CBZW	R11, d1;JMP	d5;d4:;Xv;d5:;CBZW	R11, d7;d6:;ADD	$20, R9, R5;AyD;BNE	cu;BaD;JMP	d9;d7:;BdT;ADD	R5, R9, R5;As;Nq;CMPW	$2500, R9;BEQ	d9;CBZW	R2, d8;MOVW	R5, 180(RSP);AvM;Bm;AfO;Aej;AcA;Ia;AlA;Tx;Cu;SUB	R4, R2, R1;Act;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Ay;Ki;Gi;MOVW	180(RSP), R5;Mf;d8:;Ar;Df;Fd;JMP	da;d9:;Jy;da:;Mt;Ag5;ADD	$4, R9, R11;Ca;MOVW	(R3)(R11), R12;Av1;ADD	$8, R9, R9;Be;MOVW	(R3)(R9), R14;MOVW	(R3)(R10), R15;Ap8;BHS	dk;MOVD	R10, 296(RSP);MOVD	R11, 288(RSP);BdL;Au7;MOVW	R2, 176(RSP);MOVW	R6, 168(RSP);Bih;Axe;Ap8;CSINC	HI, R14, R12, R14;CMPW	$8, R14;MOVD	$8, R16;CSEL	HI, R14, R16, R14;MOVW	R14, 204(RSP);LSL	$4, R14, R16;CBZW	R15, dg;CBZW	R16, df;MOVW	R15, 108(RSP);MOVW	R16, 116(RSP);SUB	$8, R15, R12;Bk;MOVD	(R3)(R12), R12;MOVW	R12, R13;AkV;Zz;AzX;MOVW	R13, R17;MOVD	R17, 264(RSP);SBFIZ	$4, R14, $28, R19;ADD	R17, R19, R19;AwD;LSR	$5, R12, R21;MOVD	R21, 256(RSP);MOVW	R21, R22;ADD	R17, R22, R22;MOVD	R22, 248(RSP);AkH;SUB	R13, R15, R24;MOVW	R24, 192(RSP);Alp;Ur;BjY;Alo;CSEL	HI, R20, R13, R20;CMPW	R23, R13;CSEL	LO, R23, R13, R13;AyJ;BLS	db;MOVD	$65539, R23;ADD	R13, R23, R13;BjE;Ag7;ADD	R20, R23, R20;BlH;AvG;Ahv;Ahi;Aq1;SUB	R13, R23, R13;Cb;Wy;LSL	R13, R25, R13;ApD;AoI;AvO;Dy;LSL	R20, R25, R20;Alo;BEQ	de;JMP	dc;db:;AvG;ApD;CBZW	R20, dc;Ag7;AoI;Aq1;AvO;Dy;Wy;LSL	R20, R25, R20;Ahv;Ahi;SUB	R13, R23, R13;Cb;LSL	R13, R25, R13;Alo;BEQ	de;dc:;MOVD	R12, 240(RSP);Ln;Bh;AdE;Bcd;Af;An;Gp;Bq;Bc;Br;By;CBZW	R0, dd;Ro;Aix;Ox;AmI;Adt;Ad8;Lt;Abv;CBZW	R7, dp;MOVD	R4, 320(RSP);MOVW	R7, 200(RSP);Fd;Km;JMP	dr;dd:;Ago;AfL;Yj;Bu;JMP	dn;de:;MOVW	R24, R13;Axj;JMP	do;df:;Aer;Hk;AiN;Af;Dh;Ny;Ba;Iu;Qo;Iy;Bu;JMP	dn;dg:;MOVW	R12, 208(RSP);AuS;Ln;Bh;ADD	$16, R16, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, dh;Ago;AfL;Yj;Auf;Cm;JMP	di;dh:;AwQ;Bj;Auf;UBFIZ	$9, R2, $28, R6;BiK;Bdj;AkC;di:;Aed;MOVW	208(RSP), R6;dj:;Aai;BhE;MOVD	296(RSP), R2;Bg4;MOVW	176(RSP), R2;Mf;Auc;Mb;BbS;MOVD	R1, R15;MOVD	R6, R12;Bd;Ae;Yg;Bgf;Bv;Gi;dk:;MOVW	R13, (R3)(R11);ADD	R12<<4, R15, R9;Awd;Az;MOVW	R8, (R3)(R10);ADD	$8, R9, R8;Ax;MOVW	R6, (R3)(R8);ADD	$4, R9, R6;Ao;MOVW	R2, (R3)(R6);BiG;MOVW	R5, (R3)(R2);CMPW	$106, R5;BNE	dl;Aq;Ow;Cd;AqT;MOVH	R5, (R3)(R2);Jy;AdB;AbE;dl:;CMPW	$99, R5;BEQ	dm;Aq;Ow;Cd;MOVH	ZR, (R3)(R2);Jy;AdB;AbE;dm:;Aq;Ow;Cd;Ia;MOVH	R5, (R3)(R2);Jy;AdB;AbE;dn:;MOVD	288(RSP), R7;MOVW	(R4)(R7), R6;Aov;Auf;Bi;AmP;JMP	dj;do:;SUB	$8, R13, R15;Cw;AND	$31, R12, R12;UBFIZ	$4, R14, $28, R16;ORR	R16<<5, R12, R12;MOVD	R12, (R3)(R15);Ey;Ev;Ds;MOVD	R13, R0;JMP	dn;dp:;Fx;Fc;Ae;MOVW	192(RSP), R1;MOVD	248(RSP), R2;MOVD	240(RSP), R3;Af;An;Bp;Fy;Aa;Ay;Ki;MOVW	176(RSP), R2;Gi;Yg;Bgf;Mf;Auc;Aiy;MOVD	296(RSP), R10;Mb;Bbl;MOVW	204(RSP), R14;St;JMP	do;dq:;Nl;Ev;dr:;Nw;TBZ	$63, R1, ds;MOVW	R8, 68(RSP);Ae;Al;Aj;Ak;Bc;MOVD	320(RSP), R4;Xj;MOVW	200(RSP), R7;MOVW	68(RSP), R8;Km;Bi;ds:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	dq;Ev;JMP	dp;dt:;Bf;Bd;Ad;Ac;du:;Ab;Fa

TEXT ·Fn74(SB), $208-20
Dl;Dj;Dm;Dw;Dx;Yp;De;Al;Aj;Ak;Ag;Aq;Ds;Aa;a0:;Cr;AnJ;Au6;Bi9;Px;AkF;Ao;Bdo;Tg;Ayg;Akj;Aat;CMPW	$47, R7;Ue;Ha;Ll;Dd;a1:;Ha;Cp;a2:;Ag2;Vl;ADD	R7<<4, R9, R9;Avv;Ajd;SUB	$16, R9, R9;AyO;Oz;a3:;AaY;Aw;Jn;Ch;Bh;Jh;Hr;BHS	c4;Er;Ap;Fj;Ct;Afe;Avj;Ai;Bl;Ar;Ah;Aa;Dx;Aq;Anv;Aeb;Wz;Dd;a4:;CBZW	R9, a7;Ag5;Ajd;CMPW	$22, R10;BLS	a5;Ll;Dd;a5:;Jd;Gl;MOVW	(R4)(R8), R6;ADD	R7<<4, R6, R6;MOVWU	R6, R7;Aat;CMPW	$126, R7;BNE	a6;AoT;Ao;Be0;CBZW	R1, a6;Aet;Hk;Af;Dh;Ny;Ba;Iu;Ge;At;Aq;Anv;a6:;AkG;Bj;MOVD	$6, R2;MOVH	R2, (R4)(R1);Eh;Eo;a7:;Ha;Ll;a8:;MOVW	R9, 116(RSP);MOVW	R4, 104(RSP);Ch;Bh;SUB	$12, R5, R1;Af;An;Ax5;Aa;Ay;Gi;SUB	$8, R4, R5;As;Bx;Nq;BhY;CBNZW	R5, a9;Am;AoD;Aw;Nr;Co;Cl;Ff;Ed;BHS	c2;Ec;Ap;Xs;Di;BNE	c1;Bz;Bw;Ba;Cn;Cy;CBZW	R0, aa;At;Ack;Kk;Gi;a9:;Amu;SUB	$12, R4, R7;Aw;Aas;MOVW	R7, 120(RSP);Bi;Bu;Ld;aa:;Anv;SUB	$12, R5, R6;Ao;AdU;CBNZW	R6, ab;At;Bv;Cm;Eo;ab:;SUB	$8, R6, R5;As;MOVD	(R3)(R5), R3;AaJ;Ud;Kv;AzY;Au;Gf;SUB	R5, R6, R1;An2;Zu;Pw;ADD	R4, R5, R4;At;Gg;Af;An;Bp;Fy;Dr;Ph;Bf;Gk;Cm;Anv;ac:;AgY;Bh;Fi;Nv;Bt;ad:;MOVD	R2, R7;Ee;AmQ;ae:;AuC;Co;TBZ	$63, R6, af;Fi;Bo;Al;Aj;Ak;AdR;Qr;Gi;Ack;AgM;Eu;Ann;af:;MOVD	$6371920, R8;ADD	R8, R0, R9;MOVW	R9, 148(RSP);Hm;Kd;ag:;Nx;ah:;Co;TBZ	$63, R6, ai;Bhb;Fi;Bo;Al;Aj;Ak;AdR;Qr;Gi;Ack;AgM;MOVD	$6371920, R8;MOVW	148(RSP), R9;Rg;Eu;Ann;ai:;ADD	R10, R0, R11;ADD	R8, R11, R11;Ca;Sg;CBNZW	R11, ag;Aqg;BEQ	aj;Jx;Nl;Hh;aj:;Jx;Nl;Jq;ak:;Ko;Mv;Ce;al:;Co;TBZ	$63, R6, am;Avc;Aoa;MOVW	R5, 84(RSP);Fi;Bo;Al;Aj;Ak;AdR;Tl;Qr;Gi;AjU;Mf;Anq;Aus;Eu;Ann;am:;CBZW	R5, an;Ag5;AlD;MOVWU	R7, R11;Sg;Bjs;CBZW	R10, ak;Hy;an:;Hm;ao:;CBZW	R10, aq;ap:;ADD	$20, R0, R5;AyD;Ru;BaD;Kr;aq:;BdT;ADD	R5, R0, R5;As;Nq;CMPW	$2500, R0;BEQ	as;Ayc;Ar;Fd;Kr;ar:;Aj5;AvM;Bm;AfO;Aej;AcA;Ia;AlA;Jc;Bda;SUB	R4, R2, R5;Act;Ac6;Py;Axy;Fi;Bd;Af;An;Bp;Fy;Aa;Ay;Bx;Bi;Gi;AaF;Ar;Fd;as:;MOVW	R5, 132(RSP);MOVW	R2, 128(RSP);Amu;BfF;Ax9;AtR;CBZW	R0, ba;MOVWU	R0, R7;Aas;CMPW	$83, R7;BLE	ay;SUB	$84, R7, R8;Ak8;BLE	ax;Afn;Zd;Bh6;MOVD	$-104, R8;AbA;at:;CMPW	$7, R8;BLE	ba;SUB	$92, R7, R8;Ak8;BHI	au;SUB	$92, R5, R8;Afn;AeY;Is;au:;SUB	$117, R7, R8;CBZW	R8, aw;SUB	$118, R7, R9;Afl;Ae0;Ale;Abk;CMPW	$121, R5;Rt;Wn;Ae9;Qh;av:;CMPW	$113, R7;Ae7;aw:;SUB	$117, R5, R8;CBZW	R8, b3;SUB	$118, R5, R9;Afl;BLS	by;Ale;Rt;CMPW	$113, R5;Rt;Qk;ax:;CBNZW	R8, ba;CMPW	$84, R5;Rt;Wn;BEQ	az;Pc;ay:;CMPW	$49, R7;BLE	b0;SUB	$63, R7, R8;CBZW	R8, br;SUB	$64, R7, R9;Mx;Ae0;Afn;AeM;CMPW	$50, R7;Aa7;CMPW	$73, R7;Ae7;CMPW	$73, R5;Rt;Wn;Ae9;az:;Apw;Pc;b0:;SUB	$40, R7, R8;CBNZW	R8, b1;CMPW	$5, R5;BEQ	bd;JMP	bt;b1:;SUB	$41, R7, R9;Mx;Ae0;Afn;Ui;b2:;Alf;Rt;CMPW	$50, R5;BNE	by;b3:;Ain;Atc;Ce;MOVW	R5, (R3)(R2);Avp;Cd;Ana;ADD	R5<<4, R2, R2;Aoh;Nq;Wn;BNE	b4;Ow;Cd;Ana;CBZW	R2, b4;AaP;MOVD	R3, 168(R1);Fi;Bl;Af;Dh;Ny;Ba;Cn;Aij;Bl;Gi;b4:;Aq;Ow;Cd;MOVD	$6, R7;MOVH	R7, (R3)(R2);Fi;Eb;Gy;Eh;Eo;b5:;Alc;AeM;Zo;b6:;Aae;MOVW	(R3)(R7), R9;CBZW	R9, ba;Acu;Az;BbW;Am7;ADD	R9<<4, R11, R11;Bi8;Biz;Am8;CMPW	R13, R5;BEQ	b7;At;Aby;b7:;Wn;Wi;SUB	$8, R11, R13;Cb;Am8;CMPW	R13, R8;BEQ	b8;At;Aby;b8:;Akd;MOVW	R12, 144(RSP);SUB	$12, R11, R11;Ca;As9;At;Un;b9:;Fi;Eb;Gy;Cm;Eo;ba:;Wn;Aa8;Fi;Eb;Gy;Cm;Eo;bb:;Apw;Fi;Eb;Gy;Cm;Eo;bc:;CBZW	R2, bd;AvM;Bm;AfO;Aej;AcA;Ia;AlA;Jc;Bda;SUB	R4, R2, R5;Act;Ac6;Py;Axy;Fi;Bd;Af;An;Bp;Fy;Dr;Nf;Av;Gi;bd:;Fi;Eb;Gy;Cm;Eo;be:;Yq;Ahb;Ty;bf:;Co;TBZ	$63, R6, bg;MOVW	R11, 172(RSP);MOVW	R2, 168(RSP);MOVW	R8, 164(RSP);Fi;Bo;Al;Aj;Ak;AdR;MOVW	168(RSP), R2;Qr;Gi;AgN;Aae;MOVW	164(RSP), R8;To;AfY;MOVW	172(RSP), R11;MOVW	144(RSP), R12;Eu;Ajv;bg:;CBZW	R8, bh;BiA;AqH;MOVWU	R11, R14;MOVBU	(R3)(R14), R14;SUB	R13, R14, R13;CBZW	R13, be;Ac4;bh:;Oj;bi:;CBNZW	R13, bm;Ar;bj:;CBNZW	R0, bk;Fi;Eb;Gy;Bl;Eo;bk:;AuX;SUB	$8, R0, R4;Bm;AfO;Aej;AcA;Ia;AlA;Jc;Bda;SUB	R4, R0, R5;Act;Ac6;Py;Axy;Fi;Bd;Af;An;Bp;Fy;Aa;Dx;Anv;Pv;Eo;bl:;SUB	$16, R12, R12;AsK;bm:;Co;TBZ	$63, R6, bn;MOVW	R9, 140(RSP);MOVW	R12, 160(RSP);Fi;Bo;Al;Aj;Ak;AdR;Qr;Gi;AgN;Aae;MOVW	140(RSP), R9;AfY;MOVW	160(RSP), R12;Eu;Ajv;bn:;MOVWU	R12, R8;Acc;CMPW	R8, R5;BEQ	bo;SUB	$1, R9, R8;CBNZW	R8, bl;Et;Zo;bo:;Vj;Ty;An5;MOVW	(R3)(R10), R7;Ahr;Aoj;Acc;Ayz;Abn;AeD;Aw;Aas;CBZW	R7, bp;Aon;MOVD	R2, 168(R1);Fi;Gh;Af;Dh;Ny;Aa;Ay;Bx;Ajv;AdR;Gi;AgN;bp:;Aep;AeD;Aw;MOVD	$6, R8;Ab9;Wn;BNE	bq;Ci;Kf;bq:;Fi;Eb;Gy;Eh;Eo;br:;Aep;ADD	$24, R7, R8;Ax;Ol;Co;MOVD	R6, 168(R1);LDP	40(R1), (R6, R8);Hg;BHS	bx;Ec;Fm;MOVD	Ty0(SB), R3;Jf;BNE	bw;Bz;Fi;Gh;Bw;Ba;Cn;Cy;CBZW	R0, bs;Bl;Oq;AgN;Kk;Gi;JMP	bt;bs:;Bl;Oq;AgN;Kk;Gi;Zo;bt:;Aae;Vj;Ty;An5;La;Aw;Aas;Ahr;Aoj;Acc;Ayz;BNE	bu;AeD;Aw;Aas;CBZW	R7, bu;Aon;MOVD	R2, 168(R1);Fi;Gh;Af;Dh;Ny;Aa;Ay;Bx;Bi;Oq;Gi;AgN;bu:;Aep;AeD;Aw;MOVD	$6, R8;Ab9;Wn;BEQ	bv;Fi;Eb;Gy;Eh;Eo;bv:;At;Ci;Kf;bw:;De;Ad;Ac;bx:;Ab;by:;SUB	$63, R7, R8;CBZW	R8, br;SUB	$64, R7, R9;Mx;Ae0;Afn;AeM;Alc;Ae7;Qj;bz:;Co;TBZ	$63, R6, c0;MOVW	R8, 156(RSP);Fi;Bo;Al;Aj;Ak;AdR;Oq;Qr;Gi;AgN;BfW;Ms;Eu;c0:;MOVD	·_consts+24(SB), R9;ADD	R9, R8, R9;Be;BeQ;CMPW	R9, R5;AeN;AkI;CBNZW	R8, bz;Qk;c1:;Ae;Bo;Ad;Ac;c2:;Ab;c3:;Ae;Av;Ad;Ac;c4:;Ab;Fa

TEXT ·Fn76(SB), $368-20
Dl;Dj;Dm;Dw;Ep;Bn;Je;Av;Al;Aj;Ak;Ag;Aq;Bg;Cs;Aa;a0:;Du;AkF;Ao;MOVD	R6, 296(RSP);Rd;CBZW	R7, a5;Ag2;AsG;MOVD	R1, R9;Cm;MOVD	$12, R10;Ew;a1:;ADD	$16, R10, R10;Ta;a2:;MOVW	R1, 140(RSP);MOVW	R10, 204(RSP);Au;TBZ	$63, R4, a3;MOVW	R7, 208(RSP);MOVD	R5, 304(RSP);Av;Al;Aj;Ak;AjB;Aq;Bg;MOVD	304(RSP), R5;Sv;MOVW	208(RSP), R7;Of;Mt;MOVW	204(RSP), R10;Cs;Aa;a3:;MOVW	(R5)(R8), R11;ADD	R10, R11, R11;SUB	$12, R11, R12;Bk;Ti;Ayy;Oz;SUB	$8, R11, R12;Bk;Be7;CBZW	R13, a4;MOVW	R11, 200(RSP);MOVD	R12, 280(RSP);SUB	$8, R13, R6;Ao;Aq8;AaJ;Ud;Hj;AqD;Au;Bb;SUB	R5, R13, R1;An2;Zu;Pw;Aa0;Af;An;Bp;Fy;Aa;Du;MOVW	200(RSP), R4;SUB	$4, R4, R4;Bm;Bx;MOVD	ZR, (R5)(R4);Amf;Bio;Bbt;Anf;AjB;Aq;Bg;Of;Mt;MOVW	204(RSP), R10;En;Sv;a4:;ADD	$1, R1, R11;CMPW	R11, R7;BHI	a1;Io;a5:;Aob;CBZW	R3, ac;Akj;AkN;Ax;AsG;On;ADD	$2, R2, R10;Az;Am2;MOVD	R10, R11;AuL;Bep;Ac2;BLS	ae;MOVH	R7, 74(RSP);Biu;BdL;UBFIZ	$4, R10, $16, R10;Bfg;CBZW	R12, aa;MOVW	R10, 128(RSP);MOVW	R12, 100(RSP);Bjl;Cb;MOVD	(R5)(R13), R13;MOVW	R13, R14;AND	$31, R14, R14;Ah3;LSL	R14, R15, R14;MOVW	R14, R16;MOVD	R16, 272(RSP);SBFIZ	$4, R11, $28, R17;ADD	R16, R17, R17;AoQ;LSR	$5, R13, R20;MOVD	R20, 264(RSP);MOVW	R20, R21;ADD	R16, R21, R21;MOVD	R21, 256(RSP);AwF;SUB	R14, R12, R23;MOVW	R23, 172(RSP);Azf;AqQ;CSEL	LO, R24, R19, R19;Azb;CSEL	HI, R19, R14, R19;CMPW	R22, R14;CSEL	LO, R22, R14, R14;CMPW	$32768, R14;BLS	a6;MOVD	$65539, R22;ADD	R22, R14, R14;UBFX	$16, R14, $16, R14;SUB	$1, R14, R14;Axr;UBFX	$16, R19, $16, R19;SUB	$1, R19, R19;CLZW	R14, R14;ADD	$32, R14, R14;MOVD	$64, R22;SUB	R14, R22, R14;Cv;Wy;LSL	R14, R25, R14;CLZW	R19, R19;ADD	$32, R19, R19;SUB	R19, R22, R19;Cg;LSL	R19, R25, R19;Azb;BEQ	a7;Dd;a6:;SUB	$1, R19, R19;CLZW	R19, R19;ADD	$32, R19, R19;CMPW	$32, R19;BEQ	a8;SUB	$1, R14, R14;MOVD	$64, R22;SUB	R19, R22, R19;Cg;Wy;LSL	R19, R25, R19;CLZW	R14, R14;ADD	$32, R14, R14;SUB	R14, R22, R14;Cv;LSL	R14, R25, R14;Azb;Abf;a7:;MOVW	R23, R10;ADD	R16, R10, R10;Abz;a8:;MOVD	R13, 248(RSP);Dz;Bh;AbY;Ar3;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, a9;Jm;Ji;Gl;Ae;Ag;Aq;Sv;BeA;Of;Aiy;Oo;Ah3;AqQ;Wy;Hm;Bc5;Cc;MOVD	R12, R5;JMP	bp;a9:;Ro;ArD;Ox;AmJ;Ajx;Adv;Lt;CSEL	LO, R7, R8, R7;CBZW	R7, bn;MOVD	R4, 352(RSP);MOVW	R7, 196(RSP);Fd;Vp;Qj;aa:;Dz;Bh;ADD	$16, R10, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ab;Jm;Ji;Gl;Anm;Df;Ip;ab:;Qe;Ao;Anm;BjD;Tw;Td;Ua;Ip;ac:;Bb;Bt;ad:;Of;An3;Aiy;Au8;Ae;Ag;Aq;Sv;BeA;Oo;Aap;Cc;AmU;ae:;CBZW	R11, ac;CBZW	R7, ay;MOVW	R7, 88(RSP);MOVD	$4, R9;Nm;af:;Bh8;An8;Au;TBZ	$63, R4, ag;Ast;Av;Al;Aj;Ak;Ag;Aq;Aef;Af7;Sv;AjH;Of;Rl;Oo;Cs;Aa;ag:;ADD	R9, R2, R10;Biv;MOVB	(R5)(R12), R12;MOVW	R12, 164(RSP);Ayy;Mi;ADD	$1, R10, R13;Cb;BkF;Bht;CBNZW	R13, ah;Lk;My;ah:;MOVW	R10, 220(RSP);Dz;Bh;ADD	$16, R13, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ai;Jm;Ji;Gl;Ye;Cm;Ih;ai:;Qe;Ao;Ye;BjC;Tw;Td;AkC;aj:;Ae;Aq;Aef;Sv;AjH;Of;Rl;MOVW	220(RSP), R10;Oo;AnB;BfP;MOVD	R1, R14;Ag;Aso;Cc;MOVD	R15, R5;ak:;CBZW	R13, al;Amw;MOVW	R14, 192(RSP);MOVD	R5, 336(RSP);ADD	$2, R10, R2;Amr;Bcg;Af;An;Bp;Hq;Aa;Ag;Aq;Aef;Aiu;ArI;Sv;AjH;Of;Rl;Oo;AnB;BfP;Bgl;al:;ADD	R9, R13, R9;ADD	$2, R9, R9;Fb;am:;Mv;Oj;Lk;an:;Ag1;MOVW	(R5)(R6), R15;ADD	$1, R15, R16;MOVW	(R5)(R8), R17;MOVW	(R5)(R10), R19;Zm;AcK;MOVD	R10, 280(RSP);MOVW	R9, 216(RSP);MOVW	R14, 160(RSP);MOVW	R13, 188(RSP);Axk;Zm;CSINC	HI, R17, R15, R17;AyX;MOVD	$8, R20;CSEL	HI, R17, R20, R17;MOVW	R17, 180(RSP);LSL	$4, R17, R21;CBZW	R19, at;CBZW	R21, as;MOVW	R19, 112(RSP);BhJ;SUB	$8, R19, R15;Cw;MOVD	(R5)(R15), R15;MOVW	R15, R16;AxS;MOVD	$1, R22;LSL	R16, R22, R16;MOVW	R16, R23;MOVD	R23, 272(RSP);SBFIZ	$4, R17, $28, R24;ADD	R23, R24, R24;ADD	$4, R24, R25;LSR	$5, R15, R26;MOVD	R26, 264(RSP);MOVW	R26, R30;ADD	R23, R30, R30;MOVD	R30, 256(RSP);ADD	$4, R30, R30;SUB	R16, R19, R19;MOVW	R19, 176(RSP);Afq;Ac9;CSEL	LO, R21, R25, R25;Aze;CSEL	HI, R25, R16, R25;CMPW	R30, R16;CSEL	LO, R30, R16, R16;CMPW	$32768, R16;BLS	ao;MOVD	$65539, R30;ADD	R30, R16, R16;BlG;AvF;ADD	R30, R25, R25;UBFX	$16, R25, $16, R25;SUB	$1, R25, R25;ApC;AoH;MOVD	$64, R30;SUB	R16, R30, R16;Da;Adb;LSL	R16, R26, R16;CLZW	R25, R25;ADD	$32, R25, R25;SUB	R25, R30, R25;Ho;LSL	R25, R26, R25;Aze;AeK;Hs;ao:;SUB	$1, R25, R25;CLZW	R25, R25;ADD	$32, R25, R25;CMPW	$32, R25;AcF;AvF;MOVD	$64, R30;SUB	R25, R30, R25;Ho;Adb;LSL	R25, R26, R25;ApC;AoH;SUB	R16, R30, R16;Da;LSL	R16, R26, R16;Aze;Abh;ap:;MOVW	R19, R16;ADD	R23, R16, R16;Kf;aq:;MOVD	R15, 240(RSP);Dz;Bh;Age;Aal;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, ar;Jm;Ji;Gl;Bu;Lg;ar:;Ro;ArD;Ox;AmJ;Aix;Ps;Lt;Abv;CBZW	R7, bi;MOVD	R4, 328(RSP);MOVW	R7, 156(RSP);Fd;AtQ;JMP	bl;as:;AvH;Hk;AdE;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Lg;at:;MOVW	R15, 184(RSP);MOVW	R16, 96(RSP);Dz;Bh;ADD	$16, R21, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, au;Jm;Ji;Gl;Aue;Df;Mz;au:;Qe;Ao;Aue;BjD;Tw;Td;Ua;av:;MOVW	184(RSP), R0;Pv;aw:;Of;An3;Aai;AaK;Aq;Aef;AjH;MOVW	216(RSP), R9;Oo;AnB;MOVW	188(RSP), R13;MOVW	160(RSP), R14;MOVD	R1, R16;MOVD	R6, R19;MOVD	R0, R15;Aa;Ag;Sv;Agg;Eb;MOVD	R10, R4;ax:;MOVW	R16, (R5)(R6);ADD	R15<<4, R19, R10;ADD	$12, R10, R15;Cw;MOVW	R13, (R5)(R15);ADD	$8, R10, R15;Cw;MOVW	R13, (R5)(R15);AwA;Cb;MOVW	R14, (R5)(R13);Az;MOVW	R12, (R5)(R10);Jd;CBNZW	R7, af;Mq;ay:;CMPW	R7, R11;BLS	ac;SUB	R7, R11, R3;az:;MOVW	R3, 136(RSP);Au;AvV;MOVD	R5, 320(RSP);Av;Al;Aj;Ak;Ag;Bf1;MOVD	320(RSP), R5;Sv;Of;Cs;Aa;b0:;AaN;MOVW	(R5)(R6), R9;AaU;MOVW	(R5)(R8), R11;MOVW	(R5)(R7), R12;Afp;BHS	ba;MOVD	R7, 280(RSP);Acy;Afp;CSINC	HI, R11, R9, R11;Alg;Aia;Azs;MOVW	R11, 148(RSP);LSL	$4, R11, R14;CBZW	R12, b6;CBZW	R14, b5;AuQ;MOVW	R14, 120(RSP);SUB	$8, R12, R9;Be;MOVD	(R5)(R9), R2;MOVW	R2, R9;AND	$31, R9, R9;Ada;LSL	R9, R10, R9;MOVW	R9, R15;MOVD	R15, 272(RSP);SBFIZ	$4, R11, $28, R16;Axg;AwC;Az1;MOVD	R19, 264(RSP);BhD;Axh;MOVD	R20, 256(RSP);AoS;SUB	R9, R12, R22;MOVW	R22, 132(RSP);Zm;AlI;Azw;Aqk;CSEL	HI, R17, R9, R17;CMPW	R21, R9;CSEL	LO, R21, R9, R9;CMPW	$32768, R9;BLS	b1;BaO;ADD	R21, R9, R9;BlK;Kb;Axp;BjG;Akl;ApG;AoL;Ah8;SUB	R9, R21, R9;Be;Aaa;LSL	R9, R24, R9;Ahx;Ahk;Akv;Ef;AqB;Aqk;Aa7;Is;b1:;Akl;Ahx;Ahk;AyH;Rt;Kb;Ah8;Akv;Ef;Aaa;AqB;ApG;AoL;SUB	R9, R21, R9;Be;LSL	R9, R24, R9;Aqk;Mw;b2:;MOVW	R22, R9;ADD	R15, R9, R9;Pc;b3:;MOVD	R2, 232(RSP);Dz;Bh;Aam;Af;An;Gp;Bq;Bc;Br;By;Apv;Jm;Ji;Gl;Bu;Qi;b4:;Ro;ArD;Ox;AmJ;Aix;MOVW	120(RSP), R8;Lt;Abv;CBZW	R7, bc;MOVD	R4, 312(RSP);MOVW	R7, 144(RSP);Fd;Km;Un;b5:;AvH;Hk;AiK;Af;Dh;Ny;Aa;Cr;Db;Ds;Bu;Qi;b6:;Avj;MOVW	R10, 92(RSP);Dz;Bh;ADD	$16, R14, R1;Kw;Af;An;Gp;Bq;Bc;Br;By;CBNZW	R0, b7;Jm;Ji;Gl;Lm;Df;Lw;b7:;Qe;Ao;Lm;BjD;Tw;Td;Ua;b8:;MOVW	152(RSP), R0;Gt;b9:;Of;An3;Aai;AaK;Bf1;AdA;MOVD	R6, R12;Mp;Aa;Ag;Sv;Mc;Eb;Pn;ba:;MOVW	R10, (R5)(R6);ADD	R9<<4, R12, R7;ADD	$8, R7, R9;Be;MOVD	ZR, (R5)(R9);ADD	$4, R7, R9;Be;MOVW	ZR, (R5)(R9);Aw;MOVD	$127, R9;Avi;Ch;CBNZW	R3, az;Eo;bb:;Bbv;Vl;Ahf;Lm;Eu;Xr;Hi;bc:;Fx;Fc;Ae;At6;ArB;MOVD	232(RSP), R3;Af;An;Bp;Fy;Aa;Du;Bn;Ag;MOVD	232(RSP), R2;Bf1;Sv;Aai;Of;Ada;MOVW	148(RSP), R11;Aia;AlI;Aaa;Bbq;bd:;SUB	$8, R9, R12;Bk;AND	$31, R2, R14;UBFIZ	$4, R11, $28, R15;ORR	R15<<5, R14, R14;MOVD	R14, (R5)(R12);Ds;Xr;Gg;Cc;Xo;Qi;be:;Nl;Ev;bf:;Nw;TBZ	$63, R1, bg;MOVW	R8, 212(RSP);Ae;Al;Aj;Ak;Bc;MOVD	312(RSP), R4;Ame;AaA;MOVW	212(RSP), R8;Km;Bi;bg:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	be;Ev;Abx;bh:;Bbv;Vl;Ahf;Aue;Eu;Xr;Le;bi:;Fx;Fc;Ae;Aud;ArB;MOVD	240(RSP), R3;Af;An;Bp;Fy;Aa;Du;Bn;Ag;Aq;Aef;Sv;AjH;Of;MOVW	216(RSP), R9;MOVD	280(RSP), R10;Oo;AnB;MOVW	188(RSP), R13;MOVW	160(RSP), R14;MOVD	240(RSP), R15;MOVW	180(RSP), R17;MOVD	$8, R20;Ac9;MOVD	$1, R22;Adb;MOVD	272(RSP), R16;bj:;SUB	$8, R16, R19;Cg;AxR;UBFIZ	$4, R17, $28, R23;ORR	R23<<5, R15, R15;MOVD	R15, (R5)(R19);Ds;Ams;Aso;Cc;MOVD	R15, R5;Lg;bk:;Nl;Ev;bl:;Nw;TBZ	$63, R1, bm;Vu;Ae;Al;Aj;Ak;Bc;MOVD	328(RSP), R4;Ame;Vr;Hu;AtQ;Bi;bm:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	bk;Ev;Ac4;bn:;Fx;Fc;Ae;MOVW	172(RSP), R1;ArB;MOVD	248(RSP), R3;Af;An;Bp;Fy;Aa;Du;Bn;Ag;Aq;Sv;BeA;Of;Aiy;Oo;Bbm;Ah3;AqQ;Wy;Adw;bo:;SUB	$8, R10, R12;Bk;AkV;UBFIZ	$4, R11, $28, R14;ORR	R14<<5, R13, R13;MOVD	R13, (R5)(R12);bp:;Ds;Bb4;Bb0;Bc5;Cc;MOVD	R12, R5;Ip;bq:;Nl;Ev;br:;Nw;TBZ	$63, R1, bs;Aem;Ae;Al;Aj;Ak;Bc;MOVD	352(RSP), R4;Ame;Bgo;Tq;Vp;Bi;bs:;Yv;As;Gr;Yu;Az;Zv;Tz;Um;BHI	bq;Ev;Lx

TEXT ·Fn86(SB), $160-28
Dl;Dj;Dm;Dw;Ep;Ki;AvS;Al;Aj;Ak;Aq;Bg;Bi;Aa;a0:;Cr;AnJ;An1;Bi9;Px;Aou;Ao;Zx;Hx;Ue;ADD	$7, R3, R6;Ao;Zx;Hx;Ae3;AaX;Akj;Agk;Ao;Agh;Fd;Ha;Wt;a1:;Bs;AfC;Apx;AaV;Bs;Hj;MOVH	R6, (R4)(R3);Iz;Fl;a2:;Ar;a3:;AgY;Aga;AxN;Dg;Bt;a4:;Aq;Bd;Ey;Jt;Gu;a5:;BhQ;Fu;Bjv;BcX;Al;Aj;Ak;Aq;BgQ;AlX;Gu;Bi;Aa;a6:;Aoz;Ao;Pr;Ou;Cl;Ff;Hr;Yy;Axz;Cx;Gz;Lb;Pa;Ai;Bl;Ah;Aa;Dq;Am;Aeq;Vh;Db;AyK;Abe;Rs;Bm;Aja;Ce;Cu;Ku;Jg;Wc;Hv;Cx;Fs;Ek;Ru;Ab0;Ai;Ar;Ah;Aa;Ay;Xc;Ok;Db;Ak7;Oz;Bd;MOVW	80(RSP), R2;Gu;Cp;a7:;Bjo;Ak0;Bjp;AhG;BLS	a8;CMPW	$4, R3;Wa;CBZW	R4, a9;a8:;Ahm;Bs;Agu;Fx;Bb;Ex;Dn;BHS	ac;Ck;Ap;Fj;Ct;Mh;Ai;Ar;Ah;Aa;Cr;Ki;Aq;Gu;Jt;Fl;a9:;Bd;Ar;Gu;Cp;aa:;Bd;MOVW	80(RSP), R2;Gu;Cp;ab:;Ae;Av;Ad;Ac;ac:;Ab;ad:;Bf;Bd;Ad;Ac;ae:;Ab;af:;Bf;Ad;Ac;ag:;Ab;ah:;Avy;Zx;Hx;Aa6;ADD	$2, R3, R6;Ao;Zx;Hx;AeM;ADD	$3, R3, R6;Ao;Zx;Hx;Wb;Ar;Cp;ai:;AwH;Ao;Zx;CBZW	R6, aj;Ar;Cp;aj:;ADD	$5, R3, R6;Ao;Zx;CBZW	R6, ak;Ar;Cp;ak:;AkJ;Bs;AfC;CBZW	R3, al;Ar;Cp;al:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p5·Fn88(SB);Bq;Ba;Uu;Gu;Ds;At;Cq;Cp;am:;AeB;Ao;Bek;SUB	$1, R5, R6;Ao;MOVB	ZR, (R4)(R6);AwI;Aw;ADD	$12, R2, R8;Ax;Th;BiS;MOVBU	(R4)(R7), R4;AdM;Bki;CMP	R9, R8;BHS	cl;Ahr;Afw;Gz;CMP	R1, R7;BNE	ck;Aaq;MOVB	R4, 67(RSP);Ai;Bl;Ah;Am;ADD	$20, R1, R2;Ahm;MOVBU	67(RSP), R4;MOVW	R4, 84(RSP);Aa;Du;Bx;AaN;AiY;Cd;Ar9;Aeh;SUB	$1, R8, R9;Bik;Bs;AiR;Hy;an:;Ai;At;Am;Ci;Ah;Aa;Du;Bx;Am;Xb;Xa;Yh;Sj;Aeh;Vp;ao:;Co;TBZ	$63, R6, ap;AiW;Bo;Al;Aj;Ak;Am;Xb;Xa;Yh;Qn;Sj;Aeh;Vp;Eu;Aa;ap:;MOVW	(R5)(R7), R10;AyO;AcF;CBNZW	R10, as;Ii;aq:;AaQ;Bb;Ab6;Iz;Af;An;Bp;CALL Fn87(SB);Em;Dr;Jv;Nf;CBZW	R0, bm;Ly;Aji;CMPW	$2, R0;AcG;Bf;Am;Xb;Xa;Yh;Aeh;Vp;Vd;Sj;Kr;ar:;Aed;TBZ	$0, R0, at;Bf;Am;Xb;Xa;Yh;Aeh;Vp;Vd;Sj;as:;CMPW	$125, R10;Abk;Qh;at:;CMPW	$44, R7;Ze;Bf;Am;Xb;Xa;Yh;Sj;Aeh;Vp;Mz;au:;CMPW	$61, R7;Afb;Bf;Am;Xb;Xa;Yh;Sj;Aeh;Vp;av:;MOVW	(R5)(R2), R5;Co;Cl;AhP;Lq;Uf;Yt;Es;Xs;Hw;BNE	ci;Bz;Bw;Ba;Ge;CBNZW	R0, bk;Iu;Nb;Hb;MOVD	$8232, R7;Bju;Abq;BLO	b1;Ak4;BEQ	b1;CBNZW	R6, aw;Df;Lu;aw:;Ch;Ei;At;Gd;Tc;Af;An;Gb;Bq;Bc;Br;By;Ez;Gw;Cq;Gk;Nb;ax:;CBZW	R6, b0;Fg;Pr;Ch;Ei;AzM;Hr;BHS	ch;Er;Fm;Cj;Gq;AcE;Kt;ay:;AmQ;Bo;Ci;Cp;az:;AmQ;Bo;Ci;Cp;b0:;At;Im;Gk;Id;Lx;b1:;Am;Ys;Ao;Pr;Ch;Ei;AzM;Hr;BHS	cf;Er;Fm;Xt;Jf;BNE	ce;AmD;Ai;At;Ci;Ah;Aa;Dx;Ch;Bh;AnQ;Aet;Am;Jt;Af;An;Bp;CALL Fn87(SB);Em;Bc;Br;By;CBZW	R0, bj;AbL;Tg;CMPW	$90, R7;BGT	b8;SUB	$33, R7, R7;MOVW	R7, R7;CMP	$30, R7;BHI	b7;MOVD $·Fn86_jt1916(SB), R0;MOVWU R7, R27;Bd5;AhO;WORD $0xD297A85B;WORD $0xF2BB92FB;WORD $0xF2DC2BBB;JMP b2;WORD $0xD2838AFB;WORD $0xF2B97A3B;WORD $0xF2CFAEBB;JMP b7;WORD $0xD283FABB;WORD $0xF2B97AFB;WORD $0xF2CDAEBB;JMP b6;WORD $0xD28022DB;WORD $0xF2B8DB1B;WORD $0xF2D7CEBB;JMP b3;WORD $0xD28A411B;WORD $0xF2B8605B;WORD $0xF2C3EEBB;JMP b4;WORD $0xD29152BB;WORD $0xF2BA203B;WORD $0xF2C28EBB;JMP b5;b2:;Ik;Jn;Ce;Jk;AhQ;Hr;BHS	cd;Hv;Kg;Cj;Gq;BNE	cc;Gs;Ae;Am;Ci;Ga;Aa;Cr;Ly;Atq;Bx;CMPW	$61, R5;Sa;Lx;b3:;Ik;Jn;Ce;Jk;AhQ;Hr;BHS	cb;Hv;Kg;Cj;Gq;BNE	ca;Gs;Ae;Am;Ci;Ga;Aa;Cr;Ly;Atq;Bx;Alf;AhN;Lx;b4:;Ik;Jn;Ce;Jk;AhQ;Hr;BHS	c9;Hv;Kg;Cj;Gq;BNE	c8;Gs;Ae;Am;Ci;Ga;Aa;Cr;Ly;Atq;Bx;AcY;AhN;Lx;b5:;Ik;Jn;Ce;Jk;AhQ;Hr;BHS	c7;Hv;Kg;Cj;Gq;BNE	c6;Gs;Ae;Am;Ci;Ga;Aa;Cr;Ly;Atq;Aeu;Bx;Wm;Abw;Lx;b6:;Ae;Gy;Jw;Id;Lx;b7:;Ae;Bd;Ci;Gu;Cp;b8:;CMPW	$95, R7;BLE	bg;CMPW	$96, R7;Wi;Ae;Gy;Jw;Id;Lx;b9:;CMPW	$105, R7;Zg;Ik;Jn;Ce;Jk;AzR;Abo;BHS	c5;Hv;Kg;Cj;Gq;BNE	c4;Gs;Ae;Am;Ci;Ga;Aa;Ay;Jj;Dc;Bx;Ayw;Ae9;Eg;Do;Co;Cl;Ff;Ed;BHS	c3;Ec;Ap;Cj;Cf;Afd;Ai;Am;Ci;Ah;Aa;Ay;Jj;Dc;AfG;Pb;Ae0;AfH;Pb;Abw;Qi;ba:;Ag4;BdS;AxE;Ao;Fz;AvW;BiM;AxD;Ao;Fz;Ao;Aht;Afy;AeF;bb:;Bx;CBZW	R5, bc;BaA;Ks;bc:;Id;De;Bv;Ix;Lx;bd:;Gu;Bo;Ci;Cp;be:;AhF;Afa;Ae;Gy;Jw;Id;Lx;bf:;Ae;Bd;Ci;Gu;Cp;bg:;CMPW	$91, R7;Rv;Ae;Gy;Jw;Id;Lx;bh:;CMPW	$94, R7;BNE	bi;Ae;Gy;Jw;Id;Lx;bi:;Ae;Bd;Ci;Gu;Cp;bj:;Ae;Ly;Jw;Id;Lx;bk:;At;Gu;De;Ci;Cp;bl:;Bf;Gu;Bo;Ci;Cp;bm:;Bf;Ly;Cc;Id;bn:;CBNZW	R5, bs;Arc;MOVBU	(R4)(R2), R2;TBZ	$0, R2, bo;Bo;Mc;Gu;Cp;bo:;Hc;AkE;Cd;MOVBU	(R4)(R2), R2;Abp;BEQ	bp;Gu;Bo;Ar;Cp;bp:;MOVW	(R4)(R3), R2;AyS;BEQ	bq;Gu;Bo;Ar;Cp;bq:;Aq;Bo;br:;Ln;Bh;Bl;Af;Dh;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p13·Fn89(SB);Bq;Ba;Uu;Gu;Ds;At;Cq;Cp;bs:;Bo;Mc;Gu;Cp;bt:;Kk;Bd;Jj;bu:;Bg7;Jc;TBZ	$63, R5, bv;Xp;Bd;Al;Aj;Ak;Pu;Sk;Jj;Fn;Aa;bv:;Atd;BdU;Apc;Aw;Az5;Aqh;Zh;Mn;Ej;Ce;Cu;Zt;Ed;BHS	c1;Hf;Ap;Fs;Dn;BNE	c0;Ai;Am;Ci;Ah;Aa;Ay;Bn;Yg;Ov;CBNZW	R5, bt;MOVD	120(RSP), R2;Atc;AfG;Pb;BLS	bw;AfH;Pb;Abw;Zp;bw:;Ag4;BjJ;AsS;Apb;Ao;Fz;AvD;Acz;Ao;Fz;Ao;Aht;Afy;AeF;bx:;CBZW	R5, by;Gu;Av;Ci;Cp;by:;Kk;Id;Ey;Iy;Lx;bz:;Bd;Ci;Gu;Cp;c0:;Ae;Bd;Ad;Ac;c1:;Ab;c2:;Ae;Ad;Ac;c3:;Ab;c4:;Ad;Ac;c5:;Ab;c6:;Ad;Ac;c7:;Ab;c8:;Ad;Ac;c9:;Ab;ca:;Ad;Ac;cb:;Ab;cc:;Ad;Ac;cd:;Ab;ce:;De;Ad;Ac;cf:;Ab;cg:;Ad;Ac;ch:;Ab;ci:;Ee;Bo;Ad;Ac;cj:;Ab;ck:;Jl;Ad;Ac;cl:;Ab;cm:;MOVW	R4, 88(RSP);Bhi;Ai;Bl;Ar;Ah;Aa;Cr;Ki;Aef;Ayu;CSET	EQ, R3;AuB;AhC;Sa;Aun;AxX;ORR	R3, R5, R9;EOR	$1, R9, R3;Aco;ORR	R5, R3, R8;Aq;Bg;Gu;AbL;Pg;cn:;Vu;Avk;Fu;TBZ	$63, R1, co;Ask;Al;Aj;Ak;Aq;Bg;Gx;Gu;AbL;Pg;Hu;Tn;Bi;Aa;co:;MOVW	(R4)(R7), R10;CMPW	$122, R10;BLE	cp;SUB	$123, R10, R11;CBZW	R11, ct;ApV;BNE	cq;AbE;cp:;SUB	$60, R10, R11;CBZW	R11, ct;Rx;BEQ	cq;ApV;BEQ	ct;CBZW	R10, ct;CMPW	$38, R10;BEQ	ct;cq:;CBNZW	R10, cr;Hm;Up;cr:;Ln;Bh;Gd;Qw;Af;An;Gb;Bq;Bc;Br;Aik;Ez;Sa;Ae;Aq;Bg;AbL;Pg;Hu;Tn;Agg;Gu;cs:;MOVW	(R4)(R6), R11;BiQ;Jn;Bb6;AzF;CMP	R13, R11;BHS	cv;ADD	R11<<4, R12, R11;LDP	(R11), (R11, R26);Cj;CMP	R1, R11;BEQ	cm;JMP	cu;ct:;AeB;Ao;MOVD	$7, R7;MOVH	R7, (R4)(R6);TBZ	$0, R8, ah;Ci;Cp;cu:;MOVD	R11, R0;Ad;Ac;cv:;Ab;Fa

TEXT ·Fn95(SB), $144-28
Dl;Dj;Dm;Dw;Ep;Fh;BjB;Gh;Al;Aj;Ak;Ag;Aq;Bg;Pm;Aa;a0:;ArG;ADD	$1, R3, R9;Be;MOVBU	(R8)(R9), R9;Mx;AeK;Avx;BdG;MOVW	(R8)(R9), R10;CMPW	$94, R10;BLE	ag;SUB	$95, R10, R11;CBNZW	R11, a7;Ao2;Bm;BfD;Rr;Cl;Ff;Rw;BHS	cv;Yt;Es;Jz;Hw;BNE	cu;BcW;Ai;Bl;Ar;Ah;Aa;Ay;Gv;Aws;As;Wv;Fh;Apz;Vv;Gc;a1:;BiE;Ac7;AmS;TBNZ	$2, R10, a2;Vv;Cp;a2:;Vv;ADD	$5, R10, R11;Ca;Sg;Rx;BEQ	a6;a3:;ADD	$7, R10, R8;Ax;Ww;Uk;AcB;a4:;Am;Qd;Ao;Ej;Rr;Cl;Ff;Ed;BHS	ct;Ec;Ap;Nn;Di;BNE	cs;Oh;Bz;Bw;Aa;Dq;Dx;Eh;JMP	c8;a5:;Am;Fv;Bj;MOVD	$7, R2;Xw;Mg;Afz;Fo;Cz;Dg;Bt;a6:;Am;Fv;Bj;MOVD	$5, R2;Xw;BaF;AxV;AqE;Mg;Afz;Fo;Cz;Dg;Bt;a7:;Rx;Aa5;CMPW	$126, R10;Abg;Ao2;Bm;BfD;Rr;Cl;Ff;Rw;BHS	c6;Yt;Es;Jz;Hw;BNE	c5;BcW;Ai;Bl;Ar;Ah;Aa;Ay;Gv;Aws;As;Wv;Fh;CBNZW	R6, a8;Vv;Sb;a8:;BiE;Ac7;AmS;TBNZ	$2, R10, a9;Vv;Jp;a9:;Vv;ADD	$10, R10, R11;Ca;Sg;Rx;AeI;aa:;ADD	$11, R10, R8;Ax;Ww;Uk;AeH;ab:;Am;Qd;Ao;Ej;Rr;Cl;Ff;Ed;BHS	c4;Ec;Ap;Nn;Di;Afe;Oh;Bz;Bw;Aa;Dq;Dx;Eh;Kf;ac:;Am;Fv;Bj;MOVD	$11, R2;Xw;Mg;Afz;Fo;Cz;Dg;Bt;ad:;Am;Fv;Bj;MOVD	$10, R2;Xw;BaF;AxV;AqE;Mg;Afz;Fo;Cz;Dg;Bt;ae:;Cm;Hs;af:;Jd;Fo;ADD	$1, R1, R7;Bl;Jx;MOVD	$96, R4;AqT;MOVD	$3, R6;Af;An;He;Ag6;CALL Fn96(SB);MOVW 40(RSP), R0;Dg;Bt;ag:;CMPW	$36, R10;Oy;AyM;Ae6;Ao2;Bm;BfD;Rr;Cl;Ff;Rw;BHS	bh;Yt;Es;Jz;Hw;BNE	bg;BcW;Ai;Bl;Ar;Ah;Aa;Ay;Gv;Aws;As;Wv;Fh;CBNZW	R6, ah;Vv;My;ah:;BiE;Ac7;AmS;TBNZ	$2, R10, ai;Vv;Ih;ai:;Vv;ADD	$4, R10, R11;Ca;Sg;Rx;Aa6;aj:;ADD	$6, R10, R8;Ax;Ww;Uk;Yx;ak:;Am;Qd;Ao;Ej;Rr;Cl;Ff;Ed;AeT;Ec;Ap;Nn;Di;Zg;Oh;Bz;Bw;Aa;Dq;Dx;Eh;Kr;al:;Am;Fv;Bj;MOVD	$6, R2;Xw;Mg;Afz;Fo;Cz;Dg;Bt;am:;Am;Fv;Bj;Kw;Xw;BaF;AxV;AqE;Mg;Afz;Fo;Cz;Dg;Bt;an:;Cm;Hs;ao:;Jd;Fo;ADD	$2, R1, R7;Bl;Jx;MOVD	$36, R4;MOVD	$12, R5;MOVD	$13, R6;Af;An;He;Ag6;CALL Fn96(SB);MOVW 40(RSP), R0;Dg;Bt;ap:;AkG;Bj;MOVH	ZR, (R8)(R1);Fo;Cz;Dg;Bt;aq:;Fo;Fi;Dg;Bt;ar:;Ai;Am;Ar;Ah;Aa;Dq;Dx;AgK;Av5;as:;AuF;Ch;TBZ	$63, R3, at;Asa;De;Al;Aj;Ak;AgJ;Arc;Ds;Aa;at:;Jj;Acb;AcX;Ze;Eg;As5;Ch;Bh;Jh;Oa;BHS	bd;Aa1;Ap;Jz;Di;AcG;Abx;au:;Aoo;CBZW	R5, av;Abr;Abl;av:;Ia;Lu;aw:;Jo;AoF;Ao;Pq;Ch;Bh;Jh;Oa;BHS	bb;Aa1;Ap;Xs;Di;Ae7;Bz;Bd;Bw;Ba;Cn;Cy;AgJ;Fn;At;Cq;Bv;Jj;ax:;Vw;ADD	$4, R6, R7;Aw;Zw;CBNZW	R7, ay;ADD	$6, R6, R7;Aw;Zw;Kp;Wi;ay:;Fu;Aie;Az7;Xx;CBZW	R5, az;Wz;Hz;az:;Ala;Ac3;Ali;AhN;AvB;b0:;Bjd;ApT;BLO	b2;Bji;AyL;BHS	b1;As;BaI;Az4;TBNZ	$0, R5, b2;b1:;Bi6;Ald;CSET	LO, R1;Is;b2:;Eh;b3:;ADD	$6, R6, R5;As;AbH;Mj;BNE	b4;Aw0;As;AbH;CBNZW	R5, b4;Aw4;As;AbH;BiI;AvC;TBNZ	$0, R5, b7;b4:;CBZW	R4, b5;Cm;Mq;Hs;b5:;CBZW	R1, b6;Aw3;Bj;AhT;CBNZW	R1, b6;AwZ;Bj;AhT;Afj;BEQ	b6;Cm;Mq;Hs;b6:;Am;Fv;Bj;AqW;Agp;Ag;Bj;AhU;BiJ;AhS;Lw;b7:;Am;Fv;Bj;MOVD	$6, R4;Agp;Ag;Bj;AhU;BaG;AxW;AhS;Bh;Cz;Dg;Bt;b8:;Eh;Mq;Hs;b9:;Bh;Bu;Dg;Bt;ba:;Ae;Bo;Ad;Ac;bb:;Ab;bc:;Ae;Bo;Ad;Ac;bd:;Ab;be:;Ae;Bo;Ad;Ac;bf:;Ab;bg:;Ee;Bo;Ad;Ac;bh:;Ab;bi:;Ai;Am;Ar;Ah;Aa;Dq;Dx;MOVW	92(RSP), R4;Av5;bj:;Aj0;Ch;TBZ	$63, R3, bk;Asa;De;Al;Aj;Ak;Gt;Arc;Ds;Aa;bk:;Jj;Acb;Wn;Afb;Eg;As5;Ch;Bh;Jh;Oa;BHS	c2;Aa1;Ap;Jz;Di;BEQ	bi;JMP	c1;bl:;Aoo;CBZW	R5, bm;Abr;AcQ;bm:;Ia;Abz;bn:;Jo;AoF;Ao;Pq;Ch;Bh;Jh;Oa;BHS	c0;Aa1;Ap;Xs;Di;Zh;Bz;Bd;Bw;Ba;Cn;Cy;Gt;Fn;At;Cq;Bv;Jj;bo:;Vw;ADD	$10, R6, R7;Aw;Zw;CBNZW	R7, bp;ADD	$11, R6, R7;Aw;Zw;Kp;Wi;bp:;Fu;Aie;Az7;Xx;CBZW	R5, bq;Wz;Qj;bq:;Ala;Ac3;Ali;AhN;AvB;br:;Bjd;ApT;BLO	bt;Bji;AyL;AeX;As;BaI;Az4;TBNZ	$0, R5, bt;bs:;Bi6;Ald;CSET	LO, R1;Ks;bt:;Eh;bu:;ADD	$11, R6, R5;As;AbH;Mj;Afc;Aw0;As;AbH;CBNZW	R5, bv;Aw4;As;AbH;BiI;AvC;TBNZ	$0, R5, by;bv:;CBZW	R4, bw;Cm;Mq;Hs;bw:;CBZW	R1, bx;Aw3;Bj;AhT;CBNZW	R1, bx;AwZ;Bj;AhT;Afj;BEQ	bx;Cm;Mq;Hs;bx:;Am;Fv;Bj;MOVD	$10, R4;Agp;Ag;Bj;AhU;BiJ;AhS;Lw;by:;Am;Fv;Bj;MOVD	$11, R4;Agp;Ag;Bj;AhU;BaG;AxW;AhS;Bh;Cz;Dg;Bt;bz:;Ae;Bo;Ad;Ac;c0:;Ab;c1:;Ae;Bo;Ad;Ac;c2:;Ab;c3:;Ae;Bo;Ad;Ac;c4:;Ab;c5:;Ee;Bo;Ad;Ac;c6:;Ab;c7:;Ai;Am;Ar;Ah;Aa;Dq;Dx;BgW;Av5;c8:;MOVW	R1, 96(RSP);Ch;TBZ	$63, R3, c9;Asa;De;Al;Aj;Ak;Pv;Arc;Ds;Aa;c9:;Jj;Acb;AcZ;BNE	ca;Eg;As5;Ch;Bh;Jh;Oa;BHS	cr;Aa1;Ap;Jz;Di;BEQ	c7;AbD;ca:;Aoo;CBZW	R5, cb;Abr;BNE	cc;cb:;Ia;JMP	cd;cc:;Jo;AoF;Ao;Pq;Ch;Bh;Jh;Oa;BHS	cp;Aa1;Ap;Xs;Di;BNE	co;Bz;Bd;Bw;Ba;Cn;Cy;Pv;Fn;At;Cq;Bv;Jj;cd:;Vw;ADD	$5, R6, R7;Aw;Zw;Ayi;ADD	$7, R6, R7;Aw;Zw;Kp;Wi;ce:;Fu;Aie;Az7;Xx;CBZW	R5, cf;Wz;Kt;cf:;Ala;Ac3;Ali;AhN;AvB;cg:;Bjd;ApT;BLO	ci;Bji;AyL;BHS	ch;As;BaI;Az4;TBNZ	$0, R5, ci;ch:;Bi6;Ald;CSET	LO, R1;Ws;ci:;Eh;cj:;ADD	$7, R6, R5;As;AbH;Mj;BNE	ck;Aw0;As;AbH;Apy;Aw4;As;AbH;BiI;AvC;TBNZ	$0, R5, cn;ck:;CBZW	R4, cl;Cm;Mq;Hs;cl:;CBZW	R1, cm;Aw3;Bj;AhT;CBNZW	R1, cm;AwZ;Bj;AhT;Afj;BEQ	cm;Cm;Mq;Hs;cm:;Am;Fv;Bj;MOVD	$5, R4;Agp;Ag;Bj;AhU;BiJ;AhS;Lw;cn:;Am;Fv;Bj;MOVD	$7, R4;Agp;Ag;Bj;AhU;BaG;AxW;AhS;Bh;Cz;Dg;Bt;co:;Ae;Bo;Ad;Ac;cp:;Ab;cq:;Ae;Bo;Ad;Ac;cr:;Ab;cs:;Ae;Bo;Ad;Ac;ct:;Ab;cu:;Ee;Bo;Ad;Ac;cv:;Ab;Fa

// gcasmABI0Keep: asm references forcing ABI0 wrappers for the
// pure-Go fallback fns, so cross-chunk direct CALLs link.
TEXT ·gcasmABI0Keep(SB), NOSPLIT, $0-0
JMP ·Fn256(SB)

TEXT ·Fn105_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn105(SB), R0;Ai8;RET
TEXT ·Fn197_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn197(SB), R0;Ai8;RET
TEXT ·Fn363_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn363(SB), R0;Ai8;RET
TEXT ·Fn373_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn373(SB), R0;Ai8;RET
TEXT ·Fn403_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn403(SB), R0;Ai8;RET
TEXT ·Fn86_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn86(SB), R0;Ai8;RET
