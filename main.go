// Command rex-files is a VS Code style file explorer for a Rex pane. Files
// open in micro in the pane beside it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/fawzihmouda/rex-files/internal/editor"
	"github.com/fawzihmouda/rex-files/internal/icons"
	"github.com/fawzihmouda/rex-files/internal/settings"
	"github.com/fawzihmouda/rex-files/internal/tree"
	"github.com/fawzihmouda/rex-files/internal/ui"
)

const _rexApp = "/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "rex-files:", err)
		os.Exit(1)
	}
}

func run() error {
	anchor := flag.String("anchor", "", "Rex block to split for the editor")
	window := flag.String("window", "", "Rex window ID, to share one editor per window")
	rex := flag.String("rex", _rexApp, "rex CLI")
	exe := executable()
	micro := flag.String("micro", defaultMicro(exe), "micro editor")
	share := flag.String("share", filepath.Join(prefix(exe), "share", "rex-files"), "folder with material-icons.json and icons/")
	flag.Parse()

	dir := flag.Arg(0)
	if dir == "" {
		dir = "."
	}
	root, err := projectRoot(dir)
	if err != nil {
		return err
	}

	var warning string
	cfg, err := settings.LoadConfig(settings.ConfigPath())
	if err != nil {
		warning = err.Error()
	}
	stateDir := settings.StateDir()
	project, saved := settings.LoadProject(stateDir, root)
	hide := project.HideDotfiles
	if !saved {
		hide = cfg.HideDotfiles
	}

	theme, err := icons.Load(filepath.Join(*share, "material-icons.json"))
	if err != nil {
		theme = nil
		warning = "No icons: " + err.Error()
	}

	microPath, err := exec.LookPath(*micro)
	if err != nil {
		return fmt.Errorf("find micro: %w", err)
	}
	self := os.Getenv("REX_BLOCK")
	key := *window
	if key == "" {
		key = self
	}
	if key == "" {
		key = fmt.Sprint(os.Getpid())
	}

	m := ui.New(ui.Options{
		Tree:    tree.New(root, tree.Options{Exclude: cfg.Exclude, HideDotfiles: hide}),
		Icons:   theme,
		IconDir: filepath.Join(*share, "icons"),
		Editor: &editor.Editor{
			Dir:    filepath.Join(os.TempDir(), "rex-files", regexp.MustCompile(`[^A-Za-z0-9_-]`).ReplaceAllString(key, "_")),
			Micro:  microPath,
			Rex:    *rex,
			Anchor: *anchor,
			Self:   self,
			Root:   root,
		},
		Config:   cfg,
		StateDir: stateDir,
		Project:  project,
		Rex:      *rex,
		Anchor:   *anchor,
		Warning:  warning,
	})
	_, err = tea.NewProgram(m).Run()
	return err
}

// projectRoot returns the git repository that holds dir, or dir itself.
func projectRoot(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if out, err := exec.CommandContext(context.Background(), "git", "-C", abs, "rev-parse", "--show-toplevel").Output(); err == nil {
		abs = strings.TrimSpace(string(out))
	}
	return filepath.EvalSymlinks(abs)
}

// executable is the running binary with symlinks resolved, or "" if unknown.
func executable() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		return real
	}
	return exe
}

// prefix is the install folder that holds the binary's bin folder.
func prefix(exe string) string {
	return filepath.Dir(filepath.Dir(exe))
}

// defaultMicro is the patched micro installed beside the binary, or micro
// from PATH.
func defaultMicro(exe string) string {
	editor := filepath.Join(prefix(exe), "libexec", "rex-files", "editor")
	if _, err := os.Stat(editor); err == nil {
		return editor
	}
	return "micro"
}
