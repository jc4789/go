// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// プログラムのエントリーポイント（Nocturne の docs/records/nos-20261127/sekkei.md の 2.2）：引数を取らず値を返さない
// 関数で、中核のライブラリーが最初のスレッドで、区画（FS）を作り、スタックを 16 byte に揃えて呼ぶ。引数と環境は
// goenvs が契約の関数（n_argument、n_environment）で写すので、rt0_go には argc 0 と argv nil を渡す。rt0_go は
// 戻らない（プロセスの終わりは runtime の exit）。
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$0, DI	// argc
	MOVQ	$0, SI	// argv
	JMP	runtime·rt0_go(SB)
