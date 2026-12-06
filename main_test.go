package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultMicro(t *testing.T) {
	bundled := t.TempDir()
	editor := filepath.Join(bundled, "libexec", "rex-files", "editor")
	if err := os.MkdirAll(filepath.Dir(editor), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(editor, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		exe  string
		want string
	}{
		{"bundled editor beside the binary", filepath.Join(bundled, "bin", "rex-files"), editor},
		{"no bundled editor", filepath.Join(t.TempDir(), "bin", "rex-files"), "micro"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultMicro(tt.exe); got != tt.want {
				t.Errorf("defaultMicro(%q) = %q, want %q", tt.exe, got, tt.want)
			}
		})
	}
}
