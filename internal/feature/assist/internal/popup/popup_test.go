package popup

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/lsp"
	"tie/internal/ui/overlay"
)

func TestPopupNeverCoversTheAnchorLineOrBars(t *testing.T) {
	const width, height, top = 100, 24, 1
	bottom := height - 2
	rows := make([]string, height)

	for i := range rows {
		rows[i] = strings.Repeat(".", width)
	}

	screen := strings.Join(rows, "\n")
	popup := New().Hover(nil, strings.Repeat("line of docs\n\n", 12))

	for _, anchor := range []int{2, 10, 21} {
		lines := strings.Split(ansi.Strip(overlay.PlaceNear(screen, popup, 40, anchor, width, top, bottom)), "\n")

		if strings.ContainsAny(string([]rune(lines[anchor])[40:]), "▏▕▔▁🭽🭼") {
			t.Errorf("anchor %d covered: %q", anchor, lines[anchor])
		}

		if lines[0] != rows[0] || lines[height-1] != rows[height-1] {
			t.Errorf("anchor %d: bars covered", anchor)
		}

		joined := strings.Join(lines, "\n")

		if strings.Count(joined, "🭽") != 1 || strings.Count(joined, "🭼") != 1 {
			t.Errorf("anchor %d: popup frame incomplete", anchor)
		}
	}
}

func TestHoverLinksShowOnlyTheirText(t *testing.T) {
	box := ansi.Strip(New().Hover(nil, "See [https://example.com/x](https://example.com/x) and [Open](file:///a/b.go#1,2)."))

	if strings.Count(box, "https://example.com/x") != 1 || strings.Contains(box, "file://") {
		t.Fatalf("links:\n%s", box)
	}
}

func TestHoverPopupIsCompact(t *testing.T) {
	box := ansi.Strip(New().Hover(nil, "```go\nfunc Println(a ...any)\n```\n\n---\n\n### Details\n\nPrints things."))
	lines := strings.Split(box, "\n")

	if strings.TrimSpace(strings.Trim(lines[1], "▏▕")) == "" {
		t.Fatalf("first content row should not be blank:\n%s", box)
	}

	if strings.Contains(box, "---") || strings.Contains(box, "###") {
		t.Fatalf("markdown syntax leaked into the popup:\n%s", box)
	}

	if !strings.Contains(box, "func Println(a ...any)") || !strings.Contains(box, "Prints things.") {
		t.Fatalf("content missing:\n%s", box)
	}
}

func TestDescribeShowsSignatureThenDocumentation(t *testing.T) {
	s := New()
	got := ansi.Strip(s.Describe(lsp.CompletionItem{Label: "filter", Detail: "filter(predicate): T[]", Documentation: "Returns the **matching** elements."}, 80))
	signature, doc := strings.Index(got, "filter(predicate): T[]"), strings.Index(got, "Returns the matching elements.")

	if signature < 0 || doc < 0 || doc < signature {
		t.Fatalf("description %q", got)
	}

	if s.Describe(lsp.CompletionItem{Label: "x"}, 80) != "" {
		t.Fatal("nothing to say, no description")
	}
}

func TestDescribeWrapsToTheWidthItIsGiven(t *testing.T) {
	s := New()
	doc := strings.Repeat("Returns the elements that match the condition. ", 4)

	for _, width := range []int{40, 80} {
		lines := strings.Split(ansi.Strip(s.Describe(lsp.CompletionItem{Documentation: doc}, width)), "\n")

		for _, line := range lines {
			if ansi.StringWidth(line) > width-popupFrameInset {
				t.Fatalf("width %d: line %q too wide", width, line)
			}
		}

		if width == 40 && len(lines) < 4 {
			t.Fatalf("narrow docs wrap onto more lines: %q", lines)
		}
	}
}
