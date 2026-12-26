package main

import "image"

func (f frame) cyanButton(p image.Point) bool {
	r, g, b := f.color(p.X, p.Y)
	return b > 175 && g > 120 && b > r+85 && g > r+60 && b >= g
}

// Backpack has two very different actions. Recognize the wide cyan withdrawal
// control by its rails, label, download glyph and red Contraband heading.
func (f frame) withdrawal(g grid) bool {
	hits := 0
	for _, y := range []int{171, 193} {
		for x := 0; x <= 240; x += 20 {
			if f.cyanButton(g.at(x, y)) {
				hits++
			}
		}
	}
	if hits < 20 {
		return false
	}
	// Count white ink independently of the cyan background.
	if f.ink(g, 42, 174, 156, 17) < 42 || f.ink(g, -12, 172, 29, 21) < 8 {
		return false
	}
	red := 0
	for y := 132; y <= 146; y++ {
		for x := 185; x <= 260; x += 2 {
			p := g.at(x, y)
			r, g, b := f.color(p.X, p.Y)
			if r > 145 && r > g+55 && r > b+45 {
				red++
			}
		}
	}
	return red >= 6
}

// A wall can obscure the blue wheel halo. Locate a selected single slot
// relative to the withdrawal button instead of depending on the car texture.
func (f frame) withdrawalWheel(pitch int) (grid, bool) {
	width := pitch * 284 / 80
	for y := f.h / 5; y < 7*f.h/8; y += max(2, pitch/13) {
		for x := f.w / 8; x < 4*f.w/5; x += 4 {
			if !f.cyanButton(image.Pt(x, y)) {
				continue
			}
			left := x
			for x < f.w && f.cyanButton(image.Pt(x, y)) {
				x++
			}
			if abs(x-left-width) > max(9, width/20) {
				continue
			}
			cx := (left + x) / 2
			top := y
			for top > 0 && y-top < pitch/2 && f.cyanButton(image.Pt(cx-pitch, top-1)) {
				top--
			}
			c := grid{image.Pt(cx, top-85*pitch/80), pitch}
			g := grid{c.at(-120, -80), pitch}
			if f.withdrawal(g) && f.outline(c.origin, pitch) && !f.empty(c.origin, pitch) && f.isolated(c) {
				return g, true
			}
		}
	}
	return grid{}, false
}

func (f frame) isolated(c grid) bool {
	for _, dx := range []int{-80, 80} {
		p := c.at(dx, 0)
		if f.empty(p, c.pitch) || f.search(grid{p, c.pitch}, 0, 0, 4, stored, 36, nil) {
			return false
		}
	}
	return true
}
