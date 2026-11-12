// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

// hostname returns the setting HOSTNAME; a Nocturne machine has no name
// of its own otherwise.
func hostname() (name string, err error) {
	if name = Getenv("HOSTNAME"); name != "" {
		return name, nil
	}
	return "nocturne", nil
}
