package editor

import (
	"time"
	"unicode"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/feature/editor/internal/input"
	"tie/internal/feature/editor/internal/rendering"
	"tie/internal/feature/editor/internal/viewport"
)

type Scope struct {
	Name, Kind        string
	FirstRow, LastRow int
}

type Model struct {
	Buf      *buffer.Buffer
	screen   *rendering.Renderer
	Path     string
	scopes   []Scope
	settings config.Settings
	keymap   map[string]string
	pointer  input.Pointer
}

func New(path, content string, settings config.Settings, keymap map[string]string) *Model {
	buf := buffer.New(content)

	return &Model{
		Buf:      buf,
		keymap:   keymap,
		screen:   rendering.New(viewport.New(buf, settings), path, settings.SyntaxTheme),
		Path:     path,
		settings: settings,
		pointer:  input.Pointer{Now: time.Now},
	}
}

func (m *Model) FileState() (path string, dirty, readOnly bool) {
	return m.Path, m.Buf.Dirty, m.Buf.ReadOnly
}

func (m *Model) CursorPosition() buffer.Pos { return m.Buf.Cursor }

func (m *Model) UsesCRLF() bool { return m.Buf.UsesCRLF() }

func (m *Model) SetScopes(items []Scope) {
	m.scopes = append(m.scopes[:0], items...)
}

func (m *Model) SetKeymap(keymap map[string]string) { m.keymap = keymap }

func (m *Model) ApplySettings(s config.Settings) {
	m.settings = s
	m.screen.ApplySettings(s)
	m.screen.SetTheme(m.Path, s.SyntaxTheme)
}

func (m *Model) SyntaxTheme() string { return m.settings.SyntaxTheme }

func (m *Model) SymbolAtCursor() string {
	row := m.Buf.Cursor.Row
	var innermost Scope
	found := false

	for _, s := range m.scopes {
		if s.FirstRow <= row && row <= s.LastRow && (!found || s.LastRow-s.FirstRow <= innermost.LastRow-innermost.FirstRow) {
			innermost, found = s, true
		}
	}

	return innermost.Name
}

func IsIdentifierRune(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (m *Model) WordBeforeCursor() (buffer.Pos, string) {
	c := m.Buf.Cursor
	line := m.Buf.Lines[c.Row]
	start := c.Col

	for start > 0 && IsIdentifierRune(line[start-1]) {
		start--
	}

	return buffer.Pos{Row: c.Row, Col: start}, string(line[start:c.Col])
}

func (m *Model) FindNext(q string, back bool) bool {
	from := m.Buf.Cursor

	if a, _, ok := m.Buf.Selection(); ok {
		from = a
	}

	p, ok := m.Buf.Find(q, from, back)

	if ok {
		m.Buf.Select(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(q))})
		m.screen.Follow()
	}

	return ok
}

func (e *Model) MatchPosition(query string) (int, int) {
	start, _, selected := e.Buf.Selection()

	if !selected {
		return 0, e.Buf.CountMatches(query)
	}

	return e.Buf.MatchPosition(query, start)
}
