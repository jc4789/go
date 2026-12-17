// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"syscall"
)

// removeAll は、path を下の全部と一緒に消す。ストアの N_STORE_REMOVE が、ノードと下の全部を一回の操作で消す。
func removeAll(path string) error {
	if path == "" {
		// 空の名前は、ほかの OS の RemoveAll と同じく、何もせずに通す（Go の issue 28830）。
		return nil
	}
	// "." で終わる名前は、今のフォルダーを消すことになるので断る。
	if endsWithDot(path) {
		return &PathError{Op: "RemoveAll", Path: path, Err: syscall.EINVAL}
	}
	parent, child, err := syscall.OpenParent(path, core.StoreAccessRead|core.StoreAccessWrite|core.AccessCommon)
	if err == nil {
		err = removeChild(parent, child)
		parent.Close()
	}
	if err != nil && !IsNotExist(err) {
		return &PathError{Op: "RemoveAll", Path: path, Err: err}
	}
	return nil
}
