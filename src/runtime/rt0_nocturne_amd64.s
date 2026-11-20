// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// Nocturne starts a program with argc in DI, argv in SI and its struct
// n_start in DX.
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DX, runtime·nocturneStart(SB)
	MOVQ	0(DX), AX	// struct n_start's entry
	MOVQ	AX, runtime·nocturneEntry(SB)
	JMP	runtime·rt0_go(SB)
