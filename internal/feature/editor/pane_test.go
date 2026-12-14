package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/ui"
)

const (
	twoWords   = "foo bar"
	secondWord = 4
)

var editorArea = ui.Area{X: 5, Y: 2, W: 40, H: 10}

func focused() bool { return true }

func paneFor(path, text string) (*Pane, *Model) {
	cfg := config.Default()
	e := New(path, text, cfg.ResolvedSettings(), cfg.Keymap.Editor)
	e.SetSize(editorArea.W, editorArea.H)
	p := NewPane(config.Default().Languages, func() *Model { return e }, focused)
	p.SetArea(editorArea)
	p.View()

	return p, e
}

func paneOn(text string) (*Pane, *Model) { return paneFor("a.txt", text) }

func screenX(e *Model, col int) int { return editorArea.X + e.GutterWidth() + col }

func pointerAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
}

func withCtrl(msg tea.MouseMsg) tea.MouseMsg {
	msg.Ctrl = true

	return msg
}

func TestPointerRestingOnTextAsksForHoverThere(t *testing.T) {
	p, e := paneOn("hello")
	x, y := editorArea.X+e.GutterWidth()+1, editorArea.Y
	reply := p.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
	want := Hover{Pos: buffer.Pos{Row: 0, Col: 1}, X: x, Y: y}

	if len(reply.Msgs) != 1 || reply.Msgs[0] != want {
		t.Fatalf("reply %+v, want %+v", reply.Msgs, want)
	}
}

func TestClickingTextMovesTheCursorAndTakesFocus(t *testing.T) {
	p, e := paneOn("hello")
	x := editorArea.X + e.GutterWidth() + 3
	reply := p.Update(tea.MouseMsg{X: x, Y: editorArea.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if len(reply.Msgs) != 2 || reply.Msgs[0] != (HoverOff{}) || reply.Msgs[1] != (ui.TakeFocus{}) || e.Buf.Cursor.Col != 3 {
		t.Fatalf("reply %+v cursor %+v, want hover off, focus, cursor at 3", reply.Msgs, e.Buf.Cursor)
	}
}

func TestDraggingASelectionPastThePaneKeepsSelecting(t *testing.T) {
	p, e := paneOn("hello\nworld")
	p.Update(tea.MouseMsg{X: screenX(e, 0), Y: editorArea.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	pastPane := tea.MouseMsg{X: editorArea.X + editorArea.W + 5, Y: editorArea.Y + 1, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}

	if !p.Captures(pastPane) {
		t.Fatal("a drag that leaves the pane should stay with the editor")
	}

	p.Update(pastPane)

	if _, end, ok := e.Buf.Selection(); !ok || end.Row != 1 {
		t.Fatalf("selection to %+v (%v), want it to reach the second line", end, ok)
	}
}

func TestPointerMovingOffTheTextTurnsHoverOff(t *testing.T) {
	p, e := paneOn("hello")
	reply := p.Update(pointerAt(screenX(e, 0), editorArea.Y+editorArea.H-1))

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (HoverOff{}) {
		t.Fatalf("reply %+v, want hover off", reply.Msgs)
	}
}

func TestHoldingTheDefinitionModifierLinksTheWordUnderThePointer(t *testing.T) {
	p, e := paneFor("a.go", twoWords)
	reply := p.Update(withCtrl(pointerAt(screenX(e, secondWord+1), editorArea.Y)))
	start, end, linked := e.Link()

	if !linked || start.Col != secondWord || end.Col != len(twoWords) || len(reply.Msgs) != 1 || reply.Msgs[0] != (HoverOff{}) {
		t.Fatalf("link %v-%v (%v) reply %+v, want the second word linked and hover off", start, end, linked, reply.Msgs)
	}
}

func TestMovingWithoutTheModifierClearsTheDefinitionLink(t *testing.T) {
	p, e := paneFor("a.go", twoWords)
	x := screenX(e, secondWord+1)
	p.Update(withCtrl(pointerAt(x, editorArea.Y)))
	p.Update(pointerAt(x, editorArea.Y))

	if _, _, linked := e.Link(); linked {
		t.Fatal("letting go of the modifier should clear the link")
	}
}

func TestDefinitionClickMovesTheCursorAndAsksForTheDefinition(t *testing.T) {
	p, e := paneFor("a.go", twoWords)
	click := withCtrl(tea.MouseMsg{X: screenX(e, secondWord+1), Y: editorArea.Y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	reply := p.Update(click)
	target := buffer.Pos{Col: secondWord + 1}

	if len(reply.Msgs) != 3 || reply.Msgs[2] != (Definition{Pos: target}) || e.Buf.Cursor != target {
		t.Fatalf("reply %+v cursor %+v, want the definition asked for at %+v", reply.Msgs, e.Buf.Cursor, target)
	}
}

func TestTypingEditsTheTextAndReportsTheKey(t *testing.T) {
	p, e := paneOn("")
	typed := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}
	reply := p.Update(typed)

	if len(reply.Msgs) != 1 || reply.Msgs[0].(Typed).Key.String() != typed.String() || e.Buf.String() != "x" {
		t.Fatalf("reply %+v text %q, want x typed and reported", reply.Msgs, e.Buf.String())
	}
}

func TestWithNoFileThePaneSaysSoAndOwnsNothing(t *testing.T) {
	p := NewPane(config.Default().Languages, func() *Model { return nil }, focused)
	p.SetArea(editorArea)
	rows := strings.Split(ansi.Strip(p.View()), "\n")

	if len(rows) != editorArea.H || !strings.Contains(rows[(editorArea.H-1)/2], emptyText) {
		t.Fatalf("view %q, want %q centred", rows, emptyText)
	}

	if p.Owns(editorArea.X, editorArea.Y) {
		t.Fatal("an empty pane should leave the pointer to others")
	}
}
