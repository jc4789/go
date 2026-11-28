// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build nocturne

package x509

import "internal/nocturne/core"

// Nocturne が信じるルート証明書は、系の証明書のフォルダー（core.CertificatesFolder）の文書。SSL_CERT_FILE と
// SSL_CERT_DIR がほかを名指す。
var certFiles []string

var certDirectories = certificatesFolder()

func certificatesFolder() []string {
	folder, err := core.Text(core.CertificatesFolder)
	if err != nil || folder == "" {
		return nil
	}
	return []string{folder}
}

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	return nil, nil
}
