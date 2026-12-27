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
