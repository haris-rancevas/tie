package buffer

import "testing"

func TestRoundTripKeepsTabsAndCR(t *testing.T) {
	src := "func a() {\n\treturn\r\n}\n"
	if got := New(src).String(); got != src {
		t.Fatalf("got %q", got)
	}
}

func TestEditsAndUndo(t *testing.T) {
	b := New("hello\nworld")
	b.MoveTo(Pos{0, 5}, false)
	b.Insert(" there")
	b.Insert("\nnew")
	if got := b.String(); got != "hello there\nnew\nworld" {
		t.Fatalf("insert: %q", got)
	}
	b.Select(Pos{0, 3}, Pos{2, 2})
	if got := b.SelectedText(); got != "lo there\nnew\nwo" {
		t.Fatalf("selection: %q", got)
	}
	b.Backspace()
	if got := b.String(); got != "helrld" {
		t.Fatalf("delete selection: %q", got)
	}
	b.Undo()
	if got := b.String(); got != "hello there\nnew\nworld" {
		t.Fatalf("undo delete: %q", got)
	}
	b.Undo() // "\nnew"
	b.Undo() // " there" (typed as one step)
	if got := b.String(); got != "hello\nworld" {
		t.Fatalf("undo inserts: %q", got)
	}
	b.Redo()
	if got := b.String(); got != "hello there\nworld" {
		t.Fatalf("redo: %q", got)
	}
	b.MoveTo(Pos{1, 0}, false)
	b.Backspace() // join lines
	if got := b.String(); got != "hello thereworld" || b.Cursor != (Pos{0, 11}) {
		t.Fatalf("join: %q %v", got, b.Cursor)
	}
}

func TestFind(t *testing.T) {
	b := New("Foo bar\nbaz foo\nfoo")
	p, ok := b.Find("foo", Pos{0, 0}, false)
	if !ok || p != (Pos{1, 4}) {
		t.Fatalf("next: %v", p)
	}
	p, _ = b.Find("foo", Pos{2, 0}, false) // wraps
	if p != (Pos{0, 0}) {
		t.Fatalf("wrap: %v", p)
	}
	p, _ = b.Find("foo", Pos{1, 4}, true)
	if p != (Pos{0, 0}) {
		t.Fatalf("back: %v", p)
	}
	if _, ok := b.Find("nope", Pos{}, false); ok {
		t.Fatal("found missing")
	}
}
