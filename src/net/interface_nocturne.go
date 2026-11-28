// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package net

import (
	"internal/bytealg"
	"internal/nocturne/core"
	"os"
)

// interface の番号は adapter の id（1 から、起動の間変わらない）、名前は adapter の実装の名と番号（"rtl8125.0"）。
// 住所はカーネルの住所の表（IPv4 と IPv6）。

func interfaceTable(ifindex int) ([]Interface, error) {
	list, err := netList(core.NetAdapters)
	if err != nil {
		return nil, os.NewSyscallError("netadapters", err)
	}
	var table []Interface
	for i := range list {
		a := &list[i]
		if a.Flags&core.NetAdapterFlagsPresent == 0 || (ifindex != 0 && ifindex != int(a.Id)) {
			continue
		}
		name := a.Name[:]
		if n := bytealg.IndexByte(name, 0); n >= 0 {
			name = name[:n]
		}
		ifi := Interface{Index: int(a.Id), MTU: int(a.Mtu), Name: string(name), Flags: FlagUp}
		if a.Flags&core.NetAdapterFlagsLoopback != 0 {
			ifi.Flags |= FlagLoopback
		} else {
			ifi.Flags |= FlagBroadcast | FlagMulticast
			ifi.HardwareAddr = HardwareAddr(append([]byte(nil), a.Mac[:]...))
		}
		if a.Flags&core.NetAdapterFlagsLink != 0 {
			ifi.Flags |= FlagRunning
		}
		table = append(table, ifi)
	}
	return table, nil
}

// netList は、容量まで書いて全部の数を返す一覧の関数 fill の全部。呼ぶ間に増えれば読み直す。
func netList[T any](fill func([]T) (uint64, error)) ([]T, error) {
	var list []T
	for {
		n, err := fill(list)
		if err != nil {
			return nil, err
		}
		if n <= uint64(len(list)) {
			return list[:n], nil
		}
		list = make([]T, n)
	}
}

// interfaceAddrTable は ifi（nil は全部）の住所。重なりの見つかった住所（core.NetAddressStateDuplicate）は使われない
// ので除く。
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	list, err := netList(core.NetAddresses)
	if err != nil {
		return nil, os.NewSyscallError("netaddresses", err)
	}
	var addrs []Addr
	for i := range list {
		a := &list[i]
		if a.State == core.NetAddressStateDuplicate || (ifi != nil && ifi.Index != int(a.Adapter)) {
			continue
		}
		ip, _ := ipOf(a.Ip)
		bits := 8 * IPv6len
		if a.Ip.Family == core.NetFamilyIpv4 {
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
