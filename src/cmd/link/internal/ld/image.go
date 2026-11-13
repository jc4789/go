// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/link/internal/sym"
)

// A Nocturne program is an image (common/image_format.h of Nocturne): a head,
// its tables, and the segments laid out as for ELF, each from a page boundary
// of the file. The kernel maps them at the program's base, the address of the
// first page of the text segment's file. A program has no relocations, no
// imports and no thread-local template (the runtime sets the FS base itself),
// and one note: the generation of the system and the entry image's slots it
// is built for (common/abi.h of Nocturne), without which the kernel does not
// start it. The head and the tables fit in the HEADR bytes before the text.
const (
	imageHeadBytes     = 128
	imageSectionBytes  = 40
	imageFormat        = 1
	imageKindProgram   = 1
	imageMachineX86_64 = 0x8664
	imageRead          = 1
	imageWrite         = 2
	imageRun           = 4
	imageNoteProgram   = 1
	imageNoteBytes     = 8
	imageABIGeneration = 20
	imageABIEntrySlots = 485
	imagePage          = 4096
)

func imageAccess(seg *sym.Segment) uint32 {
	access := uint32(0)
	if seg.Rwx&04 != 0 {
		access |= imageRead
	}
	if seg.Rwx&02 != 0 {
		access |= imageWrite
	}
	if seg.Rwx&01 != 0 {
		access |= imageRun
	}
	return access
}

func asmbImage(ctxt *Link) {
	if Segdwarf.Filelen != 0 {
		Exitf("a Nocturne image carries no DWARF")
	}
	base := Segtext.Vaddr - Segtext.Fileoff
	if base%imagePage != 0 {
		Exitf("Nocturne image: text at %#x and file offset %#x leave the base off a page", Segtext.Vaddr, Segtext.Fileoff)
	}
	var segs []*sym.Segment
	for _, seg := range []*sym.Segment{&Segtext, &Segrodata, &Segrelrodata, &Segdata} {
		if seg.Length != 0 {
			segs = append(segs, seg)
		}
	}
	notes := uint64(imageHeadBytes + imageSectionBytes*len(segs))
	if notes+8+imageNoteBytes > uint64(HEADR) {
		Exitf("Nocturne image: the head and its tables do not fit in %d bytes", HEADR)
	}
	last := segs[len(segs)-1]
	span := uint64(Rnd(int64(last.Vaddr+last.Length), imagePage)) - base

	out := ctxt.Out
	out.SeekSet(0)
	out.WriteString("NOCTURNE")
	out.Write32(imageFormat)
	out.Write32(imageHeadBytes)
	out.Write32(imageKindProgram)
	out.Write32(imageMachineX86_64)
	out.Write64(base)
	out.Write64(span)
	out.Write64(uint64(Entryvalue(ctxt)) - base)
	out.Write64(Segdwarf.Fileoff + Segdwarf.Filelen) // the end of the file (Link.layout)
	out.Write32(imageHeadBytes)                      // sections
	out.Write32(uint32(len(segs)))
	out.Write64(0) // relocations
	out.Write64(0) // imports
	out.Write32(uint32(notes))
	out.Write32(1)
	out.Write64(0) // strings
	for i := 0; i < 4; i++ {
		out.Write64(0) // the thread-local template
	}
	for _, seg := range segs {
		out.Write64(seg.Vaddr - base)
		out.Write64(seg.Length)
		if seg.Filelen != 0 {
			out.Write64(seg.Fileoff)
		} else {
			out.Write64(0)
		}
		out.Write64(seg.Filelen)
		out.Write32(imageAccess(seg))
		out.Write32(0)
	}
	out.Write32(imageNoteProgram)
	out.Write32(imageNoteBytes)
	out.Write32(imageABIGeneration)
	out.Write32(imageABIEntrySlots)
}
