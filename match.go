package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
)

// UI-only crops at 1920x1080 from the supplied recording.
//
//go:embed templates/box.png
var boxPNG []byte

//go:embed templates/backpack.png
var bagPNG []byte

//go:embed templates/full.png
var fullPNG []byte

type sample struct{ x, y, r, g, b int }
type pattern []sample

func samples(raw []byte, step, top, bottom int) pattern {
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	var out pattern
	for y := top; y < min(bottom, h); y += step {
		for x := 1; x < w; x += step {
			r, g, b, _ := im.At(x, y).RGBA()
			out = append(out, sample{x - w/2, y - h/2, int(r >> 8), int(g >> 8), int(b >> 8)})
		}
	}
	return out
}

var (
	icon       = samples(boxPNG, 3, 1, 39)
	caption    = samples(boxPNG, 1, 41, 51)
	headerText = samples(bagPNG, 2, 1, 14)
	stored     = samples(fullPNG, 3, 1, 46)
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func (f frame) matches(g grid, pat pattern, tolerance int) bool {
	budget := tolerance * len(pat) * 3
	for _, s := range pat {
		p := g.at(s.x, s.y)
		r, green, b := f.color(p.X, p.Y)
		budget -= abs(r-s.r) + abs(green-s.g) + abs(b-s.b)
		if budget < 0 {
			return false
		}
	}
	return true
}
func (f frame) search(g grid, x, y, r int, pat pattern, limit int, verify func(grid) bool) bool {
	c := g.at(x, y)
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			at := grid{c.Add(image.Pt(dx, dy)), g.pitch}
			if f.matches(at, pat, limit) && (verify == nil || verify(at)) {
				return true
			}
		}
	}
	return false
}
func (f frame) hasBox(g grid) bool { return f.boxColors(g) && f.matches(g, caption, 54) }
func (f frame) boxColors(g grid) bool {
	// Check both the lid and the dark base before comparing the label.
	bright, shadow := 0, 0
	for y := -20; y <= 10; y += 3 {
		for x := -10; x <= 6; x += 3 {
			p := g.at(x, y)
			r, gr, b := f.color(p.X, p.Y)
			if y < -6 && r > 130 && gr > 114 && r > b+14 {
				bright++
			}
			if y >= 0 && r < 151 && gr < 151 {
				shadow++
			}
		}
	}
	return bright >= 12 && shadow >= 4
}
