package main

import (
	"image"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Only the native button in this temporary window can satisfy the probe.
// BN_CLICKED proves that Windows delivered a complete click, not just a move.
var probeProc = windows.NewCallback(func(h, msg, w, l, id, ref uintptr) uintptr {
	if msg == 0x111 && w == 101 && l != 0 && call("GetDlgItem", h, 101) == l {
		call("SetWindowTextW", l, uintptr(unsafe.Pointer(wide("OK"))))
		return 0
	}
	r, _, _ := controls.NewProc("DefSubclassProc").Call(h, msg, w, l)
	return r
})

type winMessage struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	timestamp      uint32
	pt             point
	private        uint32
}

func probePump(h uintptr) {
	var m winMessage
	for call("PeekMessageW", uintptr(unsafe.Pointer(&m)), h, 0, 0, 1) != 0 {
		call("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
func probeClick(owner uintptr) string {
	defer physicalPixels()()
	if owner != 0 && call("GetForegroundWindow") != owner {
		return "Сначала откройте окно Helper"
	}
	x := (int(call("GetSystemMetrics", 0)) - 320) / 2
	y := (int(call("GetSystemMetrics", 1)) - 140) / 2
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("San Diego Helper"))), 0x80c00000, uintptr(x), uintptr(y), 320, 140, owner, 0, 0, 0)
	if h == 0 {
		return "Не удалось создать окно проверки"
	}
	defer call("DestroyWindow", h)
	ok, _, _ := controls.NewProc("SetWindowSubclass").Call(h, probeProc, 1, 0)
	if ok == 0 {
		return "Не удалось подключить проверку"
	}
	b := call("CreateWindowExW", 0, uintptr(unsafe.Pointer(wide("BUTTON"))), uintptr(unsafe.Pointer(wide("Проверка клика"))), 0x50000000, 30, 15, 240, 56, h, 101, 0, 0)
	if b == 0 {
		return "Не удалось создать кнопку"
	}
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("UpdateWindow", h)
	probePump(h)
	if reason := sendTarget(h, target{point: image.Pt(150, 43)}); reason != "" {
		return reason
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		probePump(h)
		if call("GetWindowTextLengthW", b) == 2 {
			return "Кнопка Windows получила клик"
		}
		time.Sleep(10 * time.Millisecond)
	}
	return "Windows не подтвердила клик"
}
