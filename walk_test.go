package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRouteWalk(t *testing.T) {
	tape := walkTape{Name: "Путь", Width: 1920, Height: 1080}
	for _, s := range []walkStep{{MS: 0}, {MS: 100, Mask: 1}, {MS: 120, Mask: 1}, {MS: 150, Mask: 3}, {MS: 230}, {MS: 280, Mask: clickBit, X: 99, Y: 100, Colors: make([]uint32, 9)}, {MS: 360}} {
		tape.appendChange(s)
	}
	if !tape.valid() || len(tape.Steps) != 5 || !tape.summary().Clicks {
		t.Fatal(tape)
	}
	path := filepath.Join(t.TempDir(), "walks.json")
	if err := saveWalk(path, []walkTape{tape}); err != nil {
		t.Fatal(err)
	}
	list, err := loadWalk(path)
	if err != nil || !reflect.DeepEqual(list, []walkTape{tape}) {
		t.Fatal(list, err)
	}
	var p walkReplay
	var times []int
	for ms := 0; ms <= 720; ms += 10 {
		done, msg := p.advance(list[0], ms, 2, func(s walkStep) string { times = append(times, ms); return "" })
		if msg != "" || done != (ms == 720) {
			t.Fatal(ms, msg)
		}
	}
	if !reflect.DeepEqual(times, []int{100, 150, 230, 280, 360, 460, 510, 590, 640, 720}) {
		t.Fatal(times)
	}
	if _, msg := p.advance(tape, 2000, 3, func(walkStep) string { t.Fatal("late"); return "" }); msg == "" {
		t.Fatal("timing")
	}
	tape.Steps[0].Mask = 32768
	saveWalk(path, []walkTape{tape})
	if _, err = loadWalk(path); err == nil {
		t.Fatal("unexpected key")
	}
	os.WriteFile(path, []byte("{"), 0600)
	if _, err = loadWalk(path); err == nil {
		t.Fatal("damaged file")
	}
}
func TestRouteWalkClickGuard(t *testing.T) {
	a := make([]uint32, 9)
	b := make([]uint32, 9)
	if !sameButton(a, b) || sameButton(nil, nil) {
		t.Fatal()
	}
	for i := 0; i < 4; i++ {
		b[i] = 0xffffff
	}
	if sameButton(a, b) {
		t.Fatal("wrong target")
	}
}
func TestRouteWalkFinalPause(t *testing.T) {
	tape := walkTape{EndMS: 400, Steps: []walkStep{{Mask: 1}, {MS: 200}}}
	var p walkReplay
	for _, ms := range []int{0, 200, 399, 400} {
		done, err := p.advance(tape, ms, 1, func(s walkStep) string { return "" })
		if done != (ms == 400) || err != "" {
			t.Fatal(ms)
		}
	}
}
