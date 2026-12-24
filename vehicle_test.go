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
		for j := 0; j < 3; j++ {
			d := r.frame(l, state, now)
			if d.failed || d.done || j < 2 && i > 0 && d.click.X != 0 {
				t.Fatal(n, j, d)
			}
			now = now.Add(250 * time.Millisecond)
			if i == 0 {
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
