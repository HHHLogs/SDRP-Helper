package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"unsafe"
)

var statHUD, ownedHUD, addHUD hudWindow
var widgetOrigin point
var ownedMask int
var plusProc = windows.NewCallback(func(h, msg, w, l, id, ref uintptr) uintptr {
	switch msg {
	case 0x84:
		return 1 // HTCLIENT even for a STATIC control
	case 0x21:
		return 3 // MA_NOACTIVATE
	case 0x201:
		return 0
	case 0x202:
		menu := call("CreatePopupMenu")
		defer call("DestroyMenu", menu)
		for i, label := range []string{"Пентхаус", "Дом", "Квартира"} {
			flags := uintptr(0)
			if ownedMask&(1<<i) != 0 {
				flags = 8
			}
			call("AppendMenuW", menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(wide(label))))
		}
		var p point
		call("GetCursorPos", uintptr(unsafe.Pointer(&p)))
		choice := call("TrackPopupMenu", menu, 0x102, uintptr(p.X), uintptr(p.Y), 0, h, 0)
		if choice >= 1 && choice <= 3 {
			view.Eval(fmt.Sprintf("window.toggleOwned(%d)", choice-1))
		}
		return 0
	}
	res, _, _ := controls.NewProc("DefSubclassProc").Call(h, msg, w, l)
	return res
})

func showWidgets(stats, owned, plus string, mask int) {
	h := call("GetForegroundWindow")
	var rect [4]int32
	origin := point{}
	if stats == "" && owned == "" || !player(h) || call("GetClientRect", h, uintptr(unsafe.Pointer(&rect))) == 0 || call("ClientToScreen", h, uintptr(unsafe.Pointer(&origin))) == 0 {
		statHUD.clear()
		ownedHUD.clear()
		addHUD.clear()
		return
	}
	widgetOrigin = point{origin.X + rect[2]/2, origin.Y + 12}
	ownedMask = mask
	statHUD.paint(stats, 0, 96, 0)
	ownedHUD.paint(owned, 0, 96, 0)
	addHUD.paint(plus, 0, 100, 0)
}
