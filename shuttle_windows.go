package main

import (
	"fmt"
	"image"
	"time"
)

type shuttleRun struct {
	navigator
	hit          sight
	samples      marks
	next         time.Time
	purchases    int
	waitingProof time.Time
	retriedF     bool
	corrections  int
	stalled      int
}

func (w *walker) startShuttle(o walkOptions) string {
	ids := []string{"boxFar", "boxNear", "carFar", "carNear"}
	switch o.Inspect {
	case "box", "car":
		ids = []string{o.Inspect + "Far", o.Inspect + "Near"}
	case "":
	default:
		return "Неизвестная цель"
	}
	for _, id := range ids {
		if !goalValid(learned[id]) {
			return "Запомните цели издалека и вблизи"
		}
	}
	if o.Inspect == "" && o.Confirm && !learned["received"].valid() {
		return "Запомните уведомление о покупке"
	}
	if o.Pause < 100 || o.Pause > 10000 {
		return "Проверьте паузу между покупками"
	}
	if o.BoxHold < 60 || o.BoxHold > 5000 || o.CarHold < 60 || o.CarHold > 5000 {
		return "Проверьте время удержания E и F"
	}
	if o.Follow && o.Inspect == "" {
		if o.TurnMS < 0 || o.TurnMS > 2500 {
			return "Проверьте длительность разворота"
		}
		for _, ms := range []int{o.BoxWalk, o.CarWalk} {
			if ms != 0 && (ms < 100 || ms > 15000) {
				return "Время перехода от 100 до 15000 мс"
			}
		}
	}
	w.pathRun = commute{}
	w.shuttle = shuttleRun{samples: learned, navigator: navigator{car: o.Inspect == "car"}}
	return ""
}

// Never hold W while recognizing a frame. Movement and F are released by
// the 10 ms route timer independently of the WebView status poll.
func (w *walker) shuttleTick(now time.Time) string {
	n := &w.shuttle
	if w.pathRun.phase == preview || w.pathRun.phase == walking {
		return w.travelTick(now)
	}
	if w.align.drag || w.align.arrow != 0 {
		return w.cameraTick(now)
	}
	if now.Before(n.next) || now.Before(w.align.next) {
		return ""
	}
	if w.held != 0 {
		pressed := w.held
		if reason := w.apply(walkStep{}); reason != "" {
			return reason
		}
		n.next = now.Add(130 * time.Millisecond)
		switch pressed {
		case buy:
			if w.opts.Confirm {
				w.beginCargo(now)
				w.cargo.phase = "collect"
				w.status.Stage = "Жду подтверждение покупки"
			} else {
				w.finishPress(now)
			}
		case interact:
			w.beginCargo(now)
			if !n.retriedF {
				w.replay.cycles++
				w.status.Cycles = w.replay.cycles
			}
			w.status.Percent = 80
		}
		return ""
	}
	if w.opts.Inspect == "" && (modifiersHeld() || walkMask(true) != 0) {
		return "Ручное управление · маршрут остановлен"
	}
	var scene *plane
	var hit sight
	var proof bool
	result := readClient("shuttle", w.window, "", func(_ uintptr, f frame, _ [4]int32, _ func() bool) observation {
		if _, state := locate(f, "cargo"); state != "" {
			return observation{Error: "Закройте меню отсеков перед движением"}
		}
		id := "box"
		if n.car {
			id = "car"
		}
		scene = f.scene()
		near := n.samples[id+"Near"]
		n.nearY = near.Y
		hit = f.promptHit(n.car, n.samples[id+"Prompt"], recognizeMeter)
		if hit.score == 0 && !hit.ambiguous {
			hit = n.track.find(scene, near, n.samples[id+"Far"])
		}
		proof = n.samples["received"].same(f.center())
		return observation{}
	})
	if result.Error != "" {
		return result.Error
	}
	if scene == nil {
		return "Не удалось прочитать кадр"
	}
	return w.onSight(scene, hit, proof, time.Now())
}
func (w *walker) onSight(scene *plane, hit sight, proof bool, now time.Time) string {
	n := &w.shuttle
	n.hit = hit
	w.status.Frames++
	name := "Ящик"
	if n.car {
		name = "Машина"
	}
	w.status.Target = name + " · нет совпадения"
	if hit.recovering {
		w.status.Target = name + " · восстанавливаю цель"
	}
	if hit.ambiguous {
		w.status.Target = name + " · несколько совпадений"
	}
	if hit.score > 0 {
		w.status.Matches++
		w.status.LastMatch = w.status.Seconds
		distance := "в пути"
		if hit.tracked {
			distance = "сопровождение"
		}
		if hit.near {
			distance = "вблизи"
		}
		w.status.Target = fmt.Sprintf("%s · %.0f%% · %s", name, 100*hit.score, distance)
		if hit.prompt {
			w.status.Target = name + " · подсказка взаимодействия"
		}
	}
	if w.opts.Inspect != "" {
		w.status.Stage = "Проверка · " + name
		if hit.score == 0 {
			w.status.Stage = w.status.Target
		}
		w.status.Percent = int(hit.score*100 + .5)
		n.next = now.Add(160 * time.Millisecond)
		return ""
	}
	if n.retriedF && (!hit.near || !hit.prompt && abs(hit.x-planeW/2) > 12) {
		return "Машина сместилась · повтор F отменён"
	}
	if reason := n.checkTurn(scene); reason != "" {
		return reason
	}
	if w.opts.Follow && w.pathRun.phase == arrival {
		if !now.Before(w.pathRun.deadline) {
			return "Не подтверждено прибытие · проверьте время перехода"
		}
		// Only a fresh, centred, stable target permits a short extension.
		// Never search while W is held or walk towards a lost target.
		if !hit.near && (hit.score == 0 || hit.tracked || hit.recovering || hit.ambiguous || hit.scale <= 0 || abs(hit.x-planeW/2) > 24) {
			n.previous = sight{}
			w.status.Stage = "Подтверждаю прибытие"
			n.next = now.Add(110 * time.Millisecond)
			return ""
		}
	}
	n.precise = w.opts.Follow && w.opts.TurnMS > 0 && w.pathRun.phase == looking
	n.halfTurnMS = w.opts.TurnMS
	m := n.plan(hit, now)
	if m.err != "" {
		return m.err
	}
	w.status.Stage = m.stage
	w.status.Percent = 10
	if n.car {
		w.status.Percent = 55
	}
	if hit.score != 0 {
		w.status.Percent += 15
	}
	now = time.Now()
	if m.key == 0 {
		n.next = now.Add(100 * time.Millisecond)
		return ""
	}
	if w.opts.Follow {
		switch m.key {
		case forward:
			ms := w.opts.BoxWalk
			if n.car {
				ms = w.opts.CarWalk
			}
			if w.pathRun.phase == arrival {
				prev := w.pathRun.target
				if hit.closeSample && !prev.closeSample || hit.closeSample == prev.closeSample && hit.scale > prev.scale || n.nearY > 0 && abs(hit.y-n.nearY)+2 <= abs(prev.y-n.nearY) {
					n.stalled = 0
				} else {
					n.stalled++
				}
				if n.stalled > 2 || n.corrections >= 6 {
					return "Нет продвижения · проверьте проход и время ходьбы"
				}
				n.corrections++
				ms = min(550, max(120, ms/4))
				if hit.closeSample {
					ms = min(ms, 220)
				}
			}
			w.pathRun = planLeg(hit, ms, now)
			if w.pathRun.phase != preview {
				return "Нет устойчивой цели для построения пути"
			}
			w.status.Target = "Маршрут · " + name
			w.status.Stage = fmt.Sprintf("Путь построен · %.2f с", w.pathRun.duration.Seconds())
			w.status.Percent = 0
			return ""
		case buy, interact:
			w.pathRun = commute{}
		}
	}
	if m.key == interact {
		m.ms = w.opts.CarHold
		w.status.Stage = "Открываю отсеки · F"
		if n.retriedF {
			w.status.Stage = "Повторно открываю отсеки · F"
			m.ms = max(m.ms, 500)
		}
	}
	if m.key == buy {
		if w.opts.Confirm && proof {
			if n.waitingProof.IsZero() {
				n.waitingProof = now
			}
			if now.Sub(n.waitingProof) > 6*time.Second {
				return "Предыдущее уведомление не исчезло"
			}
			w.status.Stage = "Жду исчезновения уведомления"
			n.next = now.Add(150 * time.Millisecond)
			return ""
		}
		n.waitingProof = time.Time{}
		m.ms = w.opts.BoxHold
		w.status.Stage = fmt.Sprintf("Удерживаю E · %d/6", n.purchases+1)
		w.status.Percent = 25 + n.purchases*5
	}
	if m.key == leftTurn || m.key == rightTurn {
		n.turnFrame = scene
		if n.frozen == 1 {
			dx := max(3, m.ms/4)
			if m.key == leftTurn {
				dx = -dx
			}

			return w.turnCamera(dx, 0, now)
		}
	}
	if reason := w.apply(walkStep{Mask: m.key}); reason != "" {
		return reason
	}

	n.next = now.Add(time.Duration(m.ms) * time.Millisecond)
	return ""
}

func (w *walker) finishPress(now time.Time) {
	n := &w.shuttle
	n.purchases++
	n.next = now.Add(time.Duration(w.opts.Pause) * time.Millisecond)
	n.previous = sight{}
	w.status.Stage = fmt.Sprintf("Нажатий E · %d/6", n.purchases)
	if w.opts.Confirm {
		w.status.Stage = fmt.Sprintf("Подтверждено · %d/6", n.purchases)
	}
	if n.purchases == 6 {
		w.pathRun = commute{}
		w.align = alignment{}
		n.navigator = navigator{car: true}
		n.corrections, n.stalled = 0, 0
		n.hit = sight{}
		w.status.Target = ""
		w.status.Stage += " · к машине"
	}
}
func (w *walker) collectFrame(f frame) observation {
	if !w.shuttle.samples["received"].same(f.center()) {
		w.cargo.stable = 0
		return observation{}
	}
	w.cargo.stable++
	if w.cargo.stable >= 2 {
		w.finishPress(time.Now())
		w.status.Loading = false
		w.cargo = routeCargo{}
	}
	return observation{}
}

func (w *walker) openFirst(h uintptr, f frame, l layout, rect [4]int32, refresh func() bool) observation {
	q := newTrunk(w.opts.Delay)
	n := q.preferred
	if n == 0 {
		n = q.full.next(6)
	}
	if n == 0 {
		n = 1
	}
	d := q.route(l, n, time.Now())
	if d.failed || d.click == (image.Point{}) {
		return observation{Error: d.status}
	}
	t := target{point: d.click, beforeClick: func() string {
		if refresh() {
			fresh, state := locate(f, "cargo")
			if state == "Меню отсеков" && q.dotReady(fresh, state, d.click) || state == "" && q.hoverReady(l, d.click) {
				return ""
			}
		}
		return "Не удалось подтвердить точку отсека"
	}}
	defer leaveDot(h, l, d.click)
	if reason := checkedInput(h, rect, t); reason != "" {
		return observation{Error: reason}
	}
	w.cargo.queue = q
	w.cargo.phase = "load"
	return observation{State: d.status}
}

// All intermediate ticks return here, before capture, OCR or target search.
// Keep stop, manual input, focus and timeout handling independent of vision.
func (w *walker) travelTick(now time.Time) string {
	c := &w.pathRun
	if modifiersHeld() || walkMask(true)&^w.held != 0 {
		return "Ручное управление · маршрут остановлен"
	}
	if c.phase == preview {
		if !c.drawn {
			if !now.Before(c.deadline) {
				return "Не удалось показать маршрут"
			}
			return ""
		}
		if now.Before(c.start) {
			return ""
		}
		if err := w.apply(walkStep{Mask: forward}); err != "" {
			return err
		}
		c.phase = walking
		c.start = now
		w.status.Stage = "Иду к ящику"
		if w.shuttle.car {
			w.status.Stage = "Иду к машине"
		}
	}
	w.status.Percent = c.progress(now)
	if now.Sub(c.start) < c.duration {
		return ""
	}
	if err := w.apply(walkStep{}); err != "" {
		return err
	}
	c.phase = arrival
	c.deadline = now.Add(3500 * time.Millisecond)
	n := &w.shuttle
	n.next = now.Add(220 * time.Millisecond)
	n.hit = sight{}
	n.navigator = navigator{car: n.car}
	w.status.Target = ""
	w.status.Stage = "Проверяю прибытие"
	return ""
}
