package viewport

import (
	"tie/internal/core/buffer"
)

func (m *Viewport) offsetIn(seg Row, col int) int {
	line := m.Buf.Lines[seg.Line]

	if col < seg.Start {
		return -m.widthBetween(line, col, seg.Start)
	}

	return m.widthBetween(line, seg.Start, col)
}

func (m *Viewport) widthBetween(line []rune, start, end int) int {
	x := 0

	for _, r := range line[start:end] {
		x += m.CellWidth(r, x)
	}

	return x
}

func (m *Viewport) colAt(seg Row, x int) int {
	line := m.Buf.Lines[seg.Line]
	col, dx := seg.Start, 0

	for col < seg.End && dx+m.CellWidth(line[col], dx) <= x {
		dx += m.CellWidth(line[col], dx)
		col++
	}

	if col == seg.End && seg.End < len(line) {
		col--
	}

	return col
}

func (m *Viewport) pointAt(x, y int) (seg Row, col int, reached bool) {
	v, moved := m.step(m.top, y)
	seg = m.segmentAt(v)

	return seg, m.colAt(seg, x-m.GutterWidth()), moved == y
}

func (m *Viewport) PosAtPoint(x, y int) buffer.Pos {
	seg, col, _ := m.pointAt(x, y)

	return buffer.Pos{Row: seg.Line, Col: col}
}

func (m *Viewport) TextPosAt(x, y int) (buffer.Pos, bool) {
	seg, col, reached := m.pointAt(x, y)
	offset := x - m.GutterWidth()
	onText := reached && offset >= 0 && offset < m.TextWidth() && offset < m.widthBetween(m.Buf.Lines[seg.Line], seg.Start, seg.End)

	return buffer.Pos{Row: seg.Line, Col: col}, onText
}

func (m *Viewport) CursorScreen() (x, y int) {
	c := m.Buf.Cursor
	cursor := m.visualOf(c)
	seg := m.segmentAt(cursor)

	return m.GutterWidth() + m.offsetIn(seg, c.Col), m.distance(m.top, cursor, m.h)
}

func (m *Viewport) HiddenAbove() bool { return m.top != (vpos{}) }

func (m *Viewport) HiddenBelow() bool {
	v, shown := m.top, 1

	for next, ok := m.next(v); ok; next, ok = m.next(v) {
		if shown == m.h {
			return true
		}

		v, shown = next, shown+1
	}

	return false
}
