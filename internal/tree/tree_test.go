package tree_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fawzihmouda/rex-files/internal/tree"
)

func TestLess(t *testing.T) {
	tests := []struct {
		give []string
		want []string
	}{
		{
			give: []string{"b.tf", "A.tf", "a.tf"},
			want: []string{"a.tf", "A.tf", "b.tf"},
		},
		{
			give: []string{"file10", "file2", "file1"},
			want: []string{"file1", "file2", "file10"},
		},
		{
			give: []string{"main.tf", "README.md", "pubsub.tf", ".terraform.lock.hcl", ".terraform-docs.yml"},
			want: []string{".terraform-docs.yml", ".terraform.lock.hcl", "main.tf", "pubsub.tf", "README.md"},
		},
		{
			give: []string{"a1", "a_b", "ab"},
			want: []string{"a_b", "a1", "ab"},
		},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.give, ","), func(t *testing.T) {
			got := slices.Clone(tt.give)
			slices.SortFunc(got, tree.Compare)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRows(t *testing.T) {
	root := t.TempDir()
	write(t, root, "main.tf", "tests/cluster.tftest.hcl", "tests/a/deep.txt", ".terraform/x", ".git/HEAD", "Zeta.md", ".DS_Store")

	tr := tree.New(root, tree.Options{Exclude: []string{".git", ".DS_Store"}})
	if got, want := names(t, tr), []string{".terraform/", "tests/", "main.tf", "Zeta.md"}; !slices.Equal(got, want) {
		t.Fatalf("collapsed rows = %q, want %q", got, want)
	}

	tr.Expand(filepath.Join(root, "tests"))
	want := []string{".terraform/", "tests/", "  a/", "  cluster.tftest.hcl", "main.tf", "Zeta.md"}
	if got := names(t, tr); !slices.Equal(got, want) {
		t.Fatalf("expanded rows = %q, want %q", got, want)
	}

	tr.Reveal(filepath.Join(root, "tests", "a", "deep.txt"))
	want = []string{".terraform/", "tests/", "  a/", "    deep.txt", "  cluster.tftest.hcl", "main.tf", "Zeta.md"}
	if got := names(t, tr); !slices.Equal(got, want) {
		t.Fatalf("revealed rows = %q, want %q", got, want)
	}

	tr.Collapse(filepath.Join(root, "tests"))
	if got := tr.Expanded(); !slices.Equal(got, []string{"tests/a"}) {
		t.Fatalf("Expanded() = %q, want nested folder kept", got)
	}
}

func TestHideDotfiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".env", "main.go")

	tr := tree.New(root, tree.Options{HideDotfiles: true})
	if got, want := names(t, tr), []string{"main.go"}; !slices.Equal(got, want) {
		t.Fatalf("rows = %q, want %q", got, want)
	}
}

func TestRefreshPicksUpChanges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.txt")
	tr := tree.New(root, tree.Options{})
	_ = tr.Rows()

	write(t, root, "b.txt")
	if err := os.Remove(filepath.Join(root, "a.txt")); err != nil {
		t.Fatal(err)
	}
	tr.Refresh()
	if got, want := names(t, tr), []string{"b.txt"}; !slices.Equal(got, want) {
		t.Fatalf("rows = %q, want %q", got, want)
	}
}

func TestSetExpanded(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a/b/c.txt")
	tr := tree.New(root, tree.Options{})
	tr.SetExpanded([]string{"a", "a/b", "missing"})
	if got, want := names(t, tr), []string{"a/", "  b/", "    c.txt"}; !slices.Equal(got, want) {
		t.Fatalf("rows = %q, want %q", got, want)
	}
}

func names(t *testing.T, tr *tree.Tree) []string {
	t.Helper()
	var out []string
	for _, r := range tr.Rows() {
		name := strings.Repeat("  ", r.Depth) + r.Name
		if r.Dir {
			name += "/"
		}
		out = append(out, name)
	}
	return out
}

func write(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
