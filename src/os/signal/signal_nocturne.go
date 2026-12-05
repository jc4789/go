// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package signal

import "os"

// Nocturne にシグナルは無い：プロセスは、そのハンドルを持つ者が止め（N_PROCESS_TERMINATE）、すぐ終わる。Notify はどの
// os.Signal も受け付け、どれも届かない。

const numSig = 0

func signum(sig os.Signal) int { return -1 }

func enableSignal(sig int)       {}
func disableSignal(sig int)      {}
func ignoreSignal(sig int)       {}
func signalIgnored(sig int) bool { return false }
