package main

import (
	"image"

	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Only identify the foreground client. No process handle or memory access.
func player(h uintptr) bool {
	if h == 0 || call("IsIconic", h) != 0 || call("IsWindowVisible", h) == 0 {
		return false
	}
	var pid uint32
	call("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snapshot)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if entry.ProcessID == pid {
			return strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "RobloxPlayerBeta.exe")
		}
	}
	return false
}

type observation struct {
	Window uintptr
	State  string
	Error  string
	Done   bool
	Digits string
}

func observe(id string, previous uintptr) observation {
	return captureMenu(id, previous, "")
}
func captureMenu(id string, previous uintptr, action string) observation {
	return readClient(id, previous, action, nil)
}
func readClient(id string, previous uintptr, action string, handle func(uintptr, frame, [4]int32, func() bool) observation) observation {
	defer physicalPixels()()
	h := call("GetForegroundWindow")
	if previous != 0 && h != previous {
		return observation{Error: "Фокус Roblox потерян"}
	}
	if !player(h) {
		return observation{Error: "Roblox не в фокусе"}
	}
	var rect [4]int32
	if call("GetClientRect", h, uintptr(unsafe.Pointer(&rect))) == 0 {
		return observation{Error: "Окно недоступно"}
	}
	w, height := int(rect[2]), int(rect[3])
	if w < 480 || height < 270 || w*height > 34000000 {
		return observation{Error: "Размер окна не поддерживается"}
	}
	src := call("GetDC", h)
	if src == 0 {
		return observation{Error: "Нет доступа к кадру"}
	}
	defer call("ReleaseDC", h, src)
	dc := g("CreateCompatibleDC", src)
	if dc == 0 {
		return observation{Error: "Ошибка захвата"}
	}
	defer g("DeleteDC", dc)
	header := [10]int32{40, int32(w), -int32(height), 32<<16 | 1}
	var data unsafe.Pointer
	bmp := g("CreateDIBSection", dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if bmp == 0 {
		return observation{Error: "Ошибка буфера"}
	}
	defer g("DeleteObject", bmp)
	old := g("SelectObject", dc, bmp)
	defer g("SelectObject", dc, old)
	if call("GetForegroundWindow") != h {
		return observation{Error: "Фокус Roblox потерян"}
	}
	refresh := func() bool {
		if call("GetForegroundWindow") != h || g("BitBlt", dc, 0, 0, uintptr(w), uintptr(height), src, 0, 0, 0x00CC0020) == 0 {
			return false
		}
		g("GdiFlush")
		return call("GetForegroundWindow") == h
	}
	if !refresh() {
		return observation{Error: "Ошибка чтения кадра"}
	}
	f := frame{unsafe.Slice((*byte)(data), w*height*4), w, height}
	// WebView receives only a status. The temporary bitmap dies on return.
	for y := 0; y < height; y += 32 {
		for x := 0; x < w; x += 32 {
			r, g, b := f.color(x, y)
			if r+g+b > 24 {
				if handle != nil {
					return handle(h, f, rect, refresh)
				}
				if id == "monitor" {
					if state := f.winter(); state != "" {
						return observation{State: state}
					}
					for _, name := range []string{"garage", "fuel", "storage", "cargo", "free", "border"} {
						if _, state := locate(f, name); state != "" {
							return observation{State: state}
						}
					}
					return observation{}
				}
				if id == "trunk" {
					return trunkFrame(h, f, rect, refresh)
				}
				if id == "negotiate" {
					return borderFrame(h, f, rect, refresh)
				}
				l, state := locate(f, id)
				digits := ""
				if id == "border" && state != "" {
					digits = l.digitMask()
				}
				if action != "" {
					if state == "" {
						return observation{Error: "Меню исчезло"}
					}
					t, ok := resolve(l, id, action)
					if !ok {
						return observation{Error: "Цель не распознана"}
					}
					if reason := checkedInput(h, rect, t); reason != "" {
						return observation{Error: reason}
					}
					state = "Клик отправлен"
					if t.key != 0 {
						state = "Нажата " + string(t.key)
					}
				}
				return observation{Window: h, State: state, Digits: digits}
			}
		}
	}
	return observation{Error: "Пустой кадр Roblox"}
}

// The native queue owns all coordinates. The renderer may only request a
// fresh frame for a queue armed by a physical hotkey in the same window.
var progress cargoProgress
var trunkRun *vehicleRun
var trunkHWND uintptr

func trunkTick(key string, delay int, start bool) observation {
	if key == "" {
		trunkRun = nil
		return observation{}
	}
	if start {
		if armed.key != key || armed.window == 0 || time.Now().After(armed.until) {
			return observation{Error: "Повторите бинд"}
		}
		trunkHWND = armed.window
		armed.window = 0
		trunkRun = newTrunk(delay)
	}
	if trunkRun == nil {
		return observation{Error: "Загрузка остановлена"}
	}
	r := captureMenu("trunk", trunkHWND, "")
	if r.Error != "" || r.Done {
		trunkRun = nil
	}
	return r
}
func newTrunk(delay int) *vehicleRun {
	return &vehicleRun{verify: true, resume: progress.resume != 0 || progress.full != (compartments{}), preferred: progress.resume, full: progress.full, loading: loading{delay: time.Duration(max(50, min(delay, 5000))) * time.Millisecond}}
}

func trunkFrame(h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
	return loadFrame(trunkRun, h, f, rect, refresh)
}
func loadFrame(q *vehicleRun, h uintptr, f frame, rect [4]int32, refresh func() bool) observation {
	if q == nil {
		return observation{Error: "Загрузка остановлена"}
	}
	menu, state := locate(f, "cargo")
	d := q.frame(menu, state, time.Now())
	if err := progress.store(q.full, q.preferred); err != nil {
		return observation{Error: "Не удалось сохранить отсеки"}
	}
	if d.failed {
		return observation{Error: d.status}
	}
	if d.click != (image.Point{}) {
		t := target{point: d.click}
		const switching = "Проверяю переход"
		const moved = "Уточняю положение слота"
		if q.pending != 0 {
			t.beforeClick = func() string {
				if !refresh() {
					return "Не удалось проверить отсек"
				}
				latest, current := locate(f, "cargo")
				if !q.dotReady(latest, current, d.click) && !(current == "" && q.hoverReady(menu, d.click)) {
					return switching
				}
				return ""
			}
		} else if q.stage == "bag" {
			t.beforeClick = func() string {
				if !refresh() {
					return "Не удалось проверить слот"
				}
				latest, current := locate(f, "cargo")
				if q.selection(latest, current) != q.current {
					return "Отсек закрыт или сменился"
				}
				if !q.slotReady(f, d.click) {
					return moved
				}
				return ""
			}
		} else if q.stage == "fill" {
			t.beforeClick = func() string {
				if !refresh() {
					return "Не удалось проверить рюкзак"
				}
				latest, current := locate(f, "cargo")
				if q.selection(latest, current) != q.current || !q.itemReady(f, d.click) {
					return "Предмет или слот изменился"
				}
				return ""
			}
		}
		if q.pending != 0 {
			// Hover tooltips can cover the engine dot, including after a
			// cancelled click. Move away before checking the new selection.
			defer leaveDot(h, menu, d.click)
		}
		if reason := checkedInput(h, rect, t); reason != "" {
			if reason == switching {
				return observation{Window: h, State: switching}
			}
			if reason == moved {
				q.retarget(time.Now())
				return observation{Window: h, State: moved}
			}
			return observation{Error: reason}
		}
	}
	return observation{Window: h, State: d.status, Done: d.done}
}

func leaveDot(h uintptr, l layout, click image.Point) {
	p := point{int32(click.X), int32(click.Y)}
	dest := point{int32(l.x + 160*l.s), int32(l.y + 93*l.s)}
	if call("ClientToScreen", h, uintptr(unsafe.Pointer(&p))) == 0 || call("ClientToScreen", h, uintptr(unsafe.Pointer(&dest))) == 0 {
		return
	}
	glide(p, dest, time.Sleep, func(prev, next point) string {
		if call("GetForegroundWindow") != h || hotkeyPending() || modifiersHeld() || !cursorAt(prev) || !visibleAt(h, next) || call("SetCursorPos", uintptr(next.X), uintptr(next.Y)) == 0 {
			return "stop"
		}
		return ""
	})
}
