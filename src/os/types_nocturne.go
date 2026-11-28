// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"syscall"
	"time"
)

// A fileStat is the implementation of FileInfo returned by Stat and Lstat.
type fileStat struct {
	name    string
	path    string // full path; "" for a handle not opened by name
	size    int64
	mode    FileMode
	modTime time.Time
	sys     any
}

func (fs *fileStat) Size() int64        { return fs.size }
func (fs *fileStat) Mode() FileMode     { return fs.mode }
func (fs *fileStat) ModTime() time.Time { return fs.modTime }
func (fs *fileStat) Sys() any           { return fs.sys }

// Nocturne has no links: two stats are the same file when they name the
// same entry, whatever the spelling of the paths.
func sameFile(fs1, fs2 *fileStat) bool {
	e1, ok1 := fs1.sys.(*syscall.Entry)
	e2, ok2 := fs2.sys.(*syscall.Entry)
	if ok1 && ok2 {
		return e1.Id == e2.Id
	}
	return fs1.path != "" && fs1.path == fs2.path
}
