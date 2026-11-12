// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"internal/bytealg"
	"os"
	"syscall"
)

// interface の番号は adapter の id（1 から、起動の間変わらない）、名前は adapter の実装の名と番号（"rtl8125.0"）。
// 住所はカーネルの住所の表（IPv4 と IPv6）。

func interfaceTable(ifindex int) ([]Interface, error) {
	list, err := syscall.NetAdapters()
	if err != nil {
		return nil, os.NewSyscallError("netadapters", err)
	}
	var table []Interface
	for i := range list {
		a := &list[i]
		if a.Flags&syscall.NET_ADAPTER_PRESENT == 0 || (ifindex != 0 && ifindex != int(a.ID)) {
			continue
		}
		name := a.Name[:]
		if n := bytealg.IndexByte(name, 0); n >= 0 {
			name = name[:n]
		}
		ifi := Interface{Index: int(a.ID), MTU: int(a.MTU), Name: string(name), Flags: FlagUp}
		if a.Flags&syscall.NET_ADAPTER_LOOPBACK != 0 {
			ifi.Flags |= FlagLoopback
		} else {
			ifi.Flags |= FlagBroadcast | FlagMulticast
			ifi.HardwareAddr = HardwareAddr(append([]byte(nil), a.MAC[:]...))
		}
		if a.Flags&syscall.NET_ADAPTER_LINK != 0 {
			ifi.Flags |= FlagRunning
		}
		table = append(table, ifi)
	}
	return table, nil
}

// interfaceAddrTable は ifi（nil は全部）の住所。重なりの見つかった住所（NET_DUPLICATE）は使われないので除く。
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	list, err := syscall.NetAddresses()
	if err != nil {
		return nil, os.NewSyscallError("netaddresses", err)
	}
	var addrs []Addr
	for i := range list {
		a := &list[i]
		if a.State == syscall.NET_DUPLICATE || (ifi != nil && ifi.Index != int(a.Adapter)) {
			continue
		}
		ip, _ := ipOf(a.IP)
		bits := 8 * IPv6len
		if a.IP.Family == syscall.NET_IPV4 {
			bits = 8 * IPv4len
		}
		addrs = append(addrs, &IPNet{IP: ip, Mask: CIDRMask(int(a.Prefix), bits)})
	}
	return addrs, nil
}

// interfaceMulticastAddrTable：入った群の一覧を読む呼出しは系に無い。
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
