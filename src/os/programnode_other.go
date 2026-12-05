// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !nocturne

package os

// programNode is only called for GOOS=nocturne.
func programNode(typ string) (string, error) { return "", nil }
