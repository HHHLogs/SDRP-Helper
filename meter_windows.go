package main

import (
	"golang.org/x/sys/windows"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows.Media.Ocr runs locally on an MTA thread. Keep recognized text
// inside this worker. Only the three numeric fields cross the UI bridge.
var combase = windows.NewLazySystemDLL("combase.dll")

type runtimeObject struct{ table *[16]uintptr }

//go:uintptrescapes
func (c *runtimeObject) invoke(index int, args ...uintptr) bool {
	hr, _, _ := syscall.SyscallN(c.table[index], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return int32(hr) >= 0
}
func (c *runtimeObject) release() { c.invoke(2) }
func (c *runtimeObject) query(id string) *runtimeObject {
	iid, _ := windows.GUIDFromString(id)
	var obj *runtimeObject
	c.invoke(0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)))
	return obj
}
func factory(name, id string) *runtimeObject {
	var h uintptr
	var obj *runtimeObject
	iid, _ := windows.GUIDFromString(id)
	combase.NewProc("WindowsCreateString").Call(uintptr(unsafe.Pointer(wide(name))), uintptr(len(name)), uintptr(unsafe.Pointer(&h)))
	if h != 0 {
		defer combase.NewProc("WindowsDeleteString").Call(h)
		combase.NewProc("RoGetActivationFactory").Call(h, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)))
	}
	return obj
}

// The labels in Roblox diagnostics are English even on Russian Windows.
func englishOCR(engines *runtimeObject) *runtimeObject {
	languages := factory("Windows.Globalization.Language", "{9b0252ac-0c27-44f8-b792-9793fb66c63e}")
	if languages == nil {
		return nil
	}
	defer languages.release()
	var name uintptr
	combase.NewProc("WindowsCreateString").Call(uintptr(unsafe.Pointer(wide("en-US"))), 5, uintptr(unsafe.Pointer(&name)))
	if name == 0 {
		return nil
	}
	defer combase.NewProc("WindowsDeleteString").Call(name)
	var language, engine *runtimeObject
	if !languages.invoke(6, name, uintptr(unsafe.Pointer(&language))) || language == nil {
		return nil
	}
	defer language.release()
	engines.invoke(9, uintptr(unsafe.Pointer(language)), uintptr(unsafe.Pointer(&engine)))
	return engine
}

func recognizeMeter(gray []byte, w, h int) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := combase.NewProc("RoInitialize").Call(1)
	if int32(hr) < 0 {
		return ""
	}
	defer combase.NewProc("RoUninitialize").Call()
	engines := factory("Windows.Media.Ocr.OcrEngine", "{5bffa85a-3384-3540-9940-699120d428a8}")
	if engines == nil {
		return ""
	}
	defer engines.release()
	var engine, buf, bmp, op, result *runtimeObject
	engine = englishOCR(engines)
	if engine == nil && (!engines.invoke(10, uintptr(unsafe.Pointer(&engine))) || engine == nil) {
		return ""
	}
	defer engine.release()
	buffers := factory("Windows.Storage.Streams.Buffer", "{71af914d-c10f-484b-bc50-14bc623b3a27}")
	if buffers == nil {
		return ""
	}
	defer buffers.release()
	n := uintptr(len(gray))
	if !buffers.invoke(6, n, uintptr(unsafe.Pointer(&buf))) {
		return ""
	}
	defer buf.release()
	if !buf.invoke(8, n) {
		return ""
	}
	access := buf.query("{905a0fef-bc53-11df-8c49-001e4fc686da}")
	if access == nil {
		return ""
	}
	defer access.release()
	var data *byte
	if !access.invoke(3, uintptr(unsafe.Pointer(&data))) || data == nil {
		return ""
	}
	copy(unsafe.Slice(data, len(gray)), gray)
	bitmaps := factory("Windows.Graphics.Imaging.SoftwareBitmap", "{df0385db-672f-4a9d-806e-c2442f343e86}")
	if bitmaps == nil {
		return ""
	}
	defer bitmaps.release()
	// ISoftwareBitmapStatics.CreateCopyFromBuffer, Gray8
	if !bitmaps.invoke(9, uintptr(unsafe.Pointer(buf)), 62, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&bmp))) {
		return ""
	}
	defer bmp.release()
	if !engine.invoke(6, uintptr(unsafe.Pointer(bmp)), uintptr(unsafe.Pointer(&op))) {
		return ""
	}
	defer op.release()
	info := op.query("{00000036-0000-0000-c000-000000000046}")
	if info == nil {
		return ""
	}
	defer info.release()
	deadline := time.Now().Add(3 * time.Second)
	for {
		var status uint32
		if !info.invoke(7, uintptr(unsafe.Pointer(&status))) || status > 1 {
			return ""
		}
		if status == 1 {
			break
		}
		if time.Now().After(deadline) {
			info.invoke(9)
			return ""
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !op.invoke(8, uintptr(unsafe.Pointer(&result))) {
		return ""
	}
	defer result.release()
	var str uintptr
	if !result.invoke(8, uintptr(unsafe.Pointer(&str))) || str == 0 {
		return ""
	}
	defer combase.NewProc("WindowsDeleteString").Call(str)
	ptr, _, _ := combase.NewProc("WindowsGetStringRawBuffer").Call(str, 0)
	return windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&ptr)))
}

var meterCache struct {
	sync.Mutex
	busy   bool
	hwnd   uintptr
	at     time.Time
	values metrics
}

func meter() metrics {
	h := call("GetForegroundWindow")
	if !player(h) {
		return metrics{}
	}
	c := &meterCache
	c.Lock()
	defer c.Unlock()
	if !c.busy && (h != c.hwnd || time.Since(c.at) > time.Second) {
		c.busy = true
		go func() {
			var pixels []byte
			var w, height int
			readClient("stats", h, "", func(_ uintptr, f frame, _ [4]int32, _ func() bool) observation {
				pixels, w, height = meterSheet(f)
				return observation{}
			})
			var v metrics
			if pixels != nil {
				v = parseMeter(recognizeMeter(pixels, w, height))
			}
			c.Lock()
			c.values, c.hwnd, c.at, c.busy = v, h, time.Now(), false
			c.Unlock()
		}()
	}
	if c.hwnd != h || time.Since(c.at) > 4*time.Second {
		return metrics{}
	}
	return c.values
}

// Limit OCR to the Render/RTT rows, the lower Graphics panel and the
// performance strip. Preserve antialiasing on small light text.
func meterSheet(f frame) ([]byte, int, int) {
	scale := 3
	if f.h > 1500 {
		scale = 2
	}
	if f.h > 2400 {
		scale = 1
	}
	left := min(f.w, max(560, f.h/2))
	top := min(f.h, max(160, f.h/6))
	cuts := [][4]int{
		{min(45, f.w/40), max(0, f.h/40), left, top},
		{min(45, f.w/40), f.h * 55 / 100, left, f.h * 78 / 100},
	}
	span := max(left, min(1100, f.w/2))
	for x := left; x < f.w; x += span - 100 {
		cuts = append(cuts, [4]int{x - 100, 0, min(x+span-100, f.w), min(top, 130)})
	}
	w, h := 0, 0
	for _, c := range cuts {
		w = max(w, c[2]-c[0]+16)
		h += c[3] - c[1] + 16
	}
	w *= scale
	h *= scale
	if w > 4000 || h > 4000 {
		return nil, 0, 0
	}
	sheet := make([]byte, w*h)
	for i := range sheet {
		sheet[i] = 255
	}
	row := 8
	for _, c := range cuts {
		for y := c[1]; y < c[3]; y++ {
			for x := c[0]; x < c[2]; x++ {
				r, g, b := f.color(x, y)
				v := min(r, g, b)
				if v < 120 {
					continue
				}
				shade := byte(max(0, 255-2*(v-120)))
				for k := 0; k < scale; k++ {
					off := (row*scale+k)*w + (x-c[0]+8)*scale
					for j := 0; j < scale; j++ {
						sheet[off+j] = shade
					}
				}
			}
			row++
		}
		row += 16
	}
	return sheet, w, h
}
