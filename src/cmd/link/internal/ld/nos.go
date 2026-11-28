// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package ld

import (
	"bytes"
	"cmd/internal/objabi"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"internal/nos"
	"maps"
	"math"
	"slices"
)

// Nocturne のプログラムは .NOS のイメージ（Nocturne のソースの common/nos.h。規則と理由は docs/nos.md）。
// 置き方は lld の .NOS のライターと同じ：
//
//	ファイルの 0      struct nos_file、struct nos_slice
//	ファイルの 4096   スライス：struct nos_image、リージョンの記述
//	ファイルの 8192   リージョンの中身（HEADR から、区画の Fileoff）：CODE（Segtext）、CONSTANT（Segrodata）、
//	                  RELOCATED（Segrelrodata）、DATA（Segdata）。どれもページ境界から
//	その後ろ          テーブルの一覧とテーブルの中身（DETACHED のものを後ろに）
//
// イメージはベース 0 でリンクし（amd64 の archinit の FlagTextAddr）、カーネルがプロセスごとに乱数で選んだベースを
// 足す。足す所は R_ADDR の 8 byte の値で、リロケーションを持つ読み取り専用のデータは relro（UseRelro）が
// RELOCATED（Segrelrodata）へ移す。コードは RIP 相対で、TLS は FS からの決まった差（R_TLS_LE）なので、CODE と
// CONSTANT はリロケーションを持たない。

const (
	nosPage        = 4096
	nosSliceOffset = nosPage

	// NOSHEADR は最初のリージョンの、ファイルの中の位置：コンテナのヘッダーのページと、イメージのヘッダーのページ。
	NOSHEADR = 2 * nosPage
)

// Nocturne の ABI（Nocturne のソースの common/abi.h）：このフォークの runtime と syscall が書かれた世代
// （N_ABI_GENERATION）と、入口の像の溝の数（N_ENTRY_SLOTS）。イメージは REQUIRES の nocturne.abi で要求し、
// カーネルは major が違うか、minor が自分の N_ENTRY_SLOTS より大きいイメージを起こさない（docs/nos.md の 5.4）。
// 世代が上がったら、runtime と syscall の呼出しの番号と構造体を common/abi.h と照らしてから、ここを上げる。
const (
	nocturneABIGeneration = 26
	nocturneABIEntrySlots = 501
)

// nosTable は、書くテーブル一つ。
type nosTable struct {
	flags      uint32
	entryBytes uint32
	data       []byte
	offset     uint64 // スライスの中
}

func asmbNos(ctxt *Link) {
	if Segdwarf.Filelen != 0 {
		Exitf(".NOS のライターは DWARF の区画を書かない")
	}
	segs, regions := nosRegions()
	tables := map[uint32]*nosTable{}
	nosRelocationTables(tables, regions, nosBaseRelocations(ctxt))
	exitIfErrors()
	tables[nos.TableStrings] = &nosTable{data: []byte(nos.ProviderABI + "\x00")}
	requires := nos.Provider{Name: 0, Major: nocturneABIGeneration, Minor: nocturneABIEntrySlots,
		Built: nocturneABIEntrySlots}
	tables[nos.TableRequires] = &nosTable{flags: nos.TableCritical, entryBytes: uint32(binary.Size(requires)),
		data: nosEncode(nil, requires)}
	if !*FlagS {
		nosNameTables(ctxt, tables)
	}

	// テーブルは、リージョンのファイルの中のデータ（最後のページの終わりまで）の後ろ。
	end := uint64(NOSHEADR - nosSliceOffset)
	for _, r := range regions {
		if r.FileBytes != 0 {
			end = max(end, uint64(Rnd(int64(r.FileOffset+r.FileBytes), nosPage)))
		}
	}
	types := slices.Sorted(maps.Keys(tables)) // 一覧は種類の昇順
	tablesAt := end
	at := tablesAt + uint64(len(types))*nos.TableBytes
	for _, detached := range []bool{false, true} {
		for _, t := range types {
			if (tables[t].flags&nos.TableDetached != 0) != detached {
				continue
			}
			at = uint64(Rnd(int64(at), 8))
			tables[t].offset = at
			at += uint64(len(tables[t].data))
		}
	}
	sliceBytes := at

	out := ctxt.Out
	out.SeekSet(nosSliceOffset + int64(tablesAt))
	for _, t := range types {
		d := tables[t]
		out.Write(nosEncode(nil, nos.Table{Type: t, Flags: d.flags, EntryBytes: d.entryBytes, Offset: d.offset,
			Bytes: uint64(len(d.data))}))
	}
	for _, t := range types {
		out.SeekSet(nosSliceOffset + int64(tables[t].offset))
		out.Write(tables[t].data)
	}

	file := nos.File{Magic: nos.Magic, Format: nos.Format, Kind: nos.KindProgram, HeadBytes: nos.FileBytes,
		SliceCount: 1, SliceBytes: nos.SliceBytes, TableBytes: nos.TableBytes, Slices: nos.FileBytes}
	slice := nos.Slice{Machine: nos.MachineX86_64, Offset: nosSliceOffset, Bytes: sliceBytes}
	last := regions[len(regions)-1]
	head := nos.Image{
		HeadBytes:   nos.ImageBytes,
		PageShift:   12,
		RegionCount: uint32(len(regions)),
		RegionBytes: nos.RegionBytes,
		TableCount:  uint32(len(types)),
		TableBytes:  nos.TableBytes,
		HashKind:    nos.HashSHA256,
		Features:    nos.ImageBytes,
		Regions:     nos.ImageBytes,
		Tables:      tablesAt,
		Align:       nosAlign(segs),
		Span:        uint64(Rnd(int64(last.Address+last.MemoryBytes), nosPage)),
		Entry:       nosEntry(ctxt, regions),
	}
	out.SeekSet(0)
	out.Write(nosEncode(nosEncode(nil, file), slice))
	b := nosEncode(nil, head)
	for _, r := range regions {
		b = nosEncode(b, r)
	}
	out.SeekSet(nosSliceOffset)
	out.Write(b)

	// ハッシュは、書いたファイルを読んで計算する（docs/nos.md の 5.9。cmd/internal/buildid も同じ計算で書き直す）。
	images, err := nos.Images(bytes.NewReader(out.Data()))
	if err != nil || len(images) != 1 {
		Exitf("書いた .NOS のイメージを読めない：%v", err)
	}
	h := sha256.New()
	if err := images[0].Hash(h); err != nil {
		Exitf("書いた .NOS のイメージのハッシュを計算できない：%v", err)
	}
	out.SeekSet(images[0].HashOffset())
	out.Write(h.Sum(nil))
}

// nosEncode は、x（common/nos.h の struct と同じ並びの Go の構造体）を b の後ろに足す。
func nosEncode(b []byte, x any) []byte {
	b, err := binary.Append(b, binary.LittleEndian, x)
	if err != nil {
		panic(err)
	}
	return b
}

// nosRegions は、中身のある区画と、そのリージョンの記述（アドレスの昇順）。
func nosRegions() ([]*sym.Segment, []nos.Region) {
	var segs []*sym.Segment
	var regions []nos.Region
	for _, k := range []struct {
		seg  *sym.Segment
		kind uint32
	}{
		{&Segtext, nos.RegionCode},
		{&Segrodata, nos.RegionConstant},
		{&Segrelrodata, nos.RegionRelocated},
		{&Segdata, nos.RegionData},
	} {
		seg := k.seg
		if seg.Length == 0 {
			continue
		}
		if seg.Vaddr%nosPage != 0 || seg.Fileoff%nosPage != 0 || seg.Fileoff < NOSHEADR {
			Exitf(".NOS：区画（%#x、ファイルの %#x）がページ境界にない", seg.Vaddr, seg.Fileoff)
		}
		r := nos.Region{Kind: k.kind, Address: seg.Vaddr, MemoryBytes: seg.Length, FileBytes: seg.Filelen}
		if r.FileBytes != 0 {
			r.FileOffset = seg.Fileoff - nosSliceOffset
		}
		if k.kind != nos.RegionData && r.FileBytes != r.MemoryBytes {
			Exitf(".NOS：区画（%#x）のファイルの中の大きさがメモリーの大きさと違う", seg.Vaddr)
		}
		segs = append(segs, seg)
		regions = append(regions, r)
	}
	if len(regions) == 0 || regions[0].Kind != nos.RegionCode {
		Exitf(".NOS：コードが無い")
	}
	return segs, regions
}

// nosAlign は、ベースのアラインメント：ページと、区画の中のセクションの一番大きいアラインメント。
func nosAlign(segs []*sym.Segment) uint64 {
	align := uint64(nosPage)
	for _, seg := range segs {
		for _, sect := range seg.Sections {
			align = max(align, uint64(sect.Align))
		}
	}
	return align
}

// nosEntry は、エントリーポイント（CODE の中）。
func nosEntry(ctxt *Link, regions []nos.Region) uint64 {
	entry, code := uint64(Entryvalue(ctxt)), regions[0]
	if entry < code.Address || entry-code.Address >= code.MemoryBytes {
		Exitf(".NOS：エントリーポイント %#x が CODE の中にない", entry)
	}
	return entry
}

// nosBaseRelocations は、ベースを足す 8 byte の値のアドレス（昇順）：書いた記号の R_ADDR。CODE と CONSTANT
// にあれば誤り（docs/nos.md の 5.2）。弱い参照の先が無い R_ADDR も、relocsym が runtime.unreachableMethod の
// アドレスを書くので、ベースを足す。
func nosBaseRelocations(ctxt *Link) []uint64 {
	ldr := ctxt.loader
	var out []uint64
	scan := func(s loader.Sym) {
		if !ldr.AttrReachable(s) {
			return
		}
		relocs := ldr.Relocs(s)
		for ri := 0; ri < relocs.Count(); ri++ {
			r := relocs.At(ri)
			if r.Type() != objabi.R_ADDR || r.Siz() == 0 || r.Sym() == 0 {
				continue
			}
			sect := ldr.SymSect(s)
			if sect == nil || (sect.Seg != &Segrelrodata && sect.Seg != &Segdata) {
				ldr.Errorf(s, ".NOS：%s への絶対アドレスのリロケーションが、リロケーションを持てないリージョンにある",
					ldr.SymName(r.Sym()))
				continue
			}
			if r.Siz() != 8 {
				ldr.Errorf(s, ".NOS：%s への %d byte の絶対アドレス（ベースリロケーションは 8 byte の値だけ）",
					ldr.SymName(r.Sym()), r.Siz())
				continue
			}
			at := uint64(ldr.SymValue(s)) + uint64(r.Off())
			if at%nosPage+8 > nosPage {
				ldr.Errorf(s, ".NOS：%s への絶対アドレス（%#x）がページ境界をまたぐ", ldr.SymName(r.Sym()), at)
				continue
			}
			out = append(out, at)
		}
	}
	for _, s := range ctxt.Textp {
		scan(s)
	}
	for _, s := range ctxt.datap {
		scan(s)
	}
	slices.Sort(out)
	for i := 1; i < len(out); i++ {
		if out[i] == out[i-1] {
			Exitf(".NOS：同じアドレス（%#x）に二つのベースリロケーション", out[i])
		}
	}
	return out
}

// nosRelocationTables は RELOCATIONS と RELOCATION_DATA（docs/nos.md の 5.3）：リージョンごとの run が、
// uint32_t start[pages + 1] と uint16_t offset[] を指す。
func nosRelocationTables(tables map[uint32]*nosTable, regions []nos.Region, at []uint64) {
	if len(at) == 0 {
		return
	}
	var runs, data []byte
	next := 0
	for i, r := range regions {
		first := next
		for next < len(at) && at[next] < r.Address+r.FileBytes {
			if at[next] < r.Address || at[next]+8 > r.Address+r.FileBytes {
				Exitf(".NOS：ベースリロケーション（%#x）がリージョンのファイルの中のデータにない", at[next])
			}
			next++
		}
		if first == next {
			continue
		}
		pages := (r.FileBytes + nosPage - 1) / nosPage
		start := make([]uint32, pages+1)
		for _, a := range at[first:next] {
			start[(a-r.Address)/nosPage+1]++
		}
		for p := uint64(1); p <= pages; p++ {
			start[p] += start[p-1]
		}
		for len(data)%4 != 0 {
			data = append(data, 0)
		}
		run := nos.RelocationRun{Region: uint32(i), Kind: nos.RelocateAdd64, Pages: uint64(len(data))}
		data = nosEncode(data, start)
		run.Entries = uint64(len(data))
		for _, a := range at[first:next] {
			data = binary.LittleEndian.AppendUint16(data, uint16((a-r.Address)%nosPage))
		}
		runs = nosEncode(runs, run)
	}
	if next != len(at) {
		Exitf(".NOS：ベースリロケーション（%#x）がリージョンの外にある", at[next])
	}
	tables[nos.TableRelocations] = &nosTable{flags: nos.TableCritical, entryBytes: nos.RelocationRunBytes, data: runs}
	tables[nos.TableRelocationData] = &nosTable{flags: nos.TableCritical, data: data}
}

// nosNameTables は NAMES と NAME_STRINGS（docs/nos.md の 5.8）：関数の情報を持つ text の記号を、先頭の昇順に、
// 同じ先頭は一つ。名前は Go が記号の表に書く名前（ABI のラッパーには .abi0 を付ける。mangleABIName）。
func nosNameTables(ctxt *Link, tables map[uint32]*nosTable) {
	ldr := ctxt.loader
	var names []nos.Name
	var strs []byte
	offsets := map[string]uint32{}
	for _, s := range ctxt.Textp {
		fi := ldr.FuncInfo(s)
		if ldr.SymSize(s) == 0 || !fi.Valid() {
			continue
		}
		name := mangleABIName(ctxt, ldr, s, ldr.SymName(s))
		off, ok := offsets[name]
		if !ok {
			if uint64(len(strs))+uint64(len(name))+1 > math.MaxUint32 {
				Exitf(".NOS：関数名の表が 4 GiB を超える")
			}
			off = uint32(len(strs))
			offsets[name] = off
			strs = append(append(strs, name...), 0)
		}
		names = append(names, nos.Name{Start: uint64(ldr.SymValue(s)), Bytes: uint64(ldr.SymSize(s)), Name: off})
	}
	slices.SortStableFunc(names, func(a, b nos.Name) int { return cmp.Compare(a.Start, b.Start) })
	names = slices.CompactFunc(names, func(a, b nos.Name) bool { return a.Start == b.Start })
	if len(names) == 0 {
		return
	}
	tables[nos.TableNames] = &nosTable{flags: nos.TableDetached, entryBytes: nos.NameBytes, data: nosEncode(nil, names)}
	tables[nos.TableNameStrings] = &nosTable{flags: nos.TableDetached, data: strs}
}
