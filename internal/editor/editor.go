package editor

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"ide/config"
	"ide/internal/buffer"
	"ide/internal/git"
	"ide/internal/theme"
)

type Severity int

const (
	SevError Severity = iota + 1
	SevWarning
	SevInfo
	SevHint
)

type Diag struct {
	Row, Start, End int
	Severity        Severity
	Message         string
}

type Model struct {
	Buf      *buffer.Buffer
	Path     string
	Query    string
	Diags    []Diag
	GitLines map[int]git.LineChange

	highlighter          *highlighter
	scrollRow, scrollCol int
	w, h                 int
	settings             config.Settings
	keymap               map[string]string
	dragging             bool
	clicks               clickCounter
	now                  func() time.Time
}

func New(path, content string, settings config.Settings, keymap map[string]string) *Model {
	return &Model{
		keymap:      keymap,
		Buf:         buffer.New(content),
		Path:        path,
		settings:    settings,
		highlighter: newHighlighter(path, settings.SyntaxTheme),
		now:         time.Now,
	}
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) GutterWidth() int { return len(fmt.Sprint(len(m.Buf.Lines))) + 3 }
func (m *Model) textWidth() int   { return max(1, m.w-m.GutterWidth()) }

func (m *Model) cellWidth(r rune, x int) int {
	switch r {
	case '\t':
		return m.settings.TabWidth - x%m.settings.TabWidth
	case '\r':
		return 0
	}
	return runewidth.RuneWidth(r)
}

func (m *Model) displayCol(line []rune, col int) int {
	x := 0
	for _, r := range line[:col] {
		x += m.cellWidth(r, x)
	}
	return x
}

func (m *Model) follow() {
	c := m.Buf.Cursor
	m.scrollRow = scrollToShow(c.Row, m.scrollRow, m.h)
	m.scrollCol = scrollToShow(m.displayCol(m.Buf.Lines[c.Row], c.Col), m.scrollCol, m.textWidth())
}

func scrollToShow(target, first, visible int) int {
	return min(target, max(first, target-visible+1))
}

func (m *Model) Scroll(d int) { m.scrollRow = max(0, min(m.scrollRow+d, len(m.Buf.Lines)-1)) }

func (m *Model) posAtPoint(x, y int) buffer.Pos {
	row := max(0, min(m.scrollRow+y, len(m.Buf.Lines)-1))
	target := m.scrollCol + x - m.GutterWidth()
	line := m.Buf.Lines[row]
	col, dx := 0, 0
	for col < len(line) && dx+m.cellWidth(line[col], dx) <= target {
		dx += m.cellWidth(line[col], dx)
		col++
	}
	return buffer.Pos{Row: row, Col: col}
}

func leadingSpace(l []rune) string {
	i := 0
	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}
	return string(l[:i])
}

func up(m *Model, c buffer.Pos) buffer.Pos    { return buffer.Pos{Row: c.Row - 1, Col: c.Col} }
func down(m *Model, c buffer.Pos) buffer.Pos  { return buffer.Pos{Row: c.Row + 1, Col: c.Col} }
func left(m *Model, c buffer.Pos) buffer.Pos  { return m.Buf.Prev(c) }
func right(m *Model, c buffer.Pos) buffer.Pos { return m.Buf.Next(c) }
func home(m *Model, c buffer.Pos) buffer.Pos  { return buffer.Pos{Row: c.Row} }
func end(m *Model, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row, Col: len(m.Buf.Lines[c.Row])}
}
func pageUp(m *Model, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row - m.page(), Col: c.Col} }
func pageDown(m *Model, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row + m.page(), Col: c.Col}
}
func docStart(m *Model, c buffer.Pos) buffer.Pos { return buffer.Pos{} }
func docEnd(m *Model, c buffer.Pos) buffer.Pos   { return m.Buf.End() }

func moveTo(target func(*Model, buffer.Pos) buffer.Pos) func(*Model) {
	return func(m *Model) { m.Buf.MoveTo(target(m, m.Buf.Cursor), false) }
}

func selectTo(target func(*Model, buffer.Pos) buffer.Pos) func(*Model) {
	return func(m *Model) { m.Buf.MoveTo(target(m, m.Buf.Cursor), true) }
}

func insert(text string) func(*Model) {
	return func(m *Model) { m.Buf.Insert(text) }
}

var actions = map[string]func(m *Model){
	"cursorUp": moveTo(up), "selectUp": selectTo(up),
	"cursorDown": moveTo(down), "selectDown": selectTo(down),
	"cursorLeft": moveTo(left), "selectLeft": selectTo(left),
	"cursorRight": moveTo(right), "selectRight": selectTo(right),
	"lineStart": moveTo(home), "selectLineStart": selectTo(home),
	"lineEnd": moveTo(end), "selectLineEnd": selectTo(end),
	"pageUp": moveTo(pageUp), "pageDown": moveTo(pageDown),
	"documentStart": moveTo(docStart), "documentEnd": moveTo(docEnd),
	"space":          insert(" "),
	"indent":         insert("\t"),
	"newline":        func(m *Model) { m.Buf.Insert("\n" + m.indent()) },
	"deleteBackward": func(m *Model) { m.Buf.Backspace() },
	"deleteForward":  func(m *Model) { m.Buf.Delete() },
	"undo":           func(m *Model) { m.Buf.Undo() },
	"redo":           func(m *Model) { m.Buf.Redo() },
	"selectAll":      func(m *Model) { m.Buf.Select(buffer.Pos{}, m.Buf.End()) },
}

func (m *Model) page() int { return max(1, m.h-1) }

func (m *Model) Run(action string) {
	if run, ok := actions[action]; ok {
		run(m)
		m.follow()
	}
}

func (m *Model) Key(msg tea.KeyMsg) {
	if action, bound := actions[m.keymap[msg.String()]]; bound {
		action(m)
	} else if msg.Type == tea.KeyRunes {
		m.Buf.Insert(string(msg.Runes))
	} else {
		return
	}
	m.follow()
}

func (m *Model) indent() string {
	c := m.Buf.Cursor
	return leadingSpace(m.Buf.Lines[c.Row][:c.Col])
}

func (m *Model) Mouse(msg tea.MouseMsg) {
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		m.Scroll(-3)
	case msg.Button == tea.MouseButtonWheelDown:
		m.Scroll(3)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		m.press(m.posAtPoint(msg.X, msg.Y), msg.Shift)
	case msg.Action == tea.MouseActionMotion && m.dragging:
		m.Buf.MoveTo(m.posAtPoint(msg.X, msg.Y), true)
		m.follow()
	case msg.Action == tea.MouseActionRelease:
		m.dragging = false
	}
}

func (m *Model) FindNext(q string, back bool) bool {
	from := m.Buf.Cursor
	if a, _, ok := m.Buf.Selection(); ok {
		from = a
	}
	p, ok := m.Buf.Find(q, from, back)
	if ok {
		m.Buf.Select(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(q))})
		m.follow()
	}
	return ok
}

type cell struct {
	fg                    lipgloss.Color
	sel, match, cur, line bool
	diag                  Severity
}

var styleCache = struct {
	themeGeneration int
	styles          map[cell]lipgloss.Style
}{}

func (c cell) style() lipgloss.Style {
	if styleCache.styles == nil || styleCache.themeGeneration != theme.Generation {
		styleCache.styles, styleCache.themeGeneration = map[cell]lipgloss.Style{}, theme.Generation
	}
	if s, ok := styleCache.styles[c]; ok {
		return s
	}
	s := lipgloss.NewStyle().
		Foreground(c.fg).
		Background(c.background()).
		Reverse(c.cur).
		Underline(c.diag.isProblem())
	styleCache.styles[c] = s
	return s
}

func (c cell) background() lipgloss.TerminalColor {
	switch {
	case c.sel:
		return theme.SelBg
	case c.match:
		return theme.MatchBg
	case c.line:
		return theme.CursorRow
	default:
		return lipgloss.NoColor{}
	}
}

func (s Severity) isProblem() bool { return s == SevError || s == SevWarning }

func (m *Model) View(focused bool) string {
	b := m.Buf
	m.highlighter.update(b.Lines, b.String(), b.Version)
	lines := make([]string, m.h)
	for y := range lines {
		row := m.scrollRow + y
		if row >= len(b.Lines) {
			lines[y] = theme.Gutter.Render(fmt.Sprintf("%*s ", m.GutterWidth()-1, "~"))
			continue
		}
		gs := theme.Gutter
		if row == b.Cursor.Row {
			gs = theme.GutterActive
		}
		lines[y] = theme.GitGutter(m.GitLines[row].String()) + m.marker(row) + gs.Render(fmt.Sprintf("%*d ", m.GutterWidth()-3, row+1)) + m.renderLine(row, focused)
	}
	return strings.Join(lines, "\n")
}

func severityStyle(s Severity) lipgloss.Style {
	switch s {
	case SevError:
		return lipgloss.NewStyle().Foreground(theme.ErrorFg)
	case SevWarning:
		return lipgloss.NewStyle().Foreground(theme.WarnFg)
	case SevInfo:
		return lipgloss.NewStyle().Foreground(theme.Accent)
	default:
		return lipgloss.NewStyle().Foreground(theme.Muted)
	}
}

func (m *Model) marker(row int) string {
	if d, ok := m.DiagAt(row); ok {
		return severityStyle(d.Severity).Render("●")
	}
	return " "
}

func (m *Model) DiagAt(row int) (Diag, bool) {
	var best Diag
	for _, d := range m.Diags {
		if d.Row == row && (best.Severity == 0 || d.Severity < best.Severity) {
			best = d
		}
	}
	return best, best.Severity != 0
}

func (m *Model) diagMask(row int) map[int]Severity {
	mask := map[int]Severity{}
	for _, d := range m.Diags {
		if d.Row != row {
			continue
		}
		for c := d.Start; c < max(d.End, d.Start+1); c++ {
			if cur, ok := mask[c]; !ok || d.Severity < cur {
				mask[c] = d.Severity
			}
		}
	}
	return mask
}

func (m *Model) matchMask(row int) map[int]bool {
	mask := map[int]bool{}
	n := len([]rune(m.Query))
	for _, start := range m.Buf.MatchesInLine(row, m.Query) {
		for i := start; i < start+n; i++ {
			mask[i] = true
		}
	}
	return mask
}

type lineCtx struct {
	m               *Model
	row             int
	selA, selZ      buffer.Pos
	hasSel, focused bool
	curRow          bool
	matches         map[int]bool
	diags           map[int]Severity
}

func (m *Model) lineCtx(row int, focused bool) lineCtx {
	a, z, ok := m.Buf.Selection()
	return lineCtx{m, row, a, z, ok, focused, focused && row == m.Buf.Cursor.Row, m.matchMask(row), m.diagMask(row)}
}

func (l lineCtx) cellAt(col int) cell {
	p := buffer.Pos{Row: l.row, Col: col}
	return cell{
		fg:    l.m.highlighter.color(l.row, col),
		sel:   l.hasSel && !p.Less(l.selA) && p.Less(l.selZ),
		match: l.matches[col],
		cur:   l.focused && p == l.m.Buf.Cursor,
		line:  l.curRow,
		diag:  l.diags[col],
	}
}

func (m *Model) renderLine(row int, focused bool) string {
	ctx := m.lineCtx(row, focused)
	var runs styledRuns
	for _, sc := range m.visibleCells(row) {
		c := ctx.cellAt(sc.col)
		runs.add(c, glyph(sc.r, sc.width, c.cur), sc.width)
	}
	if ctx.curRow {
		runs.add(cell{line: true}, strings.Repeat(" ", max(0, m.textWidth()-runs.width)), 0)
	}
	return runs.String()
}

type screenCell struct {
	col   int
	r     rune
	width int
}

func (m *Model) visibleCells(row int) []screenCell {
	src := m.Buf.Lines[row]
	withCursorSlot := append(src[:len(src):len(src)], ' ')
	var cells []screenCell
	x := 0
	for col, r := range withCursorSlot {
		w := m.cellWidth(r, x)
		if x >= m.scrollCol && x+w <= m.scrollCol+m.textWidth() {
			cells = append(cells, screenCell{col, r, w})
		}
		x += w
	}
	return cells
}

type styledRuns struct {
	out, run strings.Builder
	style    cell
	width    int
}

func (r *styledRuns) add(c cell, text string, width int) {
	if c != r.style {
		r.flush()
		r.style = c
	}
	r.run.WriteString(text)
	r.width += width
}

func (r *styledRuns) flush() {
	r.out.WriteString(r.style.style().Render(r.run.String()))
	r.run.Reset()
}

func (r *styledRuns) String() string {
	r.flush()
	return r.out.String()
}

func glyph(r rune, width int, underCursor bool) string {
	switch {
	case r == '\t':
		return strings.Repeat(" ", width)
	case r == '\r' && underCursor:
		return " "
	case r == '\r':
		return ""
	default:
		return string(r)
	}
}

func (m *Model) TextPosAt(x, y int) (buffer.Pos, bool) {
	if m.scrollRow+y >= len(m.Buf.Lines) || x < m.GutterWidth() {
		return buffer.Pos{}, false
	}
	p := m.posAtPoint(x, y)
	return p, p.Col < len(m.Buf.Lines[p.Row])
}

func (m *Model) CursorScreen() (x, y int) {
	c := m.Buf.Cursor
	return m.GutterWidth() + m.displayCol(m.Buf.Lines[c.Row], c.Col) - m.scrollCol, c.Row - m.scrollRow
}

func (m *Model) GoTo(p buffer.Pos) {
	m.Buf.MoveTo(p, false)
	m.follow()
}

func (m *Model) ApplySettings(s config.Settings) {
	m.settings = s
	m.highlighter = newHighlighter(m.Path, s.SyntaxTheme)
}

func (m *Model) Dragging() bool { return m.dragging }

type clickCounter struct {
	pos   buffer.Pos
	at    time.Time
	count int
}

func (c *clickCounter) register(p buffer.Pos, at time.Time, window time.Duration) int {
	isRepeat := p == c.pos && at.Sub(c.at) < window
	if !isRepeat {
		c.count = 0
	}
	c.count = c.count%3 + 1
	c.pos, c.at = p, at
	return c.count
}

func (m *Model) press(p buffer.Pos, extend bool) {
	m.dragging = true
	switch m.clicks.register(p, m.now(), m.settings.MultiClick()) {
	case 2:
		m.Buf.Select(m.Buf.WordBounds(p))
	case 3:
		m.Buf.Select(m.Buf.LineBounds(p.Row))
	default:
		m.placeCursor(p, extend)
	}
}

func (m *Model) placeCursor(p buffer.Pos, extend bool) {
	m.Buf.MoveTo(p, extend)
	if !extend {
		m.Buf.Select(p, p)
	}
}
