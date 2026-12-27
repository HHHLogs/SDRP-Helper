package main

import (
	"math/rand"
	"testing"
)

func TestRouteCamera(t *testing.T) {
	ref := make([]byte, viewW*viewH)
	rand.New(rand.NewSource(7)).Read(ref)
	for _, d := range [][2]int{{0, 0}, {12, 3}, {-10, -6}, {1, -1}, {32, 0}, {-30, 4}, {0, 15}} {
		cur := make([]byte, len(ref))
		for y := 0; y < viewH; y++ {
			for x := 0; x < viewW; x++ {
				u, v := x+d[0], y+d[1]
				if u >= 0 && u < viewW && v >= 0 && v < viewH {
					cur[v*viewW+u] = ref[y*viewW+x]/2 + 20
				}
			}
		}
		x, y, ok := cameraOffset(ref, cur)
		if !ok || x != d[0] || y != d[1] {
			t.Fatal(x, y, ok, d)
		}
	}
	if _, _, ok := cameraOffset(ref, make([]byte, len(ref))); ok {
		t.Fatal("blank view")
	}
}
