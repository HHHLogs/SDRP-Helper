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
	step := liveStep{from: image.Pt(50, 60), to: image.Pt(220, 110)}
	reason := pressTarget(h, target{point: step.from}, func() string {
		time.Sleep(60 * time.Millisecond)
		if call("GetAsyncKeyState", 1)&0x8000 == 0 {
			return "button not held"
		}
		return liveHold(h, rect, step, &liveRun{id: "storage"}, frame{}, nil)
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
