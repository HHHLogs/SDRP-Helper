package main

import (
	"image"
	"math"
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
	x, y, scale int
	score       float64
	near        bool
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
	var best, alt sight
	if !goalValid(m) {
		return best
	}
	scales := []int{100, 115, 135, 160, 190, 225}
	if close {
		scales = []int{100, 85, 70, 55, 115}
	}
	for _, scale := range scales {
		s := makeStencil(m, scale)
		border := (7*scale + 99) / 100
		for y := max(border, 12); y < planeH-max(border, 10); y++ {
			for x := border; x < planeW-border; x++ {
				score := s.scoreAt(p, y*planeW+x)
				if score < .71 {
					continue
				}
				candidate := sight{x, y, scale, score, close && scale >= 100 && score >= .84 && abs(y-m.Y) <= 12}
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
		return sight{}
	}
	return best
}

type navigator struct {
	car                        bool
	scans, steps, turns, stuck int
	previous                   sight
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

func (n *navigator) decide(hit sight) motion {
	name, where := "ящик", "к ящику"
	if n.car {
		name, where = "машину", "к машине"
	}
	if hit.score == 0 {
		n.previous = sight{}
		n.scans++
		if n.scans > 108 {
			return motion{err: "Не вижу " + name + " · поиск остановлен"}
		}
		return motion{key: rightTurn, ms: 120, stage: "Ищу " + name}
	}
	prev := n.previous
	n.previous = hit
	dx := hit.x - planeW/2
	if prev.score == 0 || abs(prev.x-hit.x) > 4 || abs(prev.y-hit.y) > 5 || prev.near != hit.near {
		return motion{stage: "Проверяю цель"}
	}
	if abs(dx) > 12 {
		n.turns++
		if n.turns > 24 {
			return motion{err: "Не удаётся повернуться к цели"}
		}
		n.previous = sight{}
		key := uint16(rightTurn)
		if dx < 0 {
			key = leftTurn
		}
		return motion{key: key, ms: min(130, 14+abs(dx)), stage: "Поворачиваю " + where}
	}
	if hit.near {
		if !n.car {
			return motion{key: buy, stage: "Закупка · E"}
		}
		return motion{key: interact, ms: 120, stage: "Взаимодействие · F"}
	}
	if prev.scale == hit.scale && abs(prev.y-hit.y) < 2 {
		n.stuck++
	} else {
		n.stuck = 0
	}
	if n.stuck >= 5 || n.steps >= 50 {
		return motion{err: "Нет продвижения · проверьте путь"}
	}
	n.steps++
	return motion{key: forward, ms: 240, stage: "Иду " + where}
}
