package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const routeAddr = "127.0.0.1:38971"

type routePoint struct{ X, Z float64 }
type routePath struct {
	Name     string
	Car, NPC int
	Points   []routePoint
}
type routeCommand struct {
	routePath
	ID, Batch, Delay, Limit int
	Mode                    string
}
type routeReport struct {
	Session                                           string
	ID, Cycles, Percent, Filled, Capacity, Bag, Coins int
	Stage, Error                                      string
	Ready, Done                                       bool
	Position                                          *routePoint
}
type routeStatus struct {
	Running, Connected, Success                                   bool
	Stage, Error, File                                            string
	Cycles, Percent, Seconds, Count, Filled, Capacity, Bag, Coins int
	Routes                                                        []routePath
}
type routeBridge struct {
	sync.Mutex
	dir, secret, session string
	server               *http.Server
	cmd                  routeCommand
	status               routeStatus
	saved                map[string]routePath
	last, start          time.Time
	focused              func() bool
}

func (b *routeBridge) enable() error {
	if b.server != nil {
		return nil
	}
	raw, _ := os.ReadFile(filepath.Join(b.dir, "routes.json"))
	json.Unmarshal(raw, &b.saved)
	if b.saved == nil {
		b.saved = map[string]routePath{}
	}
	keyPath := filepath.Join(b.dir, "studio.key")
	token, err := os.ReadFile(keyPath)
	if err != nil || len(token) != 32 {
		token = make([]byte, 32)
		if _, err = rand.Read(token); err != nil {
			return err
		}
		if err = os.WriteFile(keyPath, token, 0600); err != nil {
			return err
		}
	}
	b.secret = hex.EncodeToString(token)
	ln, err := net.Listen("tcp4", routeAddr)
	if err != nil {
		return err
	}
	b.server = &http.Server{ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 4096}
	tokenHeader := b.secret
	b.server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { b.respond(w, r, tokenHeader) })
	go b.server.Serve(ln)
	b.cmd.Mode = "idle"
	b.status = routeStatus{Stage: "Жду карту Studio"}
	return nil
}
func (b *routeBridge) disable() {
	b.stop("Выключено", "", false)
	if b.server != nil {
		b.server.Close()
		b.server = nil
	}
	b.last = time.Time{}
	b.session = ""
}
func (b *routeBridge) stop(stage, err string, ok bool) {
	b.status.Running = false
	b.status.Stage = stage
	b.status.Error = err
	b.status.Success = ok
	b.cmd.Mode = "idle"
	b.cmd.Points = nil
}
func (b *routeBridge) check(now time.Time) {
	b.status.Connected = !b.last.IsZero() && now.Sub(b.last) < 2500*time.Millisecond
	if !b.status.Running {
		return
	}
	b.status.Seconds = int(now.Sub(b.start) / time.Second)
	switch {
	case !b.focused():
		b.stop("Остановлено", "Фокус Studio потерян", false)
	case !b.status.Connected:
		b.stop("Остановлено", "Карта не отвечает", false)
	case b.status.Seconds >= b.cmd.Limit:
		b.stop("Остановлено", "Время истекло", false)
	}
}
func (b *routeBridge) begin(c routeCommand, now time.Time) string {
	b.check(now)
	if !b.status.Connected {
		return "Запустите карту в Studio · Play"
	}
	if !b.focused() {
		return "Откройте окно Roblox Studio"
	}
	if c.Batch < 1 || c.Batch > 14 || c.Delay < 0 || c.Delay > 10000 || c.Limit < 10 || c.Limit > 3600 || c.Car < 1 || c.Car > 2 || c.NPC < 1 || c.NPC > 2 {
		return "Проверьте настройки маршрута"
	}
	c.Points = nil
	c.Name = strings.TrimSpace(c.Name)
	switch c.Mode {
	case "record":
		if c.Name == "" || len([]rune(c.Name)) > 32 || len(b.saved) >= 20 {
			return "Укажите имя · до 20 маршрутов"
		}
		if _, ok := b.saved[c.Name]; ok {
			return "Имя занято"
		}
	case "play":
		if c.Name != "" {
			path, ok := b.saved[c.Name]
			if !ok {
				return "Маршрут не найден"
			}
			c.routePath = path
		}
	default:
		return "Неизвестный режим"
	}
	c.ID = b.cmd.ID + 1
	b.cmd = c
	b.start = now
	b.status = routeStatus{Connected: true, Running: true, Stage: "Запуск", File: b.status.File}
	return ""
}
func (b *routeBridge) finishRecording() {
	if len(b.cmd.Points) < 2 {
		b.stop("Остановлено", "Пройдите хотя бы две точки", false)
		return
	}
	path := b.cmd.routePath
	b.saved[path.Name] = path
	data, _ := json.Marshal(b.saved)
	if writeSettings(filepath.Join(b.dir, "routes.json"), string(data)) != nil {
		delete(b.saved, path.Name)
		b.stop("Ошибка", "Маршрут не записан", false)
		return
	}
	b.stop("Маршрут сохранён", "", true)
}
func (b *routeBridge) accept(p routeReport, now time.Time) routeCommand {
	b.check(now)
	if b.session != "" && p.Session != b.session && b.status.Connected {
		return routeCommand{Mode: "idle"}
	}
	b.session = p.Session
	if !p.Ready {
		b.last = time.Time{}
		if b.status.Running {
			b.stop("Остановлено", "Интерфейс карты изменился", false)
		}
	} else {
		b.last = now
	}
	if b.status.Running && p.ID == b.cmd.ID {
		switch {
		case p.Error != "":
			b.stop("Остановлено", p.Error, false)
		case b.cmd.Mode == "record":
			if pt := p.Position; pt != nil && math.Abs(pt.X) < 79 && math.Abs(pt.Z) < 48 {
				points := b.cmd.Points
				n := len(points)
				if n == 0 || math.Hypot(pt.X-points[n-1].X, pt.Z-points[n-1].Z) >= 5 {
					v := routePoint{math.Round(pt.X*10) / 10, math.Round(pt.Z*10) / 10}
					b.cmd.Points = append(points, v)
					b.status.Count = n + 1
					if n+1 >= 200 {
						b.finishRecording()
					}
				}
			}
			if b.status.Running {
				b.status.Stage = fmt.Sprintf("Запись · %d точек", b.status.Count)
			}
		case p.Cycles < b.status.Cycles || p.Cycles > 14 || p.Filled < b.status.Filled || p.Filled > 14 ||
			p.Capacity != 14 || p.Percent != p.Filled*100/14 || p.Done && p.Filled != p.Capacity:
			b.stop("Ошибка", "Некорректный отчёт карты", false)
		default:
			b.status.Filled, b.status.Capacity, b.status.Bag, b.status.Coins = p.Filled, p.Capacity, p.Bag, p.Coins
			b.status.Cycles = p.Cycles
			b.status.Percent = p.Percent
			b.status.Stage = p.Stage
			if p.Done {
				b.stop("Машина заполнена", "", true)
			}
		}
	}
	command := b.cmd
	if p.ID == command.ID || command.Mode != "play" {
		command.Points = nil
	}
	return command
}
func (b *routeBridge) respond(w http.ResponseWriter, r *http.Request, secret string) {
	if r.Method != "POST" || r.URL.Path != "/route" || r.Header.Get("Origin") != "" || r.Header.Get("X-SDRP") != secret || secret == "" {
		http.Error(w, "denied", 403)
		return
	}
	var p routeReport
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&p) != nil || len(p.Session) < 8 || len(p.Session) > 80 || len(p.Stage) > 160 || len(p.Error) > 220 {
		http.Error(w, "invalid", 400)
		return
	}
	b.Lock()
	command := b.accept(p, time.Now())
	b.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(command)
}
func (b *routeBridge) read() routeStatus {
	b.check(time.Now())
	s := b.status
	for _, p := range b.saved {
		p.Points = nil
		s.Routes = append(s.Routes, p)
	}
	sort.Slice(s.Routes, func(i, j int) bool { return s.Routes[i].Name < s.Routes[j].Name })
	return s
}
