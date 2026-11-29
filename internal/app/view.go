package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/theme"
)

const help = "^F find  ^S save  ^B tree  ^] tab  ^W close  ^Q quit"

func (m *Model) View() string {
	if m.w == 0 {
		return ""
	}
	bodyH := m.h - 1
	sidebar := lipgloss.NewStyle().
		Width(sidebarW).Height(bodyH).MaxHeight(bodyH).
		BorderRight(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(theme.Border).
		Render(m.tree.View(m.focus == focusTree))
	main := lipgloss.NewStyle().Width(m.w - editorX).Height(bodyH).MaxWidth(m.w - editorX).MaxHeight(bodyH).
		Render(m.mainView(bodyH))
	screen := lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main), m.statusView())
	if m.hover.popup != "" {
		return m.placePopup(screen)
	}
	return screen
}

func (m *Model) mainView(bodyH int) string {
	e := m.ed()
	if e == nil {
		m.tabHits = nil
		return lipgloss.Place(m.w-editorX, bodyH, lipgloss.Center, lipgloss.Center,
			theme.Gutter.Render("No file open\n\nClick a file in the explorer\n\n"+help))
	}
	return m.tabBar() + "\n" + e.View(m.focus != focusTree)
}

// tabBar renders tabs, scrolled so the active one is visible, and records click areas.
func (m *Model) tabBar() string {
	width := m.w - editorX
	labels := make([]string, len(m.tabs))
	for i, t := range m.tabs {
		style := theme.Tab
		var bg lipgloss.TerminalColor = theme.PanelBg
		if i == m.active {
			style, bg = theme.TabActive, theme.Bg
		}
		mark := "×"
		if t.Buf.Dirty {
			mark = "●"
		}
		ic := icons.For(t.Path, false, false)
		labels[i] = style.Render(" ") + ic.Render(bg) + style.Render(" "+filepath.Base(t.Path)+" "+mark+" ")
	}
	first, total := 0, 0
	for i := 0; i <= m.active; i++ {
		total += lipgloss.Width(labels[i])
	}
	for total > width && first < m.active {
		total -= lipgloss.Width(labels[first])
		first++
	}
	m.tabHits = make([]span, len(m.tabs))
	var b strings.Builder
	x := 0
	for i := first; i < len(labels); i++ {
		w := lipgloss.Width(labels[i])
		if x+w > width { // never wrap; the bar scrolls to keep the active tab (ctrl+]) visible
			break
		}
		m.tabHits[i] = span{x, x + w}
		b.WriteString(labels[i])
		x += w
	}
	return b.String() + theme.TabBar.Render(strings.Repeat(" ", width-x))
}

func (m *Model) statusView() string {
	if m.focus == focusFind {
		n := 0
		for row := range m.ed().Buf.Lines {
			n += len(m.ed().Buf.MatchesInLine(row, m.find))
		}
		plural := "es"
		if n == 1 {
			plural = ""
		}
		text := fmt.Sprintf(" Find: %s█   %d match%s   enter/↓ next  ↑ prev  esc close", m.find, n, plural)
		return theme.Prompt.Width(m.w).MaxWidth(m.w).Render(text)
	}
	left := theme.Status.Render(" IDE ")
	if e := m.ed(); e != nil {
		dirty := ""
		if e.Buf.Dirty {
			dirty = " ●"
		}
		c := e.Buf.Cursor
		left += theme.StatusMuted.Render(fmt.Sprintf(" %s%s  Ln %d, Col %d ", m.rel(e.Path), dirty, c.Row+1, c.Col+1))
	}
	if message := m.statusMessage(); message != "" {
		left += theme.StatusMuted.Render(" " + message + " ")
	}
	right := theme.StatusMuted.Render(help + " ")
	gap := max(0, m.w-lipgloss.Width(left)-lipgloss.Width(right))
	return lipgloss.NewStyle().MaxWidth(m.w).Render(left + theme.StatusMuted.Render(strings.Repeat(" ", gap)) + right)
}

func (m *Model) statusMessage() string {
	if m.status != "" {
		return m.status
	}
	if e := m.ed(); e != nil {
		if d, ok := e.DiagAt(e.Buf.Cursor.Row); ok {
			return d.Message
		}
	}
	return ""
}
