// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import "internal/nocturne/core"

// userFolder は、このアプリの利用者のフォルダー（core.UserFolder）。系の身元は ""（core.UserFolder は "C:\" を返す）。
func userFolder() string {
	folder, err := core.Text(core.UserFolder)
	if err != nil || folder == `C:\` {
		return ""
	}
	return folder
}
