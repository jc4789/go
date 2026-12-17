// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package nos は、Nocturne の実行ファイル形式 NOS（Nocturne の common/nos.h。規則と理由は docs/nos.md）のうち、
// Go の道具が使う形を持つ。構造体は common/nos.h の同じ名前の struct と同じ並びで、欄は全部 little endian の 64 bit。
//
// イメージを書くのは cmd/link（ld/nos.go）である。規則の全部を確かめる読み手は Nocturne の common/nos_read.h だけで、
// この包みの Regions は、書いたイメージの中の場所を引く道具（debug/buildinfo）のための、頭と領域の表の読みだけを持つ。
package nos

import (
	"encoding/binary"
	"errors"
	"io"
)

// MagicU64 はファイルの先頭の 8 byte（NOS_MAGIC_U64：89 'N' 'O' 'S' 0D 0A 00 0A）。
const MagicU64 = 0x0A000A0D534F4E89

// Magic は MagicU64 の byte の並び。
var Magic = [8]byte{0x89, 'N', 'O', 'S', 0x0D, 0x0A, 0x00, 0x0A}

// NoIndex は添字が無いこと（NOS_NO_INDEX）。architecture では、全部のアーキテクチャーに共通。
const NoIndex = ^uint64(0)

// enum nos_kind
const (
	KindProgram = 1
	KindLibrary = 2
	KindDriver  = 3
	KindKernel  = 4
	KindObject  = 5
	KindDebug   = 6
)

// TableRequired は、知らない読み手がファイルを断る表の旗（NOS_TABLE_REQUIRED）。
const TableRequired = 1 << 0

// enum nos_table_kind
const (
	TableStrings            = 1
	TableShapes             = 2
	TableNames              = 3
	TableArchitectures      = 4
	TableRegions            = 5
	TableAddressMap         = 6
	TableLibraries          = 7
	TableImports            = 8
	TableExports            = 9
	TableExportAddresses    = 10
	TableForwards           = 11
	TablePaths              = 12
	TableChoices            = 13
	TableThread             = 14
	TableConstructors       = 15
	TableThreadConstructors = 16
	TableDestructors        = 17
	TableThreadDestructors  = 18
	TableLanguages          = 19
	TableUnwind             = 20
	TableUnwindDescs        = 21
	TableAttached           = 22
	TableDebugID            = 23
	TableProvenance         = 24
)

// ArchitectureBranchTargets：間接の分岐の先の全部が、そのアーキテクチャーの着地の命令で始まる。
const ArchitectureBranchTargets = 1 << 0

// enum nos_region_kind
const (
	RegionCode      = 1
	RegionConstant  = 2
	RegionBound     = 3
	RegionData      = 4
	RegionDataBound = 5
	RegionZero      = 6
)

// インポートの旗
const (
	ImportOptional = 1 << 0 // NOS_IMPORT_OPTIONAL
	ImportRelative = 1 << 1 // NOS_IMPORT_RELATIVE
)

// 呼び出しの形の印（docs/nos.md の 3.5）。enum nos_shape_kind と、関数の旗。
const (
	ShapeFn   = 1
	ShapeData = 2

	ShapeFnVariadic = 1 << 0
	ShapeFnUEFI     = 1 << 1
	ShapeFnWide     = 1 << 2
)

// enum nos_shape_val
const (
	ShapeVoid      = 0
	ShapeBool      = 1
	ShapeS8        = 2
	ShapeU8        = 3
	ShapeS16       = 4
	ShapeU16       = 5
	ShapeS32       = 6
	ShapeU32       = 7
	ShapeI64       = 8
	ShapePtr       = 9
	ShapeI128      = 10
	ShapeF16       = 11
	ShapeBF16      = 12
	ShapeF32       = 13
	ShapeF64       = 14
	ShapeF128      = 15
	ShapeVec       = 16 // + bytes
	ShapeAggFloat  = 17 // + bytes, align
	ShapeAggData   = 18 // + bytes, align
	ShapeAggObject = 19 // + bytes, align
	ShapeSBitInt   = 20 // + bits
	ShapeUBitInt   = 21 // + bits
)

// UnwindFramePointer と UnwindFrameOffset は、nos_unwind_frame の frame の基準の bit と足す数の bit。
const (
	UnwindFramePointer = 0x1
	UnwindFrameOffset  = 0xFFFFFFFFFFFFFFF8
)

// Head は struct nos_head。
type Head struct {
	Magic      uint64
	Kind       uint64
	HeadBytes  uint64
	Name       uint64
	NameBytes  uint64
	Tables     uint64
	TableCount uint64
	TableBytes uint64
}

// Table は struct nos_table。
type Table struct {
	Kind         uint64
	Architecture uint64
	Offset       uint64
	Bytes        uint64
	EntryBytes   uint64
	Flags        uint64
}

// Name は struct nos_name。
type Name struct {
	Name      uint64
	NameBytes uint64
}

// Architecture は struct nos_architecture。
type Architecture struct {
	Name         uint64
	NameBytes    uint64
	Entry        uint64
	Flags        uint64
	FeatureFirst uint64
	FeatureCount uint64
}

// Region は struct nos_region。
type Region struct {
	Kind         uint64
	Architecture uint64
	Offset       uint64
	Bytes        uint64
	Align        uint64
	AddressMap   uint64
}

// Library は struct nos_library。
type Library struct {
	Name        uint64
	NameBytes   uint64
	ImportFirst uint64
	ImportCount uint64
}

// Import は struct nos_import。
type Import struct {
	Name       uint64
	NameBytes  uint64
	Shape      uint64
	ShapeBytes uint64
	Word       uint64
	Addend     uint64
	Flags      uint64
}

// Thread は struct nos_thread。
type Thread struct {
	TemplateOffset uint64
	FileBytes      uint64
	TotalBytes     uint64
	Align          uint64
	IndexOffset    uint64
}

// Unwind は struct nos_unwind。
type Unwind struct {
	Start     uint64
	Length    uint64
	FrameDesc uint64
	Scope     uint64
}

// Attached は struct nos_attached。
type Attached struct {
	Name      uint64
	NameBytes uint64
	Offset    uint64
	Bytes     uint64
}

// 大きさ（common/nos.h の static_assert）。
const (
	HeadBytes         = 64
	TableBytes        = 48
	NameBytes         = 16
	ArchitectureBytes = 48
	RegionBytes       = 48
	LibraryBytes      = 32
	ImportBytes       = 56
	ThreadBytes       = 40
	UnwindBytes       = 32
	AttachedBytes     = 32
)

// ErrNotNOS は、ファイルが NOS でないこと。
var ErrNotNOS = errors.New("nos: NOS のファイルでない")

var errBroken = errors.New("nos: NOS の頭か領域の表が壊れている")

// Regions は、イメージ r（size byte）の領域の表。頭と表の一覧と REGIONS だけを、位置と大きさの溢れと範囲を確かめて読む。
// ZERO でない領域では、ファイルの中の位置とイメージの中の位置は同じ（docs/nos.md の 3.2）なので、領域の offset はそのまま
// ファイルの中の位置として使える。大きさを知らない読み手は size を ^uint64(0) にし、ファイルの終わりの読みの誤りで止まる。
func Regions(r io.ReaderAt, size uint64) ([]Region, error) {
	var head Head
	if err := read(r, size, 0, &head); err != nil {
		return nil, err
	}
	if head.Magic != MagicU64 {
		return nil, ErrNotNOS
	}
	if head.Kind == KindObject || head.Kind == KindDebug || head.HeadBytes < HeadBytes || head.TableBytes < TableBytes ||
		head.TableBytes%8 != 0 {
		return nil, errBroken
	}
	for i := uint64(0); i < head.TableCount; i++ {
		var t Table
		at, ok := mulAdd(i, head.TableBytes, head.Tables)
		if !ok {
			return nil, errBroken
		}
		if err := read(r, size, at, &t); err != nil {
			return nil, err
		}
		if t.Kind != TableRegions {
			continue
		}
		if t.EntryBytes < RegionBytes || t.EntryBytes%8 != 0 || t.Bytes%t.EntryBytes != 0 {
			return nil, errBroken
		}
		var regions []Region
		for j := uint64(0); j < t.Bytes/t.EntryBytes; j++ {
			var g Region
			at, ok := mulAdd(j, t.EntryBytes, t.Offset)
			if !ok {
				return nil, errBroken
			}
			if err := read(r, size, at, &g); err != nil {
				return nil, err
			}
			regions = append(regions, g)
		}
		return regions, nil
	}
	return nil, errBroken
}

// mulAdd は i*n + base と、溢れなかったか。
func mulAdd(i, n, base uint64) (uint64, bool) {
	if n != 0 && i > (^uint64(0)-base)/n {
		return 0, false
	}
	return i*n + base, true
}

// read は、ファイルの at から x（固定の大きさの構造体）を読む。
func read(r io.ReaderAt, size, at uint64, x any) error {
	n := uint64(binary.Size(x))
	if at > size || n > size-at || at >= 1<<63 {
		return errBroken
	}
	b := make([]byte, n)
	if _, err := r.ReadAt(b, int64(at)); err != nil {
		return err
	}
	_, err := binary.Decode(b, binary.LittleEndian, x)
	return err
}
