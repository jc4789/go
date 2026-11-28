// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// AMD64, Nocturne：中核のライブラリー（core.NLIB）の関数を C の呼び方で呼ぶ所と、中核のライブラリーが作るスレッドの
// 最初の関数（os_nocturne.go）。
//

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"
#include "cgo/abi_amd64.h"

// func nocturneCallC()
// C の呼び方の関数：DI が指す nocturneCall の関数を、引数を DI、SI、DX、CX、R8、R9 に置いて呼び、AX を ret に書く。
// asmcgocall がスレッドのスタックの上で、16 byte に揃えて呼ぶ（入口の SP は 8 余る）。C の呼び方で残すべき BX を、
// nocturneCall の番地を持つのに使うので、退避する（退避で SP が 16 に揃い、呼ぶ関数の入口で 8 余る）。
TEXT runtime·nocturneCallC(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	BX
	MOVQ	DI, BX
	MOVQ	(0*8)(BX), AX	// fn
	MOVQ	(1*8)(BX), DI
	MOVQ	(2*8)(BX), SI
	MOVQ	(3*8)(BX), DX
	MOVQ	(4*8)(BX), CX
	MOVQ	(5*8)(BX), R8
	MOVQ	(6*8)(BX), R9
	CALL	AX
	MOVQ	AX, (7*8)(BX)	// ret
	POPQ	BX
	RET

// 中核のライブラリーが作ったスレッドの最初の関数（newosproc の thread_create_sized）。C の関数 void (void *m) として、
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
