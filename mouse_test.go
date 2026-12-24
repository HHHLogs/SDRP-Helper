package main

import (
	"testing"
	"time"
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

func TestSmoothMovement(t *testing.T) {
	for _, end := range []point{{0, 0}, {1, 0}, {0, -28}, {-1920, 1080}, {350, 60}, {7680, -900}} {
		last := point{}
		var elapsed time.Duration
		moves := 0
		reason := glide(point{}, end, func(d time.Duration) { elapsed += d }, func(prev, next point) string {
			moves++
			if prev != last || prev == next || elapsed == 0 {
				t.Fatal(prev, next, elapsed)
			}
			for _, axis := range [][3]int32{{prev.X, next.X, end.X}, {prev.Y, next.Y, end.Y}} {
				a, b, c := axis[0], axis[1], axis[2]
				if b < min(a, c) || b > max(a, c) || abs(int(b-a)) > 1+abs(int(c))/4 {
					t.Fatal(axis)
				}
			}
			last = next
			return ""
		})
		if reason != "" || last != end || elapsed > 390*time.Millisecond || (end == point{} && elapsed != 0) || (abs(int(end.X))+abs(int(end.Y)) > 20 && moves < 5) {
			t.Fatal(end, last, moves, elapsed)
		}
	}
}

func TestSmoothCancellation(t *testing.T) {
	moves := 0
	reason := glide(point{}, point{900, 800}, func(time.Duration) {}, func(prev, next point) string {
		moves++
		if moves == 3 {
			return "stop"
		}
		return ""
	})
	if moves != 3 || reason != "stop" {
		t.Fatal(moves, reason)
	}
}
