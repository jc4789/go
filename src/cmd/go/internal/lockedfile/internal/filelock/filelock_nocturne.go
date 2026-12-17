// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filelock

import (
	"internal/nocturne/core"
	"io/fs"
)

// ファイルの錠は、ファイルのどのハンドルでも取れる byte の範囲の錠（N_STORE_LOCK）で、ほかのハンドルの錠だけを締め出す。
// ここではファイルの全部を取り、取れるまで待つ。
type lockType uint64

const (
	readLock  lockType = 1 // 共有
	writeLock lockType = 0 // 排他
)

func lock(f File, lt lockType) error {
	if _, _, err := core.Submit(core.Handle(f.Fd()), core.StoreLock, [4]uint64{0, core.StoreWhole, uint64(lt), 1},
		nil); err != nil {
		return &fs.PathError{Op: lt.String(), Path: f.Name(), Err: err}
	}
	return nil
}

func unlock(f File) error {
	if _, _, err := core.Submit(core.Handle(f.Fd()), core.StoreUnlock, [4]uint64{0, core.StoreWhole}, nil); err != nil {
		return &fs.PathError{Op: "Unlock", Path: f.Name(), Err: err}
	}
	return nil
}
