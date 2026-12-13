package placement

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/ironpark/ggui/internal/robustio"
)

func read(path string) (map[string]Record, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all map[string]Record
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return all, nil
}

// Load looks up one remembered window. A missing file has no records.
func Load(path, name string) (Record, bool, error) {
	all, err := read(path)
	p, ok := all[name]
	return p, ok, err
}

// Save atomically replaces the file, preserving other windows when readable.
// A corrupt file is repaired on save, but its read error is still reported.
func Save(path, name string, p Record) error {
	all, readErr := read(path)
	if all == nil {
		all = make(map[string]Record)
	}
	all[name] = p
	data, err := json.MarshalIndent(all, "", "\t")
	if err == nil {
		err = robustio.ReplaceFile(path, data, 0o600)
	}
	return errors.Join(readErr, err)
}
