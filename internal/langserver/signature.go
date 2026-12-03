package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/editor"
	"tie/internal/lsp"
)

type SignatureMsg struct {
	path string
	help *lsp.Signature
}

// Signature is the call being typed in Path, or nil Help once the cursor has left it.
type Signature struct {
	Path string
	Help *lsp.Signature
}

func (s *Session) SignatureHelp(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	return func() tea.Msg {
		help, _ := c.SignatureHelp(path, pos)
		return SignatureMsg{path, help}
	}
}
