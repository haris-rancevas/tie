package find

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

type Open struct{ Query string }
type Result struct {
	Action Action
	Query  string
}

func (m *Model) Owns(x, y int) bool { return m.focused() && m.Placed.Owns(x, y) }

func (m *Model) Update(msg tea.Msg) ui.Reply {
	var action Action

	switch msg := msg.(type) {
	case Open:
		m.query = msg.Query
	case tea.KeyMsg:
		action = m.key(msg)
	case tea.MouseMsg:
		action = m.mouse(msg)
	}

	if action == None {
		return ui.Reply{}
	}

	return ui.Send(Result{Action: action, Query: m.query})
}

func (m *Model) Pointer(x, _ int) string { return ui.HandIf(m.arrowAt(x-m.Area.X) != None) }

func (b *Model) key(msg tea.KeyMsg) Action {
	switch msg.Type {
	case tea.KeyEsc:
		b.query = ""

		return Close
	case tea.KeyEnter, tea.KeyDown:
		return Next
	case tea.KeyUp:
		return Previous
	case tea.KeyBackspace:
		if r := []rune(b.query); len(r) > 0 {
			b.query = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		b.query += string(msg.Runes)
	}

	return Edited
}

func (b *Model) mouse(msg tea.MouseMsg) Action {
	if !ui.IsLeftClick(msg) {
		return None
	}

	return b.arrowAt(msg.X - b.Area.X)
}

func (b *Model) arrowAt(x int) Action {
	switch {
	case b.previous.Contains(x):
		return Previous
	case b.next.Contains(x):
		return Next
	}

	return None
}
