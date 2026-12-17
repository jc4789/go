// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/nocturne/core"
	"internal/poll"
	"internal/strconv"
	"time"
)

// Nocturne は住所を機械の名前引き（net.NLIB の n_net_lookup：A と AAAA、全部のプログラムに一つの cache）で引く。ほかの
// 記録は、Go の DNS の client が同じ server（n_net_resolvers）へ問う（dnsReadConfig）。PreferGo か Dial のある Resolver の
// 引きも全部そちら。

// Nocturne に名前の固定の表は無い：どの名前も resolver へ行くので、どの引きもこれを読まない。
var hostsFilePath = ""

// システムの resolver が、ほかの系で C のライブラリーが持つ役を持つ。
const cgoAvailable = true

func lookupProtocol(_ context.Context, name string) (int, error) {
	return lookupProtocolMap(name)
}

func (r *Resolver) useGo() bool {
	return r != nil && (r.PreferGo || r.Dial != nil)
}

func (r *Resolver) lookupHost(ctx context.Context, host string) ([]string, error) {
	if r.useGo() {
		return r.goLookupHostOrder(ctx, host, hostLookupDNS, getSystemDNSConfig())
	}
	ips, err := r.lookupIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	addrs := make([]string, len(ips))
	for i, ip := range ips {
		addrs[i] = ip.String()
	}
	return addrs, nil
}

func (r *Resolver) lookupIP(ctx context.Context, network, host string) ([]IPAddr, error) {
	if r.useGo() {
		ips, _, err := r.goLookupIPCNAMEOrder(ctx, network, host, hostLookupDNS, getSystemDNSConfig())
		return ips, err
	}
	var families uint64 // 0 は両方
	switch network {
	case "ip4":
		families = core.LookupIPv4
	case "ip6":
		families = core.LookupIPv6
	}
	return systemLookupIP(ctx, host, families)
}

// systemLookupIP は、機械の名前引き（サービス network：A と AAAA、全部のプログラムに一つの cache）に host の住所を問う。
// 仕事は net.NLIB の中で進み、答えが届くたびに netpoll の完了の待ち行列へ完了が置かれる。答えは RFC 6724 の 6 の順に
// 並べ替える。ctx の期限と取り消しは、答えの待ちに効く。
func systemLookupIP(ctx context.Context, host string, families uint64) ([]IPAddr, error) {
	var fd poll.FD
	if err := fd.Init(0, false, 0, 0); err != nil {
		return nil, newDNSError(err, host, "")
	}
	defer fd.Close()
	cq, key := fd.Key()
	task, err := core.Lookup(host, families, core.Handle(cq), key)
	if err != nil {
		return nil, newDNSError(err, host, "")
	}
	defer task.End()
	if done := ctx.Done(); done != nil {
		if d, ok := ctx.Deadline(); ok {
			fd.SetReadDeadline(d)
		}
		finished := make(chan struct{})
		defer close(finished)
		go func() {
			select {
			case <-done:
				fd.SetReadDeadline(aLongTimeAgo)
			case <-finished:
			}
		}()
	}
	var ips []core.IP
	status := uint64(core.LookupOK)
	for last := false; !last; {
		var a core.LookupAnswer
		_, err := fd.ReadReady(func() (int, error) {
			var err error
			a, err = task.Take()
			return 0, err
		})
		if err == poll.ErrDeadlineExceeded {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, newDNSError(mapErr(ctxErr), host, "")
			}
			return nil, newDNSError(errTimeout, host, "")
		}
		if err != nil {
			return nil, newDNSError(err, host, "")
		}
		if a.Status == core.LookupOK {
			ips = append(ips, a.Addresses...)
		} else if status == core.LookupOK || status == core.LookupNoData {
			status = a.Status
		}
		last = a.Last
	}
	if len(ips) > 0 {
		if net, err := netClass(); err == nil {
			core.NetSort(net, ips)
		}
		addrs := make([]IPAddr, len(ips))
		for i := range addrs {
			ip, zone := ipOf(ips[i])
			addrs[i] = IPAddr{IP: ip, Zone: zone}
		}
		return addrs, nil
	}
	switch status {
	case core.LookupCancelled:
		return nil, newDNSError(mapErr(ctx.Err()), host, "")
	case core.LookupTimeout:
		return nil, newDNSError(errTimeout, host, "")
	case core.LookupServFail, core.LookupRefused, core.LookupUnreachable, core.LookupResource:
		return nil, newDNSError(errServerTemporarilyMisbehaving, host, "")
	}
	return nil, newDNSError(errNoSuchHost, host, "")
}

func (r *Resolver) lookupPort(ctx context.Context, network, service string) (int, error) {
	return lookupPortMap(network, service)
}

func (r *Resolver) lookupCNAME(ctx context.Context, name string) (string, error) {
	return r.goLookupCNAME(ctx, name, hostLookupDNS, getSystemDNSConfig())
}

func (r *Resolver) lookupSRV(ctx context.Context, service, proto, name string) (string, []*SRV, error) {
	return r.goLookupSRV(ctx, service, proto, name)
}

func (r *Resolver) lookupMX(ctx context.Context, name string) ([]*MX, error) {
	return r.goLookupMX(ctx, name)
}

func (r *Resolver) lookupNS(ctx context.Context, name string) ([]*NS, error) {
	return r.goLookupNS(ctx, name)
}

func (r *Resolver) lookupTXT(ctx context.Context, name string) ([]string, error) {
	return r.goLookupTXT(ctx, name)
}

func (r *Resolver) lookupAddr(ctx context.Context, addr string) ([]string, error) {
	return r.goLookupPTR(ctx, addr, hostLookupDNS, getSystemDNSConfig())
}

// dnsReadConfig は、Go の DNS の client に、機械の名前引きが聞く server（n_net_resolvers）を教える。Nocturne に
// resolver の設定のファイルは無いので、名前は読まない。問いの時間と回数は、Go の DNS の client の既定。
func dnsReadConfig(string) *dnsConfig {
	conf := &dnsConfig{
		ndots:    1,
		timeout:  5 * time.Second,
		attempts: 2,
	}
	servers, err := core.NetResolvers()
	for _, server := range servers {
		ip, zone := ipOf(server.IP)
		host := ip.String()
		if zone != "" {
			host += "%" + zone
		}
		conf.servers = append(conf.servers, JoinHostPort(host, strconv.Itoa(int(server.Port))))
	}
	conf.err = err
	return conf
}
