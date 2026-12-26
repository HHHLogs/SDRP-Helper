package main

import (
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestRouteWalkInput(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	defer physicalPixels()()
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Walk"))), 0x80c00000, 100, 100, 410, 200, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("window")
	}
	defer call("DestroyWindow", h)
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("UpdateWindow", h)
	probePump(h)
	if player(h) {
		t.Fatal("non-Roblox allowed")
	}
	w := walker{window: h, run: make(chan struct{})}
	defer w.stop("", "", false)
	if err := w.apply(walkStep{Mask: 3}); err != "" {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if walkMask(false)&3 != 3 {
		t.Fatal("W+A not pressed")
	}
	w.stop("stop", "", false)
	time.Sleep(50 * time.Millisecond)
	if walkMask(false)&3 != 0 {
		t.Fatal("stuck keys")
	}
}
