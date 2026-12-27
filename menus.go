package main

import (
	"fmt"
	"math"
)

// Offset from the centre of the 1920 × 1080 reference. The spawner is
// centred, while the pump is anchored above the bottom instrument cluster.
func (f frame) vehicleMenu(id string) (layout, string) {
	base := math.Min(float64(f.w)/1920, float64(f.h)/1080)
	for step := 0; step <= 40; step++ {
		delta := float64((step+1)/2) * .02
		if step%2 == 1 {
			delta = -delta
		}
		scale := base * (1 + delta)
		l := layout{f, float64(f.w) / 2, float64(f.h) / 2, scale}
		if id == "storage" {
			if l.armory() {
				return l, l.lockerSize()
			}
			continue
		}
		if id == "garage" {
			if l.spawner() {
				return l, "Гараж открыт"
			}
			continue
		}
		for _, anchor := range []float64{float64(f.h) - 295*scale, float64(f.h)/2 + 245*scale} {
			for _, dy := range []int{0, -2, 2, -4, 4, -6, 6, -8, 8} {
				l.y = anchor + scale*float64(dy)
				if level, ok := l.gauge(); ok {
					return l, fmt.Sprintf("Топливо ≈ %d%%", level)
				}
			}
		}
	}
	return layout{}, ""
}
func (l layout) greenAt(x, y int) bool {
	r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
	return g > 124 && g > r+45 && g > b+40
}
func (l layout) spawner() bool {
	if !l.check(363, -316, red) || !l.check(386, -302, red) || !l.greenAt(224, -317) || !l.greenAt(332, -302) {
		return false
	}
	if l.count(366, -318, 16, 16, 1, white) < 9 || l.count(-338, -319, 190, 20, 2, white) < 70 {
		return false
	}
	if !l.check(177, -311, dark) || !l.check(65, -317, dark) {
		return false
	}
	// Three independent title strips, including the side opposite the star.
	for _, x := range []int{-390, -129, 132} {
		if !l.check(x+178, -111, dark) || l.count(x, -118, 150, 18, 2, white) < 12 {
			return false
		}
	}
	return true
}
func (l layout) gauge() (int, bool) {
	if !l.greenAt(-39, 31) || !l.greenAt(39, 31) || l.count(-39, 32, 78, 14, 1, white) < 38 {
		return 0, false
	}
	return l.fuelBar()
}
func (l layout) fuelBar() (int, bool) {
	if !l.check(-114, 1, dark) || !l.check(114, 1, dark) {
		return 0, false
	}
	if l.count(-14, -52, 28, 31, 1, white) < 100 {
		return 0, false
	}
	// Use several rows to tolerate the black amount caption over the bar.
	last, first, valid := -93, 93, 0
	for x := -90; x <= 90; x++ {
		green, bright := 0, 0
		for _, y := range []int{-5, -3, 0, 3, 5} {
			if l.greenAt(x, y) {
				green++
			} else if l.check(x, y, white) {
				bright++
			}
		}
		if green+bright >= 2 {
			valid++
		}
		if green >= 2 {
			last = x
			first = min(first, x)
		}
	}
	if valid < 153 || first > -84 && last > -93 {
		return 0, false
	}
	if last >= 89 {
		return 100, true
	}
	return ((last+94)*100 + 93) / 186, true
}

func (l layout) armory() bool {
	return l.check(264, -218, red) && l.check(286, -201, red) &&
		l.count(268, -216, 15, 16, 1, white) > 9 &&
		l.count(-250, -216, 80, 18, 1, white) > 85 &&
		l.count(-292, -175, 51, 17, 1, white) > 38 &&
		l.count(-292, 91, 68, 17, 1, white) > 48 &&
		l.check(80, -159, dark) && l.check(277, 118, dark) &&
		l.check(83, 62, dark) && l.check(273, 64, dark)
}

// Sample the slot corners away from diagonal icons. Don't infer occupancy.
func (l layout) lockerSize() string {
	rows := 0
	for row := 1; row < 4; row++ {
		slots := 0
		for col := 0; col < 6; col++ {
			hits := 0
			for _, offset := range [][2]int{{-15, -15}, {15, 15}, {-12, -17}, {12, 17}} {
				x, y := -265+56*col+offset[0], -123+56*row+offset[1]
				r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
				if r > 88 && r < 163 && b >= r+3 && b < r+34 && g >= r-6 && g <= r+18 {
					hits++
				}
			}
			if hits >= 2 {
				slots++
			}
		}
		if slots >= 5 {
			rows++
		} else if slots >= 2 {
			return "Хранилище открыто"
		}
	}
	if rows == 3 {
		return "Шкаф · 24 места"
	}
	if rows == 0 {
		return "Шкаф · 6 мест"
	}
	return "Хранилище открыто"
}
