// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/poll"
	"internal/strconv"
	"io"
	"net/netip"
	"os"
	"sync/atomic"
	"syscall"
	"time"
)

// netFD は Nocturne の TCP の接続か listener、または UDP の socket：Close が手放す handle（KIND_TCP、KIND_UDP）。
// システムの呼出しは待たない（ERR_NOT_READY）。待つ Read、Write、Accept は自分の事象の列で、handle の事象、
// changed の変わり（Close と期限の変更が起こす）、期限のどれかを待つ。
type netFD struct {
	pfd poll.FD

	// Close まで変わらない
	net          string
	id           int
	udp          bool
	laddr, raddr Addr
	peer         syscall.NetEndpoint // 宛先を持つ UDP の socket の相手

	closing              atomic.Bool
	changed              uint32       // Close と期限の変更が増やして起こす語
	rdeadline, wdeadline atomic.Int64 // UnixNano。0 は無し

	// 読む側（Read、Accept）と書く側（Write、connect）の事象の列。最初の待ちで作る。それぞれ pfd の読む錠と
	// 書く錠の中でだけ使う。
	rq, wq waitQueue
}

type waitQueue struct {
	id   int
	made bool
}

// 事象の列の token。
const (
	tokenSocket  = 1
	tokenChanged = 2
)

func newFD(net string, id int, udp bool, laddr, raddr Addr) *netFD {
	fd := &netFD{net: net, id: id, udp: udp, laddr: laddr, raddr: raddr}
	fd.pfd.Sysfd = id
	fd.pfd.Destroy = fd.destroy
	return fd
}

// destroy は最後の使い手が去った後に走る。
func (fd *netFD) destroy() {
	for _, q := range []*waitQueue{&fd.rq, &fd.wq} {
		if q.made {
			syscall.Close(q.id)
		}
	}
	syscall.Close(fd.id)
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

// wake は待っている使い手を起こし、閉じたかと期限を見直させる。
func (fd *netFD) wake() {
	atomic.AddUint32(&fd.changed, 1)
	syscall.WakeAddress(&fd.changed, 0)
}

// Close はすぐに新しい使い方を止め、待っている使い手を起こす。最後の使い手が handle を手放す（listener は受け取って
// いない接続を拒み、接続は送りの輪のバイトを送ってから FIN）。
func (fd *netFD) Close() error {
	fd.closing.Store(true)
	fd.wake()
	return fd.pfd.Close()
}

// check は閉じたか、期限が過ぎたかを言う。
func (fd *netFD) check(deadline *atomic.Int64) error {
	if fd.closing.Load() {
		return poll.ErrNetClosing
	}
	if d := deadline.Load(); d != 0 && time.Until(time.Unix(0, d)) <= 0 {
		return poll.ErrDeadlineExceeded
	}
	return nil
}

// await は q で、handle が events のどれかを報せるか、fd が変わるか、期限が来るまで待つ。nil は呼出しをやり直せと
// いう意味で、閉じたか期限が過ぎたなら次の await か check がそれを言う。
func (fd *netFD) await(q *waitQueue, events uint32, deadline *atomic.Int64) error {
	seen := atomic.LoadUint32(&fd.changed)
	if err := fd.check(deadline); err != nil {
		return err
	}
	until := syscall.CLOCK_NEVER
	if d := deadline.Load(); d != 0 {
		until = syscall.After(int64(time.Until(time.Unix(0, d))))
	}
	if !q.made {
		id, err := syscall.EventsCreate()
		if err != nil {
			return err
		}
		if err := syscall.EventsWatch(id, fd.id, events|syscall.EVENT_CLOSED, tokenSocket); err != nil {
			syscall.Close(id)
			return err
		}
		q.id, q.made = id, true
	}
	if err := syscall.EventsWatchAddress(q.id, &fd.changed, seen, tokenChanged); err != nil {
		return err
	}
	var got [2]syscall.Event
	_, err := syscall.EventsWait(q.id, got[:], until)
	syscall.EventsUnwatch(q.id, tokenChanged)
	return err
}

func (fd *netFD) Read(b []byte) (int, error) {
	if fd.udp {
		n, _, err := fd.readFrom(b)
		return n, err
	}
	n, err := fd.pfd.Read(fd.recv, b)
	return n, wrapSyscallError("read", err)
}

func (fd *netFD) recv(b []byte) (int, error) {
	if err := fd.check(&fd.rdeadline); err != nil {
		return 0, err
	}
	for {
		n, err := syscall.TCPReceive(fd.id, b)
		switch {
		case err == syscall.ERR_NOT_READY:
			if err := fd.await(&fd.rq, syscall.EVENT_RECEIVABLE, &fd.rdeadline); err != nil {
				return 0, err
			}
			continue
		case err != nil:
			return 0, err
		case n == 0:
			return 0, io.EOF
		}
		return n, nil
	}
}

func (fd *netFD) Write(b []byte) (int, error) {
	if fd.udp {
		if fd.raddr == nil {
			return 0, errMissingAddress
		}
		return fd.writeTo(b, fd.peer)
	}
	n, err := fd.pfd.Write(fd.send, b)
	return n, wrapSyscallError("write", err)
}

func (fd *netFD) send(b []byte) (int, error) {
	if err := fd.check(&fd.wdeadline); err != nil {
		return 0, err
	}
	done := 0
	for done < len(b) {
		n, err := syscall.TCPSend(fd.id, b[done:])
		done += n
		if err == syscall.ERR_NOT_READY {
			if err := fd.await(&fd.wq, syscall.EVENT_SENDABLE, &fd.wdeadline); err != nil {
				return done, err
			}
			continue
		}
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

// readFrom は一つの datagram を受ける（b に入った分だけ）。宛先を持つ socket は相手のものだけを取る。
func (fd *netFD) readFrom(b []byte) (n int, from syscall.NetEndpoint, err error) {
	n, err = fd.pfd.Read(func(b []byte) (int, error) {
		if err := fd.check(&fd.rdeadline); err != nil {
			return 0, err
		}
		for {
			m, sender, err := syscall.UDPReceive(fd.id, b)
			if err == syscall.ERR_NOT_READY {
				if err := fd.await(&fd.rq, syscall.EVENT_RECEIVABLE, &fd.rdeadline); err != nil {
					return 0, err
				}
				continue
			}
			if err != nil {
				return 0, err
			}
			if fd.raddr != nil && !sameEndpoint(sender, fd.peer) {
				continue
			}
			from = sender
			return min(m, len(b)), nil
		}
	}, b)
	return n, from, wrapSyscallError("recvfrom", err)
}

// writeTo は b を一つの datagram で to へ送る。送りの輪に空きが無ければ待つ。
func (fd *netFD) writeTo(b []byte, to syscall.NetEndpoint) (int, error) {
	n, err := fd.pfd.Write(func(b []byte) (int, error) {
		if err := fd.check(&fd.wdeadline); err != nil {
			return 0, err
		}
		for {
			n, err := syscall.UDPSend(fd.id, &to, b)
			if err != syscall.ERR_NOT_READY {
				return n, err
			}
			if err := fd.await(&fd.wq, syscall.EVENT_SENDABLE, &fd.wdeadline); err != nil {
				return 0, err
			}
		}
	}, b)
	return n, wrapSyscallError("sendto", err)
}

func (fd *netFD) closeRead() error {
	return syscall.ENOTSUP
}

// closeWrite は送りの輪の後に FIN を送る。受けは続く。
func (fd *netFD) closeWrite() error {
	if fd.udp {
		return syscall.ENOTSUP
	}
	var err error
	if e := fd.pfd.RawControl(func(uintptr) { err = syscall.TCPFinish(fd.id) }); e != nil {
		return e
	}
	return wrapSyscallError("shutdown", err)
}

func setDeadline(d *atomic.Int64, t time.Time) {
	if t.IsZero() {
		d.Store(0)
	} else {
		d.Store(max(t.UnixNano(), 1))
	}
}

func (fd *netFD) SetDeadline(t time.Time) error {
	setDeadline(&fd.rdeadline, t)
	setDeadline(&fd.wdeadline, t)
	fd.wake()
	return nil
}

func (fd *netFD) SetReadDeadline(t time.Time) error {
	setDeadline(&fd.rdeadline, t)
	fd.wake()
	return nil
}

func (fd *netFD) SetWriteDeadline(t time.Time) error {
	setDeadline(&fd.wdeadline, t)
	fd.wake()
	return nil
}

// connect は TCPConnect が始めた握手の終わりを ctx の期限まで待つ。ctx が取り消されると待ちを起こす。
func (fd *netFD) connect(ctx context.Context) (ret error) {
	if ctxDone := ctx.Done(); ctxDone != nil {
		if d, ok := ctx.Deadline(); ok {
			setDeadline(&fd.wdeadline, d)
		}
		done := make(chan struct{})
		interrupted := make(chan error, 1)
		go func() {
			select {
			case <-ctxDone:
				setDeadline(&fd.wdeadline, aLongTimeAgo)
				fd.wake()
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
			// dial の期限は接続の期限ではない
			fd.wdeadline.Store(0)
		}()
	}
	for {
		err := syscall.TCPResult(fd.id)
		if err == nil {
			return nil
		}
		if err != syscall.ERR_NOT_READY {
			return os.NewSyscallError("connect", err)
		}
		if err := fd.await(&fd.wq, syscall.EVENT_SENDABLE, &fd.wdeadline); err != nil {
			if err == poll.ErrDeadlineExceeded {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return mapErr(ctxErr)
				}
			}
			return err
		}
	}
}

// accept は listener の次の接続を取る。
func (fd *netFD) accept() (*netFD, error) {
	var remote syscall.NetEndpoint
	id, err := fd.pfd.Accept(func() (int, error) {
		if err := fd.check(&fd.rdeadline); err != nil {
			return -1, err
		}
		for {
			id, err := syscall.TCPAccept(fd.id, &remote)
			if err != syscall.ERR_NOT_READY {
				return id, err
			}
			if err := fd.await(&fd.rq, syscall.EVENT_RECEIVABLE, &fd.rdeadline); err != nil {
				return -1, err
			}
		}
	})
	if err != nil {
		return nil, wrapSyscallError("accept", err)
	}
	local, err := localEndpoint(id)
	if err != nil {
		syscall.Close(id)
		return nil, err
	}
	return newFD(fd.net, id, false, tcpAddrOf(local), tcpAddrOf(remote)), nil
}

// closeListener は listener を閉じる：待っている Accept を起こし、最後の使い手が handle を手放すと、受け取って
// いない接続は拒まれる。
func (fd *netFD) closeListener() error {
	return fd.Close()
}

// dup は無い：os.File は文書と channel を読み、接続は読まない。
func (fd *netFD) dup() (*os.File, error) {
	return nil, syscall.ENOTSUP
}

// ---- 住所 ----

// netIP は Go の住所をシステムの住所に：IPv4（Go は 16 バイトの IPv4-mapped の形でも持つ）か、zone つきの IPv6。
func netIP(ip IP, zone string) (syscall.NetIP, bool) {
	var n syscall.NetIP
	if ip4 := ip.To4(); ip4 != nil {
		n.Family = syscall.NET_IPV4
		copy(n.Bytes[:4], ip4)
		return n, true
	}
	if len(ip) != IPv6len {
		return n, false
	}
	n.Family = syscall.NET_IPV6
	copy(n.Bytes[:], ip)
	if zone != "" {
		n.Zone = uint32(zoneCache.index(zone))
	}
	return n, true
}

// ipOf はシステムの住所を Go の住所と zone に。両方の族の端（NET_ANY）は "::"。
func ipOf(n syscall.NetIP) (IP, string) {
	switch n.Family {
	case syscall.NET_IPV4:
		return IPv4(n.Bytes[0], n.Bytes[1], n.Bytes[2], n.Bytes[3]).To4(), ""
	case syscall.NET_IPV6:
		ip := make(IP, IPv6len)
		copy(ip, n.Bytes[:])
		zone := ""
		if n.Zone != 0 {
			zone = zoneCache.name(int(n.Zone))
		}
		return ip, zone
	}
	return IPv6unspecified, ""
}

// addrOf はシステムの住所を netip.Addr に。
func addrOf(n syscall.NetIP) netip.Addr {
	switch n.Family {
	case syscall.NET_IPV4:
		return netip.AddrFrom4([4]byte(n.Bytes[:4]))
	case syscall.NET_IPV6:
		a := netip.AddrFrom16(n.Bytes)
		if n.Zone != 0 {
			a = a.WithZone(zoneCache.name(int(n.Zone)))
		}
		return a
	}
	return netip.IPv6Unspecified()
}

func tcpAddrOf(e syscall.NetEndpoint) *TCPAddr {
	ip, zone := ipOf(e.IP)
	return &TCPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func udpAddrOf(e syscall.NetEndpoint) *UDPAddr {
	ip, zone := ipOf(e.IP)
	return &UDPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func sameEndpoint(a, b syscall.NetEndpoint) bool {
	return a.Port == b.Port && a.IP.Family == b.IP.Family && a.IP.Bytes == b.IP.Bytes &&
		(a.IP.Zone == b.IP.Zone || a.IP.Zone == 0 || b.IP.Zone == 0)
}

func errAddress(ip IP) error {
	return &AddrError{Err: "invalid IP address", Addr: ip.String()}
}

// bindEndpoint は socket が立つ手元の端：どの住所でもない住所は、network が "tcp4"、"udp4" なら IPv4 の、"tcp6"、
// "udp6" なら IPv6 の全部の住所で、"tcp"、"udp" なら両方の族（NET_ANY）。
func bindEndpoint(network string, ip IP, zone string, port int) (syscall.NetEndpoint, error) {
	e := syscall.NetEndpoint{Port: uint16(port)}
	if port < 0 || port > 0xffff {
		return e, &AddrError{Err: "invalid port", Addr: strconv.Itoa(port)}
	}
	if len(ip) == 0 || ip.IsUnspecified() {
		switch network[len(network)-1] {
		case '4':
			e.IP.Family = syscall.NET_IPV4
		case '6':
			e.IP.Family = syscall.NET_IPV6
		default:
			e.IP.Family = syscall.NET_ANY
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

// remoteEndpoint は宛先の端。住所が無いかどの住所でもないなら、Dial の決まりどおりこの機械（loopback）。
func remoteEndpoint(ip IP, zone string, port int) (syscall.NetEndpoint, error) {
	if port < 0 || port > 0xffff {
		return syscall.NetEndpoint{}, &AddrError{Err: "invalid port", Addr: strconv.Itoa(port)}
	}
	if len(ip) == 0 || ip.To4() != nil && ip.IsUnspecified() {
		ip = IPv4(127, 0, 0, 1)
	} else if ip.IsUnspecified() {
		ip = IPv6loopback
	}
	n, ok := netIP(ip, zone)
	if !ok {
		return syscall.NetEndpoint{}, errAddress(ip)
	}
	return syscall.NetEndpoint{IP: n, Port: uint16(port)}, nil
}

// localEndpoint は socket の手元の端（システムの持つもの）。
func localEndpoint(id int) (syscall.NetEndpoint, error) {
	var local syscall.NetEndpoint
	if err := syscall.NetEndpoints(id, &local, nil); err != nil {
		return local, wrapSyscallError("getsockname", err)
	}
	return local, nil
}

func wrapSyscallError(name string, err error) error {
	if _, ok := err.(syscall.Errno); ok {
		err = os.NewSyscallError(name, err)
	}
	return err
}

func isConnError(err error) bool {
	if se, ok := err.(syscall.Errno); ok {
		return se == syscall.ECONNRESET
	}
	return false
}
