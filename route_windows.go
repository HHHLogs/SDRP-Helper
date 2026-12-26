package main

import (
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

func studioWindow(h uintptr) bool {
	if h == 0 || call("GetForegroundWindow") != h {
		return false
	}
	var pid uint32
	call("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		if entry.ProcessID == pid {
			return strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "RobloxStudioBeta.exe")
		}
	}
	return false
}
func bindRoute(dir string) func() {
	b := &routeBridge{dir: dir}
	view.Bind("sdRoute", func(action, key, raw string) routeStatus {
		b.Lock()
		defer b.Unlock()
		fail := func(msg string) routeStatus { s := b.read(); s.Error = msg; s.Success = false; return s }
		switch action {
		case "enable":
			if err := b.enable(); err != nil {
				return fail("Не удалось открыть локальный порт 38971 или файл настроек")
			}
		case "disable":
			b.disable()
		case "map":
			if b.server == nil {
				return fail("Включите Auto Route")
			}
			path := filepath.Join(dir, "AutoRoute.rbxlx")
			if _, err := os.Stat(path); err == nil {
				path = filepath.Join(dir, "AutoRoute-"+time.Now().Format("20060102-150405.000")+".rbxlx")
			}
			if err := os.WriteFile(path, place(b.secret), 0600); err != nil {
				return fail("Ошибка создания карты")
			}
			b.status.File = path
			go func() { _ = exec.Command("explorer.exe", "/select,", path).Run() }()
		case "toggle":
			if b.status.Running {
				b.check(time.Now())
				if b.status.Running && b.cmd.Mode == "record" {
					b.finishRecording()
				} else if b.status.Running {
					b.stop("Остановлено", "", false)
				}
			} else {
				h := armed.window
				if b.server == nil || armed.key != key || time.Now().After(armed.until) || !studioWindow(h) {
					return fail("Нажмите бинд в Studio")
				}
				armed.window = 0
				b.focused = func() bool {
					return call("GetForegroundWindow") == h && call("IsWindowVisible", h) != 0 && call("IsIconic", h) == 0
				}
				var c routeCommand
				if json.Unmarshal([]byte(raw), &c) != nil {
					return fail("Проверьте параметры")
				}
				if msg := b.begin(c, time.Now()); msg != "" {
					return fail(msg)
				}
			}
		case "cancel":
			if b.status.Running {
				b.stop("Остановлено", "", false)
			}
		case "status":
		default:
			return fail("Неизвестная команда")
		}
		return b.read()
	})
	return func() { b.Lock(); defer b.Unlock(); b.disable() }
}
