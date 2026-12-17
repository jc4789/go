// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "syscall"

// hostname：機械の名前を読む口は、Nocturne の OS のライブラリーに無い。
func hostname() (name string, err error) {
	return "", NewSyscallError("hostname", syscall.ENOTSUP)
}
