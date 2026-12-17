// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package exec

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrNotFound is the error resulting if a path search failed to find an executable file.
var ErrNotFound = errors.New("executable file not found")

// findExecutable は、file が起動できる物か：プログラムのノード（loads の型）か、その中のファイル。Nocturne のファイルは
// 許可の bit を持たず、起動できるかは、起動の時にノードの型で決まる。
func findExecutable(file string) error {
	_, err := os.Stat(file)
	return err
}

// lookPath は、プログラムを探す。区切りを持つ名前は、今のフォルダーの中か完全なパス。区切りを持たない名前は、登録された
// コマンド（Nocturne の docs/userland.md の 3.3）の名前だが、それを引く口を OS の API はまだ持たないので、見つからない。
// PATH は無い。
func lookPath(file string) (string, error) {
	if err := validateLookPath(filepath.Clean(file)); err != nil {
		return "", &Error{file, err}
	}
	if filepath.Base(file) == file {
		return "", &Error{file, ErrNotFound}
	}
	if err := findExecutable(file); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = ErrNotFound
		}
		return "", &Error{file, err}
	}
	return file, nil
}

// lookExtensions：Nocturne は起動できる物を拡張子で決めない。
func lookExtensions(path, dir string) (string, error) {
	return path, nil
}
