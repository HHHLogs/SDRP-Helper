package main

import (
	"bytes"
	"encoding/base64"
	"golang.org/x/sys/windows"
	"image"
	"image/draw"
	"image/png"
	"time"
	"unsafe"
)

type point struct{ X, Y int32 }

var gdi = windows.NewLazySystemDLL("gdi32.dll")
var overlay uintptr
var release func()
var fade *time.Timer
var generation int

//go:uintptrescapes
func g(name string, args ...uintptr) uintptr { r, _, _ := gdi.NewProc(name).Call(args...); return r }

// WS_EX_NOACTIVATE | LAYERED | TOOLWINDOW | TRANSPARENT | TOPMOST.
// A premultiplied bitmap, with no second browser or permanent animation loop.
func display(data string, ms, opacity int) {
	if len(data) > 400000 || ms < 1000 || ms > 10000 || opacity < 30 || opacity > 100 {
		return
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width > 500 || cfg.Height > 150 {
		return
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return
	}
	if overlay == 0 {
		overlay = call("CreateWindowExW", 0x80800a8, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80000000, 0, 0, 0, 0, 0, 0, 0, 0)
		if overlay == 0 {
			return
		}
	}
	generation++
	version := generation
	if fade != nil {
		fade.Stop()
		if release != nil {
			release()
		}
	}
	w, h := int32(cfg.Width), int32(cfg.Height)
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, img.Bounds(), img, image.Point{}, draw.Src)
	for i := 0; i < len(rgba.Pix); i += 4 {
		rgba.Pix[i], rgba.Pix[i+2] = rgba.Pix[i+2], rgba.Pix[i]
	}

	dc := g("CreateCompatibleDC", 0)
	if dc == 0 {
		return
	}

	header := [10]int32{40, w, -h, 32<<16 | 1}
	var pixels unsafe.Pointer
	bm := g("CreateDIBSection", dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bm == 0 {
		g("DeleteDC", dc)
		return
	}

	copy(unsafe.Slice((*byte)(pixels), len(rgba.Pix)), rgba.Pix)
	prev := g("SelectObject", dc, bm)
	release = func() { g("SelectObject", dc, prev); g("DeleteObject", bm); g("DeleteDC", dc); release = nil }
	drawFrame := func(f float64) {
		pos := point{18 - int32((1-f)*float64(w+18)), (int32(call("GetSystemMetrics", 1)) - h) / 2}
		size, src := point{w, h}, point{}
		blend := [4]byte{0, 0, byte(f * float64(opacity) * 2.55), 1}
		call("UpdateLayeredWindow", overlay, 0, uintptr(unsafe.Pointer(&pos)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	}
	start := time.Now()
	var frame func()
	frame = func() {
		if version != generation {
			return
		}
		elapsed := int(time.Since(start).Milliseconds())
		if elapsed >= ms {
			call("ShowWindow", overlay, 0)
			release()
			return
		}
		t := float64(min(elapsed, ms-elapsed, 200)) / 200
		drawFrame(t * (2 - t))
		wait := 16
		if t == 1 {
			wait = max(1, ms-200-elapsed)
		}
		fade = time.AfterFunc(time.Duration(wait)*time.Millisecond, func() { view.Dispatch(frame) })
	}
	frame()
	call("ShowWindow", overlay, 4)
}
