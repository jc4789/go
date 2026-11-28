// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package nos は、Nocturne の実行ファイル形式 .NOS（Nocturne のソースの common/nos.h。規則と理由は docs/nos.md）
// のうち、Go のツールが使う部分を持つ：形の定数と構造体、イメージのスライスを読む View、イメージのハッシュ
// （docs/nos.md の 5.9）、リンクの入力のライブラリーが提供するプロバイダーとエクスポート（Provides）。イメージを
// 書くのは cmd/link（ld/nos.go）で、読むのは cmd/link、cmd/go、cmd/internal/buildid、debug/buildinfo。数値は
// little endian で、構造体は common/nos.h の同じ名前の struct と同じ並び。
//
// 読むのは、この包みを使う側が頼る形だけ：全部の規則の確かめは、Nocturne の common/nos_read.c（カーネルと nos
// の道具）が行う。
package nos

import (
	"encoding/binary"
	"errors"
	"internal/saferio"
	"io"
	"runtime"
)

// Magic はファイルの先頭の 8 byte（NOS_MAGIC_BYTES）。
var Magic = [8]byte{0x89, 'N', 'O', 'S', 0x0D, 0x0A, 0x00, 0x0A}

const (
	Format = 1 // NOS_FORMAT

	// enum nos_kind のうち、イメージのスライスを持つもの
	KindProgram = 3
	KindLibrary = 4
	KindDriver  = 5
	KindKernel  = 6

	MachineX86_64 = 1 // enum nos_machine

	// 構造体の最初の大きさ（NOS_MIN_*）。読む側は、記録の大きさがこれ以上なら、知らない後ろの部分を飛ばす。
	FileBytes          = 56
	SliceBytes         = 32
	TableBytes         = 32
	ImageBytes         = 240
	RegionBytes        = 40
	RelocationRunBytes = 24
	ProviderBytes      = 16
	ImportBytes        = 24
	ExportBytes        = 16
	ForwardBytes       = 16
	NameBytes          = 24

	HashSHA256 = 1 // enum nos_hash：hash の先頭 32 byte

	// enum nos_region_kind
	RegionCode      = 1 // 読み取りと実行。リロケーションなし
	RegionConstant  = 2 // 読み取り。リロケーションなし
	RegionRelocated = 3 // リロケーションを適用した後、読み取り専用
	RegionData      = 4 // 読み書き

	TableCritical = 1 // NOS_TABLE_CRITICAL：知らない種類なら、読み込み側はイメージを拒否する
	TableDetached = 2 // NOS_TABLE_DETACHED：ハッシュに含めず、nos strip が外せる

	// enum nos_image_table
	TableStrings        = 1
	TableRelocations    = 2
	TableRelocationData = 3
	TableRequires       = 4
	TableImports        = 5
	TableProvides       = 6
	TableExports        = 7
	TableNames          = 11
	TableNameStrings    = 12
	TableForwards       = 15

	RelocateAdd64 = 1 // enum nos_relocate：その 8 byte の値にベースを足す

	// プロバイダーの旗（PROVIDES の flags）
	ProviderProcess = 1 // NOS_PROVIDER_PROCESS：プロセスのランタイム。SINGLE も立つ
	ProviderSingle  = 2 // NOS_PROVIDER_SINGLE：プロセスに一つ

	ImportWeak = 1 // NOS_IMPORT_WEAK：要求の minor を上げず、エクスポートが無ければ slot に 0 を書く

	// エクスポートの旗
	ExportReplaceable = 1 // NOS_EXPORT_REPLACEABLE
	ExportExclusive   = 2 // NOS_EXPORT_EXCLUSIVE
)

// File は struct nos_file（コンテナのヘッダー）。
type File struct {
	Magic      [8]byte
	Format     uint32
	Kind       uint32
	HeadBytes  uint32
	SliceCount uint32
	SliceBytes uint32
	TableCount uint32
	TableBytes uint32
	Reserved   uint32
	Slices     uint64 // struct nos_slice の配列の、ファイル先頭からのオフセット
	Tables     uint64 // コンテナのテーブルの一覧の、ファイル先頭からのオフセット
}

// Slice は struct nos_slice。
type Slice struct {
	Machine  uint32
	Reserved uint32
	Offset   uint64 // スライスの、ファイル先頭からのオフセット
	Bytes    uint64
	Head     uint64 // struct nos_image の、スライス先頭からのオフセット
}

// Table は struct nos_table。
type Table struct {
	Type       uint32
	Flags      uint32
	EntryBytes uint32 // 0 はエントリーに分けない byte 列
	Reserved   uint32
	Offset     uint64 // スライス先頭から。8 に揃う
	Bytes      uint64
}

// Range は struct nos_range。
type Range struct {
	Address uint64 // ベースからのオフセット
	Bytes   uint64
}

// Image は struct nos_image（イメージのスライスのヘッダー）。
type Image struct {
	HeadBytes    uint32
	PageShift    uint32
	RegionCount  uint32
	RegionBytes  uint32
	TableCount   uint32
	TableBytes   uint32
	FeatureCount uint32
	HashKind     uint32
	Hash         [64]byte
	Features     uint64 // オフセットは全部スライス先頭から
	Regions      uint64
	Tables       uint64
	Align        uint64 // ベースのアラインメント
	Span         uint64 // ベースからのアドレスの範囲の長さ
	Entry        uint64 // ベースからのオフセット
	Init         Range
	Fini         Range
	TLS          Range
	TLSBytes     uint64
	TLSAlign     uint64
	UnwindIndex  Range
	Unwind       Range
}

// Region は struct nos_region。
type Region struct {
	Kind        uint32
	Flags       uint32
	Address     uint64 // ベースからのオフセット。ページ境界
	MemoryBytes uint64
	FileOffset  uint64 // スライス先頭からのオフセット。ページ境界
	FileBytes   uint64 // DATA 以外は MemoryBytes と同じ
}

// RelocationRun は struct nos_relocation_run：リージョン一つのベースリロケーション。
type RelocationRun struct {
	Region  uint32
	Kind    uint32
	Pages   uint64 // RELOCATION_DATA の中の uint32_t start[pages + 1] のオフセット
	Entries uint64 // RELOCATION_DATA の中の uint16_t offset[] のオフセット
}

// Provider は struct nos_provider。
type Provider struct {
	Name     uint32 // STRINGS の中のオフセット
	Major    uint32
	Minor    uint32 // REQUIRES では読み込みに要る版
	Flags    uint32 // PROVIDES の NOS_PROVIDER_*。REQUIRES では 0
	Built    uint32 // REQUIRES では組んだ時の版。PROVIDES では 0
	Reserved uint32
}

// Import は struct nos_import：slot に、プロバイダー provider（REQUIRES の番号）の名前 name のエクスポートの番地と
// addend の和を、マップする側が書く。
type Import struct {
	Slot     uint64 // ベースからのオフセット。8 に揃う
	Addend   int64
	Provider uint32 // REQUIRES の番号
	Name     uint32 // STRINGS の中のオフセット
	Flags    uint32 // ImportWeak
	Reserved uint32
}

// Export は struct nos_export。
type Export struct {
	Address  uint64 // ベースからのオフセット
	Provider uint32 // PROVIDES の番号
	Name     uint32 // STRINGS の中のオフセット
	Since    uint32 // このシンボルが現れた、プロバイダーの minor
	Flags    uint32 // ExportReplaceable、ExportExclusive
}

// Forward は struct nos_forward：転送のエクスポート。
type Forward struct {
	Provider uint32 // PROVIDES の番号
	Name     uint32 // STRINGS の中のオフセット
	Target   uint32 // REQUIRES の番号
	Since    uint32
}

// Name は struct nos_name：関数一つ。
type Name struct {
	Start uint64 // ベースからのオフセット
	Bytes uint64
	Name  uint32 // NAME_STRINGS の中のオフセット
	Flags uint32
}

// 5.9 のハッシュで 0 にする欄の、記録の中の位置。
const (
	imageTableCountAt  = 16
	imageHashAt        = 32
	imagePlacesAt      = 96 // features、regions、tables の 24 byte
	regionFileOffsetAt = 24
	tableOffsetAt      = 16
)

// ErrNotNOS は、ファイルが .NOS でないこと。
var ErrNotNOS = errors.New("nos: .NOS のファイルでない")

var errBroken = errors.New("nos: .NOS のファイルが壊れている")

// View は、.NOS のファイルの一つのイメージのスライス。
type View struct {
	r       io.ReaderAt
	Kind    uint32 // ファイルの kind（KindProgram など）
	Slice   Slice
	Head    Image    // ヘッダーの、この包みが知る部分
	Regions []Region // アドレスの昇順
	Tables  []Table  // テーブルの一覧の順
}

// Images は r のイメージのスライスを、スライスの順に返す。r が .NOS でなければ ErrNotNOS を返す。イメージでない
// .NOS（オブジェクト、アーカイブ）には、イメージのスライスは無い。
func Images(r io.ReaderAt) ([]*View, error) {
	var f File
	if err := readRecord(r, 0, &f); err != nil || f.Magic != Magic {
		return nil, ErrNotNOS
	}
	if f.Format != Format || f.HeadBytes < FileBytes || f.SliceBytes < SliceBytes {
		return nil, errBroken
	}
	switch f.Kind {
	case KindProgram, KindLibrary, KindDriver, KindKernel:
	default:
		return nil, nil
	}
	views := make([]*View, 0, saferio.SliceCap[*View](uint64(f.SliceCount)))
	for i := range uint64(f.SliceCount) {
		var s Slice
		if err := readRecord(r, f.Slices+i*uint64(f.SliceBytes), &s); err != nil {
			return nil, err
		}
		v, err := openImage(r, s)
		if err != nil {
			return nil, err
		}
		v.Kind = f.Kind
		views = append(views, v)
	}
	return views, nil
}

// openImage は、スライス s のヘッダーと、リージョンとテーブルの一覧を読む。
func openImage(r io.ReaderAt, s Slice) (*View, error) {
	v := &View{r: r, Slice: s}
	if s.Head > s.Bytes || s.Bytes-s.Head < ImageBytes {
		return nil, errBroken
	}
	if err := readRecord(r, s.Offset+s.Head, &v.Head); err != nil {
		return nil, err
	}
	h := &v.Head
	if uint64(h.HeadBytes) < ImageBytes || uint64(h.HeadBytes) > s.Bytes-s.Head || h.PageShift < 12 ||
		h.PageShift > 30 || h.RegionBytes < RegionBytes || h.TableBytes < TableBytes ||
		!within(h.Regions, uint64(h.RegionCount)*uint64(h.RegionBytes), s.Bytes) ||
		!within(h.Tables, uint64(h.TableCount)*uint64(h.TableBytes), s.Bytes) {
		return nil, errBroken
	}
	v.Regions = make([]Region, 0, saferio.SliceCap[Region](uint64(h.RegionCount)))
	for i := range uint64(h.RegionCount) {
		var reg Region
		if err := readRecord(r, s.Offset+h.Regions+i*uint64(h.RegionBytes), &reg); err != nil {
			return nil, err
		}
		v.Regions = append(v.Regions, reg)
	}
	v.Tables = make([]Table, 0, saferio.SliceCap[Table](uint64(h.TableCount)))
	for i := range uint64(h.TableCount) {
		var t Table
		if err := readRecord(r, s.Offset+h.Tables+i*uint64(h.TableBytes), &t); err != nil {
			return nil, err
		}
		v.Tables = append(v.Tables, t)
	}
	return v, nil
}

// within は、[offset, offset + bytes) が [0, limit) の中にあるか。
func within(offset, bytes, limit uint64) bool {
	return offset <= limit && bytes <= limit-offset
}

// readRecord は、ファイルの offset から、x（固定の大きさの構造体）の大きさの記録を読む。
func readRecord(r io.ReaderAt, offset uint64, x any) error {
	b, err := readAt(r, offset, uint64(binary.Size(x)))
	if err != nil {
		return err
	}
	_, err = binary.Decode(b, binary.LittleEndian, x)
	return err
}

// readAt は、ファイルの offset からの n byte を読む。大きさはファイルの中身を読めた分だけ確保する。
func readAt(r io.ReaderAt, offset, n uint64) ([]byte, error) {
	if offset > 1<<62 || n > 1<<62 {
		return nil, errBroken
	}
	return saferio.ReadDataAt(r, n, int64(offset))
}

// HashOffset は、ヘッダーの hash の欄の、ファイルの中の位置。
func (v *View) HashOffset() int64 {
	return int64(v.Slice.Offset + v.Slice.Head + imageHashAt)
}

// Hash は、イメージのハッシュ（docs/nos.md の 5.9）の byte の並びを h に書く。h は HashKind の関数
// （HashSHA256 なら crypto/sha256 の hash.Hash）。並び：
//  1. スライスのヘッダー（HeadBytes）。hash、features、regions、tables、table_count を 0 にしたもの。
//  2. 機能の配列。
//  3. リージョンの順に、記述（file_offset を 0 にしたもの）とファイルの中のデータ。
//  4. テーブルの一覧の順に、DETACHED でないテーブルの記述（offset を 0 にしたもの）と中身。
func (v *View) Hash(h io.Writer) error {
	if v.Head.HashKind != HashSHA256 {
		return errors.New("nos: 知らないハッシュの種類")
	}
	s, head := v.Slice, &v.Head
	b, err := readAt(v.r, s.Offset+s.Head, uint64(head.HeadBytes))
	if err != nil {
		return err
	}
	clear(b[imageTableCountAt : imageTableCountAt+4])
	clear(b[imageHashAt : imageHashAt+64])
	clear(b[imagePlacesAt : imagePlacesAt+24])
	h.Write(b)
	if err := v.hashData(h, head.Features, 2*uint64(head.FeatureCount)); err != nil {
		return err
	}
	for i, reg := range v.Regions {
		if err := v.hashRecord(h, head.Regions+uint64(i)*uint64(head.RegionBytes), uint64(head.RegionBytes),
			regionFileOffsetAt); err != nil {
			return err
		}
		if err := v.hashData(h, reg.FileOffset, reg.FileBytes); err != nil {
			return err
		}
	}
	for i, t := range v.Tables {
		if t.Flags&TableDetached != 0 {
			continue
		}
		if err := v.hashRecord(h, head.Tables+uint64(i)*uint64(head.TableBytes), uint64(head.TableBytes),
			tableOffsetAt); err != nil {
			return err
		}
		if err := v.hashData(h, t.Offset, t.Bytes); err != nil {
			return err
		}
	}
	return nil
}

// hashRecord は、スライスの offset からの bytes byte の記述を、位置の欄（at からの 8 byte）を 0 にして h に書く。
func (v *View) hashRecord(h io.Writer, offset, bytes uint64, at int) error {
	b, err := readAt(v.r, v.Slice.Offset+offset, bytes)
	if err != nil {
		return err
	}
	clear(b[at : at+8])
	h.Write(b)
	return nil
}

// hashData は、スライスの [offset, offset + bytes) を h に書く。
func (v *View) hashData(h io.Writer, offset, bytes uint64) error {
	if !within(offset, bytes, v.Slice.Bytes) {
		return errBroken
	}
	n, err := io.Copy(h, io.NewSectionReader(v.r, int64(v.Slice.Offset+offset), int64(bytes)))
	if err == nil && uint64(n) != bytes {
		err = io.ErrUnexpectedEOF
	}
	return err
}

// Data は、アドレス address（ベースからのオフセット）から、それを含むリージョンのファイルの中のデータの終わり
// までを読む。
func (v *View) Data(address uint64) (*io.SectionReader, error) {
	for _, reg := range v.Regions {
		if address >= reg.Address && address-reg.Address < reg.FileBytes {
			skip := address - reg.Address
			return io.NewSectionReader(v.r, int64(v.Slice.Offset+reg.FileOffset+skip), int64(reg.FileBytes-skip)), nil
		}
	}
	return nil, errors.New("nos: アドレスがリージョンのファイルの中のデータにない")
}

// Offered は、ライブラリーのイメージが提供するプロバイダー一つ：名前と版と旗（PROVIDES）と、名前ごとのエクスポートと
// 転送の項（EXPORTS、FORWARDS）。リンカーはこれでインポートを結び、要求（REQUIRES）の minor と built を決める。
type Offered struct {
	Name         string
	Major, Minor uint32
	Flags        uint32
	Symbols      map[string]Offer
}

// Offer は、提供するシンボル一つ。
type Offer struct {
	Since   uint32 // 現れた minor
	Flags   uint32 // エクスポートの旗。転送の項は 0
	Forward bool   // 転送の項（行き先はライブラリーの要求のプロバイダーの同じ名前）
}

// Provides は、ライブラリーのイメージが提供するプロバイダーを、PROVIDES の順に返す。並びと名前の重なりの全部の
// 規則は読み込み側（common/nos_read.c）が確かめる。ここが確かめるのは、読む項がテーブルとスライスの中にあり、名前が
// STRINGS の中で終わることだけ。
func (v *View) Provides() ([]Offered, error) {
	strs, err := v.tableData(TableStrings, 0)
	if err != nil {
		return nil, err
	}
	provides, err := v.tableData(TableProvides, ProviderBytes)
	if err != nil {
		return nil, err
	}
	var out []Offered
	if err := v.records(TableProvides, provides, func(b []byte) error {
		var p Provider
		decodeRecord(b, &p)
		name, err := cstring(strs, p.Name)
		if err != nil {
			return err
		}
		out = append(out, Offered{Name: name, Major: p.Major, Minor: p.Minor, Flags: p.Flags, Symbols: map[string]Offer{}})
		return nil
	}); err != nil {
		return nil, err
	}
	exports, err := v.tableData(TableExports, ExportBytes)
	if err != nil {
		return nil, err
	}
	if err := v.records(TableExports, exports, func(b []byte) error {
		var e Export
		decodeRecord(b, &e)
		name, err := cstring(strs, e.Name)
		if err != nil || uint64(e.Provider) >= uint64(len(out)) {
			return errBroken
		}
		out[e.Provider].Symbols[name] = Offer{Since: e.Since, Flags: e.Flags}
		return nil
	}); err != nil {
		return nil, err
	}
	forwards, err := v.tableData(TableForwards, ForwardBytes)
	if err != nil {
		return nil, err
	}
	if err := v.records(TableForwards, forwards, func(b []byte) error {
		var f Forward
		decodeRecord(b, &f)
		name, err := cstring(strs, f.Name)
		if err != nil || uint64(f.Provider) >= uint64(len(out)) {
			return errBroken
		}
		out[f.Provider].Symbols[name] = Offer{Since: f.Since, Forward: true}
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// tableData は、種類 typ のテーブルの中身。無ければ nil。entryBytes が 0 でなければ、項の大きさがそれ以上であること
// を確かめる。
func (v *View) tableData(typ uint32, entryBytes uint32) ([]byte, error) {
	for _, t := range v.Tables {
		if t.Type != typ {
			continue
		}
		if entryBytes != 0 && t.EntryBytes < entryBytes || !within(t.Offset, t.Bytes, v.Slice.Bytes) {
			return nil, errBroken
		}
		return readAt(v.r, v.Slice.Offset+t.Offset, t.Bytes)
	}
	return nil, nil
}

// records は、種類 typ のテーブルの中身 data を、項ごとに fn へ渡す。
func (v *View) records(typ uint32, data []byte, fn func([]byte) error) error {
	if data == nil {
		return nil
	}
	var size uint64
	for _, t := range v.Tables {
		if t.Type == typ {
			size = uint64(t.EntryBytes)
		}
	}
	if size == 0 || uint64(len(data))%size != 0 {
		return errBroken
	}
	for at := uint64(0); at < uint64(len(data)); at += size {
		if err := fn(data[at : at+size]); err != nil {
			return err
		}
	}
	return nil
}

// decodeRecord は、項 b を x（common/nos.h の struct の Go の写し）に読む。項が x より短ければ、足りない後ろの欄は
// 0（拡張の規則で、古い項の知らない欄）。
func decodeRecord(b []byte, x any) {
	full := make([]byte, binary.Size(x))
	copy(full, b)
	binary.Decode(full, binary.LittleEndian, x)
}

// cstring は、STRINGS の offset からの NUL で終わる名前。
func cstring(strs []byte, offset uint32) (string, error) {
	if uint64(offset) >= uint64(len(strs)) {
		return "", errBroken
	}
	for i := int(offset); i < len(strs); i++ {
		if strs[i] == 0 {
			return string(strs[offset:i]), nil
		}
	}
	return "", errBroken
}

// DefaultLibraries は、リンクの入力のライブラリー（cmd/link の -nlib）を渡さない時に使うもの：Nocturne の上で
// 組む時の、SDK の中核のライブラリーと UI のライブラリー（Nocturne の ports/go/ui が直に呼ぶ）。リンカーは使った
// プロバイダーだけを要求するので、UI を使わないプログラムは ui.NLIB を要求しない。ほかの OS の上では無い（-nlib で
// 渡す）。cmd/link と cmd/go（リンクの結果の cache の鍵にライブラリーの中身を含める）が同じものを使う。
func DefaultLibraries() []string {
	if runtime.GOOS == "nocturne" {
		return []string{`C:\Nocturne\SDK\Lib\core.NLIB`, `C:\Nocturne\SDK\Lib\ui.NLIB`}
	}
	return nil
}
