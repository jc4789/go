// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

// 非同期の完了（Nocturne の core/queue.h）。プロセスに一つの completion_queue を netpoll が待つ。完了を置くのは、P ごとの
// io_ring への提出（internal/poll の読み書き：poll_runtime_submit）と、見張り（n_handle_watch：網とチャンネルの受け
// られる・送れる、netpollBreak の event）である。完了の key の下の 2 bit が出どころを言う。
const (
	nocturneKeyOp    = 0 // 提出：key は nocturneOp の番地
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

var (
	nocturneCompletionQueueCreateSchema = nschema{0xe58e397d158d57c1, 0x8c1c45c4ff502fd8}
	nocturneIORingCreateSchema          = nschema{0xc907d8b7d5ec5db2, 0x273f52f26734c90b}
	nocturneCreatedSchema               = nschema{0x61e3cb88c033b93c, 0x865db73f79bec81b}
	nocturneSectionInfoSchema           = nschema{0xb026382af9e190b9, 0x81fabf380f9e7c1b}
)

// ncompletion は struct n_completion、nsqe は struct n_io_sqe、nring は struct n_ring（core/queue.h）。
type ncompletion struct {
	key    uint64
	result int64
	info   uint64
	timeNs uint64
}

type nsqe struct {
	op     uint64
	handle int64
	key    uint64
	flags  uint64
	args   [4]uint64
}

type nring struct {
	produced, consumed, capacity, entries uint64
}

func (r *nring) word(at uint64) *uint64 {
	return (*uint64)(add(unsafe.Pointer(r), uintptr(at)))
}

// nframes は struct n_frames（core/handle.h）。
type nframes struct {
	params      unsafe.Pointer
	paramsBytes uint64
	answer      unsafe.Pointer
	answerBytes uint64
}

// nocturneOp は、提出した操作の完了を待つ所で、internal/poll の operation の頭にある。
type nocturneOp struct {
	state  atomic.Uintptr // 0 は出したまま、1 は終わった、ほかは待っている g
	result int64
	info   uint64
}

type pOS struct {
	ring    int64  // この P の io_ring。0 は無い
	ringMap *nring // 輪の写し。入れるのは、P を持ち M を動かさないゴルーチンだけ（一つの輪に一人の書き手）
}

var (
	nocturneCQ     int64
	nocturneCQRing *nring
	nocturneBreak  int64
	netpollWakeSig atomic.Uint32 // netpollBreak を重ねない
)

// nocturneCreate は、型 typ の物を、引数 params（payload byte の構造体）と添付 attach で作り、答えの N_CREATED の添付 1 を
// *created に置く（無い答えの型なら created は nil）。
func nocturneCreate(typ string, schema nschema, payload unsafe.Pointer, payloadBytes uintptr, attach int64,
	created *int64) int64 {
	var params struct {
		head    nframe
		payload [32]byte
		handles [1]int64
	}
	var answer struct {
		head    nframe
		handles [1]int64
	}
	var frames *nframes
	var f nframes
	if payload != nil {
		handles := uint64(0)
		if attach != 0 {
			handles = 1
		}
		params.head = nframeHead(schema, uint64(payloadBytes), handles)
		memmove(unsafe.Pointer(&params.payload), payload, payloadBytes)
		*(*int64)(add(unsafe.Pointer(&params.payload), payloadBytes)) = attach
		f = nframes{unsafe.Pointer(&params), uint64(unsafe.Sizeof(params.head)) + uint64(payloadBytes) + 8*handles,
			unsafe.Pointer(&answer), uint64(unsafe.Sizeof(answer))}
		frames = &f
	}
	p, n := ntext(typ)
	var h int64
	if r := int64(ncall5(_n_object_create, p, n, uint64(startup().job), uint64(uintptr(unsafe.Pointer(frames))),
		uint64(uintptr(unsafe.Pointer(&h))))); r < 0 {
		print("runtime: cannot create a ", typ, " (result ", -r, ")\n")
		throw("runtime: netpoll failed")
	}
	if created != nil {
		if nframeOpen(unsafe.Pointer(&answer), unsafe.Sizeof(answer), nocturneCreatedSchema) == nil ||
			answer.head.handleCount < 1 {
			throw("runtime: unexpected answer creating a ring")
		}
		*created = *(*int64)(unsafe.Pointer(uintptr(ncall1(_n_frame_handles, uint64(uintptr(unsafe.Pointer(&answer)))))))
	}
	return h
}

// nocturneMapRing は輪の section の全部を読み書きで写し、section のハンドルを閉じる（写しは残る）。
func nocturneMapRing(section int64) *nring {
	var info struct{ kind, bytes, cache uint64 }
	if !nocturneQueryInto(section, "info", nocturneSectionInfoSchema, unsafe.Pointer(&info), unsafe.Sizeof(info)) {
		throw("runtime: cannot read a ring's section")
	}
	var p uintptr
	if r := int64(ncall6(_n_section_map, uint64(section), 0, 0, info.bytes, _N_MEMORY_READ|_N_MEMORY_WRITE,
		uint64(uintptr(unsafe.Pointer(&p))))); r < 0 {
		print("runtime: cannot map a ring (result ", -r, ")\n")
		throw("runtime: netpoll failed")
	}
	ncall1(_n_handle_close, uint64(section))
	return (*nring)(unsafe.Pointer(p))
}

func netpollinit() {
	// 完了の輪の項の数：一頁の項。輪が満ちた時にカーネルが完了をどう扱うかは core/queue.h が決めていない。
	create := struct{ entries, concurrency uint64 }{uint64(physPageSize / unsafe.Sizeof(ncompletion{})), 0}
	var section int64
	nocturneCQ = nocturneCreate("completion_queue", nocturneCompletionQueueCreateSchema, unsafe.Pointer(&create),
		unsafe.Sizeof(create), 0, &section)
	nocturneCQRing = nocturneMapRing(section)
	nocturneBreak = nocturneCreate("event", nschema{}, nil, 0, 0, nil)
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

// nocturneTake は、カーネルを呼ばずに完了の輪から out の数まで取る（core/queue.h の n_cq_take）。
func nocturneTake(out []ncompletion) int {
	r := nocturneCQRing
	produced, consumed := r.word(r.produced), r.word(r.consumed)
	entries := add(unsafe.Pointer(r), uintptr(r.entries))
	n := 0
	for n < len(out) {
		c := atomic.Load64(consumed)
		if c == atomic.Load64(produced) {
			break
		}
		e := *(*ncompletion)(add(entries, uintptr(c&(r.capacity-1))*unsafe.Sizeof(ncompletion{})))
		if atomic.Cas64(consumed, c, c+1) {
			out[n] = e
			n++
		}
	}
	return n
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
	n := nocturneTake(buf[:])
	if n == 0 && delay != 0 {
		deadline := _N_CLOCK_NEVER
		if delay > 0 {
			deadline = nocturneAfter(delay)
		}
		mp := getg().m
		mp.blocked = true
		r := int64(ncall5(_n_cq_wait, uint64(nocturneCQ), uint64(uintptr(unsafe.Pointer(&buf[0]))), uint64(len(buf)),
			1, deadline))
		mp.blocked = false
		if r < 0 {
			print("runtime: n_cq_wait failed (result ", -r, ")\n")
			throw("runtime: netpoll failed")
		}
		n = int(r)
	}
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

// nocturneRing は pp の io_ring（初めて使う時に作る）。
func nocturneRing(pp *p) *pOS {
	o := &pp.os
	if o.ring == 0 {
		// 提出の輪の項の数：入れた項はすぐ n_io_enter で出し、出し終えるまで次を入れないので、一つ。
		create := struct{ entries, cq uint64 }{1, 1}
		var section int64
		o.ring = nocturneCreate("io_ring", nocturneIORingCreateSchema, unsafe.Pointer(&create), unsafe.Sizeof(create),
			nocturneCQ, &section)
		o.ringMap = nocturneMapRing(section)
	}
	return o
}

// poll_runtime_submit は、ハンドル h の型の非同期の操作 code を args で出し、完了を待って、その result と info を返す。
// o は internal/nocturne/core の Operation（頭が nocturneOp）で、完了まで有り、動かない（ヒープの物）。出せなければ負の結果。
//
//go:linkname poll_runtime_submit internal/nocturne/core.runtimeSubmit
func poll_runtime_submit(o unsafe.Pointer, code uint64, h int64, args *[4]uint64) (int64, uint64) {
	if netpollInited.Load() == 0 {
		netpollGenericInit()
	}
	op := (*nocturneOp)(o)
	op.state.Store(0)
	sqe := nsqe{op: code, handle: h, key: uint64(uintptr(o)) | nocturneKeyOp, args: *args}
	mp := acquirem()
	ring := nocturneRing(mp.p.ptr())
	r := ring.ringMap
	produced, consumed := r.word(r.produced), r.word(r.consumed)
	at := atomic.Load64(produced)
	for at-atomic.Load64(consumed) >= r.capacity {
		// 前の項をカーネルがまだ受け取っていない。
		nocturneEnter(ring.ring, 0)
	}
	*(*nsqe)(add(unsafe.Pointer(r), uintptr(r.entries)+uintptr(at&(r.capacity-1))*unsafe.Sizeof(nsqe{}))) = sqe
	atomic.Store64(produced, at+1)
	for taken := uint64(0); taken < 1; {
		taken += nocturneEnter(ring.ring, 1-taken)
	}
	releasem(mp)
	gopark(nocturneOpPark, o, waitReasonIOWait, traceBlockNet, 0)
	return op.result, op.info
}

// nocturneEnter は、輪に入れた submit 個の項を出し、カーネルが受け取った数を返す。
func nocturneEnter(ring int64, submit uint64) uint64 {
	r := int64(ncall4(_n_io_enter, uint64(ring), submit, 0, 0))
	if r < 0 {
		print("runtime: n_io_enter failed (result ", -r, ")\n")
		throw("runtime: io_ring failed")
	}
	if r == 0 && submit != 0 {
		osyield()
	}
	return uint64(r)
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
