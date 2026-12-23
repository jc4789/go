// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package core

import (
	"runtime"
	"unsafe"
)

// 網（Nocturne の user/lib/net/include/nocturne/net.h）。socket は型のあるハンドルで、作るのは網の級の操作、受け、送り、
// 受け入れは n_handle_call（できなければ待たずに ErrNotReady）と、受けられる・送れるの見張りで行う。

//go:cgo_import_dynamic internal/nocturne/core._n_net_open n_net_open "net" "fn(i64,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_net_sort n_net_sort "net" "fn(i64,ptr,i64,i64)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_net_resolvers n_net_resolvers "net" "fn(i64,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_net_lookup n_net_lookup "net" "fn(i64,aggdata<16.8>,i64,ptr,i64,i64,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_net_lookup_take n_net_lookup_take "net" "fn(ptr,ptr)->i64"
//go:cgo_import_dynamic internal/nocturne/core._n_net_task_end n_net_task_end "net" "fn(ptr)->void"
//go:cgo_import_dynamic internal/nocturne/core._n_free n_free "core" "fn(ptr)->void"

var (
	_n_net_open,
	_n_net_sort,
	_n_net_resolvers,
	_n_net_lookup,
	_n_net_lookup_take,
	_n_net_task_end,
	_n_free uintptr
)

// 住所の family（enum n_net_family）。
const (
	NetAny  = 0
	NetIPv4 = 4
	NetIPv6 = 6
)

// IP は struct n_net_ip、Endpoint は struct n_net_endpoint。
type IP struct {
	Family uint64
	Zone   uint64
	Bytes  [16]byte
}

type Endpoint struct {
	IP   IP
	Port uint64
}

// 網の級の操作。
const (
	NetSourceOp   = 2
	NetUDPOpen    = 10
	NetTCPConnect = 11
	NetTCPListen  = 12
)

// socket の出来事と操作。
const (
	SocketReceivable = 1 << 0
	SocketSendable   = 1 << 1

	SocketEndpoints = 1

	UDPSend    = 4
	UDPReceive = 5
	UDPJoin    = 6

	TCPAccept  = 4
	TCPSend    = 5
	TCPReceive = 6
	TCPFinish  = 7
	TCPAbort   = 8
	TCPStatus  = 9
	TCPOptions = 10
)

// NetSource は struct n_net_source。
type NetSource struct {
	Destination *IP
	Source      *IP
	Adapter     *uint64
	Flags       uint64
}

// UDPOpen は struct n_net_udp_open。
type UDPOpen struct {
	Local   Endpoint
	Adapter uint64
	Flags   uint64
	Member  Handle
	CPU     uint64
}

// TCPConnectArgs は struct n_net_tcp_connect、TCPListenArgs は struct n_net_tcp_listen。
type TCPConnectArgs struct {
	Remote Endpoint
	Local  Endpoint
}

type TCPListenArgs struct {
	Local   Endpoint
	Backlog uint64
}

// Endpoints は struct n_net_endpoints。
type Endpoints struct {
	Local, Remote *Endpoint
}

// TCPSendArgs は struct n_net_tcp_send、TCPReceiveArgs は struct n_net_tcp_receive。
type TCPSendArgs struct {
	Data  unsafe.Pointer
	Bytes uint64
	Flags uint64
}

type TCPReceiveArgs struct {
	Data  unsafe.Pointer
	Bytes uint64
}

// TCP の状態（enum n_net_tcp_state）と、終わったわけ（enum n_net_reason）。
const (
	TCPClosed = 10

	NetUnreachable  = 1
	NetRefused      = 2
	NetReset        = 3
	NetAddressInUse = 4
	NetNoTransport  = 5
	NetProhibited   = 6
	NetTimedOut     = 7
	NetParameter    = 8
	NetTooBig       = 9
	NetGone         = 10
)

// TCPStatusInfo は struct n_net_tcp_status。
type TCPStatusInfo struct {
	State, Reason, MSS, Cwnd, SendWindow, Stalled uint64
	SRTTNs, RTTVarNs                              uint64
	Unsent, InFlight, Readable, Retransmits       uint64
}

// TCPOptionsInfo は struct n_net_tcp_options、TCPOptionsRequest は struct n_net_tcp_options_request。
type TCPOptionsInfo struct {
	KeepaliveIdle, KeepaliveInterval uint64
	GiveUp                           uint64
	KeepaliveProbes, KeepaliveOn     uint64
	NoDelay                          uint64
	SendBytes, ReceiveBytes          uint64
}

type TCPOptionsRequest struct {
	Set, Was     *TCPOptionsInfo
	OptionsBytes uint64
}

// NetSend は struct n_net_send、NetSendList は struct n_net_send_list。
type NetSend struct {
	To    Endpoint
	Data  unsafe.Pointer
	Bytes uint64
}

type NetSendList struct {
	List  *NetSend
	Count uint64
}

// NetReceived は struct n_net_received、NetReceiveList は struct n_net_receive_list。
type NetReceived struct {
	From     Endpoint
	To       IP
	Adapter  uint64
	Reason   uint64
	Data     unsafe.Pointer
	Capacity uint64
	Bytes    uint64
	MTU      uint64
}

type NetReceiveList struct {
	List  *NetReceived
	Count uint64
}

// NetJoin は struct n_net_join。
type NetJoin struct {
	Group   IP
	Adapter uint64
	Join    uint64
}

// 網の級の問い（記録の並び）。
var (
	NetAdaptersSchema  = Schema{0x205f0585889c42db, 0x33c85e01a678e96b}
	NetAddressesSchema = Schema{0x77de358779f220ba, 0xeaae7248236577b2}
)

// NetAdapter は struct n_net_adapter、NetAddress は struct n_net_address。
type NetAdapter struct {
	ID       uint64
	Flags    uint64
	MAC      [8]byte
	MTU      uint64
	MTUMax   uint64
	Speed    uint64
	TxQueues uint64
	RxQueues uint64
	Device   uint64
}

const (
	NetAdapterPresent  = 1
	NetAdapterLink     = 2
	NetAdapterLoopback = 4
)

type NetAddress struct {
	Adapter        uint64
	Prefix         uint64
	State          uint64
	Origin         uint64
	IP             IP
	PreferredUntil uint64
	ValidUntil     uint64
}

// NetOpen は、サービス network から、socket を開く網の級のハンドルを受ける。
func NetOpen() (Handle, error) {
	var h Handle
	_, err := Result(Call(_n_net_open, 0, Ptr(&h)))
	return h, err
}

// NetSort は、宛先の並びを RFC 6724 の 6 の順に並べ替える。
func NetSort(net Handle, ips []IP) error {
	if len(ips) == 0 {
		return nil
	}
	_, err := Result(Call(_n_net_sort, uint64(net), Ptr(&ips[0]), uint64(len(ips)), 0))
	return err
}

// NetResolvers は、機械の名前引きが聞く server の並び。
func NetResolvers() ([]Endpoint, error) {
	var list *Endpoint
	n, err := Result(Call(_n_net_resolvers, 0, Ptr(&list)))
	if err != nil {
		return nil, err
	}
	var out []Endpoint
	if n > 0 {
		out = append(out, unsafe.Slice(list, n)...)
	}
	RawCall(_n_free, uint64(uintptr(unsafe.Pointer(list))))
	return out, nil
}

// 名前引きの family と状態。
const (
	LookupIPv4 = 1
	LookupIPv6 = 2

	LookupOK          = 0
	LookupNXDomain    = 1
	LookupNoData      = 2
	LookupServFail    = 3
	LookupRefused     = 4
	LookupFormat      = 5
	LookupTimeout     = 6
	LookupUnreachable = 7
	LookupCancelled   = 8
	LookupResource    = 9
)

// LookupTask は、名前引きの仕事（struct n_net_task の番地）。
type LookupTask uintptr

// Lookup は、name の住所を引き始める。進むたびに completion_queue cq へ key の完了が置かれる。
func Lookup(name string, families uint64, cq Handle, key uint64) (LookupTask, error) {
	var task LookupTask
	p, n := Str(name)
	_, err := Result(Call(_n_net_lookup, 0, p, n, families, 0, uint64(cq), key, Ptr(&task)))
	runtime.KeepAlive(name)
	return task, err
}

// netAnswer は struct n_net_answer。
type netAnswer struct {
	bytes, status, family, ttlNs, last, count uint64
	addresses                                 *IP
}

// LookupAnswer は、一つの family の答え。
type LookupAnswer struct {
	Status    uint64
	Family    uint64
	Last      bool
	Addresses []IP
}

// Take は、届いた答えを一つ取り出す。まだ無ければ ErrNotReady。
func (t LookupTask) Take() (LookupAnswer, error) {
	var a *netAnswer
	if _, err := Result(Call(_n_net_lookup_take, uint64(t), Ptr(&a))); err != nil {
		return LookupAnswer{}, err
	}
	out := LookupAnswer{Status: a.status, Family: a.family, Last: a.last != 0}
	if a.count > 0 {
		out.Addresses = append([]IP(nil), unsafe.Slice(a.addresses, a.count)...)
	}
	RawCall(_n_free, uint64(uintptr(unsafe.Pointer(a))))
	return out, nil
}

// End は、仕事を止めて返す。
func (t LookupTask) End() {
	Call(_n_net_task_end, uint64(t))
}
