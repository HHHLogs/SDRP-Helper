package main

import (
	"encoding/json"
	"os"
)

// Only confirmed compartments survive a restart. No window handles,
// coordinates, or in-flight click state are restored.
type compartments [6]bool
type cargoProgress struct {
	path string
	full compartments
}

func loadProgress(path string) cargoProgress {
	p := cargoProgress{path: path}
	data, err := os.ReadFile(path)
	var flags []bool
	if err == nil && json.Unmarshal(data, &flags) == nil && len(flags) == len(p.full) {
		copy(p.full[:], flags)
	}
	return p
}

func (p *cargoProgress) save(full compartments) error {
	if full == p.full {
		return nil
	}
	data, _ := json.Marshal(full)
	if err := writeSettings(p.path, string(data)); err != nil {
		return err
	}
	p.full = full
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
