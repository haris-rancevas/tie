package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/buffer"
)

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func press(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func drag(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}
}

func newEd(src string) *Model {
	m := New("a.go", src)
	m.SetSize(40, 5)
	m.View(true) // first render fixes the gutter width
	return m
}

func TestTypingSelectingUndo(t *testing.T) {
	m := newEd("abc")
	m.Key(key(tea.KeyEnd))
	m.Key(key(tea.KeyRunes, 'd'))
	m.Key(key(tea.KeyShiftLeft))
	m.Key(key(tea.KeyShiftLeft))
	if got := m.Buf.SelectedText(); got != "cd" {
		t.Fatalf("shift select: %q", got)
	}
	m.Key(key(tea.KeyRunes, 'X'))
	if got := m.Buf.String(); got != "abX" {
		t.Fatalf("typing replaces selection: %q", got)
	}
	m.Key(key(tea.KeyCtrlZ))
	m.Key(key(tea.KeyCtrlZ))
	if got := m.Buf.String(); got != "abcd" {
		t.Fatalf("undo: %q", got)
	}
}

func TestMouseClickAccountsForGutterAndTabs(t *testing.T) {
	m := newEd("\tx := 1\nsecond")
	// gutter is " 1 " (3 cells); tab spans 4 cells; 'x' is at screen x=7
	m.Mouse(press(7, 0))
	if m.Buf.Cursor != (buffer.Pos{Row: 0, Col: 1}) {
		t.Fatalf("click on x: %v", m.Buf.Cursor)
	}
	m.Mouse(press(99, 1)) // past end of line
	if m.Buf.Cursor != (buffer.Pos{Row: 1, Col: 6}) {
		t.Fatalf("click past eol: %v", m.Buf.Cursor)
	}
}

func TestDragSelects(t *testing.T) {
	m := newEd("hello world")
	m.Mouse(press(3, 0))
	m.Mouse(drag(8, 0))
	if got := m.Buf.SelectedText(); got != "hello" {
		t.Fatalf("drag: %q", got)
	}
}

func TestWheelScrollsWithoutMovingCursor(t *testing.T) {
	m := newEd(strings.Repeat("line\n", 50))
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if m.top != 3 || m.Buf.Cursor.Row != 0 {
		t.Fatalf("top %d cursor %v", m.top, m.Buf.Cursor)
	}
	if !strings.Contains(ansi.Strip(m.View(true)), "4 line") {
		t.Fatal("view did not scroll")
	}
}

func TestFindSelectsMatch(t *testing.T) {
	m := newEd("foo\nbar foo")
	if !m.FindNext("FOO", false) {
		t.Fatal("not found")
	}
	if a, z, _ := m.Buf.Selection(); a != (buffer.Pos{Row: 1, Col: 4}) || z != (buffer.Pos{Row: 1, Col: 7}) {
		t.Fatalf("selection %v %v", a, z)
	}
}

func TestSyntaxColors(t *testing.T) {
	m := newEd("package main")
	plain := New("a.unknownext", "package main")
	plain.SetSize(40, 5)
	if m.View(false) == plain.View(false) {
		t.Fatal("go file should be colored differently from plain text")
	}
}
