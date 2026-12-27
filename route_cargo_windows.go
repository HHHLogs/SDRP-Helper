package main

import (
	"image"
	"time"
)

// Cargo work runs on the WebView dispatch thread like manual F8, sharing
// its persisted occupancy but never the manual run's mutable queue.
type routeCargo struct {
	queue       *vehicleRun
	until       time.Time
	phase       string
	stable      int
	sawMenu     bool
	retryFrames int
	closeLayout layout
}

func (w *walker) beginCargo(now time.Time) {
	w.cargo = routeCargo{phase: "wait", until: now.Add(8 * time.Second)}
	w.status.Loading = true
	w.status.Stage = "Жду открытый отсек · F8"
}
func (w *walker) cargoTick() {
	if !w.status.Loading || !w.status.Running {
		return
	}
	now := time.Now()
	if !w.foreground() || now.Sub(w.start) > time.Duration(w.opts.Limit)*time.Second {
		w.stop("Стоп", "Потерян фокус или истекло время", false)
		return
	}
	c := &w.cargo
	if c.phase != "load" && now.After(c.until) {
		reason := "В конце пути откройте меню и выберите отсек"
		if c.phase == "collect" {
			reason = "Получение предмета не подтверждено"
		} else if c.phase == "wait" && w.opts.Mode == "shuttle" {
			reason = "Меню отсеков не открылось после F"
		} else if c.phase != "wait" {
			reason = "Закрытие меню не подтверждено"
		}
		w.stop("Стоп", reason, false)
		return
	}
	result := readClient("trunk", w.window, "", func(h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
		if rect[2] != w.tape.Width || rect[3] != w.tape.Height {
			return observation{Error: "Размер окна изменился"}
		}
		if c.phase == "collect" {
			return w.collectFrame(f)
		}
		if c.phase == "load" {
			return loadFrame(c.queue, h, f, rect, refresh)
		}
		l, state := locate(f, "cargo")
		switch c.phase {
		case "wait":
			if w.opts.Mode == "shuttle" {
				if state != "" {
					w.pathRun.commit()
				}
				if w.retryCar(f, state, now) {
					return observation{State: "Повторная проверка машины"}
				}
				if state == "Меню отсеков" {
					c.stable--
					if c.stable <= -3 {
						return w.openFirst(h, f, l, rect, refresh)
					}
					return observation{}
				}
				if c.stable < 0 {
					c.stable = 0
				}
			}
			if state == "" || state == "Меню отсеков" {
				c.stable = 0
				return observation{}
			}
			c.stable++
			if c.stable >= 2 {
				c.queue = newTrunk(w.opts.Delay)
				c.phase = "load"
				return observation{State: "Загрузка · F8"}
			}
		case "close":
			if state == "" {
				return observation{Error: "Меню исчезло до закрытия"}
			}
			p := closePoint(l)
			target := target{point: p, beforeClick: func() string {
				if refresh() {
					fresh, s := locate(f, "cargo")
					if s != "" && closePoint(fresh) == p {
						return ""
					}
				}
				return "Меню изменилось"
			}}
			if reason := checkedInput(h, rect, target); reason != "" {
				return observation{Error: reason}
			}
			c.closeLayout = layout{x: l.x, y: l.y, s: l.s}
			c.phase = "closed"
			c.stable = 0
		case "closed":
			anchor := c.closeLayout
			anchor.frame = f
			if state != "" || anchor.check(282, 42, red) && anchor.check(302, 56, red) {
				c.stable = 0
				return observation{}
			}
			c.stable++
			if c.stable >= 3 {
				w.resumeWalk(time.Now())
			}
		}
		return observation{}
	})
	w.cargoResult(result)
}
func (w *walker) cargoResult(result observation) {
	c := &w.cargo
	if result.State != "" {
		w.status.Stage = result.State
	}
	if result.Done {
		if w.opts.Mode == "shuttle" {
			w.status.Percent = 100
		}
		w.stop(result.State, "", true)
		return
	}
	if result.Error != "" {
		// Refill a depleted backpack immediately. Only a full vehicle needs an audit.
		if c.phase == "load" && w.replay.cycles < w.opts.Repeat && (result.Error == c.queue.depleted || (c.queue.checked.next(6) == 0 && c.queue.full.next(6) != 0 && result.Error == c.queue.missing())) {
			c.phase = "close"
			c.until = time.Now().Add(5 * time.Second)
			w.status.Stage = result.Error + " · закрываю меню"
			return
		}
		w.stop("Стоп", result.Error, false)
	}
}
func closePoint(l layout) image.Point { return image.Pt(int(l.x+292*l.s), int(l.y+49*l.s)) }

func (w *walker) resumeWalk(now time.Time) {
	w.replay.base = int(now.Sub(w.start).Milliseconds())
	w.status.Loading = false
	if w.opts.Mode == "shuttle" {
		if w.opts.Follow {
			w.pathRun.start(false)
		}
		w.shuttle = shuttleRun{samples: w.shuttle.samples}
		w.shuttle.next = now.Add(400 * time.Millisecond)
		w.cargo = routeCargo{}
		w.status.Stage = "Снова к ящику"
		return
	}
	w.status.Stage = "Повтор · " + w.tape.Name
	w.resetAngle()
	w.status.Count = 0
	w.cargo = routeCargo{}
}

// Permit a single longer F only after two fresh views of the same nearby
// vehicle. A menu that appeared even briefly suppresses retries.
func (w *walker) retryCar(f frame, state string, now time.Time) bool {
	c, n := &w.cargo, &w.shuttle
	if state != "" {
		c.sawMenu = true
	}
	if c.sawMenu || !n.car || n.retriedF || c.until.Sub(now) >= 5*time.Second || !n.hit.near {
		return false
	}
	var hit sight
	if n.hit.prompt {
		hit = f.promptHit(true, n.samples["carPrompt"], nil)
	} else {
		hit = f.scene().locateGoal(n.samples["carNear"], n.samples["carFar"])
	}
	if !hit.near || !hit.prompt && abs(hit.x-planeW/2) > 12 || abs(hit.x-n.hit.x) > 6 || abs(hit.y-n.hit.y) > 6 {
		c.retryFrames = 0
		return false
	}
	c.retryFrames++
	if c.retryFrames < 2 {
		return false
	}
	n.retriedF = true
	n.previous = sight{}
	n.next = now
	w.status.Loading = false
	w.cargo = routeCargo{}
	return true
}
