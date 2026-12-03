package app

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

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
	return m.hintAfterAccept(e, item)
}

// hintAfterAccept shows a function's signature once it is accepted with its
// parentheses, as the cursor then sits on its first argument.
func (m *Model) hintAfterAccept(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || !item.Snippet || !strings.Contains(item.Insert, "(") {
		return nil
	}
	return m.lsp.SignatureHelp(e)
}

func (m *Model) finishAccept(resolved *langserver.Resolved) tea.Cmd {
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

func (m *Model) afterTyping(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	return tea.Batch(m.suggest(e, msg), m.askSignature(e, msg), m.formatTyped(e, msg))
}

// ghostText is the rest of the chosen suggestion, shown dimmed after the cursor.
func (m *Model) ghostText(e *editor.Model) string {
	if m.completion == nil || e != m.activeEditor() || !m.cfg.Settings.SuggestionPreview {
		return ""
	}
	item := m.completion.Chosen()
	text := item.Insert
	if item.Snippet {
		text, _, _ = snippet.Parse(text)
	}
	_, prefix := e.WordBeforeCursor()
	firstLine, _, _ := strings.Cut(text, "\n")
	rest, _ := strings.CutPrefix(firstLine, prefix)
	if rest == firstLine && prefix != "" {
		return ""
	}
	return rest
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
	if !startsCompletion(e, msg, m.cfg.Settings.Suggestions) {
		return nil
	}
	return m.openSuggestions(e)
}

// openSuggestions shows the snippets and file words at once and asks the
// language server for its suggestions.
func (m *Model) openSuggestions(e *editor.Model) tea.Cmd {
	ask := m.lsp.Complete(e)
	if start, prefix := e.WordBeforeCursor(); prefix != "" && !afterMemberAccess(e, start) {
		m.completion, m.completionStart = completion.New(m.localItems(e, nil, ask == nil), prefix), start
	}
	return tea.Batch(m.describeChosen(), ask)
}

const (
	suggestWhileTyping = "typing"
	suggestAfterDot    = "dot"
)

// startsCompletion says whether a typed key opens the list: in "typing" on a
// dot and every word but numbers, in "dot" on a dot and the word after it.
func startsCompletion(e *editor.Model, msg tea.KeyMsg, when string) bool {
	if msg.Type != tea.KeyRunes || msg.Paste || len(msg.Runes) != 1 {
		return false
	}
	start, word := e.WordBeforeCursor()
	typed := msg.Runes[0]
	inWord := editor.IsIdentifierRune(typed) && word != "" && !unicode.IsDigit([]rune(word)[0])
	switch when {
	case suggestWhileTyping:
		return typed == '.' || inWord
	case suggestAfterDot:
		return typed == '.' || inWord && afterMemberAccess(e, start)
	}
	return false
}

func (m *Model) showCompletions(found *langserver.Completions) tea.Cmd {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path {
		return nil
	}
	start, prefix := e.WordBeforeCursor()
	if prefix == "" && !afterMemberAccess(e, start) {
		return nil
	}
	items := found.Items
	if !afterMemberAccess(e, start) {
		items = append(slices.Clone(items), m.localItems(e, items, len(items) == 0)...)
	}
	m.completion, m.completionStart = completion.New(items, prefix), start
	return m.describeChosen()
}

func afterMemberAccess(e *editor.Model, start buffer.Pos) bool {
	return start.Col > 0 && e.Buf.Lines[start.Row][start.Col-1] == '.'
}

const (
	snippetKind   = "snippet"
	wordKind      = "text"
	minWordLength = 3
	// wordScanLines bounds the scan for words around the cursor so large files stay quick to type in.
	wordScanLines = 2000
)

const (
	fileWordsAlways   = "always"
	fileWordsFallback = "fallback"
	fileWordsOff      = "off"
)

// localItems are the snippets and, when the setting allows, the file's own
// words minus what the server already offers; in fallback only when the
// server has nothing.
func (m *Model) localItems(e *editor.Model, server []lsp.CompletionItem, serverHasNothing bool) []lsp.CompletionItem {
	offered := map[string]bool{}
	for _, item := range server {
		offered[item.Label] = true
	}
	items := m.snippetItems(e.Path)
	if words := m.cfg.Settings.SuggestFileWords; words != fileWordsAlways && (words != fileWordsFallback || !serverHasNothing) {
		return items
	}
	for _, word := range fileWords(e) {
		if !offered[word] {
			items = append(items, lsp.CompletionItem{Label: word, Kind: wordKind, Insert: word})
		}
	}
	return items
}

// fileWords lists the words near the cursor, leaving out the one being typed.
func fileWords(e *editor.Model) []string {
	typing, _ := e.WordBeforeCursor()
	seen := map[string]bool{}
	var words []string
	first := max(0, typing.Row-wordScanLines)
	last := min(len(e.Buf.Lines), typing.Row+wordScanLines)
	for row := first; row < last; row++ {
		line := e.Buf.Lines[row]
		for col := 0; col < len(line); {
			end := col
			for end < len(line) && editor.IsIdentifierRune(line[end]) {
				end++
			}
			word := string(line[col:end])
			if end-col >= minWordLength && !unicode.IsDigit(line[col]) && !seen[word] && (buffer.Pos{Row: row, Col: col}) != typing {
				seen[word] = true
				words = append(words, word)
			}
			col = max(end, col+1)
		}
	}
	return words
}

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

func (m *Model) gotResolved(resolved *langserver.Resolved) tea.Cmd {
	if m.completion != nil && m.activeEditor() != nil && m.activeEditor().Path == resolved.Path {
		m.completion.Describe(resolved.Item)
	}
	return m.finishAccept(resolved)
}

// placeCompletion lines the list's labels up with the word being typed and
// puts the chosen item's docs beside it.
func (m *Model) placeCompletion(screen string) string {
	x, y := m.activeEditor().CursorScreen()
	listX := m.editorX() + x - ansi.StringWidth(m.typedPrefix()) - completion.LabelInset
	list, docs, chosen := m.completion.View(), "", m.completion.Chosen()
	if m.cfg.Settings.SuggestionDocs && !m.completionDocsHidden && !completion.RowSaysItAll(chosen) {
		room := ui.SideRoom(list, listX, m.w)
		docs = completion.Docs(m.lsp.Describe(chosen, room), room)
	}
	return ui.PlaceWithSide(screen, list, docs, listX, editorTop+y, m.w, menuBarHeight, m.h-1-footerGap)
}
