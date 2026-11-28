// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !js && !wasip1 && !nocturne

package toolchain

import (
	"cmd/go/internal/base"
	"os"
	"runtime"
	"syscall"
)

// processReplaceable reports whether the go command replaces itself with the
// selected toolchain (syscall.Exec) instead of running it as a subprocess.
const processReplaceable = runtime.GOOS != "windows"

func replaceProcess(gotoolchain, exe string) {
	err := syscall.Exec(exe, os.Args, os.Environ())
	base.Fatalf("exec %s: %v", gotoolchain, err)
}
