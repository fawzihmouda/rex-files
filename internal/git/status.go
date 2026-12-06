// Package git reads a repository's working tree status the way VS Code's git
// decorations show it.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Status is the decoration letter for a file or folder.
type Status byte

// Statuses, in the letters VS Code shows. Clean and Ignored show no letter.
const (
	Clean     Status = 0
	Untracked Status = 'U'
	Added     Status = 'A'
	Renamed   Status = 'R'
	Modified  Status = 'M'
	Deleted   Status = 'D'
	Conflict  Status = '!'
	Ignored   Status = 'I'
)

// rank orders statuses for folders, which show their strongest child.
func (s Status) rank() int {
	switch s {
	case Untracked:
		return 1
	case Added:
		return 2
	case Renamed:
		return 3
	case Modified:
		return 4
	case Deleted:
		return 5
	case Conflict:
		return 6
	default:
		return 0
	}
}

// Statuses holds a repository's status. The zero value is a folder outside
// any repository.
type Statuses struct {
	Root   string
	Branch string

	files          map[string]Status
	folders        map[string]Status
	untrackedDirs  []string
	ignoredDirs    []string
	ignoredEntries map[string]bool
}

// Load runs git status for the repository that holds dir. It returns the zero
// Statuses, and no error, when dir isn't in a repository.
func Load(ctx context.Context, dir string) (Statuses, error) {
	top, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return Statuses{}, nil
		}
		return Statuses{}, fmt.Errorf("find repository: %w", err)
	}
	root := strings.TrimSpace(string(top))
	out, err := exec.CommandContext(ctx, "git", "-C", root, "--no-optional-locks",
		"status", "--porcelain=v2", "-z", "--branch", "--ignored").Output()
	if err != nil {
		return Statuses{}, fmt.Errorf("git status: %w", err)
	}
	return Parse(root, out), nil
}

// Parse reads `git status --porcelain=v2 -z --branch --ignored` output for the
// repository at root.
func Parse(root string, out []byte) Statuses {
	s := Statuses{
		Root:           root,
		files:          map[string]Status{},
		folders:        map[string]Status{},
		ignoredEntries: map[string]bool{},
	}
	fields := bytes.Split(out, []byte{0})
	for i := 0; i < len(fields); i++ {
		line := string(fields[i])
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			s.Branch = strings.TrimPrefix(line, "# branch.head ")
		case strings.HasPrefix(line, "1 "):
			s.add(field(line, 8), changeStatus(line[2:4]))
		case strings.HasPrefix(line, "2 "):
			s.add(field(line, 9), Renamed)
			i++ // The next field is the original path.
		case strings.HasPrefix(line, "u "):
			s.add(field(line, 10), Conflict)
		case strings.HasPrefix(line, "? "):
			path := line[2:]
			if dir, ok := strings.CutSuffix(path, "/"); ok {
				s.untrackedDirs = append(s.untrackedDirs, s.abs(dir))
				s.bubble(s.abs(dir), Untracked)
				s.folders[s.abs(dir)] = Untracked
			} else {
				s.add(path, Untracked)
			}
		case strings.HasPrefix(line, "! "):
			path := line[2:]
			if dir, ok := strings.CutSuffix(path, "/"); ok {
				s.ignoredDirs = append(s.ignoredDirs, s.abs(dir))
			} else {
				s.ignoredEntries[s.abs(path)] = true
			}
		}
	}
	return s
}

// Of returns the status to show for path, a file or folder.
func (s Statuses) Of(path string) Status {
	if s.Root == "" {
		return Clean
	}
	if st, ok := s.files[path]; ok {
		return st
	}
	if st, ok := s.folders[path]; ok {
		return st
	}
	if s.ignoredEntries[path] || under(path, s.ignoredDirs) {
		return Ignored
	}
	if under(path, s.untrackedDirs) {
		return Untracked
	}
	return Clean
}

// HasChanges reports whether the folder at path holds changed files.
func (s Statuses) HasChanges(path string) bool {
	_, ok := s.folders[path]
	return ok
}

func (s Statuses) add(rel string, st Status) {
	path := s.abs(rel)
	s.files[path] = st
	s.bubble(path, st)
}

func (s Statuses) bubble(path string, st Status) {
	for dir := filepath.Dir(path); dir != s.Root && len(dir) > len(s.Root); dir = filepath.Dir(dir) {
		if s.folders[dir].rank() < st.rank() {
			s.folders[dir] = st
		}
	}
}

func (s Statuses) abs(rel string) string {
	return filepath.Join(s.Root, filepath.FromSlash(rel))
}

// changeStatus maps a porcelain XY code to a letter. The working tree side
// wins, as in VS Code.
func changeStatus(xy string) Status {
	for _, c := range []byte{xy[1], xy[0]} {
		switch c {
		case 'M', 'T':
			return Modified
		case 'A', 'C':
			return Added
		case 'D':
			return Deleted
		case 'R':
			return Renamed
		}
	}
	return Modified
}

// field returns the path in a porcelain line, which starts at field n and may
// hold spaces.
func field(line string, n int) string {
	parts := strings.SplitN(line, " ", n+1)
	if len(parts) <= n {
		return ""
	}
	return parts[n]
}

func under(path string, dirs []string) bool {
	for _, d := range dirs {
		if path == d || strings.HasPrefix(path, d+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
