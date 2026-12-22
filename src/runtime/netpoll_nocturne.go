// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

// 非同期の完了（Nocturne の core/queue.h）。プロセスに一つの completion_queue を netpoll が待つ。完了を置くのは、始めた
// 操作（internal/poll の読み書き：poll_runtime_start）と、見張り（n_handle_watch：網とチャンネルの受けられる・送れる、
// netpollBreak の event）である。完了の key の下の 2 bit が出どころを言う。
const (
	nocturneKeyOp    = 0 // 始めた操作：key は nocturneOp の番地
	nocturneKeyRead  = 1 // 受けられる：key は pollDesc の番地との和
	nocturneKeyWrite = 2 // 送れる：key は pollDesc の番地との和
	nocturneKeyBreak = 3 // netpollBreak
	nocturneKeyMask  = 3
)

// 中核のライブラリーの値（core/handle.h、core/queue.h）。
const (
	_N_EVENT_CLOSED   = 1 << 63
	_N_EVENT_SIGNALED = 1
	_N_EVENT_SET      = 1
	_N_EVENT_RESET    = 2
)

// ncompletion は struct n_completion（core/queue.h）。
type ncompletion struct {
	key    uint64
	result int64
	info   uint64
	timeNs uint64
}

// nocturneOp は、始めた操作の終わりを待つ所で、internal/poll の operation の頭にある。
type nocturneOp struct {
	state  atomic.Uintptr // 0 は出したまま、1 は終わった、ほかは待っている g
	result int64
	info   uint64
}

type pOS struct{}

var (
	nocturneCQ     int64
	nocturneBreak  int64
	netpollWakeSig atomic.Uint32 // netpollBreak を重ねない
)

// nocturneNewCQ は、完了の待ち行列を作る。負なら結果コード。
func nocturneNewCQ() int64 {
	var cq int64
	if r := int64(ncall3(_n_cq_create, uint64(startup().job), 0, uint64(uintptr(unsafe.Pointer(&cq))))); r < 0 {
		return r
	}
	return cq
}

func netpollinit() {
	nocturneCQ = nocturneNewCQ()
	if nocturneCQ < 0 {
		print("runtime: cannot create a completion queue (result ", -nocturneCQ, ")\n")
		throw("runtime: netpollinit failed")
	}
	p, n := ntext("event")
	if r := int64(ncall5(_n_object_create, p, n, uint64(startup().job), 0,
		uint64(uintptr(unsafe.Pointer(&nocturneBreak))))); r < 0 {
		print("runtime: cannot create an event (result ", -r, ")\n")
		throw("runtime: netpollinit failed")
	}
	if r := int64(ncall4(_n_handle_watch, uint64(nocturneBreak), _N_EVENT_SIGNALED, uint64(nocturneCQ),
		nocturneKeyBreak)); r < 0 {
		throw("runtime: netpollinit failed")
	}
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return int64(fd) == nocturneCQ || int64(fd) == nocturneBreak
}

// netpollopen：見張りは、ハンドルの型の出来事の bit を知る internal/poll が poll_runtime_pollWatch で置く。
func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	return 0
}

func netpollclose(fd uintptr) uintptr {
	return 0
}

func netpollarm(pd *pollDesc, mode int) {
	throw("runtime: unused")
}

func netpollBreak() {
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}
	if int64(ncall4(_n_handle_call, uint64(nocturneBreak), _N_EVENT_SET, 0, 0)) < 0 {
		throw("runtime: netpollBreak failed")
	}
}

// netpoll checks for ready network connections.
// Returns a list of goroutines that become runnable,
// and a delta to add to netpollWaiters.
// This must never return an empty list with a non-zero delta.
//
// delay < 0: blocks indefinitely
// delay == 0: does not block, just polls
// delay > 0: block for up to that many nanoseconds
func netpoll(delay int64) (gList, int32) {
	if nocturneCQ == 0 {
		return gList{}, 0
	}
	var buf [64]ncompletion
	least, deadline := uint64(1), _N_CLOCK_NEVER
	if delay == 0 {
		least, deadline = 0, 0
	} else if delay > 0 {
		deadline = nocturneAfter(delay)
	}
	mp := getg().m
	mp.blocked = delay != 0
	r := int64(ncall5(_n_cq_wait, uint64(nocturneCQ), uint64(uintptr(unsafe.Pointer(&buf[0]))), uint64(len(buf)),
		least, deadline))
	mp.blocked = false
	if r < 0 {
		print("runtime: n_cq_wait failed (result ", -r, ")\n")
		throw("runtime: netpoll failed")
	}
	n := int(r)
	var toRun gList
	delta := int32(0)
	for i := range n {
		c := &buf[i]
		switch c.key & nocturneKeyMask {
		case nocturneKeyOp:
			op := (*nocturneOp)(unsafe.Pointer(uintptr(c.key)))
			op.result, op.info = c.result, c.info
			if old := op.state.Swap(1); old > 1 {
				toRun.push(guintptr(old).ptr())
				delta--
			}
		case nocturneKeyRead:
			delta += netpollready(&toRun, (*pollDesc)(unsafe.Pointer(uintptr(c.key&^nocturneKeyMask))), 'r')
		case nocturneKeyWrite:
			delta += netpollready(&toRun, (*pollDesc)(unsafe.Pointer(uintptr(c.key&^nocturneKeyMask))), 'w')
		case nocturneKeyBreak:
			ncall4(_n_handle_call, uint64(nocturneBreak), _N_EVENT_RESET, 0, 0)
			netpollWakeSig.Store(0)
			if delay == 0 {
				// Forward the notification to the blocked poller.
				netpollBreak()
			}
		}
	}
	return toRun, delta
}

// poll_runtime_pollWatch は、ハンドル h の型の出来事 read（受けられる）と write（送れる）を、pd の完了として見張る。
// どちらも 0 なら見張りをやめる。オブジェクトが無くなった時（N_EVENT_CLOSED）は両方に届く。
//
//go:linkname poll_runtime_pollWatch internal/poll.runtime_pollWatch
func poll_runtime_pollWatch(pd *pollDesc, h int64, read, write uint64) int64 {
	if netpollInited.Load() == 0 {
		netpollGenericInit()
	}
	for _, w := range [2]struct{ events, key uint64 }{{read, nocturneKeyRead}, {write, nocturneKeyWrite}} {
		events := w.events
		if events != 0 {
			events |= _N_EVENT_CLOSED
		} else if read|write != 0 {
			continue
		}
		key := uint64(uintptr(unsafe.Pointer(pd))) | w.key
		if r := int64(ncall4(_n_handle_watch, uint64(h), events, uint64(nocturneCQ), key)); r < 0 {
			return r
		}
	}
	return 0
}

// poll_runtime_pollKey は、pd の受けられるを起こす完了の待ち行列と key。待ち行列と key を受けて完了を置く口（網の名前引き
// など）に渡すと、その完了が pd の読み手を起こす。
//
//go:linkname poll_runtime_pollKey internal/poll.runtime_pollKey
func poll_runtime_pollKey(pd *pollDesc) (int64, uint64) {
	if netpollInited.Load() == 0 {
		netpollGenericInit()
	}
	return nocturneCQ, uint64(uintptr(unsafe.Pointer(pd))) | nocturneKeyRead
}

// poll_runtime_start は、ハンドル h の型の操作 code を、引数の構造体 args（bytes byte）で始め、終わるまでゴルーチンを待たせて、
// その result と info を返す。o は internal/nocturne/core の Operation（頭が nocturneOp）で、終わるまで有り、動かない（ヒープの
// 物）。args が指す記憶も同じ。始められなければ負の結果。
//
//go:linkname poll_runtime_start internal/nocturne/core.runtimeStart
func poll_runtime_start(o unsafe.Pointer, code uint64, h int64, args unsafe.Pointer, bytes uintptr) (int64, uint64) {
	if netpollInited.Load() == 0 {
		netpollGenericInit()
	}
	op := (*nocturneOp)(o)
	op.state.Store(0)
	if r := int64(ncall6(_n_handle_call_start, uint64(h), code, uint64(uintptr(args)), uint64(bytes), uint64(nocturneCQ),
		uint64(uintptr(o))|nocturneKeyOp)); r < 0 {
		return r, 0
	}
	gopark(nocturneOpPark, o, waitReasonIOWait, traceBlockNet, 0)
	return op.result, op.info
}

// nocturneOpPark は、操作がまだ終わっていなければ gp を待たせる（gopark の commit）。
func nocturneOpPark(gp *g, o unsafe.Pointer) bool {
	op := (*nocturneOp)(o)
	if op.state.CompareAndSwap(0, uintptr(unsafe.Pointer(gp))) {
		netpollAdjustWaiters(1)
		return true
	}
	return false
}
