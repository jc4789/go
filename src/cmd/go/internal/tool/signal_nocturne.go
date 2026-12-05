// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package tool

import "os"

// Nocturne にシグナルは無く、os/signal は何も届けない（子の取り消しは、子のプロセスのハンドルで止める）。一覧は
// os.Interrupt だけ。
var signalsToForward = []os.Signal{os.Interrupt}
