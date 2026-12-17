// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tool

import "os"

// Nocturne にシグナルは無く、os/signal は何も届けない（子の取り消しは、子のプロセスのハンドルで止める）。一覧は
// os.Interrupt だけ。
var signalsToForward = []os.Signal{os.Interrupt}
