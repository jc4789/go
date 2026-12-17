// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// プログラムの入口 int64_t n_process_entry(const struct n_startup_frame *frame)（Nocturne の core/process.h）。
// 中核のライブラリーが最初のスレッドで、関数の型の識別子を照らして呼ぶ（os_nocturne.go の cgo_nocturne_entry）。起動の
// フレームは startup が n_process_startup で読むので、rt0_go には argc 0 と argv nil を渡す（DI と SI は rt0_go の入口の
// Go の中の決まり）。rt0_go は戻らない（プロセスの終わりは runtime の exit）。
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	ENDBR64
	MOVQ	$0, DI	// argc
	MOVQ	$0, SI	// argv
	JMP	runtime·rt0_go(SB)
