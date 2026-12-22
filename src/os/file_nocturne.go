// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"internal/poll"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Nocturne のファイルとノード（Nocturne の docs/nocturne-native-abi.md の §3）。パスは、プロセスが持つノードのハンドルの
// 中で解き（syscall.Resolve）、読み書きは io_ring の提出で行う（internal/poll）。共有の位置は OS に無いので、Read と
// Write と Seek の位置は poll.FD が持つ。

func fixLongPath(path string) string {
	return path
}

const (
	fileStore   uint8 = 0 // ストアのファイルまたはノード
	fileNull    uint8 = 1 // DevNull または入力チャンネル無し
	fileLog     uint8 = 2 // 出力チャンネルが無い GUI 起動時の n_log フォールバック
	fileChannel uint8 = 3 // コマンド入出力または os.Pipe のチャンネル

	commandTextChunkBytes = 16384
)

// file は *File の中身。間接にするのは、os の使い手がこれを書き換えて、後片付けが別のハンドルを閉じないため。
type file struct {
	pfd        poll.FD
	name       string
	dirinfo    atomic.Pointer[dirInfo] // ノードの子を読んでいる間だけある
	appendMode bool                    // 書き込みを終わりに足す
	sync       bool                    // 書き込みごとに媒体を待つ
	kind       uint8                   // fileStore / fileNull / fileLog / fileChannel
	chFlags    uint64                  // N_COMMAND_TEXT_* 送信フラグ
	chNoClose  bool                    // 複製できない共有ハンドルを閉じない
	chIsPipe   bool                    // os.Pipe() が作ったチャンネル端
	chIsCmdOut bool                    // 親から渡されたコマンド出力チャンネル
	chClosed   atomic.Bool             // chNoClose 用の閉鎖状態
	chMu       sync.Mutex              // チャンネル読み取りの残余バッファ保護
	chBuf      []byte
	chOff      int
	cleanup    runtime.Cleanup
}

// fd は、開いたファイルのハンドル。
func (f *File) fd() uintptr {
	if f == nil || f.kind == fileNull || f.kind == fileLog {
		return ^uintptr(0)
	}
	return uintptr(f.pfd.Sysfd)
}

// newFileFromNewFile は、ハンドル fd と名前 name の File。fd がハンドルでなければ nil。
func newFileFromNewFile(fd uintptr, name string) *File {
	if int64(fd) <= 0 {
		return nil
	}
	return newFile(core.Handle(fd), name)
}

func newFile(h core.Handle, name string) *File {
	f := &File{&file{name: name, kind: fileStore}}
	f.pfd.ZeroReadIsEOF = true
	f.pfd.Init(int64(h), true, 0, 0)
	f.cleanup = runtime.AddCleanup(f, func(file *file) { file.close() }, f.file)
	return f
}

func newNullFile(name string) *File {
	return &File{&file{name: name, kind: fileNull}}
}

func newLogFile(name string) *File {
	return &File{&file{name: name, kind: fileLog}}
}

func newChannelFile(h core.Handle, name string, textFlags uint64, canRead, canWrite, isPipe, isCmdOut, noClose bool) (*File, error) {
	var rEv, wEv uint64
	if canRead {
		rEv = core.ChannelReceivable
	}
	if canWrite {
		wEv = core.ChannelSendable
	}
	f := &File{&file{
		name:       name,
		kind:       fileChannel,
		chFlags:    textFlags,
		chNoClose:  noClose,
		chIsPipe:   isPipe,
		chIsCmdOut: isCmdOut,
	}}
	if err := f.pfd.Init(int64(h), false, rEv, wEv); err != nil {
		return nil, err
	}
	if !noClose {
		f.cleanup = runtime.AddCleanup(f, func(file *file) { file.close() }, f.file)
	}
	return f, nil
}

func writeLogLines(b []byte) {
	for len(b) > 0 {
		end := len(b)
		for i, c := range b {
			if c == '\n' {
				end = i
				break
			}
		}
		line := b[:end]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			_ = core.Log(string(line))
		}
		if end < len(b) {
			b = b[end+1:]
		} else {
			break
		}
	}
}

func epipecheck(file *File, e error) {}

// DevNull は「何もしない物」の名前。Nocturne は装置のファイルを持たないので、os はこの名前を、読みがすぐ終わり、書き込みを
// 捨てる File として開く。
const DevNull = "NUL"

// syscallMode：Nocturne のノードとファイルは許可の bit を持たない。
func syscallMode(i FileMode) uint32 {
	return 0
}

// openAccess は、開く旗の、ファイルの権利。
func openAccess(flag int) uint64 {
	access := uint64(core.AccessCommon)
	switch flag & syscall.O_ACCMODE {
	case O_RDONLY:
		access |= core.StoreAccessRead
	case O_WRONLY:
		access |= core.StoreAccessWrite
	default:
		access |= core.StoreAccessRead | core.StoreAccessWrite
	}
	return access
}

// openFileNolog は OpenFile の Nocturne の実装。
func openFileNolog(name string, flag int, perm FileMode) (*File, error) {
	if name == DevNull {
		return newNullFile(name), nil
	}
	var params core.Frame
	if flag&O_CREATE != 0 {
		flags := uint64(core.StoreOpenCreate)
		if flag&O_EXCL != 0 {
			flags |= core.StoreOpenNew
		}
		params = core.StoreOpenFrame(flags, core.TypeFile)
	}
	h, err := syscall.Open(name, openAccess(flag), params)
	if err != nil {
		return nil, &PathError{Op: "open", Path: name, Err: err}
	}
	f := newFile(h, name)
	f.pfd.Append = flag&O_APPEND != 0
	f.sync = flag&O_SYNC != 0
	if flag&O_TRUNC != 0 && flag&syscall.O_ACCMODE != O_RDONLY {
		if err := f.setSize(0); err != nil {
			f.Close()
			return nil, &PathError{Op: "open", Path: name, Err: err}
		}
	}
	return f, nil
}

func openDirNolog(name string) (*File, error) {
	h, err := syscall.Open(name, core.StoreAccessRead|core.AccessCommon, nil)
	if err != nil {
		return nil, &PathError{Op: "open", Path: name, Err: err}
	}
	return newFile(h, name), nil
}

// Close は File を閉じる。二度目の Close は誤りを返す。
func (f *File) Close() error {
	if f == nil {
		return ErrInvalid
	}
	return f.file.close()
}

func (file *file) close() error {
	if file == nil {
		return syscall.EINVAL
	}
	if file.kind == fileNull || file.kind == fileLog {
		return nil
	}
	if file.chNoClose {
		if !file.chClosed.CompareAndSwap(false, true) {
			return &PathError{Op: "close", Path: file.name, Err: ErrClosed}
		}
		return nil
	}
	if info := file.dirinfo.Swap(nil); info != nil {
		info.close()
	}
	var err error
	if e := file.pfd.Close(); e != nil {
		if e == poll.ErrFileClosing {
			e = ErrClosed
		}
		err = &PathError{Op: "close", Path: file.name, Err: e}
	}
	file.cleanup.Stop()
	return err
}

// read は、今の位置から len(b) byte まで読む。
func (f *File) read(b []byte) (n int, err error) {
	switch f.kind {
	case fileNull, fileLog:
		return 0, io.EOF
	case fileChannel:
		if f.chNoClose && f.chClosed.Load() {
			return 0, ErrClosed
		}
		if len(b) == 0 {
			return 0, nil
		}
		f.chMu.Lock()
		defer f.chMu.Unlock()
		if f.chOff < len(f.chBuf) {
			n = copy(b, f.chBuf[f.chOff:])
			f.chOff += n
			if f.chOff >= len(f.chBuf) {
				f.chBuf = nil
				f.chOff = 0
			}
			return n, nil
		}
		h := core.Handle(f.pfd.Sysfd)
		for {
			var fr core.Frame
			_, rerr := f.pfd.ReadReady(func() (int, error) {
				var e error
				fr, e = h.ReceiveFrame()
				if e != nil {
					return 0, e
				}
				return 1, nil
			})
			runtime.KeepAlive(f)
			if rerr == core.ErrClosed {
				return 0, io.EOF
			}
			if rerr != nil {
				return 0, rerr
			}
			data, _, isDone := core.DecodeCommandFrame(fr)
			fr.CloseHandles()
			if isDone || len(data) == 0 {
				continue
			}
			n = copy(b, data)
			if n < len(data) {
				f.chBuf = data[n:]
				f.chOff = 0
			}
			return n, nil
		}
	}
	n, err = f.pfd.Read(b)
	runtime.KeepAlive(f)
	return n, err
}

// pread は、位置 off から len(b) byte まで読む。終わりは、数 0 と誤り nil。
func (f *File) pread(b []byte, off int64) (n int, err error) {
	switch f.kind {
	case fileNull, fileLog:
		return 0, nil
	case fileChannel:
		return 0, syscall.ESPIPE
	}
	n, err = f.pfd.Pread(b, off)
	runtime.KeepAlive(f)
	if err == io.EOF {
		err = nil
	}
	return n, err
}

// write は、今の位置（追記なら終わり）に b を書く。
func (f *File) write(b []byte) (n int, err error) {
	switch f.kind {
	case fileNull:
		return len(b), nil
	case fileLog:
		writeLogLines(b)
		return len(b), nil
	case fileChannel:
		if f.chNoClose && f.chClosed.Load() {
			return 0, ErrClosed
		}
		if len(b) == 0 {
			return 0, nil
		}
		h := core.Handle(f.pfd.Sysfd)
		total := 0
		for len(b) > 0 {
			chunk := b
			if len(chunk) > commandTextChunkBytes {
				chunk = chunk[:commandTextChunkBytes]
			}
			frame := core.BuildCommandText(f.chFlags, chunk)
			_, werr := f.pfd.WriteReady(func() (int, error) {
				e := h.Send(frame)
				if e == core.ErrNoMemory {
					return 0, core.ErrNotReady
				}
				if e != nil {
					return 0, e
				}
				return len(chunk), nil
			})
			runtime.KeepAlive(f)
			if werr != nil {
				return total, werr
			}
			total += len(chunk)
			b = b[len(chunk):]
		}
		return total, nil
	}
	n, err = f.pfd.Write(b)
	if err == nil && f.sync {
		err = f.commit()
	}
	runtime.KeepAlive(f)
	return n, err
}

// pwrite は、位置 off に b を書く。
func (f *File) pwrite(b []byte, off int64) (n int, err error) {
	switch f.kind {
	case fileNull:
		return len(b), nil
	case fileLog, fileChannel:
		return 0, syscall.ESPIPE
	}
	n, err = f.pfd.Pwrite(b, off)
	if err == nil && f.sync {
		err = f.commit()
	}
	runtime.KeepAlive(f)
	return n, err
}

// seek は、次の Read と Write の位置を変える。
func (f *File) seek(offset int64, whence int) (ret int64, err error) {
	switch f.kind {
	case fileNull:
		return 0, nil
	case fileLog, fileChannel:
		return 0, syscall.ESPIPE
	}
	if info := f.dirinfo.Swap(nil); info != nil {
		// 次にノードとして読む時は、子の一覧を初めから読む。
		info.close()
	}
	ret, err = f.pfd.Seek(offset, whence, func() (int64, error) {
		info, _, err := core.Handle(f.pfd.Sysfd).Info()
		return int64(info.Size), err
	})
	runtime.KeepAlive(f)
	return ret, err
}

func (f *File) commit() error {
	_, _, err := f.pfd.Call(core.StoreCommit, nil, 0, nil)
	return err
}

func (f *File) setSize(size uint64) error {
	_, _, err := f.pfd.Call(core.StoreSetSize, unsafe.Pointer(&size), unsafe.Sizeof(size), nil)
	return err
}

// Truncate は、ファイルの大きさを変える。位置は変えない。
func (f *File) Truncate(size int64) error {
	if err := f.checkValid("truncate"); err != nil {
		return err
	}
	if size < 0 {
		return &PathError{Op: "truncate", Path: f.name, Err: syscall.EINVAL}
	}
	if f.kind == fileNull {
		return nil
	}
	if f.kind != fileStore {
		return &PathError{Op: "truncate", Path: f.name, Err: syscall.EINVAL}
	}
	if err := f.setSize(uint64(size)); err != nil {
		return f.wrapErr("truncate", err)
	}
	return nil
}

// Sync は、このハンドルで書いた中身をコミットし、媒体に載ってから戻る（N_STORE_COMMIT）。
func (f *File) Sync() error {
	if err := f.checkValid("sync"); err != nil {
		return err
	}
	if f.kind != fileStore {
		return nil
	}
	if err := f.commit(); err != nil {
		return f.wrapErr("sync", err)
	}
	return nil
}

// Truncate は、名前のファイルの大きさを変える。
func Truncate(name string, size int64) error {
	f, err := OpenFile(name, O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Truncate(size); err != nil {
		return &PathError{Op: "truncate", Path: name, Err: underlyingError(err)}
	}
	return nil
}

// Remove は、名前のファイルか、空のノードを消す。
func Remove(name string) error {
	parent, child, err := syscall.OpenParent(name, core.StoreAccessRead|core.StoreAccessWrite|core.AccessCommon)
	if err != nil {
		return &PathError{Op: "remove", Path: name, Err: err}
	}
	defer parent.Close()
	// ストアはノードを下の全部と一緒に消す。Remove が消すのは空のノードだけ。
	h, err := parent.Open(child, core.StoreAccessRead|core.AccessQuery, nil)
	if err != nil {
		return &PathError{Op: "remove", Path: name, Err: err}
	}
	empty, err := isEmptyNode(h)
	if err != nil {
		return &PathError{Op: "remove", Path: name, Err: err}
	}
	if !empty {
		return &PathError{Op: "remove", Path: name, Err: syscall.ENOTEMPTY}
	}
	if err := removeChild(parent, child); err != nil {
		return &PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

// removeChild は、ノード parent の子 name を、下の全部と一緒に消す（N_STORE_REMOVE）。
func removeChild(parent core.Handle, name string) error {
	args := core.StoreName{Name: core.MakeText(name)}
	_, err := parent.Do(core.StoreRemove, unsafe.Pointer(&args), unsafe.Sizeof(args))
	runtime.KeepAlive(name)
	return err
}

// isEmptyNode は、h がファイルか、子の無いノードか。h を閉じる。
func isEmptyNode(h core.Handle) (bool, error) {
	f := newFile(h, "")
	defer f.Close()
	info, frame, err := h.Info()
	if err != nil {
		return false, err
	}
	if frame.Text(info.Type) == core.TypeFile {
		return true, nil
	}
	d := new(dirInfo)
	defer d.close()
	child, err := d.next(&f.pfd)
	return child == nil, err
}

func rename(oldname, newname string) error {
	const access = core.StoreAccessRead | core.StoreAccessWrite | core.AccessCommon
	from, oldChild, err := syscall.OpenParent(oldname, access)
	if err != nil {
		return &LinkError{"rename", oldname, newname, err}
	}
	defer from.Close()
	to, newChild, err := syscall.OpenParent(newname, access)
	if err != nil {
		return &LinkError{"rename", oldname, newname, err}
	}
	defer to.Close()
	// ファイルは、ある名前を同じコミットで取る（N_STORE_REPLACE）。
	args := core.StoreMoveArgs{Name: core.MakeText(oldChild), To: to, ToName: core.MakeText(newChild)}
	_, err = from.Do(core.StoreReplace, unsafe.Pointer(&args), unsafe.Sizeof(args))
	runtime.KeepAlive(oldChild)
	runtime.KeepAlive(newChild)
	if err != nil {
		return &LinkError{"rename", oldname, newname, err}
	}
	return nil
}

// chmod：Nocturne のノードとファイルは許可の bit を持たないので、変える物は無い。物があることだけを確かめる。
func chmod(name string, mode FileMode) error {
	if _, err := Stat(name); err != nil {
		return &PathError{Op: "chmod", Path: name, Err: underlyingError(err)}
	}
	return nil
}

func (f *File) chmod(mode FileMode) error {
	return f.checkValid("chmod")
}

// Chtimes は、名前の物の modified を mtime にする（N_STORE_SET_MODIFIED）。Nocturne は読んだ時刻を持たないので、atime は
// 使わない。mtime がゼロの値なら変えない。
func Chtimes(name string, atime time.Time, mtime time.Time) error {
	if mtime.IsZero() {
		if _, err := Stat(name); err != nil {
			return &PathError{Op: "chtimes", Path: name, Err: underlyingError(err)}
		}
		return nil
	}
	h, err := syscall.Open(name, core.StoreAccessWrite|core.AccessCommon, nil)
	if err != nil {
		return &PathError{Op: "chtimes", Path: name, Err: err}
	}
	defer h.Close()
	t := mtime.UnixNano()
	if _, err := h.Do(core.StoreSetModified, unsafe.Pointer(&t), unsafe.Sizeof(t)); err != nil {
		return &PathError{Op: "chtimes", Path: name, Err: err}
	}
	return nil
}

// Pipe は、Nocturne のネイティブチャンネル対（n_channel_create）を N_COMMAND_TEXT_SCHEMA で結ぶ一対の File を返す。
func Pipe() (r *File, w *File, err error) {
	a, b, err := core.CreateChannel(core.StartupFrame().Job)
	if err != nil {
		return nil, nil, NewSyscallError("pipe", err)
	}
	r, err = newChannelFile(a, "|0", 0, true, false, true, false, false)
	if err != nil {
		a.Close()
		b.Close()
		return nil, nil, NewSyscallError("pipe", err)
	}
	w, err = newChannelFile(b, "|1", core.CommandTextNoNewline, false, true, true, false, false)
	if err != nil {
		r.Close()
		b.Close()
		return nil, nil, NewSyscallError("pipe", err)
	}
	return r, w, nil
}

// Link、Symlink、readlink：Nocturne のノードの木はリンクを持たない。
func Link(oldname, newname string) error {
	return &LinkError{"link", oldname, newname, syscall.ENOTSUP}
}

func Symlink(oldname, newname string) error {
	return &LinkError{"symlink", oldname, newname, syscall.ENOTSUP}
}

func readlink(name string) (string, error) {
	return "", &PathError{Op: "readlink", Path: name, Err: syscall.EINVAL}
}

// Chown、Lchown、(*File).Chown：ノードとファイルは持ち主を持たない（権利はハンドルで決まる）。
func Chown(name string, uid, gid int) error {
	return &PathError{Op: "chown", Path: name, Err: syscall.ENOTSUP}
}

func Lchown(name string, uid, gid int) error {
	return &PathError{Op: "lchown", Path: name, Err: syscall.ENOTSUP}
}

func (f *File) Chown(uid, gid int) error {
	if err := f.checkValid("chown"); err != nil {
		return err
	}
	return &PathError{Op: "chown", Path: f.name, Err: syscall.ENOTSUP}
}

// tempDir は、TMPDIR がプロセス内で設定されていればそれを優先し、無ければプログラムのノードの下の一時の型のノードを返す。
func tempDir() string {
	if dir := Getenv("TMPDIR"); dir != "" {
		return dir
	}
	dir, err := programNode("node_temp")
	if err != nil {
		return ""
	}
	return dir
}

// Chdir は、今のフォルダーを、このノードにする。
func (f *File) Chdir() error {
	if err := f.checkValid("chdir"); err != nil {
		return err
	}
	path, err := core.Handle(f.pfd.Sysfd).Path()
	if err == nil {
		err = syscall.Chdir(path)
	}
	if err != nil {
		return &PathError{Op: "chdir", Path: f.name, Err: err}
	}
	return nil
}

func (f *File) setDeadline(t time.Time) error {
	if err := f.checkValid("SetDeadline"); err != nil {
		return err
	}
	return f.pfd.SetDeadline(t)
}

func (f *File) setReadDeadline(t time.Time) error {
	if err := f.checkValid("SetReadDeadline"); err != nil {
		return err
	}
	return f.pfd.SetReadDeadline(t)
}

func (f *File) setWriteDeadline(t time.Time) error {
	if err := f.checkValid("SetWriteDeadline"); err != nil {
		return err
	}
	return f.pfd.SetWriteDeadline(t)
}

// checkValid は、f が使えるか。
func (f *File) checkValid(op string) error {
	if f == nil {
		return ErrInvalid
	}
	return nil
}

func ignoringEINTR(fn func() error) error {
	return fn()
}

func ignoringEINTR2[T any](fn func() (T, error)) (T, error) {
	return fn()
}
