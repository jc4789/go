// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// プログラムのエントリーポイント（docs/records/nos-20261127/sekkei.md の 2.2）：引数を取らず値を返さない関数で、中核の
// ライブラリーが最初のスレッドで、区画（FS）を作り、スタックを 16 byte に揃えて呼ぶ（入口の SP は 8 余る）。引数は
// 中核のライブラリーの char **n_arguments(int *count) で引き、rt0_go へ DI（argc）と SI（argv）で渡す。rt0_go は
// 戻らない（プロセスの終わりは runtime の exit）。
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	SUBQ	$24, SP		// 16 に揃え、0(SP) に count を置く
	MOVQ	$0, 0(SP)
	LEAQ	0(SP), DI
	MOVQ	runtime·_n_arguments(SB), AX
	CALL	AX
	MOVLQSX	0(SP), DI	// argc
	MOVQ	AX, SI		// argv
	ADDQ	$24, SP
	JMP	runtime·rt0_go(SB)
