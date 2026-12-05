// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package web

import (
	"errors"
	"internal/nocturne/core"
)

// file の URL と完全なパス（C:\Users\a）の変換は、中核のライブラリーの n_path_from_url（RFC 8089）が字の上で行う。ほかの
// 機械の名前は無いので、host は空か localhost だけ。
func convertFileURLPath(host, path string) (string, error) {
	if len(path) == 0 || path[0] != '/' {
		return "", errNotAbsolute
	}
	switch host {
	case "", "localhost":
	default:
		return "", errors.New("file の URL がほかの機械を名指している")
	}
	p, err := core.PathFromURL("file://" + path)
	if err != nil {
		return "", errors.New("file の URL が完全なパスを名指していない")
	}
	return p, nil
}
