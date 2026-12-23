package main

import (
	"fmt"
	"time"
)

type negotiation struct {
	limit, last, stable, previous int
	phase                         string
	baseline, response            reply
	delay                         time.Duration
	ready, since                  time.Time
}

func (q *negotiation) step(amount int, readable bool, text reply, now time.Time) (string, string, bool) {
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
	if amount != q.previous {
		q.previous = amount
		q.stable = 0
	}
	q.stable++
	if q.stable < 2 {
		return "", "Проверяю сумму", false
	}
	send := func(action, phase, note string) (string, string, bool) {
		q.phase = phase
		q.last = amount
		q.since = now
		q.ready = now.Add(q.delay)
		q.stable = 0
		return action, note, false
	}
	if q.phase == "reply" {
		if amount != q.last {
			return "", "Сумма изменилась", true
		}
		// Only react to a stable replacement of the NPC prompt. Never increase
		// just because time has passed or a button disappeared.
		if !text.different(q.baseline) {
			q.response = reply{}
			return "", "Жду ответа NPC", false
		}
		if q.response == (reply{}) || text.different(q.response) {
			q.response = text
			return "", "Проверяю ответ", false
		}
		if amount >= q.limit {
			return "", "Достигнут лимит", true
		}
		return send("plus", "increase", "Повышаю сумму")
	}
	if q.phase == "increase" || q.phase == "decrease" {
		if amount == q.last {
			if elapsed > q.delay+2*time.Second {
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
	q.baseline = text
	q.response = reply{}
	return send("offer", "reply", fmt.Sprintf("Предлагаю $%d", amount))
}
