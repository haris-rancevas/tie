package app

import (
	"fmt"
	"ide/internal/ui"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/icons"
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
	gap := lipgloss.NewStyle().Width(paneGap).Height(bodyH).Render("")
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, gap, main)
	screen := lipgloss.JoinVertical(lipgloss.Left, m.menuBarView(), "", body, "", m.statusView())
	return theme.PaintBackground(m.withOverlay(ui.Overlay(screen, m.resizeHandle(), m.handleX(), m.handleTop())) + ansi.SetPointerShape(m.pointer))
}

func (m *Model) withOverlay(screen string) string {
	switch {
	case m.menu != nil:
		return ui.Overlay(screen, m.menu.View(), m.menu.X, m.menu.Y)
	case m.palette != nil:
		return m.placePalette(screen)
	case m.lsp.HasPopup():
		return m.lsp.PlacePopup(screen, m.w, menuBarHeight, m.h-1-footerGap)
	default:
		return screen
	}
}

func (m *Model) mainView(bodyH int) string {
	if m.settings != nil {
		return lipgloss.NewStyle().PaddingLeft(sidebarPadding).Render(m.settings.View(m.w-m.editorX()-sidebarPadding, bodyH, true))
	}
	e := m.activeEditor()
	if e == nil {
		return emptyState(m.w-m.editorX(), bodyH)
	}
	if p := m.preview(e); p != nil {
		return p.View(e, m.w-m.editorX(), bodyH)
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

func sectionLabel(glyph, title string) string {
	return icons.Leading(glyph, lipgloss.NoColor{}) + lipgloss.NewStyle().Foreground(theme.Muted).Render(title)
}

func (m *Model) sidebarView(bodyH int) string {
	gap := strings.Repeat("\n", sidebarHeaderHeight)
	if m.settings != nil {
		return m.settingsHeader() + gap + m.settings.SectionsView(m.sidebarWidth()-sidebarPadding, bodyH-sidebarHeaderHeight)
	}
	return m.filesHeader() + gap + m.tree.View(m.focus == focusTree)
}

func (m *Model) filesHeader() string {
	label := sectionLabel(icons.UI().Files, "Files Explorer")
	color := theme.Muted
	if m.paletteButtonHover {
		color = theme.Accent
	}
	button := lipgloss.NewStyle().Foreground(color).Render(icons.UI().Palette)
	room := m.paletteButtonX() - sidebarPadding - lipgloss.Width(label)
	return ansi.Truncate(label, m.paletteButtonX()-sidebarPadding-1, "…") + strings.Repeat(" ", max(1, room)) + button + strings.Repeat(" ", paletteButtonMargin-1)
}

func (m *Model) settingsHeader() string {
	if m.settingsBackHover {
		accent := lipgloss.NewStyle().Foreground(theme.Accent)
		return accent.Width(icons.LeadingWidth).Render(icons.UI().Back) + accent.Render(settingsTitle)
	}
	return sectionLabel(icons.UI().Back, settingsTitle)
}

const settingsTitle = "Settings"

func (m *Model) onSettingsBack(x, y int) bool {
	return m.settings != nil && y == bodyTop && x >= sidebarPadding && x < sidebarPadding+icons.LeadingWidth+lipgloss.Width(settingsTitle)
}

const paletteButtonMargin = 2

func (m *Model) paletteButtonX() int { return m.sidebarWidth() - paletteButtonMargin }

func (m *Model) onPaletteButton(x, y int) bool {
	return m.settings == nil && y == bodyTop && x == m.paletteButtonX()
}

const gripHeight = 3

func (m *Model) handleX() int { return m.sidebarWidth() + paneGap/2 }

func (m *Model) handleTop() int {
	if m.menusWidth() < m.handleX() {
		return 0
	}
	return bodyTop
}

func (m *Model) handleBottom() int { return bodyTop + m.bodyHeight() }

func (m *Model) resizeHandle() string {
	style := lipgloss.NewStyle().Foreground(theme.Border)
	if m.gapHover || m.sidebarDrag >= 0 {
		style = style.Foreground(theme.Accent)
	}
	rows := make([]string, m.handleBottom()-m.handleTop())
	gripTop := (len(rows) - gripHeight) / 2
	for y := range rows {
		glyph := icons.UI().Resize
		if y >= gripTop && y < gripTop+gripHeight {
			glyph = icons.UI().Grip
		}
		rows[y] = style.Render(glyph)
	}
	return strings.Join(rows, "\n")
}
