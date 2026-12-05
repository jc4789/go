// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import "internal/nocturne/core"

// executable は、起動したノード（loads の型）の表示の完全なパス。
func executable() (string, error) {
	return core.StartupFrame().Program.Path()
}
