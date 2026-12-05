// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package runtime

import (
	"internal/abi"
	"internal/runtime/atomic"
	"internal/runtime/sys"
	"unsafe"
)

// Nocturne の runtime の OS の層。OS の機能は中核のライブラリー core.NLIB の API（Nocturne の
// user/runtime/include/nocturne/core.h）で、イメージはライブラリーの名前 "core" と呼び出しの形の印で取り込む
// （cmd/link/internal/ld/nos.go）。関数は call_nocturne.go の口で、スレッドのスタックの上で呼ぶ。
//
// プロセスが OS から受け取るのは、起動のフレーム（n_process_startup）のハンドルと、起動した者が渡した NFrame と
// ハンドルだけである。標準の入出力、引数の文字列の並び、環境の変数、シグナルは OS に無い。

//go:cgo_import_dynamic runtime._n_process_startup n_process_startup "core" "fn()->ptr"
//go:cgo_import_dynamic runtime._n_process_exit n_process_exit "core" "fn(i64)->void"
//go:cgo_import_dynamic runtime._n_thread_create n_thread_create "core" "fn(i64,ptr,ptr,i64,ptr)->i64"
//go:cgo_import_dynamic runtime._n_handle_close n_handle_close "core" "fn(i64)->i64"
//go:cgo_import_dynamic runtime._n_handle_query n_handle_query "core" "fn(i64,aggdata<16.8>,ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_handle_call n_handle_call "core" "fn(i64,i64,ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_handle_watch n_handle_watch "core" "fn(i64,i64,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_object_create n_object_create "core" "fn(aggdata<16.8>,i64,ptr,ptr)->i64"
//go:cgo_import_dynamic runtime._n_wait_on_address n_wait_on_address "core" "fn(ptr,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_wake_address n_wake_address "core" "fn(ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_clock_monotonic n_clock_monotonic "core" "fn()->i64"
//go:cgo_import_dynamic runtime._n_clock_wall n_clock_wall "core" "fn()->i64"
//go:cgo_import_dynamic runtime._n_clock_after n_clock_after "core" "fn(i64)->i64"
//go:cgo_import_dynamic runtime._n_sleep_until n_sleep_until "core" "fn(i64)->void"
//go:cgo_import_dynamic runtime._n_memory_reserve n_memory_reserve "core" "fn(i64,i64,i64,i64,i64,i64,ptr)->i64"
//go:cgo_import_dynamic runtime._n_memory_commit n_memory_commit "core" "fn(i64,ptr,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_memory_decommit n_memory_decommit "core" "fn(i64,ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_memory_protect n_memory_protect "core" "fn(i64,ptr,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_memory_release n_memory_release "core" "fn(i64,ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_memory_page_bytes n_memory_page_bytes "core" "fn()->i64"
//go:cgo_import_dynamic runtime._n_section_map n_section_map "core" "fn(i64,i64,i64,i64,i64,ptr)->i64"
//go:cgo_import_dynamic runtime._n_random n_random "core" "fn(ptr,i64)->i64"
//go:cgo_import_dynamic runtime._n_cq_wait n_cq_wait "core" "fn(i64,ptr,i64,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_io_enter n_io_enter "core" "fn(i64,i64,i64,i64)->i64"
//go:cgo_import_dynamic runtime._n_frame_head n_frame_head "core" "fn(aggdata<16.8>,i64,i64)->aggdata<56.8>"
//go:cgo_import_dynamic runtime._n_frame_is n_frame_is "core" "fn(ptr,aggdata<16.8>)->bool"
//go:cgo_import_dynamic runtime._n_frame_fits n_frame_fits "core" "fn(ptr,i64)->bool"
//go:cgo_import_dynamic runtime._n_frame_payload n_frame_payload "core" "fn(ptr)->ptr"
//go:cgo_import_dynamic runtime._n_frame_handles n_frame_handles "core" "fn(ptr)->ptr"
//go:cgo_import_dynamic runtime._n_frame_slice_fits n_frame_slice_fits "core" "fn(ptr,aggdata<16.8>,i64)->bool"
//go:cgo_import_dynamic runtime._n_frame_text n_frame_text "core" "fn(ptr,aggdata<16.8>)->aggdata<16.8>"

var (
	_n_process_startup,
	_n_process_exit,
	_n_thread_create,
	_n_handle_close,
	_n_handle_query,
	_n_handle_call,
	_n_handle_watch,
	_n_object_create,
	_n_wait_on_address,
	_n_wake_address,
	_n_clock_monotonic,
	_n_clock_wall,
	_n_clock_after,
	_n_sleep_until,
	_n_memory_reserve,
	_n_memory_commit,
	_n_memory_decommit,
	_n_memory_protect,
	_n_memory_release,
	_n_memory_page_bytes,
	_n_section_map,
	_n_random,
	_n_cq_wait,
	_n_io_enter,
	_n_frame_head,
	_n_frame_is,
	_n_frame_fits,
	_n_frame_payload,
	_n_frame_handles,
	_n_frame_slice_fits,
	_n_frame_text uintptr
)

// 中核のライブラリーの値（core/*.h）。
const (
	_N_CLOCK_NEVER = ^uint64(0)

	_N_MEMORY_NONE         = 0
	_N_MEMORY_READ         = 1
	_N_MEMORY_WRITE        = 2
	_N_MEMORY_SHADOW_STACK = 4

	_N_THREAD_YIELD = 2

	_N_ERR_NOT_READY   = 9
	_N_ERR_TOO_LARGE   = 13
	_N_ERR_IO          = 15
	_N_ERR_UNSUPPORTED = 16

	_N_STORE_APPEND = 12
)

// nframe は struct n_frame（core/frame.h）。
type nframe struct {
	magic, headerBytes, schemaLo, schemaHi, payloadBytes, handleCount, crc32c uint64
}

// nschema は struct n_schema。
type nschema struct{ lo, hi uint64 }

// nstartup は struct n_startup_frame（core/process.h）。
type nstartup struct {
	bytes       uint64
	process     int64
	thread      int64
	job         int64
	program     int64
	system      int64
	frame       uintptr
	frameBytes  uint64
	handles     uintptr
	handleCount uint64
}

type mOS struct {
	thread   int64  // このスレッドの自分のハンドル（入口の rdx。最初のスレッドは起動のフレームの thread）
	waitsema uint64 // 錠で眠る時の数（lock_nocturne.go）。番地の待ちは 8 byte の語で行う
	call     ncall  // runtime の中の呼び出しの欄（call_nocturne.go の ncallM）

	// g0 との切り替え（stack_nocturne.go）。
	g0point    nstackPoint // g0 が止まった所
	shadowBase uintptr     // スレッドのシャドウスタックの、mstart1 の中の高さ（asminit が書く）
	reqKind    uintptr     // nocturneReq*
	reqFn      uintptr
	reqArg     uintptr
	reqRet     uintptr
	reqG       guintptr // 頼んだゴルーチン
}

// プログラムの入口（rt0_nocturne_amd64.s）。
//
//go:cgo_nocturne_entry _rt0_amd64_nocturne "f(*c:t(15:n_startup_frame))->long"

// nocturneStartup は起動のフレームの番地（中核のライブラリーの記憶で、プロセスの終わりまで有る）。
var nocturneStartup uintptr

//go:nosplit
func startup() *nstartup {
	if nocturneStartup == 0 {
		nocturneStartup = uintptr(ncall0(_n_process_startup))
	}
	return (*nstartup)(unsafe.Pointer(nocturneStartup))
}

// ntext は、Go の文字列を n_text の二つの整数のレジスター（§0 の構造体の規則 2）にする。
//
//go:nosplit
func ntext(s string) (ptr, n uint64) {
	return uint64(uintptr(unsafe.Pointer(unsafe.StringData(s)))), uint64(len(s))
}

// NFrame（core/frame.h）の頭を作り、受けた NFrame を確かめて読むのは中核のライブラリーの関数で、runtime は頭の欄を
// 自分で解釈しない（core/frame.h の冒頭の注釈）。

// nframeHead は、中身 payload byte と添付 handles 個を持つ NFrame の頭（n_frame_head。結果は 56 byte の構造体なので、
// 置き場の番地を隠れた最初の引数で渡す：§0 の構造体の規則 3）。
//
//go:nosplit
func nframeHead(schema nschema, payload, handles uint64) (head nframe) {
	c := ncall{fn: _n_frame_head}
	c.ints = [6]uint64{uint64(uintptr(unsafe.Pointer(&head))), schema.lo, schema.hi, payload, handles}
	nocturneRawCall(&c)
	return head
}

// nframeOpen は、bytes byte の置き場 buf にある答えの NFrame がスキーマ schema の物として収まっていれば、その中身の先頭を
// 返す。
//
//go:nosplit
func nframeOpen(buf unsafe.Pointer, bytes uintptr, schema nschema) unsafe.Pointer {
	if uint8(ncall2(_n_frame_fits, uint64(uintptr(buf)), uint64(bytes))) == 0 ||
		uint8(ncall3(_n_frame_is, uint64(uintptr(buf)), schema.lo, schema.hi)) == 0 {
		return nil
	}
	return unsafe.Pointer(uintptr(ncall1(_n_frame_payload, uint64(uintptr(buf)))))
}

// nframeSlice は struct n_frame_slice。
type nframeSlice struct{ at, count uint64 }

// nframeText は、確かめた NFrame の中の字の並び s（収まらなければ空）。
func nframeText(frame unsafe.Pointer, s nframeSlice) string {
	if uint8(ncall4(_n_frame_slice_fits, uint64(uintptr(frame)), s.at, s.count, 1)) == 0 {
		return ""
	}
	c := ncall{fn: _n_frame_text}
	c.ints[0], c.ints[1], c.ints[2] = uint64(uintptr(frame)), s.at, s.count
	nocturneRawCall(&c)
	return string(unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.rets[0]))), c.rets[1]))
}

// nocturneQuery は、ハンドル h の問い name の答え（スキーマ schema の NFrame）を buf に受け、中身の先頭を返す。答えが
// 無いか形が違えば nil。中身の構造体の欄は足すことでだけ広がるので、読む側は自分の知る大きさを payload の大きさと比べる。
func nocturneQuery(h int64, name string, schema nschema, buf unsafe.Pointer, bytes uintptr) unsafe.Pointer {
	p, n := ntext(name)
	if int64(ncall5(_n_handle_query, uint64(h), p, n, uint64(uintptr(buf)), uint64(bytes))) < 0 {
		return nil
	}
	return nframeOpen(buf, bytes, schema)
}

// nqueryBuf は、問いの答えを受ける置き場。
type nqueryBuf struct {
	head    nframe
	payload [512]byte
}

// nocturneQueryInto は、答えの中身を out（大きさ bytes の構造体）へ写す。答えの中身が短ければ後ろは 0。
func nocturneQueryInto(h int64, name string, schema nschema, out unsafe.Pointer, bytes uintptr) bool {
	var buf nqueryBuf
	payload := nocturneQuery(h, name, schema, unsafe.Pointer(&buf), unsafe.Sizeof(buf))
	if payload == nil {
		return false
	}
	avail := uintptr(unsafe.Pointer(&buf)) + unsafe.Sizeof(buf) - uintptr(payload)
	memclrNoHeapPointers(out, bytes)
	memmove(out, payload, min(bytes, uintptr(buf.head.payloadBytes), avail))
	return true
}

// ---- 時計 ----

//go:nosplit
func nanotime1() int64 {
	return int64(ncall0(_n_clock_monotonic))
}

//go:nosplit
func walltime() (sec int64, nsec int32) {
	ns := int64(ncall0(_n_clock_wall))
	sec, n := ns/1e9, ns%1e9
	if n < 0 {
		sec, n = sec-1, n+1e9
	}
	return sec, int32(n)
}

// nocturneAfter は今から ns 後の期限（単調時計）。負と 0 は今。
//
//go:nosplit
func nocturneAfter(ns int64) uint64 {
	return ncall1(_n_clock_after, uint64(max(ns, 0)))
}

//go:nosplit
func usleep(usec uint32) {
	ncall1(_n_sleep_until, nocturneAfter(int64(usec)*1000))
}

//go:nosplit
func usleep_no_g(usec uint32) {
	usleep(usec)
}

// osyield は、呼んだスレッドの残りの時間を譲る（N_THREAD_YIELD は、どのスレッドのハンドルで呼んでも呼んだスレッドに
// 効く：core/process.h）。M が無くても使える、プロセスの最初のスレッドのハンドルで呼ぶ。
//
//go:nosplit
func osyield() {
	ncall4(_n_handle_call, uint64(startup().thread), _N_THREAD_YIELD, 0, 0)
}

//go:nosplit
func osyield_no_g() {
	osyield()
}

// ---- スレッド ----

// 番地の待ち（n_wait_on_address、n_wake_address）は 8 byte に揃った語で行う。

//go:nosplit
func nocturneWait(addr *uint64, val uint64, ns int64) {
	deadline := _N_CLOCK_NEVER
	if ns >= 0 {
		deadline = nocturneAfter(ns)
	}
	ncall3(_n_wait_on_address, uint64(uintptr(unsafe.Pointer(addr))), val, deadline)
}

//go:nosplit
func nocturneWake(addr *uint64, count uint64) {
	ncall2(_n_wake_address, uint64(uintptr(unsafe.Pointer(addr))), count)
}

// N_JOB_CPUS_SCHEMA と struct n_job_cpus（core/job.h）。
var nocturneJobCPUsSchema = nschema{0xf19b08efca95e534, 0x0a28c0049ff1a944}

type njobCPUs struct{ detected, online, usable, nodes uint64 }

func getCPUCount() int32 {
	var cpus njobCPUs
	if !nocturneQueryInto(startup().job, "cpus", nocturneJobCPUsSchema, unsafe.Pointer(&cpus), unsafe.Sizeof(cpus)) ||
		cpus.usable == 0 {
		throw("runtime: cannot read the job's usable CPUs")
	}
	return int32(min(cpus.usable, 1<<31-1))
}

// 新しいスレッドの入口（sys_nocturne_amd64.s）：中核のライブラリーが作ったスレッドで、§0 の関数
// void (void *context, n_handle thread) として、mp を AX、自分のハンドルを DX に受けて呼ばれる。
func tstart_nocturne()

//go:cgo_nocturne_entry runtime.tstart_nocturne "f(*void,long)->void"

// newosproc は、中核のライブラリーにスレッドを作らせる。スタックとスレッドごとのデータ（g の場所）は中核のライブラリーが
// 作り（mStackIsSystemAllocated）、スレッドは tstart_nocturne(mp, thread) から始まる。mstart が戻ると tstart_nocturne は
// 中核のライブラリーへ戻り、スレッドが終わる。作った側のハンドルは使わないので閉じる（スレッドは自分のハンドルを持つ）。
//
// May run with m.p==nil, so write barriers are not allowed.
//
//go:nowritebarrier
func newosproc(mp *m) {
	var thread int64
	r := int64(ncall5(_n_thread_create, uint64(startup().job), uint64(abi.FuncPCABI0(tstart_nocturne)),
		uint64(uintptr(unsafe.Pointer(mp))), 0, uint64(uintptr(unsafe.Pointer(&thread)))))
	if r < 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; result ", -r, ")\n")
		throw("newosproc")
	}
	ncall1(_n_handle_close, uint64(thread))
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

func mpreinit(mp *m) {}

// N_THREAD_STACK_SCHEMA と struct n_thread_stack（core/process.h）。
var nocturneThreadStackSchema = nschema{0xf8ef4718a795e089, 0x563995156337585b}

type nthreadStack struct{ base, bytes, shadowBase, shadowBytes uint64 }

// minit は、スレッドのスタックの本当の範囲を g0 に入れる（rt0_go と mstart0 は範囲を推し量る）。
func minit() {
	gp := getg()
	if gp.m == &m0 {
		gp.m.thread = startup().thread
	}
	gp.m.procid = uint64(gp.m.thread)
	var st nthreadStack
	if !nocturneQueryInto(gp.m.thread, "stack", nocturneThreadStackSchema, unsafe.Pointer(&st), unsafe.Sizeof(st)) {
		throw("minit: cannot read the thread's stack")
	}
	lo, hi := uintptr(st.base), uintptr(st.base+st.bytes)
	g0 := gp.m.g0
	if sp := sys.GetCallerSP(); sp <= lo || sp > hi {
		print("runtime: thread stack [", hex(lo), ", ", hex(hi), ") does not hold sp ", hex(sp), "\n")
		throw("minit: bad thread stack")
	}
	g0.stack.lo, g0.stack.hi = lo, hi
	g0.stackguard0 = g0.stack.lo + stackGuard
	g0.stackguard1 = g0.stackguard0
}

func unminit() {}

//go:nowritebarrierrec
func mdestroy(mp *m) {}

// ---- 始まりと終わり ----

func osinit() {
	numCPUStartup = getCPUCount()
	physPageSize = uintptr(ncall0(_n_memory_page_bytes))
}

// N_STORE_PATH_SCHEMA と struct n_store_path（core/store.h）。
var nocturneStorePathSchema = nschema{0x539408a6a632be02, 0xab4c7deba2ca7aa4}

// goenvs：OS は引数の文字列の並びも環境の変数も持たない（core/process.h）。os.Args は、起動したノードの表示の完全な
// パスだけで、環境はプロセスの中だけの物（syscall の Setenv が書く）。
func goenvs() {
	argslice = []string{nocturneNodePath(startup().program)}
}

// nocturneNodePath は、ノード h の表示の完全なパス（問い "path"）。
func nocturneNodePath(h int64) string {
	var buf struct {
		head    nframe
		payload [4096]byte
	}
	payload := nocturneQuery(h, "path", nocturneStorePathSchema, unsafe.Pointer(&buf), unsafe.Sizeof(buf))
	if payload == nil || buf.head.payloadBytes < uint64(unsafe.Sizeof(nframeSlice{})) {
		return ""
	}
	return nframeText(unsafe.Pointer(&buf), *(*nframeSlice)(payload))
}

//go:nosplit
func exit(code int32) {
	ncall1(_n_process_exit, uint64(int64(code)))
	for {
	}
}

func readRandom(r []byte) int {
	if len(r) == 0 || int64(ncall2(_n_random, uint64(uintptr(unsafe.Pointer(&r[0]))), uint64(len(r)))) < 0 {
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

// ---- 番号で指す流れ ----
//
// OS は番号で指す流れ（標準の入出力）とパスで開く口を持たないので、runtime の read と open は「無い」と答え、write は
// 標準の流れの番号（0〜2）に「無い」と答える。ほかの fd は、debug.SetCrashOutput が渡したファイルのハンドルで、
// クラッシュの出力をその終わりに足す（N_STORE_APPEND）。死にかけのスレッドからも書けるよう、gopark を使わず、自分の
// io_ring と completion_queue で完了を待つ。

// nocturneCrash は、クラッシュの出力の io_ring と、その完了の待ち行列。初めて書く時に作る。
var nocturneCrash struct {
	lock    uint32 // 書き手を一人にする
	ring    int64
	cq      int64
	ringMap uintptr // *nring。書き込みの障壁の要らない死にかけの道で書くので番地で持つ
}

//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32 {
	if fd <= 2 {
		return -_N_ERR_UNSUPPORTED
	}
	var r int32
	systemstack(func() {
		for !atomic.Cas(&nocturneCrash.lock, 0, 1) {
			osyield()
		}
		r = nocturneAppend(int64(fd), p, n)
		atomic.Store(&nocturneCrash.lock, 0)
	})
	return r
}

// nocturneAppend は、ファイル h の終わりに p の n byte を足し、完了を待つ。スレッドのスタックの上で呼ぶ。
func nocturneAppend(h int64, p unsafe.Pointer, n int32) int32 {
	c := &nocturneCrash
	if c.ring == 0 {
		cq := struct{ entries, concurrency uint64 }{1, 0}
		var section int64
		c.cq = nocturneCreate("completion_queue", nocturneCompletionQueueCreateSchema, unsafe.Pointer(&cq),
			unsafe.Sizeof(cq), 0, &section)
		ncall1(_n_handle_close, uint64(section))
		ring := struct{ entries, cq uint64 }{1, 1}
		c.ring = nocturneCreate("io_ring", nocturneIORingCreateSchema, unsafe.Pointer(&ring), unsafe.Sizeof(ring),
			c.cq, &section)
		c.ringMap = uintptr(unsafe.Pointer(nocturneMapRing(section)))
	}
	r := (*nring)(unsafe.Pointer(c.ringMap))
	produced := r.word(r.produced)
	at := atomic.Load64(produced)
	*(*nsqe)(add(unsafe.Pointer(r), uintptr(r.entries)+uintptr(at&(r.capacity-1))*unsafe.Sizeof(nsqe{}))) =
		nsqe{op: _N_STORE_APPEND, handle: h, args: [4]uint64{uint64(uintptr(p)), uint64(n)}}
	atomic.Store64(produced, at+1)
	if int64(ncall4(_n_io_enter, uint64(c.ring), 1, 1, _N_CLOCK_NEVER)) < 0 {
		return -_N_ERR_IO
	}
	var done ncompletion
	if int64(ncall5(_n_cq_wait, uint64(c.cq), uint64(uintptr(unsafe.Pointer(&done))), 1, 1, _N_CLOCK_NEVER)) < 1 ||
		done.result < 0 {
		return -_N_ERR_IO
	}
	return n
}

func read(fd int32, p unsafe.Pointer, n int32) int32 {
	return -_N_ERR_UNSUPPORTED
}

func open(name *byte, mode, perm int32) int32 {
	return -1
}

func closefd(fd int32) int32 {
	return -_N_ERR_UNSUPPORTED
}

// ---- シグナルは無い ----
//
// プログラムは、プロセスのハンドルで止められる。CPU の例外はプロセスを終わらせ、起動した者が終わりの記録
// （N_PROCESS_QUERY_END）で読む。ゴルーチンは協調して譲る。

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

func sigsave(p *sigset) {}

func msigrestore(sigmask sigset) {}

//go:nosplit
//go:nowritebarrierrec
func clearSignalHandlers() {}

func sigblock(exiting bool) {}

func initsig(preinit bool) {}

func signame(sig uint32) string {
	return ""
}

func preemptM(mp *m) {}

func setProcessCPUProfiler(hz int32) {}
func setThreadCPUProfiler(hz int32)  {}
func sigdisable(uint32)              {}
func sigenable(uint32)               {}
func sigignore(uint32)               {}

func os_sigpipe() {}

func madvise(addr unsafe.Pointer, n uintptr, flags int32) int32 { return 0 }
