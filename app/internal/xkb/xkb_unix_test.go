// SPDX-License-Identifier: Unlicense OR MIT

//go:build (linux && !android) || freebsd || openbsd

package xkb

import "testing"

func TestKeysymKeypad(t *testing.T) {
	for _, tc := range []struct {
		sym    uint32
		keypad bool
	}{
		{0xffb1, true},  // KP_1
		{0xffb0, true},  // KP_0
		{0xffab, true},  // KP_Add
		{0xff8d, true},  // KP_Enter
		{0xff9c, true},  // KP_End, the 1 key with Num Lock off
		{0xffbd, true},  // KP_Equal
		{0x31, false},   // 1
		{0x2b, false},   // plus
		{0xff0d, false}, // Return
		{0xff57, false}, // End
	} {
		if got := keysymKeypad(tc.sym); got != tc.keypad {
			t.Errorf("keysym %#x: keypad %v, want %v", tc.sym, got, tc.keypad)
		}
	}
}
