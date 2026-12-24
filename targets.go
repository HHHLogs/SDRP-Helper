package main

import (
	"image"
	"math/bits"
	"strconv"
	"strings"
)

// Each action has a fixed target in the matched panel, never an arbitrary
// screen coordinate supplied by the renderer.
type target struct {
	point       image.Point
	key         byte
	beforeClick func() string
}

func resolve(l layout, id, action string) (target, bool) {
	var p image.Point
	switch id {
	case "cargo":
		n, e := strconv.Atoi(action)
		if e != nil || n < 1 || n > len(slots) {
			return target{}, false
		}
		p = slots[n-1]
		if !l.check(p.X, p.Y, white) {
			return target{}, false
		}
	case "border":
		switch action {
		case "plus":
			p = image.Pt(232, 366)
		case "minus":
			p = image.Pt(64, 367)
		case "offer":
			p = image.Pt(325, 367)
		default:
			return target{}, false
		}
	case "free":
		if action != "letter" {
			return target{}, false
		}
		key := letter(l)
		return target{key: key}, key != 0
	default:
		return target{}, false
	}
	return target{point: image.Pt(int(l.x+float64(p.X)*l.s), int(l.y+float64(p.Y)*l.s))}, true
}

// Five columns per row, seven rows. Compare the isolated white glyph with
// all letters; reject weak matches and ambiguous results.
var alphabet = [][7]uint8{
	{14, 17, 17, 31, 17, 17, 17}, {30, 17, 17, 30, 17, 17, 30}, {15, 16, 16, 16, 16, 16, 15},
	{30, 17, 17, 17, 17, 17, 30}, {31, 24, 24, 30, 24, 24, 31}, {31, 16, 16, 30, 16, 16, 16},
	{15, 16, 16, 23, 17, 17, 15}, {17, 17, 17, 31, 17, 17, 17}, {31, 4, 4, 4, 4, 4, 31},
	{1, 1, 1, 1, 1, 17, 14}, {17, 18, 20, 24, 20, 18, 17}, {16, 16, 16, 16, 16, 16, 31},
	{17, 27, 21, 21, 17, 17, 17}, {17, 25, 25, 21, 19, 19, 17}, {14, 17, 17, 17, 17, 17, 14},
	{30, 17, 17, 30, 16, 16, 16}, {14, 17, 17, 17, 21, 18, 13}, {30, 17, 17, 30, 20, 18, 17},
	{15, 16, 16, 14, 1, 1, 30}, {31, 4, 4, 4, 4, 4, 4}, {17, 17, 17, 17, 17, 17, 14},
	{17, 17, 17, 17, 10, 10, 4}, {17, 17, 17, 21, 21, 27, 17}, {17, 17, 10, 4, 10, 17, 17},
	{17, 17, 10, 4, 4, 4, 4}, {31, 1, 2, 4, 8, 16, 31},
}

func letter(l layout) byte {
	box := image.Rectangle{}
	for y := 59; y <= 92; y++ {
		for x := 87; x <= 119; x++ {
			if l.check(x, y, white) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Dy() < 11 || box.Dy() > 25 || box.Dx() < 3 || box.Dx() > 25 {
		return 0
	}
	if box.Dx()*4 < box.Dy() {
		return 'I'
	}
	var sample [7]uint8
	for y := range sample {
		for x := 0; x < 5; x++ {
			if l.check(box.Min.X+(2*x+1)*box.Dx()/10, box.Min.Y+(2*y+1)*box.Dy()/14, white) {
				sample[y] |= 16 >> x
			}
		}
	}
	best, next, match := 36, 36, byte(0)
	for i, a := range alphabet {
		score := 0
		for j, v := range a {
			score += bits.OnesCount8(v ^ sample[j])
		}
		if score < best {
			next, best, match = best, score, byte('A'+i)
		} else if score < next {
			next = score
		}
	}
	if best > 6 || next-best < 2 {
		return 0
	}
	return match
}
func validAction(id, action string) bool {
	return (id == "free" && action == "letter") || (id == "border" && (action == "plus" || action == "minus" || action == "offer")) || (id == "cargo" && len(action) == 1 && strings.Contains("123456", action))
}
