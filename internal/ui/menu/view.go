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
	blank := lipgloss.NewStyle().Background(theme.PanelBg).Render(strings.Repeat(" ", m.innerWidth()))
	rows := make([]string, 0, m.visibleRows()+2*paddingRows)

	for range paddingRows {
		rows = append(rows, blank)
	}

	for k := range m.visibleRows() {
		rows = append(rows, m.row(m.top+k, m.items[m.top+k]))
	}

	for range paddingRows {
		rows = append(rows, blank)
	}

	return lipgloss.NewStyle().Border(theme.PopupBorder).BorderForeground(theme.MenuBorder).
		BorderBackground(theme.PanelBg).Background(theme.PanelBg).Render(strings.Join(rows, "\n"))
}

// row draws the item under the cursor as a rounded pill reaching the border, its text inset one column further.
func (m *Model) row(i int, item config.MenuItem) string {
	width := m.innerWidth()
	panel := lipgloss.NewStyle().Background(theme.PanelBg)
	inset := panel.Render(" ")

	if item.IsSeparator() {
		return inset + lipgloss.NewStyle().Foreground(theme.MenuDivider).Background(theme.PanelBg).Render(strings.Repeat("─", width-2)) + inset
	}

	style := panel.Foreground(theme.Fg)
	left, right := inset, inset

	if i == m.cursor {
		style = style.Background(theme.MenuHighlight)
		left, right = icons.Rounded("left", theme.MenuHighlight), icons.Rounded("right", theme.MenuHighlight)
	}

	muted := style.Foreground(theme.Muted)
	shortcut := ui.KeyLabel(m.shortcuts[item.Action])
	gap := strings.Repeat(" ", max(1, width-2*sidePadding-m.checkColumn()-lipgloss.Width(item.Label)-lipgloss.Width(shortcut)))

	pad := style.Render(" ")

	return left + pad + muted.Render(m.check(item)) + style.Render(item.Label+gap) + muted.Render(shortcut) + pad + right
}

func (m *Model) check(item config.MenuItem) string {
	if !m.hasToggles() {
		return ""
	}

	mark := ""

	switch checked, toggle := m.checked[item.Action]; {
	case checked:
		mark = icons.UI().CheckboxOn
	case toggle:
		mark = icons.UI().CheckboxOff
	}

	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

func (m *Model) shortcutWidth(item config.MenuItem) int {
	if key := m.shortcuts[item.Action]; key != "" {
		return lipgloss.Width(ui.KeyLabel(key)) + minShortcutGap
	}

	return 0
}
