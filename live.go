package main

import (
	"fmt"
	"image"
	"math"
	"time"
)

// Small local colour signatures. No full frames are persisted.
type mark struct {
	X, Y, W, H int
	Pix        []byte
}
type marks map[string]mark

func (f frame) center() layout {
	return layout{f, float64(f.w) / 2, float64(f.h) / 2, math.Min(float64(f.w)/1920, float64(f.h)/1080)}
}
func (l layout) atXY(x, y int) image.Point {
	return image.Pt(int(math.Round(l.x+float64(x)*l.s)), int(math.Round(l.y+float64(y)*l.s)))
}
func (l layout) relative(p image.Point) (int, int) {
	return int(math.Round((float64(p.X) - l.x) / l.s)), int(math.Round((float64(p.Y) - l.y) / l.s))
}
func (l layout) mark(x, y, w, h int) mark {
	m := mark{X: x, Y: y, W: w, H: h}
	for dy := -h; dy < h; dy += 2 {
		for dx := -w; dx < w; dx += 2 {
			p := l.atXY(x+dx, y+dy)
			r, g, b := l.color(p.X, p.Y)
			m.Pix = append(m.Pix, byte(r), byte(g), byte(b))
		}
	}
	return m
}
func (m mark) valid() bool {
	if m.W < 1 || m.H < 1 || m.W > 130 || m.H > 40 || len(m.Pix) != 3*m.W*m.H {
		return false
	}
	var n int
	for i := 3; i < len(m.Pix); i += 3 {
		if abs(int(m.Pix[i])-int(m.Pix[i-3])) > 40 {
			n++
		}
	}
	return n > 8
}
func (m mark) fits(l layout, x, y int) bool {
	if !m.valid() {
		return false
	}
	for oy := -1; oy <= 1; oy++ {
		for ox := -1; ox <= 1; ox++ {
			budget := len(m.Pix) * 11
			edges, matched := 0, 0
			i := 0
			for dy := -m.H; dy < m.H && budget >= 0; dy += 2 {
				for dx := -m.W; dx < m.W; dx += 2 {
					p := l.atXY(x+dx+ox, y+dy+oy)
					r, g, b := l.color(p.X, p.Y)
					budget -= abs(r-int(m.Pix[i])) + abs(g-int(m.Pix[i+1])) + abs(b-int(m.Pix[i+2]))
					if i >= 3 && abs(int(m.Pix[i])-int(m.Pix[i-3])) > 40 {
						edges++
						if abs(r-int(m.Pix[i])) < 36 {
							matched++
						}
					}
					i += 3
				}
			}
			if budget >= 0 && matched*100 >= edges*82 {
				return true
			}
		}
	}
	return false
}
func (m mark) same(l layout) bool { return m.fits(l, m.X, m.Y) }
func (f frame) showroom() (layout, bool) {
	l := f.center()
	for i := 0; i <= 40; i++ {
		d := float64((i+1)/2) * .02
		if i%2 == 1 {
			d = -d
		}
		l.s = f.center().s * (1 + d)
		if l.check(506, -316, red) && l.check(529, -301, red) && l.greenAt(367, -317) && l.greenAt(477, -302) && l.count(-480, -319, 190, 21, 2, white) > 65 && l.count(315, -267, 155, 28, 2, white) > 17 {
			return l, true
		}
	}
	l, _ = f.vehicleMenu("garage")
	return l, false
}
func (l layout) spawn() bool {
	return l.greenAt(341, 290) && l.greenAt(452, 290) && l.count(368, 282, 61, 22, 1, white) > 50
}
func carCell(i int, wide bool) (int, int) {
	x := -295 + 261*(i%3)
	if wide {
		x -= 145
	}
	return x, -109 + 185*(i/3)
}
func slotXY(i int) (int, int) {
	if i >= 24 {
		return -265 + 56*((i-24)%6), 143 + 56*((i-24)/6)
	}
	return -265 + 56*(i%6), -123 + 56*(i/6)
}
func (l layout) slots() int {
	switch l.lockerSize() {
	case "Шкаф · 6 мест":
		return 6
	case "Шкаф · 24 места":
		return 24
	}
	return 0
}

// Compare icon pixels to the slot background, skipping borders.
func (l layout) occupied(i int) bool {
	x, y := slotXY(i)
	p := l.atXY(x-16, y-16)
	a, b, c := l.color(p.X, p.Y)
	n := 0
	for dy := -17; dy <= 17; dy += 2 {
		for dx := -17; dx <= 17; dx += 2 {
			p := l.atXY(x+dx, y+dy)
			r, g, z := l.color(p.X, p.Y)
			if abs(a-r)+abs(b-g)+abs(c-z) > 98 {
				n++
			}
		}
	}
	return n >= 13
}
func (l layout) selectedSlot(i int) bool {
	x, y := slotXY(i)
	for offset := 23; offset <= 26; offset++ {
		if l.greenAt(x-offset, y) || l.greenAt(x+offset, y) || l.greenAt(x, y-offset) {
			return true
		}
	}
	return false
}
func (l layout) emptyOverlay(y int) bool {
	return l.check(-124, y-8, dark) && l.count(-200, y-6, 150, 13, 1, white) > 45
}
func (l layout) inventory(capacity int) (locker, bag int) {
	for i := 0; i < 36; i++ {
		if i >= capacity && i < 24 {
			continue
		}
		if l.occupied(i) {
			if i < 24 {
				locker++
			} else {
				bag++
			}
		}
	}
	if l.emptyOverlay(-123) {
		locker = 0
	}
	if l.emptyOverlay(171) {
		bag = 0
	}
	return
}
func (f frame) learn(id string, mouse image.Point) (marks, string) {
	l := f.center()
	x, y := l.relative(mouse)
	saved := marks{}
	switch id {
	case "boxFar", "boxNear", "carFar", "carNear":
		m, err := f.teachGoal(mouse)
		if err != "" {
			return nil, err
		}
		return marks{id: m}, ""
	case "received":
		saved[id] = l.mark(x, y, 48, 12)
	case "garage":
		l, wide := f.showroom()
		if !wide || !l.spawn() {
			return nil, "Выберите машину с кнопкой Spawn"
		}
		x, y = l.relative(mouse)
		for i := 0; i < 9; i++ {
			cx, cy := carCell(i, true)
			if abs(x-cx) < 114 && y > cy-153 && y <= cy+12 {
				saved["garage"] = l.mark(cx, cy, 94, 10)
				saved["title"] = l.mark(385, -254, 80, 11)
			}
		}
	case "storage":
		l, state := f.vehicleMenu(id)
		if state == "" || l.slots() == 0 {
			return nil, "Откройте ARMORY"
		}
		x, y = l.relative(mouse)
		for i := 0; i < 36; i++ {
			if i >= l.slots() && i < 24 {
				continue
			}
			cx, cy := slotXY(i)
			if abs(x-cx) < 24 && abs(y-cy) < 24 && l.occupied(i) {
				if !l.selectedSlot(i) {
					return nil, "Сначала выберите предмет"
				}
				saved[id] = l.mark(cx, cy, 19, 19)
				saved["itemTitle"] = l.mark(178, -53, 80, 10)
			}
		}
	case "standard", "premium":
		if f.winter() != "Зимний пропуск открыт" || x < -220 || x > 275 || abs(y-claimY(id)) > 64 || l.claimed(x, claimY(id)) {
			return nil, "Наведите на доступную награду"
		}
		saved[id] = l.mark(x, y, 28, 9)
	default:
		if len(id) < 6 || id[:5] != "home:" || abs(x) > 860 || abs(y) > 515 {
			return nil, "Нет образца"
		}
		saved[id] = l.mark(x, y, 85, 12)
	}
	if len(saved) == 0 {
		return nil, "Наведите курсор на нужную ячейку"
	}
	for _, m := range saved {
		if !m.valid() {
			return nil, "Не видно подписи или значка"
		}
	}
	return saved, ""
}
func claimY(id string) int {
	if id == "premium" {
		return 83
	}
	return -75
}
func (l layout) claimed(x, y int) bool {
	n := 0
	for dy := -8; dy <= 8; dy++ {
		for dx := -27; dx <= 27; dx++ {
			p := l.atXY(x+dx, y+dy)
			r, g, b := l.color(p.X, p.Y)
			if r > 194 && g > 146 && b < 145 {
				n++
			}
		}
	}
	return n > 65 && l.check(x-21, y-5, dark) && l.check(x+21, y+5, dark)
}

type liveStep struct {
	from, to    image.Point
	status, err string
	done        bool
}
type liveRun struct {
	claimed                                                     [12]image.Point
	id, key                                                     string
	window                                                      uintptr
	samples                                                     marks
	goal, count, phase, lock, bag, cap, level, stable, attempts int
	out, premium                                                bool
	deadline                                                    time.Time
	row                                                         string
	hit                                                         image.Point
}

func (q *liveRun) next(f frame, now time.Time) liveStep {
	if !now.Before(q.deadline) {
		return liveStep{err: "Нет подтверждения · тайм-аут"}
	}
	fail := func(msg string) liveStep { return liveStep{err: msg} }
	wait := func(msg string) liveStep { return liveStep{status: msg} }
	done := func(msg string) liveStep { return liveStep{status: msg, done: true} }
	switch q.id {
	case "fuel":
		l, state := f.vehicleMenu("fuel")
		if state == "" {
			return fail("Окно заправки закрыто")
		}
		level, _ := l.gauge()
		if level >= q.goal {
			q.stable++
			if q.stable >= 2 {
				return done(state)
			}
			return wait("Проверка уровня")
		}
		q.stable = 0
		if level > q.level {
			q.level = level
			q.attempts = 0
		}
		if q.attempts >= 4 {
			return fail("Уровень не растёт")
		}
		q.attempts++
		return liveStep{from: l.atXY(0, 39), status: state}
	case "garage":
		l, wide := f.showroom()
		if q.phase == 2 {
			if l.s == 0 && f.driving() {
				q.stable++
				if q.stable >= 2 {
					return done("Машина вызвана")
				}
			} else {
				q.stable = 0
			}
			return wait("Жду приборную панель")
		}
		if l.s == 0 {
			return fail("Откройте гараж")
		}
		if wide && q.samples["title"].same(l) && l.spawn() {
			q.phase = 2
			return liveStep{from: l.atXY(398, 293), status: "Вызов автомобиля"}
		}
		if q.phase == 1 {
			return wait("Проверяю модель")
		}
		var hit image.Point
		for i := 0; i < 9; i++ {
			x, y := carCell(i, wide)
			if q.samples["garage"].fits(l, x, y) {
				if hit != (image.Point{}) {
					return fail("Совпали две модели")
				}
				hit = l.atXY(x, y-60)
			}
		}
		if hit == (image.Point{}) {
			return fail("Покажите карточку выбранной машины")
		}
		q.phase = 1
		return liveStep{from: hit, status: "Выбираю машину"}
	case "storage":
		l, state := f.vehicleMenu("storage")
		if state == "" || l.slots() == 0 {
			return fail("Не видно сетку ARMORY")
		}
		capacity := l.slots()
		locker, bag := l.inventory(capacity)
		if q.phase == 1 {
			if capacity != q.cap {
				return fail("Изменился размер шкафа")
			}
			if locker != q.lock || bag != q.bag {
				q.stable = 0
				return wait("Проверяю перенос")
			}
			q.stable++
			if q.stable < 2 {
				return wait("Сверяю обе сетки")
			}
			q.count++
			q.phase = 0
			q.stable = 0
			if q.count >= q.goal {
				return done(fmt.Sprintf("Перенесено · %d", q.count))
			}
			return wait(fmt.Sprintf("Перенесено %d из %d", q.count, q.goal))
		}
		a, b, c, d := 24, 36, 0, capacity
		delta := 1
		if q.out {
			a, b, c, d = c, d, a, b
			delta = -1
		}
		src, dst := -1, -1
		for i := a; i < b; i++ {
			x, y := slotXY(i)
			if l.occupied(i) && q.samples["storage"].fits(l, x, y) {
				src = i
				break
			}
		}
		if src < 0 {
			return fail(fmt.Sprintf("Нет предмета · перенесено %d", q.count))
		}
		for i := c; i < d; i++ {
			if (i < 24 && locker == 0) || (i >= 24 && bag == 0) || !l.occupied(i) {
				dst = i
				break
			}
		}
		if dst < 0 {
			return fail("Нет свободного места")
		}
		if !q.out {
			if !l.selectedSlot(src) || !q.samples["itemTitle"].same(l) || !l.greenAt(95, 191) || !l.greenAt(260, 191) || l.count(116, 185, 129, 17, 1, white) < 50 {
				if q.phase == 2 {
					return wait("Жду STORE IN LOCKER")
				}
				q.phase = 2
				return liveStep{from: l.atXY(slotXY(src)), status: "Выбираю предмет"}
			}
		}
		q.lock, q.bag, q.cap = locker+delta, bag-delta, capacity
		q.phase = 1
		if !q.out {
			return liveStep{from: l.atXY(178, 194), status: "В шкаф"}
		}
		return liveStep{from: l.atXY(slotXY(src)), to: l.atXY(slotXY(dst)), status: fmt.Sprintf("Перенос %d из %d", q.count+1, q.goal)}
	case "reward":
		if f.winter() != "Зимний пропуск открыт" {
			return fail("Откройте зимний пропуск")
		}
		l := f.center()
		if q.phase == 1 {
			if !l.claimed(q.hit.X, claimY(q.row)) {
				return wait("Жду CLAIMED")
			}
			q.claimed[q.count] = q.hit
			q.count++
			q.phase = 0
			return wait("Получено · " + q.row)
		}
		for _, row := range []string{"standard", "premium"} {
			if row == "premium" && !q.premium {
				continue
			}
			m := q.samples[row]
			if !m.valid() {
				continue
			}
		candidate:
			for x := -194; x <= 245; x += 2 {
				for _, h := range q.claimed[:q.count] {
					if abs(h.X-x) < 60 && abs(h.Y-m.Y) < 75 {
						continue candidate
					}
				}
				if m.fits(l, x, m.Y) && !l.claimed(x, claimY(row)) {
					if q.count >= 12 {
						return fail("Лимит действий")
					}
					q.hit = image.Pt(x, m.Y)
					q.row = row
					q.phase = 1
					return liveStep{from: l.atXY(x, m.Y), status: "Получение · " + row}
				}
			}
		}
		if q.count > 0 {
			return done(fmt.Sprintf("Получено · %d", q.count))
		}
		return fail("Нет видимых доступных наград")
	}
	return fail("Нет действия")
}
func (f frame) driving() bool {
	l := f.center()
	return l.count(-154, 404, 60, 42, 2, white) > 32 && l.count(95, 405, 57, 40, 2, white) > 22 && l.count(-18, 392, 36, 35, 2, white) > 24 && l.count(-16, 335, 32, 26, 2, white) > 15
}

func releaseAfter(held, release func() string) (reason string) {
	defer func() {
		if release() != "" {
			if err := release(); err != "" {
				reason = err
			}
		}
	}()
	return held()
}
func homeState(f frame, s marks, name string) int {
	l := f.center()
	yes, no := s["home:1:"+name].same(l), s["home:2:"+name].same(l)
	if yes == no {
		return 0
	}
	if yes {
		return 1
	}
	return 2
}
