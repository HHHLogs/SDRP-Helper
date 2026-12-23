package main

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferences(t *testing.T) {
	files, _ := filepath.Glob("RobloxPlayerBeta_*")
	if len(files) < 8 {
		t.Fatal("missing reference images")
	}
	for _, path := range files {
		prefix := strings.Split(path, "_")[1][:3]
		want := map[string]string{"ALo": "Активная клавиша", "GTT": "Предложение суммы", "0Up": "Выбран отсек 1", "OBN": "Выбран отсек 2", "xaC": "Выбран отсек 3", "TQ1": "Выбран отсек 4", "2q7": "Выбран отсек 5", "fNz": "Выбран отсек 6"}[prefix]
		if want == "" {
			continue
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, width := range []int{1920, 1280, 1600} {
			height := img.Bounds().Dy() * width / 1920
			f := frame{make([]byte, width*height*4), width, height}
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					r, g, b, _ := img.At(x*1920/width, y*1920/width).RGBA()
					i := 4 * (y*width + x)
					f.pixels[i] = byte(b >> 8)
					f.pixels[i+1] = byte(g >> 8)
					f.pixels[i+2] = byte(r >> 8)
				}
			}
			for _, id := range []string{"cargo", "free", "border"} {
				expected := ""
				if id == "cargo" && strings.HasPrefix(want, "Выбран") || id == "free" && prefix == "ALo" || id == "border" && prefix == "GTT" {
					expected = want
				}
				l, got := locate(f, id)
				if expected != "" && got == expected {
					if id == "free" {
						key := letter(l)
						if key != 'E' {
							t.Errorf("width %d: expected E got %q", width, key)
						}
					} else {
						options := []string{"plus", "minus", "offer"}
						if id == "cargo" {
							options = []string{"1", "2", "3", "4", "5", "6"}
						}
						for _, op := range options {
							target, ok := resolve(l, id, op)
							centers := map[string]image.Point{"plus": {974, 688}, "minus": {806, 689}, "offer": {1067, 689}, "1": {1625, 562}, "2": {1695, 522}, "3": {1798, 522}, "4": {1859, 562}, "5": {1801, 632}, "6": {1693, 632}}
							delta := target.point.Mul(1920).Div(width).Sub(centers[op])
							if !ok || !delta.In(image.Rect(-9, -9, 10, 10)) {
								t.Errorf("bad %s", op)
							}
						}
					}
				}
				if got != expected {
					t.Errorf("%s %d %s: got %q want %q", prefix, width, id, got, expected)
				}
			}
		}
	}
}

func TestIndependentScale(t *testing.T) {
	for _, tc := range []struct {
		prefix, id string
		area       image.Rectangle
		anchor     image.Point
	}{
		{"TQ1", "cargo", image.Rect(1580, 380, 1905, 682), image.Pt(1920, 540)},
		{"ALo", "free", image.Rect(800, 545, 1120, 715), image.Pt(960, 540)},
		{"GTT", "border", image.Rect(742, 322, 1177, 752), image.Pt(960, 540)},
	} {
		files, _ := filepath.Glob("RobloxPlayerBeta_" + tc.prefix + "*")
		if len(files) != 1 {
			t.Fatal(tc.prefix)
		}
		file, err := os.Open(files[0])
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, percent := range []int{75, 100, 125, 150} {
			f := frame{make([]byte, 1920*1080*4), 1920, 1080}
			if recognize(f, tc.id) != "" {
				t.Fatal("blank frame")
			}
			for y := 0; y < 1080; y++ {
				yy := tc.anchor.Y + (y-tc.anchor.Y)*100/percent
				if yy < tc.area.Min.Y || yy >= tc.area.Max.Y {
					continue
				}
				for x := 0; x < 1920; x++ {
					xx := tc.anchor.X + (x-tc.anchor.X)*100/percent
					if !image.Pt(xx, yy).In(tc.area) {
						continue
					}
					r, g, b, _ := img.At(xx, yy).RGBA()
					i := 4 * (1920*y + x)
					f.pixels[i] = byte(b >> 8)
					f.pixels[i+1] = byte(g >> 8)
					f.pixels[i+2] = byte(r >> 8)
				}
			}
			if got := recognize(f, tc.id); got == "" {
				t.Errorf("%s %d%%", tc.id, percent)
			}
		}
	}
}

func TestBorderShift(t *testing.T) {
	files, _ := filepath.Glob("RobloxPlayerBeta_GTT*")
	original := still(t, files[0])
	// Displace the whole panel beyond the legacy centre scan and obscure
	// the licence. The controls themselves remain visible.
	shifted := frame{make([]byte, len(original.pixels)), 1920, 1080}
	for y := 658; y < 735; y++ {
		from := 4 * (1920*y + 760)
		to := 4 * (1920*(y+90) + 890)
		copy(shifted.pixels[to:to+1600], original.pixels[from:from+1600])
	}
	l, state := locate(shifted, "border")
	if state == "" {
		t.Fatal("no controls")
	}
	for op, want := range map[string]image.Point{"plus": {1104, 778}, "minus": {936, 779}, "offer": {1197, 779}} {
		got, ok := resolve(l, "border", op)
		if !ok || !got.point.Sub(want).In(image.Rect(-12, -12, 13, 13)) {
			t.Errorf("%s %v, want %v", op, got, want)
		}
	}
}
