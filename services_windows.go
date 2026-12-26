package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func protect(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("Нет токена")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, errors.New("Ошибка защиты данных Windows")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte{}, unsafe.Slice(out.Data, out.Size)...), nil
}
func newBot(dir, token, chat string) (*bot, error) {
	id, e := strconv.ParseInt(chat, 10, 64)
	if e != nil || id == 0 {
		return nil, errors.New("Проверьте Chat ID")
	}
	if token == "" {
		data, _ := os.ReadFile(filepath.Join(dir, "telegram.bin"))
		clear, e := protect(data, true)
		if e != nil {
			return nil, e
		}
		token = string(clear)
	}
	if !regexp.MustCompile(`^[0-9]+:[a-zA-Z0-9_-]{20,100}$`).MatchString(token) {
		return nil, errors.New("Проверьте токен")
	}
	return &bot{token: token, chat: chat, base: "https://api.telegram.org", client: &http.Client{Timeout: 9 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

type services struct {
	sync.Mutex
	value   snapshot
	stop    context.CancelFunc
	wg      sync.WaitGroup
	dir     string
	lastLog string
}

func (s *services) log(msg string) {
	s.Lock()
	defer s.Unlock()
	if msg == s.lastLog || len(msg) > 300 {
		return
	}
	s.lastLog = msg
	path := filepath.Join(s.dir, "events.log")
	if st, e := os.Stat(path); e == nil && st.Size() > 256000 {
		os.Remove(path)
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		fmt.Fprintln(f, time.Now().Format("02.01 15:04:05"), strings.ReplaceAll(msg, "\n", " "))
		f.Close()
	}
}
func (s *services) read() snapshot { s.Lock(); defer s.Unlock(); return s.value }
func (s *services) shutdown() {
	if s.stop != nil {
		s.stop()
		s.wg.Wait()
		s.stop = nil
	}
}
func (s *services) start(enabled, eco, tg bool, chat string) string {
	s.shutdown()
	s.value = snapshot{State: "Выключен", Telegram: "Выключен", Duration: "—"}
	if !enabled && !tg {
		return ""
	}
	var b *bot
	if tg {
		var e error
		b, e = newBot(s.dir, "", chat)
		if e != nil {
			return e.Error()
		}
		s.value.Telegram = "Подключение"
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.stop = cancel
	interval := 2 * time.Second
	if eco {
		interval = 6 * time.Second
	}
	events := make(chan snapshot, 32)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		var tracker processTracker
		lastState := ""
		defer tracker.close()
		for ctx.Err() == nil {
			m := tracker.sample()
			s.Lock()
			if b != nil && m.State != lastState {
				select {
				case events <- m:
					lastState = m.State
				default:
				}
			}
			m.Telegram = s.value.Telegram
			s.value = m
			s.Unlock()
			if m.State != "Запущен" && m.State != "Не запущен" {
				s.log(m.State)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}
	}()
	if b != nil {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			for ctx.Err() == nil {
				s.Lock()
				m := s.value
				for len(events) > 0 {
					b.enqueue(<-events)
				}
				s.Unlock()
				if m.State == "Выключен" {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Second):
					}
					continue
				}
				status := "Подключён"
				wait := interval
				if e := b.cycle(ctx, m); e != nil && ctx.Err() == nil {
					status = e.Error()
					s.log(status)
					wait = 15 * time.Second
				}
				s.Lock()
				s.value.Telegram = status
				s.Unlock()
				select {
				case <-ctx.Done():
					return
				case <-time.After(wait):
				}
			}
		}()
	}
	return ""
}

type processTracker struct {
	sessionOnly bool
	handle      windows.Handle
	pid         uint32
	start       time.Time
	last        string
	elapsed     string
}

func (p *processTracker) close() {
	if p.handle != 0 {
		windows.CloseHandle(p.handle)
		p.handle = 0
	}
}
func gamePID() (uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), "RobloxPlayerBeta.exe") {
			return e.ProcessID, nil
		}
	}
	return 0, nil
}

type windowInfo struct {
	pid     uint32
	h       uintptr
	problem string
}

var inspectWindow = windows.NewCallback(func(h uintptr, w *windowInfo) uintptr {
	var pid uint32
	call("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
	if pid != w.pid || call("IsWindowVisible", h) == 0 {
		return 1
	}
	var title [256]uint16
	call("GetWindowTextW", h, uintptr(unsafe.Pointer(&title[0])), 256)
	text := strings.ToLower(windows.UTF16ToString(title[:]))
	switch {
	case strings.Contains(text, "disconnect") || strings.Contains(text, "потеря соединения"):
		w.problem = "Потеря соединения"
	case strings.Contains(text, "error") || strings.Contains(text, "ошибка") || strings.Contains(text, "crash"):
		w.problem = "Окно ошибки"
	case w.h == 0 || h == call("GetForegroundWindow"):
		w.h = h
	}
	return 1
})

func (p *processTracker) sample() snapshot {
	defer physicalPixels()()
	m := snapshot{State: "Не запущен", Screen: fmt.Sprintf("%d × %d", call("GetSystemMetrics", 0), call("GetSystemMetrics", 1)), Window: "—", Menu: "Не определено", Duration: "—"}
	pid, e := gamePID()
	if e != nil {
		m.State = "Нет данных"
		return m
	}
	if pid == 0 {
		if p.pid != 0 {
			p.last = "Закрыт"
			var code uint32
			if p.handle != 0 && windows.GetExitCodeProcess(p.handle, &code) == nil && code != 0 && code != 259 {
				p.last = "Аварийное завершение"
			}
			p.close()
			p.pid = 0
		}
		if p.last != "" {
			m.State = p.last
			m.Duration = p.elapsed
		}
		return m
	}
	if pid != p.pid {
		p.close()
		p.pid = pid
		p.start = time.Now()
		p.handle, _ = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		var ct, et, kt, ut windows.Filetime
		if p.handle != 0 && windows.GetProcessTimes(p.handle, &ct, &et, &kt, &ut) == nil {
			p.start = time.Unix(0, ct.Nanoseconds())
		}
	}
	m.State = "Запущен"
	m.Started = p.start.UnixMilli()
	m.Seconds = int64(time.Since(p.start) / time.Second)
	m.Duration = time.Since(p.start).Truncate(time.Second).String()
	p.elapsed = m.Duration
	info := windowInfo{pid: pid}
	call("EnumWindows", inspectWindow, uintptr(unsafe.Pointer(&info)))
	if info.h != 0 {
		m.Active = call("GetForegroundWindow") == info.h
		var rect [4]int32
		call("GetWindowRect", info.h, uintptr(unsafe.Pointer(&rect)))
		m.Window = fmt.Sprintf("%d × %d · x %d, y %d", rect[2]-rect[0], rect[3]-rect[1], rect[0], rect[1])
		if call("IsHungAppWindow", info.h) != 0 {
			m.State = "Не отвечает"
		}
	}
	if info.problem != "" {
		m.State = info.problem
	}
	if !p.sessionOnly && m.Active && m.State == "Запущен" {
		if obs := captureMenu("monitor", info.h, ""); obs.State != "" {
			m.Menu = obs.State
		}
	}
	return m
}
func startup(on, hidden bool) error {
	key, _, e := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer key.Close()
	if !on {
		e = key.DeleteValue("SanDiegoHelper")
		if e == registry.ErrNotExist {
			return nil
		}
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	cmd := `"` + exe + `"`
	if hidden {
		cmd += " --tray"
	}
	return key.SetStringValue("SanDiegoHelper", cmd)
}

func (s *services) bind() {
	view.Bind("sdServices", s.start)
	view.Bind("sdSession", func() snapshot {
		tracker := processTracker{sessionOnly: true}
		defer tracker.close()
		return tracker.sample()
	})
	view.Bind("sdSnapshot", s.read)
	view.Bind("sdLog", s.log)
	view.Bind("sdStartup", startup)
	view.Bind("sdLogRead", func() string { data, _ := os.ReadFile(filepath.Join(s.dir, "events.log")); return string(data) })
	view.Bind("sdTelegram", func(action, token, chat string) string {
		path := filepath.Join(s.dir, "telegram.bin")
		if action == "delete" {
			if e := os.Remove(path); e != nil && !os.IsNotExist(e) {
				return "Ошибка удаления"
			}
			return "Токен удалён"
		}
		b, err := newBot(s.dir, token, chat)
		if err != nil {
			return err.Error()
		}
		if action == "save" {
			data, e := protect([]byte(b.token), false)
			if e != nil || os.WriteFile(path, data, 0600) != nil {
				return "Не удалось сохранить токен"
			}
			return "Токен защищён Windows"
		}
		if action != "test" && action != "verify" {
			return "Неизвестная команда"
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			msg := "Бот и чат доступны"
			if action == "test" {
				msg = "Уведомление отправлено"
				err = b.send(ctx, "SAN DIEGO HELPER\nТестовое уведомление")
			} else {
				err = b.request(ctx, "getMe", struct{}{}, nil)
				if err == nil {
					err = b.request(ctx, "getChat", map[string]string{"chat_id": chat}, nil)
				}
			}
			if err != nil {
				msg = err.Error()
			}
			view.Dispatch(func() { view.Eval(fmt.Sprintf("window.botAnswer(%q)", msg)) })
		}()
		return ""
	})
}
