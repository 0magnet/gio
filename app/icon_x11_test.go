// SPDX-License-Identifier: Unlicense OR MIT

//go:build ((linux && !android) || freebsd || openbsd) && !nox11

package app

import (
	"image"
	"testing"
)

func TestNetWMIcon(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 48, 48))
	for i := range icon.Pix {
		icon.Pix[i] = []uint8{0x10, 0x20, 0x30, 0xff}[i%4]
	}
	got := netWMIcon(icon)
	at := 0
	for _, size := range netWMIconSizes {
		n := int(size)
		if n > 48 {
			break // not made larger than it is
		}
		if got[at] != size || got[at+1] != size {
			t.Fatalf("size %d: header %d x %d", n, got[at], got[at+1])
		}
		if p := got[at+2]; p != 0xff102030 {
			t.Fatalf("size %d: first pixel %#x, want 0xff102030", n, p)
		}
		at += 2 + n*n
	}
	if at != len(got) {
		t.Fatalf("%d items, want %d", len(got), at)
	}
}

func TestFitSquare(t *testing.T) {
	for _, c := range []struct {
		size image.Point
		want image.Rectangle
	}{
		{image.Pt(48, 48), image.Rect(0, 0, 16, 16)},
		{image.Pt(64, 32), image.Rect(0, 4, 16, 12)},
		{image.Pt(32, 64), image.Rect(4, 0, 12, 16)},
	} {
		if got := fitSquare(c.size, 16); got != c.want {
			t.Errorf("fitSquare(%v, 16) = %v, want %v", c.size, got, c.want)
		}
	}
}
