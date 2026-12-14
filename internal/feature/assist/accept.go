package assist

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/core/snippet"
	"tie/internal/feature/editor"
)

const callOpener = "("

type pendingAccept struct {
	path    string
	label   string
	start   buffer.Pos
	version int
}

func (m *Model) acceptCompletion() tea.Cmd {
	e, item := m.activeEditor(), m.completion.Chosen()
	m.completion = nil

	if item.NeedsResolve() {
		if cmd := m.resolve(e, item); cmd != nil {
			m.pendingAccept = pendingAccept{e.Path, item.Label, m.completionStart, e.Buf.Version}

			return cmd
		}
	}

	m.insertCompletion(e, m.completionStart, item)

	return m.hintAfterAccept(e, item)
}

func (m *Model) hintAfterAccept(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || !leavesCursorOnArguments(item) {
		return nil
	}

	return m.signatureHelp(e)
}

func leavesCursorOnArguments(item lsp.CompletionItem) bool {
	return item.Snippet && strings.Contains(item.Insert, callOpener)
}

func (m *Model) finishAccept(resolved *ResolvedMsg) tea.Cmd {
	accepted, e := m.pendingAccept, m.activeEditor()

	if accepted.label != resolved.Item.Label {
		return nil
	}

	m.pendingAccept = pendingAccept{}

	if e != nil && e.Path == resolved.Path && accepted.path == e.Path && accepted.version == e.Buf.Version {
		m.insertCompletion(e, accepted.start, resolved.Item)

		return m.hintAfterAccept(e, resolved.Item)
	}

	return nil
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

	text, stops, mirrors := snippet.Parse(strings.ReplaceAll(item.Insert, "\n", "\n"+e.Indentation()))
	e.Buf.Insert(text)

	if len(stops) > 0 {
		m.snippet = snippet.NewSession(start, text, stops, mirrors)
		m.enterStop(e, m.snippet.Current())
	}
}

func (m *Model) nextSnippetStop() {
	e := m.activeEditor()

	if stop, more := m.snippet.Next(e.Buf); more {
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
		m.snippet.Finish(m.activeEditor().Buf)
		m.snippet = nil
	}

	return false
}
