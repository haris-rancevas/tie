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

func TestKeys(t *testing.T) {
	src := "  ab\ncd\nef"
	cases := []struct {
		name   string
		keys   []tea.KeyMsg
		cursor buffer.Pos
		text   string // "" means unchanged
	}{
		{"right wraps", []tea.KeyMsg{key(tea.KeyEnd), key(tea.KeyRight)}, buffer.Pos{Row: 1}, ""},
		{"left wraps", []tea.KeyMsg{key(tea.KeyDown), key(tea.KeyLeft)}, buffer.Pos{Row: 0, Col: 4}, ""},
		{"down/up keep col", []tea.KeyMsg{key(tea.KeyEnd), key(tea.KeyDown), key(tea.KeyUp)}, buffer.Pos{Row: 0, Col: 2}, ""},
		{"pgdown/pgup", []tea.KeyMsg{key(tea.KeyPgDown), key(tea.KeyPgUp)}, buffer.Pos{}, ""},
		{"ctrl+end/home", []tea.KeyMsg{key(tea.KeyCtrlEnd)}, buffer.Pos{Row: 2, Col: 2}, ""},
		{"ctrl+home", []tea.KeyMsg{key(tea.KeyCtrlEnd), key(tea.KeyCtrlHome)}, buffer.Pos{}, ""},
		{"enter keeps indent", []tea.KeyMsg{key(tea.KeyEnd), key(tea.KeyEnter)}, buffer.Pos{Row: 1, Col: 2}, "  ab\n  \ncd\nef"},
		{"tab and space", []tea.KeyMsg{key(tea.KeyTab), key(tea.KeySpace)}, buffer.Pos{Col: 2}, "\t   ab\ncd\nef"},
		{"delete", []tea.KeyMsg{key(tea.KeyDelete)}, buffer.Pos{}, " ab\ncd\nef"},
		{"backspace", []tea.KeyMsg{key(tea.KeyRight), key(tea.KeyBackspace)}, buffer.Pos{}, " ab\ncd\nef"},
		{"undo redo", []tea.KeyMsg{key(tea.KeyDelete), key(tea.KeyCtrlZ), key(tea.KeyCtrlY)}, buffer.Pos{}, " ab\ncd\nef"},
		{"shift end/home", []tea.KeyMsg{key(tea.KeyShiftEnd), key(tea.KeyShiftHome), key(tea.KeyShiftDown), key(tea.KeyShiftUp)}, buffer.Pos{}, ""},
		{"unknown key ignored", []tea.KeyMsg{key(tea.KeyF5)}, buffer.Pos{}, ""},
	}
	for _, c := range cases {
		m := newEd(src)
		for _, k := range c.keys {
			m.Key(k)
		}
		want := c.text
		if want == "" {
			want = src
		}
		if m.Buf.Cursor != c.cursor || m.Buf.String() != want {
			t.Errorf("%s: cursor %v text %q", c.name, m.Buf.Cursor, m.Buf.String())
		}
	}
}

func TestSelectAllAndShiftArrowsSelect(t *testing.T) {
	m := newEd("ab\ncd")
	m.Key(key(tea.KeyCtrlA))
	if m.Buf.SelectedText() != "ab\ncd" {
		t.Fatal("select all")
	}
	m.Key(key(tea.KeyCtrlHome))
	m.Key(key(tea.KeyShiftDown))
	m.Key(key(tea.KeyShiftRight))
	if got := m.Buf.SelectedText(); got != "ab\nc" {
		t.Fatalf("shift arrows: %q", got)
	}
	m.Key(key(tea.KeyShiftEnd))
	if got := m.Buf.SelectedText(); got != "ab\ncd" {
		t.Fatalf("shift end: %q", got)
	}
}

func TestCursorVisibleOnCR(t *testing.T) {
	m := newEd("ab\r\ncd")
	m.Key(key(tea.KeyEnd))
	m.Key(key(tea.KeyLeft)) // onto the CR
	if !strings.Contains(m.View(true), "\x1b[7") {
		t.Fatal("cursor (reverse video) not drawn on CR")
	}
}

func TestDiagnosticsMarkGutterAndUnderline(t *testing.T) {
	m := newEd("ok\nbad line")
	plain := ansi.Strip(m.View(false))
	m.Diags = []Diag{{Row: 1, Start: 0, End: 3, Severity: SevError, Message: "boom"}}
	v := m.View(false)
	if !strings.Contains(ansi.Strip(v), "●2") && !strings.Contains(ansi.Strip(v), "● 2") {
		t.Fatalf("gutter marker missing:\n%s", ansi.Strip(v))
	}
	if !strings.Contains(v, "\x1b[4") && !strings.Contains(v, ";4m") && !strings.Contains(v, ";4;") {
		t.Fatalf("no underline in %q", v)
	}
	if ansi.Strip(v) == plain {
		t.Fatal("diagnostics changed nothing")
	}
	if d, ok := m.DiagAt(1); !ok || d.Message != "boom" {
		t.Fatal("DiagAt")
	}
}

func TestTextPosAtAndCursorScreen(t *testing.T) {
	m := newEd("\tab\nx")
	if p, ok := m.TextPosAt(7, 0); !ok || p != (buffer.Pos{Row: 0, Col: 1}) { // gutter 3 + tab 4
		t.Fatalf("on text: %v %v", p, ok)
	}
	if _, ok := m.TextPosAt(20, 0); ok {
		t.Fatal("past end of line is not text")
	}
	if _, ok := m.TextPosAt(1, 0); ok {
		t.Fatal("gutter is not text")
	}
	m.Buf.MoveTo(buffer.Pos{Row: 0, Col: 2}, false)
	if x, y := m.CursorScreen(); x != 8 || y != 0 {
		t.Fatalf("cursor screen %d,%d", x, y)
	}
}
