package settings_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fawzihmouda/rex-files/internal/settings"
)

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := settings.LoadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme != "auto" || !cfg.GitStatus || cfg.HideDotfiles || !slices.Contains(cfg.Exclude, ".git") {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestLoadConfigKeepsUnsetDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"theme": "light"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme != "light" || !cfg.GitStatus || !slices.Contains(cfg.Exclude, ".git") {
		t.Errorf("config = %+v", cfg)
	}
}

func TestLoadConfigRejectsBadTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"theme": "blue"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.LoadConfig(path); err == nil {
		t.Error("LoadConfig accepted theme blue")
	}
}

func TestProjectRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if got, ok := settings.LoadProject(dir, "/repo"); ok || got.Expanded != nil {
		t.Fatalf("missing project = %+v, %v", got, ok)
	}
	want := settings.Project{Expanded: []string{"a", "a/b"}, HideDotfiles: true}
	if err := settings.SaveProject(dir, "/repo", want); err != nil {
		t.Fatal(err)
	}
	got, ok := settings.LoadProject(dir, "/repo")
	if !ok || !slices.Equal(got.Expanded, want.Expanded) || !got.HideDotfiles {
		t.Errorf("round trip = %+v, %v", got, ok)
	}
	if _, ok := settings.LoadProject(dir, "/other"); ok {
		t.Error("other project found")
	}
}

func TestSaveWidth(t *testing.T) {
	dir := t.TempDir()
	if err := settings.SaveWidth(dir, 0.25); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "width"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "0.2500\n" {
		t.Errorf("width file = %q", data)
	}
}
