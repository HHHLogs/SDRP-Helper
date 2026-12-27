package main

import (
	"image"
	"math"
)

// A leg starts at an actual interaction. Do not reuse the initial approach
// from an arbitrary starting point as the return route.
type pathStep struct {
	key      uint16
	ms, drag int
}
type commute struct {
	legs           [2][]pathStep
	current        []pathStep
	side, index    int
	active, replay bool
}

func (c *commute) start(toCar bool) {
	c.side = 0
	if toCar {
		c.side = 1
	}
	c.active = true
	c.index = 0
	c.current = c.legs[c.side]
	c.replay = len(c.current) > 0
}
func (c *commute) remember(key uint16, ms, drag int) {
	if c.active && !c.replay && (key == forward || key == leftTurn || key == rightTurn) {
		c.current = append(c.current, pathStep{key, ms, drag})
		c.index = len(c.current)
	}
}
func (c *commute) commit() {
	if !c.active {
		return
	}
	if !c.replay {
		for _, s := range c.current {
			if s.key == forward {
				c.legs[c.side] = c.current
				break
			}
		}
	}
	c.active = false
}
func (c *commute) advance() (pathStep, bool) {
	if !c.active || !c.replay || c.index >= len(c.current) {
		return pathStep{}, false
	}
	s := c.current[c.index]
	c.index++
	return s, true
}

// Schematic dead reckoning, without world coordinates. Rotate relative to
// the first forward pulse, since turning at the start is not a displacement.
func (c *commute) points() []image.Point {
	path := []image.Point{{}}
	x, y, angle := 0., 0., 0.
	minX, minY, maxX, maxY := 0., 0., 0., 0.
	for _, s := range c.current {
		if s.key == forward {
			x += math.Cos(angle) * float64(s.ms)
			y += math.Sin(angle) * float64(s.ms)
		} else if x != 0 || y != 0 {
			amount := s.ms
			if s.key == leftTurn {
				amount = -amount
			}
			angle += float64(amount) * math.Pi / 1100
		}
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
		path = append(path, image.Pt(int(x), int(y)))
	}
	scale := min(210/max(1, maxX-minX), 82/max(1, maxY-minY))
	for i, p := range path {
		path[i] = image.Pt(122+int((float64(p.X)-(maxX+minX)/2)*scale), 58+int((float64(p.Y)-(maxY+minY)/2)*scale))
	}
	return path
}
