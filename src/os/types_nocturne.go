// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"syscall"
	"time"
)

// fileStat は、Stat と Readdir の FileInfo。
type fileStat struct {
	name    string
	size    int64
	mode    FileMode
	modTime time.Time
	sys     *syscall.Node
}

func (fs *fileStat) Size() int64        { return fs.size }
func (fs *fileStat) Mode() FileMode     { return fs.mode }
func (fs *fileStat) ModTime() time.Time { return fs.modTime }

func (fs *fileStat) Sys() any {
	if fs.sys == nil {
		return nil
	}
	return fs.sys
}

// sameFile は、二つの FileInfo が同じ物か：変わらない (volume_id, node_id) の組で比べる。
func sameFile(fs1, fs2 *fileStat) bool {
	return fs1.sys != nil && fs2.sys != nil && fs1.sys.VolumeID == fs2.sys.VolumeID && fs1.sys.NodeID == fs2.sys.NodeID
}

// atime：Nocturne は読んだ時刻を持たない。
func atime(fi FileInfo) time.Time {
	return fi.ModTime()
}
