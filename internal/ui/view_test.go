package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/fawzihmouda/rex-files/internal/editor"
	"github.com/fawzihmouda/rex-files/internal/settings"
	"github.com/fawzihmouda/rex-files/internal/tree"
)

func newTestModel(t *testing.T, files ...string) (*Model, string) {
	t.Helper()
	root := t.TempDir()
	for _, f := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := New(Options{
		Tree:     tree.New(root, tree.Options{}),
		Editor:   &editor.Editor{Dir: t.TempDir()},
		Config:   settings.DefaultConfig(),
		StateDir: t.TempDir(),
	})
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	return m, root
}

func TestActiveIndentGuide(t *testing.T) {
	m, root := newTestModel(t, "dir/a.txt", "dir/b.txt")
	m.expand(filepath.Join(root, "dir"), true)
	m.selected = filepath.Join(root, "dir", "a.txt")

	view := m.View().Content
	if !regexp.MustCompile(`38;2;88;88;88;[0-9;]*m` + _guide).MatchString(view) {
		t.Errorf("active guide not drawn in #585858:\n%q", view)
	}
}
