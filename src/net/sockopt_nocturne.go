// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package net

import (
	"internal/nocturne/core"
	"syscall"
	"time"
)

// TCP の選びは接続か listener の core.TcpOptions（Nagle、keep-alive、輪の大きさ）。listener の選びは受けた接続の初めの
// 値。linger と、multicast の送りの adapter と loopback の選びは系に無い。

// maxListenerBacklog は 0：Accept を待つ接続の数はシステムの既定。
func maxListenerBacklog() int { return 0 }

func concurrentThreadsLimit() int { return 500 }

// changeTCPOptions は socket の今の TCP の選びを読んで change を当て、置き直す。
func changeTCPOptions(fd *netFD, change func(*core.TcpOptions)) error {
	if fd.udp {
		return syscall.ENOTSUP
	}
	var err error
	if e := fd.pfd.RawControl(func(uintptr) {
		var o core.TcpOptions
		if err = core.TcpConfigure(core.Tcp(fd.id), nil, &o); err != nil {
			return
		}
		// 置く時の輪の大きさの 0 は変えない
		o.SendBytes, o.ReceiveBytes = 0, 0
		change(&o)
		err = core.TcpConfigure(core.Tcp(fd.id), &o, nil)
	}); e != nil {
		return e
	}
	return wrapSyscallError("setsockopt", err)
}

func onOff(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

func setNoDelay(fd *netFD, noDelay bool) error {
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.NoDelay = onOff(noDelay) })
}

func setReadBuffer(fd *netFD, bytes int) error {
	if bytes <= 0 {
		return syscall.EINVAL
	}
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.ReceiveBytes = uint64(bytes) })
}

func setWriteBuffer(fd *netFD, bytes int) error {
	if bytes <= 0 {
		return syscall.EINVAL
	}
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.SendBytes = uint64(bytes) })
}

func setLinger(fd *netFD, sec int) error { return syscall.ENOTSUP }

func setKeepAlive(fd *netFD, keepalive bool) error {
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.KeepaliveOn = onOff(keepalive) })
}

// keep-alive の時間は ns のまま渡す（RFC 9293 の 3.8.4）。0 は Go の既定、負は変えない。

func setKeepAliveIdle(fd *netFD, d time.Duration) error {
	if d == 0 {
		d = defaultTCPKeepAliveIdle
	} else if d < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.KeepaliveIdle = uint64(d) })
}

func setKeepAliveInterval(fd *netFD, d time.Duration) error {
	if d == 0 {
		d = defaultTCPKeepAliveInterval
	} else if d < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.KeepaliveInterval = uint64(d) })
}

func setKeepAliveCount(fd *netFD, n int) error {
	if n == 0 {
		n = defaultTCPKeepAliveCount
	} else if n < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *core.TcpOptions) { o.KeepaliveProbes = uint32(n) })
}

func setIPv4MulticastInterface(fd *netFD, ifi *Interface) error { return syscall.ENOTSUP }
func setIPv4MulticastLoopback(fd *netFD, v bool) error          { return syscall.ENOTSUP }

func setIPv6MulticastInterface(fd *netFD, ifi *Interface) error { return syscall.ENOTSUP }
func setIPv6MulticastLoopback(fd *netFD, v bool) error          { return syscall.ENOTSUP }

func joinIPv4Group(fd *netFD, ifi *Interface, ip IP) error {
	return udpJoin(fd, ifi, ip, "")
}

func joinIPv6Group(fd *netFD, ifi *Interface, ip IP) error {
	return udpJoin(fd, ifi, ip, "")
}

// udpJoin は UDP の socket で群に入る（IPv4 は IGMPv3、IPv6 は MLDv2）。adapter は ifi か、無ければ zone の adapter。
// 群の族が socket の手元の族と違えばシステムが断る。
func udpJoin(fd *netFD, ifi *Interface, ip IP, zone string) error {
	if !fd.udp {
		return syscall.ENOTSUP
	}
	group, ok := netIP(ip, zone)
	if !ok {
		return errAddress(ip)
	}
	adapter := uint32(0)
	if ifi != nil {
		adapter = uint32(ifi.Index)
	}
	var err error
	if e := fd.pfd.RawControl(func(uintptr) { err = core.UdpJoin(core.Udp(fd.id), &group, adapter, true) }); e != nil {
		return e
	}
	return wrapSyscallError("setsockopt", err)
}
