// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// カーネルは、DI に argc、SI に argv、DX に struct n_start（common/abi.h）を入れてプログラムを始める。
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DX, runtime·nocturneStart(SB)
	MOVQ	0(DX), AX	// struct n_start の entry
	MOVQ	AX, runtime·nocturneEntry(SB)
	JMP	runtime·rt0_go(SB)
