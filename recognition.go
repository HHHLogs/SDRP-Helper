package main

import (
	"image"
	"math"
	"strconv"
)

// Sample only the visible layout. Coordinates refer to the 1920x1080 references.
// Use the same byte order for screenshots in tests and the native BGRA buffer.
type frame struct {
	pixels []byte
	w, h   int
}

func (f frame) color(x, y int) (int, int, int) {
	if x < 0 || y < 0 || x >= f.w || y >= f.h {
		return 0, 0, 0
	}
	i := (y*f.w + x) * 4
	return int(f.pixels[i+2]), int(f.pixels[i+1]), int(f.pixels[i])
}

type layout struct {
	frame
	x, y, s float64
}
type tint int

const (
	white tint = iota
	dark
	red
	orange
	cream
)

func (l layout) check(x, y int, c tint) bool {
	r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+float64(y)*l.s))
	switch c {
	case white:
		return min(r, g, b) > 185
	case dark:
		return max(r, g, b) < 125
	case red:
		return r > 135 && r > g*2 && r > b*2
	case orange:
		return r > 175 && g > 85 && g < 220 && b < 115 && r > b*2
	case cream:
		return r > 195 && g > 160 && b > 120
	}
	return false
}
func (l layout) count(x, y, w, h, step int, c tint) int {
	n := 0
	for j := 0; j < h; j += step {
		for i := 0; i < w; i += step {
			if l.check(x+i, y+j, c) {
				n++
			}
		}
	}
	return n
}

var slots = []image.Point{{45, 182}, {115, 142}, {218, 142}, {279, 182}, {221, 252}, {113, 252}}

func (l layout) vehicle() string { return l.vehicleHover(0) }

// Only used on the previously validated layout during a glide. The hovered
// disc can be obscured by the hand cursor. Keep all other anchors mandatory.
func (l layout) vehicleHover(hover int) string {
	if !l.check(282, 42, red) || !l.check(302, 56, red) || !l.check(178, 196, dark) && !l.check(195, 191, dark) {
		return ""
	}
	for i, p := range slots {
		if i+1 == hover {
			continue
		}
		if !l.check(p.X, p.Y, white) || !l.check(p.X-12, p.Y, dark) {
			return ""
		}
	}
	if l.count(62, 35, 180, 17, 2, white) < 50 {
		return ""
	}
	best, index := 0, 0
	for i, p := range slots {
		score := 0
		for j := 0; j < 24; j++ {
			a := float64(j) * math.Pi / 12
			for r := 17; r <= 25; r++ {
				if l.check(p.X+int(math.Round(float64(r)*math.Cos(a))), p.Y+int(math.Round(float64(r)*math.Sin(a))), orange) {
					score++
					break
				}
			}
		}
		if score > best {
			best, index = score, i+1
		}
	}
	if best >= 10 {
		return "Выбран отсек " + strconv.Itoa(index)
	}
	return "Меню отсеков"
}
func (l layout) challenge() string {
	if !l.check(24, 79, dark) || !l.check(261, 30, dark) || !l.check(275, 108, dark) {
		return ""
	}
	// Both ends of the progress track can change colour.
	for _, x := range []int{45, 95, 145, 195, 245} {
		r, g, b := l.color(int(l.x+float64(x)*l.s), int(l.y+129*l.s))
		if max(r, g) < 115 || max(r, g) < b+45 {
			return ""
		}
	}
	if l.count(28, 21, 78, 18, 2, white) < 25 || l.count(74, 44, 59, 63, 2, white) < 37 || l.count(92, 59, 23, 31, 2, white) < 4 {
		return ""
	}
	return "Активная клавиша"
}
func (l layout) offer() string {
	if !l.check(87, 381, dark) || !l.check(163, 382, dark) {
		return ""
	}
	for _, p := range []image.Point{{45, 72}, {173, 79}, {368, 87}, {228, 152}, {295, 213}, {50, 244}} {
		if !l.check(p.X, p.Y, cream) {
			return ""
		}
	}
	if !l.check(302, 356, red) || !l.check(372, 377, red) {
		if l.grayRaise() {
			return "Raise"
		}
		return ""
	}
	if l.count(38, 350, 55, 37, 2, white) < 3 || l.count(213, 353, 38, 27, 2, white) < 6 || l.count(302, 349, 82, 35, 2, white) < 16 {
		return ""
	}
	return "Предложение суммы"
}
func recognize(f frame, id string) string {
	_, state := locate(f, id)
	return state
}
func locate(f frame, id string) (layout, string) {
	if (id == "fuel" || id == "garage" || id == "storage") && f.w >= 480 && f.h >= 270 {
		return f.vehicleMenu(id)
	}
	if f.w < 480 || f.h < 270 {
		return layout{}, ""
	}
	base := math.Min(float64(f.w)/1920, float64(f.h)/1080)
	// A maximized Roblox client can retain the full-width UI scale when
	// Windows reserves space for the title bar and taskbar.
	if id == "cargo" && float64(f.w)/1920 > base && float64(f.w)/1920 <= base*1.12 {
		s := float64(f.w) / 1920
		for _, dx := range []float64{0, -1, 1, -2, 2, -3, 3} {
			for _, dy := range []float64{0, 1, -1, 2, -2, 4, -4, 6, -6, 8, -8, 10, -10, 12, -12} {
				l := layout{f, float64(f.w) - 340*s + dx, float64(f.h)/2 - 160*s + dy, s}
				if state := l.vehicle(); state != "" {
					return l, state
				}
			}
		}
	}
	// Game UI may scale separately from resolution. Search near the menu's
	// normal anchor and slightly above/below it for windowed mode.
	for _, factor := range []float64{1, .98, 1.02, .96, 1.04, .94, 1.06, .92, 1.08, .90, 1.10, .88, 1.12, .86, 1.14, .84, 1.16, .82, 1.18, .80, 1.20, .78, 1.22, .76, 1.24, .75, 1.25, 1.28, 1.30, 1.32, 1.34, 1.36, 1.38, 1.40, 1.42, 1.44, 1.46, 1.48, 1.50} {
		s := base * factor
		x, y := float64(f.w)/2, float64(f.h)/2
		var detect func(layout) string
		switch id {
		case "free":
			x -= 160 * s
			y += 5 * s
			detect = layout.challenge
		case "border":
			x -= 218 * s
			y -= 218 * s
			detect = layout.offer
		case "cargo":
			x = float64(f.w) - 340*s
			y -= 160 * s
			detect = layout.vehicle
		default:
			return layout{}, ""
		}
		for dy := 0; dy <= 36; dy += 2 {
			for dx := 0; dx <= 16; dx += 2 {
				for _, sign := range []image.Point{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
					if dx == 0 && sign.X < 0 || dy == 0 && sign.Y < 0 {
						continue
					}
					l := layout{f, x + float64(sign.X*dx)*s, y + float64(sign.Y*dy)*s, s}
					if state := detect(l); state != "" {
						return l, state
					}
				}
			}
		}
	}
	if id == "border" {
		return f.findOffer()
	}
	return layout{}, ""
}
