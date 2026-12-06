// Package ui is the explorer's Bubble Tea program.
package ui

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/fawzihmouda/rex-files/internal/editor"
	"github.com/fawzihmouda/rex-files/internal/git"
	"github.com/fawzihmouda/rex-files/internal/icons"
	"github.com/fawzihmouda/rex-files/internal/settings"
	"github.com/fawzihmouda/rex-files/internal/tree"
)

const (
	_listTop        = 1
	_refreshEvery   = 1500 * time.Millisecond
	_pollEvery      = 250 * time.Millisecond
	_doubleClick    = 400 * time.Millisecond
	_messageTimeout = 4 * time.Second
	_commandTimeout = 10 * time.Second
	_scrollStep     = 3
	_widthSettle    = 2 * time.Second
	_minWidth       = 20
	_openSettle     = 3 * time.Second
)

// Options wires the explorer to its collaborators.
type Options struct {
	Tree     *tree.Tree
	Icons    *icons.Theme // nil shows no icons
	IconDir  string       // folder of <image>.png files
	Editor   *editor.Editor
	Config   settings.Config
	StateDir string
	Project  settings.Project

	// Rex measures the Anchor block to save the tree's share of the window.
	Rex    string
	Anchor string

	// Warning is shown once at start, such as a bad config file.
	Warning string
}

type (
	gitMsg    struct{ s git.Statuses }
	editorMsg struct {
		st editor.State
		ok bool
	}
	refreshMsg struct{}
	pollMsg    struct{}
	clearMsg   struct{ seq int }
	widthMsg   struct{ seq, width int }
	doneMsg    struct{ err error }
)

// Model is the explorer's state.
type Model struct {
	o    Options
	tree *tree.Tree
	rows []tree.Row
	git  git.Statuses
	ed   editor.State

	selected string
	offset   int
	width    int
	height   int
	focused  bool
	light    bool
	pal      palette
	sized    bool

	hoverRow int

	images map[string]uint32
	sent   map[uint32]bool
	nextID uint32

	help bool

	note      string
	noteErr   bool
	noteSeq   int
	widthSeq  int
	startedAt time.Time

	lastClick    time.Time
	lastClickRow string
	lastActive   string
}

// New returns the explorer model.
func New(o Options) *Model {
	m := &Model{
		o:        o,
		tree:     o.Tree,
		focused:  true,
		pal:      darkPalette(),
		hoverRow: -1,
		images:   map[string]uint32{},
		sent:     map[uint32]bool{},
	}
	m.tree.SetExpanded(o.Project.Expanded)
	if o.Config.Theme == "light" {
		m.setLight(true)
	}
	m.reload()
	return m
}

// Init starts the background refreshes.
func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.loadGit(), m.pollEditor(), tick(_refreshEvery, refreshMsg{}), tick(_pollEvery, pollMsg{})}
	if m.o.Config.Theme == "auto" {
		cmds = append(cmds, tea.RequestBackgroundColor)
	}
	if m.o.Warning != "" {
		cmds = append(cmds, m.say(m.o.Warning, true))
	}
	return tea.Batch(cmds...)
}

// Update handles one message.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := m.update(msg)
	return m, tea.Batch(cmd, m.sendImages())
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, m.resize(msg.Width, msg.Height)
	case tea.BackgroundColorMsg:
		if m.o.Config.Theme == "auto" {
			m.setLight(!msg.IsDark())
		}
	case tea.FocusMsg:
		m.focused = true
		return m, m.loadGit()
	case tea.BlurMsg:
		m.focused = false
		m.hoverRow = -1
	case tea.KeyPressMsg:
		return m, m.key(msg)
	case tea.MouseClickMsg:
		return m, m.click(msg.Mouse())
	case tea.MouseWheelMsg:
		m.wheel(msg.Mouse())
	case tea.MouseMotionMsg:
		m.motion(msg.Mouse())
	case gitMsg:
		m.git = msg.s
	case editorMsg:
		return m, m.editorState(msg.st, msg.ok)
	case refreshMsg:
		m.tree.Refresh()
		m.reload()
		return m, tea.Batch(m.loadGit(), tick(_refreshEvery, refreshMsg{}))
	case pollMsg:
		return m, tea.Batch(m.pollEditor(), tick(_pollEvery, pollMsg{}))
	case widthMsg:
		if msg.seq == m.widthSeq && msg.width >= _minWidth {
			return m, m.saveWidth(msg.width)
		}
	case clearMsg:
		if msg.seq == m.noteSeq {
			m.note = ""
		}
	case doneMsg:
		if msg.err != nil {
			return m, m.say(msg.err.Error(), true)
		}
	}
	return m, nil
}

func (m *Model) resize(w, h int) tea.Cmd {
	if !m.sized {
		m.startedAt = time.Now()
	}
	changed := m.sized && w != m.width
	m.width, m.height, m.sized = w, h, true
	m.scrollToSelected()
	// Ignore the sizes Rex goes through while it opens the pane, and keep a
	// width only once it has held for a moment, as panes shrink while Rex
	// closes them.
	if !changed || time.Since(m.startedAt) < _openSettle {
		return nil
	}
	m.widthSeq++
	seq := m.widthSeq
	return tea.Tick(_widthSettle, func(time.Time) tea.Msg { return widthMsg{seq, w} })
}

// saveWidth stores the tree's share of the window, counting the tree and
// the anchor terminal beside it.
func (m *Model) saveWidth(cols int) tea.Cmd {
	rex, anchor, dir := m.o.Rex, m.o.Anchor, m.o.StateDir
	if rex == "" || anchor == "" {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := contextWithTimeout()
		defer cancel()
		out, err := exec.CommandContext(ctx, rex, "block", "call", "-b", anchor, "size").Output()
		if err != nil {
			return nil
		}
		var size struct {
			Columns int `json:"columns"`
		}
		if json.Unmarshal(out, &size) != nil || size.Columns <= 0 {
			return nil
		}
		_ = settings.SaveWidth(dir, float64(cols)/float64(cols+size.Columns))
		return nil
	}
}

func (m *Model) setLight(light bool) {
	m.light = light
	if light {
		m.pal = lightPalette()
	} else {
		m.pal = darkPalette()
	}
	m.o.Editor.SetLight(light)
	clear(m.images)
}

// reload rebuilds the visible rows and keeps the selection on the same path.
func (m *Model) reload() {
	m.rows = m.tree.Rows()
	if m.index(m.selected) < 0 {
		if len(m.rows) > 0 {
			m.selected = m.rows[m.nearest()].Path
		} else {
			m.selected = ""
		}
	}
	m.scrollToSelected()
}

// nearest finds the row closest to a selection that disappeared: its parent
// folder if visible, else the first row.
func (m *Model) nearest() int {
	for dir := filepath.Dir(m.selected); dir != m.tree.Root() && dir != "." && dir != "/"; dir = filepath.Dir(dir) {
		if i := m.index(dir); i >= 0 {
			return i
		}
	}
	return 0
}

func (m *Model) index(path string) int {
	for i, r := range m.rows {
		if r.Path == path {
			return i
		}
	}
	return -1
}

func (m *Model) cursor() int { return max(m.index(m.selected), 0) }

func (m *Model) current() (tree.Row, bool) {
	i := m.index(m.selected)
	if i < 0 {
		return tree.Row{}, false
	}
	return m.rows[i], true
}

func (m *Model) listHeight() int {
	h := m.height - _listTop
	if m.footer() != "" {
		h--
	}
	return max(h, 1)
}

func (m *Model) move(delta int) {
	if len(m.rows) == 0 {
		return
	}
	i := min(max(m.cursor()+delta, 0), len(m.rows)-1)
	m.selected = m.rows[i].Path
	m.scrollToSelected()
}

func (m *Model) scrollToSelected() {
	h := m.listHeight()
	i := m.cursor()
	if i < m.offset {
		m.offset = i
	}
	if i >= m.offset+h {
		m.offset = i - h + 1
	}
	m.offset = min(max(m.offset, 0), max(len(m.rows)-h, 0))
}

func (m *Model) save() {
	m.o.Project.Expanded = m.tree.Expanded()
	m.o.Project.HideDotfiles = m.tree.Options().HideDotfiles
	_ = settings.SaveProject(m.o.StateDir, m.tree.Root(), m.o.Project)
}

func (m *Model) expand(path string, open bool) {
	if open {
		m.tree.Expand(path)
	} else {
		m.tree.Collapse(path)
	}
	m.reload()
	m.save()
}

func (m *Model) editorState(st editor.State, ok bool) tea.Cmd {
	if !ok {
		m.ed = editor.State{}
		return nil
	}
	m.ed = st
	if st.Active == "" || st.Active == m.lastActive {
		return nil
	}
	m.lastActive = st.Active
	if st.Active != m.selected && strings.HasPrefix(st.Active, m.tree.Root()+string(filepath.Separator)) {
		m.tree.Reveal(st.Active)
		m.reload()
		if m.index(st.Active) >= 0 {
			m.selected = st.Active
			m.scrollToSelected()
		}
		m.save()
	}
	ed := m.o.Editor
	return func() tea.Msg {
		ctx, cancel := contextWithTimeout()
		defer cancel()
		_ = ed.Title(ctx, st.Block, st.Active)
		return nil
	}
}

func (m *Model) loadGit() tea.Cmd {
	if !m.o.Config.GitStatus {
		return nil
	}
	root := m.tree.Root()
	return func() tea.Msg {
		ctx, cancel := contextWithTimeout()
		defer cancel()
		s, err := git.Load(ctx, root)
		if err != nil {
			return nil
		}
		return gitMsg{s}
	}
}

func (m *Model) pollEditor() tea.Cmd {
	ed := m.o.Editor
	return func() tea.Msg {
		st, ok := ed.State()
		return editorMsg{st, ok}
	}
}

func tick(d time.Duration, msg tea.Msg) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// say shows a note in the footer for a few seconds.
func (m *Model) say(text string, isErr bool) tea.Cmd {
	m.noteSeq++
	m.note, m.noteErr = text, isErr
	seq := m.noteSeq
	return tea.Tick(_messageTimeout, func(time.Time) tea.Msg { return clearMsg{seq} })
}

func (m *Model) openFile(path string, focus bool) tea.Cmd {
	ed := m.o.Editor
	return func() tea.Msg {
		ctx, cancel := contextWithTimeout()
		defer cancel()
		if err := ed.Open(ctx, path, focus); err != nil {
			return doneMsg{err: err}
		}
		return nil
	}
}

// activate opens a file or toggles a folder.
func (m *Model) activate(r tree.Row, focus bool) tea.Cmd {
	if r.Dir {
		m.expand(r.Path, !r.Expanded)
		return nil
	}
	return m.openFile(r.Path, focus)
}

func (m *Model) toggleDotfiles() tea.Cmd {
	opts := m.tree.Options()
	opts.HideDotfiles = !opts.HideDotfiles
	m.tree.SetOptions(opts)
	m.reload()
	m.save()
	if opts.HideDotfiles {
		return m.say("Hiding dotfiles", false)
	}
	return m.say("Showing dotfiles", false)
}
