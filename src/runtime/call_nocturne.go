// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"unsafe"
)

// Go の外の関数（.NLIB のエクスポート）を、Nocturne の関数の呼び方（Nocturne の docs/nocturne-native-abi.md の §0
// 「関数の呼び方」）で呼ぶ口。呼ぶ側は C の宣言の引数を §0 の規則でレジスターとスタックの欄に分けて ncall に置き、
// ncallC（sys_nocturne_amd64.s）がそれをレジスターに載せて呼ぶ：
//
//	ints[i]     i 番目の整数のレジスターの値（rax、rdx、rdi、rsi、r8、r9）。16 byte の構造体（n_text など）は 2 個
//	vec         浮動小数とベクターと、整数を含まない構造体の引数と結果（無ければ nil）
//	stack       レジスターに入らなかった引数の 8 byte の欄の並び（words 個）
//	rets[i]     i 番目の整数の結果のレジスター（rax、rdx、rdi、rsi）
//
// C のコードはゴルーチンの小さいスタックの上では走れないので、どの口もスレッドのスタック（g0）へ移って ncallC を呼ぶ。
//
// 欄は番地を uintptr で持つ（M の欄へ書く時に書き込みの障壁が要らない）。指す物は、呼ぶ側が呼び終えるまで生かす。
type ncall struct {
	fn    uintptr
	ints  [6]uint64
	rets  [4]uint64
	stack uintptr // 8 byte の欄の並び
	words uintptr
	vec   uintptr // *ncallVec
}

// ncallVec はベクターのレジスター 0〜15 の引数（ymm の幅。xmm の値は下の 2 語）と、結果の 0 番と 1 番（下限の形の
// 33〜64 byte の構造体は 0 番と 1 番の ymm）。
type ncallVec struct {
	args [16][4]uint64
	ret  [2][4]uint64
}

// ncallC は §0 の関数 void ncallC(struct ncall *)（sys_nocturne_amd64.s）。asmcgocall が引数を AX に置いて呼ぶ。
func ncallC()

// nocturneRawCall は、すぐ戻る関数を呼ぶ。P を手放さない。g が無くても、g0 の上でも呼べる。
//
//go:nosplit
func nocturneRawCall(c *ncall) {
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(ncallC)), unsafe.Pointer(c))
}

// nocturneCall は、待ちうる関数を呼ぶ。呼ぶ間 P を手放し、ほかのゴルーチンが走れる。
//
//go:nosplit
func nocturneCall(c *ncall) {
	entersyscall()
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(ncallC)), unsafe.Pointer(c))
	exitsyscall()
}

// 標準ライブラリー（internal/nocturne/core）とプログラムの包みは、この名前を go:linkname で引く。

//go:linkname nocturne_call
//go:nosplit
func nocturne_call(c unsafe.Pointer) {
	nocturneCall((*ncall)(c))
}

//go:linkname nocturne_rawcall
//go:nosplit
func nocturne_rawcall(c unsafe.Pointer) {
	nocturneRawCall((*ncall)(c))
}

// ncallN は、整数の引数だけを持つ関数を呼び、最初の結果を返す（runtime の中の呼び出し）。呼び出しの欄は M の物
// （mOS.call）で、スタックを使わない：runtime の nosplit の関数の続きからも呼べる。欄を書いてから asmcgocall までの間に
// 止まる所は無く、g0 が呼び終えるまで M はほかの呼び出しをしない。

//go:nosplit
func ncallM(fn uintptr, ints [6]uint64, stack, words uintptr) uint64 {
	c := &getg().m.call
	*c = ncall{fn: fn, ints: ints, stack: stack, words: words}
	nocturneRawCall(c)
	return c.rets[0]
}

//go:nosplit
func ncall0(fn uintptr) uint64 {
	return ncallM(fn, [6]uint64{}, 0, 0)
}

//go:nosplit
func ncall1(fn uintptr, a0 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0}, 0, 0)
}

//go:nosplit
func ncall2(fn uintptr, a0, a1 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1}, 0, 0)
}

//go:nosplit
func ncall3(fn uintptr, a0, a1, a2 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1, a2}, 0, 0)
}

//go:nosplit
func ncall4(fn uintptr, a0, a1, a2, a3 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1, a2, a3}, 0, 0)
}

//go:nosplit
func ncall5(fn uintptr, a0, a1, a2, a3, a4 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1, a2, a3, a4}, 0, 0)
}

//go:nosplit
func ncall6(fn uintptr, a0, a1, a2, a3, a4, a5 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1, a2, a3, a4, a5}, 0, 0)
}

//go:nosplit
func ncall7(fn uintptr, a0, a1, a2, a3, a4, a5, a6 uint64) uint64 {
	return ncallM(fn, [6]uint64{a0, a1, a2, a3, a4, a5}, uintptr(noescape(unsafe.Pointer(&a6))), 1)
}
