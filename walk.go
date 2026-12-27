package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Only the movement and interaction controls in this table can enter a recording.
// Button 1 is optional. No raw keyboard events or text are stored.
var walkKeys = [...]uintptr{'W', 'A', 'S', 'D', 32, 16, 'E', 'F', 37, 39, 1}

const clickBit uint16 = 1 << (len(walkKeys) - 1)

type walkStep struct {
	MS     int
	Mask   uint16
	X, Y   int32
	Colors []uint32 `json:",omitempty"`
}
type walkTape struct {
	View          []byte `json:",omitempty"`
	Name          string
	Width, Height int32
	EndMS         int
	Steps         []walkStep
}
type walkOptions struct {
	Follow                   bool
	BoxWalk, CarWalk, TurnMS int
	Inspect                  string
	Confirm                  bool
	Pause                    int
	BoxHold, CarHold         int
	Camera                   bool
	AutoLoad                 bool
	Delay                    int
	Mode, Name               string
	Limit, Repeat            int
	Clicks                   bool
}
type walkSummary struct {
	Name            string
	Duration, Steps int
	Clicks, Camera  bool
}
type walkStatus struct {
	Frames, Matches, LastMatch               int
	Target                                   string
	Draft                                    string
	Loading, Saved                           bool
	Running, Success                         bool
	Stage, Error                             string
	Seconds, Percent, Count, Cycles, Presses int
	Routes                                   []walkSummary
}

func (t walkTape) duration() int {
	if len(t.Steps) == 0 {
		return 0
	}
	return max(t.EndMS, t.Steps[len(t.Steps)-1].MS)
}
func (t walkTape) valid() bool {
	if len(t.View) != 0 && len(t.View) != viewW*viewH {
		return false
	}
	if strings.TrimSpace(t.Name) == "" || len([]rune(t.Name)) > 32 || t.Width < 1 || t.Height < 1 || len(t.Steps) < 2 || len(t.Steps) > 6000 || t.duration() > 3600000 || t.duration() < 100 || t.Steps[len(t.Steps)-1].Mask != 0 {
		return false
	}
	last := -1
	var prev, used uint16
	for _, s := range t.Steps {
		if s.MS <= last || s.Mask >= clickBit*2 || s.Mask == prev {
			return false
		}
		if s.Mask&^prev&clickBit != 0 {
			if len(s.Colors) != 9 || s.X < 8 || s.Y < 8 || s.X >= t.Width-8 || s.Y >= t.Height-8 {
				return false
			}
		} else if len(s.Colors) != 0 {
			return false
		}
		last, prev = s.MS, s.Mask
		used |= s.Mask
	}
	return used&15 != 0
}
func (t walkTape) summary() walkSummary {
	a := walkSummary{t.Name, t.duration(), len(t.Steps), false, len(t.View) > 0}
	for _, s := range t.Steps {
		a.Clicks = a.Clicks || s.Mask&clickBit != 0
	}
	return a
}
func (t *walkTape) appendChange(s walkStep) {
	n := len(t.Steps)
	if n == 0 && s.Mask == 0 {
		return
	}
	if n > 0 {
		last := t.Steps[n-1]
		if last.Mask == s.Mask {
			return
		}
		s.MS = max(s.MS, last.MS+1)
	}
	t.Steps = append(t.Steps, s)
}
func loadWalk(path string) ([]walkTape, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	var tapes []walkTape
	if err != nil || len(data) > 262144 || json.Unmarshal(data, &tapes) != nil || len(tapes) > 20 {
		return nil, errors.New("Ошибка библиотеки маршрутов")
	}
	seen := map[string]bool{}
	for _, t := range tapes {
		if !t.valid() || seen[t.Name] {
			return nil, errors.New("Повреждён маршрут")
		}
		seen[t.Name] = true
	}
	return tapes, nil
}
func saveWalk(path string, tapes []walkTape) error {
	b, err := json.Marshal(tapes)
	if err != nil {
		return err
	}
	return writeSettings(path, string(b))
}
func sameButton(a, b []uint32) bool {
	if len(a) != 9 || len(b) != 9 {
		return false
	}
	matches := 0
	for i, v := range a {
		delta := 0
		for shift := 0; shift < 24; shift += 8 {
			delta += abs(int(byte(v>>shift)) - int(byte(b[i]>>shift)))
		}
		if delta <= 105 {
			matches++
		}
	}
	return matches >= 6
}

type walkReplay struct{ index, cycles, base int }

func (p *walkReplay) advance(t walkTape, ms, repeats int, send func(walkStep) string) (bool, string) {
	for p.index < len(t.Steps) && t.Steps[p.index].MS <= ms-p.base {
		step := t.Steps[p.index]
		if ms-p.base-step.MS > 250 {
			return false, "Сбой тайминга маршрута"
		}
		if reason := send(step); reason != "" {
			return false, reason
		}
		p.index++
	}
	if p.index < len(t.Steps) || ms-p.base < t.duration() {
		return false, ""
	}
	p.cycles++
	p.index = 0
	p.base = ms
	return p.cycles >= repeats, ""
}
