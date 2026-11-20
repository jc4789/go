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

// Nocturne system calls (common/abi.h of Nocturne). A failed call returns
// a negated Nocturne result code.
const (
	_SYS_SLEEP               = 19
	_SYS_CPU_INFO            = 38
	_SYS_THREAD_CREATE       = 45
	_SYS_WAIT_ADDRESS        = 48
	_SYS_WAKE_ADDRESS        = 49
	_SYS_THREAD_STACK_BOUNDS = 58
	_SYS_SHARED_RESERVE      = 88
	_SYS_HANDLE_CLOSE        = 128
	_SYS_DOCUMENT_OPEN       = 130
	_SYS_DOCUMENT_WRITE_AT   = 132
	_SYS_DOCUMENT_SIZE       = 133
	_SYS_CHANNEL_SEND        = 145
	_SYS_CHANNEL_RECEIVE     = 146
	_SYS_SYSTEM_LOG_OPEN     = 160
	_SYS_RANDOM              = 165
	_SYS_MEMORY_RELEASE      = 167
	_SYS_SHARED_MAP          = 169
)

const (
	_N_ERR_WRONG_KIND = 6

	_N_MEMORY_READ_WRITE = 2
	_N_DOCUMENT_READ     = 1
	_N_CHANNEL_WAIT      = 1

	_N_CLOCK_NEVER = ^uint64(0)
)

// syscall5 makes Nocturne system call n.
//
//go:noescape
func syscall5(n, a1, a2, a3, a4, a5 uintptr) int64

// nocturneEntry は、このプロセスの入口の像の番地（struct n_start の entry）。システムの呼出しは全部、その溝
// （common/abi.h）の呼出し。この package と package syscall のアセンブリーが読む。
//
//go:linkname nocturneEntry
var nocturneEntry uintptr

// 新しいスレッドの最初の命令（sys_nocturne_amd64.s）。
func tstart_nocturne()

// nocturneStart は、カーネルが入口の第三引数で渡す struct n_start（common/abi.h）。_rt0_amd64_nocturne が記録し、
// プログラムの最初のスタックにある。
var nocturneStart *struct {
	entry       uintptr       // 入口の像の番地
	image       nocturneImage // このプログラムのイメージ
	environment **byte        // NULL で終わる
	folder      *byte         // 完全なパスか NULL
	program     *byte         // 走っているプログラムの文書の完全なパス
	input       int32         // このアプリの入力の流れ。-1 は無い
	output      int32         // 出力の流れ。-1 は無い
	log         int32         // 記録の流れ。-1 は無い
	terminal    uint32        // 端末へつながる流れ（N_STREAM_*）
	interrupts  int32         // Ctrl+C の知らせを受ける channel。-1 は無い
	reserved    uint32
}

// nocturneImage は struct n_image（common/abi.h）：カーネルがマップしたイメージ。番地は全部マップした先の番地。
// Go のプログラムは init、fini、TLS、アンワインドの表を持たない（それぞれ 0）。
type nocturneImage struct {
	base, span, entry   uintptr
	init, fini, tls     nocturneImageRange
	tlsBytes, tlsAlign  uint64
	unwindIndex, unwind nocturneImageRange
}

type nocturneImageRange struct {
	address, bytes uintptr
}

// 起動の欄を package syscall へ：作業フォルダー、走っているプログラムの完全なパス、このアプリの入力・出力・記録の
// 流れ（-1 は無い）と、端末へつながる流れ（N_STREAM_*）。
//
//go:linkname syscall_runtime_start syscall.runtime_start
func syscall_runtime_start() (folder, program string, streams [3]int32, terminal uint32) {
	s := nocturneStart
	if s.folder != nil {
		folder = gostring(s.folder)
	}
	if s.program != nil {
		program = gostring(s.program)
	}
	return folder, program, [3]int32{s.input, s.output, s.log}, s.terminal
}

type mOS struct {
	waitsema uint32 // semaphore for parking on locks
}

// ---- clocks ----

// The clocks are code of the entry image: the monotonic one and the wall
// clock, in ns (sys_nocturne_amd64.s).
func nanotime1() int64
func nocturneWall() int64

//go:nosplit
func walltime() (sec int64, nsec int32) {
	ns := nocturneWall()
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
	syscall5(_SYS_WAIT_ADDRESS, uintptr(unsafe.Pointer(addr)), uintptr(val), uintptr(deadline), 0, 0)
}

//go:nosplit
func futexwakeup(addr *uint32, cnt uint32) {
	if cnt == 0 {
		return // Nocturne would wake every waiter
	}
	syscall5(_SYS_WAKE_ADDRESS, uintptr(unsafe.Pointer(addr)), uintptr(cnt), 0, 0, 0)
}

// struct n_cpuinfo
type nocturneCPUInfo struct {
	version, detected, online, workers, scheduler, flags uint32
	parallelJobs, workerChunks                           uint64
}

func getCPUCount() int32 {
	var info nocturneCPUInfo
	if syscall5(_SYS_CPU_INFO, uintptr(unsafe.Pointer(&info)), 0, 0, 0, 0) < 0 || info.scheduler == 0 {
		return 1
	}
	return int32(info.scheduler)
}

// May run with m.p==nil, so write barriers are not allowed.
//
//go:nowritebarrier
func newosproc(mp *m) {
	// The thread gets a stack of its own from the system
	// (mStackIsSystemAllocated) and starts in tstart_nocturne.
	r := syscall5(_SYS_THREAD_CREATE, abi.FuncPCABI0(mstart), uintptr(unsafe.Pointer(mp)), abi.FuncPCABI0(tstart_nocturne), 0, 0)
	if r < 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; result ", -r, ")\n")
		throw("newosproc")
	}
}

//go:nosplit
func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	throw("newosproc0: not implemented")
}

//go:nosplit
func exitThread(wait *atomic.Uint32)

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
	if gp.m == &m0 {
		return // rt0_go took its g0 stack from the main stack
	}
	// mstart0 guessed the bounds of the system stack; take the real ones.
	var lo, hi uintptr
	if syscall5(_SYS_THREAD_STACK_BOUNDS, uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&hi)), 0, 0, 0) < 0 {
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
func osyield()

//go:nosplit
func osyield_no_g() {
	osyield()
}

// usleep sleeps for at least usec microseconds: until the monotonic
// deadline that far from now.
//
//go:nosplit
func usleep(usec uint32) {
	syscall5(_SYS_SLEEP, uintptr(nocturneAfter(int64(usec)*1000)), 0, 0, 0, 0)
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

func goenvs() {
	environment := nocturneStart.environment
	n := int32(0)
	for argv_index(environment, n) != nil {
		n++
	}
	envs = make([]string, n)
	for i := int32(0); i < n; i++ {
		envs[i] = gostring(argv_index(environment, i))
	}
}

//go:nosplit
func exit(code int32)

func readRandom(r []byte) int {
	if len(r) == 0 || syscall5(_SYS_RANDOM, uintptr(unsafe.Pointer(&r[0])), uintptr(len(r)), 0, 0, 0) < 0 {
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
	fd := nocturneStart.log
	if fd < 0 {
		h := atomic.Load((*uint32)(unsafe.Pointer(&nocturneLog)))
		if int32(h) < 0 {
			opened := syscall5(_SYS_SYSTEM_LOG_OPEN, 0, 0, 0, 0, 0)
			if opened < 0 {
				return
			}
			if !atomic.Cas((*uint32)(unsafe.Pointer(&nocturneLog)), h, uint32(opened)) {
				syscall5(_SYS_HANDLE_CLOSE, uintptr(opened), 0, 0, 0, 0)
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
	r := syscall5(_SYS_CHANNEL_SEND, fd, uintptr(p), uintptr(n), ^uintptr(0), 0)
	if r == -_N_ERR_WRONG_KIND {
		size := syscall5(_SYS_DOCUMENT_SIZE, fd, 0, 0, 0, 0)
		if size < 0 {
			return int32(size)
		}
		r = syscall5(_SYS_DOCUMENT_WRITE_AT, fd, uintptr(size), uintptr(p), uintptr(n), 0)
	}
	if r < 0 {
		return int32(r)
	}
	return n
}

// read receives the next message on input handle fd.
func read(fd int32, p unsafe.Pointer, n int32) int32 {
	return int32(syscall5(_SYS_CHANNEL_RECEIVE, uintptr(fd), uintptr(p), uintptr(n), _N_CHANNEL_WAIT, 0))
}

// open opens a document for reading.
func open(name *byte, mode, perm int32) int32 {
	return int32(syscall5(_SYS_DOCUMENT_OPEN, uintptr(unsafe.Pointer(name)), _N_DOCUMENT_READ, 0, 0, 0))
}

func closefd(fd int32) int32 {
	return int32(syscall5(_SYS_HANDLE_CLOSE, uintptr(fd), 0, 0, 0, 0))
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
