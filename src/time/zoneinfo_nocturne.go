// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package time

import "internal/nocturne/core"

// Nocturne の時間帯の規則は、IANA の tz database から作った表で、中核のライブラリーが持つ（Nocturne の
// user/runtime/include/nocturne/core/time.h）。Local は利用者の時間帯で、LoadLocation は tz の名を中核のライブラリーで引く。
// 時間帯のデータのファイルの置き場は OS に無い。
var platformZoneSources []string

func init() {
	platformLookup = nocturneLookup
	platformLocation = func(name string) *Location {
		z := core.FindTimeZone(name)
		if z == 0 {
			return nil
		}
		return nocturneLocation(z, name)
	}
}

func initLocal() {
	z := core.UserTimeZone()
	if z == 0 {
		localLoc.name = "UTC"
		return
	}
	localLoc = *nocturneLocation(z, "Local")
}

// nocturneLocation は、中核のライブラリーの時間帯 z の Location。今の時刻までの型の変わり目を表にし、その後の時刻は
// nocturneLookup が中核のライブラリーに問う。
func nocturneLocation(z core.TimeZone, name string) *Location {
	l := &Location{name: name, platform: uintptr(z)}
	zoneOf := func(sec int64) (uint8, bool) {
		offset, dst, abbreviation := z.Offset(sec)
		for i, zn := range l.zone {
			if zn.name == abbreviation && zn.offset == int(offset) && zn.isDST == dst {
				return uint8(i), true
			}
		}
		if len(l.zone) > int(^uint8(0)) {
			return 0, false
		}
		l.zone = append(l.zone, zone{name: abbreviation, offset: int(offset), isDST: dst})
		return uint8(len(l.zone) - 1), true
	}
	zoneOf(alpha)
	now, _, _ := now()
	for t := z.TransitionAfter(alpha); t != omega; t = z.TransitionAfter(t) {
		i, ok := zoneOf(t)
		if !ok {
			break
		}
		l.tx = append(l.tx, zoneTrans{when: t, index: i})
		if t > now {
			break
		}
	}
	return l
}

// nocturneLookup は、表の最後の変わり目 start より後の時刻 sec の型を、中核のライブラリーに問う。
func nocturneLookup(platform uintptr, start, sec int64) (name string, offset int, estart, eend int64, isDST, ok bool) {
	z := core.TimeZone(platform)
	for {
		next := z.TransitionAfter(start)
		if next > sec {
			off, dst, abbreviation := z.Offset(sec)
			return abbreviation, int(off), start, next, dst, true
		}
		start = next
	}
}
