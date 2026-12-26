package main

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"
)

var capacities = [...]int{7, 1, 1, 3, 1, 1}

// Recheck the starting panel, then route only to unconfirmed dots.
type vehicleRun struct {
	verify, auditing, auditFull, resume bool
	checked                             compartments
	loading
	current, pending int
	full             compartments
	unchanged        int
	switchRetry      time.Time
	deadline         time.Time
	confirmations    int
	still            int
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
		// One retry is allowed only when the old dot remains selected.
		if n == r.current && !r.switchRetry.IsZero() {
			r.unchanged++
			if r.unchanged >= 3 && !now.Before(r.switchRetry) {
				r.switchRetry = time.Time{}
				return r.switchDot(l)
			}
		} else {
			r.unchanged = 0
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
		if r.resume {
			if next := r.full.next(6); next != 0 && next != n {
				return r.route(l, next, now)
			}
		}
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
			r.packedFrames = 0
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
	if r.stage == "fill" && v.red < 9 && v.cells[r.slot] == unknown && now.Sub(r.since) > time.Second && now.After(r.retryAt) {
		r.retryAt = now.Add(time.Second)
		if g, ok := l.frame.panelGrid(l.s, r.size); ok {
			r.grid = g
			v = l.readPanel(g, r.size)
		}
	}
	if r.auditing {
		return r.inspectPanel(l, v, now)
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
		((r.attempts == 1 && !(v.selected == r.slot+1 && v.backpack)) || (!v.backpack && v.selected == 0) || (v.backpack && v.selected > 0 && v.selected != r.slot+1))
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
	if r.full[r.current-1] && v.red < 9 {
		for _, c := range v.cells[:r.size] {
			if c == vacant {
				r.full[r.current-1] = false
				break
			}
		}
	}
	d := r.step(v, now)
	if r.verify && (d.failed && d.status == "Коробки закончились") {
		r.auditing = true
		r.open(r.current, now)
		return decision{status: "Коробки закончились · проверка"}
	}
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
	r.full[r.current-1] = true
	if next := r.full.next(r.current); next != 0 {
		return r.route(l, next, now)
	}
	if r.verify {
		r.auditing = true
		r.open(r.current, now)
		return decision{status: "Итоговая проверка"}
	}
	return decision{done: true, status: "Все отсеки заполнены"}
}

func (r *vehicleRun) switchDot(l layout) decision {
	t, ok := resolve(l, "cargo", strconv.Itoa(r.pending))
	if !ok {
		return fail("Не вижу точку следующего отсека")
	}
	return decision{click: t.point, status: fmt.Sprintf("Переход в отсек %d", r.pending)}
}
