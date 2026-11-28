// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/bytealg"
	"internal/strconv"
	"internal/nocturne/core"
	"runtime"
	"syscall"
	"time"
)

// Nocturne has no signals. Both of these stop the app (core.AppStop).
var (
	Interrupt Signal = stopSignal("interrupt")
	Kill      Signal = stopSignal("kill")
)

type stopSignal string

func (s stopSignal) String() string { return string(s) }
func (stopSignal) Signal()          {}

// launchList は文字列の並びを、起動の求め（core.Launch）の形にする：各項の後ろに 0 の byte を置いて並べた文。項の中の
// 0 の byte は区切りと見分けられないので、syscall.EINVAL。
func launchList(items []string) (string, error) {
	var b []byte
	for _, item := range items {
		if bytealg.IndexByteString(item, 0) >= 0 {
			return "", syscall.EINVAL
		}
		b = append(b, item...)
		b = append(b, 0)
	}
	return string(b), nil
}

// startProcess launches the program with core.AppLaunch. attr.Files[0], [1] and [2] are the new app's input, output
// and log streams, and attr.Files[3+i] its handle i (none for a nil File or DevNull); attr.Dir becomes its current
// folder. 起動元が実行できる記憶を新しく作る権利を持てば、起動の選択肢 execute がそれも渡す（go run と go test は利用者の
// フォルダーで組んだプログラムを起動し、その起動は権利を要る）。
func startProcess(name string, argv []string, attr *ProcAttr) (p *Process, err error) {
	path, err := syscall.FullPath(name)
	if err != nil {
		return nil, &PathError{Op: "launch", Path: name, Err: err}
	}
	env := attr.Env
	if env == nil {
		env = syscall.Environ()
	}
	folder := ""
	if attr.Dir != "" {
		dir, err := syscall.FullPath(attr.Dir)
		if err != nil {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: err}
		}
		var e core.Entry
		if err := core.EntryInfo(dir, &e); err != nil {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: err}
		}
		if e.Kind != core.KindFolder {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: syscall.ENOTDIR}
		}
		folder = dir
	}
	arguments, err := launchList(argv)
	if err != nil {
		return nil, &PathError{Op: "launch", Path: name, Err: err}
	}
	environment, err := launchList(env)
	if err != nil {
		return nil, &PathError{Op: "launch", Path: name, Err: err}
	}
	given := func(f *File) core.Handle {
		if f != nil && f.sysfd >= 0 && f.kind > 0 {
			return core.Handle(f.sysfd)
		}
		return -1
	}
	streams := [3]core.Handle{-1, -1, -1}
	var handles []core.Handle
	for i, f := range attr.Files {
		if i < len(streams) {
			streams[i] = given(f)
		} else {
			handles = append(handles, given(f))
		}
	}
	launch := core.Launch{
		Input:         streams[0],
		Output:        streams[1],
		Log:           streams[2],
		Interrupts:    -1,
		IdentityGrant: -1,
		Table:         -1,
		Options:       core.LaunchOptionsExecute,
	}
	launch.SetArguments(arguments)
	launch.SetEnvironment(environment)
	launch.SetHandles(handles)
	launch.SetFolder(folder)
	launch.Terminal = core.LaunchTerminal(streams[0], streams[1], streams[2])
	h, e := core.AppLaunch(path, &launch)
	runtime.KeepAlive(arguments)
	runtime.KeepAlive(environment)
	runtime.KeepAlive(handles)
	runtime.KeepAlive(folder)
	for _, f := range attr.Files {
		// the handles must stay open until the launch has copied them
		runtime.KeepAlive(f)
	}
	if e != nil {
		return nil, &PathError{Op: "launch", Path: name, Err: e}
	}
	id, _ := core.AppId(h)
	return newHandleProcess(int(id), uintptr(h)), nil
}

func (ph *processHandle) closeHandle() {
	core.HandleClose(core.Handle(ph.handle))
}

func (p *Process) signal(sig Signal) error {
	if sig != Kill && sig != Interrupt {
		return syscall.ENOTSUP
	}
	h, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return ErrProcessDone
	case statusReleased:
		return syscall.EINVAL
	}
	defer p.handleTransientRelease()
	if err := core.AppStop(core.App(h), 0); err != nil {
		if err == core.ErrStopped || err == core.ErrNotFound {
			return ErrProcessDone
		}
		return NewSyscallError("stop", err)
	}
	return nil
}

func (p *Process) kill() error {
	return p.signal(Kill)
}

func (p *Process) wait() (ps *ProcessState, err error) {
	h, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return nil, ErrProcessDone
	case statusReleased:
		return nil, syscall.EINVAL
	}
	defer p.handleTransientRelease()

	ps = &ProcessState{pid: p.Pid}
	if err := core.AppResult(core.App(h), core.ClockNever, &ps.end); err != nil {
		return nil, NewSyscallError("wait", err)
	}
	p.doRelease(statusDone)
	return ps, nil
}

func (p *Process) withHandle(f func(handle uintptr)) error {
	h, status := p.handleTransientAcquire()
	switch status {
	case statusDone:
		return ErrProcessDone
	case statusReleased:
		return syscall.EINVAL
	}
	defer p.handleTransientRelease()
	f(h)
	return nil
}

// findProcess opens the running app with identifier pid.
func findProcess(pid int) (p *Process, err error) {
	h, err := core.AppOpen(uint64(pid))
	if err != nil {
		if err == core.ErrNotFound || err == core.ErrNoApp {
			return nil, ErrProcessDone
		}
		return nil, NewSyscallError("open", err)
	}
	return newHandleProcess(pid, uintptr(h)), nil
}

// ProcessState stores information about a process, as reported by Wait.
type ProcessState struct {
	pid int            // The app's identifier.
	end core.AppEnd // How it ended.
}

// Pid returns the process id of the exited process.
func (p *ProcessState) Pid() int {
	return p.pid
}

// exited tells whether the app ended itself with a code; a fault, an abort
// or a stop is not an exit.
func (p *ProcessState) exited() bool {
	return p.end.Kind == core.AppEndKindExited
}

func (p *ProcessState) success() bool {
	return p.exited() && p.end.HowExited().Code == 0
}

// sys is how the app ended, a *syscall.AppEnd.
func (p *ProcessState) sys() any {
	return &p.end
}

func (p *ProcessState) sysUsage() any {
	return nil
}

func (p *ProcessState) userTime() time.Duration {
	return 0
}

func (p *ProcessState) systemTime() time.Duration {
	return 0
}

func (p *ProcessState) String() string {
	if p == nil {
		return "<nil>"
	}
	text, err := core.Text(func(b []byte) (uint64, error) { return core.AppEndText(&p.end, b) })
	if err != nil {
		return "ended (kind " + strconv.Itoa(int(p.end.Kind)) + ")"
	}
	return text
}

// ExitCode returns the exit code of the exited process, or -1
// if the process hasn't exited or ended another way (a fault, an
// abort, a stop).
func (p *ProcessState) ExitCode() int {
	if p == nil || !p.exited() {
		return -1
	}
	return int(p.end.HowExited().Code)
}
