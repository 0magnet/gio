// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"testing"

	"github.com/0magnet/gio/app/internal/windows"
)

func TestKeypadKeyCode(t *testing.T) {
	const extended = 1 << 24
	for _, tc := range []struct {
		code, lParam uintptr
		keypad       bool
	}{
		{windows.VK_NUMPAD1, 0, true},
		{windows.VK_ADD, 0, true},
		{windows.VK_RETURN, extended, true},
		{windows.VK_RETURN, 0, false},
		{'1', 0, false},
	} {
		if got := keypadKeyCode(tc.code, tc.lParam); got != tc.keypad {
			t.Errorf("code %#x lParam %#x: keypad %v, want %v", tc.code, tc.lParam, got, tc.keypad)
		}
	}
}
