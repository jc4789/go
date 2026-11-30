// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package runtime

import (
	"internal/abi"
	"unsafe"
)

// 契約の関数の呼び出しの口（Nocturne の docs/contract.md の 7.4）。生成したバインディングは、C の引数を呼び出しの枠
// （contractFrame。型は zcontract_nocturne.go）に置き、この口に渡す：ints[i] は i 番目の整数とアドレスの引数、floats[i] は
// i 番目の浮動小数点の引数、stack はレジスターに入らなかった引数の 8 byte の欄の並び。contractCallC がそれを Nocturne の
// 関数の呼び方（Nocturne の docs/nocturne-native-abi.md の §0）のレジスターとスタックに置く（sys_nocturne_amd64.s）。C の
// コードはゴルーチンの小さいスタックの上では走れないので、どの口もスレッドのスタック（g0。スレッドは中核のライブラリーが
// 作るのでそのスタック）へ移って contractCallC を呼ぶ。
//
//	contract_rawCall       すぐ戻る関数（deadline_safe）。P を手放さない。g が無くても、g0 の上でも呼べる。
//	contract_call          待ちうる関数。呼ぶ間 P を手放し、ほかのゴルーチンが走れる。
//	contract_callbackCall  during call のコールバックを持つ関数。P を手放し、C から入口（contract_callbackEntry）が
//	                       呼ばれると、呼んだゴルーチンのスタックで枠の callback を呼ぶ。枠はヒープに置く（コールバックの
//	                       間にゴルーチンのスタックが伸びて動いても、入口が引く枠と C が持つ番地が古くならない）。
//
// 標準ライブラリーの生成したパッケージ（internal/nocturne/core）と syscall の CallFrame・RawCallFrame・
// CallbackCallFrame・CallbackEntry は、go:linkname でこの名前を引く。runtime の中の生成した関数（--flavor runtime）は
// contractRawCall を呼ぶ。

// contractCallC は §0 の関数 void (struct contractFrame *) で、最初の引数（AX）が指す contractFrame の呼び出しをする
// （sys_nocturne_amd64.s）。asmcgocall が枠の番地を AX に置いて呼ぶ。
func contractCallC()

// contractCallbackC は contractCallC と同じだが、呼ぶ間 M の contractFrame をその枠にする（入れ子の呼び出しのために前の
// 値を C のスタックに残し、戻ると戻す）。コールバックの入口は M からその枠を引く。
func contractCallbackC()

// コールバックの入口（sys_nocturne_amd64.s）。§0 の関数で、入口 i は contractCallbackDispatch に i を渡す。
func contractCallback0()
func contractCallback1()
func contractCallback2()
func contractCallback3()

// contractRawCall は、runtime の中の生成した関数の口。
//
//go:nosplit
func contractRawCall(frame unsafe.Pointer) {
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(contractCallC)), frame)
}

//go:linkname contract_rawCall
//go:nosplit
func contract_rawCall(frame unsafe.Pointer) {
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(contractCallC)), frame)
}

//go:linkname contract_call
//go:nosplit
func contract_call(frame unsafe.Pointer) {
	entersyscall()
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(contractCallC)), frame)
	exitsyscall()
}

//go:linkname contract_callbackCall
func contract_callbackCall(frame unsafe.Pointer) {
	cgocall(unsafe.Pointer(abi.FuncPCABI0(contractCallbackC)), frame)
	KeepAlive(frame)
}

// contract_callbackEntry は入口 index（0〜3）の C の関数の番地。
//
//go:linkname contract_callbackEntry
func contract_callbackEntry(index int) uintptr {
	switch index {
	case 0:
		return abi.FuncPCABI0(contractCallback0)
	case 1:
		return abi.FuncPCABI0(contractCallback1)
	case 2:
		return abi.FuncPCABI0(contractCallback2)
	case 3:
		return abi.FuncPCABI0(contractCallback3)
	}
	throw("contract_callbackEntry: no such entry")
	return 0
}

// contractCallbackArgs は、入口が C のスタックに作り cgocallback に渡すもの：入口の番号と、呼ばれた時の引数のレジスター
// （regs.ints[i] は i 番目の整数とアドレスの引数、regs.floats[i] は i 番目の浮動小数点の引数）とスタックの引数の先頭。
type contractCallbackArgs struct {
	index uintptr
	regs  contractRegs
}

// contractCallbackDispatch は、cgocallback が呼んだゴルーチンのスタックで呼ぶ（入口の後）。M の今の枠の callback が
// 引数を読み、結果を regs の ret と fret に書く。
func contractCallbackDispatch(a *contractCallbackArgs) {
	f := (*contractFrame)(unsafe.Pointer(getg().m.contractFrame))
	if f == nil || f.callback == nil {
		throw("contract callback outside a call that takes callbacks")
	}
	f.callback(a.index, unsafe.Pointer(&a.regs))
}
