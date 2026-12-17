// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "syscall"

const (
	PathSeparator     = '\\' // 名前の区切り
	PathListSeparator = ';'  // パスを並べる時の区切り
)

// IsPathSeparator は c が名前の区切りか。'/' は名前の字である。
func IsPathSeparator(c uint8) bool {
	return syscall.IsPathSeparator(c)
}
