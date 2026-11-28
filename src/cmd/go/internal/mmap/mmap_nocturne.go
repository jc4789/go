// Copyright 2026 Nocturne contributors.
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

// mmapFile は文書の全部を、読むだけの共有のページとしてアドレス空間に置く（契約の document_map と shared_map）。頁は
// 初めて触れた時に文書から読まれる。写像は文書と共有のページのハンドルを閉じた後も残り、プロセスの終わりまで有効。
func mmapFile(f *os.File) (Data, error) {
	st, err := f.Stat()
	if err != nil {
		return Data{}, err
	}
	size := st.Size()
	if int64(int(size)) != size {
		return Data{}, fmt.Errorf("%s: 大きすぎてマップできない", f.Name())
	}
	if size == 0 {
		return Data{f, nil}, nil
	}
	shared, err := core.DocumentMap(core.Document(f.Fd()), 0, uint64(size))
	if err != nil {
		return Data{}, &fs.PathError{Op: "mmap", Path: f.Name(), Err: err}
	}
	address, err := core.SharedMap(shared, uint64(size), core.MemoryAccessRead)
	core.HandleClose(core.Handle(shared))
	if err != nil {
		return Data{}, &fs.PathError{Op: "mmap", Path: f.Name(), Err: err}
	}
	// address は Go のヒープの外の番地なので、欄の 8 byte をポインターとして読む（GC は追わない）。
	data := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&address))), int(size))
	return Data{f, data}, nil
}
