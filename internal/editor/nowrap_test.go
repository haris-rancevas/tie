package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/buffer"
)

const longLine = "aaaaaaaaaabbbbbbbbbbccccccccccddddddddddeeeeeeeeee"

func noWrapEd(src string) *Model {
	s := config.Default().Settings
	s.WordWrap = false
	m := New("a.txt", src, s, config.Default().Keymap.Editor)
	m.SetSize(30, 5)
	m.View(true)
	return m
}

func screenRows(m *Model) []string { return strings.Split(ansi.Strip(m.View(true)), "\n") }

func TestWrapIsTheDefault(t *testing.T) {
	if !config.Default().Settings.WordWrap {
		t.Fatal("long lines should wrap unless turned off")
	}
}

func TestWithoutWrapALongLineStaysOnOneRowAndFollowsTheCursor(t *testing.T) {
	m := noWrapEd(longLine + "\nnext")
	if rows := screenRows(m); !strings.Contains(rows[1], "next") || strings.Contains(rows[0], "e") {
		t.Fatalf("the long line should take one row and be cut at the edge: %q", rows[:2])
	}
	m.GoTo(buffer.Pos{Row: 0, Col: len(longLine)})
	rows := screenRows(m)
	if !strings.Contains(rows[0], "eeeee") || strings.Contains(rows[0], "aaaaa") {
		t.Fatalf("the view should slide to show the cursor at the line end: %q", rows[0])
	}
	if x, _ := m.CursorScreen(); x < m.GutterWidth() || x >= 30 {
		t.Fatalf("cursor drawn at x=%d, outside the text area", x)
	}
}

func TestSidewaysWheelScrollsTheViewNotTheCursor(t *testing.T) {
	m := noWrapEd(longLine)
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelRight, Action: tea.MouseActionPress})
	if rows := screenRows(m); !strings.HasPrefix(rows[0][m.GutterWidth():], longLine[wheelColumns:wheelColumns+10]) {
		t.Fatalf("one sideways step should start the line %d columns in: %q", wheelColumns, rows[0])
	}
	if m.Buf.Cursor != (buffer.Pos{}) {
		t.Fatalf("cursor moved to %v", m.Buf.Cursor)
	}
	m.Mouse(tea.MouseMsg{X: m.GutterWidth(), Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.Buf.Cursor.Col != wheelColumns {
		t.Fatalf("clicking the first visible cell should land on col %d, got %d", wheelColumns, m.Buf.Cursor.Col)
	}
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress, Shift: true})
	if rows := screenRows(m); !strings.HasPrefix(rows[0][m.GutterWidth():], longLine[:10]) {
		t.Fatalf("shift+wheel should scroll sideways too: %q", rows[0])
	}
}

func TestSwitchingWrapKeepsTheViewValid(t *testing.T) {
	m := newEd(strings.Repeat(longLine+"\n", 10))
	m.Scroll(7)
	s := config.Default().Settings
	s.WordWrap = false
	m.ApplySettings(s)
	m.View(true)
	s.WordWrap = true
	m.ApplySettings(s)
	m.View(true)
}
