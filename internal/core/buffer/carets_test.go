package buffer

import (
	"testing"
)

func TestSelectNextMatchReplacesEveryPickedMatchInOneUndo(t *testing.T) {
	b := New("foo bar foo foo")
	b.SelectNextMatch()
	b.SelectNextMatch()
	b.SelectNextMatch()
	b.Insert("x")

	if got := b.String(); got != "x bar x x" {
		t.Fatalf("got %q", got)
	}

	b.Undo()

	if got := b.String(); got != "foo bar foo foo" || b.Multi() {
		t.Fatalf("one undo should restore every match and leave one cursor: %q", got)
	}
}

func TestSelectNextMatchWrapsAndStopsWhenAllArePicked(t *testing.T) {
	b := New("ab\nab")
	b.MoveTo(Pos{1, 0}, false)
	b.SelectNextMatch()
	b.SelectNextMatch()
	b.SelectNextMatch()

	if len(b.Extra) != 1 || b.Cursor != (Pos{0, 2}) {
		t.Fatalf("the next match wraps to the top and is not picked twice: cursor %v extra %v", b.Cursor, b.Extra)
	}
}

func TestEveryCaretMovesAndTypes(t *testing.T) {
	b := New("a\nbb")
	b.Extra = []Caret{{Pos{1, 0}, Pos{1, 0}}}
	b.MoveEach(func(p Pos) Pos { return Pos{p.Row, len(b.Lines[p.Row])} }, false)
	b.Insert(";")

	if got := b.String(); got != "a;\nbb;" {
		t.Fatalf("got %q", got)
	}

	b.Backspace()

	if got := b.String(); got != "a\nbb" {
		t.Fatalf("backspace at every caret: %q", got)
	}
}

func TestNewlinesAtTwoCaretsOnOneLineKeepBothInPlace(t *testing.T) {
	b := New("ab ab")
	b.MoveTo(Pos{0, 2}, false)
	b.Extra = []Caret{{Pos{0, 5}, Pos{0, 5}}}
	b.Insert("\n")
	b.Insert("c")

	if got := b.String(); got != "ab\nc ab\nc" {
		t.Fatalf("got %q", got)
	}
}

func TestPlacingTheCursorDropsExtraCarets(t *testing.T) {
	b := New("foo foo")
	b.SelectNextMatch()
	b.SelectNextMatch()
	b.MoveTo(Pos{0, 1}, false)

	if b.Multi() {
		t.Fatal("a click or jump should leave one cursor")
	}
}
