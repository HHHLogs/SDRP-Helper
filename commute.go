package main

import (
	"image"
	"time"
)

type legPhase byte

const (
	looking legPhase = iota
	preview
	walking
	arrival
)

// One immutable straight segment, calculated after aiming at the visible
// endpoint. Only the route timer advances it. No learned input is replayed.
type commute struct {
	phase           legPhase
	target          sight
	duration        time.Duration
	deadline, start time.Time
	drawn           bool
}

// Calibrated time refers to the far sample at its original scale. Apparent
// size is inversely proportional to distance at constant field of view.
// Near references use a separate scale, so never compare those directly.
func planLeg(hit sight, ms int, now time.Time) commute {
	if hit.score == 0 || hit.near || hit.ambiguous || hit.recovering || hit.tracked || hit.scale <= 0 {
		return commute{}
	}
	if ms == 0 {
		ms = 1800
	}
	if hit.closeSample {
		ms = ms * max(10, 100-hit.scale) / 100
	} else {
		ms = ms * 100 / hit.scale
	}
	return commute{phase: preview, target: hit, duration: time.Duration(max(100, min(15000, ms))) * time.Millisecond, deadline: now.Add(2 * time.Second)}
}
func (c *commute) progress(now time.Time) int {
	if c.phase == arrival {
		return 100
	}
	if c.phase != walking || c.duration <= 0 {
		return 0
	}
	return min(100, max(0, int(now.Sub(c.start)*100/c.duration)))
}
func (c *commute) endpoints(width, height int) (image.Point, image.Point) {
	return image.Pt(width/2, height*66/100), image.Pt(c.target.x*width/planeW, c.target.y*height/planeH)
}
