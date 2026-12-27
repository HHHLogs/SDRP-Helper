package main

import (
	"time"
)

var deal *negotiation
var dealWindow uintptr

func borderTick(key string, delay, limit int, start bool) observation {
	if key == "" {
		deal = nil
		return observation{}
	}
	if start {
		if armed.key != key || armed.window == 0 || time.Now().After(armed.until) {
			return observation{Error: "Повторите бинд"}
		}
		if limit <= 0 || limit > 10000 {
			return observation{Error: "Проверьте лимит"}
		}
		dealWindow = armed.window
		armed.window = 0
		deal = &negotiation{limit: limit, delay: time.Duration(max(50, min(5000, delay))) * time.Millisecond}
	}
	if deal == nil {
		return observation{Error: "Переговоры остановлены"}
	}
	r := captureMenu("negotiate", dealWindow, "")
	if r.Error != "" || r.Done {
		deal = nil
	}
	return r
}
func borderFrame(h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
	l, op, note, stop := deal.inspect(f, time.Now())
	if stop {
		if note == "APPROVED" {
			return observation{Done: true, State: note}
		}
		return observation{Error: note}
	}
	if op != "" {
		t, valid := resolve(l, "border", op)
		if !valid {
			return observation{Error: "Кнопка не найдена"}
		}
		t.beforeClick = func() string {
			if !refresh() {
				return "Фокус Roblox потерян"
			}
			return deal.validateOffer(l, op)
		}
		if reason := checkedInput(h, rect, t); reason != "" {
			if reason == "APPROVED" {
				return observation{Done: true, State: reason}
			}
			return observation{Error: reason}
		}
	}
	return observation{Window: h, State: note}
}
