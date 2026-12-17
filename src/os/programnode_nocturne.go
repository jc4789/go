// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "internal/nocturne/core"

// プログラムのデータ、キャッシュ、一時のファイルは、そのプログラムのノードの下の、その型のノードにある（Nocturne の
// docs/userland.md の 2.2）。意味を決めるのは型で、名前ではない。

// programNodeNames は、型のノードが無い時に作る名前（docs/userland.md の 2.2 の例）。
var programNodeNames = map[string]string{
	"node_data":  "programdata",
	"node_cache": "cache",
	"node_temp":  "tmp",
}

// programNode は、起動したプログラムのノードの直の子で、型が typ のノードの完全なパス。無ければ作る。
func programNode(typ string) (string, error) {
	program := core.StartupFrame().Program
	root, err := program.Path()
	if err != nil {
		return "", NewSyscallError("path", err)
	}
	dir, err := program.Duplicate(core.StoreAccessRead | core.AccessCommon)
	if err != nil {
		return "", &PathError{Op: "open", Path: root, Err: err}
	}
	f := newFile(dir, root)
	defer f.Close()
	entries, _ := f.ReadDir(-1)
	for _, e := range entries {
		if e.(dirEntry).fs.sys.Type == typ {
			return root + `\` + e.Name(), nil
		}
	}
	name := programNodeNames[typ]
	h, err := program.Open(name, core.AccessQuery, core.StoreOpenFrame(core.StoreOpenCreate, typ))
	if err != nil {
		return "", &PathError{Op: "mkdir", Path: root + `\` + name, Err: err}
	}
	h.Close()
	return root + `\` + name, nil
}
