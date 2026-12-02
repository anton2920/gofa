/* From "textflag.h". */
#define NOSPLIT	4

/* func CMPXCHGQ(addr *uint64, old uint64, new uint64) (swapped bool) */
TEXT ·CMPXCHGQ(SB), NOSPLIT, $0-25
	MOVQ	addr+0(FP), BX
	MOVQ	old+8(FP), AX
	MOVQ	new+16(FP), CX
	LOCK
	CMPXCHGQ	CX, 0(BX)
	SETEQ	swapped+24(FP)
	RET
