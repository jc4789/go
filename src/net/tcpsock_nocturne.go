// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"io"
	"os"
	"internal/nocturne/core"
	"syscall"
)

func (c *TCPConn) readFrom(r io.Reader) (int64, error) {
	return genericReadFrom(c, r)
}

func (c *TCPConn) writeTo(w io.Writer) (int64, error) {
	return genericWriteTo(c, w)
}

func (sd *sysDialer) dialTCP(ctx context.Context, laddr, raddr *TCPAddr) (*TCPConn, error) {
	if h := sd.testHookDialTCP; h != nil {
		return h(ctx, sd.network, laddr, raddr)
	}
	if h := testHookDialTCP; h != nil {
		return h(ctx, sd.network, laddr, raddr)
	}
	return sd.doDialTCP(ctx, laddr, raddr)
}

// doDialTCP は <SYN> を出し（core.TcpConnect）、握手の終わりを ctx の期限まで待つ。laddr があればその手元の端から繋ぐ。
func (sd *sysDialer) doDialTCP(ctx context.Context, laddr, raddr *TCPAddr) (*TCPConn, error) {
	switch sd.network {
	case "tcp", "tcp4", "tcp6":
	default:
		return nil, UnknownNetworkError(sd.network)
	}
	if raddr == nil {
		return nil, errMissingAddress
	}
	to, err := remoteEndpoint(raddr.IP, raddr.Zone, raddr.Port)
	if err != nil {
		return nil, err
	}
	var from *core.NetEndpoint
	if laddr != nil {
		// どの住所でもない手元の住所は、システムが宛先へ送る元を選ぶ
		e, err := bindEndpoint(sd.network, laddr.IP, laddr.Zone, laddr.Port)
		if err != nil {
			return nil, err
		}
		from = &e
	}
	if err := ctx.Err(); err != nil {
		return nil, mapErr(err)
	}
	tcp, err := core.TcpConnect(&to, from)
	if err != nil {
		return nil, os.NewSyscallError("connect", err)
	}
	fd := newFD(sd.network, int(tcp), false, nil, nil)
	if err := fd.connect(ctx); err != nil {
		fd.Close()
		return nil, err
	}
	var local, remote core.NetEndpoint
	if err := core.NetEndpoints(core.Handle(tcp), &local, &remote); err != nil {
		fd.Close()
		return nil, wrapSyscallError("getsockname", err)
	}
	fd.laddr, fd.raddr = tcpAddrOf(local), tcpAddrOf(remote)
	return newTCPConn(fd, sd.Dialer.KeepAlive, sd.Dialer.KeepAliveConfig, testPreHookSetKeepAlive, testHookSetKeepAlive), nil
}

func (ln *TCPListener) ok() bool { return ln != nil && ln.fd != nil }

func (ln *TCPListener) accept() (*TCPConn, error) {
	fd, err := ln.fd.accept()
	if err != nil {
		return nil, err
	}
	return newTCPConn(fd, ln.lc.KeepAlive, ln.lc.KeepAliveConfig, testPreHookSetKeepAlive, testHookSetKeepAlive), nil
}

func (ln *TCPListener) close() error {
	return ln.fd.closeListener()
}

// file は無い：listener は os.File の読める handle ではない。
func (ln *TCPListener) file() (*os.File, error) {
	return nil, syscall.ENOTSUP
}

// listenTCP はカーネルの受動の open（RFC 9293、core.TcpListen）。"tcp" のどの住所でもない住所は両方の族で受ける。
func (sl *sysListener) listenTCP(ctx context.Context, laddr *TCPAddr) (*TCPListener, error) {
	switch sl.network {
	case "tcp", "tcp4", "tcp6":
	default:
		return nil, UnknownNetworkError(sl.network)
	}
	if laddr == nil {
		laddr = &TCPAddr{}
	}
	at, err := bindEndpoint(sl.network, laddr.IP, laddr.Zone, laddr.Port)
	if err != nil {
		return nil, err
	}
	tcp, err := core.TcpListen(&at, uint32(maxListenerBacklog()))
	if err != nil {
		return nil, os.NewSyscallError("listen", err)
	}
	id := int(tcp)
	local, err := localEndpoint(id)
	if err != nil {
		core.HandleClose(core.Handle(tcp))
		return nil, err
	}
	fd := newFD(sl.network, id, false, tcpAddrOf(local), nil)
	return &TCPListener{fd: fd, lc: sl.ListenConfig}, nil
}
