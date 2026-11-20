// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !nocturne

package os

// userFolder is only called for GOOS=nocturne.
func userFolder() string { return "" }
