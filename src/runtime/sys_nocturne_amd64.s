// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

// Go と Go の外のコードの境（Nocturne の docs/nocturne-native-abi.md の §0「関数の呼び方」）：
//
//	整数の引数        AX、DX、DI、SI、R8、R9。整数の結果は AX、DX、DI、SI
//	ベクターの引数    Y0〜Y15。結果は Y0（と Y1）
//	スタックの引数    8 byte の欄を、最初の物を一番低い番地に置く。呼ぶ側が片付ける
//	保たれる物        BX、BP、R12〜R15
//
// call の直前に SP は 16 の倍数で、SP より下の記憶は使わない（red zone は無い）。

// func ncallC()
// §0 の関数 void ncallC(struct ncall *c)（call_nocturne.go）：stack の words 語を呼ぶ時のスタックに写し、引数を
// レジスターに置いて fn を呼び、結果を書く。g0 のスタックで呼ばれる。保たれる BX に c を、R12 に vec を持ち、BP で自分の
// フレームを指す（スタックの引数の分だけ SP が動くので、戻る時は BP から戻す）。
TEXT runtime·ncallC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	MOVQ	AX, BX

	MOVQ	ncall_words(BX), CX
	MOVQ	CX, AX
	SHLQ	$3, AX
	SUBQ	AX, SP
	ANDQ	$~15, SP
	MOVQ	ncall_stack(BX), SI
	MOVQ	SP, DI
	CLD
	REP;	MOVSQ

	MOVQ	ncall_vec(BX), R12
	TESTQ	R12, R12
	JZ	ints
	VMOVDQU	(ncallVec_args+0*32)(R12), Y0
	VMOVDQU	(ncallVec_args+1*32)(R12), Y1
	VMOVDQU	(ncallVec_args+2*32)(R12), Y2
	VMOVDQU	(ncallVec_args+3*32)(R12), Y3
	VMOVDQU	(ncallVec_args+4*32)(R12), Y4
	VMOVDQU	(ncallVec_args+5*32)(R12), Y5
	VMOVDQU	(ncallVec_args+6*32)(R12), Y6
	VMOVDQU	(ncallVec_args+7*32)(R12), Y7
	VMOVDQU	(ncallVec_args+8*32)(R12), Y8
	VMOVDQU	(ncallVec_args+9*32)(R12), Y9
	VMOVDQU	(ncallVec_args+10*32)(R12), Y10
	VMOVDQU	(ncallVec_args+11*32)(R12), Y11
	VMOVDQU	(ncallVec_args+12*32)(R12), Y12
	VMOVDQU	(ncallVec_args+13*32)(R12), Y13
	VMOVDQU	(ncallVec_args+14*32)(R12), Y14
	VMOVDQU	(ncallVec_args+15*32)(R12), Y15
ints:
	MOVQ	ncall_fn(BX), R11
	MOVQ	(ncall_ints+0*8)(BX), AX
	MOVQ	(ncall_ints+1*8)(BX), DX
	MOVQ	(ncall_ints+2*8)(BX), DI
	MOVQ	(ncall_ints+3*8)(BX), SI
	MOVQ	(ncall_ints+4*8)(BX), R8
	MOVQ	(ncall_ints+5*8)(BX), R9
	CALL	R11
	MOVQ	AX, (ncall_rets+0*8)(BX)
	MOVQ	DX, (ncall_rets+1*8)(BX)
	MOVQ	DI, (ncall_rets+2*8)(BX)
	MOVQ	SI, (ncall_rets+3*8)(BX)
	TESTQ	R12, R12
	JZ	done
	VMOVDQU	Y0, (ncallVec_ret+0*32)(R12)
	VMOVDQU	Y1, (ncallVec_ret+1*32)(R12)
	VZEROUPPER

done:
	LEAQ	-16(BP), SP
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET

// func tstart_nocturne()
// 中核のライブラリーが作ったスレッドの入口 void tstart_nocturne(void *mp, n_handle thread)（os_nocturne.go の
// newosproc）。§0 で保たれるレジスターを保ち、g0 を TLS に置いて mstart を呼ぶ。mstart が戻る（mexit）と、中核の
// ライブラリーへ戻ってスレッドが終わる。
TEXT runtime·tstart_nocturne(SB),NOSPLIT|TOPFRAME|NOFRAME,$0
	ENDBR64
	PUSHQ	BP
	PUSHQ	BX
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	MOVQ	DX, (m_mOS+mOS_thread)(AX)
	MOVQ	m_g0(AX), DX
	get_tls(CX)
	MOVQ	DX, g(CX)
	CALL	runtime·mstart(SB)
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET
