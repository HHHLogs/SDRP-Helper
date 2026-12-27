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
	if !engines.invoke(10, uintptr(unsafe.Pointer(&engine))) || engine == nil {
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
				// Left-side FPS / Graphics panels.
				scale := 1
				if f.h <= 1900 {
					scale = 2
				}
				height = min(4000, f.h*scale)
				w = min(4000, (f.w/3)*scale)
				pixels = make([]byte, w*height)
				for y := 0; y < height; y++ {
					for x := 0; x < w; x++ {
						r, g, b := f.color(x/scale, y/scale)
						if r+g+b < 460 {
							pixels[y*w+x] = 255
						}
					}
				}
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
