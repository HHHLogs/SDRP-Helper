package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"unsafe"
)

// Only the WebView dispatch thread touches the click-through marker.
var goalHUD hudWindow
var goalOrigin point
var goalCache struct {
	width, height, score int
	near                 bool
	data                 string
}

func goalImage(w, h, score int, near bool) string {
	c := &goalCache
	if c.width == w && c.height == h && c.score == score && c.near == near {
		return c.data
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	ink := color.RGBA{255, 193, 60, 255}
	if near {
		ink = color.RGBA{58, 245, 161, 255}
	}
	line := func(x, y, a, b int, col color.RGBA) {
		draw.Draw(img, image.Rect(x, y, x+a, y+b), image.NewUniform(col), image.Point{}, draw.Src)
	}
	arm := min(w, h) / 4
	for _, x := range []int{0, w - arm} {
		for _, y := range []int{0, h - arm} {
			xx, yy := x, y
			if x > 0 {
				xx = w - 3
			}
			if y > 0 {
				yy = h - 3
			}
			line(x, yy, arm, 3, ink)
			line(xx, y, 3, arm, ink)
		}
	}
	line(arm+3, h-4, w-2*arm-6, 4, color.RGBA{15, 15, 18, 255})
	line(arm+3, h-4, (w-2*arm-6)*score/100, 3, ink)
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return ""
	}
	c.width, c.height, c.score, c.near = w, h, score, near
	c.data = base64.StdEncoding.EncodeToString(buf.Bytes())
	return c.data
}
func (w *walker) drawGoal() {
	hit := w.shuttle.hit
	if w.opts.Mode != "shuttle" || !w.status.Running || w.status.Loading || hit.score == 0 || !w.foreground() {
		if goalHUD.release != nil {
			goalHUD.clear()
		}
		return
	}
	defer physicalPixels()()
	a, b := int(w.tape.Width), int(w.tape.Height)
	width := min(480, max(40, 15*hit.scale*a/(100*planeW)+14))
	height := min(480, max(40, 15*hit.scale*b/(100*planeH)+14))
	p := point{int32(hit.x*a/planeW - width/2), int32(hit.y*b/planeH - height/2)}
	if call("ClientToScreen", w.window, uintptr(unsafe.Pointer(&p))) == 0 {
		goalHUD.clear()
		return
	}
	data := goalImage(width, height, int(hit.score*100+.5), hit.near)
	goalOrigin = p
	goalHUD.paint(data, 0, 100, 0)
}
