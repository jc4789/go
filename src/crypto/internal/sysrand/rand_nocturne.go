// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package sysrand

import "internal/nocturne/core"

// read は、b をシステムのエントロピーで埋める（n_random は全部を埋めるか失敗する）。
func read(b []byte) error {
	return core.Random(b)
}
