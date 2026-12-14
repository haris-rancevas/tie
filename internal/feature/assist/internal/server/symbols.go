package server

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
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
	c := s.Client(e)

	if c == nil {
		return nil
	}

	path := e.Path

	return func() tea.Msg {
		found, _ := c.Symbols(path)

		return SymbolsMsg{path, found}
	}
}

func applyScopes(editors []*editor.Model, msg SymbolsMsg) {
	for _, e := range editors {
		if e.Path != msg.path {
			continue
		}

		scopes := make([]editor.Scope, 0, len(msg.symbols))

		for _, s := range msg.symbols {
			scopes = append(scopes, editor.Scope{Name: s.Name, Kind: s.Kind, FirstRow: s.Span.Start.Line, LastRow: s.Span.End.Line})
		}

		e.SetScopes(scopes)
	}
}
