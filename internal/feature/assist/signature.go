package assist

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/feature/assist/internal/popup"
	"tie/internal/feature/editor"
)

type SignatureMsg struct {
	Path string
	Help *lsp.Signature
}

func (s *Model) signatureHelp(e *editor.Model) tea.Cmd {
	c := s.Client(e)

	if c == nil {
		return nil
	}

	path, pos := e.Path, lspPos(e, e.Buf.Cursor)

	return func() tea.Msg {
		help, _ := c.SignatureHelp(path, pos)

		return SignatureMsg{path, help}
	}
}

func (m *Model) askSignature(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || !popup.IsCallKey(msg) {
		return nil
	}

	return m.signatureHelp(e)
}

func (m *Model) showSignature(found *SignatureMsg) {
	e := m.activeEditor()

	if e == nil || e.Path != found.Path || found.Help == nil || !m.cfg.Settings.ArgumentHints {
		m.signature = nil

		return
	}

	m.signature = popup.NewHint(found.Path, e.Buf.Cursor.Row, found.Help)
}
