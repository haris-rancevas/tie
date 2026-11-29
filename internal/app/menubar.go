package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/theme"
)

const menuBarHeight = 1

func (m *Model) menuBarView() string {
	var bar strings.Builder
	m.menuTitleAreas = make([]tabArea, len(m.cfg.Menus.MenuBar))
	x := 0
	for i, menu := range m.cfg.Menus.MenuBar {
		label := m.menuTitleStyle(i).Render(" " + menu.Title + " ")
		m.menuTitleAreas[i] = tabArea{x, x + lipgloss.Width(label)}
		bar.WriteString(label)
		x += lipgloss.Width(label)
	}
	return bar.String() + theme.TabBar.Render(strings.Repeat(" ", max(0, m.w-x)))
}

func (m *Model) menuTitleStyle(i int) lipgloss.Style {
	if i == m.openMenuTitle {
		return theme.TreeSel
	}
	return theme.Tab.Foreground(theme.Fg)
}

func (m *Model) menuTitleAt(x int) (int, bool) {
	for i, area := range m.menuTitleAreas {
		if area.contains(x) {
			return i, true
		}
	}
	return -1, false
}

func (m *Model) menuBarMouse(msg tea.MouseMsg) {
	if i, onTitle := m.menuTitleAt(msg.X); onTitle && isLeftClick(msg) {
		m.openMenuBar(i)
	}
}

func (m *Model) openMenuBar(i int) {
	m.openMenu(m.cfg.Menus.MenuBar[i].Items, m.tree.CurrentPath(), m.menuTitleAreas[i].start, menuBarHeight)
	m.openMenuTitle = i
}

func (m *Model) isMenuBarClick(msg tea.MouseMsg) bool {
	return msg.Y < menuBarHeight && isLeftClick(msg)
}

func (m *Model) switchMenuBar(msg tea.MouseMsg) {
	previous := m.openMenuTitle
	m.menu, m.openMenuTitle = nil, -1
	if i, onTitle := m.menuTitleAt(msg.X); onTitle && i != previous {
		m.openMenuBar(i)
	}
}
