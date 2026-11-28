// Copyright 2017 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "syscall"

// executable は、走っているプログラムの文書の完全なパス（syscall.Program、中核のライブラリーの n_program_path）。
func executable() (string, error) {
	if program := syscall.Program(); program != "" {
		return program, nil
	}
	return "", ErrNotExist
}
