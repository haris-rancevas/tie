package routing

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/tabs"
	"tie/internal/ui"
)

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	if cmd, handled := m.overlayKey(msg); handled {
		return cmd
	}

	if msg.Type == tea.KeyEsc {
		m.Docs.Assist.HideSignature()
	}

	pending := m.Session.TakeConfirmation()
	m.ClearHover()

	if cmd, ok := m.shortcut(msg.String(), pending); ok {
		return cmd
	}

	if m.Settings != nil {
		return m.UpdateSettings(msg)
	}

	pane := m.FocusedPane()

	return m.handle(pane, pane.Update(msg), noPendingConfirmation)
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	defer func() { m.Pointer = m.PointerAt(msg.X, msg.Y) }()

	if ui.IsClick(msg) {
		m.Docs.Assist.Dismiss()
		m.Docs.Assist.HideSignature()
	}

	if cmd, handled := m.overlayMouse(msg); handled {
		return cmd
	}

	pending := m.takeClickConfirmation(msg)
	route := ui.ResolveMouse(m.ByPriority(), msg)

	if route.AwayFrom(m.MainPane()) {
		m.ClearHover()
	}

	return route.Deliver(func(from ui.Pane, reply ui.Reply) tea.Cmd { return m.handle(from, reply, pending) })
}

func (m *Model) takeClickConfirmation(msg tea.MouseMsg) string {
	if !ui.IsClick(msg) {
		return ""
	}

	return m.Session.TakeConfirmation()
}

func (m *Model) handle(from ui.Pane, reply ui.Reply, pending string) tea.Cmd {
	cmds := []tea.Cmd{reply.Cmd}

	for _, msg := range reply.Msgs {
		cmds = append(cmds, m.route(from, msg, pending))
	}

	return tea.Batch(cmds...)
}

func (m *Model) route(from ui.Pane, msg tea.Msg, pending string) tea.Cmd {
	switch msg := msg.(type) {
	case nil:
		return nil
	case ui.TakeFocus:
		m.focusOn(from)

		return nil
	case tabs.Closing:
		m.Session.CloseTab(msg.Index, pending)

		return nil
	}

	if cmd, routed := m.routeBars(msg); routed {
		return cmd
	}

	if cmd, routed := m.routeMain(msg); routed {
		return cmd
	}

	return m.routeExplorer(msg)
}

func (m *Model) overlayKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if cmd, handled := m.Docs.Assist.Key(msg); handled {
		return cmd, true
	}

	return m.dialogKey(msg)
}
