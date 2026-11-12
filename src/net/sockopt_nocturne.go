// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"syscall"
	"time"
)

// TCP の選びは接続か listener の TCPOptions（Nagle、keep-alive、輪の大きさ）。listener の選びは受けた接続の初めの
// 値。linger と IPv4 の multicast は系に無い。

// maxListenerBacklog は 0：Accept を待つ接続の数はシステムの既定。
func maxListenerBacklog() int { return 0 }

func concurrentThreadsLimit() int { return 500 }

// changeTCPOptions は socket の今の TCP の選びを読んで change を当て、置き直す。
func changeTCPOptions(fd *netFD, change func(*syscall.TCPOptions)) error {
	if fd.udp {
		return syscall.ENOTSUP
	}
	var err error
	if e := fd.pfd.RawControl(func(uintptr) {
		var o syscall.TCPOptions
		if o, err = syscall.TCPGetOptions(fd.id); err != nil {
			return
		}
		// 置く時の輪の大きさの 0 は変えない
		o.SendBytes, o.ReceiveBytes = 0, 0
		change(&o)
		err = syscall.TCPSetOptions(fd.id, &o)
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
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.NoDelay = onOff(noDelay) })
}

func setReadBuffer(fd *netFD, bytes int) error {
	if bytes <= 0 {
		return syscall.EINVAL
	}
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.ReceiveBytes = uint64(bytes) })
}

func setWriteBuffer(fd *netFD, bytes int) error {
	if bytes <= 0 {
		return syscall.EINVAL
	}
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.SendBytes = uint64(bytes) })
}

func setLinger(fd *netFD, sec int) error { return syscall.ENOTSUP }

func setKeepAlive(fd *netFD, keepalive bool) error {
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.KeepaliveOn = onOff(keepalive) })
}

// keep-alive の時間は ns のまま渡す（RFC 9293 の 3.8.4）。0 は Go の既定、負は変えない。

func setKeepAliveIdle(fd *netFD, d time.Duration) error {
	if d == 0 {
		d = defaultTCPKeepAliveIdle
	} else if d < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.KeepaliveIdle = uint64(d) })
}

func setKeepAliveInterval(fd *netFD, d time.Duration) error {
	if d == 0 {
		d = defaultTCPKeepAliveInterval
	} else if d < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.KeepaliveInterval = uint64(d) })
}

func setKeepAliveCount(fd *netFD, n int) error {
	if n == 0 {
		n = defaultTCPKeepAliveCount
	} else if n < 0 {
		return nil
	}
	return changeTCPOptions(fd, func(o *syscall.TCPOptions) { o.KeepaliveProbes = uint32(n) })
}

func setIPv4MulticastInterface(fd *netFD, ifi *Interface) error { return syscall.ENOTSUP }
func setIPv4MulticastLoopback(fd *netFD, v bool) error          { return syscall.ENOTSUP }
func joinIPv4Group(fd *netFD, ifi *Interface, ip IP) error      { return syscall.ENOTSUP }
func setIPv6MulticastInterface(fd *netFD, ifi *Interface) error { return syscall.ENOTSUP }
func setIPv6MulticastLoopback(fd *netFD, v bool) error          { return syscall.ENOTSUP }

func joinIPv6Group(fd *netFD, ifi *Interface, ip IP) error {
	return udpJoin(fd, ifi, ip, "")
}

// udpJoin は UDP の socket で IPv6 の群に入る（MLDv2）。adapter は ifi か、無ければ zone の adapter。
func udpJoin(fd *netFD, ifi *Interface, ip IP, zone string) error {
	if !fd.udp {
		return syscall.ENOTSUP
	}
	group, ok := netIP(ip, zone)
	if !ok || group.Family != syscall.NET_IPV6 {
		return errAddress(ip)
	}
	adapter := uint32(0)
	if ifi != nil {
		adapter = uint32(ifi.Index)
	}
	var err error
	if e := fd.pfd.RawControl(func(uintptr) { err = syscall.UDPJoin(fd.id, &group, adapter, true) }); e != nil {
		return e
	}
	return wrapSyscallError("setsockopt", err)
}
