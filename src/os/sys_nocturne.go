// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

// hostname returns the setting HOSTNAME; a Nocturne machine has no name
// of its own otherwise.
func hostname() (name string, err error) {
	if name = Getenv("HOSTNAME"); name != "" {
		return name, nil
	}
	return "nocturne", nil
}
