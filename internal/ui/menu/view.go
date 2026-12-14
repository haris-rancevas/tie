package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (m *Model) View() string {
	rows := make([]string, m.visibleRows())

	for k := range rows {
		rows[k] = m.row(m.top+k, m.items[m.top+k])
	}

	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Border).
		Background(theme.PanelBg).Render(strings.Join(rows, "\n"))
}

func (m *Model) row(i int, item config.MenuItem) string {
	width := m.innerWidth()

	if item.IsSeparator() {
		return theme.Gutter.Background(theme.PanelBg).Render(strings.Repeat("─", width))
	}

	style := lipgloss.NewStyle().Background(theme.PanelBg).Foreground(theme.Fg)

	if i == m.cursor {
		style = style.Background(theme.SelBg)
	}

	muted := style.Foreground(theme.Muted)
	shortcut := ui.KeyLabel(m.shortcuts[item.Action])
	padding := strings.Repeat(" ", sidePadding)
	gap := strings.Repeat(" ", max(1, width-2*sidePadding-m.checkColumn()-lipgloss.Width(item.Label)-lipgloss.Width(shortcut)))

	return style.Render(padding) + muted.Render(m.check(item)) + style.Render(item.Label+gap) + muted.Render(shortcut) + style.Render(padding)
}

func (m *Model) check(item config.MenuItem) string {
	if !m.hasToggles() {
		return ""
	}

	mark := ""

	switch checked, toggle := m.checked[item.Action]; {
	case checked:
		mark = icons.UI().Check
	case toggle:
		mark = icons.UI().Unchecked
	}

	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

func (m *Model) shortcutWidth(item config.MenuItem) int {
	if key := m.shortcuts[item.Action]; key != "" {
		return lipgloss.Width(ui.KeyLabel(key)) + minShortcutGap
	}

	return 0
}
