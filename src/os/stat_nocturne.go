// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/filepathlite"
	"internal/nocturne/core"
	"syscall"
)

// statHandle は、ノードかファイル h の FileInfo（問い "info"）。name は見せる名前。
func statHandle(h core.Handle, name string) (*fileStat, error) {
	info, f, err := h.Info()
	if err != nil {
		return nil, err
	}
	typ := f.Text(info.Type)
	return newFileStat(name, typ, info.Size, info.Modified,
		&syscall.Node{Type: typ, VolumeID: info.VolumeID, NodeID: info.NodeID, Created: info.Created}), nil
}

// Stat は、開いたファイルの FileInfo。
func (f *File) Stat() (FileInfo, error) {
	if f == nil {
		return nil, ErrInvalid
	}
	switch f.kind {
	case fileNull, fileLog:
		return &fileStat{name: f.name, mode: ModeDevice | ModeCharDevice | 0o666}, nil
	case fileChannel:
		return &fileStat{name: f.name, mode: ModeNamedPipe | 0o666}, nil
	}
	fs, err := statHandle(core.Handle(f.pfd.Sysfd), filepathlite.Base(f.name))
	if err != nil {
		return nil, &PathError{Op: "stat", Path: f.name, Err: err}
	}
	return fs, nil
}

// statNolog は Stat の実装。権利は問いだけを求めるので、起動のためにだけ開けるノード（ほかのプログラム）も問える。
func statNolog(name string) (FileInfo, error) {
	if name == DevNull {
		return &fileStat{name: DevNull, mode: ModeDevice | ModeCharDevice | 0o666}, nil
	}
	h, err := syscall.Open(name, core.AccessQuery, nil)
	if err != nil {
		return nil, &PathError{Op: "stat", Path: name, Err: err}
	}
	defer h.Close()
	fs, err := statHandle(h, filepathlite.Base(name))
	if err != nil {
		return nil, &PathError{Op: "stat", Path: name, Err: err}
	}
	return fs, nil
}

// lstatNolog：Nocturne はリンクを持たないので、Stat と同じ。
func lstatNolog(name string) (FileInfo, error) {
	fi, err := statNolog(name)
	if e, ok := err.(*PathError); ok {
		e.Op = "lstat"
	}
	return fi, err
}
