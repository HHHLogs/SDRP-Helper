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
	if op, _, _ := q.step(2000, true, false, now); op != "" {
		t.Fatal("missing initial delay")
	}
	more := true
	check := func(amount int, text bool, want string) {
		t.Helper()
		for i := 0; i < 2; i++ {
			now = now.Add(time.Second)
			op, note, stop := q.step(amount, true, text, now)
			if stop || i == 0 && op != "" || i == 1 && op != want {
				t.Fatal(amount, op, note, want)
			}
		}
	}
	check(2000, false, "minus")
	check(1000, false, "offer")
	check(1000, false, "")
	check(1000, more, "plus")
	check(1500, false, "offer")
	check(1500, false, "")
	q.step(1500, true, more, now.Add(time.Second))
	op, _, stop := q.step(1500, true, more, now.Add(2*time.Second))
	if !stop || op != "" {
		t.Fatal("budget exceeded")
	}
}
func TestNegotiationNoBlindRetries(t *testing.T) {
	q := negotiation{limit: 2000}
	now := time.Now()
	q.step(1000, true, false, now)
	q.step(1000, true, false, now)
	for i := 1; i <= 15; i++ {
		op, _, stop := q.step(1000, true, false, now.Add(time.Duration(i)*time.Second))
		if op != "" {
			t.Fatal("repeated without a request")
		}
		if stop {
			return
		}
	}
	t.Fatal("did not time out")
}

func TestNegotiationGrayFrame(t *testing.T) {
	f := still(t, "testdata/offer.png")
	now := time.Now()
	q := negotiation{limit: 2000}
	q.inspect(f, now)
	l, op, _, stop := q.inspect(f, now)
	if stop || op != "offer" {
		t.Fatal(op)
	}
	for y := 664; y < 715; y++ {
		for x := 1004; x < 1139; x++ {
			r, g, b := f.color(x, y)
			if r > g+30 && r > b+30 {
				i := (y*f.w + x) * 4
				f.pixels[i], f.pixels[i+1], f.pixels[i+2] = 87, 87, 87
			}
		}
	}
	if _, state := locate(f, "border"); state != "Raise" {
		t.Error("gray start", state)
	}
	if !l.grayRaise() {
		t.Fatal("grey button missed", l.x, l.y, l.s)
	}
	_, op, note, stop := q.inspect(f, now)
	if stop || op != "" {
		t.Fatal(note)
	}
	_, op, note, stop = q.inspect(f, now)
	if stop || op != "plus" {
		t.Fatal(note)
	}
	for i := 0; i < 4; i++ {
		_, op, note, stop = q.inspect(frame{}, now)
		if op != "" || stop != (i == 3) {
			t.Fatal(i, note)
		}
	}
}

func TestNegotiationRepeatedRaise(t *testing.T) {
	q := negotiation{limit: 2000}
	now := time.Now()
	for _, tc := range []struct {
		value  int
		gray   bool
		action string
		end    bool
	}{
		{1000, false, "offer", false}, {1000, true, "plus", false},
		{1250, true, "", false}, {1250, false, "offer", false},
		{1250, true, "plus", false}, {1500, false, "offer", false},
		{1500, true, "plus", false}, {2000, false, "offer", false},
		{2000, true, "", true},
	} {
		for i := 0; i < 2; i++ {
			now = now.Add(200 * time.Millisecond)
			op, note, stop := q.step(tc.value, true, tc.gray, now)
			if i == 0 && (stop || op != "") || i == 1 && (op != tc.action || stop != tc.end) {
				t.Fatal(tc, op, note)
			}
		}
	}
	q = negotiation{limit: 1200, phase: "increase", last: 1000, since: now}
	q.step(1500, true, false, now)
	if op, _, stop := q.step(1500, true, false, now); !stop || op != "" {
		t.Fatal("overshoot")
	}
}
