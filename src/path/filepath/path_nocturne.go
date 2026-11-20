// Copyright 2024 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath

import (
	"os"
	"strings"
	"syscall"
)

// HasPrefix exists for historical compatibility and should not be used.
//
// Deprecated: HasPrefix does not respect path boundaries and
// does not ignore case when required.
func HasPrefix(p, prefix string) bool {
	if strings.HasPrefix(p, prefix) {
		return true
	}
	return strings.HasPrefix(strings.ToLower(p), strings.ToLower(prefix))
}

func splitList(path string) []string {
	if path == "" {
		return []string{}
	}
	return strings.Split(path, string(ListSeparator))
}

// abs completes path as the system does: in the current folder, with "."
// and ".." resolved.
func abs(path string) (string, error) {
	return syscall.FullPath(path), nil
}

func join(elem []string) string {
	var b strings.Builder
	var lastChar byte
	for _, e := range elem {
		switch {
		case b.Len() == 0:
			// The first element that is not empty goes in as it is.
		case lastChar == ':':
			// After a drive alone the path stays in the current folder:
			// Join(`C:`, `f`) is `C:f`, Join(`C:`, `\f`) is `C:\f`.
		case !os.IsPathSeparator(lastChar):
			b.WriteByte(Separator)
			lastChar = Separator
		}
		if len(e) > 0 {
			b.WriteString(e)
			lastChar = e[len(e)-1]
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return Clean(b.String())
}

// sameWord compares names as the system does, without case.
func sameWord(a, b string) bool {
	return strings.EqualFold(a, b)
}
