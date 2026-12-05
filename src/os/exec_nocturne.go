// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package os

import (
	"errors"
	"internal/nocturne/core"
	"internal/poll"
	"internal/strconv"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Nocturne のプロセス（Nocturne の docs/nocturne-native-abi.md の §5）：起動はノード（loads の型）からで、起動した者は
// 子のハンドルを持ち、それで子を問い、終わりを見張り、止める。子へ渡るのは、起動のフレームの NFrame とハンドルだけ。

// 起動のシグナル：止める（Kill）だけがある。
var (
	Interrupt Signal = syscall.SIGINT
	Kill      Signal = syscall.SIGKILL
)

// errNoArguments：起動の引数の NFrame の形を、OS の API はまだ決めていない。
var errNoArguments = errors.New("nocturne: the core library defines no argument frame for a launch")

// startProcess は、name のノードからプロセスを起動する。name がファイルなら、その親のノードの、その名前のイメージを
// 入口にする。環境の変数はプロセスの中だけの物で、子へ渡らない。
func startProcess(name string, argv []string, attr *ProcAttr) (*Process, error) {
	if len(argv) > 1 {
		return nil, &PathError{Op: "fork/exec", Path: name, Err: errNoArguments}
	}
	const access = core.StoreAccessLaunch | core.AccessCommon
	program, err := syscall.Open(name, access, nil)
	if err != nil {
		return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
	}
	defer program.Close()
	var launch core.Launch
	var image string
	if info, f, err := program.Info(); err == nil && f.Text(info.Type) == core.TypeFile {
		parent, child, err := syscall.OpenParent(name, access)
		if err != nil {
			return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
		}
		defer parent.Close()
		launch.Program, image = parent, child
	} else {
		launch.Program = program
	}
	var handles []core.Handle
	if sys := attr.Sys; sys != nil {
		if sys.Image != "" {
			image = sys.Image
		}
		launch.Job = sys.Job
		handles = sys.Handles
	}
	if launch.Job == 0 {
		launch.Job = core.StartupFrame().Job
	}
	launch.Image = core.MakeText(image)
	launch.SetHandles(handles)
	h, err := core.LaunchProcess(&launch)
	runtime.KeepAlive(image)
	runtime.KeepAlive(handles)
	if err != nil {
		return nil, &PathError{Op: "fork/exec", Path: name, Err: err}
	}
	var info core.ProcessInfo
	if _, err := h.QueryInto("info", core.ProcessInfoSchema, unsafe.Pointer(&info), unsafe.Sizeof(info)); err != nil {
		h.Close()
		return nil, NewSyscallError("query", err)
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
	p.doRelease(statusDone)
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
