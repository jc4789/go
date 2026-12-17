// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sysrand

import "internal/nocturne/core"

// read は、b をシステムのエントロピーで埋める（n_random は全部を埋めるか失敗する）。
func read(b []byte) error {
	return core.Random(b)
}
