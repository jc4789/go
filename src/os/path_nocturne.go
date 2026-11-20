// Copyright 2011 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "internal/filepathlite"

const (
	PathSeparator     = filepathlite.Separator     // OS-specific path separator
	PathListSeparator = filepathlite.ListSeparator // OS-specific path list separator
)

// IsPathSeparator reports whether c is a directory separator character.
func IsPathSeparator(c uint8) bool {
	return filepathlite.IsPathSeparator(c)
}
