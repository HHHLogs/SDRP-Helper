package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAmount(t *testing.T) {
	files, _ := filepath.Glob("RobloxPlayerBeta_GTT*")
	files = append(files, "testdata/offer.png")
	for _, p := range files {
		f := still(t, p)
		l, state := locate(f, "border")
		v, ok := l.amount()
		if !ok || v != 1000 {
			t.Errorf("%s %s %v %v scale %v %v %v", p, state, v, ok, l.s, l.x, l.y)
		}
	}
}

func TestNegotiation(t *testing.T) {
	q := negotiation{limit: 1500, delay: time.Millisecond * 250}
	now := time.Now()
	if op, _, _ := q.step(2000, true, reply{}, now); op != "" {
		t.Fatal("missing initial delay")
	}
	var more reply
	for i := range more {
		more[i] = 0xFFFFFFFF
	}
	check := func(amount int, text reply, want string) {
		t.Helper()
		for i := 0; i < 2; i++ {
			now = now.Add(time.Second)
			op, note, stop := q.step(amount, true, text, now)
			if stop || i == 0 && op != "" || i == 1 && op != want {
				t.Fatal(amount, op, note, want)
			}
		}
	}
	check(2000, reply{}, "minus")
	check(1000, reply{}, "offer")
	check(1000, reply{}, "")
	check(1000, more, "plus")
	check(1500, reply{}, "offer")
	check(1500, reply{}, "")
	q.step(1500, true, more, now.Add(time.Second))
	op, _, stop := q.step(1500, true, more, now.Add(2*time.Second))
	if !stop || op != "" {
		t.Fatal("budget exceeded")
	}
}
func TestNegotiationNoBlindRetries(t *testing.T) {
	q := negotiation{limit: 2000}
	now := time.Now()
	q.step(1000, true, reply{}, now)
	q.step(1000, true, reply{}, now)
	for i := 1; i <= 15; i++ {
		op, _, stop := q.step(1000, true, reply{}, now.Add(time.Duration(i)*time.Second))
		if op != "" {
			t.Fatal("repeated without a request")
		}
		if stop {
			return
		}
	}
	t.Fatal("did not time out")
}
