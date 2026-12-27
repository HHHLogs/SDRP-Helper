package main

import (
	"encoding/json"
	"os"
)

// Only confirmed compartments survive a restart. No window handles,
// coordinates, or in-flight click state are restored.
type compartments [6]bool
type cargoProgress struct {
	path   string
	full   compartments
	resume int
}

func loadProgress(path string) cargoProgress {
	p := cargoProgress{path: path}
	data, err := os.ReadFile(path)
	var flags []bool
	if err == nil && json.Unmarshal(data, &flags) == nil && len(flags) == len(p.full) {
		copy(p.full[:], flags)
	}
	if err == nil && len(data) > 0 && data[0] == '{' {
		var saved struct {
			Full   []bool
			Resume int
		}
		if json.Unmarshal(data, &saved) == nil && len(saved.Full) == 6 {
			copy(p.full[:], saved.Full)
			if saved.Resume > 0 && saved.Resume <= 6 && !p.full[saved.Resume-1] {
				p.resume = saved.Resume
			}
		}
	}
	return p
}

func (p *cargoProgress) save(full compartments) error {
	return p.store(full, 0)
}
func (p *cargoProgress) store(full compartments, resume int) error {
	if full == p.full && resume == p.resume {
		return nil
	}
	data, _ := json.Marshal(struct {
		Full   compartments
		Resume int
	}{full, resume})
	if err := writeSettings(p.path, string(data)); err != nil {
		return err
	}
	p.full, p.resume = full, resume
	return nil
}

func (full compartments) next(current int) int {
	for offset := 1; offset <= len(full); offset++ {
		index := (current - 1 + offset) % len(full)
		if !full[index] {
			return index + 1
		}
	}
	return 0
}
