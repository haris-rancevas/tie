package buffer

import (
	"strings"
)

func (b *Buffer) UsesCRLF() bool {
	crlf := 0

	for _, line := range b.Lines[:len(b.Lines)-1] {
		if len(line) > 0 && line[len(line)-1] == '\r' {
			crlf++
		}
	}

	return crlf > 0 && crlf*2 >= len(b.Lines)-1
}

func (b *Buffer) SetCRLF(crlf bool) {
	text := strings.ReplaceAll(b.String(), "\r\n", "\n")

	if crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}

	b.replaceAll(text)
}

func (b *Buffer) replaceAll(text string) {
	if b.ReadOnly || text == b.String() {
		return
	}

	removed := op{false, Pos{}, b.String()}
	b.removeRange(Pos{}, b.End())
	b.insertAt(Pos{}, text)
	b.recordGroup(removed, op{true, Pos{}, text})
	b.Cursor = b.Clamp(b.Cursor)
	b.HasSel = false
}

func (b *Buffer) WordAt(p Pos) (start, end Pos, ok bool) {
	start, end = b.WordBounds(p)
	line := b.Lines[p.Row]

	return start, end, p.Col < len(line) && isWordRune(line[p.Col])
}

func (b *Buffer) Reload(s string) {
	b.Lines = New(s).Lines
	b.Cursor, b.HasSel = b.Clamp(b.Cursor), false
	b.undo, b.redo = nil, nil
	b.Version++
	b.Dirty = false
}
