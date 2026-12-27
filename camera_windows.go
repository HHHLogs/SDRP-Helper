package main

import "time"

type alignment struct {
	active        bool
	next          time.Time
	tries, stable int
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
func (w *walker) alignStep() {
	a := &w.align
	if time.Now().Before(a.next) {
		return
	}
	if a.tries >= 18 {
		w.stop("Стоп", "Ракурс не совпал · вернитесь на старт", false)
		return
	}
	a.tries++
	a.next = time.Now().Add(180 * time.Millisecond)
	dx, dy, ok := cameraOffset(w.tape.View, captureAngle(w.window))
	if !ok {
		a.stable = 0
		return
	}
	if dx == 0 && dy == 0 {
		a.stable++
		if a.stable >= 2 {
			a.active = false
			w.replay.base = int(time.Since(w.start).Milliseconds())
			w.status.Stage = "Повтор · " + w.tape.Name
		}
		return
	}
	a.stable = 0
	p, ok := cursor()
	if !ok || !w.foreground() || !visibleAt(w.window, p) || modifiersHeld() {
		return
	}
	// Ordinary right-drag, followed by a fresh visual check. Never start
	// movement on a predicted angle alone.
	if msg := inputEvent(winInput{Flags: 8}, "ПКМ"); msg != "" {
		w.stop("Стоп", msg, false)
		return
	}
	msg := releaseAfter(func() string {
		time.Sleep(32 * time.Millisecond)
		if !w.foreground() {
			return "Потеря фокуса"
		}
		err := inputEvent(winInput{Flags: move, DX: int32(dx * 3), DY: int32(dy * 3)}, "Камера")
		time.Sleep(32 * time.Millisecond)
		return err
	}, func() string { return inputEvent(winInput{Flags: 16}, "Отпускание ПКМ") })
	if msg != "" {
		w.stop("Стоп", msg, false)
	}
}
