// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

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
