// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/nocturne/core"
	"internal/poll"
	"internal/strconv"
	"io"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Nocturne のプロセス（Nocturne の docs/nocturne-native-abi.md の §5）：起動はノード（loads の型）からで、起動した者は
// 子のハンドルを持ち、それで子を問い、終わりを見張り、止める。子へは公開コマンド ABI（N_COMMAND_START_SCHEMA）の
// NFrame と添付ハンドルで引数・カレントノード・ボリューム・入出力チャンネルを渡す。

// 起動のシグナル：止める（Kill）だけがある。
var (
	Interrupt Signal = syscall.SIGINT
	Kill      Signal = syscall.SIGKILL
)

// procRelays は非パイプ出力先を持つ子プロセスの中継完了チャンネルをプロセスハンドル単位で保持する。
var procRelays sync.Map // map[uintptr]chan struct{}

type relayTarget struct {
	kind   uint8
	ch     core.Handle
	pfd    poll.FD
	store  *File
	isPipe bool
	closed bool
}

func makeRelayTarget(f *File) (*relayTarget, error) {
	if f == nil || f.kind == fileNull {
		return nil, nil
	}
	switch f.kind {
	case fileLog:
		return &relayTarget{kind: fileLog}, nil
	case fileStore:
		return &relayTarget{kind: fileStore, store: f}, nil
	case fileChannel:
		dup, err := core.Handle(f.pfd.Sysfd).Duplicate(core.ChannelAccessSend | core.AccessCommon)
		if err != nil {
			return nil, err
		}
		t := &relayTarget{
			kind:   fileChannel,
			ch:     dup,
			isPipe: f.chIsPipe,
		}
		if err := t.pfd.Init(int64(dup), false, 0, core.ChannelSendable); err != nil {
			dup.Close()
			return nil, err
		}
		return t, nil
	default:
		return nil, nil
	}
}

func (t *relayTarget) close() {
	if t == nil {
		return
	}
	if t.kind == fileChannel && t.ch != 0 {
		t.pfd.Close()
		t.ch = 0
	}
}

func (t *relayTarget) deliver(fr core.Frame) {
	if t == nil || t.closed {
		return
	}
	switch t.kind {
	case fileChannel:
		_, err := t.pfd.WriteReady(func() (int, error) {
			e := t.ch.Send(fr)
			if e == core.ErrNoMemory {
				return 0, core.ErrNotReady
			}
			if e != nil {
				return 0, e
			}
			return 1, nil
		})
		if err != nil {
			t.closed = true
		}
	case fileStore:
		data, _, _ := core.DecodeCommandFrame(fr)
		if len(data) > 0 {
			_, _ = t.store.Write(data)
		}
	case fileLog:
		data, _, _ := core.DecodeCommandFrame(fr)
		if len(data) > 0 {
			writeLogLines(data)
		}
	}
}

func relayCommandOutput(rx core.Handle, outDst, errDst *relayTarget, done chan struct{}) {
	defer func() {
		if outDst != nil {
			outDst.close()
		}
		if errDst != nil && errDst != outDst {
			errDst.close()
		}
		close(done)
	}()

	var rxFD poll.FD
	if err := rxFD.Init(int64(rx), false, core.ChannelReceivable, 0); err != nil {
		rx.Close()
		return
	}
	defer rxFD.Close()

	for {
		var fr core.Frame
		_, err := rxFD.ReadReady(func() (int, error) {
			var e error
			fr, e = rx.ReceiveFrame()
			if e != nil {
				return 0, e
			}
			return 1, nil
		})
		if err != nil {
			return
		}
		if !fr.Fits() {
			continue
		}
		if fr.Is(core.CommandDoneSchema) {
			fr.CloseHandles()
			continue
		}
		isErr := false
		if fr.Is(core.CommandErrorSchema) {
			isErr = true
		} else if fr.Is(core.CommandTextSchema) {
			var ct core.CommandText
			fr.Read(unsafe.Pointer(&ct), unsafe.Sizeof(ct))
			isErr = (ct.Flags & core.CommandTextError) != 0
		}
		if isErr {
			errDst.deliver(fr)
		} else {
			outDst.deliver(fr)
		}
		fr.CloseHandles()
	}
}

func relayFileToChannel(src core.Handle, startPos int64, tx core.Handle) {
	var srcFD, txFD poll.FD
	if err := srcFD.Init(int64(src), true, 0, 0); err != nil {
		src.Close()
		tx.Close()
		return
	}
	defer srcFD.Close()
	srcFD.ZeroReadIsEOF = true
	if startPos > 0 {
		_, _ = srcFD.Seek(startPos, io.SeekStart, nil)
	}
	if err := txFD.Init(int64(tx), false, 0, core.ChannelSendable); err != nil {
		tx.Close()
		return
	}
	defer txFD.Close()

	buf := make([]byte, commandTextChunkBytes)
	for {
		n, err := srcFD.Read(buf)
		if n > 0 {
			frame := core.BuildCommandText(core.CommandTextNoNewline, buf[:n])
			_, werr := txFD.WriteReady(func() (int, error) {
				e := tx.Send(frame)
				if e == core.ErrNoMemory {
					return 0, core.ErrNotReady
				}
				if e != nil {
					return 0, e
				}
				return n, nil
			})
			if werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// startProcess は、name のノードから N_COMMAND_START_SCHEMA でプロセスを起動する。
// pathUnderDir は、完全なパス full が dir またはその下かを ASCII 大文字小文字を区別せずに判定する。
func pathUnderDir(full, dir string) bool {
	if len(full) < len(dir) || len(dir) == 0 {
		return false
	}
	for i := 0; i < len(dir); i++ {
		a, b := full[i], dir[i]
		if 'A' <= a && a <= 'Z' {
			a += 'a' - 'A'
		}
		if 'A' <= b && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return len(full) == len(dir) || full[len(dir)] == '\\' || dir[len(dir)-1] == '\\'
}

// name がファイルなら、その親のノードの、その名前のイメージを入口にする。
func startProcess(name string, argv []string, attr *ProcAttr) (*Process, error) {
	var cwdPath string
	var err error
	if attr != nil && attr.Dir != "" {
		cwdPath, err = syscall.FullPath(attr.Dir)
		if err != nil {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: err}
		}
	} else {
		cwdPath, _ = syscall.Getwd()
	}

	progPath := name
	if attr != nil && attr.Dir != "" && name != "" && !syscall.IsAbs(name) {
		if syscall.IsPathSeparator(name[0]) {
			progPath = syscall.Clean(cwdPath[:syscall.VolumeLength(cwdPath)] + name)
		} else {
			progPath = syscall.Clean(cwdPath + `\` + name)
		}
	}

	const launchAccess = core.StoreAccessLaunch | core.AccessCommon
	program, err := syscall.Open(progPath, launchAccess, nil)
	if err != nil {
		return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
	}
	defer program.Close()

	var launch core.Launch
	var image string
	if info, f, err := program.Info(); err == nil && f.Text(info.Type) == core.TypeFile {
		parent, child, err := syscall.OpenParent(progPath, launchAccess)
		if err != nil {
			return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
		}
		defer parent.Close()
		launch.Program, image = parent, child
	} else {
		launch.Program = program
	}

	var extraSysHandles []core.Handle
	if attr != nil && attr.Sys != nil {
		if attr.Sys.Image != "" {
			image = attr.Sys.Image
		}
		launch.Job = attr.Sys.Job
		extraSysHandles = attr.Sys.Handles
	}
	if launch.Job == 0 {
		launch.Job = core.StartupFrame().Job
	}

	// カレントノードの解決とオープン
	var cwdHandle core.Handle
	if cwdPath != "" {
		cwdHandle, err = syscall.Open(cwdPath, core.StoreAccessRead|core.StoreAccessWrite|core.AccessCommon, nil)
		if err == core.ErrDenied {
			cwdHandle, err = syscall.Open(cwdPath, core.StoreAccessRead|core.AccessCommon, nil)
		}
		if err != nil {
			if attr != nil && attr.Dir != "" {
				return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: err}
			}
			cwdHandle = 0
		} else {
			defer cwdHandle.Close()
			if info, f, ierr := cwdHandle.Info(); ierr == nil && f.Text(info.Type) == core.TypeFile {
				if attr != nil && attr.Dir != "" {
					return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: syscall.ENOTDIR}
				}
				cwdHandle = 0
			}
		}
	}

	var stdinFile, stdoutFile, stderrFile *File
	if attr != nil {
		if len(attr.Files) > 0 {
			stdinFile = attr.Files[0]
		}
		if len(attr.Files) > 1 {
			stdoutFile = attr.Files[1]
		}
		if len(attr.Files) > 2 {
			stderrFile = attr.Files[2]
		}
	}

	var startFlags uint64

	// 標準入力の配線
	var inHandle core.Handle
	var inRxOwned, inTxOwned, inFileDup core.Handle
	var inFilePos int64
	if stdinFile != nil && stdinFile.kind != fileNull && stdinFile.kind != fileLog {
		switch stdinFile.kind {
		case fileChannel:
			inHandle = core.Handle(stdinFile.pfd.Sysfd)
			startFlags |= core.CommandStartPipeIn
		case fileStore:
			dup, derr := core.Handle(stdinFile.pfd.Sysfd).Duplicate(core.StoreAccessRead | core.AccessCommon)
			if derr != nil {
				return nil, &PathError{Op: "fork/exec", Path: name, Err: derr}
			}
			rx, tx, cerr := core.CreateChannel(launch.Job)
			if cerr != nil {
				dup.Close()
				return nil, &PathError{Op: "fork/exec", Path: name, Err: cerr}
			}
			inFilePos, _ = stdinFile.Seek(0, io.SeekCurrent)
			inFileDup = dup
			inRxOwned = rx
			inTxOwned = tx
			inHandle = rx
			startFlags |= core.CommandStartPipeIn
		}
	}
	cleanupInOnErr := func() {
		if inRxOwned != 0 {
			inRxOwned.Close()
			inRxOwned = 0
		}
		if inTxOwned != 0 {
			inTxOwned.Close()
			inTxOwned = 0
		}
		if inFileDup != 0 {
			inFileDup.Close()
			inFileDup = 0
		}
	}

	// 標準出力・標準エラーの配線（常時 N_COMMAND_DONE_SCHEMA 遮断と stdout/stderr 振り分け）
	var outDst, errDst *relayTarget
	outDst, err = makeRelayTarget(stdoutFile)
	if err != nil {
		cleanupInOnErr()
		return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
	}
	if stderrFile != nil && stderrFile == stdoutFile {
		errDst = outDst
	} else {
		errDst, err = makeRelayTarget(stderrFile)
		if err != nil {
			if outDst != nil {
				outDst.close()
			}
			cleanupInOnErr()
			return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
		}
	}

	var childOutRx, childOutTx core.Handle
	if outDst != nil || errDst != nil {
		childOutRx, childOutTx, err = core.CreateChannel(launch.Job)
		if err != nil {
			if outDst != nil {
				outDst.close()
			}
			if errDst != nil && errDst != outDst {
				errDst.close()
			}
			cleanupInOnErr()
			return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
		}
	}

	cleanupOutOnErr := func() {
		if childOutRx != 0 {
			childOutRx.Close()
			childOutRx = 0
		}
		if childOutTx != 0 {
			childOutTx.Close()
			childOutTx = 0
		}
		if outDst != nil {
			outDst.close()
			outDst = nil
		}
		if errDst != nil && errDst != outDst {
			errDst.close()
			errDst = nil
		}
	}

	// 添付ハンドル一覧（1 始まり、重複排除・AccessTransfer 確認）
	var handles []core.Handle
	pushHandle := func(h core.Handle) uint64 {
		if h == 0 {
			return 0
		}
		if acc, aerr := h.Access(); aerr != nil || (acc&core.AccessTransfer) == 0 {
			return 0
		}
		for i, existing := range handles {
			if existing == h {
				return uint64(i + 1)
			}
		}
		handles = append(handles, h)
		return uint64(len(handles))
	}

	cwdIdx := pushHandle(cwdHandle)
	outIdx := pushHandle(childOutTx)
	inIdx := pushHandle(inHandle)
	volIdx := pushHandle(syscall.CommandVolume())
	for _, nh := range syscall.TransferableNodes() {
		pushHandle(nh)
	}
	// 自プログラムノード配下の node_temp / node_cache（$WORK や GOCACHE）は、ボリューム根ハンドルが
	// あっても別プログラム境界からは辿れないため、読み書きハンドルを明示的に子プロセスへ委譲する。
	if td := TempDir(); td != "" {
		if th, terr := syscall.Open(td, core.StoreAccessRead|core.StoreAccessWrite|core.AccessCommon, nil); terr == nil {
			defer th.Close()
			pushHandle(th)
		}
	}
	if cd, cerr := UserCacheDir(); cerr == nil && cd != "" {
		if ch, cerr2 := syscall.Open(cd, core.StoreAccessRead|core.StoreAccessWrite|core.AccessCommon, nil); cerr2 == nil {
			defer ch.Close()
			pushHandle(ch)
		}
	}
	// 子実行ファイルが自プログラムノード配下にあるか、引数に自プログラムノード配下のパスを含むとき、
	// 自プログラムノードの読み取り専用複製を子プロセスへ委譲する（書込・起動権限は渡さない）。
	if selfProg := core.StartupFrame().Program; selfProg != 0 {
		if selfPath, perr := selfProg.Path(); perr == nil && selfPath != "" {
			selfPath = syscall.Clean(selfPath)
			needSelfRead := false
			if fullProg, ferr := syscall.FullPath(progPath); ferr == nil {
				needSelfRead = pathUnderDir(fullProg, selfPath)
			}
			if !needSelfRead {
				for _, a := range argv[1:] {
					if pathUnderDir(syscall.Clean(a), selfPath) {
						needSelfRead = true
						break
					}
				}
			}
			if needSelfRead {
				if ro, rerr := selfProg.Duplicate(core.StoreAccessRead | core.AccessCommon); rerr == nil {
					defer ro.Close()
					pushHandle(ro)
				}
			}
		}
	}
	for _, sh := range extraSysHandles {
		pushHandle(sh)
	}
	if attr != nil && len(attr.Files) > 3 {
		for _, ef := range attr.Files[3:] {
			if ef != nil && (ef.kind == fileStore || ef.kind == fileChannel) {
				pushHandle(core.Handle(ef.pfd.Sysfd))
			}
		}
	}

	// N_COMMAND_START_SCHEMA フレームを組み立て
	b := core.NewBuilder(core.CommandStartSchema, unsafe.Sizeof(core.CommandStart{}))
	cwdSlice := b.Append(cwdPath)
	var argsSlice core.Slice
	if len(argv) > 1 {
		cargs := make([]core.CommandArg, len(argv)-1)
		for i, a := range argv[1:] {
			cargs[i] = core.CommandArg{
				Kind: core.CommandArgText,
				Text: b.Append(a),
			}
		}
		raw := unsafe.Slice((*byte)(unsafe.Pointer(&cargs[0])), len(cargs)*int(unsafe.Sizeof(core.CommandArg{})))
		argsSlice = b.AppendBytes(raw, uint64(len(cargs)))
	}
	*(*core.CommandStart)(b.Payload()) = core.CommandStart{
		Flags:   startFlags,
		Args:    argsSlice,
		Cwd:     cwdIdx,
		CwdPath: cwdSlice,
		Out:     outIdx,
		In:      inIdx,
		Ctrl:    0,
		Volume:  volIdx,
	}
	startFrame := b.Finish()

	launch.Image = core.MakeText(image)
	launch.SetFrame(startFrame)
	launch.SetHandles(handles)

	h, err := core.LaunchProcess(&launch)
	runtime.KeepAlive(image)
	runtime.KeepAlive(startFrame)
	runtime.KeepAlive(handles)

	// 親側の送信端 / 受信端を即座に閉じる（子の終了で確実に EOF となるようにする）
	if childOutTx != 0 {
		childOutTx.Close()
		childOutTx = 0
	}
	if inRxOwned != 0 {
		inRxOwned.Close()
		inRxOwned = 0
	}

	if err != nil {
		cleanupOutOnErr()
		cleanupInOnErr()
		return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
	}

	if inFileDup != 0 && inTxOwned != 0 {
		go relayFileToChannel(inFileDup, inFilePos, inTxOwned)
	}

	var outDone chan struct{}
	needWaitOut := false
	if childOutRx != 0 {
		outDone = make(chan struct{})
		if (outDst != nil && !outDst.isPipe) || (errDst != nil && !errDst.isPipe) {
			needWaitOut = true
		}
		go relayCommandOutput(childOutRx, outDst, errDst, outDone)
	}

	var info core.ProcessInfo
	if _, err := h.QueryInto("info", core.ProcessInfoSchema, unsafe.Pointer(&info), unsafe.Sizeof(info)); err != nil {
		h.Close()
		return nil, NewSyscallError("query", err)
	}
	if needWaitOut {
		procRelays.Store(uintptr(h), outDone)
	}
	return newHandleProcess(int(info.Number), uintptr(h)), nil
}

// withHandle は、プロセスのハンドルで f を呼ぶ。
func (p *Process) withHandle(f func(handle uintptr)) error {
	handle, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return ErrProcessDone
	case statusReleased:
		return errProcessReleased
	}
	defer p.handleTransientRelease()
	f(handle)
	return nil
}

func (ph *processHandle) closeHandle() {
	procRelays.Delete(ph.handle)
	core.Handle(ph.handle).Close()
}

// findProcess：プロセスを番号で開く口は無い（ハンドルは、起動した者と、渡された者だけが持つ）。
func findProcess(pid int) (*Process, error) {
	return nil, NewSyscallError("FindProcess", syscall.ENOTSUP)
}

func (p *Process) kill() error {
	return p.signal(Kill)
}

func (p *Process) signal(sig Signal) error {
	handle, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return ErrProcessDone
	case statusReleased:
		return syscall.EINVAL
	}
	defer p.handleTransientRelease()
	if sig != Kill {
		return syscall.ENOTSUP
	}
	if _, err := core.Handle(handle).Do(core.ProcessTerminate, nil, 0); err != nil {
		return NewSyscallError("terminate", err)
	}
	return nil
}

// wait は、子の終わりを見張り（N_PROCESS_ENDED）、終わり方を問う。
func (p *Process) wait() (*ProcessState, error) {
	handle, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return nil, ErrProcessDone
	case statusReleased:
		return nil, syscall.EINVAL
	}
	defer p.handleTransientRelease()
	h := core.Handle(handle)
	watch, err := h.Duplicate(core.AccessWatch | core.AccessQuery)
	if err != nil {
		return nil, NewSyscallError("wait", err)
	}
	var fd poll.FD
	if err := fd.Init(int64(watch), false, core.ProcessEnded, 0); err != nil {
		watch.Close()
		return nil, NewSyscallError("wait", err)
	}
	defer fd.Close()
	var end core.ProcessEnd
	if _, err := fd.ReadReady(func() (int, error) {
		_, err := h.QueryInto("end", core.ProcessEndSchema, unsafe.Pointer(&end), unsafe.Sizeof(end))
		return 0, err
	}); err != nil {
		return nil, NewSyscallError("wait", err)
	}
	var usage core.ProcessUsage
	h.QueryInto("usage", core.UsageSchema, unsafe.Pointer(&usage), unsafe.Sizeof(usage))
	doneVal, hasDone := procRelays.LoadAndDelete(handle)
	p.doRelease(statusDone)
	if hasDone {
		<-doneVal.(chan struct{})
	}
	return &ProcessState{pid: p.Pid, end: end, cpu: time.Duration(usage.CPUNs)}, nil
}

// ProcessState は、Wait が返す、終わったプロセスの終わり方。
type ProcessState struct {
	pid int
	end core.ProcessEnd
	cpu time.Duration
}

// Pid は、終わったプロセスの番号。
func (p *ProcessState) Pid() int {
	return p.pid
}

func (p *ProcessState) exited() bool {
	return p.end.Kind == core.ProcessExited
}

func (p *ProcessState) success() bool {
	return p.end.Kind == core.ProcessExited && p.end.Code == 0
}

func (p *ProcessState) sys() any {
	return &p.end
}

func (p *ProcessState) sysUsage() any {
	return nil
}

// userTime と systemTime：Nocturne が数えるのは、全部のスレッドが走った時間だけ。
func (p *ProcessState) userTime() time.Duration {
	return p.cpu
}

func (p *ProcessState) systemTime() time.Duration {
	return 0
}

func (p *ProcessState) String() string {
	if p == nil {
		return "<nil>"
	}
	switch p.end.Kind {
	case core.ProcessExited:
		return "exit status " + strconv.FormatInt(p.end.Code, 10)
	case core.ProcessAborted:
		return "aborted"
	case core.ProcessFaulted:
		return "faulted: exception " + strconv.FormatInt(int64(p.end.Exception), 10)
	case core.ProcessExhausted:
		return "resources exhausted"
	case core.ProcessForeignCall:
		return "entered the kernel outside the system entry page"
	case core.ProcessStopped:
		return "stopped"
	}
	return "ended"
}

// ExitCode は、終わったプロセスの終わりの値。プロセスが自分で終わらなかったか、終わっていなければ -1。
func (p *ProcessState) ExitCode() int {
	if p == nil || p.end.Kind != core.ProcessExited {
		return -1
	}
	return int(p.end.Code)
}
