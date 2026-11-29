package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
)

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	pending := m.confirm
	m.confirm = ""
	if m.focus == focusFind {
		m.findKey(msg)
		return nil
	}
	e := m.ed()
	switch msg.String() {
	case "ctrl+q":
		if m.guard(m.anyDirty(), "quit", pending, "unsaved changes — press ctrl+q again to quit") {
			return tea.Quit
		}
	case "ctrl+s":
		m.save()
	case "ctrl+b":
		if m.focus == focusTree {
			m.setFocus(focusEditor)
		} else {
			m.setFocus(focusTree)
		}
	case "ctrl+]":
		if e != nil {
			m.active = (m.active + 1) % len(m.tabs)
		}
	case "ctrl+w":
		if e != nil {
			m.closeTab(m.active, pending)
		}
	case "ctrl+f":
		if e != nil {
			m.focus, m.find = focusFind, e.Buf.SelectedText()
			e.Query = m.find
		}
	case "ctrl+c", "ctrl+x":
		if e != nil {
			m.copy(e, msg.String() == "ctrl+x")
		}
	case "ctrl+v":
		if e != nil && m.focus == focusEditor {
			if s, err := m.clip.ReadAll(); err != nil {
				m.status = "paste failed: " + err.Error()
			} else {
				e.Buf.Insert(s)
			}
		}
	default:
		if m.focus == focusTree {
			if path := m.tree.Key(msg.String()); path != "" {
				m.Open(path)
			} else if msg.Type == tea.KeyEsc {
				m.setFocus(focusEditor)
			}
		} else {
			e.Key(msg)
		}
	}
	return nil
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

func (m *Model) mouse(msg tea.MouseMsg) {
	e := m.ed()
	if e != nil && e.Dragging() { // the drag owns motion/release wherever the pointer goes
		e.Mouse(m.local(msg))
		return
	}
	press := msg.Action == tea.MouseActionPress && !isWheel(msg)
	pending := ""
	if press {
		pending, m.confirm = m.confirm, ""
	}
	m.tree.Hover = -1
	switch {
	case msg.Y >= m.h-1: // status bar
	case msg.X < sidebarW:
		m.tree.Hover = m.tree.NodeAt(msg.Y)
		if isWheel(msg) {
			m.tree.Scroll(wheelDelta(msg))
		} else if press && msg.Button == tea.MouseButtonLeft {
			m.setFocus(focusTree)
			if path := m.tree.Activate(m.tree.NodeAt(msg.Y)); path != "" {
				m.Open(path)
			}
		}
	case msg.Y == 0:
		if press {
			m.tabClick(msg, pending)
		}
	case e != nil:
		e.Mouse(m.local(msg))
		if press {
			m.setFocus(focusEditor)
		}
	}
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
