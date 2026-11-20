// Copyright 2011 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package exec

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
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

// lookPath finds a program as Nocturne's launchers do: a bare name in the
// system's folder, then in each app's folder of C:\Programs; there is no
// PATH. Any other name is in the current folder, or complete.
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
	path, err := syscall.FindProgram(file)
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
