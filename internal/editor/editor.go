// Package editor drives the micro editor that sits beside the tree. It talks
// to micro's rexfiles plugin through files in a shared folder.
package editor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// _startGrace is how long a freshly started micro has to report in before
// another click may start a new one.
const _startGrace = 5 * time.Second

// State is what the micro plugin last reported.
type State struct {
	PID    int
	Block  string
	Active string
	// Unsaved maps each open file to whether it has unsaved changes.
	Unsaved map[string]bool
}

// ParseState reads the plugin's state file: the process ID, the Rex block,
// the active file, then one line per open file with "*" or " " in front.
func ParseState(data []byte) State {
	lines := bytes.Split(bytes.TrimRight(data, "\n"), []byte("\n"))
	st := State{Unsaved: map[string]bool{}}
	for i, line := range lines {
		switch i {
		case 0:
			st.PID, _ = strconv.Atoi(string(line))
		case 1:
			st.Block = string(line)
		case 2:
			st.Active = string(line)
		default:
			if len(line) > 1 {
				st.Unsaved[string(line[1:])] = line[0] == '*'
			}
		}
	}
	return st
}

// Editor opens files in micro, starting micro in a Rex split when needed.
type Editor struct {
	Dir    string // folder shared with the plugin
	Micro  string // micro binary
	Rex    string // rex CLI
	Anchor string // block to split above for a new micro
	Self   string // the tree's own block, split when Anchor is gone
	Root   string // working folder for micro
	Light  bool

	mu        sync.Mutex
	startedAt time.Time
}

// State returns micro's last report, and false when micro isn't running.
func (e *Editor) State() (State, bool) {
	data, err := os.ReadFile(filepath.Join(e.Dir, "state"))
	if err != nil {
		return State{}, false
	}
	st := ParseState(data)
	return st, st.PID > 0 && syscall.Kill(st.PID, 0) == nil
}

// Open shows path in micro. With focus set, micro also takes the keyboard.
func (e *Editor) Open(ctx context.Context, path string, focus bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if st, ok := e.State(); ok {
		if e.rex(ctx, "block", "inspect", st.Block) == nil {
			if err := e.request(path); err != nil {
				return err
			}
			if focus {
				return e.rex(ctx, "focus", st.Block)
			}
			return nil
		}
		// Rex can drop micro's pane and leave micro running, unseen. Hang it
		// up as closing the pane should have, so it stops taking requests.
		_ = syscall.Kill(st.PID, syscall.SIGHUP)
		e.startedAt = time.Time{}
	}
	if time.Since(e.startedAt) < _startGrace {
		return e.request(path)
	}
	if err := os.MkdirAll(e.Dir, 0o700); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(e.Dir, "state"))
	if err := e.start(ctx, path, focus); err != nil {
		return err
	}
	e.startedAt = time.Now()
	return nil
}

// SetLight picks micro's light or dark colour scheme for the next start.
func (e *Editor) SetLight(light bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Light = light
}

// Focus moves the keyboard to micro if it runs.
func (e *Editor) Focus(ctx context.Context) error {
	if st, ok := e.State(); ok {
		return e.rex(ctx, "focus", st.Block)
	}
	return nil
}

// Title labels micro's pane with the name of the file it shows.
func (e *Editor) Title(ctx context.Context, block, path string) error {
	return e.rex(ctx, "block", "rename", block, filepath.Base(path))
}

func (e *Editor) start(ctx context.Context, path string, focus bool) error {
	scheme := "rex-dark"
	if e.Light {
		scheme = "rex-light"
	}
	env := []string{"--env", "REX_FILES_DIR=" + e.Dir}
	if cfg := os.Getenv("MICRO_CONFIG_HOME"); cfg != "" {
		env = append(env, "--env", "MICRO_CONFIG_HOME="+cfg)
	}
	split := func(anchor, side string) (string, error) {
		args := []string{"split", "-b", anchor, "--split=" + side,
			"--label", filepath.Base(path), "--focus=" + strconv.FormatBool(focus), "--shell=none", "--json"}
		args = append(append(args, env...), "-c", e.Root, "--", e.Micro, "-colorscheme", scheme,
			"-statusline", "false", "-infobar", "false", path)
		out, err := e.rexOutput(ctx, args...)
		if err != nil {
			return "", err
		}
		var res struct {
			BlockIDs []string `json:"block_ids"`
		}
		if err := json.Unmarshal(out, &res); err != nil || len(res.BlockIDs) == 0 {
			return "", fmt.Errorf("rex split: unexpected reply %q", out)
		}
		return res.BlockIDs[0], nil
	}
	// Rex doesn't always honour --ratio, so size the new pane afterwards.
	if block, err := split(e.Anchor, "above"); err == nil {
		return e.resize(ctx, block, e.Anchor, "vertical", 0.7)
	} else if e.Self == "" {
		return err
	}
	block, err := split(e.Self, "right")
	if err != nil {
		return err
	}
	return e.resize(ctx, e.Self, block, "horizontal", 0.25)
}

func (e *Editor) resize(ctx context.Context, before, after, direction string, ratio float64) error {
	args, err := json.Marshal(map[string]any{
		"before_block_id": before, "after_block_id": after, "direction": direction, "ratio": ratio,
	})
	if err != nil {
		return err
	}
	return e.rex(ctx, "api", "call", "-s", before, "session.resize_pane", string(args))
}

func (e *Editor) request(path string) error {
	if err := os.MkdirAll(e.Dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(e.Dir, "open.tmp")
	if err := os.WriteFile(tmp, []byte(path), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(e.Dir, "open"))
}

func (e *Editor) rex(ctx context.Context, args ...string) error {
	_, err := e.rexOutput(ctx, args...)
	return err
}

func (e *Editor) rexOutput(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, e.Rex, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rex %s: %w: %s", args[0], err, bytes.TrimSpace(stderr.Bytes()))
	}
	return out, nil
}
