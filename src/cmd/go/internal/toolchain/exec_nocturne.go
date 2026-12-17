// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package toolchain

// Nocturne のプロセスは自分のイメージをほかのプログラムに入れ替えない。選んだ toolchain は子のプロセスとして起動し、その
// 終わり方で終わる（Nocturne にシグナルは無いので、子へ渡すものも無い）。
const processReplaceable = false

func replaceProcess(gotoolchain, exe string) {
	runGoToolchain(gotoolchain, exe)
}
