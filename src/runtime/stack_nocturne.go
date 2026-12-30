// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"internal/goarch"
	"unsafe"
)

// ゴルーチンの切り替え。全部のスレッドがシャドウスタックを持つ（Nocturne の docs/nocturne-native-abi.md の §0
// 「シャドウスタックとスタックの切り替え」）ので、ゴルーチンもそれぞれ自分のシャドウスタックを持ち、普通のスタックと
// シャドウスタックを中核のライブラリーの n_stack_switch で一緒に移す。
//
// 移るのは、いつもゴルーチンと自分の M の g0 の間である。ゴルーチンは、mcall・morestack・systemstack・asmcgocall で
// g0 へ頼み（mOS.req*）を置いて移る（asm_amd64.s の nocturneSwitch）。g0 は gogo でゴルーチンへ移り、頼まれた仕事が
// 戻る物（systemstack、asmcgocall）なら、終えて頼んだゴルーチンへ戻る。g0 が止まった所は次に g0 が動く時に一度だけ
// 使われ、g0 はそのたびにスタックを g0.sched.sp から、シャドウスタックを mstart1 の高さ（mOS.shadowBase）から使い直す。

//go:cgo_import_dynamic runtime._n_stack_prepare n_stack_prepare "core" "fn(ptr,ptr,i64,ptr,ptr)->i64"
//go:cgo_import_dynamic runtime._n_stack_switch n_stack_switch "core" "fn(ptr,ptr)->void"
//go:cgo_import_dynamic runtime._n_stack_shadow_grow n_stack_shadow_grow "core" "fn(ptr,i64,i64,ptr)->i64"

var _n_stack_prepare, _n_stack_switch, _n_stack_shadow_grow uintptr

// nstackPoint は struct n_stack_point（core/stack.h）。
type nstackPoint struct {
	stack  uintptr
	shadow uintptr
}

// g0 への頼みの種類（mOS.reqKind）。
const (
	nocturneReqMcall       = 1 // reqFn(reqG) を呼ぶ。戻らない
	nocturneReqNewstack    = 2 // newstack を呼ぶ。戻らない
	nocturneReqSystemstack = 3 // reqFn() を呼び、reqG へ戻る
	nocturneReqCall        = 4 // §0 の関数 reqFn(reqArg) を呼び、答えを reqRet に置いて reqG へ戻る
)

// nocturneParkBytes は、ゴルーチンが n_stack_switch で止まる時に、その関数が保つ値と戻りの番地を積む所（gOS.park）の
// 大きさ。保つ値の組は §0 で閉じていて、全部を入れる jmp_buf の 32 語に収まる。16 byte は §0 のスタックの揃え。
const nocturneParkBytes = 32*goarch.PtrSize + 16

type gOS struct {
	point       nstackPoint // 止めた所か、まだ始めていない入口
	pop         uintptr     // gogo で再開する時に、シャドウスタックから外す戻りの番地の数
	shadow      uintptr     // シャドウスタックの予約の頭。0 は無い
	shadowBytes uintptr
	park        [nocturneParkBytes / goarch.PtrSize]uintptr
}

// mcallexit は、終わったゴルーチンから g0 へ移って fn を呼ぶ（asm_amd64.s。goexit1）。
func mcallexit(fn func(*g))

// nocturneShadowBytes は、bytes の普通のスタックを使うゴルーチンのシャドウスタックの大きさ。シャドウスタックの語は、
// 生きているフレームの戻りの番地で、その全部が普通のスタックの 8 byte の語でもある。newproc1 が sched.sp の上に空ける
// 語には戻りの番地が無いので、n_stack_switch の呼び出しが積む一語もこの大きさに収まる。
func nocturneShadowBytes(bytes uintptr) uintptr {
	return alignUp(bytes, physPageSize)
}

// gosStart は、新しいゴルーチン（newproc1 が sched を作った物）の入口を作る。ゴルーチンは goexit から始まり、goexit は
// sched の関数を呼ぶ。シャドウスタックは g と一緒に使い直し、前のゴルーチンが mcallexit で最後の語に残した復元の印から
// 始める。
func gosStart(newg *g) {
	o := &newg.os
	if need := nocturneShadowBytes(newg.stack.hi - newg.stack.lo); o.shadowBytes < need {
		if o.shadow != 0 {
			nocturneRelease(o.shadow, o.shadowBytes)
			o.shadow, o.shadowBytes = 0, 0
		}
		var p uintptr
		if r := int64(ncall7(_n_memory_reserve, 0, uint64(need), 0, 0, _N_MEMORY_SHADOW_STACK, 0,
			uint64(uintptr(unsafe.Pointer(&p))))); r < 0 {
			print("runtime: cannot reserve a shadow stack of ", need, " bytes (result ", -r, ")\n")
			throw("out of memory")
		}
		o.shadow, o.shadowBytes = p, need
	}
	// 入口の語は park に置く。普通のスタックには、gostartcall が置いた goexit の番地があり、ゴルーチンが始まる前に
	// それを読む GC と、スタックを移す copystack がある。
	top := alignDown(uintptr(unsafe.Pointer(&o.park))+unsafe.Sizeof(o.park), 16)
	if r := int64(ncall5(_n_stack_prepare, uint64(uintptr(unsafe.Pointer(&o.point))), uint64(top),
		uint64(o.shadow+o.shadowBytes-goarch.PtrSize), uint64(abi.FuncPCABI0(goexit)), 0)); r < 0 {
		print("runtime: n_stack_prepare failed (result ", -r, ")\n")
		throw("gosStart")
	}
}

//go:cgo_nocturne_entry runtime.goexit "f(*void)->void"

// gosStackGrow は、止まっているゴルーチン gp のシャドウスタックを、広がる普通のスタックに合わせて
// n_stack_shadow_grow で広げ、中身と復元の印（gp.os.point.shadow）を移す。
func gosStackGrow(gp *g, newsize uintptr) {
	need := nocturneShadowBytes(newsize)
	if need <= gp.os.shadowBytes {
		return
	}
	base := gp.os.shadow
	tok := gp.os.point.shadow
	if r := int64(ncall4(_n_stack_shadow_grow, uint64(uintptr(unsafe.Pointer(&base))), uint64(gp.os.shadowBytes),
		uint64(need), uint64(uintptr(unsafe.Pointer(&tok))))); r < 0 {
		print("runtime: cannot grow shadow stack from ", gp.os.shadowBytes, " to ", need, " bytes (result ", -r, ")\n")
		throw("out of memory")
	}
	gp.os.shadow = base
	gp.os.shadowBytes = need
	gp.os.point.shadow = tok
}

// gosRecover は、mcall で止まった gp を、フレーム sp（同じゴルーチンのより外のフレーム）で再開する時に、シャドウスタック
// から外す戻りの番地の数を決める：mcall を呼んだフレームから sp のフレームまでの、各フレームが呼び出しで積んだ一語ずつ。
func gosRecover(gp *g, sp uintptr) {
	var u unwinder
	n := uintptr(0)
	for u.initAt(gp.sched.pc, gp.sched.sp, 0, gp, 0); u.valid(); u.next() {
		n++
		if u.frame.sp == sp {
			gp.os.pop = n
			return
		}
	}
	print("runtime: recovery frame sp=", hex(sp), " is not on goroutine ", gp.goid, "'s stack\n")
	throw("gosRecover")
}
