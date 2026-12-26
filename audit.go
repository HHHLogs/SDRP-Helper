package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (r *vehicleRun) route(l layout, next int, now time.Time) decision {
	r.pending = next
	r.unchanged = 0
	r.retries = 2
	r.confirmations = 0
	r.switchRetry = now.Add(1400 * time.Millisecond)
	r.deadline = now.Add(6 * time.Second)
	return r.switchDot(l)
}

// The audit can only select dots. It never opens a slot or sends an item.
func (r *vehicleRun) inspectPanel(l layout, v trunkView, now time.Time) decision {
	full := true
	for _, c := range v.cells[:r.size] {
		if c == unknown || v.red >= 9 {
			return decision{status: "Проверяю ячейки"}
		}
		if c == vacant {
			full = false
		}
	}
	if full != r.auditFull {
		r.auditFull = full
		r.confirmations = 0
	}
	r.confirmations++
	if r.confirmations < 3 {
		return decision{status: fmt.Sprintf("Проверка отсека %d", r.current)}
	}
	r.full[r.current-1] = full
	r.checked[r.current-1] = true
	if next := r.checked.next(r.current); next != 0 {
		return r.route(l, next, now)
	}
	if r.full.next(6) == 0 {
		return decision{done: true, status: "Все отсеки заполнены"}
	}
	return fail(r.missing())
}
func (r *vehicleRun) missing() string {
	var missing []string
	for i, ok := range r.full {
		if !ok {
			missing = append(missing, strconv.Itoa(i+1))
		}
	}
	return "Свободны · " + strings.Join(missing, ", ")
}
