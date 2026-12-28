package main

import (
	"image"
	"testing"
	"time"
)

func TestRouteCommute(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		scale int
		close bool
		want  int
	}{{100, false, 1800}, {150, false, 1800}, {75, true, 1800}} {
		c := planLeg(sight{x: 163, y: 70, score: .9, scale: tc.scale, closeSample: tc.close}, 1800, now)
		a, b := c.endpoints(1920, 1080)
		if c.phase != preview || c.duration.Milliseconds() != int64(tc.want) || a.X != 960 || b != image.Pt(978, 420) {
			t.Fatal(c, a, b)
		}
		c.phase = walking
		c.start = now
		if c.progress(now.Add(c.duration/2)) != 50 || c.progress(now.Add(c.duration)) != 100 {
			t.Fatal("timing")
		}
	}
	for _, hit := range []sight{{}, {near: true, score: 1, scale: 100}, {tracked: true, score: .9, scale: 120}, {ambiguous: true, score: .9, scale: 100}} {
		if planLeg(hit, 1800, now).phase != looking {
			t.Fatal("unsafe start", hit)
		}
	}
}

func TestRouteMovingPrompt(t *testing.T) {
	prompt := func(x int) frame {
		f := canvas()
		f.paint(x-13, 630, 26, 29, snow)
		f.paint(x-11, 632, 22, 25, rgb{})
		f.paint(x-3, 639, 3, 10, snow)
		f.stripes(x+36, 650, 120, 10)
		return f
	}
	f := prompt(809)
	m, err := f.teachPrompt(image.Pt(809, 644))
	if err != "" {
		t.Fatal(err)
	}
	moved := prompt(742)
	hit := moved.promptHit(true, m, nil)
	if !hit.prompt || !hit.near {
		t.Fatal("lost caption", hit)
	}
	n := navigator{car: true}
	if s := n.decide(hit); s.key != 0 {
		t.Fatal("one frame")
	}
	if s := n.decide(hit); s.key != interact {
		t.Fatal("off-centre interaction", s)
	}
	if !buyLabel("Buy El Diablo Box") || buyLabel("Take out El Diablo Box") || buyLabel("Buy Another Box") {
		t.Fatal("caption filter")
	}
	if hit := f.promptHit(false, mark{}, func(buf []byte, w, h int) string {
		if w*h != len(buf) {
			t.Fatal("crop")
		}
		return "Buy El Diablo Box"
	}); !hit.prompt {
		t.Fatal("prompt")
	}
}

func TestRouteCircularSearch(t *testing.T) {
	for _, car := range []bool{true, false} {
		n := navigator{precise: true, halfTurnMS: 900, car: car}
		now := time.Now()
		turned := 0
		for i := 0; i < 27; i++ {
			m := n.plan(sight{ambiguous: i >= 10 && i < 13}, now.Add(time.Duration(i)*time.Second))
			if m.err != "" || m.key != 0 && m.key != rightTurn {
				t.Fatal(i, m)
			}
			turned += m.ms
		}
		if turned < 1800 {
			t.Fatal("search stopped short", turned)
		}
		hit := sight{score: .96, x: 160, y: 64, scale: 100}
		if n.plan(hit, now).key != 0 || n.plan(hit, now).key != forward {
			t.Fatal("could not lock late target")
		}
	}
	n := navigator{precise: true, halfTurnMS: 2500}
	for i := 0; i < 100; i++ {
		if n.decide(sight{}).err != "" {
			return
		}
	}
	t.Fatal("unbounded search")
}
