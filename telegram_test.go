package main

import (
	"context"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestTelegramMonitor(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getUpdates") {
			io.WriteString(w, `{"ok":true,"result":[{"update_id":1,"message":{"chat":{"id":99},"text":"/status"}},{"update_id":2,"message":{"chat":{"id":1},"text":"/help"}},{"update_id":3,"message":{"chat":{"id":1},"text":"/session"}},{"update_id":4,"message":{"chat":{"id":1},"text":"/status"}}]}`)
			return
		}
		count.Add(1)
		io.WriteString(w, `{"ok":true,"result":{}}`)
	}))
	b := bot{client: server.Client(), base: server.URL, chat: "1", token: "local"}
	for _, state := range []string{"Запущен", "Запущен", "Потеря соединения", "Потеря соединения"} {
		if err := b.cycle(context.Background(), snapshot{State: state}); err != nil {
			t.Fatal(err)
		}
	}
	if count.Load() != 5 {
		t.Fatal(count.Load())
	}
	server.Close()
	if err := b.cycle(context.Background(), snapshot{State: "Выключен"}); err == nil || strings.Contains(err.Error(), "local") {
		t.Fatal("unsafe error")
	}
}
func TestVehicleAudit(t *testing.T) {
	var r vehicleRun
	r.verify = true
	now := time.Now()
	r.open(1, now)
	r.stage = "bag"
	r.since = now
	v := trunkView{selected: 1, backpack: true}
	v.cells[0] = vacant
	for i := 0; i < 4; i++ {
		r.advance(layout{}, v, now)
	}
	if r.auditing || r.depleted == "" || r.pending != 0 {
		t.Fatal("empty bag must not start audit")
	}
	r = vehicleRun{verify: true, full: compartments{true, true, true, true, true, false}}
	r.open(6, now)
	for i := 0; i < 3; i++ {
		r.advance(layout{}, trunkView{cells: [7]cell{packed}}, now)
	}
	if !r.auditing {
		t.Fatal("full car must start audit")
	}
	for n := 1; n <= 6; n++ {
		l, _ := vehicleRef(t, n)
		r.open(n, now)
		for i := range v.cells {
			v.cells[i] = packed
		}
		if n == 2 || n == 5 {
			v.cells[0] = vacant
		}
		var d decision
		for i := 0; i < 3; i++ {
			d = r.inspectPanel(l, v, now)
		}
		if n < 6 && (r.pending != n+1 || d.click == (image.Point{})) {
			t.Fatal(n, d)
		}
		if n == 6 && d.status != "Свободны · 2, 5" {
			t.Fatal(d)
		}
	}
	next := vehicleRun{resume: true, full: r.full}
	l, state := vehicleRef(t, 4)
	d := next.frame(l, state, now)
	if next.pending != 2 || d.click.X == 0 {
		t.Fatal(d)
	}
}
func TestTelegramRetryAfterOutage(t *testing.T) {
	var n atomic.Int32
	messages := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getUpdates") {
			io.WriteString(w, `{"ok":true,"result":[]}`)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") || r.Method != "POST" {
			t.Error("wrong endpoint")
		}
		body, _ := io.ReadAll(r.Body)
		messages <- string(body)
		if n.Add(1) == 1 {
			http.Error(w, "unavailable", 503)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	}))
	defer server.Close()
	b := bot{client: server.Client(), base: server.URL, chat: "33", token: "test"}
	ctx := context.Background()
	if b.cycle(ctx, snapshot{State: "Не отвечает"}) == nil {
		t.Fatal("accepted outage")
	}
	for i := 0; i < 2; i++ {
		if err := b.cycle(ctx, snapshot{State: "Запущен"}); err != nil {
			t.Fatal(err)
		}
	}
	if n.Load() != 3 {
		t.Fatal(n.Load())
	}
	for _, state := range []string{"Не отвечает", "Не отвечает", "Запущен"} {
		body := <-messages
		if !strings.Contains(body, state) || !strings.Contains(body, `"chat_id":"33"`) {
			t.Fatal(body)
		}
	}
}
