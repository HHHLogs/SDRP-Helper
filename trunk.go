package main

import (
	"fmt"
	"image"
	"time"
)

type cell byte

const (
	unknown cell = iota
	vacant
	packed
)

type trunkView struct {
	red                          int
	cells                        [7]cell
	centers                      [7]image.Point
	selected                     int // one-based
	backpack, uncertain, takeOut bool
	box                          image.Point
}
type loading struct {
	grid             grid
	size             int
	slot             int
	filled           int // confirmed occupancy before the current item
	stage            string
	since, ready     time.Time
	stable           int
	closed, attempts int
	retryAt          time.Time
	sawProgress      bool
	packedFrames     int
	delay            time.Duration
}
type decision struct {
	status       string
	click        image.Point
	done, failed bool
}

func fail(msg string) decision { return decision{status: msg, failed: true} }
func (q *loading) enter(s string, now time.Time) {
	q.stage = s
	q.since = now
	q.stable = 0
}

func (q *loading) bagDeadline() time.Time {
	return q.since.Add(7*time.Second + 3*q.delay)
}

func (q *loading) openSlot(v trunkView, now time.Time) decision {
	q.attempts++
	q.closed = 0
	q.ready = now.Add(q.delay)
	q.retryAt = now.Add(max(1600*time.Millisecond, q.delay))
	return decision{status: fmt.Sprintf("Открываю слот %d · попытка %d/3", q.slot+1, q.attempts), click: v.centers[q.slot]}
}

// Every transition requires evidence in the current frame. A deadline only
// aborts a stalled operation, never advances the slot index.
func (q *loading) step(v trunkView, now time.Time) decision {
	if q.size == 0 {
		q.size = 7
	}
	if q.stage == "" {
		q.enter("choose", now)
		q.ready = now.Add(q.delay)
	}
	elapsed := now.Sub(q.since)
	packedCount, firstFree, freeCount := 0, -1, 0
	unclear := false
	for i, state := range v.cells[:q.size] {
		if state == packed {
			packedCount++
		}
		if state == unknown && firstFree < 0 {
			unclear = true
		}
		if state == vacant {
			freeCount++
			if firstFree < 0 {
				firstFree = i
			}
		}
	}
	switch q.stage {
	case "choose":
		if now.Before(q.ready) {
			return decision{status: "Подготовка"}
		}
		// The game can rearrange both rows after placing an item. Use the
		// current centres, including any gaps before the last clicked slot.
		if v.red >= 9 || unclear || packedCount < q.filled {
			if now.Sub(q.ready) > 4*time.Second {
				return fail("Не удалось прочитать слоты")
			}
			return decision{status: "Проверяю слоты"}
		}
		if packedCount == q.size {
			return decision{status: "Все слоты заполнены", done: true}
		}
		q.slot = firstFree
		q.filled = packedCount
		q.enter("bag", now)
		q.closed, q.attempts, q.packedFrames = 0, 0, 0
		if v.selected != q.slot+1 || !v.backpack {
			return q.openSlot(v, now)
		}
		q.ready = now.Add(q.delay)
		q.retryAt = q.ready
		return decision{status: fmt.Sprintf("Слот %d · Backpack", q.slot+1)}
	case "bag":
		if now.After(q.bagDeadline()) {
			return fail("Рюкзак не распознан")
		}
		// The game can finish a delayed placement while the bag opens.
		// Re-scan instead of clicking an occupied cell or marking the panel full.
		if v.red < 9 && v.cells[q.slot] == packed && packedCount > q.filled {
			q.packedFrames++
			if q.packedFrames >= 3 {
				q.filled = packedCount
				q.enter("choose", now)
				q.ready = now.Add(q.delay)
				return decision{status: "Обновляю очередь слотов"}
			}
		} else {
			q.packedFrames = 0
		}
		// Retry only a visibly closed, empty slot. A selected slot, a bag
		// still rendering, or an active progress bar must never be toggled.
		closed := !v.backpack && v.selected == 0
		otherSlot := v.backpack && v.selected > 0 && v.selected != q.slot+1
		if q.attempts < 3 && v.red < 9 && v.cells[q.slot] == vacant && (closed || otherSlot) {
			q.closed++
			if q.closed >= 3 && !now.Before(q.retryAt) {
				return q.openSlot(v, now)
			}
		} else {
			q.closed = 0
		}
		if v.takeOut || v.red >= 9 || v.cells[q.slot] == packed || !v.backpack || v.selected != q.slot+1 || now.Before(q.ready) {
			q.stable = 0
			return decision{status: "Жду рюкзак"}
		}
		if v.box == (image.Point{}) {
			if v.uncertain {
				q.stable = 0
				return decision{status: "Проверяю предметы"}
			}
			q.stable++
			if q.stable >= 4 {
				return fail("Коробки закончились")
			}
			return decision{status: "Ищу El Diablo Box"}
		}
		q.sawProgress = false
		q.enter("fill", now)
		return decision{status: fmt.Sprintf("Загрузка · %d/%d", q.slot+1, q.size), click: v.box}
	case "fill":
		if v.red >= 9 {
			q.sawProgress = true
		}
		if !q.sawProgress && elapsed > 10*time.Second && v.cells[q.slot] != packed && packedCount <= q.filled {
			return fail("Загрузка не началась · повторите бинд")
		}
		if elapsed > 2*time.Minute {
			return fail("Слот не подтвердил загрузку")
		}
		// A highlighted slot may already contain a box. The selection is
		// not a progress signal. Require a new stored box in three frames.
		complete := packedCount > q.filled && (v.cells[q.slot] == packed ||
			(packedCount+freeCount == q.size && v.selected > 0 && v.selected != q.slot+1))
		if v.red < 9 && complete {
			q.stable++
			if q.stable >= 3 {
				q.filled = packedCount
				if packedCount == q.size {
					return decision{status: "Все слоты заполнены", done: true}
				}
				q.enter("choose", now)
				q.ready = now.Add(q.delay)
				return decision{status: fmt.Sprintf("Заполнено %d/%d · ищу следующий слот", packedCount, q.size)}
			}
		} else {
			q.stable = 0
		}
		return decision{status: fmt.Sprintf("Жду заполнения · %d/%d", q.slot+1, q.size)}
	}
	return fail("Ошибка очереди")
}
