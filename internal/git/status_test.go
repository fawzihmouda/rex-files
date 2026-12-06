package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fawzihmouda/rex-files/internal/git"
)

func TestParse(t *testing.T) {
	out := strings.Join([]string{
		"# branch.oid 1234567890abcdef",
		"# branch.head main",
		"1 .M N... 100644 100644 100644 abc abc iam.tf",
		"1 M. N... 100644 100644 100644 abc abc staged.tf",
		"1 AM N... 000000 100644 100644 000 abc added-then-edited.tf",
		"1 A. N... 000000 100644 100644 000 abc added.tf",
		"1 .D N... 100644 100644 000000 abc abc gone.tf",
		"2 R. N... 100644 100644 100644 abc abc R100 new name.tf",
		"old name.tf",
		"u UU N... 100644 100644 100644 100644 a b c both.tf",
		"? tests/",
		"? docs/notes.md",
		"! .terraform/",
		"! .terraform.lock.hcl",
		"",
	}, "\x00")

	s := git.Parse("/repo", []byte(out))
	if s.Branch != "main" {
		t.Errorf("Branch = %q, want main", s.Branch)
	}

	tests := []struct {
		give string
		want git.Status
	}{
		{"iam.tf", git.Modified},
		{"staged.tf", git.Modified},
		{"added-then-edited.tf", git.Modified},
		{"added.tf", git.Added},
		{"gone.tf", git.Deleted},
		{"new name.tf", git.Renamed},
		{"old name.tf", git.Clean},
		{"both.tf", git.Conflict},
		{"tests", git.Untracked},
		{"tests/cluster.tftest.hcl", git.Untracked},
		{"docs/notes.md", git.Untracked},
		{".terraform", git.Ignored},
		{".terraform/providers/x", git.Ignored},
		{".terraform.lock.hcl", git.Ignored},
		{"main.tf", git.Clean},
		{"docs", git.Untracked},
	}
	for _, tt := range tests {
		t.Run(tt.give, func(t *testing.T) {
			if got := s.Of(filepath.Join("/repo", tt.give)); got != tt.want {
				t.Errorf("Of(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestFolderTakesStrongestChild(t *testing.T) {
	out := "1 .M N... 1 1 1 a a mod/x.tf\x00? mod/tests/\x00u UU N... 1 1 1 1 a b c conf/a/b.tf\x00"
	s := git.Parse("/repo", []byte(out))

	tests := []struct {
		give string
		want git.Status
	}{
		{"mod", git.Modified},
		{"mod/tests", git.Untracked},
		{"conf", git.Conflict},
		{"conf/a", git.Conflict},
	}
	for _, tt := range tests {
		t.Run(tt.give, func(t *testing.T) {
			if got := s.Of(filepath.Join("/repo", tt.give)); got != tt.want {
				t.Errorf("Of(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
	if !s.HasChanges("/repo/mod") || s.HasChanges("/repo/mod/x.tf") {
		t.Error("HasChanges should be true only for folders with changes inside")
	}
}

func TestLoad(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run(t, dir, "init", "-q", "-b", "trunk")
	writeFile(t, dir, ".gitignore", "build/\n")
	writeFile(t, dir, "a.txt", "one")
	run(t, dir, "add", ".")
	run(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "init")
	writeFile(t, dir, "a.txt", "two")
	writeFile(t, dir, "new/b.txt", "")
	writeFile(t, dir, "build/out", "")

	s, err := git.Load(t.Context(), filepath.Join(dir, "new"))
	if err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.EvalSymlinks(dir)
	if s.Root != root || s.Branch != "trunk" {
		t.Errorf("Root, Branch = %q, %q; want %q, trunk", s.Root, s.Branch, root)
	}
	for give, want := range map[string]git.Status{
		"a.txt":     git.Modified,
		"new/b.txt": git.Untracked,
		"build/out": git.Ignored,
	} {
		if got := s.Of(filepath.Join(root, give)); got != want {
			t.Errorf("Of(%q) = %q, want %q", give, got, want)
		}
	}
}

func TestLoadOutsideRepo(t *testing.T) {
	s, err := git.Load(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if s.Root != "" || s.Of("/anything") != git.Clean {
		t.Errorf("got %+v, want empty status", s)
	}
}

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
