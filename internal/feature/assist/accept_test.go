package assist

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
)

func editingFoo(t *testing.T) *Model {
	cfg := config.Default()
	e := editor.New("a.txt", "hello foo", cfg.Settings, cfg.Keymap.Editor)
	m := New(t.TempDir(), cfg, func() *editor.Model { return e })
	t.Cleanup(m.Close)

	return m
}

func TestResolvedSuggestionLandsOnlyIfNothingChangedMeanwhile(t *testing.T) {
	for _, typedMeanwhile := range []bool{false, true} {
		m := editingFoo(t)
		e := m.activeEditor()
		e.GoTo(buffer.Pos{Col: len("hello foo")})
		m.pendingAccept = pendingAccept{path: e.Path, label: "foobar", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}

		if typedMeanwhile {
			e.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'z'}})
		}

		resolved := lsp.CompletionItem{Label: "foobar", Insert: "foobar(${1:n})", Snippet: true}
		m.Update(ResolvedMsg{Path: e.Path, Item: resolved}, nil, e)
		got, want := string(e.Buf.Lines[0]), "hello foobar(n)"

		if typedMeanwhile {
			want = "hello fooz"
		}

		if got != want {
			t.Fatalf("typed meanwhile %v: line %q, want %q", typedMeanwhile, got, want)
		}
	}
}

func TestAReplyForAnotherSuggestionIsNotInserted(t *testing.T) {
	m := editingFoo(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	m.pendingAccept = pendingAccept{path: e.Path, label: "football", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}
	m.Update(ResolvedMsg{Path: e.Path, Item: lsp.CompletionItem{Label: "foobar", Insert: "foobar"}}, nil, e)
	m.Update(ResolvedMsg{Path: e.Path, Item: lsp.CompletionItem{Label: "football", Insert: "football"}}, nil, e)

	if line := string(e.Buf.Lines[0]); line != "hello football" {
		t.Fatalf("line %q", line)
	}
}

func TestServerSuggestionCanBeAcceptedThroughTheModel(t *testing.T) {
	m := editingFoo(t)
	e := m.activeEditor()
	e.GoTo(e.Buf.End())
	item := lsp.CompletionItem{Label: "football", Insert: "football"}
	m.Update(CompletionMsg{e.Path, []lsp.CompletionItem{item}}, []*editor.Model{e}, e)
	m.Key(tea.KeyMsg{Type: tea.KeyEnter})

	if got := e.Buf.String(); got != "hello football" {
		t.Fatalf("accepting the suggestion left %q", got)
	}
}
