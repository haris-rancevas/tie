package viewport

import (
	"tie/internal/core/buffer"
)

type Row struct {
	Line, Start, End int
	Continued        bool
}

type vpos struct{ row, seg int }

func (a vpos) before(b vpos) bool { return a.row < b.row || a.row == b.row && a.seg < b.seg }

type wrappedLine struct {
	buf                          *buffer.Buffer
	row, version, width, tabSize int
	segs                         []Row
}

func (m *Viewport) segments(row int) []Row {
	if !m.settings.WordWrap {
		return []Row{m.window(row)}
	}

	key := wrappedLine{m.Buf, row, m.Buf.Version, m.TextWidth(), m.settings.TabWidth, nil}

	if cached := m.wrapped; cached.segs != nil && cached.buf == key.buf && cached.row == row && cached.version == key.version && cached.width == key.width && cached.tabSize == key.tabSize {
		return cached.segs
	}

	key.segs = m.wrap(row, key.width)
	m.wrapped = key

	return key.segs
}

func (m *Viewport) wrap(row, width int) []Row {
	line := m.Buf.Lines[row]
	var segs []Row
	start, x := 0, 0

	for col, r := range line {
		w := m.CellWidth(r, x)

		if x+w > width && col > start {
			end := breakPoint(line, start, col)
			segs = append(segs, Row{row, start, end, len(segs) > 0})
			start, x = end, m.widthBetween(line, end, col)
			w = m.CellWidth(r, x)
		}

		x += w
	}

	return append(segs, Row{row, start, len(line), len(segs) > 0})
}

func (m *Viewport) window(row int) Row {
	line, right := m.Buf.Lines[row], m.left+m.TextWidth()
	start, x := 0, 0

	for start < len(line) && x < m.left {
		x += m.CellWidth(line[start], x)
		start++
	}

	end := start

	for end < len(line) && x+m.CellWidth(line[end], x) <= right {
		x += m.CellWidth(line[end], x)
		end++
	}

	return Row{Line: row, Start: start, End: end}
}

func breakPoint(line []rune, start, overflow int) int {
	for i := overflow - 1; i > start; i-- {
		if line[i] == ' ' || line[i] == '\t' {
			return i + 1
		}
	}

	return overflow
}

func (m *Viewport) segmentAt(v vpos) Row { return m.segments(v.row)[v.seg] }

func (m *Viewport) next(v vpos) (vpos, bool) {
	switch {
	case v.seg+1 < len(m.segments(v.row)):
		return vpos{v.row, v.seg + 1}, true
	case v.row+1 < len(m.Buf.Lines):
		return vpos{v.row + 1, 0}, true
	default:
		return v, false
	}
}

func (m *Viewport) prev(v vpos) (vpos, bool) {
	switch {
	case v.seg > 0:
		return vpos{v.row, v.seg - 1}, true
	case v.row > 0:
		return vpos{v.row - 1, len(m.segments(v.row-1)) - 1}, true
	default:
		return v, false
	}
}

func (m *Viewport) step(v vpos, n int) (vpos, int) {
	move, direction := m.next, 1

	if n < 0 {
		move, direction = m.prev, -1
	}

	moved := 0

	for moved != n {
		nv, ok := move(v)

		if !ok {
			break
		}

		v, moved = nv, moved+direction
	}

	return v, moved
}

func (m *Viewport) distance(from, to vpos, limit int) int {
	for d := 0; d <= limit; d++ {
		if from == to {
			return d
		}

		from, _ = m.next(from)
	}

	return limit + 1
}
