package main

import (
	"strings"
	"testing"
)

func TestVehicleMenuSamples(t *testing.T) {
	for _, width := range []int{1280, 1600, 1920, 2560} {
		scale := float64(width) / 1920
		h := width * 9 / 16
		f := frame{make([]byte, width*h*4), width, h}
		if _, s := locate(f, "fuel"); s != "" {
			t.Fatal(s)
		}
		rect := func(x, y, w, h int, color [3]byte) {
			for a := int(float64(x) * scale); a < int(float64(x+w)*scale); a++ {
				for b := int(float64(y) * scale); b < int(float64(y+h)*scale); b++ {
					copy(f.pixels[(b*width+a)*4:], color[:])
				}
			}
		}
		light := [3]byte{240, 240, 240}
		green := [3]byte{30, 203, 44}
		rect(948, 734, 16, 28, light)
		rect(915, 810, 90, 28, green)
		rect(925, 819, 69, 8, light)
		rect(867, 778, 186, 14, light)
		rect(867, 778, 46, 14, green)
		if _, s := locate(f, "fuel"); s != "Топливо ≈ 24%" && s != "Топливо ≈ 25%" {
			t.Fatal(width, s)
		}
		rect(915, 810, 90, 28, [3]byte{})
		if _, s := locate(f, "fuel"); s != "" {
			t.Fatal("missing button", s)
		}
		rect(1219, 316, 32, 32, [3]byte{30, 30, 221})
		rect(1229, 325, 11, 11, light)
		rect(710, 327, 75, 10, light)
		rect(669, 368, 44, 10, light)
		if _, s := locate(f, "storage"); s != "" {
			t.Fatal("missing backpack")
		}
		rect(669, 634, 63, 10, light)
		if _, s := locate(f, "storage"); s != "Шкаф · 6 мест" {
			t.Fatal("armory", width)
		}
		for row := 1; row < 4; row++ {
			for col := 0; col < 6; col++ {
				rect(670+56*col, 392+56*row, 50, 50, [3]byte{126, 115, 109})
			}
		}
		if _, s := locate(f, "storage"); s != "Шкаф · 24 места" {
			t.Fatal(s)
		}
		rect(1316, 214, 36, 36, [3]byte{30, 30, 221})
		rect(1329, 224, 11, 11, light)
		rect(1172, 215, 132, 32, green)
		rect(624, 225, 174, 11, light)
		if _, s := locate(f, "garage"); s != "" {
			t.Fatal("missing cards")
		}
		for _, x := range []int{580, 840, 1100} {
			rect(x, 425, 65, 10, light)
		}
		if _, s := locate(f, "garage"); !strings.HasPrefix(s, "Гараж") {
			t.Fatal(width, s)
		}
	}
}
