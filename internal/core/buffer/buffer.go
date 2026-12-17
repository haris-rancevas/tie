package buffer

import (
	"strings"
)

type Pos struct{ Row, Col int }

func (a Pos) Less(b Pos) bool { return a.Row < b.Row || a.Row == b.Row && a.Col < b.Col }

type op struct {
	insert bool
	at     Pos
	text   string
}

type Buffer struct {
	Lines    [][]rune
	Cursor   Pos
	Anchor   Pos
	HasSel   bool
	Extra    []Caret
	Version  int
	Dirty    bool
	ReadOnly bool

	undo, redo [][]op
	savedDepth int
	counted    matchCount
	placed     matchPlace
}

type matchPlace struct {
	version, current int
	query            string
	at               Pos
}

type matchCount struct {
	version int
	query   string
	n       int
}

func New(s string) *Buffer {
	b := &Buffer{}

	for _, l := range strings.Split(s, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}

	return b
}

func (b *Buffer) String() string { return b.Text(Pos{}, b.End()) }

func (b *Buffer) End() Pos { return Pos{len(b.Lines) - 1, len(b.Lines[len(b.Lines)-1])} }

func (b *Buffer) Clamp(p Pos) Pos {
	p.Row = max(0, min(p.Row, len(b.Lines)-1))
	p.Col = max(0, min(p.Col, len(b.Lines[p.Row])))

	return p
}

func (b *Buffer) Text(a, z Pos) string {
	if a.Row == z.Row {
		return string(b.Lines[a.Row][a.Col:z.Col])
	}

	parts := []string{string(b.Lines[a.Row][a.Col:])}

	for r := a.Row + 1; r < z.Row; r++ {
		parts = append(parts, string(b.Lines[r]))
	}

	return strings.Join(append(parts, string(b.Lines[z.Row][:z.Col])), "\n")
}

func (b *Buffer) Selection() (a, z Pos, ok bool) {
	if !b.HasSel || b.Anchor == b.Cursor {
		return Pos{}, Pos{}, false
	}

	a, z = b.Anchor, b.Cursor

	if z.Less(a) {
		a, z = z, a
	}

	return a, z, true
}

func (b *Buffer) SelectedText() string {
	if a, z, ok := b.Selection(); ok {
		return b.Text(a, z)
	}

	return ""
}

func (b *Buffer) MoveTo(p Pos, extend bool) {
	b.SingleCaret()

	if extend && !b.HasSel {
		b.Anchor, b.HasSel = b.Cursor, true
	} else if !extend {
		b.HasSel = false
	}

	b.Cursor = b.Clamp(p)
}

func (b *Buffer) Select(a, z Pos) {
	b.SingleCaret()
	b.Anchor, b.Cursor, b.HasSel = b.Clamp(a), b.Clamp(z), true
}

func (b *Buffer) Prev(p Pos) Pos {
	if p.Col > 0 {
		return Pos{p.Row, p.Col - 1}
	}

	if p.Row > 0 {
		return Pos{p.Row - 1, len(b.Lines[p.Row-1])}
	}

	return p
}

func (b *Buffer) Next(p Pos) Pos {
	if p.Col < len(b.Lines[p.Row]) {
		return Pos{p.Row, p.Col + 1}
	}

	if p.Row < len(b.Lines)-1 {
		return Pos{p.Row + 1, 0}
	}

	return p
}
