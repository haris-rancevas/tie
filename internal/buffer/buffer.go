// Package buffer is the text model: lines, cursor, selection, edits, undo
// and search. It knows nothing about rendering or terminals.
package buffer

import (
	"strings"
	"unicode"
)

type Pos struct{ Row, Col int } // Col is a rune index

func (a Pos) Less(b Pos) bool { return a.Row < b.Row || a.Row == b.Row && a.Col < b.Col }

type op struct {
	insert bool
	at     Pos
	text   string
}

type Buffer struct {
	Lines   [][]rune
	Cursor  Pos
	Anchor  Pos // other end of the selection when HasSel
	HasSel  bool
	Version int // bumps on every edit; used to invalidate caches
	Dirty   bool

	undo, redo []op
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

// Text returns the text between a and z (a <= z).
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

// --- selection & movement ---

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

// MoveTo moves the cursor; extend keeps/starts a selection from the old cursor.
func (b *Buffer) MoveTo(p Pos, extend bool) {
	if extend && !b.HasSel {
		b.Anchor, b.HasSel = b.Cursor, true
	} else if !extend {
		b.HasSel = false
	}
	b.Cursor = b.Clamp(p)
}

func (b *Buffer) Select(a, z Pos) {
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

// --- edits ---

// Insert replaces the selection (if any) with s at the cursor.
func (b *Buffer) Insert(s string) {
	b.DeleteSelection()
	s = strings.ReplaceAll(s, "\r\n", "\n") // pasted CRLF; existing CRs in the file are kept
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
	if !b.DeleteSelection() {
		b.deleteRange(b.Prev(b.Cursor), b.Cursor)
	}
}

func (b *Buffer) Delete() {
	if !b.DeleteSelection() {
		b.deleteRange(b.Cursor, b.Next(b.Cursor))
	}
}

func (b *Buffer) deleteRange(a, z Pos) {
	if !a.Less(z) {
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

// --- undo ---

func (b *Buffer) record(o op) {
	b.redo = nil
	// merge consecutive typing into one undo step
	if n := len(b.undo); n > 0 && o.insert && b.undo[n-1].insert && !strings.Contains(o.text, "\n") {
		last := &b.undo[n-1]
		if b.endOf(last.at, last.text) == o.at && !strings.ContainsAny(last.text, "\n") {
			last.text += o.text
			return
		}
	}
	b.undo = append(b.undo, o)
}

func (b *Buffer) endOf(p Pos, s string) Pos {
	parts := strings.Split(s, "\n")
	if len(parts) == 1 {
		return Pos{p.Row, p.Col + len([]rune(s))}
	}
	return Pos{p.Row + len(parts) - 1, len([]rune(parts[len(parts)-1]))}
}

func (b *Buffer) apply(o op, invert bool) {
	b.HasSel = false
	if o.insert != invert {
		b.Cursor = b.insertAt(o.at, o.text)
	} else {
		b.removeRange(o.at, b.endOf(o.at, o.text))
		b.Cursor = o.at
	}
}

func (b *Buffer) Undo() bool {
	if len(b.undo) == 0 {
		return false
	}
	o := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.apply(o, true)
	b.redo = append(b.redo, o)
	return true
}

func (b *Buffer) Redo() bool {
	if len(b.redo) == 0 {
		return false
	}
	o := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.apply(o, false)
	b.undo = append(b.undo, o)
	return true
}

// --- search ---

func lower(r []rune) []rune {
	out := make([]rune, len(r))
	for i, c := range r {
		out[i] = unicode.ToLower(c)
	}
	return out
}

// MatchesInLine returns the start columns of case-insensitive matches of q.
func (b *Buffer) MatchesInLine(row int, q string) []int {
	qr := lower([]rune(q))
	if len(qr) == 0 {
		return nil
	}
	l := lower(b.Lines[row])
	var out []int
	for i := 0; i+len(qr) <= len(l); i++ {
		if string(l[i:i+len(qr)]) == string(qr) {
			out = append(out, i)
		}
	}
	return out
}

// Find returns the next match of q after from (or before it when back), wrapping
// around; the last pass revisits from's row so a lone match at from is found.
func (b *Buffer) Find(q string, from Pos, back bool) (Pos, bool) {
	n, step := len(b.Lines), 1
	if back {
		step = -1
	}
	for i := 0; i <= n; i++ {
		row := ((from.Row+i*step)%n + n) % n
		if col, ok := pick(b.MatchesInLine(row, q), from.Col, i == 0, back); ok {
			return Pos{row, col}, true
		}
	}
	return Pos{}, false
}

// pick chooses the first match after col (last before col when back); on other rows any match counts.
func pick(ms []int, col int, sameRow, back bool) (int, bool) {
	if back {
		for j := len(ms) - 1; j >= 0; j-- {
			if !sameRow || ms[j] < col {
				return ms[j], true
			}
		}
		return 0, false
	}
	for _, c := range ms {
		if !sameRow || c > col {
			return c, true
		}
	}
	return 0, false
}

// --- LSP positions count UTF-16 code units ---

func u16(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}

func (b *Buffer) UTF16Col(p Pos) int {
	n := 0
	for _, r := range b.Lines[p.Row][:p.Col] {
		n += u16(r)
	}
	return n
}

// RuneCol converts a UTF-16 column on row to a rune column (clamped to the line).
func (b *Buffer) RuneCol(row, units int) int {
	if row < 0 || row >= len(b.Lines) {
		return 0
	}
	col := 0
	for _, r := range b.Lines[row] {
		if units -= u16(r); units < 0 {
			break
		}
		col++
	}
	return col
}
