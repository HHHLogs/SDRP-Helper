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
}
