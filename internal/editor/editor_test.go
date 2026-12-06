package editor_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fawzihmouda/rex-files/internal/editor"
)

func TestParseState(t *testing.T) {
	st := editor.ParseState([]byte("42\nblock:abc\n/p/a.tf\n*/p/a.tf\n /p/b it's.tf\n"))
	if st.PID != 42 || st.Block != "block:abc" || st.Active != "/p/a.tf" {
		t.Fatalf("got %+v", st)
	}
	if !st.Unsaved["/p/a.tf"] || st.Unsaved["/p/b it's.tf"] || len(st.Unsaved) != 2 {
		t.Fatalf("Unsaved = %v", st.Unsaved)
	}
}

func TestOpenSendsRequestToRunningEditor(t *testing.T) {
	e, log := newEditor(t)
	writeState(t, e.Dir, os.Getpid(), "block:micro")

	if err := e.Open(t.Context(), "/p/main.tf", true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(e.Dir, "open")); got != "/p/main.tf" {
		t.Errorf("request = %q", got)
	}
	if got := read(t, log); got != "block inspect block:micro\nfocus block:micro\n" {
		t.Errorf("rex calls = %q", got)
	}
}

func TestOpenStartsEditorWhenNoneRuns(t *testing.T) {
	e, log := newEditor(t)
	writeState(t, e.Dir, 999999, "block:dead")

	if err := e.Open(t.Context(), "/p/main.tf", false); err != nil {
		t.Fatal(err)
	}
	want := "split -b block:term --split=above --label main.tf --focus=false --shell=none --json " +
		"--env REX_FILES_DIR=" + e.Dir + " -c /p -- /bin/micro -colorscheme rex-dark -statusline false -infobar false /p/main.tf\n" +
		`api call -s block:new session.resize_pane {"after_block_id":"block:term","before_block_id":"block:new","direction":"vertical","ratio":0.7}` + "\n"
	if got := read(t, log); got != want {
		t.Errorf("rex calls:\n got %q\nwant %q", got, want)
	}

	// A second click before micro reports in must not start another one.
	if err := e.Open(t.Context(), "/p/b.tf", false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, log); strings.Count(got, "split -b") != 1 {
		t.Errorf("started twice: %q", got)
	}
	if got := read(t, filepath.Join(e.Dir, "open")); got != "/p/b.tf" {
		t.Errorf("request = %q", got)
	}
}

func TestOpenReplacesEditorWhosePaneIsGone(t *testing.T) {
	e, log := newEditor(t)
	orphan := exec.Command("sleep", "60")
	if err := orphan.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- orphan.Wait() }()
	writeState(t, e.Dir, orphan.Process.Pid, "block:gone")

	if err := e.Open(t.Context(), "/p/main.tf", true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, log); !strings.Contains(got, "split -b block:term") {
		t.Errorf("no new editor started: %q", got)
	}
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		_ = orphan.Process.Kill()
		t.Error("orphaned editor still running")
	}
}

func TestOpenFallsBackToSplittingTree(t *testing.T) {
	e, log := newEditor(t)
	e.Anchor = "block:gone"

	if err := e.Open(t.Context(), "/p/main.tf", true); err != nil {
		t.Fatal(err)
	}
	got := read(t, log)
	if !strings.Contains(got, "split -b block:gone") || !strings.Contains(got, "split -b block:tree --split=right") ||
		!strings.Contains(got, `"before_block_id":"block:tree"`) {
		t.Errorf("rex calls = %q", got)
	}
}

func TestTitleNamesPaneAfterFile(t *testing.T) {
	e, log := newEditor(t)

	if err := e.Title(t.Context(), "block:micro", "/p/mod/main.tf"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, log); got != "block rename block:micro main.tf\n" {
		t.Errorf("rex calls = %q", got)
	}
}

func newEditor(t *testing.T) (*editor.Editor, string) {
	t.Helper()
	tmp := t.TempDir()
	log := filepath.Join(tmp, "rex.log")
	rex := filepath.Join(tmp, "rex")
	script := fmt.Sprintf(`#!/bin/sh
echo "$*" >> %q
case "$*" in
*block:gone*) exit 1 ;;
split*) echo '{"block_ids":["block:new"]}' ;;
esac
`, log)
	if err := os.WriteFile(rex, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return &editor.Editor{
		Dir:    filepath.Join(tmp, "ipc"),
		Micro:  "/bin/micro",
		Rex:    rex,
		Anchor: "block:term",
		Self:   "block:tree",
		Root:   "/p",
	}, log
}

func writeState(t *testing.T, dir string, pid int, block string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	text := fmt.Sprintf("%d\n%s\n\n", pid, block)
	if err := os.WriteFile(filepath.Join(dir, "state"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
