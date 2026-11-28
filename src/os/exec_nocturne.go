// Copyright 2009 The Go Authors. All rights reserved.
// Copyright 2026 Nocturne contributors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"runtime"
	"syscall"
	"time"
)

// Nocturne has no signals. Both of these stop the app (AppStop).
var (
	Interrupt Signal = stopSignal("interrupt")
	Kill      Signal = stopSignal("kill")
)

type stopSignal string

func (s stopSignal) String() string { return string(s) }
func (stopSignal) Signal()          {}

// startProcess launches the program with AppLaunch. attr.Files[0], [1] and
// [2] are the new app's input, output and log streams, and attr.Files[3+i]
// its handle i (none for a nil File or DevNull); attr.Dir becomes its
// current folder. 実行できる記憶を新しく作る権利を持てば、ハンドルの最後に
// それも渡す。
func startProcess(name string, argv []string, attr *ProcAttr) (p *Process, err error) {
	env := attr.Env
	if env == nil {
		env = syscall.Environ()
	}
	folder := ""
	if attr.Dir != "" {
		dir := syscall.FullPath(attr.Dir)
		var e syscall.Entry
		if err := syscall.EntryInfo(dir, &e); err != nil {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: err}
		}
		if e.Kind != syscall.KIND_FOLDER {
			return nil, &PathError{Op: "chdir", Path: attr.Dir, Err: syscall.ENOTDIR}
		}
		folder = dir
	}
	given := func(f *File) int {
		if f != nil && f.sysfd >= 0 && f.kind > 0 {
			return f.sysfd
		}
		return -1
	}
	streams := [3]int{-1, -1, -1}
	var handles []int
	for i, f := range attr.Files {
		if i < len(streams) {
			streams[i] = given(f)
		} else {
			handles = append(handles, given(f))
		}
	}
	// 実行できる記憶を新しく作る権利（syscall.CAP_EXECUTE）を持てば、それも渡す（中核のライブラリーの run_wait と
	// n_program_run と同じ）：go run と go test は利用者のフォルダーで組んだプログラムを起動し、その起動は権利を要る。
	// 子のハンドルの番号は attr.Files の順のままで、権利は最後に置く（持たなければ負：空き）。
	execute, _ := syscall.CapFind(syscall.CAP_EXECUTE)
	handles = append(handles, execute)
	h, e := syscall.AppLaunch(name, argv, env, streams, handles, folder)
	for _, f := range attr.Files {
		// the handles must stay open until the launch has copied them
		runtime.KeepAlive(f)
	}
	if e != nil {
		return nil, &PathError{Op: "launch", Path: name, Err: e}
	}
	id, _ := syscall.AppID(h)
	return newHandleProcess(id, uintptr(h)), nil
}

func (ph *processHandle) closeHandle() {
	syscall.Close(int(ph.handle))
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
	if err := syscall.AppStop(int(h), 0); err != nil {
		if err == syscall.ERR_STOPPED || err == syscall.ERR_NOT_FOUND {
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

	end, err := syscall.AppResult(int(h), syscall.CLOCK_NEVER)
	if err != nil {
		return nil, NewSyscallError("wait", err)
	}
	p.doRelease(statusDone)
	return &ProcessState{pid: p.Pid, end: end}, nil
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
	h, err := syscall.AppOpen(pid)
	if err != nil {
		if err == syscall.ERR_NOT_FOUND {
			return nil, ErrProcessDone
		}
		return nil, NewSyscallError("open", err)
	}
	return newHandleProcess(pid, uintptr(h)), nil
}

// ProcessState stores information about a process, as reported by Wait.
type ProcessState struct {
	pid int            // The app's identifier.
	end syscall.AppEnd // How it ended.
}

// Pid returns the process id of the exited process.
func (p *ProcessState) Pid() int {
	return p.pid
}

// exited tells whether the app ended itself with a code; a fault, an abort
// or a stop is not an exit.
func (p *ProcessState) exited() bool {
	return p.end.Exited()
}

func (p *ProcessState) success() bool {
	return p.end.Exited() && p.end.Code() == 0
}

// sys is how the app ended, a syscall.AppEnd.
func (p *ProcessState) sys() any {
	return p.end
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
	return p.end.String()
}

// ExitCode returns the exit code of the exited process, or -1
// if the process hasn't exited or ended another way (a fault, an
// abort, a stop).
func (p *ProcessState) ExitCode() int {
	if p == nil || !p.end.Exited() {
		return -1
	}
	return p.end.Code()
}
