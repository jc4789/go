// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build nocturne

package x509

// Nocturne のルート証明書は system の型のノードの公開の中身にある（Nocturne の docs/userland.md の 3.4）が、その中の
// 置き場と、それを読む口を OS の API はまだ決めていない。根は、プロセスの中の環境の SSL_CERT_FILE と SSL_CERT_DIR が
// 名指す物だけ。
var certFiles []string

var certDirectories []string

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	return nil, nil
}
