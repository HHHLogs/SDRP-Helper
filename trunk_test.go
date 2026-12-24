package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTrunkReference(t *testing.T) {
	names, _ := filepath.Glob("RobloxPlayerBeta_0Up*")
	file, err := os.Open(names[0])
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, _, _ := image.Decode(file)
	for _, w := range []int{1920, 1600, 1280} {
		h := w * 9 / 16
		f := frame{make([]byte, w*h*4), w, h}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b, _ := img.At(x*1920/w, y*1920/w).RGBA()
				i := (y*w + x) * 4
				f.pixels[i] = byte(b >> 8)
				f.pixels[i+1] = byte(g >> 8)
				f.pixels[i+2] = byte(r >> 8)
			}
		}
		start := time.Now()
		g, ok := f.findGrid(float64(w) / 1920)
		v := f.readGrid(g)
		t.Log(w, time.Since(start), g, ok, v)
		if !ok || v.backpack {
			t.Error("grid")
		}
		for i, c := range v.cells {
			if c != vacant {
				t.Errorf("%d: cell %d is not empty", w, i+1)
			}
		}
	}
}

func still(t *testing.T, path string) frame {
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	im, _, err := image.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	f := frame{make([]byte, w*h*4), w, h}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := im.At(x, y).RGBA()
			i := (y*w + x) * 4
			f.pixels[i] = byte(b >> 8)
			f.pixels[i+1] = byte(g >> 8)
			f.pixels[i+2] = byte(r >> 8)
		}
	}
	return f
}
func TestRecording(t *testing.T) {
	g, ok := still(t, "testdata/trunk01.png").findGrid(1)
	if !ok {
		t.Fatal("no trunk")
	}
	for _, n := range []string{"03", "05", "07", "09", "10", "12"} {
		f := still(t, "testdata/trunk"+n+".png")
		v := f.readGrid(g)
		switch n {
		case "03", "05":
			if !v.backpack || v.selected != 1 || !v.box.In(image.Rect(46, 215, 96, 263)) {
				t.Errorf("%s: %v", n, v)
			}
		case "07", "09":
			if v.red < 9 || v.box != (image.Point{}) {
				t.Errorf("%s: %v", n, v)
			}
		default:
			if v.cells[0] != packed || v.selected != 2 || v.box.X == 0 {
				t.Errorf("%s: %v", n, v)
			}
		}
	}
}
func TestWheel(t *testing.T) {
	f := still(t, "testdata/wheel22.png")
	g, ok := f.smallGrid(1, 1)
	v := f.readPanel(g, 1)
	if !ok || !v.backpack || v.selected != 1 || !v.box.In(image.Rect(35, 150, 90, 207)) {
		t.Errorf("wheel: %v %v", g, v)
	}
	if still(t, "testdata/wheel30.png").readPanel(g, 1).red < 9 {
		t.Error("missing progress")
	}
	if w := still(t, "testdata/wheel41.png").readPanel(g, 1); w.cells[0] != packed {
		t.Errorf("not packed %v", w)
	}
}
func TestHood(t *testing.T) {
	files, _ := filepath.Glob("RobloxPlayerBeta_TQ1*")
	f := still(t, files[0])
	g, ok := f.smallGrid(1, 3)
	if !ok || !g.center(5).In(image.Rect(830, 490, 850, 510)) {
		t.Errorf("hood %v", g)
	}
}
func TestOnlyOtherItemLeft(t *testing.T) {
	f := still(t, "testdata/trunk03.png")
	g, _ := f.findGrid(1)
	// Move the RPG card in the recording to the front, clear both box cards.
	for y := 210; y < 270; y++ {
		for x := 42; x < 240; x++ {
			i := 4 * (y*f.w + x)
			if x < 103 {
				copy(f.pixels[i:i+4], f.pixels[i+126*4:i+126*4+4])
			} else {
				clear(f.pixels[i : i+4])
			}
		}
	}
	v := f.readGrid(g)
	if !v.backpack || v.box.X != 0 || v.uncertain {
		t.Fatalf("wrong item %v", v)
	}
	q := loading{stage: "bag", since: time.Now()}
	for i := 0; i < 4; i++ {
		d := q.step(v, time.Now())
		if d.click.X != 0 || i == 3 && d.status != "Коробки закончились" {
			t.Fatal(d)
		}
	}
}
func TestVariableProgress(t *testing.T) {
	var q loading
	var v trunkView
	for i := range v.cells {
		v.cells[i] = vacant
		v.centers[i] = image.Pt(10+i, 100)
	}
	now := time.Now()
	for i, seconds := range []int{2, 7, 3, 11, 4, 19, 5} {
		v.backpack = false
		v.selected = 0
		if d := q.step(v, now); d.click != v.centers[i] {
			t.Fatal(i, d)
		}
		v.backpack = true
		v.selected = i + 1
		v.box = image.Pt(100, 200)
		if d := q.step(v, now); d.click != v.box {
			t.Fatal(i, d)
		}
		v.cells[i] = packed
		v.red = 13
		for j := 0; j < seconds; j++ {
			now = now.Add(time.Second)
			d := q.step(v, now)
			if d.done || d.failed || d.click.X > 0 || q.slot != i {
				t.Fatal(i, j, d)
			}
		}
		v.red = 0
		v.selected = 0
		for k := 0; k < 3; k++ {
			now = now.Add(250 * time.Millisecond)
			d := q.step(v, now)
			if d.done != (i == 6 && k == 2) || d.click.X > 0 {
				t.Fatal(i, k, d)
			}
		}
	}
}

func TestQueueFromRecording(t *testing.T) {
	g, _ := still(t, "testdata/trunk01.png").findGrid(1)
	var q loading
	now := time.Now()
	// Transition from 4+3 to 3+4 and back while the second slot is selected.
	for i, n := range []string{"03", "05", "07", "09", "10", "12", "12", "12", "12"} {
		v := still(t, "testdata/trunk"+n+".png").readGrid(g)
		d := q.step(v, now)
		now = now.Add(250 * time.Millisecond)
		if d.failed || d.done || (i == 1 || i == 8) != (d.click != (image.Point{})) || d.click != (image.Point{}) && d.click != v.box {
			t.Fatal(i, d, v)
		}
	}
	if q.slot != 1 || q.stage != "fill" {
		t.Fatal(q)
	}
}

func TestQueueSevenSlots(t *testing.T) {
	// Compose seven occupancy states from the recorded stored-box and plus icons.
	source := still(t, "testdata/trunk12.png")
	g, _ := still(t, "testdata/trunk01.png").findGrid(1)
	var q loading
	now := time.Now()
	tick := func(v trunkView) decision {
		now = now.Add(250 * time.Millisecond)
		d := q.step(v, now)
		if d.failed {
			t.Fatal(q, d)
		}
		return d
	}
	panel := func(count int) trunkView {
		f := frame{append([]byte(nil), source.pixels...), source.w, source.h}
		for i := 0; i < 7; i++ {
			from := g.center(2)
			if i < count {
				from = g.center(0)
			}
			to := g.center(i)
			for y := -31; y <= 31; y++ {
				a := ((from.Y+y)*f.w + from.X - 31) * 4
				b := ((to.Y+y)*f.w + to.X - 31) * 4
				copy(f.pixels[b:b+63*4], source.pixels[a:a+63*4])
			}
		}
		v := f.readGrid(g)
		v.selected = 0
		return v
	}
	v := panel(0)
	for i := 0; i < 7; i++ {
		if d := tick(v); d.click != g.center(i) {
			t.Fatal(i, d, v)
		}
		v.selected = i + 1
		if d := tick(v); d.click != v.box || v.box.X == 0 {
			t.Fatal(i, d, v)
		}
		v = panel(i + 1)
		v.selected = i + 1 // outline remains on the packed slot
		v.red = 14
		for j := 0; j < i+3; j++ {
			if d := tick(v); d.click.X != 0 || d.done || q.stage != "fill" {
				t.Fatal(i, d)
			}
		}
		v.red = 0
		for j := 0; j < 3; j++ {
			if d := tick(v); d.click.X != 0 || d.done != (i == 6 && j == 2) {
				t.Fatal(i, d, v)
			}
		}
	}
}

func TestQueueReorderedSlots(t *testing.T) {
	q := loading{size: 3, slot: 1, filled: 1, stage: "fill", since: time.Now()}
	v := trunkView{cells: [7]cell{vacant, packed, packed}, selected: 1}
	v.centers[0] = image.Pt(50, 50)
	for i := 0; i < 3; i++ {
		q.step(v, time.Now())
	}
	if d := q.step(v, time.Now()); d.click != v.centers[0] || d.done {
		t.Fatal(d)
	}
}
