package main

import (
	"fmt"
	"image"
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
	still                     int
}

func (r *vehicleRun) open(n int, now time.Time) {
	r.still = 0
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
	// While the camera pans, the selected dot can stay fixed for several
	// frames before the world-space slot stops moving. Validate the old
	// anchor locally, only searching the whole frame when tracking is lost.
	var v trunkView
	if r.grid.pitch != 0 {
		v = l.readPanel(r.grid, r.size)
	}
	if r.stage != "fill" {
		if r.stage == "bag" && now.After(r.bagDeadline()) {
			return fail("Рюкзак не распознан")
		}
		if r.stage != "bag" && now.After(r.deadline) && r.still < 3 {
			return fail("Положение слота не подтвердилось")
		}
		if r.grid.pitch == 0 || !r.tracked(v) {
			r.still = 0
			r.confirmations = 0
			r.closed = 0
			r.stable = 0
			g, ok := l.frame.panelGrid(l.s, r.size)
			if !ok {
				r.grid = grid{}
				return decision{status: fmt.Sprintf("Ищу ячейки · отсек %d", n)}
			}
			r.grid = g
			v = l.readPanel(g, r.size)
		}
		if r.still < 3 {
			r.still++
		}
		if r.still < 3 {
			return decision{status: fmt.Sprintf("Жду остановки камеры · отсек %d", n)}
		}
	}
	d := r.advance(l, v, now)
	if r.stage == "choose" && r.still == 3 {
		r.deadline = now.Add(6 * time.Second)
	}
	return d
}

func (r *vehicleRun) tracked(v trunkView) bool {
	if v.red >= 9 {
		return false
	}
	if r.stage == "bag" && v.backpack && v.selected == r.slot+1 {
		return true
	}
	for _, state := range v.cells[:r.size] {
		if state == unknown {
			return false
		}
	}
	return true
}

// Re-read the slot after the cursor glide, immediately before mouse down.
func (r *vehicleRun) slotReady(f frame, click image.Point) bool {
	v := f.readPanel(r.grid, r.size)
	return v.red < 9 && v.cells[r.slot] == vacant && v.centers[r.slot] == click &&
		((r.attempts == 1 && !(v.selected == r.slot+1 && v.backpack)) || (!v.backpack && v.selected == 0))
}

// A cancelled glide did not send DOWN. Keep the original bag deadline
// but let the next stable location use the unspent click attempt.
func (r *vehicleRun) retarget(now time.Time) {
	r.attempts--
	r.grid = grid{}
	r.still = 0
	r.closed = 0
	r.retryAt = now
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
