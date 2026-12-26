package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRouteProtocol(t *testing.T) {
	b := &routeBridge{dir: t.TempDir(), secret: "local", saved: map[string]routePath{}, focused: func() bool { return true }}
	send := func(p routeReport, key string) routeCommand {
		data, _ := json.Marshal(p)
		req := httptest.NewRequest("POST", "/route", bytes.NewReader(data))
		req.Header.Set("X-SDRP", key)
		w := httptest.NewRecorder()
		b.respond(w, req, b.secret)
		if key != "local" {
			if w.Code != 403 {
				t.Fatal(w.Code)
			}
			return routeCommand{}
		}
		var cmd routeCommand
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &cmd) != nil {
			t.Fatal(w.Body.String())
		}
		return cmd
	}
	p := routeReport{Session: "session-01", Ready: true}
	send(p, "wrong")
	cmd := routeCommand{Mode: "record", routePath: routePath{Name: "Причал", Car: 1, NPC: 2}, Batch: 2, Delay: 200, Limit: 60}
	if b.begin(cmd, time.Now()) == "" {
		t.Fatal("unpaired")
	}
	send(p, "local")
	if err := b.begin(cmd, time.Now()); err != "" {
		t.Fatal(err)
	}
	p.ID = send(p, "local").ID
	for _, x := range []float64{-51, -50, -39, -15, 0, 34, 53} {
		p.Position = &routePoint{x, 21}
		send(p, "local")
	}
	b.finishRecording()
	if !b.status.Success || b.status.Count != 6 {
		t.Fatal(b.status)
	}
	data, err := os.ReadFile(b.dir + "/routes.json")
	b.saved = nil
	if err != nil || json.Unmarshal(data, &b.saved) != nil || len(b.saved[cmd.Name].Points) != 6 {
		t.Fatal("save")
	}
	if b.begin(cmd, time.Now()) == "" {
		t.Fatal("duplicate name")
	}
	cmd.Mode = "play"
	cmd.Car = 2
	if err := b.begin(cmd, time.Now()); err != "" {
		t.Fatal(err)
	}
	next := send(p, "local")
	if next.ID == p.ID || next.Car != 1 || next.NPC != 2 || len(next.Points) != 6 {
		t.Fatal(next)
	}
	p.ID = next.ID
	p.Cycles = 1
	p.Filled, p.Capacity = 7, 14
	p.Percent = 50
	send(p, "local")
	if !b.status.Running || b.status.Cycles != 1 {
		t.Fatal(b.status)
	}
	p.Cycles = 2
	p.Filled = 14
	p.Percent = 100
	p.Done = true
	if send(p, "local").Mode != "idle" || !b.status.Success {
		t.Fatal("not finished")
	}
}
func TestRouteGuard(t *testing.T) {
	for _, reason := range []string{"focus", "timeout", "heartbeat", "interface", "npc", "partial", "cancel"} {
		now := time.Now()
		focus := true
		b := routeBridge{last: now, focused: func() bool { return focus }}
		cmd := routeCommand{Mode: "play", routePath: routePath{Car: 2, NPC: 1}, Batch: 3, Limit: 10}
		if b.begin(cmd, now) != "" {
			t.Fatal(reason)
		}
		p := routeReport{Ready: true, Session: "session-01", ID: b.cmd.ID}
		switch reason {
		case "focus":
			focus = false
		case "timeout":
			now = now.Add(11 * time.Second)
			b.last = now
		case "heartbeat":
			now = now.Add(3 * time.Second)
		case "interface":
			p.Ready = false
		case "npc":
			p.Error = "Нет товара"
		case "partial":
			p.Done = true
			p.Capacity, p.Filled, p.Percent = 14, 13, 92
		case "cancel":
			b.stop("Остановлено", "", false)
		}
		if b.accept(p, now).Mode != "idle" || b.status.Running || b.status.Success {
			t.Fatal(reason)
		}
	}
}
func TestRoutePlace(t *testing.T) {
	data := place("test-local")
	var root struct {
		Items []struct {
			Class string `xml:"class,attr"`
		} `xml:"Item"`
	}
	if err := xml.Unmarshal(data, &root); err != nil || len(root.Items) != 4 {
		t.Fatal(err)
	}
	for _, v := range []string{"RouteServer", "RouteClient", "RouteMap", "RouteCore", "test-local", "PathfindingService", "IsStudio", "WindowFocusReleased"} {
		if !strings.Contains(string(data), v) {
			t.Fatal(v)
		}
	}
	if strings.Contains(string(data), "__LOCAL_KEY__") {
		t.Fatal("template")
	}
	if path := os.Getenv("EXPORT_PLACE"); path != "" {
		if err := os.WriteFile(path, place(""), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRouteLoopback(t *testing.T) {
	b := &routeBridge{dir: t.TempDir(), focused: func() bool { return true }}
	if err := b.enable(); err != nil {
		t.Fatal(err)
	}
	defer b.disable()
	request := func(id int) routeCommand {
		p := routeReport{ID: id, Ready: true, Session: "integration-1"}
		data, _ := json.Marshal(p)
		req, err := http.NewRequest("POST", "http://"+routeAddr+"/route", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-SDRP", b.secret)
		c := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}}
		defer c.CloseIdleConnections()
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var cmd routeCommand
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&cmd) != nil {
			t.Fatal("loopback response")
		}
		return cmd
	}
	request(0)
	b.Lock()
	reason := b.begin(routeCommand{Mode: "play", routePath: routePath{Car: 1, NPC: 2}, Batch: 2, Delay: 500, Limit: 90}, time.Now())
	b.Unlock()
	if reason != "" {
		t.Fatal(reason)
	}
	if c := request(0); c.Mode != "play" || c.NPC != 2 || c.Batch != 2 {
		t.Fatal(c)
	}
	b.Lock()
	b.stop("cancel", "", false)
	b.Unlock()
	if c := request(1); c.Mode != "idle" {
		t.Fatal(c)
	}
}
