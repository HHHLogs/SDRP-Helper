package main

import (
	"testing"
	"unsafe"
)

func TestWinInputLayout(t *testing.T) {
	var e winInput
	if unsafe.Sizeof(e) != 40 || unsafe.Offsetof(e.DX) != 8 || unsafe.Offsetof(e.Data) != 16 || unsafe.Offsetof(e.Flags) != 20 || unsafe.Offsetof(e.Extra) != 32 {
		t.Fatal("INPUT layout")
	}
	events := mouseSequence(738, 414)
	if events[0].Flags != 0xc001 || events[1].Flags != 0xc003 || events[2].Flags != 4 || events[1].DX != 738 || events[1].DY != 414 {
		t.Fatal(events)
	}
}
func TestVirtualDesktop(t *testing.T) {
	for _, size := range []int32{1366, 1920, 3840, 6400, 11520} {
		for p := int32(-1920); p < -1920+size; p++ {
			scaled, ok := absolutePixel(p, -1920, size)
			if !ok || int32(int64(scaled)*int64(size)/65536)-1920 != p {
				t.Fatal(size, p)
			}
		}
	}
	for _, p := range []int32{-1, 1920} {
		if _, ok := absolutePixel(p, 0, 1920); ok {
			t.Fatal(p)
		}
	}
}
