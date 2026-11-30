package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/settings"
	"ide/internal/theme"
	"ide/internal/ui"
)

const (
	settingsTitle    = "Settings"
	modalMarginX     = 4
	modalMarginY     = 1
	modalPaddingX    = 2
	modalPaddingY    = 1
	modalBorder      = 1
	sectionsWidth    = 22
	sectionsGap      = 3
	sectionsTopSpace = sidebarHeaderHeight
)

type area struct{ x, y, w, h int }

func (a area) contains(x, y int) bool { return x >= a.x && x < a.x+a.w && y >= a.y && y < a.y+a.h }

func (m *Model) settingsFrame() area {
	content := sectionsWidth + sectionsGap + settings.PageWidth + 2*(modalBorder+modalPaddingX)
	w := min(content, m.w-2*modalMarginX)
	return area{(m.w - w) / 2, modalMarginY, w, m.h - 2*modalMarginY}
}

func (m *Model) settingsInner() area {
	f := m.settingsFrame()
	inset := modalBorder + modalPaddingX
	return area{f.x + inset, f.y + modalBorder + modalPaddingY, f.w - 2*inset, f.h - 2*(modalBorder+modalPaddingY)}
}

func (m *Model) settingsPage() area {
	in := m.settingsInner()
	offset := sectionsWidth + sectionsGap
	return area{in.x + offset, in.y, in.w - offset, in.h}
}

func (m *Model) settingsSections() area {
	in := m.settingsInner()
	return area{in.x, in.y + sectionsTopSpace, sectionsWidth, in.h - sectionsTopSpace}
}

func (m *Model) withSettings(screen string) string {
	if m.settings == nil {
		return screen
	}
	in, page, sections := m.settingsInner(), m.settingsPage(), m.settingsSections()
	left := lipgloss.NewStyle().Width(sectionsWidth).Height(in.h).Render(
		m.settingsHeader() + strings.Repeat("\n", sectionsTopSpace) + m.settings.SectionsView(sections.w, sections.h))
	divider := strings.TrimSuffix(strings.Repeat(" "+lipgloss.NewStyle().Foreground(theme.Border).Render(icons.UI().Resize)+" \n", in.h), "\n")
	right := lipgloss.NewStyle().Width(page.w).Height(page.h).Render(m.settings.View(page.w, page.h, true))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, divider, right)
	frame := m.settingsFrame()
	screen = ui.Overlay(screen, theme.Modal().Padding(modalPaddingY, modalPaddingX).Render(body), frame.x, frame.y)
	if box, x, y, open := m.settings.Dropdown(); open {
		screen = ui.Overlay(screen, box, min(page.x+x, m.w-lipgloss.Width(box)), page.y+y)
	}
	return screen
}

func (m *Model) settingsHeader() string {
	if m.settingsBackHover {
		accent := lipgloss.NewStyle().Foreground(theme.Accent)
		return accent.Width(icons.LeadingWidth).Render(icons.UI().Back) + accent.Render(settingsTitle)
	}
	return sectionLabel(icons.UI().Back, settingsTitle)
}

func (m *Model) onSettingsBack(x, y int) bool {
	in := m.settingsInner()
	return y == in.y && x >= in.x && x < in.x+icons.LeadingWidth+lipgloss.Width(settingsTitle)
}

func (m *Model) settingsSectionAt(x, y int) (int, bool) {
	sections := m.settingsSections()
	row := y - sections.y
	return row, sections.contains(x, y) && row < m.settings.SectionCount()
}

func (m *Model) settingsModalMouse(msg tea.MouseMsg) tea.Cmd {
	m.settingsBackHover = m.onSettingsBack(msg.X, msg.Y)
	page := m.settingsPage()
	_, _, _, dropdownOpen := m.settings.Dropdown()
	section, onSection := m.settingsSectionAt(msg.X, msg.Y)
	switch {
	case dropdownOpen, page.contains(msg.X, msg.Y):
		msg.X, msg.Y = msg.X-page.x, msg.Y-page.y
		return m.updateSettings(msg)
	case !ui.IsLeftClick(msg):
	case m.settingsBackHover, !m.settingsFrame().contains(msg.X, msg.Y):
		m.settings = nil
	case onSection:
		m.settings.SelectSection(section)
	}
	return nil
}

func (m *Model) settingsClickableAt(x, y int) bool {
	page := m.settingsPage()
	_, onSection := m.settingsSectionAt(x, y)
	return onSection || m.onSettingsBack(x, y) || m.settings.ClickableAt(x-page.x, y-page.y)
}
