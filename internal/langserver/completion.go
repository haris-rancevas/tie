package langserver

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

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

const signatureWidth = 60

func (s *Session) Describe(item lsp.CompletionItem, withDocs bool) string {
	if !withDocs || item.Documentation == "" {
		return ansi.Truncate(item.Detail, signatureWidth, "…")
	}
	key := item.Detail + "\x00" + item.Documentation
	if key != s.described.key {
		var md strings.Builder
		if item.Detail != "" {
			md.WriteString("```\n" + item.Detail + "\n```\n\n")
		}
		md.WriteString(item.Documentation)
		s.described.key, s.described.text = key, strings.Join(fitPopup(strings.Split(s.markdown(md.String()), "\n")), "\n")
	}
	return s.described.text
}
