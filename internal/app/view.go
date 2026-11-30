package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/internal/theme"
)

func (m *Model) View() string {
	if m.w == 0 {
		return ""
	}
	bodyH := m.bodyHeight()
	sidebar := lipgloss.NewStyle().
		Width(m.sidebarWidth()).Height(bodyH).MaxHeight(bodyH).PaddingLeft(sidebarPadding).
		Render(m.sidebarView(bodyH))
	main := lipgloss.NewStyle().Width(m.w - m.editorX()).Height(bodyH).MaxWidth(m.w - m.editorX()).MaxHeight(bodyH).
		Render(m.mainView(bodyH))
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, m.resizeHandle(bodyH), main)
	return theme.PaintBackground(m.withOverlay(lipgloss.JoinVertical(lipgloss.Left, m.menuBarView(), "", body, "", m.statusView())))
}

func (m *Model) withOverlay(screen string) string {
	switch {
	case m.menu != nil:
		return overlay(screen, m.menu.View(), m.menu.X, m.menu.Y)
	case m.palette != nil:
		return m.placePalette(screen)
	case m.hover.popup != "":
		return m.placePopup(screen)
	default:
		return screen
	}
}

func (m *Model) mainView(bodyH int) string {
	e := m.activeEditor()
	if e == nil {
		return emptyState(m.w-m.editorX(), bodyH)
	}
	if p := m.preview(e); p != nil {
		return p.view(e, m.w-m.editorX(), bodyH)
	}
	return e.View(m.focus != focusTree)
}

func (m *Model) statusView() string {
	if m.prompt != nil {
		return m.prompt.View(m.w)
	}
	if m.focus == focusFind {
		return m.findPromptView()
	}
	return m.statusBarView()
}

func (m *Model) findPromptView() string {
	count := m.activeEditor().Buf.CountMatches(m.find)
	text := fmt.Sprintf(" Find: %s█   %d %s", m.find, count, plural(count, "match", "matches"))
	return theme.Prompt.Width(m.w).MaxWidth(m.w).Render(text)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func emptyState(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, theme.Gutter.Render("Nothing here"))
}

func (m *Model) sectionLabel(title string, width int) string {
	rule := strings.Repeat("─", max(0, width-lipgloss.Width(title)-1))
	return lipgloss.NewStyle().Foreground(theme.Muted).Render(title) + " " + lipgloss.NewStyle().Foreground(theme.Border).Render(rule)
}

func (m *Model) sidebarView(bodyH int) string {
	width := m.sidebarWidth() - sidebarPadding
	if m.settings != nil {
		return m.sectionLabel("Settings", width) + "\n" + m.settings.View(width, bodyH-1, m.focus == focusTree)
	}
	return m.sectionLabel("Files", width) + "\n" + m.tree.View(m.focus == focusTree)
}

func (m *Model) resizeHandle(height int) string {
	color := theme.Border
	if m.gapHover || m.sidebarDrag >= 0 {
		color = theme.Accent
	}
	line := " " + lipgloss.NewStyle().Foreground(color).Render("│") + " "
	return strings.TrimSuffix(strings.Repeat(line+"\n", height), "\n")
}
