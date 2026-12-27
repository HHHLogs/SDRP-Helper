package main

import (
	"image"
	"time"
	"unsafe"
)

// Only the UI thread owns pump. The worker owns the mouse press and always
// releases it before reporting a result, including on shutdown.
type fuelTask struct {
	cancel chan struct{}
	result chan observation
}

var pump *fuelTask

func stopPump() {
	if pump == nil {
		return
	}
	close(pump.cancel)
	<-pump.result
	pump = nil
}
func startPump(q liveRun) {
	task := &fuelTask{make(chan struct{}), make(chan observation, 1)}
	pump = task
	go func() {
		task.result <- readClient("fuel", q.window, "", func(h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
			l, state := f.vehicleMenu("fuel")
			if state == "" {
				return observation{Error: "Откройте заправку"}
			}
			initial, _ := l.gauge()
			if initial >= q.goal {
				return observation{State: state, Done: true}
			}
			pos := l.atXY(0, 39)
			t := target{point: pos, beforeClick: func() string {
				if stopped(task.cancel) || !refresh() {
					return "Заправка прервана"
				}
				check, s := f.vehicleMenu("fuel")
				if s == "" || check.atXY(0, 39) != pos {
					return "Кнопка заправки сместилась"
				}
				return ""
			}}
			reason := pressTarget(h, t, func() string {
				return holdPump(task.cancel, h, rect, pos, l, refresh, initial, q.goal, q.deadline)
			})
			if reason != "" {
				return observation{Error: reason}
			}
			return observation{State: "Заправка завершена", Done: true}
		})
	}()
}
func stopped(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}
func holdPump(cancel <-chan struct{}, h uintptr, rect [4]int32, pos image.Point, l layout, refresh func() bool, initial, goal int, deadline time.Time) string {
	tick := time.NewTicker(75 * time.Millisecond)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case <-cancel:
			return "Заправка остановлена"
		case now := <-tick.C:
			var current [4]int32
			p := point{int32(pos.X), int32(pos.Y)}
			if call("GetForegroundWindow") != h || call("GetClientRect", h, uintptr(unsafe.Pointer(&current))) == 0 || current != rect || call("ClientToScreen", h, uintptr(unsafe.Pointer(&p))) == 0 || !cursorAt(p) || !visibleAt(h, p) || !walkDown(1) || !refresh() {
				return "Заправка прервана"
			}
			// The held button can darken. Keep checking the anchored gauge and pump icon.
			level, ok := l.fuelBar()
			if !ok {
				return "Меню заправки исчезло"
			}
			if level >= goal {
				return ""
			}
			if level > initial {
				initial = level
				last = now
			}
			if now.After(deadline) || now.Sub(last) > 6*time.Second {
				return "Уровень топлива не растёт"
			}
		}
	}
}
