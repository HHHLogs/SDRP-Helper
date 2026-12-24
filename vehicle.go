package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var capacities = [...]int{7, 1, 1, 3, 1, 1}

// A run starts at the selected dot and wraps once. Never issue the same
// switch twice, even when the game is slow to update its highlighted dot.
type vehicleRun struct {
	loading
	current, pending, visited int
	deadline                  time.Time
	confirmations             int
}

func (r *vehicleRun) open(n int, now time.Time) {
	r.current = n
	r.pending = 0
	r.confirmations = 0
	r.loading = loading{size: capacities[n-1], delay: r.delay}
	r.deadline = now.Add(6 * time.Second)
}

func (r *vehicleRun) frame(l layout, state string, now time.Time) decision {
	n, _ := strconv.Atoi(strings.TrimPrefix(state, "Выбран отсек "))
	if state == "" {
		return fail("Меню отсеков закрыто")
	}
	if r.pending != 0 {
		if now.After(r.deadline) {
			return fail("Переход в отсек не подтверждён")
		}
		if n != 0 && n != r.pending && n != r.current {
			return fail("Выбран другой отсек")
		}
		if n == r.pending {
			r.confirmations++
		} else {
			r.confirmations = 0
		}
		if r.confirmations < 3 {
			return decision{status: fmt.Sprintf("Переход в отсек %d", r.pending)}
		}
		r.open(n, now)
	}
	if n < 1 || n > len(capacities) {
		return fail("Откройте отсек")
	}
	if r.current == 0 {
		r.open(n, now)
	}
	if n != r.current {
		return fail("Отсек сменился")
	}
	if r.grid.pitch == 0 {
		if now.After(r.deadline) {
			return fail("Не вижу ячейки отсека")
		}
		g, ok := l.frame.panelGrid(l.s, r.size)
		if !ok {
			return decision{status: fmt.Sprintf("Ищу ячейки · отсек %d", n)}
		}
		r.grid = g
	}
	return r.advance(l, l.readPanel(r.grid, r.size), now)
}

func (r *vehicleRun) advance(l layout, v trunkView, now time.Time) decision {
	d := r.step(v, now)
	if !d.done {
		r.confirmations = 0
		d.status = fmt.Sprintf("Отсек %d · %s", r.current, d.status)
		return d
	}
	// A compartment that was full on arrival also needs stable visual evidence.
	if r.stage == "choose" {
		r.confirmations++
		if r.confirmations < 3 {
			return decision{status: "Проверяю заполнение отсека"}
		}
	}
	r.visited++
	if r.visited == len(capacities) {
		return decision{done: true, status: "Все отсеки заполнены"}
	}
	next := r.current%len(capacities) + 1
	t, ok := resolve(l, "cargo", strconv.Itoa(next))
	if !ok {
		return fail("Не вижу точку следующего отсека")
	}
	r.pending = next
	r.confirmations = 0
	r.deadline = now.Add(6 * time.Second)
	return decision{click: t.point, status: fmt.Sprintf("Переход в отсек %d", next)}
}
