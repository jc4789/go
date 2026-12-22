// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"internal/poll"
	"io"
	"io/fs"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// dirInfo は、ノードの子の一覧を読む所。子は io_ring の操作 N_STORE_LIST で、鍵のバイトの順に、答えの NFrame に入るだけ
// 受ける（Nocturne の docs/nocturne-native-abi.md の §3「入れ物の操作」）。
type dirInfo struct {
	mu     sync.Mutex
	buf    core.Frame // 答えの NFrame
	at     int        // 次に渡す記録
	count  int        // buf の記録の数
	more   bool       // ストアに、最後の記録の後がある
	after  string     // 最後に渡した子の名前（次の N_STORE_LIST はその次から）
	volume uint64     // ノードのボリューム
}

func (d *dirInfo) close() {}

// child は、ノードの子の一つ。
type child struct {
	name, typ         string
	nodeID, size      uint64
	created, modified int64
}

// next は次の子。終わりなら nil。
func (d *dirInfo) next(pfd *poll.FD) (*child, error) {
	for d.at >= d.count {
		if d.buf != nil && !d.more {
			return nil, nil
		}
		if err := d.fill(pfd); err != nil {
			return nil, err
		}
	}
	rec, _ := d.buf.Records(unsafe.Sizeof(core.StoreChild{}))
	c := (*core.StoreChild)(unsafe.Add(rec, uintptr(d.at)*unsafe.Sizeof(core.StoreChild{})))
	d.at++
	out := &child{name: d.buf.Text(c.Name), typ: d.buf.Text(c.Type), nodeID: c.NodeID, size: c.Size,
		created: c.Created, modified: c.Modified}
	d.after = out.name
	return out, nil
}

// fill は、d.after の次からの子を受ける。答えに一つも入らなければ、置き場を広げて受け直す。
func (d *dirInfo) fill(pfd *poll.FD) error {
	if d.buf == nil {
		d.buf = make(core.Frame, syscall.Getpagesize()/8)
	}
	for {
		raw := unsafe.Slice((*byte)(unsafe.Pointer(&d.buf[0])), len(d.buf)*8)
		buf, bytes := core.Bytes(raw)
		args := core.StoreListArgs{After: core.MakeText(d.after), Buffer: buf, Bytes: bytes}
		n, info, err := pfd.Call(core.StoreList, unsafe.Pointer(&args), unsafe.Sizeof(args), raw)
		if err != nil {
			return err
		}
		d.more = info != 0
		if n == 0 && d.more {
			d.buf = make(core.Frame, len(d.buf)*2)
			continue
		}
		if !d.buf.Is(core.StoreListSchema) {
			return syscall.Errno(core.ErrCorrupt)
		}
		_, records := d.buf.Records(unsafe.Sizeof(core.StoreChild{}))
		d.at, d.count = 0, min(int(n), records)
		return nil
	}
}

func (file *File) readdir(n int, mode readdirMode) (names []string, dirents []DirEntry, infos []FileInfo, err error) {
	d := file.dirinfo.Load()
	if d == nil {
		d = new(dirInfo)
		if info, _, err := core.Handle(file.pfd.Sysfd).Info(); err == nil {
			d.volume = info.VolumeID
		}
		if !file.dirinfo.CompareAndSwap(nil, d) {
			d = file.dirinfo.Load()
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	size := n
	if size <= 0 {
		size = 100
		n = -1
	}
	for n != 0 {
		c, err := d.next(&file.pfd)
		if err != nil {
			if err == poll.ErrFileClosing {
				err = ErrClosed
			}
			return names, dirents, infos, &PathError{Op: "readdir", Path: file.name, Err: err}
		}
		if c == nil {
			break
		}
		switch mode {
		case readdirName:
			names = append(names, c.name)
		case readdirDirEntry:
			dirents = append(dirents, dirEntry{c.fileStat(d.volume)})
		default:
			infos = append(infos, c.fileStat(d.volume))
		}
		n--
	}
	if n > 0 && len(names)+len(dirents)+len(infos) == 0 {
		return nil, nil, nil, io.EOF
	}
	return names, dirents, infos, nil
}

func (c *child) fileStat(volume uint64) *fileStat {
	return newFileStat(c.name, c.typ, c.size, c.modified,
		&syscall.Node{Type: c.typ, VolumeID: volume, NodeID: c.nodeID, Created: c.created})
}

type dirEntry struct {
	fs *fileStat
}

func (de dirEntry) Name() string            { return de.fs.Name() }
func (de dirEntry) IsDir() bool             { return de.fs.IsDir() }
func (de dirEntry) Type() FileMode          { return de.fs.Mode().Type() }
func (de dirEntry) Info() (FileInfo, error) { return de.fs, nil }

func (de dirEntry) String() string {
	return fs.FormatDirEntry(de)
}

// newFileStat は、名前、型、大きさ、modified（壁時計の ns）の FileInfo。ノードは許可の bit を持たないので、読み書きの bit は
// 全部立てる（権利はハンドルで決まり、開く時に分かる）。
func newFileStat(name, typ string, size uint64, modified int64, sys *syscall.Node) *fileStat {
	mode := FileMode(0o666)
	if typ != core.TypeFile {
		mode = ModeDir | 0o777
	}
	return &fileStat{name: name, size: int64(size), mode: mode, modTime: time.Unix(0, modified), sys: sys}
}
