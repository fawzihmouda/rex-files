// Package settings reads the user's config file and remembers each
// project's tree between runs.
package settings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Config is the user's settings file, ~/.config/rex-files/config.json.
type Config struct {
	// Theme is "auto", "dark" or "light". Auto follows the terminal.
	Theme string `json:"theme"`
	// Exclude lists names never shown, like VS Code's files.exclude.
	Exclude []string `json:"exclude"`
	// HideDotfiles hides names starting with a dot in new projects.
	HideDotfiles bool `json:"hideDotfiles"`
	// GitStatus colours files by their git status.
	GitStatus bool `json:"gitStatus"`
}

// DefaultConfig returns the settings used when the file doesn't set them.
func DefaultConfig() Config {
	return Config{
		Theme:     "auto",
		Exclude:   []string{".git", ".svn", ".hg", ".DS_Store", "Thumbs.db", "CVS"},
		GitStatus: true,
	}
}

// ConfigPath returns where the config file lives.
func ConfigPath() string {
	return filepath.Join(xdgDir("XDG_CONFIG_HOME", ".config"), "rex-files", "config.json")
}

// LoadConfig reads the config file at path. A missing file gives the
// defaults.
func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), fmt.Errorf("read %s: %w", path, err)
	}
	if !slices.Contains([]string{"auto", "dark", "light"}, cfg.Theme) {
		return DefaultConfig(), fmt.Errorf("read %s: theme must be auto, dark or light, not %q", path, cfg.Theme)
	}
	return cfg, nil
}

// Project is what the tree remembers about one project folder.
type Project struct {
	Expanded     []string `json:"expanded"`
	HideDotfiles bool     `json:"hideDotfiles,omitempty"`
}

// StateDir returns where project state lives.
func StateDir() string {
	return filepath.Join(xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state")), "rex-files")
}

// LoadProject returns the saved state for root, and false when there is none.
func LoadProject(dir, root string) (Project, bool) {
	var p Project
	data, err := os.ReadFile(projectFile(dir, root))
	if err != nil {
		return p, false
	}
	_ = json.Unmarshal(data, &p)
	return p, true
}

// SaveProject stores the state for root.
func SaveProject(dir, root string, p Project) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return writeFile(projectFile(dir, root), data)
}

// SaveWidth stores the tree's share of the window's width. Rex's toggle
// action reads it to open the tree at that width.
func SaveWidth(dir string, share float64) error {
	return writeFile(filepath.Join(dir, "width"), fmt.Appendf(nil, "%.4f\n", share))
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func projectFile(dir, root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(dir, "projects", hex.EncodeToString(sum[:8])+".json")
}

func xdgDir(env, fallback string) string {
	if dir := os.Getenv(env); filepath.IsAbs(dir) {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, fallback)
}
