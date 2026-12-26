package main

import "math"

// A red badge is a hint only. Never infer a claim or click a reward.
func (f frame) winter() string {
	base := math.Min(float64(f.w)/1920, float64(f.h)/1080)
	for step := 0; step <= 30; step++ {
		d := float64((step+1)/2) * .02
		if step%2 == 1 {
			d = -d
		}
		s := base * (1 + d)
		l := layout{f, float64(f.w) / 2, float64(f.h) / 2, s}
		if l.check(391, -220, red) && l.check(411, -202, red) && l.count(394, -218, 15, 16, 1, white) > 8 && l.count(-224, -221, 230, 25, 2, cream) > 48 && l.check(-392, -102, red) && l.check(-392, 69, red) && l.check(-269, -49, red) && l.check(-269, 99, red) {
			return "Зимний пропуск открыт"
		}
	}
	for step := 0; step <= 30; step++ {
		s := base * (.7 + .02*float64(step))
		l := layout{f, 0, 0, s}
		if l.count(49, 98, 19, 18, 1, orange) < 24 || l.count(4, 172, 110, 15, 2, white) < 45 || l.count(33, 118, 51, 50, 2, orange) < 14 {
			continue
		}
		green := 0
		for y := 117; y < 170; y += 2 {
			for x := 34; x < 85; x += 2 {
				r, g, b := f.color(int(float64(x)*s), int(float64(y)*s))
				if g > 65 && g > r+20 && g > b+16 {
					green++
				}
			}
		}
		if green < 60 {
			continue
		}
		// Ignore the ornaments inside the tree. Require a solid square near it.
		for y := 91; y <= 165; y += 2 {
			for x := 15; x <= 96; x += 2 {
				if x > 25 && x < 83 && y > 110 {
					continue
				}
				if l.check(x, y, red) && l.count(x, y, 7, 7, 1, red) >= 44 {
					return "Метка у ёлки"
				}
			}
		}
	}
	return ""
}
