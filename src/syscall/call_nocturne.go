// SPDX-FileCopyrightText: Nocturne contributors
// SPDX-License-Identifier: BSD-3-Clause

package syscall

// Go のパッケージが、自分でインポートした Nocturne のライブラリーの関数を呼ぶ口（Nocturne の
// docs/records/nos-20261127/sekkei.md の 2.10）。関数は //go:cgo_import_dynamic <Go の変数> <名前> "<プロバイダー>" で
// インポートし、リンクの入力のライブラリー（cmd/link の -nlib）がそのプロバイダーを提供する。Go の変数はインポートの
// スロットで、カーネルがエクスポートの番地を書く（指示の一つ目の語は、リンカーの名前「パッケージの道.変数」）。その値を
// fn に渡す：
//
//	//go:cgo_import_dynamic nocturne/ui._ui_session_new ui_session_new "nocturne.ui"
//	var _ui_session_new uintptr
//	s := syscall.Call(_ui_session_new, 0, 0, 0, 0, 0, 0)
//
// 関数は C の呼び方で、整数とポインターの引数を六つまで取り、戻り値は rax の 64 bit（型が狭い戻り値は、呼ぶ側がその型に
// 切って読む）。浮動小数点の引数と戻り値、構造体の値渡しは運ばない。呼び出しはスレッドのスタックへ移って走る。
// Call は待ちうる関数に使い、呼んでいる間ほかのゴルーチンが走れる。RawCall はすぐ戻る関数に使う。引数に
// unsafe.Pointer から変えた uintptr を呼び出しの式の中で書けば、呼び終わるまでその先は生きている。

// Call は fn を呼ぶ。呼んでいる間、ほかのゴルーチンが P を使える。
//
//go:uintptrkeepalive
//go:nosplit
func Call(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr {
	return call(fn, a0, a1, a2, a3, a4, a5)
}

// RawCall は、すぐ戻る fn を呼ぶ。
//
//go:uintptrkeepalive
//go:nosplit
func RawCall(fn, a0, a1, a2, a3, a4, a5 uintptr) uintptr {
	return rawCall(fn, a0, a1, a2, a3, a4, a5)
}
