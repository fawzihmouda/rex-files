// Package tree models the folders and files shown in the explorer.
package tree

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Options controls which entries the tree lists.
type Options struct {
	// Exclude lists entry names that are never shown, such as ".git".
	Exclude []string
	// HideDotfiles hides entries whose names start with a dot.
	HideDotfiles bool
}

// Row is one visible line of the tree.
type Row struct {
	Path     string
	Name     string
	Depth    int
	Dir      bool
	Expanded bool
}

type entry struct {
	name string
	dir  bool
}

// Tree lists the entries under a root folder and remembers which folders are
// expanded. It reads each folder once and keeps the result until Refresh.
type Tree struct {
	root     string
	opts     Options
	expanded map[string]bool
	cache    map[string][]entry
}

// New returns a tree rooted at root with every folder collapsed.
func New(root string, opts Options) *Tree {
	return &Tree{
		root:     filepath.Clean(root),
		opts:     opts,
		expanded: map[string]bool{},
		cache:    map[string][]entry{},
	}
}

// Root returns the folder the tree lists.
func (t *Tree) Root() string { return t.root }

// SetOptions changes the listing options and rereads every folder.
func (t *Tree) SetOptions(opts Options) {
	t.opts = opts
	t.Refresh()
}

// Options returns the current listing options.
func (t *Tree) Options() Options { return t.opts }

// Rows returns the visible rows in display order.
func (t *Tree) Rows() []Row {
	var rows []Row
	t.appendRows(&rows, t.root, 0)
	return rows
}

func (t *Tree) appendRows(rows *[]Row, dir string, depth int) {
	for _, e := range t.list(dir) {
		path := filepath.Join(dir, e.name)
		open := e.dir && t.expanded[path]
		*rows = append(*rows, Row{Path: path, Name: e.name, Depth: depth, Dir: e.dir, Expanded: open})
		if open {
			t.appendRows(rows, path, depth+1)
		}
	}
}

// Expand opens the folder at path.
func (t *Tree) Expand(path string) { t.expanded[filepath.Clean(path)] = true }

// Collapse closes the folder at path. Folders inside it keep their state.
func (t *Tree) Collapse(path string) { delete(t.expanded, filepath.Clean(path)) }

// Toggle expands a collapsed folder or collapses an expanded one.
func (t *Tree) Toggle(path string) {
	if t.expanded[filepath.Clean(path)] {
		t.Collapse(path)
	} else {
		t.Expand(path)
	}
}

// Reveal expands every folder between the root and path.
func (t *Tree) Reveal(path string) {
	for dir := filepath.Dir(filepath.Clean(path)); within(t.root, dir) && dir != t.root; dir = filepath.Dir(dir) {
		t.expanded[dir] = true
	}
}

// Expanded returns the expanded folders relative to the root, sorted.
func (t *Tree) Expanded() []string {
	out := make([]string, 0, len(t.expanded))
	for path := range t.expanded {
		if rel, err := filepath.Rel(t.root, path); err == nil {
			out = append(out, filepath.ToSlash(rel))
		}
	}
	slices.Sort(out)
	return out
}

// SetExpanded replaces the expanded folders with rels, given relative to the
// root. Paths that are no longer folders are dropped.
func (t *Tree) SetExpanded(rels []string) {
	clear(t.expanded)
	for _, rel := range rels {
		path := filepath.Join(t.root, filepath.FromSlash(rel))
		if fi, err := os.Stat(path); err == nil && fi.IsDir() && within(t.root, path) {
			t.expanded[path] = true
		}
	}
}

// Refresh forgets cached folder listings so the next Rows call rereads them.
func (t *Tree) Refresh() { clear(t.cache) }

func (t *Tree) list(dir string) []entry {
	if entries, ok := t.cache[dir]; ok {
		return entries
	}
	des, _ := os.ReadDir(dir)
	entries := make([]entry, 0, len(des))
	for _, de := range des {
		name := de.Name()
		if slices.Contains(t.opts.Exclude, name) || (t.opts.HideDotfiles && strings.HasPrefix(name, ".")) {
			continue
		}
		entries = append(entries, entry{name: name, dir: isDir(dir, de)})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		return Compare(a.name, b.name)
	})
	t.cache[dir] = entries
	return entries
}

func isDir(dir string, de os.DirEntry) bool {
	if de.IsDir() {
		return true
	}
	if de.Type()&os.ModeSymlink == 0 {
		return false
	}
	fi, err := os.Stat(filepath.Join(dir, de.Name()))
	return err == nil && fi.IsDir()
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
