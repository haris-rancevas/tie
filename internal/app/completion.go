package app

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/buffer"
	"tie/internal/completion"
	"tie/internal/editor"
	"tie/internal/langserver"
	"tie/internal/lsp"
	"tie/internal/snippet"
	"tie/internal/ui"
)

func (m *Model) completionKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch m.completion.Key(msg) {
	case completion.Moved:
		return m.describeChosen(), true
	case completion.Accepted:
		return m.acceptCompletion(), true
	case completion.Dismissed:
		m.completion = nil
		return nil, true
	case completion.ToggleDetails:
		m.completionDocs = !m.completionDocs
		return m.describeChosen(), true
	}
	return nil, false
}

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
		if cmd := m.lsp.Resolve(e, item); cmd != nil {
			m.pendingAccept = pendingAccept{e.Path, item.Label, m.completionStart, e.Buf.Version}
			return cmd
		}
	}
	m.insertCompletion(e, m.completionStart, item)
	return nil
}

func (m *Model) finishAccept(resolved *langserver.Resolved) {
	accepted, e := m.pendingAccept, m.activeEditor()
	if accepted.label != resolved.Item.Label {
		return
	}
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

// A line typed past its first word belongs to a matching snippet; until then,
// or once nothing matches, the suggestion list has it.
func (m *Model) afterTyping(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	format := m.formatTyped(e, msg)
	m.offerSnippet(e)
	if m.ghost != nil {
		m.completion = nil
		return format
	}
	return tea.Batch(m.suggest(e, msg), format)
}

type ghost struct {
	editor *editor.Model
	start  buffer.Pos
	item   lsp.CompletionItem
	text   string
}

// offerSnippet looks for a snippet that continues the end of the line, trying
// the longest stretch that starts at a word and goes past it first.
func (m *Model) offerSnippet(e *editor.Model) {
	cursor := e.Buf.Cursor
	line := e.Buf.Lines[cursor.Row]
	if start, _ := e.WordBeforeCursor(); e.Buf.HasSel || cursor.Col != len(line) || afterMemberAccess(e, start) {
		return
	}
	items := m.snippetItems(e.Path)
	texts := make([]string, len(items))
	for i, item := range items {
		texts[i], _, _ = snippet.Parse(item.Insert)
	}
	for _, from := range wordStarts(line) {
		typed := string(line[from:])
		wholeWord := !strings.ContainsFunc(typed, func(r rune) bool { return !editor.IsIdentifierRune(r) })
		if best := bestSnippet(items, texts, typed, wholeWord); best != nil {
			best.editor, best.start = e, buffer.Pos{Row: cursor.Row, Col: from}
			m.ghost = best
			return
		}
	}
}

func wordStarts(line []rune) []int {
	var starts []int
	for i, r := range line {
		if editor.IsIdentifierRune(r) && (i == 0 || !editor.IsIdentifierRune(line[i-1])) {
			starts = append(starts, i)
		}
	}
	return starts
}

// bestSnippet prefers the snippet whose prefix is the first word typed; a
// lone word only suggests the snippets it is the whole prefix of.
func bestSnippet(items []lsp.CompletionItem, texts []string, typed string, wholeWord bool) *ghost {
	word := strings.FieldsFunc(typed, func(r rune) bool { return !editor.IsIdentifierRune(r) })[0]
	var best *ghost
	for i, item := range items {
		rest, ok := strings.CutPrefix(texts[i], typed)
		firstLine, _, _ := strings.Cut(rest, "\n")
		if !ok || firstLine == "" || wholeWord && item.Label != word {
			continue
		}
		if best == nil || item.Label == word && best.item.Label != word {
			best = &ghost{item: item, text: firstLine}
		}
	}
	return best
}

func (m *Model) takeGhost() *ghost {
	taken := m.ghost
	m.ghost = nil
	return taken
}

// ghostText is what shows dimmed after the cursor: the rest of the chosen
// suggestion while the list is open, otherwise the matching snippet.
func (m *Model) ghostText(e *editor.Model) string {
	switch {
	case m.completion != nil && e == m.activeEditor():
		item := m.completion.Chosen()
		text := item.Insert
		if item.Snippet {
			text, _, _ = snippet.Parse(text)
		}
		_, prefix := e.WordBeforeCursor()
		firstLine, _, _ := strings.Cut(text, "\n")
		if rest, ok := strings.CutPrefix(firstLine, prefix); ok {
			return rest
		}
		return ""
	case m.ghost != nil && m.ghost.editor == e:
		return m.ghost.text
	}
	return ""
}

func (m *Model) formatTyped(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	typed := string(msg.Runes)
	if msg.Type == tea.KeyEnter {
		typed = "\n"
	}
	if !m.cfg.Settings.FormatOnType || msg.Paste || typed == "" {
		return nil
	}
	return m.lsp.FormatTyped(e, typed, m.cfg.Settings.TabWidth)
}

func (m *Model) suggest(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if m.completion != nil {
		if start, prefix := e.WordBeforeCursor(); start == m.completionStart && m.completion.Filter(prefix) {
			return m.describeChosen()
		}
		m.completion = nil
	}
	if startsCompletion(e, msg) {
		return m.lsp.Complete(e)
	}
	return nil
}

// The list opens by itself only for members: after a dot and in the word that follows it.
func startsCompletion(e *editor.Model, msg tea.KeyMsg) bool {
	if msg.Type != tea.KeyRunes || msg.Paste || len(msg.Runes) != 1 {
		return false
	}
	start, _ := e.WordBeforeCursor()
	return msg.Runes[0] == '.' || editor.IsIdentifierRune(msg.Runes[0]) && afterMemberAccess(e, start)
}

func (m *Model) showCompletions(found *langserver.Completions) tea.Cmd {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path {
		return nil
	}
	start, prefix := e.WordBeforeCursor()
	if m.ghost != nil || prefix == "" && !afterMemberAccess(e, start) {
		return nil
	}
	items := found.Items
	if !afterMemberAccess(e, start) {
		items = append(slices.Clone(items), m.snippetItems(e.Path)...)
	}
	m.completion, m.completionStart = completion.New(items, prefix), start
	return m.describeChosen()
}

func afterMemberAccess(e *editor.Model, start buffer.Pos) bool {
	return start.Col > 0 && e.Buf.Lines[start.Row][start.Col-1] == '.'
}

const snippetKind = "snippet"

func (m *Model) snippetItems(path string) []lsp.CompletionItem {
	named := m.cfg.Snippets[m.cfg.Languages.Extensions[filepath.Ext(path)].LanguageID]
	var items []lsp.CompletionItem
	for _, name := range slices.Sorted(maps.Keys(named)) {
		body := strings.Join(named[name].Body, "\n")
		text, _, _ := snippet.Parse(body)
		firstLine, _, _ := strings.Cut(text, "\n")
		prefixes := named[name].Prefix
		if len(prefixes) == 0 {
			prefixes = []string{name}
		}
		for _, prefix := range prefixes {
			items = append(items, lsp.CompletionItem{Label: prefix, Kind: snippetKind, Detail: firstLine, Insert: body, Snippet: true})
		}
	}
	return items
}

func (m *Model) describeChosen() tea.Cmd {
	if m.completion == nil || !m.completion.Chosen().NeedsResolve() {
		return nil
	}
	return m.lsp.Resolve(m.activeEditor(), m.completion.Chosen())
}

func (m *Model) gotResolved(resolved *langserver.Resolved) {
	if m.completion != nil && m.activeEditor() != nil && m.activeEditor().Path == resolved.Path {
		m.completion.Describe(resolved.Item)
	}
	m.finishAccept(resolved)
}

func (m *Model) placeCompletion(screen string) string {
	x, y := m.activeEditor().CursorScreen()
	view := m.completion.View(m.lsp.Describe(m.completion.Chosen(), m.completionDocs))
	return ui.PlaceNear(screen, view, m.editorX()+x, editorTop+y, m.w, menuBarHeight, m.h-1-footerGap)
}
