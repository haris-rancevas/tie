package explorer

import tea "github.com/charmbracelet/bubbletea"

func dragTo(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonLeft))
}

func moveTo(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
}

func releaseAt(m *Model, x, y int) tea.Msg {
	return m.Update(mouseAt(x, y, tea.MouseActionRelease, tea.MouseButtonNone))
}

func dragAway(m *Model) {
	m.Update(Away(mouseAt(0, 0, tea.MouseActionMotion, tea.MouseButtonLeft)))
}

func moveAway(m *Model) {
	m.Update(Away(mouseAt(0, 0, tea.MouseActionMotion, tea.MouseButtonNone)))
}

func releaseAway(m *Model) tea.Msg {
	return m.Update(Away(mouseAt(0, 0, tea.MouseActionRelease, tea.MouseButtonNone)))
}

func dragOutsideAndRelease(m *Model) {
	dragAway(m)
	releaseAway(m)
}
