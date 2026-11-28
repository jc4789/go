// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"io"
	"internal/nocturne/core"
	"io/fs"
	"syscall"
)

// readdir lists the folder by path (FolderList), a batch of entries at a time.
func (file *File) readdir(n int, mode readdirMode) (names []string, dirents []DirEntry, infos []FileInfo, err error) {
	if file.kind != int(core.KindFolder) {
		return nil, nil, nil, &PathError{Op: "readdir", Path: file.name, Err: syscall.ENOTDIR}
	}
	var d *dirInfo
	for {
		d = file.dirinfo.Load()
		if d != nil {
			break
		}
		newD := new(dirInfo)
		if file.dirinfo.CompareAndSwap(nil, newD) {
			d = newD
			break
		}
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if n <= 0 {
		n = -1
	}
	for n != 0 {
		if d.pos >= d.n {
			listed, err := core.FolderList(file.path, d.entries[:], uint64(d.next))
			if err != nil {
				return names, dirents, infos, &PathError{Op: "readdir", Path: file.name, Err: err}
			}
			count := int(min(listed, uint64(len(d.entries))))
			d.pos, d.n = 0, count
			d.next += count
			if count == 0 {
				break
			}
		}
		e := &d.entries[d.pos]
		d.pos++
		if mode == readdirName {
			names = append(names, entryName(e))
		} else {
			// The info keeps its entry; the page is read over by the next listing.
			own := *e
			f := fileInfoFromEntry(&own, joinFolder(file.path, entryName(&own)))
			if mode == readdirDirEntry {
				dirents = append(dirents, dirEntry{f})
			} else {
				infos = append(infos, f)
			}
		}
		n--
	}

	if n > 0 && len(names)+len(dirents)+len(infos) == 0 {
		return nil, nil, nil, io.EOF
	}
	return names, dirents, infos, nil
}

type dirEntry struct {
	fs *fileStat
}

func (de dirEntry) Name() string            { return de.fs.Name() }
func (de dirEntry) IsDir() bool             { return de.fs.IsDir() }
func (de dirEntry) Type() FileMode          { return de.fs.Mode().Type() }
func (de dirEntry) Info() (FileInfo, error) { return de.fs, nil }

func (de dirEntry) String() string {
	return fs.FormatDirEntry(de)
}
