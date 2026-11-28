// Copyright 2011 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package time

import (
	"errors"
	"internal/nocturne/core"
	"sync"
	"syscall"
)

// for testing: whatever interrupts a sleep
func interrupt() {
}

// Nocturne documents are read at offsets; read keeps each open document's
// position for the sequential readers in this package.
var (
	readPosLock sync.Mutex
	readPos     map[uintptr]int64
)

func open(name string) (uintptr, error) {
	full, err := syscall.FullPath(name)
	if err != nil {
		return 0, err
	}
	h, err := core.DocumentOpen(full, core.DocumentAccessRead)
	if err != nil {
		return 0, err
	}
	return uintptr(h), nil
}

func read(fd uintptr, buf []byte) (int, error) {
	readPosLock.Lock()
	off := readPos[fd]
	readPosLock.Unlock()
	m, err := core.DocumentReadAt(core.Document(fd), uint64(off), buf)
	n := int(m)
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

func closefd(fd uintptr) {
	readPosLock.Lock()
	delete(readPos, fd)
	readPosLock.Unlock()
	core.HandleClose(core.Handle(fd))
}

func preadn(fd uintptr, buf []byte, off int) error {
	pos := int64(off)
	if off < 0 {
		size, err := core.DocumentSize(core.Document(fd))
		if err != nil {
			return err
		}
		pos = int64(size) + int64(off)
		if pos < 0 {
			return errors.New("short read")
		}
	}
	for len(buf) > 0 {
		m, err := core.DocumentReadAt(core.Document(fd), uint64(pos), buf)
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
