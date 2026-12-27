package main

// The licence can tilt and move independently of the fixed offer controls.
// Search for the red offer button and verify both signs and the green digits.
func (f frame) findOffer() (layout, string) {
	for y := f.h / 3; y < 9*f.h/10; y += 3 {
		start := 0
		for x := f.w / 3; x < 4*f.w/5; x++ {
			r, g, b := f.color(x, y)
			if r > 135 && r > 2*g && r > 2*b {
				if start == 0 {
					start = x
				}
				continue
			}
			if start == 0 {
				continue
			}
			width := x - start
			left := start
			start = 0
			if width < 50 || width > f.w/5 {
				continue
			}
			for _, nominal := range []int{128, 124, 132, 120, 136} {
				s := float64(width) / float64(nominal)
				for off := -20; off <= 20; off += 3 {
					l := layout{f, float64(left) - 265*s, float64(y) - (367+float64(off))*s, s}
					if l.controls() {
						return l, "Предложение суммы"
					}
				}
			}
		}
	}
	return layout{}, ""
}
func (l layout) controls() bool {
	if (!l.check(282, 354, red) && l.count(296, 355, 9, 22, 2, red) < 22) || !l.check(382, 376, red) || !l.check(80, 378, dark) || !l.check(216, 380, dark) {
		return false
	}
	return l.count(302, 349, 82, 35, 2, white) >= 16 && l.signsAndAmount()
}
func (l layout) signsAndAmount() bool {
	if l.count(54, 361, 20, 12, 1, white) < 5 || l.count(222, 357, 20, 20, 1, white) < 10 {
		return false
	}
	n := 0
	for x := 110; x < 193; x += 2 {
		for y := 351; y < 375; y += 2 {
			r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
			if g > 120 && g > r+25 && g > b+25 {
				n++
			}
		}
	}
	return n >= 8
}

// A signature verifies a visual change without guessing the amount.
func (l layout) digitMask() string {
	var out [84 * 26]byte
	for i := range out {
		r, g, b := l.color(int(l.x+float64(108+i%84)*l.s), int(l.y+float64(350+i/84)*l.s))
		if g > 115 && g > r+20 && g > b+20 {
			out[i] = '1'
		} else {
			out[i] = '0'
		}
	}
	return string(out[:])
}

// The inactive Raise button is neutral grey. Require both sides, the
// caption, the two signs and the green amount, not just a grey rectangle.
func (l layout) grayRaise() bool {
	hits := 0
	for _, x := range []int{270, 276, 285, 362, 375, 386} {
		for _, y := range []int{351, 359, 375, 382} {
			r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
			if min(r, g, b) > 32 && max(r, g, b) < 212 && max(r, g, b)-min(r, g, b) < 36 {
				hits++
			}
		}
	}
	if hits < 12 {
		return false
	}
	letters := 0
	for x := 303; x < 380; x += 2 {
		for y := 355; y < 379; y += 2 {
			r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
			if min(r, g, b) > 148 && max(r, g, b)-min(r, g, b) < 35 {
				letters++
			}
		}
	}
	return letters >= 16 && l.signsAndAmount()
}

// The green approval spans the licence, including the frame on which
// the offer controls have not yet disappeared. Anchor to the last valid row.
func (l layout) approved() bool {
	if l.s <= 0 {
		return false
	}
	columns, total := 0, 0
	for x := 60; x < 380; x += 5 {
		hits := 0
		for y := 50; y < 280; y += 5 {
			r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
			if g > 45 && g > r+27 && g > b+24 && g < 185 {
				hits++
			}
		}
		if hits >= 3 {
			columns++
		}
		total += hits
	}
	return columns >= 42 && total >= 320
}

// The licence is animated independently. Measure the distance between the
// minus and plus glyphs to recover the exact scale of the stationary row.
func (l layout) alignOffer() (layout, bool) {
	if l.s <= 0 {
		return layout{}, false
	}
	sign := func(x int) (int, int, bool) {
		c := l.atXY(x, 367)
		radius := int(20 * l.s)
		whiteAt := func(a, b int) bool {
			r, g, bv := l.color(a, b)
			return min(r, g, bv) > 160 && max(r, g, bv)-min(r, g, bv) < 45
		}
		width, cx, cy := 0, 0, 0
		for y := c.Y - radius*2/3; y <= c.Y+radius*2/3; y++ {
			run := 0
			for i := c.X - 2*radius; i <= c.X+2*radius; i++ {
				if whiteAt(i, y) {
					run++
					continue
				}
				if run > width && float64(run) <= 17*l.s && float64(run) >= 5*l.s {
					mid := i - run/2
					if (x == 64 && !whiteAt(mid, y-int(4*l.s)) && !whiteAt(mid, y+int(4*l.s)) || x == 232 && whiteAt(mid, y+int(3*l.s))) && !whiteAt(mid, y-int(9*l.s)) && !whiteAt(mid, y+int(9*l.s)) {
						width, cx, cy = run, mid, y
					}
				}
				run = 0
			}
		}
		if width == 0 {
			return 0, 0, false
		}
		top, bottom := cy, cy
		for top > cy-radius && whiteAt(cx, top-1) {
			top--
		}
		for bottom < cy+radius && whiteAt(cx, bottom+1) {
			bottom++
		}
		return cx, (top + bottom) / 2, true
	}
	a, y, ok := sign(64)
	b, z, ok2 := sign(232)
	s := float64(b-a) / 168
	if !ok || !ok2 || abs(y-z) > int(5*l.s) || s < l.s*.8 || s > l.s*1.2 {
		return layout{}, false
	}
	row := layout{l.frame, float64(a) - 64*s, float64(y+z)/2 - 367*s, s}
	return row, row.controls() || row.grayRaise()
}
