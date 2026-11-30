// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// AMD64, Nocturne：Go と Go の外のコードの境。契約の関数を呼ぶ所（contract_nocturne.go）、during call のコールバックの
// 入口、中核のライブラリーが作るスレッドの最初の関数（os_nocturne.go）。どれも Nocturne の関数の呼び方（Nocturne の
// docs/nocturne-native-abi.md の §0「関数の呼び方」）で呼び、呼ばれる：
//
//	整数とアドレスの引数   AX、DX、DI、SI、R8、R9（この順）。結果は AX
//	浮動小数点の引数       X0 から順に（下の 64 bit）。結果は X0
//	スタックの引数         8 byte の欄を、最初の物を一番低い番地に置く（呼ばれた側の入口で 8(SP)）。呼ぶ側が片付ける
//	保たれるレジスター     BX、BP、R12〜R15。ベクターのレジスターは保たれない
//	CX、R11               引数にも結果にも使わない一時の値。R10 も、カーネルへ入る関数のほかでは一時の値
//
// call の直前に SP は 16 の倍数で、SP より下のメモリは使わない（red zone は無い）。可変長の引数はレジスターの数を AL で
// 渡さない（可変の部分は全部スタックに置く）。
//
// contractFrame と contractRegs（zcontract_nocturne.go）の ints[i] は i 番目の整数とアドレスの引数、floats[i] は i 番目の
// 浮動小数点の引数で、ここで §0 のレジスターに置く。
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// func contractCallC()
// §0 の関数 void contractCallC(struct contractFrame *frame)：AX が指す枠の呼び出しをする。stack の words 語を呼ぶ時の
// スタックに写し、浮動小数点の引数を X0〜X7、整数とアドレスの引数を AX、DX、DI、SI、R8、R9 に置いて fn を呼び、AX を
// ret、X0 を fret に書く。asmcgocall がスレッドのスタックの上で、16 byte に揃えて呼ぶ（入口の SP は 8 余る）。保たれる
// BX に枠の番地を持ち、BP で自分のフレームを指す（スタックの引数の分だけ SP が動くので、戻る時は BP から戻す）。
TEXT runtime·contractCallC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12		// SP は 16 に揃う
	MOVQ	AX, BX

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
	MOVQ	contractFrame_fn(BX), R11
	MOVQ	(contractFrame_ints+0*8)(BX), AX
	MOVQ	(contractFrame_ints+1*8)(BX), DX
	MOVQ	(contractFrame_ints+2*8)(BX), DI
	MOVQ	(contractFrame_ints+3*8)(BX), SI
	MOVQ	(contractFrame_ints+4*8)(BX), R8
	MOVQ	(contractFrame_ints+5*8)(BX), R9
	CALL	R11
	MOVQ	AX, contractFrame_ret(BX)
	MOVQ	X0, contractFrame_fret(BX)

	LEAQ	-16(BP), SP
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET

// func contractCallbackC()
// contractCallC と同じ §0 の関数（枠は AX）で、呼ぶ間 M の contractFrame をその枠にする。前の値は C のスタックに残し、
// 戻ると戻す（コールバックの中の Go が、コールバックを持つ関数をもう一度呼ぶ入れ子）。cgocall の asmcgocall がスレッドの
// スタックの上で呼ぶ（g は g0）。M は保たれる BX に持ち、AX は枠のまま contractCallC に渡す。
TEXT runtime·contractCallbackC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	get_tls(CX)
	MOVQ	g(CX), BX
	MOVQ	g_m(BX), BX
	PUSHQ	(m_mOS+mOS_contractFrame)(BX)	// SP は 16 に揃う
	MOVQ	AX, (m_mOS+mOS_contractFrame)(BX)
	CALL	runtime·contractCallC(SB)
	POPQ	(m_mOS+mOS_contractFrame)(BX)
	POPQ	BX
	POPQ	BP
	RET

// during call のコールバックの入口：§0 の関数として、contractCallC が呼んだ関数の中から、同じスレッドで呼ばれる。
// 引数のレジスターに触れずに、引数にも結果にも使わない R11 に入口の番号を置いて contractCallbackEntry へ跳ぶ。
TEXT runtime·contractCallback0(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$0, R11
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback1(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$1, R11
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback2(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$2, R11
	JMP	runtime·contractCallbackEntry(SB)
TEXT runtime·contractCallback3(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$3, R11
	JMP	runtime·contractCallbackEntry(SB)

// 入口の共通の部分：入口の番号（R11）、呼ばれた時の引数のレジスター（AX、DX、DI、SI、R8、R9 と X0〜X7）、スタックの
// 引数の先頭（戻りの番地の次）を contractCallbackArgs に書き、cgocallback で呼んだゴルーチンのスタックへ戻って
// contractCallbackDispatch を呼ぶ。振り分けが書いた ret を AX、fret を X0 に置いて C へ戻る。保たれるレジスターは
// PUSH_REGS_HOST_TO_ABI0 が保存して戻す。入口の SP は 8 余り、保存した後の SP も 8 余るので、枠の大きさ
// （24 + contractCallbackArgs__size = 168）を引くと 16 に揃う。
TEXT runtime·contractCallbackEntry(SB),NOSPLIT|NOFRAME,$0
	LEAQ	8(SP), R10
	PUSH_REGS_HOST_TO_ABI0()
	SUBQ	$(24+contractCallbackArgs__size), SP
	MOVQ	AX, (24+contractCallbackArgs_regs+contractRegs_ints+0*8)(SP)
	MOVQ	DX, (24+contractCallbackArgs_regs+contractRegs_ints+1*8)(SP)
	MOVQ	DI, (24+contractCallbackArgs_regs+contractRegs_ints+2*8)(SP)
	MOVQ	SI, (24+contractCallbackArgs_regs+contractRegs_ints+3*8)(SP)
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
	MOVQ	R11, (24+contractCallbackArgs_index)(SP)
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

// 中核のライブラリーが作ったスレッドの最初の関数（newosproc の n_thread_create）。§0 の関数 void (void *m) として、
// AX に m を受けて呼ばれる。スタックはそのスレッドのもので（mStackIsSystemAllocated）、FS は中核のライブラリーが
// 作った区画を指し、g の場所（-8(FS)、プログラムの TLS）はもうある。mstart は M が終わると戻るので、保たれる
// レジスターを戻して中核のライブラリーへ戻り、中核のライブラリーがスレッドを終える。
TEXT runtime·tstart_nocturne(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()

	MOVQ	m_g0(AX), DX	// g0
	get_tls(CX)
	MOVQ	DX, g(CX)

	CALL	runtime·mstart(SB)

	POP_REGS_HOST_TO_ABI0()
	RET
