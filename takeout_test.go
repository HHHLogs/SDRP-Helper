package main

import (
	"image"
	"testing"
	"time"
)

// Synthetic button geometry matching the windowed references. The source
// screenshots contain desktop details, so no desktop capture is bundled.
func paintWithdrawal(f frame, g grid, heading bool) {
	rect := func(x, y, w, h int, r, b, c byte) {
		a, z := g.at(x, y), g.at(x+w, y+h)
		for j := a.Y; j < z.Y; j++ {
			for i := a.X; i < z.X; i++ {
				pos := (j*f.w + i) * 4
				f.pixels[pos], f.pixels[pos+1], f.pixels[pos+2] = c, b, r
			}
		}
	}
	rect(-22, 165, 284, 35, 31, 189, 232)
	rect(-6, 183, 16, 2, 255, 255, 255)
	for i := 0; i < 16; i++ {
		rect(53+8*i, 178, 2, 9, 255, 255, 255)
	}
	if heading {
		rect(194, 137, 55, 4, 235, 66, 60)
	}
}
func TestVehicleWithdrawalWheel(t *testing.T) {
	for _, scale := range []float64{1, .8} {
		pitch := int(79*scale + .5)
		f := frame{make([]byte, 1920*1009*4), 1920, 1009}
		c := grid{image.Pt(785, 495), pitch}
		g := grid{c.at(-120, -80), pitch}
		for a := -34; a <= 34; a++ {
			for _, p := range []image.Point{c.at(a, -34), c.at(a, 34), c.at(34, a), c.at(-34, a)} {
				i := 4 * (p.Y*f.w + p.X)
				f.pixels[i+1], f.pixels[i+2] = 173, 255
			}
		}
		paintWithdrawal(f, g, false)
		if f.withdrawal(g) {
			t.Fatal("missing heading")
		}
		paintWithdrawal(f, g, true)
		selected, ok := f.panelGrid(scale, 1)
		v := f.readPanel(selected, 1)
		if !ok || !v.takeOut || v.cells[0] != packed || v.box.X != 0 {
			t.Fatal(scale, selected, v)
		}
		r := vehicleRun{}
		r.open(3, time.Now())
		l, _ := vehicleRef(t, 3)
		for i := 0; i < 3; i++ {
			d := r.advance(l, v, time.Now())
			if d.failed || i < 2 && d.click.X != 0 || i == 2 && r.pending != 4 {
				t.Fatal(d)
			}
		}
	}
}
func TestVehicleWithdrawalMixed(t *testing.T) {
	l, _ := vehicleRef(t, 4)
	g, ok := l.panelGrid(l.s, 3)
	if !ok {
		t.Fatal("engine")
	}
	paintWithdrawal(l.frame, g, true)
	v := l.readPanel(g, 3)
	if !v.takeOut || v.box.X != 0 || v.cells[1] != vacant {
		t.Fatal(v)
	}
	r := vehicleRun{}
	r.open(4, time.Now())
	v.cells[0], v.selected = packed, 1
	d := r.advance(l, v, time.Now())
	if d.click != v.centers[1] || r.full[3] {
		t.Fatal(d)
	}
}
func TestVehicleWindowed(t *testing.T) {
	for i := 1; i <= 6; i++ {
		l, want := vehicleRef(t, i)
		f := frame{l.pixels[35*1920*4:], 1920, 1009}
		window, state := locate(f, "cargo")
		if state != want || window.s != 1 {
			t.Error(i, state, window.s)
		}
	}
}
func TestVehicleObscuredWheel(t *testing.T) {
	f := still(t, "testdata/wheel22.png")
	g, ok := f.smallGrid(1, 1)
	if !ok {
		t.Fatal("wheel")
	}
	c := g.at(120, 80)
	for y := 0; y < c.Y+47; y++ {
		for x := 0; x < f.w; x++ {
			if abs(x-c.X) > 39 || abs(y-c.Y) > 39 {
				clear(f.pixels[(y*f.w+x)*4 : (y*f.w+x+1)*4])
			}
		}
	}
	if f.wheel(grid{c, g.pitch}) {
		t.Fatal("halo visible")
	}
	found, ok := f.panelGrid(1, 1)
	v := f.readPanel(found, 1)
	if !ok || v.cells[0] != vacant || v.takeOut || !v.backpack {
		t.Fatal(found, v)
	}
}
