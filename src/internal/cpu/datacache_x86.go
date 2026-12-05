// Copyright 2025 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build 386 || amd64

package cpu

// DataCacheSizes returns the size of each data cache from lowest
// level in the hierarchy to highest.
//
// Unlike other parts of this package's public API, it is not safe
// to reference early in runtime initialization because it allocates.
// It's intended for testing only.
func DataCacheSizes() []uintptr {
	maxFunctionInformation, _, _, _ := cpuid(0, 0)
	if maxFunctionInformation < 1 {
		return nil
	}
	// CPUID Fn8000_001D（Fn8000_0001_ECX[22] TopologyExtensions を持つ時）と葉 4 は、同じ欄の並びでキャッシュを
	// 一つずつ申告する（AMD64 APM 3 巻の E.4.15、Intel SDM の CPUID の葉 4）。どちらの葉を読むかは申告で決める。
	if maxExtended, _, _, _ := cpuid(0x80000000, 0); maxExtended >= 0x8000001D {
		if _, _, ecx, _ := cpuid(0x80000001, 0); ecx&(1<<22) != 0 {
			return cacheParameters(0x8000001D)
		}
	}
	if maxFunctionInformation >= 4 {
		return cacheParameters(4)
	}
	return nil
}

func extractBits(arg uint32, l int, r int) uint32 {
	if l > r {
		panic("bad bit range")
	}
	return (arg >> l) & ((1 << (r - l + 1)) - 1)
}

// cacheParameters は、キャッシュの申告の葉 leaf を、副葉 0 から種類 0 が返るまで読む。
func cacheParameters(leaf uint32) []uintptr {
	const (
		dataCache    = 1
		unifiedCache = 3
	)
	var caches []uintptr
	for i := uint32(0); ; i++ {
		eax, ebx, ecx, _ := cpuid(leaf, i)

		cacheType := eax & 0x1F // EAX[4:0]
		if cacheType == 0 {
			break
		}
		if cacheType != dataCache && cacheType != unifiedCache {
			continue
		}
		level := extractBits(eax, 5, 7)

		lineSize := uint64(extractBits(ebx, 0, 11) + 1)
		partitions := uint64(extractBits(ebx, 12, 21) + 1)
		ways := uint64(extractBits(ebx, 22, 31) + 1)
		sets := uint64(ecx) + 1
		if eax&(1<<9) != 0 { // 全部の way を持つキャッシュの ECX は意味を持たない
			sets = 1
		}
		caches = append(caches, uintptr(ways*partitions*lineSize*sets))

		if level != uint32(len(caches)) {
			panic("expected levels to be in order and for there to be one data/unified cache per level")
		}
	}
	return caches
}
