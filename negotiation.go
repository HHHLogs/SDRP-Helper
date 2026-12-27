package main

import (
	"fmt"
	"time"
)

type negotiation struct {
	limit, last, stable, previous int
	phase                         string
	anchor                        layout
	gray                          bool
	missing                       int
	delay                         time.Duration
	ready, since                  time.Time
}

func (q *negotiation) step(amount int, readable bool, gray bool, now time.Time) (string, string, bool) {
	if q.phase == "" {
		q.phase = "start"
		q.since = now
		q.ready = now.Add(q.delay)
		q.previous = -1
	}
	if now.Before(q.ready) {
		return "", "Ожидание", false
	}
	elapsed := now.Sub(q.since)
	if elapsed > q.delay+12*time.Second {
		return "", "Нет ответа NPC", true
	}
	if !readable {
		q.stable = 0
		if elapsed > q.delay+3*time.Second {
			return "", "Сумма не распознана", true
		}
		return "", "Проверяю сумму", false
	}
	if amount != q.previous || gray != q.gray {
		q.gray = gray
		q.previous = amount
		q.stable = 0
	}
	q.stable++
	if q.stable < 2 {
		return "", fmt.Sprintf("Сумма $%d · лимит $%d", amount, q.limit), false
	}
	send := func(action, phase, note string) (string, string, bool) {
		q.phase = phase
		q.last = amount
		q.since = now
		q.ready = now.Add(q.delay)
		q.stable = 0
		return action, note, false
	}
	if q.phase == "reply" || (q.phase == "start" && gray) {
		if q.phase == "reply" && amount != q.last {
			return "", "Сумма изменилась", true
		}
		if !gray {
			return "", "Жду ответа NPC", false
		}
		if amount >= q.limit {
			return "", "Достигнут лимит", true
		}
		return send("plus", "increase", "Повышаю сумму")
	}
	if q.phase == "increase" || q.phase == "decrease" {
		if amount == q.last {
			if elapsed > q.delay+2*time.Second {
				if q.phase == "decrease" {
					return "", fmt.Sprintf("Не удалось снизить $%d · лимит $%d", amount, q.limit), true
				}
				return "", "Сумма не изменилась", true
			}
			return "", "Жду изменения суммы", false
		}
		if q.phase == "increase" && (amount < q.last || amount > q.limit) {
			return "", "Достигнут лимит", true
		}
		if q.phase == "decrease" && amount > q.last {
			return "", "Неверный шаг", true
		}
	}
	if amount > q.limit {
		return send("minus", "decrease", "Снижаю до лимита")
	}
	if amount == 0 {
		return send("plus", "increase", "Выбираю сумму")
	}
	if gray {
		return "", "Жду активации Raise", false
	}
	return send("offer", "reply", fmt.Sprintf("Предлагаю $%d", amount))
}

// Keep geometry only. The captured pixels belong to the current frame.
func (q *negotiation) inspect(f frame, now time.Time) (layout, string, string, bool) {
	l := q.anchor
	l.frame = f
	if l.approved() {
		return l, "", "APPROVED", true
	}
	gray := false
	if l.s > 0 && l.grayRaise() {
		gray = true
	} else if l.s == 0 || !l.controls() {
		var state string
		l, state = locate(f, "border")
		if state == "" {
			q.stable = 0
			q.missing++
			if q.missing >= 4 {
				return l, "", "Меню закрыто", true
			}
			return l, "", "Проверяю меню", false
		}
		if row, ok := l.alignOffer(); ok {
			l = row
			state = "Предложение суммы"
			if l.grayRaise() {
				state = "Raise"
			}
		}
		if l.approved() {
			return l, "", "APPROVED", true
		}
		gray = state == "Raise"
	}
	q.missing = 0
	q.anchor = layout{x: l.x, y: l.y, s: l.s}
	amount, ok := l.amount()
	if !ok {
		if row, found := l.alignOffer(); found {
			l = row
			amount, ok = l.amount()
			gray = l.grayRaise()
			q.anchor = layout{x: l.x, y: l.y, s: l.s}
		}
	}
	op, note, stop := q.step(amount, ok, gray, now)
	return l, op, note, stop
}

// Recheck the current frame after cursor movement, without advancing the
// state machine or submitting a stale amount.
func (q *negotiation) validateOffer(l layout, op string) string {
	if l.approved() {
		return "APPROVED"
	}
	if !l.controls() && !l.grayRaise() {
		return "Кнопки КПП сместились"
	}
	value, ok := l.amount()
	if !ok || value != q.last {
		return "Сумма изменилась перед кликом"
	}
	if op == "offer" && (value <= 0 || value > q.limit || l.grayRaise()) {
		return "Предложение недоступно"
	}
	return ""
}
