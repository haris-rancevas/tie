package buffer

import (
	"strings"
)

func (b *Buffer) Insert(s string) {
	if b.ReadOnly {
		return
	}

	s = strings.ReplaceAll(s, "\r\n", "\n")

	if b.Multi() {
		b.editEach(b.selectionOr(func(p Pos) (Pos, Pos) { return p, p }), s)

		return
	}

	b.DeleteSelection()
	end := b.insertAt(b.Cursor, s)
	b.record(op{true, b.Cursor, s})
	b.Cursor = end
}

func (b *Buffer) DeleteSelection() bool {
	a, z, ok := b.Selection()
	b.HasSel = false

	if ok {
		b.deleteRange(a, z)
	}

	return ok
}

func (b *Buffer) Backspace() {
	if b.Multi() {
		b.editEach(b.selectionOr(func(p Pos) (Pos, Pos) { return b.Prev(p), p }), "")

		return
	}

	if !b.DeleteSelection() {
		b.deleteRange(b.Prev(b.Cursor), b.Cursor)
	}
}

func (b *Buffer) Delete() {
	if b.Multi() {
		b.editEach(b.selectionOr(func(p Pos) (Pos, Pos) { return p, b.Next(p) }), "")

		return
	}

	if !b.DeleteSelection() {
		b.deleteRange(b.Cursor, b.Next(b.Cursor))
	}
}

func (b *Buffer) deleteRange(a, z Pos) {
	if b.ReadOnly || !a.Less(z) {
		return
	}

	b.record(op{false, a, b.Text(a, z)})
	b.removeRange(a, z)
	b.Cursor = a
}

func (b *Buffer) insertAt(p Pos, s string) Pos {
	parts := strings.Split(s, "\n")
	line := b.Lines[p.Row]
	head := append([]rune{}, line[:p.Col]...)
	tail := append([]rune{}, line[p.Col:]...)
	last := []rune(parts[len(parts)-1])
	end := Pos{p.Row + len(parts) - 1, len(last)}

	if len(parts) == 1 {
		end.Col += p.Col
		b.Lines[p.Row] = append(append(head, last...), tail...)
	} else {
		mid := make([][]rune, 0, len(parts))
		mid = append(mid, append(head, []rune(parts[0])...))

		for _, l := range parts[1 : len(parts)-1] {
			mid = append(mid, []rune(l))
		}

		mid = append(mid, append(last, tail...))
		b.Lines = append(b.Lines[:p.Row], append(mid, b.Lines[p.Row+1:]...)...)
	}

	b.touch()

	return end
}

func (b *Buffer) removeRange(a, z Pos) {
	tail := b.Lines[z.Row][z.Col:]
	b.Lines[a.Row] = append(append([]rune{}, b.Lines[a.Row][:a.Col]...), tail...)
	b.Lines = append(b.Lines[:a.Row+1], b.Lines[z.Row+1:]...)
	b.touch()
}

func (b *Buffer) touch() { b.Version++; b.Dirty = true }
