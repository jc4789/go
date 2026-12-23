// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package core は、標準ライブラリーが Nocturne の OS のライブラリー（core.NLIB、net.NLIB）を呼ぶ口である。宣言の元は
// Nocturne の user/runtime/include/nocturne/core/*.h と user/lib/net/include/nocturne/net.h で、ここには標準ライブラリーが
// 使う関数と型だけを手で写す。イメージは、関数をライブラリーの名前と呼び出しの形の印で取り込む
// （cmd/link/internal/ld/nos.go）。リンカーは届く関数の取り込みだけを残す。
package core

import "unsafe"

// frame は runtime の ncall（runtime/call_nocturne.go）と同じ形の呼び出しの欄：§0 の整数のレジスターの引数、結果、
// レジスターに入らなかった引数の 8 byte の欄の並び。
type frame struct {
	fn    uintptr
	ints  [6]uint64
	rets  [4]uint64
	stack uintptr
	words uintptr
	vec   uintptr
}

// callFrame は、待ちうる関数を、P を手放してスレッドのスタックの上で呼ぶ。
//
//go:linkname callFrame runtime.nocturne_call
//go:noescape
func callFrame(f *frame)

// rawCallFrame は、すぐ戻る関数を P を持ったまま呼ぶ。
//
//go:linkname rawCallFrame runtime.nocturne_rawcall
//go:noescape
func rawCallFrame(f *frame)

func (f *frame) load(fn uintptr, args []uint64) {
	f.fn = fn
	n := copy(f.ints[:], args)
	if rest := args[n:]; len(rest) > 0 {
		f.stack, f.words = uintptr(unsafe.Pointer(&rest[0])), uintptr(len(rest))
	}
}

// Call は、整数の引数だけを持つ関数 fn を、待ちうる関数として呼び、結果のレジスターを返す。args は §0 の整数の欄の順で、
// 16 byte の構造体（n_text など）は二つの欄。呼ぶ側は、番地を渡した物を呼び終えるまで生かす。
func Call(fn uintptr, args ...uint64) [4]uint64 {
	var f frame
	f.load(fn, args)
	callFrame(&f)
	return f.rets
}

// RawCall は、すぐ戻る関数を呼ぶ（P を手放さない）。
func RawCall(fn uintptr, args ...uint64) [4]uint64 {
	var f frame
	f.load(fn, args)
	rawCallFrame(&f)
	return f.rets
}

// Result は、n_result の結果を値と誤りに分ける。
func Result(r [4]uint64) (uint64, error) {
	if int64(r[0]) < 0 {
		return 0, Error(-int64(r[0]))
	}
	return r[0], nil
}

// Ptr は、呼び出しの欄に置く番地。
func Ptr[T any](p *T) uint64 {
	return uint64(uintptr(unsafe.Pointer(p)))
}

// Bytes は、b の先頭の番地と長さ（空なら 0 と 0）。
func Bytes(b []byte) (uint64, uint64) {
	if len(b) == 0 {
		return 0, 0
	}
	return uint64(uintptr(unsafe.Pointer(&b[0]))), uint64(len(b))
}

// Str は、文字列を n_text の二つの欄にする。
func Str(s string) (uint64, uint64) {
	return uint64(uintptr(unsafe.Pointer(unsafe.StringData(s)))), uint64(len(s))
}

// Text は struct n_text。構造体の欄に置く。
type Text struct {
	ptr   unsafe.Pointer
	bytes uint64
}

// MakeText は、s を指す n_text。s を呼び終えるまで生かす。
func MakeText(s string) Text {
	return Text{unsafe.Pointer(unsafe.StringData(s)), uint64(len(s))}
}

// String は、中核のライブラリーの記憶の上の字を写した Go の文字列。
func (t Text) String() string {
	if t.bytes == 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(t.ptr), t.bytes))
}

// TextOf は、結果のレジスターの n_text（rax、rdx）。
func TextOf(r [4]uint64) Text {
	return Text{unsafe.Pointer(uintptr(r[0])), r[1]}
}

// ---- core.NLIB ----

//go:cgo_import_dynamic internal/nocturne/core._n_result_text n_result_text "core" "fn(i64,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_close n_handle_close "core" "fn(i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_duplicate n_handle_duplicate "core" "fn(i64,i64,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_query n_handle_query "core" "fn(i64,aggdata<16.8>,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_open n_handle_open "core" "fn(i64,aggdata<16.8>,i64,ptr,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_handle_call n_handle_call "core" "fn(i64,i64,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_object_create n_object_create "core" "fn(aggdata<16.8>,i64,ptr,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_head n_frame_head "core" "fn(aggdata<16.8>,i64,i64,i64)->aggdata<64.8>"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_is n_frame_is "core" "fn(ptr,aggdata<16.8>)->bool"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_fits n_frame_fits "core" "fn(ptr,i64)->bool"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_read n_frame_read "core" "fn(ptr,i64,aggdata<16.8>,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_payload n_frame_payload "core" "fn(ptr)->ptr"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_handles n_frame_handles "core" "fn(ptr)->ptr"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_slice_fits n_frame_slice_fits "core" "fn(ptr,aggdata<16.8>,i64)->bool"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_item n_frame_item "core" "fn(ptr,aggdata<24.8>,i64,ptr,i64)->bool"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_text n_frame_text "core" "fn(ptr,aggdata<16.8>)->aggdata<16.8>"
//go:cgo_import_dynamic internal/nocturne/core._n_frame_close n_frame_close "core" "fn(ptr,i64)->void"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_create n_channel_create "core" "fn(i64,ptr,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_send n_channel_send "core" "fn(i64,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_channel_receive n_channel_receive "core" "fn(i64,ptr,i64,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_process_startup n_process_startup "core" "fn()->ptr"
//go:cgo_import_dynamic internal/nocturne/core._n_process_launch n_process_launch "core" "fn(ptr,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_log n_log "core" "fn(aggdata<16.8>)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_random n_random "core" "fn(ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_section_map n_section_map "core" "fn(i64,i64,i64,i64,i64,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_path_to_url n_path_to_url "core" "fn(aggdata<16.8>,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_path_from_url n_path_from_url "core" "fn(aggdata<16.8>,ptr,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_user n_time_zone_user "core" "fn()->ptr"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_find n_time_zone_find "core" "fn(aggdata<16.8>)->ptr"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_name n_time_zone_name "core" "fn(ptr)->aggdata<16.8>"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_offset n_time_zone_offset "core" "fn(ptr,i64,ptr)->void"
//go:cgo_import_dynamic internal/nocturne/core._n_time_zone_transition_after n_time_zone_transition_after "core" "fn(ptr,i64)->i64"

var (
	_n_result_text,
	_n_handle_close,
	_n_handle_duplicate,
	_n_handle_query,
	_n_handle_open,
	_n_handle_call,
	_n_object_create,
	_n_frame_head,
	_n_frame_is,
	_n_frame_fits,
	_n_frame_read,
	_n_frame_payload,
	_n_frame_handles,
	_n_frame_slice_fits,
	_n_frame_item,
	_n_frame_text,
	_n_frame_close,
	_n_channel_create,
	_n_channel_send,
	_n_channel_receive,
	_n_process_startup,
	_n_process_launch,
	_n_log,
	_n_random,
	_n_section_map,
	_n_path_to_url,
	_n_path_from_url,
	_n_time_zone_user,
	_n_time_zone_find,
	_n_time_zone_name,
	_n_time_zone_offset,
	_n_time_zone_transition_after uintptr
)
