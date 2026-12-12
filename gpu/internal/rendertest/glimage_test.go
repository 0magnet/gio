// SPDX-License-Identifier: Unlicense OR MIT

package rendertest

import (
	"image"
	"image/color"
	"testing"

	"github.com/0magnet/gio/gpu/glimage"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
)

// stripedDrawer clears its image blue with a green stripe along its first
// framebuffer rows, which are the image's top.
type stripedDrawer struct{ calls int }

func (d *stripedDrawer) DrawGL(f *glimage.Functions, fbo glimage.Framebuffer, size image.Point) {
	const scissorTest = 0x0C11
	d.calls++
	f.ClearColor(0, 0, 1, 1)
	f.Clear(0x4000)
	f.Enable(scissorTest)
	f.Scissor(0, 0, int32(size.X), 8)
	f.ClearColor(0, 1, 0, 1)
	f.Clear(0x4000)
	f.Disable(scissorTest)
}

func TestExternalImage(t *testing.T) {
	d := new(stripedDrawer)
	img, err := drawImage(t, 128, new(op.Ops), func(o *op.Ops) {
		glimage.ImageOp(image.Pt(64, 64), d).Add(o)
		paint.PaintOp{}.Add(o)
		// Gio's own drawing after the Drawer's still works.
		cl := clip.Rect(image.Rect(64, 64, 128, 128)).Push(o)
		paint.ColorOp{Color: color.NRGBA{R: 0xff, A: 0xff}}.Add(o)
		paint.PaintOp{}.Add(o)
		cl.Pop()
	})
	if err != nil {
		t.Fatal(err)
	}
	if d.calls == 0 {
		t.Skip("not an OpenGL backend")
	}
	if d.calls != 1 {
		t.Errorf("drawn %d times in a frame, want 1", d.calls)
	}
	r := result{t: t, img: img}
	r.expect(10, 2, color.RGBA{G: 0xff, A: 0xff})
	r.expect(10, 30, color.RGBA{B: 0xff, A: 0xff})
	r.expect(100, 100, color.RGBA{R: 0xff, A: 0xff})
	r.expect(100, 10, color.RGBA{})
}
