// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

// Nocturne の API。Nocturne は UNIX ではない：資源は型付きのハンドルで、文書とフォルダーは完全なパスで名指し、
// 位置を指定して読み書きする（共有のカーソルは無い）。channel はメッセージを運び、アプリは引き渡すハンドルの表で起動し、
// アプリのハンドルで止める。シグナルは無い。
//
// どの関数も、中核のライブラリー（Nocturne の C:\Nocturne\Libraries\core.NLIB。docs/records/nos-20261127/sekkei.md の
// 2.10）の関数を名前でインポートして呼ぶ。名前、引数、構造体は Nocturne の user/runtime/include/nocturne.h と
// common/*_abi.h のもので、カーネルの呼び出しの番号は持たない。

package syscall

import (
	errorspkg "errors"
	"internal/bytealg"
	"internal/oserror"
	"internal/strconv"
	"sync/atomic"
	"unsafe"
)

const ImplementsGetwd = true

// Handle kinds.
const (
	KIND_DOCUMENT = 1
	KIND_FOLDER   = 2
	KIND_CHANNEL  = 3
	KIND_SHARED   = 5
	KIND_APP      = 6
	KIND_EVENTS   = 7
	KIND_DEVICE   = 8
	KIND_TCP      = 9
	KIND_UDP      = 16
)

// DocumentOpen access: one of these, not a bit set.
const (
	DOCUMENT_READ    = 1 // read an existing document
	DOCUMENT_EDIT    = 2 // read and write an existing document
	DOCUMENT_CREATE  = 3 // a new, empty document; ERR_EXISTS if the name is taken
	DOCUMENT_REPLACE = 4 // new content, swapped in whole by Close
)

// DocumentCommit modes.
const (
	COMMIT_WAIT   = 1 // until it is on the medium
	COMMIT_START  = 2 // return at once
	COMMIT_RESULT = 3 // the last started commit's outcome (ERR_NOT_READY: not yet)
)

// ChannelReceive flags.
const (
	CHANNEL_WAIT    = 1
	CHANNEL_PEEK    = 2 // report the next message's size, leave it queued
	CHANNEL_DISCARD = 4 // copy up to len(p) bytes of the next message, then drop it
)

// AppStop flags.
const APP_STOP_TREE = 1 // also stop every app it launched

// Errno is a Nocturne result code.
type Errno uintptr

const (
	ERR_NOT_FOUND          Errno = 1
	ERR_EXISTS             Errno = 2
	ERR_DENIED             Errno = 3
	ERR_NO_MEMORY          Errno = 4
	ERR_INVALID            Errno = 5
	ERR_WRONG_KIND         Errno = 6
	ERR_NO_HANDLE          Errno = 7
	ERR_BUSY               Errno = 8
	ERR_NOT_READY          Errno = 9
	ERR_CLOSED             Errno = 10
	ERR_TIMEOUT            Errno = 11
	ERR_CANCELLED          Errno = 12
	ERR_TOO_LARGE          Errno = 13
	ERR_NOT_EMPTY          Errno = 14
	ERR_IO                 Errno = 15
	ERR_UNSUPPORTED        Errno = 16
	ERR_BAD_ADDRESS        Errno = 17
	ERR_STOPPED            Errno = 18
	ERR_NOT_FOLDER         Errno = 19
	ERR_IS_FOLDER          Errno = 20
	ERR_READ_ONLY          Errno = 21
	ERR_NO_SPACE           Errno = 22
	ERR_NOT_PROGRAM        Errno = 23
	ERR_NAME_TOO_LONG      Errno = 24
	ERR_NO_APP             Errno = 25
	ERR_TOO_MANY_ARGUMENTS Errno = 26
	ERR_CONNECTION_RESET   Errno = 27
	ERR_CONNECTION_REFUSED Errno = 28
	ERR_ADDRESS_IN_USE     Errno = 29
	ERR_NETWORK_DOWN       Errno = 30
	ERR_NOT_CONNECTED      Errno = 31
	ERR_UNREACHABLE        Errno = 32
	ERR_PROTOCOL           Errno = 33
	ERR_WRONG_GENERATION   Errno = 34
	ERR_SUSPENDED          Errno = 35
)

var errors = [...]string{
	ERR_NOT_FOUND:          "not found",
	ERR_EXISTS:             "already exists",
	ERR_DENIED:             "not permitted",
	ERR_NO_MEMORY:          "out of memory",
	ERR_INVALID:            "invalid argument",
	ERR_WRONG_KIND:         "wrong kind of handle",
	ERR_NO_HANDLE:          "no such handle",
	ERR_BUSY:               "busy",
	ERR_NOT_READY:          "not ready",
	ERR_CLOSED:             "closed",
	ERR_TIMEOUT:            "timed out",
	ERR_CANCELLED:          "cancelled",
	ERR_TOO_LARGE:          "too large",
	ERR_NOT_EMPTY:          "folder not empty",
	ERR_IO:                 "I/O error",
	ERR_UNSUPPORTED:        "not supported",
	ERR_BAD_ADDRESS:        "bad address",
	ERR_STOPPED:            "stopped",
	ERR_NOT_FOLDER:         "not a folder",
	ERR_IS_FOLDER:          "is a folder",
	ERR_READ_ONLY:          "read-only",
	ERR_NO_SPACE:           "no space left",
	ERR_NOT_PROGRAM:        "not a program",
	ERR_NAME_TOO_LONG:      "name too long",
	ERR_NO_APP:             "no such app",
	ERR_TOO_MANY_ARGUMENTS: "too many arguments",
	ERR_CONNECTION_RESET:   "connection reset",
	ERR_CONNECTION_REFUSED: "connection refused",
	ERR_ADDRESS_IN_USE:     "address in use",
	ERR_NETWORK_DOWN:       "network is down",
	ERR_NOT_CONNECTED:      "not connected",
	ERR_UNREACHABLE:        "host unreachable",
	ERR_PROTOCOL:           "protocol error",
	ERR_WRONG_GENERATION:   "wrong ABI generation",
	ERR_SUSPENDED:          "suspended",
}

func (e Errno) Error() string {
	if 0 <= int(e) && int(e) < len(errors) {
		s := errors[e]
		if s != "" {
			return s
		}
	}
	return "result " + strconv.Itoa(int(e))
}

func (e Errno) Is(target error) bool {
	switch target {
	case oserror.ErrPermission:
		return e == ERR_DENIED || e == ERR_READ_ONLY
	case oserror.ErrExist:
		return e == ERR_EXISTS || e == ERR_NOT_EMPTY
	case oserror.ErrNotExist:
		return e == ERR_NOT_FOUND
	case errorspkg.ErrUnsupported:
		return e == ERR_UNSUPPORTED
	}
	return false
}

func (e Errno) Temporary() bool {
	return e == ERR_NOT_READY || e == ERR_BUSY || e.Timeout()
}

func (e Errno) Timeout() bool {
	return e == ERR_TIMEOUT
}

// Names of results that Go's portable packages use.
const (
	EINVAL       = ERR_INVALID
	ENOENT       = ERR_NOT_FOUND
	EEXIST       = ERR_EXISTS
	EPERM        = ERR_DENIED
	EACCES       = ERR_DENIED
	ENOTDIR      = ERR_NOT_FOLDER
	EISDIR       = ERR_IS_FOLDER
	ENOTEMPTY    = ERR_NOT_EMPTY
	ENAMETOOLONG = ERR_NAME_TOO_LONG
	EBADF        = ERR_NO_HANDLE
	EIO          = ERR_IO
	ENOMEM       = ERR_NO_MEMORY
	ENOSPC       = ERR_NO_SPACE
	EROFS        = ERR_READ_ONLY
	EAGAIN       = ERR_NOT_READY
	EBUSY        = ERR_BUSY
	ETIMEDOUT    = ERR_TIMEOUT
	EPIPE        = ERR_CLOSED
	ENOSYS       = ERR_UNSUPPORTED
	ENOTSUP      = ERR_UNSUPPORTED
	EOPNOTSUPP   = ERR_UNSUPPORTED
	ESPIPE       = ERR_WRONG_KIND
	EINTR        = ERR_CANCELLED
	ECONNRESET   = ERR_CONNECTION_RESET
	ECONNREFUSED = ERR_CONNECTION_REFUSED
	EADDRINUSE   = ERR_ADDRESS_IN_USE
	ENETDOWN     = ERR_NETWORK_DOWN
	ENOTCONN     = ERR_NOT_CONNECTED
	EHOSTUNREACH = ERR_UNREACHABLE
	ERANGE       = ERR_TOO_LARGE
)

// Flags of os.OpenFile. Nocturne opens a document for one access
// (DocumentOpen); package os maps these onto it.
const (
	O_RDONLY = 0x0
	O_WRONLY = 0x1
	O_RDWR   = 0x2
	O_APPEND = 0x400
	O_CREAT  = 0x40
	O_EXCL   = 0x80
	O_SYNC   = 0x1000
	O_TRUNC  = 0x200

	O_CLOEXEC  = 0 // handles pass to an app only through its launch table
	O_NONBLOCK = 0
)

// ---- calls ----

//go:cgo_import_dynamic syscall._n_handle_close n_handle_close "nocturne.core"
//go:cgo_import_dynamic syscall._n_handle_kind n_handle_kind "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_open n_document_open "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_read_at n_document_read_at "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_write_at n_document_write_at "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_size n_document_size "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_info n_document_info "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_set_size n_document_set_size "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_claim_range n_document_claim_range "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_release_range n_document_release_range "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_commit n_document_commit "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_save n_document_save "nocturne.core"
//go:cgo_import_dynamic syscall._n_document_append n_document_append "nocturne.core"
//go:cgo_import_dynamic syscall._n_entry_info n_entry_info "nocturne.core"
//go:cgo_import_dynamic syscall._n_entry_remove n_entry_remove "nocturne.core"
//go:cgo_import_dynamic syscall._n_entry_set_modified n_entry_set_modified "nocturne.core"
//go:cgo_import_dynamic syscall._n_entry_move n_entry_move "nocturne.core"
//go:cgo_import_dynamic syscall._n_entry_replace n_entry_replace "nocturne.core"
//go:cgo_import_dynamic syscall._n_folder_create n_folder_create "nocturne.core"
//go:cgo_import_dynamic syscall._n_folder_list n_folder_list "nocturne.core"
//go:cgo_import_dynamic syscall._n_folder n_folder "nocturne.core"
//go:cgo_import_dynamic syscall._n_folder_set n_folder_set "nocturne.core"
//go:cgo_import_dynamic syscall._n_program_path n_program_path "nocturne.core"
//go:cgo_import_dynamic syscall._n_user_folder n_user_folder "nocturne.core"
//go:cgo_import_dynamic syscall._n_input n_input "nocturne.core"
//go:cgo_import_dynamic syscall._n_output n_output "nocturne.core"
//go:cgo_import_dynamic syscall._n_log n_log "nocturne.core"
//go:cgo_import_dynamic syscall._n_channel_pair n_channel_pair "nocturne.core"
//go:cgo_import_dynamic syscall._n_channel_send n_channel_send "nocturne.core"
//go:cgo_import_dynamic syscall._n_channel_receive n_channel_receive "nocturne.core"
//go:cgo_import_dynamic syscall._n_service_connect n_service_connect "nocturne.core"
//go:cgo_import_dynamic syscall._n_cap_find n_cap_find "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_launch n_app_launch "nocturne.core"
//go:cgo_import_dynamic syscall._n_launch_terminal n_launch_terminal "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_result n_app_result "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_stop n_app_stop "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_id n_app_id "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_open n_app_open "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_self n_app_self "nocturne.core"
//go:cgo_import_dynamic syscall._n_app_parent n_app_parent "nocturne.core"
//go:cgo_import_dynamic syscall._n_system_log_open n_system_log_open "nocturne.core"
//go:cgo_import_dynamic syscall._n_random n_random "nocturne.core"
//go:cgo_import_dynamic syscall._n_shared_map n_shared_map "nocturne.core"
//go:cgo_import_dynamic syscall._n_memory_release n_memory_release "nocturne.core"
//go:cgo_import_dynamic syscall._n_events_create n_events_create "nocturne.core"
//go:cgo_import_dynamic syscall._n_events_watch n_events_watch "nocturne.core"
//go:cgo_import_dynamic syscall._n_events_watch_address n_events_watch_address "nocturne.core"
//go:cgo_import_dynamic syscall._n_events_unwatch n_events_unwatch "nocturne.core"
//go:cgo_import_dynamic syscall._n_events_wait n_events_wait "nocturne.core"
//go:cgo_import_dynamic syscall._wake_address wake_address "nocturne.core"
//go:cgo_import_dynamic syscall._n_net_adapters n_net_adapters "nocturne.core"
//go:cgo_import_dynamic syscall._n_net_addresses n_net_addresses "nocturne.core"
//go:cgo_import_dynamic syscall._n_net_source n_net_source "nocturne.core"
//go:cgo_import_dynamic syscall._n_net_endpoints n_net_endpoints "nocturne.core"
//go:cgo_import_dynamic syscall._udp_open udp_open "nocturne.core"
//go:cgo_import_dynamic syscall._udp_send_to udp_send_to "nocturne.core"
//go:cgo_import_dynamic syscall._udp_receive_from udp_receive_from "nocturne.core"
//go:cgo_import_dynamic syscall._udp_join udp_join "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_connect_start tcp_connect_start "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_result tcp_result "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_listen tcp_listen "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_accept tcp_accept "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_send_some tcp_send_some "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_recv tcp_recv "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_finish tcp_finish "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_cancel tcp_cancel "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_status tcp_status "nocturne.core"
//go:cgo_import_dynamic syscall._tcp_options tcp_options "nocturne.core"

// インポートのスロット（カーネルがエクスポートの番地を書く。cmd/link の ld/nos.go）。
var (
	_n_handle_close,
	_n_handle_kind,
	_n_document_open,
	_n_document_read_at,
	_n_document_write_at,
	_n_document_size,
	_n_document_info,
	_n_document_set_size,
	_n_document_claim_range,
	_n_document_release_range,
	_n_document_commit,
	_n_document_save,
	_n_document_append,
	_n_entry_info,
	_n_entry_remove,
	_n_entry_set_modified,
	_n_entry_move,
	_n_entry_replace,
	_n_folder_create,
	_n_folder_list,
	_n_folder,
	_n_folder_set,
	_n_program_path,
	_n_user_folder,
	_n_input,
	_n_output,
	_n_log,
	_n_channel_pair,
	_n_channel_send,
	_n_channel_receive,
	_n_service_connect,
	_n_cap_find,
	_n_app_launch,
	_n_launch_terminal,
	_n_app_result,
	_n_app_stop,
	_n_app_id,
	_n_app_open,
	_n_app_self,
	_n_app_parent,
	_n_system_log_open,
	_n_random,
	_n_shared_map,
	_n_memory_release,
	_n_events_create,
	_n_events_watch,
	_n_events_watch_address,
	_n_events_unwatch,
	_n_events_wait,
	_wake_address,
	_n_net_adapters,
	_n_net_addresses,
	_n_net_source,
	_n_net_endpoints,
	_udp_open,
	_udp_send_to,
	_udp_receive_from,
	_udp_join,
	_tcp_connect_start,
	_tcp_result,
	_tcp_listen,
	_tcp_accept,
	_tcp_send_some,
	_tcp_recv,
	_tcp_finish,
	_tcp_cancel,
	_tcp_status,
	_tcp_options uintptr
)

// call は、中核のライブラリーの関数 fn を、スレッドのスタックへ移って C の呼び方で呼び、rax の値を返す。呼んでいる
// 間、ほかのゴルーチンが走れる（待ちうる関数に使う）。rawCall は、すぐ戻る関数に使う。どちらも runtime にある
// （os_nocturne.go）。本体の無い関数なので、引数に unsafe.Pointer から変えた uintptr を書けば、呼び終わるまでその先は
// 生きている（コンパイラーの uintptr の keepalive）。
func call(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr

func rawCall(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr

// 戻り値の読み方：n_result（int64）は負なら結果コード、n_handle（int32）も負なら結果コード。
func result(r uintptr) (int64, Errno) {
	if v := int64(r); v < 0 {
		return 0, Errno(-v)
	}
	return int64(r), 0
}

func handleResult(r uintptr) (int, error) {
	if v := int32(r); v < 0 {
		return -1, Errno(-v)
	}
	return int(int32(r)), nil
}

func boolArg(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// cString は、中核のライブラリーが返す NUL で終わる文字列（プロセスの終わりまで変わらない）。NULL は ""。
func cString(p uintptr) string {
	if p == 0 {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Pointer(p + uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
}

//go:linkname runtime_nanotime runtime.nanotime
func runtime_nanotime() int64

// Every time the calls take is a deadline: a moment in ns on the system's
// monotonic clock (Monotonic). CLOCK_NEVER is none; one already passed
// looks without waiting.
const CLOCK_NEVER = ^uint64(0)

// Monotonic returns the system's monotonic clock in ns.
func Monotonic() uint64 {
	return uint64(runtime_nanotime())
}

// After returns the deadline d from now; d <= 0 is now.
func After(d int64) uint64 {
	now := Monotonic()
	if d <= 0 {
		return now
	}
	if uint64(d) >= CLOCK_NEVER-now {
		return CLOCK_NEVER
	}
	return now + uint64(d)
}

func errnoErr(e Errno) error {
	if e == 0 {
		return nil
	}
	return e
}

// bufPtr は p の先頭の番地（空なら _zero）。呼ぶ側は uintptr への変換を call と rawCall の引数の中に書く：そうすれば
// コンパイラーが、呼び出しの間 p の記憶を生かしておく（unsafe.Pointer の規則の 4）。
func bufPtr(p []byte) unsafe.Pointer {
	if len(p) == 0 {
		return unsafe.Pointer(&_zero)
	}
	return unsafe.Pointer(&p[0])
}

// ---- handles ----

func Close(h int) error {
	_, e := result(rawCall(_n_handle_close, uintptr(h), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// HandleKind returns the KIND_* of handle h.
func HandleKind(h int) (int, error) {
	r, e := result(rawCall(_n_handle_kind, uintptr(h), 0, 0, 0, 0, 0))
	return int(r), errnoErr(e)
}

// ---- paths ----
//
// Nocturne paths are drive paths on its one drive, C: ("C:\Users\User\a.txt"),
// with '\' or '/' between names, which compare without case. A path is
// complete when a separator follows its drive or begins it ("\Users" is
// C:\Users); "C:a" and "C:" are in the current folder, like "a" and ".".

// The folders programs are found in (FindProgram): the system's, then a
// folder of FOLDER_PROGRAMS for each app.
const (
	FOLDER_SYSTEM   = `C:\Nocturne\System`
	FOLDER_PROGRAMS = `C:\Programs`
)

// IsPathSeparator reports whether c separates names in a path.
func IsPathSeparator(c byte) bool {
	return c == '\\' || c == '/'
}

// PathDriveLength returns the length of the drive ("C:") that begins path, or 0.
func PathDriveLength(path string) int {
	if len(path) >= 2 && path[1] == ':' && 'a' <= path[0]|0x20 && path[0]|0x20 <= 'z' {
		return 2
	}
	return 0
}

// PathIsComplete reports whether path names a place by itself, without the
// current folder.
func PathIsComplete(path string) bool {
	d := PathDriveLength(path)
	return d < len(path) && IsPathSeparator(path[d])
}

// FullPath makes a name complete, as the C library's n_path_complete does:
// a name that is not complete is in the current folder (Folder). It is
// written "C:\a\b", with "." and ".." resolved.
func FullPath(name string) string {
	if !PathIsComplete(name) {
		name = Folder() + `\` + name[PathDriveLength(name):]
	}
	out := []byte{'C', ':'}
	if PathDriveLength(name) != 0 {
		out[0] = name[0] &^ 0x20
	}
	for rest := name[PathDriveLength(name):]; rest != ""; {
		n := 0
		for n < len(rest) && !IsPathSeparator(rest[n]) {
			n++
		}
		switch part := rest[:n]; part {
		case "", ".":
		case "..":
			for len(out) > 2 && out[len(out)-1] != '\\' {
				out = out[:len(out)-1]
			}
			if len(out) > 2 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, '\\')
			out = append(out, part...)
		}
		if n < len(rest) {
			n++
		}
		rest = rest[n:]
	}
	if len(out) == 2 {
		out = append(out, '\\')
	}
	return string(out)
}

// FindProgram は、プログラムの完全なパスを返す（C ライブラリーの find_program と同じ）：名前だけ（"ls"）なら
// FOLDER_SYSTEM で、次に FOLDER_PROGRAMS の各フォルダーで探し、ほかの名前は完全なパスにする。どこでも、その名前の
// 文書が無く、名前が .NOS で終わらなければ、.NOS を足した名前の文書を探す。
func FindProgram(name string) (string, error) {
	if name == "" || bytealg.IndexByteString(name, '\\') >= 0 || bytealg.IndexByteString(name, '/') >= 0 ||
		bytealg.IndexByteString(name, ':') >= 0 {
		return programDocument(FullPath(name))
	}
	if full, err := programDocument(FOLDER_SYSTEM + `\` + name); err == nil {
		return full, nil
	}
	var apps [64]Entry
	for start := 0; ; {
		n, err := FolderList(FOLDER_PROGRAMS, apps[:], start)
		if err != nil {
			return "", err
		}
		for i := range apps[:n] {
			if apps[i].Kind != KIND_FOLDER {
				continue
			}
			if full, err := programDocument(FOLDER_PROGRAMS + `\` + apps[i].EntryName() + `\` + name); err == nil {
				return full, nil
			}
		}
		if n < len(apps) {
			return "", ERR_NOT_FOUND
		}
		start += n
	}
}

// programDocument は、完全なパス full の文書か、それが無く名前が .NOS で終わらなければ、.NOS を足したパスの文書。
func programDocument(full string) (string, error) {
	err := isProgram(full)
	if err == nil {
		return full, nil
	}
	if n := len(full); n >= 4 && full[n-4] == '.' && full[n-3]|0x20 == 'n' && full[n-2]|0x20 == 'o' && full[n-1]|0x20 == 's' {
		return "", err
	}
	if isProgram(full+".NOS") == nil {
		return full + ".NOS", nil
	}
	return "", err
}

// isProgram は、完全なパスにプログラムの文書が無いわけ。あれば nil。
func isProgram(full string) error {
	var e Entry
	if err := EntryInfo(full, &e); err != nil {
		return err
	}
	if e.Kind != KIND_DOCUMENT {
		return ERR_NOT_PROGRAM
	}
	return nil
}

func pathPtr(name string) (*byte, error) {
	return BytePtrFromString(FullPath(name))
}

func Getwd() (string, error) {
	return FullPath("."), nil
}

// Chdir changes the app's current folder (the core library's n_folder_set), which FullPath reads and which the
// apps it launches inherit.
func Chdir(path string) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_folder_set, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// Program は、走っているプログラムの文書の完全なパス（中核のライブラリーの n_program_path）。
func Program() string {
	return cString(rawCall(_n_program_path, 0, 0, 0, 0, 0, 0))
}

// Folder returns the app's current folder (the core library's n_folder): the folder it was launched in, or the
// one Chdir set, or its user's folder.
func Folder() string {
	return cString(call(_n_folder, 0, 0, 0, 0, 0, 0))
}

// ---- documents ----

func DocumentOpen(path string, access int) (h int, err error) {
	p, err := pathPtr(path)
	if err != nil {
		return -1, err
	}
	return handleResult(call(_n_document_open, uintptr(unsafe.Pointer(p)), uintptr(access), 0, 0, 0, 0))
}

func DocumentReadAt(h int, b []byte, off int64) (n int, err error) {
	r, e := result(call(_n_document_read_at, uintptr(h), uintptr(off), uintptr(bufPtr(b)), uintptr(len(b)), 0, 0))
	return int(r), errnoErr(e)
}

func DocumentWriteAt(h int, b []byte, off int64) (n int, err error) {
	r, e := result(call(_n_document_write_at, uintptr(h), uintptr(off), uintptr(bufPtr(b)), uintptr(len(b)), 0, 0))
	return int(r), errnoErr(e)
}

func DocumentSize(h int) (int64, error) {
	r, e := result(rawCall(_n_document_size, uintptr(h), 0, 0, 0, 0, 0))
	return r, errnoErr(e)
}

// DocumentInfo describes the open document h as EntryInfo describes an
// entry, with no name and the size h reads.
func DocumentInfo(h int, out *Entry) error {
	_, e := result(call(_n_document_info, uintptr(h), uintptr(unsafe.Pointer(out)), 0, 0, 0, 0))
	return errnoErr(e)
}

func DocumentSetSize(h int, size int64) error {
	_, e := result(call(_n_document_set_size, uintptr(h), uintptr(size), 0, 0, 0, 0))
	return errnoErr(e)
}

// DocumentClaim の how。
const (
	CLAIM_SHARED    = 1
	CLAIM_EXCLUSIVE = 2
	// 0 からの CLAIM_WHOLE は文書の全部のバイト。
	CLAIM_WHOLE = ^uint64(0)
)

// DocumentClaim は文書のバイト [offset, offset+length) に錠を取る。錠はほかの
// ハンドルの錠だけを締め出す：重なるバイトでは、全部が CLAIM_SHARED のときだけ並ぶ。
// 同じハンドルが同じ範囲に取り直すと種類が変わる。wait が無く今は取れなければ ERR_NOT_READY。
func DocumentClaim(h int, offset, length uint64, how int, wait bool) error {
	_, e := result(call(_n_document_claim_range, uintptr(h), uintptr(offset), uintptr(length), uintptr(how),
		boolArg(wait), 0))
	return errnoErr(e)
}

// DocumentRelease はハンドルが取った範囲 [offset, offset+length) そのものの錠を返す。
func DocumentRelease(h int, offset, length uint64) error {
	_, e := result(rawCall(_n_document_release_range, uintptr(h), uintptr(offset), uintptr(length), 0, 0, 0))
	return errnoErr(e)
}

// DocumentCommit saves what was written through h to the medium (COMMIT_*).
func DocumentCommit(h int, how int) error {
	_, e := result(call(_n_document_commit, uintptr(h), uintptr(how), 0, 0, 0, 0))
	return errnoErr(e)
}

// DocumentSave replaces the document's content atomically.
func DocumentSave(path string, data []byte) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_document_save, uintptr(unsafe.Pointer(p)), uintptr(bufPtr(data)), uintptr(len(data)), 0, 0, 0))
	return errnoErr(e)
}

// DocumentAppend adds data at the end of the document, making it if needed.
func DocumentAppend(path string, data []byte) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_document_append, uintptr(unsafe.Pointer(p)), uintptr(bufPtr(data)), uintptr(len(data)), 0, 0, 0))
	return errnoErr(e)
}

// ---- entries and folders ----

// Entry is an entry of a folder, or the entry a path names
// (struct n_entry). Modified is in wall seconds and ModifiedNs the
// nanoseconds within that second. ID is the entry itself on C:: it stays
// with the entry when it moves and is never given to another one. Owner is the
// user the name belongs to (0: the system).
type Entry struct {
	Name       [256]byte
	Kind       uint32 // KIND_DOCUMENT, KIND_FOLDER or KIND_DEVICE
	ModifiedNs uint32
	Size       uint64
	Modified   int64
	ID         uint64
	Owner      uint32
	_          uint32
}

// EntryName returns the entry's name.
func (e *Entry) EntryName() string {
	n := bytealg.IndexByte(e.Name[:], 0)
	if n < 0 {
		n = len(e.Name)
	}
	return string(e.Name[:n])
}

func EntryInfo(path string, out *Entry) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_entry_info, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(out)), 0, 0, 0, 0))
	return errnoErr(e)
}

// EntryRemove removes a document or an empty folder.
func EntryRemove(path string) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_entry_remove, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// EntrySetModified はパスの項目（フォルダーか文書）の更新時刻を今変える。時刻は 1970 年からの
// 壁時計の ns で、それより前は受けない。
func EntrySetModified(path string, wallNs int64) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_entry_set_modified, uintptr(unsafe.Pointer(p)), uintptr(wallNs), 0, 0, 0, 0))
	return errnoErr(e)
}

// EntryMove moves an entry; it never replaces an existing name.
func EntryMove(from, to string) error {
	f, err := pathPtr(from)
	if err != nil {
		return err
	}
	t, err := pathPtr(to)
	if err != nil {
		return err
	}
	_, e := result(call(_n_entry_move, uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(t)), 0, 0, 0, 0))
	return errnoErr(e)
}

// EntryReplace is EntryMove that lets a document take the name of another
// document, which is removed in the same commit.
func EntryReplace(from, to string) error {
	f, err := pathPtr(from)
	if err != nil {
		return err
	}
	t, err := pathPtr(to)
	if err != nil {
		return err
	}
	_, e := result(call(_n_entry_replace, uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(t)), 0, 0, 0, 0))
	return errnoErr(e)
}

func FolderCreate(path string) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := result(call(_n_folder_create, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// FolderList fills out with the folder's entries from index start on and
// returns how many it filled.
func FolderList(path string, out []Entry, start int) (int, error) {
	p, err := pathPtr(path)
	if err != nil {
		return 0, err
	}
	var first *Entry
	if len(out) > 0 {
		first = &out[0]
	}
	r, e := result(call(_n_folder_list, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(first)), uintptr(len(out)),
		uintptr(start), 0, 0))
	return int(r), errnoErr(e)
}

// ---- channels ----

// ChannelPair makes an unnamed pair of connected channel ends.
func ChannelPair() (a, b int, err error) {
	var h [2]int32
	_, e := result(rawCall(_n_channel_pair, uintptr(unsafe.Pointer(&h[0])), 0, 0, 0, 0, 0))
	if e != 0 {
		return -1, -1, e
	}
	return int(h[0]), int(h[1]), nil
}

// ChannelSend sends b as one message, with an attached document or shared
// handle (or -1).
func ChannelSend(h int, b []byte, attach int) (int, error) {
	_, e := result(call(_n_channel_send, uintptr(h), uintptr(bufPtr(b)), uintptr(len(b)), uintptr(attach), 0, 0))
	if e != 0 {
		return 0, e
	}
	return len(b), nil
}

// ChannelReceive takes the next message into b. It returns the message's
// size and the handle attached to it (-1 if none).
func ChannelReceive(h int, b []byte, flags int) (n int, attached int, err error) {
	var a int32 = -1
	r, e := result(call(_n_channel_receive, uintptr(h), uintptr(bufPtr(b)), uintptr(len(b)), uintptr(flags),
		uintptr(unsafe.Pointer(&a)), 0))
	return int(r), int(a), errnoErr(e)
}

// ServiceConnect opens a channel to the system service of this name
// (n_service_connect).
func ServiceConnect(name string) (int, error) {
	p, err := BytePtrFromString(name)
	if err != nil {
		return -1, err
	}
	return handleResult(call(_n_service_connect, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0))
}

// ---- the user ----

// UserFolder is this app's user's folder, which the accounts service names from the kernel's identity of the app
// (the core library's n_user_folder), or "" for the system's identity.
func UserFolder() string {
	folder := cString(call(_n_user_folder, 0, 0, 0, 0, 0, 0))
	if folder == `C:\` {
		return "" // the core library's answer for the system's identity
	}
	return folder
}

// ---- apps ----

// struct n_launch
type launch struct {
	arguments   **byte
	environment **byte
	handles     *int32
	argumentLen uint32
	envLen      uint32
	handleLen   uint32
	flags       uint32
	folder      *byte
	input       int32 // -1: none
	output      int32
	log         int32
	terminal    uint32 // STREAM_* of the streams that reach a terminal
	interrupts  int32  // -1: none
	grant       int32  // -1: none
	identity    *byte
	pinnable    uint64 // 子に分ける固定できる量（0：固定できない）
}

// The streams of a launch (struct n_launch's terminal, N_STREAM_*).
const (
	STREAM_INPUT  = 1
	STREAM_OUTPUT = 2
	STREAM_LOG    = 4
)

func stringPtrs(ss []string) ([]*byte, error) {
	ptrs := make([]*byte, len(ss)+1)
	for i, s := range ss {
		p, err := BytePtrFromString(s)
		if err != nil {
			return nil, err
		}
		ptrs[i] = p
	}
	return ptrs, nil
}

// AppLaunch starts the program at path. streams are its input, output and
// log (-1: none), and handle i of the new app is handles[i] (-1: none). env
// holds "NAME=value" strings for a program's getenv, folder its current
// folder ("": this app's). It reaches this app's terminal through those of
// its streams that are this app's streams at the terminal (the core library's
// n_launch_terminal). It returns an app handle.
func AppLaunch(path string, args, env []string, streams [3]int, handles []int, folder string) (int, error) {
	p, err := pathPtr(path)
	if err != nil {
		return -1, err
	}
	a, err := stringPtrs(args)
	if err != nil {
		return -1, err
	}
	s, err := stringPtrs(env)
	if err != nil {
		return -1, err
	}
	var f *byte
	if folder != "" {
		if f, err = pathPtr(folder); err != nil {
			return -1, err
		}
	}
	hs := make([]int32, len(handles)+1)
	for i, h := range handles {
		hs[i] = int32(h)
	}
	l := launch{
		arguments:   &a[0],
		environment: &s[0],
		handles:     &hs[0],
		argumentLen: uint32(len(args)),
		envLen:      uint32(len(env)),
		handleLen:   uint32(len(handles)),
		folder:      f,
		input:       int32(streams[0]),
		output:      int32(streams[1]),
		log:         int32(streams[2]),
		interrupts:  -1,
		grant:       -1,
	}
	l.terminal = uint32(rawCall(_n_launch_terminal, uintptr(unsafe.Pointer(&l)), 0, 0, 0, 0, 0))
	return handleResult(call(_n_app_launch, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&l)), 0, 0, 0, 0))
}

// 能力の種類（Nocturne の common/authority_abi.h の enum n_cap）。
const (
	// 実行できる記憶を新しく作る権利：C:\Nocturne と C:\Programs の外の文書の起動、コードの領域、文書からの読み込み。
	CAP_EXECUTE = 17
)

// CapFind は、このアプリが持つ kind の能力のハンドルを返す。持たなければ ERR_NOT_FOUND。
func CapFind(kind int) (int, error) {
	return handleResult(rawCall(_n_cap_find, uintptr(kind), 0, 0, 0, 0, 0))
}

// How an app ended (struct n_app_end of Nocturne's common/abi.h).
const (
	APP_END_EXITED       = 1 // the program ended itself with a code
	APP_END_ABORTED      = 2 // the program aborted itself
	APP_END_FAULT        = 3 // a CPU exception in one of its threads
	APP_END_RESOURCE     = 4 // one of its threads went past a resource limit
	APP_END_FOREIGN_CALL = 5 // it entered the kernel outside the entry image
	APP_END_STOPPED      = 6 // something stopped it

	APP_RESOURCE_STACK  = 1 // a thread ran out of its stack
	APP_RESOURCE_MEMORY = 2 // no memory for a page a thread touched first (Region)

	APP_REGION_IMAGE    = 1 // the program's image
	APP_REGION_STACK    = 2 // a stack
	APP_REGION_SHARED   = 3 // a shared mapping
	APP_REGION_RESERVED = 4 // the private pages of a reservation

	APP_STOP_ASKED   = 1 // an app stopped it (AppStop)
	APP_STOP_SESSION = 2 // its session ended
	APP_STOP_POWER   = 3 // the system stopped every app before power-off or restart
)

// AppEnd says how an app ended. Kind (APP_END_*) says which of its
// accessors hold; the others return 0.
type AppEnd struct {
	Kind uint32
	_    uint32
	u    [10]uint64 // the union of struct n_app_end, 80 bytes
}

func (e *AppEnd) has(kinds ...uint32) bool {
	for _, k := range kinds {
		if e.Kind == k {
			return true
		}
	}
	return false
}

// Exited tells whether the program ended itself with a code.
func (e *AppEnd) Exited() bool { return e.Kind == APP_END_EXITED }

// Code is the code the program ended itself with (APP_END_EXITED).
func (e *AppEnd) Code() int {
	if !e.Exited() {
		return 0
	}
	return int(int32(e.u[0]))
}

// Thread is the thread that ended the app (aborted, fault, resource,
// foreign call).
func (e *AppEnd) Thread() int {
	if !e.has(APP_END_ABORTED, APP_END_FAULT, APP_END_RESOURCE, APP_END_FOREIGN_CALL) {
		return 0
	}
	return int(int64(e.u[0]))
}

// Instruction is the address of the instruction that ended the app (fault,
// resource, foreign call), or the place an abort was called from as the
// program said (aborted).
func (e *AppEnd) Instruction() uint64 {
	if !e.has(APP_END_ABORTED, APP_END_FAULT, APP_END_RESOURCE, APP_END_FOREIGN_CALL) {
		return 0
	}
	return e.u[1]
}

// CPU is the processor the thread ran on (fault, resource, foreign call).
func (e *AppEnd) CPU() int {
	if !e.has(APP_END_FAULT, APP_END_RESOURCE, APP_END_FOREIGN_CALL) {
		return 0
	}
	return int(uint32(e.u[2]))
}

// Address is the address the thread touched (a page fault, resource).
func (e *AppEnd) Address() uint64 {
	if !e.has(APP_END_FAULT, APP_END_RESOURCE) {
		return 0
	}
	return e.u[3]
}

// Vector and ErrorCode are the CPU exception's number and error code (fault;
// AMD64 APM Vol. 2, Table 8-1 and section 8.4).
func (e *AppEnd) Vector() int {
	if e.Kind != APP_END_FAULT {
		return 0
	}
	return int(uint32(e.u[5]))
}

func (e *AppEnd) ErrorCode() uint64 {
	if e.Kind != APP_END_FAULT {
		return 0
	}
	return e.u[4]
}

// Resource is the resource whose limit the thread went past (APP_RESOURCE_*).
func (e *AppEnd) Resource() int {
	if e.Kind != APP_END_RESOURCE {
		return 0
	}
	return int(uint32(e.u[4]))
}

// Region is where the page was that the system had no memory for
// (APP_RESOURCE_MEMORY; APP_REGION_*).
func (e *AppEnd) Region() int {
	if e.Kind != APP_END_RESOURCE {
		return 0
	}
	return int(uint32(e.u[4] >> 32))
}

// Call is the call number of a call from outside the entry image.
func (e *AppEnd) Call() uint64 {
	if e.Kind != APP_END_FOREIGN_CALL {
		return 0
	}
	return e.u[3]
}

// StopReason (APP_STOP_*) and StoppedBy (the app that stopped it and its
// program; 0 and "" for the system) tell who stopped it.
func (e *AppEnd) StopReason() int {
	if e.Kind != APP_END_STOPPED {
		return 0
	}
	return int(uint32(e.u[0]))
}

func (e *AppEnd) StoppedBy() (app int, program string) {
	if e.Kind != APP_END_STOPPED {
		return 0, ""
	}
	name := (*[32]byte)(unsafe.Pointer(&e.u[6]))
	n := 0
	for n < len(name) && name[n] != 0 {
		n++
	}
	return int(int64(e.u[1])), string(name[:n])
}

// String says how the app ended.
func (e *AppEnd) String() string {
	switch e.Kind {
	case APP_END_EXITED:
		return "exit status " + strconv.Itoa(e.Code())
	case APP_END_ABORTED:
		return "aborted (thread " + strconv.Itoa(e.Thread()) + ")"
	case APP_END_FAULT:
		s := "CPU exception " + strconv.Itoa(e.Vector()) + " (thread " + strconv.Itoa(e.Thread()) + ", instruction 0x" + strconv.FormatUint(e.Instruction(), 16)
		if e.Vector() == 14 {
			s += ", address 0x" + strconv.FormatUint(e.Address(), 16)
		}
		return s + ")"
	case APP_END_RESOURCE:
		what := "went past a resource limit"
		switch e.Resource() {
		case APP_RESOURCE_STACK:
			what = "ran out of stack"
		case APP_RESOURCE_MEMORY:
			region := "memory"
			switch e.Region() {
			case APP_REGION_IMAGE:
				region = "program image"
			case APP_REGION_STACK:
				region = "stack"
			case APP_REGION_SHARED:
				region = "shared mapping"
			case APP_REGION_RESERVED:
				region = "reserved memory"
			}
			what = "no memory for a page of its " + region
		}
		return what + " (thread " + strconv.Itoa(e.Thread()) + ", address 0x" + strconv.FormatUint(e.Address(), 16) + ")"
	case APP_END_FOREIGN_CALL:
		return "entered the kernel outside the entry image (call " + strconv.FormatUint(e.Call(), 10) + ")"
	case APP_END_STOPPED:
		switch e.StopReason() {
		case APP_STOP_SESSION:
			return "stopped: its session ended"
		case APP_STOP_POWER:
			return "stopped by the system before power-off or restart"
		}
		app, program := e.StoppedBy()
		return "stopped by " + program + " (app " + strconv.Itoa(app) + ")"
	}
	return "ended (kind " + strconv.FormatUint(uint64(e.Kind), 10) + ")"
}

// AppResult waits until the deadline for the app to end and returns how it
// ended.
func AppResult(h int, deadline uint64) (end AppEnd, err error) {
	_, e := result(call(_n_app_result, uintptr(h), uintptr(deadline), uintptr(unsafe.Pointer(&end)), 0, 0, 0))
	return end, errnoErr(e)
}

// AppStop asks the app to stop; there are no signals.
func AppStop(h int, flags int) error {
	_, e := result(rawCall(_n_app_stop, uintptr(h), uintptr(flags), 0, 0, 0, 0))
	return errnoErr(e)
}

// AppID returns the identifier of a running app (0 once it has ended).
func AppID(h int) (int, error) {
	r, e := result(rawCall(_n_app_id, uintptr(h), 0, 0, 0, 0, 0))
	return int(r), errnoErr(e)
}

// AppOpen returns a handle on the running app with identifier id.
func AppOpen(id int) (int, error) {
	return handleResult(rawCall(_n_app_open, uintptr(id), 0, 0, 0, 0, 0))
}

func Getpid() int {
	r, _ := result(rawCall(_n_app_self, 0, 0, 0, 0, 0, 0))
	return int(r)
}

func Getppid() int {
	r, _ := result(rawCall(_n_app_parent, 0, 0, 0, 0, 0, 0))
	return int(r)
}

// ---- time and randomness ----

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

// Random fills b from the system's entropy.
func Random(b []byte) error {
	_, e := result(rawCall(_n_random, uintptr(bufPtr(b)), uintptr(len(b)), 0, 0, 0, 0))
	return errnoErr(e)
}

// Nocturne apps have no user or group identities.
func Getuid() int  { return -1 }
func Geteuid() int { return -1 }
func Getgid() int  { return -1 }
func Getegid() int { return -1 }

func Getgroups() ([]int, error) { return nil, ERR_UNSUPPORTED }

// ---- the app ----

// The app's input, output and log streams, the handles its launcher named
// (the core library's n_input, n_output and n_log); -1 for a stream it was not given.
var (
	Stdin  = startStream(_n_input)
	Stdout = startStream(_n_output)
	Stderr = startStream(_n_log)
)

func startStream(fn uintptr) int {
	h, err := handleResult(rawCall(fn, 0, 0, 0, 0, 0, 0))
	if err != nil {
		return -1
	}
	return h
}

// SystemLogOpen returns a handle that writes to the system log.
func SystemLogOpen() (int, error) {
	return handleResult(rawCall(_n_system_log_open, 0, 0, 0, 0, 0, 0))
}

// SharedMap maps all of the pages of the shared handle h (bytes is their page-rounded size) with MEMORY_READ or
// MEMORY_READ_WRITE access, and returns where (n_shared_map). The mapping keeps the pages after h closes;
// MemoryRelease of the whole mapping ends it.
func SharedMap(h int, bytes uintptr, access int) (uintptr, error) {
	var at uintptr
	_, e := result(call(_n_shared_map, uintptr(h), bytes, uintptr(access), uintptr(unsafe.Pointer(&at)), 0, 0))
	if e != 0 {
		return 0, e
	}
	return at, nil
}

// MemoryRelease releases a whole mapping (n_memory_release).
func MemoryRelease(at, bytes uintptr) error {
	_, e := result(rawCall(_n_memory_release, at, bytes, 0, 0, 0, 0))
	return errnoErr(e)
}

// SharedMap の access（common/abi.h）。
const (
	MEMORY_READ       = 1
	MEMORY_READ_WRITE = 2
)

// Mkdir is FolderCreate; Nocturne folders have no permission bits.
func Mkdir(path string, mode uint32) error {
	return FolderCreate(path)
}

// SysProcAttr holds Nocturne-specific launch options; there are none yet.
type SysProcAttr struct{}

// ---- 事象の列 ----

// handle を見張る関心と、報せの事象（立っている間ずっと報せる）。
const (
	EVENT_RECEIVABLE = 1  // メッセージ、データ、接続が待っている
	EVENT_SENDABLE   = 2  // 送りが入る
	EVENT_CLOSED     = 4  // 相手が去った
	EVENT_ADDRESS    = 32 // 見張る番地の語が起こされた
)

// Event は EventsWait の報せの一つ。
type Event struct {
	Token    uint64
	Events   uint32
	reserved uint32
	TimeNS   uint64 // カーネルが知った時（単調時計の ns）
}

// EventsCreate は新しい事象の列の handle を返す。
func EventsCreate() (int, error) {
	return handleResult(rawCall(_n_events_create, 0, 0, 0, 0, 0, 0))
}

// EventsWatch は h が interest のどれかに用意できている間、列 q に token で報せる。
func EventsWatch(q, h int, interest uint32, token uint64) error {
	_, e := result(rawCall(_n_events_watch, uintptr(q), uintptr(h), uintptr(interest), uintptr(token), 0, 0))
	return errnoErr(e)
}

// EventsWatchAddress は addr の語が起こされるか expected と違う値になると、列 q に token で一度報せる。
func EventsWatchAddress(q int, addr *uint32, expected uint32, token uint64) error {
	_, e := result(rawCall(_n_events_watch_address, uintptr(q), uintptr(unsafe.Pointer(addr)), uintptr(expected),
		uintptr(token), 0, 0))
	return errnoErr(e)
}

// EventsUnwatch は token の見張りを外す。
func EventsUnwatch(q int, token uint64) error {
	_, e := result(rawCall(_n_events_unwatch, uintptr(q), uintptr(token), 0, 0, 0, 0))
	return errnoErr(e)
}

// EventsWait は deadline まで列 q の報せを待ち、events に書いた数を返す（期限で 0）。
func EventsWait(q int, events []Event, deadline uint64) (int, error) {
	if len(events) == 0 {
		return 0, ERR_INVALID
	}
	r, e := result(call(_n_events_wait, uintptr(q), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)),
		uintptr(deadline), 0, 0))
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// WakeAddress は addr の語を待つ者を count まで（0 は全部）起こし、その語を見張る列に報せる。
func WakeAddress(addr *uint32, count int) error {
	_, e := result(rawCall(_wake_address, uintptr(unsafe.Pointer(addr)), uintptr(count), 0, 0, 0, 0))
	return errnoErr(e)
}

// ---- 網 ----

// 網（型は common/net_abi.h、関数は中核のライブラリーの n_net_*、udp_*、tcp_*）。socket は handle（KIND_TCP、
// KIND_UDP）で、Close が終える。ここの関数はどれも待たない：ERR_NOT_READY は socket の事象（EVENT_RECEIVABLE、
// EVENT_SENDABLE）を事象の列で待てという意味。

// NetIP の族。
const (
	NET_ANY  = 0 // 住所なし。socket なら両方の族
	NET_IPV4 = 4
	NET_IPV6 = 6
)

// NetIP は IPv4 か IPv6 の住所（struct n_net_ip）。IPv4 は Bytes[:4]。Zone は範囲のある IPv6 の住所の adapter
// （RFC 4007 の 11）で、ほかは 0。
type NetIP struct {
	Family   uint8
	reserved [3]uint8
	Zone     uint32
	Bytes    [16]byte
}

// NetEndpoint は住所と port（struct n_net_endpoint）。
type NetEndpoint struct {
	IP        NetIP
	Port      uint16
	reserved  uint16
	reserved2 uint32
}

// adapter の旗（N_NET_ADAPTER_*）。
const (
	NET_ADAPTER_PRESENT  = 1 // 装置がある
	NET_ADAPTER_LINK     = 2 // link が上がっている
	NET_ADAPTER_LOOPBACK = 4 // この機械の中だけの adapter
	NET_ADAPTER_IPV6     = 8 // IPv6 が動いている
)

// NetAdapter はカーネルの adapter の記録（struct n_net_adapter）。id は 1 から、起動の間変わらない。
type NetAdapter struct {
	ID, Flags          uint32
	MAC                [6]byte
	reserved           uint16
	MTU, MTUMax        uint32
	Speed              uint64 // bit/s。0 は知らない
	TxQueues, RxQueues uint32
	Name               [32]byte // 実装の名と番号。nul で終わる
	Location           [48]byte // 装置の場所。nul で終わる
}

// 住所の状態（RFC 4862 の 2）。
const (
	NET_TENTATIVE = iota
	NET_PREFERRED
	NET_DEPRECATED
	NET_DUPLICATE
)

// NetAddress はカーネルの住所の表の一行（struct n_net_address）。
type NetAddress struct {
	Adapter                    uint32
	Prefix, State, Origin, pad uint8
	IP                         NetIP
	PreferredUntil, ValidUntil uint64 // 単調時計の ns。CLOCK_NEVER は期限なし
}

// NetAdapters は adapter を全部返す。
func NetAdapters() ([]NetAdapter, error) {
	for {
		n, e := result(rawCall(_n_net_adapters, 0, 0, 0, 0, 0, 0))
		if e != 0 {
			return nil, e
		}
		if n == 0 {
			return nil, nil
		}
		list := make([]NetAdapter, n)
		m, e := result(rawCall(_n_net_adapters, uintptr(unsafe.Pointer(&list[0])), uintptr(n), 0, 0, 0, 0))
		if e != 0 {
			return nil, e
		}
		if m <= n {
			return list[:m], nil
		}
	}
}

// NetAddresses は住所の表を全部返す。
func NetAddresses() ([]NetAddress, error) {
	for {
		n, e := result(rawCall(_n_net_addresses, 0, 0, 0, 0, 0, 0))
		if e != 0 {
			return nil, e
		}
		if n == 0 {
			return nil, nil
		}
		list := make([]NetAddress, n)
		m, e := result(rawCall(_n_net_addresses, uintptr(unsafe.Pointer(&list[0])), uintptr(n), 0, 0, 0, 0))
		if e != 0 {
			return nil, e
		}
		if m <= n {
			return list[:m], nil
		}
	}
}

// NetSource は destination へ送る時の送りの元の住所と adapter を返す（RFC 6724 の 5）。経路が無ければ
// ERR_UNREACHABLE。
func NetSource(destination *NetIP) (NetIP, uint32, error) {
	var source NetIP
	var adapter uint32
	_, e := result(rawCall(_n_net_source, uintptr(unsafe.Pointer(destination)), uintptr(unsafe.Pointer(&source)),
		uintptr(unsafe.Pointer(&adapter)), 0, 0, 0))
	return source, adapter, errnoErr(e)
}

// NetEndpoints は socket の手元と相手の端を書く（どちらも nil 可）。UDP の socket と listener の相手は族が NET_ANY。
func NetEndpoints(id int, local, remote *NetEndpoint) error {
	_, e := result(rawCall(_n_net_endpoints, uintptr(id), uintptr(unsafe.Pointer(local)), uintptr(unsafe.Pointer(remote)),
		0, 0, 0))
	return errnoErr(e)
}

// UDPOpen は local に立つ UDP の socket の handle を返す。族が NET_ANY なら両方の族の全部の住所、住所の bytes が 0
// ならその族の全部の住所に立ち、port 0 は空いた port を選ぶ。
func UDPOpen(local *NetEndpoint) (int, error) {
	return handleResult(rawCall(_udp_open, uintptr(unsafe.Pointer(local)), 0, 0, 0, 0, 0))
}

// UDPSend は b を一つの datagram で to へ送る。送りの輪に入らなければ ERR_NOT_READY。
func UDPSend(id int, to *NetEndpoint, b []byte) (int, error) {
	r, e := result(rawCall(_udp_send_to, uintptr(id), uintptr(unsafe.Pointer(to)), uintptr(bufPtr(b)), uintptr(len(b)), 0, 0))
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// struct n_net_received
type netReceived struct {
	From     NetEndpoint
	To       NetIP
	Adapter  uint32
	Result   int32 // 0 は datagram。負は送った datagram への誤りの知らせ
	Data     *byte
	Capacity uint64
	Bytes    uint64
	MTU      uint32
	reserved uint32
}

// UDPReceive は待たずに一つの datagram を b に受け、datagram の長さ（b より長ければ入った分だけ書いた）と
// 送り手を返す。無ければ ERR_NOT_READY。送った datagram への誤りの知らせ（common/net_abi.h）は、その結果コードと、
// 送った宛先を返す（socket はそのまま使える）。
func UDPReceive(id int, b []byte) (int, NetEndpoint, error) {
	var received netReceived
	r, e := result(rawCall(_udp_receive_from, uintptr(id), uintptr(bufPtr(b)), uintptr(len(b)),
		uintptr(unsafe.Pointer(&received)), 0, 0))
	if e != 0 {
		return 0, received.From, e
	}
	return int(r), received.From, nil
}

// UDPJoin は IPv6 の multicast の群に adapter で入る・出る（MLDv2）。adapter が 0 なら group の zone の adapter。
func UDPJoin(id int, group *NetIP, adapter uint32, enter bool) error {
	_, e := result(rawCall(_udp_join, uintptr(id), uintptr(unsafe.Pointer(group)), uintptr(adapter), boolArg(enter), 0, 0))
	return errnoErr(e)
}

// TCP の状態（RFC 9293、enum n_net_tcp_state）。
const (
	TCP_LISTEN = iota
	TCP_SYN_SENT
	TCP_SYN_RECEIVED
	TCP_ESTABLISHED
	TCP_FIN_WAIT_1
	TCP_FIN_WAIT_2
	TCP_CLOSE_WAIT
	TCP_CLOSING
	TCP_LAST_ACK
	TCP_TIME_WAIT
	TCP_CLOSED
)

// TCPStatus は接続の今（struct n_net_tcp_status）。
type TCPStatus struct {
	State       uint32
	Result      int32 // TCP_CLOSED：0 は順に閉じた。負は終わったわけ
	MSS         uint32
	CWnd        uint32
	SendWindow  uint32
	Stalled     uint32
	SRTT        uint64 // ns
	RTTVar      uint64 // ns
	Unsent      uint64
	InFlight    uint64
	Readable    uint64
	Retransmits uint64
}

// TCPGetStatus は接続の今を返す。
func TCPGetStatus(id int) (TCPStatus, error) {
	var status TCPStatus
	_, e := result(rawCall(_tcp_status, uintptr(id), uintptr(unsafe.Pointer(&status)), 0, 0, 0, 0))
	return status, errnoErr(e)
}

// TCPResult は握手の行方：立っているか順に閉じたなら nil、握手の途中なら ERR_NOT_READY、ほかは終わったわけ
// （tcp_result）。
func TCPResult(id int) error {
	_, e := result(rawCall(_tcp_result, uintptr(id), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// TCPConnect は remote へ <SYN> を出してすぐ接続の handle を返す。local は手元の端（nil はシステムが選ぶ）。
// 握手の行方は TCPResult が言い、終われば socket は EVENT_SENDABLE。
func TCPConnect(remote, local *NetEndpoint) (int, error) {
	return handleResult(rawCall(_tcp_connect_start, uintptr(unsafe.Pointer(remote)), uintptr(unsafe.Pointer(local)),
		0, 0, 0, 0))
}

// TCPListen は local（族が NET_ANY なら両方の族、住所の bytes が 0 ならその族の全部の住所）で受ける listener の
// handle を返す。backlog（0 以下はシステムの既定）まで、TCPAccept が取るまで接続を持つ。
func TCPListen(local *NetEndpoint, backlog int) (int, error) {
	if backlog < 0 {
		backlog = 0
	}
	return handleResult(rawCall(_tcp_listen, uintptr(unsafe.Pointer(local)), uintptr(backlog), 0, 0, 0, 0))
}

// TCPAccept は listener の次の立った接続を取り、相手の端を書く。無ければ ERR_NOT_READY。
func TCPAccept(id int, remote *NetEndpoint) (int, error) {
	// 期限 0 は待たない（tcp_accept は ERR_NOT_READY を返す）
	return handleResult(rawCall(_tcp_accept, uintptr(id), uintptr(unsafe.Pointer(remote)), 0, 0, 0, 0))
}

// TCPSend は b の先頭を送りの輪に入れ、入れた長さを返す（相手が受けた印ではない）。空きが無ければ ERR_NOT_READY。
func TCPSend(id int, b []byte) (int, error) {
	r, e := result(rawCall(_tcp_send_some, uintptr(id), uintptr(bufPtr(b)), uintptr(len(b)), 0, 0, 0))
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// TCPReceive は b に受ける。0 は相手が送り終えた。まだ何も無ければ ERR_NOT_READY。
func TCPReceive(id int, b []byte) (int, error) {
	// 期限 0 は待たない（tcp_recv は ERR_NOT_READY を返す）
	r, e := result(rawCall(_tcp_recv, uintptr(id), uintptr(bufPtr(b)), uintptr(len(b)), 0, 0, 0))
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// TCPFinish は送りの輪の後に FIN を送る。受けは相手が終えるまで続き、handle は Close まで呼ぶ側のもの。
func TCPFinish(id int) error {
	_, e := result(rawCall(_tcp_finish, uintptr(id), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// TCPAbort は RST を送って接続を終える。handle は Close まで呼ぶ側のもの。
func TCPAbort(id int) error {
	_, e := result(rawCall(_tcp_cancel, uintptr(id), 0, 0, 0, 0, 0))
	return errnoErr(e)
}

// TCPOptions は TCP の選び（struct n_net_tcp_options）。keep-alive は RFC 9293 の 3.8.4（時間は ns）、GiveUp は
// 3.8.3 の R2、NoDelay は Nagle を使わない、SendBytes と ReceiveBytes は輪の大きさで、置く時の 0 は変えない。
// listener の選びは受けた接続の初めの値。
type TCPOptions struct {
	KeepaliveIdle, KeepaliveInterval uint64
	GiveUp                           uint64
	KeepaliveProbes, KeepaliveOn     uint32
	NoDelay                          uint32
	reserved                         uint32
	SendBytes, ReceiveBytes          uint64
}

// TCPGetOptions は接続か listener の今の選びを返す。
func TCPGetOptions(id int) (TCPOptions, error) {
	var o TCPOptions
	_, e := result(rawCall(_tcp_options, uintptr(id), 0, uintptr(unsafe.Pointer(&o)), 0, 0, 0))
	return o, errnoErr(e)
}

// TCPSetOptions は選びを置く。
func TCPSetOptions(id int, o *TCPOptions) error {
	_, e := result(rawCall(_tcp_options, uintptr(id), uintptr(unsafe.Pointer(o)), 0, 0, 0, 0))
	return errnoErr(e)
}

// ---- 名前引き（サービス network、common/services_abi.h） ----

// 名前引きの結果の状態（enum n_dns_status）。
const (
	DNS_OK = iota
	DNS_NXDOMAIN
	DNS_NODATA
	DNS_SERVFAIL
	DNS_REFUSED
	DNS_FORMAT
	DNS_TIMEOUT
	DNS_UNREACHABLE
	DNS_CANCELLED
	DNS_RESOURCE
)

// 問う族（N_DNS_FAMILY_*）。0 は両方。
const (
	DNS_FAMILY_IPV4 = 1 // A
	DNS_FAMILY_IPV6 = 2 // AAAA
)

// DNSResult は NetResolve の答えの要約。
type DNSResult struct {
	Status, Count, TTL uint32
}

const (
	networkResolve = 1 + iota
	networkLinks
	networkResolvers
)

const (
	networkRequestBytes = 48 // struct n_network_request
	networkReplyBytes   = 24 // struct n_network_reply
	netIPBytes          = 24
	netEndpointBytes    = 32
	dnsNameTextBytes    = 254 // RFC 1035 の 2.3.4
)

func get32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func put32(b []byte, v uint32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

func netIPFrom(b []byte) NetIP {
	var ip NetIP
	ip.Family = b[0]
	ip.Zone = get32(b[4:])
	copy(ip.Bytes[:], b[8:24])
	return ip
}

// networkReply はサービスの答えの一通の頭。
type networkReply struct {
	result             int32
	status, count, ttl uint32
	last               bool
	tail               []byte
}

// networkAsk はサービス network へ一つの問いを送り、答えを読む channel を返す。
func networkAsk(op, families uint32, name string) (int, error) {
	h, err := ServiceConnect("network")
	if err != nil {
		return -1, err
	}
	q := make([]byte, networkRequestBytes+len(name))
	put32(q[0:], op)
	put32(q[4:], uint32(len(name)))
	put32(q[8:], families)
	// resolver の族は NET_ANY：機械の resolver
	copy(q[networkRequestBytes:], name)
	if _, err := ChannelSend(h, q, -1); err != nil {
		Close(h)
		return -1, err
	}
	return h, nil
}

// networkTake は来ている答えを一通取る。無ければ ERR_NOT_READY、サービスが去れば ERR_CLOSED。
func networkTake(h int, item int) (networkReply, error) {
	size, _, err := ChannelReceive(h, nil, CHANNEL_PEEK)
	if err != nil {
		return networkReply{}, err
	}
	m := make([]byte, size)
	if _, _, err := ChannelReceive(h, m, 0); err != nil {
		return networkReply{}, err
	}
	if size < networkReplyBytes {
		return networkReply{}, ERR_PROTOCOL
	}
	r := networkReply{result: int32(get32(m)), status: get32(m[4:]), count: get32(m[8:]), ttl: get32(m[12:]),
		last: get32(m[20:]) != 0, tail: m[networkReplyBytes:]}
	if len(r.tail) != int(r.count)*item {
		return networkReply{}, ERR_PROTOCOL
	}
	return r, nil
}

// localName は名前を引かずに答えられる名前：RFC 6761 の 6.3 の localhost と、その下の名前は loopback。
func localName(name string, families uint32) ([]NetIP, bool) {
	plain := name
	if len(plain) > 0 && plain[len(plain)-1] == '.' {
		plain = plain[:len(plain)-1]
	}
	lower := []byte(plain)
	for i, c := range lower {
		if 'A' <= c && c <= 'Z' {
			lower[i] = c + 'a' - 'A'
		}
	}
	text := string(lower)
	if text != "localhost" && !(len(text) > len(".localhost") && text[len(text)-len(".localhost"):] == ".localhost") {
		return nil, false
	}
	var list []NetIP
	if families == 0 || families&DNS_FAMILY_IPV6 != 0 {
		ip := NetIP{Family: NET_IPV6}
		ip.Bytes[15] = 1
		list = append(list, ip)
	}
	if families == 0 || families&DNS_FAMILY_IPV4 != 0 {
		ip := NetIP{Family: NET_IPV4}
		ip.Bytes[0], ip.Bytes[3] = 127, 1
		list = append(list, ip)
	}
	return list, true
}

// 失敗の答えの重み：二つの族の失敗のうち重いほうを言う（libc の net_resolve と同じ）。
func failureRank(e Errno) int {
	switch e {
	case ERR_CANCELLED:
		return 4
	case ERR_NOT_FOUND:
		return 3
	case ERR_UNREACHABLE:
		return 1
	}
	return 2
}

const (
	resolveTokenAnswer = 1
	resolveTokenCancel = 2
)

// NetResolve は name の族 families（0 は両方）の住所をサービス network に問う。A と AAAA は並行して問われ、
// 全部の族の答えを待つ。cancel が nil でなければ、その語が 0 でなくなる（WakeAddress で起こす）と ERR_CANCELLED で
// 終わる。並びはサービスが答えた順で、RFC 6724 の並べ替えは呼ぶ側が送りの元（NetSource）で行う。
func NetResolve(name string, families uint32, cancel *uint32) ([]NetIP, DNSResult, error) {
	if len(name) > dnsNameTextBytes {
		return nil, DNSResult{Status: DNS_FORMAT}, ERR_NAME_TOO_LONG
	}
	if list, ok := localName(name, families); ok {
		if len(list) == 0 {
			return nil, DNSResult{Status: DNS_NXDOMAIN}, ERR_NOT_FOUND
		}
		return list, DNSResult{Status: DNS_OK, Count: uint32(len(list))}, nil
	}
	h, err := networkAsk(networkResolve, families, name)
	if err != nil {
		return nil, DNSResult{Status: DNS_UNREACHABLE}, err
	}
	defer Close(h)
	q, err := EventsCreate()
	if err != nil {
		return nil, DNSResult{Status: DNS_RESOURCE}, err
	}
	defer Close(q)
	if err := EventsWatch(q, h, EVENT_RECEIVABLE|EVENT_CLOSED, resolveTokenAnswer); err != nil {
		return nil, DNSResult{Status: DNS_RESOURCE}, err
	}
	if cancel != nil {
		if err := EventsWatchAddress(q, cancel, 0, resolveTokenCancel); err != nil {
			return nil, DNSResult{Status: DNS_RESOURCE}, err
		}
	}
	var all []NetIP
	failure, failureStatus := ERR_NOT_FOUND, uint32(DNS_NXDOMAIN)
	failed := false
	ttl := ^uint32(0)
	for last := false; !last; {
		if cancel != nil && atomic.LoadUint32(cancel) != 0 {
			return nil, DNSResult{Status: DNS_CANCELLED}, ERR_CANCELLED
		}
		r, err := networkTake(h, netIPBytes)
		if err == ERR_NOT_READY {
			var got [2]Event
			if _, err := EventsWait(q, got[:], CLOCK_NEVER); err != nil {
				return nil, DNSResult{Status: DNS_UNREACHABLE}, err
			}
			continue
		}
		if err == ERR_CLOSED {
			return nil, DNSResult{Status: DNS_UNREACHABLE}, ERR_UNREACHABLE
		}
		if err != nil {
			return nil, DNSResult{Status: DNS_UNREACHABLE}, err
		}
		last = r.last
		if r.result >= 0 && r.count > 0 {
			for i := 0; i < int(r.count); i++ {
				all = append(all, netIPFrom(r.tail[i*netIPBytes:]))
			}
			ttl = min(ttl, r.ttl)
		} else if r.result < 0 {
			e := Errno(-r.result)
			if !failed || failureRank(e) > failureRank(failure) {
				failure, failureStatus, failed = e, r.status, true
			}
		}
	}
	if len(all) == 0 {
		return nil, DNSResult{Status: failureStatus}, failure
	}
	if ttl == ^uint32(0) {
		ttl = 0
	}
	return all, DNSResult{Status: DNS_OK, Count: uint32(len(all)), TTL: ttl}, nil
}

// NetworkResolvers は機械の名前引きが聞く server を返す。
func NetworkResolvers() ([]NetEndpoint, error) {
	h, err := networkAsk(networkResolvers, 0, "")
	if err != nil {
		return nil, err
	}
	defer Close(h)
	if _, _, err := ChannelReceive(h, nil, CHANNEL_PEEK|CHANNEL_WAIT); err != nil {
		return nil, err
	}
	r, err := networkTake(h, netEndpointBytes)
	if err != nil {
		return nil, err
	}
	if r.result < 0 {
		return nil, Errno(-r.result)
	}
	list := make([]NetEndpoint, r.count)
	for i := range list {
		b := r.tail[i*netEndpointBytes:]
		list[i] = NetEndpoint{IP: netIPFrom(b), Port: uint16(b[24]) | uint16(b[25])<<8}
	}
	return list, nil
}
