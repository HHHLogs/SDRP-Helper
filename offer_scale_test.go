package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNegotiationOfferScales(t *testing.T) {
	files, _ := filepath.Glob("RobloxPlayerBeta_GTT*")
	for _, name := range append(files, "testdata/offer.png") {
		orig := still(t, name)
		for _, sc := range []int{66, 70, 75, 80, 85, 90, 93, 95, 100, 110, 120, 125, 130, 140, 150} {
			f := canvas()
			for y := 380; y < 870; y++ {
				for x := 480; x < 1400; x++ {
					a, b := 960+(x-960)*100/sc, 540+(y-540)*100/sc
					r, g, c := orig.color(a, b)
					f.paint(x, y, 1, 1, rgb{byte(r), byte(g), byte(c)})
				}
			}
			q := negotiation{limit: 2000}
			q.inspect(f, time.Now())
			l, op, note, _ := q.inspect(f, time.Now())
			if op != "offer" || q.last != 1000 || q.validateOffer(l, op) != "" {
				t.Errorf("%s %d%% %s %s %d", name, sc, note, op, q.last)
			}
			q.limit = 500
			if q.validateOffer(l, op) == "" {
				t.Fatal("over budget")
			}
			q.limit = 2000
			q.last = 1500
			if q.validateOffer(l, op) == "" {
				t.Fatal("stale amount")
			}
		}
	}
}
