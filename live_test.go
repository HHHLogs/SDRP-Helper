package main

import (
	"image"
	"testing"
	"time"
)

type rgb [3]byte

var snow = rgb{244, 244, 244}
var grass = rgb{30, 220, 40}
var fire = rgb{230, 34, 24}
var grey = rgb{111, 114, 125}

func canvas() frame { return frame{make([]byte, 1920*1080*4), 1920, 1080} }
func (f frame) paint(x, y, w, h int, c rgb) {
	for a := x; a < x+w; a++ {
		for b := y; b < y+h; b++ {
			copy(f.pixels[(b*f.w+a)*4:], []byte{c[2], c[1], c[0]})
		}
	}
}
func (f frame) stripes(x, y, w, h int) {
	for a := 0; a < w; a += 6 {
		f.paint(x+a, y, 3, h, snow)
	}
}
func runFor(id string, s marks) *liveRun {
	return &liveRun{id: id, samples: s, goal: 1, deadline: time.Now().Add(time.Minute)}
}
func TestVehicleLivePump(t *testing.T) {
	f := canvas()
	f.paint(948, 734, 16, 28, snow)
	f.paint(915, 810, 90, 28, grass)
	f.paint(925, 819, 69, 8, snow)
	f.paint(867, 778, 186, 14, snow)
	f.paint(867, 778, 46, 14, grass)
	l, state := f.vehicleMenu("fuel")
	if state == "" || l.atXY(0, 39) != image.Pt(960, 824) {
		t.Fatal("hold")
	}
	f.paint(915, 810, 90, 28, [3]byte{})
	f.paint(867, 778, 158, 14, grass)
	if level, ok := l.fuelBar(); !ok || level < 80 || level >= 100 {
		t.Fatal(level, ok)
	}
	f.paint(867, 778, 186, 14, grass)
	if level, ok := l.fuelBar(); !ok || level != 100 {
		t.Fatal(level, ok)
	}
}
func TestVehicleGarageGate(t *testing.T) {
	var g garageGate
	if g.ready(1, true) || !g.ready(1, true) {
		t.Fatal("unstable")
	}
	g.fired = true
	for _, open := range []bool{true, false, true, true, false, false, false, true} {
		if g.ready(1, open) {
			t.Fatal("duplicate")
		}
	}
	if !g.ready(1, true) {
		t.Fatal("did not rearm")
	}
}
func TestVehicleLiveGarage(t *testing.T) {
	wide := canvas()
	wide.paint(1460, 214, 37, 36, fire)
	wide.paint(1317, 214, 132, 34, grass)
	wide.paint(480, 225, 180, 12, snow)
	wide.stripes(1292, 281, 110, 10)
	wide.stripes(957, 611, 97, 11)
	wide.paint(1288, 816, 140, 36, grass)
	wide.stripes(1335, 828, 45, 12)
	samples, e := wide.learn("garage", image.Pt(1050, 543))
	if e != "" {
		t.Fatal(e)
	}
	q := runFor("garage", samples)
	f := canvas()
	f.paint(1316, 214, 36, 36, fire)
	f.paint(1329, 224, 11, 11, snow)
	f.paint(1172, 215, 132, 32, grass)
	f.paint(624, 225, 174, 11, snow)
	for _, x := range []int{580, 840, 1100} {
		f.paint(x, 425, 65, 10, snow)
	}
	f.stripes(1102, 611, 97, 11)
	if s := q.next(f, time.Now()); s.from.X != 1187 {
		t.Fatal(s)
	}
	if s := q.next(f, time.Now()); s.from.X != 0 {
		t.Fatal("double selection")
	}
	if s := q.next(wide, time.Now()); s.from.X != 1358 {
		t.Fatal(s)
	}
	if s := q.next(wide, time.Now()); s.done || s.from.X != 0 {
		t.Fatal("duplicate spawn")
	}
	hud := canvas()
	if q.next(hud, time.Now()).done {
		t.Fatal("false success")
	}
	hud.paint(805, 945, 60, 42, snow)
	hud.paint(1054, 946, 57, 40, snow)
	hud.paint(942, 933, 36, 35, snow)
	hud.paint(945, 876, 32, 26, snow)
	q.next(hud, time.Now())
	if !q.next(hud, time.Now()).done {
		t.Fatal("driving")
	}
}
func TestVehicleLiveTransfer(t *testing.T) {
	f := canvas()
	f.paint(1219, 316, 32, 32, fire)
	f.paint(1229, 325, 11, 11, snow)
	f.paint(710, 327, 75, 10, snow)
	f.paint(669, 368, 44, 10, snow)
	f.paint(669, 634, 63, 10, snow)
	f.paint(1039, 719, 198, 28, grass)
	f.stripes(1076, 727, 125, 12)
	f.stripes(1116, 482, 43, 11)
	for i := 0; i < 36; i++ {
		if i >= 6 && i < 24 {
			continue
		}
		x, y := slotXY(i)
		f.paint(960+x-24, 540+y-24, 48, 48, grey)
	}
	f.stripes(683, 674, 24, 18)
	f.paint(670, 661, 2, 44, grass)
	samples, e := f.learn("storage", image.Pt(695, 683))
	if e != "" {
		t.Fatal(e)
	}
	q := runFor("storage", samples)
	f.paint(670, 661, 2, 44, grey)
	if s := q.next(f, time.Now()); s.from.Y != 683 {
		t.Fatal(s)
	}
	f.paint(670, 661, 2, 44, grass)
	if s := q.next(f, time.Now()); s.from.Y != 734 {
		t.Fatal(s)
	}
	if s := q.next(f, time.Now()); s.done || s.from.X != 0 {
		t.Fatal("no progress")
	}
	f.paint(671, 659, 48, 48, grey)
	if q.next(f, time.Now()).done {
		t.Fatal("one-sided")
	}
	f.stripes(683, 408, 24, 18)
	q.next(f, time.Now())
	if !q.next(f, time.Now()).done {
		t.Fatal("transfer")
	}
	q = runFor("storage", samples)
	q.out = true
	if s := q.next(f, time.Now()); s.from.Y != 417 || s.to.Y != 683 {
		t.Fatal(s)
	}
	if q.next(f, q.deadline).err == "" {
		t.Fatal("deadline")
	}
}
func TestVehicleLiveHomes(t *testing.T) {
	f := canvas()
	f.stripes(420, 490, 110, 12)
	m, err := f.learn("home:1:house", image.Pt(470, 495))
	if err != "" || homeState(f, m, "house") != 1 {
		t.Fatal(err)
	}
	if homeState(canvas(), m, "house") != 0 {
		t.Fatal("unknown")
	}
	m["home:2:house"] = m["home:1:house"]
	if homeState(f, m, "house") != 0 {
		t.Fatal("conflict")
	}
}
func TestVehicleLiveReward(t *testing.T) {
	f := canvas()
	f.paint(1346, 315, 32, 32, fire)
	f.paint(1357, 323, 10, 11, snow)
	f.paint(737, 322, 210, 18, rgb{236, 174, 155})
	for _, y := range []int{391, 550} {
		f.paint(565, y, 6, 148, fire)
		f.paint(689, y, 6, 148, fire)
	}
	f.stripes(918, 458, 44, 14)
	m, err := f.learn("standard", image.Pt(940, 465))
	if err != "" {
		t.Fatal(err)
	}
	q := runFor("reward", m)
	if s := q.next(f, time.Now()); abs(s.from.X-940) > 1 {
		t.Fatal(s)
	}
	if q.next(f, time.Now()).from.X != 0 {
		t.Fatal("double click")
	}
	f.paint(905, 453, 70, 25, rgb{})
	f.paint(925, 461, 30, 9, rgb{244, 188, 57})
	q.next(f, time.Now())
	if !q.next(f, time.Now()).done {
		t.Fatal("not claimed")
	}
}
func TestVehicleLiveRelease(t *testing.T) {
	n := 0
	err := releaseAfter(func() string { return "focus" }, func() string {
		n++
		if n == 1 {
			return "retry"
		}
		return ""
	})
	if n != 2 || err != "focus" {
		t.Fatal(n, err)
	}
}
