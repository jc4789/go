// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"syscall"
	"unsafe"
)

// executable は、起動したイメージファイルの表示の完全なパスを返す。
// 自身のプロセスの "images" 問い合わせと起動ノード（sf->program）の子を突き合わせてファイル名を特定し、
// 特定できない場合は起動ノードのパスを返す。
func executable() (string, error) {
	s := core.StartupFrame()
	root, err := s.Program.Path()
	if err != nil || root == "" {
		return root, err
	}
	root = syscall.Clean(root)

	var progVol uint64
	if pinfo, _, err := s.Program.Info(); err == nil {
		progVol = pinfo.VolumeID
	}

	if s.Process != 0 {
		if imf, err := s.Process.Query("images"); err == nil && imf.Is(core.ProcessImagesSchema) {
			rec, count := imf.Records(unsafe.Sizeof(core.ProcessImage{}))
			if count > 0 {
				imgs := unsafe.Slice((*core.ProcessImage)(rec), count)
				if dir, derr := s.Program.Duplicate(core.StoreAccessRead | core.AccessCommon); derr == nil {
					f := newFile(dir, root)
					entries, _ := f.ReadDir(-1)
					f.Close()
					for _, img := range imgs {
						if progVol != 0 && img.VolumeID != progVol {
							continue
						}
						for _, e := range entries {
							if e.IsDir() {
								continue
							}
							if de, ok := e.(dirEntry); ok && de.fs.sys.NodeID == img.NodeID {
								if root[len(root)-1] == '\\' {
									return root + e.Name(), nil
								}
								return root + `\` + e.Name(), nil
							}
						}
					}
				}
			}
		}
	}
	return root, nil
}
