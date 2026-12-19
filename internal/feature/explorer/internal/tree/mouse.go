package tree

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

func (m *Model) mouse(msg tea.MouseMsg) tea.Msg {
	if m.Editing() && ui.IsClick(msg) {
		return m.clickWhileEditing(m.tree.nodeAt(msg.Y))
	}

	m.stopDragOn(msg)

	if m.tree.dragging() && !ui.IsWheel(msg) {
		m.tree.dragOver(msg.Y)
		m.tree.hover = m.tree.nodeAt(msg.Y)

		return m.dropOnRelease(msg)
	}

	return m.point(msg)
}

func (m *Model) away(msg tea.MouseMsg) tea.Msg {
	if m.Editing() && ui.IsClick(msg) {
		return m.finishEdit(true)
	}

	m.stopDragOn(msg)
	m.tree.hover, m.tree.pointed = noRow, false

	if m.tree.dragging() && !ui.IsWheel(msg) {
		m.tree.dragAway()

		return m.dropOnRelease(msg)
	}

	return nil
}

func (m *Model) stopDragOn(msg tea.MouseMsg) {
	if ui.IsClick(msg) || ui.IsPointerMove(msg) {
		m.tree.stopDrag()
	}
}

func (m *Model) point(msg tea.MouseMsg) tea.Msg {
	m.tree.hover, m.tree.pointed = m.tree.nodeAt(msg.Y), true

	switch {
	case ui.IsWheel(msg):
		m.tree.scroll(ui.WheelDelta(msg))
	case ui.IsClick(msg) && msg.Button == tea.MouseButtonRight:
		return m.itemMenu(msg)
	case ui.IsLeftClick(msg):
		m.tree.startDrag(m.tree.nodeAt(msg.Y))
	}

	return nil
}

// clickWhileEditing keeps the edit going on its own row and commits it anywhere else.
func (m *Model) clickWhileEditing(row int) tea.Msg {
	if row >= 0 && m.tree.editing(m.tree.nodes[row]) {
		return nil
	}

	return m.finishEdit(true)
}

func (m *Model) itemMenu(msg tea.MouseMsg) tea.Msg {
	i := m.tree.nodeAt(msg.Y)

	if i < 0 {
		return Menu{Items: m.cfg.Menus.ExplorerEmpty, Target: m.tree.root, X: msg.X, Y: msg.Y}
	}

	m.tree.cursor = i

	return Menu{Items: m.cfg.Menus.ExplorerItem, Target: m.tree.nodes[i].Path, X: msg.X, Y: msg.Y}
}

func (m *Model) dropOnRelease(msg tea.MouseMsg) tea.Msg {
	if msg.Action != tea.MouseActionRelease {
		return nil
	}

	if m.tree.stillOnOrigin() {
		m.tree.stopDrag()

		return m.clickRow(msg.Y)
	}

	if move, dropped := m.tree.drop(); dropped {
		return m.moveItem(move, false)
	}

	return nil
}

func (m *Model) clickRow(row int) tea.Msg {
	node := m.tree.nodeAt(row)
	double := m.clicks.Register(node, time.Now(), m.cfg.Settings.MultiClick())

	return openFile(m.tree.activate(node), !double)
}
