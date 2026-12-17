// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package web

var urlTests = []struct {
	url          string
	filePath     string
	canonicalURL string // 空なら url と同じ
	wantErr      string
}{
	{
		url:      `file:///C:/Users/User/a.txt`,
		filePath: `C:\Users\User\a.txt`,
	},
	{
		url:          `file://localhost/C:/Users/User/a.txt`,
		filePath:     `C:\Users\User\a.txt`,
		canonicalURL: `file:///C:/Users/User/a.txt`,
	},
	{
		url:     `file://host.example.com/C:/a.txt`,
		wantErr: "file の URL がほかの機械を名指している",
	},
	{
		url:     `file:///Users/User/a.txt`,
		wantErr: "file の URL が完全なパスを名指していない",
	},
}
