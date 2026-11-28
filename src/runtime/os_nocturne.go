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

// Go のプログラムは、OS の機能を中核のライブラリー（Nocturne の C:\Nocturne\Libraries\core.NLIB。
// docs/records/nos-20261127/sekkei.md の 2.7、2.10）の関数で使う。下の変数はインポートのスロットで、カーネルが
// エクスポートの番地を書く（cmd/link の ld/nos.go）。関数は C の呼び方で、ncall がスレッドのスタックへ移って呼ぶ。
// 名前と引数は Nocturne の user/runtime/include/nocturne.h のもので、ISO C の関数（exit）だけがプロバイダー
// nocturne.c、ほかは nocturne.core。

//go:cgo_import_dynamic runtime._n_arguments n_arguments "nocturne.core"
//go:cgo_import_dynamic runtime._n_environment n_environment "nocturne.core"
//go:cgo_import_dynamic runtime._exit exit "nocturne.c"
//go:cgo_import_dynamic runtime._thread_create_sized thread_create_sized "nocturne.core"
//go:cgo_import_dynamic runtime._thread_detach thread_detach "nocturne.core"
//go:cgo_import_dynamic runtime._thread_id thread_id "nocturne.core"
//go:cgo_import_dynamic runtime._thread_stack_bounds thread_stack_bounds "nocturne.core"
//go:cgo_import_dynamic runtime._wait_on_address wait_on_address "nocturne.core"
//go:cgo_import_dynamic runtime._wake_address wake_address "nocturne.core"
//go:cgo_import_dynamic runtime._n_yield n_yield "nocturne.core"
//go:cgo_import_dynamic runtime._n_sleep_until n_sleep_until "nocturne.core"
//go:cgo_import_dynamic runtime._n_clock_monotonic n_clock_monotonic "nocturne.core"
//go:cgo_import_dynamic runtime._n_clock_wall n_clock_wall "nocturne.core"
//go:cgo_import_dynamic runtime._cpu_info cpu_info "nocturne.core"
//go:cgo_import_dynamic runtime._n_random n_random "nocturne.core"
//go:cgo_import_dynamic runtime._n_shared_reserve n_shared_reserve "nocturne.core"
//go:cgo_import_dynamic runtime._n_shared_map n_shared_map "nocturne.core"
//go:cgo_import_dynamic runtime._n_memory_release n_memory_release "nocturne.core"
//go:cgo_import_dynamic runtime._n_handle_close n_handle_close "nocturne.core"
//go:cgo_import_dynamic runtime._n_log n_log "nocturne.core"
//go:cgo_import_dynamic runtime._n_system_log_open n_system_log_open "nocturne.core"
//go:cgo_import_dynamic runtime._n_channel_send n_channel_send "nocturne.core"
//go:cgo_import_dynamic runtime._n_channel_receive n_channel_receive "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_open n_document_open "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_size n_document_size "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_write_at n_document_write_at "nocturne.core"

var (
	_n_arguments,
	_n_environment,
	_exit,
	_thread_create_sized,
	_thread_detach,
	_thread_id,
	_thread_stack_bounds,
	_wait_on_address,
	_wake_address,
	_n_yield,
	_n_sleep_until,
	_n_clock_monotonic,
	_n_clock_wall,
	_cpu_info,
	_n_random,
	_n_shared_reserve,
	_n_shared_map,
	_n_memory_release,
	_n_handle_close,
	_n_log,
	_n_system_log_open,
	_n_channel_send,
	_n_channel_receive,
	_n_document_open,
	_n_document_size,
	_n_document_write_at uintptr
)

// Nocturne の値（common/abi.h）。
const (
	_N_ERR_WRONG_KIND = 6

	_N_MEMORY_READ_WRITE = 2
	_N_DOCUMENT_READ     = 1
	_N_CHANNEL_WAIT      = 1

	_N_CLOCK_NEVER = ^uint64(0)
)

// nocturneCall は、nocturneCallC がする C の呼び出し一つ：関数と、整数とポインターの引数（rdi、rsi、rdx、rcx、r8、
// r9）と、rax の結果。
type nocturneCall struct {
	fn   uintptr
	args [6]uintptr
	ret  uintptr
}

// nocturneCallC は C の呼び方の関数で、rdi が指す nocturneCall の呼び出しをする（sys_nocturne_amd64.s）。
func nocturneCallC()

// ncall は、中核のライブラリーの関数 fn を C の呼び方で呼び、rax の値を返す。C のコードはゴルーチンの小さいスタックの
// 上では走れないので、スレッドのスタック（g0。スレッドは中核のライブラリーが作るので、そのスタック）へ移って呼ぶ
// （asmcgocall。g が無くても、g0 の上でも呼べる）。値は rax の 64 bit で、型が狭い戻り値（n_handle、int、bool）は呼ぶ側が
// その型に切って読む。待ちうる呼び出しは、前後に entersyscall と exitsyscall を置く（package syscall）。
//
//go:nosplit
func ncall(fn uintptr, a0, a1, a2, a3, a4, a5 uintptr) uintptr {
	c := nocturneCall{fn: fn, args: [6]uintptr{a0, a1, a2, a3, a4, a5}}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(nocturneCallC)), noescape(unsafe.Pointer(&c)))
	return c.ret
}

// package syscall の呼び出しの口：rawCall は待たない関数、call は待ちうる関数（呼んでいる間、ほかのゴルーチンが
// P を使える）。どちらも結果は rax の値。
//
//go:linkname syscall_rawCall syscall.rawCall
//go:nosplit
func syscall_rawCall(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr {
	return ncall(fn, a0, a1, a2, a3, a4, a5)
}

//go:linkname syscall_call syscall.call
//go:nosplit
func syscall_call(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr {
	entersyscall()
	r := ncall(fn, a0, a1, a2, a3, a4, a5)
	exitsyscall()
	return r
}

type mOS struct {
	waitsema uint32 // semaphore for parking on locks
}

// ---- clocks ----

// nanotime1 は単調時計、walltime は壁時計（UTC）。どちらも中核のライブラリーが時計のページから読む（カーネルに入らない）。
//
//go:nosplit
func nanotime1() int64 {
	return int64(ncall(_n_clock_monotonic, 0, 0, 0, 0, 0, 0))
}

//go:nosplit
func walltime() (sec int64, nsec int32) {
	ns := int64(ncall(_n_clock_wall, 0, 0, 0, 0, 0, 0))
	return ns / 1e9, int32(ns % 1e9)
}

// nocturneAfter is the monotonic deadline ns from now.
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
	ncall(_wait_on_address, uintptr(unsafe.Pointer(addr)), uintptr(val), uintptr(deadline), 0, 0, 0)
}

//go:nosplit
func futexwakeup(addr *uint32, cnt uint32) {
	if cnt == 0 {
		return // Nocturne would wake every waiter
	}
	ncall(_wake_address, uintptr(unsafe.Pointer(addr)), uintptr(cnt), 0, 0, 0, 0)
}

// struct kabi_cpuinfo（common/abi.h）
type nocturneCPUInfo struct {
	version, detected, online, workers, scheduler, flags uint32
	parallelJobs, workerChunks                           uint64
}

func getCPUCount() int32 {
	var info nocturneCPUInfo
	if int64(ncall(_cpu_info, uintptr(unsafe.Pointer(&info)), 0, 0, 0, 0, 0)) < 0 || info.scheduler == 0 {
		return 1
	}
	return int32(info.scheduler)
}

// 新しいスレッドの最初の関数（sys_nocturne_amd64.s）：中核のライブラリーが作ったスレッドで、C の関数 void (void *m)
// として呼ばれる。
func tstart_nocturne()

// newosproc は、中核のライブラリーにスレッドを作らせる（thread_create_sized）。スレッドの区画と TLS（g の場所）と
// スタックは中核のライブラリーが作り（mStackIsSystemAllocated）、スレッドは tstart_nocturne(mp) から始まる。
// mstart が戻ると、tstart_nocturne は中核のライブラリーへ戻り、中核のライブラリーがスレッドを終える。だれも join しない
// ので、作ったらすぐ detach する。
//
// May run with m.p==nil, so write barriers are not allowed.
//
//go:nowritebarrier
func newosproc(mp *m) {
	tid := int64(ncall(_thread_create_sized, abi.FuncPCABI0(tstart_nocturne), uintptr(unsafe.Pointer(mp)), 0, 0, 0, 0))
	if tid < 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; result ", -tid, ")\n")
		throw("newosproc")
	}
	ncall(_thread_detach, uintptr(tid), 0, 0, 0, 0, 0)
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
	gp.m.procid = uint64(int32(ncall(_thread_id, 0, 0, 0, 0, 0, 0)))
	if gp.m == &m0 {
		return // rt0_go took its g0 stack from the main stack
	}
	// mstart0 guessed the bounds of the system stack; take the real ones.
	var lo, hi uintptr
	if int64(ncall(_thread_stack_bounds, uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&hi)), 0, 0, 0, 0)) < 0 {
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
	ncall(_n_yield, 0, 0, 0, 0, 0, 0)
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
	ncall(_n_sleep_until, uintptr(nocturneAfter(int64(usec)*1000)), 0, 0, 0, 0, 0)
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

// goenvs は、起動の環境（中核のライブラリーの n_environment："NAME=value" の、NULL で終わる列）。引数は
// _rt0_amd64_nocturne が n_arguments で引いて rt0_go に渡す。
func goenvs() {
	environment := (**byte)(unsafe.Pointer(ncall(_n_environment, 0, 0, 0, 0, 0, 0)))
	n := int32(0)
	for environment != nil && argv_index(environment, n) != nil {
		n++
	}
	envs = make([]string, n)
	for i := int32(0); i < n; i++ {
		envs[i] = gostring(argv_index(environment, i))
	}
}

// exit は、プロセスを終える。中核のライブラリーの exit は、終わりの処理（読み込んだライブラリーの破棄子と fini、
// 出力の出し切り）を走らせてから終える。どのスレッドからも呼べる。
//
//go:nosplit
func exit(code int32) {
	ncall(_exit, uintptr(code), 0, 0, 0, 0, 0)
	for {
	}
}

func readRandom(r []byte) int {
	if len(r) == 0 || int64(ncall(_n_random, uintptr(unsafe.Pointer(&r[0])), uintptr(len(r)), 0, 0, 0, 0)) < 0 {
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

// nocturneLog is the system log handle, opened for the runtime's own
// messages when the app was launched without a log stream; -1 until then.
var nocturneLog int32 = -1

// writeErrStream writes the runtime's own messages (writeErrData) on the
// app's log stream, or in the system log when its launcher gave it none.
//
//go:nosplit
func writeErrStream(p unsafe.Pointer, n int32) {
	fd := int32(ncall(_n_log, 0, 0, 0, 0, 0, 0))
	if fd < 0 {
		h := atomic.Load((*uint32)(unsafe.Pointer(&nocturneLog)))
		if int32(h) < 0 {
			opened := int32(ncall(_n_system_log_open, 0, 0, 0, 0, 0, 0))
			if opened < 0 {
				return
			}
			if !atomic.Cas((*uint32)(unsafe.Pointer(&nocturneLog)), h, uint32(opened)) {
				ncall(_n_handle_close, uintptr(opened), 0, 0, 0, 0, 0)
			}
			h = atomic.Load((*uint32)(unsafe.Pointer(&nocturneLog)))
		}
		fd = int32(h)
	}
	write(uintptr(fd), p, n)
}

// write1 sends a message on output handle fd. A document handle takes the
// bytes at its end.
//
//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32 {
	r := int64(ncall(_n_channel_send, fd, uintptr(p), uintptr(n), ^uintptr(0), 0, 0))
	if r == -_N_ERR_WRONG_KIND {
		size := int64(ncall(_n_document_size, fd, 0, 0, 0, 0, 0))
		if size < 0 {
			return int32(size)
		}
		r = int64(ncall(_n_document_write_at, fd, uintptr(size), uintptr(p), uintptr(n), 0, 0))
	}
	if r < 0 {
		return int32(r)
	}
	return n
}

// read receives the next message on input handle fd.
func read(fd int32, p unsafe.Pointer, n int32) int32 {
	return int32(int64(ncall(_n_channel_receive, uintptr(fd), uintptr(p), uintptr(n), _N_CHANNEL_WAIT, 0, 0)))
}

// open opens a document for reading.
func open(name *byte, mode, perm int32) int32 {
	return int32(ncall(_n_document_open, uintptr(unsafe.Pointer(name)), _N_DOCUMENT_READ, 0, 0, 0, 0))
}

func closefd(fd int32) int32 {
	return int32(int64(ncall(_n_handle_close, uintptr(fd), 0, 0, 0, 0, 0)))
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
