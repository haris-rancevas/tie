package app

import (
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/theme"
)

const closeAreaWidth = 4

type tabArea struct{ start, end int }

func (a tabArea) contains(x int) bool { return x >= a.start && x < a.end }

func (a tabArea) isCloseArea(x int) bool { return x >= a.end-closeAreaWidth }

func (m *Model) tabBar() string {
	width := m.w - m.editorX()
	labels := make([]string, len(m.tabs))
	for i := range m.tabs {
		labels[i] = m.tabLabel(i)
	}
	m.tabAreas = make([]tabArea, len(m.tabs))
	var bar strings.Builder
	x := 0
	for i := firstVisibleTab(labels, m.active, width); i < len(labels) && x+lipgloss.Width(labels[i]) <= width; i++ {
		w := lipgloss.Width(labels[i])
		m.tabAreas[i] = tabArea{x, x + w}
		bar.WriteString(labels[i])
		x += w
	}
	return bar.String() + theme.TabBar.Render(strings.Repeat(" ", width-x))
}

func (m *Model) tabLabel(i int) string {
	t := m.tabs[i]
	style, bg := m.tabStyle(i)
	icon := icons.For(t.Path, false, false).Render(bg)
	name := style.Render(" " + filepath.Base(t.Path) + unsavedMark(t.Buf.Dirty) + "  ")
	return style.Render("  ") + icon + name + m.closeMark(i, style) + style.Render("  ")
}

func (m *Model) tabStyle(i int) (lipgloss.Style, lipgloss.TerminalColor) {
	switch {
	case i == m.active:
		return theme.TabActive, theme.Bg
	case i == m.tabHover:
		return theme.TabHover, theme.CursorRow
	default:
		return theme.Tab, theme.PanelBg
	}
}

func (m *Model) closeMark(i int, style lipgloss.Style) string {
	switch {
	case i == m.tabHover:
		return style.Foreground(theme.ErrorFg).Bold(true).Render("✕")
	default:
		return style.Render("×")
	}
}

func firstVisibleTab(labels []string, active, width int) int {
	first, used := active, lipgloss.Width(labels[active])
	for first > 0 && used+lipgloss.Width(labels[first-1]) <= width {
		first--
		used += lipgloss.Width(labels[first])
	}
	return first
}

func (m *Model) tabAt(screenX int) (int, bool) {
	x := screenX - m.editorX()
	for i, area := range m.tabAreas {
		if area.contains(x) {
			return i, true
		}
	}
	return -1, false
}

func (m *Model) tabMouse(msg tea.MouseMsg, pending string) {
	i, onTab := m.tabAt(msg.X)
	m.tabHover = i
	if !onTab || !isClick(msg) {
		return
	}
	switch {
	case msg.Button == tea.MouseButtonMiddle, m.tabAreas[i].isCloseArea(msg.X - m.editorX()):
		m.closeTab(i, pending)
	case msg.Button == tea.MouseButtonLeft:
		m.active, m.draggedTab = i, i
		m.setFocus(focusEditor)
	}
}

func (m *Model) dragTab(msg tea.MouseMsg) {
	if msg.Action == tea.MouseActionRelease {
		m.draggedTab = -1
		return
	}
	if target, onTab := m.tabAt(msg.X); onTab && target != m.draggedTab {
		m.moveTab(m.draggedTab, target)
	}
}

func (m *Model) moveTab(from, to int) {
	tab := m.tabs[from]
	m.tabs = slices.Insert(slices.Delete(m.tabs, from, from+1), to, tab)
	m.active, m.draggedTab = to, to
}

func unsavedMark(dirty bool) string {
	if dirty {
		return "*"
	}
	return ""
}
