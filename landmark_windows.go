package main

import (
	"encoding/json"
	"strings"
	"time"
)

// Consume a single physical hotkey. Capturing a view must never start input.
func (w *walker) landmark(key, raw string) string {
	h := armed.window
	if h == 0 || armed.key != key || time.Now().After(armed.until) {
		return "Подтвердите ориентир биндом в Roblox"
	}
	armed.window = 0
	var o walkOptions
	if !w.enabled || w.run != nil || json.Unmarshal([]byte(raw), &o) != nil {
		return "Включите Auto Route и остановите маршрут"
	}
	if !player(h) || call("GetForegroundWindow") != h {
		return "Перейдите в окно Roblox"
	}
	width, height := walkSize(h)
	ref := captureAngle(h)
	if call("GetForegroundWindow") != h {
		return "Фокус Roblox потерян"
	}
	return w.storeLandmark(o, walkTape{Name: strings.TrimSpace(o.Name), Width: width, Height: height, View: ref})
}

func (w *walker) storeLandmark(o walkOptions, mark walkTape) string {
	if mark.Name == "" || len([]rune(mark.Name)) > 32 {
		return "Укажите название маршрута"
	}
	if _, _, ok := cameraOffset(mark.View, mark.View); !ok {
		return "Выберите более различимый фон"
	}
	for i, t := range w.tapes {
		if t.Name != mark.Name {
			continue
		}
		if o.Mode != "play" {
			return "Имя занято · выберите маршрут в режиме повтора"
		}
		if t.Width != mark.Width || t.Height != mark.Height {
			return "Верните размер окна при записи"
		}
		next := append([]walkTape(nil), w.tapes...)
		next[i].View = mark.View
		if saveWalk(w.path, next) != nil {
			return "Не удалось сохранить ориентир"
		}
		w.tapes = next
		w.status = walkStatus{Stage: "Ориентир сохранён", Success: true}
		return ""
	}
	if o.Mode != "record" {
		return "Выберите маршрут"
	}
	w.draft = mark
	w.status = walkStatus{Stage: "Ориентир готов · запишите путь", Success: true}
	return ""
}
