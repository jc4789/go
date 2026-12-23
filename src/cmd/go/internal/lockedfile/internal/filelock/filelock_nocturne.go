// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filelock

import (
	"internal/nocturne/core"
	"io/fs"
	"unsafe"
)

// ファイルの錠は、ファイルのどのハンドルでも取れる byte の範囲の錠（N_STORE_LOCK）で、ほかのハンドルの錠だけを締め出す。
// ここではファイルの全部を取り、取れるまで待つ。
type lockType uint64

const (
	readLock  lockType = 1 // 共有
	writeLock lockType = 0 // 排他
)

func lock(f File, lt lockType) error {
	args := core.StoreLockArgs{Length: core.StoreWhole, Shared: uint64(lt), Wait: 1}
	if _, _, err := new(core.Operation).Call(core.Handle(f.Fd()), core.StoreLock, unsafe.Pointer(&args),
		unsafe.Sizeof(args), nil); err != nil {
		return &fs.PathError{Op: lt.String(), Path: f.Name(), Err: err}
	}
	return nil
}

func unlock(f File) error {
	args := core.StoreUnlockArgs{Length: core.StoreWhole}
	if _, _, err := new(core.Operation).Call(core.Handle(f.Fd()), core.StoreUnlock, unsafe.Pointer(&args),
		unsafe.Sizeof(args), nil); err != nil {
		return &fs.PathError{Op: "Unlock", Path: f.Name(), Err: err}
	}
	return nil
}
