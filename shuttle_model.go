package main

import "math"

// One logistic neuron on a normalized 25x25 patch. The centre is already
// matched by the two reference templates. Surrounding pixels distinguish
// repeated textures. Train only on stable reference hits, never predictions.
type contextVector [625]float64
type goalModel struct {
	weights contextVector
	bias    float64
	patch   mark
	origin  sight
}

func contextAt(p *plane, x, y int, zoom float64) (contextVector, bool) {
	var v contextVector
	var sum, norm float64
	for i := range v {
		dx, dy := i%25-12, i/25-12
		a, b := x+int(math.Round(float64(dx)*zoom)), y+int(math.Round(float64(dy)*zoom))
		if a < 0 || a >= planeW || b < 0 || b >= planeH {
			return v, false
		}
		v[i] = float64(p[b*planeW+a])
		sum += v[i]
	}
	for i := range v {
		v[i] -= sum / 625
		norm += v[i] * v[i]
	}
	if norm < 625*8*8 {
		return v, false
	}
	norm = math.Sqrt(norm)
	for i := range v {
		v[i] /= norm
	}
	return v, true
}
func (m *goalModel) predict(x *contextVector) float64 {
	z := m.bias
	for i, w := range m.weights {
		z += w * x[i]
	}
	return 1 / (1 + math.Exp(-z))
}
func trainGoal(p *plane, h sight) *goalModel {
	x, ok := contextAt(p, h.x, h.y, 1)
	if !ok {
		return nil
	}
	m := &goalModel{origin: h, patch: mark{X: h.x, Y: h.y, W: 15, H: 15}}
	for j := -7; j <= 7; j++ {
		offset := (h.y+j)*planeW + h.x - 7
		m.patch.Pix = append(m.patch.Pix, p[offset:offset+15]...)
	}
	negatives := []contextVector{{}}
	for _, dy := range []int{-18, 0, 18} {
		for _, dx := range []int{-18, 0, 18} {
			if dx == 0 && dy == 0 {
				continue
			}
			if other, valid := contextAt(p, h.x+dx, h.y+dy, 1); valid {
				negatives = append(negatives, other)
			}
		}
	}
	update := func(v *contextVector, label float64) {
		delta := .8 * (label - m.predict(v))
		m.bias += delta
		for i := range m.weights {
			m.weights[i] += delta * v[i]
		}
	}
	for i := 0; i < 32; i++ {
		update(&negatives[i%len(negatives)], 0)
		update(&x, 1)
	}
	return m
}

// Bridge small changes of view between the two saved scales. Never infer
// proximity from the adaptive patch: only the user's near sample allows E/F.
func (m *goalModel) recover(p *plane, a sight) sight {
	if m == nil {
		return sight{}
	}
	var hit sight
	best, second := 0., 0.
	for _, scale := range []int{100, 108, 115, 125, 135, 145, 160, 175, 190, 210} {
		s := makeStencil(m.patch, scale)
		r := (7*scale + 99) / 100
		for y := max(r, a.y-18); y <= min(planeH-1-r, a.y+18); y++ {
			for x := max(r, a.x-18); x <= min(planeW-1-r, a.x+18); x++ {
				score := s.scoreAt(p, y*planeW+x)
				if score < .74 {
					continue
				}
				v, ok := contextAt(p, x, y, float64(scale)/100)
				if !ok {
					continue
				}
				confidence := m.predict(&v)
				if confidence < .8 || score < .78 && confidence < .90 {
					continue
				}
				quality := (score + confidence) / 2
				separate := abs(hit.x-x) > 6 || abs(hit.y-y) > 6
				if quality > best {
					if separate {
						second = best
					}
					best = quality
					hit = sight{x: x, y: y, scale: scale * m.origin.scale / 100, score: score, closeSample: m.origin.closeSample, tracked: true}
				} else if separate {
					second = max(second, quality)
				}
			}
		}
	}
	if best-second < .045 {
		return sight{}
	}
	return hit
}
