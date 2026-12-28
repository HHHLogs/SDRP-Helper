package main

import (
	"image"
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestRouteShuttleCargo(t *testing.T) {
	f := canvas()
	f.stripes(910, 526, 100, 28)
	marks, msg := f.learn("received", image.Pt(960, 540))
	if msg != "" {
		t.Fatal(msg)
	}
	w := walker{opts: walkOptions{Mode: "shuttle", Repeat: 15}, status: walkStatus{Running: true}, shuttle: shuttleRun{samples: marks}}
	for i := 1; i <= 3; i++ {
		for purchase := 1; purchase <= 6; purchase++ {
			w.beginCargo(time.Now())
			w.cargo.phase = "collect"
			for _, sample := range []frame{f, canvas(), f} {
				w.collectFrame(sample)
				if !w.status.Loading || w.shuttle.car {
					t.Fatal("unconfirmed collection")
				}
			}
			w.collectFrame(f)
			if w.shuttle.purchases != purchase || w.shuttle.car != (purchase == 6) {
				t.Fatal("wrong purchase count")
			}
		}
		if !w.shuttle.car || w.status.Loading {
			t.Fatal("not heading to vehicle")
		}
		w.beginCargo(time.Now())
		w.cargo.phase = "load"
		w.replay.cycles = i
		w.cargo.queue = &vehicleRun{depleted: "Пусто"}
		if i < 3 {
			w.cargoResult(observation{Error: "Пусто"})
			if w.cargo.phase != "close" {
				t.Fatal("not closing")
			}
			w.resumeWalk(time.Now())
			if w.shuttle.car || w.status.Loading || !w.status.Running {
				t.Fatal("not returning")
			}
		} else {
			w.cargoResult(observation{Done: true, State: "Все отсеки заполнены"})
			if w.status.Running || !w.status.Success || w.status.Percent != 100 {
				t.Fatal("did not finish")
			}
		}
	}
}

// Exercise the actual scan-code path against our own foreground receiver.
// Target detection and purchase receipts are tested independently.
func TestRouteShuttleInput(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	defer physicalPixels()()
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80c00100, 80, 80, 500, 340, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("window")
	}
	defer call("DestroyWindow", h)
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("UpdateWindow", h)
	probePump(h)
	w := walker{window: h, opts: walkOptions{Mode: "shuttle", Pause: 500, BoxHold: 500, CarHold: 120}, status: walkStatus{Running: true}}
	defer w.stop("", "", false)
	// Preview uses the actual foreground receiver and the same decision code.
	w.tape.Width, w.tape.Height = walkSize(h)
	w.opts.Inspect = "box"
	for _, hit := range []sight{{}, {}, {x: 160, y: 80, score: 1, scale: 100, near: true}, {x: 160, y: 80, score: 1, scale: 100, near: true}} {
		if why := w.onSight(new(plane), hit, false, time.Now()); why != "" || w.held != 0 || w.status.Presses != 0 || w.align.drag {
			t.Fatal("input during preview", why)
		}
	}
	w.drawGoal()
	if goalHUD.overlay == 0 || call("IsWindowVisible", goalHUD.overlay) == 0 || !w.foreground() || call("GetWindowLongW", goalHUD.overlay, ^uintptr(19))&32 == 0 {
		t.Fatal("marker visibility/focus")
	}
	w.shuttle.hit = sight{}
	w.drawGoal()
	if call("IsWindowVisible", goalHUD.overlay) != 0 {
		t.Fatal("stale marker")
	}
	call("DestroyWindow", goalHUD.overlay)
	goalHUD = hudWindow{}
	w.opts.Inspect = ""
	for i := 0; i < 7; i++ {
		time.Sleep(time.Until(w.shuttle.next))
		probePump(h)
		hold := w.opts.BoxHold
		vk := uintptr('E')
		if i == 6 {
			vk = 'F'
			hold = w.opts.CarHold
		}
		near := sight{x: 160, y: 80, near: true, score: 1}
		w.shuttle.decide(near)
		m := w.shuttle.decide(near)
		if err := w.apply(walkStep{Mask: m.key}); err != "" {
			t.Fatal(err)
		}
		w.shuttle.next = time.Now().Add(time.Duration(hold) * time.Millisecond)
		time.Sleep(60 * time.Millisecond)
		if err := w.shuttleTick(time.Now()); err != "" {
			t.Fatal(err)
		}
		if !walkDown(vk) {
			t.Fatalf("missing press %d", i)
		}
		time.Sleep(time.Until(w.shuttle.next))
		if err := w.shuttleTick(time.Now()); err != "" {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
		if walkDown(vk) {
			t.Fatal("stuck key")
		}
		if w.status.Loading != (i == 6) {
			t.Fatal("cargo timing")
		}
	}
	if w.shuttle.purchases != 6 || w.cargo.phase != "wait" {
		t.Fatal("missing handoff")
	}
}

func TestRouteShuttleRetryF(t *testing.T) {
	f := canvas()
	paintGoal(f, 160, 80, 31)
	car, _ := f.teachGoal(image.Pt(960, 480))
	w := walker{opts: walkOptions{Mode: "shuttle"}}
	w.shuttle.car = true
	w.shuttle.samples = marks{"carNear": car}
	w.shuttle.hit = f.scene().search(car, true)
	start := time.Now()
	now := start.Add(4 * time.Second)
	w.beginCargo(start)
	if w.retryCar(f, "Меню отсеков", now) || w.retryCar(f, "", now) || w.retryCar(f, "", now) {
		t.Fatal("retry after menu")
	}
	w.beginCargo(start)
	if w.retryCar(f, "", start) || w.retryCar(f, "", now) || w.retryCar(canvas(), "", now) || w.retryCar(f, "", now) || !w.retryCar(f, "", now) || w.status.Loading {
		t.Fatal("retry confirmation")
	}
	w.beginCargo(start)
	if w.retryCar(f, "", now) || w.retryCar(f, "", now) {
		t.Fatal("second retry")
	}
}

func TestRoutePlannedTravel(t *testing.T) {
	if os.Getenv("SD_CLICK_TEST") != "1" {
		t.Skip("interactive desktop")
	}
	defer physicalPixels()()
	h := call("CreateWindowExW", 0x80, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80c00100, 80, 80, 600, 400, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("receiver")
	}
	defer call("DestroyWindow", h)
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	probePump(h)
	w := walker{window: h, opts: walkOptions{Mode: "shuttle", Follow: true, BoxWalk: 400, CarWalk: 600, TurnMS: 100}, status: walkStatus{Running: true}}
	defer w.stop("", "", false)
	w.tape.Width, w.tape.Height = walkSize(h)
	defer func() {
		pathHUD.clear()
		if pathHUD.overlay != 0 {
			call("DestroyWindow", pathHUD.overlay)
			pathHUD = hudWindow{}
		}
	}()
	for _, car := range []bool{false, true, false} {
		w.shuttle = shuttleRun{navigator: navigator{car: car}}
		w.pathRun = commute{}
		hit := sight{x: 160, y: 64, score: 1, scale: 100}
		for i := 0; i < 2; i++ {
			if err := w.onSight(new(plane), hit, false, time.Now()); err != "" {
				t.Fatal(err)
			}
		}
		if w.held != 0 || w.pathRun.phase != preview {
			t.Fatal("movement before plan")
		}
		w.drawPath()
		if !w.pathRun.drawn || !w.foreground() {
			t.Fatal("missing preview")
		}
		at := w.pathRun.start
		frames := w.status.Frames
		// This is a STATIC test window. Calling the Roblox scanner here would fail.
		for _, ms := range []int{-10, 0, 70, 200, 350} {
			if err := w.shuttleTick(at.Add(time.Duration(ms) * time.Millisecond)); err != "" {
				t.Fatal(err)
			}
			if (ms >= 0) != (w.held == forward) || w.status.Frames != frames {
				t.Fatal("scan or incorrect key state", ms)
			}
		}
		duration := 400
		if car {
			duration = 600
		}
		end := at.Add(time.Duration(duration) * time.Millisecond)
		if err := w.shuttleTick(end); err != "" || w.held != 0 || w.pathRun.phase != arrival || w.status.Frames != frames {
			t.Fatal("arrival", err)
		}
		w.drawPath()
		if err := w.onSight(new(plane), hit, false, end.Add(300*time.Millisecond)); err != "" || w.held != 0 {
			t.Fatal("walked beyond endpoint", err)
		}
		if err := w.onSight(new(plane), hit, false, end.Add(4*time.Second)); err == "" {
			t.Fatal("missing endpoint timeout")
		}
		probePump(h)
	}

	// Six purchases, missed distance, fresh approach, F, then automatic F8.
	w.shuttle = shuttleRun{}
	w.opts.CarHold = 150
	now := time.Now()
	for i := 0; i < 6; i++ {
		w.finishPress(now)
	}
	if !w.shuttle.car {
		t.Fatal("sixth purchase did not switch goal")
	}
	w.pathRun = commute{phase: arrival, target: sight{scale: 100}, deadline: now.Add(3 * time.Second)}
	hit := sight{score: .96, x: 160, y: 64, scale: 135}
	for i := 0; i < 2; i++ {
		if err := w.onSight(new(plane), hit, false, now); err != "" {
			t.Fatal(err)
		}
	}
	if w.pathRun.phase != preview || w.shuttle.corrections != 1 {
		t.Fatal("missing approach")
	}
	w.drawPath()
	at := w.pathRun.start
	if err := w.shuttleTick(at); err != "" || w.held != forward {
		t.Fatal("approach", err)
	}
	if err := w.shuttleTick(at.Add(time.Second)); err != "" || w.held != 0 {
		t.Fatal("release", err)
	}
	hit.near, hit.prompt = true, true
	for i := 0; i < 2; i++ {
		if err := w.onSight(new(plane), hit, false, at.Add(1500*time.Millisecond)); err != "" {
			t.Fatal(err)
		}
	}
	if w.held != interact {
		t.Fatal("missing F")
	}
	if err := w.shuttleTick(w.shuttle.next); err != "" || !w.status.Loading || w.cargo.phase != "wait" || w.held != 0 {
		t.Fatal("automatic F8", err)
	}
}
