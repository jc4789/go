// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package core

import (
	"errors"
	"internal/oserror"
)

// 標準ライブラリーのための手で書いた部分。ほかの文書（zcontract*_nocturne.go）は生成器 host/contract が契約
// nocturne.core から作る（Nocturne の ports/go/build.py contract）。syscall.Errno はこの Error の別名なので、契約の
// 関数が返す失敗はそのまま Go の移植できるパッケージ（os、net、io/fs）の誤りになる。

// Is は、結果コードが Go の移植できる誤りのどれに当たるか。
func (e Error) Is(target error) bool {
	switch target {
	case oserror.ErrPermission:
		return e == ErrDenied || e == ErrReadOnly
	case oserror.ErrExist:
		return e == ErrExists || e == ErrNotEmpty
	case oserror.ErrNotExist:
		return e == ErrNotFound
	case errors.ErrUnsupported:
		return e == ErrUnsupported
	}
	return false
}

// Temporary は、同じことをもう一度すれば通りうるか。
func (e Error) Temporary() bool {
	return e == ErrNotReady || e == ErrBusy || e.Timeout()
}

// Timeout は、期限を過ぎた失敗か。
func (e Error) Timeout() bool {
	return e == ErrTimeout
}

// Text は、出力の文（契約の out text：容量まで書き、全部の byte の数を返す）を全部受ける。fill は足りなければ要る大きさを
// 返すので、その大きさで呼び直す（呼ぶ間に長くなれば、もう一度）。
func Text(fill func(b []byte) (uint64, error)) (string, error) {
	var small [256]byte
	n, err := fill(small[:])
	if err != nil {
		return "", err
	}
	if n <= uint64(len(small)) {
		return string(small[:n]), nil
	}
	for {
		b := make([]byte, n)
		m, err := fill(b)
		if err != nil {
			return "", err
		}
		if m <= n {
			return string(b[:m]), nil
		}
		n = m
	}
}
