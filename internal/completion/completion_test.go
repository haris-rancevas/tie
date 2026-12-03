package completion

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/icons"
	"tie/internal/lsp"
)

func items(labels ...string) []lsp.CompletionItem {
	out := make([]lsp.CompletionItem, len(labels))
	for i, l := range labels {
		out[i] = lsp.CompletionItem{Label: l, Kind: "function", Insert: l}
	}
	return out
}

func labels(m *Model) string {
	var names []string
	for _, entry := range m.shown {
		names = append(names, entry.Label)
	}
	return strings.Join(names, ",")
}

func TestTypedPrefixFirstThenAnythingContainingIt(t *testing.T) {
	m := New(items("Sprint", "Println", "Errorf", "printHeader", "Printf"), "pri")
	if got := labels(m); got != "Println,printHeader,Printf,Sprint" {
		t.Fatalf("shown %s", got)
	}
	if m.Filter("zz") {
		t.Fatal("nothing matches, so there is nothing to show")
	}
}

func TestArrowsWrapAndTabOrEnterAccepts(t *testing.T) {
	for _, accept := range []tea.KeyType{tea.KeyTab, tea.KeyEnter} {
		m := New(items("a1", "a2", "a3"), "a")
		m.Key(tea.KeyMsg{Type: tea.KeyUp})
		if got := m.Key(tea.KeyMsg{Type: accept}); got != Accepted || m.Chosen().Label != "a3" {
			t.Fatalf("up from the top wraps to the last; got %v %q", got, m.Chosen().Label)
		}
	}
	m := New(items("a1", "a2"), "a")
	m.Key(tea.KeyMsg{Type: tea.KeyDown})
	if m.Chosen().Label != "a2" {
		t.Fatalf("down picks the next, got %q", m.Chosen().Label)
	}
	if got := m.Key(tea.KeyMsg{Type: tea.KeyEsc}); got != Dismissed {
		t.Fatalf("esc %v", got)
	}
	if got := m.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}); got != Ignored {
		t.Fatalf("typing passes through to the editor, got %v", got)
	}
}

func TestListShowsAFewRowsAndKeepsTheChoiceVisible(t *testing.T) {
	var many []string
	for i := range maxRows + 5 {
		many = append(many, fmt.Sprintf("item%02d", i))
	}
	m := New(items(many...), "")
	for range maxRows + 2 {
		m.Key(tea.KeyMsg{Type: tea.KeyDown})
	}
	view := ansi.Strip(m.View(""))
	if rows := strings.Count(view, "item"); rows != maxRows {
		t.Fatalf("%d rows shown:\n%s", rows, view)
	}
	if !strings.Contains(view, m.Chosen().Label) || !strings.Contains(view, icons.UI().Grip) {
		t.Fatalf("the chosen item and a scrollbar should show:\n%s", view)
	}
}

func TestDescribedItemReplacesItsUnresolvedSelf(t *testing.T) {
	m := New(items("filter", "find"), "fi")
	m.Describe(lsp.CompletionItem{Label: "filter", Kind: "function", Detail: "(method) filter(predicate)", Insert: "filter($1)", Snippet: true})
	if chosen := m.Chosen(); chosen.Detail != "(method) filter(predicate)" || !chosen.Snippet {
		t.Fatalf("chosen %+v", chosen)
	}
}

func TestDetailsSitBesideTheListOnlyWhenThereAreAny(t *testing.T) {
	m := New(items("filter"), "")
	if view := ansi.Strip(m.View("")); strings.Count(view, "╭") != 1 {
		t.Fatalf("no details, one box:\n%s", view)
	}
	view := ansi.Strip(m.View("Returns the elements that match"))
	if strings.Count(view, "╭") != 2 || !strings.Contains(strings.Split(view, "\n")[1], "Returns the elements") {
		t.Fatalf("details box beside the list:\n%s", view)
	}
}

func TestCtrlSpaceTogglesDetailsAndTheyNeverOutgrowTheList(t *testing.T) {
	m := New(items("filter"), "")
	if got := m.Key(tea.KeyMsg{Type: tea.KeyCtrlAt}); got != ToggleDetails {
		t.Fatalf("ctrl+space %v", got)
	}
	long := strings.TrimSuffix(strings.Repeat("line\n", maxRows*2), "\n")
	if rows := strings.Count(ansi.Strip(m.View(long)), "line"); rows >= maxRows {
		t.Fatalf("%d detail lines shown", rows)
	}
}

func TestAnExactLabelComesBeforeLongerOnes(t *testing.T) {
	m := New([]lsp.CompletionItem{{Label: "trycatch"}, {Label: "try"}}, "try")
	if m.Chosen().Label != "try" {
		t.Fatalf("chosen %q", m.Chosen().Label)
	}
}

func TestLettersInOrderMatchLooselyAfterPrefixMatches(t *testing.T) {
	m := New(items("Sprintln", "Println", "Panel"), "pnl")
	if got := labels(m); got != "Println,Sprintln,Panel" && got != "Println,Panel,Sprintln" && got != "Panel,Println,Sprintln" {
		t.Fatalf("shown %s", got)
	}
	m.Filter("pri")
	if got := labels(m); got != "Println,Sprintln" {
		t.Fatalf("a prefix match comes before a loose one, shown %s", got)
	}
	if got := m.shown[0].matched; fmt.Sprint(got) != "[0 1 2]" {
		t.Fatalf("matched letters %v", got)
	}
}

func TestEachRowHasItsKindIconFirstAndItsDetailDimmedLast(t *testing.T) {
	m := New([]lsp.CompletionItem{{Label: "at", Kind: "method", Detail: "(index: number): T"}, {Label: "avg", Kind: "unknown kind"}}, "a")
	rows := strings.Split(ansi.Strip(m.View("")), "\n")
	method := icons.UI().Kinds["method"].Glyph
	if row := strings.TrimLeft(rows[1], "│ "); !strings.HasPrefix(row, method+" at") || !strings.Contains(row, "(index: number): T") {
		t.Fatalf("row %q", rows[1])
	}
	if row := strings.TrimLeft(rows[2], "│ "); !strings.HasPrefix(row, icons.UI().Symbol+" avg") || !strings.Contains(row, "unknown kind") {
		t.Fatalf("no detail shows the kind, an unknown kind the plain symbol: %q", rows[2])
	}
}
