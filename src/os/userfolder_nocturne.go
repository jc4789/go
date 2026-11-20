// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import "syscall"

// userFolder is this app's user's folder, or "" for the system's identity.
func userFolder() string { return syscall.UserFolder() }
