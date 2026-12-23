// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package core

import (
	"errors"
	"internal/abi"
	"internal/oserror"
	"internal/strconv"
	"runtime"
	"unsafe"
)

// ---- 結果（core/result.h） ----

// Error は、失敗の種類（N_ERR_*。正の値）。syscall.Errno はこの型の別名で、OS の失敗はそのまま Go の移植できる
// パッケージ（os、net、io/fs）の誤りになる。
type Error int64

const (
	ErrNotFound Error = 1 + iota
	ErrExists
	ErrDenied
	ErrNoMemory
	ErrInvalid
	ErrWrongType
	ErrNoHandle
	ErrBusy
	ErrNotReady
	ErrClosed
	ErrTimeout
	ErrCancelled
	ErrTooLarge
	ErrNotEmpty
	ErrIO
	ErrUnsupported
	ErrBadAddress
	ErrNoSpace
	ErrCorrupt
	ErrSuspended
	ErrStopped
)

// Error は、利用者の言語の表示の文（n_result_text）。
func (e Error) Error() string {
	s, err := Fill(func(b []byte) (uint64, error) {
		p, n := Bytes(b)
		return Result(RawCall(_n_result_text, uint64(e), p, n))
	})
	if err != nil || s == "" {
		return "nocturne result " + strconv.Itoa(int(e))
	}
	return s
}

// Is は、失敗の種類が Go の移植できる誤りのどれに当たるか。
func (e Error) Is(target error) bool {
	switch target {
	case oserror.ErrPermission:
		return e == ErrDenied
	case oserror.ErrExist:
		return e == ErrExists || e == ErrNotEmpty
	case oserror.ErrNotExist:
		return e == ErrNotFound
	case errors.ErrUnsupported:
		return e == ErrUnsupported
	}
	return false
}

// Temporary は、同じことをもう一度すれば通りうるか。
func (e Error) Temporary() bool {
	return e == ErrNotReady || e == ErrBusy || e == ErrNoMemory || e.Timeout()
}

// Timeout は、期限を過ぎた失敗か。
func (e Error) Timeout() bool {
	return e == ErrTimeout
}

// Fill は、出力の字（容量まで書き、要る byte の数を返す口）を全部受ける。足りなければ要る大きさで呼び直す。
func Fill(fill func(b []byte) (uint64, error)) (string, error) {
	var small [256]byte
	n, err := fill(small[:])
	if err != nil {
		return "", err
	}
	if n <= uint64(len(small)) {
		return string(small[:n]), nil
	}
	for {
		b := make([]byte, n)
		m, err := fill(b)
		if err != nil {
			return "", err
		}
		if m <= n {
			return string(b[:m]), nil
		}
		n = m
	}
}

// ---- ハンドル（core/handle.h） ----

// Handle はオブジェクトを指すハンドル。0 は「無い」。
type Handle int64

// 全部の型に共通の権利と出来事。
const (
	AccessDuplicate = 1 << 63
	AccessQuery     = 1 << 62
	AccessWatch     = 1 << 61
	AccessTransfer  = 1 << 60
	AccessCommon    = AccessDuplicate | AccessQuery | AccessWatch | AccessTransfer

	EventClosed = 1 << 63
)

func (h Handle) Close() error {
	_, err := Result(Call(_n_handle_close, uint64(h)))
	return err
}

// Duplicate は、同じオブジェクトを指し、権利を access に絞ったハンドル。
func (h Handle) Duplicate(access uint64) (Handle, error) {
	var out Handle
	_, err := Result(RawCall(_n_handle_duplicate, uint64(h), access, Ptr(&out)))
	return out, err
}

// Do は、型に固有の同期の操作 op を、大きさ bytes の引数 args で行う（n_handle_call）。
func (h Handle) Do(op uint64, args unsafe.Pointer, bytes uintptr) (uint64, error) {
	r, err := Result(Call(_n_handle_call, uint64(h), op, uint64(uintptr(args)), uint64(bytes)))
	runtime.KeepAlive(args)
	return r, err
}

// Open は、入れ物 h の中の name を権利 access で開く。params は引数の NFrame（無ければ nil）。
func (h Handle) Open(name string, access uint64, params Frame) (Handle, error) {
	var frames Frames
	frames.set(params, nil)
	var out Handle
	p, n := Str(name)
	_, err := Result(Call(_n_handle_open, uint64(h), p, n, access, Ptr(&frames), Ptr(&out)))
	runtime.KeepAlive(name)
	runtime.KeepAlive(params)
	return out, err
}

// Create は、型 typ の新しいオブジェクトを job の下に、引数 params で作る。answer（nil でよい）は答えの置き場。
func Create(typ string, job Handle, params, answer Frame) (Handle, error) {
	var frames Frames
	frames.set(params, answer)
	var out Handle
	p, n := Str(typ)
	_, err := Result(Call(_n_object_create, p, n, uint64(job), Ptr(&frames), Ptr(&out)))
	runtime.KeepAlive(typ)
	runtime.KeepAlive(params)
	runtime.KeepAlive(answer)
	return out, err
}

// Query は、問い name の答えの NFrame を返す（置き場は答えの大きさまで広げる）。字の入らない答えは、頭だけが書かれ、頭が要る大きさを
// 言う。
func (h Handle) Query(name string) (Frame, error) {
	buf := make(Frame, 64)
	p, n := Str(name)
	for {
		size, err := Result(Call(_n_handle_query, uint64(h), p, n, uint64(uintptr(unsafe.Pointer(&buf[0]))),
			uint64(len(buf))*8))
		if err == ErrTooLarge {
			head := (*Head)(unsafe.Pointer(&buf[0]))
			size = head.HeaderBytes + head.PayloadBytes + head.HandleCount*8
			if size <= uint64(len(buf))*8 {
				return nil, ErrCorrupt
			}
		} else if err != nil {
			return nil, err
		}
		if size <= uint64(len(buf))*8 {
			return buf, nil
		}
		buf = make(Frame, (size+7)/8)
	}
}

// TypeSchema は、全部の型が答える問い "type" の答え。
var TypeSchema = Schema{0xd599ffae4b0248b1, 0xa7782709a27e9d15}

// typeAnswer は struct n_type_answer。
type typeAnswer struct {
	Name   Slice
	Access uint64
	Rights Slice
}

// Access は、このハンドルの権利（問い "type"）。
func (h Handle) Access() (uint64, error) {
	var t typeAnswer
	_, err := h.QueryInto("type", TypeSchema, unsafe.Pointer(&t), unsafe.Sizeof(t))
	return t.Access, err
}

// QueryInto は、問い name の答え（スキーマ schema）の中身の構造体を、大きさ size の構造体 out へ写す。答えた側の構造体に無い欄は
// 0。答えの NFrame も返す（中身の字の並びを読むため）。
func (h Handle) QueryInto(name string, schema Schema, out unsafe.Pointer, size uintptr) (Frame, error) {
	f, err := h.Query(name)
	if err != nil {
		return nil, err
	}
	if !f.Read(schema, out, size) {
		return nil, ErrCorrupt
	}
	return f, nil
}

// ---- NFrame（core/frame.h） ----

// Schema は、NFrame のスキーマの ID。
type Schema struct{ Lo, Hi uint64 }

// Head は struct n_frame。
type Head struct {
	Magic, HeaderBytes, SchemaLo, SchemaHi, PayloadBytes, HandleCount, CRC32C, RecordBytes uint64
}

// Slice は struct n_frame_slice：頭からの位置と要素の数。
type Slice struct{ At, Count uint64 }

// List は struct n_frame_list：後ろに欄が増える構造体の並びの、頭からの位置、件数、書いた側の一件の大きさ。
type List struct{ At, Count, ElementBytes uint64 }

// Frames は struct n_frames。
type Frames struct {
	params      unsafe.Pointer
	paramsBytes uint64
	answer      unsafe.Pointer
	answerBytes uint64
}

func (f *Frames) set(params, answer Frame) {
	if len(params) > 0 {
		f.params, f.paramsBytes = unsafe.Pointer(&params[0]), uint64(len(params))*8
	}
	if len(answer) > 0 {
		f.answer, f.answerBytes = unsafe.Pointer(&answer[0]), uint64(len(answer))*8
	}
}

// Frame は、8 byte に揃えた NFrame の置き場。境界と字と並びを確かめるのは、中核のライブラリーの関数で行う。
type Frame []uint64

func (f Frame) at() uint64 {
	return uint64(uintptr(unsafe.Pointer(&f[0])))
}

// Fits は、頭と中身と添付が置き場に収まるか。
func (f Frame) Fits() bool {
	return len(f) > 0 && uint8(RawCall(_n_frame_fits, f.at(), uint64(len(f))*8)[0]) != 0
}

// Is は、収まった NFrame がスキーマ schema の物か。
func (f Frame) Is(schema Schema) bool {
	return f.Fits() && uint8(RawCall(_n_frame_is, f.at(), schema.Lo, schema.Hi)[0]) != 0
}

// payload は中身の先頭と、置き場の中に残る大きさ。
func (f Frame) payload() (unsafe.Pointer, uintptr) {
	p := unsafe.Pointer(uintptr(RawCall(_n_frame_payload, f.at())[0]))
	h := (*Head)(unsafe.Pointer(&f[0]))
	avail := uintptr(len(f))*8 - (uintptr(p) - uintptr(unsafe.Pointer(&f[0])))
	return p, min(uintptr(h.PayloadBytes), avail)
}

// Read は、NFrame がスキーマ schema の物として収まっていれば、中身の先頭の構造体を大きさ size の out へ写して真を返す（n_frame_read）。
// 書いた側の構造体に無い欄は 0。out は呼んだゴルーチンのスタックの上でもよい（番地を取ってから呼び終えるまで、スタックは動かない）。
//
//go:nosplit
func (f Frame) Read(schema Schema, out unsafe.Pointer, size uintptr) bool {
	if len(f) == 0 {
		return false
	}
	call := frame{fn: _n_frame_read, ints: [6]uint64{uint64(uintptr(unsafe.Pointer(&f[0]))), uint64(len(f)) * 8,
		schema.Lo, schema.Hi, uint64(uintptr(out)), uint64(size)}}
	rawCallFrame(&call)
	return int64(call.rets[0]) >= 0
}

// Records は、中身を、一つ size byte の記録の並びとして返す（中身の数 / size 個）。
func (f Frame) Records(size uintptr) (unsafe.Pointer, int) {
	p, n := f.payload()
	return p, int(n / size)
}

// SliceFits は、s の要素（一つ element byte）が中身に収まるか。
func (f Frame) SliceFits(s Slice, element uintptr) bool {
	return uint8(RawCall(_n_frame_slice_fits, f.at(), s.At, s.Count, uint64(element))[0]) != 0
}

// Text は、中身の字の並び s（収まらなければ空）。
func (f Frame) Text(s Slice) string {
	if !f.SliceFits(s, 1) {
		return ""
	}
	return TextOf(RawCall(_n_frame_text, f.at(), s.At, s.Count)).String()
}

// Element は、中身の並び s の i 番目の要素（一つ element byte）の番地。s は SliceFits で確かめてあること。
func (f Frame) Element(s Slice, i int, element uintptr) unsafe.Pointer {
	return unsafe.Add(unsafe.Pointer(&f[0]), uintptr(s.At)+uintptr(i)*element)
}

// Item は、中身の並び l の i 番目を、大きさ size の構造体 out へ写す（n_frame_item）。その件に無い欄は 0。件が無いか中身に収まら
// なければ false で、out は全部 0。
func (f Frame) Item(l List, i uint64, out unsafe.Pointer, size uintptr) bool {
	// 受ける所はヒープに置く：番地を渡した後にゴルーチンのスタックが移っても変わらない。
	item := abi.Escape(make([]uint64, size/8))
	ok := uint8(RawCall(_n_frame_item, f.at(), l.At, l.Count, l.ElementBytes, i, Ptr(&item[0]), uint64(size))[0]) != 0
	runtime.KeepAlive(f)
	copy(unsafe.Slice((*uint64)(out), len(item)), item)
	return ok
}

// Handles は添付のハンドル。
func (f Frame) Handles() []Handle {
	h := (*Head)(unsafe.Pointer(&f[0]))
	if h.HandleCount == 0 {
		return nil
	}
	p := (*Handle)(unsafe.Pointer(uintptr(RawCall(_n_frame_handles, f.at())[0])))
	return unsafe.Slice(p, h.HandleCount)
}

// CloseHandles は、受け取った NFrame に添付されたハンドルをすべて閉じる（n_frame_close）。
func (f Frame) CloseHandles() {
	if len(f) == 0 {
		return
	}
	RawCall(_n_frame_close, f.at(), uint64(len(f))*8)
	runtime.KeepAlive(f)
}

// Builder は、引数の NFrame を組む：頭の後ろに固定の中身の構造体、その後ろに字の並び、最後に添付。
type Builder struct {
	schema Schema
	fixed  uintptr
	words  []uint64
}

// NewBuilder は、中身の固定の部分が fixed byte の NFrame を始める。
func NewBuilder(schema Schema, fixed uintptr) *Builder {
	head := unsafe.Sizeof(Head{})
	return &Builder{schema: schema, fixed: fixed, words: make([]uint64, (head+fixed+7)/8)}
}

// Payload は、固定の中身の先頭（次の Append までの間だけ有効）。
func (b *Builder) Payload() unsafe.Pointer {
	return unsafe.Add(unsafe.Pointer(&b.words[0]), unsafe.Sizeof(Head{}))
}

// Append は、data を中身の後ろに 8 byte に揃えて足し、その位置を返す。
func (b *Builder) Append(data string) Slice {
	if len(data) == 0 {
		return Slice{}
	}
	at := uint64(len(b.words)) * 8
	w := make([]uint64, (len(data)+7)/8)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&w[0])), len(data)), data)
	b.words = append(b.words, w...)
	return Slice{at, uint64(len(data))}
}

// AppendBytes は、data（要素数 count）を中身の後ろに 8 byte に揃えて足し、その位置を返す。
func (b *Builder) AppendBytes(data []byte, count uint64) Slice {
	if len(data) == 0 || count == 0 {
		return Slice{}
	}
	at := uint64(len(b.words)) * 8
	w := make([]uint64, (len(data)+7)/8)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&w[0])), len(data)), data)
	b.words = append(b.words, w...)
	return Slice{at, count}
}

// Finish は、添付 handles を足して頭を書いた NFrame。
func (b *Builder) Finish(handles ...Handle) Frame {
	head := unsafe.Sizeof(Head{})
	payload := uint64(len(b.words))*8 - uint64(head)
	for _, h := range handles {
		b.words = append(b.words, uint64(h))
	}
	h := (*Head)(unsafe.Pointer(&b.words[0]))
	RawCall(_n_frame_head, Ptr(h), b.schema.Lo, b.schema.Hi, uint64(b.fixed), payload, uint64(len(handles)))
	return b.words
}

// CreatedSchema は、一緒にできた物のハンドルを添付で返す答え（N_CREATED_SCHEMA）。
var CreatedSchema = Schema{0x61e3cb88c033b93c, 0x865db73f79bec81b}

// Answer は、添付が count 個の答えを受ける置き場。
func Answer(count int) Frame {
	return make(Frame, (unsafe.Sizeof(Head{})+7)/8+uintptr(count))
}

// ---- プロセス（core/process.h） ----

// Startup は struct n_startup_frame。
type Startup struct {
	Bytes       uint64
	Process     Handle
	Thread      Handle
	Job         Handle
	Program     Handle
	System      Handle
	frame       unsafe.Pointer
	frameBytes  uint64
	handles     *Handle
	handleCount uint64
}

// StartupFrame は、起動のフレーム（プロセスの終わりまで有る）。
func StartupFrame() *Startup {
	return (*Startup)(unsafe.Pointer(uintptr(RawCall(_n_process_startup)[0])))
}

// Handles は、起動した者が渡したハンドル。
func (s *Startup) Handles() []Handle {
	if s.handleCount == 0 {
		return nil
	}
	return unsafe.Slice(s.handles, s.handleCount)
}

// Frame は、起動した者が渡した NFrame（無ければ nil）。
func (s *Startup) Frame() Frame {
	if s.frame == nil || s.frameBytes < uint64(unsafe.Sizeof(Head{})) {
		return nil
	}
	return unsafe.Slice((*uint64)(s.frame), s.frameBytes/8)
}

// Launch は struct n_launch。
type Launch struct {
	bytes        uint64
	Program      Handle
	Job          Handle
	frame        unsafe.Pointer
	frameBytes   uint64
	handles      *Handle
	handleCount  uint64
	failure      unsafe.Pointer
	failureBytes uint64
	Image        Text
}

// SetFrame は、子の起動のフレームの NFrame。
func (l *Launch) SetFrame(f Frame) {
	if len(f) > 0 {
		l.frame, l.frameBytes = unsafe.Pointer(&f[0]), uint64(len(f))*8
	}
}

// SetHandles は、子へ渡すハンドル（どれも AccessTransfer が要る）。
func (l *Launch) SetHandles(h []Handle) {
	if len(h) > 0 {
		l.handles, l.handleCount = &h[0], uint64(len(h))
	}
}

// LaunchProcess は、l のノードからプロセスを起動する。
func LaunchProcess(l *Launch) (Handle, error) {
	l.bytes = uint64(unsafe.Sizeof(*l))
	var out Handle
	_, err := Result(Call(_n_process_launch, Ptr(l), Ptr(&out)))
	runtime.KeepAlive(l)
	return out, err
}

const (
	ProcessAccessTerminate = 1 << 0
	ProcessEnded           = 1 << 0
	ProcessTerminate       = 11
)

var (
	ProcessEndSchema    = Schema{0xcadb86a2c8e89f51, 0xe71b81dd9d16646c}
	ProcessInfoSchema   = Schema{0x674532c0ad7ee396, 0xf846f2ca00c603ba}
	ProcessImagesSchema = Schema{0x61d6512f90fa16b0, 0xa57bab7175f0845a}
	UsageSchema         = Schema{0x91f2361e5ea13bf4, 0xfa5abe8788a54e86}
)

// 終わり方（enum n_process_end_kind）。
const (
	ProcessExited = 1 + iota
	ProcessAborted
	ProcessFaulted
	ProcessExhausted
	ProcessForeignCall
	ProcessStopped
)

// ProcessEnd は struct n_process_end。
type ProcessEnd struct {
	Kind, Thread, PC, CPU uint64
	Code                  int64
	Exception, ErrorCode  uint64
	Address, Resource     uint64
	Region, Call, Stop    uint64
	ByVolume, ByNode      uint64
}

// ProcessInfo は struct n_process_info。
type ProcessInfo struct {
	Number           uint64
	Type             Slice
	VolumeID, NodeID uint64
}

// ProcessImage は struct n_process_image（core/process.h）。
type ProcessImage struct {
	Base, Span       uint64
	VolumeID, NodeID uint64
	ResidentPages    uint64
}

// ProcessUsage は struct n_process_usage の、標準ライブラリーが読む欄。
type ProcessUsage struct {
	CPUNs, Threads, PrivatePages, SharedPages uint64
}

// Log は、プロセスのログ（n_log）をシステムログへ書く。
func Log(text string) error {
	p, n := Str(text)
	_, err := Result(Call(_n_log, p, n))
	runtime.KeepAlive(text)
	return err
}

// ---- 乱数、パス、時間帯 ----

// Random は、システムのエントロピーで b を埋める。
func Random(b []byte) error {
	p, n := Bytes(b)
	_, err := Result(Call(_n_random, p, n))
	runtime.KeepAlive(b)
	return err
}

// PathToURL と PathFromURL は、完全なパスと file: の URL（RFC 8089）の、字の上の変換。
func PathToURL(path string) (string, error) {
	return convert(_n_path_to_url, path)
}

func PathFromURL(url string) (string, error) {
	return convert(_n_path_from_url, url)
}

func convert(fn uintptr, s string) (string, error) {
	sp, sn := Str(s)
	out, err := Fill(func(b []byte) (uint64, error) {
		p, n := Bytes(b)
		return Result(RawCall(fn, sp, sn, p, n))
	})
	runtime.KeepAlive(s)
	return out, err
}

// SectionCreateSchema は、section を作る時の引数（N_SECTION_CREATE_SCHEMA）。
var SectionCreateSchema = Schema{0x47289bd96e125701, 0x116385c27e30ddf5}

// sectionCreate は struct n_section_create。
type sectionCreate struct {
	Kind, Bytes, Flags, Source, Offset, Cache, NUMA uint64
	Ranges                                          Slice
}

// MapFile は、ファイル h の始めから bytes を、読むだけでこのプロセスの番地の空間へ写す（ファイルの中身の section：
// N_SECTION_FILE）。写しはプロセスの終わりまで有る。
func MapFile(h Handle, bytes uint64) (unsafe.Pointer, error) {
	const sectionFile, memoryRead = 2, 1
	b := NewBuilder(SectionCreateSchema, unsafe.Sizeof(sectionCreate{}))
	*(*sectionCreate)(b.Payload()) = sectionCreate{Kind: sectionFile, Bytes: bytes, Source: 1}
	section, err := Create("section", StartupFrame().Job, b.Finish(h), nil)
	if err != nil {
		return nil, err
	}
	defer section.Close()
	var address uintptr
	if _, err := Result(Call(_n_section_map, uint64(section), 0, 0, bytes, memoryRead, Ptr(&address))); err != nil {
		return nil, err
	}
	return unsafe.Pointer(address), nil
}

// TimeZone は時間帯（struct n_time_zone の番地。プロセスの終わりまで有る）。
type TimeZone uintptr

// UserTimeZone は、利用者の時間帯。
func UserTimeZone() TimeZone {
	return TimeZone(RawCall(_n_time_zone_user)[0])
}

// FindTimeZone は、tz の名か固定の差の名の時間帯。無ければ 0。
func FindTimeZone(name string) TimeZone {
	p, n := Str(name)
	z := TimeZone(RawCall(_n_time_zone_find, p, n)[0])
	runtime.KeepAlive(name)
	return z
}

// Name は時間帯の名。
func (z TimeZone) Name() string {
	return TextOf(RawCall(_n_time_zone_name, uint64(z))).String()
}

// timeZoneOffset は struct n_time_zone_offset。
type timeZoneOffset struct {
	bytes          uint64
	seconds        int64
	daylightSaving int64
	daylight       uint64
	abbreviation   Text
}

// Offset は、UTC の秒 utc の時の、地方時が UTC より進んでいる秒、夏時間か、略称。
func (z TimeZone) Offset(utc int64) (seconds int64, daylight bool, abbreviation string) {
	o := timeZoneOffset{bytes: uint64(unsafe.Sizeof(timeZoneOffset{}))}
	RawCall(_n_time_zone_offset, uint64(z), uint64(utc), Ptr(&o))
	return o.seconds, o.daylight != 0, o.abbreviation.String()
}

// TransitionAfter は、utc の後で最初に地方時の型が変わる UTC の秒。もう変わらなければ math.MaxInt64。
func (z TimeZone) TransitionAfter(utc int64) int64 {
	return int64(RawCall(_n_time_zone_transition_after, uint64(z), uint64(utc))[0])
}
