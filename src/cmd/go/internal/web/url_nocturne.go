// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package web

import (
	"errors"
	"path/filepath"
)

// Nocturne の完全なパスはドライブ文字で始まり（C:\Users\a）、file の URL はそれを file:///C:/Users/a と書く
// （urlFromFilePath）。ほかの機械の名前（UNC）は無いので、host は空か localhost だけ。
func convertFileURLPath(host, path string) (string, error) {
	if len(path) == 0 || path[0] != '/' {
		return "", errNotAbsolute
	}
	switch host {
	case "", "localhost":
	default:
		return "", errors.New("file の URL がほかの機械を名指している")
	}
	path = filepath.FromSlash(path[1:])
	if filepath.VolumeName(path) == "" {
		return "", errors.New("file の URL にドライブ文字が無い")
	}
	return path, nil
}
