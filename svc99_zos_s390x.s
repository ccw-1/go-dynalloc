#include "textflag.h"

// func svc99(pptr uintptr, dsa uintptr) uintptr
//
// Issues SVC 99 (DYNALLOC). R1 points to the S99RB pointer word below the
// 2 GB bar; R13 points to a 72-byte save area below the bar. Go uses R13
// for g, so g, R14, and R15 are preserved across the supervisor call.
TEXT ·svc99(SB), NOSPLIT|NOFRAME, $0-24
	MOVD g, R8         // save g (R13)
	MOVD R14, R9       // save link register
	MOVD R15, R10      // save frame/scratch register
	MOVD pptr+0(FP), R1
	MOVD dsa+8(FP), g  // R13 = 31-bit save area
	SYSCALL $99
	MOVD R15, R7       // SVC 99 return code
	MOVD R8, g         // restore g (R13)
	MOVD R9, R14
	MOVD R10, R15
	MOVD R7, ret+16(FP)
	RET
