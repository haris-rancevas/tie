package app

import tea "github.com/charmbracelet/bubbletea"

func dragTo(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonLeft))
}

func moveTo(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
}

func releaseAt(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionRelease, tea.MouseButtonNone))
}
