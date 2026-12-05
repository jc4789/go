// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"os"
	"syscall"
)

// Nocturne has no Unix domain sockets; processes talk over channels.

func (c *UnixConn) readFrom(b []byte) (int, *UnixAddr, error) {
	return 0, nil, syscall.ENOTSUP
}

func (c *UnixConn) readMsg(b, oob []byte) (n, oobn, flags int, addr *UnixAddr, err error) {
	return 0, 0, 0, nil, syscall.ENOTSUP
}

func (c *UnixConn) writeTo(b []byte, addr *UnixAddr) (int, error) {
	return 0, syscall.ENOTSUP
}

func (c *UnixConn) writeMsg(b, oob []byte, addr *UnixAddr) (n, oobn int, err error) {
	return 0, 0, syscall.ENOTSUP
}

func (sd *sysDialer) dialUnix(ctx context.Context, laddr, raddr *UnixAddr) (*UnixConn, error) {
	return nil, syscall.ENOTSUP
}

func (ln *UnixListener) accept() (*UnixConn, error) {
	return nil, syscall.ENOTSUP
}

func (ln *UnixListener) close() error {
	return syscall.ENOTSUP
}

func (ln *UnixListener) file() (*os.File, error) {
	return nil, syscall.ENOTSUP
}

func (sl *sysListener) listenUnix(ctx context.Context, laddr *UnixAddr) (*UnixListener, error) {
	return nil, syscall.ENOTSUP
}

func (sl *sysListener) listenUnixgram(ctx context.Context, laddr *UnixAddr) (*UnixConn, error) {
	return nil, syscall.ENOTSUP
}

// IP-level sockets are not available either.

func (c *IPConn) readFrom(b []byte) (int, *IPAddr, error) {
	return 0, nil, syscall.ENOTSUP
}

func (c *IPConn) readMsg(b, oob []byte) (n, oobn, flags int, addr *IPAddr, err error) {
	return 0, 0, 0, nil, syscall.ENOTSUP
}

func (c *IPConn) writeTo(b []byte, addr *IPAddr) (int, error) {
	return 0, syscall.ENOTSUP
}

func (c *IPConn) writeMsg(b, oob []byte, addr *IPAddr) (n, oobn int, err error) {
	return 0, 0, syscall.ENOTSUP
}

func (sd *sysDialer) dialIP(ctx context.Context, laddr, raddr *IPAddr) (*IPConn, error) {
	return nil, syscall.ENOTSUP
}

func (sl *sysListener) listenIP(ctx context.Context, laddr *IPAddr) (*IPConn, error) {
	return nil, syscall.ENOTSUP
}

// Files cannot become connections: connections are not handles.

func fileConn(f *os.File) (Conn, error)             { return nil, syscall.ENOTSUP }
func fileListener(f *os.File) (Listener, error)     { return nil, syscall.ENOTSUP }
func filePacketConn(f *os.File) (PacketConn, error) { return nil, syscall.ENOTSUP }
