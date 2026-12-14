package routing

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/feature/assist"
	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
	"tie/internal/ui/icons"
)

func (m *Model) updateLSP(msg tea.Msg) tea.Cmd {
	cmd, effect, _ := m.Docs.Assist.Update(msg, m.Docs.Tabs.Documents(), m.Docs.Current())

	if _, diagnostics := msg.(assist.DiagnosticsMsg); diagnostics {
		m.Tree.Update(explorer.Problems(m.Docs.Assist.Problems()))
	}

	return tea.Batch(cmd, m.ApplyLSPEffect(effect))
}

func (m *Model) ApplyLSPEffect(effect assist.Effect) tea.Cmd {
	if effect.Status != "" {
		m.Status = effect.Status
	}

	if cmd, announced := m.announceRestart(effect); announced {
		return cmd
	}

	if effect.Symbols != nil {
		m.showSymbols(effect.Symbols)
	}

	if effect.Missing != nil {
		m.offerInstall(*effect.Missing)
	}

	if effect.Save != nil {
		return m.Session.Write(effect.Save)
	}

	return m.jumpTo(effect.Jump)
}

func (m *Model) announceRestart(effect assist.Effect) (tea.Cmd, bool) {
	switch {
	case effect.Restarted != "":
		return m.serverToast(icons.UI().Check + " " + restarted + effect.Restarted), true
	case effect.RestartFailed != "":
		return m.serverToast(icons.UI().Errors + " " + restartFailed + effect.RestartFailed), true
	}

	return nil, false
}

func (m *Model) jumpTo(target *lsp.Location) tea.Cmd {
	if target == nil {
		return nil
	}

	path := target.Path()
	cmd := m.Session.Open(path)

	if e := m.Docs.Current(); e != nil && e.Path == path {
		e.GoTo(assist.JumpTarget(e, *target))
	}

	return cmd
}

func (m *Model) definition(e *editor.Model, p buffer.Pos) tea.Cmd {
	cmd, effect := m.Docs.Assist.Definition(e, p)

	return tea.Batch(cmd, m.ApplyLSPEffect(effect))
}

func (m *Model) hoverCursor(e *editor.Model) tea.Cmd {
	x, y := e.CursorScreen()

	return m.Docs.Assist.HoverNow(e, m.EditorX()+x, window.EditorTop+y)
}
