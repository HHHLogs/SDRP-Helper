package main

import (
	"image"
	"testing"
	"time"
)

func TestVehicleHoverAndMiss(t *testing.T) {
	l, state := vehicleRef(t, 1)
	now := time.Now()
	r := vehicleRun{}
	r.open(1, now)
	d := r.route(l, 3, now)
	shifted := l
	shifted.x += 3
	if !r.dotReady(shifted, state, d.click) || r.dotReady(l, "Выбран отсек 3", d.click) || r.dotReady(l, state, d.click.Add(image.Pt(14, 0))) {
		t.Fatal("dot guard", d)
	}
	clicks := 0
	for i := 1; i <= 29; i++ {
		got := r.frame(l, state, now.Add(time.Duration(i)*160*time.Millisecond))
		if got.failed || got.done || r.current != 1 || r.pending != 3 {
			t.Fatal(got)
		}
		if got.click.X != 0 {
			clicks++
			if got.click != d.click {
				t.Fatal(got)
			}
		}
	}
	if clicks != 2 {
		t.Fatal(clicks)
	}
	wheel, selected := vehicleRef(t, 3)
	for i := 0; i < 5; i++ {
		d = r.frame(wheel, selected, now.Add(5*time.Second+time.Duration(i)*150*time.Millisecond))
	}
	if r.current != 3 || r.stage != "bag" || !r.slotReady(wheel.frame, d.click) {
		t.Fatal(r.current, r.stage, d)
	}
}
func TestVehicleEngineNoRing(t *testing.T) {
	l, _ := vehicleRef(t, 4)
	// Lose the orange selection ring while keeping the white disc and menu.
	for y := 530; y < 595; y++ {
		for x := 1826; x < 1890; x++ {
			if l.check(x-1580, y-380, orange) {
				clear(l.pixels[4*(y*l.w+x) : 4*(y*l.w+x+1)])
			}
		}
	}
	l, s := locate(l.frame, "cargo")
	if s != "Меню отсеков" {
		t.Fatal(s)
	}
	now := time.Now()
	r := vehicleRun{current: 3, pending: 4, deadline: now.Add(time.Second * 6)}
	rear, _ := vehicleRef(t, 1)
	if r.selection(rear, s) != 0 {
		t.Fatal("rear row mistaken for engine")
	}
	for i := 0; i < 5; i++ {
		d := r.frame(l, s, now.Add(time.Duration(i)*150*time.Millisecond))
		if d.failed || d.done || i < 4 && d.click.X != 0 {
			t.Fatal(i, d)
		}
		if i == 4 && (r.current != 4 || !r.slotReady(l.frame, d.click)) {
			t.Fatal(r.current, d)
		}
	}
}
func TestVehicleOccupiedAfterGlide(t *testing.T) {
	f := still(t, "testdata/trunk01.png")
	g, ok := f.findGrid(1)
	v := f.readGrid(g)
	r := vehicleRun{loading: loading{grid: g, size: 7, attempts: 1}}
	r.slot = 1
	if !ok || !r.slotReady(f, v.centers[1]) {
		t.Fatal("empty", ok, g, v, f.ink(grid{v.centers[0], g.pitch}, -14, 21, 29, 12))
	}
	r.slot = 0
	filled := still(t, "testdata/trunk10.png")
	// The game moved the first box into the offset row.
	v = filled.readGrid(g)
	if v.cells[0] != packed {
		t.Fatal(v)
	}
	if r.slotReady(filled, v.centers[0]) {
		t.Fatal("occupied")
	}
	bag := still(t, "testdata/trunk03.png")
	box := bag.readGrid(g).box
	if !r.itemReady(bag, box) || r.itemReady(filled, box) {
		t.Fatal("bag check", bag.readGrid(g))
	}
}

func TestVehicleHandOnDot(t *testing.T) {
	l, _ := vehicleRef(t, 1)
	r := vehicleRun{current: 1, pending: 3}
	p, _ := resolvePoint(l, 3)
	for y := p.Y - 2; y <= p.Y+2; y++ {
		i := 4 * (l.w*y + p.X - 2)
		clear(l.pixels[i : i+20])
	}
	if !r.hoverReady(l, p) || r.hoverReady(l, p.Add(image.Pt(9, 0))) {
		t.Fatal("hover guard")
	}
	l, _ = vehicleRef(t, 3)
	if r.hoverReady(l, p) {
		t.Fatal("already selected")
	}
}
