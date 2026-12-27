package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// Only tests substitute their own foreground window for the player.
var walkPlayer = player

// Send physical keys through the documented KEYBDINPUT scan-code mode.
// KEYBDINPUT overlays the mouse union: VK and scan share DX, flags occupy DY.
func walkKeyboard(v uintptr, down bool) (winInput, bool) {
	const (
		extended = 1
		keyUp    = 2
		scanCode = 8
	)
	code := call("MapVirtualKeyW", v, 4) // MAPVK_VK_TO_VSC_EX
	if code&255 == 0 {
		return winInput{}, false
	}
	e := winInput{Kind: 1, DX: int32(code&255) << 16, DY: scanCode}
	if code>>8 == 0xe0 || v == 37 || v == 39 { // Some layouts return only the keypad base scan for arrows.
		e.DY |= extended
	}
	if !down {
		e.DY |= keyUp
	}
	return e, true
}

type walker struct {
	pathRun commute
	shuttle shuttleRun
	draft   walkTape
	align   alignment
	cargo   routeCargo
	sync.Mutex
	path    string
	enabled bool
	tapes   []walkTape
	status  walkStatus
	opts    walkOptions
	tape    walkTape
	window  uintptr
	start   time.Time
	run     chan struct{}
	replay  walkReplay
	held    uint16
	waiting bool
}

func walkSize(h uintptr) (int32, int32) {
	var rect [4]int32
	if call("GetClientRect", h, uintptr(unsafe.Pointer(&rect))) == 0 {
		return 0, 0
	}
	return rect[2], rect[3]
}
func walkDown(v uintptr) bool { return call("GetAsyncKeyState", v)&0x8000 != 0 }
func walkMask(clicks bool) uint16 {
	var mask uint16
	for i, v := range walkKeys {
		if (v != 1 || clicks) && walkDown(v) {
			mask |= 1 << i
		}
	}
	return mask
}
func walkColors(h uintptr, p point) []uint32 {
	dc := call("GetDC", h)
	if dc == 0 {
		return nil
	}
	defer call("ReleaseDC", h, dc)
	var colors []uint32
	for y := -8; y <= 8; y += 8 {
		for x := -8; x <= 8; x += 8 {
			c := uint32(g("GetPixel", dc, uintptr(int(p.X)+x), uintptr(int(p.Y)+y)))
			if c == 0xffffffff {
				return nil
			}
			colors = append(colors, c)
		}
	}
	return colors
}
func (w *walker) foreground() bool {
	return w.window != 0 && call("GetForegroundWindow") == w.window && call("IsIconic", w.window) == 0 && call("IsWindowVisible", w.window) != 0
}
func (w *walker) apply(s walkStep) string {
	for i, v := range walkKeys {
		bit := uint16(1) << i
		if (w.held^s.Mask)&bit == 0 {
			continue
		}
		down := s.Mask&bit != 0
		var e winInput
		if v != 1 {
			var ok bool
			e, ok = walkKeyboard(v, down)
			if !ok {
				return "Нет скан-кода клавиши"
			}
		} else {
			e = winInput{Flags: leftUp}
			if down {
				p := point{s.X, s.Y}
				if !w.foreground() || call("ClientToScreen", w.window, uintptr(unsafe.Pointer(&p))) == 0 || !visibleAt(w.window, p) || !sameButton(s.Colors, walkColors(w.window, point{s.X, s.Y})) {
					return "Кнопка изменилась · клик отменён"
				}
				if call("SetCursorPos", uintptr(p.X), uintptr(p.Y)) == 0 || !cursorAt(p) || !visibleAt(w.window, p) {
					return "Курсор заблокирован"
				}
				e.Flags = leftDown
			}
		}
		if down && !w.foreground() {
			return "Фокус Roblox потерян"
		}
		if reason := inputEvent(e, "Auto Route"); reason != "" {
			return reason
		}
		w.held ^= bit
		if down && v != 1 {
			w.status.Presses++
		}
	}
	return ""
}
func (w *walker) stop(stage, reason string, success bool) {
	if w.run != nil {
		close(w.run)
		w.run = nil
	}
	if err := w.releaseCamera(); err != "" {
		reason = err
		success = false
		w.releaseCamera()
	}
	w.align = alignment{}
	if err := w.apply(walkStep{}); err != "" {
		reason = err
		success = false
		w.apply(walkStep{})
	}
	if w.opts.Mode != "shuttle" {
		w.status.Target = ""
	}
	w.pathRun = commute{}
	w.status.Running = false
	w.status.Loading = false
	w.cargo = routeCargo{}
	w.status.Stage, w.status.Error, w.status.Success = stage, reason, success
	if success {
		w.status.Percent = 100
	}
}
func (w *walker) tick(ms int) {
	t := &w.tape
	a, b := walkSize(w.window)
	if !w.foreground() {
		w.stop("Стоп", "Roblox потерял фокус", false)
		return
	}
	if a != t.Width || b != t.Height {
		w.stop("Стоп", "Изменился размер окна Roblox", false)
		return
	}
	if walkDown(13) || walkDown(191) || walkDown(27) || (walkDown(2) && !w.align.drag && !(w.opts.Mode == "shuttle" && w.opts.Inspect != "")) {
		w.stop("Стоп", "Чат, меню или поворот мышью", false)
		return
	}
	if w.waiting {
		if modifiersHeld() {
			if ms > 1800 {
				w.stop("Стоп", "Отпустите модификаторы", false)
			}
			return
		}
		w.start = time.Now()
		w.waiting = false
		ms = 0
	}
	if ms > w.opts.Limit*1000 {
		w.stop("Стоп", "Достигнут лимит времени", false)
		return
	}
	w.status.Seconds = ms / 1000
	if w.opts.Mode == "record" {
		s := walkStep{MS: ms, Mask: walkMask(w.opts.Clicks)}
		if w.opts.Camera && s.Mask&(1<<8|1<<9) != 0 {
			w.stop("Стоп", "Поворот камеры при фиксации", false)
			return
		}
		if s.Mask&clickBit != 0 && (len(t.Steps) == 0 || t.Steps[len(t.Steps)-1].Mask&clickBit == 0) {
			p, ok := cursor()
			if !ok || !visibleAt(w.window, p) || call("ScreenToClient", w.window, uintptr(unsafe.Pointer(&p))) == 0 {
				w.stop("Стоп", "Клик вне окна", false)
				return
			}
			s.X, s.Y = p.X, p.Y
			s.Colors = walkColors(w.window, p)
		}
		t.appendChange(s)
		w.status.Count = len(t.Steps)
		w.status.Percent = ms / (w.opts.Limit * 10)
		if len(t.Steps) >= 6000 {
			w.stop("Стоп", "Слишком длинная запись", false)
		}
		return
	}
	if w.status.Loading {
		return
	}
	if w.opts.Mode == "shuttle" {
		if reason := w.shuttleTick(time.Now()); reason != "" {
			w.stop("Стоп", reason, false)
		}
		return
	}
	if w.align.active {
		if err := w.cameraTick(time.Now()); err != "" {
			w.stop("Стоп", err, false)
		}
		return
	}
	previous := w.replay.cycles
	done, reason := w.replay.advance(*t, ms, w.opts.Repeat, w.apply)
	w.status.Count = w.replay.index
	if done {
		w.status.Count = len(t.Steps)
	}
	w.status.Cycles = w.replay.cycles
	w.status.Percent = min(100, 100*(w.replay.cycles*t.duration()+ms-w.replay.base)/(w.opts.Repeat*t.duration()))
	if reason != "" {
		w.stop("Стоп", reason, false)
	} else if w.opts.AutoLoad && w.replay.cycles > previous {
		w.beginCargo(time.Now())
	} else if done {
		w.stop("Воспроизведение завершено", "", true)
	} else if previous != w.replay.cycles {
		w.resetAngle()
	}
}
func (w *walker) loop(run chan struct{}) {
	defer physicalPixels()()
	clock := time.NewTicker(10 * time.Millisecond)
	defer clock.Stop()
	for {
		select {
		case <-run:
			return
		case <-clock.C:
			w.Lock()
			if run != w.run {
				w.Unlock()
				return
			}
			w.tick(int(time.Since(w.start).Milliseconds()))
			w.Unlock()
		}
	}
}
func (w *walker) toggle(key, raw string) string {
	if w.run != nil {
		if w.opts.Mode == "play" || w.opts.Mode == "shuttle" {
			w.stop("Остановлено", "", false)
			return ""
		}
		ms := int(time.Since(w.start).Milliseconds())
		w.tick(ms)
		if w.run == nil {
			return ""
		}
		w.tape.appendChange(walkStep{MS: ms})
		w.tape.EndMS = ms
		if !w.tape.valid() {
			w.stop("Стоп", "Нет движения WASD или неверный клик", false)
			return ""
		}
		next := append(w.tapes, w.tape)
		if saveWalk(w.path, next) != nil {
			w.stop("Стоп", "Не удалось сохранить маршрут · проверьте размер библиотеки", false)
			return ""
		}
		w.tapes = next
		if w.draft.Name == w.tape.Name {
			w.draft = walkTape{}
		}
		w.status.Saved = true
		if w.opts.AutoLoad {
			w.opts.Mode = "play"
			w.status.Percent = 0
			w.beginCargo(time.Now())
		} else {
			w.stop("Маршрут сохранён", "", true)
		}
		return ""
	}
	h := armed.window
	if !w.enabled {
		return "Включите Auto Route"
	}
	if armed.key != key || time.Now().After(armed.until) {
		return "Повторите бинд в Roblox"
	}
	if !walkPlayer(h) || call("GetForegroundWindow") != h {
		return "Нажмите бинд в окне Roblox"
	}
	armed.window = 0
	var o walkOptions
	if json.Unmarshal([]byte(raw), &o) != nil || o.Limit < 10 || o.Limit > 3600 || o.Repeat < 1 || o.Repeat > 50 {
		return "Проверьте настройки"
	}
	if o.Mode == "shuttle" {
		o.Name = "Ящик ↔ Машина"
	}
	o.Name = strings.TrimSpace(o.Name)
	if o.Name == "" || len([]rune(o.Name)) > 32 {
		return "Укажите название или выберите маршрут"
	}
	_, vk := keyCode(key)
	for _, v := range walkKeys {
		if vk == v {
			return "Выберите бинд вне клавиш маршрута"
		}
	}
	width, height := walkSize(h)
	var selected walkTape
	for _, t := range w.tapes {
		if t.Name == o.Name {
			selected = t
		}
	}
	stage := "Запись · " + o.Name
	if o.Mode == "shuttle" {
		if err := w.startShuttle(o); err != "" {
			return err
		}
		selected = walkTape{Name: o.Name, Width: width, Height: height}
		stage = "Ищу ящик"
		if o.Inspect != "" {
			stage = "Проверка без движения"
		}
	} else if o.Mode == "record" {
		if selected.Name != "" || len(w.tapes) >= 20 {
			return "Имя занято или сохранено 20 маршрутов"
		}
		selected = walkTape{Name: o.Name, Width: width, Height: height}
		if o.Camera {
			if w.draft.Name == o.Name {
				if width != w.draft.Width || height != w.draft.Height {
					return "Верните размер окна при выборе ориентира"
				}
				selected.View = w.draft.View
			} else {
				selected.View = captureAngle(h)
			}
			if _, _, ok := cameraOffset(selected.View, selected.View); !ok {
				return "Для фиксации выберите более различимый фон"
			}
		}
	} else if o.Mode == "play" {
		if selected.Name == "" {
			return "Сначала запишите маршрут"
		}
		if o.Camera && len(selected.View) == 0 {
			return "Маршрут записан без ракурса"
		}
		if width != selected.Width || height != selected.Height {
			return "Верните размер окна при записи"
		}
		if selected.summary().Clicks && !o.Clicks {
			return "Разрешите клики в настройках маршрута"
		}
		if !o.AutoLoad && selected.duration()*o.Repeat > o.Limit*1000 {
			return "Увеличьте лимит времени"
		}
		stage = "Повтор · " + o.Name
	} else {
		return "Неизвестный режим"
	}
	if walkMask(true)&^(1<<5) != 0 || walkDown(2) {
		return "Отпустите модификаторы, движение и мышь"
	}
	w.waiting = modifiersHeld()
	w.window, w.opts, w.tape, w.start = h, o, selected, time.Now()
	w.status = walkStatus{Running: true, Stage: stage}
	w.replay = walkReplay{}
	if o.Mode == "play" {
		w.resetAngle()
	}
	w.run = make(chan struct{})
	go w.loop(w.run)
	return ""
}
func bindRoute(dir string) func() {
	w := &walker{path: filepath.Join(dir, "walks.json")}
	view.Bind("sdRoute", func(action, key, raw string) walkStatus {
		w.Lock()
		defer w.Unlock()
		var reason string
		switch action {
		case "enable":
			if !w.enabled {
				tapes, err := loadWalk(w.path)
				if err != nil {
					reason = err.Error()
				} else {
					w.enabled = true
					w.tapes = tapes
					w.status = walkStatus{Stage: "Готово · нажмите бинд в Roblox"}
				}
			}
		case "disable", "cancel":
			w.stop("Остановлено", "", false)
			if action == "disable" {
				w.enabled = false
			}
		case "status":
			w.cargoTick()
		case "toggle":
			defer physicalPixels()()
			reason = w.toggle(key, raw)
		case "landmark":
			defer physicalPixels()()
			reason = w.landmark(key, raw)
		case "delete":
			var o walkOptions
			if w.enabled && w.run == nil && json.Unmarshal([]byte(raw), &o) == nil {
				for i, t := range w.tapes {
					if t.Name == o.Name {
						next := append(w.tapes[:i:i], w.tapes[i+1:]...)
						if saveWalk(w.path, next) != nil {
							reason = "Ошибка удаления"
						} else {
							w.tapes = next
							w.status = walkStatus{Stage: "Маршрут удалён"}
						}
						break
					}
				}
			}
		}
		if reason != "" {
			w.status.Error = reason
			w.status.Success = false
		}
		w.drawGoal()
		w.drawPath()
		s := w.status
		s.Draft = w.draft.Name
		for _, t := range w.tapes {
			s.Routes = append(s.Routes, t.summary())
		}
		return s
	})
	return func() { w.Lock(); defer w.Unlock(); w.stop("Выход", "", false); goalHUD.clear(); pathHUD.clear() }
}
