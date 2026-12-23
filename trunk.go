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
	red                 int
	cells               [7]cell
	centers             [7]image.Point
	selected            int // one-based
	backpack, uncertain bool
	box                 image.Point
}
type loading struct {
	grid         grid
	menu         string
	size         int
	slot         int
	stage        string
	since, ready time.Time
	stable       int
	delay        time.Duration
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
	switch q.stage {
	case "choose":
		for q.slot < q.size && v.cells[q.slot] == packed {
			q.slot++
		}
		if q.slot == q.size {
			return decision{status: "Все слоты заполнены", done: true}
		}
		if v.cells[q.slot] != vacant {
			if elapsed > 4*time.Second {
				return fail("Не удалось прочитать слот")
			}
			return decision{status: "Проверяю слот"}
		}
		if now.Before(q.ready) {
			return decision{status: "Подготовка"}
		}
		q.enter("bag", now)
		r := decision{status: fmt.Sprintf("Слот %d · Backpack", q.slot+1)}
		if v.selected != q.slot+1 || !v.backpack {
			r.click = v.centers[q.slot]
		}
		q.ready = now.Add(q.delay)
		return r
	case "bag":
		if elapsed > 6*time.Second {
			return fail("Рюкзак не распознан")
		}
		if !v.backpack || v.selected != q.slot+1 || now.Before(q.ready) {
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
		q.enter("fill", now)
		return decision{status: fmt.Sprintf("Загрузка · %d/%d", q.slot+1, q.size), click: v.box}
	case "fill":
		if elapsed > 2*time.Minute {
			return fail("Слот не подтвердил загрузку")
		}
		if v.red < 9 && v.cells[q.slot] == packed && v.selected != q.slot+1 {
			q.stable++
			if q.stable >= 3 {
				q.slot++
				q.enter("choose", now)
				q.ready = now.Add(q.delay)
				if q.slot == q.size {
					return decision{status: "Все слоты заполнены", done: true}
				}
				return decision{status: "Слот заполнен"}
			}
		} else {
			q.stable = 0
		}
		return decision{status: fmt.Sprintf("Жду заполнения · %d/%d", q.slot+1, q.size)}
	}
	return fail("Ошибка очереди")
}
