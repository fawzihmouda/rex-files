package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) key(msg tea.KeyPressMsg) tea.Cmd {
	k := msg.String()
	if m.help {
		m.help = false
		return nil
	}

	r, ok := m.current()
	switch k {
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup", "ctrl+b":
		m.move(-m.listHeight())
	case "pgdown", "ctrl+f":
		m.move(m.listHeight())
	case "home", "g":
		m.move(-len(m.rows))
	case "end", "G":
		m.move(len(m.rows))
	case "left", "h":
		if ok && r.Dir && r.Expanded {
			m.expand(r.Path, false)
		} else if i := m.index(parentOf(r.Path)); ok && i >= 0 {
			m.selected = m.rows[i].Path
			m.scrollToSelected()
		}
	case "right", "l":
		switch {
		case ok && r.Dir && !r.Expanded:
			m.expand(r.Path, true)
		case ok && r.Dir:
			m.move(1)
		case ok:
			return m.openFile(r.Path, false)
		}
	case "enter":
		if ok {
			return m.activate(r, true)
		}
	case "space":
		if ok {
			return m.activate(r, false)
		}
	case ".":
		return m.toggleDotfiles()
	case "e":
		return m.focusEditor()
	case "?":
		m.help = true
	case "q", "ctrl+c":
		return tea.Quit
	}
	return nil
}

func (m *Model) focusEditor() tea.Cmd {
	ed := m.o.Editor
	return func() tea.Msg {
		ctx, cancel := contextWithTimeout()
		defer cancel()
		if err := ed.Focus(ctx); err != nil {
			return doneMsg{err: err}
		}
		return nil
	}
}

func (m *Model) click(mo tea.Mouse) tea.Cmd {
	if m.help {
		m.help = false
		return nil
	}
	if mo.Button != tea.MouseLeft || mo.Y < _listTop || mo.Y >= _listTop+m.listHeight() {
		return nil
	}
	i := m.offset + mo.Y - _listTop
	if i >= len(m.rows) {
		return nil
	}
	r := m.rows[i]
	m.selected = r.Path
	double := r.Path == m.lastClickRow && time.Since(m.lastClick) < _doubleClick
	m.lastClick, m.lastClickRow = time.Now(), r.Path
	if r.Dir {
		if !double {
			m.expand(r.Path, !r.Expanded)
		}
		return nil
	}
	return m.openFile(r.Path, double)
}

func (m *Model) wheel(mo tea.Mouse) {
	switch mo.Button {
	case tea.MouseWheelUp:
		m.offset = max(m.offset-_scrollStep, 0)
	case tea.MouseWheelDown:
		m.offset = min(m.offset+_scrollStep, max(len(m.rows)-m.listHeight(), 0))
	}
}

func (m *Model) motion(mo tea.Mouse) {
	m.hoverRow = -1
	if mo.Y >= _listTop && mo.Y < _listTop+m.listHeight() {
		if i := m.offset + mo.Y - _listTop; i < len(m.rows) {
			m.hoverRow = i
		}
	}
}
