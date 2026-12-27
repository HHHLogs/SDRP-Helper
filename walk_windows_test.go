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

func TestRouteWalkScanCodes(t *testing.T) {
	for _, vk := range walkKeys {
		if vk == 1 {
			continue
		}
		down, ok := walkKeyboard(vk, true)
		up, ok2 := walkKeyboard(vk, false)
		if !ok || !ok2 || down.Kind != 1 || down.DX&65535 != 0 || down.DX>>16 == 0 || down.DY&8 == 0 || up.DX != down.DX || up.DY != down.DY|2 || up.Data != 0 {
			t.Fatal(vk, down, up)
		}
		if (vk == 37 || vk == 39) != (down.DY&1 != 0) {
			t.Fatal("extended key", vk, down)
		}
	}
}

func TestRouteCameraInput(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	defer physicalPixels()()
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80c00100, 80, 80, 500, 340, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("window")
	}
	defer call("DestroyWindow", h)
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("UpdateWindow", h)
	probePump(h)
	w := walker{window: h, align: alignment{active: true}}
	defer w.stop("", "", false)
	if reason := w.turnCamera(6, -4, time.Now()); reason != "" {
		t.Fatal(reason)
	}
	var down, up bool
	moves := 0
	var m winMessage
	for i := 0; i < 7; i++ {
		time.Sleep(35 * time.Millisecond)
		for call("PeekMessageW", uintptr(unsafe.Pointer(&m)), h, 0x200, 0x209, 1) != 0 {
			switch m.message {
			case 0x204:
				down = true
			case 0x200:
				if down && !up && m.wparam&2 != 0 {
					moves++
				}
			case 0x205:
				up = true
			}
		}
		if w.align.drag {
			if reason := w.cameraTick(w.align.next); reason != "" {
				t.Fatal(reason)
			}
		}
	}
	if !down || !up || moves < 2 || walkDown(2) {
		t.Fatalf("RMB down=%v moves=%d up=%v", down, moves, up)
	}
	if reason := w.turnCamera(6, -4, time.Now()); reason != "" {
		t.Fatal(reason)
	}
	w.stop("", "", false)
	time.Sleep(50 * time.Millisecond)
	if walkDown(2) {
		t.Fatal("stuck RMB")
	}
	w.align = alignment{dx: -6, unchanged: 1}
	if reason := w.turnCamera(-6, 0, time.Now()); reason != "" {
		t.Fatal(reason)
	}
	time.Sleep(50 * time.Millisecond)
	if !walkDown(37) {
		t.Fatal("no fallback")
	}
	w.stop("", "", false)
	time.Sleep(50 * time.Millisecond)
	if walkDown(37) {
		t.Fatal("stuck arrow")
	}
}
