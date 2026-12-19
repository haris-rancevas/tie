package buffer

import (
	"strings"
)

const unreachable = -1

func (b *Buffer) MarkSaved() { b.Dirty, b.savedDepth = false, len(b.undo) }

// MarkUnsaved is for text whose file is gone, so no undo makes it saved again.
func (b *Buffer) MarkUnsaved() { b.Dirty, b.savedDepth = true, unreachable }

func (b *Buffer) forgetSavedStateBeyond(depth int) {
	if b.savedDepth > depth {
		b.savedDepth = unreachable
	}
}

func (b *Buffer) record(o op) {
	b.redo = nil

	if b.extendsLastTyping(o) {
		b.forgetSavedStateBeyond(len(b.undo) - 1)
		last := &b.undo[len(b.undo)-1][0]
		last.text += o.text

		return
	}

	b.forgetSavedStateBeyond(len(b.undo))
	b.undo = append(b.undo, []op{o})
}

func (b *Buffer) extendsLastTyping(o op) bool {
	if len(b.undo) == 0 || !o.insert || strings.Contains(o.text, "\n") {
		return false
	}

	last := b.undo[len(b.undo)-1]

	return len(last) == 1 && last[0].insert && !strings.Contains(last[0].text, "\n") && b.endOf(last[0].at, last[0].text) == o.at
}

func (b *Buffer) recordGroup(ops ...op) {
	b.redo = nil
	b.forgetSavedStateBeyond(len(b.undo))
	b.undo = append(b.undo, ops)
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
	b.SingleCaret()

	if o.insert != invert {
		b.Cursor = b.insertAt(o.at, o.text)
	} else {
		b.removeRange(o.at, b.endOf(o.at, o.text))
		b.Cursor = o.at
	}
}

func (b *Buffer) Undo() bool {
	if b.ReadOnly || len(b.undo) == 0 {
		return false
	}

	group := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]

	for i := len(group) - 1; i >= 0; i-- {
		b.apply(group[i], true)
	}

	b.redo = append(b.redo, group)
	b.Dirty = len(b.undo) != b.savedDepth

	return true
}

func (b *Buffer) Redo() bool {
	if b.ReadOnly || len(b.redo) == 0 {
		return false
	}

	group := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]

	for _, o := range group {
		b.apply(o, false)
	}

	b.undo = append(b.undo, group)
	b.Dirty = len(b.undo) != b.savedDepth

	return true
}
