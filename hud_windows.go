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

var gdi = windows.NewLazySystemDLL("gdi32.dll")
var overlay uintptr

type hudWindow struct {
	overlay    uintptr
	release    func()
	fade       *time.Timer
	generation int
}

var notices, propertyHUD hudWindow

func (h *hudWindow) clear() {
	h.generation++
	if h.fade != nil {
		h.fade.Stop()
	}
	if h.release != nil {
		h.release()
	}
	if h.overlay != 0 {
		call("ShowWindow", h.overlay, 0)
	}
}
func display(data string, ms, opacity, y int) {
	if ms < 1000 {
		return
	}
	notices.paint(data, ms, opacity, y)
	overlay = notices.overlay
}

//go:uintptrescapes
func g(name string, args ...uintptr) uintptr { r, _, _ := gdi.NewProc(name).Call(args...); return r }

// WS_EX_NOACTIVATE | LAYERED | TOOLWINDOW | TRANSPARENT | TOPMOST.
// A premultiplied bitmap, with no second browser or permanent animation loop.
func (win *hudWindow) paint(data string, ms, opacity, y int) {
	if data == "" {
		win.clear()
		return
	}
	if len(data) > 400000 || ms > 10000 || opacity < 30 || opacity > 100 {
		return
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	maxH := 600
	if win == &pathHUD {
		maxH = 8192
	}
	if err != nil || cfg.Width > 500 || cfg.Height > maxH {
		return
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return
	}
	if win.overlay == 0 {
		style := uintptr(0x80800a8)
		if win == &addHUD {
			style &^= 32
		}
		win.overlay = call("CreateWindowExW", style, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80000000, 0, 0, 0, 0, 0, 0, 0, 0)
		if win.overlay != 0 && win == &addHUD {
			controls.NewProc("SetWindowSubclass").Call(win.overlay, plusProc, 1, 0)
		}
		if win.overlay == 0 {
			return
		}
	}
	if ms == 0 && win.release != nil {
		win.release()
	} else {
		win.clear()
	}
	version := win.generation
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
	win.release = func() { g("SelectObject", dc, prev); g("DeleteObject", bm); g("DeleteDC", dc); win.release = nil }
	drawFrame := func(f float64) {
		pos := point{18 - int32((1-f)*float64(w+18)), (int32(call("GetSystemMetrics", 1)) - h) * int32(max(0, min(y, 100))) / 100}
		switch win {
		case &pathHUD:
			pos = pathOrigin
		case &goalHUD:
			pos = goalOrigin
		case &statHUD:
			pos = widgetPos[0]
		case &ownedHUD:
			pos = widgetPos[1]
		case &addHUD:
			pos = point{widgetPos[1].X + 274, widgetPos[1].Y + 6}
		}
		size, src := point{w, h}, point{}
		blend := [4]byte{0, 0, byte(f * float64(opacity) * 2.55), 1}
		call("UpdateLayeredWindow", win.overlay, 0, uintptr(unsafe.Pointer(&pos)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	}
	if ms == 0 {
		drawFrame(1)
		call("ShowWindow", win.overlay, 4)
		return
	}
	start := time.Now()
	var frame func()
	frame = func() {
		if version != win.generation {
			return
		}
		elapsed := int(time.Since(start).Milliseconds())
		if elapsed >= ms {
			call("ShowWindow", win.overlay, 0)
			win.release()
			return
		}
		t := float64(min(elapsed, ms-elapsed, 200)) / 200
		drawFrame(t * (2 - t))
		wait := 16
		if t == 1 {
			wait = max(1, ms-200-elapsed)
		}
		win.fade = time.AfterFunc(time.Duration(wait)*time.Millisecond, func() { view.Dispatch(frame) })
	}
	frame()
	call("ShowWindow", win.overlay, 4)
}
