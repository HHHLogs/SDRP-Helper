package main

import (
	"time"
	"unsafe"
)

type alignment struct {
	active                  bool
	next                    time.Time
	sweeps                  int
	tries, stable           int
	drag                    bool
	arrow                   uint16
	dx, dy, step, unchanged int
}

func captureAngle(h uintptr) []byte {
	var ref []byte
	readClient("camera", h, "", func(_ uintptr, f frame, _ [4]int32, _ func() bool) observation {
		ref = f.cameraView()
		return observation{}
	})
	return ref
}
func (w *walker) resetAngle() {
	w.align = alignment{active: len(w.tape.View) > 0 && w.opts.Camera, next: time.Now().Add(250 * time.Millisecond)}
	if w.align.active {
		w.status.Stage = "Восстанавливаю ракурс"
	}
}

// Keep button/key ownership across timer ticks so a stop can interrupt a
// drag without waiting for the entire gesture.
func (w *walker) releaseCamera() string {
	a := &w.align
	if a.drag {
		if err := inputEvent(winInput{Flags: 16}, "Отпускание ПКМ"); err != "" {
			return err
		}
		a.drag = false
	}
	if a.arrow != 0 {
		if err := w.apply(walkStep{}); err != "" {
			return err
		}
		a.arrow = 0
	}
	return ""
}

func (w *walker) turnCamera(dx, dy int, now time.Time) string {
	a := &w.align
	if !w.foreground() || modifiersHeld() || walkMask(true) != 0 {
		return "Освободите мышь и клавиши для поворота"
	}
	if dx == a.dx && dy == a.dy {
		a.unchanged++
	} else {
		a.unchanged = 0
	}
	a.dx, a.dy = dx, dy
	if a.unchanged >= 5 {
		return "Камера не реагирует · проверьте режим камеры"
	}
	// A horizontal turn can also use Roblox's keyboard camera controls.
	if dx != 0 && a.unchanged >= 2 {
		bit := uint16(1 << 8)
		if dx > 0 {
			bit = 1 << 9
		}
		if err := w.apply(walkStep{Mask: bit}); err != "" {
			return err
		}
		a.arrow = bit
		a.next = now.Add(time.Duration(min(90, 16+abs(dx)*4)) * time.Millisecond)
		w.status.Stage = "Поворот камеры · стрелки"
		return ""
	}
	width, height := walkSize(w.window)
	p := point{width / 2, height / 2}
	if call("ClientToScreen", w.window, uintptr(unsafe.Pointer(&p))) == 0 || !visibleAt(w.window, p) || !w.foreground() {
		return "Центр окна Roblox перекрыт"
	}
	if call("SetCursorPos", uintptr(p.X), uintptr(p.Y)) == 0 || !cursorAt(p) || !w.foreground() {
		return "Не удалось навести мышь в центр Roblox"
	}
	if err := inputEvent(winInput{Flags: 8}, "ПКМ"); err != "" {
		return err
	}
	a.drag = true
	a.step = 0
	a.next = now.Add(75 * time.Millisecond)
	w.status.Stage = "Поворот камеры · ПКМ"
	return ""
}

func (w *walker) cameraTick(now time.Time) string {
	a := &w.align
	if now.Before(a.next) {
		return ""
	}
	if !w.foreground() {
		return "Потеря фокуса"
	}
	if a.drag && a.step < 5 {
		if !walkDown(2) {
			return "ПКМ отпущена до поворота"
		}
		// Split relative motion across frames. Do not let Windows coalesce it.
		part := func(d int) int32 {
			n := d * (4 + min(2, a.unchanged)*2)
			return int32(n*(a.step+1)/5 - n*a.step/5)
		}
		x, y := part(a.dx), part(a.dy)
		a.step++
		a.next = now.Add(17 * time.Millisecond)
		if x == 0 && y == 0 {
			return ""
		}
		return inputEvent(winInput{Flags: move | 0x2000, DX: x, DY: y}, "Камера")
	}
	if a.drag || a.arrow != 0 {
		a.next = now.Add(155 * time.Millisecond)
		return w.releaseCamera()
	}
	if a.tries >= 18 {
		return "Ракурс не совпал · вернитесь на старт"
	}
	a.tries++
	a.next = now.Add(150 * time.Millisecond)
	dx, dy, ok := cameraOffset(w.tape.View, captureAngle(w.window))
	if !ok {
		a.stable = 0
		if a.sweeps >= 108 {
			return "Не вижу ориентир · проверьте старт и масштаб"
		}
		a.tries--
		a.sweeps++
		if a.sweeps == 36 || a.sweeps == 72 {
			dy := 18
			if a.sweeps == 72 {
				dy = -36
			}
			return w.turnCamera(0, dy, now)
		}
		if modifiersHeld() || walkMask(true) != 0 {
			return "Отпустите клавиши для поиска"
		}
		if err := w.apply(walkStep{Mask: rightTurn}); err != "" {
			return err
		}
		a.arrow = rightTurn
		a.next = time.Now().Add(120 * time.Millisecond)
		w.status.Stage = "Круговой поиск ориентира"
		return ""
	}
	if dx == 0 && dy == 0 {
		a.stable++
		if a.stable >= 2 {
			a.active = false
			w.replay.base = int(time.Since(w.start).Milliseconds())
			w.status.Stage = "Повтор · " + w.tape.Name
		}
		return ""
	}
	a.stable = 0
	return w.turnCamera(dx, dy, now)
}
