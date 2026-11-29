package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
)

// command runs a global shortcut. e is the active editor (nil when no file is open).
type command func(m *Model, e *editor.Model, pending string) tea.Cmd

// withEditor skips a command when no file is open.
func withEditor(f func(m *Model, e *editor.Model) tea.Cmd) command {
	return func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e == nil {
			return nil
		}
		return f(m, e)
	}
}

var commands = map[string]command{
	"ctrl+q": func(m *Model, _ *editor.Model, pending string) tea.Cmd {
		if m.guard(m.anyDirty(), "quit", pending, "unsaved changes — press ctrl+q again to quit") {
			return tea.Quit
		}
		return nil
	},
	"ctrl+w": func(m *Model, e *editor.Model, pending string) tea.Cmd {
		if e != nil {
			m.closeTab(m.active, pending)
		}
		return nil
	},
	"ctrl+s": withEditor(func(m *Model, _ *editor.Model) tea.Cmd { m.save(); return nil }),
	"ctrl+b": func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.setFocus(map[focus]focus{focusTree: focusEditor}[m.focus]) // tree -> editor, anything else -> tree
		return nil
	},
	"ctrl+]": withEditor(func(m *Model, _ *editor.Model) tea.Cmd { m.active = (m.active + 1) % len(m.tabs); return nil }),
	"ctrl+f": withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		m.focus, m.find = focusFind, e.Buf.SelectedText()
		e.Query = m.find
		return nil
	}),
	"ctrl+c": withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, false); return nil }),
	"ctrl+x": withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, true); return nil }),
	"ctrl+v": withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.paste(e); return nil }),
	"ctrl+k": withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.hoverCursor() }),
	"f12":    withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.definition(e, e.Buf.Cursor) }),
}

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	pending := m.confirm
	m.confirm = ""
	m.clearHover()
	if m.focus == focusFind {
		m.findKey(msg)
		return nil
	}
	if cmd, ok := commands[msg.String()]; ok {
		return cmd(m, m.ed(), pending)
	}
	if m.focus == focusTree {
		return m.treeKey(msg)
	}
	m.ed().Key(msg) // focusEditor implies a file is open (setFocus)
	return nil
}

func (m *Model) treeKey(msg tea.KeyMsg) tea.Cmd {
	if path := m.tree.Key(msg.String()); path != "" {
		return m.Open(path)
	}
	if msg.Type == tea.KeyEsc {
		m.setFocus(focusEditor)
	}
	return nil
}

func (m *Model) paste(e *editor.Model) {
	s, err := m.clip.ReadAll()
	if err != nil {
		m.status = "paste failed: " + err.Error()
		return
	}
	e.Buf.Insert(s)
}

func (m *Model) copy(ed *editor.Model, cut bool) {
	s := ed.Buf.SelectedText()
	if s == "" {
		return
	}
	if err := m.clip.WriteAll(s); err != nil {
		m.status = "copy failed: " + err.Error()
		return
	}
	if cut {
		ed.Buf.DeleteSelection()
	}
}

func (m *Model) findKey(msg tea.KeyMsg) {
	e := m.ed()
	switch msg.Type {
	case tea.KeyEsc:
		e.Query, m.find = "", ""
		m.setFocus(focusEditor)
		return
	case tea.KeyEnter, tea.KeyDown:
		e.FindNext(m.find, false)
		return
	case tea.KeyUp:
		e.FindNext(m.find, true)
		return
	case tea.KeyBackspace:
		if r := []rune(m.find); len(r) > 0 {
			m.find = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.find += string(msg.Runes)
	}
	e.Query = m.find
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	e := m.ed()
	if e != nil && e.Dragging() { // the drag owns motion/release wherever the pointer goes
		e.Mouse(m.local(msg))
		return nil
	}
	press := msg.Action == tea.MouseActionPress && !isWheel(msg)
	pending := ""
	if press {
		pending, m.confirm = m.confirm, ""
	}
	m.tree.Hover = -1
	switch {
	case msg.Y >= m.h-1: // status bar
		m.clearHover()
	case msg.X < sidebarW:
		m.clearHover()
		return m.treeMouse(msg, press)
	case msg.Y == 0:
		m.clearHover()
		if press {
			m.tabClick(msg, pending)
		}
	case e != nil:
		return m.editorMouse(e, msg, press)
	}
	return nil
}

func (m *Model) treeMouse(msg tea.MouseMsg, press bool) tea.Cmd {
	m.tree.Hover = m.tree.NodeAt(msg.Y)
	if isWheel(msg) {
		m.tree.Scroll(wheelDelta(msg))
	} else if press && msg.Button == tea.MouseButtonLeft {
		m.setFocus(focusTree)
		if path := m.tree.Activate(m.tree.NodeAt(msg.Y)); path != "" {
			return m.Open(path)
		}
	}
	return nil
}

func (m *Model) editorMouse(e *editor.Model, msg tea.MouseMsg, press bool) tea.Cmd {
	local := m.local(msg)
	p, onText := e.TextPosAt(local.X, local.Y)
	switch {
	case press && msg.Button == tea.MouseButtonLeft && (msg.Ctrl || msg.Alt) && onText:
		m.clearHover()
		e.GoTo(p)
		m.setFocus(focusEditor)
		return m.definition(e, p)
	case msg.Action == tea.MouseActionMotion && msg.Button == tea.MouseButtonNone:
		if onText {
			return m.hoverAt(e, p, msg.X, msg.Y)
		}
		m.clearHover()
		return nil
	}
	m.clearHover()
	e.Mouse(local)
	if press {
		m.setFocus(focusEditor)
	}
	return nil
}

func (m *Model) local(msg tea.MouseMsg) tea.MouseMsg {
	msg.X -= editorX
	msg.Y--
	return msg
}

func (m *Model) tabClick(msg tea.MouseMsg, pending string) {
	x := msg.X - editorX
	for i, h := range m.tabHits {
		if x < h.x0 || x >= h.x1 {
			continue
		}
		switch {
		case msg.Button == tea.MouseButtonMiddle || (msg.Button == tea.MouseButtonLeft && x >= h.x1-3):
			m.closeTab(i, pending)
		case msg.Button == tea.MouseButtonLeft:
			m.active = i
			m.setFocus(focusEditor)
		}
		return
	}
}

func isWheel(msg tea.MouseMsg) bool {
	return msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelDown
}

func wheelDelta(msg tea.MouseMsg) int {
	if msg.Button == tea.MouseButtonWheelUp {
		return -3
	}
	return 3
}
