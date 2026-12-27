package main

import (
	"image"
	"math/rand"
	"testing"
	"time"
)

func paintGoal(f frame, x, y int, seed int64) {
	r := rand.New(rand.NewSource(seed))
	for j := -7; j <= 7; j++ {
		for i := -7; i <= 7; i++ {
			v := byte(r.Intn(240))
			f.paint((x+i)*6, (y+j)*6, 6, 6, rgb{v, v, v})
		}
	}
}
func TestRouteShuttleVision(t *testing.T) {
	f := canvas()
	if _, msg := f.learn("boxFar", image.Pt(960, 540)); msg == "" {
		t.Fatal("accepted blank")
	}
	paintGoal(f, 160, 80, 31)
	samples, msg := f.learn("boxNear", image.Pt(960, 480))
	if msg != "" {
		t.Fatal(msg)
	}
	ref := samples["boxNear"]
	f = canvas()
	paintGoal(f, 90, 79, 31)
	hit := f.scene().search(ref, true)
	if !hit.near || hit.x != 90 || hit.y != 79 {
		t.Fatal(hit)
	}
	paintGoal(f, 260, 79, 31)
	if h := f.scene().search(ref, true); h.score != 0 {
		t.Fatal("ambiguous", h)
	}
	if h := canvas().scene().search(ref, false); h.score != 0 {
		t.Fatal("missing", h)
	}
}
func TestRouteShuttleLoop(t *testing.T) {
	for cycle := 0; cycle < 3; cycle++ {
		for _, car := range []bool{false, true} {
			n := navigator{car: car}
			if n.decide(sight{}).key != 0 || n.decide(sight{}).key != rightTurn {
				t.Fatal("scan")
			}
			for _, step := range []struct {
				x    int
				near bool
				key  uint16
			}{{80, false, leftTurn}, {240, false, rightTurn}, {160, false, forward}, {161, true, interact}} {
				if step.near && !car {
					step.key = buy
				}
				h := sight{x: step.x, y: 86, score: 1, near: step.near}
				if n.decide(h).key != 0 {
					t.Fatal("single frame input")
				}
				if m := n.decide(h); m.key != step.key {
					t.Fatal(m)
				}
			}
		}
	}
}
func TestRouteShuttleLimits(t *testing.T) {
	var n navigator
	n.decide(sight{})
	for i := 0; i < maxScans; i++ {
		if n.decide(sight{}).key != rightTurn {
			t.Fatal(i)
		}
	}
	if n.decide(sight{}).err == "" {
		t.Fatal("unbounded search")
	}
	n = navigator{}
	for i := 0; i < 9; i++ {
		n.decide(sight{x: 160, y: 90, score: 1})
	}
	if n.decide(sight{x: 160, y: 90, score: 1}).err == "" {
		t.Fatal("stuck")
	}
}

func TestRouteShuttleFeedback(t *testing.T) {
	var n navigator
	p := new(plane)
	n.turnFrame = p
	if n.checkTurn(p) != "" || n.frozen != 1 {
		t.Fatal("missing fallback")
	}
	n.turnFrame = p
	if n.checkTurn(p) == "" {
		t.Fatal("unchanged camera")
	}
	q := new(plane)
	for i := range q {
		q[i] = 100
	}
	n.turnFrame = p
	if n.checkTurn(q) != "" || n.frozen != 0 {
		t.Fatal("changed scene")
	}
	now := time.Now()
	n.plan(sight{}, now)
	if n.plan(sight{}, now.Add(8*time.Second)).err == "" {
		t.Fatal("timeout")
	}
	n = navigator{}
	for i := 0; i < 6; i++ {
		if m := n.decide(sight{ambiguous: true}); m.key != 0 || m.err != "" {
			t.Fatal("unsafe recovery", m)
		}
	}
	if n.decide(sight{ambiguous: true}).err == "" {
		t.Fatal("ambiguous")
	}
	for i := 0; i < 8; i++ {
		hit := sight{x: 160, y: 75, score: .9, scale: 100 + 10*i}
		if m := n.decide(hit); m.key != 0 || m.err != "" {
			t.Fatal("must confirm", m)
		}
		if m := n.decide(hit); m.key != forward || n.stuck != 0 {
			t.Fatal("approach", m)
		}
	}
}

func TestRouteShuttleSelectGoal(t *testing.T) {
	f := canvas()
	paintGoal(f, 160, 80, 51)
	paintGoal(f, 219, 65, 31)
	near, _ := f.teachGoal(image.Pt(960, 480))
	far, _ := f.teachGoal(image.Pt(219*6, 65*6))
	if hit := f.scene().locateGoal(near, far); !hit.ambiguous || hit.score != 0 {
		t.Fatal("competing targets", hit)
	}
	f = canvas()
	paintGoal(f, 120, 80, 51)
	if hit := f.scene().locateGoal(near, far); !hit.near || hit.x != 120 {
		t.Fatal(hit)
	}
	f = canvas()
	paintGoal(f, 158, 66, 31)
	if hit := f.scene().locateGoal(near, far); hit.near || hit.x != 158 || hit.score < .99 {
		t.Fatal(hit)
	}
}

func TestRouteShuttleContinuity(t *testing.T) {
	f := canvas()
	paintGoal(f, 160, 80, 43)
	ref, _ := f.teachGoal(image.Pt(960, 480))
	var n navigator
	for i := 0; i < 2; i++ {
		h := n.track.find(f.scene(), mark{}, ref)
		if m := n.decide(h); m.err != "" || (i == 1 && m.key != forward) {
			t.Fatal(i, m)
		}
	}
	// New lookalike appears after W. Full-frame search sees a tie.
	f = canvas()
	paintGoal(f, 163, 84, 43)
	paintGoal(f, 230, 80, 43)
	if !f.scene().locateGoal(mark{}, ref).ambiguous {
		t.Fatal("expected conflicting samples")
	}
	for i := 0; i < 2; i++ {
		h := n.track.find(f.scene(), mark{}, ref)
		if h.ambiguous || h.x != 163 || h.y != 84 {
			t.Fatal(h)
		}
		if m := n.decide(h); m.err != "" || (i == 1 && m.key != forward) {
			t.Fatal(m)
		}
	}
	for i := 0; i < 3; i++ {
		h := n.track.find(canvas().scene(), mark{}, ref)
		if m := n.decide(h); m.err != "" || m.key != 0 {
			t.Fatal("moved while occluded", m)
		}
	}
	if h := n.track.find(f.scene(), mark{}, ref); h.x != 163 {
		t.Fatal("lost anchor", h)
	}
}

func TestRouteShuttleModel(t *testing.T) {
	f := canvas()
	paintGoal(f, 160, 80, 31)
	ref, _ := f.teachGoal(image.Pt(960, 480))
	// The first live patch differs slightly from the learned reference.
	a := f.scene()
	alter := func(p *plane, start, end int) {
		for i := start; i < end; i++ {
			j := (73+i/15)*planeW + 153 + i%15
			p[j] = 255 - p[j]
		}
	}
	alter(a, 0, 17)
	var track goalTrack
	for i := 0; i < 2; i++ {
		track.find(a, mark{}, ref)
	}
	if track.model == nil {
		t.Fatal("not trained")
	}
	b := *a
	alter(&b, 17, 38)
	if h := b.locateGoal(mark{}, ref); h.score != 0 {
		t.Fatalf("fixture should lose original: %+v", h)
	}
	hit := track.find(&b, mark{}, ref)
	if !hit.tracked || hit.near || hit.x != 160 {
		t.Fatalf("context recovery: %+v", hit)
	}
	if h := track.model.recover(canvas().scene(), hit); h.score != 0 {
		t.Fatal("blank patch")
	}
}
