// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/internal/obj"
	"cmd/internal/objabi"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"cmp"
	"encoding/binary"
	"flag"
	"fmt"
	"internal/nos"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Nocturne のプログラムはイメージ（Nocturne の common/nos.h。規則と理由は docs/nos.md）。イメージは番地 0 で
// リンクし、ファイルの中の位置とイメージの中の位置を同じにする（docs/nos.md の 3.2）：
//
//	0                  頭の領域（CONSTANT、共通）：struct nos_head と表の一覧
//	HEADR              Segtext       → CODE（x86-64）
//	                   Segrodata     → CONSTANT（共通）。最後のセクション .nostables に、マップする表の全部
//	                   Segrelrodata  → BOUND（共通）：番地を含む定数と、インポートの語（.nosimports）
//	                   Segdata       → 番地を含まないセクションは DATA、含むセクションは DATA_BOUND、bss は ZERO
//	ファイルの終わり    ATTACHED の中身（マップしない）
//
// 領域の境は頁に揃える。Segdata の中で領域の種類が変わる所は nosLayout が頁に揃える。コードは RIP 相対で、TLS は FS
// からの正の位置（R_TLS_LE。g は 0(FS)）なので、番地の補正の対象（R_ADDR の 8 byte の語）は BOUND と DATA_BOUND にだけ
// ある。
//
// OS の機能は、ライブラリーの名前で取り込む（docs/nos.md の 3.4）。runtime と標準ライブラリーとプログラムは
//
//	//go:cgo_import_dynamic <Go の変数> <名前> "<ライブラリー>" "<呼び出しの形の印>" [optional]
//
// で 8 byte の Go の変数を名指し、donos がその変数をインポートの語にする。読み込みの時にカーネルが相手の番地を書き、語は
// その後読み取り専用になる。形の字の書き方は nosShape。
//
// C のコードが関数ポインターで呼ぶ Go の関数（プログラムの入口、スレッドの入口）は
//
//	//go:cgo_nocturne_entry <記号> "<関数の型の N! の符号化>"
//
// で宣言する。リンカーは入口の直前の 8 byte に前向きの CFI の識別子を書き（docs/nocturne-native-abi.md の §0）、入口が
// ENDBR64 で始まることを確かめる。

var (
	flagNosName   = flag.String("name", "", "Nocturne：イメージの `名前`（頭の name）。無ければ出力のファイルの名前から拡張子を除いた物")
	flagNosAttach nosAttachFlag
)

func init() {
	flag.Var(&flagNosAttach, "attach", "Nocturne：ファイルを添付のデータ（ATTACHED）に `名=パス` で入れる。複数書ける")
}

// nosAttachFlag は -attach 名=パス の並び（ATTACHED に入れるファイル。docs/nos.md の 3.9）。
type nosAttachFlag []nosAttached

type nosAttached struct{ name, path string }

func (a *nosAttachFlag) String() string { return fmt.Sprint(*a) }

func (a *nosAttachFlag) Set(s string) error {
	name, path, ok := strings.Cut(s, "=")
	if !ok || name == "" || path == "" {
		return fmt.Errorf("-attach の形は 名=パス")
	}
	*a = append(*a, nosAttached{name, path})
	return nil
}

// nosImportDecl は、cgo_import_dynamic が Nocturne の形で書いたインポートの、名前のほかの欄。
type nosImportDecl struct {
	shape    string
	optional bool
}

// nos は、リンクの間に NOS のために集める物。
var nosState struct {
	decls   map[loader.Sym]nosImportDecl
	entries map[loader.Sym]string // CFI の入口と、その関数の型の N! の符号化
	imports []nosImport           // (ライブラリー, 名前, 形) の昇順
	unwind  []nosUnwindRun        // 関数の pcsp から作った巻き戻しの範囲（関数の先頭からの位置）
	descs   []nosUnwindDesc
	kinds   map[*sym.Section]uint64 // セクションの領域の種類
	tables  *sym.Section            // .nostables
}

type nosImport struct {
	s        loader.Sym
	library  string
	name     string
	shape    []uint64
	optional bool
}

type nosUnwindRun struct {
	s            loader.Sym
	start, bytes uint64 // 関数の先頭から
	desc         uint64
}

// nosUnwindDesc は struct nos_unwind_frame と、x86-64 の保たれるレジスター（§0：rbx、rbp、r12、r13、r14、r15）の語。
type nosUnwindDesc struct {
	frame uint64
	saved [6]uint64
}

// nosRecordImport は cgo_import_dynamic の Nocturne の欄を覚える（setCgoAttr）。
func nosRecordImport(s loader.Sym, f []string) {
	if nosState.decls == nil {
		nosState.decls = map[loader.Sym]nosImportDecl{}
	}
	nosState.decls[s] = nosImportDecl{shape: f[4], optional: len(f) == 6}
}

// nosRecordEntry は cgo_nocturne_entry を覚える（setCgoAttr）。
func nosRecordEntry(s loader.Sym, typ string) {
	if nosState.entries == nil {
		nosState.entries = map[loader.Sym]string{}
	}
	nosState.entries[s] = typ
}

// nosEntryReserve は、CFI の識別子を置く入口の前に空ける byte の数（assignAddress）。
func nosEntryReserve(ctxt *Link, s loader.Sym) uint64 {
	if !ctxt.IsNocturne() {
		return 0
	}
	if _, ok := nosState.entries[s]; ok {
		return 8
	}
	return 0
}

// donos は、インポートの変数を BOUND の中の語にし、巻き戻しの範囲を作る（textaddress の前）。
func (ctxt *Link) donos() {
	ldr := ctxt.loader
	for s := loader.Sym(1); s < loader.Sym(ldr.NSym()); s++ {
		if !ldr.AttrReachable(s) || ldr.SymType(s) != sym.SDYNIMPORT {
			continue
		}
		library, name := ldr.SymDynimplib(s), ldr.SymExtname(s)
		if library == "" {
			ldr.Errorf(s, "NOS：インポート %s にライブラリーの名前が無い", name)
			continue
		}
		if v := ldr.SymDynimpvers(s); v != "" {
			ldr.Errorf(s, "NOS：インポート %s の #%s：版で結ぶ形は無い（docs/nos.md の 3.4）", name, v)
			continue
		}
		decl, ok := nosState.decls[s]
		if !ok {
			ldr.Errorf(s, "NOS：インポート %s に呼び出しの形の印が無い", name)
			continue
		}
		shape, err := nosShape(decl.shape)
		if err != nil {
			ldr.Errorf(s, "NOS：インポート %s の形 %q：%v", name, decl.shape, err)
			continue
		}
		nosState.imports = append(nosState.imports, nosImport{s: s, library: library, name: name, shape: shape,
			optional: decl.optional})
	}
	exitIfErrors()
	// 同じ (ライブラリー, 名前, 形) を取り込む変数は、一つの語と一つの項を共に使う。どれかが OPTIONAL でなければ、
	// 項も OPTIONAL でない。
	slices.SortFunc(nosState.imports, func(a, b nosImport) int {
		return cmp.Or(strings.Compare(a.library, b.library), strings.Compare(a.name, b.name),
			slices.Compare(a.shape, b.shape), strings.Compare(ldr.SymName(a.s), ldr.SymName(b.s)))
	})
	if len(nosState.imports) != 0 {
		words := ldr.CreateSymForUpdate(".nosimports", 0)
		words.SetType(sym.SELFRELROSECT)
		words.SetAlign(8)
		unique := nosState.imports[:0]
		for _, imp := range nosState.imports {
			if n := len(unique); n > 0 && unique[n-1].library == imp.library && unique[n-1].name == imp.name &&
				slices.Equal(unique[n-1].shape, imp.shape) {
				unique[n-1].optional = unique[n-1].optional && imp.optional
			} else {
				unique = append(unique, imp)
			}
			su := ldr.MakeSymbolUpdater(imp.s)
			su.SetType(sym.SRODATA)
			su.SetSize(8)
			su.SetValue(int64(8 * (len(unique) - 1)))
			words.AddInteriorSym(imp.s)
		}
		nosState.imports = unique
		words.SetSize(int64(8 * len(unique)))
	}
	for s := range nosState.entries {
		if ldr.SymType(s) != sym.STEXT {
			ldr.Errorf(s, "NOS：CFI の入口 %s が関数でない", ldr.SymName(s))
		}
	}
	exitIfErrors()
}

// nosShape は形の字を、呼び出しの形の印の語（docs/nos.md の 3.5）にする。字は C の宣言を値の名前で書いた物：
//
//	data                       データ
//	fn(引数, ...)修飾->結果    関数。修飾は無いか w（広いベクターの形）。可変長の引数は最後の引数の後ろの ...
//
// 値は void bool s8 u8 s16 u16 s32 u32 i64 ptr i128 f16 bf16 f32 f64 f128、vec<byte>、sbitint<bit>、ubitint<bit>、
// aggfloat<byte.揃え>、aggdata<byte.揃え>、aggobject<byte.揃え>。
func nosShape(text string) ([]uint64, error) {
	if text == "data" {
		return []uint64{nos.ShapeData}, nil
	}
	rest, ok := strings.CutPrefix(text, "fn(")
	if !ok {
		return nil, fmt.Errorf("data か fn( で始まらない")
	}
	params, rest, ok := strings.Cut(rest, ")")
	if !ok {
		return nil, fmt.Errorf(") が無い")
	}
	quals, result, ok := strings.Cut(rest, "->")
	if !ok {
		return nil, fmt.Errorf("-> が無い")
	}
	var flags uint64
	switch quals {
	case "":
	case "w":
		flags |= nos.ShapeFnWide
	default:
		return nil, fmt.Errorf("修飾 %q を知らない", quals)
	}
	var args []string
	if params != "" {
		args = strings.Split(params, ",")
	}
	if n := len(args); n > 0 && args[n-1] == "..." {
		flags |= nos.ShapeFnVariadic
		args = args[:n-1]
	}
	words := []uint64{nos.ShapeFn, flags}
	words, err := nosShapeValue(words, result)
	if err != nil {
		return nil, err
	}
	words = append(words, uint64(len(args)))
	for _, a := range args {
		if a == "void" {
			return nil, fmt.Errorf("引数に void")
		}
		if words, err = nosShapeValue(words, a); err != nil {
			return nil, err
		}
	}
	return words, nil
}

// nosShapeValues は値の名前と、名前の後ろの < > に書く数の個数。
var nosShapeValues = map[string]struct{ val, params uint64 }{
	"void": {nos.ShapeVoid, 0}, "bool": {nos.ShapeBool, 0},
	"s8": {nos.ShapeS8, 0}, "u8": {nos.ShapeU8, 0}, "s16": {nos.ShapeS16, 0}, "u16": {nos.ShapeU16, 0},
	"s32": {nos.ShapeS32, 0}, "u32": {nos.ShapeU32, 0}, "i64": {nos.ShapeI64, 0}, "ptr": {nos.ShapePtr, 0},
	"i128": {nos.ShapeI128, 0}, "f16": {nos.ShapeF16, 0}, "bf16": {nos.ShapeBF16, 0}, "f32": {nos.ShapeF32, 0},
	"f64": {nos.ShapeF64, 0}, "f128": {nos.ShapeF128, 0},
	"vec": {nos.ShapeVec, 1}, "sbitint": {nos.ShapeSBitInt, 1}, "ubitint": {nos.ShapeUBitInt, 1},
	"aggfloat": {nos.ShapeAggFloat, 2}, "aggdata": {nos.ShapeAggData, 2}, "aggobject": {nos.ShapeAggObject, 2},
}

func nosShapeValue(words []uint64, text string) ([]uint64, error) {
	name, params, hasParams := strings.Cut(text, "<")
	v, ok := nosShapeValues[name]
	if !ok {
		return nil, fmt.Errorf("値 %q を知らない", name)
	}
	words = append(words, v.val)
	if !hasParams {
		if v.params != 0 {
			return nil, fmt.Errorf("%s に < > の数が無い", name)
		}
		return words, nil
	}
	params, ok = strings.CutSuffix(params, ">")
	if !ok {
		return nil, fmt.Errorf("%s の > が無い", name)
	}
	fields := strings.Split(params, ".")
	if uint64(len(fields)) != v.params {
		return nil, fmt.Errorf("%s の数は %d 個（. で区切る）", name, v.params)
	}
	for _, f := range fields {
		n, err := strconv.ParseUint(f, 10, 64)
		if err != nil || n == 0 {
			return nil, fmt.Errorf("%s の数 %q", name, f)
		}
		words = append(words, n)
	}
	return words, nil
}

// nosLayout は dodata の後、address の前に、セクションの領域の種類を決め、表を置くセクション .nostables を Segrodata の
// 最後に作り、Segdata の中の種類の変わり目を頁に揃える。表の大きさは、この時に分かる物（インポート、セクションの大きさ、
// 関数の pcsp）だけから決まる。
func (ctxt *Link) nosLayout() {
	nosState.kinds = map[*sym.Section]uint64{}
	for _, sect := range Segtext.Sections {
		nosState.kinds[sect] = nos.RegionCode
	}
	for _, sect := range Segrodata.Sections {
		nosState.kinds[sect] = nos.RegionConstant
	}
	for _, sect := range Segrelrodata.Sections {
		nosState.kinds[sect] = nos.RegionBound
	}
	// Segdata の中身は .bss の前までで、.bss からは 0 で始まる（address の Segdata.Filelen）。
	bound, zero := nosBoundSections(ctxt), false
	for _, sect := range Segdata.Sections {
		zero = zero || sect.Name == ".bss"
		switch {
		case zero:
			nosState.kinds[sect] = nos.RegionZero
		case bound[sect]:
			nosState.kinds[sect] = nos.RegionDataBound
		default:
			nosState.kinds[sect] = nos.RegionData
		}
	}
	// Segdata のセクションの位置は、セグメントの頭からの位置（dodata）。種類の変わり目を頁に揃えて並べ直す。記号の値は
	// セクションの頭からの位置なので、動かない。
	page := uint64(*FlagRound)
	at := uint64(0)
	for i, sect := range Segdata.Sections {
		if i > 0 && nosState.kinds[sect] != nosState.kinds[Segdata.Sections[i-1]] {
			at = uint64(Rnd(int64(at), int64(page)))
		}
		at = uint64(Rnd(int64(at), int64(sect.Align)))
		sect.Vaddr = at
		at += sect.Length
	}

	nosMakeUnwind(ctxt)
	sect := addsection(ctxt.loader, ctxt.Arch, &Segrodata, ".nostables", 04)
	sect.Align = 8
	sect.Length = nosTablesBytes(ctxt)
	nosState.kinds[sect] = nos.RegionConstant
	nosState.tables = sect
}

// nosBoundSections は、Segdata のうち 8 byte の番地の補正（R_ADDR）を持つ記号のあるセクション。
func nosBoundSections(ctxt *Link) map[*sym.Section]bool {
	ldr := ctxt.loader
	bound := map[*sym.Section]bool{}
	for _, s := range ctxt.datap {
		sect := ldr.SymSect(s)
		if sect == nil || sect.Seg != &Segdata || bound[sect] {
			continue
		}
		relocs := ldr.Relocs(s)
		for ri := 0; ri < relocs.Count(); ri++ {
			if r := relocs.At(ri); r.Type() == objabi.R_ADDR && r.Siz() != 0 {
				bound[sect] = true
				break
			}
		}
	}
	return bound
}

// nosMakeUnwind は、関数ごとの pcsp から巻き戻しの範囲を作る（docs/nos.md の 3.8、docs/nocturne-native-abi.md の §0）。
// SP からの差が変わらない範囲ごとに一つの記録で、フレーム F は SP + 差 + 8（戻りの番地は [F - 8]）。最初に SP を動かす
// 命令が PUSHQ BP の関数（obj6 のプロローグと、同じ形の asm）は、差が 8 以上の範囲で rbp を [F - 16] に保存している。
// 同じ戻し方の続く範囲は一つにまとめ、戻し方は同じ物を一つだけ置く。
func nosMakeUnwind(ctxt *Link) {
	ldr := ctxt.loader
	descs := map[nosUnwindDesc]uint64{}
	desc := func(d nosUnwindDesc) uint64 {
		i, ok := descs[d]
		if !ok {
			i = uint64(len(nosState.descs))
			descs[d] = i
			nosState.descs = append(nosState.descs, d)
		}
		return i
	}
	for _, s := range ctxt.Textp {
		fi := ldr.FuncInfo(s)
		if !fi.Valid() || ldr.SymSize(s) == 0 {
			continue
		}
		code := ldr.Data(s)
		first, changed, savesBP := true, false, false
		it := obj.NewPCIter(uint32(ctxt.Arch.MinLC))
		for it.Init(ldr.Data(ldr.Pcsp(s))); !it.Done; it.Next() {
			start, end, delta := uint64(it.PC), uint64(it.NextPC), int64(it.Value)
			if delta < 0 || delta%8 != 0 || first && delta != 0 {
				// SP を pcsp の外で動かす asm（スタックの切り替え）の範囲：戻し方を書けないので、記録を置かない（巻き戻しは
				// ここで止まる）。
				first = false
				continue
			}
			if delta != 0 && !changed {
				changed = true
				savesBP = delta == 8 && start >= 1 && start <= uint64(len(code)) && code[start-1] == 0x55 // PUSHQ BP
			}
			first = false
			d := nosUnwindDesc{frame: uint64(delta) + 8}
			if savesBP && delta >= 8 {
				d.saved[1] = 2
			}
			r := nosUnwindRun{s: s, start: start, bytes: end - start, desc: desc(d)}
			if n := len(nosState.unwind); n > 0 && nosState.unwind[n-1].s == s && nosState.unwind[n-1].desc == r.desc &&
				nosState.unwind[n-1].start+nosState.unwind[n-1].bytes == r.start {
				nosState.unwind[n-1].bytes += r.bytes
				continue
			}
			nosState.unwind = append(nosState.unwind, r)
		}
	}
	exitIfErrors()
}

// nosGroup は一つの領域：同じ種類で続くセクション（大きさ 0 の物は除く）。
type nosGroup struct {
	kind  uint64
	arch  uint64
	sects []*sym.Section
}

// nosGroups は、頭の領域の後ろの領域を、番地の順に。
func nosGroups() []nosGroup {
	var groups []nosGroup
	for _, seg := range []*sym.Segment{&Segtext, &Segrodata, &Segrelrodata, &Segdata} {
		for _, sect := range seg.Sections {
			if sect.Length == 0 {
				continue
			}
			kind := nosState.kinds[sect]
			arch := nos.NoIndex
			if kind == nos.RegionCode {
				arch = 0
			}
			if n := len(groups); n > 0 && groups[n-1].kind == kind && groups[n-1].sects[0].Seg == seg {
				groups[n-1].sects = append(groups[n-1].sects, sect)
				continue
			}
			groups = append(groups, nosGroup{kind: kind, arch: arch, sects: []*sym.Section{sect}})
		}
	}
	return groups
}

// nosSpan は領域の大きさ。BOUND と DATA_BOUND は 8 の倍数に切り上げる（docs/nos.md の 3.3）。次の領域は頁から始まるので、
// 切り上げた分は重ならない。セクションの位置は、セグメントの頭からの位置でも番地でもよい（差だけを使う）。
func (g nosGroup) span() uint64 {
	first, last := g.sects[0], g.sects[len(g.sects)-1]
	bytes := last.Vaddr + last.Length - first.Vaddr
	if g.kind == nos.RegionBound || g.kind == nos.RegionDataBound {
		bytes = uint64(Rnd(int64(bytes), 8))
	}
	return bytes
}

// nosTable は書く表の一つ。offset は .nostables の頭から。
type nosTable struct {
	kind, arch, entryBytes uint64
	data                   []byte
	offset                 uint64
}

// nosStrings は STRINGS の中身と、字ごとの位置。
type nosStrings struct {
	data []byte
	at   map[string]uint64
}

func (t *nosStrings) add(s string) (offset, bytes uint64) {
	if t.at == nil {
		t.at = map[string]uint64{}
	}
	off, ok := t.at[s]
	if !ok {
		off = uint64(len(t.data))
		t.at[s] = off
		t.data = append(t.data, s...)
	}
	return off, uint64(len(s))
}

// nosImageName は頭の name。
func nosImageName() string {
	if *flagNosName != "" {
		return *flagNosName
	}
	base := filepath.Base(*flagOutfile)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// nosArchitecture は x86-64 のアーキテクチャーの名前（docs/nocturne-native-abi.md の §0）。
const nosArchitecture = "x86-64"

// nosTables は、マップする表の全部。regions は頭の領域を除く領域で、words は番地の補正の語の番地（昇順）。final が偽の時は
// 大きさだけが正しい（nosLayout が .nostables の大きさを決めるため）。
func nosTables(ctxt *Link, regions []nos.Region, words []uint64, final bool) (tables []nosTable, strs *nosStrings) {
	ldr := ctxt.loader
	strs = &nosStrings{}
	strs.add(nosImageName())
	archName, archBytes := strs.add(nosArchitecture)
	for _, a := range flagNosAttach {
		strs.add(a.name)
	}

	var shapes []uint64
	shapeAt := map[string]uint64{}
	var libraries, imports []byte
	for i := 0; i < len(nosState.imports); {
		lib := nosState.imports[i].library
		first := i
		for ; i < len(nosState.imports) && nosState.imports[i].library == lib; i++ {
			imp := nosState.imports[i]
			key := fmt.Sprint(imp.shape)
			at, ok := shapeAt[key]
			if !ok {
				at = uint64(8 * len(shapes))
				shapeAt[key] = at
				shapes = append(shapes, imp.shape...)
			}
			name, nameBytes := strs.add(imp.name)
			var flags uint64
			if imp.optional {
				flags |= nos.ImportOptional
			}
			var word uint64
			if final {
				word = uint64(ldr.SymValue(imp.s))
			}
			imports = nosEncode(imports, nos.Import{Name: name, NameBytes: nameBytes, Shape: at,
				ShapeBytes: uint64(8 * len(imp.shape)), Word: word, Flags: flags})
		}
		name, nameBytes := strs.add(lib)
		libraries = nosEncode(libraries, nos.Library{Name: name, NameBytes: nameBytes, ImportFirst: uint64(first),
			ImportCount: uint64(i - first)})
	}

	var entry uint64
	if final {
		entry = uint64(Entryvalue(ctxt))
	}
	arch := nosEncode(nil, nos.Architecture{Name: archName, NameBytes: archBytes, Entry: entry})

	// 番地の補正のビットマップ：BOUND と DATA_BOUND の領域ごとに、語の数を 8 で割って切り上げた byte を、8 に揃えて並べる。
	var addressMap []byte
	for i := range regions {
		r := &regions[i]
		if r.Kind != nos.RegionBound && r.Kind != nos.RegionDataBound {
			continue
		}
		r.AddressMap = uint64(len(addressMap))
		bitmap := make([]byte, Rnd(int64((r.Bytes/8+7)/8), 8))
		lo, _ := slices.BinarySearch(words, r.Offset)
		for _, w := range words[lo:] {
			if w >= r.Offset+r.Bytes {
				break
			}
			n := (w - r.Offset) / 8
			bitmap[n/8] |= 1 << (n % 8)
		}
		addressMap = append(addressMap, bitmap...)
	}

	var regionData []byte
	for _, r := range regions {
		regionData = nosEncode(regionData, r)
	}

	tls, tlsAlign := nosThreadBytes(ctxt)
	thread := nosEncode(nil, nos.Thread{TotalBytes: tls, Align: tlsAlign, IndexOffset: nos.NoIndex})

	var unwind, descs []byte
	for _, u := range nosState.unwind {
		var start uint64
		if final {
			start = uint64(ldr.SymValue(u.s)) + u.start
		}
		unwind = nosEncode(unwind, nos.Unwind{Start: start, Length: u.bytes, FrameDesc: u.desc})
	}
	for _, d := range nosState.descs {
		descs = nosEncode(descs, d.frame)
		descs = nosEncode(descs, d.saved)
	}

	add := func(kind, arch, entryBytes uint64, data []byte) {
		if len(data) != 0 {
			tables = append(tables, nosTable{kind: kind, arch: arch, entryBytes: entryBytes, data: data})
		}
	}
	add(nos.TableStrings, nos.NoIndex, 0, strs.data)
	add(nos.TableShapes, nos.NoIndex, 0, nosEncode(nil, shapes))
	add(nos.TableArchitectures, nos.NoIndex, nos.ArchitectureBytes, arch)
	add(nos.TableRegions, nos.NoIndex, nos.RegionBytes, regionData)
	add(nos.TableAddressMap, nos.NoIndex, 0, addressMap)
	add(nos.TableLibraries, nos.NoIndex, nos.LibraryBytes, libraries)
	add(nos.TableImports, nos.NoIndex, nos.ImportBytes, imports)
	if tls != 0 {
		add(nos.TableThread, nos.NoIndex, nos.ThreadBytes, thread)
	}
	add(nos.TableUnwind, 0, nos.UnwindBytes, unwind)
	add(nos.TableUnwindDescs, 0, uint64(8+8*len(nosUnwindDesc{}.saved)), descs)
	at := uint64(0)
	for i := range tables {
		at = uint64(Rnd(int64(at), 8))
		tables[i].offset = at
		at += uint64(len(tables[i].data))
	}
	return tables, strs
}

// nosThreadBytes は、プログラムのスレッドごとのデータ（runtime.tlsg）の大きさと揃え。中身は 0 で始まる。
func nosThreadBytes(ctxt *Link) (bytes, align uint64) {
	ldr := ctxt.loader
	align = 1
	for s := loader.Sym(1); s < loader.Sym(ldr.NSym()); s++ {
		if !ldr.AttrReachable(s) || ldr.SymType(s) != sym.STLSBSS {
			continue
		}
		bytes = max(bytes, uint64(ldr.SymValue(s)+ldr.SymSize(s)))
		align = max(align, uint64(ldr.SymAlign(s)))
	}
	return bytes, align
}

// nosHeadBytes は、頭と表の一覧の大きさ。
func nosHeadBytes(tables int) uint64 {
	return nos.HeadBytes + uint64(tables)*nos.TableBytes
}

// nosTablesBytes は .nostables の大きさ（nosLayout）。
func nosTablesBytes(ctxt *Link) uint64 {
	var regions []nos.Region
	for _, g := range nosGroups() {
		regions = append(regions, nos.Region{Kind: g.kind, Architecture: g.arch, Bytes: g.span()})
	}
	tables, _, _ := nosAllTables(ctxt, regions, nil, false)
	end := uint64(0)
	for _, t := range tables {
		end = t.offset + uint64(len(t.data))
	}
	return max(end, 8)
}

// nosAllTables は、頭の領域を regions の前に足して nosTables を作る。頭の領域の大きさは表の数で決まり、表の数は頭の
// 領域の大きさに依らないので、数を数えてから作り直す。
func nosAllTables(ctxt *Link, regions []nos.Region, words []uint64, final bool) ([]nosTable, []nos.Region, *nosStrings) {
	regions = append([]nos.Region{{Kind: nos.RegionConstant, Architecture: nos.NoIndex, Align: uint64(*FlagRound)}},
		regions...)
	tables, _ := nosTables(ctxt, regions, words, final)
	regions[0].Bytes = uint64(Rnd(int64(nosHeadBytes(len(tables)+nosUnmappedCount())), 8))
	if regions[0].Bytes > uint64(HEADR) {
		Exitf("NOS：表の一覧（%d 項）が頭の領域（%d byte）に入らない", len(tables), HEADR)
	}
	tables, strs := nosTables(ctxt, regions, words, final)
	return tables, regions, strs
}

// nosEncode は、x（common/nos.h の struct と同じ並びの Go の値）を b の後ろに足す。
func nosEncode(b []byte, x any) []byte {
	b, err := binary.Append(b, binary.LittleEndian, x)
	if err != nil {
		panic(err)
	}
	return b
}

// nosAddressWords は、番地の補正の語の番地（昇順）：書いた記号の 8 byte の R_ADDR。BOUND と DATA_BOUND の外にあるか、
// 8 に揃っていなければ誤り。弱い参照の先が無い R_ADDR も、relocsym が runtime.unreachableMethod の番地を書くので補正する。
func nosAddressWords(ctxt *Link) []uint64 {
	ldr := ctxt.loader
	var out []uint64
	scan := func(s loader.Sym) {
		if !ldr.AttrReachable(s) {
			return
		}
		relocs := ldr.Relocs(s)
		for ri := 0; ri < relocs.Count(); ri++ {
			r := relocs.At(ri)
			if r.Type() != objabi.R_ADDR || r.Siz() == 0 {
				continue
			}
			sect := ldr.SymSect(s)
			if sect == nil || (nosState.kinds[sect] != nos.RegionBound && nosState.kinds[sect] != nos.RegionDataBound) {
				ldr.Errorf(s, "NOS：%s の番地が、番地を含めない領域にある", ldr.SymName(r.Sym()))
				continue
			}
			at := uint64(ldr.SymValue(s)) + uint64(r.Off())
			if r.Siz() != 8 || at%8 != 0 {
				ldr.Errorf(s, "NOS：%s の番地（%#x）が 8 に揃った 8 byte の語でない", ldr.SymName(r.Sym()), at)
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
	exitIfErrors()
	slices.Sort(out)
	return slices.Compact(out)
}

func asmbNos(ctxt *Link) {
	ldr := ctxt.loader
	if Segdwarf.Filelen != 0 {
		Exitf("NOS のライターは DWARF の区画を書かない")
	}
	for _, seg := range []*sym.Segment{&Segtext, &Segrodata, &Segrelrodata, &Segdata} {
		if seg.Length != 0 && (seg.Fileoff != seg.Vaddr || seg.Vaddr%uint64(*FlagRound) != 0) {
			Exitf("NOS：区画（%#x、ファイルの %#x）のファイルの中の位置が番地と違うか、頁に揃っていない", seg.Vaddr, seg.Fileoff)
		}
	}

	var regions []nos.Region
	contentEnd := uint64(0)
	for _, g := range nosGroups() {
		r := nos.Region{Kind: g.kind, Architecture: g.arch, Offset: g.sects[0].Vaddr, Bytes: g.span(),
			Align: uint64(*FlagRound)}
		if r.Kind != nos.RegionZero {
			contentEnd = max(contentEnd, r.Offset+r.Bytes)
		}
		regions = append(regions, r)
	}
	words := nosAddressWords(ctxt)
	tables, _, strs := nosAllTables(ctxt, regions, words, true)
	base := nosState.tables.Vaddr
	if end := tables[len(tables)-1].offset + uint64(len(tables[len(tables)-1].data)); end > nosState.tables.Length {
		Exitf("NOS：表（%d byte）が .nostables（%d byte）に入らない", end, nosState.tables.Length)
	}

	out := ctxt.Out
	var list []nos.Table
	for _, t := range tables {
		out.SeekSet(int64(base + t.offset))
		out.Write(t.data)
		list = append(list, nos.Table{Kind: t.kind, Architecture: t.arch, Offset: base + t.offset,
			Bytes: uint64(len(t.data)), EntryBytes: t.entryBytes})
	}

	// マップしない物（ATTACHED）は、中身を持つ領域と OutBuf の既存 mmap 領域の後ろに置く（境界跨ぎによる負の heapPos を防ぐ）。
	at := uint64(Rnd(int64(max(contentEnd, uint64(len(out.buf)))), 8))
	if len(flagNosAttach) != 0 {
		entries := slices.Clone(flagNosAttach)
		slices.SortFunc(entries, func(a, b nosAttached) int { return strings.Compare(a.name, b.name) })
		var attached []byte
		for i, a := range entries {
			if i > 0 && entries[i-1].name == a.name {
				Exitf("NOS：添付の名前 %q が二つある", a.name)
			}
			content, err := os.ReadFile(a.path)
			if err != nil {
				Exitf("NOS：添付 %s を読めない：%v", a.name, err)
			}
			out.SeekSet(int64(at))
			out.Write(content)
			name, nameBytes := strs.add(a.name)
			attached = nosEncode(attached, nos.Attached{Name: name, NameBytes: nameBytes, Offset: at,
				Bytes: uint64(len(content))})
			at = uint64(Rnd(int64(at+uint64(len(content))), 8))
		}
		out.SeekSet(int64(at))
		out.Write(attached)
		list = append(list, nos.Table{Kind: nos.TableAttached, Architecture: nos.NoIndex, Offset: at,
			Bytes: uint64(len(attached)), EntryBytes: nos.AttachedBytes})
	}
	slices.SortFunc(list, func(a, b nos.Table) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Architecture, b.Architecture))
	})

	name, nameBytes := strs.add(nosImageName())
	b := nosEncode(nil, nos.Head{Magic: nos.MagicU64, Kind: nos.KindProgram, HeadBytes: nos.HeadBytes, Name: name,
		NameBytes: nameBytes, Tables: nos.HeadBytes, TableCount: uint64(len(list)), TableBytes: nos.TableBytes})
	b = nosEncode(b, list)
	out.SeekSet(0)
	out.Write(b)

	// 前向きの CFI の入口：直前の 8 byte に識別子、入口は ENDBR64（F3 0F 1E FA）。
	for s, typ := range nosState.entries {
		if code := ldr.Data(s); len(code) < 4 || [4]byte(code[:4]) != [4]byte{0xF3, 0x0F, 0x1E, 0xFA} {
			ldr.Errorf(s, "NOS：CFI の入口 %s が ENDBR64 で始まらない", ldr.SymName(s))
			continue
		}
		out.SeekSet(ldr.SymValue(s) - 8)
		out.Write64(nosCFIIdentifier(typ))
	}
	exitIfErrors()
}

// nosUnmappedCount は、.nostables の外に置く表の数（表の一覧の大きさのため）。
func nosUnmappedCount() int {
	if len(flagNosAttach) != 0 {
		return 1
	}
	return 0
}
