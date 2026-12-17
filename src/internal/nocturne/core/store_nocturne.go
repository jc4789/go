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

// Path は、h の表示の完全なパス（名前の無い物は空）。
func (h Handle) Path() (string, error) {
	var p StorePath
	f, err := h.QueryInto("path", StorePathSchema, unsafe.Pointer(&p), unsafe.Sizeof(p))
	if err != nil {
		return "", err
	}
	return f.Text(p.Path), nil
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

// runtimeSubmit は、ハンドル h の型の非同期の操作 code を args で P の io_ring に出し、完了を待って、その result と info を
// 返す（runtime/netpoll_nocturne.go）。o は、完了まで有り、動かない Operation。
//
//go:linkname runtimeSubmit
func runtimeSubmit(o unsafe.Pointer, code uint64, h int64, args *[4]uint64) (int64, uint64)

// Operation は、出した提出の完了を待つ所。頭は runtime の nocturneOp と同じ形で、runtime が完了の結果を書く。buf は、
// カーネルが完了まで読み書きする記憶を持ち、それをヒープの物にする（待つ間にゴルーチンのスタックが動いても、カーネルの
// 書く先が動かない）。Operation 自身もヒープに置く。
type Operation struct {
	state  uintptr
	result int64
	info   uint64
	buf    []byte
}

// Submit は、ハンドル h の型の io_ring の操作 code を args で出し、完了を待つ。buf は、args が指す記憶。
func (o *Operation) Submit(h Handle, code uint64, args [4]uint64, buf []byte) (int64, uint64, error) {
	o.buf = buf
	r, info := runtimeSubmit(unsafe.Pointer(o), code, int64(h), &args)
	o.buf = nil
	if r < 0 {
		return 0, info, Error(-r)
	}
	return r, info, nil
}

// Submit は、新しい Operation で操作を出し、完了を待つ。
func Submit(h Handle, code uint64, args [4]uint64, buf []byte) (int64, uint64, error) {
	return new(Operation).Submit(h, code, args, buf)
}
