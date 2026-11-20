// Copyright 2013 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package user

import (
	"os"
	"path/filepath"
	"syscall"
)

// The accounts service owns the users. Current describes this app's user by
// their folder (C:\Users\<name>); Lookup and the group calls are not supported.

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
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	name := filepath.Base(home)
	return &User{Uid: "0", Gid: "0", Username: name, Name: name, HomeDir: home}, nil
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
