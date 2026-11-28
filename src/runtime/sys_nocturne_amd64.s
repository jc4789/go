// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// AMD64, Nocturne：契約の関数を C の呼び方で呼ぶ所（contract_nocturne.go）、during call のコールバックの入口、中核の
// ライブラリーが作るスレッドの最初の関数（os_nocturne.go）。
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// func contractCallC()
// DI が指す contractFrame の呼び出し：stack の words 語を呼ぶ時のスタックに写し、浮動小数点の引数を X0〜X7、整数と
// アドレスの引数を DI、SI、DX、CX、R8、R9 に置いて fn を呼び、AX を ret、X0 を fret に書く。asmcgocall がスレッドの
// スタックの上で、16 byte に揃えて呼ぶ（入口の SP は 8 余る）。C の呼び方で残すべき BX に枠の番地を持ち、BP で
// 自分のフレームを指す（スタックの引数の分だけ SP が動くので、戻る時は BP から戻す）。
TEXT runtime·contractCallC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12		// SP は 16 に揃う
	MOVQ	DI, BX

	// スタックの引数：words 語をスタックの低い番地から置き、SP を 16 に揃える。
	MOVQ	contractFrame_words(BX), CX
	MOVQ	CX, AX
	SHLQ	$3, AX
	SUBQ	AX, SP
	ANDQ	$~15, SP
	MOVQ	contractFrame_stack(BX), SI
	MOVQ	SP, DI
	CLD
	REP;	MOVSQ

	MOVQ	(contractFrame_floats+0*8)(BX), X0
	MOVQ	(contractFrame_floats+1*8)(BX), X1
	MOVQ	(contractFrame_floats+2*8)(BX), X2
	MOVQ	(contractFrame_floats+3*8)(BX), X3
	MOVQ	(contractFrame_floats+4*8)(BX), X4
	MOVQ	(contractFrame_floats+5*8)(BX), X5
	MOVQ	(contractFrame_floats+6*8)(BX), X6
	MOVQ	(contractFrame_floats+7*8)(BX), X7
	MOVQ	(contractFrame_ints+0*8)(BX), DI
	MOVQ	(contractFrame_ints+1*8)(BX), SI
	MOVQ	(contractFrame_ints+2*8)(BX), DX
	MOVQ	(contractFrame_ints+3*8)(BX), CX
	MOVQ	(contractFrame_ints+4*8)(BX), R8
	MOVQ	(contractFrame_ints+5*8)(BX), R9
	MOVQ	contractFrame_fn(BX), R10
	MOVL	$8, AX		// 可変長の引数の関数に渡すベクターのレジスターの数の上限（ほかの関数は読まない）
	CALL	R10
	MOVQ	AX, contractFrame_ret(BX)
	MOVQ	X0, contractFrame_fret(BX)

	LEAQ	-16(BP), SP
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET

// func contractCallbackC()
// contractCallC と同じ呼び出しで、呼ぶ間 M の contractFrame を DI の枠にする。前の値は C のスタックに残し、戻ると戻す
// （コールバックの中の Go が、コールバックを持つ関数をもう一度呼ぶ入れ子）。cgocall の asmcgocall がスレッドの
// スタックの上で呼ぶ（g は g0）。
TEXT runtime·contractCallbackC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	get_tls(CX)
	MOVQ	g(CX), AX
	MOVQ	g_m(AX), BX
	PUSHQ	(m_mOS+mOS_contractFrame)(BX)	// SP は 16 に揃う
	MOVQ	DI, (m_mOS+mOS_contractFrame)(BX)
	CALL	runtime·contractCallC(SB)
	POPQ	(m_mOS+mOS_contractFrame)(BX)
	POPQ	BX
	POPQ	BP
	RET

// during call のコールバックの入口：C の関数として、contractCallC が呼んだ関数の中から、同じスレッドで呼ばれる。AX に
// 入口の番号を置いて contractCallbackEntry へ跳ぶ。
TEXT runtime·contractCallback0(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$0, AX
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback1(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$1, AX
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback2(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$2, AX
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback3(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$3, AX
	JMP	runtime·contractCallbackEntry(SB)

// 入口の共通の部分：呼ばれた時のレジスターと、スタックの引数の先頭（戻りの番地の次）を contractCallbackArgs に書き、
// cgocallback で呼んだゴルーチンのスタックへ戻って contractCallbackDispatch を呼ぶ。振り分けが書いた ret を AX、fret を
// X0 に置いて C へ戻る。入口の SP は 8 余り、残すレジスターを退避した後の SP も 8 余るので、枠の大きさ
// （24 + contractCallbackArgs__size = 184）を引くと 16 に揃う。
TEXT runtime·contractCallbackEntry(SB),NOSPLIT|NOFRAME,$0
	LEAQ	8(SP), R10
	PUSH_REGS_HOST_TO_ABI0()
	SUBQ	$(24+contractCallbackArgs__size), SP
	MOVQ	AX, (24+contractCallbackArgs_index)(SP)
	MOVQ	DI, (24+contractCallbackArgs_regs+contractRegs_ints+0*8)(SP)
	MOVQ	SI, (24+contractCallbackArgs_regs+contractRegs_ints+1*8)(SP)
	MOVQ	DX, (24+contractCallbackArgs_regs+contractRegs_ints+2*8)(SP)
	MOVQ	CX, (24+contractCallbackArgs_regs+contractRegs_ints+3*8)(SP)
	MOVQ	R8, (24+contractCallbackArgs_regs+contractRegs_ints+4*8)(SP)
	MOVQ	R9, (24+contractCallbackArgs_regs+contractRegs_ints+5*8)(SP)
	MOVQ	X0, (24+contractCallbackArgs_regs+contractRegs_floats+0*8)(SP)
	MOVQ	X1, (24+contractCallbackArgs_regs+contractRegs_floats+1*8)(SP)
	MOVQ	X2, (24+contractCallbackArgs_regs+contractRegs_floats+2*8)(SP)
	MOVQ	X3, (24+contractCallbackArgs_regs+contractRegs_floats+3*8)(SP)
	MOVQ	X4, (24+contractCallbackArgs_regs+contractRegs_floats+4*8)(SP)
	MOVQ	X5, (24+contractCallbackArgs_regs+contractRegs_floats+5*8)(SP)
	MOVQ	X6, (24+contractCallbackArgs_regs+contractRegs_floats+6*8)(SP)
	MOVQ	X7, (24+contractCallbackArgs_regs+contractRegs_floats+7*8)(SP)
	MOVQ	R10, (24+contractCallbackArgs_regs+contractRegs_stack)(SP)
	MOVQ	$0, (24+contractCallbackArgs_regs+contractRegs_ret)(SP)
	MOVQ	$0, (24+contractCallbackArgs_regs+contractRegs_fret)(SP)
	LEAQ	24(SP), AX
	MOVQ	$0, 16(SP)	// context
	MOVQ	AX, 8(SP)	// frame（contractCallbackArgs の番地）
	LEAQ	·contractCallbackDispatch<ABIInternal>(SB), BX	// cgocallback は ABIInternal の入口を取る
	MOVQ	BX, 0(SP)
	CALL	·cgocallback(SB)
	MOVQ	(24+contractCallbackArgs_regs+contractRegs_ret)(SP), AX
	MOVQ	(24+contractCallbackArgs_regs+contractRegs_fret)(SP), X0
	ADDQ	$(24+contractCallbackArgs__size), SP
	POP_REGS_HOST_TO_ABI0()
	RET

// 中核のライブラリーが作ったスレッドの最初の関数（newosproc の n_thread_create）。C の関数 void (void *m) として、
// DI に m を受けて呼ばれる。スタックはそのスレッドのもので（mStackIsSystemAllocated）、FS は中核のライブラリーが
// 作った区画を指し、g の場所（-8(FS)、プログラムの TLS）はもうある。mstart は M が終わると戻るので、C の呼び方で
// 残すレジスターを戻して C へ戻り、中核のライブラリーがスレッドを終える。
TEXT runtime·tstart_nocturne(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()

	MOVQ	m_g0(DI), DX	// g0
	get_tls(CX)
	MOVQ	DX, g(CX)

	CALL	runtime·mstart(SB)

	POP_REGS_HOST_TO_ABI0()
	RET
