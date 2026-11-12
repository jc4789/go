// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func rawSyscall(n, a1, a2, a3, a4, a5 uintptr) int64
// A Nocturne system call: a C call of slot n of the entry image, 16 bytes
// each, with the arguments in DI, SI, DX, CX and R8. AX returns the result,
// or a negated Nocturne result code. The slot uses CX, R10 and R11, and of
// the stack only its return address.
TEXT ·rawSyscall(SB),NOSPLIT,$0-56
	MOVQ	n+0(FP), AX
	SHLQ	$4, AX
	ADDQ	runtime·nocturneEntry(SB), AX
	MOVQ	a1+8(FP), DI
	MOVQ	a2+16(FP), SI
	MOVQ	a3+24(FP), DX
	MOVQ	a4+32(FP), CX
	MOVQ	a5+40(FP), R8
	CALL	AX
	MOVQ	AX, ret+48(FP)
	RET
