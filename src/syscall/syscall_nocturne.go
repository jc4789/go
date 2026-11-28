// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

// Nocturne の syscall。Nocturne は UNIX ではない：資源は型付きのハンドルで、文書とフォルダーは完全なパスで名指し、
// 位置を指定して読み書きする（共有のカーソルは無い）。チャネルはメッセージを運び、アプリは引き渡すハンドルの表で起動し、
// アプリのハンドルで止める。シグナルは無い。
//
// OS の関数は、生成器が契約 nocturne.core から作った internal/nocturne/core（標準ライブラリーの中）と nocturne/core
// （ほかのプログラム。Nocturne の docs/contract.md の 7.4）が持つ。ここにあるのは、Go の移植できるパッケージがどの OS
// にも求める名前（Errno、E* と O_* の値、Getpid、Getwd、Chdir、Mkdir、標準の流れ）と、パスの書き方と、生成した
// バインディングが C の関数を呼ぶ口（CallFrame、RawCallFrame、CallbackCallFrame、CallbackEntry）だけ。

package syscall

import (
	"internal/nocturne/core"
	"unsafe"
)

const ImplementsGetwd = true

// Errno は契約 nocturne.core の結果コード。契約の関数が返す失敗はこの型で、Is、Temporary、Timeout は
// internal/nocturne/core にある。
type Errno = core.Error

// Go の移植できるパッケージが使う結果の名前。
const (
	EINVAL       = core.ErrInvalid
	ENOENT       = core.ErrNotFound
	EEXIST       = core.ErrExists
	EPERM        = core.ErrDenied
	EACCES       = core.ErrDenied
	ENOTDIR      = core.ErrNotFolder
	EISDIR       = core.ErrIsFolder
	ENOTEMPTY    = core.ErrNotEmpty
	ENAMETOOLONG = core.ErrNameTooLong
	EBADF        = core.ErrNoHandle
	EIO          = core.ErrIo
	ENOMEM       = core.ErrNoMemory
	ENOSPC       = core.ErrNoSpace
	EROFS        = core.ErrReadOnly
	EAGAIN       = core.ErrNotReady
	EBUSY        = core.ErrBusy
	ETIMEDOUT    = core.ErrTimeout
	EPIPE        = core.ErrClosed
	ENOSYS       = core.ErrUnsupported
	ENOTSUP      = core.ErrUnsupported
	EOPNOTSUPP   = core.ErrUnsupported
	ESPIPE       = core.ErrWrongKind
	EINTR        = core.ErrCancelled
	ECONNRESET   = core.ErrConnectionReset
	ECONNREFUSED = core.ErrConnectionRefused
	EADDRINUSE   = core.ErrAddressInUse
	ENETDOWN     = core.ErrNetworkDown
	ENOTCONN     = core.ErrNotConnected
	EHOSTUNREACH = core.ErrUnreachable
	ERANGE       = core.ErrTooLarge
)

// os.OpenFile の旗。Nocturne は文書を一つの開き方（core.DocumentOpen）で開き、os がこれをその形にする。
const (
	O_RDONLY = 0x0
	O_WRONLY = 0x1
	O_RDWR   = 0x2
	O_APPEND = 0x400
	O_CREAT  = 0x40
	O_EXCL   = 0x80
	O_SYNC   = 0x1000
	O_TRUNC  = 0x200

	O_CLOEXEC  = 0 // ハンドルは起動の表でだけ子へ渡る
	O_NONBLOCK = 0
)

// ---- C の関数を呼ぶ口 ----
//
// 生成したバインディング（nocturne/core など。docs/contract.md の 7.4）は、C の引数の並びを runtime の呼び出しの枠に
// 置き、ここの口に渡す。口は runtime にあり（runtime/contract_nocturne.go）、スレッドのスタックへ移って呼ぶ。

// CallFrame は待ちうる関数を呼ぶ。呼んでいる間、ほかのゴルーチンが P を使える。
//
//go:linkname CallFrame runtime.contract_call
//go:noescape
func CallFrame(frame unsafe.Pointer)

// RawCallFrame はすぐ戻る関数（契約の deadline_safe）を呼ぶ。P を手放さない。
//
//go:linkname RawCallFrame runtime.contract_rawCall
//go:noescape
func RawCallFrame(frame unsafe.Pointer)

// CallbackCallFrame は during call のコールバックを持つ関数を呼ぶ。枠はヒープに置き、C から入口が呼ばれると、
// 呼んだゴルーチンのスタックで枠の callback を呼ぶ。
//
//go:linkname CallbackCallFrame runtime.contract_callbackCall
func CallbackCallFrame(frame unsafe.Pointer)

// CallbackEntry は runtime のコールバックの入口 index（0〜3）の C の関数の番地。
//
//go:linkname CallbackEntry runtime.contract_callbackEntry
func CallbackEntry(index int) uintptr

// ---- パス ----
//
// Nocturne のパスはボリュームのドライブ文字で始まり（"C:\Users\User\a.txt"）、名の間は '\' か '/' で、名は大文字と
// 小文字を区別せずに比べる。ドライブの後ろか先頭に区切りがあれば完全なパス（"\Users" は C:\Users）で、"C:a" と "C:" は
// "a" と "." と同じく今のフォルダーの中。

// IsPathSeparator は c がパスの名の区切りか。
func IsPathSeparator(c byte) bool {
	return c == '\\' || c == '/'
}

// PathDriveLength は path の頭のドライブ（"C:"）の長さか 0。
func PathDriveLength(path string) int {
	if len(path) >= 2 && path[1] == ':' && 'a' <= path[0]|0x20 && path[0]|0x20 <= 'z' {
		return 2
	}
	return 0
}

// PathIsComplete は path が今のフォルダーによらずに場所を名指すか。
func PathIsComplete(path string) bool {
	d := PathDriveLength(path)
	return d < len(path) && IsPathSeparator(path[d])
}

// FullPath は名を完全なパスにする（core.PathComplete：完全でない名は今のフォルダーの中で、"." と ".." は名で解く）。
// 文書とフォルダーの関数は完全なパスだけを受ける。
func FullPath(name string) (string, error) {
	return core.Text(func(b []byte) (uint64, error) { return core.PathComplete(name, b) })
}

func Getwd() (string, error) {
	return core.Text(core.Folder)
}

// Chdir はアプリの今のフォルダーを変える（core.FolderSet）。起動するアプリはそれを受け継ぐ。
func Chdir(path string) error {
	full, err := FullPath(path)
	if err != nil {
		return err
	}
	return core.FolderSet(full)
}

// Mkdir はフォルダーを作る。Nocturne のフォルダーは許可の bit を持たない。
func Mkdir(path string, mode uint32) error {
	full, err := FullPath(path)
	if err != nil {
		return err
	}
	return core.FolderCreate(full)
}

// ---- アプリ ----

func Getpid() int {
	return int(core.AppSelf())
}

func Getppid() int {
	id, err := core.AppParent()
	if err != nil {
		return 0
	}
	return int(id)
}

// Nocturne のアプリは利用者と群の番号を持たない（身元は core.IdentitySelf）。
func Getuid() int  { return -1 }
func Geteuid() int { return -1 }
func Getgid() int  { return -1 }
func Getegid() int { return -1 }

func Getgroups() ([]int, error) { return nil, ENOTSUP }

// アプリの入力、出力、記録の流れ：起動元が渡したハンドル（core.Input、core.Output、core.Log）。渡されなければ -1。
var (
	Stdin  = stream(core.Input)
	Stdout = stream(core.Output)
	Stderr = stream(core.Log)
)

func stream(get func() (core.Handle, error)) int {
	h, err := get()
	if err != nil {
		return -1
	}
	return int(h)
}

// Entry は文書とフォルダーの項の記録（契約の entry）。os の FileInfo の Sys はこれを返す。
type Entry = core.Entry

// AppEnd はアプリの終わり方（契約の app_end）。os の ProcessState の Sys はこれを返す。
type AppEnd = core.AppEnd

// SysProcAttr は Nocturne に固有の起動の選択肢。今は無い。
type SysProcAttr struct{}

// ---- 時間 ----

type Timespec struct {
	Sec  int64
	Nsec int64
}

type Timeval struct {
	Sec  int64
	Usec int64
}

func NsecToTimeval(nsec int64) (tv Timeval) {
	nsec += 999 // round up to microsecond
	tv.Usec = nsec % 1e9 / 1e3
	tv.Sec = nsec / 1e9
	return
}
