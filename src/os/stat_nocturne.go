// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import (
	"internal/bytealg"
	"internal/filepathlite"
	"internal/nocturne/core"
	"syscall"
	"time"
)

// entryName is the name of the entry (the rest of the field is 0).
func entryName(e *core.Entry) string {
	n := bytealg.IndexByte(e.Name[:], 0)
	if n < 0 {
		n = len(e.Name)
	}
	return string(e.Name[:n])
}

// fileInfoFromEntry describes the entry at full path path. Nocturne
// entries have no permission bits; the mode shows what an app may do.
func fileInfoFromEntry(e *core.Entry, path string) *fileStat {
	name := entryName(e)
	if name == "" {
		name = filepathlite.Base(path)
	}
	fs := &fileStat{
		name:    name,
		path:    path,
		size:    int64(e.Size),
		modTime: time.Unix(e.Modified, int64(e.ModifiedNs)),
		sys:     e,
	}
	switch e.Kind {
	case core.KindFolder:
		fs.mode = ModeDir | 0777
		fs.size = 0
	case core.KindDevice:
		fs.mode = ModeDevice | 0666
	default:
		fs.mode = 0666
	}
	return fs
}

func joinFolder(folder, name string) string {
	if folder != "" && IsPathSeparator(folder[len(folder)-1]) {
		return folder + name
	}
	return folder + string(PathSeparator) + name
}

// statNolog implements Stat for Nocturne.
func statNolog(name string) (FileInfo, error) {
	if name == DevNull {
		return &fileStat{name: DevNull, path: DevNull, mode: ModeDevice | ModeCharDevice | 0666}, nil
	}
	full, err := syscall.FullPath(name)
	if err != nil {
		return nil, &PathError{Op: "stat", Path: name, Err: err}
	}
	e := new(core.Entry)
	if err := core.EntryInfo(full, e); err != nil {
		return nil, &PathError{Op: "stat", Path: name, Err: err}
	}
	return fileInfoFromEntry(e, filepathlite.Clean(full)), nil
}

// lstatNolog implements Lstat for Nocturne, which has no links.
func lstatNolog(name string) (FileInfo, error) {
	fi, err := statNolog(name)
	if err != nil {
		err.(*PathError).Op = "lstat"
	}
	return fi, err
}

// For testing.
func atime(fi FileInfo) time.Time {
	return fi.ModTime()
}
