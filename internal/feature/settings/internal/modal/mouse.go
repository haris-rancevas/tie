package modal

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/settings/internal/panel"
	"tie/internal/ui"
)

func (w Geometry) onBack(x, y int) bool {
	in := w.inner()

	return y == in.Y && x >= in.X && x < in.X+lipgloss.Width(w.header())
}

func (w Geometry) sectionAt(panel *panel.Model, x, y int) (int, bool) {
	sections := w.sections()
	row := y - sections.Y

	return row, sections.Contains(x, y) && row < panel.SectionCount()
}

func (w *Geometry) Mouse(panel *panel.Model, msg tea.MouseMsg) (changed, closed bool) {
	w.backHover = w.onBack(msg.X, msg.Y)
	page := w.page()
	_, _, _, dropdownOpen := panel.Dropdown()
	section, onSection := w.sectionAt(panel, msg.X, msg.Y)

	switch {
	case dropdownOpen, page.Contains(msg.X, msg.Y):
		msg.X, msg.Y = msg.X-page.X, msg.Y-page.Y

		return panel.Update(msg), panel.Closed()
	case !ui.IsLeftClick(msg):
	case w.backHover, !w.frame().Contains(msg.X, msg.Y):
		return false, true
	case onSection:
		panel.SelectSection(section)
	}

	return false, false
}
