// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sysrand

import "internal/nocturne/core"

// read は b を系の乱数で埋める（core.Random は全部を埋めるか失敗する）。
func read(b []byte) error {
	_, err := core.Random(b)
	return err
}
