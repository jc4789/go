// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package time

import (
	"errors"
	"internal/nocturne/core"
	"sync"
	"syscall"
)

// 時間帯のデータのファイルを読む口（zoneinfo_read.go）。読みは位置を指定した io_ring の提出で、共有の位置は OS に無いので、
// 順に読む read の位置はここが持つ。

// for testing: whatever interrupts a sleep
func interrupt() {
}

var (
	readPosLock sync.Mutex
	readPos     map[uintptr]int64
)

func open(name string) (uintptr, error) {
	h, err := syscall.Open(name, core.StoreAccessRead|core.AccessQuery, nil)
	if err != nil {
		return 0, err
	}
	return uintptr(h), nil
}

func read(fd uintptr, buf []byte) (int, error) {
	readPosLock.Lock()
	off := readPos[fd]
	readPosLock.Unlock()
	n, err := readAt(fd, buf, off)
	if n > 0 {
		readPosLock.Lock()
		if readPos == nil {
			readPos = make(map[uintptr]int64)
		}
		readPos[fd] = off + int64(n)
		readPosLock.Unlock()
	}
	return n, err
}

func readAt(fd uintptr, buf []byte, off int64) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	addr, bytes := core.Bytes(buf)
	n, _, err := core.Submit(core.Handle(fd), core.StoreRead, [4]uint64{uint64(off), addr, bytes, 0}, buf)
	return int(n), err
}

func closefd(fd uintptr) {
	readPosLock.Lock()
	delete(readPos, fd)
	readPosLock.Unlock()
	core.Handle(fd).Close()
}

func preadn(fd uintptr, buf []byte, off int) error {
	pos := int64(off)
	if off < 0 {
		info, _, err := core.Handle(fd).Info()
		if err != nil {
			return err
		}
		pos = int64(info.Size) + int64(off)
		if pos < 0 {
			return errors.New("short read")
		}
	}
	for len(buf) > 0 {
		m, err := readAt(fd, buf, pos)
		if m == 0 {
			if err == nil {
				return errors.New("short read")
			}
			return err
		}
		buf = buf[m:]
		pos += int64(m)
	}
	return nil
}
