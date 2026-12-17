// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

// 記憶（Nocturne の core/memory.h）。予約は番地の範囲で、commit が frame を約束して頁を使えるようにし、decommit が
// frame を返して番地を残す（次の commit で 0 の頁になる）。予約を外す n_memory_release は予約の全体を外すので、
// sysReserveAligned は予約の一部を外さない（mem.go）。番地は OS が選ぶ（mallocinit はヒントを使わない）。

// nocturneReserveLimit は runtime の予約の上限（含まない）。ヒープの arena の索引（heapAddrBits）が覆うのは、amd64 の
// 符号付きの番地の下の半分である。
const nocturneReserveLimit = 1 << (heapAddrBits - 1)

// nocturneReserve は n byte の予約を作り、access が _N_MEMORY_NONE でなければ全体を commit する。取れなければ nil。
//
//go:nosplit
func nocturneReserve(n uintptr, access uint64) unsafe.Pointer {
	var p uintptr
	if int64(ncall7(_n_memory_reserve, 0, uint64(n), 0, nocturneReserveLimit, access, 0,
		uint64(uintptr(unsafe.Pointer(&p))))) < 0 {
		return nil
	}
	return unsafe.Pointer(p)
}

//go:nosplit
func nocturneCommit(v unsafe.Pointer, n uintptr) {
	if int64(ncall4(_n_memory_commit, 0, uint64(uintptr(v)), uint64(n), _N_MEMORY_READ|_N_MEMORY_WRITE)) < 0 {
		throw("runtime: out of memory")
	}
}

// nocturneRelease は予約の全体を外す。
//
//go:nosplit
func nocturneRelease(v, n uintptr) {
	if int64(ncall3(_n_memory_release, 0, uint64(v), uint64(n))) < 0 {
		throw("runtime: failed to release pages")
	}
}

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysAllocOS(n uintptr, _ string) unsafe.Pointer {
	return nocturneReserve(n, _N_MEMORY_READ|_N_MEMORY_WRITE)
}

func sysUnusedOS(v unsafe.Pointer, n uintptr) {
	if int64(ncall3(_n_memory_decommit, 0, uint64(uintptr(v)), uint64(n))) < 0 {
		throw("runtime: failed to decommit pages")
	}
}

func sysUsedOS(v unsafe.Pointer, n uintptr) {
	nocturneCommit(v, n)
}

func sysHugePageOS(v unsafe.Pointer, n uintptr) {}

func sysNoHugePageOS(v unsafe.Pointer, n uintptr) {}

func sysHugePageCollapseOS(v unsafe.Pointer, n uintptr) {}

// Don't split the stack as this function may be invoked without a valid G,
// which prevents us from allocating more stack.
//
//go:nosplit
func sysFreeOS(v unsafe.Pointer, n uintptr) {
	nocturneRelease(uintptr(v), n)
}

func sysFaultOS(v unsafe.Pointer, n uintptr) {
	ncall4(_n_memory_protect, 0, uint64(uintptr(v)), uint64(n), _N_MEMORY_NONE)
}

func sysReserveOS(v unsafe.Pointer, n uintptr, _ string) unsafe.Pointer {
	return nocturneReserve(n, _N_MEMORY_NONE)
}

func sysMapOS(v unsafe.Pointer, n uintptr, _ string) {
	nocturneCommit(v, n)
}

func needZeroAfterSysUnusedOS() bool {
	return false
}
