package rendering

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/feature/editor/internal/viewport"
	"tie/internal/ui/theme"
)

func (m *Renderer) matchMask(vr viewport.Row) map[int]bool {
	mask := map[int]bool{}
	n := len([]rune(m.query))

	for _, start := range m.Buf.MatchesTouching(vr.Line, m.query, vr.Start, vr.End) {
		for i := start; i < start+n; i++ {
			mask[i] = true
		}
	}

	return mask
}

type lineCtx struct {
	m               *Renderer
	row             int
	selA, selZ      buffer.Pos
	hasSel, focused bool
	curRow          bool
	matches         map[int]bool
	diags           map[int]diag.Severity
}

func (m *Renderer) lineCtx(vr viewport.Row, focused bool) lineCtx {
	a, z, ok := m.Buf.Selection()
	row := vr.Line

	return lineCtx{m, row, a, z, ok, focused, focused && row == m.Buf.Cursor.Row, m.matchMask(vr), m.diagMask(row)}
}

func (l lineCtx) cellAt(col int) Cell {
	p := buffer.Pos{Row: l.row, Col: col}

	return Cell{
		Fg:    l.m.highlighter.Color(l.row, col),
		Sel:   l.hasSel && !p.Less(l.selA) && p.Less(l.selZ) || slices.ContainsFunc(l.m.Buf.Extra, func(c buffer.Caret) bool { return c.Covers(p) }),
		Match: l.matches[col],
		Cur:   l.focused && (p == l.m.Buf.Cursor || slices.ContainsFunc(l.m.Buf.Extra, func(c buffer.Caret) bool { return c.Cursor == p })),
		Line:  l.curRow,
		Diag:  l.diags[col],
		Link:  l.m.link.on && !p.Less(l.m.link.start) && p.Less(l.m.link.end),
	}
}

func (m *Renderer) renderLine(vr viewport.Row, focused bool) string {
	ctx := m.lineCtx(vr, focused)
	ghost := m.ghostOn(vr, ctx)
	var runs Runs

	for _, sc := range m.cells(vr) {
		c, text := ctx.cellAt(sc.col), ""

		switch {
		case len(ghost) > 0 && c.Cur:
			c.Fg, text, ghost = theme.Muted, string(ghost[0]), ghost[1:]
		case c.Cur && sc.r == '\t':
			runs.Add(c, " ", 1)
			c.Cur, text, sc.width = false, strings.Repeat(" ", sc.width-1), sc.width-1
		default:
			text = Glyph(sc.r, sc.width, c.Cur)
		}

		runs.Add(c, text, sc.width)
	}

	if rest := ansi.Truncate(string(ghost), m.TextWidth()-runs.Width, ""); rest != "" {
		runs.Add(Cell{Fg: theme.Muted, Line: ctx.curRow}, rest, lipgloss.Width(rest))
	}

	if ctx.curRow {
		runs.Add(Cell{Line: true}, strings.Repeat(" ", max(0, m.TextWidth()-runs.Width)), 0)
	}

	return runs.String()
}

func (m *Renderer) ghostOn(vr viewport.Row, ctx lineCtx) []rune {
	line := m.Buf.Lines[vr.Line]

	if !ctx.curRow || ctx.hasSel || vr.End != len(line) || m.Buf.Cursor.Col != len(line) {
		return nil
	}

	return []rune(m.ghost)
}

type screenCell struct {
	col   int
	r     rune
	width int
}

func (m *Renderer) cells(vr viewport.Row) []screenCell {
	line := m.Buf.Lines[vr.Line]
	var cells []screenCell
	x := 0

	for col := vr.Start; col < vr.End; col++ {
		w := m.CellWidth(line[col], x)
		cells = append(cells, screenCell{col, line[col], w})
		x += w
	}

	if vr.End == len(line) && x < m.TextWidth() {
		cells = append(cells, screenCell{vr.End, ' ', 1})
	}

	return cells
}
