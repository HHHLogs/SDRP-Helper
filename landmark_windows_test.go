package main

import (
	"math/rand"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRouteLandmark(t *testing.T) {
	ref := make([]byte, viewW*viewH)
	rand.New(rand.NewSource(27)).Read(ref)
	w := walker{path: filepath.Join(t.TempDir(), "walks.json")}
	mark := walkTape{Name: "Дом", Width: 1280, Height: 720, View: ref}
	if msg := w.storeLandmark(walkOptions{Mode: "record"}, mark); msg != "" || !reflect.DeepEqual(w.draft, mark) {
		t.Fatal(msg)
	}
	old := walkTape{Name: "Дом", Width: 1280, Height: 720, Steps: []walkStep{{MS: 10, Mask: 1}, {MS: 500}}}
	other := old
	other.Name = "Гараж"
	w.tapes = []walkTape{old, other}
	opts := walkOptions{Mode: "play"}
	bad := mark
	bad.Width++
	if w.storeLandmark(opts, bad) == "" {
		t.Fatal("size")
	}
	bad = mark
	bad.View = make([]byte, len(ref))
	if w.storeLandmark(opts, bad) == "" {
		t.Fatal("no contrast")
	}
	if msg := w.storeLandmark(opts, mark); msg != "" {
		t.Fatal(msg)
	}
	saved, err := loadWalk(w.path)
	old.View = ref
	if err != nil || !reflect.DeepEqual(saved, []walkTape{old, other}) || !saved[0].summary().Camera {
		t.Fatal("saved route mismatch", err)
	}
	w.path = filepath.Join(t.TempDir(), "missing", "walks.json")
	bad = mark
	bad.View = append([]byte(nil), ref...)
	bad.View[12] ^= 1
	if w.storeLandmark(opts, bad) == "" || !reflect.DeepEqual(w.tapes[0], old) {
		t.Fatal("failed write changed route")
	}
}
