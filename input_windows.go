package main

import (
	"fmt"
	"image"
	"runtime"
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

// Apply physical coordinates consistently during both capture and input.
// Restore the WebView thread's DPI context immediately afterwards.
func physicalPixels() func() {
	runtime.LockOSThread()
	previous := call("SetThreadDpiAwarenessContext", ^uintptr(3)) // per monitor v2
	return func() {
		if previous != 0 {
			call("SetThreadDpiAwarenessContext", previous)
		}
		runtime.UnlockOSThread()
	}
}

func inputEvent(e winInput, stage string) string {
	n, _, err := user.NewProc("SendInput").Call(1, uintptr(unsafe.Pointer(&e)), unsafe.Sizeof(e))
	if n != 1 {
		return fmt.Sprintf("%s: Windows %v", stage, err)
	}
	return ""
}
func visibleAt(h uintptr, p point) bool {
	packed := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
	hit := call("WindowFromPoint", packed)
	return hit == h || call("IsChild", h, hit) != 0
}
func cursor() (point, bool) {
	var p point
	ok := call("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	return p, ok != 0
}
func modifiersHeld() bool {
	for _, vk := range []uintptr{1, 2, 16, 17, 18, 91, 92} {
		if call("GetAsyncKeyState", vk)&0x8000 != 0 {
			return true
		}
	}
	return false
}
func checkedInput(h uintptr, rect [4]int32, t target) string {
	var latest [4]int32
	if call("GetClientRect", h, uintptr(unsafe.Pointer(&latest))) == 0 || latest != rect {
		return "Размер окна изменился"
	}
	if t.key == 0 && !t.point.In(image.Rect(0, 0, int(rect[2]), int(rect[3]))) {
		return "Цель за пределами окна"
	}
	return sendTarget(h, t)
}

func sendTarget(h uintptr, t target) string {
	if h == 0 || call("GetForegroundWindow") != h {
		return "Фокус окна потерян"
	}
	if modifiersHeld() {
		return "Отпустите мышь и Ctrl/Alt/Shift"
	}
	var down, up winInput
	if t.key != 0 {
		down = winInput{Kind: 1, DX: int32(t.key)}
		up = down
		up.Data = 2
	} else {
		client := point{int32(t.point.X), int32(t.point.Y)}
		p := client
		if call("ClientToScreen", h, uintptr(unsafe.Pointer(&p))) == 0 {
			return "Нет координат окна"
		}
		if !visibleAt(h, p) {
			return "Кнопка перекрыта"
		}
		metric := func(i uintptr) int32 { return int32(call("GetSystemMetrics", i)) }
		x, okX := absolutePixel(p.X, metric(76), metric(78))
		y, okY := absolutePixel(p.Y, metric(77), metric(79))
		if !okX || !okY {
			return "Цель вне экрана"
		}
		events := mouseSequence(x, y)
		if err := inputEvent(events[0], "Наведение"); err != "" {
			return err
		}
		// Do not click if the player moved away or the game locked the cursor.
		time.Sleep(75 * time.Millisecond)
		actual, ok := cursor()
		if !ok || abs(int(actual.X-p.X)) > 4 || abs(int(actual.Y-p.Y)) > 4 {
			return "Курсор смещён или заблокирован"
		}
		if !visibleAt(h, p) || !visibleAt(h, actual) {
			return "Кнопка перекрыта"
		}
		if call("ClientToScreen", h, uintptr(unsafe.Pointer(&client))) == 0 || client != p {
			return "Окно сдвинулось"
		}
		down, up = events[1], events[2]
	}
	if modifiersHeld() {
		return "Ввод прерван пользователем"
	}
	if call("GetForegroundWindow") != h {
		return "Фокус окна потерян"
	}
	if err := inputEvent(down, "Нажатие"); err != "" {
		return err
	}
	// Never repeat DOWN. Always release, including after a focus change.
	time.Sleep(100 * time.Millisecond)
	if inputEvent(up, "Отпускание") != "" {
		return inputEvent(up, "Отпускание")
	}
	return ""
}
