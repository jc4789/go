// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// Nocturne starts a program with argc in DI, argv in SI and its struct
// n_start in DX.
TEXT _rt0_amd64_nocturne(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DX, runtime·nocturneStart(SB)
	MOVQ	0(DX), AX	// struct n_start's entry
	MOVQ	AX, runtime·nocturneEntry(SB)
	JMP	runtime·rt0_go(SB)
