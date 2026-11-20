// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls for AMD64, Nocturne.
// A call is a C call of a slot of the entry image, N_ENTRY_SLOT_BYTES each,
// in the order of the calls' numbers (common/abi.h of Nocturne): the
// arguments in DI, SI, DX, CX and R8, the result (or a negated Nocturne
// result code) in AX. A slot that enters the kernel uses CX, R10 and R11, and
// of the stack only its return address.
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

#define SYS_EXIT		0
#define SYS_YIELD		28
#define SYS_THREAD_EXIT		47
#define SYS_THREAD_ID		50
#define N_ENTRY_CLOCK_MONOTONIC	480
#define N_ENTRY_CLOCK_WALL	482

// The address of a slot, into a register.
#define SLOT(n, reg) \
	MOVQ	runtime·nocturneEntry(SB), reg \
	ADDQ	$((n)*16), reg

// func syscall5(n, a1, a2, a3, a4, a5 uintptr) int64
TEXT runtime·syscall5(SB),NOSPLIT,$0-56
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

// Ends the whole app, from any of its threads.
TEXT runtime·exit(SB),NOSPLIT,$0-4
	MOVL	code+0(FP), DI
	SLOT(SYS_EXIT, AX)
	CALL	AX
	INT	$3
	JMP	0(PC)

// func exitThread(wait *atomic.Uint32)
TEXT runtime·exitThread(SB),NOSPLIT,$0-8
	MOVQ	wait+0(FP), AX
	SLOT(SYS_THREAD_EXIT, BX)
	// We're done using the stack: a jump, as a call would write to it.
	// The slot's SYSCALL does not come back.
	MOVL	$0, (AX)
	JMP	BX

// A clock of the entry image in AX, returning in AX. It is C code: it runs on
// the scheduler's stack, as it may want more than a goroutine's can spare,
// with that stack aligned. C keeps R12.
TEXT runtime·nocturneClockCall(SB),NOSPLIT|NOFRAME,$0
	MOVQ	SP, R12
	get_tls(CX)
	MOVQ	g(CX), BX
	MOVQ	g_m(BX), DX
	CMPQ	BX, m_curg(DX)
	JNE	onstack
	MOVQ	m_g0(DX), DX
	MOVQ	(g_sched+gobuf_sp)(DX), SP
onstack:
	ANDQ	$~15, SP
	CALL	AX
	MOVQ	R12, SP
	RET

// func nanotime1() int64
TEXT runtime·nanotime1(SB),NOSPLIT,$0-8
	SLOT(N_ENTRY_CLOCK_MONOTONIC, AX)
	CALL	runtime·nocturneClockCall(SB)
	MOVQ	AX, ret+0(FP)
	RET

// func nocturneWall() int64
TEXT runtime·nocturneWall(SB),NOSPLIT,$0-8
	SLOT(N_ENTRY_CLOCK_WALL, AX)
	CALL	runtime·nocturneClockCall(SB)
	MOVQ	AX, ret+0(FP)
	RET

TEXT runtime·osyield(SB),NOSPLIT,$0
	SLOT(SYS_YIELD, AX)
	CALL	AX
	RET

// set tls base to DI
// The FS base belongs to the thread, which writes it itself.
TEXT runtime·settls(SB),NOSPLIT,$0
	ADDQ	$8, DI	// g は -8(FS)（cmd/link の Tlsoffset）
	WRFSBASEQ	DI
	RET

// The first instruction of a thread made by newosproc. The kernel starts
// it on a stack of its own with DI = fn (an ABI0 function) and SI = m.
TEXT runtime·tstart_nocturne(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	MOVQ	DI, R12	// fn
	MOVQ	SI, R13	// m

	LEAQ	m_tls(R13), DI
	CALL	runtime·settls(SB)

	SLOT(SYS_THREAD_ID, AX)
	CALL	AX
	MOVQ	AX, m_procid(R13)

	MOVQ	m_g0(R13), R9
	get_tls(CX)
	MOVQ	R9, g(CX)
	MOVQ	R9, R14	// set g register
	MOVQ	$0, BP

	CALL	R12

	// mstart returns when an M on a system stack exits.
	SLOT(SYS_THREAD_EXIT, AX)
	CALL	AX
	INT	$3
	JMP	0(PC)
