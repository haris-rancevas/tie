package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/completion"
	"ide/internal/editor"
	"ide/internal/langserver"
	"ide/internal/ui"
)

func (m *Model) completionKey(msg tea.KeyMsg) bool {
	switch m.completion.Key(msg) {
	case completion.Moved:
		return true
	case completion.Accepted:
		m.acceptCompletion()
		return true
	case completion.Dismissed:
		m.completion = nil
		return true
	}
	return false
}

func (m *Model) acceptCompletion() {
	e := m.activeEditor()
	e.Buf.Select(m.completionStart, e.Buf.Cursor)
	e.Buf.Insert(m.completion.Chosen().Insert)
	m.completion = nil
}

func (m *Model) afterTyping(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if m.completion != nil {
		if start, prefix := e.WordBeforeCursor(); start == m.completionStart && m.completion.Filter(prefix) {
			return nil
		}
		m.completion = nil
	}
	if startsCompletion(msg) {
		return m.lsp.Complete(e)
	}
	return nil
}

func startsCompletion(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyRunes && !msg.Paste && len(msg.Runes) == 1 && (msg.Runes[0] == '.' || editor.IsIdentifierRune(msg.Runes[0]))
}

func (m *Model) showCompletions(found *langserver.Completions) {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path {
		return
	}
	start, prefix := e.WordBeforeCursor()
	m.completion, m.completionStart = completion.New(found.Items, prefix), start
}

func (m *Model) placeCompletion(screen string) string {
	x, y := m.activeEditor().CursorScreen()
	return ui.PlaceNear(screen, m.completion.View(), m.editorX()+x, editorTop+y, m.w, menuBarHeight, m.h-1-footerGap)
}
