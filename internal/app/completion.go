package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/buffer"
	"ide/internal/completion"
	"ide/internal/editor"
	"ide/internal/langserver"
	"ide/internal/lsp"
	"ide/internal/snippet"
	"ide/internal/ui"
)

func (m *Model) completionKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch m.completion.Key(msg) {
	case completion.Moved:
		return nil, true
	case completion.Accepted:
		return m.acceptCompletion(), true
	case completion.Dismissed:
		m.completion = nil
		return nil, true
	}
	return nil, false
}

type pendingAccept struct {
	path    string
	start   buffer.Pos
	version int
}

func (m *Model) acceptCompletion() tea.Cmd {
	e, item := m.activeEditor(), m.completion.Chosen()
	m.completion = nil
	if item.NeedsResolve() {
		if cmd := m.lsp.Resolve(e, item); cmd != nil {
			m.pendingAccept = pendingAccept{e.Path, m.completionStart, e.Buf.Version}
			return cmd
		}
	}
	m.insertCompletion(e, m.completionStart, item)
	return nil
}

func (m *Model) finishAccept(resolved *langserver.Resolved) {
	accepted, e := m.pendingAccept, m.activeEditor()
	m.pendingAccept = pendingAccept{}
	if e != nil && e.Path == resolved.Path && accepted.path == e.Path && accepted.version == e.Buf.Version {
		m.insertCompletion(e, accepted.start, resolved.Item)
	}
}

func (m *Model) insertCompletion(e *editor.Model, start buffer.Pos, item lsp.CompletionItem) {
	if from := item.From; from != nil && from.Line == e.Buf.Cursor.Row {
		start.Col = min(e.Buf.RuneCol(from.Line, from.Character), e.Buf.Cursor.Col)
	}
	e.Buf.Select(start, e.Buf.Cursor)
	if !item.Snippet {
		e.Buf.Insert(item.Insert)
		return
	}
	text, stops := snippet.Parse(item.Insert)
	e.Buf.Insert(text)
	if len(stops) > 0 {
		m.snippet = snippet.NewSession(start, text, stops)
		m.enterStop(e, m.snippet.Current())
	}
}

func (m *Model) nextSnippetStop() {
	e := m.activeEditor()
	if stop, more := m.snippet.Next(e.Buf.Cursor); more {
		m.enterStop(e, stop)
		return
	}
	m.snippet = nil
}

func (m *Model) enterStop(e *editor.Model, stop snippet.Range) {
	e.GoTo(stop.Start)
	if stop.Start != stop.End {
		e.Buf.Select(stop.Start, stop.End)
	}
	if m.snippet.AtFinalStop() {
		m.snippet = nil
	}
}

func (m *Model) snippetKey(msg tea.KeyMsg) bool {
	switch msg.String() {
	case "tab":
		m.nextSnippetStop()
		return true
	case "esc":
		m.snippet = nil
	}
	return false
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
