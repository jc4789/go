// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/nocturne/core"
	"io"
	"os"
	"syscall"
	"unsafe"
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

// doDialTCP は <SYN> を出し（網の級の N_NET_TCP_CONNECT）、握手の終わりを ctx の期限まで待つ。laddr があればその手元の端から繋ぐ。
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
	args := core.TCPConnectArgs{Remote: to}
	if laddr != nil {
		// どの住所でもない手元の住所は、網の核が宛先へ送る元を選ぶ。
		if args.Local, err = bindEndpoint(sd.network, laddr.IP, laddr.Zone, laddr.Port); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, mapErr(err)
	}
	net, err := netClass()
	if err != nil {
		return nil, os.NewSyscallError("socket", err)
	}
	h, err := net.Do(core.NetTCPConnect, unsafe.Pointer(&args), unsafe.Sizeof(args))
	if err != nil {
		return nil, os.NewSyscallError("connect", err)
	}
	fd, err := newFD(sd.network, core.Handle(h), false, nil, nil)
	if err != nil {
		return nil, err
	}
	if err := fd.connect(ctx); err != nil {
		fd.Close()
		return nil, err
	}
	local, remote, err := endpoints(fd.handle())
	if err != nil {
		fd.Close()
		return nil, err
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

// listenTCP は網の核の受動の open（RFC 9293、網の級の N_NET_TCP_LISTEN）。"tcp" のどの住所でもない住所は両方の族で受ける。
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
	net, err := netClass()
	if err != nil {
		return nil, os.NewSyscallError("socket", err)
	}
	args := core.TCPListenArgs{Local: at, Backlog: uint64(maxListenerBacklog())}
	h, err := net.Do(core.NetTCPListen, unsafe.Pointer(&args), unsafe.Sizeof(args))
	if err != nil {
		return nil, os.NewSyscallError("listen", err)
	}
	local, _, err := endpoints(core.Handle(h))
	if err != nil {
		core.Handle(h).Close()
		return nil, err
	}
	fd, err := newFD(sl.network, core.Handle(h), false, tcpAddrOf(local), nil)
	if err != nil {
		return nil, err
	}
	return &TCPListener{fd: fd, lc: sl.ListenConfig}, nil
}
