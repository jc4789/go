// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"syscall"
)

// init は os/proc.go の init（Args = runtime_args()）の後に実行され、
// 1. N_COMMAND_START_SCHEMA の in / out チャンネルから Stdin / Stdout / Stderr を構成し（GUI 起動時は安全なフォールバック）、
// 2. Args[0] を起動ノード直下の実イメージパス（例：C:\Programs\Go\bin\go.NOS）へ補完する。
func init() {
	if len(Args) > 0 {
		if exe, err := executable(); err == nil && exe != "" {
			Args[0] = exe
		}
	}

	in, out, _, _ := syscall.CommandHandles()

	if in != 0 {
		h := in
		noClose := false
		if dup, err := in.Duplicate(core.ChannelAccessReceive | core.AccessCommon); err == nil {
			h = dup
		} else {
			noClose = true
		}
		if f, err := newChannelFile(h, "stdin", 0, true, false, false, false, noClose); err == nil {
			Stdin = f
		} else {
			if !noClose {
				h.Close()
			}
			Stdin = newNullFile("stdin")
		}
	} else {
		Stdin = newNullFile("stdin")
	}

	if out != 0 {
		makeOut := func(name string, flags uint64) *File {
			h := out
			noClose := false
			if dup, err := out.Duplicate(core.ChannelAccessSend | core.AccessCommon); err == nil {
				h = dup
			} else {
				noClose = true
			}
			f, err := newChannelFile(h, name, flags, false, true, false, true, noClose)
			if err != nil {
				if !noClose {
					h.Close()
				}
				return newLogFile(name)
			}
			return f
		}
		Stdout = makeOut("stdout", core.CommandTextNoNewline)
		Stderr = makeOut("stderr", core.CommandTextError|core.CommandTextNoNewline)
	} else {
		Stdout = newLogFile("stdout")
		Stderr = newLogFile("stderr")
	}
}
