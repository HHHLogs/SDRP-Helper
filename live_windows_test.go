package main

import (
	"image"
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestWindowsClickHoldDrag(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	defer physicalPixels()()
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Helper input test"))), 0x80c00000, 100, 100, 410, 200, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("window")
	}
	defer call("DestroyWindow", h)
	// A bare STATIC returns HTTRANSPARENT. Give the drag a hit-testable client.
	if call("CreateWindowExW", 0, uintptr(unsafe.Pointer(wide("BUTTON"))), uintptr(unsafe.Pointer(wide("Drag test"))), 0x50000000, 10, 10, 340, 140, h, 101, 0, 0) == 0 {
		t.Fatal("drag surface")
	}
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("UpdateWindow", h)
	probePump(h)
	var rect [4]int32
	call("GetClientRect", h, uintptr(unsafe.Pointer(&rect)))
	f := canvas()
	f.paint(948, 734, 16, 28, snow)
	f.paint(867, 778, 186, 14, snow)
	f.paint(867, 778, 46, 14, grass)
	pos := image.Pt(50, 60)
	ticks := 0
	reasonPump := pressTarget(h, target{point: pos}, func() string {
		return holdPump(make(chan struct{}), h, rect, pos, layout{f, 960, 785, 1}, func() bool {
			ticks++
			if ticks == 8 {
				f.paint(867, 778, 186, 14, grass)
			}
			return true
		}, 25, 100, time.Now().Add(3*time.Second))
	})
	if reasonPump != "" || ticks != 8 || walkDown(1) {
		t.Fatalf("pump %s %d", reasonPump, ticks)
	}
	probePump(h)
	step := liveStep{from: image.Pt(50, 60), to: image.Pt(220, 110)}
	reason := pressTarget(h, target{point: step.from}, func() string {
		time.Sleep(60 * time.Millisecond)
		if call("GetAsyncKeyState", 1)&0x8000 == 0 {
			return "button not held"
		}
		return liveHold(h, rect, step)
	})
	if reason != "" {
		t.Fatal(reason)
	}
	time.Sleep(50 * time.Millisecond)
	probePump(h)
	dest := point{220, 110}
	call("ClientToScreen", h, uintptr(unsafe.Pointer(&dest)))
	if !cursorAt(dest) || call("GetAsyncKeyState", 1)&0x8000 != 0 {
		t.Fatal("drag/release failed")
	}
}

func TestWindowsServicesWidgetPlacement(t *testing.T) {
	for _, r := range []int32{0, 480, 1440, 3440} {
		if scaledPosition(-1, r, r/2) != r/2 || scaledPosition(10000, r, 0) != r {
			t.Fatal(r)
		}
		for x := int32(0); x <= r; x++ {
			if scaledPosition(relativePosition(x, r), r, 0) != x {
				t.Fatal(x, r)
			}
		}
	}
}
