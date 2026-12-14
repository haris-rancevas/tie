package assist

import (
	"path/filepath"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/feature/assist/internal/completion"
	"tie/internal/feature/assist/internal/suggestions"
	"tie/internal/feature/editor"
)

func (m *Model) completionKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch m.completion.Key(msg) {
	case completion.Moved:
		return m.describeChosen(), true
	case completion.Accepted:
		if chosen, typed := m.completion.Chosen(), m.typedPrefix(); !chosen.Snippet && chosen.Insert == typed {
			m.completion = nil

			return nil, false
		}

		return m.acceptCompletion(), true
	case completion.Dismissed:
		m.completion = nil

		return nil, true
	case completion.ToggleDetails:
		m.completionDocsHidden = !m.completionDocsHidden

		return m.describeChosen(), true
	}

	return nil, false
}

func (m *Model) typedPrefix() string {
	_, prefix := m.activeEditor().WordBeforeCursor()

	return prefix
}

func (m *Model) AfterTyping(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	return tea.Batch(m.suggest(e, msg), m.askSignature(e, msg), m.formatAfterKey(e, msg))
}

func (m *Model) formatAfterKey(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	typed := string(msg.Runes)

	if msg.Type == tea.KeyEnter {
		typed = "\n"
	}

	if !m.cfg.Settings.FormatOnType || msg.Paste || typed == "" {
		return nil
	}

	return m.formatTyped(e, typed, m.cfg.Settings.TabWidth)
}

func (m *Model) suggest(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if m.completion != nil {
		if start, prefix := e.WordBeforeCursor(); start == m.completionStart && m.completion.Filter(prefix) {
			return m.describeChosen()
		}

		m.completion = nil
	}

	if !suggestions.StartsCompletion(e, msg, m.cfg.Settings.Suggestions) {
		return nil
	}

	return m.OpenSuggestions(e)
}

func (m *Model) OpenSuggestions(e *editor.Model) tea.Cmd {
	askServer := m.complete(e)

	if start, prefix := e.WordBeforeCursor(); prefix != "" && !suggestions.AfterMemberAccess(e, start) {
		m.completion, m.completionStart = completion.New(m.localItems(e, nil, askServer == nil), prefix), start
	}

	return tea.Batch(m.describeChosen(), askServer)
}

func (m *Model) showCompletions(found *CompletionMsg) tea.Cmd {
	e := m.activeEditor()

	if e == nil || e.Path != found.Path {
		return nil
	}

	start, prefix := e.WordBeforeCursor()

	if prefix == "" && !suggestions.AfterMemberAccess(e, start) {
		return nil
	}

	items := found.Items

	if !suggestions.AfterMemberAccess(e, start) {
		items = append(slices.Clone(items), m.localItems(e, items, len(items) == 0)...)
	}

	m.completion, m.completionStart = completion.New(items, prefix), start

	return m.describeChosen()
}

func (m *Model) describeChosen() tea.Cmd {
	if m.completion == nil || !m.completion.Chosen().NeedsResolve() {
		return nil
	}

	return m.resolve(m.activeEditor(), m.completion.Chosen())
}

func (m *Model) gotResolved(resolved *ResolvedMsg) tea.Cmd {
	if m.completion != nil && m.activeEditor() != nil && m.activeEditor().Path == resolved.Path {
		m.completion.Describe(resolved.Item)
	}

	return m.finishAccept(resolved)
}

func (m *Model) localItems(e *editor.Model, server []lsp.CompletionItem, serverHasNothing bool) []lsp.CompletionItem {
	snippets := m.cfg.Snippets[m.cfg.Languages.Extensions[filepath.Ext(e.Path)].LanguageID]

	return suggestions.LocalItems(e, server, serverHasNothing, m.cfg.Settings.SuggestFileWords, snippets)
}
