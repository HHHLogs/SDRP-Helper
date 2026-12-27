package main

import (
	"testing"
	"time"
)

func TestRouteAfterCargo(t *testing.T) {
	now := time.Now()
	w := walker{start: now, opts: walkOptions{AutoLoad: true, Repeat: 2}, status: walkStatus{Running: true}, tape: walkTape{Name: "X", Steps: []walkStep{{MS: 50, Mask: 1}, {MS: 200}}}}
	for i := 0; i <= 2; i++ {
		w.beginCargo(now)
		q := &vehicleRun{checked: compartments{true, true, true, true, true, true}, full: compartments{true, true, false, true, true, true}}
		w.cargo.phase = "load"
		w.cargo.queue = q
		if i == 0 {
			q.checked = compartments{}
			q.depleted = "Коробки закончились · отсек 3"
			w.cargoResult(observation{Error: "Коробки закончились · отсек 3"})
		} else {
			w.cargoResult(observation{Error: q.missing()})
		}
		if i == 2 {
			if w.status.Running || w.status.Success || w.status.Error != q.missing() {
				t.Fatal("repeat limit", w.status)
			}
			break
		}
		if w.cargo.phase != "close" || !w.status.Loading || !w.status.Running {
			t.Fatal("early resume", w.status)
		}
		now = now.Add(20 * time.Second)
		w.resumeWalk(now)
		count := 0
		for _, ms := range []int{0, 50, 200} {
			_, reason := w.replay.advance(w.tape, int(now.Sub(w.start).Milliseconds())+ms, 2, func(s walkStep) string { count++; return "" })
			if reason != "" {
				t.Fatal(reason)
			}
		}
		if count != 2 || w.replay.cycles != i+1 {
			t.Fatal(count, w.replay)
		}
	}
}
func TestRouteCargoStops(t *testing.T) {
	for _, out := range []observation{{Done: true, State: "Все отсеки заполнены"}, {Error: "Меню отсеков закрыто"}, {Error: "Свободны · 1, 2, 3, 4, 5, 6"}} {
		w := walker{opts: walkOptions{Repeat: 5}, status: walkStatus{Running: true, Loading: true}, cargo: routeCargo{phase: "load", queue: &vehicleRun{}}}
		w.cargoResult(out)
		if w.status.Running || w.status.Loading || w.status.Success != out.Done {
			t.Fatal(w.status)
		}
	}
}
