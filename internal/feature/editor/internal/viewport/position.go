package viewport

import (
	"tie/internal/core/buffer"
)

func (m *Viewport) visualOf(p buffer.Pos) vpos {
	segs := m.segments(p.Row)
	i := len(segs) - 1

	for i > 0 && segs[i].Start > p.Col {
		i--
	}

	return vpos{p.Row, i}
}

func (m *Viewport) VisibleRows() []Row {
	rows := []Row{m.segmentAt(m.top)}

	for v, ok := m.next(m.top); ok && len(rows) < m.h; v, ok = m.next(v) {
		rows = append(rows, m.segmentAt(v))
	}

	return rows
}

func (m *Viewport) Follow() {
	m.followSideways()
	cursor := m.visualOf(m.Buf.Cursor)

	if cursor.before(m.top) {
		m.top = cursor

		return
	}

	if m.distance(m.top, cursor, m.h) >= m.h {
		m.top, _ = m.step(cursor, -(m.h - 1))
	}
}

func (m *Viewport) Scroll(d int) { m.top, _ = m.step(m.top, d) }

func (m *Viewport) followSideways() {
	if m.settings.WordWrap {
		return
	}

	c := m.Buf.Cursor
	x := m.widthBetween(m.Buf.Lines[c.Row], 0, c.Col)

	switch {
	case x < m.left:
		m.left = x
	case x >= m.left+m.TextWidth():
		m.left = x - m.TextWidth() + 1
	}
}

func (m *Viewport) ScrollSideways(d int) {
	if m.settings.WordWrap {
		return
	}

	widest := 0

	for _, line := range m.Buf.Lines {
		widest = max(widest, m.widthBetween(line, 0, len(line)))
	}

	m.left = max(0, min(m.left+d, widest-m.TextWidth()+1))
}

func (m *Viewport) GoTo(p buffer.Pos) {
	m.Buf.MoveTo(p, false)
	m.Follow()
}
