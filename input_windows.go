package main

import (
	"time"
	"unsafe"
)

// A physical hotkey can start one action or one bounded trunk queue.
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
		onPlayer := func() bool {
			hit := call("WindowFromPoint", packed)
			return hit == h || call("IsChild", h, hit) != 0
		}
		if !onPlayer() || call("GetForegroundWindow") != h {
			return false
		}
		if call("SetCursorPos", uintptr(p.X), uintptr(p.Y)) == 0 {
			return false
		}
		// Allow Roblox to receive the hover before the down event.
		time.Sleep(65 * time.Millisecond)
		var actual point
		if call("GetCursorPos", uintptr(unsafe.Pointer(&actual))) == 0 || actual.X-p.X > 2 || p.X-actual.X > 2 || actual.Y-p.Y > 2 || p.Y-actual.Y > 2 || !onPlayer() {
			return false
		}
		events[0].Payload[12] = 2 // MOUSEEVENTF_LEFTDOWN
		events[1].Payload[12] = 4 // MOUSEEVENTF_LEFTUP
	}
	if call("GetForegroundWindow") != h {
		return false
	}
	// A press and release in the same frame can be invisible to games
	// polling button state. Always send the release, even after focus loss.
	emit := func(i int) bool {
		return call("SendInput", 1, uintptr(unsafe.Pointer(&events[i])), unsafe.Sizeof(events[0])) == 1
	}
	if !emit(0) {
		return false
	}
	time.Sleep(80 * time.Millisecond)
	return emit(1) || emit(1)
}
