// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"encoding/binary"
	"math/bits"
)

// blake3Sum256 は data の BLAKE3 の 256 bit のハッシュ（BLAKE3 の仕様の hash の方式。出力は根の節の最初の 32 byte）。
// NOS の前向きの CFI の識別子（Nocturne の docs/nocturne-native-abi.md の §0）を作るのに使う。
func blake3Sum256(data []byte) [32]byte {
	const chunkBytes = 1024
	var stack [][8]uint32 // 葉から作った、まだ組にしていない部分木の連鎖の値（右端の道）
	chunk := uint64(0)
	for len(data) > chunkBytes {
		cv := blake3Chunk(data[:chunkBytes], chunk, 0)
		chunk++
		// 終えた部分木の数の bit が 0 になる所まで、左の兄弟と組にする。
		for total := chunk; total&1 == 0; total >>= 1 {
			cv = blake3Parent(stack[len(stack)-1], cv, 0)
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, cv)
		data = data[chunkBytes:]
	}
	var out [32]byte
	if len(stack) == 0 {
		cv := blake3Chunk(data, chunk, blake3Root)
		for i, w := range cv {
			binary.LittleEndian.PutUint32(out[4*i:], w)
		}
		return out
	}
	cv := blake3Chunk(data, chunk, 0)
	for len(stack) > 1 {
		cv = blake3Parent(stack[len(stack)-1], cv, 0)
		stack = stack[:len(stack)-1]
	}
	cv = blake3Parent(stack[0], cv, blake3Root)
	for i, w := range cv {
		binary.LittleEndian.PutUint32(out[4*i:], w)
	}
	return out
}

const (
	blake3ChunkStart = 1 << 0
	blake3ChunkEnd   = 1 << 1
	blake3ParentNode = 1 << 2
	blake3Root       = 1 << 3
)

var blake3IV = [8]uint32{0x6A09E667, 0xBB67AE85, 0x3C6EF372, 0xA54FF53A, 0x510E527F, 0x9B05688C, 0x1F83D9AB, 0x5BE0CD19}

var blake3Permutation = [16]int{2, 6, 3, 10, 7, 0, 4, 13, 1, 11, 12, 5, 9, 14, 15, 8}

// blake3Chunk は、一つの chunk（1024 byte まで）の連鎖の値。extra は ROOT の旗（chunk が一つだけの時）。
func blake3Chunk(chunk []byte, counter uint64, extra uint32) [8]uint32 {
	cv := blake3IV
	blocks := max((len(chunk)+63)/64, 1)
	for i := 0; i < blocks; i++ {
		var block [64]byte
		n := copy(block[:], chunk[min(64*i, len(chunk)):])
		flags := uint32(0)
		if i == 0 {
			flags |= blake3ChunkStart
		}
		if i == blocks-1 {
			flags |= blake3ChunkEnd | extra
		}
		cv = blake3Compress(cv, &block, counter, uint32(n), flags)
	}
	return cv
}

// blake3Parent は、左と右の子の連鎖の値を持つ親の節の連鎖の値。
func blake3Parent(left, right [8]uint32, extra uint32) [8]uint32 {
	var block [64]byte
	for i := range 8 {
		binary.LittleEndian.PutUint32(block[4*i:], left[i])
		binary.LittleEndian.PutUint32(block[32+4*i:], right[i])
	}
	return blake3Compress(blake3IV, &block, 0, 64, blake3ParentNode|extra)
}

func blake3Compress(cv [8]uint32, block *[64]byte, counter uint64, blockLen, flags uint32) [8]uint32 {
	var m [16]uint32
	for i := range m {
		m[i] = binary.LittleEndian.Uint32(block[4*i:])
	}
	v := [16]uint32{cv[0], cv[1], cv[2], cv[3], cv[4], cv[5], cv[6], cv[7],
		blake3IV[0], blake3IV[1], blake3IV[2], blake3IV[3], uint32(counter), uint32(counter >> 32), blockLen, flags}
	g := func(a, b, c, d int, x, y uint32) {
		v[a] += v[b] + x
		v[d] = bits.RotateLeft32(v[d]^v[a], -16)
		v[c] += v[d]
		v[b] = bits.RotateLeft32(v[b]^v[c], -12)
		v[a] += v[b] + y
		v[d] = bits.RotateLeft32(v[d]^v[a], -8)
		v[c] += v[d]
		v[b] = bits.RotateLeft32(v[b]^v[c], -7)
	}
	for round := range 7 {
		g(0, 4, 8, 12, m[0], m[1])
		g(1, 5, 9, 13, m[2], m[3])
		g(2, 6, 10, 14, m[4], m[5])
		g(3, 7, 11, 15, m[6], m[7])
		g(0, 5, 10, 15, m[8], m[9])
		g(1, 6, 11, 12, m[10], m[11])
		g(2, 7, 8, 13, m[12], m[13])
		g(3, 4, 9, 14, m[14], m[15])
		if round < 6 {
			var p [16]uint32
			for i, j := range blake3Permutation {
				p[i] = m[j]
			}
			m = p
		}
	}
	var out [8]uint32
	for i := range out {
		out[i] = v[i] ^ v[i+8]
	}
	return out
}

// nosCFIIdentifier は、関数の型の N! の符号化 typ（f( 引数 ) 修飾 -> 結果）の前向きの CFI の識別子：BLAKE3-256 の先頭の
// 8 byte（little endian）。0 と 2^63（2 の補数が自分と同じ値）は bit 0 を反転する（docs/nocturne-native-abi.md の §0）。
func nosCFIIdentifier(typ string) uint64 {
	sum := blake3Sum256([]byte(typ))
	id := binary.LittleEndian.Uint64(sum[:8])
	if id == 0 || id == 1<<63 {
		id ^= 1
	}
	return id
}
