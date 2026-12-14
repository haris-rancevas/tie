package assist

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
)

type ResolvedMsg struct {
	Path string
	Item lsp.CompletionItem
}

type CompletionMsg struct {
	Path  string
	Items []lsp.CompletionItem
}

func (s *Model) complete(e *editor.Model) tea.Cmd {
	c := s.Client(e)

	if c == nil {
		return nil
	}

	path, pos := e.Path, lspPos(e, e.Buf.Cursor)

	return func() tea.Msg {
		items, _ := c.Completion(path, pos)

		return CompletionMsg{path, items}
	}
}

func (s *Model) resolve(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	c := s.Client(e)

	if c == nil {
		return nil
	}

	path := e.Path

	return func() tea.Msg {
		resolved, _ := c.ResolveCompletion(item)

		return ResolvedMsg{path, resolved}
	}
}
