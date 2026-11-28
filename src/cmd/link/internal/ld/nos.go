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
	"os"
	"slices"
	"strings"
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
//
// OS の機能は、リンクの入力のライブラリー（-nlib の .NLIB。既定は nos.DefaultLibraries）のエクスポートを、インポート
// で使う（docs/records/nos-20261127/sekkei.md の 2.10）。インポートは、runtime と syscall の
// //go:cgo_import_dynamic <Go の変数> <エクスポートの名前> "<プロバイダー>" が名指す 8 byte の Go の変数で、
// donos がその変数を RELOCATED の中のスロットの並び（.nosimports）に置き、asmbNos が IMPORTS に書く。カーネルは、
// スロットのページに初めてアクセスがあった時に、エクスポートの番地をスロットに書く。コードはスロットを読んで呼ぶ。

const (
	nosPage        = 4096
	nosSliceOffset = nosPage

	// NOSHEADR は最初のリージョンの、ファイルの中の位置：コンテナのヘッダーのページと、イメージのヘッダーのページ。
	NOSHEADR = 2 * nosPage
)

// nosLibraries は、リンクの入力のライブラリー（-nlib）のパス。
type nosLibraries []string

func (l *nosLibraries) String() string     { return strings.Join(*l, ",") }
func (l *nosLibraries) Set(s string) error { *l = append(*l, s); return nil }

var flagNlib nosLibraries

// nosLink は、donos が決めたインポートの結び付け。asmbNos が REQUIRES と IMPORTS に書く。
var nosLink struct {
	requires []nosRequire // 名前の byte の昇順
	imports  []nosImport  // スロットの昇順
}

// nosRequire は、要求するプロバイダー一つ（struct nos_provider の REQUIRES の項）。
type nosRequire struct {
	name                string
	major, minor, built uint32
}

// nosImport は、インポート一つ：スロットの Go の変数、要求の番号、エクスポートの名前、弱いか。
type nosImport struct {
	s        loader.Sym
	provider uint32
	name     string
	weak     bool
}

// donos は、インポートを結ぶ（dodata より前）。
//   - リンクの入力のライブラリーの PROVIDES、EXPORTS、FORWARDS を読み、インポートの名前を、プロバイダーの
//     エクスポートか転送の項に引く。無ければエラー（弱いインポートは、無くてもよい）。
//   - 要求の minor は強いインポートの since の最大、built はライブラリーの PROVIDES の minor（sekkei.md の 2.2）。
//     プロセスのランタイム（NOS_PROVIDER_PROCESS）のプロバイダーは、インポートが無くても要求する（2.11）。
//   - インポートの Go の変数を、RELOCATED に置く .nosimports の内側のシンボル（8 byte ずつ）にする。カーネルが
//     書いた後、スロットは読み取り専用になる。
//
// 弱いインポートは、//go:cgo_import_dynamic の名前の後ろに #weak を付ける（エクスポートが無ければ、スロットは 0）。
func (ctxt *Link) donos() {
	ldr := ctxt.loader
	paths := []string(flagNlib)
	if len(paths) == 0 {
		paths = nos.DefaultLibraries()
	}
	offered := map[string]nos.Offered{}
	var process []string
	for _, path := range paths {
		for _, o := range nosReadLibrary(path) {
			if _, dup := offered[o.Name]; dup {
				Exitf(".NOS：プロバイダー %s を二つのライブラリーが提供する（%s）", o.Name, path)
			}
			offered[o.Name] = o
			if o.Flags&nos.ProviderProcess != 0 {
				process = append(process, o.Name)
			}
		}
	}
	if len(process) != 1 {
		Exitf(".NOS：リンクの入力のライブラリー（-nlib）に、プロセスのランタイム（NOS_PROVIDER_PROCESS）のプロバイダーが "+
			"%d ある（中核のライブラリー core.NLIB を一つ渡す）", len(process))
	}
	required := map[string]*nosRequire{}
	need := func(name string) *nosRequire {
		r := required[name]
		if r == nil {
			o := offered[name]
			r = &nosRequire{name: name, major: o.Major, built: o.Minor}
			required[name] = r
		}
		return r
	}
	need(process[0])

	var imports []nosImport
	for s := loader.Sym(1); s < loader.Sym(ldr.NSym()); s++ {
		if !ldr.AttrReachable(s) || ldr.SymType(s) != sym.SDYNIMPORT {
			continue
		}
		provider, name := ldr.SymDynimplib(s), ldr.SymExtname(s)
		weak := false
		switch v := ldr.SymDynimpvers(s); v {
		case "":
		case "weak":
			weak = true
		default:
			ldr.Errorf(s, ".NOS：インポート %s の印 #%s を知らない（#weak だけ）", name, v)
			continue
		}
		o, ok := offered[provider]
		if !ok {
			ldr.Errorf(s, ".NOS：インポート %s のプロバイダー %q を提供するライブラリーが、リンクの入力（-nlib）に無い", name, provider)
			continue
		}
		offer, ok := o.Symbols[name]
		if !ok && !weak {
			ldr.Errorf(s, ".NOS：%s（%d.%d）は %s をエクスポートしない", provider, o.Major, o.Minor, name)
			continue
		}
		r := need(provider)
		if ok && !weak {
			r.minor = max(r.minor, offer.Since)
		}
		imports = append(imports, nosImport{s: s, name: name, weak: weak})
	}
	exitIfErrors()

	names := slices.Sorted(maps.Keys(required)) // 名前の byte の昇順（Go の文字列の比べ）
	index := map[string]uint32{}
	for i, name := range names {
		index[name] = uint32(i)
		nosLink.requires = append(nosLink.requires, *required[name])
	}
	for i := range imports {
		imports[i].provider = index[ldr.SymDynimplib(imports[i].s)]
	}
	slices.SortFunc(imports, func(a, b nosImport) int {
		return cmp.Or(cmp.Compare(a.provider, b.provider), cmp.Compare(a.name, b.name), cmp.Compare(a.s, b.s))
	})
	if len(imports) == 0 {
		return
	}
	slots := ldr.CreateSymForUpdate(".nosimports", 0)
	slots.SetType(sym.SELFRELROSECT)
	slots.SetAlign(8)
	for i, imp := range imports {
		su := ldr.MakeSymbolUpdater(imp.s)
		su.SetType(sym.SRODATA)
		su.SetSize(8)
		su.SetValue(int64(8 * i))
		slots.AddInteriorSym(imp.s)
	}
	slots.SetSize(int64(8 * len(imports)))
	nosLink.imports = imports
}

// nosReadLibrary は、リンクの入力のライブラリーが提供するプロバイダー。
func nosReadLibrary(path string) []nos.Offered {
	f, err := os.Open(path)
	if err != nil {
		Exitf(".NOS：リンクの入力のライブラリーを開けない：%v", err)
	}
	defer f.Close()
	images, err := nos.Images(f)
	if err != nil || len(images) == 0 || images[0].Kind != nos.KindLibrary {
		Exitf(".NOS：%s はライブラリー（.NLIB）でない：%v", path, err)
	}
	if len(images) != 1 || images[0].Slice.Machine != nos.MachineX86_64 {
		Exitf(".NOS：%s に x86-64 のイメージが一つでない", path)
	}
	offered, err := images[0].Provides()
	if err != nil {
		Exitf(".NOS：%s のプロバイダーとエクスポートを読めない：%v", path, err)
	}
	return offered
}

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
	relocations := nosBaseRelocations(ctxt)
	nosRelocationTables(tables, regions, relocations)
	exitIfErrors()
	nosImportTables(ctxt, tables, regions, relocations)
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
		// プログラムの TLS：runtime.tlsg（g）だけで、テンプレートを持たない（0 で始まる）。中核のライブラリーが
		// スレッドごとに [TP - 8, TP) に置き、コードは -8(FS) で読む（Tlsoffset。sekkei.md の 2.6）。
		TLSBytes: uint64(-ctxt.Tlsoffset),
		TLSAlign: uint64(-ctxt.Tlsoffset),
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

// nosImportTables は STRINGS、REQUIRES、IMPORTS（donos が決めた結び付け）。スロットは RELOCATED の中にあり、
// ベースリロケーションを持たない（relocations はベースリロケーションの番地の昇順）。
func nosImportTables(ctxt *Link, tables map[uint32]*nosTable, regions []nos.Region, relocations []uint64) {
	ldr := ctxt.loader
	var strs []byte
	offsets := map[string]uint32{}
	str := func(s string) uint32 {
		off, ok := offsets[s]
		if !ok {
			off = uint32(len(strs))
			offsets[s] = off
			strs = append(append(strs, s...), 0)
		}
		return off
	}
	var requires []byte
	for _, r := range nosLink.requires {
		requires = nosEncode(requires, nos.Provider{Name: str(r.name), Major: r.major, Minor: r.minor, Built: r.built})
	}
	var imports []byte
	for _, imp := range nosLink.imports {
		slot := uint64(ldr.SymValue(imp.s))
		in := false
		for _, r := range regions {
			if r.Kind == nos.RegionRelocated && slot >= r.Address && slot+8 <= r.Address+r.FileBytes {
				in = true
			}
		}
		if !in || slot%8 != 0 {
			ldr.Errorf(imp.s, ".NOS：インポート %s のスロット（%#x）が RELOCATED の中の 8 に揃う所にない", imp.name, slot)
			continue
		}
		if i, _ := slices.BinarySearch(relocations, slot-7); i < len(relocations) && relocations[i] < slot+8 {
			ldr.Errorf(imp.s, ".NOS：インポート %s のスロット（%#x）にベースリロケーションがある", imp.name, slot)
			continue
		}
		var flags uint32
		if imp.weak {
			flags = nos.ImportWeak
		}
		imports = nosEncode(imports, nos.Import{Slot: slot, Provider: imp.provider, Name: str(imp.name), Flags: flags})
	}
	exitIfErrors()
	tables[nos.TableStrings] = &nosTable{data: strs}
	tables[nos.TableRequires] = &nosTable{flags: nos.TableCritical, entryBytes: uint32(binary.Size(nos.Provider{})),
		data: requires}
	if len(imports) != 0 {
		tables[nos.TableImports] = &nosTable{flags: nos.TableCritical, entryBytes: uint32(binary.Size(nos.Import{})),
			data: imports}
	}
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
