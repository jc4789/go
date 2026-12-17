// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package user

import "syscall"

// Nocturne のプロセスは利用者の身元を持たない：どの利用者が起動したかで、プログラムに渡すハンドルは変わらず、権利は
// ハンドルだけで決まる（Nocturne の docs/userland.md の 3）。利用者と群を引く口は無い。

func init() {
	userImplemented = false
	groupImplemented = false
	groupListImplemented = false
}

var (
	// unused variables (in this implementation)
	// modified during test to exercise code paths in the cgo implementation.
	userBuffer  = 0
	groupBuffer = 0
)

func current() (*User, error) {
	return nil, syscall.ENOTSUP
}

func lookupUser(username string) (*User, error) {
	return nil, syscall.ENOTSUP
}

func lookupUserId(uid string) (*User, error) {
	return nil, syscall.ENOTSUP
}

func lookupGroup(groupname string) (*Group, error) {
	return nil, syscall.ENOTSUP
}

func lookupGroupId(string) (*Group, error) {
	return nil, syscall.ENOTSUP
}

func listGroups(*User) ([]string, error) {
	return nil, syscall.ENOTSUP
}
