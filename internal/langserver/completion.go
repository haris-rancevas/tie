package langserver

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
	"ide/internal/lsp"
	"ide/internal/theme"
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

const (
	signatureWidth = 60
	summaryLines   = 2
)

func shortDescription(item lsp.CompletionItem) string {
	lines := []string{ansi.Truncate(item.Detail, signatureWidth, "…")}
	opening, _, _ := strings.Cut(strings.TrimSpace(item.Documentation), "\n\n")
	if opening = strings.Join(strings.Fields(opening), " "); opening != "" {
		wrapped := strings.Split(ansi.Wordwrap(opening, signatureWidth, ""), "\n")
		lines = append(lines, theme.Gutter.Render(strings.Join(wrapped[:min(summaryLines, len(wrapped))], "\n")))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (s *Session) Describe(item lsp.CompletionItem, withDocs bool) string {
	if !withDocs || item.Documentation == "" {
		return shortDescription(item)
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
