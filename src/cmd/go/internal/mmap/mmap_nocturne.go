// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mmap

import (
	"fmt"
	"internal/nocturne/core"
	"io/fs"
	"os"
	"unsafe"
)

// mmapFile は、ファイルの全部を、読むだけの写しとしてこのプロセスの番地の空間に置く（ファイルの中身の section）。頁は
// 初めて触れた時にファイルから読まれ、写しはプロセスの終わりまで有る。
func mmapFile(f *os.File) (Data, error) {
	st, err := f.Stat()
	if err != nil {
		return Data{}, err
	}
	size := st.Size()
	if int64(int(size)) != size {
		return Data{}, fmt.Errorf("%s: too large to map", f.Name())
	}
	if size == 0 {
		return Data{f, nil}, nil
	}
	p, err := core.MapFile(core.Handle(f.Fd()), uint64(size))
	if err != nil {
		return Data{}, &fs.PathError{Op: "mmap", Path: f.Name(), Err: err}
	}
	return Data{f, unsafe.Slice((*byte)(p), int(size))}, nil
}
