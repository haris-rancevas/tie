package assist

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/editor"
	"tie/internal/ui"
)

func (s *Model) Update(msg tea.Msg, editors []*editor.Model, active *editor.Model) (tea.Cmd, Effect, bool) {
	switch msg := msg.(type) {
	case hoverTickMsg:
		return s.hoverTick(msg, active), Effect{}, true
	case HoverMsg:
		return nil, s.gotHover(msg), true
	case DefinitionMsg:
		return nil, gotDefinition(msg), true
	case FormattedMsg:
		return nil, formatted(msg), true
	case ResolvedMsg:
		return s.gotResolved(&msg), Effect{}, true
	case CompletionMsg:
		return s.showCompletions(&msg), Effect{}, true
	case SignatureMsg:
		s.showSignature(&msg)

		return nil, Effect{}, true
	}

	cmd, effect, handled := s.Session.Update(msg, editors)

	return cmd, Effect{
		Status: effect.Status, Symbols: effect.Symbols, Missing: effect.Missing,
		Restarted: effect.Restarted, RestartFailed: effect.RestartFailed,
	}, handled
}

func (m *Model) SetArea(area ui.Area, top, bottom int) {
	m.area, m.top, m.bottom = area, top, bottom
}

func (m *Model) Dismiss() {
	m.completion, m.snippet = nil, nil
}

func (m *Model) HideSignature() { m.signature = nil }

func (m *Model) Key(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.completion != nil {
		if cmd, handled := m.completionKey(msg); handled {
			return cmd, true
		}
	}

	return nil, m.snippet != nil && m.snippetKey(msg)
}

func (m *Model) Suggesting() bool { return m.completion != nil }
