// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

// Nocturne の網は IPv4 と IPv6。両方の族の socket（族が NET_ANY）は IPv4 の相手に IPv4 の住所のまま届く。
func (p *ipStackCapabilities) probe() {
	p.ipv4Enabled = true
	p.ipv6Enabled = true
	p.ipv4MappedIPv6Enabled = true
}
