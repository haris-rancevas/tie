package app

import (
	_ "embed"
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
		Width(m.sidebarWidth()).Height(bodyH).MaxHeight(bodyH).
		BorderRight(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(theme.Border).
		Render(m.tree.View(m.focus == focusTree))
	main := lipgloss.NewStyle().Width(m.w - m.editorX()).Height(bodyH).MaxWidth(m.w - m.editorX()).MaxHeight(bodyH).
		Render(m.mainView(bodyH))
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	return m.withOverlay(lipgloss.JoinVertical(lipgloss.Left, m.menuBarView(), body, m.statusView()))
}

func (m *Model) withOverlay(screen string) string {
	switch {
	case m.settings != nil:
		return m.placeSettings(screen)
	case m.menu != nil:
		return overlay(screen, m.menu.View(), m.menu.X, m.menu.Y)
	case m.hover.popup != "":
		return m.placePopup(screen)
	default:
		return screen
	}
}

func (m *Model) mainView(bodyH int) string {
	e := m.activeEditor()
	if e == nil {
		m.tabAreas = nil
		return emptyState(m.w-m.editorX(), bodyH)
	}
	return m.tabBar() + "\n" + e.View(m.focus != focusTree)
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

//go:embed art/desert.txt
var desert string

func emptyState(width, height int) string {
	title := theme.Dir.Render("Nothing here")
	art := theme.Artwork.Render(strings.TrimRight(desert, "\n"))
	content := art + "\n\n" + title
	if lipgloss.Width(art) > width || lipgloss.Height(content) > height {
		content = title
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
}
