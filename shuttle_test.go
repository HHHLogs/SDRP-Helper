package main

import (
	"image"
	"math/rand"
	"testing"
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
			if n.decide(sight{}).key != rightTurn {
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
	for i := 0; i < 108; i++ {
		if n.decide(sight{}).key != rightTurn {
			t.Fatal(i)
		}
	}
	if n.decide(sight{}).err == "" {
		t.Fatal("unbounded search")
	}
	n = navigator{}
	for i := 0; i < 5; i++ {
		n.decide(sight{x: 160, y: 90, score: 1})
	}
	if n.decide(sight{x: 160, y: 90, score: 1}).err == "" {
		t.Fatal("stuck")
	}
}
