// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

// 一度の知らせ（note）と、M ごとの錠の数（mutex の眠り。lock_spinbit.go）。どちらも、8 byte に揃った語の値が変わるのを
// 中核のライブラリーの番地の待ち（n_wait_on_address、n_wake_address：core/queue.h）で待つ。note.key は uintptr なので
// その語を、錠の数は mOS.waitsema を使う。

//go:nosplit
func noteKey(n *note) *uint64 {
	return (*uint64)(unsafe.Pointer(&n.key))
}

func noteclear(n *note) {
	n.key = 0
}

func notewakeup(n *note) {
	old := atomic.Xchg64(noteKey(n), 1)
	if old != 0 {
		print("notewakeup - double wakeup (", old, ")\n")
		throw("notewakeup - double wakeup")
	}
	nocturneWake(noteKey(n), 1)
}

func notesleep(n *note) {
	gp := getg()
	if gp != gp.m.g0 {
		throw("notesleep not on g0")
	}
	for atomic.Load64(noteKey(n)) == 0 {
		gp.m.blocked = true
		nocturneWait(noteKey(n), 0, -1)
		gp.m.blocked = false
	}
}

// May run with m.p==nil if called from notetsleep, so write barriers
// are not allowed.
//
//go:nosplit
//go:nowritebarrier
func notetsleep_internal(n *note, ns int64) bool {
	gp := getg()
	if ns < 0 {
		for atomic.Load64(noteKey(n)) == 0 {
			gp.m.blocked = true
			nocturneWait(noteKey(n), 0, -1)
			gp.m.blocked = false
		}
		return true
	}
	if atomic.Load64(noteKey(n)) != 0 {
		return true
	}
	deadline := nanotime() + ns
	for {
		gp.m.blocked = true
		nocturneWait(noteKey(n), 0, ns)
		gp.m.blocked = false
		if atomic.Load64(noteKey(n)) != 0 {
			return true
		}
		now := nanotime()
		if now >= deadline {
			return false
		}
		ns = deadline - now
	}
}

func notetsleep(n *note, ns int64) bool {
	gp := getg()
	if gp != gp.m.g0 && gp.m.preemptoff != "" {
		throw("notetsleep not on g0")
	}
	return notetsleep_internal(n, ns)
}

// same as runtime·notetsleep, but called on user g (not g0)
// calls only nosplit functions between entersyscallblock/exitsyscall.
func notetsleepg(n *note, ns int64) bool {
	gp := getg()
	if gp == gp.m.g0 {
		throw("notetsleepg on g0")
	}
	entersyscallblock()
	ok := notetsleep_internal(n, ns)
	exitsyscall()
	return ok
}

func beforeIdle(int64, int64) (*g, bool) {
	return nil, false
}

func checkTimeouts() {}

//go:nosplit
func semacreate(mp *m) {}

// semasleep は、自分の M の数を一つ減らし、負なら semawakeup が足すまで（期限 ns まで）眠る。眠りから期限で覚めたら -1。
//
//go:nosplit
func semasleep(ns int64) int32 {
	mp := getg().m
	for v := atomic.Xadd64(&mp.waitsema, -1); ; v = atomic.Load64(&mp.waitsema) {
		if int64(v) >= 0 {
			return 0
		}
		nocturneWait(&mp.waitsema, v, ns)
		if ns >= 0 {
			if int64(atomic.Load64(&mp.waitsema)) >= 0 {
				return 0
			}
			return -1
		}
	}
}

//go:nosplit
func semawakeup(mp *m) {
	if atomic.Xadd64(&mp.waitsema, 1) == 0 {
		nocturneWake(&mp.waitsema, 1)
	}
}
