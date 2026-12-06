package icons_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fawzihmouda/rex-files/internal/icons"
)

func TestFile(t *testing.T) {
	th, err := icons.Load("testdata/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		give      string
		giveLight bool
		want      string
	}{
		{give: "main.tf", want: "terraform"},
		{give: "MAIN.TF", want: "terraform"},
		{give: "README.md", want: "readme"},
		{give: "cluster.tftest.hcl", want: "tftest"},
		{give: ".terraform.lock.hcl", want: "hcl"},
		{give: ".terraform.lock.hcl", giveLight: true, want: "hcl_light"},
		{give: "main.go", want: "go"},
		{give: "Dockerfile", want: "docker"},
		{give: "notes.unknown", want: "file"},
		{give: ".hcl", want: "hcl"},
		{give: "Makefile.unknown-name", want: "file"},
	}
	for _, tt := range tests {
		t.Run(tt.give, func(t *testing.T) {
			if got := th.File(tt.give, tt.giveLight); got != tt.want {
				t.Errorf("File(%q, %v) = %q, want %q", tt.give, tt.giveLight, got, tt.want)
			}
		})
	}
}

func TestFolder(t *testing.T) {
	th, err := icons.Load("testdata/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		give         string
		giveExpanded bool
		want         string
	}{
		{give: "tests", want: "folder-test"},
		{give: "Tests", giveExpanded: true, want: "folder-test-open"},
		{give: "src", want: "folder"},
		{give: "src", giveExpanded: true, want: "folder-open"},
	}
	for _, tt := range tests {
		t.Run(tt.give, func(t *testing.T) {
			if got := th.Folder(tt.give, tt.giveExpanded, false); got != tt.want {
				t.Errorf("Folder(%q, %v) = %q, want %q", tt.give, tt.giveExpanded, got, tt.want)
			}
		})
	}
}

func TestImage(t *testing.T) {
	th, err := icons.Load("testdata/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := th.Image("folder-docs.clone"); got != "folder-docs.clone" {
		t.Errorf("Image = %q", got)
	}
	if got := th.Image("missing"); got != "" {
		t.Errorf("Image(missing) = %q, want empty", got)
	}
}

func TestRealManifest(t *testing.T) {
	matches, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), ".vscode/extensions/pkief.material-icon-theme-*/dist/material-icons.json"))
	if len(matches) == 0 {
		t.Skip("Material Icon Theme not installed")
	}
	th, err := icons.Load(matches[len(matches)-1])
	if err != nil {
		t.Fatal(err)
	}
	for give, want := range map[string]string{
		"main.tf":             "terraform",
		"cluster.tftest.hcl":  "hcl",
		"values.yml":          "yaml",
		"README.md":           "readme",
		"go.mod":              "go-mod",
		"main.go":             "go",
		".terraform-docs.yml": "yaml",
		".terraform.lock.hcl": "hcl",
		"Dockerfile":          "docker",
	} {
		if got := th.File(give, false); got != want {
			t.Errorf("File(%q) = %q, want %q", give, got, want)
		}
	}
	for give, want := range map[string]string{"tests": "folder-test", ".terraform": "folder-terraform", "docs": "folder-docs"} {
		if got := th.Folder(give, false, false); got != want {
			t.Errorf("Folder(%q) = %q, want %q", give, got, want)
		}
	}
}
