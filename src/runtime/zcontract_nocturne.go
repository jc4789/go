// SPDX-FileCopyrightText: Nocturne contributors
//
// SPDX-License-Identifier: Apache-2.0

// 生成器 host/contract が契約 nocturne.core 1.0 から作った。手で書き換えない。

package runtime

import "unsafe"

var _ unsafe.Pointer

//go:cgo_import_dynamic runtime._n_handle_close n_handle_close "nocturne.core"
//go:cgo_import_dynamic runtime._n_system_log_open n_system_log_open "nocturne.core"
//go:cgo_import_dynamic runtime._n_argument_count n_argument_count "nocturne.core"
//go:cgo_import_dynamic runtime._n_argument n_argument "nocturne.core"
//go:cgo_import_dynamic runtime._n_environment_count n_environment_count "nocturne.core"
//go:cgo_import_dynamic runtime._n_environment n_environment "nocturne.core"
//go:cgo_import_dynamic runtime._n_log n_log "nocturne.core"
//go:cgo_import_dynamic runtime._n_channel_send n_channel_send "nocturne.core"
//go:cgo_import_dynamic runtime._n_channel_receive n_channel_receive "nocturne.core"
//go:cgo_import_dynamic runtime._n_channel_wait n_channel_wait "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_open n_document_open "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_write_at n_document_write_at "nocturne.core"
//go:cgo_import_dynamic runtime._n_document_size n_document_size "nocturne.core"
//go:cgo_import_dynamic runtime._n_cpu_info n_cpu_info "nocturne.core"
//go:cgo_import_dynamic runtime._n_random n_random "nocturne.core"
//go:cgo_import_dynamic runtime._n_memory_release n_memory_release "nocturne.core"
//go:cgo_import_dynamic runtime._n_shared_reserve n_shared_reserve "nocturne.core"
//go:cgo_import_dynamic runtime._n_shared_map n_shared_map "nocturne.core"
//go:cgo_import_dynamic runtime._n_thread_create n_thread_create "nocturne.core"
//go:cgo_import_dynamic runtime._n_thread_detach n_thread_detach "nocturne.core"
//go:cgo_import_dynamic runtime._n_thread_id n_thread_id "nocturne.core"
//go:cgo_import_dynamic runtime._n_thread_stack_bounds n_thread_stack_bounds "nocturne.core"
//go:cgo_import_dynamic runtime._n_wait_on_address n_wait_on_address "nocturne.core"
//go:cgo_import_dynamic runtime._n_wake_address n_wake_address "nocturne.core"
//go:cgo_import_dynamic runtime._n_yield n_yield "nocturne.core"
//go:cgo_import_dynamic runtime._n_sleep_until n_sleep_until "nocturne.core"
//go:cgo_import_dynamic runtime._n_clock_monotonic n_clock_monotonic "nocturne.core"
//go:cgo_import_dynamic runtime._n_clock_wall n_clock_wall "nocturne.core"

// インポートのスロット（読み込みが番地を書く。弱いインポートは、提供者に無ければ 0）。
var (
	_n_handle_close,
	_n_system_log_open,
	_n_argument_count,
	_n_argument,
	_n_environment_count,
	_n_environment,
	_n_log,
	_n_channel_send,
	_n_channel_receive,
	_n_channel_wait,
	_n_document_open,
	_n_document_write_at,
	_n_document_size,
	_n_cpu_info,
	_n_random,
	_n_memory_release,
	_n_shared_reserve,
	_n_shared_map,
	_n_thread_create,
	_n_thread_detach,
	_n_thread_id,
	_n_thread_stack_bounds,
	_n_wait_on_address,
	_n_wake_address,
	_n_yield,
	_n_sleep_until,
	_n_clock_monotonic,
	_n_clock_wall uintptr
)

// n_handle は種類を問わないハンドル。
type n_handle int32

// 終わりの無い締め切り（単調時計の ns の最大）。
const _N_CLOCK_NEVER uint64 = 18446744073709551615

// 名前（パスの一つの区切り）の byte の数の上限。
const _N_NAME_MAX uint32 = 255

// ハンドルがイベントキューに知らせる出来事（n_events_watch の interest、通知の events）。ハンドルの種類ごとの
// イベントの値は、この旗の値と同じ。
type n_event uint32

const (
	// メッセージ、入力、接続、データが待っている。
	_N_EVENT_RECEIVABLE n_event = 1 << 0
	// 送れる。
	_N_EVENT_SENDABLE n_event = 1 << 1
	// 相手の端が閉じた。
	_N_EVENT_CLOSED n_event = 1 << 2
	// アプリが終わった。
	_N_EVENT_APP_ENDED n_event = 1 << 3
	// タイマーが来た。
	_N_EVENT_TIMER n_event = 1 << 4
	// 見張っている記憶の語に知らせがあった。
	_N_EVENT_ADDRESS n_event = 1 << 5
	// n_document_commit で始めた保存の結果が出た。
	_N_EVENT_SAVED n_event = 1 << 6
)

// 開いた文書。
type n_document int32

const (
	_N_DOCUMENT_SAVED uint32 = 64
)

// メッセージのチャネルの端。
type n_channel int32

const (
	_N_CHANNEL_RECEIVABLE uint32 = 1
	_N_CHANNEL_SENDABLE uint32 = 2
	_N_CHANNEL_CLOSED uint32 = 4
)

// 共有のページ。
type n_shared int32

// アプリ（起動したもの、開いたもの）。
type n_app int32

const (
	_N_APP_ENDED uint32 = 8
)

// イベントキュー。
type n_events int32

const (
	_N_EVENTS_RECEIVABLE uint32 = 1
)

// 見張り：見張っているものが変わると受け取れる。
type n_watch int32

const (
	_N_WATCH_RECEIVABLE uint32 = 1
	_N_WATCH_CLOSED uint32 = 4
)

// コードの領域。
type n_code int32

// 結び付けの表。
type n_binding int32

// 特権を一つ持つ能力。持つことが権限の証明で、起動の引き渡しで子へ渡す。
type n_capability int32

// ハンドルの種類（n_handle_kind）。
type n_kind uint32

const (
	_N_KIND_DOCUMENT n_kind = 1
	_N_KIND_FOLDER n_kind = 2
	_N_KIND_CHANNEL n_kind = 3
	_N_KIND_SHARED n_kind = 5
	_N_KIND_APP n_kind = 6
	_N_KIND_EVENTS n_kind = 7
	_N_KIND_DEVICE n_kind = 8
	_N_KIND_TCP n_kind = 9
	_N_KIND_WATCH n_kind = 13
	_N_KIND_CAPABILITY n_kind = 14
	_N_KIND_CONSOLE n_kind = 15
	_N_KIND_UDP n_kind = 16
	_N_KIND_ECHO n_kind = 17
	_N_KIND_GPU_FENCE n_kind = 25
	_N_KIND_GPU_POINT n_kind = 26
	_N_KIND_GPU_BUFFER n_kind = 27
	_N_KIND_CODE n_kind = 29
	_N_KIND_BINDING n_kind = 33
)

// 記憶の番地の範囲。
type n_range struct {
	Address uint64
	Bytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_range{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_range{}.Bytes)-8]

// イベントキューの通知：見張りの token と、起きた出来事と、その時刻（単調時計の ns）。時刻はタイマーなら格子の上の
// 予定の時刻、ほかはカーネルが変化を知った時刻で、待ちの遅れと周期のずれを時計を読み直さずに測れる。
type n_notification struct {
	Token uint64
	Events n_event
	Reserved uint32
	Time uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_notification{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_notification{}.Events)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_notification{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_notification{}.Time)-16]

// 合言葉の byte の数の上限。
const _N_ACCOUNT_PASSWORD_MAX uint32 = 255

// 利用者の級。
type n_account_class uint32

const (
	_N_ACCOUNT_CLASS_USER n_account_class = 0
	_N_ACCOUNT_CLASS_ADMIN n_account_class = 1
)

// 要求の種類。
type n_accounts_op uint32

const (
	// 全部の利用者（accounts_list を使う）。
	_N_ACCOUNTS_OP_LIST n_accounts_op = 1
	// 相手自身。システムの身元は not_found。
	_N_ACCOUNTS_OP_SELF n_accounts_op = 2
	// 利用者を作る。一人目は誰が頼んでも admin になり、二人目からは管理者の級以上。
	_N_ACCOUNTS_OP_CREATE n_accounts_op = 3
	// name と password が合えば、その利用者（システムの級）。
	_N_ACCOUNTS_OP_VERIFY n_accounts_op = 4
	// user の級を account_class にする（管理者の級以上。最後の admin は下げられない）。
	_N_ACCOUNTS_OP_SET_CLASS n_accounts_op = 5
	// user のフォルダーと一時フォルダーを用意する（システムの級）。
	_N_ACCOUNTS_OP_PREPARE n_accounts_op = 6
)

// 一人の利用者。
type n_account struct {
	// 1 から。
	User uint32
	AccountClass n_account_class
	// 起動の時に合言葉なしで入る。
	AutoLogin uint32
	HasPassword uint32
	Name [64]byte
	// "C:\Users\" と名前。
	Folder [96]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_account{})-176]
var _ = [1]struct{}{}[unsafe.Offsetof(n_account{}.AccountClass)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_account{}.AutoLogin)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_account{}.HasPassword)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_account{}.Name)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_account{}.Folder)-80]

type n_accounts_request struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Op n_accounts_op
	User uint32
	AccountClass n_account_class
	AutoLogin uint32
	Name [64]byte
	Password [256]byte
}

// n_accounts_request の最初の版の大きさ。
const _N_ACCOUNTS_REQUEST_FIRST_BYTES = 344

var _ = [1]struct{}{}[unsafe.Sizeof(n_accounts_request{})-344]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.Op)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.User)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.AccountClass)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.AutoLogin)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.Name)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_request{}.Password)-88]

type n_accounts_reply struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Count uint32
	ReservedTail uint32
	Account n_account
}

// n_accounts_reply の最初の版の大きさ。
const _N_ACCOUNTS_REPLY_FIRST_BYTES = 192

var _ = [1]struct{}{}[unsafe.Sizeof(n_accounts_reply{})-192]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_reply{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_reply{}.Count)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_reply{}.ReservedTail)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_accounts_reply{}.Account)-16]

// 流れの組：入力、出力、記録。
type n_stream uint32

const (
	_N_STREAM_INPUT n_stream = 1 << 0
	_N_STREAM_OUTPUT n_stream = 1 << 1
	_N_STREAM_LOG n_stream = 1 << 2
)

// 起動の選び。
type n_launch_options uint32

const (
	// 子は親のプログラムの番号を継ぐ（同じアプリの別のプロセス）。
	_N_LAUNCH_OPTIONS_SAME_PROGRAM n_launch_options = 1 << 0
	// 登録されていないプログラムを launch の table で起動する。
	_N_LAUNCH_OPTIONS_TABLE n_launch_options = 1 << 1
	// 子の身元を launch の identity にする。
	_N_LAUNCH_OPTIONS_IDENTITY n_launch_options = 1 << 2
	// 起動元が実行できる記憶を新しく作る権利を持てば、それも handles の後ろに足して子へ渡す（組んだプログラムを走らせる
	// 道具：cargo run、ビルドスクリプト、コンパイラーの子。run_wait はいつも渡す）。持たなければ何も足さない。
	_N_LAUNCH_OPTIONS_EXECUTE n_launch_options = 1 << 3
)

// 子の身元：user と session を親と変えるには identity_grant に身元を与える能力を渡す。class は親を越えられない。
type n_launch_identity struct {
	User uint32
	Session uint32
	Class n_class
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_launch_identity{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch_identity{}.Session)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch_identity{}.Class)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch_identity{}.Reserved)-12]

// 起動が子へ渡せる文の byte の数の上限：プログラムのパス、今のフォルダー、引数と環境の項（どれも後ろの 0 の byte を
// 含む）に、引数と環境の項ごとと二つの並びの終わりに 8 byte ずつを足した数。越えれば too_many_arguments。
const _N_LAUNCH_MAX_BYTES uint64 = 4194304

// 起動の求め。
type n_launch struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 引数：各引数の後ろに 0 の byte を置いて並べた文。最初の引数はプログラムの名前。
	Arguments unsafe.Pointer
	ArgumentsBytes uint64
	// 環境："NAME=value" の後ろに 0 の byte を置いて並べた文。
	Environment unsafe.Pointer
	EnvironmentBytes uint64
	// 子へ渡すハンドル（能力と受け口）。負の項は空きとして渡す。
	Handles unsafe.Pointer
	HandlesCount uint64
	// 子の今のフォルダー。空なら起動元の今のフォルダー。
	Folder unsafe.Pointer
	FolderBytes uint64
	// 子の入力、出力、記録の流れ。負なら渡さない。
	Input n_handle
	Output n_handle
	Log n_handle
	// Ctrl+C の知らせを受けるチャネル。負なら無し。
	Interrupts n_handle
	// 身元を与える能力（options の identity で user か session を変える時）。負なら無し。
	IdentityGrant n_handle
	// 結び付けの表（options の table の時）。
	Table n_handle
	// 渡す流れのうち端末へつながるもの（launch_terminal）。
	Terminal n_stream
	Options n_launch_options
	Identity n_launch_identity
	// 子に分ける固定できる量（image_prepare が固定できる記憶。byte、頁に切り下げる）。起動元の残りから引き、子と、子が
	// 分けた先が全部終われば起動元へ戻る。0 なら子は固定できない。
	Pinnable uint64
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *n_launch) SetArguments(v string) {
	s.Arguments = unsafe.Pointer(unsafe.StringData(v))
	s.ArgumentsBytes = uint64(len(v))
}

// ArgumentsString は arguments を写した文字列。
func (s *n_launch) ArgumentsString() string {
	return string(unsafe.Slice((*byte)(s.Arguments), s.ArgumentsBytes))
}

// SetEnvironment は environment に v を置く。s は v より長く生きない。
func (s *n_launch) SetEnvironment(v string) {
	s.Environment = unsafe.Pointer(unsafe.StringData(v))
	s.EnvironmentBytes = uint64(len(v))
}

// EnvironmentString は environment を写した文字列。
func (s *n_launch) EnvironmentString() string {
	return string(unsafe.Slice((*byte)(s.Environment), s.EnvironmentBytes))
}

// SetHandles は handles に v を置く。s は v より長く生きない。
func (s *n_launch) SetHandles(v []n_handle) {
	s.Handles = unsafe.Pointer(unsafe.SliceData(v))
	s.HandlesCount = uint64(len(v))
}

// HandlesSlice は handles の指すメモリ（写さない）。
func (s *n_launch) HandlesSlice() []n_handle {
	return unsafe.Slice((*n_handle)(s.Handles), s.HandlesCount)
}

// SetFolder は folder に v を置く。s は v より長く生きない。
func (s *n_launch) SetFolder(v string) {
	s.Folder = unsafe.Pointer(unsafe.StringData(v))
	s.FolderBytes = uint64(len(v))
}

// FolderString は folder を写した文字列。
func (s *n_launch) FolderString() string {
	return string(unsafe.Slice((*byte)(s.Folder), s.FolderBytes))
}

// n_launch の最初の版の大きさ。
const _N_LAUNCH_FIRST_BYTES = 128

var _ = [1]struct{}{}[unsafe.Sizeof(n_launch{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Arguments)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Environment)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Handles)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Folder)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Input)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Output)-76]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Log)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Interrupts)-84]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.IdentityGrant)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Table)-92]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Terminal)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Options)-100]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Identity)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_launch{}.Pinnable)-120]

// アプリの終わり方の種類。
type n_app_end_kind uint32

const (
	// プログラムが自分で終わった。
	_N_APP_END_KIND_EXITED n_app_end_kind = 1
	// プログラムが先へ進めず、自分を失敗として打ち切った（app_abort）。
	_N_APP_END_KIND_ABORTED n_app_end_kind = 2
	// スレッドの一つで、カーネルが解かない CPU の例外が起きた。
	_N_APP_END_KIND_FAULT n_app_end_kind = 3
	// スレッドの一つが資源の上限を越えた。
	_N_APP_END_KIND_RESOURCE n_app_end_kind = 4
	// エントリーイメージの外の命令でカーネルへ入った。
	_N_APP_END_KIND_FOREIGN_CALL n_app_end_kind = 5
	// 止められた。
	_N_APP_END_KIND_STOPPED n_app_end_kind = 6
)

// 終わりが起きた所。
type n_app_place struct {
	// スレッドの番号。
	Thread uint64
	// 命令の番地。
	Address uint64
	// その時に走っていた CPU の番号。
	Cpu uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_place{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_place{}.Address)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_place{}.Cpu)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_place{}.Reserved)-20]

type n_app_exited struct {
	// プログラムが渡した code。0 が成功。
	Code int32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_exited{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_exited{}.Reserved)-4]

type n_app_aborted struct {
	// 打ち切ったスレッド。
	Thread uint64
	// 打ち切りを呼んだ番地。プログラムが申告した値で、カーネルは確かめない。
	From uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_aborted{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_aborted{}.From)-8]

type n_app_fault struct {
	At n_app_place
	// 頁違反（vector 14）で触れた番地。ほかは 0。
	Address uint64
	// 例外の誤りの code。持たない例外は 0。
	Error uint64
	// 例外の番号（AMD64 APM Vol.2 の Table 8-1）。
	Vector uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_fault{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_fault{}.Address)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_fault{}.Error)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_fault{}.Vector)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_fault{}.Reserved)-44]

// 越えた資源。
type n_app_resource uint32

const (
	// スレッドの stack を使い切った。
	_N_APP_RESOURCE_STACK n_app_resource = 1
	// 頁の記憶が無かった。
	_N_APP_RESOURCE_MEMORY n_app_resource = 2
)

// memory の資源の、番地の空間の区間。
type n_app_region uint32

const (
	_N_APP_REGION_UNKNOWN n_app_region = 0
	// プログラムのイメージ。
	_N_APP_REGION_IMAGE n_app_region = 1
	_N_APP_REGION_STACK n_app_region = 2
	// 共有のマップ。
	_N_APP_REGION_SHARED n_app_region = 3
	// 予約の区間の私的な頁。
	_N_APP_REGION_RESERVATION n_app_region = 4
)

type n_app_resource_end struct {
	At n_app_place
	// 触れた番地。
	Address uint64
	Resource n_app_resource
	Region n_app_region
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_resource_end{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_resource_end{}.Address)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_resource_end{}.Resource)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_resource_end{}.Region)-36]

type n_app_foreign_call struct {
	// address はカーネルへ入った命令の次の番地。
	At n_app_place
	// 呼び出しの番号。
	Call uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_foreign_call{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_foreign_call{}.Call)-24]

// 止めたわけ。
type n_app_stop_reason uint32

const (
	// アプリが app_stop で止めた。
	_N_APP_STOP_REASON_ASKED n_app_stop_reason = 1
	// セッションの管理者がセッションを終えた。
	_N_APP_STOP_REASON_SESSION n_app_stop_reason = 2
	// システムが電源断か再起動の前に止めた。
	_N_APP_STOP_REASON_POWER n_app_stop_reason = 3
)

type n_app_stopped struct {
	Reason n_app_stop_reason
	Reserved uint32
	// 止めたアプリの識別子。システムなら 0。
	ByApp uint64
	// 止めたアプリの身元。システムなら 0 の欄。
	By n_identity
	// asked で、止めるよう頼まれたアプリ（このアプリか、tree で頼まれたその上のアプリ）。ほかは 0。
	AskedApp uint64
	// 止めたアプリのプログラムの名前。
	ByProgram [32]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_stopped{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_stopped{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_stopped{}.ByApp)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_stopped{}.By)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_stopped{}.AskedApp)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_stopped{}.ByProgram)-48]

// アプリの終わり方。
type n_app_end struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Kind n_app_end_kind
	Reserved1 uint32
	How [128]byte
}

// HowExited は how を選択肢 exited として読み書きする。
func (s *n_app_end) HowExited() *n_app_exited {
	return (*n_app_exited)(unsafe.Pointer(&s.How[0]))
}

// HowAborted は how を選択肢 aborted として読み書きする。
func (s *n_app_end) HowAborted() *n_app_aborted {
	return (*n_app_aborted)(unsafe.Pointer(&s.How[0]))
}

// HowFault は how を選択肢 fault として読み書きする。
func (s *n_app_end) HowFault() *n_app_fault {
	return (*n_app_fault)(unsafe.Pointer(&s.How[0]))
}

// HowResource は how を選択肢 resource として読み書きする。
func (s *n_app_end) HowResource() *n_app_resource_end {
	return (*n_app_resource_end)(unsafe.Pointer(&s.How[0]))
}

// HowForeignCall は how を選択肢 foreign_call として読み書きする。
func (s *n_app_end) HowForeignCall() *n_app_foreign_call {
	return (*n_app_foreign_call)(unsafe.Pointer(&s.How[0]))
}

// HowStopped は how を選択肢 stopped として読み書きする。
func (s *n_app_end) HowStopped() *n_app_stopped {
	return (*n_app_stopped)(unsafe.Pointer(&s.How[0]))
}

// n_app_end の最初の版の大きさ。
const _N_APP_END_FIRST_BYTES = 144

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_end{})-144]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_end{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_end{}.Kind)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_end{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_end{}.How)-16]

// app_stop の選び。
type n_app_stop_options uint32

const (
	// そのアプリが起動したアプリも全部止める。
	_N_APP_STOP_OPTIONS_TREE n_app_stop_options = 1 << 0
)

// ハンドルのアプリの今。
type n_app_status struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 終わっていないスレッドの数。
	Threads uint32
	// そのうち、眠り、待ち、止める呼び出しの中にある数。
	Waiting uint32
	// 最初のスレッド（終わるとアプリが終わる）の今。
	MainState n_thread_status
	Reserved1 uint32
	// 走らせているプログラムの名前（収まるだけ）。
	Program [32]byte
}

// n_app_status の最初の版の大きさ。
const _N_APP_STATUS_FIRST_BYTES = 56

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_status{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.Threads)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.Waiting)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.MainState)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.Reserved1)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_status{}.Program)-24]

// ハンドルのアプリの起動の段の時刻、ページフォールト、頁の数。
type n_app_usage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 段 s の時刻（単調時計の ns）は stage_ns[s - 1]。達していない段は 0。
	StageNs [5]uint64
	// ページフォールトの種類 k の回数は fault_kinds[k - 1]（全部のスレッドの累積）。
	FaultKinds [6]uint64
	// 作った私的なページ。
	FaultsMade uint64
	// マップした共有のページ。
	FaultsMapped uint64
	// 待ったページフォールト：pager の答えか、文書の読み込み。
	FaultsWaited uint64
	// ページフォールトにかかった時間の合計（ns）。
	FaultsNs uint64
	// 今の私的なページ（終わったアプリは 0）。
	PrivatePages uint64
	// 今マップしている共有のページ。
	SharedPages uint64
	// 最初の命令の前の私的なページ。
	FirstPrivatePages uint64
	// 最初の命令の前の共有のページ。
	FirstSharedPages uint64
}

// n_app_usage の最初の版の大きさ。
const _N_APP_USAGE_FIRST_BYTES = 160

var _ = [1]struct{}{}[unsafe.Sizeof(n_app_usage{})-160]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.StageNs)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FaultKinds)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FaultsMade)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FaultsMapped)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FaultsWaited)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FaultsNs)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.PrivatePages)-128]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.SharedPages)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FirstPrivatePages)-144]
var _ = [1]struct{}{}[unsafe.Offsetof(n_app_usage{}.FirstSharedPages)-152]

// 標本の形。
type n_audio_sample uint16

const (
	// int16_t。
	_N_AUDIO_SAMPLE_S16 n_audio_sample = 0
	// int32_t。
	_N_AUDIO_SAMPLE_S32 n_audio_sample = 1
	// float、-1 から 1。
	_N_AUDIO_SAMPLE_F32 n_audio_sample = 2
)

// 流れの形式。channel の順は WAVE と同じ（左前、右前、中央、低音、左後、右後、左と右の中央寄り、後ろの中央、左横、右横と
// 続く）。出口と数が同じならそのまま出し、違えば左右に混ぜる。名前の無い位置の channel は混ぜない。
type n_audio_format struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 0 より大きい Hz。
	Rate uint32
	// 1 以上。
	Channels uint16
	Sample n_audio_sample
}

// n_audio_format の最初の版の大きさ。
const _N_AUDIO_FORMAT_FIRST_BYTES = 16

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_format{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_format{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_format{}.Rate)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_format{}.Channels)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_format{}.Sample)-14]

// 位置の数え方（audio_stream_state と audio_capture_state の clock）。
type n_audio_clock uint32

const (
	// 出口か入口の装置が言う位置。
	_N_AUDIO_CLOCK_DEVICE n_audio_clock = 1 << 0
	// 出口が無く、時計で数えた。
	_N_AUDIO_CLOCK_ESTIMATED n_audio_clock = 1 << 1
	// 遠隔の相手の報告。
	_N_AUDIO_CLOCK_REMOTE n_audio_clock = 1 << 2
)

// 鳴らす流れの今。played_frames と played_at_ns は一組で、出口が位置を最後に報告した時の値。
type n_audio_stream_state struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// まだ混ぜていない frame。
	QueuedFrames uint32
	// 混ぜて出口へ渡し、まだ聞こえていない frame。
	DevicePendingFrames uint32
	// 聞こえ終えた frame の数（流れの始めか最後の audio_flush から）。
	PlayedFrames uint64
	// 書いた frame の数（played_frames と同じ始まりから）。
	CommittedFrames uint64
	// 出口の変更や電源の変化で音が途切れると増える。
	Generation uint32
	Clock n_audio_clock
	// 混ぜる時に音が足りなかった回数の累積。
	Underruns uint64
	// 足りなかった時間の累積（ns）。
	UnderrunNs uint64
	// played_frames を読んだ時の単調時計。
	PlayedAtNs uint64
	// 出口の時計の、単調時計に対する速さの差（10 億分の 1）。
	PacePpb int64
}

// n_audio_stream_state の最初の版の大きさ。
const _N_AUDIO_STREAM_STATE_FIRST_BYTES = 72

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_stream_state{})-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.QueuedFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.DevicePendingFrames)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.PlayedFrames)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.CommittedFrames)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.Generation)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.Clock)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.Underruns)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.UnderrunNs)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.PlayedAtNs)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_stream_state{}.PacePpb)-64]

// 録る流れの今。
type n_audio_capture_state struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 読める frame。輪に収まらず上書きされた分は数えない。
	AvailableFrames uint32
	// 入口の変更や電源の変化で音が途切れると増える。
	Generation uint32
	// 録った frame の数（流れの始めから）。
	CapturedFrames uint64
	// 読んだ frame の数。
	ReadFrames uint64
	// captured_frames の frame を入口から受けた時の単調時計。
	CapturedAtNs uint64
	// 読まれる前に上書きした frame の累積。
	Overruns uint64
	Clock n_audio_clock
	// 入口から音が来ている。
	Running uint32
	// 録る許しが取り消されて、流れは止まった。
	Revoked uint32
	Reserved1 uint32
}

// n_audio_capture_state の最初の版の大きさ。
const _N_AUDIO_CAPTURE_STATE_FIRST_BYTES = 64

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_capture_state{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.AvailableFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Generation)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.CapturedFrames)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.ReadFrames)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.CapturedAtNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Overruns)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Clock)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Running)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Revoked)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_capture_state{}.Reserved1)-60]

// 鳴らす流れ。輪は 48 kHz で約 170 ms を持つ。
//
// audio_close が解放する。0 は無い。
type n_audio_stream uintptr

// 録る流れ。
//
// audio_capture_close が解放する。0 は無い。
type n_audio_capture uintptr

// 出口と入口の種類。
type n_audio_kind uint32

const (
	_N_AUDIO_KIND_SPEAKER n_audio_kind = 0
	_N_AUDIO_KIND_HEADPHONE n_audio_kind = 1
	_N_AUDIO_KIND_LINE n_audio_kind = 2
	_N_AUDIO_KIND_DISPLAY n_audio_kind = 3
	_N_AUDIO_KIND_DIGITAL n_audio_kind = 4
	// 遠隔デスクトップの相手。
	_N_AUDIO_KIND_REMOTE n_audio_kind = 5
	_N_AUDIO_KIND_OTHER n_audio_kind = 6
	_N_AUDIO_KIND_MICROPHONE n_audio_kind = 7
)

// 刺す口に物が刺さっているか。
type n_audio_jack uint32

const (
	// 分からない。つながったままの装置も none。
	_N_AUDIO_JACK_NONE n_audio_jack = 0
	_N_AUDIO_JACK_EMPTY n_audio_jack = 1
	_N_AUDIO_JACK_PLUGGED n_audio_jack = 2
)

// 出入口の先の物のつながり方。
type n_audio_connectivity uint32

const (
	// 刺す口。刺さった物は jack が言う。
	_N_AUDIO_CONNECTIVITY_JACK n_audio_connectivity = 0
	// つながったままの装置（内蔵のスピーカーとマイク、USB の音の装置、遠隔の相手）。
	_N_AUDIO_CONNECTIVITY_FIXED n_audio_connectivity = 1
	// 内蔵の装置と刺す口の両方。jack は刺す口のこと。
	_N_AUDIO_CONNECTIVITY_JACK_AND_FIXED n_audio_connectivity = 2
)

// 刺す口の色。人が同じ形の口を見分ける印。
type n_audio_color uint32

const (
	_N_AUDIO_COLOR_UNKNOWN n_audio_color = 0
	_N_AUDIO_COLOR_BLACK n_audio_color = 1
	_N_AUDIO_COLOR_GREY n_audio_color = 2
	_N_AUDIO_COLOR_BLUE n_audio_color = 3
	_N_AUDIO_COLOR_GREEN n_audio_color = 4
	_N_AUDIO_COLOR_RED n_audio_color = 5
	_N_AUDIO_COLOR_ORANGE n_audio_color = 6
	_N_AUDIO_COLOR_YELLOW n_audio_color = 7
	_N_AUDIO_COLOR_PURPLE n_audio_color = 8
	_N_AUDIO_COLOR_PINK n_audio_color = 9
	_N_AUDIO_COLOR_WHITE n_audio_color = 10
	_N_AUDIO_COLOR_OTHER n_audio_color = 11
)

// 出入口が機械のどこにあるか。装置が自分で言う場所で、言わなければ unknown（画面の音は unknown）。
type n_audio_place uint32

const (
	_N_AUDIO_PLACE_UNKNOWN n_audio_place = 0
	// 本体の背面。
	_N_AUDIO_PLACE_REAR n_audio_place = 1
	_N_AUDIO_PLACE_FRONT n_audio_place = 2
	_N_AUDIO_PLACE_LEFT n_audio_place = 3
	_N_AUDIO_PLACE_RIGHT n_audio_place = 4
	_N_AUDIO_PLACE_TOP n_audio_place = 5
	_N_AUDIO_PLACE_BOTTOM n_audio_place = 6
	_N_AUDIO_PLACE_DRIVE_BAY n_audio_place = 7
	// 本体の中。蓋を開けないと届かない（内蔵のスピーカーなど）。
	_N_AUDIO_PLACE_INSIDE n_audio_place = 8
	// 本体と別の箱（ドッキングステーションなど）。
	_N_AUDIO_PLACE_DOCK n_audio_place = 9
	// 持ち運ぶ機械の蓋。
	_N_AUDIO_PLACE_LID n_audio_place = 10
)

// 刺す口の形。人に見せる名前を分けるものだけ。
type n_audio_connector uint32

const (
	_N_AUDIO_CONNECTOR_UNKNOWN n_audio_connector = 0
	// デジタルなら同軸。
	_N_AUDIO_CONNECTOR_RCA n_audio_connector = 1
	_N_AUDIO_CONNECTOR_OPTICAL n_audio_connector = 2
	_N_AUDIO_CONNECTOR_HDMI n_audio_connector = 3
	_N_AUDIO_CONNECTOR_DISPLAYPORT n_audio_connector = 4
)

// 鳴らすか録るか。
type n_audio_direction uint32

const (
	_N_AUDIO_DIRECTION_OUTPUT n_audio_direction = 0
	_N_AUDIO_DIRECTION_INPUT n_audio_direction = 1
)

// 装置の形式：rate の Hz、channels の数、bits の標本が container byte の中で左に寄る。
type n_audio_device_format struct {
	Rate uint32
	Channels uint16
	Bits uint8
	Container uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_device_format{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_device_format{}.Channels)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_device_format{}.Bits)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_device_format{}.Container)-7]

// 標本の大きさ：bits の標本が container byte の中で左に寄る。
type n_audio_size struct {
	Bits uint8
	Container uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_size{})-2]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_size{}.Container)-1]

// 出入口の一覧のスナップショット。項の文と並びはこのオブジェクトの中を指し、放すまで有効。
//
// audio_port_list_release が解放する。0 は無い。
type n_audio_port_list uintptr

// 出入口一つと、サービスの今の決め。形式は rates、sizes、channels の範囲の組で、どの組も開ける。
type n_audio_port struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 開くときの形式（選んだものか既定）。
	Format n_audio_device_format
	// 申告の間変わらず、使い直さない。
	Id uint32
	Direction n_audio_direction
	Kind n_audio_kind
	Jack n_audio_jack
	Connectivity n_audio_connectivity
	Place n_audio_place
	// 刺さった物で変わる。
	Connector n_audio_connector
	Color n_audio_color
	// 偽：開けない（装置が止まっている）。
	Available uint32
	// 今これが使われている（出口は鳴らし、入口は録る入口として選ばれている）。
	Playing uint32
	// 止めた後に動かすと、受け手が音を出し始めるまで 1 秒を超えることがある（時計の止まるデジタルの出口）。
	SlowRestart uint32
	ChannelsLow uint32
	ChannelsHigh uint32
	Reserved1 uint32
	// 開ける率（Hz、小さい順）。
	Rates unsafe.Pointer
	RatesCount uint64
	// 開ける標本の大きさ（小さい順）。
	Sizes unsafe.Pointer
	SizesCount uint64
	// 相手が名乗る名前（画面の製品名、遠隔の相手の機械の名前）。言語によらない。無ければ空。
	Peer unsafe.Pointer
	PeerBytes uint64
	// 起動をまたいで同じ語。設定の装置の鍵にする。
	Key unsafe.Pointer
	KeyBytes uint64
	// 人に見せる名前。一覧を取った時の言語で、種類、場所、色、刺す口、相手の名前から組み、同じ名前が一覧に二つ以上
	// あれば番号を足す。
	Label unsafe.Pointer
	LabelBytes uint64
}

// SetRates は rates に v を置く。s は v より長く生きない。
func (s *n_audio_port) SetRates(v []uint32) {
	s.Rates = unsafe.Pointer(unsafe.SliceData(v))
	s.RatesCount = uint64(len(v))
}

// RatesSlice は rates の指すメモリ（写さない）。
func (s *n_audio_port) RatesSlice() []uint32 {
	return unsafe.Slice((*uint32)(s.Rates), s.RatesCount)
}

// SetSizes は sizes に v を置く。s は v より長く生きない。
func (s *n_audio_port) SetSizes(v []n_audio_size) {
	s.Sizes = unsafe.Pointer(unsafe.SliceData(v))
	s.SizesCount = uint64(len(v))
}

// SizesSlice は sizes の指すメモリ（写さない）。
func (s *n_audio_port) SizesSlice() []n_audio_size {
	return unsafe.Slice((*n_audio_size)(s.Sizes), s.SizesCount)
}

// SetPeer は peer に v を置く。s は v より長く生きない。
func (s *n_audio_port) SetPeer(v string) {
	s.Peer = unsafe.Pointer(unsafe.StringData(v))
	s.PeerBytes = uint64(len(v))
}

// PeerString は peer を写した文字列。
func (s *n_audio_port) PeerString() string {
	return string(unsafe.Slice((*byte)(s.Peer), s.PeerBytes))
}

// SetKey は key に v を置く。s は v より長く生きない。
func (s *n_audio_port) SetKey(v string) {
	s.Key = unsafe.Pointer(unsafe.StringData(v))
	s.KeyBytes = uint64(len(v))
}

// KeyString は key を写した文字列。
func (s *n_audio_port) KeyString() string {
	return string(unsafe.Slice((*byte)(s.Key), s.KeyBytes))
}

// SetLabel は label に v を置く。s は v より長く生きない。
func (s *n_audio_port) SetLabel(v string) {
	s.Label = unsafe.Pointer(unsafe.StringData(v))
	s.LabelBytes = uint64(len(v))
}

// LabelString は label を写した文字列。
func (s *n_audio_port) LabelString() string {
	return string(unsafe.Slice((*byte)(s.Label), s.LabelBytes))
}

// n_audio_port の最初の版の大きさ。
const _N_AUDIO_PORT_FIRST_BYTES = 152

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_port{})-152]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Format)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Id)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Direction)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Kind)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Jack)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Connectivity)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Place)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Connector)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Color)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Available)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Playing)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.SlowRestart)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.ChannelsLow)-60]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.ChannelsHigh)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Reserved1)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Rates)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Sizes)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Peer)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Key)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_port{}.Label)-136]

// 録る許しの状態。
type n_audio_permit_state uint32

const (
	// 初めて開こうとして、まだ決まっていない。
	_N_AUDIO_PERMIT_STATE_ASKED n_audio_permit_state = 0
	_N_AUDIO_PERMIT_STATE_ALLOWED n_audio_permit_state = 1
	_N_AUDIO_PERMIT_STATE_REFUSED n_audio_permit_state = 2
)

// 録る許し一つ：利用者 user のプログラム program（起動をまたいで同じ番号）の状態。
type n_audio_permit_entry struct {
	User uint32
	State n_audio_permit_state
	Program uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_audio_permit_entry{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_permit_entry{}.State)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_audio_permit_entry{}.Program)-8]

// 身元の級。
type n_class uint32

const (
	_N_CLASS_USER n_class = 0
	_N_CLASS_ADMIN n_class = 1
	_N_CLASS_SYSTEM n_class = 2
)

// カーネルが証明するプロセスの身元。アプリは書けない。
type n_identity struct {
	// 利用者の番号。0 はシステム。
	User uint32
	// セッションの番号。0 はセッションの外。
	Session uint32
	Class n_class
	Reserved uint32
	// プログラムの番号：世代の登録簿の項から決まり、更新しても置き場所を変えても変わらない。0 は最初のプロセスだけ。
	Program uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_identity{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_identity{}.Session)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_identity{}.Class)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_identity{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_identity{}.Program)-16]

// channel_receive の選び。
type n_channel_receive_options uint32

const (
	// 次のメッセージを残し、その大きさだけを返す（添え物も受けない）。
	_N_CHANNEL_RECEIVE_OPTIONS_PEEK n_channel_receive_options = 1 << 1
	// 次のメッセージを容量までコピーして捨て、添え物を閉じ、全部の大きさを返す。
	_N_CHANNEL_RECEIVE_OPTIONS_DISCARD n_channel_receive_options = 1 << 2
)

// channel_receive_from が書くメッセージの記録。
type n_channel_message struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 添え物のハンドル。無い時と peek、discard では -1。
	Attached n_handle
	Reserved1 uint32
	// 送った時のアプリの識別子（カーネルが証明する）。一つのアプリのスレッドは、接続と渡された端をまたいでも同じ値。
	SenderApp uint64
}

// n_channel_message の最初の版の大きさ。
const _N_CHANNEL_MESSAGE_FIRST_BYTES = 24

var _ = [1]struct{}{}[unsafe.Sizeof(n_channel_message{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_channel_message{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_channel_message{}.Attached)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_channel_message{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_channel_message{}.SenderApp)-16]

// どの装置も持つ性質：バスの名前（下の device_bus_*）。
const _N_DEVICE_PROPERTY_BUS uint32 = 1751215105

// 根。
const _N_DEVICE_BUS_ROOT uint32 = 1919905536

// PCI の機能（PCI Express Base 6.0 の 7.5.1 の構成の頭）。
const _N_DEVICE_BUS_PCI uint32 = 1885563136

const _N_DEVICE_PCI_VENDOR uint32 = 1885563137

const _N_DEVICE_PCI_DEVICE uint32 = 1885563138

// 24 bit の class code（class、subclass、prog-if）。
const _N_DEVICE_PCI_CLASS uint32 = 1885563139

const _N_DEVICE_PCI_REVISION uint32 = 1885563140

const _N_DEVICE_PCI_SUBSYSTEM_VENDOR uint32 = 1885563141

const _N_DEVICE_PCI_SUBSYSTEM uint32 = 1885563142

// 機能の住所を一語で：segment 16 bit、bus 8 bit、device 5 bit、function 3 bit（ARI の機能は devfn の 8 bit 全部）。
const _N_DEVICE_PCI_ADDRESS uint32 = 1885563143

// SR-IOV の VF なら 1。
const _N_DEVICE_PCI_VIRTUAL uint32 = 1885563144

// 起動の画面（firmware が組んで OS へ渡した画面。バス device_bus_fixed の装置 "boot-screen" の性質）。
// 画素の記憶を資源に持つ装置の台帳の id。画素の記憶が RAM にある画面には無い。
const _N_DEVICE_SCREEN_OWNER uint32 = 1935897089

const _N_DEVICE_SCREEN_WIDTH uint32 = 1935897090

const _N_DEVICE_SCREEN_HEIGHT uint32 = 1935897091

const _N_DEVICE_SCREEN_PITCH uint32 = 1935897092

// 画素の形式。
const _N_DEVICE_SCREEN_FORMAT uint32 = 1935897093

// 画素の記憶の物理の番地。
const _N_DEVICE_SCREEN_ADDRESS uint32 = 1935897094

// 画素の記憶の byte の数（pitch × height）。
const _N_DEVICE_SCREEN_SIZE uint32 = 1935897095

// USB の装置。装置は上の hub の port の子で、根の hub の装置は制御器の機能の子。
const _N_DEVICE_BUS_USB uint32 = 1970496000

// USB の interface。装置の子で、級と番号のほかに装置の vendor・product・速さを持つ。
const _N_DEVICE_BUS_USB_INTERFACE uint32 = 1970497792

const _N_DEVICE_USB_VENDOR uint32 = 1970496001

const _N_DEVICE_USB_PRODUCT uint32 = 1970496002

const _N_DEVICE_USB_RELEASE uint32 = 1970496003

// 24 bit：class、subclass、protocol。装置か interface の。
const _N_DEVICE_USB_CLASS uint32 = 1970496004

const _N_DEVICE_USB_INTERFACE uint32 = 1970496005

// device_usb_speed の値。
const _N_DEVICE_USB_SPEED uint32 = 1970496006

// USB の装置の速さ（USB 2.0 の 4.2.1、USB 3.2 の 3.2.1）。値は速さの順。
type n_device_usb_speed_value uint32

const (
	// 1.5 Mb/s。
	_N_DEVICE_USB_SPEED_VALUE_LOW n_device_usb_speed_value = 0
	// 12 Mb/s。
	_N_DEVICE_USB_SPEED_VALUE_FULL n_device_usb_speed_value = 1
	// 480 Mb/s。
	_N_DEVICE_USB_SPEED_VALUE_HIGH n_device_usb_speed_value = 2
	_N_DEVICE_USB_SPEED_VALUE_GEN1X1 n_device_usb_speed_value = 3
	_N_DEVICE_USB_SPEED_VALUE_GEN1X2 n_device_usb_speed_value = 4
	_N_DEVICE_USB_SPEED_VALUE_GEN2X1 n_device_usb_speed_value = 5
	_N_DEVICE_USB_SPEED_VALUE_GEN2X2 n_device_usb_speed_value = 6
)

// HID の装置（HID 1.11）。transport（USB、I2C、利用者の空間）の装置の子。
const _N_DEVICE_BUS_HID uint32 = 1751737344

const _N_DEVICE_HID_VENDOR uint32 = 1751737345

const _N_DEVICE_HID_PRODUCT uint32 = 1751737346

const _N_DEVICE_HID_VERSION uint32 = 1751737347

// 一番上の collection の (usage page << 16 | usage)。複数ありうる。
const _N_DEVICE_HID_USAGE uint32 = 1751737348

// report の記述子の byte。
const _N_DEVICE_HID_DESCRIPTOR uint32 = 1751737349

// transport の装置のバスの名前。
const _N_DEVICE_HID_TRANSPORT uint32 = 1751737350

// transport が知る入力の report の最大の頻度（毎秒）。知らなければ無い。
const _N_DEVICE_HID_RATE uint32 = 1751737351

// HDA の codec の機能群（HDA 1.0a の 7.3.4.1、7.3.4.4）。HDA の制御器の実装が出す。
const _N_DEVICE_BUS_HDA uint32 = 1751408896

// Vendor ID の上の 16 bit。
const _N_DEVICE_HDA_VENDOR uint32 = 1751408897

// Vendor ID の下の 16 bit。
const _N_DEVICE_HDA_DEVICE uint32 = 1751408898

const _N_DEVICE_HDA_SUBSYSTEM uint32 = 1751408899

const _N_DEVICE_HDA_REVISION uint32 = 1751408900

// Function Group Type の Node Type：1 audio、2 modem。
const _N_DEVICE_HDA_GROUP uint32 = 1751408901

// codec の番地（0 から 14）。
const _N_DEVICE_HDA_ADDRESS uint32 = 1751408902

// ACPI の名前空間の節（Device と ThermalZone）。
const _N_DEVICE_BUS_ACPI uint32 = 1633906688

// _HID と _CID の字の byte。_CID は複数ありうる。
const _N_DEVICE_ACPI_ID uint32 = 1633906689

const _N_DEVICE_ACPI_UID uint32 = 1633906690

// 名前空間の道（"\_SB.PCI0.GPP0"）。
const _N_DEVICE_ACPI_PATH uint32 = 1633906691

// TPM 2.0 の装置（MSFT0101）の、ACPI の TPM2 表の Start Method（TCG ACPI Specification 1.5 の 3.2）。
const _N_DEVICE_ACPI_TPM_START uint32 = 1633906692

// TPM2 表の Address of CRB Control Area か FIFO Base Address。
const _N_DEVICE_ACPI_TPM_CONTROL uint32 = 1633906693

// TPM2 表の Start Method Specific Parameters の byte。
const _N_DEVICE_ACPI_TPM_PARAMS uint32 = 1633906694

// 節の種類：device_acpi_kind_*。
const _N_DEVICE_ACPI_KIND uint32 = 1633906695

// Device：_HID か _CID を持つ。
const _N_DEVICE_ACPI_KIND_DEVICE uint32 = 1

// ThermalZone（ACPI 6.5 の 11 章）。
const _N_DEVICE_ACPI_KIND_THERMAL_ZONE uint32 = 2

// WMI（PNP0C14 の装置の _WDG の要素）。PNP0C14 の記録の子。
const _N_DEVICE_BUS_WMI uint32 = 2003659008

// GUID の 16 byte（_WDG の並びのまま）。
const _N_DEVICE_WMI_GUID uint32 = 2003659009

// 2 字の ObjectId。事象には無い。
const _N_DEVICE_WMI_OBJECT uint32 = 2003659010

// 事象の Notify の値。事象だけ。
const _N_DEVICE_WMI_NOTIFY uint32 = 2003659011

const _N_DEVICE_WMI_INSTANCES uint32 = 2003659012

// device_wmi_flag_* の bit。
const _N_DEVICE_WMI_FLAGS uint32 = 2003659013

// WCxx で収集の始まりと終わりを知らせる。
const _N_DEVICE_WMI_FLAG_EXPENSIVE uint32 = 1

// データの塊でなく WMxx の方法の組。
const _N_DEVICE_WMI_FLAG_METHOD uint32 = 2

// 塊は一つの ASCIZ の文字列。
const _N_DEVICE_WMI_FLAG_STRING uint32 = 4

// 事象。
const _N_DEVICE_WMI_FLAG_EVENT uint32 = 8

// 機械が最初から持つ物（起動の画面）。名前で引く。
const _N_DEVICE_BUS_FIXED uint32 = 1718188032

const _N_DEVICE_FIXED_NAME uint32 = 1718188033

// 実装が提供するものの種類（device_offer の kind）。
const _N_DEVICE_OFFER_DISK uint32 = 1868981249

const _N_DEVICE_OFFER_NET uint32 = 1868983809

const _N_DEVICE_OFFER_AUDIO uint32 = 1868980481

const _N_DEVICE_OFFER_INPUT uint32 = 1868982529

const _N_DEVICE_OFFER_SCREEN uint32 = 1868985089

const _N_DEVICE_OFFER_GPU uint32 = 1868982017

// 実装の名（台帳の driver と filter の名）の byte の数の上限。
const _N_DEVICE_DRIVER_MAX uint32 = 47

// 割り込みの届け先の CPU が決まっていない（GPIO、子の割り込み）。
const _N_DEVICE_CPU_ANY uint32 = 4294967295

// 装置の状態。
type n_device_state uint32

const (
	// 持ち主が無く、結ぶ実装も無い。
	_N_DEVICE_STATE_UNBOUND n_device_state = 0
	// 受け渡しの途中か、実装が立ち上げている。
	_N_DEVICE_STATE_ATTACHING n_device_state = 1
	// 実装、装置を持つプログラム、カーネルの部品か HAL が持っている。
	_N_DEVICE_STATE_RUNNING n_device_state = 2
	// 持ち主は無い。結んだ実装が持てなかったか止まった。理由は reason。
	_N_DEVICE_STATE_FAILED n_device_state = 3
	// 持ち主が手放している。
	_N_DEVICE_STATE_DETACHING n_device_state = 4
	// 持ち主は無い。装置の管理者がプロセスの実装の像を選び、その像の claim を待つ。driver はその像の名。
	_N_DEVICE_STATE_WAITING n_device_state = 6
	// 装置の管理者が装置を戻している（why）。
	_N_DEVICE_STATE_RECOVERING n_device_state = 7
	// 持ち主は無い。前の持ち主の後に戻せなかった（why、why_device）。
	_N_DEVICE_STATE_UNRECOVERED n_device_state = 8
	// 組の claim が一員として押さえている（driver は claim のプログラムの名、why_device は claim した装置）。
	_N_DEVICE_STATE_HELD n_device_state = 9
	// 持ち主は無い。誰にも渡さない（why）。
	_N_DEVICE_STATE_REFUSED n_device_state = 10
)

// 状態の理由。
type n_device_why uint32

const (
	_N_DEVICE_WHY_NONE n_device_why = 0
	// unbound：バスがこの装置を同じ装置のほかの記録の実装に使わせている。返されると結ぶ。
	_N_DEVICE_WHY_BUS_BUSY n_device_why = 1
	// unbound：組のほかの一員がプロセスの実装を待つか持つ（why_device）。
	_N_DEVICE_WHY_GROUP_CLAIM n_device_why = 2
	// unbound：組のほかの一員にカーネルの実装が結ばれている（why_device）。
	_N_DEVICE_WHY_GROUP_KERNEL n_device_why = 3
	// recovering：戻しの途中。
	_N_DEVICE_WHY_RESETTING n_device_why = 4
	// recovering：リセットの後、機能が初期化の途中で生きている（PCIe 5.0 の 2.3.1、6.6.2）。
	_N_DEVICE_WHY_INITIALIZING n_device_why = 5
	// recovering：機械の眠りの間、戻しを止めた。目覚めの後に続ける。
	_N_DEVICE_WHY_PAUSED n_device_why = 6
	// unrecovered：バスが装置を戻す方法を持たない。
	_N_DEVICE_WHY_NO_RESET n_device_why = 7
	// unrecovered：範囲のリセットの範囲に外せない持ち主がいる（why_device）。
	_N_DEVICE_WHY_SCOPE_HOLDER n_device_why = 8
	// unrecovered：上の port の hot-plug を firmware が持つ。
	_N_DEVICE_WHY_FIRMWARE_SLOT n_device_why = 9
	// unrecovered：範囲に HAL が動かす機械の装置がいる（why_device）。
	_N_DEVICE_WHY_MACHINE_BELOW n_device_why = 10
	// unrecovered：リセットの後 1.0 s を越えて答えない。
	_N_DEVICE_WHY_NO_ANSWER n_device_why = 11
	// unrecovered：範囲のリセットを立てても効いた印が出ない。
	_N_DEVICE_WHY_RESET_NO_EFFECT n_device_why = 12
	// refused：firmware が級の規格の受け渡しで手放さない。
	_N_DEVICE_WHY_FIRMWARE_HELD n_device_why = 13
	// refused：装置の DMA を安全に通せない。reason にバスの理由。
	_N_DEVICE_WHY_DMA_UNSAFE n_device_why = 14
)

// 装置の電源の状態。
type n_device_power uint32

const (
	_N_DEVICE_POWER_D0 n_device_power = 0
	_N_DEVICE_POWER_D3HOT n_device_power = 1
	_N_DEVICE_POWER_D3COLD n_device_power = 2
)

// 最後の claim を断った時、装置の要求が claim の物の外へ届いた所。
type n_device_reach uint32

const (
	// IOMMU が DMA を訳さない：DMA は物理の記憶の全部へ届く。
	_N_DEVICE_REACH_PHYSICAL n_device_reach = 1 << 0
	// IOMMU が claim の領域への項の切替えの終わりを確かめない。
	_N_DEVICE_REACH_UNCONFIRMED n_device_reach = 1 << 1
	// IOMMU が機能の割り込みの要求を再割り当てすると言えない。
	_N_DEVICE_REACH_INTERRUPTS n_device_reach = 1 << 2
)

// 性質。size が 0 なら value は数。size が正なら value は装置の data の中の位置で、そこから size byte が値。同じ鍵が
// 複数あってよい（ACPI の _CID）。
type n_device_property struct {
	Key uint32
	Size uint32
	Value uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_property{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_property{}.Size)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_property{}.Value)-8]

// 実装がこの装置で提供するもの（ディスク、NIC、音の出口、画面）。kind は device_offer_*、label は人に見せる短い名。
type n_device_offer struct {
	Kind uint32
	Instance uint32
	Label [40]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_offer{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_offer{}.Instance)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_offer{}.Label)-8]

// filter が機能の実装の上か下か。
type n_device_layer_place uint32

const (
	_N_DEVICE_LAYER_PLACE_UPPER n_device_layer_place = 1
	_N_DEVICE_LAYER_PLACE_LOWER n_device_layer_place = 2
)

// 装置に重なる実装（filter）の一つ。
type n_device_layer struct {
	Place n_device_layer_place
	// filter の像の名。
	Name [48]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_layer{})-52]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_layer{}.Name)-4]

// 割り込みの届け方。
type n_device_interrupt_way uint32

const (
	// message の割り込み（PCI Express の MSI と MSI-X）。
	_N_DEVICE_INTERRUPT_WAY_MESSAGE n_device_interrupt_way = 0
	// 機械の割り込み制御器の入力の線（ACPI の機械では GSI）。
	_N_DEVICE_INTERRUPT_WAY_LINE n_device_interrupt_way = 1
	// GPIO の pin の割り込み。
	_N_DEVICE_INTERRUPT_WAY_GPIO n_device_interrupt_way = 2
	// 親の実装が自分の handler から配る子の割り込み。
	_N_DEVICE_INTERRUPT_WAY_CHILD n_device_interrupt_way = 3
)

// 装置の割り込みの一本。数は起動からの累積。
type n_device_interrupt struct {
	// 装置の中の名。バスが付ける。
	Name [32]byte
	Way n_device_interrupt_way
	// 今の届け先の CPU の番号。device_cpu_any は固定の届け先を持たない。
	Cpu uint32
	// IOMMU の割り込みの再割り当てを通る。
	Remapped uint32
	Reserved uint32
	// 入口に入った数。
	Delivered uint64
	// handler が自分の事象でないと答えた数。
	Unanswered uint64
	// handler が装置を静められず、線を塞いだまま返した数。
	Held uint64
	// その要求の ID の割り込みの要求を、IOMMU の割り込みの再割り当てが断った数。
	Faults uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_interrupt{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Way)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Cpu)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Remapped)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Reserved)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Delivered)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Unanswered)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Held)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_interrupt{}.Faults)-72]

// 台帳の装置の一件（device_ledger_item）。text と並びの欄は写しの中を指し、次の device_ledger_update か写しを放すまで
// 読める。
type n_device_record struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 起動の間、二度と使わない番号。
	Id uint32
	// 親の番号。根の子は根を指す。根の parent は 0。
	Parent uint32
	// この記録が変わった台帳の世代。
	Generation uint64
	// device_property_bus と同じ。
	Bus uint32
	State n_device_state
	// failed：持てなかったか止まったわけの負の結果コード。refused の dma_unsafe：バスのわけ。unbound と waiting：最後の
	// claim を断ったわけ（0 は断っていない）。
	Reason int32
	Power n_device_power
	// 近い NUMA node。-1 は知らない。
	Node int32
	Reserved1 uint32
	// 装置が言う名。空は言わない。
	Name unsafe.Pointer
	NameBytes uint64
	// バスの中の場所。
	Location unsafe.Pointer
	LocationBytes uint64
	// 持っている実装の名。プロセスの実装はプログラムの名。waiting は待つ像の名、held は組の claim のプログラムの名、
	// unbound で reason が負なら最後に断った claim の名。
	Driver unsafe.Pointer
	DriverBytes uint64
	// unbound と waiting で reason が負：最後の claim を断った時に装置の要求が届いた所。
	Reach n_device_reach
	Why n_device_why
	// 理由の装置の id。0 は無い。
	WhyDevice uint32
	// waiting で待つ像のマニフェストの役割の bit。ほかの状態では 0。
	DriverRoles uint32
	// waiting で待つ像のマニフェストの能力の bit。ほかの状態では 0。
	DriverCaps uint64
	Properties unsafe.Pointer
	PropertiesCount uint64
	Offers unsafe.Pointer
	OffersCount uint64
	// 依存先の装置の id。
	Depends unsafe.Pointer
	DependsCount uint64
	// 重なる filter。縦の順に下から：下の filter（バスに近い方から）、上の filter（機能の実装に近い方から）。
	Layers unsafe.Pointer
	LayersCount uint64
	Interrupts unsafe.Pointer
	InterruptsCount uint64
	// 性質の byte の区画（device_property の value の位置が指す）。
	Data unsafe.Pointer
	DataCount uint64
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *n_device_record) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *n_device_record) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetLocation は location に v を置く。s は v より長く生きない。
func (s *n_device_record) SetLocation(v string) {
	s.Location = unsafe.Pointer(unsafe.StringData(v))
	s.LocationBytes = uint64(len(v))
}

// LocationString は location を写した文字列。
func (s *n_device_record) LocationString() string {
	return string(unsafe.Slice((*byte)(s.Location), s.LocationBytes))
}

// SetDriver は driver に v を置く。s は v より長く生きない。
func (s *n_device_record) SetDriver(v string) {
	s.Driver = unsafe.Pointer(unsafe.StringData(v))
	s.DriverBytes = uint64(len(v))
}

// DriverString は driver を写した文字列。
func (s *n_device_record) DriverString() string {
	return string(unsafe.Slice((*byte)(s.Driver), s.DriverBytes))
}

// SetProperties は properties に v を置く。s は v より長く生きない。
func (s *n_device_record) SetProperties(v []n_device_property) {
	s.Properties = unsafe.Pointer(unsafe.SliceData(v))
	s.PropertiesCount = uint64(len(v))
}

// PropertiesSlice は properties の指すメモリ（写さない）。
func (s *n_device_record) PropertiesSlice() []n_device_property {
	return unsafe.Slice((*n_device_property)(s.Properties), s.PropertiesCount)
}

// SetOffers は offers に v を置く。s は v より長く生きない。
func (s *n_device_record) SetOffers(v []n_device_offer) {
	s.Offers = unsafe.Pointer(unsafe.SliceData(v))
	s.OffersCount = uint64(len(v))
}

// OffersSlice は offers の指すメモリ（写さない）。
func (s *n_device_record) OffersSlice() []n_device_offer {
	return unsafe.Slice((*n_device_offer)(s.Offers), s.OffersCount)
}

// SetDepends は depends に v を置く。s は v より長く生きない。
func (s *n_device_record) SetDepends(v []uint32) {
	s.Depends = unsafe.Pointer(unsafe.SliceData(v))
	s.DependsCount = uint64(len(v))
}

// DependsSlice は depends の指すメモリ（写さない）。
func (s *n_device_record) DependsSlice() []uint32 {
	return unsafe.Slice((*uint32)(s.Depends), s.DependsCount)
}

// SetLayers は layers に v を置く。s は v より長く生きない。
func (s *n_device_record) SetLayers(v []n_device_layer) {
	s.Layers = unsafe.Pointer(unsafe.SliceData(v))
	s.LayersCount = uint64(len(v))
}

// LayersSlice は layers の指すメモリ（写さない）。
func (s *n_device_record) LayersSlice() []n_device_layer {
	return unsafe.Slice((*n_device_layer)(s.Layers), s.LayersCount)
}

// SetInterrupts は interrupts に v を置く。s は v より長く生きない。
func (s *n_device_record) SetInterrupts(v []n_device_interrupt) {
	s.Interrupts = unsafe.Pointer(unsafe.SliceData(v))
	s.InterruptsCount = uint64(len(v))
}

// InterruptsSlice は interrupts の指すメモリ（写さない）。
func (s *n_device_record) InterruptsSlice() []n_device_interrupt {
	return unsafe.Slice((*n_device_interrupt)(s.Interrupts), s.InterruptsCount)
}

// SetData は data に v を置く。s は v より長く生きない。
func (s *n_device_record) SetData(v []uint8) {
	s.Data = unsafe.Pointer(unsafe.SliceData(v))
	s.DataCount = uint64(len(v))
}

// DataSlice は data の指すメモリ（写さない）。
func (s *n_device_record) DataSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Data), s.DataCount)
}

// n_device_record の最初の版の大きさ。
const _N_DEVICE_RECORD_FIRST_BYTES = 216

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_record{})-216]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Parent)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Generation)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Bus)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.State)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Reason)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Power)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Node)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Reserved1)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Name)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Location)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Driver)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Reach)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Why)-100]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.WhyDevice)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.DriverRoles)-108]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.DriverCaps)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Properties)-120]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Offers)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Depends)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Layers)-168]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Interrupts)-184]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_record{}.Data)-200]

// 接続の link（ACPI 6.5 の 6.4.3.8.1 GPIO Connection Descriptor、6.4.3.8.2 GenericSerialBus Connection Descriptors）。
type n_device_link uint32

const (
	_N_DEVICE_LINK_GPIO n_device_link = 0
	_N_DEVICE_LINK_I2C n_device_link = 1
	_N_DEVICE_LINK_SPI n_device_link = 2
	_N_DEVICE_LINK_UART n_device_link = 3
	_N_DEVICE_LINK_CSI2 n_device_link = 4
)

// 接続の旗。
type n_device_connection_flags uint32

const (
	// ほかの装置と分ける（_SHR）。
	_N_DEVICE_CONNECTION_FLAGS_SHARED n_device_connection_flags = 1 << 0
	// 直列のバス：やり取りを装置が始める（_SLV）。
	_N_DEVICE_CONNECTION_FLAGS_DEVICE_STARTS n_device_connection_flags = 1 << 1
	// GPIO：割り込みの接続（GpioInt）。無ければ IO の接続（GpioIo）。
	_N_DEVICE_CONNECTION_FLAGS_GPIO_INTERRUPT n_device_connection_flags = 1 << 2
	// GpioInt：edge で伝える。無ければ level（_MOD）。
	_N_DEVICE_CONNECTION_FLAGS_GPIO_EDGE n_device_connection_flags = 1 << 3
	// GpioInt：系を起こせる（_WKC）。
	_N_DEVICE_CONNECTION_FLAGS_GPIO_WAKE n_device_connection_flags = 1 << 4
)

// GpioInt の極性（_POL）。
type n_device_gpio_polarity uint8

const (
	_N_DEVICE_GPIO_POLARITY_ACTIVE_HIGH n_device_gpio_polarity = 0
	_N_DEVICE_GPIO_POLARITY_ACTIVE_LOW n_device_gpio_polarity = 1
	_N_DEVICE_GPIO_POLARITY_ACTIVE_BOTH n_device_gpio_polarity = 2
)

// GpioIo の向きの制限（_IOR）。
type n_device_gpio_restriction uint8

const (
	// 入りにも出にも使える。
	_N_DEVICE_GPIO_RESTRICTION_ANY n_device_gpio_restriction = 0
	_N_DEVICE_GPIO_RESTRICTION_INPUT n_device_gpio_restriction = 1
	_N_DEVICE_GPIO_RESTRICTION_OUTPUT n_device_gpio_restriction = 2
	// 形を明に変えるまで保つ。
	_N_DEVICE_GPIO_RESTRICTION_PRESERVE n_device_gpio_restriction = 3
)

// UART の parity（_PAR）。
type n_device_uart_parity uint8

const (
	_N_DEVICE_UART_PARITY_NONE n_device_uart_parity = 0
	_N_DEVICE_UART_PARITY_EVEN n_device_uart_parity = 1
	_N_DEVICE_UART_PARITY_ODD n_device_uart_parity = 2
	_N_DEVICE_UART_PARITY_MARK n_device_uart_parity = 3
	_N_DEVICE_UART_PARITY_SPACE n_device_uart_parity = 4
)

// GPIO の接続。pin の番号は提供者の中の 0 からの番号で、pin_first から pin_count 個。
type n_device_gpio struct {
	Polarity n_device_gpio_polarity
	// _PPI の値：0 既定、1 pull up、2 pull down、3 無し。0x80 から 0xff は提供者の作り手が決める値。
	Pull uint8
	Restriction n_device_gpio_restriction
	Reserved uint8
	// 出すときの力、百分の一 mA（_DRS）。0 は既定。
	DriveStrength uint16
	// 割り込みの揺れの除き、百分の一 ms（_DBT）。0 は除かない。
	Debounce uint16
	PinFirst uint32
	PinCount uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_gpio{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.Pull)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.Restriction)-2]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.Reserved)-3]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.DriveStrength)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.Debounce)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.PinFirst)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_gpio{}.PinCount)-12]

// I2C の接続。
type n_device_i2c struct {
	// 一番速い速さ、Hz（_SPE）。
	Speed uint32
	// _ADR。
	Address uint16
	// 10 bit の番地（_MOD）。
	TenBit uint8
	Reserved uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_i2c{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_i2c{}.Address)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_i2c{}.TenBit)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_i2c{}.Reserved)-7]

// SPI の接続。
type n_device_spi struct {
	// Hz（_SPE）。
	Speed uint32
	// 装置を選ぶ値（_ADR）。
	Select uint16
	// 一番小さい転送の bit の数（_LEN）。
	Bits uint8
	// 3 線（_MOD）。
	ThreeWire uint8
	// 選ぶ線は high で選ぶ（_DPL）。
	SelectHigh uint8
	// 二つ目の相で読む（_PHA）。
	PhaseSecond uint8
	// 休みの clock は high（_POL）。
	ClockHigh uint8
	Reserved uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_spi{})-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.Select)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.Bits)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.ThreeWire)-7]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.SelectHigh)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.PhaseSecond)-9]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.ClockHigh)-10]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_spi{}.Reserved)-11]

// UART の接続。
type n_device_uart struct {
	// _SPE。
	Baud uint32
	// _RXL。
	RxFifo uint16
	// _TXL。
	TxFifo uint16
	// 5 から 9（_LEN）。
	DataBits uint8
	// _STB：0 無し、1 一つ、2 一つ半、3 二つ。
	StopBits uint8
	Parity n_device_uart_parity
	// 0 無し、1 線（RTS と CTS）、2 XON と XOFF（_FLC）。
	Flow uint8
	// 使う線（_LIN）：bit 7 RTS、6 CTS、5 DTR、4 DSR、3 RI、2 DTD。
	Lines uint8
	// _END。
	BigEndian uint8
	Reserved [2]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_uart{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.RxFifo)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.TxFifo)-6]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.DataBits)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.StopBits)-9]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.Parity)-10]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.Flow)-11]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.Lines)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.BigEndian)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_uart{}.Reserved)-14]

// CSI-2 の接続。
type n_device_csi2 struct {
	// 0 は C-PHY、1 は D-PHY。
	Phy uint8
	// 受け手の口。
	LocalPort uint8
	Reserved [2]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_csi2{})-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_csi2{}.LocalPort)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_csi2{}.Reserved)-2]

// 接続：装置がほかの装置（提供者）の GPIO の pin か直列のバスを使う。
type n_device_connection struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Link n_device_link
	// 同じ link の接続の中の順（_CRS の順）。
	Slot uint32
	// 提供者の装置の id。0 は記述が名指す装置が木に無い。
	Provider uint32
	// 提供者の中の口の番号（Resource Source Index）。
	Instance uint32
	Flags n_device_connection_flags
	Reserved1 uint32
	Detail [16]byte
}

// DetailGpio は detail を選択肢 gpio として読み書きする。
func (s *n_device_connection) DetailGpio() *n_device_gpio {
	return (*n_device_gpio)(unsafe.Pointer(&s.Detail[0]))
}

// DetailI2c は detail を選択肢 i2c として読み書きする。
func (s *n_device_connection) DetailI2c() *n_device_i2c {
	return (*n_device_i2c)(unsafe.Pointer(&s.Detail[0]))
}

// DetailSpi は detail を選択肢 spi として読み書きする。
func (s *n_device_connection) DetailSpi() *n_device_spi {
	return (*n_device_spi)(unsafe.Pointer(&s.Detail[0]))
}

// DetailUart は detail を選択肢 uart として読み書きする。
func (s *n_device_connection) DetailUart() *n_device_uart {
	return (*n_device_uart)(unsafe.Pointer(&s.Detail[0]))
}

// DetailCsi2 は detail を選択肢 csi2 として読み書きする。
func (s *n_device_connection) DetailCsi2() *n_device_csi2 {
	return (*n_device_csi2)(unsafe.Pointer(&s.Detail[0]))
}

// n_device_connection の最初の版の大きさ。
const _N_DEVICE_CONNECTION_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_device_connection{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Link)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Slot)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Provider)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Instance)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Flags)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_device_connection{}.Detail)-32]

// 台帳の写し。id の順に並べて持つ。
//
// device_ledger_free が解放する。0 は無い。
type n_device_ledger uintptr

// 実装が見せる装置の口（装置ごとの道具、利用者の空間の半分の driver）。
type n_device int32

const (
	// 口が知らせた（実装の ddk_interface_signal）。
	_N_DEVICE_RECEIVABLE uint32 = 1
)

// 要求の入力の byte の数の上限。
const _N_DEVICE_REQUEST_INPUT_MAX uint64 = 65536

// 要求の出力の byte の数の上限。
const _N_DEVICE_REQUEST_OUTPUT_MAX uint64 = 1048576

// 問う住所の family（A と AAAA）。空は両方。
type n_dns_family uint32

const (
	// A。
	_N_DNS_FAMILY_IPV4 n_dns_family = 1 << 0
	// AAAA。
	_N_DNS_FAMILY_IPV6 n_dns_family = 1 << 1
)

// 名前引きの答えの状態。
type n_dns_status uint32

const (
	_N_DNS_STATUS_OK n_dns_status = 0
	// 名前が無い（RCODE 3）。
	_N_DNS_STATUS_NXDOMAIN n_dns_status = 1
	// 名前はあるが、その family の住所が無い。
	_N_DNS_STATUS_NODATA n_dns_status = 2
	_N_DNS_STATUS_SERVFAIL n_dns_status = 3
	_N_DNS_STATUS_REFUSED n_dns_status = 4
	// 問いか答えの形の誤り。
	_N_DNS_STATUS_FORMAT n_dns_status = 5
	_N_DNS_STATUS_TIMEOUT n_dns_status = 6
	// server に届かない。
	_N_DNS_STATUS_UNREACHABLE n_dns_status = 7
	_N_DNS_STATUS_CANCELLED n_dns_status = 8
	// 記憶か資源が足りない。
	_N_DNS_STATUS_RESOURCE n_dns_status = 9
)

// net_resolve の答えの状態。
type n_dns_result struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Status n_dns_status
	// 答えの残りの秒（一番短いもの）。
	Ttl uint32
}

// n_dns_result の最初の版の大きさ。
const _N_DNS_RESULT_FIRST_BYTES = 16

var _ = [1]struct{}{}[unsafe.Sizeof(n_dns_result{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_result{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_result{}.Status)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_result{}.Ttl)-12]

// 答えを一通ずつ受ける名前引き（net_connect が使う形）。
//
// dns_lookup_free が解放する。0 は無い。
type n_dns_lookup uintptr

// dns_lookup_take が受けた一通の答え。
type n_dns_answer struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// この答えが答える family（ipv4 か ipv6 の一つ）。
	Family n_dns_family
	Status n_dns_status
	// 0 か、問いが失敗したわけの負の結果コード。
	Result int32
	Ttl uint32
	// この問いの最後の答え。
	Last uint8
	Reserved1 [3]uint8
	Reserved2 uint32
}

// n_dns_answer の最初の版の大きさ。
const _N_DNS_ANSWER_FIRST_BYTES = 32

var _ = [1]struct{}{}[unsafe.Sizeof(n_dns_answer{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Family)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Status)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Result)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Ttl)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Last)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Reserved1)-25]
var _ = [1]struct{}{}[unsafe.Offsetof(n_dns_answer{}.Reserved2)-28]

// adapter の IPv4 の構成の出どころ。
type n_network_link_state uint32

const (
	// 装置が無い。
	_N_NETWORK_LINK_STATE_ABSENT n_network_link_state = 0
	// DHCP の答えを待っている。
	_N_NETWORK_LINK_STATE_SEARCHING n_network_link_state = 1
	// DHCP の住所がある。
	_N_NETWORK_LINK_STATE_LEASED n_network_link_state = 2
	// 固定の住所。
	_N_NETWORK_LINK_STATE_FIXED n_network_link_state = 3
)

// adapter の IPv6 の構成。DHCPv6 を使うかは RA の M と O の旗が決める（RFC 4861 の 4.2、RFC 8415 の 18.2 の前置き）。
type n_network_link6_state uint32

const (
	// 装置が無いか IPv6 が動いていない。
	_N_NETWORK_LINK6_STATE_ABSENT n_network_link6_state = 0
	// RA が DHCPv6 を求めない：住所は網の核が RA から作る。
	_N_NETWORK_LINK6_STATE_SLAAC n_network_link6_state = 1
	// DHCPv6 の答えを待っている。
	_N_NETWORK_LINK6_STATE_SEARCHING n_network_link6_state = 2
	// DHCPv6 から住所のほかの構成（DNS の server など）を得た（RFC 8415 の 18.2.6）。
	_N_NETWORK_LINK6_STATE_STATELESS n_network_link6_state = 3
	// DHCPv6 の住所がある（IA_NA）。
	_N_NETWORK_LINK6_STATE_LEASED n_network_link6_state = 4
	// 固定の IPv6 の住所。
	_N_NETWORK_LINK6_STATE_FIXED n_network_link6_state = 5
)

// サービス network が持つ adapter ごとの DHCP の構成の写し。
//
// network_links_free が解放する。0 は無い。
type n_network_links uintptr

// 一つの adapter の DHCP の構成の今。住所、経路、DNS の server はカーネルの表（net_addresses、net_routes、
// net_dns_servers）にある。
type n_network_link struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	State n_network_link_state
	// leased：借りた住所の残りの秒。期限なしは 0xffffffff。
	LeaseSeconds uint32
	State6 n_network_link6_state
	// IPv6 の leased：借りた住所の有効期間のうち一番短いものの残りの秒。期限なしは 0xffffffff。
	Lease6Seconds uint32
	Reserved1 uint32
	// NTP の server：DHCPv4 の option 42（RFC 2132 の 8.3）と DHCPv6 の OPTION_NTP_SERVER（RFC 5908 の 4）。写しの中を
	// 指し、写しを放すまで読める。
	Ntp unsafe.Pointer
	NtpCount uint64
}

// SetNtp は ntp に v を置く。s は v より長く生きない。
func (s *n_network_link) SetNtp(v []n_net_ip) {
	s.Ntp = unsafe.Pointer(unsafe.SliceData(v))
	s.NtpCount = uint64(len(v))
}

// NtpSlice は ntp の指すメモリ（写さない）。
func (s *n_network_link) NtpSlice() []n_net_ip {
	return unsafe.Slice((*n_net_ip)(s.Ntp), s.NtpCount)
}

// n_network_link の最初の版の大きさ。
const _N_NETWORK_LINK_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_network_link{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.State)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.LeaseSeconds)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.State6)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.Lease6Seconds)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_network_link{}.Ntp)-32]

// 文書の開き方。
type n_document_access uint32

const (
	// ある文書を読む。
	_N_DOCUMENT_ACCESS_READ n_document_access = 1
	// ある文書を読み書きする。
	_N_DOCUMENT_ACCESS_EDIT n_document_access = 2
	// 新しい空の文書。名前が使われていれば exists。
	_N_DOCUMENT_ACCESS_CREATE n_document_access = 3
	// 新しい中身。保存（か handle_close）で全部を一度に入れ替える。
	_N_DOCUMENT_ACCESS_REPLACE n_document_access = 4
)

// 文書の byte の錠の種類。
type n_document_claim_kind uint32

const (
	_N_DOCUMENT_CLAIM_KIND_SHARED n_document_claim_kind = 1
	_N_DOCUMENT_CLAIM_KIND_EXCLUSIVE n_document_claim_kind = 2
)

// document_claim の length：offset から文書の終わりの先まで全部。
const _N_DOCUMENT_WHOLE uint64 = 18446744073709551615

// 保存の仕方。
type n_document_commit_kind uint32

const (
	// 媒体に載るまで待つ。
	_N_DOCUMENT_COMMIT_KIND_WAIT n_document_commit_kind = 1
	// すぐ戻る。結果は文書のハンドルの saved で知らせる。
	_N_DOCUMENT_COMMIT_KIND_START n_document_commit_kind = 2
	// 最後に始めた保存の結果（まだなら not_ready）。
	_N_DOCUMENT_COMMIT_KIND_RESULT n_document_commit_kind = 3
)

// 項の見張りが見るもの。
type n_entry_watch_kind uint32

const (
	// パスの最後の名前を、そのフォルダーの中で（項があってもなくても）。
	_N_ENTRY_WATCH_KIND_NAME n_entry_watch_kind = 1
	// パスのフォルダーの直下の全部の項（その中のフォルダーの中は見ない）。
	_N_ENTRY_WATCH_KIND_FOLDER n_entry_watch_kind = 2
)

// C: が読むだけのわけ。
type n_store_reason uint32

const (
	// 書ける。
	_N_STORE_REASON_NONE n_store_reason = 0
	// 媒体が書き込みを断る：C: は読むだけで開いた。
	_N_STORE_REASON_MEDIUM n_store_reason = 1
	// C: を開いた後に、媒体が書き込みを断るようになった。
	_N_STORE_REASON_MEDIUM_LATER n_store_reason = 2
	// C: を開いた後に、媒体が C: より小さくなった。
	_N_STORE_REASON_SMALLER n_store_reason = 3
	// 保存の用意ができなかった。
	_N_STORE_REASON_PREPARE n_store_reason = 4
	// 保存を媒体へ書けなかった。
	_N_STORE_REASON_WRITE n_store_reason = 5
	// 変更を最後まで終えられなかった。
	_N_STORE_REASON_UNFINISHED n_store_reason = 6
	// 格納庫が自分の規則の破れを見つけた：C: の中身の確認が要る。
	_N_STORE_REASON_RULE n_store_reason = 7
)

// フォルダーの項か開いた文書の記録。
type n_entry struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 名前（残りは 0）。
	Name [256]byte
	// document か folder。
	Kind n_kind
	// modified の秒の中の ns。
	ModifiedNs uint32
	Size uint64
	// 変えた時刻（壁時計の秒）。
	Modified int64
	Id uint64
	// 名前の所有者の利用者（0 はシステム）。
	Owner uint32
	Reserved1 uint32
}

// n_entry の最初の版の大きさ。
const _N_ENTRY_FIRST_BYTES = 304

var _ = [1]struct{}{}[unsafe.Sizeof(n_entry{})-304]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Kind)-264]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.ModifiedNs)-268]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Size)-272]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Modified)-280]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Id)-288]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Owner)-296]
var _ = [1]struct{}{}[unsafe.Offsetof(n_entry{}.Reserved1)-300]

// C: の大きさと空き。
type n_store_usage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// C: の全体。
	Total uint64
	// 今の版の項が使う byte。
	Used uint64
	// 新しい中身が取れる byte：使われていない所から、保存を待つ変更が持つ所と、C: が自分の保存のために残す所を除く。
	Available uint64
	// 割り当ての単位。
	Block uint32
	Reason n_store_reason
	// reason が失敗によるなら、その失敗の結果コード（負）。ほかは 0。
	Error int64
}

// n_store_usage の最初の版の大きさ。
const _N_STORE_USAGE_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_store_usage{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Total)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Used)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Available)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Block)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Reason)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_store_usage{}.Error)-40]

// events_unwatch の答え。
type n_events_unwatched uint32

const (
	// その token の見張りは無い。
	_N_EVENTS_UNWATCHED_UNKNOWN n_events_unwatched = 0
	// 外した。
	_N_EVENTS_UNWATCHED_REMOVED n_events_unwatched = 1
	// もう知らせた（番地とタイマーの一度きりの見張り）。
	_N_EVENTS_UNWATCHED_NOTIFIED n_events_unwatched = 2
)

// GPU の仕事の進みを表す 64 bit の値。値は GPU が書くシステムメモリーの語で、減らない。channel でほかのプロセスへ渡せ、
// 渡した先でも同じ値を待てる。
type n_gpu_fence int32

// fence の値一つ。イベントキューで見張る：値が届くと receivable が立ち、fence が失敗すると closed も立つ。
type n_gpu_point int32

const (
	_N_GPU_POINT_RECEIVABLE uint32 = 1
	_N_GPU_POINT_CLOSED uint32 = 4
)

// GPU のドライバーが持つ GPU のメモリーの画像一枚。handle を持つプログラムは、その画像を同じ GPU のドライバーに
// 開かせてよい（handle が権利）。channel でほかのプロセスへ渡せる。
type n_gpu_buffer int32

// GPU の性質。
type n_gpu_flags uint32

const (
	// ディスプレイの出力を持つ（台帳の同じ装置が画面を出している）。
	_N_GPU_FLAGS_DISPLAY n_gpu_flags = 1 << 0
)

// 機械の GPU 一つ。
type n_gpu_info struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の装置の id。
	Device uint32
	// PCI の ID。
	Vendor uint16
	DeviceId uint16
	SubsystemVendor uint16
	SubsystemId uint16
	Flags n_gpu_flags
	// 近い NUMA ノード（-1：分からない）。
	Node int32
	Reserved1 uint32
	// 台帳の装置の名前。残りは 0。
	Name [64]byte
	// Vulkan のドライバーの実装の鍵（拡張ポイント nocturne.vulkan.driver の実装を選ぶ語）。残りは 0。
	Driver [64]byte
}

// n_gpu_info の最初の版の大きさ。
const _N_GPU_INFO_FIRST_BYTES = 160

var _ = [1]struct{}{}[unsafe.Sizeof(n_gpu_info{})-160]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Vendor)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.DeviceId)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.SubsystemVendor)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.SubsystemId)-18]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Flags)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Node)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Name)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_info{}.Driver)-96]

// 画素の形式。
type n_gpu_pixel_format uint32

const (
	_N_GPU_PIXEL_FORMAT_NONE n_gpu_pixel_format = 0
	_N_GPU_PIXEL_FORMAT_XRGB8888 n_gpu_pixel_format = 1
	_N_GPU_PIXEL_FORMAT_ARGB8888 n_gpu_pixel_format = 2
	_N_GPU_PIXEL_FORMAT_XBGR8888 n_gpu_pixel_format = 3
	_N_GPU_PIXEL_FORMAT_ABGR8888 n_gpu_pixel_format = 4
	_N_GPU_PIXEL_FORMAT_XRGB2101010 n_gpu_pixel_format = 5
	_N_GPU_PIXEL_FORMAT_ARGB2101010 n_gpu_pixel_format = 6
	_N_GPU_PIXEL_FORMAT_XBGR2101010 n_gpu_pixel_format = 7
	_N_GPU_PIXEL_FORMAT_ABGR2101010 n_gpu_pixel_format = 8
	_N_GPU_PIXEL_FORMAT_RGBA16F n_gpu_pixel_format = 9
)

// layout の線形の画像：行 y が記憶の頭から y × pitch byte に始まる width 画素の format の並び。
const _N_GPU_LAYOUT_LINEAR uint64 = 0

// buffer の値。画像でないメモリーは width、height、format、pitch が 0。
type n_gpu_buffer_value struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の装置の id。
	Device uint32
	// 画素。
	Width uint32
	Height uint32
	Format n_gpu_pixel_format
	// 行の間の byte。線形でない layout ではドライバーの値（0 でよい）。
	Pitch uint32
	Reserved1 uint32
	// 記憶の byte。0 でない。
	Size uint64
	// gpu_layout_linear か、その GPU のドライバーが決める配置（tile の並び、圧縮）の値。
	Layout uint64
}

// n_gpu_buffer_value の最初の版の大きさ。
const _N_GPU_BUFFER_VALUE_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_gpu_buffer_value{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Width)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Height)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Format)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Pitch)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Reserved1)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Size)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_gpu_buffer_value{}.Layout)-40]

// イメージの印。
type n_image_flags uint32

const (
	// エントリーイメージ（nocturne.abi を提供する）。
	_N_IMAGE_FLAGS_ENTRY n_image_flags = 1 << 0
	// プロセスのプログラムのイメージ。
	_N_IMAGE_FLAGS_PROGRAM n_image_flags = 1 << 1
)

// プロセスの中のイメージの、コードが読む部分。番地は全部マップした先の番地。
type n_image struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// イメージのオフセット 0 がマップされた番地。
	Base uint64
	// イメージは [base, base + span) にある。
	Span uint64
	// エントリーポイント（プログラム、ドライバー、プロセスのランタイム）。ほかは 0。
	Entry uint64
	// 8 byte の関数の番地の並び。前から呼ぶ。
	Init n_range
	// 後ろから呼ぶ。
	Fini n_range
	// TLS のテンプレート（初めの値の部分）。
	Tls n_range
	// TLS のブロックの全体。テンプレートの後ろは 0。0 は TLS なし。
	TlsBytes uint64
	TlsAlign uint64
	// 巻き戻しの索引（docs/nos.md の struct nos_unwind の並び）。
	UnwindIndex n_range
	// CFI の CIE と FDE。
	Unwind n_range
	// 静的な TLS（起動の集合）：TLS のブロックの、スレッドポインターからの差（0 以下）。ほかは 0。
	TlsOffset int64
	// 動的な TLS（起動の後に読み込んだイメージ）：プロセスの中の番号。ほかは 0。
	TlsNumber uint32
	Flags n_image_flags
}

// n_image の最初の版の大きさ。
const _N_IMAGE_FIRST_BYTES = 144

var _ = [1]struct{}{}[unsafe.Sizeof(n_image{})-144]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Base)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Span)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Entry)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Init)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Fini)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Tls)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.TlsBytes)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.TlsAlign)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.UnwindIndex)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Unwind)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.TlsOffset)-128]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.TlsNumber)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(n_image{}.Flags)-140]

// 結び付けの失敗のわけ。
type n_link_reason uint32

const (
	// 要求を満たすプロバイダーが無い。
	_N_LINK_REASON_PROVIDER n_link_reason = 1
	// 提供者の minor が要求に足りない。
	_N_LINK_REASON_VERSION n_link_reason = 2
	// 強いインポートのエクスポートが無いか、その since が要求の minor より新しい。
	_N_LINK_REASON_SYMBOL n_link_reason = 3
	// プロバイダーの依存に輪がある。
	_N_LINK_REASON_CYCLE n_link_reason = 4
	// SINGLE のイメージを文書で名指したか、SINGLE の組の表の項が食い違う。
	_N_LINK_REASON_SINGLE n_link_reason = 5
	// 置き換えの項が置き換えられるエクスポートを指さない。
	_N_LINK_REASON_REPLACEMENT n_link_reason = 6
	// nocturne.abi を要求できないイメージが要求した。
	_N_LINK_REASON_ABI n_link_reason = 7
	// 文書の種類が読み込みに合わないか、イメージが壊れている。
	_N_LINK_REASON_KIND n_link_reason = 8
	// プログラムが提供する名前と major を、ほかのイメージも提供する。
	_N_LINK_REASON_CONFLICT n_link_reason = 9
	// 起動の集合にプロセスのランタイムがちょうど一つないか、二つ目を読み込んだ。
	_N_LINK_REASON_RUNTIME n_link_reason = 10
)

// 結び付けの失敗。
type n_link_failure struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Reason n_link_reason
	Major uint32
	Minor uint32
	Reserved1 uint32
	// 要求を持っていたイメージの文書の名前。
	Image [128]byte
	// 足りないプロバイダー。
	Provider [128]byte
	// 足りないシンボル（symbol のほかは空）。
	Symbol [256]byte
}

// n_link_failure の最初の版の大きさ。
const _N_LINK_FAILURE_FIRST_BYTES = 536

var _ = [1]struct{}{}[unsafe.Sizeof(n_link_failure{})-536]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Reason)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Major)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Minor)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Reserved1)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Image)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Provider)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(n_link_failure{}.Symbol)-280]

// 結び付けの表を重ねる下の表。
type n_binding_under uint32

const (
	// 呼ぶ側のプロセスの表。
	_N_BINDING_UNDER_PROCESS n_binding_under = 0
	// 今の既定の表。
	_N_BINDING_UNDER_DEFAULT n_binding_under = 1
)

// 装置の種類。
type n_input_kind uint32

const (
	_N_INPUT_KIND_KEYBOARD n_input_kind = 1 << 0
	// マウスなど、相対の動きと絶対の位置の指。
	_N_INPUT_KIND_POINTER n_input_kind = 1 << 1
	// 接触板：指の動きを指の動きと滑りに直して窓へ渡す。
	_N_INPUT_KIND_TOUCHPAD n_input_kind = 1 << 3
	_N_INPUT_KIND_TOUCHSCREEN n_input_kind = 1 << 4
	_N_INPUT_KIND_PEN n_input_kind = 1 << 5
)

// 装置の能力。
type n_input_ability uint32

const (
	// 縦の wheel。
	_N_INPUT_ABILITY_WHEEL n_input_ability = 1 << 0
	// 横の wheel。
	_N_INPUT_ABILITY_HORIZONTAL_WHEEL n_input_ability = 1 << 1
	// wheel が刻みの一部を出す（HID の Resolution Multiplier）。
	_N_INPUT_ABILITY_WHEEL_FINE n_input_ability = 1 << 2
	_N_INPUT_ABILITY_PRESSURE n_input_ability = 1 << 3
	_N_INPUT_ABILITY_TILT n_input_ability = 1 << 4
	_N_INPUT_ABILITY_TWIST n_input_ability = 1 << 5
	// ペンが面に触れる前の位置を出す。
	_N_INPUT_ABILITY_HOVER n_input_ability = 1 << 6
	_N_INPUT_ABILITY_ERASER n_input_ability = 1 << 7
	// 位置が絶対（タブレット、仮想の指）。
	_N_INPUT_ABILITY_ABSOLUTE n_input_ability = 1 << 8
	// Caps Lock などの光がある。
	_N_INPUT_ABILITY_LIGHTS n_input_ability = 1 << 9
)

// つながっている入力の装置一つ。数の欄の 0 は「分からない」。
type n_input_device struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 装置の番号。つながっている間は変わらず、窓の事象の device と同じ。
	Device uint32
	Kinds n_input_kind
	Abilities n_input_ability
	Vendor uint32
	Product uint32
	// 相対の動きの解像度。
	CountsPerInchX uint32
	CountsPerInchY uint32
	// 面の物理の大きさ（μm）。
	SurfaceUmX uint32
	SurfaceUmY uint32
	// 同時に出す接触の数。接触を出さない装置は 0。
	ContactsMax uint32
	// 装置が申告した報告の最大の頻度。
	ReportsPerSecond uint32
	Reserved1 uint32
	// 識別子。設定の装置ごとの記録と同じ語（USB は "usb:vvvv:pppp:xxxxxxxx:i"、I2C の HID は "acpi:<_HID>:<_UID>"）。
	Id unsafe.Pointer
	IdBytes uint64
	// 装置が名乗る名前。無ければ空。
	Name unsafe.Pointer
	NameBytes uint64
}

// SetId は id に v を置く。s は v より長く生きない。
func (s *n_input_device) SetId(v string) {
	s.Id = unsafe.Pointer(unsafe.StringData(v))
	s.IdBytes = uint64(len(v))
}

// IdString は id を写した文字列。
func (s *n_input_device) IdString() string {
	return string(unsafe.Slice((*byte)(s.Id), s.IdBytes))
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *n_input_device) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *n_input_device) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// n_input_device の最初の版の大きさ。
const _N_INPUT_DEVICE_FIRST_BYTES = 88

var _ = [1]struct{}{}[unsafe.Sizeof(n_input_device{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Kinds)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Abilities)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Vendor)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Product)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.CountsPerInchX)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.CountsPerInchY)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.SurfaceUmX)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.SurfaceUmY)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.ContactsMax)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.ReportsPerSecond)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Reserved1)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Id)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_input_device{}.Name)-72]

// 装置の一覧のスナップショット。項の文はこのオブジェクトの中を指し、放すまで有効。
//
// input_device_list_release が解放する。0 は無い。
type n_input_device_list uintptr

// 文の言葉と Intl の言語。
type n_language uint32

const (
	_N_LANGUAGE_JAPANESE n_language = 0
	_N_LANGUAGE_ENGLISH n_language = 1
)

// 地域：日付の順、時刻の形、数の区切り、通貨の既定。
type n_region uint32

const (
	_N_REGION_JAPAN n_region = 0
	_N_REGION_US n_region = 1
	_N_REGION_UK n_region = 2
)

// 日付の順。of_region は地域に従う（設定の値だけ。locale の date_order は解いた値）。
type n_date_order uint32

const (
	_N_DATE_ORDER_OF_REGION n_date_order = 0
	_N_DATE_ORDER_YMD n_date_order = 1
	_N_DATE_ORDER_MDY n_date_order = 2
	_N_DATE_ORDER_DMY n_date_order = 3
)

// 今の言語と書式。
type n_locale struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Language n_language
	Region n_region
	// ymd、mdy、dmy のどれか。
	DateOrder n_date_order
	// 時刻を 12 時間の形で書く。
	Clock12 uint8
	// 小数点の ASCII の文字。
	Point uint8
	// 桁の区切りの ASCII の文字。
	Group uint8
	ReservedPad uint8
	// BCP 47 の言語のタグ："ja"、"en-US"、"en-GB"、"en"。ライブラリーの中の文字で、プロセスの終わりまで有効。
	Tag unsafe.Pointer
	TagBytes uint64
}

// SetTag は tag に v を置く。s は v より長く生きない。
func (s *n_locale) SetTag(v string) {
	s.Tag = unsafe.Pointer(unsafe.StringData(v))
	s.TagBytes = uint64(len(v))
}

// TagString は tag を写した文字列。
func (s *n_locale) TagString() string {
	return string(unsafe.Slice((*byte)(s.Tag), s.TagBytes))
}

// n_locale の最初の版の大きさ。
const _N_LOCALE_FIRST_BYTES = 40

var _ = [1]struct{}{}[unsafe.Sizeof(n_locale{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Language)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Region)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.DateOrder)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Clock12)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Point)-21]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Group)-22]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.ReservedPad)-23]
var _ = [1]struct{}{}[unsafe.Offsetof(n_locale{}.Tag)-24]

// 書式に渡す日付と時刻（地方時）。
type n_calendar_time struct {
	// 年（2026 なら 2026）。
	Year int32
	// 1〜12。
	Month uint32
	// 1〜31。
	Day uint32
	// 0（日曜）〜6。
	Weekday uint32
	Hour uint32
	Minute uint32
	Second uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_calendar_time{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Month)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Day)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Weekday)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Hour)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Minute)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Second)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_calendar_time{}.Reserved)-28]

// 機械の今。
type n_machine struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 記憶の全体と空き（byte）。
	TotalMemory uint64
	FreeMemory uint64
	// カーネルのヒープが使う byte。
	HeapUsed uint64
	// 単調時計（ns）。
	UptimeNs uint64
	// スレッドの数。
	Tasks uint32
	// 起動の画面の大きさ。
	ScreenWidth uint32
	ScreenHeight uint32
	Reserved1 uint32
	// CPU の名前。
	Cpu [64]byte
	// 系の名前と版。
	Os [64]byte
}

// n_machine の最初の版の大きさ。
const _N_MACHINE_FIRST_BYTES = 184

var _ = [1]struct{}{}[unsafe.Sizeof(n_machine{})-184]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.TotalMemory)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.FreeMemory)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.HeapUsed)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.UptimeNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.Tasks)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.ScreenWidth)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.ScreenHeight)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.Reserved1)-52]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.Cpu)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_machine{}.Os)-120]

// CPU の数。
type n_processors struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// ファームウェアが挙げる CPU。CPU の番号（cpu_index）はこれより小さい。
	Detected uint32
	// 動いている CPU。
	Online uint32
	// アプリのスレッドを走らせる CPU（動いている全部）。
	Scheduler uint32
	Reserved1 uint32
}

// n_processors の最初の版の大きさ。
const _N_PROCESSORS_FIRST_BYTES = 24

var _ = [1]struct{}{}[unsafe.Sizeof(n_processors{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_processors{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_processors{}.Detected)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_processors{}.Online)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_processors{}.Scheduler)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_processors{}.Reserved1)-20]

// 頁の大きさ（byte）：予約、commit、共有のページ、コードの領域の単位。
const _N_PAGE_BYTES uint32 = 4096

// 頁の触れ方。
type n_memory_access uint32

const (
	_N_MEMORY_ACCESS_READ n_memory_access = 1
	_N_MEMORY_ACCESS_READ_WRITE n_memory_access = 2
	// 触れられない：番地だけの予約か、commit したまま触れさせない頁。
	_N_MEMORY_ACCESS_NONE n_memory_access = 4
)

// memory_reserve の選び。
type n_memory_reserve_options uint32

const (
	// 頁ごとの書き込みの記録を持つ（memory_written）。
	_N_MEMORY_RESERVE_OPTIONS_WRITE_RECORD n_memory_reserve_options = 1 << 0
)

// memory_written の選び。
type n_memory_written_options uint32

const (
	// 読んだ範囲の記録を消す。
	_N_MEMORY_WRITTEN_OPTIONS_RESET n_memory_written_options = 1 << 0
)

// コードの領域の区画の種類。プロセスのマップはどれも、書けて実行できることが無い。
type n_code_kind uint32

const (
	// 読みと実行。
	_N_CODE_KIND_TEXT n_code_kind = 1
	// 読みだけ。表はここに置く。
	_N_CODE_KIND_CONSTANT n_code_kind = 2
	// 読み書き（実行しない）。
	_N_CODE_KIND_DATA n_code_kind = 3
)

// コードの領域に入れる区画：領域の中の offset（頁の倍数）から bytes（頁へ切り上げる）を、番地 content の頭の
// content_bytes byte で埋め、残りを 0 にする。
type n_code_segment struct {
	Offset uint64
	Bytes uint64
	Content uint64
	ContentBytes uint64
	Kind n_code_kind
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_code_segment{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_segment{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_segment{}.Content)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_segment{}.ContentBytes)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_segment{}.Kind)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_segment{}.Reserved)-36]

// 同じ入れの constant の区画の中の [offset, offset + bytes) にある表。bytes が 0 なら表は無い。
type n_code_table struct {
	Offset uint64
	Bytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_code_table{})-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_table{}.Bytes)-8]

// 名の表（code_tables の names）の一項：入れた後の番地の範囲 [start, start + bytes)（同じ入れの text の区画の中）と、
// 名の文字の表の頭からの [text, text + text_bytes) の UTF-8。
type n_code_name struct {
	Start uint64
	Bytes uint64
	Text uint64
	TextBytes uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_code_name{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_name{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_name{}.Text)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_name{}.TextBytes)-24]

// コードの入れに添える表（docs/nocturne-native-abi.md の §7）。
type n_code_tables struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 起きると分かっている fault：命令の番地と再開先の番地の組の昇順の並び。
	Faults n_code_table
	// DWARF の CFI（CIE と FDE の並び）。プロセスが巻き戻しに登録する。
	Unwind n_code_table
	// 関数の入口の番地（u64）の昇順の並び。
	Entries n_code_table
	// 関数の名：code_name の並び（start の昇順で重ならない）。
	Names n_code_table
	// 名の文字。
	Text n_code_table
}

// n_code_tables の最初の版の大きさ。
const _N_CODE_TABLES_FIRST_BYTES = 88

var _ = [1]struct{}{}[unsafe.Sizeof(n_code_tables{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Faults)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Unwind)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Entries)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Names)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_code_tables{}.Text)-72]

// 住所の文字の一番長いもの（zone の付いた IPv6）の byte の数。
const _N_NET_IP_TEXT_MAX uint32 = 63

// 住所の family。
type n_net_family uint8

const (
	// 住所が無い。socket の local では「両方の family の全部の住所」。
	_N_NET_FAMILY_ANY n_net_family = 0
	_N_NET_FAMILY_IPV4 n_net_family = 4
	_N_NET_FAMILY_IPV6 n_net_family = 6
)

// IP の住所。bytes は網の byte 順で、IPv4 は先の 4 byte（残りは 0）。範囲のある IPv6 の住所（link-local の単一の宛先と、
// link の範囲の multicast：RFC 4291 の 2.5.6 と 2.7）は zone に adapter の id を持ち（RFC 4007 の 6）、ほかの住所の
// zone は 0。
type n_net_ip struct {
	Family n_net_family
	Reserved [3]uint8
	Zone uint32
	Bytes [16]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_ip{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ip{}.Reserved)-1]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ip{}.Zone)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ip{}.Bytes)-8]

// 住所と port（この機械の byte 順）。
type n_net_endpoint struct {
	Ip n_net_ip
	Port uint16
	Reserved uint16
	Reserved2 uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_endpoint{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_endpoint{}.Port)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_endpoint{}.Reserved)-26]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_endpoint{}.Reserved2)-28]

// 住所と経路と DNS の server の出どころ。
type n_net_origin uint8

const (
	// 網の核：loopback と IPv6 の link-local（RFC 4862 の 5.3）。
	_N_NET_ORIGIN_LINK n_net_origin = 0
	// 利用者が決めた固定のもの（サービス network が入れる）。
	_N_NET_ORIGIN_MANUAL n_net_origin = 1
	// DHCPv4（RFC 2131）の答え（サービス network が入れる）。
	_N_NET_ORIGIN_DHCP n_net_origin = 2
	// 網の核：RA の接頭辞からの住所（RFC 4862 の 5.5.3）。
	_N_NET_ORIGIN_SLAAC n_net_origin = 3
	// 網の核：一時の住所（RFC 8981）。
	_N_NET_ORIGIN_TEMPORARY n_net_origin = 4
	// 網の核：RA の経路、接頭辞、RDNSS。
	_N_NET_ORIGIN_RA n_net_origin = 5
)

// adapter の今。
type n_net_adapter_flags uint32

const (
	// 装置がある。
	_N_NET_ADAPTER_FLAGS_PRESENT n_net_adapter_flags = 1 << 0
	// link が上がっている。
	_N_NET_ADAPTER_FLAGS_LINK n_net_adapter_flags = 1 << 1
	// この機械の中だけの adapter（127.0.0.0/8、::1）。
	_N_NET_ADAPTER_FLAGS_LOOPBACK n_net_adapter_flags = 1 << 2
	// IPv6 が動いている。
	_N_NET_ADAPTER_FLAGS_IPV6 n_net_adapter_flags = 1 << 3
	// link の上の router が RA で M を言った：住所が DHCPv6 で得られる（RFC 4861 の 4.2）。
	_N_NET_ADAPTER_FLAGS_RA_MANAGED n_net_adapter_flags = 1 << 4
	// RA の O：住所のほかの設定（DNS など）が DHCPv6 で得られる。
	_N_NET_ADAPTER_FLAGS_RA_OTHER n_net_adapter_flags = 1 << 5
)

// adapter。id は起動の間保たれ、装置が去っても present の落ちた記録が残る。id は 1 から、loopback は 1。
type n_net_adapter struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id uint32
	Flags n_net_adapter_flags
	// Ethernet の局の番地。loopback は 0。
	Mac [6]uint8
	Reserved1 uint16
	// 今の IP の MTU（link の頭を除く）。
	Mtu uint32
	// 装置が受けられる最大。
	MtuMax uint32
	// link の速さ（bit/s）。0 は知らない。
	Speed uint64
	TxQueues uint32
	RxQueues uint32
	// 実装の名と番号（"<実装の名>.0"）。
	Name [32]byte
	// 装置の場所（"pci 0000:03:00.0"）。
	Location [48]byte
}

// n_net_adapter の最初の版の大きさ。
const _N_NET_ADAPTER_FIRST_BYTES = 128

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_adapter{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Mac)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Reserved1)-22]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Mtu)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.MtuMax)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Speed)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.TxQueues)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.RxQueues)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Name)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_adapter{}.Location)-80]

// adapter の数。起動からの累積で、減らない。
type n_net_stats struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	RxFrames uint64
	RxBytes uint64
	RxMulticast uint64
	RxDropped uint64
	RxErrors uint64
	TxFrames uint64
	TxBytes uint64
	TxDropped uint64
	TxErrors uint64
}

// n_net_stats の最初の版の大きさ。
const _N_NET_STATS_FIRST_BYTES = 80

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_stats{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.RxFrames)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.RxBytes)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.RxMulticast)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.RxDropped)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.RxErrors)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.TxFrames)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.TxBytes)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.TxDropped)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_stats{}.TxErrors)-72]

// 住所の状態（RFC 4862 の 2）。
type n_net_address_state uint8

const (
	// 重なりを確かめている（IPv6 は DAD、IPv4 は RFC 5227 の probe）。送りの元にも受けの宛先にも使わない。
	_N_NET_ADDRESS_STATE_TENTATIVE n_net_address_state = 0
	_N_NET_ADDRESS_STATE_PREFERRED n_net_address_state = 1
	// 新しい接続の元にしない（RFC 4862 の 5.5.4）。
	_N_NET_ADDRESS_STATE_DEPRECATED n_net_address_state = 2
	// 重なりが見つかった。使わない。
	_N_NET_ADDRESS_STATE_DUPLICATE n_net_address_state = 3
)

// 住所の表の一つ。
type n_net_address struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	// 接頭辞の bit の数（on-link の網）。
	Prefix uint8
	State n_net_address_state
	Origin n_net_origin
	Reserved1 uint8
	Ip n_net_ip
	// 単調時計の ns。clock_never は期限なし。
	PreferredUntil uint64
	// 過ぎたら消える。
	ValidUntil uint64
}

// n_net_address の最初の版の大きさ。
const _N_NET_ADDRESS_FIRST_BYTES = 56

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_address{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Prefix)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.State)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Origin)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Reserved1)-15]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.Ip)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.PreferredUntil)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_address{}.ValidUntil)-48]

// 経路の表の一つ。宛先に合う経路のうち、接頭辞の一番長いもの、その中で metric の一番小さいものが使われる。
type n_net_route struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 宛先の網。接頭辞の外の bit は 0。
	Destination n_net_ip
	// 次の router。family が any なら宛先は link の上。
	Gateway n_net_ip
	Adapter uint32
	Metric uint32
	Prefix uint8
	Origin n_net_origin
	Reserved1 [2]uint8
	// 経路の MTU（RA の MTU の項、Path MTU の知らせ）。0 は adapter の MTU。
	Mtu uint32
	ValidUntil uint64
}

// n_net_route の最初の版の大きさ。
const _N_NET_ROUTE_FIRST_BYTES = 80

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_route{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Destination)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Gateway)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Adapter)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Metric)-60]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Prefix)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Origin)-65]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Reserved1)-66]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.Mtu)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_route{}.ValidUntil)-72]

// 近隣の状態（ARP、RFC 826。NDP、RFC 4861 の 7.3.2）。
type n_net_neighbor_state uint8

const (
	// 尋ねている。
	_N_NET_NEIGHBOR_STATE_INCOMPLETE n_net_neighbor_state = 0
	_N_NET_NEIGHBOR_STATE_REACHABLE n_net_neighbor_state = 1
	_N_NET_NEIGHBOR_STATE_STALE n_net_neighbor_state = 2
	_N_NET_NEIGHBOR_STATE_DELAY n_net_neighbor_state = 3
	_N_NET_NEIGHBOR_STATE_PROBE n_net_neighbor_state = 4
)

// 近隣の表の一つ。
type n_net_neighbor struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	State n_net_neighbor_state
	// IPv6：相手が router と言った（NA の R、RFC 4861 の 4.4）。
	Router uint8
	Mac [6]uint8
	Ip n_net_ip
	Reserved1 uint32
}

// n_net_neighbor の最初の版の大きさ。
const _N_NET_NEIGHBOR_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_neighbor{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.State)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Router)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Mac)-14]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Ip)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_neighbor{}.Reserved1)-44]

// 名前引きが聞く recursive の DNS の server。並びは manual、dhcp、ra の順（RFC 8106 の 5.3.1）、同じ出どころの中は
// 着いた順。
type n_net_dns_server struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Adapter uint32
	Origin n_net_origin
	Reserved1 [3]uint8
	Ip n_net_ip
	ValidUntil uint64
}

// n_net_dns_server の最初の版の大きさ。
const _N_NET_DNS_SERVER_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_dns_server{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.Adapter)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.Origin)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.Reserved1)-13]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.Ip)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_dns_server{}.ValidUntil)-40]

// 送りの元の選び（net_source）。
type n_net_source_flags uint32

const (
	// 一時の住所より公の住所を好む（RFC 6724 の Rule 7 を逆にする）。
	_N_NET_SOURCE_FLAGS_PUBLIC n_net_source_flags = 1 << 0
)

// UDP の socket。
type n_udp int32

const (
	// datagram か誤りの知らせが待っている。
	_N_UDP_RECEIVABLE uint32 = 1
	// 送りが入る。
	_N_UDP_SENDABLE uint32 = 2
)

// TCP の接続か listener。
type n_tcp int32

const (
	// 受けるバイト、相手の終わり、受ける接続がある。接続が終わった時も立つ。
	_N_TCP_RECEIVABLE uint32 = 1
	// 送りが入る。接続が立った。
	_N_TCP_SENDABLE uint32 = 2
	// 接続が終わった。
	_N_TCP_CLOSED uint32 = 4
)

// ICMP の echo（RFC 792、RFC 4443 の 4.1）の socket。identifier はカーネルが socket ごとに決める。
type n_echo int32

const (
	// 答えが待っている。
	_N_ECHO_RECEIVABLE uint32 = 1
	// 送りが入る。
	_N_ECHO_SENDABLE uint32 = 2
)

// udp_receive が受けた記録：datagram か、送った datagram への誤りの知らせ（ICMP の誤りか、宛先の近隣の番地を解決
// できずに落とした datagram）。
type n_udp_received struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// datagram の元。知らせは送った datagram の宛先。
	From n_net_endpoint
	// datagram の宛先だった住所（multicast と broadcast もありうる）。知らせは送った datagram の元の住所。
	To n_net_ip
	// 着いた adapter。
	Adapter uint32
	// 0 は datagram。知らせはその結果コードの負の値：unreachable、connection_refused、unsupported（宛先が UDP を
	// 持たない）、denied（管理の上の禁止）、timeout（hop の数か組み直しの時間切れ）、protocol（頭の引数の誤り）、
	// too_large（道の MTU が mtu まで下がった）。
	Result int32
	// datagram の長さ（知らせは含めた元の data の長さ）。data の容量より長ければ入った分だけ書いた。
	Length uint64
	// result が too_large の知らせの道の MTU（IP の頭を含む byte）。ほかは 0。
	Mtu uint32
	Reserved1 uint32
}

// n_udp_received の最初の版の大きさ。
const _N_UDP_RECEIVED_FIRST_BYTES = 88

var _ = [1]struct{}{}[unsafe.Sizeof(n_udp_received{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.From)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.To)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Adapter)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Result)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Length)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Mtu)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_received{}.Reserved1)-84]

// TCP の接続の状態（RFC 9293）。
type n_tcp_state uint32

const (
	_N_TCP_STATE_LISTEN n_tcp_state = 0
	_N_TCP_STATE_SYN_SENT n_tcp_state = 1
	_N_TCP_STATE_SYN_RECEIVED n_tcp_state = 2
	_N_TCP_STATE_ESTABLISHED n_tcp_state = 3
	_N_TCP_STATE_FIN_WAIT_1 n_tcp_state = 4
	_N_TCP_STATE_FIN_WAIT_2 n_tcp_state = 5
	_N_TCP_STATE_CLOSE_WAIT n_tcp_state = 6
	_N_TCP_STATE_CLOSING n_tcp_state = 7
	_N_TCP_STATE_LAST_ACK n_tcp_state = 8
	_N_TCP_STATE_TIME_WAIT n_tcp_state = 9
	_N_TCP_STATE_CLOSED n_tcp_state = 10
)

// TCP の接続の今。
type n_tcp_status struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	State n_tcp_state
	// closed：0 は順に閉じた。負の結果コードは終わったわけ。
	Result int32
	// 送る segment の payload の上限。
	Mss uint32
	// 輻輳の窓（byte）。
	Cwnd uint32
	// 相手の受けの窓（byte）。
	SendWindow uint32
	// 同じ segment を R1（3 回）送り直して答えが無い（RFC 9293 の 3.8.3 の (e)）。
	Stalled uint32
	// RFC 6298 の SRTT。
	SrttNs uint64
	// RFC 6298 の RTTVAR。
	RttvarNs uint64
	// 送りの輪にあり、まだ送っていない byte。
	Unsent uint64
	// 送って確かめの来ていない byte。
	InFlight uint64
	// 受けの輪にあり、まだ読まれていない byte。
	Readable uint64
	// 送り直した segment の数。
	Retransmits uint64
}

// n_tcp_status の最初の版の大きさ。
const _N_TCP_STATUS_FIRST_BYTES = 80

var _ = [1]struct{}{}[unsafe.Sizeof(n_tcp_status{})-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.State)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Result)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Mss)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Cwnd)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.SendWindow)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Stalled)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.SrttNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.RttvarNs)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Unsent)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.InFlight)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Readable)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_status{}.Retransmits)-72]

// TCP の選び（tcp_configure）。keep-alive は RFC 9293 の 3.8.4：送ったものが全部確かめられ、何も受けず keepalive_idle の
// ns が過ぎると探りを送る。答えの無い探りは、keepalive_interval が 0 なら接続の RTO（RFC 6298）を倍にしながら、0 で
// なければその ns ごとに送り直す。keepalive_probes が 0 なら give_up が過ぎて二つ以上の探りに答えが無ければ、0 で
// なければその数（2 から）の探りに答えが無ければ timeout で終わる。give_up は RFC 9293 の 3.8.3 の R2：同じ segment を
// 送り直し続けてこの ns が過ぎると timeout で終わる（clock_never は終えない）。send_bytes と receive_bytes は輪の
// 大きさで、0 は変えない。受けの輪は小さくならず、写した受けの輪の大きさは変わらない。listener の選びは受けた接続の
// 初めの値。
type n_tcp_options struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	KeepaliveIdle uint64
	KeepaliveInterval uint64
	GiveUp uint64
	KeepaliveProbes uint32
	KeepaliveOn uint32
	// RFC 9293 の 3.7.4 の Nagle を使わない。
	NoDelay uint32
	Reserved1 uint32
	SendBytes uint64
	ReceiveBytes uint64
}

// n_tcp_options の最初の版の大きさ。
const _N_TCP_OPTIONS_FIRST_BYTES = 64

var _ = [1]struct{}{}[unsafe.Sizeof(n_tcp_options{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.KeepaliveIdle)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.KeepaliveInterval)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.GiveUp)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.KeepaliveProbes)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.KeepaliveOn)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.NoDelay)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.Reserved1)-44]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.SendBytes)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_tcp_options{}.ReceiveBytes)-56]

// keepalive_idle の初めの値（RFC 9293 の MUST-28 の 2 時間）。
const _N_TCP_KEEPALIVE_START_IDLE uint64 = 7200000000000

// give_up の初めの値（RFC 9293 の SHLD-11 の 100 秒）。
const _N_TCP_GIVE_UP_START uint64 = 100000000000

// TCP の送りの旗。
type n_tcp_send_flags uint32

const (
	// まだ続く：小さな segment を出さずに次の送りを待つ。
	_N_TCP_SEND_FLAGS_MORE n_tcp_send_flags = 1 << 0
)

// echo の答え。
type n_echo_reply struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Peer n_net_ip
	Sequence uint16
	HopLimit uint8
	Reserved1 uint8
	Reserved2 uint32
}

// n_echo_reply の最初の版の大きさ。
const _N_ECHO_REPLY_FIRST_BYTES = 40

var _ = [1]struct{}{}[unsafe.Sizeof(n_echo_reply{})-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.Peer)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.Sequence)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.HopLimit)-34]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.Reserved1)-35]
var _ = [1]struct{}{}[unsafe.Offsetof(n_echo_reply{}.Reserved2)-36]

// 写した受けの輪。位置は減らない u64 で、位置 p の byte は address + p % bytes にあり、そこから bytes byte は一続きに
// 読める（写しは 2 * bytes）。consumed から produced の前までが読める。
type n_net_ring struct {
	Address uint64
	Bytes uint64
	Consumed uint64
	Produced uint64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_ring{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ring{}.Bytes)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ring{}.Consumed)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_ring{}.Produced)-24]

// UDP の写した輪の一つの記録（udp_ring_read）。
type n_udp_ring_record struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// datagram の元。知らせは送った datagram の宛先。
	From n_net_endpoint
	// datagram の宛先だった住所。知らせは送った datagram の元の住所。
	To n_net_ip
	// 着いた adapter。
	Adapter uint32
	// data の長さ。
	Length uint32
	// 0 は datagram。負の結果コードは誤りの知らせ（udp_received の result と同じ）。
	Result int32
	// result が too_large の知らせの道の MTU。ほかは 0。
	Mtu uint32
	// data の番地（輪の写しの中）。
	Data uint64
	// 次の記録の位置。
	Next uint64
}

// n_udp_ring_record の最初の版の大きさ。
const _N_UDP_RING_RECORD_FIRST_BYTES = 96

var _ = [1]struct{}{}[unsafe.Sizeof(n_udp_ring_record{})-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.From)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.To)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Adapter)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Length)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Result)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Mtu)-76]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Data)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_udp_ring_record{}.Next)-88]

// net_connect の経過。
type n_net_connect_info struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// つないだ宛先。
	Peer n_net_ip
	// 名前が引いた宛先の数。
	Candidates uint32
	// 試した宛先の数。
	Attempts uint32
	// 名前引きを始めた時（単調時計の ns）。
	LookupStart uint64
	// 名前引きが済んだか、最初の宛先を試した時。
	LookupEnd uint64
	// 最初の宛先を試した時。
	ConnectStart uint64
}

// n_net_connect_info の最初の版の大きさ。
const _N_NET_CONNECT_INFO_FIRST_BYTES = 64

var _ = [1]struct{}{}[unsafe.Sizeof(n_net_connect_info{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.Peer)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.Candidates)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.Attempts)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.LookupStart)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.LookupEnd)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_net_connect_info{}.ConnectStart)-56]

// 範囲。
type n_packages_scope uint32

const (
	// 呼ぶ側の利用者の世代。
	_N_PACKAGES_SCOPE_USER n_packages_scope = 1
	// マシンの世代（変えるのは管理者の級以上）。
	_N_PACKAGES_SCOPE_MACHINE n_packages_scope = 2
)

// 要求の選択。
type n_packages_options uint32

const (
	// 導入：起動の入口を開始メニューに置く。
	_N_PACKAGES_OPTIONS_MENU n_packages_options = 1 << 0
	// 導入：起動の入口をデスクトップに置く。
	_N_PACKAGES_OPTIONS_DESKTOP n_packages_options = 1 << 1
	// 削除：アプリのデータのフォルダーを残す。
	_N_PACKAGES_OPTIONS_KEEP_DATA n_packages_options = 1 << 2
	// 修理：アプリのデータのフォルダーを消して初めの状態に戻す。
	_N_PACKAGES_OPTIONS_RESET_DATA n_packages_options = 1 << 3
)

// 記録の旗（package、installed、generation、file の記録）。entry の記録の flags は起動の入口の旗で、別の意味。
type n_package_marks uint32

const (
	// 呼ぶ側の利用者の範囲（入っている範囲、入れられる範囲、入れられない範囲）。
	_N_PACKAGE_MARKS_USER n_package_marks = 1 << 0
	// マシンの範囲。
	_N_PACKAGE_MARKS_MACHINE n_package_marks = 1 << 1
	// OS の印を持つ。
	_N_PACKAGE_MARKS_OS n_package_marks = 1 << 4
	// 発行者を確かめられない。
	_N_PACKAGE_MARKS_UNVERIFIED n_package_marks = 1 << 5
	// generation：その範囲の今の世代。
	_N_PACKAGE_MARKS_CURRENT n_package_marks = 1 << 6
	// generation：次の起動を待つ世代。
	_N_PACKAGE_MARKS_PENDING n_package_marks = 1 << 7
	// file：添えたパッケージのファイルから中身を入れ替えた。
	_N_PACKAGE_MARKS_REPAIRED n_package_marks = 1 << 8
)

// 答えの種類。
type n_packages_reply_kind uint32

const (
	// 要求の答え。result が結果。
	_N_PACKAGES_REPLY_KIND_DONE n_packages_reply_kind = 1
	// 導入の途中：done と total が書いた byte と書く全部。
	_N_PACKAGES_REPLY_KIND_PROGRESS n_packages_reply_kind = 2
	// 見張り：世代が変わった。記録は無い。
	_N_PACKAGES_REPLY_KIND_CHANGED n_packages_reply_kind = 3
)

// 記録の種類と、文字の欄（first〜fourth）と数の欄の意味。
type n_package_record_kind uint32

const (
	// パッケージ。文字はアプリの身元、表示名、表示する版、フォルダーの名前。number は増えるだけの版の番号、size は
	// ファイルの大きさの合計、hash は宣言の SHA-256。
	_N_PACKAGE_RECORD_KIND_PACKAGE n_package_record_kind = 1
	// 調べたパッケージと同じアプリの身元ですでに入っているパッケージ。欄は package と同じ。
	_N_PACKAGE_RECORD_KIND_INSTALLED n_package_record_kind = 2
	// 起動の入口。文字は表示名と、走らせるもののパッケージの中の相対のパス。
	_N_PACKAGE_RECORD_KIND_ENTRY n_package_record_kind = 3
	// 求める権限。文字は名前（execute は実行できる記憶を新しく作る権利）。
	_N_PACKAGE_RECORD_KIND_PERMISSION n_package_record_kind = 4
	// 重なり。number は package_conflict、文字は重なった名前、相手のアプリの身元、利用者に見せる文。
	_N_PACKAGE_RECORD_KIND_CONFLICT n_package_record_kind = 5
	// ハッシュの合わないファイル。文字はパッケージの中の相対のパス、hash と size は宣言の値。
	_N_PACKAGE_RECORD_KIND_FILE n_package_record_kind = 6
	// 世代。number は範囲の中の世代の番号、hash は世代の文書。
	_N_PACKAGE_RECORD_KIND_GENERATION n_package_record_kind = 7
	// 古い版のファイルを使っているアプリ。number はアプリの番号、文字はファイルのパッケージのアプリの身元と表示名。
	_N_PACKAGE_RECORD_KIND_APP n_package_record_kind = 8
	// 入れられない理由。文字は利用者に見せる文。
	_N_PACKAGE_RECORD_KIND_PROBLEM n_package_record_kind = 9
)

// 重なり（導入すれば断る宣言）。
type n_package_conflict uint32

const (
	// nocturne. で始まるアプリの身元か、ほかの範囲に入っている同じ身元。
	_N_PACKAGE_CONFLICT_IDENTITY n_package_conflict = 1
	// 同じ土台のフォルダーの名前。
	_N_PACKAGE_CONFLICT_FOLDER n_package_conflict = 2
	// 公開するライブラリーの契約の名前と major。
	_N_PACKAGE_CONFLICT_LIBRARY n_package_conflict = 3
	// 呼び出し元の区画の中の実装の、拡張ポイントと鍵。
	_N_PACKAGE_CONFLICT_IMPLEMENTATION n_package_conflict = 4
	// サービスの名前。
	_N_PACKAGE_CONFLICT_SERVICE n_package_conflict = 5
	// 同じ範囲のコマンドの名前。
	_N_PACKAGE_CONFLICT_COMMAND n_package_conflict = 6
	// OS の印を求めた。
	_N_PACKAGE_CONFLICT_OS n_package_conflict = 7
	// システムのケイパビリティを求めた。
	_N_PACKAGE_CONFLICT_CAPABILITY n_package_conflict = 8
)

// 答えの頭。
type n_packages_answer_info struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 0 か負の結果コード。失敗の答えも理由の記録（conflict、file、problem）を持ちうる。導入の結果が restart なら、世代は
	// 入り、次の起動で効く。
	Result int64
	Kind n_packages_reply_kind
	ReservedPad uint32
	Done uint64
	Total uint64
	// 記録の数。
	Count uint64
}

// n_packages_answer_info の最初の版の大きさ。
const _N_PACKAGES_ANSWER_INFO_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_packages_answer_info{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Result)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Kind)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.ReservedPad)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Done)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Total)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_packages_answer_info{}.Count)-40]

// 答えの一つの記録。文字は無ければ空。
type n_package_record struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Kind n_package_record_kind
	// package_marks（entry の記録は起動の入口の旗）。
	Flags uint32
	Number uint64
	Size uint64
	// SHA-256。
	Hash [32]uint8
	First unsafe.Pointer
	FirstBytes uint64
	Second unsafe.Pointer
	SecondBytes uint64
	Third unsafe.Pointer
	ThirdBytes uint64
	Fourth unsafe.Pointer
	FourthBytes uint64
}

// SetFirst は first に v を置く。s は v より長く生きない。
func (s *n_package_record) SetFirst(v string) {
	s.First = unsafe.Pointer(unsafe.StringData(v))
	s.FirstBytes = uint64(len(v))
}

// FirstString は first を写した文字列。
func (s *n_package_record) FirstString() string {
	return string(unsafe.Slice((*byte)(s.First), s.FirstBytes))
}

// SetSecond は second に v を置く。s は v より長く生きない。
func (s *n_package_record) SetSecond(v string) {
	s.Second = unsafe.Pointer(unsafe.StringData(v))
	s.SecondBytes = uint64(len(v))
}

// SecondString は second を写した文字列。
func (s *n_package_record) SecondString() string {
	return string(unsafe.Slice((*byte)(s.Second), s.SecondBytes))
}

// SetThird は third に v を置く。s は v より長く生きない。
func (s *n_package_record) SetThird(v string) {
	s.Third = unsafe.Pointer(unsafe.StringData(v))
	s.ThirdBytes = uint64(len(v))
}

// ThirdString は third を写した文字列。
func (s *n_package_record) ThirdString() string {
	return string(unsafe.Slice((*byte)(s.Third), s.ThirdBytes))
}

// SetFourth は fourth に v を置く。s は v より長く生きない。
func (s *n_package_record) SetFourth(v string) {
	s.Fourth = unsafe.Pointer(unsafe.StringData(v))
	s.FourthBytes = uint64(len(v))
}

// FourthString は fourth を写した文字列。
func (s *n_package_record) FourthString() string {
	return string(unsafe.Slice((*byte)(s.Fourth), s.FourthBytes))
}

// n_package_record の最初の版の大きさ。
const _N_PACKAGE_RECORD_FIRST_BYTES = 128

var _ = [1]struct{}{}[unsafe.Sizeof(n_package_record{})-128]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Kind)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Number)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Size)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Hash)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.First)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Second)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Third)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_package_record{}.Fourth)-112]

// サービスの答えの一通。
//
// packages_answer_release が解放する。0 は無い。
type n_packages_answer uintptr

// 何通も答える要求（導入と見張り）。チャネル（packages_call_channel）を receivable と closed で待ち、packages_call_take で
// 一通ずつ取るので、待つ間も窓は応答する。閉じると終わっていない導入は取り消される。
//
// packages_call_close が解放する。0 は無い。
type n_packages_call uintptr

// 計測を分ける段。work の単位は段ごとに、訪ねた（試みた）node と box、候補の画素、入力の byte で、出来上がった出力の数
// ではない。
type n_parallel_stage uint32

const (
	_N_PARALLEL_STAGE_GENERIC n_parallel_stage = 0
	_N_PARALLEL_STAGE_STYLE n_parallel_stage = 1
	_N_PARALLEL_STAGE_INTRINSIC n_parallel_stage = 2
	_N_PARALLEL_STAGE_LAYOUT n_parallel_stage = 3
	_N_PARALLEL_STAGE_RASTER n_parallel_stage = 4
	_N_PARALLEL_STAGE_IMAGE_DECODE n_parallel_stage = 5
	_N_PARALLEL_STAGE_IMAGE_CONVERT n_parallel_stage = 6
	_N_PARALLEL_STAGE_IMAGE_SCALE n_parallel_stage = 7
	_N_PARALLEL_STAGE_CSS_PARSE n_parallel_stage = 8
)

// 段の計測の累積。worker の時間は含みの経過時間で、CPU の時間ではない。sampled_cpus と sampled_helper_cpus は標本で見た
// 走りの CPU の数（全体と助け手）で、移る仕事は標本に出ない CPU も使いうる。
type n_parallel_stats struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Batches uint64
	Items uint64
	HelperItems uint64
	Work uint64
	HelperWork uint64
	WallMs uint64
	WorkerMs uint64
	HelperMs uint64
	SampledCpus uint64
	SampledHelperCpus uint64
}

// n_parallel_stats の最初の版の大きさ。
const _N_PARALLEL_STATS_FIRST_BYTES = 88

var _ = [1]struct{}{}[unsafe.Sizeof(n_parallel_stats{})-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.Batches)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.Items)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.HelperItems)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.Work)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.HelperWork)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.WallMs)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.WorkerMs)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.HelperMs)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.SampledCpus)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_parallel_stats{}.SampledHelperCpus)-80]

// 台帳の行の旗。
type n_program_flags uint32

const (
	// 開始メニューに出す。
	_N_PROGRAM_FLAGS_MENU n_program_flags = 1 << 0
	// デスクトップにアイコンを出す。
	_N_PROGRAM_FLAGS_DESKTOP n_program_flags = 1 << 1
	// 入力方式のエンジン（設定の「入力方式」の一覧に出る）。
	_N_PROGRAM_FLAGS_INPUT_METHOD n_program_flags = 1 << 2
	// OS の印のパッケージの入口：利用者は消せない。
	_N_PROGRAM_FLAGS_OS n_program_flags = 1 << 3
	// 呼ぶ側の利用者の世代のパッケージの入口（無ければマシンの世代）。
	_N_PROGRAM_FLAGS_USER n_program_flags = 1 << 4
)

// 台帳の一つのプログラム。
type n_program struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 台帳の番号：このプロセスの間、同じアプリの身元と入口に同じ値。入口を持たない登録されたプログラム（サービスと
	// ヘルパー）は 0 で、名前はファイルの名前。
	Id uint32
	Flags n_program_flags
	// 今の言語の表示名。
	Name unsafe.Pointer
	NameBytes uint64
	// 起動の入口の走らせるものの、ビューの中のパス。
	Path unsafe.Pointer
	PathBytes uint64
	// 起動の入口のアイコンのファイルの、ビューの中のパス。無ければ空。
	Icon unsafe.Pointer
	IconBytes uint64
	// アプリの身元。
	Identity unsafe.Pointer
	IdentityBytes uint64
	// 宣言がパスの後ろに渡す引数を、それぞれ 0 の byte で終えて並べたもの。
	Arguments unsafe.Pointer
	ArgumentsCount uint64
	ArgumentCount uint32
	ReservedTail uint32
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *n_program) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *n_program) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetPath は path に v を置く。s は v より長く生きない。
func (s *n_program) SetPath(v string) {
	s.Path = unsafe.Pointer(unsafe.StringData(v))
	s.PathBytes = uint64(len(v))
}

// PathString は path を写した文字列。
func (s *n_program) PathString() string {
	return string(unsafe.Slice((*byte)(s.Path), s.PathBytes))
}

// SetIcon は icon に v を置く。s は v より長く生きない。
func (s *n_program) SetIcon(v string) {
	s.Icon = unsafe.Pointer(unsafe.StringData(v))
	s.IconBytes = uint64(len(v))
}

// IconString は icon を写した文字列。
func (s *n_program) IconString() string {
	return string(unsafe.Slice((*byte)(s.Icon), s.IconBytes))
}

// SetIdentity は identity に v を置く。s は v より長く生きない。
func (s *n_program) SetIdentity(v string) {
	s.Identity = unsafe.Pointer(unsafe.StringData(v))
	s.IdentityBytes = uint64(len(v))
}

// IdentityString は identity を写した文字列。
func (s *n_program) IdentityString() string {
	return string(unsafe.Slice((*byte)(s.Identity), s.IdentityBytes))
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *n_program) SetArguments(v []uint8) {
	s.Arguments = unsafe.Pointer(unsafe.SliceData(v))
	s.ArgumentsCount = uint64(len(v))
}

// ArgumentsSlice は arguments の指すメモリ（写さない）。
func (s *n_program) ArgumentsSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Arguments), s.ArgumentsCount)
}

// n_program の最初の版の大きさ。
const _N_PROGRAM_FIRST_BYTES = 104

var _ = [1]struct{}{}[unsafe.Sizeof(n_program{})-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Flags)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Name)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Path)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Icon)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Identity)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.Arguments)-80]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.ArgumentCount)-96]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program{}.ReservedTail)-100]

// 文書の種類の組：種類（小文字の拡張子で点なし。"*" はどの種類も）と、それを開けるプログラム。
type n_program_claim struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id uint32
	// その種類を呼ぶ側の利用者が今開くプログラムの番号。
	Current uint32
	Type unsafe.Pointer
	TypeBytes uint64
}

// SetType は type に v を置く。s は v より長く生きない。
func (s *n_program_claim) SetType(v string) {
	s.Type = unsafe.Pointer(unsafe.StringData(v))
	s.TypeBytes = uint64(len(v))
}

// TypeString は type を写した文字列。
func (s *n_program_claim) TypeString() string {
	return string(unsafe.Slice((*byte)(s.Type), s.TypeBytes))
}

// n_program_claim の最初の版の大きさ。
const _N_PROGRAM_CLAIM_FIRST_BYTES = 32

var _ = [1]struct{}{}[unsafe.Sizeof(n_program_claim{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_claim{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_claim{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_claim{}.Current)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_claim{}.Type)-16]

// パッケージが宣言するコマンド。
type n_program_command struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Name unsafe.Pointer
	NameBytes uint64
	// 起動するビューの中の完全なパス。
	Path unsafe.Pointer
	PathBytes uint64
	// 宣言がパスの後ろに渡す引数を、それぞれ 0 の byte で終えて並べたもの。
	Arguments unsafe.Pointer
	ArgumentsCount uint64
	ArgumentCount uint32
	ReservedTail uint32
}

// SetName は name に v を置く。s は v より長く生きない。
func (s *n_program_command) SetName(v string) {
	s.Name = unsafe.Pointer(unsafe.StringData(v))
	s.NameBytes = uint64(len(v))
}

// NameString は name を写した文字列。
func (s *n_program_command) NameString() string {
	return string(unsafe.Slice((*byte)(s.Name), s.NameBytes))
}

// SetPath は path に v を置く。s は v より長く生きない。
func (s *n_program_command) SetPath(v string) {
	s.Path = unsafe.Pointer(unsafe.StringData(v))
	s.PathBytes = uint64(len(v))
}

// PathString は path を写した文字列。
func (s *n_program_command) PathString() string {
	return string(unsafe.Slice((*byte)(s.Path), s.PathBytes))
}

// SetArguments は arguments に v を置く。s は v より長く生きない。
func (s *n_program_command) SetArguments(v []uint8) {
	s.Arguments = unsafe.Pointer(unsafe.SliceData(v))
	s.ArgumentsCount = uint64(len(v))
}

// ArgumentsSlice は arguments の指すメモリ（写さない）。
func (s *n_program_command) ArgumentsSlice() []uint8 {
	return unsafe.Slice((*uint8)(s.Arguments), s.ArgumentsCount)
}

// n_program_command の最初の版の大きさ。
const _N_PROGRAM_COMMAND_FIRST_BYTES = 64

var _ = [1]struct{}{}[unsafe.Sizeof(n_program_command{})-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.Path)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.Arguments)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.ArgumentCount)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_program_command{}.ReservedTail)-60]

// 文書を選ぶ窓の種類。
type n_document_ask_kind uint32

const (
	// ある文書を一つ選ぶ。
	_N_DOCUMENT_ASK_KIND_OPEN n_document_ask_kind = 1
	// ある文書か新しい名前を一つ選ぶ。上書きは窓が確かめる。
	_N_DOCUMENT_ASK_KIND_SAVE n_document_ask_kind = 2
	// ある文書を一つ以上選ぶ。
	_N_DOCUMENT_ASK_KIND_OPEN_MANY n_document_ask_kind = 3
	// あるフォルダーを一つ選ぶ。
	_N_DOCUMENT_ASK_KIND_FOLDER n_document_ask_kind = 4
)

// プログラムの一覧のスナップショット。
//
// program_list_release が解放する。0 は無い。
type n_program_list uintptr

// 文書の種類の組のスナップショット。
//
// program_claim_list_release が解放する。0 は無い。
type n_program_claim_list uintptr

// コマンドのスナップショット。
//
// program_command_list_release が解放する。0 は無い。
type n_program_command_list uintptr

// 文書を選ぶ窓で利用者が選んだ完全なパス。
//
// document_choice_release が解放する。0 は無い。
type n_document_choice uintptr

// セッションの知らせの種類。
type n_service_session_kind uint32

const (
	// セッションが始まった。
	_N_SERVICE_SESSION_KIND_BEGIN n_service_session_kind = 2
	// セッションが終わった。
	_N_SERVICE_SESSION_KIND_END n_service_session_kind = 3
)

// サービスの実例の状態。
type n_service_state uint32

const (
	// 動いていない。要求が来れば起こす。
	_N_SERVICE_STATE_STOPPED n_service_state = 0
	// 依存の準備を待っている。
	_N_SERVICE_STATE_WAITING n_service_state = 1
	// 起こした。準備の知らせを待っている。
	_N_SERVICE_STATE_STARTING n_service_state = 2
	// 準備の知らせを受けた。
	_N_SERVICE_STATE_RUNNING n_service_state = 3
	// 落ちた。宣言の間隔の後に起こし直す。
	_N_SERVICE_STATE_BACKOFF n_service_state = 4
	// 起こし直しを諦めた。restart の依頼を待つ。
	_N_SERVICE_STATE_FAILED n_service_state = 5
	// プログラムがこの媒体に無い（宣言で許されている）。
	_N_SERVICE_STATE_ABSENT n_service_state = 6
)

// 管理者への操作（管理者の級以上）。
type n_service_control uint32

const (
	_N_SERVICE_CONTROL_RESTART n_service_control = 3
	_N_SERVICE_CONTROL_STOP n_service_control = 4
)

// サービスの実例の今。装置の実装の実例は name と program が実装のイメージの名、argument が装置の id の 16 進数。
// OS の印の無いパッケージのサービスはセッションごとの実例で、argument はセッションの番号の 10 進数。
type n_service_status struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Name [64]byte
	Argument [16]byte
	Program [64]byte
	// 起こす級（0 は利用者、1 は管理者、2 はシステム）。
	IdentityClass uint32
	State n_service_state
	// 今の健康な期間に起こし直した回数。
	Restarts uint32
	RestartsAllowed uint32
	// 動いているアプリの番号。無ければ 0。
	App uint64
	// 最後に起こせなかったか諦めたわけ（負の結果コード）。起こせたら 0。
	Failure int64
	// その状態に入った単調時計の ns。
	StateSince uint64
}

// n_service_status の最初の版の大きさ。
const _N_SERVICE_STATUS_FIRST_BYTES = 192

var _ = [1]struct{}{}[unsafe.Sizeof(n_service_status{})-192]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Name)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Argument)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Program)-88]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.IdentityClass)-152]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.State)-156]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Restarts)-160]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.RestartsAllowed)-164]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.App)-168]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.Failure)-176]
var _ = [1]struct{}{}[unsafe.Offsetof(n_service_status{}.StateSince)-184]

// 機械の電源の変更。
type n_machine_power_op uint32

const (
	_N_MACHINE_POWER_OP_POWER_OFF n_machine_power_op = 1
	_N_MACHINE_POWER_OP_REBOOT n_machine_power_op = 2
	_N_MACHINE_POWER_OP_SLEEP n_machine_power_op = 4
	_N_MACHINE_POWER_OP_HIBERNATE n_machine_power_op = 5
)

// 画面の絵の大きさ（画素）。
type n_screen_size struct {
	Width uint32
	Height uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_screen_size{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_screen_size{}.Height)-4]

// サービスの実例の一覧のスナップショット。
//
// service_list_release が解放する。0 は無い。
type n_service_list uintptr

// 画面の部分の絵（0xAARRGGBB の画素、行の間は width 画素）。
//
// screen_picture_release が解放する。0 は無い。
type n_screen_picture uintptr

// 見張りの宛先の「全部」（setting_watch の domain と key）。領域 program と同じ数なので、domain に渡すと全部の領域になる。
const _N_SETTING_ANY uint32 = 4294967295

// 値の byte の数の上限。
const _N_SETTING_VALUE_MAX uint32 = 65536

// 鍵の名の byte の数の上限（終わりの 0 を含む）。名は ASCII の小文字、数字、'.'、'-'。
const _N_SETTING_NAME_MAX uint32 = 48

// 選べる値の一覧（choices）の長さの上限。
const _N_SETTING_CHOICES_MAX uint32 = 16

// 領域 time の鍵：利用者の時間帯の tz の名（string、利用者ごと）。空は自動（機械の地方時）。読むのは time_zone_user。
const _N_SETTING_TIME_ZONE uint32 = 0

// 領域 network の鍵：網とプログラムがこの機械を指す名前（string、RFC 1123 2.1 のホスト名のラベル）。読むのは machine_name。
const _N_SETTING_MACHINE_NAME uint32 = 5

// 設定の領域。program はアプリの鍵の領域で、適用の相手が無い。
type n_setting_domain uint32

const (
	// 起動より前に要る値（開発用のカーネルだけが宣言する）。
	_N_SETTING_DOMAIN_BOOT n_setting_domain = 0
	_N_SETTING_DOMAIN_AUDIO n_setting_domain = 1
	_N_SETTING_DOMAIN_DISPLAY n_setting_domain = 2
	_N_SETTING_DOMAIN_WINDOW n_setting_domain = 3
	_N_SETTING_DOMAIN_INPUT n_setting_domain = 4
	_N_SETTING_DOMAIN_POWER n_setting_domain = 5
	_N_SETTING_DOMAIN_NETWORK n_setting_domain = 6
	_N_SETTING_DOMAIN_TIME n_setting_domain = 7
	_N_SETTING_DOMAIN_LANGUAGE n_setting_domain = 8
	_N_SETTING_DOMAIN_PACKAGES n_setting_domain = 9
	// 呼ぶ側のプログラムの鍵。
	_N_SETTING_DOMAIN_PROGRAM n_setting_domain = 4294967295
)

// 値の形。
type n_setting_type uint32

const (
	// i32 の 0 か 1。
	_N_SETTING_TYPE_BOOL n_setting_type = 0
	// i32。範囲は宣言の min と max。
	_N_SETTING_TYPE_INT n_setting_type = 1
	// 網の相手の住所とポート（net の型と同じ並び）。
	_N_SETTING_TYPE_ENDPOINT n_setting_type = 2
	// setting_monitor_mode。
	_N_SETTING_TYPE_MONITOR_MODE n_setting_type = 3
	// setting_monitor_place。
	_N_SETTING_TYPE_MONITOR_PLACE n_setting_type = 4
	// u64 の装置の番号（setting_device）。0 は無し。
	_N_SETTING_TYPE_DEVICE n_setting_type = 5
	// 入力の装置ごとの記録の並び（カーネルの鍵だけ。値は自分の長さを持つ記録）。
	_N_SETTING_TYPE_INPUT_DEVICE n_setting_type = 6
	// i32 の選択肢の番号。
	_N_SETTING_TYPE_ENUM n_setting_type = 16
	// UTF-8（終わりの 0 なし）。最長の byte の数は宣言の max。
	_N_SETTING_TYPE_STRING n_setting_type = 17
	// 網の adapter の固定の住所（住所、router、接頭辞の bit。網のサービスの鍵だけ）。
	_N_SETTING_TYPE_NET_FIXED n_setting_type = 18
	// setting_auto_int。
	_N_SETTING_TYPE_AUTO_INT n_setting_type = 19
)

// 値の持ち方。
type n_setting_scope uint32

const (
	// 機械に一つ。変えるのは管理者の級以上。
	_N_SETTING_SCOPE_MACHINE n_setting_scope = 0
	// 利用者ごと。変えるのは本人。
	_N_SETTING_SCOPE_USER n_setting_scope = 1
	// 装置ごと（setting_id の device）。変えるのは管理者の級以上。
	_N_SETTING_SCOPE_DEVICE n_setting_scope = 2
	// 利用者ごと、プログラムごと。読み書きするのはそのプログラムだけ。
	_N_SETTING_SCOPE_PROGRAM n_setting_scope = 3
	// 利用者ごと、装置ごと。変えるのは本人。
	_N_SETTING_SCOPE_USER_DEVICE n_setting_scope = 4
)

// 適用の仕方。
type n_setting_apply uint32

const (
	// 持ち主へ渡し、その場で効く。
	_N_SETTING_APPLY_NOW n_setting_apply = 0
	// 期限つきの試し（setting_try）を経て確定する。
	_N_SETTING_APPLY_TRIAL n_setting_apply = 1
	// 持ち主へ渡し、次の起動から効く。
	_N_SETTING_APPLY_RESTART n_setting_apply = 2
	// 適用の相手が無い。保存と見張りだけ。
	_N_SETTING_APPLY_NONE n_setting_apply = 3
)

// 宣言の旗。
type n_setting_decl_flags uint32

const (
	// 値を窓に出さない（鍵の文字など）。
	_N_SETTING_DECL_FLAGS_SECRET n_setting_decl_flags = 1 << 0
	// この機械では効かない（持ち主の申告）。窓は出さず、settings は変更を断る。
	_N_SETTING_DECL_FLAGS_UNAVAILABLE n_setting_decl_flags = 1 << 2
	// setting_list の答えだけ：呼ぶ側はこの鍵を書けない（級が足りない）。
	_N_SETTING_DECL_FLAGS_READ_ONLY n_setting_decl_flags = 1 << 3
)

// string の値の形。settings が変更の値を確かめる。
type n_setting_form uint32

const (
	// 長さだけを確かめる。
	_N_SETTING_FORM_ANY n_setting_form = 0
	// ホスト名のラベル（RFC 1123 2.1、RFC 1035 2.3.4）。
	_N_SETTING_FORM_HOST_LABEL n_setting_form = 1
	// 時間帯の表にある tz の名（time_zone_find）か、空。
	_N_SETTING_FORM_TIME_ZONE n_setting_form = 2
)

// int（と auto_int の value）の数が数えるもの。設定の窓は単位で数を書き、選ぶ部品を決める。
type n_setting_unit uint32

const (
	// 段の番号：min が一番弱い段、max が一番強い段。
	_N_SETTING_UNIT_LEVEL n_setting_unit = 0
	_N_SETTING_UNIT_MILLISECONDS n_setting_unit = 1
	_N_SETTING_UNIT_MINUTES n_setting_unit = 2
	_N_SETTING_UNIT_PERCENT n_setting_unit = 3
	// TCP と UDP のポートの番号。
	_N_SETTING_UNIT_PORT n_setting_unit = 4
	// 数えるものの個数。
	_N_SETTING_UNIT_ITEMS n_setting_unit = 5
)

// 変更が通らなかった理由。
type n_setting_reason uint32

const (
	_N_SETTING_REASON_OK n_setting_reason = 0
	// 宣言が無い。
	_N_SETTING_REASON_UNKNOWN_KEY n_setting_reason = 1
	// 値の長さが型に合わない。
	_N_SETTING_REASON_WRONG_TYPE n_setting_reason = 2
	// 範囲の外、選択肢の外、長すぎる。
	_N_SETTING_REASON_OUT_OF_RANGE n_setting_reason = 3
	// 級か本人の条件を満たさない。
	_N_SETTING_REASON_NOT_ALLOWED n_setting_reason = 4
	// 持ち主が値を受け付けなかった。
	_N_SETTING_REASON_APPLY_REFUSED n_setting_reason = 5
	// 持ち主がいない、または期限までに答えない。
	_N_SETTING_REASON_APPLY_GONE n_setting_reason = 6
	// 保存に失敗し、適用を戻した。
	_N_SETTING_REASON_SAVE_FAILED n_setting_reason = 7
	// 試しの中でない（期限で戻った後を含む）。
	_N_SETTING_REASON_NO_TRIAL n_setting_reason = 8
	// 試しの要る鍵に setting_set が来た。
	_N_SETTING_REASON_NEEDS_TRIAL n_setting_reason = 9
	// 同じ鍵の適用の答えを待っている。
	_N_SETTING_REASON_BUSY n_setting_reason = 10
	// 宣言の型、範囲、既定、名前が正しくない。
	_N_SETTING_REASON_BAD_DECLARATION n_setting_reason = 11
	// setting_set_if の条件：今の値が読んだ値と違う。
	_N_SETTING_REASON_NOT_THE_SAME n_setting_reason = 12
	// 文字が宣言の形（setting_form）に合わない。
	_N_SETTING_REASON_BAD_FORM n_setting_reason = 13
	// この機械では効かない鍵。
	_N_SETTING_REASON_UNSUPPORTED n_setting_reason = 14
)

// 見張りに届いた変化。
type n_setting_change uint32

const (
	// 新しい値が効いた（保存済み）。
	_N_SETTING_CHANGE_CHANGED n_setting_change = 0
	// 試しか引く途中の値が効いた（未保存）。
	_N_SETTING_CHANGE_ON_TRIAL n_setting_change = 1
	// 試しが終わり前の値へ戻った。
	_N_SETTING_CHANGE_REVERTED n_setting_change = 2
	// 宣言（範囲、選べる値、この機械で効くか）が変わった。id の device、program、user は 0。
	_N_SETTING_CHANGE_REDECLARED n_setting_change = 3
)

// カーネルの鍵の宣言の旗（setting_describe）。
type n_setting_desc_flags uint32

const (
	// setting_effective は一つの値の大きさの倍数の一覧を返す。
	_N_SETTING_DESC_FLAGS_LIST n_setting_desc_flags = 1 << 0
	// 適用は次の起動から効く。
	_N_SETTING_DESC_FLAGS_AT_START n_setting_desc_flags = 1 << 1
	// 一つの値の大きさが無い：値は自分の長さを持つ記録。
	_N_SETTING_DESC_FLAGS_RECORDS n_setting_desc_flags = 1 << 2
	// この機械では効かない。
	_N_SETTING_DESC_FLAGS_UNAVAILABLE n_setting_desc_flags = 1 << 3
)

// 値の宛先。program と user が 0 なら呼ぶ側のもの。program は呼ぶ側の身元の外を指せない。
type n_setting_id struct {
	Domain n_setting_domain
	Key uint32
	// device と user_device の scope の装置（setting_device）。ほかは 0。
	Device uint64
	Program uint64
	User uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_id{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_id{}.Key)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_id{}.Device)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_id{}.Program)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_id{}.User)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_id{}.Reserved)-28]

// 持ち主が決めるか、選んだ数か（auto_int の値）。automatic が 1 なら持ち主が機械の事実から決め（value は 0）、0 なら value。
type n_setting_auto_int struct {
	Value int32
	Automatic uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_auto_int{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_auto_int{}.Automatic)-4]

// モニターごとの選択（monitor_mode の値。装置はモニターの番号）。全部 0 は選択なし。width 0 はモードの選択なし、bpc 0 は
// 出せる一番深いもの。transfer は伝達の関数（sRGB が SDR、PQ と HLG が HDR）。vrr_off が 1 ならモニターが VRR を言っても
// 使わない。sdr_white は HDR の時の SDR の白の cd/m² で、0 は BT.2100 の HDR Reference White。
type n_setting_monitor_mode struct {
	Width uint32
	Height uint32
	RefreshMhz uint32
	Bpc uint32
	Transfer uint32
	VrrOff uint32
	SdrWhite uint32
	Reserved uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_monitor_mode{})-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.Height)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.RefreshMhz)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.Bpc)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.Transfer)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.VrrOff)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.SdrWhite)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_mode{}.Reserved)-28]

// モニターごとの配置（monitor_place の値）。placed 0 は自動（ほかの画面の右）。x、y はほかの画面と同じ座標で、負でもよい。
type n_setting_monitor_place struct {
	X int32
	Y int32
	Placed uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_monitor_place{})-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_place{}.Y)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_monitor_place{}.Placed)-8]

// 網の adapter の固定の住所（net_fixed の値。装置は adapter の MAC の setting_device）。ip の family が any なら固定せず、
// IPv4 は DHCP、IPv6 はルーターの案内と DHCPv6 に従う。gateway の family が any なら router なし。prefix は接頭辞の bit の数。
type n_setting_net_fixed struct {
	Ip n_net_ip
	Gateway n_net_ip
	Prefix uint8
	Reserved [7]uint8
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_net_fixed{})-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_net_fixed{}.Gateway)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_net_fixed{}.Prefix)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_net_fixed{}.Reserved)-49]

// 鍵の宣言。アプリの鍵（領域 program）は人に見せる文（label、about、options）を持ち、システムの鍵は空にする（設定の窓が
// 鍵の名で文を引く）。保存された値は鍵の名で結ばれるので、版の間で番号を変えても値は残り、名を変えると前の値は届かない。
type n_setting_decl struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Domain n_setting_domain
	Key uint32
	Type n_setting_type
	Scope n_setting_scope
	Apply n_setting_apply
	Flags n_setting_decl_flags
	// string の値の形。ほかの型は any。
	Form n_setting_form
	// int と auto_int の値の意味。
	Unit n_setting_unit
	// int・auto_int：範囲。string：max が最長の byte の数。enum：max が選択肢の数 − 1。bool：0 と 1。
	Min int64
	Max int64
	// bool・int・enum の既定。
	Fallback int64
	// 選べる値：choice_count が 0 なら min から step ごと（step の 0 は 1 と同じ）、ほかは choices の前の choice_count 個
	// （昇順、範囲の中）。enum の choices は今選べる選択肢の番号で、0 個なら全部。
	Step int32
	ChoiceCount uint32
	Choices [16]int32
	// string の既定。
	FallbackText [128]byte
	Name [48]byte
	Label [64]byte
	About [160]byte
	// enum の選択肢の名を max + 1 個、0 の byte で区切って並べる。
	Options [256]uint8
}

// n_setting_decl の最初の版の大きさ。
const _N_SETTING_DECL_FIRST_BYTES = 792

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_decl{})-792]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Domain)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Key)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Type)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Scope)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Apply)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Flags)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Form)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Unit)-36]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Min)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Max)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Fallback)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Step)-64]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.ChoiceCount)-68]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Choices)-72]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.FallbackText)-136]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Name)-264]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Label)-312]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.About)-376]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_decl{}.Options)-536]

// カーネルに持ち主のある鍵の宣言（setting_describe）。人に見せる文はカーネルに無く、設定の窓が name で引く。
type n_setting_desc struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Domain n_setting_domain
	Key uint32
	Type n_setting_type
	// 一つの値の byte の数。records は 0。
	Size uint32
	// 今の事実。
	Flags n_setting_desc_flags
	Scope n_setting_scope
	// bool、int、enum の範囲。enum は 0 から選択肢の数 − 1。
	Low int64
	High int64
	// bool、int、enum の既定：持ち主が最初の適用の前に従っていた値。at_start の鍵では今回の起動が読んだ値。
	Fallback int64
	// サービス settings の宣言の名（setting_decl の name）。
	Name [48]byte
	Unit n_setting_unit
	Step int32
	ChoiceCount uint32
	Choices [16]int32
	ReservedTail uint32
}

// n_setting_desc の最初の版の大きさ。
const _N_SETTING_DESC_FIRST_BYTES = 184

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_desc{})-184]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Domain)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Key)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Type)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Size)-20]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Flags)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Scope)-28]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Low)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.High)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Fallback)-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Name)-56]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Unit)-104]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Step)-108]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.ChoiceCount)-112]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.Choices)-116]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_desc{}.ReservedTail)-180]

// 見張りに届いた一通。
type n_setting_changed struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id n_setting_id
	What n_setting_change
	// on_trial：試しの期限までのミリ秒（引く途中は 0）。
	RemainingMs uint32
}

// n_setting_changed の最初の版の大きさ。
const _N_SETTING_CHANGED_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_changed{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_changed{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_changed{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_changed{}.What)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_changed{}.RemainingMs)-44]

// 持ち主への適用の依頼（setting_owner_take）。答えは serial で setting_owner_answer へ。
type n_setting_owner_request struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Id n_setting_id
	Serial uint32
	ReservedTail uint32
}

// n_setting_owner_request の最初の版の大きさ。
const _N_SETTING_OWNER_REQUEST_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_setting_owner_request{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_owner_request{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_owner_request{}.Id)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_owner_request{}.Serial)-40]
var _ = [1]struct{}{}[unsafe.Offsetof(n_setting_owner_request{}.ReservedTail)-44]

// 設定の見張り：見張る値が変わるたびに、チャネル（setting_watch_channel）に setting_changed が一通ずつ届く。
//
// setting_watch_close が解放する。0 は無い。
type n_setting_watch uintptr

// 効果音と WAV の読み手の率（Hz）。
const _N_SOUND_RATE uint32 = 48000

// 流れが混ぜる前に持てる frame の数（sound_rate で約 170 ms）。
const _N_SOUND_QUEUE uint32 = 8192

// 左右一組の標本（audio_sample の s16 の 2 channel の frame）。
type n_sound_frame struct {
	Left int16
	Right int16
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_sound_frame{})-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_sound_frame{}.Right)-2]

// 効果音の波の形。
type n_sound_wave uint32

const (
	_N_SOUND_WAVE_SINE n_sound_wave = 0
	_N_SOUND_WAVE_SQUARE n_sound_wave = 1
	_N_SOUND_WAVE_TRIANGLE n_sound_wave = 2
	_N_SOUND_WAVE_SAW n_sound_wave = 3
	// 周期ごとに新しい高さを取る雑音。音の高さが雑音の色になる。
	_N_SOUND_WAVE_NOISE n_sound_wave = 4
)

// WAV の文書の読み手。整数の PCM（8、16、24、32 bit）と 32 bit の浮動小数点の、どの channel の数（1 なら左右に同じ音、
// 3 以上なら初めの二つ）とどの率（sound_rate へ変える）も読む。
//
// wav_close が解放する。0 は無い。
type n_wav uintptr

// WAV の文書の形式。
type n_wav_format struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	// 文書の率（Hz）。
	Rate uint32
	// 文書の frame の数。
	Frames uint32
	Channels uint32
	// 標本の bit の数。
	Bits uint32
}

// n_wav_format の最初の版の大きさ。
const _N_WAV_FORMAT_FIRST_BYTES = 24

var _ = [1]struct{}{}[unsafe.Sizeof(n_wav_format{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_wav_format{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_wav_format{}.Rate)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_wav_format{}.Frames)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_wav_format{}.Channels)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_wav_format{}.Bits)-20]

// コンソール（窓の管理が無い機械のキー）。メッセージはキーの押下の記録で、console_receive が字にする。
type n_console int32

const (
	_N_CONSOLE_RECEIVABLE uint32 = 1
	_N_CONSOLE_CLOSED uint32 = 4
)

// 端末の升の格子。
type n_terminal_grid struct {
	Columns uint32
	Rows uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_terminal_grid{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_terminal_grid{}.Rows)-4]

// キーの修飾（窓の事象と同じ bit）。
type n_key_modifier uint32

const (
	_N_KEY_MODIFIER_SHIFT n_key_modifier = 1 << 0
	_N_KEY_MODIFIER_CTRL n_key_modifier = 1 << 1
	_N_KEY_MODIFIER_ALT n_key_modifier = 1 << 2
	_N_KEY_MODIFIER_SUPER n_key_modifier = 1 << 3
	// Caps Lock が入っている。
	_N_KEY_MODIFIER_CAPS n_key_modifier = 1 << 4
	_N_KEY_MODIFIER_RIGHT_ALT n_key_modifier = 1 << 5
	// Num Lock が入っている。
	_N_KEY_MODIFIER_NUM n_key_modifier = 1 << 6
	// Scroll Lock が入っている。
	_N_KEY_MODIFIER_SCROLL n_key_modifier = 1 << 7
)

// line_read の選び。
type n_line_options uint32

const (
	// 字ごとに '*' を見せ、行を履歴に入れない。
	_N_LINE_OPTIONS_SECRET n_line_options = 1 << 0
)

// 字に訳したキー（key_translate の答え）。
type n_key_text struct {
	// 字の符号位置か、窓の事象のキーの値。
	Key uint32
	// アプリが読む修飾（shift、ctrl、alt、super）。AltGr の字を出した時は alt を落とす。
	Modifiers n_key_modifier
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_key_text{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_key_text{}.Modifiers)-4]

// スレッドの今。
type n_thread_status uint32

const (
	_N_THREAD_STATUS_RUNNABLE n_thread_status = 0
	// 眠り、待ち、止める呼び出しの中。
	_N_THREAD_STATUS_WAITING n_thread_status = 1
	_N_THREAD_STATUS_ENDED n_thread_status = 2
)

// 公平の級の重みの既定で、アプリのスレッドが持てる上限（重みは 1 から）。
const _N_SCHEDULE_WEIGHT_DEFAULT uint32 = 1024

// スケジュールの級。
type n_schedule uint32

const (
	// 欲しがるスレッドの間で、重みに比べた CPU の割合。
	_N_SCHEDULE_FAIR n_schedule = 0
	// 周期ごとの仕事（画面のコマ、音の塊）。起きると公平の級のどれより先に走る。
	_N_SCHEDULE_DEADLINE n_schedule = 1
)

// スレッドの実行の統計。
type n_thread_usage struct {
	// 構造体の大きさ。関数に渡す時はバインディングが書く。
	Bytes    uint32
	Reserved uint32
	Schedule n_schedule
	Reserved1 uint32
	// 使った CPU の時間（ns）の累積。
	CpuNs uint64
	// 締め切りの予約を使い切って公平の級へ落とされた回数の累積。
	DeadlineThrottles uint64
	// 締め切りの周期（ns）。公平の級は 0。
	DeadlinePeriodNs uint64
	// 今の締め切りの予約（ns）。公平の級は 0。
	DeadlineReserveNs uint64
}

// n_thread_usage の最初の版の大きさ。
const _N_THREAD_USAGE_FIRST_BYTES = 48

var _ = [1]struct{}{}[unsafe.Sizeof(n_thread_usage{})-48]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.Schedule)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.Reserved1)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.CpuNs)-16]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.DeadlineThrottles)-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.DeadlinePeriodNs)-32]
var _ = [1]struct{}{}[unsafe.Offsetof(n_thread_usage{}.DeadlineReserveNs)-40]

// time_zone の index のうち、表の時間帯でなく固定の差（fixed_minutes）を指す値。
const _N_TIME_ZONE_FIXED uint32 = 4294967295

// 時間帯の名の byte の数の上限（tz の一番長い名は 32 byte）。
const _N_TIME_ZONE_NAME_MAX uint32 = 39

// 時間帯の名指し。表の番号はこのプロセスの中だけの値で、保存と受け渡しは名（time_zone_name）で行う。
type n_time_zone struct {
	// 表の番号（time_zone_name_at の番号のうち、別名でない前の部分と同じ）か time_zone_fixed。
	Index uint32
	// index が time_zone_fixed の時の、地方時が UTC より進んでいる分（−5999〜5999）。ほかは 0。
	FixedMinutes int32
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_time_zone{})-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone{}.FixedMinutes)-4]

// ある時の地方時の型。
type n_time_zone_type struct {
	// 地方時が UTC より進んでいる秒。
	Seconds int32
	// seconds のうち夏時間の分（秒。負もある：tz の Europe/Dublin の冬）。標準時の差は seconds − daylight_saving。
	DaylightSaving int32
	// 夏時間の間（ISO C の tm_isdst）。
	Daylight uint32
	Reserved uint32
	// tz の略称："JST"、"EDT"、"+09"。
	Abbreviation [8]byte
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_time_zone_type{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_type{}.DaylightSaving)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_type{}.Daylight)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_type{}.Reserved)-12]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_type{}.Abbreviation)-16]

// 地方時の時刻になる UTC の時刻（time_zone_instants）。
type n_time_zone_local struct {
	// 1、差が減った境の重なりなら 2、差が増えた境の隙間なら 0。
	Count uint32
	Reserved uint32
	// 早い方の UTC の秒。count が 0 の時は隙間の前の差で読んだ時刻（隙間の後の時刻）で、ECMA-262 の UTC(t) の答えは
	// いつも first。
	First int64
	// count が 2 の時の遅い方。ほかは 0。
	Second int64
}

var _ = [1]struct{}{}[unsafe.Sizeof(n_time_zone_local{})-24]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_local{}.Reserved)-4]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_local{}.First)-8]
var _ = [1]struct{}{}[unsafe.Offsetof(n_time_zone_local{}.Second)-16]

// contractFrame は C の呼び方の関数を一つ呼ぶ枠（docs/contract.md の 7 章）。並びは runtime の入口と同じ：
// 整数とアドレスの引数は ints（rdi、rsi、rdx、rcx、r8、r9）、浮動小数点は floats（xmm0〜7 の下の 64 bit）、残りは
// stack の words 語（左の引数から、呼ぶ時のスタックの低い番地から）。結果は ret（rax）と fret（xmm0）。callback は
// during call のコールバックの振り分けで、runtime の入口 index が呼ばれると、呼んだゴルーチンのスタックで
// callback(index, contractRegs の番地) を呼ぶ。
// keep はコールバックを持つ呼び出しで C に渡した番地の先（ヒープに置いて、コールバックの間も動かさず生かす）。
type contractFrame struct {
	fn       uintptr
	ints     [6]uintptr
	floats   [8]uint64
	stack    unsafe.Pointer
	words    uintptr
	ret      uintptr
	fret     uint64
	callback func(index uintptr, regs unsafe.Pointer)
	keep     []unsafe.Pointer
}

// contractRegs はコールバックが呼ばれた時のレジスターと、スタックの引数の先頭（戻りの番地の次）。振り分けは ret と
// fret に結果を書く。
type contractRegs struct {
	ints   [6]uintptr
	floats [8]uint64
	stack  uintptr
	ret    uintptr
	fret   uint64
}

// 結果コード（生の層の関数は負の値で返す）。
const (
	// 求めたもの（項、名前、チャネル）が無い。
	_N_ERR_NOT_FOUND = 1
	// 名前がもう使われている。
	_N_ERR_EXISTS = 2
	// 呼ぶ側に許されていない。
	_N_ERR_DENIED = 3
	// 記憶が足りない。
	_N_ERR_NO_MEMORY = 4
	// 形の規則に合わない求め（受ける側の検査が返す）。
	_N_ERR_INVALID = 5
	// ハンドルの種類がこの操作をしない。
	_N_ERR_WRONG_KIND = 6
	// ハンドルがこのアプリで開いていない。
	_N_ERR_NO_HANDLE = 7
	// 使われている。
	_N_ERR_BUSY = 8
	// まだ取るものが無い。そのイベントを待ってから呼び直す。
	_N_ERR_NOT_READY = 9
	// 相手の端が閉じた。
	_N_ERR_CLOSED = 10
	// 締め切りに着いた。
	_N_ERR_TIMEOUT = 11
	// 取り消された。
	_N_ERR_CANCELLED = 12
	// 渡した場所か範囲に収まらない。
	_N_ERR_TOO_LARGE = 13
	// フォルダーが空でない。
	_N_ERR_NOT_EMPTY = 14
	// 装置が失敗した。
	_N_ERR_IO = 15
	// 知らない値か欄（受ける側の検査が返す）、または持たない機能。
	_N_ERR_UNSUPPORTED = 16
	// 渡した記憶が使えない。
	_N_ERR_BAD_ADDRESS = 17
	// 呼んだアプリが止められている。
	_N_ERR_STOPPED = 18
	// フォルダーでない。
	_N_ERR_NOT_FOLDER = 19
	// フォルダーである。
	_N_ERR_IS_FOLDER = 20
	// 読むだけの場所。
	_N_ERR_READ_ONLY = 21
	// 媒体に空きが無い。
	_N_ERR_NO_SPACE = 22
	// 文書が Nocturne のプログラムでない。
	_N_ERR_NOT_PROGRAM = 23
	// 名前が長すぎる。
	_N_ERR_NAME_TOO_LONG = 24
	// そのアプリが無い（呼ぶ側の子でない）。
	_N_ERR_NO_APP = 25
	// 引数が多すぎる。
	_N_ERR_TOO_MANY_ARGUMENTS = 26
	// 相手が接続を切った。
	_N_ERR_CONNECTION_RESET = 27
	// 相手が接続を断った。
	_N_ERR_CONNECTION_REFUSED = 28
	// 住所がもう使われている。
	_N_ERR_ADDRESS_IN_USE = 29
	// 網が使えない。
	_N_ERR_NETWORK_DOWN = 30
	// 接続していない。
	_N_ERR_NOT_CONNECTED = 31
	// 相手に届かない。
	_N_ERR_UNREACHABLE = 32
	// 相手が約束に合わないことを言った。
	_N_ERR_PROTOCOL = 33
	// 別の版の系のために組まれている。
	_N_ERR_WRONG_GENERATION = 34
	// 装置か画面が電源の休止か静止の中にある。
	_N_ERR_SUSPENDED = 35
	// イメージの init が互いの終わりを待つ（読み込みの待ちの輪）。
	_N_ERR_INIT_CYCLE = 36
	// 中身がハッシュか形の約束と合わない。
	_N_ERR_CORRUPT = 37
	// 次の起動で効く。
	_N_ERR_RESTART = 38
)

// ハンドルを閉じる。置き換えの形で開いた文書は、閉じると保存する。
//go:nosplit
//go:noinline
func n_handle_close(handle n_handle) int64 {
	var _f contractFrame
	_f.fn = _n_handle_close
	_f.ints[0] = uintptr(int64(handle))
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// メッセージが系の記録に足されるチャネル。開いた者が admin 以上なら、channel_receive で記録の本文も受ける（最初の受け
// 取りの時にカーネルが持つ一番古い記録から）。
//go:nosplit
//go:noinline
func n_system_log_open(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_system_log_open
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 起動の引数の数。
//go:nosplit
//go:noinline
func n_argument_count() uint64 {
	var _f contractFrame
	_f.fn = _n_argument_count
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// index 番目の引数を text にコピーし、全部の byte の数を返す。
//go:nosplit
//go:noinline
func n_argument(index uint64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_argument
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 起動の環境の項（"NAME=value"）の数。
//go:nosplit
//go:noinline
func n_environment_count() uint64 {
	var _f contractFrame
	_f.fn = _n_environment_count
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// index 番目の環境の項を text にコピーし、全部の byte の数を返す。
//go:nosplit
//go:noinline
func n_environment(index uint64, text unsafe.Pointer, text_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_environment
	_f.ints[0] = uintptr(index)
	_f.ints[1] = uintptr(text)
	_f.ints[2] = uintptr(text_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// このアプリの記録の流れ。
//go:nosplit
//go:noinline
func n_log(result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_log
	_f.ints[0] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// data を一つのメッセージとして送る。attach（負は無し）は文書、共有のページ、能力、GPU の fence と buffer、チャネルの端の
// どれかのハンドルで、メッセージと一緒に渡り、相手に新しいハンドルとして着く。
//go:nosplit
//go:noinline
func n_channel_send(channel n_channel, data unsafe.Pointer, data_count uint64, attach n_handle) int64 {
	var _f contractFrame
	_f.fn = _n_channel_send
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_count)
	_f.ints[3] = uintptr(int64(attach))
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// メッセージを一つ受けて data にコピーし、その byte の数を返す。メッセージが data より大きければ、受けずに大きさだけを返す
// （discard を除く）。添え物は attached に着き、無ければ -1。メッセージが無ければ not_ready。
//go:nosplit
//go:noinline
func n_channel_receive(channel n_channel, data unsafe.Pointer, data_capacity uint64, attached unsafe.Pointer, options n_channel_receive_options) int64 {
	var _f contractFrame
	_f.fn = _n_channel_receive
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(data)
	_f.ints[2] = uintptr(data_capacity)
	_f.ints[3] = uintptr(attached)
	_f.ints[4] = uintptr(options)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// メッセージが来るか、相手が全部閉じるか、until まで待つ。
//go:nosplit
//go:noinline
func n_channel_wait(channel n_channel, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_channel_wait
	_f.ints[0] = uintptr(int64(channel))
	_f.ints[1] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// パスの文書を開く。
//go:nosplit
//go:noinline
func n_document_open(path unsafe.Pointer, path_bytes uint64, access n_document_access, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_open
	_f.ints[0] = uintptr(path)
	_f.ints[1] = uintptr(path_bytes)
	_f.ints[2] = uintptr(access)
	_f.ints[3] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// offset へ data を書き、書いた byte の数を返す。
//go:nosplit
//go:noinline
func n_document_write_at(document n_document, offset uint64, data unsafe.Pointer, data_count uint64) int64 {
	var _f contractFrame
	_f.fn = _n_document_write_at
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(offset)
	_f.ints[2] = uintptr(data)
	_f.ints[3] = uintptr(data_count)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// このハンドルが読む大きさ。
//go:nosplit
//go:noinline
func n_document_size(document n_document, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_document_size
	_f.ints[0] = uintptr(int64(document))
	_f.ints[1] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// CPU の数。
//go:nosplit
//go:noinline
func n_cpu_info(processors unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_cpu_info
	_f.ints[0] = uintptr(processors)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 系の乱数の溜めから data を埋め、書いた byte の数を返す。
//go:nosplit
//go:noinline
func n_random(data unsafe.Pointer, data_capacity uint64) int64 {
	var _f contractFrame
	_f.fn = _n_random
	_f.ints[0] = uintptr(data)
	_f.ints[1] = uintptr(data_capacity)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 予約か共有の写像の全体を返す（一部は invalid）。
//go:nosplit
//go:noinline
func n_memory_release(address uint64, bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_memory_release
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(bytes)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// shared_create と同じだが、頁はどのマップする側が初めて触れても 0 で埋まる。
//go:nosplit
//go:noinline
func n_shared_reserve(bytes uint64, result unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_shared_reserve
	_f.ints[0] = uintptr(bytes)
	_f.ints[1] = uintptr(result)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 全部のページ（bytes は頁へ切り上げた大きさ）を read か read_write でマップし、マップした番地を返す。
//go:nosplit
//go:noinline
func n_shared_map(shared n_shared, bytes uint64, access n_memory_access) int64 {
	var _f contractFrame
	_f.fn = _n_shared_map
	_f.ints[0] = uintptr(int64(shared))
	_f.ints[1] = uintptr(bytes)
	_f.ints[2] = uintptr(access)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// アプリの番地の空間とハンドルを分け合うスレッドを作り、その番号（0 でない）を返す。stack_bytes は stack の大きさの下限
// （0 は 256 KiB）で、頁は初めて触れた時に与えられる。数の上限は無く、番地の空間と空きの記憶が限る。
//go:nosplit
//go:noinline
func n_thread_create(main uintptr, context unsafe.Pointer, stack_bytes uint64) int64 {
	var _f contractFrame
	_f.fn = _n_thread_create
	_f.ints[0] = uintptr(main)
	_f.ints[1] = uintptr(context)
	_f.ints[2] = uintptr(stack_bytes)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 誰も thread_join しないと言う。終わったスレッドの記録はすぐ片付く。
//go:nosplit
//go:noinline
func n_thread_detach(thread uint32) int64 {
	var _f contractFrame
	_f.fn = _n_thread_detach
	_f.ints[0] = uintptr(thread)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 呼んだスレッドの番号。
//go:nosplit
//go:noinline
func n_thread_id() uint32 {
	var _f contractFrame
	_f.fn = _n_thread_id
	contractRawCall(unsafe.Pointer(&_f))
	return uint32(_f.ret)
}

// 呼んだスレッドの stack の番地の範囲 [low, high)。
//go:nosplit
//go:noinline
func n_thread_stack_bounds(low unsafe.Pointer, high unsafe.Pointer) int64 {
	var _f contractFrame
	_f.fn = _n_thread_stack_bounds
	_f.ints[0] = uintptr(low)
	_f.ints[1] = uintptr(high)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番地 address の 4 byte の語が expected の間、until まで眠る。起こすのは wake_address。語が expected でなくなっていれば
// not_ready、アプリが止められれば stopped。
//go:nosplit
//go:noinline
func n_wait_on_address(address uint64, expected uint32, until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_wait_on_address
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(expected)
	_f.ints[2] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 番地 address で待つスレッドを count まで起こし（0 は全部）、起こした数を返す。
//go:nosplit
//go:noinline
func n_wake_address(address uint64, count uint32) int64 {
	var _f contractFrame
	_f.fn = _n_wake_address
	_f.ints[0] = uintptr(address)
	_f.ints[1] = uintptr(count)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// ほかのスレッドへ CPU を譲る。
//go:nosplit
//go:noinline
func n_yield() {
	var _f contractFrame
	_f.fn = _n_yield
	contractRawCall(unsafe.Pointer(&_f))
}

// until まで眠る。締め切りに着くと timeout で戻る。アプリが止められれば stopped。
//go:nosplit
//go:noinline
func n_sleep_until(until uint64) int64 {
	var _f contractFrame
	_f.fn = _n_sleep_until
	_f.ints[0] = uintptr(until)
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

// 単調時計：機械が眠る間は止まる。締め切りはどれもこの時計の上にある。
//go:nosplit
//go:noinline
func n_clock_monotonic() uint64 {
	var _f contractFrame
	_f.fn = _n_clock_monotonic
	contractRawCall(unsafe.Pointer(&_f))
	return uint64(_f.ret)
}

// 壁時計（1970-01-01T00:00:00Z からの ns）。
//go:nosplit
//go:noinline
func n_clock_wall() int64 {
	var _f contractFrame
	_f.fn = _n_clock_wall
	contractRawCall(unsafe.Pointer(&_f))
	return int64(_f.ret)
}

