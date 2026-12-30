// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package core

import "unsafe"

// ノードとファイル（core/store.h）。

const TypeFile = "file"

// 権利。
const (
	StoreAccessRead     = 1 << 0
	StoreAccessWrite    = 1 << 1
	StoreAccessLoad     = 1 << 2
	StoreAccessLaunch   = 1 << 3
	StoreAccessMakeCode = 1 << 4
	StoreAccessSystem   = 1 << 5
	StoreAccessEnter    = 1 << 6
)

// 出来事。
const (
	StoreChanged      = 1 << 0
	StoreMoved        = 1 << 1
	StoreRemoved      = 1 << 2
	StoreChangedBelow = 1 << 3
)

// 開く時の引数。
var StoreOpenSchema = Schema{0x857fe3e152e66b4d, 0x388e27aaabbd7120}

const (
	StoreOpenCreate = 1
	StoreOpenNew    = 2
)

// StoreOpen は struct n_store_open。
type StoreOpen struct {
	Flags    uint64
	Type     Slice
	Lifetime uint64
	ID       uint64
}

// StoreOpenFrame は、flags と作る物の型 typ の、開く時の引数の NFrame。
func StoreOpenFrame(flags uint64, typ string) Frame {
	b := NewBuilder(StoreOpenSchema, unsafe.Sizeof(StoreOpen{}))
	t := b.Append(typ)
	*(*StoreOpen)(b.Payload()) = StoreOpen{Flags: flags, Type: t}
	return b.Finish()
}

// 問い。
var (
	StoreInfoSchema   = Schema{0x845b1c331f66ec7a, 0x0707cd6685aaba21}
	StorePathSchema   = Schema{0x539408a6a632be02, 0xab4c7deba2ca7aa4}
	StoreVolumeSchema = Schema{0xfc05ac3aca0e1934, 0x4183984931c0acfe}
)

// StoreInfo は struct n_store_info。
type StoreInfo struct {
	Type              Slice
	Properties        Slice // Slice の並び
	Name              Slice
	VolumeID, NodeID  uint64
	Size              uint64
	Created, Modified int64
	Access            uint64
}

// StorePath は struct n_store_path。
type StorePath struct {
	Path Slice
}

// StoreVolume は struct n_store_volume の先頭の部分。
type StoreVolume struct {
	VolumeID      uint64
	Label, Letter Slice
}

// Info は、ノードかファイル h の問い "info" の答えと、その NFrame（字の並びを読むため）。
func (h Handle) Info() (StoreInfo, Frame, error) {
	var info StoreInfo
	f, err := h.QueryInto("info", StoreInfoSchema, unsafe.Pointer(&info), unsafe.Sizeof(info))
	return info, f, err
}

// Has は、info の性質の並びに name があるか。
func (info *StoreInfo) Has(f Frame, name string) bool {
	if !f.SliceFits(info.Properties, unsafe.Sizeof(Slice{})) {
		return false
	}
	for i := range int(info.Properties.Count) {
		if f.Text(*(*Slice)(f.Element(info.Properties, i, unsafe.Sizeof(Slice{})))) == name {
			return true
		}
	}
	return false
}

// Path は、h の表示の完全なパス。名前の無いファイルと、ドライブ文字の無いボリュームの物は空。
func (h Handle) Path() (string, error) {
	var p StorePath
	f, err := h.QueryInto("path", StorePathSchema, unsafe.Pointer(&p), unsafe.Sizeof(p))
	if err != nil {
		return "", err
	}
	if path := f.Text(p.Path); path != "" {
		return path, nil
	}
	info, f, err := h.Info()
	if err != nil || f.Text(info.Type) == TypeFile {
		return "", err
	}
	return h.rootPath()
}

// rootPath は、ボリュームの根 h のパス：そのボリュームのドライブ文字と ":\"。根は名前を持たないので、問い "path" の答えは空。
func (h Handle) rootPath() (string, error) {
	var v StoreVolume
	f, err := h.QueryInto("volume", StoreVolumeSchema, unsafe.Pointer(&v), unsafe.Sizeof(v))
	if err != nil {
		return "", err
	}
	letter := f.Text(v.Letter)
	if letter == "" {
		return "", nil
	}
	return letter + `:\`, nil
}

// 操作。
const (
	StoreRemove      = 1
	StoreMove        = 2
	StoreReplace     = 3
	StoreUpdate      = 4
	StoreSetModified = 5
	StoreRewrite     = 6
	StoreShared      = 7
	StoreList        = 8
	StoreRead        = 9
	StoreWrite       = 10
	StoreSetSize     = 11
	StoreAppend      = 12
	StoreCommit      = 13
	StoreLock        = 14
	StoreUnlock      = 15
	StoreGet         = 16
	StorePut         = 17

	StoreWhole = ^uint64(0)
)

// StoreName は struct n_store_name、StoreMoveArgs は struct n_store_move。
type StoreName struct {
	Name Text
}

type StoreMoveArgs struct {
	Name   Text
	To     Handle
	ToName Text
}

// N_STORE_LIST の答え。
var StoreListSchema = Schema{0x291661bc835c71df, 0x1e8f64c88f29957e}

// StoreChild は struct n_store_child。
type StoreChild struct {
	Name, Type        Slice
	NodeID, Size      uint64
	Created, Modified int64
}

// StoreListArgs は struct n_store_list、StoreTransferArgs は struct n_store_read と struct n_store_write、StoreAppendArgs は
// struct n_store_append、StoreLockArgs は struct n_store_lock、StoreUnlockArgs は struct n_store_unlock。
type StoreListArgs struct {
	After         Text
	Buffer, Bytes uint64
}

type StoreTransferArgs struct {
	Offset, Buffer, Bytes uint64
}

type StoreAppendArgs struct {
	Data, Bytes uint64
}

type StoreLockArgs struct {
	Offset, Length uint64 // Length は 1 以上か StoreWhole
	Shared         uint64 // 1：共有、0：排他
	Wait           uint64 // 1：取れるまで待つ
}

type StoreUnlockArgs struct {
	Offset, Length uint64 // StoreLock と同じ範囲
}

// runtimeStart は、ハンドル h の型の操作 code を引数の構造体 args（bytes byte）で始め、終わるまで待って、その result と info を
// 返す（runtime/netpoll_nocturne.go）。o は、終わるまで有り、動かない Operation。
//
//go:linkname runtimeStart
func runtimeStart(o unsafe.Pointer, code uint64, h int64, args unsafe.Pointer, bytes uintptr) (int64, uint64)

// Operation は、始めた操作の終わりを待つ所。頭は runtime の nocturneOp と同じ形で、runtime が終わりの結果を書く。buf は、
// 終わるまで読み書きされる記憶を持ち、それをヒープの物にする（待つ間にゴルーチンのスタックが動いても、書かれる先が動か
// ない）。Operation 自身もヒープに置く。
type Operation struct {
	state  uintptr
	result int64
	info   uint64
	buf    []byte
}

// Call は、ハンドル h の型の操作 code を引数の構造体 args（bytes byte。無ければ nil と 0）で行い、終わるまで待つ。buf は、args が
// 指す記憶。
func (o *Operation) Call(h Handle, code uint64, args unsafe.Pointer, bytes uintptr, buf []byte) (int64, uint64, error) {
	o.buf = buf
	r, info := runtimeStart(unsafe.Pointer(o), code, int64(h), args, bytes)
	o.buf = nil
	if r < 0 {
		return 0, info, Error(-r)
	}
	return r, info, nil
}

// Read は、ファイル h の off から p へ読み、読んだ数を返す（終わりでは 0）。
func (o *Operation) Read(h Handle, off int64, p []byte) (int64, error) {
	addr, n := Bytes(p)
	args := StoreTransferArgs{uint64(off), addr, n}
	r, _, err := o.Call(h, StoreRead, unsafe.Pointer(&args), unsafe.Sizeof(args), p)
	return r, err
}

// Write は、ファイル h の off へ p の全部を書き、書いた数を返す。
func (o *Operation) Write(h Handle, off int64, p []byte) (int, error) {
	done := 0
	for done < len(p) {
		addr, n := Bytes(p[done:])
		args := StoreTransferArgs{uint64(off) + uint64(done), addr, n}
		r, _, err := o.Call(h, StoreWrite, unsafe.Pointer(&args), unsafe.Sizeof(args), p)
		if err != nil {
			return done, err
		}
		if r == 0 {
			return done, Error(ErrIO)
		}
		done += int(r)
	}
	return done, nil
}

// Append は、ファイル h の終わりに p を足し、足した位置を返す。
func (o *Operation) Append(h Handle, p []byte) (int64, error) {
	addr, n := Bytes(p)
	args := StoreAppendArgs{addr, n}
	r, _, err := o.Call(h, StoreAppend, unsafe.Pointer(&args), unsafe.Sizeof(args), p)
	return r, err
}
