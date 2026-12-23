package main

import (
	"time"
	"unsafe"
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
func borderFrame(h uintptr, f frame, rect [4]int32) observation {
	l, state := locate(f, "border")
	if state == "" {
		if deal.phase == "reply" {
			return observation{Done: true, State: "Меню закрыто"}
		}
		return observation{Error: "Меню не найдено"}
	}
	amount, ok := l.amount()
	op, note, stop := deal.step(amount, ok, l.message(), time.Now())
	if stop {
		return observation{Error: note}
	}
	if op != "" {
		t, valid := resolve(l, "border", op)
		var latest [4]int32
		if !valid || call("GetClientRect", h, uintptr(unsafe.Pointer(&latest))) == 0 || latest != rect || !sendTarget(h, t) {
			return observation{Error: "Клик не отправлен"}
		}
	}
	return observation{Window: h, State: note}
}
