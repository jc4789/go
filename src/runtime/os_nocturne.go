// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"internal/runtime/atomic"
	"internal/runtime/sys"
	"unsafe"
)

// Go のプログラムは、OS の機能を中核のライブラリー（Nocturne の C:\Nocturne\Libraries\core.NLIB）の契約の関数で使う。
// runtime が使う関数の生の層（インポートのスロットと、契約の型）は、生成器が契約 nocturne.core から作った
// zcontract_nocturne.go にある（Nocturne の ports/go/build.py contract が --flavor runtime と --names で書く）。生の層の
// 関数は contractRawCall（contract_nocturne.go）でスレッドのスタックへ移って呼ぶ。ISO C の関数は契約の型を持たないので、
// プロセスの終わりの exit だけをここでプロバイダー nocturne.c からインポートする。

//go:cgo_import_dynamic runtime._exit exit "nocturne.c"

var _exit uintptr

type mOS struct {
	waitsema uint32 // semaphore for parking on locks
	// contractFrame は、この M が contract_callbackCall で呼んでいる枠（*contractFrame）。コールバックの入口が引く。
	// 枠はヒープにあり、呼ぶ側が生かすので、書き込みのバリアの要らない番地で持つ。
	contractFrame uintptr
}

// ---- clocks ----

// nanotime1 は単調時計、walltime は壁時計（UTC）。どちらも中核のライブラリーが時計のページから読む（カーネルに入らない）。
//
//go:nosplit
func nanotime1() int64 {
	return int64(n_clock_monotonic())
}

//go:nosplit
func walltime() (sec int64, nsec int32) {
	ns := n_clock_wall()
	return ns / 1e9, int32(ns % 1e9)
}

// nocturneAfter は今から ns 後の単調時計の期限。
//
//go:nosplit
func nocturneAfter(ns int64) uint64 {
	now := uint64(nanotime1())
	if ns <= 0 {
		return now
	}
	if uint64(ns) >= _N_CLOCK_NEVER-now {
		return _N_CLOCK_NEVER
	}
	return now + uint64(ns)
}

// ---- threads ----

func futexsleep(addr *uint32, val uint32, ns int64) {
	deadline := _N_CLOCK_NEVER // no time limit
	if ns >= 0 {
		deadline = nocturneAfter(ns)
	}
	n_wait_on_address(uint64(uintptr(unsafe.Pointer(addr))), val, deadline)
}

//go:nosplit
func futexwakeup(addr *uint32, cnt uint32) {
	if cnt == 0 {
		return // 0 は待つスレッドの全部を起こす
	}
	n_wake_address(uint64(uintptr(unsafe.Pointer(addr))), cnt)
}

func getCPUCount() int32 {
	info := n_processors{Bytes: uint32(unsafe.Sizeof(n_processors{}))}
	if n_cpu_info(unsafe.Pointer(&info)) < 0 || info.Scheduler == 0 {
		return 1
	}
	return int32(info.Scheduler)
}

// 新しいスレッドの最初の関数（sys_nocturne_amd64.s）：中核のライブラリーが作ったスレッドで、Nocturne の関数の呼び方
// （Nocturne の docs/nocturne-native-abi.md の §0）の関数 void (void *m) として、m を AX に受けて呼ばれる。
func tstart_nocturne()

// newosproc は、中核のライブラリーにスレッドを作らせる（n_thread_create。stack は既定の大きさ）。スレッドの区画と TLS
// （g の場所）とスタックは中核のライブラリーが作り（mStackIsSystemAllocated）、スレッドは tstart_nocturne(mp) から
// 始まる。mstart が戻ると、tstart_nocturne は中核のライブラリーへ戻り、中核のライブラリーがスレッドを終える。だれも
// join しないので、作ったらすぐ detach する。
//
// May run with m.p==nil, so write barriers are not allowed.
//
//go:nowritebarrier
func newosproc(mp *m) {
	tid := n_thread_create(abi.FuncPCABI0(tstart_nocturne), unsafe.Pointer(mp), 0)
	if tid < 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; result ", -tid, ")\n")
		throw("newosproc")
	}
	n_thread_detach(uint32(tid))
}

//go:nosplit
func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	throw("newosproc0: not implemented")
}

// スレッドのスタックは中核のライブラリーのもので、mexit は tstart_nocturne へ戻る（mStackIsSystemAllocated）ので、
// exitThread は呼ばれない。
func exitThread(wait *atomic.Uint32) {
	throw("exitThread")
}

// Called to initialize a new m (including the bootstrap m).
// Called on the parent thread (main thread in case of bootstrap), can allocate memory.
func mpreinit(mp *m) {
	mp.gsignal = malg(32 * 1024)
	mp.gsignal.m = mp
}

// Called to initialize a new m (including the bootstrap m).
// Called on the new thread, cannot allocate memory.
func minit() {
	gp := getg()
	gp.m.procid = uint64(n_thread_id())
	if gp.m == &m0 {
		return // rt0_go took its g0 stack from the main stack
	}
	// mstart0 guessed the bounds of the system stack; take the real ones.
	var lo, hi uintptr
	if n_thread_stack_bounds(unsafe.Pointer(&lo), unsafe.Pointer(&hi)) < 0 {
		return
	}
	g0 := gp.m.g0
	sp := sys.GetCallerSP()
	if sp <= lo || sp > hi || g0.stack.hi > hi {
		print("runtime: thread stack [", hex(lo), ", ", hex(hi), ") does not hold sp ", hex(sp), "\n")
		throw("minit: bad thread stack")
	}
	g0.stack.lo = lo
	g0.stackguard0 = g0.stack.lo + stackGuard
	g0.stackguard1 = g0.stackguard0
}

// Called from dropm to undo the effect of an minit.
func unminit() {
}

// Called from mexit, but not from dropm, to undo the effect of thread-owned
// resources in minit, semacreate, or elsewhere. Do not take locks after calling this.
//
//go:nowritebarrierrec
func mdestroy(mp *m) {
}

//go:nosplit
func osyield() {
	n_yield()
}

//go:nosplit
func osyield_no_g() {
	osyield()
}

// usleep sleeps for at least usec microseconds: until the monotonic
// deadline that far from now.
//
//go:nosplit
func usleep(usec uint32) {
	n_sleep_until(nocturneAfter(int64(usec) * 1000))
}

//go:nosplit
func usleep_no_g(usec uint32) {
	usleep(usec)
}

// ---- start and end ----

func osinit() {
	numCPUStartup = getCPUCount()
	physPageSize = 4096
}

// nocturneItem は起動の引数（env が偽）か環境の項 i。契約の出力の文（容量まで書き、全部の byte の数を返す）なので、
// 大きさを問うてから受け、呼ぶ間に変われば受け直す。
func nocturneItem(env bool, i uint64) string {
	item := func(p unsafe.Pointer, n uint64) int64 {
		if env {
			return n_environment(i, p, n)
		}
		return n_argument(i, p, n)
	}
	n := item(nil, 0)
	for n > 0 {
		b := make([]byte, n)
		m := item(unsafe.Pointer(&b[0]), uint64(n))
		if m == n {
			return unsafe.String(&b[0], len(b))
		}
		n = m
	}
	return ""
}

// goenvs は、起動の引数（n_argument）と環境（n_environment："NAME=value"）を写す。rt0 は argc と argv を渡さないので、
// goargs は何もしない（runtime1.go）。
func goenvs() {
	argslice = make([]string, n_argument_count())
	for i := range argslice {
		argslice[i] = nocturneItem(false, uint64(i))
	}
	envs = make([]string, n_environment_count())
	for i := range envs {
		envs[i] = nocturneItem(true, uint64(i))
	}
}

// exit は、プロセスを終える。中核のライブラリーの exit（ISO C）は、終わりの処理（読み込んだライブラリーの破棄子と
// fini、出力の出し切り）を走らせてから終える。どのスレッドからも呼べる。
//
//go:nosplit
func exit(code int32) {
	var f contractFrame
	f.fn = _exit
	f.ints[0] = uintptr(code)
	contractRawCall(unsafe.Pointer(&f))
	for {
	}
}

func readRandom(r []byte) int {
	if len(r) == 0 || n_random(unsafe.Pointer(&r[0]), uint64(len(r))) < 0 {
		return 0
	}
	return len(r)
}

//go:nosplit
//go:nowritebarrierrec
func libpreinit() {}

func crash() {
	abort()
}

// ---- handles used by the runtime itself ----

// nocturneLog は系の記録のチャネル。記録の流れを持たずに起動されたアプリの runtime のメッセージのために開き、それまでは -1。
var nocturneLog int32 = -1

// writeErrStream は runtime のメッセージ（writeErrData）を、アプリの記録の流れか、起動元が渡さなければ系の記録に書く。
//
//go:nosplit
func writeErrStream(p unsafe.Pointer, n int32) {
	var h n_handle
	if n_log(unsafe.Pointer(&h)) < 0 {
		l := atomic.Load((*uint32)(unsafe.Pointer(&nocturneLog)))
		if int32(l) < 0 {
			var opened n_channel
			if n_system_log_open(unsafe.Pointer(&opened)) < 0 {
				return
			}
			if !atomic.Cas((*uint32)(unsafe.Pointer(&nocturneLog)), l, uint32(opened)) {
				n_handle_close(n_handle(opened))
			}
			l = atomic.Load((*uint32)(unsafe.Pointer(&nocturneLog)))
		}
		h = n_handle(int32(l))
	}
	write(uintptr(h), p, n)
}

// write1 は出力のハンドル fd にメッセージを送る。文書のハンドルには、その終わりに書く。
//
//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32 {
	r := n_channel_send(n_channel(fd), p, uint64(n), -1)
	if r == -_N_ERR_WRONG_KIND {
		var size uint64
		if r = n_document_size(n_document(fd), unsafe.Pointer(&size)); r < 0 {
			return int32(r)
		}
		r = n_document_write_at(n_document(fd), size, p, uint64(n))
	}
	if r < 0 {
		return int32(r)
	}
	return n
}

// read は入力のハンドル fd の次のメッセージを受ける（無ければ来るまで待つ）。n より大きいメッセージは n byte を受けて
// 残りを捨てる。
func read(fd int32, p unsafe.Pointer, n int32) int32 {
	attached := n_handle(-1)
	for {
		r := n_channel_receive(n_channel(fd), p, uint64(n), unsafe.Pointer(&attached), 0)
		if r > int64(n) {
			r = n_channel_receive(n_channel(fd), p, uint64(n), unsafe.Pointer(&attached), _N_CHANNEL_RECEIVE_OPTIONS_DISCARD)
			if r > int64(n) {
				r = int64(n)
			}
		}
		if r != -_N_ERR_NOT_READY {
			if attached >= 0 {
				n_handle_close(attached)
			}
			return int32(r)
		}
		if r = n_channel_wait(n_channel(fd), _N_CLOCK_NEVER); r < 0 {
			return int32(r)
		}
	}
}

// open は名の文書（NUL で終わる完全なパス）を読むために開く。
func open(name *byte, mode, perm int32) int32 {
	var d n_document
	if r := n_document_open(unsafe.Pointer(name), uint64(findnull(name)), _N_DOCUMENT_ACCESS_READ, unsafe.Pointer(&d)); r < 0 {
		return int32(r)
	}
	return int32(d)
}

func closefd(fd int32) int32 {
	return int32(n_handle_close(n_handle(fd)))
}

// ---- no signals ----
//
// Nocturne has no signals: an app is stopped through its app handle, and a
// fault ends the app. Goroutines are preempted cooperatively.

type sigset struct{}

type gsignalStack struct{}

const _NSIG = 0

const _SIGSEGV = 0xb

const preemptMSupported = false

func sigpanic() {
	gp := getg()
	if !canpanic() {
		throw("unexpected signal during runtime execution")
	}
	gp.sig = _SIGSEGV
	panicmem()
}

func sigsave(p *sigset) {
}

func msigrestore(sigmask sigset) {
}

//go:nosplit
//go:nowritebarrierrec
func clearSignalHandlers() {
}

func sigblock(exiting bool) {
}

func initsig(preinit bool) {
}

func signame(sig uint32) string {
	return ""
}

func preemptM(mp *m) {
}

func setProcessCPUProfiler(hz int32) {}
func setThreadCPUProfiler(hz int32)  {}
func sigdisable(uint32)              {}
func sigenable(uint32)               {}
func sigignore(uint32)               {}

func os_sigpipe() {}

func madvise(addr unsafe.Pointer, n uintptr, flags int32) int32 { return 0 }
