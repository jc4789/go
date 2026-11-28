// Copyright 2011 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package exec

import (
	"errors"
	"internal/nocturne/core"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrNotFound is the error resulting if a path search failed to find an executable file.
var ErrNotFound = errors.New("program not found")

// findExecutable accepts any document: Nocturne documents have no
// permission bits, and the launcher checks that it is a program.
func findExecutable(file string) error {
	d, err := os.Stat(file)
	if err != nil {
		return err
	}
	if d.IsDir() {
		return fs.ErrPermission
	}
	return nil
}

// lookPath は、Nocturne のランチャーと同じくプログラムを探す：フォルダーを持たない名前は、パッケージが宣言する
// コマンドの名前（core.FindProgram）で、PATH は無い。ほかの名前は今のフォルダーの中か、完全なパス。
func lookPath(file string) (string, error) {
	if err := validateLookPath(filepath.Clean(file)); err != nil {
		return "", &Error{file, err}
	}
	if filepath.Base(file) != file {
		if err := findExecutable(file); err != nil {
			return "", &Error{file, err}
		}
		return file, nil
	}
	path, err := core.Text(func(b []byte) (uint64, error) { return core.FindProgram(file, b) })
	if err != nil {
		return "", &Error{file, ErrNotFound}
	}
	return path, nil
}

// lookExtensions is a no-op on non-Windows platforms, since
// they do not restrict executables to specific extensions.
func lookExtensions(path, dir string) (string, error) {
	return path, nil
}
