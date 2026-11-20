// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !nocturne

package runtime

import "unsafe"

// writeErrStream writes the runtime's own messages (writeErrData) to
// descriptor 2. On Nocturne they go to the app's log stream, whose handle
// number its launch gives (os_nocturne.go).
//
//go:nosplit
func writeErrStream(p unsafe.Pointer, n int32) {
	write(2, p, n)
}
