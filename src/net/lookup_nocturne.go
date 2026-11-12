// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"context"
	"internal/strconv"
	"net/netip"
	"sync/atomic"
	"syscall"
	"time"
)

// Nocturne は住所をサービス network で引く（NetResolve：A と AAAA、全部のアプリに一つの cache）。ほかの記録は Go の
// DNS の client が同じ resolver へ問う（dnsReadConfig）。PreferGo か Dial のある Resolver の引きも全部そちら。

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
	families := uint32(0)
	switch network {
	case "ip4":
		families = syscall.DNS_FAMILY_IPV4
	case "ip6":
		families = syscall.DNS_FAMILY_IPV6
	}
	return systemLookupIP(ctx, host, families)
}

// systemLookupIP はシステムの resolver に host の住所を問い、RFC 6724 の 6 の順に並べる（送りの元は NetSource）。
// ctx が取り消されると、問いの待ちを語 stop で起こす。
func systemLookupIP(ctx context.Context, host string, families uint32) ([]IPAddr, error) {
	stop := new(uint32)
	if done := ctx.Done(); done != nil {
		finished := make(chan struct{})
		defer close(finished)
		go func() {
			select {
			case <-done:
				atomic.StoreUint32(stop, 1)
				syscall.WakeAddress(stop, 0)
			case <-finished:
			}
		}()
	}
	ips, res, err := syscall.NetResolve(host, families, stop)
	if err == nil && len(ips) > 0 {
		addrs := make([]IPAddr, len(ips))
		sources := make([]netip.Addr, len(ips))
		for i := range ips {
			ip, zone := ipOf(ips[i])
			addrs[i] = IPAddr{IP: ip, Zone: zone}
			// 経路の無い宛先は送りの元が無い（RFC 6724 の規則 1 が後ろへ回す）
			if source, _, err := syscall.NetSource(&ips[i]); err == nil {
				sources[i] = addrOf(source)
			}
		}
		sortByRFC6724withSrcs(addrs, sources)
		return addrs, nil
	}
	switch {
	case res.Status == syscall.DNS_CANCELLED:
		return nil, newDNSError(mapErr(ctx.Err()), host, "")
	case res.Status == syscall.DNS_FORMAT:
		return nil, newDNSError(errNoSuchHost, host, "")
	case res.Status == syscall.DNS_OK, res.Status == syscall.DNS_NXDOMAIN, res.Status == syscall.DNS_NODATA:
		return nil, newDNSError(errNoSuchHost, host, "")
	case res.Status == syscall.DNS_TIMEOUT, err == syscall.ERR_TIMEOUT:
		return nil, newDNSError(errTimeout, host, "")
	case res.Status == syscall.DNS_SERVFAIL, res.Status == syscall.DNS_UNREACHABLE,
		res.Status == syscall.DNS_RESOURCE:
		return nil, newDNSError(errServerTemporarilyMisbehaving, host, "")
	}
	if err == nil {
		err = errServerMisbehaving
	}
	return nil, newDNSError(err, host, "")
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

// dnsReadConfig は Go の DNS の client にシステムの resolver を教える：サービス network が聞く server。Nocturne に
// resolver の文書は無いので、名前は読まない。
func dnsReadConfig(string) *dnsConfig {
	conf := &dnsConfig{
		ndots:    1,
		timeout:  5 * time.Second,
		attempts: 2,
	}
	servers, err := syscall.NetworkResolvers()
	for _, server := range servers {
		ip, zone := ipOf(server.IP)
		host := ip.String()
		if zone != "" {
			host += "%" + zone
		}
		conf.servers = append(conf.servers, JoinHostPort(host, strconv.Itoa(int(server.Port))))
	}
	if err != nil || len(conf.servers) == 0 {
		conf.servers = defaultNS
	}
	return conf
}
