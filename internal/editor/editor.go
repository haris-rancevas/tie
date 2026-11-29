package editor

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"ide/internal/buffer"
	"ide/internal/theme"
)

const tabWidth = 4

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
	Buf   *buffer.Buffer
	Path  string
	Query string
	Diags []Diag

	highlighter          *highlighter
	scrollRow, scrollCol int
	w, h                 int
	dragging             bool
}

func New(path, content string) *Model {
	return &Model{Buf: buffer.New(content), Path: path, highlighter: newHighlighter(path)}
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) gutterWidth() int { return len(fmt.Sprint(len(m.Buf.Lines))) + 2 }
func (m *Model) textWidth() int   { return max(1, m.w-m.gutterWidth()) }

func cellWidth(r rune, x int) int {
	switch r {
	case '\t':
		return tabWidth - x%tabWidth
	case '\r':
		return 0
	}
	return runewidth.RuneWidth(r)
}

func displayCol(line []rune, col int) int {
	x := 0
	for _, r := range line[:col] {
		x += cellWidth(r, x)
	}
	return x
}

func (m *Model) follow() {
	c := m.Buf.Cursor
	if c.Row < m.scrollRow {
		m.scrollRow = c.Row
	} else if c.Row >= m.scrollRow+m.h {
		m.scrollRow = c.Row - m.h + 1
	}
	x := displayCol(m.Buf.Lines[c.Row], c.Col)
	if x < m.scrollCol {
		m.scrollCol = x
	} else if x >= m.scrollCol+m.textWidth() {
		m.scrollCol = x - m.textWidth() + 1
	}
}

func (m *Model) Scroll(d int) { m.scrollRow = max(0, min(m.scrollRow+d, len(m.Buf.Lines)-1)) }

func (m *Model) posAtPoint(x, y int) buffer.Pos {
	row := max(0, min(m.scrollRow+y, len(m.Buf.Lines)-1))
	target := m.scrollCol + x - m.gutterWidth()
	line := m.Buf.Lines[row]
	col, dx := 0, 0
	for col < len(line) && dx+cellWidth(line[col], dx) <= target {
		dx += cellWidth(line[col], dx)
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

type motion struct {
	to     func(m *Model, c buffer.Pos) buffer.Pos
	extend bool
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

var motions = map[tea.KeyType]motion{
	tea.KeyUp: {up, false}, tea.KeyShiftUp: {up, true},
	tea.KeyDown: {down, false}, tea.KeyShiftDown: {down, true},
	tea.KeyLeft: {left, false}, tea.KeyShiftLeft: {left, true},
	tea.KeyRight: {right, false}, tea.KeyShiftRight: {right, true},
	tea.KeyHome: {home, false}, tea.KeyShiftHome: {home, true},
	tea.KeyEnd: {end, false}, tea.KeyShiftEnd: {end, true},
	tea.KeyPgUp: {pageUp, false}, tea.KeyPgDown: {pageDown, false},
	tea.KeyCtrlHome: {docStart, false}, tea.KeyCtrlEnd: {docEnd, false},
}

func (m *Model) page() int { return max(1, m.h-1) }

func (m *Model) Key(msg tea.KeyMsg) {
	if mv, ok := motions[msg.Type]; ok {
		m.Buf.MoveTo(mv.to(m, m.Buf.Cursor), mv.extend)
	} else if !m.edit(msg) {
		return
	}
	m.follow()
}

var edits = map[tea.KeyType]func(m *Model, msg tea.KeyMsg){
	tea.KeyRunes:     func(m *Model, msg tea.KeyMsg) { m.Buf.Insert(string(msg.Runes)) },
	tea.KeySpace:     func(m *Model, _ tea.KeyMsg) { m.Buf.Insert(" ") },
	tea.KeyTab:       func(m *Model, _ tea.KeyMsg) { m.Buf.Insert("\t") },
	tea.KeyEnter:     func(m *Model, _ tea.KeyMsg) { m.Buf.Insert("\n" + m.indent()) },
	tea.KeyBackspace: func(m *Model, _ tea.KeyMsg) { m.Buf.Backspace() },
	tea.KeyDelete:    func(m *Model, _ tea.KeyMsg) { m.Buf.Delete() },
	tea.KeyCtrlZ:     func(m *Model, _ tea.KeyMsg) { m.Buf.Undo() },
	tea.KeyCtrlY:     func(m *Model, _ tea.KeyMsg) { m.Buf.Redo() },
	tea.KeyCtrlA:     func(m *Model, _ tea.KeyMsg) { m.Buf.Select(buffer.Pos{}, m.Buf.End()) },
}

func (m *Model) edit(msg tea.KeyMsg) bool {
	f, ok := edits[msg.Type]
	if ok {
		f(m, msg)
	}
	return ok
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
		p := m.posAtPoint(msg.X, msg.Y)
		m.Buf.MoveTo(p, msg.Shift)
		if !msg.Shift {
			m.Buf.Select(p, p)
		}
		m.dragging = true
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

var styleCache = map[cell]lipgloss.Style{}

func (c cell) style() lipgloss.Style {
	if s, ok := styleCache[c]; ok {
		return s
	}
	s := lipgloss.NewStyle()
	if c.fg != "" {
		s = s.Foreground(c.fg)
	}
	switch {
	case c.sel:
		s = s.Background(theme.SelBg)
	case c.match:
		s = s.Background(theme.MatchBg)
	case c.line:
		s = s.Background(theme.CursorRow)
	}
	if c.cur {
		s = s.Reverse(true)
	}
	if c.diag == SevError || c.diag == SevWarning {
		s = s.Underline(true)
	}
	styleCache[c] = s
	return s
}

func (m *Model) View(focused bool) string {
	b := m.Buf
	m.highlighter.update(b.Lines, b.String(), b.Version)
	lines := make([]string, m.h)
	for y := range lines {
		row := m.scrollRow + y
		if row >= len(b.Lines) {
			lines[y] = theme.Gutter.Render(fmt.Sprintf("%*s ", m.gutterWidth()-1, "~"))
			continue
		}
		gs := theme.Gutter
		if row == b.Cursor.Row {
			gs = theme.GutterActive
		}
		lines[y] = m.marker(row) + gs.Render(fmt.Sprintf("%*d ", m.gutterWidth()-2, row+1)) + m.renderLine(row, focused)
	}
	return strings.Join(lines, "\n")
}

var sevStyle = map[Severity]lipgloss.Style{
	SevError:   lipgloss.NewStyle().Foreground(theme.ErrorFg),
	SevWarning: lipgloss.NewStyle().Foreground(theme.WarnFg),
	SevInfo:    lipgloss.NewStyle().Foreground(theme.Accent),
	SevHint:    lipgloss.NewStyle().Foreground(theme.Muted),
}

func (m *Model) marker(row int) string {
	if d, ok := m.DiagAt(row); ok {
		return sevStyle[d.Severity].Render("●")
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
	b := m.Buf
	ctx := m.lineCtx(row, focused)
	tw := m.textWidth()

	var out, seg strings.Builder
	var segCell cell
	flush := func() {
		out.WriteString(segCell.style().Render(seg.String()))
		seg.Reset()
	}
	src := b.Lines[row]
	line := append(src[:len(src):len(src)], ' ')
	x, used := 0, 0
	for col, r := range line {
		w := cellWidth(r, x)
		x += w
		if x-w < m.scrollCol || x > m.scrollCol+tw {
			continue
		}
		c := ctx.cellAt(col)
		if c != segCell {
			flush()
			segCell = c
		}
		g := glyph(r, w)
		if c.cur && g == "" {
			g = " "
		}
		seg.WriteString(g)
		used += w
	}
	flush()
	if ctx.curRow && used < tw {
		out.WriteString(cell{line: true}.style().Render(strings.Repeat(" ", tw-used)))
	}
	return out.String()
}

func glyph(r rune, w int) string {
	switch r {
	case '\t':
		return strings.Repeat(" ", w)
	case '\r':
		return ""
	}
	return string(r)
}

func (m *Model) TextPosAt(x, y int) (buffer.Pos, bool) {
	if m.scrollRow+y >= len(m.Buf.Lines) || x < m.gutterWidth() {
		return buffer.Pos{}, false
	}
	p := m.posAtPoint(x, y)
	return p, p.Col < len(m.Buf.Lines[p.Row])
}

func (m *Model) CursorScreen() (x, y int) {
	c := m.Buf.Cursor
	return m.gutterWidth() + displayCol(m.Buf.Lines[c.Row], c.Col) - m.scrollCol, c.Row - m.scrollRow
}

func (m *Model) GoTo(p buffer.Pos) {
	m.Buf.MoveTo(p, false)
	m.follow()
}

func (m *Model) Dragging() bool { return m.dragging }
