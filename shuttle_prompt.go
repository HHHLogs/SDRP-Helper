package main

import (
	"image"
	"strings"
)

// Roblox ProximityPrompt: locate the white keycap before examining its
// moving action caption. Reject ordinary white rectangles and duplicate hits.
func (f frame) promptKeys() []image.Point {
	var hits []image.Point
	lit := func(x, y int) bool {
		r, g, b := f.color(x, y)
		return min(r, g, b) >= 182 && max(r, g, b)-min(r, g, b) < 48
	}
	for y := f.h / 5; y < 9*f.h/10; y += 4 {
		for x := f.w / 5; x < 4*f.w/5; x++ {
			if !lit(x, y) || lit(x-1, y) || !lit(x, y-4) || !lit(x, y+4) {
				continue
			}
			top, end := y, y
			for top > y-42 && lit(x, top-1) {
				top--
			}
			for end < y+42 && lit(x, end+1) {
				end++
			}
			if end-top < 13 || end-top > 42 {
				continue
			}
			cy := (top + end) / 2
			for d := max(16, end-top-6); d <= min(43, end-top+12); d++ {
				if !lit(x+d, cy) || !lit(x+d, cy-6) || !lit(x+d, cy+6) || lit(x+4, cy) || lit(x+d-4, cy) {
					continue
				}
				cx := x + d/2
				count := 0
				for i := cy - 6; i <= cy+6; i++ {
					for j := cx - 5; j <= cx+5; j++ {
						if lit(j, i) {
							count++
						}
					}
				}
				if count < 6 || count > 100 {
					continue
				}
				found := false
				for _, h := range hits {
					if abs(h.X-cx) < 10 && abs(h.Y-cy) < 10 {
						found = true
						break
					}
				}
				if !found {
					hits = append(hits, image.Pt(cx, cy))
					if len(hits) > 5 {
						return nil
					}
				}
				break
			}
		}
	}
	return hits
}
func (f frame) buyCaption(k image.Point) ([]byte, int, int) {
	const w, h = 540, 81
	buf := make([]byte, w*h)
	for i := range buf {
		x, y := k.X+29+i%w/3, k.Y+1+i/w/3
		r, g, b := f.color(x, y)
		buf[i] = byte(min(255, max(0, 2*(235-min(r, g, b)))))
	}
	return buf, w, h
}
func buyLabel(s string) bool {
	clean := strings.ToLower(strings.Join(strings.Fields(s), ""))
	return clean == "buyeldiablobox"
}

func (f frame) promptHit(car bool, sample mark, ocr func([]byte, int, int) string) sight {
	if car && !sample.valid() {
		return sight{}
	}
	var hit sight
	for _, k := range f.promptKeys() {
		matched := false
		if sample.valid() {
			l := layout{f, float64(k.X), float64(k.Y), 1}
			matched = sample.same(l)
		} else {
			// A purchase caption has a bright lower row right of the key.
			count := 0
			for y := k.Y + 4; y <= k.Y+18; y++ {
				for x := k.X + 34; x < k.X+168; x++ {
					r, g, b := f.color(x, y)
					if min(r, g, b) > 170 {
						count++
					}
				}
			}
			if count > 65 && count < 900 {
				matched = buyLabel(ocr(f.buyCaption(k)))
			}
		}
		if matched {
			if hit.score > 0 {
				return sight{ambiguous: true}
			}
			hit = sight{x: k.X * planeW / f.w, y: k.Y * planeH / f.h, scale: 90, score: 1, near: true, prompt: true}
		}
	}
	return hit
}

func (f frame) teachPrompt(mouse image.Point) (mark, string) {
	for _, k := range f.promptKeys() {
		if abs(mouse.X-k.X) > 16 || abs(mouse.Y-k.Y) > 16 {
			continue
		}
		m := layout{f, float64(k.X), float64(k.Y), 1}.mark(72, 5, 90, 17)
		if m.valid() {
			return m, ""
		}
	}
	return mark{}, "Наведите курсор на букву подсказки в игре"
}
