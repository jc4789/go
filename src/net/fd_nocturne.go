// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/nocturne/core"
	"internal/poll"
	"internal/strconv"
	"io"
	"net/netip"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Nocturne の網（Nocturne の user/lib/net/include/nocturne/net.h）：socket は型のあるハンドル（udp、tcp）で、作るのは
// 網の級のハンドルの操作である。受け、送り、受け入れは待たない n_handle_call で試し、できなければ（ErrNotReady）、
// 受けられる・送れるの出来事を netpoll で待つ（internal/poll の ReadReady、WriteReady）。期限はこの待ちに効く。

// netFD は、TCP の接続か listener、または UDP の socket。
type netFD struct {
	pfd poll.FD

	// Close まで変わらない
	net          string
	udp          bool
	laddr, raddr Addr
	peer         core.Endpoint // 宛先を持つ UDP の socket の相手
}

var (
	netOnce   sync.Once
	netHandle core.Handle
	netErr    error
)

// netClass は、socket を開く網の級のハンドル（サービス network から一度受ける）。
func netClass() (core.Handle, error) {
	netOnce.Do(func() {
		netHandle, netErr = core.NetOpen()
	})
	return netHandle, netErr
}

// newFD は、socket のハンドル h の netFD。受けられると送れるを見張る。
func newFD(net string, h core.Handle, udp bool, laddr, raddr Addr) (*netFD, error) {
	fd := &netFD{net: net, udp: udp, laddr: laddr, raddr: raddr}
	if err := fd.pfd.Init(int64(h), false, core.SocketReceivable, core.SocketSendable); err != nil {
		h.Close()
		return nil, wrapSyscallError("watch", err)
	}
	return fd, nil
}

func (fd *netFD) handle() core.Handle {
	return core.Handle(fd.pfd.Sysfd)
}

func (fd *netFD) name() string {
	var ls, rs string
	if fd.laddr != nil {
		ls = fd.laddr.String()
	}
	if fd.raddr != nil {
		rs = fd.raddr.String()
	}
	return fd.net + ":" + ls + "->" + rs
}

func (fd *netFD) Close() error {
	return fd.pfd.Close()
}

func (fd *netFD) Read(b []byte) (int, error) {
	if fd.udp {
		n, _, err := fd.readFrom(b)
		return n, err
	}
	if len(b) == 0 {
		return 0, nil
	}
	n, err := fd.pfd.ReadReady(func() (int, error) {
		args := core.TCPReceiveArgs{Data: unsafe.Pointer(&b[0]), Bytes: uint64(len(b))}
		r, err := fd.handle().Do(core.TCPReceive, unsafe.Pointer(&args), unsafe.Sizeof(args))
		return int(r), err
	})
	if err == nil && n == 0 {
		// 相手が送り終えた（FIN）。
		return 0, io.EOF
	}
	return n, wrapSyscallError("read", err)
}

func (fd *netFD) Write(b []byte) (int, error) {
	if fd.udp {
		return fd.writeTo(b, fd.peer)
	}
	nn := 0
	_, err := fd.pfd.WriteReady(func() (int, error) {
		for nn < len(b) {
			args := core.TCPSendArgs{Data: unsafe.Pointer(&b[nn]), Bytes: uint64(len(b) - nn)}
			r, err := fd.handle().Do(core.TCPSend, unsafe.Pointer(&args), unsafe.Sizeof(args))
			if err != nil {
				return nn, err
			}
			nn += int(r)
		}
		return nn, nil
	})
	return nn, wrapSyscallError("write", err)
}

// readFrom は、UDP の datagram を一つ受ける。誤りの知らせ（ICMP）は偽れるので使わずに捨てる（net.h の UDP の節）。
func (fd *netFD) readFrom(b []byte) (n int, from core.Endpoint, err error) {
	var rec core.NetReceived
	_, err = fd.pfd.ReadReady(func() (int, error) {
		for {
			rec = core.NetReceived{Capacity: uint64(len(b))}
			if len(b) > 0 {
				rec.Data = unsafe.Pointer(&b[0])
			}
			list := core.NetReceiveList{List: &rec, Count: 1}
			got, err := fd.handle().Do(core.UDPReceive, unsafe.Pointer(&list), unsafe.Sizeof(list))
			if err != nil {
				return 0, err
			}
			if got == 0 {
				return 0, core.ErrNotReady
			}
			if rec.Reason == 0 && (fd.raddr == nil || sameEndpoint(rec.From, fd.peer)) {
				return 0, nil
			}
		}
	})
	if err != nil {
		return 0, core.Endpoint{}, wrapSyscallError("recvfrom", err)
	}
	return int(min(rec.Bytes, rec.Capacity)), rec.From, nil
}

// writeTo は、UDP の datagram を to へ送る。
func (fd *netFD) writeTo(b []byte, to core.Endpoint) (int, error) {
	_, err := fd.pfd.WriteReady(func() (int, error) {
		send := core.NetSend{To: to, Bytes: uint64(len(b))}
		if len(b) > 0 {
			send.Data = unsafe.Pointer(&b[0])
		}
		list := core.NetSendList{List: &send, Count: 1}
		sent, err := fd.handle().Do(core.UDPSend, unsafe.Pointer(&list), unsafe.Sizeof(list))
		if err == nil && sent == 0 {
			err = core.ErrNotReady
		}
		return 0, err
	})
	if err != nil {
		return 0, wrapSyscallError("sendto", err)
	}
	return len(b), nil
}

// closeRead：受けだけを閉じる操作は網に無い。
func (fd *netFD) closeRead() error {
	return syscall.ENOTSUP
}

// closeWrite は、送りの輪の後に FIN を送る（RFC 9293 の CLOSE）。
func (fd *netFD) closeWrite() error {
	if fd.udp {
		return syscall.ENOTSUP
	}
	_, err := fd.handle().Do(core.TCPFinish, nil, 0)
	return wrapSyscallError("shutdown", err)
}

func (fd *netFD) SetDeadline(t time.Time) error {
	return fd.pfd.SetDeadline(t)
}

func (fd *netFD) SetReadDeadline(t time.Time) error {
	return fd.pfd.SetReadDeadline(t)
}

func (fd *netFD) SetWriteDeadline(t time.Time) error {
	return fd.pfd.SetWriteDeadline(t)
}

// connect は、TCP_CONNECT が始めた握手の終わりを、ctx の期限まで待つ。立てば送れるになり、立たなければ接続が閉じる
// （N_TCP_STATUS の reason がわけ）。
func (fd *netFD) connect(ctx context.Context) (ret error) {
	if ctxDone := ctx.Done(); ctxDone != nil {
		if d, ok := ctx.Deadline(); ok {
			fd.pfd.SetWriteDeadline(d)
		}
		done := make(chan struct{})
		interrupted := make(chan error, 1)
		go func() {
			select {
			case <-ctxDone:
				fd.pfd.SetWriteDeadline(aLongTimeAgo)
				interrupted <- ctx.Err()
			case <-done:
				interrupted <- nil
			}
		}()
		defer func() {
			close(done)
			if err := <-interrupted; err != nil && ret == nil {
				ret = mapErr(err)
			}
			// dial の期限は接続の期限ではない。
			fd.pfd.SetWriteDeadline(noDeadline)
		}()
	}
	_, err := fd.pfd.WriteReady(func() (int, error) {
		var status core.TCPStatusInfo
		if _, err := fd.handle().Do(core.TCPStatus, unsafe.Pointer(&status), unsafe.Sizeof(status)); err != nil {
			return 0, err
		}
		switch {
		case status.State == core.TCPClosed:
			return 0, netReason(status.Reason)
		case status.State < tcpEstablished:
			return 0, core.ErrNotReady
		}
		return 0, nil
	})
	if err == poll.ErrDeadlineExceeded {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return mapErr(ctxErr)
		}
	}
	return wrapSyscallError("connect", err)
}

// N_TCP_ESTABLISHED（enum n_net_tcp_state）。それより前は握手の途中。
const tcpEstablished = 3

// accept は、listener の次の接続を取る。
func (fd *netFD) accept() (*netFD, error) {
	var remote core.Endpoint
	h, err := fd.pfd.Accept(func() (int64, error) {
		r, err := fd.handle().Do(core.TCPAccept, unsafe.Pointer(&remote), unsafe.Sizeof(remote))
		return int64(r), err
	})
	if err != nil {
		return nil, wrapSyscallError("accept", err)
	}
	local, _, err := endpoints(core.Handle(h))
	if err != nil {
		core.Handle(h).Close()
		return nil, err
	}
	return newFD(fd.net, core.Handle(h), false, tcpAddrOf(local), tcpAddrOf(remote))
}

func (fd *netFD) closeListener() error {
	return fd.Close()
}

// dup：socket は os.File の読める物ではない。
func (fd *netFD) dup() (*os.File, error) {
	return nil, syscall.ENOTSUP
}

// netReason は、網の詳しい理由（enum n_net_reason）の誤り。
type netReason uint64

func (r netReason) Error() string {
	switch r {
	case 0:
		return "connection closed"
	case core.NetUnreachable:
		return "network is unreachable"
	case core.NetRefused:
		return "connection refused"
	case core.NetReset:
		return "connection reset by peer"
	case core.NetAddressInUse:
		return "address already in use"
	case core.NetNoTransport:
		return "protocol not available"
	case core.NetProhibited:
		return "administratively prohibited"
	case core.NetTimedOut:
		return "connection timed out"
	case core.NetParameter:
		return "parameter problem"
	case core.NetTooBig:
		return "message too long"
	case core.NetGone:
		return "network adapter removed"
	}
	return "network reason " + strconv.Itoa(int(r))
}

func (r netReason) Timeout() bool   { return r == core.NetTimedOut }
func (r netReason) Temporary() bool { return r == core.NetTimedOut }

// ---- 住所 ----

func netIP(ip IP, zone string) (core.IP, bool) {
	var n core.IP
	if ip4 := ip.To4(); ip4 != nil {
		n.Family = core.NetIPv4
		copy(n.Bytes[:], ip4)
		return n, true
	}
	if len(ip) != IPv6len {
		return n, false
	}
	n.Family = core.NetIPv6
	copy(n.Bytes[:], ip)
	if zone != "" {
		n.Zone = uint64(zoneCache.index(zone))
	}
	return n, true
}

func ipOf(n core.IP) (IP, string) {
	switch n.Family {
	case core.NetIPv4:
		return IPv4(n.Bytes[0], n.Bytes[1], n.Bytes[2], n.Bytes[3]), ""
	case core.NetIPv6:
		ip := make(IP, IPv6len)
		copy(ip, n.Bytes[:])
		zone := ""
		if n.Zone != 0 {
			zone = zoneCache.name(int(n.Zone))
		}
		return ip, zone
	}
	return nil, ""
}

func addrOf(n core.IP) netip.Addr {
	switch n.Family {
	case core.NetIPv4:
		return netip.AddrFrom4([4]byte(n.Bytes[:4]))
	case core.NetIPv6:
		a := netip.AddrFrom16(n.Bytes)
		if n.Zone != 0 {
			a = a.WithZone(zoneCache.name(int(n.Zone)))
		}
		return a
	}
	return netip.Addr{}
}

func tcpAddrOf(e core.Endpoint) *TCPAddr {
	ip, zone := ipOf(e.IP)
	return &TCPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func udpAddrOf(e core.Endpoint) *UDPAddr {
	ip, zone := ipOf(e.IP)
	return &UDPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func sameEndpoint(a, b core.Endpoint) bool {
	return a.IP == b.IP && a.Port == b.Port
}

func errAddress(ip IP) error {
	return &AddrError{Err: "unsupported address", Addr: ip.String()}
}

// bindEndpoint は、手元の端の住所。どの住所でもない住所は、"tcp" と "udp" では両方の family の全部の住所
// （N_NET_ANY）、"4" と "6" の網ではその family の全部の住所。
func bindEndpoint(network string, ip IP, zone string, port int) (core.Endpoint, error) {
	e := core.Endpoint{Port: uint64(port)}
	if len(ip) == 0 || ip.IsUnspecified() {
		switch network[len(network)-1] {
		case '4':
			e.IP.Family = core.NetIPv4
		case '6':
			e.IP.Family = core.NetIPv6
		default:
			e.IP.Family = core.NetAny
		}
		return e, nil
	}
	n, ok := netIP(ip, zone)
	if !ok {
		return e, errAddress(ip)
	}
	e.IP = n
	return e, nil
}

// remoteEndpoint は、相手の端の住所。どの住所でもない住所は、この機械（loopback）。
func remoteEndpoint(ip IP, zone string, port int) (core.Endpoint, error) {
	if len(ip) == 0 || ip.IsUnspecified() {
		if ip.To4() == nil && len(ip) == IPv6len {
			ip = IPv6loopback
		} else {
			ip = IPv4(127, 0, 0, 1)
		}
	}
	n, ok := netIP(ip, zone)
	if !ok {
		return core.Endpoint{}, errAddress(ip)
	}
	return core.Endpoint{IP: n, Port: uint64(port)}, nil
}

// endpoints は、socket h の手元と相手の端（N_SOCKET_ENDPOINTS）。
func endpoints(h core.Handle) (local, remote core.Endpoint, err error) {
	args := core.Endpoints{Local: &local, Remote: &remote}
	if _, err := h.Do(core.SocketEndpoints, unsafe.Pointer(&args), unsafe.Sizeof(args)); err != nil {
		return local, remote, wrapSyscallError("getsockname", err)
	}
	return local, remote, nil
}

// wrapSyscallError は、OS の失敗を os.SyscallError に包む。
func wrapSyscallError(name string, err error) error {
	if _, ok := err.(core.Error); ok {
		err = os.NewSyscallError(name, err)
	}
	return err
}

// isConnError は、受け入れの前に相手が断った接続の失敗か。
func isConnError(err error) bool {
	r, ok := err.(netReason)
	return ok && r == core.NetReset
}
