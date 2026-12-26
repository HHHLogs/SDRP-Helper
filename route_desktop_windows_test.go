package main

import (
	"golang.org/x/sys/windows"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

// The test receiver is an ordinary window. Only the foreground player
// identity predicate is substituted. All three presses go through RegisterHotKey.
func TestWalkDesktop(t *testing.T) {
	if os.Getenv("SD_DESKTOP_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := windows.NewLazySystemDLL("ole32.dll")
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()
	t.Setenv("LOCALAPPDATA", os.TempDir()+"\\route-"+time.Now().Format("150405.000"))
	var receiver uintptr
	walkPlayer = func(h uintptr) bool { return h != 0 && h == receiver }
	defer func() { walkPlayer = player }()
	var messages []uint32
	callback := windows.NewCallback(func(h, msg, w, l, id, ref uintptr) uintptr {
		if w == 'W' && (msg == 0x100 || msg == 0x101) {
			messages = append(messages, uint32(msg<<8|(l>>16)&255))
		}
		result, _, _ := controls.NewProc("DefSubclassProc").Call(h, msg, w, l)
		return result
	})
	complete := false
	run(func() {
		view.Bind("walkFixture", func() bool {
			if registered[102] != "F11" {
				t.Errorf("bindings %v", registered)
				return false
			}
			receiver = call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Receiver"))), 0x80c00000, 100, 100, 410, 200, 0, 0, 0, 0)
			ok, _, _ := controls.NewProc("SetWindowSubclass").Call(receiver, callback, 1, 0)
			call("ShowWindow", receiver, 5)
			call("SetForegroundWindow", receiver)
			call("SetFocus", receiver)
			return ok != 0 && call("GetForegroundWindow") == receiver
		})
		view.Bind("walkPress", func(v int, down bool) bool {
			if call("GetForegroundWindow") != receiver {
				return false
			}
			e := winInput{Kind: 1, DX: int32(v)}
			if !down {
				e.DY = 2
			}
			return inputEvent(e, "test") == ""
		})
		view.Bind("walkCheck", func(stage string, n int) {
			pairs := len(messages) == 12
			for i := 2; i < len(messages); i++ {
				if messages[i] != 0x10011+uint32(i%2)*256 {
					pairs = false
				}
			}
			if stage != "Воспроизведение завершено" || n != 5 || !pairs || walkDown('W') {
				t.Errorf("stage=%s count=%d messages=%x", stage, n, messages)
			}
			complete = true
			call("DestroyWindow", receiver)
			view.Destroy()
		})
		view.Init(`window.addEventListener("sd-ready",async()=>{
 const delay=ms=>new Promise(resolve=>clock.set(ms,resolve));
 const press=async(v,ms)=>{if(!await walkPress(v,true))throw Error("down");await delay(ms);if(!await walkPress(v,false))throw Error("up")};
 const until=async(fn,limit=50)=>{for(let i=0;i<limit;i++){if(fn())return;await delay(60)}throw Error("timeout")};
 try{
 p.player={nick:"TestPlayer"};launchHub();p.route.AutoLoad=false;select("civil");
 document.querySelector("#routeOn").click();
 await until(()=>lastRoute?.Stage?.startsWith("Готово"));
 if(!await walkFixture())throw Error("receiver");
 await press(122,70);await until(()=>lastRoute?.Running);
 await press(87,260);await delay(100);await press(122,70);
 await until(()=>p.route.Mode==="play"&&lastRoute?.Success);
 await press(122,70);await until(()=>lastRoute?.Running);
 await until(()=>lastRoute?.Success&&!lastRoute.Running,Math.ceil((lastRoute.Routes[0].Duration*p.route.Repeat+3000)/60));
 await walkCheck(lastRoute.Stage,lastRoute.Presses)
 }catch(e){await walkCheck(e.message+" "+JSON.stringify(lastRoute),-1)}
 })`)
		timeout := time.AfterFunc(20*time.Second, func() { view.Destroy() })
		t.Cleanup(func() { timeout.Stop() })
	})
	if !complete {
		t.Fatal("route desktop timeout")
	}
}
