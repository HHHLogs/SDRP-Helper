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
