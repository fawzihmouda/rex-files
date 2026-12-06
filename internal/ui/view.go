package ui

import (
	"context"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/fawzihmouda/rex-files/internal/git"
	"github.com/fawzihmouda/rex-files/internal/tree"
)

// Codicons from the Nerd Font, as in VS Code's explorer.
const (
	_chevronRight = ""
	_chevronDown  = ""
	_branch       = ""
	_dot          = "•"
	_guide        = "│"
	_scrollThumb  = "▐"
)

// View draws the explorer.
func (m *Model) View() tea.View {
	var v tea.View
	v.AltScreen = true
	v.ReportFocus = true
	v.MouseMode = tea.MouseModeAllMotion
	v.BackgroundColor = m.pal.bg
	v.WindowTitle = filepath.Base(m.tree.Root())
	if m.width == 0 {
		return v
	}

	lines := []string{m.header()}
	rows := m.rows
	h := m.listHeight()
	for y := range h {
		i := m.offset + y
		if i < len(rows) {
			lines = append(lines, m.row(i, rows[i], y, len(rows)))
		} else {
			lines = append(lines, m.blank(y, len(rows)))
		}
	}
	if f := m.footer(); f != "" {
		lines = append(lines, f)
	}
	content := strings.Join(lines, "\n")

	if m.help {
		overlay := m.helpView()
		x := max((m.width-lipgloss.Width(overlay))/2, 0)
		y := max((m.height-lipgloss.Height(overlay))/2, 0)
		content = lipgloss.NewCompositor(
			lipgloss.NewLayer(content),
			lipgloss.NewLayer(overlay).X(x).Y(y).Z(1),
		).Render()
	}
	v.SetContent(content)
	return v
}

func (m *Model) header() string {
	p := m.pal
	base := lipgloss.NewStyle().Background(p.bg)
	room := m.width
	left := base.Foreground(p.title).Bold(true).Render(ansi.Truncate(" "+filepath.Base(m.tree.Root()), room, "…"))
	if b := base.Foreground(p.dim).Render("  " + _branch + " " + m.git.Branch); m.git.Branch != "" &&
		lipgloss.Width(left)+lipgloss.Width(b) <= room {
		left += b
	}
	return left + base.Render(strings.Repeat(" ", max(room-lipgloss.Width(left), 0)))
}

// nameColumn is where the name starts on a row at depth.
func (m *Model) nameColumn(depth int) int {
	return 1 + 2*depth + 2 + 3
}

func (m *Model) row(i int, r tree.Row, y, total int) string {
	p := m.pal
	selected := r.Path == m.selected
	bg := p.bg
	switch {
	case selected && m.focused:
		bg = p.selBg
	case selected:
		bg = p.idleSelBg
	case i == m.hoverRow:
		bg = p.hoverBg
	}
	base := lipgloss.NewStyle().Background(bg)

	var b strings.Builder
	b.WriteString(base.Render(" "))
	active := m.activeGuideFolder()
	for k := range r.Depth {
		c := p.guide
		if ancestor(m.tree.Root(), r.Path, k) == active {
			c = p.activeGuide
		}
		b.WriteString(base.Foreground(c).Render(_guide) + base.Render(" "))
	}
	switch {
	case r.Dir && r.Expanded:
		b.WriteString(base.Foreground(p.fg).Render(_chevronDown + " "))
	case r.Dir:
		b.WriteString(base.Foreground(p.fg).Render(_chevronRight + " "))
	default:
		b.WriteString(base.Render("  "))
	}
	b.WriteString(m.icon(r.Name, r.Dir, r.Expanded, bg))
	b.WriteString(base.Render(" "))

	st := m.status(r)
	fg := p.fg
	if c := p.status(st); c != nil {
		fg = c
	}
	badge := m.badge(r, st, fg, base)
	if selected && m.focused {
		fg = p.selFg
	}
	room := m.width - 2 - m.nameColumn(r.Depth) - lipgloss.Width(badge)
	text := ansi.Truncate(r.Name, max(room, 1), "…")
	b.WriteString(base.Foreground(fg).Render(text))
	b.WriteString(base.Render(strings.Repeat(" ", max(room-ansi.StringWidth(text), 0)+1)))
	b.WriteString(badge)
	b.WriteString(m.scrollbar(y, total, bg))
	return b.String()
}

func (m *Model) blank(y, total int) string {
	return lipgloss.NewStyle().Background(m.pal.bg).Render(strings.Repeat(" ", max(m.width-1, 0))) +
		m.scrollbar(y, total, m.pal.bg)
}

// badge draws the right-hand marks: an unsaved dot, then the git letter or a
// folder's change dot.
func (m *Model) badge(r tree.Row, st git.Status, fg color.Color, base lipgloss.Style) string {
	var b strings.Builder
	if m.ed.Unsaved[r.Path] {
		b.WriteString(base.Foreground(m.pal.fg).Render(_dot + " "))
	}
	switch {
	case r.Dir && m.git.HasChanges(r.Path) && st != git.Ignored:
		b.WriteString(base.Foreground(fg).Render(_dot + " "))
	case !r.Dir && st != git.Clean && st != git.Ignored:
		b.WriteString(base.Foreground(fg).Render(string(rune(st)) + " "))
	default:
		b.WriteString(base.Render("  "))
	}
	return b.String()
}

func (m *Model) status(r tree.Row) git.Status {
	return m.git.Of(r.Path)
}

// activeGuideFolder is the folder whose indent guide VS Code highlights: the
// selected folder when it is open, else the selected entry's parent.
func (m *Model) activeGuideFolder() string {
	r, ok := m.current()
	if !ok {
		return ""
	}
	if r.Dir && r.Expanded {
		return r.Path
	}
	return filepath.Dir(r.Path)
}

func (m *Model) scrollbar(y, total int, bg color.Color) string {
	h := m.listHeight()
	base := lipgloss.NewStyle().Background(bg)
	if total <= h {
		return base.Render(" ")
	}
	size := max(h*h/total, 1)
	top := m.offset * (h - size) / max(total-h, 1)
	if y >= top && y < top+size {
		return base.Foreground(m.pal.scrollbar).Render(_scrollThumb)
	}
	return base.Render(" ")
}

func (m *Model) icon(name string, dir, expanded bool, bg color.Color) string {
	img := m.iconImage(name, dir, expanded)
	id, ok := m.images[img]
	if !ok || id == 0 {
		return lipgloss.NewStyle().Background(bg).Render("  ")
	}
	return placeholder(id, bg)
}

func (m *Model) iconImage(name string, dir, expanded bool) string {
	if m.o.Icons == nil {
		return ""
	}
	if dir {
		return m.o.Icons.Image(m.o.Icons.Folder(name, expanded, m.light))
	}
	return m.o.Icons.Image(m.o.Icons.File(name, m.light))
}

// sendImages sends the icons of the visible rows that the terminal doesn't
// have yet.
func (m *Model) sendImages() tea.Cmd {
	if m.o.Icons == nil || m.width == 0 {
		return nil
	}
	var out strings.Builder
	for i := m.offset; i < min(m.offset+m.listHeight(), len(m.rows)); i++ {
		r := m.rows[i]
		img := m.iconImage(r.Name, r.Dir, r.Expanded)
		if img == "" {
			continue
		}
		if _, ok := m.images[img]; ok {
			continue
		}
		png, err := os.ReadFile(filepath.Join(m.o.IconDir, img+".png"))
		if err != nil {
			m.images[img] = 0
			continue
		}
		m.nextID++
		m.images[img] = m.nextID
		out.WriteString(transmit(m.nextID, png))
	}
	if out.Len() == 0 {
		return nil
	}
	return tea.Raw(out.String())
}

// footer returns the bottom line, or "" when there is nothing to show.
func (m *Model) footer() string {
	p := m.pal
	base := lipgloss.NewStyle().Background(p.bg)
	var text string
	if m.note == "" {
		return ""
	}
	text = " " + m.note
	if m.noteErr {
		base = base.Foreground(p.errFg)
	} else {
		base = base.Foreground(p.dim)
	}
	text = ansi.Truncate(text, m.width, "…")
	return base.Render(text + strings.Repeat(" ", max(m.width-ansi.StringWidth(text), 0)))
}

func (m *Model) helpView() string {
	p := m.pal
	keys := [][2]string{
		{"↑ ↓  j k", "Move"},
		{"← →  h l", "Collapse, expand"},
		{"Enter", "Open and edit"},
		{"Space", "Open, stay here"},
		{"e", "Go to editor"},
		{".", "Show or hide dotfiles"},
		{"q", "Close"},
	}
	keySt := lipgloss.NewStyle().Background(p.menuBg).Foreground(p.fg).Bold(true).Width(11)
	descSt := lipgloss.NewStyle().Background(p.menuBg).Foreground(p.dim).Width(26)
	var lines []string
	for _, k := range keys {
		lines = append(lines, keySt.Render(" "+k[0])+descSt.Render(k[1]))
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.menuBorder).
		BorderBackground(p.bg).
		Render(strings.Join(lines, "\n"))
}

// ancestor returns the folder at depth k that holds path. Depth 0 is a
// folder directly under root.
func ancestor(root, path string, k int) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return ""
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if k >= len(parts)-1 {
		return ""
	}
	return filepath.Join(append([]string{root}, parts[:k+1]...)...)
}

func parentOf(path string) string { return filepath.Dir(path) }

func contextWithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), _commandTimeout)
}
