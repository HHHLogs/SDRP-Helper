package main

import "math"

const viewW, viewH = 128, 72

// Average small patches. Score scenery around the avatar, avoiding HUD edges.
func (f frame) cameraView() []byte {
	a := make([]byte, viewW*viewH)
	for y := 0; y < viewH; y++ {
		for x := 0; x < viewW; x++ {
			sum := 0
			for j := 1; j <= 5; j += 2 {
				for i := 1; i <= 5; i += 2 {
					r, g, b := f.color((6*x+i)*f.w/(6*viewW), (6*y+j)*f.h/(6*viewH))
					sum += r + 2*g + b
				}
			}
			a[y*viewW+x] = byte(sum / 36)
		}
	}
	return a
}

// Normalized correlation compensates for a global change in light.
func cameraOffset(ref, cur []byte) (int, int, bool) {
	if len(ref) != viewW*viewH || len(cur) != len(ref) {
		return 0, 0, false
	}
	best, second := 0., 0.
	bx, by := 0, 0
	const sx, sy = 36, 16
	var scores [sy*2 + 1][sx*2 + 1]float64
	for dy := -sy; dy <= sy; dy++ {
		for dx := -sx; dx <= sx; dx++ {
			var n, a, b, aa, bb, ab int64
			for y := 12; y < 60; y += 2 {
				for x := 10; x < 118; x += 2 {
					u, v := x+dx, y+dy
					if u < 9 || u >= 119 || v < 9 || v >= 63 || x > 51 && x < 77 && y > 22 || u > 51 && u < 77 && v > 22 {
						continue
					}
					r, s := int64(ref[y*viewW+x]), int64(cur[v*viewW+u])
					n++
					a += r
					b += s
					aa += r * r
					bb += s * s
					ab += r * s
				}
			}
			va, vb := n*aa-a*a, n*bb-b*b
			if n < 360 || va < 100*n*n || vb < 100*n*n {
				continue
			}
			score := float64(n*ab-a*b) / math.Sqrt(float64(va)*float64(vb))
			scores[dy+sy][dx+sx] = score
			if score > best {
				best, bx, by = score, dx, dy
			}
		}
	}
	for y, row := range scores {
		for x, s := range row {
			if abs(x-sx-bx) > 2 || abs(y-sy-by) > 2 {
				second = max(s, second)
			}
		}
	}
	return bx, by, best >= .78 && best-second > .035
}
