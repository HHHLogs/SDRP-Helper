package main

import (
	"time"
	"unsafe"
)

// A physical registered hotkey grants one short-lived input attempt.
var armed struct {
	key    string
	window uintptr
	until  time.Time
}

func act(id string, previous uintptr, action, key string) observation {
	allowed := armed.window != 0 && previous == armed.window && key == armed.key && time.Now().Before(armed.until) && validAction(id, action)
	armed.window = 0
	if !allowed {
		return observation{Error: "Нажмите бинд заново"}
	}
	return captureMenu(id, previous, action)
}

// Win64 INPUT is 40 bytes. Its union starts at offset 8.
type winInput struct {
	Kind, Pad uint32
	Payload   [32]byte
}

func sendTarget(h uintptr, t target) bool {
	var events [2]winInput
	for _, vk := range []uintptr{1, 2, 16, 17, 18, 91, 92} {
		if call("GetAsyncKeyState", vk)&0x8000 != 0 {
			return false
		}
	}
	if h == 0 || call("GetForegroundWindow") != h {
		return false
	}
	if t.key != 0 {
		for i := range events {
			events[i].Kind = 1
			events[i].Payload[0] = t.key
			events[i].Payload[4] = byte(i * 2) // KEYEVENTF_KEYUP
		}
	} else {
		p := point{int32(t.point.X), int32(t.point.Y)}
		if call("ClientToScreen", h, uintptr(unsafe.Pointer(&p))) == 0 {
			return false
		}
		packed := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
		if call("WindowFromPoint", packed) != h || call("GetForegroundWindow") != h {
			return false
		}
		if call("SetCursorPos", uintptr(p.X), uintptr(p.Y)) == 0 {
			return false
		}
		var actual point
		if call("GetCursorPos", uintptr(unsafe.Pointer(&actual))) == 0 || actual != p || call("WindowFromPoint", packed) != h {
			return false
		}
		events[0].Payload[12] = 2 // MOUSEEVENTF_LEFTDOWN
		events[1].Payload[12] = 4 // MOUSEEVENTF_LEFTUP
	}
	if call("GetForegroundWindow") != h {
		return false
	}
	n := call("SendInput", 2, uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(events[0]))
	if n == 1 {
		call("SendInput", 1, uintptr(unsafe.Pointer(&events[1])), unsafe.Sizeof(events[1]))
	}
	return n == 2
}
