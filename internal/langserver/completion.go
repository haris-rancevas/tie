package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
	"ide/internal/lsp"
)

type CompletionMsg struct {
	path  string
	items []lsp.CompletionItem
}

type ResolvedMsg struct {
	path string
	item lsp.CompletionItem
}

type Resolved struct {
	Path string
	Item lsp.CompletionItem
}

type Completions struct {
	Path  string
	Items []lsp.CompletionItem
}

func (s *Session) Complete(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	return func() tea.Msg {
		items, _ := c.Completion(path, pos)
		return CompletionMsg{path, items}
	}
}

func (s *Session) Resolve(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path := e.Path
	return func() tea.Msg {
		resolved, _ := c.ResolveCompletion(item)
		return ResolvedMsg{path, resolved}
	}
}
