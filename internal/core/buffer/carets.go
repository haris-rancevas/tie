package buffer

import (
	"slices"
)

type Caret struct{ Anchor, Cursor Pos }

func (c Caret) Range() (Pos, Pos) {
	if c.Cursor.Less(c.Anchor) {
		return c.Cursor, c.Anchor
	}

	return c.Anchor, c.Cursor
}

func (c Caret) Covers(p Pos) bool {
	a, z := c.Range()

	return !p.Less(a) && p.Less(z)
}

func (b *Buffer) Multi() bool { return len(b.Extra) > 0 }

func (b *Buffer) SingleCaret() { b.Extra = nil }

func (b *Buffer) primary() Caret {
	if b.HasSel {
		return Caret{b.Anchor, b.Cursor}
	}

	return Caret{b.Cursor, b.Cursor}
}

func (b *Buffer) carets() []Caret { return append([]Caret{b.primary()}, b.Extra...) }

func (b *Buffer) setCarets(carets []Caret) {
	primary := carets[0]
	b.Anchor, b.Cursor, b.HasSel = primary.Anchor, primary.Cursor, primary.Anchor != primary.Cursor
	b.Extra = nil

	for _, c := range carets[1:] {
		if !slices.ContainsFunc(b.carets(), func(o Caret) bool { return o.Cursor == c.Cursor }) {
			b.Extra = append(b.Extra, c)
		}
	}
}

func (b *Buffer) SelectNextMatch() {
	primary := b.primary()

	if primary.Anchor == primary.Cursor {
		start, end := b.WordBounds(primary.Cursor)

		if start != end && isWordRune(b.Lines[start.Row][start.Col]) {
			b.Select(start, end)
		}

		return
	}

	a, z := primary.Range()

	if a.Row != z.Row {
		return
	}

	query := b.Lines[a.Row][a.Col:z.Col]
	taken := func(p Pos) bool {
		return slices.ContainsFunc(b.carets(), func(c Caret) bool { s, _ := c.Range(); return s == p })
	}

	if next, ok := b.nextMatch(query, z, taken); ok {
		found := Caret{next, Pos{next.Row, next.Col + len(query)}}
		b.setCarets(append([]Caret{found}, b.carets()...))
	}
}

func (b *Buffer) nextMatch(query []rune, from Pos, taken func(Pos) bool) (Pos, bool) {
	for i := range len(b.Lines) + 1 {
		row := (from.Row + i) % len(b.Lines)
		line := b.Lines[row]
		col := 0

		if i == 0 {
			col = from.Col
		}

		for ; col+len(query) <= len(line); col++ {
			p := Pos{row, col}

			if slices.Equal(line[col:col+len(query)], query) && !taken(p) {
				return p, true
			}
		}
	}

	return Pos{}, false
}

func (b *Buffer) MoveEach(target func(Pos) Pos, extend bool) {
	carets := b.carets()

	for i, c := range carets {
		c.Cursor = b.Clamp(target(c.Cursor))

		if !extend {
			c.Anchor = c.Cursor
		}

		carets[i] = c
	}

	b.setCarets(carets)
}

func (b *Buffer) editEach(span func(Caret) (Pos, Pos), text string) {
	if b.ReadOnly {
		return
	}

	carets := b.carets()
	order := make([]int, len(carets))

	for i := range order {
		order[i] = i
	}

	slices.SortFunc(order, func(x, y int) int { return comparePos(carets[y].Cursor, carets[x].Cursor) })
	var ops []op

	for _, i := range order {
		from, to := span(carets[i])

		if from.Less(to) {
			ops = append(ops, op{false, from, b.Text(from, to)})
			b.removeRange(from, to)
		}

		if text != "" {
			ops = append(ops, op{true, from, text})
			b.insertAt(from, text)
		}

		end := b.endOf(from, text)

		for j := range carets {
			if j != i {
				carets[j].Anchor, carets[j].Cursor = afterEdit(carets[j].Anchor, from, to, end), afterEdit(carets[j].Cursor, from, to, end)
			}
		}

		carets[i] = Caret{end, end}
	}

	if len(ops) > 0 {
		b.recordGroup(ops...)
	}

	b.setCarets(carets)
}

func (b *Buffer) selectionOr(around func(Pos) (Pos, Pos)) func(Caret) (Pos, Pos) {
	return func(c Caret) (Pos, Pos) {
		if c.Anchor != c.Cursor {
			return c.Range()
		}

		return around(c.Cursor)
	}
}
