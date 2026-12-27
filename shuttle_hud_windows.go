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

var pathHUD hudWindow
var pathOrigin point

func (w *walker) drawPath() {
	c := &w.pathRun
	if !w.status.Running || !c.active || len(c.current) == 0 || !w.foreground() {
		if pathHUD.release != nil {
			pathHUD.clear()
		}
		return
	}
	defer physicalPixels()()
	p := point{18, w.tape.Height/2 + 70}
	if call("ClientToScreen", w.window, uintptr(unsafe.Pointer(&p))) == 0 {
		pathHUD.clear()
		return
	}
	pathOrigin = p
	img := image.NewRGBA(image.Rect(0, 0, 244, 116))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{13, 14, 19, 196}), image.Point{}, draw.Src)
	dot := func(p image.Point, r int, ink color.RGBA) {
		for y := -r; y <= r; y++ {
			for x := -r; x <= r; x++ {
				if x*x+y*y <= r*r {
					img.SetRGBA(p.X+x, p.Y+y, ink)
				}
			}
		}
	}
	pts := c.points()
	red := color.RGBA{255, 56, 79, 255}
	green := color.RGBA{50, 241, 159, 255}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		delta := b.Sub(a)
		count := max(1, abs(delta.X), abs(delta.Y))
		ink := red
		if i <= c.index {
			ink = green
		}
		for k := 0; k <= count; k++ {
			dot(a.Add(delta.Mul(k).Div(count)), 2, ink)
		}
	}
	dot(pts[0], 5, green)
	dot(pts[len(pts)-1], 6, red)
	dot(pts[c.index], 4, color.RGBA{255, 255, 255, 255})
	var buf bytes.Buffer
	if png.Encode(&buf, img) == nil {
		pathHUD.paint(base64.StdEncoding.EncodeToString(buf.Bytes()), 0, 100, 0)
	}
}
