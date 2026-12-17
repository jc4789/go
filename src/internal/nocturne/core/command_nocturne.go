// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package core

import (
	"runtime"
	"unsafe"
)

// ---- チャンネル（core/channel.h） ----

const (
	TypeChannel = "channel"

	ChannelAccessSend    = 1 << 0
	ChannelAccessReceive = 1 << 1

	ChannelReceivable = 1 << 0
	ChannelSendable   = 1 << 1

	ChannelPeek    = 1
	ChannelDiscard = 2
)

// CreateChannel は job の下にチャンネルを作り、二つの端を返す（n_channel_create）。
func CreateChannel(job Handle) (a, b Handle, err error) {
	_, err = Result(Call(_n_channel_create, uint64(job), Ptr(&a), Ptr(&b)))
	return a, b, err
}

// Send は frame をチャンネルの 1 メッセージとして送る（n_channel_send）。
func (h Handle) Send(frame Frame) error {
	if len(frame) == 0 {
		return ErrInvalid
	}
	_, err := Result(Call(_n_channel_send, uint64(h), frame.at(), uint64(len(frame))*8))
	runtime.KeepAlive(frame)
	return err
}

// Receive はチャンネルから 1 メッセージを buf へ非ブロッキングで受け取り、バイト長を返す（n_channel_receive）。
func (h Handle) Receive(buf Frame, flags uint64) (uint64, error) {
	var ptr, size uint64
	if len(buf) > 0 {
		ptr, size = buf.at(), uint64(len(buf))*8
	}
	n, err := Result(Call(_n_channel_receive, uint64(h), ptr, size, flags))
	runtime.KeepAlive(buf)
	return n, err
}

// ReceiveFrame はチャンネルから 1 メッセージを非ブロッキングで取り出して返す。
// 待機が必要な時は ErrNotReady、相手端が閉じて残りも無ければ ErrClosed を返す。
func (h Handle) ReceiveFrame() (Frame, error) {
	buf := make(Frame, 512) // 4 KiB
	n, err := h.Receive(buf, 0)
	if err == nil {
		return buf[:(n+7)/8], nil
	}
	if err != ErrTooLarge {
		return nil, err
	}
	for {
		need, perr := h.Receive(nil, ChannelPeek)
		if perr != nil {
			return nil, perr
		}
		buf = make(Frame, (need+7)/8)
		n, err = h.Receive(buf, 0)
		if err == nil {
			return buf[:(n+7)/8], nil
		}
		if err != ErrTooLarge {
			return nil, err
		}
	}
}

// ---- 公開コマンド ABI（core/command.h） ----

var (
	CommandStartSchema     = Schema{0x5a7e3c91d42b8103, 0x9c41f20e67a83d51}
	CommandTextSchema      = Schema{0x6b8f4da2e53c9214, 0xad52031f78b94e62}
	CommandTableSchema     = Schema{0x7c905eb3f64da325, 0xbe63142089ca5f73}
	CommandErrorSchema     = Schema{0x8da16fc4075eb436, 0xcf7425319adb6084}
	CommandClearSchema     = Schema{0x9eb270d5186fc547, 0xd0853642abec7195}
	CommandInputSchema     = Schema{0xafc381e62970d658, 0xe1964753bcfd82a6}
	CommandInterruptSchema = Schema{0xc1e5a3084b92f87a, 0x03b86975de1fa4c8}
	CommandDoneSchema      = Schema{0xd2f6b4195ca3098b, 0x14c97a86ef20b5d9}
)

const (
	CommandStartInteractive = 1 << 0
	CommandStartPipeIn      = 1 << 1

	CommandArgText   = 1
	CommandArgNumber = 2
	CommandArgFile   = 3
	CommandArgNode   = 4
	CommandArgFlag   = 5

	CommandTextError     = 1 << 0
	CommandTextHeading   = 1 << 1
	CommandTextDim       = 1 << 2
	CommandTextCode      = 1 << 3
	CommandTextNoNewline = 1 << 4
)

// CommandArg は struct n_command_arg（64 byte）。
type CommandArg struct {
	Kind   uint64
	Name   Slice
	Text   Slice
	Number int64
	Handle uint64
	Flags  uint64
}

// CommandStart は struct n_command_start（80 byte）。
type CommandStart struct {
	Flags   uint64
	Args    Slice
	Cwd     uint64
	CwdPath Slice
	Out     uint64
	In      uint64
	Ctrl    uint64
	Volume  uint64
}

// CommandText は struct n_command_text（24 byte）。
type CommandText struct {
	Flags uint64
	Text  Slice
}

// CommandColumn は struct n_command_column（32 byte）。
type CommandColumn struct {
	Name  Slice
	Kind  uint64
	Align uint64
}

// CommandCell は struct n_command_cell（40 byte）。
type CommandCell struct {
	Text   Slice
	Number int64
	NodeID uint64
	Flags  uint64
}

// CommandTable は struct n_command_table（48 byte）。
type CommandTable struct {
	Columns  Slice
	Cells    Slice
	RowCount uint64
	Flags    uint64
}

// CommandError は struct n_command_error（24 byte）。
type CommandError struct {
	Code    int64
	Message Slice
}

// CommandInput は struct n_command_input（32 byte）。
type CommandInput struct {
	Tag   uint64
	Line  Slice
	Flags uint64
}

// CommandDone は struct n_command_done（16 byte）。
type CommandDone struct {
	Status int64
	Flags  uint64
}

// core/command.h の static_assert と一致することをコンパイル時に検証する。
const (
	_ = uint(unsafe.Sizeof(CommandArg{}) - 64)
	_ = uint(64 - unsafe.Sizeof(CommandArg{}))
	_ = uint(unsafe.Sizeof(CommandStart{}) - 80)
	_ = uint(80 - unsafe.Sizeof(CommandStart{}))
	_ = uint(unsafe.Sizeof(CommandText{}) - 24)
	_ = uint(24 - unsafe.Sizeof(CommandText{}))
	_ = uint(unsafe.Sizeof(CommandColumn{}) - 32)
	_ = uint(32 - unsafe.Sizeof(CommandColumn{}))
	_ = uint(unsafe.Sizeof(CommandCell{}) - 40)
	_ = uint(40 - unsafe.Sizeof(CommandCell{}))
	_ = uint(unsafe.Sizeof(CommandTable{}) - 48)
	_ = uint(48 - unsafe.Sizeof(CommandTable{}))
	_ = uint(unsafe.Sizeof(CommandError{}) - 24)
	_ = uint(24 - unsafe.Sizeof(CommandError{}))
	_ = uint(unsafe.Sizeof(CommandInput{}) - 32)
	_ = uint(32 - unsafe.Sizeof(CommandInput{}))
	_ = uint(unsafe.Sizeof(CommandDone{}) - 16)
	_ = uint(16 - unsafe.Sizeof(CommandDone{}))
)

// CommandStartup は起動フレームの N_COMMAND_START_SCHEMA から取り出したハンドルとパス。
type CommandStartup struct {
	Flags   uint64
	Cwd     Handle
	CwdPath string
	Out     Handle
	In      Handle
	Ctrl    Handle
	Volume  Handle
}

func attachedHandle(handles []Handle, index uint64) Handle {
	if index == 0 || index > uint64(len(handles)) {
		return 0
	}
	return handles[index-1]
}

// StartupCommand は起動フレームが N_COMMAND_START_SCHEMA ならその内容を返す。
func StartupCommand() (CommandStartup, bool) {
	s := StartupFrame()
	if s == nil {
		return CommandStartup{}, false
	}
	f := s.Frame()
	if f == nil || !f.Is(CommandStartSchema) {
		return CommandStartup{}, false
	}
	_, n := f.payload()
	if n < unsafe.Sizeof(CommandStart{}) {
		return CommandStartup{}, false
	}
	var st CommandStart
	f.Read(unsafe.Pointer(&st), unsafe.Sizeof(st))
	hs := s.Handles()
	return CommandStartup{
		Flags:   st.Flags,
		Cwd:     attachedHandle(hs, st.Cwd),
		CwdPath: f.Text(st.CwdPath),
		Out:     attachedHandle(hs, st.Out),
		In:      attachedHandle(hs, st.In),
		Ctrl:    attachedHandle(hs, st.Ctrl),
		Volume:  attachedHandle(hs, st.Volume),
	}, true
}

// BuildCommandText は N_COMMAND_TEXT_SCHEMA の NFrame を組み立てる。
func BuildCommandText(flags uint64, data []byte) Frame {
	b := NewBuilder(CommandTextSchema, unsafe.Sizeof(CommandText{}))
	sl := b.AppendBytes(data, uint64(len(data)))
	*(*CommandText)(b.Payload()) = CommandText{Flags: flags, Text: sl}
	return b.Finish()
}

// BuildCommandDone は N_COMMAND_DONE_SCHEMA の NFrame を組み立てる。
func BuildCommandDone(status int64) Frame {
	b := NewBuilder(CommandDoneSchema, unsafe.Sizeof(CommandDone{}))
	*(*CommandDone)(b.Payload()) = CommandDone{Status: status}
	return b.Finish()
}

// DecodeCommandFrame はコマンドチャンネルから受け取った NFrame をバイト列と種別へ展開する。
func DecodeCommandFrame(f Frame) (data []byte, isErr bool, isDone bool) {
	if !f.Fits() {
		return nil, false, false
	}
	_, pn := f.payload()
	switch {
	case f.Is(CommandDoneSchema):
		return nil, false, true
	case f.Is(CommandTextSchema) && pn >= unsafe.Sizeof(CommandText{}):
		var t CommandText
		f.Read(unsafe.Pointer(&t), unsafe.Sizeof(t))
		isErr = (t.Flags & CommandTextError) != 0
		s := f.Text(t.Text)
		addNL := (t.Flags & CommandTextNoNewline) == 0
		if len(s) == 0 && !addNL {
			return nil, isErr, false
		}
		out := make([]byte, len(s), len(s)+1)
		copy(out, s)
		if addNL {
			out = append(out, '\n')
		}
		return out, isErr, false
	case f.Is(CommandErrorSchema) && pn >= unsafe.Sizeof(CommandError{}):
		var e CommandError
		f.Read(unsafe.Pointer(&e), unsafe.Sizeof(e))
		s := f.Text(e.Message)
		addNL := len(s) == 0 || s[len(s)-1] != '\n'
		out := make([]byte, len(s), len(s)+1)
		copy(out, s)
		if addNL {
			out = append(out, '\n')
		}
		return out, true, false
	case f.Is(CommandInputSchema) && pn >= unsafe.Sizeof(CommandInput{}):
		var in CommandInput
		f.Read(unsafe.Pointer(&in), unsafe.Sizeof(in))
		s := f.Text(in.Line)
		addNL := len(s) == 0 || s[len(s)-1] != '\n'
		out := make([]byte, len(s), len(s)+1)
		copy(out, s)
		if addNL {
			out = append(out, '\n')
		}
		return out, false, false
	case f.Is(CommandTableSchema) && pn >= unsafe.Sizeof(CommandTable{}):
		var tbl CommandTable
		f.Read(unsafe.Pointer(&tbl), unsafe.Sizeof(tbl))
		if tbl.Columns.Count == 0 || tbl.RowCount == 0 ||
			!f.SliceFits(tbl.Columns, unsafe.Sizeof(CommandColumn{})) ||
			!f.SliceFits(tbl.Cells, unsafe.Sizeof(CommandCell{})) {
			return nil, false, false
		}
		ncols := tbl.Columns.Count
		var out []byte
		for r := uint64(0); r < tbl.RowCount; r++ {
			for c := uint64(0); c < ncols; c++ {
				if c > 0 {
					out = append(out, '\t')
				}
				idx := r*ncols + c
				if idx < tbl.Cells.Count {
					cell := (*CommandCell)(f.Element(tbl.Cells, int(idx), unsafe.Sizeof(CommandCell{})))
					out = append(out, f.Text(cell.Text)...)
				}
			}
			out = append(out, '\n')
		}
		return out, false, false
	default:
		return nil, false, false
	}
}
