package app

import (
	"path/filepath"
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
	crumb := m.breadcrumb()
	fill := max(0, m.w-x-lipgloss.Width(crumb)-2)
	return bar.String() + theme.TabBar.Render(" ") + theme.Diagonals.Render(strings.Repeat("╱", fill)) + theme.TabBar.Render(" ") + crumb
}

func (m *Model) breadcrumb() string {
	e := m.activeEditor()
	if e == nil {
		return ""
	}
	parts := strings.Split(filepath.ToSlash(m.rel(e.Path)), "/")
	return theme.TabBar.Foreground(theme.Muted).Render(strings.Join(parts, " › ") + " ")
}

func (m *Model) menuTitleStyle(i int) lipgloss.Style {
	switch i {
	case m.openMenuTitle:
		return theme.TreeSel
	case m.menuHover:
		return theme.TreeHover.Foreground(theme.Fg)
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
	i, onTitle := m.menuTitleAt(msg.X)
	m.menuHover = i
	if onTitle && isLeftClick(msg) {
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
