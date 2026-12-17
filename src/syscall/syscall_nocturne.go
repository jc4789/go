// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Nocturne の syscall。資源は型付きのハンドルで、プロセスが持つのは、起動のフレームのハンドルと、起動した者が渡した
// ハンドルだけである（Nocturne の docs/nocturne-native-abi.md の §1、§3、§5）。パスの文字列で物を開く口は OS に無いので、
// パスは、プロセスが持つノードのハンドルの中で解く（§3 の「ISO C の stdio」と同じ決まり）。標準の入出力、引数の文字列の
// 並び、プロセスの外から来る環境の変数、シグナルは無い。

package syscall

import (
	"internal/nocturne/core"
	"sync"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

const ImplementsGetwd = true

// Errno は OS の失敗の種類。
type Errno = core.Error

// Go の移植できるパッケージが使う失敗の名前。
const (
	EINVAL       = core.ErrInvalid
	ENOENT       = core.ErrNotFound
	EEXIST       = core.ErrExists
	EPERM        = core.ErrDenied
	EACCES       = core.ErrDenied
	ENOTDIR      = core.ErrWrongType
	EISDIR       = core.ErrWrongType
	ENOTEMPTY    = core.ErrNotEmpty
	ENAMETOOLONG = core.ErrTooLarge
	EBADF        = core.ErrNoHandle
	EIO          = core.ErrIO
	ENOMEM       = core.ErrNoMemory
	ENOSPC       = core.ErrNoSpace
	EAGAIN       = core.ErrNotReady
	EBUSY        = core.ErrBusy
	ETIMEDOUT    = core.ErrTimeout
	EPIPE        = core.ErrClosed
	ENOSYS       = core.ErrUnsupported
	ENOTSUP      = core.ErrUnsupported
	EOPNOTSUPP   = core.ErrUnsupported
	ESPIPE       = core.ErrWrongType
	EINTR        = core.ErrCancelled
	ERANGE       = core.ErrTooLarge
	EFAULT       = core.ErrBadAddress
)

// os.OpenFile の旗。os がこれを開く時の権利と引数の NFrame にする。
const (
	O_RDONLY  = 0x0
	O_WRONLY  = 0x1
	O_RDWR    = 0x2
	O_ACCMODE = 0x3
	O_CREAT   = 0x40
	O_EXCL    = 0x80
	O_TRUNC   = 0x200
	O_APPEND  = 0x400
	O_SYNC    = 0x1000

	O_CLOEXEC  = 0 // ハンドルは、起動で名指した物だけが子へ渡る
	O_NONBLOCK = 0
)

// ---- パス ----
//
// 完全なパスは、ドライブ文字と ':' と '\' で始まる（"C:\Users\User\a.txt"）。名前の区切りは '\' だけで、'/' は名前の字である
// （§3 の「名前」）。完全でないパスは今のフォルダーの中で、"." と ".." は字の上で解く（ハンドルは親へ遡れない）。

// IsPathSeparator は c がパスの名前の区切りか。
func IsPathSeparator(c byte) bool {
	return c == '\\'
}

// VolumeLength は path の頭のドライブ（"C:"）の長さか 0。
func VolumeLength(path string) int {
	if len(path) >= 2 && path[1] == ':' && 'a' <= path[0]|0x20 && path[0]|0x20 <= 'z' {
		return 2
	}
	return 0
}

// IsAbs は path が完全なパスか。
func IsAbs(path string) bool {
	v := VolumeLength(path)
	return v > 0 && v < len(path) && path[v] == '\\'
}

// node は、プロセスが持つノードのハンドルと、その表示の完全なパスおよび権利。
type node struct {
	path   string
	h      core.Handle
	access uint64
}

var (
	nodesOnce sync.Once
	nodes     []node

	cmdStartOK  bool
	cmdCwd      core.Handle
	cmdCwdPath  string
	cmdVolume   core.Handle
	cmdOut      core.Handle
	cmdIn       core.Handle
	cmdCtrl     core.Handle
	transferSet []core.Handle

	wdLock sync.RWMutex
	wd     string
)

// heldNodes は、起動のフレームで受け取ったノードのハンドル：N_COMMAND_START_SCHEMA の cwd/volume、
// program、system、および起動した者が渡したハンドルのうちノードの物を登録して返す。
func heldNodes() []node {
	nodesOnce.Do(func() {
		s := core.StartupFrame()
		if cs, ok := core.StartupCommand(); ok {
			cmdStartOK = true
			cmdCwd = cs.Cwd
			cmdVolume = cs.Volume
			cmdOut = cs.Out
			cmdIn = cs.In
			cmdCtrl = cs.Ctrl
			if cs.CwdPath != "" && IsAbs(cs.CwdPath) {
				cmdCwdPath = Clean(cs.CwdPath)
			}
		}

		seen := make(map[core.Handle]bool)
		addNode := func(h core.Handle, fallbackPath string, extraTransfer bool) {
			if h == 0 || seen[h] {
				return
			}
			seen[h] = true
			info, f, err := h.Info()
			if err != nil || f.Text(info.Type) == core.TypeFile {
				return
			}
			p, err := h.Path()
			if (err != nil || p == "") && fallbackPath != "" {
				p = fallbackPath
			}
			if p != "" {
				p = Clean(p)
				nodes = append(nodes, node{path: p, h: h, access: info.Access})
			}
			if extraTransfer && (info.Access&core.AccessTransfer) != 0 {
				transferSet = append(transferSet, h)
			}
		}

		// 起動フレーム由来のノードをすべて登録（cwd / volume / program / system / その他添付）
		addNode(cmdCwd, cmdCwdPath, true)
		addNode(cmdVolume, "", true)
		addNode(s.Program, "", false)
		addNode(s.System, "", false)
		for _, h := range s.Handles() {
			addNode(h, "", true)
		}

		if cmdCwdPath == "" && cmdCwd != 0 {
			if p, err := cmdCwd.Path(); err == nil && p != "" {
				cmdCwdPath = Clean(p)
			}
		}
		if cmdCwdPath == "" && cmdVolume != 0 {
			if p, err := cmdVolume.Path(); err == nil && p != "" {
				cmdCwdPath = Clean(p)
			}
		}
	})
	return nodes
}

// CommandHandles は N_COMMAND_START_SCHEMA で受け取った in / out / ctrl チャンネルを返す。
func CommandHandles() (in, out, ctrl core.Handle, ok bool) {
	heldNodes()
	return cmdIn, cmdOut, cmdCtrl, cmdStartOK
}

// CommandVolume は N_COMMAND_START_SCHEMA で受け取ったボリューム根ノードのハンドルを返す。
func CommandVolume() core.Handle {
	heldNodes()
	return cmdVolume
}

// TransferableNodes は子プロセスへ引き継げる所持ノード（s.Program / s.System 以外）の一覧を返す。
func TransferableNodes() []core.Handle {
	heldNodes()
	return transferSet
}

// Clean は、完全なパスの "." と ".." と続いた区切りを字の上で解く。根より上の ".." は根に留まる。
func Clean(path string) string {
	v := VolumeLength(path)
	out := make([]byte, 0, len(path))
	out = append(out, path[:v]...)
	out = append(out, '\\')
	root := len(out)
	for i := v; i < len(path); {
		for i < len(path) && path[i] == '\\' {
			i++
		}
		j := i
		for j < len(path) && path[j] != '\\' {
			j++
		}
		switch name := path[i:j]; name {
		case "", ".":
		case "..":
			k := len(out)
			for k > root && out[k-1] != '\\' {
				k--
			}
			out = out[:max(k-1, root)]
		default:
			if len(out) > root {
				out = append(out, '\\')
			}
			out = append(out, name...)
		}
		i = j
	}
	return string(out)
}

// FullPath は、名前を完全なパスにする：完全でない名前は今のフォルダーの中。
func FullPath(name string) (string, error) {
	if name == "" {
		return "", ENOENT
	}
	if IsAbs(name) {
		return Clean(name), nil
	}
	if VolumeLength(name) > 0 {
		// "C:a" は、ドライブの今のフォルダーを持たない Nocturne では意味を持たない。
		return "", EINVAL
	}
	dir, err := Getwd()
	if err != nil {
		return "", err
	}
	if IsPathSeparator(name[0]) {
		return Clean(dir[:VolumeLength(dir)] + name), nil
	}
	return Clean(dir + "\\" + name), nil
}

// Resolve は、パスを、プロセスが持つノードのハンドル base と、その下の相対の名前 rel にする。完全なパスがどの持つノードの
// 下にも無ければ ENOENT。rel が空なら、パスは base そのもの。
func Resolve(path string) (base core.Handle, rel string, err error) {
	full, err := FullPath(path)
	if err != nil {
		return 0, "", err
	}
	best := -1
	for i, n := range heldNodes() {
		if under(full, n.path) && (best < 0 || len(n.path) > len(nodes[best].path)) {
			best = i
		}
	}
	if best < 0 {
		return 0, "", ENOENT
	}
	rel = full[len(nodes[best].path):]
	for len(rel) > 0 && rel[0] == '\\' {
		rel = rel[1:]
	}
	return nodes[best].h, rel, nil
}

// under は、完全なパス full が、ノードのパス dir かその下か。名前は大文字と小文字を区別せずに比べる（§3）。
func under(full, dir string) bool {
	if len(full) < len(dir) || !equalFold(full[:len(dir)], dir) {
		return false
	}
	return len(full) == len(dir) || full[len(dir)] == '\\' || dir[len(dir)-1] == '\\'
}

// Open は、パスの物を権利 access で、開く時の引数 params（nil でよい）で開く。
// 複数の所持ノードが一致する時は、要求する権利をすべて持つ最も深いノードを優先し、権利不足（ErrDenied）なら
// 別の親ノードでも試す。
func Open(path string, access uint64, params core.Frame) (core.Handle, error) {
	full, err := FullPath(path)
	if err != nil {
		return 0, err
	}
	ns := heldNodes()
	type cand struct {
		idx     int
		pathLen int
		hasAll  bool
	}
	var cands [16]cand
	list := cands[:0]
	for i, n := range ns {
		if under(full, n.path) {
			list = append(list, cand{
				idx:     i,
				pathLen: len(n.path),
				hasAll:  (n.access & access) == access,
			})
		}
	}
	if len(list) == 0 {
		return 0, ENOENT
	}
	// hasAll=true を優先し、同じなら最も深い（長い）パスを優先する単純挿入整列。
	for i := 1; i < len(list); i++ {
		cur := list[i]
		j := i - 1
		for j >= 0 && ((cur.hasAll && !list[j].hasAll) || (cur.hasAll == list[j].hasAll && cur.pathLen > list[j].pathLen)) {
			list[j+1] = list[j]
			j--
		}
		list[j+1] = cur
	}
	var lastErr error = ENOENT
	for _, c := range list {
		n := ns[c.idx]
		rel := full[len(n.path):]
		for len(rel) > 0 && rel[0] == '\\' {
			rel = rel[1:]
		}
		var h core.Handle
		if rel == "" {
			if params != nil {
				return 0, EEXIST
			}
			h, err = n.h.Duplicate(access)
		} else {
			h, err = n.h.Open(rel, access, params)
		}
		if err == nil {
			return h, nil
		}
		lastErr = err
		if err != core.ErrDenied {
			return 0, err
		}
	}
	return 0, lastErr
}

// OpenParent は、パスの親のノードを権利 access で開き、最後の名前を返す。
func OpenParent(path string, access uint64) (core.Handle, string, error) {
	full, err := FullPath(path)
	if err != nil {
		return 0, "", err
	}
	i := len(full)
	for i > 0 && full[i-1] != '\\' {
		i--
	}
	if i <= VolumeLength(full)+1 && i == len(full) {
		return 0, "", EINVAL
	}
	name := full[i:]
	parent := full[:max(i-1, VolumeLength(full)+1)]
	h, err := Open(parent, access, nil)
	return h, name, err
}

// Mkdir は、ノード path を作る。Nocturne のノードは許可の bit を持たない。作るノードの型は、親が性質 restricts を持つ型
// （データ、キャッシュ、一時）ならその型で、中の物が同じ扱いを受け続ける。ほかの親の下では、整理のための入れ物
// node_general。
func Mkdir(path string, mode uint32) error {
	parent, name, err := OpenParent(path, core.StoreAccessRead|core.StoreAccessWrite|core.AccessQuery)
	if err != nil {
		return err
	}
	defer parent.Close()
	info, f, err := parent.Info()
	if err != nil {
		return err
	}
	typ := "node_general"
	if info.Has(f, "restricts") {
		typ = f.Text(info.Type)
	}
	h, err := parent.Open(name, core.AccessQuery, core.StoreOpenFrame(core.StoreOpenCreate|core.StoreOpenNew, typ))
	if err != nil {
		return err
	}
	return h.Close()
}

// Getwd は今のフォルダー。始めは N_COMMAND_START_SCHEMA の cwd_path / cwd（無ければ起動したノードのパス）。
func Getwd() (string, error) {
	wdLock.RLock()
	dir := wd
	wdLock.RUnlock()
	if dir != "" {
		return dir, nil
	}
	heldNodes()
	if cmdCwdPath != "" {
		return cmdCwdPath, nil
	}
	p, err := core.StartupFrame().Program.Path()
	if err != nil {
		return "", err
	}
	if p == "" {
		return "", ENOENT
	}
	return Clean(p), nil
}

// Chdir は、プロセスの今のフォルダーを、プロセスが持つノードの下のノード path にする。
func Chdir(path string) error {
	full, err := FullPath(path)
	if err != nil {
		return err
	}
	h, err := Open(full, core.StoreAccessRead|core.AccessQuery, nil)
	if err != nil {
		return err
	}
	defer h.Close()
	info, f, err := h.Info()
	if err != nil {
		return err
	}
	if f.Text(info.Type) == core.TypeFile {
		return ENOTDIR
	}
	wdLock.Lock()
	wd = full
	wdLock.Unlock()
	return nil
}

// equalFold は、二つの名前の並びが、Unicode の単純な畳み込み（ボリュームの名前の比べ）で同じか。
func equalFold(a, b string) bool {
	for a != "" && b != "" {
		r, n := utf8.DecodeRuneInString(a)
		s, m := utf8.DecodeRuneInString(b)
		a, b = a[n:], b[m:]
		if r == s {
			continue
		}
		f := unicode.SimpleFold(r)
		for f != r && f != s {
			f = unicode.SimpleFold(f)
		}
		if f != s {
			return false
		}
	}
	return a == b
}

// ---- プロセス ----

func Getpid() int {
	var info core.ProcessInfo
	if _, err := core.StartupFrame().Process.QueryInto("info", core.ProcessInfoSchema, unsafe.Pointer(&info),
		unsafe.Sizeof(info)); err != nil {
		return -1
	}
	return int(info.Number)
}

// Getppid：プロセスは親を持たない（起動した者は、子のハンドルを持つだけ）。
func Getppid() int { return -1 }

// プロセスは利用者と群の番号を持たない（権利はハンドルだけで決まる）。
func Getuid() int  { return -1 }
func Geteuid() int { return -1 }
func Getgid() int  { return -1 }
func Getegid() int { return -1 }

func Getgroups() ([]int, error) { return nil, ENOTSUP }

// 標準の入出力は無い（§5）。os の Stdin、Stdout、Stderr は nil になる。
var (
	Stdin  = -1
	Stdout = -1
	Stderr = -1
)

// SysProcAttr は、Nocturne に固有の起動の選択肢。
type SysProcAttr struct {
	// Image は、起動するノードの中の入口のイメージの名前。空なら、プログラムの宣言を持つイメージ。
	Image string
	// Job は、新しいプロセスを置く job。0 なら、このプロセスの job。
	Job core.Handle
	// Handles は、子へ渡すハンドル（AccessTransfer が要る）。
	Handles []core.Handle
}

// Signal：シグナルは無い。os の Kill は、プロセスを止める操作（N_PROCESS_TERMINATE）。
type Signal int

func (s Signal) Signal() {}

func (s Signal) String() string {
	switch s {
	case SIGKILL:
		return "killed"
	case SIGINT:
		return "interrupt"
	}
	return "signal"
}

const (
	SIGINT  Signal = 2
	SIGKILL Signal = 9
)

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

func NsecToTimespec(nsec int64) Timespec {
	return Timespec{Sec: nsec / 1e9, Nsec: nsec % 1e9}
}

// Node は、os の FileInfo の Sys が返す、ノードかファイルの記録（問い "info" と N_STORE_LIST の欄）。
type Node struct {
	Type             string // 型の名前（node_program、file など）
	VolumeID, NodeID uint64 // 移しても名前を変えても変わらない組
	Created          int64  // 壁時計の ns
}
