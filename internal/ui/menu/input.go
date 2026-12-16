package menu

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

func (m *Model) ItemPosition(i int) (x, y int) { return m.X + 1, m.Y + FrameRows/2 + i - m.top }

func (m *Model) itemAt(x, y int) (int, bool) {
	row := y - m.Y - FrameRows/2
	inside := x > m.X && x < m.X+m.Width()-1 && row >= 0 && row < m.visibleRows()

	return row + m.top, inside
}

func (m *Model) move(step int) {
	for i := m.cursor + step; i >= 0 && i < len(m.items); i += step {
		if !m.items[i].IsSeparator() {
			m.cursor = i
			m.reveal()

			return
		}
	}
}

func (m *Model) chosen() (string, bool) {
	if m.cursor < 0 {
		return "", false
	}

	return m.items[m.cursor].Action, true
}

func (m *Model) Key(msg tea.KeyMsg) (action string, done bool) {
	switch msg.Type {
	case tea.KeyUp:
		m.move(-1)
	case tea.KeyDown:
		m.move(1)
	case tea.KeyEnter:
		return m.chosen()
	case tea.KeyEsc:
		return "", true
	}

	return "", false
}

func (m *Model) Mouse(msg tea.MouseMsg) (action string, done bool) {
	if ui.IsWheel(msg) {
		m.scroll(ui.WheelStep(msg))

		return "", false
	}

	i, inside := m.itemAt(msg.X, msg.Y)
	isPress := msg.Action == tea.MouseActionPress

	switch {
	case !inside:
		return "", isPress
	case m.items[i].IsSeparator():
		return "", false
	case isPress:
		m.cursor = i

		return m.chosen()
	default:
		m.cursor = i

		return "", false
	}
}

func (m *Model) HasItemAt(x, y int) bool {
	i, inside := m.itemAt(x, y)

	return inside && i < len(m.items) && !m.items[i].IsSeparator()
}
