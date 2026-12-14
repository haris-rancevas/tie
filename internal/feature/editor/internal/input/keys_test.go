package input

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/buffer"
)

func editorAfterKeys(src string, keys ...tea.KeyType) Target {
	m := Target{Buf: buffer.New(src), Height: 3}
	keymap := config.Default().Keymap.Editor

	for _, k := range keys {
		m.Key(tea.KeyMsg{Type: k}, keymap)
	}

	return m
}

func expectCursor(t *testing.T, m Target, row, col int) {
	t.Helper()

	if want := (buffer.Pos{Row: row, Col: col}); m.Buf.Cursor != want {
		t.Fatalf("cursor at %v, want %v", m.Buf.Cursor, want)
	}
}

func expectText(t *testing.T, m Target, want string) {
	t.Helper()

	if got := m.Buf.String(); got != want {
		t.Fatalf("text %q, want %q", got, want)
	}
}

func TestRightArrowAtLineEndMovesToNextLine(t *testing.T) {
	m := editorAfterKeys("ab\ncd", tea.KeyEnd, tea.KeyRight)
	expectCursor(t, m, 1, 0)
}

func TestLeftArrowAtLineStartMovesToPreviousLineEnd(t *testing.T) {
	m := editorAfterKeys("ab\ncd", tea.KeyDown, tea.KeyLeft)
	expectCursor(t, m, 0, 2)
}

func TestUpAndDownKeepTheColumn(t *testing.T) {
	m := editorAfterKeys("ab\ncd", tea.KeyEnd, tea.KeyDown, tea.KeyUp)
	expectCursor(t, m, 0, 2)
}

func TestPageDownThenPageUpReturnsToTop(t *testing.T) {
	m := editorAfterKeys("a\nb\nc", tea.KeyPgDown, tea.KeyPgUp)
	expectCursor(t, m, 0, 0)
}

func TestCtrlEndAndCtrlHomeJumpToDocumentEdges(t *testing.T) {
	m := editorAfterKeys("ab\ncd", tea.KeyCtrlEnd)
	expectCursor(t, m, 1, 2)
	m.Key(tea.KeyMsg{Type: tea.KeyCtrlHome}, config.Default().Keymap.Editor)
	expectCursor(t, m, 0, 0)
}

func TestEnterKeepsIndentation(t *testing.T) {
	m := editorAfterKeys("  ab", tea.KeyEnd, tea.KeyEnter)
	expectText(t, m, "  ab\n  ")
	expectCursor(t, m, 1, 2)
}

func TestTabInsertsATabCharacter(t *testing.T) {
	m := editorAfterKeys("ab", tea.KeyTab, tea.KeySpace)
	expectText(t, m, "\t ab")
}

func TestDeleteAndBackspaceRemoveOneCharacter(t *testing.T) {
	expectText(t, editorAfterKeys("ab", tea.KeyDelete), "b")
	expectText(t, editorAfterKeys("ab", tea.KeyRight, tea.KeyBackspace), "b")
}

func TestUndoThenRedoReappliesTheEdit(t *testing.T) {
	m := editorAfterKeys("ab", tea.KeyDelete, tea.KeyCtrlZ)
	expectText(t, m, "ab")
	m.Key(tea.KeyMsg{Type: tea.KeyCtrlY}, config.Default().Keymap.Editor)
	expectText(t, m, "b")
}

func TestUnknownKeysChangeNothing(t *testing.T) {
	m := editorAfterKeys("ab", tea.KeyCtrlT)
	expectText(t, m, "ab")
	expectCursor(t, m, 0, 0)
}
