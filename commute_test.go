package main

import (
	"image"
	"testing"
)

func TestRouteCommute(t *testing.T) {
	var c commute
	c.remember(forward, 456, 0)
	c.commit()
	for _, car := range []bool{true, false} {
		c.start(car)
		if c.replay || len(c.current) != 0 {
			t.Fatal("unexpected cache")
		}
		if car {
			c.remember(leftTurn, 70, 0)
		} else {
			c.remember(rightTurn, 80, 0)
		}
		c.remember(forward, 210, 0)
		c.remember(buy, 500, 0)
		c.remember(interact, 100, 0)
		c.commit()
	}
	for _, car := range []bool{true, false, true, false} {
		c.start(car)
		if !c.replay {
			t.Fatal("no replay")
		}
		step, ok := c.advance()
		if !ok || car && step.key != leftTurn || !car && step.key != rightTurn {
			t.Fatal(step)
		}
		if step, ok = c.advance(); !ok || step.key != forward || step.ms != 210 {
			t.Fatal(step)
		}
		if _, ok = c.advance(); ok {
			t.Fatal("unexpected input")
		}
		points := c.points()
		if len(points) != 3 || points[0].X >= points[2].X {
			t.Fatal(points)
		}
		c.commit()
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
