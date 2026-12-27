package main

import (
	"image"
	"path/filepath"
	"testing"
	"time"
)

func TestVehicleMemoryRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "compartments.json")
	p := loadProgress(path)
	// The first two compartments and number four are full. Resume at six.
	if err := p.save(compartments{true, true, false, true}); err != nil {
		t.Fatal(err)
	}
	r := vehicleRun{full: loadProgress(path).full}
	l, _ := vehicleRef(t, 6)
	now := time.Now()
	r.open(6, now)
	v := trunkView{cells: [7]cell{packed}}
	for i := 0; i < 3; i++ {
		d := r.advance(l, v, now)
		if i < 2 && (r.full[5] || d.click.X != 0) {
			t.Fatal("early completion")
		}
	}
	if r.pending != 3 || !r.full[5] || r.full[2] {
		t.Fatal(r)
	}
	if err := p.save(r.full); err != nil {
		t.Fatal(err)
	}
	if got := loadProgress(path).full; got != r.full || got.next(3) != 5 {
		t.Fatal(got)
	}
	if err := p.save(compartments{}); err != nil || loadProgress(path).full != (compartments{}) {
		t.Fatal("reset", err)
	}
}

func TestVehicleMemoryRoute(t *testing.T) {
	for mask := 0; mask < 64; mask++ {
		var full compartments
		for i := range full {
			full[i] = mask&(1<<i) != 0
		}
		for start := 1; start <= 6; start++ {
			route := full
			current := start
			route[current-1] = true
			for count := 0; count < 6; count++ {
				next := route.next(current)
				if next == 0 {
					break
				}
				if route[next-1] {
					t.Fatal("revisited", next)
				}
				route[next-1] = true
				current = next
			}
			for _, done := range route {
				if !done {
					t.Fatal("skipped", mask, start)
				}
			}
		}
	}
}
func TestVehicleMemoryReopened(t *testing.T) {
	r := vehicleRun{full: compartments{true, true, true, true, true, true}}
	now := time.Now()
	r.open(3, now)
	v := trunkView{cells: [7]cell{vacant}, centers: [7]image.Point{{50, 50}}}
	if d := r.advance(layout{}, v, now); d.done || r.full[2] || d.click != v.centers[0] {
		t.Fatal(d)
	}
	if d := r.advance(layout{}, v, now.Add(10*time.Second)); !d.failed || r.full[2] {
		t.Fatal(d)
	}
}
func TestVehicleMissedSwitch(t *testing.T) {
	l, state := vehicleRef(t, 2)
	now := time.Now()
	r := vehicleRun{current: 2, pending: 3, deadline: now.Add(6 * time.Second), switchRetry: now.Add(2 * time.Second)}
	attempts := 0
	for i := 1; i <= 30; i++ {
		d := r.frame(l, state, now.Add(time.Duration(i)*150*time.Millisecond))
		if d.click.X > 0 {
			attempts++
		}
		if d.failed || d.done || r.full[2] {
			t.Fatal(d)
		}
	}
	if attempts != 1 {
		t.Fatal(attempts)
	}
}
func TestVehicleMissingProgress(t *testing.T) {
	now := time.Now()
	q := loading{size: 1, stage: "fill", since: now}
	v := trunkView{cells: [7]cell{vacant}}
	if d := q.step(v, now.Add(11*time.Second)); !d.failed || d.click.X != 0 {
		t.Fatal(d)
	}
	v.red = 14
	if d := q.step(v, now.Add(15*time.Second)); d.failed || d.done {
		t.Fatal(d)
	}
}

func TestVehicleBagRecovery(t *testing.T) {
	now := time.Now()
	q := loading{size: 3}
	v := trunkView{cells: [7]cell{vacant, vacant, vacant}, centers: [7]image.Point{{10, 10}, {20, 10}, {30, 10}}}
	q.step(v, now)
	v.backpack = true
	v.selected = 2
	v.box = image.Pt(80, 80)
	for i := 0; i < 3; i++ {
		d := q.step(v, now.Add(2*time.Second))
		if d.click == v.box || i == 2 && d.click != v.centers[0] {
			t.Fatal(d)
		}
	}
	v.cells[0] = packed
	for i := 0; i < 3; i++ {
		d := q.step(v, now.Add(3*time.Second))
		if d.click.X != 0 || d.done {
			t.Fatal(d)
		}
	}
	if q.stage != "choose" {
		t.Fatal(q.stage)
	}
	q.step(v, now.Add(4*time.Second))
	if d := q.step(v, now.Add(5*time.Second)); q.slot != 1 || d.click != v.box {
		t.Fatal(d)
	}
}

func TestVehicleDepletionResume(t *testing.T) {
	now := time.Now()
	r := vehicleRun{verify: true}
	r.open(4, now)
	r.stage = "bag"
	r.slot = 1
	r.filled = 1
	r.since = now
	v := trunkView{selected: 2, backpack: true, cells: [7]cell{packed, vacant, vacant}}
	var d decision
	for i := 0; i < 4; i++ {
		d = r.advance(layout{}, v, now)
	}
	if !d.failed || r.pending != 0 || r.auditing || r.preferred != 4 || r.depleted == "" || r.full[3] || d.click.X != 0 {
		t.Fatal(r, d)
	}
	path := filepath.Join(t.TempDir(), "progress.json")
	p := loadProgress(path)
	if err := p.store(r.full, r.preferred); err != nil {
		t.Fatal(err)
	}
	saved := loadProgress(path)
	next := vehicleRun{resume: true, preferred: saved.resume, full: saved.full}
	l, state := vehicleRef(t, 1)
	next.frame(l, state, now)
	if next.pending != 4 {
		t.Fatal(next.pending)
	}
}
