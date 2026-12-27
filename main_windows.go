package main

import (
	"fmt"
	web "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"
)

const title = "San Diego Helper"
const trayEvent = 0x8007

var (
	user          = windows.NewLazySystemDLL("user32.dll")
	controls      = windows.NewLazySystemDLL("comctl32.dll")
	shell         = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	view          web.WebView
	hwnd, taskbar uintptr
	tray          iconData
	registered    = map[uintptr]string{}
	timers        = map[int]*time.Timer{}
)

func wide(s string) *uint16 { return windows.StringToUTF16Ptr(s) }

//go:uintptrescapes
func call(name string, args ...uintptr) uintptr {
	r, _, _ := user.NewProc(name).Call(args...)
	return r
}
func alert(msg string) {
	call("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(msg))), uintptr(unsafe.Pointer(wide(title))), 16)
}

type iconData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	InfoTitle          [64]uint16
	InfoFlags          uint32
	GUID               [16]byte
	Balloon            uintptr
}

func notifyIcon(op uintptr) bool {
	r, _, _ := shell.Call(op, uintptr(unsafe.Pointer(&tray)))
	return r != 0
}
func show() { call("ShowWindow", hwnd, 9); call("SetForegroundWindow", hwnd) }
func menu() {
	h := call("CreatePopupMenu")
	defer call("DestroyMenu", h)
	for i, name := range []string{"Открыть", "Остановить всё", "Выход"} {
		call("AppendMenuW", h, 0, uintptr(i+1), uintptr(unsafe.Pointer(wide(name))))
	}
	var pt point
	call("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
	call("SetForegroundWindow", hwnd)
	switch call("TrackPopupMenu", h, 0x102, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0) {
	case 1:
		show()
	case 2:
		view.Eval("window.hot(p.panic)")
	case 3:
		view.Destroy()
	}
	call("PostMessageW", hwnd, 0, 0, 0)
}
func proc(h, msg, w, l, id, ref uintptr) uintptr {
	switch msg {
	case 0x112: // WM_SYSCOMMAND
		if w&0xfff0 == 0xf020 && tray.Window != 0 {
			call("ShowWindow", h, 0)
			return 0
		}
	case 5:
		if w == 1 && tray.Window != 0 {
			call("ShowWindow", h, 0)
		}
	case trayEvent:
		switch l {
		case 0x202:
			show()
		case 0x205:
			menu()
		}
		return 0
	case taskbar:
		if !notifyIcon(0) {
			tray.Window = 0
			show()
		}
	case 0x312:
		if key, ok := registered[w]; ok {
			stopPump()
			live = nil
			autoGarage.run = nil
			trunkRun = nil
			deal = nil
			armed.window = 0
			if w != 101 {
				armed.key = key
				armed.window = call("GetForegroundWindow")
				armed.until = time.Now().Add(7 * time.Second)
			}
			view.Eval(fmt.Sprintf("window.hot(%q)", key))
		}
		return 0
	case 2:
		notifyIcon(2)
		keys(nil)
	}
	r, _, _ := controls.NewProc("DefSubclassProc").Call(h, msg, w, l)
	return r
}
func keys(list []string) string {
	for i := range registered {
		call("UnregisterHotKey", hwnd, i)
		delete(registered, i)
	}
	bad := ""
	for j, k := range list {
		if j > 24 {
			return "limit"
		}
		mod, code := keyCode(k)
		i := uintptr(101 + j)
		if code == 0 || call("RegisterHotKey", hwnd, i, mod, code) == 0 {
			if bad == "" {
				bad = k
			}
		} else {
			registered[i] = k
		}
	}
	return bad
}

// Dispatch one shots via the UI thread even when the WebView is hidden.
func timer(id, ms int) {
	if t := timers[id]; t != nil {
		t.Stop()
		delete(timers, id)
	}
	if ms <= 0 || ms > 60000 {
		return
	}
	timers[id] = time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
		view.Dispatch(func() {
			if _, ok := timers[id]; ok {
				delete(timers, id)
				view.Eval(fmt.Sprintf("window.tick(%d)", id))
			}
		})
	})
}
func main() { run(nil) }
func run(setup func()) {
	runtime.LockOSThread()
	windows.NewLazySystemDLL("kernel32.dll").NewProc("SetDefaultDllDirectories").Call(0x800)
	mutex, _, err := windows.NewLazySystemDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\SanDiegoHelper-v1"))))
	if mutex != 0 {
		defer windows.CloseHandle(windows.Handle(mutex))
	}
	if mutex == 0 || err == windows.ERROR_ALREADY_EXISTS {
		alert("Проверьте, не запущен ли San Diego Helper в трее.")
		return
	}
	if ver, e := webviewloader.GetInstalledVersion(); e != nil || ver == "" {
		alert("Для запуска установите Microsoft Edge WebView2 Runtime")
		return
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "SanDiegoHelper")
	if os.MkdirAll(dir, 0700) != nil {
		alert("Не удалось создать папку настроек")
		return
	}
	path := filepath.Join(dir, "settings.json")
	view = web.NewWithOptions(web.WebViewOptions{AutoFocus: true, DataPath: filepath.Join(dir, "WebView"), WindowOptions: web.WindowOptions{Title: title, Center: true, Width: min(1050, uint(call("GetSystemMetrics", 0))), Height: min(790, uint(call("GetSystemMetrics", 1))-48), IconId: 1}})
	if view == nil {
		alert("Не удалось открыть WebView2")
		return
	}
	hwnd = uintptr(view.Window())
	view.SetSize(675, 560, web.HintMin)
	taskbar = call("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	ok, _, _ := controls.NewProc("SetWindowSubclass").Call(hwnd, windows.NewCallback(proc), 1, 0)
	if ok == 0 {
		alert("Ошибка инициализации окна")
		return
	}
	tray = iconData{Size: uint32(unsafe.Sizeof(tray)), Window: hwnd, ID: 1, Flags: 7, Message: trayEvent, Icon: call("GetClassLongPtrW", hwnd, ^uintptr(13))}
	if tray.Icon == 0 {
		tray.Icon = call("LoadIconW", 0, 32512)
	}
	copy(tray.Tip[:], windows.StringToUTF16(title))
	if !notifyIcon(0) {
		tray.Window = 0
		alert("Трей недоступен. Используется обычное сворачивание.")
	}
	svc := &services{dir: dir}
	svc.bind()
	defer svc.shutdown()
	view.Bind("sdShow", show)
	view.Bind("sdLoad", func() string {
		b, e := os.ReadFile(path)
		if os.IsNotExist(e) {
			return "{}"
		}
		return string(b)
	})
	view.Bind("sdSave", func(s string) error { return writeSettings(path, s) })
	view.Bind("sdTimer", timer)
	view.Bind("sdKeys", keys)
	view.Bind("sdHud", display)
	view.Bind("sdMeter", meter)
	view.Bind("sdWidgets", showWidgets)
	view.Bind("sdProperty", func(data string) { propertyHUD.paint(data, 0, 92, 24) })
	bindLive(dir)
	defer bindRoute(dir)()
	view.Bind("sdObserve", observe)
	view.Bind("sdAct", act)
	view.Bind("sdProbe", func() string { return probeClick(hwnd) })
	progress = loadProgress(filepath.Join(dir, "compartments.json"))
	view.Bind("sdCompartments", func(reset bool) (compartments, error) {
		if reset && trunkRun == nil {
			if err := progress.save(compartments{}); err != nil {
				return progress.full, err
			}
		}
		return progress.full, nil
	})
	view.Bind("sdTrunk", trunkTick)
	view.Bind("sdBorder", borderTick)
	if setup != nil {
		setup()
	}
	view.SetHtml(page())
	if tray.Window != 0 && len(os.Args) > 1 && os.Args[1] == "--tray" {
		call("ShowWindow", hwnd, 0)
	}
	view.Run()
	stopPump()
	for _, t := range timers {
		t.Stop()
	}
	notices.clear()
	propertyHUD.clear()
	showWidgets("", "", "", 0, false, nil)
}
