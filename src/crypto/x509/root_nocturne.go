// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build nocturne

package x509

// Possible certificate files; stop after finding one. Nocturne keeps the
// roots it trusts, the ones its browser trusts, in C:\Nocturne\Certificates.
// SSL_CERT_FILE and SSL_CERT_DIR name others.
var certFiles = []string{
	`C:\Nocturne\Certificates\ca-bundle.crt`,
}

var certDirectories []string

func (c *Certificate) systemVerify(opts *VerifyOptions) (chains [][]*Certificate, err error) {
	return nil, nil
}
