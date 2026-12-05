// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/nocturne/core"
	"net/netip"
	"syscall"
	"unsafe"
)

func (c *UDPConn) readFrom(b []byte, addr *UDPAddr) (int, *UDPAddr, error) {
	n, from, err := c.fd.readFrom(b)
	if err != nil {
		return n, nil, err
	}
	ip, zone := ipOf(from.IP)
	*addr = UDPAddr{IP: ip, Port: int(from.Port), Zone: zone}
	return n, addr, nil
}

func (c *UDPConn) readFromAddrPort(b []byte) (int, netip.AddrPort, error) {
	n, from, err := c.fd.readFrom(b)
	if err != nil {
		return n, netip.AddrPort{}, err
	}
	return n, netip.AddrPortFrom(addrOf(from.IP), uint16(from.Port)), nil
}

// readMsg は datagram を受ける。Nocturne は付きのデータを渡さない。
func (c *UDPConn) readMsg(b, oob []byte) (n, oobn, flags int, addr netip.AddrPort, err error) {
	n, addr, err = c.readFromAddrPort(b)
	return n, 0, 0, addr, err
}

func (c *UDPConn) writeTo(b []byte, addr *UDPAddr) (int, error) {
	if c.fd.raddr != nil {
		return 0, ErrWriteToConnected
	}
	if addr == nil {
		return 0, errMissingAddress
	}
	to, err := remoteEndpoint(addr.IP, addr.Zone, addr.Port)
	if err != nil {
		return 0, err
	}
	return c.fd.writeTo(b, to)
}

func (c *UDPConn) writeToAddrPort(b []byte, addr netip.AddrPort) (int, error) {
	return c.writeTo(b, UDPAddrFromAddrPort(addr))
}

func (c *UDPConn) writeMsg(b, oob []byte, addr *UDPAddr) (n, oobn int, err error) {
	if len(oob) > 0 {
		return 0, 0, syscall.ENOTSUP
	}
	if c.fd.raddr != nil && addr == nil {
		n, err = c.fd.Write(b)
	} else {
		n, err = c.writeTo(b, addr)
	}
	return n, 0, err
}

func (c *UDPConn) writeMsgAddrPort(b, oob []byte, addr netip.AddrPort) (n, oobn int, err error) {
	if !addr.IsValid() {
		return c.writeMsg(b, oob, nil)
	}
	return c.writeMsg(b, oob, UDPAddrFromAddrPort(addr))
}

// dialUDP は宛先を Go が持つ socket を立てる（システムの UDP の socket は宛先を持たない）。手元の住所は、どの住所でも
// ない socket ならシステムが宛先へ送る元の住所（core.NetSource）。
func (sd *sysDialer) dialUDP(ctx context.Context, laddr, raddr *UDPAddr) (*UDPConn, error) {
	if raddr == nil {
		return nil, errMissingAddress
	}
	to, err := remoteEndpoint(raddr.IP, raddr.Zone, raddr.Port)
	if err != nil {
		return nil, err
	}
	at := core.Endpoint{IP: core.IP{Family: to.IP.Family}}
	if laddr != nil {
		if at, err = bindEndpoint(sd.network, laddr.IP, laddr.Zone, laddr.Port); err != nil {
			return nil, err
		}
		if at.IP.Family == core.NetAny {
			at.IP.Family = to.IP.Family
		}
	}
	fd, err := openUDP(sd.network, at)
	if err != nil {
		return nil, err
	}
	if local := fd.laddr.(*UDPAddr); local.IP.IsUnspecified() {
		var source core.IP
		var adapter uint64
		args := core.NetSource{Destination: &to.IP, Source: &source, Adapter: &adapter}
		if net, err := netClass(); err == nil {
			if _, err := net.Do(core.NetSourceOp, unsafe.Pointer(&args), unsafe.Sizeof(args)); err == nil {
				local.IP, local.Zone = ipOf(source)
			}
		}
	}
	fd.raddr = udpAddrOf(to)
	fd.peer = to
	return newUDPConn(fd), nil
}

// openUDP は at（family が N_NET_ANY なら両方の family の全部の住所、住所の bytes が 0 ならその family の全部の住所）に
// socket を立てる。port 0 は空いた port。
func openUDP(network string, at core.Endpoint) (*netFD, error) {
	net, err := netClass()
	if err != nil {
		return nil, wrapSyscallError("socket", err)
	}
	args := core.UDPOpen{Local: at}
	h, err := net.Do(core.NetUDPOpen, unsafe.Pointer(&args), unsafe.Sizeof(args))
	if err != nil {
		return nil, wrapSyscallError("socket", err)
	}
	local, _, err := endpoints(core.Handle(h))
	if err != nil {
		core.Handle(h).Close()
		return nil, err
	}
	return newFD(network, core.Handle(h), true, udpAddrOf(local), nil)
}

func (sl *sysListener) listenUDP(ctx context.Context, laddr *UDPAddr) (*UDPConn, error) {
	at, err := bindEndpoint(sl.network, laddr.IP, laddr.Zone, laddr.Port)
	if err != nil {
		return nil, err
	}
	fd, err := openUDP(sl.network, at)
	if err != nil {
		return nil, err
	}
	return newUDPConn(fd), nil
}

// listenMulticastUDP は群の族の port に立ち、ifi の adapter で群に入る（IPv4 は IGMPv3、IPv6 は MLDv2）。
func (sl *sysListener) listenMulticastUDP(ctx context.Context, ifi *Interface, gaddr *UDPAddr) (*UDPConn, error) {
	family := uint64(core.NetIPv6)
	if gaddr.IP.To4() != nil {
		family = core.NetIPv4
	}
	at := core.Endpoint{IP: core.IP{Family: family}, Port: uint64(gaddr.Port)}
	fd, err := openUDP(sl.network, at)
	if err != nil {
		return nil, err
	}
	if err := udpJoin(fd, ifi, gaddr.IP, gaddr.Zone); err != nil {
		fd.Close()
		return nil, err
	}
	return newUDPConn(fd), nil
}
