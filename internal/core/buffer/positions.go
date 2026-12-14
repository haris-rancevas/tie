package buffer

import (
	"unicode"
)

func utf16Units(r rune) int {
	if r >= 0x10000 {
		return 2
	}

	return 1
}

func (b *Buffer) UTF16Col(p Pos) int {
	n := 0

	for _, r := range b.Lines[p.Row][:p.Col] {
		n += utf16Units(r)
	}

	return n
}

func (b *Buffer) RuneCol(row, units int) int {
	if row < 0 || row >= len(b.Lines) {
		return 0
	}

	col := 0

	for _, r := range b.Lines[row] {
		if units -= utf16Units(r); units < 0 {
			break
		}

		col++
	}

	return col
}

func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func (b *Buffer) WordBounds(p Pos) (Pos, Pos) {
	line := b.Lines[p.Row]

	if p.Col >= len(line) || !isWordRune(line[p.Col]) {
		return p, Pos{p.Row, min(p.Col+1, len(line))}
	}

	start, end := p.Col, p.Col

	for start > 0 && isWordRune(line[start-1]) {
		start--
	}

	for end < len(line) && isWordRune(line[end]) {
		end++
	}

	return Pos{p.Row, start}, Pos{p.Row, end}
}

func (b *Buffer) LineBounds(row int) (Pos, Pos) {
	return Pos{row, 0}, b.Next(Pos{row, len(b.Lines[row])})
}
