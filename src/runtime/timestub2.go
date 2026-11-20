// Copyright 2018 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !aix && !darwin && !freebsd && !nocturne && !openbsd && !solaris && !wasip1 && !windows && !(linux && amd64) && !plan9

package runtime

//go:wasmimport gojs runtime.walltime
func walltime() (sec int64, nsec int32)
