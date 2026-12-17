// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !nocturne

package runtime

// OS ごとの g と p の状態（runtime2.go）と、それを使う所の口。Nocturne のほかは持たない。

type gOS struct{}

type pOS struct{}

// gosStart は、newproc1 が新しいゴルーチンの sched を作った後に呼ぶ。
func gosStart(newg *g) {}

// gosStackGrow は、copystack が gp のスタックを newsize へ広げる前に呼ぶ。
func gosStackGrow(gp *g, newsize uintptr) {}

// gosRecover は、recovery が、mcall で止まった gp の sched を sp のフレームへ書き換える前に呼ぶ。
func gosRecover(gp *g, sp uintptr) {}

// mcallexit は、終わったゴルーチンから g0 へ移って fn を呼ぶ（goexit1）。
//
//go:nosplit
func mcallexit(fn func(*g)) {
	mcall(fn)
}
