package main

import (
	"golang.org/x/sys/windows"
	"os"
	"runtime"
	"testing"
	"time"
)

// Opt in on an interactive Windows desktop. Exercises the real WebView,
// tray hide, WM_HOTKEY routing, native timers and transparent HUD.
func TestDesktop(t *testing.T) {
	if os.Getenv("SD_DESKTOP_TEST") != "1" {
		t.Skip("requires interactive Windows desktop")
	}
	runtime.LockOSThread()
	ole := windows.NewLazySystemDLL("ole32.dll")
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()
	t.Setenv("LOCALAPPDATA", os.TempDir())
	finished := false
	run(func() {
		view.Bind("testMinimize", func(probe string) {
			if probe != "Кнопка Windows получила клик" {
				t.Errorf("WebView click: %s", probe)
			}
			if tray.Window == 0 || registered[102] != "F6" {
				t.Error("tray or F6 registration failed")
			}
			call("PostMessageW", hwnd, 0x112, 0xf020, 0)
			call("PostMessageW", hwnd, 0x312, 102, 0)
		})
		view.Bind("testFinish", func(state string) {
			if state != "Completed" || call("IsWindowVisible", hwnd) != 0 {
				t.Error("background completion failed", state)
			}
			if overlay == 0 || call("IsWindowVisible", overlay) == 0 || call("GetWindowLongPtrW", overlay, ^uintptr(19))&0x8080020 != 0x8080020 {
				t.Error("HUD missing or interactive")
			}
			finished = true
			view.Destroy()
		})
		view.Init(`window.addEventListener('sd-ready',async()=>{
 p.player={nick:"TestPlayer"};launchHub();p.free.enabled=true;p.free.delay=85;select("civil")
 await sdKeys(bindings())
 await testMinimize(await window.sdProbe())
 clock.set(2200,()=>testFinish(app.mods.free.state))
 })`)
		timer := time.AfterFunc(15*time.Second, func() { view.Destroy() })
		t.Cleanup(func() { timer.Stop() })
	})
	if !finished {
		t.Fatal("desktop test did not complete")
	}
}

func TestWindowsServices(t *testing.T) {
	data, err := protect([]byte("test only"), false)
	if err != nil || string(data) == "test only" {
		t.Fatal("DPAPI", err)
	}
	plain, err := protect(data, true)
	if err != nil || string(plain) != "test only" {
		t.Fatal("DPAPI read", err)
	}
	s := services{dir: t.TempDir()}
	if msg := s.start(true, false, false, ""); msg != "" {
		t.Fatal(msg)
	}
	defer s.shutdown()
	for i := 0; i < 60; i++ {
		if s.read().Screen != "" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no monitor snapshot")
}
