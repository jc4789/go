// Copyright 2018 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !aix && !darwin && !freebsd && !nocturne && !openbsd && !plan9 && !solaris && !wasip1

package runtime

//go:wasmimport gojs runtime.nanotime1
func nanotime1() int64
