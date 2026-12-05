// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import "syscall"

// hostname：機械の名前を読む口は、Nocturne の OS のライブラリーに無い。
func hostname() (name string, err error) {
	return "", NewSyscallError("hostname", syscall.ENOTSUP)
}
