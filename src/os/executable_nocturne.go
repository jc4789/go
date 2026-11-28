// Copyright 2017 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "internal/nocturne/core"

// executable は、走っているプログラムの文書の完全なパス（core.ProgramPath）。
func executable() (string, error) {
	return core.Text(core.ProgramPath)
}
