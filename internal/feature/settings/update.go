package settings

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

func (m *Model) Update(msg tea.Msg) ui.Reply {
	changed, closed := m.input(msg)
	var events []tea.Msg

	if changed && !m.panel.Choosing() {
		events = append(events, Applied{Settings: m.panel.Settings(), Keymap: m.panel.Keymap()})
	}

	if closed {
		events = append(events, Closed{})
	}

	return ui.Send(events...)
}

func (m *Model) input(msg tea.Msg) (bool, bool) {
	if mouse, ok := msg.(tea.MouseMsg); ok {
		return m.window.Mouse(m.panel, mouse)
	}

	return m.panel.Update(msg), m.panel.Closed()
}
