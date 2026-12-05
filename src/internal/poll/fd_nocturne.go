// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package poll

import (
	"internal/nocturne/core"
	"io"
	"sync"
	"syscall"
)

// FD は、Nocturne のハンドルの使い手を並べる。読み書きは二つの形のどちらかで行う（Nocturne の
// docs/nocturne-native-abi.md の §3、§6）。
//
//   - ストアのファイルとノード（isFile）：位置を指定した io_ring の提出で、完了を待つ（runtime_submit）。共有の位置は
//     OS に無いので、Read、Write、Seek の位置はこの FD が持つ。
//   - そのほかの型（socket、チャンネル）：待たない型の操作を試し、ErrNotReady なら、受けられる（readEvents）か送れる
//     （writeEvents）の出来事を netpoll で待つ。期限はこの待ちに効く。
type FD struct {
	// Lock sysfd and serialize access to Read and Write methods.
	fdmu fdMutex

	// The handle.
	Sysfd int64

	// I/O poller.
	pd pollDesc

	// Submissions of Read and Write (serialized by fdmu).
	rop, wop core.Operation

	// Position of Read, Write and Seek on a file.
	posMu sync.Mutex
	pos   int64

	// Semaphore signaled when the handle is closed.
	csema uint32

	// Whether this is a store file or node rather than a connection.
	isFile bool

	// Append makes Write add at the end of a file.
	Append bool

	// Whether a zero byte read indicates EOF.
	ZeroReadIsEOF bool
}

// runtime_pollWatch は、ハンドル h の型の出来事 read と write を、ctx の受けられる・送れるとして見張る。
func runtime_pollWatch(ctx uintptr, h int64, read, write uint64) int64

// runtime_pollKey は、ctx の受けられるを起こす完了の待ち行列と key（その完了を置く口に渡す）。
func runtime_pollKey(ctx uintptr) (cq int64, key uint64)

func errnoErr(e syscall.Errno) error {
	return e
}

// Init は、ハンドル h を FD にする。file はストアのファイルかノードで、そうでなければ、受けられるの出来事 read と送れるの
// 出来事 write を見張る。h が 0 なら、ハンドルを持たず、Key の完了だけで起きる FD（名前引きの仕事など）。
func (fd *FD) Init(h int64, file bool, read, write uint64) error {
	fd.Sysfd, fd.isFile = h, file
	if file {
		return nil
	}
	if err := fd.pd.init(fd); err != nil {
		return err
	}
	if h == 0 {
		return nil
	}
	if r := runtime_pollWatch(fd.pd.runtimeCtx, h, read, write); r < 0 {
		fd.pd.close()
		return core.Error(-r)
	}
	return nil
}

// Key は、fd の受けられるを起こす完了の待ち行列と key。名前引きのように、待ち行列と key を受けて完了を置く口に渡す。
func (fd *FD) Key() (cq int64, key uint64) {
	return runtime_pollKey(fd.pd.runtimeCtx)
}

func (fd *FD) destroy() error {
	var err error
	if fd.Sysfd != 0 {
		err = core.Handle(fd.Sysfd).Close()
	}
	fd.pd.close()
	fd.Sysfd = 0
	runtime_Semrelease(&fd.csema)
	return err
}

// Close closes the FD. The underlying handle is closed by the
// destroy method when there are no remaining references.
func (fd *FD) Close() error {
	if !fd.fdmu.increfAndClose() {
		return errClosing(fd.isFile)
	}
	// Unblock any I/O.  Once it all unblocks and returns,
	// so that it cannot be referring to fd.Sysfd anymore,
	// the final decref will close fd.Sysfd.
	fd.pd.evict()
	err := fd.decref()
	if fd.isFile {
		return err
	}
	// Wait until the descriptor is closed.
	runtime_Semacquire(&fd.csema)
	return err
}

// submit は、ファイルの操作 code を args で出し、完了を待つ。buf はカーネルが完了まで使う記憶。
func (fd *FD) submit(o *core.Operation, code uint64, args [4]uint64, buf []byte) (int64, uint64, error) {
	return o.Submit(core.Handle(fd.Sysfd), code, args, buf)
}

// Submit は、ファイルとノードの型の io_ring の操作 code を args で出し、完了の result と info を返す。buf は、args が指す
// 記憶（カーネルが完了まで読み書きする）。
func (fd *FD) Submit(code uint64, args [4]uint64, buf []byte) (int64, uint64, error) {
	if err := fd.incref(); err != nil {
		return 0, 0, err
	}
	defer fd.decref()
	return fd.submit(new(core.Operation), code, args, buf)
}

func bufArgs(p []byte, off int64, code uint64) [4]uint64 {
	addr, n := core.Bytes(p)
	if code == core.StoreAppend {
		return [4]uint64{addr, n, 0, 0}
	}
	return [4]uint64{uint64(off), addr, n, 0}
}

// Read implements io.Reader.
func (fd *FD) Read(p []byte) (int, error) {
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	if len(p) == 0 {
		return 0, nil
	}
	fd.posMu.Lock()
	defer fd.posMu.Unlock()
	n, _, err := fd.submit(&fd.rop, core.StoreRead, bufArgs(p, fd.pos, core.StoreRead), p)
	fd.pos += n
	return int(n), fd.eofError(int(n), err)
}

// Pread wraps the store read at offset off.
func (fd *FD) Pread(p []byte, off int64) (int, error) {
	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	if len(p) == 0 {
		return 0, nil
	}
	n, _, err := fd.submit(new(core.Operation), core.StoreRead, bufArgs(p, off, core.StoreRead), p)
	return int(n), fd.eofError(int(n), err)
}

// Write implements io.Writer.
func (fd *FD) Write(p []byte) (int, error) {
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	fd.posMu.Lock()
	defer fd.posMu.Unlock()
	if fd.Append {
		at, _, err := fd.submit(&fd.wop, core.StoreAppend, bufArgs(p, 0, core.StoreAppend), p)
		if err != nil {
			return 0, err
		}
		fd.pos = at + int64(len(p))
		return len(p), nil
	}
	if _, _, err := fd.submit(&fd.wop, core.StoreWrite, bufArgs(p, fd.pos, core.StoreWrite), p); err != nil {
		return 0, err
	}
	fd.pos += int64(len(p))
	return len(p), nil
}

// Pwrite wraps the store write at offset off.
func (fd *FD) Pwrite(p []byte, off int64) (int, error) {
	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	if _, _, err := fd.submit(new(core.Operation), core.StoreWrite, bufArgs(p, off, core.StoreWrite), p); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Seek moves the position of Read and Write. size gives the length of
// the file for io.SeekEnd.
func (fd *FD) Seek(offset int64, whence int, size func() (int64, error)) (int64, error) {
	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	fd.posMu.Lock()
	defer fd.posMu.Unlock()
	var base int64
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		base = fd.pos
	case io.SeekEnd:
		s, err := size()
		if err != nil {
			return 0, err
		}
		base = s
	default:
		return 0, syscall.EINVAL
	}
	pos := base + offset
	if pos < 0 || offset > 0 && pos < base {
		return 0, syscall.EINVAL
	}
	fd.pos = pos
	return pos, nil
}

// ReadReady runs the non-blocking read fn, waiting for the handle to
// become receivable while fn reports ErrNotReady.
func (fd *FD) ReadReady(fn func() (int, error)) (int, error) {
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	return fd.ready('r', fn)
}

// WriteReady runs the non-blocking write fn, waiting for the handle to
// become sendable while fn reports ErrNotReady.
func (fd *FD) WriteReady(fn func() (int, error)) (int, error) {
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	return fd.ready('w', fn)
}

// Accept runs the non-blocking accept fn, waiting for a connection.
func (fd *FD) Accept(fn func() (int64, error)) (int64, error) {
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	h, err := fd.ready('r', func() (int, error) {
		h, err := fn()
		return int(h), err
	})
	return int64(h), err
}

func (fd *FD) ready(mode int, fn func() (int, error)) (int, error) {
	if err := fd.pd.prepare(mode, fd.isFile); err != nil {
		return 0, err
	}
	for {
		n, err := fn()
		if err != core.ErrNotReady {
			return n, err
		}
		if err := fd.pd.wait(mode, fd.isFile); err != nil {
			return 0, err
		}
	}
}

func (fd *FD) eofError(n int, err error) error {
	if n == 0 && err == nil && fd.ZeroReadIsEOF {
		return io.EOF
	}
	return err
}

// RawControl invokes the user-defined function f for a non-IO operation.
func (fd *FD) RawControl(f func(uintptr)) error {
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	f(uintptr(fd.Sysfd))
	return nil
}

// RawRead invokes the user-defined function f for a read operation.
func (fd *FD) RawRead(f func(uintptr) bool) error {
	if err := fd.readLock(); err != nil {
		return err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return err
	}
	for {
		if f(uintptr(fd.Sysfd)) {
			return nil
		}
		if err := fd.pd.waitRead(fd.isFile); err != nil {
			return err
		}
	}
}

// RawWrite invokes the user-defined function f for a write operation.
func (fd *FD) RawWrite(f func(uintptr) bool) error {
	if err := fd.writeLock(); err != nil {
		return err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return err
	}
	for {
		if f(uintptr(fd.Sysfd)) {
			return nil
		}
		if err := fd.pd.waitWrite(fd.isFile); err != nil {
			return err
		}
	}
}

// DupCloseOnExec は、ハンドル fd と同じ物を同じ権利で指す新しいハンドル。ハンドルは、起動で名指した物だけが子へ渡る。
func DupCloseOnExec(fd int) (int, string, error) {
	h := core.Handle(fd)
	access, err := h.Access()
	if err != nil {
		return -1, "query", err
	}
	dup, err := h.Duplicate(access)
	if err != nil {
		return -1, "duplicate", err
	}
	return int(dup), "", nil
}
