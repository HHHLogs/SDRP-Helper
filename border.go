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
	if !l.check(282, 354, red) || !l.check(382, 376, red) || !l.check(80, 378, dark) || !l.check(216, 380, dark) {
		return false
	}
	if l.count(54, 361, 20, 12, 1, white) < 5 || l.count(222, 357, 20, 20, 1, white) < 10 || l.count(302, 349, 82, 35, 2, white) < 16 {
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
