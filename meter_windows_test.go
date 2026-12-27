package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

func TestWindowsServicesOCR(t *testing.T) {
	f, e := os.Open("testdata/meter.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	img, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	gray := image.NewGray(img.Bounds())
	draw.Draw(gray, gray.Bounds(), img, image.Point{}, draw.Src)
	s := recognizeMeter(gray.Pix, gray.Stride, gray.Bounds().Dy())
	if got := parseMeter(s); got != (metrics{"53.3", "78", "129.9"}) {
		t.Fatalf("Windows OCR: %q -> %+v", s, got)
	}

	screen := canvas()
	for y := 0; y < 150; y += 2 {
		for x := 0; x < 850; x += 2 {
			v := byte(255 - (int(gray.GrayAt(x, y).Y)+int(gray.GrayAt(x+1, y).Y)+int(gray.GrayAt(x, y+1).Y)+int(gray.GrayAt(x+1, y+1).Y))/4)
			screen.paint(53+x/2, 55+y/2, 1, 1, rgb{v, v, v})
		}
	}
	pix, w, h := meterSheet(screen)
	text := recognizeMeter(pix, w, h)
	if got := parseMeter(text); got != (metrics{"53.3", "78", "129.9"}) {
		t.Fatalf("panel OCR: %q -> %+v", text, got)
	}
}
