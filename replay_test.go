//go:build replay

package main

import (
	"strconv"

	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReplay(t *testing.T) {
	for _, name := range []string{"cargo", "border"} {
		files, _ := filepath.Glob(filepath.Join(os.Getenv("SD_RECORDINGS"), name, "*.jpg"))
		want := map[string]int{"cargo": 44, "border": 18}[name]
		if len(files) != want {
			t.Fatal(name, len(files))
		}
		var g grid
		var q negotiation
		q.limit = 2000
		for i, path := range files {
			f := still(t, path)
			l, state := locate(f, name)
			n := i + 1
			if name == "border" {
				_, op, note, stop := q.inspect(f, time.Unix(0, int64(i)*200000000))
				if n <= 13 && stop || n >= 14 && (!stop || note != "APPROVED" || op != "") {
					t.Errorf("approval frame %d: %s %s %v", n, op, note, stop)
				}
				if n <= 13 {
					value, ok := l.amount()
					if !ok || value != 1000 {
						t.Error(n, state, value)
					}
				} else if n >= 16 && state != "" {
					t.Error(n, "buttons still visible")
				}
				continue
			}
			if n <= 14 {
				if state != "Выбран отсек 1" {
					t.Error(n, state)
				}
				if i == 0 {
					g, _ = f.findGrid(l.s)
				}
				v := f.readGrid(g)
				switch {
				case n >= 3 && n <= 5:
					if v.selected != 1 || !v.box.In(image.Rect(720, 570, 777, 630)) {
						t.Error(n, v)
					}
				case n >= 6 && n <= 9:
					if v.red < 9 {
						t.Error(n, v)
					}
				case n >= 10:
					if v.cells[0] != packed || v.selected != 2 || v.box.X == 0 {
						t.Error(n, v)
					}
				}
			} else {
				if state != "Выбран отсек 6" {
					t.Error(n, state)
				}
				if n == 22 {
					g, _ = f.smallGrid(l.s, 1)
				}
				if n >= 22 {
					v := f.readPanel(g, 1)
					if n == 22 || n == 30 || n == 41 {
						t.Log("wheel sample", strconv.Itoa(n), "progress pixels", v.red, "state", v.cells[0])
					}
					if n == 22 && (!v.backpack || v.box.X == 0) {
						t.Error(n, v)
					}
					if n >= 30 && n <= 38 && v.red < 9 {
						t.Error(n, v)
					}
					if n >= 41 && v.cells[0] != packed {
						t.Error(n, v)
					}
				}
			}
		}
	}
}
