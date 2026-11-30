// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// プログラムのエントリーポイント：引数を取らず値を返さない Nocturne の関数の呼び方（Nocturne の
// docs/nocturne-native-abi.md の §0）の関数で、中核のライブラリーが最初のスレッドで区画（FS）を作ってから呼ぶ（入口で
// SP に 8 を足した値は 16 の倍数）。引数と環境は goenvs が契約の関数（n_argument、n_environment）で写すので、rt0_go には
// argc 0 と argv nil を渡す（DI と SI は rt0_go の入口の、Go の中の決まり）。rt0_go は戻らない（プロセスの終わりは
// runtime の exit）ので、保たれるレジスターを保存しない。
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$0, DI	// argc
	MOVQ	$0, SI	// argv
	JMP	runtime·rt0_go(SB)
