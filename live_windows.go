package main

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

var live *liveRun
var learned = marks{}

func bindLive(dir string) {
	path := filepath.Join(dir, "visual.json")
	if b, e := os.ReadFile(path); e == nil {
		var m marks
		if json.Unmarshal(b, &m) == nil && m != nil {
			learned = m
		}
	}
	view.Bind("sdLearn", func(key, id string) string {
		if armed.window == 0 || armed.key != key || time.Now().After(armed.until) {
			return "Повторите бинд"
		}
		h := armed.window
		armed.window = 0
		result := readClient("", h, "", func(h uintptr, f frame, _ [4]int32, _ func() bool) observation {
			p, ok := cursor()
			if !ok || !visibleAt(h, p) || call("ScreenToClient", h, uintptr(unsafe.Pointer(&p))) == 0 {
				return observation{Error: "Курсор вне игры"}
			}
			data, err := f.learn(id, image.Pt(int(p.X), int(p.Y)))
			if err != "" {
				return observation{Error: err}
			}
			next := marks{}
			for k, m := range learned {
				next[k] = m
			}
			for k, m := range data {
				next[k] = m
			}
			raw, e := json.Marshal(next)
			if e != nil || writeSettings(path, string(raw)) != nil {
				return observation{Error: "Не удалось сохранить образец"}
			}
			learned = next
			return observation{}
		})
		return result.Error
	})
	view.Bind("sdHomes", func(names []string) []int {
		states := make([]int, len(names))
		if len(names) > 0 && len(names) <= 30 {
			readClient("", 0, "", func(_ uintptr, f frame, _ [4]int32, _ func() bool) observation {
				for i, n := range names {
					states[i] = homeState(f, learned, n)
				}
				return observation{}
			})
		}
		return states
	})
	view.Bind("sdLive", liveTick)
	view.Bind("sdGarage", pollGarage)
}

func liveTick(id, key string, start bool, goal int, out, premium bool) observation {
	if key == "" {
		if id == "fuel" {
			stopPump()
		}
		if live != nil && live.id == id {
			live = nil
		}
		return observation{}
	}
	if start {
		if armed.window == 0 || armed.key != key || time.Now().After(armed.until) {
			return observation{Error: "Нажмите бинд в Roblox"}
		}
		h := armed.window
		armed.window = 0
		if id == "fuel" && (goal < 1 || goal > 100) || id == "storage" && (goal < 1 || goal > 12) {
			return observation{Error: "Проверьте цель"}
		}
		if (id == "storage" || id == "garage") && !learned[id].valid() || id == "reward" && !learned["standard"].valid() && !(premium && learned["premium"].valid()) {
			return observation{Error: "Сначала запомните образец"}
		}
		stopPump()
		if id == "garage" {
			autoGarage.fired = true
			autoGarage.missing = 0
		}
		live = &liveRun{id: id, key: key, window: h, goal: goal, out: out, premium: premium, samples: learned, deadline: time.Now().Add(90 * time.Second)}
	}
	q := live
	if q == nil || q.id != id || q.key != key {
		return observation{Error: "Действие остановлено"}
	}
	if id == "fuel" {
		if start {
			startPump(*q)
		}
		if pump == nil {
			return observation{Error: "Заправка остановлена"}
		}
		select {
		case result := <-pump.result:
			pump = nil
			live = nil
			return result
		default:
			return observation{State: "Удерживаю заправку"}
		}
	}
	return advanceLive(q)
}
func advanceLive(q *liveRun) observation {
	result := readClient("", q.window, "", func(h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
		now := time.Now()
		previous := *q
		step := q.next(f, now)
		if step.from != (image.Point{}) {
			t := target{point: step.from, beforeClick: func() string {
				if !refresh() {
					return "Фокус Roblox потерян"
				}
				check := previous.next(f, time.Now())
				if check.from != step.from || check.to != step.to || previous.lock != q.lock || previous.bag != q.bag {
					return "Цель изменилась"
				}
				return ""
			}}
			var held func() string
			if step.to != (image.Point{}) {
				held = func() string { return liveHold(h, rect, step) }
			}
			if reason := pressTarget(h, t, held); reason != "" {
				return observation{Error: reason}
			}
		}
		return observation{State: step.status, Error: step.err, Done: step.done}
	})
	if live == q && (result.Error != "" || result.Done) {
		live = nil
	}
	return result
}
func liveHold(h uintptr, rect [4]int32, step liveStep) string {
	start, ok := cursor()
	if !ok {
		return "Нет курсора"
	}
	guard := func(prev point) bool {
		var current [4]int32
		return !hotkeyPending() && call("GetForegroundWindow") == h && cursorAt(prev) && visibleAt(h, prev) && call("GetClientRect", h, uintptr(unsafe.Pointer(&current))) != 0 && current == rect
	}
	end := point{int32(step.to.X), int32(step.to.Y)}
	if call("ClientToScreen", h, uintptr(unsafe.Pointer(&end))) == 0 || !visibleAt(h, end) {
		return "Слот перекрыт"
	}
	metric := func(id uintptr) int32 { return int32(call("GetSystemMetrics", id)) }
	time.Sleep(55 * time.Millisecond)
	err := glide(start, end, time.Sleep, func(prev, next point) string {
		if !guard(prev) || !visibleAt(h, next) {
			return "Перетаскивание прервано"
		}
		x, a := absolutePixel(next.X, metric(76), metric(78))
		y, b := absolutePixel(next.Y, metric(77), metric(79))
		if !a || !b {
			return "Слот вне экрана"
		}
		return inputEvent(mouseSequence(x, y)[0], "Перенос")
	})
	if err != "" {
		return err
	}
	time.Sleep(60 * time.Millisecond)
	if !guard(end) {
		return "Слот сместился"
	}
	return ""
}

var autoGarage struct {
	garageGate
	run *liveRun
}

func pollGarage(action string) observation {
	a := &autoGarage
	if action != "poll" {
		a.run = nil
		a.garageGate = garageGate{fired: action == "skip"}
		return observation{}
	}
	if live != nil || pump != nil || trunkRun != nil || deal != nil {
		a.run = nil
		return observation{}
	}
	if a.run != nil {
		r := advanceLive(a.run)
		if r.Error != "" || r.Done {
			a.run = nil
		}
		return r
	}
	if !learned["garage"].valid() || !learned["title"].valid() {
		return observation{Error: "Сначала запомните машину"}
	}
	var report observation
	readClient("garage", 0, "", func(h uintptr, f frame, _ [4]int32, _ func() bool) observation {
		l, _ := f.showroom()
		if a.ready(h, l.s != 0) {
			now := time.Now()
			q := liveRun{window: h, id: "garage", samples: learned, deadline: now.Add(12 * time.Second)}
			preview := q
			if step := preview.next(f, now); step.err != "" {
				report.State = step.err
			} else if step.from != (image.Point{}) {
				a.fired = true
				a.run = &q
				report.State = "Гараж открыт"
			}
		}
		return observation{}
	})
	return report
}
