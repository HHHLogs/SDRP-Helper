package main

import (
	"image"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func vehicleRef(t *testing.T, n int) (layout, string) {
	paths, _ := filepath.Glob("RobloxPlayerBeta_" + []string{"0Up", "OBN", "xaC", "TQ1", "2q7", "fNz"}[n-1] + "*")
	return locate(still(t, paths[0]), "cargo")
}
func TestVehiclePanels(t *testing.T) {
	for i, want := range []image.Point{{754, 446}, {818, 553}, {783, 542}, {761, 500}, {802, 546}, {707, 598}} {
		l, _ := vehicleRef(t, i+1)
		g, ok := l.panelGrid(l.s, capacities[i])
		v := l.readPanel(g, capacities[i])
		if !ok || v.cells[0] != vacant || !v.centers[0].Sub(want).In(image.Rect(-10, -10, 11, 11)) {
			t.Error(i+1, want)
		}
	}
	f := still(t, "testdata/wheel41.png")
	if g, ok := f.panelGrid(1, 1); !ok || f.readPanel(g, 1).cells[0] != packed {
		t.Error("filled wheel", g)
	}
}
func TestVehicleCircuit(t *testing.T) {
	var r vehicleRun
	now := time.Now()
	for i, n := range []int{5, 6, 1, 2, 3, 4} {
		l, state := vehicleRef(t, n)
		for j := 0; j < 5; j++ {
			d := r.frame(l, state, now)
			if d.failed || d.done || j < 2 && i > 0 && d.click.X != 0 {
				t.Fatal(n, j, d)
			}
			now = now.Add(250 * time.Millisecond)
			if r.stage == "bag" {
				break
			}
		}
		if r.current != n || r.stage != "bag" {
			t.Fatal(n, r)
		}
		v := l.readPanel(r.grid, r.size)
		for k := 0; k < r.size; k++ {
			if k > 0 {
				if d := r.advance(l, v, now); d.click != v.centers[k] {
					t.Fatal(n, k, d)
				}
			}
			v.backpack = true
			v.selected = k + 1
			v.box = image.Pt(45, 90)
			if d := r.advance(l, v, now); d.click != v.box {
				t.Fatal(n, k, d)
			}
			v.cells[k] = packed
			for j := 0; j < 3; j++ {
				now = now.Add(250 * time.Millisecond)
				d := r.advance(l, v, now)
				last := k == r.size-1 && j == 2
				if d.failed || d.done != (last && i == 5) {
					t.Fatal(n, k, j, d)
				}
				if last && i < 5 {
					next, _ := resolve(l, "cargo", strconv.Itoa(n%6+1))
					if d.click != next.point {
						t.Fatal(n, d)
					}
					if wait := r.frame(l, state, now); wait.click.X != 0 || wait.failed {
						t.Fatal(wait)
					}
				} else if d.click.X != 0 {
					t.Fatal(d)
				}
			}
		}
	}
}

func TestVehicleSwitchGuards(t *testing.T) {
	l, state := vehicleRef(t, 2)
	now := time.Now()
	var r vehicleRun
	r.open(2, now)
	v := trunkView{cells: [7]cell{packed}}
	for i := 0; i < 3; i++ {
		d := r.advance(l, v, now)
		if d.failed || d.done || (d.click.X != 0) != (i == 2) {
			t.Fatal(i, d)
		}
	}
	for _, s := range []string{"", "Выбран отсек 4", state} {
		copy := r
		when := now
		if s == state {
			when = now.Add(7 * time.Second)
		}
		if d := copy.frame(l, s, when); !d.failed || d.click.X != 0 {
			t.Fatal(s, d)
		}
	}
	for _, s := range []string{"Выбран отсек 3", "Меню отсеков", state, "Выбран отсек 3", "Выбран отсек 3"} {
		if d := r.frame(l, s, now); d.failed || d.click.X != 0 || r.current != 2 {
			t.Fatal(s, d)
		}
	}
}
func TestVehicleFullPanels(t *testing.T) {
	source := still(t, "testdata/trunk12.png")
	for _, n := range []int{3, 7} {
		f := frame{make([]byte, 500*400*4), 500, 400}
		g := grid{image.Pt(120, 135), 79}
		for i := 0; i < n; i++ {
			p := g.center(i)
			if n == 3 {
				p = g.at(40+i*80, 80)
			}
			for y := -32; y <= 32; y++ {
				a := ((53+y)*source.w + 63 - 32) * 4
				b := ((p.Y+y)*f.w + p.X - 32) * 4
				copy(f.pixels[b:b+65*4], source.pixels[a:a+65*4])
			}
		}
		if _, ok := f.panelGrid(1, n); !ok {
			t.Error(n)
		}
	}
}

// Pan the front-left wheel under a fixed menu. The first click misses,
// then the recorded backpack and packed wheel replace the empty slot.
func TestVehicleMovingWheel(t *testing.T) {
	base, state := vehicleRef(t, 3)
	shift := func(dx int) layout {
		out := base
		out.pixels = append([]byte(nil), base.pixels...)
		for y := 0; y < base.h; y++ {
			start := y * base.w * 4
			copy(out.pixels[start+dx*4:start+1450*4], base.pixels[start:start+(1450-dx)*4])
		}
		return out
	}
	now := time.Now()
	r := vehicleRun{current: 2, pending: 3, full: compartments{true, true}, deadline: now.Add(6 * time.Second)}
	tick := func(l layout) decision {
		now = now.Add(250 * time.Millisecond)
		d := r.frame(l, state, now)
		if d.failed || d.done {
			t.Fatal(d)
		}
		return d
	}
	for _, dx := range []int{0, 0, 0, 40, 80, 120, 120} {
		if d := tick(shift(dx)); d.click.X != 0 {
			t.Fatal("clicked during pan", dx, d)
		}
	}
	first := tick(shift(120))
	if first.click.X == 0 || !r.slotReady(shift(120).frame, first.click) {
		t.Fatal(first)
	}
	moved := shift(220)
	if r.slotReady(moved.frame, first.click) {
		t.Fatal("stale point accepted")
	}
	for i := 0; i < 6; i++ {
		if d := tick(moved); d.click.X != 0 {
			t.Fatal("premature retry", d)
		}
	}
	retry := tick(moved)
	if retry.click != first.click.Add(image.Pt(100, 0)) || !r.slotReady(moved.frame, retry.click) {
		t.Fatal(first, retry)
	}
	patch := func(name string) {
		src := still(t, "testdata/wheel"+name+".png")
		origin := retry.click.Sub(image.Pt(173, 71))
		for y := 0; y < src.h; y++ {
			offset := ((origin.Y+y)*moved.w + origin.X) * 4
			copy(moved.pixels[offset:offset+src.w*4], src.pixels[y*src.w*4:(y+1)*src.w*4])
		}
	}
	patch("22")
	if r.slotReady(moved.frame, retry.click) {
		t.Fatal("would close backpack")
	}
	d := tick(moved)
	if r.stage != "fill" || d.click.X == 0 || d.click == retry.click {
		t.Fatal("box", d, r.stage)
	}
	patch("30")
	if d = tick(moved); d.click.X != 0 {
		t.Fatal("progress", d)
	}
	patch("41")
	for i := 0; i < 3; i++ {
		d = tick(moved)
	}
	next, _ := resolve(base, "cargo", "4")
	if d.click != next.point || r.pending != 4 {
		t.Fatal("no switch", d, r.pending)
	}
}

func TestVehicleRetryBounds(t *testing.T) {
	for _, mode := range []string{"closed", "selected", "backpack", "progress", "unknown"} {
		now := time.Now()
		q := loading{size: 1}
		v := trunkView{}
		v.cells[0] = vacant
		v.centers[0] = image.Pt(50, 50)
		q.step(v, now)
		switch mode {
		case "selected":
			v.selected = 1
		case "backpack":
			v.backpack = true
		case "progress":
			v.red = 15
		case "unknown":
			v.cells[0] = unknown
		}
		clicks := 0
		var d decision
		for i := 1; i <= 40; i++ {
			d = q.step(v, now.Add(time.Duration(i)*250*time.Millisecond))
			if d.failed {
				break
			}
			if d.click.X != 0 {
				clicks++
			}
		}
		if !d.failed || mode == "closed" && clicks != 2 || mode != "closed" && clicks != 0 {
			t.Fatal(mode, clicks, d)
		}
	}
}
