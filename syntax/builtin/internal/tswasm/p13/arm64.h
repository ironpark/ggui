#define Aa MOVD	m+0(FP), R0
#define Aa0 MOVD	R9, R10
#define Aa1 MOVD	R9, R2
#define Aa2 MOVW	(R2)(R1), R0
#define Aa3 MOVW	(R2)(R1), R1
#define Aa4 MOVW	(R2)(R5), R5
#define Aa5 MOVW	(R3)(R5), R2
#define Aa6 MOVW	(R3)(R6), R3
#define Aa7 MOVW	(R4)(R10), R10
#define Aa8 MOVW	(R4)(R15), R15
#define Aa9 MOVW	(R4)(R6), R6
#define AaA LSL	R5, R7, R5
#define AaB MOVBU	(R3)(R4), R4
#define AaC MOVBU	(R3)(R7), R7
#define AaD MOVD	$-1, R6
#define AaE MOVD	(R4)(R5), R5
#define AaF MOVD	(R5)(R7), R3
#define AaG MOVD	120(RSP), R12
#define AaH MOVD	128(RSP), R4
#define AaI MOVD	136(RSP), R6
#define AaJ MOVD	152(RSP), R6
#define AaK MOVD	160(RSP), R5
#define AaL MOVD	168(R0), R8
#define AaM MOVD	32(R4), R5
#define AaN MOVD	96(RSP), R9
#define AaO MOVD	R0, R8
#define AaP MOVD	R1, 168(R0)
#define AaQ MOVD	R12, R2
#define AaR MOVD	R2, (R4)(R1)
#define AaS MOVD	R3, R6
#define AaT MOVD	R4, 64(RSP)
#define AaU MOVD	R5, 80(RSP)
#define AaV MOVD	R6, 120(RSP)
#define AaW MOVD	R8, (R4)(R6)
#define AaX MOVD	R8, 168(R0)
#define AaY MOVD	R8, R0
#define AaZ MOVD	R9, 96(RSP)
#define Aaa BHS	ak
#define Aab BHS	am
#define Aac BHS	an
#define Aad BHS	aq
#define Aae BHS	as
#define Aaf BNE	ak
#define Aag BNE	an
#define Aah BNE	ar
#define Aai CALL ·Fn195(SB)
#define Aaj CALL ·Fn248(SB)
#define Aak CBZW	R5, a0
#define Aal CLZW	R9, R9
#define Aam CMP	R10, R5
#define Aan CMP	R9, R3
#define Aao CMP	R9, R5
#define Aap CMPW	$9, R7
#define Aaq CMPW	R12, R14
#define Aar CMPW	R3, R2
#define Aas CMPW	R5, R2
#define Aat CMPW	R5, R8
#define Aau CMPW	R9, R7
#define Aav CSET	LO, R0
#define Aaw CSET	LO, R6
#define Aax LDP	40(R0), (R3, R6)
#define Aay LDP	40(R0), (R4, R9)
#define Aaz LDP	40(R0), (R6, R7)
#define Ab RET	(R30)
#define Ab0 CLZW	R15, R15
#define Ab1 CLZW	R8, R8
#define Ab2 CMP	R7, R6
#define Ab3 CMPW	$0, R6
#define Ab4 CMPW	$1, R4
#define Ab5 CMPW	R1, R2
#define Ab6 CMPW	R11, R13
#define Ab7 CMPW	R2, R1
#define Ab8 CMPW	R5, R4
#define Ab9 CMPW	R7, R3
#define AbA SUB	$1, R12, R12
#define AbB SUB	$1, R5, R3
#define AbC SUB	R5, R6, R1
#define AbD ADD	$12, R1, R7
#define AbE ADD	$12, R2, R2
#define AbF ADD	$16, R0, R6
#define AbG ADD	$16, R1, R8
#define AbH ADD	$32, R1, R2
#define AbI ADD	$32, R15, R15
#define AbJ ADD	$4, R1, R3
#define AbK ADD	$4, R5, R5
#define AbL ADD	$40, R4, R5
#define AbM ADD	$8, R0, R1
#define AbN ADD	$8, R1, R8
#define AbO ADD	R11<<1, R11, R11
#define AbP AND	$63, R2, R4
#define AbQ CALL	(R5)
#define AbR CALL ·Fn189(SB)
#define AbS CALL ·Fn23(SB)
#define AbT CBZW	R1, a2
#define AbU CBZW	R1, a3
#define AbV CBZW	R2, a0
#define AbW CBZW	R3, a0
#define AbX CBZW	R5, a1
#define AbY CBZW	R8, a2
#define AbZ CBZW	R9, a2
#define Aba MOVW	(R5)(R6), R1
#define Abb MOVW	(R5)(R8), R5
#define Abc MOVW	(R6)(R3), R3
#define Abd MOVW	(R6)(R9), R10
#define Abe MOVW	64(R0), R3
#define Abf MOVW	68(RSP), R0
#define Abg MOVW	68(RSP), R9
#define Abh MOVW	76(RSP), R5
#define Abi MOVW	84(RSP), R9
#define Abj MOVW	92(RSP), R1
#define Abk MOVW	92(RSP), R9
#define Abl MOVW	R2, (R4)(R1)
#define Abm MOVW	R2, (R4)(R3)
#define Abn MOVW	R2, 68(RSP)
#define Abo MOVW	R2, 72(RSP)
#define Abp MOVW	R6, (R3)(R5)
#define Abq MOVW	R6, 100(RSP)
#define Abr MOVW	R9, 80(RSP)
#define Abs MOVW	ZR, (R4)(R5)
#define Abt MOVW	l0+8(FP), R2
#define Abu MOVW	l2+16(FP), R6
#define Abv MOVW	l2+16(FP), R7
#define Abw MOVW 40(RSP), R0
#define Abx MOVW l4+24(FP), R5
#define Aby MOVWU	R24, R24
#define Abz ORR	$4, R8, R8
#define Ac MOVW	l0+8(FP), R1
#define Ac0 MOVD	ZR, R19
#define Ac1 MOVD	·_consts+16(SB), R0
#define Ac2 MOVD l3+32(FP), R4
#define Ac3 MOVW	(R2)(R4), R5
#define Ac4 MOVW	(R2)(R5), R6
#define Ac5 MOVW	(R4)(R5), R2
#define Ac6 MOVW	(R5)(R10), R11
#define Ac7 MOVW	(R5)(R4), R5
#define Ac8 MOVW	(R6)(R14), R14
#define Ac9 MOVW	(R6)(R2), R2
#define AcA MOVD	168(R5), R7
#define AcB MOVD	168(RSP), R7
#define AcC MOVD	72(RSP), R7
#define AcD MOVD	96(RSP), R8
#define AcE MOVD	R10, R2
#define AcF MOVD	R10, R7
#define AcG MOVD	R11, 120(RSP)
#define AcH MOVD	R2, (R0)(R1)
#define AcI MOVD	R3, 104(RSP)
#define AcJ MOVD	R3, 64(RSP)
#define AcK MOVD	R3, 88(RSP)
#define AcL MOVD	R4, 144(RSP)
#define AcM MOVD	R6, (R4)(R12)
#define AcN MOVD	R6, 112(RSP)
#define AcO MOVD	R7, 168(R6)
#define AcP MOVD	R7, R10
#define AcQ MOVD	R7, R5
#define AcR MOVD	R8, 96(RSP)
#define AcS MOVD	R8, R2
#define AcT MOVD	R8, R3
#define AcU MOVD	R9, 88(RSP)
#define AcV MOVD	R9, R4
#define AcW MOVD	Ty5(SB), R1
#define AcX MOVD	ZR, (R4)(R3)
#define AcY MOVD	ZR, (R5)(R6)
#define AcZ MOVD	ZR, R16
#define Aca CMPW	R8, R9
#define Acb CSEL	HI, R8, R7, R7
#define Acc CSET	EQ, R0
#define Acd CSET	NE, R5
#define Ace LDP	(R5), (R5, R26)
#define Acf MOVB	R5, (R4)(R10)
#define Acg MOVBU	(R4)(R12), R12
#define Ach MOVBU	(R4)(R6), R6
#define Aci MOVBU	(R5)(R6), R6
#define Acj MOVD	$-1, R25
#define Ack MOVD	$-1, R7
#define Acl MOVD	$-1, R9
#define Acm MOVD	$1, R13
#define Acn MOVD	$48, R1
#define Aco MOVD	$7935, R12
#define Acp MOVD	$8, R13
#define Acq MOVD	(R0)(R2), R2
#define Acr MOVD	(R26), R5
#define Acs MOVD	(R5)(R7), R7
#define Act MOVD	104(RSP), R10
#define Acu MOVD	112(RSP), R9
#define Acv MOVD	152(RSP), R4
#define Acw MOVD	152(RSP), R5
#define Acx MOVD	152(RSP), R8
#define Acy MOVD	168(R2), R7
#define Acz MOVD	168(R4), R6
#define Ad CALL Hp0(SB)
#define Ad0 SUB	$16, R3, R4
#define Ad1 SUB	$16, R5, R6
#define Ad2 SUB	$4, R4, R4
#define Ad3 TBZ	$63, R1, a5
#define Ad4 UBFIZ	$5, R7, $32, R8
#define Ad5 ADD	$1, R11, R12
#define Ad6 ADD	$1, R15, R15
#define Ad7 ADD	$1, R8, R5
#define Ad8 ADD	$1, R9, R5
#define Ad9 ADD	$16, R2, R2
#define AdA MOVW	R3, 68(RSP)
#define AdB MOVW	R4, (R3)(R5)
#define AdC MOVW	R4, 64(R5)
#define AdD MOVW	R4, 76(RSP)
#define AdE MOVW	R5, (R3)(R4)
#define AdF MOVW	R5, (R3)(R6)
#define AdG MOVW	R6, 72(RSP)
#define AdH MOVW	R7, (R3)(R6)
#define AdI MOVW	R7, 68(RSP)
#define AdJ MOVW	R8, (R5)(R7)
#define AdK MOVW	R8, 68(RSP)
#define AdL MOVW	R8, 76(RSP)
#define AdM MOVW	R9, 68(RSP)
#define AdN MOVW	ZR, (R3)(R5)
#define AdO MOVW	ZR, (R5)(R7)
#define AdP MOVW	l2+16(FP), R4
#define AdQ MOVW R5, 32(RSP)
#define AdR MOVWU	R5, R4
#define AdS MOVWU	R6, R7
#define AdT MOVWU	R7, R8
#define AdU SUB	$1, R1, R2
#define AdV SUB	$1, R1, R5
#define AdW SUB	$1, R1, R6
#define AdX SUB	$1, R10, R10
#define AdY SUB	$1, R15, R15
#define AdZ SUB	$1, R3, R1
#define Ada MOVW	(R7)(R4), R4
#define Adb MOVW	100(RSP), R5
#define Adc MOVW	100(RSP), R6
#define Add MOVW	104(RSP), R7
#define Ade MOVW	112(RSP), R1
#define Adf MOVW	64(RSP), R3
#define Adg MOVW	64(RSP), R5
#define Adh MOVW	68(RSP), R3
#define Adi MOVW	72(RSP), R2
#define Adj MOVW	72(RSP), R3
#define Adk MOVW	72(RSP), R4
#define Adl MOVW	72(RSP), R6
#define Adm MOVW	76(RSP), R0
#define Adn MOVW	80(RSP), R5
#define Ado MOVW	80(RSP), R6
#define Adp MOVW	84(RSP), R1
#define Adq MOVW	88(RSP), R4
#define Adr MOVW	92(RSP), R8
#define Ads MOVW	R0, (R4)(R5)
#define Adt MOVW	R1, (R4)(R0)
#define Adu MOVW	R1, 68(RSP)
#define Adv MOVW	R10, 72(RSP)
#define Adw MOVW	R10, 84(RSP)
#define Adx MOVW	R11, 88(RSP)
#define Ady MOVW	R2, (R3)(R1)
#define Adz MOVW	R2, 84(RSP)
#define Ae MOVD 24(RSP), R0
#define Ae0 MOVD	$4096, R6
#define Ae1 MOVD	$48, R2
#define Ae2 MOVD	$64, R15
#define Ae3 MOVD	$65534, R13
#define Ae4 MOVD	120(RSP), R11
#define Ae5 MOVD	120(RSP), R4
#define Ae6 MOVD	128(RSP), R11
#define Ae7 MOVD	168(R0), R9
#define Ae8 MOVD	168(R3), R1
#define Ae9 MOVD	168(R6), R7
#define AeA CMPW	$2, R11
#define AeB CMPW	$2, R2
#define AeC CMPW	$2, R5
#define AeD CMPW	$63, R7
#define AeE CMPW	R10, R13
#define AeF CMPW	R10, R2
#define AeG CMPW	R15, R14
#define AeH CMPW	R17, R19
#define AeI CMPW	R3, R4
#define AeJ CMPW	R7, R12
#define AeK CMPW	R7, R6
#define AeL CMPW	R9, R12
#define AeM CSEL	NE, R5, R6, R5
#define AeN LDP	40(R0), (R3, R5)
#define AeO LSL	$2, R5, R2
#define AeP MOVB	R5, (R4)(R11)
#define AeQ MOVBU	(R3)(R9), R9
#define AeR MOVBU	(R4)(R11), R11
#define AeS MOVBU	(R4)(R13), R13
#define AeT MOVBU	(R4)(R7), R7
#define AeU MOVBU	R4, R5
#define AeV MOVD	$-1, R4
#define AeW MOVD	$1, R16
#define AeX MOVD	$2, R0
#define AeY MOVD	$3, R0
#define AeZ MOVD	$4, R0
#define Aea ADD	$16, R2, R5
#define Aeb ADD	$36, R4, R7
#define Aec ADD	$4, R1, R2
#define Aed ADD	$4, R10, R11
#define Aee ADD	$4, R11, R12
#define Aef ADD	$42, R1, R5
#define Aeg ADD	$8, R1, R2
#define Aeh ADD	R12<<1, R12, R12
#define Aei ADD	R13<<1, R13, R13
#define Aej ADD	R3, R2, R2
#define Aek ADD	R6, R8, R10
#define Ael ADD	R6, R9, R11
#define Aem ADD	R7<<4, R4, R4
#define Aen ADD	R8, R2, R8
#define Aeo ADD	R9, R8, R5
#define Aep AND	$31, R8, R8
#define Aeq AND	$31, R9, R9
#define Aer CBNZW	R2, a1
#define Aes CBNZW	R6, ae
#define Aet CBZW	R6, a3
#define Aeu CBZW	R8, a1
#define Aev CLZW	R2, R2
#define Aew CMP	R3, R0
#define Aex CMP	R4, R0
#define Aey CMP	R6, R7
#define Aez CMPW	$1, R11
#define Af STP (R0, R1), 8(RSP)
#define Af0 MOVW	(R5)(R9), R10
#define Af1 MOVW	(R6)(R16), R16
#define Af2 MOVW	100(RSP), R3
#define Af3 MOVW	108(RSP), R8
#define Af4 MOVW	56(RSP), R7
#define Af5 MOVW	60(RSP), R5
#define Af6 MOVW	64(R0), R4
#define Af7 MOVW	72(RSP), R13
#define Af8 MOVW	76(RSP), R12
#define Af9 MOVW	84(RSP), R3
#define AfA MOVD	ZR, (R6)(R8)
#define AfB MOVD	ZR, (R7)(R9)
#define AfC MOVD	ZR, R12
#define AfD MOVD	l1+16(FP), R2
#define AfE MOVD	·_consts+112(SB), R5
#define AfF MOVD	·_consts+32(SB), R3
#define AfG MOVD l0+8(FP), R1
#define AfH MOVH	R6, (R3)(R5)
#define AfI MOVHU	(R5)(R13), R13
#define AfJ MOVW	(R2)(R3), R3
#define AfK MOVW	(R2)(R3), R5
#define AfL MOVW	(R3)(R1), R0
#define AfM MOVW	(R3)(R6), R7
#define AfN MOVW	(R3)(R7), R3
#define AfO MOVW	(R3)(R8), R3
#define AfP MOVW	(R3)(R8), R8
#define AfQ MOVW	(R3)(R9), R9
#define AfR MOVW	(R4)(R19), R19
#define AfS MOVW	(R4)(R3), R3
#define AfT MOVW	(R4)(R5), R7
#define AfU MOVW	(R4)(R9), R10
#define AfV MOVW	(R5)(R14), R14
#define AfW MOVW	(R5)(R23), R23
#define AfX MOVW	(R5)(R3), R3
#define AfY MOVW	(R5)(R4), R4
#define AfZ MOVW	(R5)(R6), R9
#define Afa MOVD	312(RSP), R9
#define Afb MOVD	64(RSP), R3
#define Afc MOVD	72(RSP), R6
#define Afd MOVD	80(RSP), R2
#define Afe MOVD	88(RSP), R9
#define Aff MOVD	R1, R16
#define Afg MOVD	R10, R1
#define Afh MOVD	R13, R1
#define Afi MOVD	R16, R2
#define Afj MOVD	R2, (R4)(R7)
#define Afk MOVD	R2, (R5)(R1)
#define Afl MOVD	R2, l1+16(FP)
#define Afm MOVD	R4, 104(RSP)
#define Afn MOVD	R4, 88(RSP)
#define Afo MOVD	R5, 168(R2)
#define Afp MOVD	R7, (R5)(R8)
#define Afq MOVD	R7, 136(RSP)
#define Afr MOVD	R7, R2
#define Afs MOVD	R7, R6
#define Aft MOVD	R8, 104(RSP)
#define Afu MOVD	R8, 88(RSP)
#define Afv MOVD	R9, R6
#define Afw MOVD	Ty3(SB), R5
#define Afx MOVD	Ty5(SB), R5
#define Afy MOVD	ZR, (R3)(R1)
#define Afz MOVD	ZR, (R3)(R5)
#define Ag MOVD m+0(FP), R0
#define Ag0 ADD	$32, R13, R13
#define Ag1 ADD	$32, R14, R14
#define Ag2 ADD	$32, R2, R2
#define Ag3 ADD	$32, R20, R20
#define Ag4 ADD	$36, R1, R2
#define Ag5 ADD	$4, R1, R4
#define Ag6 ADD	$4, R1, R9
#define Ag7 ADD	$4, R12, R13
#define Ag8 ADD	$4, R2, R5
#define Ag9 ADD	$4, R2, R6
#define AgA MOVW	l0+8(FP), R0
#define AgB MOVW	l1+12(FP), R4
#define AgC MOVW R0, r0+32(FP)
#define AgD MOVWU	R2, R3
#define AgE MOVWU	R4, R5
#define AgF MOVWU	R6, R8
#define AgG SUB	$1, R13, R13
#define AgH SUB	$1, R5, R2
#define AgI SUB	$1, R6, R4
#define AgJ SUB	$32, R5, R6
#define AgK SUB	$33, R1, R2
#define AgL SUB	$4, R7, R7
#define AgM SUB	R4, R5, R4
#define AgN ADD	$100, R1, R1
#define AgO ADD	$104, R1, R2
#define AgP ADD	$12, R1, R2
#define AgQ ADD	$12, R1, R4
#define AgR ADD	$12, R4, R5
#define AgS ADD	$16, R1, R4
#define AgT ADD	$16, R1, R5
#define AgU ADD	$16, R14, R14
#define AgV ADD	$16, R4, R4
#define AgW ADD	$2, R1, R5
#define AgX ADD	$32, R1, R1
#define AgY ADD	$32, R10, R10
#define AgZ ADD	$32, R12, R12
#define Aga MOVW	84(RSP), R7
#define Agb MOVW	92(RSP), R10
#define Agc MOVW	92(RSP), R6
#define Agd MOVW	96(RSP), R12
#define Age MOVW	R1, (R0)(R2)
#define Agf MOVW	R1, (R5)(R3)
#define Agg MOVW	R1, 64(R0)
#define Agh MOVW	R1, 92(RSP)
#define Agi MOVW	R10, (R6)(R9)
#define Agj MOVW	R12, (R4)(R5)
#define Agk MOVW	R12, 96(RSP)
#define Agl MOVW	R4, 68(RSP)
#define Agm MOVW	R5, (R3)(R7)
#define Agn MOVW	R5, 60(RSP)
#define Ago MOVW	R6, (R2)(R1)
#define Agp MOVW	R6, 64(RSP)
#define Agq MOVW	R6, 84(RSP)
#define Agr MOVW	R7, (R4)(R5)
#define Ags MOVW	R7, 92(RSP)
#define Agt MOVW	R8, 72(RSP)
#define Agu MOVW	R9, 64(R0)
#define Agv MOVW	R9, 76(RSP)
#define Agw MOVW	R9, 84(RSP)
#define Agx MOVW	ZR, (R3)(R4)
#define Agy MOVW	ZR, (R4)(R1)
#define Agz MOVW	ZR, (R4)(R2)
#define Ah NO_LOCAL_POINTERS
#define Ah0 CMP	R12, R5
#define Ah1 CMP	R2, R4
#define Ah2 CMP	R9, R7
#define Ah3 CMPW	$1, R3
#define Ah4 CMPW	$1, R6
#define Ah5 CMPW	$10, R5
#define Ah6 CMPW	$10, R6
#define Ah7 CMPW	$2, R4
#define Ah8 CMPW	$5, R2
#define Ah9 CMPW	$63, R5
#define AhA ADD	R9<<1, R9, R9
#define AhB AND	R3->8, R4, R3
#define AhC CALL Hp5(SB)
#define AhD CALL ·Fn21(SB)
#define AhE CBNZW	R0, a2
#define AhF CBNZW	R0, a8
#define AhG CBNZW	R4, a3
#define AhH CBNZW	R6, ai
#define AhI CBNZW	R7, a1
#define AhJ CBNZW	R7, a3
#define AhK CBZW	R11, a9
#define AhL CBZW	R5, a9
#define AhM CBZW	R6, a5
#define AhN CBZW	R7, ab
#define AhO CBZW	R7, ac
#define AhP CBZW	R9, a1
#define AhQ CBZW	R9, a3
#define AhR CBZW	R9, a4
#define AhS CBZW	R9, aa
#define AhT CLZW	R10, R10
#define AhU CLZW	R12, R12
#define AhV CLZW	R13, R13
#define AhW CLZW	R14, R14
#define AhX CLZW	R20, R20
#define AhY CMP	$0, R2
#define AhZ CMP	R10, R4
#define Aha ADD	$40, R1, R1
#define Ahb ADD	$40, R1, R4
#define Ahc ADD	$40, R1, R7
#define Ahd ADD	$44, R1, R7
#define Ahe ADD	$52, R1, R6
#define Ahf ADD	$8, R10, R10
#define Ahg ADD	$8, R2, R2
#define Ahh ADD	$8, R2, R4
#define Ahi ADD	$8, R2, R9
#define Ahj ADD	$8, R4, R1
#define Ahk ADD	R0, R5, R6
#define Ahl ADD	R1, R5, R0
#define Ahm ADD	R10, R9, R5
#define Ahn ADD	R11, R12, R12
#define Aho ADD	R14, R11, R11
#define Ahp ADD	R14, R13, R13
#define Ahq ADD	R14<<1, R14, R14
#define Ahr ADD	R15, R16, R15
#define Ahs ADD	R17<<1, R17, R17
#define Aht ADD	R2<<3, R5, R2
#define Ahu ADD	R4, R2, R2
#define Ahv ADD	R4, R6, R4
#define Ahw ADD	R4<<2, R2, R2
#define Ahx ADD	R5, R2, R2
#define Ahy ADD	R6, R8, R6
#define Ahz ADD	R7<<4, R3, R3
#define Ai MOVD R0, 8(RSP)
#define Ai0 MOVD	$25, R2
#define Ai1 MOVD	$256, R5
#define Ai2 MOVD	$3, R2
#define Ai3 MOVD	$610, R19
#define Ai4 MOVD	$64, R16
#define Ai5 MOVD	$64, R23
#define Ai6 MOVD	$65280, R10
#define Ai7 MOVD	$65535, R15
#define Ai8 MOVD	$8, R16
#define Ai9 MOVD	$8232, R6
#define AiA LDP	40(R0), (R4, R12)
#define AiB LDP	40(R0), (R4, R8)
#define AiC LDP	40(R0), (R5, R7)
#define AiD LDP	40(R0), (R6, R10)
#define AiE LDP	40(R3), (R5, R7)
#define AiF LSL	R12, R17, R12
#define AiG LSL	R6, R7, R6
#define AiH MOVB	(R5)(R8), R8
#define AiI MOVB	ZR, (R3)(R5)
#define AiJ MOVB	ZR, (R6)(R8)
#define AiK MOVBU	(R0)(R3), R3
#define AiL MOVBU	(R5)(R3), R3
#define AiM MOVBU	(R5)(R6), R9
#define AiN MOVBU	(R5)(R7), R7
#define AiO MOVBU	(R5)(R8), R8
#define AiP MOVBU	(R5)(R9), R9
#define AiQ MOVBU	R12, R12
#define AiR MOVBU	R7, R7
#define AiS MOVD	$-1, R17
#define AiT MOVD	$1, R14
#define AiU MOVD	$1, R26
#define AiV MOVD	$1, R30
#define AiW MOVD	$1114080, R9
#define AiX MOVD	$2, R5
#define AiY MOVD	$22107124, R1
#define AiZ MOVD	$22107124, R4
#define Aia CMPW	$8, R11
#define Aib CMPW	$9, R5
#define Aic CMPW	R10, R11
#define Aid CMPW	R12, R11
#define Aie CMPW	R14, R15
#define Aif CMPW	R15, R16
#define Aig CMPW	R16, R17
#define Aih CMPW	R19, R20
#define Aii CMPW	R23, R24
#define Aij CMPW	R3, R1
#define Aik CMPW	R4, R2
#define Ail CMPW	R6, R8
#define Aim CMPW	R6, R9
#define Ain CMPW	R7, R2
#define Aio CMPW	R7, R9
#define Aip CMPW	R8, R11
#define Aiq CMPW	R9, R6
#define Air CSEL	LO, R7, R8, R8
#define Ais CSET	EQ, R6
#define Ait CSET	EQ, R8
#define Aiu CSET	HI, R0
#define Aiv CSET	LO, R7
#define Aiw EOR	$-128, R7, R7
#define Aix EOR	R2, R4, R2
#define Aiy LDP	40(R0), (R3, R10)
#define Aiz LDP	40(R0), (R3, R8)
#define Aj MOVW l0+8(FP), R1
#define Aj0 MOVD	R5, (R4)(R7)
#define Aj1 MOVD	R5, 104(RSP)
#define Aj2 MOVD	R5, 128(RSP)
#define Aj3 MOVD	R5, 160(RSP)
#define Aj4 MOVD	R5, R10
#define Aj5 MOVD	R6, R12
#define Aj6 MOVD	R6, R9
#define Aj7 MOVD	R7, 112(RSP)
#define Aj8 MOVD	R7, 72(RSP)
#define Aj9 MOVD	R8, 144(RSP)
#define AjA MOVD	304(RSP), R9
#define AjB MOVD	312(RSP), R8
#define AjC MOVD	32(R0), R1
#define AjD MOVD	32(R3), R2
#define AjE MOVD	72(RSP), R9
#define AjF MOVD	80(RSP), R10
#define AjG MOVD	96(RSP), R10
#define AjH MOVD	96(RSP), R2
#define AjI MOVD	R0, R11
#define AjJ MOVD	R1, R8
#define AjK MOVD	R10, 104(RSP)
#define AjL MOVD	R11, 104(RSP)
#define AjM MOVD	R11, 112(RSP)
#define AjN MOVD	R11, 128(RSP)
#define AjO MOVD	R11, 88(RSP)
#define AjP MOVD	R11, R2
#define AjQ MOVD	R13, 112(RSP)
#define AjR MOVD	R15, R1
#define AjS MOVD	R19, R16
#define AjT MOVD	R2, (R4)(R8)
#define AjU MOVD	R2, (R9)(R3)
#define AjV MOVD	R2, 96(RSP)
#define AjW MOVD	R3, R7
#define AjX MOVD	R3, R9
#define AjY MOVD	R4, R10
#define AjZ MOVD	R5, (R4)(R3)
#define Aja MOVD	$8232, R8
#define Ajb MOVD	$92, R10
#define Ajc MOVD	(R4)(R2), R2
#define Ajd MOVD	(R5)(R9), R9
#define Aje MOVD	104(RSP), R9
#define Ajf MOVD	112(RSP), R11
#define Ajg MOVD	112(RSP), R13
#define Ajh MOVD	112(RSP), R7
#define Aji MOVD	112(RSP), R8
#define Ajj MOVD	120(RSP), R3
#define Ajk MOVD	120(RSP), R5
#define Ajl MOVD	120(RSP), R7
#define Ajm MOVD	128(RSP), R3
#define Ajn MOVD	128(RSP), R6
#define Ajo MOVD	136(RSP), R3
#define Ajp MOVD	136(RSP), R5
#define Ajq MOVD	136(RSP), R9
#define Ajr MOVD	144(RSP), R7
#define Ajs MOVD	144(RSP), R9
#define Ajt MOVD	176(RSP), R4
#define Aju MOVD	256(RSP), R17
#define Ajv MOVD	264(RSP), R13
#define Ajw MOVD	272(RSP), R14
#define Ajx MOVD	280(RSP), R12
#define Ajy MOVD	288(RSP), R11
#define Ajz MOVD	296(RSP), R10
#define Ak MOVWU	R6, R6
#define Ak0 MOVW	112(RSP), R6
#define Ak1 MOVW	120(RSP), R15
#define Ak2 MOVW	140(RSP), R14
#define Ak3 MOVW	160(RSP), R2
#define Ak4 MOVW	188(RSP), R19
#define Ak5 MOVW	72(RSP), R11
#define Ak6 MOVW	72(RSP), R9
#define Ak7 MOVW	76(RSP), R10
#define Ak8 MOVW	76(RSP), R11
#define Ak9 MOVW	76(RSP), R17
#define AkA MOVW	(R3)(R11), R11
#define AkB MOVW	(R3)(R14), R17
#define AkC MOVW	(R3)(R5), R8
#define AkD MOVW	(R3)(R7), R8
#define AkE MOVW	(R3)(R8), R9
#define AkF MOVW	(R4)(R12), R13
#define AkG MOVW	(R4)(R22), R22
#define AkH MOVW	(R4)(R7), R1
#define AkI MOVW	(R4)(R8), R4
#define AkJ MOVW	(R4)(R8), R7
#define AkK MOVW	(R4)(R8), R8
#define AkL MOVW	(R5)(R10), R5
#define AkM MOVW	(R5)(R12), R5
#define AkN MOVW	(R5)(R19), R19
#define AkO MOVW	(R5)(R4), R6
#define AkP MOVW	(R5)(R6), R2
#define AkQ MOVW	(R5)(R8), R1
#define AkR MOVW	(R5)(R8), R10
#define AkS MOVW	(R5)(R9), R5
#define AkT MOVW	(R6)(R10), R10
#define AkU MOVW	(R7)(R9), R9
#define AkV MOVW	(R9)(R15), R16
#define AkW MOVW	(R9)(R21), R21
#define AkX MOVW	100(RSP), R10
#define AkY MOVW	104(RSP), R9
#define AkZ MOVW	108(RSP), R7
#define Aka MOVD	R8, R5
#define Akb MOVD	R8, R7
#define Akc MOVD	R9, 104(RSP)
#define Akd MOVD	R9, 112(RSP)
#define Ake MOVD	R9, 136(RSP)
#define Akf MOVD	R9, 72(RSP)
#define Akg MOVD	R9, R3
#define Akh MOVD	Ty0(SB), R6
#define Aki MOVD	Ty4(SB), R5
#define Akj MOVD	ZR, (R2)(R5)
#define Akk MOVD	ZR, (R4)(R5)
#define Akl MOVD	ZR, R13
#define Akm MOVD	·_consts+8(SB), R2
#define Akn MOVH	R7, (R3)(R5)
#define Ako MOVH	R7, (R4)(R8)
#define Akp MOVHU	(R5)(R1), R1
#define Akq MOVHU	(R5)(R11), R11
#define Akr MOVHU	(R9)(R12), R12
#define Aks MOVHU	R2, R2
#define Akt MOVW	(R0)(R3), R4
#define Aku MOVW	(R0)(R7), R7
#define Akv MOVW	(R2)(R10), R10
#define Akw MOVW	(R2)(R17), R17
#define Akx MOVW	(R2)(R3), R1
#define Aky MOVW	(R2)(R8), R8
#define Akz MOVW	(R3)(R10), R10
#define Al MOVWU	R5, R5
#define Al0 SUB	$4, R8, R9
#define Al1 SUB	$48, R5, R6
#define Al2 SUB	$8, R3, R1
#define Al3 SUB	$8, R5, R2
#define Al4 SUB	$8, R6, R4
#define Al5 SUB	$8, R8, R8
#define Al6 SUB	R12, R15, R12
#define Al7 SUB	R20, R23, R20
#define Al8 SUB	R7, R6, R6
#define Al9 TBZ	$63, R1, a4
#define AlA MOVW	R7, 64(RSP)
#define AlB MOVW	R8, 64(RSP)
#define AlC MOVW	R8, 84(RSP)
#define AlD MOVW	R8, 88(RSP)
#define AlE MOVW	R8, 92(RSP)
#define AlF MOVW	R9, (R3)(R8)
#define AlG MOVW	R9, (R4)(R5)
#define AlH MOVW	R9, (R5)(R10)
#define AlI MOVW	R9, (R6)(R10)
#define AlJ MOVW	R9, 92(RSP)
#define AlK MOVW	ZR, (R2)(R5)
#define AlL MOVW	ZR, (R3)(R1)
#define AlM MOVW	l1+12(FP), R3
#define AlN MOVW	l1+12(FP), R5
#define AlO MOVW	l2+16(FP), R0
#define AlP MOVWU	R1, R10
#define AlQ MOVWU	R10, R11
#define AlR MOVWU	R3, R7
#define AlS MOVWU	R5, R7
#define AlT MOVWU	R9, R11
#define AlU ORR	$128, R2, R2
#define AlV STPW (R5, R6), 32(RSP)
#define AlW SUB	$1, R11, R11
#define AlX SUB	$1, R14, R14
#define AlY SUB	$1, R20, R20
#define AlZ SUB	$4, R1, R1
#define Ala MOVW	84(RSP), R0
#define Alb MOVW	84(RSP), R12
#define Alc MOVW	88(RSP), R0
#define Ald MOVW	88(RSP), R10
#define Ale MOVW	88(RSP), R11
#define Alf MOVW	88(RSP), R9
#define Alg MOVW	96(RSP), R2
#define Alh MOVW	96(RSP), R8
#define Ali MOVW	R0, 72(RSP)
#define Alj MOVW	R0, 76(RSP)
#define Alk MOVW	R1, (R4)(R3)
#define All MOVW	R10, 64(R0)
#define Alm MOVW	R11, 72(RSP)
#define Aln MOVW	R12, 76(RSP)
#define Alo MOVW	R16, (R9)(R15)
#define Alp MOVW	R2, R2
#define Alq MOVW	R3, 72(RSP)
#define Alr MOVW	R3, 80(RSP)
#define Als MOVW	R4, (R0)(R2)
#define Alt MOVW	R4, 72(RSP)
#define Alu MOVW	R5, 68(RSP)
#define Alv MOVW	R5, 80(RSP)
#define Alw MOVW	R6, 80(RSP)
#define Alx MOVW	R6, R6
#define Aly MOVW	R7, (R3)(R5)
#define Alz MOVW	R7, 60(RSP)
#define Am STPW (R1, R2), 16(RSP)
#define Am0 ADD	$40, R6, R7
#define Am1 ADD	$44, R1, R1
#define Am2 ADD	$44, R1, R10
#define Am3 ADD	$44, R1, R3
#define Am4 ADD	$44, R1, R4
#define Am5 ADD	$44, R14, R12
#define Am6 ADD	$52, R1, R3
#define Am7 ADD	$52, R1, R7
#define Am8 ADD	$56, R1, R7
#define Am9 ADD	$56, R2, R15
#define AmA ADD	$20, R2, R5
#define AmB ADD	$24, R1, R10
#define AmC ADD	$24, R1, R4
#define AmD ADD	$24, R1, R5
#define AmE ADD	$24, R1, R6
#define AmF ADD	$24, R1, R7
#define AmG ADD	$24, R1, R9
#define AmH ADD	$24, R2, R2
#define AmI ADD	$24, R5, R6
#define AmJ ADD	$24, R7, R8
#define AmK ADD	$32, R1, R4
#define AmL ADD	$32, R1, R8
#define AmM ADD	$32, R3, R3
#define AmN ADD	$36, R1, R9
#define AmO ADD	$36, R5, R7
#define AmP ADD	$36, R6, R8
#define AmQ ADD	$4, R1, R8
#define AmR ADD	$4, R13, R13
#define AmS ADD	$4, R13, R14
#define AmT ADD	$4, R14, R15
#define AmU ADD	$4, R17, R19
#define AmV ADD	$4, R19, R20
#define AmW ADD	$4, R2, R10
#define AmX ADD	$4, R2, R3
#define AmY ADD	$4, R4, R4
#define AmZ ADD	$4, R6, R6
#define Ama TBZ	$63, R5, a5
#define Amb TBZ	$63, R7, a0
#define Amc ADD	$1, R1, R5
#define Amd ADD	$1, R12, R12
#define Ame ADD	$1, R16, R16
#define Amf ADD	$1, R2, R3
#define Amg ADD	$1, R2, R8
#define Amh ADD	$1, R3, R3
#define Ami ADD	$1, R3, R9
#define Amj ADD	$1, R7, R11
#define Amk ADD	$1, R8, R9
#define Aml ADD	$1, R9, R10
#define Amm ADD	$104, R1, R3
#define Amn ADD	$108, R1, R8
#define Amo ADD	$1160, R1, R1
#define Amp ADD	$1160, R7, R1
#define Amq ADD	$12, R1, R1
#define Amr ADD	$12, R1, R8
#define Ams ADD	$12, R2, R3
#define Amt ADD	$12, R2, R6
#define Amu ADD	$16, R13, R14
#define Amv ADD	$16, R5, R9
#define Amw ADD	$16, R7, R10
#define Amx ADD	$20, R1, R10
#define Amy ADD	$20, R1, R5
#define Amz ADD	$20, R1, R6
#define An MOVW	l1+12(FP), R2
#define An0 CALL ·Fn243(SB)
#define An1 CALL ·Fn247(SB)
#define An2 CALL ·gcasmH3(SB)
#define An3 CBNZW	R0, a5
#define An4 CBNZW	R10, a2
#define An5 CBNZW	R5, a0
#define An6 CBNZW	R5, a1
#define An7 CBNZW	R5, a2
#define An8 CBNZW	R5, a5
#define An9 CBNZW	R6, a1
#define AnA ADD	R3<<4, R7, R3
#define AnB ADD	R4, R3, R3
#define AnC ADD	R4, R7, R4
#define AnD ADD	R4<<4, R6, R4
#define AnE ADD	R5, R15, R5
#define AnF ADD	R6<<2, R1, R1
#define AnG ADD	R6<<4, R4, R4
#define AnH ADD	R8, R7, R7
#define AnI ADD	R9, R10, R11
#define AnJ ADD	R9, R4, R4
#define AnK ADD	R9, R7, R7
#define AnL ADD	R9<<2, R7, R7
#define AnM AND	$-33, R5, R6
#define AnN AND	$3, R8, R8
#define AnO AND	$31, R10, R10
#define AnP AND	$31, R2, R2
#define AnQ AND	$31, R3, R3
#define AnR AND	$31, R7, R7
#define AnS AND	$4095, R14, R15
#define AnT AND	$4095, R16, R17
#define AnU AND	$4095, R20, R21
#define AnV AND	$4095, R22, R23
#define AnW CALL Fn308(SB)
#define AnX CALL Fn327(SB)
#define AnY CALL ·Fn182(SB)
#define AnZ CALL ·Fn205(SB)
#define Ana ADD	$8, R1, R9
#define Anb ADD	$8, R12, R11
#define Anc ADD	$8, R14, R17
#define And ADD	$8, R2, R16
#define Ane ADD	$8, R4, R10
#define Anf ADD	$8, R5, R11
#define Ang ADD	$8, R7, R12
#define Anh ADD	R1, R2, R0
#define Ani ADD	R10, R14, R14
#define Anj ADD	R10, R9, R9
#define Ank ADD	R10<<1, R10, R10
#define Anl ADD	R11, R11, R11
#define Anm ADD	R11, R12, R11
#define Ann ADD	R13, R14, R13
#define Ano ADD	R14, R12, R12
#define Anp ADD	R14, R14, R14
#define Anq ADD	R14<<5, R4, R1
#define Anr ADD	R16, R17, R16
#define Ans ADD	R16<<1, R16, R16
#define Ant ADD	R2, R1, R1
#define Anu ADD	R2, R3, R2
#define Anv ADD	R2, R7, R7
#define Anw ADD	R20, R17, R17
#define Anx ADD	R2<<2, R1, R1
#define Any ADD	R2<<2, R3, R3
#define Anz ADD	R3<<1, R3, R3
#define Ao MOVWU	R7, R7
#define Ao0 MOVB	R2, (R0)(R1)
#define Ao1 MOVB	R3, (R0)(R4)
#define Ao2 MOVB	R6, (R5)(R9)
#define Ao3 MOVB	ZR, (R3)(R6)
#define Ao4 MOVB	ZR, (R5)(R4)
#define Ao5 MOVB	ZR, (R5)(R6)
#define Ao6 MOVBU	(R2)(R7), R7
#define Ao7 MOVBU	(R2)(R9), R9
#define Ao8 MOVBU	(R3)(R1), R1
#define Ao9 MOVBU	(R3)(R6), R6
#define AoA CMPW	R8, R10
#define AoB CMPW	R8, R12
#define AoC CMPW	R8, R14
#define AoD CMPW	R9, R15
#define AoE CMPW	R9, R19
#define AoF CSEL	LO, R5, R6, R3
#define AoG EOR	$-128, R12, R12
#define AoH LDP	(R5), (R0, R26)
#define AoI LDP	(R6), (R6, R26)
#define AoJ LDP	(R7), (R7, R26)
#define AoK LDP	40(R0), (R3, R4)
#define AoL LDP	40(R0), (R3, R9)
#define AoM LDP	40(R2), (R5, R6)
#define AoN LSL	$16, R0, R2
#define AoO LSL	$2, R11, R11
#define AoP LSL	$2, R13, R13
#define AoQ LSL	$2, R17, R17
#define AoR LSL	$2, R2, R2
#define AoS LSL	$2, R4, R4
#define AoT LSL	$3, R2, R2
#define AoU LSL	$3, R4, R4
#define AoV LSL	$5, R5, R3
#define AoW LSL	R8, R17, R8
#define AoX LSL	R9, R17, R9
#define AoY MOVB	(R4)(R11), R11
#define AoZ MOVB	R13, (R4)(R14)
#define Aoa CMPW	$1, R10
#define Aob CMPW	$1, R22
#define Aoc CMPW	$13, R4
#define Aod CMPW	$133, R1
#define Aoe CMPW	$254, R2
#define Aof CMPW	$254, R5
#define Aog CMPW	$26, R6
#define Aoh CMPW	$32768, R8
#define Aoi CMPW	$32768, R9
#define Aoj CMPW	$35, R5
#define Aok CMPW	$45, R5
#define Aol CMPW	$46, R5
#define Aom CMPW	$63, R6
#define Aon CMPW	$63, R8
#define Aoo CMPW	R10, R12
#define Aop CMPW	R10, R17
#define Aoq CMPW	R10, R20
#define Aor CMPW	R12, R6
#define Aos CMPW	R13, R11
#define Aot CMPW	R13, R15
#define Aou CMPW	R13, R16
#define Aov CMPW	R14, R16
#define Aow CMPW	R15, R20
#define Aox CMPW	R21, R22
#define Aoy CMPW	R5, R11
#define Aoz CMPW	R6, R11
#define Ap MOVD	R4, 168(R0)
#define Ap0 MOVD	160(RSP), R17
#define Ap1 MOVD	160(RSP), R3
#define Ap2 MOVD	160(RSP), R9
#define Ap3 MOVD	168(R0), R16
#define Ap4 MOVD	168(R2), R6
#define Ap5 MOVD	168(R3), R6
#define Ap6 MOVD	168(R6), R8
#define Ap7 MOVD	176(RSP), R10
#define Ap8 MOVD	176(RSP), R15
#define Ap9 MOVD	176(RSP), R9
#define ApA MOVD	$7935, R3
#define ApB MOVD	$8, R10
#define ApC MOVD	$8, R12
#define ApD MOVD	(R0)(R4), R4
#define ApE MOVD	(R3)(R7), R7
#define ApF MOVD	(R4)(R10), R10
#define ApG MOVD	(R4)(R11), R6
#define ApH MOVD	(R4)(R7), R7
#define ApI MOVD	(R4)(R9), R6
#define ApJ MOVD	(R5)(R6), R6
#define ApK MOVD	(R6)(R7), R7
#define ApL MOVD	(R9)(R2), R2
#define ApM MOVD	104(RSP), R11
#define ApN MOVD	104(RSP), R14
#define ApO MOVD	104(RSP), R2
#define ApP MOVD	112(RSP), R16
#define ApQ MOVD	120(RSP), R2
#define ApR MOVD	120(RSP), R22
#define ApS MOVD	128(RSP), R2
#define ApT MOVD	128(RSP), R26
#define ApU MOVD	136(RSP), R21
#define ApV MOVD	136(RSP), R4
#define ApW MOVD	136(RSP), R8
#define ApX MOVD	144(RSP), R3
#define ApY MOVD	144(RSP), R5
#define ApZ MOVD	152(RSP), R3
#define Apa MOVBU	(R4)(R10), R10
#define Apb MOVBU	(R5)(R3), R6
#define Apc MOVBU	(R6)(R12), R12
#define Apd MOVBU	(R9)(R12), R12
#define Ape MOVBU	R11, R11
#define Apf MOVBU	R3, R4
#define Apg MOVBU	R5, R6
#define Aph MOVD	$-1, R11
#define Api MOVD	$-1, R14
#define Apj MOVD	$1, R15
#define Apk MOVD	$1, R19
#define Apl MOVD	$1, R25
#define Apm MOVD	$1024, R6
#define Apn MOVD	$112, R3
#define Apo MOVD	$2, R10
#define App MOVD	$20, R1
#define Apq MOVD	$25053440, R1
#define Apr MOVD	$25053440, R2
#define Aps MOVD	$25065588, R5
#define Apt MOVD	$28, R10
#define Apu MOVD	$55136, R3
#define Apv MOVD	$61, R4
#define Apw MOVD	$64, R5
#define Apx MOVD	$65280, R2
#define Apy MOVD	$65535, R24
#define Apz MOVD	$65539, R2
#define Aq MOVD	R3, R0
#define Aq0 MOVD	R9, 144(RSP)
#define Aq1 MOVD	Ty0(SB), R7
#define Aq2 MOVD	Ty1(SB), R6
#define Aq3 MOVD	Ty1(SB), R8
#define Aq4 MOVD	Ty5(SB), R4
#define Aq5 MOVD	Ty6(SB), R5
#define Aq6 MOVD	ZR, (R3)(R2)
#define Aq7 MOVD	ZR, (R4)(R2)
#define Aq8 MOVD	ZR, (R5)(R2)
#define Aq9 MOVD	ZR, (R5)(R4)
#define AqA MOVD	R13, R7
#define AqB MOVD	R14, 104(RSP)
#define AqC MOVD	R14, R1
#define AqD MOVD	R14, R2
#define AqE MOVD	R16, 168(RSP)
#define AqF MOVD	R16, R10
#define AqG MOVD	R16, R19
#define AqH MOVD	R19, R0
#define AqI MOVD	R19, R1
#define AqJ MOVD	R2, (R0)(R4)
#define AqK MOVD	R2, 80(RSP)
#define AqL MOVD	R3, 168(R1)
#define AqM MOVD	R6, (R4)(R10)
#define AqN MOVD	R6, (R4)(R8)
#define AqO MOVD	R6, 128(RSP)
#define AqP MOVD	R6, 136(RSP)
#define AqQ MOVD	R6, 144(RSP)
#define AqR MOVD	R7, (R4)(R6)
#define AqS MOVD	R7, 120(RSP)
#define AqT MOVD	R7, 128(RSP)
#define AqU MOVD	R7, 168(R5)
#define AqV MOVD	R8, 120(RSP)
#define AqW MOVD	R8, 128(RSP)
#define AqX MOVD	R8, 136(RSP)
#define AqY MOVD	R8, 152(RSP)
#define AqZ MOVD	R8, 168(R6)
#define Aqa MOVD	184(RSP), R7
#define Aqb MOVD	184(RSP), R8
#define Aqc MOVD	192(RSP), R7
#define Aqd MOVD	200(RSP), R12
#define Aqe MOVD	304(RSP), R10
#define Aqf MOVD	32(R0), R9
#define Aqg MOVD	32(R6), R7
#define Aqh MOVD	320(RSP), R8
#define Aqi MOVD	72(RSP), R8
#define Aqj MOVD	80(RSP), R9
#define Aqk MOVD	96(RSP), R24
#define Aql MOVD	R0, (R3)(R1)
#define Aqm MOVD	R0, R15
#define Aqn MOVD	R10, 128(RSP)
#define Aqo MOVD	R10, 80(RSP)
#define Aqp MOVD	R10, 96(RSP)
#define Aqq MOVD	R10, R4
#define Aqr MOVD	R11, 96(RSP)
#define Aqs MOVD	R11, R13
#define Aqt MOVD	R11, R5
#define Aqu MOVD	R12, 200(RSP)
#define Aqv MOVD	R12, 88(RSP)
#define Aqw MOVD	R13, 104(RSP)
#define Aqx MOVD	R13, 120(RSP)
#define Aqy MOVD	R13, R0
#define Aqz MOVD	R13, R12
#define Ar MOVWU	R1, R1
#define Ar0 MOVW	(R5)(R6), R10
#define Ar1 MOVW	(R5)(R6), R5
#define Ar2 MOVW	(R5)(R6), R8
#define Ar3 MOVW	(R5)(R7), R1
#define Ar4 MOVW	(R5)(R7), R9
#define Ar5 MOVW	(R5)(R8), R6
#define Ar6 MOVW	(R6)(R2), R3
#define Ar7 MOVW	(R6)(R4), R4
#define Ar8 MOVW	(R7)(R8), R9
#define Ar9 MOVW	(R8)(R12), R12
#define ArA MOVW	(R2)(R6), R8
#define ArB MOVW	(R2)(R7), R7
#define ArC MOVW	(R3)(R12), R12
#define ArD MOVW	(R3)(R13), R13
#define ArE MOVW	(R3)(R13), R14
#define ArF MOVW	(R3)(R23), R23
#define ArG MOVW	(R3)(R4), R1
#define ArH MOVW	(R3)(R4), R8
#define ArI MOVW	(R3)(R5), R4
#define ArJ MOVW	(R3)(R5), R6
#define ArK MOVW	(R3)(R5), R7
#define ArL MOVW	(R4)(R13), R1
#define ArM MOVW	(R4)(R13), R13
#define ArN MOVW	(R4)(R13), R5
#define ArO MOVW	(R4)(R14), R14
#define ArP MOVW	(R4)(R17), R17
#define ArQ MOVW	(R4)(R2), R8
#define ArR MOVW	(R4)(R5), R1
#define ArS MOVW	(R4)(R5), R9
#define ArT MOVW	(R4)(R7), R5
#define ArU MOVW	(R4)(R8), R1
#define ArV MOVW	(R5)(R10), R15
#define ArW MOVW	(R5)(R13), R14
#define ArX MOVW	(R5)(R15), R16
#define ArY MOVW	(R5)(R20), R20
#define ArZ MOVW	(R5)(R3), R7
#define Ara MOVD	ZR, (R5)(R7)
#define Arb MOVD	ZR, (R6)(R1)
#define Arc MOVD	·_consts+128(SB), R4
#define Ard MOVD	·_consts+152(SB), R12
#define Are MOVD	·_consts+16(SB), R2
#define Arf MOVD	·_consts+160(SB), R10
#define Arg MOVD	·_consts+160(SB), R17
#define Arh MOVD	·_consts+224(SB), R3
#define Ari MOVD l4+40(FP), R5
#define Arj MOVH	R2, (R0)(R1)
#define Ark MOVH	R4, (R3)(R1)
#define Arl MOVH	R5, (R2)(R3)
#define Arm MOVH	R6, (R4)(R5)
#define Arn MOVH	R6, (R9)(R7)
#define Aro MOVH	R8, (R5)(R7)
#define Arp MOVH	ZR, (R3)(R5)
#define Arq MOVHU	(R0)(R6), R6
#define Arr MOVHU	(R2)(R8), R8
#define Ars MOVHU	(R3)(R4), R4
#define Art MOVHU	(R3)(R5), R7
#define Aru MOVHU	(R4)(R5), R6
#define Arv MOVHU	(R4)(R6), R6
#define Arw MOVHU	(R5)(R14), R14
#define Arx MOVW	(R0)(R5), R1
#define Ary MOVW	(R0)(R8), R8
#define Arz MOVW	(R2)(R4), R4
#define As CALL	Tbnd(SB)
#define As0 MOVW	R13, R14
#define As1 MOVW	R14, 80(RSP)
#define As2 MOVW	R15, (R9)(R12)
#define As3 MOVW	R17, (R3)(R14)
#define As4 MOVW	R2, (R0)(R3)
#define As5 MOVW	R2, (R5)(R1)
#define As6 MOVW	R2, (R6)(R1)
#define As7 MOVW	R2, (R6)(R3)
#define As8 MOVW	R2, (R6)(R8)
#define As9 MOVW	R2, 56(RSP)
#define AsA MOVW	84(RSP), R10
#define AsB MOVW	84(RSP), R11
#define AsC MOVW	84(RSP), R5
#define AsD MOVW	84(RSP), R8
#define AsE MOVW	88(RSP), R7
#define AsF MOVW	92(RSP), R2
#define AsG MOVW	92(RSP), R4
#define AsH MOVW	92(RSP), R5
#define AsI MOVW	R0, (R3)(R5)
#define AsJ MOVW	R0, (R4)(R1)
#define AsK MOVW	R0, (R4)(R6)
#define AsL MOVW	R0, (R6)(R8)
#define AsM MOVW	R0, 56(RSP)
#define AsN MOVW	R0, 84(RSP)
#define AsO MOVW	R0, 88(RSP)
#define AsP MOVW	R1, (R2)(R3)
#define AsQ MOVW	R1, (R4)(R13)
#define AsR MOVW	R1, (R4)(R5)
#define AsS MOVW	R1, 64(R5)
#define AsT MOVW	R1, 80(RSP)
#define AsU MOVW	R1, 88(RSP)
#define AsV MOVW	R10, (R4)(R5)
#define AsW MOVW	R10, 60(RSP)
#define AsX MOVW	R10, 76(RSP)
#define AsY MOVW	R11, 76(RSP)
#define AsZ MOVW	R11, 84(RSP)
#define Asa MOVW	(R8)(R4), R4
#define Asb MOVW	(R9)(R13), R13
#define Asc MOVW	(R9)(R17), R17
#define Asd MOVW	(R9)(R5), R5
#define Ase MOVW	(R9)(R6), R6
#define Asf MOVW	100(RSP), R9
#define Asg MOVW	104(RSP), R8
#define Ash MOVW	108(RSP), R10
#define Asi MOVW	112(RSP), R11
#define Asj MOVW	112(RSP), R8
#define Ask MOVW	116(RSP), R11
#define Asl MOVW	116(RSP), R8
#define Asm MOVW	128(RSP), R2
#define Asn MOVW	56(RSP), R0
#define Aso MOVW	56(RSP), R5
#define Asp MOVW	60(RSP), R17
#define Asq MOVW	60(RSP), R4
#define Asr MOVW	60(RSP), R7
#define Ass MOVW	64(R0), R9
#define Ast MOVW	64(RSP), R7
#define Asu MOVW	64(RSP), R9
#define Asv MOVW	68(RSP), R5
#define Asw MOVW	72(RSP), R0
#define Asx MOVW	76(RSP), R9
#define Asy MOVW	80(RSP), R11
#define Asz MOVW	80(RSP), R2
#define At CALL	Tsig(SB)
#define At0 MOVWU	R2, R9
#define At1 MOVWU	R3, R6
#define At2 MOVWU	R3, R9
#define At3 MOVWU	R4, R1
#define At4 MOVWU	R4, R2
#define At5 MOVWU	R8, R10
#define At6 MOVWU	R8, R12
#define At7 MOVWU	R8, R9
#define At8 MVN	R14, R15
#define At9 ORR	$4, R2, R2
#define AtA MOVW	ZR, (R4)(R6)
#define AtB MOVW	ZR, (R4)(R7)
#define AtC MOVW	ZR, (R5)(R6)
#define AtD MOVW	ZR, (R6)(R11)
#define AtE MOVW	ZR, (R8)(R9)
#define AtF MOVW	l0+8(FP), R10
#define AtG MOVW	l0+8(FP), R12
#define AtH MOVW	l0+8(FP), R3
#define AtI MOVW	l1+12(FP), R7
#define AtJ MOVW	l1+12(FP), R8
#define AtK MOVW	l2+16(FP), R13
#define AtL MOVW	l2+16(FP), R2
#define AtM MOVW	l2+24(FP), R3
#define AtN MOVW	l3+20(FP), R1
#define AtO MOVW	l3+20(FP), R8
#define AtP MOVW	l4+24(FP), R6
#define AtQ MOVW l2+24(FP), R3
#define AtR MOVW l3+32(FP), R4
#define AtS MOVW l5+28(FP), R6
#define AtT MOVWU	R0, R1
#define AtU MOVWU	R11, R13
#define AtV MOVWU	R11, R9
#define AtW MOVWU	R12, R13
#define AtX MOVWU	R12, R14
#define AtY MOVWU	R13, R11
#define AtZ MOVWU	R2, R10
#define Ata MOVW	R2, 96(RSP)
#define Atb MOVW	R3, (R6)(R4)
#define Atc MOVW	R3, l2+24(FP)
#define Atd MOVW	R4, (R3)(R6)
#define Ate MOVW	R4, 80(RSP)
#define Atf MOVW	R4, 84(RSP)
#define Atg MOVW	R5, (R4)(R3)
#define Ath MOVW	R5, 64(RSP)
#define Ati MOVW	R5, 84(RSP)
#define Atj MOVW	R5, 88(RSP)
#define Atk MOVW	R5, l4+24(FP)
#define Atl MOVW	R6, (R4)(R9)
#define Atm MOVW	R6, 92(RSP)
#define Atn MOVW	R7, (R3)(R8)
#define Ato MOVW	R7, (R4)(R10)
#define Atp MOVW	R7, 56(RSP)
#define Atq MOVW	R7, 80(RSP)
#define Atr MOVW	R7, 84(RSP)
#define Ats MOVW	R7, 88(RSP)
#define Att MOVW	R8, (R4)(R7)
#define Atu MOVW	R9, (R5)(R6)
#define Atv MOVW	R9, 64(RSP)
#define Atw MOVW	R9, 72(RSP)
#define Atx MOVW	R9, R10
#define Aty MOVW	ZR, (R2)(R1)
#define Atz MOVW	ZR, (R3)(R6)
#define Au MOVD	Ty2(SB), R2
#define Au0 TBZ	$63, R4, ak
#define Au1 TBZ	$63, R5, a3
#define Au2 TBZ	$63, R6, a4
#define Au3 TBZ	$63, R6, a6
#define Au4 TBZ	$63, R6, a7
#define Au5 UBFIZ	$5, R14, $12, R14
#define Au6 UBFIZ	$5, R16, $12, R14
#define Au7 UBFIZ	$5, R2, $32, R2
#define Au8 UBFIZ	$5, R20, $12, R20
#define Au9 UBFIZ	$5, R22, $12, R20
#define AuA SUB	$8, R7, R6
#define AuB SUB	$8, R9, R10
#define AuC SUB	R15<<2, R14, R14
#define AuD SUB	R17<<2, R14, R14
#define AuE SUB	R2, R1, R2
#define AuF SUB	R21<<2, R20, R20
#define AuG SUB	R23<<2, R20, R20
#define AuH SUB	R3, R5, R3
#define AuI SUB	R5, R4, R4
#define AuJ SUB	R5, R7, R1
#define AuK SUB	R6, R5, R6
#define AuL SUB	R9, R10, R9
#define AuM SUB	R9, R15, R9
#define AuN TBNZ	$0, R8, a2
#define AuO TBZ	$63, R1, a3
#define AuP TBZ	$63, R1, a6
#define AuQ TBZ	$63, R1, a7
#define AuR TBZ	$63, R1, a8
#define AuS TBZ	$63, R1, a9
#define AuT TBZ	$63, R1, af
#define AuU TBZ	$63, R2, a2
#define AuV TBZ	$63, R3, a2
#define AuW TBZ	$63, R3, a4
#define AuX TBZ	$63, R4, a3
#define AuY TBZ	$63, R4, a5
#define AuZ TBZ	$63, R4, a6
#define Aua ORR	R1, R2, R1
#define Aub ORR	R11<<6, R12, R11
#define Auc ORR	R6<<6, R7, R6
#define Aud SUB	$1, R1, R7
#define Aue SUB	$1, R16, R16
#define Auf SUB	$1, R3, R11
#define Aug SUB	$1, R3, R4
#define Auh SUB	$1, R7, R1
#define Aui SUB	$1, R7, R4
#define Auj SUB	$1, R9, R3
#define Auk SUB	$1, R9, R5
#define Aul SUB	$160, R1, R2
#define Aum SUB	$32, R6, R7
#define Aun SUB	$32, R7, R8
#define Auo SUB	$4, R3, R3
#define Aup SUB	$57344, R1, R2
#define Auq SUB	$65, R6, R6
#define Aur SUB	$8, R1, R2
#define Aus SUB	$8, R1, R7
#define Aut SUB	$8, R1, R8
#define Auu SUB	$8, R10, R11
#define Auv SUB	$8, R3, R8
#define Auw SUB	$8, R5, R10
#define Aux SUB	$8, R5, R6
#define Auy SUB	$8, R6, R10
#define Auz SUB	$8, R6, R8
#define Av MOVW l1+12(FP), R2
#define Av0 MOVHU	(R4)(R11), R11
#define Av1 MOVHU	(R4)(R16), R16
#define Av2 MOVHU	(R5)(R12), R12
#define Av3 MOVHU	(R6)(R12), R12
#define Av4 MOVHU	(R9)(R12), R17
#define Av5 MOVHU	(R9)(R13), R13
#define Av6 ORR	R12<<6, R11, R11
#define Av7 SBFX	$8, R4, $24, R4
#define Av8 STP (R2, R3), 24(RSP)
#define Av9 STP (R4, R5), 40(RSP)
#define AvA MADDW	R11, R8, R7, R7
#define AvB MOVBU	(R4)(R16), R16
#define AvC MOVBU	(R5)(R10), R10
#define AvD MOVBU	(R6)(R14), R14
#define AvE MOVD	$2863311531, R10
#define AvF MOVD	·_consts+104(SB), R24
#define AvG MOVD	·_consts+112(SB), R1
#define AvH MOVD	·_consts+120(SB), R24
#define AvI MOVD	·_consts+144(SB), R7
#define AvJ MOVD	·_consts+152(SB), R10
#define AvK MOVD	·_consts+152(SB), R5
#define AvL MOVD	·_consts+152(SB), R7
#define AvM MOVD	·_consts+152(SB), R9
#define AvN MOVD	·_consts+16(SB), R8
#define AvO MOVD	·_consts+160(SB), R12
#define AvP MOVD	·_consts+224(SB), R10
#define AvQ MOVD	·_consts+224(SB), R9
#define AvR MOVD	·_consts+232(SB), R12
#define AvS MOVD	·_consts+24(SB), R1
#define AvT MOVD	·_consts+272(SB), R8
#define AvU MOVD	·_consts+280(SB), R8
#define AvV MOVD	·_consts+32(SB), R6
#define AvW MOVD	·_consts+40(SB), R4
#define AvX MOVD	·_consts+72(SB), R5
#define AvY MOVD	·_consts+8(SB), R3
#define AvZ MOVHU	(R3)(R10), R10
#define Ava UBFX	$16, R15, $16, R15
#define Avb UBFX	$16, R2, $16, R2
#define Avc UBFX	$16, R8, $16, R8
#define Avd UBFX	$16, R9, $16, R9
#define Ave ADD	R14<<2, R10, R10
#define Avf ADD	R19<<1, R19, R19
#define Avg ADD	R20<<1, R20, R20
#define Avh ADD	R22<<2, R23, R22
#define Avi CSEL	HI, R11, R13, R11
#define Avj CSEL	LO, R12, R11, R11
#define Avk CSEL	LO, R17, R12, R12
#define Avl CSEL	LO, R25, R20, R20
#define Avm CSINC	HI, R14, R11, R11
#define Avn LDP	40(R0), (R3, R11)
#define Avo LDP	40(R0), (R5, R9)
#define Avp LDP	40(R0), (R6, R8)
#define Avq LDP	40(R0), (R6, R9)
#define Avr LDP	40(R0), (R7, R11)
#define Avs LDP	40(R0), (R7, R8)
#define Avt LDP	40(R0), (R8, R9)
#define Avu LDP	40(R2), (R4, R5)
#define Avv LDP	72(R0), (R6, R7)
#define Avw LDP	·_consts+104(SB), (R22, R23)
#define Avx LDP	·_consts+48(SB), (R4, R5)
#define Avy LDP	·_consts+64(SB), (R8, R9)
#define Avz LDP	·_consts+80(SB), (R9, R10)
#define Aw MOVWU	R9, R9
#define Awa STPW (R3, R4), 32(RSP)
#define Awb UBFIZ	$1, R9, $16, R9
#define Awc UBFX	$1, R5, $31, R5
#define Awd UBFX	$1, R9, $31, R9
#define Awe UBFX	$11, R4, $21, R4
#define Awf UBFX	$11, R4, $21, R5
#define Awg UBFX	$12, R2, $20, R4
#define Awh UBFX	$12, R2, $6, R2
#define Awi UBFX	$16, R10, $16, R10
#define Awj UBFX	$16, R12, $16, R12
#define Awk UBFX	$16, R13, $16, R13
#define Awl UBFX	$16, R14, $16, R14
#define Awm UBFX	$16, R2, $16, R1
#define Awn UBFX	$16, R20, $16, R20
#define Awo UBFX	$18, R2, $14, R4
#define Awp UBFX	$4, R4, $59, R6
#define Awq UBFX	$6, R2, $26, R2
#define Awr UBFX	$8, R17, $4, R17
#define Aws UBFX	$8, R4, $24, R4
#define Ax MOVWU	R8, R8
#define Ay MOVW R0, r0+16(FP)
#define Az MOVD	R3, 168(R0)
#define Ba SUB	$1, R4, R4
#define Bb MOVWU	R4, R4
#define Bc MOVD	R4, R1
#define Bd MOVWU	R2, R2
#define Be MOVD	ZR, R0
#define Bf MOVW	l2+16(FP), R3
#define Bg MOVWU	R10, R10
#define Bh MOVD	168(R0), R4
#define Bi MOVD	ZR, R2
#define Bj MOVWU	R3, R3
#define Bk MOVD	m+0(FP), R3
#define Bl SUB	$1, R3, R3
#define Bm MOVW R3, 24(RSP)
#define Bn JMP	a2
#define Bo MOVD	32(R0), R5
#define Bp CALL	(R3)
#define Bq MOVD	R5, R1
#define Br MOVWU	R11, R11
#define Bs MOVD	(R26), R3
#define Bt MOVWU	R12, R12
#define Bu LDP	(R3), (R3, R26)
#define Bv MOVW 24(RSP), R0
#define Bw MOVW R0, r0+24(FP)
#define Bx MOVW l2+16(FP), R3
#define By MOVD	R0, R1
#define Bz MOVD	32(R0), R3
#define Ca MOVD	R4, R0
#define Cb MOVD	R0, R3
#define Cc MOVD	R0, R4
#define Cd MOVD	R3, R1
#define Ce MOVD	m+0(FP), R2
#define Cf MOVD	32(R0), R4
#define Cg MOVD	ZR, R1
#define Ch JMP	a5
#define Ci MOVD	32(R3), R4
#define Cj MOVD	R2, R0
#define Ck MOVWU	R13, R13
#define Cl MOVD	168(R0), R3
#define Cm MOVD	R5, 168(R0)
#define Cn JMP	a1
#define Co MOVD	168(R3), R5
#define Cp JMP	a4
#define Cq MOVWU	R14, R14
#define Cr MOVD	$1, R0
#define Cs JMP	a3
#define Ct HINT	$0
#define Cu JMP	a6
#define Cv JMP	a7
#define Cw CALL	(R2)
#define Cx MOVD	(R26), R2
#define Cy MOVD	R2, R1
#define Cz MOVD	R4, R3
#define Da JMP	a8
#define Db MOVW	R1, l0+8(FP)
#define Dc MOVD	R5, R4
#define Dd MOVW R1, 16(RSP)
#define De TBZ	$63, R4, a0
#define Df MOVWU	R15, R15
#define Dg LDP	(R4), (R4, R26)
#define Dh SUB	$1, R5, R5
#define Di MOVD	$1, R2
#define Dj MOVD	168(R0), R5
#define Dk MOVD	168(R0), R6
#define Dl MOVD	R1, R0
#define Dm MOVD	R6, R1
#define Dn JMP	a9
#define Do MOVD	32(R2), R3
#define Dp MOVD	R2, 168(R0)
#define Dq JMP	af
#define Dr MOVWU	R16, R16
#define Ds MOVD	80(RSP), R4
#define Dt JMP	ab
#define Du MOVW	(R3)(R4), R4
#define Dv TBZ	$63, R3, a0
#define Dw JMP	aa
#define Dx MOVD	32(R0), R2
#define Dy MOVD	R6, 168(R0)
#define Dz CMP	R5, R4
#define Ea MOVD	R0, R5
#define Eb CALL ·Fn20(SB)
#define Ec CMP	R4, R3
#define Ed MOVD	R0, m+0(FP)
#define Ee MOVD	R3, R2
#define Ef MOVW	R2, l1+12(FP)
#define Eg SUB	$1, R6, R6
#define Eh ADD	R5<<4, R4, R4
#define Ei CMP	R1, R3
#define Ej MOVD	R1, R5
#define Ek MOVW	l1+12(FP), R1
#define El MOVD	72(RSP), R5
#define Em MOVW	76(RSP), R7
#define En SUB	$1, R4, R3
#define Eo MOVD	ZR, R6
#define Ep CMP	R5, R3
#define Eq MOVD	168(R2), R4
#define Er MOVD	88(RSP), R6
#define Es MOVD	m+0(FP), R4
#define Et MOVW	(R3)(R4), R5
#define Eu MOVW	(R4)(R5), R5
#define Ev MOVW	(R5)(R6), R7
#define Ew MOVW R0, r0+8(FP)
#define Ex ADD	R4<<4, R3, R3
#define Ey MOVD	R3, R5
#define Ez JMP	ad
#define Fa MOVW	(R3)(R5), R5
#define Fb MOVW 32(RSP), R0
#define Fc MOVD	96(RSP), R6
#define Fd MOVW	80(RSP), R7
#define Fe MOVWU	R1, R5
#define Ff MOVWU	R17, R17
#define Fg CALL ·Fn19(SB)
#define Fh MOVD	32(R0), R6
#define Fi MOVW	R3, l2+16(FP)
#define Fj JMP	ac
#define Fk JMP	aj
#define Fl MOVD	$1, R1
#define Fm MOVD	88(RSP), R5
#define Fn MOVD	96(RSP), R4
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
#define Fo MOVD	R2, R3
#define Fp MOVW	124(RSP), R5
#define Fq MOVW	72(RSP), R7
#define Fr MOVW	l3+20(FP), R4
#define Fs JMP	ae
#define Ft LSR	$5, R3, R5
#define Fu MOVD	R0, R2
#define Fv MOVD	R0, R6
#define Fw MOVD	R5, R3
#define Fx MOVD	R7, R1
#define Fy MOVD	R8, R1
#define Fz MOVD	ZR, R7
#define Ga MOVW	(R3)(R5), R3
#define Gb MOVW	R5, R5
#define Gc MOVW	R7, (R4)(R6)
#define Gd ADD	R3<<4, R4, R3
#define Ge BNE	a4
#define Gf MOVD	$1, R6
#define Gg MOVD	88(RSP), R4
#define Gh MOVW	(R5)(R9), R9
#define Gi AND	$31, R5, R5
#define Gj CALL Hp1(SB)
#define Gk CMP	R6, R3
#define Gl MOVD	96(RSP), R5
#define Gm MOVD	R4, 80(RSP)
#define Gn MOVW	(R4)(R5), R6
#define Gp MOVW	R3, R5
#define Gq MOVW	R5, R4
#define Gr MOVW	R7, 64(R0)
#define Gs MOVW	R7, 76(RSP)
#define Gt MOVW	l0+8(FP), R5
#define Gu MOVWU	R1, R6
#define Gv BEQ	a1
#define Gw BEQ	a5
#define Gx BNE	a3
#define Gy CMP	R7, R4
#define Gz CMPW	$0, R0
#define Ha CMPW	R4, R5
#define Hb JMP	ah
#define Hc MOVD	R6, R4
#define Hd MOVD	Ty0(SB), R1
#define He MOVD	Ty0(SB), R5
#define Hf STPW (R3, R4), 24(RSP)
#define Hg MOVD	104(RSP), R4
#define Hh MOVD	168(R4), R5
#define Hi MOVD	R4, 168(R3)
#define Hj MOVD	R5, 96(RSP)
#define Hk MOVW	l0+8(FP), R4
#define Hl MOVWU	R19, R19
#define Hm MOVWU	R20, R20
#define Hn ADD	$12, R1, R5
#define Ho MOVD	168(R2), R3
#define Hp MOVD	R1, R4
#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp4 ·gcasmH4
#define Hp5 ·gcasmH5
#define Hq MOVD	ZR, R5
#define Hr MOVD	ZR, R9
#define Hs MOVW l3+20(FP), R4
#define Ht SUB	$1, R2, R2
#define Hu BEQ	a4
#define Hv BNE	a6
#define Hw BNE	a9
#define Hx CMPW	R10, R3
#define Hy LDP	40(R0), (R5, R6)
#define Hz MOVBU	(R4)(R5), R5
#define Ia MOVD	$-1, R15
#define Ib MOVD	$2264400, R1
#define Ic MOVD	$4, R2
#define Id MOVD	112(RSP), R5
#define Ie MOVD	R5, R0
#define If MOVD	Ty1(SB), R4
#define Ig MOVW	(R5)(R10), R10
#define Ih SUB	$1, R7, R7
#define Ii ADD	$4, R1, R1
#define Ij ADD	R3<<4, R5, R3
#define Ik BEQ	a7
#define Il BNE	a7
#define Im CALL ·Fn11(SB)
#define In MOVD	104(RSP), R3
#define Io MOVD	168(R0), R7
#define Ip MOVD	32(R2), R4
#define Iq MOVD	R3, R4
#define Ir MOVD	R4, R2
#define Is MOVD	R4, R5
#define It MOVD	R6, R0
#define Iu MOVD	ZR, R10
#define Iv MOVD	ZR, R3
#define Iw MOVW	R6, 64(R0)
#define Ix MOVWU	R2, R7
#define Iy MOVWU	R22, R22
#define Iz SUB	$1, R5, R4
#define Ja ADD	R4, R5, R2
#define Jb BGT	a4
#define Jc BNE	a2
#define Jd BNE	ac
#define Je MOVD	ZR, R8
#define Jf MOVW	64(R0), R6
#define Jg MOVWU	R21, R21
#define Jh TBZ	$63, R5, a0
#define Ji ADD	$4, R2, R2
#define Jj BEQ	a3
#define Jk BHS	aa
#define Jl BNE	aa
#define Jm CSET	NE, R6
#define Jn LDP	40(R0), (R3, R7)
#define Jo LSL	R5, R6, R5
#define Jp MOVD	(R5)(R6), R3
#define Jq MOVD	32(R0), R0
#define Jr MOVD	64(RSP), R5
#define Js MOVD	80(RSP), R8
#define Jt MOVD	88(RSP), R8
#define Ju MOVD	96(RSP), R3
#define Jv MOVD	R2, R4
#define Jw MOVD	R3, 168(R2)
#define Jx MOVD	Ty0(SB), R4
#define Jy MOVD	·_consts+16(SB), R6
#define Jz MOVW	(R5)(R11), R11
#define Ka MOVW	68(RSP), R8
#define Kb MOVW	76(RSP), R6
#define Kc MOVWU	R2, R6
#define Kd BNE	a5
#define Ke BNE	a8
#define Kf BNE	ab
#define Kg CBZW	R7, a1
#define Kh MOVD	$1, R7
#define Ki MOVD	$48, R7
#define Kj MOVD	168(R0), R2
#define Kk MOVD	168(R3), R4
#define Kl MOVD	R1, R6
#define Km MOVD	R5, 168(R3)
#define Kn MOVD	m+0(FP), R5
#define Ko MOVWU	R1, R7
#define Kp ADD	$1, R7, R7
#define Kq ADD	$1, R8, R8
#define Kr ADD	$8, R1, R4
#define Ks BHS	a4
#define Kt BHS	ad
#define Ku BNE	af
#define Kv CALL	(R4)
#define Kw CALL Fn241(SB)
#define Kx CALL ·Fn18(SB)
#define Ky CMPW	R7, R10
#define Kz MOVB	R4, (R3)(R5)
#define La MOVD	(R26), R4
#define Lb MOVD	104(RSP), R7
#define Lc MOVD	168(R0), R1
#define Ld MOVD	32(R0), R7
#define Le MOVD	80(RSP), R5
#define Lf MOVD	R1, R2
#define Lg MOVD	R4, 168(R2)
#define Lh MOVD	R5, R2
#define Li MOVD	R5, R6
#define Lj MOVD	R9, R1
#define Lk MOVD	ZR, R4
#define Ll MOVW	(R4)(R5), R4
#define Lm MOVW	76(RSP), R2
#define Ln MOVW	80(RSP), R8
#define Lo SUB	$1, R6, R5
#define Lp ADD	$1, R5, R5
#define Lq ADD	$8, R1, R6
#define Lr BHI	a0
#define Lt BHS	ae
#define Lu BNE	a1
#define Lv BNE	ad
#define Lw BNE	ae
#define Lx CMP	R6, R5
#define Ly CMP	R7, R5
#define Lz MOVD	112(RSP), R6
#define Ma MOVD	168(R2), R5
#define Mb MOVD	328(RSP), R4
#define Mc MOVD	64(RSP), R6
#define Md MOVD	80(RSP), R6
#define Me MOVD	R6, R3
#define Mf MOVD	R7, R0
#define Mg MOVD	Ty3(SB), R1
#define Mh MOVD	·_consts+16(SB), R1
#define Mi MOVD l1+16(FP), R2
#define Mj MOVW	(R4)(R9), R9
#define Mk MOVW	(R5)(R1), R1
#define Ml MOVW	(R5)(R6), R6
#define Mm MOVW	(R5)(R7), R5
#define Mn MOVW	68(RSP), R4
#define Mo MOVW	R2, 76(RSP)
#define Mp MOVWU	R0, R0
#define Mq SUB	$1, R5, R1
#define Mr BHS	a9
#define Ms BLO	a2
#define Mt BNE	ag
#define Mu CMP	R6, R4
#define Mv CMPW	$1, R5
#define Mw CMPW	R2, R3
#define Mx JMP	ag
#define My JMP	ai
#define Mz JMP	am
#define Na LDP	40(R0), (R4, R5)
#define Nb MOVD	$1, R10
#define Nc MOVD	104(RSP), R6
#define Nd MOVD	112(RSP), R4
#define Ne MOVD	88(RSP), R7
#define Nf MOVD	96(RSP), R7
#define Ng MOVD	R0, R7
#define Nh MOVD	R1, R3
#define Ni MOVD	R5, 88(RSP)
#define Nj MOVD	R6, 64(RSP)
#define Nk MOVD	R7, R4
#define Nl MOVD	R8, R6
#define Nm MOVD	Ty1(SB), R5
#define Nn MOVD	ZR, R11
#define No MOVW	(R4)(R6), R4
#define Np MOVW	(R5)(R7), R8
#define Nq MOVW	116(RSP), R16
#define Nr MOVW	64(R0), R7
#define Ns MOVW	68(RSP), R7
#define Nt MOVW	72(RSP), R5
#define Nu MOVW	72(RSP), R8
#define Nv MOVW	84(RSP), R6
#define Nw MOVW	R7, 72(RSP)
#define Nx MOVW	l4+24(FP), R5
#define Ny MOVWU	R1, R9
#define Nz MOVWU	R2, R5
#define Oa SUB	$1, R4, R1
#define Ob SUB	R5, R1, R1
#define Oc ADD	$1, R9, R9
#define Od ADD	$16, R1, R1
#define Oe ADD	$4, R1, R5
#define Of ADD	R7, R6, R6
#define Og BEQ	a8
#define Oh BEQ	a9
#define Oi BHS	a5
#define Oj BHS	a6
#define Ok BHS	a8
#define Ol BHS	ab
#define Om BLS	a0
#define On CBNZW	R0, a1
#define Oo CMP	R7, R3
#define Op CMPW	R5, R7
#define Oq CMPW	R8, R7
#define Or JMP	ak
#define Os LDP	40(R0), (R4, R7)
#define Ot MOVB	R2, (R3)(R1)
#define Ou MOVD	$1, R4
#define Ov MOVD	$2, R2
#define Ow MOVD	104(RSP), R5
#define Ox MOVD	R4, R7
#define Oy MOVD	R5, 112(RSP)
#define Oz MOVD	R6, 96(RSP)
#define Pa MOVD	R8, 80(RSP)
#define Pb MOVW	(R0)(R3), R3
#define Pc MOVW	(R3)(R2), R2
#define Pd MOVW	(R3)(R4), R3
#define Pe MOVW	(R4)(R1), R1
#define Pf MOVW	(R4)(R2), R2
#define Pg MOVW	(R4)(R6), R7
#define Ph MOVW	(R6)(R7), R7
#define Pi MOVW	(R6)(R8), R8
#define Pj MOVW	64(R0), R5
#define Pk MOVW	84(RSP), R2
#define Pl MOVW	R3, 64(R0)
#define Pm MOVW	R6, (R4)(R5)
#define Pn MOVWU	R23, R23
#define Po SUB	$16, R6, R7
#define Pp SUB	$8, R1, R6
#define Pq BEQ	a2
#define Pr BHI	a1
#define Ps BHS	a7
#define Pt BNE	ai
#define Pu CMPW	$1, R2
#define Pv CMPW	R7, R8
#define Pw JMP	a0
#define Px JMP	ap
#define Py JMP	b0
#define Pz MOVB	(R0), R27
#define Qa MOVD	$-1, R0
#define Qb MOVD	$1, R17
#define Qc MOVD	128(RSP), R7
#define Qd MOVD	R4, R6
#define Qe MOVD	R5, 64(RSP)
#define Qf MOVD	R6, 88(RSP)
#define Qg MOVD	R7, 88(RSP)
#define Qh MOVD	R7, R3
#define Qi MOVD	R8, R4
#define Qj MOVD	m+0(FP), R6
#define Qk MOVW	(R4)(R11), R11
#define Ql MOVW	(R5)(R13), R13
#define Qm MOVW	(R5)(R7), R7
#define Qn MOVW	60(RSP), R2
#define Qo MOVW	72(RSP), R1
#define Qp MOVW	76(RSP), R1
#define Qq MOVW	76(RSP), R8
#define Qr MOVW	80(RSP), R1
#define Qs MOVW	88(RSP), R5
#define Qt MOVW	R4, 64(R0)
#define Qu MOVW	R5, 64(R0)
#define Qv MOVW	R5, 72(RSP)
#define Qw MOVW	R6, (R4)(R7)
#define Qx MOVW	R6, (R5)(R4)
#define Qy MOVWU	R1, R3
#define Qz MOVWU	R1, R4
#define Ra MOVWU	R1, R8
#define Rb TBZ	$63, R1, a0
#define Rc ADD	$4, R1, R7
#define Rd ADD	$4, R9, R10
#define Re ADD	$8, R0, R6
#define Rf ADD	$8, R1, R7
#define Rg ADD	R3<<4, R6, R3
#define Rh BHI	a4
#define Ri BHS	a3
#define Rj BHS	ac
#define Rk BHS	af
#define Rl BHS	ah
#define Rm BLS	a1
#define Rn BNE	ap
#define Ro CBZW	R0, a1
#define Rp CMPW	R1, R3
#define Rq CMPW	R4, R6
#define Rr CMPW	R9, R3
#define Rs JMP	al
#define Rt MOVD	104(RSP), R8
#define Ru MOVD	112(RSP), R3
#define Rv MOVD	120(RSP), R6
#define Rw MOVD	144(RSP), R6
#define Rx MOVD	64(RSP), R4
#define Ry MOVD	80(RSP), R7
#define Rz MOVD	R11, R1
#define Sa MOVD	R6, 104(RSP)
#define Sb MOVD	R6, R5
#define Sc MOVD	R7, 104(RSP)
#define Sd MOVD	R7, 168(R0)
#define Se MOVD	m+0(FP), R1
#define Sf MOVW	(R0)(R2), R2
#define Sg MOVW	(R3)(R1), R1
#define Sh MOVW	(R4)(R7), R4
#define Si MOVW	(R4)(R7), R7
#define Sj MOVW	(R5)(R8), R8
#define Sk MOVW	(R5)(R8), R9
#define Sl MOVW	(R6)(R12), R12
#define Sm MOVW	(R6)(R9), R9
#define Sn MOVW	68(RSP), R1
#define So MOVW	R0, R6
#define Sp MOVW	R2, 60(RSP)
#define Sq MOVW	R6, 68(RSP)
#define Sr MOVW	R6, 76(RSP)
#define Ss MOVW	l0+8(FP), R7
#define St SUB	$1, R1, R1
#define Su SUB	$1, R1, R4
#define Sv SUB	$8, R6, R7
#define Sw TBZ	$63, R2, a0
#define Sx TBZ	$63, R4, a2
#define Sy ADD	$1, R1, R1
#define Sz ADD	$1, R10, R10
#define Ta ADD	$1, R6, R6
#define Tb ADD	$16, R0, R0
#define Tbnd ·gcasmTrapBounds
#define Tc ADD	$8, R1, R1
#define Td ADD	$8, R1, R5
#define Tdiv ·gcasmTrapDivZero
#define Te ADD	R8<<3, R1, R1
#define Tf ADD	R8<<3, R1, R9
#define Tg BHS	a1
#define Th BLS	a5
#define Ti BLS	a7
#define Tj BLT	a3
#define Tk BLT	a7
#define Tl CALL Hp4(SB)
#define Tm CALL ·Fn22(SB)
#define Tn CMP	R1, R0
#define To CMP	R1, R4
#define Tp CMP	R8, R3
#define Tq CMPW	R11, R12
#define Tr CMPW	R12, R13
#define Ts CMPW	R5, R6
#define Tsig ·gcasmTrapIndirectSig
#define Tt CMPW	R9, R10
#define Tu CMPW	R9, R11
#define Tv CSET	LE, R0
#define Tw JMP	bj
#define Tx LDP	(R3), (R0, R26)
#define Ty LDP	40(R0), (R4, R6)
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Tz MOVBU	(R3)(R5), R5
#define Ua MOVD	$-1, R1
#define Ub MOVD	$1, R12
#define Uc MOVD	$1, R3
#define Ud MOVD	$1, R8
#define Ue MOVD	128(RSP), R5
#define Uf MOVD	136(RSP), R7
#define Ug MOVD	144(RSP), R4
#define Uh MOVD	208(RSP), R6
#define Ui MOVD	320(RSP), R6
#define Uj MOVD	72(RSP), R3
#define Uk MOVD	88(RSP), R3
#define Ul MOVD	R10, R3
#define Um MOVD	R2, R10
#define Un MOVD	R3, 112(RSP)
#define Uo MOVD	R3, 96(RSP)
#define Up MOVD	R4, 112(RSP)
#define Uq MOVD	R4, 128(RSP)
#define Ur MOVD	R4, 96(RSP)
#define Us MOVD	R5, 72(RSP)
#define Ut MOVD	R5, R7
#define Uu MOVD	R6, R2
#define Uv MOVD	R6, R8
#define Uw MOVD	R7, 96(RSP)
#define Ux MOVD	Ty1(SB), R1
#define Uy MOVD l2+24(FP), R3
#define Uz MOVW	(R0)(R4), R4
#define Va MOVW	(R4)(R7), R8
#define Vb MOVW	(R5)(R12), R12
#define Vc MOVW	56(RSP), R6
#define Vd MOVW	64(RSP), R6
#define Ve MOVW	80(RSP), R9
#define Vf MOVW	96(RSP), R7
#define Vg MOVW	R6, 56(RSP)
#define Vh MOVW	l0+8(FP), R6
#define Vi MOVWU	R1, R2
#define Vj MOVWU	R2, R8
#define Vk MOVWU	R9, R10
#define Vl SUB	$1, R3, R2
#define Vm SUB	$1, R9, R9
#define Vn TBZ	$63, R6, a0
#define Vo ADD	$1, R0, R0
#define Vp ADD	$1, R4, R4
#define Vq ADD	$12, R1, R6
#define Vr ADD	$16, R1, R6
#define Vs ADD	$4, R1, R6
#define Vt ADD	$8, R2, R5
#define Vu ADD	R4<<4, R5, R4
#define Vv ADD	R5, R4, R2
#define Vw ADD	R7>>1, R6, R8
#define Vx BEQ	a0
#define Vy BEQ	a6
#define Vz BEQ	ae
#define Wa BEQ	ah
#define Wb BHI	a2
#define Wc BHS	a0
#define Wd BHS	ag
#define We BHS	aj
#define Wf BLO	a0
#define Wg BLO	a1
#define Wh BLO	a3
#define Wi BLS	a2
#define Wj BLS	a8
#define Wk CBZW	R0, a3
#define Wl CBZW	R1, a1
#define Wm CBZW	R6, a1
#define Wn CBZW	R6, a2
#define Wo CMNW	$1, R0
#define Wp CMPW	$0, R1
#define Wq CMPW	$0, R2
#define Wr CMPW	$2, R6
#define Ws CMPW	R0, R3
#define Wt CMPW	R13, R14
#define Wu CMPW	R6, R7
#define Wv CMPW	R7, R5
#define Ww LDP	(R4), (R0, R26)
#define Wx LDP	40(R0), (R4, R10)
#define Wy MOVB	R5, (R4)(R6)
#define Wz MOVB	ZR, (R4)(R6)
#define Xa MOVD	$-1, R3
#define Xb MOVD	$1, R5
#define Xc MOVD	$1, R9
#define Xd MOVD	$22107124, R2
#define Xe MOVD	$55136, R13
#define Xf MOVD	(R4)(R6), R6
#define Xg MOVD	(R5)(R3), R3
#define Xh MOVD	120(RSP), R8
#define Xi MOVD	144(RSP), R8
#define Xj MOVD	200(RSP), R7
#define Xk MOVD	32(R0), R8
#define Xl MOVD	32(R3), R5
#define Xm MOVD	32(R5), R6
#define Xn MOVD	72(RSP), R4
#define Xo MOVD	80(RSP), R3
#define Xp MOVD	R1, R7
#define Xq MOVD	R12, R1
#define Xr MOVD	R2, R6
#define Xs MOVD	R3, 80(RSP)
#define Xt MOVD	R5, R8
#define Xu MOVD	R5, R9
#define Xv MOVD	R6, 80(RSP)
#define Xw MOVD	R6, R7
#define Xx MOVD	R7, 80(RSP)
#define Xy MOVD	·_consts+224(SB), R7
#define Xz MOVHU	(R4)(R5), R5
#define Ya MOVW	(R0)(R5), R5
#define Yb MOVW	(R0)(R6), R6
#define Yc MOVW	(R2)(R3), R4
#define Yd MOVW	(R3)(R6), R6
#define Ye MOVW	(R3)(R7), R7
#define Yf MOVW	(R4)(R16), R16
#define Yg MOVW	(R4)(R8), R9
#define Yh MOVW	(R5)(R11), R12
#define Yi MOVW	(R5)(R2), R2
#define Yj MOVW	100(RSP), R1
#define Yk MOVW	64(RSP), R8
#define Yl MOVW	68(RSP), R2
#define Ym MOVW	68(RSP), R6
#define Yn MOVW	72(RSP), R10
#define Yo MOVW	76(RSP), R4
#define Yp MOVW	80(RSP), R3
#define Yq MOVW	88(RSP), R8
#define Yr MOVW	92(RSP), R7
#define Ys MOVW	R0, 68(RSP)
#define Yt MOVW	R1, 76(RSP)
#define Yu MOVW	R11, (R4)(R5)
#define Yv MOVW	R4, l3+20(FP)
#define Yw MOVW	R7, (R4)(R8)
#define Yx MOVW	R7, (R5)(R6)
#define Yy MOVW	R8, 64(R0)
#define Yz MOVW	R8, 80(RSP)
#define Za MOVW	l5+28(FP), R6
#define Zb MOVWU	R2, R4
#define Zc MOVWU	R5, R6
#define Zd ORR	$128, R4, R4
#define Ze SUB	$1, R1, R3
#define Zf SUB	$1, R4, R2
#define Zg SUB	$1, R6, R1
#define Zh SUB	$1, R8, R8
#define Zi SUB	$16, R7, R8
#define Zj SUB	R7>>1, R2, R2
#define Zk TBZ	$63, R3, a3
#define Zl ADD	$1, R2, R2
#define Zm ADD	$32, R8, R8
#define Zn ADD	$32, R9, R9
#define Zo ADD	$36, R1, R5
#define Zp ADD	$4, R3, R3
#define Zq ADD	$8, R2, R6
#define Zr ADD	$8, R2, R7
#define Zs ADD	$8, R2, R8
#define Zt ADD	R1, R3, R1
#define Zu ADD	R2<<1, R2, R2
#define Zv ADD	R4<<1, R4, R4
#define Zw ADD	R5<<4, R3, R3
#define Zx BEQ	ab
#define Zy BHI	aa
#define Zz BHS	a2

TEXT ·Fn10(SB), $80-24
Ah;Ag;Aj;Av;Bx;Hs;Dj;Fh;AbW;Ed;Db;Fi;Yv;Nj;Fz;Bn;a0:;Ar;Arb;Cm;Ab;a1:;Ji;Kp;a2:;Dh;Au1;As9;Alz;Bq;Af;Ad;Ae;Ac;MOVW	56(RSP), R2;Bf;Fr;Mc;Asr;Ea;Aa;a3:;Ab9;Hu;Vj;Pi;CMPW	R8, R4;Lu;Aec;Bd;Uc;MOVB	R3, (R6)(R2);Ar;MOVW	R7, (R6)(R1);Cm;Ab;a4:;Ar;Arb;Cm;Ab

TEXT ·Fn100(SB), $80-12
Ah;Ag;Aj;Bh;De;Db;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Wl;Bo;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a1:;Ap;Ab

TEXT ·Fn101(SB), $16-12
Ah;Ag;MOVD	$6964872, R0;Ew;Ab

TEXT ·Fn103(SB), $96-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;Ze;Az;MOVD	$36, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Are;MOVD	$48, R6;MOVW	R6, (R4)(R2);Bi;Bn;a1:;ADD	$8, R0, R2;Bd;MOVD	$644, R6;MOVD	R6, (R4)(R2);ADD	$16, R0, R2;a2:;Mo;AgH;MOVD	R2, 168(R3);Aq;MOVD	$4, R1;Ai;Dd;Kx;Bv;Ce;Do;Eq;Wk;Ys;Xs;Hq;Cu;a3:;Be;a4:;Qp;Hn;Al;AdN;Fe;Afz;Td;Al;AsI;AgT;Al;AiI;Lg;Dl;Ew;Ab;a5:;Ahk;Ak;Ao3;Lp;Hp;a6:;Oa;AuQ;Qv;Cj;Af;Ad;Ae;Ce;Xo;Nt;By;Abf;a7:;CMPW	$4, R5;Kd;Hp;Cp

TEXT ·Fn104(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;De;Ed;Db;Ef;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;ADD	$17, R1, R6;Ak;Ao5;Ba;Ap;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn105(SB);Fb;Bw;Ab

TEXT ·Fn107(SB), $160-16
Ah;Ag;Aj;Av;Cl;Dv;Db;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Fe;Gn;Rc;Ao;Va;Ail;Il;MOVD	R5, 136(RSP);AbN;Ax;AqW;ADD	R6, R6, R9;Ab3;MOVD	$8, R6;CSEL	NE, R9, R6, R6;Qw;ArU;LSL	$2, R6, R7;CBZW	R7, a6;CBZW	R1, a5;Alw;AsU;Ags;SUB	$8, R1, R9;Aw;MOVD	(R4)(R9), R9;Atx;AnO;MOVD	$1, R11;LSL	R10, R11, R10;MOVW	R10, R11;AcG;SBFIZ	$2, R6, $30, R12;Ahn;Ag7;LSR	$5, R9, R14;MOVD	R14, 112(RSP);MOVW	R14, R15;ADD	R11, R15, R15;MOVD	R15, 104(RSP);ADD	$4, R15, R16;SUB	R10, R1, R17;MOVW	R17, 72(RSP);Tr;MOVD	$-1, R19;CSEL	LO, R19, R13, R13;AeE;CSEL	HI, R13, R10, R13;CMPW	R16, R10;CSEL	LO, R16, R10, R10;CMPW	$32768, R10;Rm;MOVD	$65539, R16;ADD	R10, R16, R10;Awi;AdX;ADD	R13, R16, R13;Awk;AgG;AhT;AgY;Ai4;SUB	R10, R16, R10;Bg;Apk;LSL	R10, R19, R10;AhV;Ag0;SUB	R13, R16, R13;Ck;LSL	R13, R19, R13;AeE;Hu;Bn;a1:;AgG;AhV;CBZW	R13, a2;AdX;Ag0;Ai4;SUB	R13, R16, R13;Ck;Apk;LSL	R13, R19, R13;AhT;AgY;SUB	R10, R16, R10;Bg;LSL	R10, R19, R10;AeE;Hu;a2:;AaZ;Bl;Az;Xq;Aa1;Ai;Am;Fg;Bv;Bk;Ci;Co;Wk;So;Ajl;Of;AaV;Ajh;Adr;Oq;Acb;AhN;AcL;Gs;Je;Alf;Ez;a3:;Ac1;Acn;Adt;Be;Dn;a4:;MOVW	R17, R1;ADD	R11, R1, R1;Dw;a5:;Vl;Dp;Fx;Ai;Dd;Kx;Bv;Ce;Ip;Ma;Fo;Dn;a6:;Vl;Dp;Ai;Dd;Tm;Ce;Ip;Ma;Fo;Be;Dn;a7:;Tc;Ar;Pe;a8:;ADD	$1, R6, R7;Agr;AnF;Ar;Abl;Az;Ab;a9:;Qc;MOVW	R0, (R4)(R7);Uf;MOVW	(R4)(R7), R6;An;By;Aq;Fw;AcQ;Da;aa:;Aus;Ao;Aeq;UBFIZ	$2, R6, $30, R6;ORR	R6<<5, R9, R6;MOVD	R6, (R4)(R7);Ey;Cb;Dl;Dn;ab:;Iz;Hi;Aq;Qo;ApO;Ju;Ai;Am;Bm;Eb;Aa;Cf;Cl;An;Ajp;Ado;MOVD	128(RSP), R8;AaN;MOVD	120(RSP), R1;Dw;ac:;Xt;Ej;ad:;Mq;TBZ	$63, R1, ae;AlC;Aq;Af;Ad;Ae;Bk;Ug;Rv;Em;AsD;Alf;By;ae:;Aeo;Al;Hz;Aek;Bg;Acf;Ad7;Op;BHI	ac;Ej;Dt

TEXT ·Fn11(SB), $112-20
Ah;Ag;Aj;Av;Abe;AdA;Ad0;Dj;Fh;Oz;Qt;AeV;Xp;Cn;a0:;Ii;a1:;Dh;TBZ	$63, R5, a2;AsT;Alt;Bq;Af;Ad;Ae;Qr;An;Adh;Adk;Fc;Ss;Ea;Aa;a2:;Ra;Vp;Pi;CBNZW	R8, a0;CBZW	R2, a4;Auv;CBZW	R4, a3;MOVW	R4, 92(RSP);AlD;By;Be;MOVD	R7, R9;Dn;a3:;MOVWU	R8, R1;Arb;Cu;a4:;ADD	R4<<2, R7, R1;a5:;Pl;Cm;Dl;Ay;Ab;a6:;Al2;Ar;MOVD	(R6)(R1), R1;TBNZ	$32, R1, a7;Cg;Ch;a7:;ADD	R1<<2, R7, R1;Ch;a8:;ADD	$4, R7, R7;Vo;a9:;Dh;TBZ	$63, R5, aa;Gs;AsN;Dl;Bq;Af;Ad;Ae;Se;An;Adh;AsG;Fc;Em;Yq;MOVW	l0+8(FP), R9;Ea;Ala;aa:;CMPW	R4, R0;Zx;MOVWU	R7, R10;AkT;AeF;Ke;SUB	$4, R3, R2;Bd;Ou;MOVB	R4, (R6)(R2);MOVWU	R8, R2;MOVW	R0, (R6)(R2);Dl;MOVD	R9, R7;Cu;ab:;MOVWU	R8, R2;MOVD	ZR, (R6)(R2);Dl;MOVD	R9, R7;Cu

TEXT ·Fn110(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;ADD	$14, R3, R3;Bj;Apb;Ah4;Ge;ADD	$15, R1, R6;Ak;Ix;Np;AiM;CMPW	$9, R8;Lu;Je;Bn;a1:;ADD	$1, R9, R8;AnN;a2:;MOVB	R8, (R5)(R6);Zs;Ax;Abb;Ba;Ap;Aay;Aao;Aad;Eh;Dg;He;Dz;Rn;AcI;Oz;Qg;Pa;Bs;Cy;Bi;Bp;Aa;Bz;Hk;ADD	$17, R4, R5;Al;Us;MOVBU	(R3)(R5), R6;Io;CBNZW	R6, a3;Ek;Vq;Ak;Aa6;SUB	$1, R7, R6;Dy;Aaz;Oo;BHS	ao;Rg;Bu;Aq2;Gk;Aag;Cx;Cw;Aa;Bz;Io;Hk;El;a3:;Fl;Cu;a4:;Ap;Be;Bw;Ab;a5:;Adu;Bs;Ek;Bi;Bp;Aa;Bz;Io;Hk;El;Sn;a6:;SUB	$1, R7, R6;Au4;MOVW	R1, 64(RSP);Un;Dm;Af;Ad;Ae;MOVW	64(RSP), R1;Ru;Hk;El;Fv;Aa;a7:;Ne;AkD;SUB	$9, R8, R9;CMPW	$1, R9;BGT	a8;AhS;Hw;Fs;a8:;CMPW	$3, R9;BLE	ai;CMPW	$4, R9;Vz;a9:;CMPW	$32, R8;Jd;aa:;AaN;MOVBU	(R3)(R9), R10;CMPW	$9, R8;Kf;Je;Ez;ab:;ADD	$1, R10, R8;AnN;Ez;ac:;CMPW	$95, R8;Pt;AaN;MOVBU	(R3)(R9), R10;Sz;AND	$3, R10, R8;Sy;ad:;MOVB	R8, (R3)(R9);Js;AfO;Eg;Dy;AiD;CMP	R10, R3;Aab;Rg;Bu;Akh;Gk;Gw;Rs;ae:;CMPW	$3, R1;Rk;Hc;Cp;af:;Lb;AaC;CMPW	$1, R7;BEQ	ag;Hc;Cp;ag:;Ek;Rc;Ao;MOVD	$14, R8;MOVH	R8, (R3)(R7);Tz;CBNZW	R5, ah;Hn;Al;Ga;Lo;Cm;Hy;Gk;Aaa;Ij;Bu;Nm;Ep;BNE	aj;Cx;Cw;Ce;Do;Ap4;Cj;Hk;ah:;ADD	$14, R4, R1;Ar;MOVB	ZR, (R3)(R1);Dy;Cr;Bw;Ab;ai:;Hc;Cp;aj:;Aq;Bq;Au;At;ak:;As;al:;Aq;Dm;Au;At;am:;As;an:;Aq;Dm;Au;At;ao:;As;ap:;Ca;Bq;Au;At;aq:;As;Ct

TEXT ·Fn111(SB), $112-28
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Zp;Bj;AiL;Ah3;Jl;ADD	$15, R1, R6;Ak;Ix;Np;AiM;CMPW	$9, R8;Lu;Je;Bn;a1:;ADD	$1, R9, R8;AnN;a2:;MOVB	R8, (R5)(R6);Zs;Ax;Abb;Ba;Ap;Aay;Aao;Lt;Eh;Dg;He;Dz;Lv;Alq;Oz;Qg;Pa;Bs;Cy;Bi;Bp;Aa;Bz;Hk;ADD	$14, R4, R5;Al;Dk;AiI;Ne;Ye;CMPW	$32, R7;Jj;Aap;Hv;a3:;AcD;MOVBU	(R3)(R8), R9;Aap;Ge;Iu;Ch;a4:;Aml;AND	$3, R10, R10;a5:;MOVB	R10, (R3)(R8);Js;AfO;Eg;Dy;Avp;Tp;Rj;Rg;Bu;Hd;Ei;Kf;Hj;Gs;AdM;Bs;Ek;Bi;Bp;Aa;Bz;Fn;MOVBU	(R3)(R4), R5;MOVD	$3, R6;Ns;Al8;Em;Aap;CSEL	EQ, R6, ZR, R6;ADD	R5, R6, R5;Dk;MOVB	R5, (R3)(R4);Hk;a6:;AlN;AbK;Al;MOVD	$4, R7;Akn;ADD	$17, R4, R5;Al;Tz;CBZW	R5, a7;Adj;Hc;Dw;a7:;AgE;ArK;ADD	$4, R4, R8;Ax;AkE;Aio;Og;Ahj;Ar;Sg;Dn;a8:;Hj;Lo;ADD	$8, R4, R4;Bb;Afn;ADD	R7, R7, R6;CMPW	$0, R7;MOVD	$8, R7;CSEL	NE, R6, R7, R6;MOVW	R6, (R3)(R8);ArG;Cm;LSL	$2, R6, R2;Ai;Am;AbS;Bv;Bk;Ci;Ap5;Fm;Ads;Gl;AfT;By;Aq;Cz;a9:;ADD	$1, R7, R2;MOVW	R2, (R3)(R5);ADD	R7<<2, R1, R1;Ar;AlL;Adj;Hc;aa:;Ap;Aq;Bw;Ab;ab:;Aq;Au;At;ac:;As;ad:;Ca;Bq;Au;At;ae:;As;Ct

TEXT ·Fn112(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;ADD	$6, R3, R3;Bj;AiL;Ah3;Jl;ADD	$14, R1, R3;Bj;Apb;CMPW	$3, R6;Zy;AcI;ADD	$17, R1, R6;Ak;Oz;MOVBU	(R5)(R6), R7;AhI;ADD	$12, R2, R7;Ao;Mm;Ba;Ap;Os;Ly;BHS	al;Eh;Dg;Nm;Dz;Aaf;Bs;Cy;Bp;Aa;Bo;Bh;Ac;An;In;Fc;a1:;Ix;Np;CMPW	$35, R8;Pq;MOVD	$5, R7;Dn;a2:;Qg;ADD	$15, R1, R8;Ahi;Ax;Pa;Aw;Akf;Cg;Cp;a3:;ADD	$1, R7, R1;An;Ox;Js;AjE;Hc;Ey;In;Fc;a4:;Adu;Ba;AuY;Oy;Bc;Af;Ad;Ae;Sn;An;In;Id;Fc;Ne;Js;AjE;Cc;Aa;a5:;MOVBU	(R5)(R8), R10;Sz;AND	$3, R10, R10;MOVB	R10, (R5)(R8);AkS;Ba;Ap;Wx;Aam;We;Eh;Dg;He;Dz;Pt;Bs;Cy;Bi;Bp;Aa;Bz;Gg;Et;Dk;Aoj;Hv;Ns;MOVHU	R7, R8;CMPW	$6, R8;Wh;Cv;a6:;Ns;a7:;MOVHU	R7, R4;CMPW	$5, R4;Wj;Fu;Be;Hc;Dq;a8:;ADD	$6, R7, R7;An;Xt;Hc;Ey;In;Fc;a9:;SUB	$9, R8, R8;CMPW	$23, R8;BLS	ab;aa:;Ap;Be;Bw;Ab;ab:;MOVW	R8, R8;Xc;LSL	R8, R9, R8;MOVD	$8388627, R9;TSTW	R9, R8;Jd;Fu;Be;Dq;ac:;MOVB	ZR, (R5)(R3);AmX;Bj;MOVH	R7, (R5)(R3);MOVBU	(R5)(R6), R3;CBZW	R3, ad;Fu;Fs;ad:;Ams;Bj;AfX;Ba;Ap;Na;Ep;Rl;Gd;Bu;Ux;Ei;Mt;Bs;Cy;Bp;Ce;Eq;ae:;Cr;af:;Lg;Bw;Ab;ag:;Aq;Au;At;ah:;As;ai:;Ca;Bq;Au;At;aj:;As;ak:;Ca;Bq;Au;At;al:;As;Ct

TEXT ·Fn113(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;ADD	$12, R3, R3;Bj;AiL;Ah3;Gx;Qy;AfX;ADD	$13, R1, R6;Ak;Aci;CMPW	R3, R6;Jc;ADD	$17, R1, R3;Bj;AcI;Apb;An9;Amt;Ak;Ar1;Ba;Ap;Ty;Lx;BHS	ar;Eh;Dg;Nm;Dz;BNE	aq;Bs;Cy;Bp;Aa;Bo;Bh;Ac;An;In;a1:;Kc;Oz;Ev;CMPW	$61, R7;Ke;ADD	$15, R1, R7;Zs;Ao;Qg;Ax;Pa;Cu;a2:;Cg;Cp;a3:;Cg;a4:;Ap;Dl;Bw;Ab;a5:;Ac;An;Ne;Js;Hc;Ey;In;Fc;a6:;Ba;TBZ	$63, R4, a7;Oy;Bc;Af;Ad;Ae;Ac;An;In;Id;Fc;Ne;Js;Cc;Aa;a7:;MOVBU	(R5)(R7), R9;Oc;AND	$3, R9, R9;MOVB	R9, (R5)(R7);Abb;Ba;Ap;Aay;Aao;BHS	ap;Eh;Dg;He;Dz;BNE	ao;Bs;Cy;Bi;Bp;Aa;Bz;Fn;Et;Dk;CMPW	$61, R5;Gw;Ac;An;Hc;Ut;Fc;Ey;In;a8:;ADD	$15, R1, R8;Ahi;Ax;Afu;Aw;MOVD	R9, 80(RSP);Dw;a9:;Bs;Cy;Bi;Bp;Aa;Bo;Bh;Fc;Ev;An;In;Jt;Aqj;aa:;Oa;TBZ	$63, R1, ab;Oy;Gs;Af;Ad;Ae;An;In;Id;Fc;Em;Jt;Aqj;By;Aa;ab:;SUB	$9, R7, R4;Ab4;BGT	ac;CBZW	R4, ae;Lv;Hb;ac:;CMPW	$3, R4;BLE	aj;CMPW	$4, R4;Wa;ad:;CMPW	$32, R7;BNE	aj;ae:;MOVBU	(R5)(R8), R4;Aap;Ku;Lk;Mx;af:;Vp;AND	$3, R4, R4;ag:;MOVB	R4, (R5)(R8);MOVW	(R5)(R9), R4;AdV;Cm;AiC;Gy;Aac;Vu;Dg;Hd;To;Oh;Mz;ah:;ADD	$4, R2, R4;Bb;MOVD	$12, R6;MOVH	R6, (R5)(R4);AiL;CBZW	R3, ai;Hp;Fl;Cp;ai:;Ams;Bj;AfX;Su;Ap;Na;Ep;BHS	al;Gd;Bu;Ux;Ei;Aaf;Bs;Cy;Bp;Cr;Bw;Ab;aj:;Hp;Cg;Cp;ak:;Aq;Au;At;al:;As;am:;Ca;Au;At;an:;As;ao:;Ca;Bq;Au;At;ap:;As;aq:;Ca;Bq;Au;At;ar:;As;Ct

TEXT ·Fn118(SB), $80-20
Ah;Ag;Aj;Av;Cf;Hn;Al;Hz;Kc;Wy;ADD	$13, R1, R5;Al;Hz;ADD	$1, R2, R6;Ak;Wy;ADD	$14, R1, R5;Al;Hz;ADD	$2, R2, R6;Ak;Wy;ADD	$15, R1, R5;Al;Hz;ADD	$3, R2, R6;Ak;Wy;AgT;Al;Hz;Ag9;Ak;Wy;Fe;Eu;Aak;Lq;Ak;No;ADD	$5, R2, R1;Aof;MOVD	$254, R6;CSEL	LO, R5, R6, R5;LSL	$2, R5, R3;AdA;Ir;Ai;Am;Bm;Gj;Mn;ADD	$5, R4, R0;Ay;Ab;a0:;MOVD	$5, R0;Ay;Ab

TEXT ·Fn119(SB), $176-20
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Vq;Ak;AtC;Ko;Ara;AbG;Ax;MOVB	ZR, (R5)(R8);CBZW	R3, a9;At0;AiP;MOVB	R9, (R5)(R6);ADD	$1, R2, R6;Ak;Aci;ADD	$13, R1, R9;Aw;Ao2;ADD	$2, R2, R6;Ak;Aci;ADD	$14, R1, R9;Aw;Ao2;ADD	$3, R2, R6;Ak;Aci;ADD	$15, R1, R9;Aw;Ao2;Ag9;Ak;Aci;MOVB	R6, (R5)(R8);SUB	$5, R3, R3;CBZW	R3, a9;MOVD	R7, 152(RSP);UBFX	$2, R3, $30, R6;Abq;CBZW	R6, a7;Alr;AbN;Ax;Aj9;SUB	$1, R6, R9;Vk;ORR	R10>>1, R9, R9;Vk;ORR	R10>>2, R9, R9;Vk;ORR	R10>>4, R9, R9;Vk;ORR	R10>>8, R9, R9;Vk;ORR	R10>>16, R9, R9;Oc;MOVW	R9, 96(RSP);AkR;LSL	$2, R9, R11;CBZW	R11, a6;CBZW	R10, a5;Adw;Adx;SUB	$8, R10, R12;Bt;MOVD	(R5)(R12), R12;MOVW	R12, R13;AND	$31, R13, R13;AiT;LSL	R13, R14, R13;As0;MOVD	R14, 136(RSP);SBFIZ	$2, R9, $30, R15;ADD	R14, R15, R15;ADD	$4, R15, R16;LSR	$5, R12, R17;MOVD	R17, 128(RSP);MOVW	R17, R19;ADD	R14, R19, R19;MOVD	R19, 120(RSP);AmV;SUB	R13, R10, R21;MOVW	R21, 92(RSP);Aif;MOVD	$-1, R22;CSEL	LO, R22, R16, R16;Aou;CSEL	HI, R16, R13, R16;CMPW	R20, R13;CSEL	LO, R20, R13, R13;CMPW	$32768, R13;Rm;MOVD	$65539, R20;ADD	R13, R20, R13;Awk;AgG;ADD	R16, R20, R16;UBFX	$16, R16, $16, R16;Aue;AhV;Ag0;MOVD	$64, R20;SUB	R13, R20, R13;Ck;MOVD	$1, R22;LSL	R13, R22, R13;CLZW	R16, R16;ADD	$32, R16, R16;SUB	R16, R20, R16;Dr;LSL	R16, R22, R16;Aou;Hu;Bn;a1:;Aue;CLZW	R16, R16;CBZW	R16, a2;AgG;ADD	$32, R16, R16;MOVD	$64, R20;SUB	R16, R20, R16;Dr;MOVD	$1, R22;LSL	R16, R22, R16;AhV;Ag0;SUB	R13, R20, R13;Ck;LSL	R13, R22, R13;Aou;Hu;a2:;MOVD	R12, 104(RSP);En;Az;AjR;AaQ;Ai;Am;Fg;Bv;Bk;Ci;Co;Wk;So;Uf;Of;AqP;Qc;Yq;Oq;Acb;AhO;MOVD	R4, 160(RSP);Nw;Je;Abi;Fs;a3:;Jy;Ki;Gc;Be;Dw;a4:;MOVW	R21, R10;ADD	R14, R10, R10;Dt;a5:;Zf;Dp;Rz;Ai;Dd;Kx;Bv;Ce;Ip;Ma;Fo;Dw;a6:;Zf;Dp;Afg;Ai;Dd;Tm;Aa;Cf;Dj;Cb;Be;Dw;a7:;AbN;Ax;AkQ;a8:;Aj3;Up;ADD	$5, R2, R2;Ai;Am;Bm;Gj;Acv;MOVWU	100(RSP), R5;MOVD	160(RSP), R6;MOVW	R5, (R6)(R4);Aa;Nd;a9:;Ap;Ab;aa:;Vh;AmZ;Ak;Vf;Gc;Rw;AsK;An;Yp;By;Aa;Li;Is;Hc;Da;ab:;Auu;Br;AND	$31, R12, R12;UBFIZ	$2, R9, $30, R13;ORR	R13<<5, R12, R12;MOVD	R12, (R5)(R11);Cb;MOVD	R10, R0;MOVD	R4, R11;Dc;Aqt;Dw;ac:;Iz;Hi;Aq;Abj;ApQ;In;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;An;Yp;MOVWU	100(RSP), R6;MOVD	152(RSP), R7;Xi;MOVW	96(RSP), R9;MOVD	104(RSP), R12;MOVD	136(RSP), R10;Dt;ad:;Xt;Ej;ae:;Mq;AuT;AdL;Aq;Af;Ad;Ae;Bk;MOVD	160(RSP), R4;AaI;Fq;Qq;Abi;By;af:;Aeo;Al;Hz;Aek;Bg;Acf;Ad7;Op;BHI	ad;Ej;Fj

TEXT ·Fn12(SB), $80-20
Ah;Ag;Aj;Av;Cl;Cf;AaT;Hq;Cn;a0:;Lp;a1:;Bl;AuV;Agn;Cd;Af;Ad;Ae;Ac;An;Rx;Af5;Cb;Aa;a2:;Aas;Jj;ADD	R1, R5, R6;Ak;Ach;CBNZW	R6, a0;Cp;a3:;MOVD	R2, R5;a4:;Az;Ie;Ay;Ab

TEXT ·Fn120(SB), $80-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Lq;Ak;Ml;Wm;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a1:;AbT;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a2:;Ap;Ab

TEXT ·Fn121(SB), $16-12
Ah;Ag;MOVD	$7197640, R0;Ew;Ab

TEXT ·Fn123(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn126(SB), $128-20
Ah;Ag;Aj;Av;Cf;Up;AmD;Al;Hz;Kc;ADD	$16, R1, R7;Ao;Amg;Ax;Ae7;Wy;ArT;CMPW	$255, R5;MOVD	$255, R6;AoF;Alr;MOVB	R3, (R4)(R8);Aak;AbW;Db;Ef;AcU;Hn;Al;Ll;ADD	$2, R2, R1;Ir;Ai;Am;Bm;Gj;Aa;Ac;An;Yp;Nd;Afe;a0:;Oe;Al;Gn;Wr;Wg;Aj1;Gu;Oz;Anu;Adz;Fz;MOVD	$2, R8;Cp;a1:;ADD	$2, R3, R1;a2:;MOVD	R9, 168(R0);Dl;Ay;Ab;a3:;ADD	$2, R7, R7;Kq;MOVD	R1, R9;a4:;SUB	$1, R9, R1;Ad3;Agt;Gs;Af;Ad;Ae;Pk;Yp;Nd;Ow;Fc;Em;Nu;By;Aa;a5:;MOVW	(R4)(R6), R9;ADD	R7, R9, R9;ADD	$2, R9, R9;Aw;MOVHU	(R4)(R9), R9;ADD	R7, R2, R10;ADD	$2, R10, R10;Bg;MOVH	R9, (R4)(R10);ArS;CMPW	R9, R8;Oj;ADD	R3, R7, R9;ADD	$2, R9, R9;CMPW	$1022, R9;Wh;a6:;ADD	R3, R7, R2;Ji;MOVD	R1, R9;Cy;Bn

TEXT ·Fn128(SB), $96-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;AdU;Dp;MOVD	$28, R1;Ai;Dd;Kx;Bv;Ce;Ho;Ro;Ali;Ip;Gm;Cy;Bi;Cp;a1:;Be;a2:;Ys;Aug;Lg;By;Iv;Cj;Bi;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn127(SB);Abf;Ew;Ab;a3:;ADD	R0, R2, R6;Ak;Wz;Zl;Fw;a4:;SUB	$1, R3, R5;Ama;Mo;Dl;Bq;Af;Ad;Ae;Se;Lm;Ds;Ea;Asw;a5:;CMPW	$28, R2;Gx;Lf;Fw;Bn

TEXT ·Fn129(SB), $80-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Gu;Ev;Kg;Nj;AuA;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;AuJ;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Hk;ADD	$8, R4, R6;Ak;Io;AtC;Mc;AcY;Bc;Nk;a1:;Vq;Ak;Ml;Wn;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a2:;AbU;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a3:;Ap;Ab

TEXT ·Fn13(SB), $80-20
Ah;Ag;Aj;Av;Cl;Ab5;Vx;Ed;Db;Ef;Cf;AaT;Ea;Be;Cs;a0:;Cg;a1:;Az;Dl;Ay;Ab;a2:;Vo;a3:;Bl;AuW;MOVW	R0, 60(RSP);Ie;Cd;Af;Ad;Ae;Ac;An;Rx;Kn;Cb;MOVW	60(RSP), R0;a4:;ADD	R1, R0, R6;Ak;Ach;ADD	R2, R0, R7;Ao;AeT;Wu;Hv;AhM;Wo;Jc;Be;Da;a5:;Be;Da;a6:;Wo;Il;Ie;Pw;a7:;Wu;Ua;Di;CSEL	HI, R1, R2, R0;a8:;By;Ie;Cn

TEXT ·Fn130(SB), $16-12
Ah;Ag;MOVD	$7629280, R0;Ew;Ab

TEXT ·Fn132(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn134(SB), $80-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;AdU;Dp;Fl;Ai;Dd;Kx;Bv;Ce;Ho;Ro;AsM;Ip;AaT;Hq;Cp;a1:;Be;a2:;Jw;Ew;Ab;a3:;Ahk;Ak;Wz;Lp;Nh;a4:;AdZ;Ad3;Agn;Cj;Af;Ad;Ae;Ce;Rx;Af5;By;Asn;a5:;Mv;Gx;Nh;Bn

TEXT ·Fn135(SB), $80-12
Ah;Ag;Aj;Bh;De;Db;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Wl;Bo;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a1:;Ap;Ab

TEXT ·Fn136(SB), $16-20
Ah;Ag;Aj;Av;Bz;Ar;Ao8;Bd;MOVB	R1, (R3)(R2);Cr;Ay;Ab

TEXT ·Fn137(SB), $16-20
Ah;Ag;Aj;Av;Bx;Jq;Ar;MOVB	ZR, (R0)(R1);Ah3;BNE	a0;Bd;MOVBU	(R0)(R2), R2;Ao0;a0:;Ab

TEXT ·Fn139(SB), $112-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;AmC;Td;Fh;Ko;Qg;Bb;Gm;Al;Us;Bi;Bn;a1:;Bs;Cj;Ac;Bi;Bp;Aa;Fh;Cl;Ac;Ds;El;Ne;Di;a2:;Abn;Bl;Zk;Oz;Cd;Af;Ad;Ae;Ac;Yl;Ds;El;Fc;Ne;Cb;Aa;a3:;MOVW	(R6)(R7), R8;CMPW	$34, R8;Gw;CMPW	$92, R8;Gw;MOVW	(R6)(R4), R6;Bl;Az;Aiz;CMP	R8, R6;Rj;ADD	R6<<4, R3, R3;Bu;MOVD	Ty3(SB), R6;Gk;Kf;Cx;Cw;Ce;Ho;CBNZW	R0, a4;Ip;El;Ll;Bl;Jw;LDP	40(R2), (R3, R6);Mu;Jk;Ex;Tx;Hd;Tn;Gv;Dn;a4:;Be;Cu;a5:;Ag5;Bb;MOVH	ZR, (R6)(R4);AgQ;Bb;Ar7;Bl;Az;AeN;Dz;Ok;Ex;Bu;If;Ec;Il;Cx;Cw;Ce;Ho;Abf;a6:;Jw;Ay;Ab;a7:;Aq;Bc;Au;At;a8:;As;a9:;Au;At;aa:;As;ab:;Aq;Dm;Au;At;ac:;As;Ct

TEXT ·Fn14(SB), $96-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;AaU;Eo;Cn;a0:;Ta;a1:;Ba;Sx;Sr;Bc;Af;Ad;Ae;Ac;An;Bf;Le;Kb;Cc;Aa;a2:;CMPW	R6, R3;Jj;ADD	R2, R6, R7;Ao;AiN;CBNZW	R7, a0;Cp;a3:;AaS;a4:;CMPW	R6, R3;CSEL	LO, R3, R6, R6;CBZW	R6, a7;AdG;Fz;a5:;Ba;AuZ;AdI;Bc;Af;Ad;Ae;Ac;An;Bf;Le;Adl;Ns;Cc;Aa;a6:;ADD	R2, R7, R8;Ax;AiO;ADD	R1, R7, R9;Aw;MOVB	R8, (R5)(R9);Kp;AeK;BHI	a5;a7:;ADD	R1, R6, R2;As9;SUB	R6, R3, R3;Cy;Dn;a8:;Kc;Ao5;Bl;Zl;a9:;Ba;TBZ	$63, R4, aa;Sp;MOVW	R3, 64(RSP);Bc;Af;Ad;Ae;MOVW	56(RSP), R1;Qn;Adf;Le;Cc;Aa;aa:;CBNZW	R3, a8;Ap;Dl;Bw;Ab

TEXT ·Fn140(SB), $112-20
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Nz;Ni;Gn;AND	$-2, R6, R7;CMPW	$98, R7;Lu;Zq;Ak;No;Bl;Az;Aax;Mu;Rk;Ex;Bu;Jx;Ec;Lw;Bs;Cy;Bi;Bp;Aa;Cf;Cl;Fm;Gn;Ac;An;a1:;CMPW	$114, R6;Jc;Zq;Ak;No;Bl;Az;Jn;Gy;Kt;Ex;Bu;Jx;Ec;Jd;Xv;Bs;Cy;Bi;Bp;Aa;Bz;Bh;Cg;Cp;a2:;Az;Be;Ay;Ab;a3:;Bs;Ek;Bi;Bp;Aa;Bz;Bh;Abh;ADD	$1, R5, R1;a4:;Yt;Ba;AuY;Uo;Bc;Af;Ad;Ae;Qp;Ju;Cc;Aa;a5:;Fm;ArJ;CMPW	$35, R6;Hv;Md;Aa6;Ba;Ap;Os;Oo;Ol;Gd;Bu;Jx;Ec;Jj;Dw;a6:;CMPW	$34, R6;Ik;Cz;Bn;a7:;Le;Ga;Ba;Ap;Na;Ep;Mr;Gd;Bu;Jx;Ec;Ke;Bs;Ek;Bi;Bp;Bk;Ci;Co;MOVW	l1+12(FP), R6;AmZ;Ak;MOVD	$2, R7;MOVH	R7, (R4)(R6);Vh;Ak;Em;MOVB	R7, (R4)(R6);Km;Cr;Ay;Ab;a8:;Aq;Bc;Au;At;a9:;As;aa:;Aq;Bc;Au;At;ab:;As;ac:;Aq;Bc;Au;At;ad:;As;ae:;Aq;Bc;Au;At;af:;As;Ct

TEXT ·Fn141(SB), $128-20
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;ADD	$24, R2, R5;Al;Ll;Bl;Az;Aax;Mu;BHS	ao;Ex;Bu;MOVD	Ty3(SB), R4;Ec;Aag;Hj;Bs;Cy;Bp;Ce;Ho;On;Ip;Cs;a1:;Jw;Be;Ay;Ab;a2:;Ip;a3:;AdZ;Al9;Afm;Cj;Af;Ad;Ae;Ce;Hg;By;a4:;AlM;MOVWU	R3, R5;Gn;CMPW	$34, R6;Gw;ADD	$8, R3, R5;Al;Ll;AdV;Afo;AoM;Mu;Aab;Vu;Ww;Hd;Tn;BNE	al;La;Cj;Cd;Bi;Kv;Aa;Bz;Bh;Gt;Qd;Dt;a5:;ADD	$12, R3, R6;Ak;No;AdW;MOVD	R6, 168(R2);LDP	40(R2), (R6, R7);Gy;Aaa;AnD;Ww;Ux;Tn;BNE	aj;Ni;La;Cj;Cd;Kv;Aa;Dx;Cl;Ek;Kr;Bb;MOVW	(R2)(R4), R2;Bl;Az;AeN;CMP	R5, R2;BHS	ai;ADD	R2<<4, R3, R3;Bu;He;Ep;BNE	ah;Gm;Bs;Bi;Bp;Aa;Bz;Gg;Et;Dk;Aoj;Vy;Gt;Cg;Dw;a6:;Gt;AlS;Aj8;Cg;Da;a7:;Gt;Fx;AcC;a8:;Adu;Eg;TBZ	$63, R6, a9;Un;Dm;Af;Ad;Ae;Sn;Ru;Gg;Gt;AcC;Fv;Aa;a9:;MOVBU	(R3)(R7), R8;CMPW	R8, R1;Jk;Js;AfO;Eg;Dy;Avq;Aan;Wd;Rg;Bu;Akh;Gk;Ku;Bs;Ek;Bi;Bp;Aa;Bz;Gg;Et;Dk;Ns;Kp;Aoj;Ik;Gt;Fx;aa:;AdR;AaB;CMPW	R4, R1;BEQ	ac;ab:;Fn;Pd;Eg;Dy;Aaz;Oo;Lt;Rg;Bu;Mg;Ei;Lv;Cx;Ek;Cw;Ce;Ho;CBZW	R0, a2;Cn;ac:;Ek;Ii;Ar;Ai2;MOVH	R2, (R3)(R1);Dy;Cr;Ay;Ab;ad:;Aq;Au;At;ae:;As;af:;Aq;Dm;Au;At;ag:;As;ah:;Aq;Bq;Au;At;ai:;As;aj:;Au;At;ak:;As;al:;Au;At;am:;As;an:;Aq;Bc;Au;At;ao:;As;Ct

TEXT ·Fn143(SB), $16-20
Ah;Ag;Aj;MOVW	R1, R1;CMP	$17, R1;BHI	ai;MOVD $·Fn143_jt12(SB), R0;MOVWU R1, R27;MOVD (R0)(R27<<3), R27;JMP (R27);WORD $0xD294D17B;WORD $0xF2A62FFB;WORD $0xF2C2C87B;JMP a0;WORD $0xD29980BB;WORD $0xF2A630BB;WORD $0xF2C3487B;JMP a1;WORD $0xD296BC5B;WORD $0xF2A6305B;WORD $0xF2D2C87B;JMP a2;WORD $0xD283D97B;WORD $0xF2A6317B;WORD $0xF2D4487B;JMP a3;WORD $0xD29D1E9B;WORD $0xF2A6311B;WORD $0xF2D4487B;JMP a4;WORD $0xD298DE3B;WORD $0xF2A62C5B;WORD $0xF2C3487B;JMP a5;WORD $0xD28C331B;WORD $0xF2A1BA3B;WORD $0xF2C1C5BB;JMP a6;WORD $0xD28EF77B;WORD $0xF2A1BA9B;WORD $0xF2D245BB;JMP a7;WORD $0xD291BBDB;WORD $0xF2A1BAFB;WORD $0xF2C2C5BB;JMP a8;WORD $0xD29040BB;WORD $0xF2A1BB5B;WORD $0xF2D0C5BB;JMP a9;WORD $0xD293DE9B;WORD $0xF2A1BBBB;WORD $0xF2C1C5BB;JMP aa;WORD $0xD298E67B;WORD $0xF2A1BBFB;WORD $0xF2C0C5BB;JMP ab;WORD $0xD29BAADB;WORD $0xF2A1BC5B;WORD $0xF2D145BB;JMP ac;WORD $0xD28FD61B;WORD $0xF2A1B75B;WORD $0xF2DFC5BB;JMP ad;WORD $0xD2929A7B;WORD $0xF2A1B7BB;WORD $0xF2D045BB;JMP ae;WORD $0xD29344BB;WORD $0xF2A37A1B;WORD $0xF2C065BB;JMP af;WORD $0xD28BB05B;WORD $0xF2A379DB;WORD $0xF2DFE5BB;JMP ag;WORD $0xD2971A7B;WORD $0xF2A37ADB;WORD $0xF2C065BB;JMP ah;a0:;MOVD	$6162044, R0;Ay;Ab;a1:;MOVD	$7629280, R0;Ay;Ab;a2:;MOVD	$7197640, R0;Ay;Ab;a3:;MOVD	$6374552, R0;Ay;Ab;a4:;MOVD	$23511332, R0;Ay;Ab;a5:;MOVD	$22107280, R0;Ay;Ab;a6:;MOVD	$6753540, R0;Ay;Ab;a7:;MOVD	$24888804, R0;Ay;Ab;a8:;MOVD	$22091968, R0;Ay;Ab;a9:;MOVD	$8712112, R0;Ay;Ab;aa:;MOVD	$1048576, R0;Ay;Ab;ab:;MOVD	$6101940, R0;Ay;Ab;ac:;MOVD	$6360960, R0;Ay;Ab;ad:;MOVD	$2268400, R0;Ay;Ab;ae:;MOVD	$2816324, R0;Ay;Ab;af:;MOVD	$6964872, R0;Ay;Ab;ag:;MOVD	$6756276, R0;Ay;Ab;ah:;MOVD	$6150920, R0;Fk;ai:;Be;aj:;Ay;Ab

TEXT ·Fn144(SB), $64-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Bl;Az;Od;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Mh;Ae1;Abl;Be;Bn;a1:;AbM;Ar;Abt;Au7;At9;AaR;Tb;a2:;Km;Ay;Ab

TEXT ·Fn145(SB), $80-12
Ah;Ag;Aj;Bh;De;Db;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Wl;Bo;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a1:;Ap;Ab

TEXT ·Fn146(SB), $80-20
Ah;Ag;Aj;Kj;Sw;Cy;Af;Ad;Ae;Fu;Aa;a0:;SUB	$1, R2, R1;AaP;Ai;CALL ·Fn237(SB);MOVW 16(RSP), R0;Ys;Se;MOVD	168(R1), R2;Ht;MOVD	R2, 168(R1);Fu;Dl;Cy;Ai;Dd;An0;Aa;AjC;Yl;ADD	$1184, R2, R3;Bj;Bh;MOVW	ZR, (R1)(R3);Gt;AbX;Zc;MOVW	(R1)(R6), R6;SUB	$16, R6, R6;CMNW	$3, R6;Tg;Cg;Bn;a1:;MOVW	R5, (R1)(R3);Fl;a2:;CBNZW	R1, a3;En;Az;Cy;Ai;Dd;CALL Fn242(SB);Ce;Eq;Cj;Bi;a3:;Ap;Cj;Ay;Ab

TEXT ·Fn147(SB), $64-12
Ah;Ag;Aj;Kj;Sw;Ed;Db;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Ht;Dp;Ai;Dd;CALL Fn242(SB);Ab

TEXT ·Fn148(SB), $80-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Ef;Fi;Yv;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Ea;Aa;a0:;Fh;Nr;AlA;SUB	$48, R7, R8;Yy;SUB	$20, R7, R8;Ax;MOVD	$92, R9;MOVW	R9, (R6)(R8);Zi;Ax;AfA;Aun;Ax;AfA;SUB	$4, R7, R8;Ax;MOVW	R4, (R6)(R8);SUB	$8, R7, R4;Bb;Atb;SUB	$24, R7, R4;Bb;SUB	$8, R7, R8;MOVW	R8, (R6)(R4);MOVD	(R6)(R4), R4;SUB	$40, R7, R8;Ax;MOVD	R4, (R6)(R8);Iz;Ap;SUB	$40, R7, R3;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p5·Fn249(SB);Fb;Es;Hh;Vd;MOVW	R6, 64(R4);On;Ys;AgH;MOVD	R2, 168(R4);Ca;Ac;Ai;Dd;An0;Ce;Ma;Abf;Jv;a1:;MOVD	R5, 168(R4);Bw;Ab

TEXT ·Fn149(SB), $64-12
Ah;Ag;Aj;Kj;Sw;Ed;Db;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Ht;Dp;Ai;Dd;CALL ·Fn345(SB);Ab

TEXT ·Fn15(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Ab5;Vx;Ed;Db;Ef;Fi;Bo;Qe;Fv;Be;Bn;a0:;Ap;Be;Bw;Ab;a1:;Vo;a2:;Ba;AuX;MOVW	R0, 60(RSP);It;Bc;Af;Ad;Ae;Ac;An;Bf;Jr;Qj;Cc;MOVW	60(RSP), R0;a3:;ADD	R1, R0, R7;Ao;AiN;ADD	R2, R0, R8;Ax;AiO;Pv;Kd;CBZW	R7, a4;Ws;Pr;Be;Cv;a4:;Be;Cv;a5:;Ws;BHI	a6;It;Pw;a6:;Pv;Ua;Di;CSEL	HI, R1, R2, R0;a7:;MOVD	R4, 168(R6);Bw;Ab

TEXT ·Fn151(SB), $112-28
Ah;Ag;Aj;Av;Bx;Hs;Dk;Vn;Db;Ef;Fi;Dm;Af;Ad;Ae;Ac;An;Bf;Fr;Fv;Aa;a0:;Ld;MOVW	64(R0), R8;AlE;SUB	$16, R8, R9;Agu;Al0;Aw;AaZ;MOVW	ZR, (R7)(R9);Eg;Dy;SUB	$4, R8, R5;Ai;Am;Hf;AdQ;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p9·Fn277(SB);Abw;Qj;Aqg;Ap6;AaN;AkU;MOVW	l3+20(FP), R10;ADD	$4, R10, R10;Bg;MOVW	R9, (R7)(R10);Yr;MOVW	R7, 64(R6);AqZ;Bw;Ab

TEXT ·Fn152(SB), $64-12
Ah;Ag;Aj;Kj;Sw;Ed;Db;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Ht;Dp;Ai;Dd;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn282(SB);Ab

TEXT ·Fn153(SB), $16-20
Ah;Ag;Aj;Dx;AgN;Ar;Aa2;Ay;Ab

TEXT ·Fn154(SB), $16-20
Ah;Ag;Aj;Dx;Od;Ar;Aa2;Ay;Ab

TEXT ·Fn155(SB), $16-20
Ah;Ag;Aj;Dx;Aha;Ar;Aa2;Ay;Ab

TEXT ·Fn156(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;Hn;Al;Eu;Aks;Aht;Nz;Eu;Ji;Bd;Pf;Bj;Abm;Ar;Pe;Ahl;Bw;Ab

TEXT ·Fn157(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;Zo;Al;Eu;Aks;Aht;Nz;Eu;Ji;Bd;Pf;Bj;Abm;ADD	$24, R1, R1;Ar;Pe;Ahl;Bw;Ab

TEXT ·Fn158(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;ADD	$96, R1, R5;Al;Eu;LSL	$5, R2, R6;SUB	R2<<2, R6, R2;Ahx;Vt;Al;AbE;Bd;Bj;Eu;Pf;Abm;AbV;ADD	$84, R1, R1;Ar;Pe;ADD	R5<<3, R1, R0;Cn;a0:;Be;a1:;Bw;Ab

TEXT ·Fn159(SB), $16-20
Ah;Ag;Aj;Av;Bz;ADD	$96, R1, R1;Ar;Sg;LSL	$5, R2, R4;SUB	R2<<2, R4, R2;Ant;Od;Ar;AfL;Ay;Ab

TEXT ·Fn16(SB), $96-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;An;Bf;Cc;Aa;a0:;Ba;Ap;Cy;Ee;Ai;Am;CALL ·Fn12(SB);Bv;Bk;Ci;Gm;Co;Abu;CMPW	R6, R0;CSEL	HI, R6, R0, R7;AhI;AgA;Bq;Ch;a1:;Gs;Bi;AtJ;AgA;Cs;a2:;Ej;a3:;Mq;Al9;Abo;Aq;Af;Ad;Ae;Adi;Bk;Ds;Abu;Em;AtJ;By;AgA;a4:;ADD	R8, R2, R5;Al;Hz;ADD	R0, R2, R9;Aw;MOVB	R5, (R4)(R9);Zl;CMPW	R2, R7;Wb;a5:;SUB	R7, R6, R2;ADD	R0, R7, R5;Cv;a6:;Zc;Wz;Ht;Lp;a7:;St;AuR;Ath;Abn;Aq;Af;Ad;Ae;Yl;Bk;Ds;Adg;By;AgA;a8:;CBNZW	R2, a6;MOVD	R1, 168(R3);Bw;Ab

TEXT ·Fn160(SB), $400-36
Ah;Ag;Aj;Av;Bx;Hs;Abx;AtS;Io;Amb;Fx;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Za;Ng;Aa;a0:;Xk;Ass;MOVW	R9, 124(RSP);SUB	$112, R9, R10;MOVW	R10, 116(RSP);All;MOVD	·_consts+96(SB), R11;MOVW	(R8)(R11), R11;CBNZW	R11, a1;Auh;AaP;Ai;CALL ·Fn299(SB);MOVW 16(RSP), R0;Se;MOVD	32(R1), R8;MOVD	·_consts+96(SB), R2;MOVD	168(R1), R7;MOVW	R0, (R8)(R2);Ac;An;Bf;Fr;Nx;Za;MOVW	124(RSP), R9;MOVW	116(RSP), R10;AjI;Aa;a1:;ADD	$76, R11, R11;Br;MOVW	R5, (R8)(R11);MOVD	·_consts+96(SB), R5;MOVW	(R8)(R5), R5;CMPW	$0, R4;Aph;CSEL	NE, R4, R11, R4;CMPW	R4, R3;Wb;ADD	$112, R5, R11;Br;MOVW	R4, (R8)(R11);ADD	$108, R5, R4;Bb;MOVW	R3, (R8)(R4);a2:;MOVD	·_consts+96(SB), R3;Zb;MOVW	(R8)(R3), R3;Asa;TBNZ	$0, R4, a3;AgR;Al;ADD	$8, R4, R11;Br;AmY;Bb;MOVW	(R8)(R5), R5;MOVW	(R8)(R11), R11;Asa;Cp;a3:;ADD	$5, R2, R12;Bt;MOVBU	(R8)(R12), R12;ADD	$4, R2, R13;Ck;MOVBU	(R8)(R13), R5;ADD	$6, R2, R13;Ck;MOVBU	(R8)(R13), R4;AND	$15, R12, R11;a4:;MOVW	R3, 104(RSP);SUB	$24, R9, R6;SUB	$4, R9, R10;Bg;MOVW	R2, (R8)(R10);AuB;SUB	$12, R9, R12;Bt;SUB	$16, R9, R13;SUB	$20, R9, R14;Cq;Ak;Bg;MOVW	R2, (R8)(R10);MOVW	ZR, (R8)(R12);SUB	$48, R9, R12;Bt;Ck;MOVW	R5, (R8)(R13);MOVW	R11, (R8)(R14);MOVW	R4, (R8)(R6);MOVD	(R8)(R10), R4;MOVD	R4, (R8)(R12);MOVD	(R8)(R13), R4;SUB	$56, R9, R5;Al;MOVD	R4, (R8)(R5);SUB	$24, R9, R4;Bb;MOVD	(R8)(R4), R4;SUB	$64, R9, R6;Ak;MOVD	R4, (R8)(R6);SUB	$64, R9, R4;Jf;MOVW	R6, 120(RSP);SUB	$32, R6, R9;Agu;ADD	$48, R3, R9;Aw;AtE;ADD	$40, R3, R9;Aw;AtE;ADD	$28, R3, R9;Aw;AtE;MOVD	(R8)(R12), R9;Auy;Bg;MOVD	R9, (R8)(R10);MOVD	(R8)(R5), R5;SUB	$16, R6, R9;Aw;MOVD	R5, (R8)(R9);Bb;MOVD	(R8)(R4), R4;SUB	$24, R6, R5;Al;MOVD	R4, (R8)(R5);Aui;Ap;ADD	$4, R3, R1;SUB	$24, R6, R2;Ai;Am;CALL Fn302(SB);Aa;Bz;MOVW	104(RSP), R4;ADD	$56, R4, R5;Al;Dk;Fa;CBZW	R5, a8;MOVD	R3, 336(RSP);MOVW	R5, 212(RSP);ADD	$52, R4, R7;Ao;Ye;ADD	$4, R7, R7;Bq;Cu;a5:;ADD	$12, R7, R7;a6:;Eg;Au4;MOVW	R5, 148(RSP);MOVW	R7, 208(RSP);Dm;Af;Ad;Ae;MOVW	212(RSP), R1;MOVD	336(RSP), R3;MOVW	104(RSP), R4;MOVW	148(RSP), R5;MOVW	208(RSP), R7;Fv;Aa;a7:;AdT;Acl;AlF;Dh;An8;Ej;a8:;ADD	$164, R4, R7;Ao;Ud;MOVB	R8, (R3)(R7);ADD	$80, R4, R7;Ao;Agm;ADD	$140, R4, R5;Al;Afz;ADD	$165, R4, R5;Al;Arp;ADD	$84, R4, R5;Al;AdN;ADD	$167, R4, R5;Al;AiI;AgE;Ss;Aly;ADD	$148, R4, R5;Al;Afz;ADD	$156, R4, R4;Bb;MOVD	ZR, (R3)(R4);MOVW	120(RSP), R4;Qt;MOVD	·_consts+104(SB), R4;Agx;MOVD	·_consts+96(SB), R4;ArG;MOVW	R1, 112(RSP);Ahb;Bb;MOVD	R4, 328(RSP);Fp;SUB	$36, R5, R7;Atq;ArH;CBNZW	R8, aa;SUB	$1, R6, R3;Az;Bi;Ai;Am;AnW;Bv;Bk;Ci;Co;CBNZW	R0, a9;Aq;Fd;Ia;Li;Cz;Cg;Fp;JMP	aq;a9:;Aq;Ade;Fd;Cz;Li;Mb;Fp;aa:;ADD	$48, R1, R8;Ax;MOVD	R8, 320(RSP);AmN;MOVW	(R3)(R8), R10;CBNZW	R10, ab;Iu;Di;Fk;ab:;MOVW	R9, 204(RSP);SUB	$1, R6, R2;Dp;Ai;Dd;CALL ·Fn309(SB);Aa;Dx;Cl;MOVD	320(RSP), R4;Ac3;CBNZW	R5, ac;Ade;Mb;Fp;Fd;Aqh;MOVW	204(RSP), R9;Iu;AaS;Fo;Di;Fk;ac:;MOVD	328(RSP), R5;Ac4;Wr;Kt;Ade;Dc;Fp;Fd;Aqh;MOVW	204(RSP), R9;Iu;AaS;Fo;Bi;Fk;ad:;MOVD	R2, 384(RSP);MOVW	R6, 144(RSP);MOVW	204(RSP), R1;Ko;ArB;MOVW	R7, 140(RSP);ADD	$32, R7, R8;Hr;Nb;Dq;ae:;ADD	$24, R8, R8;MOVD	R11, R3;MOVD	R10, R12;Aa0;MOVD	R12, R9;af:;Auf;TBZ	$63, R11, ag;MOVW	R10, 192(RSP);MOVW	R9, 200(RSP);MOVW	R8, 196(RSP);Rz;Af;Ad;Ae;MOVW	204(RSP), R1;MOVD	384(RSP), R2;MOVD	320(RSP), R4;MOVD	328(RSP), R5;MOVW	144(RSP), R6;MOVW	140(RSP), R7;MOVW	196(RSP), R8;MOVW	200(RSP), R9;MOVW	192(RSP), R10;AjI;Aa;ag:;At6;MOVW	(R2)(R12), R12;LSL	$3, R9, R13;Aei;ADD	R7, R13, R13;ADD	$8, R13, R13;Ck;MOVW	(R2)(R13), R13;Tr;BLS	ah;Ul;My;ah:;Ul;Aa0;ai:;Ami;Aiq;Lw;Dc;Fp;Fd;Aqh;MOVD	R1, R9;Fo;MOVD	R11, R6;Bi;Ade;aj:;AlT;AkA;LSL	$3, R10, R12;Aeh;Anm;MOVWU	R11, R12;MOVW	(R3)(R12), R13;CMNW	$1, R13;Aaf;ADD	$140, R1, R14;Cq;MOVW	(R3)(R14), R13;MOVW	R13, (R3)(R12);ADD	$1, R13, R12;MOVW	R12, (R3)(R14);ak:;MOVWU	R7, R12;MOVW	R13, (R3)(R12);ADD	$16, R11, R12;Bt;MOVHU	(R3)(R12), R12;SUB	$32, R5, R13;Ck;MOVH	R12, (R3)(R13);Aee;Bt;ArC;ADD	$56, R1, R13;Ck;ArD;Tr;BLS	al;ADD	$80, R1, R13;Ck;ArE;ADD	$1, R14, R14;MOVW	R14, (R3)(R13);ADD	$52, R1, R13;Ck;ArD;LSL	$2, R12, R12;Aeh;ADD	R12, R13, R12;Ag7;Ck;Bt;ArE;Ia;MOVW	R15, (R3)(R13);ArC;Mz;al:;ADD	$68, R1, R13;Ck;ADD	$64, R1, R15;Df;ArE;MOVW	(R3)(R15), R12;Ia;am:;SUB	$30, R5, R13;Ck;MOVH	R14, (R3)(R13);SUB	$28, R5, R13;Ck;MOVW	R12, (R3)(R13);CBZW	R2, ao;ArH;MVN	R10, R9;ADD	R8, R9, R8;LSL	$3, R8, R8;ADD	R8<<1, R8, R8;CBZW	R8, an;MOVD	R3, 376(RSP);MOVD	R6, 216(RSP);ADD	$24, R11, R2;Rz;AcT;Ai;Am;Bm;Gj;Aa;MOVD	376(RSP), R3;Mb;Fp;MOVD	216(RSP), R6;Fd;Ia;an:;ArH;Zh;MOVW	R8, (R3)(R4);Px;ao:;AgI;Ap;Am6;Lj;AcE;Ai;Am;Bm;CALL ·Fn310(SB);Aa;Bz;Mb;Du;Dk;MOVD	320(RSP), R5;AdB;Fp;Fd;Ia;ap:;Fl;aq:;CBNZW	R1, at;ar:;MOVD	·_consts+104(SB), R1;Sg;MOVW	l5+28(FP), R2;Bd;MOVW	R1, (R3)(R2);AvG;Sg;Qu;Dy;Dl;AgC;Ab;as:;Kl;at:;Zg;TBZ	$63, R1, au;MOVD	R3, 368(RSP);Af;Ad;Ae;MOVD	368(RSP), R3;Fp;Fd;Ia;By;Aa;au:;SUB	$32, R5, R4;Bb;MOVD	R4, 328(RSP);LDP	·_consts+104(SB), (R6, R8);Yd;MOVD	·_consts+120(SB), R9;MOVW	(R3)(R9), R10;MOVHU	(R3)(R4), R11;AfP;CMPW	R6, R10;BNE	av;MOVH	R11, 78(RSP);Abq;Su;ADD	R6, R6, R5;Ab3;Ae0;AeM;MOVW	R5, (R3)(R9);Ap;AeO;Fy;Ai;Am;AbS;Bv;Bk;Ci;AfE;Ae8;Ads;Fp;Adc;Fd;MOVHU	78(RSP), R11;Ia;Cz;AaO;Aa;Mb;av:;MOVD	·_consts+104(SB), R9;ADD	$1, R6, R10;MOVW	R10, (R3)(R9);ADD	R6<<2, R8, R6;Ak;MOVW	R11, (R3)(R6);SUB	$30, R5, R6;Ak;MOVD	R6, 320(RSP);LDP	·_consts+104(SB), (R8, R9);AfP;MOVD	·_consts+120(SB), R10;MOVW	(R3)(R10), R11;MOVHU	(R3)(R6), R12;AfQ;Aip;BNE	aw;MOVH	R12, 78(RSP);MOVW	R8, 96(RSP);Su;ADD	R8, R8, R5;CMPW	$0, R8;Ae0;AeM;MOVW	R5, (R3)(R10);Ap;AeO;Lj;Ai;Am;AbS;Bv;Bk;Ci;AfE;Ae8;Ads;Fp;Ui;Fd;Alh;MOVHU	78(RSP), R12;Ia;Cz;MOVD	R0, R9;Aa;Mb;aw:;MOVD	·_consts+104(SB), R10;ADD	$1, R8, R11;MOVW	R11, (R3)(R10);ADD	R8<<2, R9, R8;Ax;MOVW	R12, (R3)(R8);MOVHU	(R3)(R6), R8;CBNZW	R8, ax;Nq;JMP	b6;ax:;SUB	$28, R5, R8;SUB	$72, R5, R9;SUB	$80, R5, R10;SUB	$88, R5, R11;SUB	$88, R5, R12;SUB	$104, R5, R13;SUB	$96, R5, R14;Ax;MOVD	R8, 312(RSP);Aw;MOVD	R9, 304(RSP);Bg;MOVD	R10, 296(RSP);Br;MOVD	R11, 288(RSP);Bt;MOVD	R12, 280(RSP);Cq;MOVD	R14, 272(RSP);Ck;MOVD	R13, 264(RSP);Nq;MOVWU	R16, R17;MOVD	R17, 256(RSP);Bi;MOVD	$24, R19;JMP	az;ay:;ADD	$28, R19, R19;MOVD	R20, R2;az:;MOVW	R2, 160(RSP);MOVW	R19, 188(RSP);St;TBZ	$63, R1, b0;MOVD	R3, 360(RSP);Af;Ad;Ae;Ak3;MOVD	360(RSP), R3;Mb;Fp;Ui;Fd;AjB;AjA;Ajz;Ajy;Ajx;Ajv;Ajw;Ia;Nq;Aju;Ak4;By;Aa;b0:;MOVW	(R3)(R8), R20;ADD	R19, R20, R20;MOVWU	R20, R21;Avw;MOVW	(R3)(R22), R22;AvH;MOVW	(R3)(R24), R25;MOVW	(R3)(R21), R21;ArF;CMPW	R22, R25;BNE	b1;MOVW	R20, 156(RSP);MOVW	R21, 136(RSP);MOVW	R22, 92(RSP);Su;ADD	R22, R22, R5;CMPW	$0, R22;Ae0;AeM;MOVW	R5, (R3)(R24);Ap;AeO;MOVD	R23, R1;Ai;Am;AbS;Bv;Bk;Ci;AfE;Ae8;Ads;Ak3;Fp;Ui;Fd;AjB;AjA;Ajz;Ajy;Ajx;Ajv;Ajw;Ia;Nq;Aju;Ak4;MOVW	156(RSP), R20;MOVW	136(RSP), R21;MOVW	92(RSP), R22;Cz;MOVD	R0, R23;Aa;Mb;b1:;AvF;ADD	$1, R22, R25;MOVW	R25, (R3)(R24);Avh;Iy;MOVW	R21, (R3)(R22);SUB	$24, R20, R21;SUB	$8, R20, R22;Iy;MOVD	(R3)(R22), R23;MOVD	R23, (R3)(R9);SUB	$16, R20, R20;Hm;MOVD	(R3)(R20), R23;MOVD	R23, (R3)(R10);Jg;MOVD	(R3)(R21), R23;MOVD	R23, (R3)(R11);LDP	·_consts+104(SB), (R23, R24);ArF;MOVD	·_consts+120(SB), R25;MOVW	(R3)(R25), R26;MOVW	(R3)(R12), R30;MOVW	(R3)(R24), R24;CMPW	R23, R26;BNE	b2;MOVD	R22, 248(RSP);MOVD	R20, 240(RSP);MOVD	R21, 232(RSP);MOVW	R30, 132(RSP);MOVW	R23, 88(RSP);Su;ADD	R23, R23, R5;CMPW	$0, R23;Ae0;AeM;MOVW	R5, (R3)(R25);Ap;AeO;MOVD	R24, R1;Ai;Am;AbS;Bv;Bk;Ci;AfE;Ae8;Ads;Ak3;Fp;Ui;Fd;AjB;AjA;Ajz;Ajy;Ajx;Ajv;Ajw;Ia;Nq;Aju;Ak4;MOVD	240(RSP), R20;MOVD	232(RSP), R21;MOVD	248(RSP), R22;MOVW	88(RSP), R23;MOVW	132(RSP), R30;Cz;MOVD	R0, R24;Aa;Mb;b2:;MOVD	·_consts+104(SB), R25;ADD	$1, R23, R26;MOVW	R26, (R3)(R25);ADD	R23<<2, R24, R23;Pn;MOVW	R30, (R3)(R23);MOVD	(R3)(R22), R22;MOVD	R22, (R3)(R14);MOVD	(R3)(R20), R20;MOVD	R20, (R3)(R13);MOVD	(R3)(R21), R20;MOVD	R20, (R3)(R17);MOVW	(R3)(R14), R20;Hm;MOVW	(R3)(R17), R21;MOVD	(R3)(R20), R20;TBNZ	$0, R20, b3;ADD	$16, R20, R20;Hm;MOVW	(R3)(R20), R20;JMP	b4;b3:;LSR	$56, R20, R20;b4:;Avw;MOVW	(R3)(R22), R22;AvH;MOVW	(R3)(R24), R25;ArF;CMPW	R22, R25;BNE	b5;MOVW	R21, 128(RSP);MOVW	R22, 84(RSP);MOVW	R20, 152(RSP);Su;ADD	R22, R22, R5;CMPW	$0, R22;Ae0;AeM;MOVW	R5, (R3)(R24);Ap;AeO;MOVD	R23, R1;Ai;Am;AbS;Bv;Bk;Ci;AfE;Ae8;Ads;Ak3;Fp;Ui;Fd;AjB;AjA;Ajz;Ajy;Ajx;Ajv;Ajw;Ia;Nq;Aju;Ak4;MOVW	152(RSP), R20;MOVW	128(RSP), R21;MOVW	84(RSP), R22;Cz;MOVD	R0, R23;Aa;Mb;b5:;AvF;ADD	$1, R22, R25;MOVW	R25, (R3)(R24);Avh;Iy;ADD	R21, R20, R20;MOVW	R20, (R3)(R22);ADD	$1, R2, R20;MOVHU	(R3)(R6), R21;CMPW	R20, R21;BHI	ay;b6:;MOVD	·_consts+96(SB), R8;AfP;MOVW	R8, 108(RSP);ADD	$40, R8, R9;Aw;MOVD	R9, 312(RSP);MOVW	(R3)(R9), R10;CBNZW	R10, b8;Ze;Az;Fy;Bi;Ai;Am;AnW;Bv;Bk;Ci;Co;CBNZW	R0, b7;Aq;Fd;Ia;Nq;Bq;Cz;Bi;Fp;JMP	bo;b7:;Aq;Ui;Fd;Af3;Afa;Ia;Nq;Cz;Bq;Mb;Fp;b8:;ADD	$48, R8, R10;Bg;MOVD	R10, 304(RSP);ADD	$36, R8, R11;MOVW	(R3)(R10), R12;CBNZW	R12, b9;Bi;Ub;JMP	bh;b9:;MOVW	R11, 184(RSP);AdU;Dp;Fy;Ai;Dd;CALL ·Fn309(SB);Aa;Dx;Cl;MOVD	304(RSP), R4;Ac3;CBNZW	R5, ba;Mb;Fp;Ui;Fd;Af3;Afa;Aqe;MOVW	184(RSP), R11;Ia;Nq;Cd;Ub;Fo;Bi;JMP	bh;ba:;MOVD	312(RSP), R5;Ac4;Wr;BHS	bb;Mb;Fp;Ui;Fd;Af3;Afa;Aqe;MOVW	184(RSP), R11;Ia;Nq;Cd;AfC;Fo;Bi;JMP	bh;bb:;MOVD	R2, 352(RSP);MOVW	R6, 168(RSP);MOVW	184(RSP), R1;Ko;ArB;MOVW	R7, 164(RSP);ADD	$32, R7, R8;Hr;Nb;JMP	bd;bc:;ADD	$24, R8, R8;MOVD	R11, R3;MOVD	R10, R12;Aa0;MOVD	R12, R9;bd:;Auf;TBZ	$63, R11, be;MOVW	R10, 172(RSP);MOVW	R9, 180(RSP);MOVW	R8, 176(RSP);Rz;Af;Ad;Ae;MOVW	184(RSP), R1;MOVD	352(RSP), R2;MOVD	304(RSP), R4;MOVD	312(RSP), R5;MOVW	168(RSP), R6;MOVW	164(RSP), R7;MOVW	176(RSP), R8;MOVW	180(RSP), R9;MOVW	172(RSP), R10;AjI;Aa;be:;At6;MOVW	(R2)(R12), R12;LSL	$3, R9, R13;Aei;ADD	R13, R7, R13;ADD	$8, R13, R13;Ck;MOVW	(R2)(R13), R13;Tr;BLS	bf;Ul;JMP	bg;bf:;Ul;Aa0;bg:;Ami;Aiq;BNE	bc;Mb;Fp;Ui;Fd;Af3;Afa;Ia;Nq;Fo;AcE;AfC;Aqe;Aqs;MOVD	R1, R11;Afh;bh:;AtU;ArD;LSL	$3, R2, R14;Ahq;Ahp;MOVWU	R13, R14;AkB;CMNW	$1, R17;BNE	bi;ADD	$140, R8, R19;Hl;MOVW	(R3)(R19), R17;As3;ADD	$1, R17, R14;MOVW	R14, (R3)(R19);bi:;MOVWU	R7, R14;As3;Amu;Cq;MOVHU	(R3)(R14), R14;MOVH	R14, (R3)(R4);ADD	$4, R13, R4;Bb;Du;ADD	$56, R8, R14;Cq;MOVW	(R3)(R14), R14;CMPW	R4, R14;BLS	bj;ADD	$80, R8, R14;Cq;AkB;ADD	$1, R17, R17;As3;ADD	$52, R8, R14;Cq;MOVW	(R3)(R14), R14;AoS;Zv;ADD	R4, R14, R4;ADD	$4, R4, R14;Cq;Bb;AkB;MOVW	R15, (R3)(R14);Du;JMP	bk;bj:;ADD	$68, R8, R14;Cq;ADD	$64, R8, R19;Hl;AkB;MOVW	(R3)(R19), R4;bk:;MOVH	R17, (R3)(R6);SUB	$28, R5, R6;Ak;Atd;CBZW	R12, bm;MOVW	(R3)(R9), R4;MVN	R2, R6;Ahv;AoU;Zv;CBZW	R4, bl;MOVD	R3, 344(RSP);MOVD	R1, 224(RSP);ADD	$24, R13, R2;Afh;Cz;Ai;Am;Bm;Gj;Aa;MOVD	224(RSP), R1;MOVD	344(RSP), R3;Fp;Fd;Afa;Ia;Nq;bl:;MOVW	(R3)(R9), R4;Ba;MOVW	R4, (R3)(R9);JMP	bn;bm:;Su;Ap;ADD	$52, R8, R3;Rz;Ai;Am;Bm;CALL ·Fn310(SB);Aa;Bz;MOVD	312(RSP), R4;Du;Lc;MOVD	304(RSP), R5;AdB;Fp;Fd;Ia;Nq;bn:;Di;bo:;CBNZW	R2, as;Kl;JMP	ar

TEXT ·Fn161(SB), $144-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;LDP	·_consts+104(SB), (R5, R6);Eu;MOVD	·_consts+120(SB), R7;Va;Aa9;Aat;Ke;Ati;ADD	R5, R5, R8;CMPW	$0, R5;MOVD	$4096, R9;CSEL	NE, R8, R9, R8;Att;LSL	$2, R8, R7;CBZW	R7, a6;AhM;Atm;AdL;Ats;SUB	$8, R6, R9;Aw;MOVD	(R4)(R9), R2;MOVW	R2, R9;Aeq;Nb;LSL	R9, R10, R9;Atx;MOVD	R10, 120(RSP);SBFIZ	$2, R8, $30, R11;ADD	R10, R11, R11;Aee;LSR	$5, R2, R13;AjQ;As0;Ani;AqB;AmT;SUB	R9, R6, R16;MOVW	R16, 68(RSP);Tq;AiS;Avk;AeL;CSEL	HI, R12, R9, R12;CMPW	R15, R9;CSEL	LO, R15, R9, R9;Aoi;Rm;MOVD	$65539, R15;ADD	R9, R15, R9;Avd;Vm;ADD	R12, R15, R12;Awj;AbA;Aal;Zn;Ae2;AuM;Aw;Qb;AoX;AhU;AgZ;Al6;Bt;AiF;AeL;Hu;Bn;a1:;AbA;AhU;CBZW	R12, a2;Vm;AgZ;Ae2;Al6;Bt;Qb;AiF;Aal;Zn;AuM;Aw;AoX;AeL;Hu;a2:;AjV;Bl;Az;Rz;Ai;Am;Fg;Bv;Bk;Ci;Co;Wk;So;Ajl;Of;AaV;Ajh;Yq;Oq;Acb;CBZW	R7, aa;Uq;Nw;Je;Abk;Fj;a3:;Ac1;Acn;Adt;Be;Cv;a4:;MOVW	R16, R7;ADD	R10, R7, R6;Dn;a5:;Vl;Dp;Fx;Ai;Dd;Kx;Bv;Ce;Ip;Ma;Fo;Cv;a6:;Vl;Dp;Dm;Ai;Dd;Tm;Ce;Ip;Ma;Fo;Be;a7:;AvG;AsJ;Ac;Fv;Aq;Fw;AsC;a8:;MOVD	·_consts+104(SB), R2;ADD	$1, R5, R7;MOVW	R7, (R4)(R2);ADD	R5<<2, R6, R2;Bd;MOVW	R1, (R4)(R2);Az;Ab;a9:;Sv;Ao;AnP;UBFIZ	$2, R8, $30, R8;ORR	R8<<5, R2, R2;Afj;Ey;Cb;It;Cv;aa:;Iz;Hi;Aq;Sn;ApO;Ju;Ai;Am;Bm;Eb;Aa;Cf;Cl;Ac;AjH;AsC;Qq;Rv;Dn;ab:;Xt;Ej;ac:;Mq;TBZ	$63, R1, ad;Yz;Aq;Af;Ad;Ae;Bk;AaH;Rv;Fq;Ln;Abk;By;ad:;Aeo;Al;Hz;Aek;Bg;Acf;Ad7;Op;BHI	ab;Ej;Dw

TEXT ·Fn162(SB), $16-12
Ah;Ag;MOVD	$8712112, R0;Ew;Ab

TEXT ·Fn165(SB), $64-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;Ze;Az;App;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Mh;Ae1;Abl;Be;Bn;a1:;AbM;Ar;MOVD	$132, R2;AaR;Tb;a2:;AtT;Agy;Km;Ew;Ab

TEXT ·Fn166(SB), $80-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Gu;Ml;Wm;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a1:;AbT;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a2:;Ap;Ab

TEXT ·Fn168(SB), $176-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Cb;Aa;a0:;Bl;Az;App;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Jy;Ki;Gc;Eo;Bn;a1:;Re;Ak;MOVD	$132, R7;AqR;AbF;a2:;Ss;AdT;Yg;CMPW	$36, R9;Jj;Be;Dt;a3:;AqY;MOVW	R6, 116(RSP);Iz;Hi;Aq;MOVD	$1040, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, a4;Jy;Ki;Gc;Eo;Ch;a4:;Re;Ak;MOVD	$32772, R7;AqR;AbF;a5:;AdS;MOVD	$36, R8;MOVH	R8, (R4)(R7);MOVW	116(RSP), R7;AdT;MOVD	$1024, R9;MOVW	R9, (R4)(R8);Ac;Ana;Aw;MOVW	(R4)(R9), R4;Dh;Km;LDP	40(R3), (R5, R10);AhZ;BHS	aw;Vu;Ww;Jx;Aex;BNE	av;MOVW	R6, 108(RSP);Aj9;Ake;La;Aq;Bi;Kv;Aa;Bz;Acv;MOVW	(R3)(R4), R2;Dj;CMPW	$36, R2;Vy;Ac;AmF;Ao;AqT;MOVW	108(RSP), R6;Je;Mx;a6:;MOVW	108(RSP), R1;Bi;a7:;Ata;CBZW	R1, a8;Ug;MOVW	(R3)(R4), R6;Dn;a8:;AgH;Dp;MOVD	$1024, R1;Ai;Dd;Kx;Bv;Ce;Do;Ma;Ug;Apm;MOVW	R6, (R3)(R4);Alg;Apm;By;Aa;a9:;ADD	$2, R2, R7;AeK;Zy;Agh;ADD	$1024, R6, R1;Yt;MOVW	R1, (R3)(R4);AgH;Dp;Ai;Dd;Kx;Bv;Ce;Ho;Bl;Jw;By;MOVW	76(RSP), R3;Cj;AsF;Ai;Am;Bm;CALL ·Fn16(SB);Fb;MOVW	R0, 120(RSP);Aa;Kj;Ht;Dp;Abj;Ai;Dd;Tm;Aa;Bz;Dj;Alg;MOVW	120(RSP), R1;aa:;ADD	R2, R1, R4;ADD	$2, R4, R6;Ak;Ao3;Vp;Bb;MOVD	$36, R6;MOVB	R6, (R3)(R4);ApV;Pd;Iz;Ap;Na;Ep;Lt;Gd;Bu;Jx;Ec;Lv;AsU;Bs;Ac;Bi;Bp;Aa;Cf;Dj;Cb;MOVW	116(RSP), R6;Alc;ab:;CBZW	R6, ac;Ali;Sv;Ao;MOVD	(R4)(R7), R4;MOVW	R4, R7;AnR;Ud;LSL	R7, R8, R7;Dh;Km;SUB	R7, R6, R1;MOVW	R7, R5;LSR	$5, R4, R6;Alx;ADD	R5, R6, R2;Aq;Cz;Ai;Am;Bm;Eb;Es;Hh;Asw;Cz;ac:;Km;Ay;Ab;ad:;Aq;Bc;Au;At;ae:;As;af:;Ac;Uv;Lh;AcQ;Ak0;Qc;ag:;MOVW	R8, 104(RSP);MOVW	R6, 112(RSP);Dh;TBZ	$63, R5, ah;MOVD	R3, 160(RSP);Adz;Bq;Af;Ad;Ae;Ac;Pk;Ap1;Acv;Ak0;Qc;Asg;Ea;Aa;ah:;CBNZW	R2, ai;Bi;Fk;ai:;AbB;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Qc;Asg;Cz;Uu;Acv;Ak0;aj:;CBNZW	R2, ao;AfN;Dh;Cm;Avo;Aan;BHS	au;Ij;Bu;Afw;Ep;BNE	at;Cx;Cw;Ce;Do;Eq;CBNZW	R0, an;Acw;MOVB	(R3)(R5), R6;MOVB	R6, 71(RSP);MOVW	112(RSP), R0;CBZW	R0, ak;Ajr;AkD;Rs;ak:;En;Jw;Cj;MOVD	$1024, R1;Ai;Dd;Kx;Bv;Ce;Do;Eq;ApY;Apm;Abp;Acw;MOVB	71(RSP), R6;Ajr;MOVD	$1024, R8;al:;AkY;ADD	$2, R9, R10;CMPW	R10, R8;BHI	am;MOVW	R0, 100(RSP);ADD	$1024, R8, R1;AsT;MOVW	R1, (R3)(R7);En;Jw;Cj;Ai;Dd;Kx;Bv;Ce;Ho;Bl;Jw;By;Yp;Cj;MOVW	100(RSP), R2;Ai;Am;Bm;CALL ·Fn16(SB);Fb;MOVW	R0, 124(RSP);Aa;Kj;Ht;Dp;Yj;Ai;Dd;Tm;Aa;Bz;Bh;Fu;Acw;MOVB	71(RSP), R6;Ajr;AkY;MOVW	124(RSP), R0;am:;ADD	R9, R0, R8;ADD	$2, R8, R10;Bg;MOVB	ZR, (R3)(R10);Kq;Ax;MOVB	R6, (R3)(R8);AaI;Aa6;Ba;Lg;LDP	40(R2), (R4, R8);Tp;Aae;Gd;Bu;Hd;Ei;Aah;MOVW	R0, 112(RSP);Bs;Cj;Ac;Bi;Bp;Aa;Bz;Acv;Et;MOVW	104(RSP), R6;Ta;Io;CMPW	$36, R5;Ku;AcQ;Ade;Uu;Cv;an:;Cj;Ac;Ak0;Asg;Is;Acv;ao:;Du;CMPW	$36, R4;BEQ	aq;CBZW	R6, ap;Al4;Bb;MOVD	(R3)(R4), R3;MOVW	R3, R4;AND	$31, R4, R4;Kh;LSL	R4, R7, R4;Dh;Cm;SUB	R4, R6, R1;MOVW	R4, R4;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bz;Dj;ap:;MOVW	116(RSP), R6;Be;Iq;Bk;Dt;aq:;Dm;AcS;Cv;ar:;Aq;Au;At;as:;As;at:;Aq;Bq;Au;At;au:;As;av:;Bc;Au;At;aw:;As;Ct

TEXT ·Fn169(SB), $96-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Db;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Ea;Aa;a0:;Wl;Fh;Ix;Ph;Cp;a1:;AbB;Az;MOVD	$1040, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;AhE;Jy;Ki;Gc;Be;Cs;a2:;Re;Ak;MOVD	$32772, R7;AqR;Tb;a3:;MOVW	l1+12(FP), R6;AgF;MOVD	$1024, R7;Yw;Uu;Bf;Qd;By;Aa;Fr;a4:;ADD	$1, R4, R8;Oq;BHI	a8;MOVW	R1, 84(RSP);ADD	$1024, R7, R3;Alr;Zb;Atb;AbB;Az;ADD	$1040, R7, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;An3;Jy;Ki;Gc;Fd;Cg;Cu;a5:;Re;Ak;Fd;Ad4;Abz;AaW;ADD	$16, R0, R1;a6:;Yt;Iz;Hi;Aq;Pk;Qh;Ai;Am;Bm;CALL ·Fn14(SB);Fb;Aa;Cf;Dj;Adp;CBZW	R1, a7;Pp;Ak;MOVD	(R4)(R6), R3;MOVW	R3, R4;AND	$31, R4, R4;Gf;LSL	R4, R6, R4;Dh;Cm;SUB	R4, R1, R1;MOVW	R4, R4;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;AaM;Acz;Ca;Dc;Sb;a7:;Bf;Qp;Qd;Fr;a8:;ADD	R4, R1, R2;ADD	$1, R2, R4;Bb;MOVB	ZR, (R6)(R4);Bd;MOVB	R3, (R6)(R2);Cm;Dl;Bw;Ab

TEXT ·Fn17(SB), $16-36
Ah;Ag;Aj;Mi;Uy;AtR;Pj;Ad1;AND	$9223372036854775807, R3, R7;Xk;Iw;MOVD	$9223090561878065152, R9;Ah2;BNE	a0;AhY;CSET	NE, R10;Ah2;Cn;a0:;CSET	HI, R10;a1:;Jc;AhY;CSET	NE, R7;Cs;a2:;CSET	HI, R7;a3:;ORR	R7, R10, R7;CBNZW	R7, ac;UBFX	$48, R3, $15, R7;MOVD	$32767, R9;Aau;Ge;Fz;Ez;a4:;CBZW	R7, a5;AND	$-9223090561878065153, R3, R3;ORR	$4611123068473966592, R3, R3;MOVD	$16382, R6;SUB	R6, R7, R6;Xw;Ez;a5:;AND	$281474976710655, R3, R7;ORR	R2, R7, R7;CBNZ	R7, a6;Fz;Ez;a6:;EXTR	$48, R2, R3, R7;CBZ	R7, a7;CLZ	R7, R7;Da;a7:;LSL	$16, R2, R9;CLZ	R9, R9;ADD	$64, R9, R7;a8:;ADD	$1, R7, R9;AND	$127, R9, R10;CMPW	$63, R10;BGT	aa;CBNZW	R10, a9;AjX;Dt;a9:;Nn;SUB	R10, R11, R10;AND	$127, R9, R9;LSL	R9, R3, R11;Bg;LSR	R10, R2, R10;LSL	R9, R2, R2;ORR	R11, R10, R9;Aa0;AjX;Ul;Dt;aa:;AND	$127, R9, R9;LSL	R9, R2, R9;Bi;Aa0;AjX;Ul;ab:;Ak;MOVD	R2, (R8)(R6);Auw;Bg;MOVD	R3, (R8)(R10);MOVD	(R8)(R6), R6;AND	$127, R7, R10;AND	$281474976710655, R3, R11;AND	$-9223372036854775808, R9, R9;MOVD	$-16382, R12;SUB	R7, R12, R7;CMPW	$111, R10;CSEL	LO, R11, ZR, R10;CSEL	LO, R6, ZR, R2;ORR	R9, R10, R6;ORR	$4611123068473966592, R6, R3;Ez;ac:;Fz;ad:;Bb;MOVW	R7, (R8)(R4);Kr;Bb;MOVD	R3, (R8)(R4);Ar;MOVD	R2, (R8)(R1);Qu;Ab

TEXT ·Fn170(SB), $112-20
Ah;Ag;Aj;Av;Bh;Wl;Bo;Gu;Ml;CBZW	R6, a0;Ed;Ef;Hj;Sr;By;Be;Cp;a0:;Cg;Bn;a1:;Cg;a2:;Ap;Dl;Ay;Ab;a3:;Vo;a4:;Ba;AuY;AsN;Dl;Bc;Af;Ad;Ae;Se;An;Gl;Kb;Cc;Ala;a5:;ADD	R6, R0, R7;Ao;AiN;AhJ;ADD	$1, R0, R3;CMPW	$1023, R3;BLE	a6;Iv;Cv;a6:;CBZW	R3, a7;Alr;Afn;Dl;Cy;Uu;Ai;Am;Bm;Gj;Se;Yp;Gg;a7:;Dl;Cd;Bn

TEXT ·Fn171(SB), $96-20
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Gu;Xv;Ev;Kg;AuA;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;AuJ;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Aa;Cf;Dj;Md;AtA;An;Bf;Dc;a1:;CMPW	$2, R3;BLO	a5;Ba;Ap;ADD	$16, R3, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;AhE;Jy;Ki;Gc;Abv;Cg;Cs;a2:;Re;Ak;Abv;Ad4;Abz;AaW;ADD	$16, R0, R1;a3:;Md;MOVW	R1, (R4)(R6);CBZW	R1, a4;Us;Aq;An;Qh;Ai;Am;Bm;Gj;Bk;El;a4:;Aq;Dc;a5:;Ap;Ab

TEXT ·Fn172(SB), $16-12
Ah;Ag;MOVD	$22091968, R0;Ew;Ab

TEXT ·Fn174(SB), $16-12
Ah;Ag;Be;Ew;Ab

TEXT ·Fn175(SB), $16-12
Ah;Ag;Aj;Ab

TEXT ·Fn176(SB), $16-20
Ah;Ag;Aj;Av;Be;Ay;Ab

TEXT ·Fn177(SB), $16-20
Ah;Ag;Aj;Av;Bx;Ab

TEXT ·Fn178(SB), $112-36
Ah;Ag;Aj;Av;Bx;Hs;Abx;Dk;Vn;Ef;Dm;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Fv;Aa;a0:;Ld;ADD	R5, R2, R8;Ax;MOVBU	(R7)(R8), R8;CMPW	$1, R8;Gv;Cg;Sb;Da;a1:;Ra;Ar8;Rr;Pq;Cg;Sb;Da;a2:;Ana;Aw;MOVW	(R7)(R9), R7;Eg;Dy;AiD;CMP	R10, R7;BHS	ai;ADD	R7<<4, R6, R6;AoI;Aq1;Ab2;BNE	ah;AcR;AcU;Bs;Bi;Bp;Aa;Bz;Bh;Ac;Hn;Al;Ga;Ba;Ap;Ty;Gk;Wd;Gd;Bu;If;Ec;Ku;AaU;Cx;Cw;Aa;Dx;Ju;Yc;Dj;Abu;Rq;Jj;AtN;Fo;Cv;a3:;Gg;MOVW	(R2)(R4), R7;Dh;Cm;LDP	40(R0), (R5, R8);CMP	R8, R7;Lt;ADD	R7<<4, R5, R5;Ace;Hd;CMP	R1, R5;Lv;Bs;Ac;Bi;Bp;Aa;Bz;Fn;Et;Dk;Abv;Op;Kd;Fm;Ga;Lo;Cm;Hy;Gk;Rj;Ij;Bu;Hd;Ei;Kf;Bs;Ac;Bi;Bp;Aa;Bz;Fn;Du;Dj;Abu;Rq;Ge;AtN;Cv;a4:;MOVW	l4+24(FP), R1;Cu;a5:;Sb;AtN;a6:;Ds;Pd;Iz;Ap;Na;Ep;Jk;Gd;Bu;If;Ec;Hw;Yt;Cx;Ac;Cw;Ce;Do;Ma;Cj;Qp;a7:;Abt;Ji;Bd;MOVH	R1, (R3)(R2);Fl;a8:;Cm;Dl;AgC;Ab;a9:;Aq;Bc;Au;At;aa:;As;ab:;Aq;Au;At;ac:;As;ad:;Ie;Au;At;ae:;As;af:;Aq;Bc;Au;At;ag:;As;ah:;It;Fx;Au;At;ai:;As;Ct

TEXT ·Fn179(SB), $128-28
Ah;Ag;Aj;Av;Bx;Lc;Rb;Af;Ad;Ae;An;Bf;By;Aa;a0:;AdW;Dy;Cy;Ee;MOVD	$34, R3;Ou;AiX;Ai;Am;Hf;AdQ;CALL ·Fn178(SB);Abw;Qj;Ae9;Ro;Cr;Cs;a1:;Ih;AcO;It;Ek;AtL;MOVD	$39, R3;MOVD	$3, R4;MOVD	$4, R5;Ai;Am;Hf;AdQ;CALL ·Fn178(SB);Abw;Qj;Ae9;AhE;MOVD	32(R6), R3;AdP;Bb;AaB;Ab4;Ge;Ek;Ag5;Bb;MOVH	ZR, (R3)(R4);Kr;Fe;Aj1;Bb;Ur;Cu;a2:;Cr;a3:;AcO;Bw;Ab;a4:;Be;Cs;a5:;Bs;It;Di;Bp;Qj;MOVD	32(R6), R3;Ae9;Ek;Fn;Ow;a6:;Ih;TBZ	$63, R7, a7;Un;It;Fx;Af;Ad;Ae;Ek;Ru;Fn;Ow;Qj;Ng;a7:;AkC;SUB	$9, R8, R9;CMPW	$1, R9;BGT	a8;AhS;Hw;Fj;a8:;CMPW	$3, R9;BLE	a4;CMPW	$4, R9;BEQ	ad;a9:;CMPW	$32, R8;Kf;aa:;Pd;Ih;AcO;LDP	40(R6), (R7, R8);Tp;BHS	ai;AnA;Tx;MOVD	Ty0(SB), R3;Aew;Gw;Hb;ab:;CBNZW	R8, a4;ac:;AcO;Cr;Bw;Ab;ad:;Kr;Bb;Pd;Aui;MOVD	R4, 168(R6);LDP	40(R6), (R4, R7);Oo;Wd;Gd;Tx;MOVD	Ty0(SB), R3;Aew;Ku;Bs;It;Di;Bp;Bk;Ci;Ow;Ll;Co;CMPW	$10, R4;Lw;AaS;Cr;Ut;Cs;ae:;AaS;Ut;Cp;af:;Cd;Au;At;ag:;As;ah:;Cd;Au;At;ai:;As;Ct

TEXT ·Fn18(SB), $80-20
Ah;Ag;Aj;Kj;Sw;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;ADD	$20, R1, R3;AgS;AeI;Rm;Xa;a1:;CMPW	$16, R3;Wb;MOVD	$16, R3;a2:;Aug;Bo;CLZW	R4, R4;AhG;Iv;Da;a3:;ADD	$32, R4, R4;MOVD	$61, R6;SUB	R4, R6, R6;MOVD	$64, R7;SUB	R4, R7, R4;CMPW	$13, R6;Ps;AvY;ADD	R6<<2, R3, R3;Bj;Bb;Kh;LSL	R4, R7, R4;ArZ;CBNZW	R7, a6;MOVD	·_consts+24(SB), R3;ADD	R6<<2, R3, R3;Bj;ArZ;TSTW	$65535, R7;Hu;AnC;MOVW	R4, (R5)(R3);Dn;a4:;MOVW	R6, 60(RSP);AaT;Ht;Dp;Fl;Ai;Dd;AhD;Bv;Ce;Do;Eq;An3;Cj;Ac;Ir;Ey;Iv;Da;a5:;AvS;MOVW	60(RSP), R6;AnF;Ar;Mc;ADD	R0, R6, R6;MOVW	R6, (R3)(R1);Ac;Ng;Ey;Cj;Ir;Dn;a6:;AnC;Ad2;Bb;AfY;MOVW	R4, (R5)(R3);Dn;a7:;Ht;Dp;Apz;Aej;Awm;Ai;Dd;AhD;Bv;Ce;MOVD	32(R2), R5;Ho;Ac;Cc;Cj;Ee;Cz;a8:;AjW;a9:;CBZW	R7, aa;ADD	$8, R7, R3;Bj;UBFIZ	$5, R1, $32, R1;ORR	$4, R1, R1;MOVD	R1, (R5)(R3);Dp;ADD	$16, R7, R0;Ay;Ab;aa:;Mh;MOVD	$48, R3;MOVW	R3, (R5)(R1);Dp;Be;Ay;Ab

TEXT ·Fn180(SB), $64-20
Ah;Ag;Aj;Kj;Sw;Ed;Db;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Bz;ADD	$56, R1, R4;Bb;ArG;Ht;Dp;Ai;Dd;CALL ·Fn25(SB);Bv;Ay;Ab

TEXT ·Fn181(SB), $96-36
Ah;Ag;Aj;Mi;AtQ;MOVW l3+28(FP), R4;Dk;Vn;Ed;Db;Afl;Atc;MOVW	R4, l3+28(FP);Dm;Af;Ad;Ae;Ac;AfD;AtM;MOVW	l3+28(FP), R4;Fv;Aa;a0:;Eg;Dy;Avv;MOVD	32(R6), R6;Is;Iq;Fo;Lf;By;Mf;CALL	(R6);MOVHU	R0, R0;AgC;Ab

TEXT ·Fn182(SB), $80-28
Ah;Ag;Aj;Av;Bx;Hs;Dk;Vn;Ed;Db;Ef;Fi;Yv;Dm;Af;Ad;Ae;Ac;An;Bf;Fr;Fv;Aa;a0:;Eg;Dy;Avv;MOVD	40(R6), R6;Is;Iq;Fo;Lf;By;Mf;CALL	(R6);MOVHU	R0, R0;Bw;Ab

TEXT ·Fn183(SB), $80-28
Ah;Ag;Aj;Av;Bx;Dj;Jh;Db;Ef;Fi;Bq;Af;Ad;Ae;Ac;An;Bf;Ea;Aa;a0:;Jf;Po;Xk;Gr;TBZ	$31, R3, a1;Mh;MOVD	$28, R2;MOVW	R2, (R8)(R1);Ua;Cp;a1:;Sq;Dh;Cm;SUB	$4, R6, R4;Ai;Am;Hf;AnY;Fb;Kn;Xm;AcA;AhE;Sn;SUB	$4, R1, R2;Bd;MOVW	(R6)(R2), R0;Cs;a2:;Mh;MOVW	R0, (R6)(R1);Sn;Qa;a3:;Kl;By;Ie;AcQ;a4:;Iw;Cm;Dl;Bw;Ab

TEXT ·Fn184(SB), $160-28
Ah;Ag;Aj;Av;Bx;Dj;Jh;Ef;Bq;Af;Ad;Ae;Ac;An;Bf;Ea;Aa;a0:;Fh;Nr;MOVW	R7, 104(RSP);Zi;AlE;Yy;SUB	$4, R7, R9;Aw;MOVW	R3, (R6)(R9);SUB	$8, R7, R9;Aw;MOVW	R2, (R6)(R9);AmG;Aw;Ake;Sm;At5;AlI;Amx;Bg;Aqn;AkT;AuL;Agv;SUB	$12, R7, R7;Ao;MOVW	R9, (R6)(R7);Am8;Ao;AqS;MOVW	(R6)(R7), R1;Jf;Abq;Po;Gr;Dh;Cm;SUB	$4, R6, R4;AcS;MOVD	$2, R3;Ai;Am;Hf;AnY;Fb;Kn;Xm;AcA;On;MOVW	100(RSP), R8;Al0;Aw;Sm;Bn;a1:;AvN;AsL;MOVW	100(RSP), R8;Acl;a2:;MOVW	R8, 64(R5);AlO;Qq;ADD	R8, R0, R8;Aca;Jj;Agb;MOVD	$2, R11;AaG;Cu;a3:;Ac;ADD	$40, R1, R2;Bd;Ac9;Ajo;As7;Ajm;As7;Am3;Bj;Abc;Od;Ar;Aej;As6;a4:;MOVW	104(RSP), R1;AsS;AqU;Bw;Ab;a5:;Xp;Um;MOVD	R3, R11;a6:;Auh;AuQ;MOVW	R11, 80(RSP);Agt;Adw;AqQ;MOVW	R9, 88(RSP);Ie;Af;Ad;Ae;Kn;Rw;Nu;Alf;AsA;Asy;AaG;By;AlO;a7:;TBNZ	$31, R9, af;ADD	$4, R10, R7;Ao;Ph;Aio;Wj;MOVD	$8, R2;Dn;a8:;Bi;a9:;CSEL	HI, R7, ZR, R7;ADD	R10, R2, R2;MOVWU	R2, R13;MOVW	(R6)(R13), R14;SUB	R7, R9, R15;ADD	R14, R15, R14;MOVW	R14, (R6)(R13);BLS	aa;MOVD	$12, R3;Dt;aa:;MOVD	$4, R3;ab:;CSET	HI, R13;ADD	R10, R3, R10;Bg;MOVW	(R6)(R10), R14;ADD	R14, R7, R7;SUB	R9, R7, R7;MOVW	R7, (R6)(R10);MOVW	64(R5), R7;SUB	$16, R7, R10;SUB	R9, R8, R8;MOVW	(R6)(R12), R9;MOVW	R10, 64(R5);SUB	R13, R11, R3;TBZ	$31, R3, ac;MOVD	·_consts+16(SB), R9;Apt;Agi;Acl;Fs;ac:;MOVW	R2, 116(RSP);MOVW	R8, 112(RSP);MOVW	R3, 108(RSP);MOVW	R7, 96(RSP);AdW;MOVD	R6, 168(R5);SUB	$4, R7, R4;Ie;Lj;Ai;Am;Hf;AnY;Fb;Kn;Xm;AcA;CBZW	R0, ad;AvN;AsL;AlO;MOVW	116(RSP), R2;MOVW	108(RSP), R3;Asj;Apt;AaG;Acl;Fx;Vf;Fs;ad:;Alh;Al0;Aw;Sm;AlO;MOVW	116(RSP), R2;MOVW	108(RSP), R3;Apt;AaG;Fx;Akb;Asj;ae:;MOVW	R7, 64(R5);Aca;Kd;Xp;Cs;af:;MOVD	136(RSP), R2;MOVW	ZR, (R6)(R2);Abt;ADD	$16, R2, R3;Bj;MOVD	ZR, (R6)(R3);Bd;Ar6;ORR	$32, R3, R3;MOVW	R3, (R6)(R2);AeA;Mt;Xp;Be;Cp;ag:;ADD	$4, R10, R2;Bd;Ac9;SUB	R2, R0, R0;Xp;Cp

TEXT ·Fn185(SB), $112-40
Ah;Ag;Aj;Mi;AtQ;Dj;Jh;Db;Afl;Atc;Bq;Af;Ad;Ae;Ac;AfD;AtM;Ea;Aa;a0:;Jf;Abq;Po;Gr;Dh;Cm;MOVBU	R3, R3;Al4;Ai;Dd;MOVD R2, 24(RSP);Awa;CALL ·Fn181(SB);Abw;Kn;Xm;AcA;On;Yj;Aur;Bd;MOVD	(R6)(R2), R0;Bn;a1:;Mh;CMPW	$76, R0;MOVD	$70, R2;CSEL	EQ, R2, R0, R2;As6;Yj;Qa;a2:;AsS;AqU;MOVD R0, r0+32(FP);Ab

TEXT ·Fn186(SB), $112-40
Ah;Ag;Aj;Mi;AtQ;Dj;Jh;Db;Afl;Atc;Bq;Af;Ad;Ae;Ac;AfD;AtM;Ea;Aa;a0:;Fh;Am8;Ao;MOVW	(R6)(R7), R1;Jf;Abq;Po;Gr;Dh;Cm;MOVBU	R3, R3;Al4;Ai;Dd;MOVD R2, 24(RSP);Awa;CALL ·Fn181(SB);Abw;Kn;Xm;AcA;On;Yj;Aur;Bd;MOVD	(R6)(R2), R0;Bn;a1:;Mh;CMPW	$76, R0;MOVD	$70, R2;CSEL	EQ, R2, R0, R2;As6;Yj;Qa;a2:;AsS;AqU;MOVD R0, r0+32(FP);Ab

TEXT ·Fn187(SB), $16-20
Ah;Ag;Aj;Dx;ADD	$60, R1, R3;Bj;Yc;SUB	$1, R4, R5;ORR	R4, R5, R4;MOVW	R4, (R2)(R3);Qy;Yc;TBNZ	$3, R4, a0;AbJ;Bj;MOVD	ZR, (R2)(R3);ADD	$40, R1, R3;Bj;AfJ;AmC;Bb;MOVW	R3, (R2)(R4);ADD	$20, R1, R4;Bb;MOVW	R3, (R2)(R4);Am4;Bb;Arz;Od;Ar;AnB;MOVW	R3, (R2)(R1);Be;Ay;Ab;a0:;ORR	$32, R4, R1;AsP;Qa;Ay;Ab

TEXT ·Fn188(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;ADD	$16, R3, R6;Ak;Ev;AhJ;ADD	$60, R3, R7;Ao;Np;SUB	$1, R8, R9;ORR	R8, R9, R8;AdJ;AlR;Np;TBNZ	$3, R8, a1;ADD	$4, R3, R7;Ao;Ara;ADD	$40, R3, R7;Ao;Qm;ADD	$24, R3, R8;Ax;MOVW	R7, (R5)(R8);ADD	$20, R3, R8;Ax;MOVW	R7, (R5)(R8);ADD	$44, R3, R8;Ax;Sj;AnH;Yx;Fz;Bn;a1:;ORR	$32, R8, R8;AdJ;Ack;a2:;CBNZW	R7, a7;Ev;a3:;ADD	$20, R3, R6;Ak;Ar2;SUB	R8, R7, R7;Ain;BHI	a6;Sa;ADD	$64, R3, R7;Ao;Qm;TBNZ	$31, R7, a5;CBZW	R2, a4;Oy;Yz;ADD	R1, R2, R7;Ags;Hr;Fs;a4:;Iv;Dt;a5:;Iv;Dt;a6:;ADD	$32, R3, R6;Ak;Ar1;Ba;Ap;Ty;Lx;Jk;Eh;Dg;Aki;Dz;Hw;La;Ej;Cd;Xr;Lh;Me;Kv;Bw;Ab;a7:;Cg;a8:;Ap;Dl;Bw;Ab;a9:;Ca;Bq;Au;At;aa:;As;ab:;CBZW	R2, ac;MOVW	R2, 88(RSP);Alq;Oy;Ur;Fo;Lf;Fy;Ai;Am;Bm;Gj;Aa;MOVW	88(RSP), R2;Adj;Fn;Id;Nc;ac:;Ev;Anv;Yx;ADD	R2, R3, R1;Da;ad:;Vm;ae:;Agw;Ba;TBZ	$63, R4, af;Bc;Af;Ad;Ae;Ac;An;Bf;Id;Nc;Yr;Ln;Abi;Cc;Aa;af:;ADD	R7, R9, R10;AdX;Bg;AvC;CMPW	$10, R10;BEQ	ag;ADD	R2, R9, R10;Aoa;Lv;Iv;Dt;ag:;ADD	$32, R3, R7;Ao;Mm;Ba;Ap;Os;ADD	R2, R9, R8;Ly;We;Eh;Dg;Aki;Dz;Pt;AdL;La;Lf;Cd;AcT;Kv;Es;Hh;Kb;CMPW	R6, R0;Rl;By;Ca;Dc;Da;ah:;MOVD	32(R4), R7;Aje;MOVW	(R7)(R9), R8;AtF;ADD	R6, R10, R1;Iu;AsB;SUB	R11, R10, R2;Ca;Afv;MOVW	76(RSP), R3;Dc;AcQ;Dt;ai:;Ca;Bq;Au;At;aj:;As;Ct

TEXT ·Fn189(SB), $128-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Ea;Aa;a0:;Fh;ADD	$16, R4, R7;Ao;MULW	R2, R3, R8;MOVW	(R6)(R7), R9;CBNZW	R9, a3;ADD	$60, R4, R9;Aw;Abd;SUB	$1, R10, R11;ORR	R10, R11, R10;Agi;MOVWU	R4, R9;Abd;TBNZ	$3, R10, a1;ADD	$4, R4, R9;Aw;MOVD	ZR, (R6)(R9);ADD	$40, R4, R9;Aw;Sm;ADD	$24, R4, R10;Bg;AlI;ADD	$20, R4, R10;Bg;AlI;ADD	$44, R4, R10;Bg;AkT;Anj;MOVW	R9, (R6)(R7);Hr;Bn;a1:;ORR	$32, R10, R10;Agi;Acl;a2:;CBNZW	R9, a7;MOVW	(R6)(R7), R9;a3:;AlD;ADD	$20, R4, R7;Ao;MOVW	(R6)(R7), R10;SUB	R10, R9, R9;CMPW	R9, R8;BHI	a6;Sc;CBZW	R8, a5;ADD	$64, R4, R9;Aw;Sm;TBNZ	$31, R9, a4;AcN;Adv;ADD	R1, R8, R9;AlJ;Nn;Hb;a4:;Qi;Hr;Fs;a5:;Qi;Hr;Fs;a6:;ADD	$32, R4, R7;Ao;MOVW	(R6)(R7), R6;Dh;Cm;AiC;Ab2;Kt;ADD	R6<<4, R5, R5;Ace;MOVD	Ty4(SB), R6;Lx;Jd;Acr;Lf;AcT;Bc;AbQ;Es;Hh;An;Bf;Yq;By;Ca;Da;a7:;Cg;a8:;CMPW	R8, R1;BEQ	aa;CBNZW	R2, a9;Yt;Hj;CALL ·gcasmH2(SB);Aa;Qp;An;Gl;a9:;CBZW	R2, ab;Cm;UDIVW	R2, R1, R0;Bw;Ab;aa:;Cm;Wq;CSEL	NE, R3, ZR, R0;Bw;Ab;ab:;CALL	Tdiv(SB);ac:;Ie;Dm;Au;At;ad:;As;ae:;CBZW	R8, af;AlC;Hj;Atv;AcN;Lf;AcT;Afg;Ai;Am;Bm;Gj;Aa;An;Bf;Adq;Gl;Lz;Lb;AsD;Asu;af:;MOVW	(R6)(R7), R10;ADD	R8, R10, R10;MOVW	R10, (R6)(R7);ADD	R8, R9, R1;MOVD	R4, R8;Da;ag:;AlW;ah:;MOVW	R11, 80(RSP);Dh;TBZ	$63, R5, ai;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Lz;Lb;Yq;Abk;Yn;Asy;Ea;Aa;ai:;ADD	R9, R11, R12;AbA;Bt;Apc;CMPW	$10, R12;BEQ	aj;ADD	R8, R11, R12;CMPW	$1, R12;Mt;Qi;Hr;Fs;aj:;ADD	$32, R4, R9;Aw;MOVW	(R6)(R9), R6;Dh;Cm;Avo;ADD	R8, R11, R10;CMP	R9, R6;Aab;ADD	R6<<4, R5, R5;Ace;MOVD	Ty4(SB), R6;Lx;BNE	al;MOVW	R10, 68(RSP);Acr;Lf;Ul;Bc;AbQ;Es;Hh;Ym;CMPW	R6, R0;Aaa;An;Bf;Yq;By;Ca;Da;ak:;MOVD	32(R4), R11;Lb;MOVW	(R11)(R7), R10;AtG;ADD	R6, R12, R1;AfC;MOVW	80(RSP), R13;SUB	R13, R12, R8;Ca;An;Bf;Adq;MOVD	R11, R6;Abg;Fs;al:;Ie;Dm;Au;At;am:;As;Ct

TEXT ·Fn19(SB), $80-20
Ah;Ag;Aj;Av;Pz;AbJ;Aij;Om;Xa;a0:;Alp;AnP;Fl;LSL	R2, R1, R2;Mw;Pr;Fo;a1:;Vl;Aev;CBNZW	R2, a2;Bi;Cv;a2:;Ag2;Apv;SUB	R2, R4, R4;Bo;MOVD	$64, R6;SUB	R2, R6, R2;Aoc;BLO	a4;Apz;Aej;Avb;Ht;AfF;Aev;Ag2;SUB	R2, R6, R2;Any;Bj;Bd;Ou;LSL	R2, R4, R1;MOVW	(R5)(R3), R2;CBZW	R2, a3;ADD	R1<<16, R2, R1;AlZ;Ar;Mk;Agf;Cv;a3:;Ai;Dd;An2;Bv;AoN;Wo;CSEL	NE, R2, ZR, R2;Cv;a4:;AvY;ADD	R4<<2, R3, R3;Bj;Bd;Gf;LSL	R2, R6, R2;MOVW	(R5)(R3), R6;CBNZW	R6, aa;LDP	·_consts+24(SB), (R3, R6);ADD	R4<<2, R3, R3;Bj;ArZ;TSTW	$65535, R7;Hw;MOVWU	R6, R3;MOVW	(R5)(R3), R6;AhM;MOVD	$65532, R1;ADD	R6, R1, R1;Ar;Mk;Agf;Cu;a5:;Ed;MOVW	R4, 60(RSP);MOVD	R2, 64(RSP);Ai;Dd;An2;Bv;AoN;Bk;Xl;Wo;CSEL	NE, R2, ZR, R6;MOVD	64(RSP), R2;Asq;a6:;CBNZW	R6, a8;Bi;a7:;Cj;Ay;Ab;a8:;AvS;ADD	R4<<2, R1, R1;Ar;ADD	R2, R6, R2;As5;It;Ay;Ab;a9:;ADD	R2, R7, R1;Agf;Mf;Ay;Ab;aa:;ADD	R2, R6, R1;AlZ;Ar;Mk;Agf;It;Ay;Ab

TEXT ·Fn190(SB), $16-20
Ah;Ag;Aj;Av;Dl;Ay;Ab

TEXT ·Fn191(SB), $16-20
Ah;Ag;Aj;Av;Dl;Ay;Ab

TEXT ·Fn192(SB), $64-20
Ah;Ag;Aj;Kj;Sw;Ed;Db;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Bz;Arc;Et;An6;Aps;AdE;a1:;CMPW	$76, R1;Wi;Cg;a2:;MOVD	·_consts+136(SB), R4;ADD	R1<<1, R4, R1;Ar;MOVHU	(R3)(R1), R1;Ht;Dp;MOVD	$22104896, R2;ADD	R2, R1, R0;Ay;Ab

TEXT ·Fn193(SB), $16-28
Ah;Ag;Aj;Av;Bx;Pz;CBNZW	R1, a0;Cr;Cv;a0:;Bz;CMPW	$127, R2;BLS	a9;Arc;Et;An6;Aps;AdE;a1:;AdR;Du;CBZW	R4, a5;CMPW	$2047, R2;BLS	a4;MOVD	$55296, R4;Aik;Wh;AND	$-8192, R2, R4;CMPW	$57344, R4;Jj;SUB	$65536, R2, R4;MOVD	$1048575, R5;Ab8;Wi;Mh;Ai0;Ady;Cu;a2:;AbP;Zd;ADD	$3, R1, R5;Al;Kz;Awo;ORR	$240, R4, R4;Fe;Kz;UBFX	$6, R2, $6, R4;Zd;AgW;Al;Kz;Awh;AlU;Sy;Ar;Ot;AeZ;Bw;Ab;a3:;AbP;Zd;AgW;Al;Kz;Awg;ORR	$224, R4, R4;Fe;Kz;UBFX	$6, R2, $6, R2;AlU;Sy;Ar;Ot;AeY;Bw;Ab;a4:;AbP;Zd;Amc;Al;Kz;Awq;ORR	$192, R2, R2;Ar;Ot;AeX;Bw;Ab;a5:;AND	$-128, R2, R4;MOVD	$57216, R5;Ab8;Og;Mh;Ai0;Ady;a6:;Qa;a7:;Bw;Ab;a8:;Ar;Ot;Cr;Bw;Ab;a9:;Ar;Ot;Cr;Bw;Ab

TEXT ·Fn194(SB), $16-20
Ah;Ag;Aj;Av;Pz;CBZW	R1, a9;Bz;CMPW	$127, R2;Ti;Arc;Et;An5;Aps;AdE;a0:;AdR;Du;CBZW	R4, a4;CMPW	$2047, R2;BLS	a3;MOVD	$55296, R4;Aik;Ms;AND	$-8192, R2, R4;CMPW	$57344, R4;Pq;SUB	$65536, R2, R4;MOVD	$1048575, R5;Ab8;Rm;Mh;Ai0;Ady;Cu;a1:;AbP;Zd;ADD	$3, R1, R5;Al;Kz;Awo;ORR	$240, R4, R4;Fe;Kz;UBFX	$6, R2, $6, R4;Zd;AgW;Al;Kz;Awh;AlU;Sy;Ar;Ot;AeZ;Da;a2:;AbP;Zd;AgW;Al;Kz;Awg;ORR	$224, R4, R4;Fe;Kz;UBFX	$6, R2, $6, R2;AlU;Sy;Ar;Ot;AeY;Da;a3:;AbP;Zd;Amc;Al;Kz;Awq;ORR	$192, R2, R2;Ar;Ot;AeX;Da;a4:;AND	$-128, R2, R4;MOVD	$57216, R5;Ab8;Kd;Ar;Ot;Cr;Da;a5:;Mh;Ai0;Ady;a6:;Qa;Da;a7:;Ar;Ot;Cr;a8:;Ay;Ab;a9:;Be;Ay;Ab

TEXT ·Fn195(SB), $160-28
Ah;Ag;Aj;Av;Bx;Dk;Vn;Fi;Dm;Af;Ad;Ae;An;Bf;Fv;Aa;a0:;Ld;MOVW	64(R0), R8;MOVW	R8, 100(RSP);SUB	$288, R8, R9;MOVW	R9, 120(RSP);Agu;Al0;Aw;MOVW	R3, (R7)(R9);SUB	$16, R8, R9;Aw;AfB;SUB	$24, R8, R9;Aw;AfB;SUB	$32, R8, R9;Aw;AfB;SUB	$40, R8, R9;Aw;AfB;SUB	$48, R8, R9;Aw;AfB;SUB	$8, R8, R9;Aw;MOVW	R3, (R7)(R9);Eg;Dy;SUB	$8, R8, R3;MOVW	R3, 132(RSP);SUB	$208, R8, R4;MOVW	R4, 128(RSP);SUB	$48, R8, R5;MOVW	R5, 124(RSP);Cg;Ai;Am;Hf;AdQ;CALL Fn196(SB);Abw;Qj;Ae9;TBNZ	$31, R0, a9;MOVD	32(R6), R8;Ac;Ny;Aq0;MOVW	(R8)(R9), R10;MOVW	R10, 108(RSP);AND	$-33, R10, R11;MOVW	R11, (R8)(R9);ADD	$44, R1, R11;Br;MOVD	R11, 136(RSP);MOVW	(R8)(R11), R12;CBZW	R12, a2;ADD	$16, R1, R12;Bt;Ar9;CBZW	R12, a1;Akl;Cu;a1:;Akl;Cs;a2:;MOVD	$80, R12;MOVW	R12, (R8)(R11);ADD	$24, R1, R12;Bt;MOVW	ZR, (R8)(R12);ADD	$16, R1, R12;Bt;MOVD	ZR, (R8)(R12);ADD	$40, R1, R12;Bt;MOVW	(R8)(R12), R13;MOVW	120(RSP), R14;MOVW	R14, (R8)(R12);a3:;ADD	$60, R1, R12;Bt;MOVW	(R8)(R12), R14;SUB	$1, R14, R15;ORR	R14, R15, R14;MOVW	R14, (R8)(R12);MOVW	(R8)(R9), R12;TBNZ	$3, R12, a4;ADD	$4, R1, R12;Bt;MOVD	ZR, (R8)(R12);ADD	$40, R1, R12;Bt;Ar9;ADD	$24, R1, R14;Cq;MOVW	R12, (R8)(R14);ADD	$20, R1, R14;Cq;MOVW	R12, (R8)(R14);MOVW	(R8)(R11), R14;ADD	$16, R1, R15;Df;Ano;MOVW	R12, (R8)(R15);Be;Ch;a4:;ORR	$32, R12, R12;MOVW	R12, (R8)(R9);Qa;a5:;CBZW	R0, a6;Qa;Cv;a6:;MOVW	R13, 104(RSP);Ih;AcO;It;An;MOVW	132(RSP), R3;MOVW	128(RSP), R4;Fp;Ai;Am;Hf;AdQ;CALL Fn196(SB);Abw;Qj;MOVD	32(R6), R8;Ae9;Ac;Ajs;Ash;MOVD	136(RSP), R11;MOVW	104(RSP), R13;a7:;CBZW	R13, a8;AmK;Bb;Asa;SUB	$1, R7, R5;MOVD	R5, 168(R6);LDP	40(R6), (R5, R7);Gy;Rj;Vu;Dg;Aki;Dz;Kf;MOVW	R13, 112(RSP);MOVW	R0, 116(RSP);La;It;Bi;Iv;Kv;Es;MOVD	32(R4), R8;Gt;ADD	$40, R5, R6;Ak;ADD	$24, R5, R7;Ao;ADD	$20, R5, R9;Aw;ADD	$16, R5, R5;Al;MOVD	168(R4), R10;MOVD	136(RSP), R11;MOVW	ZR, (R8)(R11);Asi;MOVW	R11, (R8)(R6);MOVW	ZR, (R8)(R7);MOVW	(R8)(R9), R6;MOVD	ZR, (R8)(R5);Ab3;MOVW	116(RSP), R5;AaD;CSEL	NE, R5, R6, R0;Qd;Ajs;AcF;Ash;a8:;MOVW	(R8)(R9), R1;AND	$32, R10, R2;ORR	R1, R2, R2;MOVW	R2, (R8)(R9);AND	$32, R1, R1;Wp;Ua;CSEL	NE, R1, R0, R0;Dw;a9:;Qa;aa:;Yj;MOVW	R1, 64(R6);AcO;Bw;Ab;ab:;Ca;Bq;Au;At;ac:;As;Ct

TEXT ·Fn198(SB), $128-28
Ah;Ag;Aj;Av;Bx;Hs;Abx;Dk;Vn;Ef;Fi;Yv;Atk;Dm;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Fv;Aa;a0:;Nr;SUB	$256, R7, R8;Aqf;Yy;AeI;BGE	a2;MOVD	$73728, R10;TSTW	R10, R5;Jc;Nw;Yz;SUB	R4, R3, R4;CMPW	$256, R4;Ai1;CSEL	LO, R4, R5, R3;CBZW	R3, a1;Akc;Atf;Qf;Fy;Ai;Am;Bm;Tl;Pk;CMPW	$256, R2;Aa;Ac;Jv;Ai1;Er;Fq;Ln;Aje;a1:;Wh;AlP;Aqp;Ch;a2:;Gr;Dy;Ab;a3:;Fe;MOVBU	(R9)(R5), R5;TBNZ	$5, R5, a2;Lo;Cm;Ir;Nh;Fy;Ai;Am;Bm;CALL ·Fn188(SB);Fb;Es;Acz;Ca;Fq;Bn;a4:;Jv;a5:;AdD;Eg;Au3;Akd;Dm;Af;Ad;Ae;Ac;Yo;Ai1;Fq;Ln;Acu;AjG;Fv;Aa;a6:;MOVBU	(R9)(R10), R11;TBNZ	$5, R11, a7;AgI;Ap;Lh;Nh;Fy;Ai;Am;Bm;CALL ·Fn188(SB);Fb;Aa;Aqf;Dk;Ac;Yo;Ai1;Fq;Ln;AjG;a7:;SUB	$256, R4, R2;CMPW	$255, R2;Rh;Jv;Cs

TEXT ·Fn199(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Ef;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Sq;Po;Gr;SUB	$4, R6, R6;Ak;MOVW	R3, (R5)(R6);Ba;Ap;Ai;Am;Bm;Aai;Fb;Mn;Kn;AdC;Bw;Ab

TEXT ·Fn20(SB), $16-20
Ah;Ag;Aj;Av;Bx;Pz;Ji;MOVW	R3, R3;AnQ;Ou;LSL	R3, R4, R3;Mw;Wf;Ee;a0:;SUB	$1, R2, R3;CLZW	R3, R3;AmM;Apv;SUB	R3, R4, R4;Jq;Apw;AuH;Aoc;Wg;MOVD	$65539, R3;Anu;Avb;Ht;AfF;Aev;Ag2;SUB	R2, R5, R2;Any;Bj;Pb;Zb;Xb;LSL	R4, R5, R4;ADD	R4<<16, R1, R4;Ad2;Bb;MOVW	R3, (R0)(R4);AfF;ADD	R2<<2, R3, R2;Bd;Age;Ab;a1:;Akm;Ahw;Bd;Sf;MOVW	R3, R3;Xb;LSL	R3, R5, R3;ADD	R3, R1, R3;Auo;Bj;As4;Akm;Ahw;Bd;Age;Ab

TEXT ·Fn201(SB), $144-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Db;Ef;Bq;Af;Ad;Ae;Ac;An;Ea;Aa;a0:;Cf;Uq;Jf;Sq;SUB	$128, R6, R7;Gs;Gr;SUB	$2, R6, R8;SUB	$12, R6, R9;Aw;Auy;Bg;SUB	$64, R6, R11;Br;AcG;SUB	$96, R6, R11;Br;AjM;SUB	$60, R6, R11;Br;AjL;SUB	$12, R6, R11;AsZ;SUB	$88, R6, R11;Br;Aqr;Eg;Alw;Dh;Ni;Wq;Acd;CSEL	NE, R1, R8, R6;AdG;Atl;SUB	R5, R2, R5;MOVW	R5, (R4)(R10);Fx;Bi;Apn;Ai;Am;Bm;Tl;Adk;Bb;Ue;Ao4;Ae5;AaD;Qx;Nd;MOVD	$82, R6;Qx;Hg;Nv;Qx;Fn;Ado;Qx;Gg;Aa;Ap;Qp;AtL;MOVW	l3+20(FP), R3;Ai;Am;Bm;Aai;Fb;Mn;Kn;AdC;Bw;Ab

TEXT ·Fn202(SB), $128-28
Ah;Ag;Aj;Av;Bx;Cf;Up;ADD	$68, R1, R5;Al;Eu;Zc;Sa;AbK;Al;Hj;AfT;ADD	$20, R1, R8;Ax;Afu;Yg;AmB;Bg;Aqo;MOVW	(R4)(R10), R11;SUB	R11, R9, R9;MOVW	(R4)(R6), R12;Aau;CSEL	LO, R7, R9, R9;CBZW	R9, a0;Ed;Ef;Agv;Xq;AjP;Akg;Ai;Am;Bm;Gj;Hg;Id;AkO;Em;ADD	R6, R7, R12;MOVW	R12, (R5)(R4);Fc;Ar2;SUB	R7, R8, R7;Yx;Aa;Ac;An;Bf;Dc;Sb;Nc;Jt;AjF;a0:;Ab9;CSEL	HI, R7, R3, R7;Kg;Nw;Xq;Qh;Ai;Am;Bm;Gj;Hg;Id;AkO;Fq;ADD	R6, R7, R12;MOVW	R12, (R5)(R4);Fn;AkO;Al8;Qx;Ac;Bf;Dc;Jt;AjF;a1:;MOVWU	R12, R2;MOVB	ZR, (R4)(R2);Aha;Ar;Pe;MOVW	R1, (R4)(R10);MOVW	R1, (R4)(R8);Aq;Bw;Ab

TEXT ·Fn203(SB), $144-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Db;Ef;Bq;Af;Ad;Ae;Ac;An;Fr;Ea;Aa;a0:;Fh;AqO;Nr;AdI;Zi;Yy;AgL;Ao;MOVW	R4, (R6)(R7);Af6;SUB	$128, R4, R7;Gs;Gr;SUB	$2, R4, R8;SUB	$12, R4, R9;Aw;SUB	$8, R4, R10;Bg;SUB	$64, R4, R11;Br;AcG;SUB	$96, R4, R11;Br;AjM;SUB	$60, R4, R11;Br;AjL;SUB	$12, R4, R11;AsZ;SUB	$88, R4, R11;Br;Aqr;Ba;Ate;Iz;Afn;Wq;CSET	NE, R4;CSEL	NE, R1, R8, R5;Qv;MOVW	R5, (R6)(R9);SUB	R4, R2, R4;MOVW	R4, (R6)(R10);Fx;Bi;Apn;Ai;Am;Bm;Tl;Adk;Bb;Ue;Ao4;Ae5;AaD;Qx;Nd;MOVD	$82, R6;Qx;Hg;Nv;Qx;Fn;Ado;Qx;Gg;Aa;Ap;Qp;AtL;MOVW	l3+20(FP), R3;Ai;Am;Bm;Aai;Fb;Mn;Kn;AdC;Bw;Ab

TEXT ·Fn204(SB), $96-20
Ah;Ag;Aj;Av;Dj;Jh;Bq;Af;Ad;Ae;Ac;An;Ea;Aa;a0:;Fh;Xv;Fz;Bn;a1:;Kp;a2:;Gs;Dh;Au1;Bq;Af;Ad;Ae;Ac;An;Md;Em;Ea;Aa;a3:;ADD	R1, R7, R8;Ax;MOVBU	(R6)(R8), R8;CBNZW	R8, a1;Dh;Cm;Qh;Jv;Di;Ai;Am;Hf;AbR;Fb;Abh;CMPW	R5, R0;CSETM	NE, R0;Ay;Ab

TEXT ·Fn205(SB), $96-20
Ah;Ag;Aj;Av;Bh;De;Db;Ef;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;Jf;Po;Gr;SUB	$1, R6, R7;Ao;MOVB	R2, (R5)(R7);AbG;Ax;Sk;CBNZW	R9, a3;ADD	$60, R1, R9;Aw;Af0;SUB	$1, R10, R11;ORR	R11, R10, R10;MOVW	R10, (R5)(R9);Ny;Af0;TBNZ	$3, R10, a1;Ag6;Aw;MOVD	ZR, (R5)(R9);ADD	$40, R1, R9;Aw;Gh;AmB;Bg;AlH;Amx;Bg;AlH;Am2;Bg;Ig;Anj;MOVW	R9, (R5)(R8);Iv;Bn;a1:;ORR	$32, R10, R10;MOVW	R10, (R5)(R9);Xa;a2:;CBNZW	R3, a7;Sk;a3:;ADD	$20, R1, R8;Ax;AkR;CMPW	R10, R9;Hu;ADD	$64, R1, R9;Aw;Gh;MOVBU	R2, R11;Tu;Hv;a4:;AmL;Ax;Abb;Ba;Ap;AiB;CMP	R8, R5;Jk;Eh;Dg;Aki;Dz;Hw;Sr;Xx;La;SUB	$1, R6, R2;Uc;Kv;Es;Hh;CMPW	$1, R0;Gw;Ca;Kb;Dc;Aph;Da;a5:;MOVD	32(R4), R1;Afd;MOVBU	(R1)(R2), R11;Ca;Kb;Dc;Da;a6:;ADD	$1, R10, R1;MOVW	R1, (R5)(R8);MOVWU	R10, R1;MOVB	R2, (R5)(R1);Da;a7:;Aph;a8:;Iw;Ap;MOVD	R11, R0;Ay;Ab;a9:;Ca;Bq;Au;At;aa:;As;Ct

TEXT ·Fn206(SB), $64-20
Ah;Ag;Aj;Av;Cl;Dv;Ed;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;MOVBU	R1, R5;ADD	$64, R2, R6;Ak;Aa9;CMPW	R6, R5;Gv;ADD	$20, R2, R6;Ak;Pg;ADD	$16, R2, R8;Ax;AkK;Pv;Jc;a1:;Bl;Az;Cy;Lh;Ai;Am;AnZ;Bv;Ay;Ab;a2:;ADD	$1, R7, R2;MOVW	R2, (R4)(R6);MOVWU	R7, R2;MOVB	R1, (R4)(R2);Az;Ie;Ay;Ab

TEXT ·Fn207(SB), $96-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Af6;Ate;SUB	$16, R4, R4;Atf;Qt;Bl;Az;Od;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Jy;Ki;Gc;Ss;Be;Bn;a1:;Re;Ak;Ss;Ad4;Abz;AaW;Tb;a2:;CBZW	R7, a3;CBNZW	R0, a3;Nv;AgF;Yw;AvI;AkH;MOVW	64(R3), R7;Gs;Zi;MOVW	R8, 64(R3);AgL;Ao;Qw;Iz;Hi;Aq;MOVD	$1782661, R2;Me;Ai;Am;Bm;Aai;Fb;Yo;Kn;AdC;AhC;Cp;a3:;Qr;MOVW	R1, 64(R3);Km;Ay;Ab;a4:;Cp

TEXT ·Fn208(SB), $112-20
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Pj;SUB	$16, R5, R3;UMULL	R2, R1, R6;Ld;Pl;LSR	$32, R6, R8;Aeu;Jy;MOVD	$48, R8;MOVW	R8, (R7)(R6);Eo;Cp;a1:;Qv;MOVW	R3, 84(RSP);Qf;Zf;Dp;Dm;Ai;Dd;Kx;Bv;Ce;Do;Eq;CBZW	R0, a2;Alj;Uo;Hq;Er;Da;a2:;Be;a3:;Ac;An;Nt;AjW;Fv;Aa;Af9;a4:;CBZW	R1, a5;CBNZW	R6, a5;MOVWU	R3, R5;MULW	R1, R2, R6;MOVW	R6, (R7)(R5);MOVD	·_consts+144(SB), R5;MOVW	(R7)(R5), R1;Pj;Alu;Ad1;Iw;SUB	$4, R5, R5;Al;MOVW	R3, (R7)(R5);Ba;Ap;MOVD	$1782661, R2;Ai;Am;Bm;Aai;Fb;Mn;Kn;AdC;AhC;Cu;a5:;Qu;Ap;It;Ay;Ab;a6:;Cu;a7:;ADD	R0, R5, R7;Ao;MOVB	ZR, (R3)(R7);Lp;Hp;a8:;Oa;AuS;Alv;Cj;Af;Ad;Ae;Ce;Ju;Adn;Er;By;Adm;a9:;CMPW	R6, R5;Il;Hp;Cs

TEXT ·Fn209(SB), $144-20
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Pj;MOVW	R5, 92(RSP);SUB	$16, R5, R3;MOVW	R3, 84(RSP);Fh;Pl;CBZW	R2, a6;CBZW	R1, a5;Aus;Ao;ApK;MOVW	R7, R8;Aep;Xc;LSL	R8, R9, R8;MOVW	R8, R9;MOVD	R9, 120(RSP);MOVW	R2, R10;ADD	R9, R10, R10;Aed;LSR	$5, R7, R12;MOVD	R12, 112(RSP);MOVW	R12, R13;ADD	R9, R13, R13;Aqw;AmS;SUB	R8, R1, R15;MOVW	R15, 72(RSP);Aic;MOVD	$-1, R16;CSEL	LO, R16, R11, R11;Aip;CSEL	HI, R11, R8, R11;CMPW	R14, R8;CSEL	LO, R14, R8, R8;Aoh;Rm;MOVD	$65539, R14;ADD	R8, R14, R8;Avc;Zh;Aho;UBFX	$16, R11, $16, R11;AlW;Ab1;Zm;MOVD	$64, R14;SUB	R8, R14, R8;Ax;AeW;LSL	R8, R16, R8;CLZW	R11, R11;ADD	$32, R11, R11;SUB	R11, R14, R11;Br;LSL	R11, R16, R11;Aip;Hu;Bn;a1:;AlW;CLZW	R11, R11;CBZW	R11, a2;Zh;ADD	$32, R11, R11;MOVD	$64, R14;SUB	R11, R14, R11;Br;AeW;LSL	R11, R16, R11;Ab1;Zm;SUB	R8, R14, R8;Ax;LSL	R8, R16, R8;Aip;Hu;a2:;Uw;En;Az;Afg;Afr;Ai;Am;Fg;Bv;Bk;Ci;Co;Wk;So;Ajl;Of;AaV;AtI;Aji;Oq;Air;CBZW	R8, ab;Uq;AdL;Hr;AtF;Ez;a3:;Jy;Ki;Gc;Be;Cv;a4:;MOVW	R15, R8;ADD	R9, R8, R8;Dw;a5:;En;Az;Cy;Ai;Dd;Kx;Bv;Ce;Ip;Ma;Fo;Cv;a6:;Zf;Dp;Ai;Dd;Tm;Aa;Cf;Dj;Cb;Be;a7:;Ek;CBZW	R1, a8;AhF;Nv;AdS;MOVW	R1, (R4)(R7);AvI;AkH;MOVW	64(R3), R7;Ats;Zi;MOVW	R8, 64(R3);AgL;Ao;Qw;Iz;Hi;Aq;MOVD	$1782618, R2;Me;Ai;Am;Bm;Aai;Fb;Adq;Kn;AdC;AhC;Dn;a8:;Abj;MOVW	R1, 64(R3);Km;Ay;Ab;a9:;Dn;aa:;SUB	$8, R8, R9;Aw;AnR;AtZ;ORR	R10<<5, R7, R7;MOVD	R7, (R6)(R9);Cb;AaY;Is;Hc;Cv;ab:;Iz;Hi;Aq;Qo;ApO;Ju;Ai;Am;Bm;Eb;Aa;Fh;Bh;An;Af9;AsH;Nf;Xh;Dw;ac:;Xu;Ej;ad:;Mq;TBZ	$63, R1, ae;Abr;Aq;Af;Ad;Ae;Bk;AaH;Rv;AtI;Qq;Ve;AtF;By;ae:;Ahm;Al;Hz;Ael;Br;AeP;Ad8;Aat;BHI	ac;Ej;Dt

TEXT ·Fn21(SB), $64-20
Ah;Ag;Aj;Dx;Ze;MOVD	·_consts+32(SB), R4;CLZW	R3, R3;AmM;Apw;AuH;ADD	R3<<2, R4, R4;Bb;Bj;Xb;LSL	R3, R5, R1;MOVW	(R2)(R4), R3;CBNZW	R3, a0;Ai;Dd;An2;Bv;AoN;Wo;CSEL	NE, R2, ZR, R0;Ay;Ab;a0:;ADD	R1<<16, R3, R1;AlZ;Ar;Aa3;MOVW	R1, (R2)(R4);Aq;Ay;Ab

TEXT ·Fn211(SB), $128-20
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Ef;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Rc;Ao;Ml;Np;Aeu;Ny;Gh;LSL	$3, R8, R10;Ank;ADD	R9, R10, R9;SUB	$4, R9, R10;Bg;Ac6;Aoz;Oj;a1:;At2;Gh;Aim;Th;AlP;Zp;Bj;ADD	$4, R2, R11;Br;ADD	$1, R8, R12;ADD	$8, R1, R13;Ck;ArW;MOVW	(R5)(R10), R1;Xg;MOVD	(R5)(R11), R11;Aaq;Ks;Sr;Aj7;AdM;AjK;AcK;MOVD	R11, 80(RSP);MOVD	R13, 96(RSP);Anp;Aaq;CSINC	HI, R14, R8, R8;CMPW	$8, R8;ApC;CSEL	HI, R8, R12, R8;Agt;LSL	$3, R8, R12;ADD	R12<<1, R12, R2;CBNZW	R1, a2;Ard;AkM;Ba;Ap;AiA;Ah0;Jk;Eh;Dg;Mg;To;Hw;Bs;Cy;Bp;Ce;Do;Eq;Cs;a2:;AvO;AkM;Ba;Ap;AiA;Ah0;Ok;Eh;Dg;Afx;Dz;Il;Bs;Bp;Bk;Ci;Co;Ee;Cz;Dc;a3:;Fc;Fq;AdH;Lz;MOVW	(R3)(R6), R8;ADD	$1, R8, R12;Xw;Abg;Act;MOVD	80(RSP), R11;Ey;By;Cj;Uk;Kb;a4:;MOVW	R12, (R5)(R7);MOVW	R1, (R5)(R10);LSL	$3, R8, R2;Zu;ADD	R1, R2, R1;ADD	$16, R1, R2;Bd;MOVW	R6, (R5)(R2);ADD	$20, R1, R2;Bd;MOVW	R9, (R5)(R2);Aeg;Bd;MOVD	R3, (R5)(R2);Ar;MOVD	R11, (R5)(R1);a5:;Ap;Ab;a6:;MOVWU	R3, R1;Mk;MOVW	R1, (R5)(R10);ADD	$4, R3, R1;Ar;MOVD	(R5)(R1), R1;SUB	$16, R9, R2;Bd;MOVD	R1, (R5)(R2);Ap;Ab;a7:;Ca;Bq;Au;At;a8:;As;a9:;Ca;Au;At;aa:;As;Ct

TEXT ·Fn212(SB), $16-16
Ah;Ag;Aj;Av;Jq;ADD	$20, R1, R3;Bj;Akt;Ag8;Al;MOVW	(R0)(R5), R6;Rq;Om;Kc;Yb;Rq;Ri;MOVW	R6, (R0)(R3);Ams;Bj;MOVD	(R0)(R3), R3;Kr;Bb;MOVD	R3, (R0)(R4);Cs;a0:;CMNW	$1, R4;Jj;Zr;Ao;MOVW	(R0)(R7), R8;SUB	R6, R4, R4;ADD	R8, R4, R4;MOVW	R4, (R0)(R3);Vq;Ak;AbN;Ax;MOVW	(R0)(R8), R9;ADD	$20, R2, R10;Bg;MOVW	(R0)(R10), R10;Yb;Tt;Tg;ADD	$28, R2, R11;Br;MOVW	(R0)(R11), R11;SUB	R10, R9, R9;ADD	R11, R9, R9;Bn;a1:;ADD	$32, R2, R10;Bg;MOVW	(R0)(R10), R10;ADD	$24, R2, R11;Br;MOVW	(R0)(R11), R11;SUB	R11, R6, R11;ADD	$28, R2, R12;Bt;MOVW	(R0)(R12), R9;CMPW	R11, R6;CSEL	HS, R11, ZR, R11;ADD	R11, R10, R6;a2:;Ak;Aw;ORR	R6<<32, R9, R6;MOVD	R6, (R0)(R8);MOVW	(R0)(R7), R6;Rq;BLS	a3;AeV;MOVD	R4, (R0)(R8);AaD;MOVW	R6, (R0)(R3);a3:;ADD	$16, R1, R3;Bj;Akt;Ya;Ha;BLS	a4;Nz;Ya;Ha;Ps;MOVW	R5, (R0)(R3);AbE;Bd;Acq;Ar;AcH;Cv;a4:;Zq;Ak;MOVW	(R0)(R6), R7;AuI;AnC;MOVW	R4, (R0)(R3);Oe;Al;Ar;MOVW	(R0)(R1), R7;ADD	$20, R2, R8;Ax;Ary;Ya;Pv;Oi;ADD	$28, R2, R2;Bd;Sf;SUB	R8, R7, R7;ADD	R2, R7, R2;Cu;a5:;ADD	$32, R2, R7;Ao;Aku;ADD	$24, R2, R8;Ax;Ary;SUB	R8, R5, R8;ADD	$28, R2, R9;Aw;MOVW	(R0)(R9), R2;CMPW	R8, R5;CSEL	HS, R8, ZR, R8;ADD	R8, R7, R5;a6:;Al;Bd;ORR	R5<<32, R2, R2;AcH;MOVW	(R0)(R6), R2;Aik;BHI	a8;a7:;Ab;a8:;MOVD	$-1, R2;AcH;Ua;MOVW	R1, (R0)(R3);Ab

TEXT ·Fn213(SB), $96-20
Ah;Ag;Aj;Av;Bz;Qz;Du;CBNZW	R4, a0;AiZ;Cp;a0:;TBZ	$0, R4, a1;AiZ;Cp;a1:;ADD	$44, R4, R5;Al;Tz;TBNZ	$6, R5, a2;AiZ;Cp;a2:;ADD	$36, R4, R5;Al;Fa;CBZW	R5, a3;AiZ;Cp;a3:;ADD	$48, R4, R4;a4:;Bd;Pc;CBNZW	R2, a5;Xd;Dn;a5:;TBZ	$0, R2, a6;Xd;Dn;a6:;ADD	$44, R2, R5;Al;Tz;TBNZ	$6, R5, a7;Xd;Dn;a7:;ADD	$36, R2, R5;Al;Fa;CBZW	R5, a8;Xd;Dn;a8:;ADD	$48, R2, R2;a9:;ADD	$24, R4, R5;Al;ADD	$24, R2, R6;Ak;Yd;Fa;CMPW	$25, R6;Jk;Ts;Zx;Fj;aa:;Ts;Jd;AgE;Ix;ArI;MOVW	(R3)(R7), R2;ab:;Ed;Xs;Dj;Fs;ac:;Be;Ay;Ab;ad:;Vp;Zl;Eg;Ej;ae:;Mq;AuT;AdD;Abo;Sq;Af;Ad;Ae;Adi;Xo;Yo;Ym;By;Aa;af:;CBZW	R6, ag;Nz;Tz;MOVWU	R4, R7;AaC;SUB	R5, R7, R5;CBZW	R5, ad;Hb;ag:;Hq;ah:;AaP;CMPW	$0, R5;Acc;Ay;Ab

TEXT ·Fn214(SB), $112-16
Ah;Ag;Aj;Av;Bz;Zb;MOVBU	(R3)(R4), R5;Dk;TBNZ	$0, R5, a0;Et;ADD	$44, R5, R7;Ao;AaC;TBZ	$6, R7, a0;AmO;Ao;Ye;Kg;Ed;Db;Uo;Afn;Ji;Bd;AqK;MOVW	(R3)(R2), R8;Cs;a0:;Ar;Afy;Dy;Ab;a1:;MOVD	(R3)(R4), R2;Ar;MOVD	R2, (R3)(R1);Dy;Ab;a2:;AcF;a3:;AlB;AdI;Qv;Eg;Au2;Dm;Af;Ad;Ae;Ac;Afd;Ju;Gg;Nt;Ns;Yk;Fv;Aa;a4:;SUB	$8, R5, R9;AcP;Cu;a5:;SUB	$8, R9, R9;a6:;Eg;Au4;Alz;Agv;Dm;Af;Ad;Ae;Ac;Afd;Ju;Gg;Nt;Asr;Yk;Asx;MOVW	68(RSP), R10;Fv;Aa;a7:;AlT;AkA;TBNZ	$0, R11, a8;ADD	$44, R11, R12;Bt;MOVBU	(R3)(R12), R12;TBNZ	$6, R12, a9;a8:;Ih;CBNZW	R7, a5;Dw;a9:;ADD	$4, R9, R5;Al;ADD	$36, R11, R9;Aw;AkC;MOVW	R11, (R3)(R4);MOVW	(R3)(R9), R7;AcP;Aqt;aa:;An4;MOVW	R8, (R3)(R2);Cn

TEXT ·Fn215(SB), $96-24
Ah;Ag;Aj;Av;Bx;Hs;Dj;Fh;MOVD	$65534, R7;Ab9;Tg;AmF;Ao;Ph;Ain;Wf;ADD	$44, R1, R8;Ax;Pi;ADD	$48, R1, R9;Aw;Sm;SUB	R7, R2, R2;ADD	R2<<2, R9, R2;Bd;Ac9;ADD	R2<<1, R8, R2;Ix;MOVHU	(R6)(R7), R7;CBZW	R7, a4;Ed;Db;Fi;Yv;Xv;AdI;ADD	$2, R2, R2;Je;Ch;a0:;Ahc;Ao;Ph;AmQ;Ax;Pi;MULW	R2, R8, R2;ADD	R2<<1, R7, R2;ADD	R3<<1, R2, R2;Bd;MOVHU	(R6)(R2), R2;Cs;a1:;Ahj;Ar;MOVB	ZR, (R6)(R1);ADD	$4, R4, R1;Ar;MOVW	ZR, (R6)(R1);Cg;a2:;At4;MOVW	R1, (R6)(R2);Cm;Ab;a3:;Am6;Bj;Abc;ADD	R2<<3, R3, R2;AgD;MOVBU	(R6)(R3), R3;ADD	$4, R4, R7;Ao;MOVW	R3, (R6)(R7);Amf;Bj;MOVBU	(R6)(R3), R3;ADD	$8, R4, R7;Ao;MOVB	R3, (R6)(R7);ADD	$8, R2, R1;Bn;a4:;Bi;Cs;a5:;AlB;Mo;Dh;TBZ	$63, R5, a6;Bq;Af;Ad;Ae;Ac;Lm;Bf;Fr;Md;Ns;Yk;Ea;Aa;a6:;ADD	$2, R2, R9;Aw;MOVHU	(R6)(R9), R9;Aa0;CBZW	R10, a7;AsW;Awb;MOVW	R9, 56(RSP);Nn;Dn;a7:;Ji;a8:;Kq;Oq;Kd;Cp;a9:;Dh;TBZ	$63, R5, aa;Alm;Bq;Af;Ad;Ae;Ac;Lm;Bf;Fr;Md;Ns;Yk;MOVW	56(RSP), R9;MOVW	60(RSP), R10;Ak5;Ea;Aa;aa:;ADD	R2, R11, R12;ADD	$4, R12, R12;Bt;Av3;CMPW	R12, R3;Zx;ADD	$2, R11, R11;CMPW	R11, R9;Hw;ADD	R10<<1, R2, R9;ADD	$4, R9, R2;Da;ab:;AgD;MOVHU	(R6)(R3), R2;Cs

TEXT ·Fn216(SB), $96-28
Ah;Ag;Aj;Av;Bx;Cf;Fe;Eu;Dk;CMPW	$15, R5;Ms;ADD	$88, R1, R5;Al;Eu;ADD	R2, R2, R2;Zu;Ahx;Ji;Bd;MOVHU	(R4)(R2), R2;CBZW	R2, a1;ADD	$144, R1, R5;Al;Xz;Aak;Ed;Fi;Gm;MULW	R2, R5, R2;ADD	$140, R1, R7;Ao;Si;ADD	R2<<1, R7, R7;Amg;Ahx;Mo;Ch;a0:;Cg;Cs;a1:;Cg;Cs;a2:;Cg;a3:;Dy;Dl;Bw;Ab;a4:;ADD	$2, R7, R7;Kq;Kl;a5:;Zg;AuP;AdK;Nw;Af;Ad;Ae;Lm;Bf;Ds;Fq;Ka;By;Aa;a6:;MOVWU	R7, R5;Xz;CMPW	R5, R3;Ais;Og;CBZW	R5, a7;CMPW	R2, R8;BLO	a4;Lf;Dm;Xr;Cs;a7:;Lf;Dm;Xr;Cs;a8:;Lf;Dm;Xr;Cs

TEXT ·Fn218(SB), $112-28
Ah;Ag;Aj;Av;Bx;Hs;Dj;Fh;Oz;CBZW	R4, a9;MOVD	$1804801, R7;Ain;Gw;Ng;Be;Cn;a0:;Vo;a1:;Dh;TBZ	$63, R5, a2;MOVW	R0, 92(RSP);Mf;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Fc;MOVD	m+0(FP), R7;Ea;MOVW	92(RSP), R0;a2:;ADD	R2, R0, R8;Ax;MOVBU	(R6)(R8), R8;MOVD	·_consts+168(SB), R9;ADD	R9, R0, R9;Aw;MOVBU	(R6)(R9), R9;Aca;Ge;CBZW	R8, a3;Ws;Lr;Iu;Cv;a3:;Iu;Cv;a4:;Ws;BHI	a6;Mf;a5:;Iu;Da;a6:;Aca;MOVD	$-1, R8;Xc;CSEL	HI, R8, R9, R10;a7:;Mf;a8:;CBZW	R10, aa;a9:;Rf;Ao;Ph;AmQ;Ax;Pi;AnH;MOVHU	R7, R7;AhO;AlA;AaO;Be;MOVD	$2, R9;Iu;Nn;Fs;aa:;MOVD	$65535, R1;ab:;Cm;Dl;Bw;Ab;ac:;Cg;Dt;ad:;ADD	$3, R9, R9;ADD	$4, R0, R0;ADD	$2, R10, R10;ae:;Adv;Alj;Abr;AsZ;Dh;TBZ	$63, R5, af;AaY;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Fc;Ast;MOVD	m+0(FP), R8;Ve;Yn;AsB;Ea;Adm;af:;MOVHU	R11, R12;Ae3;CMPW	R13, R12;BEQ	ap;ADD	$72, R1, R12;Bt;Sl;ADD	R12, R9, R12;SUB	$2, R12, R13;Ck;MOVBU	(R6)(R13), R13;AtX;AvD;ORR	R14, R13, R13;TBZ	$0, R13, ap;AbA;Bt;Apc;CMPW	R12, R4;Rn;ADD	$56, R1, R12;Bt;Sl;ADD	R12, R0, R12;Bt;Sl;CMPW	R12, R2;BEQ	al;MOVW	R12, 68(RSP);MOVD	R0, R13;Be;Hb;ag:;Vo;ah:;Dh;TBZ	$63, R5, ai;AsO;AaY;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Fc;Ast;MOVD	m+0(FP), R8;Ve;Yn;AsB;MOVW	68(RSP), R12;MOVW	76(RSP), R13;Ea;Alc;ai:;ADD	R12, R0, R14;Cq;AvD;ADD	R2, R0, R15;Df;MOVBU	(R6)(R15), R15;Aie;Aaf;CBZW	R14, aj;Ws;BHI	ag;AcZ;JMP	an;aj:;AcZ;JMP	an;ak:;Ws;BHI	am;Aqy;al:;AcZ;JMP	ao;am:;Aie;Api;Apj;CSEL	HI, R14, R15, R16;an:;Aqy;ao:;CBNZW	R16, ap;ADD	R12, R3, R12;Bt;Apc;CBZW	R12, aq;ap:;ADD	$1, R11, R11;MOVHU	R11, R12;AeJ;BLO	ad;AaY;Fj;aq:;ADD	$76, R1, R2;Bd;Ac9;ADD	R2, R10, R2;Bd;MOVHU	(R6)(R2), R1;AaY;Dt

TEXT ·Fn219(SB), $96-28
Ah;Ag;Aj;Av;Bx;Cf;ADD	$32, R1, R5;Al;Xz;Dk;Aak;Ed;Ef;Fi;Gm;Ath;ADD	$60, R1, R7;Ao;Si;Atp;Ud;Fl;Cs;a0:;Cg;a1:;Dy;MOVHU	R1, R0;Bw;Ab;a2:;Lj;a3:;Agt;Eg;Au2;MOVW	R1, 60(RSP);Dm;Af;Ad;Ae;MOVW	60(RSP), R1;An;Bf;Ds;Adg;Af4;Nu;Fv;Aa;a4:;ADD	R1<<2, R7, R9;Aw;Mj;CMPW	R9, R2;BEQ	aa;AdM;Iu;Cu;a5:;Sz;Kl;a6:;Zg;AuQ;AsX;Af;Ad;Ae;An;Bf;Ds;Adg;Af4;Nu;Abg;Ak7;By;Aa;a7:;ADD	R2, R10, R6;Ak;Ach;AnI;Br;AeR;Aoz;Hw;CBZW	R6, a8;Hx;BHI	a5;Nn;Fj;a8:;Nn;Fj;a9:;Hx;BHI	ab;Kl;aa:;Nn;Ez;ab:;Aoz;AaD;Nb;CSEL	HI, R6, R10, R11;ac:;Kl;ad:;ADD	$1, R11, R10;CBZW	R10, ah;Aoa;Lw;ADD	R9, R3, R9;Aw;MOVBU	(R4)(R9), R9;CBZW	R9, af;ae:;Kq;MOVHU	R8, R9;CMPW	R5, R9;Wi;Mx;af:;Fy;Cn;ag:;Cg;Cn;ah:;Cg;Cn

TEXT ·Fn22(SB), $16-12
Ah;Ag;Aj;Pz;AbT;Jq;Aur;Bd;Acq;MOVW	R2, R3;AnQ;Ou;LSL	R3, R4, R3;MOVW	R3, R4;LSR	$5, R2, R2;Alp;ADD	R2, R4, R2;Ji;SUB	R3, R1, R1;Mw;Wf;Ee;a0:;SUB	$1, R2, R3;CLZW	R3, R3;AmM;Apv;SUB	R3, R4, R4;Apw;AuH;Aoc;Wg;MOVD	$65539, R3;Anu;Avb;Ht;AfF;Aev;Ag2;SUB	R2, R5, R2;Any;Bj;Pb;Zb;Xb;LSL	R4, R5, R4;ADD	R4<<16, R1, R4;Ad2;Bb;MOVW	R3, (R0)(R4);AfF;ADD	R2<<2, R3, R2;Bd;Age;Bn;a1:;Akm;Ahw;Bd;Sf;MOVW	R3, R3;Xb;LSL	R3, R5, R3;ADD	R3, R1, R3;Auo;Bj;As4;Akm;Ahw;Bd;Age;a2:;Ab

TEXT ·Fn220(SB), $144-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Afm;Cf;Uq;Pj;Qv;SUB	$16, R5, R5;MOVW	R5, 100(RSP);Qu;ADD	$28, R1, R5;Al;MOVD	$83, R6;Pm;AmD;Al;MOVD	$84, R6;Pm;Amy;Al;MOVD	$85, R6;Pm;AgT;Al;MOVD	$86, R6;Pm;Hn;Al;MOVD	$87, R6;Pm;Td;Al;MOVD	$88, R6;Pm;Fe;MOVD	R5, 120(RSP);Akk;AgX;Agh;Bi;MOVD	$1124, R3;Ai;Am;Bm;Tl;MOVD	·_consts+160(SB), R4;Ue;AfY;Ow;Dh;Aa;Cm;Hy;Mu;Kt;ADD	R4<<4, R5, R3;Bu;AcW;Ei;Jd;Bs;Cg;MOVD	$24, R2;Bp;Bk;Ci;Gt;ADD	$68, R5, R6;Ak;ADD	$16, R0, R7;Ao;ADD	$8, R0, R8;Ax;MOVWU	R0, R9;ADD	$100, R5, R10;Bg;ADD	$40, R5, R11;Br;MOVW	72(RSP), R12;SUB	$8, R12, R13;Ck;MOVW	100(RSP), R14;Cq;ADD	$32, R5, R15;Df;MOVD	168(R3), R16;AsK;MOVD	·_consts+176(SB), R17;MOVD	(R4)(R17), R17;MOVD	R17, (R4)(R7);MOVD	·_consts+184(SB), R7;ApH;MOVD	R7, (R4)(R8);MOVD	·_consts+192(SB), R7;ApH;MOVD	R7, (R4)(R9);Kh;Ato;MOVW	(R4)(R11), R7;MOVW	R7, (R4)(R13);MOVD	(R4)(R15), R7;MOVD	R7, (R4)(R14);MOVW	(R4)(R14), R7;MOVW	(R4)(R15), R8;Pv;Gv;ADD	$124, R5, R2;Bd;Agz;ADD	$128, R5, R2;Bd;MOVB	ZR, (R4)(R2);a1:;MOVW	(R4)(R13), R2;MOVW	R2, (R4)(R11);MOVD	(R4)(R14), R2;Yr;Ao;Afj;MOVW	(R4)(R6), R2;MOVW	(R4)(R10), R6;Wn;Uq;MOVD	R15, 112(RSP);Mo;MOVW	R6, 88(RSP);Si;Atr;Je;Cj;Ch;a2:;ADD	$104, R5, R0;Mp;MOVW	R6, (R4)(R0);LSL	$3, R6, R0;ADD	R0<<1, R0, R0;ADD	R2, R0, R0;SUB	$16, R0, R1;Ar;MOVD	(R4)(R1), R1;ADD	$72, R5, R2;Bd;Agz;SUB	$4, R0, R0;Mp;MOVW	(R4)(R0), R0;ADD	$36, R5, R2;Bd;MOVD	R1, (R4)(R2);MOVW	R0, (R4)(R15);ADD	$108, R5, R0;Mp;MOVD	ZR, (R4)(R0);Cr;a3:;MOVD	120(RSP), R1;Agy;ADD	$116, R5, R1;Ar;AsJ;MOVW	R12, 64(R3);MOVD	R16, 168(R3);Ab;a4:;AmH;Aff;a5:;SUB	$1, R16, R1;AuP;Yz;Ata;Aq;Af;Ad;Ae;Alg;Bk;AaH;Gt;MOVW	88(RSP), R6;Aga;Ln;MOVW	72(RSP), R12;MOVD	112(RSP), R15;By;Adm;a6:;ADD	$20, R2, R9;Aw;Mj;Aio;Ti;ADD	$16, R2, R10;Bg;Aa7;Tt;BLO	a8;a7:;Kq;CMPW	R8, R6;Ge;Fu;Aff;Bn;a8:;Ky;BLO	a9;MOVWU	R2, R0;MOVD	(R4)(R0), R0;ADD	$36, R5, R2;Bd;MOVD	R0, (R4)(R2);MOVW	R10, (R4)(R15);AcF;a9:;ADD	$104, R5, R0;Mp;MOVW	R8, (R4)(R0);ADD	$72, R5, R0;Mp;MOVW	(R4)(R0), R2;CBNZW	R2, aa;Be;Aff;Cs;aa:;ADD	$108, R5, R2;Bd;MOVW	(R4)(R2), R6;Wu;BLO	ab;ADD	$112, R5, R8;Ax;AkK;Ahy;Wu;Ol;Be;Aff;Cs;ab:;MOVW	ZR, (R4)(R0);Aq7;Be;Aff;Cs;ac:;Aq;Au;At;ad:;As;Ct

TEXT ·Fn221(SB), $112-20
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Po;Gr;SUB	$4, R6, R7;Ao;MOVW	R3, (R5)(R7);ADD	$96, R1, R7;Ao;Np;Aeu;Hj;Sq;Qg;Gm;ADD	$132, R1, R4;Alt;Jf;Agp;SUB	$128, R6, R1;Yt;Agg;SUB	$12, R6, R7;Ao;MOVW	R4, (R5)(R7);Al4;Bb;MOVD	$1023, R6;Qx;Bi;Apn;Ai;Am;Bm;Tl;Adk;Bb;Gl;Ao4;MOVW	64(RSP), R4;SUB	$64, R4, R6;Ak;Ack;Yx;SUB	$96, R4, R6;Ak;MOVD	$82, R7;Yx;SUB	$60, R4, R6;Ak;SUB	$12, R4, R7;Yx;SUB	$88, R4, R6;Ak;Ba;MOVW	R4, (R5)(R6);Ds;Ba;Aa;Ap;Qp;An;Bf;Ai;Am;Bm;Aai;Fb;Aa;Cf;Dj;Vd;Iw;Vh;ADD	$92, R6, R6;Ak;Ne;Si;Dh;MOVW	(R4)(R6), R1;Cm;Na;CMP	R5, R7;Ri;Aem;Dg;Aq5;Dz;Jc;La;Di;Adj;Kv;Es;Hh;Ca;Ym;Dc;a1:;Iw;Ap;Ab;a2:;Ca;Bq;Au;At;a3:;As;Ct

TEXT ·Fn222(SB), $16-20
Ah;Ag;Aj;Dx;Amm;Bj;AfJ;AgN;Ar;Aa3;Aij;Acc;Ay;Ab

TEXT ·Fn223(SB), $16-20
Ah;Ag;Aj;Dx;Amm;Bj;AfJ;ADD	$100, R1, R4;Bb;Arz;AeI;Lr;Be;Cn;a0:;AmK;Bb;Arz;ADD	$68, R1, R1;Ar;Aa3;LSL	$3, R3, R3;Anz;ADD	R3, R1, R1;Od;Ar;Aa3;CMPW	R4, R1;Acc;a1:;Ay;Ab

TEXT ·Fn224(SB), $160-20
Ah;Ag;Aj;Dj;Jh;Bq;Af;Ad;Ae;Ac;Ea;Aa;a0:;Fh;Nr;SUB	$32, R7, R3;Pl;ADD	$120, R1, R8;Ax;Xc;MOVB	R9, (R6)(R8);ADD	$128, R1, R8;Ax;MOVBU	(R6)(R8), R10;An4;ADD	$36, R1, R10;Bg;MOVW	(R6)(R10), R11;SUB	$8, R7, R12;Bt;ADD	$40, R1, R13;Ck;SUB	$12, R7, R14;Cq;SUB	$4, R7, R15;Df;SUB	$16, R7, R16;Dr;SUB	$24, R7, R17;Ff;SUB	$24, R7, R19;Hl;ADD	$32, R1, R20;Hm;MOVW	(R6)(R20), R21;MOVW	R11, (R6)(R12);MOVW	(R6)(R13), R11;SUB	R11, R21, R11;MOVW	R11, (R6)(R14);MOVW	ZR, (R6)(R15);MOVW	ZR, (R6)(R16);MOVD	(R6)(R14), R11;MOVD	R11, (R6)(R17);MOVW	(R6)(R19), R11;MOVW	(R6)(R20), R12;Tq;Gv;ADD	$124, R1, R11;Br;AtD;AiJ;a1:;Nw;MOVD	R20, 128(RSP);MOVW	R21, 80(RSP);ADD	$32, R1, R11;MOVW	(R6)(R16), R12;MOVW	R12, (R6)(R13);MOVD	(R6)(R19), R12;Br;MOVD	R12, (R6)(R11);ADD	$68, R1, R12;Bt;ADD	$100, R1, R13;Ck;Aqx;Sl;MOVW	(R6)(R13), R14;CBZW	R14, a3;AqP;MOVW	R3, 100(RSP);MOVD	R8, 112(RSP);AjK;Aln;MOVW	R14, 92(RSP);MOVW	(R6)(R11), R11;Adx;MOVD	ZR, R15;AaQ;Mx;a2:;ADD	$124, R1, R1;Ar;MOVW	(R6)(R1), R1;Gr;Cm;Dl;Ay;Ab;a3:;ADD	$104, R1, R11;Br;MOVW	R14, (R6)(R11);LSL	$3, R14, R11;AbO;ADD	R12, R11, R11;SUB	$16, R11, R12;Bt;MOVD	(R6)(R12), R12;ADD	$72, R1, R14;Cq;MOVW	ZR, (R6)(R14);SUB	$4, R11, R11;Br;MOVW	(R6)(R11), R11;MOVD	R12, (R6)(R10);MOVW	R11, (R6)(R20);ADD	$108, R1, R11;Br;MOVD	ZR, (R6)(R11);Di;a4:;MOVWU	R1, R11;AtD;ADD	$116, R1, R11;Br;MOVW	R2, (R6)(R11);ADD	$124, R1, R11;Br;AtD;MOVB	R9, (R6)(R8);MOVW	(R6)(R20), R2;Amn;Ax;As8;ADD	$80, R1, R8;Ax;Pi;ADD	$76, R1, R9;Aw;MOVD	(R6)(R10), R10;MOVWU	R3, R11;Dh;Sm;MOVD	R10, (R6)(R11);Cm;Hy;CMP	R6, R8;Lt;ADD	R8<<4, R5, R5;Ace;MOVD	Ty7(SB), R6;Lx;Lv;Acr;ADD	$112, R1, R4;Lj;AbQ;Kn;Xm;Ac;ADD	$72, R1, R7;Ao;ADD	$112, R1, R8;Ax;MOVD	168(R5), R9;MOVW	R0, (R6)(R7);Pi;CBZW	R8, a6;AgO;Bd;Ar6;Ae5;MOVW	(R6)(R4), R8;CMPW	R3, R8;Gw;Aj7;MOVD	R2, 104(RSP);SUB	$1, R9, R2;MOVD	R2, 168(R5);Ie;Ai;Dd;CALL ·Fn229(SB);Aa;Dx;Cl;Da;a5:;Ie;Fq;MOVD	R9, R5;Bn;a6:;MOVW	ZR, (R6)(R7);ApQ;Ac9;Amm;Bj;As7;Ie;Fq;MOVD	R9, R5;Bn;a7:;Ee;AcT;a8:;AdZ;AuS;MOVD	R2, 144(RSP);Af;Ad;Ae;MOVD	144(RSP), R2;By;Aa;a9:;Ajm;Yc;Adn;Ab8;Rj;Hg;MOVW	(R2)(R4), R6;Ajl;MOVW	(R2)(R7), R8;Ail;Zx;Lz;ArA;CBZW	R8, aa;Ze;Az;Ac;Bi;Ai;Am;CALL Fn228(SB);Aa;Bz;Hg;Et;Rv;AfM;AaL;Op;Il;Ac;Fq;AaS;Aka;Bn;aa:;Fq;Xr;Ej;Ac;Bn;ab:;Fq;Xr;Ej;Ac;Bn;ac:;Fq;Xr;Ej;Ac;Bn;ad:;Ie;Dm;Au;At;ae:;As;af:;ADD	$24, R12, R12;ag:;Dh;TBZ	$63, R5, ah;MOVW	R15, 84(RSP);Agk;Bq;Af;Ad;Ae;Ac;Lm;Af2;AaI;Fq;Aji;Xc;Act;Ale;Agd;MOVD	120(RSP), R13;MOVW	92(RSP), R14;MOVW	84(RSP), R15;MOVD	128(RSP), R20;MOVW	80(RSP), R21;Ea;Aa;ah:;ADD	$20, R12, R16;Dr;Af1;CMPW	R11, R16;BLS	ai;ADD	$16, R12, R17;Ff;MOVW	(R6)(R17), R17;Aig;BLO	aj;ai:;Ad6;AeG;Ku;MOVD	R2, R12;Cs;aj:;CMPW	R11, R17;BLO	ak;Bt;MOVD	(R6)(R12), R12;MOVD	R12, (R6)(R10);MOVW	R17, (R6)(R20);MOVD	R17, R11;ak:;ADD	$104, R1, R12;Bt;MOVW	R15, (R6)(R12);ADD	$72, R1, R12;Bt;MOVW	(R6)(R12), R14;CBNZW	R14, al;Bi;Cp;al:;ADD	$108, R1, R14;Cq;MOVW	(R6)(R14), R15;CMPW	R15, R11;BLO	am;ADD	$112, R1, R16;Dr;Af1;Ahr;CMPW	R15, R11;Aab;Bi;Cp;am:;MOVW	ZR, (R6)(R12);MOVD	ZR, (R6)(R14);Bi;Cp

TEXT ·Fn225(SB), $16-12
Ah;Ag;Aj;Jq;AgO;Bd;Sf;ADD	$100, R1, R3;Bj;Pb;Mw;Vx;AbV;ADD	$32, R1, R3;Bj;Pb;ADD	$68, R1, R4;Bb;Uz;AoT;Zu;Ahu;ADD	$16, R2, R4;Bb;Uz;AeI;Gv;a0:;ADD	$40, R1, R2;Bd;Sf;ADD	$64, R1, R3;Bj;As4;AbH;Bd;Acq;ADD	$56, R1, R1;Ar;AcH;Ab;a1:;SUB	$4, R2, R3;Bj;Pb;SUB	$16, R2, R2;Bd;Acq;ADD	$60, R1, R4;Bb;AqJ;ADD	$56, R1, R1;Ar;MOVW	R3, (R0)(R1);Ab

TEXT ·Fn226(SB), $112-16
Ah;Ag;Aj;Av;Dj;Jh;Bq;Af;Ad;Ae;Ac;An;Ea;Aa;a0:;Fh;Nr;SUB	$32, R7, R4;Qt;ADD	$72, R1, R8;Ax;Pi;CBZW	R8, a3;Gs;ADD	$96, R1, R8;Ax;AcR;MOVW	(R6)(R8), R9;Aer;AbZ;Ra;Pi;SUB	$16, R7, R9;Aw;MOVW	R8, (R6)(R9);ADD	$132, R1, R9;Abr;SUB	$32, R8, R8;SUB	$16, R7, R4;Nr;AdI;SUB	$16, R7, R10;All;AgL;Ao;MOVW	R4, (R6)(R7);Dh;Cm;ADD	$92, R1, R5;Al;Ni;CMPW	$95, R8;MOVD	$1813916, R5;MOVD	$1803971, R6;AoF;Lj;MOVD	$1024, R2;Ai;Am;Hf;CALL ·Fn201(SB);Fb;Aa;Bo;Dk;Ns;Gr;Nf;Qm;Eg;Jt;AkQ;Dy;Hy;Aey;Ps;ADD	R7<<4, R5, R4;Dg;Aq5;Dz;Hv;La;Di;Yp;Kv;Aa;Dj;Ac;An;Em;Bn;a1:;AbZ;Ko;Ph;MOVWU	R4, R8;MOVW	R7, (R6)(R8);ADD	$132, R1, R8;AlC;SUB	$32, R7, R7;Ass;Atw;SUB	$16, R9, R10;All;SUB	$4, R9, R9;Aw;MOVW	R4, (R6)(R9);Dh;Cm;ADD	$92, R1, R5;Al;Ni;CMPW	$95, R7;MOVD	$1813896, R5;MOVD	$1803953, R6;AoF;Fy;MOVD	$1024, R2;Ai;Am;Hf;CALL ·Fn201(SB);Fb;Aa;Bo;Dk;Fq;Gr;Nf;Qm;Eg;Jt;AkQ;Dy;Hy;Aey;Oi;ADD	R7<<4, R5, R4;Dg;Aq5;Dz;Ge;La;Di;Af9;Kv;Aa;Dj;Ac;An;Em;a2:;AbB;Az;Ai;Am;CALL Fn228(SB);Bk;Co;Aq;Em;a3:;Gr;Cm;Ab;a4:;Ca;Bq;Au;At;a5:;As;a6:;Ca;Bq;Au;At;a7:;As;Ct

TEXT ·Fn227(SB), $112-16
Ah;Ag;Aj;Av;Bz;Zb;Et;ADD	$32, R1, R6;Ak;AfM;AaL;Op;Vx;ADD	$124, R1, R5;Al;AdN;ADD	$128, R1, R5;Al;AiI;a0:;ADD	$32, R1, R5;Ahg;Bd;Pc;Ahc;Ao;MOVW	R2, (R3)(R7);MOVD	(R3)(R4), R2;AdR;MOVD	R2, (R3)(R4);ADD	$68, R1, R2;Bd;ADD	$100, R1, R5;Al;Pc;Fa;AbX;Ed;Db;Uo;Qf;Abn;Alv;Du;AdD;Fz;MOVD	R2, R9;Cp;a1:;ADD	$104, R1, R4;Bb;AdE;LSL	$3, R5, R4;Zv;ADD	R2, R4, R2;SUB	$16, R2, R4;Bb;MOVD	(R3)(R4), R4;ADD	$72, R1, R5;Al;AdN;SUB	$4, R2, R2;Bd;Pc;Zo;Al;MOVD	R4, (R3)(R5);MOVW	R2, (R3)(R6);ADD	$108, R1, R2;Bd;Aq6;Di;a2:;Qz;Agx;ADD	$116, R1, R1;Ar;Ady;AaX;Ab;a3:;AmH;a4:;Zh;TBZ	$63, R8, a5;Nw;Adz;Fy;Af;Ad;Ae;Ac;Pk;Ju;Yo;Adn;Er;Fq;Abg;AaO;Aa;a5:;ADD	$20, R2, R10;Bg;Akz;CMPW	R4, R10;BLS	a6;ADD	$16, R2, R11;Br;AkA;Aic;BLO	a7;a6:;Kp;Wv;Gx;Aa1;Cn;a7:;CMPW	R4, R11;BLO	a8;Bd;MOVD	(R3)(R2), R2;Zo;Al;MOVD	R2, (R3)(R5);MOVW	R11, (R3)(R6);MOVD	R11, R4;a8:;AgO;Bd;MOVW	R7, (R3)(R2);ADD	$72, R1, R2;Bd;MOVW	(R3)(R2), R5;CBNZW	R5, a9;Bi;Bn;a9:;ADD	$108, R1, R5;Al;ArJ;CMPW	R6, R4;BLO	aa;ADD	$112, R1, R7;Ao;Ye;ADD	R6, R7, R6;CMPW	R6, R4;Jk;Bi;Bn;aa:;MOVW	ZR, (R3)(R2);Afz;Bi;Bn

TEXT ·Fn229(SB), $128-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Jf;Po;Gr;ADD	$112, R1, R7;Ao;Np;ADD	$32, R1, R9;Aw;Af0;ADD	$108, R1, R11;Br;Yh;SUB	R12, R10, R13;CMPW	R13, R8;Oh;ADD	$72, R1, R14;Cq;ADD	R12, R8, R8;ADD	$84, R1, R12;Bt;Vb;MOVW	(R5)(R14), R15;SUB	R10, R8, R2;CMPW	$3, R12;Tg;LSL	$2, R12, R8;MOVD	$22107172, R10;ADD	R8, R10, R8;Bn;a1:;ADD	$88, R1, R8;a2:;Ax;Abb;Ba;Ap;AiB;CMP	R8, R5;Wd;Eh;Dg;MOVD	Ty4(SB), R8;CMP	R8, R4;Ku;AdG;Aj7;Akc;Aqr;MOVD	R14, 88(RSP);Mo;AaU;La;ADD	R15, R13, R5;Nh;Bq;Kv;Es;AaM;Vh;ADD	$116, R6, R7;Ao;AgF;MOVD	168(R4), R9;MOVW	R0, (R5)(R7);AkR;Ak8;CMPW	$3, R11;BLS	a3;Afs;Cv;a3:;CMNW	$1, R10;Hu;Afs;Cv;a4:;Act;MOVW	(R5)(R10), R2;AjG;MOVW	R2, (R5)(R10);ADD	$80, R6, R10;Bg;Ig;ADD	$76, R6, R11;Br;ADD	$36, R6, R12;Bt;MOVD	(R5)(R12), R12;Af7;SUB	$8, R13, R14;Cq;Vm;MOVW	(R5)(R11), R1;MOVD	R12, (R5)(R14);MOVD	R9, 168(R4);LDP	40(R4), (R5, R9);CMP	R9, R10;Lt;ADD	R10<<4, R5, R5;AoH;MOVD	Ty7(SB), R5;CMP	R5, R0;Lv;Sc;AcR;Acr;SUB	$8, R13, R3;ADD	$112, R6, R6;Ca;Hc;AbQ;Kn;Xm;AcA;Jt;AsL;Acu;MOVW	(R6)(R9), R2;CBZW	R2, a5;AtH;Cu;a5:;MOVW	ZR, (R6)(R8);AtH;ADD	$100, R3, R4;Bb;Ar7;ADD	$104, R3, R8;Ax;MOVW	R4, (R6)(R8);Be;a6:;Aui;MOVD	R4, 168(R5);LDP	40(R5), (R4, R6);Ry;Aey;Rj;Aem;Dg;MOVD	Ty4(SB), R1;To;Kf;La;By;Ie;Kv;Es;AaM;MOVD	168(R4), R9;Nc;MOVW	R0, (R5)(R6);Nf;MOVW	(R5)(R7), R10;a7:;CMNW	$1, R10;Ke;Cr;MOVW	R0, (R5)(R6);a8:;Ca;Adl;AcV;Dw;a9:;Vi;MOVW	ZR, (R5)(R2);ADD	$116, R1, R1;Ar;Di;As5;aa:;Iw;Ap;Ab;ab:;Ca;Au;At;ac:;As;ad:;Bq;Au;At;ae:;As;af:;Ca;Fy;Au;At;ag:;As;Ct

TEXT ·Fn23(SB), $144-20
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;CBZW	R2, ai;CBZW	R1, af;SUB	$8, R1, R3;Bj;Xg;MOVW	R3, R6;AND	$31, R6, R6;Kh;AiG;MOVW	R6, R8;MOVW	R2, R9;ADD	R8, R9, R9;Rd;LSR	$5, R3, R11;MOVW	R11, R12;ADD	R12, R8, R12;ADD	$4, R12, R12;SUB	R6, R1, R13;Tt;Api;CSEL	LO, R14, R10, R14;CMPW	R6, R14;CSEL	HI, R14, R6, R14;Aor;CSEL	LO, R12, R6, R15;CMPW	$32768, R15;Rm;MOVD	$65539, R16;Ahr;Ava;AdY;ADD	R16, R14, R14;Awl;AlX;Ab0;AbI;Ai4;SUB	R15, R16, R15;Df;Qb;LSL	R15, R17, R15;AhW;Ag1;SUB	R14, R16, R14;Cq;LSL	R14, R17, R14;AeG;Vz;Tt;Cs;a1:;AlX;AhW;Ag1;CMPW	$32, R14;Jc;Tt;Qb;Cs;a2:;AdY;Ai4;SUB	R14, R16, R14;Cq;Qb;LSL	R14, R17, R14;Ab0;AbI;SUB	R15, R16, R15;Df;LSL	R15, R17, R15;AeG;Vz;Tt;a3:;Ks;MOVD	$-1, R10;a4:;CMPW	R6, R10;BHI	a5;MOVD	R6, R10;a5:;Uo;Sr;MOVW	R13, 72(RSP);MOVW	R12, 84(RSP);SUB	$1, R10, R9;Aal;Zn;CMPW	$32, R9;Hv;Fz;Dt;a6:;AqV;AjM;MOVD	$61, R14;SUB	R9, R14, R14;Ae2;AuM;CMPW	$13, R14;Jk;MOVD	·_consts+8(SB), R10;Ave;Bg;Aw;AoX;ArV;CBNZW	R15, a9;MOVD	·_consts+24(SB), R10;Ave;Bg;ArV;TSTW	$65535, R15;Ik;ADD	R9, R15, R7;MOVW	R7, (R5)(R10);Fj;a7:;As1;AcU;Zf;Dp;Fx;Ai;Dd;AhD;Bv;Ce;Do;Eq;AhF;Cj;Ac;An;Kb;Xh;Ajf;Alb;Af7;Qb;Ey;Fz;Ju;Dt;a8:;MOVD	·_consts+24(SB), R6;Fd;ADD	R7<<2, R6, R6;Ak;Ne;ADD	R0, R7, R7;AdH;Ac;An;Kb;Xh;Ajf;Alb;Af7;Qb;Ey;Aqm;Aa;Ju;Fj;a9:;ADD	R9, R15, R7;AgL;Ao;Qm;MOVW	R7, (R5)(R10);Fj;aa:;Zf;Dp;Apz;ADD	R2, R10, R2;Awm;Ai;Dd;AhD;Bv;Ce;MOVD	32(R2), R5;Eq;Ac;An;Ju;Kb;Xh;Ajf;Alb;Af7;Qb;Ng;Aa;ab:;MOVD	R7, R15;ac:;CBZW	R15, ad;MOVW	R15, R7;AnH;CMPW	R11, R2;CSEL	LO, R2, R11, R8;Aor;CBZW	R8, al;Sc;AlB;Aj2;Hr;JMP	ao;ad:;Mh;Ae1;As5;Ap;Be;Ay;Ab;ae:;MOVW	R13, R1;ADD	R8, R1, R7;Or;af:;En;Az;ADD	$16, R2, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, ag;Mh;Ae1;Abl;Be;Hb;ag:;AbM;Ar;An;Au7;At9;AaR;Tb;ah:;Km;Ay;Ab;ai:;CBZW	R1, aj;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;aj:;Ap;Be;Ay;Ab;ak:;SUB	$8, R7, R1;Ar;AnQ;Bd;ORR	R2<<5, R3, R2;Afk;Ap;Mf;Ay;Ab;al:;BLO	am;Aj5;am:;SUB	$1, R12, R1;CLZW	R1, R1;AgX;MOVD	$61, R6;SUB	R1, R6, R6;MOVD	$64, R8;SUB	R1, R8, R1;CMPW	$13, R6;BLO	an;MOVD	$65539, R1;ADD	R1, R12, R1;UBFX	$16, R1, $16, R1;St;AvV;CLZW	R1, R1;AgX;SUB	R1, R8, R1;ADD	R1<<2, R6, R6;Ak;Ml;Ra;AoW;ADD	R8<<16, R13, R8;SUB	$4, R8, R8;Ax;MOVW	R6, (R5)(R8);AvV;ADD	R1<<2, R6, R1;Ar;MOVW	R13, (R5)(R1);Or;an:;MOVD	·_consts+8(SB), R8;ADD	R6<<2, R8, R8;Ax;Sj;MOVW	R1, R1;LSL	R1, R17, R1;ADD	R1, R13, R1;AlZ;Ar;MOVW	R8, (R5)(R1);MOVD	·_consts+8(SB), R1;AnF;Ar;MOVW	R13, (R5)(R1);Or;ao:;Ba;TBZ	$63, R4, ap;AdM;Bc;Af;Ad;Ae;Ac;An;Ju;Ue;Kb;Lb;Yk;Abg;Alb;Af7;Qb;Cc;Aa;ap:;ADD	R1, R9, R10;Bg;AvC;ADD	R7, R9, R11;Br;MOVB	R10, (R5)(R11);Oc;CMPW	R9, R8;BHI	ao;Aor;Rs

TEXT ·Fn230(SB), $112-12
Ah;Ag;Aj;Dj;Jh;Bq;Af;Ad;Ae;Ac;Ea;Aa;a0:;Fh;Nr;Zi;Yy;ADD	$120, R1, R8;Ax;AiJ;AmQ;Ax;MOVH	ZR, (R6)(R8);ADD	$40, R1, R8;Ax;Pi;ADD	$52, R1, R9;Aw;MOVW	R8, (R6)(R9);AmL;Ax;MOVD	(R6)(R8), R9;Am2;Bg;MOVD	R9, (R6)(R10);MOVD	·_consts+200(SB), R9;MOVD	(R6)(R9), R9;ADD	$56, R1, R10;Bg;MOVD	R9, (R6)(R10);MOVD	·_consts+208(SB), R9;Sm;ADD	$64, R1, R10;Bg;AlI;ADD	$104, R1, R9;Aw;Abd;ADD	$100, R1, R11;Br;MOVW	(R6)(R11), R12;Aoo;Gw;Gs;ADD	$112, R1, R10;Bg;MOVW	(R6)(R10), R12;CBNZW	R12, a2;MOVW	(R6)(R8), R2;Amn;Ax;As8;ADD	$80, R1, R8;Ax;Pi;ADD	$76, R1, R12;Bt;ADD	$36, R1, R13;Ck;MOVD	(R6)(R13), R13;SUB	$8, R7, R14;Cq;Dh;Sl;MOVD	R13, (R6)(R14);Cm;Hy;CMP	R6, R8;Ps;ADD	R8<<4, R5, R5;Ace;MOVD	Ty7(SB), R6;Lx;Hv;AaZ;AjO;Aqo;Acr;SUB	$8, R7, R3;ADD	$112, R1, R4;Xq;AbQ;Kn;Xm;Ac;ADD	$72, R1, R7;Ao;MOVD	168(R5), R8;MOVW	R0, (R6)(R7);Aqj;Sm;CBNZW	R9, a1;MOVW	ZR, (R6)(R7);Uk;Abc;Fn;Atb;a1:;Ie;Em;Aka;a2:;ADD	$116, R1, R3;Bj;Abc;CBNZW	R3, a3;AgH;Dp;Ai;Dd;CALL ·Fn229(SB);Aa;Fh;Dj;Ac;Em;a3:;ADD	$32, R1, R3;Bj;Abc;CBNZW	R3, a5;Qy;Abc;MOVD	$65279, R4;CMPW	R4, R3;Ge;AbB;Az;Di;Ai;Am;CALL ·Fn226(SB);Bk;MOVD	32(R3), R6;Co;Aq;Ac;Em;a4:;ADD	$124, R1, R2;Bd;MOVW	ZR, (R6)(R2);ADD	$128, R1, R1;Ar;Di;MOVB	R2, (R6)(R1);a5:;Gr;Cm;Ab;a6:;Ie;Dm;Au;At;a7:;As;Ct

TEXT ·Fn231(SB), $16-16
Ah;Ag;Aj;Av;Jq;ADD	$56, R1, R3;Bj;Akt;AhG;ADD	$64, R1, R5;Al;MOVW	(R0)(R5), R6;Aet;ADD	$104, R1, R4;Bb;Uz;ADD	$100, R1, R6;Ak;Yb;Rq;Vx;CBZW	R4, a0;ADD	$32, R1, R6;Ak;Yb;ADD	$68, R1, R7;Ao;Aku;AoU;Zv;ADD	R7, R4, R4;ADD	$16, R4, R7;Ao;Aku;Wu;Gv;a0:;Ahb;Bb;Uz;MOVW	R4, (R0)(R5);AmK;Bb;ApD;MOVD	R4, (R0)(R3);Bn;a1:;SUB	$4, R4, R5;Al;Ya;SUB	$16, R4, R4;Bb;ApD;ADD	$60, R1, R6;Ak;MOVD	R4, (R0)(R6);MOVW	R5, (R0)(R3);a2:;Akt;a3:;Am3;Bj;Pb;AeI;Ks;Am3;ADD	$56, R1, R4;ADD	$64, R1, R5;Al;Ya;Ahe;Ak;MOVW	R5, (R0)(R6);Bb;ApD;Bj;MOVD	R4, (R0)(R3);a4:;Qy;Pb;AgX;Ar;MOVW	(R0)(R1), R1;Bd;MOVW	(R0)(R2), R4;CMNW	$1, R3;MOVD	$5, R3;Xb;CSEL	EQ, R3, R5, R3;Zt;CMPW	R1, R4;Oi;Age;a5:;Ab

TEXT ·Fn232(SB), $16-20
Ah;Ag;Aj;Dx;Ar;Aa2;Ay;Ab

TEXT ·Fn233(SB), $16-20
Ah;Ag;Aj;Dx;Qy;Od;Ar;Aa3;Ar;AfJ;MOVD	(R2)(R1), R1;TBNZ	$0, R1, a0;Od;Ar;Aa3;Cn;a0:;LSR	$56, R1, R1;a1:;ADD	R3, R1, R0;Ay;Ab

TEXT ·Fn234(SB), $16-16
Ah;Ag;Aj;Av;Jq;AgD;Pb;TBNZ	$0, R3, a0;ADD	$12, R3, R4;Bb;ADD	$8, R3, R5;Al;Zp;Bj;Uz;Ya;Pb;Cn;a0:;ADD	$5, R2, R6;Ak;MOVBU	(R0)(R6), R6;ADD	$4, R2, R7;Ao;MOVBU	(R0)(R7), R4;ADD	$6, R2, R7;Ao;MOVBU	(R0)(R7), R3;AND	$15, R6, R5;a1:;Amz;Ak;MOVW	R2, (R0)(R6);Vr;Ak;MOVW	R2, (R0)(R6);AgP;Bd;MOVW	ZR, (R0)(R2);Aeg;Bd;Als;Aec;Bd;MOVW	R5, (R0)(R2);Ar;MOVW	R3, (R0)(R1);Ab

TEXT ·Fn237(SB), $128-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;Bz;Af6;SUB	$32, R4, R5;Qu;MOVD	·_consts+216(SB), R6;Aa6;AdW;Dy;Aaz;Oo;Jk;Rg;Bu;AcW;Ei;Hw;AdD;Ati;Bs;Fl;MOVD	$1352, R2;Bp;AsO;Bk;Kk;Ba;Hi;By;Aq;Ai;Dd;CALL ·Fn220(SB);Aa;Bz;Bh;Qs;ADD	$1200, R5, R6;Ak;Atz;ADD	$1192, R5, R7;Ao;MOVD	ZR, (R3)(R7);MOVD	·_consts+152(SB), R8;AfO;Ba;Ap;AiB;Tp;Ok;Gd;Bu;Mg;Ei;Il;AcN;Sc;Cx;MOVD	$64, R1;Cw;Ce;Do;Eq;Ow;AsI;Id;MOVD	$4, R6;Abp;AvK;Ga;Ba;Lg;Avu;Ep;Oj;Gd;Tx;Mg;Tn;Kd;Bs;Cj;MOVD	$256, R1;Bp;Ce;Do;Eq;Qs;ADD	$1172, R5, R6;Ak;MOVD	ZR, (R3)(R6);ADD	$1164, R5, R6;Ak;MOVD	$137438953472, R7;MOVD	R7, (R3)(R6);ADD	$1160, R5, R6;Ak;MOVW	R0, (R3)(R6);ADD	$1180, R5, R6;Ak;Atz;En;Jw;ADD	$1160, R5, R1;Agh;Cj;Ai;Dd;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn238(SB);Bv;Ce;Do;Adq;ADD	$1347, R4, R5;Al;ADD	$1344, R4, R6;Ak;ADD	$1268, R4, R7;Ao;ADD	$1204, R4, R8;Ax;ADD	$1156, R4, R9;Aw;ADD	$1276, R4, R10;Bg;ADD	$1284, R4, R11;Br;ADD	$1300, R4, R12;Bt;ADD	$1288, R4, R13;Ck;ADD	$1184, R4, R14;Cq;ADD	$1308, R4, R15;Df;ADD	$1316, R4, R16;Dr;Ak9;SUB	$16, R17, R19;Hl;SUB	$8, R17, R20;Hm;SUB	$24, R17, R21;Jg;MOVW	84(RSP), R22;Iy;MOVD	168(R2), R23;AdN;Atz;MOVD	ZR, (R3)(R7);MOVD	ZR, (R3)(R8);MOVW	R0, (R3)(R9);MOVD	ZR, (R3)(R10);MOVW	ZR, (R3)(R11);MOVD	ZR, (R3)(R12);MOVD	ZR, (R3)(R13);MOVW	ZR, (R3)(R14);MOVD	ZR, (R3)(R15);MOVD	ZR, (R3)(R16);MOVD	ZR, (R3)(R19);MOVD	ZR, (R3)(R20);MOVD	ZR, (R3)(R22);MOVD	ZR, (R3)(R21);MOVW	64(R2), R5;Ad1;MOVW	R6, 64(R2);MOVW	(R3)(R22), R7;Kg;TBNZ	$0, R7, a1;Ao;AkD;Kq;MOVW	R8, (R3)(R7);a1:;SUB	$24, R17, R7;Ao;AkD;AbY;AuN;Ax;AkE;Oc;AlF;a2:;MOVD	R22, 112(RSP);Sc;ADD	$1248, R4, R8;Ax;AkE;AhQ;Alw;MOVD	(R3)(R8), R4;Aux;Ak;MOVD	R4, (R3)(R6);SUB	$1, R23, R3;Jw;SUB	$8, R5, R3;Cj;Abj;Ee;Ai;Am;Kw;Aa;Bz;MOVD	168(R0), R23;Fu;Adq;Ado;Lb;Ak9;MOVD	112(RSP), R22;a3:;ADD	$1256, R4, R5;Al;AkC;CBZW	R8, a4;Hj;ADD	$1256, R4, R4;Bb;MOVD	(R3)(R4), R4;MOVWU	R6, R5;MOVD	R4, (R3)(R5);SUB	$1, R23, R3;Jw;Cj;Abj;Uu;Ai;Am;Kw;Bk;Ci;MOVD	168(R3), R23;Ee;Gl;Lb;Ak9;MOVD	112(RSP), R22;Cz;Adq;a4:;ADD	$1264, R4, R1;Ar;AlL;MOVD	(R3)(R22), R1;ADD	$1248, R4, R6;Ak;MOVD	R1, (R3)(R6);MOVD	(R3)(R7), R1;MOVD	R1, (R3)(R5);MOVW	R17, 64(R2);MOVD	R23, 168(R2);Ca;Ew;Ab;a5:;Au;At;a6:;As;a7:;Aq;Au;At;a8:;As;a9:;Aq;Au;At;aa:;As;Ct

TEXT ·Fn239(SB), $96-24
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Fi;Yv;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Ea;Aa;a0:;Fh;Nr;Zi;Yy;Bb;MOVW	(R6)(R4), R9;AhP;TBNZ	$0, R9, a1;Aw;Abd;Sz;Agi;a1:;Bj;MOVW	(R6)(R3), R9;AbZ;TBNZ	$0, R9, a2;Aw;Abd;Sz;Agi;a2:;Atp;Gm;MOVD	R3, 72(RSP);ADD	$1248, R1, R9;Aw;Abd;CBZW	R10, a3;MOVW	R8, 60(RSP);MOVD	(R6)(R9), R3;SUB	$8, R7, R4;Bb;MOVD	R3, (R6)(R4);AbB;Az;Amo;SUB	$8, R7, R2;Ai;Am;Kw;Aa;Fh;Dj;Ac;An;Uj;Ds;Af4;MOVW	60(RSP), R8;a3:;ADD	$1256, R1, R9;Aw;Abd;CBZW	R10, a4;MOVD	R9, 64(RSP);ADD	$1256, R1, R3;Bj;MOVD	(R6)(R3), R3;MOVWU	R8, R4;MOVD	R3, (R6)(R4);AbB;Az;Amo;AcS;Ai;Am;Kw;Bk;MOVD	32(R3), R6;Co;Aq;Ac;An;Uj;Ds;Af4;MOVD	64(RSP), R9;a4:;ADD	$1264, R1, R8;Ax;As8;MOVD	(R6)(R4), R2;ADD	$1248, R1, R1;Ar;MOVD	R2, (R6)(R1);MOVD	(R6)(R3), R1;MOVD	R1, (R6)(R9);Gr;Cm;Ab

TEXT ·Fn24(SB), $96-20
Ah;Ag;Aj;Av;Cl;Dv;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;UMULL	R2, R1, R4;LSR	$32, R4, R5;CBNZW	R5, a4;MOVD	R4, 72(RSP);Bl;Az;ADD	$16, R4, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Are;MOVD	$48, R6;MOVW	R6, (R4)(R2);Afc;Be;Bn;a1:;ADD	$8, R0, R2;Bd;Afc;UBFIZ	$5, R6, $32, R7;ORR	$4, R7, R7;MOVD	R7, (R4)(R2);Tb;a2:;Wk;Gm;Ys;Bi;Cv;a3:;Be;Ch;a4:;AjC;Are;MOVD	$48, R4;MOVW	R4, (R1)(R2);Az;Be;Ay;Ab;a5:;Km;Ay;Ab;a6:;ADD	R0, R2, R7;Ao;MOVB	ZR, (R4)(R7);Zl;Ej;a7:;Mq;AuR;MOVW	R2, 64(RSP);Aq;Af;Ad;Ae;MOVW	64(RSP), R2;Bk;Ds;Afc;By;Abf;a8:;CMPW	R6, R2;Hv;Ej;Ch

TEXT ·Fn240(SB), $128-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;ADD	$48, R1, R6;Ak;Ev;Kg;ADD	$148, R7, R7;Ao;Np;Kq;AdJ;a1:;Sa;Rc;Ao;Uw;Np;AbY;ADD	$52, R1, R8;Ny;AcU;Ax;Pa;Ag4;Mo;Iv;Iu;Fj;a2:;AdO;Qy;AbN;Ax;MOVW	(R5)(R3), R1;Sk;CBNZW	R9, a5;AcK;Pa;CBNZW	R1, a3;AvM;AkS;Ba;Ap;Aay;Aao;Jk;Eh;Dg;Mg;To;Hw;Cx;MOVD	$256, R1;Cw;Ce;Do;Eq;Cp;a3:;MOVD	·_consts+160(SB), R9;AkS;Ba;Ap;Aay;Aao;Ok;Eh;Dg;Afx;Dz;Il;Bs;MOVD	$256, R2;Bp;Bk;Ci;Co;Ee;Cz;Dc;a4:;MOVD	80(RSP), R1;MOVD	$8, R5;MOVW	R5, (R3)(R1);MOVD	96(RSP), R1;MOVW	(R3)(R1), R5;Nc;Xp;By;Cj;Lh;Ey;Uk;Cu;a5:;Bi;a6:;Agf;Amf;MOVW	R3, (R5)(R7);ADD	R2<<5, R1, R1;AkP;Qy;MOVW	R2, (R5)(R3);Aec;Bd;Aq8;AgP;Bd;Aq8;ADD	$20, R1, R2;Bd;Aq8;ADD	$28, R1, R1;Ar;MOVW	ZR, (R5)(R1);Ap;Ab;a7:;Ca;Bq;Au;At;a8:;As;a9:;Ca;Au;At;aa:;As;ab:;Ak5;ADD	$32, R11, R3;Ac;Lm;Nc;Nf;Afe;Aj4;Is;Qi;Js;ac:;MOVW	R10, 68(RSP);Alq;Ba;TBZ	$63, R4, ad;Oy;Bc;Af;Ad;Ae;Lm;Adj;Id;Js;Afe;Cc;Aa;ad:;MOVW	(R5)(R9), R6;Abb;Ba;Ap;ADD	R6, R3, R1;Fw;Ai;Am;Bm;Aaj;Aa;Cf;Asv;Lp;Fc;Pg;AaL;Op;BHI	ab;Ac;Nc;Nf;Is;Qi;Bn

TEXT ·Fn243(SB), $144-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Pj;MOVW	R5, 100(RSP);SUB	$80, R5, R6;Atm;Iw;ADD	$1184, R1, R7;Ao;Si;Kg;ADD	$1288, R1, R8;Ax;AkK;Aeu;ADD	$116, R7, R7;Ao;Si;Kg;Bl;Az;AoK;CMP	R4, R7;BHS	al;Ahz;Bu;If;Ec;Aaf;Cx;Fy;Cw;Aa;Cf;Cl;Ac;Adb;Agc;a1:;ADD	$1288, R1, R7;Ao;AtB;ADD	$1304, R1, R7;Ao;Va;AbY;AqS;ADD	$1304, R1, R6;Ak;Xf;SUB	$40, R5, R7;Ao;MOVD	R6, (R4)(R7);Bl;Az;Amo;SUB	$40, R5, R2;Ai;Am;Kw;Aa;Cf;Cl;Ajk;Akk;Ac;Adb;Agc;a2:;ADD	$1280, R1, R2;Bd;Aq7;ADD	$1272, R1, R2;Bd;Agz;Al3;Bd;Agz;SUB	$16, R5, R7;Ao;MOVD	ZR, (R4)(R7);AmL;Ax;Yg;AhR;Pf;SUB	$48, R5, R9;Aw;MOVW	R2, (R4)(R9);MOVD	(R4)(R7), R2;SUB	$56, R5, R7;Ao;Afj;SUB	$56, R5, R2;Bd;MOVW	(R4)(R2), R7;MOVW	(R4)(R8), R10;Ky;Jj;ADD	$124, R1, R7;Ao;AtB;ADD	$128, R1, R7;Ao;MOVB	ZR, (R4)(R7);a3:;ADD	$32, R1, R7;Mj;ADD	$40, R1, R10;Bg;MOVW	R9, (R4)(R10);Ajc;Ao;Afj;ADD	$68, R1, R2;Bd;ADD	$100, R1, R9;Aw;Pf;Mj;AhS;Uq;AqV;Abn;Abr;Si;Gs;Iu;MOVD	R2, R11;Ez;a4:;ADD	$1156, R1, R2;Bd;MOVW	(R4)(R2), R1;Vl;Dp;Ai;Dd;CALL ·Fn240(SB);Aa;Dx;Af2;SUB	$32, R3, R4;Bb;SUB	$24, R3, R5;Al;SUB	$64, R3, R6;Ak;SUB	$72, R3, R7;Ao;SUB	$72, R3, R8;Ax;Ae7;MOVD	ZR, (R2)(R4);Akj;MOVD	ZR, (R2)(R6);MOVD	ZR, (R2)(R7);Af6;SUB	$16, R4, R5;Qu;MOVW	(R2)(R8), R6;AhM;TBNZ	$0, R6, a5;Ak;MOVW	(R2)(R6), R7;Kp;MOVW	R7, (R2)(R6);a5:;SUB	$64, R3, R6;Ak;MOVW	(R2)(R6), R7;CBZW	R7, a6;TBNZ	$0, R7, a6;Ao;MOVW	(R2)(R7), R10;Sz;MOVW	R10, (R2)(R7);a6:;MOVW	R4, 96(RSP);AqV;AcN;Ss;ADD	$1248, R7, R10;Bg;MOVW	(R2)(R10), R11;CBZW	R11, a7;Atj;MOVD	(R2)(R10), R3;SUB	$8, R4, R5;Al;MOVD	R3, (R2)(R5);Auj;Az;Amp;SUB	$8, R4, R2;Ai;Am;Kw;Aa;Dx;Ae7;Af2;MOVW	96(RSP), R4;Qs;Lz;Ss;Xh;a7:;ADD	$1256, R7, R10;Bg;MOVW	(R2)(R10), R11;CBZW	R11, a8;AjK;ADD	$1256, R7, R3;Bj;MOVD	(R2)(R3), R3;AdR;MOVD	R3, (R2)(R4);Auj;Az;Amp;Lh;Ai;Am;Kw;Aa;Dx;Ae7;Af2;MOVW	96(RSP), R4;Lz;Ss;Xh;Act;a8:;ADD	$1264, R7, R5;Al;AlK;MOVD	(R2)(R8), R5;ADD	$1248, R7, R8;Ax;MOVD	R5, (R2)(R8);MOVD	(R2)(R6), R5;MOVD	R5, (R2)(R10);Qt;ADD	$1204, R7, R4;Bb;Ac3;AhL;MOVD	R4, 120(RSP);ADD	$1204, R7, R3;Bj;MOVD	(R2)(R3), R3;AsG;AgE;MOVD	R3, (R2)(R5);Auj;Az;Amp;Ir;Ai;Am;Kw;Bk;AjD;MOVD	168(R3), R9;Ae5;MOVD	ZR, (R2)(R4);Aq;Af2;Ss;a9:;ADD	$1350, R7, R1;Ar;MOVB	ZR, (R2)(R1);ADD	$1296, R7, R1;Ar;Aty;ADD	$1348, R7, R1;Ar;MOVH	ZR, (R2)(R1);ADD	$1332, R7, R1;Ar;MOVD	ZR, (R2)(R1);ADD	$1324, R7, R1;Ar;MOVD	ZR, (R2)(R1);ADD	$1340, R7, R1;Ar;Aty;Pl;MOVD	R9, 168(R0);Ab;aa:;ADD	$104, R1, R7;Ao;MOVW	R9, (R4)(R7);LSL	$3, R9, R7;ADD	R7<<1, R7, R7;ADD	R2, R7, R2;SUB	$16, R2, R7;Ao;ApH;ADD	$72, R1, R9;Aw;MOVW	ZR, (R4)(R9);SUB	$4, R2, R2;Bd;Pf;AmN;Aw;MOVD	R7, (R4)(R9);MOVW	R2, (R4)(R8);ADD	$108, R1, R2;Bd;Aq7;Di;ab:;Ko;AtB;ADD	$116, R1, R7;Ao;MOVW	R2, (R4)(R7);Cp;ac:;AmH;ad:;Bl;TBZ	$63, R3, ae;Adv;Adz;Cd;Af;Ad;Ae;Ac;Pk;AaH;Adb;Agc;Em;Xh;Ve;Yn;MOVW	68(RSP), R11;Cb;Aa;ae:;ADD	$20, R2, R12;Bt;MOVW	(R4)(R12), R12;AeJ;BLS	af;ADD	$16, R2, R13;Ck;ArM;Tr;BLO	ag;af:;Sz;CMPW	R10, R9;Jd;AjP;Dw;ag:;CMPW	R7, R13;BLO	ah;Bd;Ajc;AmN;Aw;MOVD	R2, (R4)(R9);MOVW	R13, (R4)(R8);AqA;ah:;AgO;Bd;MOVW	R10, (R4)(R2);ADD	$72, R1, R2;Bd;ArQ;CBNZW	R8, ai;Bi;Dt;ai:;Amn;Ax;Yg;Aau;BLO	aj;ADD	$112, R1, R10;Bg;Aa7;ADD	R9, R10, R9;Aau;We;Bi;Dt;aj:;Agz;MOVD	ZR, (R4)(R8);Bi;Dt;ak:;Aq;Bc;Au;At;al:;As;Ct

TEXT ·Fn244(SB), $128-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Vq;Ak;Ev;AhI;Lf;Bn;a1:;Arh;AfX;Ba;Ap;Na;Ep;BHS	ar;Gd;Bu;If;Ec;BNE	aq;Sa;Cx;Fx;Cw;Aa;Bo;Abt;ADD	$20, R2, R3;Bj;Bh;MOVW	ZR, (R5)(R3);In;MOVD	ZR, (R5)(R3);a2:;ADD	$24, R2, R6;Ak;Aba;AbU;Arh;AfX;Ba;Ap;Na;Ep;BHS	ap;Gd;Bu;If;Ec;BNE	ao;Sa;Cx;Cw;Aa;Bo;Abt;ADD	$32, R2, R3;Bj;Bh;MOVW	ZR, (R5)(R3);In;MOVD	ZR, (R5)(R3);a3:;ADD	$48, R2, R6;Ak;Aba;ADD	$36, R2, R6;Agq;ADD	$52, R2, R7;Ao;Sc;MOVW	(R5)(R7), R3;Ba;Ap;Uu;Ai;Am;Bm;An1;Aa;Cf;Ac;Oe;Al;Dk;AfT;CBZW	R7, a7;Hj;Ko;Qg;Bi;Iv;Ch;a4:;Ve;ADD	$32, R9, R2;Ac;Ne;Nl;Fw;Gl;a5:;Alq;MOVW	R2, 80(RSP);Eg;Au3;Up;Dm;Af;Ad;Ae;Asz;Nd;Ne;Fv;Aa;a6:;ArT;Lb;MOVW	(R4)(R7), R3;AgI;Ap;ADD	R2, R5, R1;Pk;Ai;Am;Bm;Aaj;Aa;Cf;Nt;Lp;Fc;Pg;AaL;Op;Rh;Ac;Sb;Nl;a7:;Abs;ADD	$36, R1, R3;Bj;MOVW	(R4)(R3), R5;CBZW	R5, a8;AcI;Ahc;Ao;Va;CBZW	R8, ae;Uw;Bi;Hq;Fk;a8:;Qy;MOVW	(R4)(R3), R5;AhL;Xy;Sh;Eg;Dy;Aaz;Gy;Kt;AnD;Dg;Aq2;Mu;Jd;AcI;Cx;Bq;Cw;Aa;Cf;Dk;Ac;In;a9:;Td;Al;Abs;AcX;Arh;AfS;AgI;Ap;Na;Ep;Ol;Gd;Bu;If;Ec;Jl;Cx;Cw;Ab;aa:;Aq;Bc;Au;At;ab:;As;ac:;Ca;Dm;Au;At;ad:;As;ae:;Xy;Sh;Eg;Dy;Aaz;Gy;Rl;AnD;Dg;Aq2;Mu;Mt;Cx;Bq;Cw;Aa;Dx;Cl;af:;Ac;ADD	$44, R1, R5;Al;AlK;Ow;Akj;Jv;AaS;Da;ag:;Ca;Dm;Au;At;ah:;As;ai:;Qq;ADD	$4, R8, R5;Ac;Ox;Jv;Ee;In;aj:;Abn;MOVW	R5, 76(RSP);Eg;TBZ	$63, R6, ak;Up;Dm;Af;Ad;Ae;Ac;Yl;In;Nd;Abh;Nf;Fv;Aa;ak:;MOVW	(R4)(R3), R8;ADD	R5, R8, R8;Ax;AvQ;Mj;Eg;AkI;Dy;Avp;CMP	R8, R9;Aac;ADD	R9<<4, R6, R6;AoI;Aq3;CMP	R8, R6;BNE	am;Cx;Bc;Cw;Aa;Dx;Adh;Amh;Fn;Ac3;Dk;CMPW	R3, R5;BHI	ai;Af9;Bj;Akx;CBNZW	R1, al;Me;Dq;al:;In;Jv;Ej;Ac;Fs;am:;It;Fy;Au;At;an:;As;ao:;Aq;Bc;Au;At;ap:;As;aq:;Aq;Bc;Au;At;ar:;As;Ct

TEXT ·Fn245(SB), $112-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Gn;Wm;Ni;Rc;Ao;Va;CBZW	R8, a6;Xx;Bi;Eo;Dt;a1:;Hn;Al;Gn;CBNZW	R6, a2;Fu;Ey;Cs;a2:;Xy;Sh;Bl;Az;Jn;Gy;Oi;Ex;Bu;If;Ec;Ge;Ni;Cx;Dm;Cw;Ce;Do;Hk;ADD	$20, R4, R4;Bb;Ma;Agx;Gg;MOVD	ZR, (R3)(R4);a3:;Afo;Ab;a4:;Aq;Bc;Au;At;a5:;As;a6:;Xy;Sh;Bl;Az;Jn;Gy;Mr;Ex;Bu;If;Ec;Ke;Cx;Dm;Cw;Aa;Dx;Cl;a7:;Ac;Td;Al;AlK;Fm;Akj;Jv;Cn;a8:;Aq;Bc;Au;At;a9:;As;aa:;Qq;ADD	$8, R8, R8;Ac;Fm;Ox;Jv;AcS;AjX;Me;Afv;ab:;AdG;Mo;Bl;TBZ	$63, R3, ac;Ur;Cd;Af;Ad;Ae;Ac;Lm;Fn;Fm;Adl;Ry;Cb;Aa;ac:;MOVW	(R4)(R5), R8;Aen;Ax;AvQ;Mj;Bl;AkI;Az;Aiz;CMP	R8, R9;Rk;ADD	R9<<4, R3, R3;Bu;Aq3;Tp;Lw;Cx;Bc;Cw;Aa;Dx;Adj;Amh;Ds;Ac3;Dk;CMPW	R3, R5;Zy;Uk;Akx;CBNZW	R1, ad;Me;Cv;ad:;Ey;Me;Jv;Kl;Ac;Cu;ae:;Aq;Fy;Au;At;af:;As;Ct

TEXT ·Fn246(SB), $64-20
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Vl;Dp;Ai;Dd;An0;Ce;Do;Hk;ADD	$1184, R4, R4;Bb;Ma;Agx;MOVW	l1+12(FP), R0;Ro;AtT;Sg;SUB	$16, R1, R1;CMNW	$3, R1;Tg;Be;Bn;a1:;MOVW	R0, (R3)(R4);Cr;a2:;Afo;Ay;Ab

TEXT ·Fn247(SB), $160-20
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Pj;Atj;AgJ;Agq;Ld;Iw;SUB	$12, R5, R8;AdK;Bn;a1:;Lj;a2:;AsT;Ba;AuX;Afq;Bc;Af;Ad;Ae;Qr;An;Bf;Qs;Nv;Uf;Ka;Cc;Aa;a3:;ADD	$148, R1, R9;Aw;MOVW	(R7)(R9), R10;AdX;MOVW	R10, (R7)(R9);CBNZW	R10, ab;ADD	$144, R1, R9;Aw;MOVHU	(R7)(R9), R9;AhR;SUB	$1, R9, R10;CBZW	R10, am;SUB	$16, R5, R11;SUB	$8, R5, R12;SUB	$12, R5, R13;SUB	$24, R5, R14;ADD	R9<<4, R1, R9;Br;AjN;Bt;MOVD	R12, 120(RSP);Ck;AjQ;MOVWU	R8, R15;MOVD	R15, 104(RSP);Cq;MOVD	R14, 96(RSP);SUB	$24, R5, R16;MOVW	R16, 92(RSP);Fk;a4:;Hr;a5:;AlJ;AmW;Bg;MOVW	(R7)(R10), R11;CMPW	$49, R11;BHI	a9;MOVWU	R2, R12;ADD	$8, R2, R13;Ck;MOVW	(R7)(R13), R14;MOVW	(R7)(R12), R15;CMPW	R11, R14;BHI	a8;Aqn;MOVD	R12, 120(RSP);AjQ;Anp;ADD	$1, R11, R16;CMPW	R16, R14;Avm;Aia;MOVD	$8, R14;CSEL	HI, R11, R14, R11;Alm;LSL	$2, R11, R16;CBNZW	R15, a6;MOVD	·_consts+152(SB), R15;MOVW	(R7)(R15), R7;Ba;Ap;LDP	40(R0), (R4, R15);CMP	R15, R7;Rl;Aem;Dg;MOVD	Ty3(SB), R7;Gy;Mt;Cx;MOVD	R16, R1;Cw;Ce;Do;Eq;Cv;a6:;Arg;MOVW	(R7)(R17), R7;Ba;Ap;LDP	40(R0), (R4, R17);CMP	R17, R7;Rk;Aem;Dg;MOVD	Ty5(SB), R7;Gy;Lw;Bs;AjR;Afi;Bp;Bk;Ci;Co;Ee;Cz;Dc;a7:;Id;Adl;Abp;Ue;MOVW	(R3)(R5), R11;Qr;An;Nv;Ka;Abk;Aj4;AaG;AjW;Aqm;Aa;Bf;Qs;a8:;MOVW	R15, (R7)(R12);Ad5;MOVW	R12, (R7)(R10);ADD	R11<<2, R15, R10;Bg;MOVW	R1, (R7)(R10);Dw;a9:;AvP;MOVW	(R7)(R10), R7;Ba;Ap;Wx;CMP	R10, R7;Kt;Aem;Dg;MOVD	Ty1(SB), R7;Gy;Jd;Cx;Cw;Aa;Ld;Bh;An;Bf;Qs;Nv;Ka;Abk;aa:;CBNZW	R9, a1;ab:;Qu;Ap;Ab;ac:;Ca;Fx;Au;At;ad:;As;ae:;Ca;Fx;Au;At;af:;MOVD	R17, R0;As;ag:;Ca;Fx;Au;At;ah:;As;ai:;Ak9;SUB	$16, R17, R9;Qr;An;Bf;Ka;Ae6;AaG;Ajg;MOVD	96(RSP), R14;MOVD	104(RSP), R15;MOVW	92(RSP), R16;Ox;MOVD	R6, R10;Nv;Dc;Qs;aj:;MOVW	R10, 64(RSP);Agv;Ba;Au0;MOVD	R7, 144(RSP);Bc;Af;Ad;Ae;Qr;An;Bf;Qs;Nv;Ajr;Ka;Asx;MOVW	64(RSP), R10;Ae6;AaG;Ajg;MOVD	96(RSP), R14;MOVD	104(RSP), R15;MOVW	92(RSP), R16;Cc;Aa;ak:;MOVWU	R9, R17;MOVD	(R7)(R17), R17;MOVD	R17, (R7)(R11);ADD	$8, R9, R17;Ff;MOVD	(R7)(R17), R17;MOVD	R17, (R7)(R12);MOVW	(R7)(R13), R17;CBZW	R17, al;MOVD	(R7)(R15), R5;MOVD	R5, (R7)(R14);Ba;Ap;Cd;Afi;Ai;Am;Kw;Aa;Ld;Bh;An;Bf;Ae6;al:;MOVW	(R7)(R11), R1;Ba;Ap;Ai;Am;Bm;An1;Aa;Cf;Dj;Vd;Eg;AhH;Qr;An;Bf;Nv;Ka;Ox;Dc;Qs;am:;ADD	$16, R1, R9;Aw;MOVD	(R7)(R9), R9;SUB	$16, R5, R10;Bg;MOVD	R9, (R7)(R10);AmG;Aw;MOVD	(R7)(R9), R9;Auw;Bg;MOVD	R9, (R7)(R10);SUB	$12, R5, R9;Aw;AkU;CBZW	R9, an;MOVWU	R8, R5;MOVD	(R7)(R5), R5;AgF;MOVD	R5, (R7)(R8);Ba;Ap;Cd;Uu;Ai;Am;Kw;Aa;Ld;Bh;Qr;An;Bf;Qs;Nv;Ka;an:;ADD	$16, R1, R10;Bg;MOVW	(R7)(R10), R9;Ch

TEXT ·Fn248(SB), $96-20
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Po;Gr;Ra;Sk;CBZW	R9, a5;Agp;Pa;ADD	$12, R1, R9;Aw;Gh;AhP;AdI;AbD;Ao;Acs;Auz;Ax;Afp;Ba;Ap;SUB	$8, R6, R2;Cd;Ai;Am;Kw;Aa;Bo;Bh;Ac;An;Bf;Vd;Ns;Js;a1:;ADD	$20, R1, R9;Aw;Gh;AbZ;Amz;Ak;ApJ;AdT;MOVD	R6, (R5)(R8);Ba;Ap;Cd;Afr;Ai;Am;Kw;Aa;Bo;Bh;Ac;An;Bf;Vd;Js;a2:;Rc;Ao;Ar3;CBZW	R1, a4;Ny;Gh;AhQ;AvP;AkL;Ba;Ap;Wx;Aam;Mr;Eh;Dg;Ux;To;Ke;Aj8;Cx;Lj;Cw;Aa;Bo;Bh;MOVD	72(RSP), R2;MOVW	(R5)(R2), R1;An;Bf;Vd;Js;a3:;Rf;Ao;AdO;Ko;Ara;Xy;Mm;Ba;Ap;Os;Ly;Ps;Eh;Dg;Nm;Dz;Hv;Cx;Cw;Aa;Bo;Bh;An;Bf;Js;a4:;AkQ;Ba;Ap;Ai;Am;Bm;An1;Es;Hh;Ca;Vd;Dc;a5:;Iw;Ap;Ab;a6:;Ca;Bq;Au;At;a7:;As;a8:;Ca;Au;At;a9:;As;Ct

TEXT ·Fn25(SB), $80-20
Ah;Ag;Aj;Cl;Dv;Db;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Bl;Az;LDP	72(R0), (R3, R4);MOVD	24(R3), R3;Lf;By;Ca;Bp;Ro;Se;MOVD	32(R1), R2;MOVD	168(R1), R3;MOVD	·_consts+16(SB), R4;MOVW	R0, (R2)(R4);AqL;Qa;Ay;Ab;a1:;Be;Ay;Ab

TEXT ·Fn250(SB), $112-12
Ah;Ag;Aj;Dj;Jh;Bq;Af;Ad;Ae;Ac;Ea;Aa;a0:;Fh;ADD	$96, R1, R7;Ao;Ph;Kg;ADD	$92, R1, R4;Bb;Dh;Ar7;Cm;Hy;Aey;Lt;ADD	R7<<4, R5, R5;Ace;MOVD	Ty6(SB), R6;Lx;Lv;Acr;ADD	$132, R1, R3;Bc;Bi;AbQ;Aa;Fh;Dj;Ac;a1:;ADD	$1292, R1, R7;Ao;MOVW	(R6)(R7), R4;CBZW	R4, a2;Qg;Dh;Cm;MOVD	$1814117, R1;MOVD	$15, R2;Uc;Ai;Am;Hf;AbR;Fb;Aa;Bo;Dk;Ss;ADD	$132, R7, R7;Jt;Cp;a2:;Cm;Ab;a3:;Kp;Kl;a4:;Gs;Zg;Ad3;Hj;Af;Ad;Ae;Gl;Em;Jt;By;Aa;a5:;MOVWU	R7, R6;AiM;CMPW	$34, R9;Vy;CMPW	$92, R9;Hw;a6:;Xv;Sk;ADD	$64, R9, R10;Bg;Ig;CMPW	$92, R10;Ik;ADD	$20, R9, R10;Bg;Ac6;ADD	$16, R9, R12;Bt;Vb;Tq;Ik;ADD	$1, R11, R9;AlH;AtV;Ajb;MOVB	R10, (R5)(R9);Da;a7:;Ze;Az;Lj;MOVD	$92, R2;Ai;Am;AnZ;Bv;Aa;Bo;Lc;Md;Em;Jt;Ajb;a8:;AiM;Dw;a9:;CBZW	R9, ac;Ajb;aa:;Ar5;ADD	$64, R6, R11;Br;Jz;MOVB	R9, R12;MOVBU	R12, R2;CMPW	R11, R2;Zx;ADD	$20, R6, R11;Br;Yh;ADD	$16, R6, R13;Ck;Ql;Tr;Zx;ADD	$1, R12, R6;MOVW	R6, (R5)(R11);MOVWU	R12, R6;MOVB	R9, (R5)(R6);Cs;ab:;Ze;Az;Dm;Ai;Am;AnZ;Bv;Aa;Bo;Lc;Em;Jt;Ajb;Cs;ac:;MOVW	(R5)(R8), R4;AdV;Cm;MOVD	$1814454, R1;MOVD	$5, R2;Uc;Ai;Am;Hf;AbR;Fb;Aa;Dj;Bn;ad:;Ie;Dm;Au;At;ae:;As;Ct

TEXT ·Fn251(SB), $80-20
Ah;Ag;Aj;Av;Bx;Dj;Jh;Bq;Af;Ad;Ae;Bf;Ea;Aa;a0:;Dh;Cm;MOVD	$1814248, R1;MOVD	$15, R2;Iq;Uc;Ai;Am;Hf;AbR;Fb;Aa;Dj;Dh;Cm;MOVD	$1814297, R1;MOVD	$22, R2;Uc;AdP;Ai;Am;Hf;AbR;Fb;Aa;Dj;Dh;Cm;Ac;Bi;AlM;Lk;MOVW	l2+16(FP), R5;Ai;Am;Hf;AdQ;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn274(SB);Aa;Dj;Dh;Cm;MOVD	$1814228, R1;Ov;Uc;AdP;Ai;Am;Hf;AbR;Fb;Ab

TEXT ·Fn252(SB), $192-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Pj;Ad1;Iw;Ko;Va;Ag6;Aw;AfU;ADD	R10<<4, R8, R11;SUB	$16, R11, R12;Bt;AkF;TBNZ	$0, R13, a1;Amu;Cq;ArO;ADD	$4, R13, R15;Df;Aa8;ADD	R14, R15, R14;Bn;a1:;SUB	$10, R11, R15;Df;MOVBU	(R4)(R15), R15;SUB	$9, R11, R16;Dr;AvB;ADD	R16, R15, R14;a2:;MOVD	R4, 176(RSP);MOVW	R5, 124(RSP);MOVD	R7, 168(RSP);MOVW	R8, 116(RSP);MOVD	R9, 160(RSP);MOVW	R14, 140(RSP);SUB	$4, R11, R15;Df;Aa8;MOVW	R15, 120(RSP);TBNZ	$0, R13, ag;ADD	$44, R13, R13;Ck;AeS;TBZ	$6, R13, ag;MOVD	(R4)(R12), R12;Ak;MOVD	R12, (R4)(R6);MOVBU	(R4)(R6), R12;SUB	$8, R5, R13;TBNZ	$0, R12, a3;MOVW	(R4)(R6), R12;ADD	$44, R12, R16;Dr;AvB;TBNZ	$6, R16, a4;a3:;MOVWU	R13, R6;MOVD	ZR, (R4)(R6);Dq;a4:;ADD	$36, R12, R16;Dr;Yf;CBZW	R16, ae;MOVW	R10, 92(RSP);MOVW	R11, 112(RSP);MOVD	R6, 152(RSP);MOVW	R13, 136(RSP);SUB	$12, R5, R17;Ff;MOVD	R17, 144(RSP);MOVW	(R4)(R17), R19;Cu;a5:;MOVD	R2, R16;a6:;MOVW	R19, 132(RSP);MOVW	R16, 84(RSP);MOVW	R12, 88(RSP);Bl;TBZ	$63, R3, a7;Cd;Af;Ad;Ae;Ac;Ajt;Fp;AaJ;AcB;Asl;Ap2;Agb;Asi;MOVW	88(RSP), R12;MOVW	136(RSP), R13;Ak2;Ak1;MOVW	84(RSP), R16;MOVD	144(RSP), R17;MOVW	132(RSP), R19;Cb;Aa;a7:;SUB	$8, R12, R20;Afi;Dn;a8:;SUB	$8, R20, R20;a9:;Bl;TBZ	$63, R3, aa;MOVW	R16, 128(RSP);MOVW	R20, 108(RSP);Cd;Af;Ad;Ae;Ac;Pk;Ajt;Fp;AaJ;AcB;Asl;Ap2;Agb;Asi;MOVW	88(RSP), R12;MOVW	136(RSP), R13;Ak2;Ak1;MOVW	128(RSP), R16;MOVD	144(RSP), R17;MOVW	132(RSP), R19;MOVW	108(RSP), R20;Cb;Aa;aa:;MOVWU	R20, R21;MOVW	(R4)(R21), R21;TBNZ	$0, R21, ab;ADD	$44, R21, R22;Iy;MOVBU	(R4)(R22), R22;TBNZ	$6, R22, ac;ab:;Aue;CBNZW	R16, a8;Ez;ac:;ADD	$4, R20, R12;Bt;ADD	$36, R21, R20;Hm;MOVW	(R4)(R12), R19;MOVW	R21, (R4)(R6);MOVW	(R4)(R20), R16;Afi;MOVD	R21, R12;ad:;CBNZW	R2, a5;MOVW	R19, (R4)(R17);ae:;Xf;MOVWU	R13, R12;AcM;af:;Aux;Ak;Xf;ADD	$12, R1, R12;Bt;AcM;ag:;SUB	$1, R10, R6;Atl;CBZW	R6, ah;SUB	$32, R11, R10;Fk;ah:;Qu;Az;Ab;ai:;SUB	$16, R10, R10;aj:;Bl;TBZ	$63, R3, ak;MOVW	R6, 104(RSP);MOVW	R10, 100(RSP);Cd;Af;Ad;Ae;Ac;Ajt;Fp;MOVW	104(RSP), R6;AcB;Asl;Ap2;AkX;Ak2;Ak1;Cb;Aa;ak:;AlQ;Qk;TBNZ	$0, R11, al;ADD	$36, R11, R12;Bt;AkF;ADD	$24, R10, R16;Dr;Yf;Ame;CMPW	R16, R13;BHI	am;al:;Eg;Atl;AhH;Hb;am:;ADD	$1, R6, R10;ADD	$8, R1, R17;Ff;MOVW	(R4)(R17), R19;CMPW	R10, R19;Aac;ADD	R19, R19, R13;MOVD	·_consts+160(SB), R19;MOVW	(R4)(R19), R4;Bl;Az;LDP	40(R0), (R3, R19);AeE;CSINC	HI, R13, R6, R6;CMPW	$8, R6;ApB;CSEL	HI, R6, R10, R6;CMP	R19, R4;BHS	ap;Ex;Bu;AcW;Ei;BNE	ao;MOVW	R11, 96(RSP);MOVD	R12, 152(RSP);MOVW	R16, 80(RSP);MOVD	R17, 144(RSP);Sr;Bs;LSL	$4, R6, R2;Fy;Bp;Bk;Ci;Co;Rw;Em;Gc;MOVD	160(RSP), R6;Pg;Acx;MOVW	(R4)(R8), R13;Aj6;MOVW	96(RSP), R11;Ak2;Ak1;MOVW	80(RSP), R16;AaO;Afs;Aq;AcB;Fw;Fp;an:;Att;ADD	$1, R6, R1;MOVW	R1, (R4)(R9);SUB	R13<<3, R11, R1;ADD	R16<<3, R1, R1;Ar;MOVD	(R4)(R1), R1;ADD	R6<<4, R8, R2;Amt;Ak;ADD	R15, R14, R7;Gc;Zq;Ak;MOVW	R16, (R4)(R6);Bd;MOVD	R1, (R4)(R2);Hb;ao:;Aq;Au;At;ap:;AqH;As;Ct

TEXT ·Fn253(SB), $16-28
Ah;Ag;Aj;Av;Bx;Hs;Bo;At1;MOVBU	(R5)(R6), R7;TBZ	$0, R7, a0;ADD	$1, R3, R8;Ax;AiO;ADD	$2, R3, R9;Cp;a0:;Ar2;ADD	$36, R8, R9;Aw;Gh;AhP;MOVD	$68, R10;Bn;a1:;MOVD	$40, R10;a2:;ADD	R8, R10, R10;Bg;MOVHU	(R5)(R10), R10;AhQ;ADD	$70, R8, R9;MOVD	R10, R8;Cp;a3:;ADD	$42, R8, R9;MOVD	R10, R8;a4:;MOVW	64(R0), R10;Aw;ADD	$1184, R1, R1;Ar;Mk;ADD	$88, R1, R11;Br;MOVWU	R1, R12;Vb;SUB	$16, R10, R13;MOVHU	(R5)(R9), R9;Jz;CMPW	$14, R12;Th;ADD	R2, R2, R12;Aeh;Ahn;ADD	$4, R12, R14;Cq;Arw;SUB	$4, R10, R15;Df;MOVH	R14, (R5)(R15);Bt;Vb;SUB	$8, R10, R14;Cq;MOVW	R12, (R5)(R14);Awb;AhA;ADD	R11, R9, R9;ADD	$4, R9, R11;Br;Akq;SUB	$12, R10, R14;Cq;MOVH	R11, (R5)(R14);Aw;Gh;AtY;MOVW	R9, (R5)(R11);Cu;a5:;SUB	$4, R10, R14;Cq;MOVH	ZR, (R5)(R14);ADD	R2<<2, R11, R14;ADD	$2, R14, R15;Df;MOVHU	(R5)(R15), R15;SUB	$6, R10, R16;Dr;MOVH	R15, (R5)(R16);Cq;Arw;SUB	$8, R10, R15;Df;MOVH	R14, (R5)(R15);SUB	$12, R10, R15;Df;MOVH	ZR, (R5)(R15);ADD	R9<<2, R11, R9;Aw;Gh;AtY;MOVW	R9, (R5)(R11);MOVD	R14, R12;a6:;MOVHU	R12, R9;MOVD	$65535, R11;CMPW	R11, R9;Wa;ADD	$4, R4, R9;Aw;Gh;CBZW	R9, ab;MOVWU	R13, R9;Gh;Auu;Br;Jz;SUB	$12, R10, R12;Bt;Av2;SUB	$4, R10, R13;Ck;AfI;EOR	R11, R9, R9;EOR	R13, R12, R11;ORR	R11, R9, R9;CBNZW	R9, ab;AgN;Ar;Akp;CMPW	R1, R8;Mt;TBNZ	$0, R7, a7;Aba;Am1;Ar;Akp;UBFX	$10, R1, $1, R1;Da;a7:;UBFX	$6, R7, $1, R1;a8:;CBNZW	R1, ab;Aba;TBZ	$0, R7, a9;ADD	$2, R3, R1;Dw;a9:;ADD	$42, R1, R1;aa:;Ar;Akp;Ab5;Kf;Fl;My;ab:;Aba;TBNZ	$0, R1, ac;Od;Ar;Mk;Ez;ac:;ADD	$7, R3, R2;Bd;MOVBU	(R5)(R2), R1;ad:;Wp;CSET	NE, R1;CMPW	$0, R8;CSET	EQ, R2;Aua;CBNZW	R1, ae;Cg;My;ae:;SUB	$6, R10, R1;Ar;Akp;CBZW	R1, af;Cg;My;af:;Ahj;Ar;MOVBU	(R5)(R1), R1;My;ag:;Fl;My;ah:;Cg;ai:;AND	$1, R1, R0;Bw;Ab

TEXT ·Fn255(SB), $96-20
Ah;Ag;Aj;Av;Bz;Qz;Du;ADD	R2<<5, R4, R2;Zb;Du;ADD	$152, R4, R5;Al;Dk;Fa;Aak;Ed;Xs;Ahg;Bd;MOVD	R2, 72(RSP);Bn;a0:;Dy;Cr;Ay;Ab;a1:;Kl;a2:;Zg;AuO;Agl;Af;Ad;Ae;MOVD	72(RSP), R2;Xo;Mn;By;Aa;a3:;ADD	$144, R4, R5;Al;MOVHU	(R3)(R5), R5;AhL;ADD	$20, R4, R5;Al;Fa;AhL;TBNZ	$0, R5, a4;ADD	$16, R5, R6;Ak;Yd;ADD	$4, R5, R7;Ao;Ye;Of;Ch;a4:;ADD	$24, R4, R7;Ao;MOVHU	(R3)(R7), R7;ADD	$26, R4, R8;Ax;MOVBU	(R3)(R8), R8;ADD	$27, R4, R9;Aw;AeQ;ORR	R8<<16, R7, R7;AND	$16711680, R7, R7;ADD	R7>>16, R9, R6;a5:;CBNZW	R6, a8;ADD	$156, R4, R6;Ak;Yd;MOVW	(R3)(R2), R7;Wu;Mr;TBNZ	$0, R5, a6;ADD	$45, R5, R6;Ak;Ao9;TBNZ	$1, R6, a9;ADD	$32, R5, R5;Al;Fa;CBZW	R5, a7;Dn;a6:;TBNZ	$5, R5, a9;a7:;AgV;Bb;Du;CBNZW	R4, a1;Dn;a8:;Kl;Pw;a9:;AaP;Be;Ay;Ab

TEXT ·Fn258(SB), $80-20
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Po;Gr;Bj;MOVBU	(R5)(R3), R8;AuN;MOVW	(R5)(R3), R8;Ax;Sj;CMPW	$1, R8;Lu;MOVD	(R5)(R3), R2;Ar;Afk;Cs;a1:;Vg;Alz;AcJ;Xg;Sv;Ao;MOVD	R3, (R5)(R7);En;Az;SUB	$8, R6, R2;Ai;Am;CALL ·Fn340(SB);Aa;Bz;Bh;Jr;MOVD	(R3)(R5), R5;Qn;Kc;MOVD	R5, (R3)(R6);En;Az;Ek;Ai;Am;Kw;Bk;Kk;Aq;Vc;Cs;a2:;MOVD	(R5)(R3), R2;Ar;Afk;a3:;Iw;Ap;Ab

TEXT ·Fn26(SB), $80-20
Ah;Ag;Aj;Kj;Sw;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;AbU;Abe;AdA;SUB	$16, R3, R3;Pl;Ht;Dp;Ib;Ai;Dd;CALL ·Fn9(SB);Bv;Ce;Ho;Bl;Jw;Adh;Al2;Cb;Hk;Cj;MOVD	$2264400, R2;Ai;Am;Hf;CALL ·Fn10(SB);Ce;Do;Mn;SUB	$8, R4, R5;Al;MOVD	(R3)(R5), R3;TBNZ	$32, R3, a1;Cg;Bn;a1:;LSL	$2, R3, R1;MOVD	$2264400, R3;ADD	R3, R1, R1;a2:;Ho;MOVW	R4, 64(R2);Jw;Wp;CSET	NE, R0;Ay;Ab;a3:;Dp;Be;Ay;Ab

TEXT ·Fn261(SB), $112-20
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Mw;Lu;MOVD	R4, R16;Cp;a1:;Bo;Gu;Qf;Ev;ADD	R3<<5, R7, R8;ADD	$4, R8, R9;Aw;ADD	R2<<5, R7, R7;AlA;Af0;CBZW	R10, a2;ADD	$4, R7, R11;Br;Yh;CBNZW	R12, a2;MOVW	R10, (R5)(R11);MOVW	ZR, (R5)(R9);a2:;AdK;Ahe;Ak;MOVW	(R5)(R6), R3;Ba;Ap;Ag4;Fy;Ai;Am;Bm;Aaj;Aa;Cf;Adg;AmI;Ak;Xf;Ns;AmJ;Ax;Amv;Aw;Amw;Bg;Anf;Br;Ang;Bt;Al;Ao;MOVW	l0+8(FP), R13;AmR;Ck;MOVW	l1+12(FP), R14;At8;Ap3;AqN;ApI;AqM;ApG;AcM;AaE;Aj0;ArN;AnE;AoV;CBZW	R3, a3;Ur;MOVD	R16, 72(RSP);MOVD	R13, 80(RSP);Fm;Ll;Anq;AbH;Ai;Am;Bm;Gj;Aa;Fn;MOVD	80(RSP), R13;MOVD	72(RSP), R16;a3:;ArL;St;AsQ;a4:;MOVD	R16, 168(R0);Ab

TEXT ·Fn265(SB), $16-20
Ah;Ag;Aj;Av;Bx;Jq;MOVD	$65534, R4;SUB	R4, R2, R4;CBNZW	R4, a0;Lk;Iv;Bn;a0:;Ab4;Lu;Ou;Uc;Bn;a1:;ADD	$72, R3, R3;Bj;Pb;ADD	R2<<1, R2, R4;ADD	R3, R4, R3;ADD	$1, R3, R4;Bb;MOVBU	(R0)(R4), R4;Bj;AiK;a2:;Fe;MOVBU	(R0)(R5), R6;Xw;TBNZ	$0, R7, a3;Arx;Aha;Ar;Arj;Arx;Am1;Ar;MOVHU	(R0)(R1), R2;MOVD	$65533, R6;AND	R2, R6, R2;UBFIZ	$1, R4, $7, R4;ORR	R2, R4, R2;Arj;Arx;Am1;Ar;MOVHU	(R0)(R1), R2;AND	$65534, R2, R2;ORR	R3, R2, R2;Arj;Ab;a3:;Sy;Ar;Ao0;MOVD	$249, R1;AND	R6, R1, R1;ORR	R4<<2, R1, R1;ADD	R3<<1, R1, R1;MOVB	R1, (R0)(R5);Ab

TEXT ·Fn266(SB), $112-16
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;Gu;Qf;Ml;Am7;Ao;MOVW	(R5)(R7), R3;Ba;Ap;ADD	R2<<5, R6, R4;Ag4;Bc;Ai;Am;Bm;Aaj;Aa;Cf;Gt;AbK;Al;Gn;AtI;MVN	R7, R8;Ahy;AaL;LSL	$5, R6, R3;CBZW	R3, a1;Ur;MOVD	R8, 72(RSP);AaU;Fm;Ll;ADD	R7<<5, R4, R1;AbH;Ai;Am;Bm;Gj;Aa;Fn;Le;Aqi;a1:;ArR;St;AsR;AaX;Ab

TEXT ·Fn267(SB), $16-20
Ah;Ag;Aj;Av;Bx;Jq;ADD	$1156, R2, R2;Bd;Sf;Bd;Sf;ADD	R3<<5, R2, R2;AgD;Pb;ADD	$152, R3, R4;Bb;ADD	$28, R2, R5;Al;Ya;Uz;Mv;Vx;At1;Arq;An9;ADD	$20, R3, R6;Ak;Yb;An9;a0:;ADD	$500, R4, R4;a1:;Gu;ADD	$156, R3, R7;Ao;Ahg;Bd;ADD	$100, R4, R8;CSEL	EQ, R8, R4, R4;MOVW	R4, (R0)(R6);MOVW	(R0)(R7), R4;MOVW	(R0)(R2), R6;Rq;Wb;Mv;Cs;a2:;Als;Mv;Qd;a3:;Aec;Bd;SUB	R6, R4, R4;Als;ADD	$160, R3, R2;Bd;Sf;Kr;Bb;MOVW	R2, (R0)(R4);Ge;Di;Ch;a4:;MOVWU	R3, R2;MOVHU	(R0)(R2), R2;Wq;CSET	EQ, R2;a5:;ADD	$13, R1, R3;Bj;MOVH	ZR, (R0)(R3);ADD	$12, R1, R3;Bj;MOVB	R2, (R0)(R3);ADD	$15, R1, R1;Ar;MOVB	ZR, (R0)(R1);Ab

TEXT ·Fn268(SB), $176-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Abq;Aum;Gr;Ra;AqY;Sk;ADD	R2<<5, R9, R10;ADD	$28, R10, R11;Br;Jz;CBZW	R11, a1;Fz;Cu;a1:;ADD	R3<<5, R9, R9;ADD	$28, R9, R11;Br;Jz;CBZW	R11, a2;Fz;Cu;a2:;AlQ;Jz;MOVWU	R11, R12;Av2;MOVWU	R9, R13;Ql;MOVWU	R13, R14;Arw;Aaq;Jj;Fz;Cu;a3:;Aee;Bt;Vb;AmS;Cq;AfV;Aaq;Hu;Fz;Cu;a4:;ADD	$152, R11, R11;Br;Jz;ADD	$152, R13, R12;Bt;Vb;Tq;Gw;Fz;Cu;a5:;ADD	$12, R10, R3;Bj;Xg;SUB	$24, R6, R8;Ax;MOVD	R3, (R5)(R8);ADD	$12, R9, R3;Bj;Xg;AdT;MOVD	R3, (R5)(R8);En;Az;SUB	$24, R6, R1;Afr;Ai;Am;CALL ·Fn213(SB);Bv;Bk;Xl;Kk;Ac;An;Bf;Adc;Acx;Ng;Aa;a6:;SUB	$16, R6, R9;Agu;CBZW	R7, a7;MOVW	R7, 96(RSP);AkR;ADD	R3<<5, R10, R11;Br;Yh;ADD	$144, R12, R13;Ck;AfI;ADD	R2<<5, R10, R10;CBZW	R13, a8;AlJ;MOVW	R10, 88(RSP);MOVD	R11, 144(RSP);ADD	$52, R1, R13;SUB	$8, R6, R14;Ck;MOVD	R13, 136(RSP);MOVWU	R10, R15;MOVD	R15, 128(RSP);Cq;MOVD	R14, 120(RSP);MOVWU	R9, R16;MOVD	R16, 112(RSP);MOVD	$16, R2;MOVD	ZR, R17;Fj;a7:;Iw;Ap;Mf;Bw;Ab;a8:;MOVWU	R10, R9;Gh;AlT;Akq;CBNZW	R11, a9;ADD	$156, R9, R9;Aw;Gh;Ahf;Bg;AlH;a9:;Ar5;Am7;Ao;Mm;Ba;Ap;ADD	R3<<5, R6, R4;Ag4;Bc;Fw;Ai;Am;Bm;Aaj;Aa;Cf;Gt;AbK;Al;Gn;Abv;MVN	R7, R8;Ahy;AaL;LSL	$5, R6, R3;CBZW	R3, aa;MOVD	R4, 160(RSP);Aft;MOVD	R5, 144(RSP);Acw;Ll;ADD	R7<<5, R4, R1;AbH;Ai;Am;Bm;Gj;Aa;MOVD	160(RSP), R4;ApY;Rt;aa:;ArR;St;AsR;Adc;Vf;Qi;Cv;ab:;MOVW	84(RSP), R19;ADD	$16, R19, R2;Ac;Bf;Adc;Acx;Ald;MOVD	144(RSP), R11;MOVD	136(RSP), R13;MOVD	120(RSP), R14;MOVD	128(RSP), R15;ApP;MOVD	R5, R17;MOVD	R7, R12;Vf;Is;AcV;Abk;ac:;MOVW	R17, 76(RSP);Adz;Ba;TBZ	$63, R4, ad;MOVW	R12, 80(RSP);Aj3;Bc;Af;Ad;Ae;Pk;AaK;Abk;MOVW	80(RSP), R12;MOVD	136(RSP), R13;MOVD	120(RSP), R14;MOVD	128(RSP), R15;ApP;Cc;Aa;ad:;MOVW	(R5)(R13), R3;MOVW	(R5)(R15), R1;ADD	R2, R12, R6;ADD	$8, R6, R7;Ao;Acs;MOVD	R7, (R5)(R14);Ak;ApJ;MOVD	R6, (R5)(R16);Ba;Ap;Aa1;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn337(SB);Aa;Cf;Abh;Lp;Rw;Pg;ADD	$144, R7, R8;Ax;MOVHU	(R4)(R8), R8;Ae7;Aat;BHI	ab;Ac;Bf;Adc;Vf;Acx;Ald;Is;AcV;Da

TEXT ·Fn27(SB), $16-20
Ah;Ag;Aj;Pz;MOVD	$131071, R2;Ab7;Om;MOVD	$196606, R2;Ab7;Aav;Ay;Ab;a0:;Dx;Qy;AvW;ADD	R3>>8, R4, R3;Bj;MOVBU	(R2)(R3), R3;UBFX	$3, R1, $5, R5;ORR	R3<<5, R5, R3;AnB;Bj;MOVBU	(R2)(R3), R2;Bd;AND	$7, R1, R1;LSR	R1, R2, R1;AND	$1, R1, R0;Ay;Ab

TEXT ·Fn270(SB), $144-20
Ah;Ag;Aj;Av;Cl;Dv;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Pj;AgJ;Iw;Ko;Va;ADD	R2<<5, R8, R9;Vk;ApF;Ak;MOVD	R10, (R4)(R6);ADD	$8, R9, R10;Bg;ApF;SUB	$24, R5, R11;Br;MOVD	R10, (R4)(R11);ADD	$16, R9, R10;Bg;ApF;SUB	$16, R5, R12;Bt;MOVD	R10, (R4)(R12);ADD	$24, R9, R9;Aw;MOVD	(R4)(R9), R9;Auw;Bg;MOVD	R9, (R4)(R10);Ag6;Aw;MOVW	(R4)(R9), R13;ADD	$1, R13, R14;ADD	$8, R1, R15;Df;MOVW	(R4)(R15), R16;Aov;Tg;ADD	R16, R16, R16;Arg;MOVW	(R4)(R17), R4;Bl;Az;LDP	40(R0), (R3, R17);Aov;CSINC	HI, R16, R13, R13;CMPW	$8, R13;MOVD	$8, R14;CSEL	HI, R13, R14, R13;CMP	R17, R4;Oi;Ex;Bu;AcW;Ei;Ge;Qv;AqT;AaV;AjM;MOVD	R12, 104(RSP);Aqp;AcU;MOVD	R15, 80(RSP);MOVW	R13, 76(RSP);Bs;LSL	$5, R13, R2;Fy;Bp;Bk;Ci;Co;Md;Em;Gc;Er;MOVW	(R4)(R6), R13;ADD	$1, R13, R14;Qc;Aj6;AjG;Ajf;MOVD	104(RSP), R12;AaO;Aq;Rv;Fw;Nt;a1:;MOVW	R14, (R4)(R9);Att;ADD	R13<<5, R8, R1;MOVD	(R4)(R10), R2;ADD	$24, R1, R8;Ax;AjT;MOVD	(R4)(R12), R2;AbG;Ax;AjT;MOVD	(R4)(R11), R2;AbN;Ax;AjT;MOVD	(R4)(R6), R2;Ar;AaR;AkH;MOVW	(R4)(R9), R2;ADD	R2<<5, R1, R1;SUB	$32, R1, R6;Ak;Aa9;Wn;ADD	$148, R6, R6;Ak;Pg;Kp;Gc;a2:;SUB	$20, R1, R6;Ak;Aa9;Aet;TBNZ	$0, R6, a3;Ak;Pg;Kp;Gc;MOVW	(R4)(R9), R2;a3:;SUB	$28, R1, R1;Ar;Agy;Qu;Az;SUB	$1, R2, R0;Ay;Ab;a4:;Aq;Au;At;a5:;MOVD	R17, R0;As;Ct

TEXT ·Fn271(SB), $144-32
Ah;Ag;Aj;Av;Bx;Hs;Abx;AtS;MOVD	168(R0), R12;TBZ	$63, R12, a0;Ef;Fi;Yv;Atk;MOVW	R6, l5+28(FP);Xq;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Za;MOVD	R0, R12;Aa;a0:;MOVD	32(R0), R13;MOVW	64(R0), R14;MOVW	R14, 132(RSP);SUB	$48, R14, R15;MOVW	R15, 64(R0);SUB	$8, R14, R16;Dr;MOVW	ZR, (R13)(R16);SUB	$16, R14, R16;Dr;MOVD	ZR, (R13)(R16);MOVWU	R4, R16;MOVD	(R13)(R16), R16;SUB	$32, R14, R17;Ff;MOVD	R16, (R13)(R17);ADD	$8, R4, R16;Dr;MOVW	(R13)(R16), R16;SUB	$24, R14, R17;Ff;MOVW	R16, (R13)(R17);MOVWU	R15, R16;MOVD	ZR, (R13)(R16);SUB	$40, R14, R16;Dr;MOVW	ZR, (R13)(R16);AbA;MOVD	R12, 168(R0);SUB	$32, R14, R4;Fz;Je;Hr;Iu;MOVD	R6, R11;Li;MOVD	R15, R5;Ai;Am;Hf;AlV;STPW (R7, R8), 40(RSP);STPW (R9, R10), 48(RSP);MOVW R11, 56(RSP);CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn256(SB);MOVD	m+0(FP), R12;MOVD	32(R12), R13;MOVW	l0+8(FP), R14;Cq;MOVBU	(R13)(R14), R15;MOVD	168(R12), R16;TBNZ	$0, R15, a1;MOVW	(R13)(R14), R0;ADD	$44, R0, R0;Mp;MOVHU	(R13)(R0), R1;ORR	$512, R1, R1;MOVH	R1, (R13)(R0);Bn;a1:;ORR	$32, R15, R0;MOVB	R0, (R13)(R14);a2:;MOVW	132(RSP), R0;MOVW	R0, 64(R12);MOVD	R16, 168(R12);Ab

TEXT ·Fn272(SB), $112-20
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Aum;Gr;AvL;Mm;Ba;Ap;Os;Ly;Ok;Eh;Dg;Afw;Dz;Il;Agq;Cx;MOVD	$12, R1;Cw;Ce;Do;Eq;ADD	$8, R0, R5;Al;AdN;MOVWU	R0, R5;Afz;AsC;SUB	$4, R5, R6;Ak;Abv;AdH;Aux;Ak;Oz;MOVW	R0, (R3)(R6);En;Jw;SUB	$20, R5, R1;SUB	$8, R5, R5;Cj;Abt;AlM;MOVD	$91, R4;AaD;Ai;Am;Hf;AlV;AnX;Aa;Dx;AtH;Bj;AfJ;AgB;ADD	R4<<5, R3, R3;Zp;Bj;Bh;Akx;AbT;AcK;Fe;Aa4;AbX;MOVD	·_consts+224(SB), R6;MOVW	(R2)(R6), R6;Ba;Ap;Os;Ab2;Oj;AnG;Dg;Ux;To;Kd;Cx;Bq;Cw;Aa;Dx;Bh;Uk;Akx;a1:;Td;Al;AlK;Fe;Akj;MOVD	·_consts+224(SB), R5;Aa4;Ba;Ap;Ty;Lx;Ks;Eh;Dg;Nm;Dz;Gx;Cx;Cw;Ce;Do;Eq;Cj;Ee;Uk;a2:;MOVD	96(RSP), R1;Aa3;AsP;Adp;Agg;Ap;Ab;a3:;Ca;Bq;Au;At;a4:;As;a5:;Ca;Au;At;a6:;As;a7:;Ca;Bq;Au;At;a8:;As;Ct

TEXT ·Fn276(SB), $16-28
Ah;Ag;Aj;Av;Bx;Hs;Bz;Oe;Al;Fa;Aas;Wc;Ar;Sg;ADD	R2, R1, R0;SUB	R2, R5, R1;Cn;a0:;Cg;MOVD	$1814459, R0;a1:;At4;MOVW	R1, (R3)(R2);Bw;Ab

TEXT ·Fn278(SB), $16-20
Ah;Ag;Aj;Dx;ADD	$16, R1, R3;Bj;MOVBU	(R2)(R3), R4;Fe;Ac4;Ahv;MOVW	R4, (R2)(R5);Td;Al;Aa4;Ha;Lr;Amq;Ar;Aty;MOVB	ZR, (R2)(R3);Hb;a0:;MOVWU	R4, R6;MOVB	(R2)(R6), R6;Amq;Ar;MOVBU	R6, R7;MOVW	R7, (R2)(R1);TBNZ	$31, R6, a1;Fl;Mx;a1:;SUB	R4, R5, R8;CMPW	$1, R8;Jc;Ha;Ud;Dq;a2:;CMNW	$32, R6;Ks;CMNW	$62, R6;Ri;Ha;Ud;Dq;a3:;AND	$31, R6, R6;Ago;Cr;Fj;a4:;CMNW	$17, R6;BLS	a9;SUB	$240, R7, R7;MOVW	R7, (R2)(R1);CMNW	$12, R6;Th;Ha;Ud;Dq;a5:;ADD	$1, R4, R6;Ak;MOVBU	(R2)(R6), R6;Aj6;Aw;MOVD	·_consts+240(SB), R10;ADD	R9>>4, R10, R9;Aw;MOVB	(R2)(R9), R9;Aw;MOVW	R7, R10;AnO;LSR	R10, R9, R9;Ha;TBNZ	$0, R9, a6;Ud;Dq;a6:;AND	$63, R6, R6;ORR	R7<<6, R6, R6;Ago;CMPW	$2, R8;Il;Ha;MOVD	$2, R8;Dq;a7:;ADD	$2, R4, R7;Ao;Ao6;Aiw;MOVBU	R7, R9;CMPW	$63, R9;Wj;Ha;MOVD	$2, R8;Dq;a8:;AeY;Dt;a9:;AND	$15, R6, R6;Ago;MOVD	·_consts+232(SB), R7;ADD	R7, R6, R7;Ao;Ao6;ADD	$1, R4, R9;Aw;Ao7;Ao;UBFX	$5, R9, $3, R10;MOVW	R10, R10;LSR	R10, R7, R7;Ha;TBNZ	$0, R7, aa;Ud;Dq;aa:;AND	$63, R9, R7;AeX;ab:;AiR;Auc;Ago;CMPW	R8, R0;Vz;ac:;ADD	R0, R4, R7;Ao;Ao6;Aiw;AiR;AeD;BHI	ad;Auc;Ago;ADD	$1, R0, R1;Ha;Mx;ad:;Ha;AaO;Dq;ae:;Ha;af:;AeV;MOVW	R4, (R2)(R1);Fy;ag:;MOVB	R1, (R2)(R3);ah:;Aiu;Ay;Ab

TEXT ·Fn279(SB), $112-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;a1:;Bl;AuV;Afn;Cd;Af;Ad;Ae;Ac;Gg;Cb;Aa;a2:;Hn;Al;AaU;Ac5;CBNZW	R2, a3;Eo;Cp;a3:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Fw;Le;a4:;CBNZW	R6, al;Gn;CMPW	$59, R6;BNE	bm;Ur;Vr;Ak;MOVD	R6, 72(RSP);MOVBU	(R4)(R6), R7;Ra;MOVD	R8, 64(RSP);Yg;ADD	R7, R9, R7;Yw;Ana;Aw;MOVD	R9, 56(RSP);AfU;Ky;BHI	a5;Abs;Wz;JMP	b2;a5:;MOVWU	R7, R11;AoY;MOVBU	R11, R12;Agj;TBNZ	$31, R11, a6;Kh;Or;a6:;SUB	R7, R10, R10;Aoa;Il;Nb;Fk;a7:;CMNW	$32, R11;Mr;CMNW	$62, R11;Ok;Nb;Fk;a8:;AND	$31, R11, R10;AsV;Di;Hb;a9:;CMNW	$17, R11;BLS	ae;SUB	$240, R12, R12;Agj;CMNW	$12, R11;BLS	aa;Nb;Fk;aa:;Amj;Br;AeR;Aqs;Ck;MOVD	·_consts+240(SB), R14;ADD	R13>>4, R14, R13;Ck;MOVB	(R4)(R13), R13;Ck;MOVW	R12, R14;AND	$31, R14, R14;LSR	R14, R13, R13;TBNZ	$0, R13, ab;Nb;Fk;ab:;AND	$63, R11, R11;Av6;Yu;CMPW	$2, R10;Jd;Apo;Fk;ac:;ADD	$2, R7, R12;Bt;Acg;AoG;MOVBU	R12, R13;CMPW	$63, R13;BLS	ad;Apo;Fk;ad:;Ai2;Mx;ae:;AND	$15, R11, R11;Yu;AvR;Ahn;Bt;Acg;ADD	$1, R7, R13;Ck;AeS;Bt;UBFX	$5, R13, $3, R14;MOVW	R14, R14;LSR	R14, R12, R12;TBNZ	$0, R12, af;Nb;Fk;af:;AND	$63, R13, R12;Ov;ag:;AiQ;Aub;Yu;AeF;BEQ	aj;MOVD	R11, R10;ah:;Anv;Ao;AeT;Aiw;AiR;AeD;BHI	ai;ORR	R10<<6, R7, R7;Agr;ADD	$1, R2, R7;Or;ai:;Um;aj:;Ack;Agr;AcF;ak:;MOVB	R7, (R4)(R6);JMP	b2;al:;Gu;Pg;AbG;Ax;MOVBU	(R4)(R8), R9;AnK;Gc;Lq;Ak;Aa9;AeK;BHI	am;Abs;MOVB	ZR, (R4)(R8);Cn;am:;MOVWU	R7, R9;MOVB	(R4)(R9), R9;MOVBU	R9, R10;AsV;TBNZ	$31, R9, an;Xb;JMP	b1;an:;Al8;Ah4;BNE	ao;Gf;Py;ao:;CMNW	$32, R9;Aad;CMNW	$62, R9;BHS	ap;Gf;Py;ap:;AND	$31, R9, R6;Pm;Di;JMP	ay;aq:;CMNW	$17, R9;BLS	av;SUB	$240, R10, R10;AsV;CMNW	$12, R9;BLS	ar;Gf;Py;ar:;ADD	$1, R7, R9;Aw;MOVBU	(R4)(R9), R9;MOVD	R9, R11;Br;MOVD	·_consts+240(SB), R12;ADD	R11>>4, R12, R11;Br;AoY;Br;MOVW	R10, R12;AND	$31, R12, R12;LSR	R12, R11, R11;TBNZ	$0, R11, as;Gf;Py;as:;AND	$63, R9, R9;ORR	R10<<6, R9, R9;AlG;Wr;BNE	at;MOVD	$2, R6;Py;at:;ADD	$2, R7, R10;Bg;Apa;EOR	$-128, R10, R10;MOVBU	R10, R11;CMPW	$63, R11;BLS	au;MOVD	$2, R6;Py;au:;Ai2;JMP	ax;av:;AND	$15, R9, R9;AlG;MOVD	·_consts+232(SB), R10;ADD	R9, R10, R10;Bg;Apa;Amj;Br;AeR;Bg;UBFX	$5, R11, $3, R12;MOVW	R12, R12;LSR	R12, R10, R10;TBNZ	$0, R10, aw;Gf;Py;aw:;AND	$63, R11, R10;Ov;ax:;MOVBU	R10, R10;ORR	R9<<6, R10, R9;AlG;CMPW	R6, R2;BEQ	b0;Afv;ay:;Anv;Ao;AeT;Aiw;AiR;AeD;BHI	az;Auc;Pm;ADD	$1, R2, R5;JMP	b1;az:;Xr;b0:;Ack;Agr;Sb;b1:;MOVB	R5, (R4)(R8);Cn;b2:;Bl;TBZ	$63, R3, b3;Cd;Af;Ad;Ae;Ac;Fn;Le;Afc;MOVD	64(RSP), R8;MOVD	56(RSP), R9;Cb;Aa;b3:;AfT;Kg;CMPW	$10, R7;Gv;AkJ;MOVBU	(R4)(R6), R10;ADD	R10, R7, R7;Yw;AfU;Ky;BHI	b4;Abs;Wz;JMP	bl;b4:;MOVWU	R7, R11;AoY;MOVBU	R11, R12;Agj;TBNZ	$31, R11, b5;MOVD	$1, R11;JMP	bk;b5:;SUB	R7, R10, R13;CMPW	$1, R13;BNE	b6;Ky;Acm;Tw;b6:;CMNW	$32, R11;BHS	b8;CMNW	$62, R11;BHS	b7;Ky;Acm;Tw;b7:;AND	$31, R11, R11;Yu;Di;JMP	bg;b8:;CMNW	$17, R11;BLS	bd;SUB	$240, R12, R12;Agj;CMNW	$12, R11;BLS	b9;Ky;Acm;Tw;b9:;Amj;Br;AeR;MOVD	R11, R14;Cq;MOVD	·_consts+240(SB), R15;ADD	R14>>4, R15, R14;Cq;MOVB	(R4)(R14), R14;Cq;MOVW	R12, R15;AND	$31, R15, R15;LSR	R15, R14, R14;Ky;TBNZ	$0, R14, ba;Acm;Tw;ba:;AND	$63, R11, R11;Av6;Yu;CMPW	$2, R13;BNE	bb;Ky;MOVD	$2, R13;Tw;bb:;ADD	$2, R7, R12;Bt;Acg;AoG;MOVBU	R12, R14;CMPW	$63, R14;BLS	bc;Ky;MOVD	$2, R13;Tw;bc:;Ai2;JMP	bf;bd:;AND	$15, R11, R11;Yu;AvR;Ahn;Bt;Acg;ADD	$1, R7, R14;Cq;MOVBU	(R4)(R14), R14;Bt;UBFX	$5, R14, $3, R15;MOVW	R15, R15;LSR	R15, R12, R12;Ky;TBNZ	$0, R12, be;Acm;Tw;be:;AND	$63, R14, R12;Ov;bf:;AiQ;Aub;Yu;CMPW	R13, R2;BEQ	bi;bg:;ADD	R2, R7, R12;Bt;Acg;AoG;AiQ;CMPW	$63, R12;BHI	bh;Aub;Yu;ADD	$1, R2, R11;Ky;JMP	bk;bh:;Ky;MOVD	R2, R13;Tw;bi:;Ky;bj:;Ack;Agr;MOVD	R13, R11;bk:;MOVB	R11, (R4)(R6);bl:;BHI	b2;Cn;bm:;Az;Ab

TEXT ·Fn28(SB), $16-20
Ah;Ag;Aj;Pz;SUB	$48, R1, R2;CMPW	$10, R2;Wc;Cr;Cs;a0:;MOVD	$131071, R2;Ab7;Rm;MOVD	$196606, R2;Ab7;CSET	LO, R1;Bn;a1:;Dx;Qy;AvW;ADD	R3>>8, R4, R3;Bj;MOVBU	(R2)(R3), R3;UBFX	$3, R1, $5, R5;ORR	R3<<5, R5, R3;AnB;Bj;MOVBU	(R2)(R3), R2;Bd;AND	$7, R1, R3;LSR	R3, R2, R2;AND	$1, R2, R1;a2:;Wp;CSET	NE, R0;a3:;Ay;Ab

TEXT ·Fn283(SB), $80-12
Ah;Ag;Aj;Kj;Sw;Cy;Af;Ad;Ae;Ac;Fu;Aa;a0:;Bz;a1:;Ht;AuU;AcJ;Cy;Af;Ad;Ae;Ac;Afb;Fu;Aa;a2:;Qz;Et;Vr;Ak;MOVBU	(R3)(R6), R7;ADD	R7, R5, R5;AdE;Kr;Bb;Du;Ab8;BHI	a3;AgQ;Bb;Agx;Ao3;Fk;a3:;AlS;MOVB	(R3)(R7), R7;Amr;Ax;MOVBU	R7, R9;AlF;TBNZ	$31, R7, a4;Ou;My;a4:;AuI;Ab4;Kd;Ou;Hb;a5:;CMNW	$32, R7;Ps;CMNW	$62, R7;Oj;Ou;Hb;a6:;AND	$31, R7, R4;MOVW	R4, (R3)(R8);Nb;Dq;a7:;CMNW	$17, R7;BLS	ac;SUB	$240, R9, R9;AlF;CMNW	$12, R7;Wj;Ou;Hb;a8:;ADD	$1, R5, R7;Ao;AaC;AcP;Bg;MOVD	·_consts+240(SB), R11;ADD	R10>>4, R11, R10;Bg;MOVB	(R3)(R10), R10;Bg;MOVW	R9, R11;AND	$31, R11, R11;LSR	R11, R10, R10;TBNZ	$0, R10, a9;Ou;Hb;a9:;AND	$63, R7, R7;ORR	R9<<6, R7, R7;Atn;Ah7;Jl;MOVD	$2, R4;Hb;aa:;ADD	$2, R5, R9;Aw;AeQ;EOR	$-128, R9, R9;MOVBU	R9, R10;CMPW	$63, R10;BLS	ab;MOVD	$2, R4;Hb;ab:;MOVD	$3, R10;Fs;ac:;AND	$15, R7, R7;Atn;MOVD	·_consts+232(SB), R9;ADD	R9, R7, R9;Aw;AeQ;ADD	$1, R5, R10;Bg;MOVBU	(R3)(R10), R10;Aw;UBFX	$5, R10, $3, R11;MOVW	R11, R11;LSR	R11, R9, R9;TBNZ	$0, R9, ad;Ou;Hb;ad:;AND	$63, R10, R9;Apo;ae:;MOVBU	R9, R9;ORR	R7<<6, R9, R7;Atn;CMPW	R4, R10;Wa;Nk;af:;ADD	R10, R5, R5;Al;Tz;EOR	$-128, R5, R5;MOVBU	R5, R5;Ah9;BHI	ag;ORR	R4<<6, R5, R4;MOVW	R4, (R3)(R8);ADD	$1, R10, R4;My;ag:;Aqq;ah:;MOVD	$-1, R5;MOVW	R5, (R3)(R8);ai:;MOVB	R4, (R3)(R6);aj:;AgQ;Bb;Et;Al1;Ah6;Aaa;Xb;Rs;ak:;MOVD	R4, 56(RSP);Ht;Dp;Bq;Ai;Dd;CALL ·Fn27(SB);Bv;Ce;Do;Eq;Gz;Acd;Cj;Ac;Ir;MOVD	56(RSP), R4;al:;An6;Du;SUB	$45, R4, R5;AeC;Wg;CMPW	$95, R4;Gv;Dp;Ab

TEXT ·Fn284(SB), $128-16
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;Vs;Ak;Ev;ADD	$4, R2, R8;Ax;Aft;Sk;Aio;Th;Oz;AlP;ADD	$8, R1, R11;Br;Yh;MOVW	(R5)(R10), R13;AeL;Ri;MOVD	R10, 88(RSP);MOVD	R11, 80(RSP);ADD	R12, R12, R3;CMPW	R3, R9;CSEL	LO, R3, R9, R3;CMPW	$8, R3;MOVD	$8, R7;CSEL	HI, R3, R7, R3;AdA;CBNZW	R13, a1;AvL;Mm;Ba;Ap;Os;Ly;We;Eh;Dg;Afw;Dz;Pt;Cx;Cd;Cw;Ce;Do;Eq;Bn;a1:;MOVD	·_consts+160(SB), R7;Mm;Ba;Ap;Os;Ly;Rl;Eh;Dg;Afx;Dz;Mt;La;Afh;Ee;Kv;Bk;Ci;Co;Ee;Cz;Dc;a2:;Md;Ka;MOVW	R8, (R3)(R6);Fc;AfM;Rt;AkE;Ac;An;MOVD	88(RSP), R10;Ey;MOVD	R0, R13;Aa;a3:;MOVW	R13, (R5)(R10);SUB	R7, R9, R3;CBZW	R3, a4;Oy;MOVD	R4, 72(RSP);ADD	R7, R13, R1;Bi;Ai;Am;Bm;Tl;Aa;Ac;An;Xn;Id;Fc;Rt;a4:;Sk;Atu;a5:;TSTW	$65535, R9;Vy;Oy;Qy;Uo;Bd;MOVD	R2, 88(RSP);Eo;Da;a6:;Ap;Ab;a7:;Hp;a8:;Oa;AuS;Agp;Af;Ad;Ae;MOVD	88(RSP), R2;Ju;Id;Vd;Rt;By;Aa;a9:;MOVW	(R5)(R3), R4;Ahv;Bb;MOVBU	(R5)(R4), R7;MOVW	(R5)(R2), R9;ADD	R9, R6, R9;Aw;AiP;CMPW	$1, R7;BGT	aa;AhO;CMPW	$5, R9;Lt;MOVD	·_consts+248(SB), R7;AnL;Ao;Qm;Dq;aa:;CMPW	$2, R7;Kf;CMPW	$5, R9;Lt;MOVD	·_consts+264(SB), R7;AnL;Ao;Qm;Dq;ab:;CMPW	$3, R7;Lv;CMPW	$5, R9;Lt;MOVD	·_consts+256(SB), R7;AnL;Ao;Ar4;ac:;MOVD	R9, R7;Dq;ad:;CMPW	$4, R7;Lw;MOVD	$4, R7;Dq;ae:;Fz;af:;MOVB	R7, (R5)(R4);MOVHU	(R5)(R8), R4;Ta;MOVHU	R6, R7;CMPW	R4, R7;BLO	a7;Hp;Cu;ag:;Ca;Bq;Au;At;ah:;As;ai:;Ca;Bq;Au;At;aj:;As;Ct

TEXT ·Fn288(SB), $176-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Vr;Ak;AqQ;Ev;Kg;Gs;Amr;Ax;Sj;Ny;Ake;Um;Bi;Rs;a1:;Ack;a2:;TBZ	$31, R7, ab;Rc;Ao;Afq;Np;AlE;Ami;CBZW	R9, a6;AlP;ADD	R3, R8, R11;Ad5;ADD	$8, R1, R13;Ck;ArW;ArV;Aaq;Oi;MOVW	R9, 100(RSP);Aqn;Aqx;Anp;Aaq;Avm;Aia;ApC;CSEL	HI, R11, R12, R11;Adx;CBNZW	R15, a3;Ard;AkM;Ba;Ap;AiA;Ah0;We;Eh;Dg;Afw;Dz;Pt;Cx;Rz;Cw;Ce;Do;Eq;Cp;a3:;AvO;AkM;Ba;Ap;AiA;Ah0;Rl;Eh;Dg;Afx;Dz;Mt;Bs;AjR;AjP;Bp;Bk;Ci;Co;Ee;Cz;Dc;a4:;Rv;AsE;AdH;AaI;MOVW	(R3)(R6), R8;Asf;MOVD	128(RSP), R10;Ey;Aqm;Cj;a5:;MOVD	R5, 152(RSP);Afm;MOVW	R15, (R5)(R10);ADD	R8, R15, R1;Bi;Akg;Ai;Am;Bm;Tl;ApV;Acw;AkO;Bf;ADD	R3, R6, R6;Ta;Qx;Aa;Ac;An;Rw;Ox;Adr;Hg;a6:;CBZW	R3, a7;Up;Aj3;Qz;AfY;ADD	R8, R4, R1;Ai;Am;Bm;Gj;Aa;Ac;Bf;Nd;AaK;Rw;Uf;Adr;a7:;Ny;Gh;Qm;AnK;Ih;Ao;MOVB	ZR, (R5)(R7);AbD;Ao;AfZ;Aml;ADD	$20, R1, R11;Br;Yh;Ar3;Aoo;Jk;Afq;AjN;ADD	R12, R12, R12;Aoo;CSINC	HI, R12, R9, R9;CMPW	$8, R9;ApB;CSEL	HI, R9, R10, R9;Abr;LSL	$3, R9, R2;CBNZW	R1, a8;AvJ;AkL;Ba;Ap;Wx;Aam;Rk;Eh;Dg;Mg;To;Lw;Bs;Cy;Bp;Ce;Do;Eq;Dn;a8:;Arf;AkL;Ba;Ap;Wx;Aam;Kt;Eh;Dg;Afx;Dz;Jd;Bs;Bp;Bk;Ci;Co;Ee;Cz;Dc;a9:;Ajn;Fd;AdH;Rw;MOVW	(R3)(R6), R9;Aml;Uf;Adr;Ey;By;Cj;Bf;aa:;MOVW	R10, (R5)(R6);ADD	R9<<3, R1, R2;At0;MOVW	R8, (R5)(R9);Ji;Bd;MOVW	R3, (R5)(R2);MOVW	R1, (R5)(R7);MOVHU	(R5)(R6), R1;Aud;ab:;Ap;MOVHU	R7, R0;Bw;Ab;ac:;Ca;Bq;Au;At;ad:;As;ae:;Ca;Au;At;af:;As;ag:;Ca;Bq;Au;At;ah:;As;ai:;Ca;Bq;Au;At;aj:;As;ak:;ADD	$8, R8, R8;AjP;al:;Adz;MOVW	R8, 96(RSP);Ba;TBZ	$63, R4, am;MOVD	R5, 152(RSP);Bc;Af;Ad;Ae;Ac;Pk;Bf;Acw;Rw;Em;Alh;Ajq;MOVW	l1+12(FP), R10;Cc;Aa;am:;ADD	$4, R8, R11;Br;Jz;CMPW	R11, R3;Aag;MOVW	(R5)(R9), R6;MOVWU	R8, R7;Mm;Ba;Ap;ADD	R6, R5, R1;AcE;Ai;Am;Bm;CALL ·Fn15(SB);Fb;Es;AaM;Acz;CBZW	R0, ao;Ca;Ac;Pk;Bf;Em;Alh;Ajq;MOVW	l1+12(FP), R10;Hc;Rw;an:;ADD	$1, R2, R11;CMPW	R11, R7;Aaf;AcE;Cn;ao:;Ca;Ac;An;Bf;Hc;Aga;Rw;Bn

TEXT ·Fn289(SB), $80-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Gn;Wm;Xy;Sh;Bl;Az;Jn;Gy;Oj;Ex;Bu;If;Ec;Kd;Qe;Cx;Dm;Cw;Aa;Cf;Cl;Ac;Jr;a1:;Lq;Ak;AtA;Akk;Hn;Al;Gn;Wn;Xy;Sh;Bl;Az;Jn;Gy;Ks;Ex;Bu;If;Ec;Gx;Qe;Cx;Dm;Cw;Ce;Ip;Ho;Cj;Ac;Jr;a2:;ADD	$20, R1, R1;Ar;Agy;Akk;Az;Ab;a3:;Aq;Bc;Au;At;a4:;As;a5:;Aq;Bc;Au;At;a6:;As;Ct

TEXT ·Fn29(SB), $80-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;AdU;Dp;MOVD	$16, R1;Ai;Dd;Kx;Bv;Ce;Ho;Ro;AsM;Ip;AaT;Hq;Cp;a1:;Be;a2:;Jw;Ew;Ab;a3:;Ahk;Ak;Wz;Lp;Nh;a4:;AdZ;Ad3;Agn;Cj;Af;Ad;Ae;Ce;Rx;Af5;By;Asn;a5:;CMPW	$16, R5;Gx;Nh;Bn

TEXT ·Fn290(SB), $16-20
Ah;Ag;Aj;Dx;AgN;Ar;Aa2;Ay;Ab

TEXT ·Fn291(SB), $16-20
Ah;Ag;Aj;Dx;Od;Ar;Aa2;Ay;Ab

TEXT ·Fn292(SB), $16-20
Ah;Ag;Aj;Dx;Aha;Ar;Aa2;Ay;Ab

TEXT ·Fn293(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;Hn;Al;Eu;Aks;Aht;Nz;Eu;Ji;Bd;Pf;Bj;Abm;Ar;Pe;Ahl;Bw;Ab

TEXT ·Fn294(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;Zo;Al;Eu;Aks;Aht;Nz;Eu;Ji;Bd;Pf;Bj;Abm;ADD	$24, R1, R1;Ar;Pe;Ahl;Bw;Ab

TEXT ·Fn295(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;ADD	$96, R1, R5;Al;Eu;LSL	$5, R2, R6;SUB	R2<<2, R6, R2;Ahx;Vt;Al;AbE;Bd;Bj;Eu;Pf;Abm;AbV;ADD	$84, R1, R1;Ar;Pe;ADD	R5<<3, R1, R0;Bw;Ab;a0:;Be;Bw;Ab

TEXT ·Fn296(SB), $16-20
Ah;Ag;Aj;Av;Bz;ADD	$96, R1, R1;Ar;Sg;LSL	$5, R2, R4;SUB	R2<<2, R4, R2;Ant;Od;Ar;AfL;Ay;Ab

TEXT ·Fn297(SB), $80-20
Ah;Ag;Aj;Av;Bz;AcJ;ADD	$60, R1, R4;Bb;Du;AoR;ADD	R2<<2, R2, R2;Ahu;As9;Bh;ADD	$38, R2, R5;Cn;a0:;ADD	$20, R5, R5;Hp;a1:;Oa;TBZ	$63, R1, a2;Agn;Af;Ad;Ae;MOVW	56(RSP), R2;Afb;Af5;By;Aa;a2:;AdR;Ars;TBNZ	$3, R4, a0;SUB	$6, R5, R5;Al;MOVHU	(R3)(R5), R5;MOVD	$65535, R6;CMPW	R6, R5;Gx;Bi;Cv;a3:;Amt;Ak;MOVHU	(R3)(R6), R6;Ts;BLO	a5;TBNZ	$1, R4, a4;Bi;Cv;a4:;Gw;Bi;Cv;a5:;TBNZ	$8, R4, a6;Di;Cv;a6:;Bd;MOVHU	(R3)(R2), R2;Wq;CSET	EQ, R2;a7:;AaP;Cj;Ay;Ab

TEXT ·Fn298(SB), $96-28
Ah;Ag;Aj;Av;Bx;Cf;AgT;Al;Dk;Eu;Aak;Ed;Db;Ef;Fi;Gm;Ath;AbD;Ao;Si;Je;Bn;a0:;Dy;Qa;Bw;Ab;a1:;ADD	$8, R7, R7;a2:;AdK;Nw;Eg;TBZ	$63, R6, a3;Dm;Af;Ad;Ae;Ac;An;Bf;Ds;Adg;Fq;Ka;Fv;Aa;a3:;ADD	$4, R7, R9;Aw;Mj;Rr;Jd;Ny;Mj;MOVWU	R7, R10;Aa7;Anj;CMPW	R9, R2;Oh;MOVW	R9, 60(RSP);Iu;Ch;a4:;Sz;a5:;Eg;Au3;AsX;Dm;Af;Ad;Ae;Ac;An;Bf;Ds;Adg;Fq;Ka;MOVW	60(RSP), R9;Ak7;Fv;Aa;a6:;AnI;Br;AeR;ADD	R2, R10, R12;Bt;Acg;Tq;Ke;CBZW	R11, a7;Hx;Rh;Nn;Dt;a7:;Nn;Dt;a8:;Hx;Zy;a9:;Nn;Dt;aa:;Tq;Acl;Nb;CSEL	HI, R9, R10, R11;ab:;CBZW	R11, ad;ac:;Kq;CMPW	R8, R5;Lu;Pw;ad:;Dy;AaY;Bw;Ab

TEXT ·Fn299(SB), $112-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;Bz;MOVD	·_consts+152(SB), R4;Pd;Su;Ap;Na;Ep;Ol;Gd;Bu;Mg;Ei;Jl;Cx;MOVD	$168, R1;Cw;Ys;Ce;Do;Uo;Ho;MOVD	R3, 72(RSP);By;MOVD	$76, R3;Cj;Bi;Ai;Am;Bm;Tl;Yl;ADD	$140, R2, R3;Bj;Fn;AcX;ADD	$132, R2, R3;Bj;MOVD	$-4294967296, R5;AjZ;ADD	$124, R2, R3;Bj;AaD;MOVD	R6, (R4)(R3);ADD	$116, R2, R3;Bj;AcX;ADD	$108, R2, R3;Bj;AjZ;ADD	$100, R2, R3;Bj;MOVD	R6, (R4)(R3);ADD	$92, R2, R3;Bj;AcX;ADD	$84, R2, R3;Bj;AjZ;ADD	$76, R2, R3;Bj;MOVD	$4294967295, R5;AjZ;ADD	$148, R2, R3;Bj;AcX;ADD	$156, R2, R3;Bj;AcX;ADD	$164, R2, R3;Bj;MOVW	ZR, (R4)(R3);MOVD	·_consts+152(SB), R3;AfS;Xn;Ba;Aa;Ap;Na;Ep;Mr;Gd;Bu;Mg;Ei;Ke;Cx;MOVD	$192, R1;Cw;Ce;Do;Mn;ADD	$24, R4, R5;Al;ADD	$32, R4, R6;Ak;Aeb;Ao;ADD	$44, R4, R8;Ax;MOVD	168(R2), R9;AsI;MOVD	$8, R5;AdF;MOVW	(R3)(R8), R5;MOVW	(R3)(R7), R1;CMPW	$7, R5;BHI	a3;Qg;Pa;CBNZW	R1, a1;AvK;Ga;Auk;Afo;AoM;Gk;Ps;Ij;Tx;Mg;Tn;Hv;Bs;Cj;MOVD	$192, R1;Bp;Ce;Do;Eq;Bn;a1:;MOVD	·_consts+160(SB), R5;Ga;Auk;Afo;AoM;Gk;Oi;Ij;Tx;MOVD	Ty5(SB), R3;Aew;Ge;Bs;Cj;MOVD	$192, R2;Bp;Bk;Ci;Co;Ee;Cz;Dc;a2:;Le;MOVD	$8, R6;Abp;Ne;By;MOVD	R4, R9;Mn;a3:;MOVW	R1, (R3)(R7);MOVD	R9, 168(R2);Ca;Ew;Ab;a4:;Cd;Au;At;a5:;As;a6:;Au;At;a7:;As;a8:;Aq;Au;At;a9:;As;aa:;Aq;Au;At;ab:;As;Ct

TEXT ·Fn300(SB), $16-16
Ah;Ag;Aj;Av;Jq;ADD	$76, R1, R1;Ar;MOVW	R2, (R0)(R1);Ab

TEXT ·Fn301(SB), $96-20
Ah;Ag;Aj;Av;Bx;Bh;De;Fi;Bc;Af;Ad;Ae;Ac;Bf;Cc;Aa;a0:;Bo;Jf;Agp;Aum;Gr;ADD	$48, R1, R7;Ao;AdO;Ahc;Ao;AdO;ADD	$28, R1, R7;Ao;AdO;ADD	$16, R3, R7;Ao;Acs;Auz;Ax;Afp;ADD	$8, R3, R7;Ao;Acs;SUB	$16, R6, R8;Ax;Afp;Bj;Xg;SUB	$24, R6, R7;Ao;MOVD	R3, (R5)(R7);En;Az;Ii;SUB	$24, R6, R2;Ai;Am;CALL Fn302(SB);Aa;Bz;Hk;ADD	$56, R4, R5;Al;Dk;Fa;AbX;Xs;MOVW	R5, 76(RSP);ADD	$52, R4, R2;Bd;Pc;Ji;Bq;Cs;a1:;ADD	$164, R4, R1;Ar;Di;Ot;ADD	$80, R4, R1;Ar;MOVW	R5, (R3)(R1);ADD	$140, R4, R1;Ar;Afy;ADD	$165, R4, R1;Ar;MOVH	ZR, (R3)(R1);ADD	$84, R4, R1;Ar;AlL;ADD	$167, R4, R1;Ar;MOVB	ZR, (R3)(R1);At3;An;Ady;ADD	$148, R4, R1;Ar;Afy;ADD	$156, R4, R1;Ar;Afy;MOVW	64(RSP), R1;Agg;Dy;Ab;a2:;AbE;a3:;Eg;Au2;Alu;Abo;Dm;Af;Ad;Ae;Qp;Adi;Xo;Hk;Asv;Fv;Aa;a4:;Ix;MOVD	$-1, R8;MOVW	R8, (R3)(R7);Dh;An7;Ej;Cn

TEXT ·Fn303(SB), $16-28
Ah;Ag;Aj;Av;Bx;Pz;CMPW	$0, R3;AeV;CSEL	NE, R3, R4, R3;Aar;Lr;Cf;ADD	$112, R1, R5;Al;MOVW	R3, (R4)(R5);ADD	$108, R1, R1;Ar;Abl;a0:;CSET	LS, R0;Bw;Ab

TEXT ·Fn304(SB), $128-28
Ah;Ag;Aj;Av;Bx;Hs;Abx;Fh;Ji;Bd;Ac9;Am8;Ao;Ph;CMPW	R2, R7;Om;ADD	$52, R1, R8;Ax;Pi;AoR;Zu;ADD	R8, R2, R2;Cn;a0:;ADD	$64, R1, R2;a1:;Zp;Bj;Abc;Ab9;Zz;Am7;Ao;Ph;LSL	$2, R3, R3;Anz;ADD	R7, R3, R3;Cs;a2:;ADD	$64, R1, R3;a3:;MOVWU	R4, R7;MOVWU	R5, R8;ADD	$4, R3, R9;Aw;AmW;Bg;MOVD	168(R0), R11;Ub;MOVB	R12, (R6)(R7);MOVB	R12, (R6)(R8);Sm;AkT;CBZW	R10, a4;Ed;Yv;Atk;AcN;Sc;AcR;AdM;MOVW	R10, 64(RSP);Bd;MOVD	R2, 88(RSP);Bj;Xs;AfC;Cg;Da;a4:;Cg;a5:;CMPW	R9, R1;Ps;a6:;At3;MOVB	ZR, (R6)(R1);a7:;MOVD	R11, 168(R0);Ab;a8:;AlW;TBZ	$63, R11, a9;MOVW	R1, 72(RSP);Aln;Rz;Af;Ad;Ae;Qo;MOVD	88(RSP), R2;Xo;Fr;Nx;Lz;Lb;AcD;Abg;MOVW	64(RSP), R10;Af8;AjI;Aa;a9:;AeL;Aab;MOVW	(R6)(R2), R13;LSL	$5, R1, R14;SUB	R1<<2, R14, R14;Ahp;Amu;Cq;Ac8;MOVW	(R6)(R3), R15;LSL	$5, R12, R16;SUB	R12<<2, R16, R16;ADD	R16, R15, R15;ADD	$16, R15, R16;Dr;Af1;Aov;Wa;Ck;MOVW	(R6)(R13), R13;Df;MOVW	(R6)(R15), R15;Aot;BHI	ae;BLO	ag;Cq;MOVD	(R6)(R14), R14;TBNZ	$0, R14, aa;AgU;Cq;Ac8;Dt;aa:;LSR	$56, R14, R14;ab:;Dr;Ann;MOVD	(R6)(R16), R14;TBNZ	$0, R14, ac;AgU;Cq;Ac8;Ez;ac:;LSR	$56, R14, R14;ad:;ADD	R15, R14, R14;Wt;Rk;ae:;AiJ;Or;af:;BLS	ai;ag:;MOVB	ZR, (R6)(R7);Amd;Rs;ah:;ADD	$24, R13, R13;Ck;MOVW	(R6)(R13), R13;ADD	$24, R15, R14;Cq;Ac8;Wt;BEQ	aj;ai:;AiJ;MOVB	ZR, (R6)(R7);aj:;Amd;ak:;Sy;al:;CMPW	R10, R1;BLO	a8;Xq;Ch;am:;Dc;Cu

TEXT ·Fn305(SB), $16-20
Ah;Ag;Aj;Av;Bz;AgS;Bb;Amy;Al;Fa;ADD	$16, R2, R6;Ak;Yd;Du;Ts;Wf;Ais;Ha;CSET	EQ, R7;TSTW	R6, R7;BNE	a0;Be;Cv;a0:;Lq;Ak;Yd;Ix;Ye;Wu;BLO	a4;Amr;Ax;ADD	$4, R2, R9;Aw;AfP;AfQ;Lu;Aca;BLO	a4;a1:;Ha;Pq;Be;Cv;a2:;Wu;Jj;Be;Cv;a3:;Aca;Hu;Be;Cv;a4:;AmA;Al;Fa;Ha;BHI	a5;Be;Cv;a5:;Qz;Du;Vt;Al;Fa;Ha;BLS	a6;Cr;Cv;a6:;CSET	EQ, R4;Ii;Ar;Sg;AbE;Bd;Pc;Ab5;CSET	HI, R1;AND	R1, R4, R0;a7:;Ay;Ab

TEXT ·Fn306(SB), $16-20
Ah;Ag;Aj;Av;Bz;AgS;Bb;Du;Aea;Al;Fa;Ha;Om;Be;Ch;a0:;Qz;Du;Nz;Fa;Ha;Ms;Gv;Be;Ch;a1:;Ag5;Bb;Du;Ag8;Al;Fa;Ha;Wi;Be;Ch;a2:;ADD	$20, R1, R4;Bb;Du;AmA;Al;Fa;Ha;Ri;Be;Ch;a3:;Kr;Bb;Du;Vt;Al;Fa;Ha;BLS	a4;Cr;Ch;a4:;CSET	EQ, R4;Amq;Ar;Sg;AbE;Bd;Pc;Ab5;CSET	HS, R1;AND	R1, R4, R0;a5:;Ay;Ab

TEXT ·Fn307(SB), $144-20
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;ADD	$40, R1, R6;Ak;AcN;Ev;AhI;En;Az;Bi;Ai;Am;AnW;Bv;Bk;Kk;Wk;Xl;Aq;Ac;An;Lz;a1:;ADD	$48, R1, R7;Ao;Sc;ADD	$36, R1, R8;Ar4;AbZ;Yz;Ar0;Tt;BLS	ap;Am6;MOVW	R3, 92(RSP);JMP	an;a2:;Iv;Xc;Ch;a3:;Be;a4:;Hi;Ay;Ab;a5:;At5;Ac6;LSL	$3, R3, R12;Aeh;Anm;AtU;ArW;CMNW	$1, R14;Hv;ADD	$140, R1, R15;Df;MOVW	(R5)(R15), R14;MOVW	R14, (R5)(R13);ADD	$1, R14, R13;MOVW	R13, (R5)(R15);a6:;MOVWU	R2, R13;MOVW	R14, (R5)(R13);ADD	$16, R11, R13;Ck;AfI;ADD	$4, R2, R14;Cq;MOVH	R13, (R5)(R14);ADD	$4, R11, R13;Ck;Ql;ADD	$56, R1, R14;Cq;MOVW	(R5)(R14), R15;Aot;Ti;ADD	$80, R1, R15;Df;ArX;Ame;MOVW	R16, (R5)(R15);ADD	$52, R1, R15;Df;MOVW	(R5)(R15), R15;AoP;Aei;ADD	R13, R15, R13;ADD	$4, R13, R15;Df;Ck;ArX;AiS;MOVW	R17, (R5)(R15);Ql;Da;a7:;ADD	$68, R1, R15;Df;ADD	$64, R1, R17;Ff;ArX;MOVW	(R5)(R17), R13;a8:;ADD	$6, R2, R15;Df;MOVH	R16, (R5)(R15);ADD	$8, R2, R15;Df;MOVW	R13, (R5)(R15);AhS;Ev;MVN	R3, R8;ADD	R7, R8, R7;LSL	$3, R7, R7;ADD	R7<<1, R7, R3;CBZW	R3, a9;MOVD	R5, 120(RSP);Ur;ADD	$24, R11, R2;Rz;Ai;Am;Bm;Gj;Aa;Fn;Ajk;Lz;a9:;Aba;St;MOVW	R1, (R5)(R6);Rs;aa:;AfZ;SUB	$1, R9, R11;CMPW	R11, R3;BEQ	aj;Ac6;ADD	R11, R12, R13;LSL	$3, R9, R9;AhA;ADD	R9, R11, R9;SUB	$24, R9, R11;SUB	$8, R9, R15;Df;MOVD	(R5)(R15), R15;ADD	$16, R13, R16;Dr;MOVD	R15, (R5)(R16);SUB	$16, R9, R9;Aw;Ajd;ADD	$8, R13, R15;Df;MOVD	R9, (R5)(R15);AtV;Ajd;AtY;MOVD	R9, (R5)(R11);AfZ;Vm;Atu;ADD	$52, R1, R9;CBZW	R3, ai;Ig;Auf;UBFX	$1, R11, $31, R11;LSL	$3, R11, R11;AbO;ADD	R12, R10, R12;Ag7;Ck;Ql;AfV;ADD	R11, R10, R10;Wt;BLS	ab;AlT;Jz;AoP;Aei;ADD	R11, R13, R11;Fj;ab:;ADD	$64, R1, R11;ac:;ADD	$4, R10, R13;Ck;Ql;CMPW	R14, R13;Kt;MOVWU	R9, R14;AfV;AoP;Aei;Ahp;Fs;ad:;ADD	$64, R1, R13;ae:;ADD	$18, R12, R14;Cq;AfV;AnS;ADD	$4, R11, R16;Dr;MOVW	(R5)(R16), R16;Aif;BLS	ai;ADD	$18, R10, R16;Dr;MOVW	(R5)(R16), R16;AnT;ADD	$4, R13, R19;Hl;AkN;AeH;BLS	ah;Br;Jz;Au5;AuC;Aho;Br;Jz;Ck;Ql;Au6;AuD;Ahp;Ck;Ql;Ab6;Mt;ADD	$16, R12, R11;Br;Akq;ADD	$16, R10, R13;Ck;AfI;Ab6;BEQ	af;BLS	ai;Hb;af:;Anb;Br;Jz;Ahf;Bg;AkL;CMPW	R11, R5;BLS	ai;Hb;ag:;BLS	ai;ah:;Ba;Ap;Fy;Ee;Akg;Ai;Am;Bm;CALL ·Fn323(SB);Es;AaM;Acz;Ca;Lb;Hc;Lz;Or;ai:;Ba;Ap;Fy;Ee;Akg;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn324(SB);Es;AaM;Acz;Ca;Lb;Hc;Lz;Or;aj:;MOVW	R3, (R5)(R6);ak:;Aba;MOVW	R1, (R5)(R7);al:;Cb;Cr;Cp;am:;Ac;An;MOVW	92(RSP), R3;Ln;Nk;Aj6;Lz;Ut;an:;Ba;TBZ	$63, R4, ao;Atv;Bc;Af;Ad;Ae;MOVW	92(RSP), R3;Ln;Asu;Cc;Aa;ao:;Ba;Ap;Fy;Aa1;Ai;Am;Bm;CALL ·Fn323(SB);Aa;Cf;Ow;Gn;Ta;Io;Pm;Aji;Yg;Aim;BHI	am;Ac;An;Nl;Ln;Is;Nk;Lb;ap:;Ar4;CBZW	R9, ar;AfZ;CMPW	$2, R9;BLO	aq;Aj2;MOVW	R9, 88(RSP);At5;Ig;Adw;ADD	$32, R10, R11;Fo;Bi;Ub;JMP	at;aq:;Iv;Hr;Ch;ar:;Iv;Xc;Ch;as:;ADD	$24, R11, R11;AaQ;Aqz;at:;Ba;TBZ	$63, R4, au;MOVW	R12, 68(RSP);Mo;Alm;Bc;Af;Ad;Ae;Ac;Lm;AlM;Ue;Lz;Lb;Ln;Alf;AsA;Ak5;MOVW	68(RSP), R12;Cc;Aa;au:;AtU;Ql;LSL	$3, R2, R14;Ahq;Ani;ADD	$8, R14, R14;Cq;AfV;Wt;BLS	av;AaQ;JMP	aw;av:;MOVD	R2, R13;AaQ;Aqz;aw:;ADD	$1, R2, R13;CMPW	R13, R9;BNE	as;Ee;MOVD	R12, R3;Hr;Ch

TEXT ·Fn309(SB), $144-12
Ah;Ag;Aj;Dx;ADD	$48, R1, R3;Bj;Yc;ADD	$40, R1, R5;Al;Ac4;Io;Rq;Om;Ed;Db;MOVD	R2, 128(RSP);MOVD	R3, 120(RSP);Oy;Ahe;Sr;ADD	$36, R1, R8;AlB;Cn;a0:;Sd;Ab;a1:;Ih;TBZ	$63, R7, a2;Alt;Fx;Af;Ad;Ae;Ac;ApS;Ajj;Adk;Id;Kb;Yk;Ng;Aa;a2:;CBZW	R4, ad;ADD	$56, R1, R9;ADD	$64, R1, R10;AsW;MOVWU	R8, R11;AjL;Aw;AaZ;MOVWU	R6, R12;Aqv;MOVWU	R6, R13;MOVD	R13, 80(RSP);Cp;a3:;MOVD	R19, R10;MOVD	R15, R4;a4:;Ih;TBZ	$63, R7, a5;Agl;Fx;Af;Ad;Ae;Ac;ApS;Ajj;Mn;Id;Kb;Yk;AaN;MOVW	60(RSP), R10;ApM;MOVD	88(RSP), R12;MOVD	80(RSP), R13;Ng;Aa;a5:;MOVW	(R2)(R11), R14;SUB	$1, R4, R15;UBFX	$1, R15, $31, R15;LSL	$3, R15, R16;Ans;AoU;Zv;ADD	R14, R4, R4;ADD	$4, R4, R17;Ff;Akw;MOVW	(R2)(R9), R19;ADD	R14, R16, R14;AeH;BHI	a6;MOVD	R10, R17;Cv;a6:;MOVW	(R2)(R12), R20;AoQ;Ahs;Anw;MOVD	R17, R10;Asp;a7:;ADD	$4, R14, R20;Hm;MOVW	(R2)(R20), R20;Aih;BLO	a8;MOVD	R17, R19;Dn;a8:;MOVW	(R2)(R13), R19;LSL	$2, R20, R20;Avg;ADD	R19, R20, R19;MOVD	R19, R17;MOVW	60(RSP), R19;a9:;ADD	$18, R4, R20;Hm;MOVW	(R2)(R20), R20;AnU;ADD	$4, R10, R22;Iy;MOVW	(R2)(R22), R22;Aox;BLS	ad;ADD	$18, R14, R22;Iy;MOVW	(R2)(R22), R22;AnV;ADD	$4, R17, R24;Aby;MOVW	(R2)(R24), R24;Aii;BLS	ac;Bg;Akv;Au8;AuF;ADD	R20, R10, R10;Bg;Akv;Ff;Akw;Au9;AuG;Anw;Ff;Akw;Aop;Kf;ADD	$16, R4, R10;Bg;MOVHU	(R2)(R10), R10;ADD	$16, R14, R17;Ff;MOVHU	(R2)(R17), R17;Aop;BEQ	aa;BHI	ac;Ez;aa:;Ane;Bg;Akv;Anc;Ff;Akw;Aop;BHI	ac;Ez;ab:;BLS	ad;ac:;MOVWU	R14, R10;MOVD	(R2)(R10), R10;MOVWU	R4, R17;MOVD	(R2)(R17), R20;MOVD	R10, (R2)(R17);Ane;Anc;Ff;MOVD	(R2)(R17), R17;Bg;MOVD	(R2)(R10), R21;MOVD	R17, (R2)(R10);ADD	$16, R14, R10;Bg;MOVD	(R2)(R10), R10;AgV;Bb;MOVD	(R2)(R4), R14;MOVD	R10, (R2)(R4);MOVW	(R2)(R11), R4;ADD	R16, R4, R4;MOVWU	R4, R10;MOVD	R20, (R2)(R10);Ane;Bg;MOVD	R21, (R2)(R10);AgV;Bb;MOVD	R14, (R2)(R4);CBNZW	R15, a3;ad:;Yc;Vp;MOVW	R4, (R2)(R3);MOVW	(R2)(R5), R9;CMPW	R4, R9;Pr;Pw

TEXT ·Fn310(SB), $160-20
Ah;Ag;Aj;Av;Bx;Cf;Oe;Al;Gn;SUB	$1, R6, R7;AaL;Ain;Og;Ed;AcL;Ko;Afq;MOVW	(R4)(R7), R9;LSL	$3, R2, R10;Ank;AnI;LSL	$3, R6, R6;ADD	R6<<1, R6, R6;ADD	R9, R6, R6;SUB	$24, R6, R9;SUB	$8, R6, R12;Bt;MOVD	(R4)(R12), R12;ADD	$16, R11, R13;Ck;MOVD	R12, (R4)(R13);SUB	$16, R6, R6;Ak;Xf;ADD	$8, R11, R12;Bt;AcM;MOVWU	R9, R6;Xf;AtV;MOVD	R6, (R4)(R9);Gn;Eg;Pm;CBZW	R2, a7;ArT;SUB	$1, R2, R9;Awd;LSL	$3, R9, R9;AhA;ADD	R5, R10, R10;Aed;Br;Qk;ADD	$4, R3, R12;Bt;AkF;ADD	R9, R5, R5;Ab6;Om;At2;Mj;AoO;AbO;ADD	R9, R11, R9;Cn;a0:;ADD	$12, R3, R9;a1:;ADD	$4, R5, R11;Br;Qk;Aos;Zz;MOVWU	R3, R13;ArM;AoO;AbO;ADD	R13, R11, R11;Cs;a2:;ADD	$12, R3, R11;a3:;ADD	$18, R10, R13;Ck;ArM;AND	$4095, R13, R14;ADD	$4, R9, R15;Df;Aa8;Aie;Ti;ADD	$18, R5, R15;Df;Aa8;AND	$4095, R15, R16;ADD	$4, R11, R17;Ff;ArP;Aig;BLS	a6;Aw;Mj;UBFIZ	$5, R13, $12, R13;SUB	R14<<2, R13, R13;ADD	R13, R9, R9;Aw;Mj;Br;Qk;UBFIZ	$5, R15, $12, R13;SUB	R16<<2, R13, R13;ADD	R13, R11, R11;Br;Qk;Tu;Kd;ADD	$16, R10, R9;Aw;MOVHU	(R4)(R9), R9;ADD	$16, R5, R11;Br;Av0;Tu;Hu;Ti;Cu;a4:;ADD	$8, R10, R9;Aw;Mj;ADD	$8, R5, R5;Al;Eu;CMPW	R9, R5;Ti;Cu;a5:;Ti;a6:;MOVD	R12, 128(RSP);ADD	$12, R3, R5;Alv;At1;AaV;Bj;Un;JMP	ax;a7:;Agq;ADD	$4, R3, R5;ADD	$4, R3, R9;ADD	$12, R3, R10;Adv;Al;Aj2;MOVWU	R3, R11;AcG;MOVWU	R3, R12;MOVD	R12, 112(RSP);Aw;Akc;MOVWU	R3, R13;MOVD	R13, 96(RSP);Bj;AcK;Dw;a8:;MOVW	R2, (R4)(R5);AaX;Ab;a9:;MOVW	(R4)(R7), R14;LSL	$3, R10, R15;ADD	R15<<1, R15, R15;ADD	R14, R15, R15;MOVWU	R15, R16;MOVD	(R4)(R16), R19;LSL	$3, R2, R20;Avg;ADD	R14, R20, R14;MOVWU	R14, R21;MOVD	(R4)(R21), R21;MOVD	R21, (R4)(R16);ADD	$8, R14, R16;Dr;MOVD	(R4)(R16), R16;ADD	$8, R15, R21;Jg;MOVD	(R4)(R21), R22;MOVD	R16, (R4)(R21);ADD	$16, R15, R15;AgU;Cq;MOVD	(R4)(R14), R14;Df;MOVD	(R4)(R15), R16;MOVD	R14, (R4)(R15);MOVW	(R4)(R7), R14;ADD	R20, R14, R14;MOVWU	R14, R15;MOVD	R19, (R4)(R15);ADD	$8, R14, R15;Df;MOVD	R22, (R4)(R15);AgU;Cq;MOVD	R16, (R4)(R14);MOVD	R17, R10;AjJ;aa:;SUB	$1, R8, R1;TBZ	$63, R1, ab;Mo;Af;Ad;Ae;Lm;Uk;Ug;Ue;Nv;Uf;Aje;Yn;Ae4;MOVD	112(RSP), R12;MOVD	96(RSP), R13;By;Aa;ab:;ADD	R2, R2, R8;ORR	$1, R8, R14;CMPW	R6, R14;BLO	ac;Um;MOVW	72(RSP), R19;Mz;ac:;MOVW	(R4)(R7), R15;LSL	$3, R2, R16;Ans;LSL	$3, R14, R17;Ahs;ADD	R15, R17, R17;AmU;Hl;AfR;MOVW	(R4)(R5), R20;Ahr;Aih;BHI	ad;MOVD	R10, R16;Fs;ad:;MOVW	(R4)(R11), R16;LSL	$2, R19, R19;Avf;ADD	R16, R19, R16;AqF;MOVW	72(RSP), R16;ae:;ADD	$4, R15, R19;Hl;AfR;CMPW	R20, R19;BLO	af;AqG;Mx;af:;MOVW	(R4)(R12), R20;LSL	$2, R19, R19;Avf;ADD	R20, R19, R19;AjS;MOVW	72(RSP), R19;ag:;ADD	$18, R17, R20;Hm;MOVW	(R4)(R20), R20;AnU;ADD	$4, R10, R22;Iy;AkG;Aox;BHI	ah;Um;Mz;ah:;ADD	$18, R15, R22;Iy;AkG;AnV;ADD	$4, R16, R24;Aby;MOVW	(R4)(R24), R24;Aii;BLS	ak;Bg;Aa7;Au8;AuF;ADD	R20, R10, R10;Bg;Aa7;Dr;Yf;Au9;AuG;ADD	R20, R16, R16;Dr;Yf;CMPW	R10, R16;BNE	aj;ADD	$16, R17, R10;Bg;MOVHU	(R4)(R10), R10;ADD	$16, R15, R16;Dr;Av1;CMPW	R10, R16;BEQ	ai;BHI	ak;Um;Mz;ai:;ADD	$8, R17, R10;Bg;Aa7;ADD	$8, R15, R15;Df;Aa8;CMPW	R10, R15;BHI	ak;Um;Mz;aj:;BLS	al;ak:;Um;AqD;Mz;al:;Um;am:;ADD	$2, R8, R14;CMPW	R14, R6;BHI	an;MOVD	R19, R17;JMP	av;an:;MOVW	(R4)(R7), R15;LSL	$3, R2, R16;Ans;LSL	$3, R8, R8;ADD	R8<<1, R8, R8;ADD	R15, R8, R8;ADD	$52, R8, R17;Ff;ArP;MOVW	(R4)(R9), R20;Ahr;CMPW	R17, R20;BHI	ao;AjS;Px;ao:;MOVW	(R4)(R13), R16;AoQ;Ahs;Anr;AqG;MOVW	72(RSP), R16;ap:;ADD	$4, R15, R17;Ff;ArP;CMPW	R20, R17;BLO	aq;MOVD	R16, R17;JMP	ar;aq:;MOVW	(R4)(R3), R20;AoQ;Ahs;Anw;MOVD	R17, R16;MOVW	72(RSP), R17;ar:;ADD	$66, R8, R20;Hm;MOVW	(R4)(R20), R20;AnU;ADD	$4, R19, R22;Iy;AkG;Aox;BLS	av;ADD	$18, R15, R22;Iy;AkG;AnV;ADD	$4, R16, R24;Aby;MOVW	(R4)(R24), R24;Aii;BLS	au;Hl;AfR;Au8;AuF;ADD	R20, R19, R19;Hl;AfR;Dr;Yf;Au9;AuG;ADD	R20, R16, R16;Dr;Yf;CMPW	R19, R16;BNE	at;ADD	$64, R8, R16;Dr;Av1;ADD	$16, R15, R19;Hl;MOVHU	(R4)(R19), R19;CMPW	R16, R19;BEQ	as;BLS	av;JMP	au;as:;ADD	$56, R8, R8;Ax;AkK;ADD	$8, R15, R15;Df;Aa8;CMPW	R8, R15;BHI	au;JMP	av;at:;BLS	av;au:;AqD;av:;AeF;Hw;AaP;Ab;aw:;MOVD	R13, R5;AjJ;Aa1;ax:;SUB	$1, R8, R1;TBZ	$63, R1, ay;Abn;Af;Ad;Ae;Yl;Ru;Ug;Adn;Rv;Uf;MOVD	128(RSP), R12;By;Aa;ay:;Va;SUB	$1, R2, R9;Awd;LSL	$3, R9, R10;Ank;AoT;Zu;ADD	R2, R8, R2;ADD	$4, R2, R11;Br;Qk;AkF;ADD	R10, R8, R8;Ab6;BHI	az;MOVD	R5, R11;Py;az:;MOVW	(R4)(R6), R14;AoO;AbO;Aho;Aqt;Asy;b0:;ADD	$4, R8, R14;Cq;ArO;Wt;BLO	b1;Aqs;JMP	b2;b1:;MOVW	(R4)(R3), R13;LSL	$2, R14, R14;Ahq;Ann;MOVD	R13, R11;MOVW	80(RSP), R13;b2:;ADD	$18, R2, R14;Cq;ArO;AnS;ADD	$4, R5, R16;Dr;Yf;Aif;BLS	b6;ADD	$18, R8, R16;Dr;Yf;AnT;ADD	$4, R11, R19;Hl;AfR;AeH;BLS	b5;Al;Eu;Au5;AuC;ADD	R14, R5, R5;Al;Eu;Br;Qk;Au6;AuD;Aho;Br;Qk;Aoy;BNE	b4;Aea;Al;Xz;ADD	$16, R8, R11;Br;Av0;Aoy;BEQ	b3;BHI	b5;JMP	b6;b3:;Vt;Al;Eu;ADD	$8, R8, R11;Br;Qk;Aoy;BHI	b5;JMP	b6;b4:;BLS	b6;b5:;MOVWU	R8, R5;AaE;MOVWU	R2, R11;MOVD	(R4)(R11), R14;MOVD	R5, (R4)(R11);ADD	$8, R8, R5;Al;AaE;ADD	$8, R2, R11;Br;MOVD	(R4)(R11), R15;MOVD	R5, (R4)(R11);Ad9;Bd;MOVD	(R4)(R2), R5;ADD	$16, R8, R8;Ax;MOVD	(R4)(R8), R8;MOVD	R8, (R4)(R2);MOVW	(R4)(R7), R2;ADD	R10, R2, R2;Vj;MOVD	R14, (R4)(R8);Zs;Ax;MOVD	R15, (R4)(R8);Ad9;Bd;MOVD	R5, (R4)(R2);CBNZW	R9, aw;b6:;AaP;Ab

TEXT ·Fn311(SB), $16-16
Ah;Ag;Aj;Av;Jq;AmX;Bj;Pb;Ahh;Bb;Uz;LSL	$5, R4, R5;SUB	R4<<2, R5, R5;ADD	R3, R5, R3;SUB	$28, R3, R5;Al;Ya;Zc;Yb;TBNZ	$0, R6, a0;ADD	$44, R6, R6;Ak;Arq;UBFX	$2, R6, $1, R6;Cn;a0:;UBFX	$3, R6, $1, R6;a1:;Wn;Lk;Ch;a2:;Ah7;BLO	a4;SUB	$56, R3, R4;Bb;Uz;Bb;Uz;ADD	$66, R4, R4;Bb;MOVHU	(R0)(R4), R4;AhG;Lk;Ch;a3:;Kc;Yb;ADD	$8, R6, R6;Ak;Yb;ADD	$84, R6, R7;Ao;Aku;ADD	$36, R6, R6;Ak;Arq;Auv;Ax;Ary;MULW	R4, R6, R4;ADD	R4<<1, R7, R4;ADD	R8<<1, R4, R4;Bb;MOVHU	(R0)(R4), R4;Ch;a4:;ADD	$16, R2, R6;Ak;MOVHU	(R0)(R6), R4;a5:;Vr;Ak;MOVW	R5, (R0)(R6);Bd;Sf;Amy;Al;MOVW	R2, (R0)(R5);AgP;Bd;MOVHU	R4, R4;Als;SUB	$16, R3, R2;Bd;Sf;Kr;Bb;MOVW	R2, (R0)(R4);SUB	$24, R3, R2;Bd;Acq;Ar;AcH;Ab

TEXT ·Fn312(SB), $112-16
Ah;Ag;Aj;Av;Cl;Dv;Db;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;ADD	$144, R1, R5;Al;Gn;Zr;Ao;Qw;Ta;Pm;Zo;Al;ADD	$40, R1, R6;Ak;MOVW	(R4)(R6), R8;Amk;Am2;Bg;MOVW	(R4)(R10), R11;ArR;Tu;Ri;Uw;Ni;Xv;MOVD	R10, 72(RSP);Anl;Tu;CSINC	HI, R11, R8, R8;CMPW	$8, R8;MOVD	$8, R9;CSEL	HI, R8, R9, R8;AdK;LSL	$3, R8, R9;AhA;CBNZW	R1, a1;MOVD	·_consts+152(SB), R11;MOVW	(R4)(R11), R4;Bl;Az;Avn;CMP	R11, R4;Ps;Ex;Bu;Mg;Ei;Hv;Cx;Lj;Cw;Ce;Do;Eq;Bn;a1:;MOVD	·_consts+160(SB), R11;MOVW	(R4)(R11), R4;Bl;Az;Avn;CMP	R11, R4;Oi;Ex;Bu;Aq4;Ec;Ge;Bs;Aa1;Bp;Bk;Ci;Co;Ee;Cz;Dc;a2:;El;Ym;Abp;Le;AkC;Amk;Li;Nf;By;Cj;An;Fm;AjY;Iq;Ul;a3:;MOVW	R9, (R4)(R6);AsR;LSL	$3, R8, R5;ADD	R5<<1, R5, R5;ADD	R1, R5, R1;Aea;Al;AaE;Vr;Ak;MOVD	R5, (R4)(R6);MOVD	(R4)(R7), R5;Lq;Ak;MOVD	R5, (R4)(R6);Bd;Ajc;Ar;AaR;Az;Ab;a4:;Aq;Bc;Au;At;a5:;As;a6:;Aq;Au;At;a7:;As;Ct

TEXT ·Fn313(SB), $96-16
Ah;Ag;Aj;Av;Bz;Ahh;Bb;Du;Dj;Ah7;BLT	a0;Ag9;Ak;Yd;SUB	$2, R4, R7;Kg;Ed;Db;Ef;Xs;Agp;LSL	$5, R4, R8;SUB	R4<<2, R8, R4;ADD	R6, R4, R4;SUB	$84, R4, R4;Vj;MOVD	R8, 72(RSP);Cp;a0:;ADD	$16, R1, R2;Bd;Aq6;Aeg;Bd;Aq6;Ar;Afy;Cm;Ab;a1:;Lk;a2:;ADD	$4, R6, R7;Ao;Ye;ADD	$8, R6, R8;Ax;AfP;ADD	$12, R6, R9;Aw;AfQ;Bd;Pc;Amx;Bg;MOVW	R2, (R3)(R10);MOVWU	R6, R2;Pc;Vr;Ak;MOVW	R2, (R3)(R6);AgP;Bd;MOVW	R4, (R3)(R2);Aeg;Bd;MOVW	R9, (R3)(R2);Aec;Bd;MOVW	R8, (R3)(R2);Ar;MOVW	R7, (R3)(R1);Cm;Ab;a3:;SUB	$28, R4, R4;a4:;Dh;Ama;Alz;Agl;Bq;Af;Ad;Ae;Ac;An;Xo;Mn;Vd;Asr;Aqi;Ea;Aa;a5:;MOVWU	R4, R9;AfQ;Aw;AfQ;ADD	$66, R9, R9;Aw;MOVHU	(R3)(R9), R9;CBZW	R9, a6;MOVW	(R3)(R8), R10;Ahf;Bg;Akz;ADD	$84, R10, R11;Br;AkA;ADD	$36, R10, R10;Bg;AvZ;ADD	$48, R4, R12;Bt;ArC;MULW	R9, R10, R9;ADD	R9<<1, R11, R9;ADD	R12<<1, R9, R9;Aw;MOVHU	(R3)(R9), R9;CBNZW	R9, aa;a6:;ADD	$28, R4, R9;Vk;Akz;Bg;Akz;TBNZ	$0, R10, a7;ADD	$44, R10, R10;Bg;AvZ;AND	$1, R10, R10;Da;a7:;UBFX	$1, R10, $1, R10;a8:;CBNZW	R10, a9;Ih;AhJ;Cn;a9:;Afv;Cn;aa:;ADD	$28, R4, R6;AcV;Bn

TEXT ·Fn317(SB), $144-24
Ah;Ag;Aj;Av;Bx;Hs;Dj;Jh;Db;Bq;Af;Ad;Ae;Ac;An;Bf;Fr;Ea;Aa;a0:;Fh;ADD	$19, R2, R7;Ao;MOVBU	(R6)(R7), R6;TBNZ	$6, R6, a9;Iz;Ap;Xa;Ai;Am;Bm;CALL github·com∕ironpark∕ggui∕syntax∕builtin∕internal∕tswasm∕p12·Fn354(SB);Fb;Es;AaM;Acz;Ro;ADD	$4, R0, R3;ADD	$8, R0, R7;AtO;ADD	$8, R8, R9;ADD	$16, R8, R10;MOVWU	R0, R11;AcG;Bj;Un;Ao;Sc;Ax;AcR;Aw;AcU;Bg;Aqo;AfC;AtK;Cs;a1:;MOVW	l1+12(FP), R0;ADD	$18, R0, R0;Mp;MOVW	(R5)(R0), R1;ORR	$16384, R1, R1;MOVW	R1, (R5)(R0);MOVD	R6, 168(R4);Ab;a2:;Aj5;Kl;a3:;Aln;Zg;Al9;Aj2;Ca;Af;Ad;Ae;Ru;Es;Ue;Lb;AcD;Afe;AjF;Ae4;Af8;AtK;By;a4:;ADD	R13, R12, R6;ADD	$6, R6, R6;Ak;MOVHU	(R5)(R6), R6;MOVD	$65535, R14;CMPW	R14, R6;Og;MOVW	(R5)(R3), R15;ADD	$1, R15, R16;MOVW	(R5)(R7), R17;MOVW	(R5)(R11), R19;Aig;Ps;Sq;ADD	R17, R17, R17;Aig;CSINC	HI, R17, R15, R15;CMPW	$8, R15;Ai8;CSEL	HI, R15, R16, R15;MOVW	R15, 72(RSP);LSL	$5, R15, R17;SUB	R15<<2, R17, R2;CBNZW	R19, a5;MOVD	·_consts+152(SB), R17;MOVW	(R5)(R17), R5;SUB	$1, R1, R17;MOVD	R17, 168(R4);LDP	40(R4), (R17, R19);CMP	R19, R5;Kt;ADD	R5<<4, R17, R5;AoH;Mg;Tn;Jd;Bs;Ca;Cy;Bp;Ce;Do;Eq;Cu;a5:;Arg;MOVW	(R5)(R17), R5;SUB	$1, R1, R17;MOVD	R17, 168(R4);LDP	40(R4), (R17, R20);CMP	R20, R5;Ol;ADD	R5<<4, R17, R5;AoH;AcW;Tn;Jl;Bs;Ca;AqI;Bp;Bk;Ci;Co;Ee;Cz;Dc;a6:;Nc;Fq;AdH;Ajh;MOVW	(R3)(R7), R15;ADD	$1, R15, R16;Ym;Lb;AcD;Afe;AjF;Ae4;Af8;AtK;MOVD	$65535, R14;Ey;MOVD	R0, R19;Bc;Ru;Jv;a7:;MOVW	R16, (R5)(R3);MOVW	R19, (R5)(R11);MOVD	(R5)(R8), R16;MOVD	(R5)(R9), R17;MOVD	(R5)(R10), R20;LSL	$5, R15, R21;SUB	R15<<2, R21, R15;ADD	R19, R15, R15;ADD	$24, R15, R19;Hl;MOVW	R6, (R5)(R19);ADD	$16, R15, R6;Ak;MOVD	R20, (R5)(R6);ADD	$8, R15, R6;Ak;MOVD	R17, (R5)(R6);MOVWU	R15, R6;MOVD	R16, (R5)(R6);ADD	$2, R12, R6;CMPW	$6, R6;Jc;Ca;Ej;Dn;a8:;Ca;Ej;a9:;Cm;Ab;aa:;Au;At;ab:;MOVD	R20, R0;As;ac:;Au;At;ad:;AqH;As;Ct

TEXT ·Fn318(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;ADD	$12, R2, R5;Al;Xz;ADD	$12, R3, R6;Ak;Arv;Ts;Hv;Aea;Al;Xz;ADD	$16, R3, R6;Ak;Arv;Ts;Kd;Ji;Bd;Pf;ADD	$56, R1, R5;Al;Eu;CMPW	R2, R5;Om;Ahe;Ak;Aa9;AoR;Zu;ADD	R6, R2, R2;Cn;a0:;ADD	$64, R1, R2;a1:;Zp;Bj;AfS;CMPW	R5, R3;Zz;ADD	$52, R1, R1;Ar;Pe;LSL	$2, R3, R3;Anz;Zt;Cs;a2:;ADD	$64, R1, R1;a3:;AmX;Bj;Oe;Al;Eu;CMPW	$0, R5;Jm;AfS;CMPW	$0, R3;CSET	EQ, R7;AND	R6, R7, R0;CBZW	R3, a4;CBZW	R5, a4;Bd;Pf;Bd;Pf;Ar;Pe;Ar;Pe;Ab7;Aiu;a4:;Bw;Ab;a5:;Aiu;Bw;Ab;a6:;Aiu;Bw;Ab

TEXT ·Fn32(SB), $256-20
Ah;Ag;Aj;Av;Bh;De;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;Amz;Ak;MOVD	R6, 208(RSP);MOVW	(R5)(R6), R3;CBZW	R3, a1;MOVD	R5, 216(RSP);Uq;AgS;Bb;MOVW	(R5)(R4), R1;Bi;Ai;Am;Bm;Tl;MOVD	208(RSP), R4;MOVD	216(RSP), R5;MOVW	ZR, (R5)(R4);Aa;Ac;An;AaH;Uh;a1:;Rf;Ao;MOVD	R7, 200(RSP);Np;AbY;Iv;Mz;a2:;Bi;a3:;AbG;Ax;ADD	$1, R2, R9;AmB;Bg;Ac6;MOVW	(R5)(R8), R12;Tu;Rj;MOVD	R8, 192(RSP);MOVD	R10, 184(RSP);Anl;Tu;CSINC	HI, R11, R2, R11;Aia;Acp;Avi;MOVW	R11, 104(RSP);CBZW	R12, a8;Agk;SUB	$8, R12, R9;Aw;MOVD	(R5)(R9), R2;MOVW	R2, R9;Aeq;Acm;LSL	R9, R13, R9;MOVW	R9, R13;MOVD	R13, 176(RSP);MOVW	R11, R14;ADD	R13, R14, R14;AmT;LSR	$5, R2, R16;AqE;MOVW	R16, R17;ADD	R13, R17, R17;MOVD	R17, 160(RSP);AmU;SUB	R9, R12, R20;MOVW	R20, 112(RSP);Aie;Xa;CSEL	LO, R3, R15, R15;AoD;CSEL	HI, R15, R9, R15;CMPW	R19, R9;CSEL	LO, R19, R9, R9;Aoi;BLS	a4;MOVD	$65539, R19;ADD	R19, R9, R9;Avd;Vm;ADD	R19, R15, R15;Ava;AdY;Aal;Zn;MOVD	$64, R19;SUB	R9, R19, R9;Aw;MOVD	$1, R21;LSL	R9, R21, R9;Ab0;AbI;SUB	R15, R19, R15;Df;LSL	R15, R21, R15;AoD;Ik;Ch;a4:;AdY;Ab0;AbI;CMPW	$32, R15;Gw;Vm;MOVD	$64, R19;SUB	R15, R19, R15;Df;MOVD	$1, R21;LSL	R15, R21, R15;Aal;Zn;SUB	R9, R19, R9;Aw;LSL	R9, R21, R9;AoD;Ik;a5:;MOVD	R2, 136(RSP);En;Az;AqC;Ai;Am;Fg;Bv;Bk;Ci;Co;CBZW	R0, a6;So;MOVD	176(RSP), R7;Of;MOVD	R6, 176(RSP);Add;MOVD	168(RSP), R8;Oq;Air;CBZW	R8, ah;MOVD	R4, 240(RSP);MOVW	R8, 120(RSP);Hr;MOVW	96(RSP), R10;Fk;a6:;Jy;Ki;Gc;Aq;Ac;Xa;Uh;Xj;MOVD	192(RSP), R8;MOVD	184(RSP), R10;MOVW	104(RSP), R11;Hr;Lh;Is;Jv;Mx;a7:;MOVW	R20, R9;ADD	R13, R9, R9;Dq;a8:;Abo;Agw;En;Az;ADD	$16, R11, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, a9;Jy;Ki;Gc;Add;Eo;Dw;a9:;Re;Ak;Add;Ad4;Abz;AaW;AbF;aa:;Ala;Qo;ab:;Aqb;Yw;Aqc;Qw;MOVD	R7, R8;MOVD	R0, R9;Aj5;Lf;Aq;Ac;Uh;Xj;Aj4;Is;Aqq;ac:;Atu;ADD	R2, R12, R6;Ak;Ao5;MOVW	(R5)(R7), R6;CBNZW	R6, ad;Cg;Fs;ad:;Ar5;Rc;Ao;MOVW	(R5)(R7), R2;Ba;Ap;Dm;Xa;Ai;Am;Bm;CALL ·Fn15(SB);Fb;Es;Hh;Gz;Acc;By;Ca;Dc;ae:;Ap;Dl;Ay;Ab;af:;SUB	$8, R9, R12;Bt;AND	$31, R2, R13;MOVWU	R11, R14;ORR	R14<<5, R13, R13;MOVD	R13, (R5)(R12);ag:;MOVW	(R5)(R6), R12;ADD	$1, R12, R13;Cb;MOVD	R11, R7;Afv;Aqy;Xq;Ir;Dc;MOVD	R2, R5;Dt;ah:;Iz;Hi;Aq;Ade;MOVD	160(RSP), R2;Ajo;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;MOVD	136(RSP), R2;Xa;Uh;Xj;MOVD	192(RSP), R8;MOVD	184(RSP), R10;MOVW	104(RSP), R11;Ap9;Dq;ai:;Xu;Ej;aj:;Mq;TBZ	$63, R1, ak;AdM;Aq;Af;Ad;Ae;Bk;MOVD	240(RSP), R4;MOVD	176(RSP), R6;Add;MOVW	120(RSP), R8;Abg;MOVW	96(RSP), R10;By;ak:;Ahm;Al;Hz;Ael;Br;AeP;Ad8;Aat;BHI	ai;Ej;Hb;al:;Bs;Cy;Bi;Bp;Aa;Bo;Bh;Adf;Amh;Ac;An;Uh;Xj;am:;MOVW	R3, 64(RSP);Ba;TBZ	$63, R4, an;MOVD	R5, 232(RSP);Bc;Af;Ad;Ae;Ac;An;Adf;MOVD	232(RSP), R5;Uh;Xj;Cc;Aa;an:;Vj;Sk;CBZW	R9, ax;CMPW	$10, R9;BEQ	ax;ADD	$4, R1, R10;Bg;Ig;ADD	R10, R3, R10;Bg;MOVB	(R5)(R10), R10;Tt;BNE	ax;Ar0;MOVW	(R5)(R7), R11;Aic;BLS	ax;ADD	$16, R1, R11;Br;ADD	$24, R1, R12;Bt;MOVW	(R5)(R12), R13;ADD	$1, R10, R14;MOVW	(R5)(R11), R15;AeE;BHI	aw;MOVD	R11, 192(RSP);MOVD	R12, 184(RSP);ADD	R13, R13, R13;CMPW	R14, R13;CSINC	HI, R13, R10, R13;CMPW	$8, R13;Ai8;CSEL	HI, R13, R16, R13;MOVW	R13, 108(RSP);CBZW	R15, as;AqY;MOVW	R15, 100(RSP);SUB	$8, R15, R9;Aw;Ajd;Atx;AnO;AiT;LSL	R10, R14, R10;MOVW	R10, R17;MOVD	R17, 176(RSP);MOVW	R13, R19;ADD	R17, R19, R19;AmV;LSR	$5, R9, R21;MOVD	R21, 168(RSP);MOVW	R21, R22;ADD	R17, R22, R22;MOVD	R22, 160(RSP);ADD	$4, R22, R23;SUB	R10, R15, R24;MOVW	R24, 116(RSP);Aih;Acj;Avl;Aoq;CSEL	HI, R20, R10, R20;CMPW	R23, R10;CSEL	LO, R23, R10, R10;CMPW	$32768, R10;BLS	ao;MOVD	$65539, R23;ADD	R23, R10, R10;Awi;AdX;ADD	R23, R20, R20;Awn;AlY;AhT;AgY;Ai5;SUB	R10, R23, R10;Bg;AiV;LSL	R10, R30, R10;AhX;Ag3;Al7;Hm;LSL	R20, R30, R20;Aoq;BEQ	ar;Px;ao:;AlY;AhX;Ag3;CMPW	$32, R20;BEQ	ap;AdX;Ai5;Al7;Hm;AiV;LSL	R20, R30, R20;AhT;AgY;SUB	R10, R23, R10;Bg;LSL	R10, R30, R10;Aoq;BEQ	ar;ap:;Aq0;En;Az;AqI;Aa1;Ai;Am;Fg;Bv;Bk;Ci;Co;CBZW	R0, aq;So;MOVD	176(RSP), R7;Of;MOVD	R6, 176(RSP);AkZ;MOVD	168(RSP), R8;Oq;Air;CBZW	R8, b2;MOVD	R4, 224(RSP);MOVW	R8, 124(RSP);Hr;AkX;JMP	b4;aq:;Jy;Ki;Gc;Aq;Ac;An;Adf;Uh;Xj;Acx;MOVD	192(RSP), R11;MOVD	184(RSP), R12;MOVW	108(RSP), R13;AiT;Ai8;Acj;AiV;Iu;Xu;Is;AcV;JMP	b1;ar:;MOVW	R24, R10;ADD	R17, R10, R10;Py;as:;AlJ;MOVW	R10, 88(RSP);As1;En;Az;ADD	$16, R13, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, at;Jy;Ki;Gc;AkZ;Eo;JMP	au;at:;Re;Ak;AkZ;Ad4;Abz;AaW;AbF;au:;Alc;Qr;AsF;av:;Aqb;Yw;Aqc;Qw;Adf;Xj;MOVD	R1, R14;MOVD	R6, R15;MOVD	R0, R10;MOVD	R2, R9;Aa;Ac;An;Uh;Xt;Is;Qi;aw:;MOVW	R14, (R5)(R6);ADD	R10, R15, R8;Ax;MOVB	R9, (R5)(R8);Zs;Ax;Abb;Ba;Ap;AiB;CMP	R8, R5;BHS	az;Eh;Dg;He;Dz;BEQ	al;JMP	ay;ax:;AkP;Cs;ay:;Ca;Bq;Au;At;az:;As;b0:;SUB	$8, R10, R15;Df;Aeq;MOVWU	R13, R17;ORR	R17<<5, R9, R9;MOVD	R9, (R5)(R15);b1:;AfZ;Sj;ADD	$1, R9, R15;Cb;AqA;MOVD	R10, R6;MOVD	R9, R0;AjR;AcS;MOVD	R4, R17;Dc;MOVD	R17, R5;JMP	av;b2:;Iz;Hi;Aq;MOVW	116(RSP), R1;MOVD	160(RSP), R2;ApX;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;An;Adf;Uh;Xj;Acx;Ajs;MOVD	192(RSP), R11;MOVD	184(RSP), R12;MOVW	108(RSP), R13;AiT;Ai8;Acj;AiV;Ap7;Py;b3:;Xu;Ej;b4:;Mq;TBZ	$63, R1, b5;Agv;Aq;Af;Ad;Ae;Bk;MOVD	224(RSP), R4;MOVD	176(RSP), R6;AkZ;MOVW	124(RSP), R8;Asx;AkX;By;b5:;Ahm;Al;Hz;Ael;Br;AeP;Ad8;Aat;BHI	b3;Ej;JMP	b2

TEXT ·Fn322(SB), $112-20
Ah;Ag;Aj;Dx;ADD	$8, R1, R3;Bj;Yc;Dj;SUB	$1, R4, R6;Wm;Ah7;Vx;Ed;AjV;AcK;AdG;Rc;Ao;ArB;LSL	$5, R4, R8;SUB	R4<<2, R8, R4;ADD	R7, R4, R4;SUB	$84, R4, R4;Ko;Xx;Dm;Cp;a0:;Fl;Bn;a1:;Cm;Ab3;CSET	NE, R0;Ay;Ab;a2:;AsP;Cn;a3:;SUB	$28, R4, R4;a4:;Dh;Ama;Sq;AdD;Bq;Af;Ad;Ae;Qo;AjH;Uk;Yo;Ym;Ry;Ea;Aa;a5:;ADD	$28, R4, R8;Ax;Aky;Ax;Aky;TBNZ	$0, R8, a6;ADD	$44, R8, R8;Ax;Arr;TBNZ	$0, R8, a9;UBFX	$2, R8, $1, R8;Cv;a6:;TBNZ	$1, R8, a9;UBFX	$3, R8, $1, R8;a7:;CBNZW	R8, a8;MOVWU	R4, R8;Aky;Ax;Aky;ADD	$66, R8, R8;Ax;Arr;CBZW	R8, a8;MOVW	(R2)(R7), R9;ADD	$8, R9, R9;Aw;MOVW	(R2)(R9), R9;ADD	$84, R9, R10;Bg;Akv;ADD	$36, R9, R9;Aw;MOVHU	(R2)(R9), R9;ADD	$48, R4, R11;Br;MOVW	(R2)(R11), R11;MULW	R8, R9, R8;ADD	R8<<1, R10, R8;ADD	R11<<1, R8, R8;Ax;Arr;CBNZW	R8, a9;a8:;Eg;Ah4;Gx;Kl;Fl;Bn;a9:;Hc;Kl;Bc;Bn

TEXT ·Fn323(SB), $112-20
Ah;Ag;Aj;Av;Bx;Bh;AbV;Ed;ADD	$4, R3, R5;Fh;Oz;ADD	$12, R3, R7;Atp;Ra;Afu;Al;AaU;At2;Akf;Bj;AcJ;Bn;a0:;Ap;Ab;a1:;AqA;Hp;AcE;a2:;Oa;AuO;Sp;Af;Ad;Ae;Qn;Afb;Le;Fc;Af4;Jt;AjE;By;Aa;a3:;MOVW	(R6)(R8), R4;SUB	$1, R2, R10;UBFX	$1, R10, $31, R10;LSL	$3, R10, R11;AbO;AoT;Zu;Ahu;ADD	$4, R2, R12;Bt;Sl;MOVW	(R6)(R5), R13;ADD	R4, R11, R4;Tr;Rh;MOVD	R7, R12;Ch;a4:;MOVW	(R6)(R9), R14;LSL	$2, R12, R12;Aeh;Ano;MOVD	R12, R7;MOVW	56(RSP), R12;a5:;ADD	$4, R4, R14;Cq;Ac8;Wt;BLO	a6;MOVD	R12, R13;Cv;a6:;MOVW	(R6)(R3), R13;LSL	$2, R14, R14;Ahq;Ann;Aqz;MOVW	56(RSP), R13;a7:;ADD	$18, R2, R14;Cq;Ac8;AnS;ADD	$4, R7, R16;Dr;Af1;Aif;BLS	af;ADD	$18, R4, R16;Dr;Af1;AnT;ADD	$4, R12, R19;Hl;MOVW	(R6)(R19), R19;AeH;BLS	aa;Ao;Ph;Au5;AuC;ADD	R14, R7, R7;Ao;Ph;Bt;Sl;Au6;AuD;Ano;Bt;Sl;AeJ;Hw;ADD	$16, R2, R7;Ao;MOVHU	(R6)(R7), R7;ADD	$16, R4, R12;Bt;Av3;AeJ;Og;Zy;Dt;a8:;Zr;Ao;Ph;ADD	$8, R4, R12;Bt;Sl;AeJ;Zy;Fj;a9:;BLS	ae;aa:;Ix;MOVD	(R6)(R7), R12;MOVWU	R4, R14;MOVD	(R6)(R14), R14;MOVD	R14, (R6)(R7);ADD	$8, R4, R7;Ao;ApK;ADD	$8, R2, R14;Cq;MOVD	(R6)(R14), R15;MOVD	R7, (R6)(R14);AgV;Bb;MOVD	(R6)(R4), R4;Ad9;Bd;MOVD	(R6)(R2), R7;MOVD	R4, (R6)(R2);MOVW	(R6)(R8), R2;ADD	R11, R2, R2;Zb;MOVD	R12, (R6)(R4);Ahh;Bb;MOVD	R15, (R6)(R4);Ad9;Bd;MOVD	R7, (R6)(R2);CBNZW	R10, a1;Ez;ab:;Hp;Pw;ac:;Hp;Pw;ad:;Hp;Pw;ae:;Hp;Pw;af:;Hp;Pw

TEXT ·Fn326(SB), $16-20
Ah;Ag;Aj;Av;Bz;Ad9;Bd;Pc;Ar;Sg;Ab7;MOVD	$3, R1;CSEL	EQ, R1, ZR, R0;Ay;Ab

TEXT ·Fn328(SB), $112-16
Ah;Ag;Aj;Av;Cl;Dv;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Pj;Ad1;Iw;Ag9;Ak;Pg;Kg;MOVW	R5, 56(RSP);Qf;SUB	$8, R5, R7;Vj;Pa;Ao;Aj8;Al3;Abn;Hr;Iu;Cs;a1:;AtA;Qu;Az;Ab;a2:;MOVW	64(RSP), R11;ADD	$8, R11, R9;Ac;Yl;Aso;Er;Js;AjY;Iq;Qh;AcC;a3:;AsW;Atv;Bl;AuW;Ur;Cd;Af;Ad;Ae;Ac;Yl;Fn;AcC;Js;Asu;Cb;Aa;a4:;MOVW	(R4)(R8), R5;ADD	R5, R9, R5;Al;AaE;Aj0;Bl;Az;Ai;Am;Kw;Aa;Bz;Asq;Vp;Fm;ArJ;Io;Rq;Wb;Li;Iq;Qh;Aso;Cn

TEXT ·Fn329(SB), $128-16
Ah;Ag;Aj;Av;Cl;Dv;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Oe;Al;Gn;ADD	$4, R2, R7;Ao;Qw;Rf;Ao;Zs;Ax;Ny;AtZ;AkH;MOVW	R1, (R4)(R8);MOVW	(R4)(R9), R7;Ato;AbT;MOVD	·_consts+216(SB), R8;AkI;Bl;Az;Aiz;CMP	R8, R4;Mr;Ex;Bu;Aq4;Ec;Ke;Aj1;Agq;Gs;Aqp;Bs;MOVD	$8, R2;Bp;Bk;Ci;Up;Co;Fc;AsK;Aga;LSL	$3, R7, R8;Aeu;Ni;By;Lm;Aq;AcT;Ai;Am;Bm;Gj;Bk;Nd;Fm;Fc;Aga;a1:;CBZW	R7, a3;Bi;Rt;Be;Ch;a2:;Az;Ab;a3:;Aq;Fw;Bn;a4:;Ahg;Ie;Ej;a5:;Mq;AuP;Nw;Ys;MOVW	R2, 80(RSP);Aq;Af;Ad;Ae;Asz;Bk;Nd;Fc;Fq;Rt;By;Abf;a6:;MOVW	(R4)(R6), R5;ADD	R5, R2, R5;Al;Eu;TBNZ	$0, R5, a7;Al;ArS;Oc;AlG;AkJ;a7:;ADD	$1, R0, R5;Op;Rh;Ej;Cs;a8:;Aq;Bc;Au;At;a9:;As;Ct

TEXT ·Fn33(SB), $112-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Ni;Ac5;Aer;Eo;Bn;a1:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Fw;Fm;a2:;CBZW	R6, a9;AmE;Rf;Ak;Xv;Ao;Aj8;Cp;a3:;Ac;Md;AcC;Ee;Cz;Jv;a4:;Bl;TBZ	$63, R3, a5;Ur;Cd;Af;Ad;Ae;Ac;Fn;Fm;Md;AcC;Cb;Aa;a5:;MOVW	(R4)(R5), R8;CMPW	$10, R8;BEQ	af;No;Bl;Az;Aiz;CMP	R8, R4;BHS	ap;Ex;Bu;MOVD	Ty3(SB), R4;Ec;BNE	ao;Cx;Cw;Ce;Do;Eq;AhF;El;Ga;Ba;Lg;LDP	40(R2), (R4, R6);Gk;Aac;Gd;Tx;Hd;Tn;BNE	am;Bs;Cj;Ac;Di;Bp;Aa;Bz;Bh;Fm;Aa5;CBNZW	R2, a6;Eo;Cv;a6:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;Fm;a7:;CBNZW	R6, a3;Ac;Ir;Iq;Fo;Dn;a8:;Cj;Ac;Fm;Qd;Iq;Me;a9:;Gn;CMPW	$36, R6;Ku;Lq;Ak;No;Bl;Az;Aax;Mu;BHS	al;Ex;Bu;Jx;Ec;Aaf;Bs;Bi;Bp;Aa;Bz;Bh;Ac;Oe;Al;MOVD	$15, R6;AfH;Hn;Al;Ga;Ba;Ap;Na;Ep;We;Gd;Bu;If;Ec;Pt;Cx;Cw;Aa;Dx;Cl;Gg;Ac3;CBNZW	R5, aa;Hq;Dt;aa:;Bl;Az;Ib;Lh;Ai;Am;Im;Bv;Bk;AjD;Kk;Gz;Acd;Aq;Cz;Gg;ab:;CBZW	R5, ac;Fl;Fs;ac:;Ac;AmD;Al;Aa4;Bl;Az;Aax;Lx;Rl;Zw;Bu;Afw;Ep;Mt;Cx;Cw;Ce;Ho;CBZW	R0, ad;Cj;Fl;Fs;ad:;MOVD	32(R2), R1;Gg;MOVW	(R1)(R4), R1;CMPW	$34, R1;Acc;By;Cj;ae:;Az;Dl;Ay;Ab;af:;Az;Be;Ay;Ab;ag:;Aq;Bq;Au;At;ah:;As;ai:;Aq;Bc;Au;At;aj:;As;ak:;Aq;Bc;Au;At;al:;As;am:;Au;At;an:;As;ao:;Aq;Bc;Au;At;ap:;As;Ct

TEXT ·Fn330(SB), $144-20
Ah;Ag;Aj;Av;Bx;Io;Amb;Fx;Af;Ad;Ae;Ac;An;Bf;Ng;Aa;a0:;Ih;Sd;MOVD	$94, R4;Hq;Eo;Ai;Am;Hf;AlV;AnX;Aa;Ld;MOVW	l0+8(FP), R8;ADD	$4, R8, R9;Aw;MOVD	168(R0), R10;AkU;AhR;MOVWU	R8, R4;Ada;ADD	$12, R4, R4;Bb;MOVW	(R7)(R4), R5;Abu;Ts;Jj;MOVD	R4, 120(RSP);Ati;AtJ;At7;Akd;MOVW	(R7)(R9), R11;ADD	R6<<5, R11, R1;ADD	$4, R1, R12;Bt;ADD	R5<<5, R11, R11;Adx;MOVW	(R7)(R12), R13;CBZW	R13, a1;ADD	$4, R11, R14;Cq;MOVW	(R7)(R14), R15;CBNZW	R15, a1;MOVW	R13, (R7)(R14);MOVW	ZR, (R7)(R12);a1:;Agh;ADD	$52, R8, R4;Bb;MOVW	(R7)(R4), R3;SUB	$1, R10, R4;Ap;ADD	$36, R8, R2;Ai;Am;Bm;Aaj;Aa;Cf;Qs;AmI;Ak;Xf;Yr;AmJ;Ax;Amv;Aw;Amw;Bg;Anf;Br;Ang;Bt;Al;Ao;MOVW	l1+12(FP), R13;AmR;Ck;MOVW	84(RSP), R14;At8;Ap3;AqN;ApI;AqM;ApG;AcM;AaE;Aj0;ArN;AnE;AoV;CBZW	R3, a2;Uq;MOVD	R16, 96(RSP);Aqw;Id;Ll;Anq;AbH;Ai;Am;Bm;Gj;Aa;AaH;MOVD	104(RSP), R13;MOVD	96(RSP), R16;a2:;ArL;St;AsQ;Abu;Ox;AqF;Ae5;a3:;MOVW	R6, (R7)(R4);a4:;MOVD	R10, 168(R0);Ab

TEXT ·Fn331(SB), $16-20
Ah;Ag;Aj;Av;AjC;ADD	$16, R2, R3;Bj;MOVW	(R1)(R3), R3;AbW;ADD	$20, R2, R2;Bd;MOVBU	(R1)(R2), R1;Wp;MOVD	$3, R1;Di;CSEL	NE, R1, R2, R0;Ay;Ab;a0:;Be;Ay;Ab

TEXT ·Fn332(SB), $160-20
Ah;Ag;Aj;Av;Bx;Io;Amb;Fx;Af;Ad;Ae;Ac;An;Bf;Ng;Aa;a0:;Xk;Ass;SUB	$16, R9, R10;All;MOVWU	R2, R11;MOVW	(R8)(R11), R12;ADD	R3<<5, R12, R12;Bt;Ar9;ADD	$144, R12, R13;Ck;MOVHU	(R8)(R13), R13;CBZW	R13, a1;AqX;Abr;MOVW	R10, 108(RSP);AjN;ADD	$20, R12, R12;Cp;a1:;Aeg;Bd;MOVW	ZR, (R8)(R2);Ar;MOVD	ZR, (R8)(R1);a2:;Agu;Sd;Ab;a3:;ADD	$16, R12, R12;a4:;Ih;TBZ	$63, R7, a5;MOVW	R13, 84(RSP);Agk;Fx;Af;Ad;Ae;Ac;An;Bf;ApW;Ve;Ash;Ae6;Agd;MOVW	84(RSP), R13;Ng;Aa;a5:;AtX;MOVW	(R8)(R14), R14;CBNZW	R14, a6;Ai7;Da;a6:;TBZ	$0, R14, a7;Ai7;Da;a7:;ADD	$40, R14, R14;Cq;MOVHU	(R8)(R14), R14;Ai7;AeG;Oh;a8:;AgG;CBNZW	R13, a3;Cn;a9:;SUB	$1, R9, R11;Br;MOVB	ZR, (R8)(R11);Ih;Sd;Auk;Afg;MOVD	$95, R4;Gf;Ai;Am;Hf;AlV;AnX;Aa;Ld;Ln;SUB	$12, R8, R9;Aw;MOVD	168(R0), R10;AkU;CBNZW	R9, aa;Ac;MOVD	R8, R9;MOVD	R7, R8;AcF;Cn;aa:;MOVW	108(RSP), R4;Bb;Ada;AgR;Al;MOVW	(R7)(R5), R5;Abu;Ts;BEQ	ad;MOVW	R4, 92(RSP);Atj;MOVD	128(RSP), R9;MOVW	(R7)(R9), R11;ADD	R6<<5, R11, R1;Vs;Ak;ADD	R5<<5, R11, R11;MOVW	R11, 100(RSP);MOVW	(R7)(R6), R12;CBZW	R12, ab;ADD	$4, R11, R13;Ck;MOVW	(R7)(R13), R14;CBNZW	R14, ab;MOVW	R12, (R7)(R13);MOVW	ZR, (R7)(R6);ab:;MOVW	R1, 104(RSP);AgB;ADD	$52, R4, R5;Al;MOVW	(R7)(R5), R3;SUB	$1, R10, R5;Cm;ADD	$36, R4, R2;Ai;Am;Bm;Aaj;Aa;Cf;Adb;AmI;Ak;Xf;Add;AmJ;Ax;Amv;Aw;Amw;Bg;Anf;Br;Ang;Bt;Al;Ao;MOVW	l1+12(FP), R13;AmR;Ck;MOVW	88(RSP), R14;At8;Ap3;AqN;ApI;AqM;ApG;AcM;AaE;Aj0;ArN;AnE;AoV;CBZW	R3, ac;AcL;MOVD	R16, 112(RSP);Aqx;Ue;Ll;Anq;AbH;Ai;Am;Bm;Gj;Aa;Ug;MOVD	120(RSP), R13;ApP;ac:;ArL;St;AsQ;Ln;Ox;AqF;AsG;ad:;Ahj;Ar;MOVW	(R7)(R1), R1;Abt;ADD	$8, R2, R3;Bj;MOVW	R1, (R7)(R3);At3;MOVD	(R7)(R1), R1;Bd;MOVD	R1, (R7)(R2);MOVD	R8, R9;AcF;Bn

TEXT ·Fn333(SB), $16-20
Ah;Ag;Aj;Av;Bz;Ahh;Bb;Du;CBZW	R4, a4;Ar;MOVBU	(R3)(R1), R4;AhG;Ji;Bd;Pc;Bd;Pc;TBZ	$0, R2, a0;Cr;Bn;a0:;ADD	$40, R2, R2;Bd;MOVHU	(R3)(R2), R2;MOVD	$65535, R4;Aik;Gv;Cr;Bn;a1:;Di;Ot;AeY;a2:;Ay;Ab;a3:;Cr;Ay;Ab;a4:;Be;Ay;Ab

TEXT ·Fn334(SB), $16-20
Ah;Ag;Aj;Av;AjC;Bd;MOVW	(R1)(R2), R2;ADD	$144, R2, R2;Bd;MOVHU	(R1)(R2), R1;Wp;MOVD	$2, R1;CSEL	EQ, R1, ZR, R0;Ay;Ab

TEXT ·Fn335(SB), $144-20
Ah;Ag;Aj;Av;Cl;Dv;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Aea;Al;Eu;Vs;Ak;Aa9;Ts;Wg;Uq;MOVW	R5, 92(RSP);Kc;AaV;Pg;Nw;AdT;MOVHU	(R4)(R8), R8;MOVH	R8, 66(RSP);Ny;Akd;AfU;MOVW	R10, 100(RSP);Aed;Br;Qk;Adx;MOVWU	R10, R12;MOVW	(R4)(R12), R1;MOVW	R1, 84(RSP);LSL	$2, R11, R12;ADD	R12<<2, R12, R12;ADD	R1, R12, R12;MOVD	R8, R13;MOVW	R13, 68(RSP);SUB	$8, R12, R12;Api;Cs;a1:;Fl;a2:;Az;Dl;Ay;Ab;a3:;Bl;AuW;Agk;As1;Cd;Af;Ad;Ae;Adp;AaH;AsH;Rv;Fq;MOVHU	66(RSP), R8;Acu;AkX;Ale;Agd;MOVW	68(RSP), R13;MOVW	80(RSP), R14;Cb;Aa;a4:;ADD	$1, R14, R14;CMPW	R14, R11;Gw;MOVWU	R12, R15;Aa8;CMPW	R5, R15;BLO	a5;ADD	$4, R12, R15;Df;MOVHU	(R4)(R15), R15;SUB	$20, R12, R12;Gx;Aot;Gx;Cg;Bn;a5:;Ad5;ADD	$8, R10, R13;Ck;MOVW	(R4)(R13), R14;Aaq;Ok;Aqw;ADD	R14, R14, R7;CMPW	R12, R7;CSINC	HI, R7, R11, R7;CMPW	$8, R7;ApB;CSEL	HI, R7, R10, R7;Gs;LSL	$2, R7, R10;ADD	R10<<2, R10, R2;CBNZW	R1, a6;AvJ;MOVW	(R4)(R10), R4;Bl;Az;Aiy;AhZ;Rj;Ex;Bu;Mg;Ei;Kf;Bs;Cy;Bp;Ce;Do;Eq;Cv;a6:;Arf;MOVW	(R4)(R10), R4;Bl;Az;Aiy;AhZ;Jk;Ex;Bu;Aq4;Ec;Hw;Bs;Bp;Bk;Ci;Co;Ee;Cz;Dc;a7:;Ow;Kb;Abp;Id;MOVW	(R3)(R5), R10;ADD	$4, R10, R5;Al;MOVW	(R3)(R5), R11;Ajk;ArK;Ad5;AsH;MOVHU	66(RSP), R8;By;Cj;Qd;Iq;Me;a8:;ADD	$4, R10, R2;Bd;MOVW	R12, (R4)(R2);MOVWU	R10, R2;MOVW	R1, (R4)(R2);ADD	$4, R7, R2;Bd;Ajc;LSL	$2, R11, R6;ADD	R6<<2, R6, R6;ADD	R1, R6, R6;ADD	$12, R7, R7;Ao;Si;ADD	$8, R6, R9;Aw;MOVW	R7, (R4)(R9);AdS;Afj;ADD	$18, R6, R2;Bd;MOVH	ZR, (R4)(R2);ADD	$16, R6, R2;Bd;MOVH	R8, (R4)(R2);ADD	$12, R6, R2;Bd;MOVW	R5, (R4)(R2);Cg;Bn;a9:;Aq;Bc;Au;At;aa:;As;ab:;Aq;Au;At;ac:;As;Ct

TEXT ·Fn336(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Ef;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Po;Gr;Ra;Sj;ADD	R2<<5, R8, R9;ADD	$28, R9, R10;Bg;Ig;CBZW	R10, a1;Cg;Fk;a1:;ADD	R3<<5, R8, R8;ADD	$28, R8, R10;Bg;Ig;CBZW	R10, a2;Cg;Fk;a2:;Vk;Ig;AlQ;Akq;At6;Vb;AtW;AfI;Ab6;Jj;Cg;Fk;a3:;Aed;Br;Jz;Ag7;Ck;Ql;Ab6;Hu;Cg;Fk;a4:;ADD	$152, R10, R10;Bg;Ig;ADD	$152, R12, R11;Br;Jz;Aic;Gw;Cg;Fk;a5:;ADD	$12, R9, R9;Aw;Ajd;Auy;Bg;MOVD	R9, (R5)(R10);ADD	$12, R8, R8;Ax;MOVD	(R5)(R8), R8;Ao;MOVD	R8, (R5)(R7);Auz;Ax;Sj;CBNZW	R8, a6;AiY;Dw;a6:;TBZ	$0, R8, a7;AiY;Dw;a7:;ADD	$44, R8, R9;Aw;AiP;TBNZ	$6, R9, a8;AiY;Dw;a8:;ADD	$36, R8, R9;Aw;Gh;CBZW	R9, a9;AiY;Dw;a9:;ADD	$48, R8, R1;aa:;Qm;CBNZW	R7, ab;Xd;Dq;ab:;TBZ	$0, R7, ac;Xd;Dq;ac:;ADD	$44, R7, R8;Ax;AiO;TBNZ	$6, R8, ad;Xd;Dq;ad:;ADD	$36, R7, R8;Ax;Sj;CBZW	R8, ae;Xd;Dq;ae:;ADD	$48, R7, R2;af:;Sq;AmF;Ao;ADD	$24, R2, R8;Ax;MOVW	(R5)(R8), R3;Qm;CMPW	$25, R3;Wd;Ab9;Pt;Hb;ag:;Ab9;Pt;Ko;Vj;Ar3;MOVW	(R5)(R8), R2;ah:;Ba;Ap;Ai;Am;Bm;CALL ·Fn408(SB);Fb;Es;Hh;Gz;Acc;Ym;By;Ca;Dc;Fk;ai:;Cg;aj:;Iw;Ap;Dl;Bw;Ab

TEXT ·Fn338(SB), $160-16
Ah;Ag;Aj;Av;Cl;Dv;Db;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Ag8;Al;MOVD	R5, 136(RSP);Abs;Vs;Ak;Pg;CBZW	R7, aa;AqO;Zs;Ny;MOVD	R9, 120(RSP);AtZ;MOVD	R10, 112(RSP);Ax;Aft;Bn;a1:;AjW;Nh;a2:;AdZ;AuO;Ats;AcL;Af;Ad;Ae;An;Ug;Ajp;Ajn;AsE;Rt;MOVD	120(RSP), R9;MOVD	112(RSP), R10;By;Aa;a3:;MOVW	(R4)(R9), R3;ADD	R7<<3, R3, R3;SUB	$8, R3, R11;Br;Qk;TBNZ	$0, R11, a4;ADD	$44, R11, R12;Bt;MOVHU	(R4)(R12), R12;UBFX	$2, R12, $1, R12;Ch;a4:;UBFX	$3, R11, $1, R12;a5:;CBZW	R12, a9;Auo;Bj;Ih;AfS;Gc;AfT;ADD	$1, R7, R12;MOVW	(R4)(R8), R13;MOVW	(R4)(R10), R14;Tr;Ok;MOVW	R11, 92(RSP);MOVW	R3, 96(RSP);ADD	R13, R13, R13;Tr;CSINC	HI, R13, R7, R7;CMPW	$8, R7;ApC;CSEL	HI, R7, R12, R7;Atr;LSL	$3, R7, R13;CBNZW	R14, a6;MOVD	·_consts+152(SB), R14;MOVW	(R4)(R14), R4;SUB	$1, R1, R14;MOVD	R14, 168(R0);LDP	40(R0), (R14, R15);CMP	R15, R4;BHS	ai;ADD	R4<<4, R14, R4;Dg;Mg;To;BNE	ah;Cx;Afh;Cw;Ce;Do;Eq;Cv;a6:;MOVD	·_consts+160(SB), R15;MOVW	(R4)(R15), R4;SUB	$1, R1, R15;MOVD	R15, 168(R0);LDP	40(R0), (R15, R16);CMP	R16, R4;Wd;ADD	R4<<4, R15, R4;Dg;AcW;To;Ku;Bs;AqC;MOVD	R13, R2;Bp;Bk;Ci;Co;Ee;Cz;Dc;a7:;Ow;Nv;Abp;AaI;AfM;ADD	$1, R7, R12;An;Sb;Ajn;Rt;MOVD	120(RSP), R9;MOVD	112(RSP), R10;MOVW	92(RSP), R11;MOVD	R0, R14;Bc;Aa;Iq;MOVW	96(RSP), R3;a8:;Agj;MOVW	R14, (R4)(R10);ADD	R7<<3, R14, R7;ADD	$4, R7, R12;Bt;MOVW	R3, (R4)(R12);MOVWU	R7, R3;MOVW	R11, (R4)(R3);MOVW	(R4)(R6), R3;CBNZW	R3, a1;Nh;Dw;a9:;Nh;aa:;Gn;UBFX	$1, R6, $31, R7;AhN;AcL;Ak;Bd;MOVD	R2, 128(RSP);Fz;SUB	R6>>1, R7, R6;Abq;Cg;Ez;ab:;Az;Ab;ac:;Tc;ad:;Bl;TBZ	$63, R3, ae;Atq;Yt;Cd;Af;Ad;Ae;Qp;ApS;Ug;Ajp;Adc;Fd;Cb;Aa;ae:;ArQ;ADD	R8, R1, R9;MOVW	(R4)(R5), R10;ADD	R10, R7, R10;ADD	R10<<3, R8, R8;Al5;Ax;MOVD	(R4)(R8), R8;Aw;MOVD	(R4)(R9), R11;MOVD	R8, (R4)(R9);ArQ;ADD	R10<<3, R8, R8;Al5;Ax;MOVD	R11, (R4)(R8);Ih;AeK;Jd;Dt;af:;Ca;Au;At;ag:;MOVD	R16, R0;As;ah:;Ca;Au;At;ai:;As;Ct

TEXT ·Fn339(SB), $112-12
Ah;Ag;Aj;Dx;AbJ;Bj;Yc;Dj;UBFX	$1, R4, $31, R6;CBZW	R6, a0;Ed;AjV;AcK;Bb;Gu;Xv;Fz;SUB	R4>>1, R7, R4;AdD;Cg;Bn;a0:;Cm;Ab;a1:;Tc;a2:;Dh;Au1;Nw;Adu;Bq;Af;Ad;Ae;Sn;AjH;Uk;Yo;Md;Fq;Ea;Aa;a3:;ArA;ADD	R8, R1, R9;Aw;MOVD	(R2)(R9), R10;MOVW	(R2)(R3), R11;ADD	R11, R7, R11;ADD	R11<<3, R8, R8;Al5;Ax;MOVD	(R2)(R8), R8;MOVD	R8, (R2)(R9);ArA;ADD	R11<<3, R8, R8;Al5;Ax;MOVD	R10, (R2)(R8);Ih;CMPW	R7, R4;Lu;Pw

TEXT ·Fn34(SB), $160-16
Ah;Ag;Aj;Av;Cl;Dv;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Oe;Al;Eu;ADD	$1, R5, R6;Rf;Ao;Va;Ail;Wg;Ey;Cb;Dw;a1:;Aj7;ADD	R8, R8, R8;Ny;Akc;Ail;CSINC	HI, R8, R5, R5;CMPW	$8, R5;MOVD	$8, R6;CSEL	HI, R5, R6, R5;Alv;MULW	R2, R5, R6;Atm;MOVW	(R4)(R9), R1;CBZW	R1, a7;CBZW	R6, a6;AsU;Aut;Ax;MOVD	(R4)(R8), R2;MOVW	R2, R8;Aep;Nb;LSL	R8, R10, R8;MOVW	R8, R10;MOVD	R10, 136(RSP);MOVW	R6, R11;ADD	R10, R11, R11;Aee;LSR	$5, R2, R13;MOVD	R13, 128(RSP);As0;Ani;MOVD	R14, 120(RSP);AmT;SUB	R8, R1, R16;MOVW	R16, 72(RSP);Tq;AiS;Avk;AoB;CSEL	HI, R12, R8, R12;CMPW	R15, R8;CSEL	LO, R15, R8, R8;Aoh;Wi;MOVD	$65539, R15;ADD	R8, R15, R8;Avc;Zh;ADD	R12, R15, R12;Awj;AbA;Ab1;Zm;Ae2;SUB	R8, R15, R8;Ax;Qb;AoW;AhU;AgZ;Al6;Bt;AiF;AoB;Gw;Cs;a2:;AbA;AhU;CBZW	R12, a3;Zh;AgZ;Ae2;Al6;Bt;Qb;AiF;Ab1;Zm;SUB	R8, R15, R8;Ax;AoW;AoB;Gw;a3:;AjV;Bl;Az;Rz;Ai;Am;Fg;Bv;Bk;Ci;Co;CBZW	R0, a4;So;Uf;Of;AqP;Qc;Adr;Oq;Acb;AhO;AcL;Gs;Hr;Ald;Fs;a4:;Ac1;Acn;Adt;Be;Dn;a5:;MOVW	R16, R1;ADD	R10, R1, R1;Dt;a6:;Vl;Dp;Ai;Dd;Tm;Ce;Ip;Ma;Fo;Be;Dn;a7:;Bl;Az;ADD	$16, R6, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;AhF;Ac1;Acn;Adt;Be;Dn;a8:;AbM;Ar;AsF;Au7;At9;AaR;Tb;a9:;MOVD	112(RSP), R1;Asz;Abl;MOVD	104(RSP), R1;AsJ;aa:;Km;Ab;ab:;Aut;Ax;AnP;Ak;ORR	R6<<5, R2, R2;AjT;Ey;Cb;Dl;Dn;ac:;Iz;Hi;Aq;Qo;ApQ;Ju;Ai;Am;Bm;Eb;Aa;Cf;Cl;AjH;Adn;Agc;Ajh;Aje;MOVD	136(RSP), R1;Dt;ad:;Xu;Ej;ae:;Mq;AuT;Agw;Aq;Af;Ad;Ae;Bk;Ug;AaI;Em;Adr;Abi;Ald;By;af:;Ahm;Al;Hz;Ael;Br;AeP;Ad8;Op;BHI	ad;Ej;Fj

TEXT ·Fn340(SB), $176-16
Ah;Ag;Aj;Av;Cl;Dv;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Pj;AgJ;Iw;Kc;Pg;ADD	$36, R7, R8;Ax;AvM;Mj;Bl;AkI;Az;Aiy;CMP	R10, R9;Rk;ADD	R9<<4, R3, R3;Bu;MOVD	Ty3(SB), R9;Aan;Lw;Alu;AqQ;MOVW	R7, 100(RSP);AqX;LSL	$3, R4, R2;Bs;ADD	$76, R2, R1;Agh;Bp;Ce;Do;MOVD	R3, 152(RSP);Eq;Abj;Wl;AsO;Afm;ApV;Du;Adb;SUB	R4<<3, R5, R4;Nh;By;Cj;Ir;Ai;Am;Bm;Gj;Alc;Ce;ApZ;Hg;a1:;Ajp;Fa;ADD	R5<<3, R0, R6;MOVW	R6, 96(RSP);CBZW	R5, a2;Hq;MOVW	100(RSP), R7;Xi;Dt;a2:;Adb;ADD	$44, R5, R7;Ao;AaC;TBNZ	$6, R7, a3;Ka;Cv;a3:;ADD	$52, R5, R7;Ao;ApE;Ka;SUB	$24, R8, R9;Aw;MOVD	R7, (R3)(R9);ADD	$60, R5, R7;Ao;ApE;SUB	$16, R8, R10;Bg;MOVD	R7, (R3)(R10);ADD	$68, R5, R7;Ao;ApE;SUB	$8, R8, R11;Br;MOVD	R7, (R3)(R11);ADD	$72, R5, R7;Ao;MOVW	(R3)(R7), R1;CMPW	$25, R1;BLO	a5;Ard;MOVW	(R3)(R12), R3;Ba;Lg;LDP	40(R2), (R4, R12);CMP	R12, R3;Mr;Gd;Tx;MOVD	Ty3(SB), R3;Aew;Ke;Aq0;MOVD	R10, 136(RSP);AjN;AqS;Bs;Cj;Bp;Ce;Do;Eq;Ajk;Fa;CBZW	R5, a4;MOVW	R0, 80(RSP);MOVD	R3, 160(RSP);Up;MOVW	100(RSP), R4;ADD	$48, R4, R4;Bb;Du;By;Fw;Cj;Ir;Ai;Am;Bm;Gj;MOVW	80(RSP), R0;Ce;Ap1;Nd;a4:;MOVW	96(RSP), R6;Ka;Ajs;MOVD	136(RSP), R10;Ae6;Cu;a5:;ADD	$48, R5, R1;Ar;AfL;a6:;ADD	$48, R6, R1;Ar;MOVW	R0, (R3)(R1);MOVD	(R3)(R9), R0;ADD	$52, R6, R1;Ar;Aql;MOVD	(R3)(R10), R0;ADD	$60, R6, R1;Ar;Aql;MOVD	(R3)(R11), R0;ADD	$68, R6, R1;Ar;Aql;a7:;AgA;ADD	$4, R0, R1;Ar;AlL;Mp;MOVW	R6, (R3)(R0);MOVWU	R6, R0;Fl;MOVW	R1, (R3)(R0);MOVW	R8, 64(R2);Lg;Ab;a8:;Cd;Au;At;a9:;As;aa:;ADD	$8, R0, R0;Is;Hp;ab:;Oa;TBZ	$63, R1, ac;Gs;Qv;AsN;Cj;Af;Ad;Ae;Ce;ApZ;Nt;MOVW	96(RSP), R6;Em;Xi;By;Ala;ac:;MOVWU	R0, R4;Du;TBNZ	$0, R4, ad;Bb;MOVW	(R3)(R4), R9;Oc;MOVW	R9, (R3)(R4);MOVW	(R3)(R8), R7;ad:;ADD	$1, R5, R4;ADD	$36, R7, R5;Al;Fa;Ha;Zy;Ka;Hp;Cv;ae:;Aq;Lj;Au;At;af:;As;Ct

TEXT ·Fn342(SB), $224-28
Ah;Ag;Aj;Av;Bx;Hs;Abx;Dk;Vn;Fi;Dm;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Fv;Aa;a0:;Nr;SUB	$96, R7, R8;Aqf;Yy;MOVD	$65534, R10;SUB	R10, R2, R11;CBNZW	R11, a1;Nn;Cs;a1:;Aez;Jc;MOVD	$3, R11;Cs;a2:;ADD	$72, R5, R11;Br;MOVW	(R9)(R11), R11;ADD	R2<<1, R2, R12;Anm;Ad5;Bt;Apd;Br;MOVBU	(R9)(R11), R11;MOVD	$101, R13;AND	R11, R13, R11;ADD	R12<<1, R11, R11;a3:;Ags;MOVWU	R3, R12;ADD	$8, R3, R13;Ck;MOVW	(R9)(R13), R14;Zp;Bj;MOVW	(R9)(R3), R15;LSL	$3, R15, R16;ADD	$76, R16, R16;LSL	$3, R14, R14;MOVW	(R9)(R12), R17;CMPW	R16, R14;Ks;Arf;MOVW	(R9)(R10), R9;Eg;Dy;AiD;CMP	R10, R9;BHS	by;ADD	R9<<4, R6, R6;AoI;MOVD	Ty5(SB), R9;CMP	R9, R6;BNE	bx;AlD;Aqu;MOVD	R13, 192(RSP);MOVD	R3, 184(RSP);MOVW	R16, 112(RSP);MOVW	R11, 116(RSP);Bs;MOVD	R17, R1;Afi;Bp;Bk;MOVD	32(R3), R9;MOVW	112(RSP), R4;UBFX	$3, R4, $29, R4;Ap5;MOVD	192(RSP), R5;MOVW	R4, (R9)(R5);MOVD	200(RSP), R4;MOVW	R0, (R9)(R4);MOVD	184(RSP), R4;MOVW	(R9)(R4), R15;Ac;An;Fr;Yr;Yq;Ask;MOVD	R0, R17;a4:;AaV;SUB	$4, R7, R3;Bj;Ub;MOVW	R12, (R9)(R3);SUB	$72, R7, R12;Bt;Aqu;MOVD	ZR, (R9)(R12);SUB	$16, R7, R13;Ck;MOVD	ZR, (R9)(R13);SUB	$24, R7, R14;Cq;MOVD	ZR, (R9)(R14);SUB	$32, R7, R16;Dr;MOVD	ZR, (R9)(R16);SUB	$40, R7, R19;Hl;MOVD	ZR, (R9)(R19);SUB	$64, R7, R20;Hm;MOVD	R20, 192(RSP);MOVD	ZR, (R9)(R20);SUB	$56, R7, R21;Jg;MOVD	R21, 184(RSP);MOVW	ZR, (R9)(R21);SUB	$88, R7, R22;Iy;MOVD	R22, 176(RSP);MOVD	ZR, (R9)(R22);SUB	$48, R7, R23;Pn;MOVH	R2, (R9)(R23);Ape;SUB	$52, R7, R24;Aby;SUB	$44, R7, R25;MOVWU	R25, R25;ADD	R15<<3, R17, R17;MOVW	R17, 84(RSP);MOVWU	R17, R26;ADD	$28, R17, R30;MOVWU	R30, R30;ADD	$20, R17, R10;Bg;ADD	$12, R17, R0;Mp;ADD	$4, R17, R6;Ak;ADD	$36, R17, R5;Al;SUB	$50, R7, R22;Iy;SUB	$74, R7, R7;Ao;ADD	$40, R17, R12;Bt;ADD	$42, R17, R20;Hm;ADD	$44, R17, R21;Jg;MOVD	R21, 168(RSP);ADD	$62, R17, R21;Jg;MOVD	R21, 160(RSP);ADD	$54, R17, R21;Jg;MOVD	R21, 152(RSP);ADD	$46, R17, R21;Jg;MOVD	R21, 144(RSP);ADD	$66, R17, R21;Jg;ADD	$68, R17, R17;Ff;MOVD	R17, 136(RSP);ADD	$4, R1, R17;Ff;Ar;Ax;AqW;MOVD	$65533, R8;CMPW	R8, R2;MOVD	$24, R2;CSEL	HI, R2, ZR, R2;ORR	R2, R11, R2;MOVH	R2, (R9)(R24);MOVW	R15, (R9)(R25);MOVW	(R9)(R3), R2;MOVW	R2, (R9)(R26);MOVD	(R9)(R13), R2;MOVD	R2, (R9)(R30);MOVD	(R9)(R14), R2;MOVD	R2, (R9)(R10);MOVD	(R9)(R16), R2;MOVD	R2, (R9)(R0);MOVD	(R9)(R19), R2;MOVD	R2, (R9)(R6);MOVW	(R9)(R25), R2;MOVW	R2, (R9)(R5);MOVH	ZR, (R9)(R22);MOVH	R4, (R9)(R7);MOVHU	(R9)(R23), R2;MOVH	R2, (R9)(R12);MOVHU	(R9)(R22), R2;MOVH	R2, (R9)(R20);MOVHU	(R9)(R24), R2;MOVD	168(RSP), R3;MOVH	R2, (R9)(R3);MOVD	184(RSP), R2;MOVW	(R9)(R2), R2;Ap1;MOVW	R2, (R9)(R3);MOVD	192(RSP), R2;ApL;ApZ;AjU;MOVD	200(RSP), R2;ApL;ApX;AjU;MOVHU	(R9)(R7), R2;MOVH	R2, (R9)(R21);MOVD	176(RSP), R2;ApL;Ajo;AjU;MOVW	ZR, (R9)(R17);Pk;MOVW	R2, (R9)(R1);MOVD	(R9)(R1), R2;Ajm;AjU;MOVW	(R9)(R3), R2;ADD	$48, R2, R4;Bb;MOVD	ZR, (R9)(R4);ADD	$64, R2, R4;Bb;MOVH	ZR, (R9)(R4);ADD	$32, R2, R4;Bb;MOVW	ZR, (R9)(R4);ADD	$56, R2, R4;Bb;MOVD	ZR, (R9)(R4);ADD	$44, R2, R4;Bb;MOVHU	(R9)(R4), R5;MOVD	$65087, R6;AND	R5, R6, R5;MOVH	R5, (R9)(R4);ADD	$66, R2, R4;Bb;MOVHU	(R9)(R4), R4;CBNZW	R4, a5;Nx;Lk;Cu;a5:;Nx;ADD	$84, R5, R6;Ak;Ase;AmO;Ao;MOVHU	(R9)(R7), R7;MULW	R4, R7, R4;ADD	R4<<1, R6, R4;a6:;ADD	$36, R2, R6;Ak;Ase;SUB	R6<<3, R2, R7;CBZW	R6, a9;TBZ	$0, R2, a7;Be;Da;a7:;Mf;a8:;MOVD	R9, 208(RSP);MOVW	R7, 104(RSP);MOVW	R4, 108(RSP);ADD	$72, R5, R5;Al;MOVD	R5, 200(RSP);Iu;Rv;Cg;Nn;JMP	ar;a9:;Be;Cg;Ajj;aa:;ADD	$16, R2, R4;Bb;MOVW	(R9)(R4), R4;Ag8;Al;Asd;ADD	$28, R2, R6;Ak;ADD	R4, R5, R5;SUB	R5, R0, R0;MOVW	R0, (R9)(R6);ADD	$40, R2, R0;Mp;MOVHU	(R9)(R0), R0;CMPW	R8, R0;BLS	ab;AmA;Al;Asd;ADD	$32, R2, R6;Ak;MOVW	(R9)(R6), R8;LSL	$5, R5, R10;SUB	R5<<1, R10, R5;ADD	R4, R5, R4;ADD	R8, R4, R4;ADD	$500, R4, R4;MOVW	R4, (R9)(R6);ab:;CBZW	R1, ap;ADD	R1<<3, R7, R4;SUB	$8, R4, R4;Bb;MOVWU	R7, R5;MOVW	(R9)(R4), R4;Asd;TBZ	$0, R5, ac;UBFX	$16, R5, $16, R6;ADD	$70, R2, R7;Ao;Arn;UBFX	$8, R5, $8, R6;ADD	$68, R2, R7;Ao;Arn;Hb;ac:;ADD	$36, R5, R6;Ak;MOVW	(R9)(R6), R7;CBZW	R7, ad;MOVD	$68, R7;Fs;ad:;MOVD	$40, R7;ae:;ADD	R5, R7, R7;Ao;MOVHU	(R9)(R7), R7;ADD	$68, R2, R8;Ax;MOVH	R7, (R9)(R8);Ase;CBZW	R6, af;MOVD	$70, R6;Mx;af:;MOVD	$42, R6;ag:;ADD	R5, R6, R6;Ak;MOVHU	(R9)(R6), R6;ADD	$70, R2, R7;Ao;Arn;ADD	$44, R5, R6;Ak;MOVBU	(R9)(R6), R6;TBZ	$3, R6, ah;ADD	$44, R2, R6;Ak;MOVHU	(R9)(R6), R7;ORR	$8, R7, R7;MOVH	R7, (R9)(R6);ah:;TBNZ	$0, R4, ai;ADD	$44, R4, R6;Ak;MOVBU	(R9)(R6), R6;TBZ	$4, R6, ai;ADD	$44, R2, R6;Ak;MOVHU	(R9)(R6), R7;ORR	$16, R7, R7;MOVH	R7, (R9)(R6);ai:;CMPW	$1, R1;BEQ	ap;ADD	$44, R2, R1;Ar;MOVBU	(R9)(R1), R1;TSTW	$3, R1;Rn;TBNZ	$0, R5, al;ADD	$40, R5, R1;Ar;MOVHU	(R9)(R1), R1;CMPW	R0, R1;Rn;ADD	$64, R5, R0;Mp;MOVHU	(R9)(R0), R0;TBNZ	$0, R4, aj;ADD	$64, R4, R1;Ar;MOVHU	(R9)(R1), R1;CMPW	R0, R1;Aac;Or;aj:;CBNZW	R0, ak;Cr;JMP	ao;ak:;Vo;JMP	ao;al:;UBFX	$8, R5, $8, R1;CMPW	R1, R0;Rn;TBZ	$0, R4, am;Cr;JMP	ao;am:;ADD	$64, R4, R0;Mp;MOVHU	(R9)(R0), R1;an:;ADD	$1, R1, R0;ao:;ADD	$64, R2, R1;Ar;MOVH	R0, (R9)(R1);ap:;MOVW	92(RSP), R0;Se;MOVW	R0, 64(R1);AqL;Ab;aq:;Wq;CSET	EQ, R14;ADD	R1, R14, R1;ADD	$8, R0, R0;AaQ;ar:;Eg;TBZ	$63, R6, as;AsY;MOVW	R1, 100(RSP);Adv;Ata;MOVW	R0, 80(RSP);Aa;Dm;Af;Ad;Ae;Yj;Alg;Ajm;MOVW	108(RSP), R4;MOVD	200(RSP), R5;Add;MOVD	$65533, R8;MOVD	208(RSP), R9;Yn;Ak8;Fv;MOVW	80(RSP), R0;as:;ADD	$6, R0, R12;Bt;ADD	$4, R0, R13;Ck;MOVWU	R0, R14;ADD	$20, R2, R15;Df;Akr;Av5;MOVW	(R9)(R14), R14;AkV;CBNZW	R16, at;TBNZ	$0, R14, at;ADD	$45, R14, R17;Ff;MOVBU	(R9)(R17), R17;TBZ	$0, R17, at;ADD	$44, R2, R17;Ff;MOVHU	(R9)(R17), R19;ORR	$256, R19, R19;MOVH	R19, (R9)(R17);at:;TBZ	$0, R14, av;MOVD	R13, R17;MOVBU	R12, R19;CBZW	R10, au;MOVWU	R12, R20;UBFX	$8, R12, $24, R12;Awr;ADD	R20>>8, R19, R19;MOVBU	R13, R20;JMP	ax;au:;ADD	$4, R2, R16;Dr;MOVW	R19, (R9)(R16);ADD	$12, R2, R16;Dr;MOVBU	R13, R20;MOVW	R20, (R9)(R16);And;Dr;Awr;MOVW	R17, (R9)(R16);UBFX	$8, R12, $8, R12;MOVD	R12, R17;AcZ;JMP	az;av:;Am5;Bt;Apd;TBZ	$7, R12, aw;ADD	$44, R2, R12;Bt;Av4;ORR	$128, R17, R17;MOVH	R17, (R9)(R12);aw:;ADD	$12, R14, R12;Bt;Anc;Ff;ADD	$4, R14, R19;Hl;MOVW	(R9)(R12), R12;Asc;MOVW	(R9)(R19), R19;CBZW	R10, ay;ADD	$20, R14, R21;Jg;AkW;ADD	$16, R14, R22;Iy;MOVW	(R9)(R22), R22;ADD	$24, R14, R23;Pn;MOVW	(R9)(R23), R23;ADD	R17, R21, R17;ADD	R19, R22, R19;CMPW	$0, R21;CSEL	EQ, R12, ZR, R20;MOVD	R23, R12;ax:;ADD	$16, R2, R21;Jg;MOVW	(R9)(R21), R22;ADD	R22, R19, R19;MOVW	R19, (R9)(R21);ADD	$24, R2, R21;Jg;AkW;ADD	R12, R20, R12;Anr;ADD	$4, R2, R20;Hm;Dr;CMPW	$0, R17;CSEL	EQ, R21, ZR, R17;ADD	R17, R12, R12;Bt;ORR	R12<<32, R16, R12;MOVD	R12, (R9)(R15);MOVW	(R9)(R20), R12;Py;ay:;ADD	$12, R2, R16;Dr;MOVW	R12, (R9)(R16);And;Dr;MOVW	R17, (R9)(R16);ADD	$4, R2, R16;Dr;MOVW	R19, (R9)(R16);ADD	$24, R14, R16;Dr;ADD	$20, R14, R17;Ff;ADD	$16, R14, R20;Hm;MOVW	(R9)(R16), R12;MOVW	(R9)(R17), R16;MOVW	(R9)(R20), R17;az:;ADD	$24, R2, R20;Hm;MOVW	R12, (R9)(R20);Alo;ADD	$16, R2, R12;Bt;MOVW	R17, (R9)(R12);MOVD	R19, R12;MOVD	R17, R19;b0:;ADD	R12, R19, R12;TBZ	$0, R14, b3;ADD	$32, R2, R15;Df;AkV;SBFX	$5, R14, $1, R17;Ai3;AND	R19, R17, R17;Anr;Alo;AND	$61440, R13, R13;ADD	$40, R2, R17;Ff;MOVHU	(R9)(R17), R17;ADD	R13>>12, R12, R12;Ae3;CMPW	R13, R17;BLO	b1;MOVD	$10, R17;AND	R14, R17, R20;CMPW	$2, R20;BNE	b1;ADD	$100, R16, R16;Alo;b1:;Am9;Df;MOVW	(R9)(R15), R15;Aid;Avj;TBZ	$3, R14, b2;AcZ;Tw;b2:;UBFX	$8, R14, $8, R12;AcZ;JMP	bh;b3:;ADD	$28, R14, R13;Ck;ADD	$36, R14, R15;Df;ADD	$40, R14, R16;Dr;MOVHU	(R9)(R16), R17;Asb;MOVW	(R9)(R15), R19;MOVD	$65534, R20;CMPW	R20, R17;BEQ	b8;ADD	$45, R14, R21;Jg;MOVBU	(R9)(R21), R21;TBZ	$1, R21, b4;MOVD	$610, R21;JMP	b5;b4:;ADD	$32, R14, R21;Jg;AkW;b5:;ADD	$32, R2, R22;Iy;MOVW	(R9)(R22), R23;ADD	R23, R21, R21;MOVW	R21, (R9)(R22);ADD	$40, R2, R23;Pn;MOVHU	(R9)(R23), R23;CMPW	R8, R23;BLS	bb;ADD	$44, R14, R23;Pn;MOVBU	(R9)(R23), R23;TBNZ	$2, R23, bb;Apy;CMPW	R24, R17;BNE	b6;CBNZW	R19, b6;Ac0;JMP	bc;b6:;TBZ	$0, R23, b7;ADD	$100, R21, R17;MOVW	R17, (R9)(R22);JMP	bb;b7:;CBZW	R19, bb;ADD	$48, R14, R17;Ff;Asc;MOVD	$100, R23;MADDW	R23, R21, R17, R17;MOVW	R17, (R9)(R22);JMP	bb;b8:;ADD	$20, R14, R17;Ff;ADD	$16, R14, R21;Jg;ADD	$45, R14, R22;Iy;Asc;AkW;MOVBU	(R9)(R22), R22;TBZ	$1, R22, b9;MOVD	$610, R22;JMP	ba;b9:;ADD	$32, R14, R22;Iy;MOVW	(R9)(R22), R22;ba:;ADD	$32, R2, R23;Pn;MOVW	(R9)(R23), R24;ADD	R17, R17, R17;SUB	R17<<4, R17, R17;SUB	R21, R17, R17;ADD	R17, R22, R17;ADD	R24, R17, R17;SUB	$500, R17, R17;MOVW	R17, (R9)(R23);bb:;Apy;bc:;ADD	R13, R12, R12;MOVW	(R9)(R15), R13;CBNZW	R13, bd;Akl;JMP	be;bd:;ADD	$60, R14, R13;Ck;Asb;be:;ADD	$60, R2, R17;Ff;MOVW	(R9)(R17), R21;ADD	R21, R13, R13;MOVW	R13, (R9)(R17);MOVW	(R9)(R15), R13;CBNZW	R13, bf;Akl;JMP	bg;bf:;ADD	$56, R14, R13;Ck;Asb;bg:;Am9;Df;MOVW	(R9)(R15), R17;ADD	R17, R13, R13;MOVW	R13, (R9)(R15);ADD	$44, R14, R15;Df;MOVHU	(R9)(R15), R15;Aid;Avj;TBNZ	$2, R15, bl;MOVHU	(R9)(R16), R12;MOVD	R13, R15;AjS;Ae3;Ai3;bh:;TSTW	$65535, R12;BEQ	bi;CBZW	R4, bi;ADD	R1<<1, R4, R12;Bt;Av4;CBNZW	R17, bp;bi:;TBZ	$0, R14, bk;bj:;TBZ	$1, R14, bm;ADD	$56, R2, R12;Bt;Ad6;As2;ADD	$48, R2, R12;Bt;MOVW	(R9)(R12), R15;Ad6;As2;UBFX	$2, R14, $1, R12;JMP	bo;bk:;Am5;Bt;Akr;MOVD	$65534, R20;Apy;AqG;MOVD	R15, R13;MOVD	R12, R15;bl:;TBNZ	$0, R15, bn;Ae3;AjS;Ai3;bm:;CBZW	R16, bs;ADD	$48, R2, R12;ADD	$48, R14, R15;Df;MOVW	(R9)(R15), R15;Bt;MOVW	(R9)(R12), R16;ADD	R16, R15, R15;As2;ADD	$52, R14, R12;Bt;MOVW	(R9)(R12), R12;JMP	br;bn:;Am9;Df;ADD	$1, R13, R13;MOVW	R13, (R9)(R15);ADD	$48, R2, R13;Ck;MOVW	(R9)(R13), R15;Ad6;MOVW	R15, (R9)(R13);ADD	$44, R14, R13;Ck;Av5;UBFX	$1, R13, $1, R12;Ae3;Ai3;bo:;CBZW	R12, bs;Ub;JMP	br;bp:;ADD	$56, R2, R16;Dr;Ad6;MOVW	R15, (R9)(R16);ADD	$48, R2, R15;Df;AkV;Ame;Alo;Akr;MOVD	R12, R15;SUB	R13, R15, R16;CBZW	R16, bs;CMPW	$1, R16;BNE	bq;Ub;JMP	br;bq:;MOVW	(R9)(R5), R16;UBFIZ	$1, R12, $16, R12;ADD	R15, R12, R12;ADD	R16, R12, R12;Amd;Bt;Apd;TBZ	$0, R12, bs;Ub;br:;ADD	$52, R2, R15;Df;AkV;ADD	R12, R16, R12;MOVW	R12, (R9)(R15);bs:;TBZ	$0, R14, bt;UBFX	$3, R14, $1, R2;JMP	bw;bt:;Am5;Bt;MOVBU	(R9)(R12), R15;TBZ	$6, R15, bu;ADD	$44, R2, R15;Df;MOVHU	(R9)(R15), R16;ORR	$64, R16, R16;MOVH	R16, (R9)(R15);bu:;ADD	$40, R14, R14;Cq;MOVHU	(R9)(R14), R14;Ai7;AeG;BNE	bv;ADD	$42, R2, R14;Cq;MOVD	$-1, R16;MOVH	R16, (R9)(R14);ADD	$44, R2, R2;Bd;MOVHU	(R9)(R2), R14;ORR	$24, R14, R14;MOVH	R14, (R9)(R2);bv:;Akr;UBFX	$2, R12, $1, R2;bw:;Sz;MOVW	(R9)(R3), R12;ADD	$36, R12, R14;Cq;MOVW	(R9)(R14), R14;CMPW	R10, R14;BHI	aq;AaQ;MOVD	R11, R0;AqC;Me;Dw;bx:;It;Lj;Au;At;by:;As;Ct

TEXT ·Fn345(SB), $80-12
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Af6;SUB	$32, R4, R2;Bo;MOVW	R2, 64(R0);Wl;MOVW	R4, 64(RSP);SUB	$8, R4, R6;Ak;AcY;SUB	$16, R4, R6;Ak;AcY;SUB	$24, R4, R6;Ak;AcY;Gu;ApJ;Ix;MOVD	R6, (R5)(R7);SUB	$24, R4, R1;Adu;Bl;Az;Ai;Am;Kw;Aa;Cl;Bl;Az;Sn;Ai;Dd;CALL ·Fn245(SB);Aa;Bz;Bh;Gt;ADD	$12, R5, R6;Ak;Xy;Ye;Ba;MOVW	(R3)(R6), R1;Ap;AoK;CMP	R4, R7;Oi;Ahz;Bu;If;Ec;Ge;Cx;Cw;Aa;Dx;Cl;MOVD	·_consts+224(SB), R4;MOVW	(R2)(R4), R2;Bl;Az;AoK;CMP	R4, R2;Ri;ADD	R2<<4, R3, R3;Bu;Ux;Ei;Jc;Cx;Ac;Cw;Ce;Ho;Cj;MOVW	64(RSP), R4;a1:;Qt;Az;Ab;a2:;Aq;Au;At;a3:;As;a4:;Aq;Bc;Au;At;a5:;As;Ct

TEXT ·Fn346(SB), $256-16
Ah;Ag;Aj;Av;Dj;Jh;Bq;Af;Ad;Ae;Ac;An;Ea;Aa;a0:;Fh;Nr;Atq;SUB	$48, R7, R8;Yy;AbG;Ax;MOVW	(R6)(R8), R9;AhP;MOVD	R6, 240(RSP);MOVD	R8, 232(RSP);ADD	$12, R1, R9;AmW;ADD	$8, R2, R11;ADD	$20, R2, R12;ADD	$32, R2, R13;ADD	$24, R2, R14;ADD	$28, R2, R15;And;ADD	$20, R2, R17;ADD	$32, R2, R19;ADD	$24, R2, R20;ADD	$28, R2, R21;ADD	$12, R2, R22;ADD	$28, R2, R23;ADD	$12, R2, R24;ADD	$28, R2, R25;Aw;MOVD	R9, 224(RSP);Bg;MOVD	R10, 216(RSP);Br;MOVD	R11, 208(RSP);Bt;Aqu;Ck;MOVD	R13, 192(RSP);Cq;MOVD	R14, 184(RSP);Df;MOVD	R15, 176(RSP);Dr;AqE;Ff;MOVD	R17, 160(RSP);Hl;MOVD	R19, 152(RSP);Hm;MOVD	R20, 144(RSP);Jg;MOVD	R21, 136(RSP);MOVWU	R2, R26;MOVD	R26, 128(RSP);Iy;MOVD	R22, 120(RSP);Pn;MOVD	R23, 112(RSP);MOVWU	R2, R30;MOVD	R30, 104(RSP);Aby;MOVD	R24, 96(RSP);MOVWU	R25, R25;MOVD	R25, 88(RSP);Qh;Fz;Lk;Cs;a1:;SUB	$8, R7, R8;Ax;AfA;Zi;Ax;AfA;SUB	$24, R7, R8;Ax;AfA;SUB	$40, R7, R8;Ax;SUB	$24, R7, R4;Atf;Dh;SUB	$32, R7, R9;SUB	$40, R7, R10;SUB	$32, R7, R7;Ao;MOVD	R7, 232(RSP);Ko;MOVD	R7, 224(RSP);ApK;MOVD	R7, (R6)(R8);Cm;Lj;Fo;AcE;Ai;Am;Hf;CALL Fn344(SB);Aa;Bo;Dk;MOVD	232(RSP), R7;Acs;MOVD	224(RSP), R8;Afp;Lo;Cm;Adp;Ai;Dd;CALL ·Fn245(SB);Adn;Qj;MOVW	R5, 64(R6);Ab;a2:;ADD	$24, R7, R7;Ac;An;Yp;Cc;Aa;a3:;Dh;TBZ	$63, R5, a4;Alt;Gs;Bq;Af;Ad;Ae;Adk;MOVD	240(RSP), R6;Em;MOVD	232(RSP), R8;MOVD	224(RSP), R9;MOVD	216(RSP), R10;MOVD	208(RSP), R11;Aqd;MOVD	192(RSP), R13;MOVD	184(RSP), R14;Ap8;MOVD	168(RSP), R16;Ap0;MOVD	152(RSP), R19;MOVD	144(RSP), R20;ApU;ApR;MOVD	112(RSP), R23;Aqk;MOVD	88(RSP), R25;ApT;MOVD	104(RSP), R30;Ea;a4:;MOVW	(R6)(R9), R2;ADD	R7, R2, R2;ADD	$20, R2, R1;Ar;MOVW	(R6)(R1), R0;MOVW	(R6)(R10), R3;Ws;Th;MOVW	(R6)(R26), R3;Ws;Mr;MOVW	R3, (R6)(R1);MOVD	(R6)(R22), R0;ADD	$8, R2, R1;Ar;MOVD	R0, (R6)(R1);Dn;a5:;Wo;Oh;MOVW	(R6)(R11), R22;SUB	R3, R0, R0;ADD	R0, R22, R22;MOVW	R22, (R6)(R1);ADD	$12, R2, R0;Mp;ADD	$8, R2, R3;Bj;MOVW	(R6)(R3), R26;Sl;MOVW	(R6)(R0), R0;CMPW	R26, R12;Oj;MOVW	(R6)(R23), R15;SUB	R12, R26, R12;ADD	R15, R12, R12;Cv;a6:;MOVW	(R6)(R13), R26;MOVW	(R6)(R14), R12;SUB	R12, R0, R12;MOVW	(R6)(R15), R15;CMPW	R12, R0;CSEL	HS, R12, ZR, R0;ADD	R0, R26, R0;MOVD	R15, R12;a7:;MOVWU	R0, R15;Bt;ORR	R15<<32, R12, R12;MOVD	R12, (R6)(R3);MOVW	(R6)(R11), R12;CMPW	R22, R12;BHI	a8;Aqd;Ap8;ApR;ApT;Dn;a8:;MOVD	$-1, R12;MOVD	R12, (R6)(R3);Ia;MOVW	R15, (R6)(R1);Aqd;Ap8;ApR;ApT;a9:;ADD	$16, R2, R0;Mp;MOVW	(R6)(R0), R1;MOVW	(R6)(R10), R3;Rp;BLS	aa;MOVW	(R6)(R30), R3;Rp;Lt;MOVW	R3, (R6)(R0);MOVD	(R6)(R24), R0;MOVWU	R2, R1;MOVD	R0, (R6)(R1);Fs;aa:;MOVW	(R6)(R16), R24;SUB	R3, R1, R1;ADD	R1, R24, R24;MOVW	R24, (R6)(R0);ADD	$4, R2, R1;Ar;Bd;Ar6;MOVW	(R6)(R17), R17;MOVW	(R6)(R1), R1;CMPW	R3, R17;Ol;MOVW	(R6)(R25), R21;SUB	R17, R3, R17;ADD	R21, R17, R17;Fj;ab:;MOVW	(R6)(R19), R3;MOVW	(R6)(R20), R17;SUB	R17, R1, R17;MOVW	(R6)(R21), R21;CMPW	R17, R1;CSEL	HS, R17, ZR, R1;Zt;MOVD	R21, R17;ac:;MOVWU	R1, R21;Ff;ORR	R21<<32, R17, R17;MOVD	R17, (R6)(R2);MOVW	(R6)(R16), R17;CMPW	R24, R17;BHI	ad;Ap0;ApU;Aqk;Fs;ad:;AiS;MOVD	R17, (R6)(R2);MOVD	$-1, R21;MOVW	R21, (R6)(R0);Ap0;ApU;Aqk;ae:;ADD	$1, R4, R0;MOVW	(R6)(R8), R1;CMPW	R0, R1;Wb;Aa;Ac;An;Fd;Cn

TEXT ·Fn347(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;Fe;MOVB	(R4)(R5), R5;Bj;Apg;MOVW	R6, (R4)(R3);TBNZ	$31, R5, a0;Di;Fs;a0:;Pu;Lu;Di;Ez;a1:;CMNW	$32, R5;Ri;CMNW	$62, R5;Zz;Di;Ez;a2:;AND	$31, R5, R2;Abm;Cr;Dt;a3:;CMNW	$17, R5;Wj;SUB	$240, R6, R6;MOVW	R6, (R4)(R3);CMNW	$12, R5;BLS	a4;Di;Ez;a4:;Amc;Al;Hz;Ut;Ao;MOVD	·_consts+240(SB), R8;ADD	R7>>4, R8, R7;Ao;MOVB	(R4)(R7), R7;Ao;MOVW	R6, R8;Aep;LSR	R8, R7, R7;TBNZ	$0, R7, a5;Di;Ez;a5:;AND	$63, R5, R5;ORR	R6<<6, R5, R5;Atg;AeB;Hv;Ov;Ez;a6:;ADD	$2, R1, R6;Ak;Ach;EOR	$-128, R6, R6;MOVBU	R6, R7;AeD;Ti;Ov;Ez;a7:;AeY;Dw;a8:;AND	$15, R5, R5;Atg;MOVD	·_consts+232(SB), R6;ADD	R6, R5, R6;Ak;Ach;ADD	$1, R1, R7;Ao;AeT;Ak;UBFX	$5, R7, $3, R8;MOVW	R8, R8;LSR	R8, R6, R6;TBNZ	$0, R6, a9;Di;Ez;a9:;AND	$63, R7, R6;AeX;aa:;MOVBU	R6, R6;ORR	R5<<6, R6, R5;Atg;CMPW	R0, R2;BEQ	ad;Lh;ab:;ADD	R0, R1, R1;Ar;MOVBU	(R4)(R1), R1;EOR	$-128, R1, R1;MOVBU	R1, R1;CMPW	$63, R1;BLS	ac;Fu;Ez;ac:;ORR	R2<<6, R1, R1;Alk;Vo;Bw;Ab;ad:;Ua;Alk;ae:;Cj;Bw;Ab

TEXT ·Fn348(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;AeB;Wh;Fe;Xz;Li;AlR;Qw;CMPW	$4, R2;Wc;Ov;Ch;a0:;AND	$64512, R5, R2;MOVD	$55296, R5;Aas;Gv;Ov;Ch;a1:;ADD	$2, R1, R1;Ar;MOVHU	(R4)(R1), R1;AND	$64512, R1, R2;MOVD	$56320, R5;Aas;Pq;Ov;Ch;a2:;ADD	R6<<10, R1, R1;MOVD	$56613888, R5;Ob;Ic;Cp;a3:;Ua;a4:;Bj;Alk;a5:;Cj;Bw;Ab

TEXT ·Fn349(SB), $16-28
Ah;Ag;Aj;Av;Bx;Cf;AeB;Wh;Fe;Xz;UBFX	$8, R5, $24, R6;ORR	R5<<8, R6, R5;MOVHU	R5, R6;AlR;Qw;CMPW	$4, R2;Wc;Ov;Ch;a0:;AND	$64512, R5, R2;MOVD	$55296, R5;Aas;Gv;Ov;Ch;a1:;ADD	$2, R1, R1;Ar;MOVHU	(R4)(R1), R1;AND	$64512, R1, R2;MOVD	$56320, R5;Aas;Pq;Ov;Ch;a2:;ADD	R6<<10, R1, R1;MOVD	$56613888, R5;Ob;Ic;Cp;a3:;Ua;a4:;Bj;Alk;a5:;Cj;Bw;Ab

TEXT ·Fn35(SB), $128-20
Ah;Ag;Aj;Av;Cf;Fe;Hz;Kc;ADD	$1, R1, R7;Ao;Amg;Ax;ADD	$2, R1, R9;Aw;ADD	$2, R2, R10;Bg;ADD	$8, R1, R11;ADD	$3, R2, R12;Bt;Br;MOVD	168(R0), R13;Wy;MOVBU	(R4)(R7), R5;MOVB	R5, (R4)(R8);MOVBU	(R4)(R9), R5;Acf;MOVW	(R4)(R11), R5;MOVB	R5, (R4)(R12);MOVW	(R4)(R11), R5;Aak;Ed;Ef;Up;AjL;Oe;Al;Hj;Eo;MOVD	$4, R7;Cg;Bn;a0:;MOVD	R13, 168(R0);AeZ;Ay;Ab;a1:;ADD	$28, R6, R6;MOVD	R8, R13;Lj;a2:;Adu;Nw;Sr;SUB	$1, R13, R8;TBZ	$63, R8, a3;Fy;Af;Ad;Ae;Sn;An;Nd;Gl;Kb;Fq;ApM;AaO;Aa;a3:;ArS;ADD	R9, R6, R9;ADD	$8, R9, R10;Bg;MOVW	(R4)(R10), R12;ADD	R12, R7, R12;ADD	$7, R12, R12;CMPW	$1023, R12;BHI	a6;ADD	R7, R2, R12;MOVWU	R9, R13;AeS;AtX;AoZ;ADD	$1, R9, R13;Ck;AeS;ADD	$1, R12, R14;Cq;AoZ;ADD	$2, R9, R13;Ck;AeS;ADD	$2, R12, R14;Cq;AoZ;MOVW	(R4)(R10), R13;ADD	$3, R12, R14;Cq;MOVW	R13, (R4)(R14);MOVW	(R4)(R10), R3;CBNZW	R3, a4;ADD	$7, R7, R7;Ch;a4:;MOVD	R10, 88(RSP);Pa;ADD	$4, R9, R5;Al;Ac5;ADD	$7, R12, R1;Ai;Am;Bm;Gj;Gg;Id;AfY;Adl;Ahv;ADD	$7, R4, R7;Aa;Sn;An;Dc;Gl;Kb;Js;ApM;a5:;ADD	$1, R1, R9;MOVW	(R4)(R11), R10;Tt;Pr;AaX;Mf;Ay;Ab;a6:;AaX;Be;Ay;Ab

TEXT ·Fn351(SB), $160-28
Ah;Ag;Aj;Av;Bx;Bh;De;Db;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Jf;Po;Gr;ADD	$1204, R1, R8;Ax;Sj;CBZW	R8, a4;AuN;ADD	$45, R8, R9;Aw;AiP;TBZ	$1, R9, a1;MOVD	$610, R8;Cs;a1:;Zm;Ax;Sj;Cs;a2:;SBFX	$5, R8, $1, R9;MOVD	$610, R10;AND	R10, R9, R8;a3:;CMPW	R8, R3;Oj;a4:;ADD	$1156, R1, R8;Ax;Sk;Vk;Ig;ADD	R2<<5, R10, R10;AlQ;Jz;Aee;Bt;ADD	$156, R11, R13;Ck;Ql;Ahf;Bg;MOVW	(R5)(R10), R14;Vb;Wt;Th;MOVW	R13, (R5)(R10);a5:;ADD	$4, R9, R9;Aw;Gh;CBZW	R9, a8;Alw;AqX;Aln;Agw;ADD	$160, R11, R10;Bg;SUB	$12, R6, R11;SUB	$8, R6, R13;SUB	$3, R6, R14;SUB	$1, R6, R15;SUB	$4, R6, R16;Ig;Adv;Ao;AqT;Br;AcG;Ck;AjQ;Cq;AqB;Df;MOVD	R15, 96(RSP);Dr;MOVD	R16, 88(RSP);By;Be;MOVD	ZR, R17;Dw;a6:;Fl;a7:;Iw;Ap;Dl;Bw;Ab;a8:;Cg;Cv;a9:;ADD	$32, R17, R17;AqH;aa:;MOVW	R17, 60(RSP);MOVW	R0, 64(RSP);Ba;TBZ	$63, R4, ab;MOVD	R5, 144(RSP);Dl;Bc;Af;Ad;Ae;Se;An;Bf;ApY;Ado;Qc;ApW;Abi;Yn;Ae4;Af8;Ajg;ApN;MOVD	96(RSP), R15;MOVD	88(RSP), R16;Asp;Cc;MOVW	64(RSP), R0;ab:;CMPW	R0, R2;BEQ	aq;MOVW	(R5)(R8), R19;Hl;AkN;ADD	R19, R17, R20;ADD	$28, R20, R21;Jg;MOVW	(R5)(R21), R21;CBNZW	R21, aq;Hm;ArY;ADD	$4, R20, R20;Hm;ArY;CMPW	R12, R20;BLO	aq;ADD	R0<<5, R19, R19;MOVWU	R19, R20;ArY;ADD	$152, R20, R21;Jg;ADD	$28, R19, R22;Iy;MOVW	(R5)(R22), R22;MOVW	(R5)(R21), R21;Aob;BEQ	ac;MOVWU	R20, R23;MOVHU	(R5)(R23), R23;CBNZW	R23, ad;ADD	$20, R20, R23;Pn;AfW;CBNZW	R23, ad;ac:;ADD	$500, R21, R21;ad:;ADD	$156, R20, R23;Pn;ADD	$8, R19, R19;Hl;ADD	$100, R21, R24;CSEL	EQ, R24, R21, R21;MOVW	R21, (R5)(R7);MOVW	(R5)(R23), R21;MOVW	(R5)(R19), R23;CMPW	R21, R23;BHI	ae;Aob;Dq;ae:;MOVW	R21, (R5)(R19);Aob;MOVD	R21, R23;af:;SUB	R23, R21, R19;MOVW	R19, (R5)(R11);ADD	$160, R20, R19;Hl;AkN;MOVW	R19, (R5)(R13);Mt;Apk;Hb;ag:;MOVWU	R20, R19;MOVHU	(R5)(R19), R19;CMPW	$0, R19;CSET	EQ, R19;ah:;MOVH	ZR, (R5)(R14);MOVB	R19, (R5)(R16);MOVB	ZR, (R5)(R15);MOVBU	(R5)(R16), R19;CBNZW	R19, aq;MOVW	(R5)(R7), R19;CMPW	R19, R3;BLO	aq;BHI	ai;MOVW	(R5)(R13), R19;CMPW	R10, R19;BLE	aq;Fk;ai:;MOVW	(R5)(R11), R20;ADD	$1, R20, R20;SUB	R19, R3, R19;MULW	R19, R20, R19;CMPW	$1800, R19;BHI	as;aj:;MOVW	(R5)(R8), R19;MOVW	64(R1), R20;SUB	$16, R20, R21;MOVW	R21, 64(R1);Hl;AkN;ADD	R0<<5, R19, R22;ADD	$28, R22, R23;Pn;AfW;CBZW	R23, ak;Ac0;Px;ak:;ADD	R2<<5, R19, R19;ADD	$28, R19, R23;Pn;AfW;CBZW	R23, al;Ac0;Px;al:;MOVWU	R22, R23;AfW;MOVWU	R23, R24;MOVHU	(R5)(R24), R24;MOVWU	R19, R25;MOVW	(R5)(R25), R25;MOVWU	R25, R26;MOVHU	(R5)(R26), R26;CMPW	R24, R26;BEQ	am;Ac0;Px;am:;ADD	$4, R23, R24;Aby;MOVW	(R5)(R24), R24;ADD	$4, R25, R26;MOVWU	R26, R26;MOVW	(R5)(R26), R26;CMPW	R24, R26;BEQ	an;Ac0;Px;an:;ADD	$152, R23, R23;Pn;AfW;ADD	$152, R25, R24;Aby;MOVW	(R5)(R24), R24;Aii;BEQ	ao;Ac0;Px;ao:;MOVW	R20, 68(RSP);ADD	$12, R22, R3;Bj;Xg;SUB	$8, R20, R6;Ak;MOVD	R3, (R5)(R6);ADD	$12, R19, R3;Bj;Xg;MOVWU	R21, R6;MOVD	R3, (R5)(R6);En;AqL;SUB	$8, R20, R3;Dl;Cd;MOVD	R21, R2;Ai;Am;CALL ·Fn213(SB);Bv;Bk;Xl;Kk;Cd;An;Bf;Ado;Qc;ApW;Abi;Yn;Ae4;Af8;Ajg;ApN;MOVD	96(RSP), R15;MOVD	88(RSP), R16;Asp;MOVW	68(RSP), R20;MOVD	R0, R19;MOVW	64(RSP), R0;ap:;MOVW	R20, 64(R1);CBNZW	R19, ar;aq:;ADD	$1, R0, R19;CMPW	R19, R9;Hw;Dl;Da;ar:;Dl;Cu;as:;Dl;Cu

TEXT ·Fn352(SB), $16-20
Ah;Ag;Aj;Av;Bz;CMPW	$1, R1;BGT	a0;AbT;Ge;Ah8;Ks;MOVD	·_consts+248(SB), R1;Anx;Ar;AfL;Ay;Ab;a0:;CMPW	$2, R1;Lu;Ah8;Ks;MOVD	·_consts+264(SB), R1;Anx;Ar;AfL;Ay;Ab;a1:;CMPW	$3, R1;Gx;Ah8;Ks;MOVD	·_consts+256(SB), R1;Anx;Ar;MOVW	(R3)(R1), R2;a2:;Cj;Ay;Ab;a3:;CMPW	$4, R1;Gw;a4:;Be;Ay;Ab;a5:;AeZ;Ay;Ab

TEXT ·Fn355(SB), $16-12
Ah;Ag;MOVD	$22107280, R0;Ew;Ab

TEXT ·Fn357(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn359(SB), $16-12
Ah;Ag;Be;Ew;Ab

TEXT ·Fn360(SB), $16-12
Ah;Ag;Aj;Ab

TEXT ·Fn361(SB), $16-20
Ah;Ag;Aj;Av;Be;Ay;Ab

TEXT ·Fn362(SB), $16-20
Ah;Ag;Aj;Av;Bx;Ab

TEXT ·Fn364(SB), $112-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Kr;Bo;Gu;Qf;Bb;Gm;Bn;a1:;Bs;Di;Bp;Aa;Bo;Cl;Ac;Ds;Er;a2:;Bl;Zk;Hj;Cd;Af;Ad;Ae;Ac;Ds;Gl;Er;Cb;Aa;a3:;AkP;CBNZW	R2, a4;Bi;Ch;a4:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Xl;Kk;Gz;Jm;Aq;Ac;Cz;Uu;Ds;Er;a5:;CBZW	R2, a6;Aja;Cv;a6:;Ev;Aja;SUB	R8, R7, R9;CMPW	$2, R9;Ok;a7:;Ac7;Bl;Az;Jn;Ly;BHS	au;Zw;Bu;He;Ep;Gv;JMP	at;a8:;CMPW	$60, R7;Hw;Kr;Bb;Gm;MOVD	$-4, R2;Px;a9:;CMPW	$45, R7;Jl;Kr;Bb;Gm;MOVD	$-3, R2;Fj;aa:;Az;Be;Ay;Ab;ab:;Ac;Er;Lh;Ey;Cz;Ds;ac:;Mo;Bl;TBZ	$63, R3, ad;Hj;Cd;Af;Ad;Ae;Ac;Lm;Ds;Gl;Er;Cb;Aa;ad:;Ev;AvT;Aen;Ax;AiH;Pv;Jl;Ac7;Bl;Az;Jn;Ly;Aac;Zw;Bu;He;Ep;BNE	am;Bs;Bi;Bp;Aa;Bz;Bh;Abh;Lp;CBNZW	R5, ab;Dq;ae:;Bs;Bq;Bi;Bp;Aa;Bz;Bh;af:;Oa;TBZ	$63, R1, ag;Uo;Af;Ad;Ae;Ju;By;Aa;ag:;Gg;Et;Ai9;SUB	R6, R5, R7;CMPW	$2, R7;BLO	ah;CBZW	R5, ah;Ah5;Wa;Gt;ADD	$8, R5, R7;Ao;AfN;Aud;Sd;Avs;Tp;BHS	al;AnA;Bu;Hd;Ei;Vz;Or;ah:;Hk;ADD	$4, R4, R5;Al;MOVD	$3, R6;AfH;AgR;Al;Ga;AdV;Cm;Hy;Gk;We;Ij;Bu;Ux;Ei;Pt;Cx;Bc;Cw;Cr;Ay;Ab;ai:;Aq;Au;At;aj:;As;ak:;Aq;Au;At;al:;As;am:;Aq;Bq;Au;At;an:;As;ao:;Ac;Er;Lh;Ey;Cz;Ds;ap:;Abo;Bl;TBZ	$63, R3, aq;Hj;Cd;Af;Ad;Ae;Ac;Adi;Ds;Gl;Er;Cb;Aa;aq:;Ev;AvU;Aen;Ax;AiH;Pv;Jl;Ac7;Bl;Az;Jn;Ly;Aae;Zw;Bu;He;Ep;Aah;Bs;Bi;Bp;Aa;Bz;Bh;Nt;Lp;CBNZW	R5, ao;Dq;ar:;Aq;Bq;Au;At;as:;As;at:;Aq;Bq;Au;At;au:;As;Ct

TEXT ·Fn365(SB), $96-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Us;Ac5;Aer;Eo;Bn;a1:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Fw;El;a2:;Aet;Lq;Ak;Nj;JMP	au;a3:;Gn;Aom;Hu;Cg;Dn;a4:;Lq;Ak;No;Bl;Az;Jn;Gy;Aae;Ex;Bu;Jx;Ec;Aah;Nj;Bs;Bi;Bp;Aa;Bz;Xn;Et;Dk;Aol;Og;Ah9;Ik;Ac;Hn;Al;Ga;Lo;Cm;Hy;Gk;Aad;Ij;Bu;Nm;Ep;Rn;Cx;Cw;Aa;Dx;Ac;AbJ;Bj;Bh;AiX;Arl;Uj;AfK;An8;Hq;Cu;a5:;En;Az;Ib;Lh;Ai;Am;Im;Bv;Bk;AjD;Kk;Gz;Acd;Aq;Ac;Uj;a6:;CBNZW	R5, aj;Dw;a7:;Cg;Me;Dn;a8:;Cg;Me;a9:;Az;Dl;Ay;Ab;aa:;AfK;SUB	$41, R5, R6;Wr;BGT	ab;CBZW	R6, ac;Ab3;BGT	af;Fs;ab:;CMPW	$3, R6;Lv;ac:;Cg;Cz;Dn;ad:;CMPW	$4, R6;BEQ	af;CMPW	$5, R6;Lw;Jr;Aa4;Ba;Ap;Ty;Lx;Rl;Eh;Dg;He;Dz;Mt;Bs;Bi;Bp;Bk;MOVD	32(R3), R3;Xn;Pd;SUB	$48, R3, R3;CMPW	$10, R3;Aav;Ay;Ab;ae:;CMPW	$58, R5;Ku;Cg;Cz;Dn;af:;Fl;Cz;Dn;ag:;Ca;Bq;Au;At;ah:;As;ai:;Ac;Ee;Fw;aj:;Ba;Au0;AqK;Bc;Af;Ad;Ae;Ac;Afd;Uj;Cc;Aa;ak:;Jr;Ac4;Ba;Ap;Os;Ab2;BHS	ao;AnG;Dg;Akh;Mu;Aag;Bs;Bi;Bp;Aa;Bz;Bh;El;Aa5;CBNZW	R2, al;Eo;Mz;al:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;El;am:;AhH;Ac;Ee;Fw;Dw;an:;Ca;Dm;Au;At;ao:;As;ap:;Aq;Bq;Au;At;aq:;As;ar:;Aq;Bc;Au;At;as:;As;at:;Ac;Mc;Ee;Cz;Jv;au:;Bl;TBZ	$63, R3, av;Gm;Cd;Af;Ad;Ae;Ac;Ds;El;Mc;Cb;Aa;av:;No;Bl;Az;Jn;Gy;BHS	az;Ex;Bu;Jx;Ec;BNE	ay;Bs;Di;Bp;Aa;Bz;Bh;El;Aa5;CBNZW	R2, aw;Eo;JMP	ax;aw:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;El;ax:;CBNZW	R6, at;Ac;Ir;Iq;Fo;Cs;ay:;Aq;Bc;Au;At;az:;As;Ct

TEXT ·Fn366(SB), $16-12
Ah;Ag;MOVD	$23511332, R0;Ew;Ab

TEXT ·Fn369(SB), $16-12
Ah;Ag;Be;Ew;Ab

TEXT ·Fn37(SB), $128-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Lq;Ak;Ev;Kg;Sa;Rc;Ao;Uw;Je;MOVD	$12, R9;Ch;a1:;Vs;Ak;Ml;Wn;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a2:;AbU;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a3:;Ap;Ab;a4:;ADD	$28, R9, R9;a5:;AdL;Abr;Ba;AuZ;Oy;Bc;Af;Ad;Ae;Ac;Id;Nc;Nf;Qq;Ve;Cc;Aa;a6:;MOVW	(R5)(R7), R10;ADD	R10, R9, R10;Adw;Aed;Br;Yh;CBZW	R12, a7;AjO;SUB	$8, R12, R6;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;SUB	R5, R12, R1;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;MOVW	84(RSP), R4;ADD	$8, R4, R6;Ak;Io;Jt;MOVW	ZR, (R5)(R8);AcY;Ac;Nc;Qq;Ve;AjY;Nk;Nf;a7:;Auu;Br;Yh;CBZW	R12, a8;AjO;SUB	$8, R12, R6;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;SUB	R5, R12, R1;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;MOVW	84(RSP), R4;Ad2;Bb;Dk;Ne;AdO;Aq9;Ac;Nf;Qq;Ve;Hc;Nc;a8:;Kq;Ar0;AoA;Rh;Cn

TEXT ·Fn370(SB), $16-12
Ah;Ag;Aj;Ab

TEXT ·Fn371(SB), $16-20
Ah;Ag;Aj;Av;Be;Ay;Ab

TEXT ·Fn372(SB), $16-20
Ah;Ag;Aj;Av;Bx;Ab

TEXT ·Fn374(SB), $112-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Kr;Bo;Gu;Qf;Bb;Gm;Bn;a1:;Bs;Di;Bp;Aa;Bo;Cl;Ac;Ds;Er;a2:;Bl;Zk;Hj;Cd;Af;Ad;Ae;Ac;Ds;Gl;Er;Cb;Aa;a3:;AkP;CBNZW	R2, a4;Bi;Ch;a4:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Xl;Kk;Gz;Jm;Aq;Ac;Cz;Uu;Ds;Er;a5:;CBZW	R2, a6;Aja;Cv;a6:;Ev;Aja;SUB	R8, R7, R9;CMPW	$2, R9;Ok;a7:;Ac7;Bl;Az;Jn;Ly;BHS	au;Zw;Bu;He;Ep;Gv;JMP	at;a8:;CMPW	$60, R7;Hw;Kr;Bb;Gm;MOVD	$-4, R2;Px;a9:;CMPW	$45, R7;Jl;Kr;Bb;Gm;MOVD	$-3, R2;Fj;aa:;Az;Be;Ay;Ab;ab:;Ac;Er;Lh;Ey;Cz;Ds;ac:;Mo;Bl;TBZ	$63, R3, ad;Hj;Cd;Af;Ad;Ae;Ac;Lm;Ds;Gl;Er;Cb;Aa;ad:;Ev;AvT;Aen;Ax;AiH;Pv;Jl;Ac7;Bl;Az;Jn;Ly;Aac;Zw;Bu;He;Ep;BNE	am;Bs;Bi;Bp;Aa;Bz;Bh;Abh;Lp;CBNZW	R5, ab;Dq;ae:;Bs;Bq;Bi;Bp;Aa;Bz;Bh;af:;Oa;TBZ	$63, R1, ag;Uo;Af;Ad;Ae;Ju;By;Aa;ag:;Gg;Et;Ai9;SUB	R6, R5, R7;CMPW	$2, R7;BLO	ah;CBZW	R5, ah;Ah5;Wa;Gt;ADD	$8, R5, R7;Ao;AfN;Aud;Sd;Avs;Tp;BHS	al;AnA;Bu;Hd;Ei;Vz;Or;ah:;Hk;ADD	$4, R4, R5;Al;MOVD	$3, R6;AfH;AgR;Al;Ga;AdV;Cm;Hy;Gk;We;Ij;Bu;Ux;Ei;Pt;Cx;Bc;Cw;Cr;Ay;Ab;ai:;Aq;Au;At;aj:;As;ak:;Aq;Au;At;al:;As;am:;Aq;Bq;Au;At;an:;As;ao:;Ac;Er;Lh;Ey;Cz;Ds;ap:;Abo;Bl;TBZ	$63, R3, aq;Hj;Cd;Af;Ad;Ae;Ac;Adi;Ds;Gl;Er;Cb;Aa;aq:;Ev;AvU;Aen;Ax;AiH;Pv;Jl;Ac7;Bl;Az;Jn;Ly;Aae;Zw;Bu;He;Ep;Aah;Bs;Bi;Bp;Aa;Bz;Bh;Nt;Lp;CBNZW	R5, ao;Dq;ar:;Aq;Bq;Au;At;as:;As;at:;Aq;Bq;Au;At;au:;As;Ct

TEXT ·Fn375(SB), $96-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Us;Ac5;Aer;Eo;Bn;a1:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Fw;El;a2:;Aet;Lq;Ak;Nj;JMP	au;a3:;Gn;Aom;Hu;Cg;Dn;a4:;Lq;Ak;No;Bl;Az;Jn;Gy;Aae;Ex;Bu;Jx;Ec;Aah;Nj;Bs;Bi;Bp;Aa;Bz;Xn;Et;Dk;Aol;Og;Ah9;Ik;Ac;Hn;Al;Ga;Lo;Cm;Hy;Gk;Aad;Ij;Bu;Nm;Ep;Rn;Cx;Cw;Aa;Dx;Ac;AbJ;Bj;Bh;AiX;Arl;Uj;AfK;An8;Hq;Cu;a5:;En;Az;Ib;Lh;Ai;Am;Im;Bv;Bk;AjD;Kk;Gz;Acd;Aq;Ac;Uj;a6:;CBNZW	R5, aj;Dw;a7:;Cg;Me;Dn;a8:;Cg;Me;a9:;Az;Dl;Ay;Ab;aa:;AfK;SUB	$41, R5, R6;Wr;BGT	ab;CBZW	R6, ac;Ab3;BGT	af;Fs;ab:;CMPW	$3, R6;Lv;ac:;Cg;Cz;Dn;ad:;CMPW	$4, R6;BEQ	af;CMPW	$5, R6;Lw;Jr;Aa4;Ba;Ap;Ty;Lx;Rl;Eh;Dg;He;Dz;Mt;Bs;Bi;Bp;Bk;MOVD	32(R3), R3;Xn;Pd;SUB	$48, R3, R3;CMPW	$10, R3;Aav;Ay;Ab;ae:;CMPW	$58, R5;Ku;Cg;Cz;Dn;af:;Fl;Cz;Dn;ag:;Ca;Bq;Au;At;ah:;As;ai:;Ac;Ee;Fw;aj:;Ba;Au0;AqK;Bc;Af;Ad;Ae;Ac;Afd;Uj;Cc;Aa;ak:;Jr;Ac4;Ba;Ap;Os;Ab2;BHS	ao;AnG;Dg;Akh;Mu;Aag;Bs;Bi;Bp;Aa;Bz;Bh;El;Aa5;CBNZW	R2, al;Eo;Mz;al:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;El;am:;AhH;Ac;Ee;Fw;Dw;an:;Ca;Dm;Au;At;ao:;As;ap:;Aq;Bq;Au;At;aq:;As;ar:;Aq;Bc;Au;At;as:;As;at:;Ac;Mc;Ee;Cz;Jv;au:;Bl;TBZ	$63, R3, av;Gm;Cd;Af;Ad;Ae;Ac;Ds;El;Mc;Cb;Aa;av:;No;Bl;Az;Jn;Gy;BHS	az;Ex;Bu;Jx;Ec;BNE	ay;Bs;Di;Bp;Aa;Bz;Bh;El;Aa5;CBNZW	R2, aw;Eo;JMP	ax;aw:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;El;ax:;CBNZW	R6, at;Ac;Ir;Iq;Fo;Cs;ay:;Aq;Bc;Au;At;az:;As;Ct

TEXT ·Fn376(SB), $16-12
Ah;Ag;MOVD	$24888804, R0;Ew;Ab

TEXT ·Fn377(SB), $128-20
Ah;Ag;Aj;Av;Cl;Dv;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;AmC;Oe;Vq;Rf;Xk;Bb;Afm;Al;Hj;Ak;Qf;Ao;Xx;Bn;a1:;Bs;Ac;Bi;Bp;Aa;Xk;Cl;Ac;Hg;Gl;Er;Ry;Di;a2:;Mo;Bl;Zk;MOVD	R8, 112(RSP);Cd;Af;Ad;Ae;Ac;Lm;Hg;Gl;Er;Ry;Aji;Cb;Aa;a3:;MOVW	(R8)(R4), R8;Bl;Az;AoL;CMP	R9, R8;Rk;ADD	R8<<4, R3, R3;Bu;MOVD	Ty3(SB), R8;Tp;Lw;Cx;Cw;Ce;Do;Eq;Abh;MOVHU	R5, R5;CBNZW	R5, a4;Gl;Arp;Er;Aa6;Ba;Lg;LDP	40(R2), (R4, R7);Oo;Kt;Gd;Bu;Ux;Ei;Jd;Ali;Bs;Cj;Ac;Bp;Aa;Kj;Qo;CBZW	R1, a6;Bz;Ds;Pd;SUB	$1, R2, R5;Cm;Hy;Gk;Ol;Ij;Bu;Hd;Ei;Gv;Dw;a4:;Mv;Gw;Cj;Cg;Ir;Cv;a5:;Ac;Oe;Al;Arp;Hn;Al;Ga;Ba;Lg;Avu;Ep;Mr;Gd;Tx;MOVD	Ty1(SB), R3;Aew;Ke;Bs;Cj;Bp;Ce;Ho;Cj;Ee;a6:;Fl;a7:;Dp;Dl;Ay;Ab;a8:;Cd;Au;At;a9:;As;aa:;Aq;Au;At;ab:;As;ac:;Aq;Au;At;ad:;As;ae:;Aq;Fy;Au;At;af:;As;Ct

TEXT ·Fn378(SB), $96-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;AdU;Dp;MOVD	$56, R1;Ai;Dd;Kx;Bv;Ce;Ho;Ro;Ali;Ip;Gm;Cy;Bi;Cp;a1:;Be;a2:;Ys;Aug;Lg;By;Iv;Cj;Bi;Ai;Am;Bm;CALL Fn379(SB);Abf;Ew;Ab;a3:;ADD	R0, R2, R6;Ak;Wz;Zl;Fw;a4:;SUB	$1, R3, R5;Ama;Mo;Dl;Bq;Af;Ad;Ae;Se;Lm;Ds;Ea;Asw;a5:;CMPW	$56, R2;Gx;Lf;Fw;Bn

TEXT ·Fn38(SB), $16-12
Ah;Ag;MOVD	$2268400, R0;Ew;Ab

TEXT ·Fn380(SB), $80-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;AmE;Ak;Ev;Kg;Nj;AuA;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;AuJ;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Hk;ADD	$32, R4, R6;Ak;Io;AtC;Mc;AcY;Bc;Nk;a1:;Vq;Ak;Ml;Wn;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a2:;AbU;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a3:;Ap;Ab

TEXT ·Fn382(SB), $80-20
Ah;Ag;Aj;Av;Bx;Bh;De;Ed;Db;Ef;Fi;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Ba;Ap;Ai;Am;Bm;CALL Fn379(SB);Ab

TEXT ·Fn384(SB), $96-20
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Nz;Gn;CMPW	$33, R6;Jj;AND	$-33, R6, R7;SUB	$65, R7, R7;CMPW	$26, R7;Wg;CMPW	$45, R6;Gv;SUB	$48, R6, R7;Aap;Wb;a1:;Us;Fz;Da;a2:;Iq;Cb;Cr;Cp;a3:;ADD	$44, R1, R5;Al;MOVD	$33, R6;Pm;Aef;Al;Aru;Ta;Arm;Vt;Al;Ll;Bl;Az;AeN;Dz;Oj;Ex;Bu;Hd;Ei;Kd;Bs;Cy;Bi;Bp;Bk;Kk;Cr;a4:;Hi;Ay;Ab;a5:;Aq;Au;At;a6:;As;a7:;Ac;An;Li;Iq;El;Qh;Akb;a8:;AlA;Bl;TBZ	$63, R3, a9;Sq;Gm;Cd;Af;Ad;Ae;Ac;An;Ds;El;Ym;Ast;Cb;Aa;a9:;ADD	$44, R1, R8;Ax;MOVW	R6, (R4)(R8);ADD	$42, R1, R6;Ak;MOVHU	(R4)(R6), R8;Kq;MOVH	R8, (R4)(R6);Zq;Ak;No;Bl;Az;Aax;Mu;Rk;Ex;Bu;Jx;Ec;Lw;Bs;Cy;Bi;Bp;Aa;Bz;Xn;Et;AnM;Auq;Io;Yk;Kq;Aog;Jk;Ac;An;Li;Iq;El;Qh;Akb;Da;aa:;Aok;Kf;Ac;An;Li;Iq;El;Qh;Akb;Da;ab:;Al1;Ah6;BLO	a7;MOVHU	R8, R4;CMPW	$0, R4;Ais;CBNZW	R4, ac;Cb;It;Nk;Cp;ac:;CMPW	$33, R5;BEQ	ad;Cb;It;Nk;Cp;ad:;Ac;An;Iq;Qh;Cs;ae:;Aq;Bc;Au;At;af:;As;Ct

TEXT ·Fn385(SB), $80-20
Ah;Ag;Aj;Av;Cl;Dv;Ed;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Nz;Eu;AnM;Auq;Aog;Ms;Aok;Pq;Al1;Ah6;Ms;SUB	$35, R5, R6;CMPW	$29, R6;Pr;Alx;Kh;AiG;MOVD	$897587707, R7;TSTW	R7, R6;Jc;a1:;CMPW	$126, R5;Pq;CMPW	$95, R5;Gx;a2:;ADD	$44, R1, R6;Ak;MOVW	R5, (R4)(R6);Aef;Al;Aru;Ta;Arm;Vt;Al;Ll;Bl;Az;AeN;Dz;Oi;Ex;Bu;Hd;Ei;Ge;Bs;Cy;Bi;Bp;Cr;Ay;Ab;a3:;Bl;Az;Ai;Am;CALL Fn406(SB);Bv;Ay;Ab;a4:;Aq;Au;At;a5:;As;Ct

TEXT ·Fn386(SB), $80-20
Ah;Ag;Aj;Av;Cl;Dv;Ed;Db;Ef;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Nz;Eu;AnM;Auq;Aog;Wh;Aok;Jj;Al1;Ah6;Wh;SUB	$33, R5, R6;CMPW	$31, R6;Pr;Alx;Kh;AiG;MOVD	$-704614419, R8;TSTW	R6, R8;Gx;a1:;SUB	$91, R5, R6;CMPW	$4, R6;Wb;Alx;Kh;AiG;MOVD	$21, R7;TSTW	R6, R7;Gx;a2:;CMPW	$126, R5;Ge;a3:;ADD	$44, R1, R6;Ak;MOVW	R5, (R4)(R6);Aef;Al;Aru;Ta;Arm;Vt;Al;Ll;Bl;Az;AeN;Dz;Oj;Ex;Bu;Hd;Ei;Kd;Bs;Cy;Bi;Bp;Cr;Ay;Ab;a4:;Bl;Az;Ai;Am;CALL Fn406(SB);Bv;Ay;Ab;a5:;Aq;Au;At;a6:;As;Ct

TEXT ·Fn388(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Ev;Aun;Aap;CSET	EQ, R9;MOVD	$1114080, R10;CMPW	R10, R8;CSET	LO, R8;ORR	R9, R8, R8;CBZW	R8, a6;CMPW	$34, R7;Vy;CMPW	$92, R7;Vy;Sa;Gs;AdK;ADD	$42, R1, R9;Aw;AaZ;MOVHU	(R5)(R9), R10;CBZW	R10, a1;MOVD	R7, R11;Cs;a1:;En;Az;Ai;Am;CALL ·Fn405(SB);Bv;Bk;Ci;Co;Fc;MOVHU	(R4)(R6), R7;CBZW	R0, a2;Vh;ADD	$38, R6, R8;Ax;Ako;Am0;Ao;MOVHU	(R4)(R7), R7;AmP;Ax;Ako;Ek;AbD;Ao;Sh;Dh;Km;AiE;Gy;BHS	ai;Vu;Ww;If;Aex;BNE	ah;Aft;Cx;Aq;Cw;Ce;Do;Hg;Du;Gt;Zc;ADD	$44, R5, R5;Al;Acy;Atd;ArI;CMPW	$45, R4;MOVD	$8, R4;MOVD	$9, R5;CSEL	EQ, R4, R5, R4;Ch;a2:;AcP;Rt;AkJ;Aq;Ac;An;Bf;Nl;Ka;AaN;Ak8;MOVD	R5, R12;Is;MOVD	R12, R4;a3:;ADD	$44, R1, R12;Bt;MOVW	R7, (R5)(R12);ADD	$1, R10, R7;MOVH	R7, (R5)(R9);Zr;Ao;Mm;Ba;Ap;Wx;Aam;Wd;Eh;Dg;He;Dz;Ku;Aqv;Xx;Bs;Cy;Bi;Bp;Aa;Bz;Hg;Et;AgJ;Io;Aib;Ait;AiW;Aiq;Aaw;ORR	R8, R6, R6;CBNZW	R6, a9;a4:;Hk;AbL;Al;Fa;ADD	$36, R4, R6;Ak;AdF;Ek;Hn;Al;Ga;SUB	$1, R7, R5;Cm;AiC;Oo;Ok;Ij;Bu;Nm;Ep;Il;Sa;Cx;Cw;Ce;Do;Hg;Du;Gt;Al;Acy;AdB;AdP;a5:;Ek;Ii;Ar;Ark;Cj;Ka;Nk;Em;a6:;Ap;CMPW	$92, R7;CSET	NE, R1;CMPW	$34, R7;CSET	NE, R2;AND	R2, R1, R1;AND	R8, R1, R0;Bw;Ab;a7:;Aq;Bq;Au;At;a8:;As;a9:;Auh;TBZ	$63, R1, aa;Un;Qv;Af;Ad;Ae;Ru;Hg;Nt;By;Aa;aa:;CMPW	$34, R5;BEQ	ac;CMPW	$92, R5;Zx;Er;AdF;Gl;Art;Kp;Akn;Ry;AfN;SUB	$1, R1, R8;AaX;Avt;Aan;Lt;ADD	R3<<4, R8, R3;Bu;Hd;Ei;Lv;Bs;Ek;Bi;Bp;Aa;Bz;Hg;Et;AgJ;Io;Aib;Ait;AiW;Aiq;Aaw;ORR	R8, R6, R6;CBNZW	R6, a9;Cp;ab:;Xp;Cp;ac:;Xp;Cp;ad:;Aq;Au;At;ae:;As;af:;Ca;Bq;Au;At;ag:;As;ah:;Bc;Au;At;ai:;As;Ct

TEXT ·Fn389(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Ev;Aun;CMPW	$39, R7;CSET	NE, R9;Aap;CSET	EQ, R10;MOVD	$1114080, R11;CMPW	R11, R8;CSET	LO, R8;ORR	R10, R8, R8;AND	R8, R9, R8;CBZW	R8, a7;Sa;AdL;ADD	$42, R1, R9;Aw;AaZ;MOVHU	(R5)(R9), R10;An4;En;Az;Ai;Am;CALL ·Fn405(SB);Bv;Bk;Ci;Co;Fc;MOVHU	(R4)(R6), R7;Ro;Vh;ADD	$38, R6, R8;Ax;Ako;Am0;Ao;MOVHU	(R4)(R7), R7;AmP;Ax;Ako;Ek;AbD;Ao;Sh;Dh;Km;AiE;Gy;Rk;Vu;Ww;If;Aex;Lw;Aft;Cx;Aq;Cw;Ce;Do;Hg;Du;Gt;Zc;ADD	$44, R5, R5;Al;Acy;Atd;ArI;CMPW	$45, R4;MOVD	$8, R4;MOVD	$9, R5;CSEL	EQ, R4, R5, R4;Cu;a1:;AcP;Rt;AkJ;Aq;Ac;An;Bf;Nl;Qq;AaN;MOVD	R5, R11;Is;MOVD	R11, R4;a2:;ADD	$44, R1, R11;Br;MOVW	R7, (R5)(R11);ADD	$1, R10, R7;MOVH	R7, (R5)(R9);Zr;Ao;Mm;Ba;Ap;Wx;Aam;Kt;Eh;Dg;He;Dz;Jd;AjO;Xx;Bs;Cy;Bi;Bp;Aa;Bz;Hg;Et;Dk;CMPW	$39, R5;Gw;SUB	$32, R5, R7;Aib;Ait;AiW;Aau;Aiv;ORR	R8, R7, R7;CBZW	R7, a5;a3:;Zg;Al9;Qv;Un;Af;Ad;Ae;Ru;Hg;Nt;By;Aa;a4:;Er;AdF;Gl;Art;Kp;Akn;Ry;AfN;SUB	$1, R1, R8;AaX;Avt;Aan;Ol;ADD	R3<<4, R8, R3;Bu;Hd;Ei;Jl;Bs;Ek;Bi;Bp;Aa;Bz;Hg;Et;Dk;CMPW	$39, R5;Gw;SUB	$32, R5, R7;Aib;Ait;AiW;Aau;Aiv;ORR	R8, R7, R7;AhJ;a5:;Hk;AbL;Al;Fa;Aeb;Ao;Agm;Ek;Hn;Al;Ga;Lo;Cm;Hy;Gk;Mr;Ij;Bu;Nm;Ep;Ke;Sc;Cx;Cw;Ce;Do;Hg;Du;Gt;Al;Acy;AdB;AdP;a6:;Ek;Ii;Ar;Ark;Cj;Qq;Nk;a7:;Ap;AaY;Bw;Ab;a8:;Aq;Bq;Au;At;a9:;As;aa:;Aq;Au;At;ab:;As;ac:;Ca;Bq;Au;At;ad:;As;ae:;Bc;Au;At;af:;As;Ct

TEXT ·Fn390(SB), $112-16
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Am4;Aef;Zq;Ld;Vj;Afu;Bb;Gm;Al;Us;Ak;Nj;Bn;a1:;Bs;Cy;Bi;Bp;Aa;Ld;Cl;Ac;An;Ds;El;Mc;Jt;a2:;Bl;Zk;Uw;Cd;Af;Ad;Ae;Ac;An;Ds;El;Mc;Nf;Jt;Cb;Aa;a3:;Ar8;SUB	$65536, R9, R10;CMPW	$1048576, R10;Ks;Ai6;Aco;Xe;Cv;a4:;Ai6;SUB	R10, R9, R11;CMPW	$254, R11;Oi;Aco;Xe;Cv;a5:;SUB	$57344, R9, R11;Aco;Aid;Oj;Xe;Cv;a6:;SUB	$160, R9, R11;Xe;Aos;BLO	a7;CMPW	$133, R9;Ik;SUB	$33, R9, R11;CMPW	$93, R11;BHI	a9;a7:;SUB	$91, R9, R11;AhK;Aez;Og;AeA;Oh;SUB	$123, R9, R11;AhK;Aez;Og;AeA;Oh;CMPW	$44, R9;Oh;a8:;MOVW	R9, (R7)(R4);MOVHU	(R7)(R5), R9;Oc;MOVH	R9, (R7)(R5);MOVW	(R7)(R6), R7;Bl;Az;AoL;Ah2;Kt;Ahz;Bu;Aq1;Oo;Gv;Fj;a9:;Ahb;Bb;Ada;Zo;Al;MOVW	R4, (R7)(R5);ADD	$12, R2, R4;Bb;Ada;Bl;Az;Aax;Mu;Ol;Ex;Bu;If;Ec;Jl;Ni;Bs;Cy;Bp;Ce;Do;Eq;AlN;AbK;Al;MOVD	$105, R6;AfH;Fm;Fa;Vh;Ak;AdF;Lg;Ab;aa:;Aq;Bc;Au;At;ab:;As;ac:;Aq;Fx;Au;At;ad:;As;Ct

TEXT ·Fn391(SB), $112-16
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Am4;Aef;Zq;Ld;Vj;Afu;Bb;Gm;Al;Us;Ak;Nj;Bn;a1:;Bs;Cy;Bi;Bp;Aa;Ld;Cl;Ac;An;Ds;El;Mc;Jt;a2:;Bl;Zk;Uw;Cd;Af;Ad;Ae;Ac;An;Ds;El;Mc;Nf;Jt;Cb;Aa;a3:;Ar8;SUB	$65536, R9, R10;CMPW	$1048576, R10;Ks;Ai6;Aco;Xe;Cv;a4:;Ai6;SUB	R10, R9, R11;CMPW	$254, R11;Oi;Aco;Xe;Cv;a5:;SUB	$57344, R9, R11;Aco;Aid;Oj;Xe;Cv;a6:;SUB	$160, R9, R11;Xe;Aos;BLO	a7;CMPW	$133, R9;Ik;SUB	$33, R9, R11;CMPW	$93, R11;BHI	a9;a7:;SUB	$91, R9, R11;AhK;Aez;Og;AeA;Oh;SUB	$123, R9, R11;AhK;Aez;Og;AeA;Oh;CMPW	$44, R9;Oh;a8:;MOVW	R9, (R7)(R4);MOVHU	(R7)(R5), R9;Oc;MOVH	R9, (R7)(R5);MOVW	(R7)(R6), R7;Bl;Az;AoL;Ah2;Kt;Ahz;Bu;Aq1;Oo;Gv;Fj;a9:;Ahb;Bb;Ada;Zo;Al;MOVW	R4, (R7)(R5);ADD	$12, R2, R4;Bb;Ada;Bl;Az;Aax;Mu;Ol;Ex;Bu;If;Ec;Jl;Ni;Bs;Cy;Bp;Ce;Do;Eq;AlN;AbK;Al;MOVD	$109, R6;AfH;Fm;Fa;Vh;Ak;AdF;Lg;Ab;aa:;Aq;Bc;Au;At;ab:;As;ac:;Aq;Fx;Au;At;ad:;As;Ct

TEXT ·Fn393(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Ev;CMPW	$42, R7;Gv;Cg;Qd;Da;a1:;Ahd;Ao;MOVD	$42, R8;AdJ;ADD	$42, R1, R7;Ao;MOVHU	(R5)(R7), R8;Kq;Aro;Zr;Ao;Mm;Ba;Ap;Os;Ly;Rj;Eh;Dg;He;Dz;Kf;Nj;Bs;Cy;Bi;Bp;Aa;Bz;Rx;Du;SUB	$65536, R4, R5;Dk;CMPW	$1048576, R5;Ms;MOVD	$65280, R5;SUB	R5, R4, R5;Aof;Ms;SUB	$57344, R4, R5;MOVD	$7935, R7;Wv;Ms;SUB	$160, R4, R5;MOVD	$55136, R7;Wv;Ms;CMPW	$133, R4;Pq;SUB	$33, R4, R5;CMPW	$93, R5;Wi;Cg;Da;a2:;SUB	$91, R4, R5;CBZW	R5, a3;Mv;Ik;AeC;Ge;a3:;Cg;Da;a4:;SUB	$123, R4, R5;CBZW	R5, a5;Mv;Ik;AeC;Hv;a5:;Cg;Da;a6:;CMPW	$44, R4;Il;Cg;Da;a7:;Hk;AbL;Al;Fa;Aeb;Ao;Agm;Ek;Hn;Al;Ga;Lo;Cm;Hy;Gk;Jk;Ij;Bu;Nm;Ep;Hw;MOVD	R7, 64(RSP);Cx;Cw;Ce;Do;AgB;AmY;Bb;Gt;Al;Ap4;Abv;MOVH	R7, (R3)(R4);Rx;Du;AdB;Cj;Fl;a8:;Dy;Dl;Bw;Ab;a9:;Aq;Bq;Au;At;aa:;As;ab:;Ca;Bq;Au;At;ac:;As;Ct

TEXT ·Fn394(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Ev;CMPW	$38, R7;Gv;Cg;Qd;Da;a1:;Ahd;Ao;MOVD	$38, R8;AdJ;ADD	$42, R1, R7;Ao;MOVHU	(R5)(R7), R8;Kq;Aro;Zr;Ao;Mm;Ba;Ap;Os;Ly;Rj;Eh;Dg;He;Dz;Kf;Nj;Bs;Cy;Bi;Bp;Aa;Bz;Rx;Du;SUB	$65536, R4, R5;Dk;CMPW	$1048576, R5;Ms;MOVD	$65280, R5;SUB	R5, R4, R5;Aof;Ms;SUB	$57344, R4, R5;MOVD	$7935, R7;Wv;Ms;SUB	$160, R4, R5;MOVD	$55136, R7;Wv;Ms;CMPW	$133, R4;Pq;SUB	$33, R4, R5;CMPW	$93, R5;Wi;Cg;Da;a2:;SUB	$91, R4, R5;CBZW	R5, a3;Mv;Ik;AeC;Ge;a3:;Cg;Da;a4:;SUB	$123, R4, R5;CBZW	R5, a5;Mv;Ik;AeC;Hv;a5:;Cg;Da;a6:;CMPW	$44, R4;Il;Cg;Da;a7:;Hk;AbL;Al;Fa;Aeb;Ao;Agm;Ek;Hn;Al;Ga;Lo;Cm;Hy;Gk;Jk;Ij;Bu;Nm;Ep;Hw;MOVD	R7, 64(RSP);Cx;Cw;Ce;Do;AgB;AmY;Bb;Gt;Al;Ap4;Abv;MOVH	R7, (R3)(R4);Rx;Du;AdB;Cj;Fl;a8:;Dy;Dl;Bw;Ab;a9:;Aq;Bq;Au;At;aa:;As;ab:;Ca;Bq;Au;At;ac:;As;Ct

TEXT ·Fn395(SB), $112-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Kc;Ev;CMPW	$33, R7;Kd;Ahd;Ao;MOVD	$33, R8;AdJ;ADD	$42, R1, R8;Ax;MOVHU	(R5)(R8), R9;Oc;MOVH	R9, (R5)(R8);Ahi;Aw;AkS;Ba;Ap;Wx;Aam;Aae;Eh;Dg;He;Dz;Aah;Oz;Qg;Pa;Akf;Bs;Cy;Bi;Bp;Aa;Bz;Fn;Et;Dk;CMPW	$13, R5;Pr;Ut;Ud;LSL	R7, R8, R7;MOVD	$9729, R8;TSTW	R8, R7;Gx;a1:;CMPW	$60, R5;Jc;Fm;MOVD	$60, R7;Aly;Ry;MOVHU	(R3)(R7), R8;Kq;MOVH	R8, (R3)(R7);Aqi;AfO;Eg;Dy;Avq;Aan;Aad;Rg;Bu;Hd;Ei;Rn;Bs;Ek;Bi;Bp;Aa;Cl;Bl;Az;Ac;An;Ai;Am;CALL ·Fn386(SB);Bv;Bk;Kk;CMPW	$1, R0;Wa;Be;Fj;a2:;CMPW	$32, R5;Ge;a3:;Hk;AbL;Al;Fa;Aeb;Ao;Agm;Ek;Hn;Al;Ga;Lo;Cm;Hy;Gk;Wd;Ij;Bu;Nm;Ep;Ku;Uw;Cx;Cw;Ce;Do;Fn;Ars;Gt;Zc;Acy;MOVH	R4, (R3)(R6);Dt;a4:;SUB	$1, R6, R3;Az;Ac;An;Ai;Am;CALL ·Fn384(SB);Bv;Bk;Kk;CBZW	R0, a7;Ba;Hi;Aq;Ac;An;Ai;Am;CALL ·Fn385(SB);Bv;Bk;Kk;CMPW	$1, R0;Ik;Aq;a5:;Ap;Be;Bw;Ab;a6:;Dc;a7:;Oa;AuR;Aq;Af;Ad;Ae;Bk;By;a8:;Su;Hi;Aq;Ac;An;Ai;Am;CALL ·Fn385(SB);Bv;Bk;Ci;Co;Wo;Oh;TSTW	$255, R0;Hv;Vh;Am0;Ao;Si;AmP;Ax;Yw;Ek;AbD;Ao;Sh;Dh;Km;AiE;Gy;Lt;Vu;Ww;If;Aex;Lv;Cx;Aq;Cw;Ce;Ip;Ma;Dw;a9:;Ee;aa:;Ac;ADD	$36, R1, R6;Ak;Arv;Ra;MOVH	R6, (R4)(R8);Cz;Ut;Ej;ab:;Ek;Ii;Ar;AdP;Ark;ADD	$38, R5, R1;Ar;MOVHU	(R3)(R1), R1;ADD	$2, R5, R4;Bb;MOVH	R1, (R3)(R4);Fo;Cr;Nk;ac:;Hi;Bw;Ab;ad:;Bc;Au;At;ae:;As;af:;Aq;Bq;Au;At;ag:;As;ah:;Oa;TBZ	$63, R1, ai;Aq;Af;Ad;Ae;Bk;By;ai:;Su;Hi;Aq;Ac;An;Ai;Am;CALL ·Fn386(SB);Bv;Bk;Kk;Wo;BEQ	ak;TSTW	$255, R0;BNE	ah;Xl;Fc;Ml;CMPW	$62, R6;BEQ	aj;Be;Fj;aj:;Er;MOVD	$62, R7;Yx;Md;MOVHU	(R5)(R6), R7;Kp;MOVH	R7, (R5)(R6);Afc;Ar1;Ba;Hi;LDP	40(R3), (R4, R6);Lx;BHS	ao;Eh;Ww;Hd;Tn;Aag;La;Aq;Ek;Bi;Kv;Aa;Bz;Bh;Gt;ADD	$40, R5, R6;Ak;Yd;AmO;Ao;MOVW	R6, (R3)(R7);Ek;Vq;Ak;Aa6;Ba;Ap;Ty;Gk;Aab;Gd;Bu;If;Ec;BNE	al;Uw;Cx;Cw;Ce;Do;Fn;Ars;Gt;Zc;Acy;MOVH	R4, (R3)(R6);Dt;ak:;Be;Fj;al:;Aq;Bc;Au;At;am:;As;an:;Au;At;ao:;As;ap:;Aq;Au;At;aq:;As;ar:;Ca;Bq;Au;At;as:;As;Ct

TEXT ·Fn398(SB), $224-20
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;AmE;Ak;ADD	$28, R1, R7;Ao;Np;Amk;ADD	$32, R1, R10;Bg;Ac6;MOVW	(R5)(R6), R12;Tu;Jk;MOVD	R6, 192(RSP);MOVD	R7, 184(RSP);MOVD	R10, 176(RSP);Anl;Tu;CSINC	HI, R11, R8, R11;Aia;Acp;Avi;AsY;ADD	R11, R11, R14;CBZW	R12, a6;CBZW	R14, a5;MOVW	R12, 104(RSP);MOVW	R14, 112(RSP);SUB	$8, R12, R8;Ax;MOVD	(R5)(R8), R8;MOVW	R8, R9;Aeq;Apj;LSL	R9, R15, R9;MOVW	R9, R16;AqE;SBFIZ	$1, R11, $31, R17;ADD	R16, R17, R17;AmU;LSR	$5, R8, R20;MOVD	R20, 160(RSP);MOVW	R20, R21;ADD	R16, R21, R21;MOVD	R21, 152(RSP);ADD	$4, R21, R22;SUB	R9, R12, R23;MOVW	R23, 120(RSP);AeH;MOVD	$-1, R24;CSEL	LO, R24, R19, R19;AoE;CSEL	HI, R19, R9, R19;CMPW	R22, R9;CSEL	LO, R22, R9, R9;Aoi;Rm;MOVD	$65539, R22;ADD	R22, R9, R9;Avd;Vm;ADD	R22, R19, R19;UBFX	$16, R19, $16, R19;SUB	$1, R19, R19;Aal;Zn;MOVD	$64, R22;SUB	R9, R22, R9;Aw;Apl;LSL	R9, R25, R9;CLZW	R19, R19;ADD	$32, R19, R19;SUB	R19, R22, R19;Hl;LSL	R19, R25, R19;AoE;Hu;Bn;a1:;SUB	$1, R19, R19;CLZW	R19, R19;ADD	$32, R19, R19;CMPW	$32, R19;Pq;Vm;MOVD	$64, R22;SUB	R19, R22, R19;Hl;Apl;LSL	R19, R25, R19;Aal;Zn;SUB	R9, R22, R9;Aw;LSL	R9, R25, R9;AoE;Hu;a2:;Aj9;En;Az;MOVD	R17, R1;AcS;Ai;Am;Fg;Bv;Bk;Ci;Co;Wk;So;AcB;Of;MOVD	R6, 168(RSP);MOVD	160(RSP), R7;Asj;Oq;Acb;CBZW	R7, at;MOVD	R4, 200(RSP);Nw;Je;AkY;JMP	av;a3:;Jy;Ki;Gc;Be;JMP	ar;a4:;MOVW	R23, R9;ADD	R16, R9, R9;JMP	as;a5:;Zf;Dp;Xq;Ai;Dd;Tm;Aa;Cf;Dj;Cb;Be;JMP	ar;a6:;Yz;MOVW	R9, 96(RSP);En;Az;ADD	$16, R14, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, a7;Jy;Ki;Gc;Em;Eo;Da;a7:;Re;Ak;Em;UBFIZ	$6, R7, $31, R8;Abz;AaW;AbF;a8:;MOVW	96(RSP), R0;Qr;a9:;Ap7;Ato;Aqc;Qw;An;Bf;Aqa;MOVD	R0, R9;Aj5;AjJ;Aa;Ac;Aj4;Is;Aqq;aa:;MOVW	R9, (R5)(R7);ADD	R8<<1, R12, R6;Ak;MOVH	R3, (R5)(R6);ADD	$12, R1, R3;Bj;Vr;Ak;Ev;ADD	$1, R7, R8;ADD	$20, R1, R9;Aw;Af0;MOVW	(R5)(R3), R1;AoA;Aaa;MOVD	R3, 192(RSP);MOVD	R6, 184(RSP);MOVD	R9, 176(RSP);ADD	R10, R10, R10;AoA;CSINC	HI, R10, R7, R10;CMPW	$8, R10;MOVD	$8, R11;CSEL	HI, R10, R11, R10;MOVW	R10, 128(RSP);ADD	R10, R10, R11;CBZW	R1, ag;CBZW	R11, af;MOVW	R1, 100(RSP);MOVW	R11, 108(RSP);Aus;Ao;Acs;MOVW	R7, R8;Aep;Ub;LSL	R8, R12, R8;MOVW	R8, R12;MOVD	R12, 168(RSP);SBFIZ	$1, R10, $31, R13;ADD	R12, R13, R13;AmS;LSR	$5, R7, R15;MOVD	R15, 160(RSP);MOVW	R15, R16;ADD	R12, R16, R16;MOVD	R16, 152(RSP);ADD	$4, R16, R17;SUB	R8, R1, R19;MOVW	R19, 116(RSP);Wt;MOVD	$-1, R20;CSEL	LO, R20, R14, R14;AoC;CSEL	HI, R14, R8, R14;CMPW	R17, R8;CSEL	LO, R17, R8, R8;Aoh;BLS	ab;MOVD	$65539, R17;ADD	R17, R8, R8;Avc;Zh;ADD	R17, R14, R14;Awl;AlX;Ab1;Zm;MOVD	$64, R17;SUB	R8, R17, R8;Ax;MOVD	$1, R20;LSL	R8, R20, R8;AhW;Ag1;SUB	R14, R17, R14;Cq;LSL	R14, R20, R14;AoC;Vz;Fj;ab:;AlX;AhW;Ag1;CMPW	$32, R14;BEQ	ac;Zh;MOVD	$64, R17;SUB	R14, R17, R14;Cq;MOVD	$1, R20;LSL	R14, R20, R14;Ab1;Zm;SUB	R8, R17, R8;Ax;LSL	R8, R20, R8;AoC;Vz;ac:;Afq;En;Az;Afh;Afr;Ai;Am;Fg;Bv;Bk;Ci;Co;CBZW	R0, ad;So;AcB;Of;MOVD	R6, 168(RSP);MOVD	160(RSP), R7;Af3;Oq;Acb;CBZW	R7, an;MOVD	R4, 208(RSP);MOVW	R7, 124(RSP);Je;Asf;Px;ad:;Ac1;Acn;Adt;Be;Rs;ae:;MOVW	R19, R1;ADD	R12, R1, R1;Mz;af:;Zf;Dp;Ai;Dd;Tm;Ce;Ip;Ma;Fo;Be;Rs;ag:;MOVW	R7, 132(RSP);AlE;En;Az;ADD	$16, R11, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, ah;Ac1;Acn;Adt;Asm;Be;My;ah:;AbM;Ar;Asm;UBFIZ	$6, R2, $31, R6;ORR	$4, R6, R6;MOVD	R6, (R4)(R1);Tb;ai:;Abj;MOVW	132(RSP), R6;aj:;Ap9;MOVW	R2, (R4)(R9);MOVD	192(RSP), R2;MOVW	R0, (R4)(R2);An;AjJ;By;Xw;Aq;MOVD	184(RSP), R6;Xu;Is;AcV;ak:;MOVW	R8, (R5)(R6);ADD	R7<<1, R1, R1;Ar;MOVH	R2, (R5)(R1);Ap;Ab;al:;Aqa;MOVW	(R4)(R7), R6;ADD	$1, R6, R1;Asm;Fk;am:;Aut;Ax;AnR;UBFIZ	$1, R10, $31, R11;ORR	R11<<5, R7, R7;Afp;Cb;Dl;Ox;Dc;AcQ;Rs;an:;Iz;Hi;Aq;MOVW	116(RSP), R1;MOVD	152(RSP), R2;Ajo;Ai;Am;Bm;Eb;Aa;Bo;Bh;An;MOVD	192(RSP), R3;MOVD	184(RSP), R6;Uf;Ap9;MOVW	128(RSP), R10;MOVD	168(RSP), R1;Mz;ao:;Xt;Ej;ap:;Mq;TBZ	$63, R1, aq;AlC;Aq;Af;Ad;Ae;Bk;MOVD	208(RSP), R4;MOVD	168(RSP), R6;MOVW	124(RSP), R7;AsD;Asf;By;aq:;Aeo;Al;Hz;Aek;Bg;Acf;Ad7;Op;BHI	ao;Ej;JMP	an;ar:;Aqb;ArU;ADD	$1, R1, R9;Em;Fv;MOVD	R9, R0;Dn;as:;SUB	$8, R9, R12;Bt;Aep;UBFIZ	$1, R11, $31, R14;ORR	R14<<5, R8, R8;MOVD	R8, (R5)(R12);Cb;MOVD	R9, R0;MOVD	R4, R8;Dc;Aka;JMP	ar;at:;Iz;Hi;Aq;MOVW	120(RSP), R1;MOVD	152(RSP), R2;ApX;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;An;Bf;MOVD	192(RSP), R6;Aqa;Xi;Ap7;Ak8;Acp;Apj;MOVD	$-1, R24;Apl;MOVD	168(RSP), R9;JMP	as;au:;Xt;Ej;av:;Mq;TBZ	$63, R1, aw;AlD;Aq;Af;Ad;Ae;Bk;MOVD	200(RSP), R4;MOVD	168(RSP), R6;Fq;Yq;AkY;By;aw:;Aeo;Al;Hz;Aek;Bg;Acf;Ad7;Op;BHI	au;Ej;JMP	at

TEXT ·Fn399(SB), $16-20
Ah;Ag;Aj;Apx;AuE;Aoe;Wc;Cr;Ch;a0:;Aup;ApA;Aar;Tg;Cr;Ch;a1:;Aul;Apu;Aar;Zz;Cr;Ch;a2:;Aod;Gx;Cr;Ch;a3:;AgK;CMPW	$94, R2;Ks;Cr;Ch;a4:;SUB	$65536, R1, R1;CMPW	$1048576, R1;Aav;a5:;Ay;Ab

TEXT ·Fn4(SB), $16-8
Ah;Ag;Jq;MOVD	·_consts(SB), R1;MOVW	(R0)(R1), R2;AbV;AhC;Cn;a0:;Di;MOVW	R2, (R0)(R1);Ab;a1:;Cn

TEXT ·Fn40(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn400(SB), $16-20
Ah;Ag;Aj;SUB	$65536, R1, R2;CMPW	$1048576, R2;Wf;Apx;AuE;Aoe;Wf;Aup;ApA;Aar;Wf;Aul;Apu;Aar;Wf;Aod;Vx;AgK;CMPW	$93, R2;Om;Be;Cu;a0:;SUB	$91, R1, R2;CBZW	R2, a1;Pu;Gw;AeB;Jc;a1:;Be;Cu;a2:;SUB	$123, R1, R2;CBZW	R2, a3;Pu;Gw;AeB;Ge;a3:;Be;Cu;a4:;CMPW	$44, R1;Kd;Be;Cu;a5:;Cr;a6:;Ay;Ab

TEXT ·Fn401(SB), $16-20
Ah;Ag;Aj;Apx;AuE;Aoe;Wc;Cr;Ch;a0:;Aup;ApA;Aar;Tg;Cr;Ch;a1:;Aul;Apu;Aar;Zz;Cr;Ch;a2:;Aod;Gx;Cr;Ch;a3:;AgK;CMPW	$94, R2;Ks;Cr;Ch;a4:;SUB	$65536, R1, R1;CMPW	$1048576, R1;Aav;a5:;Ay;Ab

TEXT ·Fn402(SB), $16-20
Ah;Ag;Aj;AgK;CMPW	$31, R2;Lr;Alp;Cr;LSL	R2, R0, R2;MOVD	$-503309705, R3;TSTW	R2, R3;Jc;a0:;SUB	$91, R1, R2;Ah8;Pr;Alp;Cr;LSL	R2, R0, R2;MOVD	$37, R3;TSTW	R2, R3;Jc;a1:;SUB	$123, R1, R1;CMPW	$3, R1;Ri;a2:;Cr;Ay;Ab;a3:;Be;Ay;Ab

TEXT ·Fn405(SB), $112-20
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Nz;Gn;SUB	$45, R6, R7;CMPW	$1, R7;Rm;Fu;Be;Ch;a1:;Ahd;Ao;Qw;ADD	$42, R1, R8;Ax;MOVHU	(R4)(R8), R9;Oc;MOVH	R9, (R4)(R8);Ahi;Aw;MOVW	(R4)(R9), R4;Bl;Az;Aiy;AhZ;Kt;Ex;Bu;Jx;Ec;Jd;Hj;Sq;Qg;Pa;Akf;Bs;Cy;Bi;Bp;Aa;Bz;Fn;Et;Dk;Ns;Wv;Ge;Fm;Aly;Js;MOVHU	(R3)(R8), R9;Oc;MOVH	R9, (R3)(R8);AjE;MOVW	(R3)(R9), R3;Eg;Dy;AiD;CMP	R10, R3;Ol;Rg;Bu;Hd;Ei;Jl;Bs;Ek;Bi;Bp;Aa;Bz;Fn;Et;Dk;Ns;Wv;Ge;Fm;Aly;Le;Art;Kp;Akn;El;Ga;Lo;Cm;Hy;Gk;Mr;Ij;Bu;Hd;Ei;Ke;Bs;Ek;Bi;Bp;Aa;Bz;Fn;MOVWU	(R3)(R4), R4;Dj;CMP	$32, R4;Wi;Li;Cp;a2:;MOVD	$4294977025, R6;LSR	R4, R6, R4;TBZ	$0, R4, a3;Fu;Cr;Fw;Ch;a3:;Li;a4:;Hk;AbL;Al;Fa;ADD	$36, R4, R4;Bb;AdE;Ek;AgQ;Bb;Pd;AgI;Ap;Na;Ep;Ps;Gd;Bu;If;Ec;Hv;Cx;Cw;Ce;Ho;Be;a5:;Jw;Ay;Ab;a6:;Aq;Bc;Au;At;a7:;As;a8:;Aq;Au;At;a9:;As;aa:;Aq;Au;At;ab:;As;ac:;Aq;Bc;Au;At;ad:;As;Ct

TEXT ·Fn407(SB), $80-20
Ah;Ag;Aj;Kj;Bz;AcJ;Lk;Cn;a0:;Vp;a1:;Ht;AuU;MOVW	R4, 60(RSP);Cy;Af;Ad;Ae;Ac;Afb;Asq;Fu;Aa;a2:;ADD	R1, R4, R5;Al;Tz;An5;Dp;Ca;Ay;Ab

TEXT ·Fn408(SB), $96-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;AaU;Cn;a0:;Sy;Zl;Bl;a1:;Ba;Sx;Yt;Abo;AdA;Bc;Af;Ad;Ae;Qp;Adi;Adh;Le;Cc;Aa;a2:;CBZW	R3, a3;Kc;Aci;Ko;AiN;SUB	R6, R7, R6;CBZW	R6, a0;Ap;It;Bw;Ab;a3:;Ap;Be;Bw;Ab

TEXT ·Fn409(SB), $16-20
Ah;Ag;Aj;Dx;Abe;Ad0;Qt;Fe;Tc;Ar;MOVD	(R2)(R5), R6;MOVD	(R2)(R1), R7;CBZ	R7, a0;CLZ	R7, R8;Cn;a0:;CLZ	R6, R9;ADD	$64, R9, R8;a1:;SUB	$15, R8, R8;AND	$127, R8, R9;CMPW	$63, R9;BGT	a2;AhQ;Iu;AuL;AND	$127, R8, R10;LSL	R10, R7, R11;Aw;LSR	R9, R6, R9;LSL	R10, R6, R6;ORR	R11, R9, R7;Cs;a2:;AND	$127, R8, R9;LSL	R9, R6, R7;Eo;a3:;Bb;MOVD	R6, (R2)(R4);SUB	$8, R3, R6;Ak;MOVD	R7, (R2)(R6);MOVD	(R2)(R4), R4;MOVD	R4, (R2)(R5);MOVD	(R2)(R6), R4;MOVD	R4, (R2)(R1);Pl;MOVBU	R8, R1;Di;SUB	R1, R2, R0;Ay;Ab

TEXT ·Fn410(SB), $16-48
Ah;Ag;AfG;Mi;Uy;Ac2;MOVW l4+40(FP), R5;MOVW l5+44(FP), R6;Jq;AlR;LSR	$32, R1, R8;MUL	R7, R8, R9;LSR	$32, R3, R3;Ar;MADD	R1, R9, R3, R10;LSL	$32, R10, R11;MADD	R1, R11, R7, R11;MOVWU	R6, R12;MOVD	R11, (R0)(R12);MOVWU	R2, R12;MUL	R7, R12, R13;MADD	R3, R13, R8, R14;MOVWU	R4, R15;MADD	R15, R14, R1, R16;LSR	$32, R2, R2;MUL	R7, R2, R7;MADD	R12, R7, R3, R17;LSR	$32, R4, R4;MADD	R4, R17, R1, R1;MADD	R15, R1, R8, R19;ADD	$8, R6, R6;Ak;MUL	R8, R4, R8;MADD	R2, R8, R3, R3;MADD	R15, R3, R12, R20;MUL	R15, R2, R15;MADD	R4, R15, R12, R12;MOVWU	R5, R21;ADD	$8, R5, R5;Al;CMP	R9, R10;CSET	LO, R9;Aw;EXTR	$32, R10, R9, R9;ADD	R9, R16, R9;ADD	R19<<32, R9, R22;CMP	R10<<32, R11;CSET	LO, R10;Bg;ADD	R10, R22, R10;MOVD	R10, (R0)(R6);CMP	R13, R14;Aaw;Ak;CMP	R14, R16;CSET	LO, R10;Bg;ADD	R6, R10, R6;ADD	R20, R6, R6;ADD	R12<<32, R6, R10;CMP	R7, R17;Aiv;Ao;CMP	R17, R1;CSET	LO, R11;Br;ADD	R7, R11, R7;CMP	R1, R19;CSET	LO, R1;Ar;ADD	R7, R1, R1;EXTR	$32, R19, R1, R1;ADD	R10, R1, R1;CMP	R9, R16;CSET	HI, R7;Ao;CMP	R9, R22;CSET	LO, R9;Aw;AnK;ADD	R7, R1, R7;MOVD	R7, (R0)(R21);Tp;CSET	LO, R8;Ax;CMP	R3, R20;CSET	LO, R3;Bj;ADD	R8, R3, R3;MADD	R4, R3, R2, R2;CMP	R6, R20;CSET	HI, R3;Bj;Aej;CMP	R1, R10;CSET	HI, R3;Bj;CMP	R1, R7;CSET	LO, R1;Ar;CMP	R6, R10;CSET	LO, R4;Bb;CMP	R15, R12;Aaw;Ak;EXTR	$32, R12, R6, R6;ADD	R6, R2, R2;Ahu;Aej;Ant;MOVD	R1, (R0)(R5);Ab

TEXT ·Fn412(SB), $128-48
Ah;Ag;Aj;Mi;Uy;Ac2;Ari;Dk;Vn;Afl;MOVD	R3, l2+24(FP);MOVD	R4, l3+32(FP);MOVD	R5, l4+40(FP);Dm;Af;Ad;Ae;AfD;MOVD	l2+24(FP), R3;MOVD	l3+32(FP), R4;MOVD	l4+40(FP), R5;Fv;Aa;a0:;Nr;MOVW	R7, 112(RSP);SUB	$16, R7, R1;MOVW	R1, 116(RSP);Agg;Eg;Dy;EOR	$-9223372036854775808, R5, R5;Ai;Dd;Av8;Av9;CALL Fn413(SB);Qj;Aqg;Ap6;MOVW	112(RSP), R9;AuB;Bg;MOVD	(R7)(R10), R10;Ask;Br;MOVD	(R7)(R11), R11;AtG;AtW;MOVD	R11, (R7)(R13);Anb;Br;MOVD	R10, (R7)(R11);MOVW	R9, 64(R6);AqZ;Ab

TEXT ·Fn414(SB), $128-48
Ah;Ag;Aj;Mi;Uy;Ac2;Ari;Dk;Vn;Afl;MOVD	R3, l2+24(FP);MOVD	R4, l3+32(FP);MOVD	R5, l4+40(FP);Dm;Af;Ad;Ae;AfD;MOVD	l2+24(FP), R3;MOVD	l3+32(FP), R4;MOVD	l4+40(FP), R5;Fv;Aa;a0:;Nr;MOVW	R7, 112(RSP);SUB	$16, R7, R1;MOVW	R1, 116(RSP);Agg;Eg;Dy;Ai;Dd;Av8;Av9;CALL Fn413(SB);Qj;Aqg;Ap6;MOVW	112(RSP), R9;AuB;Bg;MOVD	(R7)(R10), R10;Ask;Br;MOVD	(R7)(R11), R11;AtG;AtW;MOVD	R11, (R7)(R13);Anb;Br;MOVD	R10, (R7)(R11);MOVW	R9, 64(R6);AqZ;Ab

TEXT ·Fn415(SB), $16-44
Ah;Ag;AfG;Mi;Uy;Ac2;AND	$9223372036854775807, R2, R2;MOVD	$9223090561878065152, R5;CMP	R5, R2;BNE	a0;CMP	$0, R1;CSET	NE, R1;Cn;a0:;CSET	HI, R1;a1:;AND	$9223372036854775807, R4, R2;CMP	R5, R2;Jc;CMP	$0, R3;CSET	NE, R2;Cs;a2:;CSET	HI, R2;a3:;ORR	R2, R1, R0;MOVW R0, r0+40(FP);Ab

TEXT ·Fn416(SB), $16-48
Ah;Ag;Aj;Mi;Uy;Ac2;Ari;Pz;AND	$9223372036854775807, R3, R6;MOVD	$9223090561878065152, R7;Ab2;BNE	a0;AhY;CSET	NE, R8;Cn;a0:;CSET	HI, R8;a1:;AbY;MOVD	$25053432, R2;Dq;a2:;AND	$9223372036854775807, R5, R8;CMP	R7, R8;Gx;CMP	$0, R4;CSET	EQ, R7;Cp;a3:;Aiv;a4:;CBNZW	R7, a5;MOVD	$25053432, R2;Dq;a5:;ORR	R2, R4, R7;ORR	R6, R8, R6;ORR	R6, R7, R6;CBNZ	R6, a6;Apr;Dq;a6:;TST	R3, R5;BGE	aa;CMP	R3, R5;Il;Ah1;Aaw;Da;a7:;CSET	LT, R6;a8:;Aes;Aix;EOR	R3, R5, R3;ORR	R2, R3, R2;CBNZ	R2, a9;Apr;Dq;a9:;MOVD	$25053456, R2;Dq;aa:;CMP	R3, R5;Kf;Ah1;CSET	HI, R6;Fj;ab:;CSET	GT, R6;ac:;Aes;Aix;EOR	R3, R5, R3;ORR	R2, R3, R2;CBNZ	R2, ad;Apr;Dq;ad:;MOVD	$25053456, R2;Dq;ae:;MOVD	$25053448, R2;af:;Jq;Bd;Acq;Ar;AcH;Ab

TEXT ·Fn417(SB), $16-44
Ah;Ag;AfG;Mi;Uy;Ac2;Pj;Ad1;AND	$9223372036854775807, R2, R7;Xk;Iw;MOVD	$9223090561878065152, R6;Aey;BNE	a0;CMP	$0, R1;CSET	NE, R9;Cn;a0:;CSET	HI, R9;a1:;AbZ;MOVD	$25053432, R1;Dq;a2:;AND	$9223372036854775807, R4, R9;CMP	R6, R9;Gx;CMP	$0, R3;Ais;Cp;a3:;Aaw;a4:;CBNZW	R6, a5;MOVD	$25053432, R1;Dq;a5:;ORR	R1, R3, R6;ORR	R7, R9, R7;ORR	R7, R6, R6;CBNZ	R6, a6;Apq;Dq;a6:;TST	R2, R4;BGE	aa;Ah1;Il;Ei;Aaw;Da;a7:;CSET	LT, R6;a8:;Aes;EOR	R1, R3, R1;Aix;Aua;CBNZ	R1, a9;Apq;Dq;a9:;MOVD	$25053456, R1;Dq;aa:;Ah1;Kf;Ei;CSET	HI, R6;Fj;ab:;CSET	GT, R6;ac:;Aes;EOR	R1, R3, R1;Aix;Aua;CBNZ	R1, ad;Apq;Dq;ad:;MOVD	$25053456, R1;Dq;ae:;MOVD	$25053448, R1;af:;Ar;MOVD	(R8)(R1), R1;Al3;Bd;MOVD	R1, (R8)(R2);SUB	$4, R5, R1;Ar;MOVBU	(R8)(R1), R1;Al3;Bd;MOVW	(R8)(R2), R2;Qu;AND	$1, R1, R1;Wp;Fl;CSEL	NE, R2, R1, R0;MOVW R0, r0+40(FP);Ab

TEXT ·Fn418(SB), $16-16
Ah;Ag;Aj;Av;Abe;Ad0;Bo;Qt;AbV;Bb;SUB	$8, R3, R6;Ak;Ix;Aev;EOR	$31, R2, R2;MOVD	$112, R8;SUB	R2, R8, R8;Ax;LSL	R8, R7, R7;EOR	$281474976710656, R7, R8;Bd;ADD	R2<<48, R8, R2;MOVD	$4611404543450677248, R8;ADD	R8, R2, R2;Aq9;MOVD	R7, (R5)(R6);MOVD	(R5)(R4), R4;Cn;a0:;Lk;Bi;a1:;Gu;MOVD	R4, (R5)(R6);Tc;Ar;Afk;Pl;Ab

TEXT ·Fn419(SB), $16-16
Ah;Ag;Aj;Av;Abe;Ad0;Bo;Qt;CBZW	R2, a2;MOVW	R2, R6;EOR	R6->31, R2, R7;SUB	R6->31, R7, R6;CLZW	R6, R7;EOR	$31, R7, R7;MOVD	$112, R8;SUB	R7, R8, R8;Ak;Aon;BGT	a0;SUB	$112, R7, R9;Ax;Aw;LSL	R8, R6, R8;LSR	R9, R6, R6;Cn;a0:;At7;LSL	R9, R6, R6;Je;a1:;Bb;MOVD	R8, (R5)(R4);Auv;Ax;MOVD	R6, (R5)(R8);EOR	$281474976710656, R6, R6;Ao;ADD	R7<<48, R6, R6;MOVD	$4611404543450677248, R7;Of;MOVD	(R5)(R4), R4;Wq;MOVD	$-9223372036854775808, R2;CSEL	LT, R2, ZR, R2;ORR	R2, R6, R2;Cs;a2:;Lk;Bi;a3:;Gu;MOVD	R4, (R5)(R6);Tc;Ar;Afk;Pl;Ab

TEXT ·Fn42(SB), $16-12
Ah;Ag;MOVD	$2816324, R0;Ew;Ab

TEXT ·Fn420(SB), $16-28
Ah;Ag;AfG;Mi;Abe;Ad0;Bo;Qt;Sw;Cg;Ch;a0:;LSR	$48, R2, R6;MOVD	$16383, R7;AeK;Tg;Cg;Ch;a1:;MOVD	$16415, R7;Al8;CMNW	$32, R6;Zz;Ua;Ch;a2:;AND	$281474976710655, R2, R6;MOVD	$111, R7;SUB	R2>>48, R7, R2;AND	$127, R2, R7;ORR	$281474976710656, R6, R6;AeD;BGT	a3;CBZW	R7, a4;Je;SUB	R7, R8, R7;AND	$127, R2, R2;LSR	R2, R1, R8;Ao;LSL	R7, R6, R7;ORR	R8, R7, R1;LSR	R2, R6, R6;Cp;a3:;AND	$127, R2, R2;LSR	R2, R6, R1;Eo;a4:;At4;MOVD	R1, (R5)(R2);Al2;Ar;MOVD	R6, (R5)(R1);MOVW	(R5)(R2), R1;a5:;Pl;Dl;Bw;Ab

TEXT ·Fn421(SB), $16-28
Ah;Ag;AfG;Mi;Abe;Ad0;UBFX	$48, R2, $15, R5;Fh;Qt;MOVD	$16383, R7;Wv;Wc;Cg;Cp;a0:;MOVD	$16414, R7;SUB	R7, R5, R5;CMNW	$32, R5;BLS	a3;AND	$281474976710655, R2, R5;MOVD	$111, R7;SUB	R2>>48, R7, R7;AND	$127, R7, R8;ORR	$281474976710656, R5, R5;Aon;BGT	a1;AbY;Hr;SUB	R8, R9, R8;AND	$127, R7, R7;LSR	R7, R1, R10;Ax;LSL	R8, R5, R8;ORR	R10, R8, R1;LSR	R7, R5, R5;Bn;a1:;AND	$127, R7, R7;LSR	R7, R5, R1;Hq;a2:;Bb;MOVD	R1, (R6)(R4);Al2;Ar;MOVD	R5, (R6)(R1);MOVW	(R6)(R4), R1;Lk;SUB	R1, R4, R4;AhY;CSEL	GE, R1, R4, R1;Cp;a3:;ASR	$63, R2, R2;EOR	$2147483647, R2, R1;a4:;Pl;Dl;Bw;Ab

TEXT ·Fn422(SB), $16-24
Ah;Ag;Aj;FMOVD l1+16(FP), F0;MOVW	64(R0), R2;SUB	$16, R2, R3;FMOVD	F0, R4;AND	$9223372036854775807, R4, R5;MOVD	$4503599627370496, R6;AuK;Ld;Pl;MOVD	$9214364837600034815, R8;CMP	R8, R6;BLS	a4;MOVD	$9218868437227405312, R6;Lx;Ri;CBNZ	R5, a0;Hq;Iv;Ch;a0:;CLZ	R5, R6;ADD	$49, R6, R8;Aon;BGT	a1;Ax;ADD	$64, R6, R9;MOVD	$15, R10;AuL;Aw;LSL	R8, R5, R8;LSR	R9, R5, R5;Bn;a1:;At7;LSL	R9, R5, R5;Je;a2:;Bj;MOVD	R8, (R7)(R3);SUB	$8, R2, R8;Ax;MOVD	R5, (R7)(R8);ADD	$117, R6, R6;AND	$127, R6, R6;MOVD	$15361, R8;SUB	R6, R8, R6;EOR	$281474976710656, R5, R5;Ak;MOVD	(R7)(R3), R3;ORR	R6<<48, R5, R5;Ch;a3:;Awp;ORR	$9223090561878065152, R6, R6;LSL	$60, R5, R3;Sb;Ch;a4:;Awp;MOVD	$4323455642275676160, R8;ADD	R8, R6, R6;LSL	$60, R5, R3;Sb;a5:;Gu;MOVD	R3, (R7)(R6);Tc;Ar;AND	$-9223372036854775808, R4, R3;ORR	R5, R3, R3;MOVD	R3, (R7)(R1);MOVW	R2, 64(R0);Ab

TEXT ·Fn423(SB), $16-36
Ah;Ag;Aj;Mi;Uy;AtR;Pz;CMPW	$63, R4;BGT	a0;CBZW	R4, a1;Hq;SUB	R4, R5, R5;Bb;LSR	R4, R2, R6;Al;LSL	R5, R3, R5;ORR	R6, R5, R2;LSR	R4, R3, R3;Cn;a0:;Bb;LSR	R4, R3, R2;Iv;a1:;Jq;Qz;AqJ;Tc;Ar;MOVD	R3, (R0)(R1);Ab

TEXT ·Fn424(SB), $16-36
Ah;Ag;Aj;Mi;Uy;AtR;Pz;CMPW	$63, R4;BGT	a0;CBZW	R4, a1;Hq;SUB	R4, R5, R5;Bb;LSL	R4, R3, R6;Al;LSR	R5, R2, R5;LSL	R4, R2, R2;ORR	R6, R5, R3;Cn;a0:;Bb;LSL	R4, R2, R3;Bi;a1:;Jq;Qz;AqJ;Tc;Ar;MOVD	R3, (R0)(R1);Ab

TEXT ·Fn44(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn48(SB), $80-20
Ah;Ag;Aj;Av;Cf;Fe;MOVBU	(R4)(R5), R4;UBFIZ	$2, R4, $8, R3;AbW;AdA;Ag5;Cy;Ir;Ai;Am;Bm;Gj;Adh;a0:;Aq;Ay;Ab

TEXT ·Fn49(SB), $80-20
Ah;Ag;Aj;Av;Bx;Cf;UBFX	$2, R3, $30, R5;Gu;Wy;AbW;Ii;Ai;Am;Bm;Gj;a0:;Ab

TEXT ·Fn5(SB), $16-12
Ah;Ag;MOVD	$1048576, R0;Ew;Ab

TEXT ·Fn50(SB), $80-12
Ah;Ag;Aj;Bh;De;Db;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Wl;Bo;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a1:;Ap;Ab

TEXT ·Fn51(SB), $16-12
Ah;Ag;MOVD	$6101940, R0;Ew;Ab

TEXT ·Fn53(SB), $80-20
Ah;Ag;Aj;Av;Cl;Cf;AaT;Hq;MOVD	$10, R6;Cn;a0:;Li;Aka;a1:;Bl;AuV;MOVW	R5, 56(RSP);MOVW	R6, 60(RSP);Cd;Af;Ad;Ae;Ac;An;Rx;Aso;MOVW	60(RSP), R6;Cb;Aa;a2:;AdS;ADD	R7>>1, R5, R8;Tf;Rd;Bg;Aw;Mj;Aa7;CMPW	R9, R2;Tj;AeF;Jb;Ch;a3:;AeF;Jb;Xt;a4:;SUB	R7>>1, R6, R5;Mv;Lr;Cu;a5:;Az;Cr;Ay;Ab;a6:;Te;Fe;Eu;Aas;Tk;Ii;Ar;Pe;Az;Ab5;Tv;Ay;Ab;a7:;Az;Be;Ay;Ab

TEXT ·Fn55(SB), $16-12
Ah;Ag;Aj;Ab

TEXT ·Fn56(SB), $16-20
Ah;Ag;Aj;Av;Be;Ay;Ab

TEXT ·Fn57(SB), $16-20
Ah;Ag;Aj;Av;Bx;Ab

TEXT ·Fn59(SB), $16-12
Ah;Ag;MOVD	$6150920, R0;Ew;Ab

TEXT ·Fn61(SB), $16-12
Ah;Ag;MOVD	$6162044, R0;Ew;Ab

TEXT ·Fn63(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn65(SB), $16-12
Ah;Ag;MOVD	$6360960, R0;Ew;Ab

TEXT ·Fn67(SB), $96-20
Ah;Ag;Aj;Kj;MOVD	$131071, R3;Aij;Pr;Bz;Avx;Gu;ADD	R6>>8, R5, R7;Ao;AaC;Avy;ADD	R6>>8, R8, R6;Ak;Ao9;MOVBU	R1, R8;AvE;MUL	R10, R8, R8;LSR	$33, R8, R8;ADD	R8<<1, R8, R11;SUB	R11, R1, R11;Ape;ADD	R11<<2, R4, R4;Bb;Du;MOVD	$86, R11;AvA;ADD	R5, R7, R5;Al;Tz;MULW	R5, R4, R4;Awf;Awe;MUL	R10, R4, R4;LSR	$34, R4, R4;ADD	R4, R4, R4;Zv;AgM;AoS;ADD	R6<<2, R4, R4;AnJ;Bb;Du;AeU;Mv;Om;Av7;AeU;AbX;Ed;Db;Xs;MOVBU	R1, R6;Sr;Aws;Bn;a0:;Cz;Lk;AuI;AhB;Zt;a1:;Dp;Dl;Ay;Ab;a2:;Ht;TBZ	$63, R2, a3;Agl;Qv;Cy;Af;Ad;Ae;Ac;Xo;Mn;Nt;Kb;Fu;Aa;a3:;AlS;ADD	R7>>1, R4, R8;Avz;ADD	R8<<1, R9, R9;Aw;AeQ;Aim;Ik;Rh;Qi;a4:;Th;Awc;Cu;a5:;SUB	R7>>1, R5, R5;a6:;An7;Cn;a7:;ADD	R8<<1, R10, R4;Bb;AaB;AvX;ADD	R4<<2, R5, R4;Bb;Pd;Apf;Ab4;Wj;Sy;Cn;a8:;Hq;AgM;AhB;Zt;Cn

TEXT ·Fn68(SB), $96-20
Ah;Ag;Aj;Av;Cl;MOVD	$131071, R4;CMPW	R4, R1;Pr;Cf;LDP	·_consts+48(SB), (R5, R6);Ko;ADD	R7>>8, R6, R8;Ax;MOVBU	(R4)(R8), R8;LDP	·_consts+64(SB), (R9, R10);ADD	R7>>8, R9, R7;Ao;AeT;MOVBU	R1, R9;MOVD	$2863311531, R11;MUL	R11, R9, R9;LSR	$33, R9, R9;ADD	R9<<1, R9, R12;SUB	R12, R1, R12;AiQ;ADD	R12<<2, R5, R5;Al;Eu;MOVD	$86, R12;MADDW	R12, R9, R8, R8;Ahy;Ak;Ach;MULW	R6, R5, R5;UBFX	$11, R5, $21, R6;UBFX	$11, R5, $21, R5;MUL	R11, R5, R5;LSR	$34, R5, R5;ADD	R5, R5, R5;ADD	R5<<1, R5, R5;SUB	R5, R6, R5;LSL	$2, R5, R5;ADD	R7<<2, R5, R5;ADD	R5, R10, R5;Al;Eu;Apg;Ah4;Om;SBFX	$8, R5, $24, R5;Apg;Wm;Ed;Db;Ef;Gm;MOVBU	R1, R7;Gs;UBFX	$8, R5, $24, R5;Bn;a0:;Fw;EOR	R2, R6, R2;Lk;SUB	R2, R4, R2;AND	R3->8, R2, R2;Anh;Ay;Ab;a1:;Az;Dl;Ay;Ab;a2:;Bl;Zk;Alu;AdG;Cd;Af;Ad;Ae;Ac;An;Ds;Asv;Adl;Em;Cb;Aa;a3:;AgF;ADD	R8>>1, R5, R9;LDP	·_consts+80(SB), (R10, R11);ADD	R9<<1, R10, R10;Bg;Apa;Ky;Ik;Rh;MOVD	R9, R5;a4:;Th;UBFX	$1, R6, $31, R6;Cu;a5:;SUB	R8>>1, R6, R6;a6:;CBNZW	R6, a2;Cn;a7:;ADD	R9<<1, R11, R5;Al;Hz;MOVD	·_consts+72(SB), R6;ADD	R5<<2, R6, R5;Al;Ll;AeU;Mv;Wj;Az;Wq;MOVD	$-1, R2;Uc;CSEL	NE, R2, R3, R2;Anh;Ay;Ab;a8:;Az;Cz;EOR	R2, R5, R2;Lk;SUB	R2, R4, R2;AND	R3->8, R2, R2;Anh;Ay;Ab

TEXT ·Fn69(SB), $96-20
Ah;Ag;Aj;Kj;MOVD	$131071, R3;Aij;Pr;Bz;Avx;Gu;ADD	R6>>8, R5, R7;Ao;AaC;Avy;ADD	R6>>8, R8, R6;Ak;Ao9;MOVBU	R1, R8;AvE;MUL	R10, R8, R8;LSR	$33, R8, R8;ADD	R8<<1, R8, R11;SUB	R11, R1, R11;Ape;ADD	R11<<2, R4, R4;Bb;Du;MOVD	$86, R11;AvA;ADD	R5, R7, R5;Al;Tz;MULW	R5, R4, R4;Awf;Awe;MUL	R10, R4, R4;LSR	$34, R4, R4;ADD	R4, R4, R4;Zv;AgM;AoS;ADD	R6<<2, R4, R4;AnJ;Bb;Du;AeU;Mv;Om;Av7;AeU;AbX;Ed;Db;Xs;MOVBU	R1, R6;Sr;Aws;Bn;a0:;Cz;EOR	$1, R5, R4;Hq;AgM;AhB;Zt;a1:;Dp;Dl;Ay;Ab;a2:;Ht;TBZ	$63, R2, a3;Agl;Qv;Cy;Af;Ad;Ae;Ac;Xo;Mn;Nt;Kb;Fu;Aa;a3:;AlS;ADD	R7>>1, R4, R8;Avz;ADD	R8<<1, R9, R9;Aw;AeQ;Aim;Ik;Rh;Qi;a4:;Th;Awc;Cu;a5:;SUB	R7>>1, R5, R5;a6:;An7;Cn;a7:;ADD	R8<<1, R10, R4;Bb;AaB;AvX;ADD	R4<<2, R5, R4;Bb;Pd;Apf;Ab4;Wj;St;Cn;a8:;EOR	$1, R4, R4;Hq;AgM;AhB;Zt;Cn

TEXT ·Fn7(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn70(SB), $80-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;AdU;Dp;MOVD	$12, R1;Ai;Dd;Kx;Bv;Ce;Ho;Ro;AsM;Ip;AaT;Hq;Cp;a1:;Be;a2:;Jw;Ew;Ab;a3:;Ahk;Ak;Wz;Lp;Nh;a4:;AdZ;Ad3;Agn;Cj;Af;Ad;Ae;Ce;Rx;Af5;By;Asn;a5:;CMPW	$12, R5;Gx;Nh;Bn

TEXT ·Fn72(SB), $80-12
Ah;Ag;Aj;Bh;De;Db;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Vs;Ak;Ev;Ih;Yx;Gu;Ml;ADD	R7<<4, R6, R6;AdS;Qm;CMPW	$126, R7;Lu;AmZ;Ak;Ml;Wm;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Vv;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a1:;Ap;Ab

TEXT ·Fn73(SB), $192-16
Ah;Ag;Aj;Av;Cl;Dv;Cd;Af;Ad;Ae;Ac;An;Cb;Aa;a0:;Cf;Td;Al;Aj3;Abs;Gu;MOVD	R6, 152(RSP);MOVD	ZR, (R4)(R6);Fz;Bn;a1:;La;Aq;Bi;Kv;Aa;Cf;Cl;Ac;An;AaK;AaJ;Yr;a2:;Ags;Bl;Zk;MOVD	R4, 168(RSP);Cd;Af;Ad;Ae;Ac;An;MOVD	168(RSP), R4;AaK;AaJ;Yr;Cb;Aa;a3:;Vj;Aj9;Yg;SUB	$48, R9, R10;CMPW	$10, R10;Ks;Xc;Ch;a4:;Vl;Dp;Lj;Ai;Dd;CALL ·Fn27(SB);Bv;Ce;Ip;Ho;Gz;Acd;Cj;Ac;An;AaJ;Yr;Xi;Xu;AaK;a5:;CBNZW	R9, a6;Yg;CMPW	$58, R9;Vy;CMPW	$45, R9;Ku;a6:;Ag6;Aw;Ake;AfU;AsX;ADD	$1, R10, R11;Adx;MOVW	(R4)(R5), R12;Tq;Lt;ADD	R12, R12, R12;Tq;CSINC	HI, R12, R10, R12;CMPW	$8, R12;Acp;CSEL	HI, R12, R13, R12;Agk;AhN;SUB	$8, R7, R14;Cq;MOVD	(R4)(R14), R14;MOVW	R14, R15;AND	$31, R15, R15;AeW;LSL	R15, R16, R15;MOVW	R15, R17;MOVD	R17, 128(RSP);MOVW	R12, R19;ADD	R17, R19, R19;AmV;LSR	$5, R14, R21;MOVD	R21, 120(RSP);MOVW	R21, R22;ADD	R17, R22, R22;MOVD	R22, 112(RSP);ADD	$4, R22, R23;SUB	R15, R7, R24;MOVW	R24, 100(RSP);Aih;Acj;Avl;Aow;CSEL	HI, R20, R15, R20;CMPW	R23, R15;CSEL	LO, R23, R15, R15;CMPW	$32768, R15;Ti;MOVD	$65539, R23;ADD	R15, R23, R15;Ava;AdY;ADD	R20, R23, R20;Awn;AlY;Ab0;AbI;Ai5;SUB	R15, R23, R15;Df;AiU;LSL	R15, R26, R15;AhX;Ag3;Al7;Hm;LSL	R20, R26, R20;Aow;BEQ	aa;Da;a7:;AlY;AhX;CBZW	R20, a8;AdY;Ag3;Ai5;Al7;Hm;AiU;LSL	R20, R26, R20;Ab0;AbI;SUB	R15, R23, R15;Df;LSL	R15, R26, R15;Aow;BEQ	aa;a8:;AqB;Bl;Az;AqI;AqD;Ai;Am;Fg;Bv;Bk;Ci;Co;CBZW	R0, a9;So;Qc;Of;AqO;Vf;Xh;Oq;Air;CBZW	R8, ak;MOVD	R4, 176(RSP);Yz;Hr;Agb;Mz;a9:;Jy;Ki;Gc;Aq;Ac;An;AaJ;Xi;Ajq;Ak7;Ale;Agd;Acp;AeW;Acj;AiU;Fw;Fz;AaK;Fk;aa:;MOVW	R24, R7;ADD	R17, R7, R7;My;ab:;Bl;Az;ADD	$16, R12, R1;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;CBNZW	R0, ac;Jy;Ki;Gc;Vf;Eo;Ez;ac:;Re;Ak;Vf;Ad4;Abz;AaW;AbF;ad:;MOVD	160(RSP), R8;Yw;Aq;Xi;Fw;Xw;ae:;Ags;ArU;Bl;Az;Di;Ai;Am;CALL ·Fn68(SB);Bv;Bk;Ci;Co;AaI;AsE;Gc;Agc;Em;ADD	R7, R6, R7;Ao;MOVB	R0, (R4)(R7);Ek;Rf;Ao;Sh;Dh;Km;AiE;Gy;Rl;Vu;Ww;Jx;Aex;Gv;Mx;af:;Gc;Az;Ab;ag:;Bc;Au;At;ah:;As;ai:;SUB	$8, R7, R15;Df;AND	$31, R14, R14;MOVWU	R12, R17;ORR	R17<<5, R14, R14;MOVD	R14, (R4)(R15);aj:;Afs;Ey;Cb;MOVD	R12, R7;Ez;ak:;Iz;Hi;Aq;Yj;MOVD	112(RSP), R2;In;Ai;Am;Bm;Eb;Aa;Cf;Cl;Ac;An;AaK;AaJ;Xi;Ajq;Ak7;Ale;Agd;Acp;ApN;AeW;Acj;AiU;Qc;My;al:;Xu;Ej;am:;Mq;TBZ	$63, R1, an;Agw;Aq;Af;Ad;Ae;Bk;Ajt;Ajn;Vf;Ln;Abi;Agb;By;an:;ADD	R9, R10, R5;Al;Hz;Ael;Br;AeP;Ad8;Aat;BHI	al;Ej;Or

TEXT ·Fn75(SB), $112-20
Ah;Ag;Aj;Av;Bh;De;Db;Bc;Af;Ad;Ae;Ac;An;Cc;Aa;a0:;Bo;Vs;Ak;ADD	$2, R2, R7;Ao;Ml;MOVD	$65535, R8;CMPW	R8, R6;MOVD	$65535, R8;CSEL	LO, R6, R8, R8;Aro;Wm;Yz;Gu;Qf;Fz;MOVD	$8, R9;MOVD	$4, R10;Cp;a1:;Cg;MOVD	$4, R3;a2:;Bd;MOVH	R1, (R5)(R2);Ap;Aq;Ay;Ab;a3:;ADD	$16, R9, R9;AjY;Hp;a4:;Gs;Atw;Oa;Ad3;Adw;Hj;Af;Ad;Ae;An;Gl;Er;Em;Ln;Ak6;AsA;By;Aa;a5:;MOVW	(R5)(R6), R4;AnJ;SUB	$8, R4, R11;Br;Jz;CMPW	$126, R11;Vy;ADD	$1, R10, R4;CMPW	$1023, R4;BHI	a8;ADD	R2, R10, R10;Bg;MOVB	R11, (R5)(R10);Cv;a6:;MOVWU	R4, R11;Jz;CMPW	$255, R11;MOVD	$255, R12;CSEL	LO, R11, R12, R3;ADD	R10, R3, R11;ADD	$2, R11, R11;CMPW	$1024, R11;Ok;MOVW	R11, 68(RSP);Ad2;Bb;AfY;ADD	R2, R10, R6;AdS;MOVD	$126, R8;MOVB	R8, (R5)(R7);ADD	$1, R6, R7;Ao;MOVB	R3, (R5)(R7);AdV;Cm;ADD	$2, R6, R1;Ir;Ai;Am;Bm;CALL ·Fn14(SB);Fb;Aa;Bo;Lc;An;Er;Em;Ln;Ak6;Mn;a7:;Kp;Pv;Gx;Cz;Hp;Fy;Bn;a8:;Hp;Ul;Fx;Bn

TEXT ·Fn77(SB), $128-12
Ah;Ag;Aj;Bh;De;Bc;Af;Ad;Ae;Ac;Cc;Aa;a0:;Bo;Vs;Ak;Ev;Kg;Sa;Ra;AcR;Hr;MOVD	$12, R10;Ch;a1:;Gu;Ml;Wn;Sv;Ao;AaF;Gp;Gi;Kh;AaA;Ba;Ap;AbC;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Bh;Ac;a2:;AbU;Pp;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;Ob;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Es;Hh;Ca;Dc;a3:;Ap;Ab;a4:;ADD	$16, R10, R10;a5:;Atw;MOVW	R10, 80(RSP);Ba;AuZ;Atr;Oy;Bc;Af;Ad;Ae;Ac;Id;Nc;Aga;AcD;Ak6;MOVW	80(RSP), R10;Cc;Aa;a6:;MOVW	(R5)(R8), R11;ADD	R11, R10, R11;SUB	$12, R11, R12;Bt;Vb;CMPW	$126, R12;Il;SUB	$8, R11, R12;Bt;MOVW	(R5)(R12), R13;CBZW	R13, a7;AsY;Aqv;SUB	$8, R13, R6;Ak;Jp;Gp;Gi;Gf;Jo;Ba;Ap;SUB	R5, R13, R1;Gq;Ft;Gb;Ja;Ai;Am;Bm;Eb;Aa;Bo;Yo;Ad2;Bb;Dk;Aq9;Gg;MOVW	ZR, (R5)(R4);Hg;MOVW	(R5)(R4), R7;Ac;AcD;Ak6;MOVW	80(RSP), R10;Hc;Nc;a7:;Oc;Aau;Rh;Cn

TEXT ·Fn78(SB), $16-12
Ah;Ag;MOVD	$6374552, R0;Ew;Ab

TEXT ·Fn80(SB), $80-28
Ah;Ag;Aj;Av;Bx;Bh;Bo;Qe;Eo;Cn;a0:;Nl;a1:;Ba;Sx;Vg;Sp;Bc;Af;Ad;Ae;Ac;Qn;Bf;Jr;Vc;Cc;Aa;a2:;Ix;Vw;Tf;Rd;Bg;Aw;Gh;Ig;Rr;Tj;Hx;Jb;Ch;a3:;Hx;Jb;Uv;a4:;Zj;Pu;Lr;Cu;a5:;Ap;Cr;Bw;Ab;a6:;Te;Vi;Yi;Mw;Tk;Ii;Ar;Mk;Ap;Rp;Tv;Bw;Ab;a7:;Ap;Be;Bw;Ab

TEXT ·Fn82(SB), $16-12
Ah;Ag;Be;Ew;Ab

TEXT ·Fn83(SB), $16-12
Ah;Ag;Aj;Ab

TEXT ·Fn84(SB), $16-20
Ah;Ag;Aj;Av;Be;Ay;Ab

TEXT ·Fn85(SB), $16-20
Ah;Ag;Aj;Av;Bx;Ab

TEXT ·Fn87(SB), $128-28
Ah;Ag;Aj;Av;Bx;Bh;De;Bc;Af;Ad;Ae;Ac;An;Bf;Cc;Aa;a0:;Bo;Gu;Qf;Ev;Je;Bn;a1:;Ac;Ir;Nu;Hc;Ey;Bf;Er;a2:;Agt;Ba;AuX;Hj;Gs;Bc;Af;Ad;Ae;Ac;An;Bf;Gl;Er;Em;Nu;Cc;Aa;a3:;CBNZW	R7, a4;Fz;Ch;a4:;En;Az;Ib;Afr;Ai;Am;Im;Bv;Bk;Xl;Kk;Gz;Jm;Aq;Ac;An;Bf;Nu;Xw;Er;a5:;AhN;Rf;Ao;Xx;Cv;a6:;Ac;An;Li;Ry;Nu;Ey;Bf;a7:;Ba;TBZ	$63, R4, a8;Oy;Bc;Af;Ad;Ae;Ac;An;Bf;Id;Er;Ry;Nu;Cc;Aa;a8:;Mm;Ba;Ap;Aay;Aao;BHS	b4;Eh;Dg;He;Dz;BNE	b3;Bs;Di;Bp;Aa;Bz;Bh;Fm;Aa5;CBNZW	R2, a9;Eo;Dw;a9:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;Fm;aa:;CBNZW	R6, a6;Ac;An;Li;Nu;Ey;Bf;ab:;Ev;CMPW	$47, R7;BNE	am;Rf;Ao;Mm;Ba;Ap;Aay;Aao;BHS	b2;Eh;Dg;He;Dz;BNE	b1;Xx;Bs;Di;Bp;Aa;Bz;Gg;Et;Dk;CMPW	$47, R5;BEQ	aw;CMPW	$42, R5;BNE	al;Qo;Ez;ac:;Kl;Fl;ad:;MOVW	R1, 72(RSP);Lo;TBZ	$63, R5, ae;Un;Bq;Af;Ad;Ae;Qo;Ru;Gg;Ea;Aa;ae:;Md;Aa6;Dh;Cm;AiC;Oo;BHS	au;Ij;Bu;He;Ep;BNE	at;Bs;Ac;Di;Bp;Aa;Bz;Bh;Mx;af:;Hc;ag:;Oa;TBZ	$63, R1, ah;AcI;Af;Ad;Ae;In;By;Aa;ah:;Gg;Et;CMPW	$42, R5;Pt;Le;Ga;AdW;Dy;Aaz;Oo;Aae;Rg;Bu;Hd;Ei;Aah;Bs;Ac;Di;Bp;Aa;Bz;Gg;Et;Dk;CMPW	$47, R5;Ku;Fk;ai:;Ai9;AuK;Wr;BLO	ac;CBZW	R5, ao;Ah5;BEQ	ac;Kl;Qo;Ez;aj:;Le;Ga;Lo;Cm;Hy;Gk;Aad;Ij;Bu;Hd;Ei;Rn;Bs;Ac;Di;Bp;Aa;Bz;AgB;AgE;Dk;Kh;MOVB	R7, (R3)(R5);Fm;ArK;MOVW	l2+16(FP), R1;CBZW	R1, ak;Ac;Ir;Nu;Hc;Ey;Bf;Er;Bn;ak:;CMPW	$47, R7;Gv;JMP	an;al:;Be;Bw;Ab;am:;Ap;AeX;Bw;Ab;an:;Dy;Qo;AND	$1, R1, R1;Wp;MOVD	$2, R1;Di;CSEL	NE, R1, R2, R0;Bw;Ab;ao:;An;Qd;Nu;Hp;Ut;Ac;Ey;Bf;Bn;ap:;Aq;Au;At;aq:;As;ar:;Aq;Au;At;as:;As;at:;Aq;Bq;Au;At;au:;As;av:;Afs;aw:;Zg;TBZ	$63, R1, ax;Un;Af;Ad;Ae;Ru;Gg;By;Aa;ax:;Le;Ga;AdW;Dy;Aaz;Oo;BHS	b0;Rg;Bu;Hd;Ei;BNE	az;Bs;Ac;Di;Bp;Aa;Bz;Gg;Et;Ai9;AuK;Io;Wr;BLO	ay;Ah5;BEQ	ay;CBNZW	R5, av;ay:;An;At0;Nb;MOVB	R10, (R3)(R9);Ac;Qd;Nu;Nk;Ut;Ey;Bf;Bn;az:;Aq;Au;At;b0:;As;b1:;Ca;Bq;Au;At;b2:;As;b3:;Ca;Bq;Au;At;b4:;As;Ct

TEXT ·Fn89(SB), $96-20
Ah;Ag;Aj;Cl;Dv;Cd;Af;Ad;Ae;Ac;Cb;Aa;a0:;Cf;Fe;Us;Ac5;Aer;Eo;Bn;a1:;Bl;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Ac;Fw;El;a2:;Aet;Lq;Ak;Nj;Dq;a3:;Gn;Aom;Il;Lq;Ak;No;Bl;Az;Jn;Gy;Kt;Ex;Bu;Jx;Ec;Jd;Nj;Bs;Bi;Bp;Aa;Bz;Xn;Et;Dk;Ah9;Ge;Cb;Be;Ch;a4:;Ac;Hn;Al;Ga;Lo;Cm;Hy;Gk;Ol;Ij;Bu;Nm;Ep;Jl;Cx;Cw;Aa;Dx;Ac;AbJ;Bj;Bh;AiX;Arl;Uj;AfK;Aol;Hv;Jr;Aa4;Ba;Ap;Ty;Lx;Mr;Eh;Dg;He;Dz;Ke;Bs;Bi;Bp;Bk;Ci;El;Ll;SUB	$48, R4, R4;Ap5;CMPW	$10, R4;Aav;a5:;MOVD	R6, 168(R3);Ay;Ab;a6:;Ap;Cr;Ay;Ab;a7:;Az;Be;Ay;Ab;a8:;Ca;Bq;Au;At;a9:;As;aa:;Aq;Bq;Au;At;ab:;As;ac:;Aq;Bc;Au;At;ad:;As;ae:;Ac;Mc;Ee;Cz;Jv;af:;Bl;TBZ	$63, R3, ag;Gm;Cd;Af;Ad;Ae;Ac;Ds;El;Mc;Cb;Aa;ag:;No;Bl;Az;Jn;Gy;Aaa;Ex;Bu;Jx;Ec;BNE	aj;Bs;Di;Bp;Aa;Bz;Bh;El;Aa5;CBNZW	R2, ah;Eo;My;ah:;En;Az;Ib;Ai;Am;Im;Bv;Bk;Ci;Co;Gz;Jm;Aq;Cz;Dc;El;ai:;Aes;Ac;Ir;Iq;Fo;Cs;aj:;Aq;Bc;Au;At;ak:;As;Ct

TEXT ·Fn9(SB), $80-20
Ah;Ag;Aj;Kj;Bz;AcJ;AeV;Cn;a0:;Ii;a1:;Ht;AuU;MOVW	R1, 60(RSP);MOVW	R4, 56(RSP);Cy;Af;Ad;Ae;MOVW	60(RSP), R1;Afb;MOVW	56(RSP), R4;Fu;Aa;a2:;Fe;Vp;Fa;An5;Dp;Ca;Ay;Ab

TEXT ·Fn90(SB), $16-12
Ah;Ag;MOVD	$6753540, R0;Ew;Ab

TEXT ·Fn92(SB), $16-12
Ah;Ag;MOVD	$6756276, R0;Ew;Ab

TEXT ·Fn94(SB), $64-12
Ah;Ag;Lc;Rb;Af;Ad;Ae;By;Aa;a0:;Ze;Az;App;Ic;Ai;Am;Fg;Bv;Bk;Ci;Co;On;Mh;Ae1;Abl;Be;Bn;a1:;AbM;Ar;MOVD	$132, R2;AaR;Tb;a2:;AtT;Agy;Km;Ew;Ab

TEXT ·Fn96(SB), $144-36
Ah;Ag;Aj;Av;Bx;Hs;Abx;AtS;Io;Amb;Fx;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Za;Ng;Aa;a0:;Xk;Ny;Akd;MOVW	(R8)(R9), R10;CMPW	R10, R4;Lu;ADD	$8, R1, R10;Bg;AjK;Nn;JMP	as;a1:;Iu;a2:;ADD	$12, R1, R11;Br;MOVW	(R8)(R11), R8;Ih;Sd;Avr;CMP	R11, R8;Aad;ADD	R8<<4, R7, R7;AoJ;Aq3;CMP	R8, R7;Rn;Adw;Cx;Cw;Aa;Dx;Af9;Apf;AlN;Al;MOVBU	(R2)(R5), R6;Io;Rq;Jj;MOVW	l2+16(FP), R8;Cp;a3:;Za;MOVW	l2+16(FP), R8;ADD	R8, R6, R9;Aw;Ao7;AhR;Cg;Dt;a4:;AtP;ADD	R8, R6, R9;Aw;Ao7;CMPW	$1, R9;Ke;Ac;AmG;Aw;MOVW	(R2)(R9), R10;Ih;Sd;Avr;CMP	R11, R10;BHS	ao;ADD	R10<<4, R7, R7;AoJ;MOVD	Ty3(SB), R10;CMP	R10, R7;Aag;Ate;Aj1;AaZ;Cx;Cw;Ce;Do;Eq;An3;Ac;Td;Al;Ni;Be;Ez;a5:;Be;a6:;Qr;CMPW	R1, R0;Il;Cj;Ow;Ee;Adp;AtP;Ox;Dt;a7:;MOVW	l2+16(FP), R1;ADD	$14, R1, R1;Ar;Ao8;CBNZW	R1, a9;Cj;Ox;a8:;Sd;Be;AgC;Ab;a9:;MOVD	$14, R0;aa:;Ac;Ii;Ar;MOVH	R0, (R3)(R1);Lg;Cr;AgC;Ab;ab:;MOVB	R1, (R2)(R5);Nk;Fo;Fu;It;Dw;ac:;Ac;Fm;Adm;ad:;Ba;TBZ	$63, R4, ae;Alj;MOVD	R3, 120(RSP);Cj;Bc;Af;Ad;Ae;Ac;Ce;Ajj;Fm;Cc;Adm;ae:;Lz;AfM;AtO;Pv;BEQ	af;Fd;CMPW	R7, R0;Wa;Be;Mx;af:;ADD	$1, R0, R7;Mf;Fd;ag:;Ga;Ba;Lg;LDP	40(R2), (R4, R9);Aan;Aab;Gd;Bu;Jx;Ec;BNE	al;Alj;Bs;Cj;Bi;Bp;Aa;Bz;Bh;Gl;Ga;Ba;Ap;Ty;Gk;Aaa;Gd;Bu;Mg;Ei;BNE	aj;Cx;Ac;Cw;Ce;Do;Eq;CBZW	R0, ac;My;ah:;Cj;Ow;Ee;Adp;AtP;Ox;Dt;ai:;Adm;Cu;aj:;Aq;Au;At;ak:;As;al:;Aq;Bc;Au;At;am:;As;an:;Mf;Afg;Au;At;ao:;As;ap:;Mf;Fy;Au;At;aq:;As;ar:;Ac;An;Qi;Nx;Acu;Act;MOVD	R7, R11;MOVD	R3, R8;Bf;Xw;Za;as:;Alm;Ih;TBZ	$63, R7, at;AqW;Fx;Af;Ad;Ae;Ac;An;Bf;Fr;Nx;Za;MOVD	128(RSP), R8;Acu;Act;Ak5;Ng;Aa;at:;MOVW	(R8)(R10), R8;Ih;Sd;LDP	40(R0), (R7, R12);CMP	R12, R8;BHS	av;ADD	R8<<4, R7, R7;AoJ;MOVD	Ty0(SB), R8;CMP	R8, R7;BNE	au;Bs;Bi;Bp;Aa;Bz;Nd;Et;Dk;Fq;Kp;AtO;Aat;BEQ	ar;Ac;An;Qi;Nx;Acu;MOVD	R3, R8;AcP;Bf;Xw;Za;Bn;au:;Mf;Fy;Au;At;av:;As;Ct

TEXT ·Fn97(SB), $16-20
Ah;Ag;Aj;AgK;CMPW	$15, R2;Wg;SUB	$58, R1, R2;CMPW	$39, R2;Wc;Bd;MOVD	$541165879423, R3;LSR	R2, R3, R2;TBNZ	$0, R2, a1;a0:;SUB	$123, R1, R1;CMPW	$4, R1;Aav;Ay;Ab;a1:;Cr;Ay;Ab

TEXT ·Fn98(SB), $16-20
Ah;Ag;Aj;Av;Bz;Qz;AaB;Nz;Kz;ADD	$1, R1, R4;Bb;AaB;ADD	$1, R2, R5;Al;Kz;ADD	$2, R1, R4;Bb;AaB;ADD	$2, R2, R5;Al;Kz;ADD	$3, R1, R1;Ar;Ao8;ADD	$3, R2, R2;Bd;MOVB	R1, (R3)(R2);AeZ;Ay;Ab

TEXT ·Fn99(SB), $16-20
Ah;Ag;Aj;Av;Bx;Jq;Qz;MOVW	ZR, (R0)(R4);AbW;AgD;AiK;Ao1;Amf;Bj;AiK;ADD	$1, R1, R4;Bb;Ao1;ADD	$2, R2, R3;Bj;AiK;ADD	$2, R1, R4;Bb;Ao1;ADD	$3, R2, R2;Bd;MOVBU	(R0)(R2), R2;ADD	$3, R1, R1;Ar;Ao0;a0:;Ab

// gcasmABI0Keep: asm references forcing ABI0 wrappers for the
// pure-Go fallback fns, so cross-chunk direct CALLs link.
TEXT ·gcasmABI0Keep(SB), NOSPLIT, $0-0
JMP ·Fn150(SB)

// Cross-chunk trampolines: local ABI0 entry points the fallback
// bodies' Go calls bind to; each tail-jumps to the remote fn's spelled
// symbol (no //go:linkname pull of an asm-referenced symbol).
TEXT ·Fn344(SB), NOSPLIT, $0-24
JMP Fn344(SB)

TEXT ·Fn143_jtpc(SB), NOSPLIT|NOFRAME, $0-8
MOVD $·Fn143(SB), R0;MOVD R0, ret+0(FP);RET
