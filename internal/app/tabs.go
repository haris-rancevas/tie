package app

import (
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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
	return bar.String() + strings.Repeat(" ", width-x) + "\n" + m.accentBar(width)
}

func (m *Model) accentBar(width int) string {
	active := m.tabAreas[m.active]
	nameWidth := active.end - active.start - closeAreaWidth
	return strings.Repeat(" ", active.start) +
		lipgloss.NewStyle().Foreground(theme.Accent).Render(strings.Repeat("━", nameWidth)) +
		strings.Repeat(" ", max(0, width-active.start-nameWidth))
}

func (m *Model) tabLabel(i int) string {
	t := m.tabs[i]
	name := m.tabStyle(i).Render(filepath.Base(t.Path) + unsavedMark(t.Buf.Dirty))
	return " " + name + " " + m.closeMark(i) + "  "
}

func (m *Model) tabStyle(i int) lipgloss.Style {
	switch {
	case i == m.active:
		return theme.TabActive
	case i == m.tabHover:
		return theme.TabHover
	default:
		return theme.Tab
	}
}

func (m *Model) closeMark(i int) string {
	if i == m.tabHover {
		return lipgloss.NewStyle().Foreground(theme.ErrorFg).Bold(true).Render("✕")
	}
	return theme.Tab.Render("×")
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
