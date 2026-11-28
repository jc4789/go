// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package net

import (
	"context"
	"internal/nocturne/core"
	"time"
)

// Nocturne は住所を機械の resolver で引く（core.NetResolve：A と AAAA、全部のアプリに一つの cache。答えは RFC 6724 の
// 6 の順）。ほかの記録は Go の DNS の client が同じ server へ問う（dnsReadConfig）。PreferGo か Dial のある Resolver の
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
	var families core.DnsFamily // 空なら両方
	switch network {
	case "ip4":
		families = core.DnsFamilyIpv4
	case "ip6":
		families = core.DnsFamilyIpv6
	}
	return systemLookupIP(ctx, host, families)
}

// systemLookupIP はシステムの resolver に host の住所を問う。ctx が取り消されると、取り消しのチャネルの片方を閉じて
// 問いの待ちを終わらせる（core.NetResolve の cancel）。
func systemLookupIP(ctx context.Context, host string, families core.DnsFamily) ([]IPAddr, error) {
	var cancel []core.Handle
	if done := ctx.Done(); done != nil {
		watched, closer, err := core.ChannelPair()
		if err != nil {
			return nil, newDNSError(err, host, "")
		}
		defer core.HandleClose(core.Handle(watched))
		finished := make(chan struct{})
		closed := make(chan struct{})
		go func() {
			select {
			case <-done:
			case <-finished:
			}
			core.HandleClose(core.Handle(closer))
			close(closed)
		}()
		defer func() {
			close(finished)
			<-closed
		}()
		cancel = []core.Handle{core.Handle(watched)}
	}
	var result core.DnsResult
	var ips []core.NetIp
	n, err := core.NetResolve(host, families, nil, core.ClockNever, cancel, nil, &result)
	for err == nil && n > uint64(len(ips)) {
		ips = make([]core.NetIp, n)
		n, err = core.NetResolve(host, families, nil, core.ClockNever, cancel, ips, &result)
	}
	if err == nil && n > 0 {
		addrs := make([]IPAddr, n)
		for i := range addrs {
			ip, zone := ipOf(ips[i])
			addrs[i] = IPAddr{IP: ip, Zone: zone}
		}
		return addrs, nil
	}
	switch {
	case err == core.ErrCancelled || result.Status == core.DnsStatusCancelled:
		return nil, newDNSError(mapErr(ctx.Err()), host, "")
	case err == nil, err == core.ErrNotFound, result.Status == core.DnsStatusFormat,
		result.Status == core.DnsStatusNxdomain, result.Status == core.DnsStatusNodata:
		return nil, newDNSError(errNoSuchHost, host, "")
	case err == core.ErrTimeout || result.Status == core.DnsStatusTimeout:
		return nil, newDNSError(errTimeout, host, "")
	case result.Status == core.DnsStatusServfail, result.Status == core.DnsStatusUnreachable,
		result.Status == core.DnsStatusResource:
		return nil, newDNSError(errServerTemporarilyMisbehaving, host, "")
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

// dnsReadConfig は Go の DNS の client にシステムの resolver を教える：機械の DNS の server（core.NetDnsServers、port
// 53）。Nocturne に resolver の文書は無いので、名前は読まない。
func dnsReadConfig(string) *dnsConfig {
	conf := &dnsConfig{
		ndots:    1,
		timeout:  5 * time.Second,
		attempts: 2,
	}
	servers, err := netList(core.NetDnsServers)
	for _, server := range servers {
		ip, zone := ipOf(server.Ip)
		host := ip.String()
		if zone != "" {
			host += "%" + zone
		}
		conf.servers = append(conf.servers, JoinHostPort(host, "53"))
	}
	if err != nil || len(conf.servers) == 0 {
		conf.servers = defaultNS
	}
	return conf
}
