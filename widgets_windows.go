package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"unsafe"
)

var statHUD, ownedHUD, addHUD hudWindow
var widgetPos [2]point
var widgetRoom [2]point
var widgetBase, dragOffset point
var dragging uintptr

func scaledPosition(value, room, fallback int32) int32 {
	if value < 0 || value > 10000 {
		return min(room, max(0, fallback))
	}
	return (value*room + 5000) / 10000
}
func relativePosition(value, room int32) int32 {
	if room == 0 {
		return 0
	}
	return (value*10000 + room/2) / room
}

var dragProc = windows.NewCallback(func(h, msg, w, l, id, ref uintptr) uintptr {
	i := int(ref)
	var mouse point
	switch msg {
	case 0x84:
		return 1
	case 0x21:
		return 3
	case 0x201:
		if call("GetCursorPos", uintptr(unsafe.Pointer(&mouse))) != 0 {
			dragging = h
			dragOffset = point{mouse.X - widgetPos[i].X, mouse.Y - widgetPos[i].Y}
			call("SetCapture", h)
		}
		return 0
	case 0x200, 0x202:
		if dragging == h {
			room := widgetRoom[i]
			if call("GetCursorPos", uintptr(unsafe.Pointer(&mouse))) != 0 {
				pos := point{widgetBase.X + max(0, min(room.X, mouse.X-dragOffset.X-widgetBase.X)), widgetBase.Y + max(0, min(room.Y, mouse.Y-dragOffset.Y-widgetBase.Y))}
				widgetPos[i] = pos
				call("SetWindowPos", h, 0, uintptr(pos.X), uintptr(pos.Y), 0, 0, 0x15)
				if i == 1 {
					call("SetWindowPos", addHUD.overlay, 0, uintptr(pos.X+274), uintptr(pos.Y+6), 0, 0, 0x15)
				}
			}
			if msg == 0x202 || w&1 == 0 {
				dragging = 0
				call("ReleaseCapture")
				pos := widgetPos[i]
				view.Eval(fmt.Sprintf("window.saveWidgetPosition(%d,%d,%d)", i, relativePosition(pos.X-widgetBase.X, room.X), relativePosition(pos.Y-widgetBase.Y, room.Y)))
			}
		}
		return 0
	case 0x215:
		if dragging == h {
			dragging = 0
		}
	}
	res, _, _ := controls.NewProc("DefSubclassProc").Call(h, msg, w, l)
	return res
})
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

func showWidgets(stats, owned, plus string, mask int, edit bool, positions []int32) {
	h := call("GetForegroundWindow")
	var rect [4]int32
	origin := point{}
	if stats == "" && owned == "" || !player(h) || call("GetClientRect", h, uintptr(unsafe.Pointer(&rect))) == 0 || call("ClientToScreen", h, uintptr(unsafe.Pointer(&origin))) == 0 {
		statHUD.clear()
		ownedHUD.clear()
		addHUD.clear()
		return
	}
	if dragging != 0 && edit {
		return
	}
	widgetBase = origin
	for i, width := range []int32{388, 312} {
		room := point{max(0, rect[2]-width), max(0, rect[3]-44)}
		widgetRoom[i] = room
		x, y := int32(-1), int32(-1)
		if len(positions) == 4 {
			x, y = positions[2*i], positions[2*i+1]
		}
		widgetPos[i] = point{origin.X + scaledPosition(x, room.X, room.X/2), origin.Y + scaledPosition(y, room.Y, 12+54*int32(i))}
	}
	ownedMask = mask
	statHUD.paint(stats, 0, 96, 0)
	ownedHUD.paint(owned, 0, 96, 0)
	addHUD.paint(plus, 0, 100, 0)
	for i, h := range []uintptr{statHUD.overlay, ownedHUD.overlay} {
		if h == 0 {
			continue
		}
		controls.NewProc("SetWindowSubclass").Call(h, dragProc, 1, uintptr(i))
		const exStyle = ^uintptr(19)
		style := call("GetWindowLongW", h, exStyle)
		if edit {
			style &^= 32
		} else {
			style |= 32
		}
		call("SetWindowLongW", h, exStyle, style)
	}
	if plus != "" {
		call("SetWindowPos", addHUD.overlay, ^uintptr(0), 0, 0, 0, 0, 0x13)
	}
}
