package input

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/buffer"
)

func up(m Target, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row - 1, Col: c.Col} }

func down(m Target, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row + 1, Col: c.Col} }

func left(m Target, c buffer.Pos) buffer.Pos { return m.Buf.Prev(c) }

func right(m Target, c buffer.Pos) buffer.Pos { return m.Buf.Next(c) }

func home(m Target, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row} }

func end(m Target, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row, Col: len(m.Buf.Lines[c.Row])}
}

func pageUp(m Target, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row - m.page(), Col: c.Col} }

func pageDown(m Target, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row + m.page(), Col: c.Col}
}

func docStart(m Target, c buffer.Pos) buffer.Pos { return buffer.Pos{} }

func docEnd(m Target, c buffer.Pos) buffer.Pos { return m.Buf.End() }

func moveTo(target func(Target, buffer.Pos) buffer.Pos) func(Target) {
	return func(m Target) { m.Buf.MoveEach(func(c buffer.Pos) buffer.Pos { return target(m, c) }, false) }
}

func selectTo(target func(Target, buffer.Pos) buffer.Pos) func(Target) {
	return func(m Target) { m.Buf.MoveEach(func(c buffer.Pos) buffer.Pos { return target(m, c) }, true) }
}

func insert(text string) func(Target) {
	return func(m Target) { m.Buf.Insert(text) }
}

var actions = map[string]func(m Target){
	"cursorUp": moveTo(up), "selectUp": selectTo(up),
	"cursorDown": moveTo(down), "selectDown": selectTo(down),
	"cursorLeft": moveTo(left), "selectLeft": selectTo(left),
	"cursorRight": moveTo(right), "selectRight": selectTo(right),
	"lineStart": moveTo(home), "selectLineStart": selectTo(home),
	"lineEnd": moveTo(end), "selectLineEnd": selectTo(end),
	"pageUp": moveTo(pageUp), "pageDown": moveTo(pageDown),
	"documentStart": moveTo(docStart), "documentEnd": moveTo(docEnd),
	"space":           insert(" "),
	"indent":          insert("\t"),
	"newline":         func(m Target) { m.Buf.Insert("\n" + m.Indentation()) },
	"deleteBackward":  func(m Target) { m.Buf.Backspace() },
	"deleteForward":   func(m Target) { m.Buf.Delete() },
	"undo":            func(m Target) { m.Buf.Undo() },
	"redo":            func(m Target) { m.Buf.Redo() },
	"selectAll":       func(m Target) { m.Buf.Select(buffer.Pos{}, m.Buf.End()) },
	"selectNextMatch": func(m Target) { m.Buf.SelectNextMatch() },
	"singleCursor":    func(m Target) { m.Buf.SingleCaret() },
}

func (m Target) page() int { return max(1, m.Height-1) }

func (m Target) Indentation() string {
	c := m.Buf.Cursor

	return leadingSpace(m.Buf.Lines[c.Row][:c.Col])
}

func leadingSpace(l []rune) string {
	i := 0

	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}

	return string(l[:i])
}

type Target struct {
	Buf    *buffer.Buffer
	Height int
}

func (m Target) Run(action string) bool {
	run, ok := actions[action]

	if ok {
		run(m)
	}

	return ok
}

func (m Target) Key(msg tea.KeyMsg, keymap map[string]string) bool {
	if m.Run(keymap[msg.String()]) {
		return true
	}

	if msg.Type != tea.KeyRunes {
		return false
	}

	m.Buf.Insert(string(msg.Runes))

	return true
}
