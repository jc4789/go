// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filelock

import (
	"internal/nocturne/core"
	"io/fs"
)

// 文書の錠は、開いたハンドルごとの byte の範囲の錠（契約の document_claim）。ここでは文書の全部を取り、取れるまで待つ。
type lockType core.DocumentClaimKind

const (
	readLock  = lockType(core.DocumentClaimKindShared)
	writeLock = lockType(core.DocumentClaimKindExclusive)
)

func lock(f File, lt lockType) error {
	err := core.DocumentClaim(core.Document(f.Fd()), 0, core.DocumentWhole, core.DocumentClaimKind(lt), true)
	if err != nil {
		return &fs.PathError{Op: lt.String(), Path: f.Name(), Err: err}
	}
	return nil
}

func unlock(f File) error {
	if err := core.DocumentRelease(core.Document(f.Fd()), 0, core.DocumentWhole); err != nil {
		return &fs.PathError{Op: "Unlock", Path: f.Name(), Err: err}
	}
	return nil
}
