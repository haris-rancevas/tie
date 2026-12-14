package completion

import (
	"testing"

	"tie/internal/core/lsp"
)

func TestGhostIsTheChosenItemsFirstLineAfterWhatWasTyped(t *testing.T) {
	m := New([]lsp.CompletionItem{{Label: "Println", Insert: "Println\nsecond"}}, "Pr")

	if got := m.Ghost("Pr"); got != "intln" {
		t.Fatalf("ghost %q, want intln", got)
	}
}

func TestSnippetGhostShowsTheTextWithoutPlaceholders(t *testing.T) {
	m := New([]lsp.CompletionItem{{Label: "fmt", Insert: "fmt(${1:x})", Snippet: true}}, "fm")

	if got := m.Ghost("fm"); got != "t(x)" {
		t.Fatalf("ghost %q, want t(x)", got)
	}
}

func TestNoGhostWhenTheItemDoesNotStartWithTheTypedText(t *testing.T) {
	m := New([]lsp.CompletionItem{{Label: "Sprint", Insert: "Sprint"}}, "pri")

	if got := m.Ghost("pri"); got != "" {
		t.Fatalf("ghost %q, want none", got)
	}
}
