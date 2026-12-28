package main

import (
	"image"
	"math"
	"time"
)

// The search plane is independent of desktop pixels. Each sample averages
// a small patch so camera motion doesn't alias single-pixel edges.
const planeW, planeH, patchRadius = 320, 180, 7

type plane [planeW * planeH]byte

func (f frame) scene() *plane {
	p := new(plane)
	for y := 0; y < planeH; y++ {
		for x := 0; x < planeW; x++ {
			sum := 0
			for _, j := range [2]int{1, 3} {
				for _, i := range [2]int{1, 3} {
					r, g, b := f.color((4*x+i)*f.w/(4*planeW), (4*y+j)*f.h/(4*planeH))
					sum += r + 2*g + b
				}
			}
			p[y*planeW+x] = byte(sum / 16)
		}
	}
	return p
}
func (f frame) teachGoal(mouse image.Point) (mark, string) {
	x, y := mouse.X*planeW/f.w, mouse.Y*planeH/f.h
	if x < 12 || x >= planeW-12 || y < 16 || y >= planeH-12 {
		return mark{}, "Наведите на цель ближе к центру"
	}
	p := f.scene()
	m := mark{X: x, Y: y, W: 15, H: 15}
	for j := -patchRadius; j <= patchRadius; j++ {
		base := (y+j)*planeW + x
		m.Pix = append(m.Pix, p[base-patchRadius:base+patchRadius+1]...)
	}
	if !goalValid(m) {
		return mark{}, "Выберите контрастную деталь"
	}
	return m, ""
}
func goalValid(m mark) bool {
	if len(m.Pix) != 225 || m.X < 12 || m.X >= planeW-12 || m.Y < 16 || m.Y >= planeH-12 {
		return false
	}
	a, b := 0, 0
	for _, v := range m.Pix {
		a += int(v)
		b += int(v) * int(v)
	}
	return b*225-a*a > 225*225*225
}

type sight struct {
	prompt                       bool
	tracked, recovering          bool
	x, y, scale                  int
	score                        float64
	near, closeSample, ambiguous bool
}
type stencil struct {
	offset, value [225]int
	sum, variance int
}

func makeStencil(m mark, scale int) stencil {
	var s stencil
	for i := range m.Pix {
		x, y := i%15-7, i/15-7
		s.offset[i] = int(math.Round(float64(y*scale)/100))*planeW + int(math.Round(float64(x*scale)/100))
		v := int(m.Pix[i])
		s.value[i] = v
		s.sum += v
		s.variance += v * v
	}
	s.variance = s.variance*225 - s.sum*s.sum
	return s
}
func (s *stencil) scoreAt(p *plane, at int) float64 {
	// Reject weak matches using a sparse pass before full correlation.
	a, b, c, d, e := 0, 0, 0, 0, 0
	for i := 0; i < 225; i += 8 {
		u, v := s.value[i], int(p[at+s.offset[i]])
		a += u
		b += v
		c += u * u
		d += v * v
		e += u * v
	}
	cov := 29*e - a*b
	if cov <= 0 || cov*cov*4 < (29*c-a*a)*(29*d-b*b) {
		return 0
	}
	b, d, e = 0, 0, 0
	for i, o := range s.offset {
		v := int(p[at+o])
		b += v
		d += v * v
		e += s.value[i] * v
	}
	variance := 225*d - b*b
	if variance < 100*225*225 || abs(b-s.sum) > 225*65 {
		return 0
	}
	return float64(225*e-s.sum*b) / math.Sqrt(float64(s.variance)*float64(variance))
}
func (p *plane) search(m mark, close bool) sight {
	return p.searchArea(m, close, image.Rect(0, 0, planeW, planeH))
}

func (p *plane) searchArea(m mark, close bool, area image.Rectangle) sight {
	var best, alt sight
	if !goalValid(m) {
		return best
	}
	scales := []int{100, 115, 135, 160, 190, 225}
	if close {
		scales = []int{100, 85, 70, 55, 115}
	}
	if area.Dx() < planeW {
		// More scale samples are affordable inside the tracked neighbourhood.
		if close {
			scales = []int{55, 65, 70, 78, 85, 92, 100, 108, 115, 125, 140}
		} else {
			scales = []int{90, 100, 108, 115, 125, 135, 145, 160, 175, 190, 205, 225, 245, 265}
		}
	}
	for _, scale := range scales {
		s := makeStencil(m, scale)
		border := (7*scale + 99) / 100
		for y := max(area.Min.Y, border, 12); y < min(area.Max.Y, planeH-max(border, 10)); y++ {
			for x := max(area.Min.X, border); x < min(area.Max.X, planeW-border); x++ {
				score := s.scoreAt(p, y*planeW+x)
				if score < .71 {
					continue
				}
				candidate := sight{x: x, y: y, scale: scale, score: score, closeSample: close, near: close && scale >= 100 && score >= .84 && abs(y-m.Y) <= 12}
				separate := abs(best.x-x) > 12 || abs(best.y-y) > 12
				if score > best.score {
					if separate {
						alt = best
					}
					best = candidate
				} else if separate && score > alt.score {
					alt = candidate
				}
			}
		}
	}
	if best.score-alt.score < .055 {
		return sight{ambiguous: best.score > 0}
	}
	return best
}

// Compare the same physical detail across scales. Never pick a winner
// between equally plausible targets at different screen positions.
func (p *plane) locateGoal(near, far mark) sight {
	return p.goalIn(near, far, image.Rect(0, 0, planeW, planeH))
}

func (p *plane) goalIn(near, far mark, area image.Rectangle) sight {
	a, b := p.searchArea(near, true, area), p.searchArea(far, false, area)
	if a.score == 0 && b.score == 0 {
		return sight{ambiguous: a.ambiguous || b.ambiguous}
	}
	if a.score != 0 && b.score != 0 {
		if abs(a.x-b.x)+abs(a.y-b.y) > 20 && math.Abs(a.score-b.score) < .07 {
			return sight{ambiguous: true}
		}
		if a.near && a.score+.05 >= b.score {
			return a
		}
	}
	if a.score >= b.score {
		return a
	}
	return b
}

func (p *plane) changed(other *plane) bool {
	// Ignore the HUD, reticle and player. Require changes across the scene.
	changes := 0
	for y := 28; y < 150; y += 4 {
		for x := 28; x < 292; x += 4 {
			if x > 122 && x < 198 {
				continue
			}
			i := y*planeW + x
			if abs(int(p[i])-int(other[i])) > 14 {
				changes++
			}
		}
	}
	return changes >= 90
}

const maxScans = 16

// Lock only after two consistent observations. Never hand off to a
// distant lookalike while walking. Recovery frames cannot send input.
type goalTrack struct {
	model     *goalModel
	bridges   int
	anchor    sight
	candidate sight
	misses    int
}

func (t *goalTrack) find(p *plane, near, far mark) sight {
	var hit sight
	if t.anchor.score > 0 {
		a := t.anchor
		for _, radius := range []int{13, 32, 54} {
			if radius == 54 && t.misses < 2 {
				break
			}
			hit = p.goalIn(near, far, image.Rect(a.x-radius, a.y-radius, a.x+radius+1, a.y+radius+1))
			if hit.ambiguous || hit.score > 0 {
				break
			}
		}
		if hit.score == 0 && t.bridges < 8 {
			if recovered := t.model.recover(p, a); recovered.score > 0 {
				hit = recovered
				t.bridges++
			}
		}
		if hit.score == 0 {
			t.candidate = sight{}
			t.misses++
			if t.misses <= 4 {
				return sight{ambiguous: hit.ambiguous, recovering: true}
			}
			// Drop the stale anchor, then require a new pair of detections.
			*t = goalTrack{}
			return sight{}
		}
	} else {
		hit = p.locateGoal(near, far)
	}
	if hit.score == 0 {
		t.candidate = sight{}
		return hit
	}
	t.misses = 0
	if c := t.candidate; c.score > 0 && abs(c.x-hit.x) <= 4 && abs(c.y-hit.y) <= 5 && c.near == hit.near {
		t.anchor = hit
		if !hit.tracked && !c.tracked && hit.score >= .79 {
			t.model = trainGoal(p, hit)
			t.bridges = 0
		}
	}
	t.candidate = hit
	return hit
}

type navigator struct {
	precise                                      bool
	halfTurnMS                                   int
	track                                        goalTrack
	uncertain                                    int
	car                                          bool
	scans, steps, turns, stuck, misses, unstable int
	previous, beforeStep                         sight
	searchStart                                  time.Time
	turnFrame                                    *plane
	frozen                                       int
	nearY                                        int
}

func (n *navigator) checkTurn(scene *plane) string {
	if n.turnFrame == nil {
		return ""
	}
	if scene.changed(n.turnFrame) {
		n.frozen = 0
	} else {
		n.frozen++
	}
	n.turnFrame = nil
	if n.frozen >= 2 {
		return "Камера не реагирует · поиск остановлен"
	}
	return ""
}

type motion struct {
	key        uint16
	ms         int
	stage, err string
}

const (
	forward   = 1
	buy       = 1 << 6
	interact  = 1 << 7
	leftTurn  = 1 << 8
	rightTurn = 1 << 9
)

// Sweep in one direction, stopping for a frame at each heading. Budget
// actual key-down commands, not the time spent in capture and OCR.
func (n *navigator) sweep(name string) motion {
	n.previous = sight{}
	n.track = goalTrack{}
	n.unstable, n.uncertain = 0, 0
	step := min(100, max(50, n.halfTurnMS/12))
	// Allow extra travel for key ramp-up and slower cameras.
	budget := max(3600, 2*n.halfTurnMS+2*step)
	if n.scans*step >= budget {
		return motion{err: "Круговой поиск завершён · не вижу " + name}
	}
	n.scans++
	return motion{key: rightTurn, ms: step, stage: "Круговой поиск · ищу " + name}
}

func (n *navigator) decide(hit sight) motion { return n.plan(hit, time.Now()) }
func (n *navigator) plan(hit sight, now time.Time) motion {
	name, where := "ящик", "к ящику"
	if n.car {
		name, where = "машину", "к машине"
	}
	if n.precise && (hit.tracked || hit.ambiguous || hit.recovering) {
		n.previous = sight{}
		n.uncertain++
		if n.uncertain >= 3 {
			return n.sweep(name)
		}
		return motion{stage: "Уточняю положение цели"}
	}
	if hit.ambiguous || hit.recovering {
		n.previous = sight{}
		n.uncertain++
		if n.uncertain <= 6 {
			return motion{stage: "Уточняю положение цели"}
		}
		return motion{err: "Цель неотличима от соседних · выберите другую деталь"}
	}
	n.uncertain = 0
	if hit.score == 0 {
		n.previous = sight{}
		n.misses++
		if n.precise {
			return n.sweep(name)
		}
		if n.searchStart.IsZero() {
			n.searchStart = now
		}
		if n.scans >= maxScans || now.Sub(n.searchStart) >= 8*time.Second {
			return motion{err: "Не вижу " + name + " · поиск остановлен"}
		}
		if n.misses == 1 {
			return motion{stage: "Ищу " + name}
		}
		n.scans++
		return motion{key: rightTurn, ms: 115, stage: "Ищу " + name}
	}
	prev := n.previous
	n.previous = hit
	if prev.score == 0 || abs(prev.x-hit.x) > 4 || abs(prev.y-hit.y) > 5 || prev.near != hit.near || prev.prompt != hit.prompt {
		n.unstable++
		if n.precise && n.unstable > 4 {
			return n.sweep(name)
		}
		if n.unstable > 16 {
			return motion{err: "Цель нестабильна · обновите образец"}
		}
		return motion{stage: "Проверяю цель"}
	}
	n.unstable, n.misses = 0, 0
	n.searchStart = time.Time{}
	dx := hit.x - planeW/2
	tolerance := 12
	if n.precise && !hit.near {
		tolerance = 5
	}
	if !hit.prompt && abs(dx) > tolerance {
		n.track = goalTrack{}
		n.turns++
		if n.turns > 10 {
			return motion{err: "Не удаётся повернуться к цели"}
		}
		n.previous = sight{}
		key := uint16(rightTurn)
		if dx < 0 {
			key = leftTurn
		}
		return motion{key: key, ms: min(90, 12+abs(dx)/2), stage: "Поворачиваю " + where}
	}
	if hit.near {
		if !n.car {
			return motion{key: buy, stage: "Закупка · E"}
		}
		return motion{key: interact, ms: 120, stage: "Взаимодействие · F"}
	}
	// Only compare confirmed observations separated by a W pulse.
	if p := n.beforeStep; p.score != 0 {
		closer := hit.closeSample && !p.closeSample || hit.closeSample == p.closeSample && hit.scale > p.scale
		if n.nearY > 0 && abs(hit.y-n.nearY)+2 <= abs(p.y-n.nearY) {
			closer = true
		}
		if closer {
			n.stuck = 0
		} else {
			n.stuck++
		}
	}
	if n.stuck >= 4 || n.steps >= 50 {
		return motion{err: "Нет продвижения · проверьте путь"}
	}
	n.steps++
	n.beforeStep = hit
	n.previous = sight{}
	ms := 230
	if hit.closeSample || hit.tracked {
		ms = 110
	}
	return motion{key: forward, ms: ms, stage: "Иду " + where}
}
