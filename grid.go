package main

import (
	"image"
	"math"
)

// The 4+3 world panel moves with the vehicle. Its pitch is independent of
// the right hand vehicle menu. Local coordinates use an 80 pixel pitch.
type grid struct {
	origin image.Point
	pitch  int
}

func (g grid) at(x, y int) image.Point {
	return g.origin.Add(image.Pt(int(math.Round(float64(x*g.pitch)/80)), int(math.Round(float64(y*g.pitch)/80))))
}
func (g grid) center(i int) image.Point { return g.position(i, 4) }
func (g grid) position(i, top int) image.Point {
	if top == 3 {
		if i < 3 {
			return g.at(40+80*i, 0)
		}
		return g.at(80*(i-3), 80)
	}
	if i < 4 {
		return g.at(80*i, 0)
	}
	return g.at(40+80*(i-4), 80)
}
func (f frame) light(p image.Point) bool {
	r, g, b := f.color(p.X, p.Y)
	return min(r, g) > 142 && b > 108 && max(r, g, b)-min(r, g, b) < 100
}
func (f frame) gray(p image.Point) bool {
	r, g, b := f.color(p.X, p.Y)
	return min(r, g, b) > 104 && max(r, g, b)-min(r, g, b) < 75
}
func (f frame) near(p image.Point) bool {
	return f.gray(p) || f.gray(p.Add(image.Pt(1, 0))) || f.gray(p.Add(image.Pt(-1, 0))) || f.gray(p.Add(image.Pt(0, 1))) || f.gray(p.Add(image.Pt(0, -1)))
}
func (f frame) plus(c image.Point, pitch int) bool {
	if !f.near(c) {
		return false
	}
	g := grid{c, pitch}
	for _, x := range []int{-5, 5} {
		for _, y := range []int{-5, 5} {
			if f.gray(g.at(x, y)) {
				return false
			}
		}
	}
	n := 0
	for _, p := range []image.Point{{4, 0}, {-4, 0}, {0, 4}, {0, -4}, {11, 0}, {-11, 0}, {0, 11}, {0, -11}, {8, 8}, {-8, 8}, {8, -8}, {-8, -8}} {
		if f.near(g.at(p.X, p.Y)) {
			n++
		}
	}
	if n < 9 {
		return false
	}
	return true
}
func (f frame) findGrid(base float64) (grid, bool) {
	// Locate plausible plus centres first, then fit the seven-slot lattice.
	best := 0
	var found grid
	for y := f.h / 6; y < 5*f.h/6; y += 2 {
		for x := f.w / 8; x < 4*f.w/5; x += 2 {
			c := image.Pt(x, y)
			if !f.light(c) || !f.near(image.Pt(x+3, y)) || !f.near(image.Pt(x, y+3)) {
				continue
			}
			for pitch := max(34, int(58*base)); pitch <= int(122*base); pitch += 2 {
				if !f.plus(c, pitch) {
					continue
				}
				for _, top := range []int{4, 3} {
					for i := 0; i < 7; i++ {
						g := grid{pitch: pitch}
						g.origin = c.Sub(g.position(i, top))
						score := 0
						for j := 0; j < 7; j++ {
							p := g.position(j, top)
							if f.plus(p, pitch) {
								score += 2
							} else if f.carton(p, pitch) {
								score++
							}
						}
						if score > best {
							best = score
							found = g
						}
						if best == 14 {
							return found, true
						}
					}
				}
			}
		}
	}
	return found, best >= 7
}
func (f frame) gold(p image.Point) bool {
	r, g, b := f.color(p.X, p.Y)
	return r > 155 && g > 87 && g < 235 && r > b+60 && g > b+18 && r >= g
}
func (f frame) carton(c image.Point, pitch int) bool {
	g := grid{c, pitch}
	p := g.at(-6, -10)
	r, gr, b := f.color(p.X, p.Y)
	return r > 122 && gr > 110 && r > b+10 && f.matches(g, stored, 42)
}
func (f frame) outline(c image.Point, pitch int) bool {
	g := grid{c, pitch}
	sides := 0
	for _, side := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		hits := 0
		for t := -24; t <= 24; t += 4 {
			for r := 30; r <= 43; r++ {
				if f.gold(g.at(side.X*r+side.Y*t, side.Y*r+side.X*t)) {
					hits++
					break
				}
			}
		}
		if hits >= 9 {
			sides++
		}
	}
	return sides >= 3
}
func (f frame) ink(g grid, x, y, w, h int) int {
	n := 0
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if f.light(g.at(x+i, y+j)) {
				n++
			}
		}
	}
	return n
}
func (f frame) empty(p image.Point, pitch int) bool {
	for dx := -3; dx <= 3; dx++ {
		for dy := -3; dy <= 3; dy++ {
			if f.plus(p.Add(image.Pt(dx, dy)), pitch) {
				return true
			}
		}
	}
	return false
}
func (f frame) readGrid(g grid) trunkView { return f.readPanel(g, 7) }
func (f frame) readPanel(g grid, nslots int) trunkView {
	var v trunkView
	// The Cancel bar becomes pale pink as progress advances.
	for x := 24; x <= 264; x += 16 {
		p := g.at(x, 178)
		r, b, c := f.color(p.X, p.Y)
		if r > 150 && r > b+40 && r > c+35 {
			v.red++
		}
	}
	if v.red >= 9 {
		return v
	}
	withdrawal := f.withdrawal(g)
	best := 0
	for _, top := range []int{4, 3} {
		var probe trunkView
		n := 0
		for i := 0; i < nslots; i++ {
			p := g.position(i, top)
			if nslots < 7 {
				p = g.at(120+(i-nslots/2)*80, 80)
			}
			probe.centers[i] = p
			if f.search(grid{p, g.pitch}, 0, 0, 4, stored, 36, func(a grid) bool { return f.carton(a.origin, g.pitch) }) {
				probe.cells[i] = packed
				n++
			} else if f.empty(p, g.pitch) {
				probe.cells[i] = vacant
				n++
			}
			if f.outline(p, g.pitch) {
				probe.selected = i + 1
				if withdrawal && (nslots == 1 || probe.cells[i] == unknown) {
					if probe.cells[i] == unknown {
						n++
					}
					probe.cells[i] = packed
				}
			}
		}
		if n > best {
			v = probe
			best = n
		}
		if nslots < 7 {
			break
		}
	}
	if withdrawal {
		v.takeOut = true
		v.backpack = true
		return v
	}
	if best < min(nslots, 5) {
		return v
	}
	v.backpack = f.search(g, 10, 139, 6, headerText, 52, func(a grid) bool { return f.ink(a, -13, -6, 48, 13) > 48 })
	if !v.backpack {
		return v
	}
	for i := 0; i < 4; i++ {
		x := 6 + 63*i
		if f.search(g, x, 186, 6, icon, 34, f.hasBox) {
			v.box = g.at(x, 181)
			break
		}
		if f.search(g, x, 186, 6, icon, 41, f.boxColors) {
			v.uncertain = true
		}
	}
	return v
}

// One slot at a wheel or a row of three under the hood. In both layouts
// the backpack starts directly below the last row.
func (f frame) smallGrid(base float64, n int) (grid, bool) {
	pitch := int(math.Round(base * 79))
	for y := f.h / 6; y < 3*f.h/4; y++ {
		for x := f.w / 5; x < 4*f.w/5; x++ {
			p := image.Pt(x, y)
			if !f.gray(p) || !f.plus(p, pitch) {
				continue
			}
			c := grid{p, pitch}
			if f.ink(c, -14, 21, 29, 12) < 30 {
				continue
			}
			for i := 0; i < n; i++ {
				g := grid{c.at(-120+(n/2-i)*80, -80), pitch}
				v := f.readPanel(g, n)
				if n == 1 && !f.wheel(c) && !(v.backpack && v.selected == 1 && f.isolated(c)) {
					continue
				}
				ok := true
				for i := 0; i < n; i++ {
					if v.cells[i] == unknown {
						ok = false
					}
				}
				if ok {
					return g, true
				}
			}
		}
	}
	return grid{}, false
}

// An unselected wheel has a dim plus on the blue wheel highlight.
func (f frame) wheel(c grid) bool {
	hits := 0
	for _, offset := range []image.Point{{-47, 0}, {47, 0}, {0, -47}, {0, 47}, {-45, -45}, {45, -45}} {
		p := c.at(offset.X, offset.Y)
		r, g, b := f.color(p.X, p.Y)
		if b > 105 && b > r+45 && b > g+22 {
			hits++
		}
	}
	return hits >= 3
}

func (f frame) panelGrid(scale float64, n int) (grid, bool) {
	var g grid
	var ok bool
	if n == 1 {
		if selected, found := f.withdrawalWheel(int(math.Round(scale * 79))); found {
			return selected, true
		}
	}
	if n == 7 {
		g, ok = f.findGrid(scale)
	} else {
		g, ok = f.smallGrid(scale, n)
	}
	if ok {
		return g, true
	}
	// A full panel has no plus icons. Locate the red badge of the first
	// stored box, then require the complete layout of matching boxes.
	pitch := int(math.Round(79 * scale))
	for y := f.h / 7; y < 3*f.h/4; y += 2 {
		for x := f.w / 8; x < 4*f.w/5; x += 2 {
			r, b, c := f.color(x, y)
			if r < 165 || r < 2*b || r < 2*c {
				continue
			}
			badge := grid{image.Pt(x, y), pitch}
			first := grid{badge.at(-20, 16), pitch}
			if !f.carton(first.origin, pitch) {
				continue
			}
			g = grid{first.at(-120+(n/2)*80, -80), pitch}
			if n == 7 {
				g = first
			}
			if n == 1 && !f.wheel(first) {
				continue
			}
			v := f.readPanel(g, n)
			full := true
			for _, s := range v.cells[:n] {
				if s != packed {
					full = false
					break
				}
			}
			if full {
				return g, true
			}
		}
	}
	return grid{}, false
}
