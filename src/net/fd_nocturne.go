// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package net

import (
	"context"
	"internal/nocturne/core"
	"internal/poll"
	"internal/strconv"
	"io"
	"net/netip"
	"os"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// netFD は Nocturne の TCP の接続か listener、または UDP の socket：Close が手放す handle（core.Tcp、core.Udp）。
// 網の呼出しは待たない形（core.ErrNotReady）を使う。待つ Read、Write、Accept は自分の事象の列で、handle の事象、
// changed の変わり（Close と期限の変更が起こす）、期限のどれかを待つ。
type netFD struct {
	pfd poll.FD

	// Close まで変わらない
	net          string
	id           int
	udp          bool
	laddr, raddr Addr
	peer         core.NetEndpoint // 宛先を持つ UDP の socket の相手

	closing              atomic.Bool
	changed              uint32       // Close と期限の変更が増やして起こす語
	rdeadline, wdeadline atomic.Int64 // UnixNano。0 は無し

	// 読む側（Read、Accept）と書く側（Write、connect）の事象の列。最初の待ちで作る。それぞれ pfd の読む錠と
	// 書く錠の中でだけ使う。
	rq, wq waitQueue
}

type waitQueue struct {
	id   core.Events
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
			core.HandleClose(core.Handle(q.id))
		}
	}
	core.HandleClose(core.Handle(fd.id))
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
	core.WakeAddress(uint64(uintptr(unsafe.Pointer(&fd.changed))), 0)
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
func (fd *netFD) await(q *waitQueue, events core.Event, deadline *atomic.Int64) error {
	seen := atomic.LoadUint32(&fd.changed)
	if err := fd.check(deadline); err != nil {
		return err
	}
	until := core.ClockNever
	if d := deadline.Load(); d != 0 {
		until = core.ClockAfter(uint64(max(time.Until(time.Unix(0, d)), 0)))
	}
	if !q.made {
		id, err := core.EventsCreate()
		if err != nil {
			return err
		}
		if err := core.EventsWatch(id, core.Handle(fd.id), events|core.EventClosed, tokenSocket); err != nil {
			core.HandleClose(core.Handle(id))
			return err
		}
		q.id, q.made = id, true
	}
	if err := core.EventsWatchAddress(q.id, uint64(uintptr(unsafe.Pointer(&fd.changed))), seen, tokenChanged); err != nil {
		return err
	}
	var got [2]core.Notification
	_, err := core.EventsWait(q.id, got[:], until)
	core.EventsUnwatch(q.id, tokenChanged)
	if err == core.ErrTimeout {
		return nil // 次の check が期限を言う
	}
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
		n, err := core.TcpReceive(core.Tcp(fd.id), b)
		switch {
		case err == core.ErrNotReady:
			if err := fd.await(&fd.rq, core.EventReceivable, &fd.rdeadline); err != nil {
				return 0, err
			}
			continue
		case err != nil:
			return 0, err
		case n == 0:
			return 0, io.EOF
		}
		return int(n), nil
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
		n, err := core.TcpSend(core.Tcp(fd.id), b[done:], 0)
		done += int(n)
		if err == core.ErrNotReady {
			if err := fd.await(&fd.wq, core.EventSendable, &fd.wdeadline); err != nil {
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
func (fd *netFD) readFrom(b []byte) (n int, from core.NetEndpoint, err error) {
	n, err = fd.pfd.Read(func(b []byte) (int, error) {
		if err := fd.check(&fd.rdeadline); err != nil {
			return 0, err
		}
		for {
			var received core.UdpReceived
			m, err := core.UdpReceive(core.Udp(fd.id), b, &received)
			if err == core.ErrNotReady {
				if err := fd.await(&fd.rq, core.EventReceivable, &fd.rdeadline); err != nil {
					return 0, err
				}
				continue
			}
			if err != nil {
				// 送った datagram への誤りの知らせ（received.From はその宛先）。宛先を持たない socket には意味が無い。
				if received.Result != 0 && (fd.raddr == nil || !sameEndpoint(received.From, fd.peer)) {
					continue
				}
				return 0, err
			}
			if fd.raddr != nil && !sameEndpoint(received.From, fd.peer) {
				continue
			}
			from = received.From
			return int(min(m, uint64(len(b)))), nil
		}
	}, b)
	return n, from, wrapSyscallError("recvfrom", err)
}

// writeTo は b を一つの datagram で to へ送る。送りの輪に空きが無ければ待つ。
func (fd *netFD) writeTo(b []byte, to core.NetEndpoint) (int, error) {
	n, err := fd.pfd.Write(func(b []byte) (int, error) {
		if err := fd.check(&fd.wdeadline); err != nil {
			return 0, err
		}
		for {
			n, err := core.UdpSend(core.Udp(fd.id), &to, b)
			if err != core.ErrNotReady {
				return int(n), err
			}
			if err := fd.await(&fd.wq, core.EventSendable, &fd.wdeadline); err != nil {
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
	if e := fd.pfd.RawControl(func(uintptr) { err = core.TcpFinish(core.Tcp(fd.id)) }); e != nil {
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

// connect は core.TcpConnect が始めた握手の終わりを ctx の期限まで待つ。ctx が取り消されると待ちを起こす。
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
		err := core.TcpResult(core.Tcp(fd.id))
		if err == nil {
			return nil
		}
		if err != core.ErrNotReady {
			return os.NewSyscallError("connect", err)
		}
		if err := fd.await(&fd.wq, core.EventSendable, &fd.wdeadline); err != nil {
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
	var remote core.NetEndpoint
	id, err := fd.pfd.Accept(func() (int, error) {
		if err := fd.check(&fd.rdeadline); err != nil {
			return -1, err
		}
		for {
			id, err := core.TcpAccept(core.Tcp(fd.id), &remote)
			if err != core.ErrNotReady {
				return int(id), err
			}
			if err := fd.await(&fd.rq, core.EventReceivable, &fd.rdeadline); err != nil {
				return -1, err
			}
		}
	})
	if err != nil {
		return nil, wrapSyscallError("accept", err)
	}
	local, err := localEndpoint(id)
	if err != nil {
		core.HandleClose(core.Handle(id))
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
func netIP(ip IP, zone string) (core.NetIp, bool) {
	var n core.NetIp
	if ip4 := ip.To4(); ip4 != nil {
		n.Family = core.NetFamilyIpv4
		copy(n.Bytes[:4], ip4)
		return n, true
	}
	if len(ip) != IPv6len {
		return n, false
	}
	n.Family = core.NetFamilyIpv6
	copy(n.Bytes[:], ip)
	if zone != "" {
		n.Zone = uint32(zoneCache.index(zone))
	}
	return n, true
}

// ipOf はシステムの住所を Go の住所と zone に。両方の族の端（NET_ANY）は "::"。
func ipOf(n core.NetIp) (IP, string) {
	switch n.Family {
	case core.NetFamilyIpv4:
		return IPv4(n.Bytes[0], n.Bytes[1], n.Bytes[2], n.Bytes[3]).To4(), ""
	case core.NetFamilyIpv6:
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
func addrOf(n core.NetIp) netip.Addr {
	switch n.Family {
	case core.NetFamilyIpv4:
		return netip.AddrFrom4([4]byte(n.Bytes[:4]))
	case core.NetFamilyIpv6:
		a := netip.AddrFrom16(n.Bytes)
		if n.Zone != 0 {
			a = a.WithZone(zoneCache.name(int(n.Zone)))
		}
		return a
	}
	return netip.IPv6Unspecified()
}

func tcpAddrOf(e core.NetEndpoint) *TCPAddr {
	ip, zone := ipOf(e.Ip)
	return &TCPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func udpAddrOf(e core.NetEndpoint) *UDPAddr {
	ip, zone := ipOf(e.Ip)
	return &UDPAddr{IP: ip, Port: int(e.Port), Zone: zone}
}

func sameEndpoint(a, b core.NetEndpoint) bool {
	return a.Port == b.Port && a.Ip.Family == b.Ip.Family && a.Ip.Bytes == b.Ip.Bytes &&
		(a.Ip.Zone == b.Ip.Zone || a.Ip.Zone == 0 || b.Ip.Zone == 0)
}

func errAddress(ip IP) error {
	return &AddrError{Err: "invalid IP address", Addr: ip.String()}
}

// bindEndpoint は socket が立つ手元の端：どの住所でもない住所は、network が "tcp4"、"udp4" なら IPv4 の、"tcp6"、
// "udp6" なら IPv6 の全部の住所で、"tcp"、"udp" なら両方の族（NET_ANY）。
func bindEndpoint(network string, ip IP, zone string, port int) (core.NetEndpoint, error) {
	e := core.NetEndpoint{Port: uint16(port)}
	if port < 0 || port > 0xffff {
		return e, &AddrError{Err: "invalid port", Addr: strconv.Itoa(port)}
	}
	if len(ip) == 0 || ip.IsUnspecified() {
		switch network[len(network)-1] {
		case '4':
			e.Ip.Family = core.NetFamilyIpv4
		case '6':
			e.Ip.Family = core.NetFamilyIpv6
		default:
			e.Ip.Family = core.NetFamilyAny
		}
		return e, nil
	}
	n, ok := netIP(ip, zone)
	if !ok {
		return e, errAddress(ip)
	}
	e.Ip = n
	return e, nil
}

// remoteEndpoint は宛先の端。住所が無いかどの住所でもないなら、Dial の決まりどおりこの機械（loopback）。
func remoteEndpoint(ip IP, zone string, port int) (core.NetEndpoint, error) {
	if port < 0 || port > 0xffff {
		return core.NetEndpoint{}, &AddrError{Err: "invalid port", Addr: strconv.Itoa(port)}
	}
	if len(ip) == 0 || ip.To4() != nil && ip.IsUnspecified() {
		ip = IPv4(127, 0, 0, 1)
	} else if ip.IsUnspecified() {
		ip = IPv6loopback
	}
	n, ok := netIP(ip, zone)
	if !ok {
		return core.NetEndpoint{}, errAddress(ip)
	}
	return core.NetEndpoint{Ip: n, Port: uint16(port)}, nil
}

// localEndpoint は socket の手元の端（システムの持つもの）。
func localEndpoint(id int) (core.NetEndpoint, error) {
	var local core.NetEndpoint
	if err := core.NetEndpoints(core.Handle(id), &local, nil); err != nil {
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
