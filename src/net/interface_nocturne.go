// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"internal/nocturne/core"
	"internal/strconv"
	"os"
	"unsafe"
)

// interface の番号は adapter の id（1 から、起動の間変わらない。loopback は 1）で、名前はその番号の字（IPv6 の住所の
// zone と同じ）。adapter と住所は、網の級の問い "adapters" と "addresses" の記録の並び。

// netRecords は、並びを答える網の級の問い name（スキーマ schema、中身は struct n_frame_list 一つ）の、全部の件。
func netRecords[T any](name string, schema core.Schema) ([]T, error) {
	net, err := netClass()
	if err != nil {
		return nil, err
	}
	f, err := net.Query(name)
	if err != nil {
		return nil, err
	}
	if !f.Is(schema) {
		return nil, core.ErrCorrupt
	}
	var list core.List
	f.Read(unsafe.Pointer(&list), unsafe.Sizeof(list))
	var records []T
	for i := uint64(0); i < list.Count; i++ {
		var r T
		if !f.Item(list, i, unsafe.Pointer(&r), unsafe.Sizeof(r)) {
			return nil, core.ErrCorrupt
		}
		records = append(records, r)
	}
	return records, nil
}

func interfaceTable(ifindex int) ([]Interface, error) {
	list, err := netRecords[core.NetAdapter]("adapters", core.NetAdaptersSchema)
	if err != nil {
		return nil, os.NewSyscallError("adapters", err)
	}
	var table []Interface
	for i := range list {
		a := &list[i]
		if a.Flags&core.NetAdapterPresent == 0 || (ifindex != 0 && ifindex != int(a.ID)) {
			continue
		}
		ifi := Interface{Index: int(a.ID), MTU: int(a.MTU), Name: strconv.Itoa(int(a.ID)), Flags: FlagUp}
		if a.Flags&core.NetAdapterLoopback != 0 {
			ifi.Flags |= FlagLoopback
		} else {
			ifi.Flags |= FlagBroadcast | FlagMulticast
			ifi.HardwareAddr = HardwareAddr(append([]byte(nil), a.MAC[:6]...))
		}
		if a.Flags&core.NetAdapterLink != 0 {
			ifi.Flags |= FlagRunning
		}
		table = append(table, ifi)
	}
	return table, nil
}

// N_NET_DUPLICATE（enum n_net_address_state）：重なりが見つかった住所で、使われない。
const netAddressDuplicate = 3

// interfaceAddrTable は、ifi（nil は全部）の住所。重なりの見つかった住所は除く。
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	list, err := netRecords[core.NetAddress]("addresses", core.NetAddressesSchema)
	if err != nil {
		return nil, os.NewSyscallError("addresses", err)
	}
	var addrs []Addr
	for i := range list {
		a := &list[i]
		if a.State == netAddressDuplicate || (ifi != nil && ifi.Index != int(a.Adapter)) {
			continue
		}
		ip, _ := ipOf(a.IP)
		bits := 8 * IPv6len
		if a.IP.Family == core.NetIPv4 {
			bits = 8 * IPv4len
		}
		addrs = append(addrs, &IPNet{IP: ip, Mask: CIDRMask(int(a.Prefix), bits)})
	}
	return addrs, nil
}

// interfaceMulticastAddrTable：入った群の一覧を読む問いは、網の級に無い。
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
