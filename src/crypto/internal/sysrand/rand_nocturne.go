// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sysrand

import "syscall"

// read fills b from the system's entropy (the core library's n_random), which
// fills the whole buffer or fails.
func read(b []byte) error {
	return syscall.Random(b)
}
