package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mojomast/tectonic/internal/models"
)

// DefaultPath returns the path to the house JSON file.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".tectonic", "house.json")
}

// EnsureDir creates the parent directory if needed.
func EnsureDir(path string) error {
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0755)
}

// Save writes the house to disk.
func Save(path string, house *models.House) error {
	if err := EnsureDir(path); err != nil {
		return err
	}
	data, err := json.MarshalIndent(house, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load reads the house from disk.
func Load(path string) (*models.House, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no house profile found at %s (run 'tectonic init')", path)
	}
	var house models.House
	if err := json.Unmarshal(data, &house); err != nil {
		return nil, err
	}
	return &house, nil
}
