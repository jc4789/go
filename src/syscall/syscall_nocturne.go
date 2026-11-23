// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

// Nocturne system calls. Nocturne is not Unix: its resources are typed
// handles; documents and folders are named by full paths and read and
// written at offsets (there is no shared cursor and no working folder);
// channels carry messages; apps are launched with an explicit table of
// handles and stopped through their app handle. There are no signals.
// See docs/nocturne-native-abi.md in the Nocturne sources.

package syscall

import (
	errorspkg "errors"
	"internal/bytealg"
	"internal/oserror"
	"internal/strconv"
	"sync"
	"sync/atomic"
	"unsafe"
)

const ImplementsGetwd = true

// System call numbers (common/abi.h of Nocturne).
const (
	SYS_EXIT               = 0
	SYS_SLEEP              = 19
	SYS_YIELD              = 28
	SYS_HANDLE_CLOSE       = 128
	SYS_HANDLE_KIND        = 129
	SYS_DOCUMENT_OPEN      = 130
	SYS_DOCUMENT_READ_AT   = 131
	SYS_DOCUMENT_WRITE_AT  = 132
	SYS_DOCUMENT_SIZE      = 133
	SYS_DOCUMENT_SET_SIZE  = 134
	SYS_DOCUMENT_CLAIM     = 135
	SYS_DOCUMENT_RELEASE   = 136
	SYS_DOCUMENT_SAVE      = 137
	SYS_DOCUMENT_APPEND    = 138
	SYS_DOCUMENT_COMMIT    = 187
	SYS_DOCUMENT_INFO      = 188
	SYS_ENTRY_INFO         = 190
	SYS_ENTRY_REMOVE       = 140
	SYS_ENTRY_MOVE         = 141
	SYS_ENTRY_SET_MODIFIED = 198
	SYS_ENTRY_REPLACE      = 189
	SYS_FOLDER_CREATE      = 142
	SYS_FOLDER_LIST        = 191
	SYS_CHANNEL_PAIR       = 144
	SYS_CHANNEL_SEND       = 145
	SYS_CHANNEL_RECEIVE    = 146
	SYS_APP_LAUNCH         = 147
	SYS_SERVICE_CONNECT    = 214
	SYS_APP_RESULT         = 148
	SYS_APP_STOP           = 149
	SYS_APP_SELF           = 150
	SYS_APP_PARENT         = 151
	SYS_APP_OPEN           = 158
	SYS_APP_ID             = 159
	SYS_SYSTEM_LOG_OPEN    = 160
	SYS_RANDOM             = 165
)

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

func rawSyscall(n, a1, a2, a3, a4, a5 uintptr) int64

//go:linkname runtime_entersyscall runtime.entersyscall
func runtime_entersyscall()

//go:linkname runtime_exitsyscall runtime.exitsyscall
func runtime_exitsyscall()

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

// Syscall makes Nocturne system call n, letting other goroutines run while
// it blocks. It returns the call's non-negative result, or its result code.
//
//go:uintptrkeepalive
//go:nosplit
func Syscall(n, a1, a2, a3, a4, a5 uintptr) (r uintptr, err Errno) {
	runtime_entersyscall()
	v := rawSyscall(n, a1, a2, a3, a4, a5)
	runtime_exitsyscall()
	if v < 0 {
		return 0, Errno(-v)
	}
	return uintptr(v), 0
}

// RawSyscall is Syscall for calls that return at once.
//
//go:uintptrkeepalive
//go:nosplit
func RawSyscall(n, a1, a2, a3, a4, a5 uintptr) (r uintptr, err Errno) {
	v := rawSyscall(n, a1, a2, a3, a4, a5)
	if v < 0 {
		return 0, Errno(-v)
	}
	return uintptr(v), 0
}

func errnoErr(e Errno) error {
	if e == 0 {
		return nil
	}
	return e
}

func bytePtr(p []byte) uintptr {
	if len(p) == 0 {
		return uintptr(unsafe.Pointer(&_zero))
	}
	return uintptr(unsafe.Pointer(&p[0]))
}

// ---- handles ----

func Close(h int) error {
	_, e := RawSyscall(SYS_HANDLE_CLOSE, uintptr(h), 0, 0, 0, 0)
	return errnoErr(e)
}

// HandleKind returns the KIND_* of handle h.
func HandleKind(h int) (int, error) {
	r, e := RawSyscall(SYS_HANDLE_KIND, uintptr(h), 0, 0, 0, 0)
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

// Chdir changes the app's current folder, which
// FullPath reads and which the apps it launches inherit.
func Chdir(path string) error {
	var e Entry
	full := FullPath(path)
	if err := EntryInfo(full, &e); err != nil {
		return err
	}
	if e.Kind != KIND_FOLDER {
		return ERR_NOT_FOLDER
	}
	folderLock.Lock()
	folderNow = full
	folderLock.Unlock()
	return nil
}

// 起動の欄（runtime が持つ）：作業フォルダー、走っているプログラムの文書の完全なパス、このアプリの入力・出力・記録の
// 流れ（-1 は無い）と、端末へつながる流れ（STREAM_*）。
func runtime_start() (folder, program string, streams [3]int32, terminal uint32)

// Program は、走っているプログラムの文書の完全なパス（カーネルが起動の時に渡す）。
func Program() string {
	_, program, _, _ := runtime_start()
	return program
}

var (
	folderLock sync.RWMutex
	folderNow  string // set by Chdir
)

// Folder returns the app's current folder: its user's folder until it has one.
func Folder() string {
	folderLock.RLock()
	folder := folderNow
	folderLock.RUnlock()
	if folder == "" {
		folder, _, _, _ = runtime_start()
	}
	if folder == "" {
		folder = UserFolder()
	}
	if folder == "" {
		folder = `C:\`
	}
	return folder
}

// ---- documents ----

func DocumentOpen(path string, access int) (h int, err error) {
	p, err := pathPtr(path)
	if err != nil {
		return -1, err
	}
	r, e := Syscall(SYS_DOCUMENT_OPEN, uintptr(unsafe.Pointer(p)), uintptr(access), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

func DocumentReadAt(h int, b []byte, off int64) (n int, err error) {
	r, e := Syscall(SYS_DOCUMENT_READ_AT, uintptr(h), uintptr(off), bytePtr(b), uintptr(len(b)), 0)
	return int(r), errnoErr(e)
}

func DocumentWriteAt(h int, b []byte, off int64) (n int, err error) {
	r, e := Syscall(SYS_DOCUMENT_WRITE_AT, uintptr(h), uintptr(off), bytePtr(b), uintptr(len(b)), 0)
	return int(r), errnoErr(e)
}

func DocumentSize(h int) (int64, error) {
	r, e := RawSyscall(SYS_DOCUMENT_SIZE, uintptr(h), 0, 0, 0, 0)
	return int64(r), errnoErr(e)
}

// DocumentInfo describes the open document h as EntryInfo describes an
// entry, with no name and the size h reads.
func DocumentInfo(h int, out *Entry) error {
	_, e := Syscall(SYS_DOCUMENT_INFO, uintptr(h), uintptr(unsafe.Pointer(out)), unsafe.Sizeof(*out), 0, 0)
	return errnoErr(e)
}

func DocumentSetSize(h int, size int64) error {
	_, e := Syscall(SYS_DOCUMENT_SET_SIZE, uintptr(h), uintptr(size), 0, 0, 0)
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
	w := uintptr(0)
	if wait {
		w = 1
	}
	_, e := Syscall(SYS_DOCUMENT_CLAIM, uintptr(h), uintptr(offset), uintptr(length), uintptr(how), w)
	return errnoErr(e)
}

// DocumentRelease はハンドルが取った範囲 [offset, offset+length) そのものの錠を返す。
func DocumentRelease(h int, offset, length uint64) error {
	_, e := RawSyscall(SYS_DOCUMENT_RELEASE, uintptr(h), uintptr(offset), uintptr(length), 0, 0)
	return errnoErr(e)
}

// DocumentCommit saves what was written through h to the medium (COMMIT_*).
func DocumentCommit(h int, how int) error {
	_, e := Syscall(SYS_DOCUMENT_COMMIT, uintptr(h), uintptr(how), 0, 0, 0)
	return errnoErr(e)
}

// DocumentSave replaces the document's content atomically.
func DocumentSave(path string, data []byte) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := Syscall(SYS_DOCUMENT_SAVE, uintptr(unsafe.Pointer(p)), bytePtr(data), uintptr(len(data)), 0, 0)
	return errnoErr(e)
}

// DocumentAppend adds data at the end of the document, making it if needed.
func DocumentAppend(path string, data []byte) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := Syscall(SYS_DOCUMENT_APPEND, uintptr(unsafe.Pointer(p)), bytePtr(data), uintptr(len(data)), 0, 0)
	return errnoErr(e)
}

// ---- entries and folders ----

// Entry is an entry of a folder, or the entry a path names
// (struct n_entry). Modified is in wall seconds and ModifiedNs the
// nanoseconds within that second. ID is the entry itself on C:: it stays
// with the entry when it moves and is never given to another one. The
// calls that fill entries pass this size: the kernel writes that much of each.
type Entry struct {
	Name       [256]byte
	Kind       uint32 // KIND_DOCUMENT, KIND_FOLDER or KIND_DEVICE
	ModifiedNs uint32
	Size       uint64
	Modified   int64
	ID         uint64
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
	_, e := Syscall(SYS_ENTRY_INFO, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(out)), unsafe.Sizeof(*out), 0, 0)
	return errnoErr(e)
}

// EntryRemove removes a document or an empty folder.
func EntryRemove(path string) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := Syscall(SYS_ENTRY_REMOVE, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0)
	return errnoErr(e)
}

// EntrySetModified はパスの項目（フォルダーか文書）の更新時刻を今変える。時刻は 1970 年からの
// 壁時計の ns で、それより前は受けない。
func EntrySetModified(path string, wallNs int64) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := Syscall(SYS_ENTRY_SET_MODIFIED, uintptr(unsafe.Pointer(p)), uintptr(wallNs), 0, 0, 0)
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
	_, e := Syscall(SYS_ENTRY_MOVE, uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(t)), 0, 0, 0)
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
	_, e := Syscall(SYS_ENTRY_REPLACE, uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(t)), 0, 0, 0)
	return errnoErr(e)
}

func FolderCreate(path string) error {
	p, err := pathPtr(path)
	if err != nil {
		return err
	}
	_, e := Syscall(SYS_FOLDER_CREATE, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0)
	return errnoErr(e)
}

// FolderList fills out with the folder's entries from index start on and
// returns how many it filled.
func FolderList(path string, out []Entry, start int) (int, error) {
	p, err := pathPtr(path)
	if err != nil {
		return 0, err
	}
	var first uintptr
	if len(out) > 0 {
		first = uintptr(unsafe.Pointer(&out[0]))
	}
	r, e := Syscall(SYS_FOLDER_LIST, uintptr(unsafe.Pointer(p)), first, uintptr(len(out)), uintptr(start), unsafe.Sizeof(Entry{}))
	return int(r), errnoErr(e)
}

// ---- channels ----

// ChannelPair makes an unnamed pair of connected channel ends.
func ChannelPair() (a, b int, err error) {
	var h [2]int32
	_, e := RawSyscall(SYS_CHANNEL_PAIR, uintptr(unsafe.Pointer(&h[0])), 0, 0, 0, 0)
	if e != 0 {
		return -1, -1, e
	}
	return int(h[0]), int(h[1]), nil
}

// ChannelSend sends b as one message, with an attached document or shared
// handle (or -1).
func ChannelSend(h int, b []byte, attach int) (int, error) {
	_, e := Syscall(SYS_CHANNEL_SEND, uintptr(h), bytePtr(b), uintptr(len(b)), uintptr(attach), 0)
	if e != 0 {
		return 0, e
	}
	return len(b), nil
}

// ChannelReceive takes the next message into b. It returns the message's
// size and the handle attached to it (-1 if none).
func ChannelReceive(h int, b []byte, flags int) (n int, attached int, err error) {
	var a int32 = -1
	r, e := Syscall(SYS_CHANNEL_RECEIVE, uintptr(h), bytePtr(b), uintptr(len(b)), uintptr(flags), uintptr(unsafe.Pointer(&a)))
	return int(r), int(a), errnoErr(e)
}

// ServiceConnect opens a channel to the system service of this name
// (n_service_connect).
func ServiceConnect(name string) (int, error) {
	b := []byte(name)
	r, e := Syscall(SYS_SERVICE_CONNECT, bytePtr(b), uintptr(len(b)), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// ---- the user ----

// The accounts service's records (common/services_abi.h).
const (
	accountsOpSelf       = 2
	accountsRequestBytes = 336 // struct n_accounts_request
	accountsReplyBytes   = 192 // struct n_accounts_reply
	accountsFolderAt     = 96  // account.folder in the reply
	accountsFolderBytes  = 96
)

var userFolder struct {
	once sync.Once
	path string
}

// UserFolder is this app's user's folder, which the accounts service names
// from the kernel's identity of the app, or "" for the system's identity.
func UserFolder() string {
	userFolder.once.Do(func() {
		h, err := ServiceConnect("accounts")
		if err != nil {
			return
		}
		defer Close(h)
		var request [accountsRequestBytes]byte
		request[0] = accountsOpSelf
		var reply [accountsReplyBytes]byte
		if _, err := ChannelSend(h, request[:], -1); err != nil {
			return
		}
		n, _, err := ChannelReceive(h, reply[:], 1) // N_CHANNEL_WAIT
		if err != nil || n != len(reply) {
			return
		}
		for _, b := range reply[:8] { // result: 0 when the user is known
			if b != 0 {
				return
			}
		}
		folder := reply[accountsFolderAt : accountsFolderAt+accountsFolderBytes]
		for i, b := range folder {
			if b == 0 {
				folder = folder[:i]
				break
			}
		}
		userFolder.path = string(folder)
	})
	return userFolder.path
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
}

// The streams of a launch (struct n_launch's terminal, N_STREAM_*).
const (
	STREAM_INPUT  = 1
	STREAM_OUTPUT = 2
	STREAM_LOG    = 4
)

// terminalStreams says which of the streams given to a new app (input,
// output, log) reach this app's terminal: those that are this app's own
// streams that reach it.
func terminalStreams(given [3]int32) uint32 {
	_, _, own, terminal := runtime_start()
	var bits uint32
	for i, h := range given {
		if h < 0 {
			continue
		}
		for j, o := range own {
			if h == o && terminal&(1<<j) != 0 {
				bits |= 1 << i
			}
		}
	}
	return bits
}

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
// its streams that are this app's streams at the terminal. It returns an
// app handle.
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
	here, _, _, _ := runtime_start()
	folderLock.RLock()
	if folder == "" {
		folder = folderNow
	}
	folderLock.RUnlock()
	if folder == "" {
		folder = here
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
	var given [3]int32
	for i, h := range streams {
		given[i] = int32(h)
	}
	l := launch{
		arguments:   &a[0],
		environment: &s[0],
		handles:     &hs[0],
		argumentLen: uint32(len(args)),
		envLen:      uint32(len(env)),
		handleLen:   uint32(len(handles)),
		folder:      f,
		input:       given[0],
		output:      given[1],
		log:         given[2],
		terminal:    terminalStreams(given),
		interrupts:  -1,
		grant:       -1,
	}
	r, e := Syscall(SYS_APP_LAUNCH, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&l)), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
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
	_, e := Syscall(SYS_APP_RESULT, uintptr(h), uintptr(deadline), uintptr(unsafe.Pointer(&end)), 0, 0)
	return end, errnoErr(e)
}

// AppStop asks the app to stop; there are no signals.
func AppStop(h int, flags int) error {
	_, e := RawSyscall(SYS_APP_STOP, uintptr(h), uintptr(flags), 0, 0, 0)
	return errnoErr(e)
}

// AppID returns the identifier of a running app (0 once it has ended).
func AppID(h int) (int, error) {
	r, e := RawSyscall(SYS_APP_ID, uintptr(h), 0, 0, 0, 0)
	return int(r), errnoErr(e)
}

// AppOpen returns a handle on the running app with identifier id.
func AppOpen(id int) (int, error) {
	r, e := RawSyscall(SYS_APP_OPEN, uintptr(id), 0, 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

func Getpid() int {
	r, _ := RawSyscall(SYS_APP_SELF, 0, 0, 0, 0, 0)
	return int(r)
}

func Getppid() int {
	r, _ := RawSyscall(SYS_APP_PARENT, 0, 0, 0, 0, 0)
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
	_, e := RawSyscall(SYS_RANDOM, bytePtr(b), uintptr(len(b)), 0, 0, 0)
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
// (struct n_start); -1 for a stream it was not given.
var (
	Stdin  = startStream(0)
	Stdout = startStream(1)
	Stderr = startStream(2)
)

func startStream(i int) int {
	_, _, streams, _ := runtime_start()
	return int(streams[i])
}

// SystemLogOpen returns a handle that writes to the system log.
func SystemLogOpen() (int, error) {
	r, e := RawSyscall(SYS_SYSTEM_LOG_OPEN, 0, 0, 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// Mkdir is FolderCreate; Nocturne folders have no permission bits.
func Mkdir(path string, mode uint32) error {
	return FolderCreate(path)
}

// SysProcAttr holds Nocturne-specific launch options; there are none yet.
type SysProcAttr struct{}

// ---- 事象の列 ----

// 事象の列と番地の待ちの呼出しの番号。
const (
	SYS_WAKE_ADDRESS         = 49
	SYS_EVENTS_CREATE        = 152
	SYS_EVENTS_WATCH         = 153
	SYS_EVENTS_UNWATCH       = 154
	SYS_EVENTS_WATCH_ADDRESS = 155
	SYS_EVENTS_WAIT          = 157
)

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
	r, e := RawSyscall(SYS_EVENTS_CREATE, 0, 0, 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// EventsWatch は h が interest のどれかに用意できている間、列 q に token で報せる。
func EventsWatch(q, h int, interest uint32, token uint64) error {
	_, e := RawSyscall(SYS_EVENTS_WATCH, uintptr(q), uintptr(h), uintptr(interest), uintptr(token), 0)
	return errnoErr(e)
}

// EventsWatchAddress は addr の語が起こされるか expected と違う値になると、列 q に token で一度報せる。
func EventsWatchAddress(q int, addr *uint32, expected uint32, token uint64) error {
	_, e := RawSyscall(SYS_EVENTS_WATCH_ADDRESS, uintptr(q), uintptr(unsafe.Pointer(addr)), uintptr(expected), uintptr(token), 0)
	return errnoErr(e)
}

// EventsUnwatch は token の見張りを外す。
func EventsUnwatch(q int, token uint64) error {
	_, e := RawSyscall(SYS_EVENTS_UNWATCH, uintptr(q), uintptr(token), 0, 0, 0)
	return errnoErr(e)
}

// EventsWait は deadline まで列 q の報せを待ち、events に書いた数を返す（期限で 0）。
func EventsWait(q int, events []Event, deadline uint64) (int, error) {
	if len(events) == 0 {
		return 0, ERR_INVALID
	}
	r, e := Syscall(SYS_EVENTS_WAIT, uintptr(q), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)), uintptr(deadline), 0)
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// WakeAddress は addr の語を待つ者を count まで（0 は全部）起こし、その語を見張る列に報せる。
func WakeAddress(addr *uint32, count int) error {
	_, e := RawSyscall(SYS_WAKE_ADDRESS, uintptr(unsafe.Pointer(addr)), uintptr(count), 0, 0, 0)
	return errnoErr(e)
}

// ---- 網 ----

// 網の呼出しの番号（common/abi.h の網の核の塊、型は common/net_abi.h）。socket は handle（KIND_TCP、KIND_UDP）で、
// Close が終える。どの呼出しも待たない：ERR_NOT_READY は socket の事象（EVENT_RECEIVABLE、EVENT_SENDABLE）を
// 事象の列で待てという意味。
const (
	SYS_NET_ADAPTERS    = 400
	SYS_NET_ADDRESSES   = 402
	SYS_NET_SOURCE      = 407
	SYS_NET_UDP_OPEN    = 414
	SYS_NET_UDP_SEND    = 415
	SYS_NET_UDP_RECEIVE = 416
	SYS_NET_UDP_JOIN    = 417
	SYS_NET_TCP_CONNECT = 418
	SYS_NET_TCP_LISTEN  = 419
	SYS_NET_TCP_ACCEPT  = 420
	SYS_NET_TCP_SEND    = 421
	SYS_NET_TCP_RECEIVE = 422
	SYS_NET_TCP_FINISH  = 423
	SYS_NET_TCP_ABORT   = 424
	SYS_NET_TCP_STATUS  = 425
	SYS_NET_TCP_OPTIONS = 426
	SYS_NET_ENDPOINTS   = 430
)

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
		n, e := RawSyscall(SYS_NET_ADAPTERS, 0, 0, 0, 0, 0)
		if e != 0 {
			return nil, e
		}
		if n == 0 {
			return nil, nil
		}
		list := make([]NetAdapter, n)
		m, e := RawSyscall(SYS_NET_ADAPTERS, uintptr(unsafe.Pointer(&list[0])), n, 0, 0, 0)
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
		n, e := RawSyscall(SYS_NET_ADDRESSES, 0, 0, 0, 0, 0)
		if e != 0 {
			return nil, e
		}
		if n == 0 {
			return nil, nil
		}
		list := make([]NetAddress, n)
		m, e := RawSyscall(SYS_NET_ADDRESSES, uintptr(unsafe.Pointer(&list[0])), n, 0, 0, 0)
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
	_, e := RawSyscall(SYS_NET_SOURCE, uintptr(unsafe.Pointer(destination)), uintptr(unsafe.Pointer(&source)),
		uintptr(unsafe.Pointer(&adapter)), 0, 0)
	return source, adapter, errnoErr(e)
}

// NetEndpoints は socket の手元と相手の端を書く（どちらも nil 可）。UDP の socket と listener の相手は族が NET_ANY。
func NetEndpoints(id int, local, remote *NetEndpoint) error {
	_, e := RawSyscall(SYS_NET_ENDPOINTS, uintptr(id), uintptr(unsafe.Pointer(local)), uintptr(unsafe.Pointer(remote)), 0, 0)
	return errnoErr(e)
}

type netUDPOpen struct {
	Local   NetEndpoint
	Adapter uint32
	Cap     int32
}

// UDPOpen は local に立つ UDP の socket の handle を返す。族が NET_ANY なら両方の族の全部の住所、住所の bytes が 0
// ならその族の全部の住所に立ち、port 0 は空いた port を選ぶ。
func UDPOpen(local *NetEndpoint) (int, error) {
	open := netUDPOpen{Local: *local, Cap: -1}
	r, e := RawSyscall(SYS_NET_UDP_OPEN, uintptr(unsafe.Pointer(&open)), 0, 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

type netSend struct {
	To    NetEndpoint
	Data  *byte
	Bytes uint64
}

// UDPSend は b を一つの datagram で to へ送る。送りの輪に入らなければ ERR_NOT_READY。
func UDPSend(id int, to *NetEndpoint, b []byte) (int, error) {
	send := netSend{To: *to, Bytes: uint64(len(b))}
	if len(b) > 0 {
		send.Data = &b[0]
	}
	r, e := RawSyscall(SYS_NET_UDP_SEND, uintptr(id), uintptr(unsafe.Pointer(&send)), 1, 0, 0)
	if e != 0 {
		return 0, e
	}
	if r != 1 {
		return 0, ERR_NOT_READY
	}
	return len(b), nil
}

type netReceived struct {
	From     NetEndpoint
	To       NetIP
	Adapter  uint32
	reserved uint32
	Data     *byte
	Capacity uint64
	Bytes    uint64
}

// UDPReceive は待たずに一つの datagram を b に受け、datagram の長さ（b より長ければ入った分だけ書いた）と
// 送り手を返す。無ければ ERR_NOT_READY。
func UDPReceive(id int, b []byte) (int, NetEndpoint, error) {
	received := netReceived{Capacity: uint64(len(b))}
	if len(b) > 0 {
		received.Data = &b[0]
	}
	r, e := RawSyscall(SYS_NET_UDP_RECEIVE, uintptr(id), uintptr(unsafe.Pointer(&received)), 1, 0, 0)
	if e != 0 {
		return 0, NetEndpoint{}, e
	}
	if r == 0 {
		return 0, NetEndpoint{}, ERR_NOT_READY
	}
	return int(received.Bytes), received.From, nil
}

// UDPJoin は IPv6 の multicast の群に adapter で入る・出る（MLDv2）。adapter が 0 なら group の zone の adapter。
func UDPJoin(id int, group *NetIP, adapter uint32, enter bool) error {
	in := uintptr(0)
	if enter {
		in = 1
	}
	_, e := RawSyscall(SYS_NET_UDP_JOIN, uintptr(id), uintptr(unsafe.Pointer(group)), uintptr(adapter), in, 0)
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
	_, e := RawSyscall(SYS_NET_TCP_STATUS, uintptr(id), uintptr(unsafe.Pointer(&status)), 0, 0, 0)
	return status, errnoErr(e)
}

// TCPResult は握手の行方：立っているか順に閉じたなら nil、握手の途中なら ERR_NOT_READY、ほかは終わったわけ。
func TCPResult(id int) error {
	status, err := TCPGetStatus(id)
	switch {
	case err != nil:
		return err
	case status.State == TCP_SYN_SENT || status.State == TCP_SYN_RECEIVED:
		return ERR_NOT_READY
	case status.State == TCP_CLOSED && status.Result < 0:
		return Errno(-status.Result)
	}
	return nil
}

// TCPConnect は remote へ <SYN> を出してすぐ接続の handle を返す。local は手元の端（nil はシステムが選ぶ）。
// 握手の行方は TCPResult が言い、終われば socket は EVENT_SENDABLE。
func TCPConnect(remote, local *NetEndpoint) (int, error) {
	r, e := RawSyscall(SYS_NET_TCP_CONNECT, uintptr(unsafe.Pointer(remote)), uintptr(unsafe.Pointer(local)), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// TCPListen は local（族が NET_ANY なら両方の族、住所の bytes が 0 ならその族の全部の住所）で受ける listener の
// handle を返す。backlog（0 以下はシステムの既定）まで、TCPAccept が取るまで接続を持つ。
func TCPListen(local *NetEndpoint, backlog int) (int, error) {
	if backlog < 0 {
		backlog = 0
	}
	r, e := RawSyscall(SYS_NET_TCP_LISTEN, uintptr(unsafe.Pointer(local)), uintptr(backlog), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// TCPAccept は listener の次の立った接続を取り、相手の端を書く。無ければ ERR_NOT_READY。
func TCPAccept(id int, remote *NetEndpoint) (int, error) {
	r, e := RawSyscall(SYS_NET_TCP_ACCEPT, uintptr(id), uintptr(unsafe.Pointer(remote)), 0, 0, 0)
	if e != 0 {
		return -1, e
	}
	return int(r), nil
}

// TCPSend は b の先頭を送りの輪に入れ、入れた長さを返す（相手が受けた印ではない）。空きが無ければ ERR_NOT_READY。
func TCPSend(id int, b []byte) (int, error) {
	r, e := RawSyscall(SYS_NET_TCP_SEND, uintptr(id), bytePtr(b), uintptr(len(b)), 0, 0)
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// TCPReceive は b に受ける。0 は相手が送り終えた。まだ何も無ければ ERR_NOT_READY。
func TCPReceive(id int, b []byte) (int, error) {
	r, e := RawSyscall(SYS_NET_TCP_RECEIVE, uintptr(id), bytePtr(b), uintptr(len(b)), 0, 0)
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// TCPFinish は送りの輪の後に FIN を送る。受けは相手が終えるまで続き、handle は Close まで呼ぶ側のもの。
func TCPFinish(id int) error {
	_, e := RawSyscall(SYS_NET_TCP_FINISH, uintptr(id), 0, 0, 0, 0)
	return errnoErr(e)
}

// TCPAbort は RST を送って接続を終える。handle は Close まで呼ぶ側のもの。
func TCPAbort(id int) error {
	_, e := RawSyscall(SYS_NET_TCP_ABORT, uintptr(id), 0, 0, 0, 0)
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
	_, e := RawSyscall(SYS_NET_TCP_OPTIONS, uintptr(id), 0, uintptr(unsafe.Pointer(&o)), 0, 0)
	return o, errnoErr(e)
}

// TCPSetOptions は選びを置く。
func TCPSetOptions(id int, o *TCPOptions) error {
	_, e := RawSyscall(SYS_NET_TCP_OPTIONS, uintptr(id), uintptr(unsafe.Pointer(o)), 0, 0, 0)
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
