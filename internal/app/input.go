package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/editor"
)

type command func(m *Model, e *editor.Model, pending string) tea.Cmd

func withEditor(f func(m *Model, e *editor.Model) tea.Cmd) command {
	return func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e == nil {
			return nil
		}
		return f(m, e)
	}
}

var commands = map[string]command{
	"quit": func(m *Model, _ *editor.Model, pending string) tea.Cmd {
		if m.guard(m.anyDirty(), "quit", pending, "unsaved changes — press ctrl+q again to quit") {
			return tea.Quit
		}
		return nil
	},
	"closeTab": func(m *Model, e *editor.Model, pending string) tea.Cmd {
		if e != nil {
			m.closeTab(m.active, pending)
		}
		return nil
	},
	"save":       withEditor(func(m *Model, _ *editor.Model) tea.Cmd { m.save(); return nil }),
	"toggleTree": withEditor(func(m *Model, _ *editor.Model) tea.Cmd { m.toggleTreeFocus(); return nil }),
	"nextTab":    withEditor(func(m *Model, _ *editor.Model) tea.Cmd { m.active = (m.active + 1) % len(m.tabs); return nil }),
	"find": withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		m.focus, m.find = focusFind, e.Buf.SelectedText()
		e.Query = m.find
		return nil
	}),
	"copy":           withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, false); return nil }),
	"cut":            withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, true); return nil }),
	"paste":          withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.paste(e); return nil }),
	"hover":          withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.hoverCursor() }),
	"settings":       func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openSettings() },
	"goToDefinition": withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.definition(e, e.Buf.Cursor) }),
}

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	pending := m.awaitingConfirmation
	m.awaitingConfirmation = ""
	m.clearHover()
	if m.focus == focusFind {
		m.findKey(msg)
		return nil
	}
	if cmd, ok := commands[m.cfg.Keymap.Global[msg.String()]]; ok {
		return cmd(m, m.activeEditor(), pending)
	}
	if m.focus == focusTree {
		return m.treeKey(msg)
	}
	m.activeEditor().Key(msg)
	return nil
}

func (m *Model) treeKey(msg tea.KeyMsg) tea.Cmd {
	if m.cfg.Keymap.Tree[msg.String()] == "focusEditor" {
		m.setFocus(focusEditor)
		return nil
	}
	if path := m.tree.Key(msg.String()); path != "" {
		return m.Open(path)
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
	e := m.activeEditor()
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

type region int

const (
	regionStatusBar region = iota
	regionTree
	regionTabBar
	regionEditor
	regionEmpty
)

func (m *Model) regionAt(x, y int) region {
	switch {
	case y >= m.h-1:
		return regionStatusBar
	case x < m.sidebarWidth():
		return regionTree
	case y == 0:
		return regionTabBar
	case m.activeEditor() != nil:
		return regionEditor
	default:
		return regionEmpty
	}
}

func isClick(msg tea.MouseMsg) bool {
	return msg.Action == tea.MouseActionPress && !isWheel(msg)
}

func isLeftClick(msg tea.MouseMsg) bool {
	return isClick(msg) && msg.Button == tea.MouseButtonLeft
}

func isDefinitionClick(msg tea.MouseMsg) bool {
	return isLeftClick(msg) && (msg.Ctrl || msg.Alt)
}

func isPointerMove(msg tea.MouseMsg) bool {
	return msg.Action == tea.MouseActionMotion && msg.Button == tea.MouseButtonNone
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	if m.continueDrag(msg) {
		return nil
	}
	pending := m.takePendingConfirmation(msg)
	m.tree.Hover, m.tabHover = -1, -1
	where := m.regionAt(msg.X, msg.Y)
	if where != regionEditor {
		m.clearHover()
	}
	return m.routeMouse(where, msg, pending)
}

func (m *Model) continueDrag(msg tea.MouseMsg) bool {
	e := m.activeEditor()
	switch {
	case isClick(msg):
		m.draggedTab = -1
		return false
	case m.draggedTab >= 0:
		m.dragTab(msg)
		return true
	case e != nil && e.Dragging():
		e.Mouse(m.local(msg))
		return true
	default:
		return false
	}
}

func (m *Model) takePendingConfirmation(msg tea.MouseMsg) string {
	if !isClick(msg) {
		return ""
	}
	pending := m.awaitingConfirmation
	m.awaitingConfirmation = ""
	return pending
}

func (m *Model) routeMouse(where region, msg tea.MouseMsg, pending string) tea.Cmd {
	switch where {
	case regionStatusBar:
		return m.statusBarMouse(msg)
	case regionTree:
		return m.treeMouse(msg)
	case regionTabBar:
		m.tabMouse(msg, pending)
	case regionEditor:
		return m.editorMouse(m.activeEditor(), msg)
	}
	return nil
}

func (m *Model) statusBarMouse(msg tea.MouseMsg) tea.Cmd {
	if m.isGearClick(msg) {
		return m.openSettings()
	}
	return nil
}

func (m *Model) treeMouse(msg tea.MouseMsg) tea.Cmd {
	m.tree.Hover = m.tree.NodeAt(msg.Y)
	if isWheel(msg) {
		m.tree.Scroll(wheelDelta(msg))
		return nil
	}
	if !isLeftClick(msg) {
		return nil
	}
	m.setFocus(focusTree)
	if path := m.tree.Activate(m.tree.NodeAt(msg.Y)); path != "" {
		return m.Open(path)
	}
	return nil
}

func (m *Model) editorMouse(e *editor.Model, msg tea.MouseMsg) tea.Cmd {
	local := m.local(msg)
	p, onText := e.TextPosAt(local.X, local.Y)
	if isPointerMove(msg) && onText {
		return m.hoverAt(e, p, msg.X, msg.Y)
	}
	m.clearHover()
	if isDefinitionClick(msg) && onText {
		return m.jumpToDefinitionFromClick(e, p)
	}
	if !isPointerMove(msg) {
		e.Mouse(local)
	}
	if isClick(msg) {
		m.setFocus(focusEditor)
	}
	return nil
}

func (m *Model) jumpToDefinitionFromClick(e *editor.Model, p buffer.Pos) tea.Cmd {
	e.GoTo(p)
	m.setFocus(focusEditor)
	return m.definition(e, p)
}

func (m *Model) local(msg tea.MouseMsg) tea.MouseMsg {
	msg.X -= m.editorX()
	msg.Y--
	return msg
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

func (m *Model) toggleTreeFocus() {
	if m.focus == focusTree {
		m.setFocus(focusEditor)
	} else {
		m.setFocus(focusTree)
	}
}
