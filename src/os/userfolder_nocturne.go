// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import "syscall"

// userFolder is this app's user's folder, or "" for the system's identity.
func userFolder() string { return syscall.UserFolder() }
