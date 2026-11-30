package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/editor"
	"ide/internal/langserver"
	"ide/internal/lsp"
)

func (m *Model) updateLSP(msg tea.Msg) tea.Cmd {
	cmd, effect, _ := m.lsp.Update(msg, m.tabs.Editors, m.activeEditor())
	return tea.Batch(cmd, m.applyLSPEffect(effect))
}

func (m *Model) applyLSPEffect(effect langserver.Effect) tea.Cmd {
	if effect.Status != "" {
		m.status = effect.Status
	}
	if effect.Symbols != nil {
		m.showSymbols(effect.Symbols)
	}
	if effect.Missing != nil {
		m.offerInstall(*effect.Missing)
	}
	return m.jumpTo(effect.Jump)
}

func (m *Model) offerInstall(srv lsp.Server) {
	m.status = srv.Cmd[0] + " isn't installed"
	if m.menu != nil || m.palette != nil || m.settings != nil {
		return
	}
	m.pendingInstall = srv
	m.openMenu(m.cfg.Menus.ConfirmInstall, nil, "", m.editorX(), editorTop)
}

func (m *Model) installServer() tea.Cmd {
	srv := m.pendingInstall
	m.pendingInstall = lsp.Server{}
	m.status = "installing " + srv.Cmd[0]
	return m.lsp.Install(srv)
}

func (m *Model) jumpTo(target *lsp.Location) tea.Cmd {
	if target == nil {
		return nil
	}
	path := target.Path()
	cmd := m.Open(path)
	if e := m.activeEditor(); e != nil && e.Path == path {
		e.GoTo(langserver.JumpTarget(e, *target))
	}
	return cmd
}

func (m *Model) definition(e *editor.Model, p buffer.Pos) tea.Cmd {
	cmd, effect := m.lsp.Definition(e, p)
	return tea.Batch(cmd, m.applyLSPEffect(effect))
}

func (m *Model) hoverAt(e *editor.Model, p buffer.Pos, x, y int) tea.Cmd {
	return m.lsp.HoverAt(e, p, x, y, m.cfg.Settings.HoverDelay())
}

func (m *Model) hoverCursor() tea.Cmd {
	e := m.activeEditor()
	x, y := e.CursorScreen()
	return m.lsp.HoverNow(e, m.editorX()+x, editorTop+y)
}

func (m *Model) clearHover() { m.lsp.ClearHover() }

func (m *Model) Close() {
	m.lsp.Close()
	m.watcher.Close()
}
