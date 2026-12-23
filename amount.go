package main

import "math/bits"

// A fixed 9x13 binary glyph, normalised after separating green columns.
type digit [13]uint16

var numerals = [][10]digit{
	{
		{56, 252, 238, 454, 455, 455, 455, 455, 455, 454, 238, 254, 124},
		{480, 496, 508, 510, 484, 480, 480, 480, 480, 480, 480, 480, 480},
		{124, 254, 238, 448, 448, 224, 224, 112, 56, 28, 14, 511, 511},
		{124, 254, 230, 192, 192, 120, 124, 248, 448, 448, 481, 255, 126},
		{224, 240, 240, 248, 248, 236, 230, 230, 511, 511, 224, 96, 224},
		{254, 254, 6, 6, 7, 127, 254, 448, 448, 448, 227, 255, 63},
		{240, 252, 30, 6, 6, 255, 511, 455, 455, 455, 462, 254, 120},
		{511, 511, 448, 192, 224, 96, 112, 112, 56, 56, 24, 28, 28},
		{120, 254, 238, 454, 206, 124, 124, 254, 455, 455, 455, 254, 124},
		{56, 254, 238, 455, 455, 455, 511, 510, 472, 192, 224, 126, 62},
	},
	{
		{60, 126, 238, 199, 455, 455, 455, 455, 455, 199, 238, 126, 60},
		{62, 63, 59, 56, 56, 56, 56, 56, 56, 56, 56, 511, 511},
		{126, 255, 483, 448, 448, 224, 240, 120, 60, 30, 255, 511, 511},
		{126, 255, 480, 448, 224, 124, 124, 240, 448, 448, 483, 255, 126},
		{112, 120, 120, 124, 108, 102, 102, 99, 511, 511, 240, 96, 96},
		{254, 254, 126, 6, 62, 254, 254, 480, 448, 448, 227, 255, 126},
		{248, 252, 142, 6, 7, 255, 511, 463, 455, 454, 462, 252, 120},
		{511, 511, 511, 224, 224, 112, 112, 112, 56, 56, 28, 28, 28},
		{124, 254, 494, 454, 206, 124, 252, 454, 455, 455, 463, 254, 124},
		{60, 126, 231, 199, 455, 455, 510, 510, 448, 192, 226, 126, 62},
	},
	{
		{124, 254, 206, 454, 455, 455, 455, 455, 455, 454, 206, 252, 120},
		{56, 62, 63, 57, 56, 56, 56, 56, 56, 56, 56, 511, 511},
		{124, 254, 462, 454, 448, 224, 240, 120, 28, 14, 14, 511, 511},
		{124, 254, 455, 455, 448, 240, 120, 240, 448, 455, 455, 254, 124},
		{96, 112, 120, 120, 108, 108, 102, 98, 511, 511, 224, 96, 96},
		{254, 254, 6, 6, 54, 254, 238, 448, 448, 448, 199, 254, 124},
		{120, 252, 206, 6, 7, 255, 511, 455, 455, 454, 462, 252, 120},
		{511, 511, 448, 192, 96, 112, 48, 56, 24, 28, 28, 28, 28},
		{124, 254, 198, 199, 198, 124, 124, 198, 455, 455, 455, 254, 124},
		{124, 254, 199, 455, 455, 455, 510, 508, 448, 448, 230, 254, 124},
	},
}

func (l layout) amount() (int, bool) {
	x0, y0 := int(l.x+93*l.s), int(l.y+344*l.s)
	w, h := int(108*l.s), int(36*l.s)
	if w < 56 || h < 14 {
		return 0, false
	}
	green := func(x, y int) bool {
		r, g, b := l.color(x0+x, y0+y)
		return g > 130 && g > r+30 && g > b+35
	}
	left, top, bottom := -1, h, -1
	currency := false
	value, digits, comma := 0, 0, -1
	for x := 0; x <= w; x++ {
		ink := false
		for y := 0; y < h && x < w; y++ {
			if green(x, y) {
				if left < 0 {
					left = x
				}
				top = min(top, y)
				bottom = max(bottom, y)
				ink = true
			}
		}
		if ink || left < 0 {
			continue
		}
		dx, dy := x-left, bottom-top+1
		if left == 0 || x == w || top == 0 || bottom == h-1 {
			return 0, false
		}
		if float64(dy) >= 11*l.s {
			if !currency {
				currency = true
			} else {
				if float64(dx) > 15*l.s || float64(dx) < 3*l.s {
					return 0, false
				}
				var d digit
				for j := 0; j < 13; j++ {
					for i := 0; i < 9; i++ {
						if green(left+(2*i+1)*dx/18, top+(2*j+1)*dy/26) {
							d[j] |= 1 << i
						}
					}
				}
				best, next, n := 118, 118, -1
				for num := 0; num <= 9; num++ {
					score := 118
					for _, font := range numerals {
						dist := 0
						for row, v := range d {
							dist += bits.OnesCount16(v ^ font[num][row])
						}
						score = min(score, dist)
					}
					if num == 1 && float64(dx)/float64(dy) < 0.48 {
						score = 0
					}
					if score < best {
						next, best, n = best, score, num
					} else if score < next {
						next = score
					}
				}
				if best > 29 || next-best < 3 {
					return 0, false
				}
				value = value*10 + n
				digits++
			}
		} else if float64(dy) >= 3*l.s {
			if comma >= 0 || digits < 1 {
				return 0, false
			}
			comma = digits
		}
		left, top, bottom = -1, h, -1
	}
	return value, currency && digits >= 1 && digits <= 5 && (comma < 0 && digits <= 3 || comma > 0 && digits-comma == 3)
}

// Record only the white lettering between the licence and the offer row.
type reply [24]uint64

func (l layout) message() reply {
	var a reply
	for y := 0; y < 24; y++ {
		for x := 0; x < 64; x++ {
			if l.count(26+x*6, 302+y, 6, 1, 1, white) >= 2 {
				a[y] |= 1 << x
			}
		}
	}
	return a
}
func (a reply) different(b reply) bool {
	count, delta := 0, 0
	for i, v := range a {
		count += bits.OnesCount64(v)
		delta += bits.OnesCount64(v ^ b[i])
	}
	return count > 40 && delta > 160
}
