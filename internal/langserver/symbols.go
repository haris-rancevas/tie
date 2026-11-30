package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
	"ide/internal/lsp"
)

type SymbolsMsg struct {
	path    string
	symbols []lsp.Symbol
}

type Symbols struct {
	Path  string
	Items []lsp.Symbol
}

func (s *Session) Symbols(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path := e.Path
	return func() tea.Msg {
		found, _ := c.Symbols(path)
		return SymbolsMsg{path, found}
	}
}
